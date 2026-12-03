package plugin

// detector_adversary_test.go — THE ORACLE FIRST (openspec
// add-detector-plugin-protocol, task 1, zone P): the plugin-package rows
// of design section 5's adversarial table, one test per row id and named
// by it, every one driven against the REAL test plugin process through
// the REAL host (the rows that need the consumer or the park — H7, H8,
// H9, F2, G8, G12 — live in internal/triage). The manifest, ownership
// and describe rows of design 2.1 and 2.2 ride the same file: they are
// the load-time and registration-time half of the same wire.
//
// No test here is skipped. A row the host cannot judge alone (F3's
// determinism) pins the FIXTURE's contract and the host's honest
// pass-through, so the triage probe has a premise to test against.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

// --- fixtures -------------------------------------------------------------------

const detPluginID = "testorama.detector"

// detectorManifest declares one detector and its primary type: the
// load-time half of provider:triage.detector.
const detectorManifest = `
id: testorama.detector
name: Detector testplugin
version: 1.0.0
api: ">=1.2.0 <2.0.0"
entrypoint: ./testplugin
capabilities: [provider:triage.detector]
detectors:
  - id: failing-file
    types:
      - {name: plugin:failing-file, role: primary}
`

// dupManifestTmpl lets two plugins declare the SAME type (the
// ownership-conflict rows).
const dupManifestTmpl = `
id: %s
name: %s
version: 1.0.0
api: ">=1.2.0 <2.0.0"
entrypoint: ./testplugin
capabilities: [provider:triage.detector]
detectors:
  - id: dup
    types:
      - {name: plugin:dup, role: primary}
`

// twoInputs is the standing batch: two failures whose lawful Keys differ.
var twoInputs = []DetectorDetectInput{
	{Status: "failed", Message: "shop.spec.ts\n    at checkout (shop.spec.ts:3:9)"},
	{Status: "failed", Message: "cart.spec.ts"},
}

var twoKeys = []string{"failed\nshop.spec.ts\n", "failed\ncart.spec.ts\n"}

// detectorEnv is the plugin environment of one detector double: the
// mode switch plus any knob.
func detectorEnv(mode string, extra map[string]string) map[string]string {
	e := map[string]string{"TESTPLUGIN_API": "1.2.0"}
	if mode != "" {
		e["TESTORAMA_TESTPLUGIN_DETECTOR_MODE"] = mode
	}
	for k, v := range extra {
		e[k] = v
	}
	return e
}

// detectorHost builds (cleanup registered) an UNSTARTED host over one
// detector-capable testplugin running mode.
func detectorHost(t *testing.T, mode string, extra map[string]string, mutate func(*Options), logger *slog.Logger, sink *auditSink) *Host {
	t.Helper()
	return detectorHostIn(t, detectorManifest, mode, extra, mutate, logger, sink)
}

// detectorHostIn is detectorHost over another manifest body.
func detectorHostIn(t *testing.T, manifest, mode string, extra map[string]string, mutate func(*Options), logger *slog.Logger, sink *auditSink) *Host {
	t.Helper()
	root := t.TempDir()
	writePlugin(t, root, "det", manifest, testPluginBin, "testplugin")
	opts := Options{Enabled: true, Dir: root, Plugins: map[string]PluginOptions{
		detPluginID: {Env: detectorEnv(mode, extra)},
	}}
	if mutate != nil {
		mutate(&opts)
	}
	var auditFn AuditFunc
	if sink != nil {
		auditFn = sink.record
	}
	h := NewHost(opts, logger, auditFn)
	t.Cleanup(func() { h.Stop(context.Background()) })
	return h
}

// setDetTimeout pins the plugin's per-call budget.
func setDetTimeout(o *Options, d time.Duration) {
	po := o.Plugins[detPluginID]
	po.Timeout = d
	o.Plugins[detPluginID] = po
}

// startDetectorHost is detectorHost + Load + Start (a start refusal is
// fatal unless allowStartErr is set — the H5 and G13 arcs expect one).
func startDetectorHost(t *testing.T, mode string, extra map[string]string, mutate func(*Options), sink *auditSink, allowStartErr bool) *Host {
	t.Helper()
	h := detectorHost(t, mode, extra, mutate, nil, sink)
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := h.Start(context.Background()); err != nil && !allowStartErr {
		t.Fatalf("Start: %v", err)
	}
	return h
}

// startGarbageHost boots a garbage double whose FIRST process answers
// the variant once; a restarted process answers lawfully (the spawn
// counter file tells the second spawn it is not the first).
func startGarbageHost(t *testing.T, variant string, mutate func(*Options), sink *auditSink) *Host {
	t.Helper()
	return startDetectorHost(t, "garbage", map[string]string{
		"TESTPLUGIN_DETECTOR_GARBAGE": variant,
		"TESTPLUGIN_SPAWN_FILE":       filepath.Join(t.TempDir(), "spawns"),
	}, mutate, sink, false)
}

func onlyProvider(t *testing.T, h *Host) DetectorProvider {
	t.Helper()
	ps := h.DetectorProviders()
	if len(ps) != 1 {
		t.Fatalf("want exactly 1 detector provider, got %d (state %s)", len(ps), detState(h))
	}
	return ps[0]
}

func providerFor(t *testing.T, h *Host, id string) DetectorProvider {
	t.Helper()
	for _, p := range h.DetectorProviders() {
		if p.ID() == id {
			return p
		}
	}
	t.Fatalf("no detector provider for %s (state %s)", id, detState(h))
	return nil
}

// detect is a Detect of the "failing-file" detector that must succeed.
func detect(t *testing.T, prov DetectorProvider, in []DetectorDetectInput) DetectorDetectOutcome {
	t.Helper()
	return detectAs(t, prov, "failing-file", in)
}

// detectAs is detect for another detector id.
func detectAs(t *testing.T, prov DetectorProvider, detectorID string, in []DetectorDetectInput) DetectorDetectOutcome {
	t.Helper()
	out, err := prov.Detect(context.Background(), detectorID, nil, in)
	if err != nil {
		t.Fatalf("Detect(%s): %v", detectorID, err)
	}
	return out
}

func mustType(t *testing.T, h *Host, name string) DetectorTypeRegistration {
	t.Helper()
	_, tr, ok := h.DetectorSnapshot().Type(name)
	if !ok {
		t.Fatalf("type %s is not in the snapshot", name)
	}
	return tr
}

func wantKeys(t *testing.T, out DetectorDetectOutcome, want ...string) {
	t.Helper()
	var got []string
	for _, r := range out.Results {
		for _, f := range r.Facts {
			got = append(got, f.Key)
		}
	}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("keys = %q, want %q (answered %d, dropped %d)", got, want, out.Answered, out.Dropped)
	}
}

func isTimeout(err error) bool {
	var te *TimeoutError
	return errors.As(err, &te)
}

func protocolErr(t *testing.T, err error) *ProtocolError {
	t.Helper()
	var pe *ProtocolError
	if !errors.As(err, &pe) {
		t.Fatalf("want *ProtocolError, got %T: %v", err, err)
	}
	return pe
}

func detState(h *Host) State { return h.Statuses()[0].State }

// waitRunning waits for a plugin that just died to come back.
func waitRunning(t *testing.T, h *Host) {
	t.Helper()
	waitUntil(t, 10*time.Second, func() bool { return detState(h) == StateRunning }, "recovery to running")
}

// arcBackoff is the restart delay the describe-arc rows run with: about a
// second, so each restart shows the declared type `down` for ~200 samples
// of the 5 ms poller below — a sample cannot miss it by scheduling.
const arcBackoff = time.Second

// stateLog records the type states a concurrent reader saw a declared type
// take while a host settled. It carries ONE claim, the TRANSIENT state, and
// only against a window the test holds open for it (arcBackoff). The arc's
// ORDER is the audit trail's — its rows are written on the transitions
// themselves — and its END is the snapshot's after Start returned, which is
// stable: neither is sampled. (Two earlier shapes were wrong: a 150 ms
// window could be missed by the poller on a loaded box, and an arc DERIVED
// from the audit rows could not see a host that declares `restarting` and
// never enters it — the rows precede the state change. The oracles review
// proved the second by mutation.)
type stateLog struct {
	mu         sync.Mutex
	typeStates map[DetectorTypeState]bool
	samples    int
}

// recordStates starts the poller and answers a stop function that also
// waits for it to exit.
func recordStates(h *Host) (*stateLog, func()) {
	sl := &stateLog{typeStates: map[DetectorTypeState]bool{}}
	stop := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case <-stop:
				return
			default:
			}
			sl.sample(h)
			time.Sleep(5 * time.Millisecond)
		}
	}()
	return sl, func() { close(stop); <-done }
}

func (sl *stateLog) sample(h *Host) {
	if _, ts, ok := h.DetectorSnapshot().Type("plugin:failing-file"); ok {
		sl.mu.Lock()
		sl.typeStates[ts.State] = true
		sl.samples++
		sl.mu.Unlock()
	}
}

func (sl *stateLog) sawType(s DetectorTypeState) bool {
	sl.mu.Lock()
	defer sl.mu.Unlock()
	return sl.typeStates[s]
}

// seen renders what the poller read, for a failure message.
func (sl *stateLog) seen() string {
	sl.mu.Lock()
	defer sl.mu.Unlock()
	states := make([]string, 0, len(sl.typeStates))
	for s := range sl.typeStates {
		states = append(states, string(s))
	}
	sort.Strings(states)
	return fmt.Sprintf("%d samples, states %v", sl.samples, states)
}

// assertArcTypeStates closes a describe-arc row's type-state claim: the
// declared type READ `down` while the plugin restarted (sampled against the
// window arcBackoff holds open), and the snapshot — stable once Start
// returned — reads it `disabled` after the breaker.
func assertArcTypeStates(t *testing.T, h *Host, sl *stateLog) {
	t.Helper()
	if !sl.sawType(DetectorStateDown) {
		t.Fatalf("while restarting the declared type must read down (transient): %s", sl.seen())
	}
	if tr := mustType(t, h, "plugin:failing-file"); tr.State != DetectorStateDisabled {
		t.Fatalf("after the breaker the declared type must read disabled on the snapshot, got %s", tr.State)
	}
}

// describeRefusalStates lists, in order, the state each refused
// describe made the plugin take next (the audit rows' To) — the
// race-free oracle of design 2.1's arc: restarting, restarting, disabled.
// (A goroutine polling Statuses can miss a backoff window on a loaded
// box; the audit trail is written on the transitions themselves.)
func describeRefusalStates(sink *auditSink) []string {
	var out []string
	for _, e := range sink.events() {
		if e.Action == AuditDetectorDescribeRejected {
			out = append(out, e.To)
		}
	}
	return out
}

// --- the wire and the registry ---------------------------------------------------

// The capability, its methods and the resource are in the registry at
// plugin API 1.2.0; the host range is unchanged, so every existing
// plugin keeps loading. The host's CURRENT version is pinned here since
// add-plugin-supplied-rules bumped it to 1.3.0 (TestRulesCapabilityInProtocolReference
// pins that bump's own capability beside it).
func TestDetectorCapabilityInProtocolReference(t *testing.T) {
	if PluginAPI != "1.3.0" {
		t.Fatalf("PluginAPI = %q, want 1.3.0", PluginAPI)
	}
	if PluginAPIRange != ">=1.0.0 <2.0.0" {
		t.Fatalf("the host range changed: %q", PluginAPIRange)
	}
	if got, err := ValidateCapabilityString(CapTriageDetector); err != nil || got != CapTriageDetector {
		t.Fatalf("ValidateCapabilityString(%q) = (%q, %v)", CapTriageDetector, got, err)
	}
	if CapTriageDetector != "provider:triage.detector" {
		t.Fatalf("capability spelling %q", CapTriageDetector)
	}
	doc := ProtocolDocument()
	var capFound bool
	for _, c := range doc.Capabilities {
		if c.Grammar() == CapTriageDetector {
			capFound = true
			if c.Since != "1.2.0" || c.Role != RoleProvider || c.Resource != "triage" || c.Qualifier != "detector" {
				t.Fatalf("capability spec wrong: %+v", c)
			}
			if strings.Join(c.Methods, ",") != MethodDetectorDescribe+","+MethodDetectorDetect {
				t.Fatalf("capability gates %v", c.Methods)
			}
		}
	}
	if !capFound {
		t.Fatal("the detector capability is missing from the protocol document")
	}
	var resFound bool
	for _, r := range doc.Resources {
		if r.Name == "triage" {
			resFound = true
		}
	}
	if !resFound {
		t.Fatal("the triage resource is missing from the resource registry")
	}
	methods := map[string]DocMethod{}
	for _, m := range doc.Methods {
		methods[m.Name] = m
	}
	for _, name := range []string{MethodDetectorDescribe, MethodDetectorDetect} {
		m, ok := methods[name]
		if !ok {
			t.Fatalf("method %q is not documented", name)
		}
		if m.Since != "1.2.0" || m.Capability != CapTriageDetector || m.Kind != "request" || m.Direction != "host→plugin" {
			t.Fatalf("method %q documented wrong: %+v", name, m)
		}
	}
	// The env a plugin receives names the current API.
	if !strings.Contains(strings.Join(envForPlugin("x", "/d", nil), "\n"), "TESTORAMA_PLUGIN_API="+PluginAPI) {
		t.Fatal("the plugin environment does not carry the current API")
	}
}

// An old 1.0.0 plugin loads unchanged on the current host: the recorded
// 1.0.0 bytes are the oracle (the sh stub where a shell exists, the
// double at its explicit 1.0.0 answer elsewhere); it negotiates 1.0.0,
// is never asked to describe, and owns no detector. The recorded plugin
// carries no format capability: since plugin API 1.3.0 a 1.0.0 FORMAT
// plugin is refused (compat_test.go, TestImportFormatsListRemovedAt130).
func TestDetectorOld100PluginLoadsUnchanged(t *testing.T) {
	manifest := `
id: testorama.testplugin
name: Testplugin
version: 1.0.0
api: "=1.0.0"
entrypoint: ./testplugin
capabilities: [hook:results.transform, provider:defects.template, hook:requests.gate]
`
	var h *Host
	var err error
	if runtimeGOOS() != "windows" {
		stub, _ := stub100Script(t, fixtureInitializeResult100)
		h, err = startCompatHost(t, manifest, stub)
	} else {
		h, err = compatEnvHost(t, manifest, map[string]string{"TESTPLUGIN_API": "1.0.0"})
	}
	if err != nil {
		t.Fatalf("a 1.0.0 plugin must load on the %s host: %v", PluginAPI, err)
	}
	if got := h.find("testorama.testplugin").negotiatedAPI(); got != "1.0.0" {
		t.Fatalf("negotiated %q, want 1.0.0", got)
	}
	if detState(h) != StateRunning {
		t.Fatalf("a 1.0.0 plugin runs: state %s", detState(h))
	}
	if len(h.DetectorProviders()) != 0 {
		t.Fatal("a plugin without the detector capability exposes no detector provider")
	}
	if len(h.DetectorSnapshot().Detectors) != 0 {
		t.Fatalf("a plugin declaring no detector owns none: %+v", h.DetectorSnapshot().Detectors)
	}
	// A pre-1.2.0 manifest with the wide range and no detectors key loads
	// exactly as before (no new required key for it).
	m, err := LoadManifest(writeManifest(t, goodManifest))
	if err != nil || len(m.Detectors) != 0 {
		t.Fatalf("the pre-detector manifest must still load with no detectors: %v (%v)", m.Detectors, err)
	}
}

// --- manifest: declared, missing, shape --------------------------------------------

func TestManifestDetectorsDeclared(t *testing.T) {
	m, err := LoadManifest(writeManifest(t, detectorManifest))
	if err != nil {
		t.Fatalf("a detector declaration must load: %v", err)
	}
	if !m.HasCapability(CapTriageDetector) {
		t.Fatal("HasCapability(provider:triage.detector) = false")
	}
	decl, ok := m.DeclaresDetector("failing-file")
	if !ok || len(decl.Types) != 1 || decl.Types[0].Name != "plugin:failing-file" || decl.Types[0].Role != "primary" {
		t.Fatalf("DeclaresDetector = %+v, %v", decl, ok)
	}
	dt, ok := m.DeclaredDetectorType("plugin:failing-file")
	if !ok || dt.Role != "primary" || dt.DetectorID() != "failing-file" {
		t.Fatalf("DeclaredDetectorType = %+v, %v", dt, ok)
	}
	if _, ok := m.DeclaresDetector("other"); ok {
		t.Fatal("DeclaresDetector(other) = true")
	}
	if _, ok := m.DeclaredDetectorType("top"); ok {
		t.Fatal("a builtin name is not a declared plugin type")
	}
}

func TestManifestDetectorsRequiredWithCapability(t *testing.T) {
	base := `
id: testorama.det
name: D
version: 1.0.0
api: %s
entrypoint: ./x
capabilities: [provider:triage.detector]
%s`
	// The declaration is required with the capability, whatever spells the range.
	for name, api := range map[string]string{"wide": `">=1.0.0 <2.0.0"`, "floor at 1.2.0": `">=1.2.0 <2.0.0"`} {
		_, err := LoadManifest(writeManifest(t, fmt.Sprintf(base, api, "")))
		if err == nil || !strings.Contains(err.Error(), "detectors") {
			t.Fatalf("%s: a capability without detectors must be refused naming the key, got %v", name, err)
		}
	}
	// A range that cannot speak 1.2.0 cannot declare a 1.2.0 capability.
	_, err := LoadManifest(writeManifest(t, fmt.Sprintf(base, `">=1.0.0 <1.2.0"`, "")))
	if err == nil || !strings.Contains(err.Error(), "1.2.0") {
		t.Fatalf("a pre-1.2.0 range declaring the capability must be refused naming 1.2.0, got %v", err)
	}
	// The key without the capability is refused like subscriptions.
	_, err = LoadManifest(writeManifest(t, strings.Replace(detectorManifest, "capabilities: [provider:triage.detector]", "capabilities: []", 1)))
	if err == nil || !strings.Contains(err.Error(), CapTriageDetector) {
		t.Fatalf("detectors without the capability must be refused naming it, got %v", err)
	}
}

