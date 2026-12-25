// Query API routes (spec 04) - registered by Server.routesQuery; handlers
// are thin adapters over internal/query.
package server

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/events"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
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
	// Single-project read (analytics S4c): the project header the
	// milestones settings card fetches — one row, listing shape,
	// content-plane read like the milestone family (auth table row
	// beside the milestones rows; the display filter mirrors the
	// listing so a project-scoped key gets the same honest 404).
	m.HandleFunc("GET /api/v1/projects/{project}", s.handleProjectGet)
	// Explicit create (openspec add-project-create): the admin-scoped
	// door next to the listing - projects:write in the auth route table.
	m.HandleFunc("POST /api/v1/projects", s.handleProjectCreate)
	m.HandleFunc("GET /api/v1/projects/{project}/testruns", s.handleTestRunsList)
	m.HandleFunc("GET /api/v1/projects/{project}/testruns/{testRun}", s.handleTestRunDetail)
	m.HandleFunc("GET /api/v1/projects/{project}/testruns/{testRun}/results", s.handleTestRunResults)
	// The run's failure-reason census (analytics §2/§4b — the Failures
	// tab): the message_key projection read. Mounted beside the results
	// reads it groups; the run gate is the shared compare gate.
	m.HandleFunc("GET /api/v1/projects/{project}/testruns/{testRun}/failure-groups", s.handleTestRunFailureGroups)
	m.HandleFunc("GET /api/v1/projects/{project}/testruns/{testRun}/results/tree", s.handleResultsTree)
	// The tree's grouped-by tabs, settings-derived (add-grouping-settings):
	// the web's single source for the hierarchy tab list.
	m.HandleFunc("GET /api/v1/projects/{project}/results/groupings", s.handleResultsGroupings)
	m.HandleFunc("GET /api/v1/projects/{project}/testcases", s.handleCasesList)
	// TRUE STATUS TOTALS (openspec add-web-scale): the cases view's
	// counts row reads this server-side histogram over the whole match
	// set — the run view's counters law (testcases:read, the list's own
	// scope; mounted BEFORE the {case} segment patterns it could be
	// confused with, though none collide today — Go 1.22 mux prefers
	// the literal).
	m.HandleFunc("GET /api/v1/projects/{project}/testcases/counters", s.handleCaseCounters)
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

