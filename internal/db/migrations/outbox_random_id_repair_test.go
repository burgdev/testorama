// outbox_random_id_repair_test.go — the 00061 repair gate (openspec
// fix-outbox-random-id-strand, section 5, P7; the 00039 backfill gate's
// shape): the pre-repair world is seeded directly at schema 60 — a
// far-above random id, a band id inside the band the constant '02' would
// miss, two genuine time-ordered rows, a genuine-shaped row an hour old
// whose created_at is that instant in SECONDS (the guard keeps it), a
// 00-prefixed and an 01-prefixed low random row, the notify cursor at the
// far-random id, the triage and tracker cursors at sequencer-minted
// values — then 00061 ALONE is applied; no clock is read anywhere
// and the repair is asserted on the stored rows: both high random rows are
// gone, the genuine and the low rows stay, the notify cursor is the newest
// genuine id with its updated_at untouched, the triage and tracker cursors
// are untouched; a later genuine subscribable row is routed by a fresh
// routing pass and streamed by a live manager booted after the repair; a
// seed of the high rows alone leaves the cursor empty, and with the low
// rows present it is the newest of them.
//
// Stated, not repaired (D3, returned to fix-live-stream-resume-reset): a
// stream open across the repair, its last event id a removed random one,
// receives nothing after it reconnects either — both clients re-send that
// id on every reconnect — until a reload opens a fresh stream without it:
// CheckResumeWindow compares with MIN(id), the removed id is not below it,
// Replay finds nothing above it, and the live loop drops every frame at or
// below the subscriber's position.
//
// SQLite always runs; the same gate runs against a disposable Postgres
// when docker is usable (the orgs_stamp parity pattern: the repair is one
// pair of statements per dialect, proven on both).
package migrations_test

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/pressly/goose/v3"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ids"
	"github.com/burgdev/testorama/internal/live"
	"github.com/burgdev/testorama/internal/notify"
)

// outboxRepairVersion is 00061_outbox_random_id_repair's goose version —
// the boundary this gate pins (seed at 60, apply exactly this one).
const outboxRepairVersion = 61

// repairStamp: the fixed updated_at the seeded cursors carry, so "left
// untouched" is checkable byte for byte.
const repairStamp = int64(1_700_000_000_000)

// hex48 renders a millisecond as the twelve lower-case hex digits of a
// time-ordered id's prefix (the ids package's event-id format).
func hex48(ms int64) string { return fmt.Sprintf("%012x", ms) }

// repairSeed: the pre-repair cast. The band id is deterministic: its
// prefix is 2039-07-19, above every id mintable until then and below '02'.
type repairSeed struct {
	farRandom     string
	band          string
	genuineNow    string
	olderGenuine  string
	secondsRow    string // genuine-shaped, an hour old — its created_at is that instant in SECONDS
	secondsStamp  int64
	low00         string
	low01         string
	triageCursor  string
	trackerCursor string
}

func newRepairSeed() repairSeed {
	now := time.Now().UnixMilli()
	seq := ids.NewEventSequencer()
	return repairSeed{
		farRandom:     "fe24c0aff18a8ec70eb842f68a8554a4",
		band:          "01ff" + "0000000000000000000000000001",
		genuineNow:    ids.NewEvent(),
		olderGenuine:  hex48(now-3_600_000) + strings.Repeat("ab", 10),
		secondsRow:    hex48(now-3_600_000) + strings.Repeat("cd", 10),
		secondsStamp:  (now - 3_600_000) / 1000,
		low00:         "00fabcfedcba9876543210fedcba9876",
		low01:         "010a" + "0000000000000000000000000001",
		triageCursor:  seq.Next(),
		trackerCursor: seq.Next(),
	}
}

func insertOutboxRow(t *testing.T, d *db.DB, id, eventType, project string) {
	t.Helper()
	if _, err := d.Write.ExecContext(context.Background(), d.Rebind(
		`INSERT INTO event_outbox (id, event_type, project_id, testrun_id, actor, payload, created_at)
		 VALUES (?, ?, ?, '', 'system', '{}', ?)`), id, eventType, project, time.Now().UnixMilli()); err != nil {
		t.Fatalf("insert outbox row %s: %v", id, err)
	}
}

