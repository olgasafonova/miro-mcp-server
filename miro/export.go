package miro

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/google/uuid"
)

// =============================================================================
// Board Picture (All Plans)
// =============================================================================

// GetBoardPicture retrieves the preview image URL for a board.
// This works for all Miro plans and provides a thumbnail of the board.
func (c *Client) GetBoardPicture(ctx context.Context, args GetBoardPictureArgs) (GetBoardPictureResult, error) {
	if err := ValidateBoardID(args.BoardID); err != nil {
		return GetBoardPictureResult{}, err
	}

	// Get board details (which includes the picture)
	board, err := c.GetBoard(ctx, GetBoardArgs(args))
	if err != nil {
		return GetBoardPictureResult{}, fmt.Errorf("failed to get board: %w", err)
	}

	imageURL := ""
	if board.Picture != nil && board.Picture.ImageURL != "" {
		imageURL = board.Picture.ImageURL
	}

	if imageURL == "" {
		return GetBoardPictureResult{
			BoardID:  args.BoardID,
			ImageURL: "",
			Message:  "Board has no picture available",
		}, nil
	}

	return GetBoardPictureResult{
		BoardID:  args.BoardID,
		ImageURL: imageURL,
		Message:  "Board picture URL retrieved successfully",
	}, nil
}

// =============================================================================
// Export Jobs (Enterprise Only)
// =============================================================================

// validateCreateExportJobArgs checks the org ID, board count cap, and each
// board ID before an export job is created.
func validateCreateExportJobArgs(args CreateExportJobArgs) error {
	if err := ValidateOrgID(args.OrgID); err != nil {
		return fmt.Errorf("%w (Enterprise feature)", err)
	}
	if len(args.BoardIDs) == 0 {
		return fmt.Errorf("board_ids is required (at least one board)")
	}
	if len(args.BoardIDs) > 50 {
		return fmt.Errorf("maximum 50 boards per export job")
	}
	return validateExportBoardIDs(args.BoardIDs)
}

// validateExportBoardIDs validates every board ID in an export request.
func validateExportBoardIDs(boardIDs []string) error {
	for i, boardID := range boardIDs {
		if err := ValidateBoardID(boardID); err != nil {
			return fmt.Errorf("board_ids[%d]: %w", i, err)
		}
	}
	return nil
}

// exportRequestID returns the supplied request ID, or generates one.
func exportRequestID(requestID string) string {
	if requestID == "" {
		return uuid.New().String()
	}
	return requestID
}

// resolveExportFormat applies the default export format and rejects
// unsupported values.
func resolveExportFormat(format string) (string, error) {
	switch format {
	case "":
		return "pdf", nil
	case "pdf", "svg", "html":
		return format, nil
	default:
		return "", fmt.Errorf("format must be pdf, svg, or html")
	}
}

// CreateExportJob creates an export job for one or more boards.
// This is an Enterprise-only feature requiring the boards:export scope.
// Up to 50 boards can be exported in a single job.
func (c *Client) CreateExportJob(ctx context.Context, args CreateExportJobArgs) (CreateExportJobResult, error) {
	if err := validateCreateExportJobArgs(args); err != nil {
		return CreateExportJobResult{}, err
	}

	requestID := exportRequestID(args.RequestID)

	format, err := resolveExportFormat(args.Format)
	if err != nil {
		return CreateExportJobResult{}, err
	}

	reqBody := map[string]interface{}{
		"boardIds":    args.BoardIDs,
		"boardFormat": strings.ToUpper(format),
	}

	path := fmt.Sprintf("/orgs/%s/boards/export/jobs?request_id=%s", args.OrgID, url.QueryEscape(requestID))
	respBody, err := c.request(ctx, http.MethodPost, path, reqBody)
	if err != nil {
		return CreateExportJobResult{}, fmt.Errorf("failed to create export job (requires Enterprise plan): %w", err)
	}

	var resp struct {
		JobID string `json:"jobId"`
	}
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return CreateExportJobResult{}, fmt.Errorf("failed to parse response: %w", err)
	}

	return CreateExportJobResult{
		JobID:     resp.JobID,
		RequestID: requestID,
		Message:   fmt.Sprintf("Export job created for %d board(s)", len(args.BoardIDs)),
	}, nil
}

