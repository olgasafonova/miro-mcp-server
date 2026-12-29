package main

import (
	"bytes"
	"encoding/pem"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
)

// =============================================================================
// Telemetry that cannot start must never stop the server
// =============================================================================

// certificateFile writes a real certificate to disk and returns its path.
func certificateFile(t *testing.T) string {
	t.Helper()
	server := httptest.NewTLSServer(http.NotFoundHandler())
	defer server.Close()
	path := filepath.Join(t.TempDir(), "ca.pem")
	block := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw})
	if err := os.WriteFile(path, block, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestSetupTelemetry_CertificateForAPlainAddressDisablesTheExport(t *testing.T) {
	outcome, logged := exportUnder(t, map[string]string{
		"OTEL_EXPORTER_OTLP_ENDPOINT":    "COLLECTOR", // http, so a certificate makes no sense
		"OTEL_EXPORTER_OTLP_CERTIFICATE": certificateFile(t),
	})

	if outcome.tracesSent || outcome.metricsSent {
		t.Errorf("something was sent without encryption: %+v", outcome)
	}
	for _, sig := range []string{"signal=TRACES", "signal=METRICS"} {
		if !strings.Contains(logged, `"OpenTelemetry export disabled" `+sig) {
			t.Errorf("no warning for %s:\n%s", sig, logged)
		}
	}
}

func TestSetupTelemetry_BrokenAttributesStillExport(t *testing.T) {
	outcome, logged := exportUnder(t, map[string]string{
		"OTEL_EXPORTER_OTLP_ENDPOINT": "COLLECTOR",
		"OTEL_RESOURCE_ATTRIBUTES":    "no-value-here",
	})

	if !outcome.tracesSent || !outcome.metricsSent {
		t.Errorf("a broken attribute stopped the export: %+v", outcome)
	}
	if !strings.Contains(logged, "OpenTelemetry resource is incomplete") {
		t.Errorf("no warning about the attribute:\n%s", logged)
	}
}

func TestSetupTelemetry_StdioServerFlushesOnASignal(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows cannot send this signal")
	}
	isolateTelemetry(t)
	sink := newOTLPSink(t)
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", sink.server.URL)
	codes := stubExit(t)
	t.Cleanup(func() { signal.Reset(syscall.SIGINT, syscall.SIGTERM) })

	setupTelemetry(runtimeFlags{logger: slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil))})
	server := createMCPServer(quietLogger())
	addAnalyticsTools(server)
	callAnalyticsTools(t, server)
	signalSelf(t, syscall.SIGTERM)

	if code := <-codes; code != 0 {
		t.Errorf("exit code = %d, want 0", code)
	}
	if sent := sink.received(); sent["traces"] == "" || sent["metrics"] == "" {
		t.Error("the process exited before it sent its telemetry")
	}
}