func insertOutboxRowAt(t *testing.T, d *db.DB, id, eventType, project string, createdAt int64) {
	t.Helper()
	if _, err := d.Write.ExecContext(context.Background(), d.Rebind(
		`INSERT INTO event_outbox (id, event_type, project_id, testrun_id, actor, payload, created_at)
		 VALUES (?, ?, ?, '', 'system', '{}', ?)`), id, eventType, project, createdAt); err != nil {
		t.Fatalf("insert outbox row %s: %v", id, err)
	}
}

func outboxHas(t *testing.T, d *db.DB, id string) bool {
	t.Helper()
	var n int
	if err := d.Read.QueryRowContext(context.Background(), d.Rebind(
		`SELECT COUNT(*) FROM event_outbox WHERE id = ?`), id).Scan(&n); err != nil {
		t.Fatalf("probe outbox row %s: %v", id, err)
	}
	return n == 1
}

// consumerCursor reads a singleton consumer's (last_event_id, updated_at).
func consumerCursor(t *testing.T, d *db.DB, table string) (string, int64) {
	t.Helper()
	var last string
	var updated int64
	if err := d.Read.QueryRowContext(context.Background(), d.Rebind(
		`SELECT last_event_id, updated_at FROM `+table+` WHERE id = 1`)).Scan(&last, &updated); err != nil {
		t.Fatalf("read %s cursor: %v", table, err)
	}
	return last, updated
}

func setConsumerCursor(t *testing.T, d *db.DB, table, last string) {
	t.Helper()
	if _, err := d.Write.ExecContext(context.Background(), d.Rebind(
		`UPDATE `+table+` SET last_event_id = ?, updated_at = ? WHERE id = 1`), last, repairStamp); err != nil {
		t.Fatalf("set %s cursor: %v", table, err)
	}
}

// acceptAll: a channel that accepts every delivery (the routing leg needs
// an outcome, not a transport).
type acceptAll struct{}

func (acceptAll) Deliver(context.Context, string, notify.Delivery) (notify.Ack, error) {
	return notify.Ack{Accepted: true}, nil
}

// auditLog records (action, eventId) pairs the router audits.
type auditLog struct {
	mu    sync.Mutex
	pairs []string
}

func (a *auditLog) record(_ context.Context, _, action, _ string, _, after any) {
	if m, ok := after.(map[string]any); ok {
		if ev, _ := m["eventId"].(string); ev != "" {
			a.mu.Lock()
			a.pairs = append(a.pairs, action+" "+ev)
			a.mu.Unlock()
		}
	}
}

func (a *auditLog) count(action, eventID string) int {
	a.mu.Lock()
	defer a.mu.Unlock()
	n := 0
	for _, p := range a.pairs {
		if p == action+" "+eventID {
			n++
		}
	}
	return n
}

