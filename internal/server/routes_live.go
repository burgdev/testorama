// Live API routes (spec 05): the multiplexed SSE stream with Last-Event-ID
// resume and the testRun heartbeat that feeds timeout finish detection.
package server

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/live"
	"github.com/burgdev/testorama/internal/obs"
)

// sseGate is the SSE stream's visibility boundary (add-user-management
// slice 3): frames about runs outside the caller's boundary never reach
// the wire — neither on the live path nor on the Last-Event-ID replay.
// Frames without a run id (ops-level events, alarms) pass: the boundary
// governs run data. Resolution failures gate FAIL-CLOSED.
//
// The boundary is re-resolved on a TTL (sseGateTTL, the standing cache's
// window): a boundary ADDED mid-connection takes effect within the
// window, and every re-resolution drops the seen cache so tightened or
// revoked visibility cannot keep serving already-cached runs.
type sseGate struct {
	s          *Server
	projects   map[string]bool // the session's project topics (re-resolution scope)
	gated      map[string]bool // projects with an active (or failed) boundary
	seen       map[string]bool // run-id → visible cache (handler goroutine only)
	resolvedAt time.Time
}

// sseGateTTL bounds the gate's boundary staleness. Package var so the
// internal test can shrink the window.
var sseGateTTL = standingTTL

// newSSEGate resolves the boundary for the session's project topics; nil
// means nothing is gated (non-user principals carry no standing filters
// by design — keys, the admin token and anonymous never gain one). A
// user principal's gate stays live even when currently empty: a boundary
// granted mid-connection must take effect without a reconnect.
func (s *Server) newSSEGate(ctx context.Context, topics []string) *sseGate {
	p := auth.PrincipalFromContext(ctx)
	if p == nil || p.Kind != auth.KindUser || p.InstanceAdmin {
		return nil
	}
	projects := map[string]bool{}
	for _, t := range topics {
		if id, ok := strings.CutPrefix(t, "project."); ok {
			projects[id] = true
		}
	}
	if len(projects) == 0 {
		return nil // wildcard/no-topic streams carry no project boundary
	}
	g := &sseGate{s: s, projects: projects, seen: map[string]bool{}}
	g.refresh(ctx)
	return g
}

// refresh re-resolves the session's project boundaries when the current
// resolution is older than the TTL. Fail-closed per project: a boundary
// that cannot be resolved denies that project's frames. Dropping `seen`
// on every refresh is what makes tightening/revocation take effect — a
// cached "visible" must never outlive the resolution it was computed
// under. Handler goroutine only (constructed and used on one loop).
func (g *sseGate) refresh(ctx context.Context) {
	if time.Since(g.resolvedAt) < sseGateTTL {
		return
	}
	gated := map[string]bool{}
	for id := range g.projects {
		if active, aerr := g.s.q.VisibilityActive(ctx, auth.OrgFromContext(ctx), id); aerr != nil || active {
			gated[id] = true // fail-closed: a broken boundary denies frames
		}
	}
	g.gated = gated
	g.seen = map[string]bool{}
	g.resolvedAt = time.Now()
}

// allow reports whether the frame may reach this subscriber.
func (g *sseGate) allow(ctx context.Context, f live.Frame) bool {
	if g == nil {
		return true
	}
	if f.TestRunID == "" {
		return true // run-less frames (ops events, alarms): the boundary governs run data
	}
	g.refresh(ctx)
	project := f.ProjectID
	if project == "" {
		// A run-keyed frame with an empty project id goes through the SAME
		// run-keyed check: resolve the run's project, then the boundary. An
		// unknown run under a gated session is fail-closed; a session with
		// no boundary anywhere passes (it always did).
		pid, ok := g.s.q.RunProject(ctx, auth.OrgFromContext(ctx), f.TestRunID)
		if !ok {
			for _, gated := range g.gated {
				if gated {
					return false
				}
			}
			return true
		}
		project = pid
	}
	if !g.gated[project] {
		return true
	}
	if ok, cached := g.seen[f.TestRunID]; cached {
		return ok
	}
	ok, aerr := g.s.q.RunVisible(ctx, auth.OrgFromContext(ctx), project, f.TestRunID)
	if aerr != nil {
		ok = false // fail-closed
	}
	g.seen[f.TestRunID] = ok
	return ok
}

