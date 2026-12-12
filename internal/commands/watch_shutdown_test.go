package commands

// watch_shutdown_test.go pins M-C5 of fix-lint-context (design 3.3,
// R-LC-3): the watch agent's shutdown path keeps its FRESH context. The
// loop is handed a context that is already dead (the signal's); the
// drain and the finish must still land, on the shutdown's own two-minute
// context. The mutant that hands the shutdown the signal's context fails
// this with "context canceled": the upload detours into the journal and
// the finish never reaches the server.

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/testutil/cienv"
)

// TestWatchShutdownFinishesOnFreshContext: the signal context dead, the
// drain uploads the pending batch and the finish lands.
func TestWatchShutdownFinishesOnFreshContext(t *testing.T) {
	cienv.Scrub(t)
	f := newFakeExecutorServer(t)
	root := t.TempDir()
	// A journal of its own (the ref keys the file under os.TempDir): a
	// stale file from an earlier run must not queue entries here, and the
	// mutant's detour (a failed upload moves the batch into the journal)
	// must not leave one behind.
	jr, err := openJournal("shutdown-mc5#1")
	if err != nil {
		t.Fatal(err)
	}
	_ = os.Remove(jr.path)
	t.Cleanup(func() { _ = os.Remove(jr.path) })

	result := filepath.Join(root, "result.json")
	if err := os.WriteFile(result, []byte(`{"name":"ok"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	a := &agent{
		cl: newClient(f.srv.URL, "", 5*time.Second), project: "acme",
		ref: "shutdown-mc5#1", root: root, title: "shutdown-mc5#1",
		pg:         &progress{format: "json", w: io.Discard, tw: io.Discard},
		debounce:   50 * time.Millisecond,
		settle:     time.Millisecond,
		batchFiles: 50, batchWait: time.Second, heartbeat: time.Hour, poll: time.Hour,
		uploaded: map[string]string{}, last: map[string]fileSig{},
		changed: map[string]time.Time{}, pendingSet: map[string]bool{},
	}
	if err := a.prepare(t.Context()); err != nil {
		t.Fatalf("prepare: %v", err)
	}
	// One settled result, queued before the loop runs so the drain has a
	// batch to upload: the first scan only marks the file changed, the
	// next one (after the settle window) queues it.
	a.scan()
	time.Sleep(20 * time.Millisecond)
	a.scan()
	if len(a.pending) != 1 {
		t.Fatalf("pending = %v, want the one result queued", a.pending)
	}

	// The signal's context: dead before the loop runs (Ctrl-C at the
	// first select). Embedded runners hand the finish to their caller;
	// the watch agent flushes and finishes on its own.
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	err = a.loop(ctx)

	// M-C5: the drain and the finish ran on the shutdown's fresh context.
	if err != nil {
		t.Fatalf("M-C5: the shutdown must run on a fresh context, got %v", err)
	}
	f.mu.Lock()
	uploads, finishes := f.uploadN, len(f.finishes)
	f.mu.Unlock()
	if uploads != 1 {
		t.Errorf("M-C5: the drain must upload the pending batch, got %d upload(s)", uploads)
	}
	if finishes != 1 {
		t.Errorf("M-C5: the finish must land, got %d finish call(s)", finishes)
	}
}
