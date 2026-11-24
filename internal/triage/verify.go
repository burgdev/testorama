package triage

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/ids"
	"github.com/burgdev/testorama/internal/model"
)

// The verified paths (spec 12, normative, now POLICY-LAYERED - openspec
// add-resolution-policies): every fixed defect resolves a resolution
// policy at global > space (future) > project > per-defect override and
// the sweep applies it:
//
//   - manual      - never auto-verified; humans close.
//   - occurrence  - the default: N CONSECUTIVE non-occurrences verify
//     (linked defects: N runs whose latest attempt of every linked case
//     is green after fixed_at; scope defects: N scope-matching runs
//     with no fingerprint/override match), optionally bounded by
//     withinDays - the bound passing without N leaves the defect
//     fixed-unverified and SURFACES it in the triage queue (kind
//     "verify") for a human decision, never silently flips.
//   - quietWindow - the legacy rule (D days quiet), kept for
//     compatibility; a configured triage.yaml VerifyWindow maps here.
//
// `fixed_at` still anchors everything; the state machine and its
// written transitions are unchanged (history never rewrites). An
// occurrence after fixed_at resets the evidence - structurally: a
// recurring failure re-attaches and REOPENS the defect (attachTx), so
// the next fix starts a fresh fixed_at; the streaks below also stop at
// any red/flaky/incomplete run so a lagging attach can never verify on
// top of a failure it has not seen yet. A HUMAN re-open pins
// verify_exempt (the standing law): automation never fights the human.
//
// `verified` is testorama-only - no tracker can say it (spec 12 data
// ownership).

// verifyCandidate is one fixed defect the sweep is evaluating.
type verifyCandidate struct {
	id, project string
	fixedAt     int64
	exempt      bool
	eff         *EffectiveResolution
}

// isUniqueViolation reports a unique-constraint refusal (a raced mint
// is a mint - idempotence under sweep concurrency).
func isUniqueViolation(err error) bool {
	return err != nil && strings.Contains(err.Error(), "UNIQUE constraint")
}

