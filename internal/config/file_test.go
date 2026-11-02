package config

// Config-file tests (change add-config-file): precedence table (file vs
// env vs defaults — env ALWAYS wins), discovery order, unknown-key
// suggestions, secret rejection, parse-error positions, value
// validation, export round-trip feeding a clean boot, and the source
// layer the Manager reports for file-provided keys.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	toml "github.com/BurntSushi/toml"
)

// useConfigFile pins an explicit config file for the test (FromEnv
// resolves through discoverConfigFile) and clears it on cleanup.
func useConfigFile(t *testing.T, path string) {
	t.Helper()
	SetExplicitConfigFile(path)
	t.Cleanup(func() { SetExplicitConfigFile("") })
}

// writeConfigFile writes a TOML fixture.
func writeConfigFile(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// fullFile is a representative fixture touching every section.
const fullFile = `
[server]
addr = "127.0.0.1:9001"
base_url = "https://testorama.example"
api_version = "latest"
roles = "api"
sse_poll_interval = "333ms"
event_window = 8192
rate_read_per_min = 777

[db]
url = "sqlite://./file.db"

[storage]
url = "fs://./file-objects"
disk_cap = 0.5

[ingest]
auto_create_projects = false
heartbeat_timeout = "11m"
rate_per_min = 42

[auth]
mode = "single-admin"
anonymous_read = true

[observability]
otel_endpoint = "off"
metrics_max_series = 4242

[jobs]
sweep_interval = "45s"
export_cap_rows = 1234
export_job_ttl = "5m"
max_export_jobs = 9

[limits]
max_body_mb = 11
max_file_mb = 12
max_multipart_parts = 13
zip_bomb_factor = 14
`

// TestConfigFilePrecedence pins defaults < file < env: every fixture
// knob applies when its env var is unset, and env unconditionally wins
// when it is set (CI-safe layering).
func TestConfigFilePrecedence(t *testing.T) {
	useConfigFile(t, writeConfigFile(t, "testorama.toml", fullFile))

	t.Run("file applies when env unset", func(t *testing.T) {
		c, err := FromEnv()
		if err != nil {
			t.Fatalf("FromEnv: %v", err)
		}
		if c.Addr != "127.0.0.1:9001" || c.BaseURL != "https://testorama.example" ||
			c.APIVersion != "latest" || c.Roles != RoleAPI {
			t.Errorf("server knobs = %+v", c)
		}
		if c.SSEPollInterval != 333*time.Millisecond || c.EventWindow != 8192 || c.RateReadPerMin != 777 {
			t.Errorf("server timing = %v %d %d", c.SSEPollInterval, c.EventWindow, c.RateReadPerMin)
		}
		if c.DBURL != "sqlite://./file.db" || c.StorageURL != "fs://./file-objects" || c.DiskCapRatio != 0.5 {
			t.Errorf("db/storage = %s %s %v", c.DBURL, c.StorageURL, c.DiskCapRatio)
		}
		if c.AutoCreateProjects || c.HeartbeatTimeout != 11*time.Minute || c.RateIngestPerMin != 42 {
			t.Errorf("ingest = %v %v %d", c.AutoCreateProjects, c.HeartbeatTimeout, c.RateIngestPerMin)
		}
		if c.AuthMode != AuthSingleAdmin || !c.AnonymousRead {
			t.Errorf("auth = %s %v", c.AuthMode, c.AnonymousRead)
		}
		if c.OTelEndpoint != "" || c.MetricsMaxSeries != 4242 { // "off" normalizes to ""
			t.Errorf("observability = %q %d", c.OTelEndpoint, c.MetricsMaxSeries)
		}
		if c.SweepInterval != 45*time.Second || c.ExportCapRows != 1234 ||
			c.ExportJobTTL != 5*time.Minute || c.MaxExportJobs != 9 {
			t.Errorf("jobs = %v %d %v %d", c.SweepInterval, c.ExportCapRows, c.ExportJobTTL, c.MaxExportJobs)
		}
		if c.Limits.MaxBodyBytes != 11<<20 || c.Limits.MaxFileBytes != 12<<20 ||
			c.Limits.MaxMultipartParts != 13 || c.Limits.ZipBombFactor != 14 {
			t.Errorf("limits = %+v", c.Limits)
		}
		if c.ConfigFile == "" || c.ConfigOrigin != FileOriginExplicit {
			t.Errorf("ConfigFile/origin = %q %q", c.ConfigFile, c.ConfigOrigin)
		}
	})

	t.Run("env wins over file", func(t *testing.T) {
		t.Setenv("TESTORAMA_ADDR", "127.0.0.1:9002")
		t.Setenv("TESTORAMA_DB", "sqlite://./env.db")
		t.Setenv("TESTORAMA_AUTH", "keys")
		t.Setenv("TESTORAMA_HEARTBEAT_TIMEOUT", "3m")
		t.Setenv("TESTORAMA_MAX_BODY", "21")
		t.Setenv("TESTORAMA_SWEEP_INTERVAL", "61s")
		c, err := FromEnv()
		if err != nil {
			t.Fatalf("FromEnv: %v", err)
		}
		if c.Addr != "127.0.0.1:9002" || c.DBURL != "sqlite://./env.db" || c.AuthMode != AuthKeys {
			t.Errorf("env did not win: %s %s %s", c.Addr, c.DBURL, c.AuthMode)
		}
		if c.HeartbeatTimeout != 3*time.Minute || c.Limits.MaxBodyBytes != 21<<20 || c.SweepInterval != 61*time.Second {
			t.Errorf("env did not win on scalars: %v %d %v", c.HeartbeatTimeout, c.Limits.MaxBodyBytes, c.SweepInterval)
		}
		// Untouched file knobs still apply.
		if c.BaseURL != "https://testorama.example" || c.MaxExportJobs != 9 {
			t.Errorf("file knobs lost: %s %d", c.BaseURL, c.MaxExportJobs)
		}
	})
}

// TestConfigFileDefaultsWhenAbsent: no file, no env — the built-in
// defaults survive the layering refactor byte-for-byte.
func TestConfigFileDefaultsWhenAbsent(t *testing.T) {
	c, err := FromEnv()
	if err != nil {
		t.Fatalf("FromEnv: %v", err)
	}
	if c.Addr != "127.0.0.1:0" || c.DBURL != "sqlite://data/testorama.db" || c.StorageURL != "fs://data" ||
		c.DiskCapRatio != 0.90 || !c.AutoCreateProjects || c.AuthMode != AuthNone ||
		c.HeartbeatTimeout != 15*time.Minute || c.SweepInterval != 30*time.Second ||
		c.SSEPollInterval != 200*time.Millisecond || c.EventWindow != 4096 ||
		c.ExportCapRows != 100000 || c.ExportJobTTL != 15*time.Minute || c.MaxExportJobs != 2 ||
		c.RateIngestPerMin != 100 || c.RateReadPerMin != 600 || c.Roles != RoleAll ||
		c.Limits.MaxBodyBytes != 100<<20 || c.Limits.MaxFileBytes != 50<<20 ||
		c.Limits.MaxMultipartParts != 20000 || c.Limits.ZipBombFactor != 10 {
		t.Fatalf("defaults drifted: %+v %+v", c, c.Limits)
	}
	if c.ConfigFile != "" || c.ConfigOrigin != "" {
		t.Fatalf("ConfigFile = %q, want none", c.ConfigFile)
	}
}

// TestConfigFileDiscoveryOrder walks the whole discovery chain:
// explicit beats cwd beats XDG beats /etc; explicit-but-missing is a
// loud error; nothing found is fine (env-only).
func TestConfigFileDiscoveryOrder(t *testing.T) {
	oldWD, _ := os.Getwd()
	t.Cleanup(func() { _ = os.Chdir(oldWD) })

	// Scratch world: cwd dir, xdg dir, system stub — each with a file.
	world := t.TempDir()
	cwdDir, xdgDir, sysDir := filepath.Join(world, "cwd"), filepath.Join(world, "xdg"), filepath.Join(world, "etc")
	for _, d := range []string{cwdDir, xdgDir, sysDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	name := "testorama.toml"
	for _, d := range []string{cwdDir, sysDir} {
		if err := os.WriteFile(filepath.Join(d, name), []byte("[server]\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	oldSystem := systemConfigFile
	systemConfigFile = filepath.Join(sysDir, name)
	t.Cleanup(func() { systemConfigFile = oldSystem })

	// Nothing anywhere: cwd is a scratch dir, xdg points elsewhere, no
	// explicit — but the /etc stub exists, so first assert the full
	// order with all four candidates present.
	if err := os.Chdir(cwdDir); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_CONFIG_HOME", xdgDir) // no file inside yet
	SetExplicitConfigFile(filepath.Join(cwdDir, name))
	t.Cleanup(func() { SetExplicitConfigFile("") })

	p, origin, _, err := discoverConfigFile()
	if err != nil || p != filepath.Join(cwdDir, name) || origin != FileOriginExplicit {
		t.Fatalf("explicit should win: %q %q %v", p, origin, err)
	}

	SetExplicitConfigFile("")
	p, origin, _, err = discoverConfigFile()
	if err != nil || p != filepath.Join(cwdDir, name) || origin != FileOriginCWD {
		t.Fatalf("cwd should win next: %q %q %v", p, origin, err)
	}

	// Move cwd's file away; xdg still empty → system stub.
	if err := os.Rename(filepath.Join(cwdDir, name), filepath.Join(cwdDir, "gone.toml")); err != nil {
		t.Fatal(err)
	}
	p, origin, _, err = discoverConfigFile()
	if err != nil || p != systemConfigFile || origin != FileOriginSystem {
		t.Fatalf("system should win last: %q %q %v", p, origin, err)
	}

	// XDG file beats system.
	if err := os.MkdirAll(filepath.Join(xdgDir, "testorama"), 0o755); err != nil {
		t.Fatal(err)
	}
	xdgFile := filepath.Join(xdgDir, "testorama", "config.toml")
	if err := os.WriteFile(xdgFile, []byte("[server]\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	p, origin, _, err = discoverConfigFile()
	if err != nil || p != xdgFile || origin != FileOriginXDG {
		t.Fatalf("xdg should beat system: %q %q %v", p, origin, err)
	}

	// Nothing at all: fine, no file (xdg file removed too).
	if err := os.Remove(xdgFile); err != nil {
		t.Fatal(err)
	}
	oldSystem2 := systemConfigFile
	systemConfigFile = filepath.Join(world, "missing.toml")
	p, origin, _, err = discoverConfigFile()
	if err != nil || p != "" || origin != "" {
		t.Fatalf("no file should be fine: %q %q %v", p, origin, err)
	}
	_ = oldSystem2

	// Explicit but missing: loud error (a typo must not boot defaults).
	SetExplicitConfigFile(filepath.Join(world, "nope.toml"))
	if _, _, _, derr := discoverConfigFile(); derr == nil || !strings.Contains(derr.Error(), "nope.toml") {
		t.Fatalf("explicit-missing should fail loudly, got %v", derr)
	}
}

// TestConfigFileDotfileDiscovery (add-config-ux): .testorama.toml is
// discovered everywhere testorama.toml is; within ONE directory the
// canonical name wins and the duplicate is a loud warning, never a
// silent pick.
func TestConfigFileDotfileDiscovery(t *testing.T) {
	oldWD, _ := os.Getwd()
	t.Cleanup(func() { _ = os.Chdir(oldWD) })
	world := t.TempDir()
	cwdDir := filepath.Join(world, "cwd")
	if err := os.MkdirAll(cwdDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(cwdDir); err != nil {
		t.Fatal(err)
	}
	oldSystem := systemConfigFile
	systemConfigFile = filepath.Join(world, "missing.toml")
	t.Cleanup(func() { systemConfigFile = oldSystem })

	// Dotfile alone: discovered, origin cwd.
	dot := filepath.Join(cwdDir, ".testorama.toml")
	if err := os.WriteFile(dot, []byte("[server]\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	p, origin, warns, err := discoverConfigFile()
	if err != nil || p != dot || origin != FileOriginCWD || len(warns) != 0 {
		t.Fatalf("dotfile should be discovered alone: %q %q %v %v", p, origin, warns, err)
	}

	// Both in the same dir: canonical wins + one loud warning naming both.
	canon := filepath.Join(cwdDir, "testorama.toml")
	if err := os.WriteFile(canon, []byte("[server]\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	p, origin, warns, err = discoverConfigFile()
	if err != nil || p != canon || origin != FileOriginCWD {
		t.Fatalf("canonical should win over the dotfile: %q %q %v", p, origin, err)
	}
	if len(warns) != 1 || !strings.Contains(warns[0], "testorama.toml") || !strings.Contains(warns[0], ".testorama.toml") {
		t.Fatalf("duplicate should warn naming both files, got %v", warns)
	}

	// Canonical alone again: no warning.
	if err := os.Remove(dot); err != nil {
		t.Fatal(err)
	}
	p, origin, warns, err = discoverConfigFile()
	if err != nil || p != canon || len(warns) != 0 {
		t.Fatalf("canonical alone: %q %q %v %v", p, origin, warns, err)
	}
}

// TestConfigFileUnknownKeySuggestion pins the typo UX: nearest-match
// suggestions for sections and leaves, known-sections list otherwise.
func TestConfigFileUnknownKeySuggestion(t *testing.T) {
	cases := []struct {
		file        string
		mustContain []string
	}{
		{"[sever]\naddr = \":1\"\n", []string{`unknown key "sever"`, `did you mean "server"?`}},
		{"[server]\naddrr = \":1\"\n", []string{`unknown key "server.addrr"`, `did you mean "server.addr"?`}},
		{"[jobs]\nexport_ttl = \"1m\"\n", []string{`unknown key "jobs.export_ttl"`, `did you mean "jobs.export_job_ttl"?`}},
		{"frobnicate = true\n", []string{`unknown key "frobnicate"`, "known sections"}},
	}
	for _, tc := range cases {
		path := writeConfigFile(t, "testorama.toml", tc.file)
		_, err := loadConfigFile(path)
		if err == nil {
			t.Errorf("%q accepted, want unknown-key error", tc.file)
			continue
		}
		for _, want := range tc.mustContain {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("%q: error %q missing %q", tc.file, err, want)
			}
		}
	}
}

// TestConfigFileSecretsRejected: any key/token/password/secret field —
// known or unknown — is refused with a pointer to env/settings-DB.
func TestConfigFileSecretsRejected(t *testing.T) {
	cases := []struct {
		file, key, env string
	}{
		{"[auth]\nadmin_token = \"x\"\n", "auth.admin_token", "TESTORAMA_ADMIN_TOKEN"},
		{"[auth]\nkey_pepper = \"x\"\n", "auth.key_pepper", "TESTORAMA_KEY_PEPPER"},
		{"[observability]\nmetrics_token = \"x\"\n", "observability.metrics_token", "TESTORAMA_METRICS_TOKEN"},
		{"api_key = \"x\"\n", "api_key", "the matching TESTORAMA_* env var"},
		{"[sever]\npassword = \"x\"\n", "sever.password", "the matching TESTORAMA_* env var"},
	}
	for _, tc := range cases {
		path := writeConfigFile(t, "testorama.toml", tc.file)
		_, err := loadConfigFile(path)
		if err == nil {
			t.Errorf("%q accepted, want secret rejection", tc.file)
			continue
		}
		for _, want := range []string{tc.key, "secret", tc.env} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("%q: error %q missing %q", tc.file, err, want)
			}
		}
	}
}

// TestConfigFileParseErrorLine: TOML syntax errors carry file:line.
func TestConfigFileParseErrorLine(t *testing.T) {
	path := writeConfigFile(t, "testorama.toml", "[server]\naddr = \n")
	_, err := loadConfigFile(path)
	if err == nil {
		t.Fatal("malformed file accepted")
	}
	for _, want := range []string{"testorama.toml:2", "server.addr"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q missing %q", err, want)
		}
	}
}

// TestConfigFileValueValidation: file-sourced values fail with the
// file context, not the env wording.
func TestConfigFileValueValidation(t *testing.T) {
	cases := []struct{ name, file, want string }{
		{"bad duration", "[ingest]\nheartbeat_timeout = \"soon\"\n", `ingest.heartbeat_timeout`},
		{"zero duration", "[jobs]\nsweep_interval = \"0s\"\n", `must be positive`},
		{"bad auth mode", "[auth]\nmode = \"maybe\"\n", `auth.mode`},
		{"bad roles", "[server]\nroles = \"boss\"\n", `server.roles`},
		{"disk cap high", "[storage]\ndisk_cap = 1.5\n", `storage.disk_cap`},
		{"negative limit", "[limits]\nmax_body_mb = -3\n", `limits.max_body_mb`},
		{"bad otel", "[observability]\notel_endpoint = \"weird://x\"\n", `observability.otel_endpoint`},
		{"bad api version", "[server]\napi_version = \"v9\"\n", `server.api_version`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := writeConfigFile(t, "testorama.toml", tc.file)
			_, err := loadConfigFile(path)
			if err == nil {
				t.Fatalf("accepted, want error containing %q", tc.want)
			}
			if !strings.Contains(err.Error(), tc.want) || !strings.Contains(err.Error(), "testorama.toml") {
				t.Fatalf("error %q missing %q or file context", err, tc.want)
			}
		})
	}
}

// TestConfigFileRejectsEmptyBootValues: empty-string addr/db/storage
// fail loudly with file:line position — `addr = ""` would boot
// auth=keys on a RANDOM port (net.Listen("") binds :0) and empty URLs
// die context-free at first connect. Empty is NOT unset in the file.
func TestConfigFileRejectsEmptyBootValues(t *testing.T) {
	cases := []struct{ name, file, want string }{
		{"empty addr", "[server]\naddr = \"\"\n", "server.addr"},
		{"empty db url", "[db]\nurl = \"\"\n", "db.url"},
		{"empty storage url", "[storage]\nurl = \"\"\n", "storage.url"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := writeConfigFile(t, "testorama.toml", tc.file)
			_, err := loadConfigFile(path)
			if err == nil {
				t.Fatalf("accepted, want empty-value rejection")
			}
			for _, want := range []string{tc.want, "must not be empty"} {
				if !strings.Contains(err.Error(), want) {
					t.Fatalf("error %q missing %q", err, want)
				}
			}
			// position: the key sits on line 2 of every fixture above
			if !strings.Contains(err.Error(), "testorama.toml:2") {
				t.Fatalf("error %q missing file:line position", err)
			}
		})
	}
	// and the rejection reaches a real boot (FromEnv → loadConfigFile)
	useConfigFile(t, writeConfigFile(t, "testorama.toml", "[server]\naddr = \"\"\n"))
	if _, err := FromEnv(); err == nil || !strings.Contains(err.Error(), "server.addr") {
		t.Fatalf("FromEnv accepted empty addr: %v", err)
	}
}

// TestConfigFileRejectsDottedEmptyBootValue: the empty-value rejection
// carries position for dotted keys too (section.key = "" at top level).
func TestConfigFileRejectsDottedEmptyBootValue(t *testing.T) {
	path := writeConfigFile(t, "testorama.toml", "db.url = \"\"\n")
	_, err := loadConfigFile(path)
	if err == nil || !strings.Contains(err.Error(), "testorama.toml:1") ||
		!strings.Contains(err.Error(), "db.url") {
		t.Fatalf("dotted empty value not rejected with position: %v", err)
	}
}

// TestExportTOMLRoundTrip: export → file → FromEnv reproduces the
// effective config (secrets elided as commented placeholders), and the
// result feeds a clean Manager boot.
func TestExportTOMLRoundTrip(t *testing.T) {
	useConfigFile(t, writeConfigFile(t, "testorama.toml", fullFile))
	t.Setenv("TESTORAMA_SWEEP_INTERVAL", "47s") // env layer baked into export
	c1, err := FromEnv()
	if err != nil {
		t.Fatalf("FromEnv: %v", err)
	}

	out := ExportTOML(c1)
	if !strings.Contains(string(out), "#   TESTORAMA_ADMIN_TOKEN=") {
		t.Fatalf("TOML export lacks the secret env placeholder:\n%s", out)
	}
	// Exported TOML must parse.
	var probe map[string]any
	if _, err := toml.Decode(string(out), &probe); err != nil {
		t.Fatalf("export is not valid TOML: %v\n%s", err, out)
	}

	// Clean boot on the export alone (no env, no original file).
	useConfigFile(t, writeConfigFile(t, "exported.toml", string(out)))
	c2, err := FromEnv()
	if err != nil {
		t.Fatalf("boot on exported config: %v", err)
	}
	if c2.Addr != c1.Addr || c2.BaseURL != c1.BaseURL || c2.APIVersion != c1.APIVersion ||
		c2.Roles != c1.Roles || c2.SSEPollInterval != c1.SSEPollInterval ||
		c2.EventWindow != c1.EventWindow || c2.RateReadPerMin != c1.RateReadPerMin {
		t.Errorf("server drift: %s/%s vs %s/%s", c1.Addr, c1.Roles, c2.Addr, c2.Roles)
	}
	if c2.DBURL != c1.DBURL || c2.StorageURL != c1.StorageURL || c2.DiskCapRatio != c1.DiskCapRatio {
		t.Errorf("db/storage drift: %s %s vs %s %s", c1.DBURL, c1.StorageURL, c2.DBURL, c2.StorageURL)
	}
	if c2.AutoCreateProjects != c1.AutoCreateProjects || c2.HeartbeatTimeout != c1.HeartbeatTimeout ||
		c2.RateIngestPerMin != c1.RateIngestPerMin || c2.RateReadPerMin != c1.RateReadPerMin {
		t.Errorf("ingest drift")
	}
	if c2.AuthMode != c1.AuthMode || c2.AnonymousRead != c1.AnonymousRead {
		t.Errorf("auth drift: %s/%v vs %s/%v", c1.AuthMode, c1.AnonymousRead, c2.AuthMode, c2.AnonymousRead)
	}
	if c2.OTelEndpoint != c1.OTelEndpoint || c2.MetricsMaxSeries != c1.MetricsMaxSeries {
		t.Errorf("observability drift")
	}
	if c2.SweepInterval != 47*time.Second || c2.SweepInterval != c1.SweepInterval ||
		c2.ExportCapRows != c1.ExportCapRows || c2.ExportJobTTL != c1.ExportJobTTL ||
		c2.MaxExportJobs != c1.MaxExportJobs {
		t.Errorf("jobs drift: sweep %v vs %v", c1.SweepInterval, c2.SweepInterval)
	}
	if c2.Limits != c1.Limits {
		t.Errorf("limits drift: %+v vs %+v", c1.Limits, c2.Limits)
	}
	if c2.AdminToken != "" {
		t.Errorf("exported boot picked up a secret: %q", c2.AdminToken)
	}

	// And it resolves a full Manager chain (the clean boot).
	mgr, err := NewManager(c2, c2.ConfigDir, nil)
	if err != nil {
		t.Fatalf("NewManager on exported config: %v", err)
	}
	defer mgr.Stop()
	if mgr.Effective().Addr != c1.Addr {
		t.Fatalf("manager effective addr = %q, want %q", mgr.Effective().Addr, c1.Addr)
	}

	// Secrets provisioned via env must never leak into any export format
	// (checked last so the clean boot above runs without secret env).
	t.Setenv("TESTORAMA_ADMIN_TOKEN", "sekrit")
	if strings.Contains(string(ExportTOML(c1)), "sekrit") {
		t.Fatal("secret value leaked into TOML export")
	}
	t.Setenv("TESTORAMA_KEY_PEPPER", "peppersekrit")
	if strings.Contains(string(ExportEnv(c1)), "peppersekrit") {
		t.Fatal("secret value leaked into env export")
	}
}

// TestExportJSONAndEnv: the other two formats carry the same data —
// JSON parses as the file schema (no secret fields), env renders
// sourceable export lines with secret comments.
func TestExportJSONAndEnv(t *testing.T) {
	useConfigFile(t, writeConfigFile(t, "testorama.toml", fullFile))
	t.Setenv("TESTORAMA_KEY_PEPPER", "peppersekrit")
	c, err := FromEnv()
	if err != nil {
		t.Fatalf("FromEnv: %v", err)
	}

	var doc map[string]any
	if err := json.Unmarshal(ExportJSON(c), &doc); err != nil {
		t.Fatalf("ExportJSON: %v", err)
	}
	if s, _ := doc["server"].(map[string]any); s == nil || s["addr"] != "127.0.0.1:9001" {
		t.Errorf("json server section = %v", doc["server"])
	}
	if d, _ := doc["db"].(map[string]any); d == nil || d["url"] != "sqlite://./file.db" {
		t.Errorf("json db section = %v", doc["db"])
	}
	for _, sec := range []string{"auth", "observability"} {
		m, _ := doc[sec].(map[string]any)
		for k := range m {
			if secretishFileKey(k) {
				t.Errorf("json %s.%s is secret-shaped and must be omitted", sec, k)
			}
		}
	}
	if strings.Contains(string(ExportJSON(c)), "peppersekrit") {
		t.Fatal("secret value leaked into JSON export")
	}

	env := string(ExportEnv(c))
	for _, want := range []string{
		"export TESTORAMA_ADDR='127.0.0.1:9001'",
		"export TESTORAMA_DB='sqlite://./file.db'",
		"export TESTORAMA_AUTH='single-admin'",
		"#   export TESTORAMA_KEY_PEPPER=…",
	} {
		if !strings.Contains(env, want) {
			t.Errorf("env export missing %q:\n%s", want, env)
		}
	}
	if strings.Contains(env, "peppersekrit") {
		t.Fatal("secret value leaked into env export")
	}
}

// TestConfigFileSourceLayer: the Manager labels file-provided overlay
// keys "file" — env still wins, the dir sits above the file.
func TestConfigFileSourceLayer(t *testing.T) {
	fileDB := "sqlite://./layer-file.db"
	envDB := "sqlite://./layer-env.db"
	dirDB := "sqlite://./layer-dir.db"

	t.Run("file only", func(t *testing.T) {
		useConfigFile(t, writeConfigFile(t, "testorama.toml", "[db]\nurl = \""+fileDB+"\"\n"))
		c, err := FromEnv()
		if err != nil {
			t.Fatal(err)
		}
		if !c.FileSet["TESTORAMA_DB"] {
			t.Fatalf("FileSet missing TESTORAMA_DB: %v", c.FileSet)
		}
		mgr, err := NewManager(c, "", nil)
		if err != nil {
			t.Fatal(err)
		}
		defer mgr.Stop()
		if got := mgr.Current().Sources["db"]; got != "file" {
			t.Fatalf("Sources[db] = %q, want file", got)
		}
		if mgr.Effective().DBURL != fileDB {
			t.Fatalf("effective db = %q", mgr.Effective().DBURL)
		}
	})

	t.Run("env wins over file", func(t *testing.T) {
		useConfigFile(t, writeConfigFile(t, "testorama.toml", "[db]\nurl = \""+fileDB+"\"\n"))
		t.Setenv("TESTORAMA_DB", envDB)
		c, err := FromEnv()
		if err != nil {
			t.Fatal(err)
		}
		mgr, err := NewManager(c, "", nil)
		if err != nil {
			t.Fatal(err)
		}
		defer mgr.Stop()
		if got := mgr.Current().Sources["db"]; got != "env" {
			t.Fatalf("Sources[db] = %q, want env", got)
		}
		if mgr.Effective().DBURL != envDB {
			t.Fatalf("effective db = %q, want %q", mgr.Effective().DBURL, envDB)
		}
	})

	t.Run("dir wins over file", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "testorama.yaml"),
			[]byte("db: "+dirDB+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		useConfigFile(t, writeConfigFile(t, "testorama.toml",
			"[db]\nurl = \""+fileDB+"\"\n[server]\nconfig_dir = \""+dir+"\"\n"))
		c, err := FromEnv()
		if err != nil {
			t.Fatal(err)
		}
		if c.ConfigDir != dir {
			t.Fatalf("config_dir from file = %q, want %q", c.ConfigDir, dir)
		}
		mgr, err := NewManager(c, c.ConfigDir, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer mgr.Stop()
		if got := mgr.Current().Sources["db"]; got != "dir" {
			t.Fatalf("Sources[db] = %q, want dir", got)
		}
		if mgr.Effective().DBURL != dirDB {
			t.Fatalf("effective db = %q, want %q", mgr.Effective().DBURL, dirDB)
		}
	})
}
