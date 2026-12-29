package diagrams

import (
	"fmt"
	"strings"
)

// DiagramError represents a diagram parsing or layout error with helpful suggestions.
type DiagramError struct {
	Code       string // Error code for programmatic handling
	Message    string // User-friendly error message
	Suggestion string // Actionable suggestion to fix the error
	Line       int    // Line number where error occurred (0 if unknown)
	Input      string // Relevant input that caused the error
}

// Error implements the error interface.
func (e *DiagramError) Error() string {
	var sb strings.Builder
	sb.WriteString(e.Message)
	if e.Line > 0 {
		sb.WriteString(fmt.Sprintf(" (line %d)", e.Line))
	}
	if e.Suggestion != "" {
		sb.WriteString(". ")
		sb.WriteString(e.Suggestion)
	}
	return sb.String()
}

// Error codes for diagram parsing errors
const (
	ErrCodeNoNodes        = "NO_NODES"
	ErrCodeInvalidSyntax  = "INVALID_SYNTAX"
	ErrCodeMissingHeader  = "MISSING_HEADER"
	ErrCodeEmptyDiagram   = "EMPTY_DIAGRAM"
	ErrCodeInvalidShape   = "INVALID_SHAPE"
	ErrCodeCircularRef    = "CIRCULAR_REFERENCE"
	ErrCodeTooManyNodes   = "TOO_MANY_NODES"
	ErrCodeInvalidEdge    = "INVALID_EDGE"
	ErrCodeUnknownDiagram = "UNKNOWN_DIAGRAM_TYPE"
	ErrCodeInputTooLarge  = "INPUT_TOO_LARGE"
	ErrCodeTooManyLines   = "TOO_MANY_LINES"
	ErrCodeLineTooLong    = "LINE_TOO_LONG"
)

// NewDiagramError creates a new DiagramError with the given code and message.
func NewDiagramError(code, message string) *DiagramError {
	return &DiagramError{
		Code:    code,
		Message: message,
	}
}

// WithSuggestion adds a suggestion to the error.
func (e *DiagramError) WithSuggestion(suggestion string) *DiagramError {
	e.Suggestion = suggestion
	return e
}

// WithLine adds line number information to the error.
func (e *DiagramError) WithLine(line int) *DiagramError {
	e.Line = line
	return e
}

// WithInput adds the input that caused the error.
func (e *DiagramError) WithInput(input string) *DiagramError {
	// Truncate long inputs
	if chars := []rune(input); len(chars) > 50 {
		input = string(chars[:47]) + "..."
	}
	e.Input = input
	return e
}
