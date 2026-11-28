package triage

// plugindetector_seam_test.go — the final seam review's two blocking
// findings, as oracles (fix round, zone T).
//
// FINDING 2 — a plugin fact stores under the identity its CALL ran
// under, never the one the snapshot reads at store time. The window is
// the join: the consumer waits for the slowest plugin (up to the 15 s
// budget) before it stores, and a respawn with a bumped generation, or
// a reload that moved the type's owner, inside that window re-keyed the
// answer under the new identity. Facts are frozen at first write, so a
// mis-keyed fact could never be repaired. The repro is the wrapper host
// below: the REAL test plugin's provider, with a snapshot swap that
// lands AFTER the real call answers — (i) the consumer, (ii) the park
// re-ask, (iii) the seed chunk, (iv) the ownership flip.
//
// FINDING 3 — the seed marker's plugin leg carries the PRODUCER
// (`<producer>@p<gen>.g<marker>`, on the write and on the compare): an
// ownership change between two plugins that describe the same generation
// string ('1', the common default) read the marker as current, so the
// new owner's facts never landed in the window and every first failure
// under it opened a fresh defect.

import (
	"context"
	"encoding/json"
	"sync"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/plugin"
)

// trDetPluginB is the second detector plugin of the ownership oracles:
// the same type (plugin:failing-file) and the same generation ('1') as
// trDetPlugin, an id that sorts AFTER it — the conflict loser while
// both are loaded, the owner once trDetPlugin is gone.
const trDetPluginB = "testorama.zeta"

// --- the wrapper host: the reviewer's repro double --------------------------------

// pluginSwapHost is the wrapper host (finding 2): the REAL host, with a
// snapshot swap that lands AFTER a real call answers — the respawn that
// bumped the generation, or the reload that moved the type's owner,
// inside the window between the call and the store. Armed (a swap set),
// the first answered call replaces the snapshot the bridge reads from
// then on (sticky, until disarm); the real process keeps describing what
// it describes, which is exactly the inconsistent moment the finding
// names: a generation-1 answer the snapshot now calls generation 9.
// Every other read (the providers' identity, the spawn epochs) is the
// real host's.
type pluginSwapHost struct {
	PluginHost
	mu      sync.Mutex
	swap    func(*plugin.DetectorSnapshot) *plugin.DetectorSnapshot
	swapped *plugin.DetectorSnapshot
	answers int
	byID    map[string]int // the answered calls per provider id (which plugin was asked)
}

func (w *pluginSwapHost) DetectorSnapshot() *plugin.DetectorSnapshot {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.swapped != nil {
		return w.swapped
	}
	return w.PluginHost.DetectorSnapshot()
}

func (w *pluginSwapHost) DetectorProviders() []plugin.DetectorProvider {
	real := w.PluginHost.DetectorProviders()
	out := make([]plugin.DetectorProvider, len(real))
	for i := range real {
		out[i] = &pluginSwapProvider{DetectorProvider: real[i], w: w}
	}
	return out
}

// answered lands the swap once a real call answered, under the
// provider's id.
func (w *pluginSwapHost) answered(providerID string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.answers++
	if w.byID == nil {
		w.byID = map[string]int{}
	}
	w.byID[providerID]++
	if w.swap != nil && w.swapped == nil {
		w.swapped = w.swap(w.PluginHost.DetectorSnapshot())
	}
}

func (w *pluginSwapHost) answerCount() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.answers
}

// answersOf answers how many calls ONE provider (by plugin id) answered.
func (w *pluginSwapHost) answersOf(pluginID string) int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.byID[pluginID]
}

// disarm returns the real snapshot (the plugin describes again what its
// process describes).
func (w *pluginSwapHost) disarm() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.swap, w.swapped = nil, nil
}

// pluginSwapProvider wraps one real provider: the real call, then the
// swap.
type pluginSwapProvider struct {
	plugin.DetectorProvider
	w *pluginSwapHost
}

