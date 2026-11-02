package config

// plugins.go — plugins.yaml (openspec: add-plugin-system, slice 1; spec
// 07 host config). Replaces the opaque-YAML placeholder: the plugin host
// (internal/plugin) consumes the resolved settings via OptionsFromSettings.
//
//	enabled: true
//	dir: /var/lib/testorama/plugins   # absolute; one subdirectory per plugin
//	defaults:
//	  timeout: 5s                      # per hook call
//	  fail: fail-open                  # default transform fail policy
//	plugins:
//	  - id: testorama.hello
//	    enabled: true
//	    args: ["--verbose"]
//	    env: {FLAG: "1"}                # literals only; secret-shaped names refused
//	    timeout: 2s
//	    fail: fail-closed
//	    digest: sha256:…                # entrypoint pin (supply-chain)
//
// Validation is strict (unknown keys are loud, spec 09) and load-fatal:
// a broken plugins.yaml keeps the last-good snapshot on reload.

import (
	"fmt"
	"path/filepath"
	"regexp"
	"time"

	"github.com/burgdev/testorama/internal/plugin"
)

// pluginsFile is the raw plugins.yaml document.
type pluginsFile struct {
	Enabled  *bool             `yaml:"enabled"`
	Dir      string            `yaml:"dir"`
	Defaults pluginsDefaultsF  `yaml:"defaults"`
	Plugins  []pluginEntryFile `yaml:"plugins"`
}

type pluginsDefaultsF struct {
	Timeout string `yaml:"timeout"`
	Fail    string `yaml:"fail"`
}

type pluginEntryFile struct {
	ID      string            `yaml:"id"`
	Enabled *bool             `yaml:"enabled"`
	Args    []string          `yaml:"args"`
	Env     map[string]string `yaml:"env"`
	Timeout string            `yaml:"timeout"`
	Fail    string            `yaml:"fail"`
	Digest  string            `yaml:"digest"`
}

// PluginsSettings is the resolved, validated plugins.yaml.
type PluginsSettings struct {
	Enabled        bool
	Dir            string
	DefaultTimeout time.Duration
	DefaultFail    plugin.FailPolicyName
	Plugins        []PluginEntry // file order; lookup by id via PluginByID
}

// PluginEntry is one per-plugin override, defaults applied.
type PluginEntry struct {
	ID      string
	Enabled bool
	Args    []string
	Env     map[string]string
	Timeout time.Duration         // 0 → DefaultTimeout
	Fail    plugin.FailPolicyName // "" → manifest → DefaultFail
	Digest  string
}

// PluginByID resolves a per-plugin override (ok=false: no entry).
func (ps *PluginsSettings) PluginByID(id string) (PluginEntry, bool) {
	for _, e := range ps.Plugins {
		if e.ID == id {
			return e, true
		}
	}
	return PluginEntry{}, false
}

// digestPattern is the pinned-digest shape (spec 07 supply chain).
var digestPattern = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)

// envNamePattern is a POSIX-ish environment variable name.
var envNamePattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// Default values (mirror internal/plugin; re-declared to keep validation
// independent of the runtime package's defaults).
const (
	defaultPluginTimeout = 5 * time.Second
	defaultPluginFail    = plugin.FailOpen
)

