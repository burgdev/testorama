package plugin

// host_test.go — integration tests over REAL subprocesses: the testplugin
// binary (built once in TestMain) exercises the wire protocol, and the
// hello reference plugin from examples/plugins proves the documented wire
// format works for an external author.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/model"
)

var (
	testPluginBin string // built internal/plugin/testplugin
	helloBin      string // built examples/plugins/hello
)

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "testorama-plugin-bins-")
	if err != nil {
		fmt.Fprintln(os.Stderr, "testplugin build:", err)
		os.Exit(1)
	}
	// The exit code is computed first and the directory removed on EVERY
	// exit path of this function: a deferred RemoveAll never ran past
	// os.Exit, which used to leak one directory (two binaries) per test
	// run under TMPDIR. (A SIGKILL — the harness's test timeout — can run
	// nothing; that is the one exit no code can clean up after.)
	code := buildTestPluginBins(dir)
	if code == 0 {
		code = m.Run()
	}
	if err := os.RemoveAll(dir); err != nil {
		fmt.Fprintf(os.Stderr, "testplugin build: removing %s: %v\n", dir, err)
		if code == 0 {
			code = 1 // a leak of this main's own directory is its failure, not a warning
		}
	}
	os.Exit(code)
}

// buildTestPluginBins builds the two plugin doubles the suite spawns —
// the testplugin and the reference hello plugin — into dir. It answers
// the exit code: 0 once both are built.
func buildTestPluginBins(dir string) int {
	here, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, "testplugin build:", err)
		return 1
	}
	root := filepath.Join(here, "..", "..")
	testPluginBin = filepath.Join(dir, "testplugin")
	helloBin = filepath.Join(dir, "hello")
	for _, b := range []struct{ out, pkg, wd string }{
		{testPluginBin, "./testplugin", here},
		{helloBin, "./examples/plugins/hello", root},
	} {
		cmd := exec.Command("go", "build", "-o", b.out, b.pkg) //nolint:gosec // G204: the suite's own command, go build of this repository's plugin packages into the test's temp dir: every argument a constant or the test's own path (fix-lint-gosec, R-LG-6)
		cmd.Dir = b.wd
		if out, err := cmd.CombinedOutput(); err != nil {
			fmt.Fprintf(os.Stderr, "building %s: %v\n%s", b.pkg, err, out)
			return 1
		}
	}
	return 0
}

// --- fixtures -------------------------------------------------------------------

const testCaps = `[hook:results.transform, provider:results.format, provider:defects.template, hook:requests.gate]`

const testPluginManifest = `
id: testorama.testplugin
name: Testplugin
version: 1.0.0
api: ">=1.0.0 <2.0.0"
entrypoint: ./testplugin
capabilities: ` + testCaps + `
formats: [testplugin.fmt]
transforms:
  - hook: transform_results
    fail: fail-open
`

// writePlugin creates a plugin dir under root: manifest body + the
// plugin binary copied under the entrypoint's name.
func writePlugin(t *testing.T, root, name, manifest, bin, entry string) {
	t.Helper()
	dir := filepath.Join(root, name)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ManifestFile), []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := copyFile(bin, filepath.Join(dir, entry)); err != nil {
		t.Fatal(err)
	}
}

func copyFile(src, dst string) error {
	raw, err := os.ReadFile(src) //nolint:gosec // G304: the test's own paths: src the plugin binary the suite built into its temp dir, dst the plugin directory the test created under its temp root (fix-lint-gosec, R-LG-4)
	if err != nil {
		return err
	}
	if err := os.WriteFile(dst, raw, 0o755); err != nil { //nolint:gosec // G306: a test plugin's binary, written executable so the host the test starts can run it; G703: the test's own path, the plugin directory this test created under its temp root (fix-lint-gosec, R-LG-3, R-LG-4)
		return err
	}
	return nil
}

// newHost wires a Host over a temp plugin root with per-plugin overrides.
// A nil logger falls back to slog.Default() inside NewHost.
func newHost(t *testing.T, plugins map[string]PluginOptions, mutate func(dir string)) *Host {
	t.Helper()
	root := t.TempDir()
	if mutate != nil {
		mutate(root)
	}
	h := NewHost(Options{
		Enabled: true,
		Dir:     root,
		Plugins: plugins,
	}, nil, nil)
	t.Cleanup(func() { h.Stop(context.Background()) })
	return h
}

