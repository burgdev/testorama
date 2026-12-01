package server_test

// env_serve_test.go — THE ONE SHARED ENV HELPER (openspec
// fix-env-planes-close, task 3; design R-E4): the lawful teardown order,
// stated once for every inline `httptest.NewServer(srv.Handler())` site.
//
// THE LAW: a test env's cleanup calls the server's Close AFTER the test
// listener closes and BEFORE the database closes. Cleanups run LIFO, so
// the helper registers Close first (it runs second) and the listener's
// cleanup last (it runs first); an env that owns a database registers
// that cleanup BEFORE calling the helper (it runs last). The static law
// beside it (env_close_law_test.go) checks that a Close is present; the
// ORDER is this helper's contract, pinned once by TestServeEnvOrder.

import (
	"net/http/httptest"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"testing"

	"github.com/burgdev/testorama/internal/server"
)

// serveEnv serves srv over httptest and registers the one lawful cleanup
// order: stop the listener, settle the server's planes (Close), then —
// the caller's earlier-registered cleanup — close the database.
func serveEnv(t testing.TB, srv *server.Server) *httptest.Server {
	t.Helper()
	t.Cleanup(srv.Close) // registered first: runs second
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close) // registered last: runs first
	return ts
}

// cleanupRecorder is a testing.TB whose Cleanup records, in registration
// order, the name of each function: cleanups run LIFO, so the recorded
// sequence read backwards IS the run order.
type cleanupRecorder struct {
	*testing.T
	mu    sync.Mutex
	names []string
}

func (r *cleanupRecorder) Cleanup(f func()) {
	name := runtime.FuncForPC(reflect.ValueOf(f).Pointer()).Name()
	r.mu.Lock()
	defer r.mu.Unlock()
	switch {
	case strings.Contains(name, "httptest.(*Server).Close"):
		name = "listener"
	case strings.Contains(name, "server.(*Server).Close"):
		name = "server"
	default:
		name = "database" // the env's own closure, registered before the helper
	}
	r.names = append(r.names, name)
}

// TestServeEnvOrder pins the helper's contract ONCE (design R-E4, review
// item 8: the static law checks presence, not order): an env that
// registers its database cleanup, then calls serveEnv, gets the run
// order listener, server, database — read from the registration
// sequence, with no clocks.
func TestServeEnvOrder(t *testing.T) {
	rec := &cleanupRecorder{T: t}
	rec.Cleanup(func() {}) // the database's cleanup: registered first by the env, runs last
	e := newEnv(t, nil)    // a real server for the handler (its own cleanups ride the real t)
	ts := serveEnv(rec, e.srv)
	t.Cleanup(ts.Close) // the recorder registered nothing real
	rec.mu.Lock()
	defer rec.mu.Unlock()
	if got := strings.Join(rec.names, ","); got != "database,server,listener" {
		t.Errorf("registration order = %s, want database,server,listener (run order listener, server, database)", got)
	}
}
