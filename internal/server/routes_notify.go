// Notification plane (openspec: add-notifications, slice 2): people-facing
// subscriptions CRUD (the self-service me-plane with notify:self
// semantics + the admin manage plane) and the ROUTER wiring - the outbox
// tailer lives in internal/notify; this file bridges its Deliverer to the
// plugin event dispatcher (one dispatcher per host generation - the
// reload rule from slice 1) and puts the routing pass + daily digest
// flush on the jobs registry (DB lease = single writer across worker
// processes). Channels are plugins; this file carries zero channel
// logic.
//
// Surface:
//
//	GET    /api/v1/me/notifications           own subscriptions (KindSelf)
//	POST   /api/v1/me/notifications           create own (audience = user:<me>)
//	GET    /api/v1/me/notifications/channels  available channel plugins
//	GET    /api/v1/me/notifications/{id}      own row (404 when foreign)
//	PUT    /api/v1/me/notifications/{id}      update own
//	DELETE /api/v1/me/notifications/{id}      delete own
//	GET    /api/v1/notifications              admin: every subscription
//	POST   /api/v1/notifications              admin: create any audience
//	GET    /api/v1/notifications/{id}         admin: one
//	PUT    /api/v1/notifications/{id}         admin: update (mute, redirect…)
//	DELETE /api/v1/notifications/{id}         admin: delete
//
// The me-plane rides KindSelf (the principal IS the resource - the prefs
// precedent); the admin plane needs explicit notify:read / notify:write
// keys (read:* never unlocks it: subscriptions carry other people's
// addresses).
package server

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/live"
	"github.com/burgdev/testorama/internal/notify"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/plugin"
)

// notifyRoutePoll is the routing-pass cadence on the jobs registry.
const notifyRoutePoll = 2 * time.Second

// notifyDailyFlush is the daily-digest flush cadence: hourly, quiet-aware
// - a quiet window delays the flush to the next attempt, never skips it.
const notifyDailyFlush = time.Hour

// notifyPlane is the server-owned notification subsystem state: the
// subscription store, the router, and the (host-generation-keyed) event
// dispatcher bridge.
type notifyPlane struct {
	store  *notify.Store
	router *notify.Router

	mu       sync.Mutex
	disp     *plugin.EventDispatcher // one per host generation (reload rule)
	dispHost *plugin.Host

	// jobs registry lane (worker-role processes only - RunsJobs).
	// Registration is LAZY: a deployment with no subscriptions keeps the
	// jobs table untouched (zero overhead when off, the plugin-plane
	// rule); the first subscription (or existing rows at boot) starts
	// the lanes. jobs/jobsCtx/log are set by registerNotifyJob (nil on
	// api-only processes, where ensureNotifyJobs no-ops).
	jobs     *ops.Registry
	jobsCtx  context.Context
	jobsOnce sync.Once
	log      *slog.Logger
}

// routesNotify constructs the plane and mounts the subscription surface.
// Called once from Server.routes. The router's background work starts
// separately on the jobs registry (registerNotifyJob - worker role).
func (s *Server) routesNotify(m *http.ServeMux) {
	store := notify.NewStore(s.db)
	audit := s.audit
	s.notify = &notifyPlane{
		store: store,
		router: notify.NewRouter(store, pluginEventDeliverer{s: s},
			func(ctx context.Context, actor, action, target string, before, after any) {
				audit.Record(ctx, auth.AuditEntry{Actor: actor, Action: action,
					Target: target, Before: before, After: after})
			}, notify.RouterOptions{Log: s.log,
				// Standing-filter visibility (slice 3): the delivery gate - a
				// subscription's audience must see the event's run; invisible
				// events skip + audit (notify.skipped, reason visibility).
				Visible: s.notifyVisibility()}),
	}

	m.HandleFunc("GET /api/v1/me/notifications", s.handleMyNotificationsList)
	m.HandleFunc("POST /api/v1/me/notifications", s.handleMyNotificationsCreate)
	m.HandleFunc("GET /api/v1/me/notifications/channels", s.handleMyNotifyChannels)
	m.HandleFunc("GET /api/v1/me/notifications/{id}", s.handleMyNotificationGet)
	m.HandleFunc("PUT /api/v1/me/notifications/{id}", s.handleMyNotificationUpdate)
	m.HandleFunc("DELETE /api/v1/me/notifications/{id}", s.handleMyNotificationDelete)
	m.HandleFunc("GET /api/v1/notifications", s.handleNotificationsList)
	m.HandleFunc("POST /api/v1/notifications", s.handleNotificationsCreate)
	m.HandleFunc("GET /api/v1/notifications/{id}", s.handleNotificationGet)
	m.HandleFunc("PUT /api/v1/notifications/{id}", s.handleNotificationUpdate)
	m.HandleFunc("DELETE /api/v1/notifications/{id}", s.handleNotificationDelete)
}