func TestManifestDetectorsShape(t *testing.T) {
	det := func(types string) string {
		return fmt.Sprintf(`
id: testorama.det
name: D
version: 1.0.0
api: ">=1.2.0 <2.0.0"
entrypoint: ./x
capabilities: [provider:triage.detector]
detectors:
  - id: failing-file
    types: %s
`, types)
	}
	one := det("[{name: plugin:failing-file, role: primary}]")
	cases := map[string]string{
		"detector id uppercase":  strings.Replace(one, "id: failing-file", "id: Failing_File", 1),
		"detector id with slash": strings.Replace(one, "id: failing-file", "id: failing/file", 1),
		"no types":               det("[]"),
		"type without prefix":    det("[{name: failing-file, role: primary}]"),
		"type with a dot":        det("[{name: plugin:a.b, role: primary}]"),
		"type uppercase":         det("[{name: plugin:Failing, role: primary}]"),
		"builtin type":           det("[{name: top, role: primary}]"),
		"js type":                det("[{name: 'js:g.x', role: primary}]"),
		"bogus role":             det("[{name: plugin:failing-file, role: maybe}]"),
		"missing role":           det("[{name: plugin:failing-file}]"),
		"duplicate detector id": strings.Replace(one, "types: [{name: plugin:failing-file, role: primary}]",
			"types: [{name: plugin:a, role: primary}]\n  - id: failing-file\n    types: [{name: plugin:b, role: primary}]", 1),
		"duplicate type": strings.Replace(one, "types: [{name: plugin:failing-file, role: primary}]",
			"types: [{name: plugin:a, role: primary}]\n  - id: other\n    types: [{name: plugin:a, role: suggest}]", 1),
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := LoadManifest(writeManifest(t, body)); err == nil {
				t.Fatal("invalid detectors declaration accepted")
			}
		})
	}
	// The lawful shapes: a suggest role, several detectors, several types.
	good := `
id: testorama.det
name: D
version: 1.0.0
api: ">=1.2.0 <2.0.0"
entrypoint: ./x
capabilities: [provider:triage.detector]
detectors:
  - id: failing-file
    types:
      - {name: plugin:failing-file, role: primary}
      - {name: plugin:flaky-file, role: suggest}
  - id: rerun
    types: [{name: plugin:rerun, role: suggest}]
`
	m, err := LoadManifest(writeManifest(t, good))
	if err != nil {
		t.Fatalf("lawful declaration refused: %v", err)
	}
	if len(m.Detectors) != 2 || len(m.Detectors[0].Types) != 2 {
		t.Fatalf("declaration parsed wrong: %+v", m.Detectors)
	}
	if dt, ok := m.DeclaredDetectorType("plugin:rerun"); !ok || dt.Role != "suggest" || dt.DetectorID() != "rerun" {
		t.Fatalf("DeclaredDetectorType(plugin:rerun) = %+v, %v", dt, ok)
	}
}

// --- ownership: duplicate id-sorted conflict, owner removed -------------------------

func dupRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writePlugin(t, root, "aaa", fmt.Sprintf(dupManifestTmpl, "acme.aaa", "AAA"), testPluginBin, "testplugin")
	writePlugin(t, root, "bbb", fmt.Sprintf(dupManifestTmpl, "acme.bbb", "BBB"), testPluginBin, "testplugin")
	return root
}

func dupOptions(root string) Options {
	env := func() map[string]string {
		return detectorEnv("ok", map[string]string{"TESTPLUGIN_DETECTOR_TYPE": "dup"})
	}
	return Options{Enabled: true, Dir: root, Plugins: map[string]PluginOptions{"acme.aaa": {Env: env()}, "acme.bbb": {Env: env()}}}
}

// Two loaded plugins declare plugin:dup: among the loaded manifests the
// id-sorted first owns it, the other reads conflict (deterministic, so a
// reload never flips owners), and the loser's facts under the type are
// dropped — a plugin can never write another producer's identity.
func TestDetectorOwnersDuplicateIdSortedConflict(t *testing.T) {
	root := dupRoot(t)
	h := NewHost(dupOptions(root), nil, nil)
	t.Cleanup(func() { h.Stop(context.Background()) })
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	// Ownership is known at load time, before any process speaks: the
	// role comes from the manifest, the confidence is unknown until a
	// describe answers, and a never-started plugin reads starting.
	ownerReg, owner, ok := h.DetectorSnapshot().Type("plugin:dup")
	if !ok || ownerReg.PluginID != "acme.aaa" || !owner.Owner || owner.State != DetectorStateStarting {
		t.Fatalf("owner before start = %s %+v (found %v)", ownerReg.PluginID, owner, ok)
	}
	if owner.Role != "primary" || ownerReg.Described {
		t.Fatalf("a declared type has its manifest role and no describe yet: %+v %+v", owner, ownerReg)
	}
	if err := h.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	snap := h.DetectorSnapshot()
	if len(snap.Detectors) != 2 || snap.Detectors[0].PluginID != "acme.aaa" || snap.Detectors[1].PluginID != "acme.bbb" {
		t.Fatalf("snapshot order = %+v", snap.Detectors)
	}
	winner, loser := snap.Detectors[0], snap.Detectors[1]
	if !winner.Types[0].Owner || winner.Types[0].State != DetectorStateRunning || !winner.Described || winner.Desc.Generation != "1" {
		t.Fatalf("the winner's type = %+v %+v", winner.Types[0], winner.Desc)
	}
	if loser.Types[0].Owner || loser.Types[0].State != DetectorStateConflict {
		t.Fatalf("the loser's type must read conflict: %+v", loser.Types[0])
	}
	if loser.Types[0].Role != "primary" || !loser.KeyOwner {
		t.Fatalf("the loser keeps its declared role and its own key: %+v", loser.Types[0])
	}

	// A reload over the same manifests never flips the owner.
	h2 := NewHost(dupOptions(root), nil, nil)
	if err := h2.Load(context.Background()); err != nil {
		t.Fatalf("Load (reload): %v", err)
	}
	if reg, _, _ := h2.DetectorSnapshot().Type("plugin:dup"); reg.PluginID != "acme.aaa" {
		t.Fatalf("a reload flipped the owner to %s", reg.PluginID)
	}

	// The loser answers facts under a type it does not own: every fact is
	// dropped (G7), and with nothing valid left that is G10's error — for
	// that type the producer is broken, not declining. The owner's own
	// facts stand.
	out, err := providerFor(t, h, "acme.bbb").Detect(context.Background(), "dup", nil, twoInputs)
	pe := protocolErr(t, err)
	if !strings.Contains(pe.Error(), "invalid") {
		t.Fatalf("the loser's all-dropped answer is G10's error: %v", pe)
	}
	if len(out.Results) != 0 || out.Answered != 2 || out.Dropped != 2 {
		t.Fatalf("the loser's facts under a type it does not own must drop: %+v", out)
	}
	wantKeys(t, detectAs(t, providerFor(t, h, "acme.aaa"), "dup", twoInputs), twoKeys...)
}

// The owner's manifest leaves the plugin directory: the next reload
// recomputes the sort over the remaining manifests, the former loser
// owns the type, the audit row detector.plugin.owner_changed is written
// (once per change, never on a first sight), and facts stored under the
// removed owner's producer id can never match under the new owner's.
func TestDetectorOwnerRemovedRecompute(t *testing.T) {
	root := dupRoot(t)
	h1 := NewHost(dupOptions(root), nil, nil)
	if err := h1.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	before, _, _ := h1.DetectorSnapshot().Type("plugin:dup")
	if before.PluginID != "acme.aaa" {
		t.Fatalf("owner before removal = %s", before.PluginID)
	}
	h1.Stop(context.Background())

	// The operator removes the owner's plugin; the next generation inherits
	// the previous ownership table (the server hands it over at reload).
	if err := os.RemoveAll(filepath.Join(root, "aaa")); err != nil {
		t.Fatal(err)
	}
	sink := &auditSink{}
	h2 := NewHost(dupOptions(root), nil, sink.record)
	t.Cleanup(func() { h2.Stop(context.Background()) })
	h2.InheritDetectorOwners(h1)
	if err := h2.Load(context.Background()); err != nil {
		t.Fatalf("Load after removal: %v", err)
	}
	if err := h2.Start(context.Background()); err != nil {
		t.Fatalf("Start after removal: %v", err)
	}
	afterReg, after, ok := h2.DetectorSnapshot().Type("plugin:dup")
	if !ok || afterReg.PluginID != "acme.bbb" || !after.Owner || after.State != DetectorStateRunning {
		t.Fatalf("owner after removal = %s %+v", afterReg.PluginID, after)
	}
	if n := countActions(sink, AuditDetectorOwnerChanged); n != 1 {
		t.Fatalf("owner_changed audit rows = %d, want 1: %v", n, sink.actions())
	}
	for _, e := range sink.events() {
		if e.Action == AuditDetectorOwnerChanged && (e.PluginID != "acme.bbb" || e.From != "acme.aaa" || !strings.Contains(e.Detail, "plugin:dup")) {
			t.Fatalf("owner_changed row wrong: %+v", e)
		}
		// The removal text (G16e rules the addition text apart).
		if e.Action == AuditDetectorOwnerChanged && !strings.Contains(e.Detail, "no longer declares") {
			t.Fatalf("a removal must say the old owner no longer declares the type: %+v", e)
		}
	}
	// Producer ids and derived keys differ: nothing stored under the
	// removed owner can match under the new one.
	if before.ProducerID != "acme.aaa/dup" || afterReg.ProducerID != "acme.bbb/dup" {
		t.Fatalf("producer ids: %q to %q", before.ProducerID, afterReg.ProducerID)
	}
	if before.ConfigKey == afterReg.ConfigKey {
		t.Fatal("two plugins' detectors derived the same config key")
	}

	// A host with no previous table treats the load as a first sight: no row.
	sink2 := &auditSink{}
	h3 := NewHost(dupOptions(root), nil, sink2.record)
	if err := h3.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if sink2.contains(AuditDetectorOwnerChanged) {
		t.Fatalf("a first sight is not a change: %v", sink2.actions())
	}
}

// conflictRows lists the audit sink's detector.plugin.conflict rows.
func conflictRows(sink *auditSink) []AuditEvent {
	var out []AuditEvent
	for _, e := range sink.events() {
		if e.Action == AuditDetectorConflict {
			out = append(out, e)
		}
	}
	return out
}

// A conflict is worth an audit row at FIRST SIGHT, unlike a generation
// (P-13, the master's ruling on the docs lane's finding): on a load where a
// type has more than one declarer, one row per conflicted type names the
// owner and the losers; it repeats on each change of the winner or the
// loser set against the PREVIOUS load (a conflict that resolves and
// returns is a new event, a second row); a reload that changes nothing
// writes nothing; and when the loser leaves, the removal's owner_changed
// row is written and no conflict row is.
func TestDetectorConflictAuditRow(t *testing.T) {
	root := dupRoot(t)
	load := func(sink *auditSink, prev *Host) *Host {
		t.Helper()
		h := NewHost(dupOptions(root), nil, sink.record)
		t.Cleanup(func() { h.Stop(context.Background()) })
		if prev != nil {
			h.InheritDetectorOwners(prev)
		}
		if err := h.Load(context.Background()); err != nil {
			t.Fatalf("Load: %v", err)
		}
		return h
	}
	// A first load with two declarers: exactly one row, naming the winner
	// (the id-sorted first) and the loser, targeted at the type.
	sink1 := &auditSink{}
	h1 := load(sink1, nil)
	if rows := conflictRows(sink1); len(rows) != 1 || rows[0].PluginID != "acme.aaa" || rows[0].From != "acme.bbb" || rows[0].To != "plugin:dup" ||
		!strings.Contains(rows[0].Detail, "acme.aaa") || !strings.Contains(rows[0].Detail, "acme.bbb") {
		t.Fatalf("a first load with two declarers writes exactly one conflict row naming the owner and the loser: %+v", rows)
	}
	if sink1.contains(AuditDetectorOwnerChanged) {
		t.Fatalf("a first sight is not a change: %v", sink1.actions())
	}
	h1.Stop(context.Background())

	// The same set reloaded: nothing.
	sink2 := &auditSink{}
	h2 := load(sink2, h1)
	if n := len(conflictRows(sink2)); n != 0 {
		t.Fatalf("a reload that changes nothing repeats no conflict row: %d (%v)", n, sink2.actions())
	}
	if sink2.contains(AuditDetectorOwnerChanged) {
		t.Fatalf("no owner changed: %v", sink2.actions())
	}
	h2.Stop(context.Background())

	// The loser leaves: the removal's owner_changed row as today, and no
	// conflict row (one declarer is not a conflict).
	if err := os.RemoveAll(filepath.Join(root, "aaa")); err != nil {
		t.Fatal(err)
	}
	sink3 := &auditSink{}
	h3 := load(sink3, h2)
	if n := countActions(sink3, AuditDetectorOwnerChanged); n != 1 {
		t.Fatalf("the removal writes its owner_changed row: %d (%v)", n, sink3.actions())
	}
	if n := len(conflictRows(sink3)); n != 0 {
		t.Fatalf("one declarer is not a conflict: %d rows", n)
	}
	h3.Stop(context.Background())

	// A new declarer beside the owner: the loser set changed, so one row.
	writePlugin(t, root, "ccc", fmt.Sprintf(dupManifestTmpl, "acme.ccc", "CCC"), testPluginBin, "testplugin")
	sink4 := &auditSink{}
	h4 := load(sink4, h3)
	if rows := conflictRows(sink4); len(rows) != 1 || rows[0].PluginID != "acme.bbb" || rows[0].From != "acme.ccc" || rows[0].To != "plugin:dup" {
		t.Fatalf("a changed loser set writes one row for the type: %+v", rows)
	}

	// Resolved, then back: the same winner and the same loser set as the
	// row before, but each load is judged against the PREVIOUS one, so
	// the return is a new event and writes a second row.
	if err := os.RemoveAll(filepath.Join(root, "ccc")); err != nil {
		t.Fatal(err)
	}
	sink5 := &auditSink{}
	h5 := load(sink5, h4)
	if n := len(conflictRows(sink5)); n != 0 || sink5.contains(AuditDetectorOwnerChanged) {
		t.Fatalf("a resolved conflict writes nothing: %d rows, %v", n, sink5.actions())
	}
	writePlugin(t, root, "ccc", fmt.Sprintf(dupManifestTmpl, "acme.ccc", "CCC"), testPluginBin, "testplugin")
	sink6 := &auditSink{}
	load(sink6, h5)
	if rows := conflictRows(sink6); len(rows) != 1 || rows[0].PluginID != "acme.bbb" || rows[0].From != "acme.ccc" || rows[0].To != "plugin:dup" {
		t.Fatalf("a conflict that resolves and returns is a new event, a second row: %+v", rows)
	}
}

// --- the derived config key --------------------------------------------------------

// The key is DERIVED, never typed: p- plus the first 16 lowercase hex
// characters of sha256("<pluginId>/<detectorId>") — inside the policy's
// [a-z0-9-] grammar, distinct per plugin for one detector id, and
// resolved back through the snapshot's table.
func TestDetectorConfigKeyDerived(t *testing.T) {
	sum := sha256.Sum256([]byte("acme.one/failing-file"))
	want := "p-" + hex.EncodeToString(sum[:])[:16]
	if got := DetectorConfigKey("acme.one", "failing-file"); got != want {
		t.Fatalf("DetectorConfigKey = %q, want %q", got, want)
	}
	if len(want) != 18 || !regexp.MustCompile(`^[a-z0-9-]{1,64}$`).MatchString(want) {
		t.Fatalf("the key must sit inside the policy grammar: %q", want)
	}
	if DetectorConfigKey("acme.two", "failing-file") == want {
		t.Fatal("two plugins' detectors with the same id derived one key")
	}
	if DetectorConfigKey("acme.one", "rerun") == want {
		t.Fatal("two detectors of one plugin derived one key")
	}
	// The snapshot resolves the key back to its detector.
	h := startDetectorHost(t, "ok", nil, nil, nil, false)
	snap := h.DetectorSnapshot()
	reg, ok := snap.ByConfigKey(DetectorConfigKey(detPluginID, "failing-file"))
	if !ok || reg.PluginID != detPluginID || reg.DetectorID != "failing-file" || reg.ProducerID != detPluginID+"/failing-file" {
		t.Fatalf("ByConfigKey = %+v, %v", reg, ok)
	}
	if _, ok := snap.ByConfigKey("fingerprint"); ok {
		t.Fatal("a builtin detector id resolved through the plugin key table")
	}
	if _, ok := snap.ByConfigKey("p-0000000000000000"); ok {
		t.Fatal("an unknown p- key resolved")
	}
}

// Two detectors deriving one key refuse at load: the later id-sorted one
// reads conflict (a safety net at 64 bits — pinned with an injected
// collision, since no real sha256 pair is known).
func TestDetectorConfigKeyCollisionReadsConflict(t *testing.T) {
	plugin := func(id, det string) *pluginState {
		return &pluginState{manifest: Manifest{ID: id, Detectors: []DetectorDecl{
			{ID: det, Types: []DetectorTypeDecl{{Name: "plugin:" + det, Role: DetectorRolePrimary}}},
		}}}
	}
	table := detectorKeyTable([]*pluginState{plugin("acme.bbb", "y"), plugin("acme.aaa", "x")}, func(_, _ string) string { return "p-collide" })
	if got := table["p-collide"]; got != "acme.aaa/x" {
		t.Fatalf("the id-sorted first detector must own the colliding key, got %q", got)
	}
	distinct := detectorKeyTable([]*pluginState{plugin("acme.aaa", "x"), plugin("acme.bbb", "y")}, DetectorConfigKey)
	if distinct[DetectorConfigKey("acme.aaa", "x")] != "acme.aaa/x" || distinct[DetectorConfigKey("acme.bbb", "y")] != "acme.bbb/y" {
		t.Fatalf("distinct keys keep their owners: %v", distinct)
	}
}

// --- describe validation (design 2.2): the table ------------------------------------

