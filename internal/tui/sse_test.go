package tui

// sse_test.go — the live lane against a real HTTP server: frame parsing
// (ids, multi-line data, comment keepalives), the topic + auth request
// shape, Last-Event-ID resume across reconnects, resume:reset (cursor
// cleared + refetch signaled), and the non-retryable 401 stop.

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// drainSSE reads one message with a deadline (nil on timeout).
func drainSSE(t *testing.T, ch <-chan sseMsg) *sseMsg {
	t.Helper()
	select {
	case m := <-ch:
		return &m
	case <-time.After(3 * time.Second):
		return nil
	}
}

func TestSSEReaderStreamsFrames(t *testing.T) {
	var mu sync.Mutex
	var gotPath, gotQuery, gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		gotPath, gotQuery, gotAuth = r.URL.Path, r.URL.RawQuery, r.Header.Get("Authorization")
		mu.Unlock()
		w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
		fmt.Fprint(w, ": connected\n\n")
		fmt.Fprint(w, "id: evt-7\nevent: result.ingested\ndata: {\"testrun\":\"l7f3\",\"resultId\":\"r9\",\"status\":\"failed\",\"name\":\"Login\"}\n\n")
		fmt.Fprint(w, "event: testrun.finished\ndata: {\"testrun\":\"l7f3\",\"reason\":\"explicit\",\"verdict\":\"unstable\",\ndata: \"counters\":{\"knownFails\":2,\"newFails\":0}}\n\n")
		// no trailing blank line: the last frame must still dispatch on EOF
		fmt.Fprint(w, "event: testrun.progress\ndata: {\"testrun\":\"l8k1\",\"total\":5,\"passed\":4}\n")
	}))
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ch := make(chan sseMsg, 16)
	rd := newSSEReader(srv.URL, "acme", "sekret", ch)
	go rd.run(ctx)

	if m := drainSSE(t, ch); m == nil || m.kind != sseStatus || m.status != "connecting" {
		t.Fatalf("first message: %+v", m)
	}
	if m := drainSSE(t, ch); m == nil || m.status != "live" {
		t.Fatalf("live status: %+v", m)
	}
	if m := drainSSE(t, ch); m == nil || m.event != "result.ingested" {
		t.Fatalf("ingested frame: %+v", m)
	} else if m.payload.TestRun != "l7f3" || m.payload.Status != "failed" || m.id != "evt-7" {
		t.Fatalf("ingested payload: %+v", m.payload)
	}
	// multi-line data joins into valid JSON; counters decode
	if m := drainSSE(t, ch); m == nil || m.event != "testrun.finished" {
		t.Fatalf("finished frame: %+v", m)
	} else if m.payload.Verdict != "unstable" || m.payload.Counters == nil || m.payload.Counters.KnownFails != 2 {
		t.Fatalf("finished payload: %+v", m.payload)
	}
	// EOF-tail dispatch (no trailing blank line)
	if m := drainSSE(t, ch); m == nil || m.event != "testrun.progress" {
		t.Fatalf("progress frame: %+v", m)
	} else if m.payload.progressCounts().Total != 5 || m.payload.Passed != 4 {
		t.Fatalf("progress payload: %+v", m.payload)
	}

	mu.Lock()
	defer mu.Unlock()
	if gotPath != "/api/v1/events" {
		t.Fatalf("path: %q", gotPath)
	}
	if !strings.Contains(gotQuery, "project.acme") {
		t.Fatalf("topics query: %q", gotQuery)
	}
	if gotAuth != "Bearer sekret" {
		t.Fatalf("auth header: %q", gotAuth)
	}
	cancel()
}

func TestSSEReaderResumesWithLastEventID(t *testing.T) {
	var mu sync.Mutex
	reqs := []string{} // Last-Event-ID per connect
	n := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		id := r.Header.Get("Last-Event-ID")
		reqs = append(reqs, id)
		i := n
		n++
		mu.Unlock()
		w.Header().Set("Content-Type", "text/event-stream")
		if i == 0 {
			fmt.Fprintf(w, "id: out-1\nevent: testrun.started\ndata: {\"testrun\":\"l1\"}\n\n")
		}
		// both connects end immediately (EOF ⇒ reconnect)
	}))
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ch := make(chan sseMsg, 16)
	rd := newSSEReader(srv.URL, "p", "", ch)
	go rd.run(ctx)

	// connect 1: live, frame(out-1), reconnect
	if m := drainSSE(t, ch); m == nil || m.status != "connecting" {
		t.Fatalf("connecting: %+v", m)
	}
	if m := drainSSE(t, ch); m == nil || m.status != "live" {
		t.Fatalf("live: %+v", m)
	}
	if m := drainSSE(t, ch); m == nil || m.event != "testrun.started" {
		t.Fatalf("started: %+v", m)
	}
	// reader reconnects with the cursor (backoff ≈300ms)
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		mu.Lock()
		count := len(reqs)
		mu.Unlock()
		if count >= 2 {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	cancel()
	mu.Lock()
	defer mu.Unlock()
	if len(reqs) < 2 {
		t.Fatalf("no reconnect: %v", reqs)
	}
	if reqs[0] != "" {
		t.Fatalf("first connect carried a cursor: %q", reqs[0])
	}
	if reqs[1] != "out-1" {
		t.Fatalf("reconnect cursor: %q want out-1", reqs[1])
	}
}

