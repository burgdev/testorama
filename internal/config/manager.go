package config

import (
	"context"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/fsnotify/fsnotify"
)

// Manager owns the precedence chain (spec 09 + add-config-file):
//
//	defaults  <  config file (testorama.toml)  <  config dir (git, YAML)  <
//	env (TESTORAMA_*)  <  DB runtime overrides
//
// The config file is folded into the env view by FromEnv (defaults <
// file < env, file boot-time only); the dir overlays above it. It holds the current effective snapshot atomically, hot-reloads the
// config dir (fsnotify + polling fallback), keeps the LAST GOOD snapshot
// when a reload fails validation (alarm recorded, never half-applied), and
// freezes boot-critical keys (db, storage, auth, base_url, listeners) at
// their startup values — changes to them are validated and flagged
// pending-restart, applied only after a restart.
type Manager struct {
	mu        sync.Mutex
	dirPath   string
	env       *Config // FromEnv result (defaults + env, EnvSet marks the env layer)
	boot      *Config // startup-resolved values of boot-critical keys (frozen)
	snap      atomic.Pointer[Snapshot]
	overrides OverridesReader
	onReload  []func(old, fresh *Snapshot) // audit/alarm hooks (server + serve wire their own)
	log       *slog.Logger
	stop      chan struct{}
	stopOnce  sync.Once
}

// OverridesReader supplies DB runtime overrides ("config.*" settings).
type OverridesReader interface {
	ListConfigOverrides(ctx context.Context) (map[string]string, error)
}

// Snapshot is one resolution of the whole chain.
type Snapshot struct {
	Dir *DirConfig // nil when no config dir is configured
	Eff *Config    // effective config (hot fields live, boot fields frozen)
	// Sources maps overlay-relevant key paths to their winning layer
	// ("default" | "file" | "dir" | "env" | "db").
	Sources map[string]string
	// PendingBoot lists boot-critical dir changes validated but waiting for
	// a restart ("auth.mode: keys → none").
	PendingBoot []string
	LoadedAt    time.Time
	// Err is the LAST-GOOD alarm: set when the newest reload attempt was
	// rejected and this snapshot is the retained last-good state.
	Err error
}

// NewManager resolves the chain once at startup. env is the FromEnv
// result; dirPath may be "" (env-only). overrides may be nil.
func NewManager(env *Config, dirPath string, overrides OverridesReader) (*Manager, error) {
	m := &Manager{dirPath: dirPath, env: env, overrides: overrides,
		log: slog.Default(), stop: make(chan struct{})}
	snap, err := m.resolve()
	if err != nil {
		return nil, err
	}
	m.snap.Store(snap)
	m.boot = bootCriticalFrom(snap.Eff)
	return m, nil
}

// Current returns the live snapshot (last good).
func (m *Manager) Current() *Snapshot { return m.snap.Load() }

// Effective returns the effective Config (hot fields readable per request).
func (m *Manager) Effective() *Config {
	if s := m.snap.Load(); s != nil {
		return s.Eff
	}
	return m.env
}

// OnReload registers a hook fired after every reload attempt; fresh.Err
// distinguishes a rejected reload (last-good retained) from an applied
// one. Hooks may be registered by several layers (the server's ops alarm,
// serve's audit writer) — all fire, in registration order.
func (m *Manager) OnReload(fn func(old, fresh *Snapshot)) { m.onReload = append(m.onReload, fn) }

// SetOverrides attaches the DB override reader (settings service) once the
// database is up, and re-resolves synchronously so the first request sees
// the full chain.
func (m *Manager) SetOverrides(r OverridesReader) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.overrides = r
	snap, err := m.resolve()
	if err != nil {
		return err
	}
	m.snap.Store(snap)
	return nil
}

