package server_test

// it_plugin_detectors_test.go — THE PRODUCTION WIRING of the detector
// plugin protocol (openspec add-detector-plugin-protocol, task 6, ZONE
// S), driven end to end through the real server with the REAL test
// plugin process (internal/plugin/testplugin in detector mode, through
// TESTORAMA_TESTPLUGIN_DETECTOR_MODE): no test-only attach call, the
// consumer's own poll, the admin plugin API and the audit, settings and
// outbox tables the wiring writes.
//
// THE ORACLES, one per spec scenario:
//
//   - "A plugin type matches in production wiring" and "Disable and
//     enable are seen": ingest to a plugin-typed defect, then the
//     operator's disable and enable round trip (TestPluginDetectorWiring).
//   - F4 and F5 to their ruled arc (a refused describe is restarting
//     three times, then disabled; never unavailable, never
//     unregistered): TestPluginDetectorDescribeRefusalArc.
//   - F6: a generation change across a respawn (new facts under the new
//     fp_gen, old facts frozen, the audit row, the event):
//     TestPluginDetectorGenerationChangesOnRespawn.
//   - round-2 SPOT 2, the persisted last-described generation: a
//     restart with a bumped generation fires the audit row and the
//     event once, a restart with the same generation fires nothing, and
//     the admins of exactly the enabling orgs are told:
//     TestPluginDetectorPersistedGenerationAcrossRestarts.
//   - the owner_changed row on a RELOAD (the server builds a new host
//     per reload, so the previous table must be handed over):
//     TestPluginDetectorOwnerChangedOnReload.
//   - "An org-stamped key with the plugin scope cannot register":
//     TestPluginDetectorOrgStampedKeyCannotRegister.

import (
	"context"
	"database/sql"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/server"
	"github.com/burgdev/testorama/internal/storage"
	"github.com/burgdev/testorama/internal/triage"
)

// The one detector plugin every scenario starts from.
const (
	detPluginID = "testorama.detector"
	detSlug     = "failing-file"
	detType     = "plugin:" + detSlug
	detProducer = detPluginID + "/" + detSlug
	// pluginGenRow is the settings row of the last-described generation
	// (design section 9), keyed by the ONE spelling, triage's
	// PluginGenRowPrefix: the value is the generation string.
	pluginGenRow = triage.PluginGenRowPrefix + detProducer
	// the action and the event the wiring writes on a changed generation.
	genChangedAction = "detector.plugin.generation_changed"
	genActivatedEvt  = "detector.generation.activated"
)

// detPluginSpec is one detector plugin under the env's plugin root: its
// manifest identity (id, slug, role), the double's mode ("" = the lawful
// "ok" double), extra env (generation, respawn, the request recorder) and
// the operator's plugins.yaml switch.
type detPluginSpec struct {
	id, slug, role string
	mode           string
	env            map[string]string
	disabled       bool
}

// detectorPluginManifest renders a detector plugin's manifest: one
// detector (id slug) serving one plugin:<slug> type with the role.
func detectorPluginManifest(id, slug, role string) string {
	return "id: " + id + "\nname: " + id + "\nversion: 1.0.0\napi: \">=1.2.0 <2.0.0\"\n" +
		"entrypoint: ./testplugin\ncapabilities: [provider:triage.detector]\n" +
		"detectors:\n  - id: " + slug + "\n    types:\n      - {name: plugin:" + slug + ", role: " + role + "}\n"
}

// detEnv is one full server boot with detector plugin(s) live: a
// pluginEnv (it_plugins_test.go: the admin calls, the status poll, the
// reference hello plugin) plus the specs it was booted from and its
// triage-settings hook (tune; a restart boots the same deploy plane).
type detEnv struct {
	*pluginEnv
	specs  []detPluginSpec
	tune   detTune
	reqLog string
}

// detTune is a boot's triage-settings hook: it answers the settings the
// server boots with, config dir in hand (plugins.yaml already written),
// so a scenario can spell the DEPLOY plane through the real loader — a
// triage.yaml under the config dir, triage.LoadSettings. nil = the fast
// default loops (fastDetSettings).
type detTune func(cfgDir string) *triage.Settings

// fastDetSettings is the harness's default triage settings: fast loops
// (the jsEnv precedent), so the park sweep that resolves a deterministic
// cause runs within a few hundred ms.
func fastDetSettings() *triage.Settings {
	settings := triage.DefaultSettings()
	settings.PollInterval = 200 * time.Millisecond
	settings.SweepInterval = 200 * time.Millisecond
	return &settings
}

// bootDetectorEnv writes the detector plugins under dir/plugins and
// boots the server over dir/dbPath (bootPluginEnv: the hello plugin
// joins the root). reuseDB rides bootPluginEnv's restart scenario.
func bootDetectorEnv(t *testing.T, dir, dbPath string, reuseDB *db.DB, specs ...detPluginSpec) *detEnv {
	t.Helper()
	return bootDetectorEnvTuned(t, dir, dbPath, reuseDB, nil, specs...)
}

// bootDetectorEnvTuned is bootDetectorEnv over a triage-settings hook.
func bootDetectorEnvTuned(t *testing.T, dir, dbPath string, reuseDB *db.DB, tune detTune, specs ...detPluginSpec) *detEnv {
	t.Helper()
	pluginRoot := filepath.Join(dir, "plugins")
	raw, err := os.ReadFile(buildTestPlugin(t))
	if err != nil {
		t.Fatal(err)
	}
	var y strings.Builder
	y.WriteString("enabled: true\ndir: " + pluginRoot + "\ndefaults:\n  timeout: 2s\n  fail: fail-open\nplugins:\n")
	for _, sp := range specs {
		d := filepath.Join(pluginRoot, sp.id)
		if err := os.MkdirAll(d, 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(d, "plugin.yaml"), []byte(detectorPluginManifest(sp.id, sp.slug, sp.role)), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(d, "testplugin"), raw, 0o755); err != nil { //nolint:gosec // G306: a test plugin's binary, written executable so the host the test starts can run it; G703: the test's own path, the plugin directory this test created under its temp root (fix-lint-gosec, R-LG-3, R-LG-4)
			t.Fatal(err)
		}
		mode := sp.mode
		if mode == "" {
			mode = "ok"
		}
		env := map[string]string{"TESTORAMA_TESTPLUGIN_DETECTOR_MODE": mode, "TESTPLUGIN_DETECTOR_TYPE": sp.slug, "TESTPLUGIN_DETECTOR_ROLE": sp.role}
		for k, v := range sp.env {
			env[k] = v
		}
		fmt.Fprintf(&y, "  - id: %s\n", sp.id)
		if sp.disabled {
			y.WriteString("    enabled: false\n")
		}
		y.WriteString("    env:\n")
		for _, k := range sortedKeys(env) {
			fmt.Fprintf(&y, "      %s: %q\n", k, env[k])
		}
	}
	e := &detEnv{pluginEnv: bootDetPluginEnvTuned(t, dir, dbPath, y.String(), pluginRoot, reuseDB, tune), specs: specs, tune: tune}
	for _, sp := range specs {
		if p := sp.env["TESTPLUGIN_DETECT_REQUEST_LOG"]; p != "" {
			e.reqLog = p
		}
	}
	return e
}

// bootDetPluginEnvTuned is bootPluginEnv's (it_plugins_test.go) body over
// a plugin root the caller already populated: the same db, storage,
// config manager, key-pepper and admin-token shape, minus the hello
// plugin, with the pre-auth rate cap off (the scenarios poll the
// candidates read faster than 600 requests a minute), over a
// triage-settings hook (detTune; nil = the harness's fast default loops).
func bootDetPluginEnvTuned(t *testing.T, dir, dbPath, pluginsYAML, pluginRoot string, reuseDB *db.DB, tune detTune) *pluginEnv {
	t.Helper()
	ctx := context.Background()
	var d *db.DB
	if reuseDB != nil {
		d = reuseDB
	} else {
		var err error
		d, err = server.OpenEnvDB(t, ctx, dbPath)
		if err != nil {
			t.Fatalf("open db: %v", err)
		}
		logWALSize(t, "after the open", dbPath)
		warmReadPool(t, ctx, d)
	}
	st, err := storage.NewFS(filepath.Join(dir, "objects"))
	if err != nil {
		t.Fatalf("open storage: %v", err)
	}
	cfgDir := filepath.Join(dir, "conf")
	if err := os.MkdirAll(cfgDir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cfgDir, "plugins.yaml"), []byte(pluginsYAML), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{
		Addr:               ":0",
		DBURL:              "sqlite://" + dbPath,
		StorageURL:         "fs://" + filepath.Join(dir, "objects"),
		DiskCapRatio:       0.90,
		AutoCreateProjects: true,
		AuthMode:           config.AuthKeys,
		AdminToken:         pluginAdminToken,
		KeyPepper:          "plugin-it-pepper",
		ConfigDir:          cfgDir,
		Limits: config.Limits{
			MaxBodyBytes: 100 << 20, MaxFileBytes: 50 << 20,
			MaxMultipartParts: 20000, ZipBombFactor: 10,
		},
	}
	mgr, err := config.NewManager(cfg, cfgDir, nil)
	if err != nil {
		t.Fatalf("config manager: %v", err)
	}
	svc := ingest.NewService(d, st, ingest.Options{
		AutoCreateProjects: true,
		DiskCapRatio:       cfg.DiskCapRatio,
		Disk:               ops.NewChecker(filepath.Join(dir, "objects")),
	})
	// the triage settings: the harness's fast loops, or the scenario's own
	// (detTune: a deploy plane spelled through the real loader)
	settings := tune.orFast(cfgDir)
	jobsCtx, jobsCancel := context.WithCancel(context.Background())
	loopsBefore := serverLoops()
	srv := server.NewWithOptions(cfg, d, st, svc, nil, server.Options{
		Manager: mgr, JobsCtx: jobsCtx, Triage: settings, IPRatePerMin: -1})
	ts := httptest.NewServer(srv.Handler())
	// THE STOP IS UNCONDITIONAL (the seed trigger oracles' fix round, the
	// leak): registered at the boot, so a FAILED test stops its server
	// exactly like a passed one — see stopDetServer.
	t.Cleanup(func() { stopDetServer(t, srv, ts, d, jobsCancel, reuseDB == nil, loopsBefore) })
	return &pluginEnv{t: t, url: ts.URL, client: ts.Client(), dbh: d, dbPath: dbPath,
		cfgDir: cfgDir, pluginRoot: pluginRoot, mgr: mgr, srv: srv, jobsCancel: jobsCancel}
}

// The stop's bounds. pluginTeardownWait covers the host's own stop (a
// 30 s drain-and-kill budget, routes_plugin.go stopRuntime) and the
// drainers' bounded writes; loopsGoneWait is 20× the slowest loop
// cadence the server starts on its base context (the tracker plane's
// 500 ms poll; the triage consumer's and the live sweeper's are the
// harness's 200 ms): a loop ends at its next tick, and a pass caught
// mid-flight returns at its first query under the cancelled context.
const (
	pluginTeardownWait = 60 * time.Second
	loopsGoneWait      = 10 * time.Second
)

