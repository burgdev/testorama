package triage

// plugindetector_restart_test.go — fix-plugin-restart-retry: a failure
// ingested while its plugin RESTARTS is served by the next batch after
// the plugin returns (design 4.2's "served by the next batch" covers a
// restart), never parked for the sweep's Δ (15 min by default), and the
// LANDING (design R5) resolves the park of every member a batch re-joins
// and serves — a restart wait's (first cell) and a budget or lock skip's
// (second cell) alike. The gap is deterministic: the crash-once double
// dies on its first detect and the host's backoff (raised to 4 s by the
// fixture) holds the plugin in `restarting` with no process attached; the
// respawn serves lawfully.

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/plugin"
)

// parkNextAttemptOf answers a result's plugin-type park row's
// next_attempt_at (the sweep's due time; 0 when the row is absent).
func (e *typedEnv) parkNextAttemptOf(t *testing.T, resultID string) int64 {
	t.Helper()
	var at int64
	if err := e.d.Read.QueryRowContext(context.Background(),
		`SELECT COALESCE(next_attempt_at, 0) FROM result_fp_parks WHERE result_id = ? AND fp_type = ?`, resultID, trDetType).Scan(&at); err != nil {
		return 0
	}
	return at
}

// defectStampOf answers the result's defect stamp ("" while unstamped).
func (e *typedEnv) defectStampOf(t *testing.T, resultID string) string {
	t.Helper()
	var id string
	if err := e.d.Read.QueryRowContext(context.Background(),
		`SELECT COALESCE(defect_id, '') FROM test_results WHERE id = ?`, resultID).Scan(&id); err != nil {
		t.Fatalf("defect stamp of %s: %v", resultID, err)
	}
	return id
}

