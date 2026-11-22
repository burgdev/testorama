package triage

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/burgdev/testorama/internal/ids"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
)

// The shared match-on-ingest pipeline (openspec add-triage-signature-ux,
// extending spec 12's matching order). The consumer runs it for every
// failed/broken result; SavePatternOverride re-runs it for occurrences a
// narrowed pattern detaches. Order (the ownership rule):
//
//  1. Pattern overrides FIRST — a stored human regex pair REPLACES the
//     computed fingerprint; on any overlap the override wins (the human
//     edit is authoritative). Match is full-confidence attach.
//  2. Computed fingerprint (message + trace normalized-identical):
//     full-confidence attach, suppress re-triage — the historical path.
//     Overridden defects are excluded here: their abandoned fingerprint
//     is UNCLAIMED, so its failures fall through to suggestions instead
//     of resurrecting the defect.
//  3. Message-only tier (same normalized message lines, different
//     surviving trace): a SUGGESTION marked confidence "medium", linked
//     to the candidate defect (defect_id set — one-click merge on
//     confirm). NEVER an auto-attach. Empty-trace results land here too:
//     their signature is the message alone, so a same-message defect
//     with frames differs only in trace — exactly this tier.
//  4. Plain miss → open fingerprint suggestion (aggregated per
//     fingerprint while open), then scope suggestions (link-only).

// matchSource values (migration 00026).
const (
	MatchComputed = "computed"
	MatchOverride = "override"
)

// Confidence tier marker for message-only suggestions (the only tier
// that carries a marker: plain misses and scope suggestions stay "").
const ConfidenceMedium = "medium"

// matchInput carries one failed/broken result through the pipeline.
type matchInput struct {
	project, testRunID, resultID, caseID string
	status, message, trace, stableKey    string
	resultCreatedAt                      int64
	// splitFromDefect (fix-suggestion-lifecycle): when this input rides a
	// pattern NARROWING's detach path (applyOverrideTx), the mint that
	// follows carries the lineage pointer "split from DFC-..." so the
	// re-entry keeps continuity without rewriting history. Empty on the
	// ingest paths (a plain miss has no lineage).
	splitFromDefect string
	// asyncTypes (add-detector-interface, the vocabulary law): whether
	// async-detector matching may participate in THIS resolution — true
	// on the async paths (the consumer, the retriage/split/override
	// passes), false on the ingest stamp (MatchFailureTx: async types
	// are consumer-only by law; an async-selected project stamps with
	// the builtin rule at ingest and the consumer's typed pass heals).
	asyncTypes bool
}

// matchTypeForInput resolves the CONCRETE fingerprint type one failure
// matches under: the project's selector (fpolicy.go — match_type /
// primary, or the legacy case_scoped/signature_anchor spelling), with
// async selections gated on the producer's health AND the project's
// enabled list (the active-set ruling: an async primary the policy
// never gated on has no stored facts — matching under it would
// silently over-split, so it reads as unavailable). THE PLACEMENT
// ANSWER is the registry's (IsAsyncType — the vocabulary law; never a
// prefix check): an async placement whose producer is unavailable (a
// down or ingest-side hook, an unregistered js: name) falls back — to
// the DECLARED builtin fallback when the policy names one
// (add-detection-policy: cfg.Fallback — the park-rule counterpart),
// else to the builtin rule (the legacy derivation), logged
// rate-limited — builtin matching never breaks while an async
// producer is unavailable.
func (s *Service) matchTypeForInput(cfg FingerprintConfig, in matchInput) string {
	sel := cfg.MatchType
	if s.detectors.AsyncSelection(sel) {
		enabled := false
		for _, t := range cfg.PluginTypes {
			if t == sel {
				enabled = true
				break
			}
		}
		if !enabled || !in.asyncTypes || !s.asyncTypeAvailable(sel) {
			why := "no async detector attached"
			if !enabled {
				why = "the type is not in the project's enabled list (no facts would exist)"
			} else if in.asyncTypes {
				why = "the async detector is down or timed out"
			}
			s.hookFallbackWarn(sel, why)
			if cfg.Fallback != "" {
				return cfg.Fallback // the DECLARED fallback (a concrete builtin type)
			}
			return ResolveMatchType(cfg, "", in.status, false)
		}
	}
	return ResolveMatchType(cfg, sel, in.status, true)
}

