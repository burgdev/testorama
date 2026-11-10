package auth

import (
	"fmt"
	"strings"
)

// Scope is one resource:action grant of the suite-wide grammar (spec 08):
// `results:write`, `read:*`, `*`, … The resource `read` with any action is
// the viewer wildcard: `read:*` grants the read action on every resource.
type Scope struct {
	Resource string
	Action   string
}

// ScopeAll is the admin wildcard (* = *:*).
var ScopeAll = Scope{Resource: "*", Action: "*"}

// ParseScope parses and validates one scope token.
func ParseScope(raw string) (Scope, error) {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "*" {
		return ScopeAll, nil
	}
	i := strings.IndexByte(s, ':')
	if i <= 0 || i == len(s)-1 {
		return Scope{}, fmt.Errorf("invalid scope %q (want resource:action, read:* or *)", raw)
	}
	sc := Scope{Resource: s[:i], Action: s[i+1:]}
	if !validScopePart(sc.Resource) || !validScopePart(sc.Action) {
		return Scope{}, fmt.Errorf("invalid scope %q (parts must be [a-z0-9_-], * or read:*)", raw)
	}
	return sc, nil
}

func validScopePart(p string) bool {
	if p == "*" {
		return true
	}
	if p == "" || len(p) > 48 {
		return false
	}
	for _, c := range p {
		if !(c == '-' || c == '_' || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9')) {
			return false
		}
	}
	return true
}

// ParseScopeSet validates a scope list and returns the parsed, de-duplicated
// set. An empty list is invalid — keys carry explicit scope sets.
func ParseScopeSet(list []string) (ScopeSet, error) {
	if len(list) == 0 {
		return nil, fmt.Errorf("scope set must not be empty (want e.g. [results:write read:*] or [*])")
	}
	seen := map[string]bool{}
	out := make([]Scope, 0, len(list))
	for _, raw := range list {
		sc, err := ParseScope(raw)
		if err != nil {
			return nil, err
		}
		k := sc.Resource + ":" + sc.Action
		if !seen[k] {
			seen[k] = true
			out = append(out, sc)
		}
	}
	return out, nil
}

// Grants reports whether the scope set contains required.
func (set ScopeSet) Grants(required Scope) bool {
	for _, sc := range set {
		if sc.Grants(required) {
			return true
		}
	}
	return false
}

// adminResources are the admin-surface resources (spec 08 role table:
// viewer reads queries/events/reports — NOT key/settings/audit/config
// management). `read:*` never unlocks these; they need explicit scopes
// or the full wildcard.
var adminResources = map[string]bool{
	"keys": true, "settings": true, "audit": true, "config": true, "plugins": true,
	"users": true, "groups": true, // user/group management (add-user-management)
	"notify":           true, // subscription management carries other people's addresses (add-notifications)
	"virtual-projects": true, // instance-level view objects (add-virtual-projects) — read:* never unlocks
	"spaces":           true, // space management (add-spaces) — admin-bundled: read:* never unlocks
	"usage":            true, // org-wide storage analytics (add-storage-analytics-retention) — admin-plane reads are audited
	"orgs":             true, // the tenancy root (add-orgs-tenancy slice 3) — read:* never unlocks org CRUD
	"org-settings":     true, // the org settings tier (add-orgs-tenancy slice 3) — governance-bundled, read:* never unlocks
}

// globalOnlyScopes are scopes whose ONLY routes are KindGlobal (INV-3A,
// add-invariants-fixes): a role-sourced project wildcard must never
// certify them onto a PAT (grantsInEvery treats them like adminResources
// — explicit resource-matching grants only). Unlike adminResources they
// are NOT withheld from the viewer alias: their resource may carry
// lower-plane read routes (projects:read rides KindProjectList — the
// listing every member reads through `read:*`), so the resource as a
// whole cannot join adminResources; the constraint is exactly the
// (resource, action) pairs with global-only reach. Rationale: the
// project-admin role expands to a flat `*` that covers PROJECT routes
// only (the run-4 lesson); the middleware's KindGlobal star gate blocks
// the minter's session, so a PAT explicitly naming such a scope would
// exceed its minter — instance-wide powers by delegated admins are a
// deliberate admin-issued grant, never a self-mint.
var globalOnlyScopes = map[Scope]bool{
	{Resource: "projects", Action: "write"}: true, // POST /api/v1/projects — instance-wide creation (row sprawl, id namesquatting)
}

