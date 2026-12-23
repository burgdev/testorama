// runstatus.go — testo run's text-mode upload narration. The per-batch
// lines were pipeline debugging wearing a user-facing badge (twelve
// near-identical `files=50 batchId=… counters=…` lines per run), so the
// default rendering is (openspec fix-run-wrapper-terminal-and-status):
//
//   - an INTERACTIVE TERMINAL: a FIXED FOOTER ROW on the terminal's
//     last row, inside a scroll region of the rows above it, so the
//     wrapped command's rows are never touched (the command shares this
//     terminal and writes mid-line); the frame changes only when a
//     batch or a tus file lands (no clock, no animation; identical
//     frames skipped; at most one repaint per uploadFrameEvery); a line
//     of narration while the command runs takes the footer row (the
//     latest stays until the next frame) and prints again as an
//     ordinary line after the command exits; the footer follows a
//     resize and is lifted at the finish and on every other exit path.
//   - every other stream (a pipe, a file, CI) and a terminal where the
//     footer falls back to nothing (--progress off, CI without --progress
//     on, a dumb or unset TERM, a size unknown or under the floor,
//     Windows): no per-batch lines at all — the journal-replay notices,
//     warnings, errors and the finish + exit contract lines print as
//     before, plus ONE `uploaded N files in B batches` summary off a
//     terminal (`frame(true)` on one) replacing the batch narration; on
//     a terminal that falls back to nothing, narration while the command
//     runs is held and printed after it exits: nothing of testo lands in
//     a row the command writes.
//   - -v / --verbose / TESTORAMA_VERBOSE=1 (add-cli-verbosity: the
//     global ladder): full per-batch lines in BOTH modes — the lane is
//     NOT installed at verbose or above, nor at quiet (-q drops the
//     start lines and the status; warnings, errors and the contract
//     lines remain).
//
// The one-line `\r` redraw is retired here (the wrapped command owns the
// rows); `watch` and `upload` keep their bar (internal/cli's
// ProgressBar: they own their row).
//
// The machine-readable lane is untouched: --format json keeps emitting
// the same event objects — only this text rendering changed.
package commands

import (
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/burgdev/testorama/internal/cli"
)

// uploadFrameEvery is the minimum spacing between footer frames:
// redraw churn faster than this is invisible to humans.
const uploadFrameEvery = 80 * time.Millisecond

// footerMinRows and footerMinCols are the floor under which the footer
// falls back to nothing: below ten rows the region would show fewer
// than nine of the command's rows; a frame narrower than twenty columns
// has no room for a counter.
const (
	footerMinRows = 10
	footerMinCols = 20
)

// footerWaiting is the frame's words from the command's start until the
// first batch lands (the arrow prefix is the frame's).
const footerWaiting = "waiting for results"

// sigWinch is SIGWINCH — 28 on Linux and darwin — spelled by its value
// so the thin client still cross-compiles for Windows, where
// syscall.SIGWINCH is undefined, the footer never arms (R7) and the
// signal never arrives.
const sigWinch = syscall.Signal(28)

// runPhase is where the wrapped command stands.
type runPhase int

const (
	phaseIdle    runPhase = iota // before the command starts: lines print at once
	phaseRunning                 // the command runs: narration never lands in its rows
	phaseAfter                   // the command exited: the end lines open on a fresh row
)

