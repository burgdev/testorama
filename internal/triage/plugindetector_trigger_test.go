package triage

// plugindetector_trigger_test.go — THE SEED DISCOVERY'S PLUGIN LEG
// (add-detector-plugin-protocol, design section 9): the activation
// event promises that N projects re-seed, and the re-seed is the seed
// job's (the same re-keying the JS detectors use). Until the leg the
// discovery hashed the four policy planes and the JS detectors' active
// generations only, so a plugin generation bump or an ownership change
// moved nothing: the unit re-seeded at the next UNRELATED policy write
// or a restart, never at the change (the fix round's oracles forced the
// rescan, which is why they passed). These oracles never force one and
// never write a policy after the change: the sweep's own NEXT TICK must
// discover the unit, through seedPlanesHash alone.
//
//   - T1 (leg a, the booked generations): a generation bump is booked
//     and the next tick discovers the unit pending; the marker ends
//     `<producer>@p<new>.g<marker>`. MUTANT KILLED: leg (a) removed.
//   - T2 (leg b, the live owner table): the owner moves from A to B
//     under the SAME generation string, B's row already booked while it
//     was a conflict loser; the next tick discovers the unit pending and
//     the marker ends `<B>/<detectorId>@p1.g0`. MUTANT KILLED: leg (b)
//     removed.
//   - T3 (the churn): a respawn's describe gap removes the owner for one
//     tick; a draining queue survives the two rescans (the gap's and the
//     return's) — a not-yet-seeded unit is discovered again once the
//     owner returns (the markers answer), nothing is lost, nothing is
//     seeded twice.
//
// THE RE-ARM IS AVOIDED ON PURPOSE. The operator's disable → enable
// (host_admin.go) raced in every probe this lane ran (3 of 3): the OLD
// supervise loop wakes on the disable's kill after the re-arm landed,
// reads a state that is no longer `disabled`, detaches the NEW process's
// handle, counts a crash and respawns a second process — the audit
// trail api_disabled, api_enabled, crashed, started, restarted and three
// spawn epochs. That is the host's (zone P; reported, not touched here).
// The oracles therefore reach their plugin changes through paths that
// stay inside ONE supervise loop: T1 and T2 through a NEW host (the
// reload the server performs), T3 through a wrapper host that renders
// the snapshot's view of a describe gap; the real respawn is driven end
// to end by the server oracle S1.
//
// Plus the scan's measured cost (TestSeedScanCostPerThousandProjects):
// the leg's churn is one discovery scan per hash move, so the scan's
// price decides whether a debounce is owed.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/plugin"
)

// trigPluginB is the second declarer of the ownership oracle (T2): the
// same type (plugin:failing-file) and the same generation ('1') as
// trDetPlugin, an id that sorts AFTER it — the conflict loser while both
// are loaded, the owner once trDetPlugin is gone.
const trigPluginB = "testorama.zeta"

// --- the helpers -----------------------------------------------------------------

// trigBookGeneration writes one producer's booked generation the way the
// SERVER's booking does (routes_plugin.go, bookPluginGeneration: the two
// settings writes pluginGenInsert / pluginGenFlip): an absent row records
// the first sight; a differing value flips the row (a compare-and-set on
// the stored value); the same value is a no-op. The triage package has no
// server (the server oracle S1 runs the real booking end to end), so the
// unit oracles write the row themselves — in the server's exact shape.
func trigBookGeneration(t *testing.T, e *seedEnv, producer, generation string) {
	t.Helper()
	ctx := context.Background()
	row := pluginGenRowPrefix + producer
	var stored string
	err := e.d.Read.QueryRowContext(ctx, e.d.Rebind(`SELECT value FROM settings WHERE name = ?`), row).Scan(&stored)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		if _, werr := e.d.Write.ExecContext(ctx, e.d.Rebind(
			`INSERT INTO settings (name, value, secret, updated_at, updated_by) VALUES (?, ?, 0, ?, ?)
			 ON CONFLICT(name) DO NOTHING`), row, generation, nowMillis(), ActorSystem); werr != nil {
			t.Fatalf("record %s: %v", row, werr)
		}
	case err != nil:
		t.Fatalf("read %s: %v", row, err)
	case stored == generation:
		return
	default:
		res, uerr := e.d.Write.ExecContext(ctx, e.d.Rebind(
			`UPDATE settings SET value = ?, updated_at = ?, updated_by = ? WHERE name = ? AND value = ?`),
			generation, nowMillis(), ActorSystem, row, stored)
		if uerr != nil {
			t.Fatalf("flip %s: %v", row, uerr)
		}
		if n, _ := res.RowsAffected(); n != 1 {
			t.Fatalf("the flip is a compare-and-set on the stored value: %d rows moved, want 1", n)
		}
	}
}

