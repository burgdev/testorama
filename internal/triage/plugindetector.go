package triage

// plugindetector.go — the plugin detector bridge (openspec
// add-detector-plugin-protocol, design sections 3, 4, 5.2, 5.5 and 6):
// the `plugin:` family adapter on the Detector registry, the bridge
// FingerprintHook (one per detector of every plugin that DECLARES
// detectors, whatever its process state), the per-(org, detector,
// generation, config) group call with the per-process one-in-flight
// lock and the three-budget cap, the determinism probe, the content
// law's triage half (G8, G10 after it), the per-(org, producer) health
// record's writer, and the candidates read's PluginCandidate rows.
//
// THE MODEL. The plugin host owns the wire (internal/plugin: the
// describe at handshake, the detect call, the answer's structural
// validation). Triage owns the SCHEDULING and the OUTCOMES: who is
// asked, with what, in which order, how often, and what the substrate
// records. Nothing here hashes — StorePluginFacts does (host_hash.go)
// — and nothing here parses an answer beyond the content law the host
// cannot judge (G8: a fact the group's projects did not enable).
//
// THE ONE PRODUCER ID (design section 3) is `<pluginId>/<detectorId>`
// everywhere the substrate keys a producer: the hook's ID(), the owner
// map, the stored detector_id, the HostHashKey domain tag, the breaker
// key and the per-org health record. fp_gen is `p<generation>.g<marker>`
// (the describe's generation, the project's x-identity marker).
//
// THE IDENTITIES AND THE READ PATH. Every WRITE and every park row go
// through asyncIdentityTx (below). The gen-aware READ the archived
// ladder performs (asyncStoredFactTx → asyncIdentityFor, matcher.go /
// jsdetector.go, read-only for this change) computes a hook-owned
// type's generation as the plain x-identity marker, so a plugin fact
// stored under `p<gen>.g<marker>` is invisible to that read until
// asyncIdentityFor's hook branch learns to ask the bridge — the
// recorded zone gap (the report names the seam): the bridge keeps the
// identity law whole on its own side and names the one edit.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/burgdev/testorama/internal/plugin"
)

// PluginAdapterID is the ONE plugin family adapter's registry id. It
// names the adapter alone — it must never appear as a stored
// detector_id, a breaker key or a health key (the PRODUCER id
// `<pluginId>/<detectorId>` is the identity everywhere).
const PluginAdapterID = "plugin-runtime"

// The bridge's scheduling constants (design 4.2 and 5.2).
const (
	// pluginBatchBudgetUnits: a plugin's wall budget per consumer batch
	// is THREE call budgets, the determinism probe's call included.
	pluginBatchBudgetUnits = 3
	// pluginProbeEvery: the determinism probe runs on the first served
	// batch after every spawn and thereafter on every 16th served batch.
	pluginProbeEvery = 16
	// pluginProbeSample bounds the probe's re-sent sample.
	pluginProbeSample = 8
	// pluginDetectWorkersMax bounds the concurrent worker set over the
	// plugins of one consumer batch (min(4, GOMAXPROCS)).
	pluginDetectWorkersMax = 4
	// pluginDetectCallRequests / pluginDetectCallBytes mirror the wire's
	// per-call caps (plugin.DetectorMaxRequestsPerCall / -RequestBytes):
	// the group split keeps every call under both, so the host's refusal
	// never fires (the byte estimate leaves headroom for the envelope).
	pluginDetectCallRequests = plugin.DetectorMaxRequestsPerCall
	pluginDetectCallBytes    = plugin.DetectorMaxRequestBytes - (1 << 20)
)

// errPluginFamilyMetadataOnly is what the family adapter's Detect
// answers: the adapter is metadata; the bridge's group call runs
// detectors.
var errPluginFamilyMetadataOnly = errors.New("the plugin-family adapter owns plugin:* as metadata only: detector calls run through the plugin bridge's grouped detect path, never through Detect")

// errPluginBridgeGrouped is what the bridge hook's legacy Fingerprints
// answers: the bridge is never called hook by hook over a batch (the
// all-hooks-get-everything shape design R3 ended) — the consumer and
// the seed job call its per-detector group method.
var errPluginBridgeGrouped = errors.New("the plugin bridge is served through the per-detector group call (plugindetector.go), never hook by hook")

// errPluginDisabled names the skip of a group whose owning plugin is
// disabled: nothing was sent and nothing counts — the classifier's
// plugin_disabled arm speaks for its results.
var errPluginDisabled = errors.New("the plugin is disabled")

// PluginHost is the plugin host's surface the bridge reads (satisfied
// by *plugin.Host): the describe snapshot (ownership, descriptors,
// states), the running providers, the per-spawn epochs and — the rules
// pass's one read (openspec add-plugin-supplied-rules R-R6) — whether
// a plugin's process is running: a plugin that is not running
// contributes no candidate from its auto_merged rules. The server
// wires it through AttachPluginDetectors at every host load, reload,
// enable and disable (design section 3; zone S's call).
type PluginHost interface {
	DetectorSnapshot() *plugin.DetectorSnapshot
	DetectorProviders() []plugin.DetectorProvider
	SpawnEpoch(pluginID string) int64
	IsPluginRunning(id string) bool
}

// --- the family adapter ---------------------------------------------------------

// pluginFamilyAdapter is the ONE registry adapter owning the `plugin:`
// family through the prefix-owner slot (RULING R2: the registry gains
// no per-type registration; the adapter reads a snapshot pointer).
// It answers role, confidence and placement for each type a LOADED
// plugin owns and no owner for a name no loaded plugin holds — so
// reload, enable and disable never need an Unregister, and a type no
// manifest declares reads unregistered again (F4).
type pluginFamilyAdapter struct {
	snapshot func() *plugin.DetectorSnapshot
}

func (pluginFamilyAdapter) ID() string                   { return PluginAdapterID }
func (pluginFamilyAdapter) Placement() DetectorPlacement { return PlacementAsync }

// Types is empty BY DESIGN: the family is open-ended (every
// plugin:<slug> a loaded manifest declares). FamilyPrefix/FamilyType
// answer for it.
func (pluginFamilyAdapter) Types() []DetectorType { return nil }

func (pluginFamilyAdapter) Needs() []DetectorNeed {
	return []DetectorNeed{NeedStatus, NeedMessage, NeedTrace, NeedStableKey}
}

// ConfigSchema is nil: a plugin detector's configurable surface is its
// DESCRIBE's configSchema, stored under the derived key (design 2.2)
// and validated through detector_config.go — never the adapter's.
func (pluginFamilyAdapter) ConfigSchema() json.RawMessage { return nil }

func (pluginFamilyAdapter) Detect(context.Context, []FingerprintRequest, json.RawMessage) ([]ResultTypedFingerprints, error) {
	return nil, errPluginFamilyMetadataOnly
}

func (pluginFamilyAdapter) FamilyPrefix() string { return FPTypePluginPrefix }

// FamilyType answers one owned plugin type's declared metadata from the
// describe snapshot: the MANIFEST's role (known before any process
// speaks), and — once a describe answered — its confidence, strictness
// and warning; until then confidence reads medium (the conservative
// value, design 2.1) and strictness the window label (a display hint).
// A name no loaded plugin owns, or a malformed one, answers false: the
// name has no producer and classifies unregistered.
func (a pluginFamilyAdapter) FamilyType(name string) (DetectorType, bool) {
	if !pluginTypeShapeRe.MatchString(strings.TrimPrefix(name, FPTypePluginPrefix)) {
		return DetectorType{}, false
	}
	snap := a.snapshot()
	if snap == nil {
		return DetectorType{}, false
	}
	reg, tr, ok := snap.Type(name)
	if !ok || !tr.Owner {
		return DetectorType{}, false
	}
	role := DetectorRole(tr.Role)
	if role != RolePrimary && role != RoleSuggest {
		return DetectorType{}, false
	}
	dt := DetectorType{Name: name, Role: role, Confidence: ConfidenceMedium, Strictness: StrictnessWindow}
	if reg.Described {
		for _, t := range reg.Desc.Types {
			if t.Name == name {
				dt.Confidence, dt.Strictness, dt.Warning = t.Confidence, t.Strictness, t.Warning
				break
			}
		}
	}
	return dt, true
}

// --- the bridge hook ------------------------------------------------------------

// pluginBridgeHook is the bridge: ONE FingerprintHook per declared
// detector of every plugin, whatever the plugin's state (design section
// 3: a hook that is not attached would make the owner map miss and the
// classifier answer unregistered before the plugin_disabled or the
// transient arm could speak). ID() is the producer id; Types() lists
// the declared types this plugin OWNS — both from the MANIFEST, static
// per snapshot. Liveness is never cached here: every call reads the
// plugin state through the host.
type pluginBridgeHook struct {
	svc   *Service
	reg   plugin.DetectorRegistration
	types []string
}

// pluginBridgeMarker marks the hooks the bridge owns (AttachFingerprintHooks
// keeps their outcomes by spawn epoch; runFingerprintHooks never calls them).
type pluginBridgeMarker interface{ isPluginBridge() }

func (h *pluginBridgeHook) isPluginBridge() {}

func (h *pluginBridgeHook) ID() string { return h.reg.ProducerID }

func (h *pluginBridgeHook) Types() []string { return h.types }

// Fingerprints is never called in production (the group call serves the
// bridge); the honest error names the path if a caller ever does.
func (h *pluginBridgeHook) Fingerprints(context.Context, []FingerprintRequest) ([]ResultTypedFingerprints, error) {
	return nil, errPluginBridgeGrouped
}

func (h *pluginBridgeHook) spawnEpoch() int64 { return h.svc.pluginSpawnEpoch(h.reg.PluginID) }

// PluginDetectorHooks builds the bridge hooks of one host: one per
// declared detector of every loaded plugin, whatever its state, in the
// snapshot's order (plugin id, then manifest order). A nil host
// answers nil.
func PluginDetectorHooks(svc *Service, h PluginHost) []FingerprintHook {
	if h == nil {
		return nil
	}
	snap := h.DetectorSnapshot()
	var out []FingerprintHook
	for i := range snap.Detectors {
		reg := snap.Detectors[i]
		hook := &pluginBridgeHook{svc: svc, reg: reg}
		for _, t := range reg.Types {
			if t.Owner {
				hook.types = append(hook.types, t.Name)
			}
		}
		out = append(out, hook)
	}
	return out
}

// AttachPluginDetectors wires the plugin host (nil unwires it): the
// family adapter's snapshot, the bridge hooks (one per detector of every
// declaring plugin, whatever its state) and the attach that keeps what
// it does not replace (fingerprint_hook.go). THE SERVER'S CALL, at every
// host load and reload, and to unwire (design section 3, zone S).
//
// A NEW HOST is the FIRST reset moment (design 3, the ruling from the
// wiring's review): a load or a reload starts every plugin producer's
// per-org records over (the health outcomes and the consecutive-failure
// counts), before the attach runs. Wiring the SAME host again resets
// nothing, and a crash respawn inside a host never comes through here
// with a new pointer: the per-org count survives a respawn (the second
// moment is an operator's enable, ResetPluginProducer).
func (s *Service) AttachPluginDetectors(h PluginHost) {
	prev := s.pluginHostOf()
	s.pluginHostCell.Store(&pluginHostCell{h: h})
	s.fpHookMu.Lock()
	s.pluginSnap = nil
	s.fpHookMu.Unlock()
	s.pluginMu.Lock()
	s.pluginSnapMemo, s.pluginSnapAt = nil, time.Time{}
	s.pluginMu.Unlock()
	if prev != h {
		path := "host-reload"
		switch {
		case prev == nil:
			path = "host-load"
		case h == nil:
			path = "host-unwire"
		}
		// The wiring call has no request in scope (the server's own host
		// load, reload or unwire): the reset's audit rows run under a bare
		// context here, as they always did; the request path threads its
		// own (ResetPluginProducer, fix-lint-context task 6).
		for producer := range s.pluginProducersOfRecord() {
			s.resetPluginProducerRecords(context.Background(), producer, path)
		}
	}
	s.AttachFingerprintHooks(PluginDetectorHooks(s, h))
}

