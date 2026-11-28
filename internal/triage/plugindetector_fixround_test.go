package triage

// plugindetector_fixround_test.go — the fix round's oracles (the review
// of record, sonnet with mutation tests): F-1 the retry set drops ids
// that never get served and bounds one org's share; F-2 a partly served
// multi-chunk group keeps its unsent chunks in the retry set; F-3 the
// cross-org isolation oracle the spec names (org A's bytes never reach
// a plugin only org B enabled, across the consumer, the seed and the
// park re-ask); F-4 the ruling (design 2.2, option C): a stored config
// that fails a later describe is refused unsent by the per-group gate,
// never sanitized away.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/plugin"
)

// TestPluginRetrySetDropsStaleIdsAndBoundsAnOrgsShare — F-1. The
// reviewer's probe: 2100 ghost ids in the set, then two served polls,
// left the set at its cap so a newly skipped real result could not
// join. Ghosts (absent from the store) must leave the set at the first
// batch; a result whose project stopped enabling the type must leave
// it too; and one org's dead ids must never fill the share another org
// needs.
func TestPluginRetrySetDropsStaleIdsAndBoundsAnOrgsShare(t *testing.T) {
	e := newTypedEnv(t)
	startPlugins(t, e.svc, false, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary"})
	e.setPolicy(t, "p1", pluginPolicy(""))
	// 2100 ghost ids of the default org: the per-(producer, org) share
	// admits exactly pluginRetryOrgCap of them (500), never the whole batch
	ghosts := make([]string, 0, 2100)
	for i := 0; i < 2100; i++ {
		ghosts = append(ghosts, fmt.Sprintf("ghost%04d", i))
	}
	g := &pluginGroup{org: trDefaultOrg, pluginID: trDetPlugin, producer: trDetProducer}
	for _, id := range ghosts {
		g.members = append(g.members, pluginGroupMember{req: FingerprintRequest{ResultID: id, ProjectID: "p1"}, project: "p1"})
	}
	e.svc.pluginRetryNote(g, nil, g.members)
	// THE CAP IS EXACT (the triage review of record's mutation: with the
	// cap's check removed this reads 2100): 2100 skipped ids admit the
	// first pluginRetryOrgCap under that (producer, org) and no more
	if under := e.svc.retryCountUnder(trDetProducer, trDefaultOrg); under != pluginRetryOrgCap {
		t.Fatalf("the per-(producer, org) share stops at exactly %d ids, got %d", pluginRetryOrgCap, under)
	}
	if got := len(e.svc.pluginRetryMembers()); got != pluginRetryOrgCap {
		t.Fatalf("the whole set holds that one share here, got %d ids", got)
	}
	// a real result of the same org, whose project then STOPS enabling
	// the type: it must leave the set as well
	e.seedResultInOrg(t, "p1", "l1", "stale1", "stale1c", "failed", "boom stale", "at Stale.Code (s.ts:1)")
	e.svc.pluginRetryNote(&pluginGroup{org: trDefaultOrg, pluginID: trDetPlugin, producer: trDetProducer,
		members: []pluginGroupMember{{req: FingerprintRequest{ResultID: "stale1", ProjectID: "p1"}, project: "p1"}}}, nil,
		[]pluginGroupMember{{req: FingerprintRequest{ResultID: "stale1", ProjectID: "p1"}, project: "p1"}})
	// two served polls: the ghosts are absent from the store, the stale
	// result's project no longer enables the type once the policy flips
	e.setPolicy(t, "p1", `{"enabled":["top","bottom"]}`)
	for i := 0; i < 2; i++ {
		e.poll(t)
	}
	left := e.svc.pluginRetryMembers()
	if len(left) != 0 {
		t.Fatalf("ghost ids and a result whose project stopped enabling the type must leave the retry set; %d left (first: %s)", len(left), left[0])
	}
	// a newly skipped REAL result can join again
	e.setPolicy(t, "p1", pluginPolicy(""))
	e.seedResultInOrg(t, "p1", "l1", "fresh1", "fresh1c", "failed", "boom fresh", "at Fresh.Code (f.ts:1)")
	lock := e.svc.pluginFlightLock(trDetPlugin)
	lock.Lock()
	e.poll(t)
	lock.Unlock()
	if members := e.svc.pluginRetryMembers(); !containsString(members, "fresh1") {
		t.Fatalf("a newly skipped result must join the retry set (served by the next batch), got %v", members)
	}
	// ONE ORG CANNOT FILL THE SHARE: org B's skipped result joins even
	// after the default org filled its own share
	orgB := "org_00000000000000000000000002"
	e.addOrg(t, orgB)
	e.addProjectIn(t, "pb", orgB, "")
	e.setPolicy(t, "pb", pluginPolicy(""))
	e.seedResultInOrg(t, "pb", "l1", "orgb1", "orgb1c", "failed", "boom org b", "at OrgB.Code (b.ts:1)")
	gb := &pluginGroup{org: trDefaultOrg, pluginID: trDetPlugin, producer: trDetProducer}
	for i := 0; i < pluginRetryOrgCap+10; i++ {
		id := fmt.Sprintf("ghostB%04d", i)
		e.seedResultInOrg(t, "p1", "l1", id, "c"+id, "failed", "boom ghost b", "at GhostB.Code (g.ts:1)")
		gb.members = append(gb.members, pluginGroupMember{req: FingerprintRequest{ResultID: id, ProjectID: "p1"}, project: "p1"})
	}
	e.svc.pluginRetryNote(gb, nil, gb.members)
	lock.Lock()
	e.poll(t) // org B's group skipped behind the held lock
	lock.Unlock()
	bFound := false
	for _, id := range e.svc.pluginRetryMembers() {
		if id == "orgb1" {
			bFound = true
		}
	}
	if !bFound {
		t.Fatalf("org B's skipped result must join even when the default org filled its share (the share is per org)")
	}
	// and the shares are counted PER ORG: the default org's at its cap,
	// org B's holding its one skipped result under its own key
	if under := e.svc.retryCountUnder(trDetProducer, trDefaultOrg); under != pluginRetryOrgCap {
		t.Fatalf("the default org's share sits at its cap, got %d", under)
	}
	if under := e.svc.retryCountUnder(trDetProducer, orgB); under != 1 {
		t.Fatalf("org B's share holds its one skipped result under its own (producer, org) key, got %d", under)
	}
}

// retryCountUnder answers how many ids the retry set holds under one
// (producer, org) key (the share's exact size).
func (s *Service) retryCountUnder(producer, org string) int {
	s.pluginMu.Lock()
	defer s.pluginMu.Unlock()
	return len(s.pluginRetry[pluginRetryKey{producer: producer, org: org}])
}

// TestPluginPartiallyServedGroupKeepsItsUnsentChunksInRetry — F-2. The
// reviewer's probe: a 510-member group with a 1 ms call unit sends
// chunk 0 (500) and cuts chunk 1 (10) at the budget; the group reads
// served with 500 facts, and the ten unsent members MUST sit in the
// retry set (they were lost until the sweep before).
func TestPluginPartiallyServedGroupKeepsItsUnsentChunksInRetry(t *testing.T) {
	e := newTypedEnv(t)
	e.svc.pluginCallUnitOverride = time.Millisecond
	startPlugins(t, e.svc, false, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary", mode: "slow",
		timeout: 5 * time.Second, env: map[string]string{"TESTPLUGIN_DETECT_DELAY_MS": "40"}})
	g := &pluginGroup{org: trDefaultOrg, pluginID: trDetPlugin, producer: trDetProducer, detector: "failing-file", generation: "1",
		config: []byte(`{}`), cfgHash: canonicalConfigHash([]byte(`{}`))}
	for i := 0; i < pluginDetectCallRequests+10; i++ {
		id := fmt.Sprintf("chunk%03d", i)
		g.members = append(g.members, pluginGroupMember{req: FingerprintRequest{ResultID: id, ProjectID: "p1", Status: "failed", Message: "m" + id},
			project: "p1", enabled: map[string]bool{trDetType: true}})
	}
	factsByProject := e.svc.pluginDetectGroups(context.Background(), []*pluginGroup{g})
	var sent int
	for _, fs := range factsByProject {
		sent += len(fs)
	}
	if sent != pluginDetectCallRequests {
		t.Fatalf("chunk 0 is sent and answers (500 facts through the batch runner): facts=%d", sent)
	}
	retried := e.svc.pluginRetryMembers()
	if len(retried) != 10 {
		t.Fatalf("the ten unsent members must sit in the retry set (served by the next batch), got %d: %v", len(retried), retried)
	}
	for _, m := range g.members[pluginDetectCallRequests:] {
		if !containsString(retried, m.req.ResultID) {
			t.Fatalf("unsent member %s missing from the retry set", m.req.ResultID)
		}
	}
	for _, m := range g.members[:pluginDetectCallRequests] {
		if containsString(retried, m.req.ResultID) {
			t.Fatalf("a SERVED member (%s) must not be retried", m.req.ResultID)
		}
	}
}

