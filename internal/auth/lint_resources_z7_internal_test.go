// lint_resources_z7_internal_test.go: the error-path tests of openspec
// fix-lint-resources, Z7 (internal/auth's product files), design 7's
// M-R2 and M-R3. The linter's `rows.Err` finding and the `%w`
// conversions are error-path changes, so each changed path that a test
// can reach is proven red on the before tree and green after (a scratch
// edit that removes the check, or puts a `%v` back, turns it red again).
//
// THE SEAM: a driver wrapper on the READ pool (the query package's
// querycount_test.go connector shape, the Z1, Z4 and Z5 lanes' rows
// shape) whose rows, at a named step, fail with a plain driver error
// while the context stays live: database/sql stores the step's error in
// the rows and answers it from rows.Err, exactly the "error after the
// loop" the linter names.
package auth

import (
	"bytes"
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/model"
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

// TestRevokeAllForUserProceedsOnRowsErr (M-R2, R-LR-4; sessions.go
// RevokeAllForUser): the ids the walk collects trim the last-used cache
// only; the DELETE is the revocation, and the callers (password change,
// admin reset, disable) read no error from it. A walk that fails after
// the first id is therefore logged and the revoke proceeds: every
// session goes. On a tree that returned the error instead, the sessions
// would stay alive; the pin is red there.
func TestRevokeAllForUserProceedsOnRowsErr(t *testing.T) {
	d, path := z7DB(t)
	ctx := context.Background()
	users := NewUserStore(d)
	installFirstUser(t, users)
	u, err := users.CreateUser(ctx, NewUser{Org: model.DefaultOrgID, Login: "z7-revokee", Password: "correct-horse-1"})
	if err != nil {
		t.Fatal(err)
	}
	var logbuf bytes.Buffer
	sess := NewSessionStore(d, []byte("pepper"), users, 0)
	sess.log = slog.New(slog.NewTextHandler(&logbuf, nil))
	toks := make([]string, 3)
	for i := range toks {
		if toks[i], _, err = sess.Mint(ctx, u.ID, "device"); err != nil {
			t.Fatal(err)
		}
	}
	seam := &z7StepSeam{
		match:     func(q string) bool { return strings.Contains(q, "FROM sessions WHERE user_id =") },
		failAfter: 1,
		stepErr:   errors.New("z7: the step after the first session row"),
	}
	z7ArmRead(t, d, path, seam)
	n, err := sess.RevokeAllForUser(ctx, u.ID, "")
	if err != nil {
		t.Fatalf("a failed id walk must not fail the revoke: %v", err)
	}
	if n != int64(len(toks)) {
		t.Fatalf("revoked %d session(s), want all %d", n, len(toks))
	}
	for i, tok := range toks {
		if sess.Authenticate(ctx, tok) != nil {
			t.Fatalf("session %d survived the revoke", i)
		}
	}
	if seam.hits == 0 {
		t.Fatal("the seam was never reached: the id walk ran untouched")
	}
	if !strings.Contains(logbuf.String(), "listing the ids failed; the revoke proceeds") {
		t.Fatalf("the failed walk is not logged; the log holds %q", logbuf.String())
	}
}

// TestLintResourcesWrappedCauses (M-R3, R-LR-6): the `%v` to `%w`
// conversions of oidc.go and oidc_rs.go make the cause reachable
// through the chain. On the before text every row answered "the cause
// is unreachable: the chain ends at the box"; the sentinels themselves
// (ErrOIDCDiscovery and its kin) matched before and after: their callers
// read them with errors.Is (routes_oidc.go).
func TestLintResourcesWrappedCauses(t *testing.T) {
	p := NewOIDCProvider(OIDCConfig{IssuerURL: "https://sso.example.com", ClientID: "testorama"}, nil) // nil store: the seams below never touch the state
	_, err := p.fetchDiscovery(context.Background(), "http://[::1")
	if !errors.Is(err, ErrOIDCDiscovery) {
		t.Fatalf("the sentinel must still lead the chain, got %v", err)
	}
	var uerr *url.Error
	if !errors.As(err, &uerr) {
		t.Fatalf("the cause is unreachable: the chain ends at the box (%v)", err)
	}
	// A document that is not JSON: the decoder's cause under the sentinel.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("not a document"))
	}))
	defer srv.Close()
	_, err = p.fetchDiscovery(context.Background(), srv.URL)
	if !errors.Is(err, ErrOIDCDiscovery) {
		t.Fatalf("the sentinel must lead the chain, got %v", err)
	}
	var serr *json.SyntaxError
	if !errors.As(err, &serr) {
		t.Fatalf("the JSON cause is unreachable: the chain ends at the box (%v)", err)
	}
	// The resource server's JWT: a corrupt signature segment reaches
	// base64's own error through the wrap.
	users := NewUserStore(z7DBFor(t))
	rs := NewOIDCResourceServer(OIDCRSConfig{IssuerURL: "https://sso.example.com", Audience: "testorama"}, users)
	b64 := func(s string) string { return base64.RawURLEncoding.EncodeToString([]byte(s)) }
	_, err = rs.validateJWT(context.Background(), b64(`{"alg":"RS256","kid":"k1"}`)+"."+b64(`{"sub":"u1","iss":"https://sso.example.com","aud":"testorama","exp":9999999999}`)+".!!!")
	var cie base64.CorruptInputError
	if !errors.As(err, &cie) {
		t.Fatalf("the base64 cause is unreachable: the chain ends at the box (%v)", err)
	}
}

func z7DBFor(t *testing.T) *db.DB {
	t.Helper()
	d, _ := z7DB(t)
	return d
}
