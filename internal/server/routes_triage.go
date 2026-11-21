// Triage API routes (spec 12, tracker-free tier): the triage queue
// (suggestions), defect CRUD + state machine + N:M/scope links, mutes,
// and prefill-link templates. Handlers are thin adapters over
// internal/triage; scope enforcement lives in the auth middleware route
// table (internal/auth/routes.go), mirroring routes_query.
package server

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/query"
	"github.com/burgdev/testorama/internal/triage"
)

func (s *Server) routesTriage(m *http.ServeMux) {
	p := "/api/v1/projects/{project}"

	// Standing-filter visibility (add-user-management slice 3): the same
	// resolver the query plane wires (routesQuery) feeds the triage read
	// builders - the queue and the defect plane share one boundary. Nil
	// guard: hand-built test servers may carry no triage service.
	if s.tri != nil {
		s.tri.Standing = s.standingResolver()
		// Defect milestone stamps (add-analytics-foundations): the single
		// seam the defect lifecycle reads through — query's resolver (org is
		// decorative there: the run id alone locates the assignment).
		s.tri.MilestoneOfRun = func(ctx context.Context, testRunID string) (string, error) {
			return s.q.MilestoneOfRun(ctx, "", testRunID)
		}
	}

	m.HandleFunc("GET "+p+"/triage/queue", s.handleQueueList)
	m.HandleFunc("POST "+p+"/triage/queue/bulk", s.handleQueueBulk)
	m.HandleFunc("GET "+p+"/triage/queue/{id}", s.handleQueueGet)
	// The lifecycle verbs (openspec fix-suggestion-lifecycle): the row's
	// own PATCH (title, draft pattern, note, pin), the dismiss ASK
	// (this-run hide vs future-ignore with an optional until-date) and
	// the reopen.
	m.HandleFunc("PATCH "+p+"/triage/queue/{id}", s.handleQueuePatch)
	m.HandleFunc("POST "+p+"/triage/queue/{id}/confirm", s.handleQueueConfirm)
	m.HandleFunc("POST "+p+"/triage/queue/{id}/dismiss", s.handleQueueDismiss)
	m.HandleFunc("POST "+p+"/triage/queue/{id}/reopen", s.handleQueueReopen)
	m.HandleFunc("GET "+p+"/triage/queue/{id}/occurrences", s.handleQueueOccurrences)
	m.HandleFunc("GET "+p+"/triage/queue/{id}/activity", s.handleQueueActivity)

	m.HandleFunc("GET "+p+"/defects", s.handleDefectsList)
	m.HandleFunc("POST "+p+"/defects", s.handleDefectCreate)
	m.HandleFunc("POST "+p+"/defects/bulk", s.handleDefectsBulk)
	m.HandleFunc("GET "+p+"/defects/resolution-policy", s.handleResolutionPolicyGet)
	// Batched run-timeline (the registry sparkline source, S0): a literal
	// under /defects - the mux prefers literals over {id}, the same shape
	// resolution-policy above already carries.
	m.HandleFunc("GET "+p+"/defects/timeline", s.handleDefectsTimelineBatch)
	m.HandleFunc("GET "+p+"/defects/{id}", s.handleDefectGet)
	m.HandleFunc("PATCH "+p+"/defects/{id}", s.handleDefectPatch)
	m.HandleFunc("POST "+p+"/defects/{id}/transition", s.handleDefectTransition)
	m.HandleFunc("POST "+p+"/defects/{id}/merge", s.handleDefectMerge)
	m.HandleFunc("GET "+p+"/defects/{id}/occurrences", s.handleDefectOccurrences)
	m.HandleFunc("GET "+p+"/defects/{id}/timeline", s.handleDefectTimeline)
	m.HandleFunc("GET "+p+"/defects/{id}/activity", s.handleDefectActivity)
	m.HandleFunc("GET "+p+"/defects/{id}/compare", s.handleDefectCompare)
	// D0 defect-view backend (add-defect-view-refactoring R1): the
	// read-only pattern preview (the "Check on server" layer, POST but
	// write-free) and the case-runs grouped rail (B3).
	m.HandleFunc("POST "+p+"/defects/{id}/pattern/preview", s.handleDefectPatternPreview)
	m.HandleFunc("GET "+p+"/defects/{id}/case-runs", s.handleDefectCaseRuns)
	// The fingerprint registry (fix-suggestion-lifecycle S5): the
	// Signature tab's claim list + the remove verb (the split).
	m.HandleFunc("GET "+p+"/defects/{id}/fingerprints", s.handleDefectFingerprints)
	m.HandleFunc("DELETE "+p+"/defects/{id}/fingerprints/{fingerprint}", s.handleDefectFingerprintDelete)
	m.HandleFunc("PUT "+p+"/defects/{id}/resolution-policy", s.handleDefectResolutionPolicyPut)
	m.HandleFunc("DELETE "+p+"/defects/{id}/resolution-policy", s.handleDefectResolutionPolicyDelete)
	m.HandleFunc("POST "+p+"/defects/{id}/links", s.handleDefectLinkAdd)
	m.HandleFunc("DELETE "+p+"/defects/{id}/links/{case}", s.handleDefectLinkDelete)
	m.HandleFunc("POST "+p+"/defects/{id}/scopes", s.handleDefectScopeAdd)
	m.HandleFunc("DELETE "+p+"/defects/{id}/scopes/{sid}", s.handleDefectScopeDelete)
	m.HandleFunc("PUT "+p+"/defects/{id}/pattern", s.handleDefectPatternPut)
	m.HandleFunc("DELETE "+p+"/defects/{id}/pattern", s.handleDefectPatternDelete)

	m.HandleFunc("GET "+p+"/mutes", s.handleMutesList)
	m.HandleFunc("POST "+p+"/mutes", s.handleMutesCreate)
	m.HandleFunc("DELETE "+p+"/mutes/{id}", s.handleMutesLift)
	m.HandleFunc("GET "+p+"/mutes/{id}/activity", s.handleMuteActivity)

	m.HandleFunc("GET "+p+"/links", s.handleLinksList)
	m.HandleFunc("GET "+p+"/testcases/{case}/prefill", s.handlePrefill)

	// Resolution policies, global plane (add-resolution-policies): the
	// validated admin surface for the settings row `triage.resolution`
	// (the generic PUT /api/v1/settings also writes the row, unvalidated -
	// this is the supported editor; a corrupt row answers the effective
	// default with a loud log, never a 500).
	m.HandleFunc("GET /api/v1/admin/triage/resolution-policy", s.handleGlobalResolutionPolicyGet)
	m.HandleFunc("PUT /api/v1/admin/triage/resolution-policy", s.handleGlobalResolutionPolicyPut)
}

