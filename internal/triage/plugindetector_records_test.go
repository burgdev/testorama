package triage

// plugindetector_records_test.go — WHEN A PLUGIN'S PER-ORG TRIAGE RECORDS
// RESET (design 3, the ruling from the wiring's review at 2515dd4e; the
// spec's seam scenarios "A crash respawn keeps the per-org count" and
// "An operator's re-arm starts the plugin's records clean"): in TWO
// moments only, a host load or reload (the attach sees a new host) and
// an OPERATOR'S ENABLE (ResetPluginProducer, the server's synchronous
// call), never on a crash respawn. A record is the per-org health
// outcome AND the per-org consecutive-failure count; the count must
// survive a respawn, or an org whose content crashes the plugin on every
// call would never reach the threshold and the host breaker would disable
// the plugin for every tenant.

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/plugin"
)

// crashOnceFor seeds one failure of project, polls it into a call the
// crash double dies on, and waits for the respawn by TWO STABLE FACTS: the
// plugin's spawn epoch, recorded BEFORE the crash was sent, has moved (the
// new process is spawned), and the plugin reads running again (its
// handshake and describe answered). Never by a transient state such as
// restarting, which lasts only the host's backoff (250 ms by default) and
// is missed under -race on a loaded box (the triage review of record's
// T3-10). The epoch comes first: until it moves the state may still read
// the dead process's running. The plugin's own host streak limit is raised
// by the fixture (hostMaxFailures), so the host never disables it here and
// the PER-ORG breaker is the only one that can trip.
func crashOnceFor(t *testing.T, e *typedEnv, fx *pluginFixture, project, id string) {
	t.Helper()
	before := fx.host.SpawnEpoch(trDetPlugin)
	e.seedResultInOrg(t, project, "l1", id, id+"c", "failed", "boom "+id, "at Crash.Code (c.ts:1)")
	e.poll(t)
	if rows := e.asyncRows(t, id); len(rows) != 0 {
		t.Fatalf("harness: the crash double answers nothing for %s, got %+v", id, rows)
	}
	waitFor(t, 15*time.Second, func() bool { return fx.host.SpawnEpoch(trDetPlugin) != before }, "the spawn epoch to move after the crash on "+id)
	fx.waitState(t, trDetPlugin, plugin.StateRunning, "the plugin to run again after the crash on "+id)
}

