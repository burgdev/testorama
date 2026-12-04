package plugin

// rules_test.go — THE ORACLE FIRST (openspec add-plugin-supplied-rules,
// task 1, zone P): the host-side rows of the detector.rules wire (design
// R-R2) and the two seams the later zones consume (the hook
// Options.OnDetectorRules with the spawn's epoch; Host.IsPluginRunning).
// Every row drives the REAL testplugin process through the REAL host.
//
// The guards' table (design 3) names one oracle for this package,
// TestRulesRefuseTargetField (guard 2: no target on the wire); the rows
// beside it pin R-R2's own law — asked once per spawn after initialized
// and after the detector describe, below 1.3.0 never asked, structural
// versus content, the empty list, the bounded hang that counts nothing —
// and the deprecation's removal lives in compat_test.go.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/model"
)

// --- fixtures -------------------------------------------------------------------

const rulesPluginID = "testorama.rules"

// rulesManifest declares the rules capability alone (there is no rules:
// manifest key: the rules are the plugin's runtime content) beside one
// capability the plugin keeps serving through a refused answer.
const rulesManifest = `
id: testorama.rules
name: Rules testplugin
version: 1.0.0
api: ">=1.3.0 <2.0.0"
entrypoint: ./testplugin
capabilities: [provider:triage.rules, hook:results.transform]
`

// rulesAndDetectorManifest declares both triage capabilities: the rules
// call must follow the detector describe, once per spawn. The range
// includes 1.2.0 (the detector gate's law) and 1.3.0 (the rules gate's).
const rulesAndDetectorManifest = `
id: testorama.rules
name: Rules and detector testplugin
version: 1.0.0
api: ">=1.2.0 <2.0.0"
entrypoint: ./testplugin
capabilities: [provider:triage.detector, provider:triage.rules]
detectors:
  - id: failing-file
    types:
      - {name: plugin:failing-file, role: primary}
`

// rulesEnv is the plugin environment of one rules double: TESTPLUGIN_RULES
// plus any knob (TESTPLUGIN_API is a knob here, never a default: the
// double answers the host's current version unless a test pins it).
func rulesEnv(mode string, extra map[string]string) map[string]string {
	e := map[string]string{"TESTPLUGIN_RULES": mode}
	for k, v := range extra {
		e[k] = v
	}
	return e
}

// rulesHostIn builds (cleanup registered) an UNSTARTED host over one
// rules-capable testplugin: the manifest body, the double's TESTPLUGIN_RULES
// mode and knobs, an Options mutation (the hook, the budgets), a logger
// (the rate-limited content line, the below-1.3.0 warning) and an audit
// sink (the plugin.rules_rejected rows).
func rulesHostIn(t *testing.T, manifest, mode string, extra map[string]string, mutate func(*Options), logger *slog.Logger, sink *auditSink) *Host {
	t.Helper()
	root := t.TempDir()
	writePlugin(t, root, "rules", manifest, testPluginBin, "testplugin")
	opts := Options{Enabled: true, Dir: root, Plugins: map[string]PluginOptions{
		rulesPluginID: {Env: rulesEnv(mode, extra)},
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

// startRulesHost is rulesHostIn + Load + Start; a start refusal is fatal:
// a refused rules answer NEVER fails a spawn (the law under test).
func startRulesHost(t *testing.T, manifest, mode string, extra map[string]string, mutate func(*Options), logger *slog.Logger, sink *auditSink) *Host {
	t.Helper()
	h := rulesHostIn(t, manifest, mode, extra, mutate, logger, sink)
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := h.Start(context.Background()); err != nil {
		t.Fatalf("Start: a rules plugin must reach running whatever it answered; %v", err)
	}
	return h
}

// rulesLog builds the double's registration-time request log path.
func rulesLog(t *testing.T) string {
	t.Helper()
	return filepath.Join(t.TempDir(), "registration.log")
}

// loggedMethods reads the double's registration-time request log.
func loggedMethods(t *testing.T, path string) []string {
	t.Helper()
	//nolint:gosec // the double's request log is a fixture path this test created under t.TempDir() (the test only reads it back)
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		t.Fatal(err)
	}
	var out []string
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		if line != "" {
			out = append(out, line)
		}
	}
	return out
}

// rulesRecorder collects the hook's events under a lock.
type rulesRecorder struct {
	mu     sync.Mutex
	events []DetectorRulesEvent
}

func (r *rulesRecorder) hook(e DetectorRulesEvent) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.events = append(r.events, e)
}

func (r *rulesRecorder) snapshot() []DetectorRulesEvent {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]DetectorRulesEvent(nil), r.events...)
}

// storedRules reads the plugin state's stored set under its lock.
func storedRules(p *pluginState) []RuleProposal {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.rules
}

