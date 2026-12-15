package server_test

// sse_reset_name_law_test.go — the cross-surface name law for the live
// stream's reset frame (openspec fix-live-stream-resume-reset, pin S3):
// the event name the server writes (live.ResumeResetFrame) IS the name
// the web live store acts on and the name the TUI's stream reader acts
// on. Three sources, one name, read FROM the sources — the shell-drift
// law's own road (shell_drift_law_test.go): no constant is lifted into
// the clients for the test's sake, and nothing under web/src or the TUI's
// sse.go changes to pass it.
//
// THE READER'S ROAD (the code review's D1): a regex over the RAW source
// takes the first match, comments included — a comment naming the right
// name above a renamed branch passed it vacuously, a comment naming a
// wrong name above the right branch red it falsely. So the reader lexes
// as the shell-drift law's test does: comments are stripped first (a
// comment is recognised only outside a string; a string is consumed
// whole), then EVERY compared literal is collected and the server's name
// must be AMONG them — an earlier comparison or a comment can neither
// fake a pass nor fake a red — and nothing left to read is a loud red
// that names the remedy. The reader proves its own reading below, on
// small inline fixtures (TestSSEResetFrameNameReaderSelfChecks): the
// comment-plus-rename mutant (M-c4) reds, the wrong-name comment over the
// right branch stays green, a renamed comparison is the loud red.
//
// Why a pin and not a constant: the server wrote `resume` from its first
// commit and both clients listened for `resume:reset` from theirs — the
// mismatch was original, invisible to every test, and the frame was
// ignored by every client for weeks. The mutants that red it: the
// server's name reverted (M-c1), either client's name changed (M-c2,
// M-c3), a comment carrying the right name above a renamed branch
// (M-c4). When a client's literal MOVES, this pin's reader moves with
// it — never the product.

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/live"
)

// stripComments removes // line comments and /* */ block comments — the
// shell-drift law's lexer for real. A comment is recognised only OUTSIDE
// a string ('…', "…" and `…` are consumed whole, so a // in a URL or an
// apostrophe in a comment never opens anything), and a comment's quotes
// never open a string. Strings stay intact: the compared literals ARE
// strings. A backtick string has no escapes (a Go raw string's law).
func stripComments(src string) string {
	var out strings.Builder
	for i, n := 0, len(src); i < n; {
		c := src[i]
		switch {
		case c == '/' && i+1 < n && src[i+1] == '/':
			j := strings.IndexByte(src[i:], '\n')
			if j < 0 {
				return out.String()
			}
			i += j // the newline stays
		case c == '/' && i+1 < n && src[i+1] == '*':
			j := strings.Index(src[i+2:], "*/")
			if j < 0 {
				return out.String()
			}
			i += 2 + j + 2
			out.WriteByte(' ')
		case c == '\'' || c == '"' || c == '`':
			j := i + 1
			for j < n && src[j] != c {
				if c != '`' && src[j] == '\\' && j+1 < n {
					j++
				}
				j++
			}
			out.WriteString(src[i:min(j+1, n)])
			i = j + 1
		default:
			out.WriteByte(c)
			i++
		}
	}
	return out.String()
}

// The comparisons: the web live store's frame dispatch against
// `frame.event`, the TUI stream reader's one constant.
var (
	webComparedName = regexp.MustCompile(`frame\.event === ['"]([A-Za-z:-]+)['"]`)
	tuiComparedName = regexp.MustCompile("const resumeReset = [\"`]([A-Za-z:-]+)[\"`]")
)

// comparedNames collects EVERY literal the comment-free source compares
// the reset frame's name against.
func comparedNames(src string, re *regexp.Regexp) []string {
	var out []string
	for _, m := range re.FindAllStringSubmatch(stripComments(src), -1) {
		out = append(out, m[1])
	}
	return out
}

