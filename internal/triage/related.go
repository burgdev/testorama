package triage

// related.go — the alternate-anchor related surface (openspec
// add-fingerprint-types, task 4; the v2 note made cheap by the facts
// table): which OTHER defects share this defect's failure shape under
// the OTHER anchor — the raise chain (bottom) when the project matches
// on the failing line (top), and vice versa. Same shape + different
// anchor identity is exactly the over-split the typed model can now
// SEE: two defects whose members share the bottom hash are one root
// cause wearing two top identities, and the merge call stays the
// human's.
//
// Read-time ONLY: one bounded join over stored facts, no writes, no
// matcher involvement. The members are the mergeable states (the
// root-cause group's own eligibility); hidden results and results of
// hidden runs contribute nothing (the visibility law every read
// surface carries).

import (
	"context"
	"fmt"
	"strings"
)

// alternateAnchorOf answers the OTHER anchor's builtin type of the same
// scope: top <-> bottom, case_top <-> case_bottom. Auto and plugin
// selectors answer the unscoped bottom family — the raise chain is the
// story the auto rule already tells for broken failures and the one a
// plugin formula never names. assertion_strict reads as the TOP family
// the same way (the default arm: it refines top — its alternate
// identity is the raise chain, never another strict key).
func alternateAnchorOf(fpType string) string {
	switch fpType {
	case FPTypeBottom:
		return FPTypeTop
	case FPTypeCaseTop:
		return FPTypeCaseBottom
	case FPTypeCaseBottom:
		return FPTypeCaseTop
	default: // top, auto, plugin types
		return FPTypeBottom
	}
}

// AlternateAnchorMember is one related defect of the alternate-anchor
// group: a mergeable defect whose members share this defect's stored
// hash under the alternate type.
type AlternateAnchorMember struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	State       string `json:"state"`
	Occurrences int64  `json:"occurrences"`
	CaseCount   int64  `json:"caseCount"`
	// SharedHash is one typed hash the two defects' members share (the
	// group's visible evidence); FpType names its type.
	SharedHash string `json:"sharedHash"`
	FpType     string `json:"fpType"`
}

// AlternateAnchorView is the defect detail's alternate-anchor answer.
type AlternateAnchorView struct {
	// FpType is the alternate type the query ran under (the surface's
	// own transparency: which anchor produced the group).
	FpType  string                  `json:"fpType"`
	Members []AlternateAnchorMember `json:"members"`
}

// relatedMembersCap bounds the related scan (the read-time budget: one
// bounded join, never a project sweep).
const relatedMembersCap = 10

// RelatedByAlternateAnchor answers the defect's alternate-anchor group:
// defects whose members share this defect's members' stored hash under
// the OTHER anchor's type. GetDefect is the ownership + visibility gate
// (the honest 404 — the group never leaks a foreign defect's
// existence).
func (s *Service) RelatedByAlternateAnchor(ctx context.Context, project, defectID string) (*AlternateAnchorView, error) {
	d, _, _, _, _, err := s.GetDefect(ctx, project, defectID)
	if err != nil {
		return nil, err
	}
	// The current type, resolved from the defect's own stored type (the
	// mint generation — no settings read needed on this read path), then
	// flipped to the other anchor.
	cur := fpTypeOrTop(d.FpType)
	alt := alternateAnchorOf(cur)
	out := &AlternateAnchorView{FpType: alt, Members: []AlternateAnchorMember{}}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT od.id, od.title, od.state, od.occurrences,
		        (SELECT COUNT(*) FROM defect_links dl WHERE dl.defect_id = od.id) AS case_count,
		        f2.hash
		 FROM defect_occurrences o1
		 JOIN test_results r1 ON r1.id = o1.result_id AND r1.hidden = 0
		 JOIN result_fingerprints f1 ON f1.result_id = o1.result_id AND f1.fp_type = ?
		      AND f1.detector_id = '' AND f1.fp_gen = ''
		 JOIN result_fingerprints f2 ON f2.project_id = f1.project_id AND f2.fp_type = f1.fp_type
		      AND f2.detector_id = '' AND f2.fp_gen = ''
		      AND f2.hash = f1.hash AND f2.result_id <> f1.result_id
		 JOIN test_results r2 ON r2.id = f2.result_id AND r2.hidden = 0
		      AND NOT EXISTS (SELECT 1 FROM testruns lh WHERE lh.id = r2.testrun_id AND lh.hidden = 1)
		 JOIN defect_occurrences o2 ON o2.result_id = f2.result_id
		 JOIN defects od ON od.id = o2.defect_id
		 WHERE o1.defect_id = ? AND od.project_id = ? AND od.id <> o1.defect_id
		   AND NOT EXISTS (SELECT 1 FROM testruns lh1 WHERE lh1.id = r1.testrun_id AND lh1.hidden = 1)
		   AND od.state IN ('new','known','fixed')
		 ORDER BY od.occurrences DESC, od.id
		 LIMIT 60`), alt, d.ID, project)
	if err != nil {
		return nil, fmt.Errorf("alternate-anchor group scan: %w", err)
	}
	defer func() { _ = rows.Close() }()
	byID := map[string]*AlternateAnchorMember{}
	var order []string
	for rows.Next() {
		var m AlternateAnchorMember
		if err := rows.Scan(&m.ID, &m.Title, &m.State, &m.Occurrences, &m.CaseCount, &m.SharedHash); err != nil {
			return nil, fmt.Errorf("alternate-anchor group row: %w", err)
		}
		m.FpType = alt
		if _, seen := byID[m.ID]; !seen {
			if len(byID) >= relatedMembersCap {
				continue // cap reached: later rows can only repeat members (sorted by occurrences)
			}
			byID[m.ID] = &m
			order = append(order, m.ID)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for _, id := range order {
		m := byID[id]
		if t := strings.TrimSpace(m.Title); t != "" {
			m.Title = boundText(t, 180)
		}
		out.Members = append(out.Members, *m)
	}
	return out, nil
}
