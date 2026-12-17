// shell_open_guard_test.go — P1 at the renderer (openspec
// fix-awesome-trace-popup, design §1 and §5): ShellHTML is the ONE
// renderer of every document that boots the viewer — the served mount's
// shell (nonce'd) and the offline export's index.html (no nonce) — and
// the shell's own window.open guard rides its boot slot BEFORE the
// bundle's <script src>. Read as a browser reads the document: the
// script elements in order, each its attributes and its body.
//
// Mutants (the change's §6): M1 the guard removed and M5 the guard placed
// after the bundle red here, on the served shape and the exported shape
// alike; a guard without the nonce reds the nonce'd shape.
package reports_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/reports"
)

// shellScript is one <script> element of a shell document: the tag's
// attributes (between "<script" and ">") and its body.
type shellScript struct {
	attrs string
	body  string
}

var shellScriptRe = regexp.MustCompile(`(?s)<script([^>]*)>(.*?)</script>`)

// shellScripts reads a shell document's script elements in document order.
func shellScripts(t *testing.T, page string) []shellScript {
	t.Helper()
	ms := shellScriptRe.FindAllStringSubmatchIndex(page, -1)
	out := make([]shellScript, 0, len(ms))
	for _, m := range ms {
		out = append(out, shellScript{attrs: strings.TrimSpace(page[m[2]:m[3]]), body: page[m[4]:m[5]]})
	}
	if len(out) != strings.Count(page, "<script") {
		t.Fatalf("script elements read = %d, <script tags = %d", len(out), strings.Count(page, "<script"))
	}
	return out
}

// assertOpenGuardBeforeBundle is P1's structural read of ONE shell
// document: the guard — the inline script whose body wraps window.open
// and names both of its refusals (an about: destination, the host
// trace.playwright.dev) — is present exactly once, carries the document's
// nonce when it has one (and no nonce attribute when it has none), and
// precedes the bundle's <script src>.
func assertOpenGuardBeforeBundle(t *testing.T, where, page, nonce string) {
	t.Helper()
	scripts := shellScripts(t, page)
	guard, bundle := -1, -1
	for i, s := range scripts {
		if strings.Contains(s.body, "window.open") && strings.Contains(s.body, `"trace.playwright.dev"`) {
			if guard >= 0 {
				t.Fatalf("%s: the window.open guard's script appears twice", where)
			}
			guard = i
		}
		if strings.Contains(s.attrs, "src=") {
			bundle = i
		}
	}
	if guard < 0 {
		t.Fatalf("%s: the shell carries no window.open guard", where)
	}
	if bundle < 0 {
		t.Fatalf("%s: the shell carries no bundle <script src>", where)
	}
	g := scripts[guard]
	for _, law := range []string{
		`window.open`, // it wraps the browser's open
		`"about:"`,    // a blank document, by protocol
		`parsed.hostname === "trace.playwright.dev"`, // the host, by the URL parser's hostname
	} {
		if !strings.Contains(g.body, law) {
			t.Errorf("%s: the guard's body lacks %s", where, law)
		}
	}
	if nonce != "" && !strings.Contains(g.attrs, `nonce="`+nonce+`"`) {
		t.Errorf("%s: the guard's script carries no nonce: <script %s>", where, g.attrs)
	}
	if nonce == "" && strings.Contains(g.attrs, "nonce=") {
		t.Errorf("%s: a document without a nonce carries one on the guard: <script %s>", where, g.attrs)
	}
	if guard > bundle {
		t.Errorf("%s: the guard (script #%d) follows the bundle (script #%d)", where, guard, bundle)
	}
}

// TestShellOpenGuardBeforeBundle: both shapes ShellHTML renders — the
// nonce'd served shell and the bare export — carry the guard, nonce'd
// where a nonce is given, before the bundle's <script src>.
func TestShellOpenGuardBeforeBundle(t *testing.T) {
	t.Parallel()
	js, _, err := reports.ShellAssets()
	if err != nil {
		t.Fatal(err)
	}
	for _, shape := range []struct {
		name  string
		nonce string
	}{
		{"the served mount's shell", "n0nce0123"},
		{"the offline export's index.html", ""},
	} {
		page := string(reports.ShellHTML(reports.ShellOptions{ReportName: "guard", ReportUUID: "run-1", Nonce: shape.nonce}))
		// The bundle's tag is the release's own createScriptTag (three spaces
		// between the tag name and src at 3.34.1 — the shell mirror, openspec
		// update-vendored-allure-report); the guard's assertions below are
		// fix-awesome-trace-popup's, untouched.
		if !strings.Contains(page, `src="`+js+`"></script>`) {
			t.Fatalf("%s: the vendored bundle %s is not referenced", shape.name, js)
		}
		assertOpenGuardBeforeBundle(t, shape.name, page, shape.nonce)
	}
}
