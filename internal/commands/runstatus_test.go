// runstatus_test.go — pins the run lane's text rendering (runstatus.go):
// the frame builder, the footer's arm, repaint, lift and fit with its
// throttle (openspec fix-run-wrapper-terminal-and-status, design D3 to
// D6), the held narration and the fresh row, the resize, the status
// mode's resolution (D2), the off-terminal summary, verbose passthrough,
// and the UNCHANGED json event lane (the machine contract).
package commands

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/cli"
)

func testCounts(total, failed int64) counts {
	return counts{Passed: total - failed, Failed: failed, Total: total}
}

func TestUploadStatusFrame(t *testing.T) {
	st := &uploadStatus{
		w: &bytes.Buffer{}, prefix: "testorama run", isTTY: true,
		ui:   cli.New(&bytes.Buffer{}), // plain: deterministic bytes
		snap: func() (int, int) { return 45, 34 },
	}
	st.batches, st.counters, st.verdict = 3, testCounts(14, 1), "failed"
	if got, want := st.frame(false), "↷ uploading 34/45 · batch 3 · run total=14 verdict=failed"; got != want {
		t.Fatalf("live frame = %q, want %q", got, want)
	}
	if got, want := st.frame(true), "↷ uploaded 34 files in 3 batches · run total=14 verdict=failed"; got != want {
		t.Fatalf("final frame = %q, want %q", got, want)
	}
	st.verdict = "" // live ack before any verdict: segment drops
	if got, want := st.frame(false), "↷ uploading 34/45 · batch 3 · run total=14"; got != want {
		t.Fatalf("no-verdict frame = %q, want %q", got, want)
	}
	st.counters = counts{} // nothing ingested yet: run segment drops
	if got, want := st.frame(false), "↷ uploading 34/45 · batch 3"; got != want {
		t.Fatalf("zero-counters frame = %q, want %q", got, want)
	}
	st.snap = func() (int, int) { return 30, 34 } // vanished files: clamp
	if got, want := st.frame(false), "↷ uploading 34 · batch 3"; got != want {
		t.Fatalf("clamped frame = %q, want %q", got, want)
	}
	st.batches, st.snap = 1, func() (int, int) { return 1, 1 }
	st.counters, st.verdict = testCounts(1, 0), "passed"
	if got, want := st.frame(true), "↷ uploaded 1 file in 1 batch · run total=1 verdict=passed"; got != want {
		t.Fatalf("singular frame = %q, want %q", got, want)
	}
}

// fakeSize is an injectable terminal size (the lane's size func).
type fakeSize struct {
	rows, cols int
	ok         bool
}

func (f *fakeSize) get() (int, int, bool) { return f.rows, f.cols, f.ok }

// footerWrites splits the lane's output into the footer's writes (each
// the bytes between DECSC and DECRC, in order) and the plain bytes
// outside them (the arm's IND and CUU, the fresh row, the lines).
func footerWrites(out string) (writes []string, plain string) {
	for {
		i := strings.Index(out, "\x1b7")
		if i < 0 {
			return writes, plain + out
		}
		j := strings.Index(out[i:], "\x1b8")
		if j < 0 {
			return writes, plain + out
		}
		plain += out[:i]
		writes = append(writes, out[i+2:i+j])
		out = out[i+j+2:]
	}
}

const (
	lift24 = "\x1b7\x1b[r\x1b[24;1H\x1b[2K\x1b8"
	arm24  = "\x1bD\x1b7\x1b[1;23r\x1b[24;1H\x1b[2K↷ waiting for results\x1b8\x1b[A"
)

// lockedBuf is a buffer the test reads while the lane's deferred
// repaints may still write it (the lane writes under its own mutex; the
// reads here take this one, so -race sees no overlap).
type lockedBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *lockedBuf) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *lockedBuf) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}

func (l *lockedBuf) Len() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Len()
}

func (l *lockedBuf) Reset() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.b.Reset()
}

// counters is a watcher snapshot the test mutates while deferred
// repaints may read it.
type counters struct {
	mu       sync.Mutex
	seen, up int
}

func (c *counters) set(seen, up int) {
	c.mu.Lock()
	c.seen, c.up = seen, up
	c.mu.Unlock()
}

func (c *counters) get() (int, int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.seen, c.up
}

func fixedCounters(seen, up int) func() (int, int) { return func() (int, int) { return seen, up } }

// fakeClock is an injectable clock the test advances while deferred
// repaints may read it.
type fakeClock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *fakeClock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *fakeClock) add(d time.Duration) {
	c.mu.Lock()
	c.t = c.t.Add(d)
	c.mu.Unlock()
}