// auditSink collects audit events for assertions.
//
// The ORDER LAW (supervise_window_test.go, F5): when subject is set, every
// row that DESCRIBES a transition (the two-step branches' rows: a crash, a
// breaker opening, a refusal) is checked, at the moment it is recorded,
// against the plugin's PUBLISHED state: the row must come first, so a
// reader woken by the publication (waitSettled, Statuses) finds the trail
// complete. The check is exact, not a sample: the row is written on the
// very goroutine that publishes, so the state read under the plugin's lock
// at record time is the state at the row's moment.
type auditSink struct {
	mu sync.Mutex
	ev []AuditEvent
	// subject is the plugin whose published state the describing rows are
	// checked against (nil: no order law enforced).
	subject *pluginState
	// late rows: the describing rows recorded AFTER the state they describe
	// was published, in words.
	late []string
	// seen: for each describing row, the published state at its moment.
	seen []string
}

// describesTransition reports the rows that must precede the state they
// describe: the supervise loop's two-step branches (the failed-spawn branch
// and the death branch) and the breaker's own opening row write them BEFORE
// publishSpawnFailure / publishDeath / disable publish the transition. The
// lifecycle rows that FOLLOW their transition on purpose (plugin.started and
// plugin.restarted after the Running transition, plugin.stopped after
// Stopped, the API rows after their state) are not in the set.
func describesTransition(action string) bool {
	switch action {
	case AuditCrashed, AuditCircuitOpened, AuditRejected, AuditDetectorDescribeRejected:
		return true
	}
	return false
}

func (s *auditSink) record(e AuditEvent) {
	s.mu.Lock()
	subject := s.subject
	s.mu.Unlock()
	var at State
	checked := false
	if subject != nil && e.PluginID == subject.manifest.ID && describesTransition(e.Action) {
		at, checked = subject.curState(), true // under the plugin's lock, released before the sink's
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if checked {
		s.seen = append(s.seen, fmt.Sprintf("%s recorded at %s (%s to %s)", e.Action, at, e.From, e.To))
		if at == State(e.To) {
			s.late = append(s.late, fmt.Sprintf("%s (%s to %s) was recorded with the plugin already published as %s: the state came before its row", e.Action, e.From, e.To, at))
		}
	}
	s.ev = append(s.ev, e)
}

// enforceOrder turns the order law on for one plugin (the sink's rows are
// checked against its published state from here on).
func (s *auditSink) enforceOrder(p *pluginState) {
	s.mu.Lock()
	s.subject = p
	s.mu.Unlock()
}

// lateRows answers the order law's violations in words (empty: every
// describing row preceded its publication).
func (s *auditSink) lateRows() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.late...)
}

// rowsSeen answers what the law saw: one line per describing row, with the
// published state at its moment.
func (s *auditSink) rowsSeen() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.seen...)
}

func (s *auditSink) actions() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]string, len(s.ev))
	for i, e := range s.ev {
		out[i] = e.Action
	}
	return out
}

// events answers a copy of the collected rows under the sink's lock: the
// supervise goroutines keep appending after Start returns (the started
// row follows the transition that wakes Start), so a test must not read
// the slice itself.
func (s *auditSink) events() []AuditEvent {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]AuditEvent(nil), s.ev...)
}

func (s *auditSink) contains(action string) bool {
	for _, a := range s.actions() {
		if a == action {
			return true
		}
	}
	return false
}

func waitUntil(t *testing.T, timeout time.Duration, cond func() bool, what string) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

// --- tests ----------------------------------------------------------------------