// SweepVerified promotes fixed defects whose effective policy holds and
// surfaces withinDays-bound defections to the triage queue. Returns the
// promoted ids (for events/tests). Runs inside the consumer's sweep
// loop; each promotion and each surfacing is its own transaction.
//
// Scale: linked defects evaluate per-defect over indexed lookups; the
// quietWindow scope-only path shares ONE bounded candidate scan per
// sweep per project (newest 5000 failures since the earliest fixed_at
// among that project's candidates) instead of one scan per defect. The
// occurrence scope path walks runs (bounded by withinDays or the
// project's run volume since each fixed_at; per-defect indexed).
func (s *Service) SweepVerified(ctx context.Context) ([]string, error) {
	rows, err := s.db.Read.QueryContext(ctx,
		`SELECT id, project_id, COALESCE(fixed_at, 0), verify_exempt
		 FROM defects WHERE state = 'fixed'`)
	if err != nil {
		return nil, fmt.Errorf("verify sweep select: %w", err)
	}
	var cands []verifyCandidate
	for rows.Next() {
		var c verifyCandidate
		var exempt int
		if err := rows.Scan(&c.id, &c.project, &c.fixedAt, &exempt); err != nil {
			rows.Close()
			return nil, err
		}
		if c.fixedAt <= 0 {
			continue
		}
		eff, rerr := s.EffectiveResolutionPolicy(ctx, c.project, c.id)
		if rerr != nil {
			s.log.Warn("verify sweep: policy resolution failed", "defect", c.id, "err", rerr.Error())
			continue
		}
		c.eff = eff
		c.exempt = eff.Exempt
		cands = append(cands, c)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	var verified []string
	for _, c := range cands {
		switch c.eff.Policy.Mode {
		case ModeManual:
			// never auto-verify; the bound surfacing below still runs so
			// a bounded manual policy surfaces its defections.
		case ModeQuietWindow:
			if c.exempt {
				break
			}
			promoted, perr := s.sweepQuietWindow(ctx, c)
			if perr != nil {
				s.log.Warn("verify check failed", "defect", c.id, "err", perr.Error())
			}
			if promoted {
				verified = append(verified, c.id)
			}
		case ModeOccurrence:
			if !c.exempt {
				promoted, perr := s.sweepOccurrence(ctx, c)
				if perr != nil {
					s.log.Warn("verify check failed", "defect", c.id, "err", perr.Error())
				}
				if promoted {
					verified = append(verified, c.id)
					continue // verified: nothing left to surface
				}
			}
		}
		// The withinDays bound: passed without N → the defect STAYS
		// fixed-unverified and surfaces in the queue for a human
		// decision (exempt defects too - that IS the human decision).
		if cerr := s.surfaceBoundDefection(ctx, c); cerr != nil {
			s.log.Warn("verify sweep: surfacing failed", "defect", c.id, "err", cerr.Error())
		}
	}
	return verified, nil
}

// policyNote renders the policy snapshot for the verify transition's
// triage-row note (mode, N, source - the audit-trail law).
func policyNote(eff *EffectiveResolution) string {
	n := 0
	if eff.Policy.N != nil {
		n = *eff.Policy.N
	}
	return fmt.Sprintf("%s policy N=%d (source: %s)", eff.Policy.Mode, n, eff.Source)
}

// sweepQuietWindow applies the legacy rule under the resolved policy.
func (s *Service) sweepQuietWindow(ctx context.Context, c verifyCandidate) (bool, error) {
	window := s.cfg.VerifyWindow
	if c.eff.Policy.WithinDays != nil && *c.eff.Policy.WithinDays > 0 {
		window = durationOfDays(*c.eff.Policy.WithinDays)
	}
	evidence, err := s.hasCaseEvidence(ctx, c.id)
	if err != nil {
		return false, err
	}
	if evidence {
		ok, err := s.linkedCasesGreenHolds(ctx, c.id, c.fixedAt)
		if err != nil || !ok {
			return false, err
		}
		return s.promoteVerified(ctx, c.project, c.id,
			policyNote(c.eff)+": all linked cases green after fixed_at")
	}
	// Scope-only: quiet for the window. One shared candidate scan per
	// project per sweep, not one per defect.
	if nowMillis()-c.fixedAt < window.Milliseconds() {
		return false, nil
	}
	scopes, err := s.listScopes(ctx, c.id)
	if err != nil {
		return false, err
	}
	if len(scopes) == 0 {
		// no links, no occurrences, no scopes: nothing ties this defect
		// to any failure - the quiet window is the only rule.
		return s.promoteVerified(ctx, c.project, c.id,
			policyNote(c.eff)+": no ties to any failure - quiet window")
	}
	candidates, cerr := s.scopeFailureCandidates(ctx, c.project, c.fixedAt)
	if cerr != nil {
		return false, cerr
	}
	if s.scopeCandidatesMatch(ctx, c.project, scopes, candidates, c.fixedAt) {
		return false, nil
	}
	return s.promoteVerified(ctx, c.project, c.id,
		policyNote(c.eff)+": no scope-matching failure for the verify window")
}

// sweepOccurrence applies the occurrence rule: N consecutive
// non-occurrences after fixed_at.
func (s *Service) sweepOccurrence(ctx context.Context, c verifyCandidate) (bool, error) {
	n := DefaultResolutionN
	if c.eff.Policy.N != nil {
		n = *c.eff.Policy.N
	}
	evidence, err := s.hasCaseEvidence(ctx, c.id)
	if err != nil {
		return false, err
	}
	if evidence {
		streak, serr := s.linkedGreenStreak(ctx, c.id, c.fixedAt)
		if serr != nil {
			return false, serr
		}
		if streak < n {
			return false, nil
		}
		return s.promoteVerified(ctx, c.project, c.id,
			fmt.Sprintf("%s: linked cases green in %d consecutive runs after fixed_at", policyNote(c.eff), streak))
	}
	scopes, err := s.listScopes(ctx, c.id)
	if err != nil {
		return false, err
	}
	streak, serr := s.scopeCleanStreak(ctx, c.project, c.id, scopes, c.fixedAt)
	if serr != nil {
		return false, serr
	}
	if streak < n {
		return false, nil
	}
	return s.promoteVerified(ctx, c.project, c.id,
		fmt.Sprintf("%s: %d consecutive scope-matching runs without a fingerprint/override match", policyNote(c.eff), streak))
}

// surfaceBoundDefection mints the kind "verify" queue item when the
// withinDays bound passed without N. Idempotent per (defect, anchor):
// an open row suppresses re-minting, and a settled row at the same
// fixed_at stays settled (a re-fix moves the anchor and may surface
// again). Exempt and manual defects surface too - the human decision
// is the point.
func (s *Service) surfaceBoundDefection(ctx context.Context, c verifyCandidate) error {
	if c.eff.Policy.Mode != ModeOccurrence {
		return nil
	}
	if c.eff.Policy.WithinDays == nil || *c.eff.Policy.WithinDays <= 0 {
		return nil // unbounded: no defection to surface
	}
	if nowMillis()-c.fixedAt < durationOfDays(*c.eff.Policy.WithinDays).Milliseconds() {
		return nil // bound not reached yet
	}
	var one int
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT 1 FROM triage_suggestions
		 WHERE project_id = ? AND defect_id = ? AND kind = 'verify'
		   AND (state = 'open' OR (state IN ('confirmed','dismissed') AND anchor_at = ?))
		 LIMIT 1`), c.project, c.id, c.fixedAt).Scan(&one)
	if err == nil {
		return nil // already surfaced (or settled) on this anchor
	}
	if err != sql.ErrNoRows {
		return err
	}
	d, gerr := s.defectByID(ctx, c.project, c.id)
	if gerr != nil {
		return gerr
	}
	n := DefaultResolutionN
	if c.eff.Policy.N != nil {
		n = *c.eff.Policy.N
	}
	// the copy lands as a bound PARAMETER (the statement text is a
	// constant); building it before the call keeps that unambiguous
	message := fmt.Sprintf(
		"fixed %d days ago without %d consecutive green runs - needs a human decision (verify, reopen, or keep waiting)",
		*c.eff.Policy.WithinDays, n)
	now := nowMillis()
	_, werr := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`INSERT INTO triage_suggestions (id, project_id, kind, fingerprint, defect_id, case_id, result_id,
			 category, state, sample_status, sample_message, sample_trace, occurrences, first_seen_at,
			 last_seen_at, updated_at, anchor_at)
		 VALUES (?, ?, 'verify', '', ?, NULL, NULL, ?, 'open', 'fixed', ?, '', 1, ?, ?, ?, ?)`),
		model.NewID(model.PrefixSuggestion), c.project, c.id, d.Category, message,
		now, now, now, c.fixedAt)
	if werr != nil && !isUniqueViolation(werr) {
		return werr // a raced mint is a mint
	}
	return nil
}

// defectByID loads one defect's basics for surfacing copy.
func (s *Service) defectByID(ctx context.Context, project, id string) (*Defect, error) {
	row := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT `+defectCols+` FROM defects WHERE project_id = ? AND id = ?`), project, id)
	d, err := scanDefect(row)
	if err != nil {
		return nil, err
	}
	return d, nil
}

