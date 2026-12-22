// Schedule API (openspec add-scheduling): project-scoped schedule CRUD
// (cron or every-N+anchor cadences) and the scheduler tick's server
// wiring. The entity + tick live in internal/schedule; this file mounts
// the surface, bridges the tick's audit/event hooks, and — the core
// rule — fires every due action as the EXISTING remote-import job shape
// (importsPlane + ops registry + runRemoteImport): no new execution
// path exists here. The tick itself is one jobs-registry job
// ("schedule.tick", 30 s cadence, DB-leased single writer), registered
// lazily like the notify lane: a deployment with no schedules keeps the
// jobs table untouched; the first schedule (or rows at boot) starts it.
//
// Surface (scopes schedules:read | schedules:write — write rides the
// maintainer bundle: a schedule fires server-side fetches with
// server-held credentials, the imports:write sensitivity):
//
//	GET    /api/v1/projects/{p}/schedules            list (with next-run)
//	POST   /api/v1/projects/{p}/schedules            create
//	GET    /api/v1/projects/{p}/schedules/{id}       one
//	PUT    /api/v1/projects/{p}/schedules/{id}       update (full replace)
//	DELETE /api/v1/projects/{p}/schedules/{id}       delete
//	POST   /api/v1/projects/{p}/schedules/{id}/enable
//	POST   /api/v1/projects/{p}/schedules/{id}/disable
package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/ids"
	"github.com/burgdev/testorama/internal/importfmt"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/netguard"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/schedule"
)

// scheduleTickPoll is the scheduler tick cadence on the jobs registry:
// schedules are minute-class cadences (the every floor is 1 m), so a 30 s
// tick fires slots within half a minute of their due time.
const scheduleTickPoll = 30 * time.Second

// scheduleBodyCap bounds the CRUD request bodies (small JSON docs).
const scheduleBodyCap = 1 << 20

// schedulePlane owns the schedule store + scheduler and the lazy
// jobs-registry lane (the notifyPlane pattern).
type schedulePlane struct {
	store *schedule.Store
	sched *schedule.Scheduler

	jobs     *ops.Registry
	jobsCtx  context.Context
	jobsOnce sync.Once
	log      *slog.Logger
}

// routesSchedules constructs the plane, mounts the CRUD surface and
// wires the tick's fire hook. The registry lane starts separately on
// worker-role processes (registerScheduleJob).
func (s *Server) routesSchedules(m *http.ServeMux) {
	store := schedule.NewStore(s.db)
	audit := s.audit
	// Deployment-wide catch-up policy from the environment (boot-fail
	// loudness matches the other TESTORAMA_* knobs — serve validates, this
	// is the hand-built-config last resort; default skip).
	policy, perr := schedule.CatchupFromEnv(nil)
	if perr != nil {
		s.log.Error("schedules: TESTORAMA_SCHEDULE_CATCHUP invalid; default skip kept", "err", perr.Error())
		policy = schedule.CatchupSkip
	}
	alertAfter, aerr := schedule.AlertAfterFromEnv(nil)
	if aerr != nil {
		s.log.Error("schedules: TESTORAMA_SCHEDULE_ALERT_AFTER invalid; default kept", "err", aerr.Error())
		alertAfter = schedule.DefaultAlertAfter
	}
	s.schedules = &schedulePlane{
		store: store,
		sched: schedule.NewScheduler(store, s.fireScheduleImport, schedule.SchedulerOptions{
			Log: s.log, Policy: policy, AlertAfter: alertAfter,
			Event: func(ctx context.Context, eventType, projectID string, payload map[string]any) {
				// Outbox write for the notify router (project-scoped;
				// best-effort — the router's own at-least-once contract).
				e := schedule.OutboxEvent(projectID, payload)
				raw, err := json.Marshal(payload)
				if err != nil {
					return
				}
				_, _ = s.db.Write.ExecContext(ctx, s.db.Rebind(
					`INSERT INTO event_outbox (id, event_type, project_id, testrun_id, actor, payload, created_at)
					 VALUES (?, ?, ?, ?, ?, ?, ?)`),
					e.ID, e.Type, e.ProjectID, e.TestRunID, e.Actor, raw, e.CreatedAt)
			},
			Audit: func(ctx context.Context, actor, action, target string, before, after any) {
				audit.Record(ctx, auth.AuditEntry{Actor: actor, Action: action,
					Target: target, Before: before, After: after})
			},
		}),
	}

	p := "/api/v1/projects/{project}/schedules"
	m.HandleFunc("GET "+p, s.handleSchedulesList)
	m.HandleFunc("POST "+p, s.handleScheduleCreate)
	m.HandleFunc("GET "+p+"/{id}", s.handleScheduleGet)
	m.HandleFunc("PUT "+p+"/{id}", s.handleScheduleUpdate)
	m.HandleFunc("DELETE "+p+"/{id}", s.handleScheduleDelete)
	m.HandleFunc("POST "+p+"/{id}/enable", s.handleScheduleEnable)
	m.HandleFunc("POST "+p+"/{id}/disable", s.handleScheduleDisable)
}