// uploadStatus is the run lane's status renderer. All writes go through
// the progress event stream (route, emit), so it never races the agent:
// it renders on the same goroutine that landed the upload, under one
// mutex.
type uploadStatus struct {
	w      io.Writer
	prefix string  // event-line prefix for the off-terminal summary
	isTTY  bool    // the package's cliTTY law: the summary's form and the hold law
	ui     *cli.UI // verdict coloring; plain by construction off-TTYs
	snap   func() (seen, uploaded int)
	now    func() time.Time                 // injectable clock (throttle tests)
	size   func() (rows, cols int, ok bool) // the terminal's size; nil = cli.TerminalSize(w)

	mu       sync.Mutex
	batches  int    // batches landed this invocation (batch + journal)
	counters counts // cumulative run counters (last ack wins)
	verdict  string // rolling verdict (live acks carry one)
	lastText string // last frame painted on the footer row (identical frames are skipped)
	lastAt   time.Time
	gen      int64 // bumped when the line resolves; kills pending redraws
	done     bool  // finish/end landed: terminal — no frame may paint again

	// The footer lane.
	wantFooter bool // resolve()'s verdict (design D2's step 6)
	armed      bool // the region is set and the frame stands on row height
	height     int  // the height the footer was armed with (its row)
	width      int  // the terminal's columns at the arm (the frame's fit)
	winch      chan os.Signal
	resizes    int // SIGWINCH handled while armed (pins read it)

	// Narration on a terminal (design D4, D5).
	phase   runPhase
	ran     bool     // the command started: the cursor's column is unknown from here on
	held    []string // narration produced while the command ran
	settled bool     // the fresh row opened and the held lines printed (once per run)
}

// newUploadStatus builds the renderer over w. TTY detection follows the
// package's own cliTTY law (os.File + char device): the thin build
// carries no terminal library, and pipes/CI must stay line-clean.
// snap reads the watcher's bookkeeping (files seen / files uploaded
// this invocation); a nil snap drops the file segment (unit tests).
func newUploadStatus(w io.Writer, prefix string, snap func() (seen, uploaded int)) *uploadStatus {
	isTTY := false
	if f, ok := w.(*os.File); ok {
		isTTY = cliTTY(f)
	}
	return &uploadStatus{w: w, prefix: prefix, isTTY: isTTY, ui: cli.New(w), snap: snap, now: time.Now}
}

// resolve settles the status mode once, in design D2's order:
//
//  1. --progress off: nothing while the command runs;
//  2. stderr not a terminal (cliTTY): nothing, today's line mode;
//  3. under CI unless --progress on: nothing;
//  4. TERM unset or dumb: nothing;
//  5. the size unknown, fewer than footerMinRows or footerMinCols: nothing;
//  6. otherwise the footer.
//
// `on` forces past the CI check alone, never onto a non-terminal (a
// scroll region in a file is not a degraded bar).
func (u *uploadStatus) resolve(mode string) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.wantFooter = false
	switch mode {
	case cli.ProgressOff:
		return
	case cli.ProgressOn:
	default: // auto (ParseProgressMode canonicalized the input)
		if cli.RunningUnderCI() {
			return
		}
	}
	if !u.isTTY {
		return
	}
	term := strings.ToLower(strings.TrimSpace(os.Getenv("TERM")))
	if term == "" || term == "dumb" {
		return
	}
	rows, cols, ok := u.sizeOf()
	if !ok || rows < footerMinRows || cols < footerMinCols {
		return
	}
	u.wantFooter = true
}

// arm opens the command's window: from here on narration is held (or
// takes the footer row). On the footer it is the ARM, before the child
// starts, in ONE write: index (IND: at the bottom of a full screen it
// scrolls the start lines up one row, mid-screen it moves the cursor
// down one blank row, and it never touches the column, unlike a line
// feed under ONLCR), save cursor (DECSC), set the scroll region to rows
// 1 to H-1 (DECSTBM; it homes the cursor), address row H (CUP), erase
// it (EL 2), write the waiting frame, restore the cursor (DECRC), cursor
// up one row (CUU): the command's output opens on the blank row above
// the footer, INSIDE the region, whether the cursor stood mid-screen or
// on the bottom row when the wrapper started. Without the index and the
// cursor-up a command that starts on the bottom row writes every line
// over the footer and never scrolls.
func (u *uploadStatus) arm() {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.phase = phaseRunning
	if !u.wantFooter {
		return
	}
	rows, cols, ok := u.sizeOf() // read again: resolve ran seconds ago
	if !ok || rows < footerMinRows || cols < footerMinCols {
		u.wantFooter = false
		return
	}
	u.height, u.width = rows, cols
	prefix, segs := u.currentSegments()
	fmt.Fprint(u.w, u.armWriteLocked(u.fit(prefix, segs)))
	u.armed = true
	u.lastText, u.lastAt = joinFrame(prefix, segs), u.now()
	u.watchWinchLocked()
}