// TestPluginStoredConfigFailingALaterDescribeIsRefusedUnsent — F-4,
// the spec's new scenario "A stored config that fails a later
// describe": a value saved while the detector described NO schema (the
// save path accepts it by grammar alone), then a describe whose schema
// it fails. The group is refused unsent, the (org, producer) record
// reads error with detail config-invalid, no breaker counts, nothing
// reaches the plugin, and no read-time step drops the value silently.
func TestPluginStoredConfigFailingALaterDescribeIsRefusedUnsent(t *testing.T) {
	e := newTypedEnv(t)
	ctx := context.Background()
	log := t.TempDir() + "/reqs.log"
	key := plugin.DetectorConfigKey(trDetPlugin, "failing-file")
	// the host loaded, the detector NOT described: no schema is known
	loadPlugins(t, e.svc, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary"})
	p := FingerprintPolicy{Enabled: []string{trDetType, FPTypeTop, FPTypeBottom}, Primary: trDetType,
		Detectors: map[string]json.RawMessage{key: json.RawMessage(`{"x":1}`)}}
	if err := e.svc.ValidateDetectionPolicy(p); err != nil {
		t.Fatalf("while the detector describes no schema the save accepts the value by grammar alone: %v", err)
	}
	// the later describe: a schema the stored value fails
	startPlugins(t, e.svc, false, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary",
		env: map[string]string{"TESTPLUGIN_DETECT_REQUEST_LOG": log,
			"TESTPLUGIN_DETECTOR_SCHEMA": `{"type":"object","properties":{"salt":{"type":"string"}},"additionalProperties":false}`}})
	e.setPolicy(t, "p1", `{"enabled":["`+trDetType+`","top","bottom"],"primary":"`+trDetType+`","detectors":{"`+key+`":{"x":1}}}`)
	// no read-time step dropped it silently
	cfg := e.svc.fpCfgFor(ctx, e.d.Read, "p1")
	if string(cfg.Detectors[key]) != `{"x":1}` {
		t.Fatalf("the read-time sanitize must NOT drop a derived key's value (the ruling): resolved detectors = %v", cfg.Detectors)
	}
	e.seedResultFull(t, "late1", "late1c", "failed", "boom late describe", "at Late.Code (l.ts:1)")
	e.poll(t)
	if n := countLines(log); n != 0 {
		t.Fatalf("nothing reaches the plugin (the group is refused unsent), got %d calls", n)
	}
	if o := e.svc.pluginHookHealthOf(trDefaultOrg, trDetProducer); o != fpOutcomeError {
		t.Fatalf("the (org, producer) record reads error, got %s", fpOutcomeName(o))
	}
	if c, open := e.breakerOf(trDefaultOrg, trDetProducer); c != 0 || open {
		t.Fatalf("no breaker counts a config refusal: consecutive=%d open=%v", c, open)
	}
	// and the result parks (producer_down, the health record's error)
	var cause string
	if err := e.d.Read.QueryRowContext(ctx, `SELECT cause FROM result_fp_parks WHERE result_id = 'late1'`).Scan(&cause); err != nil || cause != ParkCauseProducerDown {
		t.Fatalf("the refused group's result parks under the health record's error: cause=%q err=%v", cause, err)
	}
	// the fixed policy serves at once (the gate re-validates: the verdict is per config hash)
	e.setPolicy(t, "p1", `{"enabled":["`+trDetType+`","top","bottom"],"primary":"`+trDetType+`","detectors":{"`+key+`":{"salt":"ok"}}}`)
	e.seedResultFull(t, "late2", "late2c", "failed", "boom late describe", "at Late.Code (l.ts:2)")
	e.poll(t)
	if rows := e.asyncRows(t, "late2"); len(rows) != 1 {
		t.Fatalf("a lawful config serves again, got %+v", rows)
	}
	for _, line := range readLines(t, log) {
		if !strings.Contains(line, `"salt":"ok"`) {
			t.Fatalf("the served group carries the lawful config: %s", line)
		}
	}
}