func writeJSONRaw(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// quoteETag wraps a bare marker in DQUOTEs - entity-tags are opaque-tags
// and MUST be quoted on the wire (RFC 7232 §2.3).
func quoteETag(v string) string { return `"` + v + `"` }

// writeListEnvelope is the list envelope plus the visibility hint: when a
// standing-filter boundary shaped this response the envelope says so
// (visibility_active) - the UI's "filtered by your groups' visibility"
// badge, honest totals included (they are computed post-AND).
// pageExtra (nil = none) merges additional page keys - the case history's
// "run purged" state rides it (add-storage-analytics-retention A4).
func (s *Server) writeListEnvelope(w http.ResponseWriter, r *http.Request, project string,
	items any, total int64, limit, offset int, after string, pageExtra map[string]any) {
	next := ""
	if after != "" {
		next = nextLink(r, after)
	}
	page := map[string]any{"limit": limit, "offset": offset, "total": total}
	if s.visibilityActive(r.Context(), project) {
		page["visibility_active"] = true
	}
	for k, v := range pageExtra {
		page[k] = v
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

// projectCreateBody is the POST /api/v1/projects shape (openspec
// add-project-create): the name is the human label AND the id source -
// the id derives through the CLI's slug grammar (lowercase letters,
// digits, dashes), so an explicitly created project is addressable by
// exactly the shape a `testo` run would auto-create for the same name.
type projectCreateBody struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

// projectNameMax / projectDescriptionMax bound the body (mirrors the
// space-name grammar: short, single-line, human).
const (
	projectNameMax        = 128
	projectDescriptionMax = 1024
)

// slugifyProjectID derives the project id from a name: lowercase, every
// character outside [a-z0-9-] becomes a dash (the discovery CLI's
// Slugify grammar), leading/trailing dashes trimmed. A name without a
// single letter or digit slugs to "" - the caller refuses that 400.
func slugifyProjectID(name string) string {
	var b strings.Builder
	b.Grow(len(name))
	for _, r := range strings.ToLower(name) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			b.WriteRune(r)
		} else {
			b.WriteByte('-')
		}
	}
	return strings.Trim(b.String(), "-")
}

// handleProjectCreate is the explicit-create lane (openspec
// add-project-create): with auto-create off there was NO way to create a
// project - this is the admin-scoped door (projects:write, enforced in
// the auth route table; the KindGlobal gate keeps project-scoped
// wildcards out). 409 on a taken name or derived id; audited
// (project.create); emits the same project.created outbox event the
// auto-create path emits so SSE subscribers see both lanes alike.
func (s *Server) handleProjectCreate(w http.ResponseWriter, r *http.Request) {
	var body projectCreateBody
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	name := strings.TrimSpace(body.Name)
	if name == "" || len(name) > projectNameMax {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-name",
			Message: fmt.Sprintf("name must be 1-%d characters", projectNameMax)})
		return
	}
	if strings.ContainsAny(name, "\x00\r\n") {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-name",
			Message: "name must not contain control characters"})
		return
	}
	description := strings.TrimSpace(body.Description)
	if len(description) > projectDescriptionMax {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-description",
			Message: fmt.Sprintf("description must be at most %d characters", projectDescriptionMax)})
		return
	}
	id := slugifyProjectID(name)
	if id == "" {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-name",
			Message:  "the name must contain at least one letter or digit",
			Guidance: "project ids are lowercase letters, digits and dashes - the name derives the id"})
		return
	}
	// Collision: the derived id OR the exact name (either means "this
	// project already exists" - the id is the identity, a duplicate name
	// would be two rows answering one label in every picker).
	var existing string
	err := s.db.Read.QueryRowContext(r.Context(), s.db.Rebind(
		`SELECT id FROM projects WHERE id = ? OR name = ?`), id, name).Scan(&existing)
	if err == nil {
		kind := "name"
		if existing == id {
			kind = "id"
		}
		s.writeJSON(w, 409, &ingest.APIError{Status: 409, Code: "project-name-taken",
			Message:  fmt.Sprintf("a project already exists with %s %q", kind, name),
			Guidance: "project names and ids are unique - pick another name, or upload results to the existing project"})
		return
	}
	if !errors.Is(err, sql.ErrNoRows) {
		s.writeErr(w, err)
		return
	}
	// ORG STAMP (slice 2): the project is created in the CALLER's org —
	// the middleware-stamped context, never a literal default. The
	// instance scope (operator token) keys the default org until the
	// root plane (slice 3) grows explicit org addressing.
	org := s.org(r)
	if org == "" {
		org = model.DefaultOrgID
	}
	createdAt := time.Now().UnixMilli()
	if _, ierr := s.db.Write.ExecContext(r.Context(), s.db.Rebind(
		`INSERT INTO projects (id, org_id, slug, name, description, created_at) VALUES (?, ?, ?, ?, ?, ?)`),
		id, org, id, name, description, createdAt); ierr != nil {
		// A concurrent create won the row between check and insert (the
		// projects table has no name UNIQUE index - the id PK is the race
		// surface): the same honest 409, never a 500.
		if snapshotUniqueViolation(ierr) { // cross-engine helper (routes_remoteimport.go)
			s.writeJSON(w, 409, &ingest.APIError{Status: 409, Code: "project-name-taken",
				Message: "a project with that name or id already exists"})
			return
		}
		s.writeErr(w, ierr)
		return
	}
	// Event parity with the auto-create path (ingest's commitBatch):
	// project.created lands in the outbox with the CREATING principal as
	// actor - SSE subscribers learn an explicit create exactly like a
	// first-upload create.
	e := events.New(events.ProjectCreated, id, "", map[string]any{"project": id, "actor": actorOf(r)})
	if raw, merr := json.Marshal(e.Payload); merr == nil {
		_, _ = s.db.Write.ExecContext(r.Context(), s.db.Rebind(
			`INSERT INTO event_outbox (id, org_id, event_type, project_id, testrun_id, actor, payload, created_at)
			 VALUES (?, COALESCE((SELECT org_id FROM projects WHERE id = ?), 'org_00000000000000000000000001'), ?, ?, ?, ?, ?, ?)`),
			e.ID, e.ProjectID, e.Type, e.ProjectID, e.TestRunID, e.Actor, raw, e.CreatedAt)
	}
	p := auth.PrincipalFromContext(r.Context())
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "project.create", Target: "project:" + id,
		After:    map[string]any{"id": id, "name": name, "description": description},
		SourceIP: s.clientIP(r),
	})
	s.writeJSON(w, http.StatusCreated, map[string]any{"data": query.ProjectItem{
		ID: id, Name: name, Description: description, CreatedAt: createdAt,
	}})
}

