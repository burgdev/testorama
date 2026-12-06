package triage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"

	"github.com/burgdev/testorama/internal/ids"
	"github.com/burgdev/testorama/internal/model"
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

// SavePatternOverride is the DEPRECATED per-defect endpoint's delegate
// (openspec add-custom-patterns task 7: PUT /defects/{id}/pattern
// translates to a custom-pattern upsert with the ref — the migration
// made the two stores identical). The pair REPLACES the defect's
// computed fingerprint exactly as before: the custom row is written
// (replace mode, auto_merge on), the no-resurrection gate sets, and
// the synchronous narrowing/absorb pass runs over the defect's OWN
// world. The prior project-wide re-triage kick is RETIRED (the
// no-backfill default; the optional job is the pattern editor's).
func (s *Service) SavePatternOverride(ctx context.Context, actor, project, defectID, messageRe, traceRe, note string) (out *PatternOverrideResult, err error) {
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
	d, err := s.defectTxVis(ctx, tx, project, defectID)
	if err != nil {
		return nil, err
	}
	applied, err := s.upsertDefectCustomTx(ctx, tx, seq, actor, d, messageRe, traceRe)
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
	if err := triageRow(ctx, tx, s.db.Rebind, project, d.ID, "", actor, note); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	done()
	ctx = caller // the rows after the commit and the reload ride the caller's context (B1)
	s.auditReleasedClaims(ctx, actor, d.ID, applied.releasedClaims)
	s.auditf(ctx, actor, "defect.pattern_override", "defect:"+d.ID,
		map[string]any{"matchSource": d.MatchSource}, map[string]any{
			"matchSource": MatchOverride, "message": messageRe, "trace": traceRe,
			"detached": applied.detached, "absorbed": applied.absorbed, "attached": applied.attached, "claimsReleased": applied.released})
	reloaded, err := s.defectById(ctx, project, d.ID)
	if err != nil {
		return nil, err
	}
	return &PatternOverrideResult{Defect: reloaded, Detached: applied.detached, Absorbed: applied.absorbed,
		Attached: applied.attached, ClaimsReleased: applied.released,
		RetriageStarted: false}, nil // the no-backfill law: no project-wide pass
}

