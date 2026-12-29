package diagrams

import "fmt"

// Common diagram errors with helpful suggestions

// ErrNoNodes is returned when no nodes are found in the diagram.
var ErrNoNodes = NewDiagramError(
	ErrCodeNoNodes,
	"no nodes found in diagram",
).WithSuggestion("Add node definitions like 'A[Label]' or edges like 'A --> B'. Example: flowchart TB\\n    A[Start] --> B[End]")

// ErrEmptyDiagram is returned when the diagram input is empty.
var ErrEmptyDiagram = NewDiagramError(
	ErrCodeEmptyDiagram,
	"diagram input is empty",
).WithSuggestion("Provide Mermaid diagram code starting with 'flowchart TB' or 'sequenceDiagram'")

// ErrMissingFlowchartHeader is returned when the flowchart header is missing.
var ErrMissingFlowchartHeader = NewDiagramError(
	ErrCodeMissingHeader,
	"missing diagram header",
).WithSuggestion("Start your diagram with 'flowchart TB' (top-bottom), 'flowchart LR' (left-right), or 'sequenceDiagram'")

// ErrMissingSequenceHeader is returned when the sequenceDiagram header is missing.
var ErrMissingSequenceHeader = NewDiagramError(
	ErrCodeMissingHeader,
	"not a sequence diagram: missing 'sequenceDiagram' header",
).WithSuggestion("Start your sequence diagram with 'sequenceDiagram' on the first line")

// ErrNoParticipants is returned when no participants are found in a sequence diagram.
var ErrNoParticipants = NewDiagramError(
	ErrCodeNoNodes,
	"no participants found in sequence diagram",
).WithSuggestion("Add participants using 'participant A' or messages like 'A->>B: Hello'")

// ErrTooManyNodes is returned when the diagram exceeds node limits.
func ErrTooManyNodes(count, limit int) *DiagramError {
	return NewDiagramError(
		ErrCodeTooManyNodes,
		fmt.Sprintf("diagram has %d nodes, exceeding limit of %d", count, limit),
	).WithSuggestion("Split the diagram into smaller subgraphs or reduce the number of nodes")
}

// ErrInputTooLarge is returned when the input exceeds size limits.
var ErrInputTooLarge = NewDiagramError(
	ErrCodeInputTooLarge,
	fmt.Sprintf("diagram input exceeds maximum size of %d bytes", MaxDiagramInputSize),
).WithSuggestion("Reduce diagram size or split into multiple smaller diagrams")

// ErrTooManyLinesError is returned when the diagram has too many lines.
func ErrTooManyLinesError(count int) *DiagramError {
	return NewDiagramError(
		ErrCodeTooManyLines,
		fmt.Sprintf("diagram has %d lines, exceeding limit of %d", count, MaxDiagramLines),
	).WithSuggestion("Reduce the number of lines or split into multiple diagrams")
}

// ErrLineTooLongError is returned when a line exceeds the maximum length.
func ErrLineTooLongError(lineNum, length int) *DiagramError {
	return NewDiagramError(
		ErrCodeLineTooLong,
		fmt.Sprintf("line %d has %d characters, exceeding limit of %d", lineNum, length, MaxLineLength),
	).WithLine(lineNum).WithSuggestion("Split long labels or node names into shorter segments")
}

// ErrInvalidNodeShape is returned when an unrecognized shape syntax is used.
func ErrInvalidNodeShape(shape string) *DiagramError {
	return NewDiagramError(
		ErrCodeInvalidShape,
		fmt.Sprintf("unrecognized node shape: %s", shape),
	).WithSuggestion("Use valid shapes: [text] for rectangle, (text) for rounded, {text} for diamond, ((text)) for circle, {{text}} for hexagon")
}

// ErrInvalidEdge is returned when an edge references a non-existent node.
func ErrInvalidEdge(fromID, toID string) *DiagramError {
	return NewDiagramError(
		ErrCodeInvalidEdge,
		fmt.Sprintf("edge references undefined node: %s or %s", fromID, toID),
	).WithSuggestion("Ensure all nodes in edges are defined. Define nodes before using them in edges")
}

// ParseDiagramSyntaxError creates an error for general syntax issues.
func ParseDiagramSyntaxError(line int, content string, reason string) *DiagramError {
	return NewDiagramError(
		ErrCodeInvalidSyntax,
		fmt.Sprintf("syntax error: %s", reason),
	).WithLine(line).WithInput(content).WithSuggestion("Check Mermaid syntax at https://mermaid.js.org/syntax/flowchart.html")
}