// trigHash answers the discovery's current planes hash (the function
// under test — a read, never a forced rescan).
func (e *seedEnv) trigHash(t *testing.T) string {
	t.Helper()
	h, err := e.svc.seedPlanesHash(context.Background())
	if err != nil {
		t.Fatalf("seedPlanesHash: %v", err)
	}
	return h
}

// trigRecordedHash answers the hash the last discovery recorded.
func (e *seedEnv) trigRecordedHash() string {
	e.svc.seedState.mu.Lock()
	defer e.svc.seedState.mu.Unlock()
	return e.svc.seedState.planesHash
}

// trigQueueHas reports whether the pending queue holds one unit.
func (e *seedEnv) trigQueueHas(project, fpType string) bool {
	e.svc.seedState.mu.Lock()
	defer e.svc.seedState.mu.Unlock()
	for _, u := range e.svc.seedState.pending {
		if u.project == project && u.fpType == fpType {
			return true
		}
	}
	return false
}

// trigQueueNames lists the queue's units (for the failure messages).
func (e *seedEnv) trigQueueNames() string {
	e.svc.seedState.mu.Lock()
	defer e.svc.seedState.mu.Unlock()
	names := make([]string, 0, len(e.svc.seedState.pending))
	for _, u := range e.svc.seedState.pending {
		names = append(names, u.project+"/"+u.fpType)
	}
	return "[" + strings.Join(names, " ") + "]"
}

// trigQueuedOf answers the projects whose unit of the type sits in the
// queue (a set: the queue's rotation order is the deferral's business).
func (e *seedEnv) trigQueuedOf(fpType string) map[string]bool {
	e.svc.seedState.mu.Lock()
	defer e.svc.seedState.mu.Unlock()
	out := map[string]bool{}
	for _, u := range e.svc.seedState.pending {
		if u.fpType == fpType {
			out[u.project] = true
		}
	}
	return out
}

// trigMarkerLeg answers the marker's generation leg ("" when absent).
func (e *seedEnv) trigMarkerLeg(t *testing.T, project, fpType string) string {
	t.Helper()
	m := e.svc.readSeedMarker(context.Background(), project, fpType)
	if m.CompletedAt == 0 {
		return ""
	}
	return m.FPGen
}

// trigDrainWindows ticks until the queue holds nothing but the plugin
// type's units. The plugin's in-flight lock is HELD meanwhile (the
// caller holds it): the window units of the default posture — top,
// bottom — seed through the sync formula, while each plugin unit the
// rotation reaches DEFERS and goes back to the tail, so the queue ends
// holding exactly the plugin units, none of them seeded. Fatal if any
// window unit is still queued after the bound (the discovery is
// idempotent and each tick drains one unit).
func (e *seedEnv) trigDrainWindows(t *testing.T, fpType string) {
	t.Helper()
	for i := 0; i < 16; i++ {
		e.svc.seedState.mu.Lock()
		windows := 0
		for _, u := range e.svc.seedState.pending {
			if u.fpType != fpType {
				windows++
			}
		}
		e.svc.seedState.mu.Unlock()
		if windows == 0 {
			return
		}
		e.seedTick(t)
	}
	t.Fatalf("the window units never drained: queue %s", e.trigQueueNames())
}

// trigAbsentHost is the wrapper host of the describe gap (T3): the REAL
// host behind a snapshot the test can make read one plugin as ABSENT —
// declared, not described, no generation: exactly the view a respawn's
// gap gives the seed path (pluginIdentityFor answers false; the type's
// wanted tag is empty), without a process dying for it. The providers
// and the spawn epochs stay the real host's, so a call made while the
// plugin reads present is served by the real process. The server oracle
// S1 drives the real respawn end to end; the fix-round oracles drive the
// real crash gap for the call path (plugindetector_fixround_test.go).
type trigAbsentHost struct {
	PluginHost
	mu     sync.Mutex
	absent map[string]bool // plugin id → reads absent
}

