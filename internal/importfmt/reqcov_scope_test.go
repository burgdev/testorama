package importfmt

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	mh "github.com/burgdev/testorama/internal/metrics"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/storage"
)

// TestRequirementCoverageSnapshotScopeRunRegistryHonest pins the cross-lane
// scope fix in ingest's SnapshotRequirementCoverage (review F2, add-perf-metrics
// fix round): a FRESH coverage snapshot writes scope='run' explicitly —
// matching the 00018 backfill of the legacy rows — so the registry's
// scope-aware case count stays honest. A snapshot defaulting to 'case'
// with case_id=” would surface as a PHANTOM case in
// COUNT(DISTINCT CASE WHEN scope='case' THEN case_id END) and the
// admitSeries carve-out would stop recognizing it.
func TestRequirementCoverageSnapshotScopeRunRegistryHonest(t *testing.T) {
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
	st, err := storage.NewFS(filepath.Join(dir, "objects"))
	if err != nil {
		t.Fatalf("open storage: %v", err)
	}
	svc := ingest.NewService(d, st, ingest.Options{AutoCreateProjects: true})

	// G4 default-empty (add-settings-ux): a fresh DB extracts nothing
	// until a requirement source exists — seed the project's source so
	// the 'requirement' label extracts (whole-match key: S001).
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`INSERT INTO requirement_sources (id, project_id, name, label_name, enabled, position, created_at)
		 VALUES ('reqsrc:test', 'proj', 'requirement', 'requirement', 1, 0, 1)`)); err != nil {
		t.Fatalf("seed requirement source: %v", err)
	}

	// One project-level batch (auto-finish) with a requirement-labeled
	// passed case: the implicit finish snapshots coverage — per-requirement
	// S001 plus the project aggregate, both run-anchored.
	labels := []struct {
		Name  string `json:"name"`
		Value string `json:"value"`
	}{{Name: "requirement", Value: "S001"}}
	raw, _ := json.Marshal(map[string]any{
		"uuid": "u-ok", "historyId": "case-ok", "name": "ok",
		"fullName": "suite.ok", "status": "passed", "stage": "finished",
		"start": 1700000000000, "stop": 1700000001000, "labels": labels,
	})
	res, aerr := svc.IngestBatch(ctx, model.DefaultOrgID, ingest.BatchRequest{
		Project: "proj", ExternalRef: "ci#1",
		Files: []ingest.FileInput{{Name: "ok-result.json", Content: raw}},
	})
	if aerr != nil {
		t.Fatalf("IngestBatch: %d %s", aerr.Status, aerr.Message)
	}

	// Fresh snapshot rows land scope='run' — both of them (S001 + project).
	var scope string
	var n int
	if err := d.Read.QueryRowContext(ctx, d.Rebind(
		`SELECT scope, COUNT(*) FROM metric_rows
		 WHERE project_id = 'proj' AND name = 'requirement_coverage_pct' AND testrun_id = ?
		 GROUP BY scope`), res.TestRunID).Scan(&scope, &n); err != nil || n != 2 || scope != mh.ScopeRun {
		t.Fatalf("fresh snapshots must be scope='run' (S001 + project): scope=%s n=%d err=%v", scope, n, err)
	}

	// The registry count stays honest: run-anchored rows never count as a
	// case (a 'case'-scoped case_id='' row would count '' as a phantom).
	items, err := mh.NewQueryService(d).Registry(ctx, "proj")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, it := range items {
		if it.Name != "requirement_coverage_pct" {
			continue
		}
		found = true
		if it.Cases != 0 {
			t.Fatalf("phantom case in the registry: %+v", it)
		}
	}
	if !found {
		t.Fatalf("requirement_coverage_pct missing from the registry: %+v", items)
	}
}