// TestPluginCrossOrgIsolationOrgABytesNeverReachThePlugin — F-3, the
// oracle the spec names ("Org B's plugin never sees org A's failures"):
// org A has failures in the store (its own bytes: the org id, a project
// id, a case id, a message, a stable key) and enables NO plugin type;
// org B alone enables it. A consumer pass, a seed pass and a park
// re-ask all run, and no request the recorder saw contains ANY of A's
// bytes while every request carries B's.
func TestPluginCrossOrgIsolationOrgABytesNeverReachThePlugin(t *testing.T) {
	e := newTypedEnv(t)
	ctx := context.Background()
	orgB := "org_00000000000000000000000002"
	e.addOrg(t, orgB)
	// (distinctive strings: none is a substring of org B's text)
	const (
		aOrg      = trDefaultOrg
		aProject  = "proj-orga-q7x"
		aCase     = "case-orga-q7x"
		aMessage  = "boom ORGA private q7x"
		aStableK  = "sk-case-orga-q7x"
		aCaseName = "Case.case-orga-q7x"
	)
	e.addProjectIn(t, "proj-orga-q7x", trDefaultOrg, "")
	e.addProjectIn(t, "pb", orgB, "")
	log := t.TempDir() + "/reqs.log"
	fx := startPlugins(t, e.svc, false, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary",
		env: map[string]string{"TESTPLUGIN_DETECT_REQUEST_LOG": log}})
	// org A enables NO plugin type; org B alone enables it
	e.setPolicy(t, aProject, `{"enabled":["top","bottom"]}`)
	e.setPolicy(t, "pb", pluginPolicy(""))
	// A's bytes, spelled out once so the assertion names each of them
	// PASS 1 (the lock is FREE, so the consumer really calls the plugin):
	// A's fresh failure and B's fresh failure ride the SAME consumer batch
	e.seedResultInOrg(t, "pb", "l1", "pbh1", "pbh1c", "failed", "boom org b history", "at OrgB.Code (b.ts:0)")
	e.seedResultInOrg(t, aProject, "la", "orga1-q7x", aCase, "failed", aMessage, "at OrgA.Code (a.ts:1)")
	e.seedResultInOrg(t, "pb", "l1", "pb1", "pb1c", "failed", "boom org b fresh", "at OrgB.Code (b.ts:1)")
	e.poll(t)
	if rows := e.asyncRows(t, "pb1"); len(rows) != 1 {
		t.Fatalf("harness: B's fresh failure must reach the plugin in pass 1, got %+v", rows)
	}
	// PASS 2 (the lock HELD): B's second failure is skipped by scheduling
	// and parks (the park re-ask's premise); A's second failure rides along
	lock := e.svc.pluginFlightLock(trDetPlugin)
	lock.Lock()
	e.seedResultInOrg(t, aProject, "la", "orga2-q7x", "case-orga2-q7x", "failed", aMessage+" again", "at OrgA.Code (a.ts:2)")
	e.seedResultInOrg(t, "pb", "l1", "pb2", "pb2c", "failed", "boom org b parked", "at OrgB.Code (b.ts:2)")
	e.poll(t)
	lock.Unlock()
	if got := e.parkCountOf(t, "pb2"); got == 0 {
		t.Fatal("harness: B's result must park while its group was skipped (the park re-ask's premise)")
	}
	// THE SEED PASS for B's unit (the window units first, as the job queues them)
	seed := newSeedEnvFrom(t, e)
	seed.seedDiscoverOnly(t)
	seed.seedDrain(t)
	// THE PARK RE-ASK on the sweep, past Δ
	old := nowFunc
	nowFunc = func() time.Time { return time.Now().Add(parkMinRetryDeltaMs*time.Millisecond + time.Minute) }
	t.Cleanup(func() { nowFunc = old })
	if err := e.svc.parkSweepTick(ctx); err != nil {
		t.Fatal(err)
	}
	nowFunc = old
	// every request the recorder saw: B's alone
	calls := readLines(t, log)
	if len(calls) == 0 {
		t.Fatal("harness: the three paths must have called the plugin for org B")
	}
	for i, line := range calls {
		for _, aByte := range []string{aOrg, aProject, aCase, aMessage, aStableK, aCaseName, "OrgA.Code", "case-orga2-q7x", "orga1-q7x", "orga2-q7x"} {
			if strings.Contains(line, aByte) {
				t.Fatalf("request %d carries org A's bytes %q: %s", i, aByte, line)
			}
		}
		var req struct {
			Requests []struct {
				Message string `json:"message"`
			} `json:"requests"`
		}
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			t.Fatal(err)
		}
		for _, r := range req.Requests {
			if !strings.HasPrefix(r.Message, "boom org b") {
				t.Fatalf("request %d carries a result that is not org B's: %q", i, r.Message)
			}
		}
	}
	// B's bytes DID reach the plugin (the recorder is not empty by accident)
	joined := strings.Join(calls, "\n")
	for _, bByte := range []string{"boom org b fresh", "boom org b history", "boom org b parked"} {
		if !strings.Contains(joined, bByte) {
			t.Fatalf("harness: org B's %q must have reached the plugin across the three paths: %d calls", bByte, len(calls))
		}
	}
	_ = fx
}

// newSeedEnvFrom wraps an existing typed env in the seed helpers.
func newSeedEnvFrom(t *testing.T, e *typedEnv) *seedEnv {
	t.Helper()
	return &seedEnv{typedEnv: e}
}