func (s *Server) handleProjectsList(w http.ResponseWriter, r *http.Request) {
	items, aerr := s.q.Projects(r.Context(), s.org(r), r.URL.Query().Get("q"))
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	// Display-only filter (the middleware owns enforcement): a
	// project-scoped key only sees its own projects in the listing.
	// ORG MEMBERS (add-rbac-model) skip the filter — the query is
	// org-scoped through the stamped context, and the org role is the
	// default across every org project; the instance flag WITHOUT
	// membership stays filtered (membership is the content door).
	if p := auth.PrincipalFromContext(r.Context()); p != nil && p.OrgRole == "" && !p.AllProjects() {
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
	// project the principal can reach (≥1 member) - kind "virtual" with
	// the EFFECTIVE member count. Appended AFTER the display filter: the
	// virtual entries are reach-gated per principal already, and their
	// ids are never in the principal's project list to begin with. A
	// store failure must not 500 the REAL projects' listing - it is
	// logged and the virtual entries are omitted for this response.
	vitems, verr := s.virtualProjectItems(r.Context(), r.URL.Query().Get("q"))
	if verr != nil {
		s.log.Error("projects list: virtual entries omitted", "err", verr.Error())
	} else {
		items = append(items, vitems...)
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": items})
}

// handleProjectGet serves ONE project row (analytics S4c — the
// milestones settings card's project header). The display-only filter
// is the listing's law verbatim: a project-scoped key without org
// membership sees only its own projects, and everything else answers
// the same honest 404 a missing row does (the middleware owns
// enforcement; this is the listing's reach filter, one row at a time).
func (s *Server) handleProjectGet(w http.ResponseWriter, r *http.Request) {
	project := r.PathValue("project")
	if p := auth.PrincipalFromContext(r.Context()); p != nil && p.OrgRole == "" && !p.AllProjects() {
		allowed := false
		for _, pr := range p.Projects {
			if pr == project {
				allowed = true
				break
			}
		}
		if !allowed {
			s.writeJSON(w, http.StatusNotFound, &ingest.APIError{Status: 404, Code: "project-not-found",
				Message: "no such project: " + project})
			return
		}
	}
	it, aerr := s.q.GetProject(r.Context(), s.org(r), project)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": it})
}

// handleTestRunFailureGroups serves the run's failure-reason census
// (analytics §2/§4b — the Failures tab). ?limit= bounds the GROUP count
// (default 50, capped like every list); ?show=hidden rides the shared
// maintainer gate (viewers never see hidden runs' groups — the compare
// gate answers the honest 404).
func (s *Server) handleTestRunFailureGroups(w http.ResponseWriter, r *http.Request) {
	project, run := r.PathValue("project"), r.PathValue("testRun")
	// THE FINISHED-RUN CACHE (fix-report-overview item 6): the frozen
	// census answers 304 before the aggregation runs
	if s.runDataCaching(w, r, project, run) {
		return
	}
	limit := query.DefaultLimit
	if v := r.URL.Query().Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			s.writeJSON(w, http.StatusBadRequest, &ingest.APIError{Status: 400, Code: "bad-limit",
				Message: "invalid limit " + strconv.Quote(v) + " (want a positive integer)"})
			return
		}
		if n > query.MaxLimit {
			n = query.MaxLimit
		}
		limit = n
	}
	groups, aerr := s.q.FailureGroups(r.Context(), s.org(r), project, run, limit, s.showHidden(r, project))
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	s.stampRun(run)
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": groups})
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
			return s.q.WriteTestRunsCSV(ctx, jw, auth.OrgFromContext(ctx), project, o)
		}, func(ctx context.Context) (int64, *ingest.APIError) {
			return s.q.TestRunCount(ctx, auth.OrgFromContext(ctx), project, o)
		})
		return
	}
	res, aerr := s.q.ListTestRuns(r.Context(), s.org(r), project, o)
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
	s.writeListEnvelope(w, r, project, res.Items, res.Total, res.Limit, res.Offset, res.NextAfter, nil)
}

