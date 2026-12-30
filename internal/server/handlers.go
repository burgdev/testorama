package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/storage"
)

// checkBatchCap is the upload routes' B5-01b guard (add-chunked-uploads):
// a decoded batch above limits.max_batch_files is refused before ingest —
// one batch is one write transaction, and an over-cap batch holds the
// instance-global SQLite writer for minutes at the 50k shape. The refusal
// reuses the ingest seam's shared envelope (cap named + chunking guidance)
// and rides the hot-reloadable limits manager. ok=false means answered.
func (s *Server) checkBatchCap(w http.ResponseWriter, files []ingest.FileInput) bool {
	maxBatch := s.limits().MaxBatchFiles
	if maxBatch <= 0 || len(files) <= maxBatch {
		return true
	}
	// writeErr (not writeJSON): the error writer stamps X-Max-Batch-Files
	// from the envelope's BatchCap — the machine-readable cap.
	s.writeErr(w, ingest.BatchTooLargeError(maxBatch))
	return false
}

// handleProjectUpload is the canonical default path (spec 02): batch upload
// that auto-resolves the testRun by external_ref and auto-finishes it unless
// ?live=1.
func (s *Server) handleProjectUpload(w http.ResponseWriter, r *http.Request) {
	s.limited(func(w http.ResponseWriter, r *http.Request) {
		project := r.PathValue("project")
		files, form, ok := s.decodeUpload(w, r)
		if !ok {
			return
		}
		if !s.checkBatchCap(w, files) {
			return
		}
		s.ingestDetached(w, r, ingest.BatchRequest{
			Project:      project,
			ExternalRef:  form.testRunRef,
			Title:        form.title,
			Live:         r.URL.Query().Get("live") == "1",
			Files:        files,
			Executor:     executorHeader(r),
			Lease:        leaseHeader(r),
			Space:        form.space,
			PusherUserID: s.pusherUserID(r),
		})
	})(w, r)
}

// handleTestRunUpload serves live transports (explicit testRun id).
func (s *Server) handleTestRunUpload(w http.ResponseWriter, r *http.Request) {
	s.limited(func(w http.ResponseWriter, r *http.Request) {
		project := r.PathValue("project")
		testRun := r.PathValue("testRun")
		files, _, ok := s.decodeUpload(w, r)
		if !ok {
			return
		}
		if !s.checkBatchCap(w, files) {
			return
		}
		s.ingestDetached(w, r, ingest.BatchRequest{
			Project:      project,
			TestRunID:    testRun,
			Files:        files,
			Executor:     executorHeader(r),
			Lease:        leaseHeader(r),
			Space:        spaceParam(r),
			PusherUserID: s.pusherUserID(r),
		})
	})(w, r)
}

// handleResultPost is the per-result lane (live): one/many result JSONs.
// The executor header rides the same way — a result-only lane can be a
// wrapper's only transport, and any batch may be its first.
func (s *Server) handleResultPost(w http.ResponseWriter, r *http.Request) {
	s.limited(func(w http.ResponseWriter, r *http.Request) {
		project := r.PathValue("project")
		testRun := r.PathValue("testRun")
		files, _, ok := s.decodeUpload(w, r)
		if !ok {
			return
		}
		if !s.checkBatchCap(w, files) {
			return
		}
		s.ingestDetached(w, r, ingest.BatchRequest{
			Project:      project,
			TestRunID:    testRun,
			Files:        files,
			Executor:     executorHeader(r),
			Lease:        leaseHeader(r),
			Space:        spaceParam(r),
			PusherUserID: s.pusherUserID(r),
		})
	})(w, r)
}

