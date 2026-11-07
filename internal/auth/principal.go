package auth

import (
	"context"
	"net/http"
	"time"
)

// Principal kinds.
const (
	KindAdmin     = "admin"     // bootstrap / env admin token
	KindKey       = "key"       // project-scoped API key
	KindUser      = "user"      // login session (add-user-management)
	KindAnonymous = "anonymous" // single-admin anonymous read, none-mode
)

// Principal is the resolved identity of a request — set by the middleware,
// read by handlers only for display filtering (never for scope checks).
type Principal struct {
	Kind string
	// ID names the principal for audit rows: "admin", the key id or the
	// user id.
	ID   string
	Name string
	// OrgID is the resolved TENANT (add-orgs-tenancy slice 2): the org
	// every org-scoped query this principal runs is pinned to. "" marks
	// the INSTANCE scope — the operator principals (bootstrap admin
	// token, none-mode anonymous) that predate the root plane (slice 3);
	// they see every org. Users and keys are ALWAYS org-bound (a user
	// lives in exactly one org; a PAT never works across orgs — rule
	// B6), and the middleware's project-org cross-check makes the
	// org-bound answer a byte-identical 404 for foreign-org projects no
	// matter what scopes the principal holds.
	OrgID string
	// Scopes is the parsed resource:action set held by this principal.
	// For KindUser principals WITHOUT the global-admin flag this is the
	// UNION across assigned projects — the authoritative per-project set
	// lives in ProjectScopes (see GrantsIn).
	Scopes ScopeSet
	// Projects restricts the principal; empty means all projects (admin,
	// none-mode, admin-issued global keys, global-admin users). A user
	// principal with NO assignments carries an empty, RESTRICTED list
	// (see AllProjects — the kind check keeps "no projects" meaning
	// "nothing", never "everything").
	Projects []string
	// ProjectScopes is the per-project effective scope map (KindUser,
	// non-global-admin): project -> union of the role bundles assigned
	// there. nil for every other kind (flat Scopes apply).
	ProjectScopes map[string]ScopeSet
	// GlobalAdmin marks the users.is_admin flag (add-user-management):
	// every scope in every project, like the admin token with a name.
	GlobalAdmin bool
	// BypassesStandingFilters reports whether any effective role (or the
	// global-admin flag) carries project-settings write — managers must
	// see everything they configure. The visibility slice reads this; it
	// is advisory metadata, never an authorization decision by itself.
	BypassesStandingFilters bool
	// PinnedVersion is the key's pinned API version ("" = none) — the
	// versioning middleware resolves it into the spec-10 order.
	PinnedVersion string
	// KeyID is set for KindKey (rate limiting, last_used).
	KeyID string
}

// AllProjects reports whether the principal is unrestricted.
func (p *Principal) AllProjects() bool {
	if p == nil {
		return false
	}
	if p.GlobalAdmin {
		return true
	}
	// A role-less USER has an empty project list that means NO projects,
	// not all of them — only the non-user kinds treat empty as global
	// (admin token, none-mode, admin-issued unrestricted keys).
	return p.Kind != KindUser && len(p.Projects) == 0
}

// AllowedProject reports whether the principal may see project.
func (p *Principal) AllowedProject(project string) bool {
	if p == nil || p.AllProjects() {
		return true
	}
	for _, pr := range p.Projects {
		if pr == project {
			return true
		}
	}
	return false
}

// Grants reports whether the principal holds the required scope. For
// project-scoped routes use GrantsIn — a user principal's flat Scopes are
// only the union across projects, so a scope held in project A would
// otherwise answer true for project B.
func (p *Principal) Grants(required Scope) bool {
	return p != nil && p.Scopes.Grants(required)
}

// GrantsIn reports whether the principal holds required IN project: the
// per-project bundle for user principals (global admins and every other
// kind fall back to the flat set). Foreign projects answer false even
// when some other project grants the scope.
func (p *Principal) GrantsIn(project string, required Scope) bool {
	if p == nil {
		return false
	}
	if p.ProjectScopes == nil || p.GlobalAdmin {
		return p.Grants(required)
	}
	if !p.AllowedProject(project) {
		return false
	}
	return p.ProjectScopes[project].Grants(required)
}

