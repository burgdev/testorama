// Tracker API (openspec add-tracker-integrations). Three planes:
//
//	config (admin):   GET/PUT/DELETE /api/v1/config/trackers - the layered
//	                  definition surface (trackers.yaml locked layer wins,
//	                  409 on PUT/DELETE of locked names, secrets refused);
//	                  POST …/preview renders candidate templates.
//	project (triager): GET /projects/{p}/trackers, GET/POST
//	                  /projects/{p}/defects/{id}/issues (link-back +
//	                  manual create → async queue, 202), GET
//	                  /projects/{p}/trackers/{name}/jobs (visible status).
//	webhook (public): POST /trackers/{name}/webhook - no API key (the
//	                  tracker cannot carry one); the HMAC signature IS the
//	                  auth, replay-deduped.
//
// Scope enforcement lives in the auth middleware route table
// (internal/auth/routes.go): tracker:read | tracker:write for the project
// plane, config:read/write for the config plane.
package server

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/template"
	"github.com/burgdev/testorama/internal/tracker"
)

// webhookBodyCap bounds one inbound webhook (issue bodies are small; a
// runaway tracker must not balloon the request lane).
const webhookBodyCap = 2 << 20

func (s *Server) routesTracker(m *http.ServeMux) {
	m.HandleFunc("GET /api/v1/config/trackers", s.handleTrackersList)
	m.HandleFunc("PUT /api/v1/config/trackers", s.handleTrackersReplace)
	m.HandleFunc("DELETE /api/v1/config/trackers/{name}", s.handleTrackerDelete)
	m.HandleFunc("POST /api/v1/config/trackers/preview", s.handleTrackerPreview)

	m.HandleFunc("GET /api/v1/projects/{project}/trackers", s.handleProjectTrackers)
	m.HandleFunc("GET /api/v1/projects/{project}/defects/{id}/issues", s.handleDefectIssues)
	m.HandleFunc("POST /api/v1/projects/{project}/defects/{id}/issues", s.handleDefectIssueCreate)
	m.HandleFunc("GET /api/v1/projects/{project}/trackers/{name}/jobs", s.handleTrackerJobs)

	m.HandleFunc("POST /api/v1/trackers/{name}/webhook", s.handleTrackerWebhook)
}

// --- config plane -------------------------------------------------------------

