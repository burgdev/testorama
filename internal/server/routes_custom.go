// Custom-pattern + manual-secondary routes (openspec add-custom-patterns
// task 10): the tier-0 authoring surface — CRUD /projects/{id}/custom-
// patterns with the dedup 409, the mandatory preview + the breadth
// confirm, the optional backfill (start/status/cancel) — and the
// result-detail defect verbs (POST/DELETE /results/{id}/defects).
// Handlers are thin adapters over internal/triage; scope enforcement
// lives in the auth middleware route table (internal/auth/routes.go).
package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"

	dbqueries "github.com/burgdev/testorama/internal/db/queries"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/plugin"
	"github.com/burgdev/testorama/internal/triage"
)

func (s *Server) routesCustom(m *http.ServeMux) {
	p := "/api/v1/projects/{project}"

	// The tier-0 authoring surface (triage role: defects:write).
	m.HandleFunc("GET "+p+"/custom-patterns", s.handleCustomPatternsList)
	m.HandleFunc("POST "+p+"/custom-patterns", s.handleCustomPatternsCreate)
	// The literal /preview before /{id}: the mux prefers literals.
	m.HandleFunc("POST "+p+"/custom-patterns/preview", s.handleCustomPatternsPreview)
	m.HandleFunc("GET "+p+"/custom-patterns/{id}", s.handleCustomPatternsGet)
	m.HandleFunc("PATCH "+p+"/custom-patterns/{id}", s.handleCustomPatternsUpdate)
	m.HandleFunc("DELETE "+p+"/custom-patterns/{id}", s.handleCustomPatternsDelete)
	m.HandleFunc("POST "+p+"/custom-patterns/{id}/backfill", s.handleCustomPatternBackfillStart)
	m.HandleFunc("GET "+p+"/custom-patterns/{id}/backfill", s.handleCustomPatternBackfillStatus)
	m.HandleFunc("POST "+p+"/custom-patterns/{id}/backfill/cancel", s.handleCustomPatternBackfillCancel)
	// The plugin rules' verbs (openspec add-plugin-supplied-rules, R-R6,
	// R-R10): accept and revoke ride defects:write, the opt-in read rides
	// defects:read and the opt-in write plugins:write AT THE PROJECT PLANE
	// (internal/auth/routes.go, the table). The literal /plugin-opt-ins is
	// mounted before /{id}: the mux prefers literals, as /preview above.
	m.HandleFunc("POST "+p+"/custom-patterns/{id}/accept", s.handleCustomPatternAccept)
	m.HandleFunc("POST "+p+"/custom-patterns/{id}/revoke", s.handleCustomPatternRevoke)
	m.HandleFunc("GET "+p+"/custom-patterns/plugin-opt-ins", s.handlePluginRuleOptInsList)
	m.HandleFunc("PUT "+p+"/custom-patterns/plugin-opt-ins/{id}", s.handlePluginRuleOptInPut)

	// The manual secondary defect links (the result detail's defect
	// section + the case view's evidence): triage role, audited.
	m.HandleFunc("GET "+p+"/results/{result}/defects", s.handleResultDefectsList)
	m.HandleFunc("POST "+p+"/results/{result}/defects", s.handleResultDefectAttach)
	m.HandleFunc("DELETE "+p+"/results/{result}/defects/{defect}", s.handleResultDefectDetach)
}

// --- custom patterns ------------------------------------------------------

func (s *Server) handleCustomPatternsList(w http.ResponseWriter, r *http.Request) {
	items, err := s.tri.ListCustomPatterns(r.Context(), r.PathValue("project"))
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": items})
}

// handleCustomPatternsCreate authors one tier-0 rule. Body:
// {messageRe?, traceRe?, targetDefectId?, priority?, mode?,
// autoMerge?, confirmBreadth?, note?}. The 409 breadth refusal carries
// the preview payload under "preview" so the client re-asks with the
// confirm.
func (s *Server) handleCustomPatternsCreate(w http.ResponseWriter, r *http.Request) {
	var body triage.CustomPatternInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	out, err := s.tri.CreateCustomPattern(r.Context(), actorOf(r), r.PathValue("project"), body)
	if err != nil {
		s.writeBreadthOrErr(w, err)
		return
	}
	writeJSONRaw(w, http.StatusCreated, map[string]any{"data": out})
}

func (s *Server) handleCustomPatternsGet(w http.ResponseWriter, r *http.Request) {
	out, err := s.tri.GetCustomPattern(r.Context(), r.PathValue("project"), r.PathValue("id"))
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": out})
}

