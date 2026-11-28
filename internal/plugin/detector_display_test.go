package plugin

// detector_display_test.go — THE DISPLAY ORACLE (design 2.1, THE LAST
// VALID DESCRIBE IS KEPT FOR DISPLAY; ruled at f6752887 on the wiring
// lane's report): a detector's name, description, warning and confidence
// come from the describe, and the describe belongs to the process that
// answered it. While that process is down, restarting, disabled or
// stopped, the snapshot keeps the DISPLAY fields of the last valid
// describe — they are the plugin's declaration, true until its next
// describe — and clears them only when the plugin is removed or its
// manifest changes. An operator's disable used to blank the row's name in
// the very state where a reader needs it: rows (a), (b) and the verbatim
// row were red first against that host.
//
// A kept copy is display text only: Described stays false (there is no
// live describe), the compiled schema is not kept (DetectorCompiledSchema
// answers only while running), and generation, needs, config schema and
// the role are empty — never a formula, never a schema, and the role
// always comes from the manifest.

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// displayFields is what a kept copy may carry, read off one registration
// whose detector declares one type.
type displayFields struct {
	name, description               string
	confidence, strictness, warning string
}

func displayOf(reg DetectorRegistration) displayFields {
	var d displayFields
	d.name, d.description = reg.Desc.Name, reg.Desc.Description
	if len(reg.Desc.Types) == 1 {
		d.confidence, d.strictness, d.warning = reg.Desc.Types[0].Confidence, reg.Desc.Types[0].Strictness, reg.Desc.Types[0].Warning
	}
	return d
}

// liveDisplay reads the running plugin's describe and checks it carries
// what the rows need (the double's lawful describe names itself).
func liveDisplay(t *testing.T, h *Host) displayFields {
	t.Helper()
	reg, tr, ok := h.DetectorSnapshot().Type("plugin:failing-file")
	if !ok || !reg.Described || tr.State != DetectorStateRunning {
		t.Fatalf("a running plugin is described: found %v described %v state %s", ok, reg.Described, tr.State)
	}
	d := displayOf(reg)
	if d.name == "" || d.description == "" || d.confidence == "" || d.strictness == "" {
		t.Fatalf("the live describe carries the display fields: %+v", d)
	}
	return d
}

// assertKept asserts a registration whose describe is not live: the state
// wanted, Described false, no compiled schema, the non-display describe
// fields empty, the manifest's role — and exactly the display fields wanted.
func assertKept(t *testing.T, h *Host, st DetectorTypeState, want displayFields) {
	t.Helper()
	reg, tr, ok := h.DetectorSnapshot().Type("plugin:failing-file")
	if !ok {
		t.Fatal("the declared type is in the snapshot")
	}
	if tr.State != st {
		t.Fatalf("state = %s, want %s", tr.State, st)
	}
	if reg.Described {
		t.Fatal("a kept copy is not a live describe: Described = true")
	}
	if reg.Compiled != nil {
		t.Fatal("a kept copy keeps no compiled schema")
	}
	if got := displayOf(reg); got != want {
		t.Fatalf("kept display = %+v, want %+v", got, want)
	}
	// What is kept finds its reader by id and by type name; everything
	// else of a descriptor is empty.
	if reg.Desc.ID != "failing-file" || reg.Desc.Generation != "" || reg.Desc.Needs != nil || reg.Desc.ConfigSchema != nil {
		t.Fatalf("a kept copy is display text only: generation, needs and config schema must be empty, got %+v", reg.Desc)
	}
	if len(reg.Desc.Types) != 1 || reg.Desc.Types[0].Name != "plugin:failing-file" || reg.Desc.Types[0].Role != "" {
		t.Fatalf("a kept copy names its type and takes the role from the manifest: %+v", reg.Desc.Types)
	}
	if tr.Role != "primary" {
		t.Fatalf("the role always comes from the manifest: %q", tr.Role)
	}
}