// ingestDetached runs one ACCEPTED batch on a context detached from the
// request (openspec add-storage-backpressure, design section 3) and answers
// a client that waits. The routes have read the body and checked the cap by
// the time they call it: from here the batch lands whatever the client
// does — its going away, timing out or cancelling cancels nothing (the
// request's values are kept on context.WithoutCancel) — and the client's
// retry converges (every file answers noop). The batch's life is bounded by
// [ingest] batch_timeout (its expiry the budget 429) and tied to the
// server's lifecycle: Close gives it the shutdown grace (ingestGrace) to
// finish, then cancels it and waits for it (ingestWG). The
// handler selects the batch's answer, or the client's departure, and
// writes nothing to a client that left. Two Info lines per batch: the
// acceptance (project, files, ref) and the finish (outcome, batch id,
// testrun), the latter saying when the client was already gone.
func (s *Server) ingestDetached(w http.ResponseWriter, r *http.Request, req ingest.BatchRequest) {
	org := s.org(r)
	s.log.Info("ingest: batch accepted",
		"project", req.Project, "files", len(req.Files), "ref", req.ExternalRef, "method", r.Method, "path", r.URL.Path)
	// The batch owns its context: the cancel and the lifecycle hook live as
	// long as the batch does (the goroutine below releases both), never as
	// long as the handler — a handler returning because its client left
	// must cancel nothing.
	ictx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), s.ingestBudget)
	stop := context.AfterFunc(s.baseCtx, cancel) //nolint:contextcheck // the server's own lifecycle ends the batch BY DESIGN (add-storage-backpressure, design section 3): the request's context is detached on purpose

	type answer struct {
		res  *ingest.BatchResult
		aerr *ingest.APIError
	}
	ch := make(chan answer, 1)
	// The end-of-batch lines go through one arbiter (ingest_farewell.go): the
	// handler's "continues" and the goroutine's "finished" (or "finished
	// without its client") are decided AND printed under one mutex, so no
	// interleaving prints a continuation after an end.
	farewell := &batchFarewell{}
	s.ingestWG.Add(1)
	go func() {
		defer s.ingestWG.Done()
		defer stop()
		defer cancel()
		res, aerr := s.svc.IngestBatch(ictx, org, req)
		ch <- answer{res, aerr}
		outcome, batchID, testRun := "committed", "", ""
		if aerr != nil {
			outcome, batchID = aerr.Code, aerr.BatchID
		}
		if res != nil {
			batchID, testRun = res.BatchID, res.TestRunID
		}
		farewell.finish(s.log, "outcome", outcome, "batchId", batchID, "testRun", testRun)
	}()

	select {
	case a := <-ch:
		if a.aerr != nil {
			s.writeErr(w, a.aerr)
			return
		}
		s.writeJSON(w, http.StatusOK, a.res)
	case <-r.Context().Done():
		farewell.depart(s.log, "project", req.Project, "files", len(req.Files), "ref", req.ExternalRef)
	}
}

// handleLandedHashes is the resume seam's probe route (add-chunked-uploads
// B5-02): POST a set of sha256 content hashes, get back the subset that
// already landed in the named testrun — the per-run content-dedup
// identity (fix-upload-dedup). A resuming uploader skips those files
// client-side: already-committed chunks are never re-POSTed, so a re-run
// writes no new upload_files shadow rows for landed work.
func (s *Server) handleLandedHashes(w http.ResponseWriter, r *http.Request) {
	// An empty body is a legal SHAPE-ONLY probe (the tenancy matrix's
	// foreign-id walks POST with no payload): decode it as an empty hash
	// set and let the run resolution answer 404 for a foreign/unknown id —
	// ownership must never hinge on body shape.
	var body struct {
		Hashes []string `json:"hashes"`
	}
	if raw, rerr := io.ReadAll(http.MaxBytesReader(w, r.Body, 64<<20)); rerr == nil && len(raw) > 0 {
		if jerr := json.Unmarshal(raw, &body); jerr != nil {
			s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: jerr.Error()})
			return
		}
	}
	if len(body.Hashes) > 250000 {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "too-many-hashes",
			Message: fmt.Sprintf("probe carries %d hashes; the cap is 250000 — split the probe", len(body.Hashes))})
		return
	}
	landed, aerr := s.svc.LandedHashes(r.Context(), s.org(r), r.PathValue("project"), r.PathValue("testRun"), body.Hashes)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"landed": landed})
}

