// Milestones + typed-dimension registry API routes (openspec
// add-analytics-foundations §1/§4): the HTTP surface over the §1/§2
// service methods (internal/query/milestones.go + analytics.go) —
// entity CRUD with rename/merge alias memory, manual run assignment
// (always wins; ” clears + re-derives), the audited Re-derive job with
// its dry-run preview, the per-milestone case census, and the
// property_keys registry (list, the inference scan, the confirmed-type
// override, the label-side type override). Handlers are thin adapters;
// scope enforcement lives in the auth middleware route table, reads on
// the content plane (testruns:read / properties:read /
// project-settings:read — read:* unlocks them for viewers), writes on
// the project-settings plane (the maintainer bundle — milestones are
// project-management entities, and the combobox's create+assign flow
// needs one coherent write scope). The wire contract mirrors
// web/src/components/milestones/api.ts byte-for-byte.
package server

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/ingest"
)

func (s *Server) routesMilestones(m *http.ServeMux) {
	p := "/api/v1/projects/{project}"

	// The literal re-derive shapes register BEFORE the {id} family (the
	// requirements-sources precedent: ResolveRoute matches specs in
	// order, and "re-derive" must not satisfy {id}).
	m.HandleFunc("GET "+p+"/milestones", s.handleMilestonesList)
	m.HandleFunc("POST "+p+"/milestones", s.handleMilestoneCreate)
	m.HandleFunc("POST "+p+"/milestones/re-derive/preview", s.handleMilestonesReDerivePreview)
	m.HandleFunc("POST "+p+"/milestones/re-derive", s.handleMilestonesReDeriveApply)
	m.HandleFunc("GET "+p+"/milestones/{id}", s.handleMilestoneGet)
	m.HandleFunc("PATCH "+p+"/milestones/{id}", s.handleMilestoneUpdate)
	m.HandleFunc("DELETE "+p+"/milestones/{id}", s.handleMilestoneDelete)
	m.HandleFunc("POST "+p+"/milestones/{id}/merge", s.handleMilestonesMerge)
	m.HandleFunc("GET "+p+"/milestones/{id}/cases", s.handleMilestoneCases)
	m.HandleFunc("POST "+p+"/testruns/{testRun}/milestone", s.handleTestRunMilestoneAssign)
	m.HandleFunc("GET "+p+"/property-keys", s.handlePropertyKeysList)
	m.HandleFunc("POST "+p+"/property-keys/scan", s.handlePropertyKeysScan)
	m.HandleFunc("PUT "+p+"/property-keys/{key}/type", s.handlePropertyKeyType)
	m.HandleFunc("PUT "+p+"/settings/label-kinds/{kind}/type", s.handleLabelKindType)
}

// --- entity CRUD ---------------------------------------------------------------

func (s *Server) handleMilestonesList(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	items, aerr := s.q.ListMilestones(r.Context(), s.org(r), r.PathValue("project"),
		q.Get("status"), q.Get("kind"), q.Get("includeArchived") == "1")
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": items})
}

func (s *Server) handleMilestoneCreate(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name        string `json:"name"`
		Kind        string `json:"kind"`
		StartsAt    int64  `json:"startsAt"`
		EndsAt      int64  `json:"endsAt"`
		Description string `json:"description"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeErr(w, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	project := r.PathValue("project")
	it, aerr := s.q.CreateMilestone(r.Context(), s.org(r), project, settingsActor(r),
		body.Name, body.Kind, body.StartsAt, body.EndsAt, body.Description)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: settingsActor(r), Action: "milestone.create",
		Target: "milestone:" + project + "/" + it.ID,
		After:  map[string]any{"name": it.Name, "kind": it.Kind, "status": it.Status}, SourceIP: s.clientIP(r),
	})
	writeJSONRaw(w, http.StatusCreated, map[string]any{"data": it})
}

func (s *Server) handleMilestoneGet(w http.ResponseWriter, r *http.Request) {
	it, aliases, aerr := s.q.GetMilestone(r.Context(), s.org(r), r.PathValue("project"), r.PathValue("id"))
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": it, "aliases": aliases})
}

func (s *Server) handleMilestoneUpdate(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name        *string `json:"name"`
		Status      *string `json:"status"`
		Kind        *string `json:"kind"`
		Description *string `json:"description"`
		StartsAt    *int64  `json:"startsAt"`
		EndsAt      *int64  `json:"endsAt"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeErr(w, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	project, id := r.PathValue("project"), r.PathValue("id")
	it, aerr := s.q.UpdateMilestone(r.Context(), s.org(r), project, id, settingsActor(r),
		body.Name, body.Status, body.Kind, body.Description, body.StartsAt, body.EndsAt)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: settingsActor(r), Action: "milestone.update",
		Target: "milestone:" + project + "/" + id,
		After:  map[string]any{"name": it.Name, "status": it.Status, "kind": it.Kind}, SourceIP: s.clientIP(r),
	})
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": it})
}