// assertNeverDescribed asserts a registration no process ever described:
// no display fields at all, and the manifest's role.
func assertNeverDescribed(t *testing.T, h *Host, typeName string, st DetectorTypeState) {
	t.Helper()
	reg, tr, ok := h.DetectorSnapshot().Type(typeName)
	if !ok {
		t.Fatalf("%s is in the snapshot", typeName)
	}
	if tr.State != st || tr.Role != "primary" {
		t.Fatalf("state %s role %q, want %s and the manifest's primary", tr.State, tr.Role, st)
	}
	if reg.Described || reg.Compiled != nil || reg.Desc.ID != "" || reg.Desc.Name != "" || reg.Desc.Description != "" ||
		reg.Desc.Generation != "" || reg.Desc.Needs != nil || reg.Desc.ConfigSchema != nil || len(reg.Desc.Types) != 0 {
		t.Fatal("never described: no describe, no display fields, no schema; the editor shows the type name alone")
	}
}

// (a) A described plugin the operator disables: the snapshot keeps the
// name, description, warning, confidence (and strictness) of the last
// valid describe with the state disabled, and a re-enabled plugin's fresh
// describe is live again.
func TestDetectorDisplayKeptWhenTheOperatorDisables(t *testing.T) {
	h := startDetectorHost(t, "ok", nil, nil, nil, false)
	want := liveDisplay(t, h)
	if err := h.DisablePlugin(detPluginID, "test"); err != nil {
		t.Fatalf("DisablePlugin: %v", err)
	}
	assertKept(t, h, DetectorStateDisabled, want)
	if err := h.EnablePlugin(detPluginID); err != nil {
		t.Fatalf("EnablePlugin: %v", err)
	}
	waitRunning(t, h)
	if got := liveDisplay(t, h); got != want {
		t.Fatalf("the respawn's describe = %+v, want the same declaration %+v", got, want)
	}
}

// (b) The same across a crash into restarting (the window held open by a
// long backoff, which Stop interrupts) and after a stop.
func TestDetectorDisplayKeptAcrossCrashRestartAndStop(t *testing.T) {
	h := startDetectorHost(t, "crash", nil, func(o *Options) { o.Backoff = 30 * time.Second }, nil, false)
	want := liveDisplay(t, h)
	if _, err := onlyProvider(t, h).Detect(context.Background(), "failing-file", nil, twoInputs); !errors.Is(err, ErrPluginDead) {
		t.Fatalf("the crash call: want ErrPluginDead, got %v", err)
	}
	p := h.find(detPluginID)
	waitUntil(t, 10*time.Second, func() bool {
		p.mu.Lock()
		defer p.mu.Unlock()
		return p.proc == nil && p.state == StateRestarting
	}, "the respawn gap (restarting, no process)")
	assertKept(t, h, DetectorStateDown, want)
	h.Stop(context.Background())
	if detState(h) != StateStopped {
		t.Fatalf("state after Stop = %s, want stopped", detState(h))
	}
	assertKept(t, h, DetectorStateDown, want)
}

// The describe verbatim: the kept copy is the describe's own text, field
// for field — values unlike the double's lawful describe, stored the way
// the registration path stores a validated describe.
func TestDetectorDisplayKeepsTheDescribeVerbatim(t *testing.T) {
	h := startDetectorHost(t, "ok", nil, nil, nil, false)
	desc := DetectorDescriptor{
		ID: "failing-file", Name: "The failing file", Description: "One defect per failing file.",
		Generation: "9", Needs: []string{"status"}, ConfigSchema: json.RawMessage(`{"type":"object"}`),
		Types: []DetectorTypeDescriptor{{Name: "plugin:failing-file", Role: "primary", Confidence: "low", Strictness: "assertion", Warning: "Merges by file: read before enabling."}},
	}
	h.find(detPluginID).setDetectors([]describedDetector{{Desc: desc}})
	want := displayFields{name: "The failing file", description: "One defect per failing file.", confidence: "low", strictness: "assertion", warning: "Merges by file: read before enabling."}
	if reg, _, _ := h.DetectorSnapshot().Type("plugin:failing-file"); !reg.Described || displayOf(reg) != want {
		t.Fatalf("the live describe reads back verbatim: %+v", reg)
	}
	if err := h.DisablePlugin(detPluginID, "test"); err != nil {
		t.Fatalf("DisablePlugin: %v", err)
	}
	assertKept(t, h, DetectorStateDisabled, want)
}

