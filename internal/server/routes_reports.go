// Report viewer routes (spec 06): the vendored Awesome shell + synthesized
// data files under /testruns/…/report/{testRunId}/…, and the report-status API
// endpoint the UI routes on. Registered by Server.routesReports.
//
// AUTH NOTE: the auth middleware owns the /api/v1 and /files trees and
// passes every other path to the mux; for the /testruns viewer tree THIS
// package's handler is the enforcement point (viewerAuthenticate +
// viewerProjectGate below), mirroring
// the middleware's resolution order and the testRuns:read scope +
// project-isolation rules. TestRun ids are deterministic hashes of
// (project, external_ref) — guessable — so the viewer must never serve
// unauthenticated.
package server

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/ids"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/reports"
	"github.com/burgdev/testorama/internal/storage"
	"github.com/burgdev/testorama/web"
)

// viewerScope is the read surface the viewer requires (same scope as
// GET /api/v1/.../testruns/{l}).
var viewerScope = auth.Scope{Resource: "testruns", Action: "read"}

func (s *Server) routesReports(m *http.ServeMux) {
	m.HandleFunc("GET /testruns/{testRun}/report", s.handleReportViewerRoot)
	// NOTE (add-observability build fix): the bare "GET /testruns/{testRun}/report/"
	// registration panicked net/http mux registration — {path...} also matches the
	// empty suffix, so the two patterns "match the same requests". The wildcard
	// alone covers both shapes (…/{testRun}/report/ and …/{testRun}/report/assets/…).
	m.HandleFunc("GET /testruns/{testRun}/report/{path...}", s.handleReportViewer)
	// Per-result viewer (add-ui-complete): the same shell + synthesized data
	// files, scoped to exactly one result and its retry chain. The redirect
	// pattern (no trailing slash) is separate — {path...} matches the empty
	// suffix but not the missing slash (mux rule, verified by routing probe).
	m.HandleFunc("GET /testruns/{testRun}/results/{result}/report", s.handleResultViewerRoot)
	m.HandleFunc("GET /testruns/{testRun}/results/{result}/report/{path...}", s.handleResultViewer)
	// Bare-attachment share URL (client route /testruns/{id}/attachments/
	// {hash}): the shell mount — the guarded bytes stay on the viewer
	// tree's data route (add-review-hygiene task 3 drift fix).
	m.HandleFunc("GET /testruns/{testRun}/attachments/{hash}", s.handleBareAttachmentShell)
	m.HandleFunc("GET /api/v1/projects/{project}/testruns/{testRun}/report", s.handleReportStatus)
	m.HandleFunc("GET /api/v1/projects/{project}/testruns/{testRun}/results/{result}/attachments", s.handleResultAttachments)
}

// handleReportViewerRoot redirects the bare path onto the trailing-slash
// mount (the shell resolves every fetch relative to it).
func (s *Server) handleReportViewerRoot(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/testruns/"+r.PathValue("testRun")+"/report/", http.StatusMovedPermanently)
}

// handleResultViewerRoot redirects onto the trailing-slash mount.
func (s *Server) handleResultViewerRoot(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r,
		"/testruns/"+r.PathValue("testRun")+"/results/"+r.PathValue("result")+"/report/",
		http.StatusMovedPermanently)
}

// handleBareAttachmentShell serves the SPA shell at the bare-attachment
// share URL (attachment batch item 4: the client route renders ONLY the
// attachment, no shell chrome). The bytes stay behind the guarded viewer
// tree; this mount serves the shell document under the SAME chain as the
// report mounts (auth demand → run resolve → project gates → run
// visibility), so a
// shared attachment link behaves exactly like a shared report link —
// before this mount the deep link reload fell into the shell catch-all's
// reserved /testruns/ plane and 404'd (the drift the shell-drift law test
// now pins, add-review-hygiene task 3).
func (s *Server) handleBareAttachmentShell(w http.ResponseWriter, r *http.Request) {
	testRun := r.PathValue("testRun")
	if err := validTestRunID(testRun); err != nil {
		reportUnavailable(w, http.StatusNotFound, "no such test run", "the testRun id is malformed")
		return
	}
	// AUTH BEFORE RUN RESOLUTION (INV-1B, add-invariants-fixes): the auth
	// demand precedes the run lookup — an anonymous caller must never
	// learn whether a run id exists (the old order answered foreign runs
	// 401 and miss runs 404: an existence oracle on the deterministic
	// run-id hashes). The AUTH BEFORE BUILD property (review F3) is
	// preserved: the demand is one cheap store read, the run lookup one
	// indexed row, and the synthesis still runs only below both. Unknown
	// ids still 404 with the same no-oracle body a Build miss produces.
	va, ok := s.viewerAuthenticate(w, r)
	if !ok {
		return
	}
	project, err := s.reports.TestRunProjectID(r.Context(), testRun)
	if err != nil {
		s.handleViewerBuildErr(w, err)
		return
	}
	ctx, ok := s.viewerProjectGate(r.Context(), w, r, va, project)
	if !ok {
		return
	}
	// The principal and the org ride the request below the gate (the
	// sub-handlers read r.Context() and s.org(r)); the handler's own reads
	// of the tree pass ctx itself.
	r = r.WithContext(ctx)
	if !s.viewerRunVisible(w, r, project, testRun) {
		return
	}
	// THE ACCESS STAMP (add-access-aware-retention): the bare-attachment
	// share mount resolved the run (the guarded bytes stay on the viewer
	// tree's data route — serveAttachmentRow stamps the object there).
	s.stampRun(testRun)
	s.serveReportStyleShell(w, r)
}

// viewerNoLeak renders the viewer tree's ONE refusal shape: the run-miss
// body (fix round — a foreign PROJECT or ORG is indistinguishable from a
// missing testRun on this tree; the entry handlers resolve unknown runs
// to exactly these bytes, so every refusal must match them).
func (s *Server) viewerNoLeak(w http.ResponseWriter) {
	reportUnavailable(w, http.StatusNotFound, "no such test run",
		"the testRun does not exist (or belongs to another project)")
}

// viewerOrgGate resolves the project's org (fail CLOSED on store errors)
// and cross-checks an org-bound principal against it: a foreign org is
// the same byte-identical no-leak 404 as the middleware's gate. Returns
// the org to stamp on the request context ("" only when unresolvable —
// the caller refused).
func (s *Server) viewerOrgGate(w http.ResponseWriter, r *http.Request, p *auth.Principal, project string) (string, bool) {
	po, exists, err := s.db.ProjectOrg(r.Context(), project)
	if err != nil {
		// Store failure: refuse (never guess tenancy open).
		s.writeJSON(w, http.StatusServiceUnavailable, map[string]any{
			"status": 503, "error": "org-resolution-unavailable",
			"message":  "the org for this request could not be resolved",
			"guidance": "retry; if this persists, an operator must check the database"})
		return "", false
	}
	if exists {
		if p != nil && p.OrgID != "" && p.OrgID != po {
			s.viewerNoLeak(w)
			return "", false
		}
		return po, true // the project chain (instance principals ride it)
	}
	// Unknown project: the entry handlers' own run lookup 404s first;
	// pass through with the principal's org (org-bound) or "" (operator).
	if p != nil {
		return p.OrgID, true
	}
	return "", true
}