// resetNameProblem reads both client sources and returns "" when the law
// holds, else the problem in words — the main test fatals on it, the
// self-checks assert on it.
func resetNameProblem(server, webSrc, tuiSrc string) string {
	webNames := comparedNames(webSrc, webComparedName)
	if len(webNames) == 0 {
		return "the web live store no longer compares frame.event against a quoted literal — move this pin's reader with it"
	}
	tuiNames := comparedNames(tuiSrc, tuiComparedName)
	if len(tuiNames) == 0 {
		return "the TUI stream reader no longer names its reset constant `resumeReset` — move this pin's reader with it"
	}
	if !slices.Contains(webNames, server) || !slices.Contains(tuiNames, server) {
		return fmt.Sprintf("the reset frame's name must be one name on every surface: server %q, web live store %q, TUI stream reader %q",
			server, webNames, tuiNames)
	}
	return ""
}

func TestSSEResetFrameNameMatchesBothClients(t *testing.T) {
	t.Parallel()
	server := live.ResumeResetFrame("x").Event
	if server == "" {
		t.Fatal("ResumeResetFrame writes no event name")
	}
	webSrc, err := os.ReadFile(filepath.Join("..", "..", "web", "src", "stores", "live.ts"))
	if err != nil {
		t.Fatalf("read the web live store's source: %v", err)
	}
	tuiSrc, err := os.ReadFile(filepath.Join("..", "tui", "sse.go"))
	if err != nil {
		t.Fatalf("read the TUI stream reader's source: %v", err)
	}
	if problem := resetNameProblem(server, string(webSrc), string(tuiSrc)); problem != "" {
		t.Fatal(problem)
	}
	t.Logf("S3: the server's %q is among the web live store's compared literals %q and the TUI stream reader's %q, comments stripped",
		server, comparedNames(string(webSrc), webComparedName), comparedNames(string(tuiSrc), tuiComparedName))
}

// TestSSEResetFrameNameReaderSelfChecks — the reader proves its own
// reading on small inline fixtures; the real sources are never touched.
// The three the code review named (the comment-plus-rename mutant M-c4,
// the false-red probe, the loud red), and three more of the same class
// (a block comment, a // inside a string, the TUI side).
func TestSSEResetFrameNameReaderSelfChecks(t *testing.T) {
	t.Parallel()
	const server = "resume:reset"
	const webRight = "if (frame.event === 'resume:reset') {\n  for (const c of this._consumers) c.onResume?.()\n"
	const tuiRight = "const resumeReset = \"resume:reset\"\n"
	cases := []struct{ name, web, tui, want string }{
		{
			"M-c4: a comment carrying the right name above a RENAMED branch is red — a comment is not a comparison",
			"// e.g. frame.event === 'resume:reset' fires the advisory\nif (frame.event === 'resume') {\n",
			tuiRight, `web live store ["resume"]`,
		},
		{
			"the false-red probe: a comment with a WRONG name above the right branch stays green",
			"// e.g. frame.event === 'resume' must never fire the advisory\n" + webRight,
			tuiRight, "",
		},
		{
			"no compared literal left is a loud red",
			"if (msg.event === 'resume:reset') {\n",
			tuiRight, "move this pin's reader with it",
		},
		{
			"a block comment is not a comparison either (M-c4 in its /* */ form)",
			"/* frame.event === 'resume:reset' */\nif (frame.event === 'resume') {\n",
			tuiRight, `web live store ["resume"]`,
		},
		{
			"a // inside a string never opens a comment (the comparison after it is still read)",
			"const u = 'http://x//y'\n" + webRight,
			tuiRight, "",
		},
		{
			"the TUI side: a comment naming the right constant above a renamed one is red",
			webRight, "// const resumeReset = \"resume:reset\"\nconst resumeReset = \"resume\"\n",
			`TUI stream reader ["resume"]`,
		},
		{
			"the TUI side: the constant renamed is the loud red",
			webRight, "const resetName = \"resume:reset\"\n", "move this pin's reader with it",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			problem := resetNameProblem(server, tc.web, tc.tui)
			if tc.want == "" {
				if problem != "" {
					t.Fatalf("want GREEN on this fixture, got %q", problem)
				}
				t.Logf("self-check GREEN: %s", tc.name)
				return
			}
			if !strings.Contains(problem, tc.want) {
				t.Fatalf("want a RED naming %q, got %q", tc.want, problem)
			}
			t.Logf("self-check RED: %s → %s", tc.name, problem)
		})
	}
}
