package main

// journey_world_seed_test.go — the pins of THE SEEDED JOURNEY WORLD
// (openspec improve-lane-resources). scripts/journey-world-seed.sh runs
// DIRECTLY in throwaway trees holding the inputs its key reads, with a
// private snapshot directory and stand-ins on PATH: a `just` whose
// _journey-serve writes a world of one testrun, and an `ss` that names the
// port's holder.

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const worldFakeJust = `#!/usr/bin/env bash
set -e
echo "$1 ${JOURNEY_DIR:-}" >>"$FAKE_LOG"
case "$1" in
_journey-serve)
    mkdir -p "$JOURNEY_DIR/data/p"
    echo blob >"$JOURNEY_DIR/data/p/blob"
    python3 -c 'import sqlite3,sys; d=sqlite3.connect(sys.argv[1]); d.execute("create table testruns(id)"); d.execute("insert into testruns values (1)"); d.commit()' "$JOURNEY_DIR/testorama.db"
    echo 99999991 >"$JOURNEY_DIR/serve.pid" ;;
_journey-stop) rm -f "$JOURNEY_DIR/serve.pid" ;;
esac
`

// the port's holder: a foreign one when FAKE_HOLDER says so, else the
// server the stand-in just "started".
const worldFakeSS = `#!/usr/bin/env bash
pid="${FAKE_HOLDER:-$(cat .journey/serve.pid 2>/dev/null)}"
if [ -n "$pid" ]; then echo "LISTEN 0 1 127.0.0.1:8891 0.0.0.0:* users:((\"x\",pid=$pid,fd=1))"; fi
`

const worldJustfile = `_journey-serve:
    TESTORAMA_AUTH=none serve

other:
    true
`

// worldInputs are the files the key reads, beside the justfile.
var worldInputs = []string{
	"web/scripts/demo-seed.sh",
	"web/tests/journey/seed-journey.sh",
	"internal/db/migrations/00001_init.sql",
	"internal/plugin/testplugin/main.go",
	"internal/ingest/testdata/allure2-container/a-result.json",
}

// worldBox reuses the seed box's files and adds the world's stand-ins.
type worldBox struct{ seedBox }

func newWorldBox(t *testing.T) worldBox {
	t.Helper()
	for _, tool := range []string{"bash", "git", "python3", "sha256sum", "awk"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("world seed pin: %s is not on PATH (%v)", tool, err)
		}
	}
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Fatal(err)
	}
	b := worldBox{seedBox{t: t, bash: bash, dir: t.TempDir()}}
	b.write(filepath.Join("bin", "just"), worldFakeJust, 0o755)
	b.write(filepath.Join("bin", "ss"), worldFakeSS, 0o755)
	return b
}

