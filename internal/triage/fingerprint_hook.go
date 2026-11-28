package triage

// fingerprint_hook.go — the plugin fingerprint hook (openspec
// add-fingerprint-types, task 3): the plugin platform's seam for
// custom fingerprint formulas ("this would make it easy to write
// custom plugins how to do the fingerprint" — the owner's words). A
// hook maps failing results to [(type, hash)] facts; plugin types
// register with the same uniqueness as the builtins and the project's
// policy gates which of them store (the settings gate) and which one
// matches (the match_type selector).
//
// THE PLACEMENT LAW: hooks run BATCHED per ingest batch, in the ASYNC
// CONSUMER — never inside the ingest transaction. The ingest stamp
// (MatchFailureTx) never calls a hook; while a hook is unattached,
// timing out or down, the world stores the builtin types only and
// matching falls back to the builtin rule (logged, rate-limited) — a
// hung plugin can slow one consumer batch by the timeout, never the
// ingest path, never matching itself.
//
// The seam is an interface (the ingest.PluginHooks pattern): the
// server wires the plugin platform's adapter onto it; tests and the
// worked example below implement it directly.

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"
)

// FingerprintHookTimeout bounds one hook's batch call (the plugin
// platform's default call budget, spec 07). A hung plugin loses at
// most this per consumer batch.
const FingerprintHookTimeout = 5 * time.Second

// FingerprintRequest is one failing result of a hook batch: the raw
// text fields every formula may read (the same fields the builtin
// formulas and the ingest stamp see — nothing else crosses the seam).
type FingerprintRequest struct {
	ProjectID string
	ResultID  string
	CaseID    string
	Status    string
	Message   string
	Trace     string
	StableKey string
}

// FingerprintHook is the plugin fingerprint contract: pure, batched,
// bounded. Types() is the REGISTRATION (called once per attach/snapshot
// — the settings gate and the match_type selector reference these
// names); Fingerprints computes facts for a batch. Implementations must
// be safe for concurrent calls and must not touch the database.
//
// THE SEAM CONTRACT (add-async-detector-substrate, the flip): the
// answer field is READ AS A KEY — a readable, capped (≤512B), valid
// UTF-8 string; the HOST computes and stores every hash
// (host_hash.go: hex(sha256(domainTag(type, detector_id, fp_gen) ||
// key))). No hash input, domain tag, or stored identity crosses the
// seam in either direction: requests carry raw text fields ONLY,
// answers are Keys, and no read API or error hands hash inputs back.
type FingerprintHook interface {
	ID() string
	Types() []string
	Fingerprints(ctx context.Context, batch []FingerprintRequest) ([]ResultTypedFingerprints, error)
}

