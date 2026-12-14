package triage

// plugindetector_adversary_test.go — THE ORACLE FIRST (openspec
// add-detector-plugin-protocol, task 1, ZONE T): the rows of design
// section 5's adversarial table that need the consumer, the park or the
// group's enabled set — H7, H8, H9, F2, G8, G12 — each named by its row
// id and driven against the REAL test plugin process through the real
// host and the consumer's own poll. No test here is skipped.

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

// twoPluginWorld starts a hung (or slow) plugin and a healthy one under
// distinct type names and answers the fixture.
func twoPluginWorld(t *testing.T, e *typedEnv, badMode string, badTimeout, callUnit time.Duration, badExtra map[string]string) *pluginFixture {
	t.Helper()
	e.svc.pluginCallUnitOverride = callUnit
	bad := triagePlugin{id: "testorama.bad", slug: "bad-shape", role: "primary", mode: badMode, timeout: badTimeout, env: badExtra}
	good := triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary",
		env: map[string]string{"TESTPLUGIN_DETECT_REQUEST_LOG": t.TempDir() + "/good.log"}}
	return startPlugins(t, e.svc, false, bad, good)
}

// bothTypesPolicy enables both plugin types with the healthy one primary.
func bothTypesPolicy() string {
	return `{"enabled":["plugin:bad-shape","` + trDetType + `","top","bottom"],"primary":"` + trDetType + `","fallback":"top"}`
}

// TestPluginAdversaryH7HungPluginBesideAHealthyOne — the healthy
// plugin's facts store on time (the concurrency law); the batch takes
// no longer than the hung plugin's own call budget; the builtin heal is
// never blocked.
func TestPluginAdversaryH7HungPluginBesideAHealthyOne(t *testing.T) {
	e := newTypedEnv(t)
	twoPluginWorld(t, e, "hang", 400*time.Millisecond, 400*time.Millisecond, nil)
	e.setPolicy(t, "p1", bothTypesPolicy())
	start := time.Now()
	e.seedResultFull(t, "h7a", "h7c", "failed", "boom h7", "at H7.Code (h.ts:1)")
	e.poll(t)
	elapsed := time.Since(start)
	if rows := e.asyncRows(t, "h7a"); len(rows) != 1 || rows[0].detectorID != trDetProducer {
		t.Fatalf("the healthy plugin's fact must store beside the hung one, got %+v", rows)
	}
	if elapsed > 3*time.Second {
		t.Fatalf("one consumer batch must take the slowest plugin's call, not the sum: took %s", elapsed)
	}
	if facts := e.factsOf(t, "h7a"); len(facts) != len(activeFloorOf(t, e.svc, "p1"))+1 {
		t.Fatalf("the builtin heal must not be delayed (the sync floor + the healthy fact), got %d types", len(facts))
	}
	// the hung plugin's own record: a timeout for its org, nothing stored
	if o := e.svc.pluginHookHealthOf(trDefaultOrg, "testorama.bad/bad-shape"); o != fpOutcomeTimeout {
		t.Fatalf("the hung plugin's group records timeout, got %s", fpOutcomeName(o))
	}
	if rows := e.asyncRows(t, "h7a"); len(rows) != 1 {
		t.Fatalf("the hung plugin stores nothing, got %+v", rows)
	}
}