// describeJSON renders the lawful describe with mutate applied.
func describeJSON(t *testing.T, mutate func(det, typ map[string]any)) json.RawMessage {
	t.Helper()
	det := map[string]any{
		"id": "failing-file", "name": "Failing file",
		"description": "One defect per failing file.", "generation": "3",
		"needs": []any{"status", "trace"},
		"types": []any{map[string]any{
			"name": "plugin:failing-file", "role": "primary", "confidence": "high", "strictness": "window", "warning": "",
		}},
		"configSchema": nil,
	}
	typ := det["types"].([]any)[0].(map[string]any)
	if mutate != nil {
		mutate(det, typ)
	}
	raw, err := json.Marshal(map[string]any{"detectors": []any{det}})
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestDetectorDescribeValidationTable(t *testing.T) {
	manifest := func(t *testing.T) Manifest {
		t.Helper()
		m, err := LoadManifest(writeManifest(t, detectorManifest))
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	long := func(n int) string { return strings.Repeat("x", n) }
	type tc struct {
		name   string
		mutate func(det, typ map[string]any)
		want   string // a substring of the refusal; "" = accepted
	}
	cases := []tc{
		{"lawful", nil, ""},
		{"name at the cap is accepted", func(det, typ map[string]any) { det["name"] = long(80) }, ""},
		{"description at the cap is accepted", func(det, typ map[string]any) { det["description"] = long(400) }, ""},
		{"warning at the cap is accepted", func(det, typ map[string]any) { typ["warning"] = long(400) }, ""},
		{"config schema compiles", func(det, typ map[string]any) {
			det["configSchema"] = map[string]any{"type": "object", "properties": map[string]any{"min": map[string]any{"type": "integer", "x-identity": true}}}
		}, ""},
		{"boolean schema compiles", func(det, typ map[string]any) { det["configSchema"] = false }, ""},
		{"unknown fields are tolerated", func(det, typ map[string]any) { det["futureField"] = map[string]any{"x": 1}; typ["later"] = true }, ""},
		{"refines null is tolerated", func(det, typ map[string]any) { typ["refines"] = nil }, ""},
		// The set must equal the manifest's declaration (extra AND missing).
		{"detector outside the manifest", func(det, typ map[string]any) { det["id"] = "other" }, "other"},
		{"type outside the manifest", func(det, typ map[string]any) { typ["name"] = "plugin:other" }, "plugin:other"},
		{"declared type missing", func(det, typ map[string]any) { det["types"] = []any{} }, "plugin:failing-file"},
		{"types null", func(det, typ map[string]any) { det["types"] = nil }, "plugin:failing-file"},
		{"a second type", func(det, typ map[string]any) {
			det["types"] = append(det["types"].([]any), map[string]any{"name": "plugin:extra", "role": "primary", "confidence": "high", "strictness": "window"})
		}, "plugin:extra"},
		// The vocabularies.
		{"role differs from the manifest", func(det, typ map[string]any) { typ["role"] = "suggest" }, "role"},
		{"role bogus", func(det, typ map[string]any) { typ["role"] = "maybe" }, "role"},
		{"role empty", func(det, typ map[string]any) { typ["role"] = "" }, "role"},
		{"confidence bogus", func(det, typ map[string]any) { typ["confidence"] = "low" }, "confidence"},
		{"confidence empty", func(det, typ map[string]any) { typ["confidence"] = "" }, "confidence"},
		{"strictness bogus", func(det, typ map[string]any) { typ["strictness"] = "strict" }, "strictness"},
		{"need unknown", func(det, typ map[string]any) { det["needs"] = []any{"status", "hostname"} }, "needs"},
		{"generation empty", func(det, typ map[string]any) { det["generation"] = "" }, "generation"},
		{"generation with a space", func(det, typ map[string]any) { det["generation"] = "v1 beta" }, "generation"},
		{"generation over 32", func(det, typ map[string]any) { det["generation"] = long(33) }, "generation"},
		{"config schema does not compile", func(det, typ map[string]any) { det["configSchema"] = map[string]any{"type": 12} }, "configSchema"},
		{"config schema is a string", func(det, typ map[string]any) { det["configSchema"] = "x" }, "configSchema"},
		{"config schema over 16 KiB", func(det, typ map[string]any) {
			det["configSchema"] = map[string]any{"type": "object", "description": long(16<<10 + 16)}
		}, "configSchema"},
		// RULING R6: a plugin cannot claim a refinement edge.
		{"refines on a type", func(det, typ map[string]any) { typ["refines"] = []any{"top"} }, "refines"},
		{"refines empty still speaks the field", func(det, typ map[string]any) { typ["refines"] = []any{} }, "refines"},
	}
	// G13: the text caps (bytes, not runes) and the clean-text law, per field.
	for _, field := range []string{"name", "description", "warning"} {
		set := func(v any) func(det, typ map[string]any) {
			return func(det, typ map[string]any) {
				if field == "warning" {
					typ["warning"] = v
				} else {
					det[field] = v
				}
			}
		}
		cap := 80
		if field != "name" {
			cap = 400
		}
		cases = append(cases,
			tc{field + " over its cap", set(long(cap + 1)), field},
			tc{field + " with a newline", set("a\nb"), field},
			tc{field + " with a tab", set("a\tb"), field},
			tc{field + " with DEL", set("a\x7fb"), field},
			tc{field + " with a C1 control", set("a\u0085b"), field},
			tc{field + " with an RTL override", set("a\u202Eb"), field},
			tc{field + " with an RTL embedding", set("a\u202Bb"), field},
			tc{field + " with an LRO", set("a\u202Db"), field},
			tc{field + " with an LRE", set("a\u202Ab"), field},
			tc{field + " with a PDF", set("a\u202Cb"), field},
			tc{field + " with a first strong isolate", set("a\u2066b"), field},
			tc{field + " with a pop directional isolate", set("a\u2069b"), field},
			tc{field + " with an LRM", set("a\u200Eb"), field},
			tc{field + " with an RLM", set("a\u200Fb"), field},
			tc{field + " with an ALM", set("a\u061Cb"), field},
		)
	}
	cases = append(cases, tc{"name over 80 bytes in 41 two-byte runes", func(det, typ map[string]any) { det["name"] = strings.Repeat("é", 41) }, "name"})
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m, err := LoadManifest(writeManifest(t, detectorManifest))
			if err != nil {
				t.Fatal(err)
			}
			descs, err := validateDetectorDescribe(m, describeJSON(t, c.mutate), "")
			if c.want == "" {
				if err != nil {
					t.Fatalf("lawful describe refused: %v", err)
				}
				if len(descs) != 1 || descs[0].Desc.ID != "failing-file" {
					t.Fatalf("an accepted describe returns its one validated descriptor: %+v", descs)
				}
				return
			}
			if err == nil {
				t.Fatalf("refused shape accepted")
			}
			pe := protocolErr(t, err)
			if !strings.Contains(pe.Error(), c.want) {
				t.Fatalf("refusal %q must name %q", pe.Error(), c.want)
			}
		})
	}
	// The accepted rows carry the validated descriptor.
	descs, err := validateDetectorDescribe(manifest(t), describeJSON(t, nil), "")
	if err != nil {
		t.Fatal(err)
	}
	if len(descs) != 1 || descs[0].Desc.ID != "failing-file" || descs[0].Desc.Generation != "3" || len(descs[0].Desc.Types) != 1 || descs[0].Desc.Types[0].Confidence != "high" {
		t.Fatalf("validated descriptor wrong: %+v", descs)
	}
	// The frame itself: no detectors at all, a non-array, a non-object and garbage.
	for name, raw := range map[string]string{
		"empty detectors":  `{"detectors":[]}`,
		"detectors string": `{"detectors":"none"}`,
		"no detectors key": `{}`,
		"not JSON":         `not json`,
	} {
		if _, err := validateDetectorDescribe(manifest(t), json.RawMessage(raw), ""); err == nil {
			t.Fatalf("%s: accepted", name)
		} else if name != "not JSON" && !strings.Contains(err.Error(), "failing-file") {
			t.Fatalf("%s: refusal should name the declared detector: %v", name, err)
		}
	}
	// A describe ProtocolError is NOT a permanent error (errors.go's
	// isPermanent covers version, digest and entrypoint refusals only):
	// the supervisor restarts the plugin instead of disabling it at once.
	if isPermanent(&ProtocolError{PluginID: detPluginID, Detail: MethodDetectorDescribe + " refused"}) {
		t.Fatal("a describe ProtocolError must not be permanent")
	}
}

// describeArc boots a describe-garbage double through the real wire and
// returns the host, the audit sink, the type states a concurrent reader saw
// while the arc ran, and Start's error. The backoff is the test's:
// arcBackoff for a row that asserts the transient state (the poller's
// window), less for a row that does not.
func describeArc(t *testing.T, variant string, backoff time.Duration) (*Host, *auditSink, *stateLog, error) {
	t.Helper()
	sink := &auditSink{}
	h := detectorHost(t, "describe-garbage", map[string]string{"TESTPLUGIN_DETECTOR_GARBAGE": variant}, func(o *Options) {
		o.Backoff = backoff
	}, nil, sink)
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	sl, stop := recordStates(h)
	defer stop()
	err := h.Start(context.Background())
	if len(h.DetectorProviders()) != 0 {
		t.Fatal("a plugin whose describe was refused is never served for detection")
	}
	return h, sink, sl, err
}

// G13: a describe name, description or warning over its cap (80, 400,
// 400 bytes) or carrying a control or bidi character is a ProtocolError
// at registration naming the field; the plugin follows the section 2.1
// arc — restarting, then disabled by the host breaker.
func TestDetectorAdversaryG13DescribeTextBounds(t *testing.T) {
	rows := map[string]string{ // variant → the field the refusal names
		"name-over-80": "name", "name-over-80-multibyte": "name",
		"description-over-400": "description", "warning-over-400": "warning",
		"name-newline": "name", "name-tab": "name", "name-rtl-override": "name",
		"description-bidi-isolate": "description", "warning-rlm": "warning", "name-al-mark": "name",
	}
	for variant, field := range rows {
		t.Run(variant, func(t *testing.T) {
			h, sink, sl, err := describeArc(t, variant, arcBackoff)
			pe := protocolErr(t, err)
			if !strings.Contains(pe.Error(), MethodDetectorDescribe) || !strings.Contains(pe.Error(), field) {
				t.Fatalf("refusal must name the method and the field %q: %v", field, pe)
			}
			if n := countActions(sink, AuditDetectorDescribeRejected); n != 3 {
				t.Fatalf("describe refusals = %d, want 3 (one per spawn): %v", n, sink.actions())
			}
			// The declared type follows the same arc on the REAL snapshot:
			// transient (down) while the plugin restarts between the
			// refusals, disabled only once the breaker opened.
			assertArcTypeStates(t, h, sl)
		})
	}
}

// A describe naming a type outside the manifest is refused with a
// protocol error, an audit row is written, the plugin is not served for
// detection, and it restarts transient three times before the host
// breaker disables it (design 2.1's arc — never an expiry fallback).
func TestDetectorDescribeTypeOutsideManifestFollowsTheArc(t *testing.T) {
	h, sink, sl, err := describeArc(t, "type-outside-manifest", arcBackoff)
	pe := protocolErr(t, err)
	if !strings.Contains(pe.Error(), "plugin:other") {
		t.Fatalf("refusal must name the undeclared type: %v", pe)
	}
	if n := countActions(sink, AuditDetectorDescribeRejected); n != 3 {
		t.Fatalf("describe refusals = %d, want 3: %v", n, sink.actions())
	}
	if !sink.contains(AuditCircuitOpened) {
		t.Fatalf("the third refusal must open the host breaker: %v", sink.actions())
	}
	// The arc itself: two transient restarts, then the deterministic disable.
	if got := strings.Join(describeRefusalStates(sink), ","); got != "restarting,restarting,disabled" {
		t.Fatalf("the arc must pass through restarting between the refusals, then disable: %s", got)
	}
	// The declared type reads the arc on the REAL snapshot: down
	// (transient) while the plugin restarts — polled across the window
	// arcBackoff holds open — disabled once the breaker opened.
	assertArcTypeStates(t, h, sl)
}

// A plugin cannot claim a refinement edge (RULING R6): the describe is
// refused naming the field.
func TestDetectorDescribeRefinesRefused(t *testing.T) {
	_, sink, _, err := describeArc(t, "refines", 50*time.Millisecond)
	pe := protocolErr(t, err)
	if !strings.Contains(pe.Error(), "refines") {
		t.Fatalf("refusal must name refines: %v", pe)
	}
	if n := countActions(sink, AuditDetectorDescribeRejected); n != 3 {
		t.Fatalf("describe refusals = %d, want 3: %v", n, sink.actions())
	}
}

// --- H: hung -----------------------------------------------------------------------

// H1: detect never answers — the deadline at the call budget, `timeout`
// (no facts); three consecutive hangs: the host breaker disables and
// kills the plugin (instance-wide — it exposes no provider at all), and
// its type reads disabled: triage's `plugin_disabled`.
func TestDetectorAdversaryH1DetectNeverAnswers(t *testing.T) {
	sink := &auditSink{}
	h := startDetectorHost(t, "hang", nil, func(o *Options) { setDetTimeout(o, 200*time.Millisecond) }, sink, false)
	prov := onlyProvider(t, h)
	for i := 0; i < 3; i++ {
		start := time.Now()
		out, err := prov.Detect(context.Background(), "failing-file", nil, twoInputs)
		var te *TimeoutError
		if !errors.As(err, &te) {
			t.Fatalf("call %d: want *TimeoutError, got %T %v", i+1, err, err)
		}
		if te.Method != MethodDetectorDetect || te.Timeout != 200*time.Millisecond {
			t.Fatalf("timeout error = %+v", te)
		}
		if len(out.Results) != 0 {
			t.Fatalf("a hung call stores nothing: %+v", out)
		}
		if el := time.Since(start); el > 1500*time.Millisecond {
			t.Fatalf("the deadline came late: %s", el)
		}
	}
	waitUntil(t, 5*time.Second, func() bool { return detState(h) == StateDisabled }, "the host breaker to disable the hung plugin")
	if tr := mustType(t, h, "plugin:failing-file"); tr.State != DetectorStateDisabled {
		t.Fatalf("a breaker-disabled plugin's type must read disabled, got %s", tr.State)
	}
	if len(h.DetectorProviders()) != 0 {
		t.Fatal("the breaker is instance-wide: a disabled plugin exposes no detector provider")
	}
	if p := h.find(detPluginID); p.getProc() != nil {
		t.Fatal("the breaker must kill the process")
	}
	// After the breaker: the call refuses circuit-open, it never hangs again.
	_, err := prov.Detect(context.Background(), "failing-file", nil, twoInputs)
	if !errors.Is(err, ErrCircuitOpen) {
		t.Fatalf("after the breaker want ErrCircuitOpen, got %T %v", err, err)
	}
	for _, want := range []string{AuditTimedOut, AuditCircuitOpened} {
		if !sink.contains(want) {
			t.Errorf("audit trail missing %q: %v", want, sink.actions())
		}
	}
	if n := countActions(sink, AuditTimedOut); n != 3 {
		t.Fatalf("timeout rows = %d, want 3", n)
	}
}

// H2: an answer after the deadline is dropped (the pending entry is
// gone); nothing of it is stored; the next call works.
func TestDetectorAdversaryH2LateAnswerDropped(t *testing.T) {
	// Budget 1 s. The double holds its first answer back until the NEXT
	// detect request has reached it: the late line (Key "late") arrives
	// while call 2 is the pending one, by construction — the host sent
	// call 2 only once call 1 had returned — not by a sleep racing the
	// deadline (a 1.5 s answer against the 1 s budget lost that race on
	// a loaded box whenever the host's timer fired late).
	h := startDetectorHost(t, "late", nil, func(o *Options) {
		setDetTimeout(o, time.Second)
	}, nil, false)
	prov := onlyProvider(t, h)
	out, err := prov.Detect(context.Background(), "failing-file", nil, twoInputs)
	if !isTimeout(err) || len(out.Results) != 0 {
		t.Fatalf("call 1: want a timeout with no facts, got %T %v %+v", err, err, out)
	}
	// The next call proceeds normally and carries only ITS OWN answers:
	// the double answers call 1 late first, and that line is dropped on
	// arrival.
	next := detect(t, prov, twoInputs)
	wantKeys(t, next, twoKeys...)
	for _, r := range next.Results {
		for _, f := range r.Facts {
			if f.Key == "late" {
				t.Fatal("the late answer leaked into the next call")
			}
		}
	}
	if next.Generation != "1" {
		t.Fatalf("generation = %q", next.Generation)
	}
	// One healthy call clears the hang streak: never disabled.
	if detState(h) != StateRunning {
		t.Fatalf("state = %s, want running", detState(h))
	}
}

