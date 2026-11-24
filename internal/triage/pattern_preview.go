package triage

// The read-only pattern preview (openspec add-defect-view-refactoring
// DESIGN-REDESIGN A8, D0): POST /defects/{id}/pattern/preview compiles
// the caller's candidate regex pair with the SAME engine a save uses
// (newOverrideMatcher's pair, Go's RE2-backed regexp) and evaluates it
// against the world the SAVE would touch — WITHOUT WRITING A ROW:
//
//   - (a) the defect's own occurrences: which would detach;
//   - (b) open fingerprint suggestions: which would absorb;
//   - (c) failed+broken results of the last 20 runs that are owned by
//     OTHER defects and would also match ("would also match 7 failures
//     owned by 2 other defects. Merge?" — the merge nudge; those rows
//     never move on save, the ownership rule).
//
// Read posture: the gate is GetDefect (project scope + standing
// boundary — a foreign or invisible defect is the honest 404); buckets
// carry the hidden seam only (hidden results and results of hidden
// runs never surface), the same world applyOverrideTx walks — the
// preview must predict the save, not editorialize about it.

import (
	"context"
	"fmt"
	"regexp"
)

// previewSampleCap bounds the sample rids per bucket (counts stay
// exact; the samples are for one-glance navigation only).
const previewSampleCap = 20

// PatternPreviewBucket is one bucket's exact count plus capped sample
// result ids (newest first).
type PatternPreviewBucket struct {
	Count      int64    `json:"count"`
	SampleRids []string `json:"sampleRids"`
}

// PatternPreviewAlsoMatch is bucket (c): matches owned by other
// defects, with the distinct owning-defect count (the merge nudge's
// "owned by 2 other defects").
type PatternPreviewAlsoMatch struct {
	Count      int64    `json:"count"`
	SampleRids []string `json:"sampleRids"`
	Defects    int64    `json:"defects"`
}

// PatternPreviewResult is the preview answer: the three buckets the
// save's consequence strip will report (server-exact, not the browser's
// JS estimate).
type PatternPreviewResult struct {
	Message        string                  `json:"message"`
	Trace          string                  `json:"trace"`
	WouldDetach    PatternPreviewBucket    `json:"wouldDetach"`
	WouldAbsorb    PatternPreviewBucket    `json:"wouldAbsorb"`
	WouldAlsoMatch PatternPreviewAlsoMatch `json:"wouldAlsoMatch"`
}

// previewRunsWindow is how many recent runs bucket (c) walks.
const previewRunsWindow = 20