// viewerAuthState is the resolved principal class the auth demand
// (viewerAuthenticate) hands to the project gates (viewerProjectGate).
// The INV-1B split (add-invariants-fixes): authentication needs no run
// lookup, so it runs BEFORE the run resolution — an anonymous caller
// must never learn whether a run id exists (the old order answered
// foreign runs 401 and miss runs 404, an existence oracle on the
// deterministic run-id hashes). Only the org/isolation/scope checks
// need the run's project; they follow the lookup.
type viewerAuthState struct {
	// principal is nil on the operator legs (none-mode bind, the
	// single-admin's anonymous read, the admin digest) — the org stamp
	// then rides the project chain alone, exactly like the old guard.
	principal *auth.Principal
	// keyLane picks the 403 wording (the key path names the key's own
	// scopes; the session path names the per-project role).
	keyLane bool
}

// viewerAuthenticate is the enforcement point for the /testruns/{id}/report
// tree's AUTH DEMAND (the middleware delegates non-API paths here). It
// resolves the principal through the ONE SHARED RESOLVER
// (auth.ResolveCredential — the same function the auth middleware's
// resolvePrincipal calls; openspec fix-report-viewer-session-cookie,
// design §2) and refuses 401/400 with no dependency on the request's
// run id. The viewer's recorded deviation stays: it rides NO OIDC
// resource-server lane (the mcp capability's line — the report viewer
// takes no OIDC bearers), so a header token resolves against the
// admin digest, the session store and the key store only. The cookie
// lane is the P0's fix: a browser with a live __Host-session cookie
// and no header token authenticates on this tree exactly like /api/v1.
// The project-dependent gates (org, isolation, scope) live in
// viewerProjectGate; run visibility below both. Callers must re-parent
// their request with the context viewerProjectGate returns (the
// principal rides it).
func (s *Server) viewerAuthenticate(w http.ResponseWriter, r *http.Request) (*viewerAuthState, bool) {
	if s.authmw == nil || s.authmw.Mode() == auth.ModeNone {
		// loopback/dev none mode (the bind guard refuses non-loopback):
		// the operator leg — org-stamped through the project chain in
		// viewerProjectGate (single org, but the downstream predicates
		// ride the real value).
		return &viewerAuthState{}, true
	}
	if name := auth.QueryStringKeyViolation(r); name != "" {
		s.writeJSON(w, http.StatusBadRequest, map[string]any{
			"status": 400, "error": "key-in-query-string",
			"message": "API keys must never travel in query strings (they leak into access logs)",
		})
		return nil, false
	}
	res := auth.ResolveCredential(r, auth.ResolveConfig{
		// the middleware's own wiring, minus the OIDC lane (the recorded
		// deviation above); the session cookie is the __Host-session
		// default (the server wires the middleware with the same name).
		AdminHash: s.authmw.AdminDigest(),
		Sessions:  s.sessions,
		Store:     s.keys,
	})
	if res.Principal != nil {
		switch res.Lane {
		case auth.LaneHeaderAdmin:
			// Admin principal (all scopes, all projects): compare against
			// the middleware's resolved digest — env-token and
			// first-boot-minted modes both land there, the settings row
			// alone would miss env tokens. The operator leg: principal
			// nil, org-stamped through the project chain.
			return &viewerAuthState{}, true
		case auth.LaneKey:
			// ORG-BOUND (fix round): the key principal carries its org
			// (api_keys.org_id) — the org gate in viewerProjectGate and
			// every downstream org predicate read the REAL tenant, never "".
			// keyLane picks the 403 wording (the key path names the key's
			// own scopes; the session path names the per-project role).
			return &viewerAuthState{principal: res.Principal, keyLane: true}, true
		default:
			// LaneSessionBearer and LaneCookieSession — the human lanes.
			// Login sessions (add-user-management) resolve BEFORE the key
			// lane (the middleware's resolution order); the cookie lane is
			// the P0's fix — a session principal via the browser cookie,
			// copied and marked ViaCookie by the shared resolver, riding
			// the SAME project gates as the bearer shape. The
			// standing-filter boundary applies at the entry handlers
			// (viewerRunVisible) — session principals carry boundaries,
			// keys and PATs (key principals) resolve the minter's.
			return &viewerAuthState{principal: res.Principal}, true
		}
	}
	// Refusals: every 401 the auth demand answers carries a fresh
	// correlation id (the same id shape the 5xx writer mints) and an
	// audit row with that id (fix-report-viewer-session-cookie design
	// §3), so support can join a reader's report to the refusal; the
	// SPA quotes the id whole on the refused-session state.
	refuse := func(ctx context.Context, reason string) (*viewerAuthState, bool) {
		corr := ids.New()[:12]
		s.audit.Record(ctx, auth.AuditEntry{
			Actor: "anonymous", Action: auth.AuditViewerAuthRefuse,
			Target:   r.Method + " " + r.URL.Path, // query stripped, the deny-row law
			After:    map[string]any{"reason": reason, "correlation_id": corr},
			SourceIP: auth.SourceIP(r.RemoteAddr),
		})
		w.Header().Set("WWW-Authenticate", `Bearer realm="testorama"`)
		s.writeJSON(w, http.StatusUnauthorized, map[string]any{
			"status": 401, "error": "unauthorized", "message": "missing API key",
			"guidance":       "send Authorization: Bearer tor_… or X-Testorama-Key: tor_…",
			"correlation_id": corr,
		})
		return nil, false
	}
	switch res.Failure {
	case auth.FailureInvalidKey:
		// A key record whose scopes do not parse: broken, not absent.
		corr := ids.New()[:12]
		s.audit.Record(r.Context(), auth.AuditEntry{
			Actor: "anonymous", Action: auth.AuditViewerAuthRefuse,
			Target:   r.Method + " " + r.URL.Path,
			After:    map[string]any{"reason": "invalid-key", "correlation_id": corr},
			SourceIP: auth.SourceIP(r.RemoteAddr),
		})
		s.writeJSON(w, http.StatusUnauthorized, map[string]any{
			"status": 401, "error": "unauthorized", "message": "invalid API key",
			"correlation_id": corr})
		return nil, false
	case auth.FailureInvalidToken:
		// A header token that resolved in no lane: the viewer's own
		// refusal envelope (no OIDC lane here to challenge from).
		return refuse(r.Context(), "invalid-token")
	}
	// FailureNoCredential — no header token, and no cookie that
	// resolved (absent, junk-shaped, expired or revoked: a dead cookie
	// is indistinguishable from none, never a fall-through to another
	// lane). The single-admin mode's optional anonymous read (spec 08
	// auth modes) answers first — GET only, never a write surface
	// anyway.
	if s.authmw.Mode() == auth.ModeSingleAdmin && s.cfg.AnonymousRead && r.Method == http.MethodGet {
		return &viewerAuthState{}, true
	}
	return refuse(r.Context(), "no-credential")
}

