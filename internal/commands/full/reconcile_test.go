// CLI-level reconcile tests (FIX review, add-case-layer): the --repair
// upgrade path against a simulated pre-migration database (cases exist,
// case_aggregates rows do not), exit-code semantics (1 on repairs applied
// or drift, 0 when clean), and env-knob validation surfaced from the
// command.
package full

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/db"
)

// preMigrationDB builds the upgrade scenario: results and cases indexed,
// case_aggregates empty (exactly the state after migrating an older
// deployment — maintenance never ran for existing rows).
func preMigrationDB(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "pre.db")
	d, err := db.Open(context.Background(), "sqlite://"+path)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	stmts := []struct {
		q    string
		args []any
	}{
		{`INSERT INTO projects (id, name, created_at) VALUES ('up', 'up', 1000)`, nil},
		{`INSERT INTO testruns (id, project_id, external_ref, lifecycle, created_at)
		  VALUES ('ul-1', 'up', 'r1', 'live', 1000)`, nil},
		{`INSERT INTO test_cases (id, project_id, stable_key, key_kind, name, first_seen_at)
		  VALUES ('uc-1', 'up', 'hk', 'history-id', 'upgrade case', 1000)`, nil},
		{`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status,
		  duration_ms, is_latest, created_at)
		  VALUES (abs(random()), 'ur-1', 'ul-1', 'up', 'uc-1', 'f.json', 1, 'failed', 1234, 1, 1100)`, nil},
	}
	for _, s := range stmts {
		if _, err := d.Write.ExecContext(ctx, d.Rebind(s.q), s.args...); err != nil {
			t.Fatalf("seed %s: %v", s.q, err)
		}
	}
	_ = d.Close()
	return path
}

// TestReconcileRepairBackfillsPreMigrationCases: plain reconcile reports
// drift (exit 1 semantics); --repair backfills real values, exits non-nil
// because repairs were applied; a second --repair is clean and exits nil.
func TestReconcileRepairBackfillsPreMigrationCases(t *testing.T) {
	path := preMigrationDB(t)
	t.Setenv("TESTORAMA_DB", "sqlite://"+path)
	t.Setenv("TESTORAMA_ADDR", "127.0.0.1:0")

	// Plain one-shot: drift, report-only, error exit.
	err := reconcileCmd([]string{})
	if err == nil || !strings.Contains(err.Error(), "drift") {
		t.Fatalf("plain reconcile on pre-migration db = %v, want drift error", err)
	}

	// Repair: real values land, error exit signals repairs were applied.
	err = reconcileCmd([]string{"--repair"})
	if err == nil || !strings.Contains(err.Error(), "backfilled") {
		t.Fatalf("reconcile --repair = %v, want backfilled-error", err)
	}
	d, derr := db.Open(context.Background(), "sqlite://"+path)
	if derr != nil {
		t.Fatal(derr)
	}
	defer func() { _ = d.Close() }()
	var status, reason string
	var runs, p50 int64
	row := d.Read.QueryRowContext(context.Background(), d.Rebind(
		`SELECT current_status, runs, duration_p50, updated_reason
		 FROM case_aggregates WHERE case_id = 'uc-1'`))
	if err := row.Scan(&status, &runs, &p50, &reason); err != nil {
		t.Fatalf("aggregate after repair: %v", err)
	}
	if status != "failed" || runs != 1 || p50 != 1234 || reason != "repair" {
		t.Fatalf("repaired aggregate = (%q, %d, %d, %q), want (failed, 1, 1234, repair)",
			status, runs, p50, reason)
	}

	// Second repair: nothing to do → clean, nil error.
	if err := reconcileCmd([]string{"--repair"}); err != nil {
		t.Fatalf("second reconcile --repair = %v, want nil", err)
	}
	if err := reconcileCmd([]string{}); err != nil {
		t.Fatalf("plain reconcile after repair = %v, want nil", err)
	}
}

// TestReconcileRejectsBadIntervalAndModeMixing pins the flag contracts.
func TestReconcileRejectsBadIntervalAndModeMixing(t *testing.T) {
	path := preMigrationDB(t)
	t.Setenv("TESTORAMA_DB", "sqlite://"+path)
	t.Setenv("TESTORAMA_ADDR", "127.0.0.1:0")
	t.Setenv("TESTORAMA_RECONCILE_INTERVAL", "not-a-duration")
	if err := reconcileCmd([]string{"--watch"}); err == nil ||
		!strings.Contains(err.Error(), "TESTORAMA_RECONCILE_INTERVAL") {
		t.Fatalf("bad interval accepted: %v", err)
	}
	t.Setenv("TESTORAMA_RECONCILE_INTERVAL", "1h")
	if err := reconcileCmd([]string{"--repair", "--watch"}); err == nil ||
		!strings.Contains(err.Error(), "--watch") {
		t.Fatalf("--repair --watch accepted: %v", err)
	}
}