// TestHostLoadNegotiatesVersions: the load gate refuses a manifest whose
// api range excludes the host API, naming both sides.
func TestHostLoadNegotiatesVersions(t *testing.T) {
	h := newHost(t, nil, func(root string) {
		writePlugin(t, root, "good", testPluginManifest, testPluginBin, "testplugin")
		writePlugin(t, root, "future", strings.Replace(testPluginManifest,
			`api: ">=1.0.0 <2.0.0"`, `api: ">=2.0.0 <3.0.0"`, 1), testPluginBin, "testplugin")
	})
	err := h.Load(context.Background())
	if err == nil {
		t.Fatal("incompatible manifest loaded")
	}
	inc := &IncompatibleError{}
	if ok := errors.As(err, &inc); !ok { // Load answers the typed error bare
		t.Fatalf("want IncompatibleError, got %T: %v", err, err)
	}
	for _, want := range []string{"testorama.testplugin", ">=2.0.0 <3.0.0", PluginAPI, PluginAPIRange} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("refusal must name %q: %v", want, err)
		}
	}
	if inc.PluginRange != ">=2.0.0 <3.0.0" || inc.HostAPI != PluginAPI {
		t.Errorf("typed fields: %+v", inc)
	}
}

// TestHostLifecycleRoundTrip proves the full loop with a real subprocess:
// load → start → health → every hook → import-format registration →
// stop, with the audit trail recording the lifecycle.
func TestHostLifecycleRoundTrip(t *testing.T) {
	sink := &auditSink{}
	root := t.TempDir()
	writePlugin(t, root, "tp", testPluginManifest, testPluginBin, "testplugin")
	h := NewHost(Options{Enabled: true, Dir: root}, nil, sink.record)
	t.Cleanup(func() { h.Stop(context.Background()) })

	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := h.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}

	st := h.Statuses()
	if len(st) != 1 || st[0].State != StateRunning || st[0].ID != "testorama.testplugin" {
		t.Fatalf("statuses: %+v", st)
	}
	if len(st[0].Formats) != 1 || st[0].Formats[0].ID != "testplugin.fmt" {
		t.Fatalf("import formats not registered: %+v", st[0].Formats)
	}

	// Health: live wire probe.
	hr, err := h.Health(context.Background(), "testorama.testplugin")
	if err != nil || hr.Status != "ok" {
		t.Fatalf("Health: %+v %v", hr, err)
	}

	// Transform: label added, transport-only Source preserved.
	results := []model.Result{{
		Name: "login", FullName: "suite.login", Status: model.StatusPassed,
		Normalizer: "allure2@1", Source: "uuid-1.json",
	}}
	hooks := h.TransformHooks()
	if len(hooks) != 1 || hooks[0].Kind() != "plugin" || hooks[0].ID() != "testorama.testplugin" {
		t.Fatalf("transform hooks: %+v", hooks)
	}
	if hooks[0].Policy() != FailOpen {
		t.Fatalf("policy = %q, want manifest fail-open", hooks[0].Policy())
	}
	if err := hooks[0].Apply(context.Background(), results); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	found := false
	for _, l := range results[0].Labels {
		if l.Name == "plugin" && l.Value == "testplugin" {
			found = true
		}
	}
	if !found {
		t.Fatalf("transform did not add the plugin label: %+v", results[0].Labels)
	}
	if results[0].Source != "uuid-1.json" {
		t.Fatalf("Source not preserved: %q", results[0].Source)
	}

	// Import-format registration (add-remote-import D1 hook).
	if regs := h.ImportFormats(); len(regs) != 1 ||
		regs[0].PluginID != "testorama.testplugin" || regs[0].Format.ID != "testplugin.fmt" {
		t.Fatalf("ImportFormats: %+v", regs)
	}

	// Issue prefill.
	its := h.IssueTemplateHooks()
	if len(its) != 1 {
		t.Fatalf("issue hooks: %d", len(its))
	}
	pre, err := its[0].PrefillIssue(context.Background(), IssueContext{
		Project: "acme", Result: &model.Result{Name: "login"}})
	if err != nil || pre.Title != "[acme] login" {
		t.Fatalf("PrefillIssue: %+v %v", pre, err)
	}

	// Request event (triage advice).
	reqs := h.RequestEventHooks()
	if len(reqs) != 1 {
		t.Fatalf("request hooks: %d", len(reqs))
	}
	resp, err := reqs[0].HandleRequest(context.Background(), RequestEvent{
		Type: "triage.mutate", Actor: "user:1", Project: "acme",
		Subject: RequestSubject{Kind: "testcase", ID: "tc-1"}, Op: "label.add"})
	if err != nil || resp.Action != "suggest" || len(resp.Mutations) != 1 {
		t.Fatalf("HandleRequest: %+v %v", resp, err)
	}

	// Graceful stop.
	h.Stop(context.Background())
	if st := h.Statuses(); st[0].State != StateStopped {
		t.Fatalf("state after stop: %s", st[0].State)
	}
	for _, want := range []string{AuditDiscovered, AuditLoaded, AuditStarted, AuditStopped} {
		if !sink.contains(want) {
			t.Errorf("audit trail missing %q: %v", want, sink.actions())
		}
	}
}

