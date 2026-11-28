package triage

// plugindetector_config_test.go — the save-time config validation
// through the derived key (task 3): the schema-bound refusal, the
// grammar-alone inert key, the undescribed detector's acceptance, and
// THE BOUND (the wire lane's measurement): a reference-doubling chain
// schema with a failing instance validates exponentially, so every
// save-time validation is bounded and a timeout REFUSES with a
// sentence that stands alone — never an accepted, unvalidated config.

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/plugin"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

// chainSchema builds a reference-doubling chain: L0 is a leaf object
// schema; each Li allOf-references L(i-1) twice, so validating one
// instance walks 2^depth leaves.
func chainSchema(depth int) string {
	var b strings.Builder
	b.WriteString(`{"$schema":"https://json-schema.org/draft/2020-12/schema","$ref":"#/$defs/L` + fmt.Sprint(depth-1) + `","$defs":{"L0":{"type":"object","required":["x"],"properties":{"x":{"type":"string"}}}`)
	for i := 1; i < depth; i++ {
		fmt.Fprintf(&b, `,"L%d":{"allOf":[{"$ref":"#/$defs/L%d"},{"$ref":"#/$defs/L%d"}]}`, i, i-1, i-1)
	}
	b.WriteString(`}}`)
	return b.String()
}

// TestPluginConfigValidationIsBounded — the wire lane's measurement
// (design 2.2's save-time path): the validator's COMPILE of a
// reference-doubling chain is linear, but its Validate on it is
// EXPONENTIAL (a 22-level chain with a failing instance ran past the
// bound). The save-time engine must answer within its bound and REFUSE
// on timeout with the standalone sentence. DRIVEN AT THE ENGINE
// (checkPluginDetectorConfig — the function checkDetectorConfig hands a
// resolved plugin key to): the wire's own G16 expansion bound
// (plugin.SchemaExpansionBound = 10 000 applications) now REFUSES a
// chain this size at describe, so no DESCRIBED schema can reach this
// bound any more — it stays as the belt under the wire's (a config
// accepted by grammar alone before a describe, a validator slower than
// the bound predicts) and the oracle pins the sentence it refuses with.
func TestPluginConfigValidationIsBounded(t *testing.T) {
	e := newTypedEnv(t)
	// ONE COMPILE (design section 10): the save-time engine validates
	// against the HOST's compiled schema and compiles nothing itself, so
	// the oracle hands it the chain the way the host would have: compiled
	// (the test compiles it only to build the fixture the wire now refuses)
	doc, err := jsonschema.UnmarshalJSON(strings.NewReader(chainSchema(22)))
	if err != nil {
		t.Fatal(err)
	}
	c := jsonschema.NewCompiler()
	if err := c.AddResource("urn:testorama:test:chain", doc); err != nil {
		t.Fatal(err)
	}
	compiled, err := c.Compile("urn:testorama:test:chain")
	if err != nil {
		t.Fatal(err)
	}
	reg := plugin.DetectorRegistration{PluginID: trDetPlugin, DetectorID: "failing-file", ProducerID: trDetProducer,
		ConfigKey: plugin.DetectorConfigKey(trDetPlugin, "failing-file"), State: plugin.StateRunning, KeyOwner: true, Described: true, Compiled: compiled,
		Desc: plugin.DetectorDescriptor{ID: "failing-file", Generation: "1", ConfigSchema: json.RawMessage(chainSchema(22)),
			Types: []plugin.DetectorTypeDescriptor{{Name: trDetType, Role: "primary", Confidence: "high", Strictness: "window"}}}}
	bound := pluginConfigValidateBound
	start := time.Now()
	errc := make(chan error, 1)
	go func() { errc <- e.svc.checkPluginDetectorConfig(reg, json.RawMessage(`{"x":1}`)) }()
	select {
	case err := <-errc:
		if d := time.Since(start); d > bound+2*time.Second {
			t.Fatalf("the save-time validation ran %s, past its %s bound", d, bound)
		}
		if err == nil {
			t.Fatal("a config that cannot be validated in time must be REFUSED, never accepted unvalidated")
		}
		if !strings.Contains(err.Error(), "could not be validated against its schema in time") || !strings.HasPrefix(err.Error(), "The config for plugin:failing-file could not be validated") {
			t.Fatalf("the timeout refusal must stand alone and name the type; got: %v", err)
		}
	case <-time.After(bound + 8*time.Second):
		t.Fatalf("the save-time validation did not answer within %s (the chain's Validate is exponential; the check must be bounded)", bound)
	}
}

