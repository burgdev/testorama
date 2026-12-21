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
//
// Both red under a boot that applies-what-it-can or serves with a
// refused file (design §3's fail-closed law).

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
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
func TestServeBootRefusesOnDeclaredApplicationRefusal(t *testing.T) {
	dbPath := declaredBootEnv(t, "projects:\n  - id: checkout\n    name: Checkout\n    space: payments\n")
	// The fresh database carries no spaces: A5 refuses the application —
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
		`SELECT COUNT(*) FROM projects WHERE id = 'checkout'`).Scan(&projects); err != nil || projects != 0 {
		t.Fatalf("the refused application persisted the entry (%d rows, %v)", projects, err)
	}
}
