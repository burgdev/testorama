// deschtml_test.go — the sanitizer + converter's red-first suite
// (openspec add-case-descriptions-versions): the GitLab-style
// allowlist, the unwrap rule, the drop-content rule, the URL gate,
// and the html-wins precedence of EffectiveResultDescription.
package model

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestHTMLDescriptionToMarkdown(t *testing.T) {
	for _, tc := range []struct {
		name, in, want string
	}{
		{"plain text passes", "just text", "just text"},
		{"entities decode", "a &amp; b &#65;", "a & b A"},
		{"bold converts", "<b>bold</b> and <strong>strong</strong>", "**bold** and **strong**"},
		{"italic converts", "<i>it</i> <em>em</em>", "*it* *em*"},
		{"code converts", "<code>x</code>", "`x`"},
		{"heading converts", "<h3>Three</h3>", "### Three"},
		{"list converts", "<ul><li>a</li><li>b</li></ul>", "- a\n\n- b"},
		{"blockquote converts", "<blockquote>quoted</blockquote>", "> quoted"},
		{"link converts", `<a href="https://ex.com">docs</a>`, "[docs](https://ex.com)"},
		{"image converts", `<img src="https://ex.com/i.png" alt="shot">`, "![shot](https://ex.com/i.png)"},
		{"pre fences", "<pre>line1\nline2</pre>", "```\nline1\nline2\n```"},
		{
			"unknown tags unwrap (text survives)",
			"<article><section>kept</section></article>",
			"kept",
		},
		{
			"script content drops",
			"before<script>evil()</script>after",
			"beforeafter",
		},
		{
			"style content drops",
			"<style>p{color:red}</style>text",
			"text",
		},
		{
			"comments drop",
			"a<!-- hidden -->b",
			"ab",
		},
		{
			"javascript href drops, text survives",
			`<a href="javascript:alert(1)">click</a>`,
			"click",
		},
		{
			"data href drops",
			`<a href="data:text/html,base64">x</a>`,
			"x",
		},
		{
			"relative href passes",
			`<a href="/run/1">local</a>`,
			"[local](/run/1)",
		},
		{
			"event handlers never carried",
			`<p onclick="x()">t</p>`,
			"t",
		},
		{
			"entity-obfuscated scheme still gated",
			`<a href="java&#115;cript:alert(1)">c</a>`,
			"c",
		},
		{
			"unterminated tag is literal text",
			"a < b",
			"a < b",
		},
		{
			"whitespace collapses outside pre",
			"one   two\n\n\tthree",
			"one two three",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := HTMLDescriptionToMarkdown(tc.in)
			if got != tc.want {
				t.Fatalf("HTMLDescriptionToMarkdown(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

// The output never contains html markup — the stored form is markdown.
func TestHTMLDescriptionOutputHasNoTags(t *testing.T) {
	out := HTMLDescriptionToMarkdown(`<div onclick="x()"><script>y</script><table><tr><td>cell</td></tr></table><iframe src="x"></iframe>tail</div>`)
	if strings.ContainsAny(out, "<>") {
		t.Fatalf("output carries markup characters: %q", out)
	}
	if !strings.Contains(out, "cell") || !strings.Contains(out, "tail") {
		t.Fatalf("allowed content was lost: %q", out)
	}
}

// The precedence (review fix 2): the PLAIN description is the markdown
// SOURCE and wins whenever present — the html form is its rendered
// shadow and converts only when it is the sole source.
func TestEffectiveResultDescription(t *testing.T) {
	if got := EffectiveResultDescription("plain", "<p>html</p>"); got != "plain" {
		t.Fatalf("plain description should win: %q", got)
	}
	if got := EffectiveResultDescription("plain", ""); got != "plain" {
		t.Fatalf("plain should pass through: %q", got)
	}
	if got := EffectiveResultDescription("plain", "   "); got != "plain" {
		t.Fatalf("blank html should not win: %q", got)
	}
	if got := EffectiveResultDescription("", "<p>html</p>"); got != "html" {
		t.Fatalf("sole-source html should convert: %q", got)
	}
	if got := EffectiveResultDescription("", ""); got != "" {
		t.Fatalf("empty inputs: %q", got)
	}
}

// REVIEW FIX 1 — the void/self-closing family (throwaway-run proven):
// a GitLab task list's checkboxes and a stray <meta> used to eat the
// rest of the document waiting for close tags that never come.
func TestHTMLDescriptionVoidElementsDontSwallow(t *testing.T) {
	// The task-list shape: every item + the trailing paragraph render.
	got := HTMLDescriptionToMarkdown(
		`<ul><li><input type="checkbox" checked> done</li><li><input type="checkbox"> second</li></ul><p>More</p>`)
	want := "- done\n\n- second\n\nMore"
	if got != want {
		t.Fatalf("task list = %q, want %q", got, want)
	}
	// The meta shape: a self-closed/void head element is gone, the real
	// content survives.
	if got := HTMLDescriptionToMarkdown(`<meta charset="utf-8"><p>Real</p>`); got != "Real" {
		t.Fatalf("meta case = %q, want Real", got)
	}
	// Explicitly self-closed dropped element: the tag alone is gone.
	if got := HTMLDescriptionToMarkdown(`a<embed src="x"/>b`); got != "ab" {
		t.Fatalf("self-closed embed = %q, want ab", got)
	}
}

// REVIEW FIX 3 — the conversion mangles.
func TestHTMLDescriptionConversionShapes(t *testing.T) {
	// (a) table cells get separators — never the glued "StepExpected"
	// (the row is a valid GFM row; the outer TrimSpace eats the final
	// cell's trailing space).
	if got := HTMLDescriptionToMarkdown(
		`<table><tr><td>Step</td><td>Expected</td></tr></table>`); got != "| Step| Expected|" {
		t.Fatalf("table row = %q", got)
	}
	// (b) stray backticks inside pre: the fence outgrows them.
	if got := HTMLDescriptionToMarkdown("<pre>code with ``` inside</pre>"); got != "````\ncode with ``` inside\n````" {
		t.Fatalf("backticked pre = %q", got)
	}
	// (c) a wrapper right after a list/quote marker joins the line.
	if got := HTMLDescriptionToMarkdown(`<ul><li><p>item text</p></li></ul>`); got != "- item text" {
		t.Fatalf("li+p = %q, want '- item text'", got)
	}
	if got := HTMLDescriptionToMarkdown(`<blockquote><p>quoted</p></blockquote>`); got != "> quoted" {
		t.Fatalf("blockquote+p = %q, want '> quoted'", got)
	}
	// …but real content between items still breaks lines.
	if got := HTMLDescriptionToMarkdown(`<ul><li>a</li><li>b</li></ul>`); got != "- a\n\n- b" {
		t.Fatalf("plain list = %q", got)
	}
}

// REVIEW FIX 7 — rune-safe truncation at the cap.
func TestTruncateCaseDescriptionRuneSafe(t *testing.T) {
	// Multibyte content crossing the byte cap: the cut lands on a rune
	// boundary, the result is valid UTF-8 (Postgres accepts it).
	multi := strings.Repeat("é", MaxCaseDescriptionBytes) // 2 bytes each
	got := TruncateCaseDescription(multi)
	if !utf8.ValidString(got) {
		t.Fatalf("truncated description is not valid UTF-8")
	}
	if len(got) > MaxCaseDescriptionBytes+64 {
		t.Fatalf("truncated description grew: %d", len(got))
	}
	if got := TruncateCaseDescription("short"); got != "short" {
		t.Fatalf("short input changed: %q", got)
	}
}
