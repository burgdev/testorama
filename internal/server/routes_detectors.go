// routes_detectors.go — the JS detector authoring surface (openspec
// add-js-detector-runtime, task 9 — Zone D: THE HTTP CONTRACTS). The
// CRUD/draft/preview/activate lifecycle over the port the detector
// domain implements (internal/jsdetector — Zone B's handoff wires it
// with SetJSDetectorService; until then the unwired fallback below
// keeps the surface's shape).
//
// Surface (every route hangs off the VANTAGE project):
//
//	GET    /api/v1/projects/{project}/detectors                 list what the caller could author (?tier= narrows)
//	POST   /api/v1/projects/{project}/detectors                 create: meta + the first draft
//	GET    /api/v1/projects/{project}/detectors/{id}            the row + the generations trail
//	PATCH  /api/v1/projects/{project}/detectors/{id}            meta update
//	DELETE /api/v1/projects/{project}/detectors/{id}            soft delete (204)
//	POST   /api/v1/projects/{project}/detectors/{id}/drafts     a new generation (201)
//	POST   /api/v1/projects/{project}/detectors/{id}/preview    the two-pass preview (200 | 422 | 429)
//	POST   /api/v1/projects/{project}/detectors/{id}/activate   activate a draft (ACL re-check, audit, notify)
//
// THE LAWS THIS FILE ENFORCES (the spec's scenarios, each with a test):
//
//   - THE TENANCY PROBE: {id} resolves through the stamped org and the
//     vantage's tiers (org-tier rows through any project of the org,
//     space-tier rows through a member project, project-tier rows
//     through their own project); every miss — malformed, unknown,
//     soft-deleted, another org's, another tier's — is ONE 404 body.
//     The probe precedes every port call, so the route batteries hold
//     before the wiring lands and after.
//   - THE BLIND 403: the authorship floor (no tier authorable) answers
//     BEFORE the probe — a filtered space admin's write on a
//     nonexistent id and on a live row reads the same. On the {id}
//     routes the TIER's lack (some tiers held, not this row's) is the
//     ONE 404 — the same bytes as a nonexistent id and as the reads of
//     that row; the tier's 403 (WHO + the tier's requirement, never the
//     slug) answers CREATE only, where it precedes the key lookup.
//     Reads never 403 here: an unauthorable row is simply not found (404).
//   - THE KILL SWITCH: the four writes answer 409 carrying the switch's
//     name and the off state; reads and listings stay answerable — and
//     the LISTING CARRIES THE SWITCH (capabilities.runtime, stamped here
//     from the service's own read): a verb that is disabled names its
//     reason before the first write's 409 reveals it.
//   - THE PREVIEW: 200 with the counts/samples/verdict; a mismatching
//     second pass answers 422 detector_preview_nondeterministic with
//     the two differing keys; the overflow answers 429
//     detector_preview_rate_limited + Retry-After. The 200's counters
//     tell a draft that does not COMPILE (compileError: where) from one
//     that THROWS (errorCount, firstError) from one that lawfully
//     DECLINES everything (declinedCount) — never a silent zero.
//   - THE DISPLAY LAW: every response's detector carries displayId =
//     DET-<last7> (the handler stamps it — never the domain's call).
//   - THE AUDIT: every authoring action leaves an audit row; the
//     activation's carries the re-seed obligation ("JS detector DET-X
//     activated — N projects under this org re-seed") — the org-admin
//     notification is the domain's detector.generation.activated outbox
//     row (Zone B emits it in the activation's transaction; Zone E
//     routes it — notify/model.go + visibility.go's governance branch).
//
// THE SCOPES (internal/auth/routes.go): writes project-settings:write
// (the maintainer+ floor — the org admin is content-blind there), reads
// project-settings:read (viewer-reachable; the handler scopes to what
// the caller could author). The MCP surface is RULED OUT for this slice
// (design.md item 6).
package server

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/burgdev/testorama/internal/auth"
	dbqueries "github.com/burgdev/testorama/internal/db/queries"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/jsdetector"
)

// detectorBodyCap bounds one authoring body (the code cap is 64 KiB;
// the schema and meta ride the same body — 1 MiB leaves room for the
// stored-text config schema without opening a memory lane).
const detectorBodyCap = 1 << 20

