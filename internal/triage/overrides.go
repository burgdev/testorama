package triage

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"

	"github.com/burgdev/testorama/internal/ids"
)

// The ownership rule (openspec add-triage-signature-ux): a per-defect
// pattern override REPLACES the computed fingerprint - never supplements
// it. Matching order is overrides first, fingerprints after; on overlap
// the override wins (the human edit is authoritative). While a defect is
// overridden its computed fingerprint is UNCLAIMED: failures of the
// abandoned shape produce fresh suggestions, never a re-attach (no
// resurrection). Saving an override re-matches the defect's occurrences:
// a narrowed pattern detaches non-matching ones (split), a broadened one
// absorbs future would-be suggestions; both directions are audited.

// PatternOverrideResult reports what a save did.
type PatternOverrideResult struct {
	Defect   *Defect `json:"defect"`
	Detached int     `json:"detached"` // occurrences split off (re-entered triage)
	Absorbed int     `json:"absorbed"` // open suggestions the broadened pattern resolved confirmed (would-be merges that already happened)
	Attached int     `json:"attached"` // occurrences WRITTEN by the absorb (the fix for the "I don't see current runs" bug: absorb attaches, like confirm-merge)
	// RetriageStarted says the async re-triage pass over the project's
	// failures was kicked (fix-defect-runs-parity): the pattern editor
	// surfaces its progress; re-running it later is the same save verb.
	RetriageStarted bool `json:"retriageStarted"`
}

// SavePatternOverride stores a human pattern override for one defect and
// re-matches its occurrences inside one transaction:
//
//   - the defect stops fingerprint-matching (match_source 'override');
//     its old fingerprint becomes unclaimed - no resurrection;
//   - occurrences the new pattern no longer matches are detached and
//     re-enter the matching order (they may attach elsewhere, tier-2
//     suggest, or open a fresh fingerprint suggestion);
//   - open message-tier suggestions pointing at this defect whose sample
//     the pattern now absorbs resolve as confirmed (merge without
//     duplicate queue entries).
//
// An empty regex side is a wildcard; BOTH empty is rejected (an override
// must narrow or broaden something). Invalid regexes are a bad request.
func (s *Service) SavePatternOverride(ctx context.Context, actor, project, defectID, messageRe, traceRe, note string) (*PatternOverrideResult, error) {
	if messageRe == "" && traceRe == "" {
		return nil, badReq("a pattern override needs at least one non-empty regex (message or trace)")
	}
	for name, pat := range map[string]string{"message": messageRe, "trace": traceRe} {
		if pat == "" {
			continue
		}
		if _, err := regexp.Compile(pat); err != nil {
			return nil, badReq("override %s regex does not compile: %v", name, err)
		}
	}
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	seq := ids.NewEventSequencer()
	d, err := s.defectTxVis(ctx, tx, project, defectID)
	if err != nil {
		return nil, err
	}
	detached, absorbed, attached, err := s.applyOverrideTx(ctx, tx, seq, d, messageRe, traceRe, actor, nil)
	if err != nil {
		return nil, err
	}
	if note == "" {
		note = fmt.Sprintf("pattern override saved (%d occurrence(s) split off, %d suggestion(s) absorbed, %d occurrence(s) attached)",
			detached, absorbed, attached)
	}
	if err := triageRow(tx, s.db.Rebind, project, d.ID, "", actor, note); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	s.auditf(ctx, actor, "defect.pattern_override", "defect:"+d.ID,
		map[string]any{"matchSource": d.MatchSource}, map[string]any{
			"matchSource": MatchOverride, "message": messageRe, "trace": traceRe,
			"detached": detached, "absorbed": absorbed, "attached": attached})
	reloaded, err := s.defectById(ctx, project, d.ID)
	if err != nil {
		return nil, err
	}
	// The re-triage pass (the owner's ask #3): replay the project's
	// failures through the updated matcher — unattached matches attach,
	// foreign occurrences the override now claims first MOVE, the rest
	// no-op through the wrote-gates. Async with progress; the editor
	// polls the defect detail.
	started, serr := s.StartReTriage(ctx, actor, project, d.ID, "save")
	return &PatternOverrideResult{Defect: reloaded, Detached: detached, Absorbed: absorbed,
		Attached: attached, RetriageStarted: serr == nil && started.State == ReTriageRunning}, nil
}

