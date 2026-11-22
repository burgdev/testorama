// progressbar.go — the TTY upload progress bar (openspec
// add-upload-progress): ONE redrawing ANSI line for the CI family's
// upload lanes, hand-rolled with stdlib only — no charm stack, so the
// thin client renders it identically (the bar is plain-core material
// like ui.go, not a styled overlay). Degradation law (the spec's gate):
//
//   - the bar renders only when the caller's gate resolved OPEN
//     (internal/commands decides; see ProgressGate) — pipes, redirects
//     and CI keep today's line output byte-identical;
//   - frames never contain a newline: redraw is \r\x1b[2K on ONE line,
//     so a stray ^J merely moves the frame down a row instead of
//     scrolling a frame per tick (^J-safe, no scroll spam);
//   - frames degrade segment-by-segment when the terminal is narrow
//     (rate drops first, then elapsed, then files) and hard-truncate
//     with an ellipsis as the last resort — a frame wider than the
//     terminal would wrap and break the one-line invariant;
//   - unknown totals (streaming watch) render a spinner with
//     cumulative counters — no invented denominators;
//   - monochrome by ruling: no colors, so NO_COLOR needs no special
//     case and the bar reads the same on every terminal.
package cli

import (
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"
)

// Progress mode spellings (--progress=auto|on|off).
const (
	ProgressAuto = "auto"
	ProgressOn   = "on"
	ProgressOff  = "off"
)

// ParseProgressMode canonicalizes one --progress value. Unknown values
// are errors (the caller wraps them with its command name).
func ParseProgressMode(v string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case ProgressAuto:
		return ProgressAuto, nil
	case ProgressOn:
		return ProgressOn, nil
	case ProgressOff:
		return ProgressOff, nil
	}
	return "", fmt.Errorf("unknown progress mode %q (auto|on|off)", v)
}

// WriterIsTerminal is the CLI TTY law (the same char-device check the
// package's progress lanes have used since add-streaming-import):
// an *os.File backed by a character device. Stdlib-only so it holds in
// every build flavor; non-file writers are never terminals.
func WriterIsTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	st, err := f.Stat()
	if err != nil {
		return false
	}
	return st.Mode()&os.ModeCharDevice != 0
}

// ciEnvVars: any one of these set (non-empty) marks a CI runner. The
// generic CI plus the well-known vendor markers cover every runner the
// ecosystem de-facto standardized on; a local shell never sets them.
var ciEnvVars = []string{
	"CI", // GitHub Actions, GitLab, CircleCI, Woodpecker, … (the convention)
	"GITHUB_ACTIONS",
	"GITLAB_CI",
	"JENKINS_URL",
	"TEAMCITY_VERSION",
	"BUILDKITE",
	"TF_BUILD",               // Azure Pipelines
	"BITBUCKET_BUILD_NUMBER", // Bitbucket Pipelines
	"DRONE",
	"CIRRUS_CI",
	"CODEBUILD_BUILD_ID", // AWS CodeBuild
}

// RunningUnderCI reports whether the process runs inside a CI runner
// (openspec add-upload-progress: CI keeps line output even when a pty
// is attached — some runners allocate one).
func RunningUnderCI() bool { return runningUnderCI(os.Getenv) }

func runningUnderCI(getenv func(string) string) bool {
	for _, k := range ciEnvVars {
		if v := getenv(k); v != "" && !(k == "CI" && strings.EqualFold(v, "false")) {
			return true
		}
	}
	return false
}

// ProgressAutoWanted reports whether the AUTO mode's conditions hold
// for the two writers the bar touches: stdout (the terminal contract)
// and the narration writer the bar renders on. CI always loses the bar
// (some runners allocate a pty; a progress bar in CI logs is noise).
func ProgressAutoWanted(stdout, narr io.Writer) bool {
	return !RunningUnderCI() && WriterIsTerminal(stdout) && WriterIsTerminal(narr)
}

// ProgressGate resolves the bar gate once per invocation:
//
//   - off never renders;
//   - --format json (the machine lane) and quiet (-q, below info)
//     never render — the same two laws runstatus.go pinned;
//   - verbose and above keep today's per-batch lines instead (the
//     runstatus law: the status lane is the DEFAULT level's rendering);
//   - on forces the bar past the TTY/CI checks (explicit user demand —
//     a scripted pty, a curious `--progress=on | tee`); auto defers to
//     ProgressAutoWanted's verdict.
//
// The caller owns construction: gate open → NewProgressBar, gate
// closed → nil (every ProgressBar method is nil-safe).
func ProgressGate(mode string, level Level, format string, auto bool) bool {
	switch mode {
	case ProgressOff:
		return false
	case ProgressOn:
	default: // auto (ParseProgressMode canonicalized the input)
		if !auto {
			return false
		}
	}
	return format == "text" && level == LevelInfo
}

