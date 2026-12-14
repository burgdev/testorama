package full

// init_test.go — `testo init` (add-config-ux): the no-clobber refusal
// (named-file error), --force, --print purity, and the ROUND-TRIP: the
// generated starter file parses through the real loader and boots the
// loader's own defaults (the generator cannot drift).

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/config"
)

// parseStarter runs the real loader (FromEnv) over the starter file in dir
// with every TESTORAMA_* knob the file carries cleared, so the result is
// exactly defaults + file.
func parseStarter(t *testing.T, dir string) *config.Config {
	t.Helper()
	for _, k := range []string{
		"TESTORAMA_ADDR", "TESTORAMA_DB", "TESTORAMA_STORAGE", "TESTORAMA_AUTH",
		"TESTORAMA_BASE_URL", "TESTORAMA_ROLES", "TESTORAMA_API_VERSION",
	} {
		t.Setenv(k, "")
	}
	oldWD, _ := os.Getwd()
	t.Cleanup(func() { _ = os.Chdir(oldWD) })
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.FromEnv()
	if err != nil {
		t.Fatalf("starter config must parse: %v", err)
	}
	return cfg
}

// TestInitRoundTripDefaults: init → the loader parses the file → every
// ACTIVE value equals the default struct the generator rendered from.
func TestInitRoundTripDefaults(t *testing.T) {
	dir := t.TempDir()
	oldWD, _ := os.Getwd()
	t.Cleanup(func() { _ = os.Chdir(oldWD) })
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	if err := Init([]string{}); err != nil {
		t.Fatalf("init: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "testorama.toml")); err != nil {
		t.Fatalf("init must write testorama.toml in cwd: %v", err)
	}
	cfg := parseStarter(t, dir)
	want := config.Defaults()
	if cfg.Addr != want.Addr || cfg.DBURL != want.DBURL ||
		cfg.StorageURL != want.StorageURL || cfg.AuthMode != want.AuthMode {
		t.Fatalf("starter active values drifted from defaults:\n got addr=%q db=%q storage=%q auth=%q\nwant addr=%q db=%q storage=%q auth=%q",
			cfg.Addr, cfg.DBURL, cfg.StorageURL, cfg.AuthMode,
			want.Addr, want.DBURL, want.StorageURL, want.AuthMode)
	}
	if cfg.ConfigOrigin != config.FileOriginCWD || cfg.ConfigFile != filepath.Join(dir, "testorama.toml") {
		t.Fatalf("starter must load from cwd: %q %q", cfg.ConfigFile, cfg.ConfigOrigin)
	}
	// The [cli] section ships commented: no settings side effects.
	if cfg.FileWarnings != nil {
		t.Fatalf("starter must not warn: %v", cfg.FileWarnings)
	}
}

// TestInitStarterCarriesSections: the comments document every section
// (the editor-facing cheat sheet) — including [cli] with its four keys.
func TestInitStarterCarriesSections(t *testing.T) {
	content := starterConfig()
	for _, frag := range []string{
		"[server]", "[server.tls]", "[db]", "[storage]", "[ingest]", "[auth]",
		"[observability]", "[jobs]", "[limits]", "[cli]",
		"#project =", "#api_url =", "#discovery_root =", "#env_file =",
		"docs/self-hosting/configuration/",
	} {
		if !strings.Contains(content, frag) {
			t.Errorf("starter config must document %q", frag)
		}
	}
}

func TestInitRefusesExisting(t *testing.T) {
	dir := t.TempDir()
	oldWD, _ := os.Getwd()
	t.Cleanup(func() { _ = os.Chdir(oldWD) })
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}

	// Existing canonical config: refusal names the file.
	existing := filepath.Join(dir, "testorama.toml")
	if err := os.WriteFile(existing, []byte("[server]\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	err := Init([]string{})
	if err == nil || !strings.Contains(err.Error(), "testorama.toml") || !strings.Contains(err.Error(), "--force") {
		t.Fatalf("refusal must name the file and --force, got %v", err)
	}
	// --force overwrites.
	if err := Init([]string{"--force"}); err != nil {
		t.Fatalf("--force: %v", err)
	}
	if b, _ := os.ReadFile(existing); !strings.Contains(string(b), "[server]") { //nolint:gosec // G304: the test's own file: the starter config Init wrote into the test's scratch cwd (fix-lint-gosec, R-LG-4)
		t.Fatal("--force must replace the file with the starter")
	}

	// Existing dotfile: refusal names it too.
	if err := os.Remove(existing); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".testorama.toml"), []byte("[server]\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	err = Init([]string{})
	if err == nil || !strings.Contains(err.Error(), ".testorama.toml") {
		t.Fatalf("refusal must name the dotfile, got %v", err)
	}
}

func TestInitPrintIsPure(t *testing.T) {
	dir := t.TempDir()
	oldWD, _ := os.Getwd()
	t.Cleanup(func() { _ = os.Chdir(oldWD) })
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	// --print writes NOTHING to the working directory (and stdout carries
	// only the file bytes; the banner belongs to the file-writing path).
	stdout := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	runErr := Init([]string{"--print"})
	os.Stdout = stdout
	_ = w.Close()
	buf := make([]byte, 1<<16)
	n, _ := r.Read(buf)
	if runErr != nil {
		t.Fatalf("--print: %v", runErr)
	}
	out := string(buf[:n])
	if !strings.Contains(out, "[server]") || strings.Contains(out, "next:") {
		t.Fatal("--print stdout must be the file bytes only (no banner)")
	}
	if _, err := os.Stat(filepath.Join(dir, "testorama.toml")); err == nil {
		t.Fatal("--print must not write a file")
	}
}
