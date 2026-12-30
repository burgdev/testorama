package main

// lane_port_test.go — the pins of THE LANE WORKSPACE'S PORT BLOCK (openspec
// lane-workspaces-workz, lot 1). scripts/lane-port.sh runs DIRECTLY in a
// throwaway tree holding a .env.local, from a working directory that is no
// workspace. The justfile's journey_port and its journey-world-seed recipe run
// through the real `just` in a tree holding this repository's justfile (and
// one appended recipe), scripts/lane-port.sh, scripts/web-workers.sh (the
// justfile asks it for a variable as it loads) and a stand-in
// journey-world-seed.sh that records the port it was handed.
// scripts/journey-shards.sh runs in journey_shards_test.go's box with the
// block written into the tree. No workspace is made: the block is a file.

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// theBlock is workz's managed block as `workz sync --isolated --no-install`
// wrote it in the change's probe (workz 0.15.0): the markers, the first and
// the last port, then the lines Testorama never reads.
const theBlock = `# >>> workz managed — do not edit between these markers >>>
PORT=8960
PORT_END=8969
DB_NAME=add_x
DATABASE_URL=postgres://localhost/add_x
COMPOSE_PROJECT_NAME=add_x
REDIS_URL=redis://localhost:8961
# <<< workz managed <<<
`

// lanePortScript is this tree's scripts/lane-port.sh.
func lanePortScript(t *testing.T) string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "scripts", "lane-port.sh"))
	if err != nil {
		t.Fatalf("scripts/lane-port.sh: %v", err)
	}
	return string(body)
}

// inherited is the process's environment without JOURNEY_PORT: a lane's shell
// may carry one, and every pin here is about the variable's absence.
func inherited() []string {
	var env []string
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "JOURNEY_PORT=") {
			env = append(env, kv)
		}
	}
	return env
}

// portBox is a tree with the script and whatever .env.local the test writes.
type portBox struct{ seedBox }

func newPortBox(t *testing.T) portBox {
	t.Helper()
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skipf("lane-port pin: bash is not on PATH (%v)", err)
	}
	b := portBox{seedBox{t: t, bash: bash, dir: t.TempDir()}}
	b.write(filepath.Join("tree", "scripts", "lane-port.sh"), lanePortScript(t), 0o600)
	b.write(filepath.Join("elsewhere", "filler"), "", 0o600)
	return b
}

func (b portBox) envLocal(body string) {
	b.t.Helper()
	if body != "" {
		b.write(filepath.Join("tree", ".env.local"), body, 0o600)
	}
}

// port runs the tree's script from a directory that holds no block, so no
// leg can pass by the working directory's leave: its stdout, its stderr and
// its status.
func (b portBox) port(args ...string) (string, string, error) {
	b.t.Helper()
	argv := append([]string{b.path("tree", "scripts", "lane-port.sh")}, args...)
	cmd := exec.Command(b.bash, argv...) //nolint:gosec // G204: the pin starts the repository's own script on a fixed argv
	cmd.Dir = b.path("elsewhere")
	cmd.Env = append(inherited(), "PATH="+b.path("bin")+string(os.PathListSeparator)+os.Getenv("PATH"))
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	return stdout.String(), stderr.String(), err
}

// wantPort pins one call: its stdout whole, an empty stderr and its status.
func (b portBox) wantPort(stdout, stderr string, err error, want string, ok bool, why string) {
	b.t.Helper()
	if (err == nil) != ok || stdout != want || stderr != "" {
		b.t.Errorf("%s: stdout %q, stderr %q, %v; want stdout %q, no stderr, ok %v", why, stdout, stderr, err, want, ok)
	}
}

