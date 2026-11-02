// Live API routes (spec 05): the multiplexed SSE stream with Last-Event-ID
// resume and the testRun heartbeat that feeds timeout finish detection.
package server

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/live"
	"github.com/burgdev/testorama/internal/obs"
)

func (s *Server) routesLive(m *http.ServeMux) {
	m.HandleFunc("GET /api/v1/events", s.handleEvents)
	m.HandleFunc("POST /api/v1/projects/{project}/testruns/{testRun}/heartbeat", s.handleHeartbeat)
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
	lastID := r.Header.Get("Last-Event-ID")

	sub := s.lv.Subscribe(topics, lastID)
	defer s.lv.Unsubscribe(sub)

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
		reset, err := s.lv.CheckResumeWindow(r.Context(), lastID)
		if err != nil {
			writeSSEComment(w, "resume-check-failed")
		} else if reset {
			writeSSEFrame(w, flusher, live.ResumeResetFrame(
				"Last-Event-ID predates the retained event window; refetch state"))
		} else {
			frames, err := s.lv.Replay(r.Context(), sub, lastID)
			if err != nil {
				writeSSEComment(w, "replay-failed")
			}
			for _, f := range frames {
				if f.ID > sub.Since() {
					writeSSEFrame(w, flusher, f)
					sub.SetSince(f.ID)
					sess.Frame()
				}
			}
		}
		flusher.Flush()
	}

	ping := time.NewTicker(15 * time.Second)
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
