package miro

// Tests for the board export job methods, split out of client_test.go.

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

// checkExportField fails the test when got differs from want.
func checkExportField[T comparable](t *testing.T, name string, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %v, want %v", name, got, want)
	}
}

// The answers below have the shape that Miro documents and that its own client
// (@mirohq/miro-api) reads. Export needs an Enterprise plan, so these have not
// been seen live.

func TestCreateExportJob_Success(t *testing.T) {
	const requestID = "5f1b7e0a-0000-4000-8000-000000000001"
	c, fake := newFakeMiro(t, always(http.StatusOK, `{"jobId":"job123"}`))

	result, err := c.CreateExportJob(t.Context(), CreateExportJobArgs{
		OrgID:     "org123",
		BoardIDs:  []string{"board1", "board2"},
		RequestID: requestID,
		Format:    "html",
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	checkExportField(t, "JobID", result.JobID, "job123")
	checkExportField(t, "RequestID", result.RequestID, requestID)

	sent := fake.only(t)
	checkExportField(t, "method", sent.method, http.MethodPost)
	checkExportField(t, "path", sent.path, "/orgs/org123/boards/export/jobs")
	checkExportField(t, "query", sent.query, "request_id="+requestID)
	want := map[string]any{"boardIds": []any{"board1", "board2"}, "boardFormat": "HTML"}
	if !reflect.DeepEqual(sent.body, want) {
		t.Errorf("sent %v, want %v", sent.body, want)
	}
}

func TestCreateExportJob_ExportsToPDFByDefault(t *testing.T) {
	c, fake := newFakeMiro(t, always(http.StatusOK, `{"jobId":"job123"}`))

	result, err := c.CreateExportJob(t.Context(), CreateExportJobArgs{OrgID: "org123", BoardIDs: []string{"board1"}})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	sent := fake.only(t)
	checkExportField(t, "boardFormat", dig(sent.body, "boardFormat"), any("PDF"))
	checkExportField(t, "query", sent.query, "request_id="+result.RequestID)
}

// TestExportJob_ValidationErrors covers input validation across the export
// job methods; every case must fail with a message naming the problem.
func TestExportJob_ValidationErrors(t *testing.T) {
	client := NewClient(testConfig(), testLogger())
	ctx := context.Background()

	tests := []struct {
		name    string
		call    func() error
		errText string
	}{
		{"create with empty org_id", func() error {
			_, err := client.CreateExportJob(ctx, CreateExportJobArgs{BoardIDs: []string{"board1"}})
			return err
		}, "org_id is required"},
		{"create with empty board_ids", func() error {
			_, err := client.CreateExportJob(ctx, CreateExportJobArgs{OrgID: "org123", BoardIDs: []string{}})
			return err
		}, "board_ids is required"},
		{"create with too many boards", func() error {
			_, err := client.CreateExportJob(ctx, CreateExportJobArgs{OrgID: "org123", BoardIDs: make([]string, 51)})
			return err
		}, "maximum 50 boards"},
		{"create with invalid format", func() error {
			_, err := client.CreateExportJob(ctx, CreateExportJobArgs{OrgID: "org123", BoardIDs: []string{"board1"}, Format: "png"})
			return err
		}, "format must be pdf, svg, or html"},
		{"status with empty org_id", func() error {
			_, err := client.GetExportJobStatus(ctx, GetExportJobStatusArgs{JobID: "job123"})
			return err
		}, "org_id is required"},
		{"status with empty job_id", func() error {
			_, err := client.GetExportJobStatus(ctx, GetExportJobStatusArgs{OrgID: "org123"})
			return err
		}, "job_id is required"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.call()
			if err == nil {
				t.Fatal("expected error")
			}
			if !strings.Contains(err.Error(), tt.errText) {
				t.Errorf("expected error containing %q, got: %v", tt.errText, err)
			}
		})
	}
}

func TestGetExportJobStatus_Success(t *testing.T) {
	c, fake := newFakeMiro(t, always(http.StatusOK, `{"jobStatus":"IN_PROGRESS"}`))

	result, err := c.GetExportJobStatus(t.Context(), GetExportJobStatusArgs{OrgID: "org123", JobID: "job456"})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	checkExportField(t, "path", fake.only(t).path, "/orgs/org123/boards/export/jobs/job456")
	// The whole answer: nothing about progress or dates, which Miro does not send.
	got, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	checkExportField(t, "result", string(got), `{"job_id":"job456","status":"IN_PROGRESS","message":"Export job job456: IN_PROGRESS"}`)
}

func TestGetExportJobResults_Success(t *testing.T) {
	c, fake := newFakeMiro(t, always(http.StatusOK, `{"jobId":"job456","results":[
		{"boardId":"board1","status":"SUCCESS","exportLink":"https://example.com/board1.zip"},
		{"boardId":"board2","status":"ERROR","errorMessage":"board not found","errorType":"FATAL"}
	]}`))

	result, err := c.GetExportJobResults(t.Context(), GetExportJobResultsArgs{OrgID: "org123", JobID: "job456"})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	checkExportField(t, "path", fake.only(t).path, "/orgs/org123/boards/export/jobs/job456/results")
	want := GetExportJobResultsResult{
		JobID: "job456",
		Boards: []ExportedBoard{
			{BoardID: "board1", Status: "SUCCESS", DownloadURL: "https://example.com/board1.zip"},
			{BoardID: "board2", Status: "ERROR", ErrorMessage: "board not found", ErrorType: "FATAL"},
		},
		ExpiresIn: "15 minutes",
		Message:   "1 of 2 board(s) ready for download",
	}
	if !reflect.DeepEqual(result, want) {
		t.Errorf("got  %+v\nwant %+v", result, want)
	}
}

func TestGetExportJobResults_NothingToDownload(t *testing.T) {
	for name, tt := range map[string]struct{ answer, message string }{
		"no results yet":   {`{"jobId":"job456"}`, "miro_get_export_job_status"},
		"every one failed": {`{"jobId":"job456","results":[{"boardId":"board1","status":"ERROR"}]}`, "0 of 1 board(s) ready"},
	} {
		t.Run(name, func(t *testing.T) {
			c, _ := newFakeMiro(t, always(http.StatusOK, tt.answer))

			result, err := c.GetExportJobResults(t.Context(), GetExportJobResultsArgs{OrgID: "org123", JobID: "job456"})

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			checkExportField(t, "ExpiresIn", result.ExpiresIn, "")
			if !strings.Contains(result.Message, tt.message) {
				t.Errorf("message %q lacks %q", result.Message, tt.message)
			}
			if result.Boards == nil {
				t.Error("boards is null in JSON, want a list")
			}
		})
	}
}
