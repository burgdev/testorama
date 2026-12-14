// The env boot's pins (fix-server-battery-bound R-B3, design 5a; the
// wrapper is env_boot_test.go). B2, the existence predicate, and B3, the
// boot count, each red under its named mutant, shown in the lane's report;
// B3 has two teeth, the test below and TestMain's post-run check (N1 of
// the round-4 review: the binary fails on a fresh boot even when every
// test passed, since go test discards a passing package's output).
package server

import (
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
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

// The counts' log line carries all three counts and the valve's name, so
// the opt-out's boots can never read as the template's. Checked over a
// recorded state: the live line's counts move under the parallel roots
// (a boot landing between two reads), so the live line is read for its
// shape alone.
func TestEnvBootReportNamesTheCounts(t *testing.T) {
	t.Parallel()
	line := envBootReportLine(198, 12, 3)
	for _, want := range []string{"env boot: 198 boot(s) through the wrapper", "12 of them under " + noBaselineDBEnv + "=1", "fresh env boots 3 (found no schema when opened outside the opt-out)"} {
		if !strings.Contains(line, want) {
			t.Errorf("the counts' line %q lacks %q", line, want)
		}
	}
	if live := envBootReport(); !reportShape.MatchString(live) {
		t.Errorf("the live counts' line %q is not the counts' line's shape", live)
	}
}

// reportShape is the counts' line's shape, the counts as numbers.
var reportShape = regexp.MustCompile(`^env boot: [0-9]+ boot\(s\) through the wrapper, [0-9]+ of them under ` + regexp.QuoteMeta(noBaselineDBEnv) + `=1; fresh env boots [0-9]+ \(found no schema when opened outside the opt-out\)$`)

// B1, the static oracle (design 5a): in this package's test files
// internal/db's Open and Migrate stand in the wrapper alone (its opt-out
// branch runs the chain; its other opens serve the copy or the file that
// stands) and in the Postgres twins (their dialect's chain); any other
// site is a from-scratch migration a root reverted to. The scan reads the
// sources through the AST, so a comment cannot hide a call and a call
// cannot hide behind an alias or a dot import, and it names the file, the
// line and the function. An allowlist entry the sources no longer carry
// fails the pin too: a dead entry is a pin that checks nothing. Mutant: a
// root reverts to its own db.Open and Migrate — red naming the file and
// the function.
var b1Allowlist = map[string]string{ // the file -> the one function where Open and Migrate may stand
	"env_boot_test.go":                     "openEnvDB",
	"it_security_tenancy_postgres_test.go": "newPGAuthEnv",
	"postgres_test.go":                     "newPGEnv",
}

func TestEnvBootStaticOracleNoFromScratchMigration(t *testing.T) {
	t.Parallel()
	ents, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	files, sites := 0, 0
	carried := map[string]map[string]bool{} // file -> the kinds seen in its allowlisted function
	for _, e := range ents {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, "_test.go") {
			continue
		}
		files++
		src, err := os.ReadFile(name) //nolint:gosec // this package's own test sources, listed by the directory the test runs in: nothing is tainted
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range fromScratchSites(t, name, src) {
			sites++
			if b1Allowlist[name] == s.fn {
				if carried[name] == nil {
					carried[name] = map[string]bool{}
				}
				carried[name][s.kind] = true
				continue
			}
			t.Errorf("%s:%d: db's %s stands in %s: a from-scratch migration outside the wrapper and the Postgres twins (design 5a; route the root through openEnvDB)", name, s.line, s.kind, s.fn)
		}
	}
	if files == 0 {
		t.Fatal("no test source in the package: the scan walked nothing, refusing to pass")
	}
	for file, fn := range b1Allowlist {
		for _, kind := range []string{"Open", "Migrate"} {
			if !carried[file][kind] {
				t.Errorf("the allowlist names %s (%s) for %s, which the sources no longer carry there: a dead entry is a pin that checks nothing", file, fn, kind)
			}
		}
	}
	t.Logf("B1: %d test file(s) read, %d Open/Migrate site(s), %d allowlisted function(s), each carrying both", files, sites, len(b1Allowlist))
}

