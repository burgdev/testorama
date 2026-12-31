// Case-collaboration API routes (openspec add-case-collaboration):
// comments on test cases (list/create/edit/delete + attachment bytes),
// per-case membership (list/put/remove), and the per-case changelog — a
// read over the audit plane. Handlers are thin adapters over
// internal/query's collab surface; scope enforcement lives in the auth
// middleware route table (comments:read rides read:*; comments:write is
// the editor bundle). Every mutation audits with target 'case:<id>' so
// the changelog reads it back.
//
// SSE: every mutation writes a case.* outbox event in the mutation's
// transaction — the /api/v1/events stream broadcasts them on project
// topics with zero extra wiring (the frames carry no run id, so the SSE
// visibility gate passes them like every ops-level frame; the REST reads
// apply the case boundary themselves).
package server

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strings"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/blobstore"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/query"
	"github.com/burgdev/testorama/internal/storage"
)

func (s *Server) routesComments(m *http.ServeMux) {
	p := "/api/v1/projects/{project}/testcases/{case}"

	m.HandleFunc("GET "+p+"/comments", s.handleCommentsList)
	m.HandleFunc("POST "+p+"/comments", s.handleCommentCreate)
	m.HandleFunc("PATCH "+p+"/comments/{id}", s.handleCommentEdit)
	m.HandleFunc("DELETE "+p+"/comments/{id}", s.handleCommentDelete)
	m.HandleFunc("GET "+p+"/comments/{id}/attachments/{hash}", s.handleCommentAttachment)
	m.HandleFunc("GET "+p+"/members", s.handleMembersList)
	m.HandleFunc("PUT "+p+"/members/{user}", s.handleMemberPut)
	m.HandleFunc("DELETE "+p+"/members/{user}", s.handleMemberRemove)
	m.HandleFunc("GET "+p+"/changelog", s.handleCaseChangelog)
}

// hash64Re validates a comment-attachment content address on the wire
// (server-shaped ids only — the serve path never joins client text into
// a storage key).
var hash64Re = regexp.MustCompile(`^[0-9a-f]{64}$`)

// commentAuthor resolves the actor + captured display name of a write.
func commentAuthor(r *http.Request) (actor, name string) {
	p := auth.PrincipalFromContext(r.Context())
	if p == nil {
		return "system", "system"
	}
	return p.Actor(), p.Name
}

// canModerateComments reports the maintainer+ marker for comment
// moderation (non-author deletes): a principal holding project-settings:
// write in this project (the maintainer bundle's marker scope) or the
// admin/anonymous kinds.
func (s *Server) canModerateComments(r *http.Request, project string) bool {
	p := auth.PrincipalFromContext(r.Context())
	if p == nil {
		return false
	}
	if p.Kind == auth.KindAdmin || p.Kind == auth.KindAnonymous {
		return true
	}
	return p.GrantsIn(project, auth.Scope{Resource: "project-settings", Action: "write"})
}

// --- comments ----------------------------------------------------------------------

func (s *Server) handleCommentsList(w http.ResponseWriter, r *http.Request) {
	limit, offset := pageOpts(r.URL.Query().Get("limit"), r.URL.Query().Get("offset"))
	desc := strings.EqualFold(r.URL.Query().Get("order"), "desc")
	items, total, totalRoots, aerr := s.q.ListComments(r.Context(), s.org(r), r.PathValue("project"), r.PathValue("case"), limit, offset, desc)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	if items == nil {
		items = []query.CommentItem{}
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{
		"data": items,
		"page": map[string]any{"limit": limit, "offset": offset, "total": total, "roots": totalRoots},
	})
}

