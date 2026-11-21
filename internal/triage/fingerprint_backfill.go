package triage

// fingerprint_backfill.go — the flip-law completion pass (openspec
// add-triage-fingerprint-scope): fingerprints are computed at ingest
// and stored on defects and suggestions, so flipping `case_scoped` or
// `signature_anchor` changes the formula for NEW results only — a
// stored v1/case-scoped fingerprint would never match new v2/unscoped
// results and the deployment would silently over-split (the forbidden
// outcome). BackfillFingerprints re-derives every stored fingerprint,
// signature, message key and root-cause key from each row's SEED
// result under the CURRENT effective per-project config, so stored
// identity and new results speak the same formula again.
//
// The admin defect-backfill precedent (backfill.go): chunked keyset
// scan, one transaction per chunk, idempotent (re-running computes the
// same keys and writes nothing new), --json report for schedulers.
// Dispatched from `testorama admin fingerprint-recompute`.
//
// Over-merge guard (the conservative law survives the flip): two
// DEFECTS that collapse onto the same recomputed fingerprint are NEVER
// auto-merged (the defects fingerprint index is non-unique by design);
// matching prefers the ordered first (known > new > fixed, oldest
// first) and the twin stays for a human merge — the registry's bulk
// MERGE verb and the root-cause fast merge are exactly that cleanup
// path. OPEN FINGERPRINT SUGGESTIONS, by contrast, are queue
// aggregates, not defects: two open rows that collide onto one
// fingerprint fold into the earliest row (occurrences summed) — the
// unique partial index demands it and the queue stays honest.

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/burgdev/testorama/internal/ids"
)

// FingerprintBackfillReport is one recompute run's outcome.
type FingerprintBackfillReport struct {
	DefectsScanned           int64 `json:"defectsScanned"`
	DefectsRecomputed        int64 `json:"defectsRecomputed"` // rewritten (identity moved — the pass is free on aligned rows)
	DefectsMoved             int64 `json:"defectsMoved"`      // at least one key actually changed (== recomputed; kept for the report contract)
	DefectsSkippedSeedless   int64 `json:"defectsSkippedSeedless"`
	DefectsSkippedOverridden int64 `json:"defectsSkippedOverridden"` // overridden defects keep their dormant identity (fix round M-b)
	SuggestionsScanned       int64 `json:"suggestionsScanned"`
	SuggestionsRekeyed       int64 `json:"suggestionsRekeyed"`
	SuggestionsFolded        int64 `json:"suggestionsFolded"`
	SuggestionsAbsorbed      int64 `json:"suggestionsAbsorbed"` // resolved confirmed: an active defect now owns the recomputed identity (fix round M-f)
	// --- the fingerprint registry (fix-suggestion-lifecycle S5) ---
	AliasesScanned         int64  `json:"aliasesScanned"`
	AliasesRekeyed         int64  `json:"aliasesRekeyed"`         // claims whose shape moved under the new formula
	AliasesFolded          int64  `json:"aliasesFolded"`          // PK collisions on one new hash: the older claim won, the loser dropped with an audit row
	AliasesSkippedSeedless int64  `json:"aliasesSkippedSeedless"` // no (or pruned) seed result: the claim keeps its stored hash, honestly counted
	Chunks                 int64  `json:"chunks"`
	Project                string `json:"project,omitempty"`
	EffectiveCaseScoped    bool   `json:"effectiveCaseScoped"`
	EffectiveAnchor        string `json:"effectiveAnchor"`
	StartedAt, FinishedAt  int64
	SkippedDefectIDs       []string `json:"skippedDefectIds,omitempty"`
}

// Chunk bounds (one transaction's row count; the defect-backfill law).
const (
	FingerprintChunkDefault = 500
	FingerprintChunkMax     = 2000
)

// sgRow is one OPEN fingerprint suggestion row of the recompute scan
// (pass 2): its stored identity, the seed text (result full text, else
// the bounds-truncated sample), and the fold/absorb context fields.
type sgRow struct {
	id, project, oldFp, oldRCK, caseID, resultID, status, message, trace, stableKey string
	first, lastSeen                                                                 int64
	// the live-state fields (fix-suggestion-lifecycle's code review,
	// must-fix 1): pass 2 walks OPEN and DISMISSED rows alike — dismissed
	// rows sit in the live index since S3, and a recompute that ignores
	// them both strands them on a dead hash (the sticky dismiss lost) and
	// explodes on the unique index when an open row re-keys onto one.
	state          string
	dismissedUntil sql.NullInt64
	dismissedSeen  int64
	occurrences    int64
	defectID       string
}

// defectIDOf answers the row's merge-candidate pointer ("" when none).
func (r sgRow) defectIDOf() string { return r.defectID }