// (c) The plugin directory removed and the host reloaded: nothing is kept
// — the copy went with the plugin's state.
func TestDetectorDisplayGoneWhenThePluginIsRemoved(t *testing.T) {
	root := t.TempDir()
	opts := Options{Enabled: true, Dir: root, Plugins: map[string]PluginOptions{detPluginID: {Env: detectorEnv("ok", nil)}}}
	writePlugin(t, root, "det", detectorManifest, testPluginBin, "testplugin")
	h := NewHost(opts, nil, nil)
	t.Cleanup(func() { h.Stop(context.Background()) })
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := h.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	liveDisplay(t, h)
	h.Stop(context.Background())
	if err := os.RemoveAll(filepath.Join(root, "det")); err != nil {
		t.Fatal(err)
	}
	h2 := NewHost(opts, nil, nil)
	t.Cleanup(func() { h2.Stop(context.Background()) })
	if err := h2.Load(context.Background()); err != nil {
		t.Fatalf("Load after removal: %v", err)
	}
	if n := len(h2.DetectorSnapshot().Detectors); n != 0 {
		t.Fatalf("a removed plugin keeps nothing: %d registration(s) after the reload", n)
	}
}

// (d) A changed manifest on reload: the kept copy is gone — the plugin
// state is rebuilt, so nothing of the old describe survives, on the same
// host object or on a new one, and a detector the reload declares for the
// first time starts with no display name.
func TestDetectorDisplayGoneWhenTheManifestChanges(t *testing.T) {
	root := t.TempDir()
	writePlugin(t, root, "det", detectorManifest, testPluginBin, "testplugin")

	t.Run("the same host, reloaded", func(t *testing.T) {
		h := NewHost(Options{Enabled: true, Dir: root, Plugins: map[string]PluginOptions{detPluginID: {Env: detectorEnv("ok", nil)}}}, nil, nil)
		t.Cleanup(func() { h.Stop(context.Background()) })
		if err := h.Load(context.Background()); err != nil {
			t.Fatalf("Load: %v", err)
		}
		if err := h.Start(context.Background()); err != nil {
			t.Fatalf("Start: %v", err)
		}
		liveDisplay(t, h)
		h.Stop(context.Background())
		// The operator edits the manifest (its plugin name): the reload
		// rebuilds the plugin state, and the snapshot reads never-described.
		edited := strings.Replace(detectorManifest, "name: Detector testplugin", "name: Detector testplugin (edited)", 1)
		writePlugin(t, root, "det", edited, testPluginBin, "testplugin")
		if err := h.Load(context.Background()); err != nil {
			t.Fatalf("Load after the edit: %v", err)
		}
		assertNeverDescribed(t, h, "plugin:failing-file", DetectorStateStarting)
		// (A stopped host never starts again: the reload path builds a
		// new host, which the next sub-test runs.)
		writePlugin(t, root, "det", detectorManifest, testPluginBin, "testplugin") // for the next sub-test
	})

	t.Run("a detector the reload declares for the first time", func(t *testing.T) {
		renamed := strings.ReplaceAll(detectorManifest, "failing-file", "renamed")
		writePlugin(t, root, "det", renamed, testPluginBin, "testplugin")
		h := NewHost(Options{Enabled: true, Dir: root, Plugins: map[string]PluginOptions{detPluginID: {Env: detectorEnv("ok", map[string]string{"TESTPLUGIN_DETECTOR_TYPE": "renamed"})}}}, nil, nil)
		t.Cleanup(func() { h.Stop(context.Background()) })
		if err := h.Load(context.Background()); err != nil {
			t.Fatalf("Load: %v", err)
		}
		if _, _, ok := h.DetectorSnapshot().Type("plugin:failing-file"); ok {
			t.Fatal("the old type is no longer declared")
		}
		assertNeverDescribed(t, h, "plugin:renamed", DetectorStateStarting)
		if err := h.Start(context.Background()); err != nil {
			t.Fatalf("Start: %v", err)
		}
		reg, _, _ := h.DetectorSnapshot().Type("plugin:renamed")
		if !reg.Described || reg.Desc.Name != "Testplugin renamed" {
			t.Fatalf("the new detector describes under its own name: %+v", reg)
		}
	})
}

// (e) A plugin no process ever described has no display name — loaded and
// never started, and running below the detector wire's minor — and the
// role is the manifest's.
func TestDetectorDisplayNeverDescribedIsEmpty(t *testing.T) {
	h := detectorHost(t, "ok", nil, nil, nil, nil)
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	assertNeverDescribed(t, h, "plugin:failing-file", DetectorStateStarting)

	h2 := detectorHostIn(t, strings.Replace(detectorManifest, `">=1.2.0 <2.0.0"`, `">=1.0.0 <2.0.0"`, 1), "", map[string]string{
		"TESTPLUGIN_API":        "1.1.0",
		"TESTPLUGIN_EXTRA_CAPS": CapTriageDetector,
	}, nil, nil, nil)
	if err := h2.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := h2.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	assertNeverDescribed(t, h2, "plugin:failing-file", DetectorStateUnavailable)
}

