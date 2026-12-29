package audit

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Failure paths of the file logger. An audit log that loses an event must say
// so, which is why each of these checks the returned error and not just that
// nothing panicked.

var errDiskFull = errors.New("disk full")

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errDiskFull }

// unwritableEvent can't be turned into JSON.
func unwritableEvent() Event {
	return Event{ID: "bad", Tool: "miro_test", Input: map[string]interface{}{"ch": make(chan int)}}
}

// readOnlyDir returns a folder that no file can be created in.
func readOnlyDir(t *testing.T) string {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("root can write to a read-only folder")
	}
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o500); err != nil { //nolint:gosec // G302: a folder needs the execute bit to be listed
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) }) //nolint:gosec // G302: restore so the temp folder can be removed
	return dir
}

func wantErr(t *testing.T, err error, text string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), text) {
		t.Errorf("got %v, want an error containing %q", err, text)
	}
}

func TestNewFileLogger_CannotCreateTheFile(t *testing.T) {
	_, err := NewFileLogger(fileTestConfig(readOnlyDir(t)))
	wantErr(t, err, "failed to open audit log file")
}

func TestFileLogger_ReportsAnEventItCannotEncode(t *testing.T) {
	config := fileTestConfig(t.TempDir())
	config.BufferSize = 0
	logger := newFileTestLogger(t, config)
	defer logger.Close()

	wantErr(t, logger.Log(context.Background(), unwritableEvent()), "failed to marshal event")
}

func TestFileLogger_BufferedEventThatCannotBeWritten(t *testing.T) {
	config := fileTestConfig(t.TempDir())
	config.BufferSize = 10
	logger := newFileTestLogger(t, config)
	ctx := context.Background()

	if err := logger.Log(ctx, unwritableEvent()); err != nil {
		t.Fatalf("buffering should not fail: %v", err)
	}

	_, err := logger.Query(ctx, QueryOptions{})
	wantErr(t, err, "failed to flush buffered events before query")
	wantErr(t, logger.Flush(ctx), "failed to marshal event")
	wantErr(t, logger.Close(), "failed to marshal event")
}

func TestFileLogger_DiskFull(t *testing.T) {
	event := Event{ID: "1", Tool: "miro_test"}
	line, err := json.Marshal(event)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name   string
		buffer int
		want   string
	}{
		// A buffer smaller than the event fails while the event is written; one
		// of exactly its size fails on the newline after it.
		{"while writing the event", 16, "failed to write event"},
		{"on the newline", len(line), "failed to terminate event line"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger := newFileTestLogger(t, fileTestConfig(t.TempDir()))
			defer logger.Close()
			logger.writer = bufio.NewWriterSize(failingWriter{}, tt.buffer)

			err := logger.writeEvent(event)

			wantErr(t, err, tt.want)
			if !errors.Is(err, errDiskFull) {
				t.Errorf("%v doesn't wrap the cause", err)
			}
		})
	}
}

func TestFileLogger_Rotation(t *testing.T) {
	config := fileTestConfig(t.TempDir())
	config.BufferSize = 0
	config.MaxSizeBytes = 1 // every event is over the limit
	logger := newFileTestLogger(t, config)
	ctx := context.Background()

	for _, id := range []string{"1", "2"} {
		if err := logger.Log(ctx, Event{ID: id, Tool: "miro_test"}); err != nil {
			t.Fatal(err)
		}
	}
	res, err := logger.Query(ctx, QueryOptions{})
	if err != nil || res.Total != 2 {
		t.Fatalf("after rotating: %+v, %v; want both events", res, err)
	}

	if err := os.RemoveAll(config.Path); err != nil {
		t.Fatal(err)
	}
	wantErr(t, logger.Log(ctx, Event{ID: "3", Tool: "miro_test"}), "failed to open audit log file")
}

func TestFileLogger_QueryPagesAndSkipsUnreadableContent(t *testing.T) {
	config := fileTestConfig(t.TempDir())
	config.BufferSize = 10 // the query has to flush these first
	logger := newFileTestLogger(t, config)
	defer logger.Close()
	ctx := context.Background()
	for _, id := range []string{"1", "2", "3"} {
		if err := logger.Log(ctx, Event{ID: id, Tool: "miro_test"}); err != nil {
			t.Fatal(err)
		}
	}
	addUnreadableContent(t, config.Path)

	res, err := logger.Query(ctx, QueryOptions{Offset: 1, Limit: 1})

	if err != nil {
		t.Fatal(err)
	}
	if res.Total != 3 || !res.HasMore {
		t.Errorf("total %d, more %v; want 3, true", res.Total, res.HasMore)
	}
	if len(res.Events) != 1 {
		t.Errorf("got %d events, want the limit of 1", len(res.Events))
	}
}

// addUnreadableContent puts files next to the logs that a query must skip.
func addUnreadableContent(t *testing.T, dir string) {
	t.Helper()
	for name, content := range map[string]string{"notes.txt": "{}", "audit-torn.jsonl": "{\"id\": \"to\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	// Listed like a log file, but opening it fails.
	if err := os.Symlink(filepath.Join(dir, "gone"), filepath.Join(dir, "audit-link.jsonl")); err != nil {
		t.Fatal(err)
	}
}

func TestFileLogger_WithoutAFolder(t *testing.T) {
	logger := &FileLogger{config: Config{Path: filepath.Join(t.TempDir(), "missing"), RetentionDays: 1}}

	logger.cleanupOldFiles() // nothing to clean, and nothing to report

	if err := logger.Flush(context.Background()); err != nil {
		t.Errorf("flushing a logger that never opened a file: %v", err)
	}
}

func TestSanitizeInput_Nil(t *testing.T) {
	if got := SanitizeInput(nil); got != nil {
		t.Errorf("got %v, want nil", got)
	}
}
