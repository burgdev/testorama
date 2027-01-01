package main

// lane_workspace_test.go — the pins of THE LANE WORKSPACE COMMAND (openspec
// lane-workspaces-workz, lot 2). scripts/lane-workspace.sh runs DIRECTLY, by
// the main checkout's own copy, from a working directory that is no
// repository, against a scratch box: one git repository (the main checkout:
// this tree's .gitignore and .workz.toml, the five scripts, the journey
// world's inputs, two commits and an origin/main ref), a shared install, a
// type seed made in a lander worktree of the lanes' layout, a world snapshot
// made by journey_world_seed_test.go's box, and stand-ins on PATH: a `workz`
// that allocates blocks from a private registry, logs its argv and answers
// the same block again (as the real one does), and a `paseo` whose create
// makes a real worktree and whose ls answers as the daemon does. No real
// workspace is made and no real workz verb runs: the master alone makes
// workspaces, and the real `done` and `reap` reach listeners.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

// fakeWorkz is the stand-in for workz 0.15.0: the two verbs the lane command
// uses, with the real one's shapes. Blocks come from FAKE_WORKZ_BASE (the
// real base, 8960, unless the box names another: laneBox.env names the
// band's last block, cellsBlock) or the one FAKE_WORKZ_BLOCK names; the
// registry sits where the real one puts it (the XDG config dir, else
// ~/.config), keyed <repo>/<branch slug>, and answers the same block again;
// the managed block is written with the user's lines kept above it; `done`
// reaps the block's listeners unless --no-reap is passed, as the real one
// does, but only processes whose cwd lies under the box (a lane kills only
// its own). FAKE_WORKZ_SYNC_RC makes sync refuse; FAKE_WORKZ_DONE_KEEPS
// makes done leave the entry.
const fakeWorkz = `#!/usr/bin/env python3
import json, os, re, subprocess, sys

argv = sys.argv[1:]
with open(os.environ["FAKE_LOG"], "a") as log:
    log.write("workz " + " ".join(argv) + "\n")


def slug(s):
    return "_".join(p for p in re.split(r"[^a-z0-9]+", s.lower()) if p)


common = subprocess.check_output(["git", "rev-parse", "--path-format=absolute", "--git-common-dir"], text=True).strip()
repo = os.path.basename(os.path.dirname(common))
registry = os.path.join(os.environ.get("XDG_CONFIG_HOME") or os.path.join(os.environ["HOME"], ".config"), "workz", "ports.json")


def load():
    try:
        with open(registry) as f:
            return json.load(f)
    except FileNotFoundError:
        return {"allocations": {}}


def save(reg):
    os.makedirs(os.path.dirname(registry), exist_ok=True)
    with open(registry, "w") as f:
        json.dump(reg, f, indent=2)


def listeners(port):
    out = subprocess.run(["ss", "-Htlnp", "sport = :%d" % port], capture_output=True, text=True).stdout
    pids = sorted({int(p) for p in re.findall(r"pid=(\d+)", out)})
    own = []
    box = os.environ["FAKE_BOX"]
    for pid in pids:
        try:
            cwd = os.readlink("/proc/%d/cwd" % pid)
        except OSError:
            continue
        if cwd.startswith(box):
            own.append(pid)
    return own


verb = argv[0]
if verb == "sync":
    if os.environ.get("FAKE_WORKZ_SECONDS"):
        try:
            with open(os.environ["FAKE_CLOCK"]) as f:
                now = float(f.read())
        except FileNotFoundError:
            now = 0.0
        with open(os.environ["FAKE_CLOCK"], "w") as f:
            f.write(str(now + float(os.environ["FAKE_WORKZ_SECONDS"])))
    isolated = "--isolated" in argv
    as_json = "--json" in argv
    path = next((a for a in argv[1:] if not a.startswith("-")), os.getcwd())
    branch = subprocess.check_output(["git", "-C", path, "symbolic-ref", "--short", "HEAD"], text=True).strip()
    key = "%s/%s" % (slug(repo), slug(branch))
    reg = load()
    if not isolated:
        # as the real one: no block, no managed block, no entry
        if as_json:
            print(json.dumps({"branch": branch, "copied": [], "installed": None, "isolation": None,
                              "symlinked": [], "warnings": [], "worktree": path}, indent=2))
        sys.exit(0)
    alloc = reg["allocations"].get(key)
    if alloc is None:
        base = int(os.environ.get("FAKE_WORKZ_BLOCK") or os.environ.get("FAKE_WORKZ_BASE", "8960"))
        if not os.environ.get("FAKE_WORKZ_BLOCK"):
            # the lowest free block: the registry read, no listener (measured)
            taken = [(a["port"], a["port"] + a["port_count"]) for a in reg["allocations"].values()]
            while any(base < end and base + 10 > start for start, end in taken):
                base += 10
        alloc = {"port": base, "port_count": 10, "branch": branch, "db_name": slug(branch),
                 "compose_project": slug(branch), "worktree_path": path,
                 "allocated_at": "2026-12-30T18:00:00Z"}
        reg["allocations"][key] = alloc
        save(reg)
    env = os.path.join(path, ".env.local")
    user, in_block = [], False
    if os.path.exists(env):
        for line in open(env).read().splitlines():
            s = line.strip()
            if s == "# >>> workz managed — do not edit between these markers >>>":
                in_block = True
                continue
            if s == "# <<< workz managed <<<":
                in_block = False
                continue
            if not in_block:
                user.append(line)
        while user and not user[-1].strip():
            user.pop()
    end = alloc["port"] + alloc["port_count"] - 1
    block = ["# >>> workz managed — do not edit between these markers >>>",
             "PORT=%d" % alloc["port"], "PORT_END=%d" % end, "DB_NAME=%s" % alloc["db_name"],
             "DATABASE_URL=postgres://localhost/%s" % alloc["db_name"],
             "COMPOSE_PROJECT_NAME=%s" % alloc["compose_project"],
             "REDIS_URL=redis://localhost:%d" % (alloc["port"] + 1), "# <<< workz managed <<<"]
    with open(env, "w") as f:
        if user:
            f.write("\n".join(user) + "\n\n")
        f.write("\n".join(block) + "\n")
    if as_json:
        print(json.dumps({"branch": branch, "copied": [], "installed": None,
                          "isolation": {"compose_project": alloc["compose_project"], "db_name": alloc["db_name"],
                                        "env_file": ".env.local", "port": alloc["port"], "port_count": alloc["port_count"],
                                        "port_end": end, "services": {}},
                          "symlinked": [], "warnings": [], "worktree": path}, indent=2))
    if os.environ.get("FAKE_WORKZ_SYNC_RC"):
        # the block is written and the entry saved, THEN the refusal: a
        # caller that swallows the exit code goes on with a block in hand
        print("fake workz: sync refuses after the block was written (FAKE_WORKZ_SYNC_RC=%s)" % os.environ["FAKE_WORKZ_SYNC_RC"], file=sys.stderr)
        sys.exit(int(os.environ["FAKE_WORKZ_SYNC_RC"]))
elif verb == "done":
    rest = argv[1:]
    named = [a for a in rest if not a.startswith("-")]
    branch = named[0] if named else subprocess.check_output(["git", "symbolic-ref", "--short", "HEAD"], text=True).strip()
    key = "%s/%s" % (slug(repo), slug(branch))
    reg = load()
    alloc = reg["allocations"].get(key)
    listed = subprocess.run(["git", "worktree", "list", "--porcelain"], capture_output=True, text=True).stdout
    if alloc is None and "branch refs/heads/%s\n" % branch not in listed:
        print("fake workz: worktree not found for %s" % branch, file=sys.stderr)
        sys.exit(1)
    print("worktree directory already gone — completing cleanup from registry")
    if "--no-reap" not in rest and alloc:
        for port in range(alloc["port"], alloc["port"] + alloc["port_count"]):
            for pid in listeners(port):
                os.kill(pid, 9)
    if not os.environ.get("FAKE_WORKZ_DONE_KEEPS"):
        reg["allocations"].pop(key, None)
        save(reg)
    print("pruning stale worktree metadata")
    print("done!")
else:
    print("fake workz: %s is not modelled" % verb, file=sys.stderr)
    sys.exit(2)
`

// fakePaseo is the stand-in for the Paseo CLI: `workspace create --json`
// makes a REAL worktree of the caller's repository on --new-branch from
// --base at FAKE_PASEO_ROOT/<slug> (a taken slug gets -1, as Paseo's does;
// the branch is cut --no-track, as Paseo cuts it) and answers as the daemon
// does; `ls` lists the workspaces it made, the background ones only with
// --background; `archive` removes the worktree and the entry. Every argv is
// logged. FAKE_PASEO_RC fails the create AFTER the worktree was made;
// FAKE_PASEO_BRANCH_SUFFIX and FAKE_PASEO_HEAD are the two ways a create
// can deviate from what was asked.
const fakePaseo = `#!/usr/bin/env python3
import json, os, subprocess, sys

argv = sys.argv[1:]
with open(os.environ["FAKE_LOG"], "a") as log:
    log.write("paseo " + " ".join(argv) + "\n")
state = os.environ["FAKE_PASEO_STATE"]
root = os.environ["FAKE_PASEO_ROOT"]


def load():
    try:
        with open(state) as f:
            return json.load(f)
    except FileNotFoundError:
        return []


def save(entries):
    os.makedirs(os.path.dirname(state), exist_ok=True)
    with open(state, "w") as f:
        json.dump(entries, f, indent=2)


def tick(name):
    secs = os.environ.get(name)
    if not secs:
        return
    try:
        with open(os.environ["FAKE_CLOCK"]) as f:
            now = float(f.read())
    except FileNotFoundError:
        now = 0.0
    with open(os.environ["FAKE_CLOCK"], "w") as f:
        f.write(str(now + float(secs)))


def flag(name, default=None):
    return argv[argv.index(name) + 1] if name in argv else default


words = argv[:2]
if words == ["workspace", "create"]:
    tick("FAKE_PASEO_SECONDS")
    if "--json" not in argv:
        print("fake paseo: --json is all this stand-in answers", file=sys.stderr)
        sys.exit(2)
    repo = subprocess.check_output(["git", "rev-parse", "--show-toplevel"], text=True).strip()
    slug = flag("--worktree-slug")
    branch = flag("--new-branch") + os.environ.get("FAKE_PASEO_BRANCH_SUFFIX", "")
    base = os.environ.get("FAKE_PASEO_HEAD") or flag("--base")
    path = os.path.join(root, slug)
    if os.path.exists(path):
        slug += "-1"
        path = os.path.join(root, slug)
    subprocess.run(["git", "-C", repo, "worktree", "add", "--no-track", "-b", branch, path, base], check=True, capture_output=True)
    entries = load()
    entry = {"workspaceId": "wks_%012x" % (0x5eed0000 + len(entries) + 1), "cwd": path, "name": slug,
             "branch": branch, "background": True, "isolation": "worktree", "project": "proj_testorama",
             "status": "active"}
    save(entries + [entry])
    # the answer is printed, THEN the refusal (FAKE_PASEO_RC): a caller that
    # swallows the exit code would provision the workspace it was warned about
    print(json.dumps(entry))
    rc = os.environ.get("FAKE_PASEO_RC")
    if rc:
        print("fake paseo: workspace create failed after the worktree was made (FAKE_PASEO_RC=%s)" % rc, file=sys.stderr)
        sys.exit(int(rc))
elif words == ["workspace", "ls"]:
    if "--json" not in argv:
        print("fake paseo: --json is all this stand-in answers", file=sys.stderr)
        sys.exit(2)
    entries = load()
    if "--background" not in argv:
        entries = [e for e in entries if not e["background"]]
    print(json.dumps(entries))
elif words == ["workspace", "archive"]:
    entries = load()
    entry = next((e for e in entries if e["workspaceId"] == argv[2]), None)
    if entry is None:
        print("fake paseo: no workspace %s" % argv[2], file=sys.stderr)
        sys.exit(1)
    subprocess.run(["git", "worktree", "remove", "--force", entry["cwd"]], check=True, capture_output=True)
    save([e for e in entries if e is not entry])
    print(json.dumps({"ok": True}))
else:
    print("fake paseo: %s is not modelled" % words, file=sys.stderr)
    sys.exit(2)
`

