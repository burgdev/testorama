package ingest

// textdict_gc_test.go — the run-9 audit's dictionary LOW
// (fix-audit-run9), red-first: the content-addressed messages/traces
// dictionaries (migration 00044) had a write side only — no reclamation.
// Result rows die on the retention ladder, but their dictionary rows
// (and the SQLite FTS index riding the sync triggers) survived
// forever: an unbounded, quota-invisible plane. The GC law: a
// dictionary row dies with its LAST result reference — bounded per
// pass (the rate-limiter bucket fix's shape: capped retained state,
// amortized eviction), referenced rows never touched.
//
// FIX ROUND (the sonnet review's must-fix): the sweep now honors a
// GRACE WINDOW on created_at — a row younger than the window is never
// swept, closing the Postgres TOCTOU where an ingest tx re-uses a
// pre-existing dictionary row (ON CONFLICT DO NOTHING neither inserts
// nor locks it) while a concurrent READ COMMITTED sweep deletes it as
// an orphan between the ingest's statement and its commit, leaving the
// committed result with a dangling message_id/trace_id. SQLite never
// showed the race (the single write connection serializes) — the
// boundary is proven by row AGE here; the race itself is closed by
// construction (no ingest tx plausibly holds across 24h).
import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/model"
)

func dictCount(t *testing.T, s *Service, q string) int64 {
	t.Helper()
	var n int64
	if err := s.db.Read.QueryRowContext(context.Background(), q).Scan(&n); err != nil {
		t.Fatalf("probe %q: %v", q, err)
	}
	return n
}

// TestTextDictGCSweepsOrphans: dictionary rows die with their last
// result reference (the FTS index rides the delete triggers); a
// referenced row survives the sweep; a re-ingest re-seeds and stays.
func TestTextDictGCSweepsOrphans(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()
	uploadBatch(t, s)
	if n := dictCount(t, s, `SELECT COUNT(*) FROM messages`); n != 1 {
		t.Fatalf("fixture precondition: messages = %d, want 1", n)
	}
	// The retention ladder's result purge (hard delete — the GC job's
	// phase-A shape; the dictionary's refs die here). Aging the rows to
	// the far side of the grace window mirrors the retention reality: a
	// ref that died on the ladder belongs to a row older than any
	// window (retention days >> grace hours).
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(`DELETE FROM test_results`)); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"messages", "traces"} {
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
			`UPDATE `+table+` SET created_at = 0`)); err != nil {
			t.Fatal(err)
		}
	}
	msgs, traces, err := s.sweepTextDicts(ctx, 100, 100, time.Now().UnixMilli()-textDictGCGrace.Milliseconds())
	if err != nil {
		t.Fatal(err)
	}
	if msgs != 1 || traces != 1 {
		t.Fatalf("sweep deleted messages=%d traces=%d, want 1 and 1", msgs, traces)
	}
	if n := dictCount(t, s, `SELECT COUNT(*) FROM messages`); n != 0 {
		t.Fatalf("orphaned message row survived the sweep: %d left", n)
	}
	if n := dictCount(t, s, `SELECT COUNT(*) FROM traces`); n != 0 {
		t.Fatalf("orphaned trace row survived the sweep: %d left", n)
	}
	// The FTS index dies with the dictionary rows (00044's AFTER DELETE
	// triggers) — no ghost index entries outliving their text.
	for _, fts := range []string{"messages_fts", "traces_fts"} {
		if n := dictCount(t, s, `SELECT COUNT(*) FROM `+fts); n != 0 {
			t.Fatalf("%s kept %d rows after the dictionary sweep", fts, n)
		}
	}
	// Referenced rows survive: re-ingest the fixture (a fresh run) —
	// the dictionary row is re-seeded and referenced; aged past the
	// window (so ONLY the reference protects it), the sweep keeps it.
	if _, aerr := s.IngestBatch(ctx, model.DefaultOrgID, BatchRequest{
		Project: "proj", ExternalRef: "gc#2", Files: fixtureFiles(t)}); aerr != nil {
		t.Fatalf("re-ingest: %d %s", aerr.Status, aerr.Message)
	}
	if n := dictCount(t, s, `SELECT COUNT(*) FROM messages`); n != 1 {
		t.Fatalf("re-ingest did not re-seed the dictionary: %d rows", n)
	}
	for _, table := range []string{"messages", "traces"} {
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
			`UPDATE `+table+` SET created_at = 0`)); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := s.sweepTextDicts(ctx, 100, 100, time.Now().UnixMilli()); err != nil {
		t.Fatal(err)
	}
	if n := dictCount(t, s, `SELECT COUNT(*) FROM messages`); n != 1 {
		t.Fatalf("REFERENCED dictionary row was swept: %d left — the GC must only take orphans", n)
	}
	if n := dictCount(t, s, `SELECT COUNT(*) FROM traces`); n != 1 {
		t.Fatalf("referenced trace row was swept: %d left", n)
	}
}

