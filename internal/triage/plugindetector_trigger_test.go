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
// price decides whether a debounce is owed. The price is a budget oracle
// behind a quiet precondition (ruling R6's shape, the budget's comment
// at the file's end): under load the test skips with its reading, on a
// quiet box it asserts the pin, and its cost line always prints.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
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
	row := PluginGenRowPrefix + producer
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
	// the rescan is FORCED (seedRescan: the sweep's first tick after a
	// restart, or any planes move): an idle discovery with an unmoved
	// hash does not rescan at all (seedDiscover's unchangedIdle), so
	// through seedDiscoverOnly this read an empty queue without the scan
	// ever running
	e.seedRescan(t)
	if e.svc.seedHasPending() {
		t.Fatalf("under the new marker the unit reads current at a re-discovery: queue %s", e.trigQueueNames())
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
	e.seedRescan(t) // forced, as T1's
	if e.svc.seedHasPending() {
		t.Fatalf("under the new owner's marker the unit reads current at a re-discovery: queue %s", e.trigQueueNames())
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
	e.seedRescan(t) // forced, as T1's
	if e.svc.seedHasPending() {
		t.Fatalf("every unit seeded, every marker current at a re-discovery: queue %s", e.trigQueueNames())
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

// --- T4: the return lands between the discovery and the drain -------------------

// TestPluginSeedTriggerReturnBeforeTheDrainMakesNoCall — T4. One tick
// discovers and then drains, and a respawned plugin's describe can land
// between the two: the gap's scan queued the seeded unit (no described
// generation is never current), the drain runs under the returned owner,
// whose marker is current again. The drain drops the unit: the plugin is
// not called, so a crashing plugin gains no crash or breaker count from
// a pass that already completed, and the failure that arrived after the
// pass stays the consumer's and the park sweep's. The two halves are
// driven by hand (a whole tick would discover again and drop the unit
// itself). MUTANT KILLED: the drain's marker check removed.
func TestPluginSeedTriggerReturnBeforeTheDrainMakesNoCall(t *testing.T) {
	e := newSeedEnv(t)
	log := filepath.Join(t.TempDir(), "detect.log")
	fx := startPlugins(t, e.svc, false, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary",
		env: map[string]string{"TESTPLUGIN_DETECT_REQUEST_LOG": log}})
	w := &trigAbsentHost{PluginHost: fx.host}
	e.svc.AttachPluginDetectors(w) // the server's call, over the wrapper
	trigBookGeneration(t, e, trDetProducer, "1")
	e.setPolicy(t, "p1", pluginPolicy(""))
	e.seedResultInOrg(t, "p1", "l1", "g0", "g0c", "failed", "boom drain", "at Drain.Code (d.ts:0)")
	e.seedDiscoverOnly(t)
	e.trigDrainWindows(t, trDetType)
	e.seedTick(t) // the unit seeds under the owner
	if leg := e.trigMarkerLeg(t, "p1", trDetType); leg != trDetProducer+"@p1.g0" {
		t.Fatalf("harness: the unit seeds under the owner: marker leg %q", leg)
	}
	// a failure after the pass: a factless result the seed scan would find
	e.seedResultInOrg(t, "p1", "l1", "g1", "g1c", "failed", "boom later", "at Drain.Code (d.ts:1)")
	calls := func() int {
		raw, err := os.ReadFile(log) //nolint:gosec // G304: the test's own request log under its t.TempDir
		if err != nil {
			t.Fatalf("read the plugin's request log: %v", err)
		}
		return strings.Count(string(raw), "\n")
	}
	before := calls()

	// the discovery half runs in the gap
	w.setAbsent(trDetPlugin, true)
	e.seedDiscoverOnly(t)
	if !e.trigQueueHas("p1", trDetType) {
		t.Fatalf("harness: the gap's scan queues the seeded unit: queue %s", e.trigQueueNames())
	}
	// the describe lands, then the drain half of the same tick
	w.setAbsent(trDetPlugin, false)
	for {
		unit, ok := e.svc.seedNextUnit()
		if !ok {
			break
		}
		if err := e.svc.seedUnit(context.Background(), unit.project, unit.fpType); err != nil {
			t.Fatalf("drain %s/%s: %v", unit.project, unit.fpType, err)
		}
	}
	if n := calls(); n != before {
		t.Fatalf("a unit whose marker is current under the pinned identity calls no plugin: %d calls before the drain, %d after", before, n)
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

// THE SCAN'S BUDGET (law L3's form, as warmJobQuiet's in internal/script:
// a declared quiet reading with its date and its box, and what each
// bound proves; open question 10's shape, ruled per test).
//
// quiet box: 2026-11-29, the shared box at a one-minute load of 1.2 to
// 2.2, under -race, in the whole package's run
// ($TMPDIR/ats-37-quiet-before.log): the stock world's scan over 1,000
// projects read 1.15 s at best (mean 1.17 s), the plugin world's 2.86 s
// at best (mean 2.90 s); the probe 167 to 272 ms over every quiet run.
// A loaded box
// (2026-11-28, a load of 30): the plugin world's scan read 15.88 s,
// 5.5x the quiet reading, past the tick. The rig, one hog per core
// (scripts/stress-run.sh, 2026-11-29): the stock world's scan read
// 3.4 s at best, the plugin world's 8.3 s at best in the package's
// zone run ($TMPDIR/ats-37-rigf-after.log) and 18.4 s at best focused
// ($TMPDIR/ats-37-rig-cost-after.log), past the tick; the probe 657 ms
// to 1.9 s, the load 16 to 23: every reading of the box said busy, and
// the test skipped with its line. At HEAD the same test failed there
// at 15.40 s ($TMPDIR/ats-37-rigf-before.log).
//
//   - THE PIN is the sweep tick (defaultSweep, settings.go: 15 s). It
//     proves the leg owes no debounce: a scan that outran the tick
//     would starve the tick's own units. It is 5.2x the plugin world's
//     quiet reading.
//   - THE QUIET LINE is the measured quiet reading and a stated
//     margin (fix-micro-2026-12-05-tools, R6; it was a quarter of the pin,
//     3.75 s): the highest quiet reading of record, 4.04 s at best —
//     the plugin world's FIRST leg in the db-template landing train's
//     copy (2026-12-04, $TMPDIR/dbt-landing-logs/leaving-1.log: load
//     2.4 and probe 396 ms, both facts quiet; 4.03 s on the repeat,
//     leaving-2.log; the second legs read 2.92 s and 3.05 s, so the pin
//     held by them) — and a tenth over it: 4.44 s, what a QUIET box
//     asserts. The six quieter runs (2.39 to 3.03 s at best) read
//     1.47x to 1.85x under it. The line sits BETWEEN two readings,
//     and a test holds it there
//     (TestSeedScanQuietLineSitsBetweenTheReadingAndTheMutant): at or
//     above the reading of record, since a line under it reds a quiet
//     box on the scan's own quiet cost; under the named mutant's best
//     leg (4.66 s), since a line at or past it is a weaker pin than
//     the reading that names the defect. The room between it and the
//     pin is what a loaded box uses (the 15.88 s reading sits in it),
//     so on a quiet box a reading past the line is the scan, not the
//     box.
//     THE NAMED MUTANT lands here: the leg's cost doubled, in a
//     scratch edit of seed_job.go (the walk twice), read 4.66 to 6.11 s
//     at best on a quiet box, on both legs, and is red
//     ($TMPDIR/ats-37-mut-M1-after3.log); through HEAD's pin alone
//     (15 s, 5.2x the quiet reading) the same mutant passed
//     ($TMPDIR/ats-37-mut-M1-head.log, 4.84 s).
//   - THE QUIET PRECONDITION (ruling R6's shape; law L4 is kept: the
//     test never passes silently and never reds on a busy box) is three
//     facts of the box, read before each leg and again after a breach:
//     the host's one-minute load under a quarter of its cores (a host
//     without /proc/loadavg reads quiet), and the probe, 1,000 point
//     reads through the same driver on the same file (the scan's own
//     stuff, none of its code: a change in the scan cannot move it),
//     under one and a half times scanProbeQuiet; and THE DRIFT, the
//     probe after a leg against the test's FIRST reading of it (the
//     run's own calibration: no figure of another day): a quarter or
//     more slower, and the box changed under the leg, whatever the
//     absolute readings say. (The gate run of 2026-11-29 taught the
//     third fact: the probe read 215 ms before the legs and 358 to
//     390 ms after them, under the absolute lines, the load 4.2 to
//     4.7 under its line, and the plugin world read 4.81 s and 4.86 s
//     on a box no slower by birth than the quiet one; a quiet run
//     drifts at most 1.10x, the two load arrivals read 1.43x and
//     1.66x.) A reading past the quiet line on a box any fact calls
//     busy SKIPS with the measurement. A box quiet before and after a
//     breach gets THE LEG ONCE MORE (the precedent's one more job):
//     under the line again, the first leg was a burst the readings
//     missed and the pin holds; over it again on a box still quiet,
//     the scan outran its margin and the test fails naming every
//     reading.
//
// scanProbeQuiet is above every quiet reading of the probe (167 to
// 272 ms over the runs of 2026-11-29, on a box at a one-minute load of
// 0.8 to 4.5).
const scanProbeQuiet = 300 * time.Millisecond

// scanQuietLine is the line a quiet box asserts: the measured quiet
// reading (scanQuietReadingOfRecord) and a stated margin, a tenth.
// What it proves, and the readings it sits between, are the budget's
// second bullet above.
const scanQuietLine = 4440 * time.Millisecond

// scanQuietReadingOfRecord is the highest quiet reading of the plugin
// world's scan on record (4.04 s at best; the budget's second bullet):
// the line is never set under it.
const scanQuietReadingOfRecord = 4040 * time.Millisecond

// scanQuietMutantBestLeg is the named mutant's best leg on a quiet
// box (4.66 s at best; $TMPDIR/ats-37-mut-M1-after2.log): the line is
// never set at or past it.
const scanQuietMutantBestLeg = 4660 * time.Millisecond

// scanQuietShare is the line's share of the sweep tick, for the lines
// that name both (it was "a quarter" while the line was a quarter of
// the tick).
var scanQuietShare = fmt.Sprintf("%.2f", float64(scanQuietLine)/float64(defaultSweep))

// TestSeedScanQuietLineSitsBetweenTheReadingAndTheMutant holds the
// quiet line where the budget's second bullet sets it (fix-micro-2026-12-05-tools,
// R6): the line is derived from readings, so a hand that moves it past
// either one meets this test first. THE NAMED MUTANTS: M10, the line
// back at a quarter of the tick (3.75 s), reds the first law (a quiet
// box reds on the scan's own quiet cost of 4.04 s); M11, the line at
// 5 s, reds the second (the mutant's best leg, 4.66 s, would pass).
func TestSeedScanQuietLineSitsBetweenTheReadingAndTheMutant(t *testing.T) {
	t.Parallel()
	if scanQuietLine < scanQuietReadingOfRecord {
		t.Errorf("the quiet line %s is under the quiet reading of record %s: a quiet box would red on the scan's own quiet cost", scanQuietLine, scanQuietReadingOfRecord)
	}
	if scanQuietLine >= scanQuietMutantBestLeg {
		t.Errorf("the quiet line %s is at or past the named mutant's best leg %s: the pin would be weaker than the reading that names the defect", scanQuietLine, scanQuietMutantBestLeg)
	}
	if scanQuietLine >= defaultSweep {
		t.Errorf("the quiet line %s is at or past the sweep tick %s it is a share of", scanQuietLine, defaultSweep)
	}
	t.Logf("the quiet line %s = the reading of record %s and a tenth; %s of the sweep tick %s; the mutant's best leg %s", scanQuietLine, scanQuietReadingOfRecord, scanQuietShare, defaultSweep, scanQuietMutantBestLeg)
}

// hostLoad reads the host's one-minute load average where /proc is
// ("" elsewhere): the box's own account of its run queue, the figure
// the lanes and the rig's report line go by.
func hostLoad() string {
	raw, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return ""
	}
	f := strings.Fields(string(raw))
	if len(f) == 0 {
		return ""
	}
	return f[0]
}

// loadReadsQuiet is the first half of the quiet precondition: the load
// under a quarter of the cores (5 on the 20-core shared box), and never
// under 2, since the test's own run reads 1.2 to 2.5 on a quiet box. A
// host without /proc/loadavg, or a figure that does not parse, reads
// quiet: the probe is its other half.
func loadReadsQuiet(load string) bool {
	if load == "" {
		return true
	}
	v, err := strconv.ParseFloat(load, 64)
	if err != nil {
		return true
	}
	line := float64(runtime.NumCPU()) / 4
	if line < 2 {
		line = 2
	}
	return v < line
}

// scanProbe times 1,000 point reads of the settings table by name
// through the env's own read pool: the driver's speed on this file
// under the race detector, with none of the scan's code in the way.
// Every read must answer "no such row" (the keys are absent): any other
// error is the fixture's, not the box's, and is fatal.
func (e *seedEnv) scanProbe(t *testing.T, ctx context.Context) time.Duration {
	t.Helper()
	start := time.Now()
	for i := 0; i < 1000; i++ {
		// the absent key, BOUND (the statement is a constant with one
		// placeholder: nothing is ever interpolated into it)
		key := fmt.Sprintf("scan-probe:%d", i)
		var v string
		err := e.d.Read.QueryRowContext(ctx, e.d.Rebind(`SELECT value FROM settings WHERE name = ?`), key).Scan(&v)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			t.Fatalf("the probe's point read %d: %v", i, err)
		}
	}
	return time.Since(start)
}

// boxReading is the quiet precondition read at one moment.
type boxReading struct {
	load      string
	loadQuiet bool
	probe     time.Duration
}

// quiet answers whether both absolute facts read quiet (the probe under
// one and a half times its declared quiet reading).
func (r boxReading) quiet() bool { return r.loadQuiet && r.probe < scanProbeQuiet*3/2 }

// changedSince answers whether the box changed since the test's first
// reading: the probe a quarter slower or more. What it proves: the
// speed the legs ran at is not the speed the box had when the test
// calibrated itself, so the quiet line cannot be asserted on it. Quiet
// runs drift at most 1.10x; a load arriving under the legs reads
// 1.43x and more.
func (r boxReading) changedSince(first boxReading) bool { return r.probe*4 >= first.probe*5 }

func (r boxReading) String() string {
	load := r.load
	if load == "" {
		load = "none (no /proc/loadavg)"
	}
	state := "quiet"
	if !r.loadQuiet {
		state = "busy"
	}
	return fmt.Sprintf("load %s (%s against a quarter of the cores), the probe %s (busy past %s)", load, state, r.probe.Round(time.Millisecond), scanProbeQuiet*3/2)
}

// scanSample is one world's measurement: the best and the mean of its
// timed scans, and the units the scan queued.
type scanSample struct {
	best, mean time.Duration
	units      int
}

// pinVerdict is the pin's decision for one world: empty when the pin
// holds; otherwise the skip's or the failure's message, naming the
// readings (the caller applies it after the cost line has printed).
type pinVerdict struct {
	skip bool
	msg  string
}

// scanPinVerdict is the pin's leg behind the quiet precondition (R6's
// shape, as theBudgetLawOnAQuietBox's in internal/script). A reading
// under the quiet line holds on any box and says so. Over it, the box
// is read again: either fact saying busy, before the leg or after it,
// is a box the line cannot be asserted on, and the verdict is a SKIP
// naming the readings. A box quiet before and after gets THE LEG ONCE
// MORE (the precedent's one more job): a second leg under the line was
// a burst the box's readings missed between them, and the pin holds by
// it, both legs on the record; a second leg over it on a box still
// quiet is a box where the scan outran its margin, and the verdict is
// the failure. `again` runs the world's second leg and reads the box
// after it; the caller runs this verdict while the world still exists.
func scanPinVerdict(t *testing.T, world string, s scanSample, before, after, first boxReading, again func() (scanSample, boxReading)) pinVerdict {
	t.Helper()
	tick := "still inside the tick"
	if s.best >= defaultSweep {
		tick = "PAST the tick: the leg owes a debounce"
	}
	if s.best < scanQuietLine {
		t.Logf("the pin holds for the %s world: %s at best (mean %s) over 1,000 projects, under the quiet line of %s (%s of the sweep tick %s); the box read %s before the leg and %s after it", world, s.best, s.mean, scanQuietLine, scanQuietShare, defaultSweep, before, after)
		return pinVerdict{}
	}
	if !before.quiet() || !after.quiet() {
		return pinVerdict{skip: true, msg: fmt.Sprintf("under load, not asserted here: the %s world's discovery scan over 1,000 projects read %s at best (mean %s), past the quiet line of %s (%s of the sweep tick %s; %s); the box read %s before the leg and %s after it", world, s.best, s.mean, scanQuietLine, scanQuietShare, defaultSweep, tick, before, after)}
	}
	if after.changedSince(first) {
		return pinVerdict{skip: true, msg: fmt.Sprintf("the box changed under the leg, not asserted here: the %s world's discovery scan over 1,000 projects read %s at best (mean %s), past the quiet line of %s (%s of the sweep tick %s; %s); the probe read %s at the test's first reading and %s after the leg (a quarter slower or more), the box %s before the leg and %s after it", world, s.best, s.mean, scanQuietLine, scanQuietShare, defaultSweep, tick, first.probe.Round(time.Millisecond), after.probe.Round(time.Millisecond), before, after)}
	}
	second, last := again()
	if second.best < scanQuietLine {
		t.Logf("the %s world's first leg read %s at best, past the quiet line of %s (%s of the sweep tick); the leg once more, on a box quiet before and after, read %s at best (mean %s), under it: a burst the box's readings missed, not the scan. The pin holds by the second leg; both legs are on the record (the box read %s after it)", world, s.best, scanQuietLine, scanQuietShare, second.best, second.mean, last)
		return pinVerdict{}
	}
	if !last.quiet() || last.changedSince(first) {
		return pinVerdict{skip: true, msg: fmt.Sprintf("the box changed under the second leg, not asserted here: the %s world's discovery scan read %s at best, then %s at best over 1,000 projects, past the quiet line of %s (%s of the sweep tick %s); the box read %s before the first leg, %s after it and %s after the second (the probe %s at the test's first reading)", world, s.best, second.best, scanQuietLine, scanQuietShare, defaultSweep, before, after, last, first.probe.Round(time.Millisecond))}
	}
	return pinVerdict{msg: fmt.Sprintf("on a quiet box, twice: the %s world's discovery scan over 1,000 projects read %s at best (mean %s), then %s at best (mean %s), past the quiet line of %s (%s of the sweep tick %s; %s): the scan ate the margin a loaded box needs (2026-11-28: 15.88 s at a load of 30); the box read %s before the first leg, %s after it and %s after the second", world, s.best, s.mean, second.best, second.mean, scanQuietLine, scanQuietShare, defaultSweep, tick, before, after, last)}
}

// TestSeedScanCostPerThousandProjects measures ONE seedScanProjects scan
// over 1,000 projects on SQLite: the price of every hash move the plugin
// leg can cause (a respawn costs up to two: the gap and the return).
// Two worlds, both at steady state (every marker current, so the scan
// reads and compares: the shape of a rescan after a plugin change): the
// STOCK world (1,000 projects with no stored policy: the default
// windows, no unit each) and the PLUGIN world (the same 1,000 projects
// enabling the test plugin's type, a running and described plugin:
// three units each, one of them the plugin identity read). Each is
// scanned once warm (the page cache, the schema cache) and then three
// times timed; the report names the minimum and the mean, per 1,000
// projects, and lands in the file TESTORAMA_SEED_SCAN_REPORT names when
// the variable is set (go test shows a passing test's log only under
// -v). THE COST LINE ALWAYS PRINTS (law L4). Each world's best reading
// then meets the pin behind the quiet precondition (the budget's
// comment above): under the quiet line it holds; over it, a busy box
// skips with the measurement, and a quiet box runs the leg once more
// and fails only when it is over the line again.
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
	defer stmt.Close()
	ids := make([]string, 0, n)
	for i := 0; i < n; i++ {
		id := fmt.Sprintf("cost%04d", i)
		if _, err := stmt.ExecContext(ctx, id, id, now); err != nil {
			t.Fatalf("project %s: %v", id, err)
		}
		ids = append(ids, id)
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
	// measure scans one world once warm and three times timed, and
	// asserts nothing: the pin's leg is scanPinVerdict's, below.
	measure := func(what string) scanSample {
		t.Helper()
		scan() // warm
		var s scanSample
		const runs = 3
		for i := 0; i < runs; i++ {
			d, units := scan()
			if s.best == 0 || d < s.best {
				s.best = d
			}
			s.mean += d
			s.units = units
		}
		s.mean /= runs
		t.Logf("%s: one discovery scan over %d projects, warm, the best of %d %s (mean %s)", what, n, runs, s.best, s.mean)
		return s
	}
	// the box, read: the load and the probe
	readBox := func() boxReading {
		t.Helper()
		r := boxReading{load: hostLoad()}
		r.loadQuiet = loadReadsQuiet(r.load)
		r.probe = e.scanProbe(t, ctx)
		t.Logf("the box: %s", r)
		return r
	}

	// THE STOCK WORLD: no stored policy, the default windows
	before := readBox()
	stock := measure("the stock world")
	if stock.units != 0 {
		t.Fatalf("harness: a stock project owns no unit (its facts seed at ingest): %d pending over 1,000 projects", stock.units)
	}
	middle := readBox()
	// the stock world's verdict runs NOW, while every project is still
	// stock (the plugin fixture below gives them all a policy): a breach
	// on a box quiet before and after gets its second leg here; the
	// verdict itself is applied after the cost line
	stockVerdict := scanPinVerdict(t, "stock", stock, before, middle, before, func() (scanSample, boxReading) {
		s := measure("the stock world, again")
		return s, readBox()
	})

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
	// them through the plugin, not this test's business). Every project
	// here spells one policy and sits under no plane, so the pass's
	// wanted values are ONE SET: read for the first project, in the
	// pass's shape, and written for all one thousand. What proves the
	// set right for each of them is the scan itself: a marker that is
	// not what the pass would want for its project queues that unit, and
	// the harness check below reads the queue.
	type wanted struct {
		hash string
		gen  string
	}
	want := map[string]wanted{}
	{
		id := ids[0]
		cfg := e.svc.fpCfgFor(ctx, e.d.Read, id)
		for _, fpType := range []string{FPTypeTop, FPTypeBottom, trDetType} {
			hash, _ := e.svc.seedWantedConfig(ctx, id, fpType, cfg)
			w := wanted{hash: hash}
			if fpType == trDetType {
				w.gen = e.svc.seedPluginWantGen(ctx, id, fpType)
				if w.gen != trDetProducer+"@p1.g0" {
					t.Fatalf("harness: the wanted tag names the producer ahead of the generation: %q", w.gen)
				}
			}
			want[fpType] = w
		}
	}
	writeMarkers(t, func(exec func(q string, args ...any) error) {
		for _, id := range ids {
			for _, fpType := range []string{FPTypeTop, FPTypeBottom, trDetType} {
				w := want[fpType]
				m := seedMarker{ConfigHash: w.hash, CompletedAt: nowMillis(), FPGen: w.gen}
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

	// THE COST LINE, always (law L4): the report names both worlds, the
	// tick, the quiet line, and the box the readings were taken on
	load := hostLoad()
	if load == "" {
		load = "none (no /proc/loadavg)"
	}
	lines := []string{
		fmt.Sprintf("seedScanProjects over %d projects, SQLite (t.TempDir file db), steady state (no pending unit), warm:", n),
		fmt.Sprintf("  stock world  (no stored policy; no unit):                 min %8s   mean %8s   per 1,000 projects", stock.best, stock.mean),
		fmt.Sprintf("  plugin world (the type enabled, described; 3 units/project): min %8s   mean %8s   per 1,000 projects", pluginWorld.best, pluginWorld.mean),
		fmt.Sprintf("  sweep tick cadence (defaultSweep, settings.go): %s; the quiet line a quiet box asserts (%s of it: the quiet reading of record and a tenth): %s", defaultSweep, scanQuietShare, scanQuietLine),
		fmt.Sprintf("  host load (1 min): %s; the probe: %s before, %s between the legs", load, before.probe.Round(time.Millisecond), middle.probe.Round(time.Millisecond)),
	}
	report := strings.Join(lines, "\n")
	t.Log(report)
	if path := os.Getenv("TESTORAMA_SEED_SCAN_REPORT"); path != "" {
		if err := os.WriteFile(path, []byte(report+"\n"), 0o600); err != nil { //nolint:gosec // G703: $TESTORAMA_SEED_SCAN_REPORT, the operator's own evidence path, unset in CI (fix-lint-gosec, R-LG-4)
			t.Fatalf("write the scan report: %v", err)
		}
	}

	// THE PIN: the plugin world's verdict after the cost line; then both
	// verdicts apply together, so one line carries both worlds' readings.
	// A failure (a quiet box, twice) outranks a skip: a box that read
	// busy under one leg and quiet under the other is judged by the
	// quiet leg.
	pluginVerdict := scanPinVerdict(t, "plugin", pluginWorld, middle, readBox(), before, func() (scanSample, boxReading) {
		s := measure("the plugin world, again")
		return s, readBox()
	})
	var skips, fails []string
	for _, v := range []pinVerdict{stockVerdict, pluginVerdict} {
		if v.msg == "" {
			continue
		}
		if v.skip {
			skips = append(skips, v.msg)
		} else {
			fails = append(fails, v.msg)
		}
	}
	switch {
	case len(fails) > 0:
		t.Fatalf("%s", strings.Join(fails, "; and "))
	case len(skips) > 0:
		t.Skipf("%s", strings.Join(skips, "; and "))
	}
}