// laneRecord is _work/lane.json.
type laneRecord struct {
	Change           string `json:"change"`
	WorkspaceID      string `json:"workspace_id"`
	Path             string `json:"path"`
	Port             int    `json:"port"`
	PortEnd          int    `json:"port_end"`
	SharedWebModules string `json:"shared_web_modules"`
	ProvisionedAt    string `json:"provisioned_at"`
	laneRecordBox
	Boxes []laneRecordBox `json:"boxes"`
}

// laneRecordBox is one time box of a workspace.
type laneRecordBox struct {
	Minutes int    `json:"box_minutes"`
	EndsAt  string `json:"box_ends_at"`
}

// fakeGH is the stand-in `gh` of the lane command: it answers the merged
// pull requests FAKE_GH_PRS names and ends FAKE_GH_RC. The real one is
// never reached.
const fakeGH = `#!/usr/bin/env bash
echo "gh $*" >>"$FAKE_LOG"
if [ -n "${FAKE_GH_PRS:-}" ]; then printf '%s\n' "$FAKE_GH_PRS"; else echo '[]'; fi
exit "${FAKE_GH_RC:-0}"
`

// fakeDate is the clock of the lane-new bound: `date +%s.%N` reads what the
// stand-ins of paseo and workz added to FAKE_CLOCK and nothing else; every
// other call is the real date's.
const fakeDate = `#!/usr/bin/env bash
if [ "${1:-}" = "+%s.%N" ]; then
    awk -v o="$(cat "$FAKE_CLOCK" 2>/dev/null || echo 0)" 'BEGIN { printf "%.6f\n", 1000000000 + o }'
    exit 0
fi
exec "$REAL_DATE" "$@"
`

// laneBox is one machine: the shared install, the repository, the seeds and
// the two stand-ins.
type laneBox struct {
	seedBox
	shared    string // the shared install (web/node_modules)
	repo      string // the main checkout
	paseoRoot string // where the stand-in paseo puts its worktrees (<root>/<hash>/<slug>)
	base      string // origin/main's commit
	world     worldBox
}

// laneTreeFiles are this tree's files the repository carries, by name.
var laneTreeFiles = []string{".gitignore", ".workz.toml", "web/.gitignore", "scripts/lane-workspace.sh", "scripts/lane-port.sh", "scripts/lane-base-seed.sh",
	"scripts/web-types-seed.sh", "scripts/journey-world-seed.sh", "scripts/compile-slot.sh"}

func laneBoxGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...) //nolint:gosec // G204: git on the test's own temp repository, a fixed subcommand list
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// put and get read and write by ABSOLUTE path (the seed box's write and
// read take paths relative to the box's directory).
func (b laneBox) put(path, body string, mode os.FileMode) {
	b.t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		b.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), mode); err != nil { //nolint:gosec // G703: the path lies under the test's own temp directory
		b.t.Fatal(err)
	}
}

func (b laneBox) get(path string) string {
	b.t.Helper()
	body, err := os.ReadFile(path) //nolint:gosec // G304: a file of the test's own temp directory
	if err != nil {
		b.t.Fatal(err)
	}
	return string(body)
}

func newLaneBox(t *testing.T) laneBox {
	t.Helper()
	for _, tool := range []string{"bash", "git", "tar", "sha256sum", "realpath", "python3", "ss", "awk", "sed", "find", "xargs", "sort"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("lane workspace pin: %s is not on PATH (%v)", tool, err)
		}
	}
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Fatal(err)
	}
	b := laneBox{seedBox: seedBox{t: t, bash: bash, dir: t.TempDir()}}
	b.shared = b.path("shared", "node_modules")
	b.install(filepath.Join("shared", "node_modules"))
	b.write(filepath.Join("bin", "workz"), fakeWorkz, 0o755)
	b.write(filepath.Join("bin", "paseo"), fakePaseo, 0o755)
	b.write(filepath.Join("bin", "pnpm"), fakePnpm, 0o755)
	b.write(filepath.Join("bin", "gh"), fakeGH, 0o755)
	b.write(filepath.Join("elsewhere", "filler"), "", 0o600)
	b.write(filepath.Join("tmp", "filler"), "", 0o600)
	b.write(filepath.Join("home", "filler"), "", 0o600)

	// the world's snapshot, made by the world's own box (its stand-ins)
	b.world = newWorldBox(t)
	b.world.made()

	// the repository: the main checkout, two commits, origin/main at the tip;
	// the world's inputs as the world's box writes them, so its snapshot
	// applies here (the key is their hash and the serve recipe's text)
	b.repo = b.path("testorama")
	for _, name := range laneTreeFiles {
		body, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(name)))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		b.put(filepath.Join(b.repo, filepath.FromSlash(name)), string(body), 0o600)
	}
	b.put(filepath.Join(b.repo, "justfile"), worldJustfile, 0o600)
	b.put(filepath.Join(b.repo, "web", "package.json"), "{\n}\n", 0o600)
	for _, in := range worldInputs {
		b.put(filepath.Join(b.repo, filepath.FromSlash(in)), "one\n", 0o600)
	}
	b.paseoRoot = b.path("paseo", "3f9a1c")
	for _, args := range [][]string{
		{"init", "-q", "-b", "main"},
		{"config", "user.name", "Test Bot"},
		{"config", "user.email", "bot@example.test"},
		{"config", "commit.gpgsign", "false"},
		{"add", "-A"},
		{"commit", "-q", "-m", "the tree"},
	} {
		laneBoxGit(t, b.repo, args...)
	}
	b.put(filepath.Join(b.repo, "FILLER"), "the second commit\n", 0o600)
	laneBoxGit(t, b.repo, "add", "-A")
	laneBoxGit(t, b.repo, "commit", "-q", "-m", "the tip")
	b.base = strings.TrimSpace(b.git(t, b.repo, "rev-parse", "HEAD"))
	laneBoxGit(t, b.repo, "update-ref", "refs/remotes/origin/main", b.base)

	// the type seed, made in a lander worktree of the lanes' layout: its key
	// is the relative path from web/ to the install, the same from every
	// worktree under one hash directory
	lander := filepath.Join(b.paseoRoot, "lander")
	laneBoxGit(t, b.repo, "worktree", "add", "-q", "-b", "lander", lander, "main")
	if err := os.Symlink(b.shared, filepath.Join(lander, "web", "node_modules")); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(b.bash, filepath.Join(lander, "scripts", "web-types-seed.sh"), "make") //nolint:gosec // G204: the repository's own seed script in the test's own tree
	cmd.Env = append(b.env(), "FAKE_PNPM_LOG="+b.path("lander-pnpm.log"))
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("the lander's type seed: %v\n%s", err, out)
	}
	if got := b.archivesIn("seeds-types"); len(got) != 1 {
		t.Fatalf("the lander wrote %d type seed(s), want one: %v", len(got), got)
	}
	return b
}

func (b laneBox) archivesIn(dir string) []string {
	b.t.Helper()
	m, err := filepath.Glob(b.path(dir, "seed-*.tar"))
	if err != nil {
		b.t.Fatal(err)
	}
	return m
}

func (b laneBox) git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...) //nolint:gosec // G204: git on the test's own temp repository
	cmd.Env = append(withoutEnv(os.Environ(), "GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE"), "GIT_OPTIONAL_LOCKS=0")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}

// archive is Paseo's own step, through the stand-in: the worktree goes.
func (b laneBox) archive(t *testing.T, id string) {
	t.Helper()
	cmd := exec.Command(b.path("bin", "paseo"), "workspace", "archive", id) //nolint:gosec // G204: the test's own stand-in on a fixed argv
	cmd.Dir = b.repo
	cmd.Env = b.env()
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("archive %s: %v\n%s", id, err, out)
	}
}

// env is the environment of every run: the stand-ins first on PATH, a home
// and a TMPDIR of the box's own (workz's registry follows HOME), the shared
// install by variable, the two seeds' private directories, the compile slot
// off, the stand-in's blocks from the band's last block (cellsBlock: never
// the first, a live lane's), and nothing of the lane's own shell that could
// steer a port.
func (b laneBox) env(extra ...string) []string {
	env := withoutEnv(os.Environ(), "JOURNEY_PORT", "JOURNEY_DIR", "JOURNEY_SHARD_PORT", "XDG_CONFIG_HOME",
		"TESTORAMA_SHARED_WEB_MODULES", "TESTORAMA_WEB_TYPES_SEED_DIR", "TESTORAMA_JOURNEY_WORLD_SEED_DIR",
		"TESTORAMA_JOURNEY_WORLD_MAX_AGE_HOURS", "TESTORAMA_COMPILE_SLOTS", "TESTORAMA_COMPILE_SLOT_DIR",
		"FAKE_PASEO_RC", "FAKE_PASEO_BRANCH_SUFFIX", "FAKE_PASEO_HEAD", "FAKE_WORKZ_BLOCK", "FAKE_WORKZ_BASE",
		"FAKE_WORKZ_SYNC_RC", "FAKE_WORKZ_DONE_KEEPS", "TESTORAMA_BASE_SEED_DIR",
		"FAKE_GH_PRS", "FAKE_GH_RC", "FAKE_CLOCK", "FAKE_PASEO_SECONDS", "FAKE_WORKZ_SECONDS")
	return append(append(env,
		"PATH="+b.path("bin")+string(os.PathListSeparator)+os.Getenv("PATH"),
		"HOME="+b.path("home"),
		"TMPDIR="+b.path("tmp"),
		"TESTORAMA_SHARED_WEB_MODULES="+b.shared,
		"TESTORAMA_WEB_TYPES_SEED_DIR="+b.path("seeds-types"),
		"TESTORAMA_BASE_SEED_DIR="+b.path("seeds-base"),
		"TESTORAMA_JOURNEY_WORLD_SEED_DIR="+b.world.path("seeds"),
		"TESTORAMA_JOURNEY_WORLD_MAX_AGE_HOURS=24",
		"TESTORAMA_COMPILE_SLOTS=0",
		"FAKE_LOG="+b.path("tools.log"),
		"FAKE_PASEO_STATE="+filepath.Join(b.paseoRoot, "state.json"),
		"FAKE_PASEO_ROOT="+b.paseoRoot,
		"FAKE_BOX="+b.dir,
		"FAKE_PNPM_LOG="+b.path("pnpm.log"),
		"FAKE_CACHE=seeded",
		"FAKE_WORKZ_BASE="+strconv.Itoa(cellsBlock)),
		extra...)
}

