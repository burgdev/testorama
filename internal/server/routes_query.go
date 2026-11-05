// Query API routes (spec 04) — registered by Server.routesQuery; handlers
// are thin adapters over internal/query.
package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/query"
)

func (s *Server) routesQuery(m *http.ServeMux) {
	// Standing-filter visibility (add-user-management slice 3): the
	// principal-aware boundary resolver feeding the query plane's WHERE
	// seam. Registered once here (routes() runs exactly once per server;
	// the triage plane wires the same resolver in routesTriage). The nil
	// guard keeps hand-built test servers (bare mux, no query service)
	// wiring-safe.
	if s.q != nil {
		s.q.Standing = s.standingResolver()
	}
	m.HandleFunc("GET /api/v1/projects", s.handleProjectsList)
	m.HandleFunc("GET /api/v1/projects/{project}/testruns", s.handleTestRunsList)
	m.HandleFunc("GET /api/v1/projects/{project}/testruns/{testRun}", s.handleTestRunDetail)
	m.HandleFunc("GET /api/v1/projects/{project}/testruns/{testRun}/results", s.handleTestRunResults)
	m.HandleFunc("GET /api/v1/projects/{project}/testruns/{testRun}/results/tree", s.handleResultsTree)
	// The tree's grouped-by tabs, settings-derived (add-grouping-settings):
	// the web's single source for the hierarchy tab list.
	m.HandleFunc("GET /api/v1/projects/{project}/results/groupings", s.handleResultsGroupings)
	m.HandleFunc("GET /api/v1/projects/{project}/testcases", s.handleCasesList)
	m.HandleFunc("GET /api/v1/projects/{project}/testcases/{case}/results", s.handleCaseHistory)
	m.HandleFunc("GET /api/v1/projects/{project}/properties", s.handleProperties)
	m.HandleFunc("GET /api/v1/projects/{project}/facets", s.handleFacets)
	m.HandleFunc("GET /api/v1/query/suggest", s.handleSuggest)
	m.HandleFunc("GET /api/v1/projects/{project}/filters", s.handleFiltersList)
	m.HandleFunc("POST /api/v1/projects/{project}/filters", s.handleFilterCreate)
	m.HandleFunc("GET /api/v1/projects/{project}/filters/{id}", s.handleFilterGet)
	m.HandleFunc("PUT /api/v1/projects/{project}/filters/{id}", s.handleFilterUpdate)
	m.HandleFunc("DELETE /api/v1/projects/{project}/filters/{id}", s.handleFilterDelete)
	m.HandleFunc("GET /api/v1/exports/{id}", s.handleExportStatus)
	m.HandleFunc("GET /api/v1/exports/{id}/download", s.handleExportDownload)
}

// --- shared param parsing ------------------------------------------------------

// parseListOpts reads the shared list params (limit/offset/order/after/
// filter/group_by/top/format/start range) with the spec-04 guards.
func parseListOpts(r *http.Request) (query.ListOpts, *ingest.APIError) {
	q := r.URL.Query()
	o := query.ListOpts{
		Filter:    q.Get("filter"),
		After:     q.Get("after"),
		GroupBy:   q.Get("group_by"),
		Format:    strings.ToLower(q.Get("format")),
		StartFrom: q.Get("start_from"),
		StartTo:   q.Get("start_to"),
		Order:     q["order"],
	}
	limit := query.DefaultLimit
	if v := q.Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			return o, &ingest.APIError{Status: 400, Code: "bad-limit",
				Message: fmt.Sprintf("invalid limit %q (want a positive integer)", v)}
		}
		if n > query.MaxLimit {
			n = query.MaxLimit
		}
		limit = n
	}
	offset := 0
	if v := q.Get("offset"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return o, &ingest.APIError{Status: 400, Code: "bad-offset",
				Message: fmt.Sprintf("invalid offset %q (want a non-negative integer)", v)}
		}
		offset = n
	}
	if v := q.Get("top"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			return o, &ingest.APIError{Status: 400, Code: "bad-top",
				Message: fmt.Sprintf("invalid top %q (want a positive integer)", v)}
		}
		o.Top = n
	}
	o.Limit, o.Offset = limit, offset
	return o, nil
}