// stopDetServer stops one booted server UNCONDITIONALLY, in the safe
// order. Before this, the cleanup cancelled only the plugin plane's
// context and closed the listener: the loops the server starts on its
// OWN base context — the tracker plane, the triage consumer, the live
// tailer — never learned of it and kept ticking against the test's
// deleted temp dir for the rest of the binary's life (every tick a wave
// of "tracker plane pass failed (retrying)" lines). THE ORDER: the
// plugin plane first (jobsCancel: the host stops its processes by the
// pid it recorded for each — grace, then the process-group kill — and
// reaps them; the drainers write the teardown audit rows), then the
// listener, then srv.Close (the base context's loops end at their next
// tick), then a bounded wait until no loop beyond the ones running
// before the boot is left on the goroutine profile, then the db. Every
// wait is bounded and never skips a step: a teardown that does not
// settle logs and the stop proceeds; loops that outlive the wait are
// the test's failure.
func stopDetServer(t *testing.T, srv *server.Server, ts *httptest.Server, d *db.DB, jobsCancel context.CancelFunc, ownDB bool, loopsBefore int) {
	t.Helper()
	jobsCancel()
	select {
	case <-srv.WaitPluginTeardown():
	case <-time.After(pluginTeardownWait):
		t.Logf("harness: the plugin teardown did not settle within %s; stopping the server regardless", pluginTeardownWait)
	}
	ts.Close()
	srv.Close()
	deadline := time.Now().Add(loopsGoneWait)
	for left := serverLoops(); left > loopsBefore; left = serverLoops() {
		if time.Now().After(deadline) {
			t.Errorf("harness: %d server loop(s) still running %s after srv.Close (a leaked server):\n%s", left-loopsBefore, loopsGoneWait, serverLoopStacks())
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	if ownDB {
		if err := d.Close(); err != nil {
			t.Logf("harness: close db: %v", err)
		}
	}
}

// serverLoopFrames are the goroutine frames of the server's background
// loops (the tracker plane's two, the triage consumer's two, the live
// manager's three), and — fix-env-planes-close, design R-E5 — the
// plugin plane's and the tus completion pool's: what serverLoops counts
// and serverLoopStacks shows. Read from a real goroutine dump, never
// from a design's list: the plane's four own goroutines are
// initPlugins.func1 (the audit drainer), func2 (the planeDone closer),
// func3 (the idle watcher) and runGenerationDrainer; a runtime attached
// adds startPluginRuntime.func2 (its watcher); the tus pool prints as
// poolConsume[...] (the dispatcher; a generic instantiation, so the
// frame carries the bracket) and poolConsume[...].func1 (each worker).
// Each string matches a FRAME line only — the "created by" lines carry
// no parenthesis or call suffix after the name — so a count is a count
// of live goroutines, not of their parents.
var serverLoopFrames = []string{
	"tracker.(*Plane).loop(",
	"triage.(*Consumer).loop(",
	"live.(*Manager).tailLoop(",
	"live.(*Manager).loop(",
	"live.(*Manager).bridge(",
	// the plugin plane (routes_plugin.go initPlugins)
	"server.(*Server).initPlugins.func1()",
	"server.(*Server).initPlugins.func2()",
	"server.(*Server).initPlugins.func3()",
	"server.(*pluginPlane).runGenerationDrainer(",
	// a generation's watcher (startPluginRuntime)
	"server.(*Server).startPluginRuntime.func2()",
	// the tus completion pool (tus.go poolConsume): the dispatcher and
	// every worker
	"server.poolConsume[...](",
	"server.poolConsume[...].func1()",
}

// serverLoops counts the goroutines running one of the server's loops
// (a whole-process goroutine dump; the harness's tests run serially, so
// the count is the live servers' — the boot's own baseline, taken before
// NewWithOptions, is what the stop compares against).
func serverLoops() int {
	dump := goroutineDump()
	n := 0
	for _, frame := range serverLoopFrames {
		n += strings.Count(dump, frame)
	}
	return n
}

// serverLoopStacks answers the goroutines running a server loop, verbatim.
func serverLoopStacks() string {
	var out []string
	for _, g := range strings.Split(goroutineDump(), "\n\n") {
		for _, frame := range serverLoopFrames {
			if strings.Contains(g, frame) {
				out = append(out, g)
				break
			}
		}
	}
	return strings.Join(out, "\n\n")
}

func goroutineDump() string {
	buf := make([]byte, 1<<20)
	for {
		n := runtime.Stack(buf, true)
		if n < len(buf) {
			return string(buf[:n])
		}
		buf = make([]byte, 2*len(buf))
	}
}

// THE WAITS' INSTRUMENTATION (the seed trigger oracles' fix round): every
// pollFor times itself and logs what it cost — its duration, its polls,
// the SQLITE_BUSY reads it absorbed (busyReads) and its bound. The
// timing tables above S1 and S2 (it_plugin_seed_trigger_test.go) cite
// these lines; visible with -v.
func pollFor(t *testing.T, d time.Duration, what string, cond func() bool) {
	t.Helper()
	start := time.Now()
	busyBefore := busyReads.Load()
	polls := 0
	deadline := start.Add(d)
	for time.Now().Before(deadline) {
		if cond() {
			logWait(t, what, start, fmt.Sprintf("%d poll(s)", polls+1), busyBefore, d)
			return
		}
		polls++
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("timed out after %s and %d poll(s) (%d busy read(s)) waiting for %s; bound %s",
		time.Since(start).Round(time.Millisecond), polls, busyReads.Load()-busyBefore, what, d)
}

// warmReadPool retains every connection of the read pool and opens them
// all before the server boots — THE HARNESS CONTROL the seed trigger
// oracles' fix round measured its way to. The pool admits 8 connections
// (db.openSQLite) but retains 2 idle ones (database/sql's default), so
// every burst of more than two readers — the server's loops and a test's
// polls — closes and reopens connections, and EVERY new connection parses
// the whole schema and runs the DSN pragmas; one of those pragmas begins a
// write transaction (_btreeBeginTrans with wrflag=1 under applyQueryParams,
// the goroutine capture of the fix round), so a reader opening a
// connection waits on the single writer and the writer on it, up to
// busy_timeout (30 s). Under -race at load 16–40 that measured as 2 s
// reads and ~31 s stalls — exactly busy_timeout, every connection
// answering SQLITE_BUSY at once and recovering after — with no product
// cadence involved (the WAL never passed 400 frames). At native speed it
// is milliseconds, and production's own concern (reported, not fixed
// here); here the pool is opened once, in the boot, so the oracles' clocks
// measure the seed job's cadences and not connection setup.
func warmReadPool(t *testing.T, ctx context.Context, d *db.DB) {
	t.Helper()
	start := time.Now()
	n := d.Read.Stats().MaxOpenConnections
	if n <= 0 {
		n = 8
	}
	d.Read.SetMaxIdleConns(n)
	var wg sync.WaitGroup
	errs := make(chan error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs <- d.Read.PingContext(ctx)
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("open the read pool's %d connections: %v", n, err)
		}
	}
	t.Logf("step %q: %d connections in %s (at %s)", "warmReadPool", n, time.Since(start).Round(time.Millisecond), start.Format("15:04:05.000"))
}

// logWALSize records the database file's size and its WAL's size and live
// frame count (the checkpoint evidence: a WAL past SQLite's 1000-frame
// auto-checkpoint threshold is backfilled by the next commit, under every
// reader's busy_timeout). The frame count is the wal-index header's
// mxFrame, a native-order u32 at offset 16 of the -shm file.
func logWALSize(t *testing.T, when, dbPath string) {
	t.Helper()
	var db, wal int64
	if st, err := os.Stat(dbPath); err == nil {
		db = st.Size()
	}
	if st, err := os.Stat(dbPath + "-wal"); err == nil {
		wal = st.Size()
	}
	frames := ""
	if raw, err := os.ReadFile(dbPath + "-shm"); err == nil && len(raw) >= 20 && binary.LittleEndian.Uint32(raw[0:4]) == 3007000 { //nolint:gosec // G304: the test's own SQLite database's shm file, a path under the dir bootDetectorEnv received, the test's temp dir (fix-lint-gosec, R-LG-4)
		frames = fmt.Sprintf(", %d live frames", binary.LittleEndian.Uint32(raw[16:20]))
	}
	t.Logf("sqlite files %s: db %d bytes, wal %d bytes%s", when, db, wal, frames)
}

// logWait is one wait's record; polls says how the wait polled.
func logWait(t *testing.T, what string, start time.Time, polls string, busyBefore int64, bound time.Duration) {
	t.Helper()
	t.Logf("wait %q: %s over %s, %d busy read(s); bound %s", what,
		time.Since(start).Round(time.Millisecond), polls, busyReads.Load()-busyBefore, bound)
}

// The test-own reads' lock-contention retry (db.RetryOnBusy): a WAL
// reader can meet a checkpoint or a recovering peer under load — seen
// once as SQLITE_BUSY in this file's own facts query while the triage
// package ran beside it (the final re-check's note on
// TestPluginDetectorGenerationChangesOnRespawn), and again in S2 under
// the seed trigger oracles' fix round, PAST this budget's attempts (the
// note at busyAttempts). Bounded on purpose: a permanently held lock
// must surface, not spin.
const (
	busyAttempts = 5
	busyPause    = 20 * time.Millisecond
)

// busyReads counts the test-own reads that answered SQLITE_BUSY — each
// contention of a retried read, each busy poll of an absorbed one: a
// wait's log line reports the delta over the wait.
var busyReads atomic.Int64

// readBusy runs one test-own read, restarting it WHOLE while SQLite
// reports lock contention; any other error, or contention past the last
// attempt, is fatal as the plain read was. A read that contended logs
// its streak — the evidence the budget is sized on — and a read that
// contended for seconds records the goroutines inside SQLite at that
// moment (who held the lock: the diagnostic the seed trigger oracles'
// fix round was diagnosed by).
func readBusy(t *testing.T, what string, read func() error) {
	t.Helper()
	start, hits := time.Now(), 0
	_, err := db.RetryOnBusy(context.Background(), busyAttempts, busyPause, func() (struct{}, error) {
		attemptStart := time.Now()
		watch := time.AfterFunc(slowRead, func() {
			t.Logf("busy read %q: one attempt has been inside SQLite for %s; the goroutines inside SQLite NOW:\n%s", what, time.Since(attemptStart).Round(time.Millisecond), sqliteGoroutines())
		})
		err := read()
		watch.Stop()
		if db.IsSQLiteBusy(err) {
			hits++
			busyReads.Add(1)
			t.Logf("busy read %q: one attempt answered SQLITE_BUSY after %s", what, time.Since(attemptStart).Round(time.Millisecond))
		}
		return struct{}{}, err
	})
	if hits > 0 {
		t.Logf("busy read %q: %d contention(s) over %s", what, hits, time.Since(start).Round(time.Millisecond))
	}
	if err != nil {
		t.Fatalf("%s: %v", what, err)
	}
}

// slowRead is the attempt length past which a contended read records the
// SQLite goroutines: a busy_timeout is 30 s and a healthy read is
// milliseconds, so anything past a few seconds is a lock held long.
const slowRead = 2 * time.Second

// sqliteGoroutines answers the goroutines that touch the database layer —
// the SQLite driver's frames (the lock's waiters, with the call they
// wait in) and the product's own frames (the holder: a goroutine that
// keeps a transaction open while it waits elsewhere) — every frame kept
// (the file:line lines only for the product's), so no holder is cut off.
func sqliteGoroutines() string {
	var out []string
	for _, g := range strings.Split(goroutineDump(), "\n\n") {
		if !strings.Contains(g, "modernc.org/sqlite") && !strings.Contains(g, "database/sql") && !strings.Contains(g, "testorama/internal/") {
			continue
		}
		lines := strings.Split(g, "\n")
		keep := []string{lines[0]}
		for i := 1; i+1 < len(lines) || (i < len(lines) && strings.HasPrefix(lines[i], "created by")); i += 2 {
			fn := strings.TrimSpace(lines[i])
			if !strings.Contains(fn, "sqlite") && !strings.Contains(fn, "database/sql") && !strings.Contains(fn, "testorama/") &&
				!strings.Contains(fn, "goose") && !strings.Contains(fn, "errgroup") && !strings.Contains(fn, "created by") {
				continue
			}
			keep = append(keep, fn)
			if i+1 < len(lines) && strings.Contains(lines[i+1], "testorama/") {
				keep = append(keep, strings.TrimSpace(lines[i+1]))
			}
		}
		out = append(out, strings.Join(keep, "\n"))
	}
	return strings.Join(out, "\n\n")
}

// orFast answers the hook's settings, or the harness's fast defaults.
func (tune detTune) orFast(cfgDir string) *triage.Settings {
	if tune == nil {
		return fastDetSettings()
	}
	return tune(cfgDir)
}

func sortedKeys(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j] < out[j-1]; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

// bootOneDetector boots the server with the one detector plugin and
// waits for it to run. env adds to the double's environment.
func bootOneDetector(t *testing.T, dir, dbPath string, reuseDB *db.DB, mode string, env map[string]string) *detEnv {
	t.Helper()
	spec := detPluginSpec{id: detPluginID, slug: detSlug, role: "primary", mode: mode, env: env}
	e := bootDetectorEnv(t, dir, dbPath, reuseDB, spec)
	start, busyBefore := time.Now(), busyReads.Load()
	e.waitPluginState(detPluginID, "running")
	logWait(t, "the first process running (the boot)", start, "hot polls (waitFor)", busyBefore, 20*time.Second)
	return e
}

// --- the per-org record's read (design section 3's two reset moments) ------------

// producerRecords reads the plugin's per-org triage records (the read
// seam), keyed by org.
func (e *detEnv) producerRecords(t *testing.T) map[string]triage.PluginProducerRecord {
	t.Helper()
	out := map[string]triage.PluginProducerRecord{}
	for _, r := range e.srv.PluginProducerRecords(detPluginID) {
		out[r.Org] = r
	}
	return out
}

// waitProducerCount waits until the org's record for the plugin reads the
// consecutive-failure count n (the entry present), and answers it.
func (e *detEnv) waitProducerCount(t *testing.T, org string, n int) triage.PluginProducerRecord {
	t.Helper()
	var got triage.PluginProducerRecord
	pollFor(t, 30*time.Second, fmt.Sprintf("org %s's count for the plugin to read %d", org, n), func() bool {
		got = e.producerRecords(t)[org]
		return got.Producer != "" && got.Consecutive == n
	})
	return got
}

// waitRespawned waits for the plugin's n-th respawned process: the
// status row reads running AND n restarts (the host counts a restart in
// the step that publishes running, the describe already set). "running"
// alone is also what a crashed plugin still reads until the host has
// published the death, and a failure ingested in the respawn's gap after
// such a read parks past every wait here (the park's retry is minutes).
func (e *detEnv) waitRespawned(t *testing.T, n int) {
	t.Helper()
	pollFor(t, 30*time.Second, fmt.Sprintf("the plugin's respawn %d", n), func() bool {
		code, out := e.call(http.MethodGet, "/api/v1/plugins/"+detPluginID, nil, "")
		data, _ := out["data"].(map[string]any)
		return code == http.StatusOK && data["state"] == "running" && data["restarts"] == float64(n)
	})
}

// waitSeedMarkerComplete waits until the seed job's pass over the
// project's plugin type completed: from then on the unit is current under
// the same config and generation, and the seed job makes no call of its
// own (new failures do not make it pending again).
func (e *detEnv) waitSeedMarkerComplete(t *testing.T, project, typ string) {
	t.Helper()
	pollFor(t, 90*time.Second, "the seed job's pass over "+project+"/"+typ+" to complete", func() bool {
		var m struct {
			CompletedAt int64 `json:"completedAt"`
		}
		raw, ok := e.seedMarkerRaw(t, project, typ)
		return ok && json.Unmarshal([]byte(raw), &m) == nil && m.CompletedAt > 0
	})
}

// seedMarkerRaw answers the seed marker's stored bytes (ok = the row is
// present); a BUSY read retries through readBusy.
func (e *detEnv) seedMarkerRaw(t *testing.T, project, typ string) (raw string, ok bool) {
	t.Helper()
	readBusy(t, "seed marker read", func() error {
		raw, ok = "", false
		err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(
			`SELECT value FROM settings WHERE name = ?`), "triage.detection.seed:"+project+":"+typ).Scan(&raw)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		ok = err == nil
		return err
	})
	return raw, ok
}

// --- the scenario helpers --------------------------------------------------------

// ensureProject adds a project of the default org (the jsHookWorld
// precedent) when it does not exist yet.
func (e *detEnv) ensureProject(t *testing.T, project string) {
	t.Helper()
	if n := countRowsBusy(t, e.dbh, `SELECT COUNT(*) FROM projects WHERE id = ?`, project); n > 0 {
		return
	}
	if _, err := e.dbh.Write.ExecContext(context.Background(), e.dbh.Rebind(
		`INSERT INTO projects (id, name, org_id, space_id, created_at) VALUES (?, ?, 'org_00000000000000000000000001', NULL, ?)`), project, project, time.Now().UnixMilli()); err != nil {
		t.Fatalf("seed project %s: %v", project, err)
	}
}

// enablePluginType puts the project on THE plugin type.
func (e *detEnv) enablePluginType(t *testing.T, project string) {
	t.Helper()
	e.enableType(t, project, detType)
}

// enableType puts the project on a plugin type: enabled as the active
// set's async entry and the primary, with the builtin fallback.
func (e *detEnv) enableType(t *testing.T, project, typ string) {
	t.Helper()
	code, out := e.call(http.MethodPut, "/api/v1/projects/"+project+"/settings", map[string]any{
		"values": map[string]any{"fingerprint_policy": map[string]any{
			"enabled": []string{"top", "bottom", typ}, "primary": typ, "fallback": "top"}}}, "")
	if code != http.StatusOK {
		t.Fatalf("the policy save = %d %v", code, out)
	}
}

// editPluginsYAML rewrites the config dir's plugins.yaml through fn.
func (e *detEnv) editPluginsYAML(t *testing.T, fn func(string) string) {
	t.Helper()
	path := filepath.Join(e.cfgDir, "plugins.yaml")
	raw, err := os.ReadFile(path) //nolint:gosec // G304: the test's own path, plugins.yaml under the env's config dir, a child of t.TempDir() (fix-lint-gosec, R-LG-4)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(fn(string(raw))), 0o600); err != nil {
		t.Fatal(err)
	}
}

