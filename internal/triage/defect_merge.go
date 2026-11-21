package triage

// The defect surface's S0 mutations (openspec add-defect-view-refactoring
// §1.3 #16, #20, design finding 8): the inline title/category edit and
// the ATOMIC two-defect merge. The merge replaces the ordered
// client-side composition (broaden target → void source → optional
// retire - three separate calls where a step-2 failure left the target
// broadened) with one transaction that either lands whole or rolls back
// to untouched defects. Semantics are the shipped client composition's,
// server-authoritative now: the merged pattern pair is computed from
// the two defects' EFFECTIVE patterns (override when set, else the
// signature's generated pair) under override wildcard semantics.

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"strings"

	"github.com/burgdev/testorama/internal/ids"
	"github.com/burgdev/testorama/internal/links"
)

// firstOccurrenceResultTx answers a defect's earliest occurrence's
// result id ("" when the defect carries none): the fingerprint-registry
// seed a defect merge captures before the void deletes the source's
// occurrence rows.
func firstOccurrenceResultTx(ctx context.Context, tx *sql.Tx, rebind func(string) string, defectID string) string {
	var rid string
	if err := tx.QueryRowContext(ctx, rebind(
		`SELECT result_id FROM defect_occurrences WHERE defect_id = ? ORDER BY created_at, result_id LIMIT 1`),
		defectID).Scan(&rid); err != nil {
		return ""
	}
	return rid
}

// neverMatch is the void pattern (an empty negated class): while a
// defect carries it, nothing attaches to the defect and its computed
// fingerprint stays unclaimed (the no-resurrection rule). The merge
// voids the source with it.
const neverMatch = `[^\s\S]`

// UpdateDefect is the inline edit (PATCH): title and/or category. Both
// optional; an absent field keeps its value. The write-plane visibility
// gate is the same every mutation carries (defectTxVis).
func (s *Service) UpdateDefect(ctx context.Context, actor, project, id string, title, category *string, note string) (*Defect, error) {
	if title == nil && category == nil {
		return nil, badReq("nothing to update: provide title and/or category")
	}
	if title != nil && strings.TrimSpace(*title) == "" {
		return nil, badReq("title must not be empty")
	}
	if category != nil && !validCategory(*category) {
		return nil, badReq("invalid category %q (product|test|env|known)", *category)
	}
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	d, err := s.defectTxVis(ctx, tx, project, id)
	if err != nil {
		return nil, err
	}
	now := nowMillis()
	switch {
	case title != nil && category != nil:
		if _, err := tx.ExecContext(ctx, s.db.Rebind(`UPDATE defects SET title = ?, category = ?, updated_at = ? WHERE id = ?`),
			boundText(*title, 300), *category, now, d.ID); err != nil {
			return nil, fmt.Errorf("update defect: %w", err)
		}
		d.Title, d.Category = boundText(*title, 300), *category
	case title != nil:
		if _, err := tx.ExecContext(ctx, s.db.Rebind(`UPDATE defects SET title = ?, updated_at = ? WHERE id = ?`),
			boundText(*title, 300), now, d.ID); err != nil {
			return nil, fmt.Errorf("update defect: %w", err)
		}
		d.Title = boundText(*title, 300)
	default:
		if _, err := tx.ExecContext(ctx, s.db.Rebind(`UPDATE defects SET category = ?, updated_at = ? WHERE id = ?`),
			*category, now, d.ID); err != nil {
			return nil, fmt.Errorf("update defect: %w", err)
		}
		d.Category = *category
	}
	d.UpdatedAt = now
	seq := ids.NewEventSequencer()
	if err := emit(tx, s.db.Rebind, seq, EventDefectUpdated, project, "", actor, map[string]any{
		"defectId": d.ID, "change": "edit",
	}); err != nil {
		return nil, err
	}
	if note == "" {
		note = "edited"
		if title != nil {
			note += " title"
		}
		if category != nil {
			note += " category → " + *category
		}
		note = strings.TrimSpace(strings.TrimPrefix(note, "edited "))
	}
	if err := triageRow(tx, s.db.Rebind, project, d.ID, "", actor, note); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	s.auditf(ctx, actor, "defect.update", "defect:"+d.ID, nil,
		map[string]any{"title": d.Title, "category": d.Category})
	return d, nil
}

