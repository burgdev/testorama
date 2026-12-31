// Run-artifact API routes (openspec add-run-artifacts): the RUN plane's
// globals — the Allure-3 globalErrors/globalAttachments parity surface.
//
//	POST /api/v1/projects/{p}/testruns/{r}/artifacts        writer lane
//	GET  /api/v1/projects/{p}/testruns/{r}/artifacts        the globals
//	        section (counts + capped previews) — the same block the run
//	        detail envelope carries
//	GET  /api/v1/projects/{p}/testruns/{r}/artifacts/{id}   full body:
//	        inline text for stdout/stderr/error, the blob stream for
//	        attachments (the attachment serving policy — allowlisted
//	        inline types, everything else downloads, never executes)
//
// Scopes ride the middleware's route table (results:write / results:read
// — the CI key that uploads results can register its crash globals).
// Access rules mirror the attachments plane: org-gated like every route,
// byte-identical 404s for foreign runs (the tenancy law).
package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path"
	"strings"

	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
)

func (s *Server) routesArtifacts(m *http.ServeMux) {
	base := "/api/v1/projects/{project}/testruns/{testRun}/artifacts"
	m.HandleFunc("POST "+base, s.limited(s.handleRunArtifactPost))
	m.HandleFunc("GET "+base, s.handleRunArtifactList)
	m.HandleFunc("GET "+base+"/{id}", s.handleRunArtifactBody)
}

// runArtifactBody is the POST route's JSON shape (the multipart lane
// carries attachment bytes as file parts instead).
type runArtifactBody struct {
	Kind        string `json:"kind"`
	Name        string `json:"name"`
	Mime        string `json:"mime"`
	Content     string `json:"content"`
	Message     string `json:"message"`
	Trace       string `json:"trace"`
	Expected    string `json:"expected"`
	Actual      string `json:"actual"`
	Environment string `json:"environment"`
}

// handleRunArtifactPost is the writer lane: JSON bodies register global
// errors and stdout/stderr captures (inline, capped server-side at
// 1 MiB); multipart bodies upload global attachments (one file part per
// attachment, name from the part filename, optional environment/name
// form fields). The run resolves org-scoped inside the service — a
// foreign-org or foreign-project run answers the same 404 as a missing
// one (byte-identical; the tenancy law).
func (s *Server) handleRunArtifactPost(w http.ResponseWriter, r *http.Request) {
	project, testRun := r.PathValue("project"), r.PathValue("testRun")
	org := s.org(r)
	via := model.RunArtifactSourceAPI
	// CLI provenance (advisory, never a boundary): the testo lane marks its
	// writes so same-named rows from the api and ingest lanes never
	// replace each other (identity is kind+name+source).
	if r.Header.Get("X-Testrun-Artifact-Source") == "cli" {
		via = model.RunArtifactSourceCLI
	}

	ct := r.Header.Get("Content-Type")
	switch {
	case strings.HasPrefix(ct, "multipart/"):
		s.postRunArtifactMultipart(w, r, org, project, testRun, via)
		return
	case strings.HasPrefix(ct, "application/json"), ct == "":
		var body runArtifactBody
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, ingest.RunArtifactBodyCap+64<<10)).Decode(&body); err != nil {
			var maxBytes *http.MaxBytesError
			if errors.As(err, &maxBytes) {
				// Overflow is a 413, not a malformed-body 400: the capped
				// reader ran out mid-body (too large, not unparsable).
				s.writeJSON(w, http.StatusRequestEntityTooLarge, &ingest.APIError{
					Status: 413, Code: "body-too-large",
					Message:  fmt.Sprintf("the run-artifact body exceeds the %d-byte inline cap (text bodies store as capped tails)", ingest.RunArtifactBodyCap),
					Guidance: "send the diagnostic tail (the last bytes are the useful end), or upload the full file as an attachment (multipart)"})
				return
			}
			s.writeJSON(w, http.StatusBadRequest, &ingest.APIError{Status: 400, Code: "bad-json",
				Message:  "the run-artifact body must be JSON: " + err.Error(),
				Guidance: `{"kind":"error","message":"process crashed","trace":"…"}`})
			return
		}
		in := model.RunArtifactInput{
			Kind: model.RunArtifactKind(body.Kind), Name: body.Name, Mime: body.Mime,
			Content: body.Content, Message: body.Message, Trace: body.Trace,
			Expected: body.Expected, Actual: body.Actual, Environment: body.Environment,
		}
		view, aerr := s.svc.AddRunArtifact(r.Context(), org, project, testRun, in, via)
		if aerr != nil {
			s.writeErr(w, aerr)
			return
		}
		writeJSONRaw(w, http.StatusCreated, map[string]any{"data": view})
	default:
		s.writeJSON(w, http.StatusUnsupportedMediaType, &ingest.APIError{
			Status: 415, Code: "unsupported-media-type",
			Message: "run artifacts upload as application/json (stdout/stderr/error) or multipart/form-data (attachments)"})
	}
}