// showHidden resolves ?show=hidden for one project (openspec
// add-deletion-hiding): the maintainer-only view of hidden entities.
// The gate is the same marker the saved-filter/dashboards planes use
// (project-settings:write - the maintainer+admin bundles; global admins
// and none-mode carry it by construction). A viewer passing the param
// gets the ordinary view - ignored, never an error, the same posture as
// unknown query params.
func (s *Server) showHidden(r *http.Request, project string) bool {
	if r.URL.Query().Get("show") != "hidden" {
		return false
	}
	p := auth.PrincipalFromContext(r.Context())
	if p == nil {
		return true // none-mode: the single anonymous admin sees everything
	}
	return p.InstanceAdmin || p.GrantsIn(project, auth.Scope{Resource: "project-settings", Action: "write"})
}

func (s *Server) handleTestRunDetail(w http.ResponseWriter, r *http.Request) {
	since := r.URL.Query().Get("since")
	if since == "" {
		since = r.Header.Get("If-None-Match")
	}
	d, etag, aerr := s.q.GetTestRunDetailForView(r.Context(), s.org(r), r.PathValue("project"), r.PathValue("testRun"), s.showHidden(r, r.PathValue("project")))
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	// THE ACCESS STAMP (add-access-aware-retention): the handler resolved
	// the run — the stamp lands BEFORE the etag/304 branch below, so a
	// conditional 304 counts exactly like the 200.
	s.stampRun(r.PathValue("testRun"))
	// Rendered link templates (add-link-templates): read-side render, so
	// new templates apply to existing runs without re-ingest.
	d.Links = s.renderRunLinks(r.Context(), &d.TestRunItem, d.Properties)
	if etag != "" {
		w.Header().Set("ETag", quoteETag(etag))
		// The etag tracks ingest events; rendered links are read-side
		// config that changes with NO new event - answering 304 here
		// would hide fresh link edits from a conditional client until the
		// next ingest. With links on the run, always answer 200 (the
		// cheapest honest rule); with none, the event etag is a complete
		// invalidation and 304 stays correct.
		if len(d.Links) == 0 && etagMatch(since, etag) {
			w.WriteHeader(http.StatusNotModified)
			return
		}
	}
	// Globals section (add-run-artifacts): the run's global errors /
	// attachments ride the detail envelope as their own key — counts +
	// capped previews, absent when the run carries none (every optional
	// section's law). Full bodies serve from the artifacts endpoints.
	//
	// THE FINISHED-RUN CACHE (fix-report-overview item 6): a frozen
	// run's detail is private-cacheable — the event etag above stays
	// the validator (its links-caveat 304 law keeps ruling); live runs
	// keep the middleware's no-store.
	if lc := d.Lifecycle; lc != "" && lc != "live" {
		w.Header().Set("Cache-Control", "private, max-age=300")
	}
	env := map[string]any{"data": d}
	if globals := s.runGlobalsSection(r); globals != nil {
		env["globals"] = globals
	}
	writeJSONRaw(w, http.StatusOK, env)
}