func actorOf(r *http.Request) string {
	if p := auth.PrincipalFromContext(r.Context()); p != nil {
		return p.Actor()
	}
	return triage.ActorSystem
}

// --- triage queue -------------------------------------------------------------

func (s *Server) handleQueueList(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, offset := pageOpts(q.Get("limit"), q.Get("offset"))
	// ?testrun= scopes the feed to that run's failures (openspec
	// fix-suggestions-surface — the run page's Defects tab lists the
	// run's PENDING suggestions); rows answer runOccurrences. Empty =
	// the plain listing, unchanged.
	var items any
	var total int64
	var err error
	if tr := q.Get("testrun"); tr != "" {
		items, total, err = s.tri.ListSuggestionsForRun(r.Context(), r.PathValue("project"), tr,
			q.Get("state"), q.Get("kind"), q.Get("category"), limit, offset)
	} else {
		items, total, err = s.tri.ListSuggestions(r.Context(), r.PathValue("project"),
			q.Get("state"), q.Get("kind"), q.Get("category"), limit, offset)
	}
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{
		"data": items, "page": map[string]any{"limit": limit, "offset": offset, "total": total},
	})
}

func (s *Server) handleQueueConfirm(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Category       string                 `json:"category"`
		Title          string                 `json:"title"`
		Note           string                 `json:"note"`
		TargetDefectID string                 `json:"targetDefectId"`
		Pattern        *triage.ConfirmPattern `json:"pattern"`
	}
	if r.ContentLength != 0 {
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
			s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
			return
		}
	}
	// The two confirm variants are mutually exclusive and the seam says
	// so loudly: a pattern edit never rides a merge (the target defect's
	// matching is an explicit later edit on THAT defect — the same law
	// ConfirmSuggestionWithPattern pins server-side, stated here so the
	// client sees the conflict at the door, not as a surprise 400 from
	// the domain).
	if body.TargetDefectID != "" && body.Pattern != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "pattern-with-target",
			Message: "targetDefectId and pattern are mutually exclusive: the merge never rewrites a fingerprint. Confirm without a pattern, then edit the defect's signature"})
		return
	}
	var out any
	var err error
	if body.TargetDefectID != "" {
		// V2-B1: the explicit merge variant — confirm INTO an arbitrary
		// defect (the Signature tab's "Merge into this defect").
		out, err = s.tri.ConfirmSuggestionInto(r.Context(), actorOf(r), r.PathValue("project"),
			r.PathValue("id"), body.TargetDefectID, body.Note)
	} else if body.Pattern != nil {
		// add-confirm-with-pattern: the draft editor's edit rides the
		// confirm — defect + pattern land in ONE transaction.
		out, err = s.tri.ConfirmSuggestionWithPattern(r.Context(), actorOf(r), r.PathValue("project"),
			r.PathValue("id"), body.Category, body.Title, body.Note, body.Pattern.Message, body.Pattern.Trace)
	} else {
		out, err = s.tri.ConfirmSuggestion(r.Context(), actorOf(r), r.PathValue("project"),
			r.PathValue("id"), body.Category, body.Title, body.Note)
	}
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": out})
}