func (s *Server) routesLive(m *http.ServeMux) {
	m.HandleFunc("GET /api/v1/events", s.handleEvents)
	m.HandleFunc("POST /api/v1/projects/{project}/testruns/{testRun}/heartbeat", s.handleHeartbeat)
	// Upload lease begin/refresh (openspec add-upload-lease): the
	// uploader handshake's one endpoint — first call opens the lease,
	// every call refreshes it. Mounted with the live family: the same
	// live-runs-only posture as the heartbeat next to it.
	m.HandleFunc("POST /api/v1/projects/{project}/testruns/{testRun}/upload-lease", s.handleUploadLease)
}

// handleEvents is the one multiplexed SSE stream (spec 05 transport):
// topics in the query (project.<id>, testRun.<id>, "*" or empty = all),
// ids from the event_outbox, Last-Event-ID resume with resume:reset past
// the window, and proxy-hostile headers.
func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		s.writeJSON(w, 500, &ingest.APIError{Status: 500, Code: "no-streaming",
			Message: "streaming unsupported on this connection"})
		return
	}
	var topics []string
	for _, t := range strings.Split(r.URL.Query().Get("topics"), ",") {
		if t = strings.TrimSpace(t); t != "" {
			topics = append(topics, t)
		}
	}
	// Virtual topics fan over members (add-virtual-projects): a
	// project.<vp> subscription becomes the principal's EFFECTIVE member
	// topics here — subscribe-time expansion, so the manager, the replay
	// filter and the per-project boundary gate below all operate on real
	// member topics exactly as they do today.
	topics = s.expandVirtualTopics(r.Context(), topics)
	lastID := r.Header.Get("Last-Event-ID")

	sub := s.lv.Subscribe(topics, lastID)
	defer s.lv.Unsubscribe(sub)
	// Visibility boundary for this session's project topics (slice 3):
	// applied at the frame boundary — the SSE path bypasses the query
	// plane's WHERE seam by construction, so the gate IS its seam.
	gate := s.newSSEGate(r.Context(), topics)

	// SSE session span (spec 11 self plane): one span per stream session,
	// carrying topics, resume state, delivered frames and the end outcome
	// (client_gone | overflow — manager stop shares the overflow exit so the
	// client reconnects with Last-Event-ID either way).
	_, sess := obs.StartSSESession(r.Context(), topics, lastID != "")
	outcome := "client_gone"
	defer func() { sess.End(outcome) }()

	h := w.Header()
	h.Set("Content-Type", "text/event-stream; charset=utf-8")
	h.Set("Cache-Control", "no-store")
	h.Set("X-Accel-Buffering", "no")
	h.Set("Connection", "keep-alive")
	w.WriteHeader(http.StatusOK)
	writeSSEComment(w, "connected")
	flusher.Flush()

	// Resume path: replay from the outbox filtered by this session's topics.
	if lastID != "" {
		reset, reason, err := s.lv.CheckResumeWindow(r.Context(), lastID)
		if err != nil {
			writeSSEComment(w, "resume-check-failed")
		} else if reset {
			writeSSEFrame(w, flusher, live.ResumeResetFrame(reason))
				// Nothing was replayed to this client: clear its reading position
				// so the live loop's already-seen check no longer drops every
				// frame — an id above the newest retained event sat above every
				// live frame, and the tab got comments until it reloaded
				// (fix-live-stream-resume-reset, part (b)). Empty, not the tail's
				// high-water mark: no frame can repeat (nothing was replayed),
				// while a mark read now could sit at or above a frame queued since
				// Subscribe and silently drop it. Race-free by construction:
				// `since` is read only on this goroutine, only in the live loop
				// below; broadcast only enqueues.
				sub.SetSince("")
		} else {
			frames, err := s.lv.Replay(r.Context(), sub, lastID)
			if err != nil {
				writeSSEComment(w, "replay-failed")
			}
			for _, f := range frames {
				if f.ID > sub.Since() && gate.allow(r.Context(), f) {
					writeSSEFrame(w, flusher, f)
					sub.SetSince(f.ID)
					sess.Frame()
				}
			}
		}
		flusher.Flush()
	}

	// SSE keepalive (add-serverless-deploy task 6): the periodic ": ping"
	// comment keeps proxies/LBs from reaping an idle stream — the default
	// 15s answers every platform idle timeout we know; the knob
	// (TESTORAMA_SSE_HEARTBEAT) lets a deployment tighten it. Config-
	// validated to >= 1s so the ticker can never flood; hand-built
	// configs (the test suites' pattern) floor onto the default here.
	heartbeat := s.cfg.SSEHeartbeat
	if heartbeat <= 0 {
		heartbeat = 15 * time.Second
	}
	ping := time.NewTicker(heartbeat)
	defer ping.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-sub.Done():
			// Overflow or manager stop: close so the client reconnects with
			// Last-Event-ID and resumes from the outbox.
			outcome = "overflow"
			return
		case <-ping.C:
			writeSSEComment(w, "ping")
			flusher.Flush()
		case f := <-sub.Frames():
			if f.ID != "" && f.ID <= sub.Since() {
				continue // already replayed
			}
			if !gate.allow(r.Context(), f) {
				if f.ID != "" {
					// Dropped for visibility: still advance the cursor — the
					// frame was delivered to the boundary-less, not lost.
					sub.SetSince(f.ID)
				}
				continue
			}
			writeSSEFrame(w, flusher, f)
			sess.Frame()
			if f.ID != "" {
				sub.SetSince(f.ID)
			}
		}
	}
}