// run runs the main checkout's copy of the command from a directory that is
// no repository.
func (b laneBox) run(env []string, args ...string) (string, string, error) {
	b.t.Helper()
	cmd := exec.Command(b.bash, append([]string{filepath.Join(b.repo, "scripts", "lane-workspace.sh")}, args...)...) //nolint:gosec // G204: the repository's own script in the test's own tree, a fixed argv
	cmd.Dir = b.path("elsewhere")
	cmd.Env = env
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	return stdout.String(), stderr.String(), err
}

// ws is where the stand-in paseo puts the workspace of a change.
func (b laneBox) ws(change string) string { return filepath.Join(b.paseoRoot, change) }

// lines is what a stand-in was called with (nothing before its first call).
func (b laneBox) lines(tool string) []string {
	body, err := os.ReadFile(b.path("tools.log"))
	if err != nil {
		return nil
	}
	var out []string
	for _, line := range strings.Split(string(body), "\n") {
		if strings.HasPrefix(line, tool+" ") {
			out = append(out, line)
		}
	}
	return out
}

// The cells' block: the lane band's LAST, 9120 to 9129 (FAKE_WORKZ_BASE in
// laneBox.env, so the stand-in's blocks and the cells' own listeners sit
// there), never its first, 8960 to 8969, which the real allocator hands to
// the first real workspace, whose journey server sits on 8960 and whose
// shards on 8961 upward: a listener of a cell's own there is named for a
// lane's server, and a lane's shard fails to bind over it. No live lane
// holds the last block while fewer than seventeen are in flight (A14: four),
// and the design's R4 chose the band to be clear of every fixed port of the
// repository.
const (
	cellsBlock    = 9120
	cellsBlockEnd = 9129
)

func (b laneBox) record(t *testing.T, ws string) laneRecord {
	t.Helper()
	var r laneRecord
	body, err := os.ReadFile(filepath.Join(ws, "_work", "lane.json")) //nolint:gosec // G304: a file of the test's own temp directory
	if err != nil {
		t.Fatalf("_work/lane.json: %v", err)
	}
	if err := json.Unmarshal(body, &r); err != nil {
		t.Fatalf("_work/lane.json: %v\n%s", err, body)
	}
	return r
}

// paseoState is the stand-in's list of workspaces.
func (b laneBox) paseoState(t *testing.T) []map[string]any {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(b.paseoRoot, "state.json"))
	if err != nil {
		t.Fatalf("the stand-in's state: %v", err)
	}
	var list []map[string]any
	if err := json.Unmarshal(body, &list); err != nil {
		t.Fatalf("the stand-in's state: %v\n%s", err, body)
	}
	return list
}

// allocations is workz's private registry of the box.
func (b laneBox) allocations(t *testing.T) map[string]map[string]any {
	t.Helper()
	body, err := os.ReadFile(b.path("home", ".config", "workz", "ports.json"))
	if err != nil {
		t.Fatalf("the registry: %v", err)
	}
	var reg struct {
		Allocations map[string]map[string]any `json:"allocations"`
	}
	if err := json.Unmarshal(body, &reg); err != nil {
		t.Fatalf("the registry: %v\n%s", err, body)
	}
	return reg.Allocations
}

// entryJSON is one registry entry as workz writes it.
func entryJSON(port int, branch, path string) string {
	return fmt.Sprintf(`{"port": %d, "port_count": 10, "branch": %q, "db_name": "add_x", "compose_project": "add_x", "worktree_path": %q, "allocated_at": "2026-12-30T18:00:00Z"}`,
		port, branch, path)
}

// writeRegistry writes the registry as the given entries, in order.
func (b laneBox) writeRegistry(entries ...[2]string) {
	b.t.Helper()
	var sb strings.Builder
	sb.WriteString("{\"allocations\": {\n")
	for i, e := range entries {
		sb.WriteString("  " + strconv.Quote(e[0]) + ": " + e[1])
		if i < len(entries)-1 {
			sb.WriteString(",")
		}
		sb.WriteString("\n")
	}
	sb.WriteString("}}\n")
	b.write(filepath.Join("home", ".config", "workz", "ports.json"), sb.String(), 0o600)
}

// fileState is what "the same file" means: its inode, its time and its
// bytes (a link: its inode and its target).
type fileState struct {
	Ino     uint64
	ModTime time.Time
	Sum     string
}

func statFile(t *testing.T, path string) fileState {
	t.Helper()
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	sum := ""
	if info.Mode()&os.ModeSymlink != 0 {
		sum, err = os.Readlink(path)
	} else {
		var body []byte
		body, err = os.ReadFile(path) //nolint:gosec // G304: a file of the test's own temp directory
		sum = fmt.Sprintf("%x", body)
	}
	if err != nil {
		t.Fatal(err)
	}
	return fileState{Ino: info.Sys().(*syscall.Stat_t).Ino, ModTime: info.ModTime(), Sum: sum}
}

const laneListenerCode = `import errno, socket, sys, time
s = socket.socket()
try:
    s.bind(("127.0.0.1", int(sys.argv[1])))
except OSError as e:
    print("taken" if e.errno == errno.EADDRINUSE else "error %d" % e.errno, flush=True)
    sys.exit(3)
s.listen(8)
print("ready", flush=True)
time.sleep(600)
`

// laneListener is a listener of the cell's own on 127.0.0.1:<port>, a port
// of the cells' block: a python3 process in its own process group, its cwd
// the box's directory (so a fake reap kills only what sits under the box),
// ended by the test's cleanup.
type laneListener struct {
	t    *testing.T
	pid  int
	done chan struct{}
	port int
}

// listenerOutput is the listener's stdout and stderr, one pipe (exec waits
// for its copy before Wait returns, so the word is never lost to a close):
// every line is kept for a failure's message, and the first is told on
// word, the listener's OWN word: `ready`, or `taken` for a port another's.
type listenerOutput struct {
	mu      sync.Mutex
	all     bytes.Buffer
	partial []byte
	told    bool
	word    chan string
}

func (o *listenerOutput) Write(p []byte) (int, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.all.WriteString(string(p))
	if o.told {
		return len(p), nil
	}
	o.partial = append(o.partial, p...)
	if i := bytes.IndexByte(o.partial, '\n'); i >= 0 {
		o.told = true
		o.word <- strings.TrimSpace(string(o.partial[:i]))
		o.partial = nil
	}
	return len(p), nil
}

func (o *listenerOutput) String() string {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.all.String()
}

// listen starts a listener of the cell's own in the cells' block, taking
// the block's ports in turn, the first to the last, until the listener's
// OWN `ready` line says ITS socket holds one: never a dial, which any
// holder answers, a live lane's server as readily as the cell's listener.
// A port another's holds is passed over; the cell is skipped, each port of
// the block named with its holder, only when every one is another's.
func (b laneBox) listen() *laneListener {
	t := b.t
	t.Helper()
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skipf("listener: python3 is not on PATH (%v)", err)
	}
	for port := cellsBlock; port <= cellsBlockEnd; port++ {
		if l := b.listenOn(python, port); l != nil {
			t.Logf("listener: the cell's own holds %s, in the block %d-%d", l.named(), cellsBlock, cellsBlockEnd)
			return l
		}
	}
	t.Skipf("listener: every port of the cells' block %d-%d is another's: %s",
		cellsBlock, cellsBlockEnd, strings.Join(blockHolders(), ", "))
	return nil
}

// listenOn starts the listener on one port of the block and waits for its
// word, the first line it writes: `ready`, its own socket holding the port,
// and the listener is returned; `taken`, the port another's, and nil.
// Anything else, an end or a silence, fails the cell with the process's
// lines. THE NAMED MUTANT: the word not read, and a dial taken for the
// proof instead (TestLaneWorkspaceProvisionFailureIsNamed's third leg).
func (b laneBox) listenOn(python string, port int) *laneListener {
	t := b.t
	t.Helper()
	cmd := exec.Command(python, "-c", laneListenerCode, strconv.Itoa(port)) //nolint:gosec // G204: the cell's own stand-in listener, a fixed program and a port of the block
	cmd.Dir = b.dir
	cmd.Env = b.env()
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	out := &listenerOutput{word: make(chan string, 1)}
	cmd.Stdout, cmd.Stderr = out, out
	l := &laneListener{t: t, done: make(chan struct{}), port: port}
	if err := cmd.Start(); err != nil {
		t.Fatalf("listener on %d: %v", port, err)
	}
	l.pid = cmd.Process.Pid // Setpgid: the child leads its group; its pgid is its pid
	go func() { _ = cmd.Wait(); close(l.done) }()
	t.Cleanup(func() {
		if l.ended() {
			return
		}
		if err := syscall.Kill(-l.pid, syscall.SIGKILL); err != nil && err != syscall.ESRCH {
			t.Logf("listener on %d: cleanup: killing group %d: %v", port, l.pid, err)
		}
		for range 100 {
			if l.ended() {
				return
			}
			time.Sleep(20 * time.Millisecond)
		}
		t.Errorf("listener on %d: its group %d was not reaped", port, l.pid)
	})
	select {
	case w := <-out.word:
		switch w {
		case "ready":
			return l
		case "taken":
			<-l.done
			return nil
		default:
			<-l.done
			t.Fatalf("listener on %d said %q, not ready or taken:\n%s", port, w, out)
		}
	case <-l.done:
		t.Fatalf("listener on %d ended before its word:\n%s", port, out)
	case <-time.After(10 * time.Second):
		t.Fatalf("listener on %d said nothing for ten seconds:\n%s", port, out)
	}
	return nil
}

var holderPID = regexp.MustCompile(`\bpid=(\d+)`)

// blockHolders names each port of the cells' block a listener holds and
// who holds it, `port (pid N)` or `port (another user's)`, for the skips
// alone: one read of ss -Htlnp, whose -p walks every process's sockets (a
// quarter of a second a call on this box).
func blockHolders() []string {
	out, err := exec.Command("ss", "-Htlnp").Output()
	if err != nil {
		return []string{fmt.Sprintf("ss -Htlnp: %v", err)}
	}
	var names []string
	for _, line := range strings.Split(string(out), "\n") {
		f := strings.Fields(line)
		if len(f) < 4 || f[0] != "LISTEN" {
			continue
		}
		port, err := strconv.Atoi(f[3][strings.LastIndexByte(f[3], ':')+1:])
		if err != nil || port < cellsBlock || port > cellsBlockEnd {
			continue
		}
		who := "another user's"
		if m := holderPID.FindStringSubmatch(line); m != nil {
			who = "pid " + m[1]
		}
		names = append(names, fmt.Sprintf("%d (%s)", port, who))
	}
	return names
}

