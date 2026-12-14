// Virtual projects (openspec add-virtual-projects): read-only views
// over one or more REAL projects, resolved at the query plane's project
// predicate — the SAME WHERE seam the standing filters occupy.
//
// The expansion (design D2): a project-scoped read on a virtual id
// compiles `project_id = ?` into
//
//	(alias.project_id IN (effective members) AND (virtual predicate))
//	AND ( (l.project_id = m1 AND (m1 boundary)) OR (l.project_id = m2) … )
//
// The effective member set is per principal (the server-side resolver
// gates access): a member without access contributes NOTHING (excluded,
// never unrestricted), an accessible member contributes its own standing
// boundary. By construction the viewer sees exactly the union of what
// they may see in each member, narrowed by the virtual predicate — an
// AND on the compiled WHERE that user-supplied RSQL cannot widen, the
// same security property as the standing-filter seam. A zero-member
// effective set compiles to 1=0 (defense in depth; the middleware
// already answered the no-leak 404).
package query

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
)

// VirtualMember is one member project inside a resolved virtual scope,
// with the CALLER's standing boundary for that member (nil/empty =
// unrestricted inside it). The server-side resolver access-gates the
// set before it reaches the query plane: members the principal cannot
// see are absent, never silently unrestricted.
type VirtualMember struct {
	Project string
	Vis     *Visibility
}

// VirtualScope is one virtual project resolved for one principal.
type VirtualScope struct {
	ID        string
	Name      string
	Predicate string          // raw RSQL (display + audit)
	Members   []VirtualMember // effective, in the stored member order
}

// VirtualResolver resolves a project id to its per-principal virtual
// scope; nil (with nil error) = the id is a real project. Errors fail
// closed — the seam refuses the read (virtual-unavailable).
type VirtualResolver func(ctx context.Context, org, project string) (*VirtualScope, error)

// pscope is the resolved project scope for one read: a real project
// (virtual == nil) or a virtual project with its predicate precompiled
// once (parse + compile at resolution, fail-closed — the WHERE builders
// only ever splice compiled fragments). org is the request's resolved
// org (add-orgs-tenancy slice 2): "" = the instance scope (operator),
// any other value compiles `org_id = ?` into EVERY project predicate —
// compiler-enforced tenancy at the one seam every read walks.
type pscope struct {
	org      string
	project  string
	virtual  *VirtualScope
	predSQL  string
	predArgs []any
}

// resolveScope resolves the scope for one project id. Virtual == nil on
// the Service (hand-built test servers) means every id is real — the
// seam degrades to today's behavior exactly.
func (s *Service) resolveScope(ctx context.Context, org, project string) (*pscope, *ingest.APIError) {
	sc := &pscope{org: org, project: project}
	if s.Virtual == nil {
		return sc, nil
	}
	vs, err := s.Virtual(ctx, org, project)
	if err != nil {
		return nil, &ingest.APIError{Status: 500, Code: "virtual-unavailable",
			Message:  "the virtual project could not be resolved: " + err.Error(),
			Guidance: "retry; if this persists, an operator must check the database"}
	}
	if vs == nil {
		return sc, nil
	}
	sc.virtual = vs
	if vs.Predicate != "" {
		ast, perr := ParseFilter(vs.Predicate)
		if perr != nil || ast == nil {
			// Write-time validation should have caught this; a stored
			// predicate that no longer parses fails CLOSED like a broken
			// standing filter.
			return nil, &ingest.APIError{Status: 500, Code: "visibility-invalid",
				Message:  "the virtual project's predicate does not parse: " + vs.Predicate,
				Guidance: "an admin must fix or clear the virtual project's predicate (write-time validation should have caught this)"}
		}
		fsql, fargs, cerr := compileFilter(ast, resolveTestRun)
		if cerr != nil {
			return nil, &ingest.APIError{Status: 500, Code: "visibility-invalid",
				Message:  "the virtual project's predicate does not compile: " + cerr.Error(),
				Guidance: "an admin must fix or clear the virtual project's predicate"}
		}
		sc.predSQL, sc.predArgs = fsql, fargs
	}
	return sc, nil
}