// TestPluginAdversaryH8QueuedGroupSkippedBehindAHang — org A's group
// hangs the plugin; org B's group queued behind it is SKIPPED by
// scheduling: records NO outcome, org B's breaker stays closed, B's
// result parks transient; the next batch serves B first (rotation);
// only org A's breaker counts the hang.
func TestPluginAdversaryH8QueuedGroupSkippedBehindAHang(t *testing.T) {
	e := newTypedEnv(t)
	ctx := context.Background()
	orgB := "org_00000000000000000000000002"
	e.addOrg(t, orgB)
	e.addProjectIn(t, "pa", trDefaultOrg, "")
	e.addProjectIn(t, "pb", orgB, "")
	log := t.TempDir() + "/reqs.log"
	e.svc.pluginCallUnitOverride = 400 * time.Millisecond
	startPlugins(t, e.svc, false, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary", mode: "hang",
		timeout: 400 * time.Millisecond, env: map[string]string{"TESTPLUGIN_DETECT_REQUEST_LOG": log}})
	e.setPolicy(t, "pa", pluginPolicy(""))
	e.setPolicy(t, "pb", pluginPolicy(""))
	e.seedResultInOrg(t, "pa", "l1", "h8a", "h8ac", "failed", "boom org a", "at H8.Code (h.ts:1)")
	e.seedResultInOrg(t, "pb", "l1", "h8b", "h8bc", "failed", "boom org b", "at H8.Code (h.ts:2)")
	e.poll(t)
	// org A's breaker counts the one real hang (a TIMEOUT: the abandoned
	// mark that skips B); org B's records nothing
	if o := e.svc.pluginHookHealthOf(trDefaultOrg, trDetProducer); o != fpOutcomeTimeout {
		t.Fatalf("org A's group records the hang as a timeout, got %s", fpOutcomeName(o))
	}
	if c, _ := e.breakerOf(trDefaultOrg, trDetProducer); c != 1 {
		t.Fatalf("org A's breaker counts the hang, got consecutive=%d", c)
	}
	if c, open := e.breakerOf(orgB, trDetProducer); c != 0 || open {
		t.Fatalf("org B's breaker must stay closed and uncounted, got consecutive=%d open=%v", c, open)
	}
	if o, tracked := e.svc.pluginHealthTracked(orgB, trDetProducer); tracked {
		e.svc.fpHookMu.RLock()
		t.Fatalf("a skipped group records NO outcome: org B must be untracked (B reads %s; map=%v; calls=%v)", fpOutcomeName(o), e.svc.fpPluginHealth, readLines(t, log))
	}
	// both results park transiently (A under the timeout kind, B under
	// no_fact_yet), neither attaches
	for _, r := range []struct{ res, org string }{{"h8a", trDefaultOrg}, {"h8b", orgB}} {
		var cause string
		if err := e.d.Read.QueryRowContext(ctx, `SELECT cause FROM result_fp_parks WHERE result_id = ?`, r.res).Scan(&cause); err != nil {
			t.Fatalf("%s must park: %v", r.res, err)
		}
		if cause != ParkCauseTimeout && cause != ParkCauseNoFactYet {
			t.Fatalf("%s parks under a transient cause, got %q", r.res, cause)
		}
		if d := e.resultDefect(t, r.res); d != "" {
			t.Fatalf("%s must not attach while its producer is transiently unavailable, attached %s", r.res, d)
		}
	}
	if calls := readLines(t, log); len(calls) != 1 || !strings.Contains(calls[0], "boom org a") {
		t.Fatalf("batch 1 sends ONLY org A's group (B is skipped behind the hang): %v", calls)
	}
	// THE NEXT BATCH SERVES B FIRST (the rotating start order): a new
	// failure per org; the first call of batch 2 carries org B's text
	e.seedResultInOrg(t, "pa", "l1", "h8a2", "h8a2c", "failed", "boom org a again", "at H8.Code (h.ts:1)")
	e.seedResultInOrg(t, "pb", "l1", "h8b2", "h8b2c", "failed", "boom org b again", "at H8.Code (h.ts:2)")
	e.poll(t)
	calls := readLines(t, log)
	if len(calls) != 2 || !strings.Contains(calls[1], "boom org b again") || strings.Contains(calls[1], "boom org a again") {
		t.Fatalf("batch 2 must start at the skipped org B and skip A behind B's hang: %v", calls)
	}
}

// pluginHealthTracked answers whether an (org, producer) record exists.
func (s *Service) pluginHealthTracked(org, producer string) (fpOutcome, bool) {
	s.fpHookMu.RLock()
	defer s.fpHookMu.RUnlock()
	o, ok := s.fpPluginHealth[pluginHealthKey{org: org, producer: producer}]
	return o, ok
}

