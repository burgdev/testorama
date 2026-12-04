// lint_resources_z7_internal_test.go: the error-path tests of openspec
// fix-lint-resources, Z7 (internal/ingest's product files), design 7's
// M-R2 and M-R3. The linter's `rows.Err` findings are error-path
// changes, so each changed path that a test can reach is proven red on
// the before tree (the partial result served) and green after (a
// scratch edit that removes the check turns it red again).
//
// THE SEAM: a driver wrapper on the READ pool (the query package's
// querycount_test.go connector shape, the Z1, Z4 and Z5 lanes' rows
// shape) whose rows, at a named step, fail with a plain driver error
// while the context stays live: database/sql stores the step's error in
// the rows and answers it from rows.Err, exactly the "error after the
// loop" the linter names.
package ingest

import (
	"bytes"
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"log/slog"
	"path/filepath"
	"strings"
	"testing"

	testcase "github.com/burgdev/testorama/internal/case"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/storage"
	"github.com/burgdev/testorama/internal/testutil/dbtemplate"
)

// z7StepSeam names one read (a predicate on its text) and the step at
// which its rows fail; hits counts the queries it wrapped, so a test
// can tell a seam never reached from a tree that passes.
type z7StepSeam struct {
	match     func(query string) bool
	failAfter int // rows delivered untouched before the failing step
	stepErr   error
	// onlyHits bounds the failing to the first so-many MATCHED queries
	// (0 = every match): a later match passes through untouched, for a
	// seam whose text also names a query another read renders the same.
	onlyHits int
	hits     int
}

// z7StepRows delivers failAfter rows untouched; the step after it fails
// as the linter's "error after the loop" does.
type z7StepRows struct {
	driver.Rows
	seam *z7StepSeam
	n    int
}

func (r *z7StepRows) Next(dest []driver.Value) error {
	if r.n >= r.seam.failAfter {
		return r.seam.stepErr
	}
	if err := r.Rows.Next(dest); err != nil {
		return err
	}
	r.n++
	return nil
}

// z7StepConn wraps the driver conn: QueryContext hands a matched
// query's rows to z7StepRows; every other interface goes to the inner
// conn.
type z7StepConn struct {
	driver.Conn
	seam *z7StepSeam
}

func (c *z7StepConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	rows, err := c.Conn.(driver.QueryerContext).QueryContext(ctx, query, args)
	if err != nil || !c.seam.match(query) {
		return rows, err
	}
	c.seam.hits++
	if c.seam.onlyHits > 0 && c.seam.hits > c.seam.onlyHits {
		return rows, nil
	}
	return &z7StepRows{Rows: rows, seam: c.seam}, nil
}

func (c *z7StepConn) PrepareContext(ctx context.Context, query string) (driver.Stmt, error) {
	if pc, ok := c.Conn.(driver.ConnPrepareContext); ok {
		return pc.PrepareContext(ctx, query)
	}
	return c.Prepare(query)
}

func (c *z7StepConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	if ec, ok := c.Conn.(driver.ExecerContext); ok {
		return ec.ExecContext(ctx, query, args)
	}
	return nil, driver.ErrSkip
}

func (c *z7StepConn) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	if bt, ok := c.Conn.(driver.ConnBeginTx); ok {
		return bt.BeginTx(ctx, opts)
	}
	return c.Begin()
}

type z7StepDriver struct {
	inner driver.Driver
	seam  *z7StepSeam
}

func (d *z7StepDriver) Open(name string) (driver.Conn, error) {
	conn, err := d.inner.Open(name)
	if err != nil {
		return nil, err
	}
	return &z7StepConn{Conn: conn, seam: d.seam}, nil
}

type z7DSNConnector struct {
	drv driver.Driver
	dsn string
}

func (c z7DSNConnector) Connect(context.Context) (driver.Conn, error) { return c.drv.Open(c.dsn) }
func (c z7DSNConnector) Driver() driver.Driver                        { return c.drv }

// z7ReadDSN mirrors db.openSQLite's read-pool DSN (the pragmas the real
// pool carries; kept adjacent to the seam so drift is visible).
func z7ReadDSN(path string) string {
	return "file:" + path +
		"?_pragma=journal_mode(WAL)" +
		"&_pragma=busy_timeout(30000)" +
		"&_pragma=foreign_keys(ON)" +
		"&_pragma=synchronous(NORMAL)" +
		"&_pragma=journal_size_limit(67108864)" +
		"&_pragma=cache_size(-65536)" +
		"&_pragma=mmap_size(134217728)"
}