// handleTestRunCreate is the explicit testRun create (external_ref required).
// Idempotent: a re-create of the same (project, external_ref) answers 200
// with the existing testRun, not 201. The body may carry the WRAPPER's
// executor context — it lands on the testRun AT CREATION, before any test
// results import, so every finish path inherits it.
func (s *Server) handleTestRunCreate(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ExternalRef string          `json:"external_ref"`
		Title       string          `json:"title"`
		Executor    json.RawMessage `json:"executor"`
		// Space is the explicit space segment (slug, id, or the reserved
		// "general") for a first-sight project mint — the CLI's resolve
		// handshake is often a push's FIRST call (add-push-space-default).
		Space string `json:"space"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	view, created, err := s.svc.CreateTestRun(r.Context(), s.org(r), r.PathValue("project"),
		body.ExternalRef, body.Title, body.Executor, body.Space, s.pusherUserID(r))
	if err != nil {
		s.writeErr(w, err)
		return
	}
	if created {
		s.writeJSON(w, http.StatusCreated, view)
	} else {
		s.writeJSON(w, http.StatusOK, view)
	}
}

// leaseHeader reads the upload-lease handshake flag off an upload
// request (openspec add-upload-lease): X-Testrun-Lease: 1 says this
// batch opens-or-refreshes the resolved run's lease in its own
// transaction — the uploader session's per-batch refresh.
func leaseHeader(r *http.Request) bool { return r.Header.Get("X-Testrun-Lease") == "1" }

// pusherUserID resolves the pushing USER for the mint-time space
// resolution (openspec add-push-space-default, resolution 3): the
// session user directly, or a PERSONAL token's owner (api_keys.created_by
// = "user:<id>" — the owner's law: "if user (or token) belongs to only
// one space"). "" for every identity-free lane: admin-issued keys
// (created_by "admin"), the admin token, auth=none anonymous — those
// keep today's ungrouped default.
func (s *Server) pusherUserID(r *http.Request) string {
	p := auth.PrincipalFromContext(r.Context())
	if p == nil {
		return ""
	}
	switch p.Kind {
	case auth.KindUser:
		return p.ID
	case auth.KindKey:
		if s.keys == nil || p.KeyID == "" {
			return ""
		}
		rec, err := s.keys.Get(r.Context(), s.org(r), p.KeyID)
		if err != nil || rec == nil {
			return "" // unresolvable owner: no identity tier, never a failed push
		}
		owner, ok := strings.CutPrefix(rec.CreatedBy, "user:")
		if !ok {
			return "" // admin-issued key ("admin" / operator actor): no user identity
		}
		return owner
	default:
		return "" // admin token, anonymous/none-mode
	}
}

// executorHeader reads the wrapper's executor context off an upload
// request: zip POSTs carry no form fields, so X-Testrun-Executor (the JSON
// executor object) is the transport-independent carrier — it lands on the
// testRun at arrival in ANY batch (first batch included, where the batch
// itself creates the run).
func executorHeader(r *http.Request) json.RawMessage {
	return json.RawMessage(r.Header.Get("X-Testrun-Executor"))
}

// handleFinish is the explicit finish (agents finish on CI step end). The
// body is {executor?, status?} per spec 02: status is an informational
// agent hint — NOT finish_reason (the verdict is derived normatively, so it
// is accepted and ignored) — while executor context is stored on the
// testRun. An optional finish_reason must be in the normative enum.
func (s *Server) handleFinish(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Executor     json.RawMessage `json:"executor"`
		Status       string          `json:"status"`        // informational; ignored (spec 02: not finish_reason)
		FinishReason string          `json:"finish_reason"` // optional; validated against the enum
	}
	_ = body.Status
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil &&
		!errors.Is(err, io.EOF) {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	view, err := s.svc.FinishTestRun(r.Context(), s.org(r), r.PathValue("project"), r.PathValue("testRun"),
		body.FinishReason, body.Executor)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, view)
}

// handleClose moves a testRun to closed (API action; uploads then 409+quarantine).
func (s *Server) handleClose(w http.ResponseWriter, r *http.Request) {
	view, err := s.svc.CloseTestRun(r.Context(), s.org(r), r.PathValue("project"), r.PathValue("testRun"))
	if err != nil {
		s.writeErr(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, view)
}

// handleBatchStatus reports per-file outcomes of a batch (agent acks).
func (s *Server) handleBatchStatus(w http.ResponseWriter, r *http.Request) {
	view, err := s.svc.BatchView(r.Context(), s.org(r), r.PathValue("id"))
	if err != nil {
		s.writeErr(w, err)
		return
	}
	if view == nil {
		// INV-1A (add-invariants-fixes): the unified upload-not-found
		// refusal. Byte-identical to the auth middleware's
		// ResolveUploadProject refusal (writeAuthErr's map encoding — both
		// ride json.Encoder, so key order and the trailing newline match):
		// a foreign-batch 404 and an unknown-batch 404 must never differ by
		// bytes, or the pair is a batch-existence oracle. Keep the map
		// literal, NOT an APIError struct — struct field order encodes
		// differently and re-opens the split.
		s.writeJSON(w, 404, map[string]any{"status": 404, "error": "batch-not-found",
			"message": "no such upload batch"})
		return
	}
	s.writeJSON(w, http.StatusOK, view)
}

// handleStorageDelete is the M0 manual delete: drops the testRun's stored
// objects (raw + derived + the quarantine prefix of earlier builds) while
// the DB index keeps history. Content-addressed blobs are shared and are
// NOT deleted. A PACK (openspec add-ingest-batch-packs, design §8) keeps
// the blobs' law for the attachment bytes inside it: it goes with the run
// when no live attachment or run-artifact row names a member, stays
// otherwise, and the response counts the kept packs as `retained` beside
// `deleted`.
func (s *Server) handleStorageDelete(w http.ResponseWriter, r *http.Request) {
	testRun := r.PathValue("testRun")
	prefix := fmt.Sprintf("p/%s/l/%s", r.PathValue("project"), testRun)
	// Both roots are listed before anything is deleted (add-cold-storage-
	// tier, design §6.2): a cold root that cannot answer deletes nothing.
	roots := []storage.Storage{s.store}
	cold := storage.ColdOf(s.store)
	if err := s.coldPacksReachable(r.Context(), cold, testRun); err != nil {
		s.writeErr(w, err)
		return
	}
	if cold != nil {
		roots = append(roots, cold.Store())
	}
	var keys []string
	at := map[string][]storage.Storage{}
	for i, root := range roots {
		objs, err := root.List(r.Context(), prefix)
		if err != nil {
			if i > 0 {
				// The cold root's listing (openspec fix-cold-read-503, R6): one
				// answer for one condition. A configured cold root that refuses its
				// listing is the cold root away, for a run with or without a cold
				// pack (the marker's look passes a bucket that allows HEAD and
				// denies LIST); a slow one keeps its own verdict — the writer asks
				// the verdicts before the cold root. The hot root's failure keeps
				// its own answer.
				err = fmt.Errorf("%w: %w", storage.ErrColdUnavailable, err)
			}
			s.writeErr(w, err)
			return
		}
		for _, o := range objs {
			if !strings.HasPrefix(o.Key, prefix+"/") {
				continue
			}
			if len(at[o.Key]) == 0 {
				keys = append(keys, o.Key)
			}
			at[o.Key] = append(at[o.Key], root)
		}
	}
	deleted, retained := 0, 0
	for _, key := range keys {
		if storage.IsPackKey(key) {
			held, herr := ops.PackHeld(r.Context(), s.db, key)
			if herr != nil {
				s.writeErr(w, herr)
				return
			}
			if held {
				retained++
				continue
			}
		}
		gone := true
		for _, root := range at[key] {
			if derr := root.Delete(r.Context(), key); derr != nil {
				gone = false
			}
		}
		if gone {
			deleted++
		}
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"prefix": prefix, "deleted": deleted, "retained": retained})
}

// coldPacksReachable refuses a manual delete of a run with a cold pack
// while the cold root is unset or its marker is absent (an unmounted disk
// lists nothing, which would read as "deleted"). A marker's look that
// FAILS is the cold root away too (openspec fix-cold-read-503, R6): the
// error is wrapped in storage.ErrColdUnavailable, as absent wraps it, so
// the writer answers the one 503 for the condition — and a slow root,
// which carries its verdict beside the sentinel, keeps storage-slow.
func (s *Server) coldPacksReachable(ctx context.Context, cold *storage.Cold, testRun string) error {
	var n int
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) FROM raw_packs WHERE testrun_id = ? AND place = 'cold'`), testRun).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		return nil
	}
	if cold == nil {
		return storage.ErrColdUnavailable
	}
	marked, err := cold.HasMarker(ctx)
	if err != nil {
		return fmt.Errorf("%w: %w", storage.ErrColdUnavailable, err)
	}
	if !marked {
		return storage.ErrColdUnavailable
	}
	return nil
}