// TestPluginCallRefusedBeforeTheWriteRecordsNothing — the respawn-gap
// seam (the zone P lane's finding, the host's contract): a call refused
// BEFORE any request byte was written (no process attached during the
// restart backoff) is NOT a sent call. It records no outcome and no
// breaker count, so a plugin that is merely restarting never trips its
// org's breaker and never reads deterministically disabled; the seed
// chunk in the same window defers quietly (decision 10). The gap is
// deterministic: a crash, then the host's backoff with no process
// attached. Against the contract: green when the host answers a
// pre-write refusal with ErrDetectorUnavailable (zone P's fix), red
// while it still answers ErrPluginDead there. The CONTRACT STEPS alone
// (the master's ruling): the recovery tail ("the plugin comes back and
// serves") is its own test, TestPluginServesAgainAfterAGap below, which
// needs a double the crash mode (dies on every call) cannot be.
func TestPluginCallRefusedBeforeTheWriteRecordsNothing(t *testing.T) {
	e := newTypedEnv(t)
	ctx := context.Background()
	fx := startPlugins(t, e.svc, false, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary", mode: "crash", hostBackoff: 4 * time.Second})
	e.setPolicy(t, "p1", pluginPolicy(""))
	// a held provider handle, obtained while the plugin ran
	prov := e.svc.pluginProviderFor(trDetPlugin)
	if prov == nil {
		t.Fatal("harness: the plugin must expose a provider while it runs")
	}
	g := oneGroup("pw0", "boom prewrite")
	epoch := fx.host.SpawnEpoch(trDetPlugin)
	// the first call IS sent and the double crashes on it: error, counted
	// (F1's law; decision 3 stands)
	res := e.svc.pluginCall(ctx, g, prov, g.members, e.svc.newPluginBatch(), epoch, false)
	if !res.served || res.err == nil {
		t.Fatalf("harness: the first call is sent and crashes: served=%v err=%v why=%s", res.served, res.err, res.why)
	}
	if c, _ := e.breakerOf(trDefaultOrg, trDetProducer); c != 1 {
		t.Fatalf("harness: the real crash counts once, got consecutive=%d", c)
	}
	// THE GAP: restarting, no process attached, for the backoff window
	fx.waitState(t, trDetPlugin, "restarting", "the crash to register (the respawn gap)")
	// a call through the held handle in the gap: refused before the write
	res2 := e.svc.pluginCall(ctx, g, prov, g.members, e.svc.newPluginBatch(), epoch, false)
	if res2.served {
		t.Fatalf("a call refused before any byte was written is NOT a sent call: served with err=%v", res2.err)
	}
	if c, open := e.breakerOf(trDefaultOrg, trDetProducer); c != 1 || open {
		t.Fatalf("the refused call records no breaker count (the one real crash stays the only one): consecutive=%d open=%v", c, open)
	}
	// the seed chunk in the same window defers quietly (no failure, no marker)
	e.seedResultInOrg(t, "p1", "l1", "pwhist", "pwhistc", "failed", "boom prewrite", "at PW.Code (p.ts:0)")
	n, err := e.svc.seedPluginChunk(ctx, "p1", trDetType, []FingerprintRequest{{ProjectID: "p1", ResultID: "pwhist", Status: "failed", Message: "boom prewrite"}})
	if n != 0 || !errors.Is(err, errSeedDeferred) {
		t.Fatalf("the seed chunk defers quietly during the gap: n=%d err=%v", n, err)
	}
	if c, _ := e.breakerOf(trDefaultOrg, trDetProducer); c != 1 {
		t.Fatalf("the seed's deferral counts nothing: consecutive=%d", c)
	}
}

// TestPluginServesAgainAfterAGap — the seam oracle's recovery tail, split
// from TestPluginCallRefusedBeforeTheWriteRecordsNothing (the master's
// ruling): after a crash and the host's restart backoff (the respawn
// gap), the plugin's next successful spawn serves again: its group call
// answers a fact, and the (org, producer) breaker closes on the ok. THE
// DOUBLE MODE IT NEEDS is `crash-once`: crash on the first detect, then
// serve lawfully (zone P is adding it). The `crash` mode cannot serve
// this tail by its own contract (F1: it dies on EVERY detect), and the
// oracle is not weakened to assert that. THE SPAWN FILE rides along
// (TESTPLUGIN_SPAWN_FILE): crash-once tells a first spawn from a respawn
// by the spawn counter that file carries, so without it every process
// is a first spawn and the respawn crashes too (the wire's re-check
// found exactly that: the tail failed at the serve line with the mode in
// place). RED BY DESIGN until the mode is in the tree: an unknown mode
// answers lawfully, so the first harness step below (the crash that
// opens the gap) fails and names the mode. Untagged, never skipped.
func TestPluginServesAgainAfterAGap(t *testing.T) {
	e := newTypedEnv(t)
	ctx := context.Background()
	fx := startPlugins(t, e.svc, false, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary", mode: "crash-once", hostBackoff: 4 * time.Second,
		env: map[string]string{"TESTPLUGIN_SPAWN_FILE": filepath.Join(t.TempDir(), "spawns")}})
	e.setPolicy(t, "p1", pluginPolicy(""))
	prov := e.svc.pluginProviderFor(trDetPlugin)
	if prov == nil {
		t.Fatal("harness: the plugin must expose a provider while it runs")
	}
	g := oneGroup("pw0", "boom prewrite")
	epoch := fx.host.SpawnEpoch(trDetPlugin)
	// the first call is sent and the crash-once double crashes on it:
	// counted once (the gap's premise)
	res := e.svc.pluginCall(ctx, g, prov, g.members, e.svc.newPluginBatch(), epoch, false)
	if !res.served || res.err == nil {
		t.Fatalf("harness: the first call is sent and the crash-once double crashes on it (the double mode zone P adds; an unknown mode answers lawfully): served=%v err=%v why=%s", res.served, res.err, res.why)
	}
	if c, _ := e.breakerOf(trDefaultOrg, trDetProducer); c != 1 {
		t.Fatalf("harness: the crash counts once, got consecutive=%d", c)
	}
	// THE RESPAWN by two stable facts (never by the transient restarting,
	// which lasts only the backoff): the spawn epoch recorded before the
	// crash has moved, and the plugin reads running again
	waitFor(t, 15*time.Second, func() bool { return fx.host.SpawnEpoch(trDetPlugin) != epoch }, "the spawn epoch to move after the crash")
	fx.waitState(t, trDetPlugin, "running", "the plugin to come back after the crash")
	// the recovered plugin serves again: a fact answers, the breaker closes on the ok
	res3 := e.svc.pluginDetectGroup(ctx, oneGroup("pw1", "boom prewrite"), e.svc.newPluginBatch())
	if res3.err != nil || len(res3.facts) != 1 {
		t.Fatalf("the recovered plugin serves again after the gap: facts=%d err=%v why=%s", len(res3.facts), res3.err, res3.why)
	}
	if c, open := e.breakerOf(trDefaultOrg, trDetProducer); c != 0 || open {
		t.Fatalf("the served call closes the breaker on the ok: consecutive=%d open=%v", c, open)
	}
}

// parkRowOf answers a result's plugin-type park row: its cause, its
// outcome and its resolved_at (0 while unresolved). Fatal when absent.
func (e *typedEnv) parkRowOf(t *testing.T, resultID string) (cause, outcome string, resolvedAt int64) {
	t.Helper()
	if err := e.d.Read.QueryRowContext(context.Background(),
		`SELECT cause, outcome, COALESCE(resolved_at, 0) FROM result_fp_parks WHERE result_id = ? AND fp_type = ?`, resultID, trDetType).
		Scan(&cause, &outcome, &resolvedAt); err != nil {
		t.Fatalf("%s has no %s park row: %v", resultID, trDetType, err)
	}
	return cause, outcome, resolvedAt
}

