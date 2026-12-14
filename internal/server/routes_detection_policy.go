// routes_detection_policy.go — THE DETECTION POLICY'S TWO READS (openspec
// add-policy-picker, design §3 + D5/D6 — Zone S). The policy editor edits
// the project's fingerprint_policy as a FORM and never resolves the
// planes on the client; these are the reads it renders from:
//
//	GET /api/v1/projects/{project}/detection-policy            the effective policy, field by field, with provenance
//	GET /api/v1/projects/{project}/detection-policy/candidates  the live detectors a plane may name (?plane=project)
//
// THE LAWS THIS FILE ENFORCES (each with a test in
// it_detection_policy_reads_test.go):
//
//   - THE SCOPE: both ride project-settings:read — the scope GET
//     /settings rides (viewer-reachable through read:*).
//   - THE UNKNOWN PROJECT: 404 project-not-found — the middleware's own
//     no-leak bytes (never an empty list, never a default-looking policy
//     in place of a refusal); existence — bound to the request's tenant —
//     precedes the plane's shape opinion (the foreign-id law: no route
//     behavior leaks on ids this project does not own).
//   - THE PLANE PARAMETER: this change serves plane=project only (the
//     owner's loop: "add it to THIS project"); an absent plane reads as
//     project, any other plane is the honest 400 bad-plane naming the
//     served plane — the space and org planes get their editors in a
//     later change.
//   - THE UNWIRED POSTURE: a hand-built server (no triage service)
//     answers 503 on both — the detector reads' own posture, never a
//     default-looking answer.
//   - THE DISPLAY LAW: every candidate row carries displayId = DET-
//     <last7>, stamped HERE (never the domain's call — every detector
//     route's law).
//   - THE CANDIDATES ARE METADATA: the port's PolicyCandidate carries
//     the row's identity and generation handles, never the code or the
//     config schema text — the ONE detector read outside the authorship
//     filter (what the PLANE may name, not what the CALLER may author).
package server

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/jsdetector"
)

// detectionPolicyPlane is the one plane the candidates read serves.
const detectionPolicyPlane = "project"

// routesDetectionPolicy mounts the two reads. Called once from
// Server.routes (the shared-wiring mount line in server.go).
func (s *Server) routesDetectionPolicy(m *http.ServeMux) {
	const base = "/api/v1/projects/{project}/detection-policy"
	m.HandleFunc("GET "+base, s.handleDetectionPolicyGet)
	m.HandleFunc("GET "+base+"/candidates", s.handleDetectionPolicyCandidates)
}

// writeDetectionPolicyProjectNotFound is the two reads' one 404, in the
// auth middleware's own no-leak BYTES (writeNoLeakProject): the body is a
// MAP through the one error writer, so the encoder sorts its keys exactly
// as the middleware's map does. Why bytes and not merely the shape: the
// middleware answers a foreign-org project BEFORE either handler runs,
// while an org-bound principal's unknown project reaches the handler —
// if the two writers differed (a struct orders its fields, a map sorts
// its keys) the key order alone would tell "exists in another org" from
// "does not exist" (design §3.3 item 8). The sibling reads' shape
// (status, error, message, guidance) is unchanged.
func (s *Server) writeDetectionPolicyProjectNotFound(w http.ResponseWriter, project string) {
	s.writeJSON(w, http.StatusNotFound, map[string]any{
		"status": http.StatusNotFound, "error": "project-not-found",
		"message":  "project " + fmt.Sprintf("%q", project) + " does not exist",
		"guidance": "create it first or enable TESTORAMA_AUTO_CREATE_PROJECTS"})
}

// detectionPolicyProjectExists answers whether the project row exists
// inside the request's tenant (the unknown-project 404 precedes both
// reads' work). org (when non-empty — the instance scope on an org-less
// project) keys the check on (org, project): a foreign-org project is
// the same 404 as an unknown one — the query plane's spaceExistsRow
// posture (design §3.3 item 8). DEFENCE IN DEPTH: the middleware's
// resolveProjectOrg gate answers a foreign-org project first, and
// projects.id is globally unique, so this closes no live leak — it keeps
// the probe a TENANT read should that gate ever move.
func (s *Server) detectionPolicyProjectExists(r *http.Request, project string) (bool, error) {
	var one int
	q, args := `SELECT 1 FROM projects WHERE id = ?`, []any{project}
	if org := s.org(r); org != "" {
		q += ` AND org_id = ?`
		args = append(args, org)
	}
	err := s.db.Read.QueryRowContext(r.Context(), s.db.Rebind(q), args...).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

// handleDetectionPolicyGet answers the effective detection policy with
// per-field provenance (design §3.1): the resolver's own answer (the
// effective and the inherited value of every knob), the plane that
// answered each, the stored project layer with its dialect, the applied
// planes, the ignored planes, the registry's vocabulary, the bounds the
// form mirrors, and the rewrite recipe for a legacy layer.
func (s *Server) handleDetectionPolicyGet(w http.ResponseWriter, r *http.Request) {
	project := r.PathValue("project")
	exists, err := s.detectionPolicyProjectExists(r, project)
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	if !exists {
		s.writeDetectionPolicyProjectNotFound(w, project)
		return
	}
	if s.tri == nil {
		s.writeErr(w, &ingest.APIError{Status: http.StatusServiceUnavailable, Code: "detection_policy_unavailable",
			Message:  "the detection policy resolver is not wired on this server",
			Guidance: "the triage service is constructed at service construction (cmd/testorama-srv); a reload or restart re-wires it"})
		return
	}
	eff, err := s.tri.EffectiveFingerprintPolicy(r.Context(), project)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"data": eff})
}

