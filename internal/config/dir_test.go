package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func writeTree(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestLoadDirFullLayout(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"testorama.yaml": `
base_url: http://testorama.local
db: sqlite://data/t.db   # boot
storage: fs://data       # boot
auth:
  mode: single-admin     # boot
  anonymous_read: true
limits:
  max_body_mb: 42
  zip_bomb_factor: 7
`,
		"projects/ci.yaml": `
report:
  mode: tree
history:
  policy: last-100
retention:
  days: 90
baseline_branches: [main, release]
`,
		"properties.yaml":      "- key: browser\n  display: Browser\n",
		"filters.yaml":         "- name: flaky\n  filter: flaky==true\n",
		"links.yaml":           "- name: issue\n  url: https://issues/$1\n",
		"retention.yaml":       "days: 365\naudit_days: 180\n",
		"plugins.yaml":         "dir: /var/lib/testorama/plugins\n",
		"watchers/shared.yaml": "dir: /shared\n",
	})
	dc, err := LoadDir(dir)
	if err != nil {
		t.Fatalf("LoadDir: %v", err)
	}
	if dc.Base.Limits.MaxBodyMB == nil || *dc.Base.Limits.MaxBodyMB != 42 {
		t.Fatalf("limits.max_body_mb = %v", dc.Base.Limits.MaxBodyMB)
	}
	if dc.Base.Auth.Mode != AuthSingleAdmin || dc.Base.Auth.AnonymousRead == nil || !*dc.Base.Auth.AnonymousRead {
		t.Fatalf("auth = %+v", dc.Base.Auth)
	}
	if pf, ok := dc.Projects["ci"]; !ok || pf.Report.Mode != "tree" || pf.Retention.Days == nil || *pf.Retention.Days != 90 {
		t.Fatalf("projects = %+v", dc.Projects)
	}
	if len(dc.Filters) != 1 || len(dc.Links) != 1 || len(dc.Properties) != 1 {
		t.Fatalf("opaque files: %v %v %v", dc.Filters, dc.Links, dc.Properties)
	}
	if dc.Retention == nil || dc.Retention.AuditDays == nil || *dc.Retention.AuditDays != 180 {
		t.Fatalf("retention = %+v", dc.Retention)
	}
	if _, ok := dc.Placeholders["watchers/shared.yaml"]; !ok {
		t.Fatalf("placeholders = %v", dc.Placeholders)
	}
}

func TestLoadDirMissingFilesOK(t *testing.T) {
	dir := writeTree(t, map[string]string{"retention.yaml": "days: 30\n"})
	if _, err := LoadDir(dir); err != nil {
		t.Fatalf("partial dir must load: %v", err)
	}
	if _, err := LoadDir(filepath.Join(dir, "does-not-exist")); err == nil {
		t.Fatal("missing dir accepted")
	}
}

// TestLoadDirUnknownKeyIsLoud pins the validation-on-load contract: unknown
// keys are named failures, never silent drops (spec 09).
func TestLoadDirUnknownKeyIsLoud(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"testorama.yaml": "db: sqlite://x.db\nnot_a_real_key: true\n",
	})
	_, err := LoadDir(dir)
	if err == nil || !contains(err.Error(), "testorama.yaml") {
		t.Fatalf("unknown key must name the file, got: %v", err)
	}
}

func TestLoadDirValidationErrors(t *testing.T) {
	cases := map[string]map[string]string{
		"bad auth mode": {"testorama.yaml": "auth:\n  mode: open-bar\n"},
		"zero limit":    {"testorama.yaml": "limits:\n  max_body_mb: 0\n"},
		"bad report":    {"projects/ci.yaml": "report:\n  mode: hologram\n"},
		"bad retention": {"retention.yaml": "days: -1\n"},
	}
	for name, files := range cases {
		t.Run(name, func(t *testing.T) {
			dir := writeTree(t, files)
			if _, err := LoadDir(dir); err == nil {
				t.Fatal("invalid config accepted")
			}
		})
	}
}