// H3: progress spam during detect does NOT extend the deadline — the
// call rides pr.call, never longCall (a longCall would have run past the
// budget for as long as the notes kept coming).
func TestDetectorAdversaryH3ProgressSpamDoesNotExtendDeadline(t *testing.T) {
	// Budget 1 s against a spam the test ends, not a clock: the double
	// sends a note every 25 ms until its release file exists — created
	// HERE, after the call returned — or 5 s pass (the cap: a longCall
	// host, its deadline reset by every note, returns the late answer at
	// the cap instead of hanging). The notes therefore provably crossed
	// the 1 s deadline whatever the scheduling. (A 1 s window against the
	// 1 s budget left the double's loop granularity — up to 25 ms — as
	// the whole margin: a host timer firing a few ms late accepted the
	// late answer.) On pr.call the deadline fires at 1 s.
	release := filepath.Join(t.TempDir(), "release")
	h := startDetectorHost(t, "progress-spam", map[string]string{
		"TESTPLUGIN_DETECT_DELAY_MS":   "5000",
		"TESTPLUGIN_SPAM_RELEASE_FILE": release,
	}, func(o *Options) {
		setDetTimeout(o, time.Second)
	}, nil, false)
	prov := onlyProvider(t, h)
	start := time.Now()
	_, err := prov.Detect(context.Background(), "failing-file", nil, twoInputs)
	el := time.Since(start)
	if !isTimeout(err) {
		t.Fatalf("want *TimeoutError, got %T %v", err, err)
	}
	// The pin is the KIND of answer (a timeout, not the late answer a
	// longCall would have returned). The ceiling is only a sanity bound
	// under the spam's 5 s cap, loose enough for a loaded box: with the
	// release file the call returns at its 1 s deadline, and a ceiling
	// near it measured the box, not the host.
	if el >= 4*time.Second {
		t.Fatalf("the call did not return on its 1 s budget: %s", el)
	}
	if el < 900*time.Millisecond {
		t.Fatalf("the call returned before its budget: %s", el)
	}
	// One hang is one count: the plugin keeps running.
	if detState(h) != StateRunning {
		t.Fatalf("state = %s after one hang, want running", detState(h))
	}
	// Release the spam: the double answers the hung call late (dropped on
	// arrival) and serves the next call right after it.
	if err := os.WriteFile(release, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	wantKeys(t, detect(t, prov, twoInputs), twoKeys...)
}

// H4: a plugin that ignores everything and wedges on stdin is ended by
// the breaker's process-group kill, and no goroutine outlives the
// process (a goroutine count across the run).
func TestDetectorAdversaryH4WedgedOnStdinKilledNoGoroutineLeak(t *testing.T) {
	runtime.GC()
	baseline := runtime.NumGoroutine()
	h := startDetectorHost(t, "wedge", nil, func(o *Options) { setDetTimeout(o, 200*time.Millisecond) }, nil, false)
	prov := onlyProvider(t, h)
	pr := h.find(detPluginID).getProc()
	if pr == nil {
		t.Fatal("no live process")
	}
	for i := 0; i < 3; i++ {
		if _, err := prov.Detect(context.Background(), "failing-file", nil, twoInputs); !isTimeout(err) {
			t.Fatalf("call %d: want *TimeoutError, got %T %v", i+1, err, err)
		}
	}
	waitUntil(t, 5*time.Second, func() bool { return detState(h) == StateDisabled }, "the breaker to disable the wedged plugin")
	// The breaker sets disabled first and kills right after; the death is
	// observed asynchronously.
	waitUntil(t, 5*time.Second, func() bool {
		select {
		case <-pr.Dead():
			return true
		default:
			return false
		}
	}, "the breaker kill to end the process")
	h.Stop(context.Background())
	waitUntil(t, 5*time.Second, func() bool {
		runtime.GC()
		return runtime.NumGoroutine() <= baseline+1
	}, fmt.Sprintf("goroutines to return to the baseline (%d) after the breaker kill", baseline))
}

// H5: describe never answers — the handshake deadline; a describe
// failure is a ProtocolError (NOT permanent), so the supervisor restarts
// it: restarting, the type reads down (transient) — three times — then
// the host breaker disables it: deterministic, `plugin_disabled`.
func TestDetectorAdversaryH5DescribeNeverAnswers(t *testing.T) {
	sink := &auditSink{}
	h := detectorHost(t, "describe-hang", nil, func(o *Options) {
		o.HandshakeTimeout = 300 * time.Millisecond
		o.Backoff = arcBackoff
	}, nil, sink)
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	sl, stop := recordStates(h)
	defer stop()
	err := h.Start(context.Background())
	if err == nil {
		t.Fatal("a plugin that never answers describe must not start")
	}
	pe := protocolErr(t, err)
	if !strings.Contains(pe.Error(), MethodDetectorDescribe) {
		t.Fatalf("the refusal must name detector.describe: %v", pe)
	}
	if isPermanent(err) {
		t.Fatal("a describe ProtocolError must not be permanent")
	}
	// Three refused describes, restarting between them, then the breaker.
	if n := countActions(sink, AuditDetectorDescribeRejected); n != 3 {
		t.Fatalf("describe refusals = %d, want 3: %v", n, sink.actions())
	}
	if got := strings.Join(describeRefusalStates(sink), ","); got != "restarting,restarting,disabled" {
		t.Fatalf("two transient restarts, then the deterministic disable: %s", got)
	}
	// The declared type reads the arc on the REAL snapshot: down
	// (transient) while the plugin restarts — polled across the window
	// arcBackoff holds open — disabled once the breaker opened.
	assertArcTypeStates(t, h, sl)
	if !sink.contains(AuditCircuitOpened) {
		t.Fatalf("the third refusal must open the host breaker: %v", sink.actions())
	}
	if detState(h) != StateDisabled {
		t.Fatalf("final state = %s, want disabled", detState(h))
	}
	if tr := mustType(t, h, "plugin:failing-file"); tr.State != DetectorStateDisabled {
		t.Fatalf("final type state = %s, want disabled", tr.State)
	}
	if len(h.DetectorProviders()) != 0 {
		t.Fatal("a plugin that never described exposes no provider")
	}
}

// H6: slow but lawful (80% of the budget) is ok and counted nowhere.
func TestDetectorAdversaryH6SlowButLawfulNotCounted(t *testing.T) {
	// 80% of a 4 s budget: the 800 ms of headroom keeps the row from
	// flaking on a loaded box (the review's note iii) without changing
	// what it proves. The premise IS an answer inside a deadline, so two
	// clocks meet here by margin — the one injection in this file that
	// cannot be made causal. What is asserted is the outcome (ok, not a
	// timeout: detect fatals on one) and that the double really took its
	// 80%; an upper bound on the elapsed time would measure only the
	// box's load after the answer had landed.
	h := startDetectorHost(t, "slow", map[string]string{"TESTPLUGIN_DETECT_DELAY_MS": "3200"}, func(o *Options) {
		setDetTimeout(o, 4*time.Second)
	}, nil, false)
	prov := onlyProvider(t, h)
	start := time.Now()
	out := detect(t, prov, twoInputs)
	if el := time.Since(start); el < 3100*time.Millisecond {
		t.Fatalf("the slow answer took %s: the double did not take its 80%% of the 4 s budget", el)
	}
	wantKeys(t, out, twoKeys...)
	p := h.find(detPluginID)
	p.mu.Lock()
	to, crash := p.consecTO, p.consec
	p.mu.Unlock()
	if to != 0 || crash != 0 {
		t.Fatalf("a slow lawful call counts nowhere: timeouts %d, crashes %d", to, crash)
	}
	if detState(h) != StateRunning {
		t.Fatalf("state = %s, want running", detState(h))
	}
}

// --- F: flapping -------------------------------------------------------------------

// F1: crash-loop mid-detect — every call is an `error` (a dead process,
// never a hang), the supervisor's backoff ladder spaces the restarts (no
// restart storm: exactly two restarts before the breaker) and the
// three-streak breaker disables it.
func TestDetectorAdversaryF1CrashLoopMidDetect(t *testing.T) {
	sink := &auditSink{}
	h := startDetectorHost(t, "crash", nil, func(o *Options) { o.Backoff = 250 * time.Millisecond }, sink, false)
	prov := onlyProvider(t, h)
	start := time.Now()
	for i := 1; i <= 3; i++ {
		_, err := prov.Detect(context.Background(), "failing-file", nil, twoInputs)
		if !errors.Is(err, ErrPluginDead) {
			t.Fatalf("call %d: want ErrPluginDead, got %T %v", i, err, err)
		}
		if isTimeout(err) {
			t.Fatalf("call %d: a crash is an error, never a hang", i)
		}
		waitUntil(t, 5*time.Second, func() bool { return detState(h) != StateRunning }, fmt.Sprintf("crash %d to be detected", i))
		if i < 3 {
			waitRunning(t, h)
		}
	}
	waitUntil(t, 5*time.Second, func() bool { return detState(h) == StateDisabled }, "the breaker to disable the crash-looping plugin")
	// The supervisor's ladder: each crash waits one backoff before the
	// respawn, and a respawn that comes up resets the ladder to its first
	// rung (the three-streak breaker bounds a crash loop, not an
	// ever-growing delay). Two restarts = two first-rung waits.
	elapsed := time.Since(start)
	if elapsed < 2*250*time.Millisecond-time.Millisecond {
		t.Fatalf("the backoff was skipped: three crashes in %s, want at least two 250 ms waits", elapsed)
	}
	st := h.Statuses()[0]
	if st.Restarts != 2 {
		t.Fatalf("restarts = %d, want 2 before the breaker (no restart storm)", st.Restarts)
	}
	if n := countActions(sink, AuditCrashed); n != 3 {
		t.Fatalf("crash rows = %d, want 3", n)
	}
	if !sink.contains(AuditCircuitOpened) {
		t.Fatalf("audit trail missing the breaker: %v", sink.actions())
	}
	// The spawn epoch moved on every spawn.
	if h.SpawnEpoch(detPluginID) == 0 {
		t.Fatal("SpawnEpoch must be set once the plugin spawned")
	}
}

// F3 (the host half): nondeterministic answers — the same input, a
// different Key per call — are each lawful on their own, so the host
// passes both through. Determinism is not knowable from one answer;
// that is exactly why the triage determinism probe exists (design 5.2).
// This row pins the FIXTURE's contract (the probe's premise) and the
// healthy double's determinism beside it (the probe's control).
func TestDetectorAdversaryF3NondeterministicKeysPassTheHost(t *testing.T) {
	h := startDetectorHost(t, "nondeterministic", nil, nil, nil, false)
	prov := onlyProvider(t, h)
	a := detect(t, prov, twoInputs)
	b := detect(t, prov, twoInputs)
	if len(a.Results) != 2 || len(b.Results) != 2 {
		t.Fatalf("each answer is complete on its own: %+v %+v", a, b)
	}
	ka, kb := a.Results[0].Facts[0].Key, b.Results[0].Facts[0].Key
	if ka == kb {
		t.Fatalf("the nondeterministic double answered the same Key twice (%q); the probe's premise is gone", ka)
	}
	for _, key := range []string{ka, kb} {
		if !strings.HasPrefix(key, "failed\nshop.spec.ts\n#") {
			t.Fatalf("a nondeterministic Key is still an owned, lawful Key: %q", key)
		}
	}
	if a.Results[0].Facts[0].Type != "plugin:failing-file" || b.Results[0].Facts[0].Type != "plugin:failing-file" {
		t.Fatalf("the nondeterministic facts keep the owned type: %+v %+v", a.Results[0], b.Results[0])
	}
	// The control: the healthy double answers the same Keys twice.
	ctl := startDetectorHost(t, "ok", nil, nil, nil, false)
	cprov := onlyProvider(t, ctl)
	wantKeys(t, detect(t, cprov, twoInputs), twoKeys...)
	wantKeys(t, detect(t, cprov, twoInputs), twoKeys...)
}

// --- G: garbage --------------------------------------------------------------------

// G1: a non-JSON stdout line during a call — the existing read loop
// kills the process; the call fails as a dead process, and the plugin
// restarts.
func TestDetectorAdversaryG1NonJSONStdoutLine(t *testing.T) {
	h := startGarbageHost(t, "non-json-line", nil, nil)
	prov := onlyProvider(t, h)
	_, err := prov.Detect(context.Background(), "failing-file", nil, twoInputs)
	if !errors.Is(err, ErrPluginDead) {
		t.Fatalf("want ErrPluginDead (the read loop kills the process), got %T %v", err, err)
	}
	waitUntil(t, 5*time.Second, func() bool { return detState(h) != StateRunning }, "the framing kill to be seen as a crash")
	waitRunning(t, h)
	wantKeys(t, detect(t, onlyProvider(t, h), twoInputs), twoKeys...)
}

// G2: JSON of the wrong shape — `results` missing or not an array,
// `facts` missing or not an array — is STRUCTURAL: a ProtocolError, the
// whole batch rejected (nothing stored); the next call works.
func TestDetectorAdversaryG2WrongShape(t *testing.T) {
	for _, variant := range []string{"results-missing", "results-not-array", "facts-missing", "facts-not-array"} {
		t.Run(variant, func(t *testing.T) {
			h := startGarbageHost(t, variant, nil, nil)
			prov := onlyProvider(t, h)
			out, err := prov.Detect(context.Background(), "failing-file", nil, twoInputs)
			pe := protocolErr(t, err)
			if !strings.Contains(pe.Error(), "structural") {
				t.Fatalf("wrong shape is structural garbage: %v", pe)
			}
			if len(out.Results) != 0 {
				t.Fatalf("a rejected batch stores nothing: %+v", out)
			}
			if detState(h) != StateRunning {
				t.Fatalf("structural garbage rejects the batch, not the process: state %s", detState(h))
			}
			wantKeys(t, detect(t, onlyProvider(t, h), twoInputs), twoKeys...)
		})
	}
}

// G3: `i` out of range, negative, duplicate or non-integer is structural.
func TestDetectorAdversaryG3IndexGarbage(t *testing.T) {
	for _, variant := range []string{"i-out-of-range", "i-negative", "i-duplicate", "i-non-integer", "i-missing"} {
		t.Run(variant, func(t *testing.T) {
			h := startGarbageHost(t, variant, nil, nil)
			out, err := onlyProvider(t, h).Detect(context.Background(), "failing-file", nil, twoInputs)
			pe := protocolErr(t, err)
			if !strings.Contains(pe.Error(), "structural") || !strings.Contains(pe.Error(), `"i"`) {
				t.Fatalf("index garbage is structural and names i: %v", pe)
			}
			if len(out.Results) != 0 {
				t.Fatalf("a rejected batch stores nothing: %+v", out)
			}
		})
	}
}

// G4: an echoed generation that differs rejects the batch: the process
// serving the call is not the formula the host believes.
func TestDetectorAdversaryG4GenerationMismatch(t *testing.T) {
	h := startGarbageHost(t, "generation-mismatch", nil, nil)
	out, err := onlyProvider(t, h).Detect(context.Background(), "failing-file", nil, twoInputs)
	pe := protocolErr(t, err)
	if !strings.Contains(pe.Error(), "generation") || len(out.Results) != 0 {
		t.Fatalf("a generation mismatch is structural: %v %+v", pe, out)
	}
}

// G5: a response over the 4 MiB detect cap is structural (the 64 MiB
// framing ceiling is process-wide and stays): the batch is rejected, the
// process is NOT killed, the next call works.
func TestDetectorAdversaryG5ResponseOverDetectCap(t *testing.T) {
	h := startGarbageHost(t, "oversize", nil, nil)
	prov := onlyProvider(t, h)
	out, err := prov.Detect(context.Background(), "failing-file", nil, twoInputs)
	pe := protocolErr(t, err)
	if !strings.Contains(pe.Error(), "4 MiB") || len(out.Results) != 0 {
		t.Fatalf("an over-cap response is rejected naming the cap: %v %+v", pe, out)
	}
	if detState(h) != StateRunning {
		t.Fatalf("the parse cap must not kill the process (the framing cap is the kill): state %s", detState(h))
	}
	wantKeys(t, detect(t, prov, twoInputs), twoKeys...)
}

// G6: the Key law is ValidProducerKey's — empty, over 512 B or invalid
// UTF-8 drops THAT FACT (content garbage); the invalid UTF-8 is judged
// on the RAW bytes before decoding; a `\ufffd` escape is valid and
// accepted, and a NUL inside a Key is accepted like any other text.
func TestDetectorAdversaryG6KeyLaw(t *testing.T) {
	rows := []struct {
		variant string
		want    []string
	}{
		{"key-empty", []string{"ok-1"}},
		{"key-too-long", []string{"ok-1"}},
		{"key-invalid-utf8", []string{"ok-1"}},
		{"key-nul", []string{"a\x00b", "ok-1"}},
		// A lone surrogate escape decodes to U+FFFD; the b after it stays.
		{"key-ufffd-escape", []string{"a\ufffdb", "b\ufffdc"}},
	}
	for _, row := range rows {
		t.Run(row.variant, func(t *testing.T) {
			h := startGarbageHost(t, row.variant, nil, nil)
			out, err := onlyProvider(t, h).Detect(context.Background(), "failing-file", nil, twoInputs)
			if err != nil {
				t.Fatalf("content garbage drops the fact, not the batch: %v", err)
			}
			wantKeys(t, out, row.want...)
			if out.Answered != 2 {
				t.Fatalf("answered = %d, want 2", out.Answered)
			}
			wantDropped := 2 - len(row.want)
			if out.Dropped != wantDropped {
				t.Fatalf("dropped = %d, want %d", out.Dropped, wantDropped)
			}
		})
	}
}

// G7: a fact of unknown type, a builtin name or a js: name is dropped —
// a plugin can never write another producer's identity; its own valid
// facts stand.
func TestDetectorAdversaryG7ForeignTypeDropped(t *testing.T) {
	for _, typ := range []string{"plugin:not-mine", "top", "js:g.x"} {
		t.Run(typ, func(t *testing.T) {
			h := startDetectorHost(t, "garbage", map[string]string{
				"TESTPLUGIN_DETECTOR_GARBAGE":   "type-foreign",
				"TESTPLUGIN_DETECTOR_FACT_TYPE": typ,
				"TESTPLUGIN_SPAWN_FILE":         filepath.Join(t.TempDir(), "spawns"),
			}, nil, nil, false)
			out := detect(t, onlyProvider(t, h), twoInputs)
			wantKeys(t, out, "ok-1") // the double's lawful second result
			if out.Dropped != 1 {
				t.Fatalf("dropped = %d, want 1", out.Dropped)
			}
		})
	}
}

// G9: more than 4 facts for one result, or the same type twice — that
// RESULT contributes nothing (its lawful fact included); the others stand.
func TestDetectorAdversaryG9TooManyFactsOrTypeTwice(t *testing.T) {
	for _, variant := range []string{"too-many-facts", "type-twice"} {
		t.Run(variant, func(t *testing.T) {
			h := startGarbageHost(t, variant, nil, nil)
			out := detect(t, onlyProvider(t, h), twoInputs)
			wantKeys(t, out, "ok-1")
			if len(out.Results) != 1 || out.Results[0].I != 1 {
				t.Fatalf("only result 1 survives: %+v", out.Results)
			}
			if out.Dropped < 2 {
				t.Fatalf("dropped = %d, want the whole result 1's facts", out.Dropped)
			}
		})
	}
}

// G10: every answered fact invalid (at least one answered, zero valid)
// is an escalation: `error` — the producer is broken, not declining.
func TestDetectorAdversaryG10EveryFactInvalidIsError(t *testing.T) {
	h := startGarbageHost(t, "all-invalid", nil, nil)
	out, err := onlyProvider(t, h).Detect(context.Background(), "failing-file", nil, twoInputs)
	pe := protocolErr(t, err)
	if !strings.Contains(pe.Error(), "invalid") || len(out.Results) != 0 {
		t.Fatalf("all-invalid answers are an error, not a decline: %v %+v", pe, out)
	}
	// A lawful decline (`results: []`) is NOT garbage: an empty batch
	// answers no entry and is ok.
	empty := detect(t, onlyProvider(t, h), nil)
	if len(empty.Results) != 0 || empty.Answered != 0 {
		t.Fatalf("an empty batch is a lawful decline: %+v", empty)
	}
}

// G11: a single line over 64 MiB is a framing error: the process is
// killed (kept); the plugin restarts and the next call works.
func TestDetectorAdversaryG11OversizedLineKillsProcess(t *testing.T) {
	// The oracle is the KIND of failure — the framing kill, a dead
	// process — so the call budget is generous: pumping 64 MiB through a
	// race-instrumented scanner on a loaded box must not race it.
	h := startGarbageHost(t, "oversize-line", func(o *Options) { setDetTimeout(o, 30*time.Second) }, nil)
	_, err := onlyProvider(t, h).Detect(context.Background(), "failing-file", nil, twoInputs)
	if !errors.Is(err, ErrPluginDead) {
		t.Fatalf("want ErrPluginDead (framing error kills the process), got %T %v", err, err)
	}
	waitUntil(t, 5*time.Second, func() bool { return detState(h) != StateRunning }, "the framing kill to be seen as a crash")
	waitRunning(t, h)
	wantKeys(t, detect(t, onlyProvider(t, h), twoInputs), twoKeys...)
}

// G14: a log notification flood during detect — the host rate-limits
// that plugin's log lines (20/s, burst 40), counts the drops (the
// counter), logs at most one summary line per second, and the call's
// deadline, answer and the host's log memory are unaffected.
func TestDetectorAdversaryG14LogFloodRateLimited(t *testing.T) {
	// "Thousands of log notifications per second": the flood is thousands
	// of lines, sized so the answer arrives with budget to spare even on
	// a loaded machine (the counts below are the oracle, not the clock).
	const flood = 5000
	buf := &syncBuffer{}
	// The logger is wired at construction: the read loop logs from its
	// own goroutine, so swapping h.log afterwards would race it.
	h := detectorHost(t, "logflood", map[string]string{"TESTPLUGIN_LOG_FLOOD": fmt.Sprint(flood)}, nil,
		slog.New(slog.NewTextHandler(buf, nil)), nil)
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := h.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	prov := onlyProvider(t, h)
	start := time.Now()
	wantKeys(t, detect(t, prov, twoInputs), twoKeys...)
	el := time.Since(start)
	if el > 3*time.Second {
		t.Fatalf("the flood delayed the answer into the 5 s budget: %s", el)
	}
	logged := strings.Count(buf.String(), "flood line")
	limit := 40 + int(20*el.Seconds()) + 5
	if logged < 40 || logged > limit {
		t.Fatalf("%d flood lines reached the host log in %s; the limiter allows the burst of 40 plus 20/s (at most %d)", logged, el, limit)
	}
	dropped := h.Statuses()[0].LogDropped
	if dropped != int64(flood-logged) {
		t.Fatalf("dropped = %d, want %d (every flood line is either logged or counted)", dropped, flood-logged)
	}
	if n := strings.Count(buf.String(), "log lines dropped"); n > int(el.Seconds())+2 {
		t.Fatalf("%d summary lines in %s: at most one per second", n, el)
	}
}

// --- the Key law at the boundary (unit) ----------------------------------------------

// The Key law's edges, judged on the parse alone: 512 B accepted and
// 513 dropped, empty dropped, a NUL accepted, invalid UTF-8 on the RAW
// bytes dropped before decoding, an escape decoding to U+FFFD accepted,
// a non-string key dropped, and five facts or one type twice costing a
// result its whole contribution.
func TestDetectorKeyLawBoundaries(t *testing.T) {
	owns := func(typ string) bool { return typ == "plugin:failing-file" }
	answer := func(facts ...[]string) json.RawMessage {
		var entries []string
		for i, fs := range facts {
			var items []string
			for _, k := range fs {
				km, _ := json.Marshal(k)
				items = append(items, fmt.Sprintf(`{"type":"plugin:failing-file","key":%s}`, km))
			}
			entries = append(entries, fmt.Sprintf(`{"i":%d,"facts":[%s]}`, i, strings.Join(items, ",")))
		}
		return json.RawMessage(`{"generation":"1","results":[` + strings.Join(entries, ",") + `]}`)
	}
	k512, k513 := strings.Repeat("k", 512), strings.Repeat("k", 513)
	out, err := parseDetectAnswer("p", "d", answer([]string{k512}, []string{k513}), 2, "1", owns)
	if err != nil || len(out.Results) != 1 || out.Results[0].Facts[0].Key != k512 || out.Dropped != 1 || out.Answered != 2 {
		t.Fatalf("512 B is lawful and 513 is not: %+v %v", out, err)
	}
	if out, err = parseDetectAnswer("p", "d", answer([]string{""}, []string{"a\x00b"}), 2, "1", owns); err != nil || len(out.Results) != 1 || out.Results[0].Facts[0].Key != "a\x00b" {
		t.Fatalf("empty drops, NUL is text: %+v %v", out, err)
	}
	raw := json.RawMessage(`{"generation":"1","results":[{"i":0,"facts":[{"type":"plugin:failing-file","key":"bad` + "\xff" + `"}]},{"i":1,"facts":[{"type":"plugin:failing-file","key":"ok"}]}]}`)
	if out, err = parseDetectAnswer("p", "d", raw, 2, "1", owns); err != nil || len(out.Results) != 1 || out.Results[0].I != 1 {
		t.Fatalf("invalid UTF-8 on the raw bytes drops that fact: %+v %v", out, err)
	}
	raw = json.RawMessage(`{"generation":"1","results":[{"i":0,"facts":[{"type":"plugin:failing-file","key":"a\udbffb"}]},{"i":1,"facts":[{"type":"plugin:failing-file","key":5}]}]}`)
	if out, err = parseDetectAnswer("p", "d", raw, 2, "1", owns); err != nil || len(out.Results) != 1 || out.Results[0].Facts[0].Key != "a\ufffdb" || out.Dropped != 1 {
		t.Fatalf("an escaped U+FFFD is accepted, a non-string key is dropped: %+v %v", out, err)
	}
	out, err = parseDetectAnswer("p", "d", answer([]string{"valid", "a", "b", "c", "d"}, []string{"ok"}), 2, "1", owns)
	if err != nil || len(out.Results) != 1 || out.Results[0].I != 1 || out.Dropped != 5 {
		t.Fatalf("five facts cost result 0 everything: %+v %v", out, err)
	}
	out, err = parseDetectAnswer("p", "d", answer([]string{"a", "b"}, []string{"ok"}), 2, "1", owns)
	if err != nil || len(out.Results) != 1 || out.Dropped != 2 {
		t.Fatalf("one type twice costs result 0 everything: %+v %v", out, err)
	}
	// A structural index garbage and a generation mismatch, on the parse.
	if _, err = parseDetectAnswer("p", "d", answer([]string{"a"}, []string{"b"}), 1, "1", owns); err == nil || !strings.Contains(err.Error(), "structural") {
		t.Fatalf("i out of range is structural: %v", err)
	}
	if _, err = parseDetectAnswer("p", "d", answer([]string{"a"}), 1, "2", owns); err == nil || !strings.Contains(err.Error(), "generation") {
		t.Fatalf("a generation mismatch is structural: %v", err)
	}
}

// --- the request, the providers and the epoch ---------------------------------------

// The host's half of the Keys-only wire: the request carries the
// detector, the generation, the config and per-request `i` plus ONLY the
// declared needs — never an identity — and the text caps hold at the
// wire even if a caller forgot them.
func TestDetectorDetectRequestCarriesOnlyNeedsFields(t *testing.T) {
	reqLog := filepath.Join(t.TempDir(), "requests.log")
	h := startDetectorHost(t, "ok", map[string]string{
		"TESTPLUGIN_DETECT_REQUEST_LOG": reqLog,
		"TESTPLUGIN_DETECTOR_NEEDS":     "status,trace,message",
	}, nil, nil, false)
	prov := onlyProvider(t, h)
	in := []DetectorDetectInput{{
		Status: "failed", Message: "short message", Trace: strings.Repeat("é", 10000), StableKey: "acme/proj/case-1",
	}}
	out, err := prov.Detect(context.Background(), "failing-file", json.RawMessage(`{"min":2}`), in)
	if err != nil {
		t.Fatalf("Detect: %v", err)
	}
	if out.Generation != "1" {
		t.Fatalf("the outcome names the generation it asked: %q", out.Generation)
	}
	raw := mustReadFixture(t, reqLog)
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(lines) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(lines))
	}
	var top map[string]json.RawMessage
	if err := json.Unmarshal([]byte(lines[0]), &top); err != nil {
		t.Fatalf("request is not JSON: %v", err)
	}
	if strings.Join(sortedKeys(top), ",") != "config,detector,generation,requests" {
		t.Fatalf("top-level request keys = %v", sortedKeys(top))
	}
	if string(top["detector"]) != `"failing-file"` || string(top["generation"]) != `"1"` || string(top["config"]) != `{"min":2}` {
		t.Fatalf("detector/generation/config = %s %s %s", top["detector"], top["generation"], top["config"])
	}
	var reqs []map[string]json.RawMessage
	if err := json.Unmarshal(top["requests"], &reqs); err != nil || len(reqs) != 1 {
		t.Fatalf("requests: %v (%v)", string(top["requests"]), err)
	}
	if strings.Join(sortedKeys(reqs[0]), ",") != "i,message,status,trace" {
		t.Fatalf("request keys = %v (needs: status, trace, message)", sortedKeys(reqs[0]))
	}
	if string(reqs[0]["i"]) != "0" || string(reqs[0]["status"]) != `"failed"` {
		t.Fatalf("i/status = %s %s", reqs[0]["i"], reqs[0]["status"])
	}
	// No identity crosses: the stable key never does (not a need), and no
	// id-shaped field exists.
	for _, leak := range []string{"acme/proj/case-1", "projectId", "orgId", "resultId", "caseId", "stableKey", "hash"} {
		if strings.Contains(lines[0], leak) {
			t.Fatalf("the request leaks %q: %s", leak, lines[0])
		}
	}
	// The 16 KiB text cap on a rune boundary (10,000 two-byte runes =
	// 20,000 bytes → 8,192 runes = 16,384 bytes)
	// (the trace is the huge field: the double's Key reads the message
	// only, so the answer stays a lawful Key).
	var trace string
	if err := json.Unmarshal(reqs[0]["trace"], &trace); err != nil || len(trace) != DetectorTextCap || trace[:len(trace)-2] != strings.Repeat("é", 8191) {
		t.Fatalf("trace cap: %d bytes (%v)", len(trace), err)
	}
	if !utf8.ValidString(trace) {
		t.Fatal("the truncation left invalid UTF-8")
	}
	// The answer derives from what the plugin SAW.
	if len(out.Results) != 1 || out.Results[0].Facts[0].Key != "failed\nshort message\n" {
		t.Fatalf("answer = %+v", out)
	}

	// The call caps: more than 500 requests, or over 8 MiB of request
	// JSON, is refused without a wire call.
	many := make([]DetectorDetectInput, DetectorMaxRequestsPerCall+1)
	if _, err := prov.Detect(context.Background(), "failing-file", nil, many); err == nil || !strings.Contains(err.Error(), "500") {
		t.Fatalf("501 requests must be refused naming the cap: %v", err)
	}
	big := make([]DetectorDetectInput, 500)
	for i := range big {
		big[i] = DetectorDetectInput{Status: "failed", Message: strings.Repeat("m", DetectorTextCap), Trace: strings.Repeat("t", DetectorTextCap)}
	}
	if _, err := prov.Detect(context.Background(), "failing-file", nil, big); err == nil || !strings.Contains(err.Error(), "8 MiB") {
		t.Fatalf("an over-8 MiB request must be refused naming the cap: %v", err)
	}
	if n := len(strings.Split(strings.TrimSpace(string(mustReadFixture(t, reqLog))), "\n")); n != 1 {
		t.Fatalf("a refused call never reaches the wire: %d requests recorded", n)
	}
}