// registerScheduleJob arms the tick lane on worker-role processes and
// starts it when schedules already exist (restart with rows). With no
// rows nothing registers — the lane starts with the first create.
func (s *Server) registerScheduleJob(ctx context.Context) {
	if s.schedules == nil {
		return
	}
	s.schedules.jobs, s.schedules.jobsCtx, s.schedules.log = s.jobs, ctx, s.log
	if n, err := s.schedules.store.Count(ctx); err == nil && n > 0 {
		s.schedules.ensureScheduleJobs()
	}
}

// ensureScheduleJobs starts the tick lane exactly once (idempotent; a
// no-op on processes that run no jobs).
func (p *schedulePlane) ensureScheduleJobs() {
	if p.jobsCtx == nil {
		return // api-only role: workers own the lease
	}
	p.jobsOnce.Do(func() {
		if err := p.jobs.EnsureJob(p.jobsCtx, ops.Job{
			Name: "schedule.tick", Interval: scheduleTickPoll, RunOnStart: true,
			Run: func(ctx context.Context) (map[string]any, error) {
				return p.sched.Tick(ctx)
			},
			// The audit-noise law (add-audit-followups): a 30 s tick with
			// nothing due and nothing fired is clock noise — ~2.9k audit
			// rows/day said nothing. due>0 (or any failure) still audits;
			// the job.finished event still lands (windowed, metrics-fed).
			QuietWhen: func(sum map[string]any) bool {
				due, _ := sum["due"].(int)
				fired, _ := sum["fired"].(int)
				return due == 0 && fired == 0
			},
		}); err != nil {
			p.log.Error("schedule: tick job registration failed", "err", err.Error())
		}
	})
}

// Scheduler exposes the scheduler (tests drive deterministic ticks;
// embedders may run it standalone).
func (s *Server) Scheduler() *schedule.Scheduler {
	if s.schedules == nil {
		return nil
	}
	return s.schedules.sched
}

// RunScheduleTick drives one scheduler pass through the jobs-registry
// LEASED lane — the same single-writer path the background 30 s loop
// runs (a tick while the background loop holds the lease answers
// {outcome: skipped}). Tests and embedders use this to drive the pass
// deterministically without racing the loop.
func (s *Server) RunScheduleTick(ctx context.Context) (map[string]any, error) {
	if s.schedules == nil || s.jobs == nil {
		return nil, errors.New("the schedule plane is not running on this process")
	}
	s.schedules.ensureScheduleJobs()
	return s.jobs.RunOnce(ctx, "schedule.tick")
}

// --- CRUD handlers ---------------------------------------------------------

