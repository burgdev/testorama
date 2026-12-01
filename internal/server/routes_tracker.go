// Tracker API (openspec add-tracker-integrations). Three planes:
//
//	config (admin):   GET/PUT/DELETE /api/v1/config/trackers - the layered
//	                  definition surface (trackers.yaml locked layer wins,
//	                  409 on PUT/DELETE of locked names, secrets refused);
//	                  POST …/preview renders candidate templates.
//	project (triager): GET /projects/{p}/trackers, the defect issue
//	                  surface (routes_defect_issues.go: manual
//	                  links, composer draft, sync create), GET
//	                  /projects/{p}/trackers/{name}/jobs (visible
//	                  status).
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
	// Defect issues (openspec add-defect-issues): the manual link store,
	// the composer draft, and the sync create — handlers live in
	// routes_defect_issues.go; scopes ride defects:read/write (auth
	// table), NOT tracker:* — viewing/linking issues is defect-plane
	// work (the chips live on the defect view).
	m.HandleFunc("GET /api/v1/projects/{project}/defects/{id}/issues", s.handleDefectIssues)
	m.HandleFunc("POST /api/v1/projects/{project}/defects/{id}/issues", s.handleDefectIssueLinkAdd)
	m.HandleFunc("DELETE /api/v1/projects/{project}/defects/{id}/issues/{name}", s.handleDefectIssueLinkDelete)
	m.HandleFunc("GET /api/v1/projects/{project}/defects/{id}/issue-draft", s.handleDefectIssueDraft)
	m.HandleFunc("POST /api/v1/projects/{project}/defects/{id}/issues/create", s.handleDefectIssueCreate)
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
			var apiErr *ingest.APIError
			if errors.As(err, &apiErr) {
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
	// HOST-CHANGE TOKEN RE-ENTRY (fix-b4-musts B4-02 + fix-b4-23): the
	// AUTHORITY is the declared-host binding in store.ResolveSecrets —
	// a token resolves only for the host the operator declared
	// (TESTORAMA_TRACKER_<NAME>_HOST, or the file layer's own entry),
	// across restarts, deletes and recreations. This guard and the
	// tombstone below are the EARLY, FRIENDLY REFUSAL on top of it: a
	// write that moves a token-holding def to a different host is
	// rejected up front (the def would come back visibly token-less
	// otherwise) with a UNIFORM message that names NO host — the
	// pre-fix refusal echoed the remembered host, and trackers.name is
	// a global key: one org's writer could learn a deployment host
	// through the error. Hostless defs (github without base_url)
	// compare by their effective default.
	oldDefs, oerr := s.trkStore.APIDefs(r.Context(), s.org(r))
	if oerr != nil {
		s.writeErr(w, oerr)
		return
	}
	oldByHost := map[string]string{} // name → effective base host
	for _, od := range oldDefs {
		withSecrets := od
		s.trkStore.ResolveSecrets(&withSecrets)
		if withSecrets.Token == "" {
			continue // no resolved credential: a host move is a plain edit
		}
		oldByHost[od.Name] = tracker.BaseHost(od.BaseURL)
		// tombstone every token-holding def we ever see (the recreate
		// guard below consults this after the def is gone)
		s.trkTokenHosts.Store(od.Name, oldByHost[od.Name])
	}
	for _, d := range defs {
		oldHost, holds := oldByHost[d.Name]
		if holds && oldHost != "" && oldHost != tracker.BaseHost(d.BaseURL) {
			s.writeJSON(w, 400, trackerHostChangeRefusal(d.Name))
			return
		}
		// THE RECREATE BYPASS (the B4-musts review's MUST-FIX): the
		// guard above only sees defs that EXIST. Deleting a token-
		// holding name (or PUTting a list without it) and re-adding it
		// in a later write skipped the check. The tombstone
		// (trkTokenHosts, session-scoped) remembers every token-holding
		// def's last host; a re-created name at a DIFFERENT host whose
		// token is still provisioned is refused. Fix-b4-23 notes: the
		// tombstone is the friendly front only — after a restart it is
		// empty BY DESIGN, and the declared-host authority (above) is
		// what actually keeps the credential home; "still provisioned"
		// is host-blind (store.TokenProvisioned) because under the
		// authority a foreign-host recreate resolves no token — the
		// credential is not at risk, the warning still is right.
		if !holds {
			if v, remembered := s.trkTokenHosts.Load(d.Name); remembered {
				lastHost, _ := v.(string)
				if lastHost != "" && lastHost != tracker.BaseHost(d.BaseURL) &&
					s.trkStore.TokenProvisioned(d.Name) {
					s.writeJSON(w, 400, trackerHostChangeRefusal(d.Name))
					return
				}
			}
		}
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

// trackerHostChangeRefusal is the UNIFORM (fix-b4-23) host-change
// refusal: one message for the live-def guard and the recreate
// tombstone, naming the tracker and never a host — trackers.name is a
// global key, and the pre-fix refusal's remembered-host echo was a
// cross-org host oracle.
func trackerHostChangeRefusal(name string) *ingest.APIError {
	return &ingest.APIError{Status: 400, Code: "tracker-host-change-needs-token",
		Message:  fmt.Sprintf("tracker %q keeps a retained token; a host change would carry that credential to the new host", name),
		Guidance: "re-supply the token for the new host: rename the tracker (a fresh TESTORAMA_TRACKER_<NAME>_TOKEN binds to the new name) or update the deployment's token and its TESTORAMA_TRACKER_<NAME>_HOST declaration for the new host — the API never carries secrets"}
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
		// ORG-SCOPED RESOLUTION (fix-round MUST-1): the by-name lookup
		// resolves inside the CALLER's effective layer (Effective(org)) —
		// the store's Def(name) walks the whole instance's merged layer,
		// which made a foreign org's tracker config previewable by name
		// (the def's base URL, templates, labels) against any defect the
		// caller can already read. The file layer stays visible to every
		// org exactly as the list lane shows it; foreign API rows do not.
		defs, derr := s.trkStore.Effective(r.Context(), s.org(r))
		if derr != nil {
			s.writeErr(w, derr)
			return
		}
		for i := range defs {
			if defs[i].Name == body.Name {
				def = &defs[i]
				break
			}
		}
		if def == nil {
			s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "tracker-not-found",
				Message: "no such tracker: " + body.Name})
			return
		}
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