// pluginProducersOfRecord answers every plugin producer the service holds
// a record of: carried by the last attach, holding a per-org health
// outcome, or holding a per-org breaker count. A plugin producer's id is
// <pluginId>/<detectorId> and a js row's det_ id never carries a slash
// (design 3), so the slash tells a plugin producer's count from a JS
// row's, which this never names.
func (s *Service) pluginProducersOfRecord() map[string]bool {
	out := map[string]bool{}
	s.fpHookMu.RLock()
	for producer := range s.fpPluginEpoch {
		out[producer] = true
	}
	for k := range s.fpPluginHealth {
		out[k.producer] = true
	}
	s.fpHookMu.RUnlock()
	s.breakerMu.Lock()
	for k := range s.breakers {
		if strings.Contains(k.producer, "/") {
			out[k.producer] = true
		}
	}
	s.breakerMu.Unlock()
	return out
}

// resetPluginProducerRecords starts ONE plugin producer's per-org records
// over: every org's health outcome (the record goes untracked, which
// reads ok, so the next failure logs as the transition it is) and every
// org's consecutive-failure count and open circuit (breakerClose). The
// audited detector.breaker.reset row is written ONLY for an org that
// HELD A COUNT OR AN OPEN CIRCUIT, under the named path: a breaker entry
// exists for any recorded outcome, so a reset that audited every entry
// would write a row per org that ever called the plugin at each host load
// or reload (the triage review of record's note); a clean entry needs no
// row and no touch. NOTHING ELSE: not another producer's records; not the
// retry set (keyed per (producer, org) over SKIPPED results, not the
// record: a result skipped behind an open circuit re-joins the next batch
// once the circuit is closed); not the stop marks (the classifier's) nor
// the determinism probe's book (its cadence follows the spawn epoch). Safe
// with no records present. The audit rows run under the caller's
// context (breakerClose's contract).
func (s *Service) resetPluginProducerRecords(ctx context.Context, producer, path string) {
	s.fpHookMu.Lock()
	for k := range s.fpPluginHealth {
		if k.producer == producer {
			delete(s.fpPluginHealth, k)
		}
	}
	s.fpHookMu.Unlock()
	var orgs []string
	s.breakerMu.Lock()
	for k, st := range s.breakers {
		if k.producer == producer && (st.consecutive != 0 || st.open) {
			orgs = append(orgs, k.org)
		}
	}
	s.breakerMu.Unlock()
	sort.Strings(orgs)
	for _, org := range orgs {
		s.breakerClose(ctx, org, producer, path)
	}
}

// ResetPluginProducer starts EVERY producer of one plugin over (the
// producers a plugin hosts, <pluginId>/<detectorId>): each one's per-org
// health outcomes and consecutive-failure counts and open circuits, and
// nothing else (resetPluginProducerRecords names what stays). THE SECOND
// RESET MOMENT (design 3): an OPERATOR'S ENABLE calls it, synchronously
// in the server's enable path, a deliberate fresh start as the host
// clears its own state; nothing else may call it, and a crash respawn
// never resets (the count must survive it). Safe with no records present,
// with no host wired, and for a plugin that hosts no detector (nothing
// to reset). The audit rows read detector.breaker.reset with path
// plugin-enable.
func (s *Service) ResetPluginProducer(ctx context.Context, pluginID string) {
	prefix := pluginID + "/"
	producers := map[string]bool{}
	for producer := range s.pluginProducersOfRecord() {
		if strings.HasPrefix(producer, prefix) {
			producers[producer] = true
		}
	}
	for producer := range producers {
		s.resetPluginProducerRecords(ctx, producer, "plugin-enable")
	}
}

// pluginSnapshotFresh answers the CURRENT describe snapshot (a live
// read through the host — liveness, the candidates read, the config
// validation). nil when no host is wired.
func (s *Service) pluginSnapshotFresh() *plugin.DetectorSnapshot {
	h := s.pluginHostOf()
	if h == nil {
		s.fpHookMu.RLock()
		defer s.fpHookMu.RUnlock()
		return s.pluginSnap
	}
	return h.DetectorSnapshot()
}

// pluginSnapshotMemo is the registry adapter's read: a live snapshot
// memoized for a short window, so the hot path's placement and role
// questions never rebuild it per failure while a host event still lands
// within a quarter second (AttachPluginDetectors drops the memo at once).
func (s *Service) pluginSnapshotMemo() *plugin.DetectorSnapshot {
	h := s.pluginHostOf()
	if h == nil {
		s.fpHookMu.RLock()
		defer s.fpHookMu.RUnlock()
		return s.pluginSnap
	}
	now := time.Now()
	s.pluginMu.Lock()
	defer s.pluginMu.Unlock()
	if s.pluginSnapMemo != nil && now.Sub(s.pluginSnapAt) < 250*time.Millisecond {
		return s.pluginSnapMemo
	}
	s.pluginSnapMemo = h.DetectorSnapshot()
	s.pluginSnapAt = now
	return s.pluginSnapMemo
}

// pluginSpawnEpoch answers the plugin's latest spawn epoch through the
// host (0 when no host or unknown plugin).
func (s *Service) pluginSpawnEpoch(pluginID string) int64 {
	h := s.pluginHostOf()
	if h == nil {
		return 0
	}
	return h.SpawnEpoch(pluginID)
}

// pluginHostOf answers the wired host (nil = none) — an atomic read,
// safe under fpHookMu's write lock (AttachFingerprintHooks reads spawn
// epochs while holding it).
func (s *Service) pluginHostOf() PluginHost {
	if c := s.pluginHostCell.Load(); c != nil {
		return c.h
	}
	return nil
}

// pluginProviderFor answers the plugin's running DetectorProvider
// (nil when it exposes none: loaded, starting, restarting, stopped,
// disabled, or running without a valid describe).
func (s *Service) pluginProviderFor(pluginID string) plugin.DetectorProvider {
	h := s.pluginHostOf()
	if h == nil {
		return nil
	}
	for _, p := range h.DetectorProviders() {
		if p.ID() == pluginID {
			return p
		}
	}
	return nil
}

// --- the identity ---------------------------------------------------------------

// pluginFactGen renders a plugin fact's generation tag: `p<generation>`
// plus the project's x-identity marker, spelled as the decimal the JS
// lane's composite tag uses (`.g0` until a bump exists).
func pluginFactGen(generation string, marker int64) string {
	return "p" + generation + ".g" + strconv.FormatInt(marker, 10)
}

// pluginSeedTag renders a plugin type's SEED-MARKER generation leg:
// `<producer>@p<generation>.g<marker>` — the producer id ahead of the
// identity the facts land under (the final seam review, finding 3). The
// leg is written AND compared in this shape: without the producer, an
// ownership change between two plugins that describe the same generation
// string ('1', the common default) with no stored config (both hash '{}')
// read the marker as current, the 30-day window never got the new owner's
// facts, and every first failure under it opened a fresh defect (an
// over-split). The marker KEY (triage.detection.seed:<project>:<type>)
// is unchanged — the type is the same under either owner; the VALUE's
// leg tells the owners apart. A marker written before this leg (a bare
// `p<gen>.g<marker>`) reads stale once under the current owner and the
// window re-seeds: idempotent by the missing-fact filter, never a
// duplicate.
func pluginSeedTag(id asyncIdentity) string { return id.producer + "@" + id.gen }

// pluginPinnedFrom answers THE CALL'S IDENTITY for one type's answers:
// the producer that was called and the generation the plugin echoed
// for the call (pluginGroupResult.echoed), spelled with the project's
// x-identity marker — the same marker read pluginIdentityFor makes, so
// while nothing moved the two compare equal and the fact lands exactly
// where the store-time read would have put it; when something moved, the
// store-time read is the one that is wrong (it names a formula the
// answers were not computed under, and a fact frozen under it could
// never be repaired). Every plugin store pins through it: the consumer
// (pluginDetectGroups), the park re-ask and the seed chunk.
func (s *Service) pluginPinnedFrom(ctx context.Context, q fpQuerier, rebind func(string) string, project, producer, echoed string) asyncIdentity {
	return asyncIdentity{producer: producer, gen: pluginFactGen(echoed, s.readGenMarkerTx(ctx, q, rebind, project, producer).Generation)}
}

// pluginIdentityMoved answers whether the identity a call ran under —
// the producer that was called and the generation it echoed — is no
// longer the type's CURRENT identity: the describe snapshot's owner moved
// (a reload that changed the type's owner; the former owner now reads
// conflict) or its generation bumped (a respawn under a new formula), or
// nothing owns the type any more. THE STORE-TIME LEG of the pinned
// identity (the final seam review, finding 2, its fix c): the join waits
// for the slowest plugin, so the snapshot is re-read when the answers
// hand over to the store, and a moved group's facts are DROPPED with its
// members sent back through the retry set (no outcome recorded for the
// drop: the call's own outcome stands) — the next batch re-sends them
// under the identity then current. The read path resolves the CURRENT
// identity, so a fact stored under a moved one would be invisible for
// good: dropping is the only repair.
func (s *Service) pluginIdentityMoved(fpType, producer, echoed string) bool {
	snap := s.pluginSnapshotFresh()
	if snap == nil {
		return true
	}
	reg, tr, ok := snap.Type(fpType)
	if !ok || !tr.Owner || !reg.Described {
		return true
	}
	return reg.ProducerID != producer || reg.Desc.Generation != echoed
}

// pluginIdentityFor answers one plugin type's FULL stored identity for
// one project's chain: (producer id, `p<generation>.g<marker>`), the
// generation read from the CURRENT describe. false when no loaded
// plugin owns the type or its detector has not described (declared,
// never described: nothing to key a fact under yet).
func (s *Service) pluginIdentityFor(ctx context.Context, q fpQuerier, rebind func(string) string, project, fpType string) (asyncIdentity, bool) {
	snap := s.pluginSnapshotFresh()
	if snap == nil {
		return asyncIdentity{}, false
	}
	reg, tr, ok := snap.Type(fpType)
	if !ok || !tr.Owner || !reg.Described {
		return asyncIdentity{}, false
	}
	return asyncIdentity{producer: reg.ProducerID, gen: pluginFactGen(reg.Desc.Generation, s.readGenMarkerTx(ctx, q, rebind, project, reg.ProducerID).Generation)}, true
}

// asyncIdentityTx is asyncIdentityFor with the plugin bridge ahead of
// the archived resolver: a type a bridge hook owns resolves its
// identity here (the describe's generation), every other type through
// the archived chain unchanged. The one identity read the zone-T
// writers and the park use; the archived ladder's own read
// (asyncStoredFactTx) still resolves through asyncIdentityFor — the
// recorded gap.
func (s *Service) asyncIdentityTx(ctx context.Context, q fpQuerier, rebind func(string) string, project, fpType string) (asyncIdentity, bool) {
	if s.pluginBridgeOwnerOf(fpType) != nil {
		return s.pluginIdentityFor(ctx, q, rebind, project, fpType)
	}
	return s.asyncIdentityFor(ctx, q, rebind, project, fpType)
}