// serverResetFrame is the server's reset frame EXACTLY as it rides the
// wire — captured on the lane's probe and pinned by the server IT (S1/S2
// in internal/server/it_live_test.go; fix-live-stream-resume-reset, T1):
// the event NAME the reader acts on, the action and the reason in the
// data, no id line. The reader is fed the bytes, never a hand-written
// imitation of them.
const serverResetFrame = "event: resume:reset\ndata: {\"action\":\"reset\",\"reason\":\"Last-Event-ID predates the retained event window; refetch state\"}\n\n"

func TestSSEResumeResetClearsCursorAndSignalsRefetch(t *testing.T) {
	var mu sync.Mutex
	reqs := []string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		reqs = append(reqs, r.Header.Get("Last-Event-ID"))
		mu.Unlock()
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "id: out-2\nevent: testrun.started\ndata: {\"testrun\":\"l1\"}\n\n")
		fmt.Fprint(w, serverResetFrame)
	}))
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ch := make(chan sseMsg, 16)
	rd := newSSEReader(srv.URL, "p", "", ch)
	go rd.run(ctx)

	for i := 0; i < 4; i++ { // connecting, live, started, (reset consumed silently)
		if m := drainSSE(t, ch); m == nil {
			t.Fatalf("message %d timed out", i)
		}
	}
	// the reset must signal refetch
	select {
	case <-rd.Refetch():
	case <-time.After(2 * time.Second):
		t.Fatal("resume:reset did not signal refetch")
	}
	// and clear the cursor before the next reconnect
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		mu.Lock()
		count := len(reqs)
		mu.Unlock()
		if count >= 2 {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	cancel()
	mu.Lock()
	defer mu.Unlock()
	if len(reqs) < 2 {
		t.Fatal("no reconnect after reset")
	}
	if reqs[1] != "" {
		t.Fatalf("cursor survived resume:reset: %q", reqs[1])
	}
}

func TestSSEReaderStopsOnUnAuthorized(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ch := make(chan sseMsg, 16)
	rd := newSSEReader(srv.URL, "p", "bad", ch)
	go rd.run(ctx)

	if m := drainSSE(t, ch); m == nil || m.status != "connecting" {
		t.Fatalf("connecting: %+v", m)
	}
	m := drainSSE(t, ch)
	if m == nil || !strings.Contains(m.status, "error") || !strings.Contains(m.status, "401") {
		t.Fatalf("want error status with 401, got %+v", m)
	}
	// reader must have STOPPED (no reconnect churn): the channel stays
	// quiet past one backoff window.
	select {
	case extra := <-ch:
		t.Fatalf("reader kept going after fatal status: %+v", extra)
	case <-time.After(600 * time.Millisecond):
	}
}

// TestSSEReaderResetsBackoffAfterHealthyConnection pins review-2: the
// backoff ladder (300ms→4s) used to keep climbing across healthy
// connections — once escalated, every future reconnect waited the
// escalated delay even after a stream had been live for hours. A
// connection that reaches live must reset the ladder to base, so every
// reconnect gap stays in the base window (300ms + ≤200ms jitter).
// Without the reset, gap 3 would be ≥1.2s and gap 4 ≥2.4s.
func TestSSEReaderResetsBackoffAfterHealthyConnection(t *testing.T) {
	var mu sync.Mutex
	opened := []time.Time{} // connect arrival times
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		opened = append(opened, time.Now())
		mu.Unlock()
		w.Header().Set("Content-Type", "text/event-stream")
		// healthy open (reader goes live) then immediate EOF ⇒ reconnect
	}))
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ch := make(chan sseMsg, 64)
	rd := newSSEReader(srv.URL, "p", "", ch)
	go rd.run(ctx)

	deadline := time.Now().Add(6 * time.Second)
	for time.Now().Before(deadline) {
		mu.Lock()
		n := len(opened)
		mu.Unlock()
		if n >= 5 {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	cancel()
	mu.Lock()
	defer mu.Unlock()
	if len(opened) < 5 {
		t.Fatalf("only %d connects within deadline", len(opened))
	}
	gaps := make([]time.Duration, len(opened)-1)
	for i := range gaps {
		gaps[i] = opened[i+1].Sub(opened[i])
	}
	t.Logf("reconnect gaps after live connections: %v", gaps)
	for i, g := range gaps {
		if g < 250*time.Millisecond {
			t.Errorf("gap %d = %s: reconnect must back off at least the base delay", i, g)
		}
		if g > 1100*time.Millisecond {
			t.Errorf("gap %d = %s: backoff ladder did not reset after a live connection", i, g)
		}
	}
}

func TestSSEPayloadProgressCounts(t *testing.T) {
	p := ssePayload{Passed: 3, Failed: 1, Total: 4}
	c := p.progressCounts()
	if c.Passed != 3 || c.Failed != 1 || c.Total != 4 || c.KnownFails != 0 {
		t.Fatalf("progressCounts: %+v", c)
	}
	if (Counts{Failed: 2, Broken: 1}).Fails() != 3 {
		t.Fatal("Fails() must count broken as fail")
	}
}