func (s *Server) handleTrackersList(w http.ResponseWriter, r *http.Request) {
	defs, err := s.trkStore.Effective(r.Context(), s.org(r))
	if err != nil {
		s.writeErr(w, err)
		return
	}
	out := make([]tracker.View, 0, len(defs))
	for i := range defs {
		out = append(out, defs[i].View())
	}
	payload := map[string]any{
		"trackers":   out,
		"namespaces": tracker.Namespaces,
		"filters":    template.Filters,
	}
	if ferr := s.trkStore.FileErr(); ferr != nil {
		payload["file_error"] = ferr.Error()
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": payload})
}

// handleTrackersReplace swaps the API-managed layer (full replace,
// all-or-nothing - mirrors config/links). Locked names refuse (409),
// secret fields refuse (400): the deployment owns tokens.
func (s *Server) handleTrackersReplace(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Trackers []map[string]any `json:"trackers"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	if body.Trackers == nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-trackers-body",
			Message: "body needs a \"trackers\" list: [{name, type, …}]"})
		return
	}
	locked := map[string]bool{}
	for _, d := range s.trkStore.FileDefs() {
		locked[d.Name] = true
	}
	seen := map[string]bool{}
	defs := make([]tracker.Def, 0, len(body.Trackers))
	for i, m := range body.Trackers {
		d, err := tracker.ParseBodyDef(m)
		if err != nil {
			if apiErr, ok := err.(*ingest.APIError); ok {
				apiErr.Message = fmt.Sprintf("trackers[%d]: %s", i, apiErr.Message)
				s.writeJSON(w, apiErr.Status, apiErr)
				return
			}
			s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-tracker",
				Message: fmt.Sprintf("trackers[%d]: %v", i, err)})
			return
		}
		if locked[d.Name] {
			s.writeJSON(w, http.StatusConflict, &ingest.APIError{Status: 409, Code: "tracker-locked",
				Message:  fmt.Sprintf("trackers[%d]: %q is owned by trackers.yaml (the deployment)", i, d.Name),
				Guidance: "rename the API tracker or move the definition out of trackers.yaml"})
			return
		}
		if seen[d.Name] {
			s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-tracker",
				Message: fmt.Sprintf("trackers[%d]: duplicate name %q", i, d.Name)})
			return
		}
		seen[d.Name] = true
		defs = append(defs, d)
	}
	p := auth.PrincipalFromContext(r.Context())
	if err := s.trkStore.ReplaceAPI(r.Context(), s.org(r), defs, p.Actor()); err != nil {
		s.writeErr(w, err)
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "trackers.set", Target: "config/trackers",
		After: map[string]any{"count": len(defs)}, SourceIP: s.clientIP(r),
	})
	s.writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"trackers": mustTrackerViews(s, r)}})
}

func (s *Server) handleTrackerDelete(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	for _, d := range s.trkStore.FileDefs() {
		if d.Name == name {
			s.writeJSON(w, http.StatusConflict, &ingest.APIError{Status: 409, Code: "tracker-locked",
				Message:  fmt.Sprintf("%q is owned by trackers.yaml (the deployment)", name),
				Guidance: "remove it from trackers.yaml"})
			return
		}
	}
	deleted, err := s.trkStore.DeleteAPI(r.Context(), s.org(r), name)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	if !deleted {
		s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "tracker-not-found",
			Message: "no such tracker: " + name})
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "trackers.delete", Target: "config/trackers:" + name,
		SourceIP: s.clientIP(r),
	})
	s.writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"trackers": mustTrackerViews(s, r)}})
}

// handleTrackerPreview renders a definition's title/body against one defect
// (its latest occurrence's test run fills {testrun.*}); unresolved
// placeholders are reported, not failed - mirrors config/links preview.
func (s *Server) handleTrackerPreview(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name     string         `json:"name"`
		Def      map[string]any `json:"def"`
		DefectID string         `json:"defect_id"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	var def *tracker.Def
	if body.Def != nil {
		d, err := tracker.ParseBodyDef(body.Def)
		if err != nil {
			s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-tracker", Message: err.Error()})
			return
		}
		def = &d
	} else if body.Name != "" {
		d, ok := s.trkStore.Def(r.Context(), body.Name)
		if !ok {
			s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "tracker-not-found",
				Message: "no such tracker: " + body.Name})
			return
		}
		def = d
	} else {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-preview-body",
			Message: "pass either \"name\" (an existing tracker) or \"def\" (candidate fields)"})
		return
	}
	if body.DefectID == "" {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-preview-body",
			Message: "'defect_id' is required"})
		return
	}
	d, err := s.trkStore.LoadDefect(r.Context(), body.DefectID)
	if err != nil {
		// Absent and foreign answer the SAME no-leak 404 (an
		// existence oracle would defeat the project check below; the
		// raw ErrNoRows previously leaked as a 500).
		if errors.Is(err, sql.ErrNoRows) {
			s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "defect-not-found",
				Message: "no such defect: " + body.DefectID})
			return
		}
		s.writeErr(w, asAPIErr(err))
		return
	}
	// Project-data isolation (run-4 LOW fix + fix-round: KindKey
	// principals have nil ProjectScopes, so GrantsIn alone falls back to
	// the flat set with NO project check - a key restricted to one
	// project holding BOTH defects:read and config:read could still
	// preview a foreign project's defect): the principal must be allowed
	// the DEFECT's project AND hold defects:read there. Admins and
	// admin-issued global keys pass via their scopes/project reach; the
	// refusal is the same no-leak 404 as the project plane's defect
	// detail (existence is not leakable data).
	p := auth.PrincipalFromContext(r.Context())
	if p == nil || !p.AllowedProject(d.ProjectID) ||
		!p.GrantsIn(d.ProjectID, auth.Scope{Resource: "defects", Action: "read"}) {
		s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "defect-not-found",
			Message: "no such defect: " + body.DefectID})
		return
	}
	run, err := s.trkStore.LatestTestRun(r.Context(), d.ID, s.cfg.BaseURL)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	title, issueBody, missing, rerr := tracker.RenderIssue(def, d, run, s.vars.Effective(r.Context()), s.cfg.BaseURL)
	if rerr != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-template", Message: rerr.Error()})
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": map[string]any{
		"defect_id": d.ID, "title": title, "body": issueBody, "missing": missingOrEmpty(missing),
	}})
}

// --- project plane ---------------------------------------------------------------