// TestPluginConfigKeysTwoPluginsOneDetectorId — the derived key (design
// 2.2, review item 4): plugins acme.one and acme.two each describing a
// detector failing-file store their configs under TWO different keys
// (p- plus 16 hex of sha256("<pluginId>/<detectorId>")) and neither
// overwrites the other; the keys sit inside the detectors{} grammar.
func TestPluginConfigKeysTwoPluginsOneDetectorId(t *testing.T) {
	e := newTypedEnv(t)
	ctx := context.Background()
	schema := map[string]string{"TESTPLUGIN_DETECTOR_SCHEMA": `{"type":"object","properties":{"salt":{"type":"string"}}}`}
	// both declare the same type name: the id-sorted first owns it, the
	// second reads conflict — the CONFIG KEYS are per plugin regardless
	startPlugins(t, e.svc, false,
		triagePlugin{id: "acme.one", slug: "failing-file", role: "primary", env: schema},
		triagePlugin{id: "acme.two", slug: "failing-file", role: "primary", env: schema})
	k1 := plugin.DetectorConfigKey("acme.one", "failing-file")
	k2 := plugin.DetectorConfigKey("acme.two", "failing-file")
	if k1 == k2 || !pluginConfigKeyRe.MatchString(k1) || !pluginConfigKeyRe.MatchString(k2) {
		t.Fatalf("the two detectors derive distinct grammar-valid keys: %q %q", k1, k2)
	}
	if !validDetectorID(k1) || !validDetectorID(k2) {
		t.Fatal("a derived key passes the detectors{} grammar unedited (fpolicy.go)")
	}
	p := FingerprintPolicy{Enabled: []string{trDetType, FPTypeTop, FPTypeBottom}, Primary: trDetType,
		Detectors: map[string]json.RawMessage{k1: json.RawMessage(`{"salt":"one"}`), k2: json.RawMessage(`{"salt":"two"}`)}}
	if err := e.svc.ValidateDetectionPolicy(p); err != nil {
		t.Fatalf("both configs validate under their own keys: %v", err)
	}
	e.setPolicy(t, "p1", `{"enabled":["`+trDetType+`","top","bottom"],"primary":"`+trDetType+`","detectors":{"`+k1+`":{"salt":"one"},"`+k2+`":{"salt":"two"}}}`)
	cfg := e.svc.fpCfgFor(ctx, e.d.Read, "p1")
	if string(cfg.Detectors[k1]) != `{"salt":"one"}` || string(cfg.Detectors[k2]) != `{"salt":"two"}` {
		t.Fatalf("neither config overwrites the other: %v", cfg.Detectors)
	}
	// an invalid value is a 400 at save, naming the violation
	p.Detectors[k2] = json.RawMessage(`{"salt":5}`)
	err := e.svc.ValidateDetectionPolicy(p)
	if err == nil || !strings.Contains(err.Error(), k2) {
		t.Fatalf("an invalid config is refused at save naming the key, got %v", err)
	}
}

// TestPluginConfigInertKeyAndUndescribedAcceptance — a derived key whose
// plugin is gone validates by grammar alone and stays INERT (kept,
// never sent anywhere); a detector whose describe has not answered
// accepts its value by grammar alone (the grouping re-validates once
// the schema is known).
func TestPluginConfigInertKeyAndUndescribedAcceptance(t *testing.T) {
	e := newTypedEnv(t)
	ctx := context.Background()
	log := t.TempDir() + "/reqs.log"
	startPlugins(t, e.svc, false, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary",
		env: map[string]string{"TESTPLUGIN_DETECT_REQUEST_LOG": log}})
	gone := "p-0123456789abcdef"
	live := plugin.DetectorConfigKey(trDetPlugin, "failing-file")
	p := FingerprintPolicy{Enabled: []string{trDetType, FPTypeTop, FPTypeBottom}, Primary: trDetType,
		Detectors: map[string]json.RawMessage{gone: json.RawMessage(`{"anything":{"goes":true}}`), live: json.RawMessage(`{}`)}}
	if err := e.svc.ValidateDetectionPolicy(p); err != nil {
		t.Fatalf("a removed plugin's key is inert and grammar-valid: %v", err)
	}
	if err := e.svc.ValidateDetectionPolicy(FingerprintPolicy{Detectors: map[string]json.RawMessage{gone: json.RawMessage(`[1,2]`)}}); err == nil {
		t.Fatal("an inert key's value must still be a JSON object (the grammar)")
	}
	e.setPolicy(t, "p1", `{"enabled":["`+trDetType+`","top","bottom"],"primary":"`+trDetType+`","detectors":{"`+gone+`":{"anything":1}}}`)
	e.seedResultFull(t, "in1", "inc1", "failed", "boom inert", "at In.Code (i.ts:1)")
	e.poll(t)
	for _, line := range readLines(t, log) {
		if strings.Contains(line, "anything") {
			t.Fatalf("an inert key's value never reaches a process: %s", line)
		}
	}
	cfg := e.svc.fpCfgFor(ctx, e.d.Read, "p1")
	if _, kept := cfg.Detectors[gone]; !kept {
		t.Fatal("an inert key is KEPT in the resolved policy (like a removed type's name)")
	}
	// UNDESCRIBED: the host loaded, no process — grammar alone accepts
	e2 := newTypedEnv(t)
	loadPlugins(t, e2.svc, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary",
		env: map[string]string{"TESTPLUGIN_DETECTOR_SCHEMA": `{"type":"object","required":["salt"]}`}})
	if err := e2.svc.ValidateDetectionPolicy(FingerprintPolicy{Detectors: map[string]json.RawMessage{live: json.RawMessage(`{"x":1}`)}}); err != nil {
		t.Fatalf("an undescribed detector accepts its config by grammar alone: %v", err)
	}
}

