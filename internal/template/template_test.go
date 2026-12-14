// Property tests for the engine, ported from the PoC's
// tests/test_links.py (render matrix, missing-report semantics, list
// values, validation rejections, placeholder enumeration — openspec
// add-link-templates task 1.1).
package template

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

var ctx = Context{
	"props": {"branch": "feat/x", "user": "tbu", "empty": "", "multi": "line one\nline two\n\n  third  "},
	"test":  {"message": "boom happened\nat line 2"},
	"run":   {"id": int64(7), "group": "daily"},
	"var":   {"host": "https://git.example"},
	"env":   {"CI_JOB_ID": "424242"},
}

// TestRenderMatrix is the PoC's parametrized render table, byte for byte
// (percent-encoding default, raw opt-out, filters, optional markers,
// literal braces).
func TestRenderMatrix(t *testing.T) {
	cases := []struct{ tpl, want string }{
		{"{var.host}/{props.user}", "https%3A%2F%2Fgit.example/tbu"},
		{"{props.branch|raw}", "feat/x"},
		{"{props.branch}", "feat%2Fx"},
		{"{test.message|first_line|raw}", "boom happened"},
		{"{test.message|truncate:4|raw}", "boom…"},
		{"{props.empty|default:none|raw}", "none"},
		{"{{literal}} {run.id}", "{literal} 7"},
		{"{props.missing?}x", "x"},
		// Go-side completions of the same semantics:
		{"{props.multi|first_line|raw}", "line one"},
		{"{props.multi|upper|raw}", "LINE ONE\nLINE TWO\n\n  THIRD  "},
		{"{props.multi|strip|raw}", "line one\nline two\n\n  third"},
		{"{run.group|upper|raw}", "DAILY"},
		{"{env.CI_JOB_ID|raw}", "424242"},
		{"", ""},
		{"no placeholders", "no placeholders"},
		{"{{}}", "{}"},
	}
	for _, c := range cases {
		got, err := Render(c.tpl, ctx)
		if err != nil {
			t.Fatalf("render %q: %v", c.tpl, err)
		}
		if got.Text != c.want {
			t.Errorf("render %q = %q, want %q", c.tpl, got.Text, c.want)
		}
	}
}

