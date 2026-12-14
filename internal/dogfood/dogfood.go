// Package dogfood is Testorama's allure-go adapter (openspec change
// add-dogfood-tests, slice A): Testorama's own Go suites emit REAL allure
// results via github.com/ozontech/allure-go, and the dogfood CI lane
// uploads them through the product itself.
//
// The adapter is opt-in via TESTORAMA_DOGFOOD=1. With the env off every
// entry point degrades to plain testing-package behavior — no allure
// objects, no result files, zero overhead — so local runs and
// `just check` stay byte-for-byte what they were.
//
// With the env on:
//
//   - Main (TestMain helper) pins the allure output directory and, after
//     the run, writes executor.json + environment.properties next to the
//     results — the real-world CI context files Testorama's ingest knows
//     how to read.
//   - Run wraps one top-level Go test as exactly one allure result.
//     Labels land as allure-go writes them for a bare runner call:
//     suite is EMPTY, parentSuite = the enclosing test function's
//     name, package = the Go import path. Ingest drops the empty
//     value and persists the rest — the quirk survives correctly.
//   - T.Run maps Go subtests to allure steps with real durations;
//     T.Assert/T.Require map testify assertions to steps carrying
//     expected/actual parameters (the testify hook), and failures —
//     whether through the hooks or raw testing.T calls, Fatal/Goexit
//     included (subtests via a deferred reconcile, top-level bodies
//     via a post-run result rewrite) — end up in the result's
//     statusDetails (message + accumulated trace), never a
//     false-green report.
//
// Why hand-carried semantics instead of allure-go's suite runner: the
// suite runner maps every t.Run to a full result; the dogfood mapping is
// deliberately one result per test with subtests as steps, so result
// counts equal Go test counts and the uploaded testrun counters match
// `go test` output.
package dogfood

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/ozontech/allure-go/pkg/allure"
	"github.com/ozontech/allure-go/pkg/framework/provider"
	"github.com/ozontech/allure-go/pkg/framework/runner"
	"github.com/stretchr/testify/assert"
)

// EnvDogfood is the opt-in switch: TESTORAMA_DOGFOOD=1.
const EnvDogfood = "TESTORAMA_DOGFOOD"

// EnvPalette gates the drift-guard palette tests (they fail on purpose);
// they only run as the child process TestDogfoodRoundTrip spawns.
const EnvPalette = "TESTORAMA_DOGFOOD_PALETTE"

// allureOutputPathEnv / allureOutputFolderEnv are allure-go's output knobs
// (pkg/allure config.go). The adapter mirrors their resolution so context
// files land in exactly the directory the library wrote results to.
const (
	allureOutputPathEnv   = "ALLURE_OUTPUT_PATH"
	allureOutputFolderEnv = "ALLURE_OUTPUT_FOLDER"
)

// Enabled reports whether dogfooding is on for this process.
func Enabled() bool { return os.Getenv(EnvDogfood) == "1" }

// Main is the TestMain helper. Call it from the package's TestMain:
//
//	func TestMain(m *testing.M) { dogfood.Main(m) }
//
// With the env off it is os.Exit(m.Run()) — nothing else. With the env on
// it pins ALLURE_OUTPUT_PATH (default: the package directory, absolute),
// runs the suite, then writes executor.json and environment.properties
// into the results directory. Context-file failures are logged to stderr
// and never fail the test run — they are enrichment, not the oracle.
func Main(m *testing.M) {
	if !Enabled() {
		os.Exit(m.Run()) // zero-overhead path
	}
	if os.Getenv(allureOutputPathEnv) == "" {
		if wd, err := os.Getwd(); err == nil {
			_ = os.Setenv(allureOutputPathEnv, wd)
		}
	}
	dir := ResultsDir()
	code := m.Run()
	writeContextFiles(dir)
	os.Exit(code)
}

// ResultsDir mirrors allure-go's output resolution (pkg/allure
// file_manager.go): ALLURE_OUTPUT_PATH + ALLURE_OUTPUT_FOLDER (defaults
// "allure-results"), or just the folder when the path is unset.
func ResultsDir() string {
	folder := os.Getenv(allureOutputFolderEnv)
	if folder == "" {
		folder = "allure-results"
	}
	if base := os.Getenv(allureOutputPathEnv); base != "" {
		return filepath.Join(base, folder)
	}
	return folder
}