// handleQueueGet serves GET /triage/queue/{id}: the suggestion's own
// detail (the v2 view's suggestion subject) — the row plus the
// root-cause sibling list (the Signature tab's "Merge into this
// defect" feed, V2-B1's twin) and the effective-anchor answer (the
// Signature tab tags its two windows [matching key] / [info only]
// from it, never a hard-coded guess).
func (s *Server) handleQueueGet(w http.ResponseWriter, r *http.Request) {
	sg, err := s.tri.GetSuggestion(r.Context(), r.PathValue("project"), r.PathValue("id"))
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	rcg, err := s.tri.RootCauseGroupForSuggestion(r.Context(), r.PathValue("project"), r.PathValue("id"))
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	status := sg.SampleStatus
	if sg.Signature != nil {
		status = sg.Signature.Status
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": sg,
		"rootCauseGroup": rcg, "signatureAnchor": s.tri.SignatureAnchorFor(r.Context(), r.PathValue("project"), status)})
}

// handleQueueOccurrences serves GET /triage/queue/{id}/occurrences
// (V2-B2, Q7): the suggestion's own occurrence feed — the results it
// aggregates, flat OccurrenceView rows (run title/branch, case name,
// duration, message first line, run total) the web groups by test run.
// fix-defect-runs-parity adds ?scope=runs: the suggestion's runs
// UNIVERSE on the defect runs scope's exact wire (the shared Test runs
// surface — a suggestion is a defect that is not confirmed yet, the
// surfaces must not fork).
// ?cursor= (keyset), ?limit= (default 50, cap 200), ?order=asc|desc
// (the flat walk only).
func (s *Server) handleQueueOccurrences(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit := 50
	if v := q.Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			s.writeJSON(w, http.StatusBadRequest, &ingest.APIError{Status: 400, Code: "bad-limit",
				Message: "invalid limit " + strconv.Quote(v) + " (want a positive integer)"})
			return
		}
		limit = n
	}
	order := q.Get("order")
	if order != "" && order != "asc" && order != "desc" {
		s.writeJSON(w, http.StatusBadRequest, &ingest.APIError{Status: 400, Code: "bad-order",
			Message: "order must be asc or desc, got " + strconv.Quote(order)})
		return
	}
	scope := q.Get("scope")
	if scope == "" {
		scope = "occurrences"
	}
	if scope != "occurrences" && scope != "runs" {
		s.writeJSON(w, http.StatusBadRequest, &ingest.APIError{Status: 400, Code: "bad-scope",
			Message: "scope must be occurrences or runs, got " + strconv.Quote(scope)})
		return
	}
	page, err := s.tri.ListSuggestionOccurrences(r.Context(), r.PathValue("project"),
		r.PathValue("id"), scope, order, q.Get("cursor"), limit)
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	next := ""
	if page.Cursor != "" {
		v := r.URL.Query()
		v.Set("cursor", page.Cursor)
		if order != "" {
			v.Set("order", order)
		}
		if scope != "occurrences" {
			v.Set("scope", scope)
		}
		next = r.URL.Path + "?" + v.Encode()
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{
		"data": page.Items, "page": map[string]any{"limit": page.Limit, "total": page.Total},
		"links": map[string]any{"next": next},
	})
}

// handleQueueActivity serves GET /triage/queue/{id}/activity: the
// suggestion's action feed on the /defects/{id}/activity shape
// (V2-B3, Q8 "always show activity") — keyed triage rows plus the
// synthesized mint/resolution events, newest first, offset-paged.
func (s *Server) handleQueueActivity(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, offset := pageOpts(q.Get("limit"), q.Get("offset"))
	items, total, err := s.tri.SuggestionActivity(r.Context(), r.PathValue("project"),
		r.PathValue("id"), limit, offset)
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{
		"data": items, "page": map[string]any{"limit": limit, "offset": offset, "total": total}})
}

