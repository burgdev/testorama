//go:build unix

package plugin

// supervise_count_window_test.go: THE COUNT'S OWN GENERATION CHECK
// (add-detector-plugin-protocol, the final review's last item, zone P).
// The ninth window of supervise_window_test.go, in its own file because
// its interleaving point is a FIFO, a Unix object (the vcs package's
// fifo test is the precedent for the tag).
//
// W9, a re-arm BEFORE the count of a failed spawn
// (countSpawnFailure's generation check), alone. The two-step branches'
// rows all FOLLOW their count, and the handshake's fail leg sends a loop
// re-armed before its detach to a set-aside on its process guards, so no
// sink can land a re-arm in this window: the only place where the count's
// generation check is the sole guard is between beginSpawn and the count
// on a spawn that fails BEFORE there is a process, and nothing in that
// stretch records a row. The supply-chain gate opens it instead:
// checkEntrypoint reads a pinned entrypoint whole before every spawn, and
// a read of a FIFO with no writer blocks inside its open, on the loop's
// own goroutine, with no lock held. So: the double is pinned by digest;
// after it runs, its entrypoint is swapped for a FIFO; the process is
// crashed by the pid the host started it with; the loop counts one crash,
// backs off, takes its gate (starting) and blocks on the FIFO's open. A
// NON-BLOCKING write-open is admitted exactly when a reader waits there:
// that is the oracle's signal, and the descriptor it answers keeps the
// loop's read blocked. The binary is restored under the path (the loop's
// read holds the unlinked FIFO's inode) and the plugin is RE-ARMED: the
// new loop spawns the restored binary and comes up running while the
// stale loop still sits inside its gate. Then the oracle writes through
// the FIFO: a digest that does not match the pin, a permanent refusal on
// the stale loop's path to the count. THE LAW: the stale loop's count is
// REFUSED; a re-armed plugin that runs carries no streak from the loop
// the re-arm replaced, no rejection row, and no last error. Named mutant:
// countSpawnFailure's generation check removed: the stale loop then
// counts one crash on the re-armed plugin's fresh streak, writes
// plugin.rejected over a plugin that is running, and leaves the digest's
// error as its last error (its publish is still refused by its own
// generation check, so the plugin is not disabled).
//
// The mutant is planted in an isolated copy of the tree, three times;
// the kills are in the lane's report. Nothing here is skipped.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"syscall"
	"testing"
	"time"
)

// entrypointPin answers the digest pin of the file the host will read:
// PluginOptions.Digest's shape.
func entrypointPin(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path) //nolint:gosec // G304: the test's own path: the plugin binary the suite built, pinned by its digest (fix-lint-gosec, R-LG-4)
	if err != nil {
		t.Fatalf("read %s for its pin: %v", path, err)
	}
	sum := sha256.Sum256(raw)
	return "sha256:" + hex.EncodeToString(sum[:])
}

// swapForFifo replaces the entrypoint at path with a FIFO: the next
// spawn's supply-chain gate opens it for reading and blocks (no writer).
func swapForFifo(t *testing.T, path string) {
	t.Helper()
	if err := os.Remove(path); err != nil {
		t.Fatalf("remove the entrypoint %s: %v", path, err)
	}
	if err := syscall.Mkfifo(path, 0o700); err != nil {
		t.Fatalf("make the FIFO %s: %v", path, err)
	}
}

