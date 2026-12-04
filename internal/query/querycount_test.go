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

// countingConn implements the interfaces database/sql probes for
// (Prepare/Query/Exec, context variants) delegating to the wrapped conn
// and counting each statement exactly once at the point of issue.
type countingConn struct {
	inner   driver.Conn
	counter *queryCounter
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

func (c *countingConn) Exec(query string, args []driver.Value) (driver.Result, error) {
	c.counter.countExec()
	ec, ok := c.inner.(driver.Execer)
	if !ok {
		st, err := c.Prepare(query)
		if err != nil {
			return nil, err
		}
		return st.Exec(args)
	}
	return ec.Exec(query, args)
}

func (c *countingConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	c.counter.countExec()
	ec, ok := c.inner.(driver.ExecerContext)
	if !ok {
		return nil, driver.ErrSkip
	}
	return ec.ExecContext(ctx, query, args)
}

func (c *countingConn) Query(query string, args []driver.Value) (driver.Rows, error) {
	c.counter.countQuery()
	qc, ok := c.inner.(driver.Queryer)
	if !ok {
		st, err := c.Prepare(query)
		if err != nil {
			return nil, err
		}
		return st.Query(args)
	}
	return qc.Query(query, args)
}

func (c *countingConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	c.counter.countQuery()
	qc, ok := c.inner.(driver.QueryerContext)
	if !ok {
		return nil, driver.ErrSkip
	}
	return qc.QueryContext(ctx, query, args)
}

func (c *countingConn) Close() error              { return c.inner.Close() }
func (c *countingConn) Begin() (driver.Tx, error) { return c.inner.Begin() }
func (c *countingConn) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	if bt, ok := c.inner.(driver.ConnBeginTx); ok {
		return bt.BeginTx(ctx, opts)
	}
	return c.inner.Begin()
}

// countingStmt counts statement executions (the prepared path — used
// when the driver does not implement the Queryer/Execer fast paths).
type countingStmt struct {
	inner   driver.Stmt
	counter *queryCounter
	isQuery bool
}

func (s *countingStmt) Close() error  { return s.inner.Close() }
func (s *countingStmt) NumInput() int { return s.inner.NumInput() }
func (s *countingStmt) Exec(args []driver.Value) (driver.Result, error) {
	s.counter.countExec()
	return s.inner.Exec(args)
}
func (s *countingStmt) Query(args []driver.Value) (driver.Rows, error) {
	s.counter.countQuery()
	return s.inner.Query(args)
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
