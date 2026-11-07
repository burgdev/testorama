package importfmt

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
	mh "github.com/burgdev/testorama/internal/metrics"
	"github.com/burgdev/testorama/internal/storage"
)

// TestResultsWalkRecognizesPerfFiles pins the results-dir walk (dirs,
// archives and streams share it): *-perf.json and performance.json are
// emitted VERBATIM under their own base names — the bytes land in the
// testRun's raw store for run-anchored metric extraction — counted in
// the import report's Perf, separately from Ignored (openspec
// add-perf-metrics slice 1).
func TestResultsWalkRecognizesPerfFiles(t *testing.T) {
	for _, tc := range []struct {
		name string
		url  string
	}{
		{"listing", func() string {
			srv := httptest.NewServer(http.FileServer(http.Dir("testdata/results-perf")))
			t.Cleanup(srv.Close)
			return srv.URL + "/"
		}()},
		{"archive", func() string {
			body := makeZip(t, "testdata/results-perf", "")
			return serveBytes(t, "application/zip", body).URL
		}()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, err := NewRegistry().ImportURL(context.Background(), tc.url, "", Options{})
			if err != nil {
				t.Fatalf("import: %v", err)
			}
			if out.Report.Format != IDAllureResults {
				t.Fatalf("format = %s", out.Report.Format)
			}
			if out.Report.Perf != 2 {
				t.Fatalf("report.Perf = %d, want 2 (report %+v)", out.Report.Perf, out.Report)
			}
			if out.Report.Results != 2 {
				t.Fatalf("report.Results = %d, want 2", out.Report.Results)
			}
			if out.Report.Ignored != 0 {
				t.Fatalf("perf files must not count as ignored: %d", out.Report.Ignored)
			}
			home := string(fileByName(t, out, "home-perf.json").Content)
			if !strings.Contains(home, `"page.load"`) || !strings.Contains(home, `"home-page"`) {
				t.Fatalf("home-perf.json not verbatim: %s", home)
			}
			if got := string(fileByName(t, out, "performance.json").Content); !strings.Contains(got, `"bundle.kb"`) {
				t.Fatalf("performance.json not verbatim: %s", got)
			}
		})
	}
}

// TestPerfFileEndToEndRunAnchoredMetrics drives the full slice-1
// contract through the WIRED ingest path: the walk emits the perf files
// verbatim, the batch raw-stores them, and the post-commit perf pass
// (inside IngestBatch, next to attachment-metric extraction, behind the
// same project toggle) lands run-anchored rows plus per-(object, key)
// summaries that the run surface aggregates. The strict parse drops the
// field-less entry. Tasks 5.1's pinned call shape lives in the service
// now — this is the seam's integration test.
func TestPerfFileEndToEndRunAnchoredMetrics(t *testing.T) {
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

	srv := httptest.NewServer(http.FileServer(http.Dir("testdata/results-perf")))
	t.Cleanup(srv.Close)
	out, err := NewRegistry().ImportURL(ctx, srv.URL+"/", "", Options{})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if out.Report.Perf != 2 {
		t.Fatalf("report.Perf = %d", out.Report.Perf)
	}

	// Batch 1 creates the project with metrics still OFF (the default):
	// the wired perf pass must extract nothing.
	res1, aerr := svc.IngestBatch(ctx, model.DefaultOrgID, ingest.BatchRequest{
		Project: "e2e", ExternalRef: "perf-e2e#1", Files: out.Files,
	})
	if aerr != nil {
		t.Fatalf("IngestBatch: %d %s", aerr.Status, aerr.Message)
	}
	if got, qerr := mh.NewQueryService(d).RunMetrics(ctx, "e2e", res1.TestRunID); qerr != nil || got != nil {
		t.Fatalf("off mode must extract nothing: %+v err=%v", got, qerr)
	}

	// Toggle on; batch 2 opens a NEW run — the post-commit perf pass
	// lands the run-anchored rows + summaries the run surface aggregates.
	if err := mh.SaveConfig(ctx, d, "e2e", mh.Config{Mode: mh.ModeAuto}, 1); err != nil {
		t.Fatalf("metrics config: %v", err)
	}
	res2, aerr := svc.IngestBatch(ctx, model.DefaultOrgID, ingest.BatchRequest{
		Project: "e2e", ExternalRef: "perf-e2e#2", Files: out.Files,
	})
	if aerr != nil {
		t.Fatalf("IngestBatch: %d %s", aerr.Status, aerr.Message)
	}
	if res1.TestRunID == res2.TestRunID {
		t.Fatalf("the second batch must open a new run: %s", res2.TestRunID)
	}

	got, err := mh.NewQueryService(d).RunMetrics(ctx, "e2e", res2.TestRunID)
	if err != nil {
		t.Fatal(err)
	}
	byName := map[string]mh.RunMetric{}
	for _, m := range got {
		byName[m.Name] = m
	}
	if pl := byName["page.load"]; pl.Count != 2 || pl.Mean == nil || *pl.Mean != 1377.5 {
		t.Fatalf("page.load: %+v", pl)
	}
	if len(byName["page.load"].Values) != 2 || byName["page.load"].Values[0].File != "home-perf.json" {
		t.Fatalf("page.load current values must carry the source file: %+v", byName["page.load"].Values)
	}
	if bk := byName["bundle.kb"]; bk.Count != 1 || bk.Mean == nil || *bk.Mean != 512.5 {
		t.Fatalf("bundle.kb: %+v", bk)
	}
	if len(got) != 2 {
		t.Fatalf("strict parse: the entry without fields must not surface — %+v", got)
	}
}