// Reload re-reads and re-validates the config dir. On success the new
// snapshot swaps in; on failure the last good snapshot is retained and its
// Err is set to the rejection (the alarm). Boot-critical changes never
// mutate the running process — they land in PendingBoot.
func (m *Manager) Reload() (*Snapshot, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	prev := m.snap.Load()
	snap, err := m.resolve()
	if err != nil {
		// LAST GOOD retention: keep serving, mark the alarm (spec 09
		// failure modes — never a half-applied config).
		alarmed := *prev
		alarmed.Err = err
		alarmed.LoadedAt = time.Now().UTC()
		m.snap.Store(&alarmed)
		m.fireReload(prev, &alarmed)
		m.log.Error("config: reload rejected; keeping last good", "err", err.Error())
		return &alarmed, err
	}
	m.snap.Store(snap)
	m.fireReload(prev, snap)
	return snap, nil
}

func (m *Manager) fireReload(old, fresh *Snapshot) {
	for _, fn := range m.onReload {
		fn(old, fresh)
	}
}

// resolve builds a fresh snapshot from defaults+env+dir+DB overrides.
func (m *Manager) resolve() (*Snapshot, error) {
	snap := &Snapshot{Sources: map[string]string{}, LoadedAt: time.Now().UTC()}
	if m.dirPath != "" {
		dir, err := LoadDir(m.dirPath)
		if err != nil {
			return nil, err
		}
		snap.Dir = dir
	}
	eff, sources := applyDir(m.env, snap.Dir)
	eff = applyImportsDir(eff, snap.Dir)
	if snap.Dir != nil && snap.Dir.Imports != nil && snap.Dir.Imports.AllowPrivateHosts != nil {
		sources["imports.allow_private_hosts"] = "dir" // dir-only imports.yaml knob
	}
	snap.Eff, snap.Sources = eff, sources

	// DB runtime overrides (top of the chain, "config.*" settings rows).
	if m.overrides != nil {
		if ov, err := m.overrides.ListConfigOverrides(context.Background()); err != nil {
			m.log.Error("config: db overrides unreadable", "err", err.Error())
		} else {
			applyDBOverrides(eff, ov, sources)
		}
	}

	// Boot-critical freeze + pending-restart diff (spec 09: db, storage,
	// auth mode, base_url, listeners apply only after restart).
	if m.boot != nil {
		freezeBoot(eff, m.boot)
		snap.PendingBoot = pendingBoot(eff, snap.Dir, m.dirPath)
	}
	return snap, nil
}

