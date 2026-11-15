package live

// finisher_postgres_test.go — the B3R2-01 Postgres leg (fable Block 3
// round 2): the finisher's stale predicate must read the num_value
// projection, never CAST the heartbeat property's stored text.
// _heartbeat_at holds a 13-digit unix-ms value (~1.7e12); Postgres
// INTEGER is int4 (max ~2.1e9), so the old MAX(CAST(p.value AS
// INTEGER)) raised "integer out of range" on the first finisher pass
// after any live testRun heartbeated — and every pass after that — so
// live testRuns NEVER timed out on Postgres. The projection's other
// half is pinned here too: a heartbeat written by the REAL writer
// (which projects num_value, bb1a78c) must DELAY the timeout, and a
// file-sourced junk _heartbeat_at (a results file can carry the key)
// must neither break the pass nor delay the finish. Skips with a clear
// note when docker is unavailable (conformance_matrix_postgres_test.go
// pattern; the SQLite twin in finisher_test.go covers the sweep
// semantics everywhere).

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/model"
)

// bootFinisherPG boots one migrated Postgres for the finisher specs.
func bootFinisherPG(t *testing.T) *db.DB {
	t.Helper()
	ctx := context.Background()
	c, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase("testorama"),
		postgres.WithUsername("testorama"),
		postgres.WithPassword("testorama"),
	)
	if err != nil {
		t.Skipf("docker/Postgres unavailable — finisher PG specs skipped: %v", err)
	}
	t.Cleanup(func() {
		sctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = c.Terminate(sctx)
	})
	dsn, err := c.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	d, err := db.Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("migrate postgres: %v", err)
	}
	return d
}

// TestFinisherTimesOutHeartbeatRunPostgres: one finisher pass on
// Postgres with four live runs — a stale heartbeat (the overflow
// trigger), a fresh heartbeat through the real writer (the pairing),
// a file-sourced junk heartbeat (the 22P02 leg), and a file-sourced
// FAR-FUTURE numeric heartbeat (the B3R3-01 source law). The pass
// must error on none, finish the stale three (reason: timeout), and
// keep the freshly-heartbeated run live.
func TestFinisherTimesOutHeartbeatRunPostgres(t *testing.T) {
	d := bootFinisherPG(t)
	ctx := context.Background()
	if _, err := d.Write.ExecContext(ctx,
		`INSERT INTO projects (id, name, created_at) VALUES ('acme', 'acme', 1)`); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UnixMilli()
	hour, half := int64(3600_000), int64(1800_000)
	insRun := func(id string, created int64) {
		t.Helper()
		if _, err := d.Write.ExecContext(ctx, d.Rebind(
			`INSERT INTO testruns (id, project_id, external_ref, created_at) VALUES (?, 'acme', ?, ?)`),
			id, id+"#1", created); err != nil {
			t.Fatal(err)
		}
	}
	insProp := func(run, value, source string) {
		t.Helper()
		if _, err := d.Write.ExecContext(ctx, d.Rebind(
			`INSERT INTO testrun_properties (testrun_id, key, value, source, num_value)
			 VALUES (?, ?, ?, ?, ?)`),
			run, HeartbeatPropKey, value, source, model.PropNumProjection(value)); err != nil {
			t.Fatal(err)
		}
	}

	// Stale by heartbeat: created an hour ago, heartbeat half an hour
	// ago — a REAL 13-digit ms timestamp, exactly the value the old
	// int4 cast choked on.
	insRun("run-stale-hb", now-hour)
	insProp("run-stale-hb", strconv.FormatInt(now-half, 10), "heartbeat")
	// Stale by CREATION (two hours) but kept live by a heartbeat from
	// the REAL writer — the projection pairing: if the write seam ever
	// stops projecting num_value, this run silently turns stale here.
	insRun("run-fresh-hb", now-2*hour)
	// Junk heartbeat from a results file (source 'file'): junk text
	// projects NULL (model.PropNumValue grammar) — the pass must not
	// raise and the junk must never delay the finish.
	insRun("run-junk-hb", now-hour)
	insProp("run-junk-hb", "not-a-timestamp", "file")
	// Far-future numeric heartbeat from a results file (B3R3-01):
	// grammar-valid and projected, but file-SOURCED — the heartbeat
	// MAX must weigh heartbeat rows only (the PK sits file beside
	// heartbeat), so this cannot pin the run live forever.
	insRun("run-far-hb", now-hour)
	insProp("run-far-hb", "9999999999999", "file")

	m := New(d, Options{HeartbeatTimeout: 15 * time.Minute})
	if _, err := m.Heartbeat(ctx, "acme", "run-fresh-hb"); err != nil {
		t.Fatalf("heartbeat (real writer): %v", err)
	}
	// One finisher pass, driven directly — deterministic, no loop timing.
	if err := m.finishTimedOut(ctx); err != nil {
		t.Fatalf("finisher pass errored on Postgres (B3R2-01: casting the heartbeat text overflows int4): %v", err)
	}
	for run, want := range map[string]string{
		"run-stale-hb": "finished",
		"run-junk-hb":  "finished",
		"run-far-hb":   "finished",
		"run-fresh-hb": "live",
	} {
		if got := queryFirst(t, d, `SELECT lifecycle FROM testruns WHERE id = ?`, run); got != want {
			t.Errorf("%s lifecycle after finisher pass = %q, want %q", run, got, want)
		}
	}
	for _, run := range []string{"run-stale-hb", "run-junk-hb", "run-far-hb"} {
		if got := queryFirst(t, d, `SELECT finish_reason FROM testruns WHERE id = ?`, run); got != "timeout" {
			t.Errorf("%s finish_reason = %q, want timeout", run, got)
		}
	}
}