func (s *Server) handleCustomPatternsUpdate(w http.ResponseWriter, r *http.Request) {
	var body triage.CustomPatternInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	out, err := s.tri.UpdateCustomPattern(r.Context(), actorOf(r), r.PathValue("project"), r.PathValue("id"), body)
	if err != nil {
		s.writeBreadthOrErr(w, err)
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": out})
}

func (s *Server) handleCustomPatternsDelete(w http.ResponseWriter, r *http.Request) {
	if err := s.tri.DeleteCustomPattern(r.Context(), actorOf(r), r.PathValue("project"), r.PathValue("id")); err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleCustomPatternsPreview is the MANDATORY authoring preview (fix
// 7): the primary route; the defect-scoped
// /defects/{id}/pattern/preview stays as a delegating alias. Body:
// {patternId?, messageRe?, traceRe?} — a named pattern previews its
// stored pair (or the edits), an unnamed pair validates and walks.
func (s *Server) handleCustomPatternsPreview(w http.ResponseWriter, r *http.Request) {
	var body struct {
		PatternID string `json:"patternId"`
		MessageRe string `json:"messageRe"`
		TraceRe   string `json:"traceRe"`
	}
	if r.ContentLength != 0 {
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
			s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
			return
		}
	}
	out, err := s.tri.PreviewCustomPattern(r.Context(), r.PathValue("project"),
		body.PatternID, body.MessageRe, body.TraceRe)
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": out})
}

// writeBreadthOrErr shapes the preview guard's refusal with its payload
// (the client renders the numbers, then confirms); every other error
// takes the generic mapper.
func (s *Server) writeBreadthOrErr(w http.ResponseWriter, err error) {
	var be *triage.BreadthError
	if errors.As(err, &be) {
		writeJSONRaw(w, http.StatusConflict, map[string]any{
			"error":   be.APIError(),
			"preview": be.Preview(),
		})
		return
	}
	s.writeErr(w, asAPIErr(err))
}

// --- the optional backfill --------------------------------------------------

// --- the plugin rules' verbs (openspec add-plugin-supplied-rules) ------------
//
// Thin adapters over triage's rules model (internal/triage/plugin_rules.go:
// zone T); the scope law lives in the auth middleware's route table
// (zone A). Every answer is the model's own view or count.

// handleCustomPatternAccept accepts a proposal (R-R10: accept is
// authorship — the accepting human becomes created_by and accepted_by,
// proposed_by keeps the plugin). Body: CustomPatternInput, every field
// optional; an ABSENT body accepts the proposal exactly as proposed
// (standalone, the routing flag on), a present one carries the human's
// edits and runs the create path's whole law on the final shape (the
// 2×2, the pair dedup 409, the exact breadth preview and its 409 with
// the preview payload under "preview"). The key's other contents are
// revoked as superseded. Refusals: 404 (an unknown or a foreign id), 409
// pattern-not-a-proposal (an authored or a revoked row).
func (s *Server) handleCustomPatternAccept(w http.ResponseWriter, r *http.Request) {
	var body triage.CustomPatternInput
	if r.ContentLength != 0 {
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
			s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
			return
		}
	}
	out, err := s.tri.AcceptPluginRule(r.Context(), actorOf(r), r.PathValue("project"), r.PathValue("id"), body)
	if err != nil {
		s.writeBreadthOrErr(w, err)
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": out})
}

// handleCustomPatternRevoke revokes a plugin-origin rule (R-R10): a
// tombstone — the plugin's next spawn re-proposes the content and the
// booking changes nothing. Body: {note?}. A live rule runs the release
// pass first and its open suggestions are released in the same
// transaction (they stay open, candidate-less). 400 on an authored
// (human) row — pattern-not-plugin-authored, delete it instead; a second
// revoke is a 200 no-op. The answer is the row's view as it reads
// afterwards (lifecycle revoked, revokedKind human).
func (s *Server) handleCustomPatternRevoke(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Note string `json:"note"`
	}
	if r.ContentLength != 0 {
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
			s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
			return
		}
	}
	project, id := r.PathValue("project"), r.PathValue("id")
	if err := s.tri.RevokePluginRule(r.Context(), actorOf(r), project, id, body.Note); err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	out, err := s.tri.GetCustomPattern(r.Context(), project, id)
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": out})
}

// pluginRuleOptInView is one plugin's switch as the section reads it
// (R-R6): the flag, who set it and when, and how many of its proposals
// wait and how many rules it merged. A plugin that holds plugin-origin
// rows and no opt-in row reads OFF (the absence is the default), with an
// empty setBy and setAt 0.
type pluginRuleOptInView struct {
	PluginID  string `json:"pluginId"`
	AutoMerge bool   `json:"autoMerge"`
	SetBy     string `json:"setBy"`
	SetAt     int64  `json:"setAt"`
	Waiting   int    `json:"waiting"`
	Merged    int    `json:"merged"`
}