// viewerProjectGate is the viewer tree's PROJECT-dependent phase (the
// second half of the old viewerGuard): the org gate, project
// isolation, and the testRuns:read scope check, mirroring the
// middleware's rules. project is the testRun's project (the handler
// resolves it between the two phases); unknown testRuns 404 in that
// gap, so a foreign testRun id is indistinguishable from a missing
// one. It takes the request's context and returns the context the viewer
// tree rides below the gate: the resolved principal IN CONTEXT and the
// org stamp, derived from the context it was given (the standing-filter
// boundary, slice 3, reads them downstream: viewerRunVisible); the caller
// re-parents its request with the result and passes it where it reads
// the tree (fix-lint-context, R-LC-1: the derivation is the request's
// own, made where the request's context is in hand). ok false means the
// caller refused and answered.
func (s *Server) viewerProjectGate(ctx context.Context, w http.ResponseWriter, r *http.Request, va *viewerAuthState, project string) (context.Context, bool) {
	if va.principal == nil {
		// The operator legs (none-mode bind, single-admin anonymous
		// read, admin digest): org-stamped through the project chain.
		org, ok := s.viewerOrgGate(w, r, nil, project)
		if !ok {
			return nil, false
		}
		return auth.WithOrg(ctx, org), true
	}
	p := va.principal
	if !p.AllowedProject(project) {
		s.viewerNoLeak(w)
		return nil, false
	}
	// ORG GATE (fix round): an org-bound principal NEVER reads a foreign
	// org's report tree — byte-identical no-leak 404.
	org, ok := s.viewerOrgGate(w, r, p, project)
	if !ok {
		return nil, false
	}
	if va.keyLane {
		if !p.Grants(viewerScope) {
			s.writeJSON(w, http.StatusForbidden, map[string]any{
				"status": 403, "error": "forbidden",
				"message":  "missing scope: testRuns:read",
				"guidance": "this principal does not carry testRuns:read; ask an admin to extend the key's scopes"})
			return nil, false
		}
	} else if !p.GrantsIn(project, viewerScope) {
		s.writeJSON(w, http.StatusForbidden, map[string]any{
			"status": 403, "error": "forbidden",
			"message":  "missing scope: testRuns:read",
			"guidance": "this principal does not carry testRuns:read in this project; ask an admin for a role with read access"})
		return nil, false
	}
	return auth.WithOrg(auth.WithPrincipal(ctx, p), org), true
}

// reportUnavailable is the clear fallback payload (spec 06): a synthesis
// miss NEVER renders a broken report.
func reportUnavailable(w http.ResponseWriter, status int, reason, guidance string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"status": status, "error": "report-unavailable", "message": reason,
		"guidance": guidance,
	})
}

// viewerRunVisible enforces the standing-filter boundary at the viewer
// tree's entry points (add-user-management slice 3): the report data
// paths are keyed by run id and bypass the query plane's list seam by
// construction, so the RUN is the check — synthesized data, styles,
// artifacts and attachments all serve below this gate. Invisible → the
// same 404 a build miss produces (the boundary never leaks existence).
func (s *Server) viewerRunVisible(w http.ResponseWriter, r *http.Request, project, testRun string) bool {
	ok, aerr := s.q.RunVisible(r.Context(), s.org(r), project, testRun)
	if aerr != nil {
		s.writeErr(w, aerr)
		return false
	}
	if !ok {
		reportUnavailable(w, http.StatusNotFound, "no such test run", "the testRun id is malformed")
		return false
	}
	return true
}

// handleReportViewer serves the report style namespace (add-ui-refactor
// D0.4): /testruns/{id}/report/{style}/… where style is one of
//
//	testorama  OUR composed report view — the SPA shell at the style root
//	           (deep-route mounted; the view is API-driven), synthesized
//	           data files below it (the doc fetches + compare parity pin)
//	awesome    the vendored web-awesome app (the pre-namespace mount,
//	           relocated; always available — an artifact takeover never
//	           hides it), its data files + augmentation hook unchanged
//	compare-awesome-testorama
//	           the dev-only parity page (also the SPA shell; two frames
//	           client-side). 'compare' ALONE is a reserved segment for
//	           future comparison features (user decision, D0.4) — this
//	           page answers only at its full name.
//	(base)     artifact takeover when the testRun carries a report
//	           snapshot, else the testorama style SERVED DIRECTLY at the
//	           base path (no redirect — the alpha rule; D0.4: the
//	           testorama style is the default)
//
// Unknown styles 404 naming the known set. The pre-namespace contract
// survives inside the awesome style byte-for-byte (shell nonce/CSP,
// vendored assets, synthesized data files, ?dims= filtered synthesis).
func (s *Server) handleReportViewer(w http.ResponseWriter, r *http.Request) {
	testRun := r.PathValue("testRun")
	if err := validTestRunID(testRun); err != nil {
		reportUnavailable(w, http.StatusNotFound, "no such test run", "the testRun id is malformed")
		return
	}

	// AUTH BEFORE RUN RESOLUTION (INV-1B, add-invariants-fixes): the
	// auth demand precedes the run lookup — foreign and miss runs must
	// answer identically for anonymous callers too (401/401, never the
	// old 401-vs-404 existence oracle). The AUTH BEFORE BUILD property
	// (review F3) is preserved: testRun ids are guessable hashes and
	// this tree is NOT behind the middleware's pre-auth per-IP limiter
	// (that covers the /api/v1 tree; a per-route limiter for the testrun
	// report mount lands with the observability hardening work) — the
	// demand is one cheap store read, the run lookup ONE cheap indexed
	// row read, and only then the guard and synthesis; an anonymous
	// flood still burns no Build (whole results scan + blob existence
	// probes) per request. Unknown ids still 404 with the same no-oracle
	// body a Build miss produces.
	va, ok := s.viewerAuthenticate(w, r)
	if !ok {
		return
	}
	project, err := s.reports.TestRunProjectID(r.Context(), testRun)
	if err != nil {
		s.handleViewerBuildErr(w, err)
		return
	}
	ctx, ok := s.viewerProjectGate(r.Context(), w, r, va, project)
	if !ok {
		return
	}
	// The principal and the org ride the request below the gate (the
	// sub-handlers read r.Context() and s.org(r)); the handler's own reads
	// of the tree pass ctx itself.
	r = r.WithContext(ctx)
	if !s.viewerRunVisible(w, r, project, testRun) {
		return
	}
	// THE ACCESS STAMP (add-access-aware-retention, design §2.2): the
	// mount resolved the run — the whole viewer family below (the shell,
	// the style shell and data, the tree data, the synthesized data files,
	// the attachment entries) rides this one stamp: one request, one run
	// stamp, before any memoized-snapshot or ETag branch.
	s.stampRun(testRun)

	p := strings.TrimPrefix(r.URL.Path, "/testruns/"+testRun+"/report/")

	// TRAVERSAL GUARD (defense in depth, BEFORE any style-dependent
	// branch — the pre-namespace contract, unchanged): ServeMux never
	// dispatches a literal dot-dot path (it redirects to the cleaned
	// path), but %-escaped dots (%2e%2e) survive the mux's escaped-path
	// cleaning and arrive here DECODED — p is cut from r.URL.Path, so
	// "…/report/%2e%2e/%2e%2e/etc/passwd" yields p="../../etc/passwd". No
	// legitimate style, asset, synthesized data file, or attachment id
	// contains a dot-dot segment (or a backslash, the windows-separator
	// smuggling form the vendored/brand guards reject): reject at the
	// mount with 400 rather than relying on every downstream lookup to
	// miss — an unknown-style 404 here would leak the dispatch shape and
	// lose the mount's uniform traversal answer.
	if strings.Contains(p, "\\") || hasDotDotSegment(p) {
		reportUnavailable(w, http.StatusBadRequest,
			"malformed path below the report mount",
			"dot-dot segments are never valid below the mount")
		return
	}

	style, rest := cutStyleSegment(p)
	switch style {
	case "", "index.html":
		// BASE: report-snapshot negotiation (add-ui-refactor D0 / spec
		// "Uploaded custom report takes over") — a testRun carrying an
		// uploaded pre-generated report serves THAT artifact here;
		// otherwise the DEFAULT style (testorama) serves directly, no
		// redirect. The takeover applies ONLY to the base: the named
		// styles stay available beside it (awesome is the escape hatch
		// onto the vendored app, testorama reads through the API).
		if art, aerr := s.reports.ReportArtifact(ctx, testRun); aerr == nil {
			s.serveReportArtifact(w, r, art, p)
			return
		} else if errors.Is(aerr, reports.ErrArtifactStale) {
			reportUnavailable(w, http.StatusNotFound,
				"the report_snapshot link is stale",
				"the linked snapshot is not registered for this testRun or was pruned; re-import with --include-report or clear the property; the named styles (/report/awesome/, /report/testorama/) stay available")
			return
		} else if !errors.Is(aerr, reports.ErrNoArtifact) {
			s.writeErr(w, aerr)
			return
		}
		s.serveReportStyleShell(w, r)
	case "testorama":
		// OUR composed view: the SPA shell at the style root (the client
		// router owns /testruns/{id}/report/testorama/ — hash semantics,
		// ?layout=single), the same synthesized data files as the awesome
		// style below it (data files under BOTH styles — the compare page
		// and future styles share the contract).
		if rest == "" || rest == "index.html" {
			s.serveReportStyleShell(w, r)
			return
		}
		s.serveReportStyleData(w, r, testRun, rest)
	case "awesome":
		// The vendored web-awesome app — today's mount, relocated. Always
		// available (a report_snapshot takeover never hides it): its data
		// files + the metric-s2 augmentation hook are the pre-namespace
		// contract, unchanged (serveViewerTree below serves the shell,
		// brand/vendored assets, attachments and synthesized data).
		s.serveReportStyleData(w, r, testRun, rest)
	case "compare-awesome-testorama":
		// Dev-only parity page (D0.4): the SPA shell again — the client
		// route renders awesome + testorama side-by-side on the same #rid.
		// The long name keeps 'compare' reserved for future comparison
		// features (user decision).
		s.serveReportStyleShell(w, r)
	default:
		// Unknown first segment. Under a report-snapshot takeover the base
		// tree belongs to the artifact — and a zip never expands into
		// sub-paths — so these answer the snapshot's explicit 404; without
		// an artifact it is simply an unknown style: 404 naming the
		// namespace (future styles are additive route segments, never a
		// silent fallback onto a default).
		if art, aerr := s.reports.ReportArtifact(ctx, testRun); aerr == nil {
			s.serveReportArtifact(w, r, art, p)
			return
		} else if errors.Is(aerr, reports.ErrArtifactStale) {
			reportUnavailable(w, http.StatusNotFound,
				"the report_snapshot link is stale",
				"the linked snapshot is not registered for this testRun or was pruned; re-import with --include-report or clear the property; the named styles (/report/awesome/, /report/testorama/) stay available")
			return
		} else if !errors.Is(aerr, reports.ErrNoArtifact) {
			s.writeErr(w, aerr)
			return
		}
		reportUnavailable(w, http.StatusNotFound,
			"unknown report style "+style,
			"styles are /testruns/{id}/report/testorama/ (default) and /testruns/{id}/report/awesome/; future styles join as route segments")
	}
}