// handleQueueDismiss serves POST /triage/queue/{id}/dismiss: the
// dismiss ASK's answer (fix-suggestion-lifecycle S3). Body:
// {note?, mode?: "future"|"run", runId?, until?}. The zero body is the
// classic future-dismiss without a date (back-compat with every
// existing caller and script).
func (s *Server) handleQueueDismiss(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Note  string `json:"note"`
		Mode  string `json:"mode"`
		RunID string `json:"runId"`
		Until *int64 `json:"until"`
	}
	if r.ContentLength != 0 {
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
			s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
			return
		}
	}
	if err := s.tri.DismissSuggestion(r.Context(), actorOf(r), r.PathValue("project"),
		r.PathValue("id"), body.Note, triage.DismissOptions{Mode: body.Mode, RunID: body.RunID, Until: body.Until}); err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleQueueReopen serves POST /triage/queue/{id}/reopen: a dismissed
// row flips back open (the quiet counter's history stays on the row);
// a this-run hide clears with the same verb.
func (s *Server) handleQueueReopen(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Note string `json:"note"`
	}
	if r.ContentLength != 0 {
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
			s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
			return
		}
	}
	sg, err := s.tri.ReopenSuggestion(r.Context(), actorOf(r), r.PathValue("project"),
		r.PathValue("id"), body.Note)
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": sg})
}

// handleQueuePatch serves PATCH /triage/queue/{id}: the row's own edit
// (fix-suggestion-lifecycle S4). Body: {title?, draftPattern?{message,
// trace}, note?, pinned?}; an absent field keeps its value, the empty
// draft pair clears the draft. Only live (open|dismissed) rows edit.
func (s *Server) handleQueuePatch(w http.ResponseWriter, r *http.Request) {
	var body triage.SuggestionPatch
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	sg, err := s.tri.PatchSuggestion(r.Context(), actorOf(r), r.PathValue("project"),
		r.PathValue("id"), body)
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": sg})
}

// handleDefectFingerprints serves GET /defects/{id}/fingerprints: the
// Signature tab's shape surface: the defect's OWN stored fingerprint
// (tier 2's key) plus every registry claim (tier 1b), newest first.
func (s *Server) handleDefectFingerprints(w http.ResponseWriter, r *http.Request) {
	claims, err := s.tri.ListFingerprintClaims(r.Context(), r.PathValue("project"), r.PathValue("id"))
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": claims})
}

// handleDefectFingerprintDelete serves DELETE
// /defects/{id}/fingerprints/{fingerprint}: the SPLIT. The claim dies,
// the shape's occurrences on this defect re-enter triage, a future
// failure re-mints the question.
func (s *Server) handleDefectFingerprintDelete(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Note string `json:"note"`
	}
	if r.ContentLength != 0 {
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
			s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
			return
		}
	}
	out, err := s.tri.RemoveFingerprintClaim(r.Context(), actorOf(r), r.PathValue("project"),
		r.PathValue("id"), r.URL.Query().Get("fp_type"), r.PathValue("fingerprint"), body.Note)
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": out})
}