func runOutboxRandomIdRepair(t *testing.T, d *db.DB, dialect goose.Dialect) {
	t.Helper()
	ctx := context.Background()
	// The dialect-aware accessor: the split twins of one version would
	// collide as duplicates on a single-dialect provider.
	mfs, err := db.MigrationsFS(d.Dialect)
	if err != nil {
		t.Fatal(err)
	}
	provider, err := goose.NewProvider(dialect, d.Write, mfs)
	if err != nil {
		t.Fatalf("goose provider: %v", err)
	}
	// Schema 60: the world BEFORE the repair.
	if _, err := provider.UpTo(ctx, outboxRepairVersion-1); err != nil {
		t.Fatalf("up to %d (pre-00061): %v", outboxRepairVersion-1, err)
	}

	s := newRepairSeed()
	insertOutboxRow(t, d, s.farRandom, "testrun.pinned", "p1")
	insertOutboxRow(t, d, s.band, "testrun.pinned", "p1")
	insertOutboxRow(t, d, s.genuineNow, "defect.created", "p1")
	insertOutboxRow(t, d, s.olderGenuine, "defect.created", "p1")
	insertOutboxRowAt(t, d, s.secondsRow, "defect.created", "p1", s.secondsStamp)
	insertOutboxRow(t, d, s.low00, "testrun.pinned", "p1")
	insertOutboxRow(t, d, s.low01, "testrun.pinned", "p1")
	setConsumerCursor(t, d, "notify_consumer", s.farRandom)
	setConsumerCursor(t, d, "triage_consumer", s.triageCursor)
	setConsumerCursor(t, d, "tracker_consumer", s.trackerCursor)

	// 00061 runs — and ONLY 00061 (later files cannot mask this one).
	if _, err := provider.UpTo(ctx, outboxRepairVersion); err != nil {
		t.Fatalf("up to %d (00061): %v", outboxRepairVersion, err)
	}

	// The rows: both high random rows gone; the genuine and low rows kept.
	for _, gone := range []string{s.farRandom, s.band} {
		if outboxHas(t, d, gone) {
			t.Errorf("00061 repair: the random row %s survived (its id sorts at or above a day above its own created_at)", gone)
		}
	}
	for _, kept := range []string{s.genuineNow, s.olderGenuine, s.secondsRow, s.low00, s.low01} {
		if !outboxHas(t, d, kept) {
			t.Errorf("00061 repair: the row %s was removed (it sorts below its own bound, or the guard let a seconds stamp through)", kept)
		}
	}
	// The cursors: notify = the newest remaining row, updated_at untouched;
	// triage and tracker untouched.
	if last, updated := consumerCursor(t, d, "notify_consumer"); last != s.genuineNow || updated != repairStamp {
		t.Errorf("00061 repair: notify cursor = (%q, %d), want (%q, %d)", last, updated, s.genuineNow, repairStamp)
	}
	if last, updated := consumerCursor(t, d, "triage_consumer"); last != s.triageCursor || updated != repairStamp {
		t.Errorf("00061 repair: the triage cursor moved: (%q, %d), want (%q, %d)", last, updated, s.triageCursor, repairStamp)
	}
	if last, updated := consumerCursor(t, d, "tracker_consumer"); last != s.trackerCursor || updated != repairStamp {
		t.Errorf("00061 repair: the tracker cursor moved: (%q, %d), want (%q, %d)", last, updated, s.trackerCursor, repairStamp)
	}

	// A live manager booted AFTER the repair waters at the newest genuine
	// id (not at a removed one), so the next event streams.
	m := live.New(d, live.Options{PollInterval: time.Millisecond}) // its own ticker drives the tail; no sleep here
	sub := m.Subscribe([]string{"*"}, "")
	mctx, cancel := context.WithCancel(ctx)
	defer cancel()
	m.Start(mctx)
	defer m.Unsubscribe(sub)
	if hw := m.MaxID(); hw != s.genuineNow {
		t.Fatalf("00061 repair: the live manager booted at %q, want the newest genuine id %q", hw, s.genuineNow)
	}

	// The later genuine subscribable event: routed by a fresh pass, streamed
	// by the booted manager.
	store := notify.NewStore(d)
	if _, err := store.Create(ctx, notify.Subscription{Audience: "user:admin", EventType: "defect.created",
		Channel: "testorama.email", Recipient: "ops@example.test", Digest: notify.DigestImmediate,
		QuietStart: -1, QuietEnd: -1}); err != nil {
		t.Fatalf("subscription: %v", err)
	}
	audits := &auditLog{}
	router := notify.NewRouter(store, acceptAll{}, audits.record, notify.RouterOptions{})
	later := ids.NewEvent()
	insertOutboxRow(t, d, later, "defect.created", "p1")
	if err := router.Pass(ctx); err != nil {
		t.Fatalf("the routing pass after the repair: %v", err)
	}
	if n := audits.count(notify.AuditSent, later); n != 1 {
		t.Errorf("00061 repair: the later event %s was routed %d times, want exactly once (the cursor was the poison)", later, n)
	}
	deadline := time.NewTimer(5 * time.Second)
	defer deadline.Stop()
streamed:
	for {
		select {
		case f := <-sub.Frames():
			if f.ID == later {
				break streamed
			}
		case <-deadline.C:
			t.Fatalf("00061 repair: the later event %s was never streamed (the manager's cursor %q)", later, m.MaxID())
		}
	}
	cancel()
	m.Unsubscribe(sub)
	dup := 0
	for {
		select {
		case f := <-sub.Frames():
			if f.ID == later {
				dup++
			}
			continue
		default:
		}
		break
	}
	if dup != 0 {
		t.Errorf("00061 repair: the later event streamed %d more times after the first", dup)
	}

	// The empty-cursor seeds, over the no-op Down: the high rows alone leave
	// the cursor empty; with the low rows present it is the newest of them.
	if _, err := provider.DownTo(ctx, outboxRepairVersion-1); err != nil {
		t.Fatalf("down to %d over the no-op Down: %v", outboxRepairVersion-1, err)
	}
	for _, tc := range []struct {
		name string
		lows []string
		want string
		kept int
	}{
		{"the high rows alone", nil, "", 0},
		{"the high rows with the low rows", []string{s.low00, s.low01}, s.low01, 2},
	} {
		if _, err := d.Write.ExecContext(ctx, `DELETE FROM event_outbox`); err != nil {
			t.Fatalf("%s: clear the outbox: %v", tc.name, err)
		}
		far2 := "fe" + strings.Repeat("cd", 15)
		insertOutboxRow(t, d, far2, "testrun.pinned", "p1")
		insertOutboxRow(t, d, s.band, "testrun.pinned", "p1")
		for _, low := range tc.lows {
			insertOutboxRow(t, d, low, "testrun.pinned", "p1")
		}
		setConsumerCursor(t, d, "notify_consumer", far2)
		if _, err := provider.UpTo(ctx, outboxRepairVersion); err != nil {
			t.Fatalf("%s: up to %d: %v", tc.name, outboxRepairVersion, err)
		}
		var rows int
		if err := d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM event_outbox`).Scan(&rows); err != nil {
			t.Fatalf("%s: count the outbox: %v", tc.name, err)
		}
		if rows != tc.kept {
			t.Errorf("00061 repair, %s: %d rows remain, want %d", tc.name, rows, tc.kept)
		}
		if last, updated := consumerCursor(t, d, "notify_consumer"); last != tc.want || updated != repairStamp {
			t.Errorf("00061 repair, %s: notify cursor = (%q, %d), want (%q, %d)", tc.name, last, updated, tc.want, repairStamp)
		}
		if _, err := provider.DownTo(ctx, outboxRepairVersion-1); err != nil {
			t.Fatalf("%s: down to %d: %v", tc.name, outboxRepairVersion-1, err)
		}
	}

	// The SECOND seed — the same cast plus a genuine row whose id prefix
	// and created_at are BOTH now + 2 days (a clock wrote it ahead): no
	// clock is read, so it survives; kept, it is the newest remaining id,
	// and the cursor and a manager booted after the repair come to rest at
	// it. A later event minted at the true time sorts below that position
	// and is not carried until the clock passes it — the price of never
	// removing a genuine row (stated here; no assertion).
	if _, err := d.Write.ExecContext(ctx, `DELETE FROM event_outbox`); err != nil {
		t.Fatalf("second seed: clear the outbox: %v", err)
	}
	aheadMs := time.Now().UnixMilli() + 2*86_400_000
	ahead := hex48(aheadMs) + strings.Repeat("ef", 10)
	insertOutboxRow(t, d, s.farRandom, "testrun.pinned", "p1")
	insertOutboxRow(t, d, s.band, "testrun.pinned", "p1")
	insertOutboxRow(t, d, s.genuineNow, "defect.created", "p1")
	insertOutboxRow(t, d, s.olderGenuine, "defect.created", "p1")
	insertOutboxRowAt(t, d, s.secondsRow, "defect.created", "p1", s.secondsStamp)
	insertOutboxRow(t, d, s.low00, "testrun.pinned", "p1")
	insertOutboxRow(t, d, s.low01, "testrun.pinned", "p1")
	insertOutboxRowAt(t, d, ahead, "defect.created", "p1", aheadMs)
	setConsumerCursor(t, d, "notify_consumer", s.farRandom)
	if _, err := provider.UpTo(ctx, outboxRepairVersion); err != nil {
		t.Fatalf("second seed: up to %d: %v", outboxRepairVersion, err)
	}
	for _, gone := range []string{s.farRandom, s.band} {
		if outboxHas(t, d, gone) {
			t.Errorf("00061 repair, second seed: the random row %s survived", gone)
		}
	}
	for _, kept := range []string{ahead, s.genuineNow, s.olderGenuine, s.secondsRow, s.low00, s.low01} {
		if !outboxHas(t, d, kept) {
			t.Errorf("00061 repair, second seed: the row %s was removed (a genuine row is never removed, whatever any clock says)", kept)
		}
	}
	if last, updated := consumerCursor(t, d, "notify_consumer"); last != ahead || updated != repairStamp {
		t.Errorf("00061 repair, second seed: notify cursor = (%q, %d), want (%q, %d)", last, updated, ahead, repairStamp)
	}
	m2 := live.New(d, live.Options{PollInterval: time.Millisecond})
	sub2 := m2.Subscribe([]string{"*"}, "")
	m2ctx, cancel2 := context.WithCancel(ctx)
	m2.Start(m2ctx)
	if hw := m2.MaxID(); hw != ahead {
		t.Errorf("00061 repair, second seed: a live manager booted after the repair rests at %q, want the row two days ahead %q", hw, ahead)
	}
	cancel2()
	m2.Unsubscribe(sub2)

	// The THIRD seed — a HEALTHY TRAILING position: the first seed's cast
	// with the notify cursor at the older genuine row (strictly between the
	// oldest and the newest retained row), the row minted now pending above
	// it — the normal state at every boot. The repair must leave that cursor
	// alone (statement (b) fires only above the newest remaining id) and the
	// pending row must still be routed: with that condition dropped, every
	// healthy trailing cursor is reset where the repair runs (once per
	// database) and the pending event skipped (M-R7). The stream's own
	// resume carries the pending row to a client resuming from the trailing
	// position; a manager booted after the repair waters at the newest
	// retained row and carries the next row.
	if _, err := provider.DownTo(ctx, outboxRepairVersion-1); err != nil {
		t.Fatalf("third seed: down to %d: %v", outboxRepairVersion-1, err)
	}
	if _, err := d.Write.ExecContext(ctx, `DELETE FROM event_outbox`); err != nil {
		t.Fatalf("third seed: clear the outbox: %v", err)
	}
	insertOutboxRow(t, d, s.farRandom, "testrun.pinned", "p1")
	insertOutboxRow(t, d, s.band, "testrun.pinned", "p1")
	insertOutboxRow(t, d, s.olderGenuine, "defect.created", "p1")
	insertOutboxRow(t, d, s.genuineNow, "defect.created", "p1")
	insertOutboxRowAt(t, d, s.secondsRow, "defect.created", "p1", s.secondsStamp)
	insertOutboxRow(t, d, s.low00, "testrun.pinned", "p1")
	insertOutboxRow(t, d, s.low01, "testrun.pinned", "p1")
	setConsumerCursor(t, d, "notify_consumer", s.olderGenuine) // the trailing position
	if _, err := provider.UpTo(ctx, outboxRepairVersion); err != nil {
		t.Fatalf("third seed: up to %d: %v", outboxRepairVersion, err)
	}
	for _, gone := range []string{s.farRandom, s.band} {
		if outboxHas(t, d, gone) {
			t.Errorf("00061 repair, third seed: the random row %s survived", gone)
		}
	}
	if last, updated := consumerCursor(t, d, "notify_consumer"); last != s.olderGenuine || updated != repairStamp {
		t.Errorf("00061 repair, third seed: a healthy trailing cursor = (%q, %d), want it UNCHANGED (%q, %d) — the repair is not a cursor reset", last, updated, s.olderGenuine, repairStamp)
	}
	// The stream's resume from the trailing position carries the pending row.
	m3 := live.New(d, live.Options{PollInterval: time.Millisecond})
	sub3 := m3.Subscribe([]string{"*"}, s.olderGenuine)
	defer m3.Unsubscribe(sub3)
	replayed, err := m3.Replay(ctx, sub3, s.olderGenuine)
	if err != nil {
		t.Fatalf("third seed: the replay from the trailing position: %v", err)
	}
	pendingReplayed := 0
	for _, f := range replayed {
		if f.ID == s.genuineNow {
			pendingReplayed++
		}
	}
	if pendingReplayed != 1 {
		t.Errorf("00061 repair, third seed: the pending row %s replayed %d times from the trailing position, want exactly once", s.genuineNow, pendingReplayed)
	}
	m3ctx, cancel3 := context.WithCancel(ctx)
	defer cancel3()
	m3.Start(m3ctx)
	if hw := m3.MaxID(); hw != s.genuineNow {
		t.Fatalf("00061 repair, third seed: a live manager booted after the repair rests at %q, want the newest retained row %q", hw, s.genuineNow)
	}
	// A fresh pass routes the pending row above the trailing position exactly
	// once — it is not skipped — and the next row exactly once, streamed.
	audits3 := &auditLog{}
	router3 := notify.NewRouter(notify.NewStore(d), acceptAll{}, audits3.record, notify.RouterOptions{})
	if err := router3.Pass(ctx); err != nil {
		t.Fatalf("third seed: the routing pass after the repair: %v", err)
	}
	if n := audits3.count(notify.AuditSent, s.genuineNow); n != 1 {
		t.Errorf("00061 repair, third seed: the pending row %s routed %d times, want exactly once (a trailing cursor must not skip it)", s.genuineNow, n)
	}
	later3 := ids.NewEvent()
	insertOutboxRow(t, d, later3, "defect.created", "p1")
	if err := router3.Pass(ctx); err != nil {
		t.Fatalf("third seed: the routing pass over the next row: %v", err)
	}
	if n := audits3.count(notify.AuditSent, later3); n != 1 {
		t.Errorf("00061 repair, third seed: the next row %s routed %d times, want exactly once", later3, n)
	}
	deadline3 := time.NewTimer(5 * time.Second)
	defer deadline3.Stop()
streamed3:
	for {
		select {
		case f := <-sub3.Frames():
			if f.ID == later3 {
				break streamed3
			}
		case <-deadline3.C:
			t.Fatalf("00061 repair, third seed: the next row %s was never streamed (the manager's cursor %q)", later3, m3.MaxID())
		}
	}
	cancel3()
	m3.Unsubscribe(sub3)
}

// TestMigrationOutboxRandomIdRepairSQLite runs the 00061 repair gate on
// the default dialect (always).
func TestMigrationOutboxRandomIdRepairSQLite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "t.sqlite3")
	d, err := db.Open(context.Background(), "sqlite://"+path)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	runOutboxRandomIdRepair(t, d, goose.DialectSQLite3)
}

// TestMigrationOutboxRandomIdRepairPostgres runs the SAME gate against a
// disposable Postgres — the repair is one pair of statements per dialect
// and must hold on both. Skips when docker is unavailable.
func TestMigrationOutboxRandomIdRepairPostgres(t *testing.T) {
	ctx := context.Background()
	c, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase("testorama"),
		postgres.WithUsername("testorama"),
		postgres.WithPassword("testorama"),
	)
	if err != nil {
		t.Skipf("docker/Postgres unavailable — Postgres repair gate skipped (SQLite suite covers the repair): %v", err)
	}
	t.Cleanup(func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = c.Terminate(shutdownCtx)
	})
	dsn, err := c.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	d, err := db.Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	runOutboxRandomIdRepair(t, d, goose.DialectPostgres)
}
