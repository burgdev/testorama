// Standing-filter visibility (openspec add-user-management slice 3, the
// D5 seam): the row-level boundary composed from a principal's stored
// standing predicates — (OR of the group predicates) AND (the user's own
// predicate) — ANDed onto every read's WHERE inside the query plane.
//
// The boundary is enforced at compilation, never as UI prefill: an AND on
// the compiled WHERE cannot be widened by the user-supplied branch, so
// crafted RSQL cannot escape it. Where a surface's grammar matches the
// testRun registry the boundary composes onto the parsed AST before
// compilation (filterAST below); surfaces with their own grammars
// (results, cases, history, defects, triage suggestions) AND the compiled
// fragment at their WHERE builders — the same security property at each
// surface's own boundary.
package query

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/burgdev/testorama/internal/ingest"
)

// StandingPredicate is one stored row-visibility predicate (the neutral
// mirror of an assignment row: Source "group:<id>" or "user"). Predicate
// is RSQL over the testRun grammar, validated at assignment write time.
type StandingPredicate struct {
	Source    string `json:"source"`
	Predicate string `json:"predicate"`
}

// Visibility is the composed boundary for one request in one project.
// The zero value (nil AST) is "no restriction" — the default for
// principals without stored predicates.
type Visibility struct {
	predicates []StandingPredicate
	ast        node
}

// ErrStandingParse marks a stored predicate that no longer PARSES: a
// maintainer must fix or clear the assignment (write-time validation
// should have caught it). Reads distinguish it from resolution failures
// (the auth store) so the refusal names the right error class —
// visibility-invalid, not visibility-unavailable.
var ErrStandingParse = errors.New("standing filter does not parse")

// NewVisibility parses each stored predicate once and composes the
// boundary AST: the group predicates OR together, the user predicate
// ANDs on top (the proposal's effective-visibility formula). Empty
// predicates are skipped (an assignment may carry a role without a
// boundary). A predicate that does not parse fails CLOSED: the error
// wraps ErrStandingParse and names the source so the refusing read can
// say why.
func NewVisibility(preds []StandingPredicate) (*Visibility, error) {
	v := &Visibility{}
	var groups []node
	var user node
	for _, p := range preds {
		if p.Predicate == "" {
			continue
		}
		ast, err := ParseFilter(p.Predicate)
		if err != nil {
			return nil, fmt.Errorf("%w (source %s): %v", ErrStandingParse, p.Source, err)
		}
		if ast == nil {
			continue
		}
		v.predicates = append(v.predicates, p)
		if p.Source == "user" {
			user = ast
		} else {
			groups = append(groups, ast)
		}
	}
	if len(groups) == 1 {
		v.ast = groups[0]
	} else if len(groups) > 1 {
		v.ast = &orNode{children: groups}
	}
	if user != nil {
		if v.ast == nil {
			v.ast = user
		} else {
			v.ast = &andNode{children: []node{v.ast, user}}
		}
	}
	return v, nil
}

// Active reports whether a boundary applies.
func (v *Visibility) Active() bool { return v != nil && v.ast != nil }

// Predicates returns the stored predicates (read-only surfacing for the
// suggestions list — members see the boundary, never edit it).
func (v *Visibility) Predicates() []StandingPredicate {
	if v == nil {
		return nil
	}
	return v.predicates
}

// RunWhere compiles the boundary for a scope with the testruns table
// aliased `l` (the shape every run-derived surface already uses). The
// fragment carries its own positional '?' args; callers Rebind.
func (v *Visibility) RunWhere() (string, []any, error) {
	if !v.Active() {
		return "", nil, nil
	}
	return compileFilter(v.ast, resolveTestRun)
}

// StandingResolver resolves the request's visibility boundary for one
// project: nil boundary = unrestricted (non-user principals carry no
// standing filters by design; bypass roles see everything they
// configure). An error fails CLOSED — the seam refuses the read.
type StandingResolver func(ctx context.Context, project string) (*Visibility, error)

// visibilityErr is the fail-closed named error for a boundary that cannot
// be applied: the read is refused, never silently unbounded.
func visibilityErr(code, msg, guidance string) *ingest.APIError {
	return &ingest.APIError{Status: 500, Code: code, Message: msg, Guidance: guidance}
}