// started marks the command as running: from here the cursor's column
// is the command's, so the first end line owes a fresh row.
func (u *uploadStatus) started() {
	u.mu.Lock()
	u.ran = true
	u.mu.Unlock()
}

// exited marks the command's exit: the footer stays armed through the
// tail flush (its batches repaint it); narration from here on prints at
// the first end line, after the fresh row and the held lines.
func (u *uploadStatus) exited() {
	u.mu.Lock()
	u.phase = phaseAfter
	u.mu.Unlock()
}

// route runs one progress event through the status lane. It returns
// true when the event was consumed (frame update or deliberate
// silence) and no plain event line should print; events that still
// print return false and MUST print through emit, which lands the line
// in ONE critical section with the footer's state — a concurrent frame
// repaint can never glue onto the line, and the line can never land in
// a row the command is writing.
func (u *uploadStatus) route(name string, kv ...any) bool {
	switch name {
	case "batch":
		u.noteBatch(kv...)
		return true
	case "tus":
		return true // byte-level transfer narration is verbose material
	case "tus.done":
		u.redraw(false) // the file counters moved; repaint
		return true
	case "heartbeat":
		return true // cadence noise; verbose keeps the lines
	}
	if name == "finish" {
		u.finish(kv...)
	}
	return false
}

// noteBatch folds one landed batch into the counters and repaints.
func (u *uploadStatus) noteBatch(kv ...any) {
	u.mu.Lock()
	u.batches++
	u.scanKV(kv...)
	u.mu.Unlock()
	u.redraw(false)
}

// scanKV pulls counters / verdict / lifecycle out of an event's kv
// pairs (callers hold the mutex).
func (u *uploadStatus) scanKV(kv ...any) {
	for i := 0; i+1 < len(kv); i += 2 {
		k, ok := kv[i].(string)
		if !ok {
			continue
		}
		switch k {
		case "counters":
			if c, ok := kv[i+1].(counts); ok {
				u.counters = c
			}
		case "verdict":
			if v, ok := kv[i+1].(string); ok {
				u.verdict = v
			}
		}
	}
}

// genAny marks a synchronous repaint: no generation expectation —
// paint whatever the current state is (the caller sequenced it).
const genAny int64 = -1

// redraw repaints the footer with the current state.
func (u *uploadStatus) redraw(force bool) {
	u.redrawGen(genAny, force)
}

// redrawGen is redraw with a generation guard: expect is the generation
// the repaint was armed against (genAny for synchronous calls), and a
// repaint whose generation no longer matches — or that arrives after the
// lane went terminal (finish/end) or the footer was lifted — dies BEFORE
// painting, under the SAME mutex hold as the paint. Throttled frames are
// coalesced: one delayed repaint is armed and lands the newest state.
func (u *uploadStatus) redrawGen(expect int64, force bool) {
	u.mu.Lock()
	if u.done || !u.armed || (expect != genAny && expect != u.gen) {
		u.mu.Unlock()
		return
	}
	now := u.now()
	text := u.frame(false)
	if !force {
		if text == u.lastText {
			u.mu.Unlock()
			return
		}
		if now.Sub(u.lastAt) < uploadFrameEvery {
			gen := u.gen
			delay := uploadFrameEvery - now.Sub(u.lastAt)
			u.mu.Unlock()
			time.AfterFunc(delay, func() {
				u.redrawGen(gen, false)
			})
			return
		}
	}
	fmt.Fprint(u.w, u.footerWriteLocked(u.fittedFrame(false)))
	u.lastText, u.lastAt = text, now
	u.mu.Unlock()
}

