package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestExportExcludesSecrets pins the suite-wide rule: secrets never appear
// in exports (admin token, key pepper); secret-typed settings never ride
// along either (they are settings rows, not config-dir content).
func TestExportExcludesSecrets(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"testorama.yaml": "db: sqlite://x.db\nauth:\n  mode: keys\n  admin_token: tor_hushhush\n  key_pepper: pepper-upper\nlimits:\n  max_body_mb: 8\n",
	})
	t.Setenv("TESTORAMA_DB", "")
	t.Setenv("TESTORAMA_AUTH", "")
	t.Setenv("TESTORAMA_ADMIN_TOKEN", "")
	env, _ := FromEnv()
	m, err := NewManager(env, dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	out := string(ExportYAML(m.Current(), false))
	for _, secret := range []string{"tor_hushhush", "pepper-upper"} {
		if strings.Contains(out, secret) {
			t.Fatalf("export leaked secret %q:\n%s", secret, out)
		}
	}
	// structure + boot markers survive
	for _, want := range []string{"# boot", "auth:", "admin_token: \"\"", "key_pepper: \"\"", "max_body_mb: 8", "mode: keys"} {
		if !strings.Contains(out, want) {
			t.Fatalf("export missing %q:\n%s", want, out)
		}
	}
}

func TestExportMarksDBOverridesWhenEffective(t *testing.T) {
	t.Setenv("TESTORAMA_MAX_BODY", "")
	env, _ := FromEnv()
	s := NewSettings(settingsDB(t), nil)
	if _, err := s.Set(t.Context(), "config.limits.max_body_mb", "3", false, "admin", ""); err != nil {
		t.Fatal(err)
	}
	m, err := NewManager(env, "", s)
	if err != nil {
		t.Fatal(err)
	}
	plain := string(ExportYAML(m.Current(), false))
	if strings.Contains(plain, "overridden:db") {
		t.Fatalf("source export must not carry DB overrides:\n%s", plain)
	}
	eff := string(ExportYAML(m.Current(), true))
	if !strings.Contains(eff, "overridden:db limits.max_body_mb") {
		t.Fatalf("--effective must mark DB overrides:\n%s", eff)
	}
	if !strings.Contains(eff, "max_body_mb: 3") {
		t.Fatalf("effective value missing:\n%s", eff)
	}
}

// TestImportFile pins the import contract: validate, refuse secrets,
// report a diff, merge into the dir (0600), unknown keys ignored.
func TestImportFile(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"testorama.yaml": "limits:\n  max_body_mb: 20\n",
	})
	t.Setenv("TESTORAMA_MAX_BODY", "")
	env, _ := FromEnv()
	m, _ := NewManager(env, dir, nil)

	// secrets refused
	if _, err := ImportFile(dir, []byte("auth:\n  admin_token: tor_nope\n"), m.Current()); err == nil {
		t.Fatal("import accepted a secret")
	}
	// invalid yaml refused
	if _, err := ImportFile(dir, []byte("limits: [not, an, object"), m.Current()); err == nil {
		t.Fatal("import accepted invalid yaml")
	}
	// valid import: diff reported + file merged
	diff, err := ImportFile(dir, []byte("limits:\n  max_body_mb: 4\n"), m.Current())
	if err != nil {
		t.Fatal(err)
	}
	if len(diff) == 0 || !strings.Contains(diff[0], "limits.max_body_mb") {
		t.Fatalf("diff = %v", diff)
	}
	merged, err := os.ReadFile(filepath.Join(dir, "testorama.yaml")) //nolint:gosec // G304: the test's own temp dir joined with the constant testorama.yaml (fix-lint-gosec, R-LG-4)
	if err != nil || !strings.Contains(string(merged), "max_body_mb: 4") {
		t.Fatalf("merge failed: %v %q", err, merged)
	}
	if info, _ := os.Stat(filepath.Join(dir, "testorama.yaml")); info.Mode().Perm()&0o077 != 0 {
		t.Fatal("imported file must be 0600 (dir may hold tokens)")
	}
}

