package full

// serve_declared_test.go — the projects.yaml plane's PROCESS pins
// (add-projects-as-config design §8, P4's and P7's boot halves): the
// full server boots through the real env names and a real config dir,
// and a refused projects.yaml aborts the boot.
//
//   - TestServeBootRefusesOnDeclaredLoaderFault: a grammar fault (an
//     alias, design §2's L1) fails the boot's load — the process never
//     serves, and the error names the file's line.
//   - TestServeBootRefusesOnDeclaredApplicationRefusal: a grammar-clean
//     file whose application refuses (A5 — the space the file names does
//     not exist in the fresh database) fails the boot AFTER the
//     construction: Serve returns the refusal, closeServer ran exactly
//     once (the planes settle), and the refusal's records — the
//     project.declare.rejected audit row and the config.reload_rejected
//     alarm — are in the database.
//   - TestServeBootRefusesOnDeclaredRepoRefusal (add-projects-config-
//     repo-key, P6's boot half): a file whose last entry carries the git
//     remote form fails the boot's LOAD naming the law's own message;
//     the port never answers, the first valid entry uncreated.
//
// Both red under a boot that applies-what-it-can or serves with a
// refused file (design §3's fail-closed law).

import (
	"bytes"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/server"
)

// declaredBootEnv points a full-server boot at a throwaway temp dir
// (the real env names, serveStopBoot's shape) and writes the
// projects.yaml the pin boots against.
func declaredBootEnv(t *testing.T, projectsYAML string) string {
	t.Helper()
	boot := t.TempDir()
	cfgDir := filepath.Join(boot, "config")
	if err := os.MkdirAll(cfgDir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cfgDir, "projects.yaml"), []byte(projectsYAML), 0o600); err != nil {
		t.Fatal(err)
	}
	for k, v := range serveStopBoot(boot) {
		t.Setenv(k, v)
	}
	return filepath.Join(boot, "testorama.db")
}

// TestServeBootRefusesOnDeclaredLoaderFault pins P4's process half: the
// grammar fault fails the boot with the loader's line-named refusal.
func TestServeBootRefusesOnDeclaredLoaderFault(t *testing.T) {
	declaredBootEnv(t, "projects:\n  - id: bad\n    name: &a Bad\n  - id: worse\n    name: *a\n")

	done := make(chan error, 1)
	go func() { done <- Serve(nil) }()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("Serve accepted an alias-bearing projects.yaml")
		}
		if !strings.Contains(err.Error(), "line") || !strings.Contains(err.Error(), "anchors") {
			t.Fatalf("Serve returned %v, want the loader's line-named refusal", err)
		}
	case <-time.After(90 * time.Second):
		t.Fatal("Serve hung on a refused projects.yaml — the boot did not fail closed")
	}
}