// registerNotifyJob arms the jobs-registry lane on worker-role
// processes and starts it when subscriptions already exist (restart
// with rows). With no subscriptions nothing registers - the lane starts
// with the first subscription (ensureNotifyJobs, below).
func (s *Server) registerNotifyJob(ctx context.Context) {
	if s.notify == nil {
		return
	}
	s.notify.jobs, s.notify.jobsCtx, s.notify.log = s.jobs, ctx, s.log
	if subs, err := s.notify.store.List(ctx, ""); err == nil && len(subs) > 0 {
		s.notify.ensureNotifyJobs()
	}
}

// ensureNotifyJobs starts the registry lanes exactly once (idempotent;
// a no-op on processes that run no jobs).
func (n *notifyPlane) ensureNotifyJobs() {
	if n.jobsCtx == nil {
		return // api-only role: workers own the lease
	}
	n.jobsOnce.Do(func() {
		ctx := n.jobsCtx
		if err := n.jobs.EnsureJob(ctx, ops.Job{
			Name: "notify.route", Interval: notifyRoutePoll, RunOnStart: true,
			Run: func(ctx context.Context) (map[string]any, error) {
				if err := n.router.Pass(ctx); err != nil {
					return nil, err
				}
				return map[string]any{"routed": "pass"}, nil
			},
		}); err != nil {
			n.log.Error("notify: route job registration failed", "err", err.Error())
		}
		if err := n.jobs.EnsureJob(ctx, ops.Job{
			Name: "notify.digest.daily", Interval: notifyDailyFlush,
			Run: func(ctx context.Context) (map[string]any, error) {
				if err := n.router.FlushDaily(ctx); err != nil {
					return nil, err
				}
				return map[string]any{"flushed": "daily"}, nil
			},
		}); err != nil {
			n.log.Error("notify: daily digest job registration failed", "err", err.Error())
		}
	})
}

// NotifyRouter exposes the router (tests drive deterministic flushes;
// embedders may run it standalone).
func (s *Server) NotifyRouter() *notify.Router {
	if s.notify == nil {
		return nil
	}
	return s.notify.router
}

// dispatcherFor returns the event dispatcher for the CURRENT host
// generation, building one on first sight and draining the previous
// generation's in the background on a swap (lanes pin hooks at first
// sight - the D-S2a.1 stale-hook trap; a rebuild swaps the whole
// dispatcher, never reuses lanes across hosts).
func (n *notifyPlane) dispatcherFor(ctx context.Context, rt *pluginRuntime) *plugin.EventDispatcher {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.disp != nil && n.dispHost == rt.host {
		return n.disp
	}
	if n.disp != nil {
		old := n.disp
		// The previous host generation's dispatcher is drained off the
		// delivery's path, so the swap never waits on it: the drain keeps
		// the delivery context's values and drops its cancellation, under
		// its own bounded budget (a delivery that ended, or a caller that
		// went away, must not cut the in-flight deliveries short)
		// (fix-lint-context, R-LC-2).
		go func() {
			ctx, cancel := cleanupContext(ctx, plugin.DefaultEventDrainTimeout)
			defer cancel()
			_ = old.Stop(ctx)
		}()
	}
	n.disp = plugin.NewEventDispatcher(rt.host, plugin.EventDispatcherOptions{}, nil)
	n.dispHost = rt.host
	return n.disp
}