// TestPluginRestartWaitIsServedByTheNextBatchAndLands — the spec's
// scenario "An ingest during a restart lands when the plugin returns".
// A detect call crashes the double and the host's 4 s backoff holds the
// plugin in `restarting`; a failure ingested IN THAT GAP parks as
// before (producer_down: the park stays the durable record) AND joins
// the batch's wait. A known defect claims the shape the lawful double
// answers for that failure (its Key is status + the first message line,
// hashed host-side). The plugin returns; the next poll — no sweep tick,
// no park interval — re-joins the result, the recovered plugin answers
// its fact, and the park resolves ATTACHED onto that defect in that
// batch. The sweep's due time was a park interval out (Δ ≥ 5 min), so
// nothing but the batch could have resolved it. The boundary rides
// along: the result whose SENT call crashed is the sweep's, as before
// (a sent call is served; F1's law stands).
//
// RED AT THE BASE (05ae312c): the ingested result joins no group (its
// owner is undescribed), is pruned from the retry set, and its park
// stays open with its due time a park interval out.
func TestPluginRestartWaitIsServedByTheNextBatchAndLands(t *testing.T) {
	e := newParkEnv(t)
	fx := startPlugins(t, e.svc, false, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary", mode: "crash-once",
		hostBackoff: 4 * time.Second, env: map[string]string{"TESTPLUGIN_SPAWN_FILE": filepath.Join(t.TempDir(), "spawns")}})
	e.setPolicy(t, "p1", pluginPolicy(""))

	// THE CRASH: the first detect is sent and the double dies on it; the
	// host's backoff holds the plugin in `restarting` (the respawn gap)
	e.seedResultInOrg(t, "p1", "l1", "rs_sent", "rs_sentc", "failed", "boom sent", "at Crash.Code (c.ts:1)")
	e.poll(t)
	if rows := e.asyncRows(t, "rs_sent"); len(rows) != 0 {
		t.Fatalf("harness: the crash-once double answers nothing to the call it dies on, got %+v", rows)
	}
	fx.waitState(t, trDetPlugin, plugin.StateRestarting, "the crash to register (the respawn gap)")

	// THE INGEST DURING THE RESTART: the result parks as before — the
	// park is the durable record a server restart cannot lose — with the
	// sweep's due time a park interval out
	e.seedResultInOrg(t, "p1", "l1", "rs_gap", "rs_gapc", "failed", "boom gap", "at Gap.Code (g.ts:1)")
	e.poll(t)
	// the sighting is inside that poll: this reading is no earlier than
	// the seat's own clock (the review's F3 — the wait below leans on it)
	sighted := time.Now()
	cause, outcome, resolvedAt := e.parkRowOf(t, "rs_gap")
	if cause != ParkCauseProducerDown || outcome != "" || resolvedAt != 0 {
		t.Fatalf("an ingest during the restart parks transiently (producer_down), unresolved: cause=%q outcome=%q resolved=%d", cause, outcome, resolvedAt)
	}
	if rows := e.asyncRows(t, "rs_gap"); len(rows) != 0 {
		t.Fatalf("nothing is sent for it while the plugin is down: got %+v", rows)
	}
	next := e.parkNextAttemptOf(t, "rs_gap")
	if lag := time.Duration(next-time.Now().UnixMilli()) * time.Millisecond; lag < parkMinRetryDeltaMs*time.Millisecond-10*time.Second {
		t.Fatalf("the park's due time is the sweep's Δ (a park interval out), got %s", lag)
	}
	// the defect the returned plugin's fact will attach to: the lawful
	// double's Key for this failure, hashed host-side
	wantHash := HostHashKey(trDetType, trDetProducer, "p1.g0", "failed\nboom gap\n")
	defectID := e.seedDefectClaiming(t, trDetType, wantHash, "Restart gap target")

	// THE PLUGIN RETURNS: by two stable facts (the epoch moved, the state
	// reads running) — the crash-once double serves lawfully from here
	waitFor(t, 15*time.Second, func() bool { return fx.host.SpawnEpoch(trDetPlugin) > 1 }, "the spawn epoch to move after the crash")
	fx.waitState(t, trDetPlugin, plugin.StateRunning, "the plugin to come back after the crash")

	// THE RETRY: one poll with no new event and NO sweep tick — the
	// waiting result re-joins the batch, the recovered plugin answers, and
	// the park resolves attached in that batch. The seat's first rung
	// falls 2 s after ITS sighting, inside the gap's poll above, while the
	// host's 4 s backoff runs from the CRASH, which came first: on a
	// loaded box the plugin is back before the rung is due, and the one
	// poll would find the seat not due (the review's F3). Wait the rung
	// out — sighted is no earlier than the sighting — then poll once.
	time.Sleep(time.Until(sighted.Add(2 * time.Second)))
	e.poll(t)
	rows := e.asyncRows(t, "rs_gap")
	if len(rows) != 1 || rows[0].hash != wantHash {
		t.Fatalf("the returned plugin's fact must store for the re-joined result under its own identity: got %+v", rows)
	}
	_, outcome, resolvedAt = e.parkRowOf(t, "rs_gap")
	if outcome != ParkOutcomeAttached || resolvedAt == 0 {
		t.Fatalf("the park resolves ATTACHED by the batch that served the re-joined result (no sweep tick ran): outcome=%q resolved=%d", outcome, resolvedAt)
	}
	if stamp := e.defectStampOf(t, "rs_gap"); stamp != defectID {
		t.Fatalf("the landed result attaches to the defect its plugin fact claims: stamp=%q want %s", stamp, defectID)
	}
	if members := e.svc.pluginRetryMembers(); containsString(members, "rs_gap") {
		t.Fatalf("a served member leaves the retry set, got %v", members)
	}
	// THE BOUNDARY: the result whose SENT call crashed is the sweep's — a
	// sent call is served (F1's law), its park is untouched by the batch
	if _, outcome, resolvedAt := e.parkRowOf(t, "rs_sent"); outcome != "" || resolvedAt != 0 {
		t.Fatalf("a result whose sent call crashed keeps its park for the sweep: outcome=%q resolved=%d", outcome, resolvedAt)
	}
}

