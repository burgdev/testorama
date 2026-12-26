package main

// web_types_seed_test.go — the pins of THE SEED of the web type check
// (openspec improve-build-time, R1: P6, P7). scripts/web-types-seed.sh
// runs DIRECTLY in throwaway repositories of the settled layout (every
// clone's web/node_modules a link to one shared directory), with a
// private seed directory and a stand-in pnpm on PATH whose "check" writes
// the three caches and ends with the status the test asks for. The gate
// is off here (P10, P11 and P14 hold it).

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// seedCaches are the three caches of the web type check.
var seedCaches = []string{"tsconfig.app.tsbuildinfo", "tsconfig.node.tsbuildinfo", "tsconfig.vitest.tsbuildinfo"}

const fakePnpm = `#!/usr/bin/env bash
echo "$*" >>"$FAKE_PNPM_LOG"
for p in app node vitest; do echo "$FAKE_CACHE $p" >"tsconfig.$p.tsbuildinfo"; done
exit "${FAKE_PNPM_RC:-0}"
`

// seedBox is one machine: the shared install, the seed directory and the
// stand-in pnpm.
type seedBox struct {
	t    *testing.T
	bash string
	dir  string
}

func newSeedBox(t *testing.T) seedBox {
	t.Helper()
	for _, tool := range []string{"bash", "git", "tar", "sha256sum", "realpath"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("seed pin: %s is not on PATH (%v)", tool, err)
		}
	}
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Fatal(err)
	}
	b := seedBox{t: t, bash: bash, dir: t.TempDir()}
	b.install(filepath.Join("shared", "node_modules"))
	b.write(filepath.Join("bin", "pnpm"), fakePnpm, 0o755)
	return b
}

func (b seedBox) path(elem ...string) string {
	return filepath.Join(append([]string{b.dir}, elem...)...)
}

func (b seedBox) write(rel, body string, mode os.FileMode) {
	b.t.Helper()
	p := b.path(rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
		b.t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), mode); err != nil { //nolint:gosec // G703: the path lies under the test's own temp directory and is named by this file's constants
		b.t.Fatal(err)
	}
}

func (b seedBox) read(rel string) string {
	b.t.Helper()
	body, err := os.ReadFile(b.path(rel))
	if err != nil {
		b.t.Fatal(err)
	}
	return string(body)
}

func (b seedBox) install(rel string) {
	b.t.Helper()
	b.write(filepath.Join(rel, "typescript", "package.json"), "{\n  \"name\": \"typescript\",\n  \"version\": \"5.9.3\"\n}\n", 0o600)
	b.write(filepath.Join(rel, "vue-tsc", "package.json"), "{\n  \"name\": \"vue-tsc\",\n  \"version\": \"3.4.2\"\n}\n", 0o600)
}