// Grants reports whether one held scope covers the required one:
// resource and action match exactly or via wildcard, plus the viewer
// alias — `read:*` (resource "read") grants the read action on any
// non-admin resource (spec 08 role table: viewer = read:*).
func (s Scope) Grants(required Scope) bool {
	resOK := s.Resource == "*" || s.Resource == required.Resource
	if !resOK && required.Action == "read" && s.Resource == "read" && !adminResources[required.Resource] {
		resOK = true // read:* / read:read cover X:read for non-admin X
	}
	actOK := s.Action == "*" || s.Action == required.Action
	return resOK && actOK
}

// ScopeSet is a parsed set of scopes held by a principal.
type ScopeSet []Scope

// Strings renders the set back to wire form (sorted, stable).
func (set ScopeSet) Strings() []string {
	out := make([]string, 0, len(set))
	for _, sc := range set {
		out = append(out, sc.Resource+":"+sc.Action)
	}
	return out
}

// Key roles (spec 08 role table — UI sugar over scope sets for API keys;
// the middleware only ever checks resource:action). viewer/editor/admin
// names are shared with the project-role vocabulary below; triager is
// key-only legacy.
const (
	RoleTriager = "triager"
)

// DefaultKeyScopes is the default scope set of a newly created API key
// (spec 08: `results:write read:*` on one project).
var DefaultKeyScopes = []string{"results:write", "read:*"}

// Project roles (add-user-management; reshaped by add-rbac-model): the
// per-project OVERRIDE vocabulary assigned through groups or direct user
// assignment. A role IS a scope bundle — the middleware still only ever
// checks resource:action; the bundle expands at assignment-resolution
// time (internal/auth users.go). add-rbac-model: the ORG role
// (org_members.role) is the default across all org projects — these rows
// only RAISE the effective role (max(org role, override)); "editor" was
// renamed "developer" (the user-approved GitLab muscle memory).
//
// viewer     reads within visibility
// developer  viewer + triage (defects, links, requirement links) + personal
//
//	saved filters (was "editor" pre-RBAC)
//
// maintainer developer + project settings (imports, requirements config,
//
//	trackers, label registry, group/project saved filters) —
//	bypasses standing filters (must see all to configure)
//
// admin      maintainer + every scope WITHIN the assigned projects (the
//
//	flat `*` covers project routes only — under add-rbac-model the
//	project-admin star folds to org-governance semantics for plane
//	questions and NEVER opens the instance plane)
//
// service    narrow write scopes for machine principals — the API-key
//
//	model formalized; named service, not ci/agent (executor-name
//	collision); stays scope-based, never a role in the max lattice
const (
	RoleViewer     = "viewer"
	RoleDeveloper  = "developer" // was "editor" (add-rbac-model rename)
	RoleMaintainer = "maintainer"
	RoleAdmin      = "admin"
	RoleService    = "service"
)

// ProjectRoles is the complete per-project role vocabulary.
var ProjectRoles = []string{RoleViewer, RoleDeveloper, RoleMaintainer, RoleAdmin, RoleService}

// ValidProjectRole reports whether role is part of the project-role
// vocabulary (the CHECK constraints in 00019 mirror this list).
func ValidProjectRole(role string) bool {
	switch role {
	case RoleViewer, RoleDeveloper, RoleMaintainer, RoleAdmin, RoleService:
		return true
	}
	return false
}

