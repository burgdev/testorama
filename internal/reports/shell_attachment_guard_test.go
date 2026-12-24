// shell_attachment_guard_test.go — P24a of openspec
// fix-embedded-report-download-window on the shell ShellHTML renders
// (design §2 and §7; the proposal's P24): D8, the attachment fetch guard —
// the shell's own window.fetch wrapper by which an error answer on the
// mount's attachment path never becomes a file — its OWN script in the boot
// slot, after the trace notice's and before the bundle's <script src>, nonce'd
// where the shell carries a nonce and bare in the export, on both shapes. Read
// as a browser reads the document: the script elements in order, each its
// opening tag's attributes and its body.
//
// THE LAW STRINGS are read, never the script's size (the house's shape,
// assertOpenGuardBeforeBundle): the fetch it wraps, the path it scopes, the
// ok test, the storage's envelope, the event's name and the consumed
// rejection; and the three the body must NOT name — the open guard's
// predicate (the host beside window.open), the notice's marker, a script's
// closing tag — so the mirror's D6 and D7 predicates find their scripts alone
// and no value can end the script element. THE COUPLING LEG: the notice's
// script carries the event's name too — a name that drifts between the two
// scripts is a refusal nobody announces (MF9).
//
// Mutants (the change's design §7), each red here at the unit level: MF1 the
// guard's script dropped (REQUIRED PRESENT exactly once); MF7 the guard
// placed after the bundle; MF9 the event's name drifted in either script; an
// unnonce'd script on the served shape, a nonce on the export's.
package reports_test

import (
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/reports"
)

// attachmentGuardMarker is D8's marker: the string by which the mirror's D8
// strip and this pin find the guard's script (and the mark the guard leaves
// on its own rejection, which its unhandledrejection listener consumes).
const attachmentGuardMarker = "tor-attachment-fetch-guard"

// attachmentRefusedEvent is the name of the event the guard tells the notice
// by, on the document: pinned in BOTH scripts (the coupling leg, MF9).
const attachmentRefusedEvent = "tor:attachment-refused"

