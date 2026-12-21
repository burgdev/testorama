// Repo-plane API routes (openspec add-project-git-link, design §4): the
// project repository pair on the project ROW — one PUT to set the pair,
// one DELETE to clear it. Handlers are thin adapters over internal/repo
// (the address law, R0 to R13) and the sqlc pair queries; scope
// enforcement lives in the auth middleware route table
// (project-settings:write, KindProject — handlers never scope-check).
package server

import (
	"encoding/json"
	"net/http"

	"github.com/burgdev/testorama/internal/auth"
	dbqueries "github.com/burgdev/testorama/internal/db/queries"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/repo"
)

func (s *Server) routesRepo(m *http.ServeMux) {
	p := "/api/v1/projects/{project}"
	m.HandleFunc("PUT "+p+"/repo", s.handleRepoSet)
	m.HandleFunc("DELETE "+p+"/repo", s.handleRepoClear)
}

// repoBody is the PUT's body: {"url", "provider"} decoded with POINTERS so
// an absent key is distinguishable from an empty one (R0: neither key
// present is the body's refusal; one empty key rides the pair law, R1).
type repoBody struct {
	URL      *string `json:"url"`
	Provider *string `json:"provider"`
}

// handleRepoSet stores THE PAIR on the project row (design §4): the body
// judged by internal/repo (R0 here, R1 to R13 in the law), the real-
// project check through GetProject's law (a virtual id answers the same
// honest 404), then the write. The value already stored answers 200 and
// writes nothing (no audit row). The audit row is project.repo.set
// (target project:<id>, after = the stored pair).
func (s *Server) handleRepoSet(w http.ResponseWriter, r *http.Request) {
	project := r.PathValue("project")
	var body repoBody
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil || (body.URL == nil && body.Provider == nil) {
		// R0 — not an object, or neither key present.
		s.writeJSON(w, http.StatusBadRequest, &ingest.APIError{Status: 400, Code: "bad-repo-body",
			Message: `The body needs a repository: {"url": "https://…", "provider": "gitlab"}.`})
		return
	}
	raw, provider := "", ""
	if body.URL != nil {
		raw = *body.URL
	}
	if body.Provider != nil {
		provider = *body.Provider
	}
	ref, refusal := repo.ParseRepoAddress(raw, provider)
	if refusal != nil {
		// R1 to R13 — each a 400 under its own code, message and
		// guidance verbatim; nothing written on any of them.
		s.writeJSON(w, http.StatusBadRequest, &ingest.APIError{Status: 400, Code: refusal.Code,
			Message: refusal.Message, Guidance: refusal.Guidance})
		return
	}
	// The real-project check through the project read's law: unknown and
	// virtual ids answer the same 404 project-not-found.
	if _, aerr := s.q.GetProject(r.Context(), s.org(r), project); aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	q := dbqueries.NewRebind(s.db.Write, s.db.Rebind)
	stored, err := q.GetProjectRepo(r.Context(), project, s.org(r))
	if err != nil {
		s.writeErr(w, err)
		return
	}
	if stored.RepoUrl == ref.URL && stored.RepoProvider == ref.Provider {
		// The value already stored: 200, no write, no audit row.
		s.writeRepoData(w, ref)
		return
	}
	if err := q.SetProjectRepo(r.Context(), ref.URL, ref.Provider, project, s.org(r)); err != nil {
		s.writeErr(w, err)
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: settingsActor(r), Action: "project.repo.set", Target: "project:" + project,
		After:    map[string]any{"url": ref.URL, "provider": ref.Provider},
		SourceIP: s.clientIP(r),
	})
	s.writeRepoData(w, ref)
}

// handleRepoClear removes the pair (design §4): 204; with no repository
// still 204 and no audit row; with one, project.repo.clear whose before
// is the pair that left.
func (s *Server) handleRepoClear(w http.ResponseWriter, r *http.Request) {
	project := r.PathValue("project")
	if _, aerr := s.q.GetProject(r.Context(), s.org(r), project); aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	q := dbqueries.NewRebind(s.db.Write, s.db.Rebind)
	stored, err := q.GetProjectRepo(r.Context(), project, s.org(r))
	if err != nil {
		s.writeErr(w, err)
		return
	}
	if stored.RepoUrl == "" {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if err := q.SetProjectRepo(r.Context(), "", "", project, s.org(r)); err != nil {
		s.writeErr(w, err)
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: settingsActor(r), Action: "project.repo.clear", Target: "project:" + project,
		Before:   map[string]any{"url": stored.RepoUrl, "provider": stored.RepoProvider},
		SourceIP: s.clientIP(r),
	})
	w.WriteHeader(http.StatusNoContent)
}

// writeRepoData answers 200 {data: {url, provider}} with the stored pair.
func (s *Server) writeRepoData(w http.ResponseWriter, ref repo.RepoRef) {
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": map[string]string{"url": ref.URL, "provider": ref.Provider}})
}