// TestExportEnvCommentsRedactedDSN: a credentialed DSN renders as a
// COMMENT so sourcing the file cannot poison TESTORAMA_DB with a
// REDACTED url; the header names the vars that need re-providing.
func TestExportEnvCommentsRedactedDSN(t *testing.T) {
	c := &Config{ //nolint:gosec // G101: the redaction test's fixture: a DSN or URL with a password (a secret key), which the export and the redactor must mask; never deployed (fix-lint-gosec, R-LG-9)
		DBURL:      "postgres://testorama:supersecretpw@db.internal:5432/testorama",
		StorageURL: "fs://./data",
	}
	env := string(ExportEnv(c))
	if strings.Contains(env, "supersecretpw") {
		t.Fatalf("credential leaked into env export:\n%s", env)
	}
	if !strings.Contains(env, "# export TESTORAMA_DB='postgres://testorama:REDACTED@db.internal:5432/testorama'") {
		t.Fatalf("redacted DSN must stay visible as a comment:\n%s", env)
	}
	for _, ln := range strings.Split(env, "\n") {
		if strings.HasPrefix(ln, "export TESTORAMA_DB=") {
			t.Fatalf("redacted DSN exported live — sourcing would poison env:\n%s", env)
		}
	}
	// non-credentialed values export live, header names TESTORAMA_DB
	if !strings.Contains(env, "export TESTORAMA_STORAGE='fs://./data'") {
		t.Fatalf("cred-less storage must export live:\n%s", env)
	}
	if !strings.Contains(env, "TESTORAMA_DB") || !strings.Contains(env, "REDACTED") {
		t.Fatalf("header must explain the TESTORAMA_DB redaction:\n%s", env)
	}
}

// TestExportTOMLHeaderNotesRedaction: the TOML header names
// TESTORAMA_DB so an operator restoring from the export knows why the
// DSN prints REDACTED.
func TestExportTOMLHeaderNotesRedaction(t *testing.T) {
	out := string(ExportTOML(&Config{DBURL: "postgres://u:hush@h:5432/x"})) //nolint:gosec // G101: the redaction test's fixture: a DSN or URL with a password (a secret key), which the export and the redactor must mask; never deployed (fix-lint-gosec, R-LG-9)
	if !strings.Contains(out, "TESTORAMA_DB") || !strings.Contains(out, "REDACTED") {
		t.Fatalf("TOML header must name the TESTORAMA_DB redaction:\n%s", out)
	}
	if strings.Contains(out, "hush") {
		t.Fatalf("credential leaked into TOML export:\n%s", out)
	}
}

// TestExportRedactsBaseURL: base_url can carry basic-auth credentials
// (https://user:pass@host) — every format redacts them.
func TestExportRedactsBaseURL(t *testing.T) {
	c := &Config{BaseURL: "https://user:pass@testorama.example"} //nolint:gosec // G101: the redaction test's fixture: a DSN or URL with a password (a secret key), which the export and the redactor must mask; never deployed (fix-lint-gosec, R-LG-9)
	formats := map[string]string{
		"yaml": string(ExportYAML(&Snapshot{Eff: c, Sources: map[string]string{}}, false)),
		"toml": string(ExportTOML(c)),
		"json": string(ExportJSON(c)),
		"env":  string(ExportEnv(c)),
	}
	for name, out := range formats {
		if strings.Contains(out, ":pass@") {
			t.Fatalf("%s export leaked base_url credentials:\n%s", name, out)
		}
		if !strings.Contains(out, "REDACTED") {
			t.Fatalf("%s export missing base_url redaction:\n%s", name, out)
		}
	}
}

func TestDiffSummary(t *testing.T) {
	a := &Snapshot{Eff: &Config{AuthMode: "keys", Limits: Limits{MaxBodyBytes: 5 << 20}}}
	b := &Snapshot{Eff: &Config{AuthMode: "none", Limits: Limits{MaxBodyBytes: 9 << 20}}}
	d := DiffSummary(a, b)
	if len(d) != 2 {
		t.Fatalf("diff = %v", d)
	}
	if !strings.Contains(d[0], "auth.mode: keys → none") || !strings.Contains(d[1], "limits.max_body_mb: 5 → 9") {
		t.Fatalf("diff entries = %v", d)
	}
}
