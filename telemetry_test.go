package main

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/olgasafonova/miro-mcp-server/tools"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// =============================================================================
// Telemetry tests
//
// setupTelemetry makes three promises: nothing is sent unless an OTLP endpoint
// is set, what is sent never holds tool arguments, results or error text, and
// a short session still delivers its data. All three are checked against a
// local server standing in for an OpenTelemetry collector.
// =============================================================================

// runAsServer makes this test binary act as the server, so that a test can
// start and stop the real process.
const runAsServer = "MIRO_TEST_RUN_AS_SERVER"

func TestMain(m *testing.M) {
	if os.Getenv(runAsServer) != "" {
		main()
		return
	}
	os.Exit(m.Run())
}

// otlpSink is a local HTTP server that keeps every request body it gets, by
// path. OTLP stores text as plain bytes, so a body can be searched for a name
// without decoding it.
type otlpSink struct {
	mu     sync.Mutex
	bodies map[string]string
	server *httptest.Server
}

func newOTLPSink(t *testing.T) *otlpSink {
	t.Helper()

	sink := &otlpSink{bodies: map[string]string{}}
	sink.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		sink.mu.Lock()
		sink.bodies[r.URL.Path] += string(body)
		sink.mu.Unlock()
		w.Header().Set("Content-Type", "application/x-protobuf")
	}))
	t.Cleanup(sink.server.Close)
	return sink
}

// received returns the trace and metric data sent so far.
func (s *otlpSink) received() map[string]string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return map[string]string{"traces": s.bodies["/v1/traces"], "metrics": s.bodies["/v1/metrics"]}
}

// isolateTelemetry hides this machine's OTEL_ variables and installs providers
// that export nothing. Everything is put back when the test ends.
func isolateTelemetry(t *testing.T) {
	t.Helper()

	for _, entry := range os.Environ() {
		if name, _, _ := strings.Cut(entry, "="); strings.HasPrefix(name, "OTEL_") {
			t.Setenv(name, "")
		}
	}

	tracers, meters, propagator := otel.GetTracerProvider(), otel.GetMeterProvider(), otel.GetTextMapPropagator()
	otel.SetTracerProvider(sdktrace.NewTracerProvider())
	otel.SetMeterProvider(sdkmetric.NewMeterProvider())
	otel.SetTextMapPropagator(propagation.Baggage{})
	t.Cleanup(func() {
		otel.SetTracerProvider(tracers)
		otel.SetMeterProvider(meters)
		otel.SetTextMapPropagator(propagator)
	})
}

// runWithTelemetry sets up telemetry, calls the marker tools on a server built
// the way main builds it, and returns the function that flushes.
func runWithTelemetry(t *testing.T, logger *slog.Logger) func() {
	t.Helper()

	// The address stands for HTTP mode, where setupTelemetry leaves signals
	// alone. This process must not catch them.
	flush := setupTelemetry(runtimeFlags{logger: logger, httpAddr: "127.0.0.1:0"})
	server := createMCPServer(quietLogger())
	addAnalyticsTools(server)
	callAnalyticsTools(t, server)
	return flush
}

// exportOutcome is what one run of the server led to.
type exportOutcome struct {
	tracesSent, tracerInstalled bool
	metricsSent, meterInstalled bool
	warned                      bool
}

// exportUnder runs the server once with the given variables and returns the
// outcome and the log. COLLECTOR in a value stands for the local collector's
// address.
func exportUnder(t *testing.T, env map[string]string) (exportOutcome, string) {
	t.Helper()

	isolateTelemetry(t)
	sink := newOTLPSink(t)
	for name, value := range env {
		t.Setenv(name, strings.ReplaceAll(value, "COLLECTOR", sink.server.URL))
	}
	tracers, meters := otel.GetTracerProvider(), otel.GetMeterProvider()

	var logged bytes.Buffer
	runWithTelemetry(t, slog.New(slog.NewTextHandler(&logged, nil)))()

	sent := sink.received()
	return exportOutcome{
		tracesSent:      sent["traces"] != "",
		tracerInstalled: otel.GetTracerProvider() != tracers,
		metricsSent:     sent["metrics"] != "",
		meterInstalled:  otel.GetMeterProvider() != meters,
		warned:          strings.Contains(logged.String(), "level=WARN"),
	}, logged.String()
}

func TestSetupTelemetry_SendsOnlyWhatTheEnvironmentAsksFor(t *testing.T) {
	const endpoint = "OTEL_EXPORTER_OTLP_ENDPOINT"

	tests := []struct {
		name    string
		env     map[string]string
		traces  bool
		metrics bool
		warning string
	}{
		{name: "nothing set"},
		{name: "blank endpoint", env: map[string]string{endpoint: "  "}},
		{name: "endpoint", env: map[string]string{endpoint: "COLLECTOR"}, traces: true, metrics: true},
		{name: "endpoint for traces", env: map[string]string{"OTEL_EXPORTER_OTLP_TRACES_ENDPOINT": "COLLECTOR/v1/traces"}, traces: true},
		{name: "endpoint for metrics", env: map[string]string{"OTEL_EXPORTER_OTLP_METRICS_ENDPOINT": "COLLECTOR/v1/metrics"}, metrics: true},
		{name: "traces off", env: map[string]string{endpoint: "COLLECTOR", "OTEL_TRACES_EXPORTER": "none"}, metrics: true},
		{name: "metrics off", env: map[string]string{endpoint: "COLLECTOR", "OTEL_METRICS_EXPORTER": "none"}, traces: true},
		{name: "all off", env: map[string]string{endpoint: "COLLECTOR", "OTEL_SDK_DISABLED": "true"}},
		{name: "unknown exporter", env: map[string]string{endpoint: "COLLECTOR", "OTEL_TRACES_EXPORTER": "console"}, metrics: true, warning: "OTEL_TRACES_EXPORTER must be otlp or none"},
		{name: "gRPC", env: map[string]string{endpoint: "COLLECTOR", "OTEL_EXPORTER_OTLP_PROTOCOL": "grpc"}, warning: "OTLP over gRPC is not supported"},
		{name: "endpoint without http", env: map[string]string{endpoint: "localhost:4318"}, warning: "must be a full URL"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, logged := exportUnder(t, tt.env)
			want := exportOutcome{
				tracesSent:      tt.traces,
				tracerInstalled: tt.traces,
				metricsSent:     tt.metrics,
				meterInstalled:  tt.metrics,
				warned:          tt.warning != "",
			}
			if got != want {
				t.Errorf("got  %+v\nwant %+v", got, want)
			}
			if !strings.Contains(logged, tt.warning) {
				t.Errorf("log does not say %q:\n%s", tt.warning, logged)
			}
		})
	}
}