// barFrameEvery is the minimum spacing between painted frames; redraw
// churn faster than this is invisible and corrupts scrollback capture.
const barFrameEvery = 80 * time.Millisecond

// barTick drives the clock/spinner when no explicit event repaints:
// fast enough that the spinner animates and the rate decays visibly,
// slow enough to be noise-free (identical frames are skipped anyway).
const barTick = 150 * time.Millisecond

// barSpinner is the braille spinner cycle for unknown-totals stretches.
var barSpinner = []rune{'⠋', '⠙', '⠹', '⠸', '⠼', '⠴', '⠦', '⠧', '⠇', '⠏'}

// barDefaultWidth is the fallback frame width when the terminal size
// cannot be queried (windows, a non-Fd writer): a frame that fits 80
// columns fits every terminal a human plausibly uses.
const barDefaultWidth = 80

// ProgressBar meters an upload on one redrawing line:
//
//	⠋ discovering files — 1,234 found · 3s
//	⠋ uploading 1,234 files (108.2 MiB) · 1s
//	↷ uploading 96.4/108.2 MiB · 1,178/1,234 files · 34s · 2.8 MiB/s
//	↷ uploading 12.4 MiB · 156 files · 34s · 372 KiB/s      (totals unknown)
//
// Feed it through the phase API: Phase labels a spinner stretch,
// Found counts a discovery walk, Totals pins the denominators,
// InflightStart/Add meter one request body (call Start again per retry
// attempt — a pipe body is single-consumption and rebuilt), Landed
// folds one acked batch into the cumulative counters. Note lifts the
// line for a plain log line; Finish resolves it into the one-line
// summary (+ report link); End is the error-path broom.
//
// The bar is hidden until it has something to show (a phase, totals,
// or a landed batch), so a streaming watch stays silent until its
// first batch lands. All methods are nil-safe.
type ProgressBar struct {
	w     io.Writer
	now   func() time.Time
	every time.Duration
	width int

	mu       sync.Mutex
	start    time.Time
	tickStop chan struct{}
	stopped  bool
	done     bool // Finish/End landed: terminal, no frame may paint
	active   bool // a frame is on screen
	lastText string
	lastAt   time.Time
	spin     int

	phase    string // spinner label for an unknown-totals stretch
	found    int    // files discovered so far (discovery display)
	totF     int    // total files, 0 = unknown
	totB     int64  // total bytes, 0 = unknown
	landedF  int    // files landed (acknowledged batches)
	landedB  int64  // bytes landed
	inflight int64  // bytes fed into the current in-flight body
}

// NewProgressBar builds the bar over w. The caller has already won the
// gate (ProgressGate); w is the narration writer (stderr in the CI
// family). The clock/spinner ticker runs until Finish or End.
func NewProgressBar(w io.Writer) *ProgressBar {
	width := terminalWidth(w)
	if width <= 0 {
		width = barDefaultWidth // pty-less harnesses report 0×0; degrade wide, not narrow
	}
	b := &ProgressBar{
		w:        w,
		now:      time.Now,
		every:    barFrameEvery,
		width:    width,
		start:    time.Now(),
		tickStop: make(chan struct{}),
	}
	go func() {
		t := time.NewTicker(barTick)
		defer t.Stop()
		for {
			select {
			case <-b.tickStop:
				return
			case <-t.C:
				b.render()
			}
		}
	}()
	return b
}

// Phase labels a spinner stretch with unknown totals (discovery,
// resume probes): the bar becomes visible with the label.
func (b *ProgressBar) Phase(label string) {
	if b == nil {
		return
	}
	b.mu.Lock()
	b.phase = label
	b.mu.Unlock()
	b.render()
}

// Found records the discovery walk's running file count.
func (b *ProgressBar) Found(n int) {
	if b == nil {
		return
	}
	b.mu.Lock()
	b.found = n
	b.mu.Unlock()
	b.render()
}

// Totals pins the denominators (files, bytes) — the upload frames gain
// their X/Y fractions and the discovery phase label hands over to the
// prepared-upload frame. Zero values mean unknown and are ignored.
func (b *ProgressBar) Totals(files int, bytes int64) {
	if b == nil {
		return
	}
	b.mu.Lock()
	b.phase = "" // the denominators replace the spinner's label
	b.found = 0  // …and its discovery count
	if files > 0 {
		b.totF = files
	}
	if bytes > 0 {
		b.totB = bytes
	}
	b.mu.Unlock()
	b.render()
}