// TestPluginOperatorDisableWithCallsInFlightIsNotACrash — T2-4, the
// spec's scenario "An operator disables a plugin with calls in flight"
// (the ruling at 680772ba, design 2.1 THE SENT CONTRACT: A DELIBERATE
// STOP IS NOT A CRASH). A consumer batch for one org has its detect
// call WRITTEN to the plugin (the slow double holds it) when the
// operator disables the plugin. The stop abandons the written call: it
// answers ErrStopped, never ErrPluginDead, so NO call of the org counts
// toward any breaker and NO result reads error; the abandoned result
// parks TRANSIENTLY (producer_down: the sweep decides, not the
// consumer's fallback, though the plugin reads disabled moments later).
// A result arriving after the disable is refused unsent and reads the
// operator's disable honestly (the sibling scenario): the declared
// fallback at once, no park, nothing counted, no further call written.
// The plugin's next successful spawn (the re-enable) and one sweep past
// Δ re-ask the parked result: its fact stores under the plugin's type and
// the park resolves attached. RED until zone P's ErrStopped and the
// stopping mark are in the tree: there a kill mid-call reads ErrPluginDead
// (counted as a crash) and the abandoned result falls back at once.
func TestPluginOperatorDisableWithCallsInFlightIsNotACrash(t *testing.T) {
	e := newTypedEnv(t)
	ctx := context.Background()
	log := t.TempDir() + "/reqs.log"
	// the slow double holds the written call for 4 s: past the host's 3 s
	// shutdown grace (its read loop is synchronous, so the shutdown notice
	// cannot even be read while the detect is held), which makes the stop
	// abandon the call before any answer by construction
	fx := startPlugins(t, e.svc, false, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary", mode: "slow",
		env: map[string]string{"TESTPLUGIN_DETECT_DELAY_MS": "4000", "TESTPLUGIN_DETECT_REQUEST_LOG": log}})
	fx.waitState(t, trDetPlugin, plugin.StateRunning, "the plugin to run")
	e.setPolicy(t, "p1", pluginPolicy(""))
	// A KNOWN SHAPE first (the sweep oracle's own pattern): the healthy
	// plugin serves a twin failure, and the queue row it mints under the
	// plugin type is confirmed into a defect, so the re-asked result's
	// answer has a defect to ATTACH to (a brand-new shape mints a queue
	// row and resolves negative: a miss is an answer, not an attach)
	e.seedResultInOrg(t, "p1", "l1", "twin1", "twin1c", "failed", "boom in flight", "at InFlight.Code (i.ts:1)")
	e.poll(t)
	defectID := e.confirmSuggestionIn(t, "p1", trDetType)
	callsBefore := countLines(log)
	// THE BATCH: its typed pre-pass writes the org's one call, held
	e.seedResultInOrg(t, "p1", "l1", "inflight1", "inflight1c", "failed", "boom in flight", "at InFlight.Code (i.ts:1)")
	polled := make(chan error, 1)
	go func() {
		e.consumer.initCursor(ctx)
		polled <- e.consumer.pollOnce(ctx)
	}()
	waitFor(t, 15*time.Second, func() bool { return countLines(log) > callsBefore }, "the batch's detect call to be written to the plugin")
	callsWritten := countLines(log)
	// THE OPERATOR DISABLES the plugin with the call in flight; a further
	// result arrives (its event sits in the outbox behind the batch)
	if err := fx.host.DisablePlugin(trDetPlugin, "the operator's switch"); err != nil {
		t.Fatal(err)
	}
	fx.waitState(t, trDetPlugin, plugin.StateDisabled, "the disable")
	e.seedResultInOrg(t, "p1", "l1", "afterstop1", "afterstop1c", "failed", "boom after the stop", "at AfterStop.Code (a.ts:1)")
	// the batch completes once the abandoned call came back
	if err := <-polled; err != nil {
		t.Fatal(err)
	}
	// (1) NO CALL OF THE ORG COUNTS toward any breaker
	if c, open := e.breakerOf(trDefaultOrg, trDetProducer); c != 0 || open {
		t.Fatalf("a written call a deliberate stop abandons is not a crash: no breaker counts it, got consecutive=%d open=%v", c, open)
	}
	// (2) NO RESULT READS ERROR: the (org, producer) record carries no failure
	if o := e.svc.pluginHookHealthOf(trDefaultOrg, trDetProducer); o == fpOutcomeError || o == fpOutcomeTimeout {
		t.Fatalf("no result reads error: the (org, producer) record = %s", fpOutcomeName(o))
	}
	// (3) THE ABANDONED RESULT PARKS TRANSIENTLY: a park row under
	// producer_down, unresolved, nothing stored, no fallback attach (a
	// deterministic cause writes no park row at all)
	if rows := e.asyncRows(t, "inflight1"); len(rows) != 0 {
		t.Fatalf("nothing stores for the abandoned call, got %+v", rows)
	}
	cause, outcome, resolvedAt := e.parkRowOf(t, "inflight1")
	if cause != ParkCauseProducerDown || outcome != "" || resolvedAt != 0 {
		t.Fatalf("the abandoned result parks transiently under producer_down, unresolved: cause=%q outcome=%q resolved_at=%d", cause, outcome, resolvedAt)
	}
	// (4) A RESULT ARRIVING AFTER THE DISABLE: refused unsent, nothing
	// counted, the declared fallback at once, no park, no further call
	e.poll(t)
	if n := countLines(log); n != callsWritten {
		t.Fatalf("no further call is written after the stop (stopping, then disabled, refuse it unsent): %d calls, want %d", n, callsWritten)
	}
	if c, open := e.breakerOf(trDefaultOrg, trDetProducer); c != 0 || open {
		t.Fatalf("the after-stop result counts nothing: consecutive=%d open=%v", c, open)
	}
	if o := e.svc.pluginHookHealthOf(trDefaultOrg, trDetProducer); o == fpOutcomeError || o == fpOutcomeTimeout {
		t.Fatalf("the after-stop result reads no error: the (org, producer) record = %s", fpOutcomeName(o))
	}
	if got := e.parkCountOf(t, "afterstop1"); got != 0 {
		t.Fatalf("a result arriving after the disable reads the operator's disable (the sibling scenario): the fallback at once, no park, got %d rows", got)
	}
	// (5) RE-ASKED AFTER THE NEXT SUCCESSFUL SPAWN: the re-enable, then
	// one sweep past Δ (the service's own interval: this env keeps the
	// default 1 h window, so Δ is 15 min, not the park env's 5) asks the
	// recovered plugin and the park attaches
	if err := fx.host.EnablePlugin(trDetPlugin); err != nil {
		t.Fatal(err)
	}
	fx.waitState(t, trDetPlugin, plugin.StateRunning, "the re-enable")
	old := nowFunc
	nowFunc = func() time.Time {
		return time.Now().Add(time.Duration(e.svc.parkRetryDeltaMs())*time.Millisecond + time.Minute)
	}
	t.Cleanup(func() { nowFunc = old })
	if err := e.svc.parkSweepTick(ctx); err != nil {
		t.Fatal(err)
	}
	nowFunc = old
	if rows := e.asyncRows(t, "inflight1"); len(rows) != 1 || rows[0].detectorID != trDetProducer || rows[0].fpGen != "p1.g0" {
		t.Fatalf("the parked result is re-asked after the next successful spawn and stores its fact under the plugin's identity, got %+v", rows)
	}
	if got := e.resultDefect(t, "inflight1"); got != defectID {
		t.Fatalf("the re-asked result attaches under the plugin's type to the known shape's defect: got %q want %s", got, defectID)
	}
	_, outcome, resolvedAt = e.parkRowOf(t, "inflight1")
	if outcome != ParkOutcomeAttached || resolvedAt == 0 {
		t.Fatalf("the park resolves attached: outcome=%q resolved_at=%d", outcome, resolvedAt)
	}
	if o := e.svc.pluginHookHealthOf(trDefaultOrg, trDetProducer); o != fpOutcomeOK {
		t.Fatalf("the served re-ask records ok, got %s", fpOutcomeName(o))
	}
	if c, open := e.breakerOf(trDefaultOrg, trDetProducer); c != 0 || open {
		t.Fatalf("the breaker stayed clean throughout: consecutive=%d open=%v", c, open)
	}
}

