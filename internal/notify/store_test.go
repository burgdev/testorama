package notify

// store_test.go — DB-backed round-trips over a real SQLite database
// (migration 00017): subscription CRUD, the tail cursor, the outbox tail
// filter, and the digest-buffer bucket queries the router flushes from.

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
)

func newStore(t *testing.T) (*Store, *db.DB) {
	t.Helper()
	dir := t.TempDir()
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return NewStore(d), d
}

func mustSub(t *testing.T, audience, eventType, channel, digest string) Subscription {
	t.Helper()
	s := Subscription{Audience: audience, EventType: eventType, Channel: channel,
		Recipient: "ops@example.test", Digest: digest, QuietStart: -1, QuietEnd: -1}
	if err := ValidateSubscription(&s); err != nil {
		t.Fatalf("validate: %v", err)
	}
	return s
}

func insertEvent(t *testing.T, d *db.DB, id, typ, project, run, payload string) {
	t.Helper()
	_, err := d.Write.ExecContext(context.Background(),
		`INSERT INTO event_outbox (id, event_type, project_id, testrun_id, actor, payload, created_at)
		 VALUES (?,?,?,?,?,?,?)`, id, typ, project, run, "system", payload, time.Now().UnixMilli())
	if err != nil {
		t.Fatalf("insert event %s: %v", id, err)
	}
}

func insertRun(t *testing.T, d *db.DB, project, id, lifecycle string) {
	t.Helper()
	if _, err := d.Write.ExecContext(context.Background(),
		`INSERT OR IGNORE INTO projects (id, name, created_at) VALUES (?, ?, ?)`,
		project, project, time.Now().UnixMilli()); err != nil {
		t.Fatalf("insert project %s: %v", project, err)
	}
	if _, err := d.Write.ExecContext(context.Background(),
		`INSERT INTO testruns (id, project_id, lifecycle, created_at) VALUES (?,?,?,?)`,
		id, project, lifecycle, time.Now().UnixMilli()); err != nil {
		t.Fatalf("insert run %s: %v", id, err)
	}
}

