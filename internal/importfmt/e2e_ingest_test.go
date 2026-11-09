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
	"github.com/burgdev/testorama/internal/storage"
	"github.com/burgdev/testorama/internal/units"
)

// newIngestService boots a real ingest pipeline (SQLite + fs storage),
// exactly the bare-service shape the server uses.
func newIngestService(t *testing.T) *ingest.Service {
	t.Helper()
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
	return ingest.NewService(d, st, ingest.Options{AutoCreateProjects: true})
}

// TestIdempotentDoubleImportModelLayer: importing the SAME location twice
// must reproduce identical file identities — the existing idempotent upserts
// dedupe (every second-batch file a noop), counts stay put, no duplicate
// rows (openspec D6 / remote-import spec: same URL twice).
func TestIdempotentDoubleImportModelLayer(t *testing.T) {
	for _, tc := range []struct {
		name string
		dir  string
	}{
		{"report", "testdata/report"},
		{"report-legacy", "testdata/report-legacy"},
		{"results", "testdata/results"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.FileServer(http.Dir(tc.dir)))
			t.Cleanup(srv.Close)
			svc := newIngestService(t)
			reg := NewRegistry()
			ctx := context.Background()

			importOnce := func() *ingest.BatchResult {
				out, err := reg.ImportURL(ctx, srv.URL+"/", "", Options{})
				if err != nil {
					t.Fatalf("import: %v", err)
				}
				res, aerr := svc.IngestBatch(ctx, model.DefaultOrgID, ingest.BatchRequest{
					Project: "e2e", // external ref comes from the batch's executor.json
					Files:   out.Files,
				})
				if aerr != nil {
					t.Fatalf("IngestBatch: %d %s", aerr.Status, aerr.Message)
				}
				return res
			}

			first := importOnce()
			second := importOnce()

			if !first.Created {
				t.Fatal("first import should create the testRun")
			}
			if second.Created {
				t.Fatal("second import must reuse the testRun")
			}
			if first.TestRunID != second.TestRunID {
				t.Fatalf("testRun drifted: %s → %s", first.TestRunID, second.TestRunID)
			}
			// Every re-uploaded file is an identical no-op (deduped).
			noops, stored := 0, 0
			for _, f := range second.Files {
				switch f.Status {
				case ingest.OutcomeNoop:
					noops++
				case ingest.OutcomeStored:
					stored++
				default:
					t.Fatalf("second import file %q: unexpected status %q", f.Filename, f.Status)
				}
			}
			if stored != 0 || noops != len(second.Files) {
				t.Fatalf("second import: %d noop, %d stored — want all noop (deduped)", noops, stored)
			}
			// Counts identical (no double-counted results).
			if first.Counts != second.Counts {
				t.Fatalf("counts drifted: %+v → %+v", first.Counts, second.Counts)
			}
		})
	}
}

// TestReportImportVerdictAtModelLayer pins what the GENUINE report fixture
// produces after the model layer's retry chaining: the flaky test's LATEST
// attempt passed while its hidden earlier attempt failed (flaky, passed);
// login-with-steps failed; broken-with-exception broken; nested-steps
// passed. The per-step and fixture-level attachment bytes link to results.
func TestReportImportVerdictAtModelLayer(t *testing.T) {
	srv := httptest.NewServer(http.FileServer(http.Dir("testdata/report")))
	t.Cleanup(srv.Close)
	svc := newIngestService(t)
	reg := NewRegistry()
	ctx := context.Background()

	out, err := reg.ImportURL(ctx, srv.URL+"/", "", Options{})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	res, aerr := svc.IngestBatch(ctx, model.DefaultOrgID, ingest.BatchRequest{Project: "e2e", Files: out.Files})
	if aerr != nil {
		t.Fatalf("IngestBatch: %d %s", aerr.Status, aerr.Message)
	}
	if res.Counts.Total != 4 || res.Counts.Passed != 2 || res.Counts.Failed != 1 || res.Counts.Broken != 1 {
		t.Fatalf("counts: %+v (flaky case's LATEST attempt is the passed one)", res.Counts)
	}
	if res.Counts.Flaky != 1 {
		t.Fatalf("flaky = %d, want 1 (retry attempts disagreed)", res.Counts.Flaky)
	}
	if res.Verdict != "failed" {
		t.Fatalf("verdict = %s, want failed", res.Verdict)
	}
	// The external ref resolved from the batch's executor.json widget
	// (buildOrder 7 → shape-job#7): the report import rides the standard
	// testRun-resolution path, no new identity scheme.
	if res.ExternalRef != "shape-job#7" {
		t.Fatalf("externalRef = %q, want shape-job#7", res.ExternalRef)
	}
}

