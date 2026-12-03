// lint_resources_z7_internal_test.go: the error-path tests of openspec
// fix-lint-resources, Z7 (internal/config's product files), design 7's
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
package config

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/db"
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
		"&_pragma=auto_vacuum(INCREMENTAL)" +
		"&_pragma=journal_size_limit(67108864)" +
		"&_pragma=cache_size(-65536)" +
		"&_pragma=mmap_size(134217728)"
}

// z7DB opens a migrated SQLite DB on a temp file; the DB and the file's
// path (z7ArmRead rebuilds the read pool's DSN from it).
func z7DB(t *testing.T) (*db.DB, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "z7.db")
	d, err := db.Open(context.Background(), "sqlite://"+path)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if err := d.Migrate(context.Background()); err != nil {
		t.Fatalf("migrate: %v", err)
	}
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

// TestEffectiveForDropsProjectLayerOnRowsErr (M-R2, R-LR-4; vars.go
// EffectiveFor): the render path degrades to the global resolution when
// the project read fails. A walk that fails after the first project row
// used to serve that one project value over the global one (a half-read
// project layer); after, it takes the query failure's own posture: the
// project layer is dropped whole.
func TestEffectiveForDropsProjectLayerOnRowsErr(t *testing.T) {
	d, path := z7DB(t)
	ctx := context.Background()
	v := NewVars(d, nil, nil)
	seedProjectRow(t, d, "p1")
	if err := v.SetMany(ctx, []VarEntry{
		{Name: "host", Value: "global.example", Description: "the host"},
		{Name: "port", Value: "4", Description: "the port"},
	}, "z7", "test"); err != nil {
		t.Fatal(err)
	}
	if err := v.SetProjectMany(ctx, "p1", []VarEntry{
		{Name: "host", Value: "project.example"},
		{Name: "extra", Value: "1"},
	}, "z7", "test"); err != nil {
		t.Fatal(err)
	}
	// Control: both layers, untouched.
	got := v.EffectiveFor(ctx, "p1")
	if got["host"] != "project.example" || got["extra"] != "1" || got["port"] != "4" {
		t.Fatalf("control: the project layer over the global one, got %v", got)
	}
	seam := &z7StepSeam{
		match:     func(q string) bool { return strings.Contains(q, "FROM project_vars WHERE project_id =") },
		failAfter: 1,
		stepErr:   errors.New("z7: the step after the first project row"),
	}
	z7ArmRead(t, d, path, seam)
	got = v.EffectiveFor(ctx, "p1")
	if seam.hits == 0 {
		t.Fatal("the seam was never reached: the project read ran untouched")
	}
	if got["host"] != "global.example" || got["extra"] != "" || got["port"] != "4" {
		t.Fatalf("a half-read project layer was served over the global one: %v", got)
	}
}

// TestPayloadDropsDescriptionsOnRowsErr (M-R2, R-LR-4; vars.go Payload):
// the description map is the API view's decoration. A walk that fails
// after the first description used to serve that one; after, it takes
// the query failure's posture: no descriptions, never a half-read set.
func TestPayloadDropsDescriptionsOnRowsErr(t *testing.T) {
	d, path := z7DB(t)
	ctx := context.Background()
	v := NewVars(d, nil, nil)
	if err := v.SetMany(ctx, []VarEntry{
		{Name: "host", Value: "global.example", Description: "the host"},
		{Name: "port", Value: "4", Description: "the port"},
	}, "z7", "test"); err != nil {
		t.Fatal(err)
	}
	descs := func(p VarsPayload) map[string]string {
		out := map[string]string{}
		for _, vv := range p.Vars {
			if vv.Description != "" {
				out[vv.Name] = vv.Description
			}
		}
		return out
	}
	if got := descs(v.Payload(ctx)); len(got) != 2 {
		t.Fatalf("control: both descriptions, got %v", got)
	}
	seam := &z7StepSeam{
		match:     func(q string) bool { return strings.Contains(q, "FROM template_vars WHERE description IS NOT NULL") },
		failAfter: 1,
		stepErr:   errors.New("z7: the step after the first description"),
	}
	z7ArmRead(t, d, path, seam)
	got := descs(v.Payload(ctx))
	if seam.hits == 0 {
		t.Fatal("the seam was never reached: the description read ran untouched")
	}
	if len(got) != 0 {
		t.Fatalf("a half-read description set was served: %v", got)
	}
}
