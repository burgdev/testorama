// Typed external links API (openspec add-defect-typed-links): the
// GENERIC extlink surface for both v1 owners plus the org-wide type
// registry. The UI says Links; the noun here is extlinks.
//
//	GET    /projects/{p}/defects/{id}/extlinks        the merged list
//	POST   /projects/{p}/defects/{id}/extlinks        add {url, type?, title?}
//	DELETE /projects/{p}/defects/{id}/extlinks/{name} remove
//	PATCH  /projects/{p}/defects/{id}/extlinks/{name} {state: open|closed}
//
//	GET/POST/DELETE/PATCH /projects/{p}/testcases/{case}/extlinks…
//	    the case-owner twin (no tracker rows — the sync mapping is
//	    defect-only in v1)
//
//	GET /api/v1/config/link-types   the registry (icons, order, has_state)
//	PUT /api/v1/config/link-types   full replace (the config/links house
//	                               pattern; builtin issue protections,
//	                               409 on in-use drops)
//
// Scope enforcement lives in the auth middleware route table:
// defects:read/write for the defect plane; the case plane rides the
// case-collaboration bundles (testcases:read reads, comments:write
// writes — a case link is collaborative triage content, the editor+
// audience); config:read/write + the instance-plane gate for the
// registry.
//
// The merged defect list unions this store's manual rows with the
// tracker plane's auto-created mapping (tracker_issues), URL-deduped —
// tracker rows render as type issue with read-only state (v2: the
// close button queues a tracker close op).
package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/links"
)

func (s *Server) routesExtlinks(m *http.ServeMux) {
	m.HandleFunc("GET /api/v1/projects/{project}/defects/{id}/extlinks", s.handleDefectExtlinksList)
	m.HandleFunc("POST /api/v1/projects/{project}/defects/{id}/extlinks", s.handleDefectExtlinkAdd)
	m.HandleFunc("DELETE /api/v1/projects/{project}/defects/{id}/extlinks/{name}", s.handleExtlinkRemove(links.OwnerDefect))
	m.HandleFunc("PATCH /api/v1/projects/{project}/defects/{id}/extlinks/{name}", s.handleExtlinkSetState(links.OwnerDefect))

	m.HandleFunc("GET /api/v1/projects/{project}/testcases/{case}/extlinks", s.handleCaseExtlinksList)
	m.HandleFunc("POST /api/v1/projects/{project}/testcases/{case}/extlinks", s.handleCaseExtlinkAdd)
	m.HandleFunc("DELETE /api/v1/projects/{project}/testcases/{case}/extlinks/{name}", s.handleExtlinkRemove(links.OwnerTestCase))
	m.HandleFunc("PATCH /api/v1/projects/{project}/testcases/{case}/extlinks/{name}", s.handleExtlinkSetState(links.OwnerTestCase))

	m.HandleFunc("GET /api/v1/config/link-types", s.handleLinkTypesList)
	m.HandleFunc("PUT /api/v1/config/link-types", s.handleLinkTypesReplace)
}

// extLinkView is one row of the merged list (manual store rows and the
// tracker plane's read-only mappings in one shape).
type extLinkView struct {
	ID       string `json:"id"`
	TypeKey  string `json:"typeKey"`
	URL      string `json:"url"`
	Tracker  string `json:"tracker"` // github | gitlab | "" (issue-type parse)
	Ref      string `json:"ref"`     // github/gitlab: owner/repo#N; else ""
	Title    string `json:"title"`
	State    string `json:"state"` // "" | open | closed (or the tracker's raw state)
	StateAt  int64  `json:"stateAt"`
	StateBy  string `json:"stateBy,omitempty"`
	Source   string `json:"source"`   // manual | tracker
	ReadOnly bool   `json:"readOnly"` // tracker rows: the state is the plane's, not ours
	AddedBy  string `json:"addedBy,omitempty"`
	AddedAt  int64  `json:"addedAt"`
}

