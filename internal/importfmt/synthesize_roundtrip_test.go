package importfmt

// Round-trip pin for the change's headline claim: the tree our OWN
// synthesizer produces (internal/reports — what /report/ serves to the
// vendored Awesome viewer) is an allure3 report, and NOTHING serves it
// through ImportURL today. This pins the classification invariant the
// allure3 static-host marker relies on: the synthesized tree serves
// test-results.json (the allure3 marker) but NOT widgets/summary.json
// (the allure2 marker, checked FIRST in sniff order). A drifted
// synthesizer that starts serving widgets/summary.json silently flips
// every re-imported report to allure2-report — this test is the
// tripwire. internal/reports is committed-stable: imported as a library
// here, never modified by this change.
import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/reports"
	"github.com/burgdev/testorama/internal/storage"
)

// TestSynthesizedReportRoundTripsAsAllure3: fixture testRun → real ingest
// pipeline → Synthesizer.Build → static HTTP server over Snapshot.Data +
// AttachmentLive → ImportURL with NO forced format. The classifier must
// land on allure3-report, and the results must survive the trip through
// the model layer.
func TestSynthesizedReportRoundTripsAsAllure3(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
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

	// The committed allure2 fixture (login passed + checkout failed +
	// checkout retry passed + one screenshot attachment).
	fixDir := filepath.Join("..", "ingest", "testdata", "allure2")
	entries, err := os.ReadDir(fixDir)
	if err != nil {
		t.Fatalf("read fixture dir: %v", err)
	}
	var files []ingest.FileInput
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		data, err := os.ReadFile(filepath.Join(fixDir, e.Name())) //nolint:gosec // G304: the committed ingest fixture (../ingest/testdata/allure2) joined with e.Name(), a directory entry's own single-segment name from the ReadDir above (fix-lint-gosec, R-LG-4)
		if err != nil {
			t.Fatalf("read fixture %s: %v", e.Name(), err)
		}
		files = append(files, ingest.FileInput{Name: e.Name(), Content: data})
	}
	res, aerr := svc.IngestBatch(ctx, model.DefaultOrgID, ingest.BatchRequest{
		Project: "roundtrip", ExternalRef: "rt-1", Files: files})
	if aerr != nil {
		t.Fatalf("seed ingest: %d %s", aerr.Status, aerr.Message)
	}
	testRun := res.TestRunID

	// The synthesized tree, served statically: every Snapshot data path,
	// plus attachment bytes through the live blob path (exactly the two
	// surfaces /report/ exposes). Everything else 404s — a static host
	// without listing or shell.
	syn := reports.NewSynthesizer(d, st)
	snap, err := syn.Build(ctx, "", testRun)
	if err != nil {
		t.Fatalf("build snapshot: %v", err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := strings.TrimPrefix(r.URL.Path, "/")
		if strings.HasPrefix(p, "data/attachments/") {
			base := path.Base(p)
			hash := strings.TrimSuffix(base, path.Ext(base))
			if rc, _, err := syn.AttachmentLive(ctx, testRun, hash); err == nil {
				defer rc.Close()
				w.Header().Set("Content-Type", "application/octet-stream")
				_, _ = io.Copy(w, rc)
				return
			}
			http.NotFound(w, r)
			return
		}
		data, derr := snap.Data(p)
		if derr != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(data) //nolint:gosec // G705: the test's own httptest server answering snap.Data, the snapshot's own JSON, as application/json to the test's own client (fix-lint-gosec, R-LG-8)
	}))
	t.Cleanup(srv.Close)

	// The classification invariant, pinned directly: the synthesized
	// tree answers test-results.json and NOT widgets/summary.json. If a
	// synthesizer change breaks this, say so before the import does.
	for p, want := range map[string]bool{
		"test-results.json":    true,  // allure3 static marker
		"widgets/summary.json": false, // allure2 marker — MUST stay absent
		"data/suites.json":     false, // allure2 case index
		"data/test-cases.json": false, // allure2 case index
		"data/timeline.json":   false, // allure2 case index
	} {
		_, derr := snap.Data(p)
		if got := derr == nil; got != want {
			t.Fatalf("synthesized tree drift: %s served=%v, want %v "+
				"(classification markers moved — re-check sniff order)", p, got, want)
		}
	}

	out, err := NewRegistry().ImportURL(ctx, srv.URL+"/", "", Options{})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if out.Report.Format != IDAllure3Report {
		t.Fatalf("format = %s, want %s (a synthesizer drift flipped the "+
			"classification markers)", out.Report.Format, IDAllure3Report)
	}
	// Every attempt round-trips: 2 latest (index) + 1 retry (its own
	// file, still served on static hosts).
	if out.Report.Results != 3 {
		t.Fatalf("results = %d, want 3; files: %v", out.Report.Results, fileNames(out))
	}
	// The screenshot's bytes round-trip through the attachment link.
	if out.Report.Attachments != 1 {
		t.Fatalf("attachments = %d, want 1; warnings: %v",
			out.Report.Attachments, out.Report.Warnings)
	}
	// Environment widget → environment.properties.
	fileByName(t, out, "environment.properties")

	// Results landed: the batch re-enters the same ingest lane with
	// counters matching the source run (latest attempt passed checkout).
	// No executor.json round-trips (the synthesizer serves data files,
	// not the shell) — the ref names the testRun, as any re-import
	// caller would.
	svc2 := newIngestService(t)
	res2, aerr := svc2.IngestBatch(ctx, model.DefaultOrgID, ingest.BatchRequest{
		Project: "roundtrip-2", ExternalRef: "rt-2", Files: out.Files})
	if aerr != nil {
		t.Fatalf("IngestBatch: %d %s", aerr.Status, aerr.Message)
	}
	if !res2.Created || res2.Counts.Total != 2 || res2.Counts.Passed != 2 {
		t.Fatalf("round-tripped counters = %+v (want 2 total, 2 passed)", res2.Counts)
	}
	if res2.Counts.Flaky != 1 || res2.Verdict != "passed" {
		t.Fatalf("retry chain lost: %+v verdict=%s", res2.Counts, res2.Verdict)
	}
}