// tree makes a committed tree named name with this repository's script.
func (b worldBox) tree(name string) string {
	b.t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "scripts", "journey-world-seed.sh"))
	if err != nil {
		b.t.Fatal(err)
	}
	b.write(filepath.Join(name, "scripts", "journey-world-seed.sh"), string(body), 0o600)
	b.write(filepath.Join(name, "justfile"), worldJustfile, 0o600)
	for _, in := range worldInputs {
		b.write(filepath.Join(name, in), "one\n", 0o600)
	}
	b.write(filepath.Join(name, ".gitignore"), ".journey/\n", 0o600)
	for _, args := range [][]string{
		{"init", "-q"},
		{"config", "user.name", "Test Bot"},
		{"config", "user.email", "bot@example.test"},
		{"config", "commit.gpgsign", "false"},
		{"add", "-A"},
		{"commit", "-q", "-m", "world pin"},
	} {
		cmd := exec.Command("git", append([]string{"-C", b.path(name)}, args...)...) //nolint:gosec // G204: git on the test's own temp repository, a fixed subcommand list
		if out, err := cmd.CombinedOutput(); err != nil {
			b.t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	return b.path(name)
}

// world runs the tree's own script.
func (b worldBox) world(tree string, env []string, args ...string) (string, error) {
	b.t.Helper()
	argv := append([]string{filepath.Join(tree, "scripts", "journey-world-seed.sh")}, args...)
	cmd := exec.Command(b.bash, argv...) //nolint:gosec // G204: the pin starts the repository's own script on a fixed argv
	cmd.Env = append(os.Environ(),
		"PATH="+b.path("bin")+string(os.PathListSeparator)+os.Getenv("PATH"),
		"TESTORAMA_JOURNEY_WORLD_SEED_DIR="+b.path("seeds"),
		"TESTORAMA_JOURNEY_WORLD_MAX_AGE_HOURS=24",
		"JOURNEY_DIR=.journey",
		"JOURNEY_PORT=8891",
		"FAKE_LOG="+b.path("just.log"),
	)
	cmd.Env = append(cmd.Env, env...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func (b worldBox) snapshots() []string {
	b.t.Helper()
	m, err := filepath.Glob(b.path("seeds", "*", "seed-info"))
	if err != nil {
		b.t.Fatal(err)
	}
	return m
}

func (b worldBox) made() {
	b.t.Helper()
	out, err := b.world(b.tree("lander"), nil, "make")
	if err != nil {
		b.t.Fatalf("make: %v\n%s", err, out)
	}
	if got := b.snapshots(); len(got) != 1 {
		b.t.Fatalf("make wrote %v, want one snapshot; output:\n%s", got, out)
	}
}

func noWorld(t *testing.T, tree string) {
	t.Helper()
	if _, err := os.Stat(filepath.Join(tree, ".journey", "testorama.db")); err == nil {
		t.Error("a world was written by a refused apply")
	}
}

// TestJourneyWorldSeedApply: apply copies the database and the blobs and
// prints the seeded line, and a tree that already holds a world keeps it.
// THE NAMED MUTANTS: the blobs not copied; the existing-world test dropped.
func TestJourneyWorldSeedApply(t *testing.T) {
	t.Parallel()
	b := newWorldBox(t)
	b.made()
	lane := b.tree("lane")
	out, err := b.world(lane, nil, "apply", lane)
	if err != nil {
		t.Fatalf("apply: %v\n%s", err, out)
	}
	for _, want := range []string{"journey-world-seed: seeded " + filepath.Join(lane, ".journey"), "1 testruns, 2 files"} {
		if !strings.Contains(out, want) {
			t.Errorf("apply said %q, want %q in it", out, want)
		}
	}
	if got := b.read(filepath.Join("lane", ".journey", "data", "p", "blob")); got != "blob\n" {
		t.Errorf("the blob reads %q", got)
	}
	if _, err := os.Stat(filepath.Join(lane, ".journey", "testorama.db")); err != nil {
		t.Errorf("no database: %v", err)
	}

	b.write(filepath.Join("lane", ".journey", "testorama.db"), "mine\n", 0o600)
	out, err = b.world(lane, nil, "apply", lane)
	if err == nil || !strings.Contains(out, "already holds a world") {
		t.Errorf("apply over a world: %v, want a refusal:\n%s", err, out)
	}
	if got := b.read(filepath.Join("lane", ".journey", "testorama.db")); got != "mine\n" {
		t.Errorf("apply replaced a world that was there: %q", got)
	}
}

// TestJourneyWorldSeedStale: apply refuses a snapshot of other inputs, one
// input at a time, and one older than the bound, and names the cure. THE
// NAMED MUTANTS: any input left out of the key; the age test dropped.
func TestJourneyWorldSeedStale(t *testing.T) {
	t.Parallel()
	b := newWorldBox(t)
	b.made()
	changes := map[string]string{"justfile": strings.Replace(worldJustfile, "AUTH=none", "AUTH=keys", 1)}
	for _, in := range worldInputs {
		changes[in] = "two\n"
	}
	i := 0
	for file, body := range changes {
		i++
		name := "stale" + string(rune('a'+i))
		tree := b.tree(name)
		b.write(filepath.Join(name, file), body, 0o600)
		out, err := b.world(tree, nil, "apply", tree)
		if err == nil || !strings.Contains(out, "stale snapshot") || !strings.Contains(out, "just journey-world-seed make") {
			t.Errorf("apply with another %s: %v, want a refusal naming the cure:\n%s", file, err, out)
		}
		noWorld(t, tree)
	}

	// a recipe the world is not made of leaves the key alone
	other := b.tree("other")
	b.write(filepath.Join("other", "justfile"), strings.Replace(worldJustfile, "true", "false", 1), 0o600)
	if out, err := b.world(other, nil, "apply", other); err != nil {
		t.Errorf("apply with another unrelated recipe: %v\n%s", err, out)
	}

	old := b.tree("old")
	out, err := b.world(old, []string{"TESTORAMA_JOURNEY_WORLD_MAX_AGE_HOURS=0"}, "apply", old)
	if err == nil || !strings.Contains(out, "stale snapshot") || !strings.Contains(out, "just journey-world-seed make") {
		t.Errorf("apply past the age bound: %v, want a refusal naming the cure:\n%s", err, out)
	}
	noWorld(t, old)
}

// TestJourneyWorldSeedMake: make refuses changed product code, a tree that
// holds a world, and a port another process holds; none writes a snapshot.
// THE NAMED MUTANTS: any of the three tests dropped.
func TestJourneyWorldSeedMake(t *testing.T) {
	t.Parallel()
	b := newWorldBox(t)
	refused := func(tree, why string, env []string) {
		t.Helper()
		out, err := b.world(tree, env, "make")
		if err == nil || !strings.Contains(out, why) {
			t.Errorf("make: %v, want a refusal saying %q:\n%s", err, why, out)
		}
		if got := b.snapshots(); len(got) != 0 {
			t.Errorf("a refused make wrote %v", got)
		}
		if _, err := os.Stat(b.path("just.log")); err == nil {
			t.Error("make ran a recipe before it refused")
		}
	}
	dirty := b.tree("dirty")
	b.write(filepath.Join("dirty", "internal", "new.go"), "package internal\n", 0o600)
	refused(dirty, "the product code has changes", nil)

	held := b.tree("held")
	b.write(filepath.Join("held", ".journey", "testorama.db"), "mine\n", 0o600)
	refused(held, "already holds a world", nil)

	refused(b.tree("busy"), "is held by pid 424242", []string{"FAKE_HOLDER=424242"})
}
