// THE ENV BOOT (fix-server-battery-bound, RULING R-B3, design 5a): every
// env root of this package's tests opens its SQLite database through
// openEnvDB, ONE wrapper over internal/testutil/dbtemplate, the tree's
// template mechanism (add-db-template-fixture; the harness law: a
// migrated test database is a copy of a template migrated once per
// binary). The add-ci-speed builder of baseline_db_test.go
// (migratedBaseline, copyMigratedBaseline) is retired by this routing:
// one mechanism.
//
// A PATH THAT DOES NOT EXIST receives a copy of the template and is
// opened as it is, db.Open with no Migrate: the template is the schema
// the root's own db.Open and Migrate built (byte-identical; the
// fixture's pin "A copy against a fresh migration"), migrated but EMPTY,
// so every IT keeps its from-scratch semantics. A PATH THAT EXISTS is
// opened as it is and never overwritten (dbtemplate refuses an ask on
// an existing path, so the predicate sits before the ask): the restart
// roots (bootPluginEnv, bootTusEnv, bootTokenEnv) boot two or more
// servers over one file.
//
// THE OPT-OUT, TESTORAMA_NO_BASELINE_DB=1, is read here alone (the
// bisection valve): set, every root runs its own db.Open and Migrate.
//
// THE COUNTS. Outside the opt-out the wrapper counts a boot through it
// FRESH when the database it opened carried no schema (read after the
// open, before any write): with the template in force a fresh boot is a
// boot the copy did not serve. TestMain FAILS the binary on one, even
// when every test passed (envBootCheck, N1 of the round-4 review): go
// test discards a passing package's output, so the proof cannot be a
// line read from a green log — the green `ok` line IS the proof that no
// boot went unserved. TestMain logs the counts all the same, and B3
// (env_boot_pins_test.go) reads zero at test time.
package server

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/testutil/dbtemplate"
)

// noBaselineDBEnv is the opt-out, the bisection valve: set (any value),
// the wrapper runs the root's own db.Open and Migrate at every root.
const noBaselineDBEnv = "TESTORAMA_NO_BASELINE_DB"

var (
	// envBoots counts every boot through the wrapper, optOutBoots those
	// of them that ran under the opt-out (its boots are fresh by design
	// and are never read for freshness), and freshEnvBoots the boots
	// outside the opt-out that found no schema. Atomics: the parallel
	// roots boot on their own goroutines and TestMain reads after
	// m.Run().
	envBoots      atomic.Int64
	optOutBoots   atomic.Int64
	freshEnvBoots atomic.Int64

	// freshRoots counts each fresh boot by the root that asked (its
	// function and the line of its ask), so the failure can name them.
	// Written on the fresh path alone, read by TestMain after m.Run().
	freshMu    sync.Mutex
	freshRoots = map[string]int{}
)

// baselineDBOptedOut reports whether the opt-out is set.
func baselineDBOptedOut() bool { return os.Getenv(noBaselineDBEnv) != "" }

// envBootCounts answers the boots that went through the wrapper and
// those among them, outside the opt-out, that found no schema.
func envBootCounts() (boots, fresh int64) {
	return envBoots.Load(), freshEnvBoots.Load()
}

// envBootReport is the line TestMain logs once the tests ran: the counts
// and where they came from, read once.
func envBootReport() string {
	return envBootReportLine(envBoots.Load(), optOutBoots.Load(), freshEnvBoots.Load())
}

// envBootReportLine is the counts' line over a recorded state: the boots
// through the wrapper, those of them under the opt-out, and the fresh
// ones outside it.
func envBootReportLine(boots, optOut, fresh int64) string {
	return fmt.Sprintf("env boot: %d boot(s) through the wrapper, %d of them under %s=1; fresh env boots %d (found no schema when opened outside the opt-out)",
		boots, optOut, noBaselineDBEnv, fresh)
}