// executorFile is executor.json — the CI context allure-report and
// Testorama's ParseExecutor consume (build context, external links).
type executorFile struct {
	Name       string `json:"name"`
	Type       string `json:"type"`
	BuildName  string `json:"buildName"`
	BuildOrder int64  `json:"buildOrder"`
	ReportName string `json:"reportName"`
	ReportURL  string `json:"reportUrl"`
	BuildURL   string `json:"buildUrl"`
}

// buildContext fills executor.json from the environment: GitHub Actions
// when the lane runs in CI (GITHUB_RUN_ID etc.), a monotonic local
// fallback otherwise (buildOrder = unix seconds, so external_ref
// "build#order" still resolves for local uploads).
func buildContext() executorFile {
	host, _ := os.Hostname()
	ex := executorFile{
		Name:       "testorama-dogfood",
		Type:       "local",
		BuildName:  "local-" + host,
		BuildOrder: time.Now().Unix(),
		ReportName: "Testorama dogfood suite",
	}
	if job := os.Getenv("GITHUB_JOB"); job != "" {
		ex.Type = "github-actions"
		ex.BuildName = firstNonEmpty(os.Getenv("GITHUB_RUN_ID"), ex.BuildName)
		if n := os.Getenv("GITHUB_RUN_NUMBER"); n != "" {
			var order int64
			if _, err := fmt.Sscanf(n, "%d", &order); err == nil {
				ex.BuildOrder = order
			}
		}
		if repo := os.Getenv("GITHUB_REPOSITORY"); repo != "" {
			if run := os.Getenv("GITHUB_RUN_ID"); run != "" {
				ex.BuildURL = fmt.Sprintf("%s/%s/actions/runs/%s",
					firstNonEmpty(os.Getenv("GITHUB_SERVER_URL"), "https://github.com"), repo, run)
			}
			ex.Name = "testorama-dogfood (" + firstNonEmpty(os.Getenv("GITHUB_WORKFLOW"), "CI") + ")"
		}
	}
	return ex
}

// writeContextFiles drops executor.json + environment.properties into the
// results dir (allure-go itself never writes these — real-world adapters
// and CI systems do, and Testorama's ingest parses both).
func writeContextFiles(dir string) {
	if err := os.MkdirAll(dir, 0o755); err != nil { //nolint:gosec // G301: the dogfood's allure-results directory (ALLURE_OUTPUT_PATH and ALLURE_OUTPUT_FOLDER, allure-go's own output resolution: the CI's or the developer's configuration), the tree allure-go writes and the upload and the CI's artifact collector read: 0755 is the user's mkdir default for a tree handed to other tools, not the service's own directory (fix-lint-gosec, R-LG-3)
		fmt.Fprintf(os.Stderr, "dogfood: results dir %s: %v\n", dir, err)
		return
	}
	execData, err := json.MarshalIndent(buildContext(), "", "  ")
	if err == nil {
		err = os.WriteFile(filepath.Join(dir, "executor.json"), append(execData, '\n'), 0o644) //nolint:gosec // G306: the dogfood's executor.json in that results tree, read by the upload and allure-report: 0644 is the user's default for a tree handed to other tools (fix-lint-gosec, R-LG-3)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "dogfood: executor.json: %v\n", err)
	}
	host, _ := os.Hostname()
	props := []string{
		"go=" + runtime.Version(),
		"os=" + runtime.GOOS,
		"arch=" + runtime.GOARCH,
		"host=" + host,
		"adapter=allure-go",
	}
	if os.Getenv("GITHUB_RUN_ID") != "" {
		props = append(props,
			"ci=true",
			"workflow="+os.Getenv("GITHUB_WORKFLOW"),
			"commit="+os.Getenv("GITHUB_SHA"),
		)
	} else {
		props = append(props, "ci=false")
	}
	if err := os.WriteFile(filepath.Join(dir, "environment.properties"), //nolint:gosec // G306: the dogfood's environment.properties, the same tree and reader and default as executor.json; G703: the taint source is that environment variable (ALLURE_OUTPUT_PATH), the operator's configuration, never a network input (fix-lint-gosec, R-LG-3, R-LG-4)
		[]byte(strings.Join(props, "\n")+"\n"), 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "dogfood: environment.properties: %v\n", err)
	}
}

