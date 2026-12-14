// querycount_test.go — the query-count seam (openspec optimize-db-schema
// PART B): a driver wrapper counting every statement issued through a
// pool, so a test can pin "queries per request do not grow with entity
// count" — the red/green bar for the N+1 fixes (a per-entity loop fails
// the pin; the batched read passes it). The seam wraps the READ pool
// only: seeding writes through the raw pool are not request traffic.
package query

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"sync"
	"testing"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/testutil/dbtemplate"
)

// queryCounter counts statements issued through the wrapped pool,
// split by shape (queries = SELECT-shaped reads; execs = writes/DDL).
type queryCounter struct {
	mu      sync.Mutex
	queries int
	execs   int
}

func (c *queryCounter) countQuery() { c.mu.Lock(); c.queries++; c.mu.Unlock() }
func (c *queryCounter) countExec()  { c.mu.Lock(); c.execs++; c.mu.Unlock() }
func (c *queryCounter) snapshot() (q, e int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.queries, c.execs
}

// reset zeroes both counters.
func (c *queryCounter) reset() {
	c.mu.Lock()
	c.queries, c.execs = 0, 0
	c.mu.Unlock()
}

// countingDriver wraps a driver.Driver; every connection it opens counts
// statements into the shared counter.
type countingDriver struct {
	inner   driver.Driver
	counter *queryCounter
}

func (d *countingDriver) Open(name string) (driver.Conn, error) {
	conn, err := d.inner.Open(name)
	if err != nil {
		return nil, err
	}
	return &countingConn{inner: conn, counter: d.counter}, nil
}

// countingConn implements the interfaces database/sql consults today:
// driver.Conn (Prepare, Close, Begin), ConnPrepareContext,
// ExecerContext, QueryerContext and ConnBeginTx, each delegating to the
// wrapped conn and counting each statement exactly once at the point of
// issue. database/sql looks for the legacy Execer and Queryer only when
// the Context pair is absent (ctxDriverExec and ctxDriverQuery), so the
// legacy pair is kept beside the Context pair and never consulted by it;
// the legacy methods and the required Begin each TAKE the Context pair,
// so one code path counts and the wrapped conn always sees a context,
// and no call to a method database/sql deprecated in Go 1.8 remains
// (the eight SA1019 findings, openspec fix-lint-mechanical task 6, R-LM-2).
type countingConn struct {
	inner   driver.Conn
	counter *queryCounter
}

// errNoContextVariant: the seam wraps the repository's sqlite driver,
// whose conn and statements implement every Context interface
// (modernc.org/sqlite conn.go and stmt.go); a driver without them is
// refused by name where the legacy methods it would need are deprecated
// since Go 1.8, never called through this seam.
var errNoContextVariant = errors.New("querycount seam: the wrapped driver does not implement the database/sql Context interfaces")

// valuesToNamed lifts the legacy driver.Value arguments into the
// driver.NamedValue form the Context interfaces take (database/sql's
// namedValueToValue, reversed: no name, the ordinal is the position).
func valuesToNamed(args []driver.Value) []driver.NamedValue {
	named := make([]driver.NamedValue, len(args))
	for i, v := range args {
		named[i] = driver.NamedValue{Ordinal: i + 1, Value: v}
	}
	return named
}

func (c *countingConn) Prepare(query string) (driver.Stmt, error) {
	st, err := c.inner.Prepare(query)
	if err != nil {
		return nil, err
	}
	return &countingStmt{inner: st, counter: c.counter, isQuery: true}, nil
}

func (c *countingConn) PrepareContext(ctx context.Context, query string) (driver.Stmt, error) {
	pc, ok := c.inner.(driver.ConnPrepareContext)
	if !ok {
		return c.Prepare(query)
	}
	st, err := pc.PrepareContext(ctx, query)
	if err != nil {
		return nil, err
	}
	return &countingStmt{inner: st, counter: c.counter, isQuery: true}, nil
}

// Exec and Query are the legacy Execer/Queryer pair, kept beside the
// Context pair: each takes it, so the count and the call sit in one place.
func (c *countingConn) Exec(query string, args []driver.Value) (driver.Result, error) {
	return c.ExecContext(context.Background(), query, valuesToNamed(args))
}

func (c *countingConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	c.counter.countExec()
	ec, ok := c.inner.(driver.ExecerContext)
	if !ok {
		return nil, driver.ErrSkip // database/sql then prepares: the statement's path counts
	}
	return ec.ExecContext(ctx, query, args)
}

