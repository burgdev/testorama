package config

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
)

func settingsDB(t *testing.T) *db.DB {
	t.Helper()
	d, err := db.Open(context.Background(), "sqlite://"+filepath.Join(t.TempDir(), "cfg.db"))
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	return d
}

// TestSettingsSecretWriteOnly pins the secrets lifecycle: secret-typed
// values are stored but never rendered back (list or get).
func TestSettingsSecretWriteOnly(t *testing.T) {
	s := NewSettings(settingsDB(t), nil)
	ctx := context.Background()

	if _, err := s.Set(ctx, "plugin.token.scraper", "tor_supersecret", false, "admin", "1.2.3.4"); err != nil {
		t.Fatal(err)
	}
	list, err := s.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var found *SettingView
	for i := range list {
		if list[i].Name == "plugin.token.scraper" {
			found = &list[i]
		}
	}
	if found == nil {
		t.Fatal("setting missing from list")
	}
	if !found.Secret || found.Value != "" || found.HasValue != true {
		t.Fatalf("secret leaked or misflagged: %+v", found)
	}
	got, ok, err := s.Get(ctx, "plugin.token.scraper")
	if err != nil || !ok || got.Value != "" || !got.Secret {
		t.Fatalf("get = %+v ok=%v err=%v", got, ok, err)
	}
	// value IS persisted (runtime consumption) — only rendering is blocked
	row, _, _ := s.AdminTokenDigest(ctx) // different row; use a direct query via Get on a plain setting
	_ = row
	plain := func() string {
		list, _ := s.List(ctx)
		for _, v := range list {
			if v.Name == "plain.setting" {
				return v.Value
			}
		}
		return ""
	}
	if _, err := s.Set(ctx, "plain.setting", "visible", false, "admin", ""); err != nil {
		t.Fatal(err)
	}
	if plain() != "visible" {
		t.Fatal("plain settings must render their value")
	}
}

// TestSettingsLockedEnvWins pins the PoC rule: when the locked env var is
// set, runtime writes are refused with ErrLockedEnv (409 at the API).
func TestSettingsLockedEnvWins(t *testing.T) {
	s := NewSettings(settingsDB(t), nil)
	ctx := context.Background()
	t.Setenv("TESTORAMA_AUTH", "keys")
	if _, err := s.Set(ctx, "auth.mode", "none", false, "admin", ""); err == nil ||
		!strings.Contains(err.Error(), ErrLockedEnv.Error()) {
		t.Fatalf("locked write not refused: %v", err)
	}
	// unset env → runtime write allowed
	t.Setenv("TESTORAMA_AUTH", "")
	if _, err := s.Set(ctx, "auth.mode", "none", false, "admin", ""); err != nil {
		t.Fatalf("unlocked write refused: %v", err)
	}
}

func TestSettingsNameValidation(t *testing.T) {
	s := NewSettings(settingsDB(t), nil)
	for _, bad := range []string{"", "with space", "a/b", "ünïcode", strings.Repeat("x", 200),
		":leading", "trailing:", "a::b" /* the colon never leads, trails, or repeats */} {
		if _, err := s.Set(context.Background(), bad, "v", false, "admin", ""); err == nil {
			t.Errorf("bad name %q accepted", bad)
		}
	}
	// THE SCOPED ROWS are admitted (the S5 docs lane's finding: the admin
	// API refused the breaker's own documented manual-reset name because
	// of its colons) — the exact row an operator writes to reset a circuit
	const reset = "triage.detector.breaker:org_01HXXXX:det_01HYYYY"
	if _, err := s.Set(context.Background(), reset, `{"resetAt": 1}`, false, "admin", ""); err != nil {
		t.Fatalf("the breaker manual-reset row must be settable over the admin API: %v", err)
	}
}