func TestUploadStatusFooterArmRepaintLift(t *testing.T) {
	var buf bytes.Buffer
	clock := time.Unix(0, 0)
	seen, up := 12, 0
	size := &fakeSize{24, 83, true}
	st := &uploadStatus{w: &buf, prefix: "testorama run", isTTY: true, wantFooter: true,
		ui:   cli.New(&buf), // plain backend: no ANSI inside frames
		snap: func() (int, int) { return seen, up }, now: func() time.Time { return clock }, size: size.get}
	pg := &progress{format: "text", w: &buf, prefix: "testorama run", status: st}
	// Before the arm the start lines print at once, as they always did.
	pg.event("project", "project", "acme", "source", "flag")
	if got := buf.String(); got != "testorama run: project project=acme source=flag\n" {
		t.Fatalf("the start line before the arm = %q", got)
	}
	buf.Reset()
	st.arm()
	if got := buf.String(); got != arm24 {
		t.Fatalf("the arm = %q, want %q", got, arm24)
	}
	st.started()
	buf.Reset()
	batch := func(total int64) {
		pg.event("batch", "files", up, "batchId", "B", "counters", testCounts(total, 1),
			"lifecycle", "live", "verdict", "failed", "via", "batch")
	}
	clock = clock.Add(time.Second) // past the arm's throttle window
	up, seen = 10, 12
	batch(10)
	if got := buf.String(); got != "\x1b7\x1b[24;1H\x1b[2K↷ uploading 10/12 · batch 1 · run total=10 verdict=failed\x1b8" {
		t.Fatalf("the first repaint = %q", got)
	}
	clock = clock.Add(time.Second)
	up, seen = 20, 22
	buf.Reset()
	batch(20)
	if got := buf.String(); got != "\x1b7\x1b[24;1H\x1b[2K↷ uploading 20/22 · batch 2 · run total=20 verdict=failed\x1b8" {
		t.Fatalf("the second repaint = %q", got)
	}
	st.exited()
	// A tus file lands during the tail flush: the footer is still armed
	// and repaints with the moved counter.
	clock = clock.Add(time.Second)
	up, seen = 22, 22
	buf.Reset()
	pg.event("tus.done", "file", "big.mp4", "offset", int64(1), "total", int64(1), "sha256", "ab12", "via", "tus")
	clock = clock.Add(time.Second)
	pg.event("finish", "testrunId", "TR-1", "lifecycle", "finished", "verdict", "failed",
		"counters", testCounts(20, 4))
	want := "\x1b7\x1b[24;1H\x1b[2K↷ uploading 22/22 · batch 2 · run total=20 verdict=failed\x1b8" +
		lift24 + "\n↷ uploaded 22 files in 2 batches · run total=20 verdict=failed\n" +
		"testorama run: finish testrunId=TR-1 lifecycle=finished verdict=failed counters=passed=16 failed=4 broken=0 skipped=0 unknown=0 total=20 flaky=0\n"
	if got := buf.String(); got != want {
		t.Fatalf("the tail flush and the finish:\n got %q\nwant %q", got, want)
	}
	buf.Reset()
	pg.event("exit", "exitCode", 1, "signaled", false, "signal", 0, "durationMs", 4200)
	exitLine := "testorama run: exit exitCode=1 signaled=false signal=0 durationMs=4200\n"
	if got := buf.String(); got != exitLine {
		t.Fatalf("the exit line after the settle = %q", got)
	}
	// The whole stream: no carriage-return paint, and every footer write
	// between DECSC and DECRC addresses row 24 (the lift resets the region
	// and addresses it; the arm sets the region and addresses it).
	writes, plain := footerWrites(arm24 + want + exitLine)
	for i, w := range writes {
		if !strings.HasPrefix(w, "\x1b[24;1H\x1b[2K") && !strings.HasPrefix(w, "\x1b[1;23r\x1b[24;1H\x1b[2K") && !strings.HasPrefix(w, "\x1b[r\x1b[24;1H\x1b[2K") {
			t.Fatalf("footer write %d does not address row 24: %q", i, w)
		}
		if strings.Count(w, "\x1b7") != 0 || strings.Count(w, "\x1b8") != 0 {
			t.Fatalf("footer write %d nests a cursor save/restore: %q", i, w)
		}
	}
	if strings.Contains(plain, "\r") {
		t.Fatalf("a carriage-return paint survived in the run lane: %q", plain)
	}
	// The plain bytes are the arm's IND and CUU, the fresh row and the
	// end lines, each at a line start.
	if plain != "\x1bD\x1b[A\n↷ uploaded 22 files in 2 batches · run total=20 verdict=failed\n"+
		"testorama run: finish testrunId=TR-1 lifecycle=finished verdict=failed counters=passed=16 failed=4 broken=0 skipped=0 unknown=0 total=20 flaky=0\n"+exitLine {
		t.Fatalf("the plain bytes around the footer (IND, CUU, the fresh row, the end lines) = %q", plain)
	}
	st.end()
}

func TestUploadStatusFooterThrottle(t *testing.T) {
	var buf lockedBuf
	plain := cli.New(&bytes.Buffer{})
	clock := &fakeClock{t: time.Unix(0, 0)}
	ctr := &counters{seen: 12, up: 10}
	st := &uploadStatus{w: &buf, prefix: "testorama run", isTTY: true, wantFooter: true,
		ui:   plain, // the frame builder asks the UI for the verdict's colour: a buffer the test never reads
		snap: ctr.get,
		now:  clock.now, size: (&fakeSize{24, 83, true}).get}
	pg := &progress{format: "text", w: &buf, prefix: "testorama run", status: st}
	st.arm()
	buf.Reset()
	batch := func(total int64) {
		_, up := ctr.get()
		pg.event("batch", "files", up, "batchId", "B", "counters", testCounts(total, 1),
			"lifecycle", "live", "verdict", "failed", "via", "batch")
	}
	batch(10) // the arm painted at t=0: inside the window, a deferred repaint arms
	if buf.Len() != 0 {
		t.Fatalf("a frame painted inside the throttle window: %q", buf.String())
	}
	clock.add(10 * time.Millisecond)
	ctr.set(12, 11)
	batch(11)
	if buf.Len() != 0 {
		t.Fatalf("a frame painted inside the throttle window: %q", buf.String())
	}
	clock.add(time.Second) // the window is past: the armed repaint lands the newest state
	time.Sleep(150 * time.Millisecond)
	writes, _ := footerWrites(buf.String())
	if len(writes) != 1 || writes[0] != "\x1b[24;1H\x1b[2K↷ uploading 11/12 · batch 2 · run total=11 verdict=failed" {
		t.Fatalf("the coalesced repaint = %q", writes)
	}
	clock.add(time.Second)
	before := buf.Len()
	pg.event("tus.done", "file", "big.mp4", "offset", int64(1), "total", int64(1)) // the frame would be identical
	if buf.Len() != before {
		t.Fatalf("identical frame repainted: %q", buf.String()[before:])
	}
	st.end()
}