// PatternPreview evaluates a candidate pattern pair against the defect's
// world without writing (the "Check on server" layer). Validation mirrors
// SavePatternOverride exactly: both sides empty is a bad request, an
// uncompilable regex is a bad request naming the side.
func (s *Service) PatternPreview(ctx context.Context, project, defectID, messageRe, traceRe string) (*PatternPreviewResult, error) {
	if _, _, _, _, _, err := s.GetDefect(ctx, project, defectID); err != nil {
		return nil, err
	}
	if messageRe == "" && traceRe == "" {
		return nil, badReq("a pattern preview needs at least one non-empty regex (message or trace)")
	}
	for name, pat := range map[string]string{"message": messageRe, "trace": traceRe} {
		if pat == "" {
			continue
		}
		if _, err := regexp.Compile(pat); err != nil {
			return nil, badReq("preview %s regex does not compile: %v", name, err)
		}
	}
	out := &PatternPreviewResult{Message: messageRe, Trace: traceRe,
		WouldDetach:    PatternPreviewBucket{SampleRids: []string{}},
		WouldAbsorb:    PatternPreviewBucket{SampleRids: []string{}},
		WouldAlsoMatch: PatternPreviewAlsoMatch{SampleRids: []string{}}}
	matcher := compileOverridePair(messageRe, traceRe)

	// (a) own occurrences the narrowed pair would detach (the re-match
	// walk's non-matching set, newest first for the samples). MATCH links
	// only — the narrowing detaches primaries, never a human's evidence
	// row (the fix-12 occurrence ruling).
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT o.result_id, r.message, r.trace
		 FROM defect_occurrences o JOIN test_results r ON r.id = o.result_id
		 WHERE o.defect_id = ? AND o.link_kind = 'match' AND r.hidden = 0
		   AND NOT EXISTS (SELECT 1 FROM testruns lh WHERE lh.id = o.testrun_id AND lh.hidden = 1)
		 ORDER BY o.created_at DESC, o.result_id DESC`), defectID)
	if err != nil {
		return nil, fmt.Errorf("preview own occurrences: %w", err)
	}
	for rows.Next() {
		var rid, message, trace string
		if err := rows.Scan(&rid, &message, &trace); err != nil {
			rows.Close()
			return nil, err
		}
		if matcher.matches(preNormalize(message), preNormalize(trace)) {
			continue
		}
		out.WouldDetach.Count++
		if len(out.WouldDetach.SampleRids) < previewSampleCap {
			out.WouldDetach.SampleRids = append(out.WouldDetach.SampleRids, rid)
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	// (b) open suggestions the broadened pair would absorb — the exact
	// candidate set applyOverrideTx walks (this defect's message-tier
	// rows and plain misses; another human's explicit target is left
	// alone). Samples are the rids the absorb would attach.
	srows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT sg.result_id, sg.sample_message, sg.sample_trace
		 FROM triage_suggestions sg
		 WHERE sg.project_id = ? AND sg.kind = 'fingerprint' AND sg.state = 'open'
		   AND (sg.defect_id = ? OR sg.defect_id IS NULL OR sg.defect_id = '')
		 ORDER BY sg.last_seen_at DESC, sg.id`), project, defectID)
	if err != nil {
		return nil, fmt.Errorf("preview suggestions: %w", err)
	}
	for srows.Next() {
		var rid, message, trace string
		if err := srows.Scan(&rid, &message, &trace); err != nil {
			srows.Close()
			return nil, err
		}
		if !matcher.matches(preNormalize(message), preNormalize(trace)) {
			continue
		}
		out.WouldAbsorb.Count++
		if rid != "" && len(out.WouldAbsorb.SampleRids) < previewSampleCap {
			out.WouldAbsorb.SampleRids = append(out.WouldAbsorb.SampleRids, rid)
		}
	}
	if err := srows.Err(); err != nil {
		srows.Close()
		return nil, err
	}
	srows.Close()

	// (c) failed+broken results of the last 20 runs, owned by OTHER
	// defects, that the pair would also claim — the rows a save NEVER
	// moves (the ownership rule) but the human should see before
	// broadening ("would also match 7 failures owned by 2 other
	// defects. Merge?"). Newest runs first; the samples ride run order.
	//
	// The owning occurrences JOIN this same walk (one row per (result,
	// other-owner) pair): NO matched-rid list ever crosses the wire — a
	// .*-broad preview over a fat 20-run window cannot blow the
	// engine's bind ceiling (32766 variables on SQLite, 65535 on
	// Postgres) — and the distinct owning-defect count falls out of the
	// same pass. NOT EXISTS(own occurrence) keeps the bucket a clean
	// foreign set: a result this defect ALSO owns is not "someone
	// else's failure" (co-owned rows belong to the detach/absorb story,
	// never the merge nudge).
	crows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT r.id, r.message, r.trace, o3.defect_id
		 FROM test_results r
		 JOIN testruns l ON l.id = r.testrun_id
		 JOIN defect_occurrences o3 ON o3.result_id = r.id AND o3.defect_id <> ?
		 WHERE l.project_id = ? AND r.status IN ('failed','broken') AND r.hidden = 0 AND l.hidden = 0
		   AND l.id IN (SELECT id FROM testruns
		                WHERE project_id = ? AND hidden = 0
		                ORDER BY created_at DESC, id DESC LIMIT ?)
		   AND NOT EXISTS (SELECT 1 FROM defect_occurrences own
		                    WHERE own.result_id = r.id AND own.defect_id = ?)
		 ORDER BY l.created_at DESC, l.id DESC, r.created_at DESC, r.id DESC`),
		defectID, project, project, previewRunsWindow, defectID)
	if err != nil {
		return nil, fmt.Errorf("preview other-defect results: %w", err)
	}
	counted := map[string]bool{} // distinct matched rids (a result owned by two defects joins twice)
	owners := map[string]bool{}  // distinct owning defects over the MATCHED rids
	for crows.Next() {
		var rid, message, trace, owner string
		if err := crows.Scan(&rid, &message, &trace, &owner); err != nil {
			crows.Close()
			return nil, err
		}
		if !matcher.matches(preNormalize(message), preNormalize(trace)) {
			continue
		}
		if !counted[rid] {
			counted[rid] = true
			out.WouldAlsoMatch.Count++
			if len(out.WouldAlsoMatch.SampleRids) < previewSampleCap {
				out.WouldAlsoMatch.SampleRids = append(out.WouldAlsoMatch.SampleRids, rid)
			}
		}
		owners[owner] = true
	}
	if err := crows.Err(); err != nil {
		crows.Close()
		return nil, err
	}
	crows.Close()
	out.WouldAlsoMatch.Defects = int64(len(owners))
	return out, nil
}
