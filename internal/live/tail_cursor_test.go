package live

// tail_cursor_test.go — the tailer-cursor waste fix (fable tier-3 note,
// fix-ledger-go item 3): a poll whose scan returns ONLY filtered rows
// (result.ingested / hidden-run frames) must still advance the cursor
// past them. Before the fix the cursor moved only on broadcast rows, so
// a standing 50k-row filtered burst was RE-SCANNED by every 200ms tick
// until some visible row landed past it — the tail's steady-state cost
// scaled with the burst, forever. The scan-exhaustion rule: a batch
// that did not fill the LIMIT has walked the whole table IN ONE
// STATEMENT SNAPSHOT, so every row past the last visible one was
// examined and filtered — safe (and the point) to skip forever.
//
// The benchmark is the micro-probe: ns/op of one tail() over a
// standing filtered burst. Before: full 50k-row scan every poll (the
// cursor never moves). After: the first poll advances past the burst,
// subsequent polls scan nothing.
import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

// bootTailDB opens one migrated SQLite with the live-plane base rows.
func bootTailDB(t *testing.T) *db.DB {
	t.Helper()
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if _, err := d.Write.ExecContext(ctx,
		`INSERT INTO orgs (id, slug, created_at) VALUES ('org_x', 'org-x', ?)`,
		time.Now().UnixMilli()); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write.ExecContext(ctx,
		`INSERT INTO projects (id, name, created_at) VALUES ('acme', 'acme', ?)`,
		time.Now().UnixMilli()); err != nil {
		t.Fatal(err)
	}
	return d
}

// padNum zero-pads i to 8 digits so lexical id order == insertion order
// (the outbox contract, like commitBatch's sequencer).
func padNum(i int) string {
	s := strings.Repeat("0", 8-len(itoa(i))) + itoa(i)
	return s
}

// seedTailBurst inserts `n` result.ingested rows (the filtered class)
// with ids past `first`, and returns the last inserted id.
func seedTailBurst(t *testing.T, d *db.DB, first string, n int) string {
	t.Helper()
	ctx := context.Background()
	tx, err := d.Write.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	stmt, err := tx.PrepareContext(ctx, d.Rebind(
		`INSERT INTO event_outbox (id, org_id, event_type, project_id, testrun_id, actor, payload, created_at)
		 VALUES (?, 'org_x', 'result.ingested', 'acme', 'r1', 'system', '{}', ?)`))
	if err != nil {
		t.Fatalf("prepare: %v", err)
	}
	defer func() { _ = stmt.Close() }()
	last := first
	for i := 0; i < n; i++ {
		id := "evt_b" + padNum(i)
		if _, err := stmt.ExecContext(ctx, id, time.Now().UnixMilli()); err != nil {
			t.Fatalf("insert burst row %d: %v", i, err)
		}
		last = id
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit: %v", err)
	}
	return last
}

func insTailRow(t *testing.T, d *db.DB, id, typ string) {
	t.Helper()
	if _, err := d.Write.ExecContext(context.Background(), d.Rebind(
		`INSERT INTO event_outbox (id, org_id, event_type, project_id, testrun_id, actor, payload, created_at)
		 VALUES (?, 'org_x', ?, 'acme', 'r1', 'system', '{}', ?)`),
		id, typ, time.Now().UnixMilli()); err != nil {
		t.Fatal(err)
	}
}