// rejectedRows answers the sink's plugin.rules_rejected rows.
func rejectedRows(sink *auditSink) []AuditEvent {
	var out []AuditEvent
	for _, e := range sink.events() {
		if e.Action == AuditRulesRejected {
			out = append(out, e)
		}
	}
	return out
}

// waitEvent waits for the hook's FIRST event: it fires on the supervise
// goroutine AFTER the Running transition, so "running" — what Start waits
// for — does not imply "fired" (the detector oracle's own law); the oracle
// waits for the event itself, never on an ordering a loaded box inverts.
func waitEvent(t *testing.T, rec *rulesRecorder) {
	t.Helper()
	waitUntil(t, 5*time.Second, func() bool { return len(rec.snapshot()) >= 1 }, "the spawn's rules event")
}

func ruleKeys(ev DetectorRulesEvent) string {
	keys := make([]string, 0, len(ev.Rules))
	for _, r := range ev.Rules {
		keys = append(keys, r.Key)
	}
	return strings.Join(keys, ",")
}

// --- the registry and the manifest path --------------------------------------------

// The capability is in the registry at plugin API 1.3.0 with its one
// method; the protocol document carries its row; the generated artifacts
// carry it; the host's current version is 1.3.0. RED before the change
// on the first assertion that names the capability: unknown before,
// accepted after. An unknown capability stays refused; the grammar
// splits the name into role, resource and qualifier.
func TestRulesCapabilityInProtocolReference(t *testing.T) {
	if PluginAPI != "1.3.0" {
		t.Fatalf("PluginAPI = %q, want 1.3.0", PluginAPI)
	}
	if PluginAPIRange != ">=1.0.0 <2.0.0" {
		t.Fatalf("the host range changed: %q", PluginAPIRange)
	}
	if CapTriageRules != "provider:triage.rules" {
		t.Fatalf("capability spelling %q", CapTriageRules)
	}
	// Accepted after (unknown before): the registry knows the name.
	got, err := ValidateCapabilityString(CapTriageRules)
	if err != nil || got != CapTriageRules {
		t.Fatalf("ValidateCapabilityString(%q) = (%q, %v), want (%q, nil)", CapTriageRules, got, err, CapTriageRules)
	}
	// An unknown capability is refused, grammar-shaped or not, naming
	// the registry; the registry's list names the new capability.
	for _, bad := range []string{"provider:triage.bogus", "provider:rules", "triage.rules"} {
		if _, err := ValidateCapabilityString(bad); err == nil {
			t.Fatalf("%q must be refused", bad)
		} else if bad == "provider:triage.bogus" && (!strings.Contains(err.Error(), "registry") || !strings.Contains(err.Error(), CapTriageRules)) {
			t.Fatalf("the refusal names the registry and its members: %v", err)
		}
	}
	// The grammar's three parts.
	role, resource, qualifier, gerr := parseCapabilityGrammar(CapTriageRules)
	if gerr != nil || role != RoleProvider || resource != "triage" || qualifier != "rules" {
		t.Fatalf("parseCapabilityGrammar(%q) = (%q, %q, %q, %v)", CapTriageRules, role, resource, qualifier, gerr)
	}
	if !knownResource("triage") {
		t.Fatal("the triage resource is missing from the resource registry")
	}
	// The registry entry: role, resource, qualifier, since, methods.
	var spec CapabilitySpec
	var found bool
	for _, c := range Capabilities() {
		if c.Grammar() == CapTriageRules {
			spec, found = c, true
		}
	}
	if !found {
		t.Fatal("provider:triage.rules is missing from the capability registry")
	}
	if spec.Since != "1.3.0" || spec.Role != RoleProvider || spec.Resource != "triage" || spec.Qualifier != "rules" {
		t.Fatalf("capability spec wrong: %+v", spec)
	}
	if strings.Join(spec.Methods, ",") != MethodDetectorRules || MethodDetectorRules != "detector.rules" {
		t.Fatalf("the capability gates exactly detector.rules: %v (%q)", spec.Methods, MethodDetectorRules)
	}
	if spec.Description == "" {
		t.Fatal("the capability carries its sentence")
	}
	// The protocol document: the capability, the triage resource, the
	// method's row (its sentence, since, capability, kind and direction).
	doc := ProtocolDocument()
	var docCap, docRes bool
	for _, c := range doc.Capabilities {
		if c.Grammar() == CapTriageRules && c.Since == "1.3.0" && strings.Join(c.Methods, ",") == MethodDetectorRules {
			docCap = true
		}
	}
	for _, r := range doc.Resources {
		if r.Name == "triage" && strings.Contains(r.Description, "rules") {
			docRes = true
		}
	}
	if !docCap || !docRes {
		t.Fatalf("the document must carry the capability (cap %v) under a triage resource that names rules (resource %v)", docCap, docRes)
	}
	var row DocMethod
	for _, m := range doc.Methods {
		if m.Name == MethodDetectorRules {
			row = m
		}
	}
	if row.Name == "" || row.Since != "1.3.0" || row.Capability != CapTriageRules || row.Kind != "request" || row.Direction != "host→plugin" || row.Timeout != "call (default)" {
		t.Fatalf("method %q documented wrong: %+v", MethodDetectorRules, row)
	}
	if row.Params != "{}" || !strings.Contains(row.Result, `"rules"`) || !strings.Contains(row.Result, `"key"`) {
		t.Fatalf("the documented shape carries {} in and the rules list out: %+v", row)
	}
	// The removed method's row is gone; the document names no deprecated
	// method any more.
	for _, m := range doc.Methods {
		if m.Name == "importFormats.list" || m.Status == "deprecated" {
			t.Fatalf("a removed method has no row: %+v", m)
		}
	}
	// The env a plugin receives names the current API.
	if !strings.Contains(strings.Join(envForPlugin("x", "/d", nil), "\n"), "TESTORAMA_PLUGIN_API=1.3.0") {
		t.Fatal("the plugin environment does not carry the 1.3.0 API")
	}
	// The generated artifacts (regenerated through go generate, never by
	// hand) carry the method and the version.
	raw, err := os.ReadFile(filepath.Join("..", "..", "schemas", "plugin-protocol.v1.json"))
	if err != nil {
		t.Fatalf("generated schema missing: %v", err)
	}
	var committed DocDocument
	if err := json.Unmarshal(raw, &committed); err != nil {
		t.Fatalf("schemas/plugin-protocol.v1.json is not valid JSON: %v", err)
	}
	if committed.API != "1.3.0" {
		t.Fatalf("the generated schema's api is %q, want 1.3.0 (regenerate with go generate ./internal/plugin)", committed.API)
	}
	var jsonRow bool
	for _, m := range committed.Methods {
		if m.Name == MethodDetectorRules && m.Since == "1.3.0" && m.Capability == CapTriageRules {
			jsonRow = true
		}
	}
	if !jsonRow {
		t.Fatal("schemas/plugin-protocol.v1.json does not list detector.rules under provider:triage.rules since 1.3.0 (regenerate)")
	}
	md, err := os.ReadFile(filepath.Join("..", "..", "docs-site", "docs", "reference", "plugins.md"))
	if err != nil {
		t.Fatalf("generated reference missing: %v", err)
	}
	for _, want := range []string{"**1.3.0**", "`detector.rules`", "`provider:triage.rules`"} {
		if !strings.Contains(string(md), want) {
			t.Fatalf("docs-site/docs/reference/plugins.md lacks %s (regenerate)", want)
		}
	}
	if strings.Contains(string(md), "`importFormats.list`") {
		t.Fatal("docs-site/docs/reference/plugins.md still lists the removed method (regenerate)")
	}
}