func (s *Server) handleQueueBulk(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Ids      []string `json:"ids"`
		Action   string   `json:"action"`
		Category string   `json:"category"`
		Note     string   `json:"note"`
		Mode     string   `json:"mode"`
		RunID    string   `json:"runId"`
		Until    *int64   `json:"until"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	confirmed, dismissed, failed, err := s.tri.BulkSuggestions(r.Context(), actorOf(r),
		r.PathValue("project"), body.Action, body.Category, body.Note, body.Ids,
		triage.DismissOptions{Mode: body.Mode, RunID: body.RunID, Until: body.Until})
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": map[string]any{
		"confirmed": confirmed, "dismissed": dismissed, "failed": failed}})
}

// --- defects --------------------------------------------------------------------

func (s *Server) handleDefectsList(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, offset := pageOpts(q.Get("limit"), q.Get("offset"))
	// ?filter= speaks the defect field registry (fix-defects-surfaces
	// task 1): compiled HERE (triage cannot import query — the
	// query → ingest → triage cycle) and handed over as a finished
	// fragment. Bad filters 400 with the parser's guidance verbatim.
	filterFrag, filterArgs, aerr := query.CompileDefectFilter(q.Get("filter"))
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	items, total, err := s.tri.ListDefects(r.Context(), r.PathValue("project"),
		q.Get("state"), q.Get("category"), q.Get("q"), q.Get("case"), q.Get("result"), limit, offset,
		filterFrag, filterArgs)
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{
		"data": items, "page": map[string]any{"limit": limit, "offset": offset, "total": total},
	})
}

func (s *Server) handleDefectGet(w http.ResponseWriter, r *http.Request) {
	d, links, scopes, occs, mutes, err := s.tri.GetDefect(r.Context(),
		r.PathValue("project"), r.PathValue("id"))
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	if links == nil {
		links = []*triage.DefectLinkView{}
	}
	if scopes == nil {
		scopes = []*triage.DefectScope{}
	}
	if occs == nil {
		occs = []triage.Occurrence{}
	}
	if mutes == nil {
		mutes = []*triage.Mute{}
	}
	// The defect's effective resolution policy + provenance (the defect
	// view's badge; add-resolution-policies) rides the detail, and so does
	// the root-cause group (add-triage-fingerprint-scope addendum 2): the
	// open defects sharing this defect's bottom-anchored root-cause
	// signature — the signature card's fast-merge feed.
	eff, err := s.tri.EffectiveResolutionPolicy(r.Context(), r.PathValue("project"), r.PathValue("id"))
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	rcg, err := s.tri.RootCauseGroup(r.Context(), r.PathValue("project"), r.PathValue("id"))
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	// The effective signature anchor (v2 review ledgered minor): which
	// trace window is the matching key, resolved for THIS defect's
	// status — the Signature tab tags its windows from it instead of
	// hard-coding [matching key] on the entry window. And the pattern
	// re-triage pass's live progress (fix-defect-runs-parity): the
	// pattern editor's progress surface reads it off the detail.
	status := ""
	if d.Signature != nil {
		status = d.Signature.Status
	}
	project, id := r.PathValue("project"), r.PathValue("id")
	retriage, rerr := s.tri.ReTriageStatusOf(r.Context(), project, id)
	if rerr != nil {
		s.writeErr(w, asAPIErr(rerr))
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": map[string]any{
		"defect": d, "links": links, "scopes": scopes, "occurrences": occs, "mutes": mutes,
		"resolutionPolicy": eff, "rootCauseGroup": rcg,
		"retriage":        retriage,
		"signatureAnchor": s.tri.SignatureAnchorFor(r.Context(), project, status)}})
}

func (s *Server) handleDefectCreate(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Title       string   `json:"title"`
		Category    string   `json:"category"`
		Fingerprint string   `json:"fingerprint"`
		Cases       []string `json:"cases"`
		Scopes      []string `json:"scopes"`
		Note        string   `json:"note"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	d, err := s.tri.CreateDefect(r.Context(), actorOf(r), r.PathValue("project"), body.Title,
		body.Category, body.Fingerprint, body.Cases, body.Scopes, body.Note)
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	writeJSONRaw(w, http.StatusCreated, map[string]any{"data": d})
}

func (s *Server) handleDefectTransition(w http.ResponseWriter, r *http.Request) {
	var body struct {
		To   string `json:"to"`
		Note string `json:"note"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	d, err := s.tri.Transition(r.Context(), actorOf(r), r.PathValue("project"),
		r.PathValue("id"), body.To, body.Note)
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": d})
}

func (s *Server) handleDefectsBulk(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Ids      []string `json:"ids"`
		Action   string   `json:"action"`
		To       string   `json:"to"`
		Category string   `json:"category"`
		Note     string   `json:"note"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	applied, failed, err := s.tri.BulkDefects(r.Context(), actorOf(r), r.PathValue("project"),
		body.Action, body.To, body.Category, body.Note, body.Ids)
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": map[string]any{
		"applied": applied, "failed": failed}})
}