func TestUploadStatusFooterFitsTheWidth(t *testing.T) {
	st := &uploadStatus{w: &bytes.Buffer{}, prefix: "testorama run", isTTY: true, wantFooter: true,
		ui:   cli.New(&bytes.Buffer{}),
		snap: func() (int, int) { return 12, 10 }, size: (&fakeSize{24, 83, true}).get}
	st.batches, st.counters, st.verdict = 1, testCounts(10, 1), "failed"
	for _, tc := range []struct {
		width int
		want  string
	}{
		{83, "↷ uploading 10/12 · batch 1 · run total=10 verdict=failed"},
		{57, "↷ uploading 10/12 · batch 1 · run total=10 verdict=failed"},
		{56, "↷ uploading 10/12 · batch 1"}, // the verdict segment drops
		{27, "↷ uploading 10/12 · batch 1"},
		{26, "↷ uploading 10/12"}, // the batch segment drops
		{20, "↷ uploading 10/12"},
		{12, "↷ uploading 10/12"}, // under the floor: fitted to the floor
	} {
		st.width = tc.width
		if got := st.fittedFrame(false); got != tc.want {
			t.Fatalf("width %d: frame = %q, want %q", tc.width, got, tc.want)
		}
	}
	st.snap = fixedCounters(9999999, 1234567)
	for _, tc := range []struct {
		width int
		want  string
	}{
		{40, "↷ uploading 1,234,567/9,999,999"}, // the batch and verdict segments drop
		{32, "↷ uploading 1,234,567/9,999,999"}, // fits exactly
		{31, "↷ uploading 1,234,567/9,999,999"},
		{30, "↷ uploading 1,234,567/9,999,9…"}, // the last resort: an ellipsis
		{20, "↷ uploading 1,234,5…"},
		{5, "↷ uploading 1,234,5…"}, // under the floor: fitted to the floor
	} {
		st.width = tc.width
		if got := st.fittedFrame(false); got != tc.want {
			t.Fatalf("width %d: frame = %q, want %q", tc.width, got, tc.want)
		}
	}
	// The measure is what the terminal shows: SGR counts nothing.
	if visibleLen("\x1b[31mfailed\x1b[0m") != 6 || truncateVisible("\x1b[31mfailed\x1b[0m", 3) != "\x1b[31mfai\x1b[0m" {
		t.Fatalf("visibleLen/truncateVisible misread SGR")
	}
}

func TestUploadStatusNarrationDuringTheRun(t *testing.T) {
	// Under the footer: the line takes the footer row; nothing lands in
	// the scrolling rows; it prints again after the lift, before the summary.
	var buf bytes.Buffer
	clock := time.Unix(0, 0)
	seen, up := 12, 10
	st := &uploadStatus{w: &buf, prefix: "testorama run", isTTY: true, wantFooter: true,
		ui:   cli.New(&buf),
		snap: func() (int, int) { return seen, up }, now: func() time.Time { return clock }, size: (&fakeSize{24, 83, true}).get}
	pg := &progress{format: "text", w: &buf, prefix: "testorama run", status: st}
	st.arm()
	st.started()
	buf.Reset()
	pg.event("warn", "message", "heartbeat failed: boom")
	if got := buf.String(); got != "\x1b7\x1b[24;1H\x1b[2Ktestorama run: warn message=heartbeat failed: boom\x1b8" {
		t.Fatalf("the narration did not take the footer row alone: %q", got)
	}
	pg.event("queue", "files", 3, "reason", "server unreachable")
	if got := buf.String(); got != "\x1b7\x1b[24;1H\x1b[2Ktestorama run: warn message=heartbeat failed: boom\x1b8"+
		"\x1b7\x1b[24;1H\x1b[2Ktestorama run: queue files=3 reason=server unreachable\x1b8" {
		t.Fatalf("the second narration did not take the footer row: %q", got)
	}
	// The next batch repaints over the narration (identical-skip must not
	// keep it); the clock is past the throttle window.
	clock = clock.Add(time.Second)
	buf.Reset()
	pg.event("batch", "files", 10, "batchId", "B1", "counters", testCounts(10, 2),
		"lifecycle", "live", "verdict", "failed", "via", "batch")
	writes, _ := footerWrites(buf.String())
	if len(writes) != 1 || writes[0] != "\x1b[24;1H\x1b[2K↷ uploading 10/12 · batch 1 · run total=10 verdict=failed" {
		t.Fatalf("the frame did not repaint over the narration: %q", writes)
	}
	st.exited()
	buf.Reset()
	pg.event("finish", "testrunId", "TR-1", "lifecycle", "finished", "verdict", "failed",
		"counters", testCounts(10, 2))
	want := lift24 + "\n" +
		"testorama run: warn message=heartbeat failed: boom\n" +
		"testorama run: queue files=3 reason=server unreachable\n" +
		"↷ uploaded 10 files in 1 batch · run total=10 verdict=failed\n" +
		"testorama run: finish testrunId=TR-1 lifecycle=finished verdict=failed counters=passed=8 failed=2 broken=0 skipped=0 unknown=0 total=10 flaky=0\n"
	if got := buf.String(); got != want {
		t.Fatalf("the settle:\n got %q\nwant %q", got, want)
	}
	st.end()

	// Under silence on a terminal (--progress off, or a fallback): the
	// line is held — nothing lands while the command runs — and prints
	// after the command exits, before the summary, on the fresh row.
	buf.Reset()
	st = &uploadStatus{w: &buf, prefix: "testorama run", isTTY: true, // wantFooter false
		ui:   cli.New(&buf),
		snap: func() (int, int) { return seen, up }, now: func() time.Time { return clock }, size: (&fakeSize{24, 83, true}).get}
	pg = &progress{format: "text", w: &buf, prefix: "testorama run", status: st}
	st.arm()
	st.started()
	pg.event("warn", "message", "heartbeat failed: boom")
	pg.event("signal", "message", "forwarding terminated to the command; flushing on exit")
	if buf.Len() != 0 {
		t.Fatalf("a held line printed while the command ran: %q", buf.String())
	}
	st.exited()
	pg.event("finish", "testrunId", "TR-1", "lifecycle", "finished", "verdict", "failed",
		"counters", testCounts(10, 2))
	want = "\n" +
		"testorama run: warn message=heartbeat failed: boom\n" +
		"testorama run: signal message=forwarding terminated to the command; flushing on exit\n" +
		"↷ uploaded 10 files · run total=10 verdict=failed\n" +
		"testorama run: finish testrunId=TR-1 lifecycle=finished verdict=failed counters=passed=8 failed=2 broken=0 skipped=0 unknown=0 total=10 flaky=0\n"
	if got := buf.String(); got != want {
		t.Fatalf("the settle under silence:\n got %q\nwant %q", got, want)
	}
	st.end()
}

