package main

// autodiscovery_e2e_test.go — real-binary e2e for add-config-ux +
// add-run-autodiscovery: the zero-config `testo run` (TESTORAMA_DOGFOOD
// demo suite through a real server, NO -p and NO -d inside the git repo
// dir, [cli] settings carrying discovery_root + env_file), upload's
// refusal of the project guess, and the init round-trip (init → validate
// parses → serve accepts).

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/commands"
)

// repoRoot resolves the worktree root: the module the wrapped command
// reaches (`go -C`) and the tree the test must leave as it found it
// (snapshotRoot, below). The test never stands in it: its subject, the
// discovery, resolves from a git repository, and the test brings its own.
func repoRoot(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	out, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		t.Skipf("not a git repo: %v", err)
	}
	return strings.TrimSpace(string(out))
}

// --- the repository root's guard (openspec add-test-strategy, task 4.6) --
//
// The test's subject is the git-repo discovery, so it must stand in a git
// repository; the repository root is NOT that place. Until task 4.6 the
// test wrote its testorama.toml and the environment file at the root and
// removed them in a cleanup a killed run never reaches (one such run
// overwrote the owner's own file there), and the same cleanup removed the
// root's build/. The guard is the test's LAST step: each path below is as it
// was before the test acted.

// rootGuardPaths are the paths under the repository root, relative to it,
// that the test must leave alone: the config file (gitignored, so an owner
// may keep one there), the environment file the old shape wrote beside it,
// and build/ (the old cleanup removed it).
var rootGuardPaths = []string{"testorama.toml", ".testo-e2e.env", "build"}

// rootState is one guarded path as the test found it: absent, or a digest
// of what it holds.
type rootState struct {
	absent bool
	digest string
}

// snapshotRoot records every guarded path under root, by absolute path (a
// failure names the path).
func snapshotRoot(t *testing.T, root string) map[string]rootState {
	t.Helper()
	out := make(map[string]rootState, len(rootGuardPaths))
	for _, rel := range rootGuardPaths {
		p := filepath.Join(root, rel)
		digest, absent, err := stateOf(p)
		if err != nil {
			t.Fatalf("repository root guard: %s: %v", p, err)
		}
		out[p] = rootState{absent: absent, digest: digest}
	}
	return out
}

// assertRootUnchanged is the test's LAST step: every guarded path is what
// snapshotRoot recorded (absent still absent, or the same bytes). It fails
// naming each path that is not, and how.
func assertRootUnchanged(t *testing.T, before map[string]rootState) {
	t.Helper()
	paths := make([]string, 0, len(before))
	for p := range before {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	var changed []string
	for _, p := range paths {
		digest, absent, err := stateOf(p)
		if err != nil {
			t.Fatalf("repository root guard: %s: %v", p, err)
		}
		b := before[p]
		switch {
		case b.absent && !absent:
			changed = append(changed, p+": absent before the test, made by it")
		case !b.absent && absent:
			changed = append(changed, p+": there before the test, removed by it")
		case !b.absent && b.digest != digest:
			changed = append(changed, p+": there before the test, its content changed")
		}
	}
	if len(changed) > 0 {
		t.Fatalf("the test wrote under the repository root (openspec add-test-strategy, task 4.6):\n  %s",
			strings.Join(changed, "\n  "))
	}
}

// stateOf reports p's digest, or that it is absent.
func stateOf(p string) (string, bool, error) {
	if _, err := os.Lstat(p); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", true, nil
		}
		return "", false, err
	}
	d, err := digestPath(p)
	if err != nil {
		return "", false, err
	}
	return d, false, nil
}

// digestPath digests what p holds into one sha256: a file's bytes, a
// symlink's target, or a directory's whole tree (every entry's path relative
// to p, its mode and its bytes, in WalkDir's lexical order), so a file
// added, removed or rewritten below it changes the digest.
func digestPath(p string) (string, error) {
	h := sha256.New()
	err := filepath.WalkDir(p, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		fi, err := d.Info()
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(p, path)
		if err != nil {
			return err
		}
		_, _ = fmt.Fprintf(h, "%s %v\n", rel, fi.Mode()) // hash.Hash never fails; the discard is errcheck's
		switch {
		case fi.Mode()&os.ModeSymlink != 0:
			target, err := os.Readlink(path)
			if err != nil {
				return err
			}
			_, _ = fmt.Fprintf(h, "-> %s\n", target)
		case fi.Mode().IsRegular():
			f, err := os.Open(path) //nolint:gosec // G304: the harness's own path, under the repository root the test resolved
			if err != nil {
				return err
			}
			if _, err := io.Copy(h, f); err != nil {
				_ = f.Close()
				return err
			}
			if err := f.Close(); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// scratchGitRepo makes a scratch git repository named name under the test's
// temp directory: a NAMED directory (a t.TempDir() path ends in a number, and
// the repository's name is the project the discovery must find), `git
// init`-ed so the git fallback resolves it from whatever process stands in
// it. The test process does not chdir; t.TempDir's cleanup removes it.
func scratchGitRepo(t *testing.T, name string) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	repo := filepath.Join(t.TempDir(), name)
	if err := os.MkdirAll(repo, 0o750); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"git", "init", "-q"},
		{"git", "config", "user.email", "t@example.com"},
		{"git", "config", "user.name", "t"},
	} {
		cmd := exec.Command(args[0], args[1:]...) //nolint:gosec // G204: the suite's own command: git, from this helper's constant table (init, config), run in the test's scratch repository (fix-lint-gosec, R-LG-6)
		cmd.Dir = repo
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %v: %s", args, err, out)
		}
	}
	return repo
}

