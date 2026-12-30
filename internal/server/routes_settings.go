// Settings-plane API routes (openspec add-project-properties, backend
// slice): the project plane (KV properties, label-kind registry, filter
// groups, effective resolution, versioned export/import), the user plane
// (per-principal prefs, settings:self semantics), the global plane's
// export/import, project-scoped template vars, and the registry-backed
// group_by options for the results tree. Handlers are thin adapters over
// internal/query and internal/config — scope enforcement lives in the auth
// middleware route table (KindSelf covers the prefs surface).
package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strings"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/query"
	"github.com/burgdev/testorama/internal/triage"
)

func (s *Server) routesSettings(m *http.ServeMux) {
	p := "/api/v1/projects/{project}"

	m.HandleFunc("GET "+p+"/settings", s.handleProjectSettingsGet)
	m.HandleFunc("PUT "+p+"/settings", s.handleProjectSettingsSet)
	m.HandleFunc("DELETE "+p+"/settings/{key}", s.handleProjectSettingsDelete)
	m.HandleFunc("GET "+p+"/settings/label-kinds", s.handleLabelKindsList)
	m.HandleFunc("PUT "+p+"/settings/label-kinds/{kind}", s.handleLabelKindUpsert)
	m.HandleFunc("DELETE "+p+"/settings/label-kinds/{kind}", s.handleLabelKindDelete)
	m.HandleFunc("GET "+p+"/settings/filter-groups", s.handleFilterGroupsList)
	m.HandleFunc("POST "+p+"/settings/filter-groups", s.handleFilterGroupCreate)
	m.HandleFunc("PATCH "+p+"/settings/filter-groups/{id}", s.handleFilterGroupUpdate)
	m.HandleFunc("DELETE "+p+"/settings/filter-groups/{id}", s.handleFilterGroupDelete)
	m.HandleFunc("GET "+p+"/settings/effective", s.handleEffectiveSettings)
	m.HandleFunc("GET "+p+"/settings/export", s.handleProjectSettingsExport)
	m.HandleFunc("POST "+p+"/settings/import", s.handleProjectSettingsImport)
	m.HandleFunc("GET "+p+"/results/group-by", s.handleGroupByOptions)
	m.HandleFunc("GET "+p+"/config/vars", s.handleProjectVarsList)
	m.HandleFunc("PUT "+p+"/config/vars", s.handleProjectVarsSet)
	m.HandleFunc("DELETE "+p+"/config/vars/{name}", s.handleProjectVarsDelete)

	m.HandleFunc("GET /api/v1/settings/export", s.handleGlobalSettingsExport)
	m.HandleFunc("POST /api/v1/settings/import", s.handleGlobalSettingsImport)

	m.HandleFunc("GET /api/v1/me/prefs", s.handleMyPrefsGet)
	m.HandleFunc("PUT /api/v1/me/prefs", s.handleMyPrefsSet)
	m.HandleFunc("DELETE /api/v1/me/prefs", s.handleMyPrefsReset)
	m.HandleFunc("DELETE /api/v1/me/prefs/{key}", s.handleMyPrefsDelete)
	m.HandleFunc("GET /api/v1/me/prefs/export", s.handleMyPrefsExport)
	m.HandleFunc("POST /api/v1/me/prefs/import", s.handleMyPrefsImport)
}

// refuseAnonymousPrefs refuses the shared anonymous principal (auth=none
// — add-settings-redesign §3.3): every browser on such a server IS that
// one principal, so server-side prefs would be one row shared by every
// visitor (A8). All four writes answer 403 prefs-need-identity; the list
// and export answer empty instead (the browser keeps its local bucket).
// The single-admin mode's optional anonymous READ principal
// (middleware.go, a bare Principal{Kind: KindAnonymous} with read:*
// behind a !isWriteMethod guard) can never reach a write handler, so the
// kind check covers exactly the shared-principal case.
func (s *Server) refuseAnonymousPrefs(w http.ResponseWriter, r *http.Request) bool {
	if p := auth.PrincipalFromContext(r.Context()); p != nil && p.Kind == auth.KindAnonymous {
		s.writeJSON(w, http.StatusForbidden, &ingest.APIError{Status: http.StatusForbidden, Code: "prefs-need-identity",
			Message:  "Preferences sync needs a signed-in user; this browser keeps them locally.",
			Guidance: "sign in to sync preferences across browsers — on an auth=none server every visitor shares the anonymous principal, so nothing is stored server-side"})
		return true
	}
	return false
}