func TestUploadStatusFooterResize(t *testing.T) {
	var buf bytes.Buffer
	clock := time.Unix(0, 0)
	seen, up := 12, 0
	size := &fakeSize{24, 83, true}
	st := &uploadStatus{w: &buf, prefix: "testorama run", isTTY: true, wantFooter: true,
		ui:   cli.New(&buf),
		snap: func() (int, int) { return seen, up }, now: func() time.Time { return clock }, size: size.get}
	pg := &progress{format: "text", w: &buf, prefix: "testorama run", status: st}
	st.arm()
	st.started()
	buf.Reset()
	size.rows, size.cols = 30, 100
	st.resized()
	want := lift24 + "\x1bD\x1b7\x1b[1;29r\x1b[30;1H\x1b[2K↷ waiting for results\x1b8\x1b[A"
	if got := buf.String(); got != want {
		t.Fatalf("the resize:\n got %q\nwant %q", got, want)
	}
	clock = clock.Add(time.Second)
	up = 10
	buf.Reset()
	pg.event("batch", "files", 10, "batchId", "B1", "counters", testCounts(10, 2),
		"lifecycle", "live", "verdict", "failed", "via", "batch")
	if got := buf.String(); got != "\x1b7\x1b[30;1H\x1b[2K↷ uploading 10/12 · batch 1 · run total=10 verdict=failed\x1b8" {
		t.Fatalf("a repaint after the resize = %q", got)
	}
	st.exited()
	buf.Reset()
	pg.event("finish", "testrunId", "TR-1", "lifecycle", "finished", "verdict", "failed",
		"counters", testCounts(10, 2))
	if got, want := buf.String(), "\x1b7\x1b[r\x1b[30;1H\x1b[2K\x1b8\n↷ uploaded 10 files in 1 batch · run total=10 verdict=failed\n"+
		"testorama run: finish testrunId=TR-1 lifecycle=finished verdict=failed counters=passed=8 failed=2 broken=0 skipped=0 unknown=0 total=10 flaky=0\n"; got != want {
		t.Fatalf("the lift after the resize must address the new last row:\n got %q\nwant %q", got, want)
	}
	if st.resizes != 1 {
		t.Fatalf("resizes handled = %d, want 1", st.resizes)
	}
	st.end()

	// A resize under the floor lifts the footer and arms nothing.
	buf.Reset()
	size.rows, size.cols = 24, 83
	st = &uploadStatus{w: &buf, prefix: "testorama run", isTTY: true, wantFooter: true,
		ui:   cli.New(&buf),
		snap: func() (int, int) { return seen, up }, now: func() time.Time { return clock }, size: size.get}
	pg = &progress{format: "text", w: &buf, prefix: "testorama run", status: st}
	st.arm()
	st.started()
	buf.Reset()
	size.rows = 8
	st.resized()
	if got := buf.String(); got != lift24 {
		t.Fatalf("a resize under the floor must lift and arm nothing: %q", got)
	}
	clock = clock.Add(time.Second)
	buf.Reset()
	pg.event("batch", "files", 10, "batchId", "B1", "counters", testCounts(10, 2),
		"lifecycle", "live", "verdict", "failed", "via", "batch")
	if buf.Len() != 0 {
		t.Fatalf("a frame painted after the footer fell back: %q", buf.String())
	}
	st.exited()
	buf.Reset()
	pg.event("finish", "testrunId", "TR-1", "lifecycle", "finished", "verdict", "failed",
		"counters", testCounts(10, 2))
	if got, want := buf.String(), "\n↷ uploaded 10 files in 1 batch · run total=10 verdict=failed\n"+
		"testorama run: finish testrunId=TR-1 lifecycle=finished verdict=failed counters=passed=8 failed=2 broken=0 skipped=0 unknown=0 total=10 flaky=0\n"; got != want {
		t.Fatalf("the settle after the fallback:\n got %q\nwant %q", got, want)
	}
	st.end()
}

