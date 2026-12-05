// The env boot's pins (fix-server-battery-bound R-B3, design 5a; the
// wrapper is env_boot_test.go). B2, the existence predicate, and B3, the
// boot count, each red under its named mutant, shown in the lane's report;
// B3 has two teeth, the test below and TestMain's post-run check (N1 of
// the round-4 review: the binary fails on a fresh boot even when every
// test passed, since go test discards a passing package's output).
package server

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// B2, the existence predicate (design 5a): a boot over a path that
// already holds a database asks for no copy and opens the file as it
// is — the rows of the earlier boot are still there, in the same file.
// Mutant: the wrapper's check dropped, so a second boot asks on an
// existing path; dbtemplate refuses the ask, and this is red here as
// TestPluginsPepperSurvivesRestart and TestTusResumeAcrossServerRestart
// are red with it.
func TestEnvBootOverExistingDatabaseKeepsIt(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "keep.db")
	ctx := context.Background()
	first, err := openEnvDB(t, ctx, path)
	if err != nil {
		t.Fatalf("the first boot: %v", err)
	}
	// A row only the first boot writes: the template carries none.
	if _, err := first.Write.ExecContext(ctx, `INSERT INTO projects (id, name, created_at) VALUES ('boot_b2_kept', 'kept by the first boot', 1)`); err != nil {
		t.Fatalf("the first boot's row: %v", err)
	}
	if err := first.Close(); err != nil {
		t.Fatalf("close the first boot's database: %v", err)
	}
	before, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}

	second, err := openEnvDB(t, ctx, path)
	if err != nil {
		t.Fatalf("the second boot, over the database that stands: %v", err)
	}
	defer second.Close()
	after, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if !os.SameFile(before, after) {
		t.Fatal("the second boot replaced the database file: a boot over an existing path opens it as it is")
	}
	var name string
	if err := second.Read.QueryRowContext(ctx, `SELECT name FROM projects WHERE id = 'boot_b2_kept'`).Scan(&name); err != nil {
		t.Fatalf("the first boot's row did not survive the second boot: %v", err)
	}
	if name != "kept by the first boot" {
		t.Fatalf("the row reads %q", name)
	}
}

// B3, the boot-count pin (design 5a): with the template in force an
// env-booting test reads ZERO fresh boots — the wrapper counts a boot
// fresh when the database it opened carried no schema, which under the
// template is a boot the copy did not serve. Mutant: the wrapper's copy
// skipped — the boots below find no schema and the count reads two, and
// TestMain's check then fails the binary as well. Skipped under the
// opt-out, where every boot is fresh by design.
func TestEnvBootFreshCountReadsZero(t *testing.T) {
	t.Parallel()
	if baselineDBOptedOut() {
		t.Skipf("%s=1: per-test migration at every root, so every boot is fresh by design", noBaselineDBEnv)
	}
	before, _ := envBootCounts()
	// An env through a root, and a database through the wrapper itself.
	bootNoneGateEnv(t, false)
	d, err := openEnvDB(t, context.Background(), filepath.Join(t.TempDir(), "b3.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	boots, fresh := envBootCounts()
	if fresh != 0 {
		t.Fatalf("fresh env boots %d: with the template in force a boot that finds no schema is a boot the copy did not serve (%d boot(s) through the wrapper, %d since this test began)", fresh, boots, boots-before)
	}
	if boots-before < 2 {
		t.Fatalf("the wrapper counted %d boot(s) since this test began, want its two at least", boots-before)
	}
}

// TestMain's post-run check over a recorded state: nothing at zero; at
// one fresh boot or more an error naming the count and every root, so
// the failing binary's log says who booted fresh. The end of the chain
// — a PASSING binary that exits 1 on a fresh boot — is shown by the
// lane's mutant run, not from inside a binary that must pass.
func TestEnvBootCheckFailsAFreshBootNamingItsRoots(t *testing.T) {
	t.Parallel()
	if err := checkEnvBoots(0, nil); err != nil {
		t.Fatalf("zero fresh boots, yet the check fails: %v", err)
	}
	roots := []string{"server_test.newAuthEnv (it_auth_test.go:40) x3", "server.bootSweepEnv (it_security_sweep_internal_test.go:72) x1"}
	err := checkEnvBoots(4, roots)
	if err == nil {
		t.Fatal("four fresh boots, yet the check passes")
	}
	msg := err.Error()
	for _, want := range append([]string{"fresh env boots 4"}, roots...) {
		if !strings.Contains(msg, want) {
			t.Errorf("the check's error %q lacks %q", msg, want)
		}
	}
}

// A fresh boot is recorded by the root that asked: askingRoot names the
// first frame outside the wrapper's file, this test when it asks.
func TestEnvBootAskingRootNamesTheAskingFrame(t *testing.T) {
	t.Parallel()
	root := askingRoot()
	if !strings.HasPrefix(root, "server.TestEnvBootAskingRootNamesTheAskingFrame (env_boot_pins_test.go:") {
		t.Fatalf("askingRoot read %q, want this test's function and file", root)
	}
}

// The counts' log line carries both counts and where the boots came
// from, so the opt-out's boots can never read as the template's.
func TestEnvBootReportNamesTheCounts(t *testing.T) {
	t.Parallel()
	boots, fresh := envBootCounts()
	line := envBootReport()
	for _, want := range []string{"env boot:", fmt.Sprintf("%d boot(s) through the wrapper", boots), noBaselineDBEnv + "=1", fmt.Sprintf("fresh env boots %d", fresh)} {
		if !strings.Contains(line, want) {
			t.Errorf("the counts' line %q lacks %q", line, want)
		}
	}
}