func (l *laneListener) ended() bool {
	select {
	case <-l.done:
		return true
	default:
		return false
	}
}

// alive: its process stands and its port answers.
func (l *laneListener) alive(why string) {
	l.t.Helper()
	if l.ended() {
		l.t.Errorf("%s: the listener on %d was killed", why, l.port)
		return
	}
	if err := syscall.Kill(l.pid, 0); err != nil {
		l.t.Errorf("%s: the listener on %d (pid %d): %v", why, l.port, l.pid, err)
	}
	c, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(l.port)), 2*time.Second)
	if err != nil {
		l.t.Errorf("%s: the listener on %d answers no more: %v", why, l.port, err)
		return
	}
	_ = c.Close()
}

// named is the listener as the command's note names it: `<port> (pid <pid>)`.
func (l *laneListener) named() string { return fmt.Sprintf("%d (pid %d)", l.port, l.pid) }

// wantStatus pins a run's outcome.
func (b laneBox) wantStatus(why string, err error, ok bool) {
	b.t.Helper()
	if (err == nil) != ok {
		b.t.Errorf("%s: %v; want ok %v", why, err, ok)
	}
}

func linesWith(text, part string) []string {
	var out []string
	for _, line := range strings.Split(text, "\n") {
		if strings.Contains(line, part) {
			out = append(out, line)
		}
	}
	return out
}

// TestLaneWorkspaceNewProvisions: `new` asks Paseo, reads the workspace
// back, provisions it and prints one line naming the workspace id, the path,
// the block and the base's commit; the workspace's tree is clean, its link
// resolves to the shared install, the record names everything, a listener
// in the block is named in one line and lives; a create that answers
// another branch or another commit ends non-zero, names the workspace and
// its cure, and provisions nothing. THE NAMED MUTANTS: a --isolated dropped;
// an --no-install dropped; the link elsewhere; a field missing; a file not
// ignored; the commit not named; the listener not named; the read-back
// dropped.
func TestLaneWorkspaceNewProvisions(t *testing.T) {
	t.Parallel()
	b := newLaneBox(t)
	held := b.listen()
	stdout, stderr, err := b.run(b.env(), "new", "add-x")
	if err != nil {
		t.Fatalf("new add-x: %v\nstdout:\n%sstderr:\n%s", err, stdout, stderr)
	}
	ws := b.ws("add-x")
	entries := b.paseoState(t)
	if len(entries) != 1 {
		t.Fatalf("the stand-in holds %d workspace(s), want one", len(entries))
	}
	id, _ := entries[0]["workspaceId"].(string)
	if lines := strings.Split(strings.TrimSpace(stdout), "\n"); len(lines) != 1 {
		t.Errorf("new printed %d line(s) on stdout, want one:\n%s", len(lines), stdout)
	} else {
		for _, want := range []string{id, ws, "9120-9129", b.base[:12]} {
			if !strings.Contains(lines[0], want) {
				t.Errorf("the line lacks %q:\n%s", want, lines[0])
			}
		}
	}
	// the create's argv, then the id read by path; the sync's
	if got := b.lines("paseo"); len(got) != 2 ||
		!strings.HasPrefix(got[0], "paseo workspace create --json --isolation worktree --mode branch-off --new-branch add-x --base origin/main --worktree-slug add-x") ||
		got[1] != "paseo workspace ls --json --background" {
		t.Errorf("paseo was called as %q", got)
	}
	syncs := b.lines("workz")
	if len(syncs) != 1 || syncs[0] != "workz sync --isolated --no-install --json "+ws {
		t.Errorf("workz was called as %q, want one sync of the workspace with --isolated, --no-install and --json", syncs)
	}
	// the read-back: the branch and the commit
	if got := b.git(t, ws, "symbolic-ref", "--short", "HEAD"); strings.TrimSpace(got) != "add-x" {
		t.Errorf("the workspace is on %q", got)
	}
	if got := strings.TrimSpace(b.git(t, ws, "rev-parse", "HEAD")); got != b.base {
		t.Errorf("the workspace is at %s, want the base %s", got, b.base)
	}
	// the link resolves to the shared install; the block is in .env.local
	target, err := os.Readlink(filepath.Join(ws, "web", "node_modules"))
	if err != nil {
		t.Fatalf("the link: %v", err)
	}
	resolved, err := filepath.EvalSymlinks(filepath.Join(ws, "web", "node_modules"))
	if err != nil || resolved != b.shared {
		t.Errorf("the link reads %q and resolves to %q (%v), want the shared install %q", target, resolved, err, b.shared)
	}
	envLocal := b.get(filepath.Join(ws, ".env.local"))
	for _, want := range []string{"PORT=9120\n", "PORT_END=9129\n"} {
		if !strings.Contains(envLocal, want) {
			t.Errorf(".env.local lacks %q:\n%s", want, envLocal)
		}
	}
	// the record names everything
	r := b.record(t, ws)
	if r.Change != "add-x" || r.WorkspaceID != id || r.Path != ws || r.Port != 9120 || r.PortEnd != 9129 ||
		r.SharedWebModules != b.shared || !strings.HasSuffix(r.ProvisionedAt, "Z") {
		t.Errorf("the record reads %+v", r)
	}
	// the tree is clean, and the seeds and the record are there
	if got := b.git(t, ws, "status", "--short"); strings.TrimSpace(got) != "" {
		t.Errorf("git status --short in the workspace:\n%s", got)
	}
	for _, name := range []string{filepath.Join(ws, ".journey", "testorama.db"), filepath.Join(ws, "web", "tsconfig.app.tsbuildinfo"), filepath.Join(ws, "_work", "logs")} {
		if _, err := os.Stat(name); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	// a listener in the block: one line names it, with its pid, and it lives
	if got := linesWith(stderr, held.named()); len(got) != 1 {
		t.Errorf("the listener on %d (pid %d) is named in %d line(s), want one line naming it with its pid:\n%s", held.port, held.pid, len(got), stderr)
	}
	held.alive("after new")

	// a create that answers <change>-1: refused, named, unprovisioned
	other := newLaneBox(t)
	stdout, stderr, err = other.run(other.env("FAKE_PASEO_BRANCH_SUFFIX=-1"), "new", "add-x")
	other.wantStatus("a create that answered add-x-1", err, false)
	if stdout != "" {
		t.Errorf("a refused new printed on stdout: %q", stdout)
	}
	for _, want := range []string{"add-x-1", "paseo workspace archive", "git branch -D add-x-1"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("the refusal lacks %q:\n%s", want, stderr)
		}
	}
	if got := other.lines("workz"); len(got) != 0 {
		t.Errorf("a refused new ran %q", got)
	}
	for _, name := range []string{".env.local", "_work", "web/node_modules"} {
		if _, err := os.Stat(filepath.Join(other.ws("add-x-1"), name)); err == nil {
			t.Errorf("the refused workspace holds %s", name)
		}
	}

	// a create at another commit: refused the same way
	other2 := newLaneBox(t)
	stdout, stderr, err = other2.run(other2.env("FAKE_PASEO_HEAD=HEAD~1"), "new", "add-x")
	other2.wantStatus("a create at another commit", err, false)
	if stdout != "" || !strings.Contains(stderr, "paseo workspace archive") || len(other2.lines("workz")) != 0 {
		t.Errorf("a create at another commit: stdout %q, workz %v, stderr:\n%s", stdout, other2.lines("workz"), stderr)
	}
	if _, err := os.Stat(filepath.Join(other2.ws("add-x"), ".env.local")); err == nil {
		t.Error("the workspace at another commit was provisioned")
	}
}