func TestUploadStatusFooterEndSettlesOnErrorPath(t *testing.T) {
	// The error path (finish never landed): end() lifts the footer,
	// opens the fresh row and prints the held lines — before any error
	// line the caller prints. Idempotent; a second end() writes nothing.
	var buf bytes.Buffer
	st := &uploadStatus{w: &buf, prefix: "testorama run", isTTY: true, wantFooter: true,
		ui:   cli.New(&buf),
		snap: func() (int, int) { return 12, 10 }, now: func() time.Time { return time.Unix(0, 0) }, size: (&fakeSize{24, 83, true}).get}
	pg := &progress{format: "text", w: &buf, prefix: "testorama run", status: st}
	st.arm()
	st.started()
	buf.Reset()
	pg.event("warn", "message", "recording exit code properties failed: boom")
	st.exited()
	buf.Reset()
	st.end()
	if got := buf.String(); got != lift24+"\ntestorama run: warn message=recording exit code properties failed: boom\n" {
		t.Fatalf("end() on the error path:\n got %q", got)
	}
	buf.Reset()
	st.end()
	if buf.Len() != 0 {
		t.Fatalf("a second end() wrote %q", buf.String())
	}
	// end() before the command ever started (prepare failed): nothing.
	st = &uploadStatus{w: &buf, prefix: "testorama run", isTTY: true, ui: cli.New(&buf), size: (&fakeSize{24, 83, true}).get}
	st.end()
	if buf.Len() != 0 {
		t.Fatalf("end() before the command wrote %q", buf.String())
	}
}

func TestUploadStatusResolve(t *testing.T) {
	// Design D2's ordered checks, each by itself.
	size := &fakeSize{24, 83, true}
	st := &uploadStatus{w: &bytes.Buffer{}, prefix: "testorama run", isTTY: true, ui: cli.New(&bytes.Buffer{}), size: size.get}
	t.Setenv("TERM", "xterm-256color")
	for _, k := range []string{"CI", "GITHUB_ACTIONS", "GITLAB_CI"} {
		t.Setenv(k, "")
	}
	st.resolve(cli.ProgressAuto)
	if !st.wantFooter {
		t.Fatal("an interactive terminal at auto must draw the footer")
	}
	st.resolve(cli.ProgressOff)
	if st.wantFooter {
		t.Fatal("--progress off must draw nothing")
	}
	t.Setenv("CI", "true")
	st.resolve(cli.ProgressAuto)
	if st.wantFooter {
		t.Fatal("CI must draw nothing at auto")
	}
	st.resolve(cli.ProgressOn)
	if !st.wantFooter {
		t.Fatal("--progress on must draw the footer under CI")
	}
	t.Setenv("CI", "")
	t.Setenv("TERM", "dumb")
	st.resolve(cli.ProgressAuto)
	if st.wantFooter {
		t.Fatal("TERM=dumb must draw nothing")
	}
	t.Setenv("TERM", "")
	st.resolve(cli.ProgressAuto)
	if st.wantFooter {
		t.Fatal("an unset TERM must draw nothing")
	}
	t.Setenv("TERM", "xterm")
	size.rows = 9
	st.resolve(cli.ProgressAuto)
	if st.wantFooter {
		t.Fatal("a nine-row terminal must draw nothing")
	}
	size.rows, size.cols = 24, 19
	st.resolve(cli.ProgressAuto)
	if st.wantFooter {
		t.Fatal("a nineteen-column terminal must draw nothing")
	}
	size.rows, size.cols, size.ok = 24, 83, false
	st.resolve(cli.ProgressOn)
	if st.wantFooter {
		t.Fatal("an unknown size must draw nothing, even with --progress on")
	}
	size.ok = true
	st.isTTY = false
	st.resolve(cli.ProgressOn)
	if st.wantFooter {
		t.Fatal("--progress on must never draw on a non-terminal")
	}
}
func TestProgressRunTextModes(t *testing.T) {
	// Non-TTY default (a bytes.Buffer is never a char device): batch
	// narration and heartbeats are silent; the summary replaces them and
	// the queue/warn/finish/exit lines survive.
	var buf bytes.Buffer
	seen, up := 45, 45
	pg := &progress{format: "text", w: &buf, prefix: "testorama run",
		status: newUploadStatus(&buf, "testorama run", func() (int, int) { return seen, up })}
	pg.event("project", "project", "acme", "source", "flag")
	pg.event("batch", "files", 45, "batchId", "B1", "counters", testCounts(14, 2),
		"lifecycle", "live", "verdict", "failed", "via", "batch")
	pg.event("heartbeat", "at", int64(1730889220314))
	pg.event("warn", "message", "heartbeat failed: boom")
	pg.event("queue", "files", 3, "reason", "connection refused")
	pg.event("finish", "testrunId", "TR-1", "lifecycle", "finished", "verdict", "failed",
		"counters", testCounts(14, 2))
	pg.event("exit", "exitCode", 1, "signaled", false, "signal", 0, "durationMs", 4200)
	out := buf.String()
	for _, banned := range []string{"batch files=", "heartbeat at=", "\r", "\x1b"} {
		if strings.Contains(out, banned) {
			t.Fatalf("non-TTY output leaks %q: %q", banned, out)
		}
	}
	for _, want := range []string{
		"testorama run: project project=acme source=flag\n",
		"testorama run: warn message=heartbeat failed: boom\n",
		"testorama run: queue files=3 reason=connection refused\n",
		"testorama run: uploaded 45 files in 1 batch\n",
		"testorama run: finish testrunId=TR-1 lifecycle=finished verdict=failed",
		"testorama run: exit exitCode=1",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("line %q missing: %q", want, out)
		}
	}
	if strings.Index(out, "uploaded 45 files") > strings.Index(out, "finish testrunId") {
		t.Fatalf("summary must precede the finish line: %q", out)
	}

	// -v: today's full narration, both modes.
	buf.Reset()
	pg = &progress{format: "text", w: &buf, prefix: "testorama run", level: cli.LevelVerbose}
	pg.event("batch", "files", 45, "batchId", "B1", "counters", testCounts(14, 2),
		"lifecycle", "live", "verdict", "failed", "via", "batch")
	pg.event("heartbeat", "at", int64(1730889220314))
	want := "testorama run: batch files=45 batchId=B1 " +
		"counters=passed=12 failed=2 broken=0 skipped=0 unknown=0 total=14 flaky=0 " +
		"lifecycle=live verdict=failed via=batch\n"
	if !strings.Contains(buf.String(), want) {
		t.Fatalf("verbose batch line wrong:\n got %q\nwant %q", buf.String(), want)
	}
	if !strings.Contains(buf.String(), "testorama run: heartbeat at=1730889220314") {
		t.Fatalf("verbose heartbeat missing: %q", buf.String())
	}
}

