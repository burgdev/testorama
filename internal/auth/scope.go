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

// Project roles (add-user-management): the five-role vocabulary assigned
// PER PROJECT through groups or direct user assignment. A role IS a scope
// bundle — the middleware still only ever checks resource:action; the
// bundle expands at assignment-resolution time (internal/auth users.go).
//
// viewer     reads within visibility
// editor     viewer + triage (defects, links, requirement links) + personal
//
//	saved filters
//
// maintainer editor + project settings (imports, requirements config,
//
//	trackers, label registry, group/project saved filters) —
//	bypasses standing filters (must see all to configure)
//
// admin      maintainer + every scope WITHIN the assigned projects (the
//
//	flat `*` covers project routes only — the no-project admin
//	plane needs the users.is_admin flag, the everywhere variant)
//
// service    narrow write scopes for machine principals — the API-key
//
//	model formalized; named service, not ci/agent (executor-name
//	collision)
const (
	RoleViewer     = "viewer"
	RoleEditor     = "editor"
	RoleMaintainer = "maintainer"
	RoleAdmin      = "admin"
	RoleService    = "service"
)

// ProjectRoles is the complete per-project role vocabulary.
var ProjectRoles = []string{RoleViewer, RoleEditor, RoleMaintainer, RoleAdmin, RoleService}

// ValidProjectRole reports whether role is part of the project-role
// vocabulary (the CHECK constraints in 00019 mirror this list).
func ValidProjectRole(role string) bool {
	switch role {
	case RoleViewer, RoleEditor, RoleMaintainer, RoleAdmin, RoleService:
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
	editor := append(append([]string{}, viewer...),
		"defects:write", "triage:write", "mutes:write", "filters:write", "requirements:write", "dashboards:write",
		"comments:write", // case collaboration (add-case-collaboration): editor+ roles comment
		"testcases:hide") // case hiding (add-deletion-hiding): a case is a triage object — editor+ may hide one (runs/results stay maintainer)
	maintainer := append(append([]string{}, editor...),
		"project-settings:write", "imports:write", "tracker:write", "schedules:write",
		"testruns:hide") // run/result hiding (add-deletion-hiding): rewriting which runs count is a maintainer action
	switch role {
	case RoleViewer:
		return viewer, true
	case RoleEditor:
		return editor, true
	case RoleMaintainer:
		return maintainer, true
	case RoleAdmin:
		// The full wildcard — but ROLE-sourced: it covers project routes
		// (GrantsIn within assigned projects) and never the no-project
		// admin plane. The middleware's KindGlobal gate enforces that;
		// only the users.is_admin flag is the everywhere variant.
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
func BypassesStandingFilters(role string) bool {
	return role == RoleMaintainer || role == RoleAdmin
}

// RoleScopes maps a KEY role name (spec 08 role table — UI sugar over
// scope sets for API keys) to its normative scope set.
func RoleScopes(role string) ([]string, bool) {
	triager := append([]string{"read:*"}, "defects:write", "triage:write", "mutes:write")
	editor := append(append([]string{}, triager...), "testruns:write", "filters:write", "reruns:write", "dashboards:write")
	switch role {
	case RoleViewer:
		return []string{"read:*"}, true
	case RoleTriager:
		return triager, true
	case RoleEditor:
		return editor, true
	case RoleAdmin:
		return []string{"*"}, true
	default:
		return nil, false
	}
}