// pluginEventDeliverer bridges notify.Deliverer to the plugin event
// dispatcher: channel = plugin id. A missing runtime or a channel that is
// not a running subscriber is a TERMINAL refusal (an unconfigured channel
// must not hold the outbox cursor hostage forever) that ALSO raises an
// ops alarm - refused-by-plugin-state is a dropped notification, and a
// drop nobody can see is the flapping-plugin black hole; the alarm
// rides the event stream (the config.reload_rejected precedent), where
// the SSE plane and webhook replay surface it. A wire failure is a
// transport error (the router retries - the plugin may be flapping); a
// mid-swap generation race heals on the retry: the next pass resolves
// the new runtime and re-delivers (at-least-once).
type pluginEventDeliverer struct{ s *Server }

func (d pluginEventDeliverer) Deliver(ctx context.Context, channel string, dl notify.Delivery) (notify.Ack, error) {
	p := d.s.plugins
	if p == nil {
		return d.refuseUnavailable(ctx, channel, dl, "plugin subsystem is not wired on this server")
	}
	p.mu.Lock()
	rt := p.runtime
	off := p.offReason
	p.mu.Unlock()
	if rt == nil {
		return d.refuseUnavailable(ctx, channel, dl, "no running plugins: "+off)
	}
	// Pre-check the subscription seam: a channel that is not a running
	// subscriber for THIS event type can never accept it (wrong id,
	// manifest without the subscription, wrong generation) - retrying
	// would hold the tail hostage behind a permanent refusal.
	if !notifyChannelSubscribes(rt, channel, dl.Event.Type) {
		return d.refuseUnavailable(ctx, channel, dl,
			fmt.Sprintf("plugin %s is not a running subscriber for %s", channel, dl.Event.Type))
	}
	disp := d.s.notify.dispatcherFor(ctx, rt)
	res, err := disp.Deliver(ctx, channel, plugin.EventDeliverParams{
		Event: plugin.EventMessage{
			ID: dl.Event.ID, Type: dl.Event.Type, Project: dl.Event.ProjectID,
			TestRun: dl.Event.TestRunID, Actor: dl.Event.Actor,
			OccurredAt: dl.Event.OccurredAt, Payload: dl.Event.Payload,
		},
		Notification: plugin.EventNotification{
			SubscriptionID: dl.Subscription.ID, Audience: dl.Subscription.Audience,
			Recipient: dl.Subscription.Recipient, Digest: dl.Subscription.Digest,
			BatchCount: dl.BatchCount, Reason: dl.Reason,
		},
	})
	if err != nil {
		if errors.Is(err, plugin.ErrDropped) {
			return notify.Ack{}, fmt.Errorf("%w: %w", notify.ErrDropped, err)
		}
		// A generation swap between the pre-check and the dispatcher call
		// can still surface the dispatcher's own not-a-subscriber refusal;
		// it is the same terminal state (matched by the dispatcher's
		// error text - internal/plugin exports no sentinel to check).
		if strings.Contains(err.Error(), "not a running subscriber") {
			return d.refuseUnavailable(ctx, channel, dl, err.Error())
		}
		return notify.Ack{}, err // transport: the router holds + retries
	}
	return notify.Ack{Accepted: res.Accepted, Detail: res.Detail}, nil
}