// routesDetectors mounts the authoring surface. Called once from
// Server.routes (the shared-wiring mount line in server.go).
func (s *Server) routesDetectors(m *http.ServeMux) {
	const base = "/api/v1/projects/{project}/detectors"
	m.HandleFunc("GET "+base, s.handleDetectorList)
	m.HandleFunc("POST "+base, s.handleDetectorCreate)
	m.HandleFunc("GET "+base+"/{id}", s.handleDetectorGet)
	m.HandleFunc("PATCH "+base+"/{id}", s.handleDetectorUpdate)
	m.HandleFunc("DELETE "+base+"/{id}", s.handleDetectorDelete)
	m.HandleFunc("POST "+base+"/{id}/drafts", s.handleDetectorDraft)
	m.HandleFunc("POST "+base+"/{id}/preview", s.handleDetectorPreview)
	m.HandleFunc("POST "+base+"/{id}/activate", s.handleDetectorActivate)
}

// SetJSDetectorService wires the port — cmd/testorama-srv/serve.go's
// one line (the wiring lane's handoff: the *triage.Service, or an
// adapter over it, implementing jsdetector.Service). Nil restores the
// unwired fallback. The handlers read the field per request, so wiring
// after construction is safe (the mux patterns are already mounted).
func (s *Server) SetJSDetectorService(svc jsdetector.Service) { s.jsDet = svc }

// detectorService answers the wired port or the unwired fallback.
func (s *Server) detectorService() jsdetector.Service {
	if s.jsDet != nil {
		return s.jsDet
	}
	return unwiredDetectorService{}
}

// unwiredDetectorService is the port's fallback before the handoff:
// the SHAPE of a switched-off deployment with no registry. Authorship
// answers the full set (with no registry there is nothing to authorize
// — the tenancy probe still bounds every {id} route, and nothing a
// principal could learn differs from the wired OFF state); the switch
// reads OFF so the writes answer the documented 409; every read that
// gets past the probe answers 503 (the registry is not wired).
type unwiredDetectorService struct{}

func (unwiredDetectorService) RuntimeEnabled() bool { return false }

func (unwiredDetectorService) Authorship(context.Context, jsdetector.Vantage) (jsdetector.Capabilities, error) {
	return jsdetector.Capabilities{Org: true, Space: true, Project: true}, nil
}

func (unwiredDetectorService) List(context.Context, jsdetector.Vantage, string) ([]jsdetector.Detector, error) {
	return nil, jsdetector.ErrUnavailable
}

// Candidates is the unwired fallback's shape for the detection policy's
// candidates read (add-policy-picker D5): no registry is wired, so the
// read answers the same 503 as the in-vantage reads — never an empty
// list in place of a refusal.
func (unwiredDetectorService) Candidates(context.Context, jsdetector.Vantage, string) ([]jsdetector.PolicyCandidate, error) {
	return nil, jsdetector.ErrUnavailable
}

func (unwiredDetectorService) Get(context.Context, jsdetector.Vantage, string) (*jsdetector.Detector, error) {
	return nil, jsdetector.ErrUnavailable
}

func (unwiredDetectorService) Create(context.Context, jsdetector.Vantage, jsdetector.CreateInput) (*jsdetector.Detector, error) {
	return nil, jsdetector.ErrUnavailable
}

func (unwiredDetectorService) UpdateMeta(context.Context, jsdetector.Vantage, string, jsdetector.MetaInput) (*jsdetector.Detector, error) {
	return nil, jsdetector.ErrUnavailable
}

func (unwiredDetectorService) Delete(context.Context, jsdetector.Vantage, string) error {
	return jsdetector.ErrUnavailable
}

func (unwiredDetectorService) Draft(context.Context, jsdetector.Vantage, string, jsdetector.DraftInput) (*jsdetector.Generation, error) {
	return nil, jsdetector.ErrUnavailable
}

func (unwiredDetectorService) Preview(context.Context, jsdetector.Vantage, string, jsdetector.PreviewInput) (*jsdetector.Preview, error) {
	return nil, jsdetector.ErrUnavailable
}

