package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// fakeStream records invocations and fabricates outcomes: gen steps
// succeed; upload steps write the per-run JSONL with a distinct
// testrunId; failUploadAt makes run k's upload exit non-zero.
type fakeStream struct {
	calls        [][]string
	failUploadAt int // 1-based run whose upload fails
	testRunIDs   map[int]string
}

func (f *fakeStream) call(ctx context.Context, argv []string, opts execOpts) execResult {
	f.calls = append(f.calls, argv)
	if opts.StdoutFile != "" {
		if f.failUploadAt != 0 && strings.HasSuffix(opts.StdoutFile, fmt.Sprintf("-r%d.jsonl", f.failUploadAt)) {
			return execResult{ExitCode: 3, Tail: []string{"upload boom"}}
		}
		k := len(f.calls) / 2 // gen+upload alternate: upload k is call 2k
		id := fmt.Sprintf("01HFAKE%05d", k)
		if f.testRunIDs != nil {
			if want, ok := f.testRunIDs[k]; ok {
				id = want
			}
		}
		// The fake's stdout file: a write that fails fails the test's own
		// read of it below (the gen/upload consumer), so the error is
		// discarded here, where there is no test to fail.
		_ = os.WriteFile(opts.StdoutFile,
			[]byte(fmt.Sprintf("{\"event\":\"project\",\"project\":\"x\"}\n{\"event\":\"testrun\",\"testrunId\":%q}\n", id)), 0o600)
		return execResult{ExitCode: 0}
	}
	return execResult{ExitCode: 0}
}

// fakeDeps builds hermetic deps rooted at dir (a fake repo root).
func fakeDeps(t *testing.T, dir string, stream *fakeStream) (runDeps, func()) {
	t.Helper()
	wd, _ := os.Getwd()
	cleanup := func() {
		if err := os.Chdir(wd); err != nil {
			t.Errorf("restore the cwd %s: %v", wd, err)
		}
	}
	mustChdir(t, dir)
	clock := time.Date(2026, 11, 22, 9, 0, 0, 0, time.Local)
	return runDeps{
		stream:      stream.call,
		now:         func() time.Time { return clock },
		base:        func() string { return "http://127.0.0.1:8671" },
		ensure:      func(ctx context.Context, base string, opts commonOpts) error { return nil },
		statWatcher: func() error { return nil },
	}, cleanup
}

func fakeRepoRoot(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, f := range []string{"justfile", "go.mod"} {
		mustWriteFile(t, filepath.Join(dir, f), []byte("x"))
	}
	mustMkdirAll(t, filepath.Join(dir, "examples"))
	mustMkdirAll(t, filepath.Join(dir, ".demo")) // the JSONL + state live there
	return dir
}

func TestPlanExamplesNative(t *testing.T) {
	var opts commonOpts
	cfg, delegate, err := planExamples([]string{"large", "60", "-s", "probe", "-r", "2"}, &opts)
	if err != nil || delegate != nil {
		t.Fatalf("err=%v delegate=%v", err, delegate)
	}
	if cfg.shape.name != "large" || cfg.num != 60 || cfg.seed != 60 || cfg.series != "probe" || cfg.runs != 2 {
		t.Errorf("cfg = %+v", cfg)
	}
	// huge: positional = results, --seed separate.
	cfg, _, err = planExamples([]string{"huge", "2000", "--series", "nightly", "--runs", "5", "--seed", "9"}, &opts)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.num != 2000 || cfg.seed != 9 || cfg.runs != 5 || cfg.series != "nightly" {
		t.Errorf("cfg = %+v", cfg)
	}
	// Defaults: huge 4000 results seed 1; large seed 42.
	cfg, _, _ = planExamples([]string{"huge"}, &opts)
	if cfg.num != 4000 || cfg.seed != 1 {
		t.Errorf("huge defaults: %+v", cfg)
	}
	cfg, _, _ = planExamples([]string{"large"}, &opts)
	if cfg.num != 42 || cfg.seed != 42 {
		t.Errorf("large defaults: %+v", cfg)
	}
}

