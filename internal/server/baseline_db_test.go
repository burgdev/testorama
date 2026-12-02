// The per-process baseline DB (owner ruling, openspec add-ci-speed):
// ONE migrated schema per test binary; every newEnv copies it instead
// of running the full migration chain per test. The migration cost is
// paid once per process (and once per battery shard) instead of once
// per IT — at -race that is minutes of pure schema churn per battery.
//
// The baseline is migrated but EMPTY (no seeded rows): every IT starts
// from exactly the state it saw before (fresh schema, clean sqlite
// sequences), so no assertion anywhere shifts. "Seeded" in the ruling
// means ready-to-use; seeding shared fixture rows would change every
// test's visible IDs and break the suite's from-scratch semantics.
//
// Lazy by design: a focused `go test -run TestX` that never boots an
// env pays nothing — the baseline builds on first newEnv use
// (sync.Once), and TestMain removes it after the run.
package server_test

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/burgdev/testorama/internal/db"
)

var baseline struct {
	once sync.Once
	dir  string
	path string
	err  error
}

// TestMain exists solely to remove the baseline DB scratch dir once the
// binary finishes (newEnv builds it lazily; see the package comment).
func TestMain(m *testing.M) {
	code := m.Run()
	if baseline.dir != "" {
		_ = os.RemoveAll(baseline.dir)
	}
	os.Exit(code)
}

// migratedBaseline returns the path of the per-process migrated SQLite
// schema, building it on first use.
func migratedBaseline(t *testing.T) string {
	t.Helper()
	baseline.once.Do(func() {
		dir, err := os.MkdirTemp("", "tor-baseline-*")
		if err != nil {
			baseline.err = err
			return
		}
		path := filepath.Join(dir, "baseline.db")
		ctx := context.Background()
		d, err := db.Open(ctx, "sqlite://"+path)
		if err != nil {
			baseline.err = err
			return
		}
		if err := d.Migrate(ctx); err != nil {
			_ = d.Close() // the migrate error is the meaningful one
			baseline.err = err
			return
		}
		// Close checkpoints any WAL into the main file — after this the
		// single .db file is a complete, copy-safe schema image.
		if err := d.Close(); err != nil {
			baseline.err = err
			return
		}
		baseline.dir, baseline.path = dir, path
	})
	if baseline.err != nil {
		t.Fatalf("build baseline db: %v", baseline.err)
	}
	return baseline.path
}

// copyMigratedBaseline copies the baseline schema onto dst — the
// fast-path replacement for newEnv's per-test migration.
// TESTORAMA_NO_BASELINE_DB=1 opts out (per-test migration, the old
// behavior) for bisection and baseline-vs-parallel experiments.
func copyMigratedBaseline(t *testing.T, dst string) {
	t.Helper()
	if os.Getenv("TESTORAMA_NO_BASELINE_DB") != "" {
		return
	}
	src, err := os.Open(migratedBaseline(t)) // #nosec G304 -- self-generated MkdirTemp path, not user input
	if err != nil {
		t.Fatalf("open baseline db: %v", err)
	}
	defer func() { _ = src.Close() }()
	out, err := os.Create(dst) //nolint:gosec // G304: the test's own database file: the path newEnv builds under its t.TempDir(), the only caller (fix-lint-gosec, R-LG-4)
	if err != nil {
		t.Fatalf("create test db: %v", err)
	}
	if _, err := io.Copy(out, src); err != nil {
		_ = out.Close()
		t.Fatalf("copy baseline db: %v", err)
	}
	if err := out.Close(); err != nil {
		t.Fatalf("close test db: %v", err)
	}
}
