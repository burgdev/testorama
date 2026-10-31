package db

import (
	"context"
	"path/filepath"
	"testing"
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
	core := []string{"projects", "launches", "launch_properties", "test_cases",
		"test_results", "test_labels", "attachments", "upload_batches",
		"upload_files", "event_outbox"}
	// Schema-only (owned by later changes, added here).
	schemaOnly := []string{"users", "sessions", "identities", "defects",
		"defect_links", "defect_scopes", "triage", "mutes", "plugin_state",
		"plugin_registrations"}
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