func TestPlanExamplesDelegate(t *testing.T) {
	var opts commonOpts
	_, delegate, err := planExamples([]string{"python"}, &opts)
	if err != nil || !reflect.DeepEqual(delegate, []string{"examples", "python"}) {
		t.Fatalf("delegate=%v err=%v", delegate, err)
	}
	_, _, err = planExamples([]string{"python", "-r", "2"}, &opts)
	if err == nil || !strings.Contains(err.Error(), "native shapes") {
		t.Fatalf("runs on a delegate shape must error: %v", err)
	}
	_, _, err = planExamples([]string{"bogus"}, &opts)
	if err == nil {
		t.Fatal("unknown shape must error")
	}
	_, _, err = planExamples(nil, &opts)
	if err == nil {
		t.Fatal("missing shape must error")
	}
}

func TestPlanExamplesSeedConflict(t *testing.T) {
	var opts commonOpts
	_, _, err := planExamples([]string{"large", "60", "--seed", "61"}, &opts)
	if err == nil || !strings.Contains(err.Error(), "not both") {
		t.Fatalf("large positional+seed must conflict: %v", err)
	}
	// huge: positional (results) + --seed is fine.
	if _, _, err := planExamples([]string{"huge", "100", "--seed", "5"}, &opts); err != nil {
		t.Fatalf("huge positional+seed: %v", err)
	}
	_, _, err = planExamples([]string{"large", "zero"}, &opts)
	if err == nil {
		t.Fatal("non-numeric positional must error")
	}
}

func TestSeedForRun(t *testing.T) {
	// huge + series: seed stable, -run k varies (the generator's model).
	cfg := examplesConfig{shape: nativeShapes["huge"], seed: 9, series: "nightly", runs: 3}
	for k, want := range map[int]int64{1: 9, 2: 9, 3: 9} {
		if got := cfg.seedForRun(k); got != want {
			t.Errorf("huge+series run %d seed = %d, want %d", k, got, want)
		}
	}
	// No series: seed + k - 1 (each run its own universe).
	cfg.series = ""
	for k, want := range map[int]int64{1: 9, 2: 10, 3: 11} {
		if got := cfg.seedForRun(k); got != want {
			t.Errorf("huge run %d seed = %d, want %d", k, got, want)
		}
	}
	// large always offsets (no -run concept in generate.mjs).
	lcfg := examplesConfig{shape: nativeShapes["large"], seed: 42, series: "x", runs: 2}
	if got := lcfg.seedForRun(2); got != 43 {
		t.Errorf("large run 2 seed = %d, want 43", got)
	}
}

func TestGenArgv(t *testing.T) {
	var opts commonOpts
	cfg, _, _ := planExamples([]string{"huge", "100", "-s", "n", "--seed", "7"}, &opts)
	argv := cfg.genArgv(2)
	joined := strings.Join(argv, " ")
	for _, want := range []string{"-results 100", "-force -quiet", "-seed 7", "-series n -run 2"} {
		if !strings.Contains(joined, want) {
			t.Errorf("genArgv missing %q: %v", want, argv)
		}
	}
	// Without series: no -run, seed offsets per run.
	cfg, _, _ = planExamples([]string{"huge", "100", "--seed", "7"}, &opts)
	joined = strings.Join(cfg.genArgv(2), " ")
	if strings.Contains(joined, "-run") {
		t.Errorf("-run without series: %v", cfg.genArgv(2))
	}
	if !strings.Contains(joined, "-seed 8") {
		t.Errorf("run 2 seed must offset to 8: %v", cfg.genArgv(2))
	}
	// Passthrough rides last.
	cfg, _, _ = planExamples([]string{"huge", "100", "--", "-flat", "-other"}, &opts)
	joined = strings.Join(cfg.genArgv(1), " ")
	if !strings.HasSuffix(joined, "-flat -other") {
		t.Errorf("passthrough must ride last: %v", cfg.genArgv(1))
	}
	// large: generate.mjs with the per-run seed.
	lcfg, _, _ := planExamples([]string{"large", "60"}, &opts)
	joined = strings.Join(lcfg.genArgv(1), " ")
	if joined != "node generate.mjs --seed 60" {
		t.Errorf("large gen = %q", joined)
	}
}