// refuseUnavailable answers a plugin-plane-state refusal (subsystem off,
// no runtime, channel not a running subscriber): TERMINAL - the ack is
// accepted=false, so the router audits refused and advances the cursor
// (the spec's rule: these states do not heal by retrying) - and raises
// one ops alarm per dropped delivery (best-effort, EmitAlarm's
// contract): the event id and subscription in the payload make each
// drop traceable, and a channel refusing every delivery is exactly the
// stream operators need to see.
func (d pluginEventDeliverer) refuseUnavailable(ctx context.Context, channel string, dl notify.Delivery, reason string) (notify.Ack, error) {
	live.EmitAlarm(ctx, d.s.db, d.s.log, "notify.channel_unavailable", map[string]any{
		"channel": channel, "eventId": dl.Event.ID, "eventType": dl.Event.Type,
		"subscription": dl.Subscription.ID, "audience": dl.Subscription.Audience,
		"reason": reason,
	})
	return notify.Ack{Accepted: false, Detail: reason}, nil
}

// notifyChannelSubscribes reports whether the runtime's host has a
// RUNNING subscriber with the channel's id for the event type (the
// dispatcher's own resolution, checked before the wire call).
func notifyChannelSubscribes(rt *pluginRuntime, channel, eventType string) bool {
	if rt == nil || rt.host == nil {
		return false
	}
	for _, h := range rt.host.EventSubscribers(eventType) {
		if h.ID() == channel {
			return true
		}
	}
	return false
}

// --- shared handler plumbing --------------------------------------------------

// notifySubBody is the create/update body; nil fields keep the stored
// value on update (PATCH-style PUT over the full writable shape).
type notifySubBody struct {
	Audience   *string `json:"audience"`
	ProjectID  *string `json:"projectId"`
	EventType  *string `json:"eventType"`
	Channel    *string `json:"channel"`
	Recipient  *string `json:"recipient"`
	Predicate  *string `json:"predicate"`
	Digest     *string `json:"digest"`
	QuietStart *int    `json:"quietStart"`
	QuietEnd   *int    `json:"quietEnd"`
	Muted      *bool   `json:"muted"`
}

func (b *notifySubBody) apply(sub *notify.Subscription) {
	if b.Audience != nil {
		sub.Audience = *b.Audience
	}
	if b.ProjectID != nil {
		sub.ProjectID = *b.ProjectID
	}
	if b.EventType != nil {
		sub.EventType = *b.EventType
	}
	if b.Channel != nil {
		sub.Channel = *b.Channel
	}
	if b.Recipient != nil {
		sub.Recipient = *b.Recipient
	}
	if b.Predicate != nil {
		sub.Predicate = *b.Predicate
	}
	if b.Digest != nil {
		sub.Digest = *b.Digest
	}
	if b.QuietStart != nil {
		sub.QuietStart = *b.QuietStart
	}
	if b.QuietEnd != nil {
		sub.QuietEnd = *b.QuietEnd
	}
	if b.Muted != nil {
		sub.Muted = *b.Muted
	}
}

func notifyDecodeBody(w http.ResponseWriter, r *http.Request) (*notifySubBody, bool) {
	var body notifySubBody
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(&ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return nil, false
	}
	return &body, true
}

func notifyInvalid(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusBadRequest)
	_ = json.NewEncoder(w).Encode(&ingest.APIError{Status: 400, Code: "invalid-subscription", Message: err.Error()})
}

func notifyNotFound(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusNotFound)
	_ = json.NewEncoder(w).Encode(&ingest.APIError{Status: 404, Code: "not-found",
		Message: "no such subscription"})
}

// createSub validates + stores one subscription (both planes funnel here).
func (s *Server) createSub(w http.ResponseWriter, r *http.Request, body *notifySubBody, actor string) {
	sub := notify.Subscription{
		Audience:   deref(body.Audience),
		ProjectID:  deref(body.ProjectID),
		EventType:  deref(body.EventType),
		Channel:    deref(body.Channel),
		Recipient:  deref(body.Recipient),
		Predicate:  deref(body.Predicate),
		Digest:     deref(body.Digest),
		QuietStart: derefInt(body.QuietStart, -1),
		QuietEnd:   derefInt(body.QuietEnd, -1),
		Muted:      derefBool(body.Muted, false),
		CreatedBy:  actor,
	}
	if err := notify.ValidateSubscription(&sub); err != nil {
		notifyInvalid(w, err)
		return
	}
	stored, err := s.notify.store.Create(r.Context(), sub)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	s.notify.ensureNotifyJobs() // first subscription starts the registry lanes
	s.audit.Record(r.Context(), auth.AuditEntry{Actor: actor, Action: "notify.sub.create",
		Target: "subscription:" + stored.ID, After: subAfter(stored), SourceIP: s.clientIP(r)})
	s.writeJSON(w, http.StatusCreated, map[string]any{"data": stored})
}