// pluginBridgeOwnerOf answers the bridge hook owning one type (nil
// when the type has no bridge owner).
func (s *Service) pluginBridgeOwnerOf(fpType string) *pluginBridgeHook {
	s.fpHookMu.RLock()
	defer s.fpHookMu.RUnlock()
	for _, h := range s.fpHooks {
		b, ok := h.(*pluginBridgeHook)
		if !ok {
			continue
		}
		for _, t := range b.types {
			if t == fpType {
				return b
			}
		}
	}
	return nil
}

// pluginLivenessOf reads one producer's plugin state through the bridge
// — never a producer call. false when the producer is not a plugin's
// (no "/" in it) or no loaded plugin declares it.
func (s *Service) pluginLivenessOf(producer string) (reg plugin.DetectorRegistration, described, ok bool) {
	i := strings.IndexByte(producer, '/')
	if i <= 0 || i == len(producer)-1 {
		return plugin.DetectorRegistration{}, false, false
	}
	snap := s.pluginSnapshotFresh()
	if snap == nil {
		return plugin.DetectorRegistration{}, false, false
	}
	pluginID, detectorID := producer[:i], producer[i+1:]
	for _, d := range snap.Detectors {
		if d.PluginID == pluginID && d.DetectorID == detectorID {
			return d, d.Described, true
		}
	}
	return plugin.DetectorRegistration{}, false, false
}

// pluginTypeStateOf answers the STATE VOCABULARY one plugin type reads
// (design 2.1's table) with its owning registration — the classifier's
// conflict row and the candidates read share it.
func (s *Service) pluginTypeStateOf(fpType string) (plugin.DetectorTypeRegistration, plugin.DetectorRegistration, bool) {
	snap := s.pluginSnapshotFresh()
	if snap == nil {
		return plugin.DetectorTypeRegistration{}, plugin.DetectorRegistration{}, false
	}
	reg, tr, ok := snap.Type(fpType)
	return tr, reg, ok
}

// --- the groups -----------------------------------------------------------------

// pluginGroupMember is one result inside a group with the enabled set
// its own project resolved (G8's per-result law: a fact the result's
// project did not enable drops).
type pluginGroupMember struct {
	req     FingerprintRequest
	project string
	enabled map[string]bool
}

// pluginGroup is one detect call's unit: (org, detector, generation,
// canonical config hash) over the enabling projects of one org.
type pluginGroup struct {
	org        string
	pluginID   string
	producer   string
	detector   string
	generation string
	config     json.RawMessage
	cfgHash    string
	members    []pluginGroupMember
}

// pluginGroupResult is one group's answer to the consumer / the seed.
type pluginGroupResult struct {
	// facts are the kept answers (the content law applied), each under
	// its result id; nil when nothing was sent or kept.
	facts []ResultTypedFingerprints
	// producer and generation are the identity the group was keyed under
	// (the snapshot at grouping time).
	producer   string
	generation string
	// echoed is the generation the plugin ECHOED for the calls whose
	// answers are kept (out.Generation: the host reads the describe under
	// the process's lock at call time and refuses an echo that differs) —
	// THE CALL'S OWN GENERATION, the one the store pins the answers under
	// (the final seam review, finding 2: the join waits for the slowest
	// plugin, and a respawn or a reload inside that window must never
	// re-key an answer). "" when nothing was kept.
	echoed string
	// moved reports a call that ran under ANOTHER generation than the
	// group's key: the process described a new formula between the
	// grouping and the call. Its answers are dropped and EVERY member of
	// the group re-joins the next batch, which groups under the generation
	// now described. The call's outcome stands recorded (the plugin
	// answered lawfully); the seed reads it as a deferral.
	moved bool
	// served reports whether a call was actually sent (an outcome was
	// recorded); why names the skip when it was not.
	served bool
	why    string
	// err is the call's failure (a timeout, an error, a rejected probe):
	// the outcome is already recorded; the seed reads it as did-not-run.
	err error
	// servedMembers are the members whose call was sent; unservedMembers
	// the members of chunks cut BEFORE their call (the budget ran out
	// mid-group, or an earlier chunk failed the group): skipped, no
	// outcome, and re-joined by the next batch (the retry set).
	servedMembers   []pluginGroupMember
	unservedMembers []pluginGroupMember
}

// pluginBatch is one consumer batch's per-plugin scheduling state: the
// wall budget (three call units, started at the plugin's first group),
// the abandoned mark a timeout leaves, and the served count the
// rotation cursor advances by.
type pluginBatch struct {
	unit      time.Duration
	mu        sync.Mutex
	deadline  map[string]time.Time
	abandoned map[string]bool
	served    map[string]int
}

// newPluginBatch builds the per-batch state over the bridge's call unit.
func (s *Service) newPluginBatch() *pluginBatch {
	return &pluginBatch{unit: s.pluginCallUnit(), deadline: map[string]time.Time{}, abandoned: map[string]bool{}, served: map[string]int{}}
}

