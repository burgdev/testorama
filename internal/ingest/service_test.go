// Service-level observability regressions (add-observability review
// fixes): a bare-constructor service (no AttachMetrics — nil
// Options.Metrics) must be unmetered, never panicking, and the ingest
// stage spans must cover the real work (emit = event/outbox emission;
// the attachment blob pass is its own stage).
package ingest

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/storage"
	"github.com/burgdev/testorama/internal/testutil/dbtemplate"
)

// newBareService boots a real SQLite + fs service with NO metrics wired —
// exactly the bare-constructor shape tests and embedders hit. Its database
// is a copy of the template the binary migrated once (openspec
// add-db-template-fixture, design 2), opened through db.Open with no
// Migrate: as fresh a database as the Migrate it replaces left.
func newBareService(t *testing.T) *Service {
	t.Helper()
	return newBareServiceOver(t, nil)
}

// newBareServiceOver is newBareService with the storage wrapped by wrap
// BEFORE the service is built (the ledger-aware door is built over the
// store the service is given: a wrapper swapped in afterwards would not
// sit under the door).
func newBareServiceOver(t *testing.T, wrap func(storage.Storage) storage.Storage) *Service {
	t.Helper()
	dir := t.TempDir()
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+dbtemplate.Copy(t, dir, "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	fs, err := storage.NewFS(filepath.Join(dir, "objects"))
	if err != nil {
		t.Fatalf("open storage: %v", err)
	}
	var st storage.Storage = fs
	if wrap != nil {
		st = wrap(st)
	}
	return NewService(d, st, Options{AutoCreateProjects: true})
}

// fixtureFiles loads committed allure2 result fixtures plus one
// unparsable result file (parse error → quarantine → a standalone
// ingest.quarantine event emission, so the emit path is exercised).
func fixtureFiles(t *testing.T) []FileInput {
	t.Helper()
	names := []string{"00-login-passed-result.json", "01-checkout-failed-result.json"}
	files := make([]FileInput, 0, len(names)+1)
	for _, n := range names {
		data, err := os.ReadFile(filepath.Join("testdata", "allure2", n)) //nolint:gosec // G304: the test's own committed fixture: testdata/allure2 joined with a name from the test's own list (fix-lint-gosec, R-LG-4)
		if err != nil {
			t.Fatalf("read fixture: %v", err)
		}
		files = append(files, FileInput{Name: n, Content: data})
	}
	return append(files, FileInput{Name: "bad-result.json", Content: []byte("{not json")})
}

func uploadBatch(t *testing.T, s *Service) *BatchResult {
	t.Helper()
	res, aerr := s.IngestBatch(context.Background(), model.DefaultOrgID, BatchRequest{
		Project: "proj", ExternalRef: "ci#1", Files: fixtureFiles(t),
	})
	if aerr != nil {
		t.Fatalf("IngestBatch: %d %s (%s)", aerr.Status, aerr.Message, aerr.Code)
	}
	return res
}

// TestServiceNilMetricsDoesNotPanic: Options.Metrics == nil (never wired
// through AttachMetrics) must mean unmetered — the batch counters
// (deferred duration + outcome), the per-format results counter and the
// quarantined-outcome counter all touch the metrics plane and used to
// nil-dereference (F1).
func TestServiceNilMetricsDoesNotPanic(t *testing.T) {
	s := newBareService(t)
	if s.opt.Metrics != nil {
		t.Fatal("test harness: bare constructor wired metrics")
	}
	res := uploadBatch(t, s) // panicked before the fix
	quarantined := false
	for _, o := range res.Files {
		if o.Status == OutcomeQuarantined {
			quarantined = true
		}
	}
	if !quarantined {
		t.Fatal("bad-result.json was not quarantined; the emit/quarantine path went uncovered")
	}
}

// TestIngestSpanStages: the emit stage span wraps the standalone event
// emission (outbox writes), and the attachment pass carries its own stage
// name — after the swap (F4) the emit span must exist separately from and
// end before the attachments span starts.
func TestIngestSpanStages(t *testing.T) {
	rec := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(rec))
	prev := otel.GetTracerProvider()
	otel.SetTracerProvider(tp)
	t.Cleanup(func() { otel.SetTracerProvider(prev) })

	s := newBareService(t)
	uploadBatch(t, s)

	byName := map[string]sdktrace.ReadOnlySpan{}
	names := []string{}
	for _, sp := range rec.Ended() {
		if _, dup := byName[sp.Name()]; !dup {
			names = append(names, sp.Name())
		}
		byName[sp.Name()] = sp
	}
	for _, want := range []string{
		"testorama.ingest.batch", "testorama.ingest.parse",
		"testorama.ingest.store", "testorama.ingest.emit",
		"testorama.ingest.attachments",
	} {
		if _, ok := byName[want]; !ok {
			t.Errorf("span %q missing from %v", want, names)
		}
	}
	emit, att := byName["testorama.ingest.emit"], byName["testorama.ingest.attachments"]
	if emit == nil || att == nil {
		t.Fatal("emit/attachments spans missing; cannot check ordering")
	}
	// emit covers the outbox writes (pre-attachment stage), so it must not
	// overlap the attachments pass: it ends no later than attachments
	// starts (equal timestamps allowed — clocks are monotonic but the
	// spans are adjacent).
	if emit.EndTime().After(att.StartTime()) {
		t.Errorf("emit span (ends %s) outlives the attachments span start (%s) — emit must wrap the event emission, not the blob pass",
			emit.EndTime().Format(time.RFC3339Nano), att.StartTime().Format(time.RFC3339Nano))
	}
}