// matchResultTx runs the matching order for one failure inside the
// caller's transaction: override attach → fingerprint attach →
// (message-tier | plain) suggestion upsert → scope suggestions.
// The fingerprint config is resolved PER PROJECT by the CALLER and
// threaded in (fpolicy.go: project > global row > boot config —
// case_scoped + signature_anchor + match_type; one resolution per
// failure/event, never one per tier — fix round M-g).
func (s *Service) matchResultTx(ctx context.Context, tx *sql.Tx, seq *ids.EventSequencer, in matchInput, cfg FingerprintConfig, ovc *overrideBatchCache) error {
	// Tiers 1-2 (pattern overrides, fingerprint aliases, computed
	// fingerprint): a full-confidence match attaches. resolveAttachTx is
	// the ONE resolution engine: the ingest stamp (MatchFailureTx) shares
	// it, so live ingest and this consumer can never disagree. ovc is the
	// consumer's per-batch override cache (nil on every other caller:
	// one load per failure there, the only honest scope).
	d, err := s.resolveAttachTx(ctx, tx, in, cfg, ovc)
	if err != nil {
		return err
	}
	if d != nil {
		_, err := s.attachTx(ctx, tx, seq, d, in.resultID, in.caseID, in.project, in.testRunID, in.resultCreatedAt, false, ActorSystem)
		return err
	}

	fpType := s.matchTypeForInput(cfg, in)
	fp := FingerprintOfType(cfg, s.detectors, fpType, in.stableKey, in.status, in.message, in.trace)
	sig := SignatureParts(cfg, in.status, in.message, in.trace)

	// 3. The ordered suggest tier (add-detection-policy): on a primary
	// miss, each configured suggest type is probed in LIST ORDER — the
	// first type whose shape a defect CLAIMS sets the suggestion's
	// candidate (defect_id) with the type's declared confidence, and
	// proposed_by records the proposer. The default list is [message]
	// (the historical message-only tier: same normalized message,
	// different surviving trace — a merge candidate, NEVER an
	// auto-attach; empty-trace results land here too). An explicitly
	// empty list turns the tier off (the policy's opt-out).
	candidate, proposedBy, confidence, err := s.suggestCandidateTx(ctx, tx, in, cfg, fp, fpType)
	if err != nil {
		return err
	}
	sigJSON, err := json.Marshal(sig)
	if err != nil {
		return fmt.Errorf("marshal signature: %w", err)
	}
	var defectID any // nil for plain misses; FK allows NULL, never ''
	if candidate != "" {
		defectID = candidate
	}
	// The conditional DO UPDATE makes the occurrence count idempotent
	// under double-consume (a replayed event carries the same result id)
	// and upgrades an existing plain suggestion to the suggest tier when
	// a candidate defect appears after it opened. proposed_by rides the
	// same upgrade path as confidence (a later proposer wins only by
	// actually proposing).
	// 4-tier-1: the LIVE upsert (fix-suggestion-lifecycle). The conflict
	// target is uq_suggestions_live_fp — TYPED (add-fingerprint-types):
	// (project, fp_type, fingerprint) over open OR dismissed rows. A
	// dismissed row BUMPS silently (occurrences++, dismissed_seen++,
	// last_seen) instead of re-minting, and the resurface rule rides the
	// same statement so the hot path needs no extra query: a dismissed
	// row whose dismissed_until has passed flips back open on the failure
	// that woke it. The last_result_id guard keeps replay idempotent;
	// the defect_id/confidence/signature upgrades keep the
	// suggest-tier promotion exactly as before. The type rides the key:
	// the same shape under another type is another triage question, never
	// a bump of a row a human dismissed under the old type.
	if _, err := tx.ExecContext(ctx, s.db.Rebind(
		`INSERT INTO triage_suggestions (id, project_id, kind, fingerprint, fp_type, defect_id, case_id, result_id,
			 category, state, sample_status, sample_message, sample_trace, occurrences, last_result_id,
			 confidence, proposed_by, signature, root_cause_key, split_from_defect, first_seen_at, last_seen_at, updated_at)
		 VALUES (?, ?, 'fingerprint', ?, ?, ?, ?, ?, 'product', 'open', ?, ?, ?, 1, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT (project_id, fp_type, fingerprint) WHERE kind = 'fingerprint' AND state IN ('open', 'dismissed')
		 DO UPDATE SET occurrences = triage_suggestions.occurrences + 1, last_seen_at = excluded.last_seen_at,
			updated_at = excluded.updated_at, last_result_id = excluded.result_id,
			dismissed_seen = CASE WHEN triage_suggestions.state = 'dismissed' THEN triage_suggestions.dismissed_seen + 1
				ELSE triage_suggestions.dismissed_seen END,
			state = CASE WHEN triage_suggestions.state = 'dismissed' AND triage_suggestions.dismissed_until IS NOT NULL
				AND triage_suggestions.dismissed_until <= excluded.updated_at THEN 'open' ELSE triage_suggestions.state END,
			dismissed_until = CASE WHEN triage_suggestions.state = 'dismissed' AND triage_suggestions.dismissed_until IS NOT NULL
				AND triage_suggestions.dismissed_until <= excluded.updated_at THEN NULL ELSE triage_suggestions.dismissed_until END,
			resolution = CASE WHEN triage_suggestions.state = 'dismissed' AND triage_suggestions.dismissed_until IS NOT NULL
				AND triage_suggestions.dismissed_until <= excluded.updated_at THEN '' ELSE triage_suggestions.resolution END,
			defect_id = CASE WHEN excluded.defect_id IS NOT NULL THEN excluded.defect_id ELSE triage_suggestions.defect_id END,
			confidence = CASE WHEN excluded.confidence <> '' THEN excluded.confidence ELSE triage_suggestions.confidence END,
			proposed_by = CASE WHEN excluded.proposed_by <> '' THEN excluded.proposed_by ELSE triage_suggestions.proposed_by END,
			signature = CASE WHEN excluded.signature <> '' THEN excluded.signature ELSE triage_suggestions.signature END,
			root_cause_key = CASE WHEN excluded.root_cause_key <> '' THEN excluded.root_cause_key ELSE triage_suggestions.root_cause_key END
		 WHERE triage_suggestions.last_result_id <> excluded.result_id`),
		model.NewID(model.PrefixSuggestion), in.project, fp, fpType, defectID, in.caseID, in.resultID,
		in.status, boundText(in.message, 2000), boundText(in.trace, s.cfg.SuggestionTraceBound),
		in.resultID, confidence, proposedBy, string(sigJSON), RootCauseKeyOf(sig), nilIfEmpty(in.splitFromDefect),
		in.resultCreatedAt, nowMillis(), nowMillis()); err != nil {
		return err
	}

	// 4. Scopes: open defects with scopes covering this failure suggest a
	// link ONLY (never silent auto-attach; spec 12).
	scoped, err := s.scopedDefectsTx(ctx, tx, in.project)
	if err != nil {
		return err
	}
	for _, sd := range scoped {
		match, err := s.scopeMatchesResult(ctx, tx, sd.scopes, in.project, in.testRunID, in.resultID)
		if err != nil || !match {
			continue
		}
		if _, err := tx.ExecContext(ctx, s.db.Rebind(
			`INSERT INTO triage_suggestions (id, project_id, kind, fingerprint, defect_id, case_id, result_id,
				 category, state, sample_status, sample_message, sample_trace, occurrences, last_result_id,
				 first_seen_at, last_seen_at, updated_at)
			 VALUES (?, ?, 'scope', '', ?, ?, ?, 'product', 'open', ?, ?, ?, 1, ?, ?, ?, ?)
			 ON CONFLICT (project_id, defect_id, case_id) WHERE kind = 'scope' AND state = 'open'
			 DO UPDATE SET occurrences = triage_suggestions.occurrences + 1, last_seen_at = excluded.last_seen_at,
				updated_at = excluded.updated_at, last_result_id = excluded.result_id
			 WHERE triage_suggestions.last_result_id <> excluded.result_id`),
			model.NewID(model.PrefixSuggestion), in.project, sd.defect.ID, in.caseID, in.resultID,
			in.status, boundText(in.message, 2000), boundText(in.trace, s.cfg.SuggestionTraceBound),
			in.resultID, in.resultCreatedAt, nowMillis(), nowMillis()); err != nil {
			return err
		}
	}
	return nil
}

