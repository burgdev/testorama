package config

// The cold storage settings (openspec add-cold-storage-tier, the config
// delta): storage.cold_url in its three planes, boot-time and exported;
// cold_after_days global and non-negative.

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func coldDirEnv(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("TESTORAMA_STORAGE_COLD", "")
	t.Setenv("TESTORAMA_STORAGE", "")
	t.Setenv("TESTORAMA_AUTH", "")
	t.Setenv("TESTORAMA_ADMIN_TOKEN", "")
	return dir
}

func TestColdSettingsPlanes(t *testing.T) {
	dir := coldDirEnv(t, map[string]string{"testorama.yaml": "storage_cold: fs:///srv/cold\n"})

	env, err := FromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if env.StorageColdURL != "" {
		t.Fatalf("default cold url = %q, want none", env.StorageColdURL)
	}
	m, err := NewManager(env, dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := m.Effective().StorageColdURL; got != "fs:///srv/cold" {
		t.Fatalf("from the dir: %q", got)
	}
	eff := m.Effective()
	for name, out := range map[string][]byte{
		"yaml": ExportYAML(m.Current(), false), "toml": ExportTOML(eff), "json": ExportJSON(eff), "env": ExportEnv(eff),
	} {
		if !strings.Contains(string(out), "fs:///srv/cold") {
			t.Errorf("the %s export lost the cold url:\n%s", name, out)
		}
	}

	// Boot-time: a reload never re-points the process; the change is pending.
	if err := os.WriteFile(filepath.Join(dir, "testorama.yaml"), []byte("storage_cold: fs:///srv/colder\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	snap, err := m.Reload()
	if err != nil {
		t.Fatal(err)
	}
	if snap.Eff.StorageColdURL != "fs:///srv/cold" {
		t.Errorf("a reload re-pointed the cold root: %q", snap.Eff.StorageColdURL)
	}
	if pending := strings.Join(snap.PendingBoot, "\n"); !strings.Contains(pending, "storage_cold") {
		t.Errorf("pending = %q", pending)
	}

	// The environment wins.
	t.Setenv("TESTORAMA_STORAGE_COLD", "fs:///env/cold")
	env, err = FromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if m, err = NewManager(env, dir, nil); err != nil || m.Effective().StorageColdURL != "fs:///env/cold" {
		t.Errorf("env over dir: %v %q", err, m.Effective().StorageColdURL)
	}

	// The runtime setting is locked by its env.
	var s Settings
	if _, err := s.Set(t.Context(), "storage.cold_url", "fs:///x", false, "admin", ""); !errors.Is(err, ErrLockedEnv) {
		t.Errorf("a locked write: %v", err)
	}
}

func TestColdAfterDaysLoad(t *testing.T) {
	load := func(files map[string]string) (*DirConfig, error) { return LoadDir(coldDirEnv(t, files)) }

	dc, err := load(map[string]string{"retention.yaml": "cold_after_days: 0\n"})
	if err != nil || dc.Retention.ColdAfterDays == nil || *dc.Retention.ColdAfterDays != 0 {
		t.Fatalf("0 is legal: %v", err)
	}
	for name, body := range map[string]string{"negative": "cold_after_days: -1\n", "not a number": "cold_after_days: soon\n", "fraction": "cold_after_days: 1.5\n"} {
		if _, err := load(map[string]string{"retention.yaml": body}); err == nil || !strings.Contains(err.Error(), "retention.yaml") {
			t.Errorf("%s: %v", name, err)
		}
	}
	// Global only: a project's block refuses the key, naming the file.
	_, err = load(map[string]string{"projects/checkout.yaml": "retention:\n  cold_after_days: 3\n"})
	if err == nil || !strings.Contains(err.Error(), "checkout.yaml") || !strings.Contains(err.Error(), "cold_after_days") {
		t.Errorf("a project's cold_after_days: %v", err)
	}
}
