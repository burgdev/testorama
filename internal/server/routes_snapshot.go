// Snapshot API (openspec add-state-snapshots): explicit export/import of
// human-entered project state.
//
//	GET  /api/v1/projects/{p}/snapshot            fresh serialization (same
//	                                               serializer as the job -
//	                                               single source of truth);
//	                                               ?store=1 also persists it
//	                                               as the next meta version
//	                                               ?stored=1  the latest
//	                                               pointer's stored object
//	                                               ?version=N  one stored
//	                                               state-v{N}.json (explicit
//	                                               file)
//	POST /api/v1/projects/{p}/snapshot/import     transformer chain +
//	                                               idempotent upserts
//
// Scope enforcement lives in the auth middleware route table
// (internal/auth/routes.go), mirroring routes_triage. The debounced job
// lane (settings/triage/defect/mute mutation events → meta/{project}/
// state-v{n}.json) is registered on the jobs registry via EnsureJob -
// see registerSnapshotJob below.
package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/snapshot"
)

// Audit actions for the snapshot plane.
const (
	auditSnapshotExport = "snapshot.export"
	auditSnapshotImport = "snapshot.import"
)

// snapshotImportBodyCap bounds the import body (the serializer's own caps
// keep a legal snapshot well under this; 64 MiB leaves headroom for a
// 50k-defect section).
const snapshotImportBodyCap = 64 << 20

// snapshotPlane bundles the state-snapshot machinery (serializer, blob
// store, debounced writer). Built once in initSnapshot; nil on servers
// constructed by hand in tests.
type snapshotPlane struct {
	ser   *snapshot.Serializer
	opts  snapshot.SerializerOptions // the shared, unrestricted options
	store *snapshot.Store
	deb   *snapshot.Debouncer
}

// initSnapshot wires the snapshot plane. Pattern rules resolve through the
// config manager (they deploy with the config dir; the snapshot records
// the resolved view - see internal/snapshot docs).
func (s *Server) initSnapshot() {
	patterns := func(project string) []snapshot.PatternRule {
		if s.cfgMgr == nil {
			return nil
		}
		snap := s.cfgMgr.Current()
		if snap == nil || snap.Dir == nil {
			return nil
		}
		view, err := ops.ResolveRetention(ops.EnvLadder{}, snap.Dir)
		if err != nil {
			return nil
		}
		rules := view.RulesFor(project)
		out := make([]snapshot.PatternRule, 0, len(rules))
		for _, r := range rules {
			out = append(out, snapshot.PatternRule{
				Pattern: r.Pattern, Keep: r.Keep, PurgeAfterDays: r.PurgeAfterDays})
		}
		return out
	}
	ser := snapshot.NewSerializer(s.db, snapshot.SerializerOptions{Patterns: patterns})
	store := snapshot.NewStore(s.store)
	s.snap = &snapshotPlane{ser: ser,
		opts:  snapshot.SerializerOptions{Patterns: patterns},
		store: store,
		deb:   snapshot.NewDebouncer(ser, store, 0, nil)}
}

// registerSnapshotJob puts the debounced snapshot writer on the jobs
// registry - EnsureJob, the post-Start hot-add lane (same pattern as the
// tus janitor). The DB lease makes the lane single-writer across every
// worker process against this database.
func (s *Server) registerSnapshotJob(ctx context.Context) {
	if s.snap == nil {
		return
	}
	if err := s.jobs.EnsureJob(ctx, ops.Job{
		Name:     snapshot.JobName,
		Interval: snapshot.PollInterval,
		Run:      s.snap.deb.Tick,
	}); err != nil {
		s.log.Error("snapshot: job registration failed", "err", err.Error())
	}
}

func (s *Server) routesSnapshot(m *http.ServeMux) {
	p := "/api/v1/projects/{project}"
	m.HandleFunc("GET "+p+"/snapshot", s.handleSnapshotExport)
	m.HandleFunc("POST "+p+"/snapshot/import", s.handleSnapshotImport)
}

