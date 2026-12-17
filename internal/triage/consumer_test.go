package triage

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/testutil/dbtemplate"
)

// Fixture: one migrated database with a project, testRun, case and one
// failed result, plus outbox rows referencing it. The consumer is driven
// manually (initCursor + pollOnce) — deterministic, no loop timing.

type consumerEnv struct {
	d        *db.DB
	svc      *Service
	settings Settings
}

// newConsumerEnv: the database is a copy of the template this binary
// migrated once (internal/testutil/dbtemplate, openspec
// add-db-template-fixture, design 2), opened through db.Open with no
// Migrate: as a fresh migration leaves a file, and the test's own.
func newConsumerEnv(t *testing.T) *consumerEnv {
	t.Helper()
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+dbtemplate.Copy(t, t.TempDir(), "consumer.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	settings := DefaultSettings()
	settings.PollInterval = 10 * time.Millisecond
	svc := NewService(d, settings)
	// THE DRAIN (fix-test-mechanics-batch-8): registered AFTER the close,
	// so it runs BEFORE it (cleanups run last-registered first). Every
	// test that kicks a re-triage lane through this environment — and
	// through the constructors built on it — drains it before the database
	// closes, on a green or a red; a test that never kicked skips the wait.
	t.Cleanup(func() { drainRetriageLanes(t, svc) })
	return &consumerEnv{d: d, svc: svc, settings: settings}
}

// seedResult inserts the data-plane rows one outbox event will reference.
func (e *consumerEnv) seedResult(t *testing.T, resultID, caseID, message string) {
	t.Helper()
	ctx := context.Background()
	now := time.Now().UnixMilli()
	stmts := []struct {
		q  string
		as []any
	}{
		{`INSERT OR IGNORE INTO projects (id, name, created_at) VALUES ('p1', 'p1', ?)`, []any{now}},
		{`INSERT OR IGNORE INTO testruns (id, project_id, created_at) VALUES ('l1', 'p1', ?)`, []any{now}},
		{`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_at)
		  VALUES (?, 'p1', ?, 'history-id', ?, ?, ?)`, []any{caseID, "sk-" + caseID, "Case." + caseID, caseID, now}},
		{`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status,
		  message, trace, created_at) VALUES (abs(random()), ?, 'l1', 'p1', ?, 'r.json', 1, 'failed', ?, ?, ?)`,
			[]any{resultID, caseID, message, "    at Case." + caseID + " (x.ts:1)", now}},
	}
	for _, s := range stmts {
		if _, err := e.d.Write.ExecContext(ctx, s.q, s.as...); err != nil {
			t.Fatalf("seed %q: %v", s.q, err)
		}
	}
}

// seedEvent appends one result.ingested outbox row (ids sort in call order).
func (e *consumerEnv) seedEvent(t *testing.T, id, resultID, caseID, payload string) {
	t.Helper()
	if payload == "" {
		payload = `{"resultId":"` + resultID + `","caseId":"` + caseID + `","status":"failed"}`
	}
	if _, err := e.d.Write.ExecContext(context.Background(),
		`INSERT INTO event_outbox (id, event_type, project_id, testrun_id, actor, payload, created_at)
		 VALUES (?, 'result.ingested', 'p1', 'l1', 'system', ?, ?)`, id, payload, time.Now().UnixMilli()); err != nil {
		t.Fatal(err)
	}
}

func (e *consumerEnv) count(t *testing.T, q string, args ...any) int64 {
	t.Helper()
	var n int64
	if err := e.d.Read.QueryRowContext(context.Background(), e.d.Rebind(q), args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func (e *consumerEnv) cursor(t *testing.T) string {
	t.Helper()
	var cur string
	if err := e.d.Read.QueryRowContext(context.Background(),
		`SELECT last_event_id FROM triage_consumer WHERE id = 1`).Scan(&cur); err != nil {
		t.Fatal(err)
	}
	return cur
}

// Poison payloads are permanent: logged, skipped, cursor advances past
// them — and later events still process.
func TestConsumerPoisonEventSkippedAndAdvancedPast(t *testing.T) {
	e := newConsumerEnv(t)
	e.seedResult(t, "r1", "c1", "boom one")
	e.seedResult(t, "r2", "c2", "boom two")
	e.seedEvent(t, "e1", "rx", "cx", `{not-json`)
	e.seedEvent(t, "e2", "r2", "c2", "")

	c := NewConsumer(e.d, e.svc, e.settings)
	c.initCursor(context.Background())
	if err := c.pollOnce(context.Background()); err != nil {
		t.Fatalf("poison event must not fail the poll: %v", err)
	}
	if got := e.cursor(t); got != "e2" {
		t.Fatalf("cursor: want e2 (poison skipped, good event processed), got %q", got)
	}
	if n := e.count(t, `SELECT COUNT(*) FROM triage_suggestions`); n != 1 {
		t.Fatalf("want exactly the good event's suggestion, got %d", n)
	}
}

// Transient failures (DB/tx begin) hold the cursor short of the event and
// return an error — after recovery the SAME event is reprocessed exactly
// once (no lost event, no double-counted occurrence).
func TestConsumerTransientFailureHoldsCursorAndReprocesses(t *testing.T) {
	e := newConsumerEnv(t)
	e.seedResult(t, "r1", "c1", "boom one")
	e.seedEvent(t, "e1", "r1", "c1", "")

	// Broken write pool: every tx begin fails (a closed *sql.DB errors).
	broken := &db.DB{Read: e.d.Read, Write: brokenPool(t), Dialect: e.d.Dialect}
	c := NewConsumer(broken, e.svc, e.settings)
	c.initCursor(context.Background())
	if err := c.pollOnce(context.Background()); err == nil {
		t.Fatal("transient failure must surface as a poll error (retry with backoff)")
	}
	if got := e.cursor(t); got != "" {
		t.Fatalf("cursor advanced past an unprocessed event: %q", got)
	}
	if n := e.count(t, `SELECT COUNT(*) FROM triage_suggestions`); n != 0 {
		t.Fatalf("nothing may be written by a failed poll, got %d suggestions", n)
	}

	// Recovery: healthy pool, same consumer position → the event is
	// reprocessed and lands exactly once.
	healthy := NewConsumer(e.d, e.svc, e.settings)
	healthy.initCursor(context.Background())
	if err := healthy.pollOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := e.cursor(t); got != "e1" {
		t.Fatalf("cursor after recovery: want e1, got %q", got)
	}
	if n := e.count(t, `SELECT COUNT(*) FROM triage_suggestions`); n != 1 {
		t.Fatalf("want 1 suggestion after reprocessing, got %d", n)
	}
	// Replay (cursor reset by hand, e.g. a pruned-outbox reset) must not
	// double-count: the conditional UPDATE suppresses the same result id.
	if _, err := e.d.Write.ExecContext(context.Background(),
		`UPDATE triage_consumer SET last_event_id = '' WHERE id = 1`); err != nil {
		t.Fatal(err)
	}
	replay := NewConsumer(e.d, e.svc, e.settings)
	replay.initCursor(context.Background())
	if err := replay.pollOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	if n := e.count(t, `SELECT occurrences FROM triage_suggestions`); n != 1 {
		t.Fatalf("replayed event double-counted occurrences: got %d, want 1", n)
	}
}

// brokenPool returns an already-closed pool — calls fail immediately.
func brokenPool(t *testing.T) *sql.DB {
	t.Helper()
	p, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "never.db"))
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Close(); err != nil {
		t.Fatal(err)
	}
	return p
}

// backoff grows exponentially and caps at 30× the base interval.
func TestConsumerBackoffBounded(t *testing.T) {
	base := time.Second
	cases := []struct {
		tries int
		want  time.Duration
	}{
		{0, 2 * base}, // clamped to >=1 shift
		{1, 2 * base},
		{3, 8 * base},
		{5, 30 * base},  // 32× would exceed the cap
		{9, 30 * base},  // cap
		{99, 30 * base}, // cap
	}
	for _, c := range cases {
		if got := backoff(base, c.tries); got != c.want {
			t.Errorf("backoff(base, %d) = %v, want %v", c.tries, got, c.want)
		}
	}
}
