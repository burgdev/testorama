package triage

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/burgdev/testorama/internal/ids"
)

// The verified paths (spec 12, normative):
//
//  1. Explicit links — every linked case has a green (passed) run AFTER
//     fixed_at → auto-verified. For fingerprint defects without explicit
//     links, the cases seen in occurrences count as the linked set (that
//     is what the fingerprint attached).
//  2. Scope-only defects (no case links, no occurrences) — no
//     scope-matching failure for verify_window (default 7 d) after
//     fixed_at → auto-verified.
//  3. Manual verify/void always allowed (Transition).
//
// `verified` is testorama-only — no tracker can say it (spec 12 data
// ownership).

// SweepVerified promotes fixed defects whose verified conditions hold.
// Returns the promoted ids (for events/tests). Runs inside the consumer's
// sweep loop; each promotion is its own transaction.
//
// Scale: linked defects evaluate per-defect over indexed lookups; the
// scope-only path shares ONE bounded candidate scan per sweep per project
// (newest 5000 failures since the earliest fixed_at among that project's
// candidates) instead of one scan per defect. The shared newest-5000
// window is a superset of every per-defect newest-5000 sub-window, so
// per-defect results are unchanged.
func (s *Service) SweepVerified(ctx context.Context) ([]string, error) {
	rows, err := s.db.Read.QueryContext(ctx,
		`SELECT id, project_id, COALESCE(fixed_at, 0) FROM defects WHERE state = 'fixed'`)
	if err != nil {
		return nil, fmt.Errorf("verify sweep select: %w", err)
	}
	type cand struct{ id, project string }
	fixedAt := map[string]int64{}
	var linkedCands, scopeCands []cand
	for rows.Next() {
		var c cand
		var at int64
		if err := rows.Scan(&c.id, &c.project, &at); err != nil {
			rows.Close()
			return nil, err
		}
		if at <= 0 {
			continue
		}
		evidence, err := s.hasCaseEvidence(ctx, c.id)
		if err != nil {
			s.log.Warn("verify check failed", "defect", c.id, "err", err.Error())
			continue
		}
		fixedAt[c.id] = at
		if evidence {
			linkedCands = append(linkedCands, c)
		} else {
			scopeCands = append(scopeCands, c)
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	var verified []string
	// Path 1: explicit links (or occurrence cases for fingerprint
	// defects) — every case green after fixed_at.
	for _, c := range linkedCands {
		ok, err := s.linkedCasesGreenHolds(ctx, c.id, fixedAt[c.id])
		if err != nil {
			s.log.Warn("verify check failed", "defect", c.id, "err", err.Error())
			continue
		}
		if !ok {
			continue
		}
		promoted, perr := s.promoteVerified(ctx, c.project, c.id, "all linked cases green after fixed_at")
		if perr != nil {
			return verified, perr
		}
		if promoted {
			verified = append(verified, c.id)
		}
	}

	// Path 2: scope-only — quiet for the verify window. One shared
	// candidate scan per project per sweep, not one per defect.
	var inWindow []cand
	for _, c := range scopeCands {
		if nowMillis()-fixedAt[c.id] < s.cfg.VerifyWindow.Milliseconds() {
			continue
		}
		inWindow = append(inWindow, c)
	}
	if len(inWindow) == 0 {
		return verified, nil
	}
	ids := make([]string, len(inWindow))
	for i, c := range inWindow {
		ids[i] = c.id
	}
	scopesByDefect, err := s.scopesByDefect(ctx, ids)
	if err != nil {
		return verified, err
	}
	byProject := map[string][]cand{}
	for _, c := range inWindow {
		byProject[c.project] = append(byProject[c.project], c)
	}
	for project, cs := range byProject {
		earliest := fixedAt[cs[0].id]
		for _, c := range cs[1:] {
			if fixedAt[c.id] < earliest {
				earliest = fixedAt[c.id]
			}
		}
		candidates, cerr := s.scopeFailureCandidates(ctx, project, earliest)
		if cerr != nil {
			s.log.Warn("verify sweep candidate scan failed", "project", project, "err", cerr.Error())
			continue
		}
		for _, c := range cs {
			scopes := scopesByDefect[c.id]
			if len(scopes) == 0 {
				// no links, no occurrences, no scopes: nothing ties this
				// defect to any failure — quiet window is the only rule.
				promoted, perr := s.promoteVerified(ctx, c.project, c.id, "no ties to any failure — quiet window")
				if perr != nil {
					return verified, perr
				}
				if promoted {
					verified = append(verified, c.id)
				}
				continue
			}
			if s.scopeCandidatesMatch(ctx, project, scopes, candidates, fixedAt[c.id]) {
				continue
			}
			promoted, perr := s.promoteVerified(ctx, c.project, c.id, "no scope-matching failure for the verify window")
			if perr != nil {
				return verified, perr
			}
			if promoted {
				verified = append(verified, c.id)
			}
		}
	}
	return verified, nil
}

// promoteVerified applies one verified transition in its own transaction
// (false = raced with a state change, not an error).
func (s *Service) promoteVerified(ctx context.Context, project, id, reason string) (bool, error) {
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback() }()
	d, err := s.defectTx(ctx, tx, project, id)
	if err != nil {
		return false, err
	}
	if d.State != StateFixed { // raced with a reopen/other transition
		return false, nil
	}
	seq := ids.NewEventSequencer()
	if err := s.transitionTx(ctx, tx, seq, d, StateVerified, ActorSystem,
		"auto-verified: "+reason, true); err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}

// hasCaseEvidence reports whether a defect has explicit links or attached
// occurrence cases (the path-1 linked set).
func (s *Service) hasCaseEvidence(ctx context.Context, defectID string) (bool, error) {
	var n int64
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT (SELECT COUNT(*) FROM defect_links WHERE defect_id = ?)
			 + (SELECT COUNT(DISTINCT case_id) FROM defect_occurrences WHERE defect_id = ?)`),
		defectID, defectID).Scan(&n); err != nil {
		return false, err
	}
	return n > 0, nil
}

// linkedCasesGreenHolds: every linked/seen case has a passed result at or
// after fixedAt.
func (s *Service) linkedCasesGreenHolds(ctx context.Context, defectID string, fixedAt int64) (bool, error) {
	var notGreen int64
	q := `SELECT COUNT(*) FROM (
		SELECT dl.case_id FROM defect_links dl WHERE dl.defect_id = ?
		UNION
		SELECT o.case_id FROM defect_occurrences o WHERE o.defect_id = ?) c
		WHERE NOT EXISTS (SELECT 1 FROM test_results tr
			WHERE tr.case_id = c.case_id AND tr.status = 'passed' AND tr.created_at >= ?)`
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(q), defectID, defectID, fixedAt).Scan(&notGreen); err != nil {
		return false, err
	}
	return notGreen == 0, nil
}

// scopeFailureCandidates is the ONE shared bounded scan per sweep: the
// newest failed/broken results of a project since `since` (heavy
// projects: the 5000 cap keeps the sweep bounded; linked defects take
// path 1 above and never touch this scan).
type scopeCandidate struct {
	id, testRun, caseID string
	createdAt           int64
}

func (s *Service) scopeFailureCandidates(ctx context.Context, project string, since int64) ([]scopeCandidate, error) {
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT r.id, r.testrun_id, r.case_id, r.created_at FROM test_results r
		 WHERE r.project_id = ? AND r.status IN ('failed','broken') AND r.created_at >= ? AND r.hidden = 0
		 ORDER BY r.created_at DESC LIMIT 5000`), project, since)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []scopeCandidate
	for rows.Next() {
		var r scopeCandidate
		if err := rows.Scan(&r.id, &r.testRun, &r.caseID, &r.createdAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// scopesByDefect loads scope rules for many defects in chunked IN queries
// (the sweep's scope-only batch, one read instead of N).
func (s *Service) scopesByDefect(ctx context.Context, defectIDs []string) (map[string][]*DefectScope, error) {
	out := map[string][]*DefectScope{}
	for len(defectIDs) > 0 {
		chunk := defectIDs
		if len(chunk) > 500 {
			chunk = chunk[:500]
		}
		defectIDs = defectIDs[len(chunk):]
		qs := strings.Repeat("?,", len(chunk))
		args := make([]any, len(chunk))
		for i, id := range chunk {
			args[i] = id
		}
		rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
			`SELECT defect_id, id, scope_type, scope_value FROM defect_scopes
			 WHERE defect_id IN (`+qs[:len(qs)-1]+`) ORDER BY id`), args...)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var defectID string
			var sc DefectScope
			if err := rows.Scan(&defectID, &sc.ID, &sc.ScopeType, &sc.ScopeValue); err != nil {
				rows.Close()
				return nil, err
			}
			sc.DefectID = defectID
			out[defectID] = append(out[defectID], &sc)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return nil, err
		}
		rows.Close()
	}
	return out, nil
}