// resolvePlugins validates raw plugins.yaml and applies defaults. Errors
// name plugins.yaml and the entry (id or index).
func resolvePlugins(pf pluginsFile) (*PluginsSettings, error) {
	if pf.Dir == "" {
		return nil, fmt.Errorf("config: plugins.yaml: dir is required (the plugin root directory, absolute path)")
	}
	if !filepath.IsAbs(pf.Dir) {
		return nil, fmt.Errorf("config: plugins.yaml: dir %q must be an absolute path (the directory the host scans for plugin subdirectories)", pf.Dir)
	}
	ps := &PluginsSettings{
		Enabled:        true,
		Dir:            pf.Dir,
		DefaultTimeout: defaultPluginTimeout,
		DefaultFail:    defaultPluginFail,
	}
	if pf.Enabled != nil {
		ps.Enabled = *pf.Enabled
	}
	if pf.Defaults.Timeout != "" {
		d, err := time.ParseDuration(pf.Defaults.Timeout)
		if err != nil || d <= 0 {
			return nil, fmt.Errorf("config: plugins.yaml: defaults.timeout must be a positive duration like \"5s\"/\"2s\", got %q", pf.Defaults.Timeout)
		}
		ps.DefaultTimeout = d
	}
	if pf.Defaults.Fail != "" {
		fp := plugin.FailPolicyName(pf.Defaults.Fail)
		if !fp.Valid() {
			return nil, fmt.Errorf("config: plugins.yaml: defaults.fail must be fail-open or fail-closed, got %q", pf.Defaults.Fail)
		}
		ps.DefaultFail = fp
	}
	ids := map[string]bool{}
	for i, e := range pf.Plugins {
		where := fmt.Sprintf("plugins.yaml: plugins[%d]", i)
		if e.ID != "" {
			where = "plugins.yaml: " + e.ID
		}
		if e.ID == "" {
			return nil, fmt.Errorf("config: %s: id is required", where)
		}
		if ids[e.ID] {
			return nil, fmt.Errorf("config: plugins.yaml: duplicate plugin id %q", e.ID)
		}
		ids[e.ID] = true
		entry := PluginEntry{ID: e.ID, Enabled: true, Args: e.Args, Env: e.Env, Digest: e.Digest}
		if len(entry.Args) == 0 {
			entry.Args = nil // canonical resolved form: empty = unset
		}
		if len(entry.Env) == 0 {
			entry.Env = nil // (round-trip stable: yaml {} parses back to nil)
		}
		if e.Enabled != nil {
			entry.Enabled = *e.Enabled
		}
		for _, a := range e.Args {
			if a == "" {
				return nil, fmt.Errorf("config: %s: args contains an empty string", where)
			}
		}
		for k, v := range e.Env {
			if !envNamePattern.MatchString(k) {
				return nil, fmt.Errorf("config: %s: env key %q is not a valid environment variable name", where, k)
			}
			if secretShape(k) {
				// Secrets policy: plugins never see server secrets; a literal
				// that LOOKS like a secret is refused up front rather than
				// leaked through the subprocess environment.
				return nil, fmt.Errorf("config: %s: env key %q looks secret-shaped (token/secret/password/pepper/credential) — pass secrets through the plugin's own secret store, never the host config", where, k)
			}
			if v == "" {
				return nil, fmt.Errorf("config: %s: env[%s] is empty (set a value or drop the key)", where, k)
			}
		}
		if e.Timeout != "" {
			d, err := time.ParseDuration(e.Timeout)
			if err != nil || d <= 0 {
				return nil, fmt.Errorf("config: %s: timeout must be a positive duration like \"5s\"/\"2s\", got %q", where, e.Timeout)
			}
			entry.Timeout = d
		}
		if e.Fail != "" {
			fp := plugin.FailPolicyName(e.Fail)
			if !fp.Valid() {
				return nil, fmt.Errorf("config: %s: fail must be fail-open or fail-closed, got %q", where, e.Fail)
			}
			entry.Fail = fp
		}
		if e.Digest != "" && !digestPattern.MatchString(e.Digest) {
			return nil, fmt.Errorf("config: %s: digest must look like sha256:<64 hex chars>, got %q", where, e.Digest)
		}
		ps.Plugins = append(ps.Plugins, entry)
	}
	return ps, nil
}

// OptionsFromSettings maps the resolved plugins.yaml onto the plugin
// host's runtime options (the slice-2 server calls this on reload).
func OptionsFromSettings(ps *PluginsSettings) plugin.Options {
	if ps == nil {
		return plugin.Options{}
	}
	opts := plugin.Options{
		Enabled: ps.Enabled,
		Dir:     ps.Dir,
		Timeout: ps.DefaultTimeout,
		Fail:    ps.DefaultFail,
		Plugins: map[string]plugin.PluginOptions{},
	}
	for _, e := range ps.Plugins {
		en := e.Enabled // copy: pointer into the file parse
		env := e.Env
		if env == nil {
			env = map[string]string{}
		}
		opts.Plugins[e.ID] = plugin.PluginOptions{
			Enabled: &en,
			Args:    e.Args,
			Env:     env,
			Timeout: e.Timeout,
			Fail:    e.Fail,
			Digest:  e.Digest,
		}
	}
	return opts
}