// runDataCaching implements THE FINISHED-RUN CACHE (fix-report-overview
// item 6, the owner: "Are test resutls properly cached? When I reaload
// a test detail view it always takes quite long, should be almost
// instand the second time"): the API plane's default stays no-store
// (authenticated JSON), but a FINISHED/CLOSED run's report data is
// frozen — only ingest-shaped events move result_seq/lifecycle, and
// both ride the etag — so those answers carry `private, max-age=300`
// plus the data etag, the same two-class policy the synthesized
// viewer data already ships (serveSynthesized). A reload then reuses
// the stored response (or the free 304) instead of re-transferring
// the whole projection. The etag hashes every input: org, project,
// run, lifecycle, result_seq, the FULL query string (filters, order,
// pagination, fields and show-hidden all vary it), the PRINCIPAL
// boundary and the resolved show-hidden flag (fix 4 below). Live runs
// and misses keep the no-store default (mutable data, nothing won).
// Returns true when the conditional GET answered 304 — the caller
// returns immediately, skipping the expensive query.
func (s *Server) runDataCaching(w http.ResponseWriter, r *http.Request, project, testRun string) bool {
	lifecycle, seq, ok, aerr := s.q.RunCacheState(r.Context(), project, testRun)
	if aerr != nil {
		s.writeErr(w, aerr)
		return true
	}
	if !ok || lifecycle == "live" {
		return false
	}
	// THE PRINCIPAL BOUNDARY RIDES THE ETAG (the retro review's fix 4):
	// the standing-filter seam is principal-aware (a user's boundary
	// composes their groups' predicates + their own), so two principals
	// hitting the SAME url can hold different bytes under one validator.
	// The hash folds the principal identity (kind:id; instance admins
	// and none-mode collapse to the unbounded class — they share bytes
	// by construction) plus the resolved show-hidden flag (the ?show=
	// hidden param is role-gated: a viewer asking for it silently gets
	// the ordinary view, so the URL alone does not vary the answer).
	// Standing-filter EDITS move the answer within the boundary's own
	// 15s resolution TTL — the same staleness posture the visibility
	// seam already ships; a full boundary digest per conditional GET
	// would cost more than the projection read the etag saves.
	who := "unbounded" // none-mode / instance admins: no standing boundary
	if p := auth.PrincipalFromContext(r.Context()); p != nil && !p.InstanceAdmin {
		who = p.Kind + ":" + p.ID
	}
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s|%s|%s|%s|%d|%s|%s|%t",
		s.org(r), project, testRun, lifecycle, seq, r.URL.RawQuery, who,
		s.showHidden(r, project))))
	etag := "rd-" + hex.EncodeToString(sum[:16])
	w.Header().Set("ETag", quoteETag(etag))
	w.Header().Set("Cache-Control", "private, max-age=300")
	if etagMatch(r.Header.Get("If-None-Match"), etag) {
		// THE ACCESS STAMP (add-access-aware-retention, design §2.2): a
		// 304 is a read — the handler's body never runs, so it stamps
		// here. A 200 stamps in the handler, after the query service has
		// resolved the run inside the caller's boundary (a virtual URL
		// included); a refusal stamps nothing.
		s.stampRun(testRun)
		w.WriteHeader(http.StatusNotModified)
		return true
	}
	return false
}

func (s *Server) handleTestRunResults(w http.ResponseWriter, r *http.Request) {
	project, testRun := r.PathValue("project"), r.PathValue("testRun")
	// THE FINISHED-RUN CACHE (fix-report-overview item 6): the cheap
	// conditional pre-check — a finished run's projection is frozen,
	// so an unchanged etag answers 304 and skips the whole list query.
	if s.runDataCaching(w, r, project, testRun) {
		return
	}
	o, aerr := parseListOpts(r)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	o.ShowHidden = s.showHidden(r, project)
	if o.Format == "csv" {
		s.exportOrStreamCSV(w, r, "results-"+testRun+".csv", func(ctx context.Context, jw io.Writer) (int, *ingest.APIError) {
			return s.q.WriteResultsCSV(ctx, jw, auth.OrgFromContext(ctx), project, testRun, o)
		}, func(ctx context.Context) (int64, *ingest.APIError) {
			n, cerr := s.q.ResultCount(ctx, auth.OrgFromContext(ctx), project, testRun, o)
			if cerr == nil {
				s.stampRun(testRun)
			}
			return n, cerr
		})
		return
	}
	// fix-compare-unified M3: ?fields=parameters opts into the enriched
	// item (parameters_json hydrated in one batched read — the matrix
	// compare rail's variant table). Other consumers see the identical
	// envelope; the field list is comma-tolerant, unknown names ignored.
	if fieldsWants(r, "parameters") {
		pres, paerr := s.q.ListResultsParams(r.Context(), s.org(r), project, testRun, o)
		if paerr != nil {
			s.writeErr(w, paerr)
			return
		}
		s.stampRun(testRun)
		s.writeListEnvelope(w, r, project, pres.Items, pres.Total, pres.Limit, pres.Offset, pres.NextAfter, nil)
		return
	}
	res, aerr := s.q.ListResults(r.Context(), s.org(r), project, testRun, o)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	s.stampRun(testRun)
	s.writeListEnvelope(w, r, project, res.Items, res.Total, res.Limit, res.Offset, res.NextAfter, nil)
}