// TestLaneWorkspaceNewRefusesFirst: the checks come before the create: with
// no shared install, no `.workz.toml` at the main checkout (or one without
// `[isolation]`), no workz or no paseo, a local branch or a worktree of the
// name, nothing is made, the cure is named and the Paseo CLI was not called;
// a Paseo CLI that fails ends non-zero with its line and runs no step of the
// provisioning. THE NAMED MUTANTS: a check moved after the create (the fake
// paseo was called); the branch check dropped; the create's exit code
// swallowed.
func TestLaneWorkspaceNewRefusesFirst(t *testing.T) {
	t.Parallel()
	nothingMade := func(b laneBox, why, branchBefore string) {
		b.t.Helper()
		if got := b.lines("paseo"); len(got) != 0 {
			b.t.Errorf("%s: the Paseo CLI was called (%q)", why, got)
		}
		if got := b.lines("workz"); len(got) != 0 {
			b.t.Errorf("%s: workz was called (%q)", why, got)
		}
		if _, err := os.Stat(b.ws("add-x")); err == nil {
			b.t.Errorf("%s: a workspace was made at %s", why, b.ws("add-x"))
		}
		branchNow := ""
		if out, err := exec.Command("git", "-C", b.repo, "rev-parse", "--verify", "--quiet", "refs/heads/add-x").CombinedOutput(); err == nil { //nolint:gosec // G204: git on the test's own temp repository
			branchNow = strings.TrimSpace(string(out))
		}
		if branchNow != branchBefore {
			b.t.Errorf("%s: the branch add-x reads %q, want %q", why, branchNow, branchBefore)
		}
		if entries, err := os.ReadDir(b.paseoRoot); err != nil || len(entries) != 1 {
			b.t.Errorf("%s: the paseo root holds %d entries, want the lander alone (%v)", why, len(entries), err)
		}
	}
	refusedWithBranch := func(b laneBox, env []string, branchBefore, cure, why string) string {
		b.t.Helper()
		stdout, stderr, err := b.run(env, "new", "add-x")
		b.wantStatus(why, err, false)
		if stdout != "" {
			b.t.Errorf("%s: a refusal printed on stdout: %q", why, stdout)
		}
		if !strings.Contains(stderr, cure) {
			b.t.Errorf("%s: the refusal lacks %q:\n%s", why, cure, stderr)
		}
		nothingMade(b, why, branchBefore)
		return stderr
	}
	refused := func(b laneBox, env []string, cure, why string) string {
		b.t.Helper()
		return refusedWithBranch(b, env, "", cure, why)
	}

	// no .workz.toml at the main checkout: the fast-forward cures it
	b := newLaneBox(t)
	if err := os.Remove(filepath.Join(b.repo, ".workz.toml")); err != nil {
		t.Fatal(err)
	}
	refused(b, b.env(), "fast-forward", "no .workz.toml at the main checkout")

	// a .workz.toml without [isolation]
	b2 := newLaneBox(t)
	b2.put(filepath.Join(b2.repo, ".workz.toml"), "[sync]\nnode_modules = \"link\"\n", 0o600)
	refused(b2, b2.env(), "fast-forward", "a .workz.toml without [isolation]")

	// no shared install: the variable names one that holds no type check, and
	// no worktree holds a real install (the lander's is a link)
	b3 := newLaneBox(t)
	b3.write(filepath.Join("shared", "node_modules", "typescript", "package.json"), "{\n}\n", 0o600)
	refused(b3, b3.env(), "TESTORAMA_SHARED_WEB_MODULES", "a shared install without a type check")
	b4 := newLaneBox(t)
	refused(b4, withoutEnv(b4.env(), "TESTORAMA_SHARED_WEB_MODULES"), "TESTORAMA_SHARED_WEB_MODULES", "no shared install anywhere")

	// no workz, no paseo: a PATH of a stand-ins' directory without it and the
	// system tools by symlink (the real workz and paseo stay unreachable)
	narrow := func(b laneBox, without string) []string {
		t.Helper()
		sysbin := t.TempDir()
		for _, tool := range []string{"bash", "git", "python3", "ss", "realpath", "dirname", "basename", "sed", "tr", "cut", "head", "date", "mkdir", "ln", "rm", "mv", "cp", "cat", "grep", "awk"} {
			path, err := exec.LookPath(tool)
			if err != nil {
				t.Skipf("the narrowed PATH needs %s (%v)", tool, err)
			}
			if err := os.Symlink(path, filepath.Join(sysbin, tool)); err != nil {
				t.Fatal(err)
			}
		}
		bin := b.path("bin-without-" + without)
		b.put(filepath.Join(bin, "workz"), fakeWorkz, 0o755)
		b.put(filepath.Join(bin, "paseo"), fakePaseo, 0o755)
		b.put(filepath.Join(bin, "pnpm"), fakePnpm, 0o755)
		if err := os.Remove(filepath.Join(bin, without)); err != nil {
			t.Fatal(err)
		}
		return append(withoutEnv(b.env(), "PATH"), "PATH="+bin+string(os.PathListSeparator)+sysbin)
	}
	b5 := newLaneBox(t)
	refused(b5, narrow(b5, "workz"), "workz", "no workz on PATH")
	b6 := newLaneBox(t)
	refused(b6, narrow(b6, "paseo"), "paseo", "no paseo on PATH")

	// a local branch of the name: both cures, and the branch untouched
	b7 := newLaneBox(t)
	laneBoxGit(t, b7.repo, "branch", "add-x", "main")
	tip := strings.TrimSpace(b7.git(t, b7.repo, "rev-parse", "add-x"))
	stderr := refusedWithBranch(b7, b7.env(), tip, "just lane-provision", "a local branch add-x")
	for _, want := range []string{"branch add-x", "git branch -D add-x"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("a local branch add-x: the refusal lacks %q:\n%s", want, stderr)
		}
	}

	// a worktree of that name, on no branch of that name
	b8 := newLaneBox(t)
	laneBoxGit(t, b8.repo, "worktree", "add", "-q", "--detach", b8.path("elsewhere", "add-x"), "main")
	stderr = refused(b8, b8.env(), "just lane-provision", "a worktree named add-x")
	if !strings.Contains(stderr, b8.path("elsewhere", "add-x")) {
		t.Errorf("a worktree named add-x: the refusal does not name it:\n%s", stderr)
	}

	// the Paseo CLI fails at the create: its line, non-zero, and no step of
	// the provisioning (the worktree the stand-in made before failing stands
	// bare: no block, no link, no record)
	b9 := newLaneBox(t)
	stdout, stderr, err := b9.run(b9.env("FAKE_PASEO_RC=1"), "new", "add-x")
	b9.wantStatus("a Paseo CLI that fails at the create", err, false)
	if stdout != "" || !strings.Contains(stderr, "fake paseo: workspace create failed") {
		t.Errorf("a Paseo CLI that fails: stdout %q, stderr:\n%s", stdout, stderr)
	}
	if got := b9.lines("workz"); len(got) != 0 {
		t.Errorf("a failed create ran %q", got)
	}
	for _, name := range []string{".env.local", "_work", "web/node_modules"} {
		if _, err := os.Stat(filepath.Join(b9.ws("add-x"), name)); err == nil {
			t.Errorf("a failed create left %s in the workspace", name)
		}
	}
}

// TestLaneWorkspaceProvisionFailureIsNamed: a step of the provisioning that
// fails after the create ends non-zero, names the step, the workspace id,
// its path and `just lane-provision <path>`, prints no success line and
// leaves the workspace as it is; a block that ends above 9129 fails the same
// way and names `just lane-release`; a listener of the cell's own is named
// on the port ITS process holds, never the one the cell itself holds.
// THE NAMED MUTANTS: the exit code swallowed; the ceiling dropped; the
// listener not named; the listener proved by a dial.
func TestLaneWorkspaceProvisionFailureIsNamed(t *testing.T) {
	// the third leg's own port: the block's FIRST, held by the cell itself (a
	// Go listener, closed by the cleanup) BEFORE t.Parallel: the serial
	// phase runs before any parallel cell's body, and go test runs the
	// parallel cells four at a time under the devtool (GOMAXPROCS=4), so a
	// port bound after t.Parallel is a lottery against the other cells'
	// listeners, whose walk starts at the block's first port
	cell, cellErr := net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(cellsBlock)))
	heldBy := ""
	if cellErr != nil {
		heldBy = strings.Join(blockHolders(), ", ")
	} else {
		t.Cleanup(func() { _ = cell.Close() })
	}
	t.Parallel()

	// workz refuses at the sync
	b := newLaneBox(t)
	stdout, stderr, err := b.run(b.env("FAKE_WORKZ_SYNC_RC=3"), "new", "add-x")
	b.wantStatus("a sync that refuses", err, false)
	if stdout != "" {
		t.Errorf("a failed provisioning printed a success line: %q", stdout)
	}
	entries := b.paseoState(t)
	id, _ := entries[0]["workspaceId"].(string)
	ws := b.ws("add-x")
	for _, want := range []string{"port block", id, ws, "just lane-provision " + ws, "fake workz: sync refuses"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("the failure lacks %q:\n%s", want, stderr)
		}
	}
	if len(entries) != 1 {
		t.Errorf("the stand-in holds %d workspace(s)", len(entries))
	}
	if _, err := os.Stat(filepath.Join(ws, ".git")); err != nil {
		t.Errorf("the workspace Paseo made was removed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(ws, "_work")); err == nil {
		t.Error("a failed provisioning wrote a record")
	}
	// the workspace is left as it is: the block the stand-in wrote before
	// refusing stands, its entry in the registry with it
	if got := b.get(filepath.Join(ws, ".env.local")); !strings.Contains(got, "PORT=9120\n") {
		t.Errorf(".env.local holds %q, want the block workz wrote before it refused", got)
	}
	if _, ok := b.allocations(t)["testorama/add_x"]; !ok {
		t.Errorf("the registry holds %v, want the refused block's entry", b.allocations(t))
	}
	if got := b.lines("workz"); len(got) != 1 {
		t.Errorf("workz was called %d time(s), want the one sync", len(got))
	}

	// a block above the ceiling
	b2 := newLaneBox(t)
	stdout, stderr, err = b2.run(b2.env("FAKE_WORKZ_BLOCK=9130"), "new", "add-x")
	b2.wantStatus("a block that ends above 9129", err, false)
	if stdout != "" {
		t.Errorf("a block above the ceiling printed a success line: %q", stdout)
	}
	for _, want := range []string{"9130", "9129", "just lane-release add-x"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("the refusal lacks %q:\n%s", want, stderr)
		}
	}
	if _, err := os.Stat(filepath.Join(b2.ws("add-x"), "_work", "lane.json")); err == nil {
		t.Error("a refused block was recorded")
	}
	// the workspace is left as it is: its block in .env.local, its entry in
	// the registry (lane-release frees it)
	if got := b2.get(filepath.Join(b2.ws("add-x"), ".env.local")); !strings.Contains(got, "PORT=9130\n") {
		t.Errorf(".env.local holds %q, want the block workz wrote", got)
	}
	if _, ok := b2.allocations(t)["testorama/add_x"]; !ok {
		t.Errorf("the registry holds %v, want the refused block's entry", b2.allocations(t))
	}

	// a listener of the cell's own in the block, at a provisioning by hand.
	// The cell holds the block's FIRST port itself (the Go listener bound
	// above, the test's own pid), so listen answers on the block's next free
	// port, and the note names that port with the python's pid and the
	// cell's with the test's, never the other way round. THE NAMED MUTANT, a
	// dial for the proof: the Go listener answers it, and a python that died
	// on its bind is taken for the holder of the cell's own port.
	if cellErr != nil {
		t.Skipf("the third leg: the block's first port %d was another's when the cell began (%v): %s", cellsBlock, cellErr, heldBy)
	}
	b3 := newLaneBox(t)
	held := b3.listen()
	if held.port == cellsBlock {
		t.Fatalf("the listener answered on %d, the block's first port, which the cell itself holds (its Go listener): want the block's next free port. A dial is answered by any holder: the listener is proved by its own ready line", held.port)
	}
	if _, _, err := b3.run(b3.env(), "new", "add-x"); err != nil {
		t.Fatal(err)
	}
	ws3 := b3.ws("add-x")
	stdout, stderr, err = b3.run(b3.env(), "provision", ws3)
	b3.wantStatus("provision by hand", err, true)
	own := fmt.Sprintf("%d (pid %d)", cellsBlock, os.Getpid())
	note := linesWith(stderr, held.named())
	if len(note) != 1 || !strings.Contains(note[0], own) {
		t.Errorf("the listener on %d (pid %d) is named in %d line(s), want one line naming it with its pid and the cell's own %s:\n%s",
			held.port, held.pid, len(note), own, stderr)
	} else {
		t.Logf("provision by hand: the note reads %s", strings.TrimSpace(note[0]))
	}
	if strings.Contains(stderr, fmt.Sprintf("%d (pid %d)", cellsBlock, held.pid)) {
		t.Errorf("the cell's own port %d is named as the python's (pid %d):\n%s", cellsBlock, held.pid, stderr)
	}
	held.alive("after provision")
	if lines := strings.Split(strings.TrimSpace(stdout), "\n"); len(lines) != 1 || !strings.Contains(lines[0], "9120-9129") {
		t.Errorf("provision's line lacks the block, or is not one line: %q", stdout)
	}
}

