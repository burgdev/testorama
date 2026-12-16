package reports_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/reports"
)

// P3 (openspec update-vendored-allure-report, design §4): the shell equals
// the release's own — the reference report's index.html IS the matching
// CLI's shell for the frozen corpus (testdata/conformance/reference, see its
// PROVENANCE.md) — byte for byte outside the recorded deviations D1–D6 and
// the per-run values; whitespace, case and indentation are mirrored, never
// normalized; the options objects are compared on keys and order.
//
// Each deviation is REQUIRED PRESENT in the shell that carries it, then
// stripped: a missing one is the red (the reduced-motion guard dropped is
// M14; the start-up guard dropped is fix-awesome-trace-popup's M1). A
// fragment changed and not re-copied reds here, not in a browser (M3: the
// loader or the base-URL script left at the 3.16.0 text; M4: an analytics
// tag or the window.allure shim emitted — a byte outside D1–D6).

const mirrorNonce = "n0nce0123" // the dictionary-admitted nonce of the other shell pins

func TestShellMirrorsReference(t *testing.T) {
	t.Parallel()
	ref, err := os.ReadFile(filepath.Join("testdata", "conformance", "reference", "index.html")) //nolint:gosec // G304: the test's own committed reference: testdata/conformance/reference joined with a constant file name
	if err != nil {
		t.Fatalf("reference index.html (regenerate it with the matching allure CLI — PROVENANCE.md): %v", err)
	}
	reference := string(ref)
	opts := parseInlineOptions(t, reference)
	ours := string(reports.ShellHTML(reports.ShellOptions{
		ReportName:  str(opts["reportName"]),
		CacheKey:    str(opts["cacheKey"]),
		CreatedAt:   num(opts["createdAt"]),
		ReportUUID:  str(opts["reportUuid"]),
		Start:       num(opt(opts, "runSummary", "start")),
		Stop:        num(opt(opts, "runSummary", "stop")),
		Duration:    num(opt(opts, "runSummary", "duration")),
		ExecutorURL: opt(opts, "executor", "buildUrl"),
		Executor:    opt(opts, "executor", "name"),
		BuildOrder:  num(optAny(opts, "executor", "buildOrder")),
		Nonce:       mirrorNonce,
	}))

	oursStripped := stripOursDeviations(t, ours)
	refStripped := stripCLIDeviations(t, reference)

	// The per-run values: the title text (compared apart) and the options
	// objects (compared on keys and order), then set aside on both sides.
	title := regexp.MustCompile(`(?m)^    <title> (.*) </title>$`)
	titles := title.FindAllStringSubmatch(oursStripped, -1)
	if len(titles) != 1 {
		t.Fatalf("our shell's <title> lines = %d, want 1", len(titles))
	}
	if want := str(opts["reportName"]); titles[0][1] != handlebarsEscapeForTest(want) {
		t.Errorf("our title = %q, want the template's escaping of the report name %q", titles[0][1], want)
	}
	optionsLine := regexp.MustCompile(`(?m)^      window\.allureReportOptions = (.*)$`)
	ourOpts := parseInlineOptions(t, oursStripped)
	ourKeys, cliKeys := orderedKeys(t, oursStripped), orderedKeys(t, reference)
	if !sameKeyOrder(ourKeys, cliKeys) {
		t.Errorf("the options keys drift from the release's:\n ours %v\n  CLI %v", ourKeys, cliKeys)
	}
	// allureVersion is the one value P3 compares: the shell's own pin (P1).
	if str(ourOpts["allureVersion"]) != reports.VendoredVersion {
		t.Errorf("our shell's allureVersion = %v, want %s", ourOpts["allureVersion"], reports.VendoredVersion)
	}
	for _, side := range []*string{&oursStripped, &refStripped} {
		*side = title.ReplaceAllString(*side, "    <title> {{ reportName }} </title>")
		*side = optionsLine.ReplaceAllString(*side, "      window.allureReportOptions = {{ reportOptions }}")
	}

	if oursStripped != refStripped {
		a, b := strings.Split(oursStripped, "\n"), strings.Split(refStripped, "\n")
		for i := 0; i < len(a) || i < len(b); i++ {
			var la, lb string
			if i < len(a) {
				la = a[i]
			}
			if i < len(b) {
				lb = b[i]
			}
			if la != lb {
				t.Errorf("the shell differs from the CLI's at line %d (after D1–D6 and the per-run values are set aside):\n ours: %q\n  CLI: %q", i+1, la, lb)
				break
			}
		}
		if len(a) != len(b) {
			t.Errorf("line count: ours %d, the CLI's %d", len(a), len(b))
		}
	}
}