func TestProgressRunTextEmptyFinish(t *testing.T) {
	// Nothing uploaded: no summary noise — the finish line carries the
	// zero counters itself.
	var buf bytes.Buffer
	pg := &progress{format: "text", w: &buf, prefix: "testorama run",
		status: newUploadStatus(&buf, "testorama run", func() (int, int) { return 0, 0 })}
	pg.event("finish", "testrunId", "TR-1", "lifecycle", "finished", "verdict", "unknown",
		"counters", counts{})
	if strings.Contains(buf.String(), "uploaded 0") {
		t.Fatalf("empty-run summary noise: %q", buf.String())
	}
	if !strings.Contains(buf.String(), "testorama run: finish testrunId=TR-1") {
		t.Fatalf("finish line missing: %q", buf.String())
	}
}

// TestProgressJSONBatchPinned locks the machine lane: the batch event's
// json object keeps today's exact key set (only text rendering changed).
func TestProgressJSONBatchPinned(t *testing.T) {
	var buf bytes.Buffer
	pg := &progress{format: "json", w: &buf, prefix: "testorama run"}
	pg.event("batch", "files", 45, "batchId", "B1", "counters", testCounts(14, 2),
		"lifecycle", "live", "verdict", "failed", "via", "batch")
	var obj map[string]any
	if err := json.Unmarshal(buf.Bytes(), &obj); err != nil {
		t.Fatalf("batch jsonl not one object: %v (%q)", err, buf.String())
	}
	wantKeys := map[string]bool{
		"event": false, "ts": false, "files": false, "batchId": false,
		"counters": false, "lifecycle": false, "verdict": false, "via": false,
	}
	for k := range obj {
		if _, ok := wantKeys[k]; !ok {
			t.Fatalf("unexpected key %q in %v", k, obj)
		}
		wantKeys[k] = true
	}
	for k, seen := range wantKeys {
		if !seen {
			t.Fatalf("key %q missing from %v", k, obj)
		}
	}
	if obj["event"] != "batch" || obj["files"] != float64(45) || obj["batchId"] != "B1" ||
		obj["lifecycle"] != "live" || obj["verdict"] != "failed" || obj["via"] != "batch" {
		t.Fatalf("batch jsonl fields wrong: %v", obj)
	}
	c, ok := obj["counters"].(map[string]any)
	if !ok || c["total"] != float64(14) || c["failed"] != float64(2) || c["passed"] != float64(12) {
		t.Fatalf("counters wrong: %v", obj["counters"])
	}
}

func TestEnvTruthy(t *testing.T) {
	t.Setenv("TESTORAMA_VERBOSE_X", "1")
	if !envTruthy("TESTORAMA_VERBOSE_X") {
		t.Fatal("1 must be truthy")
	}
	t.Setenv("TESTORAMA_VERBOSE_X", "TRUE")
	if !envTruthy("TESTORAMA_VERBOSE_X") {
		t.Fatal("TRUE must be truthy")
	}
	t.Setenv("TESTORAMA_VERBOSE_X", "0")
	if envTruthy("TESTORAMA_VERBOSE_X") {
		t.Fatal("0 must not be truthy")
	}
	t.Setenv("TESTORAMA_VERBOSE_X", "")
	if envTruthy("TESTORAMA_VERBOSE_X") {
		t.Fatal("empty must not be truthy")
	}
}