func (unwiredDetectorService) Activate(context.Context, jsdetector.Vantage, string, jsdetector.ActivateInput) (*jsdetector.Activation, error) {
	return nil, jsdetector.ErrUnavailable
}

// --- the request's vantage + the tenancy probe --------------------------------------

// detectorVantage renders the request's scope for the port: the stamped
// org, the entry project and the acting principal.
func (s *Server) detectorVantage(r *http.Request) jsdetector.Vantage {
	v := jsdetector.Vantage{OrgID: s.org(r), ProjectID: r.PathValue("project")}
	if p := auth.PrincipalFromContext(r.Context()); p != nil {
		v.Actor = p.Actor()
		v.OrgRole = p.OrgRole
		v.InstanceAdmin = p.InstanceAdmin
		if p.Kind == auth.KindUser {
			v.UserID = p.ID
		}
	}
	if v.Actor == "" {
		v.Actor = "anonymous"
	}
	return v
}

// resolveDetectorID answers the full det_ id behind {id}: the id itself
// when well-formed, else the DET-<last7> badge's unique live row in the
// stamped org (00053's suffix expression, so the suffix index answers;
// zero or several rows → "", ok=false — the badge never guesses).
func (s *Server) resolveDetectorID(ctx context.Context, org, raw string) (string, bool) {
	raw = strings.TrimSpace(raw)
	if jsdetector.ValidID(raw) {
		return raw, true
	}
	tail, ok := jsdetector.ParseBadge(raw)
	if !ok {
		return "", false
	}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT id FROM js_detectors WHERE org_id = ? AND UPPER(SUBSTR(id, LENGTH(id) - 6, 7)) = ? AND deleted_at IS NULL`), org, tail)
	if err != nil {
		return "", false // a store failure resolves nothing (the 404 is uniform)
	}
	defer func() { _ = rows.Close() }()
	var id string
	n := 0
	for rows.Next() {
		if err := rows.Scan(&id); err != nil {
			return "", false
		}
		n++
	}
	if err := rows.Err(); err != nil {
		return "", false
	}
	if n != 1 {
		return "", false
	}
	return id, true
}

// projectSpace answers the project's CURRENT space ("" = ungrouped or
// unknown project — the space tier never matches then).
func (s *Server) projectSpace(ctx context.Context, project string) string {
	var space sql.NullString
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT space_id FROM projects WHERE id = ?`), project).Scan(&space); err != nil {
		return ""
	}
	return space.String
}

// detectorInVantage reports whether a live row belongs to the vantage
// project's tiers: the org tier (every project of the org), the space
// tier (the project's current space) or the project tier (the project
// itself).
func detectorInVantage(tier, ownerID, project, space string) bool {
	switch tier {
	case jsdetector.TierOrg:
		return true
	case jsdetector.TierSpace:
		return space != "" && ownerID == space
	case jsdetector.TierProject:
		return ownerID == project
	}
	return false
}

// writeDetectorNotFound is THE one 404 of the surface — byte-identical
// for a malformed, unknown, soft-deleted, foreign-org or out-of-vantage
// id (existence is not leakable data).
func (s *Server) writeDetectorNotFound(w http.ResponseWriter) {
	s.writeErr(w, &ingest.APIError{Status: http.StatusNotFound, Code: "detector-not-found",
		Message:  "detector not found in this project's scope",
		Guidance: "address a detector through a project of its tier — an org-tier row through any project of the org, a space-tier row through a member project, a project-tier row through its own project"})
}

// writeDetectorBlind403 is the authorship FLOOR's refusal: WHO was
// refused and the law, never a tier's row. It precedes the probe, so a
// write against a nonexistent id reads the same as one against a live
// row — the spec's blind-403 oracle. THE REFUSAL IS AUDITED (the seam
// review's finding): on the wire this floor always lands before the
// domain's own re-check, so the audit row lives here — actor, method,
// path; never the slug (the audit stays as blind as the body).
func (s *Server) writeDetectorBlind403(r *http.Request, w http.ResponseWriter, actor string) {
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: actor, Action: "detector.refuse", Target: r.Method + " " + r.URL.Path,
		After:    map[string]any{"reason": "authorship floor", "status": 403},
		SourceIP: s.clientIP(r),
	})
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusForbidden)
	_ = json.NewEncoder(w).Encode(&ingest.APIError{Status: http.StatusForbidden, Code: "forbidden",
		Message: fmt.Sprintf("%s may not author JS detectors here: authorship requires the org owner (org tier), "+
			"a space admin bypassing standing filters on every member project (space tier) or a project maintainer/admin (project tier)", actor),
		Guidance: "ask the org owner, or hold an unfiltered maintainer-or-above grant on a project of this org"})
}

