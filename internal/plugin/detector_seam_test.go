package plugin

// detector_seam_test.go — THE SEAM ORACLE: the ErrPluginDead contract
// (found by the G16f sweep, ruled a defect at the host/triage seam).
//
// THE CONTRACT: ErrPluginDead is returned ONLY after the request was
// written, to a process that then died before it answered. Every refusal
// before the write — the plugin is not running, there is no live process
// while it respawns, the process the call had gated on was replaced
// before the write — is ErrNotSent, and on the detector surface it reads
// as ErrDetectorUnavailable too: the triage bridge's no-outcome arm
// (plugindetector.go's pluginCallOutcome), so a plugin that is merely
// restarting never has calls it never saw counted as crashes against its
// org's breaker. Before the fix the host answered ErrPluginDead from the
// respawn gap: zone T recorded each as "sent and crashed", and three
// calls landing in that window tripped the breaker of a plugin nothing
// had been sent to.
//
// Every refusal row here was red first against that host.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/model"
)

// seamNotSent asserts the contract's refusal side on the detector
// surface: ErrDetectorUnavailable AND ErrNotSent, and never ErrPluginDead.
func seamNotSent(t *testing.T, err error, what string) {
	t.Helper()
	if err == nil {
		t.Fatalf("%s: want a refusal, got nil", what)
	}
	if errors.Is(err, ErrPluginDead) {
		t.Fatalf("%s: ErrPluginDead for a request that was never written: %v", what, err)
	}
	if !errors.Is(err, ErrNotSent) || !errors.Is(err, ErrDetectorUnavailable) {
		t.Fatalf("%s: want ErrDetectorUnavailable and ErrNotSent, got %T: %v", what, err, err)
	}
}

// seamWritten asserts the contract's crash side: ErrPluginDead, and never
// the not-sent pair.
func seamWritten(t *testing.T, err error, what string) {
	t.Helper()
	if !errors.Is(err, ErrPluginDead) || errors.Is(err, ErrNotSent) || errors.Is(err, ErrDetectorUnavailable) {
		t.Fatalf("%s: want ErrPluginDead (a request that was written, then its process died), got %T: %v", what, err, err)
	}
}

// seamRecorder gives a detector double a request recorder and answers the
// count of detector.detect requests that reached the process.
func seamRecorder(t *testing.T) (map[string]string, func() int) {
	t.Helper()
	log := filepath.Join(t.TempDir(), "requests.log")
	return map[string]string{"TESTPLUGIN_DETECT_REQUEST_LOG": log}, func() int {
		raw, err := os.ReadFile(log) //nolint:gosec // G304: the test's own temp dir joined with the constant requests.log (fix-lint-gosec, R-LG-4)
		if os.IsNotExist(err) {
			return 0
		}
		if err != nil {
			t.Fatal(err)
		}
		s := strings.TrimSpace(string(raw))
		if s == "" {
			return 0
		}
		return strings.Count(s, "\n") + 1
	}
}

// seamNoProcess is Detect's read with no process attached — the state
// the host holds between a death and the next attach — for one call: it
// swaps the plugin's process and state under the gate's own lock, calls,
// and restores both.
func seamNoProcess(p *pluginState, prov DetectorProvider, st State) error {
	p.mu.Lock()
	savedProc, savedState := p.proc, p.state
	p.proc, p.state = nil, st
	p.mu.Unlock()
	_, err := prov.Detect(context.Background(), "failing-file", nil, twoInputs)
	p.mu.Lock()
	p.proc, p.state = savedProc, savedState
	p.mu.Unlock()
	return err
}

// seamProc is a hand-built process handle for the rows that inject a
// death or a failed write exactly between Detect's gate and its write: no
// command behind it, so a kill has nothing to do.
func seamProc(stdin io.WriteCloser) *proc {
	return &proc{
		pluginID:   detPluginID,
		log:        slog.New(slog.NewTextHandler(io.Discard, nil)),
		cmd:        &exec.Cmd{},
		stdin:      stdin,
		pending:    map[int64]chan *rpcResponse{},
		longResets: map[int64]func(){},
		deadCh:     make(chan struct{}),
		drained:    seamDrained(),
		exited:     seamDrained(),
	}
}