// TestUploadStatusFooterDeferredRedrawDiesAtResolution pins the generation
// guard's window under the footer: a throttled repaint is armed, the
// lane resolves (finish) BEFORE the deferred repaint lands, and no frame
// may paint after the settle — neither the armed repaint (the generation
// tag) nor a later direct one (tus.done after finish: the done flag and
// the lifted footer).
func TestUploadStatusFooterDeferredRedrawDiesAtResolution(t *testing.T) {
	var buf lockedBuf
	clock := &fakeClock{t: time.Unix(0, 0)}
	ctr := &counters{seen: 12, up: 10}
	st := &uploadStatus{w: &buf, prefix: "testorama run", isTTY: true, wantFooter: true,
		ui:   cli.New(&bytes.Buffer{}), // plain: deterministic bytes
		snap: ctr.get,
		now:  clock.now, size: (&fakeSize{24, 83, true}).get}
	pg := &progress{format: "text", w: &buf, prefix: "testorama run", status: st}
	st.arm()
	st.started()
	buf.Reset()
	batch := func(total int64) {
		_, up := ctr.get()
		pg.event("batch", "files", up, "batchId", "B", "counters", testCounts(total, 1),
			"lifecycle", "live", "verdict", "failed", "via", "batch")
	}
	ctr.set(12, 11)
	batch(11) // the arm painted at t=0: inside the window, a deferred repaint arms (80ms)
	// The lane resolves before the deferred repaint can land.
	clock.add(10 * time.Millisecond)
	ctr.set(12, 12)
	st.exited()
	pg.event("finish", "testrunId", "TR-1", "lifecycle", "finished", "verdict", "failed",
		"counters", testCounts(12, 1))
	settled := buf.Len()
	// Let the armed repaint fire well past its delay: it must die.
	time.Sleep(200 * time.Millisecond)
	// A DIRECT repaint after resolution (late tus.done) must die too —
	// with the clock advanced past the throttle window so a buggy
	// implementation would paint SYNCHRONOUSLY right here.
	clock.add(time.Second)
	pg.event("tus.done", "file", "big.mp4", "offset", int64(1), "total", int64(1),
		"sha256", "ab12", "via", "tus")
	if buf.Len() != settled {
		t.Fatalf("a frame painted after the settle: %q", buf.String()[settled:])
	}
	out := buf.String()
	if n := strings.Count(out, "↷ uploading"); n != 0 {
		t.Fatalf("live frames painted = %d, want 0 (the deferred repaint must die): %q", n, out)
	}
	want := lift24 + "\n↷ uploaded 12 files in 1 batch · run total=12 verdict=failed\n" +
		"testorama run: finish testrunId=TR-1 lifecycle=finished verdict=failed counters=passed=11 failed=1 broken=0 skipped=0 unknown=0 total=12 flaky=0\n"
	if out != want {
		t.Fatalf("the finish:\n got %q\nwant %q", out, want)
	}
	st.end()
}

// TestUploadStatusFooterConcurrentWarnVsRedraw pins the atomic write
// under the footer: warn lines (whileHeartbeat's side goroutine) and
// frame repaints (tus.done on the main goroutine) interleave freely,
// but every footer write and every plain line lands as its own atomic
// unit — no line glued into a half-written footer write, no write
// nested in another, nothing painted after the settle. Under -race this
// also catches any write to the shared writer that escapes the status
// mutex.
func TestUploadStatusFooterConcurrentWarnVsRedraw(t *testing.T) {
	var buf lockedBuf
	st := &uploadStatus{w: &buf, prefix: "testorama run", isTTY: true, wantFooter: true,
		ui:   cli.New(&bytes.Buffer{}),
		snap: fixedCounters(100, 60),
		now:  time.Now, // real clock: throttling arms real deferred repaints
		size: (&fakeSize{24, 83, true}).get}
	pg := &progress{format: "text", w: &buf, prefix: "testorama run", status: st}
	st.arm()
	st.started()
	buf.Reset() // the arm is not the storm's
	const workers, rounds = 6, 40
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(2)
		go func() { // the heartbeat goroutine's warn lane
			defer wg.Done()
			for j := 0; j < rounds; j++ {
				pg.event("warn", "message", "heartbeat failed: boom")
			}
		}()
		go func() { // the main goroutine's frame lane
			defer wg.Done()
			for j := 0; j < rounds; j++ {
				pg.event("tus.done", "file", "big.mp4", "offset", int64(1), "total", int64(1))
			}
		}()
	}
	wg.Wait()
	time.Sleep(150 * time.Millisecond) // every deferred repaint armed in the storm has fired (or died)
	mid := buf.String()
	// While the command runs, nothing lands in the scrolling rows: the
	// stream is a sequence of complete footer writes and nothing else.
	if mid != "" {
		if !strings.HasPrefix(mid, "\x1b7") || !strings.HasSuffix(mid, "\x1b8") {
			t.Fatalf("a write landed outside a footer write while the command ran: %q", mid[:min(60, len(mid))])
		}
		writes, plain := footerWrites(mid)
		if strings.TrimSpace(plain) != "" {
			t.Fatalf("plain bytes landed in the scrolling rows while the command ran: %q", plain)
		}
		for i, w := range writes {
			if !strings.HasPrefix(w, "\x1b[24;1H\x1b[2K") {
				t.Fatalf("write %d does not address the footer row: %q", i, w)
			}
			if strings.Contains(w, "\x1b7") || strings.Contains(w, "\x1b8") || strings.Contains(w, "\n") {
				t.Fatalf("write %d is not one atomic frame or line: %q", i, w)
			}
		}
	}
	st.exited()
	buf.Reset()
	pg.event("finish", "testrunId", "TR-1", "lifecycle", "finished", "verdict", "failed",
		"counters", testCounts(9, 1))
	out := buf.String()
	if !strings.HasPrefix(out, lift24+"\n") {
		t.Fatalf("the settle does not open with the lift and the fresh row: %q", out[:min(len(out), 80)])
	}
	if n := strings.Count(out, "testorama run: warn message=heartbeat failed: boom\n"); n != workers*rounds {
		t.Fatalf("held warn lines = %d, want %d", n, workers*rounds)
	}
	if !strings.Contains(out, "\n↷ uploaded 60 files · run total=9 verdict=failed\n") {
		t.Fatalf("the final summary is missing: %q", out[len(out)-200:])
	}
	settled := buf.Len()
	// Every repaint armed during the storm fires in here; all must die
	// at the settled lane — the buffer must not grow by one byte.
	time.Sleep(250 * time.Millisecond)
	if buf.Len() != settled {
		t.Fatalf("a frame painted after the settle: %q", buf.String()[settled:])
	}
	st.end()
}