// writeDetectorTier403 is the TIER's refusal — CREATE only: there the
// tier check runs before the key lookup, so the body names WHO and the
// tier's requirement and says nothing about any slug. On the {id}
// routes the tier's lack is THE ONE 404 (detectorTarget): a 403 after
// the probe would reveal that the row exists.
func writeDetectorTier403(w http.ResponseWriter, actor, tier string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusForbidden)
	_ = json.NewEncoder(w).Encode(&ingest.APIError{Status: http.StatusForbidden, Code: "forbidden",
		Message:  fmt.Sprintf("%s may not author %s-tier detectors: %s", actor, tier, jsdetector.Requirement(tier)),
		Guidance: "the tier narrows inside the org: the org tier is the owner's, the space tier an unfiltered space admin's, the project tier a maintainer's"})
}

// detectorOffError is the kill switch's 409: the switch's name and the
// off state (create/draft/preview/activate; reads and listings stay
// answerable).
func detectorOffError() *ingest.APIError {
	return &ingest.APIError{Status: http.StatusConflict, Code: "js_detectors_off",
		Message:  "the JS detector runtime is off (" + jsdetector.KillSwitchKey + " is unset or false): create, draft, preview and activate are refused",
		Guidance: "an operator flips " + jsdetector.KillSwitchKey + " (TESTORAMA_TRIAGE_JS_DETECTORS) — the engine never instantiates while it is off; the registry stays readable"}
}

// writeDetectorErr maps the port's error classes onto statuses (the
// 1:1 table of internal/jsdetector's error values).
func (s *Server) writeDetectorErr(w http.ResponseWriter, err error) {
	var (
		forbidden *jsdetector.ForbiddenError
		invalid   *jsdetector.InvalidError
		conflict  *jsdetector.ConflictError
		limited   *jsdetector.RateLimitedError
	)
	var apiErr *ingest.APIError
	switch {
	case errors.As(err, &forbidden):
		apiErr = &ingest.APIError{Status: http.StatusForbidden, Code: "forbidden",
			Message: forbidden.Error(), Guidance: "the tier narrows inside the org; the refusal names the requirement"}
	case errors.As(err, &limited):
		secs := int(limited.RetryAfter / time.Second)
		if secs < 1 {
			secs = 1
		}
		apiErr = &ingest.APIError{Status: http.StatusTooManyRequests, Code: "detector_preview_rate_limited",
			Message:           "another preview for this org is running; one preview per org runs at a time",
			Guidance:          "retry after the Retry-After interval; consumer batches and the seed job drain first (the preview rides the pool's lowest priority)",
			RetryAfterSeconds: secs}
	case errors.Is(err, jsdetector.ErrRuntimeOff):
		apiErr = detectorOffError()
	case errors.As(err, &conflict):
		apiErr = &ingest.APIError{Status: http.StatusConflict, Code: conflict.Code, Message: conflict.Message}
	case errors.As(err, &invalid):
		apiErr = &ingest.APIError{Status: http.StatusBadRequest, Code: "invalid-detector", Message: invalid.Error()}
	case errors.Is(err, jsdetector.ErrNotFound):
		s.writeDetectorNotFound(w)
		return
	case errors.Is(err, jsdetector.ErrUnavailable):
		apiErr = &ingest.APIError{Status: http.StatusServiceUnavailable, Code: "detector_registry_unavailable",
			Message:  "The JS detector registry is not wired on this server.",
			Guidance: "the runtime's adapter is constructed at service construction (cmd/testorama-srv); a reload or restart re-wires it"}
	default:
		var ae *ingest.APIError
		if errors.As(err, &ae) {
			apiErr = ae
		} else {
			s.writeErr(w, err) // the opaque 500 with a correlation id
			return
		}
	}
	s.writeErr(w, apiErr)
}