// TestLanePortReadsTheManagedBlock: the block's first, last and second port
// come from the managed block alone (a PORT= line outside the markers, a
// service's or a framework's port inside it, are not the block's); outside a
// workspace nothing is printed and the status is 1, from any flag and any
// working directory. THE NAMED MUTANTS: the markers ignored; the exit 0
// outside.
func TestLanePortReadsTheManagedBlock(t *testing.T) {
	t.Parallel()
	first := func(b portBox, why string) {
		b.t.Helper()
		stdout, stderr, err := b.port()
		b.wantPort(stdout, stderr, err, "8960\n", true, why)
	}
	b := newPortBox(t)
	b.envLocal("PORT=1\n" + theBlock + "VITE_PORT=8963\nSERVER_PORT=8964\nPORT_API=8965\nPORT=2\n")
	first(b, "a PORT line outside the markers, a service's and a framework's inside it")
	for _, c := range []struct {
		flag string
		want string
	}{{"--end", "8969\n"}, {"--next", "8961\n"}} {
		stdout, stderr, err := b.port(c.flag)
		b.wantPort(stdout, stderr, err, c.want, true, "in the block: "+c.flag)
	}

	// workz matches a marker after a trim; the reader trims every line
	padded := newPortBox(t)
	padded.envLocal("  # >>> workz managed — do not edit between these markers >>>  \n\tPORT=8960  \n  PORT_END=8969\t\n  # <<< workz managed <<<  \n")
	first(padded, "markers and lines padded with whitespace")
	stdout, stderr, err := padded.port("--end")
	padded.wantPort(stdout, stderr, err, "8969\n", true, "padded: --end")

	// outside a workspace: no file, a file with no block, a block with no
	// PORT, a PORT that is no number, and the working directory's own file
	for why, body := range map[string]string{
		"no .env.local":            "",
		"a file with no block":     "PORT=1\n",
		"a block with no PORT":     "# >>> workz managed — do not edit between these markers >>>\nPORT_END=8969\n# <<< workz managed <<<\n",
		"a PORT that is no number": "# >>> workz managed — do not edit between these markers >>>\nPORT=eight\n# <<< workz managed <<<\n",
	} {
		x := newPortBox(t)
		x.envLocal(body)
		for _, flag := range []string{"", "--end", "--next"} {
			stdout, stderr, err := x.port(flag)
			x.wantPort(stdout, stderr, err, "", false, why+" ("+flag+")")
		}
	}
	cwd := newPortBox(t)
	cwd.write(filepath.Join("elsewhere", ".env.local"), theBlock, 0o600)
	stdout, stderr, err = cwd.port()
	cwd.wantPort(stdout, stderr, err, "", false, "the working directory's block is not the tree's")

	// a block of one port: its last is its first, and there is no second
	one := newPortBox(t)
	one.envLocal("# >>> workz managed — do not edit between these markers >>>\nPORT=8960\n# <<< workz managed <<<\n")
	stdout, stderr, err = one.port("--end")
	one.wantPort(stdout, stderr, err, "8960\n", true, "one port: its last")
	stdout, stderr, err = one.port("--next")
	one.wantPort(stdout, stderr, err, "", false, "one port: no second")

	// an unknown flag is a usage error (2), never a port
	stdout, stderr, err = b.port("--bogus")
	if stdout != "" || err == nil || !strings.Contains(stderr, "usage:") {
		t.Errorf("an unknown flag: stdout %q, stderr %q, %v; want no port and the usage", stdout, stderr, err)
	}
}

// justBox is a tree with this repository's justfile and the scripts its
// journey_port, journey-world-seed and one appended recipe need; the stand-in
// world seed records the port the recipe handed it.
type justBox struct {
	seedBox
	tree string
	just string
}

const worldSeedStandIn = `#!/usr/bin/env bash
echo "port=${JOURNEY_PORT-unset} $*" >>"$FAKE_LOG"
`

const pinOther = `
# the pin's own recipe: an unrelated one, to prove the justfile loads and runs
# outside a workspace (just evaluates journey_port as it loads, for every
# recipe).
pin-other:
    @echo "pin-other ran"
`

