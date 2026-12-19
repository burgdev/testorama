package plugin

// rearm_loop_count_test.go — THE LOOP COUNT BOUND TO THIS SUBTEST's OWN LIVE
// FRAMES (openspec fix-test-mechanics-batch-9, item 2's third case; design
// §2.5). The re-arm tests count supervise loops to prove that no stale loop
// survives a re-arm. They used to read a BASELINE of the whole process before
// starting their host and to expect baseline+1 after — but the previous
// subtest's host was stopped by its cleanup, and Host.Stop returns at its
// wait group's release (the loop's deferred Done) BEFORE the goroutine's
// return completes: the dying loop's frame could still sit on its stack
// while the next subtest read its baseline, and under the rig it did (the
// reviewer's run of the tip: `a started plugin runs exactly one supervise
// loop: 1 live, baseline 1`, once in 12). An anchor read before an act that
// can move it — the first case's law, in a count.
//
// THE SHAPE: the count is bound to the live frames of THIS subtest's host,
// and no baseline is read. Exactly two calls begin a loop — Host.Start and
// Host.EnablePlugin — and both are made on the test goroutine; a goroutine
// started inside pprof.Do inherits the caller's labels (runtime/pprof: "a
// new goroutine inherits the labels of the goroutine that created it"), so
// each subtest wraps both in pprof.Do with its own label, and one helper
// counts, in the process's goroutine dump, the goroutines whose HEADER
// carries that label and whose stack holds each frame. A frame of another
// owner — dying or alive, of a previous subtest, a previous test or a
// parallel test's host — is invisible by construction; a stale loop of THIS
// host carries this subtest's label and stays counted (the oracle intact).
//
// THE MECHANIC'S FRAGILE HALF is the PRINTING, not the inheritance: the
// dump prints a goroutine's labels in its header (`goroutine 7 [sleep]
// {rearm: "…"}`) under GODEBUG tracebacklabels, on by default for a module
// whose go directive is 1.27 or later (this module: go 1.27.5) and absent
// under an older one. Hence P2-d (TestRearmLoopCountReadsThisSubtestsOwnFrames)
// proves the mechanic first — a loop started under this label is seen, one
// under another label and an unlabelled one are not — and holds the count
// under the hold (a foreign supervise frame alive through the first read and
// gone before the second): a mechanics drift reads as its own red, never as
// a green pin.

import (
	"context"
	"runtime"
	"runtime/pprof"
	"strconv"
	"strings"
	"testing"
	"time"
)

// rearmLabelKey is the goroutine label every loop the re-arm tests begin
// carries; its value is the subtest's own name (t.Name()).
const rearmLabelKey = "rearm"

// startDetectorHostLabelled is startDetectorHost with the host's FIRST loop
// labelled: Host.Start begins the loop on the caller's goroutine, inside
// the Do. Every later loop the host begins is EnablePlugin's — through
// enablePluginLabelled.
func startDetectorHostLabelled(label string, t *testing.T, mode string, extra map[string]string, mutate func(*Options), sink *auditSink, allowStartErr bool) *Host {
	t.Helper()
	var h *Host
	pprof.Do(context.Background(), pprof.Labels(rearmLabelKey, label), func(context.Context) {
		h = startDetectorHost(t, mode, extra, mutate, sink, allowStartErr)
	})
	return h
}

// enablePluginLabelled is EnablePlugin with the re-armed loop labelled: the
// loop begins inside EnablePlugin's own `go p.supervise(gen)`, on the
// caller's goroutine.
func enablePluginLabelled(label string, h *Host, id string) error {
	var err error
	pprof.Do(context.Background(), pprof.Labels(rearmLabelKey, label), func(context.Context) {
		err = h.EnablePlugin(id)
	})
	return err
}

// loopFrames counts a host's supervise and spawnAndHandshake frames: the
// first is on a loop's stack wherever it waits, the second only while the
// loop sits inside a spawn (the handshake included).
type loopFrames struct {
	supervise         int
	spawnAndHandshake int
}