// AttachFingerprintHooks wires the hook source (nil detaches). The
// consumer reads the snapshot per batch; health is tracked per hook id
// from the consumer's calls.
//
// ATTACH KEEPS WHAT IT DOES NOT REPLACE (add-detector-plugin-protocol,
// design section 3): the server re-attaches on every plugin host reload,
// so an attach REPLACES only the hook set's own entries and leaves every
// other producer's outcome alone: the JS rows' entries (they record
// through setHookHealth with nothing attached) and a plugin producer's
// per-org records while its hook stays in the set. A hook the new set no
// longer carries is deleted; a non-bridge hook that stays or arrives
// reads healthy until a call says otherwise (the substrate's standing
// contract).
//
// THE TWO RESET MOMENTS (design 3, the ruling from the wiring's review):
// a plugin producer's per-org records (the health outcome and the
// consecutive-failure count) start over when a NEW HOST is wired (a load
// or a reload: AttachPluginDetectors sees the host pointer change and
// resets before this attach runs) and when an operator enables the
// plugin (ResetPluginProducer, the server's synchronous call), and NEVER
// on a crash respawn: the per-org consecutive-failure count must survive
// a respawn, or an org whose content crashes the plugin on every call
// would never reach the threshold and the host breaker would disable the
// plugin for every tenant. So THIS attach keeps every carried producer's
// records whatever its spawn epoch: the stored epochs are the producer
// set's bookkeeping (which producers a new set still carries), never a
// reset trigger, and a same-host re-attach after a respawn resets
// nothing.
func (s *Service) AttachFingerprintHooks(hooks []FingerprintHook) {
	s.fpHookMu.Lock()
	defer s.fpHookMu.Unlock()
	old := s.fpHooks
	s.fpHooks = hooks
	newIDs := map[string]FingerprintHook{}
	for _, h := range hooks {
		newIDs[h.ID()] = h
	}
	health := s.fpHookHealth
	if health == nil {
		health = map[string]fpOutcome{}
	}
	if s.fpPluginHealth == nil {
		s.fpPluginHealth = map[pluginHealthKey]fpOutcome{}
	}
	if s.fpPluginEpoch == nil {
		s.fpPluginEpoch = map[string]int64{}
	}
	// the spawn epochs of the new set's plugin producers, read NOW (the
	// producer set's bookkeeping: a carried producer keeps its records
	// whatever the epoch)
	carried := map[string]int64{}
	for _, h := range hooks {
		if b, ok := h.(*pluginBridgeHook); ok {
			carried[b.ID()] = b.spawnEpoch()
		}
	}
	for _, oh := range old {
		nh, kept := newIDs[oh.ID()]
		if !kept {
			delete(health, oh.ID()) // retired with its hook
			continue
		}
		if _, isBridge := nh.(*pluginBridgeHook); isBridge {
			continue // a carried plugin producer's entry stands (its per-org records are its record)
		}
		health[oh.ID()] = fpOutcomeOK
	}
	for _, h := range hooks {
		if _, tracked := health[h.ID()]; !tracked {
			health[h.ID()] = fpOutcomeOK // fresh attach: healthy until a call says otherwise
		}
	}
	// the per-(org, producer) plugin records: a producer the new set no
	// longer carries starts over (deleted with its hook); a carried one
	// keeps its records whatever its spawn epoch (a respawn is not a
	// reset: the load/reload reset is AttachPluginDetectors', on a host
	// change)
	for producer := range s.fpPluginEpoch {
		if _, ok := carried[producer]; ok {
			continue
		}
		for k := range s.fpPluginHealth {
			if k.producer == producer {
				delete(s.fpPluginHealth, k)
			}
		}
		delete(s.fpPluginEpoch, producer)
	}
	for producer, epoch := range carried {
		s.fpPluginEpoch[producer] = epoch
	}
	s.fpHookHealth = health
	s.fpHookOwner = map[string]string{}
	for _, h := range hooks {
		for _, t := range h.Types() {
			s.fpHookOwner[t] = h.ID()
		}
	}
}

// pluginHealthKey is the plugin producers' health record key: per (org,
// <pluginId>/<detectorId>), design 5.5.
type pluginHealthKey struct{ org, producer string }

// setPluginHookHealth records one plugin producer group's outcome for
// ONE org and answers whether that org's record TRANSITIONED (the
// caller logs transitions only).
func (s *Service) setPluginHookHealth(org, producer string, o fpOutcome) bool {
	s.fpHookMu.Lock()
	defer s.fpHookMu.Unlock()
	if s.fpPluginHealth == nil {
		s.fpPluginHealth = map[pluginHealthKey]fpOutcome{}
	}
	k := pluginHealthKey{org: org, producer: producer}
	was, tracked := s.fpPluginHealth[k]
	s.fpPluginHealth[k] = o
	return !tracked || was != o
}

// pluginHookHealthOf answers one plugin producer's last outcome for one
// org (untracked reads ok — an unknown producer was never called).
func (s *Service) pluginHookHealthOf(org, producer string) fpOutcome {
	s.fpHookMu.RLock()
	defer s.fpHookMu.RUnlock()
	return s.fpPluginHealth[pluginHealthKey{org: org, producer: producer}]
}

// fingerprintHooks snapshots the attached hooks (nil = none).
func (s *Service) fingerprintHooks() []FingerprintHook {
	s.fpHookMu.RLock()
	defer s.fpHookMu.RUnlock()
	if len(s.fpHooks) == 0 {
		return nil
	}
	out := make([]FingerprintHook, len(s.fpHooks))
	copy(out, s.fpHooks)
	return out
}

// fpOutcome is one producer batch's outcome — the failure KIND rides
// the health record (add-async-detector-substrate): ok | error |
// timeout | budget (the 250ms-from-the-CPU-pool-slot breach — S5's
// pool wires the signal, the enum and the breaker's counting accept
// it now, the stated boundary; a budget breach is a failure like any
// other: no facts stored + the breaker counts).
type fpOutcome uint8

const (
	fpOutcomeOK fpOutcome = iota
	fpOutcomeError
	fpOutcomeTimeout
	fpOutcomeBudget
)