// handleDetectionPolicyCandidates answers the live detector rows the
// PLANE may name from the vantage (design §3.2): every row of the
// project's org tier, its CURRENT space tier and its own project tier,
// regardless of the caller's authorship, each with nameable + the
// grammar's reason and its generation handles, plus the kill switch as
// this read saw it.
//
// ADDITIVELY (add-detector-plugin-protocol, design section 6, task 7):
// `plugins` lists every REGISTERED plugin type, whatever its state
// (triage's PluginCandidate rows from the plugin host's current
// describe snapshot; empty when the plugin plane is off), and `tier0`
// is the customs kind's descriptor (design section 7: the project's
// active pattern count from the existing ListCustomPatterns read). Both
// are METADATA ONLY and sit outside any authorship filter, like the js
// rows (D5's ruling): a plugin type is instance metadata the project
// plane may name, not tenant content. jsdetector.PolicyCandidate is not
// edited; the plugin row is triage's own type.
func (s *Server) handleDetectionPolicyCandidates(w http.ResponseWriter, r *http.Request) {
	v := s.detectorVantage(r)
	if v.OrgID == "" {
		// a project the chain cannot resolve — the middleware's own no-leak answer
		s.writeDetectionPolicyProjectNotFound(w, v.ProjectID)
		return
	}
	exists, err := s.detectionPolicyProjectExists(r, v.ProjectID)
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	if !exists {
		s.writeDetectionPolicyProjectNotFound(w, v.ProjectID)
		return
	}
	plane := strings.TrimSpace(r.URL.Query().Get("plane"))
	if plane != "" && plane != detectionPolicyPlane {
		// the served plane's grammar, the mirror of triage's
		// jsPlaneVocabulary(PolicyPlaneProject) — the domain's own
		// InvalidError (the belt under this check) carries the same sentence
		s.writeErr(w, &ingest.APIError{Status: http.StatusBadRequest, Code: "bad-plane",
			Message: fmt.Sprintf("plane=%s is not served here: this read answers the %s plane only (the project plane may name js:g.*, js:s.* and its own js:p.*); the space and org planes get their editors in a later change",
				plane, detectionPolicyPlane),
			Guidance: "read a project's candidates with ?plane=project (or no plane parameter)"})
		return
	}
	svc := s.detectorService()
	rows, err := svc.Candidates(r.Context(), v, plane)
	if err != nil {
		s.writeDetectorErr(w, err)
		return
	}
	if rows == nil {
		rows = []jsdetector.PolicyCandidate{}
	}
	for i := range rows {
		rows[i].DisplayID = jsdetector.DisplayID(rows[i].ID) // the display law — the handler's call
	}
	// THE SWITCH RIDES THE READ, as it rides the listing: the service's own
	// read (RuntimeEnabled), the very one the writes' 409 gate on.
	resp := map[string]any{"data": rows, "plane": detectionPolicyPlane, "runtime": svc.RuntimeEnabled()}
	// THE PLUGIN TYPES AND THE TIER-0 NOTE ride the same read (design
	// sections 6 and 7). The triage service is always constructed with the
	// server (the reads' 503 above is the detector PORT's unwired posture,
	// never a missing domain); a nil on a hand-built server answers the
	// empty array and no descriptor, never a default-looking row.
	if s.tri != nil {
		resp["plugins"] = s.tri.PluginCandidates()
		tier0, terr := s.tri.CustomsKindDescriptor(r.Context(), v.ProjectID)
		if terr != nil {
			s.writeErr(w, asAPIErr(terr))
			return
		}
		resp["tier0"] = tier0
	}
	s.writeJSON(w, http.StatusOK, resp)
}
