package main

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestNewLogger_Level(t *testing.T) {
	tests := []struct {
		name    string
		verbose bool
		setting string
		want    slog.Level
	}{
		{"nothing set", false, "", slog.LevelInfo},
		{"debug", false, "debug", slog.LevelDebug},
		{"info", false, "info", slog.LevelInfo},
		{"warn", false, "warn", slog.LevelWarn},
		{"error", false, "error", slog.LevelError},
		{"capitals", false, "ERROR", slog.LevelError},
		{"unknown value", false, "loud", slog.LevelInfo},
		{"verbose alone", true, "", slog.LevelDebug},
		{"verbose wins over the setting", true, "error", slog.LevelDebug},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger := newLogger(io.Discard, tt.verbose, tt.setting)

			if !logger.Enabled(t.Context(), tt.want) {
				t.Errorf("%v is not logged, want it logged", tt.want)
			}
			if below := tt.want - 1; logger.Enabled(t.Context(), below) {
				t.Errorf("%v is logged, want nothing below %v", below, tt.want)
			}
		})
	}
}

func TestNewLogger_WarnsAboutAnUnknownLevel(t *testing.T) {
	var logged bytes.Buffer
	newLogger(&logged, false, "loud")

	if got := logged.String(); !strings.Contains(got, "level=WARN") || !strings.Contains(got, "value=loud") {
		t.Errorf("logged %q, want a warning that names the value", got)
	}
}

func TestServer_FollowsTheLogLevelSetting(t *testing.T) {
	for setting, wantInfo := range map[string]bool{"info": true, "error": false} {
		t.Run(setting, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()

			var logged bytes.Buffer
			// The server gets no input, so it stops as soon as it has started.
			command := exec.CommandContext(ctx, os.Args[0])
			command.Env = []string{runAsServer + "=1", "HOME=" + t.TempDir(), "MIRO_LOG_LEVEL=" + setting}
			command.Stderr = &logged
			if err := command.Run(); err != nil {
				t.Fatalf("running the server: %v\n%s", err, logged.String())
			}

			if got := strings.Contains(logged.String(), "level=INFO"); got != wantInfo {
				t.Errorf("INFO lines logged = %v, want %v:\n%s", got, wantInfo, logged.String())
			}
		})
	}
}