// seamDrained is a read loop's "the pipe is finished" signal, already
// given: a hand-built process has no read loop, and markDead waits for it.
func seamDrained() chan struct{} {
	c := make(chan struct{})
	close(c)
	return c
}

type discardWriter struct{}

func (discardWriter) Write(p []byte) (int, error) { return len(p), nil }
func (discardWriter) Close() error                { return nil }

// failWriter is a stdin whose every write fails: a pipe whose read end
// is already gone.
type failWriter struct{ err error }

func (w failWriter) Write([]byte) (int, error) { return 0, w.err }
func (w failWriter) Close() error              { return nil }

// countingWriter is a stdin that accepts the write and lets a test wait
// for the moment the request is on the pipe.
type countingWriter struct{ written atomic.Int64 }

func (w *countingWriter) Write(p []byte) (int, error) {
	w.written.Add(int64(len(p)))
	return len(p), nil
}
func (w *countingWriter) Close() error { return nil }

// blockingWriter is a stdin whose write never completes until released —
// a pipe nobody reads; entered signals that the write is in flight.
type blockingWriter struct {
	release <-chan struct{}
	entered chan struct{}
}

func (w *blockingWriter) Write(p []byte) (int, error) {
	w.entered <- struct{}{}
	<-w.release
	return len(p), nil
}
func (w *blockingWriter) Close() error { return nil }

// A (the wire): the respawn gap. The plugin crashes on a call — that call
// was written, so it is ErrPluginDead — and between the death and the
// respawn's attach the host holds no process: Restarting through the
// backoff, then Starting until the attach. A call made there never
// reached a process. The 30 s backoff holds the Restarting window open
// for the probe (Stop interrupts it), and the row checks the gap still
// held after the call, so a probe that missed it cannot pass by accident.
func TestDetectorSeamRespawnGapIsNotSent(t *testing.T) {
	env, written := seamRecorder(t)
	h := startDetectorHost(t, "crash", env, func(o *Options) { o.Backoff = 30 * time.Second }, nil, false)
	prov := onlyProvider(t, h)
	p := h.find(detPluginID)
	_, err := prov.Detect(context.Background(), "failing-file", nil, twoInputs)
	seamWritten(t, err, "the crash call")
	if n := written(); n != 1 {
		t.Fatalf("the crash call must reach the process once: %d requests recorded", n)
	}
	inGap := func() bool {
		p.mu.Lock()
		defer p.mu.Unlock()
		return p.proc == nil && p.state == StateRestarting
	}
	waitUntil(t, 10*time.Second, inGap, "the respawn gap (restarting, no process)")
	_, err = prov.Detect(context.Background(), "failing-file", nil, twoInputs)
	if !inGap() {
		t.Fatalf("the probe missed the gap (state %s): the row is void, not passed", detState(h))
	}
	seamNotSent(t, err, "a call made in the respawn gap")
	if n := written(); n != 1 {
		t.Fatalf("a refused call is never written: %d requests recorded", n)
	}
}

// B (white-box, the exact read Detect makes): no process attached, in each
// state the host holds one — Loaded (never started), Starting (set before
// the spawn: the fork/exec gap that cost G16f 8 of 40 under load),
// Restarting, Stopped (a handle held across a stop). Disabled with no
// process keeps the breaker's own refusal, and the handle serves again
// once its process is back.
func TestDetectorSeamNoProcessIsNotSent(t *testing.T) {
	env, written := seamRecorder(t)
	h := startDetectorHost(t, "ok", env, nil, nil, false)
	prov := onlyProvider(t, h)
	p := h.find(detPluginID)
	for _, st := range []State{StateLoaded, StateStarting, StateRestarting, StateStopped} {
		seamNotSent(t, seamNoProcess(p, prov, st), "a call with no process while "+string(st))
	}
	if err := seamNoProcess(p, prov, StateDisabled); !errors.Is(err, ErrCircuitOpen) {
		t.Fatalf("no process and disabled is the breaker's refusal: want ErrCircuitOpen, got %v", err)
	}
	if n := written(); n != 0 {
		t.Fatalf("nothing may be written while there is no process: %d requests recorded", n)
	}
	wantKeys(t, detect(t, prov, twoInputs), twoKeys...)
}