func (w *trigAbsentHost) DetectorSnapshot() *plugin.DetectorSnapshot {
	snap := w.PluginHost.DetectorSnapshot()
	w.mu.Lock()
	absent := w.absent
	w.mu.Unlock()
	if len(absent) == 0 {
		return snap
	}
	cp := &plugin.DetectorSnapshot{Detectors: make([]plugin.DetectorRegistration, len(snap.Detectors))}
	for i, reg := range snap.Detectors {
		cp.Detectors[i] = reg
		cp.Detectors[i].Types = append([]plugin.DetectorTypeRegistration(nil), reg.Types...)
		if !absent[reg.PluginID] {
			continue
		}
		// the gap's view: the manifest's half stays (the owner, the roles),
		// the described half is gone — as Host.DetectorSnapshot renders a
		// plugin whose process is restarting or starting (design 2.1)
		cp.Detectors[i].Described = false
		cp.Detectors[i].Compiled = nil
		cp.Detectors[i].Desc = plugin.DetectorDescriptor{ID: reg.DetectorID}
		cp.Detectors[i].State = plugin.StateRestarting
		for j := range cp.Detectors[i].Types {
			cp.Detectors[i].Types[j].State = plugin.DetectorStateUnavailable
		}
	}
	return cp
}

// setAbsent makes the plugin read absent (true) or present (false).
func (w *trigAbsentHost) setAbsent(pluginID string, absent bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.absent == nil {
		w.absent = map[string]bool{}
	}
	if absent {
		w.absent[pluginID] = true
		return
	}
	delete(w.absent, pluginID)
}

// --- T1: leg (a), the booked generations -----------------------------------------

// TestPluginSeedTriggerGenerationBumpIsDiscoveredByTheNextTick — T1.
// The window is seeded under generation 1 (the marker's leg names the
// producer ahead of it) and the queue is idle. THE BUMP: the plugin is
// replaced by one whose process describes generation 2 — the reload the
// server performs on an upgrade (a NEW host; AttachPluginDetectors is
// its call), one supervise loop, no re-arm. NO tick ran between the two
// hosts, and leg (b) is the owner table alone — which the bump did not
// change — so the hash is UNMOVED until the booking lands: the booking
// is what moves it, and the sweep's NEXT TICK (no forced rescan, no
// policy write) discovers the unit pending and seeds the window under
// p2. MUTANT: leg (a) removed leaves the hash still and the marker at
// p1 for good.
func TestPluginSeedTriggerGenerationBumpIsDiscoveredByTheNextTick(t *testing.T) {
	e := newSeedEnv(t)
	ctx := context.Background()
	startPlugins(t, e.svc, false, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary"})
	trigBookGeneration(t, e, trDetProducer, "1") // the server's first sight
	e.seedFew(t, 3)
	e.setPolicy(t, "p1", pluginPolicy(""))
	e.seedDrain(t)
	if leg := e.trigMarkerLeg(t, "p1", trDetType); leg != trDetProducer+"@p1.g0" {
		t.Fatalf("harness: the window seeds under generation 1, the marker's leg producer ahead: %q", leg)
	}
	before := e.trigHash(t)

	// THE BUMP: the reload builds a NEW host whose process describes
	// generation 2. NO tick runs between the two hosts.
	e.svc.AttachPluginDetectors(nil)
	startPlugins(t, e.svc, false, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary",
		env: map[string]string{"TESTPLUGIN_DETECTOR_GENERATION": "2"}})
	if reg, tr, ok := e.svc.pluginSnapshotFresh().Type(trDetType); !ok || !tr.Owner || !reg.Described || reg.Desc.Generation != "2" {
		t.Fatalf("harness: the new host owns the type and describes generation 2: owner=%v described=%v generation=%q", tr.Owner, reg.Described, reg.Desc.Generation)
	}
	// the bump ALONE moves nothing here: leg (b) is the owner table (type →
	// producer), unchanged by the upgrade, and no row was booked yet
	if after := e.trigHash(t); after != before {
		t.Fatalf("leg (b) is the owner table alone: a bump the booking has not recorded must not move the hash through it")
	}
	// THE BOOKING (the server's write, in its exact shape)
	trigBookGeneration(t, e, trDetProducer, "2")
	bumped := e.trigHash(t)
	if bumped == before {
		t.Fatalf("LEG (a): the booked generation's flip alone must move the planes hash — without it the re-seed waits for an unrelated policy write")
	}

	// THE NEXT TICK (discovery + one unit), the bridge's in-flight lock
	// HELD so the discovery is observable as a PENDING unit: the tick
	// defers instead of seeding, and leaves the marker untouched
	lock := e.svc.pluginFlightLock(trDetPlugin)
	lock.Lock()
	e.seedTick(t)
	if got := e.trigRecordedHash(); got != bumped {
		t.Fatalf("the next tick's discovery must run on the moved hash: recorded %s, want %s", got, bumped)
	}
	if !e.trigQueueHas("p1", trDetType) {
		t.Fatalf("the next tick must discover the enabling project's unit pending (no forced rescan, no policy write): queue %s", e.trigQueueNames())
	}
	if leg := e.trigMarkerLeg(t, "p1", trDetType); leg != trDetProducer+"@p1.g0" {
		t.Fatalf("a deferred tick leaves the marker untouched: %q", leg)
	}
	lock.Unlock()

	// the lock free: the unit runs under the NEW generation
	e.seedTick(t)
	m := e.svc.readSeedMarker(ctx, "p1", trDetType)
	if m.CompletedAt == 0 || m.FPGen != trDetProducer+"@p2.g0" {
		t.Fatalf("after the sweep the marker's tag names the new generation (producer ahead): %+v", m)
	}
	if n := e.count(t, `SELECT COUNT(*) FROM result_fingerprints WHERE fp_type = '`+trDetType+`' AND detector_id = '`+trDetProducer+`' AND fp_gen = 'p2.g0'`); n != 3 {
		t.Fatalf("the window re-derives under p2.g0: %d rows, want 3", n)
	}
	if n := e.count(t, `SELECT COUNT(*) FROM result_fingerprints WHERE fp_type = '`+trDetType+`' AND detector_id = '`+trDetProducer+`' AND fp_gen = 'p1.g0'`); n != 3 {
		t.Fatalf("the generation-1 facts stay frozen beside the new ones: %d rows, want 3", n)
	}
	e.seedDiscoverOnly(t)
	if e.svc.seedHasPending() {
		t.Fatalf("under the new marker the unit reads current: queue %s", e.trigQueueNames())
	}
}

