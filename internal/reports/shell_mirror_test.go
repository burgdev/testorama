package reports_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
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
// PROVENANCE.md) — byte for byte outside the recorded deviations D1–D8 and
// the per-run values; whitespace, case and indentation are mirrored, never
// normalized; the options objects are compared on keys and order — the
// nested objects' too, recursively (ci.*, executor.*, runSummary.*,
// runSummaryByEnv.<env>.*: a key dropped inside one survived the top-level
// comparison alone — the 1217 confirmation's N1).
//
// Each deviation is REQUIRED PRESENT in the shell that carries it, then
// stripped: a missing one is the red (the reduced-motion guard dropped is
// M14; the start-up guard dropped is fix-awesome-trace-popup's M1; a part of
// the trace notice dropped is add-trace-blocked-notice's M19). A
// fragment changed and not re-copied reds here, not in a browser (M3: the
// loader or the base-URL script left at the 3.16.0 text; M4: an analytics
// tag or the window.allure shim emitted — a byte outside D1–D8). The
// attachment fetch guard's script dropped is fix-embedded-report-download-
// window's MF1: REQUIRED PRESENT by its marker (P24b).

const mirrorNonce = "n0nce0123" // the dictionary-admitted nonce of the other shell pins

func TestShellMirrorsReference(t *testing.T) {
	t.Parallel()
	ref, err := os.ReadFile(filepath.Join("testdata", "conformance", "reference", "index.html"))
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
	ourPaths, cliPaths := orderedKeyPaths(t, oursStripped), orderedKeyPaths(t, reference)
	// executor: ours is our own shape under the release's key. ShellOptions
	// carries neither the release's `type` nor its `reportUrl` (executor.json's
	// fields) — a difference no deviation list records yet, named here for the
	// queue — so its keys are pinned as landed, in order, against the constant
	// below (a dropped or reordered executor key reds); every other path is
	// compared with the release's.
	ourExec, ourRest := underPrefix(ourPaths, "executor.")
	_, cliRest := underPrefix(cliPaths, "executor.")
	if !sameKeyOrder(cliRest, ourRest) {
		t.Errorf("the options key paths drift from the release's (document order, the nested objects' keys included):\n first difference: %s\n ours %v\n  CLI %v", firstDifference(ourRest, cliRest), ourRest, cliRest)
	}
	if !sameKeyOrder(ourExec, executorKeyPaths) {
		t.Errorf("our executor keys drift from our shape as landed:\n first difference: %s\n ours %v\n want %v", firstDifference(ourExec, executorKeyPaths), ourExec, executorKeyPaths)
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
				t.Errorf("the shell differs from the CLI's at line %d (after D1–D7 and the per-run values are set aside):\n ours: %q\n  CLI: %q", i+1, la, lb)
				break
			}
		}
		if len(a) != len(b) {
			t.Errorf("line count: ours %d, the CLI's %d", len(a), len(b))
		}
	}
}

// stripOursDeviations removes D2 (the brand.css link), D3 (the nonce
// attributes), D5 (the reduced-motion guard), D6 (the start-up guard's
// script), D7 (the trace notice's style element, closed dialog and
// script) and D8 (the attachment fetch guard's script,
// fix-embedded-report-download-window) from our shell, REQUIRING each
// present exactly as the design records it. D3's count is the equality of
// the nonce attributes with the inline scripts (six since D8).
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
	// The link's URL carries the embedded stylesheet's content hash (openspec
	// fix-awesome-summary-donut-and-fail-icon P5): the file is served
	// immutable, so only a new URL reaches a browser that holds an older one.
	css, _, ok := reports.BrandFile("brand.css")
	if !ok {
		t.Fatal("brand.css is not among the embedded assets")
	}
	sum := sha256.Sum256(css)
	brand := `<link rel="stylesheet" type="text/css" href="brand.css?v=` + hex.EncodeToString(sum[:8]) + `">`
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

	// D7: the trace notice's three parts (openspec add-trace-blocked-notice,
	// design §3), each REQUIRED PRESENT exactly once and stripped with its
	// whole lines: the style element — the one <style> whose body carries the
	// notice's root class (the loader's is the other) —, the closed dialog —
	// the document's one <dialog> element —, and the script by its marker
	// (tor-trace-notice), the same way as the guard's. A part missing is the
	// red (M19); a part changed in its surroundings shows in the byte compare.
	page = stripElement(t, page, `<style`, `</style`, func(body string) bool {
		return strings.Contains(body, ".tor-trace-notice {")
	}, "D7: the trace notice's style element")
	page = stripElement(t, page, `<dialog`, `</dialog`, func(string) bool { return true },
		"D7: the trace notice's dialog")
	page = stripScriptBlock(t, page, func(body string) bool {
		return strings.Contains(body, "tor-trace-notice")
	}, "D7: the trace notice's script")

	// D8: the attachment fetch guard's script (openspec
	// fix-embedded-report-download-window, design §2), by its marker
	// (tor-attachment-fetch-guard) the same way as the guard's and the
	// notice's — a shell without it is the red (MF1), never a pass.
	page = stripScriptBlock(t, page, func(body string) bool {
		return strings.Contains(body, attachmentGuardMarker)
	}, "D8: the attachment fetch guard's script")
	return page
}