// foldSuggestionInto merges the FOLDED live suggestion row (open or
// dismissed) into the SURVIVOR (fix round M-c/M-d — the earliest-row
// fold): occurrences summed, last-seen maxed, the survivor's own
// defect pointer kept (the folded row's inherited only when the
// survivor has none — the one-click merge affordance is never lost,
// and never stolen from another candidate), confidence upgraded to
// medium when either row carried it. THE DISMISSAL WINS (the code
// review's must-fix 1): when either row is dismissed the survivor
// ENDS dismissed — the human's word outlives the recompute — carrying
// the surviving until-date and the folded row's whole count into
// dismissed_seen (the quiet ledger stays honest). A non-empty newFp
// also re-keys the survivor to the recomputed identity (the survivor
// IS the scanned row).
func (s *Service) foldSuggestionInto(ctx context.Context, tx *sql.Tx, sv, fd sgRow, newFp, sigJSON, rck string) error {
	now := nowMillis()
	// the merged live shape, computed in Go (both rows' fields are in
	// hand — no mid-fight subqueries over a row about to tombstone)
	finalState := sv.state
	if finalState != SuggDismissed && fd.state == SuggDismissed {
		finalState = SuggDismissed
	}
	var finalUntil any
	if sv.state == SuggDismissed {
		finalUntil = sv.dismissedUntil // the survivor's own dismissal keeps its rule
	} else if fd.state == SuggDismissed {
		if fd.dismissedUntil.Valid {
			v := fd.dismissedUntil.Int64
			finalUntil = v
		}
	}
	finalSeen := sv.dismissedSeen
	if finalState == SuggDismissed {
		// everything the folded row counted is quiet now, and so is its
		// whole pre-fold occurrence count when the survivor itself was
		// open a moment ago
		finalSeen = fd.dismissedSeen + fd.occurrences
		if sv.state == SuggDismissed {
			finalSeen += sv.dismissedSeen
		}
	}
	lastSeen := sv.lastSeen
	if fd.lastSeen > lastSeen {
		lastSeen = fd.lastSeen
	}
	if _, err := tx.ExecContext(ctx, s.db.Rebind(`UPDATE triage_suggestions SET
		occurrences = ?, last_seen_at = ?, state = ?, dismissed_until = ?, dismissed_seen = ?,
		defect_id = COALESCE(defect_id, ?),
		confidence = CASE WHEN ? = 'medium' OR confidence = 'medium' THEN 'medium' ELSE confidence END,
		updated_at = ?
	 WHERE id = ?`),
		sv.occurrences+fd.occurrences, lastSeen, finalState, finalUntil, finalSeen,
		nilIfEmpty(fd.defectIDOf()), "", now, sv.id); err != nil {
		return fmt.Errorf("fingerprint backfill fold %s into %s: %w", fd.id, sv.id, err)
	}
	// 2. TOMBSTONE the folded row (fix-suggestion-lifecycle S2, the P6
	// fix): the fold used to DELETE it, orphaning its id, its deep links
	// and its triage.suggestion_id activity rows. The row becomes
	// absorbed with resolution recompute-fold and absorbed_into = the
	// survivor (GET answers the row plus the redirect), and it LEAVES
	// THE LIVE INDEX FIRST — the same ordering reason the delete
	// carried: the partial unique index would otherwise see two live
	// rows on one fingerprint mid-transaction when the survivor re-keys.
	if _, err := tx.ExecContext(ctx, s.db.Rebind(
		`UPDATE triage_suggestions SET state = 'absorbed', resolution = ?, absorbed_into = ?, resolved_at = ?, resolved_by = ?, updated_at = ?
		 WHERE id = ?`),
		ResRecomputeFold, sv.id, now, ActorSystem, now, fd.id); err != nil {
		return fmt.Errorf("fingerprint backfill fold-tombstone %s: %w", fd.id, err)
	}
	// 3. Re-key the survivor when IT carries the fresh identity (the
	// scanned row is the earliest); the folded row is out of the live
	// index, so the index is free.
	if newFp != "" {
		if _, err := tx.ExecContext(ctx, s.db.Rebind(
			`UPDATE triage_suggestions SET fingerprint = ?, signature = ?, root_cause_key = ?, updated_at = ? WHERE id = ?`),
			newFp, sigJSON, rck, now, sv.id); err != nil {
			return fmt.Errorf("fingerprint backfill fold-rekey %s: %w", sv.id, err)
		}
	}
	return nil
}

