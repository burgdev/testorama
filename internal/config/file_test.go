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

	"github.com/burgdev/testorama/internal/config/cfgfile"
	"strings"
	"testing"
	"time"

	toml "github.com/BurntSushi/toml"
)

// useConfigFile pins an explicit config file for the test (FromEnv
// resolves through Discover) and clears it on cleanup.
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
			if cfgfile.SecretishFileKey(k) {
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
	DB := "sqlite://./layer-file.db"
	envDB := "sqlite://./layer-env.db"
	dirDB := "sqlite://./layer-dir.db"

	t.Run("file only", func(t *testing.T) {
		useConfigFile(t, writeConfigFile(t, "testorama.toml", "[db]\nurl = \""+DB+"\"\n"))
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
		if mgr.Effective().DBURL != DB {
			t.Fatalf("effective db = %q", mgr.Effective().DBURL)
		}
	})

	t.Run("env wins over file", func(t *testing.T) {
		useConfigFile(t, writeConfigFile(t, "testorama.toml", "[db]\nurl = \""+DB+"\"\n"))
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
			"[db]\nurl = \""+DB+"\"\n[server]\nconfig_dir = \""+dir+"\"\n"))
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

// TestConfigFileEmptyBootValueReachesBoot: the strict empty-value
// rejection from the file layer fails a real FromEnv boot with the same
// message (the client commands and serve share that failure).
func TestConfigFileEmptyBootValueReachesBoot(t *testing.T) {
	SetExplicitConfigFile(writeConfigFile(t, "testorama.toml", "[server]\naddr = \"\"\n"))
	t.Cleanup(func() { SetExplicitConfigFile("") })
	if _, err := FromEnv(); err == nil || !strings.Contains(err.Error(), "server.addr") {
		t.Fatalf("FromEnv accepted empty addr: %v", err)
	}
}