// nextLink rebuilds the request URL with the keyset cursor (offset dropped).
func nextLink(r *http.Request, after string) string {
	v := r.URL.Query()
	v.Del("offset")
	v.Set("after", after)
	return r.URL.Path + "?" + v.Encode()
}

func writeListMeta(w http.ResponseWriter, r *http.Request, items any, total int64, limit, offset int, after string) {
	next := ""
	if after != "" {
		next = nextLink(r, after)
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{
		"data":  items,
		"page":  map[string]any{"limit": limit, "offset": offset, "total": total},
		"links": map[string]any{"next": next},
	})
}

func writeJSONRaw(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// quoteETag wraps a bare marker in DQUOTEs — entity-tags are opaque-tags
// and MUST be quoted on the wire (RFC 7232 §2.3).
func quoteETag(v string) string { return `"` + v + `"` }

// writeListEnvelope is writeListMeta plus the visibility hint: when a
// standing-filter boundary shaped this response the envelope says so
// (visibility_active) — the UI's "filtered by your groups' visibility"
// badge, honest totals included (they are computed post-AND).
func (s *Server) writeListEnvelope(w http.ResponseWriter, r *http.Request, project string,
	items any, total int64, limit, offset int, after string) {
	next := ""
	if after != "" {
		next = nextLink(r, after)
	}
	page := map[string]any{"limit": limit, "offset": offset, "total": total}
	if s.visibilityActive(r.Context(), project) {
		page["visibility_active"] = true
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{
		"data":  items,
		"page":  page,
		"links": map[string]any{"next": next},
	})
}

// writeJSONRaw writes a JSON response body.

// etagMatch compares a client-supplied candidate (?since= or If-None-Match)
// against the current etag. Accepts the quoted form, weak prefixes
// (W/"…"), comma-separated lists, and `*` (RFC 7232 §3.2); bare values
// still match for ?since= clients passing the ETag verbatim.
func etagMatch(candidate, etag string) bool {
	if candidate == "" || etag == "" {
		return false
	}
	for _, part := range strings.Split(candidate, ",") {
		t := strings.TrimSpace(part)
		t = strings.TrimPrefix(t, "W/")
		if t == "*" {
			return true
		}
		if len(t) >= 2 && t[0] == '"' && t[len(t)-1] == '"' {
			t = t[1 : len(t)-1]
		}
		if t == etag {
			return true
		}
	}
	return false
}

// --- projects -------------------------------------------------------------------

func (s *Server) handleProjectsList(w http.ResponseWriter, r *http.Request) {
	items, aerr := s.q.Projects(r.Context(), r.URL.Query().Get("q"))
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	// Display-only filter (the middleware owns enforcement): a
	// project-scoped key only sees its own projects in the listing.
	if p := auth.PrincipalFromContext(r.Context()); p != nil && !p.AllProjects() {
		allowed := map[string]bool{}
		for _, pr := range p.Projects {
			allowed[pr] = true
		}
		filtered := make([]query.ProjectItem, 0, len(items))
		for _, it := range items {
			if allowed[it.ID] {
				filtered = append(filtered, it)
			}
		}
		items = filtered
	}
	// Virtual projects (add-virtual-projects): entries for every virtual
	// project the principal can reach (≥1 member) — kind "virtual" with
	// the EFFECTIVE member count. Appended AFTER the display filter: the
	// virtual entries are reach-gated per principal already, and their
	// ids are never in the principal's project list to begin with. A
	// store failure must not 500 the REAL projects' listing — it is
	// logged and the virtual entries are omitted for this response.
	vitems, verr := s.virtualProjectItems(r.Context(), r.URL.Query().Get("q"))
	if verr != nil {
		s.log.Error("projects list: virtual entries omitted", "err", verr.Error())
	} else {
		items = append(items, vitems...)
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": items})
}

// --- testRuns ---------------------------------------------------------------------

func (s *Server) handleTestRunsList(w http.ResponseWriter, r *http.Request) {
	project := r.PathValue("project")
	o, aerr := parseListOpts(r)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	o.ShowHidden = s.showHidden(r, project)
	if o.Format == "csv" {
		s.exportOrStreamCSV(w, r, "testRuns-"+project+".csv", func(ctx context.Context, jw io.Writer) (int, *ingest.APIError) {
			return s.q.WriteTestRunsCSV(ctx, jw, project, o)
		}, func(ctx context.Context) (int64, *ingest.APIError) {
			return s.q.TestRunCount(ctx, project, o)
		})
		return
	}
	res, aerr := s.q.ListTestRuns(r.Context(), project, o)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	if res.Groups != nil {
		page := map[string]any{"limit": res.Limit, "total": res.Total}
		if s.visibilityActive(r.Context(), project) {
			page["visibility_active"] = true
		}
		writeJSONRaw(w, http.StatusOK, map[string]any{
			"data":    res.Groups,
			"page":    page,
			"groupBy": res.GroupKeys,
		})
		return
	}
	s.writeListEnvelope(w, r, project, res.Items, res.Total, res.Limit, res.Offset, res.NextAfter)
}

// showHidden resolves ?show=hidden for one project (openspec
// add-deletion-hiding): the maintainer-only view of hidden entities.
// The gate is the same marker the saved-filter/dashboards planes use
// (project-settings:write — the maintainer+admin bundles; global admins
// and none-mode carry it by construction). A viewer passing the param
// gets the ordinary view — ignored, never an error, the same posture as
// unknown query params.
func (s *Server) showHidden(r *http.Request, project string) bool {
	if r.URL.Query().Get("show") != "hidden" {
		return false
	}
	p := auth.PrincipalFromContext(r.Context())
	if p == nil {
		return true // none-mode: the single anonymous admin sees everything
	}
	return p.GlobalAdmin || p.GrantsIn(project, auth.Scope{Resource: "project-settings", Action: "write"})
}

func (s *Server) handleTestRunDetail(w http.ResponseWriter, r *http.Request) {
	since := r.URL.Query().Get("since")
	if since == "" {
		since = r.Header.Get("If-None-Match")
	}
	d, etag, aerr := s.q.GetTestRunDetailForView(r.Context(), r.PathValue("project"), r.PathValue("testRun"), s.showHidden(r, r.PathValue("project")))
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	// Rendered link templates (add-link-templates): read-side render, so
	// new templates apply to existing runs without re-ingest.
	d.Links = s.renderRunLinks(r.Context(), &d.TestRunItem, d.Properties)
	if etag != "" {
		w.Header().Set("ETag", quoteETag(etag))
		// The etag tracks ingest events; rendered links are read-side
		// config that changes with NO new event — answering 304 here
		// would hide fresh link edits from a conditional client until the
		// next ingest. With links on the run, always answer 200 (the
		// cheapest honest rule); with none, the event etag is a complete
		// invalidation and 304 stays correct.
		if len(d.Links) == 0 && etagMatch(since, etag) {
			w.WriteHeader(http.StatusNotModified)
			return
		}
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": d})
}

func (s *Server) handleTestRunResults(w http.ResponseWriter, r *http.Request) {
	project, testRun := r.PathValue("project"), r.PathValue("testRun")
	o, aerr := parseListOpts(r)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	o.ShowHidden = s.showHidden(r, project)
	if o.Format == "csv" {
		s.exportOrStreamCSV(w, r, "results-"+testRun+".csv", func(ctx context.Context, jw io.Writer) (int, *ingest.APIError) {
			return s.q.WriteResultsCSV(ctx, jw, project, testRun, o)
		}, func(ctx context.Context) (int64, *ingest.APIError) {
			return s.q.ResultCount(ctx, project, testRun, o)
		})
		return
	}
	res, aerr := s.q.ListResults(r.Context(), project, testRun, o)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	s.writeListEnvelope(w, r, project, res.Items, res.Total, res.Limit, res.Offset, res.NextAfter)
}

// handleResultsTree serves the grouped results tree (add-ui-refactor
// D5/D7): one level of children per request (lazy expansion via ?node=),
// per-node counts + verdict mix, group_by = suite | behaviors | package |
// file | any label key. The RSQL filter applies server-side before
// grouping (filter chips drive node filters).
func (s *Server) handleResultsTree(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit := query.DefaultTreeChildren
	if v := q.Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-limit",
				Message: fmt.Sprintf("invalid limit %q (want a positive integer)", v)})
			return
		}
		if n > query.MaxTreeChildren {
			n = query.MaxTreeChildren
		}
		limit = n
	}
	res, aerr := s.q.ResultsTree(r.Context(), r.PathValue("project"), r.PathValue("testRun"), query.TreeOpts{
		GroupBy: q.Get("group_by"), Node: q.Get("node"), Filter: q.Get("filter"), Limit: limit,
	})
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": res})
}