// reload issues a plain config reload.
func (e *detEnv) reload(t *testing.T) {
	t.Helper()
	if _, err := e.mgr.Reload(); err != nil {
		t.Fatalf("the plain reload: %v", err)
	}
}

// waitPlaneOff waits until the plugin plane answers 503 with the reason.
func (e *detEnv) waitPlaneOff(t *testing.T, needle string) {
	t.Helper()
	pollFor(t, 30*time.Second, "the plugin plane to go off ("+needle+")", func() bool {
		code, out := e.call(http.MethodGet, "/api/v1/plugins", nil, "")
		msg, _ := out["message"].(string)
		return code == http.StatusServiceUnavailable && strings.Contains(msg, needle)
	})
}

// assertUnwired asserts what an unwired bridge answers: no plugin row in
// the candidates read, and a plugin-typed failure UNREGISTERED (the
// declared fallback at once, never a park), the plugin never called.
func (e *detEnv) assertUnwired(t *testing.T, project, ref, uuid string) {
	t.Helper()
	if byType, tier0 := e.candidates(t, project); len(byType) != 0 || tier0 == nil {
		t.Fatalf("with the bridge unwired the candidates read lists no plugin type and still carries tier0, got plugins %v", byType)
	}
	calls := e.detectCalls(t)
	e.uploadFailure(t, ref, uuid, "boom "+ref)
	res := e.waitResultOf(t, ref)
	e.waitFallbackResolved(t, res)
	if e.detectCalls(t) != calls {
		t.Fatal("an unwired plugin is not called")
	}
}

// uploadFailure posts one failed allure2-shaped result with the message
// through the real ingest API (the project batch lane, auto-resolve by
// ref). The plugin's lawful Key is the status plus the message's first
// line, so two failures with one message share a shape.
func (e *detEnv) uploadFailure(t *testing.T, ref, uuid, message string) {
	t.Helper()
	body := map[string]any{
		"historyId": "hist-" + uuid, "name": "login-" + uuid, "fullName": "Suite.login-" + uuid,
		"status":        "failed",
		"statusDetails": map[string]any{"message": message, "trace": "at Spec.js:1"},
	}
	raw, _ := json.Marshal(body)
	req, err := http.NewRequest(http.MethodPost, e.url+"/api/v1/projects/demo/uploads?testrun_ref="+ref, strings.NewReader(string(raw)))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+pluginAdminToken)
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		t.Fatalf("upload %s = %d %v", ref, resp.StatusCode, out)
	}
}

// resultOf answers the one result a ref uploaded ("" until it lands).
// The row is committed before the upload answers, so "" is the read's
// own contention or the row's absence — never a late write; a BUSY read
// retries through readBusy.
func (e *detEnv) resultOf(t *testing.T, ref string) string {
	t.Helper()
	var id string
	readBusy(t, "result query", func() error {
		id = ""
		err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(
			`SELECT r.id FROM test_results r JOIN testruns t ON t.id = r.testrun_id WHERE t.external_ref = ?`), ref).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		return err
	})
	return id
}

// waitResultOf waits for the ref's result to land and answers its id.
func (e *detEnv) waitResultOf(t *testing.T, ref string) string {
	t.Helper()
	var id string
	pollFor(t, 20*time.Second, "the result of "+ref, func() bool {
		id = e.resultOf(t, ref)
		return id != ""
	})
	return id
}

// pluginFact is one stored plugin fact of a result.
type pluginFact struct {
	fpType, detectorID, fpGen, hash string
}

// pluginFacts lists a result's stored plugin facts (detector_id set).
func (e *detEnv) pluginFacts(t *testing.T, result string) []pluginFact {
	t.Helper()
	var out []pluginFact
	readBusy(t, "facts query", func() error {
		out = nil
		rows, err := e.dbh.Read.QueryContext(context.Background(), e.dbh.Rebind(
			`SELECT fp_type, detector_id, fp_gen, hash FROM result_fingerprints WHERE result_id = ? AND detector_id <> ''`), result)
		if err != nil {
			return err
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var f pluginFact
			if err := rows.Scan(&f.fpType, &f.detectorID, &f.fpGen, &f.hash); err != nil {
				return err
			}
			out = append(out, f)
		}
		return rows.Err()
	})
	return out
}

// waitPluginFact waits for the result's plugin fact under the fp_gen.
func (e *detEnv) waitPluginFact(t *testing.T, result, fpGen string) pluginFact {
	t.Helper()
	var got pluginFact
	pollFor(t, 20*time.Second, "the plugin fact of "+result+" under "+fpGen, func() bool {
		for _, f := range e.pluginFacts(t, result) {
			if f.fpGen == fpGen {
				got = f
				return true
			}
		}
		return false
	})
	return got
}

// fallbackResolution describes how a result whose plugin primary is
// deterministically unavailable resolved under the declared fallback.
type fallbackResolution struct {
	defect  string // the defect it attached to ("" when it minted a queue row)
	queueFP string // the queue row's builtin type ("" when it attached)
}

// waitFallbackResolved waits for a result whose plugin primary is
// deterministically unavailable (plugin_disabled) to resolve under the
// declared builtin fallback within the consumer's next batches, never
// a park hour: no park row stays open, the plugin is not called and
// stores nothing for it, and the result either attaches to a defect or
// mints its queue row under a BUILTIN type (never the plugin type).
func (e *detEnv) waitFallbackResolved(t *testing.T, result string) fallbackResolution {
	t.Helper()
	var got fallbackResolution
	pollFor(t, 30*time.Second, "the immediate fallback of "+result, func() bool {
		if countRows(t, e.dbh, `SELECT COUNT(*) FROM result_fp_parks WHERE result_id = ? AND resolved_at IS NULL`, result) > 0 {
			return false
		}
		if len(e.pluginFacts(t, result)) > 0 {
			return false
		}
		if d := e.resultDefect(t, result); d != "" {
			got = fallbackResolution{defect: d}
			return true
		}
		// The fallback's own shape: a queue row under top this result
		// joins (claims-on-attach: a same-shape failure that parked
		// earlier already opened the row, whose sample stays that failure).
		top := e.builtinHash(t, result, "top")
		for _, r := range e.queueRows(t, "demo") {
			fp, _ := r["fpType"].(string)
			sample, _ := r["resultId"].(string)
			if fp == "top" && top != "" && e.builtinHash(t, sample, "top") == top {
				got = fallbackResolution{queueFP: fp}
				return true
			}
		}
		return false
	})
	return got
}

// claimShape describes how a failure whose plugin fact stored resolved
// through the plugin type.
type claimShape struct {
	attached bool   // it attached to a defect
	queueFP  string // an open queue row of this type carries it (its sample or its shape)
	parked   bool   // it sits in an open park row of the plugin type
}

// waitPluginClaimed waits for a failure whose plugin fact is stored to
// be CLAIMED by the plugin type, on one of the two lawful paths (design
// 4.2): the consumer's batch stored the fact and the ladder attached it
// or minted the plugin type's queue row in the same batch; or the seed
// job held the plugin's in-flight lock when the batch arrived, the group
// was skipped, the failure parked transient and the attach follows on
// the park sweep (its delta is minutes: the triage suite pins that path,
// "Recovery re-drives the park").
func (e *detEnv) waitPluginClaimed(t *testing.T, result string) claimShape {
	t.Helper()
	var got claimShape
	pollFor(t, 20*time.Second, "the plugin-typed claim of "+result, func() bool {
		if e.resultDefect(t, result) != "" {
			got = claimShape{attached: true}
			return true
		}
		for _, r := range e.queueRows(t, "demo") {
			if rid, _ := r["resultId"].(string); rid == result && r["fpType"] == detType {
				got = claimShape{queueFP: detType}
				return true
			}
		}
		if countRowsBusy(t, e.dbh, `SELECT COUNT(*) FROM result_fp_parks WHERE result_id = ? AND fp_type = ? AND resolved_at IS NULL`,
			result, detType) == 1 {
			got = claimShape{parked: true}
			return true
		}
		return false
	})
	return got
}

// countRowsBusy is countRows (it_plugins_test.go) restarted on SQLite lock
// contention (readBusy): the park count waitPluginClaimed polls sits on
// TestPluginDetectorGenerationChangesOnRespawn's path under load.
func countRowsBusy(t *testing.T, d *db.DB, query string, args ...any) int {
	t.Helper()
	var n int
	readBusy(t, fmt.Sprintf("count %q", query), func() error {
		return d.Read.QueryRowContext(context.Background(), d.Rebind(query), args...).Scan(&n)
	})
	return n
}

// defectClaimsHash reports whether a defect's claims carry the hash
// under the plugin type.
func (e *detEnv) defectClaimsHash(t *testing.T, project, defect, hash string) bool {
	t.Helper()
	code, out := e.call(http.MethodGet, "/api/v1/projects/"+project+"/defects/"+defect+"/fingerprints", nil, "")
	if code != http.StatusOK {
		t.Fatalf("the defect's fingerprints = %d %v", code, out)
	}
	raw, _ := json.Marshal(out["data"])
	return strings.Contains(string(raw), hash)
}

// builtinHash answers a result's stored hash under a builtin type ("" = none).
func (e *detEnv) builtinHash(t *testing.T, result, fpType string) string {
	t.Helper()
	var h string
	readBusy(t, "builtin hash read", func() error {
		h = ""
		err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(
			`SELECT hash FROM result_fingerprints WHERE result_id = ? AND fp_type = ?`), result, fpType).Scan(&h)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		return err
	})
	return h
}