// absorbRecomputedSuggestionTx resolves one OPEN fingerprint suggestion
// whose recomputed identity an ACTIVE computed defect now owns (fix
// round M-f): confirmed with the defect pointer, its result attached,
// its case linked — exactly the absorb-attach shape the broadened
// override uses. Had the failure arrived under the current formula it
// would have attached at tier 2 and attachTx's suppress rule would have
// resolved the row; the recompute owes the same ending. A pruned result
// (retention) resolves WITHOUT the attachment — the poison-pill law.
func (s *Service) absorbRecomputedSuggestionTx(ctx context.Context, tx *sql.Tx, seq *ids.EventSequencer, sr sgRow, d *Defect) error {
	now := nowMillis()
	if _, err := tx.ExecContext(ctx, s.db.Rebind(
		`UPDATE triage_suggestions SET state = 'confirmed', resolution = ?, defect_id = ?, resolved_at = ?, resolved_by = ?, updated_at = ?
		 WHERE id = ? AND state = 'open'`), ResRecomputeAbsorb, d.ID, now, ActorSystem, now, sr.id); err != nil {
		return fmt.Errorf("fingerprint backfill absorb %s: %w", sr.id, err)
	}
	if sr.resultID == "" {
		return nil // no sample result to attach (defensive; fingerprint rows carry one)
	}
	if runID := testRunOfResult(ctx, tx, s.db.Rebind, sr.resultID); runID != "" {
		if _, err := s.attachTx(ctx, tx, seq, d, sr.resultID, sr.caseID, sr.project, runID,
			resultCreatedAtTx(ctx, tx, s.db.Rebind, sr.resultID), false, ActorSystem); err != nil {
			return fmt.Errorf("fingerprint backfill absorb-attach %s: %w", sr.resultID, err)
		}
		if err := s.linkCaseTx(ctx, tx, seq, sr.project, d.ID, sr.caseID, ActorSystem); err != nil {
			return fmt.Errorf("fingerprint backfill absorb-link %s: %w", sr.caseID, err)
		}
	}
	return nil
}