// upsertDefectCustomTx installs one defect's pattern pair as its
// tier-0 custom (the deprecated per-defect endpoint's translation, and
// the merge broaden's core): exactly-one-or-create semantics — several
// customs targeting one defect is the project-level surface's business
// (the honest 409 refuses to guess which row "the" pattern is). The
// gate sets (replace custom); the synchronous narrowing/absorb pass
// runs over the defect's own occurrences.
func (s *Service) upsertDefectCustomTx(ctx context.Context, tx *sql.Tx, seq *ids.EventSequencer,
	actor string, d *Defect, messageRe, traceRe string) (customEditApplied, error) {
	out := customEditApplied{}
	ids_, err := s.defectCustomIDsTx(ctx, tx, d.ProjectID, d.ID)
	if err != nil {
		return out, err
	}
	now := nowMillis()
	if len(ids_) > 1 {
		return out, conflict("defect %s has %d custom patterns targeting it — edit them at /projects/%s/custom-patterns (the per-defect verb manages exactly one)",
			d.ID, len(ids_), d.ProjectID)
	}
	if len(ids_) == 1 {
		pid := ids_[0]
		// the no-op gate: an identical pair changes nothing.
		var curMsg, curTrace string
		if err := tx.QueryRowContext(ctx, s.db.Rebind(
			`SELECT message_re, trace_re FROM custom_patterns WHERE id = ?`), pid).Scan(&curMsg, &curTrace); err != nil {
			return out, fmt.Errorf("load custom pattern: %w", err)
		}
		if curMsg == messageRe && curTrace == traceRe {
			return out, nil
		}
		if dup, derr := s.dupActivePatternTx(ctx, tx, d.ProjectID, messageRe, traceRe, pid); derr != nil {
			return out, derr
		} else if dup != "" {
			return out, conflict("an active custom pattern with this regex pair already exists (%s)", dup)
		}
		// THE LOCK ORDER (fix-triage-followups, design 1.2): the defect's
		// row — the one this branch writes below (the gate, the narrowing) —
		// before the pattern row, the live attach's own order.
		if err := s.lockDefectRowsTx(ctx, tx, d.ID); err != nil {
			return out, err
		}
		// under the savepoint (design 5, R2): a lost race for the pair is
		// the dedup 409 on both engines, the transaction still usable
		conflictErr, werr := s.patternRowWriteTx(ctx, tx, d.ProjectID, messageRe, traceRe, pid, func() error {
			_, ierr := tx.ExecContext(ctx, s.db.Rebind(
				`UPDATE custom_patterns SET message_re = ?, trace_re = ?, mode = 'replace', updated_at = ? WHERE id = ?`),
				messageRe, traceRe, now, pid)
			return ierr
		})
		if conflictErr != nil {
			return out, conflictErr
		}
		if werr != nil {
			return out, fmt.Errorf("update custom pattern: %w", werr)
		}
		// REVIEW FIX 9: the delegated PUT is REPLACE by law ("the pair
		// REPLACES the defect's computed fingerprint exactly as before") —
		// a supplement-only custom managed through the verb must not keep
		// its mode (the replace gate below would set on a defect whose only
		// router is a supplement, and the matcher would suppress a computed
		// shape nobody abandoned). The UPDATE above flips the row to
		// replace; the gate and the narrowing are then the honest pair.
		// THE GATE BEFORE THE RE-MATCH (the old save's ordering law): the
		// override ruling releases the defect's suggest-role claims BEFORE
		// the narrowed occurrences re-enter matching — otherwise tier 1b's
		// message claim recaptures the split and the fresh suggestion
		// carries a candidate the override meant to abandon.
		gateReleased, gerr := s.setOverrideGateTx(ctx, tx, seq, actor, d.ProjectID, d.ID, true, pid)
		if gerr != nil {
			return out, gerr
		}
		out, err = s.applyCustomNarrowingTx(ctx, tx, seq, d, messageRe, traceRe, true, actor)
		out.released += gateReleased
		if err != nil {
			return out, err
		}
		return out, nil
	}
	// create (the deprecated verb never carried a breadth confirm: the
	// defect's own world is the preview the editor already showed).
	if dup, derr := s.dupActivePatternTx(ctx, tx, d.ProjectID, messageRe, traceRe, ""); derr != nil {
		return out, derr
	} else if dup != "" {
		return out, conflict("an active custom pattern with this regex pair already exists (%s)", dup)
	}
	pid := model.NewID(model.PrefixPattern)
	// under the savepoint (design 5, R2): a lost race for the pair is the
	// dedup 409 on both engines, the transaction still usable
	conflictErr, werr := s.patternRowWriteTx(ctx, tx, d.ProjectID, messageRe, traceRe, "", func() error {
		_, ierr := tx.ExecContext(ctx, s.db.Rebind(
			`INSERT INTO custom_patterns (id, project_id, message_re, trace_re, target_defect_id,
		     priority, mode, auto_merge, created_by, created_at, updated_at, active)
		 VALUES (?, ?, ?, ?, ?, 0, 'replace', 1, ?, ?, ?, 1)`),
			pid, d.ProjectID, messageRe, traceRe, d.ID, actor, now, now)
		return ierr
	})
	if conflictErr != nil {
		return out, conflictErr
	}
	if werr != nil {
		return out, fmt.Errorf("create custom pattern: %w", werr)
	}
	if err := emit(ctx, tx, s.db.Rebind, seq, EventDefectUpdated, d.ProjectID, "", actor, map[string]any{
		"defectId": d.ID, "change": "pattern-override", "matchSource": MatchOverride,
	}); err != nil {
		return out, err
	}
	// the gate before the re-match (the update branch's law, verbatim)
	gateReleased, gerr := s.setOverrideGateTx(ctx, tx, seq, actor, d.ProjectID, d.ID, true, pid)
	if gerr != nil {
		return out, gerr
	}
	out, err = s.applyCustomNarrowingTx(ctx, tx, seq, d, messageRe, traceRe, true, actor)
	out.released += gateReleased
	if err != nil {
		return out, err
	}
	return out, nil
}

