// Defect issue endpoints (openspec add-defect-issues, reborn on the
// typed external-link store by add-defect-typed-links): the manual
// paste-a-URL chip list, the copy-text composer draft, and the
// synchronous tracker create — all under /projects/{p}/defects/{id}/…,
// riding the defects:read / defects:write scope planes (the auth
// middleware route table; handlers never scope-check).
//
// The ISSUE surface is now a projection of the generic external_links
// store (owner defect, type issue — the born-issue rewrite; rows are
// lnk_ ids): the merged chip list (GET /defects/{id}/issues) unions the
// issue-type manual rows with the tracker plane's auto-created mapping
// (tracker_issues), URL-deduped — a sync-created issue lands in both
// stores but shows once. The full typed surface (all types, the
// registry, the open/closed lifecycle) lives one path over:
// routes_extlinks.go's /defects/{id}/extlinks.
//
//	POST   /defects/{id}/issues          manual add (url, title?) — type issue
//	DELETE /defects/{id}/issues/{name}   manual remove
//	GET    /defects/{id}/issue-draft     the composer render (dialog
//	                                     preview + create share the fn)
//	POST   /defects/{id}/issues/create   sync create via the configured
//	                                     tracker plane (409 no-tracker)
package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/links"
	"github.com/burgdev/testorama/internal/tracker"
	"github.com/burgdev/testorama/internal/triage"
)

// handleDefectIssues lists every issue linked to a defect: issue-type
// manual rows (external_links, newest first) unioned with the tracker
// plane's auto-created mapping (tracker_issues), deduped by URL so a
// synchronously created issue (stored in both) shows once.
func (s *Server) handleDefectIssues(w http.ResponseWriter, r *http.Request) {
	project, id := r.PathValue("project"), r.PathValue("id")
	if _, _, _, _, _, derr := s.tri.GetDefect(r.Context(), project, id); derr != nil {
		s.writeErr(w, asAPIErr(derr))
		return
	}
	manual, err := s.extLinks.List(r.Context(), links.OwnerDefect, id)
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	auto, err := s.trkStore.LinksForDefect(r.Context(), project, id)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	out := make([]defectIssueView, 0, len(manual)+len(auto))
	seen := make(map[string]bool, len(manual))
	for _, m := range manual {
		if m.TypeKey != links.TypeIssue {
			continue // the issue surface projects issue-type rows only
		}
		seen[trimSlash(m.URL)] = true
		out = append(out, linkToIssueView(m))
	}
	for _, a := range auto {
		if seen[trimSlash(a.IssueURL)] {
			continue // already shown as its manual/sync row
		}
		out = append(out, defectIssueView{
			ID: a.ID, URL: a.IssueURL, Tracker: a.Tracker, IssueRef: a.IssueKey,
			AddedAt: a.CreatedAt, Source: "tracker", State: a.State,
		})
	}
	// Newest first across both sources; ties keep source order (manual
	// links before auto mappings — both already newest-first internally).
	sort.SliceStable(out, func(i, j int) bool { return out[i].AddedAt > out[j].AddedAt })
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": map[string]any{"issues": out}})
}

func trimSlash(u string) string { return strings.TrimRight(u, "/") }

// defectIssueView is one chip row of the merged issue list (the legacy
// /issues projection shape, unchanged on the wire).
type defectIssueView struct {
	ID       string `json:"id"`
	URL      string `json:"url"`
	Tracker  string `json:"tracker"`
	IssueRef string `json:"issueRef"`
	Title    string `json:"title"`
	AddedBy  string `json:"addedBy"`
	AddedAt  int64  `json:"addedAt"`
	Source   string `json:"source"`          // manual | tracker
	State    string `json:"state,omitempty"` // tracker rows: last-known issue state
}

// linkToIssueView lifts one stored issue-type link into the legacy chip
// shape (the generic store keeps tracker "" for unknown hosts; the
// legacy issue vocabulary renders that as "custom").
func linkToIssueView(m *links.Link) defectIssueView {
	tracker := m.Tracker
	if tracker == "" {
		tracker = "custom"
	}
	return defectIssueView{
		ID: m.ID, URL: m.URL, Tracker: tracker, IssueRef: m.Ref, Title: m.Title,
		AddedBy: m.AddedBy, AddedAt: m.AddedAt, Source: "manual",
	}
}