// postRunArtifactMultipart is the attachment lane: every file part
// becomes one global attachment (kind=attachment); the optional form
// fields name (single-part bodies) and environment tag all parts.
// PARTIAL-COMMIT SEMANTICS: parts commit as they parse — a later part's
// failure (oversize, closed run) leaves the earlier parts stored
// (documented; an all-or-nothing batch needs a service-level
// transaction — reported to the lane owner, not silently changed).
func (s *Server) postRunArtifactMultipart(w http.ResponseWriter, r *http.Request,
	org, project, testRun string, via model.RunArtifactSource) {
	mr, err := r.MultipartReader()
	if err != nil {
		s.writeJSON(w, http.StatusBadRequest, &ingest.APIError{Status: 400, Code: "bad-multipart", Message: err.Error()})
		return
	}
	var views []model.RunArtifactView
	environment, nameOverride := "", ""
	var parts int64
	for {
		part, perr := mr.NextPart()
		if errors.Is(perr, io.EOF) {
			break
		}
		if perr != nil {
			var maxBytes *http.MaxBytesError
			status, code := 400, "bad-multipart"
			if errors.As(perr, &maxBytes) {
				status, code = 413, "body-too-large"
			}
			s.writeJSON(w, status, &ingest.APIError{Status: status, Code: code, Message: perr.Error()})
			return
		}
		if part.FileName() == "" {
			val, verr := io.ReadAll(io.LimitReader(part, 1<<20))
			_ = part.Close()
			if verr == nil {
				switch strings.ToLower(part.FormName()) {
				case "environment":
					environment = strings.TrimSpace(string(val))
				case "name":
					nameOverride = strings.TrimSpace(string(val))
				}
			}
			continue
		}
		parts++
		if parts > s.cfg.Limits.MaxMultipartParts {
			s.writeJSON(w, http.StatusRequestEntityTooLarge, &ingest.APIError{
				Status: 413, Code: "too-many-parts",
				Message: "multipart exceeds the part cap; upload fewer attachments per request"})
			return
		}
		content, cerr := io.ReadAll(io.LimitReader(part, s.cfg.Limits.MaxFileBytes+1))
		_ = part.Close()
		if cerr != nil {
			s.writeJSON(w, http.StatusBadRequest, &ingest.APIError{Status: 400, Code: "read-part", Message: cerr.Error()})
			return
		}
		if int64(len(content)) > s.cfg.Limits.MaxFileBytes {
			s.writeJSON(w, http.StatusRequestEntityTooLarge, &ingest.APIError{
				Status: 413, Code: "file-too-large",
				Message: part.FileName() + " exceeds the per-file limit"})
			return
		}
		name := nameOverride
		if parts > 1 {
			name = "" // one override cannot name several parts
		}
		if name == "" {
			name = path.Base(part.FileName())
		}
		in := model.RunArtifactInput{
			Kind: model.RunArtifactAttachment, Name: name,
			Mime: part.Header.Get("Content-Type"), Bytes: content, Environment: environment,
		}
		view, aerr := s.svc.AddRunArtifact(r.Context(), org, project, testRun, in, via)
		if aerr != nil {
			s.writeErr(w, aerr)
			return
		}
		views = append(views, *view)
	}
	if len(views) == 0 {
		s.writeJSON(w, http.StatusBadRequest, &ingest.APIError{Status: 400, Code: "no-artifacts",
			Message:  "the multipart body carried no file parts",
			Guidance: "one file part per global attachment; text kinds (stdout/stderr/error) ride the JSON body"})
		return
	}
	writeJSONRaw(w, http.StatusCreated, map[string]any{"data": views})
}

// handleRunArtifactList answers the globals section (counts + capped
// previews) — the same block the run detail envelope carries. The
// run-visibility boundary gates it like every run-scoped read.
func (s *Server) handleRunArtifactList(w http.ResponseWriter, r *http.Request) {
	if !s.viewerRunVisible(w, r, r.PathValue("project"), r.PathValue("testRun")) {
		return
	}
	// THE ACCESS STAMP (add-access-aware-retention): the globals section
	// read resolved the run.
	s.stampRun(r.PathValue("testRun"))
	sec, aerr := s.svc.RunGlobals(r.Context(), s.org(r), r.PathValue("project"), r.PathValue("testRun"), 0)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": sec})
}

