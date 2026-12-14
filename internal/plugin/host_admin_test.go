package plugin

// host_admin_test.go — runtime enable/disable (openspec: add-plugin-system,
// slice 2b): the operator stop/re-arm path, the mid-spawn/mid-backoff
// disable windows, and the state-refusal semantics in-flight hook calls
// see after an API disable.

import (
	"context"
	"errors"
	"testing"
	"time"
)

// adminHost wires a host over a temp root with the reference hello
// plugin and starts it, returning the host and its (locked) audit sink.
func adminHost(t *testing.T, fail string) (*Host, *auditSink) {
	t.Helper()
	root := t.TempDir()
	manifest := `
id: testorama.hello
name: Hello
version: 1.0.0
api: ">=1.0.0 <2.0.0"
entrypoint: ./hello
capabilities: [hook:results.transform, provider:results.format, provider:defects.template, hook:requests.gate]
formats: [hello.fmt]
transforms:
  - hook: transform_results
    fail: ` + fail + `
`
	writePlugin(t, root, "hello", manifest, helloBin, "hello")
	sink := &auditSink{}
	h := NewHost(Options{Enabled: true, Dir: root, Timeout: 2 * time.Second,
		HandshakeTimeout: 5 * time.Second}, nil, sink.record)
	ctx := context.Background()
	if err := h.Load(ctx); err != nil {
		t.Fatalf("load: %v", err)
	}
	if err := h.Start(ctx); err != nil {
		t.Fatalf("start: %v", err)
	}
	t.Cleanup(func() { h.Stop(context.Background()) })
	return h, sink
}

// snapshot returns the audit sink's full collected trail (locked copy).
func (s *auditSink) snapshot() []AuditEvent {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]AuditEvent(nil), s.ev...)
}