// stripElement removes the whole lines of the one element that opens with
// openTag (the tag up to its attributes, "<style") and closes with closeTag
// ("</style") whose body the predicate accepts (the body is the text between
// the tags; there must be exactly one such element). A closer inside the body
// (a </style> in a comment, say) would end the match early and leave the
// element's tail: the count of the closers is required to equal the count of
// the openers over the page.
func stripElement(t *testing.T, page, openTag, closeTag string, accept func(body string) bool, what string) string {
	t.Helper()
	re := regexp.MustCompile(`(?s)` + regexp.QuoteMeta(openTag) + `([^>]*)>(.*?)` + regexp.QuoteMeta(closeTag) + `>`)
	if n, m := strings.Count(page, openTag), strings.Count(page, closeTag); n != m {
		t.Fatalf("%s: %s opens %d times and %s closes %d times", what, openTag, n, closeTag, m)
	}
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

// executorKeyPaths is our executor object's shape as landed (shellExecutor's
// tags, in order): the pin the release's executor cannot give — it carries
// `type` and `reportUrl` too, which ShellOptions has never had.
var executorKeyPaths = []string{
	"executor.name", "executor.buildOrder", "executor.buildName", "executor.buildUrl", "executor.reportName",
}

// underPrefix splits a path list into the paths under prefix (the prefix
// kept) and the rest.
func underPrefix(paths []string, prefix string) (under, rest []string) {
	for _, p := range paths {
		if strings.HasPrefix(p, prefix) {
			under = append(under, p)
			continue
		}
		rest = append(rest, p)
	}
	return under, rest
}

// firstDifference names where two key-path lists part: the first index
// whose paths differ (got, want), or which list runs out first.
func firstDifference(got, want []string) string {
	for i := 0; i < len(got) && i < len(want); i++ {
		if got[i] != want[i] {
			return fmt.Sprintf("at %d: got %q, want %q", i, got[i], want[i])
		}
	}
	switch {
	case len(got) < len(want):
		return fmt.Sprintf("got lacks %q (and %d more)", want[len(got)], len(want)-len(got)-1)
	case len(want) < len(got):
		return fmt.Sprintf("want lacks %q (and %d more)", got[len(want)], len(got)-len(want)-1)
	}
	return "none"
}

// optionsDocument is the JSON text of the shell's window.allureReportOptions
// object: page is the shell, or that text itself.
func optionsDocument(t *testing.T, page string) string {
	t.Helper()
	if strings.HasPrefix(strings.TrimSpace(page), "{") {
		return page
	}
	m := regexp.MustCompile(`(?m)^      window\.allureReportOptions = (.*)$`).FindStringSubmatch(page)
	if m == nil {
		t.Fatalf("the shell carries no window.allureReportOptions line")
	}
	return m[1]
}

// orderedKeyPaths reads an options document's every key path in document
// order — the top level's keys and, under every object value (and every
// object inside an array value), its own, recursively, as dotted paths:
// id, reportName, …, ci.type, …, ci.pullRequestName, executor.name, …,
// runSummary.duration, runSummaryByEnv.default.duration, …. A key dropped
// or added at any depth moves the list; orderedKeys, the pin before
// fix-micro-2026-12-17, read the top level alone.
func orderedKeyPaths(t *testing.T, page string) []string {
	t.Helper()
	dec := json.NewDecoder(strings.NewReader(optionsDocument(t, page)))
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		t.Fatalf("the options object does not open: %v", err)
	}
	var paths []string
	walkObject(t, dec, "", &paths)
	return paths
}

// walkObject reads the rest of an object the decoder has opened, recording
// each key as prefix.key and walking each value; walkValue reads one value
// and, for an object or an array, its members.
func walkObject(t *testing.T, dec *json.Decoder, prefix string, paths *[]string) {
	t.Helper()
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			t.Fatal(err)
		}
		p := tok.(string)
		if prefix != "" {
			p = prefix + "." + p
		}
		*paths = append(*paths, p)
		walkValue(t, dec, p, paths)
	}
	if _, err := dec.Token(); err != nil { // the closing brace
		t.Fatal(err)
	}
}

func walkValue(t *testing.T, dec *json.Decoder, prefix string, paths *[]string) {
	t.Helper()
	tok, err := dec.Token()
	if err != nil {
		t.Fatal(err)
	}
	switch tok {
	case json.Delim('{'):
		walkObject(t, dec, prefix, paths)
	case json.Delim('['):
		for i := 0; dec.More(); i++ {
			walkValue(t, dec, fmt.Sprintf("%s[%d]", prefix, i), paths)
		}
		if _, err := dec.Token(); err != nil { // the closing bracket
			t.Fatal(err)
		}
	}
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
