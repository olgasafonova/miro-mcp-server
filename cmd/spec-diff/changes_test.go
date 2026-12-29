package main

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// diffReport runs the command on two specs and returns its report.
func diffReport(t *testing.T, base, cur string) string {
	t.Helper()
	var out, errOut bytes.Buffer
	code := run([]string{writeSpec(t, "base.json", base), writeSpec(t, "cur.json", cur)}, &out, &errOut)
	if code != 1 {
		t.Fatalf("exit = %d, want 1 (stderr %q)", code, errOut.String())
	}
	return out.String()
}

// operation wraps the fields of one operation in a spec with a single path.
func operation(fields string) string {
	return `{"paths": {"/v2/x": {"get": {` + fields + `}}}}`
}

// schemaX wraps the fields of one schema in a spec that only has that schema.
func schemaX(fields string) string {
	return `{"components": {"schemas": {"X": {` + fields + `}}}}`
}

// TestRunClassifiesOneChange pins which class each kind of change lands in. A
// breaking change filed as additive would be shipped without a look.
func TestRunClassifiesOneChange(t *testing.T) {
	body := func(schema string) string {
		return `"content": {"application/json": {"schema": ` + schema + `}}`
	}
	tests := []struct {
		name, base, cur string
		class           string
		want            string
	}{
		{"endpoint deprecated", operation(``), operation(`"deprecated": true`),
			"Additive", "deprecated: False -> True"},
		{"deprecation withdrawn", operation(`"deprecated": true`), operation(``),
			"Breaking", "deprecated: True -> False"},
		{"request body added", operation(``), operation(`"requestBody": {` + body(`{"$ref": "#/x/Y"}`) + `}`),
			"Breaking", "request body schema: None -> ref:Y"},
		{"response type changed", operation(`"responses": {"200": {` + body(`{"type": "string"}`) + `}}`), operation(`"responses": {"200": {}, "404": {` + body(`{"type": "string"}`) + `}}`),
			"Breaking", "response 200 schema: string -> None"},
		{"tags changed", operation(`"tags": ["A"]`), operation(`"tags": ["B"]`),
			"Cosmetic", "tags: ['A'] -> ['B']"},
		{"parameter removed", operation(`"parameters": [{"name": "limit"}]`), operation(`"parameters": [{"$ref": "#/p/Cursor"}]`),
			"Breaking", "removed param `limit`"},
		{"optional parameter added", operation(``), operation(`"parameters": [{"name": "limit", "in": "query"}]`),
			"Additive", "new param `limit` (query, ?, required=False)"},
		{"parameter becomes required", operation(`"parameters": [{"name": "limit"}]`), operation(`"parameters": [{"name": "limit", "required": true}]`),
			"Breaking", "param `limit` required: False -> True"},
		{"parameter becomes optional", operation(`"parameters": [{"name": "limit", "required": true}]`), operation(`"parameters": [{"name": "limit", "required": false}]`),
			"Additive", "param `limit` required: True -> False"},
		{"property becomes required", schemaX(`"required": []`), schemaX(`"required": ["id"]`),
			"Breaking", "newly required properties: ['id']"},
		{"property removed", schemaX(`"properties": {"id": {"type": "string"}}`), schemaX(``),
			"Breaking", "removed property `id`: was string"},
		{"property type changed", schemaX(`"properties": {"id": {"type": "string"}}`), schemaX(`"properties": {"id": {"type": ["string", "null"]}}`),
			"Breaking", "property `id` type: string -> ['string', 'null']"},
		{"property becomes an enum", schemaX(`"properties": {"id": {"type": "string"}}`), schemaX(`"properties": {"id": {"type": "string", "enum": ["a"]}}`),
			"Additive", "property `id` new enum values: ['a']"},
		{"numbers sort by value", schemaX(`"enum": [1]`), schemaX(`"enum": [1, 10, 9, 2]`),
			"Additive", "new top-level enum values: [2, 9, 10]"},
		{"texts sort by letter", schemaX(`"enum": ["a"]`), schemaX(`"enum": ["a", "c", "b"]`),
			"Additive", "new top-level enum values: ['b', 'c']"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			report := diffReport(t, tt.base, tt.cur)
			if !strings.Contains(report, "- "+tt.want) {
				t.Errorf("report lacks %q:\n%s", tt.want, report)
			}
			for _, class := range []string{"Breaking", "Additive", "Cosmetic"} {
				if got := strings.Contains(report, class+" changes"); got != (class == tt.class) {
					t.Errorf("listed under %s changes: %v, want the class %s only:\n%s", class, got, tt.class, report)
				}
			}
		})
	}
}

