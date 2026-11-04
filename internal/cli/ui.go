// Package cli renders Testorama's terminal output (change add-cli-logging):
// one status palette from DESIGN.md, styled rendering on color-capable TTYs
// (Lip Gloss styles + Bubbles spinner/table), and byte-identical PLAIN
// rendering everywhere else. Degradation rules (spec: output discipline):
//
//   - styled only when the writer is a terminal AND NO_COLOR is unset AND
//     TERM != dumb — anything else (pipes, files, CI) gets the plain path;
//   - plain output contains no ANSI escapes and no box drawing: aligned
//     columns separated by two spaces, so CI logs stay greppable and
//     NO_COLOR output is byte-identical to piped output;
//   - --json paths never go through this package's decoration.
//
// Thin-client split (openspec add-thin-client): this file is the PLAIN
// CORE — fmt-based, zero third-party dependencies, always compiled. The
// charm stack (Lip Gloss + Bubbles) is an overlay selected per build:
// styled.go (default build) wires the lipgloss backend, styled_none.go
// (build tag `nostyle`) wires the plain backend so the thin binary
// compiles without a single charm package — plain by construction, not
// by runtime detection. Command code is untouched by the split: it calls
// the same UI methods in both builds.
//
// The palette mirrors DESIGN.md's status tokens (statuses stay
// "Allure-true"; brand accents use the tor-teal/spring ramp): passed is
// spring, failed red, broken amber, skipped gray, unknown violet.
package cli

import (
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
)

// Counts is the CLI-side mirror of the API counters object (spec 01
// vocabulary); cmd converts its wire structs into this.
type Counts struct {
	Passed, Failed, Broken, Skipped, Unknown, Total, Flaky int64
}

// styleBackend renders the styled variants of UI output. The plain
// variants live here (plainBackend) so the default build keeps its
// byte-identical plain path for pipes/NO_COLOR — the backend only owns
// the rendering that differs between builds.
type styleBackend interface {
	// styled reports whether the styled path is active at all.
	styled() bool
	// header renders a section header title.
	header(title string) string
	// meta renders a dim metadata fragment.
	meta(s string) string
	// accent renders an emphasized fragment (testRun ids, refs).
	accent(s string) string
	// bold renders a bolded fragment.
	bold(s string) string
	// status renders one status word in its status color.
	status(s string) string
	// marker renders an OK/WARN/FAIL marker (doctor-style lines).
	marker(level string) string
	// fail/warn/good render literal words in the status palette.
	fail(s string) string
	warn(s string) string
	good(s string) string
	// countsLine renders the styled counters line.
	countsLine(c Counts) string
	// table renders the bordered table (styled path only).
	table(w io.Writer, headers []string, rows [][]string)
	// errorPrefix renders "cmd:" for ErrorLine.
	errorPrefix(cmd string) string
	// spinnerLoop animates a label on w until done closes (styled path
	// only; serialized against the caller's Stop via stopMu).
	spinnerLoop(w io.Writer, label string, done <-chan struct{}, stopMu *sync.Mutex)
}

// plainBackend is the zero-dependency renderer: every fragment passes
// through unchanged. It backs the `nostyle` build AND every non-TTY run
// of the default build — one plain path, byte-identical everywhere.
type plainBackend struct{}

func (plainBackend) styled() bool               { return false }
func (plainBackend) header(title string) string { return title }
func (plainBackend) meta(s string) string       { return s }
func (plainBackend) accent(s string) string     { return s }
func (plainBackend) bold(s string) string       { return s }
func (plainBackend) status(s string) string     { return s }
func (plainBackend) marker(level string) string {
	// Plain markers pad OK to the WARN/FAIL width so columns line up.
	if level == "OK" {
		return "OK  "
	}
	return level // WARN / FAIL are already 4 chars
}
func (plainBackend) fail(s string) string { return s }
func (plainBackend) warn(s string) string { return s }
func (plainBackend) good(s string) string { return s }
func (plainBackend) countsLine(c Counts) string {
	return fmt.Sprintf("passed=%d failed=%d broken=%d skipped=%d unknown=%d total=%d flaky=%d",
		c.Passed, c.Failed, c.Broken, c.Skipped, c.Unknown, c.Total, c.Flaky)
}
func (plainBackend) table(w io.Writer, headers []string, rows [][]string) {
	tablePlain(w, headers, rows)
}
func (plainBackend) errorPrefix(cmd string) string                               { return cmd + ":" }
func (plainBackend) spinnerLoop(io.Writer, string, <-chan struct{}, *sync.Mutex) {}