// fieldsWants reads the comma-separated ?fields= opt-in list (an
// empty value matches nothing).
func fieldsWants(r *http.Request, name string) bool {
	for _, f := range strings.Split(r.URL.Query().Get("fields"), ",") {
		if strings.TrimSpace(f) == name {
			return true
		}
	}
	return false
}

// handleResultsTree serves the grouped results tree (add-ui-refactor
// D5/D7): one level of children per request (lazy expansion via ?node=),
// per-node counts + verdict mix, group_by = suite | behaviors | package |
// file | defect | any label key. The RSQL filter applies server-side before
// grouping (filter chips drive node filters). V3-E group mode: ?group=
// defect | none selects the defect grouping explicitly; absent, the
// report_tree_group effective setting decides (default none — no
// behavior change without opt-in). The param wins over the setting.
func (s *Server) handleResultsTree(w http.ResponseWriter, r *http.Request) {
	// THE FINISHED-RUN CACHE (fix-report-overview item 6): the frozen
	// tree answers 304 before the grouping query runs
	if s.runDataCaching(w, r, r.PathValue("project"), r.PathValue("testRun")) {
		return
	}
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
	res, aerr := s.q.ResultsTree(r.Context(), s.org(r), r.PathValue("project"), r.PathValue("testRun"), query.TreeOpts{
		GroupBy: q.Get("group_by"), Group: q.Get("group"), Node: q.Get("node"), Filter: q.Get("filter"), Limit: limit,
		Principal: settingsActor(r),
	})
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	s.stampRun(r.PathValue("testRun"))
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": res})
}

// handleResultsGroupings serves the settings-derived grouped-by list
// (add-grouping-settings): the ordered grouping tabs the report/tree
// surfaces render - grouping_options from the project settings KV,
// default Suites only. The web derives its tabs from THIS list; no
// hard-coded tab arrays client-side.
func (s *Server) handleResultsGroupings(w http.ResponseWriter, r *http.Request) {
	tabs, aerr := s.q.EffectiveGroupings(r.Context(), s.org(r), r.PathValue("project"))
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
			return s.q.WriteCasesCSV(ctx, jw, auth.OrgFromContext(ctx), project, o)
		}, func(ctx context.Context) (int64, *ingest.APIError) {
			return s.q.CaseCount(ctx, auth.OrgFromContext(ctx), project, o)
		})
		return
	}
	res, aerr := s.q.ListCases(r.Context(), s.org(r), project, o)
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
	page["stale_after_days"] = s.q.StaleAfterDays(r.Context(), s.org(r), project)
	writeJSONRaw(w, http.StatusOK, map[string]any{
		"data":  res.Items,
		"page":  page,
		"links": map[string]any{"next": next},
	})
}

// handleCaseCounters serves the cases view's TRUE totals row (openspec
// add-web-scale): per-current-status counts over the whole match set —
// the run view's counters law. The client passes the base+pills filter
// WITHOUT the status quick-pick (the counts stay meaningful while a
// status is selected); ?show=hidden rides the shared maintainer gate.
func (s *Server) handleCaseCounters(w http.ResponseWriter, r *http.Request) {
	project := r.PathValue("project")
	o, aerr := parseListOpts(r)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	o.ShowHidden = s.showHidden(r, project)
	c, aerr := s.q.CaseStatusCounts(r.Context(), s.org(r), project, o)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": c})
}

func (s *Server) handleCaseHistory(w http.ResponseWriter, r *http.Request) {
	o, aerr := parseListOpts(r)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	o.ShowHidden = s.showHidden(r, r.PathValue("project"))
	res, aerr := s.q.CaseHistory(r.Context(), s.org(r), r.PathValue("project"), r.PathValue("case"), o)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	// The "run purged" state (add-storage-analytics-retention A4): an
	// empty history for a case that HAD attempts answers the explicit
	// purged state on the page envelope - never a silent zero.
	var pageExtra map[string]any
	if res.State != "" {
		pageExtra = map[string]any{"state": res.State}
	}
	s.writeListEnvelope(w, r, r.PathValue("project"), res.Items, res.Total, res.Limit, res.Offset, res.NextAfter, pageExtra)
}

