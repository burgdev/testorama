package main

// pg_skip_guard_test.go — direct unit pin for scripts/ci/pg-skip-guard.sh
// (openspec add-ci-pg-s3-e2e, design 5, ruling R10). Precedent:
// ci_fast_path_test.go, compile_slot_test.go, web_workers_test.go and
// typos_count_test.go in this package run scripts/*.sh directly inside
// temp repos without touching the justfile or live repo history. Putting
// this pin here runs it automatically in Tier 1 (just test), Tier 2 (just
// check) and CI (go-sweep): no Docker, no network — the logs, the package
// sources and the server battery's test list are synthetic. The synthetic
// package sources live as FILES under testdata/pg-skip-guard/ and are
// copied into the temp repo (newPGGuardRepo): never Go text inside a
// _test.go file, which the guard's line-based reader would take for code.
//
// NAMED MUTANTS (each turns its case red; the script's header carries the
// same list):
//   M-GUARD-1: widening the docker-skip match to every `--- SKIP` turns
//     TestPGSkipGuardAnotherWordingReportedGreen red;
//   M-GUARD-2: a round-robin off by one (the slice from index SHARD instead
//     of SHARD-1) turns TestPGSkipGuardServerSlice red;
//   M-GUARD-3: the slow filter read from the other event (--skip-slow
//     ignored, or applied when it is 0) turns TestPGSkipGuardServerSlice red;
//   M-GUARD-4: dropping the missing-file check turns
//     TestPGSkipGuardMissingLogAndListRed red; dropping the zero-container
//     check turns TestPGSkipGuardExpectedLegRed and the slice case red;
//   M-GUARD-5: a closure that stops at the importing file (no fixed point
//     over helpers and methods) turns TestPGSkipGuardClosureReach red;
//   M-GUARD-6: a fixture leaking back into a _test.go file of this package
//     (Go text with a container root inside a raw string) turns
//     TestPGSkipGuardSelfCheckOnTheRealCheckout red — the guard's reader is
//     line-based; by construction the fixtures live under testdata/, and
//     the self-case reads the real checkout every time the pin runs;
//   M-GUARD-7: the package list read one line at a time (the workflow hands
//     one package a LINE) turns TestPGSkipGuardSweepShapeNewlineSeparated
//     red.

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const pgSkipGuardScript = "../../scripts/ci/pg-skip-guard.sh"

// pgGuardTools skips only if a tool the guard needs is absent on PATH.
func pgGuardTools(t *testing.T) (script string, repo string) {
	t.Helper()
	for _, tool := range []string{"bash", "awk", "sed", "grep", "wc", "basename"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("pg-skip-guard: %s not on PATH", tool)
		}
	}
	scriptAbs, err := filepath.Abs(pgSkipGuardScript)
	if err != nil {
		t.Fatalf("abs: %v", err)
	}
	if _, err := os.Stat(scriptAbs); err != nil {
		t.Fatalf("pg-skip-guard.sh: %v", err)
	}
	return scriptAbs, newPGGuardRepo(t)
}

// pgGuardFixtureModule is the synthetic module the pin runs the guard over,
// as files under testdata/ (which the go tool ignores and the guard never
// reads: it reads the _test.go files of a package directory alone). The
// sources are NOT raw strings in this file: the guard's reader is line-based
// and would take Go text inside a function's body for real code — the code
// review's D1, where this package reported its own fixtures as gated tests
// and the sweep leg holding it was expected to start a container.
const pgGuardFixtureModule = "testdata/pg-skip-guard"

// newPGGuardRepo copies the fixture module into a temp directory: one
// package with a container root, a helper, a method and three tests (two
// gated, one not), a package with no root, the server package with a
// two-hop root, and the slow-family manifest the battery reads.
func newPGGuardRepo(t *testing.T) string {
	t.Helper()
	src, err := filepath.Abs(pgGuardFixtureModule)
	if err != nil {
		t.Fatalf("abs: %v", err)
	}
	repo := t.TempDir()
	err = filepath.WalkDir(src, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path) //nolint:gosec // G304: a file under this package's own testdata/pg-skip-guard, walked from its absolute path
		if err != nil {
			return err
		}
		full := filepath.Join(repo, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o700); err != nil {
			return err
		}
		return os.WriteFile(full, data, 0o600) //nolint:gosec // G703: full is the temp repo joined with the relative path of a file walked from this package's own testdata/pg-skip-guard (filepath.Rel of the walked path: no dot-dot, no untrusted input)
	})
	if err != nil {
		t.Fatalf("copy the fixture module: %v", err)
	}
	return repo
}