// TestHostVersionRefusalAtHandshake: a process that answers initialize
// with an out-of-range api is refused permanently, naming both sides.
func TestHostVersionRefusalAtHandshake(t *testing.T) {
	h := newHost(t, map[string]PluginOptions{
		"testorama.testplugin": {Env: map[string]string{"TESTPLUGIN_MODE": "wrongapi"}},
	}, func(root string) {
		writePlugin(t, root, "tp", testPluginManifest, testPluginBin, "testplugin")
	})
	sink := &auditSink{}
	h.auditFn = sink.record
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	err := h.Start(context.Background())
	if err == nil {
		t.Fatal("wrong-api handshake accepted")
	}
	var inc *IncompatibleError
	if !errors.As(err, &inc) {
		t.Fatalf("want IncompatibleError, got %T: %v", err, err)
	}
	for _, want := range []string{"2.0.0", PluginAPI, PluginAPIRange} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("refusal must name %q: %v", want, err)
		}
	}
	if st := h.Statuses(); st[0].State != StateDisabled {
		t.Fatalf("state: %s, want disabled", st[0].State)
	}
	if !sink.contains(AuditRejected) {
		t.Errorf("audit trail missing rejection: %v", sink.actions())
	}
}

// TestHostCrashRestartCircuit: post-success crashes restart with
// backoff until the breaker (3 consecutive failures) disables the
// plugin. Each transform.apply in crash mode answers, then exits.
func TestHostCrashRestartCircuit(t *testing.T) {
	sink := &auditSink{}
	h := newHost(t, map[string]PluginOptions{
		"testorama.testplugin": {Env: map[string]string{"TESTPLUGIN_MODE": "crash"}},
	}, func(root string) {
		writePlugin(t, root, "tp", testPluginManifest, testPluginBin, "testplugin")
	})
	h.auditFn = sink.record
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := h.Start(context.Background()); err != nil {
		t.Fatalf("Start (crash triggers only on transform calls): %v", err)
	}
	state := func() State { return h.Statuses()[0].State }
	waitCycle := func() { // death detected → recovered to running
		waitUntil(t, 5*time.Second, func() bool { return state() != StateRunning }, "crash detection")
		waitUntil(t, 15*time.Second, func() bool { return state() == StateRunning }, "recovery to running")
	}
	apply := func() error {
		return h.TransformHooks()[0].Apply(context.Background(), []model.Result{{Name: "r"}})
	}
	// Crash 1 → restart (consec=1)
	if err := apply(); err != nil {
		t.Fatalf("apply 1: %v", err)
	}
	waitCycle()
	// Crash 2 → restart (consec=2)
	if err := apply(); err != nil {
		t.Fatalf("apply 2: %v", err)
	}
	waitCycle()
	// Crash 3 → breaker (consec=3)
	if err := apply(); err != nil {
		t.Fatalf("apply 3: %v", err)
	}
	waitUntil(t, 15*time.Second, func() bool { return state() == StateDisabled }, "circuit breaker to open")
	st := h.Statuses()[0]
	if st.Restarts != 2 {
		t.Fatalf("restarts = %d, want 2 before the breaker", st.Restarts)
	}
	for _, want := range []string{AuditCrashed, AuditRestarted, AuditCircuitOpened} {
		if !sink.contains(want) {
			t.Errorf("audit trail missing %q: %v", want, sink.actions())
		}
	}
	// After the breaker: hooks report circuit-open, not a hang.
	if hook := h.TransformHooks(); len(hook) != 0 {
		t.Fatalf("a disabled plugin must expose no hooks, got %d", len(hook))
	}
	if _, err := h.Health(context.Background(), "testorama.testplugin"); err == nil {
		t.Fatal("health on a disabled plugin must fail")
	}
}