// TestTailCursorAdvancesPastFilteredRows (RED on the unfixed tail): a
// poll whose scan sees only filtered rows must move the high-water mark
// past them — and the skip must be LOSSLESS for later visible rows.
func TestTailCursorAdvancesPastFilteredRows(t *testing.T) {
	d := bootTailDB(t)
	ctx := context.Background()

	m := New(d, Options{PollInterval: time.Hour}) // polls driven by hand
	sub := m.Subscribe([]string{"project.acme"}, "")
	defer m.Unsubscribe(sub)
	m.initCursor(ctx) // production boot: cursor at the current max

	// The burst lands AFTER boot: one summary frame, then a 5,000-row
	// result.ingested span, then (a tick later) a visible row past it.
	insTailRow(t, d, "evt_a0000001", "batch.ingested")
	last := seedTailBurst(t, d, "evt_a0000001", 5000)

	if err := m.pollOnce(ctx); err != nil {
		t.Fatalf("pollOnce over the burst: %v", err)
	}
	if hw := m.highWater(); hw < last {
		t.Fatalf("cursor %q did not advance past the %d filtered rows (last burst id %q) — every poll re-scans the burst", hw, 5000, last)
	}

	// LOSSLESS: a visible row past the skipped span still broadcasts,
	// exactly once, on the next poll.
	insTailRow(t, d, "evt_c0000001", "testrun.finished")
	if err := m.pollOnce(ctx); err != nil {
		t.Fatalf("pollOnce past the burst: %v", err)
	}
	drain := func() []Frame {
		var out []Frame
		for {
			select {
			case f := <-sub.Frames():
				out = append(out, f)
			default:
				return out
			}
		}
	}
	m.Unsubscribe(sub)
	all := drain()
	var finished int
	for _, f := range all {
		if f.Event == "testrun.finished" {
			finished++
		}
		if f.Event == "result.ingested" {
			t.Fatal("a result.ingested frame rode the wire — the coalescing law broke")
		}
	}
	if finished != 1 {
		t.Fatalf("visible row past the skipped span broadcast %d times, want exactly 1 (frames: %d)", finished, len(all))
	}
}

// TestTailCursorAdvancesPastFilteredRowsPostgres: the cursor-exhaustion
// fix rides a CTE + UNION ALL sentinel — the shape must EXECUTE on
// Postgres too (the conformance law: both dialects, both lanes). Skips
// loudly when docker is unavailable (finisher_postgres_test pattern).
func TestTailCursorAdvancesPastFilteredRowsPostgres(t *testing.T) {
	ctx := context.Background()
	c, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase("testorama"),
		postgres.WithUsername("testorama"),
		postgres.WithPassword("testorama"),
	)
	if err != nil {
		t.Skipf("docker/Postgres unavailable — tail-cursor PG spec skipped (the SQLite lane pins the semantics): %v", err)
	}
	t.Cleanup(func() {
		sctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = c.Terminate(sctx)
	})
	dsn, cerr := c.ConnectionString(ctx, "sslmode=disable")
	if cerr != nil {
		t.Fatalf("connection string: %v", cerr)
	}
	d, derr := db.Open(ctx, dsn)
	if derr != nil {
		t.Fatalf("open postgres: %v", derr)
	}
	t.Cleanup(func() { _ = d.Close() })
	if derr := d.Migrate(ctx); derr != nil {
		t.Fatalf("migrate postgres: %v", derr)
	}
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`INSERT INTO orgs (id, slug, created_at) VALUES ('org_x', 'org-x', ?)`),
		time.Now().UnixMilli()); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`INSERT INTO projects (id, name, created_at) VALUES ('acme', 'acme', ?)`),
		time.Now().UnixMilli()); err != nil {
		t.Fatal(err)
	}

	m := New(d, Options{PollInterval: time.Hour})
	sub := m.Subscribe([]string{"project.acme"}, "")
	defer m.Unsubscribe(sub)
	m.initCursor(ctx)

	insTailRow(t, d, "evt_a0000001", "batch.ingested")
	last := seedTailBurst(t, d, "evt_a0000001", 2000)
	if err := m.pollOnce(ctx); err != nil {
		t.Fatalf("pollOnce over the burst (postgres): %v", err)
	}
	if hw := m.highWater(); hw < last {
		t.Fatalf("postgres cursor %q did not advance past the filtered burst (last id %q)", hw, last)
	}
	insTailRow(t, d, "evt_c0000001", "testrun.finished")
	if err := m.pollOnce(ctx); err != nil {
		t.Fatalf("pollOnce past the burst (postgres): %v", err)
	}
	m.Unsubscribe(sub)
	var finished int
	for {
		select {
		case f := <-sub.Frames():
			if f.Event == "testrun.finished" {
				finished++
			}
		default:
			goto drained
		}
	}