// DefectMergeResult reports what one merge did (the strip's counts and
// the toast's honest state, server-computed).
type DefectMergeResult struct {
	Defect    *Defect `json:"defect"`           // the surviving TARGET
	Source    *Defect `json:"source"`           // the voided source
	Broadened bool    `json:"broadened"`        // target pattern changed
	Detached  int     `json:"detached"`         // source occurrences re-entered triage
	Absorbed  int     `json:"absorbed"`         // open suggestions resolved confirmed
	Reason    string  `json:"reason,omitempty"` // opposite-wildcards | target-patternless | already-covered (when not broadened)
}

// altSide merges two regex SIDES under override semantics, where an
// empty side is a WILDCARD (matches anything), not a gap: either side
// empty keeps the merged side empty (the union with a wildcard is a
// wildcard - narrowing it would detach the target's own occurrences);
// identical sides stay as-is; otherwise a non-capturing alternation
// with a shared leading (?i). Server port of the client merge engine
// (signature.ts altSide) - the client's becomes a preview mirror.
func altSide(a, b string) string {
	if a == "" || b == "" {
		return ""
	}
	if a == b {
		return a
	}
	const ci = "(?i)"
	ai, bi := strings.TrimPrefix(a, ci), strings.TrimPrefix(b, ci)
	if a != ai && b != bi { // both carried the fold flag
		return ci + "(?:" + ai + "|" + bi + ")"
	}
	return "(?:" + a + "|" + b + ")"
}

// effectivePatternOf answers the defect's authoritative pattern pair:
// the override when set (the human edit wins), else the stored
// signature's generated pair; a signature-less defect answers the empty
// pair (computed matching keys on the fingerprint, never a pattern).
func effectivePatternOf(d *Defect) SignaturePattern {
	if d.MatchSource == MatchOverride {
		return SignaturePattern{Message: d.OverrideMessage, Trace: d.OverrideTrace}
	}
	if d.Signature != nil {
		return GeneratePatterns(*d.Signature)
	}
	return SignaturePattern{}
}

// mergePatternsFor computes the broadened pair for the target, or nil
// with a reason when no single honest pair represents the union:
// opposite-wildcards (the union would be match-everything),
// target-patternless (the target's empty pair is NO pattern - a
// signature-less computed defect matches on its fingerprint only - so
// the source's pattern is covered by nothing, and the target never
// broadens), or already-covered (the target's pair is unchanged).
// targetPatternless distinguishes a genuinely empty pair from a
// wildcard override: an override of ""/"" IS match-everything (the
// union is honestly already-covered); a signature-less computed
// defect's empty pair claims nothing at all.
func mergePatternsFor(target, source SignaturePattern, targetPatternless bool) (SignaturePattern, string) {
	message, trace := altSide(target.Message, source.Message), altSide(target.Trace, source.Trace)
	if message == "" && trace == "" {
		// The union would be match-everything; honest ONLY when the
		// target already claims everything.
		if target.Message == "" && target.Trace == "" {
			if targetPatternless && (source.Message != "" || source.Trace != "") {
				return SignaturePattern{}, "target-patternless"
			}
			return SignaturePattern{}, "already-covered"
		}
		return SignaturePattern{}, "opposite-wildcards"
	}
	if message == target.Message && trace == target.Trace {
		return SignaturePattern{}, "already-covered"
	}
	return SignaturePattern{Message: message, Trace: trace}, ""
}