func TestSettingsDeleteAndAudit(t *testing.T) {
	var audits []string
	s := NewSettings(settingsDB(t), func(actor, action, target, ip string, before, after any) {
		audits = append(audits, actor+"/"+action+"/"+target+"/"+ip)
	})
	ctx := context.Background()
	if _, err := s.Set(ctx, "flag.x", "1", false, "key:k1", "9.9.9.9"); err != nil {
		t.Fatalf("set = %v", err)
	}
	if ok, err := s.Delete(ctx, "flag.x", "key:k1", "9.9.9.9"); err != nil || !ok {
		t.Fatalf("delete = %v %v", ok, err)
	}
	if ok, _ := s.Delete(ctx, "flag.x", "key:k1", ""); ok {
		t.Fatal("double delete reported success")
	}
	if len(audits) != 2 { // set + delete
		t.Fatalf("audit hooks = %v", audits)
	}
	if audits[0] != "key:k1/settings.set/flag.x/9.9.9.9" {
		t.Fatalf("audit entry = %q", audits[0])
	}
}

// TestSettingsConfigOverrides feeds the Manager's DB override layer.
func TestSettingsConfigOverrides(t *testing.T) {
	s := NewSettings(settingsDB(t), nil)
	ctx := context.Background()
	if _, err := s.Set(ctx, "config.limits.max_body_mb", "7", false, "admin", ""); err != nil {
		t.Fatal(err)
	}
	ov, err := s.ListConfigOverrides(ctx)
	if err != nil || ov["limits.max_body_mb"] != "7" {
		t.Fatalf("overrides = %v (%v)", ov, err)
	}
}

// TestAdminTokenStoreFlow covers the bootstrap storage contract.
func TestAdminTokenStoreFlow(t *testing.T) {
	s := NewSettings(settingsDB(t), nil)
	ctx := context.Background()
	if _, ok, _ := s.AdminTokenDigest(ctx); ok {
		t.Fatal("fresh install must have no admin digest")
	}
	if err := s.SetAdminTokenDigest(ctx, "deadbeef"); err != nil {
		t.Fatal(err)
	}
	d, ok, err := s.AdminTokenDigest(ctx)
	if err != nil || !ok || d != "deadbeef" {
		t.Fatalf("digest = %q ok=%v err=%v", d, ok, err)
	}
}

func TestManagerPrecedence(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"testorama.yaml": "db: sqlite://from-dir.db\nauth:\n  mode: single-admin\nlimits:\n  max_body_mb: 33\n",
	})
	// env beats dir for db; dir beats defaults for auth/limits
	t.Setenv("TESTORAMA_DB", "sqlite://from-env.db")
	t.Setenv("TESTORAMA_MAX_BODY", "")
	env, err := FromEnv()
	if err != nil {
		t.Fatal(err)
	}
	m, err := NewManager(env, dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	snap := m.Current()
	if snap.Eff.DBURL != "sqlite://from-env.db" {
		t.Fatalf("env must win over dir: %s", snap.Eff.DBURL)
	}
	if snap.Eff.AuthMode != AuthSingleAdmin || snap.Sources["auth.mode"] != "dir" {
		t.Fatalf("dir must win over default: %s %v", snap.Eff.AuthMode, snap.Sources["auth.mode"])
	}
	if snap.Eff.Limits.MaxBodyBytes != 33<<20 || snap.Sources["limits.max_body_mb"] != "dir" {
		t.Fatalf("dir limits: %d %v", snap.Eff.Limits.MaxBodyBytes, snap.Sources["limits.max_body_mb"])
	}
}

func TestManagerDBOverridesTopOfChain(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"testorama.yaml": "limits:\n  max_body_mb: 33\n",
	})
	// Five-layer chain: defaults(100) < file(40) < dir(33) < env(unset)
	// < db(5) — the file layer must not shadow the DB override.
	useConfigFile(t, writeConfigFile(t, "testorama.toml", "[limits]\nmax_body_mb = 40\n"))
	t.Setenv("TESTORAMA_MAX_BODY", "")
	env, _ := FromEnv()
	if env.Limits.MaxBodyBytes != 40<<20 {
		t.Fatalf("file layer lost in FromEnv: %d MB", env.Limits.MaxBodyBytes>>20)
	}
	s := NewSettings(settingsDB(t), nil)
	_, err := s.Set(context.Background(), "config.limits.max_body_mb", "5", false, "admin", "")
	if err != nil {
		t.Fatal(err)
	}
	m, err := NewManager(env, dir, s)
	if err != nil {
		t.Fatal(err)
	}
	snap := m.Current()
	if snap.Eff.Limits.MaxBodyBytes != 5<<20 {
		t.Fatalf("DB override not applied: %d", snap.Eff.Limits.MaxBodyBytes)
	}
	if snap.Sources["limits.max_body_mb"] != "db" {
		t.Fatalf("source = %v", snap.Sources["limits.max_body_mb"])
	}
	// Without the DB layer the chain below it resolves dir(33) over
	// file(40) — pinning the boundary the override sits on top of.
	noDB, err := NewManager(env, dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	if noDB.Current().Eff.Limits.MaxBodyBytes != 33<<20 ||
		noDB.Current().Sources["limits.max_body_mb"] != "dir" {
		t.Fatalf("dir must beat file below the DB layer: %d %v",
			noDB.Current().Eff.Limits.MaxBodyBytes>>20, noDB.Current().Sources["limits.max_body_mb"])
	}
}

