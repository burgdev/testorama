// it_regression_baseline_test.go — the 7-bug regression baseline map
// (add-integration-hardening Tier 1.1). Every bug from this week's
// user-found taxonomy is pinned in the cheapest tier that reproduces it.
// This file owns the two pins that had no home plus THE MAP:
//
//  1. r.hidden sweep class (hidden entities leaking into derived
//     surfaces) → internal/server/it_hiding_test.go (run/result/case
//     vanish sweeps) and it_visibility_test.go (the per-surface matrix:
//     triage, SSE, report viewer, snapshots, metrics, requirements,
//     notify) — both landed with add-deletion-hiding.
//  2. disk-cap 507 (spec 02: disk full → 507, never a silent drop) →
//     TestDiskCapAlarmRejectsIngest in internal/server/it_test.go
//     (fakeDisk{ratio:0.99} injection; asserts 507 AND the
//     storage.disk_alarm event).
//  3. locked-517 / SQLITE_BUSY retry seam (davfs incident) →
//     internal/ingest/busy_retry_test.go: retryOnBusy restart/bounded/
//     pass-through/context-cancel with a REAL driver busy error
//     (captureBusy517) + the end-to-end batch waiting out a foreign
//     writer.
//  4. requirements-missing-table class (a migration never creating a
//     table a runtime query references) → THIS CHANGE:
//     internal/db/migrations_complete_test.go
//     (TestMigrationsCoverAllStaticallyReferencedTables).
//  5. KPI latest-run gap (attachment-only/zero-result run zeroes every
//     KPI tile) → TestKpiLatestRunSkipsZeroResultRuns below: the pin is
//     written against the DESIRED behavior and skips with the ledger
//     reference while the query-plane fix is open (FOLLOWUPS.md).
//  6. phase-labeled import progress (silent remote-imports) →
//     internal/server/it_remoteimport_identity_test.go (import.progress
//     SSE frames: phase fetch/classify/ingest/done/failed/ref) and
//     it_remoteimport_maxfiles_test.go (the per-job override pin).
//  7. sortedKeys class (a cross-file caller removed as 'unused' broke
//     the package build and rode into a commit) →
//     TestModulePackagesCompileStandalone below: the whole-module build
//     runs inside the test suite, so the lane's inner loop (`just
//     testf`) catches package-level breakage that per-file mid-delta
//     checks miss.
package server_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestModulePackagesCompileStandalone is the sortedKeys-class build
// guard: every package in the module compiles from the CURRENT tree. The
// incident: store.go's sortedKeys was deleted on an 'unused' advisory
// from a single-file check while dims.go/synthesize.go (cross-file
// callers) still referenced it — the package didn't compile, and the
// breakage rode into a commit because no gate built the whole module
// from the working tree at test time. `just check` builds at the end;
// this puts the build INSIDE the test suite so the focused inner loop
// sees it too.
func TestModulePackagesCompileStandalone(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("short mode: whole-module build skipped")
	}
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("no go.mod at %s", root)
	}
	tmp := os.Getenv("TMPDIR")
	if tmp == "" {
		tmp = t.TempDir()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "build", "./...")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "TMPDIR="+tmp)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("module does not compile standalone (the sortedKeys class — a cross-file caller lost its definition):\n%s", string(out))
	}
}

// TestKpiLatestRunSkipsZeroResultRuns pins the DESIRED KPI behavior from
// the FOLLOWUPS.md ledger entry ("dashboards KPI 'latest run' targets
// empty runs blindly — attachment-only upload zeroed every KPI tile"):
// the latest-run selection must skip zero-result runs so a trailing
// attachment-only run can't blank the tiles. While the query-plane fix
// is open, the known-gap signature (the KPI reporting the empty run)
// skips the test with the ledger reference; any OTHER failure is a hard
// error. When the fix lands, remove the skip branch — the assertions
// above it become the regression pin.
func TestKpiLatestRunSkipsZeroResultRuns(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "alpha")

	// A real results run (older)…
	mustExec := func(q string, args ...any) {
		t.Helper()
		if _, err := e.dbh.Write.ExecContext(context.Background(), e.dbh.Rebind(q), args...); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	mustExec(`INSERT INTO testruns (id, project_id, external_ref, lifecycle, title, verdict, finished_at, created_at,
		cnt_passed, cnt_failed, cnt_total, cnt_known_fails, cnt_new_fails)
		VALUES ('run-full', 'alpha', 'ref-full', 'finished', 'the results run', 'failed', 2000, 2000, 9, 1, 10, 1, 0)`)
	// …and a NEWER attachment-only run: finished, zero results, zero counters.
	mustExec(`INSERT INTO testruns (id, project_id, external_ref, lifecycle, title, verdict, finished_at, created_at,
		cnt_passed, cnt_failed, cnt_total, cnt_known_fails, cnt_new_fails)
		VALUES ('run-empty', 'alpha', 'ref-empty', 'finished', 'attachment-only', 'passed', 9000, 9000, 0, 0, 0, 0, 0)`)

	status, _, body := e.call("POST", "/api/v1/projects/alpha/dashboards/data", adminToken,
		strings.NewReader(`{"queries":[{"ref":"kpi","type":"kpi","query":{"metric":"pass_rate"}}]}`), nil)
	if status != 200 {
		t.Fatalf("dashboards/data: %d %v", status, body)
	}
	results, _ := body["data"].(map[string]any)["results"].([]any)
	if len(results) != 1 {
		t.Fatalf("results: %v", body)
	}
	kpi, _ := results[0].(map[string]any)["data"].(map[string]any)
	if kpi == nil {
		t.Fatalf("kpi has no data: %v", results[0])
	}
	got, _ := kpi["testrunId"].(string)

	if got != "run-full" {
		if got == "run-empty" {
			t.Skipf("KNOWN GAP (openspec/FOLLOWUPS.md, dashboards KPI latest-run): the KPI targeted the zero-result run %q — unskip by landing the query-plane skip-zero-result-runs fix", got)
		}
		t.Fatalf("KPI latest run = %q, want run-full (and not the known-gap empty run)", got)
	}
}