// C (the wire): a handle held across a host unload — the bridge holds
// providers for a plugin's lifetime — refuses not-sent after the stop.
func TestDetectorSeamHeldHandleAfterStopIsNotSent(t *testing.T) {
	env, written := seamRecorder(t)
	h := startDetectorHost(t, "ok", env, nil, nil, false)
	prov := onlyProvider(t, h)
	wantKeys(t, detect(t, prov, twoInputs), twoKeys...)
	h.Stop(context.Background())
	_, err := prov.Detect(context.Background(), "failing-file", nil, twoInputs)
	seamNotSent(t, err, "a call on a handle held across a stop")
	if n := written(); n != 1 {
		t.Fatalf("only the healthy call may reach the process: %d requests recorded", n)
	}
}

// D (the wire, the side that must not change): a request that WAS written
// and whose process died on it is ErrPluginDead — the crash F1 records —
// and never the not-sent pair.
func TestDetectorSeamWrittenThenDiedIsPluginDead(t *testing.T) {
	env, written := seamRecorder(t)
	h := startDetectorHost(t, "crash", env, nil, nil, false)
	_, err := onlyProvider(t, h).Detect(context.Background(), "failing-file", nil, twoInputs)
	seamWritten(t, err, "a call its process crashed on")
	if n := written(); n != 1 {
		t.Fatalf("the call was written: %d requests recorded, want 1", n)
	}
}

// E (white-box, at the exact layer): the process replaced between Detect's
// gate and its write. Detect reads the process and the state under one
// lock, then writes to that process; one that died in between (its handle
// already marked dead), or whose stdin is gone before the write lands,
// must surface as not-sent, never as a crash. The handles are swapped in
// under the lock the gate takes; the live process is untouched and serves
// afterwards.
func TestDetectorSeamProcessReplacedBeforeTheWriteIsNotSent(t *testing.T) {
	env, written := seamRecorder(t)
	h := startDetectorHost(t, "ok", env, nil, nil, false)
	prov := onlyProvider(t, h)
	p := h.find(detPluginID)
	swap := func(fake *proc) error {
		p.mu.Lock()
		saved := p.proc
		p.proc = fake
		p.mu.Unlock()
		_, err := prov.Detect(context.Background(), "failing-file", nil, twoInputs)
		p.mu.Lock()
		p.proc = saved
		p.mu.Unlock()
		return err
	}
	died := seamProc(discardWriter{})
	died.markDead(errors.New("exit status 1"))
	seamNotSent(t, swap(died), "a process that died between the gate and the write")
	closed := seamProc(failWriter{err: errors.New("write |1: broken pipe")})
	seamNotSent(t, swap(closed), "a write that could not land")
	// The third: a write still in flight when the process died, on a pipe
	// that never reports its fate (some other holder keeps the read end).
	// The host gives up on it after its abandon grace and reports not
	// sent — never a crash the plugin never saw.
	release := make(chan struct{})
	pipe := &blockingWriter{release: release, entered: make(chan struct{}, 1)}
	abandoned := seamProc(pipe)
	errs := make(chan error, 1)
	go func() { errs <- swap(abandoned) }()
	<-pipe.entered                                  // the write is in flight, blocked on the pipe
	abandoned.markDead(errors.New("exit status 1")) // the process died under it
	seamNotSent(t, <-errs, "a write still in flight when the process died")
	close(release) // the blocked writer finishes; its goroutine exits
	if n := written(); n != 0 {
		t.Fatalf("nothing may reach the live process: %d requests recorded", n)
	}
	wantKeys(t, detect(t, prov, twoInputs), twoKeys...)
}