// typeView is one registry row in the list envelope (the UI groups and
// orders by this; unknown link type keys render as a trailing Other
// group client-side).
type typeView struct {
	Key      string `json:"key"`
	Label    string `json:"label"`
	Icon     string `json:"icon"`
	HasState bool   `json:"hasState"`
	Builtin  bool   `json:"builtin"`
	Position int    `json:"position"`
}

func linkToView(l *links.Link) extLinkView {
	return extLinkView{
		ID: l.ID, TypeKey: l.TypeKey, URL: l.URL, Tracker: l.Tracker, Ref: l.Ref,
		Title: l.Title, State: l.State, StateAt: l.StateAt, StateBy: l.StateBy,
		Source: "manual", AddedBy: l.AddedBy, AddedAt: l.AddedAt,
	}
}

func typesToView(ts []*links.LinkType) []typeView {
	out := make([]typeView, 0, len(ts))
	for _, t := range ts {
		out = append(out, typeView{
			Key: t.Key, Label: t.Label, Icon: t.Icon, HasState: t.HasState,
			Builtin: t.Builtin, Position: t.Position,
		})
	}
	return out
}

// extlinksPayload assembles the list envelope (links + registry).
func (s *Server) extlinksPayload(w http.ResponseWriter, r *http.Request, rows []extLinkView) {
	types, err := s.extLinks.Registry(r.Context())
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": map[string]any{
		"links": rows, "types": typesToView(types),
	}})
}

// --- the defect plane ---------------------------------------------------------------

// handleDefectExtlinksList lists a defect's typed links: manual rows
// (all types) unioned with the tracker plane's auto-created mapping
// (rendered as type issue, read-only state), URL-deduped, newest first.
func (s *Server) handleDefectExtlinksList(w http.ResponseWriter, r *http.Request) {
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
	out := make([]extLinkView, 0, len(manual)+len(auto))
	seen := make(map[string]bool, len(manual))
	for _, l := range manual {
		seen[trimSlash(l.URL)] = true
		out = append(out, linkToView(l))
	}
	for _, a := range auto {
		if seen[trimSlash(a.IssueURL)] {
			continue // already shown as its manual/sync row
		}
		out = append(out, extLinkView{
			ID: a.ID, TypeKey: links.TypeIssue, URL: a.IssueURL, Tracker: a.Tracker,
			Ref: a.IssueKey, State: a.State, AddedAt: a.CreatedAt,
			Source: "tracker", ReadOnly: true,
		})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].AddedAt > out[j].AddedAt })
	s.extlinksPayload(w, r, out)
}

// handleDefectExtlinkAdd stores one manual link. The defect gate runs
// BEFORE body validation — a foreign or missing defect id answers the
// same no-leak 404 whatever the body carries (the foreign-id matrix
// law).
func (s *Server) handleDefectExtlinkAdd(w http.ResponseWriter, r *http.Request) {
	project, id := r.PathValue("project"), r.PathValue("id")
	if _, _, _, _, _, derr := s.tri.GetDefect(r.Context(), project, id); derr != nil {
		s.writeErr(w, asAPIErr(derr))
		return
	}
	body, ok := s.decodeExtlinkBody(w, r)
	if !ok {
		return
	}
	l, err := s.extLinks.Add(r.Context(), s.org(r), actorOf(r), project,
		links.OwnerDefect, id, body.Type, body.URL, body.Title)
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: auth.PrincipalFromContext(r.Context()).Actor(), Action: "extlink.add",
		Target:   "defect:" + id,
		After:    map[string]any{"url": l.URL, "type": l.TypeKey, "ref": l.Ref},
		SourceIP: s.clientIP(r),
	})
	writeJSONRaw(w, http.StatusCreated, map[string]any{"data": map[string]any{"link": linkToView(l)}})
}

// extlinkBody is the add body (type absent → the unknown=>other rule
// resolves "": every link lands somewhere).
type extlinkBody struct {
	URL   string `json:"url"`
	Type  string `json:"type"`
	Title string `json:"title"`
}

func (s *Server) decodeExtlinkBody(w http.ResponseWriter, r *http.Request) (extlinkBody, bool) {
	var body extlinkBody
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return body, false
	}
	return body, true
}

