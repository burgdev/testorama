package cfgfile

// client_test.go — the [cli] section (add-config-ux + add-run-autodiscovery):
// parsing through LoadClientSettings, strict validation (slug project,
// http(s) api_url, no empty values, unknown keys suggest), and the
// settings-only file that a repo would commit.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// withClientConfigFile writes content to a temp config file and pins it as
// the explicit config for the test's duration.
func withClientConfigFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "testorama.toml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	SetExplicitConfigFile(path)
	t.Cleanup(func() { SetExplicitConfigFile("") })
	return path
}

func TestLoadClientSettingsParsesCLISection(t *testing.T) {
	path := withClientConfigFile(t, `
[server]
addr = "127.0.0.1:8080"

[cli]
project = "acme"
api_url = "http://testorama:8080"
discovery_root = "build"
env_file = ".testo.env"
`)
	cs, err := LoadClientSettings()
	if err != nil {
		t.Fatal(err)
	}
	if cs.Project != "acme" || cs.APIURL != "http://testorama:8080" ||
		cs.DiscoveryRoot != "build" || cs.EnvFile != ".testo.env" {
		t.Fatalf("settings not parsed: %+v", cs)
	}
	if cs.Source != path {
		t.Fatalf("source = %q, want %q", cs.Source, path)
	}
	if !cs.HasAny() {
		t.Fatal("HasAny must be true with every knob set")
	}
}

func TestLoadClientSettingsNoFileIsEmpty(t *testing.T) {
	// No file anywhere (explicit cleared, scratch cwd, /etc stub hidden).
	oldWD, _ := os.Getwd()
	t.Cleanup(func() { _ = os.Chdir(oldWD) })
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	oldSystem := systemConfigFile
	systemConfigFile = filepath.Join(t.TempDir(), "missing.toml")
	t.Cleanup(func() { systemConfigFile = oldSystem })
	SetExplicitConfigFile("")
	t.Cleanup(func() { SetExplicitConfigFile("") })

	cs, err := LoadClientSettings()
	if err != nil {
		t.Fatal(err)
	}
	if cs.HasAny() || cs.Source != "" {
		t.Fatalf("no file must yield empty settings, got %+v", cs)
	}
}

func TestLoadClientSettingsServerOnlyFile(t *testing.T) {
	// A committed server config without [cli]: valid, everything empty.
	withClientConfigFile(t, "[server]\naddr = \"127.0.0.1:8080\"\n")
	cs, err := LoadClientSettings()
	if err != nil {
		t.Fatal(err)
	}
	if cs.HasAny() {
		t.Fatalf("no [cli] section must yield empty settings, got %+v", cs)
	}
}

func TestLoadClientSettingsValidation(t *testing.T) {
	cases := []struct {
		name, content, want string
	}{
		{"project not a slug", "[cli]\nproject = \"Acme!\"\n", "cli.project must be a project id slug"},
		{"api_url not http", "[cli]\napi_url = \"ftp://x\"\n", "cli.api_url must be an http(s) URL"},
		{"api_url no host", "[cli]\napi_url = \"http://\"\n", "cli.api_url must be an http(s) URL"},
		{"empty project", "[cli]\nproject = \"\"\n", "cli.project must not be empty"},
		{"empty env_file", "[cli]\nenv_file = \"\"\n", "cli.env_file must not be empty"},
		{"unknown key", "[cli]\nprojects = \"x\"\n", "unknown key"},
		{"secret-shaped key", "[cli]\napi_key = \"x\"\n", "secret"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			withClientConfigFile(t, tc.content)
			_, err := LoadClientSettings()
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("want error containing %q, got %v", tc.want, err)
			}
		})
	}
}

// TestLoadClientSettingsFromDotfile: the dotfile spelling feeds the client
// reader exactly like the canonical name.
func TestLoadClientSettingsFromDotfile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".testorama.toml")
	if err := os.WriteFile(path, []byte("[cli]\nproject = \"dotfile-proj\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	SetExplicitConfigFile(path)
	t.Cleanup(func() { SetExplicitConfigFile("") })
	cs, err := LoadClientSettings()
	if err != nil {
		t.Fatal(err)
	}
	if cs.Project != "dotfile-proj" {
		t.Fatalf("dotfile [cli] not read: %+v", cs)
	}
}
