package triage

// plugindetector_test.go — the bridge's law tests (openspec
// add-detector-plugin-protocol, tasks 3, 4 and 5) against the REAL test
// plugin process: the family adapter and the attach that keeps what it
// does not replace, the (org, detector, generation, config) grouping,
// the one-in-flight lock, the determinism probe, the per-org health and
// breaker, the seed path's deferral and marker leg, and the classifier
// table over the host's states. The adversarial rows (H7, H8, H9, F2,
// G8, G12) live in plugindetector_adversary_test.go.

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/plugin"
)

const (
	trDetPlugin   = "testorama.detector"
	trDetProducer = trDetPlugin + "/failing-file"
	trDetType     = "plugin:failing-file"
	trDefaultOrg  = "org_00000000000000000000000001"
)

// pluginPolicy is a project's detection policy enabling the test
// plugin's type as its primary.
func pluginPolicy(extra string) string {
	return `{"enabled":["` + trDetType + `","top","bottom"],"primary":"` + trDetType + `","fallback":"top"` + extra + `}`
}

// asyncRows answers a result's async fact rows (type, detector, gen, hash).
func (e *typedEnv) asyncRows(t *testing.T, resultID string) []jsFactRow {
	t.Helper()
	rows, err := e.d.Read.QueryContext(context.Background(),
		`SELECT fp_type, detector_id, fp_gen, hash FROM result_fingerprints WHERE result_id = ? AND detector_id <> '' ORDER BY fp_type`, resultID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []jsFactRow
	for rows.Next() {
		var r jsFactRow
		if err := rows.Scan(&r.fpType, &r.detectorID, &r.fpGen, &r.hash); err != nil {
			t.Fatal(err)
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("async facts of %s: %v", resultID, err)
	}
	return out
}

// breakerOf answers one (org, producer) circuit's live state.
func (e *typedEnv) breakerOf(org, producer string) (consecutive int, open bool) {
	e.svc.breakerMu.Lock()
	defer e.svc.breakerMu.Unlock()
	st := e.svc.breakers[breakKey{org: org, producer: producer}]
	if st == nil {
		return 0, false
	}
	return st.consecutive, st.open
}

// TestPluginDetectorFactsStoreThroughTheConsumer — the production seam
// (spec: "A plugin type matches in production wiring"): a project
// enables the type as its primary, the consumer's typed pre-pass calls
// the plugin through the bridge, and the fact stores under the host's
// hash with the FULL identity: detector_id <pluginId>/<detectorId>,
// fp_gen p<generation>.g<marker> (design section 3).
func TestPluginDetectorFactsStoreThroughTheConsumer(t *testing.T) {
	e := newTypedEnv(t)
	ctx := context.Background()
	startPlugins(t, e.svc, false, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary"})
	e.setPolicy(t, "p1", pluginPolicy(""))
	e.seedResultFull(t, "pr1", "prc1", "failed", "boom plugin", "at Plugin.Code (p.ts:1)")
	e.poll(t)
	rows := e.asyncRows(t, "pr1")
	if len(rows) != 1 {
		t.Fatalf("the plugin's fact must store through the consumer, got %+v", rows)
	}
	r := rows[0]
	if r.fpType != trDetType || r.detectorID != trDetProducer || r.fpGen != "p1.g0" {
		t.Fatalf("the fact's identity: %+v, want (%s, %s, p1.g0)", r, trDetType, trDetProducer)
	}
	want := HostHashKey(trDetType, trDetProducer, "p1.g0", "failed\nboom plugin\n")
	if r.hash != want {
		t.Fatalf("the stored hash must be the host's HostHashKey over the plugin's Key: got %s want %s", r.hash, want)
	}
	// the builtin heal is untouched beside it
	if facts := e.factsOf(t, "pr1"); len(facts) != len(activeFloorOf(t, e.svc, "p1"))+1 {
		t.Fatalf("the sync floor must store beside the plugin fact, got %d types", len(facts))
	}
	_ = ctx
	// the outcome: ok recorded for the org, the breaker clean
	if o := e.svc.pluginHookHealthOf(trDefaultOrg, trDetProducer); o != fpOutcomeOK {
		t.Fatalf("a healthy group records ok, got %s", fpOutcomeName(o))
	}
	if c, open := e.breakerOf(trDefaultOrg, trDetProducer); c != 0 || open {
		t.Fatalf("the breaker must stay clean, got consecutive=%d open=%v", c, open)
	}
}

// TestPluginFamilyAdapterRegistry — the registry answers ASYNC for
// every plugin name, the described role/confidence for an owned one and
// NO owner for an unowned one (task 3's oracle: "the registry answers
// async for every plugin name, unregistered for an unowned one").
func TestPluginFamilyAdapterRegistry(t *testing.T) {
	e := newTypedEnv(t)
	startPlugins(t, e.svc, false, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary"})
	reg := e.svc.detectors
	for _, name := range []string{trDetType, "plugin:nobody-declares-me", "plugin:ghost"} {
		if !reg.IsAsyncType(name) {
			t.Fatalf("%s must be async (placement is the registry's, never a prefix check)", name)
		}
	}
	if role := reg.TypeRole(trDetType); role != RolePrimary {
		t.Fatalf("the described type's role = %q, want primary", role)
	}
	if conf := reg.DeclaredConfidence(trDetType); conf != ConfidenceHigh {
		t.Fatalf("the described confidence = %q, want high", conf)
	}
	if _, owned := reg.DetectorOfType("plugin:ghost"); owned {
		t.Fatal("a name no loaded plugin owns has no owner (it classifies unregistered)")
	}
	if role := reg.TypeRole("plugin:ghost"); role != "" {
		t.Fatalf("an unowned name has no role, got %q", role)
	}
	if d, ok := reg.Detector(PluginAdapterID); !ok || d.ID() != PluginAdapterID {
		t.Fatal("the ONE plugin family adapter must be registered under its own id")
	}
	if d, ok := reg.DetectorOfType(trDetType); !ok || d.ID() != PluginAdapterID {
		t.Fatalf("the family adapter must own the type through the prefix slot, got %+v", d)
	}
	if d, ok := e.svc.detectors.exactOwner(trDetType); ok {
		t.Fatalf("no exact owner exists for a plugin type (R2: no per-type registration), got %+v", d)
	}
}

// TestPluginCandidatesListRegisteredTypes — the candidates read's rows
// (task 7, zone T): one entry per owned type with the client's exact
// field names, the derived configKey on each, metadata only.
func TestPluginCandidatesListRegisteredTypes(t *testing.T) {
	e := newTypedEnv(t)
	startPlugins(t, e.svc, false, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary"})
	cands := e.svc.PluginCandidates()
	if len(cands) != 1 {
		t.Fatalf("one registered plugin type must list, got %+v", cands)
	}
	c := cands[0]
	if c.Type != trDetType || c.PluginID != trDetPlugin || c.DetectorID != "failing-file" || c.Role != "primary" ||
		c.Confidence != ConfidenceHigh || c.State != "running" || !c.Nameable || c.Reason != "" {
		t.Fatalf("the entry: %+v", c)
	}
	if c.ConfigKey != plugin.DetectorConfigKey(trDetPlugin, "failing-file") || !strings.HasPrefix(c.ConfigKey, "p-") || len(c.ConfigKey) != 18 {
		t.Fatalf("configKey must be the derived p- + 16 hex key, got %q", c.ConfigKey)
	}
	// the JSON speaks the client's names exactly (web/src/api/types.ts)
	raw, _ := json.Marshal(c)
	for _, field := range []string{`"type":`, `"pluginId":`, `"detectorId":`, `"name":`, `"description":`, `"role":`,
		`"confidence":`, `"strictness":`, `"warning":`, `"generation":`, `"state":`, `"configKey":`, `"nameable":`, `"reason":`} {
		if !strings.Contains(string(raw), field) {
			t.Fatalf("the entry's JSON lacks %s: %s", field, raw)
		}
	}
	for _, leak := range []string{"entrypoint", "digest", "dir", "stderr", "configSchema", "env"} {
		if strings.Contains(strings.ToLower(string(raw)), leak) {
			t.Fatalf("metadata only: the entry leaks %q: %s", leak, raw)
		}
	}
}

// TestPluginAttachKeepsOtherProducersOutcomes — the attach keeps what it
// does not replace (design section 3, review item 2): a JS row's
// recorded failing outcome survives a plugin host reload, and a plugin
// producer's record stands across a same-host re-attach whatever its
// spawn epoch (a respawn is not a reset), starting over only when a new
// host is wired (design 3's first reset moment).
func TestPluginAttachKeepsOtherProducersOutcomes(t *testing.T) {
	e := newTypedEnv(t)
	fx := startPlugins(t, e.svc, false, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary"})
	// a JS row's outcome (recorded with nothing attached, jsrun.go's way)
	e.svc.setHookHealth("det_00000000000000000000000001", fpOutcomeError)
	e.svc.setPluginHookHealth(trDefaultOrg, trDetProducer, fpOutcomeTimeout)
	epoch := fx.host.SpawnEpoch(trDetPlugin)
	// a reload re-attaches the same hooks: everything stands
	e.svc.AttachPluginDetectors(fx.host)
	if o := e.svc.hookHealthOf("det_00000000000000000000000001"); o != fpOutcomeError {
		t.Fatalf("the JS row's outcome must survive a plugin reload, got %s", fpOutcomeName(o))
	}
	if o := e.svc.pluginHookHealthOf(trDefaultOrg, trDetProducer); o != fpOutcomeTimeout {
		t.Fatalf("an unchanged plugin producer's record stands (same spawn epoch %d), got %s", epoch, fpOutcomeName(o))
	}
	// A RESPAWN IS NOT A RESET (design 3, the ruling from the wiring's
	// review): the same host re-attached after its process respawned (the
	// stored epoch is the one the previous attach saw; a moved one) keeps
	// the per-org record, so an org's consecutive-failure count survives a
	// respawn
	e.svc.fpHookMu.Lock()
	e.svc.fpPluginEpoch[trDetProducer] = epoch + 1000 // the process respawned since the attach
	e.svc.fpHookMu.Unlock()
	e.svc.AttachPluginDetectors(fx.host)
	if o := e.svc.pluginHookHealthOf(trDefaultOrg, trDetProducer); o != fpOutcomeTimeout {
		t.Fatalf("a respawn inside the same host is not a reset: the per-org record stands, got %s", fpOutcomeName(o))
	}
	// A NEW HOST is the first reset moment: a load or a reload starts the
	// plugin's records over
	loadPlugins(t, e.svc, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary"})
	if o, tracked := e.svc.pluginHealthTracked(trDefaultOrg, trDetProducer); tracked && o != fpOutcomeOK {
		t.Fatalf("a new host starts the plugin's records over, got %s", fpOutcomeName(o))
	}
	if o := e.svc.hookHealthOf(trDetProducer); o != fpOutcomeOK {
		t.Fatalf("the producer-keyed record reads ok across the reset, got %s", fpOutcomeName(o))
	}
	e.svc.setPluginHookHealth(trDefaultOrg, trDetProducer, fpOutcomeTimeout)
	// an attach with the producer GONE deletes its record; the JS row's stays
	e.svc.AttachPluginDetectors(nil)
	if o := e.svc.pluginHookHealthOf(trDefaultOrg, trDetProducer); o != fpOutcomeOK {
		t.Fatalf("a producer the new set no longer carries is deleted (untracked reads ok), got %s", fpOutcomeName(o))
	}
	if o := e.svc.hookHealthOf("det_00000000000000000000000001"); o != fpOutcomeError {
		t.Fatalf("the JS row's outcome must survive the unwire, got %s", fpOutcomeName(o))
	}
}

// TestPluginDeterminismProbeRejectsNondeterministicAnswers — F3 at the
// triage side: the probe runs on the first batch after spawn; a plugin
// answering a counter-suffixed Key for the same request is rejected
// (error nondeterministic, nothing stored, the breaker counts).
func TestPluginDeterminismProbeRejectsNondeterministicAnswers(t *testing.T) {
	e := newTypedEnv(t)
	startPlugins(t, e.svc, false, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary", mode: "nondeterministic"})
	e.setPolicy(t, "p1", pluginPolicy(""))
	e.seedResultFull(t, "nd1", "ndc1", "failed", "boom nondet", "at Nondet.Code (n.ts:1)")
	e.poll(t)
	if rows := e.asyncRows(t, "nd1"); len(rows) != 0 {
		t.Fatalf("a nondeterministic plugin's answers must store nothing, got %+v", rows)
	}
	if o := e.svc.pluginHookHealthOf(trDefaultOrg, trDetProducer); o != fpOutcomeError {
		t.Fatalf("the probe's rejection records error, got %s", fpOutcomeName(o))
	}
	if c, _ := e.breakerOf(trDefaultOrg, trDetProducer); c != 1 {
		t.Fatalf("the breaker counts the rejection, got consecutive=%d", c)
	}
}

// oneGroup builds a one-member group of the test plugin for direct
// calls (the cadence and lock tests).
func oneGroup(resultID, message string) *pluginGroup {
	return oneGroupIn(trDefaultOrg, "p1", resultID, message)
}

// oneGroupIn is oneGroup under another org and project.
func oneGroupIn(org, project, resultID, message string) *pluginGroup {
	members := []pluginGroupMember{{req: FingerprintRequest{ResultID: resultID, ProjectID: project, Status: "failed", Message: message},
		project: project, enabled: map[string]bool{trDetType: true}}}
	return &pluginGroup{org: org, pluginID: trDetPlugin, producer: trDetProducer, detector: "failing-file", generation: "1",
		config: json.RawMessage(`{}`), cfgHash: canonicalConfigHash(json.RawMessage(`{}`)), members: members}
}

// seedUntilHead ticks the seed job until the given type's unit is at
// the queue's head (a non-stock project queues its WINDOW units ahead
// of its plugin unit).
func (e *seedEnv) seedUntilHead(t *testing.T, fpType string) {
	t.Helper()
	for i := 0; i < 8; i++ {
		e.svc.seedState.mu.Lock()
		head := ""
		if len(e.svc.seedState.pending) > 0 {
			head = e.svc.seedState.pending[0].fpType
		}
		e.svc.seedState.mu.Unlock()
		if head == fpType {
			return
		}
		e.seedTick(t)
	}
	t.Fatalf("the %s unit never reached the queue's head", fpType)
}

// readLines answers a file's non-empty lines.
func readLines(t *testing.T, path string) []string {
	t.Helper()
	raw, err := os.ReadFile(path) //nolint:gosec // G304: the plugin's request log: a t.TempDir child with a constant name at every call (reqs.log, own.log, other.log) (fix-lint-gosec, R-LG-4)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, l := range strings.Split(string(raw), "\n") {
		if l != "" {
			out = append(out, l)
		}
	}
	return out
}

// TestPluginDeterminismProbeCadence — a deterministic plugin pays one
// small call per 16 batches (spec: "A deterministic plugin pays one
// small call"): the probe ran on the first and the sixteenth served
// batch only, and no batch was rejected.
func TestPluginDeterminismProbeCadence(t *testing.T) {
	e := newTypedEnv(t)
	log := t.TempDir() + "/reqs.log"
	startPlugins(t, e.svc, false, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary",
		env: map[string]string{"TESTPLUGIN_DETECT_REQUEST_LOG": log}})
	for i := 0; i < 20; i++ {
		res := e.svc.pluginDetectGroup(context.Background(), oneGroup("x", "m"), e.svc.newPluginBatch())
		if !res.served || res.err != nil {
			t.Fatalf("batch %d: served=%v err=%v why=%s", i+1, res.served, res.err, res.why)
		}
	}
	// every detect call the plugin saw (the group's and the probe's)
	calls := readLines(t, log)
	if len(calls) != 22 {
		t.Fatalf("20 served batches + 2 probes (the first and the sixteenth) = 22 detect calls, got %d", len(calls))
	}
	// the probe's call is the SECOND of batches 1 and 16: a shuffled,
	// re-indexed sample of at most 8 — here the one request
	var probe map[string]any
	if err := json.Unmarshal([]byte(calls[1]), &probe); err != nil {
		t.Fatal(err)
	}
	if reqs := probe["requests"].([]any); len(reqs) != 1 || reqs[0].(map[string]any)["i"].(float64) != 0 {
		t.Fatalf("the probe re-sends the group's sample re-indexed from 0: %v", probe["requests"])
	}
	if o := e.svc.pluginHookHealthOf(trDefaultOrg, trDetProducer); o != fpOutcomeOK {
		t.Fatalf("a deterministic plugin is never rejected, got %s", fpOutcomeName(o))
	}
}

// countLines answers a file's non-empty line count (0 when absent).
func countLines(path string) int {
	raw, err := os.ReadFile(path) //nolint:gosec // G304: the plugin's request log: a t.TempDir child with a constant name at every call (reqs.log, own.log, other.log) (fix-lint-gosec, R-LG-4)
	if err != nil {
		return 0
	}
	n := 0
	for _, l := range strings.Split(string(raw), "\n") {
		if l != "" {
			n++
		}
	}
	return n
}

// TestPluginGroupsPerOrgDetectorGenerationAndConfig — the grouping law
// (design 4.1): two projects of one org with the same resolved config
// ride ONE call; a different resolved config splits them into two.
func TestPluginGroupsPerOrgDetectorGenerationAndConfig(t *testing.T) {
	e := newTypedEnv(t)
	log := t.TempDir() + "/reqs.log"
	startPlugins(t, e.svc, false, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary", env: map[string]string{
		"TESTPLUGIN_DETECT_REQUEST_LOG": log,
		"TESTPLUGIN_DETECTOR_SCHEMA":    `{"type":"object","properties":{"salt":{"type":"string"}}}`,
	}})
	e.addProjectIn(t, "pb", trDefaultOrg, "")
	e.setPolicy(t, "p1", pluginPolicy(""))
	e.setPolicy(t, "pb", pluginPolicy(""))
	e.seedResultInOrg(t, "p1", "l1", "gc1", "gcc1", "failed", "boom shared one", "at Gc.Code (g.ts:1)")
	e.seedResultInOrg(t, "pb", "l1", "gc2", "gcc2", "failed", "boom shared two", "at Gc.Code (g.ts:2)")
	e.poll(t)
	calls := readLines(t, log)
	// the same resolved config: ONE call carrying both (plus the org's
	// first-batch probe, the same two requests re-indexed)
	if len(calls) != 2 {
		t.Fatalf("one shared call plus its first-batch probe, got %d: %v", len(calls), calls)
	}
	for _, c := range calls {
		if !strings.Contains(c, "boom shared one") || !strings.Contains(c, "boom shared two") {
			t.Fatalf("both projects' failures ride one call: %s", c)
		}
	}
	// a different resolved config for pb: two calls, one project each
	key := plugin.DetectorConfigKey(trDetPlugin, "failing-file")
	e.setPolicy(t, "pb", pluginPolicy(`,"detectors":{"`+key+`":{"salt":"b"}}`))
	before := len(calls)
	e.seedResultInOrg(t, "p1", "l1", "gc3", "gcc3", "failed", "boom split one", "at Gc.Code (g.ts:3)")
	e.seedResultInOrg(t, "pb", "l1", "gc4", "gcc4", "failed", "boom split two", "at Gc.Code (g.ts:4)")
	e.poll(t)
	calls = readLines(t, log)[before:]
	if len(calls) != 2 {
		t.Fatalf("a different resolved config splits the groups into two calls, got %d: %v", len(calls), calls)
	}
	one := strings.Contains(calls[0], "boom split one") || strings.Contains(calls[1], "boom split one")
	two := strings.Contains(calls[0], "boom split two") || strings.Contains(calls[1], "boom split two")
	split := (strings.Contains(calls[0], "boom split one") && strings.Contains(calls[1], "boom split two")) ||
		(strings.Contains(calls[0], "boom split two") && strings.Contains(calls[1], "boom split one"))
	if !one || !two || !split {
		t.Fatalf("each call carries exactly one project's failure: %v", calls)
	}
	for _, c := range calls {
		var req struct {
			Config map[string]string `json:"config"`
		}
		if err := json.Unmarshal([]byte(c), &req); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(c, "boom split two") && req.Config["salt"] != "b" {
			t.Fatalf("pb's group carries ITS resolved config: %s", c)
		}
		if strings.Contains(c, "boom split one") && len(req.Config) != 0 {
			t.Fatalf("p1's group carries the empty config: %s", c)
		}
	}
}

// TestPluginSeedJobReachesOnlyTheOwningDetector — the seed job's
// isolation (spec: "The seed job reaches only the owning detector"): a
// project newly enables plugin:failing-file while another plugin
// acme.other is attached and running; only failing-file's detector
// receives the project's failures, acme.other receives none.
func TestPluginSeedJobReachesOnlyTheOwningDetector(t *testing.T) {
	e := newSeedEnv(t)
	otherLog := t.TempDir() + "/other.log"
	ownLog := t.TempDir() + "/own.log"
	startPlugins(t, e.svc, false,
		triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary", env: map[string]string{"TESTPLUGIN_DETECT_REQUEST_LOG": ownLog}},
		triagePlugin{id: "acme.other", slug: "other-shape", role: "primary", env: map[string]string{"TESTPLUGIN_DETECT_REQUEST_LOG": otherLog}})
	e.seedFew(t, 3)
	e.setPolicy(t, "p1", pluginPolicy(""))
	e.seedDiscoverOnly(t)
	if !e.svc.seedHasPending() {
		t.Fatal("the enable must discover a pending unit")
	}
	e.seedDrain(t)
	if n := countLines(ownLog); n == 0 {
		t.Fatal("the owning detector must receive the project's failures")
	}
	if n := countLines(otherLog); n != 0 {
		t.Fatalf("acme.other must receive NONE of the project's failures, got %d calls", n)
	}
	if got := e.countFacts(t, trDetType); got != 3 {
		t.Fatalf("the window's three failures seed under the plugin type, got %d", got)
	}
}

// TestPluginSeedChunkDefersBehindTheConsumersLock — the deferred-chunk
// oracle (design 4.1, SPOT 1): the pass stores chunk 1, then chunk 2
// finds the consumer holding the plugin's in-flight lock: the pass
// stops WITHOUT the completion marker, records no outcome and logs no
// failure (the tick answers nil); the next tick completes the unit.
func TestPluginSeedChunkDefersBehindTheConsumersLock(t *testing.T) {
	e := newSeedEnv(t)
	ctx := context.Background()
	log := t.TempDir() + "/reqs.log"
	startPlugins(t, e.svc, false, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary", mode: "slow",
		timeout: 2 * time.Second, env: map[string]string{"TESTPLUGIN_DETECT_DELAY_MS": "300", "TESTPLUGIN_DETECT_REQUEST_LOG": log}})
	e.seedMany(t, SeedChunk+100)
	e.setPolicy(t, "p1", pluginPolicy(""))
	e.seedDiscoverOnly(t)
	if !e.svc.seedHasPending() {
		t.Fatal("the enable must discover a pending unit")
	}
	// the window units (top, bottom) queue ahead of the plugin's: tick
	// them through until the plugin unit is at the head
	e.seedUntilHead(t, trDetType)
	// the consumer's stand-in: as soon as chunk 1's call is on the wire,
	// queue behind the bridge's lock and HOLD it (the mutex hands off to
	// the starved waiter when the bridge releases after chunk 1's probe)
	lock := e.svc.pluginFlightLock(trDetPlugin)
	held := make(chan struct{})
	go func() {
		deadline := time.Now().Add(10 * time.Second)
		for countLines(log) == 0 && time.Now().Before(deadline) {
			time.Sleep(2 * time.Millisecond)
		}
		lock.Lock()
		close(held)
	}()
	before := e.svc.pluginHookHealthOf(trDefaultOrg, trDetProducer)
	if err := e.svc.seedSweepTick(ctx); err != nil {
		t.Fatalf("a deferral is quiet: the tick answers nil, got %v", err)
	}
	<-held
	if got := e.countFacts(t, trDetType); got != SeedChunk {
		t.Fatalf("chunk 1 must store before the deferral, got %d facts", got)
	}
	if m := e.svc.readSeedMarker(ctx, "p1", trDetType); m.CompletedAt != 0 {
		t.Fatalf("the completion marker must stay ABSENT over the skipped chunk, got %+v", m)
	}
	if !e.svc.seedHasPending() {
		t.Fatal("the unit must stay pending (re-queued at the tail)")
	}
	if after := e.svc.pluginHookHealthOf(trDefaultOrg, trDetProducer); after != before && after != fpOutcomeOK {
		t.Fatalf("a deferral records NO outcome: before %s after %s", fpOutcomeName(before), fpOutcomeName(after))
	}
	if c, open := e.breakerOf(trDefaultOrg, trDetProducer); c != 0 || open {
		t.Fatalf("a deferral trips no breaker: consecutive=%d open=%v", c, open)
	}
	// the lock released: the next tick completes the unit and the marker lands
	lock.Unlock()
	e.seedTick(t)
	if got := e.countFacts(t, trDetType); got != SeedChunk+100 {
		t.Fatalf("the next tick completes the unit, got %d facts", got)
	}
	if m := e.svc.readSeedMarker(ctx, "p1", trDetType); m.CompletedAt == 0 || m.FPGen != trDetProducer+"@p1.g0" {
		t.Fatalf("the completion marker lands under the plugin's generation leg (the producer ahead of it), got %+v", m)
	}
}

// TestPluginNoPileUpOnASlowPlugin — the spec's "No pile-up on a slow
// plugin": the first call is abandoned at its deadline and two more
// groups wait for it: both are skipped without being sent, record no
// outcome, leave their orgs' breakers closed, and the host's hang
// streak rises by exactly one.
func TestPluginNoPileUpOnASlowPlugin(t *testing.T) {
	e := newTypedEnv(t)
	log := t.TempDir() + "/reqs.log"
	e.svc.pluginCallUnitOverride = 300 * time.Millisecond
	fx := startPlugins(t, e.svc, false, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary", mode: "hang",
		timeout: 300 * time.Millisecond, env: map[string]string{"TESTPLUGIN_DETECT_REQUEST_LOG": log}})
	orgs := []string{trDefaultOrg, "org_00000000000000000000000002", "org_00000000000000000000000003"}
	for i, org := range orgs[1:] {
		e.addOrg(t, org)
		p := fmt.Sprintf("pn%d", i+2)
		e.addProjectIn(t, p, org, "")
		e.setPolicy(t, p, pluginPolicy(""))
		e.seedResultInOrg(t, p, "l1", fmt.Sprintf("pn%d", i+2), fmt.Sprintf("pnc%d", i+2), "failed", fmt.Sprintf("boom pile %d", i+2), "at Pile.Code (p.ts:1)")
	}
	e.setPolicy(t, "p1", pluginPolicy(""))
	e.seedResultFull(t, "pn1", "pnc1", "failed", "boom pile 1", "at Pile.Code (p.ts:1)")
	e.poll(t)
	if n := countLines(log); n != 1 {
		t.Fatalf("exactly ONE call is sent (the two waiting groups are skipped unsent), got %d", n)
	}
	hangs := 0
	for _, a := range fx.actions() {
		if a == "plugin.timed_out" {
			hangs++
		}
	}
	if hangs != 1 {
		t.Fatalf("the host's hang streak counts the one real hang, got %d timeout audits", hangs)
	}
	served := 0
	for i, org := range orgs {
		_, tracked := e.svc.pluginHealthTracked(org, trDetProducer)
		if tracked {
			served++
		}
		// the first org in start order is the one served (its hang is the
		// real one); the two queued behind it record nothing and never count
		if i > 0 && tracked {
			t.Fatalf("a group queued behind the hang is skipped unsent (%s recorded an outcome)", org)
		}
		if i > 0 {
			if c, open := e.breakerOf(org, trDetProducer); c != 0 || open {
				t.Fatalf("no breaker counts a skipped group (%s: consecutive=%d open=%v)", org, c, open)
			}
		}
	}
	if served != 1 {
		t.Fatalf("exactly one org records an outcome, got %d", served)
	}
}

// TestPluginPerOrgBreakerAndHealthIndependence — one org's failing
// group never trips another's circuit or health (design 5.5): org A's
// producer fails past the threshold, org B's group answers; A's
// circuit opens and B's stays closed, and B's results classify under
// B's own health record, not A's.
func TestPluginPerOrgBreakerAndHealthIndependence(t *testing.T) {
	e := newTypedEnv(t)
	ctx := context.Background()
	orgB := "org_00000000000000000000000002"
	e.addOrg(t, orgB)
	e.addProjectIn(t, "pb", orgB, "")
	startPlugins(t, e.svc, false, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary"})
	e.setPolicy(t, "p1", pluginPolicy(""))
	e.setPolicy(t, "pb", pluginPolicy(""))
	// org A: failing groups recorded through the bridge's own writer
	for i := 0; i < e.svc.cfg.DetectorBreakerThreshold; i++ {
		e.svc.recordPluginOutcome(ctx, trDefaultOrg, trDetProducer, fpOutcomeError, "simulated")
	}
	if _, open := e.breakerOf(trDefaultOrg, trDetProducer); !open {
		t.Fatal("org A's circuit must open past the threshold")
	}
	// org B's real group answers ok
	res := e.svc.pluginDetectGroup(ctx, oneGroupIn(orgB, "pb", "ind1", "boom ind"), e.svc.newPluginBatch())
	if res.err != nil || !res.served {
		t.Fatalf("org B's group answers: served=%v err=%v why=%s", res.served, res.err, res.why)
	}
	if c, open := e.breakerOf(orgB, trDetProducer); c != 0 || open {
		t.Fatalf("org B's circuit stays closed, got consecutive=%d open=%v", c, open)
	}
	if o := e.svc.pluginHookHealthOf(orgB, trDetProducer); o != fpOutcomeOK {
		t.Fatalf("org B reads its OWN ok record, got %s", fpOutcomeName(o))
	}
	if o := e.svc.pluginHookHealthOf(trDefaultOrg, trDetProducer); o != fpOutcomeError {
		t.Fatalf("org A's record is still the error, got %s", fpOutcomeName(o))
	}
	// the classifier reads per org: A under its open breaker, B healthy
	e.seedResultInOrg(t, "pb", "l1", "ind1", "indc1", "failed", "boom ind", "at Ind.Code (i.ts:1)")
	clB := e.svc.classifyAsyncSelection(ctx, e.d.Read, orgB, e.svc.fpCfgFor(ctx, e.d.Read, "pb"),
		matchInput{project: "pb", resultID: "ind1", asyncTypes: true}, trDetType)
	if clB.cause != ParkCauseNoFactYet || clB.deterministic {
		t.Fatalf("org B classifies under its own healthy record (no_fact_yet), got %+v", clB)
	}
	clA := e.svc.classifyAsyncSelection(ctx, e.d.Read, trDefaultOrg, e.svc.fpCfgFor(ctx, e.d.Read, "p1"),
		matchInput{project: "p1", resultID: "x", asyncTypes: true}, trDetType)
	if clA.cause != ParkCauseBreaker || !clA.deterministic {
		t.Fatalf("org A classifies under its open breaker, got %+v", clA)
	}
}

// TestPluginSeedMarkerGenerationLeg — the marker goes stale on a
// generation change (design section 9): under an unchanged config hash
// a marker recording ANOTHER generation reads pending and the unit
// re-derives; one recording the described generation reads current.
func TestPluginSeedMarkerGenerationLeg(t *testing.T) {
	e := newSeedEnv(t)
	ctx := context.Background()
	startPlugins(t, e.svc, false, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary",
		env: map[string]string{"TESTPLUGIN_DETECTOR_GENERATION": "2"}})
	e.seedFew(t, 2)
	e.setPolicy(t, "p1", pluginPolicy(""))
	cfg := e.svc.fpCfgFor(ctx, e.d.Read, "p1")
	hash, _ := e.svc.seedWantedConfig(ctx, "p1", trDetType, cfg)
	write := func(fpGen string) {
		t.Helper()
		mj, _ := json.Marshal(seedMarker{ConfigHash: hash, CompletedAt: nowMillis(), Seeded: 2, Scanned: 2, FPGen: fpGen})
		if _, err := e.d.Write.ExecContext(ctx, e.d.Rebind(`INSERT INTO settings (name, value, secret, updated_at, updated_by) VALUES (?, ?, 0, ?, ?)
			ON CONFLICT(name) DO UPDATE SET value = excluded.value`), seedMarkerKey("p1", trDetType), string(mj), nowMillis(), ActorSystem); err != nil {
			t.Fatal(err)
		}
	}
	// the OLD generation under the same config hash: stale, the unit is
	// pending (the rescan is forced: an idle discovery — planes unchanged,
	// queue empty — re-scans nothing, so without it each half below
	// proves nothing; and the probe is the PLUGIN unit's, since the window
	// units of these few results are pending on their own)
	write(trDetProducer + "@p1.g0")
	e.seedRescan(t)
	if !e.seedPendingUnit("p1", trDetType) {
		t.Fatal("a marker recording another generation must read the unit pending (the generation leg)")
	}
	// a marker written BEFORE the leg carried the producer (a bare
	// p<gen>.g<marker>): stale once under the current owner, and the
	// window re-seeds idempotently (the final seam review, finding 3)
	write("p2.g0")
	e.seedRescan(t)
	if !e.seedPendingUnit("p1", trDetType) {
		t.Fatal("a bare generation leg (a pre-leg marker) must read the unit stale once under the current owner")
	}
	// the described generation, the producer ahead: current, the unit is not pending
	write(trDetProducer + "@p2.g0")
	e.seedRescan(t)
	if e.seedPendingUnit("p1", trDetType) {
		t.Fatal("a marker recording the described generation and config reads current")
	}
}

// TestPluginClassifierTableOverTheHostStates — the classification table
// of design 2.1 over the host's real states (task 5): loaded, running
// and described, stopped and config-disabled through the REAL host;
// running-without-a-describe and the conflict rows through a snapshot
// fixture; the unregistered row; a down plugin is OWNED and never reads
// unregistered; the kill-switch and breaker arms are untouched.
func TestPluginClassifierTableOverTheHostStates(t *testing.T) {
	e := newTypedEnv(t)
	ctx := context.Background()
	classify := func(svc *Service, sel string) asyncClass {
		cfg := svc.fpCfgFor(ctx, e.d.Read, "p1")
		return svc.classifyAsyncSelection(ctx, e.d.Read, trDefaultOrg, cfg, matchInput{project: "p1", resultID: "r0", asyncTypes: true}, sel)
	}
	e.setPolicy(t, "p1", pluginPolicy(""))

	// LOADED (manifest validated, never started): owned, producer_down, transient
	fx := loadPlugins(t, e.svc, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary"})
	if cl := classify(e.svc, trDetType); cl.cause != ParkCauseProducerDown || cl.deterministic {
		t.Fatalf("loaded: got %+v, want producer_down/transient", cl)
	}
	// RUNNING and described: the healthy arm (no_fact_yet)
	if err := fx.host.Start(ctx); err != nil {
		t.Fatal(err)
	}
	e.svc.AttachPluginDetectors(fx.host)
	if cl := classify(e.svc, trDetType); cl.cause != ParkCauseNoFactYet || cl.deterministic {
		t.Fatalf("running+described: got %+v, want no_fact_yet/transient", cl)
	}
	// the breaker arm still reads AFTER the state arms (an open circuit
	// is deterministic while the plugin runs)
	e.svc.breakerRecord(ctx, []string{trDefaultOrg}, trDetProducer, fpOutcomeError)
	e.svc.breakerMu.Lock()
	e.svc.breakers[breakKey{org: trDefaultOrg, producer: trDetProducer}].open = true
	e.svc.breakers[breakKey{org: trDefaultOrg, producer: trDetProducer}].lastTripAt = nowMillis()
	e.svc.breakerMu.Unlock()
	if cl := classify(e.svc, trDetType); cl.cause != ParkCauseBreaker || !cl.deterministic {
		t.Fatalf("running with an open breaker: got %+v, want breaker_disabled/deterministic", cl)
	}
	e.svc.breakerClose(ctx, trDefaultOrg, trDetProducer, "test")
	// STOPPED (host unloaded): owned, producer_down, transient — the next host load re-attaches
	fx.host.Stop(ctx)
	if cl := classify(e.svc, trDetType); cl.cause != ParkCauseProducerDown || cl.deterministic {
		t.Fatalf("stopped: got %+v, want producer_down/transient (owned, never unregistered)", cl)
	}
	e.svc.AttachPluginDetectors(nil)

	// DISABLED by config (the operator's switch): plugin_disabled, deterministic
	startPlugins(t, e.svc, false, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary", disabled: true})
	if cl := classify(e.svc, trDetType); cl.cause != ParkCausePluginDisabled || !cl.deterministic {
		t.Fatalf("disabled: got %+v, want plugin_disabled/deterministic", cl)
	}
	e.svc.AttachPluginDetectors(nil)

	// RUNNING WITHOUT A VALID DESCRIBE and the CONFLICT rows: a snapshot fixture
	reg := plugin.DetectorRegistration{PluginID: "fx.one", DetectorID: "d", ProducerID: "fx.one/d", ConfigKey: "p-0123456789abcdef",
		State: plugin.StateRunning, KeyOwner: true, Types: []plugin.DetectorTypeRegistration{{Name: "plugin:fx", Role: "primary", Owner: true, State: plugin.DetectorStateUnavailable}}}
	e.svc.AttachPluginDetectors(&fakePluginHost{snap: &plugin.DetectorSnapshot{Detectors: []plugin.DetectorRegistration{reg}}})
	e.setPolicy(t, "p1", `{"enabled":["plugin:fx","top","bottom"],"primary":"plugin:fx"}`)
	if cl := classify(e.svc, "plugin:fx"); cl.cause != ParkCauseProducerDown || cl.deterministic {
		t.Fatalf("running without a describe: got %+v, want producer_down/transient", cl)
	}
	// a key-collision loser (type owned, key not): conflict — deterministic, the owner's class
	loser := reg
	loser.KeyOwner = false
	loser.Types = []plugin.DetectorTypeRegistration{{Name: "plugin:fx", Role: "primary", Owner: true, State: plugin.DetectorStateConflict}}
	e.svc.AttachPluginDetectors(&fakePluginHost{snap: &plugin.DetectorSnapshot{Detectors: []plugin.DetectorRegistration{loser}}})
	if cl := classify(e.svc, "plugin:fx"); cl.cause != ParkCausePluginDisabled || !cl.deterministic {
		t.Fatalf("conflict: got %+v, want plugin_disabled/deterministic", cl)
	}
	// UNREGISTERED: a type no loaded plugin declares
	e.setPolicy(t, "p1", `{"enabled":["plugin:gone","top","bottom"],"primary":"plugin:gone"}`)
	if cl := classify(e.svc, "plugin:gone"); cl.cause != ParkCauseUnregistered || !cl.deterministic {
		t.Fatalf("unregistered: got %+v, want unregistered/deterministic", cl)
	}
}

// fakePluginHost is a PluginHost over a hand-built snapshot (the rows the
// real double cannot reach: running without a describe, a key collision).
type fakePluginHost struct{ snap *plugin.DetectorSnapshot }

func (f *fakePluginHost) DetectorSnapshot() *plugin.DetectorSnapshot   { return f.snap }
func (f *fakePluginHost) DetectorProviders() []plugin.DetectorProvider { return nil }
func (f *fakePluginHost) SpawnEpoch(string) int64                      { return 1 }

// IsPluginRunning: the double answers running for every id — these
// tests carry no plugin rule rows, so the rules pass's filter never
// reads it; the stub in plugin_rules_test.go answers per id.
func (f *fakePluginHost) IsPluginRunning(string) bool { return true }

// TestPluginAdversaryH1EndStateThreeHangsDisableAndFallBackImmediately
// — H1's end state at the triage side (task 5): three consecutive hangs
// open the host breaker (for every org), the plugin reads `disabled`,
// its type classifies plugin_disabled and the declared fallback
// attaches immediately — no park row, no park hour.
func TestPluginAdversaryH1EndStateThreeHangsDisableAndFallBackImmediately(t *testing.T) {
	e := newTypedEnv(t)
	e.svc.pluginCallUnitOverride = 300 * time.Millisecond
	fx := startPlugins(t, e.svc, false, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary", mode: "hang", timeout: 300 * time.Millisecond})
	e.setPolicy(t, "p1", pluginPolicy(""))
	for i := 1; i <= 2; i++ {
		if fx.state(trDetPlugin) != "running" {
			t.Fatalf("the plugin must still run before hang %d (state %s)", i, fx.state(trDetPlugin))
		}
		e.seedResultFull(t, fmt.Sprintf("h1r%d", i), fmt.Sprintf("h1c%d", i), "failed", fmt.Sprintf("boom h1 %d", i), "at H1.Code (h.ts:1)")
		e.poll(t)
		if e.parkCountOf(t, fmt.Sprintf("h1r%d", i)) == 0 {
			t.Fatalf("hang %d: the result parks transiently (a timeout is transient)", i)
		}
		if e.resultDefect(t, fmt.Sprintf("h1r%d", i)) != "" {
			t.Fatalf("hang %d: no attach while the cause is transient", i)
		}
	}
	// THE THIRD HANG opens the host breaker for every org: the plugin is
	// disabled by the time its own result classifies — the end state
	e.seedResultFull(t, "h1r3", "h1c3", "failed", "boom h1 3", "at H1.Code (h.ts:1)")
	e.poll(t)
	fx.waitState(t, trDetPlugin, "disabled", "three consecutive hangs to open the host breaker")
	if got := e.parkCountOf(t, "h1r3"); got != 0 {
		t.Fatalf("the third hang's own result already reads deterministic: no park row, got %d", got)
	}
	// the fourth failure: deterministic — the fallback at once, no park
	e.seedResultFull(t, "h1r4", "h1c4", "failed", "boom h1 4", "at H1.Code (h.ts:1)")
	e.poll(t)
	if got := e.parkCountOf(t, "h1r4"); got != 0 {
		t.Fatalf("a disabled plugin is deterministic: no park row, got %d", got)
	}
	sg := e.openSuggestionOf(t, "p1", FPTypeTop)
	if sg == nil {
		t.Fatal("the immediate fallback mints the queue row under the declared fallback (top)")
	}
	if cl := e.classifyWith(t, trDefaultOrg, "h1r4", trDetType); cl.cause != ParkCausePluginDisabled || !cl.deterministic {
		t.Fatalf("the type classifies plugin_disabled/deterministic, got %+v", cl)
	}
}

// parkCountOf answers a result's park rows.
func (e *typedEnv) parkCountOf(t *testing.T, resultID string) int64 {
	t.Helper()
	return e.count(t, `SELECT COUNT(*) FROM result_fp_parks WHERE result_id = '`+resultID+`'`)
}