// TestServeBootRefusesOnDeclaredApplicationRefusal pins P7's process
// half: the grammar-clean file whose application refuses aborts the
// boot AFTER the construction — Serve returns the refusal, the planes
// settle exactly once, and the refusal's records are in the database.
// The fixture carries a VALID FIRST entry (the review's D4: the
// one-entry fixture could show neither M5b nor M5c): the refusal names
// the file, the line and the entry, and the valid first entry is NOT
// created — nothing is applied (design §3's all-or-nothing law).
func TestServeBootRefusesOnDeclaredApplicationRefusal(t *testing.T) {
	dbPath := declaredBootEnv(t, "projects:\n  - id: valid-first\n    name: Valid First\n  - id: checkout\n    name: Checkout\n    space: payments\n")
	// The fresh database carries no spaces: A5 refuses the SECOND entry —
	// nothing is applied, the boot aborts (design §3's fail-closed law).

	var closed []*server.Server
	prev := closeServer
	closeServer = func(s *server.Server) {
		closed = append(closed, s)
		s.Close()
	}
	t.Cleanup(func() { closeServer = prev })

	done := make(chan error, 1)
	go func() { done <- Serve(nil) }()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("Serve served with a refused projects.yaml application")
		}
		if !strings.Contains(err.Error(), "payments") || !strings.Contains(err.Error(), "does not exist") {
			t.Fatalf("Serve returned %v, want the A5 refusal naming the space", err)
		}
		// M5c: the message names the file, the line and the entry — not
		// only the space's name (the review's D4).
		for _, sub := range []string{"projects.yaml", "line 4", `projects[2] (id "checkout")`} {
			if !strings.Contains(err.Error(), sub) {
				t.Fatalf("Serve returned %q, want the refusal naming %q", err.Error(), sub)
			}
		}
	case <-time.After(90 * time.Second):
		t.Fatal("Serve hung on a refused application — the boot did not fail closed")
	}
	if len(closed) != 1 || closed[0] == nil {
		t.Fatalf("closeServer ran %d times, want exactly once (the planes settle on the abort)", len(closed))
	}

	// The refusal's records landed in the database the boot opened.
	d, err := db.Open(t.Context(), "sqlite://"+dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = d.Close() }()
	var audits int
	if err := d.Read.QueryRowContext(t.Context(),
		`SELECT COUNT(*) FROM audit_log WHERE action = 'project.declare.rejected'`).Scan(&audits); err != nil || audits != 1 {
		t.Fatalf("declare.rejected audit rows = %d (%v), want 1", audits, err)
	}
	var alarms int
	if err := d.Read.QueryRowContext(t.Context(),
		`SELECT COUNT(*) FROM event_outbox WHERE event_type = 'projects.apply_rejected'`).Scan(&alarms); err != nil || alarms != 1 {
		t.Fatalf("projects.apply_rejected alarms = %d (%v), want 1", alarms, err)
	}
	var projects int
	if err := d.Read.QueryRowContext(t.Context(),
		`SELECT COUNT(*) FROM projects WHERE id IN ('valid-first', 'checkout')`).Scan(&projects); err != nil || projects != 0 {
		t.Fatalf("the refused application persisted rows (%d, %v) — M5b: the valid first entry was created", projects, err)
	}
}

// serveDeclaredHelperEnv, set to 1, tells
// TestServeBootAppliesDeclaredBeforeServing that this process is its
// helper (the classic re-exec: the test binary runs itself —
// TestServeStopHelper's shape).
const serveDeclaredHelperEnv = "TESTORAMA_SERVE_DECLARED_HELPER"