// InflightStart begins metering a request body (each attempt: pipes are
// single-consumption, a retry rebuilds from zero).
func (b *ProgressBar) InflightStart() {
	if b == nil {
		return
	}
	b.mu.Lock()
	b.inflight = 0
	b.mu.Unlock()
}

// InflightAdd advances the in-flight body's byte count (a counting
// reader on the zip stream feeds it; render throttles itself so the
// read path stays cheap).
func (b *ProgressBar) InflightAdd(n int64) {
	if b == nil || n <= 0 {
		return
	}
	b.mu.Lock()
	b.inflight += n
	b.mu.Unlock()
	b.render()
}

// Landed folds one acknowledged batch into the cumulative counters and
// clears the in-flight body.
func (b *ProgressBar) Landed(files int, bytes int64) {
	if b == nil {
		return
	}
	b.mu.Lock()
	b.landedF += files
	b.landedB += bytes
	b.inflight = 0
	b.mu.Unlock()
	b.render()
}

// Note lifts any active frame and prints one plain line — the event
// lines that print while the bar owns the terminal row.
func (b *ProgressBar) Note(format string, a ...any) {
	if b == nil {
		return
	}
	line := fmt.Sprintf(format, a...)
	b.mu.Lock()
	defer b.mu.Unlock()
	b.clearLocked()
	fmt.Fprintln(b.w, line)
}

// Finish resolves the line: the frame is replaced by the one-line
// summary and, when reportURL is non-empty, the report link beneath
// it. A bar that landed nothing prints no summary (the caller's own
// outcome lines carry that case — the zero-batch resume path).
func (b *ProgressBar) Finish(reportURL string) {
	if b == nil {
		return
	}
	b.stopTicker()
	b.mu.Lock()
	defer b.mu.Unlock()
	b.done = true
	b.clearLocked()
	if b.landedF == 0 && b.landedB == 0 {
		return
	}
	summary := fmt.Sprintf("↷ uploaded %s file%s (%s) in %s", commaCount(b.landedF), pluralFiles(b.landedF),
		formatBytes(b.landedB), b.elapsedLocked())
	if reportURL != "" {
		summary += "\nreport → " + reportURL
	}
	fmt.Fprintln(b.w, summary)
}

// End is the error-path broom: the lane goes terminal, any frame is
// lifted, no summary prints (the failure already printed through Note).
func (b *ProgressBar) End() {
	if b == nil {
		return
	}
	b.stopTicker()
	b.mu.Lock()
	defer b.mu.Unlock()
	b.done = true
	b.clearLocked()
}

func (b *ProgressBar) stopTicker() {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.stopped {
		b.stopped = true
		close(b.tickStop)
	}
}

// clearLocked lifts any active frame and invalidates the frame cache.
func (b *ProgressBar) clearLocked() {
	if b.active {
		fmt.Fprint(b.w, "\r\x1b[2K")
	}
	b.active = false
	b.lastText = ""
}