func TestDirFingerprint(t *testing.T) {
	dir := writeTree(t, map[string]string{"testorama.yaml": "db: x\n"})
	a := DirFingerprint(dir)
	b := DirFingerprint(dir)
	if a != b {
		t.Fatal("fingerprint unstable")
	}
	if err := os.WriteFile(filepath.Join(dir, "testorama.yaml"), []byte("db: y\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if DirFingerprint(dir) == a {
		t.Fatal("fingerprint missed a change")
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || indexOf(s, sub) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

// TestLoadDirVolumes pins the volumes.yaml contract (add-volume-watcher):
// full mapping parses with defaults, and the resolved entry carries the
// testrun/testcase vocabulary (testrun_ref, never external_ref).
func TestLoadDirVolumes(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"volumes.yaml": `
volumes:
  - name: nightly
    dir: /watch/acme-nightly
    project: acme
    testrun_ref: "nightly#{BUILD}"
  - dir: /watch/plain
    project: plain
    testrun_ref: ci#42
    auto_create_project: false
    poll: 5s
    settle: 1s
    debounce: 750ms
    batch_wait: 4s
    batch_files: 10
    env_file: build.properties
`,
	})
	dc, err := LoadDir(dir)
	if err != nil {
		t.Fatalf("LoadDir: %v", err)
	}
	if len(dc.Volumes) != 2 {
		t.Fatalf("volumes = %d, want 2", len(dc.Volumes))
	}
	m := dc.Volumes[0]
	if m.Name != "nightly" || m.Dir != "/watch/acme-nightly" || m.Project != "acme" ||
		m.TestrunRef != "nightly#{BUILD}" || m.EnvFile != "environment.properties" {
		t.Fatalf("entry 0 mis-parsed: %+v", m)
	}
	if !m.AutoCreateProject {
		t.Fatal("auto_create_project must default true")
	}
	if m.Poll != DefaultVolumePoll || m.Settle != DefaultVolumeSettle ||
		m.Debounce != DefaultVolumeDebounce || m.BatchWait != DefaultVolumeBatchWait ||
		m.BatchFiles != DefaultVolumeBatchFiles {
		t.Fatalf("entry 0 timing defaults not applied: %+v", m)
	}
	p := dc.Volumes[1]
	if p.Name != "/watch/plain" { // name defaults to the dir
		t.Fatalf("entry 1 name = %q, want the dir", p.Name)
	}
	if p.AutoCreateProject || p.Poll != 5*time.Second || p.Settle != time.Second ||
		p.Debounce != 750*time.Millisecond || p.BatchWait != 4*time.Second ||
		p.BatchFiles != 10 || p.EnvFile != "build.properties" {
		t.Fatalf("entry 1 overrides not applied: %+v", p)
	}
}

// TestLoadDirVolumesInvalid: every malformed mapping is a loud,
// volumes.yaml-named load error (last-good retention on reload).
func TestLoadDirVolumesInvalid(t *testing.T) {
	entry := func(body string) map[string]string {
		return map[string]string{"volumes.yaml": "volumes:\n  - " + body + "\n"}
	}
	cases := map[string]map[string]string{
		"missing dir":     entry("project: acme\ntestrun_ref: r#1"),
		"relative dir":    entry("dir: watch/acme\nproject: acme\ntestrun_ref: r#1"),
		"missing project": entry("dir: /watch\ntestrun_ref: r#1"),
		"missing ref":     entry("dir: /watch\nproject: acme"),
		"bad ref braces":  entry("dir: /watch\nproject: acme\ntestrun_ref: \"x{1BAD}y\""),
		"bad duration":    entry("dir: /watch\nproject: acme\ntestrun_ref: r\npoll: soon"),
		"zero duration":   entry("dir: /watch\nproject: acme\ntestrun_ref: r\nsettle: 0s"),
		"bad batch files": entry("dir: /watch\nproject: acme\ntestrun_ref: r\nbatch_files: -3"),
		"bad env file":    entry("dir: /watch\nproject: acme\ntestrun_ref: r\nenv_file: ../secrets"),
		"unknown key":     {"volumes.yaml": "volumes:\n  - dir: /watch\nwrong_key: 1\n"},
		"duplicate dir": {"volumes.yaml": `
volumes:
  - { dir: /watch, project: a, testrun_ref: r1 }
  - { dir: /watch, project: b, testrun_ref: r2 }
`},
		"duplicate name": {"volumes.yaml": `
volumes:
  - { name: dup, dir: /watch/a, project: a, testrun_ref: r1 }
  - { name: dup, dir: /watch/b, project: b, testrun_ref: r2 }
`},
	}
	for name, files := range cases {
		t.Run(name, func(t *testing.T) {
			dir := writeTree(t, files)
			_, err := LoadDir(dir)
			if err == nil || !contains(err.Error(), "volumes.yaml") {
				t.Fatalf("invalid mapping must fail naming volumes.yaml, got: %v", err)
			}
		})
	}
}
