package triage

// plugindetector_main_test.go — the REAL test plugin binary for the
// internal/triage rows of design section 5's adversarial table
// (add-detector-plugin-protocol, task 1: H7, H8, H9, F2, G8, G12 live
// here because they need the consumer, the park or the group's enabled
// set) and the composition gate's order law (task 9c). TestMain builds
// internal/plugin/testplugin once into a private temp dir and REMOVES
// it after the run (the binary is not the package's TestMain's leak),
// and removes the database template's root after the run (openspec
// add-db-template-fixture, design 7: the exit m.Run returns from is
// the binary's own removal; the next build sweeps a timeout's).

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/plugin"
	"github.com/burgdev/testorama/internal/testutil/dbtemplate"
)

var triageTestPluginBin string // built internal/plugin/testplugin

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "testorama-plugin-bins-")
	if err != nil {
		fmt.Fprintln(os.Stderr, "testplugin build:", err)
		os.Exit(1)
	}
	here, _ := os.Getwd()
	triageTestPluginBin = filepath.Join(dir, "testplugin")
	cmd := exec.Command("go", "build", "-o", triageTestPluginBin, "./testplugin") //nolint:gosec // G204: the suite's own build: go build of this repository's test plugin (./testplugin, a constant) into the TestMain's temp dir; the binary and the argv are the test's own (fix-lint-gosec, R-LG-6)
	cmd.Dir = filepath.Join(here, "..", "plugin")
	if out, err := cmd.CombinedOutput(); err != nil {
		_ = os.RemoveAll(dir)
		fmt.Fprintf(os.Stderr, "building ./testplugin: %v\n%s", err, out)
		os.Exit(1)
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	// The database template's root is the binary's own (internal/testutil/
	// dbtemplate, openspec add-db-template-fixture, design 7): removed on
	// the exit m.Run returns from, and a failed removal turns a zero code
	// into one, as a leak of this binary's own root is its failure.
	if err := dbtemplate.Remove(); err != nil {
		fmt.Fprintf(os.Stderr, "dbtemplate TestMain: %v\n", err)
		if code == 0 {
			code = 1
		}
	}
	os.Exit(code)
}

// --- the fixture ---------------------------------------------------------------

// triagePluginManifest renders a detector plugin's manifest: one
// detector (id slug) serving one plugin:<slug> type with the role.
func triagePluginManifest(id, slug, role string) string {
	return `
id: ` + id + `
name: ` + id + `
version: 1.0.0
api: ">=1.2.0 <2.0.0"
entrypoint: ./testplugin
capabilities: [provider:triage.detector]
detectors:
  - id: ` + slug + `
    types:
      - {name: plugin:` + slug + `, role: ` + role + `}
`
}

// triagePlugin is one detector plugin fixture: its manifest identity
// (id, slug, role) and the double's knobs (mode — "" = the lawful "ok"
// double — env, call timeout).
type triagePlugin struct {
	id, slug, role string
	mode           string
	env            map[string]string
	timeout        time.Duration // the plugin's per-call budget (0 = the host default)
	disabled       bool          // plugins.yaml enabled: false (the operator's switch)
	// hostBackoff, when set on the FIRST fixture, is the host's restart
	// backoff: the deterministic respawn gap between a crash and the
	// next spawn (the plugin sits in restarting with no process attached).
	hostBackoff time.Duration
	// hostMaxFailures, when set on the FIRST fixture, raises the host's own
	// circuit-breaker streak limit (MaxConsecutiveFailures, 0 → 3), so a
	// crash-every-call double trips only the PER-ORG breaker the oracle
	// is about and the host never disables the plugin under it.
	hostMaxFailures int
}

// pluginFixture holds a started real plugin host wired into a service.
type pluginFixture struct {
	host *plugin.Host
	svc  *Service
	mu   sync.Mutex
	aud  []plugin.AuditEvent
}