// handleDefectIssueLinkAdd stores one manual ISSUE link (paste-a-URL).
// The defect gate runs BEFORE body validation — a foreign or missing
// defect id answers the same no-leak 404 whatever the body carries
// (the foreign-id matrix law).
func (s *Server) handleDefectIssueLinkAdd(w http.ResponseWriter, r *http.Request) {
	project, id := r.PathValue("project"), r.PathValue("id")
	if _, _, _, _, _, derr := s.tri.GetDefect(r.Context(), project, id); derr != nil {
		s.writeErr(w, asAPIErr(derr))
		return
	}
	var body struct {
		URL   string `json:"url"`
		Title string `json:"title"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	issue, err := s.extLinks.Add(r.Context(), s.org(r), actorOf(r), project,
		links.OwnerDefect, id, links.TypeIssue, body.URL, strings.TrimSpace(body.Title))
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "defect.issue.link", Target: "defect:" + id,
		After:    map[string]any{"url": issue.URL, "tracker": issue.Tracker, "ref": issue.Ref},
		SourceIP: s.clientIP(r),
	})
	writeJSONRaw(w, http.StatusCreated, map[string]any{"data": map[string]any{"issue": linkToIssueView(issue)}})
}

// handleDefectIssueLinkDelete removes one manual link (auto-created
// tracker mappings answer the same 404 — they are the plane's rows).
// The defect gate runs FIRST: the store is owner-keyed, so without it a
// foreign-org defect id would leak existence (and worse) — the no-leak
// law the old triage-internal store carried.
func (s *Server) handleDefectIssueLinkDelete(w http.ResponseWriter, r *http.Request) {
	project, id := r.PathValue("project"), r.PathValue("id")
	if _, _, _, _, _, derr := s.tri.GetDefect(r.Context(), project, id); derr != nil {
		s.writeErr(w, asAPIErr(derr))
		return
	}
	if err := s.extLinks.Remove(r.Context(), links.OwnerDefect, id, r.PathValue("name")); err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "defect.issue.unlink", Target: "defect:" + id,
		After:    map[string]any{"issueLink": r.PathValue("name")},
		SourceIP: s.clientIP(r),
	})
	w.WriteHeader(http.StatusNoContent)
}

// handleDefectIssueDraft renders the composer output server-side — the
// SAME fn the create endpoint uses, so the dialog's live preview is
// exactly what gets filed. sections= is a comma list (absent → the
// default set); format= markdown|text (default markdown).
func (s *Server) handleDefectIssueDraft(w http.ResponseWriter, r *http.Request) {
	project, id := r.PathValue("project"), r.PathValue("id")
	if _, _, _, _, _, derr := s.tri.GetDefect(r.Context(), project, id); derr != nil {
		s.writeErr(w, asAPIErr(derr))
		return
	}
	q := r.URL.Query()
	snap, err := s.tri.SnapshotDefectIssue(r.Context(), project, id, s.cfg.BaseURL)
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	draft, rerr := triage.RenderIssueDraft(snap, splitSections(q.Get("sections")), q.Get("format"))
	if rerr != nil {
		s.writeErr(w, asAPIErr(rerr))
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": map[string]any{
		"title": draft.Title, "body": draft.Body, "sections": draft.Sections, "format": draft.Format,
		"available": triage.IssueSectionOrder, "defaults": triage.DefaultIssueSections,
	}})
}

func splitSections(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	var out []string
	for _, s := range strings.Split(raw, ",") {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// handleDefectIssueCreate files an issue on a configured tracker NOW and
// stores the link (an issue-type external link beside the tracker
// plane's mapping): title/body render server-side from the composer
// engine when not provided. No tracker serving the project → 409 with
// config guidance. A tracker outage is an honest 502 (this is an
// explicit human action, not the queue's create-on-transition lane).
func (s *Server) handleDefectIssueCreate(w http.ResponseWriter, r *http.Request) {
	project, id := r.PathValue("project"), r.PathValue("id")
	// Defect gate FIRST (the no-leak law): a foreign id 404s before any
	// body or tracker validation runs.
	if _, _, _, _, _, derr := s.tri.GetDefect(r.Context(), project, id); derr != nil {
		s.writeErr(w, asAPIErr(derr))
		return
	}
	var body struct {
		Tracker  string   `json:"tracker"`
		Title    string   `json:"title"`
		Body     string   `json:"body"`
		Sections []string `json:"sections"`
		Format   string   `json:"format"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	def := s.resolveCreateTracker(w, r, project, body.Tracker)
	if def == nil {
		return // response written
	}
	// Double-create guardrails (the queue's own dedupe, checked up front
	// because the sync lane bypasses the pending-job unique index).
	if link, lerr := s.trkStore.LinkByDefect(r.Context(), def.Name, id); lerr == nil && link != nil {
		s.writeJSON(w, http.StatusConflict, &ingest.APIError{Status: 409, Code: "issue-exists",
			Message:  "an issue is already linked for tracker " + def.Name,
			Guidance: "open it from the defect's issues list"})
		return
	} else if lerr != nil {
		s.writeErr(w, lerr)
		return
	}
	title, ibody := strings.TrimSpace(body.Title), body.Body
	if title == "" || ibody == "" {
		snap, serr := s.tri.SnapshotDefectIssue(r.Context(), project, id, s.cfg.BaseURL)
		if serr != nil {
			s.writeErr(w, asAPIErr(serr))
			return
		}
		draft, rerr := triage.RenderIssueDraft(snap, body.Sections, body.Format)
		if rerr != nil {
			s.writeErr(w, asAPIErr(rerr))
			return
		}
		if title == "" {
			title = draft.Title
		}
		if ibody == "" {
			ibody = draft.Body
		}
	}
	// The marker law (mandatory, trailing) is enforced inside
	// CreateIssueSync — no handler path can file a markerless body.
	key, url, cerr := s.trk.CreateIssueSync(r.Context(), def, project, id, title, ibody)
	if cerr != nil {
		switch {
		case errors.Is(cerr, tracker.ErrIssueExists):
			s.writeJSON(w, http.StatusConflict, &ingest.APIError{Status: 409, Code: "issue-exists",
				Message:  "an issue is already linked for tracker " + def.Name,
				Guidance: "open it from the defect's issues list"})
			return
		case errors.Is(cerr, tracker.ErrCreateQueued), errors.Is(cerr, tracker.ErrCreateInFlight):
			s.writeJSON(w, http.StatusConflict, &ingest.APIError{Status: 409, Code: "create-queued",
				Message:  "a create for this defect is already queued or in flight on " + def.Name,
				Guidance: "watch its job status under the tracker's jobs endpoint, or refresh the issues list"})
			return
		}
		var call *tracker.CallError
		if errors.As(cerr, &call) {
			s.writeJSON(w, http.StatusBadGateway, &ingest.APIError{Status: 502, Code: "tracker-call-failed",
				Message: call.Error()})
			return
		}
		s.writeErr(w, asAPIErr(cerr))
		return
	}
	// The issue EXISTS on the tracker from here on: nothing below may turn
	// into an error response (a retry would double-create) nor depend on
	// the request context (a hung-up client must not strand the row).
	pctx := context.WithoutCancel(r.Context())
	issue, aerr := s.extLinks.Add(pctx, s.org(r), actorOf(r), project,
		links.OwnerDefect, id, links.TypeIssue, url, title)
	if aerr != nil {
		s.log.Error("defect issue create: chip row failed after the issue was filed (tracker mapping stands)",
			"defect", id, "tracker", def.Name, "issue", key, "err", aerr.Error())
		issue = &links.Link{OwnerKind: links.OwnerDefect, OwnerID: id, URL: url, Tracker: def.Name,
			Ref: key, Title: title, AddedBy: actorOf(r), AddedAt: time.Now().UnixMilli()}
	}
	p := auth.PrincipalFromContext(r.Context())
	s.audit.Record(pctx, auth.AuditEntry{
		Actor: p.Actor(), Action: "defect.issue.create", Target: "defect:" + id,
		After: map[string]any{"tracker": def.Name, "issue": key, "url": url}, SourceIP: s.clientIP(r),
	})
	writeJSONRaw(w, http.StatusCreated, map[string]any{"data": map[string]any{
		"issue": linkToIssueView(issue), "tracker": def.Name, "key": key}})
}

// resolveCreateTracker picks the def to file on: named → that one
// (404 unknown, 409 not serving this project); unnamed → the only one,
// or a 400 asking to choose. Zero trackers serving the project → the
// 409 config guidance. Writes the response and returns nil on refusal.
func (s *Server) resolveCreateTracker(w http.ResponseWriter, r *http.Request, project, name string) *tracker.Def {
	defs, err := s.trkStore.EffectiveFor(r.Context(), s.org(r), project)
	if err != nil {
		s.writeErr(w, err)
		return nil
	}
	if len(defs) == 0 {
		s.writeJSON(w, http.StatusConflict, &ingest.APIError{Status: 409, Code: "no-tracker",
			Message:  "no tracker serves project " + project,
			Guidance: "configure one (PUT /api/v1/config/trackers or trackers.yaml — type github, repo owner/name, token via TESTORAMA_TRACKER_<NAME>_TOKEN) and make sure its projects allowlist covers this project"})
		return nil
	}
	if strings.TrimSpace(name) == "" {
		if len(defs) == 1 {
			return &defs[0]
		}
		names := make([]string, 0, len(defs))
		for i := range defs {
			names = append(names, defs[i].Name)
		}
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "tracker-required",
			Message: "several trackers serve this project; name one", Guidance: strings.Join(names, ", ")})
		return nil
	}
	for i := range defs {
		if defs[i].Name == name {
			return &defs[i]
		}
	}
	// ORG-SCOPED RESOLUTION (audit-4 residual, add-audit-followups — the
	// landed Effective(s.org(r)) pattern): the by-name disambiguation
	// walks the CALLER's org layer, so a foreign org's tracker name is
	// byte-identical to a nonexistent one (the no-leak 404 below — no
	// existence oracle across tenants; the file layer stays visible to
	// every org, exactly as the list lane shows it).
	if d, ok := s.trkStore.Def(r.Context(), s.org(r), name); ok {
		s.writeJSON(w, http.StatusConflict, &ingest.APIError{Status: 409, Code: "tracker-not-applicable",
			Message: fmt.Sprintf("tracker %q is disabled or does not serve project %s", d.Name, project)})
		return nil
	}
	s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "tracker-not-found",
		Message: "no such tracker: " + name})
	return nil
}