// TestPluginAdversaryH9TenOrgsUnderTheCap — ten orgs each with a group
// whose call takes a noticeable time against a per-plugin cap of three
// call budgets: the orgs beyond the cap are skipped with no outcome and
// no breaker count, the next batch starts where the last stopped, and
// across batches every org is served with every breaker closed.
func TestPluginAdversaryH9TenOrgsUnderTheCap(t *testing.T) {
	e := newTypedEnv(t)
	const orgs = 10
	// the unit mirrors the plugin's call budget: three units per batch
	e.svc.pluginCallUnitOverride = 450 * time.Millisecond
	log := t.TempDir() + "/reqs.log"
	startPlugins(t, e.svc, false, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary", mode: "slow",
		timeout: 2 * time.Second, env: map[string]string{"TESTPLUGIN_DETECT_DELAY_MS": "300", "TESTPLUGIN_DETECT_REQUEST_LOG": log}})
	orgIDs := []string{trDefaultOrg}
	for i := 1; i < orgs; i++ {
		id := fmt.Sprintf("org_00000000000000000000000%02d", i+1)
		e.addOrg(t, id)
		orgIDs = append(orgIDs, id)
	}
	for i, id := range orgIDs {
		e.addProjectIn(t, fmt.Sprintf("p%02d", i), id, "")
		e.setPolicy(t, fmt.Sprintf("p%02d", i), pluginPolicy(""))
		e.seedResultInOrg(t, fmt.Sprintf("p%02d", i), "l1", fmt.Sprintf("h9r%02d", i), fmt.Sprintf("h9c%02d", i), "failed", fmt.Sprintf("boom org %02d", i), "at H9.Code (h.ts:1)")
	}
	// batch 1: the first served batch of each (org, producer) probes too,
	// so each served org spends two calls; the cap admits two orgs
	e.poll(t)
	served, skipped := 0, 0
	for _, id := range orgIDs {
		if _, tracked := e.svc.pluginHealthTracked(id, trDetProducer); tracked {
			served++
		} else {
			skipped++
		}
		if c, open := e.breakerOf(id, trDetProducer); c != 0 || open {
			t.Fatalf("no org's breaker may count a healthy or a skipped group (%s: consecutive=%d open=%v)", id, c, open)
		}
	}
	if served == 0 || served >= orgs {
		t.Fatalf("batch 1 must serve some orgs and skip the rest, served=%d skipped=%d", served, skipped)
	}
	firstBatchCalls := len(readLines(t, log))
	// the next batches start where the last stopped: every org served
	// within a few batches, every breaker closed
	for batch := 0; batch < 8; batch++ {
		if served == orgs {
			break
		}
		e.poll(t)
		served = 0
		for _, id := range orgIDs {
			if o, tracked := e.svc.pluginHealthTracked(id, trDetProducer); tracked && o == fpOutcomeOK {
				served++
			}
		}
	}
	if served != orgs {
		t.Fatalf("every org must be served across a few batches, served=%d of %d", served, orgs)
	}
	for _, id := range orgIDs {
		if c, open := e.breakerOf(id, trDetProducer); c != 0 || open {
			t.Fatalf("every breaker must stay closed (%s: consecutive=%d open=%v)", id, c, open)
		}
	}
	_ = firstBatchCalls
	// and every org's fact stored under its own result
	for i := range orgIDs {
		if rows := e.asyncRows(t, fmt.Sprintf("h9r%02d", i)); len(rows) != 1 {
			t.Fatalf("org %d's fact must store once served, got %+v", i, rows)
		}
	}
}

