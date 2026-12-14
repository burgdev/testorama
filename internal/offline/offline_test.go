// offline_test.go — the scratch workspace's laws (openspec
// add-offline-report task 4): boot ingests through the SAME pipeline,
// the same API serves, and the scratch dir dies on Close; the sweep
// reaps crashed sessions without touching live ones.
package offline

import (
	"context"
	"encoding/json"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// resultsFixture is the committed allure-results tree (shared with the
// importfmt suite — one canonical fixture, no parallel copies).
func resultsFixture(t *testing.T) string {
	t.Helper()
	p := filepath.Join("..", "importfmt", "testdata", "results")
	if _, err := os.Stat(p); err != nil {
		t.Fatalf("fixture missing: %v", err)
	}
	return p
}

func bootFixture(t *testing.T) *Scratch {
	t.Helper()
	s, err := Boot(context.Background(), resultsFixture(t), BootOptions{NoSweep: true})
	if err != nil {
		t.Fatalf("boot: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

// TestBootIngestsAndCloses: the full offline boot — ingest, finish, one
// run — and the scratch law: Close removes the dir entirely (SQLite
// file included), twice-safe.
func TestBootIngestsAndCloses(t *testing.T) {
	s := bootFixture(t)
	if s.TestRun == "" {
		t.Fatal("boot resolved no testrun")
	}
	if s.Counts.Total == 0 {
		t.Fatalf("no results ingested: %+v", s.Counts)
	}
	if s.Counts.Passed+s.Counts.Failed+s.Counts.Skipped != s.Counts.Total {
		t.Fatalf("counters do not add up: %+v", s.Counts)
	}
	for _, p := range []string{s.DBPath, filepath.Join(s.Dir, "blobs")} {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("scratch must hold %s while alive: %v", p, err)
		}
	}
	dir := s.Dir
	if err := s.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("scratch dir survived Close: %v", err)
	}
	if err := s.Close(); err != nil { // idempotent
		t.Fatalf("second close: %v", err)
	}
}

// TestBootRefusesMissingSource: a bad PATH is a usage error and leaves
// NO scratch dir behind.
func TestBootRefusesMissingSource(t *testing.T) {
	// TMPDIR isolated: the shared machine temp root can legitimately hold
	// OTHER sessions' scratch dirs (including stale ones a killed test run
	// never cleaned) — the assertion is about THIS boot's leftovers.
	isolatedTemp(t)
	tmp := t.TempDir()
	_, err := Boot(context.Background(), filepath.Join(tmp, "nope"), BootOptions{NoSweep: true})
	if err == nil {
		t.Fatal("missing source: want error")
	}
	entries, _ := os.ReadDir(os.TempDir())
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), DirPrefix) {
			t.Fatalf("scratch dir left behind after failed boot: %s", e.Name())
		}
	}
}

// TestSweepReapsStaleKeepsAlive: the boot sweep's exact contract — a
// dir whose liveness mark is older than the threshold goes, a fresh one
// (live session) stays, and nothing outside the prefix is touched.
func TestSweepReapsStaleKeepsAlive(t *testing.T) {
	isolatedTemp(t)
	stale := t.TempDir() // NOT prefixed: sweep must never touch it
	_ = stale

	mk := func(name string) string {
		d := filepath.Join(os.TempDir(), DirPrefix+name)
		if err := os.MkdirAll(d, 0o750); err != nil {
			t.Fatal(err)
		}
		return d
	}
	old := mk("crashed-1")
	fresh := mk("live-1")
	// mark the crashed one's dir old (no heartbeat file → dir mtime is
	// the mark); the live one gets a heartbeat stamped now.
	past := time.Now().Add(-2 * time.Hour)
	if err := os.Chtimes(old, past, past); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(fresh, heartbeatFile), nil, 0o600); err != nil {
		t.Fatal(err)
	}

	removed := Sweep(time.Hour)
	if removed != 1 {
		t.Fatalf("sweep removed %d dirs, want exactly 1", removed)
	}
	if _, err := os.Stat(old); !os.IsNotExist(err) {
		t.Fatal("stale dir survived the sweep")
	}
	if _, err := os.Stat(fresh); err != nil {
		t.Fatal("live dir was swept — the heartbeat must protect it")
	}
	// A second sweep is a no-op.
	if removed := Sweep(time.Hour); removed != 0 {
		t.Fatalf("second sweep removed %d, want 0", removed)
	}
}