// TestPluginStopMarkExpiresAfterOneParkInterval — T3-2 (the triage review
// of record): the stop mark is honoured only inside one park interval of
// the stop. A mark at least parkMinRetryDeltaMs old is an orphan (a
// stopped member that was never classified: a hidden result, a consumer
// that died before its classification) and must be REJECTED AND DELETED
// by the take, so a late classification reads the plugin state instead
// of a stale stop; pruning inside pluginStoppedNote alone left such a
// mark alive until the next stop (the reviewer's probe: a six-hour-old
// mark was still honoured). A fresh mark is taken once; a mark of
// another producer is not this result's and stays.
func TestPluginStopMarkExpiresAfterOneParkInterval(t *testing.T) {
	e := newTypedEnv(t)
	// a fresh mark: taken at the first classification, gone afterwards
	e.svc.pluginStoppedNote(trDetProducer, []pluginGroupMember{{req: FingerprintRequest{ResultID: "fresh"}}})
	if !e.svc.pluginStoppedTake("fresh", trDetProducer) {
		t.Fatal("a fresh mark is taken at the result's first classification")
	}
	if e.svc.pluginStoppedTake("fresh", trDetProducer) {
		t.Fatal("the mark is consumed on its first take")
	}
	// AN ORPHAN: six hours old (the reviewer's probe)
	e.svc.pluginStoppedNote(trDetProducer, []pluginGroupMember{{req: FingerprintRequest{ResultID: "orphan"}}})
	e.svc.pluginMu.Lock()
	m := e.svc.pluginStopped["orphan"]
	m.at = time.Now().Add(-6 * time.Hour)
	e.svc.pluginStopped["orphan"] = m
	e.svc.pluginMu.Unlock()
	if e.svc.pluginStoppedTake("orphan", trDetProducer) {
		t.Fatalf("a mark older than one park interval is an orphan: rejected, never honoured (a late classification reads the plugin state)")
	}
	e.svc.pluginMu.Lock()
	_, left := e.svc.pluginStopped["orphan"]
	e.svc.pluginMu.Unlock()
	if left {
		t.Fatal("the orphan mark is deleted by the take that rejected it")
	}
	// THE BOUNDARY (the re-check's T3-5): the bound is >=, so a mark aged
	// the interval is on the REJECTED side (with the real clock it is a
	// hair over the instant), one a minute under it is taken, one a second
	// over it is rejected
	interval := parkMinRetryDeltaMs * time.Millisecond
	for _, c := range []struct {
		name  string
		age   time.Duration
		taken bool
	}{
		{"a minute under the interval", interval - time.Minute, true},
		{"exactly the interval", interval, false},
		{"a second over the interval", interval + time.Second, false},
	} {
		e.svc.pluginStoppedNote(trDetProducer, []pluginGroupMember{{req: FingerprintRequest{ResultID: "edge"}}})
		e.svc.pluginMu.Lock()
		m := e.svc.pluginStopped["edge"]
		m.at = time.Now().Add(-c.age)
		e.svc.pluginStopped["edge"] = m
		e.svc.pluginMu.Unlock()
		if got := e.svc.pluginStoppedTake("edge", trDetProducer); got != c.taken {
			want := "rejected"
			if c.taken {
				want = "taken"
			}
			t.Fatalf("a mark aged %s must be %s, got taken=%v", c.name, want, got)
		}
	}
	// a mark of another producer is not this result's: it stays for its own
	e.svc.pluginStoppedNote("other.plugin/d", []pluginGroupMember{{req: FingerprintRequest{ResultID: "foreign"}}})
	if e.svc.pluginStoppedTake("foreign", trDetProducer) {
		t.Fatal("a mark of another producer is never taken for this result")
	}
	if !e.svc.pluginStoppedTake("foreign", "other.plugin/d") {
		t.Fatal("the other producer's own take finds its mark intact")
	}
}

// --- T3-3: the strongest form of the tenancy oracle ----------------------------
//
// recordedCall is one detector.detect request the double's recorder saw
// (one line of TESTPLUGIN_DETECT_REQUEST_LOG), its results parsed.
type recordedCall struct {
	line    string
	results []recordedResult
}

// recordedResult is one request entry on the wire: its batch-local index
// and the needs fields the double declares (status, message, trace, stableKey).
type recordedResult struct {
	i                                 int
	status, message, trace, stableKey string
}

// readCalls answers the recorder's calls in order.
func readCalls(t *testing.T, path string) []recordedCall {
	t.Helper()
	var out []recordedCall
	for _, line := range readLines(t, path) {
		var req struct {
			Requests []struct {
				I         int    `json:"i"`
				Status    string `json:"status"`
				Message   string `json:"message"`
				Trace     string `json:"trace"`
				StableKey string `json:"stableKey"`
			} `json:"requests"`
		}
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			t.Fatalf("the recorder's line is not a detect request: %v\n%s", err, line)
		}
		c := recordedCall{line: line}
		for _, r := range req.Requests {
			c.results = append(c.results, recordedResult{i: r.I, status: r.Status, message: r.Message, trace: r.Trace, stableKey: r.StableKey})
		}
		out = append(out, c)
	}
	return out
}

// orgOf answers whose bytes a wire result carries over its needs fields:
// "A", "B", "A+B" (both: a mixed result) or "neither".
func orgOf(r recordedResult, aWire, bWire []string) string {
	text := r.message + "\n" + r.trace + "\n" + r.stableKey + "\n" + r.status
	a, b := false, false
	for _, w := range aWire {
		a = a || strings.Contains(text, w)
	}
	for _, w := range bWire {
		b = b || strings.Contains(text, w)
	}
	switch {
	case a && b:
		return "A+B"
	case a:
		return "A"
	case b:
		return "B"
	}
	return "neither"
}

