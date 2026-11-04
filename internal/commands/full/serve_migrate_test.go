package full

// serve_migrate_test.go — the boot-migration decision (controlled
// migrations): the default migrates through the migrateDB seam, the
// opt-out NEVER touches the migrator and logs the skip loudly with the
// applied schema version, a fresh (never-migrated) database skips
// cleanly too (version 0 — the honest failure mode), and a failing
// migration stays a boot error.

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/db"
)

// swapMigrateSpy replaces the migrateDB seam with a counting spy and
// restores it on cleanup.
func swapMigrateSpy(t *testing.T) *int {
	t.Helper()
	calls := 0
	prev := migrateDB
	migrateDB = func(ctx context.Context, d *db.DB) error {
		calls++
		return nil
	}
	t.Cleanup(func() { migrateDB = prev })
	return &calls
}

// captureLogs swaps the default slog logger for a text handler writing
// to a buffer (restored on cleanup) — the skip log is part of the
// contract, so the tests must read it.
func captureLogs(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })
	return &buf
}

// openTestDB opens a throwaway sqlite database in t.TempDir().
func openTestDB(t *testing.T) *db.DB {
	t.Helper()
	d, err := db.Open(context.Background(), "sqlite://"+filepath.Join(t.TempDir(), "serve.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	return d
}

// TestMigrateAtBootDefault migrates: the knob's zero-ops default runs
// the migration seam exactly once (the single-box contract — an
// unchanged default-on posture).
func TestMigrateAtBootDefault(t *testing.T) {
	calls := swapMigrateSpy(t)
	d := openTestDB(t)
	if err := migrateAtBoot(context.Background(), d, true); err != nil {
		t.Fatal(err)
	}
	if *calls != 1 {
		t.Fatalf("migrateDB calls = %d, want 1 (default-on migrates at boot)", *calls)
	}
}

// TestMigrateAtBootPropagatesError: a failing migration is still a boot
// error on the default path (opting out is the only way to skip it).
func TestMigrateAtBootPropagatesError(t *testing.T) {
	prev := migrateDB
	migrateDB = func(ctx context.Context, d *db.DB) error { return errors.New("db: migrate up: boom") }
	t.Cleanup(func() { migrateDB = prev })
	d := openTestDB(t)
	if err := migrateAtBoot(context.Background(), d, true); err == nil {
		t.Fatal("migrateAtBoot swallowed a migration error")
	}
}

// TestMigrateAtBootSkipsWhenOff: migrate_on_boot=false never touches
// the migrator and logs the skip loudly, with the applied schema
// version against the binary's embedded one (both current here — the
// DB was migrated out-of-band first, the migrate-Job posture).
func TestMigrateAtBootSkipsWhenOff(t *testing.T) {
	calls := swapMigrateSpy(t)
	buf := captureLogs(t)
	d := openTestDB(t)
	if err := d.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}

	if err := migrateAtBoot(context.Background(), d, false); err != nil {
		t.Fatal(err)
	}
	if *calls != 0 {
		t.Fatal("migrateDB ran with migrate_on_boot=false — the skip path must not migrate")
	}
	latest := strconv.Itoa(db.LatestEmbeddedMigration())
	logged := buf.String()
	for _, want := range []string{
		"migration skipped (server.migrate_on_boot=false)",
		"'testorama migrate'",
		"schema_version=" + latest,
		"binary_version=" + latest,
	} {
		if !strings.Contains(logged, want) {
			t.Errorf("skip log missing %q:\n%s", want, logged)
		}
	}
}

// TestMigrateAtBootSkipOnFreshDB: the skip path never fails on a
// database without the goose version table — a fresh DB reports
// version 0 and boots anyway (documented, not guarded: queries on the
// missing schema fail at runtime with the migrator's own errors).
func TestMigrateAtBootSkipOnFreshDB(t *testing.T) {
	swapMigrateSpy(t)
	buf := captureLogs(t)
	d := openTestDB(t)

	if err := migrateAtBoot(context.Background(), d, false); err != nil {
		t.Fatal(err)
	}
	logged := buf.String()
	if !strings.Contains(logged, "migration skipped") || !strings.Contains(logged, "schema_version=0") {
		t.Errorf("fresh-DB skip log lacks the skip + version 0:\n%s", logged)
	}
}
