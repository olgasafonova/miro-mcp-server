package miro

import "time"

// =============================================================================
// Board Picture (All Plans)
// =============================================================================

// Picture represents a board's preview image.
type Picture struct {
	ID       string `json:"id,omitempty"`
	ImageURL string `json:"imageUrl,omitempty"`
}

// GetBoardPictureArgs contains parameters for getting a board's picture.
type GetBoardPictureArgs struct {
	BoardID string `json:"board_id" jsonschema:"Board ID to get picture for"`
}

// GetBoardPictureResult contains the board picture URL.
type GetBoardPictureResult struct {
	BoardID  string `json:"board_id"`
	ImageURL string `json:"image_url"`
	Message  string `json:"message"`
}

// =============================================================================
// Export Job Types (Enterprise Only)
// =============================================================================

// CreateExportJobArgs contains parameters for creating a board export job.
type CreateExportJobArgs struct {
	OrgID     string   `json:"org_id" jsonschema:"Organization ID (Enterprise only)"`
	BoardIDs  []string `json:"board_ids" jsonschema:"Board IDs to export (max 50)"`
	RequestID string   `json:"request_id,omitempty" jsonschema:"Unique request ID for idempotency, a UUID (auto-generated if empty)"`
	Format    string   `json:"format,omitempty" jsonschema:"Export format: pdf, svg, or html (default: pdf)"`
}

// CreateExportJobResult contains the created export job details.
type CreateExportJobResult struct {
	JobID     string `json:"job_id"`
	Status    string `json:"status,omitempty"` // not in Miro's answer, so always left out
	RequestID string `json:"request_id"`
	Message   string `json:"message"`
}

// GetExportJobStatusArgs contains parameters for getting export job status.
type GetExportJobStatusArgs struct {
	OrgID string `json:"org_id" jsonschema:"Organization ID"`
	JobID string `json:"job_id" jsonschema:"Export job ID"`
}

// GetExportJobStatusResult contains the export job status.
type GetExportJobStatusResult struct {
	JobID   string `json:"job_id"`
	Status  string `json:"status"` // CREATED, IN_PROGRESS, CANCELLED or FINISHED
	Message string `json:"message"`

	// Not in Miro's answer, so always left out.
	Progress       int       `json:"progress,omitempty"`
	BoardsTotal    int       `json:"boards_total,omitempty"`
	BoardsExported int       `json:"boards_exported,omitempty"`
	CreatedAt      time.Time `json:"created_at,omitzero"`
	FinishedAt     time.Time `json:"finished_at,omitzero"`
}

// GetExportJobResultsArgs contains parameters for getting export job results.
type GetExportJobResultsArgs struct {
	OrgID string `json:"org_id" jsonschema:"Organization ID"`
	JobID string `json:"job_id" jsonschema:"Export job ID"`
}

// ExportedBoard contains export data for a single board.
type ExportedBoard struct {
	BoardID      string `json:"board_id"`
	Status       string `json:"status"`                  // SUCCESS, ERROR, CANCELLED, SCHEDULED or CREATED
	DownloadURL  string `json:"download_url,omitempty"`  // only with SUCCESS
	ErrorMessage string `json:"error_message,omitempty"` // only with ERROR
	ErrorType    string `json:"error_type,omitempty"`    // TEMPORARY, FATAL or UNKNOWN

	// Not in Miro's answer, so always left out.
	BoardName string `json:"board_name,omitempty"`
	ExpiresAt string `json:"expires_at,omitempty"`
	FileSize  int64  `json:"file_size,omitempty"`
	Format    string `json:"format,omitempty"`
}

// GetExportJobResultsResult contains the export job results with download links.
type GetExportJobResultsResult struct {
	JobID     string          `json:"job_id"`
	Status    string          `json:"status,omitempty"` // not in Miro's answer, so always left out
	Boards    []ExportedBoard `json:"boards"`
	ExpiresIn string          `json:"expires_in,omitempty"` // "15 minutes", when there is a link
	Message   string          `json:"message"`
}
