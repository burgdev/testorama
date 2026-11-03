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
	"notify": true, // subscription management carries other people's addresses (add-notifications)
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

// Roles (spec 08 role table — UI sugar over scope sets; the middleware only
// ever checks resource:action).
const (
	RoleViewer  = "viewer"
	RoleTriager = "triager"
	RoleEditor  = "editor"
	RoleAdmin   = "admin"
)

// DefaultKeyScopes is the default scope set of a newly created API key
// (spec 08: `results:write read:*` on one project).
var DefaultKeyScopes = []string{"results:write", "read:*"}

// RoleScopes maps a role name to its normative scope set.
func RoleScopes(role string) ([]string, bool) {
	triager := append([]string{"read:*"}, "defects:write", "triage:write", "mutes:write")
	editor := append(append([]string{}, triager...), "testruns:write", "filters:write", "reruns:write")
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
