package triage

// jssettings_test.go — THE KILL SWITCH oracles (openspec
// add-js-detector-runtime, task 8): triage.js_detectors is a *bool —
// nil = unset = the shipped default OFF, an explicit false survives the
// overlay — wired at service construction; the metadata-only adapter
// owns the js: family while off (no CPU pool is ever built); a live row
// with the switch off classifies kill_switch_off and resolves the
// declared fallback immediately (never a park); the boot plane's half of
// the grammar lives here too (settings.go's applyActiveTypes).

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// triageYAMLDir writes a config dir holding triage.yaml.
func triageYAMLDir(t *testing.T, body string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "triage.yaml"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

// TestJSDetectorsKillSwitchSettings — the pointer pattern's three states
// from triage.yaml and the environment (a configured false is its own
// state, never an unset one), a malformed value fails loudly, the
// detector_cpu_slots knob bounds, and the switch is wired at
// construction (DefaultSettings ships OFF).
func TestJSDetectorsKillSwitchSettings(t *testing.T) {
	for _, k := range []string{"TESTORAMA_TRIAGE_JS_DETECTORS", "TESTORAMA_TRIAGE_DETECTOR_CPU_SLOTS"} {
		t.Setenv(k, "")
	}
	// triage.yaml: true / false (configured) / absent
	if s, err := LoadSettings(triageYAMLDir(t, "js_detectors: true\n")); err != nil || s.JSDetectors == nil || !s.JSDetectorsEnabled() {
		t.Fatalf("yaml true: %+v %v", s.JSDetectors, err)
	}
	if s, err := LoadSettings(triageYAMLDir(t, "js_detectors: false\n")); err != nil || s.JSDetectors == nil || s.JSDetectorsEnabled() {
		t.Fatalf("yaml false is a CONFIGURED off (a non-nil pointer reading false): %+v %v", s.JSDetectors, err)
	}
	if s, err := LoadSettings(triageYAMLDir(t, "poll_interval_ms: 50\n")); err != nil || s.JSDetectors != nil || s.JSDetectorsEnabled() {
		t.Fatalf("absent = unset = nil: %+v %v", s.JSDetectors, err)
	}
	// (the yaml decoder's own refusal names the line and the value — the
	// shape every pointer knob in this file produces)
	if _, err := LoadSettings(triageYAMLDir(t, "js_detectors: maybe\n")); err == nil || !strings.Contains(err.Error(), "maybe") {
		t.Fatalf("a malformed switch must fail loudly naming the offending value, got %v", err)
	}
	if s, err := LoadSettings(triageYAMLDir(t, "detector_cpu_slots: 3\n")); err != nil || s.DetectorCPUSlots != 3 {
		t.Fatalf("detector_cpu_slots: %d %v", s.DetectorCPUSlots, err)
	}
	if _, err := LoadSettings(triageYAMLDir(t, "detector_cpu_slots: 100\n")); err == nil {
		t.Fatal("detector_cpu_slots is bounded")
	}
	// the environment: presence-then-parse — only a set variable is a state
	t.Setenv("TESTORAMA_TRIAGE_JS_DETECTORS", "true")
	if s, err := LoadSettings(""); err != nil || s.JSDetectors == nil || !s.JSDetectorsEnabled() {
		t.Fatalf("env true: %+v %v", s.JSDetectors, err)
	}
	t.Setenv("TESTORAMA_TRIAGE_JS_DETECTORS", "false")
	if s, err := LoadSettings(triageYAMLDir(t, "js_detectors: true\n")); err != nil || s.JSDetectors == nil || s.JSDetectorsEnabled() {
		t.Fatalf("env false overrides the yaml and is a configured off: %+v %v", s.JSDetectors, err)
	}
	t.Setenv("TESTORAMA_TRIAGE_JS_DETECTORS", "")
	if s, err := LoadSettings(""); err != nil || s.JSDetectors != nil {
		t.Fatalf("an unset variable never reads as a configured false: %+v %v", s.JSDetectors, err)
	}
	t.Setenv("TESTORAMA_TRIAGE_JS_DETECTORS", "maybe")
	if _, err := LoadSettings(""); err == nil || !strings.Contains(err.Error(), "TESTORAMA_TRIAGE_JS_DETECTORS") {
		t.Fatalf("a malformed env switch must fail loudly naming it, got %v", err)
	}
	t.Setenv("TESTORAMA_TRIAGE_JS_DETECTORS", "")
	t.Setenv("TESTORAMA_TRIAGE_DETECTOR_CPU_SLOTS", "5")
	if s, err := LoadSettings(""); err != nil || s.DetectorCPUSlots != 5 {
		t.Fatalf("env slots: %d %v", s.DetectorCPUSlots, err)
	}
	t.Setenv("TESTORAMA_TRIAGE_DETECTOR_CPU_SLOTS", "x")
	if _, err := LoadSettings(""); err == nil {
		t.Fatal("a malformed slots value must fail loudly")
	}
	t.Setenv("TESTORAMA_TRIAGE_DETECTOR_CPU_SLOTS", "")

	// wired at construction; the shipped default is OFF
	if DefaultSettings().JSDetectors != nil || DefaultSettings().DetectorCPUSlots != 0 {
		t.Fatal("DefaultSettings ships the switch unset (OFF) and the slots default")
	}
	if NewService(nil, DefaultSettings()).RuntimeEnabled() {
		t.Fatal("a service built on the defaults has the runtime OFF")
	}
	for _, on := range []bool{false, true} {
		st := DefaultSettings()
		st.JSDetectors = &on
		if got := NewService(nil, st).RuntimeEnabled(); got != on {
			t.Fatalf("RuntimeEnabled() = %v, want %v (wired from Settings at construction)", got, on)
		}
	}
}

// TestJSDetectorsBootPlaneGrammar — the boot plane (triage.yaml
// fingerprint.active and its env spelling) is an OPERATOR plane: it
// never names a js detector.
func TestJSDetectorsBootPlaneGrammar(t *testing.T) {
	t.Setenv("TESTORAMA_TRIAGE_FP_ACTIVE", "")
	if _, err := LoadSettings(triageYAMLDir(t, "fingerprint:\n  active:\n    - top\n    - js:g.x\n")); err == nil || !strings.Contains(err.Error(), "operator planes") {
		t.Fatalf("the boot plane must refuse a js: entry naming the operator planes' law, got %v", err)
	}
	t.Setenv("TESTORAMA_TRIAGE_FP_ACTIVE", "top,js:g.x")
	if _, err := LoadSettings(""); err == nil || !strings.Contains(err.Error(), "js:g.x") {
		t.Fatalf("the env spelling refuses too, naming the entry, got %v", err)
	}
	// the plugin family stays nameable at boot
	t.Setenv("TESTORAMA_TRIAGE_FP_ACTIVE", "top,plugin:a")
	if s, err := LoadSettings(""); err != nil || len(s.Fingerprint.PluginTypes) != 1 {
		t.Fatalf("a plugin entry stays lawful at boot: %v %v", s.Fingerprint.PluginTypes, err)
	}
}

// TestJSDetectorsOffIsHonestAboutTheCause — with a live row and the
// switch off the classification is kill_switch_off (not unregistered):
// deterministic, the declared fallback resolves immediately, the park
// path never runs, the mint is born match_source='fallback' — and the
// engine NEVER instantiates (the metadata-only adapter owns the family,
// no CPU pool is built, the seed job never runs a script).
func TestJSDetectorsOffIsHonestAboutTheCause(t *testing.T) {
	e := newParkEnv(t)
	ctx := context.Background()
	if e.svc.RuntimeEnabled() || e.svc.jsPool != nil {
		t.Fatal("the shipped default is OFF and nothing is built")
	}
	e.ensureProject(t)
	row := e.addJSDetector(t, jsOrgDefault, JSTierOrg, jsOrgDefault, "off")
	e.activateJS(t, jsOrgDefault, row, jsCode, "hashOff")

	// THE METADATA-ONLY ADAPTER owns the family while off
	d, ok := e.svc.detectors.DetectorOfType("js:g.off")
	if !ok || d.ID() != JSAdapterID || d.Placement() != PlacementAsync || e.svc.detectors.TypeRole("js:g.off") != RolePrimary {
		t.Fatalf("the metadata-only adapter must answer for the family: %v %v", d, ok)
	}
	if _, err := d.Detect(ctx, nil, nil); err == nil {
		t.Fatal("the metadata-only adapter registers no execution path")
	}

	e.setPolicy(t, "p1", `{"enabled":["js:g.off","top","bottom"],"primary":"js:g.off","fallback":"bottom"}`)
	if cl := e.classify(t, inAsync("o1"), "js:g.off"); cl.cause != ParkCauseKillSwitch || !cl.deterministic {
		t.Fatalf("live row + switch off: got %+v, want kill_switch_off/deterministic", cl)
	}
	// ingest: the declared fallback resolves IMMEDIATELY, the park never runs
	e.seedResultInOrg(t, "p1", "l1", "o1", "oc1", "failed", "boom off", "at Off.Code (o.ts:1)")
	e.poll(t)
	e.awaitNoRetriageLane(t)
	if got := e.parkCount(t, "o1", "js:g.off"); got != 0 {
		t.Fatalf("a switched-off runtime never parks, got %d rows", got)
	}
	sg := e.openSuggestionOf(t, "p1", FPTypeBottom)
	if sg == nil {
		t.Fatal("the queue row carries the declared fallback's identity (bottom)")
	}
	out, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	e.awaitNoRetriageLane(t)
	var ms string
	if err := e.d.Read.QueryRowContext(ctx, `SELECT match_source FROM defects WHERE id = ?`, out.DefectID).Scan(&ms); err != nil || ms != MatchFallback {
		t.Fatalf("the switched-off mint is born match_source='fallback': %q %v", ms, err)
	}
	// the engine never instantiated: no pool, no construction error, no job
	e.svc.jsMu.Lock()
	built, buildErr := e.svc.jsPool != nil, e.svc.jsPoolErr != nil
	e.svc.jsMu.Unlock()
	if built || buildErr {
		t.Fatalf("OFF means the engine NEVER instantiates: pool built=%v err=%v", built, buildErr)
	}
	if n := e.count(t, `SELECT COUNT(*) FROM result_fingerprints WHERE detector_id = ?`, row); n != 0 {
		t.Fatalf("no script ran while off, but %d facts carry the row", n)
	}
	// the seed job never schedules a js unit while off
	if err := e.svc.seedDiscover(ctx); err != nil {
		t.Fatal(err)
	}
	e.svc.seedState.mu.Lock()
	for _, u := range e.svc.seedState.pending {
		if u.fpType == "js:g.off" {
			e.svc.seedState.mu.Unlock()
			t.Fatal("the seed job never schedules a js unit while the runtime is off")
		}
	}
	e.svc.seedState.mu.Unlock()

	// the switch ON, the same row: the healthy arm; and with the row gone
	// BOTH states read unregistered (the slug never existed)
	e.svc.jsDetectorsOn = func() bool { return true }
	if cl := e.classify(t, inAsync("o2"), "js:g.off"); cl.cause != ParkCauseNoFactYet || cl.deterministic {
		t.Fatalf("switch on: got %+v, want no_fact_yet/transient", cl)
	}
	if _, err := e.d.Write.ExecContext(ctx, `UPDATE js_detectors SET deleted_at = ? WHERE id = ?`, nowMillis(), row); err != nil {
		t.Fatal(err)
	}
	if cl := e.classify(t, inAsync("o3"), "js:g.off"); cl.cause != ParkCauseUnregistered {
		t.Fatalf("row gone, switch on: got %+v, want unregistered", cl)
	}
	e.svc.jsDetectorsOn = nil
	if cl := e.classify(t, inAsync("o4"), "js:g.off"); cl.cause != ParkCauseUnregistered {
		t.Fatalf("row gone, switch off: got %+v, want unregistered (not kill_switch_off)", cl)
	}
}
