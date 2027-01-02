package server

// The S0 defect-view handlers (openspec add-defect-view-refactoring):
// thin adapters over internal/triage's defect views and mutations —
// paged occurrences, the run timeline (single + batched sparkline
// source), the activity feed, the inline PATCH, the atomic merge, and
// the defect-compare star pairing. Scope enforcement lives in the auth
// middleware route table (defects:read / defects:write / mutes:write —
// content-plane scopes), mirroring every sibling triage route.

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/triage"
)

// --- occurrences (paged, keyset) ----------------------------------------------

// handleDefectOccurrences serves GET /defects/{id}/occurrences:
// ?cursor= (keyset), ?limit= (default 50, cap 200), ?order=asc|desc
// (default desc = newest first), ?scope=occurrences|runs (default
// occurrences = the defect's own rows; runs = the runs tab's universe:
// linked ∪ affected cases × their latest attempt per run, each row
// with the honest match state, full names and the attempt set — the
// owner round 2026-11-10; order= applies to the occurrence walk only).
func (s *Server) handleDefectOccurrences(w http.ResponseWriter, r *http.Request) {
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
	page, err := s.tri.ListDefectOccurrences(r.Context(), r.PathValue("project"),
		r.PathValue("id"), scope, order, q.Get("cursor"), limit)
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	next := ""
	if page.Cursor != "" {
		v := r.URL.Query()
		v.Set("cursor", page.Cursor)
		if order != "" && order != "desc" {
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

// --- timeline (single + batched) --------------------------------------------------

// handleDefectTimeline serves GET /defects/{id}/timeline?runs=N
// (default 30, cap 100): the detail's strip-chart ticks, newest first.
func (s *Server) handleDefectTimeline(w http.ResponseWriter, r *http.Request) {
	runs := timelineRunsOpt(w, r)
	if runs < 0 {
		return
	}
	ticks, err := s.tri.DefectTimeline(r.Context(), r.PathValue("project"),
		r.PathValue("id"), runs)
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	if ticks == nil {
		ticks = []triage.TimelineTick{}
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": ticks})
}

// handleDefectsTimelineBatch serves GET /defects/timeline?ids=a,b&runs=N:
// the registry sparkline source — up to 50 defect ids, each with its
// last N ticks. Unknown/invisible ids are simply absent from the map (a
// sparkline degrades; a batch read is no existence oracle).
func (s *Server) handleDefectsTimelineBatch(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	ids := splitComma(q.Get("ids"))
	if len(ids) == 0 {
		s.writeJSON(w, http.StatusBadRequest, &ingest.APIError{Status: 400, Code: "ids-required",
			Message: "the ids parameter names the defects to timeline (comma-separated, cap 50)"})
		return
	}
	runs := timelineRunsOpt(w, r)
	if runs < 0 {
		return
	}
	batch, err := s.tri.DefectTimelinesBatch(r.Context(), r.PathValue("project"), ids, runs)
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": batch})
}

// timelineRunsOpt reads ?runs= (default 30, cap 100); -1 means the
// handler already wrote its 400.
func timelineRunsOpt(w http.ResponseWriter, r *http.Request) int {
	runs := 30
	if v := r.URL.Query().Get("runs"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			writeAPIErr(w, http.StatusBadRequest, "bad-runs",
				"invalid runs "+strconv.Quote(v)+" (want a positive integer)")
			return -1
		}
		runs = n
	}
	return runs
}

// writeAPIErr is the views' small stand-in for s.writeJSON on
// receiverless helpers (the APIError body, encoded bare - the same
// shape s.writeJSON serves for handler errors).
func writeAPIErr(w http.ResponseWriter, status int, code, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(&ingest.APIError{Status: status, Code: code, Message: msg})
}

func splitComma(s string) []string {
	var out []string
	for _, part := range splitAll(s) {
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

func splitAll(s string) []string {
	if s == "" {
		return nil
	}
	var out []string
	start := 0
	for i := 0; i <= len(s); i++ {
		if i == len(s) || s[i] == ',' {
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	return out
}

// --- activity ----------------------------------------------------------------------

// handleDefectActivity serves GET /defects/{id}/activity: the triage
// action log, newest first, offset-paged like the queue.
func (s *Server) handleDefectActivity(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, offset := pageOpts(q.Get("limit"), q.Get("offset"))
	items, total, err := s.tri.DefectActivity(r.Context(), r.PathValue("project"),
		r.PathValue("id"), limit, offset)
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{
		"data": items, "page": map[string]any{"limit": limit, "offset": offset, "total": total}})
}

// --- PATCH (inline edit) --------------------------------------------------------------

// handleDefectPatch serves PATCH /defects/{id} {title?, category?, note?}:
// the inline rename/re-categorize (design §1.3 #20). Ownership first —
// the same 404-before-body-shape law the resolution-policy PUT carries.
func (s *Server) handleDefectPatch(w http.ResponseWriter, r *http.Request) {
	project, id := r.PathValue("project"), r.PathValue("id")
	if _, _, _, _, _, err := s.tri.GetDefect(r.Context(), project, id); err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	var body struct {
		Title    *string `json:"title"`
		Category *string `json:"category"`
		Note     string  `json:"note"`
	}
	if r.ContentLength != 0 {
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
			s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
			return
		}
	}
	d, err := s.tri.UpdateDefect(r.Context(), actorOf(r), project, id, body.Title, body.Category, body.Note)
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	// No route-level audit row here: UpdateDefect's service-layer
	// auditf already writes defect.update to the SAME AuditWriter
	// (server wires s.tri.Audit onto it) - the route copy double-wrote
	// every PATCH (fix-round finding 7; merge's pattern: service wins).
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": d})
}

// --- the atomic merge ------------------------------------------------------------------

// handleDefectMerge serves POST /defects/{id}/merge {into, invalidate?, note?}:
// the source is the path id, the survivor is `into`. One transaction:
// broaden target → void source → optional retire (design §1.3 #16).
func (s *Server) handleDefectMerge(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Into       string `json:"into"`
		Invalidate bool   `json:"invalidate"`
		Note       string `json:"note"`
	}
	if r.ContentLength != 0 {
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
			s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
			return
		}
	}
	out, err := s.tri.MergeDefects(r.Context(), actorOf(r), r.PathValue("project"),
		r.PathValue("id"), body.Into, body.Note, body.Invalidate)
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": out})
}

// --- pattern preview (read-only, the "Check on server" layer) -----------------------

// handleDefectPatternPreview serves POST /defects/{id}/pattern/preview
// {message?, trace?}: compiles the candidate pair with the save's own
// engine and evaluates it WITHOUT WRITING against the defect's own
// occurrences (would-detach), open suggestions (would-absorb) and the
// other-defect failures of the last 20 runs (would-also-match + the
// owning-defect count). Ownership first — the 404-before-body-shape
// law every defect mutation carries (the boundary sweeps probe this
// route with empty bodies; the gate must answer before any decode).
func (s *Server) handleDefectPatternPreview(w http.ResponseWriter, r *http.Request) {
	project, id := r.PathValue("project"), r.PathValue("id")
	if _, _, _, _, _, err := s.tri.GetDefect(r.Context(), project, id); err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	var body struct {
		Message string `json:"message"`
		Trace   string `json:"trace"`
	}
	if r.ContentLength != 0 {
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
			s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
			return
		}
	}
	out, err := s.tri.PatternPreview(r.Context(), project, id, body.Message, body.Trace)
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": out})
}

// --- case-runs (the grouped compare rail, B3) ---------------------------------------

// handleDefectCaseRuns serves GET /defects/{id}/case-runs?runs=&base=&cursor=&limit=:
// linked+affected cases × their results in the last N runs that executed
// them, the match flag, body digests for matches, the delta envelope
// over the whole set, keyset paging by (caseName, caseId).
func (s *Server) handleDefectCaseRuns(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	runs := timelineRunsOpt(w, r)
	if runs < 0 {
		return
	}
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
	res, err := s.tri.DefectCaseRuns(r.Context(), r.PathValue("project"), r.PathValue("id"),
		runs, q.Get("base"), q.Get("cursor"), limit)
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	next := ""
	if res.NextCursor != "" {
		v := r.URL.Query()
		v.Set("cursor", res.NextCursor)
		if res.BaseRID != "" {
			// Cursor pin: page 2+ digests against the SAME base even if new
			// occurrences land mid-walk (the compare law).
			v.Set("base", res.BaseRID)
		}
		next = r.URL.Path + "?" + v.Encode()
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{
		"data":  res.Items,
		"delta": res.Delta,
		"base": map[string]any{
			"rid": res.BaseRID, "resolved": res.BaseResolved,
			"testrunId": res.BaseTestRunID, "runTitle": res.BaseRunTitle, "at": res.BaseAt,
			"status": res.BaseStatus, "caseId": res.BaseCaseID, "caseName": res.BaseCaseName,
		},
		"page":  map[string]any{"limit": res.Limit, "total": res.Total},
		"links": map[string]any{"next": next},
	})
}

// --- defect compare (the star pairing) ----------------------------------------------------

// handleDefectCompare serves GET /defects/{id}/compare?base=<rid>&
// order=asc|desc&scope=all|case|branch&cursor=&limit=. The envelope
// carries the delta over the WHOLE filtered set, the resolved base and
// the keyset next link.
func (s *Server) handleDefectCompare(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	order, scope := q.Get("order"), q.Get("scope")
	if order != "" && order != "asc" && order != "desc" {
		s.writeJSON(w, http.StatusBadRequest, &ingest.APIError{Status: 400, Code: "bad-order",
			Message: "order must be asc or desc, got " + strconv.Quote(order)})
		return
	}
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
	res, err := s.tri.DefectCompare(r.Context(), r.PathValue("project"), r.PathValue("id"),
		triage.DefectCompareOpts{Base: q.Get("base"), Order: order, Scope: scope,
			Cursor: q.Get("cursor"), Limit: limit})
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	next := ""
	if res.NextCursor != "" {
		v := r.URL.Query()
		v.Set("cursor", res.NextCursor)
		if res.BaseRID != "" {
			// Cursor pin: page 2+ re-pairs against the SAME base even if
			// new occurrences land mid-walk (the run-compare law).
			v.Set("base", res.BaseRID)
		}
		next = r.URL.Path + "?" + v.Encode()
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{
		"data":  res.Items,
		"delta": res.Delta,
		"base":  map[string]any{"rid": res.BaseRID, "resolved": res.BaseResolved},
		"page":  map[string]any{"limit": res.Limit, "total": res.Total},
		"links": map[string]any{"next": next},
	})
}