// projectIDs resolves the scope's project id set for surfaces that
// key rows by project but cannot host projectWhere's compiled
// predicate — IN-list subqueries over results/defects and per-project
// registry unions: [project] for a real read, the EFFECTIVE member set
// for a virtual one (the set the member join resolves to at THIS
// moment — dynamic membership is live by construction: "virtual
// project can change anytime, and still should show the corresponding
// runs", the owner's law). Stored member order is the deterministic
// tie-break for registry unions (first member wins a key typed
// differently in two members). A zero-member virtual set returns
// empty — callers past the run gates never see it (projectWhere's 1=0
// refused the read first).
func (sc *pscope) projectIDs() []string {
	if sc.virtual == nil {
		return []string{sc.project}
	}
	ids := make([]string, 0, len(sc.virtual.Members))
	for _, m := range sc.virtual.Members {
		ids = append(ids, m.Project)
	}
	return ids
}

// orgPred renders the tenancy predicate for one table alias: a real org
// pins the alias to it; "" (the instance scope) adds nothing — the
// operator principal sees every org. Prefixed with AND by callers that
// have a preceding predicate (or used standalone).
func (sc *pscope) orgPred(alias string) (string, []any) {
	if sc.org == "" {
		return "", nil
	}
	return alias + ".org_id = ?", []any{sc.org}
}

// projectWhere compiles the project predicate for one table alias:
// real — `alias.org_id = ? AND alias.project_id = ?`; virtual — the
// member-set IN plus the virtual predicate when the query hosts a
// testruns row (callers AND it after their own conditions). runsAlias
// names that row's alias —
// "l" on every run-walking surface (the list/CSV/facet/suggest seams
// walk testruns AS l; the results/history seams JOIN l); the
// Properties per-key CTE walks testruns as l2 and the predicate
// rebinds onto it. "" — no testruns row in scope (the cases family,
// alias c): the member set ALONE, because the predicate is testRun
// RSQL and a cases row has none of its columns — those surfaces apply
// it inside their run-subqueries instead (virtualCaseFragment). A
// zero-member effective set is the empty relation.
func (sc *pscope) projectWhere(alias, runsAlias string) (string, []any) {
	orgSQL, orgArgs := sc.orgPred(alias)
	if sc.virtual == nil {
		w := alias + ".project_id = ?"
		args := append(orgArgs, sc.project)
		if orgSQL != "" {
			w = orgSQL + " AND " + w
		}
		return w, args
	}
	ms := sc.virtual.Members
	if len(ms) == 0 {
		return "1 = 0", nil
	}
	qs := make([]string, len(ms))
	args := make([]any, len(ms))
	for i, m := range ms {
		qs[i] = "?"
		args[i] = m.Project
	}
	w := "(" + alias + ".project_id IN (" + strings.Join(qs, ",") + ")"
	if sc.predSQL != "" && runsAlias != "" {
		pred := sc.predSQL
		if runsAlias != "l" {
			// Rebind onto the CTE's testruns alias. The blind ReplaceAll
			// is safe for the same reason the Properties fragment rebind
			// is (see service.go): the predicate SQL is compiler-generated,
			// every literal rides as a BOUND argument — the only `l.`
			// tokens are the compiler's own table-alias references.
			pred = strings.ReplaceAll(pred, "l.", runsAlias+".")
		}
		w += " AND (" + pred + ")"
		args = append(args, sc.predArgs...)
	}
	w += ")"
	if orgSQL != "" {
		w = "(" + orgSQL + " AND " + w + ")"
		args = append(orgArgs, args...)
	}
	return w, args
}