// ProjectRoleScopes maps a project role to its scope bundle.
//
// Coarse-grammar decisions (the scope table is resource:action — there is
// no links:write):
//   - editor carries requirements:write for requirement LINKS; that also
//     opens requirement entity writes. Accepted coarseness (documented in
//     openspec add-user-management design.md), narrowing would need a new
//     scope resource.
//   - maintainer carries imports:write + tracker:write + project-settings:
//     write — the "project settings" parenthetical of the approved role
//     table. It does NOT carry testruns:write/uploads:lines: manual
//     attachment uploads and run closing stay key/maintainer-via-key
//     territory. schedules:write joins with add-scheduling: a schedule
//     fires server-side fetches with server-held credentials on its own
//     cadence — the same sensitivity class as imports:write (an editor
//     must not arm one; a viewer key can still READ via read:*).
//   - service carries NO read wildcard: the approved table says "own-run
//     reads", which needs the standing-filter machinery (slice 3); until
//     then machine principals that must read use a key or a viewer role.
//     ONE narrow exception (review fix): `uploads:read` — the CI lane's
//     batch-status poll (GET /api/v1/uploads/{id}). Batch ids are
//     unguessable and project-isolated via ResolveUploadProject (the
//     tus-HEAD / remote-import-status precedents), so the service role
//     can run its full lane: upload → poll → finish.
func ProjectRoleScopes(role string) ([]string, bool) {
	viewer := []string{"read:*"}
	developer := append(append([]string{}, viewer...),
		"defects:write", "triage:write", "mutes:write", "filters:write", "requirements:write", "dashboards:write",
		"comments:write", // case collaboration (add-case-collaboration): developer+ roles comment
		"testcases:hide") // case hiding (add-deletion-hiding): a case is a triage object — developer+ may hide one (runs/results stay maintainer)
	maintainer := append(append([]string{}, developer...),
		"project-settings:write", "imports:write", "tracker:write", "schedules:write",
		"testruns:hide") // run/result hiding (add-deletion-hiding): rewriting which runs count is a maintainer action
	switch role {
	case RoleViewer:
		return viewer, true
	case RoleDeveloper:
		return developer, true
	case RoleMaintainer:
		return maintainer, true
	case RoleAdmin:
		// The full wildcard — but ROLE-sourced: it covers project routes
		// (GrantsIn within assigned projects) and never the no-project
		// admin plane. The middleware's plane gates enforce that; only the
		// instance_admin flag is the operations-plane variant.
		return []string{"*"}, true
	case RoleService:
		return []string{"results:write", "testruns:write", "imports:write", "uploads:read"}, true
	default:
		return nil, false
	}
}

// BypassesStandingFilters reports whether the role must see everything in
// a project to configure it (maintainer/admin write project settings —
// the standing-filter boundary is for the managed viewers, never the
// managers). The visibility slice consults this on the effective role set.
// add-rbac-model: this is the PROJECT-override lane; the org lane has its
// own law (OrgRoleBypassesStandingFilters) — a content-blind org admin
// NEVER bypasses (the user-approved ruling).
func BypassesStandingFilters(role string) bool {
	return role == RoleMaintainer || role == RoleAdmin
}

// --- org roles (add-rbac-model plane 1) ---------------------------------------
//
// The membership roles of org_members.role — the DEFAULT role across all
// org projects (per-project overrides only raise). Two DIFFERENT planes,
// never one ladder:
//
//	content (project routes)    viewer < developer < maintainer < owner
//	governance (members/groups/ owner, admin
//	org settings)
//
// org admin is CONTENT-BLIND by construction (the user ruling: "Cleaner
// tenant story" — grant a project role when diagnosis is needed); org
// owner carries the content wildcard ("everything below") plus the full
// governance set. The org-maintainer bundle adds projects:write — the
// proposal's "create/archive projects" rung (POST /api/v1/projects is
// org-scoped through the stamped context).
const (
	OrgOwner      = "owner"
	OrgAdmin      = "admin"
	OrgMaintainer = "maintainer"
	OrgDeveloper  = "developer"
	OrgViewer     = "viewer"
)

// OrgRoles is the complete org-membership vocabulary (org_members CHECK).
var OrgRoles = []string{OrgOwner, OrgAdmin, OrgMaintainer, OrgDeveloper, OrgViewer}

// ValidOrgRole reports whether role is part of the org-role vocabulary.
func ValidOrgRole(role string) bool {
	switch role {
	case OrgOwner, OrgAdmin, OrgMaintainer, OrgDeveloper, OrgViewer:
		return true
	}
	return false
}

// ContentRank places a role on the CONTENT ladder (the max() of the
// effective-role law). 0 = no content access: org admin (content-blind
// by ruling) and every non-role shape. A project-override maps onto the
// same ladder (ProjectOverrideRank).
func ContentRank(role string) int {
	switch role {
	case OrgViewer:
		return 1
	case OrgDeveloper:
		return 2
	case OrgMaintainer:
		return 3
	case OrgOwner:
		return 4 // "everything below": the full content wildcard
	default:
		return 0 // org admin (governance-only), unknown, service (scope-based)
	}
}