// TestPluginConfigInvalidGroupIsRefusedUnsent — the grouping step
// re-validates a config against the DESCRIBED schema once known: a
// failing config reads error / config-invalid for that group — nothing
// sent, NO breaker count (the host refused it).
func TestPluginConfigInvalidGroupIsRefusedUnsent(t *testing.T) {
	e := newTypedEnv(t)
	ctx := context.Background()
	log := t.TempDir() + "/reqs.log"
	startPlugins(t, e.svc, false, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary", env: map[string]string{
		"TESTPLUGIN_DETECTOR_SCHEMA":    `{"type":"object","properties":{"salt":{"type":"string"}}}`,
		"TESTPLUGIN_DETECT_REQUEST_LOG": log,
	}})
	g := oneGroup("ci1", "boom ci")
	g.config = json.RawMessage(`{"salt":5}`)
	res := e.svc.pluginDetectGroup(ctx, g, e.svc.newPluginBatch())
	if res.served || !strings.Contains(res.why, "config-invalid") {
		t.Fatalf("a schema-failing config refuses the group unsent, got served=%v why=%s", res.served, res.why)
	}
	if n := countLines(log); n != 0 {
		t.Fatalf("nothing is sent, got %d calls", n)
	}
	if o := e.svc.pluginHookHealthOf(trDefaultOrg, trDetProducer); o != fpOutcomeError {
		t.Fatalf("the health record carries the refusal (error), got %s", fpOutcomeName(o))
	}
	if c, open := e.breakerOf(trDefaultOrg, trDetProducer); c != 0 || open {
		t.Fatalf("no breaker counts a config refusal: consecutive=%d open=%v", c, open)
	}
}

// TestPluginGarbageAnswerKeepsTheValidFacts — the host's content law
// (G6: a 600-byte Key drops THAT fact) and triage's completion: the
// lawful facts of the same answer store under the host's hash, and the
// outcome is ok (something valid survived — not a decline, not G10).
func TestPluginGarbageAnswerKeepsTheValidFacts(t *testing.T) {
	e := newTypedEnv(t)
	ctx := context.Background()
	spawns := t.TempDir() + "/spawns"
	startPlugins(t, e.svc, false, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary", mode: "garbage",
		env: map[string]string{"TESTPLUGIN_DETECTOR_GARBAGE": "key-too-long", "TESTPLUGIN_SPAWN_FILE": spawns}})
	prov := e.svc.pluginProviderFor(trDetPlugin)
	out, err := prov.Detect(ctx, "failing-file", nil, []plugin.DetectorDetectInput{
		{Status: "failed", Message: "drop me"}, {Status: "failed", Message: "keep me"},
	})
	if err != nil {
		t.Fatalf("a partial-garbage answer is not a batch rejection: %v", err)
	}
	if out.Answered != 2 || out.Dropped != 1 || len(out.Results) != 1 || out.Results[0].I != 1 {
		t.Fatalf("the 600-byte Key drops alone: answered=%d dropped=%d results=%+v", out.Answered, out.Dropped, out.Results)
	}
	members := []pluginGroupMember{
		{req: FingerprintRequest{ResultID: "ga0", ProjectID: "p1", Status: "failed", Message: "drop me"}, project: "p1", enabled: map[string]bool{trDetType: true}},
		{req: FingerprintRequest{ResultID: "ga1", ProjectID: "p1", Status: "failed", Message: "keep me"}, project: "p1", enabled: map[string]bool{trDetType: true}},
	}
	facts, kept := pluginContentLaw(members, &out)
	// (the double's key-too-long variant answers the fixed Key "ok-1"
	// for the surviving request)
	if kept != 1 || len(facts) != 1 || facts[0].ResultID != "ga1" || facts[0].Facts[0].Hash != "ok-1" {
		t.Fatalf("the valid fact survives the content law: %+v", facts)
	}
}

