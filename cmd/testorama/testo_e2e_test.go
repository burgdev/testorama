// testo_e2e_test.go — real-HTTP integration tests for the testo family
// (change add-cli-logging): `testo run` (live upload while the wrapped
// command runs, exit-code finish incl. non-zero), the query family against
// seeded data (--json schemas), mute/unmute + triage actions (side effects
// verified through the API), NO_COLOR output equality, and the 0/1/2 exit
// codes. Same harness as e2e_test.go: the REAL binary against the REAL
// server.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/commands/full"
	"github.com/burgdev/testorama/internal/testutil/wait"
)

const fixtureDir = "../../internal/ingest/testdata/allure2"

// bashScriptFile writes a fixture script to a temp file and returns its
// path — the exec sites then invoke a literal `bash <file>`, never an
// interpolated shell string. The file is read by bash, never executed by
// its path: 0600 is all it needs.
func bashScriptFile(t *testing.T, script string) string {
	t.Helper()
	f := filepath.Join(t.TempDir(), "fixture.sh")
	if err := os.WriteFile(f, []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	return f
}

// testoSeedRun runs `testo run -- <cmd>` to completion and returns its
// output; wantExit >= 0 asserts the propagated child exit code.
func testoSeedRun(t *testing.T, base, project, ref, dir string, script string, wantExit int) string {
	t.Helper()
	bin := testoramaBin(t)
	out := &syncBuf{}
	cmd := exec.Command(bin, "run", //nolint:gosec // G204: the suite's own binary under test (testoramaBin: this package built once into a temp dir), run with the harness's own arguments (fix-lint-gosec, R-LG-6)
		"--api-url", base, "--project", project, "--testrun-ref", ref,
		"--results-dir", dir, "--format", "json",
		"--debounce", "150ms", "--settle", "100ms", "--poll", "250ms",
		"--batch-wait", "800ms", "--", "bash", bashScriptFile(t, script))
	cmd.Stdout, cmd.Stderr = out, out
	err := cmd.Run()
	if wantExit > 0 {
		if err == nil {
			t.Fatalf("testo run: expected exit %d, got 0\noutput:\n%s", wantExit, out.String())
		} else {
			var ee *exec.ExitError
			if !errors.As(err, &ee) || ee.ExitCode() != wantExit {
				t.Fatalf("testo run: expected exit %d, got %v\noutput:\n%s", wantExit, err, out.String())
			}
		}
	} else if err != nil {
		t.Fatalf("testo run: %v\noutput:\n%s", err, out.String())
	}
	return out.String()
}

// The PRIMARY CI lane (task 2c): batches upload LIVE while the wrapped
// command runs, the finish carries the command's exit code (non-zero here),
// and ci.exit_code lands as a filterable testrun property.
func TestE2ETestoRunLiveUploadAndExitCode(t *testing.T) {
	base := startE2EServer(t)
	bin := testoramaBin(t)
	dir := t.TempDir()
	script := fmt.Sprintf(
		`cp %s/00-login-passed-result.json %s/; sleep 2; cp %s/01-checkout-failed-result.json %s/; exit 7`,
		fixtureDir, dir, fixtureDir, dir)

	out := &syncBuf{}
	p := newE2EProc(bin, "run",
		"--api-url", base, "--project", "e2e-run", "--testrun-ref", "run#1",
		"--results-dir", dir, "--format", "json",
		"--debounce", "150ms", "--settle", "100ms", "--poll", "250ms",
		"--batch-wait", "800ms", "--", "bash", bashScriptFile(t, script))
	p.cmd.Stdout, p.cmd.Stderr = out, out
	p.start(t)

	// LIVE upload verified while the command is still running: the first
	// batch lands during the 2s sleep, before any finish could exist.
	live := e2eWaitTestRun(t, base, "e2e-run", "run#1",
		func(l e2eTestRunItem) bool { return l.Lifecycle == "live" && l.Counts.Total == 1 },
		20*time.Second)

	select {
	case err := <-p.exited:
		var ee *exec.ExitError
		if !errors.As(err, &ee) || ee.ExitCode() != 7 {
			t.Fatalf("testo run exit: want code 7, got %v\noutput:\n%s", err, out.String())
		}
	case <-time.After(30 * time.Second):
		t.Fatalf("testo run did not exit\noutput:\n%s", out.String())
	}

	final := e2eWaitTestRun(t, base, "e2e-run", "run#1",
		func(l e2eTestRunItem) bool { return l.Lifecycle == "finished" }, 10*time.Second)
	if final.Counts.Total != 2 || final.Verdict != "failed" {
		t.Fatalf("final testrun state: %+v", final)
	}

	// exit code + duration recorded ON the testrun: environment.properties
	// keys ci.exit_code / ci.duration_ms — file-sourced testrun properties,
	// which surface through the project properties endpoint (where
	// `testo properties` reads; testrun detail exposes only executor-sourced
	// properties).
	resp, err := http.Get(base + "/api/v1/projects/e2e-run/properties")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	var propDoc struct {
		Data []struct {
			Key string `json:"key"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &propDoc); err != nil {
		t.Fatalf("project properties: %v: %s", err, body)
	}
	keys := map[string]bool{}
	for _, p := range propDoc.Data {
		keys[p.Key] = true
	}
	if !keys["ci.exit_code"] || !keys["ci.duration_ms"] {
		t.Fatalf("ci.exit_code/ci.duration_ms missing from testrun properties: %v", keys)
	}
	_ = live // testrun id retained for debugging; properties verified above
	if !strings.Contains(out.String(), `"event":"finish"`) || !strings.Contains(out.String(), `"exitCode":7`) {
		t.Fatalf("missing finish/exit events in output:\n%s", out.String())
	}
}

// The query family against seeded data (task 2b): every command's --json
// output decodes against the documented API schemas and reflects the seed.
func TestE2ETestoQueryFamily(t *testing.T) {
	base := startE2EServer(t)
	bin := testoramaBin(t)
	dir := t.TempDir()
	testoSeedRun(t, base, "e2e-q", "seed#1", dir, fmt.Sprintf(
		`cp %s/00-login-passed-result.json %s/; cp %s/01-checkout-failed-result.json %s/; cp %s/02-checkout-passed-retry-result.json %s/`,
		fixtureDir, dir, fixtureDir, dir, fixtureDir, dir), 0)

	run := func(args ...string) string {
		t.Helper()
		stdout, stderr, err := e2eRun(t, bin, args...)
		if err != nil {
			t.Fatalf("testo %v: %v\nstderr:\n%s", args, err, stderr)
		}
		return stdout
	}

	// testruns [--json]: schema {data:[testrun], page:{…}} + seeded verdict
	var testruns full.TestRunList
	if err := json.Unmarshal([]byte(run("test", "runs", "--api-url", base, "--project", "e2e-q", "--json")), &testruns); err != nil {
		t.Fatalf("testruns --json schema: %v", err)
	}
	if len(testruns.Data) != 1 || testruns.Page.Total != 1 {
		t.Fatalf("testruns: %+v page=%+v", testruns.Data, testruns.Page)
	}
	seeded := testruns.Data[0]
	if seeded.Verdict != "passed" || seeded.Lifecycle != "finished" ||
		seeded.Counts.Total != 2 || seeded.Counts.Flaky != 1 {
		t.Fatalf("seeded testrun: %+v", seeded)
	}
	// raw keys survive verbatim (no re-encoding drift)
	if raw := run("test", "runs", "--api-url", base, "--project", "e2e-q", "--json"); !strings.Contains(raw, `"counters"`) || !strings.Contains(raw, `"externalRef"`) {
		t.Fatalf("testruns --json lost API keys:\n%s", raw)
	}

	// testrun <id> [--results] [--failed-only] — --json passes the API
	// document through verbatim (the envelope shape: {"data": …})
	detail := run("test", "runs", "--api-url", base, "--project", "e2e-q", seeded.ID, "--json")
	var one struct {
		Data full.TestRunFull `json:"data"`
	}
	if err := json.Unmarshal([]byte(detail), &one); err != nil {
		t.Fatalf("testrun --json schema: %v: %s", err, detail)
	}
	if one.Data.ID != seeded.ID || one.Data.Counts.Total != 2 {
		t.Fatalf("testrun detail: %+v", one.Data)
	}
	var comp struct {
		TestRun json.RawMessage `json:"testrun"`
		Results full.ResultList `json:"results"`
	}
	if err := json.Unmarshal([]byte(run("test", "runs", "--api-url", base, "--project", "e2e-q",
		seeded.ID, "--results", "--failed-only", "--json")), &comp); err != nil {
		t.Fatalf("testrun --results --json composite schema: %v", err)
	}
	if len(comp.TestRun) == 0 || len(comp.Results.Data) != 1 || comp.Results.Data[0].Status != "failed" {
		t.Fatalf("testrun --results --failed-only: testrun=%s results=%+v", comp.TestRun, comp.Results.Data)
	}

	// cases [--filter] [--flaky] [--muted]
	var cases full.CaseList
	if err := json.Unmarshal([]byte(run("test", "cases", "--api-url", base, "--project", "e2e-q", "--json")), &cases); err != nil {
		t.Fatalf("cases --json schema: %v", err)
	}
	if len(cases.Data) != 2 || cases.Page.Total != 2 {
		t.Fatalf("cases: %+v", cases.Data)
	}
	var flaky full.CaseList
	if err := json.Unmarshal([]byte(run("test", "cases", "--api-url", base, "--project", "e2e-q", "--flaky", "--json")), &flaky); err != nil {
		t.Fatalf("cases --flaky --json: %v", err)
	}
	if len(flaky.Data) != 1 || !flaky.Data[0].Flaky {
		t.Fatalf("cases --flaky: %+v", flaky.Data)
	}

	// case <name> [--history] — resolve by NAME, verify retry-chain history
	name := flaky.Data[0].Name
	var hist full.ResultList
	histJSON := run("test", "cases", "--api-url", base, "--project", "e2e-q", name, "--history", "--window", "1d", "--json")
	if err := json.Unmarshal([]byte(histJSON), &hist); err != nil {
		t.Fatalf("case --history --json schema: %v: %s", err, histJSON)
	}
	if len(hist.Data) != 2 { // the failed run + its passed retry
		t.Fatalf("case history rows = %d, want 2 (%+v)", len(hist.Data), hist.Data)
	}

	// defects (empty but schema-stable)
	var defects full.DefectList
	if err := json.Unmarshal([]byte(run("defect", "--api-url", base, "--project", "e2e-q", "--json")), &defects); err != nil {
		t.Fatalf("defects --json schema: %v", err)
	}

	// properties [--keys]: the run recorded ci.exit_code as a property
	var props full.PropertyList
	if err := json.Unmarshal([]byte(run("test", "properties", "--api-url", base, "--project", "e2e-q", "--json")), &props); err != nil {
		t.Fatalf("properties --json schema: %v", err)
	}
	found := false
	for _, p := range props.Data {
		if p.Key == "ci.exit_code" {
			found = true
		}
	}
	if !found {
		t.Fatalf("ci.exit_code not in discovered properties: %+v", props.Data)
	}
	if keys := run("test", "properties", "--api-url", base, "--project", "e2e-q", "--keys"); !strings.Contains(keys, "ci.exit_code") {
		t.Fatalf("properties --keys missing ci.exit_code:\n%s", keys)
	}

	// filter passthrough (RSQL) on testruns
	var onlyFailed full.TestRunList
	if err := json.Unmarshal([]byte(run("test", "runs", "--api-url", base, "--project", "e2e-q",
		"--filter", "verdict==failed", "--json")), &onlyFailed); err != nil {
		t.Fatalf("testruns --filter --json: %v", err)
	}
	if len(onlyFailed.Data) != 0 {
		t.Fatalf("verdict==failed should match nothing after the passed seed: %+v", onlyFailed.Data)
	}
}

// mute/unmute and triage actions (task 2b.6/.7): side effects verified
// through the API, not through the CLI's own output.
func TestE2ETestoMuteAndTriage(t *testing.T) {
	base := startE2EServer(t)
	bin := testoramaBin(t)

	// One project for mute/triage-dismiss, one for triage-confirm (a
	// confirmed fingerprint changes the queue for later failures of the
	// same signature — separate projects keep the assertions independent).
	seed := func(project, ref string) string {
		dir := t.TempDir()
		testoSeedRun(t, base, project, ref, dir, fmt.Sprintf(
			`cp %s/01-checkout-failed-result.json %s/`, fixtureDir, dir), 0)
		return dir
	}
	seed("e2e-mute", "m#1")
	seed("e2e-tri1", "t1#1")
	seed("e2e-tri2", "t2#1")

	run := func(args ...string) string {
		t.Helper()
		stdout, stderr, err := e2eRun(t, bin, args...)
		if err != nil {
			t.Fatalf("testo %v: %v\nstderr:\n%s", args, err, stderr)
		}
		return stdout
	}
	apiGet := func(path string, out any) {
		t.Helper()
		resp, err := http.Get(base + path)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != 200 {
			t.Fatalf("GET %s: %d: %s", path, resp.StatusCode, body)
		}
		if err := json.Unmarshal(body, out); err != nil {
			t.Fatalf("GET %s: %v: %s", path, err, body)
		}
	}

	// --- mute / unmute --------------------------------------------------
	var cases full.CaseList
	apiGet("/api/v1/projects/e2e-mute/testcases", &cases)
	if len(cases.Data) != 1 {
		t.Fatalf("mute project cases: %+v", cases.Data)
	}
	target := cases.Data[0]

	run("triage", "mute", "--api-url", base, "--project", "e2e-mute", target.Name,
		"--reason", "flaky infra widget", "--until", "7d")
	var mutes full.MuteList
	apiGet("/api/v1/projects/e2e-mute/mutes?case="+target.ID, &mutes)
	if len(mutes.Data) != 1 || mutes.Data[0].Reason != "flaky infra widget" {
		t.Fatalf("mute side effect: %+v", mutes.Data)
	}
	if until := mutes.Data[0].Until; until < time.Now().Add(6*24*time.Hour).UnixMilli() {
		t.Fatalf("--until 7d not honored: %d", until)
	}
	// cases --muted sees it
	var muted full.CaseList
	if err := json.Unmarshal([]byte(run("test", "cases", "--api-url", base, "--project", "e2e-mute",
		"--muted", "--json")), &muted); err != nil {
		t.Fatalf("cases --muted --json: %v", err)
	}
	if len(muted.Data) != 1 || muted.Data[0].ID != target.ID {
		t.Fatalf("cases --muted: %+v", muted.Data)
	}

	run("triage", "unmute", "--api-url", base, "--project", "e2e-mute", target.Name)
	apiGet("/api/v1/projects/e2e-mute/mutes?case="+target.ID, &mutes)
	if len(mutes.Data) != 0 {
		t.Fatalf("unmute left mutes behind: %+v", mutes.Data)
	}

	// --- triage: queue → dismiss (project 1) ----------------------------
	// Suggestions appear asynchronously (the server's event-outbox
	// consumer drains result.ingested on its own loop) — poll like the
	// server's own it-suite does.
	var queue full.SuggestList
	deadline := time.Now().Add(15 * time.Second)
	for {
		if err := json.Unmarshal([]byte(run("triage", "queue", "--api-url", base, "--project", "e2e-tri1", "--json")), &queue); err != nil {
			t.Fatalf("triage --json schema: %v", err)
		}
		if len(queue.Data) > 0 || time.Now().After(deadline) {
			break
		}
		time.Sleep(250 * time.Millisecond)
	}
	if len(queue.Data) == 0 {
		t.Fatal("triage queue empty after failed seed")
	}
	if queue.Data[0].Kind != "fingerprint" {
		t.Fatalf("expected fingerprint suggestion, got %+v", queue.Data[0])
	}
	run("triage", "dismiss", queue.Data[0].ID, "--api-url", base, "--project", "e2e-tri1")
	var dismissed full.SuggestList
	apiGet("/api/v1/projects/e2e-tri1/triage/queue?state=dismissed", &dismissed)
	if len(dismissed.Data) != 1 || dismissed.Data[0].ID != queue.Data[0].ID {
		t.Fatalf("dismiss side effect: %+v", dismissed.Data)
	}

	// --- triage: confirm (project 2) → defect known + policy mute -------
	var queue2 full.SuggestList
	deadline2 := time.Now().Add(15 * time.Second)
	for {
		if err := json.Unmarshal([]byte(run("triage", "queue", "--api-url", base, "--project", "e2e-tri2", "--json")), &queue2); err != nil {
			t.Fatalf("triage --json (confirm project): %v", err)
		}
		if len(queue2.Data) > 0 || time.Now().After(deadline2) {
			break
		}
		time.Sleep(250 * time.Millisecond)
	}
	if len(queue2.Data) == 0 {
		t.Fatal("confirm-project queue empty")
	}
	run("triage", "confirm", queue2.Data[0].ID, "--note", "e2e confirm", "--api-url", base, "--project", "e2e-tri2")
	var defects full.DefectList
	apiGet("/api/v1/projects/e2e-tri2/defects?state=known", &defects)
	if len(defects.Data) == 0 {
		t.Fatal("confirm created no known defect")
	}
	if defects.Data[0].Occurrences < 1 {
		t.Fatalf("confirmed defect occurrences: %+v", defects.Data[0])
	}
}

// e2eAgeCell is the one cell of `testo test runs` that reads the wall
// clock: the table's last column, rendered by fmtAgo from time.Now() at
// each invocation (internal/commands/full/query.go, testo.go), in whole
// seconds. A data row of the plain table, its age cell captured.
var e2eAgeCell = regexp.MustCompile(`(?m)^(.+[[:space:]]+)([0-9]+[smhd]|\x{2014})[[:space:]]*$`)

// maskAges replaces every data row's age cell with a placeholder and
// counts the cells it replaced (openspec add-test-strategy, task 3.8:
// shape (b), the invariant over the host's clock).
func maskAges(out string) (string, int) {
	return e2eAgeCell.ReplaceAllString(out, "$1<age>"), len(e2eAgeCell.FindAllString(out, -1))
}

// Output discipline: NO_COLOR output is byte-identical to piped output,
// and piped output never contains ANSI escapes (task 3.1).
//
// THE ONE CELL THAT IS NOT INPUT (task 3.8): the age column is the wall
// clock's reading at each invocation, so two invocations a moment apart
// render two ages for the same run by construction. The before run's log
// (the rig, a load of 25) read `0s` piped against `1s` under NO_COLOR,
// every other cell equal. The equality is over everything
// the CLI renders from its input, so the age cell is masked in BOTH
// outputs and the two masked cell counts must agree: a table that lost
// its age column in one mode, or gained a row, still differs. What a
// mode may still do to the age itself is bounded by the escape check on
// both outputs below.
func TestE2ETestoNoColorEquality(t *testing.T) {
	base := startE2EServer(t)
	bin := testoramaBin(t)
	dir := t.TempDir()
	testoSeedRun(t, base, "e2e-nocolor", "nc#1", dir, fmt.Sprintf(
		`cp %s/00-login-passed-result.json %s/; cp %s/01-checkout-failed-result.json %s/`,
		fixtureDir, dir, fixtureDir, dir), 0)

	args := []string{"test", "runs", "--api-url", base, "--project", "e2e-nocolor"}
	plain, stderr, err := e2eRun(t, bin, args...)
	if err != nil {
		t.Fatalf("piped run: %v\n%s", err, stderr)
	}
	noColor, stderr, err := e2eRunEnv(t, append(os.Environ(), "NO_COLOR=1"), bin, args...)
	if err != nil {
		t.Fatalf("NO_COLOR run: %v\n%s", err, stderr)
	}
	plainMasked, plainAges := maskAges(plain)
	noColorMasked, noColorAges := maskAges(noColor)
	if plainAges < 1 {
		t.Fatalf("the runs table shows no age cell to mask (the row shape changed?):\n%s", plain)
	}
	if plainAges != noColorAges {
		t.Fatalf("NO_COLOR renders %d aged rows against %d piped:\n--- piped ---\n%s\n--- NO_COLOR ---\n%s", noColorAges, plainAges, plain, noColor)
	}
	if plainMasked != noColorMasked {
		t.Fatalf("NO_COLOR output differs from piped output (the age cell masked in both):\n--- piped ---\n%s\n--- NO_COLOR ---\n%s", plain, noColor)
	}
	if strings.Contains(plain, "\x1b[") {
		t.Fatalf("piped output contains ANSI escapes:\n%q", plain)
	}
	if strings.Contains(noColor, "\x1b[") {
		t.Fatalf("NO_COLOR output contains ANSI escapes:\n%q", noColor)
	}
	// tables stay greppable: one row mentions the testrun ref and "failed"
	if !strings.Contains(plain, "nc#1") || !strings.Contains(plain, "failed") {
		t.Fatalf("piped table lost the data:\n%s", plain)
	}

	// doctor too: plain == NO_COLOR, no escapes (migrate the scratch DB
	// first: doctor reports gaps, it never migrates)
	docDir := t.TempDir()
	docEnv := append(os.Environ(),
		"TESTORAMA_AUTH=none", "TESTORAMA_ADDR=127.0.0.1:8080",
		"TESTORAMA_DISK_CAP=1",
		"TESTORAMA_DB=sqlite://"+filepath.Join(docDir, "d.db"),
		"TESTORAMA_STORAGE=fs://"+filepath.Join(docDir, "store"))
	if _, stderr, err := e2eRunEnv(t, docEnv, bin, "admin", "migrate"); err != nil {
		t.Fatalf("migrate scratch db: %v\n%s", err, stderr)
	}
	docPlain, _, err := e2eRunEnv(t, docEnv, bin, "admin", "doctor")
	if err != nil {
		t.Fatalf("doctor piped: %v\n%s", err, docPlain)
	}
	docNoColor, _, err := e2eRunEnv(t, append(docEnv, "NO_COLOR=1"), bin, "doctor")
	if err != nil {
		t.Fatalf("doctor NO_COLOR: %v\n%s", err, docNoColor)
	}
	if docPlain != docNoColor || strings.Contains(docPlain, "\x1b[") {
		t.Fatalf("doctor output not plain-stable:\npiped=%q\nnocolor=%q", docPlain, docNoColor)
	}
}

// doctor --json: stable schema {status, checks:[{status,name,detail?}]}
// and exit 0 on a healthy scratch deployment (task 3.1).
func TestE2EDoctorJSONSchema(t *testing.T) {
	bin := testoramaBin(t)
	docDir := t.TempDir()
	env := append(os.Environ(),
		"TESTORAMA_AUTH=none", "TESTORAMA_ADDR=127.0.0.1:8080",
		"TESTORAMA_DISK_CAP=1",
		"TESTORAMA_DB=sqlite://"+filepath.Join(docDir, "d.db"),
		"TESTORAMA_STORAGE=fs://"+filepath.Join(docDir, "store"))
	if _, stderr, err := e2eRunEnv(t, env, bin, "admin", "migrate"); err != nil {
		t.Fatalf("migrate scratch db: %v\n%s", err, stderr)
	}
	stdout, stderr, err := e2eRunEnv(t, env, bin, "admin", "doctor", "--json")
	if err != nil {
		t.Fatalf("doctor --json: %v\n%s\n%s", err, stdout, stderr)
	}
	var doc struct {
		Status string `json:"status"`
		Checks []struct {
			Status string `json:"status"`
			Name   string `json:"name"`
			Detail string `json:"detail"`
		} `json:"checks"`
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(stdout)), &doc); err != nil {
		t.Fatalf("doctor --json schema: %v: %s", err, stdout)
	}
	if doc.Status != "ok" || len(doc.Checks) == 0 {
		t.Fatalf("doctor --json: status=%q checks=%d\n%s", doc.Status, len(doc.Checks), stdout)
	}
	for _, c := range doc.Checks {
		if c.Status == "" || c.Name == "" {
			t.Fatalf("doctor --json check missing status/name: %+v", c)
		}
		if c.Status != "ok" && c.Status != "warn" && c.Status != "fail" {
			t.Fatalf("doctor --json bad check status: %+v", c)
		}
	}
}

// Exit codes (task 2.2/3.1): 2 usage, 1 runtime, 0 success — and testo
// run propagates the wrapped command's code (covered above).
func TestE2ETestoExitCodes(t *testing.T) {
	base := startE2EServer(t)
	bin := testoramaBin(t)
	dir := t.TempDir()
	testoSeedRun(t, base, "e2e-exit", "x#1", dir,
		fmt.Sprintf(`cp %s/00-login-passed-result.json %s/`, fixtureDir, dir), 0)

	exitOf := func(args ...string) int {
		t.Helper()
		cmd := exec.Command(bin, args...) //nolint:gosec // G204: the suite's own binary under test (testoramaBin) with this helper's callers' literal arguments (fix-lint-gosec, R-LG-6)
		cmd.Stdout, cmd.Stderr = io.Discard, io.Discard
		err := cmd.Run()
		if err == nil {
			return 0
		}
		var ee *exec.ExitError
		if !errors.As(err, &ee) {
			t.Fatalf("expected exit error from %v, got %v", args, err)
		}
		return ee.ExitCode()
	}

	if code := exitOf("test", "runs"); code != 2 {
		t.Fatalf("missing --api-url: exit %d, want 2 (usage)", code)
	}
	if code := exitOf("test", "nope"); code != 2 {
		t.Fatalf("unknown subcommand: exit %d, want 2", code)
	}
	if code := exitOf("test", "runs", "--bogus"); code != 2 {
		t.Fatalf("bad flag: exit %d, want 2", code)
	}
	if code := exitOf("test", "runs", "--api-url", "http://127.0.0.1:1",
		"--project", "p", "--timeout", "2s"); code != 1 {
		t.Fatalf("unreachable server: exit %d, want 1", code)
	}
	if code := exitOf("test", "runs", "--api-url", base, "--project", "e2e-exit"); code != 0 {
		t.Fatalf("success: exit %d, want 0", code)
	}

	// The same contract through the HIDDEN aliases (a sample — the full
	// matrix is pinned in TestE2EHiddenAliasMatrix).
	if code := exitOf("testruns"); code != 2 {
		t.Fatalf("legacy testruns, missing --api-url: exit %d, want 2", code)
	}
	if code := exitOf("testo", "testruns", "--bogus"); code != 2 {
		t.Fatalf("legacy testo group, bad flag: exit %d, want 2", code)
	}
	if code := exitOf("defects", "--api-url", base, "--project", "e2e-exit", "--json"); code != 0 {
		t.Fatalf("legacy defects: exit %d, want 0", code)
	}
}

// The wrapped command inherits stdio: its own output streams through
// untouched (the opacity contract).
func TestE2ETestoRunStreamsChildOutput(t *testing.T) {
	base := startE2EServer(t)
	bin := testoramaBin(t)
	out := testoSeedRun(t, base, "e2e-stdout", "so#1", t.TempDir(),
		`echo child-says-hello; exit 0`, -1)
	_ = out // (json progress mode; the echo asserts via the process's own stdout)
	var buf bytes.Buffer
	cmd := exec.Command(bin, "run", //nolint:gosec // G204: the suite's own binary under test (testoramaBin) wrapping a bash script the test wrote into its own temp dir; nosemgrep: dangerous-exec-command, a test-controlled fixture script (fix-lint-gosec, R-LG-6)
		"--api-url", base, "--project", "e2e-stdout", "--testrun-ref", "so#2",
		"--results-dir", t.TempDir(), "--format", "json", "--",
		"bash", bashScriptFile(t, "echo child-says-hello"))
	cmd.Stdout = &buf
	if err := cmd.Run(); err != nil {
		t.Fatalf("testo run: %v", err)
	}
	if !strings.Contains(buf.String(), "child-says-hello") {
		t.Fatalf("child stdout did not stream through:\n%s", buf.String())
	}
}

// SIGTERM mid-run: forwarded to the child, the tail flushes, the testrun
// finishes with the signaled exit code (128+SIGTERM=143).
//
// THE COMMAND IS THE SLEEP (openspec add-test-strategy, task 3.8; the
// after run of 2026-11-28 under the rig had this test red at its 30 s
// bound, the flush landing 30 s after the signal). The fixture used to be
// a shell with `sleep 30` in its foreground; a shell has no SIGTERM trap
// and dies where it stands, and the sleep it leaves behind still holds
// the wrapper's stdio pipes: the wrapper's Wait returns only when they
// close, so its finish was gated on the orphan's whole lifetime (30 s
// less the second or two before the signal) and the test's bound cleared
// it on a quiet box by one to two seconds (three quiet runs at HEAD: 30.5
// to 31.8 s in all). `exec` replaces the shell with the
// sleep, so the forwarded signal reaches the command itself, the pipes
// close with it, and the flush is what is measured. That the wrapper's
// finish waits on a leftover grandchild at all is the CLI's finding
// (routed to its owner with that run), not this test's oracle: the
// contract here is the forwarded signal, the flushed tail and the
// signaled code.
//
// THE BOUND IS TIMED FROM THE SIGNAL AND SITS FAR BELOW 30 S (the fix
// round's finding: the test had no teeth). Its 30 s bound sat just above
// the 30 s an orphaned sleep needs to release the wrapper's pipes, so
// with the shell put back (`; sleep 30`, no `exec`) the test PASSED
// after 32 s on a quiet box: it proved the orphan's lifetime, not the
// finish. The finish is the forwarded signal's own now, bounded at 10 s
// (e2eSigtermFinishBound), and that mutant is red naming the bound.

// e2eSigtermFinishBound bounds `testo run`'s exit after its SIGTERM,
// timed from the signal (law L3). What it proves: the forwarded signal
// ENDED the command and the wrapper's Wait returned with it (the stdio
// pipes closed with the command), the tail flushed and the exit code the
// signal's. quiet box: 226.6 to 226.9 ms over three runs (the tail's
// debounce of 150 ms and settle of 100 ms are the whole of it: the flush
// lands about a quarter of a second after the signal), so declared at
// 250 ms, above the worst reading, times 40: 10 s. Under the rig the
// whole test read about 2.9 s per run in the lane's ten-run after record
// (the first batch's wait included). What it must refuse: a regression
// to a shell that leaves its sleep behind, where the orphan holds the
// pipes for its whole life and the finish reads 28 to 33 s (the review's
// mutant, the `exec` removed: red at this bound's line in 10 s, where
// the 30 s bound passed it after 32). Polled every 10 ms.
var e2eSigtermFinishBound = wait.Bound{
	What:     "testo run exits after SIGTERM, the forwarded signal having ended its command",
	Quiet:    250 * time.Millisecond,
	Multiple: 40,
}

func TestE2ETestoRunSIGTERMGracefulFinish(t *testing.T) {
	base := startE2EServer(t)
	bin := testoramaBin(t)
	dir := t.TempDir()
	out := &syncBuf{}
	p := newE2EProc(bin, "run",
		"--api-url", base, "--project", "e2e-sig", "--testrun-ref", "sig#1",
		"--results-dir", dir, "--format", "json",
		"--debounce", "150ms", "--settle", "100ms", "--poll", "250ms", "--",
		"bash", bashScriptFile(t, fmt.Sprintf(`cp %s/00-login-passed-result.json %s/; exec sleep 30`, fixtureDir, dir)))
	p.cmd.Stdout, p.cmd.Stderr = out, out
	p.start(t)

	// the first batch is live, then SIGTERM the wrapper
	e2eWaitTestRun(t, base, "e2e-sig", "sig#1",
		func(l e2eTestRunItem) bool { return l.Lifecycle == "live" && l.Counts.Total == 1 },
		20*time.Second)
	_ = p.cmd.Process.Signal(syscall.SIGTERM)
	var exitErr error
	wait.For(t, e2eSigtermFinishBound, func() bool {
		select {
		case exitErr = <-p.exited:
			return true
		default:
			return false
		}
	})
	var ee *exec.ExitError
	if !errors.As(exitErr, &ee) || ee.ExitCode() != 143 {
		t.Fatalf("testo run under SIGTERM: want 143, got %v\noutput:\n%s", exitErr, out.String())
	}
	final := e2eWaitTestRun(t, base, "e2e-sig", "sig#1",
		func(l e2eTestRunItem) bool { return l.Lifecycle == "finished" }, 10*time.Second)
	if final.Counts.Total != 1 || final.Verdict != "passed" {
		t.Fatalf("final state after SIGTERM: %+v", final)
	}
}

// TestRun-ref REUSE (review finding #1, end to end): a CI retry running
// `testo run` with the same --testrun-ref must (a) print a reuse notice,
// and (b) supersede attempt 1's ci.exit_code — the re-uploaded
// environment.properties updates the file-sourced property in place, so
// property filters reflect the LAST attempt, not the first.
func TestE2ETestoRunTestRunRefReuseUpdatesExitCode(t *testing.T) {
	base := startE2EServer(t)
	dir := t.TempDir()

	out1 := testoSeedRun(t, base, "e2e-reuse", "retry#1", dir,
		fmt.Sprintf(`cp %s/00-login-passed-result.json %s/; exit 7`, fixtureDir, dir), 7)
	if strings.Contains(out1, `"event":"reuse"`) {
		t.Fatalf("first attempt must not claim reuse:\n%s", out1)
	}

	out2 := testoSeedRun(t, base, "e2e-reuse", "retry#1", dir,
		fmt.Sprintf(`cp %s/00-login-passed-result.json %s/; exit 0`, fixtureDir, dir), 0)
	if !strings.Contains(out2, `"event":"reuse"`) {
		t.Fatalf("retry on the same ref must print the reuse notice:\n%s", out2)
	}

	// The property VALUE is attempt 2's: filterable proof the DO UPDATE
	// landed server-side (ci.exit_code==0 matches, ==7 no longer does).
	countByFilter := func(filter string) int {
		t.Helper()
		resp, err := http.Get(base + "/api/v1/projects/e2e-reuse/testruns?limit=10&filter=" +
			url.QueryEscape(filter))
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var list struct {
			Data []e2eTestRunItem `json:"data"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&list); err != nil {
			t.Fatalf("decode testruns for filter %q: %v", filter, err)
		}
		return len(list.Data)
	}
	if n := countByFilter("ci.exit_code==0"); n != 1 {
		t.Errorf("testruns matching ci.exit_code==0 = %d, want 1 (attempt 2 supersedes attempt 1)", n)
	}
	if n := countByFilter("ci.exit_code==7"); n != 0 {
		t.Errorf("testruns matching ci.exit_code==7 = %d, want 0 (stale attempt-1 value must be gone)", n)
	}
}

// Second-signal abort: a child that IGNORES the forwarded signals must be
// killed immediately by the second Ctrl-C — not after the full --grace
// window (which this test sets to 30s so the grace timer cannot be what
// killed it). The testrun still flushes and finishes with 128+SIGKILL.
func TestE2ETestoRunSecondSignalAbortsGrace(t *testing.T) {
	base := startE2EServer(t)
	bin := testoramaBin(t)
	dir := t.TempDir()
	out := &syncBuf{}
	p := newE2EProc(bin, "run",
		"--api-url", base, "--project", "e2e-sig2", "--testrun-ref", "sig2#1",
		"--results-dir", dir, "--format", "json", "--grace", "30s",
		"--debounce", "150ms", "--settle", "100ms", "--poll", "250ms", "--",
		"bash", bashScriptFile(t, fmt.Sprintf(
			// short-lived sleeps, not one `sleep 30`: the SIGKILLed bash leaves
			// its current sleep orphaned, and an orphan holding the inherited
			// stdio pipes holds the one Wait for its full lifetime (a second at
			// most here; the wait delay bounds a longer one, and the helper's
			// group kill ends any that outlive the test).
			`trap '' TERM INT; cp %s/00-login-passed-result.json %s/; while :; do sleep 1; done`, fixtureDir, dir)))
	p.cmd.Stdout, p.cmd.Stderr = out, out
	p.start(t) // the one Wait is the helper's; its cleanup ends the group and observes

	// first batch live, then TERM (ignored by the child) + a second signal
	e2eWaitTestRun(t, base, "e2e-sig2", "sig2#1",
		func(l e2eTestRunItem) bool { return l.Lifecycle == "live" && l.Counts.Total == 1 },
		20*time.Second)
	_ = p.cmd.Process.Signal(syscall.SIGTERM)
	time.Sleep(300 * time.Millisecond)
	_ = p.cmd.Process.Signal(syscall.SIGINT)

	select {
	case err := <-p.exited:
		var ee *exec.ExitError
		if !errors.As(err, &ee) || ee.ExitCode() != 137 { // 128+SIGKILL
			t.Fatalf("second signal: want exit 137 (SIGKILL), got %v\noutput:\n%s", err, out.String())
		}
	case <-time.After(10 * time.Second):
		t.Fatalf("second signal did not abort the graceful wait (grace=30s)\noutput:\n%s", out.String())
	}
	final := e2eWaitTestRun(t, base, "e2e-sig2", "sig2#1",
		func(l e2eTestRunItem) bool { return l.Lifecycle == "finished" }, 10*time.Second)
	if final.Counts.Total != 1 || final.Verdict != "passed" {
		t.Fatalf("final state after second signal: %+v", final)
	}
}

// --live=false lane: NOTHING uploads while the command runs (the testrun
// sits at zero results mid-run), then one settled batch at the end
// carries the whole directory.
func TestE2ETestoRunLiveFalseLane(t *testing.T) {
	base := startE2EServer(t)
	bin := testoramaBin(t)
	dir := t.TempDir()
	script := fmt.Sprintf(
		`cp %s/00-login-passed-result.json %s/; sleep 2; cp %s/01-checkout-failed-result.json %s/; exit 0`,
		fixtureDir, dir, fixtureDir, dir)

	out := &syncBuf{}
	p := newE2EProc(bin, "run",
		"--api-url", base, "--project", "e2e-nolive", "--testrun-ref", "nl#1",
		"--results-dir", dir, "--format", "json", "--live=false",
		"--debounce", "150ms", "--settle", "100ms", "--poll", "250ms", "--",
		"bash", bashScriptFile(t, script))
	p.cmd.Stdout, p.cmd.Stderr = out, out
	p.start(t) // the one Wait is the helper's; its cleanup ends the group and observes

	// Mid-run: the testrun exists but carries ZERO results (no live lane).
	mid := e2eWaitTestRun(t, base, "e2e-nolive", "nl#1",
		func(l e2eTestRunItem) bool { return l.Lifecycle == "live" }, 15*time.Second)
	if mid.Counts.Total != 0 {
		t.Fatalf("--live=false uploaded mid-run: %+v", mid)
	}

	select {
	case err := <-p.exited:
		if err != nil {
			t.Fatalf("testo run --live=false: %v\noutput:\n%s", err, out.String())
		}
	case <-time.After(30 * time.Second):
		t.Fatalf("testo run --live=false did not exit\noutput:\n%s", out.String())
	}
	final := e2eWaitTestRun(t, base, "e2e-nolive", "nl#1",
		func(l e2eTestRunItem) bool { return l.Lifecycle == "finished" }, 10*time.Second)
	if final.Counts.Total != 2 || final.Verdict != "failed" {
		t.Fatalf("tail batch state: %+v", final)
	}
}

// Server-down-at-finish contract (review follow-up): when the finish
// cannot land after the command ran, testo exits 1 with the error — NOT
// the command's 0. A proxy that 400s only /finish is the deterministic
// stand-in for a dead server at finish time (a real outage retries for
// minutes before the same exit; 400 is non-retryable, so the same code
// path runs in seconds).
func TestE2ETestoRunFinishFailsExitOne(t *testing.T) {
	base := startE2EServer(t)
	bin := testoramaBin(t)
	dir := t.TempDir()

	target, err := url.Parse(base)
	if err != nil {
		t.Fatal(err)
	}
	proxy := httputil.NewSingleHostReverseProxy(target)
	// fix-b4-musts B4-04: strip the forwarding headers at transport
	// time — mode none refuses them, and ReverseProxy appends
	// X-Forwarded-For after the director runs (see e2e_test.go's
	// stripForwardedTransport).
	proxy.Transport = stripForwardedTransport{http.DefaultTransport}
	finFailing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/finish") {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"status":400,"error":"test-injected","message":"server gone"}`))
			return
		}
		proxy.ServeHTTP(w, r)
	}))
	t.Cleanup(finFailing.Close)

	out := &syncBuf{}
	cmd := exec.Command(bin, "run", //nolint:gosec // G204: the suite's own binary under test (testoramaBin) wrapping a bash script the test wrote into its own temp dir; nosemgrep: dangerous-exec-command, a test-controlled fixture script (fix-lint-gosec, R-LG-6)
		"--api-url", finFailing.URL, "--project", "e2e-finfail", "--testrun-ref", "ff#1",
		"--results-dir", dir, "--format", "json",
		"--debounce", "150ms", "--settle", "100ms", "--poll", "250ms", "--",
		"bash", bashScriptFile(t, fmt.Sprintf(`cp %s/00-login-passed-result.json %s/; exit 0`, fixtureDir, dir)))
	cmd.Stdout, cmd.Stderr = out, out
	err = cmd.Run()
	var ee *exec.ExitError
	if !errors.As(err, &ee) || ee.ExitCode() != 1 {
		t.Fatalf("finish failure must exit 1 (not the command's 0), got %v\noutput:\n%s", err, out.String())
	}
	if !strings.Contains(out.String(), "finish failed") {
		t.Fatalf("expected a finish-failure event in output:\n%s", out.String())
	}
}