// armWriteLocked is the arm's one write (callers hold the mutex):
// IND, DECSC, DECSTBM 1..H-1, CUP H, EL 2, the frame, DECRC, CUU.
func (u *uploadStatus) armWriteLocked(text string) string {
	return "\x1bD\x1b7" + u.regionWriteLocked(text) + "\x1b8\x1b[A"
}

// footerWriteLocked is one repaint (callers hold the mutex): DECSC,
// CUP H, EL 2, the frame fitted to the width, DECRC.
func (u *uploadStatus) footerWriteLocked(text string) string {
	return "\x1b7" + u.addressWriteLocked(text) + "\x1b8"
}

// regionWriteLocked sets the region and addresses the frame row.
func (u *uploadStatus) regionWriteLocked(text string) string {
	return fmt.Sprintf("\x1b[1;%dr", u.height-1) + u.addressWriteLocked(text)
}

// addressWriteLocked addresses row H, erases it and writes text.
func (u *uploadStatus) addressWriteLocked(text string) string {
	return fmt.Sprintf("\x1b[%d;1H\x1b[2K%s", u.height, text)
}

// liftLocked lifts the footer (callers hold the mutex), idempotent: the
// region is reset with the height it was armed with, the frame row is
// erased, the cursor restored.
func (u *uploadStatus) liftLocked() {
	if !u.armed {
		return
	}
	u.armed = false
	fmt.Fprint(u.w, "\x1b7\x1b[r"+u.addressWriteLocked("")+"\x1b8")
}

// resized handles SIGWINCH while armed: the size is read again, the
// footer is lifted with the height it was armed with and armed again
// with the new one when the size still clears the floor; nothing else
// is cleared on a resize.
func (u *uploadStatus) resized() {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.done || !u.armed {
		return
	}
	u.resizes++
	u.liftLocked()
	rows, cols, ok := u.sizeOf()
	if !ok || rows < footerMinRows || cols < footerMinCols {
		return
	}
	u.height, u.width = rows, cols
	prefix, segs := u.currentSegments()
	fmt.Fprint(u.w, u.armWriteLocked(u.fit(prefix, segs)))
	u.armed = true
	u.lastText, u.lastAt = joinFrame(prefix, segs), u.now()
}

// watchWinchLocked relays SIGWINCH to resized() while the footer is
// armed (callers hold the mutex; resized() takes it itself).
func (u *uploadStatus) watchWinchLocked() {
	if u.winch != nil {
		return
	}
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, sigWinch)
	u.winch = ch
	go func() {
		for range ch {
			u.resized()
		}
	}()
}

// stopWinchLocked ends the SIGWINCH relay (callers hold the mutex).
func (u *uploadStatus) stopWinchLocked() {
	if u.winch == nil {
		return
	}
	signal.Stop(u.winch) // from here on no send reaches the channel
	close(u.winch)
	u.winch = nil
}

// currentSegments is the frame as it stands: the waiting words until
// the first batch or file lands, then the live frame (callers hold the
// mutex).
func (u *uploadStatus) currentSegments() (string, []string) {
	if u.batches == 0 && u.uploadedFiles() == 0 {
		return "↷", []string{footerWaiting}
	}
	return u.segments(false)
}

// fittedFrame is the live or final frame fitted to the terminal's
// width (callers hold the mutex).
func (u *uploadStatus) fittedFrame(final bool) string {
	prefix, segs := u.segments(final)
	return u.fit(prefix, segs)
}