// --- T2: leg (b), the live owner table -------------------------------------------

// TestPluginSeedTriggerOwnershipChangeIsDiscoveredByTheNextTick — T2.
// Two loaded plugins declare the type; the id-sorted first (A) owns it
// and seeds the window; B's generation row was booked while it was a
// conflict loser (the host reports every spawn's describe). The reload
// that removes A builds a NEW host (the server's call stands in for it):
// B owns, under the SAME generation string, and no row moves — leg (a)
// is blind here by construction. Leg (b) sees the owner table's change,
// and the sweep's NEXT TICK discovers the unit pending (the marker's leg
// still names A) and seeds under B. MUTANT: leg (b) removed leaves the
// hash still and B's facts never land in the window.
func TestPluginSeedTriggerOwnershipChangeIsDiscoveredByTheNextTick(t *testing.T) {
	e := newSeedEnv(t)
	ctx := context.Background()
	producerB := trigPluginB + "/failing-file"
	startPlugins(t, e.svc, false,
		triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary"},
		triagePlugin{id: trigPluginB, slug: "failing-file", role: "primary"})
	trigBookGeneration(t, e, trDetProducer, "1")
	trigBookGeneration(t, e, producerB, "1") // the loser's row books too
	e.seedFew(t, 3)
	e.setPolicy(t, "p1", pluginPolicy(""))
	e.seedDrain(t)
	if leg := e.trigMarkerLeg(t, "p1", trDetType); leg != trDetProducer+"@p1.g0" {
		t.Fatalf("harness: the id-sorted first plugin owns the type and seeds the window: marker leg %q", leg)
	}
	before := e.trigHash(t)

	// THE OWNERSHIP CHANGE: A's manifest leaves the plugin directory and
	// the reload builds a NEW host (AttachPluginDetectors is the server's
	// call at every load and reload; the second fixture stands in for it)
	e.svc.AttachPluginDetectors(nil)
	startPlugins(t, e.svc, false, triagePlugin{id: trigPluginB, slug: "failing-file", role: "primary"})
	if reg, tr, ok := e.svc.pluginSnapshotFresh().Type(trDetType); !ok || !tr.Owner || reg.ProducerID != producerB || reg.Desc.Generation != "1" {
		t.Fatalf("harness: B owns the type after the reload, describing the same generation: owner=%v producer=%s generation=%q", tr.Owner, reg.ProducerID, reg.Desc.Generation)
	}
	moved := e.trigHash(t)
	if moved == before {
		t.Fatalf("LEG (b): the live owner table's change alone must move the planes hash — both booked rows still read 1, so leg (a) sees nothing here")
	}

	// THE NEXT TICK, B's in-flight lock HELD so the discovery is
	// observable as a PENDING unit
	lock := e.svc.pluginFlightLock(trigPluginB)
	lock.Lock()
	e.seedTick(t)
	if got := e.trigRecordedHash(); got != moved {
		t.Fatalf("the next tick's discovery must run on the moved hash: recorded %s, want %s", got, moved)
	}
	if !e.trigQueueHas("p1", trDetType) {
		t.Fatalf("the next tick must discover the unit pending (the marker's leg names the removed owner): queue %s", e.trigQueueNames())
	}
	if leg := e.trigMarkerLeg(t, "p1", trDetType); leg != trDetProducer+"@p1.g0" {
		t.Fatalf("a deferred tick leaves the marker untouched: %q", leg)
	}
	lock.Unlock()

	e.seedTick(t)
	m := e.svc.readSeedMarker(ctx, "p1", trDetType)
	if m.CompletedAt == 0 || m.FPGen != producerB+"@p1.g0" {
		t.Fatalf("the marker ends under the new owner: %+v, want leg %s", m, producerB+"@p1.g0")
	}
	if n := e.count(t, `SELECT COUNT(*) FROM result_fingerprints WHERE fp_type = '`+trDetType+`' AND detector_id = '`+producerB+`' AND fp_gen = 'p1.g0'`); n != 3 {
		t.Fatalf("the new owner's facts land in the window under ITS identity: %d rows, want 3", n)
	}
	if n := e.count(t, `SELECT COUNT(*) FROM result_fingerprints WHERE fp_type = '`+trDetType+`' AND detector_id = '`+trDetProducer+`'`); n != 3 {
		t.Fatalf("the removed owner's frozen facts stay as they were (never rewritten, never matched under B): %d rows, want 3", n)
	}
	e.seedDiscoverOnly(t)
	if e.svc.seedHasPending() {
		t.Fatalf("under the new owner's marker the unit reads current: queue %s", e.trigQueueNames())
	}
}

