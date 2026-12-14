package auth

import (
	"context"
	"fmt"
	"sort"
	"strings"
)

// Personal access tokens (add-user-management PAT slice): a login user
// mints their own API key through the me plane. A PAT is an ORDINARY key
// row - same hashing, revocation, rate caps, pin support - with one rule:
// its power is CAPPED AT MINT to the minter's own effective access
// (enforced at mint, not just at use - a later role demotion narrows the
// USER immediately, and the PAT never held more than they did).
//
// Ceiling semantics (recorded in the change's design.md):
//   - excess scopes → 400 naming the excess scope (refuse, never silently
//     clamp - the same honesty as the 403-that-names-the-missing-scope)
//   - scopes omitted → the INTERSECTION of the minter's effective scopes
//     across the token's projects ("exactly as capable as me, everywhere
//     it reaches")
//   - projects omitted → all the minter's assigned projects; narrowing to
//     a subset is allowed, foreign projects are refused
//   - global-admin minters may mint anything (they hold *), including
//     unrestricted tokens
//
// MCP story: a PAT (or the login session) is the Bearer for `testo mcp` -
// a viewer's PAT is a read-only agent key by construction.

// PAT mint errors (mapped to honest 400s by the server).
var (
	// ErrPATNotUser: the me-plane token surface needs a login session -
	// admin tokens and API keys have no "personal" to delegate.
	ErrPATNotUser = fmt.Errorf("auth: personal tokens need a login session (this principal is not a user)")
	// ErrPATNoProjects: a role-less user has nothing to delegate.
	ErrPATNoProjects = fmt.Errorf("auth: you have no assigned projects - nothing a personal token could do")
	// ErrPATScopeExcess names the requested scope beyond the ceiling.
	ErrPATScopeExcess = fmt.Errorf("auth: scope beyond your own")
	// ErrPATProjectForeign names a requested project outside the minter's
	// assignments.
	ErrPATProjectForeign = fmt.Errorf("auth: project not assigned to you")
)

