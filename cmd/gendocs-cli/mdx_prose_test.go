package main

// mdx_prose_test.go: the escaper's gate. mdxProse turns the prose the
// generator renders (a schema description, a type) into text MDX reads as
// text, so the generated config reference carries its placeholders as
// text and compiles (fix-config-reference-mdx). The compile oracle
// (docs_mdx_test.go) judges the page; this file pins the escaper's own
// rule, case by case, then runs the committed schema's every
// description and type through it under the oracle's scanner, and then
// the page's SECTION line on a scratch schema: the one application site
// the committed schema cannot exercise, its fourteen section
// descriptions carrying no marker. None of them needs the fat binary or
// the docs toolchain.
//
// The two halves keep different backtick rules ON PURPOSE. The scanner's
// is the simple toggle (it judges a finished page; a stray backtick there
// is the generator's to answer for). The escaper's is CommonMark's: an
// unmatched backtick is a literal character and opens nothing, so the
// rest of the line after one is escaped. A toggle there would have
// treated everything after a stray backtick as code and left its
// markers bare.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestMdxProse is the escaper's rule, case by case.
func TestMdxProse(t *testing.T) {
	cases := []struct{ name, in, want string }{
		{
			name: "a code span keeps its content",
			in:   "see `<x>{y}` here",
			want: "see `<x>{y}` here",
		},
		{
			name: "bare markers outside a code span are escaped",
			in:   "the shell <head>, {KEY} and a lone }",
			want: "the shell \\<head>, \\{KEY\\} and a lone \\}",
		},
		{
			name: "an unmatched backtick escapes the rest of the line",
			in:   "a `stray <key> and {KEY}",
			want: "a `stray \\<key> and \\{KEY\\}",
		},
		{
			name: "two code spans with markers between them",
			in:   "a `<u>` <b> between `{w}` and {c} end",
			want: "a `<u>` \\<b> between `{w}` and \\{c\\} end",
		},
		{
			name: "the schema's placeholder <head>",
			in:   "injected into the SPA shell <head> when",
			want: "injected into the SPA shell \\<head> when",
		},
		{
			name: "the schema's placeholder {KEY}",
			in:   "expand {KEY} placeholders",
			want: "expand \\{KEY\\} placeholders",
		},
		{
			name: "the schema's placeholder <key>",
			in:   `like "https://<key>@glitchtip.example.com/1"`,
			want: `like "https://\<key>@glitchtip.example.com/1"`,
		},
		{
			name: "the schema's placeholders <job>, <order> and <8hex>",
			in:   `becomes '<job>#<order>@<8hex>'`,
			want: `becomes '\<job>#\<order>@\<8hex>'`,
		},
		{
			name: "the schema's <= sign",
			in:   "Cap on active metric series; <= 0 = default.",
			want: "Cap on active metric series; \\<= 0 = default.",
		},
		{
			name: "an escape already in the prose is left as it is",
			in:   `a \<key> and \{KEY\}`,
			want: `a \<key> and \{KEY\}`,
		},
		{
			name: "an escaped backslash leaves the marker after it bare, and it is escaped",
			in:   `C:\\<dir>`,
			want: `C:\\\<dir>`,
		},
		{
			name: "an escaped backtick is a literal, never an opener",
			in:   "a \\` <key>",
			want: "a \\` \\<key>",
		},
		{
			name: "the cell's pipe escape passes through",
			in:   `a \| <b>`,
			want: `a \| \<b>`,
		},
		{
			name: "a closing backtick on a later line still closes (a code span may cross a line)",
			in:   "a `\n<b> x` y",
			want: "a `\n<b> x` y",
		},
		{
			name: "text without a marker or a backtick is unchanged",
			in:   "Plain prose, 12 keys: none.",
			want: "Plain prose, 12 keys: none.",
		},
		{
			name: "multibyte text passes byte for byte",
			in:   "caf\u00e9 <x>",
			want: "caf\u00e9 \\<x>",
		},
		{
			name: "empty prose stays empty",
			in:   "",
			want: "",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := mdxProse(c.in); got != c.want {
				t.Fatalf("mdxProse:\n  in   %q\n  got  %q\n  want %q", c.in, got, c.want)
			}
		})
	}
}

// TestMdCell pins the cell's three steps in their order: the pipe is
// escaped, a line break collapses, then the prose is escaped and the
// ends are trimmed.
func TestMdCell(t *testing.T) {
	cases := []struct{ name, in, want string }{
		{
			name: "a pipe, a line break and markers",
			in:   " one <a>\ntwo {b} | three ",
			want: `one \<a> two \{b\} \| three`,
		},
		{
			name: "a code span keeps its pipe-shaped content",
			in:   "the `a|<b>` form",
			want: "the `a\\|<b>` form",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := mdCell(c.in); got != c.want {
				t.Fatalf("mdCell:\n  in   %q\n  got  %q\n  want %q", c.in, got, c.want)
			}
		})
	}
}

