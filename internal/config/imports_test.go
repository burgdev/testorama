// Imports config tests (openspec add-remote-import D3): the [imports]
// TOML section (caps, allow_private_hosts, validation, the credential
// secret refusal), imports.yaml in the config dir (credentials, hot
// allow-private overlay), and the WithDefaults normalization hand-built
// configs rely on.
package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestImportsSectionApplies(t *testing.T) {
	useConfigFile(t, writeConfigFile(t, "testorama.toml", `
[imports]
allow_private_hosts = true
max_attachment_mb = 8
max_file_mb = 16
max_total_mb = 128
max_files = 500
request_timeout = "45s"
`))
	c, err := FromEnv()
	if err != nil {
		t.Fatalf("FromEnv: %v", err)
	}
	i := c.Imports
	if !i.AllowPrivateHosts || i.MaxAttachmentBytes != 8<<20 || i.MaxFileBytes != 16<<20 ||
		i.MaxTotalBytes != 128<<20 || i.MaxFiles != 500 || i.RequestTimeout != 45*time.Second {
		t.Fatalf("imports = %+v", i)
	}
}

func TestImportsSectionValidation(t *testing.T) {
	for _, tc := range []struct{ file, want string }{
		{"[imports]\nmax_file_mb = 0\n", "imports.max_file_mb must be a positive integer"},
		{"[imports]\nmax_files = -1\n", "imports.max_files must be a positive integer"},
		{"[imports]\nmax_attachment_mb = -2\n", "max_attachment_mb must be a non-negative integer"},
		{"[imports]\nrequest_timeout = \"nope\"\n", "imports.request_timeout must be a Go duration"},
		{"[imports]\nrequest_timeout = \"0s\"\n", "imports.request_timeout must be positive"},
	} {
		path := writeConfigFile(t, "testorama.toml", tc.file)
		if _, err := loadConfigFile(path); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%q: err = %v, want %q", tc.file, err, tc.want)
		}
	}
}

// TestImportsCredentialsRefusedInFile: credential-shaped keys are pointed
// at imports.yaml — the tracker-style refusal (secrets never live in a
// committed file).
func TestImportsCredentialsRefusedInFile(t *testing.T) {
	for _, file := range []string{
		"[imports.credentials]\nci = \"x\"\n",
		"[imports]\ncredential = \"x\"\n",
	} {
		path := writeConfigFile(t, "testorama.toml", file)
		_, err := loadConfigFile(path)
		if err == nil {
			t.Errorf("%q accepted, want credential refusal", file)
			continue
		}
		for _, want := range []string{"secret", "imports.yaml"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("%q: error %q missing %q", file, err, want)
			}
		}
	}
}

// TestImportsDefaultsNormalize: a hand-built (zero-value) config resolves
// to the safe baseline — private hosts denied, importfmt's caps.
func TestImportsDefaultsNormalize(t *testing.T) {
	var zero Imports
	d := zero.WithDefaults()
	def := DefaultImports()
	if d != def {
		t.Fatalf("zero-value normalization = %+v, want %+v", d, def)
	}
	if d.AllowPrivateHosts {
		t.Fatal("private hosts must be denied by default")
	}
	lowered := Imports{MaxFileBytes: 1 << 20}.WithDefaults()
	if lowered.MaxFileBytes != 1<<20 || lowered.MaxAttachmentBytes != 0 {
		t.Fatalf("explicit overrides clobbered: %+v", lowered)
	}
}

// TestLoadDirImports: the typed imports.yaml load + validation.
func TestLoadDirImports(t *testing.T) {
	dir := t.TempDir()
	writeT(t, dir+"/imports.yaml", `
allow_private_hosts: true
credentials:
  ci-artifacts:
    bearer: ghp_token
  internal:
    headers:
      X-Custom-Auth: s3cret
`)
	dc, err := LoadDir(dir)
	if err != nil {
		t.Fatalf("LoadDir: %v", err)
	}
	if dc.Imports == nil || dc.Imports.AllowPrivateHosts == nil || !*dc.Imports.AllowPrivateHosts {
		t.Fatalf("allow_private_hosts not applied: %+v", dc.Imports)
	}
	if len(dc.Imports.Credentials) != 2 {
		t.Fatalf("credentials = %+v", dc.Imports.Credentials)
	}
	if dc.Imports.Credentials["ci-artifacts"].Bearer != "ghp_token" ||
		dc.Imports.Credentials["internal"].Headers["X-Custom-Auth"] != "s3cret" {
		t.Fatalf("credential values = %+v", dc.Imports.Credentials)
	}
}

// TestLoadDirImportsInvalid pins the validation contract: slug names,
// bearer XOR headers, no empty/duplicate/invalid headers.
func TestLoadDirImportsInvalid(t *testing.T) {
	for name, body := range map[string]string{
		"bad-name":       "credentials:\n  Bad_Name:\n    bearer: x\n",
		"both-shapes":    "credentials:\n  ci:\n    bearer: x\n    headers:\n      A: b\n",
		"empty-cred":     "credentials:\n  ci: {}\n",
		"empty-value":    "credentials:\n  ci:\n    headers:\n      A: \"\"\n",
		"dup-header":     "credentials:\n  ci:\n    headers:\n      A: b\n      a: c\n",
		"invalid-header": "credentials:\n  ci:\n    headers:\n      A B: c\n",
		"unknown-key":    "nope: true\n",
	} {
		dir := t.TempDir()
		writeT(t, dir+"/imports.yaml", body)
		if _, err := LoadDir(dir); err == nil {
			t.Errorf("%s: accepted %q", name, body)
		}
	}
}

// TestImportsDirOverlay: imports.yaml's allow_private_hosts overlays the
// file layer through the manager chain (hot-reload lane).
func TestImportsDirOverlay(t *testing.T) {
	useConfigFile(t, writeConfigFile(t, "testorama.toml", "[imports]\nallow_private_hosts = false\n"))
	dir := t.TempDir()
	writeT(t, dir+"/imports.yaml", "allow_private_hosts: true\ncredentials:\n  ci:\n    bearer: x\n")
	env, err := FromEnv()
	if err != nil {
		t.Fatalf("FromEnv: %v", err)
	}
	mgr, err := NewManager(env, dir, nil)
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	snap := mgr.Current()
	if !snap.Eff.Imports.AllowPrivateHosts {
		t.Fatal("dir overlay not applied")
	}
	if snap.Sources["imports.allow_private_hosts"] != "dir" {
		t.Fatalf("source = %q, want dir", snap.Sources["imports.allow_private_hosts"])
	}
}

func writeT(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}