// TestHostExitCircuit: a plugin that never completes a handshake is
// retried with backoff and ends disabled — Start reports it.
func TestHostExitCircuit(t *testing.T) {
	h := newHost(t, map[string]PluginOptions{
		"testorama.testplugin": {Env: map[string]string{"TESTPLUGIN_MODE": "exit"}},
	}, func(root string) {
		writePlugin(t, root, "tp", testPluginManifest, testPluginBin, "testplugin")
	})
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	err := h.Start(context.Background())
	if err == nil {
		t.Fatal("start of an always-exiting plugin must fail")
	}
	if st := h.Statuses(); st[0].State != StateDisabled {
		t.Fatalf("state: %s, want disabled", st[0].State)
	}
}

// TestHostCallTimeoutAndCircuit: hung hook calls return TimeoutError;
// MaxConsecutiveFailures timeouts disable the plugin.
func TestHostCallTimeoutAndCircuit(t *testing.T) {
	h := newHost(t, map[string]PluginOptions{
		"testorama.testplugin": {
			Env:     map[string]string{"TESTPLUGIN_MODE": "hang"},
			Timeout: 200 * time.Millisecond,
		},
	}, func(root string) {
		writePlugin(t, root, "tp", testPluginManifest, testPluginBin, "testplugin")
	})
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := h.Start(context.Background()); err != nil {
		t.Fatalf("Start (hang mode completes the handshake): %v", err)
	}
	hook := h.TransformHooks()[0]
	for i := 0; i < 3; i++ {
		err := hook.Apply(context.Background(), []model.Result{{Name: "r"}})
		te := &TimeoutError{}
		if ok := errors.As(err, &te); !ok { // Apply answers the typed error bare
			t.Fatalf("call %d: want TimeoutError, got %T %v", i, err, err)
		}
		if te.Timeout != 200*time.Millisecond {
			t.Fatalf("timeout budget = %s", te.Timeout)
		}
	}
	waitUntil(t, 5*time.Second, func() bool {
		return h.Statuses()[0].State == StateDisabled
	}, "timeout circuit to open")
}

// TestHostDigestPinning: a pinned entrypoint loads and starts; a wrong
// pin is refused with want/got digests.
func TestHostDigestPinning(t *testing.T) {
	raw, err := os.ReadFile(testPluginBin) //nolint:gosec // G304: the test's own path: the plugin binary the suite built into its temp dir (fix-lint-gosec, R-LG-4)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(raw)
	good := "sha256:" + hex.EncodeToString(sum[:])
	bad := "sha256:" + strings.Repeat("0", 64)

	h := newHost(t, map[string]PluginOptions{
		"testorama.testplugin": {Digest: good},
	}, func(root string) {
		writePlugin(t, root, "tp", testPluginManifest, testPluginBin, "testplugin")
	})
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load with correct pin: %v", err)
	}
	if err := h.Start(context.Background()); err != nil {
		t.Fatalf("Start with correct pin: %v", err)
	}

	h2 := newHost(t, map[string]PluginOptions{
		"testorama.testplugin": {Digest: bad},
	}, func(root string) {
		writePlugin(t, root, "tp", testPluginManifest, testPluginBin, "testplugin")
	})
	err = h2.Load(context.Background())
	if err == nil {
		t.Fatal("mismatched pin accepted")
	}
	de := &DigestError{}
	if ok := errors.As(err, &de); !ok { // Load answers the typed error bare
		t.Fatalf("want DigestError, got %T: %v", err, err)
	}
	if de.Want != bad || !strings.Contains(de.Got, "sha256:") {
		t.Fatalf("digest error fields: %+v", de)
	}
}