// A fromScratchSite is one reference to internal/db's Open, or to a
// Migrate method, in a test source.
type fromScratchSite struct {
	kind string // Open or Migrate
	pos  token.Pos
	line int
	fn   string // the enclosing named function, or "<package level>"
}

const dbImportPath = "github.com/burgdev/testorama/internal/db"

// fromScratchSites reads one test source for the sites B1 forbids: a
// reference to db.Open through the import's local name (an alias
// included) or through a dot import, and a call of Migrate on any value
// (the module's one Migrate method is (*db.DB).Migrate).
func fromScratchSites(t *testing.T, name string, src []byte) []fromScratchSite {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, name, src, 0)
	if err != nil {
		t.Fatalf("%s does not parse: %v", name, err)
	}
	dbNames := map[string]bool{}
	dotImported := false
	for _, imp := range f.Imports {
		path, perr := strconv.Unquote(imp.Path.Value)
		if perr != nil || path != dbImportPath {
			continue
		}
		switch {
		case imp.Name == nil:
			dbNames["db"] = true
		case imp.Name.Name == ".":
			dotImported = true
		case imp.Name.Name == "_":
		default:
			dbNames[imp.Name.Name] = true
		}
	}
	var funcs []*ast.FuncDecl
	for _, d := range f.Decls {
		if fd, ok := d.(*ast.FuncDecl); ok {
			funcs = append(funcs, fd)
		}
	}
	enclosing := func(n ast.Node) string {
		for _, fd := range funcs {
			if fd.Pos() <= n.Pos() && n.End() <= fd.End() {
				return fd.Name.Name
			}
		}
		return "<package level>"
	}
	var sites []fromScratchSite
	ast.Inspect(f, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.SelectorExpr:
			id, isIdent := x.X.(*ast.Ident)
			dbOpen := isIdent && dbNames[id.Name] && x.Sel.Name == "Open"
			// A Migrate on a value: the receiver is an ident that is not an import's name.
			migrate := x.Sel.Name == "Migrate" && (!isIdent || !importsName(f, id.Name))
			if dbOpen || migrate {
				sites = append(sites, fromScratchSite{kind: x.Sel.Name, pos: x.Pos(), line: fset.Position(x.Pos()).Line, fn: enclosing(x)})
			}
		case *ast.CallExpr:
			if id, ok := x.Fun.(*ast.Ident); ok && dotImported && (id.Name == "Open" || id.Name == "Migrate") {
				sites = append(sites, fromScratchSite{kind: id.Name, pos: id.Pos(), line: fset.Position(id.Pos()).Line, fn: enclosing(id)})
			}
		}
		return true
	})
	return sites
}

// importsName reports whether name is one of the file's imports' local
// names, so a package-qualified selector is never read as a method call.
func importsName(f *ast.File, name string) bool {
	for _, imp := range f.Imports {
		path, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			continue
		}
		local := filepath.Base(path)
		if imp.Name != nil {
			local = imp.Name.Name
		}
		if local == name {
			return true
		}
	}
	return false
}

