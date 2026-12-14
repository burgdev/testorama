package obs

import (
	"context"
	"errors"
	"io"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/storage"
)

func TestCappedVecDropsBeyondCap(t *testing.T) {
	m := NewMetrics(nil, 4)
	for i := 0; i < 6; i++ {
		m.IngestResults.Inc("proj", string(rune('a'+i)))
	}
	if got := testutil.CollectAndCount(m.IngestResults.vec); got != 4 {
		t.Fatalf("live series = %d, want the cap 4", got)
	}
	if got := testutil.ToFloat64(m.seriesCapped.WithLabelValues("testorama_ingest_results_total")); got != 2 {
		t.Fatalf("capped_total = %v, want 2 dropped tuples", got)
	}
	// Re-touching an ADMITTED tuple must not count as a new drop.
	m.IngestResults.Inc("proj", "a")
	if got := testutil.ToFloat64(m.seriesCapped.WithLabelValues("testorama_ingest_results_total")); got != 2 {
		t.Fatalf("capped_total changed on admitted tuple: %v", got)
	}
}

func TestCapSharedAcrossMetrics(t *testing.T) {
	// The cap is GLOBAL (one 20k budget for the whole plane, spec 11):
	// metric A exhausting it leaves nothing for metric B.
	m := NewMetrics(nil, 3)
	m.IngestUploads.Inc("p1", "ok")
	m.IngestUploads.Inc("p2", "ok")
	m.IngestUploads.Inc("p3", "ok")
	m.IngestBatchDur.Observe(0.1, "p4") // 4th tuple globally → dropped
	if got := testutil.ToFloat64(m.seriesCapped.WithLabelValues("testorama_ingest_batch_duration_seconds")); got != 1 {
		t.Fatalf("cross-metric drop not counted: %v", got)
	}
	if got := testutil.CollectAndCount(m.IngestBatchDur.vec); got != 0 {
		t.Fatalf("histogram admitted past the global cap: %d series", got)
	}
}