// TestStaticReportEnvironmentExecutorLandInRun pins owner bug 2: a
// static-hosted (no-listing) Allure 2 report import must carry the
// report's environment properties and executor info into the INGESTED
// run — widgets/executors.json → executor.json and
// widgets/environment.json → environment.properties land in the batch,
// and the run's property rows carry both sources (executor-source
// executor facts + file-source environment keys).
func TestStaticReportEnvironmentExecutorLandInRun(t *testing.T) {
	srv := staticServer(t, "testdata/report-static")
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
		t.Fatalf("storage: %v", err)
	}
	svc := ingest.NewService(d, st, ingest.Options{AutoCreateProjects: true})

	reg := NewRegistry()
	out, err := reg.ImportURL(ctx, srv.URL+"/", "", Options{})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	// The batch carries both widget conversions (batch-contents
	// assertion, the report-import harness currency).
	fileByName(t, out, "executor.json")
	tenv := fileByName(t, out, "environment.properties")
	for _, want := range []string{"browser=chromium", "region=eu-1", "suite=shape-capture"} {
		if !strings.Contains(string(tenv.Content), want) {
			t.Fatalf("environment.properties missing %q: %q", want, tenv.Content)
		}
	}

	res, aerr := svc.IngestBatch(ctx, model.DefaultOrgID, ingest.BatchRequest{Project: "e2e", Files: out.Files})
	if aerr != nil {
		t.Fatalf("IngestBatch: %d %s", aerr.Status, aerr.Message)
	}
	// Executor info reached the run: the external ref resolves from the
	// batch's executor.json (array widget, buildOrder 7 → shape-job#7).
	if res.ExternalRef != "shape-job#7" {
		t.Fatalf("externalRef = %q, want shape-job#7", res.ExternalRef)
	}
	props := map[string]string{}
	rows, qerr := d.Read.QueryContext(ctx, d.Rebind(
		`SELECT key, value, source FROM testrun_properties WHERE testrun_id = ?`), res.TestRunID)
	if qerr != nil {
		t.Fatalf("load props: %v", qerr)
	}
	for rows.Next() {
		var k, v, src string
		if err := rows.Scan(&k, &v, &src); err != nil {
			t.Fatal(err)
		}
		props[k+"|"+src] = v
	}
	_ = rows.Close()
	for _, want := range []string{
		"build.name|executor", "build.order|executor", // executor.json widget
		"browser|file", "region|file", "suite|file", // environment.properties
	} {
		if _, ok := props[want]; !ok {
			t.Fatalf("run properties missing %q: %v", want, props)
		}
	}
}

// TestGateValueFromUnitsParseBytes closes the loop the spec describes: the
// CLI/API hand importfmt a units.ParseBytes value as the gate.
func TestGateValueFromUnitsParseBytes(t *testing.T) {
	limit, err := units.ParseBytes("512kb")
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.FileServer(http.Dir("testdata/results")))
	t.Cleanup(srv.Close)
	reg := NewRegistry()
	out, err := reg.ImportURL(context.Background(), srv.URL+"/", "",
		Options{MaxAttachmentBytes: limit})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	// 512kb cap: the 8-byte fixture attachment passes untouched.
	if out.Report.Attachments != 1 || len(out.Report.SkippedAttachments) != 0 {
		t.Fatalf("gate misfired: atts=%d skipped=%+v", out.Report.Attachments, out.Report.SkippedAttachments)
	}
	// Bare number = MB (spec): 0mb → limit 0 means "no gate"; assert the
	// spec shape via ParseBytes itself.
	if v, _ := units.ParseBytes("10"); v != 10<<20 {
		t.Fatalf("bare number must mean MB: %d", v)
	}
}