// ProjectOverrideRank maps a project-override role onto the content
// ladder. viewer→Viewer, developer→Developer, maintainer→Maintainer,
// admin→4 (the org Owner/Admin semantics fold: the project-admin star
// is the everything-rung WITHIN that project), service→0 (scope-based,
// never a role in the lattice — its bundle rides alongside).
func ProjectOverrideRank(role string) int {
	switch role {
	case RoleViewer:
		return 1
	case RoleDeveloper:
		return 2
	case RoleMaintainer:
		return 3
	case RoleAdmin:
		return 4
	default:
		return 0
	}
}

// OrgContentScopes is the CONTENT bundle an org role carries across EVERY
// project of the org (Principal.GrantsIn unions it with per-project
// overrides). The empty set for org admin is the content-blind ruling —
// not a bug: governance never reads test content.
func OrgContentScopes(role string) ([]string, bool) {
	switch role {
	case OrgViewer:
		return []string{"read:*"}, true
	case OrgDeveloper:
		return ProjectRoleScopes(RoleDeveloper)
	case OrgMaintainer:
		scopes, _ := ProjectRoleScopes(RoleMaintainer)
		return append(append([]string{}, scopes...), "projects:write"), true
	case OrgOwner:
		return []string{"*"}, true
	case OrgAdmin:
		return nil, true // content-blind (the user ruling)
	default:
		return nil, false
	}
}

// OrgGovScopes is the GOVERNANCE bundle (members, groups, org settings).
// Owner and admin carry it; nobody else — and no content role ever grows
// it (the governance/content split enforced at the bundle seam).
func OrgGovScopes(role string) ([]string, bool) {
	switch role {
	case OrgOwner, OrgAdmin:
		return []string{"users:read", "users:write", "groups:read", "groups:write",
			"org-settings:read", "org-settings:write"}, true
	default:
		return nil, role != "" // known role without governance: empty set, ok
	}
}

// OrgRoleBypassesStandingFilters: org maintainer/owner must see
// everything they configure. A content-blind org admin NEVER bypasses
// (the ruling) — standing filters stay meaningful for the viewers an
// admin manages.
func OrgRoleBypassesStandingFilters(role string) bool {
	return role == OrgMaintainer || role == OrgOwner
}

// InstanceAdminScopes is the OPERATIONS plane of the instance_admin flag
// (plane 2): instance config, keys, audit, plugins, storage usage, and
// the global user-operations lane. Explicit scopes, NEVER a star — the
// flag is not a content pass (org test content is reachable only through
// visible, audited membership; org CRUD rides this set when the org
// surface ships in slice 3).
var InstanceAdminScopes = []string{
	"settings:read", "settings:write",
	"config:read", "config:write",
	"keys:read", "keys:write",
	"audit:read",
	"plugins:read", "plugins:write",
	"usage:read", "status:read",
	"virtual-projects:read", "virtual-projects:write",
	"notify:read", "notify:write",
	"projects:write",            // the operator's project-create lane (org-scoped by the stamped context)
	"users:read", "users:write", // global user operations (plane 2)
	"groups:read", "groups:write",
	"orgs:read", "orgs:write", // the tenancy root (add-orgs-tenancy slice 3: org CRUD rides this set)
	"org-settings:read", "org-settings:write", // the instance plane manages every org's settings tier (the same lane the org-bound owner/admin has on their own org)
}

// RoleScopes maps a KEY role name (spec 08 role table — UI sugar over
// scope sets for API keys) to its normative scope set. Plane 3 is
// UNCHANGED by add-rbac-model: these names are the API-key vocabulary,
// distinct from the project/org role ladders ("editor" survives here as
// the key-lane name; the project ladder says developer).
func RoleScopes(role string) ([]string, bool) {
	triager := append([]string{"read:*"}, "defects:write", "triage:write", "mutes:write")
	editor := append(append([]string{}, triager...), "testruns:write", "filters:write", "reruns:write", "dashboards:write")
	switch role {
	case RoleViewer:
		return []string{"read:*"}, true
	case RoleTriager:
		return triager, true
	case "editor": // key-lane name (deliberately NOT RoleDeveloper)
		return editor, true
	case RoleAdmin:
		return []string{"*"}, true
	default:
		return nil, false
	}
}
