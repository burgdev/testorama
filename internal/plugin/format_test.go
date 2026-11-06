package plugin

// format_test.go — host-side tests for the provider:results.format
// surface (openspec: add-plugin-platform): registration via
// format.describe, detect/convert round-trips, the distinct
// plugin-down error, per-method budgets with progress/cancel, and the
// adversarial scratch validation. All tests run REAL testplugin
// subprocesses (the harness in host_test.go).

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// formatManifest is the capability-correct manifest for the format
// fixture (grammar name; bare alias compatibility is covered in
// compat_test.go).
const formatManifest = `
id: testorama.testplugin
name: Testplugin
version: 1.0.0
api: ">=1.0.0 <2.0.0"
entrypoint: ./testplugin
capabilities: [provider:results.format]
formats: [testplugin.fmt]
`

// startFormatHost boots a host with one format-capable testplugin and
// waits for it to settle. env maps extra TESTPLUGIN_* variables.
func startFormatHost(t *testing.T, env map[string]string, mutateOpts func(*Options)) *Host {
	return startFormatHostAudit(t, env, mutateOpts, nil)
}

// startFormatHostAudit is startFormatHost with an optional audit sink
// wired before Start (lifecycle-audit assertions).
func startFormatHostAudit(t *testing.T, env map[string]string, mutateOpts func(*Options), sink *auditSink) *Host {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, "testorama.testplugin")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ManifestFile), []byte(formatManifest), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := copyFile(testPluginBin, filepath.Join(dir, "testplugin")); err != nil {
		t.Fatal(err)
	}
	opts := Options{Enabled: true, Dir: root, Plugins: map[string]PluginOptions{
		"testorama.testplugin": {Env: env},
	}}
	if mutateOpts != nil {
		mutateOpts(&opts)
	}
	var auditFn AuditFunc
	if sink != nil {
		auditFn = sink.record
	}
	h := NewHost(opts, nil, auditFn)
	t.Cleanup(func() { h.Stop(context.Background()) })
	if err := h.Load(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := h.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	return h
}

func provider(t *testing.T, h *Host) FormatProvider {
	t.Helper()
	ps := h.FormatProviders()
	if len(ps) != 1 {
		t.Fatalf("want 1 format provider, got %d", len(ps))
	}
	return ps[0]
}

func TestFormatRegistrationViaDescribe(t *testing.T) {
	h := startFormatHost(t, map[string]string{"TESTPLUGIN_FORMATS": "1", "TESTPLUGIN_API": "1.1.0"}, nil)
	regs := h.FormatRegistrations()
	if len(regs) != 1 {
		t.Fatalf("want 1 registration, got %d", len(regs))
	}
	r := regs[0]
	if r.Descriptor.ID != "testplugin.fmt" || r.Descriptor.Name != "Testplugin format" {
		t.Fatalf("descriptor mismatch: %+v", r.Descriptor)
	}
	if r.Descriptor.Priority != 50 {
		t.Fatalf("priority not carried: %+v", r.Descriptor)
	}
	if r.State != StateRunning || r.Provider == nil {
		t.Fatalf("registration not running: %+v", r)
	}
	// The legacy ImportFormats() aggregation still serves the adapter.
	if imps := h.ImportFormats(); len(imps) != 1 || imps[0].Format.ID != "testplugin.fmt" {
		t.Fatalf("ImportFormats adapter shape broken: %+v", imps)
	}
}

func TestFormatRegistrationLegacyList(t *testing.T) {
	// A 1.0.0-negotiated plugin registers through the deprecated
	// importFormats.list (one-cycle adapter): descriptors stay empty,
	// formats carry id/name.
	h := startFormatHost(t, nil, nil) // no TESTPLUGIN_API → answers 1.0.0
	regs := h.FormatRegistrations()
	if len(regs) != 1 {
		t.Fatalf("want 1 registration, got %d", len(regs))
	}
	if regs[0].Descriptor.ID != "testplugin.fmt" || regs[0].Descriptor.Priority != 0 {
		t.Fatalf("legacy registration shape broken: %+v", regs[0].Descriptor)
	}
}

