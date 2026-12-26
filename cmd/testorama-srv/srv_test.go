package main

// srv_test.go — the serverless-flavor specs (openspec
// add-serverless-deploy task 1): the binary's closure contains NONE of
// the dropped packages (the go list gate — the testo-client thin_test
// precedent), stays under the size budget (the measured-flavor gate:
// aws-sdk+s3, pgx, otel, tusd, mark3labs/mcp and prometheus are the
// KEEP list, so the budget carries them; a re-linked TUI/charm stack,
// sqlite driver or UI embed each add 8-15MB and trip it), refuses the
// client command surface, refuses sqlite DSNs, refuses the worker role,
// honors the platform PORT contract, and answers the UI shell paths
// with the JSON notice + hosted-UI redirect.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/burgdev/testorama/internal/server"
	"github.com/burgdev/testorama/internal/version"
)

// srvTags is the flavor's build configuration — identical to the
// justfile _build-srv recipe and Dockerfile.srv: the srv tag (PG-only
// driver split, no dist embed via the overlay), nostyle (no charm
// styling stack — log lines are JSON), CGO off, release flags.
const srvTags = "srv nostyle"

// overlayJSON mints the build overlay that replaces the generated SPA
// embed bridge (web/distembed_gen.go) with an empty package: the srv
// flavor must not embed the web UI even on machines that ran
// `just web build` (the proposal's "no dist embed (nil distFS)").
// moduleRoot is the repo root, ABSOLUTE, from the working directory:
// go test runs test binaries (and their exec.Command children) with
// the CWD set to the PACKAGE dir, two below the root, so every
// cross-package path below must be anchored here, never relative.
// Never from the compiler's file names: under -trimpath they are module
// paths and name no directory (openspec improve-build-time, R2).
func moduleRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func overlayJSON(t *testing.T) string {
	t.Helper()
	stub := filepath.Join(t.TempDir(), "dist_none.go")
	if err := os.WriteFile(stub, []byte("package web\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	// The Replace key must be ABSOLUTE. `go test` runs this test (and
	// buildSrv's `go build .`) from the PACKAGE dir, where a relative
	// "web/distembed_gen.go" resolves to a nonexistent path: the overlay
	// then ADDS a stub package at cmd/testorama-srv/web instead of
	// replacing the real generated bridge — a machine that ran
	// `just web build` (web/dist + the generated file present) leaks the
	// SPA into the no-dist-embed flavor (47.52MB against the
	// overlay-honest 42.77MB), and the EmbedFiles guard below lists the
	// fake stub package instead of the real web (a tautological 0 —
	// proven by the Nov-24 gate flake's HEAD-archive A/B).
	// The overlay file must not look like a buildable Go file to `go
	// build ./...` elsewhere; it is referenced ONLY through this overlay.
	ov := filepath.Join(t.TempDir(), "srv_overlay.json")
	body := fmt.Sprintf(`{"Replace":{"%s":%q}}`, filepath.Join(moduleRoot(t), "web", "distembed_gen.go"), stub)
	if err := os.WriteFile(ov, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return ov
}

// The flavor binary's ONE build per test run (the exact shape `just
// build srv` ships). The Once and its results are the package's: as the
// function's own locals they were fresh at every call, so every call
// built again (runSrv's every call, and each startup test: 32 builds per
// `go test` of the package, 32N under `-count=N`; about 7 to 10 s each
// under the rig, and the package's 10 m timeout fired in the saturated
// runs of 2026-11-28), and every build left its 51 MB directory under
// TMPDIR with no exit path removing it (194 on the lane box that day;
// law L5). The directory is recorded before the build's first fallible
// step and TestMain removes it on every exit path.
var (
	srvBuildOnce sync.Once
	srvBuildBin  string
	srvBuildDir  string
	srvBuildErr  string
)

// buildSrv builds the real flavor binary once per test run (the exact
// shape `just build srv` ships).
func buildSrv(t *testing.T) string {
	t.Helper()
	srvBuildOnce.Do(func() {
		dir, err := os.MkdirTemp("", "testo-server-bin-")
		if err != nil {
			srvBuildErr = err.Error()
			return
		}
		srvBuildDir = dir
		bin := filepath.Join(dir, "testo-server")
		out, err := exec.Command("go", "build", "-overlay", overlayJSON(t), //nolint:gosec // G204: the suite's own command, go build of this repository's server package with the overlay, tags and ldflags the test built from its own temp files: every argument a constant or the test's own path (fix-lint-gosec, R-LG-6)
			"-trimpath", "-tags", srvTags, "-ldflags", "-s -w",
			"-o", bin, ".").CombinedOutput()
		if err != nil {
			srvBuildErr = fmt.Sprintf("go build: %v: %s", err, out)
			return
		}
		srvBuildBin = bin
	})
	if srvBuildErr != "" {
		t.Fatalf("build srv binary: %s", srvBuildErr)
	}
	return srvBuildBin
}

// runSrv executes the flavor binary with env, returning stdout/stderr/
// exit code.
func runSrv(t *testing.T, env []string, args ...string) (string, string, int) {
	t.Helper()
	cmd := exec.Command(buildSrv(t), args...) //nolint:gosec // G204: the server binary the suite built itself (buildSrv) and the test's own arguments (fix-lint-gosec, R-LG-6)
	cmd.Env = append(os.Environ(), env...)
	var stdout, stderr strings.Builder
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	code := 0
	var ee *exec.ExitError
	if errors.As(err, &ee) { // exec.Cmd.Wait answers the ExitError bare (exec.go)
		code = ee.ExitCode()
	} else if err != nil {
		t.Fatalf("run %v: %v", args, err)
	}
	return stdout.String(), stderr.String(), code
}

// TestSrvClosureGuard is THE mechanical closure law (task 1): the
// flavor's dependency closure contains none of the dropped package
// families. A future import that drags the TUI, the client command
// surface, the charm stack, the sqlite driver or the SPA embed back in
// fails HERE (and the justfile's _build-srv twin fails the build).
func TestSrvClosureGuard(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", "-tags", srvTags, ".").CombinedOutput()
	if err != nil {
		t.Fatalf("go list -deps: %v: %s", err, out)
	}
	for _, banned := range []string{
		// the TUI + charm styling stack
		"charmbracelet", "bubbletea", "lipgloss", "internal/tui",
		// the client command surface (the query/admin/login families —
		// NOT internal/case or internal/apiclient, which are server-side
		// domain helpers the API closure legitimately reaches)
		"internal/commands/full",
		// the sqlite driver (PG-only flavor)
		"modernc.org/sqlite",
		// the AWS ambient credential chain (openspec reduce-srv-binary:
		// the flavor builds the S3 client from env keys directly; the
		// chain — config/imds/sts/sso/ssooidc/signin — is the fat binary's
		// ?ambient=1 lane, registered from internal/commands/full)
		"aws-sdk-go-v2/config",
		"feature/ec2/imds",
		"service/sts",
		"service/sso",
		"service/signin",
		// the embedded SPA (the embed bridge is overlaid away; web itself
		// stays linked by routes_ui — the not-built notice plane)
	} {
		for _, line := range strings.Split(string(out), "\n") {
			if strings.Contains(line, banned) {
				t.Errorf("srv dependency closure contains %q (%s)", banned, line)
			}
		}
	}
	// The SPA-embed law, MECHANICALLY (review round): under the flavor's
	// build overlay, package web embeds ZERO files — the REAL web
	// package, referenced root-relative (go test's CWD is the package
	// dir; a "./web" pattern there lists the overlay-created stub
	// package instead, a tautological 0). The size gate alone
	// cannot catch a UI-embed regression — the dist adds only ~4MB against
	// the gate's headroom — this assertion does, exactly.
	out, err = exec.Command("go", "list", "-overlay", overlayJSON(t), //nolint:gosec // G204: the suite's own command, go list over this repository with the overlay the test built from its own temp files: every argument a constant or the test's own path (fix-lint-gosec, R-LG-6)
		"-tags", srvTags, "-f", `{{len .EmbedFiles}}`, filepath.Join(moduleRoot(t), "web")).CombinedOutput()
	if err != nil {
		t.Fatalf("go list EmbedFiles: %v: %s", err, out)
	}
	if n := strings.TrimSpace(string(out)); n != "0" {
		t.Errorf("package web embeds %s file(s) under the srv overlay — the SPA embed crept back in (overlay broken, or a new //go:embed in web/)", n)
	}
	// `out` above now holds the embed count — RE-LIST the closure for the
	// keep-list below (the dep listing is a different query).
	out, err = exec.Command("go", "list", "-deps", "-tags", srvTags, ".").CombinedOutput()
	if err != nil {
		t.Fatalf("re-list deps: %v: %s", err, out)
	}

	// The KEEP list sanity: the server-side surfaces this flavor exists
	// to serve must still be present (a too-aggressive future drop that
	// hollows the API out trips this, not just the size gate).
	for _, want := range []string{
		"github.com/burgdev/testorama/internal/server",
		"github.com/burgdev/testorama/internal/live",
		"github.com/burgdev/testorama/internal/ops",
		"github.com/burgdev/testorama/internal/ingest",
		"github.com/burgdev/testorama/internal/storage",
		"github.com/burgdev/testorama/internal/mcp",
		"github.com/aws/aws-sdk-go-v2/service/s3",
		"github.com/jackc/pgx/v5",
	} {
		found := false
		for _, line := range strings.Split(string(out), "\n") {
			if strings.TrimSpace(line) == want {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("srv dependency closure LOST %s — the keep-list shrank; the serverless flavor still serves this plane", want)
		}
	}
}

// TestSrvSizeBudget pins the flavor's size: the measured baseline with
// the keep-list linked (aws s3 client, pgx, otel, tusd, mcp, prometheus)
// is ~41MB stripped after the env-key S3 construction (43.4MB before —
// openspec reduce-srv-binary); the gate leaves room for dependency
// growth but trips on any single dropped-family relink (+8-15MB each)
// or a relink of the ambient credential chain (+2.4MB — also caught by
// the closure guard). The proposal's original ≤20MB arithmetic predates
// the keep-list (the s3 client alone is ~16MB); the guard's job is the
// closure, not the absolute grams.
//
// THE BUDGET IS THE OWNER'S RULING, a feature's honest cost priced in,
// and it has moved twice. 50 MB on 2026-11-26: the JS detector runtime
// (add-js-detector-runtime) adds goja, regexp2 and goja's go-sourcemap
// and pprof baggage, about 8 MB; measured 49.65 MB stripped. 70 MB on
// 2026-11-28, in the owner's words "Increase binary max size to
// 70mb": the detector plugin protocol (add-detector-plugin-protocol)
// grew the binary by about 0.2 MB (the triage bridge, the wire, the
// wiring) against about 0.13 MB of headroom; measured 50.07 MB stripped.
// That leaves about 20 MB for the slices ahead, and the guard still
// catches the accidental relinks above. The shrinkable piece stays
// optional, not required: go-sourcemap (goja pulls it, Testorama never
// reads source maps); a goja replace directive would reclaim 2 to 4 MB.
func TestSrvSizeBudget(t *testing.T) {
	bin := buildSrv(t)
	st, err := os.Stat(bin)
	if err != nil {
		t.Fatal(err)
	}
	const budget = 70 << 20
	if st.Size() >= budget {
		t.Errorf("srv binary is %.2f MB (budget %d MB); inspect with: go tool nm / bloaty; a dropped family (TUI, sqlite driver, UI embed) relinked?",
			float64(st.Size())/(1<<20), budget>>20)
	}
	t.Logf("srv binary: %.2f MB (budget %d MB)", float64(st.Size())/(1<<20), budget>>20)
}

// TestSrvSurface: version/help exit 0; the client command surface and
// everything else the fat binary owns are usage errors (exit 2) naming
// the full binary.
func TestSrvSurface(t *testing.T) {
	for _, args := range [][]string{{"--help"}, {"-h"}, {"help"}, {"serve", "--help"}} {
		_, stderr, code := runSrv(t, nil, args...)
		if code != 0 {
			t.Errorf("%v: exit %d, want 0 (stderr %q)", args, code, stderr)
		}
	}
	out, _, code := runSrv(t, nil, "version")
	if code != 0 || !strings.HasPrefix(strings.TrimSpace(out), "dev-") && !strings.Contains(out, version.String()) {
		t.Errorf("version: exit %d out %q", code, out)
	}
	if out2, _, c2 := runSrv(t, nil, "--version"); c2 != 0 || strings.TrimSpace(out2) != strings.TrimSpace(out) {
		t.Errorf("--version: exit %d out %q (want %q)", c2, out2, out)
	}
	for _, sub := range []string{
		"run", "watch", "upload", "testo", "test", "defect", "triage", "set",
		"tui", "login", "logout", "whoami", "mcp", "config", "init", "admin",
		"report", "no-such-cmd",
	} {
		_, stderr, code := runSrv(t, nil, sub)
		if code != 2 {
			t.Errorf("%s: exit %d, want 2 (stderr %q)", sub, code, stderr)
		}
		if !strings.Contains(stderr, "unknown subcommand") {
			t.Errorf("%s: stderr must name the refusal:\n%s", sub, stderr)
		}
	}
}

// TestSrvSqliteRefused: the PG-only guard fires on BOTH modes with the
// fix named (the full binary covers sqlite deployments).
func TestSrvSqliteRefused(t *testing.T) {
	for _, mode := range [][]string{{"serve"}, {"jobs"}} {
		_, stderr, code := runSrv(t, []string{
			"TESTORAMA_DB=sqlite:///tmp/nope.db", "TESTORAMA_ADDR=127.0.0.1:0",
		}, mode...)
		if code != 1 {
			t.Errorf("%s: exit %d, want 1 (stderr %q)", mode[0], code, stderr)
		}
		if !strings.Contains(stderr, "Postgres-only") || !strings.Contains(stderr, "testorama") {
			t.Errorf("%s: refusal must name the flavor and the fix:\n%s", mode[0], stderr)
		}
	}
}

// TestSrvWorkerRoleRefused: serve has no worker lane (the ruling) — a
// TESTORAMA_ROLES=worker deployment is steered at `jobs`.
func TestSrvWorkerRoleRefused(t *testing.T) {
	_, stderr, code := runSrv(t, []string{
		// A postgres DSN shape: the roles guard runs before any pool is
		// opened, so the (unreachable) host is fine.
		"TESTORAMA_DB=postgres://127.0.0.1:1/testorama?sslmode=disable",
		"TESTORAMA_ROLES=worker", "TESTORAMA_ADDR=127.0.0.1:0",
	}, "serve")
	if code != 1 {
		t.Fatalf("exit %d, want 1 (stderr %q)", code, stderr)
	}
	if !strings.Contains(stderr, "testo-server jobs") {
		t.Errorf("refusal must point at the jobs mode:\n%s", stderr)
	}
}

// TestSrvNoticeAndRedirect: the shell paths answer the JSON notice, the
// hosted-UI redirect preserves the path, and everything else passes
// through to the real API handler.
func TestSrvNoticeAndRedirect(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTeapot) // sentinel: the pass-through landed
	})
	t.Run("notice without external url", func(t *testing.T) {
		h := uiNoticeHandler(next, "")
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest("GET", "/projects", nil))
		if rr.Code != http.StatusOK {
			t.Fatalf("GET /projects: %d, want 200", rr.Code)
		}
		var body map[string]any
		if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
			t.Fatalf("notice is not JSON: %v (%s)", err, rr.Body.String())
		}
		if s, _ := body["notice"].(string); !strings.Contains(s, "API only") {
			t.Errorf("notice text: %v", body["notice"])
		}
	})
	t.Run("redirect with external url", func(t *testing.T) {
		h := uiNoticeHandler(next, "https://ui.example.com")
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest("GET", "/projects/demo/testruns", nil))
		if rr.Code != http.StatusFound {
			t.Fatalf("GET shell path: %d, want 302", rr.Code)
		}
		if loc := rr.Header().Get("Location"); loc != "https://ui.example.com/projects/demo/testruns" {
			t.Errorf("Location: %q", loc)
		}
	})
	t.Run("api paths pass through", func(t *testing.T) {
		h := uiNoticeHandler(next, "https://ui.example.com")
		for _, p := range []string{"/api/v1/health", "/files/x/y", "/testruns/t1/report/", "/metrics", "/healthz"} {
			rr := httptest.NewRecorder()
			h.ServeHTTP(rr, httptest.NewRequest("GET", p, nil))
			if rr.Code != http.StatusTeapot {
				t.Errorf("GET %s: %d, want pass-through (418 sentinel)", p, rr.Code)
			}
		}
	})
	t.Run("shell paths follow the server allowlist", func(t *testing.T) {
		// isShellPath here consumes server.ShellPaths() — pin a few known
		// shell routes plus one known non-shell route so a list swap (not a
		// logic change) still trips this test.
		exact, prefixes := server.ShellPaths()
		for _, p := range []string{"/", "/settings", "/login", "/projects", "/storage"} {
			if !isShellPath(p, exact, prefixes) {
				t.Errorf("%s must be a shell path", p)
			}
		}
		for _, p := range []string{"/api", "/files", "/testruns", "/api/v1/events"} {
			if isShellPath(p, exact, prefixes) {
				t.Errorf("%s must NOT be a shell path (reserved planes)", p)
			}
		}
	})
}