// assertOneOrgPerCall checks a path's calls: no identity byte crosses the
// wire (the G12 law), every call carries the results of exactly one org
// (never a mixed result, never a result of neither org), and answers how
// many calls carried org A's and org B's.
func assertOneOrgPerCall(t *testing.T, path string, calls []recordedCall, aWire, bWire, identity []string) (aCalls, bCalls int) {
	t.Helper()
	for i, c := range calls {
		if len(c.results) == 0 {
			t.Fatalf("%s: call %d carries no results: %s", path, i, c.line)
		}
		for _, id := range identity {
			if strings.Contains(c.line, id) {
				t.Fatalf("%s: call %d leaks the identity byte %q on the wire: %s", path, i, id, c.line)
			}
		}
		seen := map[string]int{}
		for _, r := range c.results {
			seen[orgOf(r, aWire, bWire)]++
		}
		if len(seen) != 1 {
			t.Fatalf("%s: call %d carries the results of more than one org (or of none): %v\n%s", path, i, seen, c.line)
		}
		switch {
		case seen["A"] > 0:
			aCalls++
		case seen["B"] > 0:
			bCalls++
		default:
			t.Fatalf("%s: call %d carries a result of neither org (or a mixed one): %v\n%s", path, i, seen, c.line)
		}
	}
	return aCalls, bCalls
}

// TestPluginTwoOrgsOnOnePluginNeverShareACall — T3-3, the strongest form
// of the tenancy oracle (the triage review of record: dropping org from
// the GROUP KEY survived TestPluginCrossOrgIsolationOrgABytesNeverReachThePlugin,
// because there org A enabled nothing and the enabling law kept A's
// results out of every group before the key was consulted). THE KEY'S ORG
// COMPONENT MATTERS WHEN TWO ORGS BOTH ENABLE THE SAME PLUGIN: it is
// what keeps their results out of one call. Org A and org B both enable
// plugin:failing-file with the same resolved config; failures of both
// are present, each org with its own explicitly listed bytes (its org
// id, project id, case id, messages, traces and stable keys); a consumer
// pass, a seed pass and a park re-ask all run; and EVERY call the
// recorder saw carries the results of exactly one org: no call holds a
// byte of A's together with a byte of B's, A's bytes appear in A's calls
// only and B's in B's only, and no identity byte (an org id, a project
// id) crosses the wire at all. The double's needs cover status, message,
// trace and stable_key, so each result's text is on the wire for the
// check (the case id rides inside the stable key the fixture gives it).
func TestPluginTwoOrgsOnOnePluginNeverShareACall(t *testing.T) {
	e := newTypedEnv(t)
	ctx := context.Background()
	orgB := "org_00000000000000000000000002"
	e.addOrg(t, orgB)
	const (
		aProject = "proj-orga-q7x"
		bProject = "proj-orgb"
	)
	// each org's WIRE bytes (its messages, traces and stable keys) and
	// its IDENTITY bytes (its org id and project id: never on the wire)
	aWire := []string{"boom ORGA", "at OrgA.Code", "sk-case-orga-"}
	bWire := []string{"boom org b", "at OrgB.Code", "sk-case-orgb-"}
	identity := []string{trDefaultOrg, orgB, aProject, bProject}
	e.addProjectIn(t, aProject, trDefaultOrg, "")
	e.addProjectIn(t, bProject, orgB, "")
	log := t.TempDir() + "/reqs.log"
	startPlugins(t, e.svc, false, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary",
		env: map[string]string{"TESTPLUGIN_DETECT_REQUEST_LOG": log, "TESTPLUGIN_DETECTOR_NEEDS": "status,message,trace,stable_key"}})
	// BOTH orgs enable the type, with the same resolved config: the key's
	// org leg alone separates their groups
	e.setPolicy(t, aProject, pluginPolicy(""))
	e.setPolicy(t, bProject, pluginPolicy(""))
	// PASS 1 (the lock FREE): a fresh failure of EACH org rides the same
	// consumer batch
	e.seedResultInOrg(t, aProject, "l1", "orga1", "case-orga-q7x-1", "failed", "boom ORGA fresh q7x", "at OrgA.Code (a.ts:1)")
	e.seedResultInOrg(t, bProject, "l1", "orgb1", "case-orgb-1", "failed", "boom org b fresh", "at OrgB.Code (b.ts:1)")
	e.poll(t)
	n1 := countLines(log)
	if n1 == 0 {
		t.Fatal("harness: the consumer pass must have called the plugin")
	}
	// PASS 2 (the lock HELD): each org's second failure is skipped by
	// scheduling and parks (the re-ask's premise)
	lock := e.svc.pluginFlightLock(trDetPlugin)
	lock.Lock()
	e.seedResultInOrg(t, aProject, "l1", "orga2", "case-orga-q7x-2", "failed", "boom ORGA parked q7x", "at OrgA.Code (a.ts:2)")
	e.seedResultInOrg(t, bProject, "l1", "orgb2", "case-orgb-2", "failed", "boom org b parked", "at OrgB.Code (b.ts:2)")
	e.poll(t)
	lock.Unlock()
	if e.parkCountOf(t, "orga2") == 0 || e.parkCountOf(t, "orgb2") == 0 {
		t.Fatal("harness: both orgs' second failures must park while their groups were skipped")
	}
	// THE SEED PASS (each project's unit through its own chunk)
	seed := newSeedEnvFrom(t, e)
	seed.seedDiscoverOnly(t)
	seed.seedDrain(t)
	n2 := countLines(log)
	if n2 == n1 {
		t.Fatal("harness: the seed pass must have called the plugin")
	}
	// THE PARK RE-ASK on the sweep, past Δ (the service's own interval)
	old := nowFunc
	nowFunc = func() time.Time {
		return time.Now().Add(time.Duration(e.svc.parkRetryDeltaMs())*time.Millisecond + time.Minute)
	}
	t.Cleanup(func() { nowFunc = old })
	if err := e.svc.parkSweepTick(ctx); err != nil {
		t.Fatal(err)
	}
	nowFunc = old
	n3 := countLines(log)
	if n3 == n2 {
		t.Fatal("harness: the park re-ask must have called the plugin")
	}
	// EVERY call of every path: one org's results alone, both orgs served
	calls := readCalls(t, log)
	if len(calls) != n3 {
		t.Fatalf("harness: the recorder holds %d calls, counted %d lines", len(calls), n3)
	}
	aConsumer, bConsumer := assertOneOrgPerCall(t, "consumer pass", calls[:n1], aWire, bWire, identity)
	aSeed, bSeed := assertOneOrgPerCall(t, "seed pass", calls[n1:n2], aWire, bWire, identity)
	aReask, bReask := assertOneOrgPerCall(t, "park re-ask", calls[n2:n3], aWire, bWire, identity)
	if aConsumer == 0 || bConsumer == 0 || aSeed == 0 || bSeed == 0 || aReask == 0 || bReask == 0 {
		t.Fatalf("every path must have served both orgs apart: consumer A=%d B=%d, seed A=%d B=%d, re-ask A=%d B=%d", aConsumer, bConsumer, aSeed, bSeed, aReask, bReask)
	}
	// both orgs' bytes DID reach the plugin through the paths (the recorder
	// is not single-org by accident), and each parked result got its fact
	joined := strings.Join(readLines(t, log), "\n")
	for _, w := range []string{"boom ORGA fresh q7x", "boom org b fresh", "boom ORGA parked q7x", "boom org b parked"} {
		if !strings.Contains(joined, w) {
			t.Fatalf("harness: %q must have reached the plugin, got %d calls", w, len(calls))
		}
	}
	for _, id := range []string{"orga1", "orgb1", "orga2", "orgb2"} {
		if rows := e.asyncRows(t, id); len(rows) != 1 {
			t.Fatalf("%s carries the plugin's fact under the plugin identity, got %+v", id, rows)
		}
	}
}