// settingsActor renders the audit actor for the request's principal.
func settingsActor(r *http.Request) string {
	if p := auth.PrincipalFromContext(r.Context()); p != nil {
		return p.Actor()
	}
	return "anonymous"
}

// --- the JS family's policy-save hook (add-js-detector-runtime task 7) --------

// jsPolicyHook is THE SAVE-TIME HOOK: the fingerprint_policy value of a
// settings write resolves its js:* entries against the DETECTORS TABLE
// in the SAVING plane's org before anything lands. The KV planes validate
// SHAPE only (internal/query cannot see the table); the hook lives here,
// where the middleware's org stamp and the triage service are both
// visible. It is TABLE-BASED, never runtime-based: a switched-off
// runtime's saved policy still validates and still 400s identically.
// Every set handler of the four planes mounts it (the project and space
// planes, the org plane, the instance plane's triage.fingerprint row) and
// so do the two imports. Answers false after writing the honest 400.
func (s *Server) jsPolicyHook(w http.ResponseWriter, r *http.Request, v triage.PolicyVantage, raw json.RawMessage) bool {
	if s.tri == nil || len(raw) == 0 || string(raw) == "null" {
		return true
	}
	p, set, err := triage.ParseFingerprintPolicy(raw)
	if err != nil || !set {
		// a malformed or empty layer is the shape validation's business
		// (the query plane's own 400) — never this hook's
		return true
	}
	if err := s.tri.CheckJSPolicy(r.Context(), v, p); err != nil {
		s.writeErr(w, err)
		return false
	}
	return true
}

// --- project plane: KV properties ------------------------------------------------

func (s *Server) handleProjectSettingsGet(w http.ResponseWriter, r *http.Request) {
	entries, aerr := s.q.ListProjectSettings(r.Context(), s.org(r), r.PathValue("project"))
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": entries})
}

func (s *Server) handleProjectSettingsSet(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Values map[string]json.RawMessage `json:"values"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	if body.Values == nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-settings-body",
			Message: `body needs a "values" object: {"values": {key: value, …}}`})
		return
	}
	project := r.PathValue("project")
	// THE SAVE-TIME HOOK (add-js-detector-runtime task 7): the project
	// plane's fingerprint_policy resolves its js:* entries against the
	// detectors table in the project's org — the org plane's js:g.*, the
	// project's CURRENT space's js:s.*, the project's OWN js:p.* — before
	// the write lands (table-based: it runs with the kill switch off too).
	if !s.jsPolicyHook(w, r, triage.PolicyVantage{Plane: triage.PolicyPlaneProject, Org: s.org(r), Project: project},
		body.Values[triage.ProjectFingerprintKey]) {
		return
	}
	if aerr := s.q.SetProjectSettings(r.Context(), s.org(r), project, settingsActor(r), body.Values); aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: settingsActor(r), Action: "project.settings.set", Target: "project-settings:" + project,
		After: map[string]any{"keys": sortedJSONKeys(body.Values)}, SourceIP: s.clientIP(r),
	})
	entries, aerr := s.q.ListProjectSettings(r.Context(), s.org(r), project)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": entries})
}

func (s *Server) handleProjectSettingsDelete(w http.ResponseWriter, r *http.Request) {
	project, key := r.PathValue("project"), r.PathValue("key")
	if aerr := s.q.DeleteProjectSetting(r.Context(), s.org(r), project, key); aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: settingsActor(r), Action: "project.settings.delete",
		Target: "project-settings:" + project + ":" + key, SourceIP: s.clientIP(r),
	})
	w.WriteHeader(http.StatusNoContent)
}

// --- project plane: label-kind registry --------------------------------------------

func (s *Server) handleLabelKindsList(w http.ResponseWriter, r *http.Request) {
	kinds, aerr := s.q.ListLabelKinds(r.Context(), s.org(r), r.PathValue("project"))
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": kinds})
}

func (s *Server) handleLabelKindUpsert(w http.ResponseWriter, r *http.Request) {
	var body model.LabelKind
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	project := r.PathValue("project")
	body.Kind = r.PathValue("kind") // the path names the kind (idempotent PUT shape)
	stored, aerr := s.q.UpsertLabelKind(r.Context(), s.org(r), project, settingsActor(r), body)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: settingsActor(r), Action: "label-kind.set",
		Target: "label-kind:" + project + ":" + stored.Kind,
		After:  map[string]any{"status": stored.Status, "hidden": stored.Hidden}, SourceIP: s.clientIP(r),
	})
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": stored})
}

func (s *Server) handleLabelKindDelete(w http.ResponseWriter, r *http.Request) {
	project, kind := r.PathValue("project"), r.PathValue("kind")
	if aerr := s.q.DeleteLabelKind(r.Context(), s.org(r), project, kind); aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: settingsActor(r), Action: "label-kind.delete",
		Target: "label-kind:" + project + ":" + kind, SourceIP: s.clientIP(r),
	})
	w.WriteHeader(http.StatusNoContent)
}

// --- project plane: filter groups ---------------------------------------------------

func (s *Server) handleFilterGroupsList(w http.ResponseWriter, r *http.Request) {
	groups, aerr := s.q.ListFilterGroups(r.Context(), s.org(r), r.PathValue("project"))
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": groups})
}

func (s *Server) handleFilterGroupCreate(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name     string `json:"name"`
		Position int    `json:"position"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	g, aerr := s.q.CreateFilterGroup(r.Context(), s.org(r), r.PathValue("project"), body.Name, body.Position)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: settingsActor(r), Action: "filter-group.create",
		Target: "filter-group:" + g.ProjectID + ":" + g.Name, SourceIP: s.clientIP(r),
	})
	writeJSONRaw(w, http.StatusCreated, map[string]any{"data": g})
}

