package triage

// suggestions_runscope.go — the queue's run dimension (openspec
// fix-suggestions-surface): the run page's Defects tab lists THIS RUN's
// pending fingerprint suggestions beside the confirmed defects. The
// owner's report ("I have a test run which fails, but no defects, is
// this possible?") answers YES: defects are CONFIRMED entities, the
// failures pend as suggestions — and the tab needs an honest,
// run-scoped feed to show them.
//
// The scope is the matcher's own tier-2 law, inverted: at ingest a
// failure mints/bumps the suggestion whose stored fingerprint equals
// its freshly computed hash; here a suggestion is in the run iff one
// of the run's failed/broken results carries its fingerprint computed
// under the project's EFFECTIVE config (never a stored-hash-only guess
// — a knob flip reads as the recompute gap it is, the flip law's
// answer staying the recompute pass).

import (
	"context"
	"database/sql"
	"strings"
)

// runScopeCandidatesCap bounds the failure set a run dimension read
// walks: a run's failed/broken results (the report page's own failure
// walks cap the same shape). A run beyond it is pathological (the
// owner's worst measured run is ~700 results total) and still answers
// the first cap's worth honestly.
const runScopeCandidatesCap = 4000

// ListSuggestionsForRun scopes the queue feed to one test run: a
// fingerprint-kind suggestion is in the run iff a failed/broken result
// of the run carries its fingerprint (computed under the project's
// effective config — the matcher's tier-2 comparison); a scope-kind
// suggestion iff its case carries a failed/broken result in the run.
// Every in-run row answers RunOccurrences (the run's own failure count
// on the suggestion) beside its whole-history Occurrences. The filters
// (state/kind/category), the hidden gate and the visibility boundary
// compose exactly like the plain listing; a run without failures (or
// no run at all) answers the honest empty list.
func (s *Service) ListSuggestionsForRun(ctx context.Context, project, testrun, state, kind, category string, limit, offset int) ([]Suggestion, int64, error) {
	if state == "" {
		state = SuggOpen
	}
	// The run's failed/broken results: the fingerprints + the per-case
	// failure counts (the two join keys, computed once).
	fps := map[string]int64{}
	caseFails := map[string]int64{}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT stable_key, status, message, trace, case_id FROM test_results
		 WHERE project_id = ? AND testrun_id = ? AND status IN `+SuggestionOccurrenceStatuses+` AND hidden = 0
		 ORDER BY created_at DESC, id DESC LIMIT ?`),
		project, testrun, runScopeCandidatesCap)
	if err != nil {
		return nil, 0, badReq("list run failures: %v", err)
	}
	defer func() { _ = rows.Close() }()
	cfg := s.fpCfgFor(ctx, s.db.Read, project)
	for rows.Next() {
		var stableKey, status, message, trace, caseID string
		if err := rows.Scan(&stableKey, &status, &message, &trace, &caseID); err != nil {
			return nil, 0, badReq("scan run failure: %v", err)
		}
		fps[Fingerprint(cfg, stableKey, status, message, trace)]++
		caseFails[caseID]++
	}
	if err := rows.Err(); err != nil {
		return nil, 0, badReq("walk run failures: %v", err)
	}
	if len(fps) == 0 && len(caseFails) == 0 {
		return []Suggestion{}, 0, nil // a green (or unknown) run: honest empty
	}

	// The candidate suggestions: the same clause assembly as the plain
	// listing (project, hidden gate, state/kind/category, visibility),
	// fetched whole (the run scope is computed, so SQL cannot page) —
	// the queue is bounded in practice; the cap keeps a pathological
	// project honest.
	where := []string{"project_id = ?", hiddenSuggestionTie}
	args := []any{project}
	if state != "all" {
		where = append(where, "state = ?")
		args = append(args, state)
	}
	if kind != "" {
		where = append(where, "kind = ?")
		args = append(args, kind)
	}
	if category != "" {
		if !validCategory(category) {
			return nil, 0, badReq("invalid category %q", category)
		}
		where = append(where, "category = ?")
		args = append(args, category)
	}
	if frag, vargs, aerr := s.visFragment(ctx, project, suggestionTie); aerr != nil {
		return nil, 0, aerr
	} else if frag != "" {
		where = append(where, frag)
		args = append(args, vargs...)
	}
	q := `SELECT id, project_id, kind, COALESCE(fingerprint,''), COALESCE(defect_id,''), COALESCE(case_id,''), COALESCE(result_id,''),
		category, state, sample_status, sample_message, sample_trace, COALESCE(confidence,''),
		COALESCE(signature,''), occurrences, first_seen_at, last_seen_at,
		resolved_at, COALESCE(resolved_by,''), COALESCE(anchor_at,0)
		FROM triage_suggestions WHERE ` + strings.Join(where, " AND ") + `
		ORDER BY last_seen_at DESC, id LIMIT ?`
	cands, err := s.db.Read.QueryContext(ctx, s.db.Rebind(q), append(args, runScopeCandidatesCap)...)
	if err != nil {
		return nil, 0, badReq("list run-scope candidates: %v", err)
	}
	defer func() { _ = cands.Close() }()

	out := []Suggestion{}
	for cands.Next() {
		var sg Suggestion
		var resolved sql.NullInt64
		var rawSignature string
		var anchor int64
		if err := cands.Scan(&sg.ID, &sg.ProjectID, &sg.Kind, &sg.Fingerprint, &sg.DefectID, &sg.CaseID,
			&sg.ResultID, &sg.Category, &sg.State, &sg.SampleStatus, &sg.SampleMessage, &sg.SampleTrace,
			&sg.Confidence, &rawSignature, &sg.Occurrences, &sg.FirstSeenAt, &sg.LastSeenAt, &resolved, &sg.ResolvedBy, &anchor); err != nil {
			return nil, 0, badReq("scan run-scope candidate: %v", err)
		}
		sg.Signature = signatureOf(rawSignature)
		sg.AnchorAt = anchor
		if resolved.Valid {
			v := resolved.Int64
			sg.ResolvedAt = &v
		}
		switch {
		case sg.Kind == "fingerprint":
			// a patternless row (legacy/manual) claims no results — the
			// occurrences feed's own law
			if sg.Fingerprint == "" {
				continue
			}
			n, ok := fps[sg.Fingerprint]
			if !ok {
				continue
			}
			sg.RunOccurrences = n
		case sg.Kind == "scope":
			n, ok := caseFails[sg.CaseID]
			if !ok {
				continue
			}
			sg.RunOccurrences = n
		default:
			continue // kind 'verify' claims no result set of its own
		}
		out = append(out, sg)
	}
	if err := cands.Err(); err != nil {
		return nil, 0, badReq("walk run-scope candidates: %v", err)
	}

	// the computed scope pages in Go: limit/offset over the in-run rows
	total := int64(len(out))
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	if offset >= len(out) {
		return []Suggestion{}, total, nil
	}
	end := offset + limit
	if end > len(out) {
		end = len(out)
	}
	return out[offset:end], total, nil
}