// visibility resolves the boundary once per call site. Resolution errors
// (store failures, stored predicates that no longer parse or compile)
// refuse the query — a broken boundary must never degrade to "no
// boundary".
func (s *Service) visibility(ctx context.Context, org, project string) (*Visibility, *ingest.APIError) {
	if s.Standing == nil {
		return nil, nil // resolver unwired (hand-built servers): no user principals to bound
	}
	v, err := s.Standing(ctx, project)
	if err != nil {
		// Parse failures are the ASSIGNMENT's fault (a maintainer must
		// fix the stored predicate); anything else is the store's — the
		// two refusal codes say which (visibility-invalid vs -unavailable).
		if errors.Is(err, ErrStandingParse) {
			return nil, visibilityErr("visibility-invalid",
				"the stored standing filter for this project does not parse: "+err.Error(),
				"an admin must fix or clear the assignment's standing_filter (write-time validation should have caught this)")
		}
		return nil, visibilityErr("visibility-unavailable",
			"the visibility boundary could not be resolved: "+err.Error(),
			"retry; if this persists, an operator must check the auth store")
	}
	if v != nil && v.ast != nil {
		if _, _, cerr := v.RunWhere(); cerr != nil {
			return nil, visibilityErr("visibility-invalid",
				"the stored standing filter for this project does not compile: "+cerr.Error(),
				"an admin must fix or clear the assignment's standing_filter (write-time validation should have caught this)")
		}
	}
	return v, nil
}

// visFragment returns "(<sql>)" + args for ANDing into a WHERE with the
// testruns `l` alias in scope; ("", nil) when no boundary applies.
func visFragment(v *Visibility) (string, []any, *ingest.APIError) {
	if !v.Active() {
		return "", nil, nil
	}
	sqlStr, args, err := v.RunWhere()
	if err != nil {
		return "", nil, visibilityErr("visibility-invalid",
			"the stored standing filter for this project does not compile: "+err.Error(),
			"an admin must fix or clear the assignment's standing_filter")
	}
	if sqlStr == "" {
		return "", nil, nil
	}
	return "(" + sqlStr + ")", args, nil
}

// filterAST is the D5 seam for testRun-grammar surfaces: it parses the
// explicit query and ANDs the visibility node ONTO the AST before
// compilation, so lists, groups, facets, counts and CSV exports over the
// testruns registry all inherit the boundary from one composition point.
// A VIRTUAL scope returns the explicit AST alone: its boundary is
// per-member and composes at the WHERE builders (compileTestRunWhere /
// scopeBoundary) — composing the caller's own (virtual-id) boundary here
// would be wrong-project and double-composed.
func (s *Service) filterAST(ctx context.Context, org, project string, o ListOpts) (node, *ingest.APIError) {
	ast, aerr := parseFilterAST(o)
	if aerr != nil {
		return nil, aerr
	}
	sc, aerr := s.resolveScope(ctx, org, project)
	if aerr != nil {
		return nil, aerr
	}
	if sc.virtual != nil {
		return ast, nil
	}
	vis, aerr := s.visibility(ctx, org, project)
	if aerr != nil {
		return nil, aerr
	}
	if !vis.Active() {
		return ast, nil
	}
	children := []node{vis.ast}
	if ast != nil {
		children = append(children, ast)
	}
	return &andNode{children: children}, nil
}

// visCaseFragment builds the cases-surface boundary: a case is visible
// iff it appears in at least one visible testRun (any of its results'
// runs). The boundary grammar is testRun RSQL, so it compiles inside the
// IN-subquery where the testruns `l` alias is in scope; the project binds
// as the FIRST fragment arg, ahead of the predicate's own args.
func visCaseFragment(v *Visibility, project string) (string, []any, *ingest.APIError) {
	if !v.Active() {
		return "", nil, nil
	}
	sqlStr, args, err := v.RunWhere()
	if err != nil {
		return "", nil, visibilityErr("visibility-invalid",
			"the stored standing filter for this project does not compile: "+err.Error(),
			"an admin must fix or clear the assignment's standing_filter")
	}
	if sqlStr == "" {
		return "", nil, nil
	}
	all := append([]any{project}, args...)
	// Hidden runs/results do not make a case visible under a boundary: the
	// subquery carries the hidden-entity seam (a case seen ONLY through
	// hidden runs is outside the boundary's honest view).
	return "c.id IN (SELECT r.case_id FROM test_results r JOIN testruns l ON l.id = r.testrun_id " +
		"WHERE r.project_id = ? AND r.hidden = 0 AND l.hidden = 0 AND (" + sqlStr + "))", all, nil
}