// TestIngestSameBatchRetriesOrderByTime: within one batch, a case's
// attempts must be chained by EXECUTION time (start, stop), not by batch
// file order — seq assignment, the retry chain (retry_of/is_latest) and
// the de-duplicated verdict all follow it. A same-batch rerun whose
// filename sorts FIRST alphabetically must still win as the newest
// attempt when its timestamps are newer (the old file-order chain let the
// later-processed file steal "latest" from the attempt it superseded).
func TestIngestSameBatchRetriesOrderByTime(t *testing.T) {
	s := newBareService(t)
	mk := func(name, status string, start, stop int64) FileInput {
		return FileInput{Name: name, Content: []byte(fmt.Sprintf(
			`{"historyId":"hist-order","name":"order case","fullName":"Suite.order case","status":%q,"start":%d,"stop":%d}`,
			status, start, stop))}
	}
	// aa-new-result.json sorts (and is staged) FIRST but carries the NEWER
	// attempt; zz-old-result.json stages LAST with the OLDER attempt.
	res, aerr := s.IngestBatch(context.Background(), model.DefaultOrgID, BatchRequest{
		Project: "proj", ExternalRef: "ci#1",
		Files: []FileInput{mk("aa-new-result.json", "failed", 2000, 2500), mk("zz-old-result.json", "passed", 1000, 1500)},
	})
	if aerr != nil {
		t.Fatalf("IngestBatch: %d %s (%s)", aerr.Status, aerr.Message, aerr.Code)
	}
	_ = res

	var cntFailed, cntPassed, cntFlaky int
	if err := s.db.Read.QueryRowContext(context.Background(), s.db.Rebind(
		`SELECT cnt_failed, cnt_passed, cnt_flaky FROM testruns WHERE id = ?`), res.TestRunID).Scan(
		&cntFailed, &cntPassed, &cntFlaky); err != nil {
		t.Fatalf("testRun counters: %v", err)
	}
	if cntFailed != 1 || cntPassed != 0 {
		t.Errorf("verdict counters = failed %d passed %d, want 1/0 — the NEWER (failed) attempt is authoritative", cntFailed, cntPassed)
	}
	if cntFlaky != 1 {
		t.Errorf("flaky = %d, want 1 (attempts disagree)", cntFlaky)
	}

	type row struct {
		filename string
		status   string
		seq      int64
		retryOf  string
	}
	var rows []row
	r, err := s.db.Read.QueryContext(context.Background(), s.db.Rebind(
		`SELECT filename, status, seq, retry_of FROM test_results WHERE testrun_id = ? ORDER BY seq`), res.TestRunID)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	for r.Next() {
		var x row
		if err := r.Scan(&x.filename, &x.status, &x.seq, &x.retryOf); err != nil {
			t.Fatal(err)
		}
		rows = append(rows, x)
	}
	if err := r.Err(); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("results = %d, want 2", len(rows))
	}
	if rows[0].filename != "zz-old-result.json" || rows[0].status != "passed" {
		t.Errorf("oldest attempt = %s (%s), want zz-old-result.json (passed) at the lowest seq", rows[0].filename, rows[0].status)
	}
	if rows[1].filename != "aa-new-result.json" || rows[1].status != "failed" {
		t.Errorf("newest attempt = %s (%s), want aa-new-result.json (failed) at the highest seq", rows[1].filename, rows[1].status)
	}
	// The retry chain follows execution time: the newer attempt retries
	// the older one, and is_latest marks the newer one.
	if rows[1].retryOf == "" {
		t.Error("the newer attempt must chain (retry_of) onto the older one")
	}
	var latest string
	if err := s.db.Read.QueryRowContext(context.Background(), s.db.Rebind(
		`SELECT filename FROM test_results WHERE testrun_id = ? AND is_latest = 1`), res.TestRunID).Scan(&latest); err != nil {
		t.Fatalf("latest row: %v", err)
	}
	if latest != "aa-new-result.json" {
		t.Errorf("is_latest = %s, want aa-new-result.json (newer execution)", latest)
	}
}