// TestPluginCrashRespawnKeepsThePerOrgCount — the spec's "A crash respawn
// keeps the per-org count": two consecutive failures recorded for an org,
// each a real crash the plugin respawns from, leave that org's
// consecutive-failure count at TWO and its record reading the failure
// (the respawn resets nothing, and neither does the attach the server
// would run after it: the same host, a moved spawn epoch); the third failure opens THAT org's
// breaker (the threshold is 3 here) while the host's own breaker stays
// shut (its limit is raised by the fixture); and a fourth failure of that
// org is stopped by the per-org breaker alone: no call is written, the
// result resolves deterministically (no park), and the plugin still runs.
func TestPluginCrashRespawnKeepsThePerOrgCount(t *testing.T) {
	e := newTypedEnv(t)
	e.svc.cfg.DetectorBreakerThreshold = 3
	log := t.TempDir() + "/reqs.log"
	fx := startPlugins(t, e.svc, false, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary", mode: "crash",
		hostMaxFailures: 50, env: map[string]string{"TESTPLUGIN_DETECT_REQUEST_LOG": log}})
	fx.waitState(t, trDetPlugin, plugin.StateRunning, "the plugin to run")
	e.setPolicy(t, "p1", pluginPolicy(""))
	for i := 1; i <= 2; i++ {
		crashOnceFor(t, e, fx, "p1", fmt.Sprintf("cr%d", i))
		// THE ATTACH AFTER THE RESPAWN (the same host, a moved spawn epoch):
		// the record survives it too, count and outcome alike (a respawn is
		// not a reset, through the attach as well)
		e.svc.AttachPluginDetectors(fx.host)
		if c, open := e.breakerOf(trDefaultOrg, trDetProducer); c != i || open {
			t.Fatalf("the count survives the attach after respawn %d: consecutive=%d open=%v, want %d closed", i, c, open, i)
		}
		if o := e.svc.pluginHookHealthOf(trDefaultOrg, trDetProducer); o != fpOutcomeError {
			t.Fatalf("the record survives the attach after respawn %d: got %s, want error", i, fpOutcomeName(o))
		}
	}
	// THE RESPAWNS RESET NOTHING: the count is still two, the record still
	// reads the failure
	if c, open := e.breakerOf(trDefaultOrg, trDetProducer); c != 2 || open {
		t.Fatalf("a crash respawn keeps the per-org consecutive-failure count: got consecutive=%d open=%v, want 2 closed", c, open)
	}
	if o := e.svc.pluginHookHealthOf(trDefaultOrg, trDetProducer); o != fpOutcomeError {
		t.Fatalf("a crash respawn keeps the per-org health outcome: got %s, want error", fpOutcomeName(o))
	}
	// THE THIRD FAILURE OPENS THAT ORG'S BREAKER; the host's stays shut
	crashOnceFor(t, e, fx, "p1", "cr3")
	e.svc.AttachPluginDetectors(fx.host) // the attach after the third respawn keeps the open circuit too
	if c, open := e.breakerOf(trDefaultOrg, trDetProducer); c != 3 || !open {
		t.Fatalf("the third failure opens the org's breaker: consecutive=%d open=%v", c, open)
	}
	if st := fx.state(trDetPlugin); st != plugin.StateRunning {
		t.Fatalf("the host's own breaker did not trip (its limit is raised): the plugin runs, got %s", st)
	}
	// THE PER-ORG BREAKER ALONE STOPS THAT ORG: a fourth failure is refused
	// at the breaker gate (no call written) and resolves deterministically
	calls := countLines(log)
	e.seedResultInOrg(t, "p1", "l1", "cr4", "cr4c", "failed", "boom cr4", "at Crash.Code (c.ts:4)")
	e.poll(t)
	if n := countLines(log); n != calls {
		t.Fatalf("the open per-org breaker writes no call for the org: %d calls, want %d", n, calls)
	}
	if got := e.parkCountOf(t, "cr4"); got != 0 {
		t.Fatalf("breaker_disabled is deterministic: the result falls back at once, no park, got %d rows", got)
	}
	if c, _ := e.breakerOf(trDefaultOrg, trDetProducer); c != 3 {
		t.Fatalf("a refused call counts nothing: consecutive=%d", c)
	}
	if st := fx.state(trDetPlugin); st != plugin.StateRunning {
		t.Fatalf("the plugin still runs for every other org: got %s", st)
	}
}

// TestPluginResetProducerOnEnableStartsTheRecordsClean — the spec's "An
// operator's re-arm starts the plugin's records clean": org A's record
// holds three failures (its breaker open) and org B's two, each a real
// crash the plugin respawned from; ResetPluginProducer (what the server
// calls synchronously when the operator enables the plugin) zeroes every
// org's count, closes the open circuit and leaves every org's record
// reading healthy; and the next failure classifies from the plugin's
// live state: its count reads one on a closed circuit, and the result
// parks transiently (producer_down: the plugin is restarting), never the
// stale breaker's deterministic fallback.
func TestPluginResetProducerOnEnableStartsTheRecordsClean(t *testing.T) {
	e := newTypedEnv(t)
	e.svc.cfg.DetectorBreakerThreshold = 3
	orgB := "org_00000000000000000000000002"
	e.addOrg(t, orgB)
	e.addProjectIn(t, "pb", orgB, "")
	fx := startPlugins(t, e.svc, false, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary", mode: "crash",
		hostMaxFailures: 50})
	fx.waitState(t, trDetPlugin, plugin.StateRunning, "the plugin to run")
	e.setPolicy(t, "p1", pluginPolicy(""))
	e.setPolicy(t, "pb", pluginPolicy(""))
	// org A: three failures (its breaker opens); org B: two (closed)
	for i := 1; i <= 3; i++ {
		crashOnceFor(t, e, fx, "p1", fmt.Sprintf("ra%d", i))
	}
	for i := 1; i <= 2; i++ {
		crashOnceFor(t, e, fx, "pb", fmt.Sprintf("rb%d", i))
	}
	if c, open := e.breakerOf(trDefaultOrg, trDetProducer); c != 3 || !open {
		t.Fatalf("harness: org A's breaker is open after three failures: consecutive=%d open=%v", c, open)
	}
	if c, open := e.breakerOf(orgB, trDetProducer); c != 2 || open {
		t.Fatalf("harness: org B's count is two on a closed circuit: consecutive=%d open=%v", c, open)
	}
	// THE OPERATOR'S ENABLE: the server's synchronous call
	e.svc.ResetPluginProducer(context.Background(), trDetPlugin)
	for _, org := range []string{trDefaultOrg, orgB} {
		if c, open := e.breakerOf(org, trDetProducer); c != 0 || open {
			t.Fatalf("after the enable every org's count is zero and its circuit closed (%s): consecutive=%d open=%v", org, c, open)
		}
		if o := e.svc.pluginHookHealthOf(org, trDetProducer); o != fpOutcomeOK {
			t.Fatalf("after the enable every org's record reads healthy (%s): got %s", org, fpOutcomeName(o))
		}
	}
	// THE NEXT FAILURE CLASSIFIES FROM THE PLUGIN'S LIVE STATE: one failure
	// on a closed circuit, the result parked transiently
	e.seedResultInOrg(t, "p1", "l1", "ra4", "ra4c", "failed", "boom ra4", "at Crash.Code (c.ts:4)")
	e.poll(t)
	if c, open := e.breakerOf(trDefaultOrg, trDetProducer); c != 1 || open {
		t.Fatalf("the first failure after the enable counts one on a closed circuit: consecutive=%d open=%v", c, open)
	}
	cause, outcome, resolvedAt := e.parkRowOf(t, "ra4")
	if cause != ParkCauseProducerDown || outcome != "" || resolvedAt != 0 {
		t.Fatalf("the result parks transiently from the plugin's live state (restarting: producer_down), never the stale breaker's fallback: cause=%q outcome=%q resolved=%d", cause, outcome, resolvedAt)
	}
	if c, open := e.breakerOf(orgB, trDetProducer); c != 0 || open {
		t.Fatalf("org B's record is untouched by org A's failure: consecutive=%d open=%v", c, open)
	}
}