// TestRenderUnicodeTruncate pins the rune-based truncate (Python's len is
// rune-based; a byte cut would split the ellipsis or a multibyte char).
func TestRenderUnicodeTruncate(t *testing.T) {
	c := Context{"props": {"k": "grünwänder"}}
	for _, tc := range []struct {
		n    int
		want string
	}{
		{20, "grünwänder"},
		{5, "grünw…"},
		{0, "…"},
	} {
		got, err := Render("x{props.k|truncate:"+itoa(tc.n)+"|raw}", c)
		if err != nil {
			t.Fatalf("truncate:%d: %v", tc.n, err)
		}
		if got.Text != "x"+tc.want {
			t.Errorf("truncate:%d = %q, want %q", tc.n, got.Text, "x"+tc.want)
		}
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}

// TestRenderReportsMissing: empty non-optional placeholders land in
// Missing (render keeps going); optional markers never report.
func TestRenderReportsMissing(t *testing.T) {
	r, err := Render("{var.host|raw}/{props.nope}", ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(r.Missing, []string{"props.nope"}) {
		t.Fatalf("missing = %v, want [props.nope]", r.Missing)
	}
	if r.Complete() {
		t.Fatal("incomplete render reported complete")
	}
	if r.Text != "https://git.example/" {
		t.Fatalf("text = %q", r.Text)
	}
	// an optional placeholder never counts as missing
	r, _ = Render("{props.nope?}", ctx)
	if !r.Complete() {
		t.Fatalf("optional missing reported: %v", r.Missing)
	}
	// default fills the hole before the missing check
	r, _ = Render("{props.nope|default:fill|raw}", ctx)
	if !r.Complete() || r.Text != "fill" {
		t.Fatalf("default should complete: %q %v", r.Text, r.Missing)
	}
	// missing reports in order of appearance, deduplicated never (PoC
	// reports every empty occurrence)
	r, _ = Render("{props.a}{props.b}", ctx)
	if !reflect.DeepEqual(r.Missing, []string{"props.a", "props.b"}) {
		t.Fatalf("ordered missing: %v", r.Missing)
	}
}

// TestRenderListValue: lists join with ", " by default, `first` takes the
// head, `join:` sets the separator.
func TestRenderListValue(t *testing.T) {
	c := Context{"labels": {"tag": []string{"a", "b"}}}
	for tpl, want := range map[string]string{
		"{labels.tag|raw}":        "a, b",
		"{labels.tag|first|raw}":  "a",
		"{labels.tag|join:+|raw}": "a+b",
		"{labels.tag}":            "a%2C%20b",
	} {
		got, err := Render(tpl, c)
		if err != nil {
			t.Fatalf("%q: %v", tpl, err)
		}
		if got.Text != want {
			t.Errorf("%q = %q, want %q", tpl, got.Text, want)
		}
	}
	empty := Context{"labels": {"tag": []string{}}}
	if r, _ := Render("{labels.tag|first|raw}", empty); r.Text != "" || r.Complete() {
		t.Fatalf("first of empty: %q %v", r.Text, r.Missing)
	}
	anyList := Context{"labels": {"tag": []any{"x", "y"}}}
	if r, _ := Render("{labels.tag|raw}", anyList); r.Text != "x, y" {
		t.Fatalf("[]any join: %q", r.Text)
	}
}

// TestRenderEncodeOptOut: RenderOpts(encode=false) is the text-body mode —
// only |raw matters at the value level, nothing is percent-encoded.
func TestRenderEncodeOptOut(t *testing.T) {
	r, err := RenderOpts("{var.host}/{props.branch}", ctx, false)
	if err != nil {
		t.Fatal(err)
	}
	if r.Text != "https://git.example/feat/x" {
		t.Fatalf("text mode: %q", r.Text)
	}
}

// TestRenderUnknownFilterErrors: an unvalidated template with a bad filter
// errors (the save-time Validate is the guard; Render on stored templates
// cannot hit this).
func TestRenderUnknownFilterErrors(t *testing.T) {
	for _, tpl := range []string{"{props.x|nope}", "{props.x|join}", "{props.x|truncate:abc}"} {
		if _, err := Render(tpl, ctx); err == nil {
			t.Errorf("render %q should fail", tpl)
		}
	}
}

// TestTruncateAllDigitArg: the PoC's isdigit() acceptance — a signed or
// spaced argument is a TemplateError at validate AND render time; a
// plain digit argument is fine (including 0).
func TestTruncateAllDigitArg(t *testing.T) {
	for _, tpl := range []string{
		"{props.x|truncate:-3}",  // negative: Atoi would take it, isdigit() not
		"{props.x|truncate:+2}",  // explicit sign is not a digit
		"{props.x|truncate: 3}",  // whitespace is not a digit
		"{props.x|truncate:3.0}", // float is not a whole number of characters
	} {
		if err := Validate(tpl, "props"); err == nil {
			t.Errorf("validate %q should fail", tpl)
		}
		var te *TemplateError
		if _, err := Render(tpl, ctx); !errors.As(err, &te) {
			t.Errorf("render %q should fail with TemplateError, got %v", tpl, err)
		}
	}
	for _, tpl := range []string{"{props.x|truncate:3}", "{props.x|truncate:0}", "{props.x|truncate:30}"} {
		if err := Validate(tpl, "props"); err != nil {
			t.Errorf("validate %q: %v", tpl, err)
		}
		if _, err := Render(tpl, ctx); err != nil {
			t.Errorf("render %q: %v", tpl, err)
		}
	}
}

// TestValidateRejects is the PoC's validation table: unknown namespace,
// unknown filter, non-numeric truncate, argument-less join, stray braces.
func TestValidateRejects(t *testing.T) {
	for _, tpl := range []string{"{bogus.x}", "{props.x|nope}", "{props.x|truncate:abc}", "{props.x|truncate:-3}", "{props.x|truncate:+2}", "{props.x|join}", "un{balanced", "also}unbalanced", "{props.x}}"} {
		if err := Validate(tpl, "props", "run"); err == nil {
			t.Errorf("validate %q should fail", tpl)
		}
	}
}

// TestValidateAccepts: unknown KEYS validate (reported at render, not at
// save — completable later), literals and filters validate.
func TestValidateAccepts(t *testing.T) {
	for _, tpl := range []string{
		"{props.unknown_key}", "{props.a?{not-a-filter}}", // '?' + brace-free text inside? no: keep the real shapes below
	} {
		_ = tpl
	}
	for _, tpl := range []string{
		"{props.unknown_key}",
		"{props.a?}",
		"{{literal}} {props.b|first_line|raw}",
		"{props.x|truncate:10|join:-|default:z|lower|upper|strip}",
		"{var.host}/{env.NAME}/{run.id}/{test.message}",
		"",
	} {
		if err := Validate(tpl, "props", "run", "var", "env", "test"); err != nil {
			t.Errorf("validate %q: %v", tpl, err)
		}
	}
}

// TestValidateNamespacesErrorText: the unknown-namespace error names the
// known namespaces (the UI surfaces this at save time).
func TestValidateNamespacesErrorText(t *testing.T) {
	err := Validate("{bogus.x}", "props", "run")
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "props, run") || !strings.Contains(err.Error(), `Unknown namespace "bogus"`) {
		t.Fatalf("error text: %v", err)
	}
}

// TestPlaceholders: order of appearance, deduplicated.
func TestPlaceholders(t *testing.T) {
	got := Placeholders("{props.a}/{run.id}/{props.a}")
	if !reflect.DeepEqual(got, []string{"props.a", "run.id"}) {
		t.Fatalf("placeholders = %v", got)
	}
	if p := Placeholders("no {{braces}} here"); len(p) != 0 {
		t.Fatalf("literal-only placeholders = %v", p)
	}
	// dotted keys are one placeholder (props namespace allows property keys
	// with dots, PoC key charset)
	if p := Placeholders("{props.git.hash}"); !reflect.DeepEqual(p, []string{"props.git.hash"}) {
		t.Fatalf("dotted key = %v", p)
	}
}

// TestPctEncode pins the URL-safety property: every substituted value is
// opaque to URL structure (/, :, ?, #, & encoded; unreserved kept).
func TestPctEncode(t *testing.T) {
	for in, want := range map[string]string{
		"https://git.example": "https%3A%2F%2Fgit.example",
		"a b&c=d#f?g":         "a%20b%26c%3Dd%23f%3Fg",
		"AZaz09-._~":          "AZaz09-._~",
		"grün":                "gr%C3%BCn",
	} {
		if got := pctEncode(in); got != want {
			t.Errorf("pctEncode(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestRenderIsOrderInsensitiveToContext: namespaces and keys absent from
// the context render empty and report missing (never a panic, never an
// error — a run without a prop shows no broken link).
func TestRenderIsOrderInsensitiveToContext(t *testing.T) {
	r, err := Render("x/{absent.ns}{props.also_absent?}/y", nil)
	if err != nil {
		t.Fatal(err)
	}
	if r.Text != "x//y" || !reflect.DeepEqual(r.Missing, []string{"absent.ns"}) {
		t.Fatalf("nil context: %q %v", r.Text, r.Missing)
	}
}

// TestGroupVars: the {gN} capture-group shorthand (add-requirements-
// traceability) — {g1} is sugar for {g.1}, {g0} the whole match; filters,
// optional markers and Placeholders/Validate all see through it. Plain
// templates without group vars are unchanged (the shorthand was a stray
// brace error before — no regression possible).
func TestGroupVars(t *testing.T) {
	ctx := Context{"g": {"0": "REQ-42", "1": "42"}}
	r, err := Render("https://req.test/browse/REQ-{g1}", ctx)
	if err != nil {
		t.Fatal(err)
	}
	if r.Text != "https://req.test/browse/REQ-42" || len(r.Missing) != 0 {
		t.Fatalf("group var render: %q %v", r.Text, r.Missing)
	}
	// Missing group → reported like any missing placeholder.
	r, _ = Render("x/{g2}", ctx)
	if r.Text != "x/" || len(r.Missing) != 1 || r.Missing[0] != "g.2" {
		t.Fatalf("missing group: %q %v", r.Text, r.Missing)
	}
	// Optional marker + filters work through the shorthand.
	r, _ = Render("{g3?}/{g1|upper}", ctx)
	if r.Text != "/42" || len(r.Missing) != 0 {
		t.Fatalf("optional+filter: %q %v", r.Text, r.Missing)
	}
	// Placeholders reports the normalized names.
	if got := Placeholders("{g0}-{g1}"); !reflect.DeepEqual(got, []string{"g.0", "g.1"}) {
		t.Fatalf("placeholders: %v", got)
	}
	// Validate accepts the g namespace (and rejects unknown ones).
	if err := Validate("https://x/{g0}/{g1}", "g", "var"); err != nil {
		t.Fatalf("validate: %v", err)
	}
	if err := Validate("https://x/{g0}", "var"); err == nil {
		t.Fatal("unknown namespace must still fail")
	}
	if err := Validate("https://x/{g0", "g"); err == nil {
		t.Fatal("stray brace must still fail")
	}
	// Explicit {g.N} form keeps working (pre-existing behavior).
	r, _ = Render("{g.1}", ctx)
	if r.Text != "42" {
		t.Fatalf("explicit form: %q", r.Text)
	}
}

// TestValidateURLTemplateScheme — the save-time scheme law (openspec
// add-security-gates 8.4, link-templates delta): http/https/mailto
// prefixes pass; javascript:/data:/schemeless prefixes fail; an EMPTY
// prefix (template opens with a variable) defers to the render gate.
func TestValidateURLTemplateScheme(t *testing.T) {
	good := []string{
		"https://git.example.com/{props.project}/-/commit/{props.hash}",
		"http://ci/{props.branch|raw}",
		"mailto:team@example.com",
		"mailto:{props.email}",
		"{props.link}",          // the scheme rides a variable: render gate owns it
		"  https://x/{props.b}", // leading space tolerated
		// literal braces BEFORE the first variable keep the prefix
		// brace-bearing ("{{l}}-https://…") — unparseable as a scheme,
		// refused; literal braces AFTER a valid prefix keep working:
		"https://x/{{literal}}/{props.b}",
	}
	for _, tpl := range good {
		if err := ValidateURLTemplateScheme(tpl); err != nil {
			t.Errorf("scheme-validate(%q) = %v, want nil", tpl, err)
		}
	}
	bad := []struct{ tpl, wantErr string }{
		{"javascript:alert(1)", "javascript"},
		{"javascript:alert(1)/{props.b}", "javascript"},
		{"data:text/html,<b>{props.b}", "data"},
		{"vbscript:x/{props.b}", "vbscript"},
		{"file:///etc/{props.b}", "file"},
		{"gitlab.com/{props.b}/-/commit", "no scheme"},
		{"//evil.example/{props.b}", "no scheme"},
	}
	for _, b := range bad {
		err := ValidateURLTemplateScheme(b.tpl)
		if err == nil {
			t.Errorf("scheme-validate(%q) = nil, want failure", b.tpl)
			continue
		}
		if b.wantErr != "" && !strings.Contains(err.Error(), b.wantErr) {
			t.Errorf("scheme-validate(%q) = %v, want it naming %q", b.tpl, err, b.wantErr)
		}
	}
}