// patCeiling validates the requested (scopes, projects) against the
// principal's effective access and returns the final mint shape.
func patCeiling(p *Principal, scopes, projects []string) ([]string, []string, error) {
	if p == nil || p.Kind != KindUser {
		return nil, nil, ErrPATNotUser
	}
	if p.InstanceAdmin {
		// Holds the operations plane; content rides the org membership like
		// anyone else's. A PAT minted by an instance admin may carry the
		// wildcard (deliberate — the operator delegates deliberately).
		if len(scopes) == 0 {
			scopes = []string{"*"}
		}
		return scopes, projects, nil // projects empty = all (the operator contract)
	}
	if len(p.Projects) == 0 && p.OrgRole == "" {
		return nil, nil, ErrPATNoProjects
	}
	// Project narrowing: every requested project must be assigned. For an
	// org MEMBER an empty list means the org's projects — the token is
	// org-bound anyway (rule B6: MintPAT stamps the minter's org), so the
	// org gate contains an org-wide PAT exactly like a narrowed one.
	final := projects
	if len(final) == 0 {
		final = p.Projects
	} else {
		for _, want := range final {
			if !p.AllowedProject(want) {
				return nil, nil, fmt.Errorf("%w: %s", ErrPATProjectForeign, want)
			}
		}
	}
	// The ceiling: the token's scopes must be granted in EVERY project the
	// token reaches (a key's scopes are flat across its projects - granting
	// alpha's editor powers inside a beta-reaching token would exceed the
	// minter's beta access).
	//
	// Wildcard SOURCE, not just shape: a role-sourced project wildcard
	// (the project-admin role expands to the flat `*`) covers PROJECT
	// routes only - it never certifies admin-plane (KindGlobal)
	// resources for a PAT. Without this rule a delegated project/space
	// admin could self-mint tokens carrying explicit admin scopes
	// (users:write, keys:write, …) that the middleware's KindGlobal
	// wildcard gate deliberately admits as "admin-issued" narrow grants
	// (run-4 HIGH: full instance takeover). Only an explicit
	// resource-matching grant (an admin-issued delegation) or the
	// global-admin flag may carry those onto a PAT.
	grantsInEvery := func(required Scope) bool {
		// Partial wildcards (`*:write`, `*:read`, ...) are admin-plane
		// too (fix round: the reviewer's probe minted *:write as a
		// project admin and POSTed /api/v1/admin/users with it, reaching
		// the takeover sink). A `*` RESOURCE never rides a role-sourced
		// project wildcard - only the instance-admin early-return above
		// may mint wildcard resources onto a PAT.
		if required.Resource == "*" {
			return false
		}
		// ORG CONTENT (add-rbac-model): the org role's bundle covers every
		// project of the org — it certifies exactly like an override in
		// every project the token reaches.
		if p.OrgScopes.Grants(required) {
			return true
		}
		// GOVERNANCE scopes (members, groups, org settings): the org
		// admin/owner bundle may certify its own admin-plane resources —
		// delegating membership management to a machine token is the
		// admin's deliberate act (every use still audits by actor).
		if adminResources[required.Resource] && p.GovScopes.Grants(required) {
			return true
		}
		// ORG-WIDE TOKENS (final empty, org member): the token reaches every
		// project of the org, and org projects cannot be enumerated at mint —
		// so a scope is certified only by the ORG-PLANE bundles (content or
		// governance). Override-only powers (developer@alpha) must narrow the
		// token to their override projects; they never ride an org-wide mint.
		if len(final) == 0 {
			if p.OrgScopes.Grants(required) || p.GovScopes.Grants(required) {
				return true
			}
			return false
		}
		for _, proj := range final {
			set := p.ProjectScopes[proj]
			// adminResources AND the global-only scopes (INV-3A,
			// add-invariants-fixes): a role-sourced wildcard (the
			// project-admin `*`) never certifies these — only an explicit
			// resource-matching grant in every project the token reaches
			// (a deliberate delegation) may carry them onto a PAT.
			if adminResources[required.Resource] || globalOnlyScopes[required] {
				explicit := false
				for _, sc := range set {
					if sc.Resource == required.Resource && (sc.Action == required.Action || sc.Action == "*") {
						explicit = true
					}
				}
				if !explicit {
					return false
				}
				continue
			}
			if !set.Grants(required) {
				return false
			}
		}
		return true
	}
	if len(scopes) == 0 {
		// Default: the intersection across the token's projects. Derived
		// from the flat scope grammar - for each scope the user holds
		// anywhere, keep it only if it is granted everywhere the token
		// reaches (grantsInEvery over the effective union).
		inter := map[string]bool{}
		for _, sc := range p.Scopes {
			if grantsInEvery(sc) {
				inter[sc.Resource+":"+sc.Action] = true
			}
		}
		if len(inter) == 0 {
			return nil, nil, fmt.Errorf("auth: no scopes common to %s - narrow the projects or name the scopes explicitly",
				strings.Join(final, ", "))
		}
		out := make([]string, 0, len(inter))
		for s := range inter {
			out = append(out, s)
		}
		sort.Strings(out)
		return out, final, nil
	}
	parsed, err := ParseScopeSet(scopes)
	if err != nil {
		return nil, nil, err
	}
	for _, sc := range parsed {
		// A requested *-RESOURCE scope is admin-plane by construction
		// (fix-round bypass: `*:write` has resource "*", which
		// adminResources does not carry, so it fell through to
		// set.Grants and the role-sourced `*:*` certified it; the
		// minted PAT then passed the KindGlobal gate because
		// Scope{"*","write"}.Grants(ScopeAll) is false - demonstrated
		// takeover via POST /api/v1/admin/users). No non-global minter
		// may REQUEST one; the full `*` rides the same rule. The derived
		// default (scopes omitted) still intersects to `*` for
		// project-admins - that shape the middleware's KindGlobal gate
		// contains.
		if sc.Resource == "*" {
			return nil, nil, fmt.Errorf("%w: %s (a wildcard-resource scope needs the global-admin flag)",
				ErrPATScopeExcess, sc.Resource+":"+sc.Action)
		}
		if !grantsInEvery(sc) {
			return nil, nil, fmt.Errorf("%w: %s (your roles do not carry it in every project the token reaches)",
				ErrPATScopeExcess, sc.Resource+":"+sc.Action)
		}
	}
	return parsed.Strings(), final, nil
}

// MintPAT mints a personal access token for the login-session principal:
// ceiling-validated, keyed to the minter (created_by = user:<id> - the
// me-plane lists and revokes filter on it). The PAT is ORG-SCOPED to
// the minter (rule B6: a PAT never works across orgs — the middleware's
// org gate enforces it at use even for wildcard scopes). The token
// returns exactly once.
func (s *KeyStore) MintPAT(ctx context.Context, p *Principal, name string, scopes, projects []string) (string, *KeyRecord, error) {
	finalScopes, finalProjects, err := patCeiling(p, scopes, projects)
	if err != nil {
		return "", nil, err
	}
	return s.Create(ctx, NewKey{
		Name: name, Org: p.OrgID, Projects: finalProjects, Scopes: finalScopes,
		CreatedBy: p.Actor(),
	}, nil)
}

// ListPATs returns the principal's own keys (created_by == the actor; no
// hashes, no tokens).
func (s *KeyStore) ListPATs(ctx context.Context, p *Principal) ([]*KeyRecord, error) {
	keys, err := s.List(ctx, p.OrgID)
	if err != nil {
		return nil, err
	}
	out := make([]*KeyRecord, 0, len(keys))
	for _, k := range keys {
		if k.CreatedBy == p.Actor() {
			out = append(out, k)
		}
	}
	return out, nil
}

// RevokePAT revokes one of the principal's own keys (ownership checked
// before the flip; revocation itself is the ordinary immediate-effect
// path). Returns false for unknown AND foreign keys alike - no oracle
// which one it was.
func (s *KeyStore) RevokePAT(ctx context.Context, p *Principal, id string) (bool, error) {
	rec, err := s.Get(ctx, p.OrgID, id)
	if err != nil || rec.CreatedBy != p.Actor() {
		return false, nil
	}
	// The resolved row's own org (the ownership check above already
	// bound it to the caller's plane; rec.OrgID carries it forward).
	return s.Revoke(ctx, rec.OrgID, id)
}