// handleResultsGroupings serves the settings-derived grouped-by list
// (add-grouping-settings): the ordered grouping tabs the report/tree
// surfaces render — grouping_options from the project settings KV,
// default Suites only. The web derives its tabs from THIS list; no
// hard-coded tab arrays client-side.
func (s *Server) handleResultsGroupings(w http.ResponseWriter, r *http.Request) {
	tabs, aerr := s.q.EffectiveGroupings(r.Context(), r.PathValue("project"))
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": tabs})
}

// --- cases ------------------------------------------------------------------------

func (s *Server) handleCasesList(w http.ResponseWriter, r *http.Request) {
	project := r.PathValue("project")
	o, aerr := parseListOpts(r)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	o.ShowHidden = s.showHidden(r, project)
	if o.Format == "csv" {
		s.exportOrStreamCSV(w, r, "cases-"+project+".csv", func(ctx context.Context, jw io.Writer) (int, *ingest.APIError) {
			return s.q.WriteCasesCSV(ctx, jw, project, o)
		}, func(ctx context.Context) (int64, *ingest.APIError) {
			return s.q.CaseCount(ctx, project, o)
		})
		return
	}
	res, aerr := s.q.ListCases(r.Context(), project, o)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	next := ""
	if res.NextAfter != "" {
		next = nextLink(r, res.NextAfter)
	}
	page := map[string]any{"limit": res.Limit, "offset": res.Offset, "total": res.Total}
	if s.visibilityActive(r.Context(), project) {
		page["visibility_active"] = true
	}
	// The stale facet's window rides the envelope (openspec
	// add-deletion-hiding): the UI labels "not seen in N days" with the
	// effective setting (0 = the facet is off).
	page["stale_after_days"] = s.q.StaleAfterDays(r.Context(), project)
	writeJSONRaw(w, http.StatusOK, map[string]any{
		"data":  res.Items,
		"page":  page,
		"links": map[string]any{"next": next},
	})
}