func TestSetupTelemetry_SendsNamesWithoutContent(t *testing.T) {
	isolateTelemetry(t)
	sink := newOTLPSink(t)
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", sink.server.URL)

	runWithTelemetry(t, quietLogger())()

	for kind, sent := range sink.received() {
		// These did arrive, so the check for content is not passing on an
		// empty capture.
		for _, name := range []string{"analytics_echo", "analytics_fail", ServerName, ServerVersion, "service.instance.id"} {
			if !strings.Contains(sent, name) {
				t.Errorf("%s do not hold %q", kind, name)
			}
		}
		checkNoToolContent(t, kind, sent)
	}
}

func TestTelemetryResource_EnvironmentWins(t *testing.T) {
	isolateTelemetry(t)
	t.Setenv("OTEL_SERVICE_NAME", "miro-staging")

	res, err := telemetryResource(t.Context())
	if err != nil {
		t.Fatalf("building the resource: %v", err)
	}
	if name, _ := res.Set().Value("service.name"); name.AsString() != "miro-staging" {
		t.Errorf("service.name = %q, want the one from OTEL_SERVICE_NAME", name.AsString())
	}
}

func TestSetupTelemetry_FlushGivesUpOnASilentCollector(t *testing.T) {
	arrived := make(chan string, 100)
	release := make(chan struct{})
	silent := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		arrived <- r.URL.Path
		<-release
	}))
	t.Cleanup(silent.Close)
	t.Cleanup(func() { close(release) })

	isolateTelemetry(t)
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", silent.URL)
	// Send at once, so that requests are already waiting when the flush starts.
	t.Setenv("OTEL_BSP_SCHEDULE_DELAY", "1")
	t.Setenv("OTEL_METRIC_EXPORT_INTERVAL", "1")

	flush := runWithTelemetry(t, quietLogger())
	for waiting := map[string]bool{}; len(waiting) < 2; {
		waiting[<-arrived] = true
	}

	start := time.Now()
	flush()
	if took := time.Since(start); took > telemetryFlushTimeout+time.Second {
		t.Errorf("flush took %v, want at most about %v", took, telemetryFlushTimeout)
	}
}

// startServer runs the real server process in stdio mode with the given
// NAME=value settings, and connects to it.
func startServer(t *testing.T, settings ...string) (*exec.Cmd, *mcp.ClientSession) {
	t.Helper()

	// The deadline also ends a server that ignores its stop signal.
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	t.Cleanup(cancel)

	command := exec.CommandContext(ctx, os.Args[0])
	// Nothing else from this machine: no Miro token, no real home folder.
	command.Env = append([]string{runAsServer + "=1", "HOME=" + t.TempDir()}, settings...)

	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "1.0"}, nil)
	session, err := client.Connect(ctx, &mcp.CommandTransport{Command: command}, nil)
	if err != nil {
		t.Fatalf("connecting to the server: %v", err)
	}
	return command, session
}

func TestServer_SendsTelemetryBeforeItExits(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows cannot send these signals to another process")
	}

	closeInput := func(_ *exec.Cmd, session *mcp.ClientSession) error {
		return session.Close()
	}
	// The input stays open here, so only the signal can end the server.
	sendSignal := func(sig os.Signal) func(*exec.Cmd, *mcp.ClientSession) error {
		return func(command *exec.Cmd, session *mcp.ClientSession) error {
			if err := command.Process.Signal(sig); err != nil {
				return err
			}
			return session.Wait()
		}
	}

	for name, stop := range map[string]func(*exec.Cmd, *mcp.ClientSession) error{
		"input closed": closeInput,
		"SIGINT":       sendSignal(syscall.SIGINT),
		"SIGTERM":      sendSignal(syscall.SIGTERM),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			sink := newOTLPSink(t)
			command, session := startServer(t, "OTEL_EXPORTER_OTLP_ENDPOINT="+sink.server.URL)

			// This tool searches the server's own tool list, without a network.
			if _, err := session.CallTool(t.Context(), &mcp.CallToolParams{
				Name:      tools.ToolSearchName,
				Arguments: map[string]any{"query": analyticsArgMarker},
			}); err != nil {
				t.Fatalf("calling the tool: %v", err)
			}
			if err := stop(command, session); err != nil {
				t.Errorf("stopping the server: %v", err)
			}

			for kind, sent := range sink.received() {
				if !strings.Contains(sent, tools.ToolSearchName) {
					t.Errorf("%s did not arrive before the server exited", kind)
				}
				checkNoToolContent(t, kind, sent)
			}
		})
	}
}