// render paints the current frame when one is due (callers that hold
// no lock). The throttle check runs BEFORE the frame builds: the hot
// path (InflightAdd per zip read) costs one clock read under the
// mutex, and a paint lands at most once per window with the newest
// state — the ticker is the backstop between events.
func (b *ProgressBar) render() {
	if b == nil {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.done || !b.visibleLocked() {
		return
	}
	now := b.now()
	if b.active && now.Sub(b.lastAt) < b.every {
		return
	}
	text := b.frameLocked()
	if text == "" || text == b.lastText {
		return
	}
	fmt.Fprint(b.w, "\r\x1b[2K"+text)
	b.active = true
	b.lastText, b.lastAt = text, now
	b.spin = (b.spin + 1) % len(barSpinner)
}

// visibleLocked reports whether the bar has anything to show.
func (b *ProgressBar) visibleLocked() bool {
	return b.phase != "" || b.totF > 0 || b.totB > 0 || b.landedF > 0 || b.landedB > 0
}

// frameLocked builds the one-line frame (callers hold the mutex).
func (b *ProgressBar) frameLocked() string {
	up := b.landedB + b.inflight
	switch {
	case up > 0 || b.landedF > 0:
		var segs []string
		segs = append(segs, fracBytes(up, b.totB))
		if b.totF > 0 {
			segs = append(segs, commaCount(b.landedF)+"/"+commaCount(b.totF)+" files")
		} else {
			segs = append(segs, commaCount(b.landedF)+" files")
		}
		segs = append(segs, b.elapsedLocked())
		if r := b.rateLocked(up); r != "" {
			segs = append(segs, r)
		}
		return b.fitLocked("↷ uploading", segs)
	default:
		label := b.phase
		if label == "" && (b.totF > 0 || b.totB > 0) {
			label = fmt.Sprintf("uploading %s files (%s)", commaCount(b.totF), formatBytes(b.totB))
		}
		if label == "" {
			return ""
		}
		if b.found > 0 {
			label += " — " + commaCount(b.found) + " found"
		}
		return b.fitLocked(string(barSpinner[b.spin]), []string{label, b.elapsedLocked()})
	}
}

// fitLocked assembles prefix + segs (joined with " · ") into a frame
// at most the terminal is wide, degrading right-to-left: rate, elapsed,
// files drop before the counters do; the last resort truncates with an
// ellipsis. A wrapped frame would break the one-line redraw invariant.
func (b *ProgressBar) fitLocked(prefix string, segs []string) string {
	width := b.width
	if width < 20 {
		width = 20
	}
	try := func(keep int) string {
		parts := segs[:keep]
		return prefix + " " + strings.Join(parts, " · ")
	}
	for keep := len(segs); keep >= 1; keep-- {
		if s := try(keep); runeLen(s) <= width {
			return s
		}
	}
	s := try(1)
	runes := []rune(s)
	if runeLen(s) > width && width > 1 {
		runes = runes[:width-1]
		return string(runes) + "…"
	}
	return string(runes)
}

// elapsedLocked renders the wall clock since bar start (stable width
// per magnitude so frames do not jitter).
func (b *ProgressBar) elapsedLocked() string {
	d := b.now().Sub(b.start).Round(time.Second)
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%ds", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%dm%02ds", int(d.Minutes()), int(d.Seconds())%60)
	default:
		return fmt.Sprintf("%dh%02dm", int(d.Hours()), int(d.Minutes())%60)
	}
}

// rateLocked renders the cumulative average transfer rate (bytes over
// the whole elapsed window — an honest, monotone number; windowed
// rates flicker). Empty before the first second ticks.
func (b *ProgressBar) rateLocked(up int64) string {
	sec := b.now().Sub(b.start).Seconds()
	if sec < 1 || up <= 0 {
		return ""
	}
	return formatBytes(int64(float64(up)/sec)) + "/s"
}

// fracBytes renders "50.0/100.0 MiB" (the unit factored out when both
// magnitudes share it) or "3.0 KiB/100.0 MiB" when they differ — a
// mid-transfer KiB count against a MiB total reads honestly either way.
// A zero total renders the bare counter (unknown denominators are
// never invented).
func fracBytes(up, tot int64) string {
	if tot <= 0 {
		return formatBytes(up)
	}
	a, b := formatBytes(up), formatBytes(tot)
	if i := strings.IndexByte(a, ' '); i > 0 && a[i:] == b[strings.IndexByte(b, ' '):] {
		return a[:i] + "/" + b
	}
	return a + "/" + b
}

// commaCount renders 19600 as 19,600.
func commaCount(n int) string {
	s := fmt.Sprint(n)
	if len(s) <= 3 {
		return s
	}
	var b strings.Builder
	pre := len(s) % 3
	if pre > 0 {
		b.WriteString(s[:pre])
	}
	for i := pre; i < len(s); i += 3 {
		if b.Len() > 0 {
			b.WriteByte(',')
		}
		b.WriteString(s[i : i+3])
	}
	return b.String()
}

func pluralFiles(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

// formatBytes renders a byte count at human scale with one decimal:
// "512 B", "45.3 KiB", "108.2 MiB", "1.4 GiB".
func formatBytes(n int64) string {
	switch {
	case n < 1024:
		return fmt.Sprintf("%d B", n)
	case n < 1<<20:
		return trimZero(float64(n)/(1<<10), "KiB")
	case n < 1<<30:
		return trimZero(float64(n)/(1<<20), "MiB")
	default:
		return trimZero(float64(n)/(1<<30), "GiB")
	}
}

func trimZero(v float64, unit string) string {
	s := fmt.Sprintf("%.1f %s", v, unit)
	return s
}

// runeLen counts runes (frames carry symbols; byte length would
// mis-truncate).
func runeLen(s string) int { return len([]rune(s)) }