// TestSrvServeDefaultSignalContextNotNil pins fix-guards-complete-legible M3:
// calling serve(args) directly without touching srvSignalContext receives a
// live non-nil context from the declaration-initialized function var (never
// panics and never fails with "server: nil context"). Binding an already-
// occupied loopback address returns EADDRINUSE before DB init without leaving
// any listener bound.
func TestSrvServeDefaultSignalContextNotNil(t *testing.T) {
	occ, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("open occupied loopback listener: %v", err)
	}
	defer func() { _ = occ.Close() }()

	t.Setenv("TESTORAMA_DB", "postgres://127.0.0.1:1/unused")
	t.Setenv("TESTORAMA_AUTH", "none")
	t.Setenv("TESTORAMA_ROLES", "")
	t.Setenv("TESTORAMA_ADDR", "")
	t.Setenv("PORT", "")
	t.Setenv("TESTORAMA_ERRORS_DSN", "")

	serr := serve([]string{"--addr", occ.Addr().String()})
	if serr == nil {
		t.Fatal("serve on occupied loopback returned nil error, want bind error")
	}
	if errors.Is(serr, context.Canceled) || strings.Contains(serr.Error(), "nil context") {
		t.Fatalf("direct serve(args) saw dead/nil default signal context: %v", serr)
	}
}

