package main

import (
	"bytes"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// =============================================================================
// Audit log tests that need main's setup or the real server process. The
// logger itself is tested in miro/audit.
// =============================================================================

func TestInitAuditLogger_WarnsAboutASettingThatNeverWorked(t *testing.T) {
	t.Setenv("MIRO_AUDIT_PATH", "")
	t.Setenv("MIRO_AUDIT_FILE", "/var/log/miro-mcp/audit.jsonl")

	var logged bytes.Buffer
	defer initAuditLogger(slog.New(slog.NewTextHandler(&logged, nil))).Close()

	if !strings.Contains(logged.String(), "set MIRO_AUDIT_PATH") {
		t.Errorf("log does not name the setting that works:\n%s", logged.String())
	}
}

func TestServer_KeepsAuditRecordsWhenKilled(t *testing.T) {
	folder := t.TempDir()
	command, session := startServer(t, "MIRO_AUDIT_PATH="+folder)

	const calls = 3
	for range calls {
		// Without a token the call fails before it reaches the network. It is
		// recorded all the same.
		if _, err := session.CallTool(t.Context(), &mcp.CallToolParams{
			Name:      "miro_get_board",
			Arguments: map[string]any{"board_id": "uXjVexample="},
		}); err != nil {
			t.Fatalf("calling the tool: %v", err)
		}
	}

	// A killed server cannot save anything on its way out.
	if err := command.Process.Kill(); err != nil {
		t.Fatalf("killing the server: %v", err)
	}
	_ = session.Wait()

	files, err := filepath.Glob(filepath.Join(folder, "audit-*.jsonl"))
	if err != nil || len(files) != 1 {
		t.Fatalf("audit files = %v (error %v), want one file", files, err)
	}
	saved, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatalf("reading the audit file: %v", err)
	}
	if got := bytes.Count(saved, []byte("\n")); got != calls {
		t.Errorf("audit file holds %d records, want %d", got, calls)
	}
}
