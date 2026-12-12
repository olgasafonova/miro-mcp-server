package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const baseSpec = `{
  "paths": {
    "/v2/boards": {"get": {"summary": "List boards", "tags": ["Boards"],
      "parameters": [{"name": "limit", "in": "query", "schema": {"type": "string", "enum": ["a", "b"]}}],
      "responses": {"200": {"content": {"application/json": {"schema": {"$ref": "#/components/schemas/BoardList"}}}}}}},
    "/v2/orgs/{org_id}": {"get": {"summary": "Get org"}}
  },
  "components": {"schemas": {
    "BoardList": {"type": "object", "required": ["data"], "properties": {"data": {"type": "array", "items": {"$ref": "#/components/schemas/Board"}}}},
    "Board": {"type": "object", "properties": {"id": {"type": "string"}}}
  }}
}`

const curSpec = `{
  "paths": {
    "/v2/boards": {"get": {"summary": "List all boards", "tags": ["Boards"],
      "parameters": [
        {"name": "limit", "in": "query", "schema": {"type": "integer", "enum": ["b", "c"]}},
        {"name": "team_id", "in": "query", "required": true, "schema": {"type": "string"}}],
      "responses": {"200": {"content": {"application/json": {"schema": {"$ref": "#/components/schemas/BoardList"}}}}}}},
    "/v2-experimental/spaces": {"get": {"summary": "List spaces"}}
  },
  "components": {"schemas": {
    "BoardList": {"type": "object", "properties": {"data": {"type": "array", "items": {"$ref": "#/components/schemas/Board"}}, "total": {"type": "integer", "format": "int64", "nullable": true}}},
    "Space": {"type": "object"}
  }}
}`

func writeSpec(t *testing.T, name, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestRunReportsEveryChangeClass(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{writeSpec(t, "base.json", baseSpec), writeSpec(t, "cur.json", curSpec)}, &out, &errOut)
	if code != 1 {
		t.Fatalf("exit = %d, want 1 (stderr %q)", code, errOut.String())
	}
	report := out.String()
	for _, want := range []string{
		"**Summary:** 3 breaking, 4 additive, 1 cosmetic.",
		"### Enterprise\n\n| Method | Path | Summary |\n|--------|------|---------|\n| GET | `/v2/orgs/{org_id}` | Get org |",
		"### Experimental\n\n| Method | Path | Summary |\n|--------|------|---------|\n| GET | `/v2-experimental/spaces` | List spaces |",
		"- `Board`\n",
		"- `Space`\n",
		"- param `limit` type: string -> integer",
		"- param `limit` removed enum values: ['a']",
		"- param `limit` new enum values: ['c']",
		"- new param `team_id` (query, string, required=True)",
		"- new property `total`: integer(int64)?",
		"- no-longer-required properties: ['data']",
		"  - summary: 'List boards' -> 'List all boards'",
	} {
		if !strings.Contains(report, want) {
			t.Errorf("report lacks %q\n---\n%s", want, report)
		}
	}
}

func TestRunNoChanges(t *testing.T) {
	path := writeSpec(t, "spec.json", baseSpec)
	var out, errOut bytes.Buffer
	if code := run([]string{path, path}, &out, &errOut); code != 0 {
		t.Fatalf("exit = %d, want 0", code)
	}
	if got, want := out.String(), "# Miro API Spec Diff Report\n\nNo changes detected.\n\n"; got != want {
		t.Errorf("report = %q, want %q", got, want)
	}
}

func TestRunInputErrorsExitTwo(t *testing.T) {
	bad := writeSpec(t, "bad.json", "{not json")
	cases := [][]string{{}, {"a"}, {"/nonexistent.json", bad}, {bad, bad}}
	for _, args := range cases {
		var out, errOut bytes.Buffer
		if code := run(args, &out, &errOut); code != 2 {
			t.Errorf("run(%q) = %d, want 2", args, code)
		}
	}
}

func TestPropSignature(t *testing.T) {
	cases := map[string]string{
		`{"$ref": "#/components/schemas/Board"}`:                      "ref:Board",
		`{"type": "array", "items": {"type": "string"}}`:              "array<string>",
		`{"type": "array"}`:                                           "array<?>",
		`{"oneOf": [{"type": "string"}, {"$ref": "#/x/Y"}]}`:          "oneOf<string,ref:Y>",
		`{"type": "object", "properties": {"b": {}, "a": {}}}`:        "object<a,b>",
		`{"type": "string", "format": "date-time", "nullable": true}`: "string(date-time)?",
		`{}`:   "?",
		`true`: "True",
	}
	for in, want := range cases {
		var v any
		dec := json.NewDecoder(strings.NewReader(in))
		dec.UseNumber()
		if err := dec.Decode(&v); err != nil {
			t.Fatal(err)
		}
		if got := propSignature(v); got != want {
			t.Errorf("propSignature(%s) = %q, want %q", in, got, want)
		}
	}
}

func TestPyQuote(t *testing.T) {
	cases := map[string]string{
		"plain":         `'plain'`,
		"it's":          `"it's"`,
		`say "hi" it's`: `'say "hi" it\'s'`,
		"a\nb\\c":       `'a\nb\\c'`,
	}
	for in, want := range cases {
		if got := pyQuote(in); got != want {
			t.Errorf("pyQuote(%q) = %s, want %s", in, got, want)
		}
	}
}