// segments builds the frame's prefix and segments (callers hold the
// mutex); frame joins them.
//
//	↷ [uploading 34/45, batch 3, run total=14 verdict=failed]
//	↷ [uploaded 34 files in 3 batches, run total=14 verdict=failed]
func (u *uploadStatus) segments(final bool) (prefix string, segs []string) {
	if final {
		s := fmt.Sprintf("uploaded %s file%s", humanCount(u.uploadedFiles()), plural(u.uploadedFiles()))
		if n := u.batches; n > 0 {
			s += fmt.Sprintf(" in %s batch%s", humanCount(n), pluralBatch(n))
		}
		segs = []string{s}
	} else {
		seen, up := u.files()
		s := fmt.Sprintf("uploading %s", humanCount(up))
		if seen > 0 && seen >= up {
			s += "/" + humanCount(seen)
		}
		segs = []string{s}
		if u.batches > 0 {
			segs = append(segs, fmt.Sprintf("batch %s", humanCount(u.batches)))
		}
	}
	if u.counters.Total > 0 {
		s := fmt.Sprintf("run total=%s", humanCount(int(u.counters.Total)))
		if u.verdict != "" {
			s += " verdict=" + u.ui.Status(u.verdict)
		}
		segs = append(segs, s)
	}
	return "↷", segs
}

// frame builds the status text whole (callers hold the mutex):
//
//	↷ uploading 34/45 · batch 3 · run total=14 verdict=failed
//	↷ uploaded 45 files in 3 batches · run total=14 verdict=failed
func (u *uploadStatus) frame(final bool) string {
	prefix, segs := u.segments(final)
	return joinFrame(prefix, segs)
}

// fit degrades a frame to the terminal's width by the progress bar's
// own rule (cli.ProgressBar's fitLocked, its law copied here with its
// comment: the zone under internal/cli is the two size-query files, so
// no shared helper there): prefix + segs joined with " · ", segments
// dropping right-to-left while the frame is too wide, the last resort
// truncating with an ellipsis — a wrapped footer row would break the
// last-row law. The run frame may carry SGR for the verdict, so the
// measure is the runes the sequence leaves visible.
func (u *uploadStatus) fit(prefix string, segs []string) string {
	width := u.width
	if width < footerMinCols {
		width = footerMinCols
	}
	try := func(keep int) string { return joinFrame(prefix, segs[:keep]) }
	for keep := len(segs); keep >= 1; keep-- {
		if s := try(keep); visibleLen(s) <= width {
			return s
		}
	}
	s := try(1)
	if visibleLen(s) > width && width > 1 {
		return truncateVisible(s, width-1) + "…"
	}
	return s
}

func joinFrame(prefix string, segs []string) string {
	if prefix == "" {
		return strings.Join(segs, " · ")
	}
	return prefix + " " + strings.Join(segs, " · ")
}

// csiLen reports the length of the CSI sequence s opens with (ESC [
// then parameters and intermediates, then the final byte), 0 when s
// opens with none.
func csiLen(s string) int {
	if len(s) < 3 || s[0] != 0x1b || s[1] != '[' {
		return 0
	}
	j := 2
	for j < len(s) && s[j] >= 0x20 && s[j] <= 0x3f {
		j++
	}
	if j >= len(s) {
		return len(s) // unterminated: the whole rest is the sequence
	}
	return j + 1
}

