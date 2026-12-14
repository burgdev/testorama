package main

// thin_test.go — the thin-client specs (openspec add-thin-client): the
// testo-client binary registers ONLY run/watch/upload/version/help
// (+ the `testo run` hidden alias) with flags identical to the fat
// binary — verified by diffing the three commands' flag surfaces
// between BOTH binaries — refuses everything else with usage exit 2,
// refuses URL sources (fat-binary feature), carries zero charm/server/
// db packages (the go list gate), and actually uploads through the
// public API (the CI lane works end to end in the nostyle build).

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/burgdev/testorama/internal/commands"
	"github.com/burgdev/testorama/internal/version"
)

// thinBin builds the real thin binary once per test run (nostyle tag —
// the exact shape `just build thin` and goreleaser ship).
func thinBin(t *testing.T) string {
	t.Helper()
	var once sync.Once
	var bin, errText string
	once.Do(func() {
		dir, err := os.MkdirTemp("", "testo-client-bin-")
		if err != nil {
			errText = err.Error()
			return
		}
		bin = filepath.Join(dir, "testo-client")
		out, err := exec.Command("go", "build", "-tags", "nostyle", "-o", bin, ".").CombinedOutput() //nolint:gosec // G204: the suite's own command, go build of this repository's cmd/testo-client into the test's temp dir: every argument a constant or the test's own path (fix-lint-gosec, R-LG-6)
		if err != nil {
			errText = fmt.Sprintf("go build: %v: %s", err, out)
		}
	})
	if errText != "" {
		t.Fatalf("build thin binary: %s", errText)
	}
	return bin
}

// fatBin builds the fat binary for the flag-surface comparison.
func fatBin(t *testing.T) string {
	t.Helper()
	var once sync.Once
	var bin, errText string
	once.Do(func() {
		dir, err := os.MkdirTemp("", "testorama-fat-bin-")
		if err != nil {
			errText = err.Error()
			return
		}
		bin = filepath.Join(dir, "testorama")
		out, err := exec.Command("go", "build", "-o", bin, "../testorama").CombinedOutput() //nolint:gosec // G204: the suite's own command, go build of this repository's cmd/testorama into the test's temp dir: every argument a constant or the test's own path (fix-lint-gosec, R-LG-6)
		if err != nil {
			errText = fmt.Sprintf("go build: %v: %s", err, out)
		}
	})
	if errText != "" {
		t.Fatalf("build fat binary: %s", errText)
	}
	return bin
}

// run executes bin with args and returns stdout, stderr, exit code.
func run(t *testing.T, bin string, args ...string) (string, string, int) {
	t.Helper()
	cmd := exec.Command(bin, args...) //nolint:gosec // G204: the binary the suite built itself (bin) and the test's own arguments (fix-lint-gosec, R-LG-6)
	var stdout, stderr strings.Builder
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	code := 0
	var ee *exec.ExitError
	if errors.As(err, &ee) { // exec.Cmd.Wait answers the ExitError bare (exec.go)
		code = ee.ExitCode()
	} else if err != nil {
		t.Fatalf("run %v: %v", args, err)
	}
	return stdout.String(), stderr.String(), code
}