// detectCalls counts the detector.detect requests the plugin process
// recorded (the double's TESTPLUGIN_DETECT_REQUEST_LOG).
func (e *detEnv) detectCalls(t *testing.T) int {
	t.Helper()
	raw, err := os.ReadFile(e.reqLog)
	if err != nil {
		if os.IsNotExist(err) {
			return 0
		}
		t.Fatal(err)
	}
	return len(strings.Split(strings.TrimSpace(string(raw)), "\n"))
}

// queueRows lists the project's open queue rows.
func (e *detEnv) queueRows(t *testing.T, project string) []map[string]any {
	t.Helper()
	code, out := e.call(http.MethodGet, "/api/v1/projects/"+project+"/triage/queue?state=open", nil, "")
	if code != http.StatusOK {
		t.Fatalf("queue = %d %v", code, out)
	}
	raw, _ := json.Marshal(out["data"])
	var items []map[string]any
	_ = json.Unmarshal(raw, &items)
	return items
}

// waitQueueRow waits for an open queue row of the fp type and answers it.
func (e *detEnv) waitQueueRow(t *testing.T, project, fpType string) map[string]any {
	t.Helper()
	var got map[string]any
	pollFor(t, 20*time.Second, "an open queue row of "+fpType, func() bool {
		for _, r := range e.queueRows(t, project) {
			if r["fpType"] == fpType {
				got = r
				return true
			}
		}
		return false
	})
	return got
}

// confirmQueue confirms a queue row and answers the defect id.
func (e *detEnv) confirmQueue(t *testing.T, project, rowID string) string {
	t.Helper()
	code, out := e.call(http.MethodPost, "/api/v1/projects/"+project+"/triage/queue/"+rowID+"/confirm", map[string]any{}, "")
	if code != http.StatusOK {
		t.Fatalf("confirm %s = %d %v", rowID, code, out)
	}
	data, _ := out["data"].(map[string]any)
	id, _ := data["defectId"].(string)
	if id == "" {
		t.Fatalf("confirm answers no defectId: %v", out)
	}
	return id
}

// resultDefect answers the defect a result attached to ("" = none).
func (e *detEnv) resultDefect(t *testing.T, result string) string {
	t.Helper()
	var d sql.NullString
	readBusy(t, "result defect", func() error {
		d = sql.NullString{}
		return e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(
			`SELECT defect_id FROM test_results WHERE id = ?`), result).Scan(&d)
	})
	return d.String
}

// auditRows lists the audit rows of one action, oldest first.
func (e *detEnv) auditRows(t *testing.T, action string) []map[string]any {
	t.Helper()
	var out []map[string]any
	readBusy(t, "audit query", func() error {
		out = nil
		rows, err := e.dbh.Read.QueryContext(context.Background(), e.dbh.Rebind(
			`SELECT target, old_value, new_value FROM audit_log WHERE action = ? ORDER BY created_at, id`), action)
		if err != nil {
			return err
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var target, oldV, newV string
			if err := rows.Scan(&target, &oldV, &newV); err != nil {
				return err
			}
			var before, after any
			_ = json.Unmarshal([]byte(oldV), &before)
			_ = json.Unmarshal([]byte(newV), &after)
			out = append(out, map[string]any{"target": target, "before": before, "after": after})
		}
		return rows.Err()
	})
	return out
}

// activationEvents lists the generation activation outbox rows: org,
// payload.
func (e *detEnv) activationEvents(t *testing.T) []struct{ org, payload string } {
	t.Helper()
	var out []struct{ org, payload string }
	readBusy(t, "outbox query", func() error {
		out = nil
		rows, err := e.dbh.Read.QueryContext(context.Background(), e.dbh.Rebind(
			`SELECT org_id, payload FROM event_outbox WHERE event_type = ? ORDER BY created_at, id`), genActivatedEvt)
		if err != nil {
			return err
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var r struct{ org, payload string }
			if err := rows.Scan(&r.org, &r.payload); err != nil {
				return err
			}
			out = append(out, r)
		}
		return rows.Err()
	})
	return out
}

// settingValue answers a settings row's value ("" = absent). AN ABSENT
// ROW IS AN ANSWER, NOT A FAILURE: a first sight's booking is the
// drainer's asynchronous write (routes_plugin.go:213), so the oracles'
// first-sight waits START before the row exists and must wait, not die
// on their first read (the final review's addendum F3: since 36888dd4
// sql.ErrNoRows went through readBusy's fatal, and such a poll failed
// with `settings read: sql: no rows`); only a busy database is retried
// (readBusy). The one readBusy user that polls a point row which may
// legitimately be absent.
func (e *detEnv) settingValue(t *testing.T, name string) string {
	t.Helper()
	var v string
	readBusy(t, "settings read", func() error {
		v = ""
		err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(`SELECT value FROM settings WHERE name = ?`), name).Scan(&v)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		return err
	})
	return v
}

// candidates reads the detection policy candidates and answers the
// plugins[] entries by type: each type's OWNER row (the entry the
// editor's row model shows — web detectionPolicy.ts pluginRowsOf: a
// non-conflict entry first, then the id that sorts first in BYTE order),
// never a conflict loser's (candidateRows answers every row). A type one
// plugin declares is its owner's row alone, so the single-declarer
// scenarios read exactly as before the conflict loser was listed.
func (e *detEnv) candidates(t *testing.T, project string) (map[string]map[string]any, map[string]any) {
	t.Helper()
	rows, tier0 := e.candidateRows(t, project)
	byType := map[string]map[string]any{}
	for typ, list := range rows {
		byType[typ] = candidateOwnerRow(list)
	}
	return byType, tier0
}

// candidateOwnerRow answers the row the editor shows for a type's
// entries: a non-conflict entry before a conflict one, then the smaller
// plugin id in byte order (the server's own ownership rule, design 2.2).
func candidateOwnerRow(list []map[string]any) map[string]any {
	best := list[0]
	for _, it := range list[1:] {
		rank := func(m map[string]any) int {
			if m["state"] == "conflict" {
				return 1
			}
			return 0
		}
		if rank(it) < rank(best) || (rank(it) == rank(best) && it["pluginId"].(string) < best["pluginId"].(string)) {
			best = it
		}
	}
	return best
}

// candidateRows reads the detection policy candidates and answers EVERY
// plugins[] entry per type in the read's own order (the host's snapshot
// order: plugin id, so a type's owner comes before its conflict losers).
func (e *detEnv) candidateRows(t *testing.T, project string) (map[string][]map[string]any, map[string]any) {
	t.Helper()
	code, out := e.call(http.MethodGet, "/api/v1/projects/"+project+"/detection-policy/candidates?plane=project", nil, "")
	if code != http.StatusOK {
		t.Fatalf("candidates = %d %v", code, out)
	}
	rows := map[string][]map[string]any{}
	raw, _ := json.Marshal(out["plugins"])
	var items []map[string]any
	_ = json.Unmarshal(raw, &items)
	for _, it := range items {
		rows[it["type"].(string)] = append(rows[it["type"].(string)], it)
	}
	tier0, _ := out["tier0"].(map[string]any)
	return rows, tier0
}

// waitCandidateState waits for the plugin type's candidates state.
func (e *detEnv) waitCandidateState(t *testing.T, project, fpType, want string) map[string]any {
	t.Helper()
	var got map[string]any
	pollFor(t, 30*time.Second, "the candidates state "+want, func() bool {
		byType, _ := e.candidates(t, project)
		got = byType[fpType]
		return got != nil && got["state"] == want
	})
	return got
}

// seedOrg adds an org and a project in it (the jsHookWorld precedent).
func (e *detEnv) seedOrg(t *testing.T, org, slug, project string) {
	t.Helper()
	now := time.Now().UnixMilli()
	for _, s := range []struct {
		q  string
		as []any
	}{
		{`INSERT INTO orgs (id, slug, name, created_at) VALUES (?, ?, ?, ?)`, []any{org, slug, slug, now}},
		{`INSERT INTO projects (id, name, org_id, space_id, created_at) VALUES (?, ?, ?, NULL, ?)`, []any{project, project, org, now}},
	} {
		if _, err := e.dbh.Write.ExecContext(context.Background(), e.dbh.Rebind(s.q), s.as...); err != nil {
			t.Fatalf("seed %q: %v", s.q, err)
		}
	}
}

// restart tears the server down fully (the plane settled, the DB closed)
// so the caller can boot the next generation over the same db and dir.
func (e *detEnv) restart(t *testing.T, dir, dbPath string, specs ...detPluginSpec) *detEnv {
	t.Helper()
	e.jobsCancel()
	<-e.srv.WaitPluginTeardown()
	if err := e.dbh.Close(); err != nil {
		t.Fatalf("close db: %v", err)
	}
	return bootDetectorEnvTuned(t, dir, dbPath, nil, e.tune, specs...)
}

// --- the wiring: ingest to a plugin-typed defect, disable and enable --------------

// TestPluginDetectorWiring — spec "A plugin type matches in production
// wiring" and "Disable and enable are seen": with NO test-only attach
// call, a project on the plugin type ingests a failure through the real
// API, the consumer's own poll calls the real plugin process, the fact
// stores under the host's hash with the producer identity, and the
// shape mints a queue row of the plugin type whose confirmation births
// the plugin-typed defect. The operator's disable makes the next
// failure attach under the declared fallback at once (no park, no call);
// the enable brings the process back and the next failure of the same
// shape attaches to the plugin-typed defect.
func TestPluginDetectorWiring(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")
	e := bootOneDetector(t, dir, dbPath, nil, "", map[string]string{
		"TESTPLUGIN_DETECT_REQUEST_LOG": filepath.Join(dir, "detect.log")})
	const project = "demo"
	code, _ := e.uploadResults("det-seed", "det-seed") // the project exists before the policy lands
	if code != http.StatusOK && code != http.StatusCreated {
		t.Fatalf("the seed upload = %d", code)
	}
	e.enablePluginType(t, project)

	// INGEST: the failure reaches the real process and stores under p1.g0.
	e.uploadFailure(t, "det-a", "det_a", "boom wiring")
	resA := e.waitResultOf(t, "det-a")
	factA := e.waitPluginFact(t, resA, "p1.g0")
	if factA.fpType != detType || factA.detectorID != detProducer || factA.hash == "" {
		t.Fatalf("the stored fact must speak the plugin type and the producer id, got %+v", factA)
	}
	if e.detectCalls(t) == 0 {
		t.Fatal("the plugin process recorded no detector.detect request: the consumer never called it")
	}
	if raw, err := os.ReadFile(e.reqLog); err == nil && strings.Contains(string(raw), resA) {
		t.Fatalf("the detect wire leaked a result id: %s", raw)
	}
	// the shape mints the plugin-typed queue row; its confirmation births the defect
	row := e.waitQueueRow(t, project, detType)
	if row["fpType"] != detType {
		t.Fatalf("the queue row must be the plugin type's, got %v", row)
	}
	defectID := e.confirmQueue(t, project, row["id"].(string))
	code, out := e.call(http.MethodGet, "/api/v1/projects/"+project+"/defects/"+defectID+"/fingerprints", nil, "")
	if code != http.StatusOK {
		t.Fatalf("the defect's fingerprints = %d %v", code, out)
	}
	if raw, _ := json.Marshal(out["data"]); !strings.Contains(string(raw), detType) {
		t.Fatalf("the born defect's claims must speak the plugin type, got %s", raw)
	}

	// DISABLE: the admin API; the next failure attaches under the fallback at once.
	code, out = e.call(http.MethodPost, "/api/v1/plugins/"+detPluginID+"/disable", nil, "")
	if code != http.StatusOK {
		t.Fatalf("disable = %d %v", code, out)
	}
	// The type stays LISTED with its manifest's half (the describe belongs
	// to the process that answered it, so the killed process's described
	// half is gone until it runs again).
	st := e.waitCandidateState(t, project, detType, "disabled")
	if st["pluginId"] != detPluginID || st["detectorId"] != detSlug || st["role"] != "primary" || st["configKey"] != derivedConfigKey(detProducer) {
		t.Fatalf("a disabled plugin's type still lists with its manifest's half, got %v", st)
	}
	if reason, _ := st["reason"].(string); !strings.Contains(reason, "built-in fallback") {
		t.Fatalf("the disabled state's note names the fallback, got %v", st["reason"])
	}
	calls := e.detectCalls(t)
	e.uploadFailure(t, "det-b", "det_b", "boom wiring")
	resB := e.waitResultOf(t, "det-b")
	// The declared fallback matches by its OWN identity (no plugin fact
	// exists for this failure): a queue row under top, or an attach to a
	// defect that claims the top shape, the plugin-typed defect included
	// when its confirmation claimed that shape too.
	if fb := e.waitFallbackResolved(t, resB); fb.queueFP != "" && fb.queueFP != "top" {
		t.Fatalf("the declared fallback resolves the failure under the builtin type top, got %+v", fb)
	}
	if e.detectCalls(t) != calls {
		t.Fatal("a disabled plugin must not be called")
	}
	if len(e.pluginFacts(t, resB)) != 0 {
		t.Fatalf("a disabled plugin stores no fact, got %+v", e.pluginFacts(t, resB))
	}

	// ENABLE: the process comes back and the same shape attaches to the plugin-typed defect.
	code, out = e.call(http.MethodPost, "/api/v1/plugins/"+detPluginID+"/enable", nil, "")
	if code != http.StatusOK {
		t.Fatalf("enable = %d %v", code, out)
	}
	e.waitPluginState(detPluginID, "running")
	if st := e.waitCandidateState(t, project, detType, "running"); st["state"] != "running" {
		t.Fatalf("the re-enabled plugin's type reads running, got %v", st)
	}
	calls = e.detectCalls(t)
	e.uploadFailure(t, "det-c", "det_c", "boom wiring")
	resC := e.waitResultOf(t, "det-c")
	factC := e.waitPluginFact(t, resC, "p1.g0")
	if factC.hash != factA.hash {
		t.Fatalf("the same Key under the same generation hashes the same, %s vs %s", factC.hash, factA.hash)
	}
	if e.detectCalls(t) <= calls {
		t.Fatal("the re-enabled plugin must be called again")
	}
	claimed := e.waitPluginClaimed(t, resC)
	if claimed.attached && e.resultDefect(t, resC) != defectID {
		t.Fatalf("the same shape attached to %s, want the plugin-typed defect %s", e.resultDefect(t, resC), defectID)
	}
	if claimed.parked {
		// the seed job held the lock: the park is the TRANSIENT kind under a
		// running plugin (it heals on the sweep), never a deterministic one
		if st := e.waitCandidateState(t, project, detType, "running"); st["state"] != "running" {
			t.Fatalf("a parked failure of a re-enabled plugin heals: the plugin runs, got %v", st)
		}
		t.Logf("the re-enabled failure parked transient behind the seed job's in-flight lock (design 4.2); its fact is stored and the sweep attaches it")
	}
	// the first sight of generation 1 fired nothing (design 9)
	if n := len(e.auditRows(t, genChangedAction)); n != 0 {
		t.Fatalf("a first sight is not a change: %d generation_changed rows", n)
	}
	if n := len(e.activationEvents(t)); n != 0 {
		t.Fatalf("a first sight fires no event: %d rows", n)
	}
	if got := e.settingValue(t, pluginGenRow); got != "1" {
		t.Fatalf("the first sight records the generation, got %q", got)
	}
}