// Actor renders the audit-log actor field ("admin", "key:<id>",
// "user:<id>", …).
func (p *Principal) Actor() string {
	if p == nil {
		return "system"
	}
	switch p.Kind {
	case KindKey:
		return "key:" + p.ID
	case KindUser:
		return "user:" + p.ID
	default:
		return p.Kind
	}
}

// --- context ----------------------------------------------------------------------

type ctxKey struct{}
type orgCtxKey struct{}

// WithPrincipal attaches the resolved principal to the request context.
func WithPrincipal(ctx context.Context, p *Principal) context.Context {
	return context.WithValue(ctx, ctxKey{}, p)
}

// PrincipalFromContext returns the resolved principal (nil when the request
// never passed the auth middleware — e.g. unversioned static paths).
func PrincipalFromContext(ctx context.Context) *Principal {
	p, _ := ctx.Value(ctxKey{}).(*Principal)
	return p
}

// WithOrg stamps the RESOLVED org on the request context (add-orgs-
// tenancy slice 2, design rule 7: the org is resolved BEFORE any query
// runs — the middleware, never per-handler). The value is the concrete
// org every org-scoped read/write of this request binds to: the
// principal's org (session membership / PAT org), or the project's org
// for project-bound routes (the project chain). "" = the instance
// scope (operator principal on a non-project surface) and disables
// nothing in-zone: the empty org is only ever minted by the middleware
// for instance-scope principals.
func WithOrg(ctx context.Context, org string) context.Context {
	return context.WithValue(ctx, orgCtxKey{}, org)
}

// OrgFromContext returns the middleware-stamped org ("" when absent —
// public routes and background contexts; callers that NEED an org must
// resolve it through the project chain instead, never assume a default).
func OrgFromContext(ctx context.Context) string {
	org, _ := ctx.Value(orgCtxKey{}).(string)
	return org
}

// --- request helpers ------------------------------------------------------------

// TokenFromRequest extracts the API key / admin token from the carriers
// spec 08 allows: Authorization: Bearer tor_… (CI) or X-Testorama-Key
// (browser-adjacent). Query strings NEVER carry keys.
func TokenFromRequest(r *http.Request) string {
	if h := r.Header.Get("Authorization"); h != "" {
		const scheme = "bearer "
		if len(h) > len(scheme) && equalFold(h[:len(scheme)], scheme) {
			return trimSpace(h[len(scheme):])
		}
	}
	return trimSpace(r.Header.Get("X-Testorama-Key"))
}

// QueryStringKeyViolation reports a key-shaped value in a forbidden query
// parameter (spec 08: keys never in query strings — they end up in access
// logs). Returns the offending parameter name, or "".
func QueryStringKeyViolation(r *http.Request) string {
	q := r.URL.Query()
	for _, name := range []string{"key", "api_key", "apikey", "token", "access_token"} {
		for _, v := range q[name] {
			if len(v) > len(TokenPrefix) && v[:len(TokenPrefix)] == TokenPrefix {
				return name
			}
		}
	}
	return ""
}

func equalFold(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		ca, cb := a[i], b[i]
		if 'A' <= ca && ca <= 'Z' {
			ca += 'a' - 'A'
		}
		if 'A' <= cb && cb <= 'Z' {
			cb += 'a' - 'A'
		}
		if ca != cb {
			return false
		}
	}
	return true
}

func trimSpace(s string) string {
	start, end := 0, len(s)
	for start < end && (s[start] == ' ' || s[start] == '\t') {
		start++
	}
	for end > start && (s[end-1] == ' ' || s[end-1] == '\t') {
		end--
	}
	return s[start:end]
}

// Now is the injectable clock (tests).
var Now = func() time.Time { return time.Now().UTC() }