// BackfillFingerprints recomputes stored fingerprint identity under the
// CURRENT effective per-project config (fpolicy.go). project == ""
// scans every project. The per-project knobs are resolved once per
// chunk batch (the defect rows of one chunk may span projects; each row
// resolves through its own project's cached answer).
func (s *Service) BackfillFingerprints(ctx context.Context, project string, chunk int) (*FingerprintBackfillReport, error) {
	if chunk <= 0 || chunk > FingerprintChunkMax {
		chunk = FingerprintChunkDefault
	}
	rep := &FingerprintBackfillReport{Project: project, StartedAt: nowMillis()}
	cfgCache := map[string]FingerprintConfig{}
	cfgOf := func(p string) FingerprintConfig {
		if c, ok := cfgCache[p]; ok {
			return c
		}
		c := s.fpCfgFor(ctx, s.db.Read, p)
		cfgCache[p] = c
		return c
	}

	projWhere, projArgs := "", []any{}
	if project != "" {
		projWhere = " AND d.project_id = ?"
		projArgs = append(projArgs, project)
	}

	// --- pass 1: defects, keyset over (created_at, id) --------------------
	//
	// The seed result is the defect's EARLIEST occurrence (the result the
	// defect was born from): its status/message/trace/stable_key re-derive
	// the identity under any formula. The LEFT JOIN keeps seedless
	// defects scannable (they are skipped and counted, never guessed).
	var lastCreatedAt int64
	var lastID string
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
			`SELECT d.id, d.project_id, d.created_at, d.fingerprint, d.root_cause_key,
			        COALESCE(d.match_source,'computed'),
			        COALESCE(r.status,''), COALESCE(r.message,''), COALESCE(r.trace,''), COALESCE(r.stable_key,'')
			 FROM defects d
			 LEFT JOIN test_results r ON r.id = (
				SELECT o.result_id FROM defect_occurrences o WHERE o.defect_id = d.id
				ORDER BY o.created_at, o.result_id LIMIT 1)
			 WHERE (d.created_at > ? OR (d.created_at = ? AND d.id > ?))`+projWhere+`
			 ORDER BY d.created_at, d.id
			 LIMIT ?`),
			append([]any{lastCreatedAt, lastCreatedAt, lastID}, append(projArgs, chunk)...)...)
		if err != nil {
			return nil, fmt.Errorf("fingerprint backfill scan: %w", err)
		}
		type defRow struct {
			id, project, oldFp, oldRCK, matchSource, status, message, trace, stableKey string
			createdAt                                                                  int64
		}
		var batch []defRow
		for rows.Next() {
			var dr defRow
			if err := rows.Scan(&dr.id, &dr.project, &dr.createdAt, &dr.oldFp, &dr.oldRCK,
				&dr.matchSource, &dr.status, &dr.message, &dr.trace, &dr.stableKey); err != nil {
				rows.Close()
				return nil, fmt.Errorf("fingerprint backfill scan row: %w", err)
			}
			batch = append(batch, dr)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return nil, fmt.Errorf("fingerprint backfill scan rows: %w", err)
		}
		rows.Close()
		if len(batch) == 0 {
			break
		}

		tx, err := s.db.Write.BeginTx(ctx, nil)
		if err != nil {
			return nil, err
		}
		for _, dr := range batch {
			rep.DefectsScanned++
			if dr.matchSource == MatchOverride {
				// Fix round M-b: an overridden defect's stored identity is
				// DORMANT — the override pattern is its matching key — and
				// post-merge its earliest occurrence can be the SOURCE's, so
				// rewriting the dormant fingerprint/signature from it would
				// leave ClearPatternOverride restoring the WRONG shape. The
				// dormant columns keep their stored value; the report counts
				// the skip (the conservative law: over-split beats a silent
				// identity rewrite on an unreliable seed).
				rep.DefectsSkippedOverridden++
				continue
			}
			if dr.status == "" && dr.message == "" && dr.trace == "" {
				// No seed: the identity cannot be re-derived under a new
				// formula (the stored lines are the OLD formula's window;
				// guessing would rewrite identity on fiction). Skip loudly.
				rep.DefectsSkippedSeedless++
				if len(rep.SkippedDefectIDs) < 50 {
					rep.SkippedDefectIDs = append(rep.SkippedDefectIDs, dr.id)
				}
				continue
			}
			cfg := cfgOf(dr.project)
			sig := SignatureParts(cfg, dr.status, dr.message, dr.trace)
			sigJSON, merr := jsonMarshal(sig)
			if merr != nil {
				_ = tx.Rollback()
				return nil, fmt.Errorf("fingerprint backfill marshal %s: %w", dr.id, merr)
			}
			fp := Fingerprint(cfg, dr.stableKey, dr.status, dr.message, dr.trace)
			mk := MessageKey(cfg, dr.status, dr.message)
			rck := RootCauseKeyOf(sig)
			if fp == dr.oldFp && rck == dr.oldRCK {
				// Fix round M-a: identity already aligned — the pass writes
				// NOTHING (a free re-run must not bump updated_at; before,
				// only the counters were idempotent). fp and rc unchanged
				// imply the signature window and message key are unchanged
				// too — every input of theirs is an input of the two
				// compared hashes.
				continue
			}
			if _, err := tx.ExecContext(ctx, s.db.Rebind(
				`UPDATE defects SET fingerprint = ?, signature = ?, message_key = ?, root_cause_key = ?, updated_at = ?
				 WHERE id = ?`),
				fp, string(sigJSON), mk, rck, nowMillis(), dr.id); err != nil {
				_ = tx.Rollback()
				return nil, fmt.Errorf("fingerprint backfill update %s: %w", dr.id, err)
			}
			rep.DefectsRecomputed++
			rep.DefectsMoved++
		}
		if err := tx.Commit(); err != nil {
			return nil, fmt.Errorf("fingerprint backfill chunk commit: %w", err)
		}
		rep.Chunks++
		last := batch[len(batch)-1]
		lastCreatedAt, lastID = last.createdAt, last.id
		if len(batch) < chunk {
			break
		}
	}

	// --- pass 2: OPEN fingerprint suggestions re-key + fold ----------------
	//
	// The seed is the row's result (full text; the stored samples are
	// bounds-truncated); a pruned result falls back to the sample; a
	// suggestion with neither is skipped. Scoped recompute without a
	// result row cannot know the stable key — the sample fallback
	// re-derives everything it can and keeps the row scannable (the
	// next failure of the shape re-keys it on conflict anyway).
	suggWhere := ""
	suggArgs := []any{}
	if project != "" {
		suggWhere = " AND sg.project_id = ?"
		suggArgs = append(suggArgs, project)
	}
	var lastSeen int64
	var lastSgID string
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
			`SELECT sg.id, sg.project_id, sg.first_seen_at, sg.last_seen_at, sg.fingerprint, sg.root_cause_key,
			        COALESCE(sg.case_id,''), COALESCE(sg.result_id,''),
			        COALESCE(r.status, sg.sample_status), COALESCE(r.message, sg.sample_message),
			        COALESCE(r.trace, sg.sample_trace), COALESCE(r.stable_key,''),
			        sg.state, sg.dismissed_until, COALESCE(sg.dismissed_seen,0), COALESCE(sg.occurrences,0),
			        COALESCE(sg.defect_id,'')
			 FROM triage_suggestions sg
			 LEFT JOIN test_results r ON r.id = sg.result_id
			 WHERE sg.kind = 'fingerprint' AND sg.state IN ('open','dismissed')
			   AND (sg.last_seen_at > ? OR (sg.last_seen_at = ? AND sg.id > ?))`+suggWhere+`
			 ORDER BY sg.last_seen_at, sg.id
			 LIMIT ?`),
			append([]any{lastSeen, lastSeen, lastSgID}, append(suggArgs, chunk)...)...)
		if err != nil {
			return nil, fmt.Errorf("fingerprint backfill suggestions scan: %w", err)
		}
		var batch []sgRow
		for rows.Next() {
			var sr sgRow
			if err := rows.Scan(&sr.id, &sr.project, &sr.first, &sr.lastSeen, &sr.oldFp, &sr.oldRCK,
				&sr.caseID, &sr.resultID, &sr.status, &sr.message, &sr.trace, &sr.stableKey,
				&sr.state, &sr.dismissedUntil, &sr.dismissedSeen, &sr.occurrences, &sr.defectID); err != nil {
				rows.Close()
				return nil, fmt.Errorf("fingerprint backfill suggestions scan row: %w", err)
			}
			batch = append(batch, sr)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return nil, fmt.Errorf("fingerprint backfill suggestions scan rows: %w", err)
		}
		rows.Close()
		if len(batch) == 0 {
			break
		}
		tx, err := s.db.Write.BeginTx(ctx, nil)
		if err != nil {
			return nil, err
		}
		seq := ids.NewEventSequencer()
		for _, sr := range batch {
			rep.SuggestionsScanned++
			if sr.status == "" && sr.message == "" && sr.trace == "" {
				continue // nothing to re-derive; the next failure re-keys it
			}
			cfg := cfgOf(sr.project)
			sig := SignatureParts(cfg, sr.status, sr.message, sr.trace)
			sigJSON, merr := jsonMarshal(sig)
			if merr != nil {
				_ = tx.Rollback()
				return nil, fmt.Errorf("fingerprint backfill marshal suggestion %s: %w", sr.id, merr)
			}
			newFp := Fingerprint(cfg, sr.stableKey, sr.status, sr.message, sr.trace)
			rck := RootCauseKeyOf(sig)

			// Fix round M-f: an ACTIVE computed defect owning the recomputed
			// identity absorbs the row — had the failure arrived under the
			// current formula it would have ATTACHED (and attachTx's suppress
			// rule resolved the queue row), never suggested. The resolution
			// is the absorb-attach shape: confirmed, attached, case-linked.
			if d, aerr := s.activeDefectByFingerprintTx(ctx, tx, sr.project, newFp); aerr != nil {
				_ = tx.Rollback()
				return nil, fmt.Errorf("fingerprint backfill absorb check %s: %w", sr.id, aerr)
			} else if d != nil {
				if err := s.absorbRecomputedSuggestionTx(ctx, tx, seq, sr, d); err != nil {
					_ = tx.Rollback()
					return nil, err
				}
				rep.SuggestionsAbsorbed++
				continue
			}

			if newFp == sr.oldFp {
				// identity unchanged: refresh the root-cause fields ONLY when
				// stale (the idempotence law — a free re-run writes nothing
				// and counts nothing).
				if rck == sr.oldRCK {
					continue
				}
				if _, err := tx.ExecContext(ctx, s.db.Rebind(
					`UPDATE triage_suggestions SET signature = ?, root_cause_key = ?, updated_at = ? WHERE id = ?`),
					string(sigJSON), rck, nowMillis(), sr.id); err != nil {
					_ = tx.Rollback()
					return nil, fmt.Errorf("fingerprint backfill suggestion update %s: %w", sr.id, err)
				}
				rep.SuggestionsRekeyed++
				continue
			}
			// Fold check FIRST: another open row may already own the new
			// fingerprint (the unique partial index demands one open row
			// per (project, fingerprint) — two same-identity queue rows
			// are one aggregate, folding them is not a defect merge).
			// Fix round M-c/M-d: the EARLIEST row survives (first_seen_at,
			// id as the deterministic tiebreak) — the fold direction no
			// longer rides the scan order, the survivor keeps its own
			// defect pointer (inheriting the folded row's only when it has
			// none — the merge affordance is never lost, never stolen),
			// and first_seen is finally USED, not read and discarded.
			var sv sgRow
			err := tx.QueryRowContext(ctx, s.db.Rebind(
				`SELECT id, first_seen_at, last_seen_at, state, dismissed_until,
			        COALESCE(dismissed_seen,0), COALESCE(occurrences,0), COALESCE(defect_id,'')
			 FROM triage_suggestions
			 WHERE project_id = ? AND kind = 'fingerprint' AND state IN ('open','dismissed')
			   AND fingerprint = ? AND id <> ?`),
				sr.project, newFp, sr.id).Scan(&sv.id, &sv.first, &sv.lastSeen, &sv.state,
				&sv.dismissedUntil, &sv.dismissedSeen, &sv.occurrences, &sv.defectID)
			if err == nil {
				// the earliest row survives; the fold keeps the human's
				// dismissal (must-fix 1) either direction
				if sv.first < sr.first || (sv.first == sr.first && sv.id < sr.id) {
					// the OTHER row is the earliest: it survives as-is; this row
					// folds into it and disappears.
					if ferr := s.foldSuggestionInto(ctx, tx, sv, sr, "", "", ""); ferr != nil {
						_ = tx.Rollback()
						return nil, ferr
					}
				} else {
					// the SCANNED row is the earliest: it survives UNDER the new
					// identity; the other row folds into it.
					if ferr := s.foldSuggestionInto(ctx, tx, sr, sv, newFp, string(sigJSON), rck); ferr != nil {
						_ = tx.Rollback()
						return nil, ferr
					}
				}
				rep.SuggestionsFolded++
				continue
			}
			if err != sql.ErrNoRows {
				_ = tx.Rollback()
				return nil, fmt.Errorf("fingerprint backfill fold check %s: %w", sr.id, err)
			}
			if _, err := tx.ExecContext(ctx, s.db.Rebind(
				`UPDATE triage_suggestions SET fingerprint = ?, signature = ?, root_cause_key = ?, updated_at = ? WHERE id = ?`),
				newFp, string(sigJSON), rck, nowMillis(), sr.id); err != nil {
				_ = tx.Rollback()
				return nil, fmt.Errorf("fingerprint backfill suggestion rekey %s: %w", sr.id, err)
			}
			rep.SuggestionsRekeyed++
		}
		if err := tx.Commit(); err != nil {
			return nil, fmt.Errorf("fingerprint backfill suggestions chunk commit: %w", err)
		}
		last := batch[len(batch)-1]
		lastSeen, lastSgID = last.lastSeen, last.id
		if len(batch) < chunk {
			break
		}
	}

	// --- pass 3: the fingerprint registry re-key (fix-suggestion-lifecycle
	// S5) -------------------------------------------------------------
	//
	// A claim's hash is formula-bound exactly like a defect's. After a
	// knob flip an unre-keyed claim orphans: nothing computes to its old
	// hash anymore, so the shape it routed stops attaching and the
	// strays come back. Each claim re-derives from its SEED result (the
	// result the asserting flow captured: the confirm-into's triggering
	// result, the merge's earliest source occurrence) under the CURRENT
	// formula. Collisions on one new hash follow the design's rule: the
	// OLDER claim wins (the PK forces exactly one owner); the loser dies
	// with an audit row naming its defect.
	if err := s.rekeyAliasPass(ctx, project, chunk, cfgOf, rep); err != nil {
		return nil, err
	}

	rep.FinishedAt = nowMillis()
	// Fix round MUST-3: every completed recompute stamps the formula
	// row — the boot WARN goes quiet only when stored identity provably
	// aligns with the current generation. Best-effort by design: a
	// failed stamp logs and keeps the (already committed) report — the
	// next boot's WARN is the honest fallback.
	if _, serr := s.stampFingerprintFormulaRow(ctx, ActorSystem); serr != nil {
		s.log.Warn("fingerprint formula: could not stamp the recompute completion row", "err", serr.Error())
	}
	if len(cfgCache) > 0 {
		// the report's effective-posture line (the first project's answer
		// when scanning many; the per-project rows state the rest)
		for _, c := range cfgCache {
			rep.EffectiveCaseScoped = c.CaseScoped
			rep.EffectiveAnchor = c.anchor("")
			break
		}
	} else {
		def := s.cfg.Fingerprint
		rep.EffectiveCaseScoped = def.CaseScoped
		rep.EffectiveAnchor = def.anchor("")
	}
	return rep, nil
}

