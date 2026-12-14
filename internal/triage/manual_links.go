package triage

// manual_links.go — the manual secondary defect links (openspec
// add-custom-patterns §7, the owner's multi-defect ruling verbatim:
// "It should ne possible to have two defects for one test, or not? I
// thinking a bit more generic, more like categories. But multiple
// defects seem realistic?" — RULED: a SECOND defect on a result BY
// HAND while automatic matching keeps choosing one).
//
// The verbs: POST /results/{id}/defects + DELETE
// /results/{id}/defects/{defect} (triage role, audited). The frozen
// first-match stamp (test_results.defect_id) is never rewritten; the
// PRIMARY is read from the link kind (the match row); manual links are
// evidence — occurrence recounts and verify evidence count match rows
// only, tree grouping picks the primary, and re-triage moves only the
// match link (manual and custom links SURVIVE).

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/burgdev/testorama/internal/ids"
)

// ResultDefectLink is one result-to-defect link row (the result
// detail's defect section read).
type ResultDefectLink struct {
	DefectID  string `json:"defectId"`
	Title     string `json:"title"`
	State     string `json:"state"`
	Kind      string `json:"kind"` // match | manual | custom
	CreatedAt int64  `json:"createdAt"`
}

// resultLinkInput loads one result's triage-relevant fields (the
// manual verbs' gate): the honest 404 on a missing, hidden or
// foreign-project result, exactly the seam every replay path carries.
func (s *Service) resultLinkInput(ctx context.Context, q queryer, project, resultID string) (matchInput, error) {
	var in matchInput
	err := q.QueryRowContext(ctx, s.db.Rebind(
		`SELECT r.testrun_id, r.case_id, r.status, r.message, r.trace, COALESCE(r.stable_key,''), r.created_at
		 FROM test_results r
		 WHERE r.id = ? AND r.project_id = ? AND r.hidden = 0
		   AND NOT EXISTS (SELECT 1 FROM testruns lh WHERE lh.id = r.testrun_id AND lh.hidden = 1)`),
		resultID, project).Scan(&in.testRunID, &in.caseID, &in.status, &in.message, &in.trace, &in.stableKey, &in.resultCreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return in, notFound("result", resultID)
	}
	if err != nil {
		return in, fmt.Errorf("load result: %w", err)
	}
	in.project = project
	in.resultID = resultID
	return in, nil
}

// AttachResultDefect is the manual secondary verb: link a defect to a
// result by hand (kind 'manual'). Idempotent on the (defect, result)
// PK — a pair that already holds its match link is a no-op (the
// primary already says it), a manual replay writes nothing. The case
// link rides the write (the evidence surface the case view reads).
// Audited (triage role at the route).
func (s *Service) AttachResultDefect(ctx context.Context, actor, project, resultID, defectID, note string) (*ResultDefectLink, error) {
	in, err := s.resultLinkInput(ctx, s.db.Read, project, resultID)
	if err != nil {
		return nil, err
	}
	// The defect gate: project scope + the standing boundary (the same
	// honest 404 every triage write carries).
	if _, _, _, _, _, err := s.GetDefect(ctx, project, defectID); err != nil {
		return nil, err
	}
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	seq := ids.NewEventSequencer()
	d, err := s.defectTx(ctx, tx, project, defectID)
	if err != nil {
		return nil, err
	}
	wrote, err := s.writeManualLinkTx(ctx, tx, seq, d, in, actor)
	if err != nil {
		return nil, err
	}
	if note == "" {
		note = "manual defect link added to result " + resultID
	}
	if err := triageRow(ctx, tx, s.db.Rebind, project, d.ID, "", actor, note); err != nil {
		return nil, err
	}
	if err := emit(ctx, tx, s.db.Rebind, seq, EventDefectUpdated, project, "", actor, map[string]any{
		"defectId": d.ID, "change": "manual-link", "resultId": resultID, "wrote": wrote,
	}); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	s.auditf(ctx, actor, "result.defect.attach", "result:"+resultID, nil, map[string]any{
		"defectId": defectID, "kind": LinkManual, "wrote": wrote,
	})
	return &ResultDefectLink{DefectID: d.ID, Title: d.Title, State: d.State, Kind: LinkManual, CreatedAt: nowMillis()}, nil
}

// DetachResultDefect removes a result's manual (or custom-evidence)
// link. The MATCH row is automation's — the honest 409 names the move
// path (re-triage or the pattern clear owns the primary).
func (s *Service) DetachResultDefect(ctx context.Context, actor, project, resultID, defectID, note string) error {
	if _, err := s.resultLinkInput(ctx, s.db.Read, project, resultID); err != nil {
		return err
	}
	if _, _, _, _, _, err := s.GetDefect(ctx, project, defectID); err != nil {
		return err
	}
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var kind string
	err = tx.QueryRowContext(ctx, s.db.Rebind(
		`SELECT link_kind FROM defect_occurrences WHERE result_id = ? AND defect_id = ?`),
		resultID, defectID).Scan(&kind)
	if errors.Is(err, sql.ErrNoRows) {
		return notFound("result defect link", defectID)
	}
	if err != nil {
		return fmt.Errorf("load result defect link: %w", err)
	}
	if kind == LinkMatch {
		return conflict("defect %s holds the MATCH link of result %s (the primary is automation's: move it with re-triage or the pattern clear, not the manual verb)", defectID, resultID)
	}
	if _, err := tx.ExecContext(ctx, s.db.Rebind(
		`DELETE FROM defect_occurrences WHERE result_id = ? AND defect_id = ? AND link_kind <> 'match'`),
		resultID, defectID); err != nil {
		return fmt.Errorf("detach result defect link: %w", err)
	}
	if note == "" {
		note = "manual defect link removed from result " + resultID
	}
	if err := triageRow(ctx, tx, s.db.Rebind, project, defectID, "", actor, note); err != nil {
		return err
	}
	seq := ids.NewEventSequencer()
	if err := emit(ctx, tx, s.db.Rebind, seq, EventDefectUpdated, project, "", actor, map[string]any{
		"defectId": defectID, "change": "manual-unlink", "resultId": resultID,
	}); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	s.auditf(ctx, actor, "result.defect.detach", "result:"+resultID, map[string]any{
		"defectId": defectID, "kind": kind}, nil)
	return nil
}

// ListResultDefects answers a result's defect links (the primary
// first, then the evidence rows) — the result detail's defect section.
func (s *Service) ListResultDefects(ctx context.Context, project, resultID string) ([]ResultDefectLink, error) {
	if _, err := s.resultLinkInput(ctx, s.db.Read, project, resultID); err != nil {
		return nil, err
	}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT o.defect_id, COALESCE(d.title,''), COALESCE(d.state,''), o.link_kind, o.created_at
		 FROM defect_occurrences o JOIN defects d ON d.id = o.defect_id
		 WHERE o.result_id = ?
		 ORDER BY CASE WHEN o.link_kind = 'match' THEN 0 ELSE 1 END, o.created_at, o.defect_id`),
		resultID)
	if err != nil {
		return nil, fmt.Errorf("list result defect links: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := []ResultDefectLink{}
	for rows.Next() {
		var l ResultDefectLink
		if err := rows.Scan(&l.DefectID, &l.Title, &l.State, &l.Kind, &l.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}