// The capability validated in the manifest path: there is no rules:
// manifest key (a plugin declares the capability alone), and a range
// that cannot speak 1.3.0 cannot declare a 1.3.0 capability (the
// detectors: gate's precedent), the refusal naming the minor.
func TestManifestRulesCapabilityGate(t *testing.T) {
	base := `
id: testorama.rules
name: R
version: 1.0.0
api: %s
entrypoint: ./x
capabilities: [provider:triage.rules]
`
	for name, api := range map[string]string{"floor at 1.3.0": `">=1.3.0 <2.0.0"`, "wide": `">=1.0.0 <2.0.0"`} {
		m, err := LoadManifest(writeManifest(t, fmt.Sprintf(base, api)))
		if err != nil {
			t.Fatalf("%s: the capability declared alone must load (no manifest key): %v", name, err)
		}
		if !m.HasCapability(CapTriageRules) {
			t.Fatalf("%s: HasCapability(provider:triage.rules) = false", name)
		}
	}
	for name, api := range map[string]string{"stops below 1.3.0": `">=1.2.0 <1.3.0"`, "1.0.0 only": `"=1.0.0"`} {
		_, err := LoadManifest(writeManifest(t, fmt.Sprintf(base, api)))
		if err == nil || !strings.Contains(err.Error(), CapTriageRules) || !strings.Contains(err.Error(), "1.3.0") {
			t.Fatalf("%s: a range that cannot speak 1.3.0 must be refused naming the capability and the minor, got %v", name, err)
		}
	}
	// The registry check runs first: an unknown rules-shaped name is
	// refused like any other capability, naming the registry.
	_, err := LoadManifest(writeManifest(t, strings.Replace(fmt.Sprintf(base, `">=1.0.0 <2.0.0"`), CapTriageRules, "provider:triage.rule", 1)))
	if err == nil || !strings.Contains(err.Error(), "registry") {
		t.Fatalf("an unknown capability must be refused naming the registry, got %v", err)
	}
	// The plugin id law through the exported seam (REVIEW ROUND 1, FIX
	// 9a): one validator, shared by the manifest loader and the opt-in
	// PUT handler (task 4).
	for _, good := range []string{"testorama.hello", "a", "test-plugin", "a.b", "x.y.z", "plugin-1"} {
		if !ValidPluginID(good) || !idPattern.MatchString(good) {
			t.Fatalf("ValidPluginID(%q) = false, want true (the manifest's law)", good)
		}
	}
	for _, bad := range []string{"", "Testorama.Hello", "-a", "a..b", "a.b.", "a b", "a/b", ".a", "a_b", "a\n"} {
		if ValidPluginID(bad) || idPattern.MatchString(bad) {
			t.Fatalf("ValidPluginID(%q) = true, want false", bad)
		}
	}
	// The loader refuses through the same law.
	if _, err := LoadManifest(writeManifest(t, strings.Replace(goodManifest, "id: testorama.good", "id: Testorama.Good", 1))); err == nil || !strings.Contains(err.Error(), "id") {
		t.Fatalf("a malformed id must be refused at load naming the id: %v", err)
	}
}