// suggestCandidateTx walks the policy's ORDERED suggest list on a
// primary miss (tier 3, add-detection-policy): the first suggest type
// whose shape a defect claims answers the candidate — proposed_by
// records the type, the type's DECLARED confidence rides the row
// (medium for the message identity, the suggest role's shared word).
// Sync-registered suggest types compute their hash from text; async
// suggest types read the result's STORED fact (their hashes exist only
// as facts, never recomputed — the placement law); the message
// identity keeps its registry read PLUS the legacy column fallback
// (messageTierCandidateTx) so a pre-migration database still answers.
// THE ROLE LAW at resolve time: a suggest entry the registry knows as
// a primary-role (attach-eligible) type is skipped — a corrupt stored
// row must never turn the routing-hint tier into an attach hint.
func (s *Service) suggestCandidateTx(ctx context.Context, tx *sql.Tx, in matchInput, cfg FingerprintConfig, fp, fpType string) (candidate, proposedBy, confidence string, err error) {
	for _, st := range s.suggestTypesFor(cfg) {
		if s.detectors.TypeRole(st) == RolePrimary {
			continue // the role law: primaries are attach tiers, not suggest entries
		}
		var hash string
		if st == FPTypeMessage {
			hash = MessageKey(cfg, in.status, in.message)
		} else if s.detectors.IsSyncType(st) {
			hash = FingerprintOfType(cfg, s.detectors, st, in.stableKey, in.status, in.message, in.trace)
		} else {
			hash = s.storedFactOfTx(ctx, tx, in.resultID, st)
		}
		if hash == "" {
			continue // no fact under the type: nothing to propose
		}
		var d *Defect
		if st == FPTypeMessage {
			d, err = s.messageTierCandidateTx(ctx, tx, in.project, hash, fp, fpType)
		} else {
			d, err = s.aliasDefectByFingerprintTx(ctx, tx, in.project, st, hash)
		}
		if err != nil {
			return "", "", "", err
		}
		if d != nil {
			conf := s.detectors.DeclaredConfidence(st)
			if conf == "" {
				conf = ConfidenceMedium // the suggest role's declared-confidence default
			}
			return d.ID, st, conf, nil
		}
	}
	return "", "", "", nil
}