// z7DB opens the test's own database, a copy of the template the binary
// migrated once (openspec add-db-template-fixture, design 2 and 6); the DB
// and the copy's path (z7ArmRead rebuilds the read pool's DSN from it).
func z7DB(t *testing.T) (*db.DB, string) {
	t.Helper()
	path := dbtemplate.Copy(t, t.TempDir(), "z7.db")
	d, err := db.Open(context.Background(), "sqlite://"+path)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	return d, path
}

// z7ArmRead replaces the DB's read pool with one behind the seam; the
// raw pool is restored before the DB's own cleanup closes it.
func z7ArmRead(t *testing.T, d *db.DB, path string, seam *z7StepSeam) {
	t.Helper()
	raw := d.Read
	wrapped := sql.OpenDB(z7DSNConnector{drv: &z7StepDriver{inner: raw.Driver(), seam: seam}, dsn: z7ReadDSN(path)})
	t.Cleanup(func() { _ = wrapped.Close(); d.Read = raw })
	d.Read = wrapped
}

// z7Service opens a service on a DB whose file path the test knows (the
// write pool's seam rebuilds its DSN from it).
func z7Service(t *testing.T) (*Service, string, *bytes.Buffer) {
	t.Helper()
	d, path := z7DB(t)
	st, err := storage.NewFS(filepath.Join(t.TempDir(), "objects"))
	if err != nil {
		t.Fatalf("open storage: %v", err)
	}
	s := NewService(d, st, Options{AutoCreateProjects: true})
	// The walks' error lines go to the test's buffer, never the default logger.
	logbuf := &bytes.Buffer{}
	s.log = slog.New(slog.NewTextHandler(logbuf, nil))
	return s, path, logbuf
}

// z7WriteDSN mirrors db.openSQLite's write-pool DSN: the read pragmas,
// plus auto_vacuum (it takes the write lock at open, so it is the write
// pool's alone) and the immediate transaction lock.
func z7WriteDSN(path string) string {
	return z7ReadDSN(path) + "&_pragma=auto_vacuum(INCREMENTAL)&_txlock=immediate"
}

// z7ArmWrite replaces the DB's write pool with one behind the seam; the
// raw pool is restored before the DB's own cleanup closes it.
func z7ArmWrite(t *testing.T, d *db.DB, path string, seam *z7StepSeam) {
	t.Helper()
	raw := d.Write
	wrapped := sql.OpenDB(z7DSNConnector{drv: &z7StepDriver{inner: raw.Driver(), seam: seam}, dsn: z7WriteDSN(path)})
	t.Cleanup(func() { _ = wrapped.Close(); d.Write = raw })
	d.Write = wrapped
}

// TestRefIndexForKeepsHighWaterOnRowsErr (M-R2, R-LR-4; service.go
// refIndexFor): the per-run attachment-ref index folds in only the
// results landed since the last call (`seq > highWater`). A walk that
// failed midway used to advance the high water to the last row it READ,
// so every row it never reached at or below that seq was skipped by the
// next probe, forever. After, the walk takes the Scan error's posture:
// the high water stays, and the next probe re-reads the failed range.
func TestRefIndexForKeepsHighWaterOnRowsErr(t *testing.T) {
	s, path, _ := z7Service(t)
	ctx := context.Background()
	runID, _ := mapProbeWorld(t, s, 3)
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`UPDATE test_results SET attachments_json = ? WHERE testrun_id = ?`),
		`[{"name":"shot","source":"screen.png","type":"image/png"}]`, runID); err != nil {
		t.Fatal(err)
	}
	seam := &z7StepSeam{
		match: func(q string) bool {
			return strings.Contains(q, "FROM test_results") && strings.Contains(q, "WHERE testrun_id = ? AND seq > ?")
		},
		failAfter: 1,
		stepErr:   errors.New("z7: the step after the first result row"),
	}
	z7ArmRead(t, s.db, path, seam)
	// Call 1 fails after one row: the index holds one link; the high
	// water must not move past rows the walk never reached.
	idx := s.refIndexFor(ctx, runID, false)
	if seam.hits == 0 {
		t.Fatal("the seam was never reached: the increment probe ran untouched")
	}
	if n := len(idx.byBase["screen.png"]); n != 1 {
		t.Fatalf("after the failed walk the index holds %d link(s), want the one row read", n)
	}
	// Call 2, the seam quiet: every result of the run is in the index.
	seam.failAfter = 1 << 30
	idx = s.refIndexFor(ctx, runID, false)
	// mapProbeWorld(n=3): r-0000..r-0002 at seq 1 and the triple file at seq 1, 5 and 9: six
	// results. The row call 1 read is folded twice (the re-probe reads it again: a duplicate
	// link dedupes to a no-op, the cache's documented law); every result must be reachable.
	seen := map[string]bool{}
	for _, l := range idx.byBase["screen.png"] {
		seen[l.resultID] = true
	}
	if len(seen) != 6 {
		t.Fatalf("after the re-probe the index reaches %d of 6 results: rows the failed walk never reached were skipped", len(seen))
	}
}

