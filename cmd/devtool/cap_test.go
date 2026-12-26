package main

// cap_test.go — the cap's half of the pin (openspec add-compile-slot,
// design R-C4): the exports present and overridable, the removal in
// execOpts, and the dry run's env line.

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// TestCompileCapFor pins the per-variable merge (design R-C2) against
// the caller's environment.
func TestCompileCapFor(t *testing.T) {
	cases := []struct {
		name     string
		env      []string
		uncapped bool
		wantSet  []string
		wantUns  []string
	}{
		{name: "nothing set: both", env: nil,
			wantSet: []string{"GOFLAGS=-p=4 -trimpath", "GOMAXPROCS=4"}},
		{name: "GOMAXPROCS set: kept, -p still added", env: []string{"PATH=/bin", "GOMAXPROCS=8"},
			wantSet: []string{"GOFLAGS=-p=4 -trimpath"}},
		{name: "GOMAXPROCS empty is unset", env: []string{"GOMAXPROCS="},
			wantSet: []string{"GOFLAGS=-p=4 -trimpath", "GOMAXPROCS=4"}},
		{name: "a lane's own -p: kept, -trimpath added beside it", env: []string{"GOFLAGS=-p=4"},
			wantSet: []string{"GOFLAGS=-p=4 -trimpath", "GOMAXPROCS=4"}},
		{name: "GOFLAGS holds -p: kept, GOMAXPROCS still set", env: []string{"GOFLAGS=-p=8"},
			wantSet: []string{"GOFLAGS=-p=8 -trimpath", "GOMAXPROCS=4"}},
		{name: "GOFLAGS holds --p: kept", env: []string{"GOFLAGS=--p=8 -mod=mod"},
			wantSet: []string{"GOFLAGS=--p=8 -mod=mod -trimpath", "GOMAXPROCS=4"}},
		{name: "GOFLAGS other flags: kept, both appended", env: []string{"GOFLAGS=-mod=mod"},
			wantSet: []string{"GOFLAGS=-mod=mod -p=4 -trimpath", "GOMAXPROCS=4"}},
		{name: "-pkgdir is not -p", env: []string{"GOFLAGS=-pkgdir=/x"},
			wantSet: []string{"GOFLAGS=-pkgdir=/x -p=4 -trimpath", "GOMAXPROCS=4"}},
		{name: "-trimpath already there: once", env: []string{"GOFLAGS=-trimpath"},
			wantSet: []string{"GOFLAGS=-trimpath -p=4", "GOMAXPROCS=4"}},
		{name: "--trimpath is the same flag", env: []string{"GOFLAGS=--trimpath -p=4"},
			wantSet: []string{"GOMAXPROCS=4"}},
		{name: "-trimpath=false is the caller's word", env: []string{"GOFLAGS=-trimpath=false"},
			wantSet: []string{"GOFLAGS=-trimpath=false -p=4", "GOMAXPROCS=4"}},
		{name: "-trimpath=false beside -p", env: []string{"GOFLAGS=-p=8 --trimpath=false"},
			wantSet: []string{"GOMAXPROCS=4"}},
		{name: "all set: nothing to set", env: []string{"GOMAXPROCS=8", "GOFLAGS=-p=8 -trimpath"},
			wantSet: nil},
		{name: "uncapped, nothing set: GOMAXPROCS removed, -trimpath kept", env: nil, uncapped: true,
			wantSet: []string{"GOFLAGS=-trimpath"}, wantUns: []string{"GOMAXPROCS"}},
		{name: "uncapped: the caller's GOMAXPROCS removed, -p stripped, the rest kept", env: []string{"GOMAXPROCS=4", "GOFLAGS=-p=4 -mod=mod"}, uncapped: true,
			wantSet: []string{"GOFLAGS=-mod=mod -trimpath"}, wantUns: []string{"GOMAXPROCS"}},
		{name: "uncapped: GOFLAGS holding only -p keeps -trimpath alone", env: []string{"GOFLAGS=-p=4"}, uncapped: true,
			wantSet: []string{"GOFLAGS=-trimpath"}, wantUns: []string{"GOMAXPROCS"}},
		{name: "uncapped: --p stripped too, twice", env: []string{"GOFLAGS=--p=4 -x -p=2"}, uncapped: true,
			wantSet: []string{"GOFLAGS=-x -trimpath"}, wantUns: []string{"GOMAXPROCS"}},
		{name: "uncapped: GOFLAGS without -p gains -trimpath", env: []string{"GOFLAGS=-mod=mod"}, uncapped: true,
			wantSet: []string{"GOFLAGS=-mod=mod -trimpath"}, wantUns: []string{"GOMAXPROCS"}},
		{name: "uncapped: the caller's -trimpath=false stands", env: []string{"GOFLAGS=-trimpath=false"}, uncapped: true,
			wantUns: []string{"GOMAXPROCS"}},
		{name: "uncapped: -p stripped from a GOFLAGS that holds -trimpath", env: []string{"GOFLAGS=-p=4 -trimpath"}, uncapped: true,
			wantSet: []string{"GOFLAGS=-trimpath"}, wantUns: []string{"GOMAXPROCS"}},
		{name: "the last entry of a name is the caller's", env: []string{"GOMAXPROCS=8", "GOMAXPROCS=6"},
			wantSet: []string{"GOFLAGS=-p=4 -trimpath"}},
	}
	for _, c := range cases {
		got := compileCapFor(c.env, c.uncapped)
		if !reflect.DeepEqual(got.Set, c.wantSet) || !reflect.DeepEqual(got.Unset, c.wantUns) {
			t.Errorf("%s: compileCapFor = %+v, want Set %v Unset %v", c.name, got, c.wantSet, c.wantUns)
		}
	}
}