func TestDefaultCapIsTwentyThousand(t *testing.T) {
	if DefaultMaxSeries != 20000 {
		t.Fatalf("DefaultMaxSeries = %d, want 20000 (spec 11)", DefaultMaxSeries)
	}
	m := NewMetrics(nil, 0) // 0 → default
	if m.MaxSeries() != DefaultMaxSeries {
		t.Fatalf("MaxSeries = %d, want default", m.MaxSeries())
	}
	// Drive exactly one tuple past the default cap: the 20001st distinct
	// label set drops and raises the warning series. No scrape needed —
	// this is the spec's "promote a property beyond 20k series" path at
	// the default threshold.
	for i := 0; i < DefaultMaxSeries+1; i++ {
		m.IngestResults.Inc("p", itoa(i))
	}
	if m.ActiveSeries() != DefaultMaxSeries {
		t.Fatalf("active = %d, want exactly the cap", m.ActiveSeries())
	}
	if got := testutil.ToFloat64(m.seriesCapped.WithLabelValues("testorama_ingest_results_total")); got != 1 {
		t.Fatalf("capped_total = %v, want 1", got)
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

func TestNilSafety(t *testing.T) {
	var m *Metrics
	m.TestRunFinished("p", 1)
	m.StorageOp("fs", "get", nil)
	m.StorageOp("fs", "get", errors.New("x"))
	m.AuditAction("key.create")
	m.JobFinishedEvent("gc", "ok", 1.5)
	var c *CappedCounterVec
	c.Inc("p")
	var h *CappedHistogramVec
	h.Observe(1, "p")
	var g *CappedGaugeVec
	g.Set(1, "p")
	g.Add(1, "p")
}

type stubStore struct{ err error }

func (s *stubStore) Put(context.Context, string, io.Reader) (storage.Object, error) {
	return storage.Object{}, s.err
}
func (s *stubStore) PutIfAbsent(context.Context, string, io.Reader) (storage.Object, bool, error) {
	return storage.Object{}, false, s.err
}
func (s *stubStore) Get(context.Context, string) (io.ReadCloser, error) { return nil, s.err }
func (s *stubStore) Exists(context.Context, string) (bool, error)       { return false, s.err }
func (s *stubStore) Delete(context.Context, string) error               { return s.err }
func (s *stubStore) List(context.Context, string) ([]storage.Object, error) {
	return nil, s.err
}

func TestMeteredStoreCounts(t *testing.T) {
	m := NewMetrics(nil, 0)
	ms := NewMeteredStore(&stubStore{err: errors.New("boom")}, "s3", m)
	if _, err := ms.Exists(context.Background(), "k"); err == nil {
		t.Fatal("expected pass-through error")
	}
	if got := testutil.ToFloat64(m.StorageOps.vec.WithLabelValues("s3", "exists", "error")); got != 1 {
		t.Fatalf("error outcome not counted: %v", got)
	}
	ms2 := NewMeteredStore(&stubStore{}, "fs", nil) // nil metrics = transparent
	if ok, err := ms2.Exists(context.Background(), "k"); err != nil || ok {
		t.Fatalf("nil-metrics store not transparent: %v %v", ok, err)
	}
}

func TestUpGaugeAndRegistry(t *testing.T) {
	m := NewMetrics(nil, 0)
	if got := testutil.ToFloat64(m.up); got != 1 {
		t.Fatalf("testorama_up = %v, want 1", got)
	}
	var _ prometheus.Registerer = m.Registry()
}

func TestTestRunFinishedAndStorageOp(t *testing.T) {
	m := NewMetrics(nil, 0)
	m.TestRunFinished("p", 12.5)
	if got := testutil.CollectAndCount(m.TestRunDur.vec); got != 1 {
		t.Fatalf("duration histogram series = %d, want 1", got)
	}
	if got := testutil.ToFloat64(m.StorageOps.vec.WithLabelValues("fs", "put", "ok")); got != 0 {
		t.Fatalf("unexpected storage op counted: %v", got)
	}
}

// --- OTel knobs ------------------------------------------------------------

func TestNormalizeOTelEndpoint(t *testing.T) {
	cases := []struct {
		in, want string
		wantErr  bool
	}{
		{"", "", false},
		{"off", "", false},
		{" off ", "", false},
		{"otel://collector:4317", "collector:4317", false},
		{"http://collector:4317", "", true},
		{"otel://", "", true},
		{"otel://noport", "", true},
	}
	for _, c := range cases {
		got, err := NormalizeOTelEndpoint(c.in)
		if c.wantErr {
			if err == nil {
				t.Errorf("NormalizeOTelEndpoint(%q) = %q, want error", c.in, got)
			}
			continue
		}
		if err != nil || got != c.want {
			t.Errorf("NormalizeOTelEndpoint(%q) = %q, %v; want %q", c.in, got, err, c.want)
		}
	}
	if OTelEnabled("") || OTelEnabled("off") || !OTelEnabled("otel://c:1") {
		t.Fatal("OTelEnabled misclassifies endpoint values")
	}
}

// --- readiness ---------------------------------------------------------------

func TestReadinessChecks(t *testing.T) {
	dir := t.TempDir()
	d, err := db.Open(context.Background(), "sqlite://"+dir+"/t.db")
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if err := d.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}

	// Healthy: all four checks ok.
	rd := Readiness{DB: d, Store: &stubStore{}}
	res, ok := rd.Check(context.Background())
	if !ok || len(res) != 4 {
		t.Fatalf("healthy verdict = %v, %v", ok, res)
	}

	// Storage unreachable → storage fails with the reason, everything else
	// stays diagnosable.
	rd = Readiness{DB: d, Store: &stubStore{err: errors.New("unreachable")}}
	res, ok = rd.Check(context.Background())
	if ok {
		t.Fatal("unreachable storage must fail readiness")
	}
	var found bool
	for _, c := range res {
		if c.Check == CheckStorage && c.Status == "fail" && c.Reason == ReasonStorageProbe {
			found = true
		}
		if c.Check == CheckDB && c.Status != "ok" {
			t.Fatalf("db check dragged down by storage: %+v", c)
		}
	}
	if !found {
		t.Fatalf("storage reason code missing: %+v", res)
	}

	// Config drift → config check fails.
	rd = Readiness{DB: d, Store: &stubStore{}, ConfigDrift: func() error { return errors.New("yaml") }}
	if _, ok := rd.Check(context.Background()); ok {
		t.Fatal("config drift must fail readiness")
	}

	// Closed DB → db-ping fails (readiness must see it; liveness stays a
	// process-only signal — see /healthz).
	_ = d.Read.Close()
	_ = d.Write.Close()
	rd = Readiness{DB: d, Store: &stubStore{}}
	res, ok = rd.Check(context.Background())
	if ok {
		t.Fatal("closed db must fail readiness")
	}
	if res[0].Check != CheckDB || res[0].Reason != ReasonDBPing {
		t.Fatalf("db reason = %+v", res[0])
	}
}

func TestMigrationsBehindBinary(t *testing.T) {
	// A database whose applied goose version is below the binary's
	// embedded latest must fail readiness with migrations-behind-binary.
	dir := t.TempDir()
	d, err := db.Open(context.Background(), "sqlite://"+dir+"/t.db")
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if _, err := d.Write.ExecContext(context.Background(),
		`CREATE TABLE goose_db_version (id INTEGER PRIMARY KEY AUTOINCREMENT,
		 version_id INTEGER, is_applied INTEGER, tstamp TEXT)`); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write.ExecContext(context.Background(),
		`INSERT INTO goose_db_version (version_id, is_applied, tstamp) VALUES (1, 1, 'x')`); err != nil {
		t.Fatal(err)
	}
	rd := Readiness{DB: d, Store: &stubStore{}}
	res, ok := rd.Check(context.Background())
	if ok {
		t.Fatal("stale migrations must fail readiness")
	}
	var found bool
	for _, c := range res {
		if c.Check == CheckMigrations && c.Reason != "" &&
			(len(c.Reason) >= len(ReasonMigrationsOld)) && c.Reason[:len(ReasonMigrationsOld)] == ReasonMigrationsOld {
			found = true
		}
	}
	if !found {
		t.Fatalf("migration reason missing: %+v", res)
	}
}