// applyOverrideTx writes one pattern override and re-matches the
// defect's world INSIDE the caller's transaction (SavePatternOverride's
// extracted core; the atomic merge (defects.go MergeDefects) runs it
// twice in ONE tx). Caller has loaded d (defectTxVis) and validated the
// regexes. A non-nil pin redirects every DETACHED occurrence to that
// defect outright instead of re-entering matching (the merge's
// already-covered case, fix round MUST-2: with recompute-collapsed
// twins the ordered-first defect would otherwise claim the source's
// occurrences by shared fingerprint — not the human-picked survivor).
// Returns detached (occurrences split off), absorbed (open suggestions
// the broadened pattern resolved) and attached (occurrence rows the
// absorb WROTE — the absorb-attach fix: resolving a suggestion
// confirmed must also attach its result and link its case, exactly
// like ConfirmSuggestion's one-click merge; a suggestion whose result
// retention already pruned resolves without an attachment, never a
// poison pill for the save).
func (s *Service) applyOverrideTx(ctx context.Context, tx *sql.Tx, seq *ids.EventSequencer,
	d *Defect, messageRe, traceRe, actor string, pin *Defect) (detached, absorbed, attached int, err error) {
	now := nowMillis()
	if _, err := tx.ExecContext(ctx, s.db.Rebind(`UPDATE defects SET match_source = 'override', override_message = ?, override_trace = ?,
		 overridden_by = ?, overridden_at = ?, updated_at = ? WHERE id = ?`),
		messageRe, traceRe, actor, now, now, d.ID); err != nil {
		return 0, 0, 0, fmt.Errorf("save pattern override: %w", err)
	}
	// The in-memory copy carries the fresh override for the re-match below.
	d.MatchSource, d.OverrideMessage, d.OverrideTrace = MatchOverride, messageRe, traceRe
	if err := emit(tx, s.db.Rebind, seq, EventDefectUpdated, d.ProjectID, "", actor, map[string]any{
		"defectId": d.ID, "change": "pattern-override", "matchSource": MatchOverride,
	}); err != nil {
		return 0, 0, 0, err
	}

	// Re-match: detach occurrences the narrowed pattern no longer claims,
	// then run each through the full matching order (overrides first -
	// this defect's new pattern already proved non-matching for them).
	// The pair compiles once for the whole pass; each occurrence's
	// halfway forms render once (they are all distinct text).
	matcher := newOverrideMatcher(d)
	rows, err := tx.QueryContext(ctx, s.db.Rebind(`SELECT o.result_id, o.case_id, o.testrun_id, r.status, r.message, r.trace,
		        COALESCE(r.stable_key,''), r.created_at
		 FROM defect_occurrences o JOIN test_results r ON r.id = o.result_id
		 WHERE o.defect_id = ? AND r.hidden = 0
		   AND NOT EXISTS (SELECT 1 FROM testruns lh WHERE lh.id = o.testrun_id AND lh.hidden = 1)
		 ORDER BY o.created_at`), d.ID)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("load occurrences for re-match: %w", err)
	}
	type rematch struct{ in matchInput }
	var queue []rematch
	for rows.Next() {
		var in matchInput
		if err := rows.Scan(&in.resultID, &in.caseID, &in.testRunID, &in.status,
			&in.message, &in.trace, &in.stableKey, &in.resultCreatedAt); err != nil {
			rows.Close()
			return 0, 0, 0, err
		}
		in.project = d.ProjectID
		if matcher.matches(preNormalize(in.message), preNormalize(in.trace)) {
			continue // still claimed by the new pattern
		}
		queue = append(queue, rematch{in: in})
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return 0, 0, 0, err
	}
	rows.Close()
	// The knob planes resolve ONCE for the whole re-match pass (fix
	// round M-g) — every detached occurrence re-entering matching shares
	// the project's answer.
	cfg := s.fpCfgFor(ctx, tx, d.ProjectID)
	for _, rm := range queue {
		if _, err := tx.ExecContext(ctx, s.db.Rebind(`DELETE FROM defect_occurrences WHERE defect_id = ? AND result_id = ?`), d.ID, rm.in.resultID); err != nil {
			return 0, 0, 0, fmt.Errorf("detach occurrence: %w", err)
		}
		detached++
		if pin != nil {
			// The survivor claims the occurrence OUTRIGHT (MUST-2): its
			// effective pattern already covers the source's shape — that is
			// what already-covered MEANS — so re-entering matching would only
			// give the ordered-first twin (same recomputed fingerprint) the
			// chance to steal it.
			if _, err := s.attachTx(ctx, tx, seq, pin, rm.in.resultID, rm.in.caseID, rm.in.project,
				rm.in.testRunID, rm.in.resultCreatedAt, false, actor); err != nil {
				return 0, 0, 0, fmt.Errorf("pin detached occurrence to the merge survivor: %w", err)
			}
			continue
		}
		if err := s.matchResultTx(ctx, tx, seq, rm.in, cfg); err != nil {
			return 0, 0, 0, fmt.Errorf("re-match detached occurrence: %w", err)
		}
	}
	if detached > 0 {
		if _, err := tx.ExecContext(ctx, s.db.Rebind(`UPDATE defects SET occurrences = (SELECT COUNT(*) FROM defect_occurrences WHERE defect_id = ?),
		   last_occurrence_at = (SELECT MAX(created_at) FROM defect_occurrences WHERE defect_id = ?),
		   updated_at = ? WHERE id = ?`), d.ID, d.ID, now, d.ID); err != nil {
			return 0, 0, 0, fmt.Errorf("recount occurrences: %w", err)
		}
	}

	// Absorb: open fingerprint suggestions the broadened pattern now
	// covers resolve confirmed - the would-be merge already happened (no
	// duplicate queue entries). Candidates: suggestions pointing at this
	// defect (message-tier) AND plain misses (no defect target); a
	// suggestion another human explicitly aimed at a DIFFERENT defect is
	// left for that human. Every absorbed suggestion is counted: these
	// resolves are confirmed by the pattern, not by a human, and the
	// result/note/audit must say how many disappeared.
	//
	// THE ABSORB-ATTACH FIX (design A9, the "I don't see current runs"
	// bug): resolving a suggestion confirmed must ALSO attach its result
	// as an occurrence and link its case — exactly what ConfirmSuggestion's
	// one-click merge does (service.go: attachTx + linkCaseTx). Before
	// this, a broadened pattern drained the Queue while the current-run
	// failures it covered never appeared on the defect. The same path
	// rides MergeDefects' broaden step (defect_merge.go). A suggestion
	// whose result retention already pruned resolves WITHOUT an attachment
	// (the row is gone; a poison-pill 500 would freeze every future save).
	srows, err := tx.QueryContext(ctx, s.db.Rebind(`SELECT sg.id, sg.sample_status, sg.sample_message, sg.sample_trace, COALESCE(sg.case_id,''), COALESCE(sg.result_id,'')
		 FROM triage_suggestions sg
		 WHERE sg.project_id = ? AND sg.kind = 'fingerprint' AND sg.state = 'open'
		   AND (sg.defect_id = ? OR sg.defect_id IS NULL OR sg.defect_id = '')`), d.ProjectID, d.ID)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("load absorbable suggestions: %w", err)
	}
	type absorbable struct{ id, caseID, resultID string }
	var absorb []absorbable
	for srows.Next() {
		var ab absorbable
		var st, msg, tr string
		if err := srows.Scan(&ab.id, &st, &msg, &tr, &ab.caseID, &ab.resultID); err != nil {
			srows.Close()
			return 0, 0, 0, err
		}
		if matcher.matches(preNormalize(msg), preNormalize(tr)) {
			absorb = append(absorb, ab)
		}
	}
	if err := srows.Err(); err != nil {
		srows.Close()
		return 0, 0, 0, err
	}
	srows.Close()
	for _, ab := range absorb {
		// defect_id rides the resolve exactly like ConfirmSuggestion's
		// suppress path (attachTx): a resolved-with-attachment row
		// carries its defect pointer forever after. The candidate set is
		// only this defect's rows and unowned ones, so the write never
		// overwrites another defect's pointer.
		if _, err := tx.ExecContext(ctx, s.db.Rebind(`UPDATE triage_suggestions SET state = 'confirmed', defect_id = ?, resolved_at = ?, resolved_by = ?, updated_at = ?
			 WHERE id = ? AND state = 'open'`), d.ID, now, actor, now, ab.id); err != nil {
			return 0, 0, 0, fmt.Errorf("absorb suggestion: %w", err)
		}
		absorbed++
		if ab.resultID == "" {
			continue // no sample result to attach (defensive; fingerprint rows always carry one)
		}
		// The merge the suggestion promised: attach its result, link its
		// case. testRunOfResult resolving "" means retention pruned the
		// result — resolve without the attachment rather than fail the save.
		if runID := testRunOfResult(ctx, tx, s.db.Rebind, ab.resultID); runID != "" {
			added, aerr := s.attachTx(ctx, tx, seq, d, ab.resultID, ab.caseID, d.ProjectID, runID, resultCreatedAtTx(ctx, tx, s.db.Rebind, ab.resultID), false, actor)
			if aerr != nil {
				return 0, 0, 0, fmt.Errorf("absorb-attach occurrence: %w", aerr)
			}
			if added {
				attached++
			}
			if err := s.linkCaseTx(ctx, tx, seq, d.ProjectID, d.ID, ab.caseID, actor); err != nil {
				return 0, 0, 0, fmt.Errorf("absorb-link case: %w", err)
			}
		}
	}
	return detached, absorbed, attached, nil
}