// TestWithoutEnv pins the removal form os/exec lacks.
func TestWithoutEnv(t *testing.T) {
	env := []string{"A=1", "GOMAXPROCS=4", "BARE", "GOFLAGS=-p=4", "PATH=/bin"}
	got := withoutEnv(env, "GOMAXPROCS", "GOFLAGS")
	if want := []string{"A=1", "BARE", "PATH=/bin"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("withoutEnv = %v, want %v", got, want)
	}
	if got := withoutEnv(env); !reflect.DeepEqual(got, env) {
		t.Fatalf("withoutEnv with no name must keep everything: %v", got)
	}
}

// TestCompileCapApply pins the merge into exec options: the cap's
// entries first, the plan's own after (the last entry wins in os/exec).
func TestCompileCapApply(t *testing.T) {
	got := compileCap{Set: []string{"GOFLAGS=-p=4", "GOMAXPROCS=4"}, Unset: []string{"X"}}.
		apply(execOpts{Env: []string{"GOOS=windows"}, UnsetEnv: []string{"Y"}})
	if want := []string{"GOFLAGS=-p=4", "GOMAXPROCS=4", "GOOS=windows"}; !reflect.DeepEqual(got.Env, want) {
		t.Fatalf("Env = %v, want %v", got.Env, want)
	}
	if want := []string{"Y", "X"}; !reflect.DeepEqual(got.UnsetEnv, want) {
		t.Fatalf("UnsetEnv = %v, want %v", got.UnsetEnv, want)
	}
	got = compileCap{Unset: []string{"GOMAXPROCS"}}.apply(execOpts{Env: []string{"GOOS=windows"}})
	if !reflect.DeepEqual(got.Env, []string{"GOOS=windows"}) {
		t.Fatalf("an empty Set must not touch Env: %v", got.Env)
	}
}

// TestRunStreamEnvRemovalAndOverride pins execOpts against a real
// child: UnsetEnv removes the inherited entry, Env's entry wins over
// the inherited one (the last of a name is the one os/exec keeps, the
// fact the cap rides on).
func TestRunStreamEnvRemovalAndOverride(t *testing.T) {
	t.Setenv("GOMAXPROCS", "9")
	t.Setenv("GOFLAGS", "-p=9")
	t.Setenv("CAPTEST_PROBE", "1")
	// ${GOFLAGS-REMOVED} (no colon) tells removed from set-empty.
	probe := []string{"sh", "-c", `echo "gomaxprocs=${GOMAXPROCS:-unset} goflags=${GOFLAGS-REMOVED} probe=${CAPTEST_PROBE:-unset}"`}
	tail := func(opts execOpts) string {
		res := runStream(context.Background(), probe, opts)
		if res.ExitCode != 0 || len(res.Tail) != 1 {
			t.Fatalf("exit = %d, tail = %v", res.ExitCode, res.Tail)
		}
		return res.Tail[0]
	}
	if got, want := tail(execOpts{Quiet: true, Env: []string{"GOMAXPROCS=4"}}),
		"gomaxprocs=4 goflags=-p=9 probe=1"; got != want {
		t.Errorf("override: %s, want %s", got, want)
	}
	if got, want := tail(execOpts{Quiet: true, UnsetEnv: []string{"GOMAXPROCS", "GOFLAGS"}}),
		"gomaxprocs=unset goflags=REMOVED probe=1"; got != want {
		t.Errorf("removal: %s, want %s", got, want)
	}
	if got, want := tail(execOpts{Quiet: true, UnsetEnv: []string{"GOMAXPROCS"}, Env: []string{"GOMAXPROCS=4", "GOFLAGS="}}),
		"gomaxprocs=4 goflags= probe=1"; got != want {
		t.Errorf("removal then set: %s, want %s", got, want)
	}
	// Without either, the child inherits as before.
	if got, want := tail(execOpts{Quiet: true}), "gomaxprocs=9 goflags=-p=9 probe=1"; got != want {
		t.Errorf("inherit: %s, want %s", got, want)
	}
}

