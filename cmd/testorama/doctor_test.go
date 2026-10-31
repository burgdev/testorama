// Doctor regression tests (change add-auth-config FIX review): the
// db/storage probes resolve through the EFFECTIVE (dir-aware) config, the
// drift flag lists DB-overridden keys, and the post-restore check lists
// secrets awaiting re-provision.
package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
)

// doctorTestDB opens a migrated sqlite DB for the secretsCheck wiring test.
func doctorTestDB(t *testing.T) *db.DB {
	t.Helper()
	d, err := db.Open(context.Background(), "sqlite://"+filepath.Join(t.TempDir(), "doctor.db"))
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	return d
}

// TestDoctorEffectiveProbesDirConfiguredURLs pins the resolution path: a
// db DSN living in testorama.yaml (not env) must be the URL doctor probes
// — the env-only view would silently test a default sqlite file. Uses a
// sqlite/fs-shaped fixture so CI stays portable (no postgres dependency).
func TestDoctorEffectiveProbesDirConfiguredURLs(t *testing.T) {
	dir := t.TempDir()
	dirDB := "sqlite://" + filepath.Join(dir, "from-dir.db")
	dirStorage := "fs://" + filepath.Join(dir, "from-dir-objects")
	if err := os.WriteFile(filepath.Join(dir, "testorama.yaml"),
		[]byte("db: "+dirDB+"\nstorage: "+dirStorage+"\nauth:\n  mode: keys\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TESTORAMA_DB", "")
	t.Setenv("TESTORAMA_STORAGE", "")
	t.Setenv("TESTORAMA_AUTH", "")
	env, err := config.FromEnv()
	if err != nil {
		t.Fatal(err)
	}
	env.ConfigDir = dir
	if env.DBURL == dirDB {
		t.Fatal("fixture assumption broken: env layer already carries the dir DSN")
	}
	mgr, err := doctorEffective(env)
	if err != nil {
		t.Fatal(err)
	}
	eff := mgr.Effective()
	if eff.DBURL != dirDB {
		t.Fatalf("doctor would probe %q, not the dir-configured %q", eff.DBURL, dirDB)
	}
	if eff.StorageURL != dirStorage {
		t.Fatalf("doctor would probe storage %q, not the dir-configured %q", eff.StorageURL, dirStorage)
	}
	if src := layerOf(mgr, "db"); src != "dir" {
		t.Fatalf("db source = %q, want dir (resolution path not dir-aware)", src)
	}
}

func TestDBOverrideKeysListsOnlyDBLayer(t *testing.T) {
	got := dbOverrideKeys(map[string]string{
		"db": "env", "limits.max_body_mb": "db", "auth.mode": "dir", "limits.max_file_mb": "db",
	})
	if len(got) != 2 || got[0] != "limits.max_body_mb" || got[1] != "limits.max_file_mb" {
		t.Fatalf("dbOverrideKeys = %v", got)
	}
	if dbOverrideKeys(map[string]string{"db": "env"}) != nil {
		t.Fatal("no db overrides must yield no drift lines")
	}
}

// TestSecretsCheckListsAwaitingReprovision pins the post-restore listing:
// after a restore-from-export the admin token digest and key pepper are
// absent — doctor names them instead of failing mysteriously later. In
// auth mode none nobody authenticates, so secrets are moot.
func TestSecretsCheckListsAwaitingReprovision(t *testing.T) {
	ctx := context.Background()
	d := doctorTestDB(t)
	settings := config.NewSettings(d, nil)

	// nothing provisioned, keys mode → both core secrets listed
	eff := &config.Config{AuthMode: config.AuthKeys}
	missing := secretsCheck(ctx, eff, settings)
	joined := strings.Join(missing, "\n")
	if !strings.Contains(joined, "auth.admin_token") || !strings.Contains(joined, "auth.key_pepper") {
		t.Fatalf("missing secrets not listed: %v", missing)
	}

	// pepper provisioned → only the admin token listed
	if missing = secretsCheck(ctx, &config.Config{AuthMode: config.AuthKeys, KeyPepper: "p"}, settings); len(missing) != 1 {
		t.Fatalf("pepper-provisioned listing = %v", missing)
	}

	// stored admin digest counts as provisioned
	if err := settings.SetAdminTokenDigest(ctx, strings.Repeat("ab", 32)); err != nil {
		t.Fatal(err)
	}
	if missing = secretsCheck(ctx, &config.Config{AuthMode: config.AuthKeys, KeyPepper: "p"}, settings); len(missing) != 0 {
		t.Fatalf("fully provisioned listing = %v", missing)
	}

	// mode none: no authentication, no secrets required
	if missing = secretsCheck(ctx, &config.Config{AuthMode: config.AuthNone}, settings); len(missing) != 0 {
		t.Fatalf("none-mode listing = %v", missing)
	}

	// a secret-typed settings row with an empty value is listed (restored
	// metadata without the secret itself)
	if _, err := settings.Set(ctx, "plugin.token.scraper", "", true, "restore", ""); err != nil {
		t.Fatal(err)
	}
	missing = secretsCheck(ctx, &config.Config{AuthMode: config.AuthKeys, KeyPepper: "p"}, settings)
	if len(missing) != 1 || !strings.Contains(missing[0], "plugin.token.scraper") {
		t.Fatalf("empty secret setting not listed: %v", missing)
	}
}