func (s *Server) handleMilestoneDelete(w http.ResponseWriter, r *http.Request) {
	project, id := r.PathValue("project"), r.PathValue("id")
	if aerr := s.q.DeleteMilestone(r.Context(), s.org(r), project, id, settingsActor(r)); aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: settingsActor(r), Action: "milestone.delete",
		Target: "milestone:" + project + "/" + id, SourceIP: s.clientIP(r),
	})
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleMilestonesMerge(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Into string `json:"into"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeErr(w, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	project, id := r.PathValue("project"), r.PathValue("id")
	it, aerr := s.q.MergeMilestones(r.Context(), s.org(r), project, id, body.Into, settingsActor(r))
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: settingsActor(r), Action: "milestone.merge",
		Target: "milestone:" + project + "/" + id,
		After:  map[string]any{"into": body.Into, "keptName": it.Name}, SourceIP: s.clientIP(r),
	})
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": it})
}

// --- the case census -----------------------------------------------------------

// The census serves the list body without a page block: the service
// answers items only (no total), and the contract marks page optional
// ({data: MilestoneCaseItem[], page?}) — an invented total would be
// worse than an absent one.
func (s *Server) handleMilestoneCases(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, offset := 0, 0
	if v, err := strconv.Atoi(q.Get("limit")); err == nil {
		limit = v
	}
	if v, err := strconv.Atoi(q.Get("offset")); err == nil {
		offset = v
	}
	items, aerr := s.q.ListMilestoneCases(r.Context(), s.org(r), r.PathValue("project"),
		r.PathValue("id"), q.Get("status"), limit, offset)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": items})
}

// --- assignment (manual always wins) --------------------------------------------

func (s *Server) handleTestRunMilestoneAssign(w http.ResponseWriter, r *http.Request) {
	var body struct {
		MilestoneID string `json:"milestoneId"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeErr(w, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	project, run := r.PathValue("project"), r.PathValue("testRun")
	if _, aerr := s.q.AssignTestRunMilestone(r.Context(), s.org(r), project, run,
		body.MilestoneID, settingsActor(r)); aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: settingsActor(r), Action: "testrun.milestone.assign",
		Target: "testrun:" + project + "/" + run,
		After:  map[string]any{"milestoneId": body.MilestoneID}, SourceIP: s.clientIP(r),
	})
	w.WriteHeader(http.StatusNoContent)
}

// --- Re-derive (dry-run preview + bounded audited apply) -------------------------

func (s *Server) handleMilestonesReDerivePreview(w http.ResponseWriter, r *http.Request) {
	rep, aerr := s.q.ReDerivePreview(r.Context(), s.org(r), r.PathValue("project"))
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": rep})
}

func (s *Server) handleMilestonesReDeriveApply(w http.ResponseWriter, r *http.Request) {
	// The body is optional ({} / empty both mean the default budget).
	// A CHUNKED request carries ContentLength -1 (no Content-Length
	// header), so the != 0 guard still decodes — and an EMPTY chunked
	// body decodes to io.EOF, which is the default budget too, not a
	// 400 (the review's chunked-body probe).
	var body struct {
		Limit int `json:"limit"`
	}
	if r.ContentLength != 0 {
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil && !errors.Is(err, io.EOF) {
			s.writeErr(w, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
			return
		}
	}
	project := r.PathValue("project")
	rep, aerr := s.q.ReDeriveApply(r.Context(), s.org(r), project, settingsActor(r), body.Limit)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: settingsActor(r), Action: "milestone.rederive",
		Target: "project:" + project,
		After: map[string]any{"examined": rep.Examined, "moved": rep.WouldMove,
			"unassigned": rep.WouldUnassign, "truncated": rep.Truncated}, SourceIP: s.clientIP(r),
	})
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": rep})
}

// --- typed-dimension registry ----------------------------------------------------

func (s *Server) handlePropertyKeysList(w http.ResponseWriter, r *http.Request) {
	items, aerr := s.q.ListPropertyKeys(r.Context(), s.org(r), r.PathValue("project"))
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": items})
}

// propTypeSampleView is the scan's confidence surface (the registry's
// samples shaped for the wire — model.PropTypeSample is storage-side).
type propTypeSampleView struct {
	Key            string `json:"key"`
	ValuesSeen     int64  `json:"valuesSeen"`
	ValuesMatching int64  `json:"valuesMatching"`
	DistinctValues int64  `json:"distinctValues"`
	Inferred       string `json:"inferred"`
}

func (s *Server) handlePropertyKeysScan(w http.ResponseWriter, r *http.Request) {
	samples, aerr := s.q.InferPropertyTypes(r.Context(), s.org(r), r.PathValue("project"))
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	out := make([]propTypeSampleView, 0, len(samples))
	for _, sm := range samples {
		out = append(out, propTypeSampleView{
			Key: sm.Key, ValuesSeen: sm.ValuesSeen, ValuesMatching: sm.ValuesMatching,
			DistinctValues: sm.Distinct, Inferred: string(sm.Inferred),
		})
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: settingsActor(r), Action: "property-keys.scan",
		Target: "project:" + r.PathValue("project"), SourceIP: s.clientIP(r),
	})
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": out})
}

func (s *Server) handlePropertyKeyType(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Type  string `json:"type"`
		Regex string `json:"regex"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeErr(w, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	project, key := r.PathValue("project"), r.PathValue("key")
	items, aerr := s.q.SetPropertyKeyType(r.Context(), s.org(r), project, key,
		body.Type, body.Regex, settingsActor(r))
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: settingsActor(r), Action: "property-key.type",
		Target: "property-key:" + project + ":" + key,
		After:  map[string]any{"type": body.Type, "regex": body.Regex}, SourceIP: s.clientIP(r),
	})
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": items})
}

func (s *Server) handleLabelKindType(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Type string `json:"type"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeErr(w, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	project, kind := r.PathValue("project"), r.PathValue("kind")
	if aerr := s.q.SetLabelKindType(r.Context(), s.org(r), project, kind, body.Type, settingsActor(r)); aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: settingsActor(r), Action: "label-kind.type",
		Target: "label-kind:" + project + ":" + kind,
		After:  map[string]any{"type": body.Type}, SourceIP: s.clientIP(r),
	})
	w.WriteHeader(http.StatusNoContent)
}