func (p *pluginSwapProvider) Detect(ctx context.Context, detectorID string, config json.RawMessage, reqs []plugin.DetectorDetectInput) (plugin.DetectorDetectOutcome, error) {
	out, err := p.DetectorProvider.Detect(ctx, detectorID, config, reqs)
	if err == nil {
		p.w.answered(p.ID())
	}
	return out, err
}

// generationBumped swaps in the snapshot with one plugin's described
// generation replaced (a respawn under a new formula, seen by the store).
func generationBumped(pluginID, generation string) func(*plugin.DetectorSnapshot) *plugin.DetectorSnapshot {
	return func(snap *plugin.DetectorSnapshot) *plugin.DetectorSnapshot {
		cp := &plugin.DetectorSnapshot{Detectors: append([]plugin.DetectorRegistration(nil), snap.Detectors...)}
		for i := range cp.Detectors {
			if cp.Detectors[i].PluginID == pluginID {
				cp.Detectors[i].Desc.Generation = generation
			}
		}
		return cp
	}
}

// ownerMoved swaps in the snapshot with the type's ownership moved from
// one plugin to another (the reload's hand-over, seen by the store).
func ownerMoved(fpType, from, to string) func(*plugin.DetectorSnapshot) *plugin.DetectorSnapshot {
	return func(snap *plugin.DetectorSnapshot) *plugin.DetectorSnapshot {
		cp := &plugin.DetectorSnapshot{Detectors: make([]plugin.DetectorRegistration, len(snap.Detectors))}
		for i, reg := range snap.Detectors {
			cp.Detectors[i] = reg
			cp.Detectors[i].Types = append([]plugin.DetectorTypeRegistration(nil), reg.Types...)
			for j := range cp.Detectors[i].Types {
				tr := &cp.Detectors[i].Types[j]
				if tr.Name != fpType {
					continue
				}
				switch reg.PluginID {
				case from:
					tr.Owner, tr.State = false, plugin.DetectorStateConflict
				case to:
					tr.Owner, tr.State = true, plugin.DetectorStateRunning
				}
			}
		}
		return cp
	}
}

// --- the helpers -----------------------------------------------------------------

// pluginRowsUnderDetector counts the stored async fact rows under one
// detector id (every result).
func (e *typedEnv) pluginRowsUnderDetector(t *testing.T, detectorID string) int64 {
	t.Helper()
	return e.count(t, `SELECT COUNT(*) FROM result_fingerprints WHERE detector_id = '`+detectorID+`'`)
}

// pluginRowsUnderGen counts the stored async fact rows under one fp_gen
// tag (every result, every producer).
func (e *typedEnv) pluginRowsUnderGen(t *testing.T, fpGen string) int64 {
	t.Helper()
	return e.count(t, `SELECT COUNT(*) FROM result_fingerprints WHERE fp_gen = '`+fpGen+`' AND detector_id <> ''`)
}

// seedRescan forces the next discovery to re-scan the projects (the
// sweep's first tick after a restart, or a planes move).
func (e *seedEnv) seedRescan(t *testing.T) {
	t.Helper()
	e.svc.seedState.mu.Lock()
	e.svc.seedState.scanned = false
	e.svc.seedState.mu.Unlock()
	e.seedDiscoverOnly(t)
}

// seedPendingUnit answers whether the queue holds one specific unit.
func (e *seedEnv) seedPendingUnit(project, fpType string) bool {
	e.svc.seedState.mu.Lock()
	defer e.svc.seedState.mu.Unlock()
	for _, u := range e.svc.seedState.pending {
		if u.project == project && u.fpType == fpType {
			return true
		}
	}
	return false
}

// --- finding 2: the identity is the call's ----------------------------------------