func (s *Server) handleProjectTrackers(w http.ResponseWriter, r *http.Request) {
	defs, err := s.trkStore.EffectiveFor(r.Context(), s.org(r), r.PathValue("project"))
	if err != nil {
		s.writeErr(w, err)
		return
	}
	out := make([]tracker.View, 0, len(defs))
	for i := range defs {
		out = append(out, defs[i].View())
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": map[string]any{"trackers": out}})
}

// handleDefectIssues is the link-back: every tracker issue mapped to the
// defect, with its URL.
func (s *Server) handleDefectIssues(w http.ResponseWriter, r *http.Request) {
	project, id := r.PathValue("project"), r.PathValue("id")
	if _, _, _, _, _, derr := s.tri.GetDefect(r.Context(), project, id); derr != nil {
		s.writeErr(w, asAPIErr(derr))
		return
	}
	links, err := s.trkStore.LinksForDefect(r.Context(), project, id)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	if links == nil {
		links = []*tracker.IssueLink{}
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": map[string]any{"issues": links}})
}

// handleDefectIssueCreate enqueues issue creation for one defect (202: the
// queue owns the call - a tracker outage is job status, never a failed
// triage action). The tailer also reaches this lane automatically on the
// create-on transition; the manual call is the triager's override.
func (s *Server) handleDefectIssueCreate(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Tracker string `json:"tracker"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	project, id := r.PathValue("project"), r.PathValue("id")
	if strings.TrimSpace(body.Tracker) == "" {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-body",
			Message: "'tracker' names the tracker definition to file on"})
		return
	}
	def, ok := s.trkStore.Def(r.Context(), body.Tracker)
	if !ok {
		s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "tracker-not-found",
			Message: "no such tracker: " + body.Tracker})
		return
	}
	if !def.Enabled || !def.AppliesTo(project) {
		s.writeJSON(w, http.StatusConflict, &ingest.APIError{Status: 409, Code: "tracker-not-applicable",
			Message: fmt.Sprintf("tracker %q is disabled or does not serve project %s", def.Name, project)})
		return
	}
	if _, _, _, _, _, derr := s.tri.GetDefect(r.Context(), project, id); derr != nil {
		s.writeErr(w, asAPIErr(derr))
		return
	}
	jobID, err := s.trk.EnqueueCreate(r.Context(), project, def.Name, id)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "tracker.issue.create", Target: "defect:" + id,
		After: map[string]any{"tracker": def.Name, "job": jobID}, SourceIP: s.clientIP(r),
	})
	writeJSONRaw(w, http.StatusAccepted, map[string]any{"data": map[string]any{
		"job": jobID, "tracker": def.Name, "defect": id, "status": "pending"}})
}

func (s *Server) handleTrackerJobs(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := pageOpts(q.Get("limit"), q.Get("offset"))
	jobs, err := s.trk.Jobs(r.Context(), r.PathValue("project"), r.PathValue("name"),
		q.Get("state"), limit)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	if jobs == nil {
		jobs = []*tracker.Job{}
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": map[string]any{"jobs": jobs}})
}

// --- webhook plane -----------------------------------------------------------------

func (s *Server) handleTrackerWebhook(w http.ResponseWriter, r *http.Request) {
	// Flood guard BEFORE the body read: this mount is public (the HMAC is
	// the auth) and does real work per hit - a flooder must not get a
	// 2 MiB read + parse + HMAC for free. Per-IP token bucket on the
	// plane (default 60/min); 429 carries Retry-After so the tracker's
	// own backoff lands inside the refill window.
	if !s.trk.AllowWebhook(s.clientIP(r)) {
		w.Header().Set("Retry-After", "60")
		writeBounded(w, http.StatusTooManyRequests, &ingest.APIError{
			Status: 429, Code: "rate-limited",
			Message: "per-IP webhook rate limit exceeded; retry after the backoff window"})
		return
	}
	body, ok := readBodyBounded(w, r, webhookBodyCap)
	if !ok {
		return // response written
	}
	applied, duplicate, herr := s.trk.HandleWebhook(r.Context(), r.PathValue("name"),
		r.Header.Get(tracker.SignatureHeader), r.Header.Get("X-GitHub-Delivery"), body)
	if herr != nil {
		s.writeErr(w, asAPIErr(herr))
		return
	}
	if duplicate {
		writeJSONRaw(w, http.StatusOK, map[string]any{"data": map[string]any{
			"applied": false, "duplicate": true}})
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": map[string]any{
		"applied": applied, "duplicate": false}})
}

// readBodyBounded reads one request body with a cap (413 on overflow).
func readBodyBounded(w http.ResponseWriter, r *http.Request, cap int64) ([]byte, bool) {
	raw, err := io.ReadAll(io.LimitReader(r.Body, cap+1))
	if err != nil {
		writeBounded(w, 400, &ingest.APIError{Status: 400, Code: "bad-body", Message: err.Error()})
		return nil, false
	}
	if int64(len(raw)) > cap {
		writeBounded(w, http.StatusRequestEntityTooLarge, &ingest.APIError{
			Status: 413, Code: "body-too-large",
			Message: fmt.Sprintf("webhook body exceeds %d bytes", cap)})
		return nil, false
	}
	return raw, true
}

// writeBounded is writeJSON on a bare handler (no *Server receiver needed).
func writeBounded(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func mustTrackerViews(s *Server, r *http.Request) []tracker.View {
	defs, err := s.trkStore.Effective(r.Context(), s.org(r))
	if err != nil {
		s.log.Error("trackers list", "err", err.Error())
		return []tracker.View{}
	}
	out := make([]tracker.View, 0, len(defs))
	for i := range defs {
		out = append(out, defs[i].View())
	}
	return out
}