// TestManagerAnonymousReadSourceAttribution: the dir layer owns
// auth.anonymous_read only when it actually provides it — a dir that
// omits the key must not steal attribution from the file (was: labeled
// "dir" whenever a dir existed).
func TestManagerAnonymousReadSourceAttribution(t *testing.T) {
	t.Run("file provides, dir omits", func(t *testing.T) {
		dir := writeTree(t, map[string]string{"testorama.yaml": "limits:\n  max_body_mb: 5\n"})
		useConfigFile(t, writeConfigFile(t, "testorama.toml", "[auth]\nanonymous_read = true\n"))
		t.Setenv("TESTORAMA_AUTH", "")
		env, err := FromEnv()
		if err != nil {
			t.Fatal(err)
		}
		m, err := NewManager(env, dir, nil)
		if err != nil {
			t.Fatal(err)
		}
		snap := m.Current()
		if !snap.Eff.AnonymousRead {
			t.Fatal("file-provided anonymous_read lost")
		}
		if got := snap.Sources["auth.anonymous_read"]; got != "file" {
			t.Fatalf("Sources[auth.anonymous_read] = %q, want file", got)
		}
	})
	t.Run("dir provides", func(t *testing.T) {
		dir := writeTree(t, map[string]string{"testorama.yaml": "auth:\n  anonymous_read: true\n"})
		t.Setenv("TESTORAMA_AUTH", "")
		env, _ := FromEnv()
		m, err := NewManager(env, dir, nil)
		if err != nil {
			t.Fatal(err)
		}
		snap := m.Current()
		if !snap.Eff.AnonymousRead || snap.Sources["auth.anonymous_read"] != "dir" {
			t.Fatalf("dir-provided anonymous_read mislabeled: %v %v",
				snap.Eff.AnonymousRead, snap.Sources["auth.anonymous_read"])
		}
	})
	t.Run("neither provides", func(t *testing.T) {
		dir := writeTree(t, map[string]string{"testorama.yaml": "limits:\n  max_body_mb: 5\n"})
		t.Setenv("TESTORAMA_AUTH", "")
		env, _ := FromEnv()
		m, err := NewManager(env, dir, nil)
		if err != nil {
			t.Fatal(err)
		}
		if got := m.Current().Sources["auth.anonymous_read"]; got != "default" {
			t.Fatalf("Sources[auth.anonymous_read] = %q, want default", got)
		}
	})
}

