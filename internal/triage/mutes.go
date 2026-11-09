package triage

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/burgdev/testorama/internal/ids"
)

// Mutes (spec 12: reason + expiry, manual + defect-driven). A mute row IS
// the active suppression: lifting deletes the row - the query layer's
// `muted` case-view expression reads (case_id, until) only, so deletion
// is the one zero-coupling lift that composes with existing case views.
// Lift history lives in the triage action log + audit rows.

func scanMute(sc interface{ Scan(...any) error }) (*Mute, error) {
	var m Mute
	var until sql.NullInt64
	if err := sc.Scan(&m.ID, &m.ProjectID, &m.CaseID, &m.CaseName, &m.Scope, &m.Reason,
		&until, &m.DefectID, &m.CreatedBy, &m.CreatedAt); err != nil {
		return nil, err
	}
	if until.Valid {
		v := until.Int64
		m.Until = &v
	}
	return &m, nil
}

// muteListTie is the mutes LIST-plane's run-linkage expression (INV-2A,
// add-invariants-fixes): the same boundary shape the write plane's
// caseTie composes (service.go — a case is inside the caller's boundary
// iff one of its results' runs is), naming the LIST query's `c` alias of
// test_cases so it serves as an AND-able predicate beside the join.
const muteListTie = `(l.id IN (SELECT r.testrun_id FROM test_results r WHERE r.case_id = c.id))`