// detectorTarget is the {id} routes' prelude: the service, the vantage
// and the probed row. write=false is a READ — an unauthorable row is
// simply not found (reads never 403 at the handler). write=true is an
// AUTHORING action — the blind floor precedes the probe (the same 403
// for a nonexistent id), then the probe; the switch follows it.
// UNAUTHORABLE AT ITS TIER, read or write, is the ONE 404.
func (s *Server) detectorTarget(w http.ResponseWriter, r *http.Request, write bool) (jsdetector.Service, jsdetector.Vantage, dbqueries.JsDetector, bool) {
	var zero dbqueries.JsDetector
	v := s.detectorVantage(r)
	if v.OrgID == "" {
		// A project the chain cannot resolve (the operator principal on
		// a ghost project) — the middleware's own no-leak answer.
		s.writeJSON(w, http.StatusNotFound, &ingest.APIError{Status: http.StatusNotFound, Code: "project-not-found",
			Message:  "project " + fmt.Sprintf("%q", v.ProjectID) + " does not exist",
			Guidance: "create it first or enable TESTORAMA_AUTO_CREATE_PROJECTS"})
		return nil, v, zero, false
	}
	svc := s.detectorService()
	// ONE authorship resolution: before the probe for writes (the blind
	// floor), after it for reads (an unknown id answers the 404 without
	// a store round-trip) — never twice.
	var caps jsdetector.Capabilities
	authorize := func(ctx context.Context) bool {
		var err error
		caps, err = svc.Authorship(ctx, v)
		if err != nil {
			s.writeDetectorErr(w, err)
			return false
		}
		return true
	}
	if write {
		if !authorize(r.Context()) {
			return nil, v, zero, false
		}
		if caps.None() {
			s.writeDetectorBlind403(r, w, v.Actor)
			return nil, v, zero, false
		}
	}
	id, ok := s.resolveDetectorID(r.Context(), v.OrgID, r.PathValue("id"))
	if !ok {
		s.writeDetectorNotFound(w)
		return nil, v, zero, false
	}
	q := dbqueries.NewRebind(s.db.Read, s.db.Rebind)
	row, err := q.GetJSDetector(r.Context(), v.OrgID, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			s.writeDetectorNotFound(w)
			return nil, v, zero, false
		}
		s.writeErr(w, err)
		return nil, v, zero, false
	}
	if !detectorInVantage(row.Tier, row.OwnerID, v.ProjectID, s.projectSpace(r.Context(), v.ProjectID)) {
		s.writeDetectorNotFound(w)
		return nil, v, zero, false
	}
	if !write && !authorize(r.Context()) {
		return nil, v, zero, false
	}
	if !caps.Has(row.Tier) {
		// THE TIER'S LACK IS THE 404, on every {id} verb (the opus review's
		// LOW): an actor with SOME tiers writing a live row of a tier they
		// lack must read the same bytes as the same call on a nonexistent
		// id — a tier 403 here revealed that the row existed while its reads
		// answered 404. The tier 403 survives on CREATE alone (the tier
		// check runs BEFORE the key lookup there — nothing to leak).
		s.writeDetectorNotFound(w)
		return nil, v, zero, false
	}
	if write && !svc.RuntimeEnabled() {
		s.writeErr(w, detectorOffError())
		return nil, v, zero, false
	}
	return svc, v, row, true
}

// decodeDetectorBody parses one authoring body (an empty body is the
// empty object — the preview/activate verbs take optional handles).
func (s *Server) decodeDetectorBody(w http.ResponseWriter, r *http.Request, into any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, detectorBodyCap))
	if err := dec.Decode(into); err != nil {
		if errors.Is(err, io.EOF) {
			return true // no body = {}
		}
		s.writeJSON(w, http.StatusBadRequest, &ingest.APIError{Status: http.StatusBadRequest, Code: "bad-json",
			Message:  "the body must be a JSON object",
			Guidance: err.Error()})
		return false
	}
	return true
}