// scopeCandidatesMatch reports whether any candidate failure at or after
// `since` matches any scope (per-defect window inside the shared scan).
// Project scope short-circuits: any failure in that project matches.
func (s *Service) scopeCandidatesMatch(ctx context.Context, project string, scopes []*DefectScope, candidates []scopeCandidate, since int64) bool {
	for _, sc := range scopes {
		if sc.ScopeType == ScopeProject && sc.ScopeValue == project {
			for _, r := range candidates {
				if r.createdAt >= since {
					return true
				}
			}
			return false
		}
	}
	testRunProps := map[string]map[string]string{}
	for _, r := range candidates {
		if r.createdAt < since {
			continue
		}
		for _, sc := range scopes {
			switch sc.ScopeType {
			case ScopeLabel:
				if labelMatchesResult(ctx, s.db.Read, s.db.Rebind, sc.ScopeValue, r.id) {
					return true
				}
			case ScopeRSQL:
				props, ok := testRunProps[r.testRun]
				if !ok {
					props = loadTestRunProps(ctx, s.db.Read, s.db.Rebind, r.testRun)
					testRunProps[r.testRun] = props
				}
				okMatch, err := MatchProps(sc.ScopeValue, props)
				if err == nil && okMatch {
					return true
				}
			}
		}
	}
	return false
}