// ListMutes returns mutes by project; caseID filters to one case;
// active=true (default) keeps only unexpired rows. Paginated like the
// other list endpoints (limit/offset).
func (s *Service) ListMutes(ctx context.Context, project, caseID string, active bool, limit, offset int) ([]*Mute, int64, error) {
	where := []string{"m.project_id = ?"}
	args := []any{project}
	if caseID != "" {
		where = append(where, "m.case_id = ?")
		args = append(args, caseID)
	}
	if active {
		where = append(where, "(m.until IS NULL OR m.until > ?)")
		args = append(args, nowMillis())
	}
	// Standing boundary on the LIST plane (INV-2A, add-invariants-fixes):
	// the run-3 fix bounded the WRITE plane only (CreateMute's caseTie
	// pre-check — "a mute must never confirm an out-of-boundary case's
	// existence"), so the list handed a bounded viewer every hidden
	// case's mute rows: case ids, full names, reasons, creators. The same
	// visFragment seam the triage queue and defect reads compose bounds
	// the list (both the COUNT and the page query — a filtered page over
	// an unfiltered total would still leak the row count); no fragment =
	// no boundary (admin/instance legs see everything, as before).
	frag, vargs, aerr := s.visFragment(ctx, project, muteListTie)
	if aerr != nil {
		return nil, 0, aerr
	}
	if frag != "" {
		where = append(where, frag)
		args = append(args, vargs...)
	}
	w := strings.Join(where, " AND ")
	var total int64
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) FROM mutes m JOIN test_cases c ON c.id = m.case_id WHERE `+w), args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count mutes: %w", err)
	}
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT m.id, m.project_id, m.case_id, COALESCE(c.full_name,''), COALESCE(m.scope,''), m.reason,
		 m.until, COALESCE(m.defect_id,''), COALESCE(m.created_by,''), m.created_at
		 FROM mutes m JOIN test_cases c ON c.id = m.case_id
		 WHERE `+w+` ORDER BY m.created_at DESC, m.id LIMIT ? OFFSET ?`), append(args, limit, offset)...)
	if err != nil {
		return nil, 0, fmt.Errorf("list mutes: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []*Mute
	for rows.Next() {
		m, err := scanMute(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	if out == nil {
		out = []*Mute{}
	}
	return out, total, nil
}

// CreateMute is the manual path (one or many cases, reason + optional
// expiry unix-ms). defectId (add-defect-view-refactoring S0) ties the
// mute to a defect's lifetime: it rides the same lift path the
// consumer's auto-mutes use (fixed/verified/invalid lift it in
// liftDefectMutesTx) while an explicit until still expires it - the
// "Until fixed" chooser composes with dated expiries. A defect-driven
// mute is idempotent per (case, defect) - re-creating an existing one
// answers the existing row (201), never a duplicate.
func (s *Service) CreateMute(ctx context.Context, actor, project, reason, scope string, until *int64, caseIDs []string, defectID string) ([]*Mute, error) {
	if len(caseIDs) == 0 {
		return nil, badReq("caseIds must not be empty")
	}
	if len(caseIDs) > 500 {
		return nil, badReq("mute cap is 500 cases per call")
	}
	if strings.TrimSpace(reason) == "" {
		return nil, badReq("reason must not be empty (spec: mutes carry a reason)")
	}
	if until != nil && *until <= nowMillis() {
		return nil, badReq("until must be in the future (unix ms)")
	}
	// A defect-driven mute names a defect the CALLER can see: the same
	// gate every defect read carries (project scope + boundary), resolved
	// on the read plane BEFORE the tx - a foreign or invisible defect id
	// is the honest 404, never an oracle and never a mute that outlives
	// the caller's reach. A defect already past its lifetime states
	// (fixed/verified/invalid) refuses 409: the lift fires on the
	// TRANSITION (liftDefectMutesTx), so a mute minted against an
	// already-closed defect would never lift - a dated until is the
	// honest tool for those (documented in the OpenAPI MuteBody).
	if defectID != "" {
		d, _, _, _, _, err := s.GetDefect(ctx, project, defectID)
		if err != nil {
			return nil, err
		}
		switch d.State {
		case StateFixed, StateVerified, StateInvalid:
			return nil, conflict("defect %s is already %s: an until-fixed mute would never lift (the lift rides the transition) - mute with an explicit until instead", defectID, d.State)
		}
	}
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	// Write-plane boundary pre-check (run-3 fix): a case outside the
	// caller's standing boundary answers the same honest case-not-found
	// as a missing one - a mute must never confirm an out-of-boundary
	// case's existence or suppress its gate evaluation. Resolved on the
	// READ pool before the tx's queries run (the visFragment read must
	// not join the serialized write tx); no fragment = no boundary.
	frag, vargs, aerr := s.visFragment(ctx, project, caseTie)
	if aerr != nil {
		return nil, aerr
	}
	var created []*Mute
	for _, caseID := range caseIDs {
		if frag != "" {
			var one int
			q := `SELECT 1 FROM test_cases WHERE id = ? AND project_id = ? AND ` + frag
			args := append([]any{caseID, project}, vargs...)
			if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(q), args...).Scan(&one); err != nil {
				if err == sql.ErrNoRows {
					return nil, notFound("case", caseID)
				}
				return nil, err
			}
		}
		var exists bool
		if err := tx.QueryRowContext(ctx, s.db.Rebind(`SELECT 1 FROM test_cases WHERE id = ? AND project_id = ?`), caseID, project).Scan(&exists); err != nil {
			if err == sql.ErrNoRows {
				return nil, notFound("case", caseID)
			}
			return nil, err
		}
		m := &Mute{ID: ids.New(), ProjectID: project, CaseID: caseID, Scope: scope,
			Reason: reason, Until: until, DefectID: defectID, CreatedBy: actor, CreatedAt: nowMillis()}
		res, err := tx.ExecContext(ctx, s.db.Rebind(`INSERT INTO mutes (id, project_id, case_id, scope, reason, until, defect_id, created_by, created_at)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
			 ON CONFLICT DO NOTHING`),
			m.ID, m.ProjectID, m.CaseID, m.Scope, m.Reason, nullableInt(m.Until), m.DefectID, m.CreatedBy, m.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("create mute: %w", err)
		}
		if n, _ := res.RowsAffected(); n == 0 && defectID != "" {
			// The (case_id, defect_id) unique index already holds this
			// defect-driven mute: answer the existing row (idempotent
			// create - the checklist's re-POST is harmless), mirroring
			// muteCaseForDefectTx's ON CONFLICT posture.
			existing, gerr := scanMute(tx.QueryRowContext(ctx, s.db.Rebind(`SELECT m.id, m.project_id, m.case_id, COALESCE(c.full_name,''), COALESCE(m.scope,''), m.reason,
				 m.until, COALESCE(m.defect_id,''), COALESCE(m.created_by,''), m.created_at
				 FROM mutes m JOIN test_cases c ON c.id = m.case_id
				 WHERE m.project_id = ? AND m.case_id = ? AND m.defect_id = ?`),
				project, caseID, defectID))
			if gerr != nil {
				return nil, fmt.Errorf("load existing defect mute: %w", gerr)
			}
			created = append(created, existing)
			continue
		}
		if err := triageRow(tx, s.db.Rebind, project, "", "", actor, "mute case "+caseID+": "+reason+
			map[bool]string{true: " (defect " + defectID + ")", false: ""}[defectID != ""]); err != nil {
			return nil, err
		}
		created = append(created, m)
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	s.auditf(ctx, actor, "mute.create", "mutes", nil, map[string]any{
		"cases": len(caseIDs), "reason": reason, "defectId": defectID})
	return created, nil
}

// LiftMute removes one mute (manual lift).
func (s *Service) LiftMute(ctx context.Context, actor, project, id string) error {
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var caseID string
	err = tx.QueryRowContext(ctx, s.db.Rebind(`SELECT case_id FROM mutes WHERE id = ? AND project_id = ?`), id, project).Scan(&caseID)
	if err == sql.ErrNoRows {
		return notFound("mute", id)
	}
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, s.db.Rebind(`DELETE FROM mutes WHERE id = ?`), id); err != nil {
		return err
	}
	if err := triageRow(tx, s.db.Rebind, project, "", "", actor, "lift mute "+id); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	s.auditf(ctx, actor, "mute.lift", "mute:"+id, caseID, nil)
	return nil
}

// muteCaseForDefectTx creates a defect-driven mute for one case. The
// (case_id, defect_id) unique index (migration 00006) plus ON CONFLICT DO
// NOTHING make it idempotent even under a dual-consumer race - two
// consumers replaying the same event cannot mint duplicate mute rows
// (no expiry - lifetime is the defect's: lifted on fixed/invalid/verified).
func (s *Service) muteCaseForDefectTx(ctx context.Context, tx *sql.Tx, project, defectID, caseID, actor string) error {
	if !s.cfg.AutoMuteKnown {
		return nil
	}
	reason := "defect " + defectID + " known (auto-mute)"
	if _, err := tx.ExecContext(ctx, s.db.Rebind(`INSERT INTO mutes (id, project_id, case_id, scope, reason, until, defect_id, created_by, created_at)
		 VALUES (?, ?, ?, '', ?, NULL, ?, ?, ?)
		 ON CONFLICT DO NOTHING`),
		ids.New(), project, caseID, reason, defectID, actor, nowMillis()); err != nil {
		return fmt.Errorf("defect mute: %w", err)
	}
	return nil
}

// liftDefectMutesTx deletes every mute a defect drove (fixed/invalid/
// verified), writing one triage action row per lifted mute (lift history).
func liftDefectMutesTx(ctx context.Context, tx *sql.Tx, rebind func(string) string, defectID, reason string) error {
	rows, err := tx.QueryContext(ctx, rebind(`SELECT id, project_id, case_id FROM mutes WHERE defect_id = ?`), defectID)
	if err != nil {
		return fmt.Errorf("lift defect mutes (%s): %w", reason, err)
	}
	type lifted struct{ id, project, caseID string }
	var all []lifted
	for rows.Next() {
		var l lifted
		if err := rows.Scan(&l.id, &l.project, &l.caseID); err != nil {
			rows.Close()
			return fmt.Errorf("lift defect mutes (%s): %w", reason, err)
		}
		all = append(all, l)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return fmt.Errorf("lift defect mutes (%s): %w", reason, err)
	}
	rows.Close()
	for _, l := range all {
		if _, err := tx.ExecContext(ctx, rebind(`DELETE FROM mutes WHERE id = ?`), l.id); err != nil {
			return fmt.Errorf("lift defect mutes (%s): %w", reason, err)
		}
		if err := triageRow(tx, rebind, l.project, defectID, "", ActorSystem,
			"mute lifted (case "+l.caseID+"): "+reason); err != nil {
			return fmt.Errorf("lift defect mutes (%s): %w", reason, err)
		}
	}
	return nil
}

// ExpireMutes is the consumer sweep's expiry pass: every expired mute is
// lifted (row deleted) WITH a triage action row recording the lift - the
// raw DELETE it replaces wrote no history at all.
func (s *Service) ExpireMutes(ctx context.Context) (int, error) {
	now := nowMillis()
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	rows, err := tx.QueryContext(ctx, s.db.Rebind(
		`SELECT id, project_id, case_id, reason FROM mutes WHERE until IS NOT NULL AND until <= ?`), now)
	if err != nil {
		return 0, fmt.Errorf("expire mutes: %w", err)
	}
	type exp struct{ id, project, caseID, reason string }
	var expired []exp
	for rows.Next() {
		var e exp
		if err := rows.Scan(&e.id, &e.project, &e.caseID, &e.reason); err != nil {
			rows.Close()
			return 0, err
		}
		expired = append(expired, e)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return 0, err
	}
	rows.Close()
	for _, e := range expired {
		if _, err := tx.ExecContext(ctx, s.db.Rebind(`DELETE FROM mutes WHERE id = ?`), e.id); err != nil {
			return 0, fmt.Errorf("expire mutes: %w", err)
		}
		if err := triageRow(tx, s.db.Rebind, e.project, "", "", ActorSystem,
			"mute expired (case "+e.caseID+"): "+boundText(e.reason, 200)); err != nil {
			return 0, fmt.Errorf("expire mutes: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	if n := len(expired); n > 0 {
		s.auditf(ctx, ActorSystem, "mute.expire", "mutes", nil, map[string]any{"count": n})
	}
	return len(expired), nil
}

func nullableInt(v *int64) any {
	if v == nil {
		return nil
	}
	return *v
}