// --- F4 and F5: a refused describe follows the restarting-then-disabled arc -------

// TestPluginDetectorDescribeRefusalArc — design 5.2's F4 (a declared
// type is missing from the respawn's describe) and F5 (a type outside
// the manifest), to the arc the wire's review of record ruled: the
// describe REFUSES, the plugin restarts with its type still OWNED
// (never unregistered, never unavailable: it never reaches running on a
// refused describe), and the third refusal disables it: the type reads
// disabled and a new failure attaches under the fallback at once.
func TestPluginDetectorDescribeRefusalArc(t *testing.T) {
	for _, tc := range []struct {
		id       string
		respawn  string
		refusalN string
	}{
		{"F4", "drop-type", "the manifest declares type plugin:failing-file for this detector but the describe does not list it"},
		{"F5", "extra-type", "type \"plugin:extra\" is not declared by detector \"failing-file\" in the manifest"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			dir := t.TempDir()
			dbPath := filepath.Join(dir, "test.db")
			e := bootOneDetector(t, dir, dbPath, nil, "crash", map[string]string{
				"TESTPLUGIN_DETECT_REQUEST_LOG": filepath.Join(dir, "detect.log"),
				"TESTPLUGIN_SPAWN_FILE":         filepath.Join(dir, "spawned"),
				"TESTPLUGIN_DETECTOR_RESPAWN":   tc.respawn,
			})
			const project = "demo"
			e.ensureProject(t, project)
			e.enablePluginType(t, project)
			if st := e.waitCandidateState(t, project, detType, "running"); st["state"] != "running" {
				t.Fatalf("the first spawn describes lawfully and reads running, got %v", st)
			}
			// the first detect crashes the process; the respawn's describe refuses
			e.uploadFailure(t, "arc-a", "arc_a", "boom arc")
			e.waitPluginState(detPluginID, "disabled")

			// the arc: two refused describes (to restarting, then to disabled) and the breaker
			var refused []map[string]any
			pollFor(t, 20*time.Second, "the refused describe rows", func() bool {
				refused = e.auditRows(t, "plugin.detector_describe_rejected")
				return len(refused) == 2
			})
			to := []string{}
			for _, r := range refused {
				after, _ := r["after"].(map[string]any)
				to = append(to, fmt.Sprint(after["state"]))
				if detail, _ := after["detail"].(string); !strings.Contains(detail, tc.refusalN) {
					t.Fatalf("the refusal must name its cause (%q), got %q", tc.refusalN, detail)
				}
			}
			if strings.Join(to, ",") != "restarting,disabled" {
				t.Fatalf("the arc is restarting then disabled, got %v", to)
			}
			pollFor(t, 20*time.Second, "the breaker row", func() bool {
				return len(e.auditRows(t, "plugin.circuit_open")) == 1
			})
			if n := len(e.auditRows(t, "plugin.restarted")); n != 0 {
				t.Fatalf("a refused describe never reaches running (that would read unavailable): %d restarted rows", n)
			}
			// the type stays OWNED: listed (never absent, so never unregistered) and disabled
			st := e.waitCandidateState(t, project, detType, "disabled")
			if st["pluginId"] != detPluginID || st["role"] != "primary" {
				t.Fatalf("the disabled plugin's type stays listed with its manifest's half, got %v", st)
			}
			if !strings.Contains(st["reason"].(string), "built-in fallback") {
				t.Fatalf("the disabled state's note names the fallback, got %v", st["reason"])
			}
			// plugin_disabled is deterministic: the next failure resolves
			// under the declared fallback at once (no park hour), uncalled
			calls := e.detectCalls(t)
			e.uploadFailure(t, "arc-b", "arc_b", "boom arc")
			resB := e.waitResultOf(t, "arc-b")
			if fb := e.waitFallbackResolved(t, resB); fb.queueFP != "top" && fb.defect == "" {
				t.Fatalf("plugin_disabled resolves the declared fallback at once (a queue row under top or an attach), got %+v", fb)
			}
			if e.detectCalls(t) != calls {
				t.Fatal("a disabled plugin must not be called")
			}
		})
	}
}

// --- F6: the generation changes across a respawn --------------------------------

// TestPluginDetectorGenerationChangesOnRespawn — design 5.2's F6: the
// process respawns describing a new generation (the double's
// bump-generation on its second spawn; the respawn here is the
// operator's re-arm, a fresh process): the audit row and the event
// fire once, new facts store under the new fp_gen, the old fact stays
// frozen, and the same Key bytes never match across generations. The
// respawn's describe is compared against the PERSISTED row, so the
// change is seen although the host's in-memory snapshot moved too.
//
// THE WAITS — what each proves and its margin (the timing doctrine; the
// test-only fix round, item 2). THE EVIDENCE: 8 runs under -race WHILE
// the triage package's TestPlugin suite ran beside it (the loaded box
// the flake was seen on), 2026-11-28, each wait timed around its call;
// the nearest-rank p99 of 8 runs is that set's maximum. Every bound is
// the one its helper already carried — NONE was widened: the p99s sit
// 74× and more under the bounds, so the one timeout this oracle produced
// under load (the p2.g0 fact, W10) was not a tight wait but the host
// race on the disable→enable re-arm (diagnosed in internal/plugin/
// host.go: the OLD supervise loop reads the re-arm as a crash and
// detaches the NEW process, which then answers nothing — a sleep or a
// wider bound here would hide that, not bound it; the fix is the host's).
// What the test OWNS is its reads: they restart on SQLITE_BUSY
// (readBusy), the other face of the flake under load. Polls step 50 ms,
// so the figures are quantized.
//
//	#   wait (its site)                     proves                                                 bound   p50     p99     margin
//	W1  plugin running, the boot            the server booted; the first process described      20 s    4 ms    5 ms    4000×
//	W2  the result of gen-a                 the upload's batch lane landed the result row         20 s    1 ms    1 ms    20000×
//	W3  the fact of gen-a under p1.g0       the consumer's poll called the plugin and stored    20 s    207 ms  208 ms  96×
//	W4  the open queue row of the type      the stored plugin shape minted its queue row         20 s    15 ms   18 ms   1100×
//	W5  plugin running after the enable     the re-arm's NEW process described (a fresh spawn)   20 s    32 ms   33 ms   600×
//	W6  the candidates state running        the respawn's describe is live in the host: gen 2    30 s    7 ms    10 ms   3000×
//	W7  the generation_changed audit row    the respawn's describe BOOKED against the row: once  20 s    1 ms    2 ms    10000×
//	W8  the activation events               the enabling orgs' admins are told, once each        20 s    1 ms    1 ms    20000×
//	W9  the result of gen-c                 the second upload landed                                 20 s    1 ms    1 ms    20000×
//	W10 the fact of gen-c under p2.g0       the consumer called the NEW process and stored       20 s    52 ms   155 ms  130×
//	W11 the plugin-typed claim of gen-c     the new-generation shape resolved (attach, row, park) 20 s   164 ms  271 ms  74×
//
// NOT WAITS, by construction: the first-sight row is read once after W3
// (its booking lands off the plane's drainer before the process reads
// running; in all 8 runs it was written by W3) and the row's move to
// generation 2 is read once after W7 (one transaction with the audit
// row). The 300 ms quiet window before "no second row, no second event"
// is the NEGATIVE check's settle: no second describe follows the
// respawn, so nothing may book behind the first — 300 ms is 150× the
// p99 of a booking's visibility (W7).
func TestPluginDetectorGenerationChangesOnRespawn(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")
	orgB, orgC := "org_00000000000000000000000002", "org_00000000000000000000000003"
	e := bootOneDetector(t, dir, dbPath, nil, "", map[string]string{
		"TESTPLUGIN_DETECT_REQUEST_LOG": filepath.Join(dir, "detect.log"),
		"TESTPLUGIN_SPAWN_FILE":         filepath.Join(dir, "spawned"),
		"TESTPLUGIN_DETECTOR_RESPAWN":   "bump-generation",
	})
	const project = "demo"
	// the admins-are-told world: org A (the default org: demo enables),
	// org B enables on its project, org C does not.
	e.seedOrg(t, orgB, "orgb", "pb_gen")
	e.seedOrg(t, orgC, "orgc", "pc_gen")
	code, _ := e.uploadResults("gen-seed", "gen-seed")
	if code != http.StatusOK && code != http.StatusCreated {
		t.Fatalf("the seed upload = %d", code)
	}
	e.enablePluginType(t, project)
	e.enablePluginType(t, "pb_gen")

	// generation 1 (W2 the result, W3 the fact under p1.g0; then the
	// first-sight row, read once — not a wait, see the table): the fact
	// stores under p1.g0 and the row records the first sight
	e.uploadFailure(t, "gen-a", "gen_a", "boom gen")
	resA := e.waitResultOf(t, "gen-a")
	factA := e.waitPluginFact(t, resA, "p1.g0")
	if got := e.settingValue(t, pluginGenRow); got != "1" {
		t.Fatalf("the first sight records generation 1, got %q", got)
	}
	// W4: the type's open queue row, confirmed into the generation 1 defect
	defectA := e.confirmQueue(t, project, e.waitQueueRow(t, project, detType)["id"].(string))

	// THE RESPAWN with generation 2: disable, enable (a fresh process, spawn 2).
	code, out := e.call(http.MethodPost, "/api/v1/plugins/"+detPluginID+"/disable", nil, "")
	if code != http.StatusOK {
		t.Fatalf("disable = %d %v", code, out)
	}
	code, out = e.call(http.MethodPost, "/api/v1/plugins/"+detPluginID+"/enable", nil, "")
	if code != http.StatusOK {
		t.Fatalf("enable = %d %v", code, out)
	}
	// W5 the respawned process running, W6 its describe live in the candidates
	e.waitPluginState(detPluginID, "running")
	st := e.waitCandidateState(t, project, detType, "running")
	if st["generation"] != "2" {
		t.Fatalf("the respawn describes generation 2, got %v", st)
	}
	// W7: the audit row fires once, naming both generations
	var rows []map[string]any
	pollFor(t, 20*time.Second, "the generation_changed audit row", func() bool {
		rows = e.auditRows(t, genChangedAction)
		return len(rows) == 1
	})
	before, _ := rows[0]["before"].(map[string]any)
	after, _ := rows[0]["after"].(map[string]any)
	if before["generation"] != "1" || after["generation"] != "2" || after["detectorId"] != detSlug {
		t.Fatalf("the audit row names the producer and both generations, got %v", rows[0])
	}
	// W8: the admins of exactly the enabling orgs are told, once each
	var events []struct{ org, payload string }
	pollFor(t, 20*time.Second, "the activation events", func() bool {
		events = e.activationEvents(t)
		return len(events) == 2
	})
	byOrg := map[string]map[string]any{}
	for _, ev := range events {
		var p map[string]any
		if err := json.Unmarshal([]byte(ev.payload), &p); err != nil {
			t.Fatalf("the event payload is not JSON: %v", err)
		}
		byOrg[ev.org] = p
	}
	if len(byOrg) != 2 || byOrg[orgB] == nil || byOrg[orgC] != nil {
		t.Fatalf("org A and org B are told and org C is not, got orgs %v", byOrg)
	}
	for org, want := range map[string]float64{"org_00000000000000000000000001": 1, orgB: 1} {
		p := byOrg[org]
		if p == nil {
			t.Fatalf("org %s received no event", org)
		}
		if p["detectorId"] != detProducer || p["displayId"] != detProducer || p["tier"] != "instance" ||
			p["generationId"] != "2" || p["type"] != detType || p["reseedProjects"] != want || p["orgId"] != org {
			t.Fatalf("org %s's event must carry the producer id, the instance tier, the new generation and its enabling count, got %v", org, p)
		}
	}
	// no second row, no second event: the same generation again fires nothing
	// (the quiet window — the negative check's settle, see the table)
	time.Sleep(300 * time.Millisecond)
	if n := len(e.auditRows(t, genChangedAction)); n != 1 {
		t.Fatalf("the audit row fires exactly once, got %d", n)
	}
	if n := len(e.activationEvents(t)); n != 2 {
		t.Fatalf("the event fires exactly once per enabling org, got %d", n)
	}
	if got := e.settingValue(t, pluginGenRow); got != "2" {
		t.Fatalf("the row moves to the new generation, got %q", got)
	}

	// generation 2 (W9 the result, W10 the fact under p2.g0): the same Key
	// bytes store under p2.g0 with a different hash
	e.uploadFailure(t, "gen-c", "gen_c", "boom gen")
	resC := e.waitResultOf(t, "gen-c")
	factC := e.waitPluginFact(t, resC, "p2.g0")
	if factC.hash == factA.hash {
		t.Fatal("a generation bump never matches old facts: the hashes must differ")
	}
	// FROZEN FACTS: the generation 1 row stays exactly as stored. The seed
	// job's generation leg (design section 9) re-derives the enabling
	// projects' failures and may ADD a p2.g0 row beside it; it never
	// rewrites the old one.
	var frozen *pluginFact
	for _, f := range e.pluginFacts(t, resA) {
		if f.fpGen == "p1.g0" {
			copied := f
			frozen = &copied
		}
	}
	if frozen == nil || frozen.hash != factA.hash || frozen.detectorID != detProducer {
		t.Fatalf("frozen facts: the generation 1 fact stays as stored (%s), got %+v", factA.hash, e.pluginFacts(t, resA))
	}
	// THE GENERATION LAW: the new generation's shape never claims the old
	// generation's defect. The defect's claims hold the p1.g0 hash alone;
	// the p2.g0 hash (the same Key bytes) is a different shape that claims
	// its own queue row, or parks transient behind the seed job's lock
	// until the sweep mints it (design 4.2).
	if e.defectClaimsHash(t, project, defectA, factC.hash) {
		t.Fatalf("a new-generation fact never claims the old generation's defect %s", defectA)
	}
	if !e.defectClaimsHash(t, project, defectA, factA.hash) {
		t.Fatalf("the generation 1 defect claims the generation 1 hash %s", factA.hash)
	}
	// W11: the new-generation shape is claimed on one of the two lawful paths
	claimed := e.waitPluginClaimed(t, resC)
	if claimed.attached && e.resultDefect(t, resC) == defectA {
		t.Fatalf("the new-generation failure attached to the old generation's defect %s", defectA)
	}
	if claimed.queueFP != "" && claimed.queueFP != detType {
		t.Fatalf("the new-generation shape mints under the plugin type, got %s", claimed.queueFP)
	}
}