// resultCarrier is the narrow slice of allure-go's provider surface the
// adapter needs for failure bookkeeping (provider.T itself does not
// expose the live result; *common.Common implements this).
type resultCarrier interface {
	GetResult() *allure.Result
}

// resultOf returns the live result behind a provider.T, or nil when the
// concrete implementation does not carry one.
func resultOf(pt provider.T) *allure.Result {
	if rc, ok := pt.(resultCarrier); ok {
		return rc.GetResult()
	}
	return nil
}

func firstNonEmpty(ss ...string) string {
	for _, s := range ss {
		if s != "" {
			return s
		}
	}
	return ""
}

// Run wraps one top-level Go test as exactly one allure result when
// dogfooding is on, and as a plain t.Run when it is off — the Go test
// tree (and -run filters) are identical in both modes. The result's
// labels land as allure-go writes them for a bare runner call: suite
// empty, parentSuite = the enclosing test function's name, package =
// the Go import path.
//
// Inside the body, use the dogfood.T: t.Run maps subtests to steps,
// t.Assert()/t.Require() are the testify hooks, t.Errorf/f friends record
// statusDetails, t.Attach/Parameters/Tag… enrich the result (no-ops when
// dogfooding is off).
//
// A body that fails the raw *testing.T it closed over (outer t.Fatal, a
// helper-held T, bare testify require.New(t)) never touches the adapter;
// reconcileRawT re-checks the Go ledger after runner.Run returns and
// rewrites the result file, so a written result can never disagree with
// `go test`.
func Run(t *testing.T, name string, body func(T), tags ...string) {
	if !Enabled() {
		t.Run(name, func(rt *testing.T) { body(T{TB: rt}) })
		return
	}
	var live *allure.Result
	// Deferred: the raw-t failure modes do not just Goexit the wrapped
	// subtest's goroutine — a FailNow aimed at a parent T makes Go's
	// tRunner re-panic ("subtest may have called FailNow on a parent
	// test"), and that panic unwinds past trailing code too. Defers run
	// on return, Goexit AND panic; the live result is captured at
	// callback entry because runner.Run's return value never arrives on
	// the unwinding paths.
	defer func() { reconcileRawT(t, live) }()
	runner.Run(t, name, func(pt provider.T) {
		live = resultOf(pt)
		body(T{TB: pt, pt: pt})
	}, tags...)
}

// reconcileRawT closes the top-level false-green hole: a body failing
// the raw *testing.T it closed over (outer t.Fatal, a helper-held T,
// bare testify require.New(t)) exits the wrapped subtest's goroutine via
// runtime.Goexit without ever reaching the adapter — yet allure-go's
// deferred FinishTest still writes the result, defaulting an empty
// status to passed. Goexit only ends that subtest goroutine, so
// runner.Run returns to the caller normally: when the Go test failed
// and the result still claims green, patch status + statusDetails and
// rewrite the {uuid}-result.json (Print re-marshals the same live
// object to the same path). Results already marked failed, broken or
// skipped are left alone — a skip recorded through the adapter (which
// Goexit-flags the parent test at the raw level) must survive as a
// skip, and failed/broken carry stricter semantics already.
func reconcileRawT(t *testing.T, r *allure.Result) {
	if r == nil || !t.Failed() ||
		r.Status == allure.Failed || r.Status == allure.Broken || r.Status == allure.Skipped {
		return
	}
	r.Status = allure.Failed
	const msg = "test failed through the raw testing.T (see go test output)"
	if r.StatusDetails.Message == "" {
		r.StatusDetails.Message = firstLine(msg)
	}
	if r.StatusDetails.Trace == "" {
		r.StatusDetails.Trace = msg
	}
	if err := r.Print(); err != nil {
		fmt.Fprintf(os.Stderr, "dogfood: rewrite %s-result.json: %v\n", r.UUID, err)
	}
}

// T is what dogfood test bodies receive: full testing.TB semantics plus
// the allure surface. When dogfooding is off, pt is nil and every allure
// extension is inert — bodies read the same in both modes.
//
// Subtests created through T.Run run as real Go subtests (so -run
// filters, -v output and failure reporting stay native) wrapped in allure
// steps with real durations. Do not call Parallel inside a dogfood.Run
// body: the step tree is sequential by construction.
type T struct {
	testing.TB
	pt provider.T       // nil: dogfooding off
	sc provider.StepCtx // set inside T.Run/T.Step bodies: steps nest
}