// clone makes a committed repository named name with the two scripts of
// this tree and, when linked, web/node_modules linked to the shared
// install; else a private install of the same versions.
func (b seedBox) clone(name string, linked bool) string {
	b.t.Helper()
	for _, script := range []string{"web-types-seed.sh", "compile-slot.sh"} {
		body, err := os.ReadFile(filepath.Join("..", "..", "scripts", script)) //nolint:gosec // G304: the repository's own scripts
		if err != nil {
			b.t.Fatal(err)
		}
		b.write(filepath.Join(name, "scripts", script), string(body), 0o600)
	}
	b.write(filepath.Join(name, "web", "package.json"), "{}\n", 0o600)
	b.write(filepath.Join(name, ".gitignore"), "node_modules/\n*.tsbuildinfo\n", 0o600)
	for _, args := range [][]string{
		{"init", "-q"},
		{"config", "user.name", "Test Bot"},
		{"config", "user.email", "bot@example.test"},
		{"config", "commit.gpgsign", "false"},
		{"add", "-A"},
		{"commit", "-q", "-m", "seed pin"},
	} {
		cmd := exec.Command("git", append([]string{"-C", b.path(name)}, args...)...) //nolint:gosec // G204: git on the test's own temp repository, a fixed subcommand list
		if out, err := cmd.CombinedOutput(); err != nil {
			b.t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	if linked {
		if err := os.Symlink(b.path("shared", "node_modules"), b.path(name, "web", "node_modules")); err != nil {
			b.t.Fatal(err)
		}
	} else {
		b.install(filepath.Join(name, "web", "node_modules"))
	}
	return b.path(name)
}

// seed runs the clone's own seed script.
func (b seedBox) seed(clone string, env []string, args ...string) (string, error) {
	b.t.Helper()
	argv := append([]string{filepath.Join(clone, "scripts", "web-types-seed.sh")}, args...)
	cmd := exec.Command(b.bash, argv...) //nolint:gosec // G204: the pin starts the repository's own seed script on a fixed argv
	cmd.Env = append(os.Environ(),
		"PATH="+b.path("bin")+string(os.PathListSeparator)+os.Getenv("PATH"),
		"HOME="+b.path("home"),
		"TESTORAMA_WEB_TYPES_SEED_DIR="+b.path("seeds"),
		"TESTORAMA_COMPILE_SLOTS=0",
		"FAKE_PNPM_LOG="+b.path("pnpm.log"),
		"FAKE_CACHE=seeded",
	)
	cmd.Env = append(cmd.Env, env...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func (b seedBox) archives() []string {
	b.t.Helper()
	m, err := filepath.Glob(b.path("seeds", "seed-*.tar"))
	if err != nil {
		b.t.Fatal(err)
	}
	return m
}

// made is a seed made from a clean clone of the settled layout.
func (b seedBox) made() string {
	b.t.Helper()
	out, err := b.seed(b.clone("lander", true), nil, "make")
	if err != nil {
		b.t.Fatalf("make: %v\n%s", err, out)
	}
	a := b.archives()
	if len(a) != 1 {
		b.t.Fatalf("make wrote %v, want one archive; output:\n%s", a, out)
	}
	return a[0]
}

func cacheModTime(t *testing.T, path string) time.Time {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return info.ModTime()
}

// TestWebTypesSeedApply is P6: apply leaves the caches at the epoch,
// keeps a cache that is there, and gives a clone it has no seed for
// nothing, with one line and status 0. THE NAMED MUTANTS: a plain copy
// (the times of the archive); an overwrite; a failure on a missing seed.
func TestWebTypesSeedApply(t *testing.T) {
	t.Parallel()
	b := newSeedBox(t)
	b.made()
	if got := strings.TrimSpace(b.read("pnpm.log")); got != "run check --force" {
		t.Errorf("make ran pnpm %q, want the forced check", got)
	}

	lane := b.clone("lane", true)
	if out, err := b.seed(lane, nil, "apply", lane); err != nil {
		t.Fatalf("apply: %v\n%s", err, out)
	}
	for _, c := range seedCaches {
		if got := cacheModTime(t, filepath.Join(lane, "web", c)); got.Unix() != 0 {
			t.Errorf("%s carries %v, want the epoch", c, got)
		}
		if got := b.read(filepath.Join("lane", "web", c)); !strings.HasPrefix(got, "seeded ") {
			t.Errorf("%s holds %q, want the seed's", c, got)
		}
	}
	if left, err := filepath.Glob(filepath.Join(lane, "web", ".seed.*")); err != nil || len(left) != 0 {
		t.Errorf("apply left %v (%v)", left, err)
	}

	kept := b.clone("kept", true)
	b.write(filepath.Join("kept", "web", seedCaches[0]), "mine\n", 0o600)
	before := cacheModTime(t, filepath.Join(kept, "web", seedCaches[0]))
	if out, err := b.seed(kept, nil, "apply", kept); err != nil {
		t.Fatalf("apply: %v\n%s", err, out)
	}
	if got := b.read(filepath.Join("kept", "web", seedCaches[0])); got != "mine\n" {
		t.Errorf("apply replaced a cache that was there: %q", got)
	}
	if got := cacheModTime(t, filepath.Join(kept, "web", seedCaches[0])); !got.Equal(before) {
		t.Errorf("apply moved the time of a cache that was there: %v, was %v", got, before)
	}
	if got := cacheModTime(t, filepath.Join(kept, "web", seedCaches[1])); got.Unix() != 0 {
		t.Errorf("the missing cache beside it carries %v, want the epoch", got)
	}

	// Another path to node_modules, and no node_modules at all: no seed,
	// one line saying why, status 0.
	own := b.clone("own", false)
	bare := b.clone("bare", false)
	if err := os.RemoveAll(filepath.Join(bare, "web", "node_modules")); err != nil {
		t.Fatal(err)
	}
	for clone, why := range map[string]string{own: "no seed for this clone", bare: "no seed applied"} {
		out, err := b.seed(clone, nil, "apply", clone)
		if err != nil {
			t.Fatalf("apply without a seed: %v\n%s", err, out)
		}
		if !strings.Contains(out, why) || strings.Count(strings.TrimSpace(out), "\n") != 0 {
			t.Errorf("apply said %q, want one line with %q", out, why)
		}
		for _, c := range seedCaches {
			if _, err := os.Stat(filepath.Join(clone, "web", c)); err == nil {
				t.Errorf("%s was written into a clone with no seed", c)
			}
		}
	}
}

// TestWebTypesSeedMake is P7: make refuses a tree with changes under web/
// and writes nothing on a red check; the previous seed stays. THE NAMED
// MUTANTS: either condition dropped.
func TestWebTypesSeedMake(t *testing.T) {
	t.Parallel()
	b := newSeedBox(t)
	archive := b.made()
	previous, err := os.ReadFile(archive) //nolint:gosec // G304: the archive the test's own make wrote
	if err != nil {
		t.Fatal(err)
	}
	unchanged := func() {
		t.Helper()
		got, err := os.ReadFile(archive) //nolint:gosec // G304: the same archive
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != string(previous) {
			t.Error("the previous seed was replaced")
		}
	}

	red := b.clone("red", true)
	out, err := b.seed(red, []string{"FAKE_PNPM_RC=2", "FAKE_CACHE=red"}, "make")
	if err == nil {
		t.Errorf("make ended 0 on a red check:\n%s", out)
	}
	unchanged()

	dirty := b.clone("dirty", true)
	b.write(filepath.Join("dirty", "web", "src", "new.ts"), "export const a = 1\n", 0o600)
	if err := os.Remove(b.path("pnpm.log")); err != nil {
		t.Fatal(err)
	}
	out, err = b.seed(dirty, []string{"FAKE_CACHE=dirty"}, "make")
	if err == nil || !strings.Contains(out, "web/src/new.ts") {
		t.Errorf("make on a changed web/: %v, want a refusal naming the file:\n%s", err, out)
	}
	if _, err := os.Stat(b.path("pnpm.log")); err == nil {
		t.Error("make ran the check before it refused")
	}
	unchanged()
}