func (s *Server) handleCaseHistory(w http.ResponseWriter, r *http.Request) {
	o, aerr := parseListOpts(r)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	o.ShowHidden = s.showHidden(r, r.PathValue("project"))
	res, aerr := s.q.CaseHistory(r.Context(), r.PathValue("project"), r.PathValue("case"), o)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	s.writeListEnvelope(w, r, r.PathValue("project"), res.Items, res.Total, res.Limit, res.Offset, res.NextAfter)
}

// --- properties / facets / suggest ---------------------------------------------------

func (s *Server) handleProperties(w http.ResponseWriter, r *http.Request) {
	items, aerr := s.q.Properties(r.Context(), r.PathValue("project"))
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": items})
}

func (s *Server) handleFacets(w http.ResponseWriter, r *http.Request) {
	facet := r.URL.Query().Get("facet")
	if facet == "" {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "facet-required",
			Message: "the facet parameter names the key to histogram"})
		return
	}
	o, aerr := parseListOpts(r)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	res, aerr := s.q.Facets(r.Context(), r.PathValue("project"), facet, o)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": res})
}

func (s *Server) handleSuggest(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	sugs, aerr := s.q.Suggest(r.Context(), r.URL.Query().Get("project"), q, s.filterViewer(r.Context(), r, r.URL.Query().Get("project")))
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": map[string]any{"q": q, "suggestions": sugs}})
}

// --- saved filters --------------------------------------------------------------------

type filterBody struct {
	Name        string `json:"name"`
	Filter      string `json:"filter"`
	Description string `json:"description"`
	Favorite    bool   `json:"favorite"`
	Group       string `json:"group"`
	GroupOrder  int    `json:"groupOrder"`
	// Scope + GroupID carry the scoping (add-user-management slice 4):
	// scope omitted = personal (the safe default; the shared plane is
	// opt-in and maintainer-gated at the service seam).
	Scope   string `json:"scope"`
	GroupID string `json:"groupId"`
}