// runPGSkipGuard runs the guard in the temp repo with a scrubbed environment
// plus the given variables, and returns its stdout, stderr and exit code.
func runPGSkipGuard(t *testing.T, scriptAbs, repoDir string, env map[string]string, args ...string) (stdout, stderr string, exitCode int) {
	t.Helper()
	argv := append([]string{scriptAbs, "--repo", repoDir}, args...)
	cmd := exec.Command("bash", argv...) //nolint:gosec // G204: the repository's own scripts/ci/pg-skip-guard.sh on fixed test args in t.TempDir(); no untrusted input
	cmd.Dir = repoDir
	var childEnv []string
	for _, kv := range os.Environ() {
		name, _, _ := strings.Cut(kv, "=")
		if name == "PG_SKIP_GUARD" {
			continue
		}
		childEnv = append(childEnv, kv)
	}
	for k, v := range env {
		childEnv = append(childEnv, k+"="+v)
	}
	cmd.Env = childEnv
	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf
	err := cmd.Run()
	code := 0
	var ee *exec.ExitError
	switch {
	case errors.As(err, &ee):
		code = ee.ExitCode()
	case err != nil:
		t.Fatalf("exec pg-skip-guard.sh: %v", err)
	}
	return outBuf.String(), errBuf.String(), code
}

var (
	pgFlagged   = map[string]string{"PG_SKIP_GUARD": "1"}
	pgUnflagged = map[string]string{}
)

const (
	vocabSkipLog  = "=== RUN   TestPGParity\n    pg_test.go:12: docker/Postgres unavailable — skipped: no daemon\n--- SKIP: TestPGParity (0.00s)\n=== RUN   TestPlain\n--- PASS: TestPlain (0.00s)\nPASS\nok  \tgithub.com/burgdev/testorama/internal/db\t0.012s\n"
	shortSkipLog  = "=== RUN   TestPGParity\n2026/12/18 04:36:17 🐳 Creating container for image postgres:17-alpine\n2026/12/18 04:36:18 🐳 Creating container for image testcontainers/ryuk:0.14.0\n    pg_test.go:12: skipping in -short mode\n--- SKIP: TestPGParity (0.01s)\n--- PASS: TestPlain (0.00s)\n"
	garageSkipLog = "=== RUN   TestS3ConformanceGarage\n    s3_garage_test.go:40: docker/Garage unavailable — S3 conformance skipped: no daemon\n--- SKIP: TestS3ConformanceGarage (0.00s)\n"
)

func writeLog(t *testing.T, name, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatalf("write log: %v", err)
	}
	return p
}

// TestPGSkipGuardClosureReach pins the closure: a test is gated through a
// helper, through a method, and through two hops in another package; a
// package without a root has none. M-GUARD-5 (a closure without the fixed
// point) names TestPGParity alone and turns this red.
func TestPGSkipGuardClosureReach(t *testing.T) {
	scriptAbs, repo := pgGuardTools(t)
	// The workflow's shape: one package a line (scripts/go-sweep-shard.sh prints
	// one a line), the module-prefixed form first.
	stdout, _, code := runPGSkipGuard(t, scriptAbs, repo, pgUnflagged,
		"--packages", "github.com/burgdev/testorama/internal/db\ninternal/server\ninternal/plain", "--log", writeLog(t, "plain.log", "--- PASS: TestNothing (0.00s)\n"))
	if code != 0 {
		t.Fatalf("exit %d\nstdout:\n%s", code, stdout)
	}
	for _, want := range []string{
		"internal/db: gated tests (2): TestPGParity TestViaMethod",
		"internal/server: gated tests (1): TestServerGated",
		"internal/plain: no gated test",
	} {
		if !strings.Contains(stdout, want) {
			t.Errorf("stdout missing %q\nstdout:\n%s", want, stdout)
		}
	}
}

