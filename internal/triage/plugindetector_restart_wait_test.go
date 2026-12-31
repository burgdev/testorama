package triage

// plugindetector_restart_wait_test.go — fix-plugin-restart-retry: the
// rulings' NUMBERS (design R2–R5), pinned white-box over the retry set's
// own surface (pluginRetryPrune, pluginRetryMembers) with no plugin
// process: the ladder, the due filter, the window, the share, the
// owner-gone verdict, the waitable states, and the landing's guard.

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/plugin"
)

// ageRetrySeat moves a waiting seat's clock readings back by since and
// due (white-box: the set is the service's own, under its own lock).
func (e *typedEnv) ageRetrySeat(t *testing.T, producer, org, id string, since, due time.Duration) {
	t.Helper()
	e.svc.pluginMu.Lock()
	defer e.svc.pluginMu.Unlock()
	se, ok := e.svc.pluginRetry[pluginRetryKey{producer: producer, org: org}][id]
	if !ok {
		t.Fatalf("harness: %s has no retry seat under (%s, %s)", id, producer, org)
	}
	se.since -= since.Milliseconds()
	se.due -= due.Milliseconds()
	e.svc.pluginRetry[pluginRetryKey{producer: producer, org: org}][id] = se
}

// retrySeat answers the result's seat under (producer, org).
func (e *typedEnv) retrySeat(t *testing.T, producer, org, id string) pluginRetryEntry {
	t.Helper()
	e.svc.pluginMu.Lock()
	defer e.svc.pluginMu.Unlock()
	se, ok := e.svc.pluginRetry[pluginRetryKey{producer: producer, org: org}][id]
	if !ok {
		t.Fatalf("harness: %s has no retry seat under (%s, %s)", id, producer, org)
	}
	return se
}