// setHookHealth records one hook's batch outcome and answers whether
// the state TRANSITIONED (the caller logs transitions only — a hook
// that stays down logs once, not per batch).
func (s *Service) setHookHealth(id string, o fpOutcome) bool {
	s.fpHookMu.Lock()
	defer s.fpHookMu.Unlock()
	if s.fpHookHealth == nil {
		// LAZY (add-js-detector-runtime): the map was born with the plugin
		// hooks' attach — a producer that is not a hook (a JS detectors
		// row, jsrun.go) records its outcome with nothing attached.
		s.fpHookHealth = map[string]fpOutcome{}
	}
	was, tracked := s.fpHookHealth[id]
	s.fpHookHealth[id] = o
	return !tracked || was != o
}

// hookHealthOf answers one producer's last batch outcome (untracked
// reads ok — an unknown producer was never called; the registry's
// owner check governs unregistered names).
func (s *Service) hookHealthOf(id string) fpOutcome {
	s.fpHookMu.RLock()
	defer s.fpHookMu.RUnlock()
	return s.fpHookHealth[id]
}

// asyncHookOwner answers the hook id owning one async type ("", false
// when no attached hook owns it).
func (s *Service) asyncHookOwner(fpType string) (string, bool) {
	s.fpHookMu.RLock()
	defer s.fpHookMu.RUnlock()
	id, ok := s.fpHookOwner[fpType]
	return id, ok
}

// asyncTypeAvailable answers whether one async type may participate
// in matching NOW: a producer owns the type, is attached, and its last
// batch answered ok (async producers today are the plugin hooks — the
// protocol adapter and the script runtime register through the same
// registry as they land). Unattached/down → false → the selector
// falls back to the builtin rule (ResolveMatchType).
func (s *Service) asyncTypeAvailable(fpType string) bool {
	s.fpHookMu.RLock()
	defer s.fpHookMu.RUnlock()
	id, owned := s.fpHookOwner[fpType]
	return owned && s.fpHookHealth[id] == fpOutcomeOK
}

// hookFallbackWarn logs a plugin-type fallback (rate-limited per type —
// the fpPlaneWarn discipline: a down hook logs once per window, never
// per failure).
func (s *Service) hookFallbackWarn(fpType, why string) {
	s.fpHookMu.Lock()
	if s.fpHookWarnAt == nil {
		s.fpHookWarnAt = map[string]int64{}
	}
	now := nowMillis()
	if last, ok := s.fpHookWarnAt[fpType]; ok && now-last < fpWarnEvery.Milliseconds() {
		s.fpHookMu.Unlock()
		return
	}
	s.fpHookWarnAt[fpType] = now
	s.fpHookMu.Unlock()
	s.log.Warn("fingerprint plugin type unavailable: matching falls back to the builtin rule",
		"type", fpType, "reason", why)
}

// runFingerprintHooks is the consumer's batch step: one bounded call
// per hook, answers merged. THE BREAKER (add-async-detector-
// substrate): while a producer's circuit is open for every org the
// batch serves it is NOT CALLED (its outcome records as a skip — the
// classification answers breaker_disabled). A hook that errors,
// times out, or breaches the CPU-pool budget contributes NOTHING for
// the batch (its facts are simply absent — stored facts are frozen at
// first write, so a late answer never rewrites); its health flips to
// the failure KIND and the breaker counts (per (org, producer)). The
// ctx the consumer holds is NOT the call ctx: each call gets a fresh
// timeout so one batch's budget bounds every hook.
func (s *Service) runFingerprintHooks(ctx context.Context, batch []FingerprintRequest) []ResultTypedFingerprints {
	hooks := s.fingerprintHooks()
	if len(hooks) == 0 || len(batch) == 0 {
		return nil
	}
	orgs := s.batchOrgsOf(ctx, batch)
	var out []ResultTypedFingerprints
	for _, h := range hooks {
		if _, bridge := h.(pluginBridgeMarker); bridge {
			// the plugin bridge is served by the per-detector group call
			// (plugindetector.go), never hook by hook over a batch (design
			// R3): no call, no outcome here
			continue
		}
		blocked := false
		for _, org := range orgs {
			if s.breakerBlocks(ctx, s.db.Read, org, h.ID()) {
				blocked = true
				break
			}
		}
		if blocked {
			// while open the producer is NOT CALLED — no outcome, no
			// breaker counting (the circuit already spoke)
			continue
		}
		callCtx, cancel := context.WithTimeout(ctx, FingerprintHookTimeout)
		ans, err := h.Fingerprints(callCtx, batch)
		cancel()
		o := fpOutcomeOK
		switch {
		case err == nil:
			o = fpOutcomeOK
		case errors.Is(err, context.DeadlineExceeded):
			o = fpOutcomeTimeout // the FingerprintHookTimeout breach — distinct from an error answer
		case errors.Is(err, ErrDetectorBudget):
			o = fpOutcomeBudget // the CPU-pool slot signal (S5 wires the pool)
		default:
			o = fpOutcomeError
		}
		if s.setHookHealth(h.ID(), o) && o != fpOutcomeOK {
			s.log.Warn("fingerprint plugin hook failed: its types store nothing this batch and matching falls back until it answers",
				"plugin", h.ID(), "outcome", fpOutcomeName(o), "err", err.Error())
		}
		s.breakerRecord(ctx, orgs, h.ID(), o)
		if o != fpOutcomeOK {
			continue
		}
		out = append(out, ans...)
	}
	return out
}

