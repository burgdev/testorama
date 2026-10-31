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
	KindAnonymous = "anonymous" // single-admin anonymous read, none-mode
)

// Principal is the resolved identity of a request — set by the middleware,
// read by handlers only for display filtering (never for scope checks).
type Principal struct {
	Kind string
	// ID names the principal for audit rows: "admin" or the key id.
	ID   string
	Name string
	// Scopes is the parsed resource:action set held by this principal.
	Scopes ScopeSet
	// Projects restricts the principal; empty means all projects (admin,
	// none-mode, admin-issued global keys).
	Projects []string
	// PinnedVersion is the key's pinned API version ("" = none) — the
	// versioning middleware resolves it into the spec-10 order.
	PinnedVersion string
	// KeyID is set for KindKey (rate limiting, last_used).
	KeyID string
}

// AllProjects reports whether the principal is unrestricted.
func (p *Principal) AllProjects() bool { return p != nil && len(p.Projects) == 0 }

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

// Grants reports whether the principal holds the required scope.
func (p *Principal) Grants(required Scope) bool {
	return p != nil && p.Scopes.Grants(required)
}

// Actor renders the audit-log actor field ("admin", "key:<id>", …).
func (p *Principal) Actor() string {
	if p == nil {
		return "system"
	}
	switch p.Kind {
	case KindKey:
		return "key:" + p.ID
	default:
		return p.Kind
	}
}

// --- context ----------------------------------------------------------------------

type ctxKey struct{}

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