// --- the wire: asked once per spawn, after initialized --------------------------------

// A rules plugin is asked once per spawn, after initialized and after the
// detector describe when it declares both; the hook fires once per spawn
// with the spawn's epoch; a respawn is asked again and its answer
// replaces the stored set, which belongs to the process that answered it.
func TestRulesAskedOncePerSpawnAfterInitialized(t *testing.T) {
	log := rulesLog(t)
	rec := &rulesRecorder{}
	sink := &auditSink{}
	h := rulesHostIn(t, rulesAndDetectorManifest, "ok:2", map[string]string{
		"TESTORAMA_TESTPLUGIN_DETECTOR_MODE": "crash",
		"TESTPLUGIN_RULES_REQUEST_LOG":       log,
	}, func(o *Options) {
		o.OnDetectorRules = rec.hook
		o.Backoff = 2 * time.Second // the restarting window must be readable
	}, nil, sink)
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if h.IsPluginRunning(rulesPluginID) {
		t.Fatal("not started: not running")
	}
	if err := h.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	// The hook fires on the supervise goroutine AFTER the state reached
	// running, so "running" does not imply "fired": the oracle waits for
	// the event itself.
	waitUntil(t, 5*time.Second, func() bool { return len(rec.snapshot()) >= 1 }, "the first spawn's rules event")
	ev := rec.snapshot()
	if len(ev) != 1 {
		t.Fatalf("one event per spawn: %d", len(ev))
	}
	first := ev[0]
	if first.PluginID != rulesPluginID || ruleKeys(first) != "rule-1,rule-2" {
		t.Fatalf("the event carries the plugin and its validated set: %+v", first)
	}
	if r := first.Rules[0]; r.Key != "rule-1" || r.MessageRe != "^timeout in step 1$" || r.TraceRe != "at step-1" {
		t.Fatalf("the validated rule carries the plugin's fields: %+v", r)
	}
	epoch := h.SpawnEpoch(rulesPluginID)
	if epoch <= 0 || first.Epoch != epoch {
		t.Fatalf("the event carries the spawn's epoch: event %d, SpawnEpoch %d", first.Epoch, epoch)
	}
	// On the wire, once, after initialized, after the describe.
	if got := strings.Join(loggedMethods(t, log), ","); got != "initialized,detector.describe,detector.rules" {
		t.Fatalf("registration-time methods = %s, want initialized, detector.describe, detector.rules (once, in that order)", got)
	}
	// The event's slice is the plugin's own copy: mutating it never
	// reaches the stored set.
	first.Rules[0].MessageRe = "mutated"
	if got := storedRules(h.find(rulesPluginID)); len(got) != 2 || got[0].MessageRe != "^timeout in step 1$" {
		t.Fatalf("the stored set is the host's own copy: %+v", got)
	}
	// A crash and its respawn: asked again, a second event with a new
	// epoch, and the stored set dropped with the process that answered it.
	prov := onlyProvider(t, h)
	if _, err := prov.Detect(context.Background(), "failing-file", nil, twoInputs); !errors.Is(err, ErrPluginDead) {
		t.Fatalf("want ErrPluginDead, got %v", err)
	}
	waitUntil(t, 5*time.Second, func() bool { return detState(h) != StateRunning }, "the crash to be detected")
	if got := storedRules(h.find(rulesPluginID)); got != nil {
		t.Fatalf("a rules set belongs to the process that answered it: dropped with the process, got %+v", got)
	}
	waitRunning(t, h)
	waitUntil(t, 5*time.Second, func() bool { return len(rec.snapshot()) >= 2 }, "the respawn's rules event")
	ev = rec.snapshot()
	if len(ev) != 2 || ruleKeys(ev[1]) != "rule-1,rule-2" || ev[1].Epoch <= first.Epoch || ev[1].Epoch != h.SpawnEpoch(rulesPluginID) {
		t.Fatalf("a respawn is asked again and its event carries the new spawn's epoch: %+v", ev)
	}
	if got := strings.Join(loggedMethods(t, log), ","); got != "initialized,detector.describe,detector.rules,initialized,detector.describe,detector.rules" {
		t.Fatalf("once per spawn, never more: %s", got)
	}
	if rows := rejectedRows(sink); len(rows) != 0 {
		t.Fatalf("a lawful answer is never refused: %+v", rows)
	}
	// The host is running; the running read the candidates load makes.
	if !h.IsPluginRunning(rulesPluginID) {
		t.Fatal("IsPluginRunning must read true for a running plugin")
	}
}

