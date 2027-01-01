package main

// lane_base_seed_test.go — the pins of THE BASE BUILD and of `just
// lane-seeds` (openspec add-pr-workflow, lot 2: R18 and R19).
// scripts/lane-base-seed.sh and scripts/lane-workspace.sh run directly
// against a scratch repository with a stand-in `just` on PATH (it builds
// the four artifacts as files naming the commit): no real build, no real
// world and no real workspace.

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// fakeBuildJust is the stand-in `just` of the base build and of lane-seeds:
// `dev-build` and `web bundle` write the four artifacts, each naming the
// commit they were built at; every call is logged with its directory.
// FAKE_BUNDLE_RC fails the bundle, FAKE_BUNDLE_DIRTIES makes it change a
// tracked file.
const fakeBuildJust = `#!/usr/bin/env bash
set -eu
echo "just $* in $PWD" >>"$FAKE_LOG"
case "$*" in
    dev-build) echo "devtool of $(git rev-parse HEAD)" >devtool; chmod +x devtool ;;
    "web bundle")
        if [ -n "${FAKE_BUNDLE_RC:-}" ]; then exit "$FAKE_BUNDLE_RC"; fi
        mkdir -p web/dist/assets bin
        echo "page of $(git rev-parse HEAD)" >web/dist/index.html
        echo "chunk" >web/dist/assets/app.js
        echo "package web" >web/distembed_gen.go
        echo "server of $(git rev-parse HEAD)" >bin/testorama
        chmod +x bin/testorama
        if [ -n "${FAKE_BUNDLE_DIRTIES:-}" ]; then echo "rewritten" >product.go; fi
        ;;
    journey-clean) rm -rf .journey ;;
    "journey-world-seed make") exit "${FAKE_WORLD_MAKE_RC:-0}" ;;
    *) echo "fake just: $* is not modelled" >&2; exit 2 ;;
esac
`

// The stand-ins of the two other seeds, committed into the scratch
// repository: lane-seeds runs the base tree's own copies.
const (
	fakeTypesSeed = `#!/usr/bin/env bash
echo "types-seed $* in $(cd "$(dirname "$0")/.." && pwd)" >>"$FAKE_LOG"
exit "${FAKE_TYPES_RC:-0}"
`
	fakeWorldSeed = `#!/usr/bin/env bash
echo "world-seed $* max=${TESTORAMA_JOURNEY_WORLD_MAX_AGE_HOURS:-} dir=${JOURNEY_DIR:-}" >>"$FAKE_LOG"
exit "${FAKE_WORLD_STALE:-0}"
`
)

// baseArtifacts are the base build's files in a tree.
var baseArtifacts = []string{"devtool", "bin/testorama", "web/dist/index.html", "web/dist/assets/app.js", "web/distembed_gen.go"}

// baseBox is a main checkout with an origin, the two lane scripts and the
// stand-ins.
type baseBox struct {
	seedBox
	repo string
}

func newBaseBox(t *testing.T) baseBox {
	t.Helper()
	for _, tool := range []string{"bash", "git", "flock", "python3", "sha256sum"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("base seed pin: %s is not on PATH (%v)", tool, err)
		}
	}
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Fatal(err)
	}
	b := baseBox{seedBox: seedBox{t: t, bash: bash, dir: t.TempDir()}}
	b.repo = b.path("main")
	b.write(filepath.Join("bin", "just"), fakeBuildJust, 0o755)
	b.write(filepath.Join("tmp", "filler"), "", 0o600)
	b.write(filepath.Join("home", "filler"), "", 0o600)
	for _, name := range []string{".gitignore", "web/.gitignore", "scripts/lane-workspace.sh", "scripts/lane-base-seed.sh"} {
		body, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(name)))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		b.write(filepath.Join("main", filepath.FromSlash(name)), string(body), 0o600)
	}
	b.write("main/scripts/web-types-seed.sh", fakeTypesSeed, 0o600)
	b.write("main/scripts/journey-world-seed.sh", fakeWorldSeed, 0o600)
	b.write("main/product.go", "package main\n", 0o600)
	laneBoxGit(t, b.repo, "init", "-q", "-b", "main")
	laneBoxGit(t, b.repo, "config", "user.name", "Test Bot")
	laneBoxGit(t, b.repo, "config", "user.email", "bot@example.test")
	laneBoxGit(t, b.repo, "config", "commit.gpgsign", "false")
	b.commit(b.repo, "the tree")
	laneBoxGit(t, b.dir, "init", "-q", "--bare", "-b", "main", "origin.git")
	laneBoxGit(t, b.repo, "remote", "add", "origin", b.path("origin.git"))
	laneBoxGit(t, b.repo, "push", "-q", "origin", "main")
	laneBoxGit(t, b.repo, "fetch", "-q", "origin")
	return b
}