// visibleLen counts the runes a string leaves on the terminal (every
// CSI sequence excluded).
func visibleLen(s string) int {
	n := 0
	for i := 0; i < len(s); {
		if c := csiLen(s[i:]); c > 0 {
			i += c
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		_ = r
		n++
		i += size
	}
	return n
}

// truncateVisible cuts a string after n visible runes, keeping every
// CSI sequence whole: those before the cut, and those after it (a reset
// at the end of a coloured segment must still land, or the ellipsis
// would inherit the colour).
func truncateVisible(s string, n int) string {
	var b strings.Builder
	seen := 0
	for i := 0; i < len(s); {
		if c := csiLen(s[i:]); c > 0 {
			b.WriteString(s[i : i+c])
			i += c
			continue
		}
		_, size := utf8.DecodeRuneInString(s[i:])
		if seen < n {
			b.WriteString(s[i : i+size])
			seen++
		}
		i += size
	}
	return b.String()
}

// files reads the watcher snapshot: seen = files currently under the
// results dir, uploaded = files this invocation landed (batches, tus
// and journal replays alike — they all stamp a.uploaded).
func (u *uploadStatus) files() (seen, uploaded int) {
	if u.snap == nil {
		return 0, 0
	}
	return u.snap()
}

func (u *uploadStatus) uploadedFiles() int {
	_, up := u.files()
	return up
}

// sizeOf reads the terminal's size (callers hold the mutex).
func (u *uploadStatus) sizeOf() (rows, cols int, ok bool) {
	if u.size != nil {
		return u.size()
	}
	return cli.TerminalSize(u.w)
}

// finish resolves the lane at the finish event: the footer is lifted,
// the end lines open on a fresh row, the held lines print, then the
// summary — on a terminal the final frame, off it the `uploaded N files
// in B batches` line. The finish ack's counters/verdict win over the
// rolling ones. A run that uploaded nothing stays silent here — the
// finish line itself carries the zero counters.
func (u *uploadStatus) finish(kv ...any) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.done = true
	u.gen++
	u.stopWinchLocked()
	u.scanKV(kv...)
	up := u.uploadedFiles()
	if u.batches == 0 && up == 0 {
		u.settleLocked()
		return
	}
	u.settleLocked()
	if u.isTTY {
		fmt.Fprint(u.w, u.frame(true)+"\n")
		return
	}
	fmt.Fprintf(u.w, "%s: uploaded %s file%s in %s batch%s\n",
		u.prefix, humanCount(up), plural(up), humanCount(u.batches), pluralBatch(u.batches))
}

// emit prints one plain event line atomically with the status lane.
// While the command runs on a terminal the line never lands in the
// scrolling rows: under the footer it takes the footer row (the latest
// stays until the next frame), under silence it is held; in both it is
// kept for the settle, where it prints as an ordinary line. Off a
// terminal, before the command and after the settle, the line prints at
// once as it always did.
func (u *uploadStatus) emit(line string) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.isTTY && (u.armed || u.phase == phaseRunning) {
		u.held = append(u.held, line)
		if u.armed {
			fmt.Fprint(u.w, u.footerWriteLocked(u.fit("", []string{line})))
			u.lastText = "" // the next frame repaints over the narration
		}
		return
	}
	u.settleLocked()
	fmt.Fprintf(u.w, "%s\n", line)
}

// settleLocked opens the end of the run once (callers hold the mutex):
// the footer is lifted (the region reset with its armed height, the
// frame row erased, the cursor restored to the command's last
// position), one line feed opens a fresh row on a terminal the command
// wrote to (the wrapper does not see the command's bytes and cannot
// know whether its last one was a newline), then the held lines print
// in their order. Before the command started it is a no-op.
func (u *uploadStatus) settleLocked() {
	if u.settled {
		return
	}
	if !u.armed && !u.ran {
		return
	}
	u.stopWinchLocked()
	u.liftLocked()
	if u.isTTY && u.ran {
		fmt.Fprint(u.w, "\n")
	}
	for _, line := range u.held {
		fmt.Fprintf(u.w, "%s\n", line)
	}
	u.held = nil
	u.settled = true
}

// end resolves the lane without a summary (error paths: finish never
// landed): the lane goes terminal, pending redraws are invalidated, and
// the footer is lifted with the fresh row and the held lines before any
// error line the caller prints.
func (u *uploadStatus) end() {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.done = true
	u.gen++
	u.stopWinchLocked()
	u.settleLocked()
}

// plural renders "" for 1 and "s" otherwise (…1 file, 2 files).
func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

// pluralBatch is plural for words ending in -ch (…1 batch, 2 batches).
func pluralBatch(n int) string {
	if n == 1 {
		return ""
	}
	return "es"
}

// envTruthy reads a boolean-ish env knob: 1/true/yes (any case) are on.
func envTruthy(key string) bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(key))) {
	case "1", "true", "yes":
		return true
	}
	return false
}