func TestRefForRun(t *testing.T) {
	var opts commonOpts
	cfg, _, _ := planExamples([]string{"large", "60", "-r", "2"}, &opts)
	now := time.Date(2026, 11, 22, 9, 0, 1, 0, time.Local)
	if got, want := cfg.refForRun(1, now), "large-60-20261122090001-r1"; got != want {
		t.Errorf("ref1 = %q, want %q", got, want)
	}
	if got, want := cfg.refForRun(2, now), "large-61-20261122090001-r2"; got != want {
		t.Errorf("ref2 = %q, want %q (seed must offset)", got, want)
	}
	// Single run: justfile-parity ref (no -r suffix).
	cfg, _, _ = planExamples([]string{"huge", "4000"}, &opts)
	if got, want := cfg.refForRun(1, now), "huge-4000-20261122090001"; got != want {
		t.Errorf("ref = %q, want %q", got, want)
	}
}

func TestUploadArgv(t *testing.T) {
	var opts commonOpts
	cfg, _, _ := planExamples([]string{"huge", "100", "-s", "n", "-r", "2"}, &opts)
	argv := strings.Join(cfg.uploadArgv("http://b:1", "REF", 2), " ")
	for _, want := range []string{
		"watch --once", "--api-url http://b:1", "--project examples-huge",
		"--testrun-ref REF", "--results-dir examples/synthetic/.allure-results",
		"--format json", "run 2/2",
	} {
		if !strings.Contains(argv, want) {
			t.Errorf("uploadArgv missing %q: %s", want, argv)
		}
	}
}

func TestExecExamplesHappyPath(t *testing.T) {
	dir := fakeRepoRoot(t)
	stream := &fakeStream{}
	deps, cleanup := fakeDeps(t, dir, stream)
	defer cleanup()

	var opts commonOpts
	cfg, _, err := planExamples([]string{"large", "60", "-s", "probe", "-r", "2"}, &opts)
	if err != nil {
		t.Fatal(err)
	}
	if err := execExamples(context.Background(), cfg, opts, deps); err != nil {
		t.Fatalf("execExamples: %v", err)
	}

	// 2 runs × (gen + upload) = 4 stream calls.
	if len(stream.calls) != 4 {
		t.Fatalf("stream calls = %d, want 4: %v", len(stream.calls), stream.calls)
	}
	if !strings.Contains(strings.Join(stream.calls[0], " "), "generate.mjs") {
		t.Errorf("call 0 must be the large generator: %v", stream.calls[0])
	}
	if stream.calls[1][0] != "./.demo/testorama" {
		t.Errorf("call 1 must be the watcher upload: %v", stream.calls[1])
	}

	// The state file carries both runs with per-run links.
	data, _ := os.ReadFile(filepath.Join(dir, stateFile)) //nolint:gosec // G304: the test's own temp dir (its fake repo root) joined with the constant state file name (fix-lint-gosec, R-LG-4)
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 2 {
		t.Fatalf("state lines = %d, want 2: %q", len(lines), data)
	}
	var st runState
	if err := json.Unmarshal([]byte(lines[1]), &st); err != nil {
		t.Fatal(err)
	}
	if st.Shape != "large" || st.Series != "probe" || st.Run != 2 || st.TestRunID == "" {
		t.Errorf("state[1] = %+v", st)
	}
	if !strings.Contains(st.ReportURL, "/testruns/"+st.TestRunID+"/report/") {
		t.Errorf("report url malformed: %s", st.ReportURL)
	}
}

func TestExecExamplesFailedRunKeepsPriorLinks(t *testing.T) {
	dir := fakeRepoRoot(t)
	stream := &fakeStream{failUploadAt: 2, testRunIDs: map[int]string{1: "01HPRIOR"}}
	deps, cleanup := fakeDeps(t, dir, stream)
	defer cleanup()

	var opts commonOpts
	cfg, _, _ := planExamples([]string{"large", "60", "-s", "probe", "-r", "2"}, &opts)
	err := execExamples(context.Background(), cfg, opts, deps)
	if err == nil {
		t.Fatal("a failed run 2 must surface an error")
	}
	var ee *exitError
	if !asErr(err, &ee) || ee.code != 3 {
		t.Fatalf("the failed step's exit code must ride: %v", err)
	}
	if !strings.Contains(err.Error(), "1 prior link") {
		t.Errorf("the error must report the kept prior links: %v", err)
	}

	// Run 1 is persisted (resumable); run 2 is not.
	data, _ := os.ReadFile(filepath.Join(dir, stateFile)) //nolint:gosec // G304: the test's own temp dir (its fake repo root) joined with the constant state file name (fix-lint-gosec, R-LG-4)
	if strings.Count(string(data), "\n") != 1 {
		t.Fatalf("only run 1 must be persisted: %q", data)
	}
	var st runState
	if err := json.Unmarshal(data, &st); err != nil {
		t.Fatalf("the persisted state is not JSON: %v", err)
	}
	if st.TestRunID != "01HPRIOR" || st.Run != 1 {
		t.Errorf("persisted prior run = %+v", st)
	}
}

