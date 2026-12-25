// shell_trace_notice_test.go — P19 of openspec add-trace-blocked-notice on the
// shell ShellHTML renders (design §3, §5; the proposal's P19): D7's three
// parts of ours beside the guard — the style element after the loader's, the
// closed <dialog> and its script in the boot slot right after the guard's
// script and before the bundle's tag, the script nonce'd where the shell
// carries a nonce and bare in the export — on both shapes; the four hooks the
// notice reads, each its own attribute in the vendored entry bundle; the token
// sync with web/src/styles/tokens.css; the wording law on the <dialog>
// element's markup alone. Read as a browser reads the document: the elements
// in order, each its opening tag's attributes and its body.
//
// Mutants (the change's tasks 5.1, read from the pins' letters): M19 a part
// of D7 dropped from the shell → TestShellTraceNoticeParts here, and the
// mirror's REQUIRED PRESENT; a part written late (after the bundle) or the
// script unnonce'd → the same; M20 a token line edited in the notice's style →
// TestShellNoticeTokensSync; M21 "Allow popups" written into the dialog's text
// (and M12, the vendored advice as the text) → TestShellTraceNoticeWording;
// a re-vendor that drops a hook → TestShellTraceNoticeHooks.
//
// And P31 of openspec fix-notice-state-keyboard-shield
// (TestShellNoticeKeyboardShield): the notice's script carries the one
// keyboard shield. Its mutants: MK1 the shield removed, MK4 the listener on
// the document with a plain stopPropagation, MK9 a second keydown listener;
// a re-vendor that hears keyup or keypress reds the same pin.
package reports_test

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/reports"
)

// shellElement is one element of a shell document as the pins read it: where
// it starts and ends in the page, its opening tag's attributes (between the
// tag name and ">") and its body.
type shellElement struct {
	start, end  int
	attrs, body string
}

var (
	shellStyleRe  = regexp.MustCompile(`(?s)<style([^>]*)>(.*?)</style>`)
	shellDialogRe = regexp.MustCompile(`(?s)<dialog([^>]*)>(.*?)</dialog>`)
)

// shellElements reads a shell document's elements of one kind, in document
// order; the count read must equal the count of the opening tags (a regex
// that saw fewer than the page carries is a broken read, never a pass).
func shellElements(t *testing.T, page, openTag string, re *regexp.Regexp) []shellElement {
	t.Helper()
	ms := re.FindAllStringSubmatchIndex(page, -1)
	if len(ms) != strings.Count(page, openTag) {
		t.Fatalf("%s elements read = %d, opening tags = %d", openTag, len(ms), strings.Count(page, openTag))
	}
	out := make([]shellElement, 0, len(ms))
	for _, m := range ms {
		out = append(out, shellElement{start: m[0], end: m[1], attrs: page[m[2]:m[3]], body: page[m[4]:m[5]]})
	}
	return out
}

// noticeStyle is the shell's trace notice style element (D7's first part): the
// one <style> whose body carries the notice's root class — the loader's style
// element is the shell's other.
func noticeStyle(t *testing.T, page, where string) shellElement {
	t.Helper()
	styles := shellElements(t, page, "<style", shellStyleRe)
	var found []shellElement
	for _, s := range styles {
		if strings.Contains(s.body, ".tor-trace-notice {") {
			found = append(found, s)
		}
	}
	if len(found) != 1 {
		t.Fatalf("%s: trace notice style elements = %d, want exactly one (D7's first part, REQUIRED PRESENT — M19):\n%s", where, len(found), page)
	}
	return found[0]
}

// noticeDialog is the shell's trace notice dialog (D7's second part): the
// document's one <dialog> element.
func noticeDialog(t *testing.T, page, where string) shellElement {
	t.Helper()
	dialogs := shellElements(t, page, "<dialog", shellDialogRe)
	if len(dialogs) != 1 {
		t.Fatalf("%s: <dialog> elements = %d, want exactly one (D7's second part, REQUIRED PRESENT — M19):\n%s", where, len(dialogs), page)
	}
	return dialogs[0]
}