// TestSchemaProseRendersAsText runs the committed schema's every
// description and type through the escaper and under the oracle's
// scanner: nothing may come out bare, and a failure names the key. This
// is the escaper's half over the real data, without the page (the page
// itself is the compile oracle's).
func TestSchemaProseRendersAsText(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(root, "schemas", "config.latest.json"))
	if err != nil {
		t.Fatalf("committed config schema missing: %v", err)
	}
	roots, err := parseConfigSchema(raw)
	if err != nil {
		t.Fatalf("parse schema: %v", err)
	}
	descriptions := 0
	withMarkers := 0
	var walk func(nodes []cfgNode, path string)
	walk = func(nodes []cfgNode, path string) {
		for _, n := range nodes {
			p := n.key
			if path != "" {
				p = path + "." + n.key
			}
			if n.desc != "" {
				descriptions++
				if len(bareMdxMarkers(n.desc)) > 0 {
					withMarkers++
				}
			}
			for _, field := range []struct{ what, text string }{
				{"description", mdxProse(n.desc)},
				{"type", mdxProse(n.typ)},
			} {
				if field.text == "" {
					continue
				}
				if bad := bareMdxMarkers(field.text); len(bad) > 0 {
					t.Errorf("%s: its %s still carries a bare marker after the escaper (line(s) %v): %s", p, field.what, bad, field.text)
				}
			}
			walk(n.kids, p)
		}
	}
	walk(roots, "")
	if descriptions < 50 {
		t.Errorf("only %d descriptions walked under the schema (the generator itself refuses a table below 50 rows: did the shape change?)", descriptions)
	}
	t.Logf("the committed schema: %d descriptions, %d carrying a bare marker before the escaper, none after", descriptions, withMarkers)
}

// TestRenderConfigEscapesASectionDescription pins the escaper's
// application to the SECTION line: the description under a section's
// heading (renderConfig; law L4 of the test strategy). The committed
// schema's fourteen section descriptions carry no marker, so every page
// oracle can fail only on the cells, and a scratch edit that dropped
// mdxProse from the section line alone left the whole package green.
// Here a scratch copy of the schema carries `<x>` and `{x}` at the end
// of the first described section's description, the real renderConfig
// renders it, and the section's line must show both escaped, with the
// oracle's scanner finding no bare marker anywhere on the page. The copy
// is the committed schema decoded as generic JSON and re-encoded (object
// keys re-sorted; nothing in this pin depends on the order), the one
// description changed, written under the test's temp dir.
func TestRenderConfigEscapesASectionDescription(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(root, "schemas", "config.latest.json"))
	if err != nil {
		t.Fatalf("committed config schema missing: %v", err)
	}
	roots, err := parseConfigSchema(raw)
	if err != nil {
		t.Fatalf("parse schema: %v", err)
	}
	var section *cfgNode
	for i := range roots {
		if roots[i].desc != "" && len(roots[i].kids) > 0 {
			section = &roots[i]
			break
		}
	}
	if section == nil {
		t.Fatal("no section of the committed schema carries a description: nothing to inject the markers into")
	}
	const markers = " Placeholders <x> and {x} follow."
	const escaped = " Placeholders \\<x> and \\{x\\} follow."
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("the committed schema as generic JSON: %v", err)
	}
	prop, _ := doc["properties"].(map[string]any)[section.key].(map[string]any)
	if prop == nil {
		t.Fatalf("section %q is not an object in the generic decode of the schema", section.key)
	}
	desc, _ := prop["description"].(string)
	prop["description"] = desc + markers
	schema, err := json.Marshal(doc)
	if err != nil {
		t.Fatalf("re-encode the scratch schema: %v", err)
	}
	path := filepath.Join(t.TempDir(), "config.marked.json")
	if err := os.WriteFile(path, schema, 0o600); err != nil {
		t.Fatalf("the scratch schema: %v", err)
	}
	md, _, err := renderConfig(path)
	if err != nil {
		t.Fatalf("renderConfig on the scratch schema: %v", err)
	}
	// The section's line: the text under its heading, before its table.
	heading := "## " + section.key + "\n"
	at := strings.Index(md, heading)
	if at < 0 {
		t.Fatalf("the page has no heading for the section %q:\n%s", section.key, md)
	}
	line, _, _ := strings.Cut(strings.TrimLeft(md[at+len(heading):], "\n"), "\n")
	if !strings.HasSuffix(line, escaped) {
		t.Errorf("law L4: the section %q's description line does not show <x> and {x} escaped (mdxProse is not applied to the section line):\n  %s", section.key, line)
	}
	if bad := bareMdxMarkers(md); len(bad) > 0 {
		t.Fatal(scannerRed("config.md, rendered from the scratch schema", md, bad))
	}
}
