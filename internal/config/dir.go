package config

import (
	"errors"
	"fmt"
	"hash/fnv"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/orgs"
	"github.com/burgdev/testorama/internal/repo"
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
//	  trackers.yaml      tracker definitions (add-tracker-integrations;
//	                      the locked layer — may carry secrets)
//	  retention.yaml     global retention defaults
//	  volumes.yaml       shared-volume watcher mappings (specs 05/02: dir →
//	                      {project, testrun_ref template}) — server-side ingest
//	                      of mounted results dirs, no CI-side tooling
//	  actions/*.js, watchers/*.yaml  ← owned by specs 07/02/05; validated
//	                              as opaque YAML placeholders for now.
//	  plugins.yaml  plugin host settings (add-plugin-system, spec 07):
//	                enabled, dir, per-plugin overrides — typed load, see
//	                plugins.go in this package
//
// Boot-critical keys (db, storage, auth, base_url, listeners) are marked
// `# boot` in testorama.yaml: validated on load, applied only after restart.

// BaseFile is testorama.yaml.
type BaseFile struct {
	BaseURL string `yaml:"base_url"`
	DB      string `yaml:"db"`
	Storage string `yaml:"storage"`
	// StorageCold is the cold storage root (add-cold-storage-tier); boot-
	// critical like storage.
	StorageCold string     `yaml:"storage_cold"`
	Auth        AuthFile   `yaml:"auth"`
	Limits      LimitsFile `yaml:"limits"`
	// TrustedProxies overlays server.trusted_proxies (add-tls). HOT —
	// not boot-critical: the server swaps its live ProxyTrust on
	// reload, so limiter buckets follow the dir without a restart.
	TrustedProxies []string `yaml:"trusted_proxies"`
}

// AuthFile carries the deployment-time auth settings (boot-critical).
type AuthFile struct {
	Mode string `yaml:"mode"`
	// AdminToken / KeyPepper are secrets: never exported, and refused in
	// the global testorama.toml (file.go). Kept here because the config
	// DIR is a git surface that may carry boot secrets per spec 09.
	AdminToken string `yaml:"admin_token"` // secret: never exported
	KeyPepper  string `yaml:"key_pepper"`  // secret: never exported
	// AnonymousRead is *bool so "absent in the dir" is distinguishable
	// from false — absent keeps the lower layer (file/default) instead
	// of clobbering it (add-config-file layering).
	AnonymousRead *bool `yaml:"anonymous_read"`
	// InsecureBind mirrors auth.insecure_bind from the TOML file: the
	// explicit opt-in for auth=none on a non-loopback bind (spec 08).
	InsecureBind *bool `yaml:"insecure_bind"`
}

// LimitsFile uses pointers so "key present" is distinguishable from zero.
type LimitsFile struct {
	MaxBodyMB     *int `yaml:"max_body_mb"`
	MaxFileMB     *int `yaml:"max_file_mb"`
	MaxParts      *int `yaml:"max_multipart_parts"`
	ZipBombFactor *int `yaml:"zip_bomb_factor"`
	// MaxBatchFiles caps files per ingest batch (add-chunked-uploads
	// B5-01b); 0 = uncapped. HOT on the server routes.
	MaxBatchFiles *int `yaml:"max_batch_files"`
	// PackCeilingKB is the pack ceiling in KiB (add-ingest-batch-packs);
	// 0 = packing off. HOT: the live view reaches the ingest seam.
	PackCeilingKB *int `yaml:"pack_ceiling_kb"`
}

// TelemetryFile is the telemetry toggle (off in M0).
type TelemetryFile struct {
	Enabled bool `yaml:"enabled"`
}

// StorageFile is storage.yaml (add-storage-quotas): the storage-policy
// knobs that are not the backend URL (that one is testorama.yaml's
// `storage:` string). quota.global_bytes: 0/absent = off (usage is still
// reported; nothing is enforced).
type StorageFile struct {
	Quota StorageQuotaFile `yaml:"quota"`
}

// ImportsFile is imports.yaml (add-remote-import D3): the remote-import
// hot knobs AND the server-held credential store. This file is the one
// dir surface that exists primarily FOR its secrets (like trackers.yaml):
// 0600 config dir, never exported, values never cross the API — requests
// reference credentials by NAME.
type ImportsFile struct {
	// AllowPrivateHosts opts server-side import fetches into private
	// destinations (hot-reload lane; overlays the TOML [imports] value
	// when the file sets it).
	AllowPrivateHosts *bool `yaml:"allow_private_hosts"`
	// Credentials maps NAME → auth material applied to every fetch of an
	// import that references the name. Bearer XOR headers (never both).
	Credentials map[string]ImportCredential `yaml:"credentials"`
}

// ImportCredential is one named server-held credential.
type ImportCredential struct {
	// Bearer is sent as `Authorization: Bearer <value>`.
	Bearer string `yaml:"bearer"`
	// Headers are sent verbatim on every request.
	Headers map[string]string `yaml:"headers"`
}

// StorageQuotaFile carries the byte-quota knobs (spec 03 quota ceiling).
type StorageQuotaFile struct {
	GlobalBytes *int64 `yaml:"global_bytes"` // fleet-wide ceiling; env TESTORAMA_QUOTA_GLOBAL_BYTES wins
}

// ProjectFile is one projects/*.yaml (file name = project id).
type ProjectFile struct {
	Report struct {
		Mode string `yaml:"mode"`
	} `yaml:"report"`
	History struct {
		Policy string `yaml:"policy"`
	} `yaml:"history"`
	Retention ProjectRetentionFile `yaml:"retention"`
	// Attachments carries the per-project first-match pattern rules
	// (spec 03): keep exempts from attachment-layer pruning until the
	// result row itself expires; purge_after prunes earlier than the
	// ladder default. Patterns are name globs ("*.log"), declared-type
	// globs ("type:video/*") or case full-name globs ("case:login.*").
	Attachments ProjectAttachmentsFile `yaml:"attachments"`
	// Storage carries the per-project storage knobs (add-storage-quotas):
	// quota_bytes is an EXPLICIT per-project byte ceiling keyed by this
	// file (projects/<id>.yaml) — no pattern matching; 0/absent = none. The
	// global ceiling is a fleet total, not a per-project default: a project
	// without its own ceiling is only bounded by the global quota.
	Storage          ProjectStorageFile `yaml:"storage"`
	BaselineBranches []string           `yaml:"baseline_branches"`
}

// ProjectStorageFile is the per-project storage section.
type ProjectStorageFile struct {
	QuotaBytes *int64 `yaml:"quota_bytes"`
}

// ProjectAttachmentsFile is the per-project attachments section.
type ProjectAttachmentsFile struct {
	Rules []AttachmentRuleFile `yaml:"rules"`
}

// AttachmentRuleFile is one pattern rule. Exactly one action: keep
// (boolean) or purge_after (days).
type AttachmentRuleFile struct {
	Pattern        string `yaml:"pattern"`
	Keep           bool   `yaml:"keep"`
	PurgeAfterDays *int   `yaml:"purge_after_days"`
}

// RetentionFile is retention.yaml (global defaults). The ladder keys are
// the spec-03 retention ladder (add-storage-ops); days/audit_days predate
// it and stay as the coarse testRun-row / audit knobs.
type RetentionFile struct {
	Days      *int `yaml:"days"`
	AuditDays *int `yaml:"audit_days"`
	// Ladder (spec 03): zero values = unset (defaults apply).
	AttachmentsLargeDays *int `yaml:"attachments_large_days"`
	AttachmentsDays      *int `yaml:"attachments_days"`
	RawPassedDays        *int `yaml:"raw_passed_days"`
	RawFailedDays        *int `yaml:"raw_failed_days"`
	ResultGraceDays      *int `yaml:"result_grace_days"`
	TestRunDays          *int `yaml:"testrun_days"`
	LargeSizeMB          *int `yaml:"large_size_mb"`
	// The access grace (add-access-aware-retention): a hold, not a rung
	// that nests — 0 is legal (OFF), negative is invalid (the
	// non-negative law, not validatePositive).
	AccessGraceDays *int `yaml:"access_grace_days"`
	// The cold tier's age (add-cold-storage-tier): global only — a blob is
	// shared across an org's projects, so the per-project block does not
	// carry the key and the strict loader refuses it. 0 = no new moves.
	ColdAfterDays *WholeDays `yaml:"cold_after_days"`
}

// WholeDays is a day count the loader takes only as an integer: the YAML
// decoder would otherwise cut 1.5 to 1 without a word.
type WholeDays int

// UnmarshalYAML refuses every scalar that is not an integer.
func (d *WholeDays) UnmarshalYAML(n *yaml.Node) error {
	if n.Tag != "!!int" {
		return fmt.Errorf("line %d: cold_after_days must be a non-negative integer (0 = off), got %q", n.Line, n.Value)
	}
	var v int
	if err := n.Decode(&v); err != nil {
		return err
	}
	*d = WholeDays(v)
	return nil
}

// ProjectRetentionFile is the per-project retention override
// (projects/*.yaml): the coarse legacy days knob plus ladder keys and
// attachment rules (spec 03).
type ProjectRetentionFile struct {
	Days                 *int `yaml:"days"`
	AttachmentsLargeDays *int `yaml:"attachments_large_days"`
	AttachmentsDays      *int `yaml:"attachments_days"`
	RawPassedDays        *int `yaml:"raw_passed_days"`
	RawFailedDays        *int `yaml:"raw_failed_days"`
	ResultGraceDays      *int `yaml:"result_grace_days"`
	TestRunDays          *int `yaml:"testrun_days"`
	LargeSizeMB          *int `yaml:"large_size_mb"`
	AccessGraceDays      *int `yaml:"access_grace_days"`
}

// DirConfig is the parsed, validated config dir.
type DirConfig struct {
	Base       *BaseFile
	Telemetry  *TelemetryFile
	Storage    *StorageFile
	Projects   map[string]ProjectFile
	Properties []map[string]any // property_config entries (opaque in M0)
	Filters    []map[string]any // saved-filter seeds (opaque in M0)
	Links      []map[string]any // link templates (opaque in M0)
	// Trackers is trackers.yaml (add-tracker-integrations): deployment-
	// owned tracker definitions — the LOCKED layer of the tracker config
	// surface; entries stay opaque maps here (the tracker package owns the
	// vocabulary, including its secret fields: tokens never leave it).
	Trackers  []map[string]any
	Retention *RetentionFile
	// Imports is imports.yaml (add-remote-import D3): hot remote-import
	// knobs + the named credential store. Nil when the dir carries no
	// imports.yaml. Values are never exported and never cross the API.
	Imports *ImportsFile
	// Volumes is volumes.yaml (add-volume-watcher, specs 05/02): resolved
	// shared-volume watcher mappings — validated, defaults applied, entries
	// in file order. Empty when the dir carries no volumes.yaml.
	Volumes []VolumeMapping
	// Placeholders holds not-yet-realized surfaces as raw bytes.
	Placeholders map[string][]byte // actions/*.js, watchers/*.yaml — specs 07/02/05
	// Plugins is plugins.yaml, resolved and validated (add-plugin-system;
	// consumed by internal/plugin.Host via OptionsFromSettings). Nil when
	// the dir carries no plugins.yaml.
	Plugins *PluginsSettings
	// Declared is projects.yaml (add-projects-as-config): the projects the
	// file DECLARES — identity (id, name, description, space) and the
	// repository pair (add-projects-config-repo-key), never settings
	// (projects/<id>.yaml stays the settings file). In file order, each with
	// its line; empty when the dir carries no projects.yaml (or an empty/null
	// one). The server applies these to the database (design §3); the loader
	// only validates the grammar — and judges the repository pair by the
	// repository's own law, carrying the normalized pair.
	Declared []ProjectDeclaration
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
	if raw, ok, err := readIfExists(filepath.Join(dir, "storage.yaml")); err != nil {
		return nil, err
	} else if ok {
		stf := &StorageFile{}
		if err := strictUnmarshal(raw, stf, "storage.yaml"); err != nil {
			return nil, err
		}
		if stf.Quota.GlobalBytes != nil && *stf.Quota.GlobalBytes < 0 {
			return nil, fmt.Errorf("config: storage.yaml: quota.global_bytes must be a non-negative integer (bytes), got %d", *stf.Quota.GlobalBytes)
		}
		dc.Storage = stf
	}
	if raw, ok, err := readIfExists(filepath.Join(dir, "retention.yaml")); err != nil {
		return nil, err
	} else if ok {
		ret := &RetentionFile{}
		if err := strictUnmarshal(raw, ret, "retention.yaml"); err != nil {
			return nil, err
		}
		if err := validatePositive("retention.yaml", map[string]*int{
			"days": ret.Days, "audit_days": ret.AuditDays,
			"attachments_large_days": ret.AttachmentsLargeDays,
			"attachments_days":       ret.AttachmentsDays,
			"raw_passed_days":        ret.RawPassedDays,
			"raw_failed_days":        ret.RawFailedDays,
			"result_grace_days":      ret.ResultGraceDays,
			"testrun_days":           ret.TestRunDays,
			"large_size_mb":          ret.LargeSizeMB}); err != nil {
			return nil, err
		}
		// The access grace is validated NON-NEGATIVE (0 = off is legal;
		// a negative value is refused with the file named — the same
		// posture as every retention knob, add-access-aware-retention
		// design §3.1).
		if ret.AccessGraceDays != nil && *ret.AccessGraceDays < 0 {
			return nil, fmt.Errorf("config: retention.yaml: access_grace_days must be a non-negative integer (0 = off), got %d", *ret.AccessGraceDays)
		}
		if ret.ColdAfterDays != nil && *ret.ColdAfterDays < 0 {
			return nil, fmt.Errorf("config: retention.yaml: cold_after_days must be a non-negative integer (0 = off), got %d", *ret.ColdAfterDays)
		}
		dc.Retention = ret
	}
	if raw, ok, err := readIfExists(filepath.Join(dir, "volumes.yaml")); err != nil {
		return nil, err
	} else if ok {
		var vf volumesFile
		if err := strictUnmarshal(raw, &vf, "volumes.yaml"); err != nil {
			return nil, err
		}
		vols, err := resolveVolumes(vf.Volumes)
		if err != nil {
			return nil, err
		}
		dc.Volumes = vols
	}
	if raw, ok, err := readIfExists(filepath.Join(dir, "imports.yaml")); err != nil {
		return nil, err
	} else if ok {
		imf := &ImportsFile{}
		if err := strictUnmarshal(raw, imf, "imports.yaml"); err != nil {
			return nil, err
		}
		if err := validateImportsFile(imf); err != nil {
			return nil, err
		}
		dc.Imports = imf
	}
	for name, field := range map[string]*[]map[string]any{
		"properties.yaml": &dc.Properties,
		"filters.yaml":    &dc.Filters,
		"links.yaml":      &dc.Links,
		"trackers.yaml":   &dc.Trackers,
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
			raw, err := os.ReadFile(filepath.Join(projDir, n)) //nolint:gosec // G304: the operator's configuration: n a .yaml or .yml entry ReadDir listed under projects/ of the config dir the loader was handed (TESTORAMA_CONFIG_DIR), read through strictUnmarshal and validateProject (fix-lint-gosec, R-LG-4)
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
				raw, err := os.ReadFile(filepath.Join(p, e.Name())) //nolint:gosec // G304: the operator's configuration: a file entry ReadDir listed under actions/ or watchers/ of the config dir the loader was handed (TESTORAMA_CONFIG_DIR) (fix-lint-gosec, R-LG-4)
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
		var pf pluginsFile
		if err := strictUnmarshal(raw, &pf, "plugins.yaml"); err != nil {
			return nil, err
		}
		ps, err := resolvePlugins(pf)
		if err != nil {
			return nil, err
		}
		dc.Plugins = ps
	}
	if raw, ok, err := readProjectsFileBounded(filepath.Join(dir, "projects.yaml")); err != nil {
		return nil, err
	} else if ok {
		decls, err := loadProjectsFile(raw)
		if err != nil {
			return nil, err
		}
		dc.Declared = decls
	}
	return dc, nil
}

// Shared-volume watcher mappings (volumes.yaml, specs 05/02 —
// add-volume-watcher). Timings reuse the client watcher's proven values
// (spec 05 watcher mechanics): per-file settle, debounce quiet window,
// bounded batch age/size, polling fallback for network mounts.
const (
	DefaultVolumePoll       = 2 * time.Second
	DefaultVolumeSettle     = 300 * time.Millisecond
	DefaultVolumeDebounce   = 500 * time.Millisecond
	DefaultVolumeBatchWait  = 2 * time.Second
	DefaultVolumeBatchFiles = 50
	// DefaultVolumeEnvFile is the allure env file a testrun_ref template
	// reads its {KEY} placeholders from (spec 05: "ref from env file in dir").
	DefaultVolumeEnvFile = "environment.properties"
)

// volumesFile is the raw volumes.yaml document (durations arrive as
// strings — "2s", "300ms" — parsed during validation).
type volumesFile struct {
	Volumes []volumeEntryFile `yaml:"volumes"`
}

// volumeEntryFile is one raw mapping entry.
type volumeEntryFile struct {
	Name              string `yaml:"name"`
	Dir               string `yaml:"dir"`
	Project           string `yaml:"project"`
	TestrunRef        string `yaml:"testrun_ref"`
	EnvFile           string `yaml:"env_file"`
	AutoCreateProject *bool  `yaml:"auto_create_project"`
	Poll              string `yaml:"poll"`
	Settle            string `yaml:"settle"`
	Debounce          string `yaml:"debounce"`
	BatchWait         string `yaml:"batch_wait"`
	BatchFiles        int    `yaml:"batch_files"`
}

// VolumeMapping is one resolved volumes.yaml entry: validated, defaults
// applied. Name (the dir by default) keys the jobs-registry lease, the
// metrics labels and the quarantine source naming.
type VolumeMapping struct {
	Name       string
	Dir        string
	Project    string
	TestrunRef string
	EnvFile    string
	// AutoCreateProject lets this mapping create its project on first
	// sight even when the service-wide flag is off (spec 02 failure
	// table: the dir mapping decides). Default true — a mapping names its
	// project, so a missing row is provisioning, not an error.
	AutoCreateProject bool
	Poll              time.Duration // polling fallback (network mounts)
	Settle            time.Duration // per-file (size, mtime) stability window
	Debounce          time.Duration // quiet window before a batch flushes
	BatchWait         time.Duration // max age of the oldest pending file
	BatchFiles        int           // max files per ingest batch
}

// resolveVolumes validates raw entries and applies defaults. Errors name
// volumes.yaml and the entry (by name or index) — a rejected reload keeps
// the last-good mapping set.
func resolveVolumes(entries []volumeEntryFile) ([]VolumeMapping, error) {
	out := make([]VolumeMapping, 0, len(entries))
	names := map[string]bool{}
	dirs := map[string]bool{}
	for i, e := range entries {
		where := fmt.Sprintf("volumes.yaml: entry %d", i)
		if e.Name != "" {
			where = "volumes.yaml: " + e.Name
		}
		if e.Dir == "" {
			return nil, fmt.Errorf("config: %s: dir is required", where)
		}
		if !filepath.IsAbs(e.Dir) {
			return nil, fmt.Errorf("config: %s: dir %q must be an absolute path (the mount point inside the server container)", where, e.Dir)
		}
		if e.Project == "" {
			return nil, fmt.Errorf("config: %s: project is required", where)
		}
		if e.TestrunRef == "" {
			return nil, fmt.Errorf("config: %s: testrun_ref is required (a static ref or a template like %q with keys from the env file in the dir)", where, "nightly#{BUILD}")
		}
		if err := validateRefTemplate(e.TestrunRef); err != nil {
			return nil, fmt.Errorf("config: %s: %w", where, err)
		}
		m := VolumeMapping{
			Name:       e.Name,
			Dir:        e.Dir,
			Project:    e.Project,
			TestrunRef: e.TestrunRef,
			EnvFile:    e.EnvFile,
			Poll:       DefaultVolumePoll,
			Settle:     DefaultVolumeSettle,
			Debounce:   DefaultVolumeDebounce,
			BatchWait:  DefaultVolumeBatchWait,
			BatchFiles: DefaultVolumeBatchFiles,
		}
		if m.Name == "" {
			m.Name = e.Dir
		}
		if m.EnvFile == "" {
			m.EnvFile = DefaultVolumeEnvFile
		}
		if path.Base(m.EnvFile) != m.EnvFile || strings.Contains(m.EnvFile, "..") {
			return nil, fmt.Errorf("config: %s: env_file %q must be a plain file name inside the watched dir", where, m.EnvFile)
		}
		m.AutoCreateProject = true
		if e.AutoCreateProject != nil {
			m.AutoCreateProject = *e.AutoCreateProject
		}
		dur := func(field, raw string, dst *time.Duration) error {
			if raw == "" {
				return nil
			}
			d, err := time.ParseDuration(raw)
			if err != nil || d <= 0 {
				return fmt.Errorf("config: %s: %s must be a positive duration like \"2s\"/\"300ms\", got %q", where, field, raw)
			}
			*dst = d
			return nil
		}
		if err := dur("poll", e.Poll, &m.Poll); err != nil {
			return nil, err
		}
		if err := dur("settle", e.Settle, &m.Settle); err != nil {
			return nil, err
		}
		if err := dur("debounce", e.Debounce, &m.Debounce); err != nil {
			return nil, err
		}
		if err := dur("batch_wait", e.BatchWait, &m.BatchWait); err != nil {
			return nil, err
		}
		if e.BatchFiles != 0 && e.BatchFiles < 1 {
			return nil, fmt.Errorf("config: %s: batch_files must be ≥ 1, got %d", where, e.BatchFiles)
		}
		if e.BatchFiles >= 1 {
			m.BatchFiles = e.BatchFiles
		}
		if names[m.Name] {
			return nil, fmt.Errorf("config: volumes.yaml: duplicate mapping name %q", m.Name)
		}
		if dirs[m.Dir] {
			return nil, fmt.Errorf("config: volumes.yaml: dir %q is mapped twice (one watcher per dir)", m.Dir)
		}
		names[m.Name] = true
		dirs[m.Dir] = true
		out = append(out, m)
	}
	return out, nil
}

// refTemplateKey matches one {KEY} placeholder in a testrun_ref template.
var refTemplateKey = regexp.MustCompile(`\{[A-Za-z_][A-Za-z0-9_]*\}`)

// importCredNameRe is the credential-name shape (the same slug grammar as
// tracker names): the name is the API-facing reference — it must be
// unguessable-by-convention only in the sense of being a clean identifier,
// never a secret itself.
var importCredNameRe = regexp.MustCompile(`^[a-z][a-z0-9-]{0,63}$`)

// headerNameRe accepts valid HTTP header names (RFC 9110 token).
var headerNameRe = regexp.MustCompile(`^[!#$%&'*+.^_|~0-9A-Za-z-]+$`)

// validateImportsFile enforces the imports.yaml contract: slug-shaped
// credential names, bearer XOR headers (not both, not neither — an empty
// credential is a config typo), valid non-empty header names and values,
// no duplicate header names by case-insensitive comparison. Errors name
// the file and the offending entry (a rejected reload keeps last-good).
func validateImportsFile(f *ImportsFile) error {
	for name, cred := range f.Credentials {
		where := "imports.yaml: credentials." + name
		if !importCredNameRe.MatchString(name) {
			return fmt.Errorf("config: %s: credential names are lowercase slugs (letters, digits, dashes), got %q", where, name)
		}
		hasBearer := cred.Bearer != ""
		hasHeaders := len(cred.Headers) > 0
		switch {
		case hasBearer && hasHeaders:
			return fmt.Errorf("config: %s: carries both bearer and headers — exactly one auth shape per credential", where)
		case !hasBearer && !hasHeaders:
			return fmt.Errorf("config: %s: empty credential — set bearer or headers, or remove the entry", where)
		}
		seen := map[string]bool{}
		for h, v := range cred.Headers {
			if !headerNameRe.MatchString(h) {
				return fmt.Errorf("config: %s: header name %q is not a valid HTTP header name", where, h)
			}
			lower := strings.ToLower(h)
			if seen[lower] {
				return fmt.Errorf("config: %s: duplicate header %q (names are unique case-insensitively)", where, h)
			}
			seen[lower] = true
			if v == "" {
				return fmt.Errorf("config: %s: header %q has an empty value — remove it or provide the value", where, h)
			}
		}
	}
	return nil
}

// validateRefTemplate rejects malformed placeholder syntax up front
// (fail-loud on load): every braced token must be an identifier-shaped key.
func validateRefTemplate(ref string) error {
	stripped := refTemplateKey.ReplaceAllString(ref, "")
	if strings.ContainsAny(stripped, "{}") {
		return fmt.Errorf("testrun_ref %q has malformed {{placeholders}} — keys are identifier-shaped, e.g. nightly#{{BUILD}}", ref)
	}
	return nil
}

func validateBase(b *BaseFile) error {
	if b.Auth.Mode != "" && !ValidAuthMode(b.Auth.Mode) {
		return fmt.Errorf("config: testorama.yaml: auth.mode must be one of none|single-admin|keys, got %q", b.Auth.Mode)
	}
	// Same parse the server runs (add-tls): a malformed trusted-proxy
	// entry must fail the LOAD — a rejected reload keeps the last-good
	// list instead of silently narrowing trust.
	if len(b.TrustedProxies) > 0 {
		if _, err := auth.NewProxyTrust(b.TrustedProxies); err != nil {
			return fmt.Errorf("config: testorama.yaml: trusted_proxies: %w", err)
		}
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
	for key, v := range map[string]*int{
		"attachments_large_days": pf.Retention.AttachmentsLargeDays,
		"attachments_days":       pf.Retention.AttachmentsDays,
		"raw_passed_days":        pf.Retention.RawPassedDays,
		"raw_failed_days":        pf.Retention.RawFailedDays,
		"result_grace_days":      pf.Retention.ResultGraceDays,
		"testrun_days":           pf.Retention.TestRunDays,
		"large_size_mb":          pf.Retention.LargeSizeMB,
	} {
		if v != nil && *v <= 0 {
			return fmt.Errorf("config: projects/%s.yaml: retention.%s must be positive, got %d", id, key, *v)
		}
	}
	// The access grace: non-negative (0 = off legal), the global key's
	// own law (add-access-aware-retention).
	if pf.Retention.AccessGraceDays != nil && *pf.Retention.AccessGraceDays < 0 {
		return fmt.Errorf("config: projects/%s.yaml: retention.access_grace_days must be a non-negative integer (0 = off), got %d", id, *pf.Retention.AccessGraceDays)
	}
	for i, r := range pf.Attachments.Rules {
		if r.Pattern == "" {
			return fmt.Errorf("config: projects/%s.yaml: attachments.rules[%d].pattern is empty", id, i)
		}
		glob := r.Pattern
		for _, p := range []string{"attachment:", "type:", "case:"} {
			glob = strings.TrimPrefix(glob, p)
		}
		if _, err := path.Match(glob, ""); err != nil {
			return fmt.Errorf("config: projects/%s.yaml: attachments.rules[%d].pattern %q is not a valid glob: %w", id, i, r.Pattern, err)
		}
		if r.Keep && r.PurgeAfterDays != nil {
			return fmt.Errorf("config: projects/%s.yaml: attachments.rules[%d] sets both keep and purge_after_days", id, i)
		}
		if !r.Keep && r.PurgeAfterDays == nil {
			return fmt.Errorf("config: projects/%s.yaml: attachments.rules[%d] needs keep: true or purge_after_days", id, i)
		}
		if r.PurgeAfterDays != nil && *r.PurgeAfterDays <= 0 {
			return fmt.Errorf("config: projects/%s.yaml: attachments.rules[%d].purge_after_days must be positive", id, i)
		}
	}
	if pf.Storage.QuotaBytes != nil && *pf.Storage.QuotaBytes < 0 {
		return fmt.Errorf("config: projects/%s.yaml: storage.quota_bytes must be a non-negative integer (bytes), got %d", id, *pf.Storage.QuotaBytes)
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
	raw, err := os.ReadFile(path) //nolint:gosec // G304: the operator's configuration: a constant file name joined under the config dir the loader was handed (TESTORAMA_CONFIG_DIR) (fix-lint-gosec, R-LG-4)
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
		raw, rerr := os.ReadFile(path) //nolint:gosec // G122: the walk is the operator's own config dir (the directory the config manager was handed, TESTORAMA_CONFIG_DIR), which no network client writes; G304: path is the walk's own path under that root (fix-lint-gosec, R-LG-4, R-LG-5)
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

// --- projects.yaml (add-projects-as-config) --------------------------------------
//
// projects.yaml DECLARES projects — identity (id, name, description,
// space) and the repository pair (add-projects-config-repo-key): one file
// per dir, at most one `projects` key, strict everywhere (the dir's
// strict law), every refusal naming the file and the line (design §2,
// refusals L1..L14). The server applies the declarations to the
// database (internal/auth, design §3); this package only reads and
// validates. projects/<id>.yaml stays the per-project SETTINGS file and
// never a declaration.

// ProjectDeclaration is one projects.yaml entry. ID is the project's id
// AND slug (shown in full — the ULID display law names minted ids, and a
// declared project has none). Space is the declared space's slug or spc_
// id; "" and "general" both mean ungrouped. Repo is the declared
// repository pair, NORMALIZED by the repository law at the load (never
// the raw text) — nil when the key is absent or null: the entry makes
// no claim on the project's repository. Line is the entry's 1-based line
// in projects.yaml — every application refusal names it.
type ProjectDeclaration struct {
	ID          string
	Name        string
	Description string
	Space       string
	Repo        *repo.RepoRef
	Line        int
}

// projectsFileMax caps projects.yaml at one mebibyte (L12): the cap
// bounds the entry count and the decode, and the read stops there.
const projectsFileMax = 1 << 20

// projectNameMax / projectDescriptionMax mirror the explicit-create
// route's bounds (internal/server projectNameMax/projectDescriptionMax);
// the declared project is born under the same laws the route writes.
const (
	projectNameMax        = 128
	projectDescriptionMax = 1024
)

// readProjectsFileBounded reads projects.yaml capped at projectsFileMax+1
// bytes — an oversize file is refused (L12) without ever being held whole.
// Otherwise readIfExists's law verbatim: genuinely absent = ok=false;
// any other read failure is loud (L13, never a silent skip).
func readProjectsFileBounded(path string) ([]byte, bool, error) {
	f, err := os.Open(path) //nolint:gosec // G304: the operator's configuration: the constant file name projects.yaml joined under the config dir the loader was handed (TESTORAMA_CONFIG_DIR), read bounded and validated by loadProjectsFile (fix-lint-gosec, R-LG-4)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, false, nil
		}
		return nil, false, fmt.Errorf("config: projects.yaml unreadable: %w", err)
	}
	defer func() { _ = f.Close() }()
	raw, err := io.ReadAll(io.LimitReader(f, projectsFileMax+1))
	if err != nil {
		return nil, false, fmt.Errorf("config: projects.yaml unreadable: %w", err)
	}
	if len(raw) > projectsFileMax {
		return nil, false, fmt.Errorf("config: projects.yaml: line 1: %s", declaredTooLarge)
	}
	return raw, true, nil
}

// The refusal wordings (design §2's table, verbatim where pinned; the
// half-pair tail is fix-micro-2026-12-24-owner-defaults' ruling, the
// master's default recorded in the ledger — the owner reverses by word).
const (
	declaredIDGrammar = "id must be lowercase letters, digits and dashes (1-128) with a letter or a digit, and no dash at either end"
	declaredNoYAML    = "anchors, aliases and merge keys are not allowed in projects.yaml"
	declaredTooLarge  = "projects.yaml is larger than 1 MiB"
	declaredRepoShape = `repo must be a mapping whose "url" and "provider" are single values`
	// declaredRepoHalfPair is R1's answer in the file's own mouth (the
	// fix-micro-2026-12-24-owner-defaults ruling): the two keys named,
	// the truth that the file never removes a link — the removal's road
	// is the project's General settings or the API. The API route keeps
	// the law's one wording for the route (repo.ParseRepoAddress's R1):
	// one law, one wording per mouth.
	declaredRepoHalfPair = "set `url` and `provider` together; the file never removes a link (to remove one: the project's General settings or the API)"
	declaredSpaceLaw     = `space must be a space's slug, its spc_ id or "general"`
)

// yamlSyntaxLine extracts the decoder's own line from a yaml.v3 parse
// error ("yaml: line N: …") so a syntax fault keeps that line in the
// same `config: projects.yaml: line <N>:` prefix (design §2).
var yamlSyntaxLine = regexp.MustCompile(`yaml: line (\d+):`)

// spaceSlugShape matches a space slug as orgs.Slugify writes them
// (lowercase letters and digits, single interior dashes, neither end
// dashed, at most 64 bytes — the URL grammar the spaces store derives).
var spaceSlugShape = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// loadProjectsFile parses and validates projects.yaml's bytes into the
// declared projects, in file order. The document is decoded through a
// yaml.Node first and every anchor, alias and merge key is refused by
// its line (L11) before any entry is read — no alias is ever expanded;
// then each entry is validated strictly. An absent-file caller (an empty
// file) and a null document declare nothing; every fault answers an
// error shaped `config: projects.yaml: line <N>: <what>`, and for an
// entry `config: projects.yaml: line <N>: projects[<i>] (id "<id>"):
// <what>` with the 1-based ordinal (the id part omitted when the id is
// the fault).
func loadProjectsFile(raw []byte) ([]ProjectDeclaration, error) {
	if len(raw) > projectsFileMax {
		return nil, fmt.Errorf("config: projects.yaml: line 1: %s", declaredTooLarge)
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		// A YAML syntax fault keeps the decoder's own line in the same
		// prefix (the parse error's message carries "yaml: line N:").
		line := 1
		if m := yamlSyntaxLine.FindStringSubmatch(err.Error()); m != nil {
			if n, perr := strconv.Atoi(m[1]); perr == nil {
				line = n
			}
		}
		msg := strings.TrimPrefix(err.Error(), "yaml: ")
		return nil, fmt.Errorf("config: projects.yaml: line %d: %s", line, msg)
	}
	if doc.Kind == 0 {
		// An empty file declares nothing.
		return nil, nil
	}
	root := &doc
	if root.Kind == yaml.DocumentNode {
		if len(root.Content) == 0 {
			return nil, nil
		}
		root = root.Content[0]
	}
	if root.Tag == "!!null" {
		// A null document declares nothing.
		return nil, nil
	}
	if err := refuseDeclaredYAMLBombs(root); err != nil {
		return nil, err
	}
	if root.Kind != yaml.MappingNode {
		// L1: not a mapping (a scalar, a sequence).
		return nil, declaredLineErr(root.Line, `the file is a mapping with the one key "projects"`)
	}
	var seq *yaml.Node
	projectsKeyLine := 0
	for i := 0; i+1 < len(root.Content); i += 2 {
		k, v := root.Content[i], root.Content[i+1]
		if k.Value != "projects" {
			// L1: a top-level key other than projects.
			return nil, declaredLineErr(k.Line, fmt.Sprintf("unknown key %q", k.Value))
		}
		if projectsKeyLine != 0 {
			// The dir's strict law: a key met twice is refused, naming
			// both lines — last-wins would make the file the reader
			// sees and the file the server reads disagree.
			return nil, declaredLineErr(k.Line, fmt.Sprintf("key %q is written twice (first at line %d)", k.Value, projectsKeyLine))
		}
		projectsKeyLine = k.Line
		seq = v
	}
	if seq == nil || seq.Kind != yaml.SequenceNode {
		// L2: projects absent its value, null, a scalar or a mapping.
		return nil, declaredLineErr(root.Line, "projects must be a list")
	}
	out := make([]ProjectDeclaration, 0, len(seq.Content))
	firstIDLine := map[string]int{}
	firstNameLine := map[string]int{}
	for i, en := range seq.Content {
		ordinal := i + 1
		if en.Kind != yaml.MappingNode {
			// L3: the entry is not a mapping (no id can exist yet).
			return nil, fmt.Errorf("config: projects.yaml: line %d: projects[%d] must be a mapping", en.Line, ordinal)
		}
		d, err := decodeDeclaredEntry(en, ordinal, firstIDLine, firstNameLine)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, nil
}

// refuseDeclaredYAMLBombs walks the document node and refuses every
// anchor, alias and merge key by its line (L11) — before any entry is
// read, so no alias is ever expanded (design §7).
func refuseDeclaredYAMLBombs(n *yaml.Node) error {
	if n == nil {
		return nil
	}
	if n.Kind == yaml.AliasNode || (n.Kind != 0 && n.Anchor != "") {
		return declaredLineErr(n.Line, declaredNoYAML)
	}
	if n.Kind == yaml.MappingNode {
		for i := 0; i+1 < len(n.Content); i += 2 {
			k, v := n.Content[i], n.Content[i+1]
			if k.Value == "<<" || k.Tag == "!!merge" {
				return declaredLineErr(k.Line, declaredNoYAML)
			}
			if err := refuseDeclaredYAMLBombs(k); err != nil {
				return err
			}
			if err := refuseDeclaredYAMLBombs(v); err != nil {
				return err
			}
		}
		return nil
	}
	if n.Kind == yaml.SequenceNode {
		for _, c := range n.Content {
			if err := refuseDeclaredYAMLBombs(c); err != nil {
				return err
			}
		}
	}
	return nil
}

// declaredLineErr formats a file-level refusal (no entry ordinal).
func declaredLineErr(line int, what string) error {
	return fmt.Errorf("config: projects.yaml: line %d: %s", line, what)
}

// declaredEntryErr formats an entry refusal: `projects[<i>] (id "<id>"):`
// with the 1-based ordinal; the id part is omitted when empty or when the
// id itself is the fault (L4, L5-dup-id pass id="").
func declaredEntryErr(line, ordinal int, id, what string) error {
	if id == "" {
		return fmt.Errorf("config: projects.yaml: line %d: projects[%d]: %s", line, ordinal, what)
	}
	return fmt.Errorf("config: projects.yaml: line %d: projects[%d] (id %q): %s", line, ordinal, id, what)
}

// decodeDeclaredEntry validates one mapping entry (design §2's per-entry
// laws): the key set first (L8 unknown, L10 the repo pair), then id (L4),
// name (L6), description (L7) and space (L9), each naming the fault's own
// line, then the file-level duplicates (L5, naming the second writing's
// line and the first one). Values are trimmed as the create route trims.
func decodeDeclaredEntry(en *yaml.Node, ordinal int, firstIDLine, firstNameLine map[string]int) (ProjectDeclaration, error) {
	d := ProjectDeclaration{Line: en.Line}
	var idNode, nameNode, descNode, spaceNode *yaml.Node
	seenKeys := map[string]int{}
	for ki := 0; ki+1 < len(en.Content); ki += 2 {
		k, v := en.Content[ki], en.Content[ki+1]
		if prev, dup := seenKeys[k.Value]; dup {
			// The dir's strict law: a key met twice is refused, naming
			// both lines — last-wins would apply the second writing
			// where the reader of the Git file sees the first.
			return d, declaredEntryErr(k.Line, ordinal, d.partialID(idNode),
				fmt.Sprintf("key %q is written twice (first at line %d)", k.Value, prev))
		}
		seenKeys[k.Value] = k.Line
		switch k.Value {
		case "id":
			idNode = v
		case "name":
			nameNode = v
		case "description":
			descNode = v
		case "space":
			spaceNode = v
		case "repo":
			// L10 (add-projects-config-repo-key, design §2): the repository
			// pair, judged here — the mapping's shape, then the law. A null
			// `repo:` is no value (no claim). The id part of the prefix is
			// the id the key walk has met so far.
			ref, err := decodeDeclaredRepo(k, v, ordinal, d.partialID(idNode))
			if err != nil {
				return d, err
			}
			d.Repo = ref
		default:
			// L8: a key outside the five. The list names `repo` since
			// add-projects-config-repo-key (the file's own key order).
			return d, declaredEntryErr(k.Line, ordinal, d.partialID(idNode),
				fmt.Sprintf("unknown key %q (id, name, description, space, repo)", k.Value))
		}
	}
	// L4: id present, a scalar, and a fixed point of the project-id
	// derivation (slugifyProjectID's grammar). The id is the fault: no
	// id part in the prefix.
	id, ok := scalarDeclaredValue(idNode)
	if !ok || !validDeclaredProjectID(id) {
		return d, declaredEntryErr(en.Line, ordinal, "", declaredIDGrammar)
	}
	d.ID = id
	if prev, dup := firstIDLine[d.ID]; dup {
		return d, declaredEntryErr(idNode.Line, ordinal, "", // the id is the fault: omitted
			fmt.Sprintf("id %q is declared twice (first at line %d)", d.ID, prev))
	}
	firstIDLine[d.ID] = idNode.Line
	// L6: name present, a scalar, the create route's bounds (trimmed as
	// the route trims; no NUL, CR or LF).
	name, ok := scalarDeclaredValue(nameNode)
	if !ok {
		return d, declaredEntryErr(en.Line, ordinal, d.ID, "name must be 1-128 characters")
	}
	name = strings.TrimSpace(name)
	if name == "" || len(name) > projectNameMax {
		return d, declaredEntryErr(en.Line, ordinal, d.ID, "name must be 1-128 characters")
	}
	if strings.ContainsAny(name, "\x00\r\n") {
		return d, declaredEntryErr(en.Line, ordinal, d.ID, "name must not contain control characters")
	}
	d.Name = name
	if prev, dup := firstNameLine[d.Name]; dup {
		return d, declaredEntryErr(nameNode.Line, ordinal, d.ID,
			fmt.Sprintf("name %q is declared twice (first at line %d)", d.Name, prev))
	}
	firstNameLine[d.Name] = nameNode.Line
	// L7: description optional, at most 1024 bytes, no NUL (a NUL no
	// text column takes); CR and LF are the route's to accept (a YAML
	// block scalar is a description's natural spelling). A null scalar
	// reads as no value: the description is omitted, exactly as the
	// route's own JSON null is (D2's cure — never its literal text).
	if descNode != nil && !isDeclaredNull(descNode) {
		desc, ok := scalarDeclaredValue(descNode)
		if !ok {
			return d, declaredEntryErr(en.Line, ordinal, d.ID, "description must be at most 1024 characters")
		}
		desc = strings.TrimSpace(desc)
		if len(desc) > projectDescriptionMax {
			return d, declaredEntryErr(en.Line, ordinal, d.ID, "description must be at most 1024 characters")
		}
		if strings.ContainsRune(desc, '\x00') {
			return d, declaredEntryErr(en.Line, ordinal, d.ID, "description must not contain NUL characters")
		}
		d.Description = desc
	}
	// L9: space optional — a space slug (orgs.Slugify's grammar, at most
	// 64 bytes), a spc_ id, or the reserved "general" (the explicit
	// ungrouped spelling; the push parameter's precedent). A null scalar
	// reads as no value: the space is absent — ungrouped (D2's cure).
	if spaceNode != nil && !isDeclaredNull(spaceNode) {
		space, ok := scalarDeclaredValue(spaceNode)
		if !ok || !validDeclaredSpace(space) {
			return d, declaredEntryErr(en.Line, ordinal, d.ID, declaredSpaceLaw)
		}
		d.Space = space
	}
	return d, nil
}

// decodeDeclaredRepo judges one entry's `repo` value (add-projects-
// config-repo-key, design §2's L10a..L10c): the repository pair as a
// mapping of exactly `url` and `provider`, both required, judged by the
// repository law (repo.ParseRepoAddress) with the parser's NORMALIZED
// answer carried — never the raw text. id is the entry's id as the key
// walk has met it ("" when it has not). A null `repo:` reads as no
// value: nil, no claim.
//
// The refusals, each naming the FAULTING KEY's line:
//
//	L10a  `repo` not a mapping, or `url` / `provider` not a scalar — the
//	      `repo` key's line, the loader's own words;
//	L10b  an unknown key, or a key written twice — that key's line, the
//	      dir's strict words;
//	L10c  the pair the law refuses — `repo: ` + the law's message and
//	      guidance verbatim, at the `url` key's line for R2 to R11 and
//	      the `provider` key's for R12 and R13. R1, the half pair (one
//	      key absent, null or empty — a null reads as absent, so the
//	      half-pair law answers), is the exception: the FILE's own tail
//	      at the `repo` key's line (fix-micro-2026-12-24-owner-defaults:
//	      the two keys named, the file never removes a link; the API
//	      route keeps the law's route wording).
func decodeDeclaredRepo(k, v *yaml.Node, ordinal int, id string) (*repo.RepoRef, error) {
	if isDeclaredNull(v) {
		// `repo:` with an empty value, null, ~, Null, NULL: no value.
		return nil, nil
	}
	if v.Kind != yaml.MappingNode {
		// L10a: a scalar ("" included) or a sequence.
		return nil, declaredEntryErr(k.Line, ordinal, id, declaredRepoShape)
	}
	var urlNode, providerNode *yaml.Node
	seenKeys := map[string]int{}
	for i := 0; i+1 < len(v.Content); i += 2 {
		ik, iv := v.Content[i], v.Content[i+1]
		if prev, dup := seenKeys[ik.Value]; dup {
			// L10b: the dir's strict law inside the mapping too.
			return nil, declaredEntryErr(ik.Line, ordinal, id,
				fmt.Sprintf("key %q is written twice (first at line %d)", ik.Value, prev))
		}
		seenKeys[ik.Value] = ik.Line
		switch ik.Value {
		case "url":
			urlNode = iv
		case "provider":
			providerNode = iv
		default:
			// L10b: a key outside the two.
			return nil, declaredEntryErr(ik.Line, ordinal, id,
				fmt.Sprintf("unknown key %q (url, provider)", ik.Value))
		}
	}
	// L10a: `url` / `provider` not a single value. (A null is a scalar:
	// it reads as absent below, and the half-pair law answers.)
	if (urlNode != nil && urlNode.Kind != yaml.ScalarNode) || (providerNode != nil && providerNode.Kind != yaml.ScalarNode) {
		return nil, declaredEntryErr(k.Line, ordinal, id, declaredRepoShape)
	}
	url, _ := scalarDeclaredValue(urlNode)           // "" when absent or null
	provider, _ := scalarDeclaredValue(providerNode) // "" when absent or null
	// The loader trims the address as the parser does and judges the
	// provider exactly (R12: never trimmed, never derived).
	url = strings.TrimSpace(url)
	if url == "" || provider == "" {
		// R1 — the half pair, or both empty, or the empty mapping: the
		// file's own tail, at the `repo` key's line (the file never
		// removes a link; the API route keeps the law's route wording).
		return nil, declaredEntryErr(k.Line, ordinal, id, "repo: "+declaredRepoHalfPair)
	}
	ref, refusal := repo.ParseRepoAddress(url, provider)
	if refusal == nil {
		return &ref, nil
	}
	// L10c: R2 to R13 — the law's message and guidance verbatim, at the
	// faulting key's line: the address's (R2..R11) or the provider's
	// (R12, R13).
	line := urlNode.Line
	if repoFaultIsProvider(url) {
		line = providerNode.Line
	}
	return nil, declaredEntryErr(line, ordinal, id, "repo: "+refusal.Error())
}

// repoFaultIsProvider reports whether a refusal of (url, provider) that
// is not R1 is the PROVIDER's (R12, R13) rather than the address's own
// (R2..R11): the address alone passes the law under at least one of the
// two providers. R12 cannot refuse either probe (both are the two
// providers) and R13 refuses at most one of them (a known host
// contradicts one provider, never both) — so a probe pair that both
// refuse is the address's own fault, whatever the provider says. The
// law's own order stands: a refused address answers before a refused
// provider.
func repoFaultIsProvider(url string) bool {
	_, a := repo.ParseRepoAddress(url, "gitlab")
	_, b := repo.ParseRepoAddress(url, "github")
	return a == nil || b == nil
}

// partialID is the entry's id value as written (best-effort) for the
// prefix of a refusal whose fault is another key: the key walk meets the
// id node only when it precedes the faulting key, so the prefix omits
// the id when it does not.
func (ProjectDeclaration) partialID(idNode *yaml.Node) string {
	id, ok := scalarDeclaredValue(idNode)
	if !ok {
		return ""
	}
	return id
}

// scalarDeclaredValue returns the node's scalar value (ok=false for a
// mapping or sequence where a scalar was wanted — the field's own
// refusal; aliases were refused before any entry was decoded). A
// !!null scalar is NO VALUE, never its literal text (D2's cure: yaml.v3
// keeps `null`/`~`/`Null`/`NULL` and the empty value in Node.Value and
// marks the node !!null) — so ok=false and the field's own law applies
// (L4 for id, L6 for name; description and space skip a null node above
// and read as omitted).
func scalarDeclaredValue(n *yaml.Node) (string, bool) {
	if n == nil || n.Kind != yaml.ScalarNode || isDeclaredNull(n) {
		return "", false
	}
	return n.Value, true
}

// isDeclaredNull reports whether the node is YAML null in any spelling
// (null/Null/NULL/~ and the empty value all resolve to !!null).
func isDeclaredNull(n *yaml.Node) bool {
	return n != nil && n.Kind == yaml.ScalarNode && n.Tag == "!!null"
}

// validDeclaredProjectID reports whether id is a fixed point of the
// project-id derivation: lowercase letters, digits and dashes only, no
// dash at either end, at least one letter or digit, at most 128 bytes —
// the grammar slugifyProjectID (internal/server) derives create-route
// ids through, mirrored here because internal/config cannot import
// internal/server. The accepted forms pin pins the equality at both
// ends (internal/server's route refuses a name whose derivation would
// disagree with this grammar).
func validDeclaredProjectID(id string) bool {
	return id != "" && len(id) <= projectNameMax && id == slugifyProjectIDShape(id)
}

// slugifyProjectIDShape is slugifyProjectID's algorithm (lowercase,
// every character outside [a-z0-9-] becomes a dash, ends trimmed).
func slugifyProjectIDShape(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			b.WriteRune(r)
		} else {
			b.WriteByte('-')
		}
	}
	return strings.Trim(b.String(), "-")
}

// validDeclaredSpace reports whether space names a space the way the
// push parameter and the admin routes spell one: the reserved
// "general" (the explicit ungrouped spelling), a space's spc_ id, or a
// slug as orgs.Slugify writes them (at most 64 bytes).
func validDeclaredSpace(space string) bool {
	switch {
	case space == orgs.GeneralSegment:
		return true
	case model.IDKind(space) == model.PrefixSpace:
		return true
	default:
		return len(space) <= 64 && spaceSlugShape.MatchString(space)
	}
}
