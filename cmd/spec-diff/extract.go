package main

import (
	"fmt"
	"strings"
)

var httpMethods = map[string]bool{"get": true, "post": true, "put": true, "patch": true, "delete": true}

// enumSet is a set of enum values keyed by their repr; nil means the schema
// is not enumerated.
type enumSet map[string]any

func propEnum(p any) enumSet {
	list, ok := asObj(p)["enum"].([]any)
	if !ok {
		return nil
	}
	set := make(enumSet, len(list))
	for _, v := range list {
		set[pyRepr(v)] = v
	}
	return set
}

type param struct {
	in       string
	required bool
	typ      string
	enum     enumSet
}

type endpoint struct {
	summary     string
	tags        []any
	deprecated  bool
	params      map[string]param
	requestBody string
	responses   map[string]string
}

type epKey struct{ method, path string }

func (k epKey) String() string { return k.method + " " + k.path }

func compareEpKey(a, b epKey) int {
	if c := strings.Compare(a.method, b.method); c != 0 {
		return c
	}
	return strings.Compare(a.path, b.path)
}

type schema struct {
	props    map[string]prop
	required map[string]bool
	topEnum  enumSet
}

type prop struct {
	typ  string
	enum enumSet
}

// propSignature returns a comparable string for a property or parameter type:
// type, format, $ref target, array element type, oneOf/anyOf/allOf and
// nullable. Two signatures are equal when a value valid for one is valid for
// the other.
func propSignature(v any) string {
	p, ok := v.(obj)
	if !ok {
		return pyRepr(v)
	}
	if ref, ok := p["$ref"]; ok {
		s := asStr(ref)
		return "ref:" + s[strings.LastIndex(s, "/")+1:]
	}
	if sig, ok := combinatorSignature(p); ok {
		return sig
	}
	return typeSignature(p)
}

func combinatorSignature(p obj) (string, bool) {
	for _, c := range []string{"oneOf", "anyOf", "allOf"} {
		if sub, ok := p[c]; ok {
			list := asList(sub)
			parts := make([]string, len(list))
			for i, s := range list {
				parts[i] = propSignature(s)
			}
			return c + "<" + strings.Join(parts, ",") + ">", true
		}
	}
	return "", false
}

func typeSignature(p obj) string {
	t := p["type"]
	if t == "array" {
		items, ok := p["items"]
		if !ok {
			items = obj{}
		}
		return "array<" + propSignature(items) + ">"
	}
	if props, ok := p["properties"]; ok && t == "object" {
		return "object<" + strings.Join(sortedKeys(asObj(props)), ",") + ">"
	}
	return scalarSignature(p)
}

func scalarSignature(p obj) string {
	sig := "?"
	if t := p["type"]; truthy(t) {
		sig = asStr(t)
		if sig == "" {
			sig = pyRepr(t)
		}
	}
	if f := p["format"]; truthy(f) {
		sig += "(" + fmt.Sprint(f) + ")"
	}
	if truthy(p["nullable"]) {
		sig += "?"
	}
	return sig
}

func jsonSchema(v any) obj {
	return asObj(asObj(asObj(asObj(v)["content"])["application/json"])["schema"])
}

func extractEndpoints(spec obj) map[epKey]endpoint {
	out := map[epKey]endpoint{}
	for path, methods := range asObj(spec["paths"]) {
		for method, details := range asObj(methods) {
			if httpMethods[method] {
				out[epKey{strings.ToUpper(method), path}] = extractEndpoint(asObj(details))
			}
		}
	}
	return out
}

func extractEndpoint(details obj) endpoint {
	ep := endpoint{
		summary:     asStr(details["summary"]),
		tags:        asList(details["tags"]),
		deprecated:  truthy(details["deprecated"]),
		params:      extractParams(details),
		requestBody: none,
		responses:   extractResponses(details),
	}
	if s := jsonSchema(details["requestBody"]); len(s) > 0 {
		ep.requestBody = propSignature(s)
	}
	return ep
}

func extractParams(details obj) map[string]param {
	params := map[string]param{}
	for _, raw := range asList(details["parameters"]) {
		p := asObj(raw)
		name := asStr(p["name"])
		if name == "" { // $ref-only parameters are not inlined and have no name
			continue
		}
		params[name] = extractParam(p)
	}
	return params
}

func extractParam(p obj) param {
	in := none
	if s, ok := p["in"].(string); ok {
		in = s
	}
	sc, ok := p["schema"]
	if !ok {
		sc = obj{}
	}
	return param{in: in, required: truthy(p["required"]), typ: propSignature(sc), enum: propEnum(sc)}
}

// extractResponses maps each 2xx status code to its JSON schema signature.
func extractResponses(details obj) map[string]string {
	out := map[string]string{}
	for code, resp := range asObj(details["responses"]) {
		if !strings.HasPrefix(code, "2") {
			continue
		}
		if s := jsonSchema(resp); len(s) > 0 {
			out[code] = propSignature(s)
		}
	}
	return out
}

func extractSchemas(spec obj) map[string]schema {
	out := map[string]schema{}
	for name, raw := range asObj(asObj(spec["components"])["schemas"]) {
		out[name] = extractSchema(asObj(raw))
	}
	return out
}

func extractSchema(s obj) schema {
	sc := schema{props: map[string]prop{}, required: map[string]bool{}, topEnum: propEnum(s)}
	for name, ps := range asObj(s["properties"]) {
		sc.props[name] = prop{typ: propSignature(ps), enum: propEnum(ps)}
	}
	for _, r := range asList(s["required"]) {
		sc.required[asStr(r)] = true
	}
	return sc
}
