// escape_test.go — the run-5 rider regression (terminal escape
// injection): untrusted server strings (run titles, refs, failure
// messages, step/attachment names, parameter values) must never emit
// terminal control sequences into the render output. The sanitizer
// strips whole CSI/OSC/DCS sequences and stray control bytes at the
// render boundary; the View()-level tests feed hostile payloads and
// assert nothing escapes raw.
package tui

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// --- unit: the sanitizer -------------------------------------------------------

func TestSanitizeTextStripsSequences(t *testing.T) {
	for _, tc := range []struct {
		name string
		in   string
		want string
	}{
		{"plain text passes", "nightly #42", "nightly #42"},
		{"OSC 52 clipboard (BEL)", "ok\x1b]52;c;aGVsbG8=\x07bad", "okbad"},
		{"OSC 52 clipboard (ST)", "ok\x1b]52;c;aGVsbG8=\x1b\\bad", "okbad"},
		{"OSC title", "\x1b]0;pwned\x07x", "x"},
		{"CSI color", "a\x1b[31mred", "ared"},
		{"CSI cursor move", "a\x1b[5;10Hb", "ab"},
		{"CSI clear screen", "a\x1b[2Jb", "ab"},
		{"CSI private param", "a\x1b[?25lb", "ab"},
		{"DCS", "a\x1bP1;2q\x1b\\b", "ab"},
		{"APC (kitty graphics)", "a\x1b_Gm=1\x1b\\b", "ab"},
		{"two-byte escape", "a\x1b(Bb", "ab"},
		{"bare ESC (2-byte escape)", "a\x1bb", "a"},
		{"dangling ESC at end", "ab\x1b", "ab"},
		{"backspace/bell/tab-cr", "a\x07b\x08c\rd\te", "abcde"},
		{"DEL", "a\x7fb", "ab"},
		{"C1 pair (UTF-8)", "a\xc2\x9bb", "ab"},
		{"multiline flattened in cells", "a\nb", "ab"},
		{"unicode passes", "féilte ✓ ✓ 図", "féilte ✓ ✓ 図"},
	} {
		if got := sanitizeText(tc.in); got != tc.want {
			t.Errorf("%s: sanitizeText(%q) = %q, want %q", tc.name, tc.in, got, tc.want)
		}
	}
}

func TestSanitizeTextFastPathIdentical(t *testing.T) {
	clean := "no control bytes here at all"
	if got := sanitizeText(clean); got != clean {
		t.Fatalf("fast path must be identity: %q", got)
	}
}

// sanitizeViewInvariants asserts the render-path invariants over a full
// View() frame: no OSC introducer, no private CSI, no APC/kitty, no
// DCS, and no raw C0 control byte other than the frame's own \n
// separators (lipgloss SGR color sequences are the only escapes a
// frame may legitimately carry).
func sanitizeViewInvariants(t *testing.T, v string) {
	t.Helper()
	for _, banned := range []string{
		"\x1b]",  // OSC
		"\x1b[?", // private-mode CSI (cursor keys, alt screen…)
		"\x1b>",  // keypad/DECPAM-shaped escapes
		"\x1b_G", // APC (kitty graphics)
		"\x1bP",  // DCS
		"\x1b(B", // charset two-byte escapes
	} {
		if strings.Contains(v, banned) {
			i := strings.Index(v, banned)
			lo := i - 30
			if lo < 0 {
				lo = 0
			}
			hi := i + 40
			if hi > len(v) {
				hi = len(v)
			}
			t.Fatalf("View() carries %q near %q", banned, v[lo:hi])
		}
	}
	for i := 0; i < len(v); i++ {
		c := v[i]
		if c == '\n' {
			continue
		}
		if c < 0x20 || c == 0x7f {
			t.Fatalf("View() carries raw control byte %q at %d near %q", c, i, v[maxInt(i-20, 0):minInt(i+20, len(v))])
		}
	}
}

// minInt/maxInt live in view.go (same package).

// --- View-level: the runs list (titles are server strings) ---------------------