// F (the converse, made deterministic): a request that WAS written and
// whose process died before answering is ErrPluginDead EVERY time. The
// row waits for the write to be on the pipe before it kills, so every
// interleaving left — the caller still reading the write's result back,
// or already waiting for its answer; the death arriving as markDead's
// answer to the pending call, as the closed death channel, or both at
// once — must surface the same error. One processor keeps the caller from
// running between the two acts of markDead, so the pending arm is as
// likely as the other on every run. On the unfixed host the pending
// answer carried the death as bare text, and a write abandoned at death
// was reported as a crash: the same call surfaced as ErrPluginDead or as
// an unidentified error at random.
func TestDetectorSeamDeathAfterTheWriteIsAlwaysPluginDead(t *testing.T) {
	old := runtime.GOMAXPROCS(1)
	defer runtime.GOMAXPROCS(old)
	startWritten := func() (*proc, <-chan error) {
		pipe := &countingWriter{}
		pr := seamProc(pipe)
		done := make(chan error, 1)
		go func() {
			_, err := pr.call(context.Background(), MethodDetectorDetect, map[string]any{})
			done <- err
		}()
		deadline := time.Now().Add(5 * time.Second)
		for pipe.written.Load() == 0 {
			if time.Now().After(deadline) {
				t.Fatal("the write never landed")
			}
			time.Sleep(time.Millisecond)
		}
		return pr, done // the request is on the pipe: the call was written, whatever kills the process now
	}
	for i := 1; i <= 50; i++ {
		pr, done := startWritten()
		pr.markDead(errors.New("exit status 1")) // the death answer AND the closed channel
		seamWritten(t, <-done, fmt.Sprintf("a written call whose process died (run %d)", i))
	}
	pr, done := startWritten()
	close(pr.deadCh) // the death channel alone: the caller's other arm
	seamWritten(t, <-done, "a written call whose process died (the death channel alone)")
}

// G: the generic surfaces follow the same law. A transform hook held
// across a stop — the bridge holds hooks the same way — refuses not-sent,
// never ErrPluginDead, which a fail policy would read as a crash; and
// callMethod, the format surface's path (its public gate answers
// ErrFormatUnavailable first), refuses the same when it finds no process.
func TestDetectorSeamHookSurfacesRefuseNotSent(t *testing.T) {
	h := newHost(t, map[string]PluginOptions{"testorama.testplugin": {}}, func(root string) {
		writePlugin(t, root, "tp", testPluginManifest, testPluginBin, "testplugin")
	})
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := h.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	transform := h.TransformHooks()
	if len(transform) != 1 {
		t.Fatalf("want one transform hook, got %d", len(transform))
	}
	h.Stop(context.Background())
	if err := transform[0].Apply(context.Background(), []model.Result{{Name: "r"}}); !errors.Is(err, ErrNotSent) || errors.Is(err, ErrPluginDead) {
		t.Fatalf("a transform on a stopped plugin is not sent: want ErrNotSent and not ErrPluginDead, got %v", err)
	}
	p := h.find("testorama.testplugin")
	if _, err := p.callMethod(context.Background(), MethodFormatDetect, FormatDetectParams{Format: "testplugin.fmt"}, time.Second); !errors.Is(err, ErrNotSent) || errors.Is(err, ErrPluginDead) {
		t.Fatalf("a format call with no process is not sent: want ErrNotSent and not ErrPluginDead, got %v", err)
	}
}

// seamInFlight starts a detect call the double never answers (hang) and
// waits until its request reached the process: the call is WRITTEN and
// pending. It answers the channel the call's error arrives on.
func seamInFlight(t *testing.T, prov DetectorProvider, written func() int) <-chan error {
	t.Helper()
	done := make(chan error, 1)
	go func() {
		_, err := prov.Detect(context.Background(), "failing-file", nil, twoInputs)
		done <- err
	}()
	waitUntil(t, 10*time.Second, func() bool { return written() == 1 }, "the in-flight call to be written")
	return done
}

// seamStopped asserts the sent contract for a written call that a
// deliberate stop abandoned: ErrStopped, with ErrNotSent (nothing is the
// plugin's doing) and, on this surface, ErrDetectorUnavailable — and
// never ErrPluginDead, which the bridge would record as a crash.
func seamStopped(t *testing.T, err error, what string) {
	t.Helper()
	if errors.Is(err, ErrPluginDead) {
		t.Fatalf("%s: a deliberate stop is not a crash, got ErrPluginDead: %v", what, err)
	}
	if !errors.Is(err, ErrStopped) || !errors.Is(err, ErrNotSent) || !errors.Is(err, ErrDetectorUnavailable) {
		t.Fatalf("%s: want ErrStopped with ErrNotSent and ErrDetectorUnavailable, got %T: %v", what, err, err)
	}
}