// scheduleActionBody is the action member of the CRUD bodies. Credential
// is a NAME reference into imports.yaml — raw secret values are refused
// by the same scan the remote-import enqueue applies.
type scheduleActionBody struct {
	Type       string `json:"type"`
	URL        string `json:"url"`
	Format     string `json:"format,omitempty"`
	Ref        string `json:"ref,omitempty"`
	Credential string `json:"credential,omitempty"`
	Finish     *bool  `json:"finish,omitempty"`
}

type scheduleBody struct {
	Name    string              `json:"name"`
	Cron    string              `json:"cron,omitempty"`
	Every   string              `json:"every,omitempty"` // Go duration, e.g. "6h"
	Anchor  string              `json:"anchor,omitempty"`
	Action  *scheduleActionBody `json:"action,omitempty"`
	Enabled *bool               `json:"enabled,omitempty"`
}

// decodeScheduleBody reads + strictly decodes one CRUD body, applying
// the remote-import secret scan first (the pointed credential envelope,
// never a silent drop). On failure the response is written; ok=false.
func (s *Server) decodeScheduleBody(w http.ResponseWriter, r *http.Request) (scheduleBody, bool) {
	var body scheduleBody
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, scheduleBodyCap))
	if err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-body", Message: err.Error()})
		return body, false
	}
	if bad := s.importBodySecretKey(raw); bad != "" {
		s.writeJSON(w, 400, &ingest.APIError{
			Status: 400, Code: "credential-values-refused",
			Message:  "field " + bad + " carries raw credential material — secrets never cross the API",
			Guidance: "define the credential in imports.yaml (config dir) and reference it by name: {\"credential\": \"<name>\"}"})
		return body, false
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if derr := dec.Decode(&body); derr != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-body",
			Message: "request body must be a schedule JSON object: " + derr.Error()})
		return body, false
	}
	if dec.More() {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-body",
			Message: "request body must hold exactly one schedule JSON object"})
		return body, false
	}
	return body, true
}

// buildSchedule validates a CRUD body into a Schedule (shared by create
// + update). now anchors the next-run computation.
func (s *Server) buildSchedule(project string, body scheduleBody, now time.Time) (*schedule.Schedule, *ingest.APIError) {
	if body.Action == nil {
		return nil, &ingest.APIError{Status: 400, Code: "bad-action",
			Message: "action is required", Guidance: `{"action": {"type": "import", "url": "https://ci.example.test/artifacts/42/"}}`}
	}
	every := time.Duration(0)
	if body.Every != "" {
		d, err := time.ParseDuration(body.Every)
		if err != nil {
			return nil, &ingest.APIError{Status: 400, Code: "bad-every",
				Message: "every must be a Go duration (e.g. \"6h\", \"30m\"), got " + body.Every}
		}
		every = d
	}
	act := schedule.Action{
		Type: body.Action.Type, URL: body.Action.URL, Format: body.Action.Format,
		Ref: body.Action.Ref, Credential: body.Action.Credential, Finish: body.Action.Finish,
	}
	sc := &schedule.Schedule{
		ProjectID: project, Name: body.Name, Cron: body.Cron, Every: every,
		Anchor: body.Anchor, Action: act, Enabled: true,
	}
	if body.Enabled != nil {
		sc.Enabled = *body.Enabled
	}
	if err := sc.Validate(); err != nil {
		return nil, &ingest.APIError{Status: 400, Code: "bad-schedule", Message: err.Error()}
	}
	// Format: must name a registered importfmt format when given (the
	// remote-import enqueue's own rule — catch the typo at write time).
	if sc.Action.Format != "" {
		reg := importfmt.NewRegistry()
		if _, ok := reg.Get(sc.Action.Format); !ok {
			return nil, &ingest.APIError{Status: 400, Code: "unknown-format",
				Message: fmt.Sprintf("unknown format %q (registered: %s)",
					sc.Action.Format, joinImportFormatIDs(reg))}
		}
	}
	// Credential: must exist NOW (hot-reloadable config may remove it
	// later — that is a fire-time failure, counted honestly).
	if sc.Action.Credential != "" {
		_, creds := s.importsView()
		if _, ok := creds[sc.Action.Credential]; !ok {
			return nil, &ingest.APIError{Status: 400, Code: "unknown-credential",
				Message:  "credential " + sc.Action.Credential + " is not defined",
				Guidance: "add it to imports.yaml in the config dir (credentials.<name>.bearer or .headers)"}
		}
	}
	if sc.Enabled {
		next, err := sc.NextRun(now)
		if err != nil || next.IsZero() {
			return nil, &ingest.APIError{Status: 400, Code: "bad-schedule",
				Message: "cadence never fires (cron expression matches no time)"}
		}
		sc.NextRunAt = next.UnixMilli()
	}
	return sc, nil
}