// applyDir overlays dir values for keys the environment did not set
// (env wins over dir — spec 09 precedence).
func applyDir(env *Config, dir *DirConfig) (*Config, map[string]string) {
	eff := *env
	sources := map[string]string{}
	for _, k := range envKeys {
		if env.EnvSet[k] {
			sources[envKeyPath(k)] = "env"
		}
	}
	set := func(path string, fromEnv bool, apply func()) {
		if !fromEnv {
			apply()
			sources[path] = "dir"
		} else {
			sources[path] = "env"
		}
	}
	if dir == nil || dir.Base == nil {
		for p := range sources {
			if sources[p] == "" {
				sources[p] = "default"
			}
		}
		return &eff, markDefaults(env, sources)
	}
	b := dir.Base
	if b.BaseURL != "" {
		set("base_url", env.EnvSet["TESTORAMA_BASE_URL"], func() { eff.BaseURL = b.BaseURL })
	}
	if b.DB != "" {
		set("db", env.EnvSet["TESTORAMA_DB"], func() { eff.DBURL = b.DB })
	}
	if b.Storage != "" {
		set("storage", env.EnvSet["TESTORAMA_STORAGE"], func() { eff.StorageURL = b.Storage })
	}
	if b.StorageCold != "" {
		set("storage_cold", env.EnvSet["TESTORAMA_STORAGE_COLD"], func() { eff.StorageColdURL = b.StorageCold })
	}
	if b.Auth.Mode != "" {
		set("auth.mode", env.EnvSet["TESTORAMA_AUTH"], func() { eff.AuthMode = b.Auth.Mode })
	}
	if b.Auth.AdminToken != "" {
		set("auth.admin_token", env.EnvSet["TESTORAMA_ADMIN_TOKEN"], func() { eff.AdminToken = b.Auth.AdminToken })
	}
	if b.Auth.KeyPepper != "" {
		set("auth.key_pepper", env.EnvSet["TESTORAMA_KEY_PEPPER"], func() { eff.KeyPepper = b.Auth.KeyPepper })
	}
	if b.Auth.AnonymousRead != nil {
		// Only the dir's OWN value labels "dir" — a dir that omits the
		// key falls through to file/default attribution (markDefaults).
		set("auth.anonymous_read", false, func() {
			eff.AnonymousRead = *b.Auth.AnonymousRead
		})
	}
	if b.Auth.InsecureBind != nil {
		set("auth.insecure_bind", env.EnvSet["TESTORAMA_AUTH_INSECURE_BIND"], func() {
			eff.InsecureBind = *b.Auth.InsecureBind
		})
	}
	// trusted_proxies (add-tls): HOT overlay — the server swaps its live
	// ProxyTrust on reload (server reload hook), so the dir list takes
	// effect without a restart. Env still wins (container pinning).
	if b.TrustedProxies != nil {
		set("trusted_proxies", env.EnvSet["TESTORAMA_TRUSTED_PROXIES"], func() {
			eff.TrustedProxies = b.TrustedProxies
		})
	}
	if b.Limits.MaxBodyMB != nil {
		set("limits.max_body_mb", env.EnvSet["TESTORAMA_MAX_BODY"], func() {
			eff.Limits.MaxBodyBytes = int64(*b.Limits.MaxBodyMB) << 20
		})
	}
	if b.Limits.MaxFileMB != nil {
		set("limits.max_file_mb", env.EnvSet["TESTORAMA_MAX_FILE"], func() {
			eff.Limits.MaxFileBytes = int64(*b.Limits.MaxFileMB) << 20
		})
	}
	if b.Limits.MaxParts != nil {
		set("limits.max_multipart_parts", env.EnvSet["TESTORAMA_MAX_PARTS"], func() {
			eff.Limits.MaxMultipartParts = int64(*b.Limits.MaxParts)
		})
	}
	if b.Limits.ZipBombFactor != nil {
		set("limits.zip_bomb_factor", env.EnvSet["TESTORAMA_ZIP_FACTOR"], func() {
			eff.Limits.ZipBombFactor = int64(*b.Limits.ZipBombFactor)
		})
	}
	if b.Limits.MaxBatchFiles != nil {
		set("limits.max_batch_files", env.EnvSet["TESTORAMA_MAX_BATCH_FILES"], func() {
			eff.Limits.MaxBatchFiles = *b.Limits.MaxBatchFiles
		})
	}
	if b.Limits.PackCeilingKB != nil {
		set("limits.pack_ceiling_kb", env.EnvSet["TESTORAMA_PACK_CEILING_KB"], func() {
			eff.Limits.PackCeilingKB = *b.Limits.PackCeilingKB
		})
	}
	return &eff, markDefaults(env, sources)
}

// applyImportsDir overlays imports.yaml (add-remote-import D3): the hot
// knobs (allow_private_hosts — the caps stay TOML/boot) and the credential
// store (dir-only by construction: no TOML fields, no env vars, never the
// API). Runs for every dir snapshot, including dir.Base == nil — the
// imports file is independent of testorama.yaml.
func applyImportsDir(eff *Config, dir *DirConfig) *Config {
	if dir == nil || dir.Imports == nil {
		return eff
	}
	if dir.Imports.AllowPrivateHosts != nil {
		eff.Imports.AllowPrivateHosts = *dir.Imports.AllowPrivateHosts
	}
	return eff
}