// scopeBoundary compiles the standing-boundary half of the scope for a
// surface with the testruns alias `l` in scope (every boundary fragment
// compiles against `l` — same convention as visFragment). Real — the
// caller's own boundary (today's behavior); virtual — the per-member
// composition: bounded members carry their fragment ANDed onto their
// project equality, unbounded members appear as bare equality, OR'd
// together. "" when no boundary applies anywhere.
func (s *Service) scopeBoundary(ctx context.Context, sc *pscope) (string, []any, *ingest.APIError) {
	if sc.virtual == nil {
		vis, aerr := s.visibility(ctx, sc.org, sc.project)
		if aerr != nil {
			return "", nil, aerr
		}
		return visFragment(vis)
	}
	anyBounded := false
	for _, m := range sc.virtual.Members {
		if m.Vis.Active() {
			anyBounded = true
			break
		}
	}
	if !anyBounded {
		return "", nil, nil
	}
	parts := make([]string, 0, len(sc.virtual.Members))
	var args []any
	for _, m := range sc.virtual.Members {
		if m.Vis.Active() {
			fsql, fargs, err := m.Vis.RunWhere()
			if err != nil {
				return "", nil, visibilityErr("visibility-invalid",
					"a stored standing filter does not compile in member "+m.Project+": "+err.Error(),
					"an admin must fix or clear the assignment's standing_filter")
			}
			parts = append(parts, "(l.project_id = ? AND ("+fsql+"))")
			args = append(args, m.Project)
			args = append(args, fargs...)
		} else {
			parts = append(parts, "(l.project_id = ?)")
			args = append(args, m.Project)
		}
	}
	return "(" + strings.Join(parts, " OR ") + ")", args, nil
}

// virtualCaseFragment is the cases-surface half: a case is visible iff
// it appears in at least one run inside SOME member's boundary AND the
// virtual predicate. Bounded members carry the IN-subquery (the
// boundary grammar is testRun RSQL — and so is the predicate, which
// rides INSIDE the subquery, its own `l` alias, composing safely on a
// surface that walks test_cases and hosts no testruns row); an
// unbounded member contributes its bare project equality — the same
// per-member shape scopeBoundary gives the run-walking seams (without
// it, a mixed member set would under-serve: unbounded members' cases
// would vanish behind the bounded members' subqueries). No member
// bounded and no predicate: "" — the member set alone admits
// everything (real-project parity).
func virtualCaseFragment(sc *pscope) (string, []any, *ingest.APIError) {
	if sc.virtual == nil {
		return "", nil, nil
	}
	anyBounded := false
	for _, m := range sc.virtual.Members {
		if m.Vis.Active() {
			anyBounded = true
			break
		}
	}
	if !anyBounded && sc.predSQL == "" {
		return "", nil, nil // the member set alone admits everything
	}
	var parts []string
	var args []any
	for _, m := range sc.virtual.Members {
		bounded := m.Vis.Active()
		if !bounded && sc.predSQL == "" {
			parts = append(parts, "(c.project_id = ?)")
			args = append(args, m.Project)
			continue
		}
		inner := "r.project_id = ? AND r.hidden = 0 AND l.hidden = 0"
		iargs := []any{m.Project}
		if bounded {
			fsql, fargs, err := m.Vis.RunWhere()
			if err != nil {
				return "", nil, visibilityErr("visibility-invalid",
					"a stored standing filter does not compile in member "+m.Project+": "+err.Error(),
					"an admin must fix or clear the assignment's standing_filter")
			}
			inner += " AND (" + fsql + ")"
			iargs = append(iargs, fargs...)
		}
		if sc.predSQL != "" {
			inner += " AND (" + sc.predSQL + ")"
			iargs = append(iargs, sc.predArgs...)
		}
		parts = append(parts, "(c.project_id = ? AND c.id IN (SELECT r.case_id FROM test_results r "+
			"JOIN testruns l ON l.id = r.testrun_id WHERE "+inner+"))")
		args = append(args, m.Project)
		args = append(args, iargs...)
	}
	if len(parts) == 0 {
		return "", nil, nil
	}
	// The OR chain is wrapped: callers AND this fragment onto their
	// WHERE, and an unparenthesized `A AND p1 OR p2` would bind as
	// `(A AND p1) OR p2` — later members' rows bypassing the case-id /
	// member-set / explicit-filter conditions (each part is
	// parenthesized on its own; the JOIN must be too).
	return "(" + strings.Join(parts, " OR ") + ")", args, nil
}

// scopePredicates surfaces the boundary predicates shaping the caller's
// view (the suggestions lane): real — the caller's own; virtual — each
// member's, labeled with the member project.
func (sc *pscope) scopePredicates() []StandingPredicate {
	if sc.virtual == nil {
		return nil
	}
	var out []StandingPredicate
	for _, m := range sc.virtual.Members {
		for _, p := range m.Vis.Predicates() {
			out = append(out, StandingPredicate{
				Source:    m.Project + ":" + p.Source,
				Predicate: p.Predicate,
			})
		}
	}
	return out
}

