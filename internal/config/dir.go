package config

import (
	"errors"
	"fmt"
	"hash/fnv"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Config dir layout (spec 09, all YAML, hot-reloaded, validated on load):
//
//	config/
//	  testorama.yaml     base_url, storage, db, auth mode, limits, telemetry
//	  projects/*.yaml    per-project: report.mode, history, retention, baselines
//	  properties.yaml    property_config
//	  filters.yaml       saved filters
//	  links.yaml         link templates (PoC format carried over)
//	  retention.yaml     global retention defaults
//	  actions/*.js, plugins.yaml, watchers/*.yaml  ← owned by specs 07/02/05;
//	                                                  validated as opaque YAML
//	                                                  placeholders for now.
//
// Boot-critical keys (db, storage, auth, base_url, listeners) are marked
// `# boot` in testorama.yaml: validated on load, applied only after restart.

// BaseFile is testorama.yaml.
type BaseFile struct {
	BaseURL string     `yaml:"base_url"`
	DB      string     `yaml:"db"`
	Storage string     `yaml:"storage"`
	Auth    AuthFile   `yaml:"auth"`
	Limits  LimitsFile `yaml:"limits"`
}

// AuthFile carries the deployment-time auth settings (boot-critical).
type AuthFile struct {
	Mode          string `yaml:"mode"`
	AdminToken    string `yaml:"admin_token"` // secret: never exported
	KeyPepper     string `yaml:"key_pepper"`  // secret: never exported
	AnonymousRead bool   `yaml:"anonymous_read"`
}

// LimitsFile uses pointers so "key present" is distinguishable from zero.
type LimitsFile struct {
	MaxBodyMB     *int `yaml:"max_body_mb"`
	MaxFileMB     *int `yaml:"max_file_mb"`
	MaxParts      *int `yaml:"max_multipart_parts"`
	ZipBombFactor *int `yaml:"zip_bomb_factor"`
}

// TelemetryFile is the telemetry toggle (off in M0).
type TelemetryFile struct {
	Enabled bool `yaml:"enabled"`
}

// ProjectFile is one projects/*.yaml (file name = project id).
type ProjectFile struct {
	Report struct {
		Mode string `yaml:"mode"`
	} `yaml:"report"`
	History struct {
		Policy string `yaml:"policy"`
	} `yaml:"history"`
	Retention struct {
		Days *int `yaml:"days"`
	} `yaml:"retention"`
	BaselineBranches []string `yaml:"baseline_branches"`
}

// RetentionFile is retention.yaml (global defaults).
type RetentionFile struct {
	Days      *int `yaml:"days"`
	AuditDays *int `yaml:"audit_days"`
}

// DirConfig is the parsed, validated config dir.
type DirConfig struct {
	Base         *BaseFile
	Telemetry    *TelemetryFile
	Projects     map[string]ProjectFile
	Properties   []map[string]any // property_config entries (opaque in M0)
	Filters      []map[string]any // saved-filter seeds (opaque in M0)
	Links        []map[string]any // link templates (opaque in M0)
	Retention    *RetentionFile
	Placeholders map[string][]byte // actions/*.js, plugins.yaml, watchers/*.yaml — specs 07/02/05
}

// LoadDir reads and validates the whole config dir. Missing files are fine
// (a dir may only carry some); a present-but-INVALID or present-but-UNREADABLE
// file is a loud error naming the file and key — the caller keeps the
// last-good snapshot (an unreadable file never degrades silently: EACCES
// etc. fails the load so last-good retention + the drift alarm kick in,
// spec 09 failure modes).
func LoadDir(dir string) (*DirConfig, error) {
	dc := &DirConfig{Projects: map[string]ProjectFile{}, Placeholders: map[string][]byte{}}
	st, err := os.Stat(dir)
	if err != nil {
		return nil, fmt.Errorf("config: dir: %w", err)
	}
	if !st.IsDir() {
		return nil, fmt.Errorf("config: %s is not a directory", dir)
	}

	if raw, ok, err := readIfExists(filepath.Join(dir, "testorama.yaml")); err != nil {
		return nil, err
	} else if ok {
		base := &BaseFile{}
		if err := strictUnmarshal(raw, base, "testorama.yaml"); err != nil {
			return nil, err
		}
		if err := validateBase(base); err != nil {
			return nil, err
		}
		dc.Base = base
	}
	if raw, ok, err := readIfExists(filepath.Join(dir, "telemetry.yaml")); err != nil {
		return nil, err
	} else if ok {
		tel := &TelemetryFile{}
		if err := strictUnmarshal(raw, tel, "telemetry.yaml"); err != nil {
			return nil, err
		}
		dc.Telemetry = tel
	}
	if raw, ok, err := readIfExists(filepath.Join(dir, "retention.yaml")); err != nil {
		return nil, err
	} else if ok {
		ret := &RetentionFile{}
		if err := strictUnmarshal(raw, ret, "retention.yaml"); err != nil {
			return nil, err
		}
		if err := validatePositive("retention.yaml", map[string]*int{
			"days": ret.Days, "audit_days": ret.AuditDays}); err != nil {
			return nil, err
		}
		dc.Retention = ret
	}
	for name, field := range map[string]*[]map[string]any{
		"properties.yaml": &dc.Properties,
		"filters.yaml":    &dc.Filters,
		"links.yaml":      &dc.Links,
	} {
		if raw, ok, err := readIfExists(filepath.Join(dir, name)); err != nil {
			return nil, err
		} else if ok {
			var list []map[string]any
			if err := strictUnmarshal(raw, &list, name); err != nil {
				return nil, err
			}
			*field = list
		}
	}

	projDir := filepath.Join(dir, "projects")
	if ents, err := os.ReadDir(projDir); err == nil {
		names := make([]string, 0, len(ents))
		for _, e := range ents {
			if !e.IsDir() && (strings.HasSuffix(e.Name(), ".yaml") || strings.HasSuffix(e.Name(), ".yml")) {
				names = append(names, e.Name())
			}
		}
		sort.Strings(names)
		for _, n := range names {
			raw, err := os.ReadFile(filepath.Join(projDir, n))
			if err != nil {
				return nil, fmt.Errorf("config: projects/%s: %w", n, err)
			}
			pf := ProjectFile{}
			if err := strictUnmarshal(raw, &pf, "projects/"+n); err != nil {
				return nil, err
			}
			id := strings.TrimSuffix(strings.TrimSuffix(n, ".yaml"), ".yml")
			if err := validateProject(id, pf); err != nil {
				return nil, err
			}
			dc.Projects[id] = pf
		}
	}

	// Placeholder surfaces (validated as YAML-shaped bytes only).
	for _, sub := range []string{"actions", "watchers"} {
		p := filepath.Join(dir, sub)
		if ents, err := os.ReadDir(p); err == nil {
			for _, e := range ents {
				if e.IsDir() {
					continue
				}
				raw, err := os.ReadFile(filepath.Join(p, e.Name()))
				if err != nil {
					return nil, fmt.Errorf("config: %s/%s: %w", sub, e.Name(), err)
				}
				dc.Placeholders[sub+"/"+e.Name()] = raw
			}
		}
	}
	if raw, ok, err := readIfExists(filepath.Join(dir, "plugins.yaml")); err != nil {
		return nil, err
	} else if ok {
		var anyyaml any
		if err := strictUnmarshal(raw, &anyyaml, "plugins.yaml"); err != nil {
			return nil, err
		}
		dc.Placeholders["plugins.yaml"] = raw
	}
	return dc, nil
}

func validateBase(b *BaseFile) error {
	if b.Auth.Mode != "" && !ValidAuthMode(b.Auth.Mode) {
		return fmt.Errorf("config: testorama.yaml: auth.mode must be one of none|single-admin|keys, got %q", b.Auth.Mode)
	}
	return validatePositive("testorama.yaml", map[string]*int{
		"limits.max_body_mb":         b.Limits.MaxBodyMB,
		"limits.max_file_mb":         b.Limits.MaxFileMB,
		"limits.max_multipart_parts": b.Limits.MaxParts,
		"limits.zip_bomb_factor":     b.Limits.ZipBombFactor,
	})
}

func validateProject(id string, pf ProjectFile) error {
	switch pf.Report.Mode {
	case "", "tree", "flat", "list":
	default:
		return fmt.Errorf("config: projects/%s.yaml: report.mode must be tree|flat|list, got %q", id, pf.Report.Mode)
	}
	switch pf.History.Policy {
	case "", "last", "all", "fixed":
	default:
		// last-<N> window policies (per-project history knobs)
		if !strings.HasPrefix(pf.History.Policy, "last-") {
			return fmt.Errorf("config: projects/%s.yaml: history.policy %q is not a known policy", id, pf.History.Policy)
		}
	}
	if pf.Retention.Days != nil && *pf.Retention.Days <= 0 {
		return fmt.Errorf("config: projects/%s.yaml: retention.days must be positive", id)
	}
	return nil
}

func validatePositive(file string, fields map[string]*int) error {
	for name, v := range fields {
		if v != nil && *v <= 0 {
			return fmt.Errorf("config: %s: %s must be a positive integer, got %d", file, name, *v)
		}
	}
	return nil
}

// strictUnmarshal decodes with KnownFields(true) — unknown keys are loud
// failures naming the file (spec 09 validation-on-load), not silent drops.
func strictUnmarshal(raw []byte, v any, file string) error {
	dec := yaml.NewDecoder(strings.NewReader(string(raw)))
	dec.KnownFields(true)
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("config: %s: %w", file, err)
	}
	return nil
}

// readIfExists reads an optional config file. A genuinely absent file
// (fs.ErrNotExist) reports ok=false and is skipped; any other failure
// (EACCES, EIO, dir vanished mid-walk) is returned as an error so the
// caller fails the load — a present-but-unreadable file must never be
// silently skipped as if it did not exist (silent degradation hole).
func readIfExists(path string) ([]byte, bool, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, false, nil
		}
		return nil, false, fmt.Errorf("config: %s unreadable: %w", filepath.Base(path), err)
	}
	return raw, true, nil
}

// DirFingerprint hashes file names, sizes AND contents for the polling
// fallback (spec 05 hazards: fsnotify events can be lost on network
// filesystems, and coarse-mtime filesystems would miss same-size rewrites).
func DirFingerprint(dir string) string {
	var b strings.Builder
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		raw, rerr := os.ReadFile(path)
		if rerr != nil {
			return nil
		}
		rel, _ := filepath.Rel(dir, path)
		h := fnv.New64a()
		_, _ = h.Write(raw)
		fmt.Fprintf(&b, "%s:%d:%d;", rel, len(raw), h.Sum64())
		return nil
	})
	return b.String()
}