func (c *countingConn) Query(query string, args []driver.Value) (driver.Rows, error) {
	return c.QueryContext(context.Background(), query, valuesToNamed(args))
}

func (c *countingConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	c.counter.countQuery()
	qc, ok := c.inner.(driver.QueryerContext)
	if !ok {
		return nil, driver.ErrSkip // database/sql then prepares: the statement's path counts
	}
	return qc.QueryContext(ctx, query, args)
}

func (c *countingConn) Close() error { return c.inner.Close() }

// Begin is driver.Conn's required legacy method; it takes the Context path.
func (c *countingConn) Begin() (driver.Tx, error) {
	return c.BeginTx(context.Background(), driver.TxOptions{})
}

func (c *countingConn) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	bt, ok := c.inner.(driver.ConnBeginTx)
	if !ok {
		return nil, errNoContextVariant
	}
	return bt.BeginTx(ctx, opts)
}

// countingStmt counts statement executions on the prepared path
// (PrepareContext, then StmtExecContext or StmtQueryContext: the path
// database/sql takes when the conn's fast path answers ErrSkip). Exec
// and Query are driver.Stmt's required legacy pair; each takes the
// Context pair.
type countingStmt struct {
	inner   driver.Stmt
	counter *queryCounter
	isQuery bool
}

func (s *countingStmt) Close() error  { return s.inner.Close() }
func (s *countingStmt) NumInput() int { return s.inner.NumInput() }

func (s *countingStmt) Exec(args []driver.Value) (driver.Result, error) {
	return s.ExecContext(context.Background(), valuesToNamed(args))
}

func (s *countingStmt) ExecContext(ctx context.Context, args []driver.NamedValue) (driver.Result, error) {
	s.counter.countExec()
	sc, ok := s.inner.(driver.StmtExecContext)
	if !ok {
		return nil, errNoContextVariant
	}
	return sc.ExecContext(ctx, args)
}

func (s *countingStmt) Query(args []driver.Value) (driver.Rows, error) {
	return s.QueryContext(context.Background(), valuesToNamed(args))
}

func (s *countingStmt) QueryContext(ctx context.Context, args []driver.NamedValue) (driver.Rows, error) {
	s.counter.countQuery()
	qc, ok := s.inner.(driver.StmtQueryContext)
	if !ok {
		return nil, errNoContextVariant
	}
	return qc.QueryContext(ctx, args)
}

// dsnConnector adapts a driver + DSN to driver.Connector.
type dsnConnector struct {
	drv driver.Driver
	dsn string
}

func (c dsnConnector) Connect(context.Context) (driver.Conn, error) { return c.drv.Open(c.dsn) }
func (c dsnConnector) Driver() driver.Driver                        { return c.drv }

// sqliteTestReadDSN mirrors db.openSQLite's read-pool DSN (the pragmas
// the real pool carries; kept adjacent to the seam so drift is visible).
func sqliteTestReadDSN(path string) string {
	return "file:" + path +
		"?_pragma=journal_mode(WAL)" +
		"&_pragma=busy_timeout(30000)" +
		"&_pragma=foreign_keys(ON)" +
		"&_pragma=synchronous(NORMAL)" +
		"&_pragma=journal_size_limit(67108864)" +
		"&_pragma=cache_size(-65536)" +
		"&_pragma=mmap_size(134217728)"
}

// newCountingService opens the requirements-test service with its READ
// pool behind the counting seam. Seeding (the write pool) stays raw;
// every read the service issues is counted. The database is a copy of the
// template the binary migrated once (openspec add-db-template-fixture,
// design 2), opened through db.Open with no Migrate; the counting pool
// opens on the copy's path.
func newCountingService(t *testing.T) (*Service, *queryCounter) {
	t.Helper()
	path := dbtemplate.Copy(t, t.TempDir(), "qc.db")
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+path)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	counter := &queryCounter{}
	wrapped := sql.OpenDB(dsnConnector{
		drv: &countingDriver{inner: d.Read.Driver(), counter: counter},
		dsn: sqliteTestReadDSN(path),
	})
	t.Cleanup(func() { _ = wrapped.Close() })
	raw := d.Read
	d.Read = wrapped
	t.Cleanup(func() { d.Read = raw })
	return NewService(d, ExportOptions{}), counter
}