// scheduleView renders one schedule row for the API (camelCase, with
// the pending import's status URL — the fired job is inspectable like
// any remote-import job).
func scheduleView(s *schedule.Schedule) map[string]any {
	v := map[string]any{
		"id": s.ID, "name": s.Name, "enabled": s.Enabled,
		"action": map[string]any{
			"type": s.Action.Type, "url": s.Action.URL,
			"format": s.Action.Format, "ref": s.Action.Ref,
			"credential": s.Action.Credential, "finish": s.Action.Finish == nil || *s.Action.Finish,
		},
		"lastRunAt":           s.LastRunAt,
		"nextRunAt":           s.NextRunAt,
		"lastOutcome":         s.LastOutcome,
		"consecutiveFailures": s.ConsecutiveFailures,
		"createdAt":           s.CreatedAt,
		"updatedAt":           s.UpdatedAt,
	}
	if s.Cron != "" {
		v["cron"] = s.Cron
	} else {
		v["every"] = scheduleEveryString(s.Every)
		if s.Anchor != "" {
			v["anchor"] = s.Anchor
		}
	}
	if s.PendingJob != "" {
		v["pendingJob"] = s.PendingJob
		v["pendingStatusUrl"] = "/api/v1/projects/" + url.PathEscape(s.ProjectID) +
			"/remote-import/" + url.PathEscape(s.PendingJob)
	}
	return v
}

// scheduleEveryString renders an every-N cadence compactly: whole
// hours as "24h", whole minutes as "90m" (Go's canonical String would
// say "24h0m0s" — round-trip-ugly for the API's humans).
func scheduleEveryString(d time.Duration) string {
	switch {
	case d%time.Hour == 0:
		return fmt.Sprintf("%dh", int(d/time.Hour))
	case d%time.Minute == 0:
		return fmt.Sprintf("%dm", int(d/time.Minute))
	default:
		return d.String()
	}
}