// labelledLoopFrames counts the frames of the goroutines carrying
// rearm=<label> in the whole process's goroutine dump.
func labelledLoopFrames(label string) loopFrames {
	return framesInDump(goroutineDump(), func(header string) bool {
		return headerHasLabel(header, rearmLabelKey, label)
	})
}

// headerHasLabel reports whether a goroutine's header line carries the
// label key=value: the dump prints a goroutine's labels in braces between
// its state and its colon (`goroutine 7 [sleep] {rearm: "at_the_arm"}:`),
// the value quoted only when it needs quoting (`{rearm: TestX}` bare,
// `{rearm: TestX/at_the_arm}` quoted) — so the pair is read, not a literal.
func headerHasLabel(header, key, value string) bool {
	open, close_ := strings.Index(header, "{"), strings.LastIndex(header, "}")
	if open < 0 || close_ <= open {
		return false
	}
	inner := header[open+1 : close_]
	for inner != "" {
		pair := inner
		if i := strings.Index(inner, ","); i >= 0 {
			pair, inner = inner[:i], inner[i+1:]
		} else {
			inner = ""
		}
		k, v, ok := strings.Cut(strings.TrimSpace(pair), ":")
		if !ok || strings.TrimSpace(k) != key {
			continue
		}
		v = strings.TrimSpace(v)
		if unq, err := strconv.Unquote(v); err == nil {
			v = unq
		}
		return v == value
	}
	return false
}

// processLoopFrames counts the frames of every goroutine in the process,
// whatever its label: a context count for the dump and the mechanics cell,
// never a test's oracle (the baseline it replaces was the defect).
func processLoopFrames() loopFrames {
	return framesInDump(goroutineDump(), func(string) bool { return true })
}

// goroutineDump is the whole process's stack dump, grown until it fits.
func goroutineDump() string {
	buf := make([]byte, 1<<20)
	for {
		n := runtime.Stack(buf, true)
		if n < len(buf) {
			return string(buf[:n])
		}
		buf = make([]byte, 2*len(buf))
	}
}

// framesInDump counts per goroutine: a goroutine is a block of the dump
// whose first line is its header (`goroutine N [state] {labels}:`); its
// frames are counted when keep admits the header.
func framesInDump(dump string, keep func(header string) bool) loopFrames {
	var out loopFrames
	for _, block := range strings.Split(dump, "\n\n") {
		header, _, _ := strings.Cut(block, "\n")
		if !keep(header) {
			continue
		}
		out.supervise += strings.Count(block, "(*pluginState).supervise(")
		out.spawnAndHandshake += strings.Count(block, "(*pluginState).spawnAndHandshake(")
	}
	return out
}