// TestHostCleanEnv: plugin processes get ONLY the injected identity vars
// plus their configured entries — never the host environment (secrets
// policy). The envdump mode reports its whole environment via health.
func TestHostCleanEnv(t *testing.T) {
	t.Setenv("TESTORAMA_ADMIN_TOKEN", "super-secret-token")
	t.Setenv("DB_PASSWORD", "hunter2")
	h := newHost(t, map[string]PluginOptions{
		"testorama.testplugin": {
			Env: map[string]string{
				"TESTPLUGIN_MODE": "envdump",
				"PLUGIN_FLAG":     "on",
			},
		},
	}, func(root string) {
		writePlugin(t, root, "tp", testPluginManifest, testPluginBin, "testplugin")
	})
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := h.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	hr, err := h.Health(context.Background(), "testorama.testplugin")
	if err != nil {
		t.Fatalf("Health: %v", err)
	}
	env := strings.Split(hr.Detail, ";")
	has := func(k string) bool {
		for _, e := range env {
			if strings.HasPrefix(e, k+"=") {
				return true
			}
		}
		return false
	}
	for _, want := range []string{"TESTORAMA_PLUGIN_ID", "TESTORAMA_PLUGIN_API", "TESTPLUGIN_MODE", "PLUGIN_FLAG"} {
		if !has(want) {
			t.Errorf("plugin env missing %s (env dump: %s)", want, hr.Detail)
		}
	}
	for _, banned := range []string{"TESTORAMA_ADMIN_TOKEN", "DB_PASSWORD", "PATH", "HOME"} {
		if has(banned) {
			t.Errorf("plugin env LEAKED %s — clean-env policy violated", banned)
		}
	}
}

// TestHostDisabledByConfig: enabled:false skips the plugin entirely.
func TestHostDisabledByConfig(t *testing.T) {
	off := false
	h := newHost(t, map[string]PluginOptions{
		"testorama.testplugin": {Enabled: &off},
	}, func(root string) {
		writePlugin(t, root, "tp", testPluginManifest, testPluginBin, "testplugin")
	})
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := h.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	st := h.Statuses()
	if st[0].State != StateDisabled || st[0].Enabled {
		t.Fatalf("status: %+v", st[0])
	}
	if len(h.TransformHooks()) != 0 {
		t.Fatal("disabled plugin must not expose hooks")
	}
}

// TestHostExampleHelloRoundTrip drives the reference plugin from
// examples/plugins/hello through the host — proving the DOCUMENTED wire
// format (docs/explanation/plugins.md) works for an external, dependency-
// free implementation.
func TestHostExampleHelloRoundTrip(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "hello")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	src, err := os.ReadFile(filepath.Join("..", "..", "examples", "plugins", "hello", "plugin.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ManifestFile), src, 0o600); err != nil { //nolint:gosec // G703: the test's own temp plugin dir (a child of t.TempDir()) joined with the constant plugin.yaml (fix-lint-gosec, R-LG-4)
		t.Fatal(err)
	}
	if err := copyFile(helloBin, filepath.Join(dir, "hello")); err != nil {
		t.Fatal(err)
	}
	h := NewHost(Options{Enabled: true, Dir: root}, nil, nil)
	t.Cleanup(func() { h.Stop(context.Background()) })
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := h.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	results := []model.Result{{Name: "hello", FullName: "suite.hello", Status: model.StatusPassed, Source: "h.json"}}
	if err := h.TransformHooks()[0].Apply(context.Background(), results); err != nil {
		t.Fatalf("transform: %v", err)
	}
	found := false
	for _, l := range results[0].Labels {
		if l.Name == "plugin" && l.Value == "testorama.hello" {
			found = true
		}
	}
	if !found {
		t.Fatalf("hello plugin did not label the result: %+v", results[0].Labels)
	}
	// Empty batches against the DOCUMENTED protocol: nil and {} must
	// arrive as an explicit {"results":[]} and round-trip — a null or
	// absent params would fail any plugin that follows this page.
	for name, batch := range map[string][]model.Result{"nil": nil, "empty": {}} {
		if err := h.TransformHooks()[0].Apply(context.Background(), batch); err != nil {
			t.Fatalf("hello %s batch: %v", name, err)
		}
	}
	if regs := h.ImportFormats(); len(regs) != 1 || regs[0].Format.ID != "hello.fmt" {
		t.Fatalf("hello import formats: %+v", regs)
	}
}

// TestHostGarbageProtocol: non-JSON stdout breaks framing → the host
// kills the process and treats it as a crash (restart → breaker).
func TestHostGarbageProtocol(t *testing.T) {
	h := newHost(t, map[string]PluginOptions{
		"testorama.testplugin": {Env: map[string]string{"TESTPLUGIN_MODE": "garbage"}},
	}, func(root string) {
		writePlugin(t, root, "tp", testPluginManifest, testPluginBin, "testplugin")
	})
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	// Garbage arrives after the handshake; Start sees Running first.
	if err := h.Start(context.Background()); err != nil {
		t.Logf("Start: %v (garbage may trip before settle)", err)
	}
	waitUntil(t, 15*time.Second, func() bool {
		return h.Statuses()[0].State == StateDisabled
	}, "framing-error breaker to open")
}