// handleHealth reports liveness, DB reachability and the disk alarm state.
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	out := map[string]any{"status": "ok", "db": "ok"}
	if err := s.db.Read.PingContext(r.Context()); err != nil {
		out["status"] = "degraded"
		out["db"] = "unreachable" // no driver/DSN text in responses (spec 02)
		s.log.Error("health: db ping", "err", err.Error())
	}
	if s.checker != nil {
		if _, err := s.checker.CheckDisk(r.Context()); err != nil {
			out["disk"] = map[string]any{"error": err.Error()}
		} else {
			st := s.checker.State(s.cfg.DiskCapRatio)
			out["disk"] = st
			if st.Over {
				out["status"] = "degraded"
			}
		}
	}
	code := http.StatusOK
	if out["status"] != "ok" {
		code = http.StatusServiceUnavailable
	}
	s.writeJSON(w, code, out)
}

// handleFiles is this spec's file-serving contract (spec 03): GET /files/{ref}
// streams stored bytes. Disposition is attachment except for the strict
// image/video/zip-report allowlist (spec 02 security notes).
//
// USER-CONTENT DOMAIN (add-security-gates 8.14): when the domain knob
// is set, DOCUMENT-CAPABLE refs (HTML/XHTML/SVG — hint or extension)
// redirect to a freshly minted signed URL on the content host instead
// of streaming from here. This handler runs BEHIND the auth middleware
// — the redirect mints only for principals who may read the ref. The
// disposition laws follow the bytes to the content host (serveFileBytes
// is the shared core); non-document bytes keep serving same-origin
// (the scope law: only attacker-controllable document bytes move).
func (s *Server) handleFiles(w http.ResponseWriter, r *http.Request) {
	ref := r.PathValue("ref")
	if err := validateFileRef(ref); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-ref", Message: err.Error()})
		return
	}
	if !filesRefAllowed(ref) {
		// Namespace allowlist (audit run-2, openspec add-files-namespace-guard):
		// only p/{project}/… (isolated by auth.FilesRoute) and content-addressed
		// blobs/{sha256} (unguessable capability URLs) may be served. meta/ state
		// snapshots and tus-staging/ bytes are guessable and project-coupled,
		// and so is every future namespace until explicitly allowed here. The
		// refusal is byte-identical to a storage miss: no namespace oracle.
		s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "not-found", Message: "no such object"})
		return
	}
	// SERVE-TIME TENANCY on blob refs (fix-b4-musts B4-03): unguessable
	// answers guessing, it does not answer REVOCATION (a user removed from
	// the project keeps every blob URL they ever saw, forever) or the
	// cross-tenant existence oracle (200-vs-404 on a known hash). A blob
	// serves only while a LIVE attachment row references its hash in the
	// caller's org, in a project the caller can read; every miss is the
	// byte-identical storage-miss 404. Operator principals keep the bare
	// lane. URLs are unchanged.
	if org, hash, isBlob := blobRefParts(ref); isBlob {
		if !s.blobServedFor(r, org, hash) {
			s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "not-found", Message: "no such object"})
			return
		}
	}
	if s.contentActive() && documentCapableFile(ref, r.URL.Query().Get("type")) {
		s.contentRedirect(w, r, "/files/"+ref)
		return
	}
	s.serveFileBytes(w, r, ref)
}

