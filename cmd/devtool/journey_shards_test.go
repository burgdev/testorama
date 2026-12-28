package main

// journey_shards_test.go — the pins of THE LOCAL SHARDS (openspec
// improve-lane-resources). scripts/journey-shards.sh runs DIRECTLY in a
// throwaway tree with stand-ins on PATH: a `just` that records each
// shard's server, an `ss` that names it as its port's holder, a `free`
// with the memory the test asks for, and a `pnpm` whose "playwright"
// prints the closing lines and ends with the status the test wrote for
// that shard.

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const shardsFakeJust = `#!/usr/bin/env bash
echo "$1 $JOURNEY_DIR $JOURNEY_PORT" >>"$FAKE_LOG"
echo "$JOURNEY_PORT" >"$JOURNEY_DIR/port"
echo "9999999${JOURNEY_DIR##*/}" >"$JOURNEY_DIR/serve.pid"
`

const shardsFakeSS = `#!/usr/bin/env bash
if [ -n "${FAKE_HOLDER:-}" ]; then echo "LISTEN 0 1 127.0.0.1:8901 0.0.0.0:* users:((\"x\",pid=$FAKE_HOLDER,fd=1))"; fi
for d in .journey/shards/*/; do
    [ -f "$d/port" ] && echo "LISTEN 0 1 127.0.0.1:$(cat "$d/port") 0.0.0.0:* users:((\"x\",pid=$(cat "$d/serve.pid"),fd=1))"
done
exit 0
`

const shardsFakeFree = `#!/usr/bin/env bash
echo "               total        used        free      shared  buff/cache   available"
echo "Mem:              31          18           6           5          12          ${FAKE_AVAILABLE:-64}"
`

const shardsFakePnpm = `#!/usr/bin/env bash
for a in "$@"; do case "$a" in --shard=*) i="${a#--shard=}"; i="${i%/*}" ;; esac; done
echo "$TOR_JOURNEY_BASE $TOR_JOURNEY_DIR $*" >>"$FAKE_LOG.pw$i"
cat "$FAKE_OUT/$i.out" 2>/dev/null || printf '  2 skipped\n  5 passed (1.0s)\n'
exit "$(cat "$FAKE_OUT/$i.rc" 2>/dev/null || echo 0)"
`

type shardsBox struct{ seedBox }

func newShardsBox(t *testing.T) shardsBox {
	t.Helper()
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skipf("shards pin: bash is not on PATH (%v)", err)
	}
	b := shardsBox{seedBox{t: t, bash: bash, dir: t.TempDir()}}
	for name, body := range map[string]string{"just": shardsFakeJust, "ss": shardsFakeSS, "free": shardsFakeFree, "pnpm": shardsFakePnpm} {
		b.write(filepath.Join("bin", name), body, 0o755)
	}
	for _, script := range []string{"journey-shards.sh", "stop-recorded-pid.sh"} {
		body, err := os.ReadFile(filepath.Join("..", "..", "scripts", script)) //nolint:gosec // G304: the repository's own scripts
		if err != nil {
			t.Fatal(err)
		}
		b.write(filepath.Join("tree", "scripts", script), string(body), 0o600)
	}
	// the snapshot's apply has its own pins: here it only records its call
	b.write(filepath.Join("tree", "scripts", "journey-world-seed.sh"), "echo \"apply $JOURNEY_DIR\" >>\"$FAKE_LOG\"\n", 0o600)
	for _, f := range []string{"a.e2e.ts", "b.e2e.ts"} {
		b.write(filepath.Join("tree", "web", "tests", "journey", f), "", 0o600)
	}
	b.install(filepath.Join("shared", "node_modules"))
	if err := os.Symlink(b.path("shared", "node_modules"), b.path("tree", "web", "node_modules")); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(b.path("out"), 0o750); err != nil {
		t.Fatal(err)
	}
	return b
}