// suggestTypesFor materializes the policy's ordered suggest list: the
// resolved list when any plane stated one — possibly EMPTY, the
// explicit opt-out (list-replaces: an inner plane's [] is the off
// switch, never a union) — else the default [message] (the historical
// message-only tier, byte-identical behavior).
func (s *Service) suggestTypesFor(cfg FingerprintConfig) []string {
	if cfg.Suggest != nil {
		return cfg.Suggest
	}
	return []string{FPTypeMessage}
}

// storedFactOfTx answers the result's STORED fact hash under one type
// ("" when none) — the async types' only hash source (a hook answered
// it or nothing did; never recomputed from text).
func (s *Service) storedFactOfTx(ctx context.Context, tx *sql.Tx, resultID, fpType string) string {
	var hash string
	if err := tx.QueryRowContext(ctx, s.db.Rebind(
		`SELECT hash FROM result_fingerprints WHERE result_id = ? AND fp_type = ?`), resultID, fpType).Scan(&hash); err != nil {
		return ""
	}
	return hash
}

// resolveAttachTx runs the ATTACH tiers of the matching order (1
// pattern overrides: the ownership rule, the human regex wins; 1b
// fingerprint ALIASES, fix-suggestion-lifecycle: a human-asserted shape
// claim that sits after overrides so an explicit regex still wins, and
// before tier 2 because an alias is the newer human statement while
// tier 2 is an inference from the defect's own stored fingerprint;
// 2 computed fingerprint) and answers the defect a failure stamps to,
// or nil when no full-confidence match exists (the suggestion tiers
// 3/4 are the consumer's job). The ONE resolution engine: matchResultTx
// and the ingest-time stamp (MatchFailureTx) share it, so live ingest
// and the async consumer can never disagree about what attaches. The
// fingerprint config is the CALLER's resolved answer (one fpCfgFor per
// failure/event, threaded through every tier: fix round M-g). ovc is
// the consumer's per-batch override cache; nil loads fresh (every
// non-batch caller).
//
// Hot-path discipline: the halfway forms are rendered ONCE per result
// and every candidate's regexes are already compiled at load: the
// ingest transaction never recompiles or re-normalizes per defect
// (O(overrides) MatchStrings + ONE indexed alias point read, nothing
// more: the cost table's single synchronous addition).
func (s *Service) resolveAttachTx(ctx context.Context, tx *sql.Tx, in matchInput, cfg FingerprintConfig, ovc *overrideBatchCache) (*Defect, error) {
	ovs, err := s.overriddenDefects(ctx, tx, in.project, ovc)
	if err != nil {
		return nil, err
	}
	if len(ovs) > 0 {
		msgHalf, traceHalf := preNormalize(in.message), preNormalize(in.trace)
		for _, od := range ovs {
			if !od.matcher.matches(msgHalf, traceHalf) {
				continue
			}
			// THE FRESH READ (the code review's must-fix 4): the cache
			// shares matchers and ids ONLY — never a live *Defect. A
			// cached struct would carry any in-place mutation
			// (attachTx's counters, a transition's state) across
			// transactions, and a rolled-back tx would leave its change
			// behind. One indexed PK read, on the match only (the read
			// the attach was about to pay anyway), with the active-state
			// check: a defect invalidated mid-batch never attaches.
			d, derr := s.activeDefectByIDTx(ctx, tx, od.defectID)
			if derr != nil {
				return nil, derr
			}
			if d == nil {
				continue // invalidated mid-batch: the next candidate may still serve
			}
			return d, nil
		}
	}
	fpType := s.matchTypeForInput(cfg, in)
	fp := FingerprintOfType(cfg, s.detectors, fpType, in.stableKey, in.status, in.message, in.trace)
	// Tier 1b (fix-suggestion-lifecycle, TYPED by add-fingerprint-types):
	// one indexed point read on the alias PK (project_id, fp_type,
	// fingerprint). A confirm-into, a message-tier merge, a defect merge
	// or — the flip law's core (X7) — any member gain claimed this shape
	// FOR THIS TYPE; the claim is the human's word, it outlives the
	// merged-away source and survives the source's own fingerprint going
	// dormant.
	if d, err := s.aliasDefectByFingerprintTx(ctx, tx, in.project, fpType, fp); err != nil {
		return nil, err
	} else if d != nil {
		return d, nil
	}
	return s.activeDefectByFingerprintTx(ctx, tx, in.project, fpType, fp)
}

