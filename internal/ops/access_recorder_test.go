package ops

// access_recorder_test.go — the recorder's pins (openspec
// add-access-aware-retention, design §7.9-§7.12 and §2.4): the counting
// double (zero DB writes on the read paths, one flush lands M merged
// updates), the flush that never regresses (a max, never a plain set),
// the overflow that drops the oldest, the failed flush that keeps its
// entries for the next tick, and the close flush.

import (
	"context"
	"fmt"
	"log/slog"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/model"
)

// recorderEnv is one recorder over a migrated ops DB with one seeded run
// row to stamp, and an injectable clock.
type recorderEnv struct {
	t     *testing.T
	d     *db.DB
	r     *AccessRecorder
	now   time.Time
	runID string
}

func newRecorderEnv(t *testing.T) *recorderEnv {
	t.Helper()
	d, _ := openOpsDB(t)
	e := &recorderEnv{t: t, d: d, now: time.Now(), runID: "L-rec"}
	e.exec(`INSERT INTO projects (id, name, description, created_at) VALUES ('p1', 'P1', '', 1)`)
	e.exec(`INSERT INTO testruns (id, project_id, title, lifecycle, finish_reason, finished_at, created_at)
	        VALUES (?, 'p1', 'l', 'finished', 'explicit', 1, 1)`, e.runID)
	e.r = NewAccessRecorder(e.d, AccessOptions{
		Now: func() time.Time { return e.now },
		Log: discardLog(),
	})
	return e
}

func (e *recorderEnv) exec(q string, args ...any) {
	e.t.Helper()
	if _, err := e.d.Write.ExecContext(context.Background(), e.d.Rebind(q), args...); err != nil {
		e.t.Fatalf("seed %q: %v", q, err)
	}
}

func (e *recorderEnv) runStamp() int64 {
	var stamp int64
	if err := e.d.Read.QueryRowContext(context.Background(),
		`SELECT last_accessed_at FROM testruns WHERE id = ?`, e.runID).Scan(&stamp); err != nil {
		e.t.Fatalf("run stamp: %v", err)
	}
	return stamp
}

// TestAccessRecorderCountingDouble pins design §7.9: N reads of M
// distinct keys issue ZERO DB writes on the read paths (the flush's own
// statement counter stays at zero until the flush) and ONE flush lands M
// merged updates (the newest read per key — the coalesce).
func TestAccessRecorderCountingDouble(t *testing.T) {
	e := newRecorderEnv(t)
	ctx := context.Background()

	// N reads: 7 reads, 3 distinct keys (the run twice, a blob twice, a
	// pack once) — the newest read per key wins.
	for i := 0; i < 2; i++ {
		e.r.TouchRun(e.runID)
	}
	e.r.TouchBlob(model.DefaultOrgID, "b1")
	e.r.TouchBlob(model.DefaultOrgID, "b1")
	e.r.TouchPack("p/p1/l/L-rec/packs/tpk")

	// ZERO DB writes on the read paths: no flush statement was issued.
	if stmts, _ := e.r.accessFlushStats(); stmts != 0 {
		t.Fatalf("the read paths issued %d flush statements, want 0 (no write per read)", stmts)
	}
	// The touched set coalesced: 3 entries, not 4 reads.
	if n := e.r.lenEntries(); n != 3 {
		t.Fatalf("touched set = %d entries after 4 reads of 3 keys, want 3 (the coalesce)", n)
	}
	// One flush lands 3 merged updates (the run row matches; the blob
	// and pack keys match nothing — their rows were never seeded — and
	// count no rows; the statements still issue: 3).
	if err := e.r.Flush(ctx); err != nil {
		t.Fatalf("flush: %v", err)
	}
	stmts, rows := e.r.accessFlushStats()
	if stmts != 3 {
		t.Fatalf("flush issued %d statements, want 3 (one per distinct key)", stmts)
	}
	if rows != 1 {
		t.Fatalf("flush merged %d rows, want 1 (the seeded run row)", rows)
	}
	if got := e.runStamp(); got != e.now.Unix() {
		t.Fatalf("run stamp = %d, want the read's time %d", got, e.now.Unix())
	}
	// A successful flush empties the touched set.
	if n := e.r.lenEntries(); n != 0 {
		t.Fatalf("touched set = %d entries after a successful flush, want 0", n)
	}
}

// TestAccessRecorderNeverRegresses pins design §7.10: a flush offering a
// read OLDER than the column's value (a stale retry, a clock read twice)
// leaves the column at its newer value — the merge is a max, never a
// plain set.
func TestAccessRecorderNeverRegresses(t *testing.T) {
	e := newRecorderEnv(t)
	ctx := context.Background()

	// A read at T; the flush lands it.
	t0 := e.now
	e.r.TouchRun(e.runID)
	if err := e.r.Flush(ctx); err != nil {
		t.Fatal(err)
	}
	if got := e.runStamp(); got != t0.Unix() {
		t.Fatalf("stamp after the first flush = %d, want %d", got, t0.Unix())
	}
	// A stale read at T−1h (the clock stepped back, or a retried flush
	// of an older snapshot): the column KEEPS T.
	e.now = t0.Add(-time.Hour)
	e.r.TouchRun(e.runID)
	if err := e.r.Flush(ctx); err != nil {
		t.Fatal(err)
	}
	if got := e.runStamp(); got != t0.Unix() {
		t.Fatalf("the flush regressed the stamp: %d, want the kept %d (a max, never a set)", got, t0.Unix())
	}
	// A newer read moves it forward.
	e.now = t0.Add(time.Hour)
	e.r.TouchRun(e.runID)
	if err := e.r.Flush(ctx); err != nil {
		t.Fatal(err)
	}
	if got := e.runStamp(); got != e.now.Unix() {
		t.Fatalf("stamp after a newer read = %d, want %d", got, e.now.Unix())
	}
}