// TestPluginConfigChangeNeverBumpsAGeneration — THE RULING (design 2.2's
// configSchema bullet and design section 9, task 4; the docs lane's
// find, triage lane T5): a plugin's generation is the plugin's alone. A
// project's config change on a plugin detector never bumps a generation
// and never writes a marker. Two oracles. (1) THE BUMP FUNCTION RESOLVES
// NO PLUGIN SCHEMA: called with a plugin detector's derived key and a
// changed x-identity-annotated knob, it answers false and writes no
// marker. Before the ruling its plugin branch did bump — and keyed the
// marker by the derived key, which the plugin identity (keyed by the
// PRODUCER id) would never read: a latent mismatch, unreachable only
// because seed_job.go's bumpGenerationFromMarker returns before the bump
// for a plugin-bridge type. (2) THE PRODUCTION PATH: the seed job's
// discovery re-seeds the type under the new config and leaves the
// generation marker, the plugin's fp_gen and the audit log untouched.
func TestPluginConfigChangeNeverBumpsAGeneration(t *testing.T) {
	e := newSeedEnv(t)
	ctx := context.Background()
	startPlugins(t, e.svc, false, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary",
		env: map[string]string{"TESTPLUGIN_DETECTOR_SCHEMA": `{"type":"object","properties":{"salt":{"type":"string","x-identity":true}}}`}})
	key := plugin.DetectorConfigKey(trDetPlugin, "failing-file")

	// (1) the bump function resolves no plugin schema
	bumped, err := e.svc.BumpGenerationOnIdentityChange(ctx, "p1", key, json.RawMessage(`{"salt":"a"}`), json.RawMessage(`{"salt":"b"}`))
	if err != nil || bumped {
		t.Fatalf("a plugin detector's derived key never bumps a generation: bumped=%v err=%v", bumped, err)
	}
	if gens, err := e.svc.GenerationSnapshot(ctx, "p1"); err != nil || len(gens) != 0 {
		t.Fatalf("no generation marker is written for a plugin detector (neither under its derived key nor its producer id): %v %v", gens, err)
	}

	// (2) the production path: the save path, then the seed job's re-discovery
	var audited []string
	e.svc.Audit = func(_ context.Context, _, action, target string, _, _ any) {
		audited = append(audited, action+" "+target)
	}
	e.seedFew(t, 2)
	policy := func(salt string) string {
		return `{"enabled":["` + trDetType + `","top","bottom"],"primary":"` + trDetType + `","detectors":{"` + key + `":{"salt":"` + salt + `"}}}`
	}
	e.setPolicy(t, "p1", policy("a"))
	e.seedDrain(t)
	before := e.seedMarkerOf(t, "p1", trDetType)
	if before.CompletedAt == 0 || before.FPGen != trDetProducer+"@p1.g0" {
		t.Fatalf("the type seeds under config a, its marker recording the described generation (the producer ahead): %+v", before)
	}
	if m := e.svc.readGenMarker(ctx, "p1", trDetProducer); m.Generation != 0 {
		t.Fatalf("no generation marker exists for the producer: %+v", m)
	}
	// THE SAVE PATH: the x-identity-annotated knob changes
	e.setPolicy(t, "p1", policy("b"))
	e.seedDiscoverOnly(t)
	if !e.svc.seedHasPending() {
		t.Fatal("the config change re-seeds the type: the unit is pending")
	}
	e.seedDrain(t)
	after := e.seedMarkerOf(t, "p1", trDetType)
	if after.CompletedAt == 0 || after.ConfigHash == before.ConfigHash || after.ConfigHash == "" {
		t.Fatalf("the type re-seeds under the new config: %+v", after)
	}
	if after.FPGen != trDetProducer+"@p1.g0" {
		t.Fatalf("the plugin's fp_gen is the describe's generation alone (a config change never bumps it), got %+v", after)
	}
	id, ok := e.svc.pluginIdentityFor(ctx, e.d.Read, e.d.Rebind, "p1", trDetType)
	if !ok || id.gen != "p1.g0" || id.producer != trDetProducer {
		t.Fatalf("the plugin identity reads the marker keyed by the PRODUCER id, and it never moved: %+v %v", id, ok)
	}
	if gens, err := e.svc.GenerationSnapshot(ctx, "p1"); err != nil || len(gens) != 0 {
		t.Fatalf("the save path wrote no generation marker (not under the derived key, not under the producer id): %v %v", gens, err)
	}
	if len(audited) != 0 {
		t.Fatalf("the save path and the re-seed write no audit row, got %v", audited)
	}
}