// TestPluginRestartWaitBacksOffAndIsBounded — the spec's scenarios "The
// wait is bounded" and "The backoff paces the wait", and the rulings'
// states. Each leg names the mutant it reds under.
func TestPluginRestartWaitBacksOffAndIsBounded(t *testing.T) {
	e := newTypedEnv(t)
	ctx := context.Background()
	key := pluginRetryKey{producer: trDetProducer, org: trDefaultOrg}
	held := map[pluginRetryKey]map[string]bool{key: {"w1": true}}

	// R4 THE LADDER: 2 s doubling to the 15 s cap (a changed rung reds)
	for n, want := range []time.Duration{2 * time.Second, 4 * time.Second, 8 * time.Second, 15 * time.Second, 15 * time.Second, 15 * time.Second} {
		if got := pluginRestartWaitRung(n); got != want {
			t.Fatalf("the rung after %d re-joins is %s, got %s", n, want, got)
		}
	}
	// R3 THE WINDOW: 60 s
	if pluginRestartWaitWindow != 60*time.Second {
		t.Fatalf("the wait's window is 60 s, got %s", pluginRestartWaitWindow)
	}

	// THE FIRST SIGHTING seats a waiting entry that is NOT due at once (the
	// backoff: the mutant that drops the due filter reds here)
	e.svc.pluginRetryPrune(nil, held, nil)
	if under := e.svc.retryCountUnder(trDetProducer, trDefaultOrg); under != 1 {
		t.Fatalf("a held result is seated on its first sighting, got %d seats", under)
	}
	if members := e.svc.pluginRetryMembers(); containsString(members, "w1") {
		t.Fatalf("not this batch: a sighting is due only after its first rung (2 s), got %v", members)
	}
	se := e.retrySeat(t, trDetProducer, trDefaultOrg, "w1")
	if lag := time.Duration(se.due-se.since) * time.Millisecond; lag != 2*time.Second {
		t.Fatalf("the first rung is 2 s after the sighting, got %s", lag)
	}
	if se.joins != 0 {
		t.Fatalf("a sighting is not a re-join: joins=%d", se.joins)
	}

	// THE RUNG DUE: the next batch re-joins it, finds the owner still
	// undescribed (held again) and advances ONE rung (4 s) — the mutant
	// that never advances reds here (the seat would stay due)
	e.ageRetrySeat(t, trDetProducer, trDefaultOrg, "w1", 0, 3*time.Second)
	if members := e.svc.pluginRetryMembers(); !containsString(members, "w1") {
		t.Fatalf("a waiting result whose rung is due re-joins the batch, got %v", members)
	}
	e.svc.pluginRetryPrune(nil, held, map[string]bool{"w1": true})
	se = e.retrySeat(t, trDetProducer, trDefaultOrg, "w1")
	if se.joins != 1 {
		t.Fatalf("a re-join that found the owner still undescribed counts one, got joins=%d", se.joins)
	}
	if lag := time.Duration(se.due-nowMillis()) * time.Millisecond; lag < 4*time.Second-time.Second || lag > 4*time.Second {
		t.Fatalf("the second rung is 4 s, got %s", lag)
	}
	if members := e.svc.pluginRetryMembers(); containsString(members, "w1") {
		t.Fatalf("not this batch again: the second rung paces the next re-join, got %v", members)
	}

	// R3 THE WINDOW: past 60 s from the sighting the wait ENDS at the read
	// — the sweep's from here (the mutant that drops the window reds here)
	e.ageRetrySeat(t, trDetProducer, trDefaultOrg, "w1", 61*time.Second, 61*time.Second)
	if members := e.svc.pluginRetryMembers(); containsString(members, "w1") {
		t.Fatalf("past the window the wait ends: the result is the sweep's, got %v", members)
	}
	if under := e.svc.retryCountUnder(trDetProducer, trDefaultOrg); under != 0 {
		t.Fatalf("past the window the seat leaves the set, got %d seats", under)
	}

	// THE OWNER GONE: a waiting result the batch examined (loaded) and
	// neither joined nor held leaves at once — stopped, disabled,
	// conflict, unregistered, or its project stopped enabling the type
	e.svc.pluginRetryPrune(nil, map[pluginRetryKey]map[string]bool{key: {"w2": true, "w3": true}}, nil)
	e.svc.pluginRetryPrune(nil, nil, map[string]bool{"w2": true})
	if under := e.svc.retryCountUnder(trDetProducer, trDefaultOrg); under != 1 {
		t.Fatalf("an examined waiting result whose owner is gone leaves; one not examined stays: got %d seats", under)
	}
	if members := e.svc.pluginRetryMembers(); containsString(members, "w2") || containsString(members, "w3") {
		t.Fatalf("w2 left, w3 waits on (not due, not examined): got %v", members)
	}

	// A JOINED waiting seat resets to a skipped one: the group's outcome
	// owns it from there (served: it leaves; skipped: every batch)
	e.svc.pluginRetryPrune(nil, map[pluginRetryKey]map[string]bool{key: {"w4": true}}, nil)
	e.svc.pluginRetryPrune(map[pluginRetryKey]map[string]bool{key: {"w4": true}}, nil, nil)
	if se := e.retrySeat(t, trDetProducer, trDefaultOrg, "w4"); se.since != 0 || se.due != 0 || se.joins != 0 {
		t.Fatalf("a joined waiting seat reads as a skipped one, got %+v", se)
	}

	// THE SHARE bounds waiting seats as it bounds skipped ones: with the
	// org's share full under the (producer, org), a held result past
	// pluginRetryOrgCap is not seated — the sweep's (the proposal's
	// "within pluginRetryOrgCap"). The skipped seats re-joined and joined
	// (today's liveness rule reads them as alive); the waiting one w3 is
	// not due, so the batch did not examine it and it waits on.
	g := &pluginGroup{org: trDefaultOrg, pluginID: trDetPlugin, producer: trDetProducer}
	joined := map[pluginRetryKey]map[string]bool{key: {}}
	for i := 0; i < pluginRetryOrgCap; i++ {
		id := fmt.Sprintf("share%04d", i)
		g.members = append(g.members, pluginGroupMember{req: FingerprintRequest{ResultID: id, ProjectID: "p1"}, project: "p1"})
		joined[key][id] = true
	}
	e.svc.pluginRetryNote(g, nil, g.members)
	joined[key]["w4"] = true // w4 is a skipped seat now: re-joined and joined, it stays
	if under := e.svc.retryCountUnder(trDetProducer, trDefaultOrg); under != pluginRetryOrgCap {
		t.Fatalf("harness: the org's share is full (skipped seats beside the waiting ones), got %d seats", under)
	}
	e.svc.pluginRetryPrune(joined, map[pluginRetryKey]map[string]bool{key: {"w_over": true}}, nil)
	if under := e.svc.retryCountUnder(trDetProducer, trDefaultOrg); under != pluginRetryOrgCap {
		t.Fatalf("a held result past the org's share is not seated (the sweep's), got %d seats", under)
	}
	if members := e.svc.pluginRetryMembers(); containsString(members, "w_over") || !containsString(members, "share0000") {
		t.Fatalf("the over-share result never re-joins; the skipped seats re-join every batch: got %v", members)
	}

	// THE SHARE IS ASKED OF THE UNSEATED ONLY (the review's F1): a seated
	// SKIPPED id held while the org's share is full BECOMES a waiting one,
	// in place — the share full of skipped seats above, every one of them
	// (and w4) held: the count stays at the share, each seat now waits on
	// its rung (a first sighting: since > 0, joins 0, one first rung
	// out), and the read answers NONE this batch. Left a skipped seat it
	// re-joined every poll, unpaced and unbounded, for as long as the
	// plugin was down. The mutant that drops `!seated &&` reds here: the
	// seats stay skipped and the read answers them all.
	heldAll := map[pluginRetryKey]map[string]bool{key: {"w4": true}}
	for _, m := range g.members {
		heldAll[key][m.req.ResultID] = true
	}
	e.svc.pluginRetryPrune(nil, heldAll, nil)
	if under := e.svc.retryCountUnder(trDetProducer, trDefaultOrg); under != pluginRetryOrgCap {
		t.Fatalf("a held skipped seat becomes a waiting one in place: the count stays at the org's share, got %d seats", under)
	}
	if members := e.svc.pluginRetryMembers(); len(members) != 0 {
		t.Fatalf("every seat under the share waits on its rung: the read answers none this batch, got %d (first %s)", len(members), members[0])
	}
	if se := e.retrySeat(t, trDetProducer, trDefaultOrg, "share0000"); se.since == 0 || se.joins != 0 || se.due-se.since != pluginRestartWaitRung(0).Milliseconds() {
		t.Fatalf("a held skipped seat reads as a first sighting (since > 0, joins 0, due one first rung out), got %+v", se)
	}

	// R2 THE WAITABLE STATES: loaded, starting, restarting, and running
	// without a valid describe wait; stopped, the stopping row, disabled,
	// conflict (an owned type whose config key is not: the review's F4),
	// an unowned name and an unregistered one never do
	reg := plugin.DetectorRegistration{State: plugin.StateRestarting}
	own := plugin.DetectorTypeRegistration{Owner: true}
	for _, c := range []struct {
		name  string
		state plugin.State
		tr    plugin.DetectorTypeRegistration
		ok    bool
		want  bool
	}{
		{"loaded", plugin.StateLoaded, own, true, true},
		{"starting", plugin.StateStarting, own, true, true},
		{"restarting", plugin.StateRestarting, own, true, true},
		{"running, describe not landed", plugin.StateRunning, plugin.DetectorTypeRegistration{Owner: true, State: plugin.DetectorStateUnavailable}, true, true},
		{"running, stopping", plugin.StateRunning, plugin.DetectorTypeRegistration{Owner: true, State: plugin.DetectorStateDown}, true, false},
		{"stopped", plugin.StateStopped, own, true, false},
		{"disabled", plugin.StateDisabled, own, true, false},
		{"conflict", plugin.StateRestarting, plugin.DetectorTypeRegistration{Owner: true, State: plugin.DetectorStateConflict}, true, false},
		{"not the owner", plugin.StateRestarting, plugin.DetectorTypeRegistration{}, true, false},
		{"unregistered", plugin.StateRestarting, own, false, false},
	} {
		reg.State = c.state
		if got := pluginRestartWaitable(reg, c.tr, c.ok); got != c.want {
			t.Fatalf("%s: waitable=%v, want %v", c.name, got, c.want)
		}
	}

	// R5 THE LANDING'S GUARD: a re-joined member's park whose fact did NOT
	// store is not touched — the sweep keeps its schedule and its attempts
	e.setPolicy(t, "p1", pluginPolicy(""))
	e.seedResultInOrg(t, "p1", "l1", "rs_nofact", "rs_nofactc", "failed", "boom nofact", "at NoFact.Code (n.ts:1)")
	now := nowMillis()
	if _, err := e.d.Write.ExecContext(ctx, e.d.Rebind(
		`INSERT INTO result_fp_parks (result_id, org_id, project_id, fp_type, detector_id, fp_gen, cause, attempts, parked_at, next_attempt_at, outcome)
		 VALUES (?, ?, 'p1', ?, ?, '', ?, 0, ?, ?, '')`), "rs_nofact", trDefaultOrg, trDetType, trDetProducer, ParkCauseProducerDown, now, now+parkMinRetryDeltaMs); err != nil {
		t.Fatalf("seed the open park: %v", err)
	}
	e.svc.pluginRetryLand(ctx, []string{"rs_nofact"})
	var attempts, next int64
	var resolved int64
	if err := e.d.Read.QueryRowContext(ctx,
		`SELECT attempts, next_attempt_at, COALESCE(resolved_at, 0) FROM result_fp_parks WHERE result_id = ? AND fp_type = ?`, "rs_nofact", trDetType).
		Scan(&attempts, &next, &resolved); err != nil {
		t.Fatal(err)
	}
	if attempts != 0 || next != now+parkMinRetryDeltaMs || resolved != 0 {
		t.Fatalf("a park whose fact did not store is the sweep's untouched: attempts=%d next=%d (want %d) resolved=%d", attempts, next, now+parkMinRetryDeltaMs, resolved)
	}
}