// TestE2EHiddenAliasMatrix pins the hidden-alias contract (change
// add-cli-restructure): every pre-restructure spelling still dispatches —
// byte-identical --json output against the new group forms — but is absent
// from help. A sample of the matrix; the exit-code paths are pinned in
// TestE2ETestoExitCodes.
func TestE2EHiddenAliasMatrix(t *testing.T) {
	base := startE2EServer(t)
	bin := testoramaBin(t)
	dir := t.TempDir()
	testoSeedRun(t, base, "e2e-alias", "al#1", dir, fmt.Sprintf(
		`cp %s/00-login-passed-result.json %s/; cp %s/01-checkout-failed-result.json %s/`,
		fixtureDir, dir, fixtureDir, dir), 0)

	run := func(args ...string) string {
		t.Helper()
		stdout, stderr, err := e2eRun(t, bin, args...)
		if err != nil {
			t.Fatalf("%v: %v\nstderr:\n%s", args, err, stderr)
		}
		return stdout
	}
	conn := []string{"--api-url", base, "--project", "e2e-alias"}
	mustEq := func(what, a, b string) {
		if a != b {
			t.Fatalf("%s: outputs differ:\n--- new ---\n%s\n--- alias ---\n%s", what, a, b)
		}
	}

	// test runs: new group form == flat spelling == old testo-group path.
	newForm := run(append([]string{"test", "runs", "list", "--json"}, conn...)...)
	flat := run(append([]string{"testruns", "--json"}, conn...)...)
	group := run(append([]string{"testo", "testruns", "--json"}, conn...)...)
	mustEq("test runs list vs testruns", newForm, flat)
	mustEq("test runs list vs testo testruns", newForm, group)

	// defect: new == flat.
	dNew := run(append([]string{"defect", "list", "--json"}, conn...)...)
	dOld := run(append([]string{"defects", "--json"}, conn...)...)
	mustEq("defect list vs defects", dNew, dOld)

	// triage queue: subcommand == old flags-only flat form.
	qNew := run(append([]string{"triage", "queue", "--json"}, conn...)...)
	qOld := run(append([]string{"triage", "--json"}, conn...)...)
	mustEq("triage queue vs triage", qNew, qOld)

	// properties lives under the test group now; the flat word still works.
	pNew := run(append([]string{"test", "properties", "--json"}, conn...)...)
	pOld := run(append([]string{"properties", "--json"}, conn...)...)
	mustEq("test properties vs properties", pNew, pOld)

	// curated short forms parse identically to the long forms.
	long := run(append([]string{"test", "runs", "--filter", "verdict==passed", "--json", "--limit", "5"}, conn...)...)
	short := run(append([]string{"test", "runs", "-f", "verdict==passed", "-j", "-l", "5"}, conn...)...)
	mustEq("--filter/--json/--limit vs -f/-j/-l", long, short)

	// --open on a run prints the report-view URL when piped (no browser).
	var runs full.TestRunList
	if err := json.Unmarshal([]byte(newForm), &runs); err != nil || len(runs.Data) == 0 {
		t.Fatalf("seed decode: %v (%s)", err, newForm)
	}
	opened := run(append([]string{"test", "runs", runs.Data[0].ID, "--open"}, conn...)...)
	if !strings.Contains(opened, "/testruns/"+runs.Data[0].ID+"/report/") {
		t.Fatalf("--open URL wrong: %q", opened)
	}

	// hidden means hidden: the old spellings no longer appear in help.
	help, _, err := e2eRun(t, bin, "--help")
	if err != nil {
		t.Fatal(err)
	}
	for _, gone := range []string{"testruns", "testcases", "defects", "properties", "migrate", "reconcile"} {
		if strings.Contains(help, "\n  "+gone) {
			t.Fatalf("help still advertises the old spelling %q", gone)
		}
	}
}

