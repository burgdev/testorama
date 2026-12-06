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
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/burgdev/testorama/internal/ids"
	"github.com/burgdev/testorama/internal/ingest"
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
	if err := emit(ctx, tx, s.db.Rebind, seq, EventDefectUpdated, project, "", actor, map[string]any{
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
	if err := triageRow(ctx, tx, s.db.Rebind, project, d.ID, "", actor, note); err != nil {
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
	Detached  int     `json:"detached"`         // source occurrences moved to the survivor (pinned; none re-enters triage)
	Absorbed  int     `json:"absorbed"`         // open suggestions resolved confirmed
	Reason    string  `json:"reason,omitempty"` // opposite-wildcards | target-patternless | already-covered | pattern-conflict (when not broadened)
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

// effectivePatternTx answers the defect's authoritative pattern pair:
// its top active custom's pair when one routes to it (the human edit
// wins — the tier-0 world's override), else the stored signature's
// generated pair; a signature-less, patternless defect answers the
// empty pair (computed matching keys on the fingerprint, never a
// pattern).
func (s *Service) effectivePatternTx(ctx context.Context, tx *sql.Tx, d *Defect) SignaturePattern {
	var msg, trace string
	err := tx.QueryRowContext(ctx, s.db.Rebind(
		`SELECT message_re, trace_re FROM custom_patterns
		 WHERE project_id = ? AND target_defect_id = ? AND active = 1
		 ORDER BY CASE mode WHEN 'replace' THEN 0 ELSE 1 END, priority DESC, created_at, id
		 LIMIT 1`), d.ProjectID, d.ID).Scan(&msg, &trace)
	if err == nil && (msg != "" || trace != "") {
		return SignaturePattern{Message: msg, Trace: trace}
	}
	if d.Signature != nil {
		return GeneratePatterns(*d.Signature)
	}
	return SignaturePattern{}
}

// pinnedShape is one distinct shape among a merge's pinned
// occurrences: its TYPED fingerprint plus the seed result the registry
// claim re-derives it from (the void's capture, carried over from the
// override world verbatim).
type pinnedShape struct {
	fingerprint string
	fpType      string
	seed        string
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

// mergeVoidApplied is the void step's outcome (the counts + the
// pinned shapes the claims below ride).
type mergeVoidApplied struct {
	detached     int
	pinnedShapes []pinnedShape
}

// voidDefectForMergeTx is the merge's void step (the old
// applyOverrideTx's pin path, carried into the custom world): the
// source's computed shape is abandoned (match_source 'override' — the
// no-resurrection gate), its suggest-role claims release, and every
// match-kind occurrence PINS to the survivor outright (the human said
// "these are one defect"; re-entering matching would only give another
// defect the chance to steal them). Manual/custom evidence links on
// the source survive like every evidence link. Each DISTINCT pinned
// shape is captured with its earliest occurrence as the claim seed.
// No custom row is written for the source: never-match routing is
// pointless when the gate already keeps the shape unclaimed.
func (s *Service) voidDefectForMergeTx(ctx context.Context, tx *sql.Tx, seq *ids.EventSequencer,
	src *Defect, pin *Defect, actor string) (mergeVoidApplied, error) {
	out := mergeVoidApplied{}
	now := nowMillis()
	oldComputed := src.MatchSource != MatchOverride
	// THE GATE: the source's fingerprint stays unclaimed forever after.
	if _, err := tx.ExecContext(ctx, s.db.Rebind(
		`UPDATE defects SET match_source = 'override', updated_at = ? WHERE id = ?`), now, src.ID); err != nil {
		return out, fmt.Errorf("void source gate: %w", err)
	}
	src.MatchSource = MatchOverride
	if err := emit(ctx, tx, s.db.Rebind, seq, EventDefectUpdated, src.ProjectID, "", actor, map[string]any{
		"defectId": src.ID, "change": "pattern-void", "matchSource": MatchOverride,
	}); err != nil {
		return out, err
	}
	if oldComputed {
		if _, err := s.releaseSuggestClaimsTx(ctx, tx, src.ProjectID, src.ID); err != nil {
			return out, err
		}
	}
	cfg := s.fpCfgFor(ctx, tx, src.ProjectID)
	rows, err := tx.QueryContext(ctx, s.db.Rebind(`SELECT o.result_id, o.case_id, o.testrun_id, r.status, r.message, r.trace,
		        COALESCE(r.stable_key,''), r.created_at
		 FROM defect_occurrences o JOIN test_results r ON r.id = o.result_id
		 WHERE o.defect_id = ? AND o.link_kind = 'match' AND r.hidden = 0
		   AND NOT EXISTS (SELECT 1 FROM testruns lh WHERE lh.id = o.testrun_id AND lh.hidden = 1)
		 ORDER BY o.created_at`), src.ID)
	if err != nil {
		return out, fmt.Errorf("load void occurrences: %w", err)
	}
	defer rows.Close()
	type pinned struct{ in matchInput }
	var queue []pinned
	pinnedSeen := map[string]string{}
	pinnedTypes := map[string]string{}
	for rows.Next() {
		var in matchInput
		if err := rows.Scan(&in.resultID, &in.caseID, &in.testRunID, &in.status,
			&in.message, &in.trace, &in.stableKey, &in.resultCreatedAt); err != nil {
			return out, err
		}
		in.project = src.ProjectID
		queue = append(queue, pinned{in: in})
		fpType := s.matchTypeForInput(ctx, tx, cfg, in)
		fp := FingerprintOfType(cfg, s.detectors, fpType, in.stableKey, in.status, in.message, in.trace)
		if fp != "" {
			if _, ok := pinnedSeen[fp]; !ok {
				pinnedSeen[fp] = in.resultID
				pinnedTypes[fp] = fpType
			}
		}
	}
	if err := rows.Err(); err != nil {
		return out, err
	}
	for fp, seed := range pinnedSeen {
		out.pinnedShapes = append(out.pinnedShapes, pinnedShape{fingerprint: fp, fpType: pinnedTypes[fp], seed: seed})
	}
	for _, q := range queue {
		if _, err := tx.ExecContext(ctx, s.db.Rebind(
			`DELETE FROM defect_occurrences WHERE defect_id = ? AND result_id = ? AND link_kind = 'match'`), src.ID, q.in.resultID); err != nil {
			return out, fmt.Errorf("void detach: %w", err)
		}
		out.detached++
		if _, _, err := s.attachMatchTx(ctx, tx, seq, pin, q.in.resultID, q.in.caseID, q.in.project,
			q.in.testRunID, q.in.resultCreatedAt, false, actor, attachPlan{}); err != nil {
			return out, fmt.Errorf("pin voided occurrence to the merge survivor: %w", err)
		}
	}
	if out.detached > 0 {
		if _, err := tx.ExecContext(ctx, s.db.Rebind(`UPDATE defects SET occurrences = (SELECT COUNT(*) FROM defect_occurrences WHERE defect_id = ? AND link_kind = 'match'),
		   last_occurrence_at = (SELECT MAX(created_at) FROM defect_occurrences WHERE defect_id = ? AND link_kind = 'match'),
		   updated_at = ? WHERE id = ?`), src.ID, src.ID, now, src.ID); err != nil {
			return out, fmt.Errorf("recount voided source: %w", err)
		}
	}
	return out, nil
}

// repointCustomsTx is the merge's custom re-point (the target-state
// rule, fix 7): every custom targeting the SOURCE re-points to the
// survivor, and a standalone custom whose pattern-born defect IS the
// source materializes the re-point (its target column fills). The
// survivor's match_source NEVER flips (the r3 spot: the survivor's own
// legitimate fingerprint stays live — this code never touches it).
// THE HAND-WRITTEN PATH ADOPTS (openspec add-plugin-supplied-rules
// R-R10, REVIEW ROUND 1 FIX 4): this is the ONE hand-written writer that
// reaches a plugin row around the verbs — an auto_merged standalone
// whose pattern-born defect is the source would take a target here,
// and the fence's cross-column CHECK (an auto_merged row has a NULL
// target) would refuse the write and fail the WHOLE merge. So the walk
// adopts first, on this same *sql.Tx, through the accept's
// compare-and-set (accepted, created_by = accepted_by = the actor, a
// pattern.accept row naming the path IN the transaction): the fence's
// column is left by a human's hand BEFORE the re-point lands. The first
// UPDATE (the rows already targeting the source) needs no adoption: it
// matches on target_defect_id, which a plugin row never carries.
func (s *Service) repointCustomsTx(ctx context.Context, tx *sql.Tx, actor string, src, survivor *Defect) error {
	now := nowMillis()
	if _, err := tx.ExecContext(ctx, s.db.Rebind(
		`UPDATE custom_patterns SET target_defect_id = ?, updated_at = ? WHERE project_id = ? AND target_defect_id = ?`),
		survivor.ID, now, src.ProjectID, src.ID); err != nil {
		return fmt.Errorf("repoint custom patterns: %w", err)
	}
	// Standalone re-points: the pattern-born defect is found by the
	// pattern hash (the matcher's own probe). Few customs per project;
	// the merge is rare — the walk is cheap and total.
	rows, err := tx.QueryContext(ctx, s.db.Rebind(
		`SELECT id, message_re, trace_re, COALESCE(lifecycle,'authored') FROM custom_patterns WHERE project_id = ? AND active = 1 AND target_defect_id IS NULL`),
		src.ProjectID)
	if err != nil {
		return fmt.Errorf("load standalone customs for re-point: %w", err)
	}
	defer rows.Close()
	type standalone struct {
		id         string
		msg, trace string
		lifecycle  string
	}
	var cands []standalone
	for rows.Next() {
		var c standalone
		if err := rows.Scan(&c.id, &c.msg, &c.trace, &c.lifecycle); err != nil {
			return err
		}
		cands = append(cands, c)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, c := range cands {
		if patternFingerprintOf(c.msg, c.trace) == src.Fingerprint && patternFPType(c.msg, c.trace) == fpTypeOrTop(src.FpType) {
			if c.lifecycle == LifecycleAutoMerged {
				org, err := s.projectOrgTx(ctx, tx, src.ProjectID)
				if err != nil {
					return err
				}
				q := s.pluginRuleQueries(tx)
				if n, err := q.AcceptPluginRule(ctx, actor, actor, &now, src.ProjectID, c.id); err != nil {
					return fmt.Errorf("adopt auto-merged custom %s for the re-point: %w", c.id, err)
				} else if n != 1 {
					return fmt.Errorf("adopt auto-merged custom %s for the re-point: the row is no longer auto_merged", c.id)
				}
				if err := s.auditPluginRuleTx(ctx, tx, org, actor, "pattern.accept", "pattern:"+c.id,
					map[string]any{"lifecycle": LifecycleAutoMerged},
					map[string]any{"lifecycle": LifecycleAccepted, "via": "merge-repoint", "defectId": survivor.ID}); err != nil {
					return err
				}
			}
			if _, err := tx.ExecContext(ctx, s.db.Rebind(
				`UPDATE custom_patterns SET target_defect_id = ?, updated_at = ? WHERE id = ?`),
				survivor.ID, now, c.id); err != nil {
				return fmt.Errorf("repoint standalone custom: %w", err)
			}
		}
	}
	return nil
}

// MergeDefects is the ATOMIC merge (design §1.3 #16, finding 8): in ONE
// transaction, (1) the target's pattern broadens to claim both shapes
// (an override; the suggestions it covers resolve and attach), (2) the
// source voids (the no-resurrection gate: `match_source` flips to
// override, no custom row is written): every occurrence the void
// loads, the visible match-kind ones (a hidden one stays on the voided
// source, a ledgered gap), PINS to the target outright, whatever the
// reason - nothing re-enters matching (voidDefectForMergeTx;
// TestMergePinsEverySourceOccurrence) - the source's suggest-role
// claims release, its fingerprint stays unclaimed, and its shape is
// claimed for the target in the registry, so a later failure of that
// shape attaches to the target, (3) optionally the source invalidates.
// Any failure rolls the whole merge back.
//
// The reason field carries the honest non-broadened outcomes:
// opposite-wildcards (no single pair can cover both shapes),
// target-patternless (the target has no effective pattern - a
// signature-less computed defect - so there is nothing to broaden; the
// union is not representable ON the target), already-covered (the
// target's pair is unchanged) and pattern-conflict (the merged pair is
// another defect's active custom: the broaden skips, the merge holds).
// All still void the source and move its occurrences to the target. An
// INVALID target refuses 409 before any write: nothing can ever
// attach to a voided defect.
func (s *Service) MergeDefects(ctx context.Context, actor, project, sourceID, intoID, note string, invalidate bool) (out *DefectMergeResult, err error) {
	if strings.TrimSpace(intoID) == "" {
		return nil, badReq("into must name the surviving defect")
	}
	if intoID == sourceID {
		return nil, badReq("a defect cannot merge into itself")
	}
	caller := ctx
	tx, save, done, err := s.beginPatternSaveTx(ctx)
	if err != nil {
		return nil, err
	}
	ctx = save // THE BUDGET (fix-triage-followups B1): the budgeted context from here to the commit
	defer func() {
		_ = tx.Rollback()
		err = patternSaveErr(caller, save, err)
		done()
	}()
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

	// A signature-less, patternless computed target's empty pair is NO
	// pattern (its empty pair matches on fingerprint only), not a
	// wildcard custom.
	targetPatternless := tgt.Signature == nil
	merged, reason := mergePatternsFor(s.effectivePatternTx(ctx, tx, tgt), s.effectivePatternTx(ctx, tx, src), targetPatternless)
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
	var broadened customEditApplied
	if reason == "" {
		applied, err := s.upsertDefectCustomTx(ctx, tx, seq, actor, tgt, merged.Message, merged.Trace)
		if err != nil {
			var apiErr *ingest.APIError
			if errors.As(err, &apiErr) && apiErr.Status == 409 {
				// the merged pair collides with another defect's custom
				// (or the target carries several): the broaden skips, the
				// merge itself still holds (the pin + the claims carry
				// the union's routing).
				reason = "pattern-conflict"
			} else {
				return nil, err
			}
		} else {
			absorbed = applied.absorbed
			broadened = applied
		}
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
	applied, err := s.voidDefectForMergeTx(ctx, tx, seq, src, pin, actor)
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

	// (2b2) The customs RE-POINT (add-custom-patterns, the target-state
	// rule): patterns targeting the source follow the survivor; a
	// standalone custom whose pattern-born defect was the source
	// materializes the re-point. The survivor's gate never flips.
	if err := s.repointCustomsTx(ctx, tx, actor, src, tgt); err != nil {
		return nil, err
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
	if err := triageRow(ctx, tx, s.db.Rebind, project, tgt.ID, "", actor, note); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	done()
	ctx = caller // the rows after the commit and the reloads ride the caller's context (B1)
	s.auditReleasedClaims(ctx, actor, tgt.ID, broadened.releasedClaims)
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