// validateCreate is the create body's shape law (the domain re-checks
// what it cares about; the HTTP boundary refuses what it can name).
func validateCreate(in *jsdetector.CreateInput) *jsdetector.InvalidError {
	in.Tier = strings.TrimSpace(in.Tier)
	in.Slug = strings.TrimSpace(in.Slug)
	in.Name = strings.TrimSpace(in.Name)
	if !jsdetector.ValidTier(in.Tier) {
		return &jsdetector.InvalidError{Field: "tier", Message: "tier must be one of org, space, project"}
	}
	if !jsdetector.ValidSlug(in.Slug) {
		return &jsdetector.InvalidError{Field: "slug", Message: fmt.Sprintf("slug must be a lowercase kebab segment (alphanumeric head, no dots, ≤%d chars)", jsdetector.MaxSlugLen)}
	}
	if in.Name == "" {
		in.Name = in.Slug
	}
	if len(in.Name) > 200 {
		return &jsdetector.InvalidError{Field: "name", Message: "name must be at most 200 bytes"}
	}
	if err := validateCode(in.Code); err != nil {
		return err
	}
	if in.ConfigSchema != "" && !json.Valid([]byte(in.ConfigSchema)) {
		return &jsdetector.InvalidError{Field: "configSchema", Message: "configSchema is stored text and must be empty or valid JSON (the config JSON Schema, authored as text)"}
	}
	return nil
}

// validateCode is the code cap: non-empty, ≤ MaxCodeBytes, valid UTF-8.
func validateCode(code string) *jsdetector.InvalidError {
	if code == "" {
		return &jsdetector.InvalidError{Field: "code", Message: "code is required (the script the generation stores)"}
	}
	if len(code) > jsdetector.MaxCodeBytes {
		return &jsdetector.InvalidError{Field: "code", Message: fmt.Sprintf("code exceeds the %d-byte cap (%d bytes)", int64(jsdetector.MaxCodeBytes), len(code))}
	}
	if !utf8.ValidString(code) {
		return &jsdetector.InvalidError{Field: "code", Message: "code must be valid UTF-8"}
	}
	return nil
}

// --- handlers --------------------------------------------------------------------------

func (s *Server) handleDetectorList(w http.ResponseWriter, r *http.Request) {
	v := s.detectorVantage(r)
	if v.OrgID == "" {
		s.writeDetectorNotFound(w)
		return
	}
	tier := strings.TrimSpace(r.URL.Query().Get("tier"))
	if tier != "" && !jsdetector.ValidTier(tier) {
		s.writeErr(w, &ingest.APIError{Status: http.StatusBadRequest, Code: "invalid-detector",
			Message: "tier must be one of org, space, project"})
		return
	}
	svc := s.detectorService()
	caps, err := svc.Authorship(r.Context(), v)
	if err != nil {
		s.writeDetectorErr(w, err)
		return
	}
	// THE SWITCH ON THE LISTING: the service knows it (RuntimeEnabled —
	// the very read the writes' 409 gate on, so the two can never
	// disagree); the handler stamps it. Authorship is untouched by the
	// switch: the tier booleans above stay the law's answer either way.
	caps.Runtime = svc.RuntimeEnabled()
	rows, err := svc.List(r.Context(), v, tier)
	if err != nil {
		s.writeDetectorErr(w, err)
		return
	}
	if rows == nil {
		rows = []jsdetector.Detector{}
	}
	for i := range rows {
		rows[i].DisplayID = jsdetector.DisplayID(rows[i].ID)
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"data": rows, "capabilities": caps})
}