// startPlugins is loadPlugins + Start. A start refusal (a plugin that
// settles disabled — the H5/G13 arcs) is fatal unless allowStartErr is set.
func startPlugins(t *testing.T, svc *Service, allowStartErr bool, ps ...triagePlugin) *pluginFixture {
	t.Helper()
	fx := loadPlugins(t, svc, ps...)
	if err := fx.host.Start(context.Background()); err != nil && !allowStartErr {
		t.Fatalf("plugin host Start: %v", err)
	}
	svc.AttachPluginDetectors(fx.host)
	return fx
}

// loadPlugins writes the fixtures' plugin dirs under one root, builds
// the host, LOADS it (no process) and wires it into the service
// (AttachPluginDetectors — the server's call at every host load): the
// plugins read `loaded`.
func loadPlugins(t *testing.T, svc *Service, ps ...triagePlugin) *pluginFixture {
	t.Helper()
	root := t.TempDir()
	opts := plugin.Options{Enabled: true, Dir: root, Plugins: map[string]plugin.PluginOptions{}}
	fx := &pluginFixture{svc: svc}
	for _, p := range ps {
		dir := filepath.Join(root, p.id)
		if err := os.MkdirAll(dir, 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, plugin.ManifestFile), []byte(triagePluginManifest(p.id, p.slug, p.role)), 0o600); err != nil {
			t.Fatal(err)
		}
		raw, err := os.ReadFile(triageTestPluginBin) //nolint:gosec // G304: triageTestPluginBin, the path of this suite's own binary built by TestMain into its temp dir, read back to seed the plugin dir (fix-lint-gosec, R-LG-4)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "testplugin"), raw, 0o755); err != nil { //nolint:gosec // G306: the test plugin binary written 0755 so the host can exec it; G703: the test's own temp plugin dir (root, a t.TempDir child) joined with the constant name testplugin (fix-lint-gosec, R-LG-3, R-LG-4)
			t.Fatal(err)
		}
		// the double reports provider:triage.detector only with a mode set:
		// a mode-less fixture is the lawful, deterministic double
		mode := p.mode
		if mode == "" {
			mode = "ok"
		}
		env := map[string]string{"TESTPLUGIN_API": "1.2.0", "TESTORAMA_TESTPLUGIN_DETECTOR_MODE": mode,
			"TESTPLUGIN_DETECTOR_TYPE": p.slug, "TESTPLUGIN_DETECTOR_ROLE": p.role}
		for k, v := range p.env {
			env[k] = v
		}
		po := plugin.PluginOptions{Env: env}
		po.Timeout = p.timeout
		if p.disabled {
			off := false
			po.Enabled = &off
		}
		opts.Plugins[p.id] = po
	}
	if len(ps) > 0 && ps[0].hostBackoff > 0 {
		opts.Backoff = ps[0].hostBackoff
	}
	if len(ps) > 0 && ps[0].hostMaxFailures > 0 {
		opts.MaxConsecutiveFailures = ps[0].hostMaxFailures
	}
	h := plugin.NewHost(opts, slog.New(slog.NewTextHandler(io.Discard, nil)), func(e plugin.AuditEvent) {
		fx.mu.Lock()
		fx.aud = append(fx.aud, e)
		fx.mu.Unlock()
	})
	fx.host = h
	t.Cleanup(func() {
		h.Stop(context.Background())
		svc.AttachPluginDetectors(nil)
	})
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("plugin host Load: %v", err)
	}
	svc.AttachPluginDetectors(h)
	return fx
}

// actions lists the audit actions the fixture saw, in order.
func (f *pluginFixture) actions() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]string, len(f.aud))
	for i, e := range f.aud {
		out[i] = e.Action
	}
	return out
}

// state answers the plugin's host state ("" for an unknown id).
func (f *pluginFixture) state(id string) plugin.State {
	for _, st := range f.host.Statuses() {
		if st.ID == id {
			return st.State
		}
	}
	return ""
}

// waitState waits for the plugin to reach a state.
func (f *pluginFixture) waitState(t *testing.T, id string, want plugin.State, what string) {
	t.Helper()
	waitFor(t, 15*time.Second, func() bool { return f.state(id) == want }, what)
}

// waitFor polls cond until it holds or the timeout fires.
func waitFor(t *testing.T, d time.Duration, cond func() bool, what string) {
	t.Helper()
	deadline := time.Now().Add(d)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}