// TestPluginResetProducerTouchesNoOtherProducer — the reset is the
// PLUGIN's alone: records written directly for two producers of the
// plugin (two detectors), another plugin's producer, a plugin whose id
// merely starts with the reset one's, and a JS row's are all in place for
// two orgs; ResetPluginProducer zeroes the plugin's two producers' per-org
// counts and records for both orgs and leaves every other producer's
// exactly as it was. With no records, no host wired, and a plugin that
// hosts no detector, the call is a safe no-op.
func TestPluginResetProducerTouchesNoOtherProducer(t *testing.T) {
	e := newTypedEnv(t)
	ctx := context.Background()
	const (
		second    = trDetPlugin + "/second"
		other     = "other.plugin/d"
		lookalike = "testorama.detector-two/d"
		jsRow     = "det_00000000000000000000000001"
	)
	orgB := "org_00000000000000000000000002"
	orgs := []string{trDefaultOrg, orgB}
	for _, org := range orgs {
		for _, p := range []string{trDetProducer, second, other, lookalike} {
			e.svc.breakerRecord(ctx, []string{org}, p, fpOutcomeError)
			e.svc.breakerRecord(ctx, []string{org}, p, fpOutcomeError)
			e.svc.setPluginHookHealth(org, p, fpOutcomeError)
		}
	}
	e.svc.breakerRecord(ctx, []string{trDefaultOrg}, jsRow, fpOutcomeError)
	e.svc.setHookHealth(jsRow, fpOutcomeError)

	e.svc.ResetPluginProducer(ctx, trDetPlugin)
	for _, org := range orgs {
		for _, p := range []string{trDetProducer, second} {
			if c, open := e.breakerOf(org, p); c != 0 || open {
				t.Fatalf("the plugin's producer %s starts over for %s: consecutive=%d open=%v", p, org, c, open)
			}
			if o := e.svc.pluginHookHealthOf(org, p); o != fpOutcomeOK {
				t.Fatalf("the plugin's producer %s reads healthy for %s: got %s", p, org, fpOutcomeName(o))
			}
		}
		for _, p := range []string{other, lookalike} {
			if c, _ := e.breakerOf(org, p); c != 2 {
				t.Fatalf("another plugin's producer %s keeps its count for %s: consecutive=%d", p, org, c)
			}
			if o := e.svc.pluginHookHealthOf(org, p); o != fpOutcomeError {
				t.Fatalf("another plugin's producer %s keeps its record for %s: got %s", p, org, fpOutcomeName(o))
			}
		}
	}
	if c, _ := e.breakerOf(trDefaultOrg, jsRow); c != 1 {
		t.Fatalf("a JS row's count is not the plugin's to reset: consecutive=%d", c)
	}
	if o := e.svc.hookHealthOf(jsRow); o != fpOutcomeError {
		t.Fatalf("a JS row's record is not the plugin's to reset: got %s", fpOutcomeName(o))
	}
	// SAFE NO-OPS: a plugin with no records, the same plugin again (nothing
	// left), with no host wired at all
	e.svc.ResetPluginProducer(ctx, "nobody.yet")
	e.svc.ResetPluginProducer(ctx, trDetPlugin)
}