// markDefaults labels unset overlay keys with their lowest layer —
// "file" when testorama.toml provided the value, "default" otherwise
// (visibility for status/export; keys not in the map are simply not
// overlay-relevant).
func markDefaults(env *Config, sources map[string]string) map[string]string {
	for _, k := range envKeys {
		p := envKeyPath(k)
		if _, ok := sources[p]; !ok {
			if env.FileSet[k] {
				sources[p] = "file"
			} else {
				sources[p] = "default"
			}
		}
	}
	// auth.anonymous_read has no env var (file/dir parity knob — not in
	// envKeys), so the file layer records it path-keyed in FileSet.
	if _, ok := sources["auth.anonymous_read"]; !ok {
		if env.FileSet["auth.anonymous_read"] {
			sources["auth.anonymous_read"] = "file"
		} else {
			sources["auth.anonymous_read"] = "default"
		}
	}
	// imports.* knobs (add-remote-import): no env vars; the file layer
	// records them path-keyed, and applyDir below overlays the dir layer
	// (imports.yaml) on top when the file did not set them.
	for _, p := range importsKeyPaths {
		if _, ok := sources[p]; !ok {
			if env.FileSet[p] {
				sources[p] = "file"
			} else {
				sources[p] = "default"
			}
		}
	}
	return sources
}

// importsKeyPaths are the overlay-relevant imports.* paths (file + dir
// layers; env vars do not exist for them — credentials are dir-only).
var importsKeyPaths = []string{
	"imports.allow_private_hosts", "imports.ref_salt_url", "imports.max_attachment_mb",
	"imports.max_file_mb", "imports.max_total_mb", "imports.max_files",
	"imports.request_timeout",
}

// bootCriticalFrom extracts the frozen startup values.
func bootCriticalFrom(c *Config) *Config {
	frozen := *c
	return &frozen
}

// freezeBoot restores the startup values for boot-critical keys so a
// reload can never re-point the running process at another DB/storage/auth.
func freezeBoot(eff *Config, boot *Config) {
	eff.DBURL = boot.DBURL
	eff.StorageURL = boot.StorageURL
	eff.StorageColdURL = boot.StorageColdURL
	eff.AuthMode = boot.AuthMode
	eff.AdminToken = boot.AdminToken
	eff.KeyPepper = boot.KeyPepper
	eff.BaseURL = boot.BaseURL
}

// pendingBoot diffs the dir's boot-critical values against the running
// boot values and lists them for status/doctor ("auth.mode: keys → none").
func pendingBoot(boot *Config, dir *DirConfig, dirPath string) []string {
	if dir == nil || dir.Base == nil {
		return nil
	}
	b := dir.Base
	var out []string
	add := func(path, want, have string) {
		if want != "" && want != have {
			out = append(out, path+": "+have+" → "+want+" (restart to apply)")
		}
	}
	add("db", b.DB, boot.DBURL)
	add("storage", b.Storage, boot.StorageURL)
	add("storage_cold", b.StorageCold, boot.StorageColdURL)
	add("auth.mode", b.Auth.Mode, boot.AuthMode)
	add("base_url", b.BaseURL, boot.BaseURL)
	return out
}

// dbOverrideRegistry is the closed set of DB-overridable key paths (spec 09
// phasing: DB-override marking is M1 — M0 ships the mechanism for limits).
var dbOverrideRegistry = map[string]func(c *Config, v int64){
	"limits.max_body_mb":     func(c *Config, v int64) { c.Limits.MaxBodyBytes = v << 20 },
	"limits.max_file_mb":     func(c *Config, v int64) { c.Limits.MaxFileBytes = v << 20 },
	"limits.max_batch_files": func(c *Config, v int64) { c.Limits.MaxBatchFiles = int(v) },
}

func applyDBOverrides(eff *Config, overrides map[string]string, sources map[string]string) {
	for path, raw := range overrides {
		apply, ok := dbOverrideRegistry[path]
		if !ok {
			continue // unknown override keys are ignored, not fatal (import rule)
		}
		var v int64
		if _, err := fmtSscan(raw, &v); err != nil || v <= 0 {
			continue
		}
		apply(eff, v)
		sources[path] = "db"
	}
}

// fmtSscan is a tiny indirection so tests can stub parsing failures.
var fmtSscan = func(raw string, v *int64) (int, error) {
	return sscan(raw, v)
}