// TestSrvServeCancelledContextRefusesBind pins fix-guards-complete-legible M3:
// with an already-cancelled srvSignalContext, serve refuses both a free numeric
// address (127.0.0.1:0) and an already-occupied loopback address immediately
// with context.Canceled (never binding the free port and never returning
// EADDRINUSE).
func TestSrvServeCancelledContextRefusesBind(t *testing.T) {
	occ, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("open occupied loopback listener: %v", err)
	}
	defer func() { _ = occ.Close() }()

	t.Setenv("TESTORAMA_DB", "postgres://127.0.0.1:1/unused")
	t.Setenv("TESTORAMA_AUTH", "none")
	t.Setenv("TESTORAMA_ROLES", "")
	t.Setenv("TESTORAMA_ADDR", "")
	t.Setenv("PORT", "")
	t.Setenv("TESTORAMA_ERRORS_DSN", "")

	orig := srvSignalContext
	t.Cleanup(func() { srvSignalContext = orig })
	srvSignalContext = func() (context.Context, context.CancelFunc) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		return ctx, cancel
	}

	for _, tc := range []struct {
		name string
		addr string
	}{
		{"free numeric", "127.0.0.1:0"},
		{"occupied loopback", occ.Addr().String()},
	} {
		serr := serve([]string{"--addr", tc.addr})
		if !errors.Is(serr, context.Canceled) {
			t.Fatalf("serve(%s %s) on cancelled ctx = %v, want context.Canceled", tc.name, tc.addr, serr)
		}
	}
}

