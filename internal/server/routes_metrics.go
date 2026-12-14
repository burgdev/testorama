// Metrics API routes (add-metric-history slice 1): registry, series with
// grouping over point context, per-project settings (toggle + dim
// allowlist) and chart preferences. Handlers are thin adapters over
// internal/metrics (same shape as routes_query over internal/query).
package server

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/burgdev/testorama/internal/auth"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/ingest"
	mh "github.com/burgdev/testorama/internal/metrics"
)

func (s *Server) routesMetrics(m *http.ServeMux) {
	q := mh.NewQueryService(s.db)
	// Standing-filter visibility (add-user-management slice 3): the
	// metrics surface bypasses the query plane's WHERE seam, so the
	// boundary rides the service's own gate — every metric row and
	// summary belongs to a run; a boundary viewer sees only their runs'
	// points, and run-level deltas never resolve an invisible previous
	// run. Resolution failures fail closed (visibility-unavailable 500).
	q.StandingFilter = func(ctx context.Context, project string) (string, []any, error) {
		frag, args, aerr := s.q.RunBoundary(ctx, auth.OrgFromContext(ctx), project)
		if aerr != nil {
			return "", nil, aerr
		}
		return frag, args, nil
	}
	// A boundary that cannot be resolved fails closed — the shared 500
	// envelope for ErrVisibilityUnavailable (never a 400 invalid-query).
	visErr := func(w http.ResponseWriter, err error) bool {
		if !errors.Is(err, mh.ErrVisibilityUnavailable) {
			return false
		}
		s.writeJSON(w, http.StatusInternalServerError, &ingest.APIError{Status: 500,
			Code: "visibility-unavailable", Message: err.Error(),
			Guidance: "retry; if this persists, an operator must check the auth store"})
		return true
	}
	m.HandleFunc("GET /api/v1/projects/{project}/metrics", func(w http.ResponseWriter, r *http.Request) {
		items, err := q.Registry(r.Context(), r.PathValue("project"))
		if err != nil {
			if visErr(w, err) {
				return
			}
			s.writeErr(w, err)
			return
		}
		if items == nil {
			items = []mh.RegistryItem{}
		}
		writeJSONRaw(w, http.StatusOK, map[string]any{"data": items})
	})
	m.HandleFunc("GET /api/v1/projects/{project}/metrics/settings", func(w http.ResponseWriter, r *http.Request) {
		view, err := q.Settings(r.Context(), r.PathValue("project"))
		if err != nil {
			s.writeErr(w, err)
			return
		}
		writeJSONRaw(w, http.StatusOK, map[string]any{"data": view})
	})
	m.HandleFunc("PUT /api/v1/projects/{project}/metrics/settings", func(w http.ResponseWriter, r *http.Request) {
		var body mh.Config
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
			s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
			return
		}
		project := r.PathValue("project")
		if aerr := s.requireProject(r, project); aerr != nil {
			s.writeErr(w, aerr)
			return
		}
		if err := q.SaveSettings(r.Context(), project, body, time.Now().UnixMilli()); err != nil {
			s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "invalid-metrics-settings", Message: err.Error()})
			return
		}
		view, err := q.Settings(r.Context(), project)
		if err != nil {
			s.writeErr(w, err)
			return
		}
		writeJSONRaw(w, http.StatusOK, map[string]any{"data": view})
	})
	m.HandleFunc("GET /api/v1/projects/{project}/metrics/series", func(w http.ResponseWriter, r *http.Request) {
		opts, aerr := parseSeriesOpts(r)
		if aerr != nil {
			s.writeErr(w, aerr)
			return
		}
		res, err := q.Series(r.Context(), r.PathValue("project"), opts)
		if err != nil {
			if visErr(w, err) {
				return
			}
			s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "invalid-series-query", Message: err.Error()})
			return
		}
		writeJSONRaw(w, http.StatusOK, map[string]any{"data": res})
	})
	m.HandleFunc("GET /api/v1/projects/{project}/metrics/{name}/chart", func(w http.ResponseWriter, r *http.Request) {
		view, ok, err := q.Chart(r.Context(), r.PathValue("project"), r.PathValue("name"))
		if err != nil {
			if visErr(w, err) {
				return
			}
			s.writeErr(w, err)
			return
		}
		if !ok {
			s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "metric-not-found",
				Message: "no metric rows for that name in this project"})
			return
		}
		writeJSONRaw(w, http.StatusOK, map[string]any{"data": view})
	})
	m.HandleFunc("PUT /api/v1/projects/{project}/metrics/{name}/chart", func(w http.ResponseWriter, r *http.Request) {
		body, rerr := io.ReadAll(http.MaxBytesReader(w, r.Body, mh.MaxPrefBytes+1))
		if rerr != nil {
			s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-body", Message: rerr.Error()})
			return
		}
		project, name := r.PathValue("project"), r.PathValue("name")
		if aerr := s.requireProject(r, project); aerr != nil {
			s.writeErr(w, aerr)
			return
		}
		if _, ok, err := q.Chart(r.Context(), project, name); err != nil {
			s.writeErr(w, err)
			return
		} else if !ok {
			s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "metric-not-found",
				Message: "chart preferences attach to an extracted metric; upload a metric attachment first"})
			return
		}
		if err := q.SaveChart(r.Context(), project, name, body, time.Now().UnixMilli()); err != nil {
			s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "invalid-chart-pref", Message: err.Error()})
			return
		}
		view, _, err := q.Chart(r.Context(), project, name)
		if err != nil {
			s.writeErr(w, err)
			return
		}
		writeJSONRaw(w, http.StatusOK, map[string]any{"data": view})
	})
}