// TestServeBootAppliesDeclaredBeforeServing pins P1's process half
// (design §8): a file whose declarations APPLY boots through the real
// env names, and the application precedes the listener — the log's
// `projects.yaml applied` line lands BEFORE the serving-on banner, so
// the declared rows sit in the database before the first request can
// arrive. Red under M1a (the application moved after the bind and the
// banner: the order flips). The space the file names is seeded into the
// database by the parent before the helper boots (A5: the space is
// created first); the helper serves until the parent's SIGTERM and its
// graceful exit is the pass.
func TestServeBootAppliesDeclaredBeforeServing(t *testing.T) {
	if os.Getenv(serveDeclaredHelperEnv) == "1" {
		if err := Serve(nil); err != nil {
			fmt.Fprintf(os.Stderr, "declared helper: %v\n", err)
			os.Exit(1)
		}
		return
	}
	boot := t.TempDir()
	cfgDir := filepath.Join(boot, "config")
	if err := os.MkdirAll(cfgDir, 0o750); err != nil {
		t.Fatal(err)
	}
	// The space id is minted (the secrets scan's ruling: no key-shaped
	// fixture literal); the file names the space by id and the seed's
	// slug.
	paySpace := model.NewID(model.PrefixSpace)
	declaredYAML := "projects:\n" +
		"  - id: platform-cli\n    name: Platform CLI\n" +
		"  - id: checkout\n    name: Checkout\n    description: The checkout flows\n    space: payments\n" +
		"  - id: pay-api\n    name: Pay API\n    space: " + paySpace + "\n"
	if err := os.WriteFile(filepath.Join(cfgDir, "projects.yaml"), []byte(declaredYAML), 0o600); err != nil {
		t.Fatal(err)
	}
	seed, err := db.Open(t.Context(), "sqlite://"+filepath.Join(boot, "testorama.db"))
	if err != nil {
		t.Fatal(err)
	}
	if err := seed.Migrate(t.Context()); err != nil {
		_ = seed.Close()
		t.Fatalf("seed migrate: %v", err)
	}
	if _, err := seed.Write.ExecContext(t.Context(), seed.Rebind(
		`INSERT INTO spaces (id, org_id, slug, name, description, position, created_at)
		 VALUES (?, ?, 'payments', 'payments', '', 0, ?)`),
		paySpace, model.DefaultOrgID, time.Now().UnixMilli()); err != nil {
		_ = seed.Close()
		t.Fatalf("seed the payments space: %v", err)
	}
	if err := seed.Close(); err != nil {
		t.Fatal(err)
	}

	self, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}
	env := append(os.Environ(), serveDeclaredHelperEnv+"=1", "TESTORAMA_RECONCILE_INTERVAL=0")
	for k, v := range serveStopBoot(boot) {
		env = append(env, k+"="+v)
	}
	cmd := exec.Command(self, "-test.run=^TestServeBootAppliesDeclaredBeforeServing$", "-test.timeout=2m") //nolint:gosec // G204: the test binary re-executes itself with this test's own constant argv (serve_stop_test.go's shape)
	cmd.Env = env
	stderr := newServeStopLog()
	var stdout bytes.Buffer
	cmd.Stderr, cmd.Stdout = stderr, &stdout
	if err := cmd.Start(); err != nil {
		t.Fatalf("start the helper: %v", err)
	}
	exited := make(chan error, 1)
	done := make(chan struct{})
	go func() { exited <- cmd.Wait(); close(done) }()
	t.Cleanup(func() {
		select {
		case <-done:
		default:
			_ = cmd.Process.Kill()
			<-done
		}
	})
	select {
	case <-stderr.serving:
	case <-done:
		t.Fatalf("the helper exited before serving on; stderr:\n%s\nstdout:\n%s", stderr.String(), stdout.String())
	case <-time.After(120 * time.Second):
		t.Fatalf("the helper never reported serving on; stderr:\n%s\nstdout:\n%s", stderr.String(), stdout.String())
	}
	if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatalf("SIGTERM the helper: %v", err)
	}
	select {
	case werr := <-exited:
		if werr != nil {
			t.Fatalf("the helper exited %v, want 0; stderr:\n%s", werr, stderr.String())
		}
	case <-time.After(45 * time.Second):
		t.Fatalf("the helper did not exit after SIGTERM; stderr:\n%s", stderr.String())
	}

	// THE ORDER (M1a): the application logged before the banner.
	applied, serving := stderr.index("projects.yaml applied"), stderr.index("serving on")
	if applied < 0 || serving < 0 {
		t.Fatalf("the log misses the applied line (%d) or the banner (%d); stderr:\n%s", applied, serving, stderr.String())
	}
	if applied > serving {
		t.Fatalf("projects.yaml applied (log line %d) logged AFTER serving on (log line %d) — M1a: the application ran after the bind; stderr:\n%s", applied, serving, stderr.String())
	}

	// THE ROWS: the three declarations sit in the database with their
	// fields (the listing's surface half rides the standing pins in
	// internal/server; this pin is the process's).
	d, err := db.Open(t.Context(), "sqlite://"+filepath.Join(boot, "testorama.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = d.Close() }()
	type wantRow struct {
		id, name, desc string
		space          any
	}
	for _, w := range []wantRow{
		{id: "platform-cli", name: "Platform CLI"},
		{id: "checkout", name: "Checkout", desc: "The checkout flows", space: paySpace},
		{id: "pay-api", name: "Pay API", space: paySpace},
	} {
		var name, desc string
		var sp any
		if err := d.Read.QueryRowContext(t.Context(), d.Rebind(
			`SELECT name, description, space_id FROM projects WHERE id = ?`), w.id).Scan(&name, &desc, &sp); err != nil {
			t.Fatalf("read %s: %v (the boot did not apply before serving)", w.id, err)
		}
		if name != w.name || desc != w.desc || sp != w.space {
			t.Fatalf("row %s = %q %q %v, want %q %q %v", w.id, name, desc, sp, w.name, w.desc, w.space)
		}
	}
}

// TestServeBootRefusesOnDeclaredRepoRefusal pins P6's boot half
// (add-projects-config-repo-key design §4): a file whose LAST entry
// carries the git remote form fails the boot's LOAD — the unknown key's
// own road. Serve exits non-zero naming the file, the line, the entry
// and the law's own message (the same sentence the form shows), the
// port never answers (a reserved port, dialled after the exit), and the
// first, VALID entry is uncreated: nothing is applied, the application
// never saw the file. Red under M6a (the boot continues: Serve returns
// nil or the port answers) and under a refusal that drops the law's
// words for another kind's.
func TestServeBootRefusesOnDeclaredRepoRefusal(t *testing.T) {
	// A reserved port for the "never answers" dial: taken, read, released
	// — the boot must never bind it.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("reserve a port: %v", err)
	}
	addr := ln.Addr().String()
	if err := ln.Close(); err != nil {
		t.Fatal(err)
	}
	dbPath := declaredBootEnv(t, "projects:\n  - id: valid-first\n    name: Valid First\n  - id: checkout\n    name: Checkout\n    repo:\n      url: git@host:team/checkout.git\n      provider: gitlab\n")
	t.Setenv("TESTORAMA_ADDR", addr)

	done := make(chan error, 1)
	go func() { done <- Serve(nil) }()
	select {
	case err := <-done:
		if err == nil {
			t.Fatalf("Serve served with a refused repository address (M6a: the boot continues); the port %s would answer", addr)
		}
		for _, sub := range []string{
			"projects.yaml",
			`line 7: projects[2] (id "checkout"): repo: The repository address must be a full web address starting with http:// or https://. Paste the address the repository opens at in a browser, not the git remote.`,
		} {
			if !strings.Contains(err.Error(), sub) {
				t.Fatalf("Serve returned %q, want the refusal naming %q", err.Error(), sub)
			}
		}
	case <-time.After(90 * time.Second):
		t.Fatal("Serve hung on a refused repository address — the boot did not fail closed")
	}
	// The port never answers.
	if conn, derr := net.DialTimeout("tcp", addr, 2*time.Second); derr == nil {
		_ = conn.Close()
		t.Fatalf("the port %s answers after a refused load (M6a: the boot bound its listener)", addr)
	}

	// Nothing is applied: the first, valid entry is uncreated. The load
	// refuses BEFORE the boot opens the database (serve.go: the manager
	// precedes db.Open), so the database carries no schema at all — or,
	// should the order ever move, no declared row.
	d, err := db.Open(t.Context(), "sqlite://"+dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = d.Close() }()
	var tables int
	if err := d.Read.QueryRowContext(t.Context(),
		`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'projects'`).Scan(&tables); err != nil {
		t.Fatal(err)
	}
	if tables == 0 {
		return
	}
	var projects int
	if err := d.Read.QueryRowContext(t.Context(),
		`SELECT COUNT(*) FROM projects WHERE id IN ('valid-first', 'checkout')`).Scan(&projects); err != nil || projects != 0 {
		t.Fatalf("the refused load left %d declared row(s) (%v), want 0 — the application never sees a refused file", projects, err)
	}
}