// --- guard 2: refused by presence -------------------------------------------------------

// TestRulesRefuseTargetField is design 3's oracle for guard 2 (the
// plugin-package row): an entry carrying any of the fields a rule
// must never have refuses the WHOLE answer — the row
// plugin.rules_rejected names the field, nothing of that spawn is
// stored, the hook never fires, the field's VALUE is never echoed, and
// the plugin keeps its other capabilities (no restart, no breaker count).
// RED if the refused-by-presence decode is dropped: the entry would be
// stored and the hook would fire. FIX ROUND 1 (the code review of record,
// item 6, RULED): a `name` and a `description` are refused the same way —
// the host stores and shows neither (a proposal is known by its key and
// shown by its plugin id and key), so their presence refuses the answer
// instead of being validated and dropped.
func TestRulesRefuseTargetField(t *testing.T) {
	for _, field := range []string{"name", "description", "targetDefectId", "target", "defectId", "mode", "autoMerge", "priority"} {
		t.Run(field, func(t *testing.T) {
			rec := &rulesRecorder{}
			sink := &auditSink{}
			h := startRulesHost(t, rulesManifest, "target-field", map[string]string{"TESTPLUGIN_RULES_FIELD": field},
				func(o *Options) { o.OnDetectorRules = rec.hook }, nil, sink)
			p := h.find(rulesPluginID)
			if st := p.curState(); st != StateRunning {
				t.Fatalf("a refused rules answer never fails the spawn: state %s (%s)", st, p.errDetail())
			}
			time.Sleep(150 * time.Millisecond) // a hook firing after the transition would show (the detector oracle's "running does not imply fired")
			if ev := rec.snapshot(); len(ev) != 0 {
				t.Fatalf("the hook must not fire on a refused answer: %+v", ev)
			}
			if got := storedRules(p); got != nil {
				t.Fatalf("nothing of a refused answer is stored: %+v", got)
			}
			rows := rejectedRows(sink)
			if len(rows) != 1 {
				t.Fatalf("one plugin.rules_rejected row per refused spawn, got %d (%v)", len(rows), sink.actions())
			}
			row := rows[0]
			if row.Actor != "system" || row.PluginID != rulesPluginID || !strings.Contains(row.Detail, "detector.rules refused") {
				t.Fatalf("the row's shape: %+v", row)
			}
			if !strings.Contains(row.Detail, "rules[0]."+field) {
				t.Fatalf("the row must name the field: %+v", row)
			}
			if len(row.Detail) > detailCap {
				t.Fatalf("the row's detail is bounded by capDetail (%d bytes): %q", len(row.Detail), row.Detail)
			}
			for _, value := range []string{"DFC-01HZ", "replace", "\"100\"", "true", "plugin text the host refuses to keep"} {
				if strings.Contains(row.Detail, value) {
					t.Fatalf("a refused field's value is named, never echoed (%q): %q", value, row.Detail)
				}
			}
			// Nothing else: no restart, no breaker, the other capabilities
			// keep running, the health surface is live.
			if st := h.Statuses()[0]; st.Restarts != 0 || st.LastError != "" {
				t.Fatalf("a refusal costs the plugin its rules and nothing else: %+v", st)
			}
			for _, a := range sink.actions() {
				if a != AuditDiscovered && a != AuditLoaded && a != AuditRulesRejected && a != AuditStarted {
					t.Fatalf("no restart, no timeout, no breaker row: %v", sink.actions())
				}
			}
			hooks := h.TransformHooks()
			if len(hooks) != 1 {
				t.Fatalf("the plugin keeps serving its other capabilities: %d transform hooks", len(hooks))
			}
			batch := []model.Result{{Name: "a", FullName: "suite.a", Status: "passed"}}
			if err := hooks[0].Apply(context.Background(), batch); err != nil {
				t.Fatalf("the transform hook still serves: %v", err)
			}
			if hr, err := h.Health(context.Background(), rulesPluginID); err != nil || hr.Status != "ok" {
				t.Fatalf("the process is alive and serving: %+v %v", hr, err)
			}
		})
	}
}