func (s *Server) handleCommentCreate(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Body        string `json:"body"`
		ParentID    string `json:"parentId"`
		Attachments []struct {
			Name string `json:"name"`
			Mime string `json:"mime"`
			Data string `json:"data"` // base64
		} `json:"attachments"`
	}
	// 36 MiB covers the worst legal create (5 × 4 MiB base64 + body).
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 36<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	if len(body.Attachments) > model.MaxCommentAttachments {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-comment-attachments",
			Message: "at most 5 attachments per comment"})
		return
	}
	// Store the bytes first (the ledger-aware door: ONE registry probe for
	// the ≤5 hashes, a registered hash issues no request, any other one
	// write — fix-storage-trust-registered-blobs); the row tx then only
	// records refs + ledger bumps. A failed tx leaves an unreferenced blob
	// the GC orphan sweep reaps — the same failure model as the tus plane.
	var refs []query.CommentInput
	var items []blobstore.Item
	byHash := map[string][]byte{}
	for _, a := range body.Attachments {
		name := strings.TrimSpace(a.Name)
		if name == "" {
			name = "attachment"
		}
		if len(name) > model.MaxCommentAttachmentNameLen {
			s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-comment-attachment",
				Message: "attachment name longer than 256 chars"})
			return
		}
		raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(a.Data))
		if err != nil {
			s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-comment-attachment",
				Message: "attachment data must be base64"})
			return
		}
		if len(raw) == 0 {
			s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-comment-attachment",
				Message: "attachment data is empty"})
			return
		}
		if int64(len(raw)) > model.MaxCommentAttachmentBytes {
			s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-comment-attachment",
				Message: "attachment larger than 4 MiB (before base64)"})
			return
		}
		sum := sha256.Sum256(raw)
		hash := hex.EncodeToString(sum[:])
		if _, seen := byHash[hash]; !seen {
			byHash[hash] = raw
			items = append(items, blobstore.Item{Hash: hash, Size: int64(len(raw)), Content: raw})
		}
		refs = append(refs, query.CommentInput{Name: name, Mime: strings.TrimSpace(a.Mime), Size: int64(len(raw)), Hash: hash})
	}
	if len(items) > 0 {
		if _, err := s.blobs.LandBatch(r.Context(), reqOrg(r), items, blobstore.BatchOptions{Workers: len(items)}); err != nil {
			s.writeErr(w, err)
			return
		}
	}
	actor, name := commentAuthor(r)
	project, caseID := r.PathValue("project"), r.PathValue("case")
	it, aerr := s.q.CreateComment(r.Context(), s.org(r), project, caseID, actor, name, body.Body, refs, strings.TrimSpace(body.ParentID))
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: actorOf(r), Action: model.AuditCommentCreate, Target: "case:" + caseID,
		After: map[string]any{"commentId": it.ID, "attachments": len(refs)}, SourceIP: s.clientIP(r),
	})
	writeJSONRaw(w, http.StatusCreated, map[string]any{"data": it})
}