// --- properties / facets / suggest ---------------------------------------------------

func (s *Server) handleProperties(w http.ResponseWriter, r *http.Request) {
	items, aerr := s.q.Properties(r.Context(), s.org(r), r.PathValue("project"))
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
	res, aerr := s.q.Facets(r.Context(), s.org(r), r.PathValue("project"), facet, o)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": res})
}

func (s *Server) handleSuggest(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	sugs, aerr := s.q.Suggest(r.Context(), s.org(r), r.URL.Query().Get("project"), q, s.filterViewer(r.Context(), r, r.URL.Query().Get("project")))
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
	items, aerr := s.q.ListFilters(r.Context(), s.org(r), r.PathValue("project"), s.filterViewer(r.Context(), r, r.PathValue("project")))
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
	f, aerr := s.q.CreateFilter(r.Context(), s.org(r), r.PathValue("project"), body.Name, body.Filter,
		body.Description, body.Favorite, body.Group, body.GroupOrder, body.Scope, body.GroupID,
		s.filterViewer(r.Context(), r, r.PathValue("project")))
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	writeJSONRaw(w, http.StatusCreated, map[string]any{"data": f})
}

func (s *Server) handleFilterGet(w http.ResponseWriter, r *http.Request) {
	f, aerr := s.q.GetFilter(r.Context(), s.org(r), r.PathValue("project"), r.PathValue("id"),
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
	f, aerr := s.q.UpdateFilter(r.Context(), s.org(r), r.PathValue("project"), r.PathValue("id"),
		body.Name, body.Filter, body.Description, body.Favorite, body.Group, body.GroupOrder,
		body.Scope, body.GroupID, s.filterViewer(r.Context(), r, r.PathValue("project")))
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": f})
}

func (s *Server) handleFilterDelete(w http.ResponseWriter, r *http.Request) {
	if aerr := s.q.DeleteFilter(r.Context(), s.org(r), r.PathValue("project"), r.PathValue("id"),
		s.filterViewer(r.Context(), r, r.PathValue("project"))); aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- CSV export & async jobs -------------------------------------------------------------

// exportOrStreamCSV streams directly under the cap, else starts an async
// export job and answers 202 with status + download links (spec 04). The
// job is detached: it must outlive the request, so it runs on the
// request's context WITHOUT its cancellation (context.WithoutCancel).
func (s *Server) exportOrStreamCSV(w http.ResponseWriter, r *http.Request, filename string,
	write func(ctx context.Context, jw io.Writer) (int, *ingest.APIError), count func(ctx context.Context) (int64, *ingest.APIError)) {
	if count != nil {
		total, aerr := count(r.Context())
		if aerr != nil {
			s.writeErr(w, aerr)
			return
		}
		if total > int64(s.q.ExportCap()) {
			// The detached job must outlive the request, but the CSV builder
			// resolves the standing-filter boundary from the CONTEXT principal
			// (server/visibility.go standingResolver): a bare context would drop
			// the boundary and export rows the requester cannot see
			// interactively (run-3 fix). The request's context WITHOUT its
			// cancellation is that move done completely: every value the
			// request carried (the principal, the org, the request id) rides
			// the job, and only the client's disconnect is dropped, so the
			// export completes after the response (fix-lint-context, R-LC-2).
			jobCtx := context.WithoutCancel(r.Context())
			// The writer runs on jobCtx (closed over), never on the bare
			// context the job runner hands the closure: the runner's own
			// context-taking shape (query.NewExportJob hands its writer a
			// bare context, unused here) is internal/query's to thread.
			j, jerr := s.q.NewExportJob(s.org(r), filename, func(ctx context.Context, jw io.Writer) (int, *ingest.APIError) { //nolint:contextcheck // the export job outlives the request (R-LC-2): its writer runs on jobCtx, this request's context without its cancellation; the bare context the job runner hands the closure (query.NewExportJob) is never read here, and its thread is fix-lint-context's residue (internal/query)
				return write(jobCtx, jw)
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
	j, ok := s.q.ExportStatus(s.org(r), r.PathValue("id"))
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
	body, contentType, filename, ok := s.q.ExportBytes(s.org(r), r.PathValue("id"))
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
