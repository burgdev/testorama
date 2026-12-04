package ingest

// transform_tx_test.go — fable B3-03: the transform chain runs BEFORE
// the SQLite write transaction (spec 02's order is an observable order,
// not a lock-holding order). A slow or hung transform is third-party
// code: under the write lock it stalls every write on the instance (the
// db law is one writer, BEGIN IMMEDIATE, max-open-conns=1) and every
// busy restart re-invoked it. A fail-closed abort stores nothing.

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/storage"
	"github.com/burgdev/testorama/internal/testutil/dbtemplate"
)

// newTransformService boots a bare service with the given declared
// chain (newBareService's shape plus Options.Transforms), its database a
// copy of the template the binary migrated once (openspec
// add-db-template-fixture, design 2): db.Open, no Migrate.
func newTransformService(t *testing.T, ts ...Transform) (*Service, *storage.FS, string) {
	t.Helper()
	dir := t.TempDir()
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+dbtemplate.Copy(t, dir, "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	st, err := storage.NewFS(filepath.Join(dir, "objects"))
	if err != nil {
		t.Fatalf("open storage: %v", err)
	}
	s := NewService(d, st, Options{AutoCreateProjects: true, Transforms: ts})
	return s, st, filepath.Join(dir, "objects")
}

func oneResultFile(name string) []FileInput {
	return []FileInput{{
		Name:    name + ".json",
		Content: []byte(`{"historyId":"hist-` + name + `","name":"case ` + name + `","fullName":"Suite.` + name + `","status":"passed"}`),
	}}
}

// blockingTransform parks inside Apply until released.
type blockingTransform struct {
	entered sync.Once
	enter   chan struct{}
	release chan struct{}
}

func (b *blockingTransform) Kind() string    { return "test" }
func (b *blockingTransform) ID() string      { return "blocker" }
func (b *blockingTransform) Version() string { return "1" }
func (b *blockingTransform) Policy() Policy  { return FailOpen }
func (b *blockingTransform) Apply(ctx context.Context, results []model.Result) error {
	b.entered.Do(func() { close(b.enter) })
	<-b.release
	return nil
}

// TestTransformDoesNotHoldWriter: a transform blocked on a channel must
// not stall a concurrent write to an UNRELATED project — the chain runs
// before the transaction, holding no connection and no lock. Two
// services share one SQLite file (the real concurrent-writer shape:
// svc-a carries the blocking chain, svc-b is clean; pre-fix, svc-a's
// in-transaction transform held the FILE write lock and svc-b starved).
func TestTransformDoesNotHoldWriter(t *testing.T) {
	dir := t.TempDir()
	ctx0 := context.Background()
	d, err := db.Open(ctx0, "sqlite://"+dbtemplate.Copy(t, dir, "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	st, err := storage.NewFS(filepath.Join(dir, "objects"))
	if err != nil {
		t.Fatalf("open storage: %v", err)
	}
	blocker := &blockingTransform{enter: make(chan struct{}), release: make(chan struct{})}
	svcA := NewService(d, st, Options{AutoCreateProjects: true, Transforms: []Transform{blocker}})
	svcB := NewService(d, st, Options{AutoCreateProjects: true})

	done := make(chan struct{})
	go func() {
		defer close(done)
		if _, aerr := svcA.IngestBatch(context.Background(), model.DefaultOrgID, BatchRequest{
			Project: "proj-a", ExternalRef: "ci#blocked", Files: oneResultFile("blocked"),
		}); aerr != nil {
			t.Errorf("blocked batch: %d %s (%s)", aerr.Status, aerr.Message, aerr.Code)
		}
	}()

	select {
	case <-blocker.enter:
	case <-time.After(5 * time.Second):
		t.Fatal("transform never ran")
	}

	// The transform is parked NOW. An unrelated project's write (a clean
	// service, its own connection) must complete without waiting for it.
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if _, aerr := svcB.IngestBatch(ctx, model.DefaultOrgID, BatchRequest{
		Project: "proj-b", ExternalRef: "ci#free", Files: oneResultFile("free"),
	}); aerr != nil {
		t.Fatalf("concurrent write stalled behind the transform (the chain must run outside the write transaction): %d %s (%s)",
			aerr.Status, aerr.Message, aerr.Code)
	}

	close(blocker.release)
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("blocked batch never completed after release")
	}
}

// boomTransform fails every Apply under a fail-closed policy.
type boomTransform struct{}

func (boomTransform) Kind() string    { return "test" }
func (boomTransform) ID() string      { return "boom" }
func (boomTransform) Version() string { return "1" }
func (boomTransform) Policy() Policy  { return FailClosed }
func (boomTransform) Apply(ctx context.Context, results []model.Result) error {
	return errors.New("boom")
}

// TestTransformFailClosedStoresNothing: the decided law — a fail-closed
// abort happens BEFORE the transaction, so NOTHING is stored: no run, no
// registry rows, no batch row, not even the append-only raw object (the
// 409 guidance "retry as a unit" is the whole contract).
func TestTransformFailClosedStoresNothing(t *testing.T) {
	s, _, objDir := newTransformService(t, boomTransform{})
	res, aerr := s.IngestBatch(context.Background(), model.DefaultOrgID, BatchRequest{
		Project: "proj-closed", ExternalRef: "ci#closed", Files: oneResultFile("closed"),
	})
	if aerr == nil || aerr.Status != 409 || aerr.Code != "transform-fail-closed" {
		t.Fatalf("want 409 transform-fail-closed, got res=%+v aerr=%+v", res, aerr)
	}
	ctx := context.Background()
	for _, q := range []struct {
		what, sql string
	}{
		{"testruns", `SELECT COUNT(*) FROM testruns WHERE project_id = 'proj-closed'`},
		{"upload_files", `SELECT COUNT(*) FROM upload_files WHERE testrun_id LIKE '%'`},
		{"upload_batches", `SELECT COUNT(*) FROM upload_batches WHERE project_id = 'proj-closed'`},
		{"results", `SELECT COUNT(*) FROM test_results WHERE filename = 'closed.json'`},
	} {
		var n int
		if err := s.db.Read.QueryRowContext(ctx, q.sql).Scan(&n); err != nil {
			t.Fatalf("count %s: %v", q.what, err)
		}
		if n != 0 {
			t.Fatalf("fail-closed stored %s rows (%d) — nothing may land", q.what, n)
		}
	}
	// And the object plane stays empty too (raw staging never ran).
	if files := countFiles(t, objDir); files != 0 {
		t.Fatalf("fail-closed wrote %d storage objects — the abort happens before any staging", files)
	}
}

func countFiles(t *testing.T, dir string) int {
	t.Helper()
	n := 0
	err := filepath.Walk(dir, func(path string, info os.FileInfo, werr error) error {
		if werr != nil {
			return werr
		}
		if !info.IsDir() {
			n++
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// countingTransform counts Apply calls (fail-open no-op).
type countingTransform struct {
	mu    sync.Mutex
	calls int
}

func (c *countingTransform) Kind() string    { return "test" }
func (c *countingTransform) ID() string      { return "counter" }
func (c *countingTransform) Version() string { return "1" }
func (c *countingTransform) Policy() Policy  { return FailOpen }
func (c *countingTransform) Apply(ctx context.Context, results []model.Result) error {
	c.mu.Lock()
	c.calls++
	c.mu.Unlock()
	return nil
}
func (c *countingTransform) count() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.calls
}

// TestTransformAppliedExactlyOncePerBatch: the chain applies ONCE per
// batch — never per file, never per busy-restart attempt (the chain
// resolved and applied before commitBatchRetryBusy's loop; the same
// chain value is recorded inside the transaction, so recorded =
// executed).
func TestTransformAppliedExactlyOncePerBatch(t *testing.T) {
	counter := &countingTransform{}
	s, _, _ := newTransformService(t, counter)
	ctx := context.Background()
	for i := 0; i < 2; i++ {
		if _, aerr := s.IngestBatch(ctx, model.DefaultOrgID, BatchRequest{
			Project: "proj-once", ExternalRef: "ci#once",
			Files: append(oneResultFile("once-a"), oneResultFile("once-b")...),
		}); aerr != nil {
			t.Fatalf("batch %d: %d %s (%s)", i, aerr.Status, aerr.Message, aerr.Code)
		}
	}
	if got := counter.count(); got != 2 {
		t.Fatalf("Apply called %d times for 2 batches, want exactly 2 (once per batch, never per file or retry)", got)
	}
	var skipped int
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COALESCE(SUM(transform_skipped), 0) FROM upload_batches`)).Scan(&skipped); err != nil {
		t.Fatal(err)
	}
	if skipped != 0 {
		t.Fatalf("a succeeding chain must not mark batches transform_skipped (got %d)", skipped)
	}
}

// TestBusyRestartDoesNotReinvokeTransforms (fable B3R2-06): an injected
// authentic SQLITE_BUSY (the captureBusy517 harness through the
// commitBatchFault seam) restarts the batch commit WHOLE — and the
// transform chain, resolved and applied ONCE before the seam, is never
// re-invoked across the restart. Pins BOTH halves of the recorded ==
// executed law: Apply ran exactly once, and the chain recorded on the
// testrun is the chain that executed (the same resolved value threads
// through every restart). Pre-B3-03 the chain ran inside the retry
// loop and every restart re-invoked every plugin; this test is what
// keeps the next refactor from moving it back inside.
func TestBusyRestartDoesNotReinvokeTransforms(t *testing.T) {
	counter := &countingTransform{}
	s, _, _ := newTransformService(t, counter)
	ctx := context.Background()

	// Mint a REAL driver busy error (SQLITE_BUSY_SNAPSHOT, 517) on a
	// throwaway db pair — the classifier reads the error, not the db.
	victim, foreign := busyRetryDBs(t)
	busyErr := captureBusy517(t, victim.Read, foreign)

	faults := 1
	commitBatchFault = func() error {
		if faults > 0 {
			faults--
			return busyErr
		}
		return nil
	}
	t.Cleanup(func() { commitBatchFault = nil })

	// busy.json alone would be an unknown file (raw-only); the
	// -result.json suffix makes it an indexed allure2 result so the
	// exactly-once landing assert counts real rows.
	files := oneResultFile("busy")
	files[0].Name = "busy-result.json"

	res, aerr := s.IngestBatch(ctx, model.DefaultOrgID, BatchRequest{
		Project: "proj-busy", ExternalRef: "ci#busy", Files: files,
	})
	if aerr != nil {
		t.Fatalf("batch under an injected busy restart: %d %s (%s)", aerr.Status, aerr.Message, aerr.Code)
	}
	// airtight (the review's note): if the seam never fired, the test
	// would pass vacuously — the fault must have been CONSUMED
	if faults != 0 {
		t.Fatal("the injected busy never fired — the seam was bypassed; this test proved nothing")
	}
	if got := counter.count(); got != 1 {
		t.Fatalf("Apply called %d times across the busy restart, want exactly 1 (a busy restart re-lands rows, never re-invokes a plugin)", got)
	}
	// recorded == executed: the run's transform_chain IS the chain that ran.
	var recorded string
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT transform_chain FROM testruns WHERE id = ?`), res.TestRunID).Scan(&recorded); err != nil {
		t.Fatal(err)
	}
	if want := chainJSON([]Transform{counter}); recorded != want {
		t.Fatalf("recorded chain %s != executed chain %s — the restart must thread the SAME resolved value", recorded, want)
	}
	// And the restart landed the batch exactly once.
	var results, batches int
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) FROM test_results WHERE filename = 'busy-result.json'`)).Scan(&results); err != nil {
		t.Fatal(err)
	}
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) FROM upload_batches WHERE testrun_id = ?`), res.TestRunID).Scan(&batches); err != nil {
		t.Fatal(err)
	}
	if results != 1 || batches != 1 {
		t.Fatalf("after the restart: results = %d, batches = %d, want exactly 1/1 (idempotent re-landing)", results, batches)
	}
}