// TestRearmLoopCountReadsThisSubtestsOwnFrames is P2-d: the mechanic proven
// first, then the count under the hold. Three hosts run side by side — one
// under this cell's label, one under another, one unlabelled — and the
// labelled count sees the first alone. Then a FOREIGN supervise frame is
// held alive through the first read (a throwaway host's first spawn parked
// before its attach, on the house's test-only hold) and gone before the
// second: the labelled count does not move; the process-wide count moves by
// one, which is exactly the arithmetic that made the baseline shape red
// (`got == base` at the check). Mutants: the helper counting the whole
// process reds at the hold (2 for 1); a label dropped from either
// loop-beginning call reds at the first check that reads it (0 for 1).
func TestRearmLoopCountReadsThisSubtestsOwnFrames(t *testing.T) {
	const label = "TestRearmLoopCountReadsThisSubtestsOwnFrames/own"
	own := startDetectorHostLabelled(label, t, "ok", nil, func(o *Options) { o.Backoff = 20 * time.Millisecond }, nil, false)
	waitRunning(t, own)

	// THE MECHANIC: a loop started under this label is seen.
	if got := labelledLoopFrames(label).supervise; got != 1 {
		t.Fatalf("a labelled host runs exactly one labelled supervise loop: %d live under rearm=%q (the labels do not print in this build, or the loop began outside the Do)", got, label)
	}
	// …one under ANOTHER label is not…
	other := startDetectorHostLabelled("TestRearmLoopCountReadsThisSubtestsOwnFrames/other", t, "ok", nil, nil, nil, false)
	waitRunning(t, other)
	if got := labelledLoopFrames(label).supervise; got != 1 {
		t.Fatalf("a loop under another label counts for this one: %d live under rearm=%q, want 1", got, label)
	}
	if got := labelledLoopFrames("TestRearmLoopCountReadsThisSubtestsOwnFrames/other").supervise; got != 1 {
		t.Fatalf("the other label's loop is not seen under its own label: %d, want 1", got)
	}
	// …and an UNLABELLED one is not.
	plain := startDetectorHost(t, "ok", nil, nil, nil, false)
	waitRunning(t, plain)
	if got := labelledLoopFrames(label).supervise; got != 1 {
		t.Fatalf("an unlabelled loop counts for a labelled one: %d live under rearm=%q, want 1", got, label)
	}
	before := processLoopFrames()
	if before.supervise < 3 {
		t.Fatalf("the process-wide count sees the three hosts' loops: %d, want at least 3", before.supervise)
	}

	// THE HOLD: a foreign supervise frame alive through the first read, gone
	// before the second. The throwaway host's first spawn is held before its
	// attach: its loop's frame is on the stack, inside spawnAndHandshake.
	hold := installHold(t, &testHoldBeforeAttach)
	foreign := detectorHost(t, "ok", nil, nil, nil, nil)
	if err := foreign.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	started := make(chan error, 1)
	go func() { started <- foreign.Start(context.Background()) }()
	hold.waitHeld(t) // the foreign loop is parked before its attach
	held := processLoopFrames()
	if held.supervise != before.supervise+1 || held.spawnAndHandshake != before.spawnAndHandshake+1 {
		t.Fatalf("the held foreign frame is on a stack: process-wide %d supervise, %d spawnAndHandshake; want %d and %d (the hold did not park the loop before its attach)", held.supervise, held.spawnAndHandshake, before.supervise, before.spawnAndHandshake+1)
	}
	// THE FIRST READ, under the hold: the labelled count is unmoved.
	if got := labelledLoopFrames(label).supervise; got != 1 {
		t.Fatalf("under a foreign frame held alive, this host's labelled supervise loops: %d, want 1 (a frame of another owner is being counted)", got)
	}
	// The baseline shape would have read its anchor HERE (the foreign frame
	// in it) and checked it after the frame left: `got == base`, red by its
	// own law — the reviewer's `1 live, baseline 1`.
	baselineShapeWouldRead := held.supervise
	// THE RELEASE: the hold lets go; the throwaway host stops; its loop ends.
	hold.letGo()
	if err := <-started; err != nil {
		t.Fatalf("the throwaway host's Start: %v", err)
	}
	foreign.Stop(context.Background())
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) && processLoopFrames().supervise != before.supervise {
		time.Sleep(10 * time.Millisecond)
	}
	after := processLoopFrames()
	// THE SECOND READ: the labelled count is still one; the process-wide
	// count moved by the foreign frame — the arithmetic of the old red.
	if got := labelledLoopFrames(label).supervise; got != 1 {
		t.Fatalf("after the foreign frame left, this host's labelled supervise loops: %d, want 1", got)
	}
	if after.supervise != before.supervise || after.spawnAndHandshake != before.spawnAndHandshake {
		t.Fatalf("the foreign frame left the process: %d supervise, %d spawnAndHandshake; want %d and %d", after.supervise, after.spawnAndHandshake, before.supervise, before.spawnAndHandshake)
	}
	t.Logf("P2-d: labelled %d under the hold and %d after it; the process-wide count %d -> %d -> %d — the baseline shape reads base=%d at the first read and got=%d at its check (red by its own law `got != base+1`), the labelled count never moves",
		1, 1, before.supervise, held.supervise, after.supervise, baselineShapeWouldRead, after.supervise)
}