func TestViewRunsHostileTitleSanitized(t *testing.T) {
	m := newTestModel()
	m = update(m, runsMsg{rows: []RunRow{{
		ID:        "r1",
		Title:     "ok\x1b]52;c;aGVsbG8=\x07\x1b[31mred\x1b[2Jpwn",
		Lifecycle: "done", Verdict: "passed",
		CreatedAt: time.Now().UnixMilli(),
	}}, total: 1, fetched: time.Now()})
	v := m.View()
	sanitizeViewInvariants(t, v)
	if !strings.Contains(v, "okredpwn") {
		t.Fatalf("the title's VISIBLE text must survive sanitization:\n%s", v)
	}
}

// --- View-level: the result detail (step names, params, error text) -------------

func TestViewResultDetailHostileStringsSanitized(t *testing.T) {
	m := loadedModel(t)
	m = update(m, tea.WindowSizeMsg{Width: 90, Height: 30}) // the classic one-pane flow
	m = update(m, key("enter"))                             // run detail
	d := RunDetail{}
	d.ID = "l1"
	d.Title = "t"
	d.Verdict = "failed"
	m = update(m, detailMsg{id: "l1", run: d, results: []ResultRow{{
		ID: "r1", FullName: "acme.\x1b]0;pwned\x07Login", Status: "failed",
		Duration: 100, Message: "\x1b[31mfail\x1b]52;c;aGVsbG8=\x07boom",
	}}})
	m = update(m, key("enter")) // result detail (steps tree)
	doc := resultDetailDoc{}
	doc.ID = "r1"
	doc.Name = "Login"
	doc.Status = "failed"
	doc.Error.Message = "fatal \x1b[2Jwipe"
	doc.Setup = []stepNode{{Name: "start \x1b[5;10Hjump", Status: "passed"}}
	doc.Steps = []stepNode{{
		Name: "submit \x1b]52;c;aGVsbG8=\x07", Status: "failed",
		Parameters: []paramPair{
			{Name: "user", Value: "a\x1b[?25lb"}, {Name: "tok\x1b[31m", Value: "v"},
		},
	}}
	doc.Teardown = []stepNode{{Name: "dump logs", Status: "broken"}}
	doc.Attachments = []attLink{{Link: attMeta{
		ID: "h1", OriginalName: "log\x1b]0;evil\x07.txt", ContentType: "text/plain", ContentLength: 10,
	}}}
	m = update(m, resultDetailMsg{runID: "l1", rowID: "r1", doc: doc})
	if !m.result.loaded {
		t.Fatal("result detail did not load")
	}
	v := m.View()
	sanitizeViewInvariants(t, v)
	// The visible text of every hostile string survives.
	for _, want := range []string{"start jump", "submit", "log.txt", "user=a", "fatal wipe"} {
		if !strings.Contains(v, want) {
			t.Errorf("visible text %q missing from the sanitized view", want)
		}
	}
}

// --- View-level: truncation never splits an escape sequence ---------------------

func TestTruncateStyledDanglingEscapeDropped(t *testing.T) {
	// A styled line (lipgloss SGR) longer than the cut width: the rune
	// loop can split the trailing SGR mid-sequence — the guard must drop
	// the dangling fragment instead of emitting a partial escape.
	styled := "\x1b[38;2;255;0;0m" + strings.Repeat("x", 40) + "\x1b[0m"
	for w := 2; w < 44; w++ {
		got := truncateStyled(nil, styled, w)
		if i := strings.LastIndexByte(got, 0x1b); i >= 0 {
			tail := got[i:]
			complete := false
			if len(tail) >= 2 && tail[1] == '[' {
				j := 2
				for j < len(tail) && tail[j] >= 0x20 && tail[j] <= 0x3f {
					j++
				}
				complete = j < len(tail) && tail[j] >= 0x40 && tail[j] <= 0x7e
			} else if len(tail) >= 2 {
				complete = true
			}
			if !complete {
				t.Fatalf("width %d left a dangling partial escape %q", w, tail)
			}
		}
	}
}

// --- the failure message path (truncateRunes gate) ------------------------------