func (s *Server) handleFiltersList(w http.ResponseWriter, r *http.Request) {
	items, aerr := s.q.ListFilters(r.Context(), r.PathValue("project"), s.filterViewer(r.Context(), r, r.PathValue("project")))
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	if items == nil {
		items = []query.SavedFilter{}
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": items})
}

func (s *Server) handleFilterCreate(w http.ResponseWriter, r *http.Request) {
	var body filterBody
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	f, aerr := s.q.CreateFilter(r.Context(), r.PathValue("project"), body.Name, body.Filter,
		body.Description, body.Favorite, body.Group, body.GroupOrder, body.Scope, body.GroupID,
		s.filterViewer(r.Context(), r, r.PathValue("project")))
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	writeJSONRaw(w, http.StatusCreated, map[string]any{"data": f})
}

func (s *Server) handleFilterGet(w http.ResponseWriter, r *http.Request) {
	f, aerr := s.q.GetFilter(r.Context(), r.PathValue("project"), r.PathValue("id"),
		s.filterViewer(r.Context(), r, r.PathValue("project")))
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": f})
}

func (s *Server) handleFilterUpdate(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name        *string `json:"name"`
		Filter      *string `json:"filter"`
		Description *string `json:"description"`
		Favorite    *bool   `json:"favorite"`
		Group       *string `json:"group"`
		GroupOrder  *int    `json:"groupOrder"`
		Scope       *string `json:"scope"`
		GroupID     *string `json:"groupId"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	f, aerr := s.q.UpdateFilter(r.Context(), r.PathValue("project"), r.PathValue("id"),
		body.Name, body.Filter, body.Description, body.Favorite, body.Group, body.GroupOrder,
		body.Scope, body.GroupID, s.filterViewer(r.Context(), r, r.PathValue("project")))
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": f})
}

func (s *Server) handleFilterDelete(w http.ResponseWriter, r *http.Request) {
	if aerr := s.q.DeleteFilter(r.Context(), r.PathValue("project"), r.PathValue("id"),
		s.filterViewer(r.Context(), r, r.PathValue("project"))); aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- CSV export & async jobs -------------------------------------------------------------

// exportOrStreamCSV streams directly under the cap, else starts an async
// export job and answers 202 with status + download links (spec 04). The
// job is detached: it must outlive the request, so it runs on
// context.Background().
func (s *Server) exportOrStreamCSV(w http.ResponseWriter, r *http.Request, filename string,
	write func(ctx context.Context, jw io.Writer) (int, *ingest.APIError), count func(ctx context.Context) (int64, *ingest.APIError)) {
	if count != nil {
		total, aerr := count(r.Context())
		if aerr != nil {
			s.writeErr(w, aerr)
			return
		}
		if total > int64(s.q.ExportCap()) {
			j, jerr := s.q.NewExportJob(filename, func(ctx context.Context, jw io.Writer) (int, *ingest.APIError) {
				return write(ctx, jw)
			})
			if jerr != nil {
				s.writeErr(w, jerr)
				return
			}
			_, status, _, _ := j.View()
			writeJSONRaw(w, http.StatusAccepted, map[string]any{"data": map[string]any{
				"job":         j.ID,
				"status":      status,
				"statusUrl":   "/api/v1/exports/" + j.ID,
				"downloadUrl": "/api/v1/exports/" + j.ID + "/download",
				"guidance":    "result set exceeds the streaming cap; poll the job then download",
			}})
			return
		}
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
	n, aerr := write(r.Context(), w)
	if aerr != nil {
		// Headers already sent; the stream aborts mid-body. Log only.
		s.log.Error("csv stream failed", "file", filename, "rows", n, "err", aerr.Error())
	}
}

func (s *Server) handleExportStatus(w http.ResponseWriter, r *http.Request) {
	j, ok := s.q.ExportStatus(r.PathValue("id"))
	if !ok {
		s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "export-not-found", Message: "no such export job"})
		return
	}
	_, status, rows, errMsg := j.View()
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": map[string]any{
		"id": j.ID, "status": status, "rows": rows, "error": errMsg,
		"downloadUrl": "/api/v1/exports/" + j.ID + "/download",
	}})
}

func (s *Server) handleExportDownload(w http.ResponseWriter, r *http.Request) {
	body, contentType, filename, ok := s.q.ExportBytes(r.PathValue("id"))
	if !ok {
		s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "export-not-ready",
			Message: "export not found or not finished; poll the job status"})
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
	if _, err := w.Write(body); err != nil && !errors.Is(err, io.ErrUnexpectedEOF) {
		s.log.Error("export download", "err", err)
	}
}