// StartWatching turns on hot reload: fsnotify on the dir (+ projects/ and
// the file set) with a polling fallback — fsnotify events can be lost on
// network filesystems (spec 05 hazards), so mtimes+sizes are fingerprinted
// on an interval regardless. Debounced: editors write in bursts.
func (m *Manager) StartWatching(pollInterval time.Duration) {
	if m.dirPath == "" {
		return
	}
	debounce := time.NewTimer(time.Hour)
	debounce.Stop()
	var mu sync.Mutex
	pending := false
	trigger := func() {
		mu.Lock()
		defer mu.Unlock()
		// First change arms the timer; further changes inside the window do
		// NOT extend it — a chatty poll (fingerprint still differing while
		// the reload is pending) would otherwise starve the reload forever.
		if !pending {
			pending = true
			debounce.Reset(250 * time.Millisecond)
		}
	}
	go func() {
		w, err := fsnotify.NewWatcher()
		if err != nil {
			m.log.Warn("config: fsnotify unavailable; polling only", "err", err.Error())
			w = nil
		} else {
			_ = w.Add(m.dirPath)
			_ = w.Add(m.dirPath + "/projects")
			go func() {
				for {
					select {
					case <-m.stop:
						_ = w.Close()
						return
					case _, ok := <-w.Events:
						if !ok {
							return
						}
						trigger()
					case err, ok := <-w.Errors:
						if !ok {
							return
						}
						m.log.Warn("config: watch error", "err", err.Error())
					}
				}
			}()
		}
		last := DirFingerprint(m.dirPath)
		tick := time.NewTicker(pollInterval)
		defer tick.Stop()
		for {
			select {
			case <-m.stop:
				return
			case <-debounce.C:
				mu.Lock()
				pending = false
				debounce.Stop()
				mu.Unlock()
				if fp := DirFingerprint(m.dirPath); fp != last {
					last = fp
					if _, err := m.Reload(); err == nil {
						m.log.Info("config: hot reload applied")
					}
					// Reload() already logged the rejection + alarm.
				}
			case <-tick.C:
				// Polling fallback (spec 05 hazards): fsnotify events can be
				// lost on network filesystems — the mtime/content fingerprint
				// catches those. NEVER advance `last` here: the debounced
				// reload owns the baseline (advancing early would swallow the
				// change it is about to detect).
				if DirFingerprint(m.dirPath) != last {
					trigger()
				}
			}
		}
	}()
}

// Stop ends watching (server shutdown; tests).
func (m *Manager) Stop() { m.stopOnce.Do(func() { close(m.stop) }) }

func envKeyPath(envVar string) string {
	switch envVar {
	case "TESTORAMA_ADDR":
		return "addr"
	case "TESTORAMA_TRUSTED_PROXIES":
		return "trusted_proxies"
	case "TESTORAMA_DB":
		return "db"
	case "TESTORAMA_STORAGE":
		return "storage"
	case "TESTORAMA_STORAGE_COLD":
		return "storage_cold"
	case "TESTORAMA_AUTH":
		return "auth.mode"
	case "TESTORAMA_ADMIN_TOKEN":
		return "auth.admin_token"
	case "TESTORAMA_KEY_PEPPER":
		return "auth.key_pepper"
	case "TESTORAMA_BASE_URL":
		return "base_url"
	case "TESTORAMA_MAX_BODY":
		return "limits.max_body_mb"
	case "TESTORAMA_MAX_FILE":
		return "limits.max_file_mb"
	case "TESTORAMA_MAX_PARTS":
		return "limits.max_multipart_parts"
	case "TESTORAMA_ZIP_FACTOR":
		return "limits.zip_bomb_factor"
	case "TESTORAMA_PACK_CEILING_KB":
		return "limits.pack_ceiling_kb"
	case "TESTORAMA_API_VERSION":
		return "api_version"
	}
	return envVar
}

// sscan parses an int without importing fmt at call sites.
func sscan(raw string, v *int64) (int, error) {
	n := 0
	sign := int64(1)
	for i, c := range raw {
		switch {
		case i == 0 && c == '-':
			sign = -1
		case c >= '0' && c <= '9':
			*v = *v*10 + int64(c-'0')
			n++
		default:
			return 0, errParse
		}
	}
	if n == 0 {
		return 0, errParse
	}
	*v *= sign
	return n, nil
}

var errParse = &parseError{}

type parseError struct{}

func (*parseError) Error() string { return "not an integer" }