func (s *Server) handleDefectLinkAdd(w http.ResponseWriter, r *http.Request) {
	var body struct {
		CaseIds []string `json:"caseIds"`
		CaseID  string   `json:"caseId"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	if len(body.CaseIds) == 0 && body.CaseID != "" {
		body.CaseIds = []string{body.CaseID}
	}
	project, id := r.PathValue("project"), r.PathValue("id")
	for _, c := range body.CaseIds {
		if err := s.tri.AddLink(r.Context(), actorOf(r), project, id, c); err != nil {
			s.writeErr(w, asAPIErr(err))
			return
		}
	}
	d, _, _, _, _, err := s.tri.GetDefect(r.Context(), project, id)
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": d})
}

func (s *Server) handleDefectLinkDelete(w http.ResponseWriter, r *http.Request) {
	if err := s.tri.RemoveLink(r.Context(), actorOf(r), r.PathValue("project"),
		r.PathValue("id"), r.PathValue("case")); err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleDefectScopeAdd(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Type  string `json:"type"`
		Value string `json:"value"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	if err := s.tri.AddScope(r.Context(), actorOf(r), r.PathValue("project"),
		r.PathValue("id"), body.Type, body.Value); err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleDefectScopeDelete(w http.ResponseWriter, r *http.Request) {
	if err := s.tri.RemoveScope(r.Context(), actorOf(r), r.PathValue("project"),
		r.PathValue("id"), r.PathValue("sid")); err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- pattern overrides (add-triage-signature-ux) -------------------------

// handleDefectPatternPut saves a human pattern override: the regex pair
// REPLACES the defect's computed fingerprint, occurrences re-match
// (split off the ones it no longer claims), the abandoned fingerprint
// stays unclaimed. Body: {message?, trace?, note?} - either regex may be
// empty (wildcard), not both.
func (s *Server) handleDefectPatternPut(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Message string `json:"message"`
		Trace   string `json:"trace"`
		Note    string `json:"note"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	out, err := s.tri.SavePatternOverride(r.Context(), actorOf(r), r.PathValue("project"),
		r.PathValue("id"), body.Message, body.Trace, body.Note)
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": out})
}

// handleDefectPatternDelete restores computed fingerprint matching (the
// override is cleared; detached occurrences are never silently merged
// back - humans merge).
func (s *Server) handleDefectPatternDelete(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Note string `json:"note"`
	}
	if r.ContentLength != 0 {
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
			s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
			return
		}
	}
	d, err := s.tri.ClearPatternOverride(r.Context(), actorOf(r), r.PathValue("project"),
		r.PathValue("id"), body.Note)
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": d})
}

// --- resolution policies (add-resolution-policies) -------------------------

// decodeResolutionPolicyBody reads a policy body: a strict
// {mode?, n?, withinDays?, note?} object (unknown keys refuse - the
// honest 400 names the vocabulary).
func decodeResolutionPolicyBody(raw []byte) (triage.ResolutionPolicy, string, *ingest.APIError) {
	var probe struct {
		Mode       *string `json:"mode"`
		N          *int    `json:"n"`
		WithinDays *int    `json:"withinDays"`
		Note       string  `json:"note"`
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&probe); err != nil {
		return triage.ResolutionPolicy{}, "", &ingest.APIError{Status: 400, Code: "bad-resolution-policy",
			Message: fmt.Sprintf("policy must be an object with mode | n | withinDays (%s)", err.Error())}
	}
	p := triage.ResolutionPolicy{N: probe.N, WithinDays: probe.WithinDays}
	if probe.Mode != nil {
		p.Mode = *probe.Mode
	}
	return p, probe.Note, nil
}

// handleResolutionPolicyGet answers the project's effective policy with
// per-field provenance (the defect view's badge and the settings
// surface's chain both read this). Unknown projects 404 like every
// sibling settings surface (not an existence oracle).
func (s *Server) handleResolutionPolicyGet(w http.ResponseWriter, r *http.Request) {
	project := r.PathValue("project")
	var one int
	if err := s.db.Read.QueryRowContext(r.Context(), s.db.Rebind(
		`SELECT 1 FROM projects WHERE id = ?`), project).Scan(&one); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			s.writeJSON(w, http.StatusNotFound, &ingest.APIError{Status: 404, Code: "project-not-found",
				Message: "no such project: " + project})
			return
		}
		s.writeErr(w, asAPIErr(err))
		return
	}
	defect := r.URL.Query().Get("defect")
	eff, err := s.tri.EffectiveResolutionPolicy(r.Context(), project, defect)
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": eff})
}

// handleDefectResolutionPolicyPut sets one defect's override. The
// ownership check runs FIRST: a foreign or unknown defect id answers
// 404 before any body-shape opinion (the foreign-id matrix law - no
// route behavior leaks on ids this project does not own).
func (s *Server) handleDefectResolutionPolicyPut(w http.ResponseWriter, r *http.Request) {
	project, id := r.PathValue("project"), r.PathValue("id")
	if _, _, _, _, _, err := s.tri.GetDefect(r.Context(), project, id); err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	body, aerr := readBody(w, r)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	p, note, aerr := decodeResolutionPolicyBody(body)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	d, err := s.tri.SetDefectResolutionPolicy(r.Context(), actorOf(r), project, id, p, note)
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: actorOf(r), Action: "defect.resolution.set", Target: "defect:" + id,
		After: p, SourceIP: s.clientIP(r),
	})
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": d})
}

// handleDefectResolutionPolicyDelete clears the override (inherit
// resumes). Ownership first, same as the PUT (404 before body shape).
func (s *Server) handleDefectResolutionPolicyDelete(w http.ResponseWriter, r *http.Request) {
	project, id := r.PathValue("project"), r.PathValue("id")
	if _, _, _, _, _, err := s.tri.GetDefect(r.Context(), project, id); err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	var note string
	if r.ContentLength != 0 {
		body, aerr := readBody(w, r)
		if aerr != nil {
			s.writeErr(w, aerr)
			return
		}
		_, note, aerr = decodeResolutionPolicyBody(body)
		if aerr != nil {
			s.writeErr(w, aerr)
			return
		}
	}
	d, err := s.tri.ClearDefectResolutionPolicy(r.Context(), actorOf(r), project, id, note)
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: actorOf(r), Action: "defect.resolution.clear", Target: "defect:" + id,
		SourceIP: s.clientIP(r),
	})
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": d})
}

// handleGlobalResolutionPolicyGet reads the global plane's stored policy
// (404-shaped absence carries the default - the settings-surface
// distinction between unset and default).
func (s *Server) handleGlobalResolutionPolicyGet(w http.ResponseWriter, r *http.Request) {
	// INSTANCE-PLANE LAW (fix-round MUST-1): the global policy is the
	// inheritance root for every org's defects — instance settings
	// family, gated for org-stamped callers (the project/defect planes
	// below stay org/project-scoped as they are).
	if !s.instancePlaneGate(w, r, "triage resolution policy") {
		return
	}
	p, set, err := s.tri.GlobalResolutionPolicy(r.Context())
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": map[string]any{
		"set": set, "policy": p, "default": triage.DefaultResolutionPolicy(),
	}})
}

// handleGlobalResolutionPolicyPut validates and upserts the global
// policy.
func (s *Server) handleGlobalResolutionPolicyPut(w http.ResponseWriter, r *http.Request) {
	// INSTANCE-PLANE LAW, before the body parses (fix-round MUST-1).
	if !s.instancePlaneGate(w, r, "triage resolution policy") {
		return
	}
	body, aerr := readBody(w, r)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	p, _, aerr := decodeResolutionPolicyBody(body)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	stored, err := s.tri.SetGlobalResolutionPolicy(r.Context(), actorOf(r), p)
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: actorOf(r), Action: "settings.set", Target: "triage.resolution",
		After: stored, SourceIP: s.clientIP(r),
	})
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": stored})
}

// readBody reads one bounded JSON body (policy bodies are tiny).
func readBody(w http.ResponseWriter, r *http.Request) ([]byte, *ingest.APIError) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		return nil, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()}
	}
	return body, nil
}

// --- mutes ----------------------------------------------------------------------

func (s *Server) handleMutesList(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, offset := pageOpts(q.Get("limit"), q.Get("offset"))
	items, total, err := s.tri.ListMutes(r.Context(), r.PathValue("project"), q.Get("case"),
		q.Get("all") != "1", limit, offset)
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	if items == nil {
		items = []*triage.Mute{}
	}
	// Triage-owned endpoint the UI joins case views on: the case view's
	// `muted` bool (query layer) stays zero-coupling; reason/until/defect
	// live here (documented decision - see triage doc.go).
	writeJSONRaw(w, http.StatusOK, map[string]any{
		"data": items, "page": map[string]any{"limit": limit, "offset": offset, "total": total}})
}

func (s *Server) handleMutesCreate(w http.ResponseWriter, r *http.Request) {
	var body struct {
		CaseIds  []string `json:"caseIds"`
		CaseID   string   `json:"caseId"`
		Reason   string   `json:"reason"`
		Scope    string   `json:"scope"`
		Until    *int64   `json:"until"`
		DefectID string   `json:"defectId"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	if len(body.CaseIds) == 0 && body.CaseID != "" {
		body.CaseIds = []string{body.CaseID}
	}
	created, err := s.tri.CreateMute(r.Context(), actorOf(r), r.PathValue("project"),
		body.Reason, body.Scope, body.Until, body.CaseIds, body.DefectID)
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	writeJSONRaw(w, http.StatusCreated, map[string]any{"data": created})
}

func (s *Server) handleMutesLift(w http.ResponseWriter, r *http.Request) {
	if err := s.tri.LiftMute(r.Context(), actorOf(r), r.PathValue("project"), r.PathValue("id")); err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleMuteActivity serves GET /mutes/{id}/activity: the mute's
// action feed on the same ActivityEntry shape (V2-B3, Q8) — while a
// mute lives its row IS the record, so the feed serves the created
// event; a lifted mute is gone (404, like every deleted subject).
func (s *Server) handleMuteActivity(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, offset := pageOpts(q.Get("limit"), q.Get("offset"))
	items, total, err := s.tri.MuteActivity(r.Context(), r.PathValue("project"),
		r.PathValue("id"), limit, offset)
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{
		"data": items, "page": map[string]any{"limit": limit, "offset": offset, "total": total}})
}

// --- prefill links ----------------------------------------------------------------

func (s *Server) handleLinksList(w http.ResponseWriter, r *http.Request) {
	tpls := s.linkTemplates()
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": tpls})
}

func (s *Server) handlePrefill(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("template")
	if name == "" {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "template-required",
			Message: "the template parameter names the links.yaml entry to render"})
		return
	}
	var tpl *triage.LinkTemplate
	for _, t := range s.linkTemplates() {
		if t.Name == name {
			tt := t
			tpl = &tt
			break
		}
	}
	if tpl == nil {
		s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "template-not-found",
			Message: "no link template named " + name})
		return
	}
	ns, aerr := s.prefillNS(r)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	if tpl.Scope == "defect" && ns.Defect == nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "defect-required",
			Message: "template " + name + " has defect scope; pass ?defect=<id>"})
		return
	}
	title, body, url, _ := tpl.Render(*ns)
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": map[string]any{
		"name": tpl.Name, "url": url, "title": title, "body": body}})
}