// MatchFailureTx implements ingest.DefectMatcher — the ingest-time
// defect stamp (add-defect-view-refactoring DATA BUG B1). It seeds the
// typed fingerprint facts and, for BUILTIN-selected projects, runs the
// attach tiers inside the CALLER'S transaction (the same tx that
// inserted the result) and stamps test_results.defect_id + records the
// defect_occurrences row via attachTx — atomically with the insert, so
// a matching failure is NEVER invisible to the defect (the async
// consumer still re-runs the full order later; every write there is
// idempotent — occurrences keyed (defect_id, result_id), stamps guarded
// on the empty column). No match → nil error, nothing written: the
// consumer mints suggestions for those tiers.
//
// ASYNC PRIMARIES (add-fingerprint-types, the advisor's split-brain
// ruling): a plugin-type-selected project seeds facts ONLY here — the
// attach is the consumer's (one attach, under the plugin type; the
// builtin fallback at ingest time would double-attach and mis-group).
//
// Mute law (pinned): occurrences record regardless of case mutes —
// mutes gate CI verdicts and queue noise, never the defect's history
// (there is no mute check anywhere on the attach path, live or async).
// Closed-defect law (pinned): fixed/verified defects match and a
// FRESH occurrence REOPENS them (attachTx recurrence semantics — a
// live occurrence always postdates the fix; the same law
// confirm-on-fixed-candidate pins); an already-recorded occurrence
// replayed here is a NO-OP (the ingest stamp wrote it atomically —
// attachTx's wrote-gate keeps the replay from re-firing the
// reopen/mute). invalid/dismissed defects never match (not in
// activeDefectStates) — their failures fall to suggestions for a human.
func (s *Service) MatchFailureTx(ctx context.Context, tx *sql.Tx, in ingest.DefectMatchInput) error {
	// THE FACTS (add-detector-interface + the owner's active-set
	// ruling): the ACTIVE sync detectors' typed hashes seed in the
	// result's OWN transaction — part of the insert, like message_key;
	// async types are the consumer's batched pre-pass, NEVER this path
	// (the placement law — the registry answers it).
	cfg0 := s.fpCfgFor(ctx, tx, in.ProjectID)
	if err := s.SeedResultFingerprintsTx(ctx, tx, FactSeedInput{
		ProjectID: in.ProjectID, ResultID: in.ResultID, Status: in.Status,
		Message: in.Message, Trace: in.Trace, StableKey: in.StableKey,
		ActiveSync: s.activeSyncTypes(cfg0),
	}); err != nil {
		return fmt.Errorf("seed typed fingerprints: %w", err)
	}
	// ASYNC PRIMARIES STAMP NOTHING (the advisor's split-brain ruling,
	// mid-flight; add-detector-interface — the registry's placement
	// answer, never a prefix check): a project whose matching type is
	// an ASYNC type must not attach here — the builtin-rule fallback
	// would attach to the builtin claim's defect while the consumer's
	// typed pass attaches under the async type, possibly to a DIFFERENT
	// defect: two attaches, wrong grouping, the stamp's empty-guard
	// keeping the wrong one. With async primaries this is the NORMAL
	// path, not an edge. The stamp seeds facts only; the consumer owns
	// the attach (its latency = consumer lag — better than two
	// attaches).
	// THE FACTS note: cfg (below) re-resolves for the stamp's own tiers —
	// the same fpCfgFor answer, read once more through the same tx
	// snapshot (two indexed point-read sets on the ingest path; the
	// seeding and the stamp must never disagree about the policy).
	cfg := s.fpCfgFor(ctx, tx, in.ProjectID)
	if s.detectors.AsyncSelection(cfg.MatchType) {
		return nil
	}
	seq := ids.NewEventSequencer()
	mi := matchInput{
		project: in.ProjectID, testRunID: in.TestRunID, resultID: in.ResultID, caseID: in.CaseID,
		status: in.Status, message: in.Message, trace: in.Trace, stableKey: in.StableKey,
		resultCreatedAt: in.CreatedAt,
		// asyncTypes=false: the ingest stamp never consults an async
		// detector — builtin-selected projects stamp with the builtin
		// rule here; async-selected projects returned above.
		asyncTypes: false,
	}
	d, err := s.resolveAttachTx(ctx, tx, mi, cfg, nil)
	if err != nil {
		return fmt.Errorf("resolve defect match: %w", err)
	}
	if d == nil {
		return nil
	}
	if _, err := s.attachTx(ctx, tx, seq, d, in.ResultID, in.CaseID, in.ProjectID, in.TestRunID, in.CreatedAt, false, ActorSystem); err != nil {
		return fmt.Errorf("attach occurrence: %w", err)
	}
	return nil
}

