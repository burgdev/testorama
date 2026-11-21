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
	// ClaimsReleased counts fingerprint-registry claims a NARROWING
	// released (fix-suggestion-lifecycle): the split-off shapes' claims
	// yield to the newer human edit; the report keeps the count honest.
	ClaimsReleased int `json:"claimsReleased"`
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
	applied, err := s.applyOverrideTx(ctx, tx, seq, d, messageRe, traceRe, actor, nil)
	if err != nil {
		return nil, err
	}
	if note == "" {
		note = fmt.Sprintf("pattern override saved (%d occurrence(s) split off, %d suggestion(s) absorbed, %d occurrence(s) attached",
			applied.detached, applied.absorbed, applied.attached)
		if applied.released > 0 {
			note += fmt.Sprintf(", %d fingerprint claim(s) released", applied.released)
		}
		note += ")"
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
			"detached": applied.detached, "absorbed": applied.absorbed, "attached": applied.attached, "claimsReleased": applied.released})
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
	return &PatternOverrideResult{Defect: reloaded, Detached: applied.detached, Absorbed: applied.absorbed,
		Attached: applied.attached, ClaimsReleased: applied.released,
		RetriageStarted: serr == nil && started.State == ReTriageRunning}, nil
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
// overrideApplied is applyOverrideTx's outcome: the counts the save
// result reports, plus (a merge's pin path) the DISTINCT fingerprints
// of the pinned occurrences with a seed result each — the merge claims
// every pinned shape for the survivor (the code review's must-fix 3:
// a non-broadened merge must not leave the source's other shapes
// stranded as strays).
type overrideApplied struct {
	detached     int
	absorbed     int
	attached     int
	released     int
	pinnedShapes []pinnedShape
}

// pinnedShape is one distinct shape among a merge's pinned
// occurrences: its TYPED fingerprint (add-fingerprint-types: the hash
// under the project's current matching type) plus the seed result the
// registry claim re-derives it from.
type pinnedShape struct {
	fingerprint string
	fpType      string
	seed        string
}

var noOverrideApplied = overrideApplied{}

