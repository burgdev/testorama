package db

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

// TestMigrateSQLite applies the portable migration set and asserts the core
// data-plane tables (spec 01/02) plus the schema-only later-change tables
// exist on SQLite.
func TestMigrateSQLite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "t.sqlite3")
	d, err := Open(context.Background(), "sqlite://"+path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer d.Close()
	if d.Dialect != DialectSQLite {
		t.Fatalf("dialect = %q, want sqlite", d.Dialect)
	}
	if err := d.Migrate(context.Background()); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if err := d.Migrate(context.Background()); err != nil {
		t.Fatalf("migrate idempotent: %v", err)
	}
	// Core data plane.
	core := []string{"projects", "testruns", "testrun_properties", "test_cases",
		"test_results", "test_labels", "attachments", "upload_batches",
		"upload_files", "event_outbox"}
	// Schema-only (owned by later changes, added here). The unused 00002
	// identities table was retired by the orgs-tenancy base-migration
	// refresh (oidc_identities is the live identity binding);
	// virtual_projects became projects rows (kind).
	schemaOnly := []string{"users", "sessions", "orgs", "spaces", "defects",
		"defect_links", "defect_scopes", "triage", "mutes", "plugin_state",
		"plugin_registrations", "virtual_project_defs"}
	for _, table := range append(append([]string{}, core...), schemaOnly...) {
		var one int
		q := RebindForTest(d, `SELECT COUNT(*) FROM `+table)
		if err := d.Read.QueryRowContext(context.Background(), q).Scan(&one); err != nil {
			t.Errorf("table %s missing: %v", table, err)
		}
	}
}

// TestWritePoolIsSerialized asserts the SQLite discipline (architecture §3.1):
// the write pool holds exactly one connection.
func TestWritePoolIsSerialized(t *testing.T) {
	path := filepath.Join(t.TempDir(), "t.sqlite3")
	d, err := Open(context.Background(), "sqlite://"+path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer d.Close()
	if got := d.Write.Stats().MaxOpenConnections; got != 1 {
		t.Errorf("write pool max open conns = %d, want 1 (serialized writer)", got)
	}
}

func RebindForTest(d *DB, q string) string { return d.Rebind(q) }

// TestFinishJobOwnerGuard (stolen-lease race): a worker whose lease expired
// and was claimed by another worker must not clobber the new owner's
// outcome row with its late FinishJob — the write is owner-guarded and
// no-ops (returns "no row"); the current owner's write lands.
func TestFinishJobOwnerGuard(t *testing.T) {
	path := filepath.Join(t.TempDir(), "t.sqlite3")
	d, err := Open(context.Background(), "sqlite://"+path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer d.Close()
	ctx := context.Background()
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	now := time.UnixMilli(1_000_000)
	// Worker A claims, then the lease lapses and worker B steals it.
	if _, ok, err := d.ClaimJob(ctx, "gc", "A", time.Minute, func() time.Time { return now }); err != nil || !ok {
		t.Fatalf("A claim: %v %v", ok, err)
	}
	if _, ok, err := d.ClaimJob(ctx, "gc", "B", time.Minute, func() time.Time { return now.Add(2 * time.Minute) }); err != nil || !ok {
		t.Fatalf("B steal: %v %v", ok, err)
	}
	if err := d.FinishJob(ctx, "gc", "B", "ok", 5*time.Second); err != nil {
		t.Fatalf("B finish: %v", err)
	}
	// A's late finish must NOT overwrite B's outcome.
	if err := d.FinishJob(ctx, "gc", "A", "error", time.Hour); err == nil {
		t.Fatal("stale owner's FinishJob must no-op with an error, not succeed")
	}
	rows, err := d.ListJobs(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		if r.Name == "gc" && (r.LastOutcome != "ok" || r.LastDurationMs != 5000) {
			t.Errorf("gc row = outcome %q duration %d, want B's (ok, 5000)", r.LastOutcome, r.LastDurationMs)
		}
	}
}
