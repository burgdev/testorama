// context_detach_test.go: the auth touches and the session reap run
// DETACHED from the request (openspec fix-lint-context, design 3.2 and
// 3.6): the statement's own context keeps the request's value (M-C2) and
// is not reached by the request's cancel (M-C3); the middleware hands its
// key lane the request's context (the thread, R-LC-6). The observation
// is WHERE THE WORK RUNS: the write pool's connections are wrapped at the
// driver, and every statement the tests select hands its context over
// before it executes. The order is forced, never raced: the write pool's
// only connection is held before the request, so the detached statement
// WAITS in database/sql's pool (observed through Stats().WaitCount)
// until the test has cancelled the request and released the connection,
// and a context the pool finds already cancelled answers the context's
// error there, deterministically (the driver's own interrupt is a race
// the tests never depend on).
package auth

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/testutil/dbtemplate"
)

// probeKey names the value the tests plant on the request's context.
type probeKey struct{}

// carried is that value.
const carried = "the request's own value"

// stmtRecord is one statement the recorded write pool ran: its text and
// the context it ran under, taken at the driver.
type stmtRecord struct {
	query string
	ctx   context.Context
}

// recordedConnector opens the scratch file through the registered
// SQLite driver and wraps every connection: the write pool the stores
// under test are built on.
type recordedConnector struct {
	dsn     string
	drv     driver.Driver
	match   func(query string) bool
	records chan<- stmtRecord
}

func (c recordedConnector) Driver() driver.Driver { return c.drv }

func (c recordedConnector) Connect(context.Context) (driver.Conn, error) {
	inner, err := c.drv.Open(c.dsn)
	if err != nil {
		return nil, err
	}
	if _, ok := inner.(driver.ExecerContext); !ok {
		_ = inner.Close()
		return nil, errors.New("the SQLite connection does not implement driver.ExecerContext")
	}
	return &recordedConn{Conn: inner, match: c.match, records: c.records}, nil
}

// recordedConn is a driver.Conn whose ExecContext hands the context of
// every matched statement to the test, then runs the statement unchanged.
type recordedConn struct {
	driver.Conn
	match   func(string) bool
	records chan<- stmtRecord
}

func (c *recordedConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	if c.match(query) {
		c.records <- stmtRecord{query: query, ctx: ctx}
	}
	return c.Conn.(driver.ExecerContext).ExecContext(ctx, query, args)
}

// recordedDB is a migrated scratch database whose write pool is the
// recorded one: ONE connection, so a test that holds it parks every
// statement the stores write until it is released.
type recordedDB struct {
	*db.DB
	pool    *sql.DB
	records <-chan stmtRecord
}

// openRecordedDB opens the scratch database, a copy of the template the
// binary migrated once (openspec add-db-template-fixture, design 2 and 6),
// then replaces its write pool with the recorded one over the same file
// (the read pool stays the db package's own).
func openRecordedDB(t *testing.T, match func(query string) bool) *recordedDB {
	t.Helper()
	path := dbtemplate.Copy(t, t.TempDir(), "auth-context.db")
	d, err := db.Open(context.Background(), "sqlite://"+path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	// The driver database/sql registered under "sqlite": opened once for
	// its Driver(), never connected.
	dsn := "file:" + path + "?_pragma=busy_timeout(30000)&_pragma=foreign_keys(ON)&_txlock=immediate"
	probe, err := sql.Open("sqlite", dsn)
	if err != nil {
		t.Fatal(err)
	}
	drv := probe.Driver()
	_ = probe.Close()
	records := make(chan stmtRecord, 16)
	write := sql.OpenDB(recordedConnector{dsn: dsn, drv: drv, match: match, records: records})
	write.SetMaxOpenConns(1)
	write.SetMaxIdleConns(1)
	t.Cleanup(func() { _ = write.Close() })
	return &recordedDB{DB: &db.DB{Read: d.Read, Write: write, Dialect: d.Dialect}, pool: write, records: records}
}

// hold takes the write pool's only connection: from now on every
// statement the stores write waits in the pool until release returns it.
func (r *recordedDB) hold(t *testing.T) (release func()) {
	t.Helper()
	conn, err := r.pool.Conn(context.Background())
	if err != nil {
		t.Fatalf("hold the write pool's connection: %v", err)
	}
	var once sync.Once
	release = func() {
		once.Do(func() {
			if err := conn.Close(); err != nil {
				t.Errorf("release the write pool's connection: %v", err)
			}
		})
	}
	t.Cleanup(release)
	return release
}

// awaitWaiting blocks until n statements beyond base wait for the write
// pool's held connection (database/sql counts every wait), or fails the
// test at the deadline.
func (r *recordedDB) awaitWaiting(t *testing.T, base, n int64) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for r.pool.Stats().WaitCount < base+n {
		if time.Now().After(deadline) {
			t.Fatalf("the statement never reached the write pool's wait: WaitCount %d, want %d", r.pool.Stats().WaitCount, base+n)
		}
		time.Sleep(2 * time.Millisecond)
	}
}