// TestCompileCapInTheChild pins the exports PRESENT in a real delegate
// child: the cap resolved against the devtool's environment reaches
// the process the devtool starts, and --uncapped takes both away.
func TestCompileCapInTheChild(t *testing.T) {
	for _, k := range []string{"GOMAXPROCS", "GOFLAGS"} {
		t.Setenv(k, "")
	}
	probe := []string{"sh", "-c", `echo "gomaxprocs=${GOMAXPROCS:-unset} goflags=${GOFLAGS:-unset}"`}
	tail := func(o commonOpts) string {
		res := runStream(context.Background(), probe, o.compileCap().apply(execOpts{Quiet: true}))
		if res.ExitCode != 0 || len(res.Tail) != 1 {
			t.Fatalf("exit = %d, tail = %v", res.ExitCode, res.Tail)
		}
		return res.Tail[0]
	}
	if got, want := tail(commonOpts{}), "gomaxprocs=4 goflags=-p=4 -trimpath"; got != want {
		t.Errorf("capped: %s, want %s", got, want)
	}
	if got, want := tail(commonOpts{Uncapped: true}), "gomaxprocs=unset goflags=-trimpath"; got != want {
		t.Errorf("uncapped: %s, want %s", got, want)
	}
	// Overridable: a GOMAXPROCS the caller set stays.
	t.Setenv("GOMAXPROCS", "6")
	if got, want := tail(commonOpts{}), "gomaxprocs=6 goflags=-p=4 -trimpath"; got != want {
		t.Errorf("caller's GOMAXPROCS: %s, want %s", got, want)
	}
}

// TestDelegateLabelPinsTheEnv is the scenario "The cap is visible":
// `dev test . ./internal/db --dry-run` prints
// `'GOFLAGS=-p=4 -trimpath' GOMAXPROCS=4 just testf . ./internal/db`;
// with --uncapped, no GOMAXPROCS and no -p, -trimpath kept (openspec
// improve-build-time, R2); the plan's own env (a cross build's GOOS)
// shows after the cap's.
func TestDelegateLabelPinsTheEnv(t *testing.T) {
	plan, err := planTest([]string{".", "./internal/db"}, &commonOpts{})
	if err != nil {
		t.Fatal(err)
	}
	capped := compileCapFor(nil, false)
	if got, want := plan.label(capped.Set), "'GOFLAGS=-p=4 -trimpath' GOMAXPROCS=4 just testf . ./internal/db"; got != want {
		t.Errorf("capped label:\n  got  %s\n  want %s", got, want)
	}
	uncapped := compileCapFor([]string{"GOMAXPROCS=4", "GOFLAGS=-p=4"}, true)
	if got, want := plan.label(uncapped.Set), "GOFLAGS=-trimpath just testf . ./internal/db"; got != want {
		t.Errorf("uncapped label:\n  got  %s\n  want %s", got, want)
	}
	b, err := planBuild([]string{"--os", "windows"}, &commonOpts{})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := b.label(compileCapFor(nil, false).apply(execOpts{Env: b.Env}).Env),
		"'GOFLAGS=-p=4 -trimpath' GOMAXPROCS=4 GOOS=windows just build"; got != want {
		t.Errorf("cross build label:\n  got  %s\n  want %s", got, want)
	}
	// A GOFLAGS with a space is quoted, so the line stays one command.
	if got, want := plan.label([]string{"GOFLAGS=-mod=mod -p=4"}), "'GOFLAGS=-mod=mod -p=4' just testf . ./internal/db"; got != want {
		t.Errorf("quoted label:\n  got  %s\n  want %s", got, want)
	}
}

// TestUncappedFlagParsesEverywhere: the common flag set of every
// command carries --uncapped (it is a common flag).
func TestUncappedFlagParsesEverywhere(t *testing.T) {
	for _, c := range commands() {
		if c.Name == "help" {
			continue
		}
		var opts commonOpts
		fs := newFlagSet("dev " + c.Name)
		addCommonFlags(fs, &opts)
		if err := fs.Parse([]string{"--uncapped"}); err != nil {
			t.Errorf("%s: --uncapped: %v", c.Name, err)
			continue
		}
		if !opts.Uncapped || len(fs.Args()) != 0 {
			t.Errorf("%s: --uncapped parsed to %v with rest %v", c.Name, opts.Uncapped, fs.Args())
		}
	}
}