// The detector's positive controls: each spelling of a site is read, and
// another package's Open is not a site.
func TestEnvBootStaticOracleDetectorReadsEverySpelling(t *testing.T) {
	t.Parallel()
	const head = "package server_test\n\nimport (\n\t\"context\"\n\n\t%s\n\t\"github.com/burgdev/testorama/internal/storage\"\n)\n\n"
	cases := []struct {
		name, imports, body string
		want                []string // "kind@fn", in order
	}{
		{"the plain spelling", "\"" + dbImportPath + "\"",
			"func root(t *testing.T) {\n\td, err := db.Open(context.Background(), \"sqlite://x\")\n\tif err != nil {\n\t\t_ = d.Migrate(context.Background())\n\t}\n}\n",
			[]string{"Open@root", "Migrate@root"}},
		{"an alias", "x \"" + dbImportPath + "\"",
			"func root(t *testing.T) {\n\td, err := x.Open(context.Background(), \"sqlite://x\")\n\t_ = d\n\t_ = d.Migrate(context.Background())\n}\n",
			[]string{"Open@root", "Migrate@root"}},
		{"a dot import", ". \"" + dbImportPath + "\"",
			"func root(t *testing.T) {\n\td, err := Open(context.Background(), \"sqlite://x\")\n\t_ = d\n}\n",
			[]string{"Open@root"}},
		{"a function value at package level", "\"" + dbImportPath + "\"",
			"var open = db.Open\n",
			[]string{"Open@<package level>"}},
		{"another package's Open is no site", "\"" + dbImportPath + "\"",
			"func root(t *testing.T) {\n\t_, _ := storage.Open(\"x\")\n\t_ = context.Background\n}\n",
			nil},
	}
	for _, c := range cases {
		src := fmt.Sprintf(head, c.imports) + c.body
		var got []string
		for _, s := range fromScratchSites(t, "scratch_test.go", []byte(src)) {
			got = append(got, s.kind+"@"+s.fn)
		}
		if strings.Join(got, ",") != strings.Join(c.want, ",") {
			t.Errorf("%s: the detector read %v, want %v", c.name, got, c.want)
		}
	}
}

// THE WRAPPER'S OWN CHAIN sits in its opt-out branch alone (design 5a:
// the from-scratch chain runs in the template's builder and in the
// wrapper's opt-out branch, nowhere else). The allowlist names openEnvDB
// for Open and Migrate alike, so a Migrate planted in the SERVED branch
// — the copy replaced by a per-boot migration, the defect R-B3 retires —
// would stand in an allowlisted function: B1 reads it as none, and B2,
// B3 and TestMain's exit stay green with it (the schema stands by the
// time the boot is counted). This pin reads the position: every Migrate
// of the wrapper's file stands inside the body of openEnvDB's
// `if baselineDBOptedOut()`. Mutant: the wrapper's Copy replaced by a
// Migrate after the served open — red here alone.
func TestEnvBootStaticOracleWrappersMigrateSitsInTheOptOut(t *testing.T) {
	t.Parallel()
	const wrapper = "env_boot_test.go"
	// This package's own test source, named by a constant: nothing is tainted.
	src, err := os.ReadFile(wrapper)
	if err != nil {
		t.Fatal(err)
	}
	branch := optOutBranch(t, src)
	migrates := 0
	for _, s := range fromScratchSites(t, wrapper, src) {
		if s.kind != "Migrate" {
			continue
		}
		migrates++
		if s.pos < branch.Pos() || s.pos > branch.End() {
			t.Errorf("%s:%d: the wrapper's Migrate stands outside openEnvDB's opt-out branch: a from-scratch migration in the served branch, which the allowlist reads as none (design 5a; the chain belongs to the template's builder)", wrapper, s.line)
		}
	}
	if migrates == 0 {
		t.Fatalf("%s carries no Migrate: the opt-out branch's chain is gone, and this pin reads nothing", wrapper)
	}
	t.Logf("the wrapper's %d Migrate site(s) sit inside openEnvDB's opt-out branch", migrates)
}