// TestPluginAdversaryF2UpAndDownAcrossBatches — a plugin that crashes
// mid-detect on every call: each batch records its own outcome (error),
// every result parks transiently with no attach, no fallback attach
// lands while the cause is transient, and the host breaker's third
// consecutive crash ends the flapping deterministically (then, and only
// then, the fallback resolves — a deterministic cause, never a park
// hour). The park rows never exceed the three-attempt bound.
func TestPluginAdversaryF2UpAndDownAcrossBatches(t *testing.T) {
	e := newTypedEnv(t)
	ctx := context.Background()
	fx := startPlugins(t, e.svc, false, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary", mode: "crash"})
	e.setPolicy(t, "p1", pluginPolicy(""))
	for i := 1; i <= 3; i++ {
		if fx.state(trDetPlugin) != "running" {
			fx.waitState(t, trDetPlugin, "running", "the plugin to come back before the next batch")
		}
		e.seedResultFull(t, fmt.Sprintf("f2r%d", i), fmt.Sprintf("f2c%d", i), "failed", fmt.Sprintf("boom f2 %d", i), "at F2.Code (f.ts:1)")
		e.poll(t)
		if o := e.svc.pluginHookHealthOf(trDefaultOrg, trDetProducer); o != fpOutcomeError {
			t.Fatalf("batch %d must record its own error outcome, got %s", i, fpOutcomeName(o))
		}
	}
	if c, _ := e.breakerOf(trDefaultOrg, trDetProducer); c != 3 {
		t.Fatalf("three failing batches count three, got consecutive=%d", c)
	}
	// the host's breaker disabled the plugin on the third consecutive
	// crash: the cause is now DETERMINISTIC (plugin_disabled)
	fx.waitState(t, trDetPlugin, "disabled", "the host breaker to disable the crash-looping plugin")
	// the first two batches parked their results transiently (the plugin
	// was back up and failing: producer_down), attempts bounded, no attach
	for i := 1; i <= 2; i++ {
		res := fmt.Sprintf("f2r%d", i)
		var attempts int
		if err := e.d.Read.QueryRowContext(ctx, `SELECT attempts FROM result_fp_parks WHERE result_id = ?`, res).Scan(&attempts); err != nil {
			t.Fatalf("%s must have parked transiently: %v", res, err)
		}
		if attempts > parkMaxAttempts {
			t.Fatalf("park attempts stay bounded (<= %d), got %d", parkMaxAttempts, attempts)
		}
		if d := e.resultDefect(t, res); d != "" {
			t.Fatalf("no attach under a transient cause: result %d attached to %s", i, d)
		}
	}
	// the THIRD crash opened the host breaker: whether its own result
	// classified just before (transient, parked) or just after
	// (deterministic, the fallback) is the race of one millisecond —
	// either way nothing attached under the PLUGIN type, and no result
	// is attached at all unless the deterministic fallback minted it
	for i := 1; i <= 3; i++ {
		if rows := e.asyncRows(t, fmt.Sprintf("f2r%d", i)); len(rows) != 0 {
			t.Fatalf("a crashing plugin stores nothing, result %d got %+v", i, rows)
		}
	}
	// NOW deterministic: the sweep resolves the parked results under the
	// declared fallback (the plugin_disabled cause, no park hour) — the
	// classification reads the disabled plugin through the bridge
	e.seedResultFull(t, "f2r4", "f2c4", "failed", "boom f2 4", "at F2.Code (f.ts:1)")
	e.poll(t)
	if got := e.count(t, `SELECT COUNT(*) FROM result_fp_parks WHERE result_id = 'f2r4' AND fp_type = '`+trDetType+`'`); got != 0 {
		t.Fatalf("a disabled plugin is deterministic: no park row, got %d", got)
	}
	sg := e.openSuggestionOf(t, "p1", FPTypeTop)
	if sg == nil {
		t.Fatal("the deterministic fallback mints the queue row under the declared fallback (top)")
	}
	if cl := e.classifyWith(t, trDefaultOrg, "f2r4", trDetType); cl.cause != ParkCausePluginDisabled || !cl.deterministic {
		t.Fatalf("the disabled plugin classifies plugin_disabled/deterministic, got %+v", cl)
	}
}

// classifyWith classifies one result's selection under one org.
func (e *typedEnv) classifyWith(t *testing.T, org, resultID, sel string) asyncClass {
	t.Helper()
	ctx := context.Background()
	cfg := e.svc.fpCfgFor(ctx, e.d.Read, "p1")
	return e.svc.classifyAsyncSelection(ctx, e.d.Read, org, cfg, matchInput{project: "p1", resultID: resultID, asyncTypes: true}, sel)
}

// TestPluginAdversaryG8NotEnabledFactDropped — a fact of a type the
// result's project did not enable drops (data the policy did not ask
// for); a group whose every answered fact was dropped is an ERROR (G10
// after G8), never a decline; a project that enables nothing of the
// plugin never reaches it at all.
func TestPluginAdversaryG8NotEnabledFactDropped(t *testing.T) {
	e := newTypedEnv(t)
	ctx := context.Background()
	log := t.TempDir() + "/reqs.log"
	startPlugins(t, e.svc, false, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary",
		env: map[string]string{"TESTPLUGIN_DETECT_REQUEST_LOG": log}})
	// the REAL plugin's answer for a member whose enabled set lacks the
	// answered type (the policy did not ask for it): the fact drops, and
	// since it was the only answer the group reads error, not a decline
	g := oneGroup("g8r1", "boom g8")
	g.members[0].enabled = map[string]bool{"top": true}
	res := e.svc.pluginDetectGroup(ctx, g, e.svc.newPluginBatch())
	if !res.served {
		t.Fatalf("the call must be sent (served=false why=%s)", res.why)
	}
	if res.err == nil || len(res.facts) != 0 {
		t.Fatalf("a not-enabled fact drops and the group reads error (every answered fact invalid), got facts=%+v err=%v", res.facts, res.err)
	}
	if o := e.svc.pluginHookHealthOf(trDefaultOrg, trDetProducer); o != fpOutcomeError {
		t.Fatalf("G10 after G8 records error, got %s", fpOutcomeName(o))
	}
	// a lawful answer under an enabled set stores (the control)
	e.svc.setPluginHookHealth(trDefaultOrg, trDetProducer, fpOutcomeOK)
	e.svc.breakerRecord(ctx, []string{trDefaultOrg}, trDetProducer, fpOutcomeOK)
	res = e.svc.pluginDetectGroup(ctx, oneGroup("g8r2", "boom g8"), e.svc.newPluginBatch())
	if res.err != nil || len(res.facts) != 1 || res.facts[0].Facts[0].Type != trDetType {
		t.Fatalf("the enabled control keeps its fact: %+v err=%v", res.facts, res.err)
	}
	// the consumer never sends a project that enables no plugin type to
	// the plugin (the grouping's enabled-set law, byte-level)
	before := len(readLines(t, log))
	orgB := "org_00000000000000000000000002"
	e.addOrg(t, orgB)
	e.addProjectIn(t, "pq", orgB, "")
	e.setPolicy(t, "pq", `{"enabled":["top","bottom"]}`)
	e.setPolicy(t, "p1", pluginPolicy(""))
	e.seedResultInOrg(t, "pq", "l1", "g8q", "g8qc", "failed", "boom quiet project", "at G8.Code (g.ts:1)")
	e.seedResultInOrg(t, "p1", "l1", "g8p", "g8pc", "failed", "boom enabling project", "at G8.Code (g.ts:2)")
	e.poll(t)
	calls := readLines(t, log)[before:]
	joined := strings.Join(calls, "\n")
	if strings.Contains(joined, "boom quiet project") || !strings.Contains(joined, "boom enabling project") {
		t.Fatalf("only the enabling project's failure reaches the plugin: %v", calls)
	}
}

