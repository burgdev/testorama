// Pen-test round for the outbox consumer (12-finding fixes): poison
// events MID-batch, and dual-consumer safety of the match-on-ingest
// writes (unique index + conditional upsert). Same manual-drive harness
// as consumer_test.go: initCursor + pollOnce, deterministic, no loop
// timing. The baseline suite covers poison-first and transient-hold.
package triage

import (
	"context"
	"fmt"
	"sync"
	"testing"
)

// seedResultSig is seedResult with an EXPLICIT stable key, message and
// trace: several results can share one signature (same case, same
// failure) while keeping distinct result ids — the recurring-failure
// shape.
func (e *consumerEnv) seedResultSig(t *testing.T, resultID, caseID, stableKey, message, trace string) {
	t.Helper()
	ctx := context.Background()
	now := nowMillis()
	stmts := []struct {
		q  string
		as []any
	}{
		{`INSERT OR IGNORE INTO projects (id, name, created_at) VALUES ('p1', 'p1', ?)`, []any{now}},
		{`INSERT OR IGNORE INTO testruns (id, project_id, created_at) VALUES ('l1', 'p1', ?)`, []any{now}},
		{`INSERT OR IGNORE INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_at)
		  VALUES (?, 'p1', ?, 'history-id', ?, ?, ?)`, []any{caseID, stableKey, "Case." + caseID, caseID, now}},
		{`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status,
		  message, trace, created_at) VALUES (abs(random()), ?, 'l1', 'p1', ?, 'r.json', 1, 'failed', ?, ?, ?)`,
			[]any{resultID, caseID, message, trace, now}},
	}
	for _, s := range stmts {
		if _, err := e.d.Write.ExecContext(ctx, s.q, s.as...); err != nil {
			t.Fatalf("seed %q: %v", s.q, err)
		}
	}
}

// A poison event in the MIDDLE of a batch: the events before it are
// already processed, the events after it must still process — the skip
// may not abort the batch. Cursor row (not just memory) ends past it.
func TestConsumerPoisonMidBatchLaterEventsStillProcess(t *testing.T) {
	e := newConsumerEnv(t)
	e.seedResultSig(t, "r1", "c1", "sk-1", "boom one", "BoomError: one\n    at A (a.ts:1)")
	e.seedResultSig(t, "r3", "c3", "sk-3", "boom three", "BoomError: three\n    at C (c.ts:1)")
	e.seedEvent(t, "e1", "r1", "c1", "")
	e.seedEvent(t, "e2", "rx", "cx", `{"resultId":"r2"`) // truncated JSON: poison, mid-batch
	e.seedEvent(t, "e3", "r3", "c3", "")

	c := NewConsumer(e.d, e.svc, e.settings)
	c.initCursor(context.Background())
	if err := c.pollOnce(context.Background()); err != nil {
		t.Fatalf("poison mid-batch must not fail the poll: %v", err)
	}
	if got := e.cursor(t); got != "e3" {
		t.Fatalf("cursor row: want e3 (past the poison), got %q", got)
	}
	if n := e.count(t, `SELECT COUNT(*) FROM triage_suggestions`); n != 2 {
		t.Fatalf("want suggestions for e1 AND e3 (poison must not kill the batch tail), got %d", n)
	}
	if n := e.count(t, `SELECT COUNT(*) FROM triage_suggestions WHERE case_id = 'cx'`); n != 0 {
		t.Fatalf("poison event left data behind: %d rows", n)
	}
	// Each surviving suggestion counted its event exactly once.
	if n := e.count(t, `SELECT COUNT(*) FROM triage_suggestions WHERE occurrences <> 1`); n != 0 {
		t.Fatalf("occurrence counts drifted for surviving events: %d rows", n)
	}
}