// (f) The compiled schema of a kept describe is not kept:
// DetectorCompiledSchema answers only while running, as the review of
// record ruled, and the snapshot's registration carries no schema either.
func TestDetectorDisplayKeepsNoCompiledSchema(t *testing.T) {
	h := startDetectorHost(t, "ok", map[string]string{"TESTPLUGIN_DETECTOR_SCHEMA": `{"type":"object"}`}, nil, nil, false)
	if _, ok := h.DetectorCompiledSchema(detPluginID, "failing-file"); !ok {
		t.Fatal("a described, running plugin exposes its compiled schema")
	}
	if reg, _, _ := h.DetectorSnapshot().Type("plugin:failing-file"); !reg.Described || reg.Compiled == nil || reg.Desc.ConfigSchema == nil {
		t.Fatalf("the live registration carries the schema: %+v", reg)
	}
	if err := h.DisablePlugin(detPluginID, "test"); err != nil {
		t.Fatalf("DisablePlugin: %v", err)
	}
	if _, ok := h.DetectorCompiledSchema(detPluginID, "failing-file"); ok {
		t.Fatal("a disabled plugin answers no schema: a kept copy is display text, never a validator")
	}
	assertKept(t, h, DetectorStateDisabled, displayFields{name: "Testplugin failing-file", description: "One defect per failing file (the test double).", confidence: "high", strictness: "window", warning: ""})
}

// A refused describe never becomes the kept display (the review's M7: a
// mutation that stored refused text on both refusal paths of the
// registration left every other row green). The first spawn describes
// lawfully; on every respawn the double leaves its type out of the
// describe, and the host refuses that (design 2.2: a declared type is
// missing) until the breaker disables the plugin. Through the arc and at
// its end the kept fields are the FIRST describe's: a reader samples the
// snapshot all along and finds nothing else.
func TestDetectorDisplayARefusedDescribeNeverReplacesTheKeptOne(t *testing.T) {
	env, _ := seamRecorder(t) // the recorder only gives the double a spawn file's sibling dir to live in
	env["TESTPLUGIN_SPAWN_FILE"] = filepath.Join(t.TempDir(), "spawns")
	env["TESTPLUGIN_DETECTOR_RESPAWN"] = "drop-type"
	sink := &auditSink{}
	h := startDetectorHost(t, "crash", env, func(o *Options) { o.Backoff = 50 * time.Millisecond }, sink, false)
	prov := onlyProvider(t, h)
	want := liveDisplay(t, h)

	// The sampler: any snapshot read while the arc runs that shows
	// something other than the first describe's display.
	stop := make(chan struct{})
	defer close(stop)
	foreign := make(chan displayFields, 64)
	go func() {
		for {
			select {
			case <-stop:
				return
			default:
			}
			if reg, _, ok := h.DetectorSnapshot().Type("plugin:failing-file"); ok {
				if got := displayOf(reg); got != want {
					// Bounded and stoppable: past 64 foreign readings the
					// sampler must not wedge on the channel (R-2).
					select {
					case foreign <- got:
					case <-stop:
						return
					}
				}
			}
			time.Sleep(2 * time.Millisecond)
		}
	}()

	if _, err := prov.Detect(context.Background(), "failing-file", nil, twoInputs); !errors.Is(err, ErrPluginDead) {
		t.Fatalf("the crash call: want ErrPluginDead, got %v", err)
	}
	waitUntil(t, 10*time.Second, func() bool { return detState(h) == StateDisabled }, "the refused respawns to disable the plugin")
	select {
	case got := <-foreign:
		t.Fatalf("a refused describe became the kept display during the arc: got %+v, want the first describe %+v", got, want)
	default:
	}
	if n := countActions(sink, AuditDetectorDescribeRejected); n != 2 {
		t.Fatalf("describe refusals = %d, want 2 (one per respawn): %v", n, sink.actions())
	}
	assertKept(t, h, DetectorStateDisabled, want)
}