// aliasRow is one registry claim of the re-key scan: its stored hash,
// its seed text and its creation time (the collision rule's input).
type aliasRow struct {
	project, oldFp, defectID, seedResultID, status, message, trace, stableKey string
	createdAt                                                                 int64
}

// rekeyAliasPass is BackfillFingerprints' pass 3: a chunked keyset
// walk over defect_fingerprint_aliases (the PK's (project_id,
// fingerprint) order), one transaction per chunk. Idempotent by
// construction: an aligned claim computes the same hash and writes
// nothing.
func (s *Service) rekeyAliasPass(ctx context.Context, project string, chunk int, cfgOf func(string) FingerprintConfig, rep *FingerprintBackfillReport) error {
	projWhere, projArgs := "", []any{}
	if project != "" {
		projWhere = " AND a.project_id = ?"
		projArgs = append(projArgs, project)
	}
	var lastProj, lastFp string
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
			`SELECT a.project_id, a.fingerprint, a.defect_id, a.created_at, COALESCE(a.seed_result_id,''),
			        COALESCE(r.status,''), COALESCE(r.message,''), COALESCE(r.trace,''), COALESCE(r.stable_key,'')
			 FROM defect_fingerprint_aliases a
			 LEFT JOIN test_results r ON r.id = a.seed_result_id
			 WHERE (a.project_id > ? OR (a.project_id = ? AND a.fingerprint > ?))`+projWhere+`
			 ORDER BY a.project_id, a.fingerprint
			 LIMIT ?`),
			append([]any{lastProj, lastProj, lastFp}, append(projArgs, chunk)...)...)
		if err != nil {
			return fmt.Errorf("fingerprint backfill aliases scan: %w", err)
		}
		var batch []aliasRow
		for rows.Next() {
			var ar aliasRow
			if err := rows.Scan(&ar.project, &ar.oldFp, &ar.defectID, &ar.createdAt, &ar.seedResultID,
				&ar.status, &ar.message, &ar.trace, &ar.stableKey); err != nil {
				rows.Close()
				return fmt.Errorf("fingerprint backfill aliases scan row: %w", err)
			}
			batch = append(batch, ar)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return fmt.Errorf("fingerprint backfill aliases scan rows: %w", err)
		}
		rows.Close()
		if len(batch) == 0 {
			return nil
		}
		tx, err := s.db.Write.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		var dropped []aliasRow
		for _, ar := range batch {
			rep.AliasesScanned++
			if ar.status == "" && ar.message == "" && ar.trace == "" {
				// No seed text: the hash cannot be re-derived (the same honest
				// skip the defect pass carries). The claim keeps its stored
				// hash; the report says so.
				rep.AliasesSkippedSeedless++
				continue
			}
			newFp := Fingerprint(cfgOf(ar.project), ar.stableKey, ar.status, ar.message, ar.trace)
			if newFp == ar.oldFp {
				continue // aligned: a free re-run writes nothing
			}
			// Collision: another claim may already own the new hash. The
			// PK allows exactly one owner, and the design rules it: the
			// OLDER claim wins (created_at, then the PK's deterministic
			// tiebreak); the loser dies with an audit row.
			var otherID string
			var otherAt int64
			err := tx.QueryRowContext(ctx, s.db.Rebind(
				`SELECT defect_id, created_at FROM defect_fingerprint_aliases
				 WHERE project_id = ? AND fingerprint = ?`), ar.project, newFp).Scan(&otherID, &otherAt)
			switch {
			case err == nil:
				if otherAt < ar.createdAt || (otherAt == ar.createdAt && otherID < ar.defectID) {
					// the OTHER claim is older: it keeps the new hash, THIS one dies.
					if _, derr := tx.ExecContext(ctx, s.db.Rebind(
						`DELETE FROM defect_fingerprint_aliases WHERE project_id = ? AND fingerprint = ?`),
						ar.project, ar.oldFp); derr != nil {
						_ = tx.Rollback()
						return fmt.Errorf("fingerprint backfill alias fold-delete %s: %w", ar.oldFp, derr)
					}
					dropped = append(dropped, ar)
					rep.AliasesFolded++
				} else {
					// THIS claim is older: it takes the new hash, the other dies.
					if _, derr := tx.ExecContext(ctx, s.db.Rebind(
						`DELETE FROM defect_fingerprint_aliases WHERE project_id = ? AND fingerprint = ?`),
						ar.project, newFp); derr != nil {
						_ = tx.Rollback()
						return fmt.Errorf("fingerprint backfill alias fold-delete-other %s: %w", newFp, derr)
					}
					if _, uerr := tx.ExecContext(ctx, s.db.Rebind(
						`UPDATE defect_fingerprint_aliases SET fingerprint = ? WHERE project_id = ? AND fingerprint = ?`),
						newFp, ar.project, ar.oldFp); uerr != nil {
						_ = tx.Rollback()
						return fmt.Errorf("fingerprint backfill alias rekey %s: %w", ar.oldFp, uerr)
					}
					dropped = append(dropped, aliasRow{project: ar.project, oldFp: newFp, defectID: otherID, createdAt: otherAt})
					rep.AliasesFolded++
					rep.AliasesRekeyed++
				}
			case err == sql.ErrNoRows:
				if _, uerr := tx.ExecContext(ctx, s.db.Rebind(
					`UPDATE defect_fingerprint_aliases SET fingerprint = ? WHERE project_id = ? AND fingerprint = ?`),
					newFp, ar.project, ar.oldFp); uerr != nil {
					_ = tx.Rollback()
					return fmt.Errorf("fingerprint backfill alias rekey %s: %w", ar.oldFp, uerr)
				}
				rep.AliasesRekeyed++
			default:
				_ = tx.Rollback()
				return fmt.Errorf("fingerprint backfill alias collision check %s: %w", ar.oldFp, err)
			}
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("fingerprint backfill aliases chunk commit: %w", err)
		}
		rep.Chunks++
		for _, dr := range dropped {
			s.auditf(ctx, ActorSystem, "defect.fingerprint_claim.fold", "defect:"+dr.defectID,
				map[string]any{"fingerprint": dr.oldFp}, map[string]any{"reason": "recompute collision: the older claim won the new hash"})
		}
		last := batch[len(batch)-1]
		lastProj, lastFp = last.project, last.oldFp
		if len(batch) < chunk {
			return nil
		}
	}
}

