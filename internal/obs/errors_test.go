package obs

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// sentryStub is a GlitchTip/Sentry-shaped ingest: it accepts the SDK's
// envelope posts and records every event item.
type sentryStub struct {
	srv    *httptest.Server
	mu     sync.Mutex
	events []map[string]any
}

func newSentryStub(t *testing.T) *sentryStub {
	t.Helper()
	st := &sentryStub{}
	st.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		// Sentry envelopes: header line + item lines, \n separated.
		for _, line := range strings.Split(string(raw), "\n") {
			line = strings.TrimSpace(line)
			if !strings.HasPrefix(line, "{") {
				continue
			}
			var probe map[string]any
			if json.Unmarshal([]byte(line), &probe) == nil {
				if _, isEvent := probe["event_id"]; isEvent {
					st.mu.Lock()
					st.events = append(st.events, probe)
					st.mu.Unlock()
				}
			}
		}
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(st.srv.Close)
	return st
}

// dsn builds a DSN pointing at the stub (public key + numeric project
// 1). http:// on purpose: the stub serves plain HTTP (a self-hosted
// GlitchTip on an intranet is the same shape; the SDK dials it as-is).
func (st *sentryStub) dsn() string {
	return "http://publickey@" + st.srv.Listener.Addr().String() + "/1"
}

func (st *sentryStub) snapshot() []map[string]any {
	st.mu.Lock()
	defer st.mu.Unlock()
	out := make([]map[string]any, len(st.events))
	copy(out, st.events)
	return out
}

// initPlaneForTest installs a fresh plane against the stub and restores
// the (nil) process plane afterwards: InitErrors is main()'s seam.
func initPlaneForTest(t *testing.T, st *sentryStub) *Errors {
	t.Helper()
	if err := InitErrors(st.dsn(), ErrorsOptions{Release: "test@1"}); err != nil {
		t.Fatalf("InitErrors: %v", err)
	}
	plane := ErrorsPlane()
	if plane == nil {
		t.Fatal("InitErrors with a DSN left ErrorsPlane() nil")
	}
	t.Cleanup(func() {
		plane.Close()
		resetErrorsPlaneForTest()
	})
	return plane
}

// resetErrorsPlaneForTest clears the process-global plane so a test
// starts from the true default deployment state (error tracking off);
// each test that installs a plane restores this via t.Cleanup.
func resetErrorsPlaneForTest() {
	errPlaneMu.Lock()
	errPlane = nil
	errPlaneMu.Unlock()
}

func TestInitErrorsEmptyDSNNoop(t *testing.T) {
	resetErrorsPlaneForTest()
	if err := InitErrors("", ErrorsOptions{}); err != nil {
		t.Fatalf("InitErrors(\"\") = %v", err)
	}
	if ErrorsPlane() != nil {
		t.Fatal("empty DSN must leave ErrorsPlane() nil (the compiled-in no-op)")
	}
	// Nil-receiver safety: callers call every method unconditionally.
	var e *Errors
	e.Capture(nil)
	e.Flush(time.Millisecond)
	e.Close()
	if h := e.Middleware(http.NotFoundHandler()); h == nil {
		t.Error("nil Middleware returned nil handler")
	}
	if e.SlogBridge(slog.NewTextHandler(io.Discard, nil)) == nil {
		t.Error("nil SlogBridge returned nil handler")
	}
}

func TestErrorsSlogBridge(t *testing.T) {
	resetErrorsPlaneForTest()
	st := newSentryStub(t)
	e := initPlaneForTest(t, st)

	var sawInfo, sawError bool
	inner := captureHandler(func(r slog.Record) {
		switch {
		case strings.Contains(r.Message, "info-level"):
			sawInfo = true
		case strings.Contains(r.Message, "boom"):
			sawError = true
		}
	})
	log := slog.New(e.SlogBridge(inner))
	log.Info("info-level noise")
	log.Error("boom", "correlationId", "abc123")
	e.Flush(3 * time.Second)

	if !sawInfo || !sawError {
		t.Fatalf("pass-through broken: info=%v error=%v", sawInfo, sawError)
	}
	for _, ev := range st.snapshot() {
		if ev["message"] == "boom" {
			return // reached the ingest
		}
		if ev["message"] == "info-level noise" {
			t.Fatal("info-level record reached the ingest (only error+ bridges over)")
		}
	}
	t.Fatalf("error record did not reach the ingest; events=%v", st.snapshot())
}

func TestErrorsMiddlewarePanicCapture(t *testing.T) {
	resetErrorsPlaneForTest()
	st := newSentryStub(t)
	e := initPlaneForTest(t, st)

	boom := e.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("handler exploded")
	}))
	repanicked := false
	func() {
		defer func() {
			if rec := recover(); rec != nil {
				repanicked = true // Repanic: net/http's own recovery owns the response
			}
		}()
		boom.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
	}()
	if !repanicked {
		t.Fatal("panicked handler did not re-panic through the middleware")
	}
	e.Flush(3 * time.Second)
	for _, ev := range st.snapshot() {
		// A string panic captures as a message event (level fatal).
		if ev["message"] == "handler exploded" {
			return
		}
	}
	t.Fatalf("panic did not reach the ingest; events=%v", st.snapshot())
}

type captureHandler func(slog.Record)

func (f captureHandler) Enabled(context.Context, slog.Level) bool { return true }
func (f captureHandler) Handle(_ context.Context, r slog.Record) error {
	f(r)
	return nil
}
func (f captureHandler) WithAttrs([]slog.Attr) slog.Handler { return f }
func (f captureHandler) WithGroup(string) slog.Handler      { return f }