// durationOfDays converts days to a duration (min 1 day).
func durationOfDays(days int) time.Duration {
	if days < 1 {
		days = 1
	}
	return time.Duration(days) * 24 * time.Hour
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

// --- occurrence evidence: the linked-set green streak ---------------------------

// linkedGreenStreak counts the trailing CONSECUTIVE runs after fixedAt
// whose latest attempt of EVERY linked/seen case is green (passed, not
// flaky). A run exercising only part of the linked set is not evidence
// (no increment, no reset); any failed/broken/unknown attempt of a
// linked case stops the streak (THE LAW: consecutive, never
// cumulative - and structurally the failure would re-open the defect).
func (s *Service) linkedGreenStreak(ctx context.Context, defectID string, fixedAt int64) (int, error) {
	// The linked set: explicit links + attached occurrence cases (that
	// is what the fingerprint attached).
	linked, err := s.linkedCaseSet(ctx, defectID)
	if err != nil {
		return 0, err
	}
	if len(linked) == 0 {
		return 0, nil
	}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT r.testrun_id, r.case_id, r.status, r.flaky, r.flaky_hint, r.seq, t.created_at
		 FROM test_results r JOIN testruns t ON t.id = r.testrun_id
		 WHERE r.case_id IN (SELECT dl.case_id FROM defect_links dl WHERE dl.defect_id = ?
		     UNION SELECT o.case_id FROM defect_occurrences o WHERE o.defect_id = ? AND o.link_kind = 'match')
		   AND r.created_at >= ? AND t.created_at >= ? AND r.hidden = 0 AND t.hidden = 0
		 ORDER BY t.created_at, r.testrun_id, r.seq`),
		defectID, defectID, fixedAt, fixedAt)
	if err != nil {
		return 0, err
	}
	defer func() { _ = rows.Close() }()
	// caseAgg folds one case's attempts inside one run (rows arrive in
	// seq order): the latest attempt's status wins, any disagreement
	// between attempts or any flaky flag keeps the case ambiguous.
	type caseAgg struct {
		status    string
		seq       int64
		disagreed bool
		flaky     bool
	}
	type run struct {
		byCase map[string]caseAgg
	}
	runs := map[string]*run{}
	var order []string
	for rows.Next() {
		var testRun, caseID, status string
		var seq int64
		var flaky, flakyHint int
		if err := rows.Scan(&testRun, &caseID, &status, &flaky, &flakyHint, &seq, new(int64)); err != nil {
			return 0, err
		}
		r, ok := runs[testRun]
		if !ok {
			r = &run{byCase: map[string]caseAgg{}}
			runs[testRun] = r
			order = append(order, testRun)
		}
		agg, seen := r.byCase[caseID]
		if seen && agg.status != status {
			agg.disagreed = true
		}
		if flaky == 1 || flakyHint == 1 {
			agg.flaky = true
		}
		if !seen || seq >= agg.seq {
			agg.status, agg.seq = status, seq
		}
		r.byCase[caseID] = agg
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	// Walk NEWEST run first; count consecutive all-green verdicts.
	streak := 0
	for i := len(order) - 1; i >= 0; i-- {
		r := runs[order[i]]
		if len(r.byCase) < len(linked) {
			// REVIEW FIX: partial exercise is NEUTRAL (design.md:30) -
			// no increment, no reset. The old `break` ended the walk,
			// so a newest partial run zeroed the streak for defects whose
			// linked set is large but whose suites only exercise a subset.
			continue
		}
		anyRed, ambiguous := false, false
		for _, agg := range r.byCase {
			switch agg.status {
			case "failed", "broken", "unknown":
				anyRed = true
			}
			if agg.flaky || agg.disagreed {
				ambiguous = true
			}
		}
		if anyRed {
			break // an occurrence: the streak ends here
		}
		if ambiguous {
			continue // flaky pass: neutral, never counted (plugin parity)
		}
		streak++
	}
	return streak, nil
}

// linkedCaseSet is the distinct case ids tied to a defect (explicit
// links + attached occurrences).
func (s *Service) linkedCaseSet(ctx context.Context, defectID string) (map[string]bool, error) {
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT dl.case_id FROM defect_links dl WHERE dl.defect_id = ?
		 UNION SELECT o.case_id FROM defect_occurrences o WHERE o.defect_id = ? AND o.link_kind = 'match'`),
		defectID, defectID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := map[string]bool{}
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			return nil, err
		}
		out[c] = true
	}
	return out, rows.Err()
}

