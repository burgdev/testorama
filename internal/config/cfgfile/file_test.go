package cfgfile

// Config-file tests (change add-config-file): precedence table (file vs
// env vs defaults — env ALWAYS wins), discovery order, unknown-key
// suggestions, secret rejection, parse-error positions, value
// validation, export round-trip feeding a clean boot, and the source
// layer the Manager reports for file-provided keys.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeConfigFile writes a TOML fixture.
func writeConfigFile(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// TestConfigFilePrecedence pins defaults < file < env: every fixture
// knob applies when its env var is unset, and env unconditionally wins
// when it is set (CI-safe layering).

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

	p, origin, _, err := Discover()
	if err != nil || p != filepath.Join(cwdDir, name) || origin != FileOriginExplicit {
		t.Fatalf("explicit should win: %q %q %v", p, origin, err)
	}

	SetExplicitConfigFile("")
	p, origin, _, err = Discover()
	if err != nil || p != filepath.Join(cwdDir, name) || origin != FileOriginCWD {
		t.Fatalf("cwd should win next: %q %q %v", p, origin, err)
	}

	// Move cwd's file away; xdg still empty → system stub.
	if err := os.Rename(filepath.Join(cwdDir, name), filepath.Join(cwdDir, "gone.toml")); err != nil {
		t.Fatal(err)
	}
	p, origin, _, err = Discover()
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
	p, origin, _, err = Discover()
	if err != nil || p != xdgFile || origin != FileOriginXDG {
		t.Fatalf("xdg should beat system: %q %q %v", p, origin, err)
	}

	// Nothing at all: fine, no file (xdg file removed too).
	if err := os.Remove(xdgFile); err != nil {
		t.Fatal(err)
	}
	oldSystem2 := systemConfigFile
	systemConfigFile = filepath.Join(world, "missing.toml")
	p, origin, _, err = Discover()
	if err != nil || p != "" || origin != "" {
		t.Fatalf("no file should be fine: %q %q %v", p, origin, err)
	}
	_ = oldSystem2

	// Explicit but missing: loud error (a typo must not boot defaults).
	SetExplicitConfigFile(filepath.Join(world, "nope.toml"))
	if _, _, _, derr := Discover(); derr == nil || !strings.Contains(derr.Error(), "nope.toml") {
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
	p, origin, warns, err := Discover()
	if err != nil || p != dot || origin != FileOriginCWD || len(warns) != 0 {
		t.Fatalf("dotfile should be discovered alone: %q %q %v %v", p, origin, warns, err)
	}

	// Both in the same dir: canonical wins + one loud warning naming both.
	canon := filepath.Join(cwdDir, "testorama.toml")
	if err := os.WriteFile(canon, []byte("[server]\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	p, origin, warns, err = Discover()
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
	p, origin, warns, err = Discover()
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
		_, err := Load(path)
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

// TestConfigFileUnknownKeyFirstOnly (fix-lint-mechanical Q-M1, the
// owner's ruling of 2026-12-03): a file carrying TWO unknown keys fails
// on the FIRST alone, in document order (md.Undecoded() lists the keys
// as the file carries them, never sorted), and the second is never
// named. The validator is a chain of first-error returns (the secrets
// loop behaves the same), so a file is fixed one typo at a time;
// reporting every unknown key is a product item on the ledger, not a
// side effect of this check. Pinned so the check's shape (a loop or a
// single pass) cannot change which key is reported by accident.
func TestConfigFileUnknownKeyFirstOnly(t *testing.T) {
	cases := []struct {
		name        string
		file        string
		first       string
		second      string
		mustContain []string
	}{
		{
			name:        "sections, the first with a suggestion",
			file:        "[sever]\naddr = \":1\"\n\n[jbos]\nsweep_interval = \"1m\"\n",
			first:       "sever", // sorts after jbos: the document's order is what counts
			second:      "jbos",
			mustContain: []string{`unknown key "sever"`, `did you mean "server"?`},
		},
		{
			name:        "top-level leaves, no suggestion",
			file:        "zonk = 1\nalpha = 2\n",
			first:       "zonk", // sorts after alpha
			second:      "alpha",
			mustContain: []string{`unknown key "zonk"`, "known sections"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := writeConfigFile(t, "testorama.toml", tc.file)
			_, err := Load(path)
			if err == nil {
				t.Fatalf("two unknown keys (%s, %s) accepted, want an error naming %q alone", tc.first, tc.second, tc.first)
			}
			for _, want := range tc.mustContain {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q missing %q", err, want)
				}
			}
			if strings.Contains(err.Error(), tc.second) {
				t.Errorf("error %q names the second unknown key %q: only the first is reported", err, tc.second)
			}
		})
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
		_, err := Load(path)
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
	_, err := Load(path)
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
			_, err := Load(path)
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
			_, err := Load(path)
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
}

// TestConfigFileRejectsDottedEmptyBootValue: the empty-value rejection
// carries position for dotted keys too (section.key = "" at top level).

func TestConfigFileRejectsDottedEmptyBootValue(t *testing.T) {
	path := writeConfigFile(t, "testorama.toml", "db.url = \"\"\n")
	_, err := Load(path)
	if err == nil || !strings.Contains(err.Error(), "testorama.toml:1") ||
		!strings.Contains(err.Error(), "db.url") {
		t.Fatalf("dotted empty value not rejected with position: %v", err)
	}
}

// TestExportTOMLRoundTrip: export → file → FromEnv reproduces the
// effective config (secrets elided as commented placeholders), and the
// result feeds a clean Manager boot.

// TestHostShapeGuard (fix-round finding 3): url.Parse accepts hosts
// like "a.com;script-src" verbatim; a host carrying `;`, `,`, `'` or
// whitespace splices a NEW DIRECTIVE into the CSP when joined into
// script-src/connect-src. Both config surfaces (analytics script_url,
// errors DSN) refuse such hosts in file AND env spellings.
func TestHostShapeGuard(t *testing.T) {
	badHosts := []string{
		"a.com;script-src",  // the PROVEN directive splice
		"a.com,connect-src", // comma variant
		"a.com'",            // quote breaks out of the CSP token
		"a .com",            // whitespace
		"a.com\nscript-src", // newline
	}
	// Raw-host defense-in-depth shapes url.Parse never emits from a
	// well-formed absolute URL (parse splits them into path/query) but
	// a direct caller could pass.
	rawOnlyBad := []string{"a.com/oops", "a.com?x=1"}
	for _, host := range append(append([]string{}, badHosts...), rawOnlyBad...) {
		if ValidHostShape(host) {
			t.Errorf("ValidHostShape(%q) = true, want false", host)
		}
	}
	for _, host := range badHosts {
		script := "https://" + host + "/script.js"
		if err := ValidateAnalyticsScriptURL(script); err == nil {
			t.Errorf("ValidateAnalyticsScriptURL(%q) accepted a URL-unsafe host", script)
		}
		dsn := "https://key@" + host + "/1"
		if err := ValidateErrorDSN(dsn); err == nil {
			t.Errorf("ValidateErrorDSN(%q) accepted a URL-unsafe host", dsn)
		}
	}
	goodHosts := []string{
		"umami.example.com", "a.com:3000", "127.0.0.1", "[::1]:9000",
		"umami-2.example.co.uk:8443",
	}
	for _, host := range goodHosts {
		if !ValidHostShape(host) {
			t.Errorf("ValidHostShape(%q) = false, want true", host)
		}
	}
	// The proven injection does not round-trip through file loading.
	path := writeConfigFile(t, "testorama.toml",
		"[analytics]\nprovider = \"umami\"\nscript_url = \"https://a.com;script-src/x.js\"\nsite_id = \"w\"\n")
	_, err := Load(path)
	if err == nil || !strings.Contains(err.Error(), "script_url") {
		t.Fatalf("file-sourced injection host not refused: %v", err)
	}
}