// handleSnapshotExport serves the export lanes. The response body is
// always the snapshot document (a file download); X-Testorama-Snapshot-
// Version names the stored version when one was read or written.
//
// Standing-filter visibility (add-user-management slice 3): a bounded
// principal's fresh export is a VIEW - the case/run-derived sections
// (defects + links + scopes, mutes, tracker issues) ship only what the
// boundary admits. The STORED lanes (?stored, ?version) and ?store=1
// are refused under a boundary: stored state documents are complete DR
// artifacts and persisting a bounded view would write a silently
// partial version. Ask a maintainer for state documents.
func (s *Server) handleSnapshotExport(w http.ResponseWriter, r *http.Request) {
	if s.snap == nil {
		s.writeJSON(w, http.StatusServiceUnavailable, &ingest.APIError{Status: 503,
			Code: "snapshot-unavailable", Message: "snapshot plane not wired on this server"})
		return
	}
	project := r.PathValue("project")
	if aerr := s.requireProject(r, project); aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	ctx := r.Context()
	frag, vargs, aerr := s.q.RunBoundary(ctx, auth.OrgFromContext(ctx), project)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	bounded := frag != ""
	boundedRefusal := func() {
		s.writeJSON(w, http.StatusForbidden, &ingest.APIError{Status: 403,
			Code: "snapshot-bounded", Message: "stored snapshots are boundary-free state documents; a bounded export is a view",
			Guidance: "ask a maintainer (or use a bypassing role) to read or persist project state"})
	}
	q := r.URL.Query()
	var (
		body    []byte
		version int
	)
	// Global-read capability (run-5): the instance-global sections are
	// config-plane state the direct routes guard with KindGlobal
	// config:read / plugins:read. A project-scoped reader gets a VIEW with
	// those sections empty; the STORED lanes (complete DR artifacts) and
	// ?store=1 refuse outright - a caller who cannot read global state
	// must neither persist a partial version nor download a full one.
	p := auth.PrincipalFromContext(r.Context())
	globalRead := func(res string) bool {
		if p == nil {
			return false
		}
		return p.InstanceAdmin || p.Grants(auth.Scope{Resource: res, Action: "read"})
	}
	configRead := globalRead("config")
	pluginsRead := globalRead("plugins")
	globalRefusal := func() {
		s.writeJSON(w, http.StatusForbidden, &ingest.APIError{Status: 403,
			Code: "snapshot-global-sections", Message: "stored snapshots carry instance-global config sections; this credential cannot read them",
			Guidance: "ask an operator (or use a config:read / plugins:read capability) for full state documents; a fresh export without them is available without the stored flag"})
	}
	// The uniform lane rule (fix round): the stored lanes and ?store=1
	// are COMPLETE-document surfaces — consuming or persisting one
	// requires BOTH read caps, regardless of what the document happens
	// to carry (no content-derived refusal = no oracle).
	globalDocRead := configRead && pluginsRead
	switch {
	case q.Get("version") != "":
		if bounded {
			boundedRefusal()
			return
		}
		n, err := strconv.Atoi(q.Get("version"))
		if err != nil || n < 1 {
			s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-version",
				Message: "version must be a positive integer"})
			return
		}
		_, b, rerr := s.snap.store.ReadVersion(ctx, project, n)
		if rerr != nil {
			s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "snapshot-not-found",
				Message: fmt.Sprintf("no stored state-v%d.json for project %s", n, project)})
			return
		}
		if !globalDocRead {
			// UNIFORM capability refusal (fix round): whether a stored
			// version carries global rows must not be learnable from the
			// refusal — the stored lanes are complete DR artifacts and
			// require BOTH read caps, regardless of content.
			globalRefusal()
			return
		}
		body, version = b, n
	case q.Get("stored") == "1" || q.Get("stored") == "true":
		if bounded {
			boundedRefusal()
			return
		}
		_, b, p, rerr := s.snap.store.ReadLatest(ctx, project)
		if rerr != nil {
			s.writeErr(w, rerr)
			return
		}
		if p == nil {
			s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "snapshot-not-found",
				Message: "no snapshot stored yet for project " + project})
			return
		}
		if !globalDocRead {
			globalRefusal()
			return
		}
		body, version = b, p.Version
	default:
		if bounded && (q.Get("store") == "1" || q.Get("store") == "true") {
			boundedRefusal()
			return
		}
		ser := s.snap.ser
		if bounded {
			opts := s.snap.opts
			fr, fa := frag, vargs
			opts.Standing = func(context.Context, string) (*snapshot.Boundary, error) {
				return &snapshot.Boundary{RunFrag: fr, Args: fa}, nil
			}
			ser = snapshot.NewSerializer(s.db, opts)
		}
		snap, err := ser.Serialize(ctx, project)
		if err != nil {
			s.writeSnapshotErr(w, err)
			return
		}
		if q.Get("store") == "1" || q.Get("store") == "true" {
			// Persisting is the same uniform rule (fix round): storing is
			// writing the COMPLETE document into the DR chain — a caller
			// who cannot read the global half cannot persist it either,
			// whatever the project currently contains.
			if !globalDocRead {
				globalRefusal()
				return
			}
		} else if !configRead || !pluginsRead {
			// The project-scoped VIEW: global sections ship empty (import
			// of this document is a project-only no-op on those sections).
			if !configRead {
				snap.Sections.Settings = snapshot.SettingsSection{}
				snap.Sections.TemplateVars = snapshot.TemplateVarsSection{}
				snap.Sections.LinkTemplates = snapshot.LinkTemplatesSection{}
				snap.Sections.Trackers = snapshot.TrackersSection{}
			}
			if !pluginsRead {
				snap.Sections.PluginState = snapshot.PluginStateSection{}
			}
		}
		if q.Get("store") == "1" || q.Get("store") == "true" {
			v, _, werr := s.snap.store.Write(ctx, project, snap)
			if werr != nil {
				s.writeErr(w, werr)
				return
			}
			version = v
		}
		body, _ = json.MarshalIndent(snap, "", "  ")
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor:  actorOf(r),
		Action: auditSnapshotExport,
		Target: "project:" + project,
		After:  map[string]any{"version": version, "stored": q.Get("stored") != "" || q.Get("version") != ""},
	})
	if version > 0 {
		w.Header().Set("X-Testorama-Snapshot-Version", strconv.Itoa(version))
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	name := "state-" + project
	if version > 0 {
		name = fmt.Sprintf("state-%s-v%d", project, version)
	} else {
		name = fmt.Sprintf("state-%s-%d", project, time.Now().UnixMilli())
	}
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`.json"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}

// handleSnapshotImport restores a snapshot document: schema-version check
// (future = hard 409), transformer chain, idempotent upserts by stable
// ids. The project row is created when missing, so import works both
// before and after the re-ingest step of the documented restore path.
//
// Instance-global sections (settings, plugin_state, template_vars,
// link_templates, trackers - run-5 HIGH) require the SAME capability the
// direct routes demand (auth/routes.go: config:write / plugins:write on
// the KindGlobal plane): a project-scoped snapshots:write credential must
// not silently expand into instance-global namespaces. Denied sections
// refuse the WHOLE document - nothing lands.
func (s *Server) handleSnapshotImport(w http.ResponseWriter, r *http.Request) {
	if s.snap == nil {
		s.writeJSON(w, http.StatusServiceUnavailable, &ingest.APIError{Status: 503,
			Code: "snapshot-unavailable", Message: "snapshot plane not wired on this server"})
		return
	}
	project := r.PathValue("project")
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, snapshotImportBodyCap))
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			err = &ingest.APIError{Status: 413, Code: "body-too-large",
				Message: "snapshot body over the import cap"}
		} else {
			err = &ingest.APIError{Status: 400, Code: "bad-body", Message: err.Error()}
		}
		s.writeErr(w, err)
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	im := snapshot.NewImporter(s.db, snapshot.ImporterOptions{
		AllowProjectCreate: true,
		// Global-section authorization: the importing principal must hold
		// the plane-scoped write the direct route demands (config:write /
		// plugins:write; global admins and the admin token pass).
		GlobalAuth: func(section string) bool {
			if p == nil {
				return false
			}
			if p.InstanceAdmin {
				return true
			}
			res := "config"
			if section == "plugin_state" {
				res = "plugins"
			}
			return p.Grants(auth.Scope{Resource: res, Action: "write"})
		},
	})
	sum, err := im.Import(r.Context(), project, body)
	if err != nil {
		s.audit.Record(r.Context(), auth.AuditEntry{
			Actor: actorOf(r), Action: auditSnapshotImport, Target: "project:" + project,
			After: map[string]any{"error": err.Error()},
		})
		s.writeSnapshotErr(w, err)
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor:  actorOf(r),
		Action: auditSnapshotImport,
		Target: "project:" + project,
		After:  map[string]any{"schema_version": sum.SchemaVersion, "counts": sum.Counts},
	})
	s.writeJSON(w, http.StatusOK, map[string]any{"data": sum})
}

// writeSnapshotErr maps the package's typed errors onto the API envelope.
func (s *Server) writeSnapshotErr(w http.ResponseWriter, err error) {
	var tooLarge *snapshot.ErrTooLarge
	var badTracker *snapshot.ErrBadTrackerDef
	var deniedGlobals *snapshot.ErrGlobalSectionsDenied
	switch {
	case errors.As(err, &deniedGlobals):
		s.writeJSON(w, http.StatusForbidden, &ingest.APIError{Status: 403, Code: "snapshot-global-sections",
			Message:  "this snapshot carries instance-global config sections the caller's credential does not govern",
			Guidance: "restoring settings, plugin state, template vars, link templates or tracker definitions needs a config:write (plugins:write for plugin state) capability - ask an operator, or import a project-only document"})
	case errors.As(err, &tooLarge):
		s.writeJSON(w, 422, &ingest.APIError{Status: 422, Code: "snapshot-too-large",
			Message:  tooLarge.Error(),
			Guidance: "a snapshot must never be silently incomplete - split the project or prune the section before exporting"})
	case errors.As(err, &badTracker):
		s.writeJSON(w, 422, &ingest.APIError{Status: 422, Code: "snapshot-bad-tracker",
			Message:  badTracker.Error(),
			Guidance: "imported tracker definitions become live egress lanes for the deployment credential - only absolute https base URLs restore; re-create http trackers through the config API"})
	case errors.Is(err, snapshot.ErrFutureVersion):
		s.writeJSON(w, http.StatusConflict, &ingest.APIError{Status: 409, Code: "snapshot-future-version",
			Message:  err.Error(),
			Guidance: "import this snapshot with a testorama version that understands its schema"})
	case errors.Is(err, snapshot.ErrProjectMismatch):
		s.writeJSON(w, http.StatusConflict, &ingest.APIError{Status: 409, Code: "snapshot-project-mismatch",
			Message: err.Error()})
	case errors.Is(err, snapshot.ErrBadJSON):
		s.writeJSON(w, http.StatusBadRequest, &ingest.APIError{Status: 400, Code: "bad-snapshot-json",
			Message: err.Error(), Guidance: "the import body must be a state snapshot document (GET …/snapshot for the shape)"})
	case errors.Is(err, snapshot.ErrBadKind):
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-snapshot", Message: err.Error()})
	default:
		var missing *snapshot.ErrMissingTransformer
		if errors.As(err, &missing) {
			s.writeJSON(w, http.StatusConflict, &ingest.APIError{Status: 409, Code: "snapshot-transform-missing",
				Message: err.Error()})
			return
		}
		s.writeErr(w, err)
	}
}