func (s *Server) handleDetectorCreate(w http.ResponseWriter, r *http.Request) {
	v := s.detectorVantage(r)
	if v.OrgID == "" {
		s.writeJSON(w, http.StatusNotFound, &ingest.APIError{Status: http.StatusNotFound, Code: "project-not-found",
			Message:  "project " + fmt.Sprintf("%q", v.ProjectID) + " does not exist",
			Guidance: "create it first or enable TESTORAMA_AUTO_CREATE_PROJECTS"})
		return
	}
	svc := s.detectorService()
	// The floor precedes the body: a non-author learns nothing from a
	// malformed body, a duplicate slug or a taken key.
	caps, err := svc.Authorship(r.Context(), v)
	if err != nil {
		s.writeDetectorErr(w, err)
		return
	}
	if caps.None() {
		s.writeDetectorBlind403(r, w, v.Actor)
		return
	}
	var in jsdetector.CreateInput
	if !s.decodeDetectorBody(w, r, &in) {
		return
	}
	in.Tier = strings.TrimSpace(in.Tier)
	if !jsdetector.ValidTier(in.Tier) {
		s.writeDetectorErr(w, &jsdetector.InvalidError{Field: "tier", Message: "tier must be one of org, space, project"})
		return
	}
	if !caps.Has(in.Tier) {
		writeDetectorTier403(w, v.Actor, in.Tier)
		return
	}
	if !svc.RuntimeEnabled() {
		s.writeErr(w, detectorOffError())
		return
	}
	if verr := validateCreate(&in); verr != nil {
		s.writeDetectorErr(w, verr)
		return
	}
	det, err := svc.Create(r.Context(), v, in)
	if err != nil {
		s.writeDetectorErr(w, err)
		return
	}
	det = stampDetector(det)
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: v.Actor, Action: "detector.create", Target: "detector:" + det.ID,
		After: map[string]any{"displayId": det.DisplayID, "type": det.Type, "tier": det.Tier,
			"slug": det.Slug, "draftGenerationId": det.DraftGenerationID},
		SourceIP: s.clientIP(r),
	})
	s.writeJSON(w, http.StatusCreated, map[string]any{"data": det})
}

func (s *Server) handleDetectorGet(w http.ResponseWriter, r *http.Request) {
	svc, v, row, ok := s.detectorTarget(w, r, false)
	if !ok {
		return
	}
	det, err := svc.Get(r.Context(), v, row.ID)
	if err != nil {
		s.writeDetectorErr(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"data": stampDetector(det)})
}

func (s *Server) handleDetectorUpdate(w http.ResponseWriter, r *http.Request) {
	svc, v, row, ok := s.detectorTarget(w, r, true)
	if !ok {
		return
	}
	var in jsdetector.MetaInput
	if !s.decodeDetectorBody(w, r, &in) {
		return
	}
	if in.Name == nil && in.Description == nil && in.ConfigSchema == nil {
		s.writeErr(w, &ingest.APIError{Status: http.StatusBadRequest, Code: "invalid-detector",
			Message: "the body names nothing to update (name, description, configSchema)"})
		return
	}
	det, err := svc.UpdateMeta(r.Context(), v, row.ID, in)
	if err != nil {
		s.writeDetectorErr(w, err)
		return
	}
	det = stampDetector(det)
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: v.Actor, Action: "detector.update", Target: "detector:" + det.ID,
		Before:   map[string]any{"name": row.Name, "description": row.Description},
		After:    map[string]any{"displayId": det.DisplayID, "name": det.Name, "description": det.Description},
		SourceIP: s.clientIP(r),
	})
	s.writeJSON(w, http.StatusOK, map[string]any{"data": det})
}

func (s *Server) handleDetectorDelete(w http.ResponseWriter, r *http.Request) {
	svc, v, row, ok := s.detectorTarget(w, r, true)
	if !ok {
		return
	}
	if err := svc.Delete(r.Context(), v, row.ID); err != nil {
		s.writeDetectorErr(w, err)
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: v.Actor, Action: "detector.delete", Target: "detector:" + row.ID,
		Before:   map[string]any{"displayId": jsdetector.DisplayID(row.ID), "type": jsdetector.TypeName(row.Tier, row.Slug), "tier": row.Tier},
		SourceIP: s.clientIP(r),
	})
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleDetectorDraft(w http.ResponseWriter, r *http.Request) {
	svc, v, row, ok := s.detectorTarget(w, r, true)
	if !ok {
		return
	}
	var in jsdetector.DraftInput
	if !s.decodeDetectorBody(w, r, &in) {
		return
	}
	if verr := validateCode(in.Code); verr != nil {
		s.writeDetectorErr(w, verr)
		return
	}
	gen, err := svc.Draft(r.Context(), v, row.ID, in)
	if err != nil {
		s.writeDetectorErr(w, err)
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: v.Actor, Action: "detector.draft", Target: "detector:" + row.ID,
		After: map[string]any{"displayId": jsdetector.DisplayID(row.ID), "generationId": gen.ID,
			"codeHashPrefix": gen.CodeHashPrefix, "codeBytes": gen.CodeBytes},
		SourceIP: s.clientIP(r),
	})
	s.writeJSON(w, http.StatusCreated, map[string]any{"data": gen})
}