// requireProject 404s for unknown projects on write endpoints.
func (s *Server) requireProject(r *http.Request, project string) *ingest.APIError {
	var one int
	err := s.db.Read.QueryRowContext(r.Context(),
		s.db.Rebind(`SELECT 1 FROM projects WHERE id = ?`), project).Scan(&one)
	if err != nil {
		return &ingest.APIError{Status: 404, Code: "project-not-found",
			Message: "project " + project + " does not exist"}
	}
	return nil
}

// parseSeriesOpts reads the series query params: name (required), case,
// from/to (epoch ms or ISO-8601), dims (repeatable key=value), group_by,
// limit.
func parseSeriesOpts(r *http.Request) (mh.SeriesOpts, *ingest.APIError) {
	q := r.URL.Query()
	o := mh.SeriesOpts{
		Name:    q.Get("name"),
		Case:    q.Get("case"),
		GroupBy: strings.TrimSpace(q.Get("group_by")),
	}
	if o.Name == "" {
		return o, &ingest.APIError{Status: 400, Code: "name-required",
			Message: "the name parameter selects the metric series"}
	}
	var perr *ingest.APIError
	if o.From, perr = parseTimeParam(q.Get("from"), "from"); perr != nil {
		return o, perr
	}
	if o.To, perr = parseTimeParam(q.Get("to"), "to"); perr != nil {
		return o, perr
	}
	for _, kv := range q["dims"] {
		key, value, found := strings.Cut(kv, "=")
		if !found || key == "" {
			return o, &ingest.APIError{Status: 400, Code: "bad-dims",
				Message: "dims filters are key=value pairs (repeatable), got " + kv}
		}
		if o.Dims == nil {
			o.Dims = map[string]string{}
		}
		o.Dims[key] = value
	}
	if v := q.Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			return o, &ingest.APIError{Status: 400, Code: "bad-limit",
				Message: "invalid limit " + v + " (want a positive integer)"}
		}
		o.Limit = n
	}
	return o, nil
}

// parseTimeParam accepts epoch ms or ISO-8601 (same convenience as the
// query API's start range params).
func parseTimeParam(raw, name string) (int64, *ingest.APIError) {
	if raw == "" {
		return 0, nil
	}
	if n, err := strconv.ParseInt(raw, 10, 64); err == nil {
		return n, nil
	}
	if t, err := time.Parse(time.RFC3339, raw); err == nil {
		return t.UnixMilli(), nil
	}
	return 0, &ingest.APIError{Status: 400, Code: "bad-" + name,
		Message: name + " must be epoch ms or ISO-8601, got " + raw}
}