// --- structural versus content ---------------------------------------------------------

// TestRulesStructuralVersusContent is R-R2's classification, the table:
// structural garbage refuses the whole answer (the row names the field,
// nothing stored, no hook), content garbage drops the ENTRY (two of
// three stored, no row, one rate-limited log line naming the entry), an
// unknown field is tolerated, the empty list is a valid answer (the hook
// fires with no rule), and an answer whose every entry was dropped is
// refused — the every-entry-dropped refusal.
func TestRulesStructuralVersusContent(t *testing.T) {
	structural := map[string]string{ // variant → the field the row names
		"not-object":     "(result)",
		"rules-missing":  "(rules)",
		"rules-null":     "(rules)",
		"rules-not-list": "(rules)",
		"too-many":       "(rules)",
		"duplicate-key":  "rules[1].key",
		"malformed-key":  "rules[0].key",
		"oversize":       "(result)",
	}
	for variant, field := range structural {
		t.Run("structural/"+variant, func(t *testing.T) {
			rec := &rulesRecorder{}
			sink := &auditSink{}
			h := startRulesHost(t, rulesManifest, "garbage-structural", map[string]string{"TESTPLUGIN_RULES_GARBAGE": variant},
				func(o *Options) { o.OnDetectorRules = rec.hook }, nil, sink)
			if st := detState(h); st != StateRunning {
				t.Fatalf("structural garbage never fails the spawn: state %s", st)
			}
			if ev := rec.snapshot(); len(ev) != 0 || storedRules(h.find(rulesPluginID)) != nil {
				t.Fatalf("a refused answer stores nothing and fires nothing: %+v", ev)
			}
			rows := rejectedRows(sink)
			if len(rows) != 1 || !strings.Contains(rows[0].Detail, "detector.rules refused ("+strings.Trim(field, "()")+")") {
				t.Fatalf("one row naming the field %s: %+v (actions %v)", field, rows, sink.actions())
			}
			if extra := map[string]string{"too-many": "101", "oversize": "cap", "duplicate-key": "rule-1", "malformed-key": "Bad_Key"}[variant]; extra != "" && !strings.Contains(rows[0].Detail, extra) {
				t.Fatalf("the row names the offense %q: %+v", extra, rows[0])
			}
		})
	}
	content := map[string]string{ // variant → the entry field the drop names
		"regex-no-compile": "rules[1].messageRe",
		"regex-too-long":   "rules[1].messageRe",
		"pair-empty":       "rules[1].pair",
	}
	for variant, where := range content {
		t.Run("content/"+variant, func(t *testing.T) {
			rec := &rulesRecorder{}
			sink := &auditSink{}
			buf := &syncBuffer{}
			h := startRulesHost(t, rulesManifest, "garbage-content", map[string]string{"TESTPLUGIN_RULES_GARBAGE": variant},
				func(o *Options) { o.OnDetectorRules = rec.hook }, slog.New(slog.NewTextHandler(buf, nil)), sink)
			waitEvent(t, rec)
			ev := rec.snapshot()
			if len(ev) != 1 || ruleKeys(ev[0]) != "rule-1,rule-3" {
				t.Fatalf("content garbage drops the ENTRY and the rest stands (one event, two rules): %+v", ev)
			}
			if got := storedRules(h.find(rulesPluginID)); len(got) != 2 || got[0].Key != "rule-1" || got[1].Key != "rule-3" {
				t.Fatalf("the stored set is the surviving entries in the plugin's order: %+v", got)
			}
			if rows := rejectedRows(sink); len(rows) != 0 {
				t.Fatalf("content garbage never refuses the answer: %+v", rows)
			}
			if out := buf.String(); !strings.Contains(out, "dropped 1 of 3") || !strings.Contains(out, where) {
				t.Fatalf("the drop is counted in one log line naming the entry: %q", out)
			}
		})
	}
	t.Run("an unknown field is tolerated", func(t *testing.T) {
		rec := &rulesRecorder{}
		h := startRulesHost(t, rulesManifest, "garbage-content", map[string]string{"TESTPLUGIN_RULES_GARBAGE": "unknown-field"},
			func(o *Options) { o.OnDetectorRules = rec.hook }, nil, nil)
		waitEvent(t, rec)
		if ev := rec.snapshot(); len(ev) != 1 || ruleKeys(ev[0]) != "rule-1,rule-2,rule-3" {
			t.Fatalf("the wire ignores what it does not know: %+v", ev)
		}
		if got := storedRules(h.find(rulesPluginID)); len(got) != 3 || got[1].Key != "rule-2" {
			t.Fatalf("the entry with the unknown field is stored whole: %+v", got)
		}
	})
	t.Run("an empty list is a valid answer", func(t *testing.T) {
		rec := &rulesRecorder{}
		sink := &auditSink{}
		h := startRulesHost(t, rulesManifest, "garbage-content", map[string]string{"TESTPLUGIN_RULES_GARBAGE": "empty-list"},
			func(o *Options) { o.OnDetectorRules = rec.hook }, nil, sink)
		waitEvent(t, rec)
		ev := rec.snapshot()
		if len(ev) != 1 || ev[0].Rules == nil || len(ev[0].Rules) != 0 {
			t.Fatalf("{\"rules\": []} is booked as the no-op it is: one event with an empty, non-nil set: %+v", ev)
		}
		if got := storedRules(h.find(rulesPluginID)); got == nil || len(got) != 0 {
			t.Fatalf("the empty set is stored (non-nil: asked and answered): %+v", got)
		}
		if rows := rejectedRows(sink); len(rows) != 0 {
			t.Fatalf("an empty list is never the every-entry-dropped refusal: %+v", rows)
		}
	})
	t.Run("every entry dropped refuses the answer", func(t *testing.T) {
		rec := &rulesRecorder{}
		sink := &auditSink{}
		h := startRulesHost(t, rulesManifest, "garbage-content", map[string]string{"TESTPLUGIN_RULES_GARBAGE": "all-dropped"},
			func(o *Options) { o.OnDetectorRules = rec.hook }, nil, sink)
		if ev := rec.snapshot(); len(ev) != 0 || storedRules(h.find(rulesPluginID)) != nil {
			t.Fatalf("a plugin whose every entry was dropped is broken, not declining: %+v", ev)
		}
		rows := rejectedRows(sink)
		if len(rows) != 1 || !strings.Contains(rows[0].Detail, "every one of the 2 entries was dropped") {
			t.Fatalf("the every-entry-dropped refusal is one row: %+v", rows)
		}
	})
}