// --- occurrence evidence: the scope clean streak ---------------------------------

// scopeCleanStreak counts the trailing CONSECUTIVE scope-matching runs
// after fixedAt with NO fingerprint/override match of the defect. A
// match is observed as an attached occurrence in that run (the consumer
// attaches every match of an active defect - fixed is active), so the
// streak is conservative under consumer lag. Defects with no scope
// rules never accumulate evidence on this path (absence of a scope is
// absence of an observational window - the quietWindow rule or a human
// closes those).
func (s *Service) scopeCleanStreak(ctx context.Context, project, defectID string, scopes []*DefectScope, fixedAt int64) (int, error) {
	if len(scopes) == 0 {
		return 0, nil
	}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT id FROM testruns WHERE project_id = ? AND hidden = 0 AND created_at >= ?
		 ORDER BY created_at DESC LIMIT 5000`), project, fixedAt)
	if err != nil {
		return 0, err
	}
	var order []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return 0, err
		}
		order = append(order, id)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return 0, err
	}
	rows.Close()
	propsCache := map[string]map[string]string{}
	streak := 0
	for _, runID := range order { // newest first
		match, merr := s.runMatchesScopes(ctx, project, runID, scopes, propsCache)
		if merr != nil {
			return 0, merr
		}
		if !match {
			continue // not in the observational window: neither counts nor resets
		}
		var one int
		err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
			`SELECT 1 FROM defect_occurrences WHERE defect_id = ? AND testrun_id = ? AND link_kind = 'match' LIMIT 1`),
			defectID, runID).Scan(&one)
		if err == nil {
			break // the defect occurred in this run: the streak ends
		}
		if err != sql.ErrNoRows {
			return 0, err
		}
		streak++
	}
	return streak, nil
}

// runMatchesScopes evaluates a run against a defect's scope rules at
// run granularity (label: any result of the run carries it; rsql: the
// run's properties; project: every run of that project).
func (s *Service) runMatchesScopes(ctx context.Context, project, runID string, scopes []*DefectScope, propsCache map[string]map[string]string) (bool, error) {
	for _, sc := range scopes {
		switch sc.ScopeType {
		case ScopeProject:
			if sc.ScopeValue == project {
				return true, nil
			}
		case ScopeLabel:
			name, want := sc.ScopeValue, ""
			if i := strings.IndexByte(sc.ScopeValue, '='); i >= 0 {
				name, want = sc.ScopeValue[:i], sc.ScopeValue[i+1:]
			}
			var one int
			err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
				`SELECT 1 FROM test_labels tl JOIN test_results r ON r.id = tl.result_id
				 WHERE r.testrun_id = ? AND r.hidden = 0 AND tl.name = ? AND (? = '' OR tl.value = ?)
				 LIMIT 1`), runID, name, want, want).Scan(&one)
			if err == nil {
				return true, nil
			}
			if err != sql.ErrNoRows {
				return false, err
			}
		case ScopeRSQL:
			props, ok := propsCache[runID]
			if !ok {
				props = loadTestRunProps(ctx, s.db.Read, s.db.Rebind, runID)
				propsCache[runID] = props
			}
			okMatch, err := MatchProps(sc.ScopeValue, props)
			if err == nil && okMatch {
				return true, nil
			}
		}
	}
	return false, nil
}

// hasCaseEvidence reports whether a defect has explicit links or attached
// occurrence cases (the linked-set path).
func (s *Service) hasCaseEvidence(ctx context.Context, defectID string) (bool, error) {
	var n int64
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT (SELECT COUNT(*) FROM defect_links WHERE defect_id = ?)
			 + (SELECT COUNT(DISTINCT case_id) FROM defect_occurrences WHERE defect_id = ? AND link_kind = 'match')`),
		defectID, defectID).Scan(&n); err != nil {
		return false, err
	}
	return n > 0, nil
}