// realT returns the underlying *testing.T (the wrapped test's own T when
// dogfooding is on, the subtest T when off).
func (t T) realT() *testing.T {
	if t.pt != nil {
		return t.pt.RealT().(*testing.T)
	}
	return t.TB.(*testing.T)
}

// Run runs name as a real Go subtest and wraps it in an allure step with
// a real duration. A subtest that failed through the raw testing.T (plain
// assert calls, panics recovered by the framework) is reconciled after
// the body so the allure result never reports a false green.
func (t T) Run(name string, body func(T)) {
	if t.pt == nil {
		t.realT().Run(name, func(rt *testing.T) { body(T{TB: rt}) })
		return
	}
	t.realT().Run(name, func(rt *testing.T) {
		t.pt.WithNewStep(name, func(ctx provider.StepCtx) {
			// Deferred, not trailing: FailNow (raw rt.Fatal, t.TB.Fatalf,
			// a helper-held *testing.T, bare testify require.New) ends
			// the goroutine via runtime.Goexit and trailing code would
			// never run — defers still execute, and FailNow marks rt
			// failed BEFORE exiting, so every exit path reconciles.
			defer func() {
				if rt.Failed() {
					// reconcile FIRST: it records the message+trace on a
					// green result; ctx.Fail() would flip the result to
					// failed without details, and reconcile's guard then
					// early-returns (details lost — order matters).
					reconcile(t.pt, name)
					ctx.Fail() // the step must not stay green either
				}
			}()
			body(T{TB: rt, pt: t.pt, sc: ctx})
		})
	})
}

// Step runs body as a named allure step (a plain call when dogfooding is
// off). Steps nest when called inside T.Run bodies or other steps.
func (t T) Step(name string, body func(T)) {
	if t.pt == nil {
		body(t)
		return
	}
	t.pt.WithNewStep(name, func(ctx provider.StepCtx) { body(T{TB: t.TB, pt: t.pt, sc: ctx}) })
}

// Setup / Teardown run body as a before/after hook block when dogfooding
// — recorded into the result's container (a container file is only
// written when a test has hooks); plain inline calls otherwise. Both run
// inline in the body's position; the classification is what differs.
func (t T) Setup(body func(T)) {
	if t.pt == nil {
		body(t)
		return
	}
	t.pt.WithTestSetup(func(h provider.T) { body(T{TB: t.TB, pt: h}) })
}

func (t T) Teardown(body func(T)) {
	if t.pt == nil {
		body(t)
		return
	}
	t.pt.WithTestTeardown(func(h provider.T) { body(T{TB: t.TB, pt: h}) })
}

// Attach adds a file attachment to the current test/step when dogfooding
// (allure-go writes {uuid}-attachment.{ext} next to the results); inert
// otherwise. mime is a plain MIME type, e.g. "text/plain".
func (t T) Attach(name, mime string, content []byte) {
	if t.pt != nil {
		t.pt.WithNewAttachment(name, allure.MimeType(mime), content)
	}
}

// Parameters records test parameters (k/v pairs) on the result when
// dogfooding; inert otherwise.
func (t T) Parameters(kv ...any) {
	if t.pt != nil {
		t.pt.WithNewParameters(kv...)
	}
}

// Tag / Feature / Story / Epic add the corresponding allure labels when
// dogfooding; inert otherwise.
func (t T) Tag(values ...string) {
	if t.pt != nil {
		for _, v := range values {
			t.pt.Tag(v)
		}
	}
}

func (t T) Feature(value string) {
	if t.pt != nil {
		t.pt.Feature(value)
	}
}

func (t T) Story(value string) {
	if t.pt != nil {
		t.pt.Story(value)
	}
}

func (t T) Epic(value string) {
	if t.pt != nil {
		t.pt.Epic(value)
	}
}

