// Run-pairing compare route (openspec add-report-v3, specs/compare):
// GET /api/v1/projects/{p}/testruns/{run}/compare — the C3 API behind
// the compare page. Mounted here, NOT under the report viewer's
// /testruns/{id}/report/ tree: that mount's "compare" data-file segment
// (the vendored Awesome shell's own compare artifacts) is an unrelated
// surface; this is the versioned query-plane API. The handler is a thin
// adapter over query.Service.CompareRuns — scope/enforcement live in the
// auth middleware's route table (results:read, project-scoped) exactly
// like the results list.
package server

import (
	"net/http"
	"strconv"

	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/query"
)

func (s *Server) routesCompare(m *http.ServeMux) {
	m.HandleFunc("GET /api/v1/projects/{project}/testruns/{testRun}/compare", s.handleTestRunCompare)
}

// handleTestRunCompare serves the paired rows. Params: ?base= (default:
// the previous finished run under the run's history policy — resolved
// by query.CompareRuns/defaultBaseRun, branch|baseline|all), ?cursor=
// (keyset page), ?limit=, ?show=hidden (maintainer view — resolved by
// the shared showHidden gate, ignored for viewers, never an error).
// The envelope carries the delta counts over the WHOLE pairing plus
// which base was resolved and how.
func (s *Server) handleTestRunCompare(w http.ResponseWriter, r *http.Request) {
	project, run := r.PathValue("project"), r.PathValue("testRun")
	q := r.URL.Query()
	limit := query.DefaultLimit
	if v := q.Get("limit"); v != "" {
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
	res, aerr := s.q.CompareRuns(r.Context(), s.org(r), project, run, query.CompareOpts{
		Base:       q.Get("base"),
		Cursor:     q.Get("cursor"),
		Limit:      limit,
		ShowHidden: s.showHidden(r, project),
	})
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	// THE ACCESS STAMP (add-access-aware-retention, design §2.2): the
	// compare read stamps BOTH runs it read — the run and the resolved
	// base (a miss 404'd above and stamped nothing).
	s.stampRun(run)
	s.stampRun(res.BaseID)
	next := ""
	if res.NextCursor != "" {
		v := r.URL.Query()
		v.Set("cursor", res.NextCursor)
		if q.Get("base") == "" {
			// Cursor pin: this request used the DEFAULT base — ride the
			// resolved id in links.next as ?base= so page 2+ pairs the
			// SAME runs even if the resolver's inputs move mid-walk (a
			// newer run landing, a prior getting hidden): the re-resolved
			// base would change the cursor fingerprint and turn the next
			// page into a 400 bad-cursor.
			v.Set("base", res.BaseID)
		}
		next = r.URL.Path + "?" + v.Encode()
	}
	base := map[string]any{"id": res.BaseID, "resolved": res.BaseResolved}
	if res.BaseResolved == "default" {
		base["policy"] = res.BasePolicy
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{
		"data":    res.Items,
		"page":    map[string]any{"limit": res.Limit, "total": res.Total},
		"links":   map[string]any{"next": next},
		"delta":   res.Delta,
		"base":    base,
		"current": map[string]any{"id": run},
	})
}
