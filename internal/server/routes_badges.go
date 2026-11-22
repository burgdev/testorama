// Nav-badge API route (openspec add-ux-overhaul, lane G6): ONE aggregate
// read behind the nav rail's badges. The rail polls it per effective
// project; the CLIENT owns the "new since my last visit" stamps
// (localStorage per user) and sends them as since_runs / since_cases
// (unix ms), so the server stays stateless about visits:
//
//	new_testruns   = COUNT(testruns WHERE created_at > since_runs)
//	                 — compiled through the SAME query seam as the list
//	                 (visibility boundary, org scope, hidden seam, virtual
//	                 projects), so the badge can never disagree with the
//	                 table it points at.
//	new_testcases  = COUNT(test_cases WHERE first_seen_at > since_cases)
//	                 — same seam, the cases family.
//	open_defects   = the registry's open lane total (state new|known),
//	                 read with limit=1 through ListDefects (the table's
//	                 own visibility boundary applies; the STICKY count
//	                 clears only when the defects themselves change).
//	suggested_defects = the queue's OPEN suggestion total (state open),
//	                 read with limit=1 through ListSuggestions behind the
//	                 same defects:read gate — equals the registry's
//	                 Suggested chip count for the project (sticky the
//	                 same way open_defects is; fix-defect-icon-system
//	                 §2c: the nav badge pair the owner ruled "with the
//	                 same color as in the defect view").
//	storage        = global blob usage vs the configured quota cap
//	                 (ledger SUM, never a storage-backend call). Reported
//	                 only to callers holding usage:read — usage is an
//	                 admin-plane resource (read:* never unlocks it), and
//	                 quota pressure is an operator fact, not project
//	                 content. Degrades to null (no badge) when the
//	                 retention/quota config cannot resolve or no cap is
//	                 set; threshold LEVELS live in the UI (warn/error
//	                 percentages), no new config surface.
//
// Auth plane: KindSelf (the me plane — the principal is the resource)
// so the middleware skips the scope check; the handler therefore runs
// the project isolation itself (AllowedProject, else the middleware's
// byte-identical no-leak 404) AND the per-count read scopes (fix
// round, the Opus security finding): each count rides the SAME scope
// its surface's own list route checks (testruns:read, testcases:read,
// defects:read — resolved GrantsIn, exactly as the KindProject
// middleware does), so a results:write-only CI key pinned to the
// project learns NOTHING about its content — an unread surface's
// count degrades to 0 ("no badge" is the honest answer for a surface
// the key cannot open; never a 403 — the aggregate is one ambient
// me-plane read). No audit row: this is a status-class
// aggregate polled at badge cadence, not the A8 analytics surface
// (GET /admin/usage stays the audited read).
package server

import (
	"context"
	"net/http"
	"net/url"
	"strconv"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/query"
)

func (s *Server) routesBadges(m *http.ServeMux) {
	m.HandleFunc("GET /api/v1/me/nav-badges", s.handleNavBadges)
}

// navBadgesView is the aggregate response body.
type navBadgesView struct {
	NewTestruns     int64            `json:"new_testruns"`
	NewTestcases    int64            `json:"new_testcases"`
	OpenDefects     int64            `json:"open_defects"`
	SuggestedDefect int64            `json:"suggested_defects"`
	Storage         *navBadgeStorage `json:"storage"` // null = no badge (no cap / unreadable / unprivileged)
}

// navBadgeStorage is the quota-pressure pair; the LEVEL (warning/error)
// is a UI threshold over pct, deliberately not server vocabulary.
type navBadgeStorage struct {
	UsedBytes int64    `json:"used_bytes"`
	CapBytes  int64    `json:"cap_bytes"`
	Pct       *float64 `json:"pct"` // null when cap_bytes <= 0 (quota off)
}