// TestUploadStatusCliTTYGate pins the renderer's TTY law (watch.go
// cliTTY): only os.Files on a char device gate the in-place frames —
// regular files and pipes stay line-clean, and Stat failures (a
// closed file) degrade to non-TTY.
func TestUploadStatusCliTTYGate(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "gate")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if cliTTY(f) {
		t.Fatal("regular file must not gate as a TTY")
	}
	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer pr.Close()
	defer pw.Close()
	if cliTTY(pr) || cliTTY(pw) {
		t.Fatal("pipe end must not gate as a TTY")
	}
	devnull, err := os.Open(os.DevNull)
	if err != nil {
		t.Skipf("no %s to pin the char-device case: %v", os.DevNull, err)
	}
	defer devnull.Close()
	if !cliTTY(devnull) {
		t.Fatalf("%s is a char device and must gate as a TTY", os.DevNull)
	}
	closed, err := os.Open(os.DevNull)
	if err != nil {
		t.Skipf("no %s to pin the closed-file case: %v", os.DevNull, err)
	}
	_ = closed.Close() // closed on purpose: the case under test is a closed file
	if cliTTY(closed) {
		t.Fatal("closed file must degrade to non-TTY")
	}
}

// TestProgressJSONEventKinds extends the batch pin across the other
// event kinds the lanes emit — each keeps today's exact key set, so
// the "json lane untouched" claim is test-backed kind by kind.
func TestProgressJSONEventKinds(t *testing.T) {
	cases := []struct {
		name string
		kv   []any
		keys []string // exact key set beyond event+ts
	}{
		{
			name: "finish",
			kv:   []any{"testrunId", "TR-1", "lifecycle", "finished", "verdict", "failed", "counters", testCounts(14, 2)},
			keys: []string{"testrunId", "lifecycle", "verdict", "counters"},
		},
		{
			name: "exit",
			kv:   []any{"exitCode", 1, "signaled", false, "signal", 0, "durationMs", int64(4200)},
			keys: []string{"exitCode", "signaled", "signal", "durationMs"},
		},
		{
			name: "warn",
			kv:   []any{"message", "heartbeat failed: boom"},
			keys: []string{"message"},
		},
		{
			name: "queue", // batch-lane queue (files+reason)
			kv:   []any{"files", 3, "reason", "server unreachable"},
			keys: []string{"files", "reason"},
		},
		{
			name: "queue", // tus-lane queue (file+via+reason)
			kv:   []any{"file", "big.mp4", "via", "tus", "reason", "connection reset"},
			keys: []string{"file", "via", "reason"},
		},
		{
			name: "tus.done",
			kv: []any{"file", "big.mp4", "offset", int64(1048576), "total", int64(1048576),
				"sha256", "ab12", "via", "tus"},
			keys: []string{"file", "offset", "total", "sha256", "via"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			pg := &progress{format: "json", w: &buf, prefix: "testorama run"}
			pg.event(tc.name, tc.kv...)
			var obj map[string]any
			if err := json.Unmarshal(buf.Bytes(), &obj); err != nil {
				t.Fatalf("jsonl not one object: %v (%q)", err, buf.String())
			}
			want := map[string]bool{"event": false, "ts": false}
			for _, k := range tc.keys {
				want[k] = false
			}
			for k := range obj {
				if _, ok := want[k]; !ok {
					t.Fatalf("unexpected key %q in %v", k, obj)
				}
				want[k] = true
			}
			for k, seen := range want {
				if !seen {
					t.Fatalf("key %q missing from %v", k, obj)
				}
			}
			if obj["event"] != tc.name {
				t.Fatalf("event = %v, want %q", obj["event"], tc.name)
			}
		})
	}
	// Spot values: the shapes the consumers parse on.
	var buf bytes.Buffer
	pg := &progress{format: "json", w: &buf, prefix: "testorama run"}
	pg.event("finish", "testrunId", "TR-1", "lifecycle", "finished", "verdict", "failed",
		"counters", testCounts(14, 2))
	var fin map[string]any
	if err := json.Unmarshal(buf.Bytes(), &fin); err != nil {
		t.Fatal(err)
	}
	if fin["testrunId"] != "TR-1" || fin["lifecycle"] != "finished" || fin["verdict"] != "failed" {
		t.Fatalf("finish fields wrong: %v", fin)
	}
	if c, ok := fin["counters"].(map[string]any); !ok || c["total"] != float64(14) || c["failed"] != float64(2) {
		t.Fatalf("finish counters wrong: %v", fin["counters"])
	}
	buf.Reset()
	pg.event("exit", "exitCode", 1, "signaled", false, "signal", 0, "durationMs", int64(4200))
	var ex map[string]any
	if err := json.Unmarshal(buf.Bytes(), &ex); err != nil {
		t.Fatal(err)
	}
	if ex["exitCode"] != float64(1) || ex["signaled"] != false || ex["signal"] != float64(0) ||
		ex["durationMs"] != float64(4200) {
		t.Fatalf("exit fields wrong: %v", ex)
	}
}