// --- round-2 SPOT 2: the persisted generation across restarts --------------------

// TestPluginDetectorPersistedGenerationAcrossRestarts — design 9: the
// last-described generation lives in a settings row and EVERY describe
// is compared against it, the first after a boot included. A first
// sight records and fires nothing; a restart with the SAME generation
// fires nothing; a restart with a BUMPED generation fires the audit row
// and the event exactly once (the usual upgrade: a new binary, a server
// restart, no in-memory previous snapshot); a further restart with that
// same generation fires nothing more.
func TestPluginDetectorPersistedGenerationAcrossRestarts(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")
	orgB, orgC := "org_00000000000000000000000002", "org_00000000000000000000000003"
	spec := func(gen string) detPluginSpec {
		return detPluginSpec{id: detPluginID, slug: detSlug, role: "primary", env: map[string]string{"TESTPLUGIN_DETECTOR_GENERATION": gen}}
	}
	e := bootDetectorEnv(t, dir, dbPath, nil, spec("1"))
	e.waitPluginState(detPluginID, "running")
	// the admins-are-told world: org A enables on two projects, org B on one, org C on none
	e.seedOrg(t, orgB, "orgb", "pb_gen")
	e.seedOrg(t, orgC, "orgc", "pc_gen")
	for _, p := range []string{"demo", "pa2_gen"} {
		e.ensureProject(t, p)
		e.enablePluginType(t, p)
	}
	e.enablePluginType(t, "pb_gen")

	// boot 1, generation 1: the first sight records and fires nothing
	var gen string
	pollFor(t, 20*time.Second, "the first sight to record generation 1", func() bool {
		gen = e.settingValue(t, pluginGenRow)
		return gen == "1"
	})
	if n := len(e.auditRows(t, genChangedAction)); n != 0 {
		t.Fatalf("a first sight writes no audit row, got %d", n)
	}
	if n := len(e.activationEvents(t)); n != 0 {
		t.Fatalf("a first sight fires no event, got %d", n)
	}

	// boot 2, the SAME generation: nothing fires
	e = e.restart(t, dir, dbPath, spec("1"))
	e.waitPluginState(detPluginID, "running")
	time.Sleep(500 * time.Millisecond)
	if n := len(e.auditRows(t, genChangedAction)); n != 0 {
		t.Fatalf("a restart with the same generation writes no audit row, got %d", n)
	}
	if n := len(e.activationEvents(t)); n != 0 {
		t.Fatalf("a restart with the same generation fires no event, got %d", n)
	}
	if got := e.settingValue(t, pluginGenRow); got != "1" {
		t.Fatalf("the row still reads 1, got %q", got)
	}

	// boot 3, a BUMPED generation: the audit row and the events fire ONCE
	e = e.restart(t, dir, dbPath, spec("2"))
	e.waitPluginState(detPluginID, "running")
	var rows []map[string]any
	var events []struct{ org, payload string }
	pollFor(t, 20*time.Second, "the restart upgrade to fire", func() bool {
		rows = e.auditRows(t, genChangedAction)
		events = e.activationEvents(t)
		return len(rows) == 1 && len(events) == 2
	})
	time.Sleep(500 * time.Millisecond)
	if n := len(e.auditRows(t, genChangedAction)); n != 1 {
		t.Fatalf("the audit row fires exactly once, got %d", n)
	}
	if n := len(e.activationEvents(t)); n != 2 {
		t.Fatalf("one event per enabling org (org A and org B; org C enables nothing), got %d", n)
	}
	after, _ := rows[0]["after"].(map[string]any)
	if after["generation"] != "2" || rows[0]["target"] != "plugin:"+detPluginID {
		t.Fatalf("the audit row names the plugin and the new generation, got %v", rows[0])
	}
	reseed := map[string]float64{}
	for _, ev := range events {
		var p map[string]any
		_ = json.Unmarshal([]byte(ev.payload), &p)
		if p["displayId"] != detProducer || p["detectorId"] != detProducer || p["tier"] != "instance" || p["generationId"] != "2" {
			t.Fatalf("the event carries the producer id as displayId, the instance tier and the new generation, got %v", p)
		}
		reseed[ev.org] = p["reseedProjects"].(float64)
	}
	if reseed["org_00000000000000000000000001"] != 2 || reseed[orgB] != 1 || len(reseed) != 2 {
		t.Fatalf("each enabling org carries its enabling-project count (org A: two, org B: one, org C: none), got %v", reseed)
	}
	if got := e.settingValue(t, pluginGenRow); got != "2" {
		t.Fatalf("the row moves to generation 2, got %q", got)
	}

	// boot 4, generation 2 again: nothing more
	e = e.restart(t, dir, dbPath, spec("2"))
	e.waitPluginState(detPluginID, "running")
	time.Sleep(500 * time.Millisecond)
	if n := len(e.auditRows(t, genChangedAction)); n != 1 {
		t.Fatalf("the same generation reappearing fires nothing, audit rows = %d", n)
	}
	if n := len(e.activationEvents(t)); n != 2 {
		t.Fatalf("the same generation reappearing fires nothing, events = %d", n)
	}
}

// --- the owner_changed row on a reload -------------------------------------------

// TestPluginDetectorOwnerChangedOnReload — design 2.2 (the reload
// RULING of f6752887): two loaded plugins declare one type; the
// id-sorted first owns it and the other reads conflict. THE CONFLICT
// LOSER IS LISTED (task 7, design 2.1's table): the candidates read
// carries BOTH declarations — the owner's row running and the loser's
// own row in state conflict, each with the client's fourteen fields —
// which is what lets the editor compose the Conflict chip and the
// ownership note (its row model groups a type's entries; the wire
// carries no cross-reference list, the master's R-1). When the owner's
// manifest leaves the plugin directory and the operator issues a PLAIN
// reload (no settings edit), the server rebuilds the host because the
// discovered plugin directory's contents changed, and the hand-over of
// the previous ownership table (InheritDetectorOwners before Load) lets
// the reload write detector.plugin.owner_changed; the former loser then
// owns the type and its row is the type's only one. The converse is
// pinned with it: a plain reload with nothing changed rebuilds nothing
// (no owner_changed row, no restart of either plugin).
func TestPluginDetectorOwnerChangedOnReload(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")
	owner := detPluginSpec{id: "testorama.aaa", slug: detSlug, role: "primary"}
	loser := detPluginSpec{id: "testorama.bbb", slug: detSlug, role: "primary"}
	e := bootDetectorEnv(t, dir, dbPath, nil, owner, loser)
	e.waitPluginState("testorama.aaa", "running")
	e.waitPluginState("testorama.bbb", "running")
	const project = "demo"
	e.ensureProject(t, project)
	cand, _ := e.candidateRows(t, project)
	if len(cand[detType]) != 2 {
		t.Fatalf("the type two plugins declare lists TWO rows (the owner's and the conflict loser's), got %v", cand[detType])
	}
	ownerRow, loserRow := cand[detType][0], cand[detType][1]
	if ownerRow["pluginId"] != "testorama.aaa" || ownerRow["state"] != "running" || ownerRow["configKey"] != derivedConfigKey("testorama.aaa/"+detSlug) {
		t.Fatalf("the id-sorted first plugin owns the type and its row runs, got %v", ownerRow)
	}
	if loserRow["pluginId"] != "testorama.bbb" || loserRow["state"] != "conflict" ||
		loserRow["configKey"] != derivedConfigKey("testorama.bbb/"+detSlug) {
		t.Fatalf("the loser's own row reads conflict with its own plugin id and its detector's derived key, got %v", loserRow)
	}
	if reason, _ := loserRow["reason"].(string); !strings.Contains(reason, "another loaded plugin owns") {
		t.Fatalf("the loser's row carries the honest note, got %v", loserRow)
	}
	// each row carries exactly the client's fourteen fields (no list of its own: the client composes)
	for _, m := range []map[string]any{ownerRow, loserRow} {
		if k := pluginRowKeys(m); strings.Join(k, ",") != strings.Join(pluginCandidateKeysSorted, ",") {
			t.Fatalf("a plugins[] entry carries exactly the client's fields, got %v", k)
		}
	}
	// the by-type index (the editor's row) still answers the OWNER's row
	if byType, _ := e.candidates(t, project); byType[detType]["pluginId"] != "testorama.aaa" || byType[detType]["state"] != "running" {
		t.Fatalf("the type's row is the owner's, got %v", byType[detType])
	}
	if n := len(e.auditRows(t, "detector.plugin.owner_changed")); n != 0 {
		t.Fatalf("a first sight writes no owner_changed row, got %d", n)
	}
	started := len(e.auditRows(t, "plugin.started"))

	// THE CONVERSE: a plain reload with NOTHING changed (same settings,
	// same plugin directory) rebuilds nothing: neither process restarts
	// and no owner_changed row appears.
	if _, err := e.mgr.Reload(); err != nil {
		t.Fatalf("the plain reload: %v", err)
	}
	time.Sleep(2 * time.Second)
	if n := len(e.auditRows(t, "plugin.started")); n != started {
		t.Fatalf("a reload with nothing changed must not restart a plugin: %d started rows before, %d after", started, n)
	}
	if n := len(e.auditRows(t, "detector.plugin.owner_changed")); n != 0 {
		t.Fatalf("a reload with nothing changed writes no owner_changed row, got %d", n)
	}
	for _, id := range []string{"testorama.aaa", "testorama.bbb"} {
		if st := e.waitPluginState(id, "running"); st["restarts"] != float64(0) {
			t.Fatalf("%s kept its process through the plain reload, got %v", id, st)
		}
	}

	// THE OWNER LEAVES THE DIRECTORY: a PLAIN reload (plugins.yaml
	// untouched) sees the directory's contents changed and rebuilds.
	if err := os.RemoveAll(filepath.Join(dir, "plugins", "testorama.aaa")); err != nil {
		t.Fatal(err)
	}
	if _, err := e.mgr.Reload(); err != nil {
		t.Fatalf("the plain reload: %v", err)
	}
	var rows []map[string]any
	pollFor(t, 20*time.Second, "the owner_changed audit row", func() bool {
		rows = e.auditRows(t, "detector.plugin.owner_changed")
		return len(rows) == 1
	})
	if rows[0]["target"] != "plugin:testorama.bbb" {
		t.Fatalf("the row names the NEW owner in its target, got %v", rows[0])
	}
	before, _ := rows[0]["before"].(map[string]any)
	if before["state"] != "testorama.aaa" {
		t.Fatalf("the row's From carries the OLD owner, got %v", rows[0])
	}
	var st map[string]any
	var byType map[string]map[string]any
	pollFor(t, 30*time.Second, "the former loser to own the type", func() bool {
		byType, _ = e.candidates(t, project)
		st = byType[detType]
		return st != nil && st["pluginId"] == "testorama.bbb" && st["state"] == "running"
	})
	// THE READ AFTER THE HAND-OVER: the former loser's row is the type's
	// ONLY one (the removed owner has none) and carries exactly the
	// client's fourteen fields — nothing else declares the type any more
	after, _ := e.candidateRows(t, project)
	if len(after[detType]) != 1 || after[detType][0]["pluginId"] != "testorama.bbb" || after[detType][0]["state"] != "running" {
		t.Fatalf("after the reload the former loser's row is the type's only one, running, got %v", after[detType])
	}
	if k := pluginRowKeys(after[detType][0]); strings.Join(k, ",") != strings.Join(pluginCandidateKeysSorted, ",") {
		t.Fatalf("the row after the reload carries exactly the client's fields, got %v", k)
	}
}