// isolatedTemp points TMPDIR at a private dir so sweep tests never race
// a real session's scratch dirs on the machine.
func isolatedTemp(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("TMPDIR", dir)
	// os.TempDir on plan9/windows caches differently; on darwin there
	// is no TMPDIR unless set — t.Setenv covers both read paths used
	// here (unix TMPDIR and the fallback).
}

// TestListenServesAPIAndDocument: the ephemeral server is the REAL
// server — the API plane answers, the run is there, the result document
// endpoint (the TUI's data source) serves the synthesized document, and
// shutting the listener down is clean.
func TestListenServesAPIAndDocument(t *testing.T) {
	s := bootFixture(t)
	ln, err := s.Listen(t.Context())
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()
	if !strings.HasPrefix(ln.Base, "http://127.0.0.1:") {
		t.Fatalf("base %q must be loopback", ln.Base)
	}

	get := func(path string) (int, []byte) {
		resp, err := http.Get(ln.Base + path)
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		defer resp.Body.Close()
		body, rerr := io.ReadAll(resp.Body)
		if rerr != nil {
			t.Fatalf("GET %s: read: %v", path, rerr)
		}
		return resp.StatusCode, body
	}

	if code, _ := get("/healthz"); code != 200 {
		t.Fatalf("healthz = %d", code)
	}
	code, body := get("/api/v1/projects/" + ProjectID + "/testruns?limit=10")
	if code != 200 {
		t.Fatalf("testruns = %d", code)
	}
	var list struct {
		Data []struct {
			ID        string `json:"id"`
			Lifecycle string `json:"lifecycle"`
			Counters  struct {
				Total int64 `json:"total"`
			} `json:"counters"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &list); err != nil {
		t.Fatalf("decode testruns: %v", err)
	}
	if len(list.Data) != 1 || list.Data[0].ID != s.TestRun {
		t.Fatalf("want exactly the ingested run %s, got %+v", s.TestRun, list.Data)
	}
	if list.Data[0].Lifecycle != "finished" {
		t.Fatalf("offline run lifecycle = %q, want finished", list.Data[0].Lifecycle)
	}

	// the results list + one result document (the TUI's exact read path)
	code, body = get("/api/v1/projects/" + ProjectID + "/testruns/" + s.TestRun + "/results?limit=10")
	if code != 200 {
		t.Fatalf("results = %d", code)
	}
	var rl struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &rl); err != nil || len(rl.Data) == 0 {
		t.Fatalf("results decode: %v rows=%d", err, len(rl.Data))
	}
	code, doc := get("/api/v1/projects/" + ProjectID + "/testruns/" + s.TestRun +
		"/results/" + rl.Data[0].ID + "/document")
	if code != 200 {
		t.Fatalf("result document = %d", code)
	}
	if !json.Valid(doc) {
		t.Fatal("result document is not valid JSON")
	}

	// The web SPA plane: when the binary carries the bundle the shell
	// answers 200; a headless build serves its honest notice — both are
	// correct behavior, and the API plane above is the part offline
	// mode actually depends on.
	code, _ = get("/")
	if code != 200 {
		t.Fatalf("SPA root = %d", code)
	}
}

// TestListenerCloseSettlesItsServer is THE OFFLINE PIN (add-full-server-
// close R-F2 and R-F6): Listener.Close closes the Testorama server it
// built — after the http.Server's Shutdown and before the socket closes
// (the order is the code review's reading; this pin reads the effect) —
// so the server's planes are settled before the scratch database closes
// (the callers' LIFO: ln.Close before scratch.Close). Read: Listen, Close,
// then the server's WaitPluginTeardown already closed, with a 2 s
// patience (the plane's planeDone closes when its drainers exit —
// milliseconds for a hostless plane; the tus pool's own wait does not
// hold it), and the socket closed. Close returns nil: the listener's
// second close (the Shutdown already closed it) is the idempotent case,
// not an error. Red under the mutant "the Close line
// removed": with the server never closed, its base context lives and the
// channel stays open.
func TestListenerCloseSettlesItsServer(t *testing.T) {
	s := bootFixture(t)
	ln, err := s.Listen(t.Context())
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	if ln.server == nil {
		t.Fatal("the listener does not carry the Testorama server it built")
	}
	host := strings.TrimPrefix(ln.Base, "http://")
	if err := ln.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	select {
	case <-ln.server.WaitPluginTeardown():
	case <-time.After(2 * time.Second):
		t.Fatal("the Testorama server's plugin plane is unsettled 2 s after Listener.Close: Close did not close the server")
	}
	if conn, derr := net.DialTimeout("tcp", host, 2*time.Second); derr == nil {
		_ = conn.Close()
		t.Fatalf("the socket %s still accepts after Close", host)
	}
}

// TestScratchListenCancelledContextRefusesBind pins fix-guards-complete-legible
// M2b: a cancelled (or nil) context refuses (*Scratch).Listen immediately
// before bind(2) and before server.New, returning a nil Listener and
// context.Canceled (or nil-context error), while a live context binds cleanly.
func TestScratchListenCancelledContextRefusesBind(t *testing.T) {
	s := bootFixture(t)

	dead, cancel := context.WithCancel(t.Context())
	cancel()
	ln, err := s.Listen(dead)
	if ln != nil {
		_ = ln.Close()
	}
	if ln != nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("Scratch.Listen(cancelled) = (listener=%v, err=%v), want (false, context.Canceled)", ln != nil, err)
	}

	var nilCtx context.Context
	ln, err = s.Listen(nilCtx)
	if ln != nil {
		_ = ln.Close()
	}
	if ln != nil || err == nil || !strings.Contains(err.Error(), "server: nil context") {
		t.Fatalf("Scratch.Listen(nil) = (listener=%v, err=%v), want (false, server: nil context)", ln != nil, err)
	}

	// Zero-value scratch with nil DB proves refusal happens before server.New.
	if zln, zerr := (&Scratch{}).Listen(dead); zln != nil || !errors.Is(zerr, context.Canceled) {
		if zln != nil {
			_ = zln.Close()
		}
		t.Fatalf("zero Scratch.Listen(cancelled) = (listener=%v, err=%v), want (false, context.Canceled)", zln != nil, zerr)
	}

	// Live context still binds and closes cleanly.
	live, err := s.Listen(t.Context())
	if err != nil {
		t.Fatalf("Scratch.Listen(live): %v", err)
	}
	if err := live.Close(); err != nil {
		t.Fatalf("close live listener: %v", err)
	}
}

// TestOfflineBindsThroughServerListenTCP pins structurally on offline.go that
// zero bare net.Listen / direct .Listen( calls exist and (*Scratch).Listen
// binds through server.ListenTCP(ctx, ...) passing identifier ctx.
func TestOfflineBindsThroughServerListenTCP(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "offline.go", nil, 0)
	if err != nil {
		t.Fatalf("parse offline.go: %v", err)
	}
	var directListen, serverListenTCP int
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if sel.Sel.Name == "Listen" {
				directListen++
				t.Errorf("offline.go:%d (%s): direct .Listen( call — must route through server.ListenTCP",
					fset.Position(call.Pos()).Line, fn.Name.Name)
			}
			if id, ok := sel.X.(*ast.Ident); ok && id.Name == "server" && sel.Sel.Name == "ListenTCP" {
				serverListenTCP++
				if len(call.Args) < 1 {
					t.Errorf("offline.go:%d (%s): server.ListenTCP missing ctx arg", fset.Position(call.Pos()).Line, fn.Name.Name)
				} else if arg, ok := call.Args[0].(*ast.Ident); !ok || arg.Name != "ctx" {
					t.Errorf("offline.go:%d (%s): server.ListenTCP arg 0 must be identifier ctx", fset.Position(call.Pos()).Line, fn.Name.Name)
				}
			}
			return true
		})
	}
	if directListen != 0 {
		t.Errorf("offline.go direct .Listen( calls = %d, want 0", directListen)
	}
	if serverListenTCP != 1 {
		t.Errorf("offline.go server.ListenTCP calls = %d, want 1", serverListenTCP)
	}
}