// updateSub validates + applies a partial update by id.
func (s *Server) updateSub(w http.ResponseWriter, r *http.Request, id string, body *notifySubBody, actor string) {
	sub, err := s.notify.store.Get(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		notifyNotFound(w)
		return
	}
	if err != nil {
		s.writeErr(w, err)
		return
	}
	before := sub.Audience + " " + sub.EventType + " " + sub.Channel
	body.apply(&sub)
	if err := notify.ValidateSubscription(&sub); err != nil {
		notifyInvalid(w, err)
		return
	}
	if err := s.notify.store.Update(r.Context(), sub); err != nil {
		s.writeErr(w, err)
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{Actor: actor, Action: "notify.sub.update",
		Target: "subscription:" + sub.ID, Before: before, After: subAfter(sub), SourceIP: s.clientIP(r)})
	s.writeJSON(w, http.StatusOK, map[string]any{"data": sub})
}

// deleteSub removes one subscription by id.
func (s *Server) deleteSub(w http.ResponseWriter, r *http.Request, id, actor string) {
	err := s.notify.store.Delete(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		notifyNotFound(w)
		return
	}
	if err != nil {
		s.writeErr(w, err)
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{Actor: actor, Action: "notify.sub.delete",
		Target: "subscription:" + id, SourceIP: s.clientIP(r)})
	w.WriteHeader(http.StatusNoContent)
}

func subAfter(sub notify.Subscription) map[string]any {
	return map[string]any{"audience": sub.Audience, "eventType": sub.EventType,
		"channel": sub.Channel, "recipient": sub.Recipient, "predicate": sub.Predicate,
		"digest": sub.Digest, "muted": sub.Muted}
}

// --- self-service plane (KindSelf: the principal is the resource) ---------------

func (s *Server) handleMyNotificationsList(w http.ResponseWriter, r *http.Request) {
	principal := auth.PrincipalFromContext(r.Context())
	subs, err := s.notify.store.List(r.Context(), notifyUserAudience(principal))
	if err != nil {
		s.writeErr(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"data": subs})
}

func (s *Server) handleMyNotificationsCreate(w http.ResponseWriter, r *http.Request) {
	body, ok := notifyDecodeBody(w, r)
	if !ok {
		return
	}
	body.Audience = strPtr(notifyUserAudience(auth.PrincipalFromContext(r.Context())))
	// ORG-SCOPED events (add-js-detector-runtime task 9, Zone E): an org's
	// governance event is not one project's — the subscription carries no
	// projectId and the visibility gate's governance branch owns delivery
	// (the org's admins), so the project authorization below is moot.
	if notify.OrgScopedEvent(deref(body.EventType)) {
		body.ProjectID = strPtr("")
		s.createSub(w, r, body, settingsActor(r))
		return
	}
	// Project authorization (run-4 HIGH fix): a self-service subscription
	// may only reach projects the caller can read.
	if !s.authorizeSelfSubProject(w, r, deref(body.ProjectID)) {
		return
	}
	s.createSub(w, r, body, settingsActor(r))
}

func (s *Server) handleMyNotificationGet(w http.ResponseWriter, r *http.Request) {
	sub, ok := s.mySub(w, r)
	if !ok {
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"data": sub})
}