// commit commits everything in dir and answers the new commit.
func (b baseBox) commit(dir, subject string) string {
	b.t.Helper()
	laneBoxGit(b.t, dir, "add", "-A")
	laneBoxGit(b.t, dir, "commit", "-q", "--allow-empty", "-m", subject)
	return b.head(dir)
}

func (b baseBox) head(dir string) string {
	b.t.Helper()
	return strings.TrimSpace((laneBox{seedBox: b.seedBox}).git(b.t, dir, "rev-parse", "HEAD"))
}

// tree adds a worktree on a new branch at main.
func (b baseBox) tree(name, branch string) string {
	b.t.Helper()
	dir := b.path(name)
	laneBoxGit(b.t, b.repo, "worktree", "add", "-q", "-b", branch, dir, "main")
	return dir
}

func (b baseBox) env(extra ...string) []string {
	env := withoutEnv(os.Environ(), "TESTORAMA_BASE_SEED_DIR", "JOURNEY_DIR", "JOURNEY_PORT", "XDG_CONFIG_HOME",
		"TESTORAMA_JOURNEY_WORLD_MAX_AGE_HOURS", "FAKE_BUNDLE_RC", "FAKE_BUNDLE_DIRTIES", "FAKE_TYPES_RC",
		"FAKE_WORLD_STALE", "FAKE_WORLD_MAKE_RC", "GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE")
	return append(append(env,
		"PATH="+b.path("bin")+string(os.PathListSeparator)+os.Getenv("PATH"),
		"HOME="+b.path("home"),
		"TMPDIR="+b.path("tmp"),
		"TESTORAMA_BASE_SEED_DIR="+b.path("seeds-base"),
		"FAKE_LOG="+b.path("tools.log")),
		extra...)
}

// script runs one tree's own copy of a script.
func (b baseBox) script(env []string, tree, name string, args ...string) (string, string, error) {
	b.t.Helper()
	cmd := exec.Command(b.bash, append([]string{filepath.Join(tree, "scripts", name)}, args...)...) //nolint:gosec // G204: the repository's own script in the test's own tree, a fixed argv
	cmd.Dir = b.dir
	cmd.Env = env
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	return stdout.String(), stderr.String(), err
}

func (b baseBox) log() string {
	body, err := os.ReadFile(b.path("tools.log"))
	if err != nil {
		return ""
	}
	return string(body)
}

// make stores the base build of tree's commit.
func (b baseBox) made(tree string) {
	b.t.Helper()
	if stdout, stderr, err := b.script(b.env(), tree, "lane-base-seed.sh", "make"); err != nil {
		b.t.Fatalf("make: %v\n%s%s", err, stdout, stderr)
	}
}

func present(path string) bool { _, err := os.Lstat(path); return err == nil }

