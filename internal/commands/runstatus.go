// runstatus.go — testo run's text-mode upload narration. The per-batch
// lines were pipeline debugging wearing a user-facing badge (twelve
// near-identical `files=50 batchId=… counters=…` lines per run), so the
// default rendering is now:
//
//   - TTY: ONE in-place status line (\r\x1b[2K redraw, throttled to
//     ≥80ms between frames, identical frames skipped), advancing with
//     every landed batch and tus file; the finish event resolves it
//     into the final one-line summary and a newline.
//   - pipes / CI: no per-batch lines at all — the journal-replay
//     notices, warnings, errors and the finish + exit contract lines
//     print as before, plus ONE `uploaded N files in B batches`
//     summary replacing the batch narration.
//   - -v / --verbose / TESTORAMA_VERBOSE=1 (add-cli-verbosity: the
//     global ladder): full per-batch lines in BOTH modes — the lane is
//     NOT installed at verbose or above, nor at quiet (-q hides the
//     status line entirely; warnings, errors and the contract lines
//     remain).
//
// The machine-readable lane is untouched: --format json keeps emitting
// the same event objects — only this text rendering changed.
package commands

import (
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/burgdev/testorama/internal/cli"
)

// uploadFrameEvery is the minimum spacing between status-line frames:
// redraw churn faster than this is invisible to humans and corrupts
// terminal scrollback capture.
const uploadFrameEvery = 80 * time.Millisecond

// uploadStatus is the run lane's status renderer. All writes go through
// the progress event stream (route), so it never races the agent: it
// renders on the same goroutine that landed the upload.
type uploadStatus struct {
	w      io.Writer
	prefix string // event-line prefix for the non-TTY summary
	isTTY  bool
	ui     *cli.UI // verdict coloring; plain by construction off-TTYs
	snap   func() (seen, uploaded int)
	now    func() time.Time // injectable clock (throttle tests)

	mu       sync.Mutex
	batches  int    // batches landed this invocation (batch + journal)
	counters counts // cumulative run counters (last ack wins)
	verdict  string // rolling verdict (live acks carry one)
	active   bool   // a frame is on screen (TTY)
	lastText string // last painted frame (identical frames are skipped)
	lastAt   time.Time
	gen      int64 // bumped when the line resolves; kills pending redraws
	done     bool  // finish/end landed: terminal — no frame may paint again
}

// newUploadStatus builds the renderer over w. TTY detection follows the
// package's own cliTTY law (os.File + char device) — the thin build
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

// route runs one progress event through the status lane. It returns
// true when the event was consumed (frame update or deliberate
// silence) and no plain event line should print; events that still
// print return false and MUST print through emit, which lifts any
// active frame and lands the line in ONE critical section — a
// concurrent frame repaint can never glue onto the lifted line.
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

// redraw repaints the in-place frame on a TTY. The repaint is
// child-safe by construction: `\r` + frame + erase-to-end-of-line —
// NEVER a leading \x1b[2K, because the wrapped command shares this
// terminal and may have written onto our line since the last frame (a
// full-line clear would eat its output; a trailing \x1b[K only trims
// the residue of our own older, longer frame). Throttled frames are
// coalesced: one delayed repaint is armed (generation-tagged, so a
// line that resolved meanwhile stays resolved) and lands the newest
// state. Off-TTY callers are no-ops — the summary at finish carries
// the totals once, keeping logs greppable.
func (u *uploadStatus) redraw(force bool) {
	u.redrawGen(genAny, force)
}

// redrawGen is redraw with a generation guard, and it is where the
// generation tag earns its keep: expect is the generation the repaint
// was armed against (genAny for synchronous calls), and a repaint
// whose generation no longer matches — or that arrives after the lane
// went terminal (finish/end) — dies BEFORE painting, under the SAME
// mutex hold as the paint. There is no window between validation and
// paint in which finish()/end() could resolve the line and let a
// stale `\r↷ uploading …\x1b[K` frame land after the final summary's
// newline (the identical-skip and throttle checks would both wave it
// through: lastText was reset, and the window elapsed by
// construction).
func (u *uploadStatus) redrawGen(expect int64, force bool) {
	if !u.isTTY {
		return
	}
	u.mu.Lock()
	if u.done || (expect != genAny && expect != u.gen) {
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
	fmt.Fprint(u.w, "\r"+text+"\x1b[K")
	u.active = true
	u.lastText, u.lastAt = text, now
	u.mu.Unlock()
}

// frame builds the status text (callers hold the mutex).
//
//	↷ uploading 34/45 · batch 3 · run total=14 verdict=failed
//	↷ uploaded 45 files in 3 batches · run total=14 verdict=failed
func (u *uploadStatus) frame(final bool) string {
	var b strings.Builder
	if final {
		fmt.Fprintf(&b, "↷ uploaded %s file%s", humanCount(u.uploadedFiles()), plural(u.uploadedFiles()))
		if n := u.batches; n > 0 {
			fmt.Fprintf(&b, " in %s batch%s", humanCount(n), pluralBatch(n))
		}
	} else {
		seen, up := u.files()
		fmt.Fprintf(&b, "↷ uploading %s", humanCount(up))
		if seen > 0 && seen >= up {
			b.WriteString("/" + humanCount(seen))
		}
		if u.batches > 0 {
			fmt.Fprintf(&b, " · batch %s", humanCount(u.batches))
		}
	}
	if u.counters.Total > 0 {
		fmt.Fprintf(&b, " · run total=%s", humanCount(int(u.counters.Total)))
		if u.verdict != "" {
			fmt.Fprintf(&b, " verdict=%s", u.ui.Status(u.verdict))
		}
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

// finish resolves the line at the finish event: on a TTY the active
// frame becomes the final one-line summary and newline; off-TTY the
// `uploaded N files in B batches` line replaces the batch narration.
// The finish ack's counters/verdict win over the rolling ones. A run
// that uploaded nothing stays silent here — the finish line itself
// carries the zero counters.
func (u *uploadStatus) finish(kv ...any) {
	u.mu.Lock()
	u.done = true
	u.gen++
	u.scanKV(kv...)
	up := u.uploadedFiles()
	if u.batches == 0 && up == 0 {
		u.clearLocked()
		u.mu.Unlock()
		return
	}
	if u.isTTY {
		text := u.frame(true)
		u.clearLocked()
		fmt.Fprint(u.w, text+"\n")
		u.mu.Unlock()
		return
	}
	fmt.Fprintf(u.w, "%s: uploaded %s file%s in %s batch%s\n",
		u.prefix, humanCount(up), plural(up), humanCount(u.batches), pluralBatch(u.batches))
	u.mu.Unlock()
}

// emit prints one plain event line atomically with the status lane:
// any active frame is lifted off the line and the line lands in the
// SAME critical section, so a concurrent frame repaint (tus.done from
// another goroutine) can never glue onto the lifted line and the
// frame lift can never orphan the line mid-render.
func (u *uploadStatus) emit(line string) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.clearLocked()
	fmt.Fprintf(u.w, "%s\n", line)
}

// clearLocked lifts any active frame and invalidates pending throttled
// redraws (callers hold the mutex).
func (u *uploadStatus) clearLocked() {
	u.gen++
	if u.isTTY && u.active {
		fmt.Fprint(u.w, "\r\x1b[2K")
	}
	u.active = false
	u.lastText = ""
}

// end resolves the line without a summary (error paths: finish never
// landed): the lane goes terminal, any active frame is lifted,
// pending redraws invalidated.
func (u *uploadStatus) end() {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.done = true
	u.clearLocked()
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