func (s *Server) handleSchedulesList(w http.ResponseWriter, r *http.Request) {
	project := r.PathValue("project")
	if aerr := s.requireProject(r, project); aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	items, err := s.schedules.store.List(r.Context(), project)
	if err != nil {
		s.writeErr(w, &ingest.APIError{Status: 500, Code: "internal", Message: "schedule list failed"})
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, it := range items {
		out = append(out, scheduleView(it))
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": out})
}

func (s *Server) handleScheduleCreate(w http.ResponseWriter, r *http.Request) {
	project := r.PathValue("project")
	if aerr := s.requireProject(r, project); aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	body, ok := s.decodeScheduleBody(w, r)
	if !ok {
		return
	}
	sc, aerr := s.buildSchedule(project, body, time.Now())
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	sc.CreatedBy = actorOf(r)
	if err := s.schedules.store.Create(r.Context(), sc); err != nil {
		if errors.Is(err, schedule.ErrNameExists) {
			s.writeJSON(w, 409, &ingest.APIError{Status: 409, Code: "name-exists",
				Message: "schedule " + sc.Name + " already exists in project " + project})
			return
		}
		s.writeErr(w, &ingest.APIError{Status: 500, Code: "internal", Message: "schedule create failed"})
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: actorOf(r), Action: "schedule.create", Target: "schedule:" + project + "/" + sc.ID,
		After:    map[string]any{"name": sc.Name, "cron": sc.Cron, "every": sc.Every.String(), "anchor": sc.Anchor, "url": sc.Action.URL},
		SourceIP: s.clientIP(r),
	})
	// First schedule on a cold deployment starts the tick lane.
	s.schedules.ensureScheduleJobs()
	s.writeJSON(w, http.StatusCreated, map[string]any{"data": scheduleView(sc)})
}

func (s *Server) handleScheduleGet(w http.ResponseWriter, r *http.Request) {
	project := r.PathValue("project")
	if aerr := s.requireProject(r, project); aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	sc, err := s.schedules.store.Get(r.Context(), project, r.PathValue("id"))
	if errors.Is(err, schedule.ErrNotFound) {
		s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "schedule-not-found",
			Message: "no schedule " + r.PathValue("id") + " in project " + project})
		return
	}
	if err != nil {
		s.writeErr(w, &ingest.APIError{Status: 500, Code: "internal", Message: "schedule read failed"})
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": scheduleView(sc)})
}

func (s *Server) handleScheduleUpdate(w http.ResponseWriter, r *http.Request) {
	project := r.PathValue("project")
	if aerr := s.requireProject(r, project); aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	body, ok := s.decodeScheduleBody(w, r)
	if !ok {
		return
	}
	cur, err := s.schedules.store.Get(r.Context(), project, r.PathValue("id"))
	if errors.Is(err, schedule.ErrNotFound) {
		s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "schedule-not-found",
			Message: "no schedule " + r.PathValue("id") + " in project " + project})
		return
	}
	if err != nil {
		s.writeErr(w, &ingest.APIError{Status: 500, Code: "internal", Message: "schedule read failed"})
		return
	}
	next, aerr := s.buildSchedule(project, body, time.Now())
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	// Full replace, preserving identity + counters' owners: a re-scheduled
	// row starts a fresh failure streak (the operator changed something),
	// keeps an in-flight pending fire (it still settles honestly), and
	// recomputes the next slot from now.
	next.ID, next.ProjectID = cur.ID, cur.ProjectID
	next.CreatedBy, next.CreatedAt = cur.CreatedBy, cur.CreatedAt
	next.LastRunAt, next.LastOutcome = cur.LastRunAt, cur.LastOutcome
	next.PendingJob, next.PendingSince = cur.PendingJob, cur.PendingSince
	if err := s.schedules.store.Update(r.Context(), next); err != nil {
		if errors.Is(err, schedule.ErrNameExists) {
			s.writeJSON(w, 409, &ingest.APIError{Status: 409, Code: "name-exists",
				Message: "schedule " + next.Name + " already exists in project " + project})
			return
		}
		if errors.Is(err, schedule.ErrNotFound) {
			s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "schedule-not-found",
				Message: "no schedule " + r.PathValue("id") + " in project " + project})
			return
		}
		s.writeErr(w, &ingest.APIError{Status: 500, Code: "internal", Message: "schedule update failed"})
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: actorOf(r), Action: "schedule.update", Target: "schedule:" + project + "/" + next.ID,
		Before:   map[string]any{"name": cur.Name, "cron": cur.Cron, "every": cur.Every.String(), "enabled": cur.Enabled},
		After:    map[string]any{"name": next.Name, "cron": next.Cron, "every": next.Every.String(), "enabled": next.Enabled, "url": next.Action.URL},
		SourceIP: s.clientIP(r),
	})
	s.writeJSON(w, http.StatusOK, map[string]any{"data": scheduleView(next)})
}