func writeSSEFrame(w http.ResponseWriter, fl http.Flusher, f live.Frame) {
	if f.ID != "" {
		fmt.Fprintf(w, "id: %s\n", f.ID)
	}
	fmt.Fprintf(w, "event: %s\n", f.Event)
	fmt.Fprintf(w, "data: %s\n\n", f.Data)
	fl.Flush()
}

func writeSSEComment(w http.ResponseWriter, text string) {
	fmt.Fprintf(w, ": %s\n\n", text)
}

// handleHeartbeat records testRun activity for the timeout finisher
// (spec 05: crashed-agent detection needs a liveness signal cheaper than
// an upload).
func (s *Server) handleHeartbeat(w http.ResponseWriter, r *http.Request) {
	at, err := s.lv.Heartbeat(r.Context(), r.PathValue("project"), r.PathValue("testRun"))
	if errors.Is(err, sql.ErrNoRows) {
		s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "testrun-not-found",
			Message: "no such test run"})
		return
	}
	if err != nil {
		s.writeErr(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{
		"data": map[string]any{"testrunId": r.PathValue("testRun"), "heartbeatAt": at},
	})
}

// handleUploadLease is the uploader handshake's one endpoint (openspec
// add-upload-lease): the first POST opens a live testRun's upload lease,
// every POST refreshes it — begin and heartbeat are the same call, so
// clients hold no state machine. The response carries the server's
// grace window (ms): refresh at ~grace/3 keeps a session warm through
// arbitrarily long quiet phases (the adversarial case — pauses between
// batches longer than every timeout stay uploading). Refusals mirror
// the heartbeat endpoint: 404 unknown/foreign run, 409 not-live.
func (s *Server) handleUploadLease(w http.ResponseWriter, r *http.Request) {
	at, _, aerr := s.svc.RefreshUploadLease(r.Context(), s.org(r), r.PathValue("project"), r.PathValue("testRun"))
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{
		"data": map[string]any{
			"testrunId":        r.PathValue("testRun"),
			"uploading":        true,
			"leaseRefreshedAt": at,
			"graceMs":          s.svc.LeaseGraceMs(),
		},
	})
}