func waitState(t *testing.T, h *Host, id string, want State) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		for _, st := range h.Statuses() {
			if st.ID == id && st.State == want {
				return
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("plugin %s never reached %s: %+v", id, want, h.Statuses())
}

func TestAdminDisableEnableRoundTrip(t *testing.T) {
	h, _ := adminHost(t, "fail-open")
	waitState(t, h, "testorama.hello", StateRunning)

	// Disable: state disabled, no process, hooks refuse.
	if err := h.DisablePlugin("testorama.hello", "test disable"); err != nil {
		t.Fatalf("disable: %v", err)
	}
	waitState(t, h, "testorama.hello", StateDisabled)
	if hooks := h.TransformHooks(); len(hooks) != 0 {
		t.Fatalf("disabled plugin must expose no hooks: %d", len(hooks))
	}
	// In-flight calls see the state-based refusal (ErrCircuitOpen), the
	// same surface the breaker leaves.
	if _, err := h.Health(context.Background(), "testorama.hello"); !errors.Is(err, ErrNotRunning) {
		t.Fatalf("health on disabled plugin: %v", err)
	}
	// Idempotent.
	if err := h.DisablePlugin("testorama.hello", "again"); err != nil {
		t.Fatalf("idempotent disable: %v", err)
	}

	// Enable: re-arm, back to running, hooks back.
	if err := h.EnablePlugin("testorama.hello"); err != nil {
		t.Fatalf("enable: %v", err)
	}
	waitState(t, h, "testorama.hello", StateRunning)
	if hooks := h.TransformHooks(); len(hooks) != 1 {
		t.Fatalf("re-armed plugin must expose its transform hook: %d", len(hooks))
	}
	// Enable on a running plugin is refused (only disabled re-arm).
	if err := h.EnablePlugin("testorama.hello"); err == nil {
		t.Fatal("enable must refuse a running plugin")
	}
}

func TestAdminDisableUnknownAndConfig(t *testing.T) {
	h, _ := adminHost(t, "fail-open")
	waitState(t, h, "testorama.hello", StateRunning)
	if err := h.DisablePlugin("no.such.plugin", "x"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown disable: %v", err)
	}
	if err := h.EnablePlugin("no.such.plugin"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown enable: %v", err)
	}

	// A plugin disabled by CONFIG is not API-re-armable (file is the
	// authority): build a second host with enabled: false.
	root := t.TempDir()
	manifest := `
id: testorama.off
name: Off
version: 1.0.0
api: ">=1.0.0 <2.0.0"
entrypoint: ./hello
capabilities: [hook:results.transform]
transforms:
  - hook: transform_results
    fail: fail-open
`
	writePlugin(t, root, "off", manifest, helloBin, "hello")
	off := false
	h2 := NewHost(Options{Enabled: true, Dir: root, Plugins: map[string]PluginOptions{
		"testorama.off": {Enabled: &off},
	}}, nil, nil)
	ctx := context.Background()
	if err := h2.Load(ctx); err != nil {
		t.Fatalf("load: %v", err)
	}
	if err := h2.Start(ctx); err != nil {
		t.Fatalf("start: %v", err)
	}
	t.Cleanup(func() { h2.Stop(context.Background()) })
	waitState(t, h2, "testorama.off", StateDisabled)
	if err := h2.EnablePlugin("testorama.off"); err == nil {
		t.Fatal("config-disabled plugin must refuse API enable")
	}
}

// TestAdminDisableCrashloopingPlugin: a plugin stuck in the restart
// backoff window (no attached process) must ALSO honor the disable — the
// loop-top state check exits supervision instead of respawning. The
// testplugin's "exit" mode dies before every handshake, and a huge
// breaker threshold keeps the loop alive (never auto-disabled).
func TestAdminDisableCrashloopingPlugin(t *testing.T) {
	root := t.TempDir()
	writePlugin(t, root, "tp", testPluginManifest, testPluginBin, "testplugin")
	h := NewHost(Options{Enabled: true, Dir: root, Backoff: 50 * time.Millisecond,
		HandshakeTimeout: time.Second,
		Plugins: map[string]PluginOptions{
			"testorama.testplugin": {Env: map[string]string{"TESTPLUGIN_MODE": "exit"}},
		},
		MaxConsecutiveFailures: 1 << 20}, nil, nil) // never breaker-open: stays in the loop
	ctx := context.Background()
	if err := h.Load(ctx); err != nil {
		t.Fatalf("load: %v", err)
	}
	go func() { _ = h.Start(ctx) }()
	t.Cleanup(func() { h.Stop(context.Background()) })
	// Wait until it is mid-cycle (starting/restarting, no live process).
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if st := h.Statuses(); len(st) == 1 && st[0].State == StateRestarting {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := h.DisablePlugin("testorama.testplugin", "operator stop"); err != nil {
		t.Fatalf("disable mid-backoff: %v", err)
	}
	waitState(t, h, "testorama.testplugin", StateDisabled)
	// The disable must STICK: no respawn, restarts stop climbing.
	n := h.Statuses()[0].Restarts
	time.Sleep(400 * time.Millisecond)
	if st := h.Statuses()[0]; st.State != StateDisabled || st.Restarts > n {
		t.Fatalf("disable did not stick: state=%s restarts %d→%d", st.State, n, st.Restarts)
	}
}

func TestAdminStopThenEnableRefused(t *testing.T) {
	h, _ := adminHost(t, "fail-open")
	waitState(t, h, "testorama.hello", StateRunning)
	h.Stop(context.Background())
	if err := h.EnablePlugin("testorama.hello"); err == nil {
		t.Fatal("enable after host stop must refuse")
	}
}

func TestAdminAuditTrail(t *testing.T) {
	h, sink := adminHost(t, "fail-open")
	waitState(t, h, "testorama.hello", StateRunning)
	if err := h.DisablePlugin("testorama.hello", "why-not"); err != nil {
		t.Fatalf("disable: %v", err)
	}
	if err := h.EnablePlugin("testorama.hello"); err != nil {
		t.Fatalf("enable: %v", err)
	}
	waitState(t, h, "testorama.hello", StateRunning)
	var sawDis, sawEn bool
	for _, ev := range sink.snapshot() {
		if ev.Action == AuditAPIDisabled && ev.PluginID == "testorama.hello" && ev.To == string(StateDisabled) {
			sawDis = true
		}
		if ev.Action == AuditAPIEnabled && ev.PluginID == "testorama.hello" && ev.From == string(StateDisabled) {
			sawEn = true
		}
	}
	if !sawDis || !sawEn {
		t.Fatalf("audit trail must carry the API transitions: disabled=%v enabled=%v", sawDis, sawEn)
	}
}