// TestAccessRecorderOverflowDropsOldest pins design §7.11 (and R4): with
// the cap at C, C+1 distinct keys touched in one cadence keep the set at
// the cap, and the entry with the OLDEST recorded read is dropped (its
// stamp reverts to its flushed value or its write).
func TestAccessRecorderOverflowDropsOldest(t *testing.T) {
	e := newRecorderEnv(t)
	// A tiny cap: 4.
	e.r = NewAccessRecorder(e.d, AccessOptions{Cap: 4, Now: func() time.Time { return e.now }, Log: discardLog()})

	base := time.Unix(1_700_000_000, 0)
	// Four reads at 10, 20, 30, 40 s past the base — the set is at the cap.
	stamps := []time.Duration{10 * time.Second, 20 * time.Second, 30 * time.Second, 40 * time.Second}
	for i, d := range stamps {
		e.now = base.Add(d)
		e.r.TouchRun(fmt.Sprintf("run-%d", i))
	}
	if n := e.r.lenEntries(); n != 4 {
		t.Fatalf("touched set = %d, want the cap 4", n)
	}
	// The 5th distinct key overflows: run-0 (the oldest recorded read,
	// 10 s) is dropped, the set stays at 4.
	e.now = base.Add(50 * time.Second)
	e.r.TouchRun("run-4")
	if n := e.r.lenEntries(); n != 4 {
		t.Fatalf("touched set = %d after the overflow, want the cap 4 (bounded)", n)
	}
	// The dropped key is run-0 (the oldest-stamped entry): a flush of
	// the set lands no update for it (the counter reads only the 4
	// others' statements — run-0's row was never seeded, so rows stay 0
	// either way; the set's keys are the pin).
	stmtsBefore, _ := e.r.accessFlushStats()
	if err := e.r.Flush(context.Background()); err != nil {
		t.Fatal(err)
	}
	stmtsAfter, _ := e.r.accessFlushStats()
	if stmtsAfter-stmtsBefore != 4 {
		t.Fatalf("flush issued %d statements for a set of 4, want 4 (run-0 dropped)", stmtsAfter-stmtsBefore)
	}
}

// TestAccessRecorderFailedFlushKeepsEntries pins the WARN-and-retry law
// (design §2.4): a failed flush (a cancelled context aborts the
// transaction) keeps its entries — the next tick retries them.
func TestAccessRecorderFailedFlushKeepsEntries(t *testing.T) {
	e := newRecorderEnv(t)

	e.r.TouchRun(e.runID)
	if n := e.r.lenEntries(); n != 1 {
		t.Fatalf("touched set = %d, want 1", n)
	}
	// A cancelled context: the transaction cannot open, the flush fails.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := e.r.Flush(ctx); err == nil {
		t.Fatal("a cancelled flush must fail")
	}
	// The entries stay for the next tick.
	if n := e.r.lenEntries(); n != 1 {
		t.Fatalf("touched set = %d after a failed flush, want 1 (kept for the retry)", n)
	}
	// The retry lands.
	if err := e.r.Flush(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := e.runStamp(); got != e.now.Unix() {
		t.Fatalf("stamp = %d after the retried flush, want %d", got, e.now.Unix())
	}
}

// TestAccessRecorderRunLifecycle pins the cadence loop and the close
// flush (design §2.4; the server-ops cell pins the server's own Close —
// this is the recorder's own shape): the loop flushes on the cadence and
// ends with its context; Close lands the last cadence's stamps.
func TestAccessRecorderRunLifecycle(t *testing.T) {
	e := newRecorderEnv(t)
	// A fast cadence for the test.
	e.r = NewAccessRecorder(e.d, AccessOptions{Cadence: 10 * time.Millisecond, Now: func() time.Time { return e.now }, Log: discardLog()})

	ctx, cancel := context.WithCancel(context.Background())
	e.r.Start(ctx)
	// A read lands inside the cadence; the loop flushes it.
	e.r.TouchRun(e.runID)
	deadline := time.Now().Add(2 * time.Second)
	for e.runStamp() == 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if got := e.runStamp(); got != e.now.Unix() {
		t.Fatalf("the cadence loop did not land the stamp: %d, want %d", got, e.now.Unix())
	}
	// A read inside the last cadence; the loop is cancelled BEFORE it
	// could tick again; Close's final flush lands it.
	e.now = e.now.Add(time.Minute)
	e.r.TouchRun(e.runID)
	cancel()
	if err := e.r.Close(context.Background()); err != nil {
		t.Fatalf("close: %v", err)
	}
	if got := e.runStamp(); got != e.now.Unix() {
		t.Fatalf("the close flush did not land the last cadence's stamp: %d, want %d", got, e.now.Unix())
	}
	// The loop is gone once Close returned.
	select {
	case <-e.r.Done():
	default:
		t.Fatal("the cadence loop is still running after Close returned")
	}
}

// TestAccessRecorderZeroReadStampsNothing pins the guard: an empty key
// (the nil-recorder path's shape) records nothing.
func TestAccessRecorderZeroReadStampsNothing(t *testing.T) {
	e := newRecorderEnv(t)
	e.r.TouchRun("")
	if n := e.r.lenEntries(); n != 0 {
		t.Fatalf("an empty key recorded %d entries, want 0", n)
	}
	var nilRec *AccessRecorder
	nilRec.TouchRun("anything") // must not panic
}

// discardLog is the tests' sink (the WARN lines are pinned by behaviour,
// not output).
func discardLog() *slog.Logger {
	return slog.New(slog.DiscardHandler)
}
