package obs

// errors.go: the Sentry-compatible error-tracking plane (openspec
// add-pluggable-analytics), HARD-WIRED IN CORE per the user ruling:
// error capture must exist from the earliest moment: config parse, DB
// open, migration failures, boot panics: and those fire before any
// plugin registers. Sentry SaaS and the self-hosted GlitchTip speak
// the same API; one [errors] dsn knob covers both.
//
// Lifecycle: cmd/testorama/main() calls InitErrors BEFORE any command
// dispatch (config/migration/boot errors are captured from then on);
// when the DSN is empty NOTHING initializes: no client, no worker
// goroutine, zero outbound requests (the zero-telemetry law). The
// server consumes ErrorsPlane() for two things only: the panic-capture
// middleware on its handler tree and the error-level slog bridge that
// main() installs on the process logger (writeErr's 500 lines, future
// slow-query logs).
//
// Error events ONLY: no tracing, no sessions, no profiling: the
// telemetry law bans anything beyond error tracking.

import (
	"context"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/getsentry/sentry-go"
	"github.com/getsentry/sentry-go/http"
)

// ErrorsOptions carries the non-DSN SDK settings (release/env tagging).
type ErrorsOptions struct {
	// Release tags events (e.g. "testorama@1.2.3"); "" leaves it unset.
	Release string
	// Environment tags events ("production", "staging"…); "" leaves it unset.
	Environment string
}

// The process-wide plane: set once by InitErrors (main), read by the
// server and any core seam. Re-init replaces (tests run several DSNs).
var (
	errPlaneMu sync.RWMutex
	errPlane   *Errors
)

// InitErrors initializes the process-wide Sentry SDK. An empty DSN
// (the default deployment) sets NO plane: callers' nil-checks against
// ErrorsPlane() ARE the compiled-in no-op. A DSN the SDK refuses is
// returned as an error; callers fail loudly but boot anyway (booting
// without error tracking beats not booting).
func InitErrors(dsn string, opts ErrorsOptions) error {
	if dsn == "" {
		return nil
	}
	client, err := sentry.NewClient(sentry.ClientOptions{
		Dsn:              dsn,
		Release:          opts.Release,
		Environment:      opts.Environment,
		AttachStacktrace: true,
		// Error events only: no tracing, no sessions, no profiling -
		// the telemetry law bans anything beyond error tracking.
		EnableTracing:    false,
		TracesSampleRate: 0,
		SampleRate:       1.0,
	})
	if err != nil {
		return err
	}
	errPlaneMu.Lock()
	errPlane = &Errors{hub: sentry.NewHub(client, sentry.NewScope()), client: client}
	errPlaneMu.Unlock()
	return nil
}

// ErrorsPlane returns the initialized plane (nil = error tracking off;
// every method is nil-receiver safe, so callers call unconditionally).
func ErrorsPlane() *Errors {
	errPlaneMu.RLock()
	defer errPlaneMu.RUnlock()
	return errPlane
}

// Errors is the initialized error-tracking plane.
type Errors struct {
	hub    *sentry.Hub
	client *sentry.Client
}

// Hub exposes the plane's hub (scoping for advanced embedders).
func (e *Errors) Hub() *sentry.Hub {
	if e == nil {
		return nil
	}
	return e.hub
}

// Middleware wraps an HTTP handler tree: captures handler panics as
// Sentry events and hands every request a scoped hub. The request
// context carries a CLONE of this plane's hub (sentryhttp otherwise
// clones the process-global CurrentHub, which carries no client: the
// SDK's sentry.Init global-state model, deliberately not used here).
// Repanic stays ON: after capture, net/http's own recovery owns the
// response (the default connection-tearing behavior): swallowing the
// panic instead would answer a bare 200 with an empty body.
func (e *Errors) Middleware(next http.Handler) http.Handler {
	if e == nil {
		return next
	}
	inner := sentryhttp.New(sentryhttp.Options{Repanic: true}).Handle(next)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := sentry.SetHubOnContext(r.Context(), e.hub.Clone())
		inner.ServeHTTP(w, r.WithContext(ctx))
	})
}

// SlogBridge returns a slog.Handler that forwards error-level records
// (and above) to Sentry while passing EVERY record through to next -
// the error-return paths: writeErr logs 500s at error level, and any
// future slow-query log rides the same seam. Attributes ride the
// event's slog context.
func (e *Errors) SlogBridge(next slog.Handler) slog.Handler {
	if e == nil {
		return next
	}
	return &slogBridge{errors: e, next: next}
}

type slogBridge struct {
	errors *Errors
	next   slog.Handler
}

func (b *slogBridge) Enabled(ctx context.Context, l slog.Level) bool {
	return b.next.Enabled(ctx, l)
}

func (b *slogBridge) Handle(ctx context.Context, r slog.Record) error {
	if r.Level >= slog.LevelError {
		ev := sentry.NewEvent()
		ev.Level = sentry.LevelError
		if r.Level >= slog.LevelError+4 {
			ev.Level = sentry.LevelFatal
		}
		ev.Message = r.Message
		attrs := map[string]interface{}{}
		r.Attrs(func(a slog.Attr) bool {
			attrs[a.Key] = a.Value.Any()
			return true
		})
		if len(attrs) > 0 {
			ev.Contexts = map[string]sentry.Context{"slog": attrs}
		}
		b.errors.hub.CaptureEvent(ev)
	}
	return b.next.Handle(ctx, r)
}

func (b *slogBridge) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &slogBridge{errors: b.errors, next: b.next.WithAttrs(attrs)}
}

func (b *slogBridge) WithGroup(name string) slog.Handler {
	return &slogBridge{errors: b.errors, next: b.next.WithGroup(name)}
}

// Capture reports one error directly (the explicit hook for paths that
// return errors without logging them at error level).
func (e *Errors) Capture(err error) {
	if e == nil || err == nil {
		return
	}
	e.hub.CaptureException(err)
}

// Flush drains the transport (best-effort, bounded).
func (e *Errors) Flush(timeout time.Duration) {
	if e == nil {
		return
	}
	e.hub.Flush(timeout)
}

// Close tears the SDK client down after a final flush (shutdown paths).
func (e *Errors) Close() {
	if e == nil {
		return
	}
	e.hub.Flush(2 * time.Second)
	e.client.Close()
}