// TestLaneWorkspaceProvisionIsIdempotent: provisioned twice, a workspace
// ends zero and says so, and the world's database, the caches, the link and
// the block are the same as before. THE NAMED MUTANTS: a replaced world or
// cache; a replaced link; a moved block.
func TestLaneWorkspaceProvisionIsIdempotent(t *testing.T) {
	t.Parallel()
	b := newLaneBox(t)
	if _, stderr, err := b.run(b.env(), "new", "add-x"); err != nil {
		t.Fatalf("new add-x: %v\n%s", err, stderr)
	}
	ws := b.ws("add-x")
	// the world's database and the caches must be the same FILES (time and
	// bytes); the block is rewritten by workz from the same entry, so its
	// file is compared by its bytes
	files := []string{filepath.Join(ws, ".journey", "testorama.db"), filepath.Join(ws, ".journey", "data", "p", "blob"),
		filepath.Join(ws, "web", "tsconfig.app.tsbuildinfo"), filepath.Join(ws, "web", "tsconfig.vitest.tsbuildinfo"),
		filepath.Join(ws, "web", "type-check.identity.tsbuildinfo")}
	before := map[string]fileState{}
	for _, f := range files {
		before[f] = statFile(t, f)
	}
	envLocal := b.get(filepath.Join(ws, ".env.local"))
	linkBefore := statFile(t, filepath.Join(ws, "web", "node_modules"))
	recordBefore := b.record(t, ws)

	stdout, stderr, err := b.run(b.env(), "provision", ws)
	b.wantStatus("provisioned twice", err, true)
	if lines := strings.Split(strings.TrimSpace(stdout), "\n"); err == nil && (len(lines) != 1 || !strings.Contains(lines[0], "add-x")) {
		t.Errorf("a second provision printed %q, want one line naming the change", stdout)
	}
	if !strings.Contains(stderr, "already holds a world") {
		t.Errorf("a second provision said nothing of the world that is there:\n%s", stderr)
	}
	for _, f := range files {
		if got := statFile(t, f); got != before[f] {
			t.Errorf("%s was replaced by the second provision: %+v, was %+v", f, got, before[f])
		}
	}
	if got := b.get(filepath.Join(ws, ".env.local")); got != envLocal {
		t.Errorf("the block moved: .env.local reads\n%s\nwas\n%s", got, envLocal)
	}
	if got := statFile(t, filepath.Join(ws, "web", "node_modules")); got != linkBefore {
		t.Errorf("the link was replaced by the second provision: ino %d, was ino %d", got.Ino, linkBefore.Ino)
	}
	recordAfter := b.record(t, ws)
	if recordAfter.Port != recordBefore.Port || recordAfter.PortEnd != recordBefore.PortEnd || recordAfter.WorkspaceID != recordBefore.WorkspaceID {
		t.Errorf("the record moved: %+v, was %+v", recordAfter, recordBefore)
	}
	// the block's two sources agree: the managed block and the record
	for want, got := range map[string]int{"PORT=": recordAfter.Port, "PORT_END=": recordAfter.PortEnd} {
		if !strings.Contains(envLocal, fmt.Sprintf("%s%d\n", want, got)) {
			t.Errorf("the record says %s%d, the managed block says otherwise:\n%s", want, got, envLocal)
		}
	}
	syncs := b.lines("workz")
	if len(syncs) != 2 || syncs[0] != syncs[1] {
		t.Errorf("workz sync ran as %q, want the same argv twice", syncs)
	}
	if n := len(b.allocations(t)); n != 1 {
		t.Errorf("the registry holds %d entries, want one", n)
	}
}

// TestLaneWorkspaceWorldStaleIsALine: a stale or missing snapshot is one
// line naming `just journey-world-seed make`, the command ends zero and the
// workspace holds no world; the rest is provisioned. THE NAMED MUTANTS: the
// stale refusal made a failure; a world half-copied.
func TestLaneWorkspaceWorldStaleIsALine(t *testing.T) {
	t.Parallel()
	check := func(b laneBox, env []string, want, why string) {
		t.Helper()
		stdout, stderr, err := b.run(env, "new", "add-x")
		b.wantStatus(why, err, true)
		if got := linesWith(stderr, "just journey-world-seed make"); len(got) != 1 || !strings.Contains(got[0], want) {
			b.t.Errorf("%s: %d line(s) name the cure, want one saying %q:\n%s", why, len(got), want, stderr)
		}
		ws := b.ws("add-x")
		for _, name := range []string{".journey", filepath.Join(".journey", "testorama.db"), filepath.Join(".journey", "data")} {
			if _, err := os.Stat(filepath.Join(ws, name)); err == nil {
				b.t.Errorf("%s: the workspace holds %s", why, name)
			}
		}
		if _, err := os.Stat(filepath.Join(ws, "_work", "lane.json")); err != nil {
			b.t.Errorf("%s: the rest was not provisioned: %v", why, err)
		}
		if lines := strings.Split(strings.TrimSpace(stdout), "\n"); len(lines) != 1 {
			b.t.Errorf("%s: stdout is %q, want one line", why, stdout)
		}
	}
	b := newLaneBox(t)
	check(b, b.env("TESTORAMA_JOURNEY_WORLD_MAX_AGE_HOURS=0"), "stale snapshot", "a stale snapshot")
	b2 := newLaneBox(t)
	b2.write(filepath.Join("no-snapshots", "filler"), "", 0o600)
	check(b2, b2.env("TESTORAMA_JOURNEY_WORLD_SEED_DIR="+b2.path("no-snapshots")), "no snapshot", "a missing snapshot")
}

// TestLaneWorkspaceReleaseNeverReaps: release reads the registry (this
// repository's entry, its branch the change's), refuses while the path
// exists or a worktree on disk has the change checked out, ends non-zero
// with no entry and calls nothing, runs `workz done` with --no-reap
// --no-compose-down --force only after the archive, verifies the entry gone
// (non-zero while it stands), deletes a merged branch and keeps and names
// another, leaves another repository's entries of the same branch standing,
// and a listener in the block is alive throughout. THE NAMED MUTANTS:
// --no-reap dropped; the existence check dropped; the registry not read;
// the path read from `git worktree list`; the repository's prefix dropped;
// the ancestor check dropped; the worktree check dropped.
func TestLaneWorkspaceReleaseNeverReaps(t *testing.T) {
	t.Parallel()
	refused := func(b laneBox, why, want string) string {
		b.t.Helper()
		stdout, stderr, err := b.run(b.env(), "release", "add-x")
		b.wantStatus(why, err, false)
		if stdout != "" {
			b.t.Errorf("%s: a refusal printed on stdout: %q", why, stdout)
		}
		if !strings.Contains(stderr, want) {
			b.t.Errorf("%s: the refusal lacks %q:\n%s", why, want, stderr)
		}
		if _, ok := b.allocations(b.t)["testorama/add_x"]; !ok {
			b.t.Errorf("%s: the registry entry did not stand", why)
		}
		if got := b.lines("workz"); len(got) != 1 {
			b.t.Errorf("%s: workz ran %q, want the provisioning's sync alone", why, got)
		}
		return stderr
	}
	made := func(b laneBox) string {
		b.t.Helper()
		if _, _, err := b.run(b.env(), "new", "add-x"); err != nil {
			b.t.Fatal(err)
		}
		return b.paseoState(b.t)[0]["workspaceId"].(string)
	}

	// a name the registry does not hold: non-zero, named, done not called
	b := newLaneBox(t)
	stdout, stderr, err := b.run(b.env(), "release", "nope")
	b.wantStatus("a name the registry does not hold", err, false)
	if stdout != "" || !strings.Contains(stderr, "nope") || len(b.lines("workz")) != 0 {
		t.Errorf("release nope: stdout %q, workz %v, stderr:\n%s", stdout, b.lines("workz"), stderr)
	}

	// an entry under this repository's key whose branch is another's: no
	// entry of add-x, and done not called
	b0 := newLaneBox(t)
	made(b0)
	b0.writeRegistry([2]string{"testorama/add_x", entryJSON(9120, "add_x", b0.ws("add-x"))})
	stdout, stderr, err = b0.run(b0.env(), "release", "add-x")
	b0.wantStatus("an entry of another branch under the key", err, false)
	if stdout != "" || !strings.Contains(stderr, "no entry") || len(b0.lines("workz")) != 1 {
		t.Errorf("an entry of another branch: stdout %q, workz %v, stderr:\n%s", stdout, b0.lines("workz"), stderr)
	}

	// before the archive: the path exists, on its branch; a listener of the
	// cell's own in the block lives on
	b1 := newLaneBox(t)
	held := b1.listen()
	ws1 := b1.ws("add-x")
	made(b1)
	stderr = refused(b1, "before the archive", "archive")
	if !strings.Contains(stderr, ws1) {
		t.Errorf("before the archive: the refusal does not name the path:\n%s", stderr)
	}
	held.alive("a refused release")

	// a live workspace switched to another branch: refused the same way
	b2 := newLaneBox(t)
	made(b2)
	laneBoxGit(t, b2.ws("add-x"), "checkout", "-q", "-b", "elsewhere")
	refused(b2, "a live workspace on another branch", "archive")

	// after the archive, another worktree on disk has the branch out
	b3 := newLaneBox(t)
	id := made(b3)
	b3.archive(t, id)
	again := b3.path("elsewhere", "add-x-again")
	laneBoxGit(t, b3.repo, "worktree", "add", "-q", again, "add-x")
	stderr = refused(b3, "another worktree on the branch", again)
	if !strings.Contains(stderr, "add-x") {
		t.Errorf("another worktree on the branch: the refusal does not name the branch:\n%s", stderr)
	}

	// after the archive, a stray directory at the registry's path (git lists
	// no worktree there): refused, since the path exists
	b4 := newLaneBox(t)
	id = made(b4)
	b4.archive(t, id)
	b4.put(filepath.Join(b4.ws("add-x"), "stray"), "", 0o600)
	refused(b4, "a stray directory at the path", b4.ws("add-x"))

	// after the archive, a merged branch: done runs with its three flags,
	// the entry is gone, the branch deleted, the listener alive, and another
	// repository's entries of the same branch (before and after this one in
	// the file) stand
	b5 := newLaneBox(t)
	held5 := b5.listen()
	id = made(b5)
	b5.archive(t, id)
	b5.write(filepath.Join("alpha-add-x", "filler"), "", 0o600)
	b5.write(filepath.Join("beta-add-x", "filler"), "", 0o600)
	b5.writeRegistry(
		[2]string{"alpha/add_x", entryJSON(9200, "add-x", b5.path("alpha-add-x"))},
		[2]string{"testorama/add_x", entryJSON(9120, "add-x", b5.ws("add-x"))},
		[2]string{"beta/add_x", entryJSON(9300, "add-x", b5.path("beta-add-x"))},
	)
	stdout, _, err = b5.run(b5.env(), "release", "add-x")
	b5.wantStatus("release after the archive", err, true)
	if lines := strings.Split(strings.TrimSpace(stdout), "\n"); err == nil && (len(lines) != 1 || !strings.Contains(lines[0], "9120-9129") || !strings.Contains(lines[0], "add-x")) {
		t.Errorf("release printed %d line(s), want one naming the change and the block:\n%s", len(lines), stdout)
	}
	dones := b5.lines("workz")
	if len(dones) != 2 || dones[1] != "workz done --no-reap --no-compose-down --force add-x" {
		t.Errorf("workz ran as %q, want the sync and one done with its three flags", dones)
	}
	allocs := b5.allocations(t)
	if _, ok := allocs["testorama/add_x"]; ok {
		t.Errorf("the registry still names add-x: %v", allocs)
	}
	for _, key := range []string{"alpha/add_x", "beta/add_x"} {
		if _, ok := allocs[key]; !ok {
			t.Errorf("another repository's entry %s was released: %v", key, allocs)
		}
	}
	if got := b5.git(t, b5.repo, "branch", "--list", "add-x"); strings.TrimSpace(got) != "" {
		t.Errorf("the merged branch stands: %q", got)
	}
	if !strings.Contains(stdout, "deleted") {
		t.Errorf("release's line does not say the branch was deleted: %q", stdout)
	}
	held5.alive("after release")

	// after the archive, an unmerged branch: kept and named
	b6 := newLaneBox(t)
	id = made(b6)
	laneBoxGit(t, b6.ws("add-x"), "commit", "-q", "--allow-empty", "-m", "wip")
	b6.archive(t, id)
	stdout, _, err = b6.run(b6.env(), "release", "add-x")
	b6.wantStatus("release of an unmerged branch", err, true)
	if _, ok := b6.allocations(t)["testorama/add_x"]; ok {
		t.Error("the registry still names add-x")
	}
	if got := b6.git(t, b6.repo, "branch", "--list", "add-x"); !strings.Contains(got, "add-x") {
		t.Errorf("the unmerged branch was deleted: %q", got)
	}
	if !strings.Contains(stdout, "add-x") || !strings.Contains(stdout, "origin/main") {
		t.Errorf("release's line does not name the kept branch and origin/main: %q", stdout)
	}

	// done ran but the entry stands: non-zero, the branch untouched
	b7 := newLaneBox(t)
	id = made(b7)
	b7.archive(t, id)
	stdout, stderr, err = b7.run(b7.env("FAKE_WORKZ_DONE_KEEPS=1"), "release", "add-x")
	b7.wantStatus("an entry that stands after done", err, false)
	if stdout != "" || !strings.Contains(stderr, "workz done --no-reap --no-compose-down --force add-x") {
		t.Errorf("an entry that stands: stdout %q, stderr:\n%s", stdout, stderr)
	}
	if _, ok := b7.allocations(t)["testorama/add_x"]; !ok {
		t.Error("the stand-in was to keep the entry")
	}
	if got := b7.git(t, b7.repo, "branch", "--list", "add-x"); !strings.Contains(got, "add-x") {
		t.Errorf("the branch was deleted under an entry that stands: %q", got)
	}

	// show names what the registry and the record say, and a name it does
	// not hold ends non-zero
	b8 := newLaneBox(t)
	made(b8)
	stdout, _, err = b8.run(b8.env(), "show", "add-x")
	b8.wantStatus("show", err, true)
	for _, want := range []string{b8.ws("add-x"), "9120", "9129", "provisioned_at", "lane.json"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("show lacks %q:\n%s", want, stdout)
		}
	}
	stdout, _, err = b8.run(b8.env(), "show", "nope")
	b8.wantStatus("show of a name the registry does not hold", err, false)
	if stdout != "" {
		t.Errorf("show of an unknown name printed %q", stdout)
	}
}

