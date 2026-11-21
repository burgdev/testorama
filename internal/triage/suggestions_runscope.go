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
	// The run's failed/broken results: the TYPED fingerprints (every
	// builtin type — a row of any generation probes its own shape) + the
	// per-case failure counts + the halfway forms (a category row probes
	// its draft pair against them) — the three join keys, computed once.
	fps := map[fpShape]int64{}
	caseFails := map[string]int64{}
	type runFailHalf struct{ msgHalf, traceHalf string }
	var fails []runFailHalf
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
		for _, f := range TypedFingerprints(cfg, stableKey, status, message, trace) {
			fps[fpShape{fpType: f.Type, hash: f.Hash}]++
		}
		caseFails[caseID]++
		fails = append(fails, runFailHalf{msgHalf: preNormalize(message), traceHalf: preNormalize(trace)})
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
	// project honest. THE RUN HIDE (fix-suggestion-lifecycle S3): a row
	// the reader dismissed FOR THIS RUN (dismissed_run_id = this run)
	// stays out of exactly this feed; every other run's feed and the
	// plain queue keep showing it (the shape is still open and still
	// failing).
	where := []string{"project_id = ?", hiddenSuggestionTie, `(dismissed_run_id = '' OR dismissed_run_id <> ?)`}
	args := []any{project, testrun}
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
	q := `SELECT ` + suggestionCols + `
		FROM triage_suggestions WHERE ` + strings.Join(where, " AND ") + `
		ORDER BY last_seen_at DESC, id LIMIT ?`
	cands, err := s.db.Read.QueryContext(ctx, s.db.Rebind(q), append(args, runScopeCandidatesCap)...)
	if err != nil {
		return nil, 0, badReq("list run-scope candidates: %v", err)
	}
	defer func() { _ = cands.Close() }()

	out := []Suggestion{}
	for cands.Next() {
		sg, serr := scanSuggestion(cands)
		if serr != nil {
			return nil, 0, badReq("scan run-scope candidate: %v", serr)
		}
		switch {
		case sg.Kind == "fingerprint":
			// a patternless row (legacy/manual) claims no results — the
			// occurrences feed's own law
			if sg.Fingerprint == "" {
				continue
			}
			n, ok := fps[fpShape{fpType: fpTypeOrTop(sg.FpType), hash: sg.Fingerprint}]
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
		case sg.Kind == "category":
			// an imported Allure category (add-categories-import): the
			// row claims exactly the run's failures its DRAFT pair matches
			// — the seeding's own semantics, answered with the engine's
			// own override matcher (compileOverridePair: empty side =
			// wildcard) over the same halfway forms.
			if sg.draftMessageRe == "" && sg.draftTraceRe == "" {
				continue
			}
			m := compileOverridePair(sg.draftMessageRe, sg.draftTraceRe)
			n := int64(0)
			for i := range fails {
				if m.matches(fails[i].msgHalf, fails[i].traceHalf) {
					n++
				}
			}
			if n == 0 {
				continue
			}
			sg.RunOccurrences = n
		default:
			continue // kind 'verify' claims no result set of its own
		}
		out = append(out, *sg)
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
