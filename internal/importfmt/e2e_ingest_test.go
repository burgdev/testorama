package importfmt

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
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

// genMultiBatchResultsDir writes n hex-id allure2 result files plus an
// environment.properties into dir. Every hex id (00000000…) sorts
// BEFORE "environment.properties", so the walker's file order puts the
// env file in the LAST batch — the owner-shape multi-batch layout.
func genMultiBatchResultsDir(t *testing.T, dir string, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		id := fmt.Sprintf("%08x-aaaa-bbbb-cccc-dddddddddddd", i)
		body := fmt.Sprintf(`{"uuid":%q,"historyId":"h%d","name":"case %d","fullName":"gen.case%d","status":"passed","start":%d,"stop":%d}`,
			id, i, i, i, 1700000000000+i, 1700000001000+i)
		if err := os.WriteFile(filepath.Join(dir, id+"-result.json"), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "environment.properties"),
		[]byte("URL=https://example\nBROWSER=chrome\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

// TestMultiBatchImportKeepsFileProperties pins the multi-batch property
// law end to end (the owner's raw-results shape): a 600-result directory
// streams as 3 sink batches with environment.properties in a LATER batch
// (hex-named result files sort first), every batch landing through the
// real ingest path like the server's import runner does (run bound after
// the first batch, live throughout, explicit finish at the end). File
// properties must land from EVERY batch — the idempotent source=file
// upsert (DO UPDATE) in the ingest commit — never only from the minting
// batch. The same law is pinned for the generated-report walker, whose
// widgets-derived environment.properties always rides the FINAL batch
// (records emit first, widgets last).
func TestMultiBatchImportKeepsFileProperties(t *testing.T) {
	newSvc := func(t *testing.T) (*ingest.Service, *db.DB) {
		t.Helper()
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
		return ingest.NewService(d, st, ingest.Options{AutoCreateProjects: true}), d
	}

	for _, tc := range []struct {
		name   string
		format string
		build  func(t *testing.T, dir string)
	}{
		{
			name:   "raw-results",
			format: IDAllureResults,
			build: func(t *testing.T, dir string) {
				genMultiBatchResultsDir(t, dir, 600)
			},
		},
		{
			name:   "generated-report",
			format: IDAllure3Report,
			build: func(t *testing.T, dir string) {
				// 600 a3 records; the environment widget converts to
				// environment.properties AFTER every record — final batch.
				if err := os.MkdirAll(filepath.Join(dir, "data", "test-results"), 0o750); err != nil {
					t.Fatal(err)
				}
				if err := os.MkdirAll(filepath.Join(dir, "widgets"), 0o750); err != nil {
					t.Fatal(err)
				}
				for i := 0; i < 600; i++ {
					id := fmt.Sprintf("%08x-aaaa-bbbb-cccc-dddddddddddd", i)
					body := fmt.Sprintf(`{"id":%q,"name":"case %d","fullName":"gen.case%d","historyId":"h%d","status":"passed","start":%d,"stop":%d}`,
						id, i, i, i, 1700000000000+i, 1700000001000+i)
					if err := os.WriteFile(filepath.Join(dir, "data", "test-results", id+".json"), []byte(body), 0o600); err != nil {
						t.Fatal(err)
					}
				}
				if err := os.WriteFile(filepath.Join(dir, "widgets", "allure_environment.json"),
					[]byte(`[{"name":"URL","values":["https://example"]},{"name":"BROWSER","values":["chrome"]}]`), 0o600); err != nil {
					t.Fatal(err)
				}
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			tc.build(t, dir)
			srv := httptest.NewServer(http.FileServer(http.Dir(dir)))
			t.Cleanup(srv.Close)

			svc, d := newSvc(t)
			reg := NewRegistry()
			ctx := context.Background()

			var batches, envBatch int
			var runID string
			_, err := reg.StreamURL(ctx, srv.URL+"/", "", Options{}, StreamConfig{}, nil,
				func(bctx context.Context, b *StreamBatch) error {
					batches++
					for _, f := range b.Files {
						if f.Name == "environment.properties" {
							envBatch = b.Index
						}
					}
					res, aerr := svc.IngestBatch(bctx, model.DefaultOrgID, ingest.BatchRequest{
						Project:     "e2e",
						TestRunID:   runID, // late binding: set after the first batch
						ExternalRef: "multibatch#1",
						Live:        true, // the finish is the runner's, after the last batch
						Files:       b.Files,
					})
					if aerr != nil {
						t.Fatalf("IngestBatch %d: %d %s", b.Index, aerr.Status, aerr.Message)
					}
					if runID == "" {
						runID = res.TestRunID
					}
					return nil
				})
			if err != nil {
				t.Fatalf("stream: %v", err)
			}
			if batches < 2 {
				t.Fatalf("expected a multi-batch import (256-file default batches), got %d batches", batches)
			}
			if envBatch == 0 || envBatch == 1 {
				t.Fatalf("environment.properties landed in batch %d — the fixture shape requires a LATER batch", envBatch)
			}
			if _, ferr := svc.FinishTestRun(ctx, model.DefaultOrgID, "e2e", runID, "implicit-batch", nil); ferr != nil && ferr.Status != http.StatusConflict {
				t.Fatalf("finish: %d %s", ferr.Status, ferr.Message)
			}

			rows, qerr := d.Read.QueryContext(ctx, d.Rebind(
				`SELECT key, source FROM testrun_properties WHERE testrun_id = ?`), runID)
			if qerr != nil {
				t.Fatal(qerr)
			}
			defer rows.Close()
			props := map[string]string{}
			for rows.Next() {
				var k, src string
				if err := rows.Scan(&k, &src); err != nil {
					t.Fatal(err)
				}
				props[k] = src
			}
			for _, key := range []string{"URL", "BROWSER"} {
				if src, ok := props[key]; !ok || src != "file" {
					t.Fatalf("later-batch environment property %s lost or wrong source (props=%v)", key, props)
				}
			}
		})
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