// TestDryRunThroughMain pins the whole path for the scenario "The cap
// is visible": main → the command → the label on stdout. The devtool is
// built once from the module (under the inherited environment, the
// caller's caps included) and run with a controlled one; the pure
// planner pins above carry the pin without it.
func TestDryRunThroughMain(t *testing.T) {
	if _, err := os.Stat("../../go.mod"); err != nil {
		t.Skipf("not in the module: %v", err)
	}
	gotool, err := exec.LookPath("go")
	if err != nil {
		t.Skipf("go is not on PATH: %v", err)
	}
	bin := filepath.Join(t.TempDir(), "devtool")
	build := exec.Command(gotool, "build", "-o", bin, "./cmd/devtool") //nolint:gosec // G204: the devtool under test, built from the module by its own toolchain
	build.Dir = "../.."
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build ./cmd/devtool: %v\n%s", err, out)
	}
	base := withoutEnv(os.Environ(), "GOFLAGS", "GOMAXPROCS")
	run := func(env []string, args ...string) string {
		t.Helper()
		cmd := exec.Command(bin, args...) //nolint:gosec // G204: the devtool under test, built above, on fixed argv
		cmd.Dir = "../.."
		cmd.Env = env
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("dev %s: %v\n%s", strings.Join(args, " "), err, out)
		}
		return string(out)
	}
	if got, want := run(base, "test", ".", "./internal/db", "--dry-run"),
		"dev: dry run — would execute:\n  'GOFLAGS=-p=4 -trimpath' GOMAXPROCS=4 just testf . ./internal/db\n"; got != want {
		t.Errorf("dry run:\n  got  %q\n  want %q", got, want)
	}
	if got, want := run(base, "test", ".", "./internal/db", "--dry-run", "--uncapped"),
		"dev: dry run — would execute:\n  GOFLAGS=-trimpath just testf . ./internal/db\n"; got != want {
		t.Errorf("uncapped dry run:\n  got  %q\n  want %q", got, want)
	}
	// The caller's own caps are kept by a capped run, -trimpath beside
	// them, and are the uncapped run's to remove.
	if got, want := run(append(slices.Clone(base), "GOMAXPROCS=8", "GOFLAGS=-p=8"), "lint", "--dry-run"),
		"dev: dry run — would execute:\n  'GOFLAGS=-p=8 -trimpath' just lint\n"; got != want {
		t.Errorf("capped with the caller's caps:\n  got  %q\n  want %q", got, want)
	}
	if got, want := run(append(slices.Clone(base), "GOMAXPROCS=8", "GOFLAGS=-p=8"), "lint", "--dry-run", "--uncapped"),
		"dev: dry run — would execute:\n  GOFLAGS=-trimpath just lint\n"; got != want {
		t.Errorf("uncapped with the caller's caps:\n  got  %q\n  want %q", got, want)
	}
	if got, want := run(append(slices.Clone(base), "GOMAXPROCS=8"), "lint", "--dry-run"),
		"dev: dry run — would execute:\n  'GOFLAGS=-p=4 -trimpath' just lint\n"; got != want {
		t.Errorf("capped with the caller's GOMAXPROCS:\n  got  %q\n  want %q", got, want)
	}
	// The wrappers: --dry-run names the recipe (R-C3).
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"lint", "--dry-run"}, "'GOFLAGS=-p=4 -trimpath' GOMAXPROCS=4 just lint"},
		{[]string{"sqlc", "--dry-run"}, "'GOFLAGS=-p=4 -trimpath' GOMAXPROCS=4 just sqlc"},
		{[]string{"sqlc", "diff", "--dry-run"}, "'GOFLAGS=-p=4 -trimpath' GOMAXPROCS=4 just _sqlc-check"},
		{[]string{"visual", "--dry-run"}, "'GOFLAGS=-p=4 -trimpath' GOMAXPROCS=4 just visual"},
		{[]string{"visual", "update", "--dry-run"}, "'GOFLAGS=-p=4 -trimpath' GOMAXPROCS=4 just visual update"},
		{[]string{"audit-sheets", "--dry-run"}, "'GOFLAGS=-p=4 -trimpath' GOMAXPROCS=4 just audit-sheets"},
		{[]string{"audit-sheets", "p-after", "light", "1440,390", "--dry-run"}, "'GOFLAGS=-p=4 -trimpath' GOMAXPROCS=4 just audit-sheets p-after light 1440,390"},
	} {
		if got, want := run(base, c.args...), "dev: dry run — would execute:\n  "+c.want+"\n"; got != want {
			t.Errorf("%v: dry run:\n  got  %q\n  want %q", c.args, got, want)
		}
	}
}