// cutStyleSegment splits the mount-relative path into its leading style
// segment and the remainder below it (both slash-free at the seams:
// "testorama/data/x.json" -> "testorama", "data/x.json").
func cutStyleSegment(p string) (style, rest string) {
	if i := strings.IndexByte(p, '/'); i >= 0 {
		return p[:i], p[i+1:]
	}
	return p, ""
}

// serveReportStyleShell serves the SPA shell AT the report style path
// (deep-route mounted: the client router owns /testruns/{id}/report/
// testorama/ and /compare-awesome-testorama/). The shell contract is the
// app shell's — the same bytes, cache and CSP as GET / (script-src 'self';
// the SPA has no inline scripts) — served through routes_ui's file
// contract so the two can never drift. Unbuilt binaries serve the honest
// not-built notice.
func (s *Server) serveReportStyleShell(w http.ResponseWriter, r *http.Request) {
	if !web.Built() {
		s.serveUINotBuilt(w)
		return
	}
	s.serveUIFile(w, r, "index.html")
}

// serveReportStyleData serves the synthesized viewer tree below a named
// style: the memoized snapshot, ?dims= filtered synthesis, then the exact
// pre-namespace serving contract (serveViewerTree — shell/brand/vendored
// assets, attachments, data files, ETag semantics).
func (s *Server) serveReportStyleData(w http.ResponseWriter, r *http.Request, testRun, rest string) {
	snap, err := s.reports.SnapshotFor(r.Context(), "", testRun) // memoized: ~20 fetches per page view share one build (review F4)
	if err != nil {
		s.handleViewerBuildErr(w, err)
		return
	}
	// Filtered synthesis (add-ui-refactor D6): ?dims= narrows the dataset
	// the wrapped viewer consumes (label/env/param vocabulary). Absent
	// dims keep the unfiltered snapshot — the default serving path is
	// byte-identical.
	dims, derr := reports.ParseDims(r.URL.Query()["dims"])
	if derr != nil {
		reportUnavailable(w, http.StatusBadRequest, derr.Error(),
			"dims filters are key=value pairs, e.g. ?dims=platform=android&dims=serial=X")
		return
	}
	s.serveViewerTree(w, r, snap.Filtered(dims), testRun, rest)
}

