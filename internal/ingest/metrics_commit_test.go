package ingest

// metrics_commit_test.go — B5-07 (the Block 5 judgment's should): the
// ingest counters were attempt-counters, not commit-counters — two 50k
// attempts that BOTH rolled back counted 100,000 "results"
// (block-5-evidence §2.4, PROBE-FINDING 5-7). Operators sizing a
// 500-runs/day instance read lies. The laws here:
//
//   - a rolled-back batch adds ZERO to ingest_results_total and lands
//     ingest_batches_total{outcome=rolled_back}, never {committed};
//   - a committed batch counts its results exactly once, post-commit;
//   - every attempt counts on ingest_batches_total{committed|
//     rolled_back|rejected} and the writer-hold histogram observes the
//     commit seam's window (the B5-01 acceptance number as a series).

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/obs"
	"github.com/burgdev/testorama/internal/storage"
	"github.com/burgdev/testorama/internal/testutil/dbtemplate"
)

// metricsService boots a bare service with the metrics plane attached
// (the unmetered bare constructor counts nothing; these tests read the
// series). Its database is a copy of the template the binary migrated
// once (openspec add-db-template-fixture, design 2): db.Open, no Migrate.
func metricsService(t *testing.T) (*Service, *obs.Metrics) {
	t.Helper()
	dir := t.TempDir()
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+dbtemplate.Copy(t, dir, "m.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	st, err := storage.NewFS(filepath.Join(dir, "objects"))
	if err != nil {
		t.Fatalf("storage: %v", err)
	}
	s := NewService(d, st, Options{AutoCreateProjects: true})
	m := obs.NewMetrics(nil, 0)
	s.AttachMetrics(m, "fs")
	return s, m
}

// series reads one counter's value (project label fixed, second label
// optional) off the scrape surface.
func counterValue(t *testing.T, m *obs.Metrics, name, project, second string) float64 {
	t.Helper()
	fams, err := m.Registry().Gather()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range fams {
		if f.GetName() != name {
			continue
		}
		for _, mm := range f.GetMetric() {
			pL, sL, hasS := "", "", false
			for _, lp := range mm.GetLabel() {
				switch lp.GetName() {
				case "project":
					pL = lp.GetValue()
				case "format", "outcome":
					sL, hasS = lp.GetValue(), true
				}
			}
			if pL != project || (second != "" && (!hasS || sL != second)) {
				continue
			}
			if second == "" && hasS {
				continue // the caller asked for the project-total
			}
			return mm.GetCounter().GetValue()
		}
	}
	return 0
}

// TestRolledBackBatchAddsZeroResults: a batch whose write transaction
// never commits (busy-class failure past the retry budget) counts ZERO
// results and ZERO committed batches — the 100k-for-two-dead-batches
// lie, pinned.
func TestRolledBackBatchAddsZeroResults(t *testing.T) {
	s, m := metricsService(t)
	d, foreign := busyRetryDBs(t) // separate DB pair — only the busy ERROR is borrowed
	busyErr := captureBusy517(t, d.Read, foreign)
	_ = d.Close()

	commitBatchFault = func() error { return busyErr }
	t.Cleanup(func() { commitBatchFault = nil })

	_, aerr := s.IngestBatch(context.Background(), model.DefaultOrgID, BatchRequest{
		Project: "rb-proj", ExternalRef: "rb#1", Files: fixtureFiles(t),
	})
	if aerr == nil || aerr.Status != 503 {
		t.Fatalf("IngestBatch under permanent contention = %v, want the busy 503", aerr)
	}
	if got := counterValue(t, m, "testorama_ingest_results_total", "rb-proj", "allure2"); got != 0 {
		t.Fatalf("rolled-back batch counted %v results — only committed work counts", got)
	}
	if got := counterValue(t, m, "testorama_ingest_batches_total", "rb-proj", "committed"); got != 0 {
		t.Fatalf("rolled-back batch counted %v committed — want 0", got)
	}
	if got := counterValue(t, m, "testorama_ingest_batches_total", "rb-proj", "rolled_back"); got != 1 {
		t.Fatalf("ingest_batches_total{rolled_back} = %v, want 1 (the honest outcome)", got)
	}
}

// TestCommittedBatchCountsOnce: a healthy batch counts its parsed
// results exactly once (post-commit), one committed batch, no
// rollbacks, and the writer-hold histogram gained its sample.
func TestCommittedBatchCountsOnce(t *testing.T) {
	s, m := metricsService(t)
	_, aerr := s.IngestBatch(context.Background(), model.DefaultOrgID, BatchRequest{
		Project: "ok-proj", ExternalRef: "ok#1", Files: fixtureFiles(t),
	})
	if aerr != nil {
		t.Fatalf("IngestBatch: %v", aerr)
	}
	if got := counterValue(t, m, "testorama_ingest_results_total", "ok-proj", "allure2"); got != 2 {
		t.Fatalf("ingest_results_total{allure2} = %v, want 2 (the fixture's two parsable results)", got)
	}
	if got := counterValue(t, m, "testorama_ingest_batches_total", "ok-proj", "committed"); got != 1 {
		t.Fatalf("ingest_batches_total{committed} = %v, want 1", got)
	}
	if got := counterValue(t, m, "testorama_ingest_batches_total", "ok-proj", "rolled_back"); got != 0 {
		t.Fatalf("ingest_batches_total{rolled_back} = %v, want 0", got)
	}
	if !histogramHasSample(t, m, "testorama_ingest_writer_hold_seconds", "ok-proj") {
		t.Fatal("ingest_writer_hold_seconds gained no sample for the committed batch")
	}
}

// histogramHasSample reports whether the named histogram carries any
// sample for the project label.
func histogramHasSample(t *testing.T, m *obs.Metrics, name, project string) bool {
	t.Helper()
	fams, err := m.Registry().Gather()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range fams {
		if f.GetName() != name {
			continue
		}
		for _, mm := range f.GetMetric() {
			for _, lp := range mm.GetLabel() {
				if lp.GetName() == "project" && lp.GetValue() == project &&
					mm.GetHistogram().GetSampleCount() > 0 {
					return true
				}
			}
		}
	}
	return false
}