// parseSinceMs reads one since_* param: absent or empty = 0 (no count —
// a client with no visit stamp is at its baseline, never "everything is
// new"); a unix-ms integer >= 0; anything else is an honest 400.
func parseSinceMs(q url.Values, key string) (int64, bool) {
	v := q.Get(key)
	if v == "" {
		return 0, true
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil || n < 0 {
		return 0, false
	}
	return n, true
}

func (s *Server) handleNavBadges(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	project := q.Get("project")
	if project == "" {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "project-required",
			Message:  "nav badges are project-scoped: pass ?project=<id>",
			Guidance: "the rail binds badges to the project its section links open"})
		return
	}
	sinceRuns, ok := parseSinceMs(q, "since_runs")
	if !ok {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-since-runs",
			Message: "since_runs must be a non-negative unix-ms integer"})
		return
	}
	sinceCases, ok := parseSinceMs(q, "since_cases")
	if !ok {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-since-cases",
			Message: "since_cases must be a non-negative unix-ms integer"})
		return
	}
	// Project isolation (the KindSelf lane's own gate): the same
	// AllowedProject the middleware runs on KindProject routes, answered
	// with the same byte-identical no-leak 404 — "no access" and "does
	// not exist" stay indistinguishable.
	p := auth.PrincipalFromContext(r.Context())
	if p == nil {
		s.writeJSON(w, http.StatusUnauthorized, &ingest.APIError{Status: 401,
			Code: "unauthorized", Message: "no principal on this request"})
		return
	}
	if !p.AllowedProject(project) {
		s.writeJSON(w, http.StatusNotFound, &ingest.APIError{Status: 404,
			Code:     "project-not-found",
			Message:  "project " + strconv.Quote(project) + " does not exist",
			Guidance: "create it first or enable TESTORAMA_AUTO_CREATE_PROJECTS"})
		return
	}

	ctx := r.Context()
	org := s.org(r)
	view := &navBadgesView{Storage: s.navBadgeStorage(ctx, p)}
	// Per-count read scopes (fix round): the SAME grants the underlying
	// lists check — GrantsIn, so a user principal's per-project bundle
	// (and the org content bundle) applies exactly as on the lists, and
	// key principals fall back to their flat scope set. An ungranted
	// surface is simply not counted (0) — the query never runs for it.
	canRuns := p.GrantsIn(project, auth.Scope{Resource: "testruns", Action: "read"})
	canCases := p.GrantsIn(project, auth.Scope{Resource: "testcases", Action: "read"})
	canDefects := p.GrantsIn(project, auth.Scope{Resource: "defects", Action: "read"})
	if canRuns && sinceRuns > 0 {
		// The count rides the list's own filter compiler (FIQL created=gt=)
		// so org scope, the standing-filter boundary, the hidden seam and
		// virtual-project membership all apply exactly as on /testruns.
		// Injection-safe by construction: sinceRuns is ParseInt-validated
		// then re-rendered (digits only), and the RSQL compiler turns the
		// literal into a ? placeholder — never raw SQL text.
		n, aerr := s.q.TestRunCount(ctx, org, project, query.ListOpts{Filter: "created=gt=" + strconv.FormatInt(sinceRuns, 10)}) // nosemgrep
		if aerr != nil {
			s.writeErr(w, aerr)
			return
		}
		view.NewTestruns = n
	}
	if canCases && sinceCases > 0 {
		n, aerr := s.q.CaseCount(ctx, org, project, query.ListOpts{Filter: "first_seen=gt=" + strconv.FormatInt(sinceCases, 10)})
		if aerr != nil {
			s.writeErr(w, aerr)
			return
		}
		view.NewTestcases = n
	}
	// Sticky: the open-defect total through the registry's own query
	// (limit=1 — only the count is wanted), behind the defects list's
	// own read scope.
	if canDefects {
		if _, total, err := s.tri.ListDefects(ctx, project, "open", "", "", "", "", 1, 0, "", nil); err != nil {
			s.writeErr(w, asAPIErr(err))
			return
		} else {
			view.OpenDefects = total
		}
		// the suggested twin (fix-defect-icon-system §2c): the queue's
		// OPEN total through ListSuggestions (state "" = open; the
		// visibility boundary is inside), same gate — the count the
		// registry's Suggested chip prints.
		if _, total, err := s.tri.ListSuggestions(ctx, project, "", "", "", 1, 0); err != nil {
			s.writeErr(w, asAPIErr(err))
			return
		} else {
			view.SuggestedDefect = total
		}
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"data": view})
}

// navBadgeStorage resolves the quota-pressure pair for callers holding
// usage:read; nil (no badge) for everyone else and for off/unresolvable
// quotas. One ledger SUM + the retention view already cached by the
// analytics surface's own resolution path.
func (s *Server) navBadgeStorage(ctx context.Context, p *auth.Principal) *navBadgeStorage {
	if !p.Grants(auth.Scope{Resource: "usage", Action: "read"}) {
		return nil
	}
	used, err := ops.GlobalUsage(ctx, s.db)
	if err != nil {
		return nil // status-class read: degrade to "no badge", never a 500
	}
	ret, err := s.retentionView()
	if err != nil || ret.Quota.GlobalBytes <= 0 {
		return nil // no cap configured (quota off) or config unreadable
	}
	out := &navBadgeStorage{UsedBytes: used, CapBytes: ret.Quota.GlobalBytes}
	pct := float64(used) / float64(ret.Quota.GlobalBytes)
	out.Pct = &pct
	return out
}