// The text pin's two patterns: `workz` followed by flags and one of the
// refused verbs; a `sync` whose command (up to a terminator) lacks
// --no-install.
var (
	workzRefused = regexp.MustCompile(`\bworkz\s+((?:-{1,2}[\w-]+\s+)*)(reap|doctor|run|start)\b`)
	workzSynced  = regexp.MustCompile(`\bworkz\s+((?:-{1,2}[\w-]+\s+)*)sync\b((?:\s+[^\s;|&]+)*)`)
)

// pinText is a script's lines without its comments: a whole-line comment
// (the shebang too) is dropped, and a trailing ` # ...` after whitespace,
// outside quotes, with it.
func pinText(body string) []string {
	var out []string
	for _, line := range strings.Split(body, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}
		if i := trailingComment(line); i >= 0 {
			line = line[:i]
		}
		out = append(out, line)
	}
	return out
}

func trailingComment(line string) int {
	quote := byte(0)
	for i := 0; i < len(line); i++ {
		c := line[i]
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'':
			quote = c
		case c == '#' && i > 0 && (line[i-1] == ' ' || line[i-1] == '\t'):
			return i - 1
		}
	}
	return -1
}

// refusedVerb is what the pin reads in one line: the verb, `sync` for a
// sync without --no-install, nothing for a line that keeps the law.
func refusedVerb(line string) string {
	if m := workzRefused.FindStringSubmatch(line); m != nil {
		return m[2]
	}
	for _, m := range workzSynced.FindAllStringSubmatch(line, -1) {
		if !strings.Contains(m[1]+" "+m[2], "--no-install") {
			return "sync"
		}
	}
	return ""
}

// TestLaneWorkspaceScriptNeverCalls: nothing under scripts/ and no recipe
// calls `workz reap`, `doctor`, `run` or `start`, nor `workz sync` without
// `--no-install` (a reap reaches any listener in a block; the flow installs
// nothing). THE NAMED MUTANT: one of them added, in the script or in another
// recipe.
func TestLaneWorkspaceScriptNeverCalls(t *testing.T) {
	t.Parallel()
	var files []string
	err := filepath.WalkDir(filepath.Join("..", "..", "scripts"), func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		files = append(files, path)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(files) < 10 {
		t.Fatalf("the walk found %d files under scripts/: a broken walk is no proof", len(files))
	}
	files = append(files, filepath.Join("..", "..", "justfile"))
	walked := 0
	for _, path := range files {
		body, err := os.ReadFile(path) //nolint:gosec // G304: the repository's own scripts and justfile
		if err != nil {
			t.Fatal(err)
		}
		if bytes.IndexByte(body[:min(len(body), 4096)], 0) >= 0 {
			continue // binary
		}
		walked++
		for n, line := range pinText(string(body)) {
			if verb := refusedVerb(line); verb != "" {
				t.Errorf("%s:%d: `workz %s` is called: %s", path, n+1, verb, strings.TrimSpace(line))
			}
		}
	}
	if walked < 10 {
		t.Errorf("the pin read %d text file(s): a broken walk is no proof", walked)
	}
	// the pin reads the law's own words
	for line, want := range map[string]string{
		`workz done --no-reap --force x`:                                      "",
		`workz sync --isolated --no-install --json`:                           "",
		`workz sync --isolated --no-install --json "$p" >"$o" 2>"$e" || fail`: "",
		`workz sync --isolated "$p"`:                                          "sync",
		`workz --verbose sync --json "$p"; workz sync --no-install "$p"`:      "sync",
		`workz done --force "$(cat b)"`:                                       "",
		`workz reap --all`:                                                    "reap",
		`  workz  doctor --fix`:                                               "doctor",
		`x=1 workz run`:                                                       "run",
		`echo "workz start refused"`:                                          "start",
		`workz managed`:                                                       "",
	} {
		if got := refusedVerb(line); got != want {
			t.Errorf("the pin reads %q as %q, want %q", line, got, want)
		}
	}
	got := strings.Join(pinText("# workz reap\n#!/usr/bin/env bash\nworkz sync --isolated # workz doctor\nx='workz run' # workz start\n\n"), "|")
	if want := "workz sync --isolated|x='workz run'||"; got != want {
		t.Errorf("the comment handling reads %q, want %q", got, want)
	}
}

// TestLaneRecipes: the lane recipes are one line each to their script,
// with their arguments quoted, and the justfile loads and lists them
// outside a workspace (nothing of them is evaluated as it loads).
func TestLaneRecipes(t *testing.T) {
	t.Parallel()
	b := newJustBox(t, false)
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"lane-new", "add-x"}, `bash scripts/lane-workspace.sh new "add-x" "origin/main" "60"`},
		{[]string{"lane-new", "add-x", "abc123"}, `bash scripts/lane-workspace.sh new "add-x" "abc123" "60"`},
		{[]string{"lane-new", "add-x", "abc123", "180"}, `bash scripts/lane-workspace.sh new "add-x" "abc123" "180"`},
		{[]string{"lane-box", "add-x", "30"}, `bash scripts/lane-workspace.sh box "add-x" "30"`},
		{[]string{"lane-seeds"}, `bash scripts/lane-workspace.sh seeds`},
		{[]string{"lane-pr", "merge", "add-x", "--cure", "the red"}, `bash scripts/lane-pr.sh "$@"`},
		{[]string{"lane-provision", "/a b/c"}, `bash scripts/lane-workspace.sh provision "/a b/c"`},
		{[]string{"lane-release", "add-x"}, `bash scripts/lane-workspace.sh release "add-x"`},
		{[]string{"lane-show", "add-x"}, `bash scripts/lane-workspace.sh show "add-x"`},
	} {
		out, err := b.justRun(nil, append([]string{"--dry-run"}, c.args...)...)
		if err != nil || strings.TrimSpace(out) != c.want {
			t.Errorf("just --dry-run %v: %q, %v; want %q", c.args, out, err, c.want)
		}
	}
	out, err := b.justRun(nil, "--list")
	if err != nil {
		t.Fatalf("just --list: %v\n%s", err, out)
	}
	for _, want := range []string{"lane-new", "lane-provision", "lane-release", "lane-show", "lane-box", "lane-seeds", "lane-pr"} {
		if !strings.Contains(out, want+" ") {
			t.Errorf("just --list lacks %q:\n%s", want, out)
		}
	}
}

// boxEnd reads a record's end and checks it lies the box's minutes after
// the window in which it was written.
func boxEnd(t *testing.T, why string, box laneRecordBox, minutes int, before time.Time) {
	t.Helper()
	if box.Minutes != minutes {
		t.Errorf("%s: box_minutes = %d, want %d", why, box.Minutes, minutes)
	}
	end, err := time.Parse("2006-01-02T15:04:05Z", box.EndsAt)
	if err != nil {
		t.Errorf("%s: box_ends_at %q: %v", why, box.EndsAt, err)
		return
	}
	d := time.Duration(minutes) * time.Minute
	if end.Before(before.Add(d-2*time.Second)) || end.After(time.Now().Add(d+2*time.Second)) {
		t.Errorf("%s: box_ends_at %s is not %d minutes after the run (begun %s)", why, box.EndsAt, minutes, before.UTC().Format(time.RFC3339))
	}
}

// editRecord changes one workspace's record in place.
func (b laneBox) editRecord(t *testing.T, ws string, change func(map[string]any)) {
	t.Helper()
	path := filepath.Join(ws, "_work", "lane.json")
	var record map[string]any
	if err := json.Unmarshal([]byte(b.get(path)), &record); err != nil {
		t.Fatal(err)
	}
	change(record)
	body, err := json.Marshal(record)
	if err != nil {
		t.Fatal(err)
	}
	b.put(path, string(body), 0o600)
}