// --- the authorship adversary ----------------------------------------------------

// TestPluginDetectorOrgStampedKeyCannotRegister — spec "An org-stamped
// key with the plugin scope cannot register": the adversary is the
// ORG-STAMPED key holding plugins:write (not a project maintainer); the
// instance-plane gate refuses it at the registration endpoint before
// any wiring check, and no credential is minted, the detector plugin
// and its ownership untouched.
func TestPluginDetectorOrgStampedKeyCannotRegister(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")
	e := bootOneDetector(t, dir, dbPath, nil, "", nil)
	const project = "demo"
	e.ensureProject(t, project)
	orgB := "org_00000000000000000000000002"
	if _, err := e.dbh.Write.ExecContext(context.Background(), e.dbh.Rebind(
		`INSERT INTO orgs (id, slug, name, created_at) VALUES (?, 'orgb', 'orgb', ?)`), orgB, time.Now().UnixMilli()); err != nil {
		t.Fatal(err)
	}
	// the adversary: an org-stamped key holding the plugin scope
	st, body := e.call(http.MethodPost, "/api/v1/admin/keys", map[string]any{
		"name": "det-stamped-plugins", "scopes": []string{"plugins:read", "plugins:write"}, "org": orgB}, "")
	if st != http.StatusCreated {
		t.Fatalf("mint the org-stamped key: %d %v", st, body)
	}
	adversary, _ := body["token"].(string)
	before := countRows(t, e.dbh, `SELECT COUNT(*) FROM plugin_tokens`)
	byType, _ := e.candidates(t, project)
	// the registration endpoint, and the replace lane (rotate) behind it
	for _, path := range []string{"/api/v1/plugins", "/api/v1/plugins/" + detPluginID + "/token"} {
		code, out := e.call(http.MethodPost, path, map[string]any{"id": "testorama.evil"}, adversary)
		if code != http.StatusForbidden {
			t.Fatalf("the org-stamped key on %s = %d %v, want the instance-plane 403", path, code, out)
		}
		if msg, _ := out["message"].(string); !strings.Contains(msg, "instance plane") {
			t.Fatalf("the refusal names the instance plane, got %q", msg)
		}
	}
	if n := countRows(t, e.dbh, `SELECT COUNT(*) FROM plugin_tokens`); n != before {
		t.Fatalf("no plugin credential may be minted, %d rows before and %d after", before, n)
	}
	after, _ := e.candidates(t, project)
	if after[detType]["pluginId"] != byType[detType]["pluginId"] || after[detType]["configKey"] != byType[detType]["configKey"] {
		t.Fatalf("the detector plugin and its ownership are untouched, before %v after %v", byType[detType], after[detType])
	}
}

// --- the attach and unwire calls, each observed through a fresh host identity ----------------

// TestPluginDetectorOffReloadUnwires — THE NIL UNWIRE on the reload that
// turns plugins off (routes_plugin.go, the off exit "plugins disabled").
// The previous generation is stopped by its watcher; without the unwire
// the triage side would keep reading that stopped host and every plugin
// type would answer DOWN (a transient park) instead of UNREGISTERED (the
// declared fallback at once), and the candidates read would keep listing
// it. Observed: no plugin row, and a plugin-typed failure resolves under
// the fallback without a park and without a call.
func TestPluginDetectorOffReloadUnwires(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")
	e := bootOneDetector(t, dir, dbPath, nil, "", map[string]string{
		"TESTPLUGIN_DETECT_REQUEST_LOG": filepath.Join(dir, "detect.log")})
	const project = "demo"
	e.ensureProject(t, project)
	e.enablePluginType(t, project)
	e.waitCandidateState(t, project, detType, "running")

	e.editPluginsYAML(t, func(y string) string { return strings.Replace(y, "enabled: true", "enabled: false", 1) })
	e.reload(t)
	e.waitPlaneOff(t, "not enabled")

	e.assertUnwired(t, project, "off-a", "off_a")
}