// TestQueryCounterCountsBothPaths pins the seam on both of database/sql's
// paths and on the legacy pair the driver interfaces require (openspec
// fix-lint-mechanical task 6, M-M1): the conn's fast path
// (ExecerContext/QueryerContext) and the prepared path (PrepareContext,
// then StmtExecContext/StmtQueryContext: the path database/sql takes when
// the fast path answers ErrSkip) each move the counter exactly once per
// statement, a transaction opens through BeginTx, and the legacy Exec,
// Query and Begin, called direct on the seam's conn and statement, take
// the Context pair and count the same. A mutant that drops a counter
// call from either path reads here.
func TestQueryCounterCountsBothPaths(t *testing.T) {
	t.Parallel()
	s, counter := newCountingService(t)
	expect := func(leg string, wantQ, wantE int) {
		t.Helper()
		if q, e := counter.snapshot(); q != wantQ || e != wantE {
			t.Fatalf("%s: queries %d execs %d, want %d/%d", leg, q, e, wantQ, wantE)
		}
	}

	// THE FAST PATH: statements straight through the conn.
	wrapped := s.db.Read
	ctx := context.Background()
	rows, err := wrapped.QueryContext(ctx, `SELECT 1`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	expect("the fast path's query", 1, 0)
	if _, err := wrapped.ExecContext(ctx, `CREATE TABLE qc_probe (x INTEGER)`); err != nil {
		t.Fatal(err)
	}
	expect("the fast path's exec", 1, 1)

	// THE PREPARED PATH: PrepareContext, then the statement's own calls.
	st, err := wrapped.PrepareContext(ctx, `INSERT INTO qc_probe (x) VALUES (?)`)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if _, err := st.ExecContext(ctx, 7); err != nil {
		t.Fatal(err)
	}
	expect("the prepared path's exec", 1, 2)
	st, err = wrapped.PrepareContext(ctx, `SELECT x FROM qc_probe`)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	rows, err = st.QueryContext(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	expect("the prepared path's query", 2, 2)

	// A TRANSACTION through BeginTx moves nothing: Begin is no statement.
	tx, err := wrapped.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	expect("BeginTx", 2, 2)

	// THE LEGACY PAIR, direct on the seam's conn and statement over the
	// template copy (the same route as newCountingService): each takes
	// the Context pair and counts the same.
	path := dbtemplate.Copy(t, t.TempDir(), "qc-legacy.db")
	d, err := db.Open(ctx, "sqlite://"+path)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	inner, err := d.Read.Driver().Open(sqliteTestReadDSN(path))
	if err != nil {
		t.Fatalf("open the inner conn: %v", err)
	}
	t.Cleanup(func() { _ = inner.Close() })
	legacy := &queryCounter{}
	cc := &countingConn{inner: inner, counter: legacy}
	if _, err := cc.Exec(`CREATE TABLE qc_legacy (x INTEGER)`, nil); err != nil {
		t.Fatalf("the legacy conn exec: %v", err)
	}
	// Through the seam's own type: the legacy pair reached through
	// driver.Stmt would be a use of the deprecated interface method.
	lt, err := cc.Prepare(`INSERT INTO qc_legacy (x) VALUES (?)`)
	if err != nil {
		t.Fatal(err)
	}
	defer lt.Close()
	if _, err := lt.(*countingStmt).Exec([]driver.Value{int64(1)}); err != nil {
		t.Fatalf("the legacy stmt exec: %v", err)
	}
	lq, err := cc.Prepare(`SELECT x FROM qc_legacy`)
	if err != nil {
		t.Fatal(err)
	}
	defer lq.Close()
	if _, err := lq.(*countingStmt).Query(nil); err != nil {
		t.Fatalf("the legacy stmt query: %v", err)
	}
	if _, err := cc.Query(`SELECT x FROM qc_legacy`, nil); err != nil {
		t.Fatalf("the legacy conn query: %v", err)
	}
	if q, e := legacy.snapshot(); q != 2 || e != 2 {
		t.Fatalf("the legacy pair: queries %d execs %d, want 2/2", q, e)
	}
	ltx, err := cc.Begin()
	if err != nil {
		t.Fatalf("the legacy begin: %v", err)
	}
	if err := ltx.Rollback(); err != nil {
		t.Fatal(err)
	}
	if q, e := legacy.snapshot(); q != 2 || e != 2 {
		t.Fatalf("the legacy begin: queries %d execs %d, want 2/2 (Begin is no statement)", q, e)
	}
}