// H (F-3): a call the plugin ANSWERED and then exited is the answer,
// never a death. With the answer and the death both ready, a caller that
// read the death channel first came back ErrPluginDead at random: a crash
// the plugin never caused, counted toward a breaker. Two rows: through the
// wire (the double answers lawfully and exits at once; the caller usually
// wakes on the answer long before the death is reaped, so this row pins
// the KIND under load, forty runs in the gate), and white-box, where the
// caller is made to ARRIVE at its select with both ready on every run:
// still waiting on its write when the plugin answers and dies. (An answer
// sent while the caller is parked on the answer channel is handed off
// directly and wins by construction; the race lives only in the arrival
// order.) One processor keeps the sequence exact.
func TestDetectorSeamAnsweredThenExitedIsTheAnswer(t *testing.T) {
	t.Run("the wire", func(t *testing.T) {
		h := startDetectorHost(t, "exit-after-answer", nil, nil, nil, false)
		prov := onlyProvider(t, h)
		for i := 1; i <= 2; i++ {
			out, err := prov.Detect(context.Background(), "failing-file", nil, twoInputs)
			if err != nil {
				t.Fatalf("call %d: a call the plugin answered is the answer, got %T: %v", i, err, err)
			}
			wantKeys(t, out, twoKeys...)
			if i == 1 {
				// The exit was an unplanned death. The caller learns of the answer
				// before the supervisor learns of the death, so "running" still
				// holds here: wait for the death to be observed, then for the
				// respawn — a wait on "running" alone would return at once and
				// send the next call to the dying process.
				waitUntil(t, 10*time.Second, func() bool { return detState(h) != StateRunning }, "the answered-then-exited process's death to be observed")
				waitRunning(t, h)
			}
		}
	})
	t.Run("the wire, a read loop descheduled between reads", func(t *testing.T) {
		// F-5's regression: a read loop that loses the CPU after every line
		// it delivers. The plugin answers call 1 and exits while the loop
		// is away; the answer sits in the pipe until the loop reads it.
		// When exec's Wait owned the read end, Wait closed it first and the
		// loop's next read failed ("file already closed"): the answer was
		// lost and call 1 came back ErrPluginDead.
		delay := func() { time.Sleep(200 * time.Millisecond) }
		readLoopAfterLine.Store(&delay)
		defer readLoopAfterLine.Store(nil)
		h := startDetectorHost(t, "exit-after-answer", nil, nil, nil, false)
		prov := onlyProvider(t, h)
		out, err := prov.Detect(context.Background(), "failing-file", nil, twoInputs)
		if err != nil {
			t.Fatalf("call 1, the read loop away: a call the plugin answered is the answer, got %T: %v", err, err)
		}
		wantKeys(t, out, twoKeys...)
		waitUntil(t, 10*time.Second, func() bool { return detState(h) != StateRunning }, "the answered-then-exited process's death to be observed")
		waitRunning(t, h)
		out, err = prov.Detect(context.Background(), "failing-file", nil, twoInputs)
		if err != nil {
			t.Fatalf("call 2, the read loop away: a call the plugin answered is the answer, got %T: %v", err, err)
		}
		wantKeys(t, out, twoKeys...)
	})
	t.Run("the read loop finishes on a real EOF", func(t *testing.T) {
		// F-8: the parent's copy of the pipe's write end is closed right
		// after Start. Left open, the pipe could never reach EOF: the read
		// loop would never finish (its goroutine and both descriptors leak,
		// once per spawn) and markDead would wait out its whole grace on
		// every death. A real EOF follows the exit within milliseconds; a
		// read ERROR also ends the loop, so the row checks the loop's
		// reason too, not just its timing.
		h := startDetectorHost(t, "exit-after-answer", nil, nil, nil, false)
		prov := onlyProvider(t, h)
		pr := h.find(detPluginID).getProc()
		if _, err := prov.Detect(context.Background(), "failing-file", nil, twoInputs); err != nil {
			t.Fatalf("call 1: a call the plugin answered is the answer, got %T: %v", err, err)
		}
		// The clock starts when the process is really gone (reaped), not
		// when the answer arrived: a double's own exit latency — a second,
		// for a race-built one — ends here, and the EOF must follow at once.
		select {
		case <-pr.exited:
		case <-time.After(10 * time.Second):
			t.Fatal("the process was not reaped within 10 s of the answered call")
		}
		start := time.Now()
		select {
		case <-pr.drained:
		case <-time.After(2 * time.Second):
			t.Fatalf("the read loop never finished: no EOF within 2 s of the process's exit (the parent's write end of the pipe left open keeps it from EOF; markDead's grace is %s)", writeAbandonGrace)
		}
		el := time.Since(start)
		// A wide middle between a real EOF (about 10 ms, 20 hogs or not)
		// and the grace (1 s): 500 ms.
		if el >= 500*time.Millisecond {
			t.Fatalf("the read loop finished %s after the process was reaped: a real EOF is a few milliseconds, markDead's grace is %s", el, writeAbandonGrace)
		}
		pr.mu.Lock()
		readErr := pr.readErr
		pr.mu.Unlock()
		if readErr != nil {
			t.Fatalf("the read loop ended on a read error, not on EOF: %v", readErr)
		}
		t.Logf("drained closed %s after the process was reaped", el.Round(time.Millisecond))
	})
	t.Run("white-box: the answer and the death both ready", func(t *testing.T) {
		old := runtime.GOMAXPROCS(1)
		defer runtime.GOMAXPROCS(old)
		for i := 1; i <= 50; i++ {
			release := make(chan struct{})
			pipe := &blockingWriter{release: release, entered: make(chan struct{}, 1)}
			pr := seamProc(pipe)
			done := make(chan struct{})
			var got json.RawMessage
			var err error
			go func() {
				got, err = pr.call(context.Background(), MethodDetectorDetect, map[string]any{})
				close(done)
			}()
			<-pipe.entered // the write is in flight: the caller waits on it, not on the answer channel
			// The plugin answers (the answer waits in the channel's buffer,
			// delivered the way the read loop delivers it), then dies. Only
			// now does the write land: the caller arrives at its select with
			// the answer AND the death ready.
			pr.mu.Lock()
			for id, ch := range pr.pending {
				ch <- &rpcResponse{JSONRPC: "2.0", ID: id, Result: json.RawMessage(`{}`)}
			}
			pr.mu.Unlock()
			pr.markDead(nil)
			close(release)
			<-done
			if err != nil || string(got) != "{}" {
				t.Fatalf("run %d: a call the plugin answered is the answer, got %q, %v", i, got, err)
			}
		}
	})
}