// --- below 1.3.0: never asked ------------------------------------------------------------

// A plugin that declares the capability but negotiates below 1.3.0 is
// never asked (a warning names the negotiated version), stores nothing,
// fires nothing and runs as before. RED if the NegotiatedAtLeast gate is
// dropped: the double would be asked (its request log) and would answer.
func TestRulesBelow130NeverAsked(t *testing.T) {
	log := rulesLog(t)
	rec := &rulesRecorder{}
	sink := &auditSink{}
	buf := &syncBuffer{}
	wide := strings.Replace(rulesManifest, `">=1.3.0 <2.0.0"`, `">=1.0.0 <2.0.0"`, 1)
	// The double WITHOUT a rules mode (a rules double raises its answer to
	// the rules wire's minor, the detector double's law) reports the
	// capability as an EXTRA one and answers the pinned 1.2.0: the
	// manifest declares the capability, the negotiation lands below 1.3.0.
	h := startRulesHost(t, wide, "", map[string]string{
		"TESTPLUGIN_API":               "1.2.0",
		"TESTPLUGIN_EXTRA_CAPS":        CapTriageRules,
		"TESTPLUGIN_RULES_REQUEST_LOG": log,
	}, func(o *Options) { o.OnDetectorRules = rec.hook }, slog.New(slog.NewTextHandler(buf, nil)), sink)
	if got := h.find(rulesPluginID).negotiatedAPI(); got != "1.2.0" {
		t.Fatalf("negotiated %q, want 1.2.0", got)
	}
	if st := detState(h); st != StateRunning {
		t.Fatalf("nothing refused: state %s", st)
	}
	// The double reads its pipe after the host wrote to it: wait for the
	// one line the spawn does put on the wire (initialized) before
	// judging the whole sequence — under a dropped gate the double would
	// have logged detector.rules right behind it, before the host's
	// Start returned.
	waitUntil(t, 5*time.Second, func() bool { return strings.Contains(strings.Join(loggedMethods(t, log), ","), "initialized") }, "the double to read its initialized")
	if methods := loggedMethods(t, log); strings.Join(methods, ",") != "initialized" {
		t.Fatalf("detector.rules must never be sent below 1.3.0, the double saw %v", methods)
	}
	if ev := rec.snapshot(); len(ev) != 0 || storedRules(h.find(rulesPluginID)) != nil {
		t.Fatalf("never asked: nothing stored, nothing fired: %+v", ev)
	}
	if rows := rejectedRows(sink); len(rows) != 0 {
		t.Fatalf("never asked is never refused: %+v", rows)
	}
	if out := buf.String(); !strings.Contains(out, "below 1.3.0") || !strings.Contains(out, "1.2.0") {
		t.Fatalf("a warning names the negotiated version: %q", out)
	}
}

// --- the hang is bounded and counts nothing --------------------------------------------