func newJustBox(t *testing.T, block bool) justBox {
	t.Helper()
	just, err := exec.LookPath("just")
	if err != nil {
		t.Skipf("journey_port pin: just is not on PATH (%v)", err)
	}
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skipf("journey_port pin: bash is not on PATH (%v)", err)
	}
	b := justBox{seedBox: seedBox{t: t, bash: bash, dir: t.TempDir()}, just: just}
	b.tree = b.path("tree")
	for _, script := range []string{"web-workers.sh", "lane-port.sh"} {
		body, err := os.ReadFile(filepath.Join("..", "..", "scripts", script)) //nolint:gosec // G304: the repository's own scripts
		if err != nil {
			t.Fatalf("scripts/%s: %v", script, err)
		}
		b.write(filepath.Join("tree", "scripts", script), string(body), 0o600)
	}
	b.write(filepath.Join("tree", "scripts", "journey-world-seed.sh"), worldSeedStandIn, 0o600)
	justfile, err := os.ReadFile(filepath.Join("..", "..", "justfile"))
	if err != nil {
		t.Fatal(err)
	}
	b.write(filepath.Join("tree", "justfile"), string(justfile)+pinOther, 0o600)
	if block {
		b.write(filepath.Join("tree", ".env.local"), theBlock, 0o600)
	}
	return b
}