// blobRefRe is the blob-ref grammar: the org-scoped
// {org}/blobs/{64 hex} tenancy layout and the legacy flat blobs/{hash}.
var blobRefRe = regexp.MustCompile(`^(?:(org_[0-9A-HJKMNP-TVWXYZ]{26})/)?blobs/([0-9a-f]{64})$`)

// blobRefParts splits a blob ref into (ref-org, hash, isBlob). The
// ref-org is "" for the legacy flat layout.
func blobRefParts(ref string) (org, hash string, isBlob bool) {
	m := blobRefRe.FindStringSubmatch(ref)
	if m == nil {
		return "", "", false
	}
	return m[1], m[2], true
}

// blobServedFor is B4-03's serve-time decision. The bare lane: the
// OPERATOR principals — the admin token and none-mode anonymous (no
// org stamp, the instance plane). An UNRESTRICTED KEY is NOT the bare
// lane: api_keys' empty project list means every project OF ITS ORG
// (the middleware stamps that org), so it runs the org lane with no
// project predicate. Every other principal needs a LIVE reference: an
// attachments row (deleted_at IS NULL) carrying the hash in the
// caller's org, inside a project the principal can read (org-wide for
// members and org-unrestricted keys; the scoped list for project-
// scoped keys/PATs). An org-scoped ref whose org segment is not the
// caller's own refuses too — a tenant fetches its OWN storage keys.
func (s *Server) blobServedFor(r *http.Request, refOrg, hash string) bool {
	p := auth.PrincipalFromContext(r.Context())
	if p == nil {
		return false
	}
	if p.OrgID == "" && p.Kind != auth.KindUser && p.AllProjects() {
		return true // the operator lane (admin token / none-mode)
	}
	org := auth.OrgFromContext(r.Context())
	if org == "" {
		return false // no tenant stamp, no tenant lane
	}
	if refOrg != "" && refOrg != org {
		return false // foreign org's storage key
	}
	// The readable-project predicate: an org member reads every in-org
	// project (AllowedProject's law — the org gate owns the boundary);
	// an org-unrestricted key likewise; otherwise the principal's
	// scoped list decides (project key, project-scoped PAT).
	where, args := "hash = ? AND deleted_at IS NULL AND org_id = ?", []any{hash, org}
	if p.OrgRole == "" && (p.Kind != auth.KindKey || len(p.Projects) != 0) {
		if len(p.Projects) == 0 {
			return false // role-less user with no overrides: nothing to read
		}
		ph := make([]string, 0, len(p.Projects))
		for _, pr := range p.Projects {
			ph = append(ph, "?")
			args = append(args, pr)
		}
		where += " AND project_id IN (" + strings.Join(ph, ",") + ")"
	}
	var one int
	err := s.db.Read.QueryRowContext(r.Context(), s.db.Rebind(
		`SELECT 1 FROM attachments WHERE `+where+` LIMIT 1`), args...).Scan(&one)
	return err == nil
}

