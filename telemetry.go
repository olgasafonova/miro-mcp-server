package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// telemetryFlushTimeout limits the last send when the server stops, so a
// collector that does not answer cannot hold up the exit.
const telemetryFlushTimeout = 2 * time.Second

// telemetrySignal is one kind of data the server can export.
type telemetrySignal struct {
	// name is the signal's part of the OTEL_ variable names.
	name string
	// start installs the signal's global provider. The returned function sends
	// what is queued and stops the provider.
	start func(context.Context, *resource.Resource) (func(context.Context) error, error)
}

var telemetrySignals = []telemetrySignal{
	{name: "TRACES", start: startTraces},
	{name: "METRICS", start: startMetrics},
}

// setupTelemetry sends the traces and metrics that the mcpotel middleware
// records to an OpenTelemetry collector, as OTLP over HTTP. It does nothing
// unless OTEL_EXPORTER_OTLP_ENDPOINT, or its variant for one signal, is set.
// The exporters read the other standard OTEL_EXPORTER_OTLP_ variables
// (headers, timeout, certificates) themselves.
//
// Call it before createMCPServer, whose mcpotel middleware picks up the global
// providers when it is built. The returned function sends what is still queued.
func setupTelemetry(rt runtimeFlags) func() {
	wanted := wantedSignals(rt.logger)
	if len(wanted) == 0 {
		return func() {}
	}

	otel.SetErrorHandler(otel.ErrorHandlerFunc(func(err error) {
		rt.logger.Warn("OpenTelemetry error", "error", err)
	}))

	ctx := context.Background()
	res, err := telemetryResource(ctx)
	if err != nil {
		// res still holds every attribute that could be read.
		rt.logger.Warn("OpenTelemetry resource is incomplete", "error", err)
	}

	var stops []func(context.Context) error
	for _, sig := range wanted {
		stop, err := sig.start(ctx, res)
		if err != nil {
			rt.logger.Warn("OpenTelemetry export disabled", "signal", sig.name, "error", err)
			continue
		}
		rt.logger.Info("OpenTelemetry export enabled", "signal", sig.name)
		stops = append(stops, stop)
	}

	flush := sync.OnceFunc(func() { flushTelemetry(stops, rt.logger) })
	if rt.httpAddr == "" {
		flushOnSignal(flush)
	}
	return flush
}

// wantedSignals returns the signals the environment asks to export. One with a
// setting this server cannot follow is logged and left out.
func wantedSignals(logger *slog.Logger) []telemetrySignal {
	var wanted []telemetrySignal
	for _, sig := range telemetrySignals {
		on, err := exportWanted(sig.name)
		if err != nil {
			logger.Warn("OpenTelemetry export disabled", "signal", sig.name, "error", err)
		}
		if on {
			wanted = append(wanted, sig)
		}
	}
	return wanted
}

// exportWanted reports whether the environment asks to export one signal. A
// setting that cannot be followed is an error, because the exporters would
// ignore it and send to a default address, or fail on every send. The error
// never quotes the endpoint, which can hold a password.
func exportWanted(name string) (bool, error) {
	endpoint := otlpSetting(name, "ENDPOINT")
	if endpoint == "" || strings.EqualFold(os.Getenv("OTEL_SDK_DISABLED"), "true") {
		return false, nil
	}

	switch os.Getenv("OTEL_" + name + "_EXPORTER") {
	case "", "otlp":
	case "none":
		return false, nil
	default:
		return false, fmt.Errorf("OTEL_%s_EXPORTER must be otlp or none", name)
	}

	if otlpSetting(name, "PROTOCOL") == "grpc" {
		return false, errors.New("OTLP over gRPC is not supported: set the protocol to http/protobuf and use the collector's HTTP port, usually 4318")
	}
	if !isHTTPURL(endpoint) {
		return false, errors.New("the OTLP endpoint must be a full URL, such as http://localhost:4318")
	}
	return true, nil
}

// otlpSetting reads an OTLP exporter variable. The one for a single signal
// wins over the shared one, as in the exporters.
func otlpSetting(name, setting string) string {
	if value := strings.TrimSpace(os.Getenv("OTEL_EXPORTER_OTLP_" + name + "_" + setting)); value != "" {
		return value
	}
	return strings.TrimSpace(os.Getenv("OTEL_EXPORTER_OTLP_" + setting))
}

func isHTTPURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Host != "" && (u.Scheme == "http" || u.Scheme == "https")
}

// telemetryResource describes this server process. The environment is read
// last, so OTEL_SERVICE_NAME and OTEL_RESOURCE_ATTRIBUTES win.
//
// WithService adds a random service.instance.id. Every MCP client session
// starts its own copy of a stdio server, and without the ID a backend would
// take all copies for one process and mix up their counters.
func telemetryResource(ctx context.Context) (*resource.Resource, error) {
	return resource.New(ctx,
		resource.WithService(),
		resource.WithTelemetrySDK(),
		resource.WithAttributes(
			attribute.String("service.name", ServerName),
			attribute.String("service.version", ServerVersion),
		),
		resource.WithFromEnv(),
	)
}

func startTraces(ctx context.Context, res *resource.Resource) (func(context.Context) error, error) {
	exporter, err := otlptracehttp.New(ctx)
	if err != nil {
		return nil, err
	}
	provider := sdktrace.NewTracerProvider(sdktrace.WithBatcher(exporter), sdktrace.WithResource(res))
	otel.SetTracerProvider(provider)
	// Without a propagator, spans would not join the trace of a client that
	// sends its own trace context.
	otel.SetTextMapPropagator(propagation.TraceContext{})
	return provider.Shutdown, nil
}

func startMetrics(ctx context.Context, res *resource.Resource) (func(context.Context) error, error) {
	exporter, err := otlpmetrichttp.New(ctx)
	if err != nil {
		return nil, err
	}
	reader := sdkmetric.NewPeriodicReader(exporter)
	provider := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader), sdkmetric.WithResource(res))
	otel.SetMeterProvider(provider)
	return provider.Shutdown, nil
}

// flushTelemetry runs the stop functions at the same time, so that one slow
// signal does not use up the time of the other.
func flushTelemetry(stops []func(context.Context) error, logger *slog.Logger) {
	ctx, cancel := context.WithTimeout(context.Background(), telemetryFlushTimeout)
	defer cancel()

	var wg sync.WaitGroup
	for _, stop := range stops {
		wg.Go(func() {
			if err := stop(ctx); err != nil {
				logger.Warn("OpenTelemetry flush failed", "error", err)
			}
		})
	}
	wg.Wait()
}

// flushOnSignal sends queued telemetry before SIGINT or SIGTERM ends a stdio
// server. By default a signal ends the process without running main's deferred
// calls, and metrics go out only once a minute, so a short session that a
// client stops with a signal would send none. HTTP mode does not need this:
// gracefulShutdown catches the signal and main returns.
func flushOnSignal(flush func()) {
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-signals
		flush()
		os.Exit(0)
	}()
}