func (s *Server) handleScheduleDelete(w http.ResponseWriter, r *http.Request) {
	project := r.PathValue("project")
	if aerr := s.requireProject(r, project); aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	err := s.schedules.store.Delete(r.Context(), project, r.PathValue("id"))
	if errors.Is(err, schedule.ErrNotFound) {
		s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "schedule-not-found",
			Message: "no schedule " + r.PathValue("id") + " in project " + project})
		return
	}
	if err != nil {
		s.writeErr(w, &ingest.APIError{Status: 500, Code: "internal", Message: "schedule delete failed"})
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: actorOf(r), Action: "schedule.delete", Target: "schedule:" + project + "/" + r.PathValue("id"),
		SourceIP: s.clientIP(r),
	})
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleScheduleEnable(w http.ResponseWriter, r *http.Request) {
	s.handleScheduleSetEnabled(w, r, true)
}

func (s *Server) handleScheduleDisable(w http.ResponseWriter, r *http.Request) {
	s.handleScheduleSetEnabled(w, r, false)
}

// handleScheduleSetEnabled flips the enabled flag. Enabling recomputes
// the next slot from now (a long-disabled schedule owes no catch-up for
// its disabled span) and resets the failure streak; disabling keeps the
// row's slot (the settle pass still watches an in-flight fire — the Due
// read includes pending rows regardless of enabled).
func (s *Server) handleScheduleSetEnabled(w http.ResponseWriter, r *http.Request, enabled bool) {
	project := r.PathValue("project")
	if aerr := s.requireProject(r, project); aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	sc, err := s.schedules.store.Get(r.Context(), project, r.PathValue("id"))
	if errors.Is(err, schedule.ErrNotFound) {
		s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "schedule-not-found",
			Message: "no schedule " + r.PathValue("id") + " in project " + project})
		return
	}
	if err != nil {
		s.writeErr(w, &ingest.APIError{Status: 500, Code: "internal", Message: "schedule read failed"})
		return
	}
	nextAt := sc.NextRunAt
	if enabled {
		next, nerr := sc.NextRun(time.Now())
		if nerr != nil || next.IsZero() {
			s.writeErr(w, &ingest.APIError{Status: 500, Code: "internal", Message: "cadence never fires"})
			return
		}
		nextAt = next.UnixMilli()
	}
	if err := s.schedules.store.SetEnabled(r.Context(), project, sc.ID, enabled, nextAt); err != nil {
		if errors.Is(err, schedule.ErrNotFound) {
			s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "schedule-not-found",
				Message: "no schedule " + r.PathValue("id") + " in project " + project})
			return
		}
		s.writeErr(w, &ingest.APIError{Status: 500, Code: "internal", Message: "schedule update failed"})
		return
	}
	verb := "disable"
	if enabled {
		verb = "enable"
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: actorOf(r), Action: "schedule." + verb, Target: "schedule:" + project + "/" + sc.ID,
		After:    map[string]any{"enabled": enabled, "nextRunAt": nextAt},
		SourceIP: s.clientIP(r),
	})
	fresh, err := s.schedules.store.Get(r.Context(), project, sc.ID)
	if err != nil {
		s.writeErr(w, &ingest.APIError{Status: 500, Code: "internal", Message: "schedule read failed"})
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"data": scheduleView(fresh)})
}

// --- the fire path (the ONLY execution seam: the remote-import job) -------