func TestRunNamesTheFileItCannotRead(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{writeSpec(t, "base.json", "{}"), "/nonexistent.json"}, &out, &errOut); code != 2 {
		t.Errorf("exit = %d, want 2", code)
	}
	if !strings.Contains(errOut.String(), "/nonexistent.json") {
		t.Errorf("stderr does not name the file: %q", errOut.String())
	}
}

func TestRunListsStandardEndpoints(t *testing.T) {
	report := diffReport(t, `{}`, operation(`"summary": "Get X"`))
	if want := "### Standard\n\n| Method | Path | Summary |\n|--------|------|---------|\n| GET | `/v2/x` | Get X |"; !strings.Contains(report, want) {
		t.Errorf("report lacks %q:\n%s", want, report)
	}
}

func TestCompareEpKey_MethodThenPath(t *testing.T) {
	get, post := epKey{"GET", "/z"}, epKey{"POST", "/a"}
	if compareEpKey(get, post) >= 0 || compareEpKey(post, epKey{"POST", "/b"}) >= 0 {
		t.Error("endpoints should sort by method first, then by path")
	}
}

func TestPyRepr_MatchesPython(t *testing.T) {
	cases := map[string]string{
		`null`:                             "None",
		`false`:                            "False",
		`1.50`:                             "1.50",
		`["a", null, 2]`:                   "['a', None, 2]",
		`{"b": {"c": true}, "a": "it's"}`:  `{'a': "it's", 'b': {'c': True}}`,
		`"bell \u0007 and delete \u007f."`: `'bell \x07 and delete \x7f.'`,
	}
	for in, want := range cases {
		if got := pyRepr(decode(t, in)); got != want {
			t.Errorf("pyRepr(%s) = %s, want %s", in, got, want)
		}
	}
	if got := pyRepr(7); got != "7" { // not a JSON type, but it must not vanish
		t.Errorf("pyRepr(7) = %s, want 7", got)
	}
}

func TestTruthy_MatchesPython(t *testing.T) {
	for in, want := range map[string]bool{
		`null`: false, `false`: false, `""`: false, `0`: false, `0.0`: false, `[]`: false, `{}`: false,
		`true`: true, `"no"`: true, `-1`: true, `[0]`: true, `{"a": null}`: true,
	} {
		if got := truthy(decode(t, in)); got != want {
			t.Errorf("truthy(%s) = %v, want %v", in, got, want)
		}
	}
	if !truthy(struct{}{}) {
		t.Error("a value of any other type counts as true")
	}
}

func TestCompareValues(t *testing.T) {
	small, large := decode(t, `2`), decode(t, `10`)
	if compareValues(small, large) >= 0 || compareValues(large, small) <= 0 {
		t.Error("2 should sort before 10")
	}
	number, text := small, decode(t, `"a"`)
	if compareValues(text, number) >= 0 || compareValues(number, text) <= 0 {
		t.Error("'a' should sort before 2: its repr starts with a quote")
	}
	if compareValues(number, number) != 0 {
		t.Error("a value should equal itself")
	}
}

func decode(t *testing.T, in string) any {
	t.Helper()
	var v any
	dec := json.NewDecoder(strings.NewReader(in))
	dec.UseNumber()
	if err := dec.Decode(&v); err != nil {
		t.Fatal(err)
	}
	return v
}

func TestMain_ExitsWithTheResultOfRun(t *testing.T) {
	savedArgs := os.Args
	os.Args = []string{"spec-diff"}
	got := -1
	exit = func(code int) { got = code }
	t.Cleanup(func() { os.Args, exit = savedArgs, os.Exit })

	main()
	if got != 2 {
		t.Errorf("exit code = %d, want 2 without arguments", got)
	}
}