// TestE2ETestResultsAndDefectDetail covers the two NEW read commands:
// `test results <id>` (scan + --testrun pin + report deep-link) and
// `defect <id>` (links/scopes view). Also exercises `set defect
// <id> --state` through the transition API.
func TestE2ETestResultsAndDefectDetail(t *testing.T) {
	base := startE2EServer(t)
	bin := testoramaBin(t)
	dir := t.TempDir()
	testoSeedRun(t, base, "e2e-res", "rs#1", dir, fmt.Sprintf(
		`cp %s/01-checkout-failed-result.json %s/`, fixtureDir, dir), 0)

	run := func(args ...string) string {
		t.Helper()
		stdout, stderr, err := e2eRun(t, bin, args...)
		if err != nil {
			t.Fatalf("%v: %v\nstderr:\n%s", args, err, stderr)
		}
		return stdout
	}
	conn := []string{"--api-url", base, "--project", "e2e-res"}

	// Grab a result id + its testrun via the API.
	resp, err := http.Get(base + "/api/v1/projects/e2e-res/testruns?limit=1")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	var l full.TestRunList
	if err := json.Unmarshal(body, &l); err != nil || len(l.Data) != 1 {
		t.Fatalf("testruns: %v %s", err, body)
	}
	runID := l.Data[0].ID
	resp, err = http.Get(base + "/api/v1/projects/e2e-res/testruns/" + runID + "/results?limit=10")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ = io.ReadAll(resp.Body)
	var rl full.ResultList
	if err := json.Unmarshal(body, &rl); err != nil || len(rl.Data) == 0 {
		t.Fatalf("results: %v %s", err, body)
	}
	rid := rl.Data[0].ID

	// scan form (found in the most recent run) — json is the verbatim row.
	out := run(append([]string{"test", "results", rid, "--json"}, conn...)...)
	if !strings.Contains(out, `"id":"`+rid+`"`) {
		t.Fatalf("test results --json missing the row: %s", out)
	}
	// pinned form + the TTY render carries the report deep-link. Since
	// add-cli-verbosity the deep-link (a Meta line) prints on STDERR —
	// data on stdout, narration on stderr — so the pin reads the error
	// stream too.
	_, errOut, _ := e2eRun(t, bin, append([]string{"test", "results", rid, "--testrun", runID}, conn...)...)
	if !strings.Contains(errOut, "/testruns/"+runID+"/report/") {
		t.Fatalf("test results render missing report link:\nstderr:\n%s", errOut)
	}
	// unknown id: clear error, exit 1 — exercised via e2eRun err above.
	if _, _, err := e2eRun(t, bin, append([]string{"test", "results", "nope-nope", "--testrun", runID}, conn...)...); err == nil {
		t.Fatal("unknown result id must fail")
	}

	// defect detail + set defect state: confirm a suggestion to create a
	// known defect first (poll like the triage suite).
	var queue full.SuggestList
	deadline := time.Now().Add(15 * time.Second)
	for {
		q := run(append([]string{"triage", "queue", "--json"}, conn...)...)
		if err := json.Unmarshal([]byte(q), &queue); err != nil {
			t.Fatalf("queue json: %v", err)
		}
		if len(queue.Data) > 0 || time.Now().After(deadline) {
			break
		}
		time.Sleep(250 * time.Millisecond)
	}
	if len(queue.Data) == 0 {
		t.Fatal("queue empty — no defect to detail")
	}
	run(append([]string{"triage", "confirm", queue.Data[0].ID, "--note", "e2e"}, conn...)...)

	dl := run(append([]string{"defect", "list", "--json"}, conn...)...)
	var defects full.DefectList
	if err := json.Unmarshal([]byte(dl), &defects); err != nil || len(defects.Data) == 0 {
		t.Fatalf("defect list: %v %s", err, dl)
	}
	detail := run(append([]string{"defect", defects.Data[0].ID, "--json"}, conn...)...)
	if !strings.Contains(detail, `"defect"`) || !strings.Contains(detail, `"links"`) {
		t.Fatalf("defect <id> --json missing envelope keys: %s", detail)
	}
	// set defect --state: known -> invalid (a legal transition).
	run(append([]string{"set", "defect", defects.Data[0].ID, "--state", "invalid", "--note", "e2e close"}, conn...)...)
	dl = run(append([]string{"defect", "list", "--state", "invalid", "--json"}, conn...)...)
	if err := json.Unmarshal([]byte(dl), &defects); err != nil || len(defects.Data) == 0 {
		t.Fatalf("set defect --state invalid did not land: %v %s", err, dl)
	}
}

