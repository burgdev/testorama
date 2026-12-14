// The env boot's template (owner ruling, openspec add-ci-speed; completed
// by fix-server-battery-bound R-B3): ONE migrated schema per test binary,
// a copy for every env. The template is internal/testutil/dbtemplate's
// (built once per binary through db.Open and Migrate, the production
// path) and every env root of this package's tests — newEnv and the
// thirty-two others — opens a copy of it, or the file an earlier boot of
// the same test left, through server.OpenEnvDB (env_boot_test.go): the
// per-test migration chain is gone from every root, and with it the
// add-ci-speed builder this file carried (migratedBaseline,
// copyMigratedBaseline): one mechanism.
//
// The template is migrated but EMPTY (no seeded rows): every IT starts
// from exactly the state it saw before (fresh schema, clean sqlite
// sequences), so no assertion anywhere shifts. "Seeded" in the ruling
// means ready-to-use; seeding shared fixture rows would change every
// test's visible IDs and break the suite's from-scratch semantics.
//
// Lazy by design: a focused `go test -run TestX` that never boots an
// env pays nothing — the template builds on the first env's ask, and
// TestMain removes it after the run.
package server_test

import (
	"fmt"
	"os"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/server"
	"github.com/burgdev/testorama/internal/testutil/dbtemplate"
)

// TestMain lowers the password hash to bcrypt's floor for the whole
// binary (R-B1, Z2's call), runs the post-run checks, logs the env boot
// counts, then removes the template's root before the exit. THE CHECK
// (N1 of the round-4 review): outside the opt-out, a boot that found no
// schema is a boot the copy did not serve, and the binary FAILS on one
// even when every test passed — go test discards a passing package's
// output (no -v, no -json), so the counts cannot be read from a green
// shard's log: the green `ok` line itself is the proof of zero fresh
// boots. A root the binary failed to remove is its failure too: a zero
// exit code becomes one.
//
// THE SECOND CHECK (openspec fix-server-red-set-2, R2): a shell-reading
// test that SKIPPED in a binary which carries the web bundle hid a
// regression of the built product — the binary fails on one, naming the
// tests. The bundle ABSENT, such a skip is lawful (nothing to read) and
// the counts' line says how many there were: the absence is never silent.
func TestMain(m *testing.M) {
	restoreCost := auth.SetPasswordCostForTest(bcrypt.MinCost)
	code := m.Run()
	restoreCost()
	if err := server.EnvBootCheck(); err != nil {
		fmt.Fprintln(os.Stderr, "env boot: "+err.Error())
		if code == 0 {
			code = 1
		}
	}
	if err := server.ShellSkipCheck(); err != nil {
		fmt.Fprintln(os.Stderr, "web bundle: "+err.Error())
		if code == 0 {
			code = 1
		}
	}
	fmt.Println(server.EnvBootReport() + server.ShellSkipReport())
	if err := dbtemplate.Remove(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		if code == 0 {
			code = 1
		}
	}
	os.Exit(code)
}