// Errorf / Error / Fatalf / Fatal record the failure into the result's
// statusDetails (message + accumulated trace) and fail the underlying Go
// test — one call, both ledgers. Skip marks the result skipped (unless
// it already carries a failure — precedence keeps failures sticky);
// Break marks it broken (the vocabulary Testorama counts separately).
func (t T) Errorf(format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	if t.pt == nil {
		t.TB.Errorf("%s", msg)
		return
	}
	registerFailure(t.pt, msg)
	t.realT().Errorf("%s", msg)
}

func (t T) Error(args ...any) {
	t.Errorf("%s", fmt.Sprint(args...))
}

func (t T) Fatalf(format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	if t.pt == nil {
		t.TB.Fatalf("%s", msg)
		return
	}
	registerFailure(t.pt, msg)
	t.realT().Fatalf("%s", msg)
}

func (t T) Fatal(args ...any) {
	t.Fatalf("%s", fmt.Sprint(args...))
}

func (t T) Skip(args ...any) {
	msg := fmt.Sprint(args...)
	if t.pt == nil {
		t.TB.Skip(msg)
		return
	}
	if r := resultOf(t.pt); r != nil && r.Status != allure.Failed && r.Status != allure.Broken {
		// Only a green result may turn skipped: a failure recorded
		// earlier in the test must never be downgraded (mirrors the
		// precedence registerFailure/reconcile keep).
		r.Status = allure.Skipped
		if r.StatusDetails.Message == "" {
			r.StatusDetails.Message = firstLine(msg)
		}
		if r.StatusDetails.Trace == "" {
			r.StatusDetails.Trace = msg
		}
	}
	t.realT().Skip(msg)
}

// Breakf marks the result broken (infrastructure failed, not the
// assertion) and stops the test like Fatal.
func (t T) Breakf(format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	if t.pt == nil {
		t.TB.Fatalf("%s", msg)
		return
	}
	if r := resultOf(t.pt); r != nil {
		r.Status = allure.Broken
		if r.StatusDetails.Message == "" {
			r.StatusDetails.Message = firstLine(msg)
		}
		if r.StatusDetails.Trace == "" {
			r.StatusDetails.Trace = msg
		}
	}
	t.realT().FailNow()
}

// registerFailure mirrors allure-go's own error registration (status
// failed unless already broken, abridged message, accumulated trace) —
// kept here so assertions that bypass provider.T still land in
// statusDetails.
func registerFailure(pt provider.T, fullMessage string) {
	r := resultOf(pt)
	if r == nil {
		return
	}
	if r.Status != allure.Broken {
		r.Status = allure.Failed
	}
	if r.StatusDetails.Message == "" {
		r.StatusDetails.Message = firstLine(fullMessage)
	}
	if r.StatusDetails.Trace == "" {
		r.StatusDetails.Trace = fullMessage
	} else {
		r.StatusDetails.Trace += "\n" + fullMessage
	}
}

// reconcile flags a result failed when its Go subtest failed without the
// failure flowing through the adapter (raw testing.T assertions).
func reconcile(pt provider.T, name string) {
	r := resultOf(pt)
	if r == nil || r.Status == allure.Failed || r.Status == allure.Broken {
		return
	}
	registerFailure(pt, "subtest "+name+" failed (see go test output)")
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}

// Assert returns the testify hook: assertions run through testify and,
// when dogfooding, each becomes an allure step (named after the check,
// carrying expected/actual parameters; failed on miss). Require adds
// stop-the-test semantics on top.
func (t T) Assert() *Asserts { return &Asserts{t: t} }

// Require is Assert with testify's require semantics: a failed check
// stops the test (the step is marked failed first, so the report shows
// where execution halted).
func (t T) Require() *Asserts { return &Asserts{t: t, require: true} }

// Asserts is the testify hook surface. Failures go through T.Errorf —
// both ledgers (Go test + allure statusDetails) — and the wrapping step
// is marked failed, with parameters recorded on the step.
type Asserts struct {
	t       T
	require bool
}