// prefillNS assembles the substitution namespaces from the case's latest
// result (default) or ?testRun=, plus the optional ?defect=.
func (s *Server) prefillNS(r *http.Request) (*triage.RenderNS, *ingest.APIError) {
	project, caseID := r.PathValue("project"), r.PathValue("case")
	ctx := r.Context()

	var ns triage.RenderNS
	// The case itself: 404 only when the case does not exist. A case whose
	// results were pruned/retention-swept still renders - empty fields and
	// raw placeholders, never a 404.
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT full_name, name, COALESCE(stable_key,'') FROM test_cases WHERE id = ? AND project_id = ? AND hidden = 0`),
		caseID, project).Scan(&ns.Test.FullName, &ns.Test.Name, &ns.Test.StableKey)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, &ingest.APIError{Status: 404, Code: "case-not-found", Message: "no such case: " + caseID}
	}
	if err != nil {
		return nil, asAPIErr(err)
	}
	// Latest retained result (retry-aware: is_latest=1); absent → zero
	// fields - the render proceeds on the case alone.
	var resultID, status, message, resultTestRun string
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT r.id, r.status, r.message, r.testrun_id FROM test_results r
			 WHERE r.case_id = ? AND r.is_latest = 1 AND r.hidden = 0
				 AND NOT EXISTS (SELECT 1 FROM testruns lh WHERE lh.id = r.testrun_id AND lh.hidden = 1)
			 ORDER BY COALESCE(r.created_at, 0) DESC LIMIT 1`),
		caseID).Scan(&resultID, &status, &message, &resultTestRun); err == nil {
		_ = resultID // namespaces only need status/message here
		ns.Test.Status, ns.Test.Message = status, message
	} else if !errors.Is(err, sql.ErrNoRows) {
		return nil, asAPIErr(err)
	}
	// An explicit ?testRun= wins over the result's own testRun.
	testRunID := r.URL.Query().Get("testrun")
	if testRunID == "" {
		testRunID = resultTestRun
	}
	if testRunID != "" {
		l := struct {
			ID          string
			URL         string
			ExternalRef string
			Title       string
		}{ID: testRunID, URL: s.testRunURL(testRunID)}
		// The explicit ?testrun= is CALLER-SUPPLIED: bind it to the route's
		// project (run-4 fix - a foreign project's run used to render its
		// title/external_ref/properties here). A non-matching run answers
		// exactly like a missing one: ErrNoRows leaves the minimal shape
		// (id/url only), mirroring the case/defect lookups in this handler.
		_ = s.db.Read.QueryRowContext(ctx, s.db.Rebind(
			`SELECT COALESCE(external_ref,''), COALESCE(title,'') FROM testruns WHERE id = ? AND project_id = ? AND hidden = 0`),
			testRunID, project).Scan(&l.ExternalRef, &l.Title)
		ns.TestRun = &l
		ns.Props = triage.TestRunPropsIn(ctx, s.db.Read, s.db.Rebind, testRunID, project)
	}
	if d := r.URL.Query().Get("defect"); d != "" {
		def, _, _, _, _, derr := s.tri.GetDefect(ctx, project, d)
		if derr != nil {
			return nil, asAPIErr(derr)
		}
		dd := struct {
			ID          string
			Title       string
			Category    string
			State       string
			Fingerprint string
		}{ID: def.ID, Title: def.Title, Category: def.Category, State: def.State, Fingerprint: def.Fingerprint}
		ns.Defect = &dd
	}
	return &ns, nil
}

func (s *Server) testRunURL(id string) string {
	base := s.cfg.BaseURL
	for len(base) > 0 && base[len(base)-1] == '/' {
		base = base[:len(base)-1]
	}
	return base + "/testruns/" + id
}

// --- helpers -----------------------------------------------------------------------

func pageOpts(limitRaw, offsetRaw string) (int, int) {
	limit, offset := 50, 0
	if n, err := strconv.Atoi(limitRaw); err == nil && n > 0 && n <= 200 {
		limit = n
	}
	if n, err := strconv.Atoi(offsetRaw); err == nil && n > 0 {
		offset = n
	}
	return limit, offset
}

func asAPIErr(err error) *ingest.APIError {
	var e *ingest.APIError
	if errors.As(err, &e) {
		return e
	}
	return &ingest.APIError{Status: 500, Code: "internal", Message: err.Error()}
}