func (s *Server) handleFilterGroupUpdate(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name     *string `json:"name"`
		Position *int    `json:"position"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	g, aerr := s.q.UpdateFilterGroup(r.Context(), s.org(r), r.PathValue("project"), r.PathValue("id"),
		body.Name, body.Position)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: settingsActor(r), Action: "filter-group.update",
		Target: "filter-group:" + g.ProjectID + ":" + g.Name, SourceIP: s.clientIP(r),
	})
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": g})
}

func (s *Server) handleFilterGroupDelete(w http.ResponseWriter, r *http.Request) {
	project, id := r.PathValue("project"), r.PathValue("id")
	if aerr := s.q.DeleteFilterGroup(r.Context(), s.org(r), project, id); aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: settingsActor(r), Action: "filter-group.delete",
		Target: "filter-group:" + project + ":" + id, SourceIP: s.clientIP(r),
	})
	w.WriteHeader(http.StatusNoContent)
}

// --- effective settings --------------------------------------------------------------

func (s *Server) handleEffectiveSettings(w http.ResponseWriter, r *http.Request) {
	project := r.PathValue("project")
	entries, aerr := s.q.EffectiveSettings(r.Context(), s.org(r), settingsActor(r), project)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	// The version label rides BESIDE the list (openspec
	// effective-version-label, F1 and S6): the one instance setting a
	// project reader sees, as the parsed key and its source word alone.
	// Read after the list, so an unknown project keeps its 404 and
	// nothing of the label is read for it; a database fault here is the
	// opaque 500, never a default.
	label, aerr := s.q.CaseVersionLabel(r.Context(), project)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": entries, "caseVersionLabel": label})
}

// --- group_by options -----------------------------------------------------------------

func (s *Server) handleGroupByOptions(w http.ResponseWriter, r *http.Request) {
	opts, aerr := s.q.GroupByOptions(r.Context(), s.org(r), r.PathValue("project"))
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": opts})
}

// --- project template vars --------------------------------------------------------------

func (s *Server) handleProjectVarsList(w http.ResponseWriter, r *http.Request) {
	s.writeJSON(w, http.StatusOK, map[string]any{"data": s.vars.ProjectPayload(r.Context(), r.PathValue("project"))})
}

func (s *Server) handleProjectVarsSet(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Vars []struct {
			Name        string `json:"name"`
			Value       string `json:"value"`
			Description string `json:"description"`
		} `json:"vars"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	if body.Vars == nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-vars-body",
			Message: `body needs a "vars" list: [{name, value, description?}]`})
		return
	}
	project := r.PathValue("project")
	entries := make([]config.VarEntry, 0, len(body.Vars))
	for _, e := range body.Vars {
		if strings.TrimSpace(e.Name) == "" {
			s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-vars-body",
				Message: "each variable needs a name"})
			return
		}
		entries = append(entries, config.VarEntry{Name: e.Name, Value: e.Value, Description: e.Description})
	}
	// Unknown project: refuse before writing (the FK would also catch it,
	// but the 404 shape matches every other project surface).
	if aerr := s.requireProject(r, project); aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	if err := s.vars.SetProjectMany(r.Context(), project, entries, settingsActor(r), s.clientIP(r)); err != nil {
		s.writeVarErr(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"data": s.vars.ProjectPayload(r.Context(), project)})
}

