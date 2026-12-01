package server_test

// env_planes_serial_test.go — THE SERIAL PIN (openspec fix-env-planes-close,
// task 3; design R-E5; the server-ops delta "A closed server leaves no
// plane behind", the test-harness delta "A removed Close is a red pin"):
// finished envs leave no plane in the dump. Its law is AT MOST, never
// zero or equality: the baseline is read before the boots (an earlier
// test's Close may still be settling when it is), and after three envs
// finish the planes' frames are at most that baseline.
//
// THE NAMED MUTANTS (design R-E5): the helper's t.Cleanup(srv.Close)
// removed → red, naming the plugin AND tus frames (and the static law is
// red on every adopted site); initPlugins' AfterFunc line removed → red,
// naming the plugin frames (the plane never ends; the tus pool still
// does); Close's wait removed → NOT red: the AfterFunc still settles the
// plane and this pin polls — the teardown-rows pin (server_close_internal
//_test.go) is the one that reads at Close's return.

import (
	"context"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/server"
	"github.com/burgdev/testorama/internal/storage"
)

// planesSettleWait bounds the pin's own poll after the envs finished: a
// healthy Close settles the planes before it returns and the last frame
// leaves the dump within milliseconds (stopDetServer's loopsGoneWait is
// the precedent).
const planesSettleWait = 10 * time.Second

func TestFinishedEnvsLeaveNoPlane(t *testing.T) {
	// NO t.Parallel: while a serial test runs, no parallel test of the
	// binary runs (the testing package pauses them), so every plane in
	// the dump belongs to a finished env or to this test's own boots.
	before := serverLoops() // the baseline: compared against, never asserted zero

	t.Run("plain", func(t *testing.T) {
		ts := pinEnv(t, nil)
		requireFrames(t, "a booted hostless server",
			"server.(*Server).initPlugins.func1()", "server.(*Server).initPlugins.func2()",
			"server.(*Server).initPlugins.func3()", "server.(*pluginPlane).runGenerationDrainer(",
			"server.poolConsume[...](", "server.poolConsume[...].func1()")
		_ = ts
	})
	t.Run("jobsctx", func(t *testing.T) {
		jobsCtx, cancel := context.WithCancel(context.Background())
		t.Cleanup(cancel) // registered before the env: runs after its Close
		pinEnv(t, jobsCtx)
	})
	t.Run("runtime", func(t *testing.T) {
		// The detectors' env: a plugin runtime attached (a host, processes,
		// the generation's watcher), closed by stopDetServer.
		dir := t.TempDir()
		bootOneDetector(t, dir, filepath.Join(dir, "test.db"), nil, "", nil)
		requireFrames(t, "a booted server with a plugin runtime", "server.(*Server).startPluginRuntime.func2()")
	})

	// The envs finished: each subtest's cleanups ran at its end. Poll in
	// this test's OWN bounded loop (pollFor fails without the stacks) until
	// the planes' frames are AT MOST the baseline; at the bound, name the
	// survivors.
	deadline := time.Now().Add(planesSettleWait)
	for left := serverLoops(); left > before; left = serverLoops() {
		if time.Now().After(deadline) {
			t.Errorf("%d plane loop(s) still running %s after three finished envs (a leaked plane):\n%s", left-before, planesSettleWait, serverLoopStacks())
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
}

// pinEnv boots a server through the shared helper over its own database,
// with the JobsCtx the caller supplies (nil = Background), the database's
// cleanup registered before the helper (the env's law). The subtest's end
// runs the cleanups: listener, server, database.
func pinEnv(t *testing.T, jobsCtx context.Context) *httptest.Server {
	t.Helper()
	dir := t.TempDir()
	ctx := t.Context()
	d, err := db.Open(ctx, "sqlite://"+filepath.Join(dir, "pin.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	st, err := storage.NewFS(filepath.Join(dir, "objects"))
	if err != nil {
		t.Fatalf("open storage: %v", err)
	}
	cfg := &config.Config{
		Addr: ":0", DBURL: "sqlite://" + filepath.Join(dir, "pin.db"),
		StorageURL: "fs://" + filepath.Join(dir, "objects"), DiskCapRatio: 0.90,
		AutoCreateProjects: true,
		Limits:             config.Limits{MaxBodyBytes: 1 << 20, MaxFileBytes: 1 << 20},
	}
	svc := ingest.NewService(d, st, ingest.Options{AutoCreateProjects: true})
	t.Cleanup(func() { _ = d.Close() }) // before serveEnv: runs after the server's Close
	srv := server.NewWithOptions(cfg, d, st, svc, nil, server.Options{JobsCtx: jobsCtx, IPRatePerMin: -1})
	return serveEnv(t, srv)
}

// requireFrames fails when a live env's goroutine dump lacks one of the
// frames: the widened serverLoopFrames must be REAL frames (read from a
// dump by task 1), or the pin would count nothing and pass vacuously.
func requireFrames(t *testing.T, what string, frames ...string) {
	t.Helper()
	dump := goroutineDump()
	for _, f := range frames {
		if !strings.Contains(dump, f) {
			t.Errorf("%s: the goroutine dump has no frame %q — serverLoopFrames names a frame that does not exist", what, f)
		}
	}
}