// TestMaintainTestRunCasesSkipsCaseListOnRowsErr (M-R2, R-LR-4;
// service.go maintainTestRunCases): the finish-time aggregate maintenance
// is best-effort, and its posture on a failure is to log and leave the
// drift to the nightly reconcile. A walk that failed midway used to hand
// the maintainer the cases read so far, which then recomputed aggregates
// for that subset alone, silently. After, the walk takes the Scan
// error's posture: nothing is maintained, and the failure is logged.
func TestMaintainTestRunCasesSkipsCaseListOnRowsErr(t *testing.T) {
	s, path, logbuf := z7Service(t)
	ctx := context.Background()
	runID, _ := mapProbeWorld(t, s, 3)
	seam := &z7StepSeam{
		match: func(q string) bool {
			return strings.Contains(q, "SELECT DISTINCT case_id FROM test_results WHERE testrun_id = ?")
		},
		failAfter: 1,
		stepErr:   errors.New("z7: the step after the first case row"),
	}
	z7ArmWrite(t, s.db, path, seam)
	s.maintainTestRunCases(ctx, "p1", runID, int64(1730000000000), testcase.ReasonFinish)
	if seam.hits == 0 {
		t.Fatal("the seam was never reached: the case select ran untouched")
	}
	var n int
	if err := s.db.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM case_aggregates WHERE project_id = 'p1'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("%d aggregate row(s) were maintained for a half-read case list, want none", n)
	}
	if !strings.Contains(logbuf.String(), "case aggregate walk") {
		t.Fatalf("the failed walk is not logged; the log holds %q", logbuf.String())
	}
}

// TestReplacementFailsBatchOnSupersededWalkErr (M-R2, R-LR-4;
// service.go commitBatch, the replaced-file loop): the superseded
// cases a replacement's walk collects drive the case layer's
// recomputation of the deletions. A walk that failed midway used to let
// the batch commit with a half-read set (the case layer recomputed only
// part of the deletions, silently). After, the walk's error fails the
// batch and the transaction rolls back: the v1 result stands.
func TestReplacementFailsBatchOnSupersededWalkErr(t *testing.T) {
	s, path, logbuf := z7Service(t)
	ctx := context.Background()
	atts := []attRefJSON{{Name: "x", Source: "x.png", Type: "image/png"}}
	res, aerr := s.IngestBatch(ctx, model.DefaultOrgID, BatchRequest{
		Project: "proj", ExternalRef: "z7#1",
		Files: []FileInput{resultWithAtts("a-result.json", "case-a", 1767139201000, atts)},
	})
	if aerr != nil {
		t.Fatalf("batch 1: %d %s (%s)", aerr.Status, aerr.Message, aerr.Code)
	}
	run := res.TestRunID
	v1 := mustResultID(t, s, run, "a-result.json")
	seam := &z7StepSeam{
		match: func(q string) bool {
			return strings.Contains(q, "SELECT DISTINCT case_id FROM test_results WHERE testrun_id = ? AND filename = ?")
		},
		failAfter: 0,
		stepErr:   errors.New("z7: the superseded walk's first step"),
	}
	z7ArmWrite(t, s.db, path, seam)
	_, aerr = s.IngestBatch(ctx, model.DefaultOrgID, BatchRequest{
		Project: "proj", ExternalRef: "z7#3", TestRunID: run,
		Files: []FileInput{resultWithAtts("a-result.json", "case-a", 1767139209000, atts)},
	})
	if seam.hits == 0 {
		t.Fatal("the seam was never reached: the superseded walk ran untouched")
	}
	if aerr == nil || aerr.Status != 500 {
		t.Fatalf("a replacement on a failed superseded walk was committed: err = %v", aerr)
	}
	if !strings.Contains(logbuf.String(), "superseded cases walk") {
		t.Fatalf("the batch failed for another reason; the log holds %q", logbuf.String())
	}
	if got := mustResultID(t, s, run, "a-result.json"); got != v1 {
		t.Fatalf("the v1 result %s was replaced on a failed walk (now %s); the batch must roll back", v1, got)
	}
}