// admitTheReader polls the FIFO with a NON-BLOCKING write-open: it is
// admitted exactly when a reader is waiting inside its open, and the
// descriptor it answers keeps that reader's read blocked (no data, no
// EOF) until the test writes and closes it.
func admitTheReader(t *testing.T, path string) *os.File {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		f, err := os.OpenFile(path, os.O_WRONLY|syscall.O_NONBLOCK, 0) //nolint:gosec // G304: the test's own FIFO under its temp dir, write-opened non-blocking to admit its reader (fix-lint-gosec, R-LG-4)
		if err == nil {
			return f
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("no supervise loop opened %s for reading within 5s", path)
	return nil
}

// W9: a re-arm before the count of a failed spawn. THE LAW: the stale
// loop, woken inside the supply-chain gate after the re-arm, counts
// NOTHING: the running plugin's streak stays at zero, no plugin.rejected
// row is written for it, and its last error stays empty. Named mutant:
// countSpawnFailure's generation check removed.
func TestSuperviseWindowRearmBeforeTheCountOfAFailedSpawnCountsNothing(t *testing.T) {
	base := superviseFrames()
	sink := &auditSink{}
	pin := entrypointPin(t, testPluginBin)
	h := startDetectorHost(t, "ok", nil, func(o *Options) {
		o.Backoff = 20 * time.Millisecond
		po := o.Plugins[detPluginID]
		po.Digest = pin
		o.Plugins[detPluginID] = po
	}, sink, false)
	waitRunning(t, h)
	p := h.find(detPluginID)
	e0 := h.SpawnEpoch(detPluginID) // the first arm's attach
	exe := p.manifest.EntrypointPath()

	// The pinned entrypoint becomes a FIFO: the next spawn's gate blocks
	// on it. The cleanup restores the binary and closes the write end, so
	// no loop is ever left inside a gate under the host's Stop.
	var w *os.File
	restored := false
	t.Cleanup(func() {
		if w != nil {
			_ = w.Close()
		}
		if !restored {
			_ = os.Remove(exe)
			_ = copyFile(testPluginBin, exe)
		}
	})
	swapForFifo(t, exe)
	pr := p.getProc()
	if pr == nil || pr.cmd.Process == nil {
		t.Fatal("no live process to crash")
	}
	if err := pr.cmd.Process.Kill(); err != nil {
		t.Fatalf("kill pid %d: %v", pr.cmd.Process.Pid, err)
	}
	// The loop counts the crash, backs off, takes its gate and opens the
	// FIFO: it waits there for a writer.
	w = admitTheReader(t, exe)
	if st := detState(h); st != StateStarting {
		t.Fatalf("state while the loop sits inside its gate: %s, want starting", st)
	}

	// Restore the binary under the path, then THE RE-ARM: the new loop
	// spawns the restored binary and comes up running; the stale loop is
	// still inside its gate's read.
	_ = os.Remove(exe)
	if err := copyFile(testPluginBin, exe); err != nil {
		t.Fatalf("restore the entrypoint: %v", err)
	}
	restored = true
	rearmAtOnce(t, h, 1)
	waitRunning(t, h)
	e := h.SpawnEpoch(detPluginID)

	// The release: bytes that do not hash to the pin, so the stale loop's
	// gate refuses permanently and the loop goes on to its count.
	if _, err := w.Write([]byte("not the pinned binary")); err != nil {
		t.Fatalf("write through the FIFO: %v", err)
	}
	_ = w.Close()
	w = nil
	waitLoops(t, base+1, "the stale loop ended")

	st := h.Statuses()[0]
	consec, consecTO := streak(p)
	crashed, restarted, opened := crashRecords(sink)
	rejected := countActions(sink, AuditRejected)
	started := countActions(sink, AuditStarted)
	if st.State != StateRunning || st.Restarts != 0 {
		t.Errorf("state %s with %d restarts after the re-arm, want running and 0", st.State, st.Restarts)
	}
	if st.LastError != "" {
		t.Errorf("last error %q on a running plugin whose stale loop woke after the re-arm, want empty (countSpawnFailure's generation check: the stale loop counted the gate's refusal)", st.LastError)
	}
	if consec != 0 || consecTO != 0 {
		t.Errorf("a stale loop woken after the re-arm counts nothing: streaks crash %d, timeout %d, want 0 and 0 (countSpawnFailure's generation check)", consec, consecTO)
	}
	if rejected != 0 {
		t.Errorf("plugin.rejected rows over a re-armed plugin that runs: %d, want 0 (countSpawnFailure's generation check: the stale loop wrote its gate's refusal for a plugin it no longer supervised: %v)", rejected, sink.actions())
	}
	if crashed != 1 || restarted != 0 || opened != 0 || started != 2 {
		t.Errorf("rows: plugin.crashed=%d plugin.restarted=%d plugin.circuit_open=%d plugin.started=%d, want 1, 0, 0 and 2 (the crash before the re-arm; a start per arm)", crashed, restarted, opened, started)
	}
	if got := h.SpawnEpoch(detPluginID); got != e0+1 || e != e0+1 {
		t.Errorf("spawn epochs over the crash and the re-arm: %d then %d, want exactly %d (the re-arm's attach alone)", e0, got, e0+1)
	}
	if st.DigestPin != pin {
		t.Errorf("digest pin %q, want %q", st.DigestPin, pin)
	}
	// The plugin answers on the process the re-arm armed.
	prov := onlyProvider(t, h)
	wantKeys(t, detect(t, prov, twoInputs), twoKeys...)
	if _, err := h.Health(context.Background(), detPluginID); err != nil {
		t.Errorf("health.check after the re-arm: %v", err)
	}
}