// RootCauseMember is one defect sharing a root-cause signature.
type RootCauseMember struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	State       string `json:"state"`
	Occurrences int64  `json:"occurrences"`
	CaseCount   int64  `json:"caseCount"`
}

// RootCauseSuggestion is one open fingerprint suggestion riding the
// same raise chain (v2 review ledgered minor: the Attach-here verb
// needs rows, not just counts) — the defect group's sibling queue
// entries, each confirmable INTO this defect via ConfirmSuggestionInto.
type RootCauseSuggestion struct {
	ID          string `json:"id"`
	Title       string `json:"title"` // the sample message's first line
	Occurrences int64  `json:"occurrences"`
	Confidence  string `json:"confidence,omitempty"`
	FirstSeenAt int64  `json:"firstSeenAt"`
	LastSeenAt  int64  `json:"lastSeenAt"`
}

// RootCauseGroup answers the signature card's root-cause question
// (addendum 2: "when I view the bottom root cause (which gives me a
// list of test in it), it should allow fast merge"): which OTHER
// mergeable defects share this defect's bottom-anchored root-cause
// signature, and how many open suggestions ride the same chain. The
// members are the mergeable states only (new/known/fixed — the same
// eligibility the registry's Merge verb carries); closed twins are not
// merge targets and stay out of the list. The defect's own key falls
// back to its stored signature when the column predates the recompute
// pass (upgrade UX: the group answers before the admin runs it).
func (s *Service) RootCauseGroup(ctx context.Context, project, defectID string) (*RootCauseGroupView, error) {
	// GetDefect is the ownership + visibility gate (the honest 404 for
	// foreign/invisible defects) — the group never leaks existence.
	d, _, _, _, _, err := s.GetDefect(ctx, project, defectID)
	if err != nil {
		return nil, err
	}
	var colKey string
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COALESCE(root_cause_key,'') FROM defects WHERE project_id = ? AND id = ?`),
		project, defectID).Scan(&colKey); err != nil && err != sql.ErrNoRows {
		return nil, fmt.Errorf("root-cause group key: %w", err)
	}
	key := colKey
	if key == "" && d.Signature != nil {
		key = RootCauseKeyOf(*d.Signature)
	}
	if key == "" {
		return &RootCauseGroupView{Key: "", Defects: []RootCauseMember{}, DefectTotal: 0,
			Suggestions: []RootCauseSuggestion{}}, nil
	}

	members, total, err := s.rootCauseMembers(ctx, project, key, defectID)
	if err != nil {
		return nil, err
	}

	// The sibling queue rows (capped at 10): open fingerprint
	// suggestions sharing the raise chain, each an Attach-here row.
	suggs := []RootCauseSuggestion{}
	srows, serr := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT id, sample_message, occurrences, COALESCE(confidence,''), first_seen_at, last_seen_at
		 FROM triage_suggestions
		 WHERE project_id = ? AND root_cause_key = ? AND kind = 'fingerprint' AND state = 'open'
		 ORDER BY occurrences DESC, first_seen_at LIMIT 10`), project, key)
	if serr != nil {
		return nil, fmt.Errorf("root-cause group suggestions: %w", serr)
	}
	defer func() { _ = srows.Close() }()
	for srows.Next() {
		var r RootCauseSuggestion
		var msg string
		if err := srows.Scan(&r.ID, &msg, &r.Occurrences, &r.Confidence, &r.FirstSeenAt, &r.LastSeenAt); err != nil {
			return nil, fmt.Errorf("root-cause group suggestion row: %w", err)
		}
		r.Title = boundText(firstLine(msg), 180)
		suggs = append(suggs, r)
	}
	if err := srows.Err(); err != nil {
		return nil, err
	}

	var suggCount int64
	var suggOcc int64
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*), COALESCE(SUM(occurrences),0) FROM triage_suggestions
		 WHERE project_id = ? AND root_cause_key = ? AND kind = 'fingerprint' AND state = 'open'`),
		project, key).Scan(&suggCount, &suggOcc); err != nil {
		return nil, fmt.Errorf("root-cause group suggestions: %w", err)
	}
	return &RootCauseGroupView{Key: key, Defects: members, DefectTotal: total,
		Suggestions: suggs, OpenSuggestions: suggCount, OpenSuggestionOccurrences: suggOcc}, nil
}

// RootCauseGroupView is the group payload riding the defect detail.
type RootCauseGroupView struct {
	Key                       string                `json:"key"`
	Defects                   []RootCauseMember     `json:"defects"`
	DefectTotal               int64                 `json:"defectTotal"`
	Suggestions               []RootCauseSuggestion `json:"suggestions"`
	OpenSuggestions           int64                 `json:"openSuggestions"`
	OpenSuggestionOccurrences int64                 `json:"openSuggestionOccurrences"`
}