// TestPluginAdversaryG12RequestLeaksNoIdentity — the request JSON holds
// only the needs fields and `i` (plus the detector, generation and
// config): no result, project, org or case id and no hash or tag.
func TestPluginAdversaryG12RequestLeaksNoIdentity(t *testing.T) {
	e := newTypedEnv(t)
	orgB := "org_00000000000000000000000002"
	e.addOrg(t, orgB)
	e.addProjectIn(t, "pb", orgB, "")
	log := t.TempDir() + "/reqs.log"
	startPlugins(t, e.svc, false, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary",
		env: map[string]string{"TESTPLUGIN_DETECT_REQUEST_LOG": log, "TESTPLUGIN_DETECTOR_NEEDS": "status,message,trace,stable_key"}})
	e.setPolicy(t, "p1", pluginPolicy(""))
	e.setPolicy(t, "pb", pluginPolicy(""))
	e.seedResultInOrg(t, "p1", "l1", "g12a", "g12ac", "failed", "boom twelver a", "at G12.Code (g.ts:1)")
	e.seedResultInOrg(t, "pb", "l2", "g12b", "g12bc", "failed", "boom twelver b", "at G12.Code (g.ts:2)")
	e.poll(t)
	// two orgs, each served by its own call plus its first-batch
	// determinism probe (design 5.2): four calls, each one org's alone
	calls := readLines(t, log)
	if len(calls) != 4 {
		t.Fatalf("one call per org plus its first-batch probe (never two orgs in one call), got %d: %v", len(calls), calls)
	}
	for _, line := range calls {
		var req map[string]json.RawMessage
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			t.Fatalf("the recorded request must be JSON: %v", err)
		}
		for k := range req {
			switch k {
			case "detector", "generation", "config", "requests":
			default:
				t.Fatalf("the request carries an unexpected key %q: %s", k, line)
			}
		}
		var reqs []map[string]json.RawMessage
		if err := json.Unmarshal(req["requests"], &reqs); err != nil || len(reqs) != 1 {
			t.Fatalf("one request per call here: %s", line)
		}
		for k := range reqs[0] {
			switch k {
			case "i", "status", "message", "trace", "stableKey":
			default:
				t.Fatalf("a request entry carries an unexpected key %q: %s", k, line)
			}
		}
		// stable_key is a DECLARED NEED: it rides the wire as the result's
		// raw stable key and nothing else; every other field — and the
		// envelope — carries no result, project, org, run or case id and
		// no stored hash or domain tag
		var stable string
		_ = json.Unmarshal(reqs[0]["stableKey"], &stable)
		if stable != "sk-g12ac" && stable != "sk-g12bc" {
			t.Fatalf("stableKey must be exactly the result's stable key (a declared need), got %q", stable)
		}
		rest := strings.ReplaceAll(line, "\""+stable+"\"", "")
		for _, id := range []string{"g12a", "g12ac", "g12b", "g12bc", "p1", "pb", "l1", "l2", trDefaultOrg, orgB, "p1\n", HostHashKey(trDetType, trDetProducer, "p1.g0", "x"), "p1.g0", trDetProducer} {
			if strings.Contains(rest, id) {
				t.Fatalf("the request leaks the identity %q: %s", id, rest)
			}
		}
		if !strings.Contains(rest, "boom twelver") {
			t.Fatalf("the request carries the raw text (the needs' message), got %s", rest)
		}
	}
}