// TestLaneWorkspaceTimeBox: `new` takes a box of 1 to 180 minutes, 60 when
// none is given, and writes it with its end; a second `provision` keeps
// both; `box` starts the next one in the same workspace and keeps the
// earlier ones; a value outside the range is refused and changes nothing.
// THE NAMED MUTANTS: M16, `provision` resets the box; M17, 181 accepted.
func TestLaneWorkspaceTimeBox(t *testing.T) {
	t.Parallel()
	b := newLaneBox(t)
	for _, bad := range []string{"181", "0", "-1", "1h", "1.5", "99999999999999999999"} {
		stdout, stderr, err := b.run(b.env(), "new", "add-x", "origin/main", bad)
		b.wantStatus("new with a box of "+bad, err, false)
		if stdout != "" || !strings.Contains(stderr, "1 to 180") {
			t.Errorf("a box of %s: stdout %q, stderr:\n%s", bad, stdout, stderr)
		}
		if got := b.lines("paseo"); len(got) != 0 {
			t.Fatalf("a box of %s: the Paseo CLI was called (%q)", bad, got)
		}
	}

	before := time.Now()
	if _, stderr, err := b.run(b.env(), "new", "add-x"); err != nil {
		t.Fatalf("new add-x: %v\n%s", err, stderr)
	}
	ws := b.ws("add-x")
	first := b.record(t, ws)
	boxEnd(t, "new with no box", first.laneRecordBox, 60, before)
	if len(first.Boxes) != 0 {
		t.Errorf("a new record holds earlier boxes: %+v", first.Boxes)
	}

	// a second provision keeps the box and its end: one that has ended too
	ended := laneRecordBox{Minutes: 90, EndsAt: "2026-01-02T03:04:05Z"}
	b.editRecord(t, ws, func(r map[string]any) { r["box_minutes"], r["box_ends_at"] = ended.Minutes, ended.EndsAt })
	if _, stderr, err := b.run(b.env(), "provision", ws); err != nil {
		t.Fatalf("provision again: %v\n%s", err, stderr)
	}
	if got := b.record(t, ws); got.laneRecordBox != ended {
		t.Errorf("a second provision changed the box to %+v, was %+v", got.laneRecordBox, ended)
	}

	// the next lane's box keeps the earlier one
	before = time.Now()
	stdout, stderr, err := b.run(b.env(), "box", "add-x", "30")
	if err != nil {
		t.Fatalf("box add-x 30: %v\n%s", err, stderr)
	}
	next := b.record(t, ws)
	boxEnd(t, "box 30", next.laneRecordBox, 30, before)
	if len(next.Boxes) != 1 || next.Boxes[0] != ended {
		t.Errorf("the earlier box is not kept: %+v, want %+v", next.Boxes, ended)
	}
	if next.Change != "add-x" || next.Port != first.Port || next.ProvisionedAt == "" {
		t.Errorf("box lost a field of the record: %+v", next)
	}
	if lines := strings.Split(strings.TrimSpace(stdout), "\n"); len(lines) != 1 || !strings.Contains(lines[0], next.EndsAt) {
		t.Errorf("box printed %q, want one line naming the end %s", stdout, next.EndsAt)
	}
	// a third keeps both, in order; a provision after it keeps them too
	if _, stderr, err := b.run(b.env(), "box", "add-x", "180"); err != nil {
		t.Fatalf("box add-x 180: %v\n%s", err, stderr)
	}
	if _, stderr, err := b.run(b.env(), "provision", ws); err != nil {
		t.Fatalf("provision: %v\n%s", err, stderr)
	}
	third := b.record(t, ws)
	if third.Minutes != 180 || len(third.Boxes) != 2 || third.Boxes[0] != ended || third.Boxes[1] != next.laneRecordBox {
		t.Errorf("after a third box and a provision the record reads %+v", third)
	}

	// refused: the record is byte for byte the same
	record := b.get(filepath.Join(ws, "_work", "lane.json"))
	for _, args := range [][]string{{"add-x", "181"}, {"add-x", "0"}, {"add-x", "x"}, {"nope", "30"}} {
		stdout, _, err := b.run(b.env(), "box", args[0], args[1])
		b.wantStatus("box "+strings.Join(args, " "), err, false)
		if stdout != "" {
			t.Errorf("box %v: a refusal printed on stdout: %q", args, stdout)
		}
	}
	if got := b.get(filepath.Join(ws, "_work", "lane.json")); got != record {
		t.Errorf("a refused box changed the record:\n%s", got)
	}

	// a box given to new
	b2 := newLaneBox(t)
	before = time.Now()
	if _, stderr, err := b2.run(b2.env(), "new", "add-x", "origin/main", "180"); err != nil {
		t.Fatalf("new with 180: %v\n%s", err, stderr)
	}
	boxEnd(t, "new with 180", b2.record(t, b2.ws("add-x")).laneRecordBox, 180, before)
}

// TestLaneWorkspaceNewNamesItsSlowestStep: `new` aims at ten seconds and
// ends within thirty; past thirty it still succeeds, and one line names its
// slowest step. The clock is the stand-ins'. THE NAMED MUTANTS: M18, the
// bound not read; the slowest step not the one named.
func TestLaneWorkspaceNewNamesItsSlowestStep(t *testing.T) {
	t.Parallel()
	realDate, err := exec.LookPath("date")
	if err != nil {
		t.Skipf("date is not on PATH (%v)", err)
	}
	for _, c := range []struct {
		name          string
		paseo, workz  string
		total         string
		step, seconds string // empty: no line
	}{
		{name: "29 seconds", paseo: "20", workz: "9", total: "29.0 s"},
		{name: "31 seconds, the create the slowest", paseo: "20", workz: "11", total: "31.0 s", step: "the create", seconds: "20.0 s"},
		{name: "31 seconds, the port block the slowest", paseo: "6", workz: "25", total: "31.0 s", step: "the port block", seconds: "25.0 s"},
	} {
		b := newLaneBox(t)
		b.write(filepath.Join("bin", "date"), fakeDate, 0o755)
		stdout, stderr, err := b.run(b.env("REAL_DATE="+realDate, "FAKE_CLOCK="+b.path("clock"),
			"FAKE_PASEO_SECONDS="+c.paseo, "FAKE_WORKZ_SECONDS="+c.workz), "new", "add-x")
		if err != nil {
			t.Fatalf("%s: %v\n%s", c.name, err, stderr)
		}
		if lines := strings.Split(strings.TrimSpace(stdout), "\n"); len(lines) != 1 || !strings.HasSuffix(lines[0], c.total) {
			t.Errorf("%s: stdout %q, want one line ending %q", c.name, stdout, c.total)
		}
		got := linesWith(stderr, "slowest step")
		if c.step == "" {
			if len(got) != 0 {
				t.Errorf("%s: a run inside the bound named a step: %v", c.name, got)
			}
			continue
		}
		if len(got) != 1 || !strings.Contains(got[0], c.step) || !strings.Contains(got[0], c.seconds) || !strings.Contains(got[0], "30 s") {
			t.Errorf("%s: want one line naming %q at %s past the 30 s bound, got %v\n%s", c.name, c.step, c.seconds, got, stderr)
		}
	}
}

// TestLaneWorkspaceStartsFromTheBaseBuild: `new` copies the stored build of
// its base in; with none it says so in one line and succeeds. THE NAMED
// MUTANT: the step dropped from `provision`.
func TestLaneWorkspaceStartsFromTheBaseBuild(t *testing.T) {
	t.Parallel()
	b := newLaneBox(t)
	stdout, stderr, err := b.run(b.env(), "new", "no-build")
	if err != nil {
		t.Fatalf("new with no stored build: %v\n%s", err, stderr)
	}
	if got := linesWith(stderr, "just lane-seeds"); len(got) != 1 {
		t.Errorf("no stored build: %d line(s) name just lane-seeds, want one:\n%s%s", len(got), stdout, stderr)
	}
	// a box of its own: the cells' block is one workspace's
	b = newLaneBox(t)
	for name, body := range map[string]string{"devtool": "devtool", "testorama": "server", "dist/index.html": "page", "distembed_gen.go": "package web", "made": "1"} {
		b.write(filepath.Join("seeds-base", b.base, filepath.FromSlash(name)), body+"\n", 0o700)
	}
	if _, stderr, err = b.run(b.env(), "new", "add-x"); err != nil {
		t.Fatalf("new with a stored build: %v\n%s", err, stderr)
	}
	ws := b.ws("add-x")
	for _, file := range []string{"devtool", "bin/testorama", "web/dist/index.html", "web/distembed_gen.go"} {
		if !present(filepath.Join(ws, file)) {
			t.Errorf("the workspace lacks %s:\n%s", file, stderr)
		}
	}
	if got := b.git(t, ws, "status", "--short"); strings.TrimSpace(got) != "" {
		t.Errorf("git status --short with the build in:\n%s", got)
	}
}

// TestLaneWorkspaceReleaseAfterASquash: a squashed branch's tip is not in
// origin/main; release deletes it when a merged pull request's head is that
// tip and otherwise keeps and names it, a GitHub that does not answer
// included. THE NAMED MUTANTS: M19, deleted without the proof; M20, a failed
// gh read as the proof.
func TestLaneWorkspaceReleaseAfterASquash(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name    string
		prs     string // %s is the branch's tip
		rc      string
		deleted bool
	}{
		{name: "a merged head that is the tip", prs: `[{"headRefOid": "%s", "number": 7}]`, deleted: true},
		{name: "the tip among two", prs: `[{"headRefOid": "1111111111111111111111111111111111111111"}, {"headRefOid": "%s"}]`, deleted: true},
		{name: "a merged head that is another commit", prs: `[{"headRefOid": "1111111111111111111111111111111111111111", "number": 7}]`},
		{name: "no merged pull request", prs: `[]`},
		{name: "gh fails after printing the proof", prs: `[{"headRefOid": "%s"}]`, rc: "1"},
		{name: "gh answers no JSON", prs: `no such thing`},
	} {
		b := newLaneBox(t)
		if _, stderr, err := b.run(b.env(), "new", "add-x"); err != nil {
			t.Fatalf("%s: new: %v\n%s", c.name, err, stderr)
		}
		ws := b.ws("add-x")
		b.put(filepath.Join(ws, "work.txt"), "the lot\n", 0o600)
		laneBoxGit(t, ws, "add", "-A")
		laneBoxGit(t, ws, "commit", "-q", "-m", "the lot")
		tip := strings.TrimSpace(b.git(t, ws, "rev-parse", "HEAD"))
		id, _ := b.paseoState(t)[0]["workspaceId"].(string)
		b.archive(t, id)
		prs := c.prs
		if strings.Contains(prs, "%s") {
			prs = fmt.Sprintf(prs, tip)
		}
		stdout, stderr, err := b.run(b.env("FAKE_GH_PRS="+prs, "FAKE_GH_RC="+c.rc), "release", "add-x")
		if err != nil {
			t.Errorf("%s: release: %v\n%s", c.name, err, stderr)
			continue
		}
		branch := strings.TrimSpace(b.git(t, b.repo, "branch", "--list", "add-x"))
		if c.deleted && (branch != "" || !strings.Contains(stdout, "deleted")) {
			t.Errorf("%s: branch %q, line %q; want it deleted and said", c.name, branch, stdout)
		}
		if !c.deleted && (branch == "" || !strings.Contains(stdout, "kept") || !strings.Contains(stdout, tip[:12]) || !strings.Contains(stdout, "origin/main")) {
			t.Errorf("%s: branch %q, line %q; want it kept and named", c.name, branch, stdout)
		}
		if got := b.lines("gh"); len(got) != 1 || !strings.HasPrefix(got[0], "gh pr list --state merged --head add-x ") {
			t.Errorf("%s: gh was called as %q", c.name, got)
		}
	}
}
