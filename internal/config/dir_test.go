package config

import (
	"os"
	"path/filepath"
	"testing"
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
		"plugins.yaml":         "sidecars: []\n",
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