// fireScheduleImport enqueues one scheduled URL import through the
// EXISTING project-scoped remote-import lane (the same job shape the
// POST /remote-import route enqueues): fire-time config re-resolution
// (hot-reloadable view + credentials), the cheap SSRF pre-check, the
// importsPlane state, the durable ownership audit row (the status
// route's binding), and the off-request RunOnce goroutine. The tick
// counts an error here as a failed fire.
func (s *Server) fireScheduleImport(ctx context.Context, sc *schedule.Schedule) (string, error) {
	if s.imports == nil || s.jobs == nil {
		return "", errors.New("the remote-import plane is not running on this process (worker role required)")
	}
	view, creds := s.importsView()
	cred := config.ImportCredential{}
	if sc.Action.Credential != "" {
		c, ok := creds[sc.Action.Credential]
		if !ok {
			return "", fmt.Errorf("credential %q is no longer defined in imports.yaml", sc.Action.Credential)
		}
		cred = c
	}
	u, err := url.Parse(sc.Action.URL)
	if err != nil || u.Scheme != "http" && u.Scheme != "https" || u.Host == "" {
		return "", errors.New("action url no longer parses as absolute http(s)")
	}
	// Cheap destination pre-check (DNS/shape only — the job's guarded
	// client re-checks at dial time): a default-denied private host
	// fails the fire here, visibly.
	guard := netguard.New(netguard.Options{AllowPrivate: view.AllowPrivateHosts})
	if gerr := guard.CheckHost(ctx, u.Host); gerr != nil {
		return "", gerr
	}

	id := ids.New()
	st := &importState{ID: id, URL: sc.Action.URL, Project: sc.ProjectID, Status: "queued",
		Phase: "fetch", Ref: sc.Action.Ref, CreatedAt: time.Now().UnixMilli()}
	s.imports.put(st)
	job := importJobName(id)
	body := remoteImportBody{URL: sc.Action.URL, Format: sc.Action.Format, Ref: sc.Action.Ref,
		Credential: sc.Action.Credential, Finish: sc.Action.Finish}
	// The job rides the server's root, never this fire's context: the
	// registry STORES the context it is handed as the loop's lifetime
	// (ops.Registry.EnsureJob), so a request-derived context would park one
	// requester's principal and org on the job for the server's life
	// (fix-lint-context, R-LC-2).
	if eerr := s.jobs.EnsureJob(s.imports.ctx, ops.Job{ //nolint:contextcheck // a job's context is a stored lifetime, never request-derived: the registry owns the loop's cancel (ops.Registry.EnsureJob)
		Name:     job,
		Interval: time.Hour, // the enqueue goroutine's RunOnce executes; the loop's tick skips while that run is in flight (the registry's in-flight set) and re-claims only once it has ended — at once by this instance's arm when its release did not land, by the expiry when the process died
		// Scheduled fires carry no per-run max_files override (the schedule
		// Action shape has no such field, same as the attachment gate
		// above) — the deployment default applies, same as before this
		// change.
		Run: s.runRemoteImport(st, body, view, view.MaxAttachmentBytes, view.MaxFiles, cred),
	}); eerr != nil {
		return "", eerr
	}
	// Durable ownership record: the SAME accepted-audit shape the status
	// route binds by (importJobBoundToProject) — a scheduled import's
	// job is inspectable like any other, actor system.
	s.audit.Record(ctx, auth.AuditEntry{
		Actor:  "system",
		Action: auditImportAccepted,
		Target: "job:" + job,
		After: map[string]any{"url": sc.Action.URL, "project": sc.ProjectID, "ref": sc.Action.Ref,
			"format": sc.Action.Format, "schedule": sc.ID},
	})
	// The run rides the same stored lifetime as the registration above
	// (s.imports.ctx, the server's root; the bare fallback when no root is
	// set is gosec G118's, its own class), never the fire's.
	go func() { //nolint:contextcheck,gosec // a job's context is a stored lifetime, never request-derived: the registry owns the loop's cancel (ops.Registry.EnsureJob); G118: the run's context is the server's root (s.imports.ctx), the background fallback a lifetime the registry's job owns under its lease and heartbeat (fix-lint-gosec, R-LG-8)
		jctx := s.imports.ctx
		if jctx == nil {
			jctx = context.Background()
		}
		_, _ = s.jobs.RunOnce(jctx, job)
		s.jobs.RemoveJob(job)
	}()
	return id, nil
}

// joinImportFormatIDs renders the registered format ids (error detail).
func joinImportFormatIDs(reg *importfmt.Registry) string {
	return strings.Join(reg.IDs(), ", ")
}