func (b shardsBox) shards(env []string, args ...string) (string, error) {
	b.t.Helper()
	argv := append([]string{b.path("tree", "scripts", "journey-shards.sh")}, args...)
	cmd := exec.Command(b.bash, argv...) //nolint:gosec // G204: the pin starts the repository's own script on a fixed argv
	cmd.Env = append(os.Environ(),
		"PATH="+b.path("bin")+string(os.PathListSeparator)+os.Getenv("PATH"),
		"TMPDIR="+b.path("tmp"),
		"JOURNEY_SHARD_PORT=8901",
		"JOURNEY_SHARDS_SPLIT=",
		"JOURNEY_SHARDS_FRESH=",
		"FAKE_LOG="+b.path("log"),
		"FAKE_OUT="+b.path("out"),
	)
	cmd.Env = append(cmd.Env, env...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// TestJourneyShardsMerged: each shard has its own snapshot, server, port,
// artifacts and one Playwright process with one filter, and the summary
// adds the counts of all. Fewer files than shards splits the cells. THE
// NAMED MUTANTS: one shard's counts alone; a shared port or output; the
// cell split dropped or always on.
func TestJourneyShardsMerged(t *testing.T) {
	t.Parallel()
	b := newShardsBox(t)
	out, err := b.shards(nil, "3", "a.e2e.ts")
	if err != nil {
		t.Fatalf("shards: %v\n%s", err, out)
	}
	for _, want := range []string{"all 3 shard(s): 15 passed, 6 skipped", "journey-shards: GREEN"} {
		if !strings.Contains(out, want) {
			t.Errorf("want %q in:\n%s", want, out)
		}
	}
	log := b.read("log")
	for _, want := range []string{
		"apply .journey/shards/1\n_journey-serve .journey/shards/1 8901\n",
		"apply .journey/shards/2\n_journey-serve .journey/shards/2 8902\n",
		"apply .journey/shards/3\n_journey-serve .journey/shards/3 8903\n",
	} {
		if !strings.Contains(log, want) {
			t.Errorf("want %q in the servers' log:\n%s", want, log)
		}
	}
	for i, port := range map[string]string{"1": "8901", "2": "8902", "3": "8903"} {
		got := b.read("log.pw" + i)
		if strings.Count(got, "\n") != 1 {
			t.Errorf("shard %s ran Playwright %d times", i, strings.Count(got, "\n"))
		}
		for _, want := range []string{
			"http://127.0.0.1:" + port + " .journey/shards/" + i + " ",
			"--shard=" + i + "/3 --fully-parallel --output=tests/journey/.artifacts/shard-" + i + " /(a\\.e2e\\.ts)$",
		} {
			if !strings.Contains(got, want) {
				t.Errorf("shard %s ran %q, want %q in it", i, got, want)
			}
		}
	}

	whole := newShardsBox(t)
	if out, err := whole.shards(nil, "2", "a.e2e.ts", "tests/journey/b.e2e.ts"); err != nil {
		t.Fatalf("shards: %v\n%s", err, out)
	}
	if got := whole.read("log.pw1"); strings.Contains(got, "--fully-parallel") || !strings.Contains(got, `/(a\.e2e\.ts|b\.e2e\.ts)$`) {
		t.Errorf("two files on two shards ran %q, want whole files under one filter", got)
	}
}

// TestJourneyShardsFailure: one shard's failure fails the whole and names
// its cell, and so does a shard that ends without a summary. THE NAMED
// MUTANTS: the exit status ignored; a missing summary read as zero cells.
func TestJourneyShardsFailure(t *testing.T) {
	t.Parallel()
	b := newShardsBox(t)
	b.write(filepath.Join("out", "2.out"), "  1 failed\n    a.e2e.ts:9:1 › the red cell\n  4 passed (1.0s)\n", 0o600)
	b.write(filepath.Join("out", "2.rc"), "1\n", 0o600)
	out, err := b.shards(nil, "2", "a.e2e.ts")
	if err == nil {
		t.Errorf("a failed shard ended 0:\n%s", out)
	}
	for _, want := range []string{"shard 2/2: exit 1: 4 passed, 1 failed", "a.e2e.ts:9:1 › the red cell", "all 2 shard(s): 9 passed, 1 failed, 2 skipped", "journey-shards: RED"} {
		if !strings.Contains(out, want) {
			t.Errorf("want %q in:\n%s", want, out)
		}
	}

	silent := newShardsBox(t)
	silent.write(filepath.Join("out", "1.out"), "it died\n", 0o600)
	out, err = silent.shards(nil, "2", "a.e2e.ts")
	if err == nil || !strings.Contains(out, "shard 1/2: exit 0: NO SUMMARY") || !strings.Contains(out, "journey-shards: RED") {
		t.Errorf("a shard with no summary: %v, want RED:\n%s", err, out)
	}
}

// TestJourneyShardsBounds: N is lowered to 2 GB a shard and says so; a
// held port and an unknown file are refused before any server starts. THE
// NAMED MUTANTS: the cap dropped; either refusal dropped.
func TestJourneyShardsBounds(t *testing.T) {
	t.Parallel()
	b := newShardsBox(t)
	out, err := b.shards([]string{"FAKE_AVAILABLE=5"}, "4", "a.e2e.ts")
	if err != nil {
		t.Fatalf("shards: %v\n%s", err, out)
	}
	if !strings.Contains(out, "lowering N from 4 to 2: 5 GB available") || !strings.Contains(out, "all 2 shard(s)") {
		t.Errorf("want N lowered to 2 and said:\n%s", out)
	}

	for why, c := range map[string]struct {
		env  []string
		file string
	}{
		"port 8901 is held by pid 424242": {[]string{"FAKE_HOLDER=424242"}, "a.e2e.ts"},
		"no journey file":                 {nil, "typo.e2e.ts"},
	} {
		x := newShardsBox(t)
		out, err := x.shards(c.env, "2", c.file)
		if err == nil || !strings.Contains(out, why) {
			t.Errorf("%v, want a refusal saying %q:\n%s", err, why, out)
		}
		if _, err := os.Stat(x.path("log")); err == nil {
			t.Errorf("a server was started before the refusal %q", why)
		}
	}
}