// --- store -----------------------------------------------------------------------

// VirtualProject is one stored virtual project (members in display
// order). A virtual project IS a projects row (kind='virtual',
// add-orgs-tenancy rule 6): ids are pro_-prefixed like every project,
// the predicate + position live in the virtual_project_defs side table,
// and the slug namespace is shared with real projects per space.
type VirtualProject struct {
	ID        string
	Name      string
	Predicate string
	Position  int
	Members   []string
	// The space binding (add-space-scope, owner ruling 2026-11-09:
	// "virtual projects are space bound"): the ONE space every member
	// shares, stamped on the write paths (00039 column; NULL = every
	// member ungrouped). "" + no name = mixed rows (grandfathered
	// cross-space, read-only until their next write) — indistinguishable
	// from ungrouped BY DESIGN: a mixed binding is not a value anyone
	// may write, so the wire never carries one as if it were chosen.
	SpaceID   string
	SpaceName string
	// SpaceSlug (fix-ledger-go, the İ edge): the space's server-derived
	// URL slug, riding SpaceID like ProjectItem.SpaceSlug — the public
	// listing carries it so the client resolves healed slug segments
	// against the server's own value, never a mirrored grammar.
	SpaceSlug string
	// SpaceIcon (fix-nav-selectors): the bound space's icon URL ("" =
	// none — the letter fallback). Rides SpaceID like ProjectItem.
	SpaceIcon string
	CreatedAt int64
	UpdatedAt int64
	CreatedBy string
}

// VirtualStore is the admin CRUD + resolution store over the
// projects(kind='virtual') + virtual_project_defs shape (add-orgs-tenancy
// rule 6, replacing the 00021 virtual_projects table). Validation fails
// with *ingest.APIError (400/404/409); store failures fail with the plain
// error (callers refuse fail-closed).
type VirtualStore struct {
	db *db.DB
}

// NewVirtualStore builds the store.
func NewVirtualStore(d *db.DB) *VirtualStore { return &VirtualStore{db: d} }

// virtualErr is the store's validation error helper.
func virtualErr(status int, code, msg, guidance string) *ingest.APIError {
	return &ingest.APIError{Status: status, Code: code, Message: msg, Guidance: guidance}
}

// validatePredicate refuses a predicate that does not parse as testRun
// RSQL at write time (the seam fails closed later; write-time refusal
// names the parse error to the admin).
func validatePredicate(pred string) *ingest.APIError {
	if pred == "" {
		return nil
	}
	ast, err := ParseFilter(pred)
	if err != nil {
		return virtualErr(400, "bad-predicate", "predicate does not parse as testRun RSQL: "+err.Error(),
			"use the testRun filter grammar (e.g. label.repo==backend)")
	}
	if ast == nil {
		return virtualErr(400, "bad-predicate", "predicate is not a usable filter",
			"use the testRun filter grammar (e.g. label.repo==backend)")
	}
	return nil
}

