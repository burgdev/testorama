// Package auth implements spec 08 (auth & tenancy): the resource:action
// scope grammar and role mapping, project-scoped API keys (hashed at rest,
// pinned API versions), the single middleware that resolves
// (principal, project, action) for every request, auth modes
// (none / single-admin / keys), per-key rate limiting, and the audit writer.
//
// Handlers never scope-check: this package's middleware is the ONLY
// enforcement point (spec 08 RBAC model).
package auth