func (b justBox) justRun(env []string, args ...string) (string, error) {
	b.t.Helper()
	argv := append([]string{"--justfile", filepath.Join(b.tree, "justfile")}, args...)
	cmd := exec.Command(b.just, argv...) //nolint:gosec // G204: the repository's own justfile in the test's own tree
	cmd.Env = append(inherited(),
		"PATH="+b.path("bin")+string(os.PathListSeparator)+os.Getenv("PATH"),
		"TMPDIR="+b.path("tmp"),
		"FAKE_LOG="+b.path("world.log"),
	)
	cmd.Env = append(cmd.Env, env...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// TestJourneyPortDefaults: in a workspace `just --evaluate journey_port`
// prints the block's first port, JOURNEY_PORT overriding it; outside one it
// prints 8891, and an unrelated recipe runs there (the fallback sits inside
// the shell call, which just evaluates as the justfile loads). THE NAMED
// MUTANTS: the default chain cut at the block's link; cut at the fallback's
// (a non-zero exit outside a workspace fails every recipe).
func TestJourneyPortDefaults(t *testing.T) {
	t.Parallel()
	// `just --evaluate` prints the value with no trailing newline
	for _, c := range []struct {
		name  string
		block bool
		env   []string
		want  string
	}{
		{"in a workspace", true, nil, "8960"},
		{"in a workspace with JOURNEY_PORT", true, []string{"JOURNEY_PORT=8951"}, "8951"},
		{"outside a workspace", false, nil, "8891"},
		{"outside a workspace with JOURNEY_PORT", false, []string{"JOURNEY_PORT=8951"}, "8951"},
	} {
		b := newJustBox(t, c.block)
		out, err := b.justRun(c.env, "--evaluate", "journey_port")
		if err != nil || out != c.want {
			t.Errorf("%s: %q, %v; want %q", c.name, out, err, c.want)
		}
	}

	plain := newJustBox(t, false)
	out, err := plain.justRun(nil, "pin-other")
	if err != nil || !strings.Contains(out, "pin-other ran") {
		t.Errorf("an unrelated recipe outside a workspace: %q, %v; want it to run", out, err)
	}
	if out, err := plain.justRun(nil, "--list"); err != nil {
		t.Errorf("just --list outside a workspace: %v\n%s", err, out)
	}
}

// TestJourneyWorldSeedRecipePort: the journey-world-seed recipe hands its
// script journey_port, so in a workspace the world is made on the block's
// first port. THE NAMED MUTANT: the recipe's variable dropped.
func TestJourneyWorldSeedRecipePort(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name  string
		block bool
		env   []string
		want  string
	}{
		{"in a workspace", true, nil, "port=8960 make\n"},
		{"with JOURNEY_PORT", true, []string{"JOURNEY_PORT=8951"}, "port=8951 make\n"},
		{"outside a workspace", false, nil, "port=8891 make\n"},
	} {
		b := newJustBox(t, c.block)
		out, err := b.justRun(c.env, "journey-world-seed", "make")
		if err != nil {
			t.Errorf("%s: %v\n%s", c.name, err, out)
			continue
		}
		if got := b.read("world.log"); got != c.want {
			t.Errorf("%s: the script was handed %q, want %q", c.name, got, c.want)
		}
	}
}

// TestJourneyShardsBase: in a workspace the shards' base is the block's
// second port and N is lowered to the ports the block holds, with a line
// saying so; outside a workspace the base is 8901; JOURNEY_SHARD_PORT
// overrides both and picks its own range; a block of one port is refused
// before any server starts. THE NAMED MUTANTS: the base left at 8901; N not
// lowered.
func TestJourneyShardsBase(t *testing.T) {
	t.Parallel()
	workspace := func(t *testing.T, block string) shardsBox {
		t.Helper()
		b := newShardsBox(t)
		b.write(filepath.Join("tree", "scripts", "lane-port.sh"), lanePortScript(t), 0o600)
		if block != "" {
			b.write(filepath.Join("tree", ".env.local"), block, 0o600)
		}
		return b
	}
	servers := func(b shardsBox) []string {
		b.t.Helper()
		var ports []string
		for _, line := range strings.Split(b.read("log"), "\n") {
			if fields := strings.Fields(line); len(fields) == 3 && fields[0] == "_journey-serve" {
				ports = append(ports, fields[2])
			}
		}
		return ports
	}
	green := func(b shardsBox, env []string, why string, args ...string) string {
		b.t.Helper()
		out, err := b.shards(env, args...)
		if err != nil || !strings.Contains(out, "journey-shards: GREEN") {
			b.t.Errorf("%s: %v, want GREEN:\n%s", why, err, out)
		}
		return out
	}

	ws := workspace(t, theBlock)
	green(ws, []string{"JOURNEY_SHARD_PORT="}, "two shards in a workspace", "2", "a.e2e.ts")
	if got := strings.Join(servers(ws), " "); got != "8961 8962" {
		t.Errorf("in a workspace the shards bound %q, want 8961 8962", got)
	}

	many := workspace(t, theBlock)
	out := green(many, []string{"JOURNEY_SHARD_PORT="}, "twelve shards in a workspace", "12", "a.e2e.ts", "b.e2e.ts")
	if want := "lowering N from 12 to 9: the workspace's block holds 9 ports from 8961 to 8969"; !strings.Contains(out, want) {
		t.Errorf("want %q in:\n%s", want, out)
	}
	if got := strings.Join(servers(many), " "); got != "8961 8962 8963 8964 8965 8966 8967 8968 8969" {
		t.Errorf("in a workspace the shards bound %q, want 8961 to 8969 and no more", got)
	}
	if !strings.Contains(out, "all 9 shard(s)") || strings.Contains(out, "shard 10/") {
		t.Errorf("want nine shards and no tenth:\n%s", out)
	}

	plain := workspace(t, "")
	green(plain, []string{"JOURNEY_SHARD_PORT="}, "two shards outside a workspace", "2", "a.e2e.ts")
	if got := strings.Join(servers(plain), " "); got != "8901 8902" {
		t.Errorf("outside a workspace the shards bound %q, want 8901 8902", got)
	}

	over := workspace(t, theBlock)
	green(over, []string{"JOURNEY_SHARD_PORT=8951"}, "two shards with JOURNEY_SHARD_PORT in a workspace", "2", "a.e2e.ts")
	if got := strings.Join(servers(over), " "); got != "8951 8952" {
		t.Errorf("JOURNEY_SHARD_PORT in a workspace: the shards bound %q, want 8951 8952", got)
	}

	one := workspace(t, "# >>> workz managed — do not edit between these markers >>>\nPORT=8960\n# <<< workz managed <<<\n")
	out, err := one.shards([]string{"JOURNEY_SHARD_PORT="}, "2", "a.e2e.ts")
	if err == nil || !strings.Contains(out, "holds no port for a shard (PORT=8960, PORT_END=8960)") {
		t.Errorf("a block of one port: %v, want a refusal:\n%s", err, out)
	}
	if _, err := os.Stat(one.path("log")); err == nil {
		t.Errorf("a block of one port started a server:\n%s", out)
	}
}