// defectCustomIDsTx answers the ids of the active customs targeting a
// defect.
func (s *Service) defectCustomIDsTx(ctx context.Context, tx *sql.Tx, project, defectID string) ([]string, error) {
	rows, err := tx.QueryContext(ctx, s.db.Rebind(
		`SELECT id FROM custom_patterns WHERE project_id = ? AND target_defect_id = ? AND active = 1`),
		project, defectID)
	if err != nil {
		return nil, fmt.Errorf("load defect customs: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// ClearPatternOverride is the DEPRECATED per-defect endpoint's
// delegate (DELETE /defects/{id}/pattern): every active custom
// targeting the defect is deleted WITH its release semantics — the
// occurrences the patterns routed detach and re-resolve through the
// ladder, their shape claims release, and the no-resurrection gate
// clears when no other active replace custom targets the defect
// (computed fingerprint matching resumes).
func (s *Service) ClearPatternOverride(ctx context.Context, actor, project, defectID, note string) (out *Defect, err error) {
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
	d, err := s.defectTxVis(ctx, tx, project, defectID)
	if err != nil {
		return nil, err
	}
	if d.MatchSource != MatchOverride {
		return nil, conflict("defect %s has no pattern override (match_source %s)", defectID, d.MatchSource)
	}
	pids, err := s.defectCustomIDsTx(ctx, tx, project, defectID)
	if err != nil {
		return nil, err
	}
	// THE LOCK ORDER (fix-triage-followups, design 1.2): the defect's row,
	// once, before the first delete — the release and the gate's clear
	// below write it — ahead of every pattern row, the live attach's order.
	if err := s.lockDefectRowsTx(ctx, tx, defectID); err != nil {
		return nil, err
	}
	detached, released := 0, 0
	for _, pid := range pids {
		row, perr := s.customPatternTx(ctx, tx, project, pid)
		if perr != nil {
			return nil, perr
		}
		if _, derr := tx.ExecContext(ctx, s.db.Rebind(
			`DELETE FROM custom_patterns WHERE id = ? AND project_id = ?`), pid, project); derr != nil {
			return nil, fmt.Errorf("delete custom pattern: %w", derr)
		}
		applied, rerr := s.releaseCustomTx(ctx, tx, seq, actor, row)
		if rerr != nil {
			return nil, rerr
		}
		detached += applied.detached
		released += applied.released
	}
	// No customs target it anymore: the gate clears outright.
	if _, err := s.setOverrideGateTx(ctx, tx, seq, actor, project, defectID, false, ""); err != nil {
		return nil, err
	}
	if note == "" {
		note = "pattern override cleared; computed fingerprint matching restored"
	}
	if err := triageRow(ctx, tx, s.db.Rebind, project, defectID, "", actor, note); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	done()
	ctx = caller // the row after the commit and the reload ride the caller's context (B1)
	s.auditf(ctx, actor, "defect.pattern_override.clear", "defect:"+d.ID,
		map[string]any{"matchSource": MatchOverride}, map[string]any{
			"matchSource": MatchComputed, "detached": detached, "released": released})
	return s.defectById(ctx, project, defectID)
}

// defectById loads one defect by id (read pool, post-commit refresh),
// with the pattern view populated (the delegated per-defect endpoints'
// returns carry it — the retired columns' API shape, sourced from the
// top active replace custom).
func (s *Service) defectById(ctx context.Context, project, id string) (*Defect, error) {
	d, err := scanDefect(s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT `+defectCols+` FROM defects WHERE project_id = ? AND id = ?`), project, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, notFound("defect", id)
	}
	if err != nil {
		return nil, fmt.Errorf("load defect: %w", err)
	}
	if po, perr := s.patternOverrideOf(ctx, s.db.Read, project, d.ID); perr == nil {
		d.PatternOverride = po
	}
	return d, nil
}
