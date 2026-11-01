// Service-level observability regressions (add-observability review
// fixes): a bare-constructor service (no AttachMetrics — nil
// Options.Metrics) must be unmetered, never panicking, and the ingest
// stage spans must cover the real work (emit = event/outbox emission;
// the attachment blob pass is its own stage).
package ingest

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/storage"
)

// newBareService boots a real SQLite + fs service with NO metrics wired —
// exactly the bare-constructor shape tests and embedders hit.
func newBareService(t *testing.T) *Service {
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
		data, err := os.ReadFile(filepath.Join("testdata", "allure2", n))
		if err != nil {
			t.Fatalf("read fixture: %v", err)
		}
		files = append(files, FileInput{Name: n, Content: data})
	}
	return append(files, FileInput{Name: "bad-result.json", Content: []byte("{not json")})
}

func uploadBatch(t *testing.T, s *Service) *BatchResult {
	t.Helper()
	res, aerr := s.IngestBatch(context.Background(), BatchRequest{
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
