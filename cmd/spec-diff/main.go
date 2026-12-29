// Command spec-diff compares two Miro OpenAPI specs and reports
// behavior-affecting differences as Markdown.
//
// Usage:
//
//	go run ./cmd/spec-diff <baseline.json> <current.json>
//
// Every change is classified as Breaking, Additive or Cosmetic, and the report
// lists the highest-impact items first.
//
// Breaking: a change that may make existing tools malfunction without code
// changes (removed endpoint, schema or property, narrowed type, removed enum
// value, newly required field or parameter, type or $ref change).
//
// Additive: new endpoint, schema, optional property or parameter, or enum
// value. Safe for existing callers; may unlock new tools.
//
// Cosmetic: tag or summary churn, collapsed at the bottom of the report.
//
// Exit codes: 0 no change, 1 changes found (the api-tracking workflow files
// an issue), 2 usage or input error.
//
// Value renderings (lists, quoted strings, True/False/None) match the Python
// script this replaced, so issue bodies read the same as before.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
)

// loadSpec decodes a spec, keeping numbers as their literal text.
func loadSpec(path string) (obj, error) {
	data, err := os.ReadFile(path) //nolint:gosec // G703: spec path is the operator's own CLI argument
	if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var spec obj
	if err := dec.Decode(&spec); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return spec, nil
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) != 2 {
		fmt.Fprintln(stderr, "Usage: spec-diff <baseline.json> <current.json>")
		return 2
	}
	base, err := loadSpec(args[0])
	if err != nil {
		fmt.Fprintln(stderr, "spec-diff:", err)
		return 2
	}
	cur, err := loadSpec(args[1])
	if err != nil {
		fmt.Fprintln(stderr, "spec-diff:", err)
		return 2
	}
	d := computeDiff(base, cur)
	fmt.Fprint(stdout, formatReport(d))
	if d.total() > 0 {
		return 1
	}
	return 0
}

// exit ends the process. Tests replace it so that they can call main.
var exit = os.Exit

func main() {
	exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