// stripOursDeviations removes D2 (the brand.css link), D3 (the nonce
// attributes), D5 (the reduced-motion guard) and D6 (the start-up guard's
// script) from our shell, REQUIRING each present exactly as the design
// records it.
func stripOursDeviations(t *testing.T, page string) string {
	t.Helper()
	nonceAttr := ` nonce="` + mirrorNonce + `"`
	n := strings.Count(page, nonceAttr)
	inline := strings.Count(page, "<script") - strings.Count(page, `<script   src=`)
	if n == 0 || n != inline {
		t.Fatalf("D3: the nonce attribute appears %d times, the inline scripts are %d — every inline script carries the nonce (D3)", n, inline)
	}
	page = strings.ReplaceAll(page, nonceAttr, "")
	if strings.Contains(page, " nonce=") {
		t.Fatalf("D3: a nonce attribute survived the strip:\n%s", page)
	}

	// D2: the brand stylesheet link, in the release's own link form, inside
	// the template's headTags set — the TAG is stripped and the set's
	// whitespace kept (the template indents its first tag with four spaces
	// and joins the rest with single newlines: a set left empty is a line
	// of four spaces, as the CLI's headTags-less 3.34.1 shell has).
	brand := `<link rel="stylesheet" type="text/css" href="brand.css">`
	requireExactlyOnce(t, page, brand, "D2: the brand.css link")
	i := strings.Index(page, brand)
	if i >= 1 && page[i-1] == '\n' {
		// A later tag of the set: the CLI joins the tags with single
		// newlines, so the separating newline goes with the tag.
		page = page[:i-1] + page[i+len(brand):]
	} else {
		// The set's first tag: the template's four spaces stay — an empty
		// set is a line of four spaces.
		page = page[:i] + page[i+len(brand):]
	}

	// D5: the reduced-motion guard, the three lines of ours.
	d5 := "    @media (prefers-reduced-motion: reduce) {\n" +
		"      .allure-app-loader__spinner { animation: none; }\n" +
		"    }\n"
	requireExactlyOnce(t, page, d5, "D5: the loader's reduced-motion guard")
	page = strings.ReplaceAll(page, d5, "")

	// D6: the start-up guard — the inline script wrapping window.open and
	// naming the host it refuses — with its whole lines.
	page = stripScriptBlock(t, page, func(body string) bool {
		return strings.Contains(body, "window.open") && strings.Contains(body, `"trace.playwright.dev"`)
	}, "D6: the start-up guard's script")
	return page
}

// stripCLIDeviations removes D1 (the analytics block) and D4 (the
// window.allure shim) from the CLI's shell, REQUIRING each present.
func stripCLIDeviations(t *testing.T, page string) string {
	t.Helper()
	shim := "    <script>\n      window.allure = window.allure || {};\n    </script>\n"
	requireExactlyOnce(t, page, shim, "D4: the window.allure shim in the CLI's shell")
	page = strings.ReplaceAll(page, shim, "")

	// D1: the gtag loader script and the config script that follows it.
	const gtagStart = `    <script async src="https://www.googletagmanager.com/gtag/js?id=G-LNDJ3J7WT0"></script>` + "\n"
	requireExactlyOnce(t, page, gtagStart, "D1: the analytics loader in the CLI's shell")
	i := strings.Index(page, gtagStart)
	j := strings.Index(page[i:], "gtag('config'")
	if j < 0 {
		t.Fatalf("D1: the analytics config script is missing from the CLI's shell")
	}
	k := strings.Index(page[i+j:], "    </script>\n")
	if k < 0 {
		t.Fatalf("D1: the analytics config script does not close")
	}
	end := i + j + k + len("    </script>\n")
	page = page[:i] + page[end:]
	if strings.Contains(page, "googletagmanager") || strings.Contains(page, "gtag(") {
		t.Fatalf("D1: an analytics byte survived the strip:\n%s", page)
	}
	return page
}