// handleExtlinkRemove drops one manual link (owner-kind shared: the
// defect/case gates ran on the owner surface before this mounted —
// REMOVE re-gates inside so the path can never skip it).
func (s *Server) handleExtlinkRemove(ownerKind string) http.HandlerFunc {
	ownerWord := "defect"
	if ownerKind == links.OwnerTestCase {
		ownerWord = "case"
	}
	return func(w http.ResponseWriter, r *http.Request) {
		name := r.PathValue("name")
		if !s.gateExtlinkOwner(w, r, ownerKind) {
			return
		}
		ownerID := r.PathValue("id")
		if ownerKind == links.OwnerTestCase {
			ownerID = r.PathValue("case")
		}
		if err := s.extLinks.Remove(r.Context(), ownerKind, ownerID, name); err != nil {
			s.writeErr(w, asAPIErr(err))
			return
		}
		s.audit.Record(r.Context(), auth.AuditEntry{
			Actor: auth.PrincipalFromContext(r.Context()).Actor(), Action: "extlink.remove",
			Target:   ownerWord + ":" + ownerID,
			After:    map[string]any{"link": name},
			SourceIP: s.clientIP(r),
		})
		w.WriteHeader(http.StatusNoContent)
	}
}

// handleExtlinkSetState flips a manual row's open/closed lifecycle
// (gated by the type's has_state — the owner's closed-button ask).
func (s *Server) handleExtlinkSetState(ownerKind string) http.HandlerFunc {
	ownerWord := "defect"
	if ownerKind == links.OwnerTestCase {
		ownerWord = "case"
	}
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.gateExtlinkOwner(w, r, ownerKind) {
			return
		}
		ownerID := r.PathValue("id")
		if ownerKind == links.OwnerTestCase {
			ownerID = r.PathValue("case")
		}
		name := r.PathValue("name")
		var body struct {
			State string `json:"state"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
			s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
			return
		}
		l, err := s.extLinks.SetState(r.Context(), actorOf(r), ownerKind, ownerID, name, strings.TrimSpace(body.State))
		if err != nil {
			s.writeErr(w, asAPIErr(err))
			return
		}
		s.audit.Record(r.Context(), auth.AuditEntry{
			Actor: auth.PrincipalFromContext(r.Context()).Actor(), Action: "extlink.state",
			Target:   ownerWord + ":" + ownerID,
			After:    map[string]any{"link": name, "state": l.State},
			SourceIP: s.clientIP(r),
		})
		writeJSONRaw(w, http.StatusOK, map[string]any{"data": map[string]any{"link": linkToView(l)}})
	}
}

// gateExtlinkOwner runs the owning surface's visibility gate (the
// no-leak 404 both owner planes share). Returns false with the
// response written.
func (s *Server) gateExtlinkOwner(w http.ResponseWriter, r *http.Request, ownerKind string) bool {
	if ownerKind == links.OwnerTestCase {
		if aerr := s.q.EnsureCaseVisible(r.Context(), s.org(r), r.PathValue("project"), r.PathValue("case")); aerr != nil {
			s.writeErr(w, aerr)
			return false
		}
		return true
	}
	if _, _, _, _, _, derr := s.tri.GetDefect(r.Context(), r.PathValue("project"), r.PathValue("id")); derr != nil {
		s.writeErr(w, asAPIErr(derr))
		return false
	}
	return true
}

// --- the testcase plane -------------------------------------------------------------

// handleCaseExtlinksList lists a case's typed links (manual rows only —
// the tracker sync mapping is defect-owned in v1).
func (s *Server) handleCaseExtlinksList(w http.ResponseWriter, r *http.Request) {
	if aerr := s.q.EnsureCaseVisible(r.Context(), s.org(r), r.PathValue("project"), r.PathValue("case")); aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	manual, err := s.extLinks.List(r.Context(), links.OwnerTestCase, r.PathValue("case"))
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	out := make([]extLinkView, 0, len(manual))
	for _, l := range manual {
		out = append(out, linkToView(l))
	}
	s.extlinksPayload(w, r, out)
}

// handleCaseExtlinkAdd stores one manual case link (the defect gate's
// twin: the case visibility gate runs BEFORE body validation).
func (s *Server) handleCaseExtlinkAdd(w http.ResponseWriter, r *http.Request) {
	project, caseID := r.PathValue("project"), r.PathValue("case")
	if aerr := s.q.EnsureCaseVisible(r.Context(), s.org(r), project, caseID); aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	body, ok := s.decodeExtlinkBody(w, r)
	if !ok {
		return
	}
	l, err := s.extLinks.Add(r.Context(), s.org(r), actorOf(r), project,
		links.OwnerTestCase, caseID, body.Type, body.URL, body.Title)
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: auth.PrincipalFromContext(r.Context()).Actor(), Action: "extlink.add",
		Target:   "case:" + caseID,
		After:    map[string]any{"url": l.URL, "type": l.TypeKey, "ref": l.Ref},
		SourceIP: s.clientIP(r),
	})
	writeJSONRaw(w, http.StatusCreated, map[string]any{"data": map[string]any{"link": linkToView(l)}})
}

// --- the type registry (config plane) -----------------------------------------------

func (s *Server) handleLinkTypesList(w http.ResponseWriter, r *http.Request) {
	// INSTANCE-PLANE LAW (the config family's): the link-type registry
	// shapes every org's links surfaces.
	if !s.instancePlaneGate(w, r, "link types") {
		return
	}
	types, err := s.extLinks.Registry(r.Context())
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": map[string]any{"types": typesToView(types)}})
}

// handleLinkTypesReplace swaps the registry (full replace,
// all-or-nothing — the config/links house pattern). The builtin issue
// type refuses removal and keeps its state lifecycle; a type links
// still reference refuses the drop with its count (409).
func (s *Server) handleLinkTypesReplace(w http.ResponseWriter, r *http.Request) {
	if !s.instancePlaneGate(w, r, "link types") {
		return
	}
	var body struct {
		Types []struct {
			Key      string `json:"key"`
			Label    string `json:"label"`
			Icon     string `json:"icon"`
			HasState *bool  `json:"hasState"`
		} `json:"types"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	if body.Types == nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-types-body",
			Message: "body needs a \"types\" list: [{key, label, icon?, hasState?}]"})
		return
	}
	entries := make([]links.LinkType, 0, len(body.Types))
	for i, t := range body.Types {
		if strings.TrimSpace(t.Key) == "" {
			s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-type",
				Message: fmt.Sprintf("types[%d]: key is required", i)})
			return
		}
		// hasState: absent means "keep the current" for the builtin issue
		// (its lifecycle is locked server-side); an EXPLICIT false on the
		// builtin refuses below in the service. For every other type
		// absent reads false.
		hasState := t.HasState != nil && *t.HasState
		if t.Key == links.TypeIssue && t.HasState == nil {
			hasState = true
		}
		entries = append(entries, links.LinkType{
			Key: t.Key, Label: t.Label, Icon: t.Icon, HasState: hasState,
		})
	}
	types, err := s.extLinks.ReplaceRegistry(r.Context(), actorOf(r), entries)
	if err != nil {
		var inUse *links.ErrTypeInUse
		if errors.As(err, &inUse) {
			parts := make([]string, 0, len(inUse.Dropped))
			for k, n := range inUse.Dropped {
				parts = append(parts, fmt.Sprintf("%s (%d link%s)", k, n, plural(n)))
			}
			s.writeJSON(w, http.StatusConflict, &ingest.APIError{Status: 409, Code: "link-type-in-use",
				Message:  "cannot drop link types still in use: " + strings.Join(parts, ", "),
				Guidance: "remove their links first, or keep the types in the registry"})
			return
		}
		s.writeErr(w, asAPIErr(err))
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: auth.PrincipalFromContext(r.Context()).Actor(), Action: "linktypes.set",
		Target:   "config/link-types",
		After:    map[string]any{"count": len(types)},
		SourceIP: s.clientIP(r),
	})
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": map[string]any{"types": typesToView(types)}})
}

func plural(n int64) string {
	if n == 1 {
		return ""
	}
	return "s"
}
