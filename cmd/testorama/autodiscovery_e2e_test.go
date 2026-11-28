package main

// autodiscovery_e2e_test.go — real-binary e2e for add-config-ux +
// add-run-autodiscovery: the zero-config `testo run` (TESTORAMA_DOGFOOD
// demo suite through a real server, NO -p and NO -d inside the git repo
// dir, [cli] settings carrying discovery_root + env_file), upload's
// refusal of the project guess, and the init round-trip (init → validate
// parses → serve accepts).

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/commands"
)

// repoRoot resolves the worktree root (the e2e runs inside it — a real
// git repo, which is exactly what project autodiscovery keys on).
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

// TestE2ERunAutodiscovery (the flagship): the dogfood suite runs through
// `testo run` with NO --project and NO --results-dir inside the repo —
// the project comes from the git repo name (slugified), the results dir
// is the hidden, nested .allure-results the adapter writes below the
// [cli] discovery_root, and the [cli] env_file rides the testrun as
// properties plus {VERSION} in the ref template.
func TestE2ERunAutodiscovery(t *testing.T) {
	base := startE2EServer(t)
	bin := testoramaBin(t)
	root := repoRoot(t)
	expectedProject := commands.Slugify(filepath.Base(root))
	wantDir := filepath.Join(root, "build", "e2e-autodiscovery", ".allure-results")

	// [cli] settings the repo commits: discovery rooted at build/, env
	// file with a version key. NO project — the git fallback must win.
	cfgPath := filepath.Join(root, "testorama.toml")
	if err := os.WriteFile(cfgPath, []byte(
		"# e2e: add-run-autodiscovery scratch config (removed by the test)\n[cli]\ndiscovery_root = \"build\"\nenv_file = \".testo-e2e.env\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	envPath := filepath.Join(root, ".testo-e2e.env")
	if err := os.WriteFile(envPath, []byte("VERSION=1.2.3\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = os.Remove(cfgPath)
		_ = os.Remove(envPath)
		_ = os.RemoveAll(filepath.Join(root, "build"))
	})

	// Pre-warm the go test compile cache so the 60s discovery budget is
	// spent on the suite, not on building the test binary.
	prewarm := exec.Command("go", "test", "./internal/dogfood/", "-run", "TestDogfoodAdapter", "-count=1")
	prewarm.Dir = root
	if out, err := prewarm.CombinedOutput(); err != nil {
		t.Fatalf("pre-warm go test: %v: %s", err, out)
	}

	// The zero-config invocation: no -p, no -d. The wrapped command is
	// the dogfood suite with allure output aimed at the hidden nested dir.
	var out strings.Builder
	cmd := exec.Command(bin, "run",
		"-a", base, "-R", "e2e-auto-{VERSION}", "--format", "json", "--",
		"go", "test", "./internal/dogfood/", "-run", "TestDogfoodAdapter", "-count=1")
	cmd.Dir = root
	cmd.Env = append(cleanTestoramaEnv(),
		"TESTORAMA_DOGFOOD=1",
		"ALLURE_OUTPUT_PATH="+filepath.Join(root, "build", "e2e-autodiscovery"),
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
	resp, err := http.Get(base + "/api/v1/projects/" + project + "/properties") //nolint:noctx — e2e probe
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
	resp, err := http.Get(u) //nolint:noctx — e2e probe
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

	out, err := exec.Command(bin, "upload",
		"-a", "http://127.0.0.1:1", "-R", "refuse#1", "-d", dir).CombinedOutput()
	if err == nil {
		t.Fatalf("upload must refuse the guess, got success:\n%s", out)
	}
	if exitErr, ok := err.(*exec.ExitError); !ok || exitErr.ExitCode() == 0 {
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
	out2, err2 := exec.Command(bin, "upload", "--project-",
		"-a", "http://127.0.0.1:1", "-R", "refuse#1", "-d", dir).CombinedOutput()
	if err2 == nil {
		t.Fatalf("unreachable server must fail the upload:\n%s", out2)
	}
	if ee, ok := err2.(*exec.ExitError); !ok || ee.ExitCode() != 2 {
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
	initRun := exec.Command(bin, "init") //nolint:noctx — e2e
	initRun.Dir = dir
	if out, err := initRun.CombinedOutput(); err != nil {
		t.Fatalf("init: %v\n%s", err, out)
	}
	cfgPath := filepath.Join(dir, "testorama.toml")
	if _, err := os.Stat(cfgPath); err != nil {
		t.Fatalf("init did not write the starter config: %v", err)
	}

	// Validate parses: config export reads the file through the loader.
	if out, err := exec.Command(bin, "--config", cfgPath, "config", "export", "--format", "toml").CombinedOutput(); err != nil { //nolint:noctx — e2e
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
		resp, err := http.Get(base + "/api/v1/health") //nolint:noctx — probe loop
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
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	parent := t.TempDir()
	repo := filepath.Join(parent, name)
	if err := os.MkdirAll(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"git", "init", "-q"},
		{"git", "config", "user.email", "t@example.com"},
		{"git", "config", "user.name", "t"},
	} {
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Dir = repo
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %v: %s", args, err, out)
		}
	}
	oldWD, _ := os.Getwd()
	t.Cleanup(func() { _ = os.Chdir(oldWD) })
	if err := os.Chdir(repo); err != nil {
		t.Fatal(err)
	}
	return repo
}
