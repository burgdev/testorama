package main

// journey_shards_test.go — the pins of THE LOCAL SHARDS (openspec
// improve-lane-resources). scripts/journey-shards.sh runs DIRECTLY in a
// throwaway tree with stand-ins on PATH: a `just` that records each
// shard's server, an `ss` that names it as its port's holder, a `free`
// with the memory the test asks for, and a `pnpm` whose "playwright"
// prints the closing lines and ends with the status the test wrote for
// that shard. Both `just` and `pnpm` record whether they hold the run's
// lock (fd 9). A leftover server is a real process: a copy of bash under
// the shard's testorama path, which the stop script identifies.

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

const shardsFakeJust = `#!/usr/bin/env bash
echo "$1 $JOURNEY_DIR $JOURNEY_PORT" >>"$FAKE_LOG"
if { true >&9; } 2>/dev/null; then echo "server holds the lock" >>"$FAKE_LOG"; fi
echo "$JOURNEY_PORT" >"$JOURNEY_DIR/port"
echo "9999999${JOURNEY_DIR##*/}" >"$JOURNEY_DIR/serve.pid"
`

const shardsFakeSS = `#!/usr/bin/env bash
# FAKE_LEFTOVER=port:pid holds its port while that process lives
if [ -n "${FAKE_LEFTOVER:-}" ]; then
    pid="${FAKE_LEFTOVER#*:}"
    state="$(sed 's/.*) //' "/proc/$pid/stat" 2>/dev/null | cut -c1)"
    if [ -n "$state" ] && [ "$state" != Z ]; then echo "LISTEN 0 1 127.0.0.1:${FAKE_LEFTOVER%:*} 0.0.0.0:* users:((\"x\",pid=$pid,fd=1))"; fi
fi
if [ -n "${FAKE_HOLDER:-}" ]; then echo "LISTEN 0 1 127.0.0.1:8901 0.0.0.0:* users:((\"x\",pid=$FAKE_HOLDER,fd=1))"; fi
for d in .journey/shards/*/; do
    [ -f "$d/port" ] && echo "LISTEN 0 1 127.0.0.1:$(cat "$d/port") 0.0.0.0:* users:((\"x\",pid=${FAKE_SQUATTER:-$(cat "$d/serve.pid")},fd=1))"
done
exit 0
`

const shardsFakeFree = `#!/usr/bin/env bash
echo "               total        used        free      shared  buff/cache   available"
echo "Mem:              31          18           6           5          12          ${FAKE_AVAILABLE:-64}"
`