// syncBuffer is a mutex-guarded buffer (slog writes from reader
// goroutines race the test's reads without it).
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// TestHostLogNotification: a plugin's log notification — payload in
// "params", the documented shape — is forwarded to the host log under
// the plugin id. (Regression: the reader used to pass "result", which
// notifications never carry, so every log line was silently dropped.)
func TestHostLogNotification(t *testing.T) {
	buf := &syncBuffer{}
	root := t.TempDir()
	writePlugin(t, root, "tp", testPluginManifest, testPluginBin, "testplugin")
	h := NewHost(Options{Enabled: true, Dir: root,
		Plugins: map[string]PluginOptions{
			"testorama.testplugin": {Env: map[string]string{"TESTPLUGIN_MODE": "log"}},
		}}, slog.New(slog.NewTextHandler(buf, nil)), nil)
	t.Cleanup(func() { h.Stop(context.Background()) })
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := h.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	waitUntil(t, 5*time.Second, func() bool {
		return strings.Contains(buf.String(), "hello from testplugin")
	}, "plugin log notification to reach the host log")
	if !strings.Contains(buf.String(), "plugin=testorama.testplugin") {
		t.Errorf("log line not attributed to the plugin id: %q", buf.String())
	}
}

// TestHostStalledStdinTimesOut: a live-but-not-reading plugin wedges the
// OS pipe mid-write. The per-call budget must still fire (the write is
// bounded), the breaker must stay reachable, and its kill must free the
// abandoned writers — the old unbounded write held writeMu forever and
// hung every caller past their budgets with the kill path hostage.
func TestHostStalledStdinTimesOut(t *testing.T) {
	h := newHost(t, map[string]PluginOptions{
		"testorama.testplugin": {
			Env:     map[string]string{"TESTPLUGIN_MODE": "stallreads"},
			Timeout: 200 * time.Millisecond,
		},
	}, func(root string) {
		writePlugin(t, root, "tp", testPluginManifest, testPluginBin, "testplugin")
	})
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := h.Start(context.Background()); err != nil {
		t.Fatalf("Start (stall begins only after registration): %v", err)
	}
	hook := h.TransformHooks()[0]
	// A batch far larger than the OS pipe buffer: the WRITE itself must
	// block, and the call must still return on its own budget.
	batch := []model.Result{{Name: strings.Repeat("x", 256<<10)}}
	for i := 0; i < 3; i++ {
		start := time.Now()
		err := hook.Apply(context.Background(), batch)
		var te *TimeoutError
		if !errors.As(err, &te) { // Apply answers the typed error bare
			t.Fatalf("call %d: want TimeoutError, got %T %v", i, err, err)
		}
		if el := time.Since(start); el > 2*time.Second {
			t.Fatalf("call %d: write outlived the call budget (%s)", i, el)
		}
	}
	waitUntil(t, 10*time.Second, func() bool {
		return h.Statuses()[0].State == StateDisabled
	}, "breaker to open on stalled writes")
}

// TestHostTransformEmptyBatch: nil and empty batches must round-trip as
// an explicit {"results":[]} — never null or an omitted params. A
// doc-following plugin that iterates params.results must not see the
// fail policy fire on an empty ingest batch.
func TestHostTransformEmptyBatch(t *testing.T) {
	h := newHost(t, nil, func(root string) {
		writePlugin(t, root, "tp", testPluginManifest, testPluginBin, "testplugin")
	})
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := h.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	hook := h.TransformHooks()[0]
	for name, batch := range map[string][]model.Result{"nil": nil, "empty": {}} {
		if err := hook.Apply(context.Background(), batch); err != nil {
			t.Errorf("%s batch: transform.apply failed: %v", name, err)
		}
	}
}

