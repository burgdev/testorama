package triage

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/burgdev/testorama/internal/ids"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
)

// The shared match-on-ingest pipeline (openspec add-triage-signature-ux,
// extending spec 12's matching order). The consumer runs it for every
// failed/broken result; a pattern narrowing's detach path re-runs it.
// Order (the ownership rule):
//
//  0. Tier-0 CUSTOM PATTERNS first (add-custom-patterns, the owner's
//     priority law: "If any custom patter matches on incoming thes
//     this is used and has higher prio than the signature(s) ref.")
//     — the winning custom (priority, then created_at) routes the
//     failure: replace attaches to its target (computed suppressed),
//     supplement adds a custom-kind link beside the computed match,
//     auto_merge=off gates the routing into a suggestion on the target
//     (custom_matcher.go carries the full decision table).
//  1. Pattern overrides — a stored human regex pair REPLACES the
//     computed fingerprint; on any overlap the override wins (the human
//     edit is authoritative). Match is full-confidence attach.
//     (SUBSUMED into tier-0 by the custom-patterns migration: every
//     override defect became a tier-0 custom and the columns retired.)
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

// matchSource values (migration 00026; 'fallback' rides 00058).
const (
	MatchComputed = "computed"
	MatchOverride = "override"
	// MatchFallback (add-async-detector-substrate): a defect MINTED by
	// the declared-builtin-fallback tier — a deterministic cause's
	// immediate resolution, or a park's expiry resolution under an
	// availability cause — is BORN 'fallback'. Read-side: fallback-born
	// defects are computed-shaped for every identity rule (the two
	// identity predicates below match IN ('computed','fallback');
	// composerPatterns' generated path; the suggest-role claims hold);
	// only 'override' abandons the computed shape, and attaching to an
	// existing defect never rewrites its match_source.
	MatchFallback = "fallback"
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
	// forceFallback (add-async-detector-substrate): the sweep's expiry
	// resolution drives the declared builtin fallback OUTRIGHT — the
	// deterministic path's shape by construction (the park's budget/
	// age answer under an availability cause). Never set on the live
	// paths.
	forceFallback bool
}

