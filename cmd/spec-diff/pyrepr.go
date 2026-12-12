package main

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// none renders an absent value, as the Python original printed it.
const none = "None"

type obj = map[string]any

func asObj(v any) obj {
	m, _ := v.(obj)
	return m
}

func asList(v any) []any {
	list, _ := v.([]any)
	return list
}

func asStr(v any) string {
	s, _ := v.(string)
	return s
}

// truthy follows Python truthiness for decoded JSON values.
func truthy(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case string:
		return x != ""
	case json.Number:
		f, _ := x.Float64()
		return f != 0
	case []any:
		return len(x) > 0
	case obj:
		return len(x) > 0
	}
	return true
}

// pyRepr renders a JSON value the way Python's repr() does.
func pyRepr(v any) string {
	switch x := v.(type) {
	case nil:
		return none
	case bool:
		return pyBool(x)
	case string:
		return pyQuote(x)
	case json.Number:
		return x.String()
	case []any:
		return pyList(x)
	case obj:
		return pyDict(x)
	}
	return fmt.Sprint(v)
}

func pyBool(b bool) string {
	if b {
		return "True"
	}
	return "False"
}

func pyList(list []any) string {
	parts := make([]string, len(list))
	for i, e := range list {
		parts[i] = pyRepr(e)
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

func pyDict(m obj) string {
	keys := sortedKeys(m)
	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = pyQuote(k) + ": " + pyRepr(m[k])
	}
	return "{" + strings.Join(parts, ", ") + "}"
}

func pyStrList(ss []string) string {
	parts := make([]string, len(ss))
	for i, s := range ss {
		parts[i] = pyQuote(s)
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

var pyEscapes = map[rune]string{'\\': `\\`, '\n': `\n`, '\r': `\r`, '\t': `\t`}

// pyQuote quotes a string as Python's repr() does: single quotes unless the
// string holds a single quote and no double quote.
func pyQuote(s string) string {
	quote := '\''
	if strings.ContainsRune(s, '\'') && !strings.ContainsRune(s, '"') {
		quote = '"'
	}
	var b strings.Builder
	b.WriteRune(quote)
	for _, r := range s {
		b.WriteString(pyEscape(r, quote))
	}
	b.WriteRune(quote)
	return b.String()
}

func pyEscape(r, quote rune) string {
	if esc, ok := pyEscapes[r]; ok {
		return esc
	}
	if r == quote {
		return `\` + string(r)
	}
	if r < 0x20 || r == 0x7f {
		return fmt.Sprintf(`\x%02x`, r)
	}
	return string(r)
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

// compareValues orders enum values: numbers numerically, strings by code
// point, anything else by its repr.
func compareValues(a, b any) int {
	an, aIsNum := a.(json.Number)
	bn, bIsNum := b.(json.Number)
	if aIsNum && bIsNum {
		af, _ := an.Float64()
		bf, _ := bn.Float64()
		return cmpFloat(af, bf)
	}
	as, aIsStr := a.(string)
	bs, bIsStr := b.(string)
	if aIsStr && bIsStr {
		return strings.Compare(as, bs)
	}
	return strings.Compare(pyRepr(a), pyRepr(b))
}

func cmpFloat(a, b float64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}