// scriptSpans reads a shell document's script elements with their positions.
func scriptSpans(t *testing.T, page string) []shellElement {
	t.Helper()
	ms := shellScriptRe.FindAllStringSubmatchIndex(page, -1)
	if len(ms) != strings.Count(page, "<script") {
		t.Fatalf("script elements read = %d, <script tags = %d", len(ms), strings.Count(page, "<script"))
	}
	out := make([]shellElement, 0, len(ms))
	for _, m := range ms {
		out = append(out, shellElement{start: m[0], end: m[1], attrs: strings.TrimSpace(page[m[2]:m[3]]), body: page[m[4]:m[5]]})
	}
	return out
}

// TestShellTraceNoticeParts: both shapes ShellHTML renders — the nonce'd
// served shell and the bare export — carry D7's three parts, each exactly
// once: the style element after the loader's, inside the head; the closed
// dialog (a modal alertdialog named by its title and described by its text
// and its command) after the guard's script and before the notice's own
// script; the script right after the guard's and before the bundle's <script
// src>, carrying the document's nonce when it has one and no nonce attribute
// when it has none, and naming neither window.open nor the host — so the
// mirror's D6 predicate finds the guard alone. The nonce attribute rides the
// script and nothing else of D7.
func TestShellTraceNoticeParts(t *testing.T) {
	t.Parallel()
	for _, shape := range []struct {
		name  string
		nonce string
	}{
		{"the served mount's shell", "n0nce0123"},
		{"the offline export's index.html", ""},
	} {
		where := shape.name
		page := string(reports.ShellHTML(reports.ShellOptions{ReportName: "notice", ReportUUID: "run-1", Nonce: shape.nonce}))

		scripts := scriptSpans(t, page)
		guard, notice, bundle := -1, -1, -1
		for i, s := range scripts {
			if strings.Contains(s.body, "window.open") && strings.Contains(s.body, `"trace.playwright.dev"`) {
				if guard >= 0 {
					t.Fatalf("%s: the window.open guard's script appears twice", where)
				}
				guard = i
			}
			if strings.Contains(s.body, "tor-trace-notice") {
				if notice >= 0 {
					t.Fatalf("%s: the trace notice's script appears twice (REQUIRED PRESENT exactly once)", where)
				}
				notice = i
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
		if notice < 0 {
			t.Fatalf("%s: the shell carries no trace notice script (D7's third part, REQUIRED PRESENT — M19):\n%s", where, page)
		}
		n := scripts[notice]
		if notice != guard+1 {
			t.Errorf("%s: the trace notice's script (script #%d) is not right after the guard's (script #%d)", where, notice, guard)
		}
		if notice > bundle {
			t.Errorf("%s: the trace notice's script (script #%d) follows the bundle (script #%d)", where, notice, bundle)
		}
		switch {
		case shape.nonce != "" && !strings.Contains(n.attrs, `nonce="`+shape.nonce+`"`):
			t.Errorf("%s: the trace notice's script carries no nonce: <script %s>", where, n.attrs)
		case shape.nonce == "" && strings.Contains(n.attrs, "nonce="):
			t.Errorf("%s: a document without a nonce carries one on the trace notice's script: <script %s>", where, n.attrs)
		}
		for _, banned := range []string{`window.open`, `trace.playwright.dev`, `</script>`} {
			if strings.Contains(n.body, banned) {
				t.Errorf("%s: the trace notice's script carries %q (the mirror's D6 predicate must find the guard alone; no value may end a script element)", where, banned)
			}
		}

		// THE DIALOG: closed, after the guard's script, before its own (the
		// script runs at parse and finds the dialog above it).
		d := noticeDialog(t, page, where)
		if d.start < scripts[guard].end {
			t.Errorf("%s: the trace notice's dialog precedes the guard's script's end", where)
		}
		if d.end > n.start {
			t.Errorf("%s: the trace notice's dialog follows its script", where)
		}
		for _, attr := range []string{
			`id="tor-trace-notice"`, `class="tor-trace-notice"`, `role="alertdialog"`, `aria-modal="true"`,
			`aria-labelledby="tor-trace-notice-title"`, `aria-describedby="tor-trace-notice-text tor-trace-notice-cmd"`,
			`data-testid="tor-trace-notice"`,
		} {
			if !strings.Contains(d.attrs, attr) {
				t.Errorf("%s: the trace notice's <dialog> lacks %s: <dialog%s>", where, attr, d.attrs)
			}
		}
		if openAttr.MatchString(d.attrs) {
			t.Errorf("%s: the trace notice's <dialog> is written open (closed, it renders nothing; the idle mount is the release's): <dialog%s>", where, d.attrs)
		}
		if strings.Contains(d.attrs, "nonce") {
			t.Errorf("%s: the nonce attribute rides D7's script alone, never its dialog: <dialog%s>", where, d.attrs)
		}

		// THE STYLE: its own element, after the loader's, inside the head.
		styles := shellElements(t, page, "<style", shellStyleRe)
		s := noticeStyle(t, page, where)
		loader := -1
		for i, st := range styles {
			if strings.Contains(st.body, ".allure-app-loader {") {
				loader = i
			}
		}
		if loader < 0 {
			t.Fatalf("%s: the shell carries no loader style element", where)
		}
		if s.start < styles[loader].end {
			t.Errorf("%s: the trace notice's style element precedes the loader's end (D7 writes it after the loader's)", where)
		}
		if head := strings.Index(page, "</head>"); s.end > head {
			t.Errorf("%s: the trace notice's style element is not in the head", where)
		}
		if strings.Contains(s.attrs, "nonce") {
			t.Errorf("%s: the nonce attribute rides D7's script alone, never its style: <style%s>", where, s.attrs)
		}
	}
}

// openAttr matches the boolean `open` attribute among a tag's attributes.
var openAttr = regexp.MustCompile(`(^|\s)open(\s|$)`)

// TestShellTraceNoticeHooks: the hooks the notice's script reads — every
// [data-testid="…"] selector of its body — are the four the design names, and
// each is in the vendored entry bundle AS ITS OWN ATTRIBUTE
// ("data-testid":"<id>", never a substring: attachment-modal-preview-toggle
// and test-result-attachment-header carry two of these names inside longer
// ids). A re-vendor that drops or renames a hook reds here, never silently in
// a browser (there the notice would stop showing and the vendored dialog
// would show as before the change).
func TestShellTraceNoticeHooks(t *testing.T) {
	t.Parallel()
	js, _, err := reports.ShellAssets()
	if err != nil {
		t.Fatal(err)
	}
	bundle, _, ok := reports.VendoredFile(js)
	if !ok {
		t.Fatalf("the vendored entry bundle %s is not embedded", js)
	}
	page := string(reports.ShellHTML(reports.ShellOptions{ReportName: "hooks", ReportUUID: "run-1"}))
	var body string
	for _, s := range scriptSpans(t, page) {
		if strings.Contains(s.body, "tor-trace-notice") {
			body = s.body
		}
	}
	if body == "" {
		t.Fatal("the shell carries no trace notice script")
	}
	var read []string
	for _, m := range hookSelectorRe.FindAllStringSubmatch(body, -1) {
		read = append(read, m[1])
	}
	sort.Strings(read)
	want := []string{"attachment-download-button", "attachment-modal", "pw-trace-popup-blocked", "test-result-attachment"}
	if !sameKeyOrder(read, want) {
		t.Errorf("the trace notice's script reads the hooks %v, want exactly %v (a hook added or dropped is the design's to record)", read, want)
	}
	for _, hook := range read {
		if !strings.Contains(string(bundle), `"data-testid":"`+hook+`"`) {
			t.Errorf("the vendored entry bundle %s lacks the hook %s as its own attribute (\"data-testid\":\"%s\"): the notice reads it — a re-vendor that drops or renames it reds here", js, hook, hook)
		}
	}
}

var hookSelectorRe = regexp.MustCompile(`\[data-testid="([a-z0-9-]+)"\]`)

// cssDeclaration reads a custom-property declaration: its name and its value
// as written between the colon and the semicolon.
var cssDeclaration = regexp.MustCompile(`(--[a-z0-9-]+)\s*:\s*([^;]+);`)

// cssComment is a block comment, stripped before declarations are read.
var cssComment = regexp.MustCompile(`(?s)/\*.*?\*/`)

// torDeclarations is the set of a style text's --tor-* declarations, each
// "name: value" with both sides of the colon as written.
func torDeclarations(style string) map[string]bool {
	out := map[string]bool{}
	for _, m := range cssDeclaration.FindAllStringSubmatch(cssComment.ReplaceAllString(style, ""), -1) {
		if strings.HasPrefix(m[1], "--tor-") {
			out[m[1]+": "+m[2]] = true
		}
	}
	return out
}

// TestShellNoticeTokensSync (the sync law's shape, as the brand binding's):
// every --tor-* declaration of the notice's style is a declaration of
// web/src/styles/tokens.css — the name and the value byte-identical on both
// sides of the colon (M20: a token line edited in the notice's style reds
// here). The --color-* and --font-* slots the style reads are the mount's
// binding's and are not its declarations.
func TestShellNoticeTokensSync(t *testing.T) {
	t.Parallel()
	page := string(reports.ShellHTML(reports.ShellOptions{ReportName: "tokens", ReportUUID: "run-1"}))
	ours := torDeclarations(noticeStyle(t, page, "the shell").body)
	if len(ours) == 0 {
		t.Fatal("the trace notice's style declares no --tor-* token (the sync pin reads declarations; none is a broken style)")
	}
	// The path is constant (no variable part), so gosec reads no inclusion: no directive.
	raw, err := os.ReadFile(filepath.Join("..", "..", "web", "src", "styles", "tokens.css"))
	if err != nil {
		t.Fatalf("web/src/styles/tokens.css (the --tor-* tokens' one source): %v", err)
	}
	tokens := torDeclarations(string(raw))
	var drifted []string
	for decl := range ours {
		if !tokens[decl] {
			drifted = append(drifted, decl)
		}
	}
	sort.Strings(drifted)
	for _, decl := range drifted {
		t.Errorf("the trace notice's style declares %s, which is not a declaration of web/src/styles/tokens.css byte for byte (M20: a token line edited in the notice's style; the sync law: the copy follows the source)", decl)
	}
}

// TestShellTraceNoticeWording: THE WORDING LAW on the <dialog> element's
// markup alone — never the whole shell, where the notice's script carries the
// vendored dialog's test id in its selector and its style's comment names the
// class. The markup names the instance, the hosted viewer, the download and
// show-trace, and a case-insensitive search for popup, retry, blocked, allow
// and trace.playwright.dev finds nothing in it: the viewer's advice is never
// written there (M12 the advice as the text, M21 "Allow popups"). Every copy
// is read — the standing one and the no-download one as add-trace-blocked-
// notice's design §2 records them, and the refused and the failed one as
// fix-embedded-report-download-window's design §4 records them (P24c: the
// four new strings verbatim, the standing four unchanged; MF3 a refused copy
// edited, MF10 a failed string dropped).
func TestShellTraceNoticeWording(t *testing.T) {
	t.Parallel()
	page := string(reports.ShellHTML(reports.ShellOptions{ReportName: "wording", ReportUUID: "run-1"}))
	d := noticeDialog(t, page, "the shell")
	markup := page[d.start:d.end]
	lower := strings.ToLower(markup)
	for _, banned := range []string{"popup", "retry", "blocked", "allow", "trace.playwright.dev"} {
		if strings.Contains(lower, banned) {
			t.Errorf("the trace notice's <dialog> markup carries %q: the viewer's advice, which can never succeed under the guard (M12, M21)", banned)
		}
	}
	for _, named := range []string{"instance", "hosted playwright trace viewer", "download", "show-trace"} {
		if !strings.Contains(lower, named) {
			t.Errorf("the trace notice's <dialog> markup does not name %q", named)
		}
	}
	for _, want := range []string{
		`This trace stays on the instance`,
		`Testorama keeps attachments on this instance and does not open the hosted Playwright trace viewer. To view the trace, download the file, then open it with Playwright's trace viewer:`,
		`npx playwright show-trace &lt;file&gt;`,
		`>Download trace</button>`,
		`>Close</button>`,
		`This trace is no longer on the instance`,
		`The attachment was pruned from this instance by retention, so there is no file to download or open.`,
		// fix-embedded-report-download-window, design §4: the notice's refused
		// state (an error answer on the mount's attachment path) and its failed
		// variant — the copy verbatim, static text the Go wording law reads
		`This attachment is not available right now`,
		`The instance's storage did not give this attachment's file: it was removed, or the storage did not answer. Nothing was saved. Reload the page and try again. If the file was removed, the report then shows it as not found; for a finished test run this can take up to five minutes. To get it back, upload it again, or ask the test run's owner to upload it.`,
		`This attachment could not be loaded`,
		`Nothing was saved. Try again; if it still fails, ask the test run's owner for the file.`,
	} {
		if !strings.Contains(markup, want) {
			t.Errorf("the trace notice's <dialog> markup lacks the copy %q (verbatim, as the designs record it)", want)
		}
	}
}

var (
	// keydownListenerRe is any keydown listener the notice's script could add.
	keydownListenerRe = regexp.MustCompile(`addEventListener\(\s*["']keydown["']|\bonkeydown\b`)
	// shieldListenerRe is the one shield, whole: on the window, in the capture
	// phase, reading the dialog's own open state, stopping the immediate
	// propagation, reading no key and preventing no default; opening its own
	// line, so a line comment is no shield.
	shieldListenerRe = regexp.MustCompile(`(?m)^\s*window\.addEventListener\('keydown', \(event\) => \{\s*if \(dialog\.open\) event\.stopImmediatePropagation\(\);\s*\}, true\);`)
	// blockCommentRe is a block comment: a shield inside one is no shield.
	blockCommentRe = regexp.MustCompile(`(?s)/\*.*?\*/`)
	// otherKeyListenerRe is a listener for a key event the shield does not stop.
	otherKeyListenerRe = regexp.MustCompile("addEventListener\\(\\s*[\"'`](keyup|keypress)[\"'`]")
)

// TestShellNoticeKeyboardShield (P31): both shapes ShellHTML renders carry a
// notice script with exactly one keydown listener, the shield's; and no
// vendored file adds a keyup or keypress listener, which the shield would not
// stop. The behaviour (no key reaches the viewer, the notice's own keys work)
// is the journey cell notice-keeps-the-keyboard's.
func TestShellNoticeKeyboardShield(t *testing.T) {
	t.Parallel()
	for _, shape := range []struct{ name, nonce string }{
		{"the served mount's shell", "n0nce0123"},
		{"the offline export's index.html", ""},
	} {
		page := string(reports.ShellHTML(reports.ShellOptions{ReportName: "shield", ReportUUID: "run-1", Nonce: shape.nonce}))
		var body string
		for _, s := range scriptSpans(t, page) {
			if strings.Contains(s.body, "tor-trace-notice") {
				body = blockCommentRe.ReplaceAllString(s.body, "")
			}
		}
		if body == "" {
			t.Fatalf("%s: the shell carries no trace notice script", shape.name)
		}
		if n := len(keydownListenerRe.FindAllString(body, -1)); n != 1 {
			t.Errorf("%s: the notice's script carries %d keydown listeners, want exactly one (MK1 the shield removed, MK9 a second one)", shape.name, n)
		}
		if !shieldListenerRe.MatchString(body) {
			t.Errorf("%s: the notice's script carries no shield of the one shape: on the window, capture phase, `if (dialog.open) event.stopImmediatePropagation()` (MK4: on the document with a plain stop)", shape.name)
		}
	}

	names, err := reports.AssetNames()
	if err != nil {
		t.Fatal(err)
	}
	keydownFiles := 0
	for _, name := range names {
		raw, _, ok := reports.VendoredFile(name)
		if !ok {
			t.Fatalf("the vendored file %s is not embedded", name)
		}
		if keydownListenerRe.Match(raw) {
			keydownFiles++
		}
		if m := otherKeyListenerRe.Find(raw); m != nil {
			t.Errorf("the vendored file %s adds a listener the notice's shield does not stop: %s (the shield stops keydown alone)", name, m)
		}
	}
	// THE WITNESS: the search reads the vendored listeners it is about
	if keydownFiles == 0 {
		t.Error("no vendored file adds a keydown listener: the search for key listeners is blind")
	}
}