func (s *Server) handleProjectVarsDelete(w http.ResponseWriter, r *http.Request) {
	project, name := r.PathValue("project"), r.PathValue("name")
	if aerr := s.requireProject(r, project); aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	err := s.vars.DeleteProject(r.Context(), project, name, settingsActor(r), s.clientIP(r))
	if errors.Is(err, os.ErrNotExist) {
		s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "var-not-found",
			Message: "no such template variable"})
		return
	}
	if err != nil {
		s.writeVarErr(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"data": s.vars.ProjectPayload(r.Context(), project)})
}

// --- export / import ----------------------------------------------------------------------

// decodeImportBody parses and validates an import request; the doc must
// match the endpoint's plane.
func (s *Server) decodeImportBody(w http.ResponseWriter, r *http.Request, plane string) (*query.SettingsExportDoc, bool, *ingest.APIError) {
	var body struct {
		Apply bool            `json:"apply"`
		Doc   json.RawMessage `json:"doc"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return nil, false, nil
	}
	if len(body.Doc) == 0 {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-import-body",
			Message: `body needs the export document: {"apply": false, "doc": {…}}`})
		return nil, false, nil
	}
	doc, err := query.ParseSettingsDoc(body.Doc, plane)
	if err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-import-doc", Message: err.Error()})
		return nil, false, nil
	}
	return doc, body.Apply, nil
}

func (s *Server) handleProjectSettingsExport(w http.ResponseWriter, r *http.Request) {
	doc, aerr := s.q.ExportProject(r.Context(), s.org(r), r.PathValue("project"))
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": doc})
}

func (s *Server) handleProjectSettingsImport(w http.ResponseWriter, r *http.Request) {
	doc, apply, aerr := s.decodeImportBody(w, r, "project")
	if aerr != nil || doc == nil {
		return
	}
	project := r.PathValue("project")
	// THE SAVE-TIME HOOK on the import lane: an applied document's
	// fingerprint_policy resolves like a set would (a preview is a diff —
	// it never writes, so it never refuses).
	if apply && !s.jsPolicyHook(w, r, triage.PolicyVantage{Plane: triage.PolicyPlaneProject, Org: s.org(r), Project: project},
		doc.Settings[triage.ProjectFingerprintKey]) {
		return
	}
	diff, aerr := s.q.ImportProject(r.Context(), s.org(r), project, settingsActor(r), doc, apply)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	if apply {
		s.audit.Record(r.Context(), auth.AuditEntry{
			Actor: settingsActor(r), Action: "project.settings.import",
			Target: "project-settings:" + project,
			After:  map[string]any{"changes": len(diff.Changes)}, SourceIP: s.clientIP(r),
		})
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": diff})
}

// --- global plane export/import ---------------------------------------------------------------

// secretishSetting refuses secret-shaped setting names in a global import
// (they would store write-only — an import must never silently stash a
// secret it cannot echo back).
func secretishSetting(name string) bool {
	n := strings.ToLower(name)
	for _, marker := range []string{"token", "secret", "password", "pepper", "credential"} {
		if strings.Contains(n, marker) {
			return true
		}
	}
	return false
}

func (s *Server) handleGlobalSettingsExport(w http.ResponseWriter, r *http.Request) {
	// INSTANCE-PLANE LAW (add-audit-fixes-4 finding 1): the global-plane
	// export carries every non-secret runtime setting — the same plane
	// as /api/v1/settings, the same gate.
	if !s.instancePlaneGate(w, r, "settings export") {
		return
	}
	doc := &query.SettingsExportDoc{SchemaVersion: query.SettingsSchemaVersion, Plane: "global",
		Settings: map[string]json.RawMessage{}}
	if views, err := s.settings.List(r.Context()); err == nil {
		for _, v := range views {
			if v.Secret {
				continue // secrets never cross an export (the config-exporter law)
			}
			raw, _ := json.Marshal(v.Value)
			doc.Settings[v.Name] = raw
		}
	}
	for _, v := range s.vars.Payload(r.Context()).Vars {
		if secretishSetting(v.Name) {
			continue // secrets never cross an export (the config-exporter law);
			// locked NON-secret vars stay — admins already see them in the payload.
		}
		doc.Vars = append(doc.Vars, query.VarExport{Name: v.Name, Value: v.Value, Description: v.Description})
	}
	if len(doc.Settings) == 0 {
		doc.Settings = nil
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": doc})
}

func (s *Server) handleGlobalSettingsImport(w http.ResponseWriter, r *http.Request) {
	// INSTANCE-PLANE LAW (finding 1): the import writes the same rows
	// the set lane does — same plane, same gate, before any parsing.
	if !s.instancePlaneGate(w, r, "settings import") {
		return
	}
	doc, apply, aerr := s.decodeImportBody(w, r, "global")
	if aerr != nil || doc == nil {
		return
	}
	diff := &query.ImportDiff{Plane: "global", Apply: apply, Changes: []query.ImportChange{}, Counts: map[string]int{}}
	actor, ip := settingsActor(r), s.clientIP(r)
	ctx := r.Context()

	// Current state for the diff.
	current := map[string]string{}
	if views, err := s.settings.List(ctx); err == nil {
		for _, v := range views {
			if !v.Secret {
				current[v.Name] = v.Value
			}
		}
	}
	currentVars := map[string]string{}
	for _, v := range s.vars.Payload(ctx).Vars {
		currentVars[v.Name] = v.Value
	}

	// Settings rows: diff then apply (validated names, locked-env refused,
	// secret-shaped refused — an import must never stash a write-only value).
	for name, raw := range doc.Settings {
		var val string
		if err := json.Unmarshal(raw, &val); err != nil {
			s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-import-doc",
				Message: "settings: " + name + " must be a string value"})
			return
		}
		if secretishSetting(name) {
			diff.Warnings = append(diff.Warnings, "settings: "+name+" is secret-shaped; imports never write secrets (skipped)")
			continue
		}
		// THE SAVE-TIME HOOK (add-js-detector-runtime task 7) on the
		// instance plane's policy row: the instance plane never names a
		// js:* entry (the operator planes' grammar). An APPLIED document
		// resolves; a preview is a diff — it never writes, so it never refuses.
		if apply && name == triage.GlobalFingerprintSetting {
			if !s.jsPolicyHook(w, r, triage.PolicyVantage{Plane: triage.PolicyPlaneInstance}, json.RawMessage(val)) {
				return
			}
		}
		op := "add"
		if cur, ok := current[name]; ok {
			if cur == val {
				diff.Counts["settings.keep"]++
				continue
			}
			op = "update"
		}
		diff.Changes = append(diff.Changes, query.ImportChange{Section: "settings", Key: name,
			Op: op, Before: current[name], After: val})
		diff.Counts["settings."+op]++
		if !apply {
			continue
		}
		if _, err := s.settings.Set(ctx, name, val, false, actor, ip); err != nil {
			if errors.Is(err, config.ErrLockedEnv) {
				diff.Warnings = append(diff.Warnings, "settings: "+name+" is locked by an environment variable (skipped)")
				continue
			}
			s.writeErr(w, err)
			return
		}
	}
	// Global vars: diff then apply (locked names refuse with a warning —
	// the deployment owns them).
	seen := map[string]bool{}
	for _, v := range doc.Vars {
		if seen[v.Name] {
			s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-import-doc",
				Message: "vars: " + v.Name + " listed twice"})
			return
		}
		seen[v.Name] = true
		if s.vars.Locked()[v.Name] != "" {
			diff.Warnings = append(diff.Warnings, "vars: "+v.Name+" is deployment-locked (TESTORAMA_VARS_FILE / TESTORAMA_VAR_*; skipped)")
			continue
		}
		if secretishSetting(v.Name) {
			// Mirror the settings branch: the apply loop drops secret-shaped
			// vars, so the preview must not promise a change apply never makes.
			diff.Warnings = append(diff.Warnings, "vars: "+v.Name+" is secret-shaped; imports never write secrets (skipped)")
			continue
		}
		op := "add"
		if cur, ok := currentVars[v.Name]; ok {
			if cur == v.Value {
				diff.Counts["vars.keep"]++
				continue
			}
			op = "update"
		}
		diff.Changes = append(diff.Changes, query.ImportChange{Section: "vars", Key: v.Name,
			Op: op, Before: currentVars[v.Name], After: v})
		diff.Counts["vars."+op]++
	}
	if apply {
		entries := make([]config.VarEntry, 0, len(doc.Vars))
		for _, v := range doc.Vars {
			if s.vars.Locked()[v.Name] != "" || secretishSetting(v.Name) {
				continue
			}
			entries = append(entries, config.VarEntry{Name: v.Name, Value: v.Value, Description: v.Description})
		}
		if len(entries) > 0 {
			if err := s.vars.SetMany(ctx, entries, actor, ip); err != nil {
				s.writeVarErr(w, err)
				return
			}
		}
		s.audit.Record(ctx, auth.AuditEntry{
			Actor: actor, Action: "settings.import", Target: "settings:global",
			After: map[string]any{"changes": len(diff.Changes)}, SourceIP: ip,
		})
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": diff})
}

// --- user plane (settings:self) ------------------------------------------------------------------

func (s *Server) handleMyPrefsGet(w http.ResponseWriter, r *http.Request) {
	// auth=none: the shared principal keeps no server prefs — empty list
	if p := auth.PrincipalFromContext(r.Context()); p != nil && p.Kind == auth.KindAnonymous {
		writeJSONRaw(w, http.StatusOK, map[string]any{"data": []map[string]any{}})
		return
	}
	entries, aerr := s.q.ListUserPrefs(r.Context(), settingsActor(r))
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": entries})
}

func (s *Server) handleMyPrefsSet(w http.ResponseWriter, r *http.Request) {
	if s.refuseAnonymousPrefs(w, r) {
		return
	}
	var body struct {
		Values map[string]json.RawMessage `json:"values"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	if body.Values == nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-prefs-body",
			Message: `body needs a "values" object: {"values": {key: value, …}}`})
		return
	}
	principal := settingsActor(r)
	if aerr := s.q.SetUserPrefs(r.Context(), principal, body.Values); aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: principal, Action: "prefs.set", Target: "prefs:" + principal,
		After: map[string]any{"keys": sortedJSONKeys(body.Values)}, SourceIP: s.clientIP(r),
	})
	entries, aerr := s.q.ListUserPrefs(r.Context(), principal)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": entries})
}