drained:
	if finished != 1 {
		t.Fatalf("postgres: visible row past the skipped span broadcast %d times, want exactly 1", finished)
	}
}

// BenchmarkTailFilteredBurst is the micro-probe: steady-state cost of
// one tail() poll with a standing 50,000-row filtered burst past the
// cursor. Run BEFORE and AFTER the cursor fix:
//
//	before: every poll re-scans all 50k rows (cursor never advances
//	         past filtered rows) — ns/op scales with the burst;
//	after:  the first poll advances past the burst; steady-state
//	         polls scan nothing — ns/op collapses to the empty-scan
//	         floor.
func BenchmarkTailFilteredBurst(b *testing.B) {
	dir := b.TempDir()
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+filepath.Join(dir, "test.db"))
	if err != nil {
		b.Fatalf("open db: %v", err)
	}
	defer func() { _ = d.Close() }()
	if err := d.Migrate(ctx); err != nil {
		b.Fatalf("migrate: %v", err)
	}
	if _, err := d.Write.ExecContext(ctx,
		`INSERT INTO orgs (id, slug, created_at) VALUES ('org_x', 'org-x', ?)`,
		time.Now().UnixMilli()); err != nil {
		b.Fatal(err)
	}
	if _, err := d.Write.ExecContext(ctx,
		`INSERT INTO projects (id, name, created_at) VALUES ('acme', 'acme', ?)`,
		time.Now().UnixMilli()); err != nil {
		b.Fatal(err)
	}

	m := New(d, Options{PollInterval: time.Hour})
	m.initCursor(ctx)

	// The standing burst: 50k filtered rows past the cursor.
	insBurst := func(n int) string {
		tx, err := d.Write.BeginTx(ctx, nil)
		if err != nil {
			b.Fatalf("begin: %v", err)
		}
		stmt, err := tx.PrepareContext(ctx, d.Rebind(
			`INSERT INTO event_outbox (id, org_id, event_type, project_id, testrun_id, actor, payload, created_at)
			 VALUES (?, 'org_x', 'result.ingested', 'acme', 'r1', 'system', '{}', ?)`))
		if err != nil {
			b.Fatalf("prepare: %v", err)
		}
		defer stmt.Close() // the tx closes its statements at Commit; Close is idempotent
		last := ""
		for i := 0; i < n; i++ {
			id := "evt_b" + padNum(i)
			if _, err := stmt.ExecContext(ctx, id, time.Now().UnixMilli()); err != nil {
				b.Fatalf("insert: %v", err)
			}
			last = id
		}
		if err := tx.Commit(); err != nil {
			b.Fatalf("commit: %v", err)
		}
		return last
	}
	last := insBurst(50000)
	b.Logf("burst: 50000 filtered rows, last id %s", last)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := m.tail(ctx); err != nil {
			b.Fatalf("tail: %v", err)
		}
	}
	b.StopTimer()
	// Measurement-only (the red/green gate lives in
	// TestTailCursorAdvancesPastFilteredRows): the logged cursor answers
	// how many polls the burst cost — "stuck at the pre-burst max" = one
	// full re-scan per poll (the bug); "past the burst" = one scan total.
	if hw := m.highWater(); hw >= last {
		b.Logf("cursor advanced past the burst (%s): %d polls scanned it exactly once", hw, b.N)
	} else {
		b.Logf("cursor stuck at %q — all %d polls re-scanned the 50k filtered rows", hw, b.N)
	}
}