// Two consumers tailing the SAME outbox window concurrently (accidental
// dual-boot on one DB; doc.go: single-consumer by design, but the writes
// must stay safe). The DATA PLANE must land exact under any
// interleaving: one occurrence row per result (PK), the defect counter
// equals distinct results (RowsAffected-guarded bump), one defect-driven
// mute per case (unique index + DO NOTHING), and no re-minted open
// suggestion.
func TestConsumerDualPollersSameOutboxExactDataPlane(t *testing.T) {
	e := newConsumerEnv(t)
	const N = 8
	for i := 1; i <= N; i++ {
		rid := fmt.Sprintf("r%02d", i)
		e.seedResultSig(t, rid, "c1", "sk-dual", "boom dual", "BoomError: dual\n    at D (d.ts:7)")
		e.seedEvent(t, fmt.Sprintf("e%02d", i), rid, "c1", "")
	}

	// Pass 1 (single consumer): N same-signature events aggregate into
	// ONE open fingerprint suggestion with occurrences = N.
	a := NewConsumer(e.d, e.svc, e.settings)
	a.initCursor(context.Background())
	if err := a.pollOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	if n := e.count(t, `SELECT COUNT(*) FROM triage_suggestions WHERE state = 'open'`); n != 1 {
		t.Fatalf("want 1 aggregated open suggestion, got %d", n)
	}
	if occ := e.count(t, `SELECT occurrences FROM triage_suggestions WHERE state = 'open'`); occ != N {
		t.Fatalf("aggregated occurrences: want %d, got %d", N, occ)
	}

	// Human confirms → defect known; attach path is now live for replays.
	sgs, _, err := e.svc.ListSuggestions(context.Background(), "p1", "open", "", "", 10, 0)
	if err != nil || len(sgs) != 1 {
		t.Fatalf("list suggestions: %v %d", err, len(sgs))
	}
	out, err := e.svc.ConfirmSuggestion(context.Background(), "human", "p1", sgs[0].ID, "product", "", "")
	if err != nil {
		t.Fatal(err)
	}
	defectID := out.DefectID

	// Dual boot: shared cursor row reset to "" and TWO consumers tailing
	// the same window concurrently until quiescent (30 polls each; after
	// the first pass every poll is a cheap no-op).
	if _, err := e.d.Write.ExecContext(context.Background(),
		`UPDATE triage_consumer SET last_event_id = '' WHERE id = 1`); err != nil {
		t.Fatal(err)
	}
	errCh := make(chan error, 2)
	var wg sync.WaitGroup
	for k := 0; k < 2; k++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c := NewConsumer(e.d, e.svc, e.settings)
			c.initCursor(context.Background())
			for i := 0; i < 30; i++ {
				if err := c.pollOnce(context.Background()); err != nil {
					errCh <- fmt.Errorf("dual poller: %w", err)
					return
				}
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatal(err)
	}

	// EXACT data plane, regardless of how the two tails interleaved.
	if n := e.count(t, `SELECT COUNT(*) FROM defect_occurrences WHERE defect_id = ?`, defectID); n != N {
		t.Fatalf("occurrence rows: want exactly %d (unique (defect_id,result_id)), got %d", N, n)
	}
	if n := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, defectID); n != N {
		t.Fatalf("defect counter: want exactly %d (bump only on insert), got %d", N, n)
	}
	if n := e.count(t, `SELECT COUNT(*) FROM mutes WHERE defect_id = ?`, defectID); n != 1 {
		t.Fatalf("defect-driven mutes for the one case: want exactly 1, got %d", n)
	}
	if n := e.count(t, `SELECT COUNT(*) FROM triage_suggestions WHERE state = 'open'`); n != 0 {
		t.Fatalf("attach must suppress open suggestions, got %d", n)
	}
	if n := e.count(t, `SELECT COUNT(*) FROM triage_suggestions`); n != 1 {
		t.Fatalf("suggestion rows forked under dual consume: want 1 total, got %d", n)
	}
	if got := e.cursor(t); got != fmt.Sprintf("e%02d", N) {
		t.Fatalf("cursor row after dual consume: want e%02d, got %q", N, got)
	}
}

// Overlapping double-tail of the SUGGESTION path (the full-window replay
// shape: pruned-outbox self-heal / dual boot). Row-level invariants are
// the unique index's guarantee and must hold exactly: still ONE open
// row, no forked rows, no lost events. The aggregate counter is
// documented approximate under overlapping double-consume (doc.go:
// single-consumer by design; the conditional upsert suppresses a
// replayed result id) — it must neither lose events nor run away.
func TestConsumerOverlappingDoubleTailSuggestionRowHolds(t *testing.T) {
	e := newConsumerEnv(t)
	const N = 4
	for i := 1; i <= N; i++ {
		rid := fmt.Sprintf("r%02d", i)
		e.seedResultSig(t, rid, "c1", "sk-overlap", "boom overlap", "BoomError: overlap\n    at O (o.ts:3)")
		e.seedEvent(t, fmt.Sprintf("e%02d", i), rid, "c1", "")
	}

	a := NewConsumer(e.d, e.svc, e.settings)
	a.initCursor(context.Background())
	if err := a.pollOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	if occ := e.count(t, `SELECT occurrences FROM triage_suggestions WHERE state = 'open'`); occ != N {
		t.Fatalf("first tail: occurrences want %d, got %d", N, occ)
	}

	// Second tail over the SAME window from a fresh boot (cursor reset).
	if _, err := e.d.Write.ExecContext(context.Background(),
		`UPDATE triage_consumer SET last_event_id = '' WHERE id = 1`); err != nil {
		t.Fatal(err)
	}
	b := NewConsumer(e.d, e.svc, e.settings)
	b.initCursor(context.Background())
	if err := b.pollOnce(context.Background()); err != nil {
		t.Fatal(err)
	}

	if n := e.count(t, `SELECT COUNT(*) FROM triage_suggestions WHERE state = 'open'`); n != 1 {
		t.Fatalf("open suggestion rows forked under overlapping double-tail: got %d", n)
	}
	if n := e.count(t, `SELECT COUNT(*) FROM triage_suggestions`); n != 1 {
		t.Fatalf("total suggestion rows: want 1, got %d", n)
	}
	occ := e.count(t, `SELECT occurrences FROM triage_suggestions WHERE state = 'open'`)
	if occ < N {
		t.Fatalf("overlapping double-tail LOST events: occurrences %d < %d", occ, N)
	}
	if occ > 2*N {
		t.Fatalf("overlapping double-tail ran away: occurrences %d > %d", occ, 2*N)
	}
	t.Logf("overlapping double-tail occurrence counter: %d (first tail: %d)", occ, N)
}