// overrideCandidate pairs one override-matched defect id with its
// override regexes precompiled at load time — the ingest hot path
// evaluates compiled patterns only, never compiling inside the match
// loop. NO *Defect rides the candidate (the code review's must-fix 4):
// the consumer's per-batch cache shares these structs across
// transactions, and the attach/transition paths mutate Defect structs
// in place — a cached pointer would smuggle a rolled-back tx's changes
// into the next event. The matching defect is re-read fresh by PK at
// the moment a matcher actually hits.
type overrideCandidate struct {
	defectID string
	matcher  overrideMatcher
}

// overrideMatcher holds a defect's stored override regexes precompiled.
// Semantics preserved from the per-call compile: an empty side is a
// wildcard; both empty never matches (SavePatternOverride rejects that
// pair); a stored pattern that no longer compiles matches nothing — the
// human edit is authoritative but never a poison pill for the pipeline.
// Matches run against halfway forms (preNormalize) the caller renders
// once per failure, not once per defect.
type overrideMatcher struct {
	msgRe, traceRe   *regexp.Regexp // nil = wildcard side, or a pattern that no longer compiles
	hasMsg, hasTrace bool
}

func newOverrideMatcher(d *Defect) overrideMatcher {
	return compileOverridePair(d.OverrideMessage, d.OverrideTrace)
}