// P-10: the `crash-once` mode — the fixture a recovery oracle needs. The
// plugin's first detect call is written and the process dies mid-call
// (row D's crash: ErrPluginDead, and the recorder saw the request); on the
// respawned process the next call is answered lawfully, and every call
// after it. The double tells its first spawn from the respawn by the spawn
// counter, so the mode rides TESTPLUGIN_SPAWN_FILE (without one, every
// process is a first spawn and crashes on its own first call).
func TestDetectorSeamCrashOnceServesAfterTheCrash(t *testing.T) {
	env, written := seamRecorder(t)
	env["TESTPLUGIN_SPAWN_FILE"] = filepath.Join(t.TempDir(), "spawns")
	h := startDetectorHost(t, "crash-once", env, nil, nil, false)
	prov := onlyProvider(t, h)
	_, err := prov.Detect(context.Background(), "failing-file", nil, twoInputs)
	seamWritten(t, err, "the first call after the process start")
	if n := written(); n != 1 {
		t.Fatalf("the crashed call was written: %d requests recorded, want 1", n)
	}
	waitUntil(t, 10*time.Second, func() bool { return detState(h) != StateRunning }, "the crash to be observed")
	waitRunning(t, h)
	for i := 2; i <= 3; i++ {
		wantKeys(t, detect(t, prov, twoInputs), twoKeys...)
	}
	if n := written(); n != 3 {
		t.Fatalf("every later call is written and answered: %d requests recorded, want 3", n)
	}
}