// serveReportArtifact streams the report-snapshot artifact AS-IS (a zip
// of the imported location) at the mount root.
//
// DECISION (design notes, add-ui-refactor): zip-download, never
// extracted-and-served as a live static tree. A snapshot is arbitrary
// uploaded content — an extracted serve would execute its HTML/JS on OUR
// origin (stored XSS against viewer sessions; the spec-06 rule "user HTML
// is never rendered inline from our origin" exists for exactly this
// class), and a functional pre-generated report needs its scripts, so a
// script-blocking CSP would serve a blank page anyway. The download is
// the honest "as-is": byte-identical round-trip (the artifact spec's own
// requirement), inert by construction (attachment disposition + nosniff +
// default-src 'none').
func (s *Server) serveReportArtifact(w http.ResponseWriter, r *http.Request, art *reports.ReportArtifact, p string) {
	// The open happened in ReportArtifact (it was the probe): the stream is
	// the caller's from here — closed unread when the mount answers
	// without the bytes.
	if p != "" && p != "index.html" {
		_ = art.Close()
		reportUnavailable(w, http.StatusNotFound,
			"the testRun's report is the uploaded snapshot (a zip download)",
			"open /testruns/"+r.PathValue("testRun")+"/report/ — the snapshot is not expanded into sub-paths")
		return
	}
	rc, err := s.reports.ArtifactStream(r.Context(), art)
	if err != nil {
		_ = art.Close()
		reportUnavailable(w, http.StatusNotFound,
			"the report snapshot blob is pruned or missing from storage",
			"re-import the testRun with --include-report")
		return
	}
	defer func() { _ = rc.Close() }()
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="`+art.Name+`"`)
	// Inert by construction: the zip never executes on this origin.
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'")
	if h := reports.ArtifactHash(art.Ref); h != "" {
		// Content-addressed: the ETag provably matches the bytes.
		etag := "snap-" + h
		w.Header().Set("ETag", quoteETag(etag))
		w.Header().Set("Cache-Control", "private, no-cache")
		if etagMatch(r.Header.Get("If-None-Match"), etag) {
			_ = rc.Close() // 304: the open stream is closed unread
			w.WriteHeader(http.StatusNotModified)
			return
		}
	} else {
		w.Header().Set("Cache-Control", "no-store")
	}
	if _, err := io.Copy(w, rc); err != nil {
		s.log.Error("serve report snapshot", "ref", art.Ref, "err", err)
	}
}

// handleResultViewer serves the per-result viewer: the identical shell /
// CSP-nonce / synthesized-data contract as the testRun mount, over the
// single-result dataset (the chosen attempt + its retry chain, suite
// breadcrumbs preserved — spec add-ui-complete).
func (s *Server) handleResultViewer(w http.ResponseWriter, r *http.Request) {
	testRun, result := r.PathValue("testRun"), r.PathValue("result")
	if err := validTestRunID(testRun); err != nil {
		reportUnavailable(w, http.StatusNotFound, "no such test run", "the testRun id is malformed")
		return
	}
	if err := validTestRunID(result); err != nil {
		reportUnavailable(w, http.StatusNotFound, "no such result", "the result id is malformed")
		return
	}

	// AUTH BEFORE RUN RESOLUTION (INV-1B): same two-phase guard flow as
	// the testRun mount (auth demand, one indexed row read, project
	// gates + scope, then synthesis).
	va, ok := s.viewerAuthenticate(w, r)
	if !ok {
		return
	}
	project, err := s.reports.TestRunProjectID(r.Context(), testRun)
	if err != nil {
		s.handleViewerBuildErr(w, err)
		return
	}
	ctx, ok := s.viewerProjectGate(r.Context(), w, r, va, project)
	if !ok {
		return
	}
	// The principal and the org ride the request below the gate (the
	// sub-handlers read r.Context() and s.org(r)); the handler's own reads
	// of the tree pass ctx itself.
	r = r.WithContext(ctx)
	if !s.viewerRunVisible(w, r, project, testRun) {
		return
	}
	// THE ACCESS STAMP (add-access-aware-retention): the per-result
	// viewer resolved the run — one request, one run stamp, before the
	// memoized snapshot below.
	s.stampRun(testRun)
	snap, err := s.reports.ResultSnapshotFor(ctx, "", testRun, result)
	if err != nil {
		if errors.Is(err, reports.ErrResultNotFound) {
			// No oracle: a foreign-project testRun resolves the same way.
			reportUnavailable(w, http.StatusNotFound, "no such result",
				"the result does not exist in this testRun (or belongs to another project)")
			return
		}
		s.handleViewerBuildErr(w, err)
		return
	}

	// r.URL.Path never carries the query string — no trim needed here.
	prefix := "/testruns/" + testRun + "/results/" + result + "/report/"
	p := strings.TrimPrefix(r.URL.Path, prefix)
	s.serveViewerTree(w, r, snap, testRun, p)
}

// serveViewerTree serves one viewer response below the mount root: the
// shell (per-request nonce CSP), brand/vendored assets, attachment
// streams, and synthesized data files. Shared by the testRun mount and the
// per-result mount — byte-identical contract, different snapshots.
func (s *Server) serveViewerTree(w http.ResponseWriter, r *http.Request, snap *reports.Snapshot, testRun, p string) {
	// TRAVERSAL GUARD (defense in depth, before any snapshot-dependent
	// branch): ServeMux never dispatches a literal dot-dot path (it
	// redirects to the cleaned path), but %-escaped dots (%2e%2e) survive
	// the mux's escaped-path cleaning and arrive here DECODED — p is cut
	// from r.URL.Path, so "…/report/%2e%2e/%2e%2e/etc/passwd" yields
	// p="../../etc/passwd". No legitimate asset, synthesized data file, or
	// attachment id contains a dot-dot segment (or a backslash, the
	// windows-separator smuggling form the vendored/brand guards reject):
	// reject at the mount with 400 rather than relying on every downstream
	// lookup to miss.
	if strings.Contains(p, "\\") || hasDotDotSegment(p) {
		reportUnavailable(w, http.StatusBadRequest,
			"malformed path below the report mount",
			"dot-dot segments are never valid below the mount")
		return
	}

	// Link-mode testRuns are not served by us at all (spec 06): point at the
	// external report rather than rendering an empty shell.
	if st := reports.StatusOf(snap); st.Mode == "link" {
		reportUnavailable(w, http.StatusNotFound,
			"this testRun uses an external report (link mode)",
			"open "+st.URL)
		return
	}
	if !stOK(snap) {
		reportUnavailable(w, http.StatusNotFound,
			"the testRun has no results to synthesize a report from",
			"upload results first (POST /api/v1/projects/{p}/testruns/{l}/uploads)")
		return
	}

	// The shell itself.
	if p == "" || p == "index.html" {
		s.serveShell(w, r, snap)
		return
	}

	// Branding assets (brand.css + self-hosted fonts).
	if b, ct, ok := reports.BrandFile(p); ok {
		w.Header().Set("Content-Type", ct)
		reports.ImmutableHeaders(w)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(b)
		return
	}

	// Attachment content: streamed from storage by blob hash. The vendored
	// build requests "{hash}{ext}?attachment" (mime-derived extension
	// appended client-side); our blob ids are the bare hash — strip ONE
	// trailing extension before the lookup so the vendored viewer's
	// attachment opens work (the composed viewer always asks bare-hash).
	if rest, ok := strings.CutPrefix(p, "data/attachments/"); ok && rest != "" && !strings.Contains(rest, "/") {
		if dot := strings.LastIndexByte(rest, '.'); dot > 0 {
			rest = rest[:dot]
		}
		s.serveAttachment(w, r, testRun, rest)
		return
	}

	// Vendored shell assets (content-hashed webpack outputs).
	if b, ct, ok := reports.VendoredFile(p); ok {
		w.Header().Set("Content-Type", ct)
		reports.ImmutableHeaders(w)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(b)
		return
	}

	// Synthesized data files.
	data, err := snap.Data(p)
	if err != nil {
		if errors.Is(err, reports.ErrUnavailable) {
			// The vendored build fetched something the synthesizer does not
			// produce: the golden fetch-contract test pins this set at
			// re-vendor time; at runtime this is the clear fallback.
			reportUnavailable(w, http.StatusNotFound,
				"no synthesized data for "+p,
				"the vendored viewer requested a path the synthesizer does not cover; this is a report-contract gap (see internal/reports/testdata/golden-fetch-paths.json)")
			return
		}
		s.writeErr(w, err)
		return
	}
	s.serveSynthesized(w, r, snap, data)
}

func (s *Server) handleViewerBuildErr(w http.ResponseWriter, err error) {
	if errors.Is(err, reports.ErrTestRunNotFound) {
		reportUnavailable(w, http.StatusNotFound, "no such test run",
			"the testRun does not exist (or belongs to another project)")
		return
	}
	s.writeErr(w, err)
}

func stOK(snap *reports.Snapshot) bool { return snap.Meta.Total > 0 }

// hasDotDotSegment reports whether any /-separated segment of p is "..".
// Segment-wise, not substring-wise: "a..b.css" is a legitimate (if odd)
// name, "a/../b" is a traversal.
func hasDotDotSegment(p string) bool {
	for _, seg := range strings.Split(p, "/") {
		if seg == ".." {
			return true
		}
	}
	return false
}

// serveShell writes the synthesized shell page: vendored entrypoints +
// per-testRun options + injected brand.css (spec 06 branding at serve time).
func (s *Server) serveShell(w http.ResponseWriter, r *http.Request, snap *reports.Snapshot) {
	// CSP nonce (review F2): the shell boots from inline scripts the
	// vendored bundle depends on (window.allureReportOptions, the base-href
	// pinner, the window.open guard, the trace notice, the attachment fetch
	// guard, the data-ready flag — six of them; the CLI template's window.allure
	// shim is deliberately not emitted, D4 in ShellHTML's enumeration: no viewer
	// bundle reads it) — script-src 'self' alone blocked every one of them in
	// real browsers,
	// breaking the viewer. A fresh per-request nonce admits exactly this
	// response's inline scripts and nothing else; 'unsafe-inline' is not an
	// option (it would re-open the XSS surface the nonce closes).
	nonce, err := viewerNonce()
	if err != nil {
		s.writeErr(w, err)
		return
	}
	sh := reports.ShellHTML(reports.ShellOptions{
		ReportName:  snap.ReportName(),
		CacheKey:    snap.ETag(),
		CreatedAt:   snap.FinishedOrCreated(),
		ReportUUID:  snap.Meta.ID,
		Start:       snap.Meta.StartedAt,
		Stop:        snap.Meta.EndedAt,
		Duration:    snap.Duration(),
		ExecutorURL: snap.Meta.Prop("build.url"),
		Executor:    firstNonEmptyStr(snap.Meta.Prop("build.name"), snap.Meta.Prop("executor.name")),
		BuildOrder:  parseI64(snap.Meta.Prop("build.order")),
		Nonce:       nonce,
	})
	// USER-CONTENT DOMAIN (add-security-gates 8.14): when the plane is
	// on, the shell's img-src and connect-src admit the content origin —
	// document-capable attachment bytes redirect there (SVG <img>, the
	// fetch-following flows), and the CSP must not turn that redirect
	// into a broken preview. OFF (default): the policy is byte-identical
	// to the pre-8.14 shell, font-src aside (below).
	cspExtra := s.contentCSPExtra()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	// The shell is tiny and carries per-testRun options (cacheKey drives
	// bustCache): always revalidate, never a stale shell.
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	// font-src admits data: fonts (openspec update-vendored-allure-report,
	// design §3): the 3.34.1 build carries its faces as data: URIs inside
	// the bundle (bytes already on the page — a font cannot run script, fetch
	// or read the page), the house baseline admits them (uiBaseCSP), and the
	// HTML attachment previews carry their own. Nothing else widens: the
	// scripts stay 'self' plus this nonce, never 'unsafe-inline'.
	w.Header().Set("Content-Security-Policy",
		"default-src 'self'; img-src 'self' data: blob:"+cspExtra+"; font-src 'self' data:; style-src 'self' 'unsafe-inline'; script-src 'self' 'nonce-"+nonce+"'; connect-src 'self'"+cspExtra)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(sh)
}

// viewerNonce mints the per-request CSP nonce for the shell's inline boot
// scripts (128 bits, base64url — CSP-nonce-safe characters, single use).
func viewerNonce() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("mint viewer nonce: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b[:]), nil
}

// serveAttachment is the APP-PLANE entry (the viewer mounts and the API's
// result-scoped stream): the user-content redirect decision rides here
// (add-security-gates 8.14). When the content domain is configured and the
// attachment is DOCUMENT-CAPABLE (HTML/XHTML/SVG — declared mime or name),
// the request redirects to a freshly minted signed URL on the content
// host; the caller has already passed the viewer's auth + visibility
// gates, so the mint is a capability grant to a principal who may
// read the bytes. Non-document bytes and the OFF (default) mode serve
// same-origin exactly as before. The content plane calls
// serveAttachmentRow directly — the signature, not this seam,
// authorizes there.
//
// THE READ'S ANSWER BY CAUSE (openspec fix-attachment-read-failure-distinction)
// is openAttachment's, shared with serveAttachmentRow: the placeholder 404
// is for an absent object, a corrupt frame at the open and an unknown hash
// alone — a storage that did not answer is the one error writer's 503
// storage-slow, never the placeholder.
func (s *Server) serveAttachment(w http.ResponseWriter, r *http.Request, testRun, id string) {
	if s.contentActive() {
		rc, att, ok := s.openAttachment(w, r, testRun, id)
		if !ok {
			return
		}
		_ = rc.Close() // the redirect does not stream; the content fetch re-resolves
		if documentCapableAttachment(att.Name, att.Mime) {
			s.contentRedirect(w, r, r.URL.Path)
			return
		}
	}
	s.serveAttachmentRow(w, r, testRun, id)
}

// openAttachment is the report's attachment read's ONE classification
// (openspec fix-attachment-read-failure-distinction): the live read's typed
// errors are told apart HERE — by the sentinel and the store's own
// sentinels, never by a status string or a message — and both entries
// (serveAttachment on the app plane's mount and the API's result-scoped
// stream, serveAttachmentRow on the user-content plane) answer through it:
//
//   - reports.ErrAttachmentNotFound (the testrun carries no attachment of
//     the hash), storage.ErrNotFound (the storage's: a blob key's, a gone or
//     short or unverified pack's, a flagged pack's, a purged member's) and
//     storage.ErrCorrupt (a frame the store's decoder rejects at the open)
//     answer serveAttachmentMissing — the placeholder 404. The reader's
//     flags are its own law (a blob key's not-found or rejected frame flags
//     the ledger row, a pack's failure flags the pack): nothing is flagged
//     here, and nothing else is a miss.
//   - a request whose context is done (the caller left) writes nothing and
//     logs nothing above Debug: the storage gives the caller its own
//     context error, never a verdict (the storage letter), and an ERROR
//     line per departure under a slow storage would chase ghosts.
//   - everything else goes to writeErr: the one error writer classifies the
//     storage's verdict itself (storage.IsVerdict — the slow kind's 503
//     storage-slow with Retry-After, never a 500 for a slow storage; the
//     reader flagged nothing for it), any other error the opaque 500 with
//     its correlation id and one ERROR line.
//
// ok is false once the answer was written here, or deliberately not.
func (s *Server) openAttachment(w http.ResponseWriter, r *http.Request, testRun, id string) (rc io.ReadCloser, att *reports.AttachmentRow, ok bool) {
	rc, att, err := s.reports.AttachmentLive(r.Context(), testRun, id)
	if err == nil {
		return rc, att, true
	}
	switch {
	case errors.Is(err, reports.ErrAttachmentNotFound), errors.Is(err, storage.ErrNotFound), errors.Is(err, storage.ErrCorrupt):
		s.serveAttachmentMissing(w)
	case r.Context().Err() != nil:
		s.log.Debug("serve report attachment: the caller left", "testRunId", testRun, "hash", id, "err", err.Error())
	default:
		s.writeErr(w, err)
	}
	return nil, nil, false
}

// serveAttachmentMissing is the placeholder-404 both attachment entries
// share (openAttachment's table: an object the storage does not have —
// pruned or missing, its not-found — a frame the store's decoder rejects
// at the open, or a hash the testrun carries no attachment of). Honest,
// never fabricated bytes; and "pruned/missing blob" alone is no longer the
// whole truth of the 404: a storage that did not answer is the error
// writer's 503, never this answer. The bytes are the standing ones.
func (s *Server) serveAttachmentMissing(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNotFound)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"status": 404, "error": "report-attachment-unavailable",
		"message":  "the attachment blob is pruned or missing from storage",
		"guidance": "report data references it as a placeholder (missed); retention removed the underlying object",
	})
}

// serveAttachmentRow streams one attachment blob (decompress-on-get is the
// storage layer's contract) — LIVE-STATE (add-ui-complete fix): the row
// and blob resolve from the CURRENT DB + storage, never a memoized
// snapshot, so a blob that links to an already-counted result in a later
// batch serves immediately. The read's answer by cause is openAttachment's
// (the placeholder 404 is for an absent object, a corrupt frame at the open
// and an unknown hash; a storage that did not answer is the one error
// writer's 503 storage-slow; any other error its opaque 500).
//
// XSS GUARD (review F1, spec 06 "user HTML is never rendered inline from
// our origin"): the attachment's declared type is USER INPUT from the
// uploaded results — streaming it straight into a Content-Type served
// inline would let an uploaded text/html execute on our origin. The same
// strict allowlist as the /files tree applies (attachmentServeType below,
// reusing serveType/inlineAllowed from spec 02/03): only image/video/zip
// render inline, active types downgrade to inert text/plain, everything
// else downloads. On the USER-CONTENT plane this helper is the server
// too: the same laws, another origin — a misrender there can still never
// execute on the application's site.
func (s *Server) serveAttachmentRow(w http.ResponseWriter, r *http.Request, testRun, id string) {
	rc, att, ok := s.openAttachment(w, r, testRun, id)
	if !ok {
		return
	}
	defer func() { _ = rc.Close() }()
	// THE ACCESS STAMPS (add-access-aware-retention, design §2.2 — a byte
	// plane): the run BESIDE the object it serves — the blob row by (org,
	// hash) for a blob-keyed ref (its read propagates to every run whose
	// live ref names the same shared blob), the pack row by the ref's key
	// for a packed member (a pack is run-scoped; its stamp feeds the run
	// whose pack row it is). A pruned/missing object serves nothing
	// (the 404 above) and stamps nothing.
	s.stampRun(testRun)
	s.stampRef(att.Ref)
	ct, inline := attachmentServeType(att.Name, att.Mime)
	w.Header().Set("Content-Type", ct)
	// ATTACHMENT CLASS (the serving/caching policy): content-addressed by
	// construction — the URL id IS the blob's sha256, and the same hash
	// always means the same bytes — so the response is immutable with the
	// content hash as the ETag (If-None-Match revalidation is a free 304;
	// no upload window needed). Default visibility is PRIVATE (attachments
	// can be sensitive; shared caches must not retain them) — the only
	// opt-out is server.public_attachments, which flips exactly this class
	// to public for deployments fronted by an operator-controlled private
	// CDN. Auth still applies to every route either way; the flag is a
	// cache-visibility choice, never an access-control one.
	w.Header().Set("ETag", quoteETag(att.Hash))
	if s.cfg.PublicAttachments {
		w.Header().Set("Cache-Control", "public, immutable, max-age=31536000")
	} else {
		w.Header().Set("Cache-Control", "private, immutable, max-age=31536000")
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if inline {
		w.Header().Set("Content-Disposition", "inline")
		attachmentInlineCSP(w, ct)
	} else {
		w.Header().Set("Content-Disposition", "attachment")
		// Defense in depth on the download path: even a disposition
		// regression could not make this response execute anything.
		w.Header().Set("Content-Security-Policy", "default-src 'none'")
	}
	if etagMatch(r.Header.Get("If-None-Match"), att.Hash) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	if _, err := io.Copy(w, rc); err != nil {
		s.log.Error("serve report attachment", "ref", id, "err", err)
	}
}

// attachmentServeType resolves one attachment's serving Content-Type and
// inline-ability from the user-declared mime + file NAME, for the REPORT
// VIEWER surfaces (the testRun mount, the per-result mount, and comment
// attachments). The declared mime may only UNLOCK inline for the
// viewer's allowlist (viewerInlineAllowed — the files tree's strict set
// widened by the attachment-parity batch); HTML/XHTML and other text
// types become inert text/plain (viewable as source after download,
// impossible to execute from our origin), and unrecognized declarations
// fall back to the NAME's extension — the viewer's new-suffix arm first
// (bmp/tiff/svg/ogg parity), then the files tree's serveType map
// (unknown = octet-stream).
func attachmentServeType(name, declared string) (ct string, inline bool) {
	if d := strings.ToLower(strings.TrimSpace(declared)); d != "" {
		if viewerInlineAllowed(d) {
			return d, true
		}
		if strings.HasPrefix(d, "text/") || d == "application/xhtml+xml" {
			return "text/plain; charset=utf-8", false
		}
	}
	lower := strings.ToLower(name)
	switch {
	case strings.HasSuffix(lower, ".bmp"):
		return "image/bmp", true
	case strings.HasSuffix(lower, ".tif"), strings.HasSuffix(lower, ".tiff"):
		return "image/tiff", true
	case strings.HasSuffix(lower, ".svg"):
		return "image/svg+xml", true
	case strings.HasSuffix(lower, ".ogg"):
		return "video/ogg", true
	}
	return serveType(name, "")
}

// viewerInlineAllowed is the report-viewer attachment allowlist: the
// files tree's strict set (inlineAllowed, spec 02/03) WIDENED by the
// attachment-parity batch (web lane) — bmp, tiff and svg render via
// <img>, ogg via <video>, each with its NATURAL content type (an
// unknown-but-inline-safe declaration must not downgrade or download).
// SVG is the one widening that carries script risk: <img> contexts never
// execute scripts, and the inline serve pins a script-blocking CSP
// (attachmentInlineCSP) so a direct navigation cannot either.
func viewerInlineAllowed(mime string) bool {
	switch mime {
	case "image/png", "image/jpeg", "image/gif", "image/webp",
		"image/bmp", "image/tiff", "image/svg+xml",
		"video/mp4", "video/webm", "video/ogg", "application/zip": // zip-report (spec 02)
		return true
	}
	return false
}

// attachmentInlineCSP pins the svg hardening on inline serves: SVG is
// the one inline-allowed type that can carry script — <img> contexts
// never execute it, but a DIRECT navigation to the attachment URL would,
// so the response carries a script-blocking CSP (defense-in-depth; the
// attachment-parity decision). Internal <style> stays live so the SVG
// renders faithfully; external references stay blocked.
func attachmentInlineCSP(w http.ResponseWriter, ct string) {
	if strings.HasPrefix(ct, "image/svg+xml") {
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'")
	}
}

// serveSynthesized writes one synthesized data file with the two-class
// serving policy: the response ALWAYS carries the etagFor validator, and
// the Cache-Control directive switches on the lifecycle the server
// already knows —
//
//	LIVE      private, no-cache   mutable-while-live: store-then-
//	                              revalidate-every-time; 304s are free
//	                              and correct (the stamp moves with every
//	                              ingest / property edit)
//	FINISHED  private, max-age=300  bounded-after-finish: the run is
//	                              frozen (only property edits move the
//	                              stamp — the props digest is folded into
//	                              etagFor), so a short freshness window
//	                              saves the round-trip entirely and a
//	                              stale window is capped at 5 minutes
//
// This replaces spec 06's blanket no-store for synthesized data (the
// review-F6 deviation, widened by the serving/caching policy change): the
// ETag hashes every synthesis input (counters, result seq, case-stats
// version, policy, props digest, vendored version) and the synthesizer's
// own revision, and the memoized path (SnapshotFor) re-checks those inputs
// on every request — a 304 is provably byte-identical data, bought for one
// cheap row read instead of a full rebuild + transfer per file.
func (s *Server) serveSynthesized(w http.ResponseWriter, r *http.Request, snap *reports.Snapshot, data json.RawMessage) {
	etag := snap.ETag()
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("ETag", quoteETag(etag))
	if snap.Meta.Live() {
		w.Header().Set("Cache-Control", "private, no-cache")
	} else {
		w.Header().Set("Cache-Control", "private, max-age=300")
	}
	if etagMatch(r.Header.Get("If-None-Match"), etag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data) //nolint:gosec // G705: the synthesizer's own JSON (json.Marshal output over the run's snapshot: every user string JSON-escaped) served as application/json; charset=utf-8 under the securityHeaders nosniff baseline; no Content-Disposition on this data plane (the attachment download plane serves the stored bytes with attachment and nosniff) (fix-lint-gosec, R-LG-8)
}

// synthesisProject resolves the project id the synthesis planes key
// on: the URL project for a real read; for a VIRTUAL id the run's
// REAL project (the synthesizer binds its own project equality, so a
// virtual id — which owns no runs — would 404 a run the visibility
// gate just proved viewable; the run's member is the only honest
// build key). The gates above (auth middleware + viewerRunVisible)
// already proved the run visible through the virtual scope, so this
// resolution only redirects the build, never the access: the data
// served is exactly what the gates admitted. A store failure on the
// virtual resolution fails CLOSED (503) — the same posture the query
// seam's resolveScope takes; a missing run maps to the caller's own
// no-oracle miss shape.
func (s *Server) synthesisProject(r *http.Request, project, testRun string) (string, error) {
	vp, verr := s.virtualProject(r.Context(), s.org(r), project)
	if verr != nil {
		return "", &ingest.APIError{Status: 503, Code: "virtual-unavailable",
			Message:  "the virtual project could not be resolved: " + verr.Error(),
			Guidance: "retry; if this persists, an operator must check the database"}
	}
	if vp == nil {
		return project, nil // a real project (or the resolver's cached miss)
	}
	return s.reports.TestRunProjectID(r.Context(), testRun)
}

// handleReportStatus answers the UI's routing question (spec 06 API):
// {mode, available, synthesis_ok, vendored_version} — embedded viewer vs
// link-out. The auth middleware enforces this /api/v1 route (scope
// testRuns:read, project isolation).
//
// Fresh Build, deliberately NOT the memoized SnapshotFor: this is the
// synthesis-health surface, and the ledger's flags are read at build
// time — a flagged attachment must surface as synthesis_ok: partial at
// call time (no storage request: the report reads the ledger, never the
// object store).
// The route sits behind the auth middleware's limiter, so a per-request
// build here is not the unauthenticated-Build DoS the viewer mount fixed.
func (s *Server) handleReportStatus(w http.ResponseWriter, r *http.Request) {
	// The report-status API is a run-detail read: the standing-filter
	// boundary applies before any synthesis work (slice 3).
	if !s.viewerRunVisible(w, r, r.PathValue("project"), r.PathValue("testRun")) {
		return
	}
	// THE ACCESS STAMP (add-access-aware-retention): the status read
	// resolved the run.
	s.stampRun(r.PathValue("testRun"))
	// VIRTUAL URL: the synthesis keys on the run's REAL member project
	// (fix-virtual-project-resolution — the build's own project equality
	// never resolved through virtual_project_members before).
	buildProject, serr := s.synthesisProject(r, r.PathValue("project"), r.PathValue("testRun"))
	if serr != nil {
		s.handleViewerBuildErr(w, serr)
		return
	}
	snap, err := s.reports.Build(r.Context(), buildProject, r.PathValue("testRun"))
	if err != nil {
		if errors.Is(err, reports.ErrTestRunNotFound) {
			s.writeJSON(w, http.StatusNotFound, &ingest.APIError{Status: 404, Code: "testrun-not-found",
				Message: "no such test run"})
			return
		}
		s.writeErr(w, err)
		return
	}
	st := reports.StatusOf(snap)
	// Rendered link templates (add-link-templates) merge into the report
	// links block AFTER the run's own declared links: configured links
	// (commit → GitLab, ticket, log bucket) augment what the executor
	// reported. Read-side render — the synthesizer stays engine-free.
	// The same detail read fills the live knownFailsResolvedSince badge
	// (add-run-verdict-known-fails) — the snapshot fields themselves come
	// from StatusOf.
	if d, _, aerr := s.q.GetTestRunDetail(r.Context(), s.org(r), r.PathValue("project"), r.PathValue("testRun")); aerr == nil {
		st.Links = append(st.Links, s.renderStatusLinks(r.Context(), &d.TestRunItem, d.Properties)...)
		st.KnownFailsResolvedSince = d.KnownFailsResolvedSince
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"data": st})
}

// handleResultAttachments lists one result's attachments (add-ui-complete
// P2): name/mime/size/hash + the honest missed flag (pruned blob → the
// viewer URL answers the explicit placeholder, never fabricated bytes) +
// the viewer URL the bytes stream from. Enforced by the auth middleware
// (scope results:read, project isolation) like the rest of /api/v1.
func (s *Server) handleResultAttachments(w http.ResponseWriter, r *http.Request) {
	// Attachments are run data (slice 3): the boundary gates the listing
	// like every other run-scoped read.
	if !s.viewerRunVisible(w, r, r.PathValue("project"), r.PathValue("testRun")) {
		return
	}
	// THE ACCESS STAMP (add-access-aware-retention): the attachments
	// listing resolved the run (a listing of RESULTS stamps nothing; this
	// is the run-scoped entries list of one result's surface).
	s.stampRun(r.PathValue("testRun"))
	// VIRTUAL URL: the snapshot plane keys on the run's REAL member
	// project (same resolution as report-status above).
	attProject, serr := s.synthesisProject(r, r.PathValue("project"), r.PathValue("testRun"))
	if serr != nil {
		if errors.Is(serr, reports.ErrTestRunNotFound) {
			s.writeJSON(w, http.StatusNotFound, &ingest.APIError{Status: 404, Code: "result-not-found",
				Message: "no such result in this testRun"})
			return
		}
		s.writeErr(w, serr)
		return
	}
	items, err := s.reports.AttachmentsFor(r.Context(),
		attProject, r.PathValue("testRun"), r.PathValue("result"))
	if err != nil {
		if errors.Is(err, reports.ErrResultNotFound) || errors.Is(err, reports.ErrTestRunNotFound) {
			s.writeJSON(w, http.StatusNotFound, &ingest.APIError{Status: 404, Code: "result-not-found",
				Message: "no such result in this testRun"})
			return
		}
		s.writeErr(w, err)
		return
	}
	if items == nil {
		items = []reports.AttachmentInfo{}
	}
	// USER-CONTENT DOMAIN (add-security-gates 8.14): when the plane is
	// on, the handed-out viewer URLs become freshly minted SIGNED content-
	// domain URLs (this route already sits behind the middleware's scope
	// check — the mint is a capability grant to a reader). The SPA ignores
	// this field today (it composes its own paths and meets the redirect
	// seam); API consumers get the honest SaaS spelling. TTL is short —
	// refetch the listing when links age out.
	if s.contentActive() {
		for i := range items {
			if strings.HasPrefix(items[i].URL, "/") {
				items[i].URL = s.contentURL(items[i].URL)
			}
		}
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{
		"data": items,
		"page": map[string]any{"limit": len(items), "offset": 0, "total": len(items)},
	})
}

// --- small helpers --------------------------------------------------------------

func validTestRunID(id string) error {
	if id == "" || len(id) > 128 || strings.ContainsAny(id, "/\\?#") {
		return errors.New("malformed testRun id")
	}
	return nil
}

func parseI64(s string) int64 {
	var n int64
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0
		}
		n = n*10 + int64(c-'0')
	}
	return n
}
