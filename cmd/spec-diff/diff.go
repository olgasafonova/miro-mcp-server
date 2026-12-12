package main

import (
	"fmt"
	"slices"
	"strings"
)

type buckets struct{ breaking, additive, cosmetic []string }

// add files msg as breaking or additive.
func (b *buckets) add(isBreaking bool, msg string) {
	if isBreaking {
		b.breaking = append(b.breaking, msg)
	} else {
		b.additive = append(b.additive, msg)
	}
}

func (b *buckets) any() bool {
	return len(b.breaking)+len(b.additive)+len(b.cosmetic) > 0
}

// enumChange files removed values as breaking and added values as additive.
// removedLabel and addedLabel open the two messages.
func (b *buckets) enumChange(removedLabel, addedLabel string, oldE, newE enumSet) {
	if enumEqual(oldE, newE) {
		return
	}
	if removed := diffValues(oldE, newE); removed != "[]" {
		b.breaking = append(b.breaking, removedLabel+removed)
	}
	if added := diffValues(newE, oldE); added != "[]" {
		b.additive = append(b.additive, addedLabel+added)
	}
}

func enumEqual(a, b enumSet) bool {
	if (a == nil) != (b == nil) || len(a) != len(b) {
		return false
	}
	for k := range a {
		if _, ok := b[k]; !ok {
			return false
		}
	}
	return true
}

// diffValues renders the sorted values in a but not in b as a Python list.
func diffValues(a, b enumSet) string {
	var vals []any
	for k, v := range a {
		if _, ok := b[k]; !ok {
			vals = append(vals, v)
		}
	}
	slices.SortFunc(vals, compareValues)
	return pyList(vals)
}

func diffEndpoint(o, n endpoint) buckets {
	var b buckets
	diffEndpointMeta(&b, o, n)
	for _, name := range unionKeys(o.params, n.params) {
		diffParam(&b, name, pairOf(o.params, n.params, name))
	}
	return b
}

func diffEndpointMeta(b *buckets, o, n endpoint) {
	if o.deprecated != n.deprecated {
		b.add(!n.deprecated, fmt.Sprintf("deprecated: %s -> %s", pyBool(o.deprecated), pyBool(n.deprecated)))
	}
	if o.requestBody != n.requestBody {
		b.breaking = append(b.breaking, fmt.Sprintf("request body schema: %s -> %s", o.requestBody, n.requestBody))
	}
	for _, code := range unionKeys(o.responses, n.responses) {
		ov, nv := lookupOr(o.responses, code), lookupOr(n.responses, code)
		if ov != nv {
			b.breaking = append(b.breaking, fmt.Sprintf("response %s schema: %s -> %s", code, ov, nv))
		}
	}
	if o.summary != n.summary {
		b.cosmetic = append(b.cosmetic, fmt.Sprintf("summary: %s -> %s", pyQuote(o.summary), pyQuote(n.summary)))
	}
	if ot, nt := pyList(o.tags), pyList(n.tags); ot != nt {
		b.cosmetic = append(b.cosmetic, fmt.Sprintf("tags: %s -> %s", ot, nt))
	}
}

// pair holds one named entry from both sides of the diff, and which sides
// have it.
type pair[T any] struct {
	old, cur     T
	inOld, inNew bool
}

func pairOf[T any](oldMap, newMap map[string]T, name string) pair[T] {
	e := pair[T]{}
	e.old, e.inOld = oldMap[name]
	e.cur, e.inNew = newMap[name]
	return e
}

func diffParam(b *buckets, name string, e pair[param]) {
	op, np := e.old, e.cur
	if !e.inOld {
		b.add(np.required, fmt.Sprintf("new param `%s` (%s, %s, required=%s)", name, np.in, np.typ, pyBool(np.required)))
		return
	}
	if !e.inNew {
		b.breaking = append(b.breaking, fmt.Sprintf("removed param `%s`", name))
		return
	}
	if op.typ != np.typ {
		b.breaking = append(b.breaking, fmt.Sprintf("param `%s` type: %s -> %s", name, op.typ, np.typ))
	}
	if op.required != np.required {
		b.add(np.required, fmt.Sprintf("param `%s` required: %s -> %s", name, pyBool(op.required), pyBool(np.required)))
	}
	label := fmt.Sprintf("param `%s`", name)
	b.enumChange(label+" removed enum values: ", label+" new enum values: ", op.enum, np.enum)
}