func (s *Service) applyOverrideTx(ctx context.Context, tx *sql.Tx, seq *ids.EventSequencer,
	d *Defect, messageRe, traceRe, actor string, pin *Defect) (overrideApplied, error) {
	out := overrideApplied{}
	now := nowMillis()
	// THE OLD PAIR, captured BEFORE the write (must-fix 2): the no-op
	// gate below compares against what the defect ACTUALLY carried, not
	// the pair this call is about to install.
	oldComputed := d.MatchSource != MatchOverride
	oldMsg, oldTrace := d.OverrideMessage, d.OverrideTrace
	if _, err := tx.ExecContext(ctx, s.db.Rebind(`UPDATE defects SET match_source = 'override', override_message = ?, override_trace = ?,
		 overridden_by = ?, overridden_at = ?, updated_at = ? WHERE id = ?`),
		messageRe, traceRe, actor, now, now, d.ID); err != nil {
		return noOverrideApplied, fmt.Errorf("save pattern override: %w", err)
	}
	// The in-memory copy carries the fresh override for the re-match below.
	d.MatchSource, d.OverrideMessage, d.OverrideTrace = MatchOverride, messageRe, traceRe
	if err := emit(tx, s.db.Rebind, seq, EventDefectUpdated, d.ProjectID, "", actor, map[string]any{
		"defectId": d.ID, "change": "pattern-override", "matchSource": MatchOverride,
	}); err != nil {
		return noOverrideApplied, err
	}
	// THE OVERRIDE RULING (the fix-round design call (a), conservative —
	// the pre-detector message tier answered COMPUTED defects only): the
	// pattern is now the defect's matching, and the message tier's
	// routing hint is not the pattern's to give — release the defect's
	// suggest-role claims so the registry read stops suggesting it (the
	// seeding pass or the next computed defect's member gain re-claims
	// the message for the tier). Idempotent: an identical re-save (the
	// no-op gate below) finds nothing left to release.
	if oldComputed {
		if n, err := s.releaseSuggestClaimsTx(ctx, tx, d.ProjectID, d.ID); err != nil {
			return noOverrideApplied, err
		} else if n > 0 {
			out.released += int(n) // the ruling's release rides the same response surface
		}
	}

	// Re-match: detach occurrences the narrowed pattern no longer claims,
	// then run each through the full matching order (overrides first -
	// this defect's new pattern already proved non-matching for them).
	// The pair compiles once for the whole pass; each occurrence's
	// halfway forms render once (they are all distinct text).
	matcher := newOverrideMatcher(d)
	// THE NO-OP GATE (the code review's must-fix 2): a re-save of the
	// IDENTICAL pair changes NOTHING - nothing detaches, no claim
	// releases (the reviewer's repro: a confirm-into undone by re-saving
	// the same pattern; the old detach set "anything the new regex
	// misses" always contained every claimed shape, because claims exist
	// exactly where regexes never reached). Any REAL change keeps the
	// shipped ownership law: the new override REPLACES the old world,
	// occurrences it does not cover go back through triage and their
	// claims release (a narrowing IS the split; RemoveFingerprintClaim
	// is the single-shape verb).
	noOpSave := pin == nil && !oldComputed && oldMsg == messageRe && oldTrace == traceRe

	// The knob planes resolve ONCE for the whole re-match pass (fix
	// round M-g) - every detached occurrence re-entering matching shares
	// the project's answer.
	cfg := s.fpCfgFor(ctx, tx, d.ProjectID)
	rows, err := tx.QueryContext(ctx, s.db.Rebind(`SELECT o.result_id, o.case_id, o.testrun_id, r.status, r.message, r.trace,
		        COALESCE(r.stable_key,''), r.created_at
		 FROM defect_occurrences o JOIN test_results r ON r.id = o.result_id
		 WHERE o.defect_id = ? AND r.hidden = 0
		   AND NOT EXISTS (SELECT 1 FROM testruns lh WHERE lh.id = o.testrun_id AND lh.hidden = 1)
		 ORDER BY o.created_at`), d.ID)
	if err != nil {
		return noOverrideApplied, fmt.Errorf("load occurrences for re-match: %w", err)
	}
	type rematch struct{ in matchInput }
	var queue []rematch
	// the merge pin's distinct shapes (must-fix 3): fingerprint -> the
	// earliest pinned occurrence's result as the claim seed
	pinnedSeen := map[string]string{}
	pinnedTypes := map[string]string{}
	for rows.Next() {
		var in matchInput
		if err := rows.Scan(&in.resultID, &in.caseID, &in.testRunID, &in.status,
			&in.message, &in.trace, &in.stableKey, &in.resultCreatedAt); err != nil {
			rows.Close()
			return noOverrideApplied, err
		}
		in.project = d.ProjectID
		if matcher.matches(preNormalize(in.message), preNormalize(in.trace)) {
			continue // still claimed by the new pattern
		}
		if noOpSave {
			continue // the identical pair: nothing was ever this pattern's to lose
		}
		if pin != nil {
			// the pinned shape's identity under the project's CURRENT
			// matching type (the merge claims route through the typed
			// registry; the every-type enrichment rides the seed's stored
			// facts in defect_merge.go)
			fpType := s.matchTypeForInput(cfg, in)
			fp := FingerprintOfType(cfg, s.detectors, fpType, in.stableKey, in.status, in.message, in.trace)
			if fp != "" {
				if _, ok := pinnedSeen[fp]; !ok {
					pinnedSeen[fp] = in.resultID
					pinnedTypes[fp] = fpType
				}
			}
		}
		queue = append(queue, rematch{in: in})
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return noOverrideApplied, err
	}
	rows.Close()
	for fp, seed := range pinnedSeen {
		out.pinnedShapes = append(out.pinnedShapes, pinnedShape{fingerprint: fp, fpType: pinnedTypes[fp], seed: seed})
	}
	// THE CLAIM RELEASE (fix-suggestion-lifecycle): a pattern NARROWING
	// is the newest human statement about exactly the shapes it splits
	// off, so this defect's registry claims on THOSE fingerprints yield
	// before the re-match (otherwise tier 1b would recapture the detached
	// occurrence and the split would silently undo itself). Only on the
	// SAVE path (pin == nil): a merge's void keeps every claim — the
	// merge moves them to the survivor right after. Claims on shapes NOT
	// being split off stay: they cover what the regex never could.
	if pin == nil && len(queue) > 0 {
		seen := map[string]bool{}
		for _, rm := range queue {
			// THE TYPED RELEASE (add-fingerprint-types): the shape the
			// narrowing splits off leaves THIS defect in EVERY type — the
			// occurrence's stored facts give all its hashes; a legacy
			// result without facts falls back to the hash under the
			// current matching type.
			shapes := s.shapesOfResultTx(ctx, tx, s.db.Rebind, cfg, rm.in)
			for _, sh := range shapes {
				if sh.hash == "" || seen[sh.fpType+"\x00"+sh.hash] {
					continue
				}
				seen[sh.fpType+"\x00"+sh.hash] = true
				res, rerr := tx.ExecContext(ctx, s.db.Rebind(
					`DELETE FROM defect_fingerprint_aliases WHERE project_id = ? AND fp_type = ? AND fingerprint = ? AND defect_id = ?`),
					d.ProjectID, sh.fpType, sh.hash, d.ID)
				if rerr != nil {
					return noOverrideApplied, fmt.Errorf("release narrowed-away fingerprint claim: %w", rerr)
				}
				if n, _ := res.RowsAffected(); n > 0 {
					out.released += int(n)
					s.auditf(ctx, actor, "defect.fingerprint_claim.release", "defect:"+d.ID,
						map[string]any{"fingerprint": sh.hash, "fpType": sh.fpType},
						map[string]any{"reason": "pattern narrowing split the shape off"})
				}
			}
		}
	}
	for _, rm := range queue {
		if _, err := tx.ExecContext(ctx, s.db.Rebind(`DELETE FROM defect_occurrences WHERE defect_id = ? AND result_id = ?`), d.ID, rm.in.resultID); err != nil {
			return noOverrideApplied, fmt.Errorf("detach occurrence: %w", err)
		}
		out.detached++
		if pin != nil {
			// The survivor claims the occurrence OUTRIGHT (MUST-2, now the
			// merge's every-reason pin): the human said "these are one
			// defect"; re-entering matching would only give the
			// ordered-first twin (same recomputed fingerprint) the chance
			// to steal it.
			if _, err := s.attachTx(ctx, tx, seq, pin, rm.in.resultID, rm.in.caseID, rm.in.project,
				rm.in.testRunID, rm.in.resultCreatedAt, false, actor); err != nil {
				return noOverrideApplied, fmt.Errorf("pin detached occurrence to the merge survivor: %w", err)
			}
			continue
		}
		// The narrowing lineage (fix-suggestion-lifecycle): a re-minted
		// row carries "split from DFC-..." - continuity for the legitimate
		// re-entry (the human narrowed this defect's pattern away from
		// the shape) without rewriting history.
		rm.in.splitFromDefect = d.ID
		if err := s.matchResultTx(ctx, tx, seq, rm.in, cfg, nil); err != nil {
			return noOverrideApplied, fmt.Errorf("re-match detached occurrence: %w", err)
		}
	}
	if out.detached > 0 {
		if _, err := tx.ExecContext(ctx, s.db.Rebind(`UPDATE defects SET occurrences = (SELECT COUNT(*) FROM defect_occurrences WHERE defect_id = ?),
		   last_occurrence_at = (SELECT MAX(created_at) FROM defect_occurrences WHERE defect_id = ?),
		   updated_at = ? WHERE id = ?`), d.ID, d.ID, now, d.ID); err != nil {
			return noOverrideApplied, fmt.Errorf("recount occurrences: %w", err)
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
		return noOverrideApplied, fmt.Errorf("load absorbable suggestions: %w", err)
	}
	type absorbable struct{ id, caseID, resultID string }
	var absorb []absorbable
	for srows.Next() {
		var ab absorbable
		var st, msg, tr string
		if err := srows.Scan(&ab.id, &st, &msg, &tr, &ab.caseID, &ab.resultID); err != nil {
			srows.Close()
			return noOverrideApplied, err
		}
		if matcher.matches(preNormalize(msg), preNormalize(tr)) {
			absorb = append(absorb, ab)
		}
	}
	if err := srows.Err(); err != nil {
		srows.Close()
		return noOverrideApplied, err
	}
	srows.Close()
	for _, ab := range absorb {
		// defect_id rides the resolve exactly like ConfirmSuggestion's
		// suppress path (attachTx): a resolved-with-attachment row
		// carries its defect pointer forever after. The candidate set is
		// only this defect's rows and unowned ones, so the write never
		// overwrites another defect's pointer. The resolution column
		// names the how (fix-suggestion-lifecycle S2): a pattern broaden
		// absorbed this row.
		if _, err := tx.ExecContext(ctx, s.db.Rebind(`UPDATE triage_suggestions SET state = 'confirmed', resolution = ?, defect_id = ?, resolved_at = ?, resolved_by = ?, updated_at = ?
			 WHERE id = ? AND state = 'open'`), ResPatternAbsorb, d.ID, now, actor, now, ab.id); err != nil {
			return noOverrideApplied, fmt.Errorf("absorb suggestion: %w", err)
		}
		out.absorbed++
		if ab.resultID == "" {
			continue // no sample result to attach (defensive; fingerprint rows always carry one)
		}
		// The merge the suggestion promised: attach its result, link its
		// case. testRunOfResult resolving "" means retention pruned the
		// result — resolve without the attachment rather than fail the save.
		if runID := testRunOfResult(ctx, tx, s.db.Rebind, ab.resultID); runID != "" {
			added, aerr := s.attachTx(ctx, tx, seq, d, ab.resultID, ab.caseID, d.ProjectID, runID, resultCreatedAtTx(ctx, tx, s.db.Rebind, ab.resultID), false, actor)
			if aerr != nil {
				return noOverrideApplied, fmt.Errorf("absorb-attach occurrence: %w", aerr)
			}
			if added {
				out.attached++
			}
			if err := s.linkCaseTx(ctx, tx, seq, d.ProjectID, d.ID, ab.caseID, actor); err != nil {
				return noOverrideApplied, fmt.Errorf("absorb-link case: %w", err)
			}
		}
	}
	return out, nil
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