// TestLaneBaseSeedAppliesAnEqualTreeAlone: `make` stores one clean commit's
// devtool, binary, web bundle and embed file; `apply` copies them in when no
// path outside openspec/, _work/, docs/ and the root's *.md differs between
// that commit and the workspace's HEAD, and else copies nothing and names
// `just lane-seeds` in one line, ending zero. THE NAMED MUTANTS: M15, the
// commit not compared; a rename read without its source; a nested *.md taken
// for a root one.
func TestLaneBaseSeedAppliesAnEqualTreeAlone(t *testing.T) {
	t.Parallel()
	b := newBaseBox(t)
	base := b.head(b.repo)
	b.made(b.repo)
	if got := (laneBox{seedBox: b.seedBox}).git(t, b.repo, "status", "--short"); strings.TrimSpace(got) != "" {
		t.Fatalf("make left the tree dirty:\n%s", got)
	}

	applied := func(name string, change func(ws string), want bool) {
		t.Helper()
		ws := b.tree(name, name)
		if change != nil {
			change(ws)
			b.commit(ws, name)
		}
		stdout, stderr, err := b.script(b.env(), b.repo, "lane-base-seed.sh", "apply", ws)
		if err != nil {
			t.Errorf("%s: apply ended %v, want zero:\n%s%s", name, err, stdout, stderr)
		}
		for _, file := range baseArtifacts {
			if got := present(filepath.Join(ws, file)); got != want {
				t.Errorf("%s: %s present = %v, want %v\n%s%s", name, file, got, want, stdout, stderr)
			}
		}
		said := strings.TrimSpace(stdout + stderr)
		if strings.Count(said, "\n") != 0 {
			t.Errorf("%s: apply said more than one line:\n%s", name, said)
		}
		if want {
			if !strings.Contains(said, base[:12]) {
				t.Errorf("%s: the line does not name the build's commit %s: %q", name, base[:12], said)
			}
			if got := b.read(filepath.Join(name, "bin", "testorama")); got != "server of "+base+"\n" {
				t.Errorf("%s: the binary reads %q", name, got)
			}
			if info, err := os.Stat(filepath.Join(ws, "devtool")); err != nil || info.Mode()&0o100 == 0 {
				t.Errorf("%s: devtool is not executable (%v)", name, err)
			}
			if got := (laneBox{seedBox: b.seedBox}).git(t, ws, "status", "--short"); strings.TrimSpace(got) != "" {
				t.Errorf("%s: apply left the tree dirty:\n%s", name, got)
			}
		} else if !strings.Contains(said, "just lane-seeds") {
			t.Errorf("%s: the refusal does not name just lane-seeds: %q", name, said)
		}
	}
	write := func(rel string) func(string) {
		return func(ws string) {
			b.write(filepath.Join(filepath.Base(ws), filepath.FromSlash(rel)), "changed\n", 0o600)
		}
	}
	applied("same", nil, true)
	applied("light", func(ws string) {
		for _, rel := range []string{"openspec/x.go", "openspec/changes/a/design.md", "docs/z.md", "README.md"} {
			write(rel)(ws)
		}
	}, true)
	applied("product", write("product.go"), false)
	applied("nested-md", write("web/notes.md"), false)
	applied("docs-site", write("docs-site/page.md"), false)
	applied("moved-out", func(ws string) {
		if err := os.MkdirAll(filepath.Join(ws, "openspec"), 0o750); err != nil {
			t.Fatal(err)
		}
		laneBoxGit(t, ws, "mv", "product.go", "openspec/product.go")
	}, false)

	// a build that is there is never replaced
	ws := b.tree("built", "built")
	b.write("built/devtool", "the lane's own\n", 0o700)
	if stdout, stderr, err := b.script(b.env(), b.repo, "lane-base-seed.sh", "apply", ws); err != nil {
		t.Errorf("apply over a build: %v\n%s%s", err, stdout, stderr)
	}
	if got := b.read("built/devtool"); got != "the lane's own\n" || present(filepath.Join(ws, "bin", "testorama")) {
		t.Errorf("a build that was there was replaced or completed: devtool %q", got)
	}

	// no store at all: one line, zero
	empty := b.tree("empty", "empty")
	stdout, stderr, err := b.script(b.env("TESTORAMA_BASE_SEED_DIR="+b.path("none")), b.repo, "lane-base-seed.sh", "apply", empty)
	if err != nil || !strings.Contains(stdout+stderr, "just lane-seeds") {
		t.Errorf("apply with no store: %v %q", err, stdout+stderr)
	}
}