// matchTypeForInput resolves the CONCRETE fingerprint type one failure
// matches under: the project's selector (fpolicy.go — match_type /
// primary, or the legacy case_scoped/signature_anchor spelling), with
// async selections gated on the classifier (add-async-detector-
// substrate: the ONE place that resolves an async selection answers
// (cause, deterministic) — park.go's classification table) and, for a
// transient cause, the GEN-AWARE STORED FACT: fact present ⇒ the async
// type itself; fact absent ⇒ the DECLARED builtin fallback when the
// policy names one (add-detection-policy: cfg.Fallback — the parked
// result's queue row carries the fallback identity), else the builtin
// rule (the legacy derivation), logged rate-limited — builtin matching
// never breaks while an async producer is unavailable. A DETERMINISTIC
// cause (breaker, unregistered, gated-off, kill-switch, unknown — the
// enabled-list miss and the SPACE MOVE its canonical instance) resolves
// the fallback IMMEDIATELY: a cause that cannot heal never earns a
// park.
func (s *Service) matchTypeForInput(ctx context.Context, tx *sql.Tx, cfg FingerprintConfig, in matchInput) string {
	sel := cfg.MatchType
	if s.detectors.AsyncSelection(sel) {
		scope, err := projectScopeTx(ctx, tx, s.db.Rebind, in.project)
		if err != nil {
			scope = projectScope{}
		}
		cl := s.classifyAsyncSelection(ctx, tx, scope.org, cfg, in, sel)
		if cl.classified() {
			if !cl.deterministic && s.asyncStoredFactTx(ctx, tx, in.project, in.resultID, sel) != "" {
				return sel // the fact arrived: the async type's hash is the stored fact
			}
			if !cl.deterministic && s.cfg.AsyncParkMaxMs > 0 {
				// still transient with the park window on: the ladder parked
				// this result — the mint tier answers the fallback identity so
				// the queue keeps showing the shape while parked
				s.hookFallbackWarn(sel, "the async primary is transiently unavailable ("+parkCauseText(cl.cause)+"): the result parks (suggestions under the fallback identity)")
			} else {
				s.hookFallbackWarn(sel, "the async primary is unavailable ("+parkCauseText(cl.cause)+"): matching falls back to the builtin rule")
			}
			return fallbackTypeFor(cfg, in.status)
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
	// Tiers 0-2 (custom patterns, pattern overrides, fingerprint
	// aliases, computed fingerprint): a full-confidence match attaches.
	// resolveMatchTx is the ONE resolution engine: the ingest stamp
	// (MatchFailureTx) shares it, so live ingest and this consumer can
	// never disagree. ovc is the consumer's per-batch cache (nil on
	// every other caller: one load per failure there, the only honest
	// scope). The tier-0 extras ride the outcome: a supplement's
	// custom-kind link is already written, and an auto_merge=off
	// custom's target becomes the mint tier's candidate (the confirm
	// gate — tier-0 outranks the ladder's suggest list).
	ro, err := s.resolveMatchTx(ctx, tx, in, cfg, ovc)
	if err != nil {
		return err
	}
	if ro.attach != nil {
		// THE MATCH-LINK GATE (review fix 1): attachMatchTx consults the
		// result's current holder — a foreign holder on this live path
		// KEEPS its primary (the tier-0 routing lands as a custom-kind
		// evidence link instead); attachTx's blind insert would hit
		// uq_occurrences_match and poison the consumer's retry loop.
		plan := attachPlan{}
		if ro.attachPattern != nil {
			plan.patternID = ro.attachPattern.id
		}
		if _, _, err := s.attachMatchTx(ctx, tx, seq, ro.attach, in.resultID, in.caseID, in.project, in.testRunID, in.resultCreatedAt, false, ActorSystem, plan); err != nil {
			return err
		}
		if ro.suggest != nil && ro.suggest.ID != ro.attach.ID {
			// SUPPLEMENT + auto_merge OFF (review fix 3): the computed
			// attach landing must not swallow the target's confirm gate —
			// the suggestion on the target mints EVEN with the attach
			// (both are the off-cell's answer), and confirming it later
			// writes a custom-kind link, never a match steal. NEVER when
			// the attach already landed on the target itself (the re-review's
			// spot 1b: a suggestion for a result already matched to B is
			// noise — B has the occurrence, the gate has nothing to ask).
			return s.mintFingerprintSuggestionTx(ctx, tx, in, cfg, ro.suggest.ID, "custom", ConfidenceMedium)
		}
		return nil
	}

	if ro.suggest != nil {
		// replace + auto_merge off (the ladder suppressed): the target
		// is the mint's candidate outright — tier-0 outranks the suggest
		// list's routing hints.
		return s.mintFingerprintSuggestionTx(ctx, tx, in, cfg, ro.suggest.ID, "custom", ConfidenceMedium)
	}

	fpType := s.matchTypeForInput(ctx, tx, cfg, in)
	fp := FingerprintOfType(cfg, s.detectors, fpType, in.stableKey, in.status, in.message, in.trace)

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
	if err := s.mintFingerprintSuggestionTx(ctx, tx, in, cfg, candidate, proposedBy, confidence); err != nil {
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

// mintFingerprintSuggestionTx is the ONE fingerprint-suggestion upsert
// (matchResultTx's miss tier and tier-0's confirm gate share it —
// review fix 3 split it out so the supplement+off cell mints the
// target's suggestion even when the computed attach lands).
func (s *Service) mintFingerprintSuggestionTx(ctx context.Context, tx *sql.Tx, in matchInput, cfg FingerprintConfig, candidate, proposedBy, confidence string) error {
	fpType := s.matchTypeForInput(ctx, tx, cfg, in)
	fp := FingerprintOfType(cfg, s.detectors, fpType, in.stableKey, in.status, in.message, in.trace)
	sig := SignatureParts(cfg, in.status, in.message, in.trace)
	sigJSON, err := json.Marshal(sig)
	if err != nil {
		return fmt.Errorf("marshal signature: %w", err)
	}
	var defectID any // nil for plain misses; FK allows NULL, never ''
	if candidate != "" {
		defectID = candidate
	}
	// 4-tier-1: the LIVE upsert (fix-suggestion-lifecycle). The conflict
	// target is uq_suggestions_live_fp — TYPED (add-fingerprint-types):
	// (project, fp_type, fingerprint) over open OR dismissed rows. A
	// dismissed row BUMPS silently (occurrences++, dismissed_seen++,
	// last_seen) instead of re-minting, and the resurface rule rides the
	// same statement so the hot path needs no extra query: a dismissed
	// row whose dismissed_until has passed flips back open on the failure
	// that woke it. The last_result_id guard keeps replay idempotent; the
	// defect_id/confidence/signature upgrades keep the suggest-tier
	// promotion exactly as before. The type rides the key: the same
	// shape under another type is another triage question, never a bump
	// of a row a human dismissed under the old type.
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
			hash = s.asyncStoredFactTx(ctx, tx, in.project, in.resultID, st)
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

// storedFactOfTx answers the result's STORED fact hash under one
// type and FULL identity ("" when none) — the async types' only hash
// source (a hook answered it or nothing did; never recomputed from
// text). The identity columns (add-async-detector-substrate): builtin
// probes pass the (”,”) constants — gen-0 — and an async type's
// probe carries its producer id + current generation, so a slug
// reuse or a generation bump never reads another identity's row.
func (s *Service) storedFactOfTx(ctx context.Context, tx *sql.Tx, resultID, fpType, detectorID, fpGen string) string {
	var hash string
	if err := tx.QueryRowContext(ctx, s.db.Rebind(
		`SELECT hash FROM result_fingerprints WHERE result_id = ? AND fp_type = ? AND detector_id = ? AND fp_gen = ?`),
		resultID, fpType, detectorID, fpGen).Scan(&hash); err != nil {
		return ""
	}
	return hash
}

// asyncStoredFactTx is the gen-aware read for one async type: the
// type's FULL identity resolves for the result's chain (a registered
// detector's or an attached hook's marker generation, or a JS detectors
// ROW's id with its composite tag — jsdetector.go), and the row answers
// under that identity — "" when the type has no producer or the fact is
// absent (the park branch's trigger). The read runs through the caller's
// transaction, the same snapshot the park row and the store share.
func (s *Service) asyncStoredFactTx(ctx context.Context, tx *sql.Tx, project, resultID, fpType string) string {
	id, ok := s.asyncIdentityFor(ctx, tx, s.db.Rebind, project, fpType)
	if !ok {
		return ""
	}
	return s.storedFactOfTx(ctx, tx, resultID, fpType, id.producer, id.gen)
}

// resolveAttachTx answers the defect a failure stamps to, or nil when
// no full-confidence match exists (the suggestion tiers 3/4 are the
// consumer's job) — the ATTACH-ONLY projection of resolveMatchTx (the
// ONE resolution engine: the tier-0 custom pass, the supplement custom
// link and the confirm-gate candidate all ride the full outcome; the
// retriage/backfill replay paths only ever need the attach answer).
// The fingerprint config is the CALLER's resolved answer (one fpCfgFor
// per failure/event, threaded through every tier: fix round M-g). ovc
// is the consumer's per-batch override cache; nil loads fresh (every
// non-batch caller).
func (s *Service) resolveAttachTx(ctx context.Context, tx *sql.Tx, in matchInput, cfg FingerprintConfig, ovc *overrideBatchCache) (*Defect, error) {
	ro, err := s.resolveMatchTx(ctx, tx, in, cfg, ovc)
	if err != nil {
		return nil, err
	}
	return ro.attach, nil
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
	ro, err := s.resolveMatchTx(ctx, tx, mi, cfg, nil)
	if err != nil {
		return fmt.Errorf("resolve defect match: %w", err)
	}
	if ro.attach == nil {
		// A supplement winner's custom link was already written inside
		// the resolution; an auto_merge=off custom's confirm-gate
		// suggestion is the consumer's to mint (this path never mints).
		return nil
	}
	// THE MATCH-LINK GATE (review fix 1): the stamp consults the current
	// holder — a foreign holder keeps its primary and the tier-0 routing
	// lands as a custom-kind evidence link; the bare insert's UNIQUE
	// failure would break the result's OWN insert transaction.
	plan := attachPlan{}
	if ro.attachPattern != nil {
		plan.patternID = ro.attachPattern.id
	}
	if _, _, err := s.attachMatchTx(ctx, tx, seq, ro.attach, in.ResultID, in.CaseID, in.ProjectID, in.TestRunID, in.CreatedAt, false, ActorSystem, plan); err != nil {
		return fmt.Errorf("attach occurrence: %w", err)
	}
	return nil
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
		if errors.Is(err, sql.ErrNoRows) {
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
// never appears here: its abandoned shape must stay unclaimed). A
// FALLBACK-born defect participates (add-async-detector-substrate):
// the identity predicate matches computed and fallback alike — only
// 'override' abandons the computed shape. Retires with the
// message_key column drop (the named later slice).
func (s *Service) activeDefectByMessageKeyTx(ctx context.Context, tx *sql.Tx, project, messageKey, fp, fpType string) (*Defect, error) {
	// compile-time constant column/state lists; values parameterized (?)
	// nosemgrep: go-sql-string-concat
	row := tx.QueryRowContext(ctx, s.db.Rebind(`SELECT `+defectCols+` FROM defects
		 WHERE project_id = ? AND message_key = ? AND NOT (fingerprint = ? AND fp_type = ?) AND match_source IN ('computed', 'fallback')
		   AND message_key <> '' AND state IN `+activeDefectStates+`
		 ORDER BY CASE state WHEN 'known' THEN 0 WHEN 'new' THEN 1 WHEN 'fixed' THEN 2 ELSE 3 END, created_at
		 LIMIT 1`), project, messageKey, fp, fpType)
	d, err := scanDefect(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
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