func (s *Server) handleMyNotificationUpdate(w http.ResponseWriter, r *http.Request) {
	sub, ok := s.mySub(w, r)
	if !ok {
		return
	}
	body, ok := notifyDecodeBody(w, r)
	if !ok {
		return
	}
	body.Audience = strPtr(sub.Audience) // own rows stay own: no audience moves
	// An org-scoped event type (the update may switch to one) carries no
	// project — the same carve-out as create: the project clears and the
	// project authorization is moot.
	if notify.OrgScopedEvent(deref(body.EventType)) {
		body.ProjectID = strPtr("")
		s.updateSub(w, r, r.PathValue("id"), body, settingsActor(r))
		return
	}
	// The project scope is re-authorized on update (the same create-time
	// law - an omitted projectId keeps the stored one, which also pulls
	// any pre-fix row back inside the boundary on its first touch).
	effectiveProject := sub.ProjectID
	if body.ProjectID != nil {
		effectiveProject = *body.ProjectID
	}
	if !s.authorizeSelfSubProject(w, r, effectiveProject) {
		return
	}
	s.updateSub(w, r, r.PathValue("id"), body, settingsActor(r))
}

func (s *Server) handleMyNotificationDelete(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.mySub(w, r); !ok {
		return
	}
	s.deleteSub(w, r, r.PathValue("id"), settingsActor(r))
}

// authorizeSelfSubProject enforces the self-plane subscription's project
// scope (run-4 HIGH notify fix): the subscription may only reach projects
// the principal can read. A foreign project id refuses with the SAME
// byte-identical no-leak 404 the auth middleware gives for foreign
// projects on project routes (existence is not leakable data); the
// all-projects scope (projectId "") requires an unrestricted principal
// (403, mirroring the SSE global-stream guard). The admin plane is not
// gated here: an admin-configured broadcast's reach is the admin's call.
func (s *Server) authorizeSelfSubProject(w http.ResponseWriter, r *http.Request, projectID string) bool {
	p := auth.PrincipalFromContext(r.Context())
	if p == nil {
		return false // unreachable behind the middleware
	}
	if projectID == "" {
		if p.AllProjects() {
			return true
		}
		s.writeJSON(w, http.StatusForbidden, &ingest.APIError{Status: http.StatusForbidden, Code: "forbidden",
			Message:  "the all-projects subscription requires an unrestricted principal",
			Guidance: "name one project you can read (projectId) - the empty scope matches every project's events"})
		return false
	}
	if p.AllowedProject(projectID) {
		return true
	}
	// Byte-identical to the middleware's foreign-project 404 (the no-leak
	// law: "no access" and "does not exist" are indistinguishable).
	s.writeJSON(w, http.StatusNotFound, &ingest.APIError{Status: http.StatusNotFound, Code: "project-not-found",
		Message:  "project " + strconv.Quote(projectID) + " does not exist",
		Guidance: "create it first or enable TESTORAMA_AUTO_CREATE_PROJECTS"})
	return false
}

// mySub loads {id} and enforces ownership: a foreign row is a 404, not a
// 403 - the id space is shared and existence is not leakable data.
func (s *Server) mySub(w http.ResponseWriter, r *http.Request) (notify.Subscription, bool) {
	sub, err := s.notify.store.Get(r.Context(), r.PathValue("id"))
	if errors.Is(err, sql.ErrNoRows) || (err == nil && sub.Audience != notifyUserAudience(auth.PrincipalFromContext(r.Context()))) {
		notifyNotFound(w)
		return notify.Subscription{}, false
	}
	if err != nil {
		s.writeErr(w, err)
		return notify.Subscription{}, false
	}
	return sub, true
}

// handleMyNotifyChannels lists the channel plugins this deployment
// offers (running events-capable plugins + what each subscribes to). The
// self-service picker's backing view.
func (s *Server) handleMyNotifyChannels(w http.ResponseWriter, r *http.Request) {
	s.writeJSON(w, http.StatusOK, map[string]any{"data": s.notifyChannelViews()})
}