// compileOverridePair compiles an arbitrary regex pair under override
// semantics — the one engine SavePatternOverride, the ingest matcher
// and the read-only preview all evaluate with (empty side = wildcard,
// both empty never matches, an uncompilable stored pattern matches
// nothing — the human edit is authoritative but never a poison pill).
func compileOverridePair(messageRe, traceRe string) overrideMatcher {
	m := overrideMatcher{hasMsg: messageRe != "", hasTrace: traceRe != ""}
	if m.hasMsg {
		m.msgRe, _ = regexp.Compile(messageRe)
	}
	if m.hasTrace {
		m.traceRe, _ = regexp.Compile(traceRe)
	}
	return m
}

// matches evaluates the compiled pair against the failure's halfway
// forms (already preNormalize'd by the caller).
func (m overrideMatcher) matches(message, trace string) bool {
	if !m.hasMsg && !m.hasTrace {
		return false
	}
	if m.hasMsg && (m.msgRe == nil || !m.msgRe.MatchString(message)) {
		return false
	}
	if m.hasTrace && (m.traceRe == nil || !m.traceRe.MatchString(trace)) {
		return false
	}
	return true
}

// overriddenDefects answers a project's active override-matched defects
// with their override regexes compiled once at load. ovc non-nil: the
// consumer's per-batch cache serves the project's candidates without a
// reload (the reload-per-failure hot spot, fix-suggestion-lifecycle S1:
// one load per project per BATCH of up to 500 events; a save that lands
// mid-batch is visible from the next batch, and every pattern save's own
// retriage pass heals any miss it caused).
func (s *Service) overriddenDefects(ctx context.Context, tx *sql.Tx, project string, ovc *overrideBatchCache) ([]overrideCandidate, error) {
	if ovc != nil {
		if cands, ok := ovc.snapshot(project); ok {
			return cands, nil
		}
		cands, err := s.overriddenDefectsTx(ctx, tx, project)
		if err != nil {
			return nil, err
		}
		ovc.store(project, cands)
		return cands, nil
	}
	return s.overriddenDefectsTx(ctx, tx, project)
}