// MergeDefects is the ATOMIC merge (design §1.3 #16, finding 8): in ONE
// transaction, (1) the target's pattern broadens to claim both shapes
// (an override; occurrences re-match, absorbable suggestions resolve),
// (2) the source's pattern voids (never-match override - its
// occurrences re-enter the matching order and attach to the target's
// fresh pattern, its fingerprint stays unclaimed), (3) optionally the
// source invalidates. Any failure rolls the whole merge back.
//
// The reason field carries the honest non-broadened outcomes the client
// composition already surfaced: opposite-wildcards (no single pair can
// cover both shapes - the source's occurrences re-enter triage instead
// of re-linking), target-patternless (the target has no effective
// pattern - a signature-less computed defect - so there is nothing to
// broaden; the union is not representable ON the target) and
// already-covered (the target's pair is unchanged). All still void the
// source and detach its occurrences. An INVALID target refuses 409
// before any write: nothing can ever attach to a voided defect.
func (s *Service) MergeDefects(ctx context.Context, actor, project, sourceID, intoID, note string, invalidate bool) (*DefectMergeResult, error) {
	if strings.TrimSpace(intoID) == "" {
		return nil, badReq("into must name the surviving defect")
	}
	if intoID == sourceID {
		return nil, badReq("a defect cannot merge into itself")
	}
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	seq := ids.NewEventSequencer()
	src, err := s.defectTxVis(ctx, tx, project, sourceID)
	if err != nil {
		return nil, err // unknown/foreign/invisible source: the honest 404
	}
	tgt, err := s.defectTxVis(ctx, tx, project, intoID)
	if err != nil {
		return nil, err // ownership first: a foreign into 404s before any write
	}
	// An invalid target is a dead end: activeDefectStates excludes it,
	// so nothing can ever attach to it again - the merge would void the
	// source while the "broadened" target claims nothing (its
	// occurrences stranded in triage forever). Refuse loudly; the
	// target must be re-opened before it can absorb anything.
	if tgt.State == StateInvalid {
		return nil, conflict("merge target %s is invalid (voided): nothing can attach to it — re-open the target before merging", intoID)
	}

	// A signature-less computed target's empty pair is NO pattern (its
	// empty pair matches on fingerprint only), not a wildcard override.
	targetPatternless := tgt.MatchSource != MatchOverride && tgt.Signature == nil
	merged, reason := mergePatternsFor(effectivePatternOf(tgt), effectivePatternOf(src), targetPatternless)
	if _, err := regexp.Compile(merged.Message); err != nil {
		return nil, badReq("merged message regex does not compile: %v", err)
	}
	if _, err := regexp.Compile(merged.Trace); err != nil {
		return nil, badReq("merged trace regex does not compile: %v", err)
	}

	// (1) Broaden the target (skip when the union is not representable
	// or already covered - reason rides the result). The broaden's
	// absorb now ATTACHES (the absorb-attach fix): the suggestions a
	// merged pattern covers resolve confirmed with their results on the
	// target — the merge the queue entry promised.
	absorbed := 0
	if reason == "" {
		applied, err := s.applyOverrideTx(ctx, tx, seq, tgt, merged.Message, merged.Trace, actor, nil)
		if err != nil {
			return nil, err
		}
		absorbed = applied.absorbed
	}

	// (2) Void the source: every occurrence detaches (the never-match
	// pattern claims nothing) and PINS to the target (the S1 fix,
	// generalizing MUST-2 to every reason: the human said "these are one
	// defect", so re-entering matching is the bug). The reported merge
	// stray came from exactly that re-entry: occurrences a human
	// ASSERTED into the source (confirm-into, the message-tier merge)
	// were never covered by either defect's effective pattern, so the
	// union could not cover them either and tier 3/4 minted fresh
	// suggestions. The pin ends the class: nothing detaches into
	// matching, nothing strays. The source's fingerprint stays unclaimed
	// as a DEFECT key (no resurrection); the registry claim below is
	// what routes its future failures to the survivor.
	pin := tgt
	// The registry seed: the source's earliest occurrence, captured
	// BEFORE the void deletes its occurrence rows (the alias recompute
	// re-derives the shape from this result under the current formula).
	mergeSeed := firstOccurrenceResultTx(ctx, tx, s.db.Rebind, src.ID)
	applied, err := s.applyOverrideTx(ctx, tx, seq, src, neverMatch, "", actor, pin)
	if err != nil {
		return nil, err
	}
	detached := applied.detached

	// (2b) The registry moves (S5): every claim the source owns rides
	// the survivor, the source's OWN fingerprint becomes a claim on the
	// target (source='defect-merge'), and — the code review's must-fix
	// 3 — EVERY DISTINCT PINNED SHAPE is claimed too, each seeded with
	// its own earliest pinned occurrence: a non-broadened merge
	// (opposite-wildcards, target-patternless) pins occurrences no
	// regex will ever cover, and without their claims the source's
	// other shapes mint strays on their next failure (the spec's
	// Merge-then-rerun breaks).
	if err := s.moveAliasClaimsTx(ctx, tx, project, src.ID, tgt.ID); err != nil {
		return nil, err
	}
	// The typed claims: the source's OWN stored (type, hash) pair rides
	// first (fp_type — a merge never rewrites identity, the survivor
	// inherits the routing), then the EVERY-TYPE enrichment (X7): the
	// merge seed's and every pinned shape's stored facts are claimed for
	// the survivor in all their types — a match_type flip after the merge
	// keeps routing every merged shape to the survivor, no backfill owed.
	if err := s.claimFingerprintTx(ctx, tx, project, src.FpType, src.Fingerprint, tgt.ID, ClaimDefectMerge, actor, mergeSeed); err != nil {
		return nil, err
	}
	if mergeSeed != "" {
		if err := s.claimResultTypesTx(ctx, tx, project, mergeSeed, tgt.ID, ClaimDefectMerge, actor, true); err != nil {
			return nil, err
		}
	}
	for _, ps := range applied.pinnedShapes {
		if ps.fingerprint == src.Fingerprint && ps.fpType == src.FpType {
			continue // already claimed (the source's own shape, above)
		}
		if err := s.claimFingerprintTx(ctx, tx, project, ps.fpType, ps.fingerprint, tgt.ID, ClaimDefectMerge, actor, ps.seed); err != nil {
			return nil, err
		}
		if ps.seed != "" {
			if err := s.claimResultTypesTx(ctx, tx, project, ps.seed, tgt.ID, ClaimDefectMerge, actor, true); err != nil {
				return nil, err
			}
		}
	}

	// (2c) The typed links MOVE (add-defect-typed-links task 5): every
	// external link the source carries re-owns to the survivor,
	// URL-deduped (a URL the survivor already carries keeps the
	// survivor's row — its state survives; the source's twin dies).
	// Same transaction, same all-or-nothing law.
	if _, err := links.MoveOwnerLinksTx(ctx, tx, s.db.Rebind, links.OwnerDefect, src.ID, tgt.ID); err != nil {
		return nil, err
	}

	// (3) Optional retire: the machine allows →invalid from any state;
	// it also lifts the source's defect-driven mutes (a voided defect
	// suppresses nothing).
	if invalidate && src.State != StateInvalid {
		if err := s.transitionTx(ctx, tx, seq, src, StateInvalid, actor,
			firstNonEmpty(note, "merged into "+tgt.ID), false); err != nil {
			return nil, err
		}
	}

	if note == "" {
		note = fmt.Sprintf("merged into %s (%d occurrence(s) detached, %d suggestion(s) absorbed)", tgt.ID, detached, absorbed)
	}
	if err := triageRow(tx, s.db.Rebind, project, tgt.ID, "", actor, note); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	s.auditf(ctx, actor, "defect.merge", "defect:"+tgt.ID, src.ID, map[string]any{
		"source": src.ID, "broadened": reason == "", "detached": detached,
		"absorbed": absorbed, "invalidated": invalidate, "reason": reason})

	tgtOut, err := s.defectById(ctx, project, tgt.ID)
	if err != nil {
		return nil, err
	}
	srcOut, err := s.defectById(ctx, project, src.ID)
	if err != nil {
		return nil, err
	}
	return &DefectMergeResult{Defect: tgtOut, Source: srcOut,
		Broadened: reason == "", Detached: detached, Absorbed: absorbed, Reason: reason}, nil
}