// I (the wire, F-4): an operator's disable with a batch in flight. The
// written call the disable abandons answers ErrStopped, never
// ErrPluginDead; a call after the mark is refused without a wire call (the
// breaker's own refusal once disabled); and no breaker row, crash row or
// timeout row is written: the plugin did nothing wrong.
func TestDetectorSeamOperatorDisableAbandonsInFlightAsStopped(t *testing.T) {
	env, written := seamRecorder(t)
	sink := &auditSink{}
	h := startDetectorHost(t, "hang", env, func(o *Options) { setDetTimeout(o, 30*time.Second) }, sink, false)
	prov := onlyProvider(t, h)
	inFlight := seamInFlight(t, prov, written)
	if err := h.DisablePlugin(detPluginID, "test"); err != nil {
		t.Fatalf("DisablePlugin: %v", err)
	}
	seamStopped(t, <-inFlight, "the written call an operator's disable abandoned")
	_, err := prov.Detect(context.Background(), "failing-file", nil, twoInputs)
	if !errors.Is(err, ErrCircuitOpen) || errors.Is(err, ErrPluginDead) {
		t.Fatalf("after the disable a call is the breaker's own refusal: want ErrCircuitOpen, got %T: %v", err, err)
	}
	if n := written(); n != 1 {
		t.Fatalf("nothing after the in-flight call may be written: %d requests recorded", n)
	}
	for _, a := range []string{AuditCrashed, AuditCircuitOpened, AuditTimedOut} {
		if sink.contains(a) {
			t.Fatalf("a deliberate stop touches no breaker: %v in %v", a, sink.actions())
		}
	}
}

// J (the wire, F-4): the server's stop with a batch in flight. The
// reload swap ends the previous generation through this same Stop, so one
// row covers both: ErrStopped for the written call, the plugin stopped,
// the stopped row on the audit trail and no crash row.
func TestDetectorSeamStopAbandonsInFlightAsStopped(t *testing.T) {
	env, written := seamRecorder(t)
	sink := &auditSink{}
	h := startDetectorHost(t, "hang", env, func(o *Options) { setDetTimeout(o, 30*time.Second) }, sink, false)
	prov := onlyProvider(t, h)
	inFlight := seamInFlight(t, prov, written)
	h.Stop(context.Background())
	seamStopped(t, <-inFlight, "the written call the host's stop abandoned")
	if detState(h) != StateStopped {
		t.Fatalf("state after Stop = %s, want stopped", detState(h))
	}
	if !sink.contains(AuditStopped) || sink.contains(AuditCrashed) {
		t.Fatalf("a stop is a stop, not a crash: %v", sink.actions())
	}
	if n := written(); n != 1 {
		t.Fatalf("nothing after the in-flight call may be written: %d requests recorded", n)
	}
}

// K (white-box, F-4): from the mark on, no call is written. Detect and
// the hook surface refuse not sent while the host state still says
// running, the declared type reads down (the table's stopping row), and
// the recorder proves nothing reached the process. Unmarked, the handle
// serves again.
func TestDetectorSeamStoppingMarkRefusesNewCalls(t *testing.T) {
	env, written := seamRecorder(t)
	h := startDetectorHost(t, "ok", env, nil, nil, false)
	prov := onlyProvider(t, h)
	p := h.find(detPluginID)
	p.markStopping(errors.New("test: a deliberate stop"))
	_, err := prov.Detect(context.Background(), "failing-file", nil, twoInputs)
	seamNotSent(t, err, "a detect after the stopping mark")
	if _, err := p.callHook(context.Background(), MethodTransformApply, map[string]any{}); !errors.Is(err, ErrNotSent) || errors.Is(err, ErrPluginDead) {
		t.Fatalf("a hook call after the stopping mark is not sent: want ErrNotSent, got %T: %v", err, err)
	}
	if n := written(); n != 0 {
		t.Fatalf("nothing may be written after the mark: %d requests recorded", n)
	}
	reg, tr, _ := h.DetectorSnapshot().Type("plugin:failing-file")
	if tr.State != DetectorStateDown {
		t.Fatalf("a stopping plugin's type reads down (the table's stopping row): %s", tr.State)
	}
	if reg.State != StateRunning {
		t.Fatalf("the mark precedes the state change: the host state still says running, got %s", reg.State)
	}
	p.clearStopping()
	wantKeys(t, detect(t, prov, twoInputs), twoKeys...)
}

// countingFailWriter counts every write and then fails it: what the
// host wrote to a process whose stdin is gone.
type countingFailWriter struct {
	countingWriter
	err error
}

func (w *countingFailWriter) Write(p []byte) (int, error) {
	w.written.Add(int64(len(p)))
	return 0, w.err
}