// next returns the first recorded statement's context, or fails at the
// deadline.
func (r *recordedDB) next(t *testing.T, what string) context.Context {
	t.Helper()
	select {
	case rec := <-r.records:
		return rec.ctx
	case <-time.After(10 * time.Second):
		t.Fatalf("%s never reached the driver (no statement recorded)", what)
		return nil
	}
}

// The last_used reads: one constant statement per table (never a
// concatenated query).
const (
	sessionLastUsed = `SELECT last_used_at FROM sessions WHERE id = ?`
	keyLastUsed     = `SELECT last_used_at FROM api_keys WHERE id = ?`
)

// awaitLastUsed waits for the row's last_used_at to be set: the touch
// landed. False at the deadline.
func awaitLastUsed(t *testing.T, d *db.DB, query, id string) bool {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		var lastUsed sql.NullInt64
		err := d.Read.QueryRowContext(context.Background(), query, id).Scan(&lastUsed)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			t.Fatalf("read last_used_at (%s): %v", query, err)
		}
		if lastUsed.Valid {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// sessionRowExists reports whether the session row is still there.
func sessionRowExists(t *testing.T, d *db.DB, id string) bool {
	t.Helper()
	var one int
	err := d.Read.QueryRowContext(context.Background(), "SELECT 1 FROM sessions WHERE id = ?", id).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false
	}
	if err != nil {
		t.Fatalf("read the session row: %v", err)
	}
	return true
}

// requestContext is a request's context carrying the probe value, with
// its cancel.
func requestContext() (context.Context, context.CancelFunc) {
	return context.WithCancel(context.WithValue(context.Background(), probeKey{}, carried))
}