// --- T3: the churn — a draining queue survives the describe gap ------------------

// TestPluginSeedTriggerRespawnGapKeepsTheDrainingQueue — T3. Three
// projects enable the type. The queue drains with the plugin's lock
// held (the window units seed, the plugin units defer and rotate), then
// ONE plugin unit seeds under the owner (its marker names the owner's
// identity) and two are not yet. Then the respawn gap: the wrapper host
// renders the plugin absent — declared, not described, the view a
// respawn's describe gap gives — for one tick. The gap moves the hash
// (the owner is absent from leg (b)): its rescan re-derives the queue
// from the markers — the seeded unit reads pending again (no described
// generation is never current), the two others never left — and the
// head defers, nothing runs. The return moves the hash back: its rescan
// re-derives the queue again — the seeded unit is CURRENT once more (its
// marker names the returned owner's identity) and the two others are
// discovered again from their absent markers — and the drain resumes
// under the returned owner. No unit is lost, no fact is seeded twice.
func TestPluginSeedTriggerRespawnGapKeepsTheDrainingQueue(t *testing.T) {
	e := newSeedEnv(t)
	ctx := context.Background()
	fx := startPlugins(t, e.svc, false, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary"})
	w := &trigAbsentHost{PluginHost: fx.host}
	e.svc.AttachPluginDetectors(w) // the server's call, over the wrapper
	trigBookGeneration(t, e, trDetProducer, "1")
	projects := []string{"p1", "p2", "p3"}
	for _, p := range projects {
		e.setPolicy(t, p, pluginPolicy(""))
		for i := 0; i < 3; i++ {
			id := fmt.Sprintf("%s-g%d", p, i)
			e.seedResultInOrg(t, p, "l1", id, id+"c", "failed", "boom gap "+p, fmt.Sprintf("at Gap.Code (g.ts:%d)", i))
		}
	}
	e.seedDiscoverOnly(t)
	lock := e.svc.pluginFlightLock(trDetPlugin)
	lock.Lock()
	e.trigDrainWindows(t, trDetType) // the queue is the three plugin units, none seeded
	lock.Unlock()
	e.seedTick(t) // the head seeds under the owner: the queue is DRAINING
	seeded := ""
	for _, p := range projects {
		if leg := e.trigMarkerLeg(t, p, trDetType); leg != "" {
			if seeded != "" || leg != trDetProducer+"@p1.g0" {
				t.Fatalf("harness: exactly the head seeds under the owner's identity: %s reads %q (already %q)", p, leg, seeded)
			}
			seeded = p
		}
	}
	if seeded == "" {
		t.Fatalf("harness: the head unit seeds under the owner: queue %s", e.trigQueueNames())
	}
	rest := map[string]bool{}
	for _, p := range projects {
		if p != seeded {
			rest[p] = true
		}
	}
	if q := e.trigQueuedOf(trDetType); len(q) != 2 || !sameKeys(q, rest) {
		t.Fatalf("harness: two units are not yet seeded: queue %s", e.trigQueueNames())
	}
	before := e.trigHash(t)

	// THE GAP: the owner is absent (declared, not described)
	w.setAbsent(trDetPlugin, true)
	if reg, _, ok := e.svc.pluginSnapshotFresh().Type(trDetType); !ok || reg.Described {
		t.Fatalf("harness: the wrapper renders the plugin absent (declared, not described): described=%v", reg.Described)
	}
	gap := e.trigHash(t)
	if gap == before {
		t.Fatalf("the describe gap removes the owner and must move the planes hash (leg b is the DESCRIBED owner table — the seed path's own ownership)")
	}
	// THE GAP TICK: the rescan rebuilds the queue from the markers and the
	// head defers (no described generation: the sentinel, no marker, no call)
	e.seedTick(t)
	if got := e.trigRecordedHash(); got != gap {
		t.Fatalf("the gap tick's discovery must run on the moved hash: recorded %s, want %s", got, gap)
	}
	if q := e.trigQueuedOf(trDetType); len(q) != 3 {
		t.Fatalf("the gap's rescan keeps every unit: the seeded one reads pending again, the others never left: queue %s", e.trigQueueNames())
	}
	for p := range rest {
		if leg := e.trigMarkerLeg(t, p, trDetType); leg != "" {
			t.Fatalf("nothing seeds in the gap: %s's marker %q", p, leg)
		}
	}
	// THE RETURN: the plugin reads present again (the respawn's describe)
	w.setAbsent(trDetPlugin, false)
	if reg, _, ok := e.svc.pluginSnapshotFresh().Type(trDetType); !ok || !reg.Described || reg.Desc.Generation != "1" {
		t.Fatalf("harness: the returned owner describes generation 1: described=%v generation=%q", reg.Described, reg.Desc.Generation)
	}
	back := e.trigHash(t)
	if back == gap {
		t.Fatalf("the owner's return must move the planes hash back")
	}
	// THE RETURN TICK: the rescan re-derives — the seeded unit current
	// again (its marker names the returned owner's identity), the other
	// two pending from their absent markers — and the head of them seeds
	e.seedTick(t)
	if got := e.trigRecordedHash(); got != back {
		t.Fatalf("the return tick's discovery must run on the moved hash: recorded %s, want %s", got, back)
	}
	q := e.trigQueuedOf(trDetType)
	if len(q) != 1 || q[seeded] {
		t.Fatalf("the return's rescan re-derives the queue: the seeded unit is current, the not-yet-seeded ones are discovered again (one seeds on this tick): queue %s", e.trigQueueNames())
	}
	var nowSeeded int
	for p := range rest {
		if leg := e.trigMarkerLeg(t, p, trDetType); leg == trDetProducer+"@p1.g0" {
			nowSeeded++
		} else if leg != "" {
			t.Fatalf("%s seeds under the returned owner: marker leg %q", p, leg)
		}
	}
	if nowSeeded != 1 {
		t.Fatalf("one of the two remaining units seeds on the return tick: %d seeded", nowSeeded)
	}
	// the last one follows; then the queue is empty and every unit is current
	e.seedTick(t)
	e.seedDiscoverOnly(t)
	if e.svc.seedHasPending() {
		t.Fatalf("every unit seeded: queue %s", e.trigQueueNames())
	}
	for _, p := range projects {
		if leg := e.trigMarkerLeg(t, p, trDetType); leg != trDetProducer+"@p1.g0" {
			t.Fatalf("%s's marker names the returned owner's identity: %q", p, leg)
		}
		var rows, distinct int64
		if err := e.d.Read.QueryRowContext(ctx, `SELECT COUNT(*), COUNT(DISTINCT result_id) FROM result_fingerprints
			WHERE fp_type = '`+trDetType+`' AND detector_id = '`+trDetProducer+`' AND result_id IN (SELECT id FROM test_results WHERE project_id = '`+p+`')`).Scan(&rows, &distinct); err != nil {
			t.Fatal(err)
		}
		if rows != 3 || distinct != 3 {
			t.Fatalf("%s: three facts under the returned owner, one per failure, none seeded twice: rows=%d distinct=%d", p, rows, distinct)
		}
	}
	if n := e.count(t, `SELECT COUNT(*) FROM result_fingerprints WHERE fp_type = '`+trDetType+`' AND detector_id <> ''`); n != 9 {
		t.Fatalf("the whole world holds exactly nine plugin facts (three projects × three failures): %d", n)
	}
	// the marker's own ledger: the first unit's pass ran ONCE (before the
	// gap) — its seeded count is its three, never six
	if m := e.svc.readSeedMarker(ctx, seeded, trDetType); m.Seeded != 3 {
		t.Fatalf("%s's marker records one pass of three facts: %+v", seeded, m)
	}
}

// sameKeys answers whether two string sets hold the same keys.
func sameKeys(a, b map[string]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for k := range a {
		if !b[k] {
			return false
		}
	}
	return true
}

// --- the churn's price: one discovery scan, measured -----------------------------

// TestSeedScanCostPerThousandProjects measures ONE seedScanProjects scan
// over 1,000 projects on SQLite — the price of every hash move the plugin
// leg can cause (a respawn costs up to two: the gap and the return) —
// and pins it under the sweep tick's budget (defaultSweep, settings.go:
// the cadence the sweep loop drives seedSweepTick at; a scan that
// outran it would starve the tick's own units and owe the leg a debounce,
// which the design adds none of). Two worlds, both at steady state (every
// marker current, so the scan reads and compares — the shape of a rescan
// after a plugin change): the STOCK world (1,000 projects with no stored
// policy: the default windows, two units each) and the PLUGIN world (the
// same 1,000 projects enabling the test plugin's type, a running and
// described plugin: three units each, one of them the plugin identity
// read). Each is scanned once warm (the page cache, the prepared
// statements) and then three times timed; the report names the
// minimum and the mean, per 1,000 projects, and lands in the file
// TESTORAMA_SEED_SCAN_REPORT names when the variable is set (go test
// shows a passing test's log only under -v).
func TestSeedScanCostPerThousandProjects(t *testing.T) {
	e := newSeedEnv(t)
	ctx := context.Background()
	const n = 1000
	now := nowMillis()
	tx, err := e.d.Write.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	stmt, err := tx.PrepareContext(ctx, e.d.Rebind(`INSERT INTO projects (id, name, created_at) VALUES (?, ?, ?)`))
	if err != nil {
		t.Fatal(err)
	}
	ids := make([]string, 0, n)
	for i := 0; i < n; i++ {
		id := fmt.Sprintf("cost%04d", i)
		if _, err := stmt.ExecContext(ctx, id, id, now); err != nil {
			t.Fatalf("project %s: %v", id, err)
		}
		ids = append(ids, id)
	}
	if err := stmt.Close(); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	scan := func() (time.Duration, int) {
		start := time.Now()
		pending, err := e.svc.seedScanProjects(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return time.Since(start), len(pending)
	}
	type sample struct {
		best, mean time.Duration
		units      int
	}
	measure := func(what string) sample {
		t.Helper()
		scan() // warm
		var s sample
		const runs = 3
		for i := 0; i < runs; i++ {
			d, units := scan()
			if s.best == 0 || d < s.best {
				s.best = d
			}
			s.mean += d
			s.units = units
			if d >= defaultSweep {
				t.Fatalf("%s: one discovery scan over 1,000 projects took %s — past the sweep tick's budget %s; the plugin leg owes a debounce", what, d, defaultSweep)
			}
		}
		s.mean /= runs
		return s
	}

	// THE STOCK WORLD: no stored policy, the default windows
	stock := measure("the stock world")
	if stock.units != 0 {
		t.Fatalf("harness: a stock project owns no unit (its facts seed at ingest): %d pending over 1,000 projects", stock.units)
	}

	// THE PLUGIN WORLD: every project enables the type, the plugin runs
	// and describes, and every marker is current (written the way the
	// pass writes them: the wanted config hash and the wanted tag)
	startPlugins(t, e.svc, false, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary"})
	trigBookGeneration(t, e, trDetProducer, "1")
	writeMarkers := func(t *testing.T, fn func(exec func(q string, args ...any) error)) {
		t.Helper()
		tx, err := e.d.Write.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tx.Rollback() }()
		fn(func(q string, args ...any) error {
			_, err := tx.ExecContext(ctx, e.d.Rebind(q), args...)
			return err
		})
		if err := tx.Commit(); err != nil {
			t.Fatal(err)
		}
	}
	writeMarkers(t, func(exec func(q string, args ...any) error) {
		for _, id := range ids {
			if err := exec(`INSERT INTO project_settings (project_id, key, value, updated_at, updated_by) VALUES (?, ?, ?, ?, 'test')`,
				id, ProjectFingerprintKey, pluginPolicy(""), nowMillis()); err != nil {
				t.Fatalf("policy %s: %v", id, err)
			}
		}
	})
	// the markers, through the service's own wanted values (the pass's
	// shape; a first discovery would otherwise queue 3,000 units and seed
	// them through the plugin — not this test's business)
	writeMarkers(t, func(exec func(q string, args ...any) error) {
		for _, id := range ids {
			cfg := e.svc.fpCfgFor(ctx, e.d.Read, id)
			for _, fpType := range []string{FPTypeTop, FPTypeBottom, trDetType} {
				hash, _ := e.svc.seedWantedConfig(ctx, id, fpType, cfg)
				m := seedMarker{ConfigHash: hash, CompletedAt: nowMillis()}
				if fpType == trDetType {
					m.FPGen = e.svc.seedPluginWantGen(ctx, id, fpType)
					if m.FPGen != trDetProducer+"@p1.g0" {
						t.Fatalf("harness: %s's wanted tag names the producer ahead of the generation: %q", id, m.FPGen)
					}
				}
				raw, err := json.Marshal(m)
				if err != nil {
					t.Fatal(err)
				}
				if err := exec(`INSERT INTO settings (name, value, secret, updated_at, updated_by) VALUES (?, ?, 0, ?, ?)`,
					seedMarkerKey(id, fpType), string(raw), nowMillis(), ActorSystem); err != nil {
					t.Fatalf("marker %s/%s: %v", id, fpType, err)
				}
			}
		}
	})
	pluginWorld := measure("the plugin world")
	if pluginWorld.units != 0 {
		t.Fatalf("harness: every plugin-world marker is current: %d pending over 1,000 projects", pluginWorld.units)
	}

	lines := []string{
		fmt.Sprintf("seedScanProjects over %d projects, SQLite (t.TempDir file db), steady state (no pending unit), warm:", n),
		fmt.Sprintf("  stock world  (no stored policy; 2 units/project):        min %8s   mean %8s   per 1,000 projects", stock.best, stock.mean),
		fmt.Sprintf("  plugin world (the type enabled, described; 3 units/project): min %8s   mean %8s   per 1,000 projects", pluginWorld.best, pluginWorld.mean),
		fmt.Sprintf("  sweep tick cadence (defaultSweep, settings.go): %s", defaultSweep),
	}
	report := strings.Join(lines, "\n")
	t.Log(report)
	if path := os.Getenv("TESTORAMA_SEED_SCAN_REPORT"); path != "" {
		if err := os.WriteFile(path, []byte(report+"\n"), 0o600); err != nil {
			t.Fatalf("write the scan report: %v", err)
		}
	}
}