// TestWorstCaseSettleBudget: with defaults the worst breaker path is
// 3×10 s handshake + 250 ms + 500 ms ladder = 30.75 s; Start's settle
// window is derived from the configured budgets and must be WIDER than
// that path, or a slow breaker downgrade their typed disable to a
// generic deadline error.
func TestWorstCaseSettleBudget(t *testing.T) {
	h := NewHost(Options{Enabled: true}, nil, nil)
	if got := h.opts.worstCaseSettle(); got <= 30750*time.Millisecond {
		t.Fatalf("default settle budget %s must exceed the 30.75 s worst breaker path", got)
	}
}

// TestHostStartDisableIsTyped: an always-exiting plugin disables inside
// Start; the error must be the typed disable refusal — not the settle
// context's deadline (which would mean the window raced the breaker).
func TestHostStartDisableIsTyped(t *testing.T) {
	root := t.TempDir()
	writePlugin(t, root, "tp", testPluginManifest, testPluginBin, "testplugin")
	h := NewHost(Options{
		Enabled: true, Dir: root,
		HandshakeTimeout:       150 * time.Millisecond,
		Backoff:                40 * time.Millisecond,
		MaxConsecutiveFailures: 4,
		Plugins: map[string]PluginOptions{
			"testorama.testplugin": {Env: map[string]string{"TESTPLUGIN_MODE": "exit"}},
		},
	}, nil, nil)
	t.Cleanup(func() { h.Stop(context.Background()) })
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	err := h.Start(context.Background())
	if err == nil {
		t.Fatal("start of an always-exiting plugin must fail")
	}
	if errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("settle window raced the breaker — generic deadline instead of typed disable: %v", err)
	}
	if !strings.Contains(err.Error(), "disabled") {
		t.Fatalf("want the typed disable refusal, got: %v", err)
	}
	if st := h.Statuses(); st[0].State != StateDisabled {
		t.Fatalf("state: %s, want disabled", st[0].State)
	}
}

// TestHostSymlinkedEntrypointRefused: a symlinked entrypoint is a
// re-pointable path — refused at load even when no digest is pinned
// (D-S1.6: the cheap TOCTOU vector between digest read and exec).
func TestHostSymlinkedEntrypointRefused(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "tp")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ManifestFile), []byte(testPluginManifest), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(testPluginBin, filepath.Join(dir, "testplugin")); err != nil {
		t.Fatal(err)
	}
	h := NewHost(Options{Enabled: true, Dir: root}, nil, nil)
	err := h.Load(context.Background())
	if err == nil {
		t.Fatal("symlinked entrypoint accepted")
	}
	var ee *EntrypointError
	if !errors.As(err, &ee) {
		t.Fatalf("want EntrypointError, got %T: %v", err, err)
	}
	if !strings.Contains(err.Error(), "symlink") {
		t.Errorf("refusal must say why: %v", err)
	}
}

// TestHostDigestRecheckAfterStop: the pin is verified against ON-DISK
// state at every load — tampering with the entrypoint after a host stop
// is caught by the next load, never served from a cache.
func TestHostDigestRecheckAfterStop(t *testing.T) {
	raw, err := os.ReadFile(testPluginBin) //nolint:gosec // G304: the test's own path: the plugin binary the suite built into its temp dir (fix-lint-gosec, R-LG-4)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(raw)
	pin := "sha256:" + hex.EncodeToString(sum[:])
	root := t.TempDir()
	writePlugin(t, root, "tp", testPluginManifest, testPluginBin, "testplugin")
	opts := Options{Enabled: true, Dir: root, Plugins: map[string]PluginOptions{
		"testorama.testplugin": {Digest: pin}}}

	h1 := NewHost(opts, nil, nil)
	if err := h1.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := h1.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	h1.Stop(context.Background())

	// Tamper after stop: a different working binary under the same name.
	if err := copyFile(helloBin, filepath.Join(root, "tp", "testplugin")); err != nil {
		t.Fatal(err)
	}
	h2 := NewHost(opts, nil, nil)
	err = h2.Load(context.Background())
	if err == nil {
		t.Fatal("tampered entrypoint accepted under the old pin")
	}
	de := &DigestError{}
	if ok := errors.As(err, &de); !ok { // Load answers the typed error bare
		t.Fatalf("want DigestError, got %T: %v", err, err)
	}
	if de.Want != pin || !strings.Contains(de.Got, "sha256:") {
		t.Fatalf("digest error fields: %+v", de)
	}
}