// TestSrvServeBindsThroughServerListenTCP pins structurally on
// cmd/testorama-srv/serve.go that zero direct .Listen( calls remain and
// exactly one server.ListenTCP(ctx, ...) call passes bare identifier ctx.
func TestSrvServeBindsThroughServerListenTCP(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "serve.go", nil, 0)
	if err != nil {
		t.Fatalf("parse serve.go: %v", err)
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
				t.Errorf("serve.go:%d (%s): direct .Listen( call — must route through server.ListenTCP",
					fset.Position(call.Pos()).Line, fn.Name.Name)
			}
			if id, ok := sel.X.(*ast.Ident); ok && id.Name == "server" && sel.Sel.Name == "ListenTCP" {
				serverListenTCP++
				if len(call.Args) < 1 {
					t.Errorf("serve.go:%d (%s): server.ListenTCP missing ctx arg", fset.Position(call.Pos()).Line, fn.Name.Name)
				} else if arg, ok := call.Args[0].(*ast.Ident); !ok || arg.Name != "ctx" {
					t.Errorf("serve.go:%d (%s): server.ListenTCP arg 0 must be identifier ctx", fset.Position(call.Pos()).Line, fn.Name.Name)
				}
			}
			return true
		})
	}
	if directListen != 0 {
		t.Errorf("cmd/testorama-srv/serve.go direct .Listen( calls = %d, want 0", directListen)
	}
	if serverListenTCP != 1 {
		t.Errorf("cmd/testorama-srv/serve.go server.ListenTCP calls = %d, want 1", serverListenTCP)
	}
}