// allow answers whether one more call may start for the plugin inside
// the batch's wall budget — a call starts only when its FULL budget
// fits the remaining time (a strict cap, never an overrun), and never
// after a prior call of the plugin was abandoned at its deadline (a
// second call piling onto a serial plugin would time out too, design
// 4.2). A nil batch (an out-of-batch seed call) always allows.
func (b *pluginBatch) allow(pluginID string) bool {
	if b == nil {
		return true
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.abandoned[pluginID] {
		return false
	}
	dl, started := b.deadline[pluginID]
	if !started {
		dl = time.Now().Add(pluginBatchBudgetUnits * b.unit)
		b.deadline[pluginID] = dl
	}
	return !time.Now().Add(b.unit).After(dl)
}

func (b *pluginBatch) noteAbandoned(pluginID string) {
	if b == nil {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.abandoned[pluginID] = true
}

func (b *pluginBatch) noteServed(pluginID string) {
	if b == nil {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.served[pluginID]++
}

func (b *pluginBatch) servedCount(pluginID string) int {
	if b == nil {
		return 0
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.served[pluginID]
}

// pluginCallUnit answers the bridge's call-budget reservation unit: the
// plugin platform's default budget (FingerprintHookTimeout), or the
// test knob that mirrors a shorter host budget.
func (s *Service) pluginCallUnit() time.Duration {
	s.pluginMu.Lock()
	defer s.pluginMu.Unlock()
	if s.pluginCallUnitOverride > 0 {
		return s.pluginCallUnitOverride
	}
	return FingerprintHookTimeout
}

// pluginRetryOrgCap bounds ONE ORG's share of a producer's retry set
// (results whose group a prior batch skipped and that re-join the next
// batch): an org's dead ids can never fill the share another org needs.
const pluginRetryOrgCap = 500

// --- the restart wait (fix-plugin-restart-retry) ------------------------------
//
// A result whose owner is LOADED and describes again on its own, but is
// undescribed at the batch (a crash backoff, a start, a describe not yet
// landed), joins no group: nothing is sent and no outcome is recorded —
// a skip by circumstance, which design 4.2's "served by the next batch"
// covers (R1). It parks as every transient unavailability does (the
// durable record) AND waits for the batch inside the retry set, bounded
// and paced. Before this change the prune read it as dead and only the
// park sweep re-asked it, a park interval (15 min by default) after an
// answer that was available seconds later.

const (
	// pluginRestartWaitWindow bounds the wait from the result's first
	// sighting (R3). The host's crash recovery is DefaultBackoff (250 ms)
	// doubling to MaxBackoff (2 s) plus a handshake of at most
	// DefaultHandshakeTO (10 s) per attempt, and DefaultMaxConsecutive (3)
	// failures disable the plugin — deterministic, the fallback's, and the
	// wait ends at its next read. A restart that heals does so well inside.
	pluginRestartWaitWindow = 60 * time.Second
	// pluginRestartWaitFirst is the first re-join's delay (R4): the poll's
	// own cadence is 1 s, the host's shortest recovery 250 ms plus the
	// handshake.
	pluginRestartWaitFirst = 2 * time.Second
	// pluginRestartWaitMax caps the ladder (R4). 15 s, not 30: the last
	// re-join before the window closes then falls at 44–59 s rather than at
	// its edge, so a describe landing late in the window is still caught.
	pluginRestartWaitMax = 15 * time.Second
)

// pluginRestartWaitRung answers the delay after a waiting result's n-th
// re-join found its owner still undescribed: 2 s doubling to the cap.
func pluginRestartWaitRung(rejoins int) time.Duration {
	d := pluginRestartWaitFirst
	for i := 0; i < rejoins && d < pluginRestartWaitMax; i++ {
		d *= 2
	}
	return min(d, pluginRestartWaitMax)
}

// pluginRestartWaitable answers whether an enabled type's owner is
// loaded, owns the name, and describes again WITHOUT an operator (R2):
// the host's loaded, starting and restarting, and a running process
// whose valid describe has not landed (design 2.1's table: starting,
// down by a restart, unavailable). Never stopped (no loop restarts it:
// only an operator's reload, a new host generation), never the stopping
// row (a running state reading down is a deliberate stop under way),
// never disabled or conflict (deterministic: the fallback resolves at
// once — nothing to wait for), never unregistered.
func pluginRestartWaitable(reg plugin.DetectorRegistration, tr plugin.DetectorTypeRegistration, ok bool) bool {
	// conflict even on an OWNED type: its config key can be another's
	// (detectorTypeState answers conflict on !keyOwner)
	if !ok || !tr.Owner || tr.State == plugin.DetectorStateConflict {
		return false
	}
	switch reg.State {
	case plugin.StateLoaded, plugin.StateStarting, plugin.StateRestarting:
		return true
	case plugin.StateRunning:
		return tr.State == plugin.DetectorStateUnavailable
	}
	return false
}

// pluginRetryEntry is one result's seat in the retry set. The zero entry
// is a SKIPPED result (its group was skipped by our own scheduling: it
// re-joins every batch). A WAITING entry (since > 0) is a result whose
// owner was waitable but undescribed at the batch: it re-joins when its
// rung is due and leaves when its window closed.
type pluginRetryEntry struct {
	since int64 // nowMillis at the first sighting (0: a skipped entry)
	due   int64 // the next re-join, the backoff ladder's rung
	joins int   // the re-joins already made (the ladder's step)
}

// pluginRetryKey keys the retry set per (producer, org).
type pluginRetryKey struct{ producer, org string }

// pluginRetryMembers answers the result ids the next batch re-joins: a
// SKIPPED result every batch (its plugin group was skipped by budget,
// lock, abandonment or state — the consumer loads its texts again and
// groups it afresh, so a skipped group is served by the next batch,
// design 4.2, instead of waiting for the park sweep's Δ); a WAITING one
// when its rung is due (R4). The read is also the wait's clock: a
// waiting entry past its window (R3) leaves the set here — the sweep's
// from then on, as a park was before. In memory (a restart falls back to
// the sweep).
func (s *Service) pluginRetryMembers() []string {
	s.pluginMu.Lock()
	defer s.pluginMu.Unlock()
	now := nowMillis()
	window := pluginRestartWaitWindow.Milliseconds()
	var out []string
	for key, set := range s.pluginRetry {
		for id, e := range set {
			if e.since > 0 {
				if now-e.since >= window {
					delete(set, id) // the window closed: the sweep's from here
					continue
				}
				if now < e.due {
					continue // the backoff: not this batch
				}
			}
			out = append(out, id)
		}
		if len(set) == 0 {
			delete(s.pluginRetry, key)
		}
	}
	return out
}

// pluginRetryPrune settles one batch's verdicts into the retry set — the
// set's one writer per batch (the consumer calls it after grouping and
// before the calls, so a served or skipped group's own note below still
// applies to the seats that stayed):
//
//   - joined under its OWN (producer, org) key: the group's outcome owns
//     the seat from here; a waiting seat resets to a skipped one (the
//     note deletes it when served, re-seats it when skipped).
//   - held — the batch found its owner waitable but undescribed: seated
//     on its first sighting (a skipped seat among them becomes a
//     waiting one in place: the org's share bounds new seats only), or
//     advanced one rung of the ladder.
//   - a waiting seat the batch examined (examined: the ids it loaded)
//     and neither joined nor held: its owner is gone (stopped, disabled,
//     conflict, unregistered) or its project stopped enabling the type —
//     it leaves, the sweep's from here.
//   - a waiting seat not examined this batch (its rung not due) waits on.
//   - every other seat leaves, as before this change: a skipped result
//     later hidden or pruned (absent from the store), one whose project
//     stopped enabling the type (no TTL or generation stamp: the batch's
//     own grouping is the liveness test), and one that joined only a
//     group of ANOTHER producer — after an ownership change the former
//     owner's share would otherwise linger while the new owner serves the
//     result every batch.
func (s *Service) pluginRetryPrune(joined, held map[pluginRetryKey]map[string]bool, examined map[string]bool) {
	s.pluginMu.Lock()
	defer s.pluginMu.Unlock()
	now := nowMillis()
	// (1) THE HELD IDS: a waitable-but-undescribed owner's results are
	// seated on their first sighting, or advanced one rung when a re-join
	// found the owner still undescribed. The org's share bounds NEW seats
	// as it bounds skipped ones (pluginRetryOrgCap): past it a result is
	// the sweep's, as a park was. A seated id — a SKIPPED one too (its
	// group was skipped, then its owner went down before the next batch)
	// — becomes a waiting seat in place: left a skipped seat it would
	// re-join every poll, unpaced and unbounded, for as long as the
	// plugin stayed down.
	for key, ids := range held {
		if s.pluginRetry == nil {
			s.pluginRetry = map[pluginRetryKey]map[string]pluginRetryEntry{}
		}
		set := s.pluginRetry[key]
		if set == nil {
			set = map[string]pluginRetryEntry{}
			s.pluginRetry[key] = set
		}
		for id := range ids {
			e, seated := set[id]
			if seated && e.since > 0 {
				e.joins++
				e.due = now + pluginRestartWaitRung(e.joins).Milliseconds()
				set[id] = e
				continue
			}
			if !seated && len(set) >= pluginRetryOrgCap {
				continue // the org's share is full: the sweep's
			}
			set[id] = pluginRetryEntry{since: now, due: now + pluginRestartWaitRung(0).Milliseconds()} // the first sighting
		}
	}
	// (2) THE VERDICTS
	for key, set := range s.pluginRetry {
		mine, wait := joined[key], held[key]
		for id, e := range set {
			switch {
			case wait != nil && wait[id]:
				// seated or advanced above
			case mine != nil && mine[id]:
				set[id] = pluginRetryEntry{}
			case e.since > 0 && !examined[id]:
				// not this batch's (its rung was not due): the wait goes on
			default:
				delete(set, id)
			}
		}
		if len(set) == 0 {
			delete(s.pluginRetry, key)
		}
	}
}

// pluginRetryNote folds one group's outcome into the retry set: a
// SERVED member leaves it; a SKIPPED member (an unsent chunk, or a group
// stopped at a gate) joins it under the org's own share (bounded by
// pluginRetryOrgCap per (producer, org)) as a skipped seat — never a
// waiting one: its owner is described, and the group's own scheduling
// skipped it.
func (s *Service) pluginRetryNote(g *pluginGroup, served, skipped []pluginGroupMember) {
	s.pluginMu.Lock()
	defer s.pluginMu.Unlock()
	key := pluginRetryKey{producer: g.producer, org: g.org}
	if len(served) > 0 {
		if set := s.pluginRetry[key]; set != nil {
			for _, m := range served {
				delete(set, m.req.ResultID)
			}
		}
	}
	if len(skipped) == 0 {
		return
	}
	if s.pluginRetry == nil {
		s.pluginRetry = map[pluginRetryKey]map[string]pluginRetryEntry{}
	}
	set := s.pluginRetry[key]
	if set == nil {
		set = map[string]pluginRetryEntry{}
		s.pluginRetry[key] = set
	}
	for _, m := range skipped {
		if len(set) >= pluginRetryOrgCap {
			break
		}
		set[m.req.ResultID] = pluginRetryEntry{}
	}
}

// pluginRetryLand is THE LANDING (R5): the batch that served a result it
// re-joined from the retry set resolves that result's open plugin park
// NOW, when the fact stored — through resolveParkUnit, the sweep's own
// engine, under the same resolved_at compare-and-set (a concurrent sweep
// tick wins exactly once). Before this the fact landed next batch while
// the attach waited a park interval: the retry was hollow. A park whose
// fact did not store (the plugin declined the result, the call failed,
// the store refused) is not touched: the sweep keeps its schedule and
// its attempts. rejoined names the ids the batch re-joined (never its
// fresh events: processResult drives those itself right after).
func (s *Service) pluginRetryLand(ctx context.Context, rejoined []string) {
	if len(rejoined) == 0 {
		return
	}
	parks, err := s.pluginRetryOpenParks(ctx, rejoined)
	if err != nil {
		s.log.Warn("plugin detector retry: a re-joined member's parks could not be read; the sweep's", "err", err.Error())
		return
	}
	if len(parks) == 0 {
		return
	}
	// the fact read the sweep itself makes (gen-aware, one snapshot), on
	// the read pool: only a park whose fact IS stored resolves here
	tx, err := s.db.Read.BeginTx(ctx, nil)
	if err != nil {
		s.log.Warn("plugin detector retry: the landing's fact read could not begin; the sweep's", "err", err.Error())
		return
	}
	var due []fpParkRow
	for _, p := range parks {
		if s.asyncStoredFactTx(ctx, tx, p.projectID, p.resultID, p.fpType) != "" {
			due = append(due, p)
		}
	}
	_ = tx.Rollback()
	for _, p := range due {
		if err := s.resolveParkUnit(ctx, p); err != nil {
			s.log.Warn("plugin detector retry: a served member's park did not resolve; the sweep's",
				"result", p.resultID, "type", p.fpType, "err", err.Error())
		}
	}
}

// pluginRetryOpenParks answers the open plugin-type park rows of the
// given results (the sweep's own row shape; non-plugin parks are not the
// retry set's and stay the sweep's).
func (s *Service) pluginRetryOpenParks(ctx context.Context, resultIDs []string) ([]fpParkRow, error) {
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT result_id, org_id, project_id, fp_type, detector_id, fp_gen, cause, attempts, parked_at, next_attempt_at
		 FROM result_fp_parks
		 WHERE resolved_at IS NULL AND result_id IN (`+strings.Join(expandPlaceholders(len(resultIDs)), ",")+`)`), anySlice(resultIDs)...)
	if err != nil {
		return nil, fmt.Errorf("retry landing parks: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []fpParkRow
	for rows.Next() {
		var p fpParkRow
		if err := rows.Scan(&p.resultID, &p.orgID, &p.projectID, &p.fpType, &p.detectorID, &p.fpGen,
			&p.cause, &p.attempts, &p.parkedAt, &p.nextAttemptAt); err != nil {
			return nil, fmt.Errorf("retry landing park row: %w", err)
		}
		if !strings.HasPrefix(p.fpType, FPTypePluginPrefix) {
			continue
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// pluginProjectFacts is one project's share of a consumer batch's kept
// plugin answers WITH the identity each type's call ran under (pinned,
// per type): the store lands under it — never under the identity the
// snapshot reads at store time (the final seam review, finding 2).
type pluginProjectFacts struct {
	facts  []ResultTypedFingerprints
	pinned map[string]asyncIdentity
}

// pluginKept is one served group awaiting the store-time leg after the
// join: the group and its answer.
type pluginKept struct {
	g   *pluginGroup
	res pluginGroupResult
}

// pluginDetectGroups runs one consumer batch's plugin groups: the
// plugins distributed over a bounded worker set, each plugin's groups
// SEQUENTIALLY in rotated order under the one-in-flight lock and the
// three-budget cap. Answers the kept facts per project, each type under
// the identity its call ran under. Every group's outcome is recorded by
// pluginDetectGroup; a skipped group records nothing and its results
// re-join the next batch (pluginRetryMembers).
//
// THE STORE-TIME LEG (the final seam review, finding 2): the join is the
// window — it waits for the slowest plugin, up to the 15 s budget — so
// AFTER it, when the answers hand over to the store, each kept group's
// identity is read against the CURRENT snapshot: a producer or
// generation that moved since the call (a respawn with a bump, a reload
// that changed the type's owner) DROPS the group's facts and sends its
// served members back through the retry set, recording no outcome; the
// next batch re-sends them under the identity then current. A fact is
// frozen at first write and the read path resolves the current
// identity, so nothing may land under a moved one. What stays is pinned
// from the call itself (g.producer, the echoed generation, the project's
// marker) and stored through the pinned map — never re-resolved.
func (s *Service) pluginDetectGroups(ctx context.Context, groups []*pluginGroup) map[string]pluginProjectFacts {
	if len(groups) == 0 {
		return nil
	}
	batch := s.newPluginBatch()
	byPlugin := map[string][]*pluginGroup{}
	for _, g := range groups {
		byPlugin[g.pluginID] = append(byPlugin[g.pluginID], g)
	}
	var order []string
	for id := range byPlugin {
		gs := byPlugin[id]
		sort.SliceStable(gs, func(i, j int) bool {
			if gs[i].org != gs[j].org {
				return gs[i].org < gs[j].org
			}
			if gs[i].producer != gs[j].producer {
				return gs[i].producer < gs[j].producer
			}
			return gs[i].cfgHash < gs[j].cfgHash
		})
		byPlugin[id] = s.rotatePluginGroups(id, gs)
		order = append(order, id)
	}
	sort.Strings(order)
	workers := runtime.GOMAXPROCS(0)
	if workers > pluginDetectWorkersMax {
		workers = pluginDetectWorkersMax
	}
	workers = max(1, min(workers, len(order)))
	jobs := make(chan string)
	var wg sync.WaitGroup
	var mu sync.Mutex
	var kept []*pluginKept
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for id := range jobs {
				for _, g := range byPlugin[id] {
					res := s.pluginDetectGroup(ctx, g, batch)
					skipped := res.unservedMembers
					if !res.served {
						skipped = g.members // stopped at a gate: nothing sent, the whole group waits
					}
					s.pluginRetryNote(g, res.servedMembers, skipped)
					if len(res.facts) == 0 {
						continue
					}
					mu.Lock()
					kept = append(kept, &pluginKept{g: g, res: res})
					mu.Unlock()
				}
				s.advancePluginCursor(id, batch.servedCount(id))
			}
		}()
	}
	for _, id := range order {
		jobs <- id
	}
	close(jobs)
	wg.Wait()
	return s.pluginKeepAnswers(ctx, kept)
}

// pluginKeepAnswers is the post-join store-time leg of one consumer
// batch's kept answers: the identity each call ran under, read against
// the current snapshot; a moved group drops whole and its served members
// re-join the retry set, the rest hand over per project under the pinned
// identity (pluginDetectGroups names the law).
func (s *Service) pluginKeepAnswers(ctx context.Context, kept []*pluginKept) map[string]pluginProjectFacts {
	out := map[string]pluginProjectFacts{}
	for _, k := range kept {
		g, res := k.g, k.res
		movedType := ""
		for _, f := range res.facts {
			for _, tf := range f.Facts {
				if s.pluginIdentityMoved(tf.Type, g.producer, res.echoed) {
					movedType = tf.Type
					break
				}
			}
			if movedType != "" {
				break
			}
		}
		if movedType != "" {
			s.pluginRetryNote(g, nil, res.servedMembers)
			s.log.Info("plugin detector answers dropped: the identity moved since the call (a respawn under a new generation, or a reload that changed the type's owner); the results re-join the next batch under the identity now current",
				"detector", g.producer, "org", g.org, "type", movedType, "call_generation", res.echoed, "results", len(res.servedMembers))
			continue
		}
		projectOf := make(map[string]string, len(g.members))
		for _, m := range g.members {
			projectOf[m.req.ResultID] = m.project
		}
		for _, f := range res.facts {
			project, ok := projectOf[f.ResultID]
			if !ok {
				continue
			}
			a := out[project]
			if a.pinned == nil {
				a.pinned = map[string]asyncIdentity{}
			}
			for _, tf := range f.Facts {
				if _, done := a.pinned[tf.Type]; !done {
					a.pinned[tf.Type] = s.pluginPinnedFrom(ctx, s.db.Read, s.db.Rebind, project, g.producer, res.echoed)
				}
			}
			a.facts = append(a.facts, f)
			out[project] = a
		}
	}
	return out
}

// rotatePluginGroups answers the plugin's groups in this batch's start
// order: the per-plugin cursor (advanced by the groups each batch
// served) rotates the round robin so the same orgs are not starved at
// the tail every batch (design 4.2, H9).
func (s *Service) rotatePluginGroups(pluginID string, groups []*pluginGroup) []*pluginGroup {
	if len(groups) < 2 {
		return groups
	}
	s.pluginMu.Lock()
	if s.pluginCursor == nil {
		s.pluginCursor = map[string]int{}
	}
	start := s.pluginCursor[pluginID] % len(groups)
	s.pluginMu.Unlock()
	if start == 0 {
		return groups
	}
	out := make([]*pluginGroup, 0, len(groups))
	out = append(out, groups[start:]...)
	return append(out, groups[:start]...)
}

func (s *Service) advancePluginCursor(pluginID string, served int) {
	if served <= 0 {
		return
	}
	s.pluginMu.Lock()
	if s.pluginCursor == nil {
		s.pluginCursor = map[string]int{}
	}
	s.pluginCursor[pluginID] += served
	s.pluginMu.Unlock()
}

// pluginFlightLock answers the per-plugin-process one-in-flight lock
// (RULING R4): one call in flight per plugin, held at the bridge, the
// consumer and the seed job sharing it.
func (s *Service) pluginFlightLock(pluginID string) *sync.Mutex {
	s.pluginMu.Lock()
	defer s.pluginMu.Unlock()
	if s.pluginFlight == nil {
		s.pluginFlight = map[string]*sync.Mutex{}
	}
	l := s.pluginFlight[pluginID]
	if l == nil {
		l = &sync.Mutex{}
		s.pluginFlight[pluginID] = l
	}
	return l
}

// pluginProbeKey / pluginProbeState key the determinism probe's
// bookkeeping: per (org, producer), the spawn epoch the state belongs
// to and how many batches the pair served OK under it. NEVER PRUNED, by
// choice (the triage review of record's note): the book is bounded by
// construction, one small entry per distinct (org, producer) pair that
// ever served a call, reset in place when the epoch moves; an org that
// goes away leaves one stale entry behind (a handful of bytes), which is
// cheaper than sweeping the map on the hot path, where every group call
// reads it under pluginMu.
type pluginProbeKey struct{ org, producer string }

type pluginProbeState struct {
	epoch  int64
	served int
}

// pluginProbeDue answers whether the determinism probe runs for this
// group: the first served batch after every spawn, then every 16th
// served batch.
func (s *Service) pluginProbeDue(org, producer string, epoch int64) bool {
	s.pluginMu.Lock()
	defer s.pluginMu.Unlock()
	st := s.pluginProbeState(org, producer, epoch)
	return st.served == 0 || (st.served+1)%pluginProbeEvery == 0
}

func (s *Service) pluginProbeServed(org, producer string, epoch int64) {
	s.pluginMu.Lock()
	defer s.pluginMu.Unlock()
	s.pluginProbeState(org, producer, epoch).served++
}

func (s *Service) pluginProbeState(org, producer string, epoch int64) *pluginProbeState {
	if s.pluginProbeBook == nil {
		s.pluginProbeBook = map[pluginProbeKey]*pluginProbeState{}
	}
	key := pluginProbeKey{org: org, producer: producer}
	st := s.pluginProbeBook[key]
	if st == nil || st.epoch != epoch {
		st = &pluginProbeState{epoch: epoch}
		s.pluginProbeBook[key] = st
	}
	return st
}

// pluginDetectGroup sends ONE group's detect calls under the bridge's
// laws and answers the kept facts. The gates, in order (design 4.1 and
// 4.2): the plugin's state (running with a valid describe), the
// (org, producer) breaker, the one-in-flight lock (non-blocking), and
// the batch's wall budget and abandoned mark — a group stopped at any
// of them is SKIPPED: nothing sent, no outcome, no breaker count; its
// results park transient and the next batch serves them (rotated).
// A call that is sent records its outcome against (org, producer) in
// the per-org health map and the breaker. The seed job passes its own
// one-shot batch (seedPluginChunk) and reads an unserved group as a
// deferral.
func (s *Service) pluginDetectGroup(ctx context.Context, g *pluginGroup, batch *pluginBatch) pluginGroupResult {
	res := pluginGroupResult{producer: g.producer, generation: g.generation}
	if len(g.members) == 0 {
		res.why = "the group is empty"
		return res
	}
	// (1) THE STATE GATE: running with a valid describe. A disabled
	// plugin is the classifier's deterministic arm; a loaded, starting,
	// restarting, stopped or undescribed one its transient arm — nothing
	// is sent and nothing recorded either way.
	reg, described, ok := s.pluginLivenessOf(g.producer)
	if !ok {
		res.why = "no loaded plugin declares the detector"
		return res
	}
	if reg.State == plugin.StateDisabled {
		res.why = errPluginDisabled.Error()
		return res
	}
	if reg.State != plugin.StateRunning || !described {
		res.why = "the plugin is not serving (state " + string(reg.State) + ", described=" + fmt.Sprint(described) + ")"
		return res
	}
	// (1b) THE CONFIG GATE (design 2.2's RULING): the ONE place a plugin
	// config is validated — the wire is reachable only through this
	// function, from the consumer, the seed and the park re-ask alike, so
	// no invalid config can ever be sent (the save path refuses one with
	// a 400 besides; the read-time sanitize exempts derived keys and
	// checks grammar only). A failing config reads error with detail
	// config-invalid for the group: nothing sent, NO breaker count (the
	// host refused it; the plugin never saw it). The record is written
	// for the whole (org, producer) from this one project's bad config:
	// it flips only the park-cause LABELS of the org's other results
	// under the same producer (producer_down instead of no_fact_yet),
	// never what is sent or stored, and within a batch the last group's
	// verdict wins; the verdict is cached by (producer, generation,
	// config hash), so the validation runs once per distinct config.
	if err := s.pluginConfigProblem(reg, g.config); err != nil {
		res.why = "config-invalid: " + err.Error()
		if s.setPluginHookHealth(g.org, g.producer, fpOutcomeError) {
			s.log.Warn("plugin detector group refused: its config does not satisfy the described schema (nothing sent, no breaker count)",
				"detector", g.producer, "org", g.org, "err", err.Error())
		}
		return res
	}
	// (2) THE BREAKER: while (org, producer) is open the producer is not
	// called — no outcome, no counting (the circuit already spoke).
	if s.breakerBlocks(ctx, s.db.Read, g.org, g.producer) {
		res.why = "the breaker for this org is open"
		return res
	}
	// (3) THE ONE-IN-FLIGHT LOCK: non-blocking. Held means another call
	// of this plugin process is in flight (the consumer's, while the seed
	// asks): the group waits for the next batch, the seed defers.
	lock := s.pluginFlightLock(g.pluginID)
	if !lock.TryLock() {
		res.why = "another detect call of this plugin is in flight"
		return res
	}
	defer lock.Unlock()
	// (4) the wall budget and the abandoned mark (the seed's one-shot
	// batch carries the same cap for its own call).
	if !batch.allow(g.pluginID) {
		res.why = "the plugin's wall budget for this batch is spent"
		return res
	}
	prov := s.pluginProviderFor(g.pluginID)
	if prov == nil {
		res.why = "the plugin exposes no running detector provider"
		return res
	}
	epoch := s.pluginSpawnEpoch(g.pluginID)
	// (5) the calls: the group splits at the wire caps; each call is one
	// outcome. A failure stops the group's remaining chunks (the plugin
	// just failed this very group).
	chunks := chunkPluginMembers(g.members)
	for ci, ch := range chunks {
		if ci > 0 && !batch.allow(g.pluginID) {
			// the budget ran out mid-group: this chunk and every later one
			// is SKIPPED (no outcome) and re-joins the next batch through
			// the retry set, while the chunks already sent keep their facts
			res.unservedMembers = append(res.unservedMembers, membersOf(chunks[ci:])...)
			return res
		}
		cr := s.pluginCall(ctx, g, prov, ch, batch, epoch, ci == 0)
		if !cr.served {
			if ci == 0 {
				cr.unservedMembers = membersOf(chunks)
				return cr
			}
			res.unservedMembers = append(res.unservedMembers, membersOf(chunks[ci:])...)
			return res
		}
		batch.noteServed(g.pluginID)
		if cr.err == nil && cr.echoed != g.generation {
			// THE CALL RAN UNDER ANOTHER GENERATION THAN THE GROUP'S KEY
			// (the final seam review, finding 2): the process described a new
			// formula between the grouping and the call (a respawn with a
			// bump). The call was sent and its outcome stands recorded (the
			// plugin answered lawfully); its answers are NOT kept — they are
			// not the key's formula, and a fact is frozen at first write — and
			// EVERY member of the group re-joins the next batch, which groups
			// under the generation now described. Nothing stores under a
			// stale key.
			res.moved = true
			res.served = true
			res.facts, res.servedMembers = nil, nil
			res.unservedMembers = membersOf(chunks)
			return res
		}
		res.servedMembers = append(res.servedMembers, ch...)
		if cr.err != nil {
			// the plugin just failed this very group: the later chunks are
			// not sent (skipped, re-joined), the failure stands recorded
			res.served, res.err = true, cr.err
			if ci+1 < len(chunks) {
				res.unservedMembers = append(res.unservedMembers, membersOf(chunks[ci+1:])...)
			}
			return res
		}
		res.served = true
		res.facts = append(res.facts, cr.facts...)
		res.echoed = cr.echoed
	}
	return res
}

// membersOf flattens chunks back into their members (in order).
func membersOf(chunks [][]pluginGroupMember) []pluginGroupMember {
	var out []pluginGroupMember
	for _, ch := range chunks {
		out = append(out, ch...)
	}
	return out
}

// pluginCall sends ONE detect call (at most 500 requests, under the
// byte cap) with the determinism probe when due, and records the
// outcome. served=false answers that nothing was sent (the plugin
// stopped serving between the gates and the call).
func (s *Service) pluginCall(ctx context.Context, g *pluginGroup, prov plugin.DetectorProvider, members []pluginGroupMember, batch *pluginBatch, epoch int64, probeEligible bool) pluginGroupResult {
	res := pluginGroupResult{producer: g.producer, generation: g.generation}
	inputs := make([]plugin.DetectorDetectInput, len(members))
	for i, m := range members {
		inputs[i] = plugin.DetectorDetectInput{Status: m.req.Status, Message: m.req.Message, Trace: m.req.Trace, StableKey: m.req.StableKey}
	}
	out, err := prov.Detect(ctx, g.detector, g.config, inputs)
	if err != nil && ctx.Err() != nil && errors.Is(err, context.Canceled) {
		res.why = "the caller withdrew before the answer"
		return res // the consumer's own shutdown: nobody's outcome
	}
	o, sent := pluginCallOutcome(err)
	if !sent {
		if errors.Is(err, plugin.ErrStopped) {
			// A DELIBERATE STOP abandoned the WRITTEN call (design 2.1, THE
			// SENT CONTRACT: an operator's disable, a reload, the server's
			// stop): not a crash, nothing recorded — and the members are
			// marked, so their first classification parks transiently
			// whatever the plugin reads by then (an operator's disable lands
			// `disabled` BEFORE the kill that abandons the call; the mark is
			// the classifier's arm 3a).
			s.pluginStoppedNote(g.producer, members)
			res.why = "the host stopped the plugin while the call was in flight (" + err.Error() + ")"
			return res
		}
		res.why = "the plugin stopped serving before the call was sent (" + err.Error() + ")"
		return res
	}
	res.served = true
	if o == fpOutcomeTimeout {
		batch.noteAbandoned(g.pluginID)
		res.err = err
		s.recordPluginOutcome(ctx, g.org, g.producer, o, "the detect call did not answer within its budget")
		return res
	}
	if o != fpOutcomeOK {
		res.err = err
		s.recordPluginOutcome(ctx, g.org, g.producer, o, err.Error())
		return res
	}
	// THE CONTENT LAW (G8, then G10 after it): a fact the result's
	// project did not enable drops; every answered fact dropped for the
	// group is an ERROR — the producer is broken, not declining.
	facts, kept := pluginContentLaw(members, &out)
	if out.Answered > 0 && kept == 0 {
		res.err = fmt.Errorf("plugin detector %s: every answered fact was invalid for this group (%d answered, none enabled for its projects)", g.producer, out.Answered)
		s.recordPluginOutcome(ctx, g.org, g.producer, fpOutcomeError, res.err.Error())
		return res
	}
	// THE DETERMINISM PROBE (RULING R5): the first served batch after
	// every spawn and every 16th after — a second, shuffled call under
	// the same lock; its call spends one budget unit; a difference
	// rejects THIS group (nothing stored, error nondeterministic); a
	// probe that times out is a real hang (timeout recorded).
	if probeEligible && s.pluginProbeDue(g.org, g.producer, epoch) && batch.allow(g.pluginID) {
		po, perr := s.pluginProbe(ctx, g, prov, members, &out)
		if po != fpOutcomeOK {
			batch.noteServed(g.pluginID)
			if po == fpOutcomeTimeout {
				batch.noteAbandoned(g.pluginID)
			}
			res.err = perr
			s.recordPluginOutcome(ctx, g.org, g.producer, po, perr.Error())
			return res
		}
	}
	s.pluginProbeServed(g.org, g.producer, epoch)
	s.recordPluginOutcome(ctx, g.org, g.producer, fpOutcomeOK, "")
	res.facts = facts
	// THE CALL'S OWN GENERATION (the final seam review, finding 2): the
	// answers are kept under the generation the plugin echoed for THIS
	// call, never the one a later snapshot reads — the store pins it.
	res.echoed = out.Generation
	return res
}

// pluginCallOutcome maps the provider's error to the substrate's
// outcome (decision 3, under the host's written-or-not contract): a
// timeout is the timeout kind; a refusal BEFORE any byte reached a
// process (the host wraps ErrNotSent and ErrDetectorUnavailable for a
// not-running or stopping plugin, ErrCircuitOpen for a disabled one) is
// NOT a sent call and records nothing; so is plugin.ErrStopped, a WRITTEN
// call a DELIBERATE stop abandoned (an operator's disable, a reload,
// the server's stop: design 2.1, THE SENT CONTRACT, the ruling at
// 680772ba) — it is the host's doing, never a crash, so no outcome and
// no breaker count (pluginCall marks its members for a transient park);
// everything else is an error — ErrPluginDead now means an UNPLANNED
// death after the write (a crash mid-call), and structural garbage and
// the all-invalid escalation ride the same arm.
func pluginCallOutcome(err error) (fpOutcome, bool) {
	var te *plugin.TimeoutError
	switch {
	case err == nil:
		return fpOutcomeOK, true
	case errors.As(err, &te):
		return fpOutcomeTimeout, true
	case errors.Is(err, plugin.ErrNotSent), errors.Is(err, plugin.ErrStopped), errors.Is(err, plugin.ErrCircuitOpen), errors.Is(err, plugin.ErrDetectorUnavailable):
		return 0, false
	default:
		// a process that died on or around the call (the host answers
		// ErrPluginDead for a mid-call death too — "waiting for
		// detector.detect") is an ERROR: the call was sent, the plugin
		// crashed on it (F1: each batch records error), and the host's own
		// crash streak counts the crash besides
		return fpOutcomeError, true
	}
}

// pluginContentLaw applies G8 (a fact of a type the result's project
// did not enable drops — data the policy did not ask for) and answers
// the kept facts with how many survived.
func pluginContentLaw(members []pluginGroupMember, out *plugin.DetectorDetectOutcome) ([]ResultTypedFingerprints, int) {
	var facts []ResultTypedFingerprints
	kept := 0
	for _, r := range out.Results {
		if r.I < 0 || r.I >= len(members) {
			continue
		}
		m := members[r.I]
		var keep []TypedFingerprint
		for _, f := range r.Facts {
			if !m.enabled[f.Type] {
				continue // G8
			}
			keep = append(keep, TypedFingerprint{Type: f.Type, Hash: f.Key})
			kept++
		}
		if len(keep) > 0 {
			facts = append(facts, ResultTypedFingerprints{ResultID: m.req.ResultID, Facts: keep})
		}
	}
	return facts, kept
}

// pluginProbe re-sends a sample of the group (at most 8 requests,
// shuffled, re-indexed) as a second call and compares the keys per
// request. Answers the outcome the group records (ok when the two
// calls agree) and its error.
func (s *Service) pluginProbe(ctx context.Context, g *pluginGroup, prov plugin.DetectorProvider, members []pluginGroupMember, first *plugin.DetectorDetectOutcome) (fpOutcome, error) {
	idx := make([]int, len(members))
	for i := range idx {
		idx[i] = i
	}
	rng := rand.New(rand.NewSource(time.Now().UnixNano())) //nolint:gosec // G404: the probe's sample of at most pluginProbeSample group members, shuffled so the second call sees an unbiased sample; which members are re-sent is no secret and nothing rides on its unpredictability (fix-lint-gosec, R-LG-8)
	rng.Shuffle(len(idx), func(i, j int) { idx[i], idx[j] = idx[j], idx[i] })
	if len(idx) > pluginProbeSample {
		idx = idx[:pluginProbeSample]
	}
	inputs := make([]plugin.DetectorDetectInput, len(idx))
	for k, oi := range idx {
		m := members[oi]
		inputs[k] = plugin.DetectorDetectInput{Status: m.req.Status, Message: m.req.Message, Trace: m.req.Trace, StableKey: m.req.StableKey}
	}
	second, err := prov.Detect(ctx, g.detector, g.config, inputs)
	o, sent := pluginCallOutcome(err)
	if !sent {
		return fpOutcomeOK, nil // the plugin stopped between the calls: nothing to compare, nothing to count
	}
	if o != fpOutcomeOK {
		return o, fmt.Errorf("plugin detector %s: the determinism probe's call failed: %w", g.producer, err)
	}
	firstOf := map[int][]plugin.DetectorFact{}
	for _, r := range first.Results {
		firstOf[r.I] = r.Facts
	}
	secondOf := map[int][]plugin.DetectorFact{}
	for _, r := range second.Results {
		secondOf[r.I] = r.Facts
	}
	for k, oi := range idx {
		if !samePluginFacts(firstOf[oi], secondOf[k]) {
			return fpOutcomeError, fmt.Errorf("plugin detector %s: nondeterministic, request %d answered different keys on two calls of one process; the group's answers are dropped", g.producer, oi)
		}
	}
	return fpOutcomeOK, nil
}

// samePluginFacts compares two requests' answered fact sets (order
// within a result is the plugin's and does not matter).
func samePluginFacts(a, b []plugin.DetectorFact) bool {
	if len(a) != len(b) {
		return false
	}
	set := map[string]bool{}
	for _, f := range a {
		set[f.Type+"\x00"+f.Key] = true
	}
	for _, f := range b {
		if !set[f.Type+"\x00"+f.Key] {
			return false
		}
	}
	return true
}

// chunkPluginMembers splits a group's members into call-sized chunks:
// at most pluginDetectCallRequests each and under the wire's byte cap
// (estimated per member with envelope headroom).
func chunkPluginMembers(members []pluginGroupMember) [][]pluginGroupMember {
	var out [][]pluginGroupMember
	var cur []pluginGroupMember
	bytes := 0
	for _, m := range members {
		size := len(m.req.Status) + len(m.req.Message) + len(m.req.Trace) + len(m.req.StableKey) + 128
		if len(cur) > 0 && (len(cur) >= pluginDetectCallRequests || bytes+size > pluginDetectCallBytes) {
			out = append(out, cur)
			cur, bytes = nil, 0
		}
		cur = append(cur, m)
		bytes += size
	}
	if len(cur) > 0 {
		out = append(out, cur)
	}
	return out
}

// recordPluginOutcome folds one sent call's outcome into the per-org
// health record (arm 5's read) and the (org, producer) breaker, and
// logs the transition into a failure (a plugin that stays down logs
// once, not per batch).
func (s *Service) recordPluginOutcome(ctx context.Context, org, producer string, o fpOutcome, detail string) {
	if s.setPluginHookHealth(org, producer, o) && o != fpOutcomeOK {
		s.log.Warn("plugin detector failed: its types store nothing for this group this batch and the breaker counts",
			"detector", producer, "org", org, "outcome", fpOutcomeName(o), "detail", detail)
	}
	s.breakerRecord(ctx, []string{org}, producer, o)
}

// --- the consumer's grouping ----------------------------------------------------

// pluginGroupBuilder collects one consumer batch's groups: a result
// joins (org, detector, generation, config hash) only through a type
// its project's EFFECTIVE policy enables that a DESCRIBED, LOADED
// detector owns — never across orgs. A type whose owner is loaded and
// waitable but not described seats nothing and is HELD instead
// (fix-plugin-restart-retry): the prune keeps the result waiting for the
// batch after the plugin describes.
type pluginGroupBuilder struct {
	svc   *Service
	snap  *plugin.DetectorSnapshot
	byKey map[string]*pluginGroup
	orgOf map[string]string
	list  []*pluginGroup
	held  map[pluginRetryKey]map[string]bool // this batch's waitable-but-undescribed owners' results, per (producer, org)
}

func newPluginGroupBuilder(s *Service) *pluginGroupBuilder {
	return &pluginGroupBuilder{svc: s, snap: s.pluginSnapshotFresh(), byKey: map[string]*pluginGroup{}, orgOf: map[string]string{},
		held: map[pluginRetryKey]map[string]bool{}}
}

// add joins one result to its project's enabled plugin types' groups.
// cfg is the project's resolved policy; the project's org resolves once
// per project through the scope read ("" reads the default org, the
// breaker's convention).
func (b *pluginGroupBuilder) add(ctx context.Context, r FingerprintRequest, cfg FingerprintConfig) {
	if b.snap == nil || len(cfg.PluginTypes) == 0 {
		return
	}
	org, seen := b.orgOf[r.ProjectID]
	if !seen {
		org = scopeOf(ctx, b.svc.db.Read, b.svc.db.Rebind, r.ProjectID).org
		if org == "" {
			org = defaultOrgID
		}
		b.orgOf[r.ProjectID] = org
	}
	enabled := make(map[string]bool, len(cfg.PluginTypes))
	for _, t := range cfg.PluginTypes {
		enabled[t] = true
	}
	for _, t := range cfg.PluginTypes {
		if !strings.HasPrefix(t, FPTypePluginPrefix) {
			continue
		}
		reg, tr, ok := b.snap.Type(t)
		if !ok || !tr.Owner || !reg.Described {
			if pluginRestartWaitable(reg, tr, ok) {
				// loaded, own, and describing again on its own (a restart, a
				// start): nothing to send yet — the result waits for the batch
				// after the describe instead of a park interval
				key := pluginRetryKey{producer: reg.ProducerID, org: org}
				if b.held[key] == nil {
					b.held[key] = map[string]bool{}
				}
				b.held[key][r.ResultID] = true
			}
			continue // undeclared (unregistered), not described, or not its owner's: nothing to send — the classifier's arms speak
		}
		config := json.RawMessage(`{}`)
		if c := cfg.Detectors[reg.ConfigKey]; len(c) > 0 && string(c) != "null" {
			config = c
		}
		cfgHash := canonicalConfigHash(config)
		key := org + "\x00" + reg.ProducerID + "\x00" + reg.Desc.Generation + "\x00" + cfgHash
		g := b.byKey[key]
		if g == nil {
			g = &pluginGroup{org: org, pluginID: reg.PluginID, producer: reg.ProducerID, detector: reg.DetectorID,
				generation: reg.Desc.Generation, config: config, cfgHash: cfgHash}
			b.byKey[key] = g
			b.list = append(b.list, g)
		}
		g.members = append(g.members, pluginGroupMember{req: r, project: r.ProjectID, enabled: enabled})
	}
}

// canonicalConfigHash answers the group key's config leg: the hash of
// the canonical JSON of the value ({} when the detector has no schema
// or the key is absent).
func canonicalConfigHash(config json.RawMessage) string {
	if len(config) == 0 || string(config) == "null" {
		config = json.RawMessage(`{}`)
	}
	sum := sha256.Sum256(normalizeJSON(config))
	return hex.EncodeToString(sum[:])
}

// errPluginDidNotRun is the seed's refusal for a group the plugin
// really failed (the call errored, timed out or was rejected by the
// probe): the outcome is recorded, the chunk did not store, the marker
// must not land (the JS precedent's errJSDidNotRun).
var errPluginDidNotRun = errors.New("the plugin detector did not run")

// seedPluginChunk is the seed job's plugin path (design 4.1, review
// item 1): ONE chunk of one project through the bridge's per-detector
// group call for the detector that owns the seeded type — with the
// project's resolved config and the seeded type only; no other
// attached hook is ever called. The one-in-flight lock is taken
// non-blocking: held by the consumer's call, the chunk DEFERS through
// the errSeedDeferred sentinel (seed_job.go: the pass stops without the
// completion marker, records no outcome, logs no failure). A plugin not
// serving now (starting, down, disabled, not yet described, its breaker
// open) defers the same way: nothing ran, nothing counts. A group the
// plugin really failed answers errPluginDidNotRun (its outcome stands
// recorded). Answers how many facts landed under the PINNED identity —
// THE CALL's (the final seam review, finding 2, its fix d): the scan
// pinned pid BEFORE the call, so the chunk DEFERS when the call ran
// under another generation than pid (a respawn with a bump between the
// pin and the call: a generation-1 Key must never land under the p9.g0
// the scan pinned), and again when the identity moved between the call
// and the store (the consumer's store-time leg, the same law: nothing
// lands under an identity that is no longer current). Both are the
// sentinel, as for the lock: no marker, no outcome, the unit stays
// pending and re-pins under the identity now current.
func (s *Service) seedPluginChunk(ctx context.Context, project, fpType string, reqs []FingerprintRequest) (int64, error) {
	pid, ok := s.pluginIdentityFor(ctx, s.db.Read, s.db.Rebind, project, fpType)
	if !ok {
		return 0, fmt.Errorf("%w: %s has no described plugin generation yet", errSeedDeferred, fpType)
	}
	_, reg, _ := s.pluginTypeStateOf(fpType)
	cfg := s.fpCfgFor(ctx, s.db.Read, project)
	config := json.RawMessage(`{}`)
	if c := cfg.Detectors[reg.ConfigKey]; len(c) > 0 && string(c) != "null" {
		config = c
	}
	org := scopeOf(ctx, s.db.Read, s.db.Rebind, project).org
	if org == "" {
		org = defaultOrgID
	}
	enabled := map[string]bool{fpType: true}
	g := &pluginGroup{org: org, pluginID: reg.PluginID, producer: pid.producer, detector: reg.DetectorID,
		generation: reg.Desc.Generation, config: config, cfgHash: canonicalConfigHash(config)}
	for _, r := range reqs {
		g.members = append(g.members, pluginGroupMember{req: r, project: project, enabled: enabled})
	}
	res := s.pluginDetectGroup(ctx, g, s.newPluginBatch())
	if !res.served {
		return 0, fmt.Errorf("%w: %s (%s)", errSeedDeferred, fpType, res.why)
	}
	if res.err != nil {
		return 0, pluginDidNotRun(res.err)
	}
	if res.moved {
		return 0, fmt.Errorf("%w: %s's call ran under another generation than the group's key %s (the scan pinned %s); the marker stays untouched", errSeedDeferred, fpType, g.generation, pid.gen)
	}
	// THE CALL'S IDENTITY, checked twice: against the scan's pin (the
	// producer called and the generation echoed are the ones the scan
	// filtered on), then against the CURRENT identity at store time.
	pinned := s.pluginPinnedFrom(ctx, s.db.Read, s.db.Rebind, project, g.producer, res.echoed)
	if pinned != pid {
		return 0, fmt.Errorf("%w: %s's call answered under %s while the scan pinned %s (the marker stays untouched)", errSeedDeferred, fpType, pluginSeedTag(pinned), pluginSeedTag(pid))
	}
	if s.pluginIdentityMoved(fpType, g.producer, res.echoed) {
		return 0, fmt.Errorf("%w: %s's identity moved since the call (a respawn or an ownership change); the unit re-pins under the identity now current", errSeedDeferred, fpType)
	}
	n, err := s.storeAsyncFacts(ctx, project, res.facts, map[string]asyncIdentity{fpType: pinned})
	if err != nil {
		return 0, err
	}
	return int64(n), nil
}

// pluginReaskBatch is THE PARK SWEEP'S RE-ASK (spec "Recovery re-drives
// the park: a plugin that failed batches answers again; the parked
// results attach under the plugin's type on the next sweep"), BATCHED
// per (org, producer, generation, config hash) across one sweep's units
// so a recovered producer is asked once per group, not once per park:
// every unit of a plugin primary joins its group through the same
// bridge gates (a producer still down, disabled, broken or skipped
// answers nothing and the parks re-enqueue exactly as before — the
// attempt budget bounds the re-asks). A kept answer stores under the
// pinned identity — THE CALL's (the final seam review, finding 2: the
// producer called, the generation it echoed, the project's marker) — in
// its OWN transaction, before the sweep's unit transactions read the
// fact (the read path's named exception resolves the same identity);
// when that identity moved between the call and the store (a respawn
// with a bump, an ownership change) nothing stores and the park
// re-enqueues as before: the next sweep re-asks under the identity then
// current. The one-in-flight lock is taken per group call as
// everywhere: held by the consumer, that group's parks wait for the
// next sweep. Non-plugin parks, pruned or hidden results, an
// undescribed detector and a type the policy no longer enables ask
// nothing. The sweep calls it once per batch, before resolving units.
func (s *Service) pluginReaskBatch(ctx context.Context, units []fpParkRow) {
	byKey := map[string]*pluginGroup{}
	order := []string{}
	for _, p := range units {
		if s.pluginBridgeOwnerOf(p.fpType) == nil {
			continue
		}
		g, ok := s.pluginReaskGroupFor(ctx, p)
		if !ok {
			continue
		}
		key := g.org + "\x00" + g.producer + "\x00" + g.generation + "\x00" + g.cfgHash
		existing := byKey[key]
		if existing == nil {
			byKey[key] = g // the first unit's group carries the key's identity and its own member
			order = append(order, key)
			continue
		}
		existing.members = append(existing.members, g.members...)
	}
	for _, key := range order {
		g := byKey[key]
		res := s.pluginDetectGroup(ctx, g, s.newPluginBatch())
		if !res.served || res.err != nil || res.moved || len(res.facts) == 0 {
			continue
		}
		// THE STORE-TIME LEG (finding 2, its fix c): the identity the call
		// ran under, read against the current snapshot — a moved group
		// stores nothing here (no retry set for parks: the sweep's own Δ
		// re-asks under the identity then current)
		movedType := ""
		for _, f := range res.facts {
			for _, tf := range f.Facts {
				if s.pluginIdentityMoved(tf.Type, g.producer, res.echoed) {
					movedType = tf.Type
					break
				}
			}
			if movedType != "" {
				break
			}
		}
		if movedType != "" {
			s.log.Info("plugin detector re-ask answers dropped: the identity moved since the call; the parks re-enqueue and the next sweep re-asks under the identity now current",
				"detector", g.producer, "org", g.org, "type", movedType, "call_generation", res.echoed)
			continue
		}
		// the facts store per project, each fact type under the project's
		// own pinned identity (the call's generation, its marker)
		byProject := map[string][]ResultTypedFingerprints{}
		projectOf := map[string]string{}
		for _, m := range g.members {
			projectOf[m.req.ResultID] = m.project
		}
		for _, f := range res.facts {
			if p, ok := projectOf[f.ResultID]; ok {
				byProject[p] = append(byProject[p], f)
			}
		}
		for project, facts := range byProject {
			pinned := map[string]asyncIdentity{}
			for _, f := range facts {
				for _, tf := range f.Facts {
					if _, done := pinned[tf.Type]; done {
						continue
					}
					pinned[tf.Type] = s.pluginPinnedFrom(ctx, s.db.Read, s.db.Rebind, project, g.producer, res.echoed)
				}
			}
			if _, serr := s.storeAsyncFacts(ctx, project, facts, pinned); serr != nil {
				s.hookFallbackWarn(g.producer+"@"+project, "the park sweep's re-ask stored nothing: "+serr.Error())
			}
		}
	}
}

// pluginReaskGroupFor builds the one-member group a parked result would
// join (its texts from the data plane, its project's org, config and
// enabled set), or false when there is nothing to ask.
func (s *Service) pluginReaskGroupFor(ctx context.Context, p fpParkRow) (*pluginGroup, bool) {
	var in matchInput
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT r.status, r.message, r.trace, COALESCE(r.stable_key,'') FROM test_results r WHERE r.id = ? AND r.hidden = 0`), p.resultID).
		Scan(&in.status, &in.message, &in.trace, &in.stableKey)
	if err != nil {
		return nil, false // pruned or hidden: the sweep's own read reports it
	}
	_, reg, ok := s.pluginTypeStateOf(p.fpType)
	if !ok {
		return nil, false
	}
	if _, ok := s.pluginIdentityFor(ctx, s.db.Read, s.db.Rebind, p.projectID, p.fpType); !ok {
		return nil, false // declared, never described: nothing to key an answer under
	}
	cfg := s.fpCfgFor(ctx, s.db.Read, p.projectID)
	enabled := make(map[string]bool, len(cfg.PluginTypes))
	for _, t := range cfg.PluginTypes {
		enabled[t] = true
	}
	if !enabled[p.fpType] {
		return nil, false // the policy no longer enables it: gated_off is the sweep's answer
	}
	config := json.RawMessage(`{}`)
	if c := cfg.Detectors[reg.ConfigKey]; len(c) > 0 && string(c) != "null" {
		config = c
	}
	org := scopeOf(ctx, s.db.Read, s.db.Rebind, p.projectID).org
	if org == "" {
		org = defaultOrgID
	}
	g := &pluginGroup{org: org, pluginID: reg.PluginID, producer: reg.ProducerID, detector: reg.DetectorID,
		generation: reg.Desc.Generation, config: config, cfgHash: canonicalConfigHash(config),
		members: []pluginGroupMember{{req: FingerprintRequest{ProjectID: p.projectID, ResultID: p.resultID,
			Status: in.status, Message: in.message, Trace: in.trace, StableKey: in.stableKey}, project: p.projectID, enabled: enabled}}}
	return g, true
}

// pluginDidNotRun wraps a group failure for the seed path.
func pluginDidNotRun(err error) error { return fmt.Errorf("%w: %w", errPluginDidNotRun, err) }

// --- the stop mark (design 2.1, THE SENT CONTRACT) --------------------------------

// pluginStoppedMark is one result whose WRITTEN call a deliberate stop
// abandoned (plugin.ErrStopped: an operator's disable, a reload, the
// server's stop). The classifier's arm 3a (park.go) reads it ONCE, at the
// result's first classification, and answers a transient park whatever
// the plugin's state reads by then: an operator's disable lands
// `disabled` BEFORE the kill that abandons the call, so the state alone
// would resolve the fallback at once for a result that was about to get
// the plugin's answer. The sweep decides from there (re-asked after the
// next successful spawn; a plugin still disabled at that tick reads the
// disabled arm). In memory, like the retry set (a restart falls back to
// the sweep over its own rows).
type pluginStoppedMark struct {
	producer string
	at       time.Time
}

// pluginStoppedNote marks a stopped call's members for the classifier.
// Marks older than one park interval are dropped first: the batch's own
// classification follows within milliseconds, so a mark that outlives
// the interval belongs to a consumer that died before classifying (its
// event re-polls and classifies under the state) or to a retry-set
// member whose park row predates the stop (the sweep owns it).
func (s *Service) pluginStoppedNote(producer string, members []pluginGroupMember) {
	s.pluginMu.Lock()
	defer s.pluginMu.Unlock()
	now := time.Now()
	if s.pluginStopped == nil {
		s.pluginStopped = map[string]pluginStoppedMark{}
	}
	for id, m := range s.pluginStopped {
		if now.Sub(m.at) >= parkMinRetryDeltaMs*time.Millisecond {
			delete(s.pluginStopped, id)
		}
	}
	for _, m := range members {
		s.pluginStopped[m.req.ResultID] = pluginStoppedMark{producer: producer, at: now}
	}
}

// pluginStoppedTake answers whether the result's plugin-type call was
// abandoned by a deliberate stop (and consumes the mark: the park row is
// the durable record from here). A mark of another producer is not the
// result's (never the case today: one producer per type) and stays. THE
// AGE CHECK (the triage review of record): a mark at least one park
// interval old is an ORPHAN, a stopped member that was never classified
// (a hidden result, a consumer that died before its classification), and
// is REJECTED AND DELETED here, never honoured: a late classification must
// read the plugin state, not a stale stop. Pruning inside pluginStoppedNote
// alone left such a mark alive until the next stop.
func (s *Service) pluginStoppedTake(resultID, producer string) bool {
	s.pluginMu.Lock()
	defer s.pluginMu.Unlock()
	m, ok := s.pluginStopped[resultID]
	if !ok {
		return false
	}
	if time.Since(m.at) >= parkMinRetryDeltaMs*time.Millisecond {
		delete(s.pluginStopped, resultID)
		return false
	}
	if m.producer != producer {
		return false
	}
	delete(s.pluginStopped, resultID)
	return true
}

// --- the candidates read (design section 6) ------------------------------------

// PluginCandidate is one registered plugin type as the candidates read
// lists it: METADATA ONLY — never the plugin's directory, digest,
// environment, stderr or config schema text. The field names are the
// client's (web/src/api/types.ts PluginPolicyCandidate).
type PluginCandidate struct {
	// Type is the policy's spelling, plugin:<slug>.
	Type string `json:"type"`
	// PluginID is the owning plugin's id; DetectorID its detector's.
	PluginID   string `json:"pluginId"`
	DetectorID string `json:"detectorId"`
	// Name is the plugin's own single-line label: '' until it described,
	// then kept from the last valid describe while the plugin is down,
	// restarting, disabled or stopped (design 2.1).
	Name string `json:"name"`
	// Description is the plugin's own single-line text (untrusted, rendered as text); kept like Name.
	Description string `json:"description"`
	// Role is the MANIFEST's role, known before any process speaks.
	Role string `json:"role"`
	// Confidence is the described confidence; medium until the describe answered, then kept like Name.
	Confidence string `json:"confidence"`
	// Strictness is the described display hint; the window label until described, then kept like Name.
	Strictness string `json:"strictness"`
	// Warning is the described enable-time warning, untrusted text at most 400 bytes; kept like Name.
	Warning string `json:"warning"`
	// Generation is the described formula generation: live-only ('' until
	// described, and while the plugin is not running: a kept copy is text
	// for a reader, never a formula).
	Generation string `json:"generation"`
	// State is design 2.1's vocabulary: running | starting | down | disabled | conflict | unavailable.
	State string `json:"state"`
	// ConfigKey is the derived policy key (p- and 16 hex) the detector's config is stored under.
	ConfigKey string `json:"configKey"`
	// Nameable is always true at the project plane (the generic row law).
	Nameable bool `json:"nameable"`
	// Reason is "" while running; the state's honest note otherwise.
	Reason string `json:"reason"`
}

// PluginCandidates lists every registered plugin type, whatever its
// state, from the CURRENT describe snapshot (design section 6): one
// entry per DECLARATION — the owner's row AND each conflict loser's own
// row in state conflict (design 2.1's table: "loser of a type-ownership
// conflict | conflict | the owner's | the owner's"). THE CONFLICT LOSER IS
// LISTED (task 7; the docs lane's find): the editor's row model composes
// a type's ONE row from the entries the read carries (web
// detectionPolicy.ts pluginRowsOf: the owner first, then the losers,
// whose plugin ids become the row's alsoDeclaredBy and conflictsWith),
// so a skipped loser left the editor one entry per type and the
// Conflict chip and the ownership note could never render. THE WIRE
// CARRIES NO CROSS-REFERENCE LIST OF ITS OWN (the master's ruling R-1):
// the client composes both lists from the rows, and the fourteen fields
// are the contract (web/src/api/types.ts). The rows come in snapshot
// order — plugin id, then manifest order — which is the host's ownership
// order too (the id-sorted first plugin owns the type), so a type's
// owner precedes its losers and the losers follow in byte order. A type
// no loaded plugin declares is ABSENT (the client renders it
// unregistered). Metadata only.
//
// THE LAST VALID DESCRIBE IS KEPT FOR DISPLAY (design 2.1, the ruling
// at f6752887): while the plugin is down, restarting, disabled or
// stopped, Desc holds the DISPLAY fields of the describe its last
// process answered (the detector's name and description, per type its
// confidence, strictness and warning; cleared when the plugin is removed
// or its manifest changes). They are read here whatever Described says,
// so an operator's disable never blanks the row's name in the very state
// where a reader needs it — and whatever the type's ownership says: a
// loser's row carries the display fields of ITS OWN describe. A valid
// describe always names the detector, so a non-empty Desc.Name marks a
// kept copy and an empty one a detector never described (no display
// name: the editor shows the type name alone, confidence the
// until-described medium). The GENERATION alone stays behind the live
// guard: a kept copy is text for a reader, never a formula (the seed
// marker and the identity read the live describe).
func (s *Service) PluginCandidates() []PluginCandidate {
	snap := s.pluginSnapshotFresh()
	out := []PluginCandidate{}
	if snap == nil {
		return out
	}
	for _, reg := range snap.Detectors {
		kept := reg.Described || reg.Desc.Name != ""
		descOf := map[string]plugin.DetectorTypeDescriptor{}
		if kept {
			for _, t := range reg.Desc.Types {
				descOf[t.Name] = t
			}
		}
		for _, tr := range reg.Types {
			// a conflict loser's declaration is LISTED, in the state the host
			// gives it (conflict whatever its process does)
			c := PluginCandidate{Type: tr.Name, PluginID: reg.PluginID, DetectorID: reg.DetectorID,
				Role: tr.Role, Confidence: ConfidenceMedium, Strictness: StrictnessWindow,
				State: string(tr.State), ConfigKey: reg.ConfigKey, Nameable: true}
			if d, ok := descOf[tr.Name]; ok {
				c.Confidence, c.Strictness, c.Warning = d.Confidence, d.Strictness, d.Warning
			}
			if kept {
				c.Name, c.Description = reg.Desc.Name, reg.Desc.Description
			}
			if reg.Described {
				c.Generation = reg.Desc.Generation
			}
			c.Reason = pluginCandidateReason(plugin.DetectorTypeState(c.State))
			out = append(out, c)
		}
	}
	return out
}

// pluginCandidateReason is the state's honest note ("" while running):
// the editor renders it beside the state chip.
func pluginCandidateReason(state plugin.DetectorTypeState) string {
	switch state {
	case plugin.DetectorStateStarting:
		return "the plugin is starting: its types match under the declared fallback until it runs"
	case plugin.DetectorStateDown:
		return "the plugin is down (restarting or stopped): its types park until it runs"
	case plugin.DetectorStateDisabled:
		return "the plugin is disabled (by the operator or its host breaker): matching uses the built-in fallback"
	case plugin.DetectorStateConflict:
		return "another loaded plugin owns this type or its config key: matching uses the built-in fallback"
	case plugin.DetectorStateUnavailable:
		return "the plugin runs but has not described its detectors: its types park until it does"
	}
	return ""
}