// UI renders one command's output. Construct with New; zero values are
// not usable.
//
// Verbosity + stream split (change add-cli-verbosity): the UI owns TWO
// writers — w carries RESULTS (tables, detail lines, --json documents:
// stdout, always shown) and logw carries NARRATION (headers, meta
// lines, status narration: stderr by default, gated by the level
// ladder in level.go). New(w) keeps the single-writer legacy behavior
// (logw = w, level info) so direct constructors — tests above all —
// see today's bytes; production commands build through NewNarrated so
// pipes stay clean: data on stdout, telling on stderr.
type UI struct {
	w      io.Writer
	logw   io.Writer
	level  Level
	styled bool
	sb     styleBackend
}

// New builds a UI over w. Styled output requires the styled build
// (no `nostyle` tag), a terminal writer and colors enabled (no NO_COLOR,
// TERM != dumb); everything else gets the plain backend. Narration
// defaults to w itself at level info (the single-writer legacy lane).
func New(w io.Writer) *UI {
	sb := newStyleBackend(w)
	return &UI{w: w, logw: w, level: LevelInfo, styled: sb.styled(), sb: sb}
}

// NewNarrated builds the production UI: results on w (stdout),
// narration on logw (stderr) filtered at level. A nil logw falls back
// to w; a zero level defaults to info so a hand-built UI never goes
// silent by accident.
func NewNarrated(w, logw io.Writer, level Level) *UI {
	u := New(w)
	if logw != nil {
		u.logw = logw
	}
	if level == levelUnset {
		level = LevelInfo
	}
	u.level = level
	return u
}

// Styled reports whether the styled path is active.
func (u *UI) Styled() bool { return u.styled }

// Writer exposes the underlying results writer.
func (u *UI) Writer() io.Writer { return u.w }

// NarrationWriter exposes the narration writer (headers, meta lines).
func (u *UI) NarrationWriter() io.Writer { return u.logw }

// Level reports the effective narration level.
func (u *UI) Level() Level { return u.level }

// SetLevel retargets the narration level (nil-safe default: info).
func (u *UI) SetLevel(l Level) {
	if l == levelUnset {
		l = LevelInfo
	}
	u.level = l
}

// At reports whether narration of class l renders at the current level
// (call-site gate for blocks that are cheaper to skip than to render).
func (u *UI) At(l Level) bool { return u.level >= l }

// Line prints one plain RESULT line on the results writer (stdout in
// production): tables' detail lines, query output, action outcomes.
// Results are never level-gated — -q quiets narration, not data.
// Narration callers use Note/Contract/Header/Meta instead.
func (u *UI) Line(format string, a ...any) {
	fmt.Fprintf(u.w, format+"\n", a...)
}

// Note prints one narration line of class l on the narration writer
// (stderr in production); hidden when the level is below l.
func (u *UI) Note(l Level, format string, a ...any) {
	if u.level < l {
		return
	}
	fmt.Fprintf(u.logw, format+"\n", a...)
}

// Contract prints a contract line on the narration writer at ANY
// level: the run command's finish + exit lines (and upload's outcome
// lines) are the invocation's contract, not narration — quiet keeps
// them (spec: add-cli-verbosity).
func (u *UI) Contract(format string, a ...any) {
	fmt.Fprintf(u.logw, format+"\n", a...)
}

// Header prints a bold section header; sub rides along dim. Headers
// are narration: stderr lane, hidden below info (quiet drops them).
func (u *UI) Header(title, sub string) {
	if u.level < LevelInfo {
		return
	}
	if sub != "" {
		if u.styled {
			u.Note(LevelInfo, "%s %s", u.sb.header(title), u.sb.meta(sub))
		} else {
			u.Note(LevelInfo, "%s — %s", title, sub)
		}
		return
	}
	u.Note(LevelInfo, "%s", u.sb.header(title))
}