// The `--` terminator contract (review finding, end to end): everything
// after -- is the wrapped command's argv, byte-identical — even when the
// child spells OUR OWN flags. The child echoes its argv; the assertions
// are (a) the child saw the tokens and (b) the wrapper did NOT steal them
// (the created testrun carries the WRAPPER's title).
func TestE2ETestoRunTerminatorChildArgvVerbatim(t *testing.T) {
	base := startE2EServer(t)
	bin := testoramaBin(t)

	out := &syncBuf{}
	cmd := exec.Command(bin, "run", //nolint:gosec // G204: the suite's own binary under test (testoramaBin) wrapping a bash script the test wrote into its own temp dir; nosemgrep: dangerous-exec-command, a test-controlled fixture script (fix-lint-gosec, R-LG-6)
		"--api-url", base, "--project", "e2e-term", "--testrun-ref", "term#1",
		"--results-dir", t.TempDir(), "--format", "json", "--title", "wrapper-title",
		"--", "bash", bashScriptFile(t, `printf 'child-saw:%s\n' "$@"`),
		"--title", "child-title", "--verbose")
	cmd.Stdout, cmd.Stderr = out, out
	if err := cmd.Run(); err != nil {
		t.Fatalf("testo run: %v\noutput:\n%s", err, out.String())
	}
	for _, want := range []string{"child-saw:--title", "child-saw:child-title", "child-saw:--verbose"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("child did not receive %q verbatim:\n%s", want, out.String())
		}
	}
	// server-side proof the wrapper kept ITS title: --title after the --
	// was the child's, not ours
	run := e2eWaitTestRun(t, base, "e2e-term", "term#1",
		func(l e2eTestRunItem) bool { return l.Lifecycle == "finished" }, 10*time.Second)
	if run.Title != "wrapper-title" {
		t.Fatalf("testrun title = %q, want the wrapper's %q (child --title was stolen)",
			run.Title, "wrapper-title")
	}
}