func TestTruncateRunesSanitizes(t *testing.T) {
	in := "\x1b]52;c;aGVsbG8=\x07leak"
	if got := truncateRunes(in, 40); got != "leak" {
		t.Fatalf("truncateRunes must sanitize: %q", got)
	}
	if got := padRunes(in, 10); got != "leak      " {
		t.Fatalf("padRunes must sanitize: %q", got)
	}
}

// --- fix round: the raw sinks that bypassed the truncate gates ---------------

func TestViewResultDetailHeaderStringsSanitized(t *testing.T) {
	m := loadedModel(t)
	m = update(m, tea.WindowSizeMsg{Width: 90, Height: 30})
	m = update(m, key("enter")) // run detail
	d := RunDetail{}
	d.ID = "l\x1b]52;c;aGVsbG8=\x071" // hostile run id in the header line
	d.Title = "t"
	d.Verdict = "failed"
	d.FinishReason = "gate\x1b[2Jfailed" // hostile finish reason chip
	d.Properties = map[string]string{
		"executor.type": "ci\x1b[?25l",
		"executor.name": "jen\x1b]0;evil\x07kins",
		"build.url":     "https://ci.example/\x1b[31mred",
		"report.url":    "https://r.example/\x1b]52;c;zzz=\x07",
	}
	m = update(m, detailMsg{id: "l1", run: d, results: []ResultRow{{
		ID: "r1", FullName: "acme.Login", Status: "failed",
		Duration: 100, Message: "boom",
	}}})
	// The RUN-DETAIL header carries the hostile id chip + finish reason
	// + executor line: assert them on that view first.
	vHead := m.View()
	sanitizeViewInvariants(t, vHead)
	if !strings.Contains(vHead, "gatefailed") || !strings.Contains(vHead, "jenkins") {
		t.Fatalf("run-detail header text missing after sanitize:\n%s", vHead)
	}
	m = update(m, key("enter")) // result detail
	doc := resultDetailDoc{}
	doc.ID = "r1"
	doc.Name = "Login"
	doc.Status = "failed"
	// The header's raw sinks: hostile case id, suite label, top-level
	// parameters (the fix-round gaps).
	doc.TestCase.ID = "case\x1b]0;pwn\x07-9"
	doc.Labels = []struct {
		Name  string `json:"name"`
		Value string `json:"value"`
	}{{Name: "suite", Value: "acme.\x1b[2Jlogin"}}
	doc.Parameters = []paramPair{
		{Name: "env\x1b[?25l", Value: "prod\x1b]52;c;aGVsbG8=\x07"},
	}
	doc.Steps = []stepNode{{Name: "submit", Status: "failed"}}
	m = update(m, resultDetailMsg{runID: "l1", rowID: "r1", doc: doc})
	if !m.result.loaded {
		t.Fatal("result detail did not load")
	}
	v := m.View()
	sanitizeViewInvariants(t, v)
	for _, want := range []string{"case-9", "acme.login", "env=prod"} {
		if !strings.Contains(v, want) {
			t.Errorf("visible text %q missing from the sanitized view", want)
		}
	}
}

func TestSanitizeStyledDropsNonSGREscapes(t *testing.T) {
	// A styled line (lipgloss SGR) smuggling hostile sequences mid-string:
	// the belt keeps the SGR, drops everything else.
	in := "\x1b[31mred\x1b[0m \x1b]52;c;aGVsbG8=\x07clip\x1b[2Jwipe \x1b[?25lhide"
	got := sanitizeStyled(in)
	if got != "\x1b[31mred\x1b[0m clipwipe hide" {
		t.Fatalf("sanitizeStyled = %q", got)
	}
	// Clean styled lines pass through untouched.
	clean := "\x1b[38;2;255;0;0merror\x1b[0m plain"
	if got := sanitizeStyled(clean); got != clean {
		t.Fatalf("clean styled line mutated: %q", got)
	}
}

