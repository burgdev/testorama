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
	"crypto/sha256"
	"encoding/hex"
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
type FingerprintHook interface {
	ID() string
	Types() []string
	Fingerprints(ctx context.Context, batch []FingerprintRequest) ([]ResultTypedFingerprints, error)
}

// AttachFingerprintHooks wires the hook source (nil detaches). The
// consumer reads the snapshot per batch; health is tracked per hook id
// from the consumer's calls.
func (s *Service) AttachFingerprintHooks(hooks []FingerprintHook) {
	s.fpHookMu.Lock()
	defer s.fpHookMu.Unlock()
	s.fpHooks = hooks
	// fresh attach: everything healthy until a call says otherwise
	s.fpHookHealth = map[string]bool{}
	s.fpHookOwner = map[string]string{}
	for _, h := range hooks {
		s.fpHookHealth[h.ID()] = true
		for _, t := range h.Types() {
			s.fpHookOwner[t] = h.ID()
		}
	}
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

// setHookHealth records one hook's batch outcome and answers whether
// the state TRANSITIONED (the caller logs transitions only — a hook
// that stays down logs once, not per batch).
func (s *Service) setHookHealth(id string, ok bool) bool {
	s.fpHookMu.Lock()
	defer s.fpHookMu.Unlock()
	was, tracked := s.fpHookHealth[id]
	s.fpHookHealth[id] = ok
	return !tracked || was != ok
}

// asyncTypeAvailable answers whether one async type may participate
// in matching NOW: a hook owns the type, is attached, and its last
// batch answered (async producers today are the plugin hooks — the
// protocol adapter and the script runtime register through the same
// registry as they land). Unattached/down → false → the selector
// falls back to the builtin rule (ResolveMatchType).
func (s *Service) asyncTypeAvailable(fpType string) bool {
	s.fpHookMu.RLock()
	defer s.fpHookMu.RUnlock()
	id, owned := s.fpHookOwner[fpType]
	return owned && s.fpHookHealth[id]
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
// per hook, answers merged. A hook that errors or exceeds the timeout
// contributes NOTHING for the batch (its facts are simply absent —
// stored facts are frozen at first write, so a late answer never
// rewrites) and its health flips down (the rate-limited transition
// log). The ctx the consumer holds is NOT the call ctx: each call gets
// a fresh timeout so one batch's budget bounds every hook.
func (s *Service) runFingerprintHooks(ctx context.Context, batch []FingerprintRequest) []ResultTypedFingerprints {
	hooks := s.fingerprintHooks()
	if len(hooks) == 0 || len(batch) == 0 {
		return nil
	}
	var out []ResultTypedFingerprints
	for _, h := range hooks {
		callCtx, cancel := context.WithTimeout(ctx, FingerprintHookTimeout)
		ans, err := h.Fingerprints(callCtx, batch)
		cancel()
		if err != nil {
			if s.setHookHealth(h.ID(), false) {
				s.log.Warn("fingerprint plugin hook failed: its types store nothing this batch and matching falls back until it answers",
					"plugin", h.ID(), "err", err.Error())
			}
			continue
		}
		s.setHookHealth(h.ID(), true)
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
// has no file to name, and an empty hash must never enter the
// registry.
func (ExampleFailingFileHook) Fingerprints(_ context.Context, batch []FingerprintRequest) ([]ResultTypedFingerprints, error) {
	out := make([]ResultTypedFingerprints, 0, len(batch))
	for _, r := range batch {
		fact, ok := failingFileFact(FingerprintConfig{}, r)
		if !ok {
			continue
		}
		out = append(out, ResultTypedFingerprints{ResultID: r.ResultID, Facts: []TypedFingerprint{fact}})
	}
	return out, nil
}

// failingFileFact renders the example fact for one request: the first
// surviving trace line's FILE identity — the last path-ish segment of
// the frame, line number stripped (failing-file, not failing-line),
// normalized, hashed with the plugin domain tag ("p" — disjoint from
// the builtin v1/v2 tags).
func failingFileFact(cfg FingerprintConfig, r FingerprintRequest) (TypedFingerprint, bool) {
	for _, raw := range survivingFrames(cfg, r.Trace) {
		file := failingFileOfFrame(raw)
		if file == "" {
			continue
		}
		h := sha256.New()
		h.Write([]byte("p\n"))
		h.Write([]byte(strings.ToLower(strings.TrimSpace(r.Status))))
		h.Write([]byte("\n"))
		h.Write([]byte(file))
		h.Write([]byte("\n"))
		return TypedFingerprint{Type: ExampleFailingFileType, Hash: hex.EncodeToString(h.Sum(nil))}, true
	}
	return TypedFingerprint{}, false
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