// TestPGSkipGuardVocabularySkipRedUnderFlag: one docker-skip, red under the
// flag, naming the test and its message.
func TestPGSkipGuardVocabularySkipRedUnderFlag(t *testing.T) {
	scriptAbs, repo := pgGuardTools(t)
	log := writeLog(t, "db.log", vocabSkipLog)
	stdout, stderr, code := runPGSkipGuard(t, scriptAbs, repo, pgFlagged, "--packages", "internal/db", "--leg", "sweep-3", "--log", log)
	if code != 1 {
		t.Fatalf("exit %d, want 1\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	for _, want := range []string{"docker-skip: TestPGParity", "docker/Postgres unavailable", "1 docker-skip(s)"} {
		if !strings.Contains(stdout+stderr, want) {
			t.Errorf("output missing %q\nstdout:\n%s\nstderr:\n%s", want, stdout, stderr)
		}
	}
}

// TestPGSkipGuardUnflaggedGreenWithCounts: the same log without the flag is
// green and states its counts.
func TestPGSkipGuardUnflaggedGreenWithCounts(t *testing.T) {
	scriptAbs, repo := pgGuardTools(t)
	log := writeLog(t, "db.log", vocabSkipLog)
	stdout, _, code := runPGSkipGuard(t, scriptAbs, repo, pgUnflagged, "--packages", "internal/db", "--leg", "sweep-3", "--log", log)
	if code != 0 {
		t.Fatalf("exit %d, want 0\nstdout:\n%s", code, stdout)
	}
	if want := "pg-suites: sweep-3: service containers 0, docker-skips 1, other skips 0"; !strings.Contains(stdout, want) {
		t.Errorf("stdout missing %q\nstdout:\n%s", want, stdout)
	}
}

// TestPGSkipGuardAnotherWordingReportedGreen: a `-short` skip in a package
// whose container started is reported, never fatal — and the reaper's line
// is not a service container. M-GUARD-1 turns this red.
func TestPGSkipGuardAnotherWordingReportedGreen(t *testing.T) {
	scriptAbs, repo := pgGuardTools(t)
	log := writeLog(t, "db.log", shortSkipLog)
	stdout, stderr, code := runPGSkipGuard(t, scriptAbs, repo, pgFlagged, "--packages", "internal/db", "--leg", "sweep-3", "--log", log)
	if code != 0 {
		t.Fatalf("exit %d, want 0\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	for _, want := range []string{"service containers 1, docker-skips 0, other skips 1", "reaper lines 1"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("stdout missing %q\nstdout:\n%s", want, stdout)
		}
	}
}

// TestPGSkipGuardMissingLogAndListRed: a log the guard was promised and
// cannot read is named and red; so is a missing or empty test list.
// M-GUARD-4 turns this red.
func TestPGSkipGuardMissingLogAndListRed(t *testing.T) {
	scriptAbs, repo := pgGuardTools(t)
	missing := filepath.Join(t.TempDir(), "never-written.log")
	stdout, stderr, code := runPGSkipGuard(t, scriptAbs, repo, pgFlagged, "--packages", "internal/plain", "--leg", "sweep-2", "--log", missing)
	if code != 1 || !strings.Contains(stderr+stdout, "never-written.log") {
		t.Fatalf("missing log: exit %d, want 1 naming the file\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	empty := writeLog(t, "server-tests.txt", "")
	stdout, stderr, code = runPGSkipGuard(t, scriptAbs, repo, pgFlagged, "--packages", "internal/server",
		"--test-list", empty, "--server-shard", "2", "--server-shards", "4", "--skip-slow", "0", "--log", writeLog(t, "server.log", "PASS\n"))
	if code != 1 || !strings.Contains(stderr+stdout, "server-tests.txt") {
		t.Fatalf("empty list: exit %d, want 1 naming the list\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
}

// TestPGSkipGuardExpectedLegRed: a package that should hold a gated test
// and started no SERVICE container is red (the reaper's line alone does not
// count); a package that should hold none is green at zero.
func TestPGSkipGuardExpectedLegRed(t *testing.T) {
	scriptAbs, repo := pgGuardTools(t)
	zero := writeLog(t, "zero.log", "2026/12/18 04:36:17 🐳 Creating container for image testcontainers/ryuk:0.14.0\n--- PASS: TestPlain (0.00s)\nok  \tgithub.com/burgdev/testorama/internal/db\t1.000s\n")
	stdout, stderr, code := runPGSkipGuard(t, scriptAbs, repo, pgFlagged, "--packages", "github.com/burgdev/testorama/internal/db", "--leg", "heavy-db", "--log", zero)
	if code != 1 || !strings.Contains(stderr+stdout, "expected a service container and started none") {
		t.Fatalf("expected leg: exit %d, want 1 with the zero-container line\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	stdout, _, code = runPGSkipGuard(t, scriptAbs, repo, pgFlagged, "--packages", "internal/plain", "--leg", "sweep-2", "--log", zero)
	if code != 0 || !strings.Contains(stdout, "not expected to start a service container") {
		t.Fatalf("not expected: exit %d, want 0 with the not-expected line\nstdout:\n%s", code, stdout)
	}
	started := writeLog(t, "started.log", "2026/12/18 04:36:17 🐳 Creating container for image postgres:17-alpine\n--- PASS: TestPGParity (5.00s)\n")
	if _, _, code = runPGSkipGuard(t, scriptAbs, repo, pgFlagged, "--packages", "internal/db", "--leg", "heavy-db", "--log", started); code != 0 {
		t.Fatalf("started leg: exit %d, want 0", code)
	}
}

// TestPGSkipGuardServerSlice pins D10: a server leg is expected exactly when
// its slice of the battery's own partition — the list's order, the event's
// slow filter, the round-robin — holds a gated test. The list below puts the
// one gated server test (TestServerGated) at index 1 and a slow family name
// at index 0: on four shards, shard 2's slice (indices 1, 5) holds it and
// shard 1's (0, 4) does not; with the slow filter on, index 0 is dropped and
// shard 1's slice becomes (0, 4) of the kept list — TestServerGated first.
// M-GUARD-2 (a round-robin off by one) and M-GUARD-3 (the slow filter from
// the other event) turn this red.
func TestPGSkipGuardServerSlice(t *testing.T) {
	scriptAbs, repo := pgGuardTools(t)
	list := writeLog(t, "server-tests.txt", "TestSlow\nTestServerGated\nTestA\nTestB\nTestC\nTestD\nTestE\nTestServerPlain\n")
	zero := writeLog(t, "server.log", "--- PASS: TestA (0.00s)\nok  \tgithub.com/burgdev/testorama/internal/server\t1.000s\n")
	started := writeLog(t, "server-started.log", "2026/12/18 04:36:17 🐳 Creating container for image postgres:17-alpine\n--- PASS: TestServerGated (5.00s)\n")
	run := func(shard, skipSlow, log string) (string, string, int) {
		return runPGSkipGuard(t, scriptAbs, repo, pgFlagged, "--packages", "internal/server", "--leg", "server-"+shard,
			"--test-list", list, "--server-shard", shard, "--server-shards", "4", "--skip-slow", skipSlow, "--log", log)
	}
	// push event (no filter): shard 1 holds none — green at zero; shard 2 holds it — red at zero, green once started.
	stdout, _, code := run("1", "0", zero)
	if code != 0 || !strings.Contains(stdout, "gated among them (0): none") || !strings.Contains(stdout, "not expected") {
		t.Fatalf("shard 1/4, filter off, zero containers: exit %d, want 0 and not expected\nstdout:\n%s", code, stdout)
	}
	stdout, stderr, code := run("2", "0", zero)
	if code != 1 || !strings.Contains(stderr+stdout, "gated among them (1): TestServerGated") || !strings.Contains(stderr, "expected a service container") {
		t.Fatalf("shard 2/4, filter off, zero containers: exit %d, want 1 naming TestServerGated\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if _, _, code = run("2", "0", started); code != 0 {
		t.Fatalf("shard 2/4, filter off, container started: exit %d, want 0", code)
	}
	// PR event (filter on): index 0 dropped, shard 1 now holds TestServerGated — red at zero.
	stdout, stderr, code = run("1", "1", zero)
	if code != 1 || !strings.Contains(stdout, "slow filter on (1 prefixes): 7 tests kept") || !strings.Contains(stderr, "expected a service container") {
		t.Fatalf("shard 1/4, filter on, zero containers: exit %d, want 1 (the filter moved the slice)\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if _, _, code = run("1", "1", started); code != 0 {
		t.Fatalf("shard 1/4, filter on, container started: exit %d, want 0", code)
	}
}

// TestPGSkipGuardStorageSuiteLineIsNamed: the moved S3 conformance suite's
// skip line (design R11) is a docker-skip the guard names.
func TestPGSkipGuardStorageSuiteLineIsNamed(t *testing.T) {
	scriptAbs, repo := pgGuardTools(t)
	stdout, stderr, code := runPGSkipGuard(t, scriptAbs, repo, pgFlagged, "--packages", "internal/db", "--leg", "sweep-3", "--log", writeLog(t, "storage.log", garageSkipLog))
	if code != 1 {
		t.Fatalf("exit %d, want 1\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	for _, want := range []string{"docker-skip: TestS3ConformanceGarage", "docker/Garage unavailable"} {
		if !strings.Contains(stdout+stderr, want) {
			t.Errorf("output missing %q\nstdout:\n%s\nstderr:\n%s", want, stdout, stderr)
		}
	}
}

// TestPGSkipGuardSelfCheckOnTheRealCheckout runs the guard on THIS
// checkout: cmd/devtool — the package that carries the pin's synthetic
// sources — must report no gated test. The guard's reader is line-based,
// so a fixture written at column 0 inside this file's raw strings would
// read as a real function here, the sweep leg holding cmd/devtool would be
// expected to start a container, and the change's own run would be red
// (the code review's D1). M-GUARD-6 turns this red.
func TestPGSkipGuardSelfCheckOnTheRealCheckout(t *testing.T) {
	scriptAbs, _ := pgGuardTools(t)
	real, err := filepath.Abs("../..")
	if err != nil {
		t.Fatalf("abs: %v", err)
	}
	if _, err := os.Stat(filepath.Join(real, "scripts", "ci", "pg-skip-guard.sh")); err != nil {
		t.Fatalf("the real checkout is not where this test expects it: %v", err)
	}
	stdout, stderr, code := runPGSkipGuard(t, scriptAbs, real, pgFlagged, "--packages", "cmd/devtool", "--leg", "self", "--log", writeLog(t, "self.log", "--- PASS: TestPGSkipGuardSelfCheckOnTheRealCheckout (0.00s)\nok  \tgithub.com/burgdev/testorama/cmd/devtool\t0.100s\n"))
	if code != 0 {
		t.Fatalf("exit %d, want 0\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if want := "pg-suites: cmd/devtool: no gated test"; !strings.Contains(stdout, want) {
		t.Errorf("the guard sees a gated test in the package that carries the pin's fixtures:\nstdout:\n%s", stdout)
	}
}

// TestPGSkipGuardSweepShapeNewlineSeparated pins the workflow's package
// list: one package a LINE (the sweep step hands "$(bash
// scripts/go-sweep-shard.sh "$SHARD" 6)" to --packages). Every line is
// read — the gated package may sit anywhere but first. M-GUARD-7 (a read
// that takes the first line alone) leaves the leg not expected and turns
// this red.
func TestPGSkipGuardSweepShapeNewlineSeparated(t *testing.T) {
	scriptAbs, repo := pgGuardTools(t)
	list := "internal/plain\ninternal/plain\ninternal/db\ninternal/plain"
	zero := writeLog(t, "sweep.log", "--- PASS: TestPlain (0.00s)\nok  \tgithub.com/burgdev/testorama/internal/plain\t1.000s\n")
	stdout, stderr, code := runPGSkipGuard(t, scriptAbs, repo, pgFlagged, "--packages", list, "--leg", "sweep", "--log", zero)
	if code != 1 || !strings.Contains(stderr, "expected a service container and started none") {
		t.Fatalf("newline list, gated third, zero containers: exit %d, want 1 (every line read)\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	for _, want := range []string{"pg-suites: internal/plain: no gated test", "pg-suites: internal/db: gated tests (2): TestPGParity TestViaMethod"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("stdout missing %q\nstdout:\n%s", want, stdout)
		}
	}
	started := writeLog(t, "sweep-started.log", "2026/12/18 04:36:17 🐳 Creating container for image postgres:17-alpine\n--- PASS: TestPGParity (5.00s)\n")
	if _, _, code = runPGSkipGuard(t, scriptAbs, repo, pgFlagged, "--packages", list, "--leg", "sweep", "--log", started); code != 0 {
		t.Fatalf("newline list, container started: exit %d, want 0", code)
	}
}