// envBootCheck is TestMain's post-run check (N1): a fresh boot counted
// outside the opt-out is a boot the copy did not serve, and the binary
// fails on one, naming the count and the roots. It reads no environment:
// what the wrapper counted stands, whatever a test set or unset since.
func envBootCheck() error {
	return checkEnvBoots(freshEnvBoots.Load(), freshRootNames())
}

// checkEnvBoots is the check over a recorded state: nil at zero fresh
// boots, else an error naming the count and the roots.
func checkEnvBoots(fresh int64, roots []string) error {
	if fresh == 0 {
		return nil
	}
	return fmt.Errorf("fresh env boots %d outside the opt-out: a boot the copy did not serve (design 5a, B3): %s", fresh, strings.Join(roots, ", "))
}

// freshRootNames lists the roots that booted fresh, each with its count,
// in a stable order.
func freshRootNames() []string {
	freshMu.Lock()
	defer freshMu.Unlock()
	names := make([]string, 0, len(freshRoots))
	for root, n := range freshRoots {
		names = append(names, fmt.Sprintf("%s x%d", root, n))
	}
	sort.Strings(names)
	return names
}

// askingRoot names the root that asked for a boot: the first frame
// outside this file on the stack (the wrapper's own frames skipped, so
// the depth of its helpers does not matter).
func askingRoot() string {
	pcs := make([]uintptr, 64)
	frames := runtime.CallersFrames(pcs[:runtime.Callers(2, pcs)])
	for {
		frame, more := frames.Next()
		if frame.Function == "" {
			break
		}
		if !strings.HasSuffix(frame.File, "env_boot_test.go") {
			fn := frame.Function
			if i := strings.LastIndex(fn, "/"); i >= 0 {
				fn = fn[i+1:]
			}
			return fmt.Sprintf("%s (%s:%d)", fn, filepath.Base(frame.File), frame.Line)
		}
		if !more {
			break
		}
	}
	return "a root the call stack does not name"
}

// openEnvDB opens path, the SQLite file of a test environment under the
// test's own directory, and answers its handle, migrated and ready for
// the root's seeds. Under the opt-out the root's own chain runs. Else a
// path that does not exist receives a copy of the template first (the
// ask fails the test when the build failed or the copy is torn), and a
// path that exists is opened as it is: never a copy over it, never a
// Migrate. The handle's pools are the root's to close.
func openEnvDB(t testing.TB, ctx context.Context, path string) (*db.DB, error) {
	t.Helper()
	if baselineDBOptedOut() {
		envBoots.Add(1)
		optOutBoots.Add(1)
		d, err := db.Open(ctx, "sqlite://"+path)
		if err != nil {
			return nil, err
		}
		if err := d.Migrate(ctx); err != nil {
			_ = d.Close()
			return nil, fmt.Errorf("migrate: %w", err)
		}
		return d, nil
	}
	if _, err := os.Lstat(path); errors.Is(err, fs.ErrNotExist) {
		dbtemplate.Copy(t, filepath.Dir(path), filepath.Base(path))
	} else if err != nil {
		return nil, err
	}
	d, err := db.Open(ctx, "sqlite://"+path)
	if err != nil {
		return nil, err
	}
	if err := countEnvBoot(ctx, d); err != nil {
		_ = d.Close()
		return nil, err
	}
	return d, nil
}

// countEnvBoot counts a boot through the wrapper, FRESH when the
// database it opened carries no table: read after the open, before any
// write, so an empty file and a missing one read alike and a copy of
// the template never does. A fresh boot is recorded by its root. A read
// that fails is the boot's failure. Called outside the opt-out alone.
func countEnvBoot(ctx context.Context, d *db.DB) error {
	envBoots.Add(1)
	var tables int
	if err := d.Read.QueryRowContext(ctx, `SELECT count(*) FROM sqlite_master WHERE type = 'table'`).Scan(&tables); err != nil {
		return fmt.Errorf("reading the schema of the database the boot opened: %w", err)
	}
	if tables == 0 {
		root := askingRoot()
		freshMu.Lock()
		freshRoots[root]++
		freshMu.Unlock()
		freshEnvBoots.Add(1)
	}
	return nil
}