// handleRunArtifactBody serves one artifact's full body: inline TEXT for
// stdout/stderr/error kinds; the blob stream for attachments under the
// ATTACHMENT CLASS serving policy (allowlisted inline types with the
// svg CSP pin, active types inert, everything else downloads — spec 06
// "user HTML is never rendered inline from our origin"). Foreign runs
// and artifacts answer the byte-identical 404s of the tenancy law.
func (s *Server) handleRunArtifactBody(w http.ResponseWriter, r *http.Request) {
	if !s.viewerRunVisible(w, r, r.PathValue("project"), r.PathValue("testRun")) {
		return
	}
	// THE ACCESS STAMP (add-access-aware-retention): the body read
	// resolved the run (a 404 below is the artifact's miss — the object
	// stamps nothing, the run read happened).
	s.stampRun(r.PathValue("testRun"))
	body, contentType, name, hash, inline, aerr := s.svc.RunArtifactBody(r.Context(),
		s.org(r), r.PathValue("project"), r.PathValue("testRun"), r.PathValue("id"))
	if aerr != nil {
		// A bare error is the object's open failing (openspec
		// fix-cold-read-503, R9): a caller who left gets nothing, every
		// other cause is the one error writer's.
		var own *ingest.APIError
		if !errors.As(aerr, &own) && r.Context().Err() != nil {
			s.log.Debug("serve run artifact: the caller left", "testRunId", r.PathValue("testRun"), "id", r.PathValue("id"), "err", aerr.Error())
			return
		}
		s.writeErr(w, aerr)
		return
	}
	defer func() { _ = body.Close() }()
	if !inline {
		// The object's stamp (a byte plane — design §2.2): the ref read
		// off the row the handler just had the service resolve, one
		// primary-key READ (the no-write-per-read law holds — a read,
		// never a write); text kinds serve no object and stamp none.
		var ref string
		if rerr := s.db.Read.QueryRowContext(r.Context(), s.db.Rebind(
			`SELECT ref FROM run_artifacts WHERE id = ? AND deleted_at IS NULL`),
			r.PathValue("id")).Scan(&ref); rerr == nil {
			s.stampRef(ref)
		}
	}

	if inline {
		// Text kinds: the stored (capped) body verbatim — ALWAYS
		// text/plain, never the stored/client mime: the body renders from
		// our origin, so a text/html declaration must not survive to the
		// serving path (the write path forces the stored mime too; both
		// layers, one law — stored XSS). Mutable rows (a later upload
		// replaces the content): always revalidate, never freshness.
		w.Header().Set("Content-Type", ingest.TextArtifactMime)
		w.Header().Set("Cache-Control", "private, no-cache")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.WriteHeader(http.StatusOK)
		_, _ = io.Copy(w, body)
		return
	}

	ct, allowInline := attachmentServeType(name, contentType)
	w.Header().Set("Content-Type", ct)
	w.Header().Set("ETag", quoteETag(hash))
	// MUTABLE ID, mutable bytes: a replace keeps this row's id but swaps
	// the blob — immutable caching would pin a year of stale bytes
	// behind the same URL. Private + no-cache keeps every request
	// revalidating; the content-hash ETag makes a no-change
	// revalidation a free 304.
	w.Header().Set("Cache-Control", "private, no-cache")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if allowInline {
		w.Header().Set("Content-Disposition", "inline")
		attachmentInlineCSP(w, ct)
	} else {
		w.Header().Set("Content-Disposition", "attachment")
		w.Header().Set("Content-Security-Policy", "default-src 'none'")
	}
	if etagMatch(r.Header.Get("If-None-Match"), hash) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	if _, err := io.Copy(w, body); err != nil {
		s.log.Error("serve run artifact", "id", r.PathValue("id"), "err", err)
	}
}

// runGlobalsSection is the shared read the run detail envelope merges
// (routesQuery): nil when the globals plane is empty for the run (the
// envelope key stays absent — parity with every optional section).
func (s *Server) runGlobalsSection(r *http.Request) *model.RunGlobalsSection {
	if s.svc == nil {
		return nil
	}
	sec, aerr := s.svc.RunGlobals(r.Context(), s.org(r), r.PathValue("project"), r.PathValue("testRun"), 0)
	if aerr != nil || sec == nil || sec.Counts.Total == 0 {
		return nil
	}
	return sec
}