// handlePluginRuleOptInsList answers the section's switch block (R-R6):
// one entry per plugin that holds an opt-in row OR plugin-origin rules
// in the project, plugin id first. The opt-in rows come through the sqlc
// surface (ListPluginRuleOptins, zone D) and the counts through the
// custom-patterns list triage already answers (the lifecycle of every
// plugin-origin row): waiting counts the `proposed` rows, merged the
// `auto_merged` ones; accepted and revoked rows count in neither. An
// unknown or foreign project answers 404 through that list.
func (s *Server) handlePluginRuleOptInsList(w http.ResponseWriter, r *http.Request) {
	project := r.PathValue("project")
	ctx := r.Context()
	patterns, err := s.tri.ListCustomPatterns(ctx, project)
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	optins, err := dbqueries.NewRebind(s.db.Read, s.db.Rebind).ListPluginRuleOptins(ctx, project)
	if err != nil {
		s.writeErr(w, asAPIErr(fmt.Errorf("list plugin rule opt-ins: %w", err)))
		return
	}
	views := make(map[string]*pluginRuleOptInView, len(optins))
	for _, row := range optins {
		views[row.PluginID] = &pluginRuleOptInView{
			PluginID: row.PluginID, AutoMerge: row.AutoMerge != 0, SetBy: row.SetBy, SetAt: row.SetAt}
	}
	for _, cp := range patterns {
		if cp.ProposedBy == "" {
			continue // a human's row
		}
		id := strings.TrimPrefix(cp.ProposedBy, "plugin:")
		v := views[id]
		if v == nil {
			v = &pluginRuleOptInView{PluginID: id}
			views[id] = v
		}
		switch cp.Lifecycle {
		case triage.LifecycleProposed:
			v.Waiting++
		case triage.LifecycleAutoMerged:
			v.Merged++
		}
	}
	out := make([]pluginRuleOptInView, 0, len(views))
	for _, v := range views {
		out = append(out, *v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].PluginID < out[j].PluginID })
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": out})
}

// handlePluginRuleOptInPut flips the project admin's switch for one
// plugin (R-R6). The plugin id is the {id} segment (the route table's
// pID token: REVIEW ROUND 1, FIX 9c), checked at the edge through
// plugin.ValidPluginID — the ONE validator the manifest loader shares
// (zone P's seam: FIX 9a) — and a malformed one refuses 400 BEFORE the
// body is read or anything is written. Body: {autoMerge: boolean}, the
// field REQUIRED: a body that does not say which way would otherwise
// move a trust switch by omission (a typo'd field name would read as
// OFF); the body is bounded like every authoring body (1 MiB). The
// answer is the model's own count of the flip (PluginRuleOptInOut): the
// flag and merged, superseded and skipped on the way ON, revoked on the
// way OFF — the same numbers the pattern.opt_in audit row names.
func (s *Server) handlePluginRuleOptInPut(w http.ResponseWriter, r *http.Request) {
	pluginID := r.PathValue("id")
	if !plugin.ValidPluginID(pluginID) {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "malformed-plugin-id",
			Message: fmt.Sprintf("the plugin id %q is malformed (lowercase letters, digits and dashes, dot-separated, as the manifest's id)", pluginID)})
		return
	}
	var body struct {
		AutoMerge *bool `json:"autoMerge"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	if body.AutoMerge == nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "auto-merge-required",
			Message: "the body says which way the switch moves (autoMerge: true or false); it never moves by omission"})
		return
	}
	out, err := s.tri.SetPluginRuleOptIn(r.Context(), actorOf(r), r.PathValue("project"), pluginID, *body.AutoMerge)
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": out})
}

// --- the optional backfill --------------------------------------------------

func (s *Server) handleCustomPatternBackfillStart(w http.ResponseWriter, r *http.Request) {
	out, err := s.tri.StartPatternBackfill(r.Context(), actorOf(r), r.PathValue("project"), r.PathValue("id"))
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	writeJSONRaw(w, http.StatusAccepted, map[string]any{"data": out})
}

func (s *Server) handleCustomPatternBackfillStatus(w http.ResponseWriter, r *http.Request) {
	out, err := s.tri.PatternBackfillStatusOf(r.Context(), r.PathValue("project"), r.PathValue("id"))
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": out})
}

func (s *Server) handleCustomPatternBackfillCancel(w http.ResponseWriter, r *http.Request) {
	out, err := s.tri.CancelPatternBackfill(r.Context(), r.PathValue("project"), r.PathValue("id"))
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": out})
}

// --- the manual secondary verbs ----------------------------------------------

func (s *Server) handleResultDefectsList(w http.ResponseWriter, r *http.Request) {
	items, err := s.tri.ListResultDefects(r.Context(), r.PathValue("project"), r.PathValue("result"))
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": items})
}

func (s *Server) handleResultDefectAttach(w http.ResponseWriter, r *http.Request) {
	var body struct {
		DefectID string `json:"defectId"`
		Note     string `json:"note"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	if body.DefectID == "" {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "defect-required",
			Message: "the body names the defect to attach (defectId)"})
		return
	}
	out, err := s.tri.AttachResultDefect(r.Context(), actorOf(r), r.PathValue("project"),
		r.PathValue("result"), body.DefectID, body.Note)
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	writeJSONRaw(w, http.StatusCreated, map[string]any{"data": out})
}

func (s *Server) handleResultDefectDetach(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Note string `json:"note"`
	}
	if r.ContentLength != 0 {
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
			s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
			return
		}
	}
	if err := s.tri.DetachResultDefect(r.Context(), actorOf(r), r.PathValue("project"),
		r.PathValue("result"), r.PathValue("defect"), body.Note); err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