// --- the worked example -------------------------------------------------------
//
// ExampleFailingFileHook is the worked example plugin formula: the
// failing FILE identity — the first surviving non-excluded trace
// frame's file location (path:line stripped of the line number), plus
// the status. It answers "one defect per failing file" — deliberately
// coarser than the builtins, exactly the shape a team might want for
// triaging breakage by area. It registers ONE type
// (plugin:failing-file); a project gates it on
// (fingerprint_policy.plugin_types) and optionally selects it
// (fingerprint_policy.match_type).
//
// It is a real, complete implementation — tests drive it end to end
// (storage, matching, the fallback), and it doubles as the reference
// for plugin-platform adapters.
type ExampleFailingFileHook struct{}

// ExampleFailingFileType is the type ExampleFailingFileHook registers.
const ExampleFailingFileType = FPTypePluginPrefix + "failing-file"

func (ExampleFailingFileHook) ID() string      { return "example:failing-file" }
func (ExampleFailingFileHook) Types() []string { return []string{ExampleFailingFileType} }

// Fingerprints maps each request to its failing-file fact. Results with
// no surviving frame (a trace-less failure) get NO fact: the formula
// has no file to name, and an empty key must never enter the registry.
// THE SEAM FLIP (add-async-detector-substrate): the answer field is a
// KEY — this hook returns its raw file-identity key (status + the
// file, readable) and the HOST hashes it under the producer-namespaced
// tag (host_hash.go). The self-hashed "p\n" form is dead; pre-4a
// example facts (”, ”) never match the new namespaced hashes — the
// versioned PK absorbs the break (the demo-scale rows go inert, the
// hourly reap collects them; stated in the migration notes, no
// backfill owed).
func (ExampleFailingFileHook) Fingerprints(_ context.Context, batch []FingerprintRequest) ([]ResultTypedFingerprints, error) {
	out := make([]ResultTypedFingerprints, 0, len(batch))
	for _, r := range batch {
		key, ok := failingFileKey(FingerprintConfig{}, r)
		if !ok {
			continue
		}
		out = append(out, ResultTypedFingerprints{ResultID: r.ResultID, Facts: []TypedFingerprint{{Type: ExampleFailingFileType, Hash: key}}})
	}
	return out, nil
}

// failingFileKey renders the example formula's raw KEY for one
// request: the first surviving trace line's FILE identity — the last
// path-ish segment of the frame, line number stripped (failing-file,
// not failing-line), normalized — prefixed by the status line. A
// readable key (≤512B, valid UTF-8 by construction); the host's
// domain tag does all the hashing.
func failingFileKey(cfg FingerprintConfig, r FingerprintRequest) (string, bool) {
	for _, raw := range survivingFrames(cfg, r.Trace) {
		file := failingFileOfFrame(raw)
		if file == "" {
			continue
		}
		return strings.ToLower(strings.TrimSpace(r.Status)) + "\n" + file + "\n", true
	}
	return "", false
}

// fileFrameRe captures a frame's file identity: the filename-with-
// extension, path-agnostic (absolute paths, src/ relatives and bare
// jest-style "(shop.spec.ts:12)" frames all answer their file) — the
// shape every mainstream stack trace prints. The LAST match in the
// frame wins: locations print at the frame's tail, so a dotted
// identifier earlier in the line (at shop.checkout (...)) never
// shadows the file (shop.spec.ts). Frames are already NORMALIZED here
// (lowercase, numbers -> <n>), so a trailing :<n> line token simply
// isn't part of the capture: the fact is the FILE, not the line (a
// moved assertion in the same file stays one shape).
var fileFrameRe = regexp.MustCompile(`\b([a-z0-9_.-]+\.[a-z0-9]{1,12})\b`)

// failingFileOfFrame answers the frame's file identity ("" when the
// frame names no file — a bare message line, a normalized <uuid> run).
func failingFileOfFrame(normFrame string) string {
	all := fileFrameRe.FindAllStringSubmatch(normFrame, -1)
	if len(all) == 0 {
		return ""
	}
	return all[len(all)-1][1]
}
