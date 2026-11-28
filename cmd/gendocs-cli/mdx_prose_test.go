package main

// mdx_prose_test.go: the escaper's gate. mdxProse turns the prose the
// generator renders (a schema description, a type) into text MDX reads as
// text, so the generated config reference carries its placeholders as
// text and compiles (fix-config-reference-mdx). The compile oracle
// (docs_mdx_test.go) judges the page; this file pins the escaper's own
// rule, case by case, and then runs the committed schema's every
// description and type through it under the oracle's scanner. Neither
// needs the fat binary or the docs toolchain.
//
// The two halves keep different backtick rules ON PURPOSE. The scanner's
// is the simple toggle (it judges a finished page; a stray backtick there
// is the generator's to answer for). The escaper's is CommonMark's: an
// unmatched backtick is a literal character and opens nothing, so the
// rest of the line after one is escaped. A toggle there would have
// treated everything after a stray backtick as code and left its
// markers bare.

import (
	"os"
	"path/filepath"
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