// TestTextDictGCBoundedPerPass: the sweep's quota — at most `cap` rows
// per dictionary per pass (chunked DELETE statements, the
// incremental-vacuum shape): a backlog drains over passes, never in
// one unbounded walk.
func TestTextDictGCBoundedPerPass(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()
	// Five orphan message rows aged past any window (no result
	// references — the backlog a post-purge deployment accumulates).
	for i := 0; i < 5; i++ {
		text := fmt.Sprintf("orphan failure text %d", i)
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
			`INSERT INTO messages (hash, text, created_at) VALUES (?, ?, 0) ON CONFLICT (hash) DO NOTHING`),
			db.MessageHash(text), text); err != nil {
			t.Fatal(err)
		}
	}
	msgs, traces, err := s.sweepTextDicts(ctx, 2, 3, time.Now().UnixMilli())
	if err != nil {
		t.Fatal(err)
	}
	if msgs != 3 {
		t.Fatalf("first pass deleted %d messages, want the per-pass cap 3", msgs)
	}
	if traces != 0 {
		t.Fatalf("first pass deleted %d traces, want 0 (table empty)", traces)
	}
	if n := dictCount(t, s, `SELECT COUNT(*) FROM messages`); n != 2 {
		t.Fatalf("after the capped pass %d rows remain, want 2", n)
	}
	msgs, _, err = s.sweepTextDicts(ctx, 2, 3, time.Now().UnixMilli())
	if err != nil {
		t.Fatal(err)
	}
	if msgs != 2 || dictCount(t, s, `SELECT COUNT(*) FROM messages`) != 0 {
		t.Fatalf("second pass deleted %d, %d remain — the backlog must drain across passes",
			msgs, dictCount(t, s, `SELECT COUNT(*) FROM messages`))
	}
}

// TestTextDictGCGraceWindowShieldsYoungRows — the fix round's
// boundary (the sonnet review's must-fix): a YOUNG orphan is never
// swept (the concurrent-ingest window on Postgres — a row an in-flight
// tx may have just re-used via ON CONFLICT DO NOTHING), an OLD orphan
// is; and a shielded young row is reachable, not stuck — the next pass
// after the window elapses takes it.
func TestTextDictGCGraceWindowShieldsYoungRows(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()
	now := time.Now().UnixMilli()
	old := now - textDictGCGrace.Milliseconds() - time.Hour.Milliseconds()
	seed := func(text string, created int64) {
		t.Helper()
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
			`INSERT INTO messages (hash, text, created_at) VALUES (?, ?, ?) ON CONFLICT (hash) DO NOTHING`),
			db.MessageHash(text), text, created); err != nil {
			t.Fatal(err)
		}
	}
	seed("young orphan: a text an in-flight batch may hold", now)
	seed("old orphan: every ref long dead", old)

	// The default pass (cutoff = now − grace): ONLY the old orphan goes.
	msgs, _, err := s.sweepTextDicts(ctx, 100, 100, now-textDictGCGrace.Milliseconds())
	if err != nil {
		t.Fatal(err)
	}
	if msgs != 1 {
		t.Fatalf("grace pass deleted %d rows, want exactly 1 (the old orphan)", msgs)
	}
	if n := dictCount(t, s, `SELECT COUNT(*) FROM messages`); n != 1 {
		t.Fatalf("after the grace pass %d rows remain, want the young orphan", n)
	}
	var young string
	if err := s.db.Read.QueryRowContext(ctx,
		`SELECT text FROM messages`).Scan(&young); err != nil || !strings.Contains(young, "young orphan") {
		t.Fatalf("the survivor is not the young row: %q (%v) — the window must shield AGE, not identity", young, err)
	}

	// The window elapses (cutoff moves past the young row's birth): the
	// shielded row is swept by the next pass — shield ≠ leak.
	if _, _, err := s.sweepTextDicts(ctx, 100, 100, now+time.Hour.Milliseconds()); err != nil {
		t.Fatal(err)
	}
	if n := dictCount(t, s, `SELECT COUNT(*) FROM messages`); n != 0 {
		t.Fatalf("after the window elapsed %d rows remain, want 0 — a young orphan must not be stuck forever", n)
	}
}