// --- run-8 finding 6: the dashboard sparkline caption (last.Title) -----------
// The caption's last-run title is uploader-controlled (testruns.title
// via POST /dashboards/data) and rides NO truncate gate at the pane
// layer — boxedWFill's cut is width-conditional and escapes are
// zero-width, so a short hostile title sailed through raw (OSC 52 =
// clipboard write from the viewer's terminal).

func TestSparklineCaptionHostileTitleSanitized(t *testing.T) {
	m := newTestModel()
	// benign newest title: the caption renders it verbatim
	benign := m.sparkline([]TrendPoint{
		{TestRunID: "r1", Title: "nightly #42", Counts: Counts{Passed: 9, Total: 12}},
	})
	if !strings.Contains(benign, "last: nightly #42") {
		t.Fatalf("benign title must render unchanged: %q", benign)
	}
	// hostile newest title (OSC 52 clipboard write + SGR + CSI
	// wipe/cursor-move): no sequence byte may reach the caption; the
	// title's VISIBLE text survives
	hostile := m.sparkline([]TrendPoint{
		{TestRunID: "r1", Title: "clean run", Counts: Counts{Passed: 9, Total: 12}},
		{TestRunID: "r2", Title: "ok\x1b]52;c;aGVsbG8=\x07\x1b[31mred\x1b[2Jpwn\x1b[5;10H", Counts: Counts{Failed: 3, Total: 12}},
	})
	for _, banned := range []string{"\x1b]", "aGVsbG8=", "\x1b[2J", "\x1b[5;10H"} {
		if strings.Contains(hostile, banned) {
			t.Fatalf("sparkline caption carries %q raw: %q", banned, hostile)
		}
	}
	if !strings.Contains(hostile, "last: okredpwn") {
		t.Fatalf("hostile title's visible text must survive: %q", hostile)
	}
	// an escape-only title sanitizes to empty → the honest em dash
	empty := m.sparkline([]TrendPoint{
		{TestRunID: "r1", Title: "\x1b]52;c;aGVsbG8=\x07", Counts: Counts{Passed: 1, Total: 1}},
	})
	if !strings.Contains(empty, "last: —") {
		t.Fatalf("escape-only title must render the em dash: %q", empty)
	}
}

func TestViewDashSparklineHostileLastTitleSanitized(t *testing.T) {
	m := loadedModel(t)
	m.openDashboards() // the read-only dashboards screen (fetch cmd not driven: the RENDER path is under test)
	m = update(m, dashListMsg{boards: []DashBoard{{ID: "b1", Name: "Trend board", Scope: "template"}}})
	m.dash.boards[0].Doc.Widgets = []DashWidget{
		{ID: "w1", Type: "verdict-trend", Title: "Trend"},
	}
	m = update(m, key("enter")) // open the board (cursor 0)
	if m.dash.openID != "b1" {
		t.Fatalf("board did not open: %q", m.dash.openID)
	}
	// the widget data a real fetch would deliver: the NEWEST point's
	// title is the uploader-controlled sink — OSC 52 clipboard write,
	// SGR, CSI clear/cursor-move
	trend := []TrendPoint{
		{TestRunID: "r1", Title: "clean run", CreatedAt: 1, Counts: Counts{Passed: 9, Total: 12}},
		{TestRunID: "r2", Title: "ok\x1b]52;c;aGVsbG8=\x07\x1b[31mred\x1b[2Jpwn\x1b[5;10H", CreatedAt: 2, Counts: Counts{Failed: 3, Broken: 1, Total: 12}},
	}
	data, err := json.Marshal(trend)
	if err != nil {
		t.Fatal(err)
	}
	m = update(m, dashDataMsg{boardID: "b1", widgets: []WidgetDataResult{
		{Ref: "w1", Type: "verdict-trend", Data: data},
	}})
	v := m.View()
	sanitizeViewInvariants(t, v)
	if !strings.Contains(v, "2 runs") {
		t.Fatalf("sparkline caption missing from the frame:\n%s", v)
	}
	if !strings.Contains(v, "last: okredpwn") {
		t.Fatalf("the newest title's VISIBLE text must survive sanitization:\n%s", v)
	}
}