// TestLaneBaseSeedMakeIsOfOneCleanCommit: a dirty tree is refused before
// anything is built; a build that fails or that changes a tracked file
// stores nothing; a second make of a stored commit builds nothing; the store
// keeps the newest three. THE NAMED MUTANTS: the dirty check dropped; a red
// build stored.
func TestLaneBaseSeedMakeIsOfOneCleanCommit(t *testing.T) {
	t.Parallel()
	b := newBaseBox(t)
	stored := func() []string {
		t.Helper()
		m, err := filepath.Glob(b.path("seeds-base", "*"))
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	refused := func(why string, env []string) {
		t.Helper()
		stdout, stderr, err := b.script(env, b.repo, "lane-base-seed.sh", "make")
		if err == nil {
			t.Errorf("%s: make ended zero:\n%s%s", why, stdout, stderr)
		}
		if got := stored(); len(got) != 0 {
			t.Errorf("%s: the store holds %v", why, got)
		}
	}
	b.write("main/untracked.go", "package main\n", 0o600)
	refused("a dirty tree", b.env())
	if b.log() != "" {
		t.Errorf("a dirty tree was built:\n%s", b.log())
	}
	if err := os.Remove(b.path("main", "untracked.go")); err != nil {
		t.Fatal(err)
	}
	refused("a red bundle", b.env("FAKE_BUNDLE_RC=1"))
	refused("a build that changed a tracked file", b.env("FAKE_BUNDLE_DIRTIES=1"))
	laneBoxGit(t, b.repo, "checkout", "-q", "--", "product.go")

	b.made(b.repo)
	first := b.head(b.repo)
	calls := b.log()
	b.made(b.repo)
	if b.log() != calls {
		t.Errorf("a second make of a stored commit built again:\n%s", strings.TrimPrefix(b.log(), calls))
	}
	for _, subject := range []string{"two", "three", "four"} {
		b.commit(b.repo, subject)
		b.made(b.repo)
	}
	got := stored()
	if len(got) != 3 || present(b.path("seeds-base", first)) {
		t.Errorf("the store holds %v, want the newest three (the first, %s, gone)", got, first)
	}
}

// TestLaneSeedsKeepsEverySeedFresh: `lane-seeds` fast-forwards the standing
// workspace on branch lane-base to origin/main, then makes the base build,
// the type check's seed and, when the newest world is older than 12 hours or
// its inputs moved, the journey world. THE NAMED MUTANTS: no fast-forward;
// the world remade when fresh; a failed step hidden or ending the rest.
func TestLaneSeedsKeepsEverySeedFresh(t *testing.T) {
	t.Parallel()
	b := newBaseBox(t)

	// no base workspace: named, and nothing runs
	stdout, stderr, err := b.script(b.env(), b.repo, "lane-workspace.sh", "seeds")
	if err == nil || !strings.Contains(stderr, "just lane-new lane-base") {
		t.Errorf("seeds with no base workspace: %v\n%s%s", err, stdout, stderr)
	}
	if b.log() != "" {
		t.Errorf("seeds with no base workspace ran:\n%s", b.log())
	}

	base := b.tree("lane-base", "lane-base")
	tip := b.commit(b.repo, "merged")
	laneBoxGit(t, b.repo, "push", "-q", "origin", "main")
	laneBoxGit(t, b.repo, "update-ref", "refs/remotes/origin/main", "HEAD~1")

	run := func(env []string) (string, string, error) {
		t.Helper()
		if err := os.RemoveAll(b.path("tools.log")); err != nil {
			t.Fatal(err)
		}
		return b.script(env, b.repo, "lane-workspace.sh", "seeds")
	}
	stdout, stderr, err = run(b.env())
	if err != nil {
		t.Fatalf("seeds: %v\n%s%s", err, stdout, stderr)
	}
	if got := b.head(base); got != tip {
		t.Errorf("lane-base is at %s, want origin/main %s", got, tip)
	}
	if !present(b.path("seeds-base", tip, "testorama")) {
		t.Errorf("no base build of %s was stored", tip)
	}
	log := b.log()
	for _, want := range []string{"just dev-build in " + base, "just web bundle in " + base, "types-seed make in " + base, "world-seed apply " + base + " max=12 "} {
		if !strings.Contains(log, want) {
			t.Errorf("seeds did not run %q:\n%s", want, log)
		}
	}
	if strings.Contains(log, "journey-world-seed make") {
		t.Errorf("a fresh world was remade:\n%s", log)
	}
	if lines := strings.Split(strings.TrimSpace(stdout), "\n"); len(lines) != 1 || !strings.Contains(lines[0], tip[:12]) {
		t.Errorf("seeds printed %q, want one line naming %s", stdout, tip[:12])
	}

	// a stale world: cleaned, then made, through the recipes (the port)
	stdout, stderr, err = run(b.env("FAKE_WORLD_STALE=1"))
	if err != nil {
		t.Fatalf("seeds with a stale world: %v\n%s%s", err, stdout, stderr)
	}
	log = b.log()
	clean := strings.Index(log, "just journey-clean in "+base)
	made := strings.Index(log, "just journey-world-seed make in "+base)
	if clean < 0 || made < clean {
		t.Errorf("a stale world: want journey-clean, then journey-world-seed make:\n%s", log)
	}

	// a red step: the others still run, and the command ends non-zero naming it
	stdout, stderr, err = run(b.env("FAKE_TYPES_RC=1", "FAKE_WORLD_STALE=1"))
	if err == nil || !strings.Contains(stderr, "type check's seed") || stdout != "" {
		t.Errorf("a red type seed: %v\n%s%s", err, stdout, stderr)
	}
	if !strings.Contains(b.log(), "just journey-world-seed make") {
		t.Errorf("a red type seed ended the rest:\n%s", b.log())
	}

	// a dirty base workspace is refused, untouched
	b.write("lane-base/product.go", "half done\n", 0o600)
	if stdout, stderr, err = run(b.env()); err == nil || b.log() != "" {
		t.Errorf("a dirty base workspace: %v\n%s%s%s", err, stdout, stderr, b.log())
	}
}