// L (white-box, F-6): a convert after the stopping mark is refused
// unwritten. Convert reaches its process for a long call while the state
// still reads running through the shutdown grace; it is gated on the mark
// like every other surface: the refusal names the mark, nothing reaches
// the process (a swapped-in handle counts the bytes), and the live
// process serves a lawful convert once the mark is lifted.
func TestDetectorSeamStoppingMarkRefusesConvert(t *testing.T) {
	h := startFormatHost(t, nil, nil)
	providers := h.FormatProviders()
	if len(providers) != 1 {
		t.Fatalf("want one format provider, got %d", len(providers))
	}
	prov := providers[0]
	src := t.TempDir()
	if err := os.WriteFile(filepath.Join(src, "testplugin.txt"), []byte("first\nsecond\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	p := h.find("testorama.testplugin")
	pipe := &countingFailWriter{err: errors.New("write |1: broken pipe")}
	p.mu.Lock()
	saved := p.proc
	p.proc = seamProc(pipe)
	p.mu.Unlock()
	p.markStopping(errors.New("test: a deliberate stop"))
	_, err := prov.Convert(context.Background(), "testplugin.fmt", src)
	p.mu.Lock()
	p.proc = saved
	p.mu.Unlock()
	if !errors.Is(err, ErrNotSent) || errors.Is(err, ErrPluginDead) || !strings.Contains(err.Error(), "stopping") {
		t.Fatalf("a convert after the stopping mark is refused as not sent, naming the mark: got %T: %v", err, err)
	}
	if n := pipe.written.Load(); n != 0 {
		t.Fatalf("nothing may be written to the process being ended: %d bytes", n)
	}
	p.clearStopping()
	out, err := prov.Convert(context.Background(), "testplugin.fmt", src)
	if err != nil {
		t.Fatalf("with the mark lifted the live process converts: %v", err)
	}
	defer out.Release()
	if out.Summary.Results != 2 {
		t.Fatalf("the lawful convert: want 2 results, got %d", out.Summary.Results)
	}

	// F-10: the mark lands BETWEEN the two gates, after the scratch dir was
	// made and before the write. The second gate catches it: the same
	// refusal, nothing written.
	land := func() { p.markStopping(errors.New("test: a deliberate stop between the gates")) }
	convertBetweenGates.Store(&land)
	defer convertBetweenGates.Store(nil)
	pipe2 := &countingFailWriter{err: errors.New("write |1: broken pipe")}
	p.mu.Lock()
	p.proc = seamProc(pipe2)
	p.mu.Unlock()
	_, err = prov.Convert(context.Background(), "testplugin.fmt", src)
	p.mu.Lock()
	p.proc = saved
	p.mu.Unlock()
	if !errors.Is(err, ErrNotSent) || errors.Is(err, ErrPluginDead) || !strings.Contains(err.Error(), "stopping") {
		t.Fatalf("a mark that lands between the two gates refuses the convert: got %T: %v", err, err)
	}
	if n := pipe2.written.Load(); n != 0 {
		t.Fatalf("nothing may be written once the mark landed: %d bytes", n)
	}
}

// M (F-7): the double refuses to start `crash-once` without
// TESTPLUGIN_SPAWN_FILE — naming the variable on stderr, exiting non-zero
// — and so the host's Start fails loudly. Without the file every process
// counts as the first spawn and crashes on its own first call: a fixture
// that would look like a plugin that never recovers.
func TestDetectorSeamCrashOnceRefusesWithoutASpawnFile(t *testing.T) {
	cmd := exec.CommandContext(t.Context(), testPluginBin)
	cmd.Env = []string{"TESTORAMA_PLUGIN_ID=" + detPluginID, "TESTPLUGIN_API=1.2.0", "TESTORAMA_TESTPLUGIN_DETECTOR_MODE=crash-once"}
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("crash-once without TESTPLUGIN_SPAWN_FILE must refuse to start: the double ran and exited 0 (%s)", strings.TrimSpace(string(out)))
	}
	if !strings.Contains(string(out), "TESTPLUGIN_SPAWN_FILE") {
		t.Fatalf("the refusal names the missing variable: %q", string(out))
	}

	h := startDetectorHost(t, "crash-once", nil, nil, nil, true)
	if err := h.Start(context.Background()); err == nil {
		t.Fatal("the host's Start must fail loudly for a double that refuses to start")
	}
	if len(h.DetectorProviders()) != 0 {
		t.Fatal("a double that refused to start exposes no provider")
	}
}