// --- admin manage plane (notify:read / notify:write) ---------------------------

func (s *Server) handleNotificationsList(w http.ResponseWriter, r *http.Request) {
	// INSTANCE-PLANE LAW (fix-round MUST-1): the admin manage plane
	// reads EVERY org's subscriptions — other tenants' delivery
	// addresses. The subscription store carries no org dimension
	// (instance-wide by design), so an org-stamped notify:read key
	// stops at the tenant boundary; the me-plane (KindSelf) is
	// unaffected.
	if !s.instancePlaneGate(w, r, "notifications") {
		return
	}
	subs, err := s.notify.store.List(r.Context(), r.URL.Query().Get("audience"))
	if err != nil {
		s.writeErr(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"data": subs})
}

func (s *Server) handleNotificationsCreate(w http.ResponseWriter, r *http.Request) {
	// INSTANCE-PLANE LAW, before the body parses (fix-round MUST-1).
	if !s.instancePlaneGate(w, r, "notifications") {
		return
	}
	body, ok := notifyDecodeBody(w, r)
	if !ok {
		return
	}
	if body.Audience == nil || *body.Audience == "" {
		notifyInvalid(w, errors.New("audience is required on the admin plane (user:<id>, group:<name> or project:<id>)"))
		return
	}
	s.createSub(w, r, body, settingsActor(r))
}

func (s *Server) handleNotificationGet(w http.ResponseWriter, r *http.Request) {
	// INSTANCE-PLANE LAW (fix-round MUST-1).
	if !s.instancePlaneGate(w, r, "notifications") {
		return
	}
	sub, err := s.notify.store.Get(r.Context(), r.PathValue("id"))
	if errors.Is(err, sql.ErrNoRows) {
		notifyNotFound(w)
		return
	}
	if err != nil {
		s.writeErr(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"data": sub})
}

func (s *Server) handleNotificationUpdate(w http.ResponseWriter, r *http.Request) {
	// INSTANCE-PLANE LAW, before the body parses (fix-round MUST-1).
	if !s.instancePlaneGate(w, r, "notifications") {
		return
	}
	body, ok := notifyDecodeBody(w, r)
	if !ok {
		return
	}
	s.updateSub(w, r, r.PathValue("id"), body, settingsActor(r))
}

func (s *Server) handleNotificationDelete(w http.ResponseWriter, r *http.Request) {
	// INSTANCE-PLANE LAW (fix-round MUST-1).
	if !s.instancePlaneGate(w, r, "notifications") {
		return
	}
	s.deleteSub(w, r, r.PathValue("id"), settingsActor(r))
}

// --- channel registry view ------------------------------------------------------

// notifyChannelViews renders the running events-capable plugins with the
// event types each subscribes to (a subscription's channel picker).
func (s *Server) notifyChannelViews() []map[string]any {
	p := s.plugins
	if p == nil {
		return []map[string]any{}
	}
	p.mu.Lock()
	rt := p.runtime
	p.mu.Unlock()
	if rt == nil {
		return []map[string]any{}
	}
	out := []map[string]any{}
	for _, h := range rt.host.EventCapabilityPlugins() {
		types := []string{}
		for _, t := range notify.SubscribableEvents {
			for _, sub := range rt.host.EventSubscribers(t) {
				if sub.ID() == h.ID() {
					types = append(types, t)
					break
				}
			}
		}
		sort.Strings(types)
		out = append(out, map[string]any{"id": h.ID(), "subscriptions": types})
	}
	return out
}

// --- small helpers ---------------------------------------------------------------

// notifyUserAudience renders the principal's own audience key.
func notifyUserAudience(p *auth.Principal) string {
	if p == nil {
		return "user:anonymous"
	}
	return "user:" + p.ID
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func strPtr(s string) *string { return &s }

func derefInt(p *int, def int) int {
	if p == nil {
		return def
	}
	return *p
}

func derefBool(p *bool, def bool) bool {
	if p == nil {
		return def
	}
	return *p
}