// handleMyPrefsReset deletes EVERY pref of the caller (the total
// reset — unregistered keys included), audited prefs.reset.
func (s *Server) handleMyPrefsReset(w http.ResponseWriter, r *http.Request) {
	if s.refuseAnonymousPrefs(w, r) {
		return
	}
	principal := settingsActor(r)
	if aerr := s.q.ResetUserPrefs(r.Context(), principal); aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: principal, Action: "prefs.reset", Target: "prefs:" + principal,
		SourceIP: s.clientIP(r),
	})
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleMyPrefsDelete(w http.ResponseWriter, r *http.Request) {
	if s.refuseAnonymousPrefs(w, r) {
		return
	}
	principal, key := settingsActor(r), r.PathValue("key")
	if aerr := s.q.DeleteUserPref(r.Context(), principal, key); aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: principal, Action: "prefs.delete", Target: "prefs:" + principal + ":" + key,
		SourceIP: s.clientIP(r),
	})
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleMyPrefsExport(w http.ResponseWriter, r *http.Request) {
	// auth=none: the shared principal exports nothing (an empty doc,
	// never a refusal — the UI's export button just yields an empty file)
	if p := auth.PrincipalFromContext(r.Context()); p != nil && p.Kind == auth.KindAnonymous {
		writeJSONRaw(w, http.StatusOK, map[string]any{"data": &query.SettingsExportDoc{
			SchemaVersion: query.SettingsSchemaVersion, Plane: "user",
			Settings: map[string]json.RawMessage{}}})
		return
	}
	doc, err := s.q.ExportUser(r.Context(), settingsActor(r))
	if err != nil {
		s.writeErr(w, err)
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": doc})
}

func (s *Server) handleMyPrefsImport(w http.ResponseWriter, r *http.Request) {
	if s.refuseAnonymousPrefs(w, r) {
		return
	}
	doc, apply, aerr := s.decodeImportBody(w, r, "user")
	if aerr != nil || doc == nil {
		return
	}
	principal := settingsActor(r)
	diff, aerr := s.q.ImportUser(r.Context(), principal, doc, apply)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	if apply {
		s.audit.Record(r.Context(), auth.AuditEntry{
			Actor: principal, Action: "prefs.import", Target: "prefs:" + principal,
			After: map[string]any{"changes": len(diff.Changes)}, SourceIP: s.clientIP(r),
		})
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": diff})
}

// sortedJSONKeys renders a JSON object's keys, sorted (audit payload).
func sortedJSONKeys(m map[string]json.RawMessage) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	// small n: insertion sort avoids importing sort for one audit helper
	for i := 1; i < len(keys); i++ {
		for j := i; j > 0 && keys[j] < keys[j-1]; j-- {
			keys[j], keys[j-1] = keys[j-1], keys[j]
		}
	}
	return keys
}