// TestE2ERunAutodiscovery (the flagship): the dogfood suite runs through
// `testo run` with NO --project and NO --results-dir inside a git repo:
// the project comes from the git repo name (slugified), the results dir
// is the hidden, nested .allure-results the adapter writes below the
// [cli] discovery_root, and the [cli] env_file rides the testrun as
// properties plus {VERSION} in the ref template.
//
// WHERE IT STANDS (task 4.6): in a scratch git repository of its own
// (scratchGitRepo), never in the repository root, where it used to write
// its two files and remove build/. The wrapped command reaches the module
// by `go -C <repository root>`, so it compiles the repository while standing
// in the scratch; the allure output is absolute, under the scratch
// repository. The LAST step is the root's guard.
func TestE2ERunAutodiscovery(t *testing.T) {
	root := repoRoot(t)
	before := snapshotRoot(t, root)
	base := startE2EServer(t)
	bin := testoramaBin(t)
	scratch := scratchGitRepo(t, "autodisc-scratch")
	expectedProject := commands.Slugify(filepath.Base(scratch))
	wantDir := filepath.Join(scratch, "build", "e2e-autodiscovery", ".allure-results")

	// [cli] settings the scratch repository holds: discovery rooted at
	// build/, env file with a version key. NO project: the git fallback must
	// win. Both files live under the temp directory, which t.TempDir's
	// cleanup removes with the repository.
	cfgPath := filepath.Join(scratch, "testorama.toml")
	if err := os.WriteFile(cfgPath, []byte(
		"# e2e: add-run-autodiscovery scratch config\n[cli]\ndiscovery_root = \"build\"\nenv_file = \".testo-e2e.env\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	envPath := filepath.Join(scratch, ".testo-e2e.env")
	if err := os.WriteFile(envPath, []byte("VERSION=1.2.3\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	// The module is reached by `go -C`, so the command compiles the
	// repository while standing in the scratch. Pre-warm the go test
	// compile cache so the 60s discovery budget is spent on the suite, not
	// on building the test binary. Dogfood mode off for the pre-warm,
	// whatever the shell holds: the compile is the same, and an inert run
	// writes no result file into the module's tree.
	prewarm := exec.Command("go", "-C", root, "test", "./internal/dogfood/", "-run", "TestDogfoodAdapter", "-count=1") //nolint:gosec // G204: the Go toolchain over this repository's own sources, pre-warming the compile cache for the test it wraps (fix-lint-gosec, R-LG-6)
	prewarm.Dir = scratch
	prewarm.Env = append(os.Environ(), "TESTORAMA_DOGFOOD=0")
	if out, err := prewarm.CombinedOutput(); err != nil {
		t.Fatalf("pre-warm go test: %v: %s", err, out)
	}

	// The zero-config invocation: no -p, no -d, from inside the scratch
	// repository. The wrapped command is the dogfood suite with allure
	// output aimed, by an absolute path, at the hidden nested dir under the
	// scratch repository's build/.
	var out strings.Builder
	cmd := exec.Command(bin, "run", //nolint:gosec // G204: the suite's own binary under test (testoramaBin: this package built once into a temp dir), run with the harness's own arguments (fix-lint-gosec, R-LG-6)
		"-a", base, "-R", "e2e-auto-{VERSION}", "--format", "json", "--",
		"go", "-C", root, "test", "./internal/dogfood/", "-run", "TestDogfoodAdapter", "-count=1")
	cmd.Dir = scratch
	cmd.Env = append(cleanTestoramaEnv(),
		"TESTORAMA_DOGFOOD=1",
		"ALLURE_OUTPUT_PATH="+filepath.Join(scratch, "build", "e2e-autodiscovery"),
		"ALLURE_OUTPUT_FOLDER=.allure-results",
	)
	cmd.Stdout = &out
	cmd.Stderr = &out
	runErr := cmd.Run()

	if runErr != nil {
		t.Fatalf("testo run: %v\noutput:\n%s", runErr, out.String())
	}
	// The discovered project is named in the output (spec scenario).
	if !strings.Contains(out.String(), expectedProject) {
		t.Fatalf("output must name the discovered project %q:\n%s", expectedProject, out.String())
	}
	// The hidden nested dir latched (spec scenario: dot-dir, two levels
	// below the discovery root).
	if !strings.Contains(out.String(), wantDir) {
		t.Fatalf("output must show the latched dir %q:\n%s", wantDir, out.String())
	}

	// REST: the testrun exists under the slugified repo project, the ref
	// template expanded from the env file, the env entries ride as
	// properties, and the dogfood results landed.
	final := e2eWaitTestRun(t, base, expectedProject, "e2e-auto-1.2.3",
		func(l e2eTestRunItem) bool { return l.Lifecycle == "finished" }, 30*time.Second)
	if final.Counts.Total == 0 {
		t.Fatalf("no results uploaded from the discovered dir: %+v", final)
	}
	// File-sourced properties (environment.properties) surface through the
	// project properties endpoint and the property FILTER — the value is
	// proven by the filter matching THIS testrun (testrun detail exposes
	// only executor-sourced properties).
	e2eAssertProjectHasKey(t, base, expectedProject, "VERSION")
	e2eAssertProjectHasKey(t, base, expectedProject, "ci.exit_code")
	if !e2eFilterMatchesRun(t, base, expectedProject, "VERSION==1.2.3", final.ID) {
		t.Fatal("env-file property VERSION=1.2.3 did not land on the testrun (filter miss)")
	}
	if !e2eFilterMatchesRun(t, base, expectedProject, "ci.exit_code==0", final.ID) {
		t.Fatal("ci.exit_code=0 did not land on the testrun (filter miss)")
	}

	// LAST (task 4.6's oracle): the repository root is as it was before the
	// test acted.
	assertRootUnchanged(t, before)
}

// cleanTestoramaEnv strips the resolution inputs from the environment so
// the e2e controls every precedence layer.
func cleanTestoramaEnv() []string {
	var out []string
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "TESTORAMA_PROJECT=") || strings.HasPrefix(kv, "TESTORAMA_API_URL=") {
			continue
		}
		out = append(out, kv)
	}
	return out
}

// e2eAssertProjectHasKey asserts the project properties endpoint
// (where `testo properties` reads) carries a key.
func e2eAssertProjectHasKey(t *testing.T, base, project, key string) {
	t.Helper()
	resp, err := http.Get(base + "/api/v1/projects/" + project + "/properties")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var doc struct {
		Data []struct {
			Key string `json:"key"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&doc); err != nil {
		t.Fatal(err)
	}
	for _, p := range doc.Data {
		if p.Key == key {
			return
		}
	}
	t.Fatalf("property key %q missing from project %s", key, project)
}

// e2eFilterMatchesRun reports whether the RSQL testrun-property filter
// matches exactly this testrun — proving the key AND the value landed.
func e2eFilterMatchesRun(t *testing.T, base, project, filter, runID string) bool {
	t.Helper()
	u := base + "/api/v1/projects/" + project + "/testruns?limit=50&filter=" + url.QueryEscape(filter)
	resp, err := http.Get(u) //nolint:gosec // G107: the test's own server URL, started by the harness and passed in (fix-lint-gosec, R-LG-6)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var list struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&list); err != nil {
		t.Fatal(err)
	}
	for _, r := range list.Data {
		if r.ID == runID {
			return true
		}
	}
	return false
}

// TestE2EUploadRefusesGuess (spec scenario): upload with no -p, no
// settings, inside a git repo — exits non-zero asking for --project.
// --project- explicitly opts in (then the failure is the unreachable
// server, not the refusal).
func TestE2EUploadRefusesGuess(t *testing.T) {
	bin := testoramaBin(t)
	// The fixture helper reads from a cwd-relative testdata path — write
	// it BEFORE chdir-ing into the scratch git repo.
	dir := t.TempDir()
	e2eWriteFixture(t, dir, "00-login-passed-result.json")
	gitDirRepo(t, "Guess_Repo")

	out, err := exec.Command(bin, "upload", //nolint:gosec // G204: the suite's own binary under test (testoramaBin: this package built once into a temp dir), run with the harness's own arguments (fix-lint-gosec, R-LG-6)
		"-a", "http://127.0.0.1:1", "-R", "refuse#1", "-d", dir).CombinedOutput()
	if err == nil {
		t.Fatalf("upload must refuse the guess, got success:\n%s", out)
	}
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) || exitErr.ExitCode() == 0 {
		t.Fatalf("upload must exit non-zero, got %v", err)
	}
	combined := string(out)
	if !strings.Contains(combined, "--project") {
		t.Fatalf("refusal must ask for --project:\n%s", combined)
	}
	if !strings.Contains(combined, "Guess_Repo") || !strings.Contains(combined, "guess-repo") {
		t.Fatalf("refusal must name the repo and the slug it would use:\n%s", combined)
	}

	// --project- opts in: the refusal is gone; the (unreachable) server
	// is what fails now — exit 2, no "refusing" line.
	out2, err2 := exec.Command(bin, "upload", "--project-", //nolint:gosec // G204: the suite's own binary under test (testoramaBin: this package built once into a temp dir), run with the harness's own arguments (fix-lint-gosec, R-LG-6)
		"-a", "http://127.0.0.1:1", "-R", "refuse#1", "-d", dir).CombinedOutput()
	if err2 == nil {
		t.Fatalf("unreachable server must fail the upload:\n%s", out2)
	}
	var ee *exec.ExitError
	if !errors.As(err2, &ee) || ee.ExitCode() != 2 {
		t.Fatalf("server-unreachable exit code = %v, want 2:\n%s", err2, out2)
	}
	if strings.Contains(string(out2), "refusing") {
		t.Fatalf("--project- must clear the refusal:\n%s", out2)
	}
}

// TestE2EInitRoundTrip: init writes the starter file, the loader
// validates it (config export parses), and serve boots from it.
func TestE2EInitRoundTrip(t *testing.T) {
	bin := testoramaBin(t)
	dir := t.TempDir()

	// init writes the starter config into the working directory.
	initRun := exec.Command(bin, "init") //nolint:gosec // G204: the suite's own binary under test (testoramaBin: this package built once into a temp dir), run with the harness's own arguments (fix-lint-gosec, R-LG-6)
	initRun.Dir = dir
	if out, err := initRun.CombinedOutput(); err != nil {
		t.Fatalf("init: %v\n%s", err, out)
	}
	cfgPath := filepath.Join(dir, "testorama.toml")
	if _, err := os.Stat(cfgPath); err != nil {
		t.Fatalf("init did not write the starter config: %v", err)
	}

	// Validate parses: config export reads the file through the loader.
	if out, err := exec.Command(bin, "--config", cfgPath, "config", "export", "--format", "toml").CombinedOutput(); err != nil { //nolint:gosec // G204: the suite's own binary under test (testoramaBin) with the test's own scratch config path and constant arguments (fix-lint-gosec, R-LG-6)
		t.Fatalf("config export must parse the starter file: %v\n%s", err, out)
	}

	// serve accepts: boot the real server from the starter file (scratch
	// DB/storage via env — env wins over the file, the layering contract)
	// and wait for health.
	port := freePort(t)
	serve := newE2EProc(bin, "--config", cfgPath, "serve", "--addr", "127.0.0.1:"+strconv.Itoa(port))
	serve.cmd.Env = append(cleanTestoramaEnv(),
		"TESTORAMA_DB=sqlite://"+filepath.Join(dir, "db.sqlite"),
		"TESTORAMA_STORAGE=fs://"+filepath.Join(dir, "store"),
		"TESTORAMA_DISK_CAP=1",
	)
	var logs strings.Builder
	serve.cmd.Stdout = &logs
	serve.cmd.Stderr = &logs
	// The server's cleanup is the helper's (design 6.1; at HEAD: the terminate
	// signal and one unbounded Wait): the group is ended and the one Wait
	// observed.
	serve.start(t)
	base := "http://127.0.0.1:" + strconv.Itoa(port)
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		resp, err := http.Get(base + "/api/v1/health")
		if err == nil {
			_, _ = io.Copy(io.Discard, resp.Body)
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return // serve accepted the starter config
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("serve never became healthy on the starter config; logs:\n%s", logs.String())
}

// gitDirRepo mirrors commands' discovery-test helper: a scratch git
// repo named name, with the test process chdir-ed INTO it (the git
// fallback discovery resolves from cwd).
func gitDirRepo(t *testing.T, name string) string {
	t.Helper()
	repo := scratchGitRepo(t, name)
	oldWD, _ := os.Getwd()
	t.Cleanup(func() { _ = os.Chdir(oldWD) })
	if err := os.Chdir(repo); err != nil {
		t.Fatal(err)
	}
	return repo
}