// VisibilityActive reports whether a standing-filter boundary applies to
// the request in this project (the list-envelope hint; honest totals
// already reflect the boundary — they are computed post-AND).
func (s *Service) VisibilityActive(ctx context.Context, org, project string) (bool, *ingest.APIError) {
	vis, aerr := s.visibility(ctx, org, project)
	if aerr != nil {
		return false, aerr
	}
	return vis.Active(), nil
}

// RunBoundary resolves the caller's boundary as a compiled testruns
// fragment for read seams OUTSIDE this package (the metrics surface,
// the snapshot export): "(...)" over the testruns `l` alias with
// positional args, ("", nil) when unrestricted. Errors fail closed —
// callers must refuse the read, never degrade to no boundary.
// A VIRTUAL project id refuses here (fail-closed): those surfaces bind
// their own project equality and cannot compose a member-set expansion;
// the middleware already refuses them — this is the in-depth guard.
func (s *Service) RunBoundary(ctx context.Context, org, project string) (string, []any, *ingest.APIError) {
	if sc, aerr := s.resolveScope(ctx, org, project); aerr != nil {
		return "", nil, aerr
	} else if sc.virtual != nil {
		return "", nil, &ingest.APIError{Status: 400, Code: "virtual-project-readonly",
			Message:  "this surface is not available on a virtual project",
			Guidance: "metrics and snapshots are per real project — open a member project (see the project list)"}
	}
	vis, aerr := s.visibility(ctx, org, project)
	if aerr != nil {
		return "", nil, aerr
	}
	return visFragment(vis)
}

// RunProject resolves one testRun's project id (the SSE frame gate's
// keying aid: run-keyed frames may carry an empty project id — legacy
// producers — while the boundary itself is per project).
func (s *Service) RunProject(ctx context.Context, org, testRun string) (string, bool) {
	var project string
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT project_id FROM testruns WHERE id = ?`), testRun).Scan(&project)
	if err != nil {
		return "", false
	}
	return project, true
}

// RunCacheState reads one run's cache-relevant row — lifecycle +
// result_seq — for the API plane's finished-run caching policy
// (fix-report-overview item 6): a single cheap read that lets the
// handlers mint the data etag and answer conditional GETs BEFORE the
// expensive projection query. Visibility enforcement stays with the
// handlers' own data queries (an invisible run 404s there); this read
// only shapes headers for data that is about to be served, same
// posture as RunProject above.
func (s *Service) RunCacheState(ctx context.Context, project, testRun string) (lifecycle string, seq int64, ok bool, aerr *ingest.APIError) {
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT lifecycle, result_seq FROM testruns WHERE id = ? AND project_id = ?`), testRun, project).Scan(&lifecycle, &seq)
	if errors.Is(err, sql.ErrNoRows) {
		return "", 0, false, nil
	}
	if err != nil {
		return "", 0, false, s.internalQ(err)
	}
	return lifecycle, seq, true, nil
}

// RunVisible reports whether one testRun is inside the caller's boundary
// (always true for unrestricted callers). The report viewers, the SSE
// frame gate and per-run entry points check here — they bypass the list
// seam by construction (data keyed by run id). On a VIRTUAL scope this
// IS the existence check: the run must live in an effective member,
// clear that member's boundary, and satisfy the virtual predicate.
func (s *Service) RunVisible(ctx context.Context, org, project, testRun string) (bool, *ingest.APIError) {
	sc, aerr := s.resolveScope(ctx, org, project)
	if aerr != nil {
		return false, aerr
	}
	if sc.virtual != nil {
		pwhere, pargs := sc.projectWhere("l", "l")
		q := "SELECT 1 FROM testruns l WHERE l.id = ? AND " + pwhere +
			" AND " + hiddenRunPred
		args := append([]any{testRun}, pargs...)
		frag, vargs, aerr := s.scopeBoundary(ctx, sc)
		if aerr != nil {
			return false, aerr
		}
		if frag != "" {
			q += " AND " + frag
			args = append(args, vargs...)
		}
		var one int
		err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(q), args...).Scan(&one)
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		if err != nil {
			return false, s.internalQ(err)
		}
		return true, nil
	}
	vis, aerr := s.visibility(ctx, org, project)
	if aerr != nil {
		return false, aerr
	}
	frag, vargs, aerr := visFragment(vis)
	if aerr != nil {
		return false, aerr
	}
	q := "SELECT 1 FROM testruns l WHERE l.id = ? AND l.project_id = ? AND " + hiddenRunPred
	args := []any{testRun, project}
	if frag != "" {
		q += " AND " + frag
		args = append(args, vargs...)
	}
	var one int
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(q), args...).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, s.internalQ(err)
	}
	return true, nil
}