// TestPluginGroupMembersKeepTheirOwnProjectsEnabledSets — T3-4 (the
// triage review of record's m4): a member's `enabled` map is its OWN
// project's set, never a map shared across the builder's projects. Two
// projects of ONE org enable the same described type and ride one group
// (the shared-call law), each naming a different extra plugin type. G8
// (a fact of a type the RESULT's project did not enable drops) can only
// be seen when the plugin answers a type outside the group's own, which
// the lawful double never does, so the law is checked at the builder and
// through the content law: each member's set equals its project's (not
// the union), a fact of the type only the OTHER member enabled drops,
// and a fact of a member's own extra type is kept (the positive control:
// the drop is G8's, not a blanket refusal of extra types).
func TestPluginGroupMembersKeepTheirOwnProjectsEnabledSets(t *testing.T) {
	e := newTypedEnv(t)
	ctx := context.Background()
	// a described plugin type over a hand-built snapshot: no process needed
	reg := plugin.DetectorRegistration{PluginID: "fx.one", DetectorID: "failing-file", ProducerID: "fx.one/failing-file",
		ConfigKey: plugin.DetectorConfigKey("fx.one", "failing-file"), State: plugin.StateRunning, KeyOwner: true, Described: true,
		Desc:  plugin.DetectorDescriptor{ID: "failing-file", Generation: "1", Types: []plugin.DetectorTypeDescriptor{{Name: trDetType, Role: "primary", Confidence: "high", Strictness: "window"}}},
		Types: []plugin.DetectorTypeRegistration{{Name: trDetType, Role: "primary", Owner: true, State: plugin.DetectorStateRunning}}}
	e.svc.AttachPluginDetectors(&fakePluginHost{snap: &plugin.DetectorSnapshot{Detectors: []plugin.DetectorRegistration{reg}}})
	e.setPolicy(t, "p1", "{}")
	e.setPolicy(t, "p2", "{}")
	const extraA, extraB = "plugin:extra-a", "plugin:extra-b"
	b := newPluginGroupBuilder(e.svc)
	b.add(ctx, FingerprintRequest{ProjectID: "p1", ResultID: "r1", Status: "failed", Message: "m1"},
		FingerprintConfig{PluginTypes: []string{trDetType, extraA}})
	b.add(ctx, FingerprintRequest{ProjectID: "p2", ResultID: "r2", Status: "failed", Message: "m2"},
		FingerprintConfig{PluginTypes: []string{trDetType, extraB}})
	// ONE group (same org, producer, generation and config), two members in order
	if len(b.list) != 1 || len(b.list[0].members) != 2 {
		t.Fatalf("the two projects of one org ride one group: %d groups, %d members", len(b.list), len(b.list[0].members))
	}
	m := b.list[0].members
	if m[0].project != "p1" || m[0].req.ResultID != "r1" || m[1].project != "p2" || m[1].req.ResultID != "r2" {
		t.Fatalf("the members in builder order: %+v", m)
	}
	// EACH MEMBER'S SET IS ITS OWN PROJECT'S: never the union
	own := func(got map[string]bool, want ...string) bool {
		if len(got) != len(want) {
			return false
		}
		for _, w := range want {
			if !got[w] {
				return false
			}
		}
		return true
	}
	if !own(m[0].enabled, trDetType, extraA) || !own(m[1].enabled, trDetType, extraB) {
		t.Fatalf("each member's enabled set is its OWN project's, never a union shared across the builder: r1=%v r2=%v", m[0].enabled, m[1].enabled)
	}
	// G8 through the content law: each member answers its own type and
	// the OTHER member's extra type; the foreign fact drops, the own stays
	cross := plugin.DetectorDetectOutcome{Answered: 4, Results: []plugin.DetectorDetectAnswer{
		{I: 0, Facts: []plugin.DetectorFact{{Type: trDetType, Key: "ff"}, {Type: extraB, Key: "foreign-b"}}},
		{I: 1, Facts: []plugin.DetectorFact{{Type: trDetType, Key: "ff"}, {Type: extraA, Key: "foreign-a"}}},
	}}
	facts, kept := pluginContentLaw(m, &cross)
	if kept != 2 || len(facts) != 2 {
		t.Fatalf("a fact of the type only the OTHER member enabled drops (G8), each member's own type stays: kept=%d facts=%+v", kept, facts)
	}
	for _, f := range facts {
		if len(f.Facts) != 1 || f.Facts[0].Type != trDetType {
			t.Fatalf("only each member's own type survives the cross answer: %+v", f)
		}
	}
	// THE POSITIVE CONTROL: each member's OWN extra type is kept
	ownOut := plugin.DetectorDetectOutcome{Answered: 4, Results: []plugin.DetectorDetectAnswer{
		{I: 0, Facts: []plugin.DetectorFact{{Type: trDetType, Key: "ff"}, {Type: extraA, Key: "own-a"}}},
		{I: 1, Facts: []plugin.DetectorFact{{Type: trDetType, Key: "ff"}, {Type: extraB, Key: "own-b"}}},
	}}
	if facts, kept := pluginContentLaw(m, &ownOut); kept != 4 || len(facts) != 2 {
		t.Fatalf("a member's own extra type is kept (the drop above is G8's, not a refusal of extra types): kept=%d facts=%+v", kept, facts)
	}
}