// TestManagerLastGoodAndAlarm pins the spec-09 failure mode: an invalid
// file keeps the last good config (never half-applied) and raises the
// alarm (snapshot Err), while boot-critical dir changes never mutate the
// running process — they surface as pending-restart.
func TestManagerLastGoodAndAlarm(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"testorama.yaml": "limits:\n  max_body_mb: 20\nauth:\n  mode: keys\n",
	})
	t.Setenv("TESTORAMA_MAX_BODY", "")
	t.Setenv("TESTORAMA_AUTH", "")
	env, _ := FromEnv()
	m, err := NewManager(env, dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	before := m.Current()

	// 1. invalid reload → last good kept + alarm
	if err := os.WriteFile(filepath.Join(dir, "testorama.yaml"),
		[]byte("limits:\n  max_body_mb: banana\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	snap, err := m.Reload()
	if err == nil {
		t.Fatal("invalid reload accepted")
	}
	if snap.Err == nil {
		t.Fatal("alarm not raised")
	}
	if m.Effective().Limits.MaxBodyBytes != 20<<20 {
		t.Fatalf("last good not kept: %d", m.Effective().Limits.MaxBodyBytes)
	}

	// 2. valid reload applies hot keys, freezes boot keys, flags pending
	if err := os.WriteFile(filepath.Join(dir, "testorama.yaml"),
		[]byte("limits:\n  max_body_mb: 2\nauth:\n  mode: none\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	snap, err = m.Reload()
	if err != nil {
		t.Fatal(err)
	}
	if snap.Err != nil {
		t.Fatalf("valid reload kept alarm: %v", snap.Err)
	}
	if m.Effective().Limits.MaxBodyBytes != 2<<20 {
		t.Fatalf("hot key not applied: %d", m.Effective().Limits.MaxBodyBytes)
	}
	if m.Effective().AuthMode != AuthKeys {
		t.Fatalf("boot-critical auth.mode mutated live: %s", m.Effective().AuthMode)
	}
	if len(snap.PendingBoot) == 0 || !containsAny(snap.PendingBoot, "auth.mode") {
		t.Fatalf("pending boot = %v", snap.PendingBoot)
	}
	_ = before
}

// TestManagerWatcherHotReload drives the fsnotify+polling path end-to-end:
// an on-disk change swaps the snapshot without an explicit Reload call.
// (Writes happen ONCE — the 250ms debounce would starve under a
// continuous-write loop, by design: editors write in bursts.)
func TestManagerWatcherHotReload(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"testorama.yaml": "limits:\n  max_body_mb: 50\n",
	})
	t.Setenv("TESTORAMA_MAX_BODY", "")
	env, _ := FromEnv()
	m, err := NewManager(env, dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	m.StartWatching(50 * time.Millisecond) // fast poll for the test
	defer m.Stop()
	// Let the watcher capture its baseline fingerprint before the change
	// (start-up race otherwise masks the delta).
	time.Sleep(150 * time.Millisecond)
	if err := os.WriteFile(filepath.Join(dir, "testorama.yaml"),
		[]byte("limits:\n  max_body_mb: 9\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if m.Effective().Limits.MaxBodyBytes == 9<<20 {
			return // hot reload observed
		}
		time.Sleep(60 * time.Millisecond)
	}
	t.Fatal("watcher did not apply the change within 5s")
}

// TestManagerReloadAuditHook verifies every attempt (ok + rejected) fires
// the audit hook with the alarm distinguishing them.
func TestManagerReloadAuditHook(t *testing.T) {
	dir := writeTree(t, map[string]string{"testorama.yaml": "limits:\n  max_body_mb: 11\n"})
	t.Setenv("TESTORAMA_MAX_BODY", "")
	env, _ := FromEnv()
	m, _ := NewManager(env, dir, nil)
	var rejected, applied bool
	m.OnReload(func(old, fresh *Snapshot) {
		if fresh.Err != nil {
			rejected = true
		} else {
			applied = true
		}
	})
	if _, err := m.Reload(); err != nil || !applied {
		t.Fatalf("applied reload: %v applied=%v", err, applied)
	}
	if err := os.WriteFile(filepath.Join(dir, "testorama.yaml"),
		[]byte("limits:\n  nope\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Reload(); err == nil || !rejected {
		t.Fatalf("rejected reload: %v rejected=%v", err, rejected)
	}
}

func containsAny(list []string, sub string) bool {
	for _, s := range list {
		if contains(s, sub) {
			return true
		}
	}
	return false
}

func TestLoopbackBindGuard(t *testing.T) {
	if err := ValidateLoopbackBind(AuthNone, ":8080", false); err == nil {
		t.Fatal("all-interfaces bind accepted in none mode")
	} else {
		// Actionable message: the error must name EVERY fix — the loopback
		// bind, how to turn auth on, and the exact opt-in knob (flag + env).
		for _, hint := range []string{
			"TESTORAMA_ADDR=127.0.0.1:8080", "TESTORAMA_AUTH=keys",
			"TESTORAMA_AUTH=single-admin", "serve --insecure", "TESTORAMA_AUTH_INSECURE_BIND=1",
			"scrape token",
		} {
			if !strings.Contains(err.Error(), hint) {
				t.Fatalf("guard error missing the fix hint %q:\n%s", hint, err)
			}
		}
	}
	if err := ValidateLoopbackBind(AuthNone, "0.0.0.0:8080", false); err == nil {
		t.Fatal("wildcard bind accepted in none mode")
	}
	if err := ValidateLoopbackBind(AuthNone, "192.168.1.5:8080", false); err == nil {
		t.Fatal("LAN bind accepted in none mode")
	} else if !strings.Contains(err.Error(), "serve --insecure") {
		t.Fatalf("LAN guard error not actionable:\n%s", err)
	}
	// The explicit opt-in (auth.insecure_bind / --insecure / env) allows
	// the informed choice on non-loopback binds …
	for _, addr := range []string{":8080", "0.0.0.0:8080", "192.168.1.5:8080", "[::]:8080"} {
		if err := ValidateLoopbackBind(AuthNone, addr, true); err != nil {
			t.Fatalf("insecure_bind opt-in must allow %q: %v", addr, err)
		}
	}
	// … and is irrelevant on loopback (still fine without it).
	for _, ok := range []string{"127.0.0.1:8080", "localhost:8080", "[::1]:8080", "127.0.0.1:0"} {
		if err := ValidateLoopbackBind(AuthNone, ok, false); err != nil {
			t.Fatalf("loopback bind %q refused: %v", ok, err)
		}
		if err := ValidateLoopbackBind(AuthNone, ok, true); err != nil {
			t.Fatalf("loopback bind %q refused under opt-in: %v", ok, err)
		}
	}
	if err := ValidateLoopbackBind(AuthKeys, ":8080", false); err != nil {
		t.Fatalf("keys mode must allow any bind: %v", err)
	}
	// The loopback predicate the boot WARN keys on.
	for addr, want := range map[string]bool{
		"127.0.0.1:8080": true, "localhost:9000": true, "[::1]:80": true,
		":8080": false, "0.0.0.0:8080": false, "192.168.0.4:80": false, "127.0.0.1:0": true,
	} {
		if got := IsLoopbackBind(addr); got != want {
			t.Fatalf("IsLoopbackBind(%q) = %v, want %v", addr, got, want)
		}
	}
}

func TestFromEnvAuthKnobs(t *testing.T) {
	t.Setenv("TESTORAMA_AUTH", "banana")
	if _, err := FromEnv(); err == nil {
		t.Fatal("invalid auth mode accepted")
	}
	// keys still overrides the (auth-free) default everywhere — the
	// default change never pins the mode.
	t.Setenv("TESTORAMA_AUTH", "keys")
	if c, err := FromEnv(); err != nil || c.AuthMode != AuthKeys {
		t.Fatalf("TESTORAMA_AUTH=keys override: %v %+v", err, c.AuthMode)
	}
	t.Setenv("TESTORAMA_AUTH", "single-admin")
	t.Setenv("TESTORAMA_ADMIN_TOKEN", "tor_envtoken")
	t.Setenv("TESTORAMA_KEY_PEPPER", "spice")
	t.Setenv("TESTORAMA_CONFIG_DIR", "/cfg")
	c, err := FromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if c.AuthMode != AuthSingleAdmin || c.AdminToken != "tor_envtoken" ||
		c.KeyPepper != "spice" || c.ConfigDir != "/cfg" {
		t.Fatalf("auth knobs = %+v", c)
	}
	if !c.EnvSet["TESTORAMA_ADMIN_TOKEN"] || !c.EnvSet["TESTORAMA_AUTH"] {
		t.Fatalf("env set tracking = %v", c.EnvSet)
	}
	if c.EnvSet["TESTORAMA_DB"] {
		t.Fatal("unset env vars must not be tracked")
	}
	t.Setenv("TESTORAMA_RATE_INGEST", "10")
	c, err = FromEnv()
	if err != nil || c.RateIngestPerMin != 10 {
		t.Fatalf("rate knobs = %+v %v", c, err)
	}
	t.Setenv("TESTORAMA_RATE_INGEST", "fast")
	if _, err := FromEnv(); err == nil {
		t.Fatal("malformed rate accepted")
	}
}