// validateMembers refuses empty ids, unknown projects, cross-org
// members (rule B3: a virtual project spans ONLY its own org) and
// virtual-of-virtual (the cycle guard): members must be REAL projects
// of the SAME org. SPACE BOUND (add-space-scope, owner ruling
// 2026-11-09: "virtual projects are space bound"): every member must
// resolve to the SAME space — NULL counts as its own value (all
// ungrouped is fine; ungrouped + spaced is not); a mixed set is
// refused naming each member with its space. Duplicate entries are
// DEDUPLICATED preserving first-seen order (the spec's law) — the
// deduped list is returned (with the shared binding and its name)
// and callers store exactly what was validated.
func (v *VirtualStore) validateMembers(ctx context.Context, org string, members []string) ([]string, string, string, *ingest.APIError) {
	if len(members) == 0 {
		return nil, "", "", virtualErr(400, "bad-members", "a virtual project needs at least one member project",
			"list the real project ids this view spans")
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(members))
	space, spaceName := "", "" // the binding: "" = ungrouped (NULL's own value)
	for _, m := range members {
		if m == "" {
			return nil, "", "", virtualErr(400, "bad-members", "member project ids must not be empty", "")
		}
		if seen[m] {
			continue // deduplicated, first occurrence wins
		}
		seen[m] = true
		var kind, morg, mspace, msname string
		err := v.db.Read.QueryRowContext(ctx, v.db.Rebind(
			`SELECT p.kind, p.org_id, COALESCE(p.space_id, ''), COALESCE(sp.name, '')
			 FROM projects p LEFT JOIN spaces sp ON sp.id = p.space_id
			 WHERE p.id = ?`), m).Scan(&kind, &morg, &mspace, &msname)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, "", "", virtualErr(400, "bad-members", "member project "+m+" does not exist",
				"create the project first, or check the id")
		}
		if err != nil {
			return nil, "", "", virtualErr(500, "internal", "member check failed: "+err.Error(), "")
		}
		if kind == "virtual" {
			return nil, "", "", virtualErr(400, "bad-members", "member "+m+" is a virtual project — virtual-of-virtual is refused (cycle)",
				"list only REAL projects as members")
		}
		if org != "" && morg != org {
			return nil, "", "", virtualErr(400, "bad-members", "member "+m+" belongs to another org — cross-org virtual projects are refused",
				"a virtual project may only join projects within its own org")
		}
		if len(out) > 0 && mspace != space {
			// The one-space law: name EVERY member of the diverging set
			// with its resolved space — the admin sees the full mix, not
			// just the member that tripped the comparison.
			return nil, "", "", virtualErr(400, "cross-space-members",
				"a virtual project's members must share one space — "+v.memberSpaceList(ctx, append(out, m)),
				"pick members from a single space (or leave them all ungrouped); existing cross-space virtual projects must be repaired before their next write")
		}
		space, spaceName = mspace, msname
		out = append(out, m)
	}
	return out, space, spaceName, nil
}

// memberSpaceList renders "id (space Name)" for every member, "id
// (ungrouped)" for NULL-space members — the honest offender list of a
// cross-space refusal (names, not bare ids; unknown spaces render their
// id). Read failures degrade to the bare id (validation still refuses:
// the caller only reaches here after the divergence was proven).
func (v *VirtualStore) memberSpaceList(ctx context.Context, members []string) string {
	parts := make([]string, len(members))
	for i, m := range members {
		var sid, name string
		err := v.db.Read.QueryRowContext(ctx, v.db.Rebind(
			`SELECT COALESCE(p.space_id, ''), COALESCE(sp.name, '')
			 FROM projects p LEFT JOIN spaces sp ON sp.id = p.space_id
			 WHERE p.id = ?`), m).Scan(&sid, &name)
		if err != nil {
			parts[i] = m
			continue
		}
		if sid == "" {
			parts[i] = m + " (ungrouped)"
		} else if name != "" {
			parts[i] = m + " (" + name + ")"
		} else {
			parts[i] = m + " (" + sid + ")"
		}
	}
	return strings.Join(parts, ", ")
}

// Create validates and stores a virtual project in one org (admin
// action; actor is the audit actor string; the org comes from the
// creating principal's resolved context — members must live in it,
// rule B3). The id is minted pro_-prefixed.
func (v *VirtualStore) Create(ctx context.Context, org, name string, members []string, predicate string, position int, actor string) (*VirtualProject, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, virtualErr(400, "bad-name", "name must not be empty", "")
	}
	if model.IDKind(org) != model.PrefixOrg {
		return nil, virtualErr(400, "bad-org", "org must be an org_ id (got "+org+")",
			"the virtual project is created in the caller's org")
	}
	if aerr := validatePredicate(predicate); aerr != nil {
		return nil, aerr
	}
	members, space, spaceName, aerr := v.validateMembers(ctx, org, members)
	if aerr != nil {
		return nil, aerr
	}
	now := time.Now().UnixMilli()
	vp := &VirtualProject{ID: model.NewID(model.PrefixProject), Name: name,
		Predicate: predicate, Position: position, Members: members,
		SpaceID: space, SpaceName: spaceName,
		CreatedAt: now, UpdatedAt: now, CreatedBy: actor}
	tx, err := v.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, v.db.Rebind(
		`INSERT INTO projects (id, org_id, slug, kind, name, created_at)
		 VALUES (?, ?, ?, 'virtual', ?, ?)`),
		vp.ID, org, vp.Name, vp.Name, vp.CreatedAt); err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return nil, virtualErr(409, "name-taken", "a virtual project named "+name+" already exists", "")
		}
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, v.db.Rebind(
		`INSERT INTO virtual_project_defs (project_id, org_id, predicate, position, space_id, created_by, created_at, updated_at)
		 VALUES (?, ?, ?, ?, NULLIF(?, ''), ?, ?, ?)`),
		vp.ID, org, vp.Predicate, vp.Position, vp.SpaceID, vp.CreatedBy, vp.CreatedAt, vp.UpdatedAt); err != nil {
		return nil, err
	}
	for i, m := range members {
		if _, err := tx.ExecContext(ctx, v.db.Rebind(
			`INSERT INTO virtual_project_members (vp_id, project_id, position) VALUES (?, ?, ?)`),
			vp.ID, m, i); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return vp, nil
}