func diffSchema(o, n schema) buckets {
	var b buckets
	for _, name := range unionKeys(o.props, n.props) {
		diffProp(&b, name, pairOf(o.props, n.props, name))
	}
	if added := minus(n.required, o.required); len(added) > 0 {
		b.breaking = append(b.breaking, "newly required properties: "+pyStrList(added))
	}
	if removed := minus(o.required, n.required); len(removed) > 0 {
		b.additive = append(b.additive, "no-longer-required properties: "+pyStrList(removed))
	}
	b.enumChange("removed top-level enum values: ", "new top-level enum values: ", o.topEnum, n.topEnum)
	return b
}

func diffProp(b *buckets, name string, e pair[prop]) {
	op, np := e.old, e.cur
	if !e.inOld {
		b.additive = append(b.additive, fmt.Sprintf("new property `%s`: %s", name, np.typ))
		return
	}
	if !e.inNew {
		b.breaking = append(b.breaking, fmt.Sprintf("removed property `%s`: was %s", name, op.typ))
		return
	}
	if op.typ != np.typ {
		b.breaking = append(b.breaking, fmt.Sprintf("property `%s` type: %s -> %s", name, op.typ, np.typ))
	}
	label := fmt.Sprintf("property `%s`", name)
	b.enumChange(label+" removed enum values: ", label+" new enum values: ", op.enum, np.enum)
}

func unionKeys[V any](a, b map[string]V) []string {
	keys := sortedKeys(a)
	for k := range b {
		if _, ok := a[k]; !ok {
			keys = append(keys, k)
		}
	}
	slices.Sort(keys)
	return keys
}

func minus(a, b map[string]bool) []string {
	var out []string
	for k := range a {
		if !b[k] {
			out = append(out, k)
		}
	}
	slices.Sort(out)
	return out
}

func lookupOr(m map[string]string, k string) string {
	if v, ok := m[k]; ok {
		return v
	}
	return none
}

type change[K any] struct {
	key K
	b   buckets
}

type diffResult struct {
	epAdded, epRemoved []epKey
	epChanges          []change[epKey]
	scAdded, scRemoved []string
	scChanges          []change[string]
	base, cur          map[epKey]endpoint
}

func (d *diffResult) total() int {
	return len(d.epAdded) + len(d.epRemoved) + len(d.epChanges) + len(d.scAdded) + len(d.scRemoved) + len(d.scChanges)
}

// keysOf returns the keys of a whose presence in b equals inB, sorted by cmp.
func keysOf[K comparable, V any](a, b map[K]V, inB bool, cmp func(x, y K) int) []K {
	var out []K
	for k := range a {
		if _, ok := b[k]; ok == inB {
			out = append(out, k)
		}
	}
	slices.SortFunc(out, cmp)
	return out
}

func keysNotIn[K comparable, V any](a, b map[K]V, cmp func(x, y K) int) []K {
	return keysOf(a, b, false, cmp)
}

func commonKeys[K comparable, V any](a, b map[K]V, cmp func(x, y K) int) []K {
	return keysOf(a, b, true, cmp)
}

// changesIn diffs every key present in both maps, in cmp order, keeping the
// ones with any change.
func changesIn[K comparable, V any](base, cur map[K]V, cmp func(x, y K) int, diffFn func(o, n V) buckets) []change[K] {
	var out []change[K]
	for _, k := range commonKeys(base, cur, cmp) {
		if b := diffFn(base[k], cur[k]); b.any() {
			out = append(out, change[K]{k, b})
		}
	}
	return out
}

func computeDiff(baseSpec, curSpec obj) *diffResult {
	d := &diffResult{base: extractEndpoints(baseSpec), cur: extractEndpoints(curSpec)}
	d.epAdded = keysNotIn(d.cur, d.base, compareEpKey)
	d.epRemoved = keysNotIn(d.base, d.cur, compareEpKey)
	d.epChanges = changesIn(d.base, d.cur, compareEpKey, diffEndpoint)

	baseSc, curSc := extractSchemas(baseSpec), extractSchemas(curSpec)
	d.scAdded = keysNotIn(curSc, baseSc, strings.Compare)
	d.scRemoved = keysNotIn(baseSc, curSc, strings.Compare)
	d.scChanges = changesIn(baseSc, curSc, strings.Compare, diffSchema)
	return d
}
