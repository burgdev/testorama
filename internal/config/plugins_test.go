package config

// plugins_test.go — plugins.yaml contract (add-plugin-system, slice 1):
// strict validation, defaults, per-plugin overrides, and the file→typed
// round-trip (what `config export` guarantees for every typed surface).

import (
	"reflect"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/plugin"
	"go.yaml.in/yaml/v3"
)

const validPluginsYAML = `
dir: /var/lib/testorama/plugins
defaults:
  timeout: 8s
  fail: fail-closed
plugins:
  - id: testorama.hello
    args: ["--verbose"]
    env: {FLAG: "on"}
    timeout: 2s
    fail: fail-open
  - id: testorama.strict
    enabled: false
    digest: sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855
`

// TestLoadDirPlugins pins the typed load: defaults applied, overrides
// honored, entries resolvable by id.
func TestLoadDirPlugins(t *testing.T) {
	dc, err := LoadDir(writeTree(t, map[string]string{"plugins.yaml": validPluginsYAML}))
	if err != nil {
		t.Fatalf("LoadDir: %v", err)
	}
	ps := dc.Plugins
	if ps == nil {
		t.Fatal("dc.Plugins = nil")
	}
	if !ps.Enabled || ps.Dir != "/var/lib/testorama/plugins" {
		t.Fatalf("toplevel: %+v", ps)
	}
	if ps.DefaultTimeout != 8*time.Second || ps.DefaultFail != plugin.FailClosed {
		t.Fatalf("defaults: %+v", ps)
	}
	hello, ok := ps.PluginByID("testorama.hello")
	if !ok || !hello.Enabled || hello.Timeout != 2*time.Second || hello.Fail != plugin.FailOpen {
		t.Fatalf("hello entry: %+v", hello)
	}
	if len(hello.Args) != 1 || hello.Args[0] != "--verbose" || hello.Env["FLAG"] != "on" {
		t.Fatalf("hello args/env: %+v", hello)
	}
	strict, ok := ps.PluginByID("testorama.strict")
	if !ok || strict.Enabled || strict.Digest != "sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855" {
		t.Fatalf("strict entry: %+v", strict)
	}
}

// TestLoadDirPluginsDefaults: a minimal file gets the documented defaults.
func TestLoadDirPluginsDefaults(t *testing.T) {
	dc, err := LoadDir(writeTree(t, map[string]string{"plugins.yaml": "dir: /plugins\n"}))
	if err != nil {
		t.Fatalf("LoadDir: %v", err)
	}
	ps := dc.Plugins
	if !ps.Enabled || ps.DefaultTimeout != 5*time.Second || ps.DefaultFail != plugin.FailOpen {
		t.Fatalf("defaults not applied: %+v", ps)
	}
}

// TestLoadDirPluginsInvalid: every malformed shape is a loud,
// plugins.yaml-named load error (last-good retention on reload).
func TestLoadDirPluginsInvalid(t *testing.T) {
	cases := map[string]string{ //nolint:gosec // G101: a fixture: a plugin env named SECRET_TOKEN, a secret-shaped name the loader must refuse; never a value (fix-lint-gosec, R-LG-9)
		"unknown key":         "dir: /p\nnot_a_key: 1\n",
		"missing dir":         "enabled: true\n",
		"relative dir":        "dir: plugins\n",
		"bad default timeout": "dir: /p\ndefaults:\n  timeout: soon\n",
		"bad default fail":    "dir: /p\ndefaults:\n  fail: open-wide\n",
		"entry without id":    "dir: /p\nplugins:\n  - enabled: true\n",
		"duplicate id":        "dir: /p\nplugins:\n  - {id: a}\n  - {id: a}\n",
		"secret env name":     "dir: /p\nplugins:\n  - id: a\n    env: {SECRET_TOKEN: x}\n",
		"bad env name":        "dir: /p\nplugins:\n  - id: a\n    env: {\"1BAD\": x}\n",
		"empty env value":     "dir: /p\nplugins:\n  - id: a\n    env: {FLAG: \"\"}\n",
		"bad entry timeout":   "dir: /p\nplugins:\n  - id: a\n    timeout: -1s\n",
		"bad entry fail":      "dir: /p\nplugins:\n  - id: a\n    fail: maybe\n",
		"bad digest":          "dir: /p\nplugins:\n  - id: a\n    digest: md5:abc\n",
		"empty arg":           "dir: /p\nplugins:\n  - id: a\n    args: [\"\"]\n",
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := LoadDir(writeTree(t, map[string]string{"plugins.yaml": body})); err == nil {
				t.Fatal("invalid plugins.yaml accepted")
			}
		})
	}
}

// TestPluginsYAMLRoundTrip pins the export contract: a resolved file
// re-serializes through the raw shape and re-loads to identical settings.
func TestPluginsYAMLRoundTrip(t *testing.T) {
	dir := writeTree(t, map[string]string{"plugins.yaml": validPluginsYAML})
	first, err := LoadDir(dir)
	if err != nil {
		t.Fatalf("LoadDir: %v", err)
	}

	// Re-marshal the raw file shape (what a future `config export` writes)
	// and load it again: same resolved settings.
	var pf pluginsFile
	raw := []byte(validPluginsYAML)
	if err := strictUnmarshal(raw, &pf, "plugins.yaml"); err != nil {
		t.Fatalf("parse: %v", err)
	}
	out, err := yaml.Marshal(pf)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	dir2 := writeTree(t, map[string]string{"plugins.yaml": string(out)})
	second, err := LoadDir(dir2)
	if err != nil {
		t.Fatalf("re-load of exported yaml: %v\n%s", err, out)
	}
	if !reflect.DeepEqual(first.Plugins, second.Plugins) {
		t.Fatalf("round-trip drift:\nfirst:  %+v\nsecond: %+v", first.Plugins, second.Plugins)
	}
}

// TestOptionsFromSettings maps resolved settings onto plugin host options
// (the adapter slice 2's server calls).
func TestOptionsFromSettings(t *testing.T) {
	dc, err := LoadDir(writeTree(t, map[string]string{"plugins.yaml": validPluginsYAML}))
	if err != nil {
		t.Fatalf("LoadDir: %v", err)
	}
	opts := OptionsFromSettings(dc.Plugins)
	if !opts.Enabled || opts.Dir != "/var/lib/testorama/plugins" ||
		opts.Timeout != 8*time.Second || opts.Fail != plugin.FailClosed {
		t.Fatalf("options: %+v", opts)
	}
	hello, ok := opts.Plugins["testorama.hello"]
	if !ok || hello.Enabled == nil || !*hello.Enabled || hello.Timeout != 2*time.Second {
		t.Fatalf("hello options: %+v", hello)
	}
	strict, ok := opts.Plugins["testorama.strict"]
	if !ok || strict.Enabled == nil || *strict.Enabled {
		t.Fatalf("strict options: %+v", strict)
	}
	if got := OptionsFromSettings(nil); got.Enabled || got.Dir != "" {
		t.Fatalf("nil settings must map to a no-op host: %+v", got)
	}
}