// Update patches a virtual project (nil fields unchanged; members nil =
// unchanged, else fully replaced). UpdatedAt bumps; CreatedBy stays.
// org scopes the row: a foreign-org virtual project is the same 404 as
// an unknown one ("" = the operator scope).
//
// SPACE BOUND (add-space-scope): EVERY write validates the EFFECTIVE
// member set against the one-space law — replaced members when given,
// the stored set otherwise — and re-stamps the binding from it. A
// grandfathered cross-space row therefore refuses every edit (rename
// included) until its members share a space again; a compliant row
// whose members moved space since the last write self-heals its
// binding on save.
func (v *VirtualStore) Update(ctx context.Context, org, id string, name *string, members []string, predicate *string, position *int, actor string) (*VirtualProject, error) {
	cur, err := v.Get(ctx, org, id)
	if err != nil {
		return nil, err
	}
	if name != nil {
		n := strings.TrimSpace(*name)
		if n == "" {
			return nil, virtualErr(400, "bad-name", "name must not be empty", "")
		}
		cur.Name = n
	}
	pred := cur.Predicate
	if predicate != nil {
		pred = *predicate
	}
	if aerr := validatePredicate(pred); aerr != nil {
		return nil, aerr
	}
	cur.Predicate = pred
	if position != nil {
		cur.Position = *position
	}
	replaceMembers := members != nil
	eff := cur.Members
	if replaceMembers {
		eff = members
	}
	// The one-space law runs on the EFFECTIVE set: nil members revalidate
	// the stored set (a grandfathered cross-space row is refused until
	// repaired; a compliant row re-derives its binding on every save).
	deduped, space, spaceName, vaerr := v.validateMembers(ctx, firstNonEmpty(org, v.orgOfVirtual(ctx, id)), eff)
	if vaerr != nil {
		return nil, vaerr
	}
	cur.Members = deduped
	cur.SpaceID, cur.SpaceName = space, spaceName
	cur.UpdatedAt = time.Now().UnixMilli()
	tx, err := v.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, v.db.Rebind(
		`UPDATE projects SET name = ?, slug = ? WHERE id = ? AND kind = 'virtual'`),
		cur.Name, cur.Name, id); err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return nil, virtualErr(409, "name-taken", "a virtual project named "+cur.Name+" already exists", "")
		}
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, v.db.Rebind(
		`UPDATE virtual_project_defs SET predicate = ?, position = ?, space_id = NULLIF(?, ''), updated_at = ? WHERE project_id = ?`),
		cur.Predicate, cur.Position, cur.SpaceID, cur.UpdatedAt, id); err != nil {
		return nil, err
	}
	if replaceMembers {
		if _, err := tx.ExecContext(ctx, v.db.Rebind(
			`DELETE FROM virtual_project_members WHERE vp_id = ?`), id); err != nil {
			return nil, err
		}
		for i, m := range cur.Members {
			if _, err := tx.ExecContext(ctx, v.db.Rebind(
				`INSERT INTO virtual_project_members (vp_id, project_id, position) VALUES (?, ?, ?)`),
				id, m, i); err != nil {
				return nil, err
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return cur, nil
}

// Delete removes a virtual project (members cascade). False = no such
// id in the caller's org.
func (v *VirtualStore) Delete(ctx context.Context, org, id string) (bool, error) {
	where, args := `id = ? AND kind = 'virtual'`, []any{id}
	if org != "" {
		where += ` AND org_id = ?`
		args = append(args, org)
	}
	res, err := v.db.Write.ExecContext(ctx, v.db.Rebind(
		`DELETE FROM projects WHERE `+where), args...)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// ErrVirtualNotFound names a missing virtual project.
var ErrVirtualNotFound = errors.New("virtual project not found")

// Get loads one virtual project with its members in order. org (when
// non-empty) scopes the read — a foreign-org virtual project is the same
// 404 as an unknown one. The space binding rides the defs row (00039):
// a joined space name when bound, ""/"" when ungrouped — and ""/"" also
// for grandfathered mixed rows (a mixed binding is not a writable
// value; the wire never presents one as if it were chosen).
func (v *VirtualStore) Get(ctx context.Context, org, id string) (*VirtualProject, error) {
	vp := &VirtualProject{}
	var iconHash string
	where, args := `p.id = ?`, []any{id}
	if org != "" {
		where += ` AND p.org_id = ?`
		args = append(args, org)
	}
	err := v.db.Read.QueryRowContext(ctx, v.db.Rebind(
		`SELECT p.id, p.name, d.predicate, d.position, COALESCE(d.space_id, ''), COALESCE(sp.name, ''),
				COALESCE(sp.slug, ''), COALESCE(sp.icon_hash, ''),
				d.created_at, d.updated_at, d.created_by
			 FROM projects p JOIN virtual_project_defs d ON d.project_id = p.id
			 LEFT JOIN spaces sp ON sp.id = d.space_id
			 WHERE `+where+` AND p.kind = 'virtual'`), args...).
		Scan(&vp.ID, &vp.Name, &vp.Predicate, &vp.Position, &vp.SpaceID, &vp.SpaceName, &vp.SpaceSlug, &iconHash,
			&vp.CreatedAt, &vp.UpdatedAt, &vp.CreatedBy)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, virtualErr(404, "virtual-project-not-found",
			"no virtual project "+id, "")
	}
	if err != nil {
		return nil, err
	}
	vp.SpaceIcon = auth.SpaceIconURL(vp.SpaceID, iconHash)
	vp.Members, err = v.members(ctx, id)
	if err != nil {
		return nil, err
	}
	return vp, nil
}

func (v *VirtualStore) members(ctx context.Context, id string) ([]string, error) {
	rows, err := v.db.Read.QueryContext(ctx, v.db.Rebind(
		`SELECT project_id FROM virtual_project_members WHERE vp_id = ? ORDER BY position, project_id`), id)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := []string{}
	for rows.Next() {
		var m string
		if err := rows.Scan(&m); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// List loads the org's virtual projects (substring search over
// id+name; "" org = every org, the operator scope).
func (v *VirtualStore) List(ctx context.Context, org, q string) ([]*VirtualProject, error) {
	sqlStr := `SELECT p.id FROM projects p JOIN virtual_project_defs d ON d.project_id = p.id
		WHERE p.kind = 'virtual'`
	var args []any
	if org != "" {
		sqlStr += ` AND p.org_id = ?`
		args = append(args, org)
	}
	if q != "" {
		sqlStr += ` AND (p.id LIKE ? OR p.name LIKE ?)`
		args = append(args, "%"+q+"%", "%"+q+"%")
	}
	sqlStr += ` ORDER BY d.position, p.name`
	rows, err := v.db.Read.QueryContext(ctx, v.db.Rebind(sqlStr), args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	idsList := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		idsList = append(idsList, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]*VirtualProject, 0, len(idsList))
	for _, id := range idsList {
		vp, err := v.Get(ctx, org, id)
		if err != nil {
			return nil, err
		}
		out = append(out, vp)
	}
	return out, nil
}

// orgOfVirtual resolves a virtual project's org ("" when unknown — the
// operator path falls back to per-member org checks).
func (v *VirtualStore) orgOfVirtual(ctx context.Context, id string) string {
	var org string
	_ = v.db.Read.QueryRowContext(ctx, v.db.Rebind(
		`SELECT org_id FROM projects WHERE id = ? AND kind = 'virtual'`), id).Scan(&org)
	return org
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