// The -h law + usage matrix (review findings): every help path exits 0
// and prints usage WITHOUT an error line; usage problems exit 2; no help
// output advertises the old `testorama testo <group>` path (which does
// not dispatch) or an example starting with the bare `testo` word.
func TestE2EHelpAndUsageExitCodes(t *testing.T) {
	bin := testoramaBin(t)
	runExpect := func(wantExit int, args ...string) string {
		t.Helper()
		stdout, stderr, err := e2eRun(t, bin, args...)
		code := 0
		if err != nil {
			var ee *exec.ExitError
			if !errors.As(err, &ee) {
				t.Fatalf("%v: %v", args, err)
			}
			code = ee.ExitCode()
		}
		if code != wantExit {
			t.Fatalf("%v: exit %d, want %d\nstdout:\n%s\nstderr:\n%s", args, code, wantExit, stdout, stderr)
		}
		return stdout + stderr
	}

	help := [][]string{
		{"-h"}, {"--help"}, {"help"}, {"help", "test"}, {"help", "admin"},
		{"run", "-h"}, {"watch", "-h"}, {"upload", "-h"},
		{"test", "-h"}, {"test", "runs", "-h"}, {"test", "runs", "list", "-h"},
		{"test", "cases", "-h"}, {"test", "cases", "list", "-h"},
		{"test", "results", "-h"}, {"test", "properties", "-h"},
		{"defect", "-h"}, {"defect", "list", "-h"},
		{"triage", "-h"}, {"triage", "queue", "-h"}, {"triage", "confirm", "-h"},
		{"triage", "dismiss", "-h"}, {"triage", "mute", "-h"}, {"triage", "unmute", "-h"},
		{"set", "-h"}, {"set", "chart", "-h"}, {"set", "dims", "-h"},
		{"set", "project", "-h"}, {"set", "defect", "-h"},
		{"admin", "-h"}, {"admin", "job", "-h"}, {"admin", "job", "run", "-h"},
		{"admin", "migrate", "-h"}, {"admin", "doctor", "-h"},
		{"admin", "reconcile", "-h"}, {"admin", "openapi", "-h"},
		{"config", "-h"}, {"config", "export", "-h"}, {"config", "import", "-h"},
		{"serve", "-h"},
	}
	for _, args := range help {
		combined := runExpect(0, args...)
		if !strings.Contains(combined, "usage:") {
			t.Fatalf("%v: help output lacks a usage block:\n%s", args, combined)
		}
		if strings.Contains(combined, "pflag: help requested") {
			t.Fatalf("%v: help request surfaced as an error line:\n%s", args, combined)
		}
	}
	runExpect(0, "version")

	usage := [][]string{
		{"bogus"},
		{"test", "nope"},
		{"test", "runs", "--bogus"},
		{"test", "runs", "list", "stray"},  // list runners reject stray positionals
		{"test", "cases", "list", "stray"}, //
		{"defect", "list", "stray"},        //
		{"test", "properties", "stray"},    //
		{"triage", "queue", "stray"},       //
		{"run"},                            // no command after --
		{"admin", "job", "-x"},
		{"config", "bogus"},
		{"config", "import"},
		{"set", "project"},
		{"set", "chart"},
	}
	for _, args := range usage {
		runExpect(2, args...)
	}

	// help never advertises a dead-end invocation: the restructured groups
	// dispatch as `testorama <group> …` — `testorama testo <group> …` and
	// bare-`testo` examples do not run.
	for _, g := range []string{"test", "defect", "triage", "set", "admin"} {
		stdout, _, err := e2eRun(t, bin, g, "-h")
		if err != nil {
			t.Fatalf("%s -h: %v\n%s", g, err, stdout)
		}
		if strings.Contains(stdout, "testorama testo") {
			t.Fatalf("%s -h advertises the non-dispatching 'testorama testo' path:\n%s", g, stdout)
		}
		for _, line := range strings.Split(stdout, "\n") {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "testo ") {
				t.Fatalf("%s -h example starts with the old 'testo' word (not runnable as written): %q", g, trimmed)
			}
		}
	}
}
