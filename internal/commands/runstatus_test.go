// runstatus_test.go — pins the run lane's text rendering (runstatus.go):
// the frame builder, the redraw throttle, the TTY one-line progress and
// the non-TTY summary, verbose passthrough, and the UNCHANGED json
// event lane (the machine contract).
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

func TestUploadStatusThrottle(t *testing.T) {
	var buf bytes.Buffer
	clock := time.Unix(0, 0)
	seen, up := 12, 10
	st := &uploadStatus{
		w: &buf, prefix: "testorama run", isTTY: true,
		ui:   cli.New(&buf),
		snap: func() (int, int) { return seen, up },
		now:  func() time.Time { return clock },
	}
	pg := &progress{format: "text", w: &buf, prefix: "testorama run", status: st}
	batch := func(total int64) {
		pg.event("batch", "files", up, "batchId", "B", "counters", testCounts(total, 1),
			"lifecycle", "live", "verdict", "failed", "via", "batch")
	}
	batch(10) // paints at t=0
	if !strings.Contains(buf.String(), "↷ uploading 10/12 · batch 1 · run total=10") {
		t.Fatalf("first frame missing: %q", buf.String())
	}
	// 10ms later: state changed but inside the 80ms window — coalesced,
	// the frame on screen stays the first one.
	clock = clock.Add(10 * time.Millisecond)
	up, seen = 11, 12
	batch(11)
	after := buf.String()
	if strings.Count(after, "↷ uploading") != 1 {
		t.Fatalf("throttled frame painted anyway: %q", after)
	}
	// Past the window the next event paints the newest state.
	clock = clock.Add(200 * time.Millisecond)
	up, seen = 12, 12
	batch(12)
	if strings.Count(buf.String(), "↷ uploading") != 2 ||
		!strings.Contains(buf.String(), "↷ uploading 12/12 · batch 3 · run total=12") {
		t.Fatalf("post-window frame missing: %q", buf.String())
	}
	// Identical state never repaints.
	before := buf.Len()
	batch(12)
	if buf.Len() != before {
		t.Fatalf("identical frame repainted: %q", buf.String())
	}
	st.end() // invalidates any pending coalesced redraw (stray timers)
}