// linkedCasesGreenHolds: every linked/seen case has a passed result at or
// after fixedAt (the legacy quietWindow linked path).
func (s *Service) linkedCasesGreenHolds(ctx context.Context, defectID string, fixedAt int64) (bool, error) {
	var notGreen int64
	q := `SELECT COUNT(*) FROM (
		SELECT dl.case_id FROM defect_links dl WHERE dl.defect_id = ?
		UNION
		SELECT o.case_id FROM defect_occurrences o WHERE o.defect_id = ? AND o.link_kind = 'match') c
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
// the green-streak path above and never touch this scan).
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
// key - same read shape as the query layer's testRun detail).
// TestRunProps reads one testRun's properties (last source wins per key -
// same read shape as the query layer's testRun detail). Exported for the
// prefill handler.
func TestRunProps(ctx context.Context, dbq queryer, rebind func(string) string, testRunID string) map[string]string {
	return loadTestRunProps(ctx, dbq, rebind, testRunID)
}

// TestRunPropsIn is TestRunProps bound to one project (the prefill
// handler's caller-supplied ?testrun= lane, run-4 fix): the properties
// load joins testruns on project_id (and hidden = 0, matching the run
// row's own predicate), so a foreign - or hidden - run renders the same
// empty namespace as a nonexistent one: no cross-project disclosure
// through the explicit run id, no hidden-run property leak.
func TestRunPropsIn(ctx context.Context, dbq queryer, rebind func(string) string, testRunID, project string) map[string]string {
	props := map[string]string{}
	rows, err := dbq.QueryContext(ctx, rebind(
		`SELECT p.key, p.value FROM testrun_properties p
			 JOIN testruns t ON t.id = p.testrun_id
			 WHERE p.testrun_id = ? AND t.project_id = ? AND t.hidden = 0 ORDER BY p.key, p.source`), testRunID, project)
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