const shardsFakePnpm = `#!/usr/bin/env bash
i="${TOR_JOURNEY_DIR##*/}"
if { true >&9; } 2>/dev/null; then echo held >"$FAKE_LOG.lock$i"; fi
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
		"FAKE_HOLDER=",
		"FAKE_SQUATTER=",
		"FAKE_LEFTOVER=",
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
			"--pass-with-no-tests --shard=" + i + "/3 --fully-parallel --output=" + b.path("tmp", "journey-shards") + "/",
			"/artifacts-" + i + " /(a\\.e2e\\.ts)$",
		} {
			if !strings.Contains(got, want) {
				t.Errorf("shard %s ran %q, want %q in it", i, got, want)
			}
		}
	}

	log = b.read("log")
	if strings.Contains(log, "server holds the lock") {
		t.Errorf("a server inherited the run's lock, so a leftover one would refuse every later run:\n%s", log)
	}
	if got := b.read("log.lock1"); got != "held\n" {
		t.Errorf("a runner does not hold the run's lock: %q", got)
	}

	whole := newShardsBox(t)
	out, err = whole.shards(nil, "2", "a.e2e.ts", "tests/journey/b.e2e.ts")
	if err != nil {
		t.Fatalf("shards: %v\n%s", err, out)
	}
	for i, file := range map[string]string{"1": "a", "2": "b"} {
		got := whole.read("log.pw" + i)
		if strings.Contains(got, "--shard=") || !strings.HasSuffix(got, ` /(`+file+`\.e2e\.ts)$`+"\n") {
			t.Errorf("shard %s ran %q, want the whole of %s.e2e.ts alone", i, got, file)
		}
		if want := "shard " + i + "/2: exit 0: 5 passed, 2 skipped [" + file + ".e2e.ts]"; !strings.Contains(out, want) {
			t.Errorf("want %q in:\n%s", want, out)
		}
	}
}

// TestJourneyShardsFiles: whole files are dealt largest first, so every
// shard has one; a forced file split never starts a shard without a file; a
// shard Playwright had nothing to run in is no failure, a run with no cell
// at all is. THE NAMED MUTANTS: the order by name alone; N left above the
// file count; an empty log read as a missing summary; no cell read as green.
func TestJourneyShardsFiles(t *testing.T) {
	t.Parallel()
	b := newShardsBox(t)
	b.write(filepath.Join("tree", "web", "tests", "journey", "c.e2e.ts"), "a longer file\n", 0o600)
	if out, err := b.shards(nil, "2", "a.e2e.ts", "b.e2e.ts", "c.e2e.ts", "a.e2e.ts"); err != nil {
		t.Fatalf("shards: %v\n%s", err, out)
	}
	for i, want := range map[string]string{"1": `/(c\.e2e\.ts|b\.e2e\.ts)$`, "2": `/(a\.e2e\.ts)$`} {
		if got := b.read("log.pw" + i); !strings.HasSuffix(got, " "+want+"\n") {
			t.Errorf("shard %s ran %q, want %q", i, got, want)
		}
	}

	forced := newShardsBox(t)
	out, err := forced.shards([]string{"JOURNEY_SHARDS_SPLIT=file"}, "3", "a.e2e.ts", "b.e2e.ts")
	if err != nil || !strings.Contains(out, "lowering N from 3 to 2: whole files") || !strings.Contains(out, "all 2 shard(s)") {
		t.Errorf("a forced file split over 2 files: %v, want 2 shards and said:\n%s", err, out)
	}

	idle := newShardsBox(t)
	idle.write(filepath.Join("out", "2.out"), "", 0o600)
	out, err = idle.shards(nil, "2", "a.e2e.ts")
	if err != nil || !strings.Contains(out, "shard 2/2: exit 0: no files: nothing to run") || !strings.Contains(out, "journey-shards: GREEN") {
		t.Errorf("a shard with nothing to run: %v, want GREEN:\n%s", err, out)
	}

	none := newShardsBox(t)
	none.write(filepath.Join("out", "1.out"), "", 0o600)
	none.write(filepath.Join("out", "2.out"), "", 0o600)
	out, err = none.shards(nil, "2", "a.e2e.ts")
	if err == nil || !strings.Contains(out, "no cell ran") || !strings.Contains(out, "journey-shards: RED") {
		t.Errorf("a run with no cell: %v, want RED:\n%s", err, out)
	}
}

// server starts a real process that the stop script takes for the server
// of the shard's world: its executable is that world's testorama, "serve"
// in its command line. The returned channel closes when it ends.
func (b shardsBox) server(shard string) (int, <-chan struct{}) {
	b.t.Helper()
	dir := b.path("tree", ".journey", "shards", shard)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		b.t.Fatal(err)
	}
	exe := filepath.Join(dir, "testorama")
	// cp writes it, so no descriptor of this process can hold it busy
	if out, err := exec.Command("cp", b.bash, exe).CombinedOutput(); err != nil { //nolint:gosec // G204: a copy of bash into the test's own directory
		b.t.Fatalf("cp: %v\n%s", err, out)
	}
	cmd := exec.Command(exe, "-c", "echo up; while :; do sleep 0.1; done", "serve") //nolint:gosec // G204: the copy made above
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		b.t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		b.t.Fatal(err)
	}
	if _, err := bufio.NewReader(stdout).ReadString('\n'); err != nil {
		b.t.Fatal(err)
	}
	ended := make(chan struct{})
	go func() {
		_ = cmd.Wait()
		close(ended)
	}()
	b.t.Cleanup(func() {
		_ = cmd.Process.Kill()
		<-ended
	})
	b.write(filepath.Join("tree", ".journey", "shards", shard, "serve.pid"), strconv.Itoa(cmd.Process.Pid)+"\n", 0o600)
	return cmd.Process.Pid, ended
}

func isEnded(ended <-chan struct{}) bool {
	select {
	case <-ended:
		return true
	case <-time.After(2 * time.Second):
		return false
	}
}

// lock takes the run's lock in the box's tree and holds it until the test
// ends, as a live run does.
func (b shardsBox) lock() {
	b.t.Helper()
	if _, err := exec.LookPath("flock"); err != nil {
		b.t.Skipf("shards pin: flock is not on PATH (%v)", err)
	}
	b.write(filepath.Join("tree", ".journey", "shards.lock"), "", 0o600)
	// --no-fork and exec: one process holds the lock, and the kill ends it
	cmd := exec.Command("flock", "--no-fork", b.path("tree", ".journey", "shards.lock"), b.bash, "-c", "echo held; exec sleep 60") //nolint:gosec // G204: the pin's own lock holder
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		b.t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		b.t.Fatal(err)
	}
	b.t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	})
	if _, err := bufio.NewReader(stdout).ReadString('\n'); err != nil {
		b.t.Fatal(err)
	}
}

// TestJourneyShardsLeftover: the servers a killed run left, on a port this
// run takes and on a shard it does not reach, are stopped before the ports
// are checked. THE NAMED MUTANTS: the port check before the stop; only this
// run's shards stopped.
func TestJourneyShardsLeftover(t *testing.T) {
	t.Parallel()
	b := newShardsBox(t)
	pid1, ended1 := b.server("1")
	_, ended3 := b.server("3")
	out, err := b.shards([]string{"FAKE_LEFTOVER=8901:" + strconv.Itoa(pid1)}, "2", "a.e2e.ts")
	if err != nil || !strings.Contains(out, "journey-shards: GREEN") {
		t.Errorf("a rerun after a killed run: %v, want GREEN:\n%s", err, out)
	}
	if !isEnded(ended1) || !isEnded(ended3) {
		t.Errorf("a leftover server still runs:\n%s", out)
	}
}

// TestJourneyShardsOneRun: while a run holds the lock a second is refused,
// with any port range; it stops, removes and starts nothing. THE NAMED
// MUTANTS: the lock dropped; taken after the leftover stop.
func TestJourneyShardsOneRun(t *testing.T) {
	t.Parallel()
	b := newShardsBox(t)
	b.lock()
	_, ended := b.server("1")
	b.write(filepath.Join("tree", ".journey", "shards", "1", "testorama.db"), "the live world", 0o600)
	out, err := b.shards([]string{"JOURNEY_SHARD_PORT=8951"}, "2", "a.e2e.ts")
	if err == nil || !strings.Contains(out, "a shard run is already going in this clone") {
		t.Errorf("a second run: %v, want the refusal:\n%s", err, out)
	}
	if isEnded(ended) {
		t.Errorf("the second run stopped the live run's server:\n%s", out)
	}
	if got := b.read(filepath.Join("tree", ".journey", "shards", "1", "testorama.db")); got != "the live world" {
		t.Errorf("the live run's world: %q", got)
	}
	if _, err := os.Stat(b.path("log")); err == nil {
		t.Errorf("the second run started a server:\n%s", out)
	}
}

// TestJourneyCleanShards runs the repository's own journey-clean recipe: it
// stops the servers a killed shard run left before their pidfiles go, and
// leaves the worlds of a run that is going. THE NAMED MUTANTS: the stop
// dropped; the lock ignored.
func TestJourneyCleanShards(t *testing.T) {
	t.Parallel()
	just, err := exec.LookPath("just")
	if err != nil {
		t.Skipf("journey-clean pin: just is not on PATH (%v)", err)
	}
	box := func() shardsBox {
		b := newShardsBox(t)
		body, err := os.ReadFile(filepath.Join("..", "..", "justfile"))
		if err != nil {
			t.Fatal(err)
		}
		b.write(filepath.Join("tree", "justfile"), string(body), 0o600)
		// the justfile asks this script for a variable as it loads
		workers, err := os.ReadFile(filepath.Join("..", "..", "scripts", "web-workers.sh"))
		if err != nil {
			t.Fatal(err)
		}
		b.write(filepath.Join("tree", "scripts", "web-workers.sh"), string(workers), 0o600)
		return b
	}
	clean := func(b shardsBox) (string, error) {
		cmd := exec.Command(just, "--justfile", b.path("tree", "justfile"), "journey-clean") //nolint:gosec // G204: the repository's own recipe in the test's tree
		cmd.Env = append(os.Environ(),
			"PATH="+b.path("bin")+string(os.PathListSeparator)+os.Getenv("PATH"),
			"TMPDIR="+b.path("tmp"), "JOURNEY_DIR=.journey", "JOURNEY_PORT=8891",
			"FAKE_HOLDER=", "FAKE_SQUATTER=", "FAKE_LEFTOVER=",
		)
		out, err := cmd.CombinedOutput()
		return string(out), err
	}

	b := box()
	_, ended := b.server("1")
	out, err := clean(b)
	if err != nil || !isEnded(ended) {
		t.Errorf("journey-clean left a shard's server running: %v\n%s", err, out)
	}
	if _, err := os.Stat(b.path("tree", ".journey")); err == nil {
		t.Errorf("journey-clean left .journey/:\n%s", out)
	}

	live := box()
	live.lock()
	_, ended = live.server("1")
	out, err = clean(live)
	if err == nil || isEnded(ended) {
		t.Errorf("journey-clean during a shard run: %v, want a refusal that stops nothing:\n%s", err, out)
	}
	if _, err := os.Stat(live.path("tree", ".journey", "shards", "1", "serve.pid")); err != nil {
		t.Errorf("journey-clean removed a live run's world: %v\n%s", err, out)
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
// held port and an unknown file are refused before any server starts; a
// port that another process holds after the start ends the run before any
// cell. THE NAMED MUTANTS: the cap dropped; either refusal dropped; the
// holder after the start unread.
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

	other := newShardsBox(t)
	out, err = other.shards([]string{"FAKE_SQUATTER=424242"}, "2", "a.e2e.ts")
	if err == nil || !strings.Contains(out, "port 8901 is not held by this shard's server (holder: 424242)") {
		t.Errorf("another process on the port after the start: %v, want a refusal:\n%s", err, out)
	}
	if _, err := os.Stat(other.path("log.pw1")); err == nil {
		t.Errorf("cells ran against another process's server:\n%s", out)
	}
}