func sortedKeys(m map[string]json.RawMessage) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// mustReadFixture reads a path the TEST itself supplied (the double's
// request recorder under t.TempDir()).
func mustReadFixture(t *testing.T, path string) []byte {
	t.Helper()
	//nolint:gosec // a fixture path the test created under t.TempDir()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// Providers exist only for a RUNNING plugin with a valid describe; the
// type's state follows the section 2.1 table through loaded, running,
// disabled and stopped, and the manifest's role is known throughout.
func TestDetectorProvidersAndTypeStates(t *testing.T) {
	h := detectorHost(t, "ok", nil, nil, nil, nil)
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(h.DetectorProviders()) != 0 {
		t.Fatal("a loaded, never-started plugin exposes no provider")
	}
	if tr := mustType(t, h, "plugin:failing-file"); tr.State != DetectorStateStarting || tr.Role != "primary" {
		t.Fatalf("loaded reads starting with the manifest role: %+v", tr)
	}
	if reg, _, _ := h.DetectorSnapshot().Type("plugin:failing-file"); reg.Described || reg.Desc.Name != "" {
		t.Fatalf("no describe yet: %+v", reg)
	}
	if err := h.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	prov := onlyProvider(t, h)
	desc, ok := prov.Detector("failing-file")
	if !ok || desc.Name != "Testplugin failing-file" || desc.Generation != "1" || len(desc.Types) != 1 || desc.Types[0].Warning != "" {
		t.Fatalf("the provider's live describe = %+v", desc)
	}
	if _, ok := prov.Detector("other"); ok {
		t.Fatal("an unknown detector id has no descriptor")
	}
	if tr := mustType(t, h, "plugin:failing-file"); tr.State != DetectorStateRunning {
		t.Fatalf("running + described reads running: %s", tr.State)
	}
	if err := h.DisablePlugin(detPluginID, "test"); err != nil {
		t.Fatalf("DisablePlugin: %v", err)
	}
	if len(h.DetectorProviders()) != 0 {
		t.Fatal("a disabled plugin exposes no provider")
	}
	if tr := mustType(t, h, "plugin:failing-file"); tr.State != DetectorStateDisabled {
		t.Fatalf("operator-disabled reads disabled: %s", tr.State)
	}
	if err := h.EnablePlugin(detPluginID); err != nil {
		t.Fatalf("EnablePlugin: %v", err)
	}
	waitRunning(t, h)
	onlyProvider(t, h)
	if tr := mustType(t, h, "plugin:failing-file"); tr.State != DetectorStateRunning {
		t.Fatalf("re-armed reads running: %s", tr.State)
	}
	h.Stop(context.Background())
	if tr := mustType(t, h, "plugin:failing-file"); tr.State != DetectorStateDown {
		t.Fatalf("stopped reads down (the next host load re-attaches): %s", tr.State)
	}
}

// The type state a reader sees is design 2.1's table, pure: the host
// state, the ownership, "has this process a valid describe" and the
// stopping mark (THE SENT CONTRACT: a deliberate stop has begun). The wire
// rows read the arc's transient state on a snapshot taken while the plugin
// really was `restarting` (assertArcTypeStates); this pins every row of
// the design's table white-box beside them, including the ones the wire
// shows only between its own transitions, and the stopping row: down
// whatever the host state still says, except for a conflict loser.
func TestDetectorTypeStateIsDesign21Table(t *testing.T) {
	for _, c := range []struct {
		host                       State
		owner, keyOwner, described bool
		stopping                   bool
		want                       DetectorTypeState
	}{
		{StateLoaded, true, true, false, false, DetectorStateStarting},
		{StateStarting, true, true, false, false, DetectorStateStarting},
		{StateRunning, true, true, true, false, DetectorStateRunning},
		{StateRunning, true, true, false, false, DetectorStateUnavailable},
		{StateRestarting, true, true, false, false, DetectorStateDown},
		{StateStopped, true, true, false, false, DetectorStateDown},
		{StateDisabled, true, true, false, false, DetectorStateDisabled},
		{StateRunning, false, true, true, false, DetectorStateConflict},
		{StateRunning, true, false, true, false, DetectorStateConflict},
		{StateRestarting, false, false, false, false, DetectorStateConflict},
		// The stopping row: a deliberate stop has begun; the host state
		// still says running until the stop completes, and the type reads
		// down meanwhile. Once the stop completed, the state's own row
		// reads: an operator's disable stays disabled (deterministic), a
		// stop reads down, a conflict loser conflict.
		{StateRunning, true, true, true, true, DetectorStateDown},
		{StateRunning, true, true, false, true, DetectorStateDown},
		{StateStopped, true, true, false, true, DetectorStateDown},
		{StateDisabled, true, true, false, true, DetectorStateDisabled},
		{StateRunning, false, true, true, true, DetectorStateConflict},
	} {
		if got := detectorTypeState(c.host, c.owner, c.keyOwner, c.described, c.stopping); got != c.want {
			t.Fatalf("detectorTypeState(%s, owner %v, keyOwner %v, described %v, stopping %v) = %s, want %s", c.host, c.owner, c.keyOwner, c.described, c.stopping, got, c.want)
		}
	}
}

// SpawnEpoch is monotonic per spawn: it moves on every spawn (a crash
// and its respawn), and an unknown plugin has none.
func TestDetectorSpawnEpochMonotonicPerSpawn(t *testing.T) {
	if got := (NewHost(Options{Enabled: true, Dir: t.TempDir()}, nil, nil)).SpawnEpoch("nope"); got != 0 {
		t.Fatalf("an unknown plugin's epoch = %d, want 0", got)
	}
	h := startDetectorHost(t, "crash", nil, nil, nil, false)
	e1 := h.SpawnEpoch(detPluginID)
	if e1 == 0 {
		t.Fatal("SpawnEpoch must be set once the plugin spawned")
	}
	if _, err := onlyProvider(t, h).Detect(context.Background(), "failing-file", nil, twoInputs); !errors.Is(err, ErrPluginDead) {
		t.Fatalf("want ErrPluginDead, got %v", err)
	}
	// The caller learns of the death before the supervisor does: wait for
	// the crash to register (the state leaves running), then for the
	// respawn — reading the epoch in between would read the old spawn.
	waitUntil(t, 5*time.Second, func() bool { return detState(h) != StateRunning }, "the crash to be detected")
	waitRunning(t, h)
	if e2 := h.SpawnEpoch(detPluginID); e2 <= e1 {
		t.Fatalf("SpawnEpoch did not move on the respawn: %d then %d", e1, e2)
	}
}

// The per-plugin log limiter is a token bucket: burst 40, then 20 lines
// per second, excess refused.
func TestLogLimiterTokenBucket(t *testing.T) {
	l := newLogLimiter()
	t0 := time.Unix(1700000000, 0)
	for i := 0; i < 40; i++ {
		if !l.allow(t0) {
			t.Fatalf("line %d inside the burst was refused", i+1)
		}
	}
	if l.allow(t0) {
		t.Fatal("the 41st line in one instant must be refused")
	}
	// 20 tokens per second: half a token accrues in 25 ms — not a token.
	if l.allow(t0.Add(25 * time.Millisecond)) {
		t.Fatal("half a token is not a token")
	}
	// 75 ms more: 1.5 accrued on top of the 0.5 held = two tokens.
	if !l.allow(t0.Add(100*time.Millisecond)) || !l.allow(t0.Add(125*time.Millisecond)) {
		t.Fatal("after 100 ms two tokens (0.5 held + 1.5 accrued) are available")
	}
	if l.allow(t0.Add(130 * time.Millisecond)) {
		t.Fatal("the 0.6 token left after two draws is not a token")
	}
	// A long silence refills up to the burst, never past it.
	for i := 0; i < 40; i++ {
		if !l.allow(t0.Add(10 * time.Second)) {
			t.Fatalf("the refill stops at the burst: line %d of 40 refused", i+1)
		}
	}
	if l.allow(t0.Add(10 * time.Second)) {
		t.Fatal("beyond the burst (40) the bucket must refuse")
	}
	// The zero value is a full bucket (a pluginState embeds one).
	var zero logLimiter
	for i := 0; i < 40; i++ {
		if !zero.allow(t0) {
			t.Fatalf("zero-value limiter: line %d of the burst refused", i+1)
		}
	}
	if zero.allow(t0) {
		t.Fatal("zero-value limiter must stop at the burst")
	}
}

// --- the seams the later lanes ride -------------------------------------------------

// OnDetectorDescribe fires once per spawn whose describe was VALIDATED
// (a respawn included — design section 9 compares every describe against
// the persisted last-described generation) and never on a refusal.
func TestDetectorOnDescribeHookFiresPerValidSpawn(t *testing.T) {
	var mu sync.Mutex
	var events []DetectorDescribeEvent
	hook := func(e DetectorDescribeEvent) {
		mu.Lock()
		defer mu.Unlock()
		events = append(events, e)
	}
	h := startDetectorHost(t, "crash", nil, func(o *Options) { o.OnDetectorDescribe = hook }, nil, false)
	snapshot := func() []DetectorDescribeEvent {
		mu.Lock()
		defer mu.Unlock()
		return append([]DetectorDescribeEvent(nil), events...)
	}
	// The hook fires on the supervise goroutine AFTER the state reached
	// running (W-4: only a spawn that succeeded fires it), so "running" —
	// what Start and waitRunning wait for — does not imply "fired": the
	// oracle waits for the event itself, never on an ordering between the
	// two that a loaded box can invert.
	waitUntil(t, 5*time.Second, func() bool { return len(snapshot()) >= 1 }, "the first spawn's describe event")
	if ev := snapshot(); len(ev) != 1 || ev[0].PluginID != detPluginID || len(ev[0].Detectors) != 1 ||
		ev[0].Detectors[0].ID != "failing-file" || ev[0].Detectors[0].Types[0].Name != "plugin:failing-file" {
		t.Fatalf("one validated describe per spawn: %+v", ev)
	}
	// A crash and its respawn: a second event.
	if _, err := onlyProvider(t, h).Detect(context.Background(), "failing-file", nil, twoInputs); !errors.Is(err, ErrPluginDead) {
		t.Fatalf("want ErrPluginDead, got %v", err)
	}
	waitUntil(t, 5*time.Second, func() bool { return detState(h) != StateRunning }, "the crash to be detected")
	waitRunning(t, h)
	waitUntil(t, 5*time.Second, func() bool { return len(snapshot()) >= 2 }, "the respawn's describe event")
	if ev := snapshot(); len(ev) != 2 {
		t.Fatalf("a respawn fires the hook again: %d events", len(ev))
	}

	// A refused describe never reaches the hook.
	fired := false
	h2 := detectorHost(t, "describe-garbage", map[string]string{"TESTPLUGIN_DETECTOR_GARBAGE": "refines"},
		func(o *Options) {
			o.OnDetectorDescribe = func(DetectorDescribeEvent) { fired = true }
			o.Backoff = 50 * time.Millisecond
		}, nil, nil)
	if err := h2.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := h2.Start(context.Background()); err == nil {
		t.Fatal("a refused describe must not start")
	}
	if fired {
		t.Fatal("the hook fired on a refused describe")
	}
}

// A plugin that declares the capability but negotiates a plugin API
// below 1.2.0 is never asked to describe (the wire's minor does not
// exist for it): it runs, owns its types, and they read unavailable —
// the table's transient "running without a valid describe" row.
func TestDetectorNegotiatedBelow12StaysUnavailable(t *testing.T) {
	// The manifest spans 1.0.0 to 2.0.0 (it includes 1.2.0, so the
	// load-time gate passes); the binary answers the highest version it
	// implements, 1.1.0.
	h := detectorHostIn(t, strings.Replace(detectorManifest, `">=1.2.0 <2.0.0"`, `">=1.0.0 <2.0.0"`, 1), "", map[string]string{
		"TESTPLUGIN_API":        "1.1.0",
		"TESTPLUGIN_EXTRA_CAPS": CapTriageDetector,
	}, nil, nil, nil)
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := h.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if got := h.find(detPluginID).negotiatedAPI(); got != "1.1.0" {
		t.Fatalf("negotiated %q, want 1.1.0", got)
	}
	if detState(h) != StateRunning {
		t.Fatalf("state = %s, want running (nothing refused)", detState(h))
	}
	if tr := mustType(t, h, "plugin:failing-file"); tr.State != DetectorStateUnavailable || tr.Role != "primary" || !tr.Owner {
		t.Fatalf("running without a valid describe reads unavailable, owned, with the manifest role: %+v", tr)
	}
	if reg, _, _ := h.DetectorSnapshot().Type("plugin:failing-file"); reg.Described {
		t.Fatalf("no describe happened: %+v", reg)
	}
	if len(h.DetectorProviders()) != 0 {
		t.Fatal("a running plugin without a valid describe exposes no provider")
	}
}

// A detector id the running plugin does not serve is refused without a
// wire call (ErrDetectorUnavailable), and so is a disabled plugin's
// (ErrCircuitOpen, the state-based refusal).
func TestDetectorDetectRefusalsWithoutAWireCall(t *testing.T) {
	reqLog := filepath.Join(t.TempDir(), "requests.log")
	h := startDetectorHost(t, "ok", map[string]string{"TESTPLUGIN_DETECT_REQUEST_LOG": reqLog}, nil, nil, false)
	prov := onlyProvider(t, h)
	if _, err := prov.Detect(context.Background(), "not-declared", nil, twoInputs); !errors.Is(err, ErrDetectorUnavailable) {
		t.Fatalf("want ErrDetectorUnavailable, got %T %v", err, err)
	}
	if _, err := prov.Detect(context.Background(), "failing-file", nil, make([]DetectorDetectInput, 501)); err == nil || !strings.Contains(err.Error(), "500") {
		t.Fatalf("an over-cap call is refused before the wire: %v", err)
	}
	if _, err := os.Stat(reqLog); !os.IsNotExist(err) {
		t.Fatalf("a refused call never reached the plugin (recorder: %v)", err)
	}
	if err := h.DisablePlugin(detPluginID, "test"); err != nil {
		t.Fatalf("DisablePlugin: %v", err)
	}
	if _, err := prov.Detect(context.Background(), "failing-file", nil, twoInputs); !errors.Is(err, ErrCircuitOpen) {
		t.Fatalf("want ErrCircuitOpen, got %T %v", err, err)
	}
	// A describe belongs to the process that answered it: an operator
	// disable (host_admin.go, outside this change's named files) goes
	// through setState, which drops it like a crash or the breaker does.
	if reg, _, _ := h.DetectorSnapshot().Type("plugin:failing-file"); reg.Described {
		t.Fatalf("an operator-disabled plugin holds no live describe: %+v", reg)
	}
	if _, ok := prov.Detector("failing-file"); ok {
		t.Fatal("a disabled plugin's process is gone: no live describe")
	}
}

// --- G15: the describe's schema compile is HERMETIC --------------------------------
//
// design 5.3, row G15 (found by the master's probe after the spec's
// approval): the validator's DEFAULT loader reads file:// URLs, so a
// plugin's $ref could make the host open a file — and put the file's
// first offending character into the refusal, which reaches the audit
// row. The law (the spec's "A described config schema resolves no
// external reference"): a $ref naming a file or a URL, or a remote
// $schema, is refused with the describe rejected; the host reads no file
// and makes no request on a plugin's behalf; a reference INSIDE the
// schema resolves; the text is bounded before it is parsed.

// The two lawful refusals of a schema (design 5.3, rows G15 and the
// draft ruling of design 2.2): a reference that leaves the schema, and a
// dialect that is not 2020-12.
const (
	g15ExternalRef = "external schema reference refused"
	g15Dialect     = "declares dialect"
)

// g15Arc runs the describe-garbage arc for a describe whose schema
// references ref, with the host log captured, and returns the audit
// sink, the log and Start's error.
func g15Arc(t *testing.T, variant, ref string) (*auditSink, string, error) {
	t.Helper()
	return g15ArcEnv(t, "describe-garbage", map[string]string{
		"TESTPLUGIN_DETECTOR_GARBAGE":    variant,
		"TESTPLUGIN_DETECTOR_SCHEMA_REF": ref,
	})
}

// g15ArcEnv is g15Arc over any detector mode and plugin environment: a
// describe that must be refused, the plugin never served for detection.
func g15ArcEnv(t *testing.T, mode string, env map[string]string) (*auditSink, string, error) {
	t.Helper()
	buf := &syncBuffer{}
	sink := &auditSink{}
	h := detectorHost(t, mode, env, func(o *Options) { o.Backoff = 50 * time.Millisecond }, slog.New(slog.NewTextHandler(buf, nil)), sink)
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	err := h.Start(context.Background())
	if err == nil {
		t.Fatal("a describe whose schema references outside itself must not start the plugin")
	}
	if len(h.DetectorProviders()) != 0 {
		t.Fatal("a refused describe is never served for detection")
	}
	return sink, buf.String(), err
}

// g15RefusalText asserts the refusal carries sentence and names ref, and
// answers the message with ref cut out (the refusal must be a function of
// the reference alone).
func g15RefusalText(t *testing.T, err error, sentence, ref string) string {
	t.Helper()
	if err == nil {
		t.Fatalf("compiled; want %q naming %q", sentence, ref)
	}
	if !strings.Contains(err.Error(), sentence) || !strings.Contains(err.Error(), ref) {
		t.Fatalf("the refusal must say %q and name %q: %v", sentence, ref, err)
	}
	return strings.ReplaceAll(err.Error(), ref, "<ref>")
}

// g15Refused asserts the law on the whole arc: the error, every describe
// refusal's audit row and the host log carry sentence and name ref, and
// none of them carries any of forbidden.
func g15Refused(t *testing.T, err error, sink *auditSink, log, sentence, ref string, forbidden ...string) {
	t.Helper()
	pe := protocolErr(t, err)
	if n := countActions(sink, AuditDetectorDescribeRejected); n != 3 {
		t.Fatalf("describe refusals = %d, want 3: %v", n, sink.actions())
	}
	texts := []string{pe.Error(), pe.Detail, log}
	for _, e := range sink.events() {
		if e.Action == AuditDetectorDescribeRejected {
			if !strings.Contains(e.Detail, ref) || !strings.Contains(e.Detail, sentence) {
				t.Fatalf("the audit row must say %q and name %q, nothing else of it: %+v", sentence, ref, e)
			}
			texts = append(texts, e.Detail, e.From, e.To)
		}
	}
	if !strings.Contains(pe.Error(), sentence) || !strings.Contains(pe.Error(), ref) {
		t.Fatalf("the refusal must say %q and name %q: %v", sentence, ref, pe)
	}
	for _, f := range forbidden {
		for _, txt := range texts {
			if strings.Contains(txt, f) {
				t.Fatalf("a refusal, an audit row or a log line carries %q: %s", f, txt)
			}
		}
	}
}

func g15SchemaRef(t *testing.T, ref string) json.RawMessage {
	t.Helper()
	return json.RawMessage(`{"$ref":` + strconv.Quote(ref) + `}`)
}

// G15a: a $ref to a file holding a VALID schema is refused — before the
// fix it compiled, because the host read the file. The refusal is a
// function of the reference alone: the same text for a valid file, a
// missing path and an unreadable file, so the host consulted none of
// them.
func TestDetectorAdversaryG15aRefToAValidFileIsRefused(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "schema.json")
	if err := os.WriteFile(file, []byte(`{"type":"object"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	ref := "file://" + file
	want := g15RefusalText(t, compileDetectorSchema(g15SchemaRef(t, ref)), g15ExternalRef, ref)

	missing := "file://" + filepath.Join(dir, "absent.json")
	if got := g15RefusalText(t, compileDetectorSchema(g15SchemaRef(t, missing)), g15ExternalRef, missing); got != want {
		t.Fatalf("the refusal for a missing file differs from the valid file's, so the host consulted the filesystem:\n%s\n%s", want, got)
	}
	if err := os.Chmod(file, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(file, 0o600) })
	if got := g15RefusalText(t, compileDetectorSchema(g15SchemaRef(t, ref)), g15ExternalRef, ref); got != want {
		t.Fatalf("the refusal for an unreadable file differs from the valid file's, so the host consulted the filesystem:\n%s\n%s", want, got)
	}
	// Through the wire: the describe is refused and the plugin follows the arc.
	sink, log, startErr := g15Arc(t, "ref-external", ref)
	g15Refused(t, startErr, sink, log, g15ExternalRef, ref)
}

// G15b: a $ref to a file holding garbage is refused, and the error text,
// the audit row and every log line carry none of its characters (before
// the fix the validator's parse error quoted the file's first rune).
func TestDetectorAdversaryG15bRefToAGarbageFileLeaksNothing(t *testing.T) {
	const content = "ØG15-SECRET-9q" // a non-ASCII first rune: the old error quoted it
	dir := t.TempDir()
	file := filepath.Join(dir, "notes.txt")
	if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	ref := "file://" + file
	g15RefusalText(t, compileDetectorSchema(g15SchemaRef(t, ref)), g15ExternalRef, ref)
	sink, log, startErr := g15Arc(t, "ref-external", ref)
	g15Refused(t, startErr, sink, log, g15ExternalRef, ref, "Ø", "G15-SECRET", "SECRET-9q")
}

// G15c: a $ref to a URL is refused and the host makes no request — a
// counting server sees zero hits.
func TestDetectorAdversaryG15cRefToAURLIsRefusedWithNoRequest(t *testing.T) {
	var hits atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		_, _ = w.Write([]byte(`{"type":"object"}`))
	}))
	defer srv.Close()
	ref := srv.URL + "/schema.json"
	g15RefusalText(t, compileDetectorSchema(g15SchemaRef(t, ref)), g15ExternalRef, ref)
	sink, log, startErr := g15Arc(t, "ref-external", ref)
	g15Refused(t, startErr, sink, log, g15ExternalRef, ref)
	if n := hits.Load(); n != 0 {
		t.Fatalf("the host made %d request(s) on the plugin's behalf", n)
	}
}

// G15d: a remote $schema is refused with no request.
func TestDetectorAdversaryG15dRemoteDialectIsRefusedWithNoRequest(t *testing.T) {
	var hits atomic.Int64
	var srv *httptest.Server // the body is built from the server's own URL, never from the request
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		_, _ = w.Write([]byte(`{"$schema":"https://json-schema.org/draft/2020-12/schema","$id":"` + srv.URL + `/dialect","type":["object","boolean"]}`))
	}))
	defer srv.Close()
	ref := srv.URL + "/dialect"
	g15RefusalText(t, compileDetectorSchema(json.RawMessage(`{"$schema":`+strconv.Quote(ref)+`,"type":"object"}`)), g15Dialect, ref)
	// A remote $schema is not the 2020-12 dialect either: the draft ruling
	// (design 2.2) refuses it first, in its own words — still no request.
	sink, log, startErr := g15Arc(t, "remote-dialect", ref)
	g15Refused(t, startErr, sink, log, g15Dialect, ref)
	if n := hits.Load(); n != 0 {
		t.Fatalf("the host made %d request(s) for the remote $schema", n)
	}
}

// G15e: internal #/ references — a recursive one included — compile and
// the compile terminates: the validator compiles each subschema once; a
// reference is a pointer, never an expansion.
func TestDetectorAdversaryG15eInternalRecursiveRefsCompileWithinDeadline(t *testing.T) {
	shapes := map[string]string{
		"root self":            `{"$ref":"#"}`,
		"recursive tree":       `{"type":"object","properties":{"children":{"type":"array","items":{"$ref":"#"}}}}`,
		"mutual $defs":         `{"$defs":{"a":{"$ref":"#/$defs/b"},"b":{"$ref":"#/$defs/a"}}}`,
		"anchor loop":          `{"$defs":{"n":{"$anchor":"n","properties":{"next":{"$ref":"#n"}}}}}`,
		"$id cross loop":       `{"$defs":{"a":{"$id":"urn:t:a","$ref":"urn:t:b"},"b":{"$id":"urn:t:b","$ref":"urn:t:a"}}}`,
		"self by its location": `{"$ref":"` + detectorSchemaBase + `"}`,
	}
	for name, raw := range shapes {
		t.Run(name, func(t *testing.T) {
			done := make(chan error, 1)
			start := time.Now()
			go func() { done <- compileDetectorSchema(json.RawMessage(raw)) }()
			select {
			case err := <-done:
				if err != nil {
					t.Fatalf("an internal reference must resolve: %v", err)
				}
				if el := time.Since(start); el > time.Second {
					t.Fatalf("compiled in %s, which is not bounded", el)
				}
			case <-time.After(5 * time.Second):
				t.Fatal("the compile did not terminate within 5 s")
			}
		})
	}
}

// G15f: an internal $ref through $defs, anyOf, items and an anchor
// compiles (the ordinary shape of a real config schema), while the line
// sits exactly at "outside the schema": a dangling INTERNAL reference is
// an ordinary compile error, a reference to another document is an
// external reference.
func TestDetectorAdversaryG15fInternalRefThroughDefsCompiles(t *testing.T) {
	lawful := `{
		"type": "object",
		"properties": {
			"mode":   {"$ref": "#/$defs/mode"},
			"modes":  {"type": "array", "items": {"$ref": "#/$defs/mode"}},
			"base":   {"$ref": "#base"},
			"scoped": {"$ref": "urn:t:scoped"}
		},
		"$defs": {
			"mode": {"anyOf": [{"type": "string", "enum": ["strict", "lenient"]}, {"$ref": "#/$defs/n"}]},
			"n": {"type": "integer", "minimum": 0},
			"b": {"$anchor": "base", "type": "boolean"},
			"s": {"$id": "urn:t:scoped", "type": "string"}
		}
	}`
	if err := compileDetectorSchema(json.RawMessage(lawful)); err != nil {
		t.Fatalf("internal references through $defs, anyOf, items and an anchor must compile: %v", err)
	}
	// A dangling internal reference: an ordinary compile error, NOT an
	// external one.
	err := compileDetectorSchema(json.RawMessage(`{"type":"object","properties":{"x":{"$ref":"#/$defs/absent"}}}`))
	if err == nil || strings.Contains(err.Error(), "external schema reference") {
		t.Fatalf("a dangling internal reference is a compile error, not an external one: %v", err)
	}
	// Another document is external, whatever the spelling. A RELATIVE
	// spelling is named as the compiler resolved it against the schema's
	// location (the loader is handed the resolved URL, never the literal):
	// under the old opaque URN base these two resolved back onto the
	// schema itself and compiled as a reference to the whole schema.
	for raw, named := range map[string]string{
		`{"$ref":"other.json"}`:                           "testorama://plugin-detector/other.json",
		`{"$ref":"urn:t:other"}`:                          "urn:t:other",
		`{"properties":{"x":{"$ref":"../sibling.json"}}}`: "testorama://plugin-detector/sibling.json",
	} {
		g15RefusalText(t, compileDetectorSchema(json.RawMessage(raw)), g15ExternalRef, named)
	}
}

// G15g: the schema text is bounded BEFORE it is parsed — 16384 bytes
// compile, 16385 are refused naming the cap, valid JSON or not.
func TestDetectorAdversaryG15gSchemaCapAtTheBoundary(t *testing.T) {
	const head, tail = `{"type":"object","description":"`, `"}`
	schema := func(size int) json.RawMessage {
		return json.RawMessage(head + strings.Repeat("x", size-len(head)-len(tail)) + tail)
	}
	if err := compileDetectorSchema(schema(DetectorConfigSchemaCap)); err != nil {
		t.Fatalf("%d bytes must compile: %v", DetectorConfigSchemaCap, err)
	}
	err := compileDetectorSchema(schema(DetectorConfigSchemaCap + 1))
	if err == nil || !strings.Contains(err.Error(), "16385") || !strings.Contains(err.Error(), "16384") {
		t.Fatalf("%d bytes must be refused naming the cap: %v", DetectorConfigSchemaCap+1, err)
	}
	err = compileDetectorSchema(json.RawMessage(strings.Repeat(" ", DetectorConfigSchemaCap+1)))
	if err == nil || !strings.Contains(err.Error(), "16385") {
		t.Fatalf("the cap is applied before the parse (not %q): %v", "not valid JSON", err)
	}
}

// G15h: the wire speaks ONE dialect (design 2.2: "configSchema is JSON
// Schema draft 2020-12 or null"). A described configSchema whose
// $schema is present and is not the 2020-12 identifier is refused in our
// own words — naming the dialect that was asked for — wherever in the
// document the $schema sits, and the plugin follows the arc. The
// identifier is the validator's embedded 2020-12 metaschema's own (the
// authority on the exact string). The validator would ALSO compile
// draft-07, 2019-09, draft-06 and draft-04 from embedded metaschemas,
// the http spelling of 2020-12, and the moving "latest" alias
// json-schema.org/schema (today 2020-12, tomorrow whatever the host's
// validator calls latest) — none of those is the law's dialect.
func TestDetectorAdversaryG15hOtherDialectIsRefusedNamingIt(t *testing.T) {
	for name, dialect := range map[string]string{
		"draft-07":             "http://json-schema.org/draft-07/schema#",
		"draft-07, no hash":    "http://json-schema.org/draft-07/schema",
		"2019-09":              "https://json-schema.org/draft/2019-09/schema",
		"draft-06":             "http://json-schema.org/draft-06/schema#",
		"draft-04":             "http://json-schema.org/draft-04/schema#",
		"the moving latest":    "https://json-schema.org/schema",
		"http look-alike":      "http://json-schema.org/draft/2020-12/schema",
		"a non-empty fragment": "https://json-schema.org/draft/2020-12/schema#x",
	} {
		t.Run(name, func(t *testing.T) {
			raw := json.RawMessage(`{"$schema":` + strconv.Quote(dialect) + `,"type":"object"}`)
			g15RefusalText(t, compileDetectorSchema(raw), g15Dialect, dialect)
		})
	}
	for name, raw := range map[string]string{
		"a number":                 `{"$schema":7,"type":"object"}`,
		"null":                     `{"$schema":null,"type":"object"}`,
		"an object":                `{"$schema":{"a":1},"type":"object"}`,
		"an embedded resource":     `{"$defs":{"x":{"$id":"urn:t:x","$schema":"http://json-schema.org/draft-07/schema#","type":"object"}}}`,
		"deep inside, under items": `{"properties":{"l":{"items":{"anyOf":[{"$schema":"https://json-schema.org/draft/2019-09/schema","type":"string"}]}}}}`,
	} {
		t.Run(name, func(t *testing.T) {
			err := compileDetectorSchema(json.RawMessage(raw))
			if err == nil || !strings.Contains(err.Error(), g15Dialect) || strings.Contains(err.Error(), g15ExternalRef) {
				t.Fatalf("a $schema that is not the 2020-12 identifier is refused as a DIALECT, in our words: %v", err)
			}
		})
	}
	// Through the wire: the double describes a draft-07 schema and the
	// plugin follows the arc; the audit rows name the dialect asked for.
	const draft07 = `{"$schema":"http://json-schema.org/draft-07/schema#","type":"object"}`
	sink, log, startErr := g15ArcEnv(t, "ok", map[string]string{"TESTPLUGIN_DETECTOR_SCHEMA": draft07})
	g15Refused(t, startErr, sink, log, g15Dialect, "http://json-schema.org/draft-07/schema#")
}

// G15i: the exact 2020-12 identifier compiles, with and without the
// trailing "#"; an absent $schema compiles as the same dialect (the
// validator's default); a null configSchema — no schema — stays lawful.
func TestDetectorAdversaryG15iThe202012DialectCompiles(t *testing.T) {
	const id = "https://json-schema.org/draft/2020-12/schema"
	for name, raw := range map[string]string{
		"the identifier":             `{"$schema":"` + id + `","type":"object"}`,
		"the identifier, trailing #": `{"$schema":"` + id + `#","type":"object"}`,
		"absent":                     `{"type":"object"}`,
		"with internal references":   `{"$schema":"` + id + `","properties":{"a":{"$ref":"#/$defs/a"}},"$defs":{"a":{"type":"integer"}}}`,
		"a boolean schema":           `true`,
		// The dialect walk reads KEYWORD positions only (the review's note
		// i): a property NAMED "$schema", or a "$schema" inside enum data,
		// is not the keyword.
		"$schema as a property name": `{"$schema":"` + id + `","properties":{"$schema":{"type":"string"}}}`,
		"$schema inside enum data":   `{"$schema":"` + id + `","enum":[{"$schema":7},{"$schema":"http://json-schema.org/draft-07/schema#"}]}`,
	} {
		t.Run(name, func(t *testing.T) {
			if err := compileDetectorSchema(json.RawMessage(raw)); err != nil {
				t.Fatalf("the 2020-12 dialect must compile: %v", err)
			}
		})
	}
	if err := compileDetectorSchema(json.RawMessage(`null`)); err != nil {
		t.Fatalf("a null configSchema (no schema) stays lawful: %v", err)
	}
	// Through the wire: the double describes with the exact identifier and
	// serves — the schema rides the describe untouched.
	h := startDetectorHost(t, "ok", map[string]string{
		"TESTPLUGIN_DETECTOR_SCHEMA": `{"$schema":"` + id + `","type":"object"}`,
	}, nil, nil, false)
	desc, ok := onlyProvider(t, h).Detector("failing-file")
	if !ok || !strings.Contains(string(desc.ConfigSchema), id) {
		t.Fatalf("the described schema must carry the identifier: %+v", desc)
	}
}

// --- G16: the review of record's items -------------------------------------------
//
// The wire's review of record (opus) approved the hermetic compile, the
// Key law, the wire bounds, the concurrency and the seven rulings, and
// found five items plus the one the triage lane hit. Their rows live
// here, one test per row, red first.

func detectorTestManifest(t *testing.T) Manifest {
	t.Helper()
	m, err := LoadManifest(writeManifest(t, detectorManifest))
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// g16Doubling is the review's exponential shape: `levels` nodes under
// $defs where every node but the last is allOf of TWO references to the
// next, the root referencing the first. Its expansion doubles per level.
func g16Doubling(levels int) json.RawMessage {
	var b strings.Builder
	b.WriteString(`{"$ref":"#/$defs/d0","$defs":{`)
	for i := 0; i < levels; i++ {
		if i > 0 {
			b.WriteString(",")
		}
		if i == levels-1 {
			fmt.Fprintf(&b, `"d%d":{"type":"string"}`, i)
			break
		}
		fmt.Fprintf(&b, `"d%d":{"allOf":[{"$ref":"#/$defs/d%d"},{"$ref":"#/$defs/d%d"}]}`, i, i+1, i+1)
	}
	b.WriteString(`}}`)
	return json.RawMessage(b.String())
}

// g16Linear is a chain of `levels` nodes, each allOf of ONE reference to
// the next: its expansion grows by two per level.
func g16Linear(levels int) json.RawMessage {
	var b strings.Builder
	b.WriteString(`{"$ref":"#/$defs/l0","$defs":{`)
	for i := 0; i < levels; i++ {
		if i > 0 {
			b.WriteString(",")
		}
		if i == levels-1 {
			fmt.Fprintf(&b, `"l%d":{"type":"string"}`, i)
			break
		}
		fmt.Fprintf(&b, `"l%d":{"allOf":[{"$ref":"#/$defs/l%d"}]}`, i, i+1)
	}
	b.WriteString(`}}`)
	return json.RawMessage(b.String())
}

// g16AtTheBound assembles a schema whose expansion is EXACTLY the bound,
// from a 10-level doubling chain (node costs 2045, 1021, 509, 253, 125,
// 61, 29, 13, 5, 1), a 7-node linear chain (13) and a node x that is
// allOf of seventeen references to them: cost(x) = 1 + 17 + 9981 = 9999,
// so the root's $ref makes it 10 000. `extra` adds one allOf branch to x.
func g16AtTheBound(extra string) json.RawMessage {
	var b strings.Builder
	b.WriteString(`{"$ref":"#/$defs/x","$defs":{`)
	for i := 0; i < 10; i++ {
		if i > 0 {
			b.WriteString(",")
		}
		if i == 9 {
			fmt.Fprintf(&b, `"d%d":{"type":"string"}`, i)
			break
		}
		fmt.Fprintf(&b, `"d%d":{"allOf":[{"$ref":"#/$defs/d%d"},{"$ref":"#/$defs/d%d"}]}`, i, i+1, i+1)
	}
	for i := 0; i < 7; i++ {
		b.WriteString(",")
		if i == 6 {
			fmt.Fprintf(&b, `"n%d":{"type":"string"}`, i)
			break
		}
		fmt.Fprintf(&b, `"n%d":{"allOf":[{"$ref":"#/$defs/n%d"}]}`, i, i+1)
	}
	b.WriteString(`,"x":{"allOf":[`)
	for i, r := range []string{"d0", "d1", "d2", "d3", "d4", "d5", "d6", "d7", "d8", "d0", "d0", "d1", "d2", "d3", "d6", "d8", "n0"} {
		if i > 0 {
			b.WriteString(",")
		}
		fmt.Fprintf(&b, `{"$ref":"#/$defs/%s"}`, r)
	}
	if extra != "" {
		b.WriteString("," + extra)
	}
	b.WriteString(`]}}}`) // x, $defs, the root
	return json.RawMessage(b.String())
}

// G16a: the review's exponential shape, 20 levels of allOf over two
// references to the next (about 1.3 KB), is refused at describe, by
// name, with the expansion and the bound. Before the fix it compiled in
// 1.5 ms, and validating {} against it took seconds.
func TestDetectorAdversaryG16aExponentialSchemaIsRefused(t *testing.T) {
	raw := g16Doubling(20)
	if len(raw) > 2048 {
		t.Fatalf("the review's shape is about 1.3 KB, got %d bytes", len(raw))
	}
	n, err := schemaExpansion(raw)
	if err != nil {
		t.Fatalf("expansion: %v", err)
	}
	if want := int64(1<<21 - 2); n != want {
		t.Fatalf("a 20-level doubling chain expands to %d nodes, want %d (it doubles per level)", n, want)
	}
	err = compileDetectorSchema(raw)
	if err == nil {
		t.Fatal("an exponential schema compiled; validating a config against it would wedge the triage consumer")
	}
	for _, want := range []string{"expands to", strconv.FormatInt(n, 10), strconv.Itoa(SchemaExpansionBound)} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("the refusal must name the expansion and the bound (%q): %v", want, err)
		}
	}
	// Through the wire: the double describes it and the plugin follows the arc.
	sink, log, startErr := g15ArcEnv(t, "ok", map[string]string{"TESTPLUGIN_DETECTOR_SCHEMA": string(raw)})
	g15Refused(t, startErr, sink, log, "expands to", strconv.FormatInt(n, 10))
}

// G16b: the cost model has the right shape. A linear chain is linear
// (200 references expand to 400 nodes and compile); a doubling chain is
// exponential (11 levels, 4094 nodes, compile; 14 levels, 32766, are
// refused); and the bound is exclusive: a schema whose expansion is
// exactly the bound compiles, six nodes over it is refused.
func TestDetectorAdversaryG16bSchemaWithinTheBoundCompiles(t *testing.T) {
	cases := []struct {
		name     string
		raw      json.RawMessage
		nodes    int64
		compiles bool
	}{
		{"a linear chain of 200 references", g16Linear(200), 400, true},
		{"a doubling chain of 11 levels", g16Doubling(11), 1<<12 - 2, true},
		{"a doubling chain of 14 levels", g16Doubling(14), 1<<15 - 2, false},
		{"exactly at the bound", g16AtTheBound(""), int64(SchemaExpansionBound), true},
		{"six nodes over the bound", g16AtTheBound(`{"$ref":"#/$defs/d8"}`), int64(SchemaExpansionBound + 6), false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			n, err := schemaExpansion(c.raw)
			if err != nil || n != c.nodes {
				t.Fatalf("expands to %d (%v), want %d", n, err, c.nodes)
			}
			err = compileDetectorSchema(c.raw)
			if c.compiles && err != nil {
				t.Fatalf("within the bound, must compile: %v", err)
			}
			if !c.compiles && (err == nil || !strings.Contains(err.Error(), strconv.Itoa(SchemaExpansionBound))) {
				t.Fatalf("over the bound, must be refused naming it: %v", err)
			}
		})
	}
}

// G16c: a plugin-supplied value is never echoed unbounded. A describe
// whose detector id is 4 MiB is refused with a detail under 200 bytes,
// and so is every other echoed describe value (the audit rows, the log
// and lastErr stay short with it). Before the fix the id rode whole into
// the detail, and from there into three audit rows per arc.
func TestDetectorAdversaryG16cHugeValuesAreNotEchoed(t *testing.T) {
	m := detectorTestManifest(t)
	_, err := validateDetectorDescribe(m, describeJSON(t, func(det, typ map[string]any) { det["id"] = strings.Repeat("i", 4<<20) }), "")
	pe := protocolErr(t, err)
	if len(pe.Detail) >= 200 {
		t.Fatalf("a 4 MiB detector id produced a %d-byte refusal detail", len(pe.Detail))
	}
	big := strings.Repeat("j", 100<<10)
	for field, put := range map[string]func(det, typ map[string]any){
		"role":       func(det, typ map[string]any) { typ["role"] = big },
		"confidence": func(det, typ map[string]any) { typ["confidence"] = big },
		"strictness": func(det, typ map[string]any) { typ["strictness"] = big },
		"generation": func(det, typ map[string]any) { det["generation"] = big },
		"needs":      func(det, typ map[string]any) { det["needs"] = []any{big} },
		"type name":  func(det, typ map[string]any) { typ["name"] = "plugin:" + big },
	} {
		t.Run(field, func(t *testing.T) {
			_, err := validateDetectorDescribe(m, describeJSON(t, put), "")
			pe := protocolErr(t, err)
			if len(pe.Detail) >= 400 {
				t.Fatalf("a 100 KiB %s produced a %d-byte refusal detail", field, len(pe.Detail))
			}
		})
	}
	// Through the wire: three refusals, three audit rows, the log and
	// lastErr, none carrying the id.
	sink, log, startErr := g15ArcEnv(t, "describe-garbage", map[string]string{"TESTPLUGIN_DETECTOR_GARBAGE": "id-huge"})
	pe2 := protocolErr(t, startErr)
	if len(pe2.Detail) >= 200 || len(pe2.Error()) > 16<<10 {
		t.Fatalf("the wire refusal: detail %d bytes, error %d bytes", len(pe2.Detail), len(pe2.Error()))
	}
	run := strings.Repeat("i", 200)
	for _, e := range sink.events() {
		if e.Action == AuditDetectorDescribeRejected && (len(e.Detail) >= 200 || strings.Contains(e.Detail, run)) {
			t.Fatalf("an audit row carries the id (%d bytes)", len(e.Detail))
		}
	}
	if strings.Contains(log, run) {
		t.Fatal("the host log echoed the id")
	}
	for _, line := range strings.Split(log, "\n") {
		if len(line) > 16<<10 {
			t.Fatalf("a %d-byte log line: the refusal was echoed whole", len(line))
		}
	}
}

// G16d: a refines value carrying a right-to-left override appears
// nowhere: the refusal names the field and echoes none of its value.
// Before the fix the raw JSON rode into the detail unquoted, override
// included.
func TestDetectorAdversaryG16dRefinesValueIsNotEchoed(t *testing.T) {
	const bidi = "\u202E"
	long := strings.Repeat("r", 300)
	// Unit: the RAW character inside the JSON text (a plugin may write it
	// unescaped), not the escape encoding/json would produce.
	raw := json.RawMessage(`{"detectors":[{"id":"failing-file","name":"F","description":"","generation":"1","needs":[],"types":[{"name":"plugin:failing-file","role":"primary","confidence":"high","strictness":"window","warning":"","refines":["top` + bidi + long + `"]}],"configSchema":null}]}`)
	_, err := validateDetectorDescribe(detectorTestManifest(t), raw, "")
	pe := protocolErr(t, err)
	for _, txt := range []string{pe.Detail, pe.Error()} {
		if strings.Contains(txt, bidi) || strings.Contains(txt, long) {
			t.Fatalf("the refines value was echoed: %q", txt)
		}
		if !strings.Contains(txt, "refines") {
			t.Fatalf("the refusal must name the field: %q", txt)
		}
	}
	// Through the wire: the double sends the raw character.
	sink, log, startErr := g15ArcEnv(t, "describe-garbage", map[string]string{"TESTPLUGIN_DETECTOR_GARBAGE": "refines"})
	g15Refused(t, startErr, sink, log, "cannot claim refinement edges", ".refines", bidi, long, `\u202e`)
}

// G16e: ADDING a plugin can move ownership (design 2.2's ruling). When
// a.x loads beside b.y it takes the type at that load, and the audit
// row says so in its own words: it must not claim b.y stopped declaring
// the type (that is the removal text, pinned by the removal oracle).
func TestDetectorAdversaryG16eOwnerChangedByAdditionSaysSo(t *testing.T) {
	root := t.TempDir()
	env := detectorEnv("ok", map[string]string{"TESTPLUGIN_DETECTOR_TYPE": "dup"})
	writePlugin(t, root, "by", fmt.Sprintf(dupManifestTmpl, "acme.b.y", "BY"), testPluginBin, "testplugin")
	h1 := NewHost(Options{Enabled: true, Dir: root, Plugins: map[string]PluginOptions{"acme.b.y": {Env: env}}}, nil, nil)
	if err := h1.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if reg, _, _ := h1.DetectorSnapshot().Type("plugin:dup"); reg.PluginID != "acme.b.y" {
		t.Fatalf("owner before the addition = %s, want acme.b.y", reg.PluginID)
	}
	writePlugin(t, root, "ax", fmt.Sprintf(dupManifestTmpl, "acme.a.x", "AX"), testPluginBin, "testplugin")
	sink := &auditSink{}
	h2 := NewHost(Options{Enabled: true, Dir: root, Plugins: map[string]PluginOptions{"acme.a.x": {Env: env}, "acme.b.y": {Env: env}}}, nil, sink.record)
	t.Cleanup(func() { h2.Stop(context.Background()) })
	h2.InheritDetectorOwners(h1)
	if err := h2.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := h2.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	snap := h2.DetectorSnapshot()
	reg, typ := snap.Detectors[0], snap.Detectors[0].Types[0]
	if reg.PluginID != "acme.a.x" || !typ.Owner {
		t.Fatalf("owner after the addition = %s, want acme.a.x", reg.PluginID)
	}
	// b.y still declares the type and reads conflict.
	if snap.Detectors[1].PluginID != "acme.b.y" {
		t.Fatalf("snapshot order: %+v", snap.Detectors)
	}
	if lt := snap.Detectors[1].Types[0]; lt.Owner || lt.State != DetectorStateConflict {
		t.Fatalf("the former owner must read conflict while it still declares the type: %+v", lt)
	}
	rows := 0
	for _, e := range sink.events() {
		if e.Action != AuditDetectorOwnerChanged {
			continue
		}
		rows++
		if e.PluginID != "acme.a.x" || e.From != "acme.b.y" {
			t.Fatalf("the row names the new owner and the former one: %+v", e)
		}
		if strings.Contains(e.Detail, "no longer declares") {
			t.Fatalf("the addition text must not claim the former owner stopped declaring the type: %+v", e)
		}
		for _, want := range []string{"newly loaded", "still declares", "plugin:dup"} {
			if !strings.Contains(e.Detail, want) {
				t.Fatalf("the addition text must say %q: %+v", want, e)
			}
		}
	}
	if rows != 1 {
		t.Fatalf("owner_changed rows = %d, want 1", rows)
	}
}

// g16Recorder gives a host a request recorder and answers its path.
func g16Recorder(t *testing.T) (map[string]string, string) {
	t.Helper()
	log := filepath.Join(t.TempDir(), "requests.log")
	return map[string]string{"TESTPLUGIN_DETECT_REQUEST_LOG": log}, log
}

// g16Recorded counts the recorder's lines (0 before the first request).
func g16Recorded(t *testing.T, log string) int {
	t.Helper()
	if _, err := os.Stat(log); err != nil {
		if os.IsNotExist(err) {
			return 0
		}
		t.Fatal(err)
	}
	return len(strings.Split(strings.TrimSpace(string(mustReadFixture(t, log))), "\n"))
}

// G16f: Detect refuses a process that is not Running. The reviewer's
// case: a handle obtained while running, held by the bridge, and called
// while a NEW process is still Starting, before it has its credential.
// Before the fix the describe was stored before the spawn succeeded, so
// the call went through to a Starting process.
func TestDetectorAdversaryG16fDetectRefusesAProcessThatIsNotRunning(t *testing.T) {
	// The exact law, white-box: the state is the precondition, whatever
	// the describe says. A running plugin is marked Starting for one
	// call, and the held handle must refuse without touching the wire.
	env, log := g16Recorder(t)
	h := startDetectorHost(t, "ok", env, nil, nil, false)
	prov := onlyProvider(t, h)
	p := h.find(detPluginID)
	p.mu.Lock()
	saved := p.state
	p.state = StateStarting
	p.mu.Unlock()
	_, err := prov.Detect(context.Background(), "failing-file", nil, twoInputs)
	p.mu.Lock()
	p.state = saved
	p.mu.Unlock()
	if !errors.Is(err, ErrDetectorUnavailable) {
		t.Fatalf("a call on a Starting process: want ErrDetectorUnavailable, got %T %v", err, err)
	}
	if n := g16Recorded(t, log); n != 0 {
		t.Fatalf("a refused call wrote %d request(s) to the process", n)
	}
	// The same handle serves once running again.
	wantKeys(t, detect(t, prov, twoInputs), twoKeys...)

	// Through the wire: the plugin crashes, and its respawn is held inside
	// its handshake for as long as the probe needs: the double answers no
	// initialize while a gate file is missing, and the gate was closed
	// BEFORE the crash, so the window cannot close under the probe. (A
	// timed window — 800 ms, once — let a loaded box finish the handshake
	// before the probe landed.) The held handle is refused and nothing
	// reaches the process.
	gate := filepath.Join(t.TempDir(), "gate")
	env2, log2 := g16Recorder(t)
	env2["TESTPLUGIN_START_GATE_FILE"] = gate
	if err := os.WriteFile(gate, nil, 0o600); err != nil { // open: the first spawn starts at once
		t.Fatal(err)
	}
	h2 := startDetectorHost(t, "crash", env2, nil, nil, false)
	prov2 := onlyProvider(t, h2)
	if err := os.Remove(gate); err != nil { // closed: every later spawn waits
		t.Fatal(err)
	}
	if _, err := prov2.Detect(context.Background(), "failing-file", nil, twoInputs); !errors.Is(err, ErrPluginDead) {
		t.Fatalf("the crash: want ErrPluginDead, got %v", err)
	}
	// The probe must land on a process that EXISTS: Starting is set before
	// the spawn, and until the new process is attached Detect answers
	// ErrPluginDead (no process at all — lawful, and the before-run's
	// failure at 8/40 under load: the probe landed in that fork/exec gap).
	// The refusal this row is about is W-4's state check on an attached,
	// still-handshaking process, so wait for the attach; the gate holds
	// that window open until the probe is done.
	waitUntil(t, 5*time.Second, func() bool {
		return detState(h2) == StateStarting && h2.find(detPluginID).getProc() != nil
	}, "the respawn's process to be attached and still handshaking")
	_, err = prov2.Detect(context.Background(), "failing-file", nil, twoInputs)
	if !errors.Is(err, ErrDetectorUnavailable) {
		t.Fatalf("a call on a respawning process: want ErrDetectorUnavailable, got %T %v", err, err)
	}
	if n := g16Recorded(t, log2); n != 1 {
		t.Fatalf("only the crashing call may reach the process; %d requests were written", n)
	}
	if err := os.WriteFile(gate, nil, 0o600); err != nil { // open: the handshake completes
		t.Fatal(err)
	}
	waitRunning(t, h2)
	if detState(h2) != StateRunning {
		t.Fatalf("the refused call must not have reached the process (state %s)", detState(h2))
	}
}

// G16g: OnDetectorDescribe fires only for a spawn that SUCCEEDS. A
// spawn that fails at the credential step never fires it: the double
// answers the describe lawfully but has closed its stdin FIRST, so the
// host's config.deliver write meets a closed pipe whatever the
// scheduling, and it stays alive until the host's fail path kills it.
// Before the fix it fired inside the describe step. (The knob this one
// replaces closed stdin AFTER its answer and exited at once: the host's
// write could land first — the spawn then succeeded and the hook fired —
// and the exit could beat the host's reading of the answer, which turned
// the valid describe into a refusal row. A saturated battery saw the
// first; the stress rig that reproduced it saw both.)
func TestDetectorAdversaryG16gOnDescribeNeverFiresForAFailedSpawn(t *testing.T) {
	var fired atomic.Int64
	sink := &auditSink{}
	h := detectorHost(t, "ok", map[string]string{"TESTPLUGIN_FAIL_AT_CREDENTIAL_STEP": "1"}, func(o *Options) {
		o.Backoff = 50 * time.Millisecond
		o.Credential = func(string) (string, map[string]string) {
			return "smtp", map[string]string{"host": "mail.example.test"}
		}
		o.OnDetectorDescribe = func(DetectorDescribeEvent) { fired.Add(1) }
	}, nil, sink)
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	err := h.Start(context.Background())
	if err == nil || !strings.Contains(err.Error(), NotifConfigDeliver) {
		t.Fatalf("the spawn must fail at the credential step: %v", err)
	}
	// ...at that step alone: the failure is not a describe refusal.
	var dse *DetectorDescribeError
	if errors.As(err, &dse) {
		t.Fatalf("the describe was valid; the spawn must fail after it, not at it: %v", err)
	}
	if n := fired.Load(); n != 0 {
		t.Fatalf("OnDetectorDescribe fired %d time(s) for spawns that failed at the credential step", n)
	}
	if n := countActions(sink, AuditDetectorDescribeRejected); n != 0 {
		t.Fatalf("the describe was valid; %d describe refusals were recorded", n)
	}
	// Every attempt failed the same way — three credential failures, then
	// the breaker — and not one spawn reached running (no started row),
	// so the hook had three spawns to stay silent on.
	if n := countActions(sink, AuditCircuitOpened); n != 1 {
		t.Fatalf("circuit-opened rows = %d, want 1 (three failed spawns): %v", n, sink.actions())
	}
	if n := countActions(sink, AuditStarted); n != 0 {
		t.Fatalf("started rows = %d, want 0 (no spawn reaches running): %v", n, sink.actions())
	}
}

// G16h: design 2.2's grown text law. The name, the description and the
// warning also refuse the line and paragraph separators and every
// zero-width character, one row per class.
func TestDetectorAdversaryG16hSeparatorsAndZeroWidthRefused(t *testing.T) {
	m := detectorTestManifest(t)
	classes := []struct {
		name  string
		runes []rune
	}{
		{"line and paragraph separators", []rune{'\u2028', '\u2029'}},
		{"zero-width characters", []rune{'\u200B', '\u200C', '\u200D'}},
		{"U+2060 to U+2064", []rune{'\u2060', '\u2061', '\u2062', '\u2063', '\u2064'}},
		{"the byte order mark", []rune{'\uFEFF'}},
	}
	for _, class := range classes {
		t.Run(class.name, func(t *testing.T) {
			for _, field := range []string{"name", "description", "warning"} {
				for _, r := range class.runes {
					text := "a" + string(r) + "b"
					_, err := validateDetectorDescribe(m, describeJSON(t, func(det, typ map[string]any) {
						if field == "warning" {
							typ["warning"] = text
						} else {
							det[field] = text
						}
					}), "")
					if err == nil {
						t.Fatalf("%s with %U was accepted", field, r)
					}
					if pe := protocolErr(t, err); !strings.Contains(pe.Error(), field) {
						t.Fatalf("the refusal must name the field %q: %v", field, pe)
					}
				}
			}
		})
	}
	// Through the wire, one variant per class.
	for variant, want := range map[string][2]string{
		"name-line-separator":   {"U+2028", "name"},
		"name-zero-width-space": {"U+200B", "name"},
		"warning-word-joiner":   {"U+2060", "warning"},
		"name-bom":              {"U+FEFF", "name"},
	} {
		t.Run("wire: "+variant, func(t *testing.T) {
			sink, log, startErr := g15ArcEnv(t, "describe-garbage", map[string]string{"TESTPLUGIN_DETECTOR_GARBAGE": variant})
			g15Refused(t, startErr, sink, log, want[0], want[1])
		})
	}
}

// G16i (W-6): the host exposes the schema ITS compile produced, so the
// save-time path validates against it without compiling the text again.
// A described detector answers a 2020-12 schema that accepts a lawful
// config and refuses an unlawful one; an undescribed type, an unknown
// plugin and a refused describe answer none. The value is safe for
// concurrent use and stays valid after the snapshot that produced it.
func TestDetectorAdversaryG16iCompiledSchemaIsExposed(t *testing.T) {
	const schema = `{"type":"object","properties":{"min":{"type":"integer","minimum":2}},"additionalProperties":false}`
	h := startDetectorHost(t, "ok", map[string]string{"TESTPLUGIN_DETECTOR_SCHEMA": schema}, nil, nil, false)
	sch, ok := h.DetectorCompiledSchema(detPluginID, "failing-file")
	if !ok || sch == nil {
		t.Fatal("a described detector must expose its compiled schema")
	}
	if sch.DraftVersion != 2020 {
		t.Fatalf("the exposed schema speaks dialect %d, want 2020", sch.DraftVersion)
	}
	instance := func(v string) any {
		t.Helper()
		inst, err := jsonschema.UnmarshalJSON(strings.NewReader(v))
		if err != nil {
			t.Fatal(err)
		}
		return inst
	}
	if err := sch.Validate(instance(`{"min":3}`)); err != nil {
		t.Fatalf("a lawful config must validate: %v", err)
	}
	for _, unlawful := range []string{`{"min":1}`, `{"min":3,"extra":true}`, `{"min":"three"}`} {
		if err := sch.Validate(instance(unlawful)); err == nil {
			t.Fatalf("an unlawful config must be refused: %s", unlawful)
		}
	}
	// Concurrent use is safe (the race detector is on in this suite).
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 50; i++ {
				_ = sch.Validate(instance(`{"min":3}`))
				_ = sch.Validate(instance(`{"min":1}`))
			}
		}()
	}
	wg.Wait()
	// Undescribed, unknown, refused: none.
	if _, ok := h.DetectorCompiledSchema(detPluginID, "other"); ok {
		t.Fatal("an undescribed detector id must answer no schema")
	}
	if _, ok := h.DetectorCompiledSchema("acme.nope", "failing-file"); ok {
		t.Fatal("an unknown plugin must answer no schema")
	}
	h2 := detectorHost(t, "describe-garbage", map[string]string{"TESTPLUGIN_DETECTOR_GARBAGE": "refines"}, func(o *Options) { o.Backoff = 50 * time.Millisecond }, nil, nil)
	if err := h2.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := h2.Start(context.Background()); err == nil {
		t.Fatal("the refused describe must not start")
	}
	if _, ok := h2.DetectorCompiledSchema(detPluginID, "failing-file"); ok {
		t.Fatal("a refused describe must answer no schema")
	}
	// A described detector without a schema: described, and no schema.
	h3 := startDetectorHost(t, "ok", nil, nil, nil, false)
	if sch3, ok := h3.DetectorCompiledSchema(detPluginID, "failing-file"); !ok || sch3 != nil {
		t.Fatalf("a detector declaring no schema is described with none: ok=%v sch=%v", ok, sch3)
	}
	// The value outlives the snapshot that produced it.
	h.Stop(context.Background())
	if err := sch.Validate(instance(`{"min":3}`)); err != nil {
		t.Fatalf("the exposed schema must stay valid: %v", err)
	}
}

// The detect answer is decoded STRICTLY (the review's note ii):
// encoding/json keeps the LAST of duplicate keys and matches field names
// case-insensitively ("Results" answers for "results"), two accidents an
// answer must not be read by. Unknown fields stay tolerated, as the wire
// always has.
func TestDetectorDetectAnswerIsDecodedStrictly(t *testing.T) {
	owns := func(string) bool { return true }
	for name, raw := range map[string]string{
		"duplicate generation": `{"generation":"2","generation":"1","results":[]}`,
		"duplicate i":          `{"generation":"1","results":[{"i":1,"i":0,"facts":[]}]}`,
		"case-variant results": `{"generation":"1","Results":[{"i":0,"facts":[]}]}`,
		"case-variant i":       `{"generation":"1","results":[{"I":0,"facts":[]}]}`,
	} {
		t.Run(name, func(t *testing.T) {
			out, err := parseDetectAnswer("p", "d", json.RawMessage(raw), 1, "1", owns)
			if err == nil || !strings.Contains(err.Error(), "structural") || len(out.Results) != 0 {
				t.Fatalf("must be refused as structural garbage, got %+v %v", out, err)
			}
		})
	}
	// A case-variant KEY is an unknown field: the fact has no key, so it
	// drops (content garbage), and with nothing valid left the batch is
	// G10's error. What must never happen is "k" being read as the key.
	t.Run("case-variant key", func(t *testing.T) {
		out, err := parseDetectAnswer("p", "d", json.RawMessage(`{"generation":"1","results":[{"i":0,"facts":[{"type":"t","Key":"k"}]}]}`), 1, "1", owns)
		if err == nil || len(out.Results) != 0 || out.Dropped != 1 {
			t.Fatalf("the fact must drop and the batch be refused, got %+v %v", out, err)
		}
	})
	t.Run("unknown fields stay tolerated", func(t *testing.T) {
		raw := `{"generation":"1","future":{"x":1},"results":[{"i":0,"facts":[{"type":"t","key":"k","extra":true}],"note":"n"}]}`
		out, err := parseDetectAnswer("p", "d", json.RawMessage(raw), 1, "1", owns)
		if err != nil || len(out.Results) != 1 || len(out.Results[0].Facts) != 1 || out.Results[0].Facts[0].Key != "k" {
			t.Fatalf("unknown fields are ignored, the known ones read: %+v %v", out, err)
		}
	})
}

// g16jChain is the review of record's dynamic shape: under $defs, w<i>
// is {"$dynamicAnchor":"a<i>","$ref":"b<i>"}; b<i> is its own resource
// ($id b<i>) holding a cheap local $dynamicAnchor a<i+1> and allOf of
// two {"$dynamicRef":"#a<i+1>"}. Statically every $dynamicRef lands on
// the cheap local anchor; dynamically the validator sends it to the
// outermost resource in scope that defines the name, the root's
// w<i+1>, into the next level. The root references w0.
func g16jChain(levels int) json.RawMessage {
	var b strings.Builder
	b.WriteString(`{"$ref":"#/$defs/w0","$defs":{`)
	for i := 0; i < levels; i++ {
		if i > 0 {
			b.WriteString(",")
		}
		fmt.Fprintf(&b, `"w%d":{"$dynamicAnchor":"a%d","$ref":"b%d"},"b%d":{"$id":"b%d","$dynamicAnchor":"a%d","allOf":[{"$dynamicRef":"#a%d"},{"$dynamicRef":"#a%d"}]}`,
			i, i, i, i, i, i+1, i+1, i+1)
	}
	b.WriteString(`}}`)
	return json.RawMessage(b.String())
}

// G16j (W-7): the expansion bound is not escaped through $dynamicRef.
// The validator resolves it at validation time (to the outermost
// $dynamicAnchor of that name in scope), so a chain where every static
// reference lands on a cheap local anchor while the dynamic one lands
// on the next level computes a tiny expansion and still validates the
// empty config for seconds (the review's probe: 18 levels, expansion 7,
// 1.67 s; on this code, expansion 5, past 4 s). The ruling: $dynamicRef
// and $recursiveRef are refused outright in keyword position, by name,
// whatever the computed expansion; a 3-level chain is refused alike.
func TestDetectorAdversaryG16jDynamicReferencesAreRefused(t *testing.T) {
	for _, levels := range []int{18, 3} {
		t.Run(fmt.Sprintf("%d levels", levels), func(t *testing.T) {
			raw := g16jChain(levels)
			if n, err := schemaExpansion(raw); err != nil || n > SchemaExpansionBound {
				t.Fatalf("the chain's STATIC expansion is %d (%v): the bound alone cannot catch it", n, err)
			}
			err := compileDetectorSchema(raw)
			if err == nil {
				t.Fatalf("a %d-level dynamic chain compiled; validating a config against it is exponential", levels)
			}
			if !strings.Contains(err.Error(), "$dynamicRef") || !strings.Contains(err.Error(), "/$defs/b0/allOf/0") {
				t.Fatalf("the refusal must name the keyword and its position: %v", err)
			}
		})
	}
	for name, raw := range map[string]string{
		"a lone dynamic reference": `{"$dynamicAnchor":"meta","$defs":{"x":{"$dynamicRef":"#meta"}}}`,
		"a recursive reference":    `{"$recursiveAnchor":true,"$defs":{"x":{"$recursiveRef":"#"}}}`,
	} {
		t.Run(name, func(t *testing.T) {
			err := compileDetectorSchema(json.RawMessage(raw))
			if err == nil || !strings.Contains(err.Error(), "$dynamicRef") && !strings.Contains(err.Error(), "$recursiveRef") {
				t.Fatalf("refused by name, in our words: %v", err)
			}
		})
	}
	// Not the keyword: a property NAMED $dynamicRef, or the spelling
	// inside enum or const data, is not refused (the walk's discipline).
	for name, raw := range map[string]string{
		"a property named $dynamicRef":    `{"properties":{"$dynamicRef":{"type":"string"}}}`,
		"$dynamicRef inside enum data":    `{"enum":[{"$dynamicRef":"#a"}]}`,
		"$recursiveRef inside const data": `{"const":{"$recursiveRef":"#"}}`,
	} {
		t.Run(name, func(t *testing.T) {
			if err := compileDetectorSchema(json.RawMessage(raw)); err != nil {
				t.Fatalf("data is not the keyword: %v", err)
			}
		})
	}
	// Through the wire: the double describes an 18-level chain, the plugin
	// follows the arc, and the audit rows name the keyword and its place.
	sink, log, startErr := g15ArcEnv(t, "ok", map[string]string{"TESTPLUGIN_DETECTOR_SCHEMA": string(g16jChain(18))})
	g15Refused(t, startErr, sink, log, "$dynamicRef", "/$defs/b0/allOf/0")
}

// G16k: a reference into a NON-schema position, a keyword's container or
// a data value, is refused conservatively: the validator would compile
// such a schema, and the cost model cannot bound it. The refusal names
// the reference and the position it points at.
func TestDetectorAdversaryG16kReferenceIntoANonSchemaPositionIsRefused(t *testing.T) {
	for name, c := range map[string]struct{ raw, ref, position string }{
		"a data value":        {`{"default":{"type":"string"},"$ref":"#/default"}`, "#/default", "/default"},
		"a keyword container": {`{"$defs":{"a":{}},"$ref":"#/$defs"}`, "#/$defs", "/$defs"},
	} {
		t.Run(name, func(t *testing.T) {
			err := compileDetectorSchema(json.RawMessage(c.raw))
			if err == nil {
				t.Fatalf("a reference into %s compiled", c.position)
			}
			// The position is rendered quoted: a pointer's tokens are plugin text.
			for _, want := range []string{c.ref, "the position " + strconv.Quote(c.position), "not a subschema"} {
				if !strings.Contains(err.Error(), want) {
					t.Fatalf("the refusal must say %q: %v", want, err)
				}
			}
		})
	}
}