// TestIngestFilePropsReuploadUpdates: environment.properties re-uploads
// must UPDATE source=file testRun properties in place (ON CONFLICT DO
// UPDATE). A CI retry reusing the testRun ref re-sends the file with the
// new ci.exit_code — with DO NOTHING the testRun kept attempt 1's value
// forever, so the retry's real outcome never showed in property filters.
func TestIngestFilePropsReuploadUpdates(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()
	envProps := func(exit string) FileInput {
		return FileInput{Name: "environment.properties",
			Content: []byte("ci.exit_code=" + exit + "\nci.duration_ms=42000\n")}
	}
	upload := func(f FileInput) *BatchResult {
		t.Helper()
		res, aerr := s.IngestBatch(ctx, model.DefaultOrgID, BatchRequest{
			Project: "proj", ExternalRef: "ci-retry#7", Files: []FileInput{f},
		})
		if aerr != nil {
			t.Fatalf("IngestBatch: %d %s (%s)", aerr.Status, aerr.Message, aerr.Code)
		}
		return res
	}

	// Attempt 1 fails (exit 7); attempt 2 (same ref) passes (exit 0).
	res1 := upload(envProps("7"))
	res2 := upload(envProps("0"))
	if res2.TestRunID != res1.TestRunID {
		t.Fatalf("same external ref reused testRun %s, got %s", res1.TestRunID, res2.TestRunID)
	}

	propValue := func(key, source string) string {
		t.Helper()
		var v string
		if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
			`SELECT value FROM testrun_properties WHERE testrun_id = ? AND key = ? AND source = ?`),
			res1.TestRunID, key, source).Scan(&v); err != nil {
			t.Fatalf("testrun_property %s (%s): %v", key, source, err)
		}
		return v
	}
	if got := propValue("ci.exit_code", "file"); got != "0" {
		t.Errorf("ci.exit_code after re-upload = %q, want \"0\" (attempt 2 supersedes attempt 1)", got)
	}
	if got := propValue("ci.duration_ms", "file"); got != "42000" {
		t.Errorf("ci.duration_ms after re-upload = %q, want the fresh value", got)
	}

	// One row per (testRun, key, source): the update must not duplicate.
	var n int
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) FROM testrun_properties WHERE testrun_id = ? AND key = 'ci.exit_code'`),
		res1.TestRunID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Errorf("ci.exit_code rows = %d, want 1", n)
	}
}

// TestVirtualPrefixNoLongerReserved: the vp_ reserved-id guard RETIRED
// with the orgs-tenancy schema (design rule 6: virtual projects are
// projects rows with kind='virtual' — kind is the discriminator, not an
// id shape). A vp_-named id is now an ordinary (if awkward) project id;
// writes to STORED virtual projects are refused by the kind check on the
// query/auth plane, which is where the guard always belonged.
func TestVirtualPrefixNoLongerReserved(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()
	_, aerr := s.IngestBatch(ctx, model.DefaultOrgID, BatchRequest{
		Project: "vp_shadow", ExternalRef: "ci#1", Files: fixtureFiles(t),
	})
	if aerr != nil {
		t.Fatalf("vp_-shaped ids are ordinary project ids now: %v", aerr)
	}
	var kind string
	if err := s.db.Read.QueryRowContext(ctx,
		`SELECT kind FROM projects WHERE id = 'vp_shadow'`).Scan(&kind); err != nil {
		t.Fatalf("read project kind: %v", err)
	}
	if kind != "real" {
		t.Fatalf("kind = %q, want real", kind)
	}
}
