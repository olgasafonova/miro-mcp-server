package main

import (
	"fmt"
	"strings"
)

func categorize(path string) string {
	switch {
	case strings.Contains(path, "/v2-experimental/"):
		return "experimental"
	case strings.Contains(path, "/orgs/"), strings.Contains(strings.ToLower(path), "enterprise"):
		return "enterprise"
	}
	return "standard"
}

// endpointTable writes one Markdown table per category for keys.
func endpointTable(w *strings.Builder, keys []epKey, eps map[epKey]endpoint) {
	byCat := map[string][]epKey{}
	for _, k := range keys {
		c := categorize(k.path)
		byCat[c] = append(byCat[c], k)
	}
	for _, cat := range []string{"Standard", "Experimental", "Enterprise"} {
		if rows := byCat[strings.ToLower(cat)]; len(rows) > 0 {
			writeCategory(w, cat, rows, eps)
		}
	}
}

func writeCategory(w *strings.Builder, cat string, rows []epKey, eps map[epKey]endpoint) {
	fmt.Fprintf(w, "### %s\n\n| Method | Path | Summary |\n|--------|------|---------|\n", cat)
	for _, k := range rows {
		fmt.Fprintf(w, "| %s | `%s` | %s |\n", k.method, k.path, eps[k].summary)
	}
	w.WriteString("\n")
}

type selector func(*buckets) []string

func selBreaking(b *buckets) []string { return b.breaking }
func selAdditive(b *buckets) []string { return b.additive }
func selCosmetic(b *buckets) []string { return b.cosmetic }

func pick[K any](changes []change[K], sel selector) []change[K] {
	var out []change[K]
	for _, c := range changes {
		if len(sel(&c.b)) > 0 {
			out = append(out, c)
		}
	}
	return out
}

func diffBlocks[K any](w *strings.Builder, header string, entries []change[K], sel selector) {
	if len(entries) == 0 {
		return
	}
	fmt.Fprintf(w, "### %s (%d)\n\n", header, len(entries))
	for _, e := range entries {
		fmt.Fprintf(w, "#### `%v`\n\n", e.key)
		for _, d := range sel(&e.b) {
			fmt.Fprintf(w, "- %s\n", d)
		}
		w.WriteString("\n")
	}
}

func namedList(w *strings.Builder, header string, names []string) {
	if len(names) == 0 {
		return
	}
	fmt.Fprintf(w, "### %s (%d)\n\n", header, len(names))
	for _, n := range names {
		fmt.Fprintf(w, "- `%s`\n", n)
	}
	w.WriteString("\n")
}

// section holds what one impact class contributes to the report.
type section struct {
	title, note        string
	endpointsHeader    string
	endpoints          []epKey
	endpointSource     map[epKey]endpoint
	schemasHeader      string
	schemas            []string
	epChanges          []change[epKey]
	scChanges          []change[string]
	epHeader, scHeader string
	sel                selector
}

func (s section) count() int {
	return len(s.endpoints) + len(s.schemas) + len(s.epChanges) + len(s.scChanges)
}

func (s section) write(w *strings.Builder) {
	fmt.Fprintf(w, "## %s\n\n_%s_\n\n", s.title, s.note)
	if len(s.endpoints) > 0 {
		fmt.Fprintf(w, "### %s (%d)\n\n", s.endpointsHeader, len(s.endpoints))
		endpointTable(w, s.endpoints, s.endpointSource)
	}
	namedList(w, s.schemasHeader, s.schemas)
	diffBlocks(w, s.epHeader, s.epChanges, s.sel)
	diffBlocks(w, s.scHeader, s.scChanges, s.sel)
}

func breakingSection(d *diffResult) section {
	return section{
		title: ":rotating_light: Breaking changes", note: "Investigate these before the next release; they may affect existing tools.",
		endpointsHeader: "Removed endpoints", endpoints: d.epRemoved, endpointSource: d.base,
		schemasHeader: "Removed schemas", schemas: d.scRemoved,
		epChanges: pick(d.epChanges, selBreaking), scChanges: pick(d.scChanges, selBreaking),
		epHeader: "Endpoints with breaking changes", scHeader: "Schemas with breaking changes", sel: selBreaking,
	}
}

func additiveSection(d *diffResult) section {
	return section{
		title: ":sparkles: Additive changes", note: "New surface; safe for existing callers but may unlock new tools.",
		endpointsHeader: "New endpoints", endpoints: d.epAdded, endpointSource: d.cur,
		schemasHeader: "New schemas", schemas: d.scAdded,
		epChanges: pick(d.epChanges, selAdditive), scChanges: pick(d.scChanges, selAdditive),
		epHeader: "Endpoints with additive changes", scHeader: "Schemas with additive changes", sel: selAdditive,
	}
}

func writeCosmetic(w *strings.Builder, entries []change[epKey]) {
	fmt.Fprintf(w, "<details>\n<summary>Cosmetic changes (%d endpoints) - tag/summary churn, no behavior impact</summary>\n\n", len(entries))
	for _, e := range entries {
		fmt.Fprintf(w, "- `%s`\n", e.key)
		for _, c := range e.b.cosmetic {
			fmt.Fprintf(w, "  - %s\n", c)
		}
	}
	w.WriteString("\n</details>\n")
}

// formatReport renders the Markdown report, highest impact first.
func formatReport(d *diffResult) string {
	var w strings.Builder
	w.WriteString("# Miro API Spec Diff Report\n\n")
	breaking, additive := breakingSection(d), additiveSection(d)
	cosmetic := pick(d.epChanges, selCosmetic)
	if breaking.count()+additive.count()+len(cosmetic) == 0 {
		w.WriteString("No changes detected.\n\n")
		return w.String()
	}
	fmt.Fprintf(&w, "**Summary:** %d breaking, %d additive, %d cosmetic.\n\n", breaking.count(), additive.count(), len(cosmetic))
	for _, s := range []section{breaking, additive} {
		if s.count() > 0 {
			s.write(&w)
		}
	}
	if len(cosmetic) > 0 {
		writeCosmetic(&w, cosmetic)
	}
	return w.String()
}