// flagNames extracts the long flag names from a -h page (pflag's
// aligned "-s, --long value" lines).
func flagNames(t *testing.T, help string) []string {
	t.Helper()
	re := regexp.MustCompile(`--([a-z][a-z0-9-]+)`)
	seen := map[string]bool{}
	for _, m := range re.FindAllStringSubmatch(help, -1) {
		seen[m[1]] = true
	}
	out := make([]string, 0, len(seen))
	for k := range seen {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// TestThinFlagSurfaceMatchesFat: the pinned scenario — run/watch/upload
// carry IDENTICAL flags in both binaries (they are one implementation;
// this pins the registration against surface drift).
func TestThinFlagSurfaceMatchesFat(t *testing.T) {
	thin, fat := thinBin(t), fatBin(t)
	for _, cmdName := range []string{"run", "watch", "upload"} {
		thinOut, _, thinCode := run(t, thin, cmdName, "--help")
		fatOut, _, fatCode := run(t, fat, cmdName, "--help")
		if thinCode != 0 || fatCode != 0 {
			t.Fatalf("%s --help: thin exit %d, fat exit %d", cmdName, thinCode, fatCode)
		}
		thinFlags, fatFlags := flagNames(t, thinOut), flagNames(t, fatOut)
		if strings.Join(thinFlags, ",") != strings.Join(fatFlags, ",") {
			t.Errorf("%s flag surface drift:\n  thin: %v\n  fat:  %v", cmdName, thinFlags, fatFlags)
		}
	}
}

// TestThinHelpAndVersion: help/version exit 0; version matches the
// module's version string (same package as the fat binary).
func TestThinHelpAndVersion(t *testing.T) {
	bin := thinBin(t)
	for _, args := range [][]string{{"--help"}, {"-h"}, {"help"}} {
		_, stderr, code := run(t, bin, args...)
		if code != 0 {
			t.Fatalf("%v: exit %d, want 0", args, code)
		}
		for _, want := range []string{"run", "watch", "upload", "version"} {
			if !strings.Contains(stderr, want) {
				t.Errorf("%v: usage missing %q:\n%s", args, want, stderr)
			}
		}
	}
	out, _, code := run(t, bin, "version")
	if code != 0 || strings.TrimSpace(out) == "" {
		t.Fatalf("version: exit %d out %q", code, out)
	}
	// Parity: both binaries report the same version (same module, same
	// build info basis). The in-test version.String() carries no build
	// info, so the pinned comparison is thin == fat.
	fatOut, _, _ := run(t, fatBin(t), "version")
	if strings.TrimSpace(out) != strings.TrimSpace(fatOut) {
		t.Fatalf("version drift: thin %q fat %q", out, fatOut)
	}
	// --version keeps printing the version; -v belongs to the verbosity
	// ladder since add-cli-verbosity — a bare -v is a flag with no
	// command: usage error (exit 2), never the version output.
	if out2, _, code := run(t, bin, "--version"); code != 0 || strings.TrimSpace(out2) != strings.TrimSpace(out) {
		t.Fatalf("--version: exit %d out %q", code, out2)
	}
	if out2, _, code := run(t, bin, "-v"); code != 2 || strings.TrimSpace(out2) == strings.TrimSpace(out) {
		t.Fatalf("-v is verbosity now: exit %d out %q (want usage 2, not the version)", code, out2)
	}
}

// TestThinRefusesEverythingElse: the non-client surfaces are usage
// errors (exit 2) pointing at the fat binary — including inside the
// `testo` alias (the query family is fat-only).
func TestThinRefusesEverythingElse(t *testing.T) {
	bin := thinBin(t)
	for _, sub := range []string{
		"serve", "mcp", "admin", "config", "init", "set",
		"test", "defect", "triage", "testruns", "testrun", "testcases",
		"case", "properties", "defects", "mute", "unmute",
		"migrate", "doctor", "reconcile", "openapi", "job", "no-such-cmd",
	} {
		_, stderr, code := run(t, bin, sub)
		if code != 2 {
			t.Errorf("%s: exit %d, want 2 (stderr %q)", sub, code, stderr)
		}
		if !strings.Contains(stderr, "unknown subcommand") {
			t.Errorf("%s: stderr must name the refusal:\n%s", sub, stderr)
		}
	}
	// `testo run` IS the thin surface (hidden alias, fat parity)…
	if _, _, code := run(t, bin, "testo", "run", "--help"); code != 0 {
		t.Errorf("testo run --help: exit %d, want 0", code)
	}
	// …and every other `testo <sub>` is refused the same way.
	_, stderr, code := run(t, bin, "testo", "testruns")
	if code != 2 || !strings.Contains(stderr, "unknown subcommand") {
		t.Errorf("testo testruns: exit %d, want 2 + refusal (stderr %q)", code, stderr)
	}
	if _, stderr, code := run(t, bin, "testo"); code != 2 || !strings.Contains(stderr, "need a subcommand") {
		t.Errorf("testo: exit %d, want 2 + need-a-subcommand (stderr %q)", code, stderr)
	}
}

// TestThinURLSourceRefused: URL sources are a fat-binary feature (the
// importfmt registry); the thin build refuses the FEATURE with a usage
// error after parsing the identical flag surface.
func TestThinURLSourceRefused(t *testing.T) {
	bin := thinBin(t)
	_, stderr, code := run(t, bin, "upload",
		"--api-url", "http://127.0.0.1:1", "--project", "p", "--testrun-ref", "r#1",
		"https://ci.example.test/artifacts/42/allure-results.zip")
	if code != 2 || !strings.Contains(stderr, "full testorama binary") {
		t.Fatalf("URL source: exit %d, want 2 + refusal (stderr:\n%s)", code, stderr)
	}
}

// TestThinNoHeavyDeps: the size-gate companion — the thin main's
// dependency closure contains ZERO charm packages, no server, no
// database, no aws/prometheus/mcp — plain by construction.
func TestThinNoHeavyDeps(t *testing.T) {
	t.Helper()
	out, err := exec.Command("go", "list", "-deps", "-tags", "nostyle", ".").CombinedOutput()
	if err != nil {
		t.Fatalf("go list -deps: %v: %s", err, out)
	}
	for _, banned := range []string{
		"charmbracelet", "bubbletea", "lipgloss",
		"internal/server", "internal/db", "internal/commands/full",
		"internal/ingest", "internal/plugin", "internal/importfmt", "internal/mcp",
		"modernc.org/sqlite", "aws-sdk-go", "prometheus", "tusd", "mark3labs",
	} {
		for _, line := range strings.Split(string(out), "\n") {
			if strings.Contains(line, banned) {
				t.Errorf("thin dependency closure contains %q (%s)", banned, line)
			}
		}
	}
}

// TestThinUploadE2E: the CI lane works end to end in the nostyle build —
// a real upload against a real HTTP server, batch ack on stdout (the
// one-line JSON contract CI parses).
func TestThinUploadE2E(t *testing.T) {
	bin := thinBin(t)
	var gotRef, gotProject string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || !strings.HasSuffix(r.URL.Path, "/uploads") {
			http.Error(w, `{"error":{"code":"not_found"}}`, http.StatusNotFound)
			return
		}
		gotRef = r.Header.Get("X-Testrun-Ref")
		gotProject = strings.Split(r.URL.Path, "/")[4]
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"batchId":"b1","projectId":"`+gotProject+`","testrunId":"t1","externalRef":"`+gotRef+`","lifecycle":"finished","verdict":"passed","counters":{"passed":1,"failed":0,"broken":0,"skipped":0,"unknown":0,"total":1,"flaky":0},"created":true}`)
	}))
	defer srv.Close()

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "00-demo-passed-result.json"), []byte(
		`{"name":"demo","status":"passed","statusDetails":{},"stage":"finished","start":1,"stop":2,"uuid":"u1","historyId":"h1","labels":[{"name":"suite","value":"thin"}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	stdout, stderr, code := run(t, bin, "upload", "--api-url", srv.URL, "--project", "thin-e2e",
		"--testrun-ref", "thin#1", "--results-dir", dir, "--format", "json")
	if code != 0 {
		t.Fatalf("upload: exit %d\nstderr:\n%s", code, stderr)
	}
	var res commands.BatchResult
	if err := json.Unmarshal([]byte(strings.TrimSpace(stdout)), &res); err != nil {
		t.Fatalf("stdout is not one JSON object: %v\n%s", err, stdout)
	}
	if res.TestRunID != "t1" || res.Verdict != "passed" || res.Counts.Passed != 1 {
		t.Fatalf("batch ack: %+v", res)
	}
	if gotRef != "thin#1" || gotProject != "thin-e2e" {
		t.Fatalf("server saw ref=%q project=%q", gotRef, gotProject)
	}
}

// TestThinConfigFlagLaw: the persistent --config flag follows the
// shared law — a valueless --config is an error (exit 1), and a pinned
// file is validated lazily by the loading commands (version does not
// load, exit 0 — fat-binary parity).
func TestThinConfigFlagLaw(t *testing.T) {
	bin := thinBin(t)
	if out, _, code := run(t, bin, "--config", "/nonexistent/testorama.toml", "version"); code != 0 || !strings.HasPrefix(out, "dev-") && !strings.Contains(out, version.String()) {
		t.Fatalf("--config + version: exit %d out %q", code, out)
	}
	_, stderr, code := run(t, bin, "--config")
	if code != 1 || !strings.Contains(stderr, "--config needs a file path") {
		t.Fatalf("valueless --config: exit %d, want 1 + message (stderr %q)", code, stderr)
	}
}