// ClearPatternOverride restores computed fingerprint matching for a
// defect (match_source 'computed', override columns cleared). The
// defect's fingerprint claims again going forward; occurrences detached
// by a previous override are NOT silently re-attached - conservative by
// design (over-split beats over-merge; humans merge).
func (s *Service) ClearPatternOverride(ctx context.Context, actor, project, defectID, note string) (*Defect, error) {
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	seq := ids.NewEventSequencer()
	d, err := s.defectTxVis(ctx, tx, project, defectID)
	if err != nil {
		return nil, err
	}
	if d.MatchSource != MatchOverride {
		return nil, conflict("defect %s has no pattern override (match_source %s)", defectID, d.MatchSource)
	}
	now := nowMillis()
	if _, err := tx.ExecContext(ctx, s.db.Rebind(`UPDATE defects SET match_source = 'computed', override_message = '', override_trace = '',
		 overridden_by = '', overridden_at = NULL, updated_at = ? WHERE id = ?`), now, d.ID); err != nil {
		return nil, fmt.Errorf("clear pattern override: %w", err)
	}
	d.MatchSource, d.OverrideMessage, d.OverrideTrace = MatchComputed, "", ""
	if err := emit(tx, s.db.Rebind, seq, EventDefectUpdated, project, "", actor, map[string]any{
		"defectId": d.ID, "change": "pattern-override-cleared", "matchSource": MatchComputed,
	}); err != nil {
		return nil, err
	}
	if note == "" {
		note = "pattern override cleared; computed fingerprint matching restored"
	}
	if err := triageRow(tx, s.db.Rebind, project, d.ID, "", actor, note); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	s.auditf(ctx, actor, "defect.pattern_override.clear", "defect:"+d.ID,
		map[string]any{"matchSource": MatchOverride}, map[string]any{"matchSource": MatchComputed})
	return s.defectById(ctx, project, d.ID)
}

// defectById loads one defect by id (read pool, post-commit refresh).
func (s *Service) defectById(ctx context.Context, project, id string) (*Defect, error) {
	d, err := scanDefect(s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT `+defectCols+` FROM defects WHERE project_id = ? AND id = ?`), project, id))
	if err == sql.ErrNoRows {
		return nil, notFound("defect", id)
	}
	if err != nil {
		return nil, fmt.Errorf("load defect: %w", err)
	}
	return d, nil
}