func TestFormatDetectAndConvertRoundTrip(t *testing.T) {
	h := startFormatHost(t, map[string]string{"TESTPLUGIN_FORMATS": "1", "TESTPLUGIN_API": "1.1.0"}, nil)
	p := provider(t, h)

	src := t.TempDir()
	if err := os.WriteFile(filepath.Join(src, "testplugin.txt"), []byte("first\nsecond\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	det, err := p.Detect(context.Background(), "testplugin.fmt", src)
	if err != nil {
		t.Fatal(err)
	}
	if !det.Detected || det.Confidence != 0.9 {
		t.Fatalf("detect verdict wrong: %+v", det)
	}
	if det, err = p.Detect(context.Background(), "testplugin.fmt", t.TempDir()); err != nil || det.Detected {
		t.Fatalf("empty dir should not detect: %+v %v", det, err)
	}

	out, err := p.Convert(context.Background(), "testplugin.fmt", src)
	if err != nil {
		t.Fatal(err)
	}
	defer out.Release()
	if out.Summary.Results != 2 {
		t.Fatalf("want 2 results, got %d", out.Summary.Results)
	}
	if len(out.Files) != 2 || out.Sizes["00000000-result.json"] == 0 {
		t.Fatalf("files wrong: %v %+v", out.Files, out.Sizes)
	}
	raw, err := out.ReadFile("00000000-result.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("result json invalid: %v", err)
	}
	if doc["name"] != "first" {
		t.Fatalf("result content wrong: %v", doc["name"])
	}
	// Scratch is cleaned on Release.
	dir := out.Dir
	out.Release()
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("scratch dir not cleaned")
	}
}

func TestFormatDownPluginDistinctError(t *testing.T) {
	// Plugin-disabled-by-config: the format keeps its registration with
	// a nil provider; detect/convert surface the DISTINCT unavailable
	// error (never a generic unknown-format, never fallthrough).
	root := t.TempDir()
	dir := filepath.Join(root, "testorama.testplugin")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ManifestFile), []byte(formatManifest), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := copyFile(testPluginBin, filepath.Join(dir, "testplugin")); err != nil {
		t.Fatal(err)
	}
	off := false
	h := NewHost(Options{Enabled: true, Dir: root, Plugins: map[string]PluginOptions{
		"testorama.testplugin": {Enabled: &off, Env: map[string]string{"TESTPLUGIN_FORMATS": "1"}},
	}}, nil, nil)
	t.Cleanup(func() { h.Stop(context.Background()) })
	if err := h.Load(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := h.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	regs := h.FormatRegistrations()
	if len(regs) != 1 || regs[0].Provider != nil || regs[0].State != StateDisabled {
		t.Fatalf("down registration wrong: %+v", regs)
	}
	// A provider adapter over the down plugin refuses with the sentinel.
	p := formatProvider{p: h.find("testorama.testplugin")}
	_, err := p.Detect(context.Background(), "testplugin.fmt", "/tmp")
	if !errors.Is(err, ErrFormatUnavailable) {
		t.Fatalf("detect on down plugin: want ErrFormatUnavailable, got %v", err)
	}
	_, err = p.Convert(context.Background(), "testplugin.fmt", "/tmp")
	if !errors.Is(err, ErrFormatUnavailable) {
		t.Fatalf("convert on down plugin: want ErrFormatUnavailable, got %v", err)
	}
	var fe *FormatUnavailableError
	if !errors.As(err, &fe) || fe.PluginID != "testorama.testplugin" || fe.FormatID != "testplugin.fmt" {
		t.Fatalf("unavailable error fields wrong: %+v", fe)
	}
	if !strings.Contains(fe.Error(), "format plugin testorama.testplugin is disabled") {
		t.Fatalf("message contract broken: %q", fe.Error())
	}
}

func TestFormatConvertBudgetProgressResets(t *testing.T) {
	// A convert slower than one budget window survives BECAUSE progress
	// resets the deadline (the hang breaker never trips on a slow
	// healthy convert). Budget 600ms; the fixture sends 3 progress
	// notes at 150ms — total runtime ~450ms with resets.
	h := startFormatHost(t, map[string]string{
		"TESTPLUGIN_FORMATS": "1", "TESTPLUGIN_API": "1.1.0",
		"TESTPLUGIN_PROGRESS_EVERY": "6",
	}, func(o *Options) { o.ConvertTimeout = 600 * time.Millisecond })
	p := provider(t, h)
	src := t.TempDir()
	if err := os.WriteFile(filepath.Join(src, "testplugin.txt"), []byte("x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	// 6 rounds × 150ms = 900ms total > 600ms budget: only progress
	// resets keep it alive.
	out, err := p.Convert(context.Background(), "testplugin.fmt", src)
	if err != nil {
		t.Fatalf("progress-kept convert should survive: %v", err)
	}
	defer out.Release()
}

func TestFormatConvertHangTimesOutWithCancel(t *testing.T) {
	// No progress, no answer: the budget fires, a TimeoutError returns,
	// and a cancel notification went out (the plugin observed it — its
	// log file records the cancel via the cancelled flag path).
	h := startFormatHost(t, map[string]string{
		"TESTPLUGIN_FORMATS": "1", "TESTPLUGIN_API": "1.1.0",
		"TESTPLUGIN_CONVERT_HANG": "1",
	}, func(o *Options) { o.ConvertTimeout = 400 * time.Millisecond })
	p := provider(t, h)
	start := time.Now()
	_, err := p.Convert(context.Background(), "testplugin.fmt", t.TempDir())
	if err == nil {
		t.Fatal("hung convert must fail")
	}
	var te *TimeoutError
	if !errors.As(err, &te) || te.Method != MethodFormatConvert {
		t.Fatalf("want convert TimeoutError, got %v", err)
	}
	if el := time.Since(start); el > 5*time.Second {
		t.Fatalf("convert budget not honored: %v", el)
	}
	// The hang breaker must NOT have disabled the plugin for ONE hung
	// convert: state stays running (threshold is 3).
	if st := h.Statuses()[0].State; st != StateRunning {
		t.Fatalf("single hung convert disabled the plugin: %s", st)
	}
}

func TestFormatConvertHangBreakerDisablesAfterThree(t *testing.T) {
	// THREE silent converts open the circuit breaker (the hang-breaker
	// threshold, same as hooks): every convert returns a TimeoutError,
	// the third trips the breaker — audit TimedOut ×3 then
	// CircuitOpened — and the plugin lands disabled with the distinct
	// unavailable error for further converts. A silently-hanging plugin
	// is never left waiting 15 minutes per call forever.
	sink := &auditSink{}
	h := startFormatHostAudit(t, map[string]string{
		"TESTPLUGIN_FORMATS": "1", "TESTPLUGIN_API": "1.1.0",
		"TESTPLUGIN_CONVERT_HANG": "1",
	}, func(o *Options) {
		o.ConvertTimeout = 300 * time.Millisecond
	}, sink)
	p := provider(t, h)
	src := t.TempDir()
	if err := os.WriteFile(filepath.Join(src, "testplugin.txt"), []byte("x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 3; i++ {
		_, err := p.Convert(context.Background(), "testplugin.fmt", src)
		var te *TimeoutError
		if !errors.As(err, &te) || te.Method != MethodFormatConvert {
			t.Fatalf("convert %d: want convert TimeoutError, got %v", i, err)
		}
		// The breaker fires ON the third (threshold), not after it.
		want := StateRunning
		if i == 3 {
			want = StateDisabled
		}
		if st := h.Statuses()[0].State; st != want {
			t.Fatalf("convert %d: state %s, want %s", i, st, want)
		}
	}
	// The audit trail shows the three timeouts then the open breaker
	// (poll: the breaker's audit rides the timeout path, already fired).
	deadline := time.Now().Add(5 * time.Second)
	for {
		acts := sink.actions()
		timedOut, opened := 0, false
		for _, a := range acts {
			switch a {
			case AuditTimedOut:
				timedOut++
			case AuditCircuitOpened:
				opened = true
			}
		}
		if opened {
			if timedOut != 3 {
				t.Fatalf("want 3 timed-out audits before the breaker, got %d (%v)", timedOut, acts)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("circuit-opened audit never fired: %v", acts)
		}
		time.Sleep(20 * time.Millisecond)
	}
	if st := h.Statuses()[0].State; st != StateDisabled {
		t.Fatalf("three silent converts must disable the plugin, state %s", st)
	}
	// Further converts answer the DISTINCT unavailable error (503
	// law), never another 15-minute wait.
	_, err := p.Convert(context.Background(), "testplugin.fmt", src)
	if !errors.Is(err, ErrFormatUnavailable) {
		t.Fatalf("post-breaker convert: want ErrFormatUnavailable, got %v", err)
	}
}

func TestFormatConvertCallerCancelDoesNotFeedBreaker(t *testing.T) {
	// The CALLER giving up (outer context deadline) is not a plugin
	// hang: repeated caller-cancellations must never open the breaker.
	h := startFormatHost(t, map[string]string{
		"TESTPLUGIN_FORMATS": "1", "TESTPLUGIN_API": "1.1.0",
		"TESTPLUGIN_PROGRESS_EVERY": "100",
	}, func(o *Options) { o.ConvertTimeout = 30 * time.Second })
	p := provider(t, h)
	src := t.TempDir()
	if err := os.WriteFile(filepath.Join(src, "testplugin.txt"), []byte("x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 5; i++ {
		ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
		_, err := p.Convert(ctx, "testplugin.fmt", src)
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("caller cancel %d: want deadline exceeded, got %v", i, err)
		}
		cancel()
	}
	if st := h.Statuses()[0].State; st != StateRunning {
		t.Fatalf("caller cancellations must not open the breaker, state %s", st)
	}
}

func TestFormatConvertCancelAborts(t *testing.T) {
	// Caller gives up mid-convert: the host sends cancel; the plugin
	// (not ignoring it) aborts; the call returns ctx.Canceled promptly.
	h := startFormatHost(t, map[string]string{
		"TESTPLUGIN_FORMATS": "1", "TESTPLUGIN_API": "1.1.0",
		"TESTPLUGIN_PROGRESS_EVERY": "40",
	}, func(o *Options) { o.ConvertTimeout = 30 * time.Second })
	p := provider(t, h)
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err := p.Convert(ctx, "testplugin.fmt", t.TempDir())
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("want deadline exceeded, got %v", err)
	}
	if el := time.Since(start); el > 5*time.Second {
		t.Fatalf("cancel not prompt: %v", el)
	}
}

func TestFormatConvertAdversarialScratch(t *testing.T) {
	cases := []struct {
		env     string
		wantSub string
	}{
		{"symlink", "symlink"},
		{"subdir", "not a regular file"},
		{"oversize", "bytes"},
		{"toomany", "file-count cap"},
		{"garbage-result", "not valid JSON"},
		{"nameless-result", `empty "name"`},
		{"statusless-result", `empty "status"`},
		{"bad-checksum", "checksum mismatch"},
		{"wrong-count", "holds"},
		{"wrong-results", "result files"},
	}
	for _, tc := range cases {
		t.Run(tc.env, func(t *testing.T) {
			h := startFormatHost(t, map[string]string{
				"TESTPLUGIN_FORMATS": "1", "TESTPLUGIN_API": "1.1.0",
				"TESTPLUGIN_SCRATCH":        tc.env,
				"TESTPLUGIN_PROGRESS_EVERY": "1",
				"TESTPLUGIN_OVERSIZE_BYTES": "4096",
			}, func(o *Options) {
				// Shrink the oversize case so it is fast.
				o.ScratchMaxFileBytes = 1024
				o.ScratchMaxFiles = 16
			})
			p := provider(t, h)
			src := t.TempDir()
			if err := os.WriteFile(filepath.Join(src, "testplugin.txt"), []byte("a\nb\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			out, err := p.Convert(context.Background(), "testplugin.fmt", src)
			if err == nil {
				out.Release()
				t.Fatalf("misbehavior %q must be rejected", tc.env)
			}
			if !errors.Is(err, ErrScratchInvalid) {
				t.Fatalf("misbehavior %q: want ErrScratchInvalid, got %v", tc.env, err)
			}
			if !strings.Contains(err.Error(), tc.wantSub) {
				t.Fatalf("misbehavior %q: message %q lacks %q", tc.env, err.Error(), tc.wantSub)
			}
		})
	}
}

// TestFormatScratchReadFileRevalidates pins the post-validation
// TOCTOU defense: the plugin process (or anything sharing the
// filesystem) may swap or grow a scratch file AFTER validation —
// ReadFile rechecks regular-file-ness and the recorded size on every
// read, so a swapped-in symlink or a grown file never reaches ingest.
func TestFormatScratchReadFileRevalidates(t *testing.T) {
	h := startFormatHost(t, map[string]string{
		"TESTPLUGIN_FORMATS": "1", "TESTPLUGIN_API": "1.1.0",
		"TESTPLUGIN_PROGRESS_EVERY": "1",
	}, nil)
	p := provider(t, h)
	src := t.TempDir()
	if err := os.WriteFile(filepath.Join(src, "testplugin.txt"), []byte("a\nb\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := p.Convert(context.Background(), "testplugin.fmt", src)
	if err != nil {
		t.Fatal(err)
	}
	defer out.Release()
	if len(out.Files) != 2 {
		t.Fatalf("want 2 files, got %v", out.Files)
	}
	name := out.Files[0]
	full := filepath.Join(out.Dir, name)

	// Swap in a symlink: ReadFile must refuse (a re-pointable path can
	// escape the scratch root between validation and ingest).
	if err := os.Remove(full); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/etc/passwd", full); err != nil {
		t.Fatal(err)
	}
	if _, err := out.ReadFile(name); err == nil || !strings.Contains(err.Error(), "regular file") {
		t.Fatalf("symlinked scratch file must be refused, got %v", err)
	}

	// Grow past the recorded size: refused (bytes past the validated
	// window were never adversarially checked).
	if err := os.Remove(full); err != nil {
		t.Fatal(err)
	}
	big := make([]byte, out.Sizes[name]+1024)
	if err := os.WriteFile(full, big, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := out.ReadFile(name); err == nil || !strings.Contains(err.Error(), "grew after validation") {
		t.Fatalf("grown scratch file must be refused, got %v", err)
	}

	// Vanished: refused with the honest error.
	if err := os.Remove(full); err != nil {
		t.Fatal(err)
	}
	if _, err := out.ReadFile(name); err == nil || !strings.Contains(err.Error(), "vanished") {
		t.Fatalf("vanished scratch file must be refused, got %v", err)
	}
}

// TestFormatReleaseIdempotentAndConcurrent pins the goroutine-safe
// release: concurrent Release calls (caller + context cleanup) remove
// the scratch dir exactly once and never panic.
func TestFormatReleaseIdempotentAndConcurrent(t *testing.T) {
	h := startFormatHost(t, map[string]string{
		"TESTPLUGIN_FORMATS": "1", "TESTPLUGIN_API": "1.1.0",
		"TESTPLUGIN_PROGRESS_EVERY": "1",
	}, nil)
	p := provider(t, h)
	src := t.TempDir()
	if err := os.WriteFile(filepath.Join(src, "testplugin.txt"), []byte("a\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := p.Convert(context.Background(), "testplugin.fmt", src)
	if err != nil {
		t.Fatal(err)
	}
	dir := out.Dir
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			out.Release()
		}()
	}
	wg.Wait()
	out.Release() // idempotent on top of the concurrent storm
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("scratch dir not cleaned exactly once: %v", err)
	}
}

func TestRequiredPluginFailsStart(t *testing.T) {
	root := t.TempDir()
	h := NewHost(Options{Enabled: true, Dir: root, RequiredIDs: []string{"testorama.junit"}}, nil, nil)
	t.Cleanup(func() { h.Stop(context.Background()) })
	if err := h.Load(context.Background()); err != nil {
		t.Fatal(err)
	}
	err := h.Start(context.Background())
	if err == nil {
		t.Fatal("missing required plugin must fail Start")
	}
	var re *RequiredPluginError
	if !errors.As(err, &re) || re.PluginID != "testorama.junit" {
		t.Fatalf("want RequiredPluginError, got %v", err)
	}
}