// stripScriptBlock removes the whole lines of the one <script> element
// whose body the predicate accepts (there must be exactly one).
func stripScriptBlock(t *testing.T, page string, accept func(body string) bool, what string) string {
	t.Helper()
	re := regexp.MustCompile(`(?s)<script([^>]*)>(.*?)</script>`)
	var start, end int
	found := 0
	for _, m := range re.FindAllStringSubmatchIndex(page, -1) {
		if accept(page[m[4]:m[5]]) {
			found++
			if found > 1 {
				t.Fatalf("%s appears twice", what)
			}
			start, end = m[0], m[1]
		}
	}
	if found == 0 {
		t.Fatalf("%s is missing (REQUIRED PRESENT, then stripped):\n%s", what, page)
	}
	// Expand to whole lines: the indentation before the tag, the newline after.
	ls := strings.LastIndexByte(page[:start], '\n') + 1
	le := len(page)
	if nl := strings.IndexByte(page[end:], '\n'); nl >= 0 {
		le = end + nl + 1
	}
	return page[:ls] + page[le:]
}

func requireExactlyOnce(t *testing.T, page, block, what string) {
	t.Helper()
	if n := strings.Count(page, block); n != 1 {
		t.Fatalf("%s: found %d times, want exactly once (REQUIRED PRESENT, then stripped):\n%s", what, n, page)
	}
}

// parseInlineOptions reads the shell's window.allureReportOptions object.
func parseInlineOptions(t *testing.T, page string) map[string]any {
	t.Helper()
	m := regexp.MustCompile(`(?m)^      window\.allureReportOptions = (.*)$`).FindStringSubmatch(page)
	if m == nil {
		t.Fatalf("the shell carries no window.allureReportOptions line:\n%s", page)
	}
	var opts map[string]any
	if err := json.Unmarshal([]byte(m[1]), &opts); err != nil {
		t.Fatalf("the options object is not JSON: %v\n%s", err, m[1])
	}
	return opts
}

// orderedKeys reads an options line's keys in document order.
func orderedKeys(t *testing.T, page string) []string {
	t.Helper()
	// page is a JSON object here when called on the parsed object, or the
	// shell when called on the document: accept both.
	var doc string
	if strings.HasPrefix(strings.TrimSpace(page), "{") {
		doc = page
	} else {
		m := regexp.MustCompile(`(?m)^      window\.allureReportOptions = (.*)$`).FindStringSubmatch(page)
		if m == nil {
			t.Fatalf("the shell carries no window.allureReportOptions line")
		}
		doc = m[1]
	}
	dec := json.NewDecoder(strings.NewReader(doc))
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		t.Fatalf("the options object does not open: %v", err)
	}
	var keys []string
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			t.Fatal(err)
		}
		keys = append(keys, tok.(string))
		var v json.RawMessage
		if err := dec.Decode(&v); err != nil {
			t.Fatal(err)
		}
	}
	return keys
}

func sameKeyOrder(a, b []string) bool {
	return bytes.Equal([]byte(strings.Join(a, "\x00")), []byte(strings.Join(b, "\x00")))
}

func str(v any) string {
	s, _ := v.(string)
	return s
}

func num(v any) int64 {
	switch x := v.(type) {
	case float64:
		return int64(x)
	case string:
		var n int64
		for _, c := range x {
			n = n*10 + int64(c-'0')
		}
		return n
	}
	return 0
}

func optAny(opts map[string]any, keys ...string) any {
	var v any = opts
	for _, k := range keys {
		m, _ := v.(map[string]any)
		v = m[k]
	}
	return v
}

func opt(opts map[string]any, keys ...string) string {
	return str(optAny(opts, keys...))
}

// handlebarsEscapeForTest is Handlebars' escapeExpression (the template
// renders {{ reportName }} through it): the test's own reading.
func handlebarsEscapeForTest(s string) string {
	return strings.NewReplacer(
		"&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;",
		"'", "&#x27;", "`", "&#x60;", "=", "&#x3D;",
	).Replace(s)
}