// Meta prints a dim metadata line — narration: stderr lane, hidden
// below info.
func (u *UI) Meta(format string, a ...any) {
	if u.level < LevelInfo {
		return
	}
	u.Note(LevelInfo, "%s", u.sb.meta(fmt.Sprintf(format, a...)))
}

// Status colors one status word (result status, verdict, or lifecycle).
func (u *UI) Status(s string) string { return u.sb.status(s) }

// Marker renders an OK/WARN/FAIL marker (doctor-style lines).
func (u *UI) Marker(level string) string { return u.sb.marker(level) }

// Dim dims a fragment (ids, paths, timestamps) in composed lines.
func (u *UI) Dim(s string) string { return u.sb.meta(s) }

// Fail renders a fragment in the failed color, Warn in amber, Good in
// spring — for words that must stay literal (log level tokens like
// ERROR/WARN keep their spelling; only the color changes).
func (u *UI) Fail(s string) string { return u.sb.fail(s) }

func (u *UI) Warn(s string) string { return u.sb.warn(s) }

func (u *UI) Good(s string) string { return u.sb.good(s) }

// Accent emphasizes a fragment (testRun ids, refs) in composed lines.
func (u *UI) Accent(s string) string { return u.sb.accent(s) }

// Bold emphasizes a fragment.
func (u *UI) Bold(s string) string { return u.sb.bold(s) }

// CountsLine renders the counters line: colored per-status counts plus
// total and flaky, e.g. "✓ 12  ✗ 1  ✱ 3  ↷ 2  · 0  = 18  flaky 1".
// Plain mode renders the greppable "passed=12 failed=1 …" form.
func (u *UI) CountsLine(c Counts) string {
	if !u.styled {
		return fmt.Sprintf("passed=%d failed=%d broken=%d skipped=%d unknown=%d total=%d flaky=%d",
			c.Passed, c.Failed, c.Broken, c.Skipped, c.Unknown, c.Total, c.Flaky)
	}
	return u.sb.countsLine(c)
}

// Table renders headers/rows: a bordered table with a styled header row on
// TTYs, aligned two-space-separated columns otherwise. Cell values are
// pre-rendered strings (callers may pre-color status words via Status).
func (u *UI) Table(headers []string, rows [][]string) {
	if len(rows) == 0 {
		u.Meta("(no rows)")
		return
	}
	if !u.styled {
		tablePlain(u.w, headers, rows)
		return
	}
	u.sb.table(u.w, headers, rows)
}

// tablePlain is the plain table renderer: two-space-separated aligned
// columns with a dashed separator — no box drawing, greppable in CI logs.
func tablePlain(w io.Writer, headers []string, rows [][]string) {
	widths := make([]int, len(headers))
	for i, h := range headers {
		widths[i] = len(h)
	}
	for _, r := range rows {
		for i, c := range r {
			if i < len(widths) && len(c) > widths[i] {
				widths[i] = len(c)
			}
		}
	}
	emit := func(cells []string) {
		var b strings.Builder
		for i, c := range cells {
			if i == len(cells)-1 {
				b.WriteString(c) // last column: no trailing pad
				break
			}
			b.WriteString(c)
			b.WriteString(strings.Repeat(" ", widths[i]-len(c)+2))
		}
		fmt.Fprintln(w, b.String())
	}
	emit(headers)
	sep := make([]string, len(headers))
	for i, h := range headers {
		sep[i] = strings.Repeat("-", len(h))
	}
	emit(sep)
	for _, r := range rows {
		emit(r)
	}
}

// ErrorLine prints a command error: the message prefixed by the command
// name, red when styled, plain otherwise (stderr-flavored but written to
// the UI's writer so tests capture it).
func (u *UI) ErrorLine(cmd, msg string) {
	u.Line("%s %s", u.sb.errorPrefix(cmd), msg)
}

// colorGate reports whether w is even a candidate for styling before the
// backend's own detection runs (NO_COLOR and TERM=dumb degrade to plain
// in every build — one law, checked once).
func colorGate(w io.Writer) bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	if os.Getenv("TERM") == "dumb" {
		return false
	}
	return true
}