func (s *Server) handleDetectorPreview(w http.ResponseWriter, r *http.Request) {
	svc, v, row, ok := s.detectorTarget(w, r, true)
	if !ok {
		return
	}
	var in jsdetector.PreviewInput
	if !s.decodeDetectorBody(w, r, &in) {
		return
	}
	pv, err := svc.Preview(r.Context(), v, row.ID, in)
	if err != nil {
		s.writeDetectorErr(w, err)
		return
	}
	pv.DisplayID = jsdetector.DisplayID(row.ID)
	// THE AUDIT ROW carries the three zero causes apart too: which draft
	// previewed is as much a compile verdict (and where) as a tally.
	previewAudit := map[string]any{"displayId": pv.DisplayID, "generationId": pv.GenerationID, "n": pv.N,
		"mergeCount": pv.MergeCount, "splitCount": pv.SplitCount, "mismatched": pv.Mismatched,
		"errorCount": pv.ErrorCount, "declinedCount": pv.DeclinedCount}
	if pv.CompileError != nil {
		previewAudit["compileError"] = pv.CompileError.Message
		previewAudit["compileLine"], previewAudit["compileColumn"] = pv.CompileError.Line, pv.CompileError.Column
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: v.Actor, Action: "detector.preview", Target: "detector:" + row.ID,
		After:    previewAudit,
		SourceIP: s.clientIP(r),
	})
	if pv.Mismatched || pv.Mismatch != nil {
		m := pv.Mismatch
		msg := "the shuffled second pass disagreed with the ordered pass — the script is not deterministic and never activates"
		if m != nil {
			msg = fmt.Sprintf("%s (result %s: ordered key %q, shuffled key %q)", msg, m.ResultID, m.OrderedKey, m.ShuffledKey)
		}
		s.writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
			"status": http.StatusUnprocessableEntity, "error": "detector_preview_nondeterministic",
			"message":  msg,
			"guidance": "a detector sees one result at a time through key(result) and nothing of the batch — no batch position, no accumulated state, no clock or randomness; fix the script and preview again",
			"preview":  pv,
		})
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"data": pv})
}

func (s *Server) handleDetectorActivate(w http.ResponseWriter, r *http.Request) {
	svc, v, row, ok := s.detectorTarget(w, r, true)
	if !ok {
		return
	}
	var in jsdetector.ActivateInput
	if !s.decodeDetectorBody(w, r, &in) {
		return
	}
	res, err := svc.Activate(r.Context(), v, row.ID, in)
	if err != nil {
		s.writeDetectorErr(w, err)
		return
	}
	det := stampDetector(res.Detector)
	display := jsdetector.DisplayID(row.ID)
	msg := fmt.Sprintf("JS detector %s activated — %d projects under this org re-seed", display, res.ReseedProjects)
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: v.Actor, Action: "detector.activate", Target: "detector:" + row.ID, Org: v.OrgID,
		After: map[string]any{"displayId": display, "type": jsdetector.TypeName(row.Tier, row.Slug), "tier": row.Tier,
			"generationId": det.ActiveGenerationID, "reseedProjects": res.ReseedProjects, "message": msg},
		SourceIP: s.clientIP(r),
	})
	s.writeJSON(w, http.StatusOK, map[string]any{"data": det, "reseedProjects": res.ReseedProjects, "message": msg})
}

// stampDetector pins the display law on a port answer: displayId = DET-
// <last7> regardless of what the domain filled (never the domain's call).
func stampDetector(d *jsdetector.Detector) *jsdetector.Detector {
	if d == nil {
		return d
	}
	d.DisplayID = jsdetector.DisplayID(d.ID)
	return d
}