// serveFileBytes streams one servable-namespace ref with the serving
// contract (mime + disposition laws). Shared by the app-plane
// handleFiles (behind auth) and the user-content plane (behind the
// signature) — one law, two authorization seams.
func (s *Server) serveFileBytes(w http.ResponseWriter, r *http.Request, ref string) {
	rc, err := s.store.Get(r.Context(), ref)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "not-found", Message: "no such object"})
		} else {
			s.writeErr(w, err)
		}
		return
	}
	defer rc.Close()
	// THE ACCESS STAMP (add-access-aware-retention, design §2.2 — a byte
	// plane): the /files plane's blob-keyed serves stamp the blob row by
	// (org, hash) — the plane serves a blob only while a live attachments
	// row carries the hash, so the read is a reader's access to that
	// shared object, and the blob's stamp propagates to every run whose
	// live ref names it. A p/{project} ref resolves no object row and
	// stamps nothing; a storage miss served nothing and stamps nothing.
	// Shared by the app plane (behind auth) and the user-content plane
	// (behind the signature) — one law, two authorization seams.
	s.stampRef(ref)
	mime, inline := serveType(ref, r.URL.Query().Get("type"))
	// AUTHENTICATED USER CONTENT, NEVER CACHED (add-audit-fixes-4
	// finding 9): /files/{ref} rides the app plane's auth and the
	// user-content plane's signature, but NEITHER plane is a shared-cache
	// surface — a proxy or browser cache retaining these bytes would
	// outlive the credential that authorized them (revoked key, expired
	// signature). private + no-store under every deployment shape, the
	// serveAttachmentRow class one plane over (that row carries ETag +
	// no-cache for its revalidation loop; this surface has no validator,
	// so nothing may be retained at all).
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Content-Type", mime)
	if inline {
		w.Header().Set("Content-Disposition", "inline")
	} else {
		w.Header().Set("Content-Disposition", "attachment")
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if _, err := io.Copy(w, rc); err != nil {
		s.log.Error("serve file", "ref", ref, "err", err)
	}
}