// A rules call that never answers ends at the CALL budget (never the
// handshake's: the spawn is held no longer than the budget), writes its
// one refusal row, and counts NOTHING on the breaker: no plugin.timed_out,
// no circuit, no restart; the plugin runs on and keeps serving. RED if
// the rules call rides callProc or the handshake context: the first
// counts a hang streak and writes plugin.timed_out, the second holds the
// spawn for the handshake budget.
func TestRulesHangIsBounded(t *testing.T) {
	rec := &rulesRecorder{}
	sink := &auditSink{}
	const budget = 300 * time.Millisecond
	h := rulesHostIn(t, rulesManifest, "hang", nil, func(o *Options) {
		o.OnDetectorRules = rec.hook
		o.HandshakeTimeout = 10 * time.Second
		po := o.Plugins[rulesPluginID]
		po.Timeout = budget
		o.Plugins[rulesPluginID] = po
	}, nil, sink)
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	start := time.Now()
	if err := h.Start(context.Background()); err != nil {
		t.Fatalf("Start: a hung rules call is a refusal, not a spawn failure: %v", err)
	}
	elapsed := time.Since(start)
	// Well under the 10 s handshake budget: the call budget bounded it
	// (generous against a loaded box; the mutant to catch is the handshake's).
	if elapsed > 5*time.Second {
		t.Fatalf("the spawn was held %s: the rules call rode a budget wider than %s", elapsed, budget)
	}
	if elapsed < budget/2 {
		t.Fatalf("the spawn returned in %s: the hang was not waited out under the call budget", elapsed)
	}
	if st := detState(h); st != StateRunning {
		t.Fatalf("the plugin runs on without its rules: state %s (%s)", st, h.find(rulesPluginID).errDetail())
	}
	if ev := rec.snapshot(); len(ev) != 0 || storedRules(h.find(rulesPluginID)) != nil {
		t.Fatalf("a hung call stores nothing and fires nothing: %+v", ev)
	}
	rows := rejectedRows(sink)
	if len(rows) != 1 || !strings.Contains(rows[0].Detail, "call budget") {
		t.Fatalf("one refusal row naming the call budget: %+v", rows)
	}
	for _, a := range sink.actions() {
		if a == AuditTimedOut || a == AuditCircuitOpened || a == AuditRestarted || a == AuditCrashed {
			t.Fatalf("a rules hang counts nothing on the breaker: %v", sink.actions())
		}
	}
	if st := h.Statuses()[0]; st.Restarts != 0 || st.LastError != "" || st.State != StateRunning {
		t.Fatalf("no streak, no restart, no error: %+v", st)
	}
	if hr, err := h.Health(context.Background(), rulesPluginID); err != nil || hr.Status != "ok" {
		t.Fatalf("the process kept reading and still serves: %+v %v", hr, err)
	}
	// The double saw the call exactly once (one refusal, one spawn).
	if got := h.find(rulesPluginID).callTimeout(); got != budget {
		t.Fatalf("sanity: the plugin's call budget is %s", got)
	}
}

// --- the running read the candidates load makes ---------------------------------------

// Host.IsPluginRunning is the read R-R6's candidates load makes once per
// batch: true only for a loaded plugin whose state is Running — false
// before Start, for an unknown id, after an operator disable, after the
// host stops; true again after a re-arm's spawn reaches running.
func TestPluginRunningReportedToTriage(t *testing.T) {
	h := rulesHostIn(t, rulesManifest, "ok:1", nil, nil, nil, nil)
	if h.IsPluginRunning(rulesPluginID) {
		t.Fatal("before Load the plugin is not loaded: not running")
	}
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if h.IsPluginRunning(rulesPluginID) {
		t.Fatal("loaded but not started: not running")
	}
	if err := h.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if !h.IsPluginRunning(rulesPluginID) {
		t.Fatal("running after Start")
	}
	if h.IsPluginRunning("testorama.nope") {
		t.Fatal("an unknown id is never running")
	}
	if err := h.DisablePlugin(rulesPluginID, "test"); err != nil {
		t.Fatalf("DisablePlugin: %v", err)
	}
	if h.IsPluginRunning(rulesPluginID) {
		t.Fatal("disabled: not running")
	}
	if err := h.EnablePlugin(rulesPluginID); err != nil {
		t.Fatalf("EnablePlugin: %v", err)
	}
	if h.IsPluginRunning(rulesPluginID) {
		t.Fatal("re-armed but not yet running: the spawn has not reached running")
	}
	waitRunning(t, h)
	if !h.IsPluginRunning(rulesPluginID) {
		t.Fatal("running again after the re-arm's spawn")
	}
	h.Stop(context.Background())
	if h.IsPluginRunning(rulesPluginID) {
		t.Fatal("stopped: not running")
	}
}