// labelMatchesResult: scope value is "name" (any value) or "name=value".
func labelMatchesResult(ctx context.Context, q queryer, rebind func(string) string, scopeVal, resultID string) bool {
	name, want := scopeVal, ""
	if i := strings.IndexByte(scopeVal, '='); i >= 0 {
		name, want = scopeVal[:i], scopeVal[i+1:]
	}
	var one int
	if err := q.QueryRowContext(ctx, rebind(
		`SELECT 1 FROM test_labels WHERE result_id = ? AND name = ? AND (? = '' OR value = ?) LIMIT 1`),
		resultID, name, want, want).Scan(&one); err != nil {
		return false
	}
	return true
}

type queryer interface {
	QueryContext(ctx context.Context, q string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, q string, args ...any) *sql.Row
}

// loadTestRunProps reads one testRun's properties (last source wins per
// key — same read shape as the query layer's testRun detail).
// TestRunProps reads one testRun's properties (last source wins per key —
// same read shape as the query layer's testRun detail). Exported for the
// prefill handler.
func TestRunProps(ctx context.Context, dbq queryer, rebind func(string) string, testRunID string) map[string]string {
	return loadTestRunProps(ctx, dbq, rebind, testRunID)
}

func loadTestRunProps(ctx context.Context, dbq queryer, rebind func(string) string, testRunID string) map[string]string {
	props := map[string]string{}
	rows, err := dbq.QueryContext(ctx, rebind(
		`SELECT key, value FROM testrun_properties WHERE testrun_id = ? ORDER BY key, source`), testRunID)
	if err != nil {
		return props
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err == nil {
			props[k] = v
		}
	}
	return props
}