// overriddenDefectsTx loads a project's active override-matched defects
// with their override regexes compiled once at load.
func (s *Service) overriddenDefectsTx(ctx context.Context, tx *sql.Tx, project string) ([]overrideCandidate, error) {
	s.overrideLoadCount.Add(1)
	// compile-time constant column/state lists; values parameterized (?)
	// nosemgrep: go-sql-string-concat
	rows, err := tx.QueryContext(ctx, s.db.Rebind(`SELECT `+defectCols+` FROM defects
		 WHERE project_id = ? AND match_source = 'override' AND state IN `+activeDefectStates+`
		 ORDER BY CASE state WHEN 'known' THEN 0 WHEN 'new' THEN 1 WHEN 'fixed' THEN 2 ELSE 3 END, created_at`),
		project)
	if err != nil {
		return nil, fmt.Errorf("load overridden defects: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []overrideCandidate
	for rows.Next() {
		d, err := scanDefect(rows)
		if err != nil {
			return nil, fmt.Errorf("scan overridden defect: %w", err)
		}
		out = append(out, overrideCandidate{defectID: d.ID, matcher: newOverrideMatcher(d)})
	}
	return out, rows.Err()
}

// activeDefectByIDTx is the tier-1 fresh read: one indexed PK probe
// answering the defect only while it stays active (an invalidated
// override never attaches; nil = gone or closed for matching).
func (s *Service) activeDefectByIDTx(ctx context.Context, tx *sql.Tx, id string) (*Defect, error) {
	// compile-time constant column/state lists; values parameterized (?)
	// nosemgrep: go-sql-string-concat
	row := tx.QueryRowContext(ctx, s.db.Rebind(`SELECT `+defectCols+` FROM defects
		 WHERE id = ? AND state IN `+activeDefectStates), id)
	d, err := scanDefect(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("load override defect %s: %w", id, err)
	}
	return d, nil
}

// messageTierCandidateTx finds the message-tier candidate: THE
// REGISTRY POINT READ (add-detector-interface) — one indexed probe on
// the registry PK (project, 'message', key) answering whatever ACTIVE
// defect holds the message claim. The claim is a suggest-role routing
// hint: first live claimant wins, never stolen from a live holder, and
// self-heals off an inactive holder (the design call (b)); the
// detector-migration seeding pass (BackfillFingerprints) writes the
// claims of EXISTING computed defects in the legacy probe's order —
// state rank (known > new > fixed > verified), then age — so from the
// pass's first run the registry answers exactly the defect the legacy
// column probe picked. Fallback while the pass has not run (a
// pre-migration database, or the window before an invalidated holder's
// claim heals): the legacy column probe below keeps answering — dead
// code once the pass has run, retired with the message_key column drop
// (the named later slice).
func (s *Service) messageTierCandidateTx(ctx context.Context, tx *sql.Tx, project, messageKey, fp, fpType string) (*Defect, error) {
	if d, err := s.aliasDefectByFingerprintTx(ctx, tx, project, FPTypeMessage, messageKey); err != nil {
		return nil, err
	} else if d != nil {
		return d, nil
	}
	return s.activeDefectByMessageKeyTx(ctx, tx, project, messageKey, fp, fpType)
}

// activeDefectByMessageKeyTx is the LEGACY column probe the registry
// read falls back to (pre-migration defects): the oldest active
// computed defect whose normalized message identity matches and whose
// TYPED fingerprint differs ((fp_type, fingerprint) pair — an equal
// pair was the full tier, handled before — and an overridden defect
// never appears here: its abandoned shape must stay unclaimed).
// Retires with the message_key column drop (the named later slice).
func (s *Service) activeDefectByMessageKeyTx(ctx context.Context, tx *sql.Tx, project, messageKey, fp, fpType string) (*Defect, error) {
	// compile-time constant column/state lists; values parameterized (?)
	// nosemgrep: go-sql-string-concat
	row := tx.QueryRowContext(ctx, s.db.Rebind(`SELECT `+defectCols+` FROM defects
		 WHERE project_id = ? AND message_key = ? AND NOT (fingerprint = ? AND fp_type = ?) AND match_source = 'computed'
		   AND message_key <> '' AND state IN `+activeDefectStates+`
		 ORDER BY CASE state WHEN 'known' THEN 0 WHEN 'new' THEN 1 WHEN 'fixed' THEN 2 ELSE 3 END, created_at
		 LIMIT 1`), project, messageKey, fp, fpType)
	d, err := scanDefect(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("match defect by message: %w", err)
	}
	return d, nil
}

// signatureOf decodes a stored signature JSON column ("" → nil).
func signatureOf(raw string) *SignatureInfo {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	var sig SignatureInfo
	if err := json.Unmarshal([]byte(raw), &sig); err != nil {
		return nil // defensive: our own writes; never fail a read on it
	}
	return &sig
}