// TestPluginSeamConsumerStoresUnderTheCallsIdentityNotTheStoreTimes —
// (i) the consumer. The reviewer's repro: the real generation-1 call
// answers, and the snapshot reports generation 9 by the time the join
// releases the store. The answer must not store under p9.g0 (a frozen
// fact under a formula it was not computed with), and the group's
// member returns to the retry set: the next batch re-sends it under the
// identity then current. While the snapshot says 9 and the process says
// 1 nothing lands either; once the plugin describes 1 again the re-sent
// result stores under THE CALL's identity, p1.g0.
func TestPluginSeamConsumerStoresUnderTheCallsIdentityNotTheStoreTimes(t *testing.T) {
	e := newTypedEnv(t)
	fx := startPlugins(t, e.svc, false, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary"})
	w := &pluginSwapHost{PluginHost: fx.host, swap: generationBumped(trDetPlugin, "9")}
	e.svc.AttachPluginDetectors(w)
	e.setPolicy(t, "p1", pluginPolicy(""))
	e.seedResultFull(t, "seamc1", "seamcc1", "failed", "boom seam consumer", "at SeamConsumer.Code (s.ts:1)")
	// BATCH 1: the call answers under generation 1; by the store the
	// snapshot reads 9
	e.poll(t)
	if w.answerCount() == 0 {
		t.Fatal("harness: the plugin must have answered the batch's call")
	}
	if rows := e.asyncRows(t, "seamc1"); len(rows) != 0 {
		t.Fatalf("a generation-1 answer must not store under the generation the snapshot reads at store time, nor under any identity but its call's: got %+v", rows)
	}
	if n := e.pluginRowsUnderGen(t, "p9.g0"); n != 0 {
		t.Fatalf("no generation-1 key may land under p9.g0 (frozen at first write, never repairable), got %d rows", n)
	}
	if members := e.svc.pluginRetryMembers(); !containsString(members, "seamc1") {
		t.Fatalf("the dropped group's member returns to the retry set (the next batch re-sends it under the current identity), got %v", members)
	}
	// BATCH 2, the world still inconsistent (the snapshot says 9, the
	// process says 1): the retry re-joins under the key 9 and the call
	// answers under 1 — still nothing stores
	e.poll(t)
	if rows := e.asyncRows(t, "seamc1"); len(rows) != 0 {
		t.Fatalf("while the call's generation is not the group's key, nothing stores either: %+v", rows)
	}
	if members := e.svc.pluginRetryMembers(); !containsString(members, "seamc1") {
		t.Fatalf("the member stays in the retry set until it is served under a current identity, got %v", members)
	}
	// the plugin describes 1 again (the swap disarmed): the next batch
	// re-sends the member and stores under the identity its call ran under
	w.disarm()
	e.poll(t)
	rows := e.asyncRows(t, "seamc1")
	if len(rows) != 1 || rows[0].detectorID != trDetProducer || rows[0].fpGen != "p1.g0" {
		t.Fatalf("the re-sent result stores under its call's identity (%s, p1.g0), got %+v", trDetProducer, rows)
	}
	if want := HostHashKey(trDetType, trDetProducer, "p1.g0", "failed\nboom seam consumer\n"); rows[0].hash != want {
		t.Fatalf("the stored hash is the host's over the plugin's Key under the call's identity: got %s want %s", rows[0].hash, want)
	}
	if members := e.svc.pluginRetryMembers(); containsString(members, "seamc1") {
		t.Fatalf("a served member leaves the retry set, got %v", members)
	}
}

// TestPluginSeamParkReaskStoresUnderTheCallsIdentity — (ii) the park
// sweep's re-ask, the same repro: the recovered plugin's generation-1
// answer must not store under the p9.g0 the snapshot reads by the
// store; the park stays open, and once the plugin describes 1 again the
// next sweep's re-ask stores under p1.g0 and the park resolves.
func TestPluginSeamParkReaskStoresUnderTheCallsIdentity(t *testing.T) {
	e := newParkEnv(t)
	ctx := context.Background()
	startPlugins(t, e.svc, false, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary", mode: "crash"})
	e.setPolicy(t, "p1", pluginPolicy(""))
	e.seedResultFull(t, "seamp1", "seampc1", "failed", "boom seam park", "at SeamPark.Code (s.ts:1)")
	e.poll(t)
	if e.parkCountOf(t, "seamp1") == 0 {
		t.Fatal("harness: the crasher's group fails and the result parks (the sweep is its re-asker)")
	}
	// the plugin recovers; the wrapper bumps the snapshot after the first answer
	e.svc.AttachPluginDetectors(nil)
	fx := startPlugins(t, e.svc, false, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary"})
	w := &pluginSwapHost{PluginHost: fx.host, swap: generationBumped(trDetPlugin, "9")}
	e.svc.AttachPluginDetectors(w)
	old := nowFunc
	nowFunc = func() time.Time { return time.Now().Add(parkMinRetryDeltaMs*time.Millisecond + time.Minute) }
	t.Cleanup(func() { nowFunc = old })
	// SWEEP 1 (past Δ): the re-ask's call answers under 1; by the store
	// the snapshot reads 9
	if err := e.svc.parkSweepTick(ctx); err != nil {
		t.Fatal(err)
	}
	if w.answerCount() == 0 {
		t.Fatal("harness: the sweep's re-ask must have called the plugin")
	}
	if rows := e.asyncRows(t, "seamp1"); len(rows) != 0 {
		t.Fatalf("the re-ask's generation-1 answer must not store under p9.g0, nor under any identity but its call's: got %+v", rows)
	}
	var resolved *int64
	if err := e.d.Read.QueryRowContext(ctx, `SELECT resolved_at FROM result_fp_parks WHERE result_id = 'seamp1'`).Scan(&resolved); err != nil || resolved != nil {
		t.Fatalf("nothing resolved the park while its fact did not land: resolved=%v err=%v", resolved, err)
	}
	// the plugin describes 1 again: the next sweep's re-ask (past the
	// re-enqueue's Δ) stores under the call's identity and the park resolves
	w.disarm()
	nowFunc = func() time.Time { return time.Now().Add(2*parkMinRetryDeltaMs*time.Millisecond + 2*time.Minute) }
	if err := e.svc.parkSweepTick(ctx); err != nil {
		t.Fatal(err)
	}
	rows := e.asyncRows(t, "seamp1")
	if len(rows) != 1 || rows[0].detectorID != trDetProducer || rows[0].fpGen != "p1.g0" {
		t.Fatalf("the re-ask stores under the identity its call ran under (%s, p1.g0), got %+v", trDetProducer, rows)
	}
	if err := e.d.Read.QueryRowContext(ctx, `SELECT resolved_at FROM result_fp_parks WHERE result_id = 'seamp1'`).Scan(&resolved); err != nil || resolved == nil {
		t.Fatalf("the park resolves once its fact lands under the current identity: resolved=%v err=%v", resolved, err)
	}
}

// TestPluginSeamSeedChunkDefersWhenTheIdentityMoved — (iii) the seed
// chunk. PASS 1: the scan pins p1.g0, the call answers under 1 and the
// snapshot reads 9 by the store — the chunk defers (no marker, no fact,
// the unit stays pending). PASS 2, the snapshot still says 9 and the
// process says 1: the scan pins p9.g0 and the call's answer is a
// generation-1 Key — the chunk defers again, so a generation-1 Key
// never lands under p9.g0 (the reverse mis-key: the seed pinned the
// identity BEFORE the call). Once the plugin describes 1 again the pass
// runs whole under p1.g0 and the marker records the call's identity.
func TestPluginSeamSeedChunkDefersWhenTheIdentityMoved(t *testing.T) {
	e := newSeedEnv(t)
	ctx := context.Background()
	fx := startPlugins(t, e.svc, false, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary"})
	w := &pluginSwapHost{PluginHost: fx.host, swap: generationBumped(trDetPlugin, "9")}
	e.svc.AttachPluginDetectors(w)
	e.seedFew(t, 3)
	e.setPolicy(t, "p1", pluginPolicy(""))
	e.seedDiscoverOnly(t)
	if !e.svc.seedHasPending() {
		t.Fatal("harness: the enable discovers the unit")
	}
	e.seedUntilHead(t, trDetType)
	// PASS 1: the scan pins p1.g0, the call answers under 1, the
	// snapshot reads 9 by the store
	if err := e.svc.seedSweepTick(ctx); err != nil {
		t.Fatalf("a deferral is quiet (the sentinel, as for the lock): %v", err)
	}
	if w.answerCount() == 0 {
		t.Fatal("harness: the chunk's call was made")
	}
	// PASS 2: a re-scan (the marker stale against the snapshot's 9, or
	// no marker at all), then the tick — the scan pins p9.g0, the call
	// answers under 1
	e.seedRescan(t)
	if e.svc.seedHasPending() {
		e.seedUntilHead(t, trDetType)
		if err := e.svc.seedSweepTick(ctx); err != nil {
			t.Fatalf("a deferral is quiet (the sentinel, as for the lock): %v", err)
		}
	}
	if n := e.pluginRowsUnderGen(t, "p9.g0"); n != 0 {
		t.Fatalf("a generation-1 answer must never land under p9.g0 (the scan's pin must equal the call's generation), got %d rows", n)
	}
	if got := e.countFacts(t, trDetType); got != 0 {
		t.Fatalf("a deferred chunk stores nothing, got %d facts", got)
	}
	if m := e.svc.readSeedMarker(ctx, "p1", trDetType); m.CompletedAt != 0 {
		t.Fatalf("no completion marker over a deferred chunk (the unit must re-run whole), got %+v", m)
	}
	if !e.svc.seedHasPending() {
		t.Fatal("the unit stays pending (re-queued at the tail)")
	}
	// the plugin describes 1 again: the pass runs whole under the
	// call's identity and the marker records it, producer ahead
	w.disarm()
	e.seedRescan(t)
	e.seedDrain(t)
	if n := e.pluginRowsUnderGen(t, "p1.g0"); n != 3 {
		t.Fatalf("the deferred pass runs whole under p1.g0 once the identity is current, got %d rows", n)
	}
	if m := e.svc.readSeedMarker(ctx, "p1", trDetType); m.CompletedAt == 0 || m.FPGen != trDetProducer+"@p1.g0" {
		t.Fatalf("the completion marker records the identity the pass ran under, producer ahead: got %+v", m)
	}
}

// TestPluginSeamOwnershipFlipInTheWindowNeverStoresAUnderB — (iv) the
// ownership flip inside the window. Two loaded plugins declare the type;
// the id-sorted first (A) owns it and is called; by the store the
// snapshot says B owns it. Plugin A's keys must NEVER store under B's
// detector_id (G7: never another producer's identity): the group's facts
// drop and its members return to the retry set; once the ownership is
// settled (A again here) the next batch stores under the identity then
// current.
func TestPluginSeamOwnershipFlipInTheWindowNeverStoresAUnderB(t *testing.T) {
	e := newTypedEnv(t)
	producerB := trDetPluginB + "/failing-file"
	fx := startPlugins(t, e.svc, false,
		triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary"},
		triagePlugin{id: trDetPluginB, slug: "failing-file", role: "primary"})
	if reg, tr, ok := fx.host.DetectorSnapshot().Type(trDetType); !ok || !tr.Owner || reg.ProducerID != trDetProducer {
		t.Fatalf("harness: the id-sorted first plugin owns the type, got %+v %+v", reg.ProducerID, tr)
	}
	w := &pluginSwapHost{PluginHost: fx.host, swap: ownerMoved(trDetType, trDetPlugin, trDetPluginB)}
	e.svc.AttachPluginDetectors(w)
	e.setPolicy(t, "p1", pluginPolicy(""))
	e.seedResultFull(t, "seamf1", "seamfc1", "failed", "boom seam flip", "at SeamFlip.Code (s.ts:1)")
	// BATCH 1: A is called and answers; by the store the snapshot says
	// B owns the type
	e.poll(t)
	if w.answerCount() == 0 {
		t.Fatal("harness: A must have answered the batch's call")
	}
	if n := e.pluginRowsUnderDetector(t, producerB); n != 0 {
		t.Fatalf("plugin A's keys must never store under B's detector_id (G7: never another producer's identity), got %d rows", n)
	}
	if rows := e.asyncRows(t, "seamf1"); len(rows) != 0 {
		t.Fatalf("the moved group's facts drop whole (A's identity is no longer the type's current one either), got %+v", rows)
	}
	if members := e.svc.pluginRetryMembers(); !containsString(members, "seamf1") {
		t.Fatalf("the dropped group's member returns to the retry set, got %v", members)
	}
	// the ownership settles back with A (the swap disarmed): the next
	// batch re-sends the member and stores under the identity now current
	w.disarm()
	e.poll(t)
	rows := e.asyncRows(t, "seamf1")
	if len(rows) != 1 || rows[0].detectorID != trDetProducer || rows[0].fpGen != "p1.g0" {
		t.Fatalf("the re-sent result stores under the current owner's identity (%s, p1.g0), got %+v", trDetProducer, rows)
	}
	if members := e.svc.pluginRetryMembers(); containsString(members, "seamf1") {
		t.Fatalf("a served member leaves the retry set, got %v", members)
	}
}

// TestPluginSeamOwnershipFlipLeavesTheFormerOwnersShareWhenTheNewOwnerServes
// — (iv-b) the retry set's PER-KEY PRUNE under an ownership flip that
// STAYS with the new owner (the final re-check's R1). The flip oracle
// above settles the ownership BACK to A, so the key the store-time drop
// re-adds the member under (A's (producer, org) share) is the key the
// next batch joins it under again — and no oracle saw the prune keyed
// per key: the reviewer's mutant (the prune keyed by result id across
// all keys again) survived it. Under the mutant, with B the owner from
// here on: batch 2 joins the member under B's key alone, a prune by id
// sees the id joined SOMEWHERE and keeps A's share, B serves it (which
// empties B's share alone, never A's), and every batch after loads it
// out of A's share and re-sends it to B — indefinitely, for a result
// whose fact is long stored.
//
// THE REPRO IS THE PRODUCTION SEQUENCE, on two hosts: the ownership
// moves for real only through a reload (the server builds a NEW host
// per reload; the real host's wire refuses a conflict loser's facts by
// its own owner table, G7 at the wire — so no snapshot swap can make B
// SERVE while A is loaded). BATCH 1 runs on the old host (A owns, A is
// called; the wrapper lands the move before the store, as the reload
// would inside the join's window): the group drops and the store-time
// leg re-adds the member under A's share. THE RELOAD: a second host
// with A gone, B the owner for real — the host reset touches the
// per-org records, never the retry set, so A's share carries over.
// BATCH 2: B answers, the fact stores under B's identity, and the
// member leaves BOTH shares (A's by the per-key prune, B's by the
// serve). BATCH 3, nothing new: B is not asked again.
func TestPluginSeamOwnershipFlipLeavesTheFormerOwnersShareWhenTheNewOwnerServes(t *testing.T) {
	e := newTypedEnv(t)
	producerB := trDetPluginB + "/failing-file"
	// HOST 1, the host before the reload: both plugins loaded, A owns
	fx := startPlugins(t, e.svc, false,
		triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary"},
		triagePlugin{id: trDetPluginB, slug: "failing-file", role: "primary"})
	if reg, tr, ok := fx.host.DetectorSnapshot().Type(trDetType); !ok || !tr.Owner || reg.ProducerID != trDetProducer {
		t.Fatalf("harness: the id-sorted first plugin owns the type, got %+v %+v", reg.ProducerID, tr)
	}
	w := &pluginSwapHost{PluginHost: fx.host, swap: ownerMoved(trDetType, trDetPlugin, trDetPluginB)}
	e.svc.AttachPluginDetectors(w)
	e.setPolicy(t, "p1", pluginPolicy(""))
	e.seedResultFull(t, "seamf2", "seamfc2", "failed", "boom seam flip stays", "at SeamFlipStays.Code (s.ts:1)")
	// BATCH 1: A is called and answers; by the store the snapshot says B
	// owns the type — the group drops, and the store-time leg re-adds the
	// member under the key it ran under: the FORMER owner's share
	e.poll(t)
	answeredA := w.answersOf(trDetPlugin)
	if answeredA == 0 {
		t.Fatal("harness: A must have answered the batch's call")
	}
	if rows := e.asyncRows(t, "seamf2"); len(rows) != 0 {
		t.Fatalf("A's keys never store once the snapshot says B owns the type, got %+v", rows)
	}
	if n := e.svc.retryCountUnder(trDetProducer, trDefaultOrg); n != 1 {
		t.Fatalf("harness: the store-time drop re-adds the member under the FORMER owner's (producer, org) key, got %d ids under A's share", n)
	}
	if n := e.svc.retryCountUnder(producerB, trDefaultOrg); n != 0 {
		t.Fatalf("B's share holds nothing before B is asked, got %d ids", n)
	}
	// THE RELOAD: a new host with A gone — B owns the type for real (the
	// counting wrapper alone: no swap). The host change resets the
	// per-org records and nothing else: A's share is still in the set.
	fx2 := loadPlugins(t, e.svc, triagePlugin{id: trDetPluginB, slug: "failing-file", role: "primary"})
	if err := fx2.host.Start(context.Background()); err != nil {
		t.Fatalf("plugin host Start (the reload): %v", err)
	}
	w2 := &pluginSwapHost{PluginHost: fx2.host}
	e.svc.AttachPluginDetectors(w2)
	if reg, tr, ok := w2.DetectorSnapshot().Type(trDetType); !ok || !tr.Owner || reg.ProducerID != producerB || fx2.state(trDetPluginB) != plugin.StateRunning {
		t.Fatalf("harness: after the reload B owns the type and runs, got %+v %+v", reg.ProducerID, tr)
	}
	if n := e.svc.retryCountUnder(trDetProducer, trDefaultOrg); n != 1 {
		t.Fatalf("harness: the host change leaves the retry set alone (the reset touches the per-org records, never the set), got %d ids under A's share", n)
	}
	// BATCH 2, on the new host: the grouping joins the member under B's
	// key ALONE; the per-key prune drops A's share before any call is
	// made; B answers and the fact stores under B's identity; the serve
	// empties B's own share
	e.poll(t)
	answeredB := w2.answersOf(trDetPluginB)
	if answeredB == 0 {
		t.Fatal("harness: B, the owner, must have answered the re-sent member's call")
	}
	rows := e.asyncRows(t, "seamf2")
	if len(rows) != 1 || rows[0].detectorID != producerB || rows[0].fpGen != "p1.g0" {
		t.Fatalf("the re-sent result stores under the new owner's identity (%s, p1.g0), got %+v", producerB, rows)
	}
	if want := HostHashKey(trDetType, producerB, "p1.g0", "failed\nboom seam flip stays\n"); rows[0].hash != want {
		t.Fatalf("the stored hash is the host's over B's Key under B's identity: got %s want %s", rows[0].hash, want)
	}
	// THE PER-KEY PRUNE, the re-check's R1: the id sits under NEITHER
	// share — not A's (which it did not re-join under: a prune keyed by
	// id alone would keep it there) and not B's (which the serve emptied)
	if n := e.svc.retryCountUnder(trDetProducer, trDefaultOrg); n != 0 {
		t.Fatalf("the former owner's share must drop the member it was NOT re-joined under (the prune is per (producer, org) key), got %d ids under A's share", n)
	}
	if n := e.svc.retryCountUnder(producerB, trDefaultOrg); n != 0 {
		t.Fatalf("a served member leaves its own share too, got %d ids under B's share", n)
	}
	if members := e.svc.pluginRetryMembers(); containsString(members, "seamf2") {
		t.Fatalf("the retry set as a whole no longer holds the member, got %v", members)
	}
	// BATCH 3, nothing new failing: a served member is never re-sent. (The
	// by-id mutant fails the share checks above; should they ever be
	// relaxed, this is the behaviour they stand for — B asked again, and
	// in every batch after.)
	e.poll(t)
	if got := w2.answersOf(trDetPluginB); got != answeredB {
		t.Fatalf("a served member is never re-sent: B answered %d calls by batch 2 and %d after a quiet batch 3", answeredB, got)
	}
}

// --- finding 3: the marker's leg carries the producer -----------------------------

// TestPluginSeedMarkerCarriesTheProducerSoAnOwnershipChangeReseeds —
// the reviewer's scenario: the owner A is removed and B, which describes
// the SAME generation string ('1') with no stored config (both hash
// '{}'), takes the type. Before the fix the marker read current and B's
// facts never landed in the 30-day window, so every first failure under
// B opened a fresh defect. The marker's leg now names the producer, so
// the unit reads pending and B's facts land under B's identity while
// A's frozen rows stay (never rewritten, never matched).
func TestPluginSeedMarkerCarriesTheProducerSoAnOwnershipChangeReseeds(t *testing.T) {
	e := newSeedEnv(t)
	ctx := context.Background()
	producerB := trDetPluginB + "/failing-file"
	// A owns the type and seeds the window under its identity; the
	// marker's leg names A
	startPlugins(t, e.svc, false, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary"})
	e.seedFew(t, 3)
	e.setPolicy(t, "p1", pluginPolicy(""))
	e.seedDrain(t)
	if n := e.pluginRowsUnderDetector(t, trDetProducer); n != 3 {
		t.Fatalf("harness: A seeds the window's three failures, got %d rows", n)
	}
	if m := e.svc.readSeedMarker(ctx, "p1", trDetType); m.CompletedAt == 0 || m.FPGen != trDetProducer+"@p1.g0" {
		t.Fatalf("the marker's plugin leg carries the producer ahead of the generation: got %+v", m)
	}
	// THE OWNER IS REMOVED and B — the same type, the same generation
	// '1' — takes it: the server's reload builds a NEW host; the second
	// fixture stands in for it (AttachPluginDetectors, the server's call)
	e.svc.AttachPluginDetectors(nil)
	startPlugins(t, e.svc, false, triagePlugin{id: trDetPluginB, slug: "failing-file", role: "primary"})
	// the unit reads PENDING: the marker's leg names A, the owner is B
	pending, err := e.svc.seedScanProjects(ctx)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, u := range pending {
		if u.project == "p1" && u.fpType == trDetType {
			found = true
		}
	}
	if !found {
		t.Fatalf("an ownership change under the same generation string must read the unit pending (the marker's leg names the former owner), got %+v", pending)
	}
	// and B's facts land in the window (the discovery re-scans: the
	// sweep's first tick after the reload)
	e.seedRescan(t)
	e.seedDrain(t)
	if n := e.pluginRowsUnderDetector(t, producerB); n != 3 {
		t.Fatalf("the new owner's facts land in the window under ITS identity, got %d rows", n)
	}
	if n := e.pluginRowsUnderDetector(t, trDetProducer); n != 3 {
		t.Fatalf("the former owner's frozen facts stay as they were (never rewritten, never matched under B), got %d rows", n)
	}
	if m := e.svc.readSeedMarker(ctx, "p1", trDetType); m.CompletedAt == 0 || m.FPGen != producerB+"@p1.g0" {
		t.Fatalf("the marker now records the new owner's leg: got %+v", m)
	}
	e.seedRescan(t)
	if e.svc.seedHasPending() {
		t.Fatal("under the new owner's marker the unit reads current")
	}
}