// assertAttachmentFetchGuardAfterNotice is P24a's structural read of ONE
// shell document: D8's script — the inline script whose body carries the
// marker tor-attachment-fetch-guard — is present exactly once, carries the
// document's nonce when it has one (and no nonce attribute when it has
// none), follows the trace notice's script (D7, the standing order "the
// notice right after the guard" untouched: D8 is a third script of ours,
// never a part of either) and precedes the bundle's <script src>, and
// carries its law strings and none of the three it must not name; the
// notice's script carries the event's name too.
func assertAttachmentFetchGuardAfterNotice(t *testing.T, where, page, nonce string) {
	t.Helper()
	scripts := scriptSpans(t, page)
	guard, notice, fetchGuard, bundle := -1, -1, -1, -1
	for i, s := range scripts {
		if strings.Contains(s.body, "window.open") && strings.Contains(s.body, `"trace.playwright.dev"`) {
			guard = i
		}
		if strings.Contains(s.body, "tor-trace-notice") {
			notice = i
		}
		if strings.Contains(s.body, attachmentGuardMarker) {
			if fetchGuard >= 0 {
				t.Fatalf("%s: the attachment fetch guard's script appears twice (REQUIRED PRESENT exactly once — MF1)", where)
			}
			fetchGuard = i
		}
		if strings.Contains(s.attrs, "src=") {
			bundle = i
		}
	}
	if guard < 0 {
		t.Fatalf("%s: the shell carries no window.open guard", where)
	}
	if notice < 0 {
		t.Fatalf("%s: the shell carries no trace notice script (D7)", where)
	}
	if bundle < 0 {
		t.Fatalf("%s: the shell carries no bundle <script src>", where)
	}
	if fetchGuard < 0 {
		t.Fatalf("%s: the shell carries no attachment fetch guard script (D8, REQUIRED PRESENT exactly once by its marker %s — MF1):\n%s", where, attachmentGuardMarker, page)
	}
	g := scripts[fetchGuard]
	if fetchGuard != notice+1 {
		t.Errorf("%s: the attachment fetch guard's script (script #%d) is not right after the trace notice's (script #%d): D8 is written after the notice's script, its own and never a part of either", where, fetchGuard, notice)
	}
	if fetchGuard > bundle {
		t.Errorf("%s: the attachment fetch guard's script (script #%d) follows the bundle (script #%d) — the bundle reads globalThis.fetch at call time, so a late guard may still refuse in a browser; the order is the document's and is pinned here (MF7)", where, fetchGuard, bundle)
	}
	switch {
	case nonce != "" && !strings.Contains(g.attrs, `nonce="`+nonce+`"`):
		t.Errorf("%s: the attachment fetch guard's script carries no nonce: <script %s>", where, g.attrs)
	case nonce == "" && strings.Contains(g.attrs, "nonce="):
		t.Errorf("%s: a document without a nonce carries one on the attachment fetch guard's script: <script %s>", where, g.attrs)
	}
	for _, law := range []string{
		`window.fetch`,                  // it wraps the browser's fetch
		`data/attachments/`,             // the mount's attachment path, the scope
		`.ok`,                           // the ok test: an ok answer passes untouched
		`report-attachment-unavailable`, // the storage's not-found envelope: the notice's refused copy, else its failed one
		attachmentRefusedEvent,          // the event the guard tells the notice by
		`unhandledrejection`,            // …and the shell consumes its own rejection
		`preventDefault`,                // …by preventing the default for the mark alone
		`location.origin`,               // the document's origin: the scope's second rule
	} {
		if !strings.Contains(g.body, law) {
			t.Errorf("%s: the attachment fetch guard's body lacks %s", where, law)
		}
	}
	for _, banned := range []string{`window.open`, `trace.playwright.dev`, `tor-trace-notice`, `</script>`} {
		if strings.Contains(g.body, banned) {
			t.Errorf("%s: the attachment fetch guard's script carries %q (the mirror's D6 and D7 predicates must find their scripts alone; no value may end a script element)", where, banned)
		}
	}
	// THE COUPLING LEG (MF9): the notice's script hears the event the guard
	// sends — the name is pinned as the string literal BOTH scripts carry,
	// quotes included (a drifted name contains the bare one as a substring: read
	// bare, the leg would pass vacuously — the mutant run showed it), and the
	// notice's body never carries the guard's marker (the mirror's D8 strip
	// would find two).
	n := scripts[notice]
	const literal = `'` + attachmentRefusedEvent + `'`
	if !strings.Contains(g.body, literal) {
		t.Errorf("%s: the attachment fetch guard's body does not dispatch %s as its literal event name (MF9)", where, literal)
	}
	if !strings.Contains(n.body, literal) {
		t.Errorf("%s: the trace notice's script does not listen for %s (the guard tells the notice by it: a name that drifts between the two scripts is a refusal nobody announces — MF9)", where, literal)
	}
	if strings.Contains(n.body, attachmentGuardMarker) {
		t.Errorf("%s: the trace notice's script carries the attachment fetch guard's marker %q (the mirror's D8 strip must find the guard's script alone)", where, attachmentGuardMarker)
	}
}

// TestShellAttachmentFetchGuard: both shapes ShellHTML renders — the nonce'd
// served shell and the bare export — carry D8's script exactly once by its
// marker, after the trace notice's and before the bundle's, nonce'd where the
// shell carries one, with its law strings and none of the three it must not
// name; the notice's script carries the event's name (P24a).
func TestShellAttachmentFetchGuard(t *testing.T) {
	t.Parallel()
	for _, shape := range []struct {
		name  string
		nonce string
	}{
		{"the served mount's shell", "n0nce0123"},
		{"the offline export's index.html", ""},
	} {
		page := string(reports.ShellHTML(reports.ShellOptions{ReportName: "guard8", ReportUUID: "run-1", Nonce: shape.nonce}))
		assertAttachmentFetchGuardAfterNotice(t, shape.name, page, shape.nonce)
	}
}