// TestPluginRestartWaitLandingCoversASkippedMember — R5's wider half:
// the spec's scenario "A served re-joined member's park resolves at
// once" covers a result SKIPPED by the batch's own scheduling as much
// as one that waited on a restart. Here the skip is the one-in-flight
// lock (held by the test as the seed job's call holds it): the plugin
// runs and describes, but the group stops at gate (3) — nothing is
// sent, the result parks (no_fact_yet: the producer is healthy) and
// takes a SKIPPED seat. The lock gone, ONE poll — no sweep tick, no park
// interval — re-joins it, the lawful double answers its fact, and the
// park resolves ATTACHED onto the defect claiming that shape, in that
// batch. Before the landing's rule covered it the fact stored next batch
// while the attach waited the sweep: the same hollowness the restart
// wait closed.
//
// RED at the base (05ae312c: no landing — the park stays open) and
// under the mutant that lands a WAITING seat's members only
// (`typedPrePass` appends to rejoined only for a waiting seat).
func TestPluginRestartWaitLandingCoversASkippedMember(t *testing.T) {
	e := newParkEnv(t)
	fx := startPlugins(t, e.svc, false, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary"})
	e.setPolicy(t, "p1", pluginPolicy(""))
	fx.waitState(t, trDetPlugin, plugin.StateRunning, "the lawful double to run and describe")
	// the defect the served fact will attach to: the lawful double's Key
	// for this failure, hashed host-side
	wantHash := HostHashKey(trDetType, trDetProducer, "p1.g0", "failed\nboom skip\n")
	defectID := e.seedDefectClaiming(t, trDetType, wantHash, "Lock skip target")

	// THE SKIP: the plugin serves, but this batch's group stops at the
	// one-in-flight lock — nothing sent, no outcome; the result parks and
	// takes a skipped seat (re-joins every batch, its owner described)
	e.seedResultInOrg(t, "p1", "l1", "rs_skip", "rs_skipc", "failed", "boom skip", "at Skip.Code (s.ts:1)")
	lock := e.svc.pluginFlightLock(trDetPlugin)
	lock.Lock()
	e.poll(t)
	lock.Unlock()
	if rows := e.asyncRows(t, "rs_skip"); len(rows) != 0 {
		t.Fatalf("harness: nothing is sent behind the held lock, got %+v", rows)
	}
	cause, outcome, resolvedAt := e.parkRowOf(t, "rs_skip")
	if cause != ParkCauseNoFactYet || outcome != "" || resolvedAt != 0 {
		t.Fatalf("a lock-skipped result parks unresolved until served (no_fact_yet: the producer is healthy): cause=%q outcome=%q resolved=%d", cause, outcome, resolvedAt)
	}
	if members := e.svc.pluginRetryMembers(); !containsString(members, "rs_skip") {
		t.Fatalf("a lock-skipped result takes a skipped seat (the read answers it at once), got %v", members)
	}

	// THE LANDING: one poll, no new event and no sweep tick — the skipped
	// member re-joins, is served, and its park resolves ATTACHED in that
	// batch (the sweep's due time was a park interval out: nothing else
	// could have resolved it)
	e.poll(t)
	if rows := e.asyncRows(t, "rs_skip"); len(rows) != 1 || rows[0].hash != wantHash {
		t.Fatalf("the re-joined skipped member is served by the next batch: got %+v", rows)
	}
	_, outcome, resolvedAt = e.parkRowOf(t, "rs_skip")
	if outcome != ParkOutcomeAttached || resolvedAt == 0 {
		t.Fatalf("the park resolves ATTACHED by the batch that served the re-joined SKIPPED member (no sweep tick ran): outcome=%q resolved=%d", outcome, resolvedAt)
	}
	if stamp := e.defectStampOf(t, "rs_skip"); stamp != defectID {
		t.Fatalf("the landed result attaches to the defect its plugin fact claims: stamp=%q want %s", stamp, defectID)
	}
	if members := e.svc.pluginRetryMembers(); containsString(members, "rs_skip") {
		t.Fatalf("a served member leaves the retry set, got %v", members)
	}
}