func TestUploadStatusTTYProgress(t *testing.T) {
	var buf bytes.Buffer
	clock := time.Unix(0, 0)
	seen, up := 12, 10
	st := &uploadStatus{
		w: &buf, prefix: "testorama run", isTTY: true,
		ui:   cli.New(&buf), // plain backend: no ANSI inside frames
		snap: func() (int, int) { return seen, up },
		now:  func() time.Time { return clock },
	}
	pg := &progress{format: "text", w: &buf, prefix: "testorama run", status: st}
	pg.event("batch", "files", 10, "batchId", "B1", "counters", testCounts(10, 2),
		"lifecycle", "live", "verdict", "failed", "via", "batch")
	clock = clock.Add(time.Second)
	seen, up = 22, 20
	pg.event("batch", "files", 10, "batchId", "B2", "counters", testCounts(20, 4),
		"lifecycle", "live", "verdict", "failed", "via", "batch")
	// Two in-place frames, each overwriting in place (child-safe repaint:
	// \r + frame + erase-to-EOL, never a leading full-line clear).
	if n := strings.Count(buf.String(), "\r↷ uploading"); n != 2 {
		t.Fatalf("in-place frames = %d, want 2: %q", n, buf.String())
	}
	if !strings.Contains(buf.String(), "\r↷ uploading 20/22 · batch 2 · run total=20 verdict=failed\x1b[K") {
		t.Fatalf("second frame wrong: %q", buf.String())
	}
	if strings.Contains(buf.String(), "batch files=") {
		t.Fatalf("per-batch line leaked into TTY mode: %q", buf.String())
	}
	// A printing event lifts the frame first, then its line lands clean.
	clock = clock.Add(time.Second)
	pg.event("queue", "files", 3, "reason", "server unreachable")
	if !strings.Contains(buf.String(), "\r\x1b[2Ktestorama run: queue files=3 reason=server unreachable\n") {
		t.Fatalf("queue line not frame-clean: %q", buf.String())
	}
	// Finish resolves the line into the final summary + newline (no
	// frame was active after the queue line, so the summary lands on a
	// clean line of its own).
	clock = clock.Add(time.Second)
	seen, up = 22, 22
	pg.event("finish", "testrunId", "TR-1", "lifecycle", "finished", "verdict", "failed",
		"counters", testCounts(20, 4))
	if !strings.Contains(buf.String(), "\n↷ uploaded 22 files in 2 batches · run total=20 verdict=failed\n") {
		t.Fatalf("final summary wrong: %q", buf.String())
	}
	pg.event("exit", "exitCode", 1, "signaled", false, "signal", 0, "durationMs", 4200)
	for _, want := range []string{
		"testorama run: finish testrunId=TR-1 lifecycle=finished verdict=failed",
		"testorama run: exit exitCode=1",
	} {
		if !strings.Contains(buf.String(), want) {
			t.Fatalf("contract line %q missing: %q", want, buf.String())
		}
	}
	st.end()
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

// TestUploadStatusDeferredRedrawDiesAtResolution pins the generation
// guard's window: a throttled repaint is armed, the line resolves
// (finish) BEFORE the deferred repaint lands, and no frame may paint
// after the final summary's newline — neither the armed repaint (the
// generation tag) nor a later direct one (tus.done after finish: the
// terminal flag). The pre-fix code painted a stale `\r↷ uploading …
// \x1b[K` frame onto the resolved line — identical-skip was defeated
// (lastText="") and the throttle window had elapsed by construction.
func TestUploadStatusDeferredRedrawDiesAtResolution(t *testing.T) {
	var buf bytes.Buffer
	clock := time.Unix(0, 0)
	seen, up := 12, 10
	st := &uploadStatus{
		w: &buf, prefix: "testorama run", isTTY: true,
		ui:   cli.New(&buf), // plain: deterministic bytes
		snap: func() (int, int) { return seen, up },
		now:  func() time.Time { return clock },
	}
	pg := &progress{format: "text", w: &buf, prefix: "testorama run", status: st}
	batch := func(total int64) {
		pg.event("batch", "files", up, "batchId", "B", "counters", testCounts(total, 1),
			"lifecycle", "live", "verdict", "failed", "via", "batch")
	}
	batch(10) // paints the only live frame at t=0
	clock = clock.Add(10 * time.Millisecond)
	up = 11
	batch(11) // state moved inside the window: a deferred repaint arms (70ms)
	// The line resolves before the deferred repaint can land.
	clock = clock.Add(10 * time.Millisecond)
	seen, up = 12, 12
	pg.event("finish", "testrunId", "TR-1", "lifecycle", "finished", "verdict", "failed",
		"counters", testCounts(12, 1))
	// Let the armed repaint fire well past its delay: it must die.
	time.Sleep(200 * time.Millisecond)
	// A DIRECT repaint after resolution (late tus.done) must die too —
	// with the clock advanced past the throttle window so a buggy
	// implementation would paint SYNCHRONOUSLY right here, not arm yet
	// another timer that outlives the test.
	clock = clock.Add(time.Second)
	pg.event("tus.done", "file", "big.mp4", "offset", int64(1), "total", int64(1),
		"sha256", "ab12", "via", "tus")
	pg.event("exit", "exitCode", 1, "signaled", false, "signal", 0, "durationMs", int64(4200))

	out := buf.String()
	if n := strings.Count(out, "↷ uploading"); n != 1 {
		t.Fatalf("live frames = %d, want 1 (deferred/direct repaints must die): %q", n, out)
	}
	sumIdx := strings.Index(out, "↷ uploaded 12 files in 2 batches")
	if sumIdx < 0 {
		t.Fatalf("final summary missing: %q", out)
	}
	nl := strings.Index(out[sumIdx:], "\n")
	if nl < 0 {
		t.Fatalf("summary newline missing: %q", out)
	}
	tail := out[sumIdx+nl+1:]
	for _, banned := range []string{"\r", "\x1b", "↷"} {
		if strings.Contains(tail, banned) {
			t.Fatalf("stale frame painted after the final summary (%q): %q", banned, tail)
		}
	}
	for _, want := range []string{
		"testorama run: finish testrunId=TR-1 lifecycle=finished verdict=failed",
		"testorama run: exit exitCode=1",
	} {
		if !strings.Contains(tail, want) {
			t.Fatalf("contract line %q missing after summary: %q", want, tail)
		}
	}
}

// TestUploadStatusConcurrentWarnVsRedraw pins the atomic lift: warn
// lines (whileHeartbeat's side goroutine) and frame repaints (tus.done
// on the main goroutine) interleave freely, but every plain line and
// every frame lands as its own atomic unit — no warn line glued onto a
// half-lifted frame, no frame glued onto a warn line, nothing painted
// after the finish resolves. Under -race this also catches any write
// to the shared writer that escapes the status mutex (the pre-fix
// plain-line print raced the locked frame paint on the same buffer).
func TestUploadStatusConcurrentWarnVsRedraw(t *testing.T) {
	var buf bytes.Buffer
	st := &uploadStatus{
		w: &buf, prefix: "testorama run", isTTY: true,
		ui:   cli.New(&buf),
		snap: func() (int, int) { return 100, 60 },
		now:  time.Now, // real clock: throttling arms real deferred repaints
	}
	pg := &progress{format: "text", w: &buf, prefix: "testorama run", status: st}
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
	pg.event("finish", "testrunId", "TR-1", "lifecycle", "finished", "verdict", "failed",
		"counters", testCounts(9, 1))
	if !strings.Contains(buf.String(), "↷ uploaded 60 files") {
		t.Fatalf("final summary missing: %q", buf.String())
	}
	settled := buf.Len()
	// Every repaint armed during the storm fires in here; all must die
	// at the resolved line — the buffer must not grow by one byte.
	time.Sleep(250 * time.Millisecond)
	if buf.Len() != settled {
		t.Fatalf("frame painted after resolution: %q", buf.String()[settled:])
	}

	out := buf.String()
	// Every frame starts at column 0 (its \r), never mid-line.
	for i := 0; i+1 < len(out); i++ {
		if strings.HasPrefix(out[i:], "↷ uploading") && out[i-1] != '\r' {
			from, to := i-30, i+30
			if from < 0 {
				from = 0
			}
			if to > len(out) {
				to = len(out)
			}
			t.Fatalf("frame glued mid-line: %q", out[from:to])
		}
	}
	// Every plain warn line lands at a true line start — at the buffer
	// start, right after a newline, or right after the atomic lift
	// (\r\x1b[2K, painted in the SAME critical section as the line).
	// The pre-fix glue signature is a warn appended onto a frame's
	// \x1b[K residue with no lift in between.
	plainAt := func(marker string) func(int) bool {
		return func(idx int) bool {
			switch {
			case idx == 0:
				return true
			case out[idx-1] == '\n':
				return true
			case idx >= 4 && out[idx-4:idx] == "\x1b[2K":
				return true // lifted off a frame in the same lock hold
			}
			return false
		}
	}
	for _, marker := range []string{"testorama run: warn", "↷ uploaded"} {
		for i := 0; ; {
			j := strings.Index(out[i:], marker)
			if j < 0 {
				break
			}
			idx := i + j
			if !plainAt(marker)(idx) {
				from, to := idx-40, idx+40
				if from < 0 {
					from = 0
				}
				if to > len(out) {
					to = len(out)
				}
				t.Fatalf("%q glued onto frame residue: %q", marker, out[from:to])
			}
			i = idx + 1
		}
	}
	// Nothing was dropped: every warn line landed whole.
	if n := strings.Count(out, "testorama run: warn message=heartbeat failed: boom"); n != workers*rounds {
		t.Fatalf("warn lines = %d, want %d", n, workers*rounds)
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