// TestPluginDetectorFailedRebuildUnwires — THE NIL UNWIRE on the rebuild
// that fails (routes_plugin.go, the off exit "a failed rebuild"). A
// broken manifest in the plugin directory makes the plain reload rebuild
// (the directory's contents changed), stop the previous generation, and
// fail the new host's load. Without the unwire the stopped host would
// stay attached. Observed as in the off reload.
func TestPluginDetectorFailedRebuildUnwires(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")
	e := bootOneDetector(t, dir, dbPath, nil, "", map[string]string{
		"TESTPLUGIN_DETECT_REQUEST_LOG": filepath.Join(dir, "detect.log")})
	const project = "demo"
	e.ensureProject(t, project)
	e.enablePluginType(t, project)
	e.waitCandidateState(t, project, detType, "running")

	if err := os.WriteFile(filepath.Join(dir, "plugins", detPluginID, "plugin.yaml"), []byte("id: \"unterminated\napi: [\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	e.reload(t)
	e.waitPlaneOff(t, "host load failed")

	e.assertUnwired(t, project, "fail-a", "fail_a")
}

// TestPluginDetectorReloadServesTheNewHostsTypes — THE POST-LOAD ATTACH
// (routes_plugin.go, startPluginRuntime). A reload swaps in a NEW host
// when the plugin directory changed; without the attach after its Load
// the triage side would keep the PREVIOUS host (stopped), so the new
// host's types would never be served and the old ones would read down
// forever. Observed with a fresh identity: the plugin is replaced by one
// declaring ANOTHER type; after the reload the read lists the new type
// running and no longer the old one, and a failure under the new type
// mints its fact through the new host's process.
func TestPluginDetectorReloadServesTheNewHostsTypes(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")
	e := bootOneDetector(t, dir, dbPath, nil, "", map[string]string{
		"TESTPLUGIN_DETECT_REQUEST_LOG": filepath.Join(dir, "detect.log")})
	const project = "demo"
	e.ensureProject(t, project)
	e.enablePluginType(t, project)
	e.waitCandidateState(t, project, detType, "running")

	const newType = "plugin:other-file"
	if err := os.WriteFile(filepath.Join(dir, "plugins", detPluginID, "plugin.yaml"),
		[]byte(detectorPluginManifest(detPluginID, "other-file", "primary")), 0o600); err != nil {
		t.Fatal(err)
	}
	e.editPluginsYAML(t, func(y string) string {
		return strings.Replace(y, `TESTPLUGIN_DETECTOR_TYPE: "failing-file"`, `TESTPLUGIN_DETECTOR_TYPE: "other-file"`, 1)
	})
	e.reload(t)
	e.waitPluginState(detPluginID, "running")

	var byType map[string]map[string]any
	pollFor(t, 30*time.Second, "the new host's type to be listed running", func() bool {
		byType, _ = e.candidates(t, project)
		return byType[newType] != nil && byType[newType]["state"] == "running"
	})
	if old := byType[detType]; old != nil {
		t.Fatalf("the previous host's type is gone from the read once the new host is attached, got %v", old)
	}
	// the new type is SERVED through the bridge: its failure mints through the new process
	e.enableType(t, project, newType)
	calls := e.detectCalls(t)
	e.uploadFailure(t, "swap-a", "swap_a", "boom swap")
	res := e.waitResultOf(t, "swap-a")
	fact := e.waitPluginFact(t, res, "p1.g0")
	if fact.fpType != newType || fact.detectorID != detPluginID+"/other-file" {
		t.Fatalf("the new host's type mints through the bridge, got %+v", fact)
	}
	if e.detectCalls(t) <= calls {
		t.Fatal("the new host's process is called")
	}
}

// TestPluginDetectorEnableResetsTheProducerRecords — THE SECOND RESET
// MOMENT and the respawn law (design section 3, ruled at 2515dd4e; the
// spec's "An operator's re-arm starts the plugin's records clean" and "A
// crash respawn keeps the per-org count"). A per-org record holds two
// failures for the plugin, each driven by a real call of the real process
// crashing; the plugin respawns on its own after each, and the count is
// KEPT through the respawns (never reset by a spawn). Then the operator
// disables and enables the plugin: the moment the enable handler returns
// the record reads healthy with a zero count and a closed circuit, the
// reset is audited under its own path, and the next failure is taken by
// the re-armed process and counts from zero (the live state).
func TestPluginDetectorEnableResetsTheProducerRecords(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")
	e := bootOneDetector(t, dir, dbPath, nil, "", map[string]string{
		"TESTPLUGIN_DETECT_REQUEST_LOG": filepath.Join(dir, "detect.log")})
	const (
		project = "demo"
		orgA    = "org_00000000000000000000000001"
	)
	e.ensureProject(t, project)
	e.enablePluginType(t, project)
	e.waitCandidateState(t, project, detType, "running")
	// the seed job's pass completes under this config and generation first,
	// so it makes no call of its own while the counts are driven
	e.waitSeedMarkerComplete(t, project, detType)

	// a CRASHING plugin replaces the lawful one through a plain reload: the
	// new host's attach is the first reset moment, and the marker stays
	// current (config and generation unchanged)
	e.editPluginsYAML(t, func(y string) string {
		return strings.Replace(y, `TESTORAMA_TESTPLUGIN_DETECTOR_MODE: "ok"`, `TESTORAMA_TESTPLUGIN_DETECTOR_MODE: "crash"`, 1)
	})
	e.reload(t)
	e.waitPluginState(detPluginID, "running")
	if recs := e.srv.PluginProducerRecords(detPluginID); len(recs) != 0 {
		t.Fatalf("a host load or reload starts the records clean (the first reset moment), got %+v", recs)
	}

	// TWO FAILING CALLS: each crashes the process, and the plugin respawns
	// on its own (no operator)
	e.uploadFailure(t, "rr-1", "rr_1", "boom rr")
	e.waitResultOf(t, "rr-1")
	first := e.waitProducerCount(t, orgA, 1)
	e.waitRespawned(t, 1)
	// A CRASH RESPAWN KEEPS THE COUNT: read right after the respawn
	if got := e.producerRecords(t)[orgA]; got.Consecutive != 1 || got.Outcome != first.Outcome {
		t.Fatalf("a crash respawn keeps the org's count and outcome for the plugin: before the respawn %+v, after it %+v", first, got)
	}
	e.uploadFailure(t, "rr-2", "rr_2", "boom rr")
	e.waitResultOf(t, "rr-2")
	before := e.waitProducerCount(t, orgA, 2)
	e.waitRespawned(t, 2)
	if before.Outcome != "error" || before.Open {
		t.Fatalf("two crashes read as two consecutive failures under a closed circuit, got %+v", before)
	}

	// THE OPERATOR: disable, then enable; the record is read the MOMENT the
	// enable handler returns, with no waiting
	if code, out := e.call(http.MethodPost, "/api/v1/plugins/"+detPluginID+"/disable", nil, ""); code != http.StatusOK {
		t.Fatalf("disable = %d %v", code, out)
	}
	if code, out := e.call(http.MethodPost, "/api/v1/plugins/"+detPluginID+"/enable", nil, ""); code != http.StatusOK {
		t.Fatalf("enable = %d %v", code, out)
	}
	after, present := e.producerRecords(t)[orgA]
	if !present || after.Outcome != "ok" || after.Consecutive != 0 || after.Open {
		t.Fatalf("an operator's enable starts the plugin's records clean before the handler returns: before %+v, after %+v (present %v)", before, after, present)
	}
	// the reset is its own audited act, under its path, for the org that held the count
	var resets []map[string]any
	for _, r := range e.auditRows(t, "detector.breaker.reset") {
		if detail, _ := r["after"].(map[string]any); detail["path"] == "plugin-enable" {
			resets = append(resets, r)
		}
	}
	if len(resets) != 1 || resets[0]["target"] != "detector:"+detProducer+"@org:"+orgA {
		t.Fatalf("the enable's reset is audited once, under the path plugin-enable, got %v", resets)
	}

	// THE NEXT FAILURE classifies from the plugin's LIVE state: the re-armed
	// process runs, is called, and its failure counts from zero
	e.waitPluginState(detPluginID, "running")
	calls := e.detectCalls(t)
	e.uploadFailure(t, "rr-3", "rr_3", "boom rr")
	e.waitResultOf(t, "rr-3")
	fresh := e.waitProducerCount(t, orgA, 1)
	if fresh.Outcome != "error" || e.detectCalls(t) <= calls {
		t.Fatalf("the re-armed process is called and its failure counts from zero, got %+v", fresh)
	}
}

// --- the final seam review: the deploy plane in the event (finding 1) ---------------

// deployPlaneTune is a boot's triage.yaml with the type on
// fingerprint.active — the DOCUMENTED deploy plane of the active set
// (settings.go applyActiveTypes: its async names land in
// Fingerprint.PluginTypes), read by the real loader — over the harness's
// fast loops. The boot mapping copies only case_scoped and
// signature_anchor onto the instance row, so nothing stored names it.
func deployPlaneTune(t *testing.T, types ...string) detTune {
	return func(cfgDir string) *triage.Settings {
		t.Helper()
		active := append([]string{"top", "bottom"}, types...)
		raw := "fingerprint:\n  active: [" + strings.Join(active, ", ") + "]\n"
		if err := os.WriteFile(filepath.Join(cfgDir, "triage.yaml"), []byte(raw), 0o600); err != nil {
			t.Fatal(err)
		}
		st, err := triage.LoadSettings(cfgDir)
		if err != nil {
			t.Fatalf("triage.yaml: %v", err)
		}
		st.PollInterval, st.SweepInterval = 200*time.Millisecond, 200*time.Millisecond
		return &st
	}
}

// effectiveEnabled reads a project's effective active set through the
// real detection-policy read (the resolver's own answer).
func (e *detEnv) effectiveEnabled(t *testing.T, project string) []string {
	t.Helper()
	code, out := e.call(http.MethodGet, "/api/v1/projects/"+project+"/detection-policy", nil, "")
	if code != http.StatusOK {
		t.Fatalf("the effective policy of %s = %d %v", project, code, out)
	}
	data, _ := out["data"].(map[string]any)
	fields, _ := data["fields"].(map[string]any)
	enabled, _ := fields["enabled"].(map[string]any)
	raw, _ := json.Marshal(enabled["effective"])
	var names []string
	_ = json.Unmarshal(raw, &names)
	return names
}

// TestPluginDetectorGenerationEventHonoursTheDeployPlane — the final
// seam review's finding 1 (TENANCY, blocking): the activation event
// missed every org that enables the type through the DEPLOY config.
// triage.yaml's fingerprint.active names the type; the resolver seeds
// it into every project's config before any stored plane applies; the
// enabling-orgs query looked only at the four stored planes and found
// no candidate — so the grouping, the seed job and the effective policy
// all enabled the type while the bump's event went to nobody: the silent
// regroup design section 9 exists to prevent (the JS precedent never
// needed this: the boot plane refuses js: names).
//
// THE REPRO, end to end over the real deploy plane: the type on
// fingerprint.active, one project of the default org with NO stored row;
// the effective policy reads it enabled; the respawn's bump writes the
// audit row and ONE event for the default org with reseedProjects 1. The
// resolver still decides per project: an org whose own stored list
// REPLACES the deploy plane's without the type is told nothing.
func TestPluginDetectorGenerationEventHonoursTheDeployPlane(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")
	orgB := "org_00000000000000000000000002"
	e := bootDetectorEnvTuned(t, dir, dbPath, nil, deployPlaneTune(t, detType), detPluginSpec{id: detPluginID, slug: detSlug, role: "primary", env: map[string]string{
		"TESTPLUGIN_SPAWN_FILE":       filepath.Join(dir, "spawned"),
		"TESTPLUGIN_DETECTOR_RESPAWN": "bump-generation",
	}})
	e.waitPluginState(detPluginID, "running")
	const project = "demo"
	e.ensureProject(t, project)
	// org B's project opts out through its own stored list: a spelled
	// enabled[] REPLACES the deploy plane's list for its projects
	e.seedOrg(t, orgB, "orgb", "pb_deploy")
	code, out := e.call(http.MethodPut, "/api/v1/projects/pb_deploy/settings", map[string]any{
		"values": map[string]any{"fingerprint_policy": map[string]any{"enabled": []string{"top", "bottom"}}}}, "")
	if code != http.StatusOK {
		t.Fatalf("the opt-out policy save = %d %v", code, out)
	}
	// THE PRECONDITION, through the real read: the deploy plane enables the
	// type where nothing is stored; the opt-out holds
	if got := e.effectiveEnabled(t, project); strings.Join(got, ",") != "top,bottom,"+detType {
		t.Fatalf("the deploy plane enables the type for %s (no stored row), got %v", project, got)
	}
	if got := e.effectiveEnabled(t, "pb_deploy"); strings.Join(got, ",") != "top,bottom" {
		t.Fatalf("a stored list replaces the deploy plane's for its project, got %v", got)
	}
	pollFor(t, 20*time.Second, "the first sight to record generation 1", func() bool {
		return e.settingValue(t, pluginGenRow) == "1"
	})
	if n := len(e.activationEvents(t)); n != 0 {
		t.Fatalf("a first sight fires no event, got %d", n)
	}

	// THE RESPAWN with generation 2 (spawn 2): the audit row and ONE event
	for _, verb := range []string{"disable", "enable"} {
		if code, out := e.call(http.MethodPost, "/api/v1/plugins/"+detPluginID+"/"+verb, nil, ""); code != http.StatusOK {
			t.Fatalf("%s = %d %v", verb, code, out)
		}
	}
	e.waitPluginState(detPluginID, "running")
	var events []struct{ org, payload string }
	pollFor(t, 20*time.Second, "the bump's event", func() bool {
		events = e.activationEvents(t)
		return len(events) == 1
	})
	time.Sleep(300 * time.Millisecond)
	if n := len(e.activationEvents(t)); n != 1 {
		t.Fatalf("the deploy-plane-only project's org is told exactly once, got %d events", n)
	}
	if events[0].org != "org_00000000000000000000000001" {
		t.Fatalf("the default org is the one told (org B opted out), got %s", events[0].org)
	}
	var p map[string]any
	if err := json.Unmarshal([]byte(events[0].payload), &p); err != nil {
		t.Fatalf("the event payload is not JSON: %v", err)
	}
	if p["reseedProjects"] != float64(1) || p["generationId"] != "2" || p["type"] != detType || p["displayId"] != detProducer || p["orgId"] != events[0].org {
		t.Fatalf("the event carries the enabling count 1, the new generation, the type and the producer id, got %v", p)
	}
	rows := e.auditRows(t, genChangedAction)
	if len(rows) != 1 {
		t.Fatalf("the bump writes its audit row once, got %d", len(rows))
	}
	if after, _ := rows[0]["after"].(map[string]any); after["generation"] != "2" {
		t.Fatalf("the audit row names the new generation, got %v", rows[0])
	}
}

// --- the final seam review: a conflict loser's describe (finding 4) ------------------

// TestPluginDetectorGenerationEventCountsOnlyOwnedTypes — the final
// seam review's finding 4: the host reports every spawn's describe, a
// conflict loser's included, and the booking counted enabling orgs over
// ALL the detector's types — the one another plugin owns too — so those
// admins read "N projects re-seed" while nothing re-seeds under the
// loser. The booking keeps booking the loser's row (persisted and
// audited) but counts orgs and projects only over the types the producer
// OWNS at booking time (the live host's owner table). THE ORACLE: two
// plugins declare one type, a project enables it; the loser's re-arm
// bumps its generation and writes its audit row with NO event; the
// owner's re-arm over the same project writes one event with the count.
func TestPluginDetectorGenerationEventCountsOnlyOwnedTypes(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")
	const owner, loser = "testorama.aaa", "testorama.bbb"
	spec := func(id string) detPluginSpec {
		return detPluginSpec{id: id, slug: detSlug, role: "primary", env: map[string]string{
			"TESTPLUGIN_SPAWN_FILE":       filepath.Join(dir, "spawned-"+id),
			"TESTPLUGIN_DETECTOR_RESPAWN": "bump-generation",
		}}
	}
	genRow := func(id string) string { return triage.PluginGenRowPrefix + id + "/" + detSlug }
	e := bootDetectorEnv(t, dir, dbPath, nil, spec(owner), spec(loser))
	e.waitPluginState(owner, "running")
	e.waitPluginState(loser, "running")
	const project = "demo"
	e.ensureProject(t, project)
	e.enablePluginType(t, project) // the type the OWNER serves
	for _, id := range []string{owner, loser} {
		pollFor(t, 20*time.Second, id+"'s first sight to record generation 1", func() bool {
			return e.settingValue(t, genRow(id)) == "1"
		})
	}
	rearm := func(id string) {
		t.Helper()
		for _, verb := range []string{"disable", "enable"} {
			if code, out := e.call(http.MethodPost, "/api/v1/plugins/"+id+"/"+verb, nil, ""); code != http.StatusOK {
				t.Fatalf("%s %s = %d %v", verb, id, code, out)
			}
		}
		e.waitPluginState(id, "running")
	}

	// THE LOSER re-arms (spawn 2, generation 2): its row flips, its audit
	// row books, and the type it does not own counts ZERO projects — no event
	rearm(loser)
	pollFor(t, 20*time.Second, "the loser's bump to book", func() bool {
		return e.settingValue(t, genRow(loser)) == "2" && len(e.auditRows(t, genChangedAction)) == 1
	})
	time.Sleep(300 * time.Millisecond)
	if n := len(e.activationEvents(t)); n != 0 {
		t.Fatalf("a conflict loser's describe tells no admin: the enabling project's type is the owner's, got %d events: %+v", n, e.activationEvents(t))
	}
	rows := e.auditRows(t, genChangedAction)
	after, _ := rows[0]["after"].(map[string]any)
	if rows[0]["target"] != "plugin:"+loser || after["generation"] != "2" {
		t.Fatalf("the loser's bump is booked and audited under its own plugin, got %+v", rows[0])
	}
	if orgs, _ := after["orgs"].([]any); len(orgs) != 0 {
		t.Fatalf("the loser's audit row counts no org (it owns no type), got %v", after["orgs"])
	}

	// THE OWNER re-arms over the same project: one event, with the count
	rearm(owner)
	var events []struct{ org, payload string }
	pollFor(t, 20*time.Second, "the owner's bump to tell the enabling org", func() bool {
		events = e.activationEvents(t)
		return len(events) == 1
	})
	time.Sleep(300 * time.Millisecond)
	if n := len(e.activationEvents(t)); n != 1 {
		t.Fatalf("the owner's bump tells the enabling org exactly once, got %d events", n)
	}
	var p map[string]any
	if err := json.Unmarshal([]byte(events[0].payload), &p); err != nil {
		t.Fatalf("the event payload is not JSON: %v", err)
	}
	if events[0].org != "org_00000000000000000000000001" || p["reseedProjects"] != float64(1) || p["generationId"] != "2" ||
		p["type"] != detType || p["displayId"] != owner+"/"+detSlug {
		t.Fatalf("the owner's event goes to the enabling org with the count, the new generation, the type and its producer id, got %v", p)
	}
	rows = e.auditRows(t, genChangedAction)
	if len(rows) != 2 || rows[1]["target"] != "plugin:"+owner {
		t.Fatalf("each bump writes its own audit row under its own plugin, got %+v", rows)
	}
}