// newSessionUser creates a user and mints one cookie session for them.
func newSessionUser(t *testing.T, d *db.DB, login string) (*SessionStore, string, *SessionRecord) {
	t.Helper()
	users := NewUserStore(d)
	owner, err := users.CreateUser(context.Background(), NewUser{
		Org: model.DefaultOrgID, Login: login, Password: "correct-horse-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	sessions := NewSessionStore(d, []byte("pepper"), users, 0)
	tok, rec, err := sessions.Mint(context.Background(), owner.ID, "browser")
	if err != nil {
		t.Fatal(err)
	}
	return sessions, tok, rec
}

// assertCarried is M-C2 read on one recorded statement: its context
// carries the request's value.
func assertCarried(t *testing.T, ctx context.Context, what string) {
	t.Helper()
	if v := ctx.Value(probeKey{}); v != carried {
		t.Fatalf("M-C2 %s: the detached context must carry the request's value, got %v", what, v)
	}
}

// TestSessionTouchRunsDetachedFromRequest (M-C2, M-C3): the throttled
// last_used touch a session's Authenticate spawns keeps the request's
// value and is not reached by the request's cancel. The request is
// cancelled while the touch's statement waits for the write pool.
func TestSessionTouchRunsDetachedFromRequest(t *testing.T) {
	d := openRecordedDB(t, func(q string) bool { return strings.Contains(q, "UPDATE sessions SET last_used_at") })
	sessions, tok, rec := newSessionUser(t, d.DB, "detach.touch")
	base := d.pool.Stats().WaitCount
	release := d.hold(t)

	ctx, cancel := requestContext()
	defer cancel()
	if p := sessions.Authenticate(ctx, tok); p == nil {
		t.Fatal("a fresh session did not authenticate")
	}
	d.awaitWaiting(t, base, 1) // the touch's statement waits for the connection
	cancel()                   // the request ends while the touch waits
	release()                  // the connection returns to the pool

	if !awaitLastUsed(t, d.DB, sessionLastUsed, rec.ID) {
		t.Fatalf("M-C3: the session touch did not land after the request's cancel (last_used_at still NULL on session %s)", rec.ID)
	}
	assertCarried(t, d.next(t, "the session touch"), "the session touch")
}

// TestSessionReapRunsDetachedFromRequest (M-C2, M-C3): the reap of an
// expired session inside Authenticate completes under the request's
// values whatever the client does next. The request is cancelled while
// the reap's DELETE waits for the write pool; Authenticate itself is
// still running (the reap is synchronous), so it runs on its own
// goroutine.
func TestSessionReapRunsDetachedFromRequest(t *testing.T) {
	d := openRecordedDB(t, func(q string) bool { return strings.Contains(q, "DELETE FROM sessions") })
	sessions, tok, rec := newSessionUser(t, d.DB, "detach.reap")
	if _, err := d.Write.ExecContext(context.Background(),
		`UPDATE sessions SET expires_at = 0 WHERE id = ?`, rec.ID); err != nil {
		t.Fatalf("expire the session row: %v", err)
	}
	base := d.pool.Stats().WaitCount
	release := d.hold(t)

	ctx, cancel := requestContext()
	defer cancel()
	done := make(chan *Principal, 1)
	go func() { done <- sessions.Authenticate(ctx, tok) }()
	d.awaitWaiting(t, base, 1) // the reap's DELETE waits for the connection
	cancel()                   // the request ends while the reap waits
	release()

	if p := <-done; p != nil {
		t.Fatalf("an expired session authenticated: %+v", p)
	}
	if sessionRowExists(t, d.DB, rec.ID) {
		t.Fatalf("M-C3: the session reap did not land after the request's cancel (session %s still there)", rec.ID)
	}
	assertCarried(t, d.next(t, "the session reap"), "the session reap")
}

// TestIdleReapRunsDetachedFromRequest (M-C2, M-C3): the reap of an IDLE
// bearer session inside Authenticate, the expired reap's sibling leg,
// completes under the request's values whatever the client does next.
// The row is minted in bearer mode with a short idle window and left
// idle past it; the request is cancelled while the reap's DELETE waits
// for the write pool.
func TestIdleReapRunsDetachedFromRequest(t *testing.T) {
	d := openRecordedDB(t, func(q string) bool { return strings.Contains(q, "DELETE FROM sessions") })
	sessions, _, rec := newSessionUser(t, d.DB, "detach.idle")
	sessions.SetBearerIdleTimeout(100 * time.Millisecond)
	btok, brec, err := sessions.mint(context.Background(), rec.UserID, "idle", SessionDeliveryBearer)
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(250 * time.Millisecond) // idle past the window

	base := d.pool.Stats().WaitCount
	release := d.hold(t)

	ctx, cancel := requestContext()
	defer cancel()
	done := make(chan *Principal, 1)
	go func() { done <- sessions.Authenticate(ctx, btok) }()
	d.awaitWaiting(t, base, 1) // the idle reap's DELETE waits for the connection
	cancel()                   // the request ends while the reap waits
	release()

	if p := <-done; p != nil {
		t.Fatalf("an idle bearer session authenticated: %+v", p)
	}
	if sessionRowExists(t, d.DB, brec.ID) {
		t.Fatalf("M-C3: the idle reap did not land after the request's cancel (session %s still there)", brec.ID)
	}
	assertCarried(t, d.next(t, "the idle reap"), "the idle reap")
}

// TestKeyTouchRunsDetachedFromRequest (M-C2, M-C3): the throttled
// last_used touch AuthenticateContext spawns keeps the request's value
// and is not reached by the request's cancel, the session touch's
// twin (R-LC-6).
func TestKeyTouchRunsDetachedFromRequest(t *testing.T) {
	d := openRecordedDB(t, func(q string) bool { return strings.Contains(q, "UPDATE api_keys SET last_used_at") })
	keys := NewKeyStore(d.DB, []byte("pepper"))
	tok, rec, err := keys.Create(context.Background(), NewKey{
		Org: model.DefaultOrgID, Name: "ci", CreatedBy: "admin",
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	base := d.pool.Stats().WaitCount
	release := d.hold(t)

	ctx, cancel := requestContext()
	defer cancel()
	if got := keys.AuthenticateContext(ctx, tok); got == nil {
		t.Fatal("a fresh key did not authenticate")
	}
	d.awaitWaiting(t, base, 1) // the touch's statement waits for the connection
	cancel()                   // the request ends while the touch waits
	release()

	if !awaitLastUsed(t, d.DB, keyLastUsed, rec.ID) {
		t.Fatalf("M-C3: the key touch did not land after the request's cancel (last_used_at still NULL on key %s)", rec.ID)
	}
	assertCarried(t, d.next(t, "the key touch"), "the key touch")
}

// TestKeyLookupRunsOnTheRequestContext (M-C4): the key lookup is a query
// on the caller's context: a request already cancelled stops it (the
// pool answers the context's error before the driver runs), so the key
// reads as unknown and no touch is born for a request that is gone.
func TestKeyLookupRunsOnTheRequestContext(t *testing.T) {
	d := openRecordedDB(t, func(q string) bool { return strings.Contains(q, "UPDATE api_keys SET last_used_at") })
	keys := NewKeyStore(d.DB, []byte("pepper"))
	tok, _, err := keys.Create(context.Background(), NewKey{
		Org: model.DefaultOrgID, Name: "ci", CreatedBy: "admin",
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // the request is gone before the lookup
	if got := keys.AuthenticateContext(ctx, tok); got != nil {
		t.Fatalf("M-C4: a cancelled request must stop the key lookup, got a usable key (%s)", got.ID)
	}
}

// TestSessionIDLookupRunsOnTheRequestContext (M-C4, the thread of
// SessionIDByToken, fix-lint-context task 6): the logout and
// password-change helper's lookup is a query on the caller's context: a
// request already cancelled stops it (the pool answers the context's
// error before the driver runs), so the token reads as no live session
// for a request that is gone, while the same token on a live context
// resolves to its id.
func TestSessionIDLookupRunsOnTheRequestContext(t *testing.T) {
	sess, tok, rec := newSessionUser(t, testDB(t), "sid-by-token")
	if id := sess.SessionIDByToken(context.Background(), tok); id != rec.ID {
		t.Fatalf("a live context resolves the token to its session: %q vs %q", id, rec.ID)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // the request is gone before the lookup
	if id := sess.SessionIDByToken(ctx, tok); id != "" {
		t.Fatalf("M-C4: a cancelled request must stop the session lookup, got the id %q", id)
	}
}

// TestMiddlewareKeyLaneHandsTheRequestContext (the thread at the
// middleware's key lane): the touch the middleware's authentication
// spawns runs under the REQUEST's context, its value kept and its cancel
// not reaching; the wrapper Authenticate(token) stays the bare-context
// sibling a request path never calls.
func TestMiddlewareKeyLaneHandsTheRequestContext(t *testing.T) {
	d := openRecordedDB(t, func(q string) bool { return strings.Contains(q, "UPDATE api_keys SET last_used_at") })
	keys := NewKeyStore(d.DB, []byte("pepper"))
	tok, rec, err := keys.Create(context.Background(), NewKey{
		Org: model.DefaultOrgID, Name: "ci", CreatedBy: "admin",
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	mw := NewMiddleware(MiddlewareConfig{Mode: ModeKeys, Store: keys, IPRatePerMin: -1})
	base := d.pool.Stats().WaitCount
	release := d.hold(t)

	ctx, cancel := requestContext()
	defer cancel()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/projects", nil).WithContext(ctx)
	req.Header.Set("Authorization", "Bearer "+tok)
	w := httptest.NewRecorder()
	mw.Wrap(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })).ServeHTTP(w, req)
	if w.Code != http.StatusNoContent {
		t.Fatalf("the key lane: want the next handler's 204, got %d (%s)", w.Code, w.Body.String())
	}
	d.awaitWaiting(t, base, 1) // the touch's statement waits for the connection
	cancel()                   // the request ends while the touch waits
	release()

	if !awaitLastUsed(t, d.DB, keyLastUsed, rec.ID) {
		t.Fatalf("M-C3: the key touch did not land after the request's cancel (last_used_at still NULL on key %s)", rec.ID)
	}
	assertCarried(t, d.next(t, "the middleware's key touch"), "the middleware's key touch")
}