func TestStoreSubscriptionCRUD(t *testing.T) {
	ctx := context.Background()
	s, _ := newStore(t)

	created, err := s.Create(ctx, mustSub(t, "user:admin", "testrun.finished", "testorama.email", DigestImmediate))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID == "" || created.CreatedAt == 0 || created.UpdatedAt != created.CreatedAt {
		t.Fatalf("create assigned nothing: %+v", created)
	}

	got, err := s.Get(ctx, created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Audience != "user:admin" || got.EventType != "testrun.finished" || got.Muted {
		t.Fatalf("round-trip: %+v", got)
	}

	got.Recipient = "new@example.test"
	got.Muted = true
	if err := s.Update(ctx, got); err != nil {
		t.Fatalf("update: %v", err)
	}
	again, _ := s.Get(ctx, created.ID)
	if !again.Muted || again.Recipient != "new@example.test" || again.UpdatedAt < again.CreatedAt {
		t.Fatalf("update lost: %+v", again)
	}

	// Audience filter + ordering.
	if _, err := s.Create(ctx, mustSub(t, "group:qa", WildcardEvent, "testorama.email", DigestDaily)); err != nil {
		t.Fatal(err)
	}
	mine, err := s.List(ctx, "user:admin")
	if err != nil || len(mine) != 1 {
		t.Fatalf("list(user:admin) = %v (%v), want 1", mine, err)
	}
	all, err := s.List(ctx, "")
	if err != nil || len(all) != 2 {
		t.Fatalf("list(all) = %d (%v), want 2", len(all), err)
	}
	if all[0].ID > all[1].ID {
		t.Error("list not id-ordered")
	}

	if err := s.Delete(ctx, created.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if err := s.Delete(ctx, created.ID); err == nil {
		t.Error("second delete must answer ErrNoRows")
	}
}

func TestStoreCursorAndTail(t *testing.T) {
	ctx := context.Background()
	s, d := newStore(t)

	cur, err := s.Cursor(ctx)
	if err != nil || cur != "" {
		t.Fatalf("fresh cursor = %q (%v)", cur, err)
	}
	// Only subscribable types surface; unrelated events are invisible.
	insertEvent(t, d, "e1", "result.ingested", "p1", "r1", `{}`)
	insertEvent(t, d, "e2", "testrun.finished", "p1", "r1", `{"verdict":"passed"}`)
	insertEvent(t, d, "e3", "defect.created", "p1", "", `{"defect":"D1"}`)

	events, err := s.Tail(ctx, "", 10)
	if err != nil {
		t.Fatalf("tail: %v", err)
	}
	if len(events) != 2 || events[0].ID != "e2" || events[1].ID != "e3" {
		t.Fatalf("tail = %+v, want e2,e3", events)
	}
	if events[0].Payload["verdict"] != "passed" {
		t.Fatalf("payload not decoded: %+v", events[0].Payload)
	}

	if err := s.SetCursor(ctx, "e2"); err != nil {
		t.Fatalf("set cursor: %v", err)
	}
	rest, err := s.Tail(ctx, "e2", 10)
	if err != nil || len(rest) != 1 || rest[0].ID != "e3" {
		t.Fatalf("tail after cursor = %+v (%v)", rest, err)
	}
	limited, _ := s.Tail(ctx, "", 1)
	if len(limited) != 1 {
		t.Fatalf("limit ignored: %+v", limited)
	}
}

func TestStoreMatching(t *testing.T) {
	ctx := context.Background()
	s, _ := newStore(t)
	for _, spec := range []struct {
		aud, typ, proj string
	}{
		{"user:admin", "testrun.finished", ""},
		{"group:qa", WildcardEvent, ""}, // unscoped wildcard: matches every project
		{"project:p1", "defect.created", "p1"},
	} {
		sub := mustSub(t, spec.aud, spec.typ, "testorama.email", DigestImmediate)
		sub.ProjectID = spec.proj
		if _, err := s.Create(ctx, sub); err != nil {
			t.Fatal(err)
		}
	}
	m, err := s.Matching(ctx, "testrun.finished", "p1")
	if err != nil {
		t.Fatalf("matching: %v", err)
	}
	if len(m) != 2 { // wildcard + unscoped; the defect-only sub is out
		t.Fatalf("matching = %d subs, want 2", len(m))
	}
	m, _ = s.Matching(ctx, "defect.created", "p2")
	if len(m) != 1 { // only the unscoped wildcard
		t.Fatalf("matching p2 = %d, want 1", len(m))
	}
}

func TestStoreDigestBuckets(t *testing.T) {
	ctx := context.Background()
	s, d := newStore(t)
	sub := mustSub(t, "group:qa", WildcardEvent, "testorama.email", DigestPerRun)
	created, err := s.Create(ctx, sub)
	if err != nil {
		t.Fatal(err)
	}

	insertRun(t, d, "p1", "r1", "finished")
	insertRun(t, d, "p1", "r2", "live")
	insertEvent(t, d, "e1", "defect.created", "p1", "r1", `{"defect":"D1"}`)
	insertEvent(t, d, "e2", "defect.created", "p1", "r2", `{"defect":"D2"}`)

	e1 := Event{ID: "e1", Type: "defect.created", ProjectID: "p1", TestRunID: "r1"}
	e2 := Event{ID: "e2", Type: "defect.created", ProjectID: "p1", TestRunID: "r2"}
	if err := s.BufferDigest(ctx, created.ID, DigestPerRun, e1); err != nil {
		t.Fatal(err)
	}
	if err := s.BufferDigest(ctx, created.ID, DigestPerRun, e2); err != nil {
		t.Fatal(err)
	}

	due, err := s.PerRunDueBatches(ctx)
	if err != nil {
		t.Fatalf("due: %v", err)
	}
	if len(due) != 1 || due[0].TestRunID != "r1" || due[0].Count != 1 || due[0].Bucket != DigestPerRun {
		t.Fatalf("due = %+v, want one r1 batch", due)
	}
	if len(due[0].RowIDs) != 1 {
		t.Fatalf("row ids: %+v", due[0].RowIDs)
	}

	// Held + daily buckets group per subscription, not per run.
	hold := Event{ID: "e3", Type: "testrun.finished", ProjectID: "p1", TestRunID: "r1"}
	if err := s.BufferDigest(ctx, created.ID, bucketHeld, hold); err != nil {
		t.Fatal(err)
	}
	held, err := s.HeldBatches(ctx)
	if err != nil || len(held) != 1 || held[0].Count != 1 || held[0].Bucket != bucketHeld {
		t.Fatalf("held = %+v (%v)", held, err)
	}
	if err := s.BufferDigest(ctx, created.ID, DigestDaily, e1); err != nil {
		t.Fatal(err)
	}
	daily, err := s.DailyBatches(ctx)
	if err != nil || len(daily) != 1 || daily[0].Latest.ID != "e1" {
		t.Fatalf("daily = %+v (%v)", daily, err)
	}

	// Delete removes only the flushed rows.
	if err := s.DeleteDigestRows(ctx, due[0].RowIDs); err != nil {
		t.Fatal(err)
	}
	due2, _ := s.PerRunDueBatches(ctx)
	if len(due2) != 0 {
		t.Fatalf("r1 batch not deleted: %+v", due2)
	}
	daily2, _ := s.DailyBatches(ctx)
	if len(daily2) != 1 {
		t.Fatalf("daily batch lost: %+v", daily2)
	}
}

// TestStorePerRunDueRunLessRows pins the due-lane shape: run-less rows
// (the defect set — project-scoped, testrun_id = ”) and rows whose run
// was deleted are DUE immediately — an inner join on finished runs
// would buffer them forever (never delivered, never audited, unbounded
// growth).
func TestStorePerRunDueRunLessRows(t *testing.T) {
	ctx := context.Background()
	s, d := newStore(t)
	sub := mustSub(t, "group:qa", WildcardEvent, "testorama.email", DigestPerRun)
	created, err := s.Create(ctx, sub)
	if err != nil {
		t.Fatal(err)
	}

	// A run-less defect event + one referencing a deleted run.
	insertEvent(t, d, "e1", "defect.created", "p1", "", `{"defect":"D1"}`)
	insertEvent(t, d, "e2", "defect.created", "p1", "gone-run", `{"defect":"D2"}`)
	if err := s.BufferDigest(ctx, created.ID, DigestPerRun,
		Event{ID: "e1", Type: "defect.created", ProjectID: "p1"}); err != nil {
		t.Fatal(err)
	}
	if err := s.BufferDigest(ctx, created.ID, DigestPerRun,
		Event{ID: "e2", Type: "defect.created", ProjectID: "p1", TestRunID: "gone-run"}); err != nil {
		t.Fatal(err)
	}
	// A LIVE run's row stays buffered — not due.
	insertRun(t, d, "p1", "r-live", "live")
	if err := s.BufferDigest(ctx, created.ID, DigestPerRun,
		Event{ID: "e3", Type: "testrun.finished", ProjectID: "p1", TestRunID: "r-live"}); err != nil {
		t.Fatal(err)
	}

	due, err := s.PerRunDueBatches(ctx)
	if err != nil {
		t.Fatalf("due: %v", err)
	}
	// Run-less rows fold into ONE subscription bucket ("" run); the
	// orphaned-run row flushes as its own batch (its run key is gone,
	// but grouping keeps it separate — one delivery each); the live
	// run's row is absent.
	if len(due) != 2 {
		t.Fatalf("due = %+v, want a run-less batch + an orphaned-run batch", due)
	}
	byRun := map[string]DigestBatch{}
	for _, b := range due {
		byRun[b.TestRunID] = b
	}
	if b := byRun[""]; b.Count != 1 || b.Latest.ID != "e1" {
		t.Fatalf("run-less batch: %+v", b)
	}
	if b := byRun["gone-run"]; b.Count != 1 || b.Latest.ID != "e2" {
		t.Fatalf("orphaned-run batch: %+v", b)
	}
	for _, b := range due {
		if err := s.DeleteDigestRows(ctx, b.RowIDs); err != nil {
			t.Fatal(err)
		}
	}
	rest, _ := s.PerRunDueBatches(ctx)
	if len(rest) != 0 {
		t.Fatalf("live-run row must stay buffered: %+v", rest)
	}
}

// TestStoreBufferDigestIdempotent pins the replay contract: buffering
// the same event for the same subscription + bucket twice (a held-cursor
// replay after partial fan-out) leaves ONE row — batch counts stay
// honest, no duplicated content.
func TestStoreBufferDigestIdempotent(t *testing.T) {
	ctx := context.Background()
	s, _ := newStore(t)
	sub := mustSub(t, "group:qa", WildcardEvent, "testorama.email", DigestDaily)
	created, err := s.Create(ctx, sub)
	if err != nil {
		t.Fatal(err)
	}
	e := Event{ID: "e1", Type: "defect.created", ProjectID: "p1", Payload: map[string]any{"defect": "D1"}}
	for i := 0; i < 3; i++ { // create + two replays
		if err := s.BufferDigest(ctx, created.ID, DigestDaily, e); err != nil {
			t.Fatalf("buffer attempt %d: %v", i, err)
		}
	}
	daily, err := s.DailyBatches(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(daily) != 1 || daily[0].Count != 1 {
		t.Fatalf("replay re-buffered: %+v", daily)
	}
	// The same event in a DIFFERENT bucket (a quiet-hours hold, say) is
	// a distinct row: the key is (subscription, event, bucket).
	if err := s.BufferDigest(ctx, created.ID, bucketHeld, e); err != nil {
		t.Fatal(err)
	}
	held, _ := s.HeldBatches(ctx)
	if len(held) != 1 || held[0].Count != 1 {
		t.Fatalf("held bucket: %+v", held)
	}
	daily, _ = s.DailyBatches(ctx)
	if len(daily) != 1 || daily[0].Count != 1 {
		t.Fatalf("daily bucket changed: %+v", daily)
	}
}

// TestStoreDailyDueDayBoundary pins the daily flush gate: only buckets
// holding a row older than the day start are due, and the due set folds
// across runs into one batch per subscription.
func TestStoreDailyDueDayBoundary(t *testing.T) {
	ctx := context.Background()
	s, d := newStore(t)
	s.now = func() int64 { return time.Date(2025, 6, 5, 14, 0, 0, 0, time.UTC).UnixMilli() }
	sub := mustSub(t, "group:qa", WildcardEvent, "testorama.email", DigestDaily)
	created, err := s.Create(ctx, sub)
	if err != nil {
		t.Fatal(err)
	}
	insertRun(t, d, "p1", "r1", "finished")
	insertRun(t, d, "p1", "r2", "finished")
	for _, e := range []Event{
		{ID: "e1", Type: "testrun.finished", ProjectID: "p1", TestRunID: "r1"},
		{ID: "e2", Type: "testrun.finished", ProjectID: "p1", TestRunID: "r2"},
	} {
		if err := s.BufferDigest(ctx, created.ID, DigestDaily, e); err != nil {
			t.Fatal(err)
		}
	}
	sameDayStart := time.Date(2025, 6, 5, 0, 0, 0, 0, time.UTC).UnixMilli()
	if due, err := s.DailyDueBatches(ctx, sameDayStart); err != nil || len(due) != 0 {
		t.Fatalf("same-day due = %+v (%v), want none (rows landed today)", due, err)
	}
	nextDayStart := time.Date(2025, 6, 6, 0, 0, 0, 0, time.UTC).UnixMilli()
	due, err := s.DailyDueBatches(ctx, nextDayStart)
	if err != nil {
		t.Fatal(err)
	}
	if len(due) != 1 || due[0].Count != 2 || due[0].TestRunID != "" {
		t.Fatalf("next-day due = %+v, want one 2-event batch across runs", due)
	}
	// DailyBatches (the unfiltered view) still sees everything.
	all, _ := s.DailyBatches(ctx)
	if len(all) != 1 || all[0].Count != 2 {
		t.Fatalf("all daily = %+v", all)
	}
}