// GetExportJobStatus retrieves the status of an export job.
// This is an Enterprise-only feature.
func (c *Client) GetExportJobStatus(ctx context.Context, args GetExportJobStatusArgs) (GetExportJobStatusResult, error) {
	if err := ValidateOrgID(args.OrgID); err != nil {
		return GetExportJobStatusResult{}, err
	}
	if args.JobID == "" {
		return GetExportJobStatusResult{}, fmt.Errorf("job_id is required")
	}

	path := fmt.Sprintf("/orgs/%s/boards/export/jobs/%s", args.OrgID, args.JobID)
	respBody, err := c.request(ctx, http.MethodGet, path, nil)
	if err != nil {
		return GetExportJobStatusResult{}, fmt.Errorf("failed to get export job status: %w", err)
	}

	var resp struct {
		JobStatus string `json:"jobStatus"`
	}
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return GetExportJobStatusResult{}, fmt.Errorf("failed to parse response: %w", err)
	}

	return GetExportJobStatusResult{
		JobID:   args.JobID,
		Status:  resp.JobStatus,
		Message: fmt.Sprintf("Export job %s: %s", args.JobID, resp.JobStatus),
	}, nil
}

// GetExportJobResults retrieves the download links for a completed export job.
// This is an Enterprise-only feature.
// Download links are valid for 15 minutes; call again to regenerate if expired.
func (c *Client) GetExportJobResults(ctx context.Context, args GetExportJobResultsArgs) (GetExportJobResultsResult, error) {
	if err := ValidateOrgID(args.OrgID); err != nil {
		return GetExportJobResultsResult{}, err
	}
	if args.JobID == "" {
		return GetExportJobResultsResult{}, fmt.Errorf("job_id is required")
	}

	path := fmt.Sprintf("/orgs/%s/boards/export/jobs/%s/results", args.OrgID, args.JobID)
	respBody, err := c.request(ctx, http.MethodGet, path, nil)
	if err != nil {
		return GetExportJobResultsResult{}, fmt.Errorf("failed to get export job results: %w", err)
	}

	var resp struct {
		Results []struct {
			BoardID      string `json:"boardId"`
			Status       string `json:"status"`
			ExportLink   string `json:"exportLink"`
			ErrorMessage string `json:"errorMessage"`
			ErrorType    string `json:"errorType"`
		} `json:"results"`
	}
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return GetExportJobResultsResult{}, fmt.Errorf("failed to parse response: %w", err)
	}

	boards := make([]ExportedBoard, len(resp.Results))
	ready := 0
	for i, b := range resp.Results {
		boards[i] = ExportedBoard{
			BoardID:      b.BoardID,
			Status:       b.Status,
			DownloadURL:  b.ExportLink,
			ErrorMessage: b.ErrorMessage,
			ErrorType:    b.ErrorType,
		}
		if b.ExportLink != "" {
			ready++
		}
	}
	return summarizeExport(args.JobID, boards, ready), nil
}

// summarizeExport builds the result for an export in which ready of the boards
// have a download link.
func summarizeExport(jobID string, boards []ExportedBoard, ready int) GetExportJobResultsResult {
	result := GetExportJobResultsResult{
		JobID:   jobID,
		Boards:  boards,
		Message: fmt.Sprintf("%d of %d board(s) ready for download", ready, len(boards)),
	}
	if ready > 0 {
		result.ExpiresIn = "15 minutes"
	}
	if len(boards) == 0 {
		result.Message = "No results yet. Check the job with miro_get_export_job_status."
	}
	return result
}