func (s *Server) handleCommentEdit(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Body string `json:"body"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	actor, _ := commentAuthor(r)
	project, caseID, id := r.PathValue("project"), r.PathValue("case"), r.PathValue("id")
	before, aerr := s.q.GetComment(r.Context(), s.org(r), project, caseID, id)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	it, aerr := s.q.EditComment(r.Context(), s.org(r), project, caseID, id, actor, body.Body)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: actorOf(r), Action: model.AuditCommentEdit, Target: "case:" + caseID,
		Before: map[string]any{"commentId": id, "body": before.Body},
		After:  map[string]any{"commentId": id, "body": it.Body}, SourceIP: s.clientIP(r),
	})
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": it})
}

func (s *Server) handleCommentDelete(w http.ResponseWriter, r *http.Request) {
	project, caseID, id := r.PathValue("project"), r.PathValue("case"), r.PathValue("id")
	moderator := s.canModerateComments(r, project)
	actor, _ := commentAuthor(r)
	if aerr := s.q.DeleteComment(r.Context(), s.org(r), project, caseID, id, actor, moderator); aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: actorOf(r), Action: model.AuditCommentDelete, Target: "case:" + caseID,
		After: map[string]any{"commentId": id, "by": actor}, SourceIP: s.clientIP(r),
	})
	w.WriteHeader(http.StatusNoContent)
}

// handleCommentAttachment streams one attachment's bytes from the blob
// store (content-addressed — immutable caching; the same strict
// inline/download rules as the result-viewer attachments).
func (s *Server) handleCommentAttachment(w http.ResponseWriter, r *http.Request) {
	hash := r.PathValue("hash")
	if !hash64Re.MatchString(hash) {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-attachment-hash",
			Message: "attachment ids are sha256 hex"})
		return
	}
	ref, aerr := s.q.CommentAttachmentRef(r.Context(), s.org(r), r.PathValue("project"), r.PathValue("case"), r.PathValue("id"), hash)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	rc, err := s.store.Get(r.Context(), storage.BlobKey(reqOrg(r), hash))
	if err != nil {
		// The answer by cause (openspec fix-cold-read-503, R9), openAttachment's
		// table: only an object the storage does not have, or a frame its decoder
		// rejects, is the 404; a caller who left gets nothing; the cold root away
		// and a slow storage are the one error writer's.
		switch {
		case errors.Is(err, storage.ErrNotFound), errors.Is(err, storage.ErrCorrupt):
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"status": 404, "error": "comment-attachment-unavailable",
				"message":  "the attachment blob is pruned or missing from storage",
				"guidance": "the comment's attachment list marks it missing (retention may have removed the object)",
			})
		case r.Context().Err() != nil:
			s.log.Debug("serve comment attachment: the caller left", "hash", hash, "err", err.Error())
		default:
			s.writeErr(w, err)
		}
		return
	}
	defer func() { _ = rc.Close() }()
	// THE ACCESS STAMP (add-access-aware-retention, design §2.2 — a byte
	// plane): a read through the comment plane is a read of the blob the
	// comment's ref names — the blob row by (org, hash), the only stamp
	// that could hold an object the comment lane keeps (its reference is
	// the blob's, not a run's).
	s.stampBlob(reqOrg(r), hash)
	ct, inline := attachmentServeType(ref.Name, ref.Mime)
	w.Header().Set("Content-Type", ct)
	// ATTACHMENT CLASS (the serving/caching policy — same contract as the
	// report viewer's serveAttachment): content-addressed by construction
	// (the URL id IS the blob's sha256), so immutable with the content
	// hash as the ETag and a free 304 on revalidation. Default PRIVATE;
	// server.public_attachments opts exactly this class into public for
	// operator-fronted private CDNs.
	w.Header().Set("ETag", quoteETag(hash))
	if s.cfg.PublicAttachments {
		w.Header().Set("Cache-Control", "public, immutable, max-age=31536000")
	} else {
		w.Header().Set("Cache-Control", "private, immutable, max-age=31536000")
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if inline {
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
	if _, err := io.Copy(w, rc); err != nil {
		s.log.Error("serve comment attachment", "hash", hash, "err", err)
	}
}

// --- membership --------------------------------------------------------------------

func (s *Server) handleMembersList(w http.ResponseWriter, r *http.Request) {
	items, aerr := s.q.ListMembers(r.Context(), s.org(r), r.PathValue("project"), r.PathValue("case"))
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	if items == nil {
		items = []query.CaseMemberItem{}
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": items})
}

func (s *Server) handleMemberPut(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Role string `json:"role"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	project, caseID, userID := r.PathValue("project"), r.PathValue("case"), r.PathValue("user")
	actor := actorOf(r)
	it, created, prevRole, aerr := s.q.PutMember(r.Context(), s.org(r), project, caseID, userID, body.Role, actor)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	var before any
	if !created {
		before = map[string]any{"userId": userID, "role": prevRole}
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: actor, Action: model.AuditMemberSet, Target: "case:" + caseID,
		Before: before,
		After:  map[string]any{"userId": userID, "role": it.Role}, SourceIP: s.clientIP(r),
	})
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	writeJSONRaw(w, status, map[string]any{"data": it})
}

func (s *Server) handleMemberRemove(w http.ResponseWriter, r *http.Request) {
	project, caseID, userID := r.PathValue("project"), r.PathValue("case"), r.PathValue("user")
	actor := actorOf(r)
	if aerr := s.q.RemoveMember(r.Context(), s.org(r), project, caseID, userID, actor); aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: actor, Action: model.AuditMemberRemove, Target: "case:" + caseID,
		After: map[string]any{"userId": userID}, SourceIP: s.clientIP(r),
	})
	w.WriteHeader(http.StatusNoContent)
}

// --- changelog ---------------------------------------------------------------------

func (s *Server) handleCaseChangelog(w http.ResponseWriter, r *http.Request) {
	limit, offset := pageOpts(r.URL.Query().Get("limit"), r.URL.Query().Get("offset"))
	items, total, aerr := s.q.CaseChangelog(r.Context(), s.org(r), r.PathValue("project"), r.PathValue("case"), limit, offset)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{
		"data": items,
		"page": map[string]any{"limit": limit, "offset": offset, "total": total},
	})
}

// reqOrg resolves the request org for the comment-attachment blob lane:
// the middleware stamp, with the default-org fallback (the write-org
// law — a write never stamps an empty org).
func reqOrg(r *http.Request) string {
	if org := auth.OrgFromContext(r.Context()); org != "" {
		return org
	}
	return model.DefaultOrgID
}