func TestExecExamplesJSONShape(t *testing.T) {
	dir := fakeRepoRoot(t)
	stream := &fakeStream{}
	deps, cleanup := fakeDeps(t, dir, stream)
	defer cleanup()

	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w
	var opts commonOpts
	cfg, _, _ := planExamples([]string{"huge", "50", "-r", "2", "--json"}, &opts)
	err := execExamples(context.Background(), cfg, opts, deps)
	_ = w.Close() // the test's own stdout pipe: the reader drained it (or the read is the test's own); the close only releases the descriptor (fix-lint-gosec, R-LG-2)
	os.Stdout = old
	out := make([]byte, 1<<20)
	n, _ := r.Read(out)
	if err != nil {
		t.Fatalf("execExamples: %v", err)
	}
	var res Result
	if err := json.Unmarshal(out[:n], &res); err != nil {
		t.Fatalf("json output invalid: %v\n%s", err, out[:n])
	}
	if !res.OK || len(res.Runs) != 2 || len(res.Links) != 2 {
		t.Errorf("res = %+v", res)
	}
	for _, run := range res.Runs {
		if run.TestRunID == "" || run.ReportURL == "" || !run.OK {
			t.Errorf("run record incomplete: %+v", run)
		}
	}
}

func TestExecExamplesDryRun(t *testing.T) {
	dir := fakeRepoRoot(t)
	stream := &fakeStream{}
	deps, cleanup := fakeDeps(t, dir, stream)
	defer cleanup()

	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w
	var opts commonOpts
	cfg, _, _ := planExamples([]string{"huge", "100", "-r", "2", "-n"}, &opts)
	err := execExamples(context.Background(), cfg, opts, deps)
	_ = w.Close() // the test's own stdout pipe: the close only releases the descriptor (fix-lint-gosec, R-LG-2)
	os.Stdout = old
	out := make([]byte, 1<<16)
	n, _ := r.Read(out)
	if err != nil {
		t.Fatal(err)
	}
	if len(stream.calls) != 0 {
		t.Fatal("dry run must not execute anything")
	}
	s := string(out[:n])
	if !strings.Contains(s, "run 1/2") || !strings.Contains(s, "run 2/2") ||
		strings.Count(s, "examples/synthetic/gen") != 2 || strings.Count(s, "watch --once") != 2 {
		t.Errorf("dry-run must print every run's gen+upload commands:\n%s", s)
	}
}

func TestDisplayID(t *testing.T) {
	if got, want := displayID("01HABCDEFGH"), "RUN-BCDEFGH"; got != want {
		t.Errorf("= %q, want %q (LAST 7 — front-cuts are forbidden)", got, want)
	}
	if got := displayID("SHORT"); got != "RUN-SHORT" {
		t.Errorf("= %q", got)
	}
}

func TestDemoBase(t *testing.T) {
	t.Setenv("DEMO_BASE", "")
	t.Setenv("DEMO_PORT", "")
	if got := demoBase(); got != "http://127.0.0.1:8670" {
		t.Errorf("= %q", got)
	}
	t.Setenv("DEMO_PORT", "8671")
	if got := demoBase(); got != "http://127.0.0.1:8671" {
		t.Errorf("= %q", got)
	}
	t.Setenv("DEMO_BASE", "http://localhost")
	if got := demoBase(); got != "http://localhost:8671" {
		t.Errorf("= %q", got)
	}
}

func TestRequireRepoRoot(t *testing.T) {
	dir := fakeRepoRoot(t)
	wd, _ := os.Getwd()
	t.Cleanup(func() {
		if err := os.Chdir(wd); err != nil {
			t.Errorf("restore the cwd %s: %v", wd, err)
		}
	})
	mustChdir(t, dir)
	if err := requireRepoRoot(); err != nil {
		t.Fatalf("repo root check failed: %v", err)
	}
	mustChdir(t, dir+"/examples")
	if err := requireRepoRoot(); err == nil {
		t.Fatal("subdir must be refused")
	}
}