// serveType maps a storage key to its content type and inline-ability.
// hint (from ?type=, the attachment's declared mime) may only unlock inline
// for the strict image/video allowlist — everything else stays attachment.
func serveType(ref string, hint string) (mime string, inline bool) {
	if hint != "" && inlineAllowed(hint) {
		return hint, true
	}
	lower := strings.ToLower(ref)
	switch {
	case strings.HasSuffix(lower, ".png"):
		return "image/png", true
	case strings.HasSuffix(lower, ".jpg"), strings.HasSuffix(lower, ".jpeg"):
		return "image/jpeg", true
	case strings.HasSuffix(lower, ".gif"):
		return "image/gif", true
	case strings.HasSuffix(lower, ".webp"):
		return "image/webp", true
	case strings.HasSuffix(lower, ".svg"):
		return "image/svg+xml", false // SVG can execute script — never inline
	case strings.HasSuffix(lower, ".mp4"):
		return "video/mp4", true
	case strings.HasSuffix(lower, ".webm"):
		return "video/webm", true
	case strings.HasSuffix(lower, ".zip"):
		return "application/zip", true // zip-report type (spec 02 allowlist)
	case strings.HasSuffix(lower, ".json"):
		return "application/json", false
	case strings.HasSuffix(lower, ".xml"):
		return "application/xml", false
	case strings.HasSuffix(lower, ".txt"), strings.HasSuffix(lower, ".log"):
		return "text/plain; charset=utf-8", false
	default:
		return "application/octet-stream", false
	}
}

func inlineAllowed(mime string) bool {
	switch strings.ToLower(strings.TrimSpace(mime)) {
	case "image/png", "image/jpeg", "image/gif", "image/webp",
		"video/mp4", "video/webm", "application/zip": // zip-report (spec 02)
		return true
	}
	return false
}

func validateFileRef(ref string) error {
	for _, seg := range strings.Split(ref, "/") {
		if seg == "" || seg == "." || seg == ".." {
			return fmt.Errorf("invalid ref")
		}
	}
	return nil
}

// filesRefRe is the /files namespace allowlist: ONLY project-scoped
// p/{project}/… refs and content-addressed blob refs match — the
// org-scoped {org}/blobs/{64 lowercase hex} tenancy layout
// (add-orgs-tenancy rule 7b; the org segment is pinned to the org_
// grammar, so the pattern widens nothing) and the legacy flat
// blobs/{hash} shape (pre-tenancy dev roots). Everything else — meta/,
// tus-staging/, and any future prefix — is refused by handleFiles with
// the storage-miss 404.
var filesRefRe = regexp.MustCompile(
	`^p/[^/]+(?:/.+)?$|^org_[0-9A-HJKMNP-TVWXYZ]{26}/blobs/[0-9a-f]{64}$|^blobs/[0-9a-f]{64}$`)

// filesRefAllowed reports whether ref is in a servable namespace.
func filesRefAllowed(ref string) bool { return filesRefRe.MatchString(ref) }