// check runs one testify assertion, optionally wrapped in an allure step.
// Inside T.Run/T.Step bodies the assertion step NESTS under the subtest
// step (the carried StepCtx); at test level it attaches to the result.
func (a *Asserts) check(name string, params []*allure.Parameter, check func(*assert.Assertions) bool) bool {
	if a.t.pt == nil {
		ok := check(assert.New(a.t))
		if !ok && a.require {
			a.t.FailNow()
		}
		return ok
	}
	if a.t.sc != nil {
		ok := false
		a.t.sc.WithNewStep(name, func(ctx provider.StepCtx) {
			ok = check(assert.New(a.t))
			if !ok {
				ctx.Fail()
			}
		}, params...)
		if !ok && a.require {
			a.t.Fatalf("require.%s failed", name)
		}
		return ok
	}
	ok := false
	a.t.pt.WithNewStep(name, func(ctx provider.StepCtx) {
		ok = check(assert.New(a.t))
		if !ok {
			ctx.Fail()
		}
	}, params...)
	if !ok && a.require {
		a.t.Fatalf("require.%s failed", name)
	}
	return ok
}

func (a *Asserts) Equal(expected, actual any, msgAndArgs ...any) bool {
	return a.check("Equal",
		allure.NewParameters("expected", fmt.Sprintf("%+v", expected), "actual", fmt.Sprintf("%+v", actual)),
		func(as *assert.Assertions) bool { return as.Equal(expected, actual, msgAndArgs...) })
}

func (a *Asserts) NotEqual(expected, actual any, msgAndArgs ...any) bool {
	return a.check("NotEqual", nil,
		func(as *assert.Assertions) bool { return as.NotEqual(expected, actual, msgAndArgs...) })
}

func (a *Asserts) True(value bool, msgAndArgs ...any) bool {
	return a.check("True", nil,
		func(as *assert.Assertions) bool { return as.True(value, msgAndArgs...) })
}

func (a *Asserts) False(value bool, msgAndArgs ...any) bool {
	return a.check("False", nil,
		func(as *assert.Assertions) bool { return as.False(value, msgAndArgs...) })
}

func (a *Asserts) NoError(err error, msgAndArgs ...any) bool {
	return a.check("NoError",
		allure.NewParameters("error", fmt.Sprintf("%+v", err)),
		func(as *assert.Assertions) bool { return as.NoError(err, msgAndArgs...) })
}

func (a *Asserts) Error(err error, msgAndArgs ...any) bool {
	return a.check("Error", nil,
		func(as *assert.Assertions) bool { return as.Error(err, msgAndArgs...) })
}

func (a *Asserts) ErrorIs(err, target error, msgAndArgs ...any) bool {
	return a.check("ErrorIs",
		allure.NewParameters("target", fmt.Sprintf("%+v", target)),
		func(as *assert.Assertions) bool { return as.ErrorIs(err, target, msgAndArgs...) })
}

func (a *Asserts) ErrorContains(err error, contains string, msgAndArgs ...any) bool {
	return a.check("ErrorContains",
		allure.NewParameters("contains", contains),
		func(as *assert.Assertions) bool { return as.ErrorContains(err, contains, msgAndArgs...) })
}

func (a *Asserts) Len(object any, length int, msgAndArgs ...any) bool {
	return a.check("Len",
		allure.NewParameters("length", fmt.Sprintf("%d", length)),
		func(as *assert.Assertions) bool { return as.Len(object, length, msgAndArgs...) })
}

func (a *Asserts) Contains(container, element any, msgAndArgs ...any) bool {
	return a.check("Contains", nil,
		func(as *assert.Assertions) bool { return as.Contains(container, element, msgAndArgs...) })
}

func (a *Asserts) Greater(e1, e2 any, msgAndArgs ...any) bool {
	return a.check("Greater", nil,
		func(as *assert.Assertions) bool { return as.Greater(e1, e2, msgAndArgs...) })
}

func (a *Asserts) Nil(object any, msgAndArgs ...any) bool {
	return a.check("Nil", nil,
		func(as *assert.Assertions) bool { return as.Nil(object, msgAndArgs...) })
}

func (a *Asserts) NotNil(object any, msgAndArgs ...any) bool {
	return a.check("NotNil", nil,
		func(as *assert.Assertions) bool { return as.NotNil(object, msgAndArgs...) })
}

func (a *Asserts) Empty(object any, msgAndArgs ...any) bool {
	return a.check("Empty", nil,
		func(as *assert.Assertions) bool { return as.Empty(object, msgAndArgs...) })
}

func (a *Asserts) NotEmpty(object any, msgAndArgs ...any) bool {
	return a.check("NotEmpty", nil,
		func(as *assert.Assertions) bool { return as.NotEmpty(object, msgAndArgs...) })
}