// TestPluginHostReloadResetsThePerOrgCount — T3-7 (the triage review of
// record's mutant d): the load/reload reset's COUNT half. Records for two
// orgs (org A two failures, closed; org B three, open) and a JS row's
// count beside. THE CONTROL: re-attaching the SAME host keeps every count
// (the same host is not a load). A DIFFERENT host (a reload) zeroes every
// org's count and closes the open circuit, the records reading healthy,
// the JS row's count untouched. Records written again, the unwire (nil)
// resets the same way.
func TestPluginHostReloadResetsThePerOrgCount(t *testing.T) {
	e := newTypedEnv(t)
	ctx := context.Background()
	e.svc.cfg.DetectorBreakerThreshold = 3
	const jsRow = "det_00000000000000000000000001"
	orgB := "org_00000000000000000000000002"
	fx := startPlugins(t, e.svc, false, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary"})
	record := func() {
		for i := 0; i < 2; i++ {
			e.svc.breakerRecord(ctx, []string{trDefaultOrg}, trDetProducer, fpOutcomeError)
		}
		for i := 0; i < 3; i++ {
			e.svc.breakerRecord(ctx, []string{orgB}, trDetProducer, fpOutcomeError)
		}
		e.svc.setPluginHookHealth(trDefaultOrg, trDetProducer, fpOutcomeError)
		e.svc.setPluginHookHealth(orgB, trDetProducer, fpOutcomeError)
	}
	record()
	e.svc.breakerRecord(ctx, []string{trDefaultOrg}, jsRow, fpOutcomeError)
	// THE CONTROL: the SAME host re-attached is not a load: every count stands
	e.svc.AttachPluginDetectors(fx.host)
	if c, open := e.breakerOf(trDefaultOrg, trDetProducer); c != 2 || open {
		t.Fatalf("the same host re-attached keeps org A's count: consecutive=%d open=%v, want 2 closed", c, open)
	}
	if c, open := e.breakerOf(orgB, trDetProducer); c != 3 || !open {
		t.Fatalf("the same host re-attached keeps org B's open circuit: consecutive=%d open=%v, want 3 open", c, open)
	}
	// A DIFFERENT HOST (a reload): every org's count zero and circuit closed,
	// the records reading healthy
	loadPlugins(t, e.svc, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary"})
	for _, org := range []string{trDefaultOrg, orgB} {
		if c, open := e.breakerOf(org, trDetProducer); c != 0 || open {
			t.Fatalf("a new host starts the plugin's counts over (%s): consecutive=%d open=%v", org, c, open)
		}
		if o := e.svc.pluginHookHealthOf(org, trDetProducer); o != fpOutcomeOK {
			t.Fatalf("a new host starts the plugin's records over (%s): got %s", org, fpOutcomeName(o))
		}
	}
	if c, _ := e.breakerOf(trDefaultOrg, jsRow); c != 1 {
		t.Fatalf("a JS row's count is not a plugin's to reset: consecutive=%d", c)
	}
	// records again; THE UNWIRE (nil) resets the same way
	record()
	e.svc.AttachPluginDetectors(nil)
	for _, org := range []string{trDefaultOrg, orgB} {
		if c, open := e.breakerOf(org, trDetProducer); c != 0 || open {
			t.Fatalf("the unwire starts the plugin's counts over (%s): consecutive=%d open=%v", org, c, open)
		}
	}
}

// TestPluginResetAuditsOnlyOrgsThatHeldAFailure — T3-9 (the master
// promoted the review's note): a reset writes its detector.breaker.reset
// row only for an org whose count was nonzero or whose circuit was open.
// A breaker entry exists for any recorded outcome, so org B's clean entry
// (an ok outcome recorded) must draw no row: a reload over org A's count
// and org B's clean entry writes exactly one row, org A's, under the
// host-reload path; the unwire right after (nothing held any more) writes
// none; and an operator's enable over a fresh count writes exactly one,
// under plugin-enable.
func TestPluginResetAuditsOnlyOrgsThatHeldAFailure(t *testing.T) {
	e := newTypedEnv(t)
	ctx := context.Background()
	orgB := "org_00000000000000000000000002"
	fx := startPlugins(t, e.svc, false, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary"})
	type row struct{ action, target, path string }
	var rows []row
	e.svc.Audit = func(_ context.Context, _, action, target string, _, after any) {
		path := ""
		if m, ok := after.(map[string]any); ok {
			path, _ = m["path"].(string)
		}
		rows = append(rows, row{action: action, target: target, path: path})
	}
	resetsFor := func(org, path string) int {
		n := 0
		for _, r := range rows {
			if r.action == "detector.breaker.reset" && r.target == "detector:"+trDetProducer+"@org:"+org && r.path == path {
				n++
			}
		}
		return n
	}
	// org A holds a count; org B's entry is clean (an ok outcome recorded)
	e.svc.breakerRecord(ctx, []string{trDefaultOrg}, trDetProducer, fpOutcomeError)
	e.svc.breakerRecord(ctx, []string{orgB}, trDetProducer, fpOutcomeOK)
	// A RELOAD: exactly one row, org A's
	loadPlugins(t, e.svc, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary"})
	if n := resetsFor(trDefaultOrg, "host-reload"); n != 1 {
		t.Fatalf("the reload writes exactly one reset row for the org that held a count: got %d", n)
	}
	if n := resetsFor(orgB, "host-reload"); n != 0 {
		t.Fatalf("the reload writes no reset row for an org whose entry was clean: got %d", n)
	}
	// THE UNWIRE right after (nothing held any more): no row at all
	before := len(rows)
	e.svc.AttachPluginDetectors(nil)
	if len(rows) != before {
		t.Fatalf("the unwire over clean records writes no row: got %v", rows[before:])
	}
	// AN OPERATOR'S ENABLE over a fresh count: exactly one row, under plugin-enable
	e.svc.AttachPluginDetectors(fx.host)
	e.svc.breakerRecord(ctx, []string{trDefaultOrg}, trDetProducer, fpOutcomeError)
	e.svc.breakerRecord(ctx, []string{orgB}, trDetProducer, fpOutcomeOK)
	e.svc.ResetPluginProducer(ctx, trDetPlugin)
	if n := resetsFor(trDefaultOrg, "plugin-enable"); n != 1 {
		t.Fatalf("the enable writes exactly one reset row for the org that held a count: got %d", n)
	}
	if n := resetsFor(orgB, "plugin-enable"); n != 0 {
		t.Fatalf("the enable writes no reset row for an org whose entry was clean: got %d", n)
	}
}

// TestPluginResetAuditsUnderTheCallersContext (M-C2, the thread of
// ResetPluginProducer, fix-lint-context task 6): the enable's reset is
// the request's work, and its audit row is written on the path that
// closed the circuit under the context the handler handed in: a value
// planted on the caller's context is observed where the row is written
// (the audit hook), never a bare context. The mutant (a bare context
// inside the reset) leaves the row's context empty.
func TestPluginResetAuditsUnderTheCallersContext(t *testing.T) {
	e := newTypedEnv(t)
	e.svc.breakerRecord(context.Background(), []string{trDefaultOrg}, trDetProducer, fpOutcomeError)
	type resetKey struct{}
	carried := "the enable request"
	var seen []any
	e.svc.Audit = func(ctx context.Context, _, action, _ string, _, _ any) {
		if action != "detector.breaker.reset" {
			return
		}
		v, _ := ctx.Value(resetKey{}).(string)
		seen = append(seen, v)
	}
	ctx := context.WithValue(context.Background(), resetKey{}, carried)
	e.svc.ResetPluginProducer(ctx, trDetPlugin)
	if len(seen) != 1 {
		t.Fatalf("the enable's reset writes exactly one audit row: got %d", len(seen))
	}
	if seen[0] != carried {
		t.Fatalf("M-C2: the reset's audit row runs under the caller's context, its value kept: got %v, want %q", seen[0], carried)
	}
}