// optOutBranch answers the body of openEnvDB's `if baselineDBOptedOut()`
// in the wrapper's source, and fails the test when openEnvDB or its
// opt-out branch does not stand: a pin that finds nothing to read refuses
// to pass.
func optOutBranch(t *testing.T, src []byte) *ast.BlockStmt {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "env_boot_test.go", src, 0)
	if err != nil {
		t.Fatalf("env_boot_test.go does not parse: %v", err)
	}
	var fn *ast.FuncDecl
	for _, d := range f.Decls {
		if fd, ok := d.(*ast.FuncDecl); ok && fd.Name.Name == "openEnvDB" {
			fn = fd
		}
	}
	if fn == nil {
		t.Fatal("env_boot_test.go carries no openEnvDB: the wrapper is gone, and this pin reads nothing")
	}
	var branch *ast.BlockStmt
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		ifStmt, ok := n.(*ast.IfStmt)
		if !ok {
			return true
		}
		call, ok := ifStmt.Cond.(*ast.CallExpr)
		if !ok || len(call.Args) != 0 {
			return true
		}
		if id, ok := call.Fun.(*ast.Ident); ok && id.Name == "baselineDBOptedOut" {
			branch = ifStmt.Body
			return false
		}
		return true
	})
	if branch == nil {
		t.Fatal("openEnvDB carries no `if baselineDBOptedOut()` block: the opt-out branch is gone or was rewritten, and this pin reads nothing")
	}
	return branch
}

// THE EXIT (N1 of the round-4 review), pinned from inside a passing
// binary: this test binary is started again as a child whose one test
// boots the wrapper over an existing EMPTY file — a boot that finds no
// schema, so a fresh boot the copy did not serve — and PASSES. The
// child's TestMain must then fail the child: exit code 1, the count and
// the root named, although its test passed; with the exit gone, go test
// prints `ok` for that binary and discards the line. Mutant: TestMain's
// exit dropped — the child exits 0 and this pin is red. Skipped under
// the opt-out, where a fresh boot is by design and TestMain counts none.
func TestEnvBootTestMainFailsAPassingBinaryOnAFreshBoot(t *testing.T) {
	t.Parallel()
	if baselineDBOptedOut() {
		t.Skipf("%s=1: every boot is fresh by design, so TestMain counts none and its exit has nothing to bite on", noBaselineDBEnv)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^"+envBootHelperTest+"$", "-test.v", "-test.timeout=2m") //nolint:gosec // this suite's own binary, started again as the child this pin reads; its one test is named
	cmd.Env = append(os.Environ(), envBootHelperEnv+"=1")
	out, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	if !errors.As(err, &exit) {
		t.Fatalf("the child binary's exit reads %v, want a non-zero exit (its TestMain must fail it on a fresh boot)\n%s", err, out)
	}
	if code := exit.ExitCode(); code != 1 {
		t.Errorf("the child binary exited %d: its test passed and its one boot was fresh, so TestMain's check must exit 1", code)
	}
	for _, want := range []string{"--- PASS: " + envBootHelperTest, "fresh env boots 1 outside the opt-out", envBootHelperTest + " ("} {
		if !strings.Contains(string(out), want) {
			t.Errorf("the child's output lacks %q\n%s", want, out)
		}
	}
	if strings.Contains(string(out), "--- FAIL") {
		t.Errorf("the child's test failed, so its exit is not the check's\n%s", out)
	}
}

const (
	// envBootHelperEnv turns TestEnvBootFreshBootHelper on in the child.
	envBootHelperEnv = "TESTORAMA_ENV_BOOT_HELPER"
	// envBootHelperTest is that test's name.
	envBootHelperTest = "TestEnvBootFreshBootHelper"
)

// TestEnvBootFreshBootHelper is not a test of its own: it is the child
// TestEnvBootTestMainFailsAPassingBinaryOnAFreshBoot starts, and it skips
// in a normal run. Turned on, it boots the wrapper over an existing EMPTY
// file and passes: the fresh boot is the point.
func TestEnvBootFreshBootHelper(t *testing.T) {
	if os.Getenv(envBootHelperEnv) == "" {
		t.Skip("the child of TestEnvBootTestMainFailsAPassingBinaryOnAFreshBoot; not a test of its own")
	}
	path := filepath.Join(t.TempDir(), "empty.db")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	d, err := openEnvDB(t, context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	_ = d.Close()
}
