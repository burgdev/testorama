// Analytics proxy plane (openspec: add-pluggable-analytics): the CORE
// side of the plugin split. Core owns the generic seams only: the
// <head> injection point (routes_ui.go), the CSP merge and the TUI
// proxy endpoints below: and resolves every provider-specific behavior
// through the compiled-in plugin registry (internal/plugins/analytics).
//
// Surface (results:read, the same session/PAT the TUI already holds -
// a read-level operation, no new scope; see auth/routes.go):
//
//	GET  /api/v1/analytics/active   {active, provider, errors}: the TUI
//	                                calls this ONCE on connect; false ⇒
//	                                it never sends another analytics call
//	POST /api/v1/analytics/event    {name, props} → 204 always
//	                                (fire-and-forget: the server
//	                                forwards to the configured provider
//	                                or silently drops when unset)
//
// ZERO-TELEMETRY LAW: an unconfigured deployment (provider "none",
// empty DSN) injects nothing, initializes nothing and forwards nothing
// : the plane exists but every path short-circuits. Pinned by
// TestZeroTelemetry.
//
// DATA-CONTENT BAN: the proxy forwards a CLOSED event grammar only
// (analyticsEventPolicy): names AND property keys from the spec'd set,
// short string values. The server never relays arbitrary client-chosen
// payloads to the analytics tool, so no user identifier or test-data
// content can ride this lane by construction.
//
// ORG-STAMP DISPOSITION (add-audit-fixes-4 fix-round MUST-1): this
// plane is deliberately NON-TENANT and stays reachable by org-bound
// principals — the lanes ride results:read, the SAME session/PAT the
// TUI already holds (the add-pluggable-analytics ruling: no new
// scope), and the TUI's principal is org-bound in every org-mode
// deployment. Nothing here addresses tenant data: the active check's
// response is three global fields ({active, provider, errors}) with
// no org/project dimension, and the event lane forwards only the
// closed grammar above. The stamp battery pins that shape (an
// org-stamped key's response carries no tenant data); the DATA-CONTENT
// BAN is the enforcement, not a gate.
package server

import (
	"context"
	"encoding/json"
	"html"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync/atomic"
	"time"

	"github.com/burgdev/testorama/internal/config/cfgfile"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/live"
	"github.com/burgdev/testorama/internal/obs"
	"github.com/burgdev/testorama/internal/plugins/analytics"
)

// analyticsQueueCap bounds the fire-and-forget forwarding lane: a slow
// provider backs up to this many events, then drops are counted (the
// audit-sink precedent: observability, never correctness).
const analyticsQueueCap = 256

// analyticsEventPolicy is the closed event grammar the proxy lane
// forwards: event name → allowed property keys. Same set for the TUI
// lane and the server-emitted tui_connected (openspec
// add-pluggable-analytics "Event set"): feature VARIANTS only, never
// data content.
var analyticsEventPolicy = map[string]map[string]bool{
	"tui_view":       {"view": true},
	"tui_connected":  {},
	"compare_mode":   {"mode": true},
	"filter_applied": {"type": true},
	"export_used":    {"format": true},
	"grouping_used":  {"grouping": true},
}

// analyticsPropLen caps one forwarded property value (route names and
// feature variants are short; anything longer is dropped as garbage).
const analyticsPropLen = 64

// tuiViewRe is the tui_view grammar: an enum-friendly view slug
// (letters and dashes, 1-32 chars, letter-first: "results",
// "dashboards"). The ROUTE NAME lane: anything else (path traversal,
// queries, tokens smuggled as a view value) drops the whole event -
// the SANITIZED props value is validated, never the raw body value.
var tuiViewRe = regexp.MustCompile(`^[a-z][a-z-]{0,31}$`)

// analyticsPlane is the server-owned analytics state, built once at
// boot from the [analytics]/[errors] config. A nil provider (the zero
// plane) is fully OFF.
type analyticsPlane struct {
	provider  analytics.Provider       // nil = analytics off
	describe  analytics.DescribeResult // the boot-resolved analytics.describe result
	scriptURL string
	siteID    string

	headHTML string // tags injected before </head> in the SPA shell ("" = none)
	csp      string // full CSP when any addition is active; "" = the base policy

	// Forwarding lane: a bounded queue drained by one worker. The TUI's
	// POSTs enqueue and answer 204; delivery outcome is counted, never
	// surfaced (fire-and-forget).
	queue   chan analytics.Event
	dropped atomic.Int64
	client  *http.Client

	// tuiSeen dedupes the tui_connected event: one per process lifetime
	// (User-Agent-detected on the active check: the TUI's once-on-connect
	// call IS the connect signal).
	tuiSeen atomic.Bool

	runCtx context.Context // lifecycle for the worker: JobsCtx or Background, AND the server's own (Close)

	// done closes when forwardLoop returned (also on its no-provider early
	// return) or when the plane refused at boot (settle: the loop never
	// started): Close's bounded wait reads it. cancelRun and afterStop are
	// the derived lifecycle's releases (initAnalytics).
	done      chan struct{}
	cancelRun context.CancelFunc
	afterStop func() bool
}

// initAnalytics resolves the plane from config at boot. Failures are
// loud + surfaced on the event stream (the plugins.off precedent) and
// the affected half stays OFF: a misconfigured analytics section must
// never take the server down with it (infrastructure concern, not
// product), but it must also never boot silently doing nothing.
// Error tracking is NOT resolved here: it is hard-wired in core
// (internal/obs, initialized in cmd main before any dispatch: the
// user ruling); this plane only renders its DSN into the shell meta.
func (s *Server) initAnalytics() {
	cfg := s.cfg.Analytics
	// THE DERIVED LIFECYCLE (fix-env-planes-close R-E3, the plugin plane's
	// R-E2): Options.JobsCtx (nil = Background) as the parent AND the
	// server's own lifecycle — Close cancels s.baseCtx, the AfterFunc
	// cancels runCtx a moment later — so either ends the loop. Both
	// releases run when the loop returns (the goroutine below) or when
	// the plane refuses at boot (settle, before each early return), so a
	// loop that exited early (no provider) or never started holds nothing.
	parent := s.opt.JobsCtx
	if parent == nil {
		parent = context.Background()
	}
	runCtx, cancelRun := context.WithCancel(parent)
	afterStop := context.AfterFunc(s.baseCtx, cancelRun)
	p := &analyticsPlane{
		queue:     make(chan analytics.Event, analyticsQueueCap),
		client:    &http.Client{Timeout: 5 * time.Second},
		runCtx:    runCtx,
		done:      make(chan struct{}),
		cancelRun: cancelRun,
		afterStop: afterStop,
	}
	s.analytics = p

	if cfg.Provider != "" && cfg.Provider != cfgfile.AnalyticsNone {
		prov, ok := analytics.Lookup(cfg.Provider)
		if !ok {
			s.analyticsOffAlarm("analytics",
				"unknown provider "+cfg.Provider+" (native: "+strings.Join(analytics.Names(), ", ")+"; every other tool is a plugin build)")
			// the loop never starts on a boot refusal: done closes here, or Close pays the bound for it
			p.settle()
			return
		}
		// analytics.describe (the plugin-protocol seam): render the
		// injection + CSP once; a describe error is a boot-refusal -
		// analytics stays OFF, loudly (never fatal, never half-on).
		desc, err := prov.Describe(analytics.DescribeInput{ScriptURL: cfg.ScriptURL, SiteID: cfg.SiteID})
		if err != nil {
			s.analyticsOffAlarm("analytics", err.Error())
			// the loop never starts on a boot refusal: done closes here, or Close pays the bound for it
			p.settle()
			return
		}
		p.provider, p.describe = prov, desc
		p.scriptURL, p.siteID = cfg.ScriptURL, cfg.SiteID
		s.log.Info("analytics: forwarding + shell injection active",
			"provider", prov.Name())
	}

	// Error tracking: core-owned (internal/obs, initialized in cmd main
	// BEFORE the server boots so config/migration/boot errors are
	// captured). The main() seam also bridges the process logger: the
	// server's slog.Default() picks that up; nothing to do here but the
	// shell meta tag (renderHeadInjection below).

	// The <head> injection + CSP merge are computed ONCE at boot: the
	// shell serves on every request, and the tags/CSP are boot-time-only
	// config (restart to apply).
	p.headHTML = s.renderHeadInjection()
	p.csp = s.renderExtendedCSP()
	go func() {
		defer p.settle()
		p.forwardLoop()
	}()
}

// settle marks the loop returned (done closes: Close's bounded wait reads
// it) and releases the derived lifecycle — the AfterFunc registration and
// the context. THE ONE EXIT for the loop's own return (also its no-provider
// early return) and for a plane that booted OFF (initAnalytics' two boot
// refusals), so Close never waits the bound for a loop that never ran.
func (p *analyticsPlane) settle() {
	close(p.done)
	p.afterStop()
	p.cancelRun()
}

// analyticsLoopDone exposes the forward loop's done channel for Close's
// bounded wait (nil when the plane was never built).
func (s *Server) analyticsLoopDone() <-chan struct{} {
	if s.analytics == nil {
		return nil
	}
	return s.analytics.done
}

// analyticsOffAlarm surfaces an analytics/errors half going dark at
// boot on the event stream + log (visible at 3am, not just in the boot
// scrollback).
func (s *Server) analyticsOffAlarm(which, reason string) {
	s.log.Error("analytics: "+which+" stays off", "reason", reason)
	actx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	live.EmitAlarm(actx, s.db, s.log, "analytics.off", map[string]any{
		"which": which, "reason": reason, "kept": "off"})
}

// renderHeadInjection builds the tags injected before </head> in the
// SPA shell: the provider's script tag and the error-DSN meta the SPA
// reads to gate its Sentry init (a meta tag, not an inline script -
// the CSP keeps script-src 'self' with no inline carve-outs). "" when
// nothing is configured (the shell serves byte-identical).
func (s *Server) renderHeadInjection() string {
	var b strings.Builder
	if p := s.analytics; p != nil && p.provider != nil {
		b.WriteString(p.describe.ScriptTag)
	}
	if dsn := s.cfg.Errors.DSN; dsn != "" {
		b.WriteString(`<meta name="testorama-errors-dsn" content="`)
		b.WriteString(html.EscapeString(dsn))
		b.WriteString(`">`)
	}
	return b.String()
}

// renderExtendedCSP builds the shell CSP when the injection is active:
// script-src gains the provider's script origin, connect-src gains the
// provider's beacons and the error-DSN ingest origin. "" when nothing
// is configured: the shell then serves the exact base policy
// (TestZeroTelemetry pins byte equality).
func (s *Server) renderExtendedCSP() string {
	if s.analytics == nil {
		return ""
	}
	p := s.analytics
	var scripts, connects []string
	if p != nil && p.provider != nil {
		// analytics.describe carried the provider's CSP origins; the
		// DSN origin joins connect-src below.
		scripts = append(scripts, p.describe.CSPScript...)
		connects = append(connects, p.describe.CSPConnect...)
	}
	if dsn := s.cfg.Errors.DSN; dsn != "" {
		if o, err := url.Parse(strings.TrimSpace(dsn)); err == nil && o.Host != "" {
			connects = append(connects, o.Scheme+"://"+o.Host)
		}
	}
	if len(scripts) == 0 && len(connects) == 0 {
		return ""
	}
	scriptSrc, connectSrc := "'self'", "'self'"
	if len(scripts) > 0 {
		scriptSrc += " " + strings.Join(scripts, " ")
	}
	if len(connects) > 0 {
		connectSrc += " " + strings.Join(connects, " ")
	}
	// s.uiCSP (never the bare rendering): the user-content-domain origin
	// (add-security-gates 8.14) must ride the analytics rendering too —
	// the shell that beacons analytics is the same shell whose attachment
	// fetches follow the content redirect.
	return s.uiCSP(scriptSrc, connectSrc)
}

// forwardLoop drains the forwarding queue: one worker, per-event
// timeout, drop-counting on failure. Runs until the server lifecycle
// context ends (the caller's JobsCtx or Close — initAnalytics derives
// both); its goroutine closes done on return, also on this function's
// no-provider early return, which Close waits on (bounded).
func (p *analyticsPlane) forwardLoop() {
	if p.provider == nil {
		return // nothing configured: the loop never even listens
	}
	for {
		select {
		case <-p.runCtx.Done():
			return
		case ev := <-p.queue:
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			// analytics.forwardEvent (the plugin-protocol seam).
			err := p.provider.ForwardEvent(ctx, p.client, analytics.ForwardEventInput{
				ScriptURL: p.scriptURL, SiteID: p.siteID, Event: ev,
			})
			cancel()
			if err != nil {
				n := p.dropped.Add(1)
				if n%100 == 1 {
					slog.Default().Warn("analytics: event forwarding failed (provider unreachable?)",
						"dropped", n, "err", err.Error())
				}
			}
		}
	}
}

// enqueue offers one event to the forwarding lane; a full queue drops
// (counted): a lagging provider must never stall a request handler.
func (p *analyticsPlane) enqueue(ev analytics.Event) {
	if p == nil || p.provider == nil {
		return
	}
	select {
	case p.queue <- ev:
	default:
		p.dropped.Add(1)
	}
}

// active reports whether analytics forwarding is configured.
func (p *analyticsPlane) active() bool {
	return p != nil && p.provider != nil
}

// isTUIUserAgent detects the TUI client: the TUI lane sets
// "User-Agent: testorama-tui/<version>" on its API calls (no
// identifier beyond the product name).
func isTUIUserAgent(ua string) bool {
	return strings.Contains(strings.ToLower(ua), "testorama-tui")
}

func (s *Server) routesAnalytics(m *http.ServeMux) {
	m.HandleFunc("GET /api/v1/analytics/active", s.handleAnalyticsActive)
	m.HandleFunc("POST /api/v1/analytics/event", s.handleAnalyticsEvent)
}

// handleAnalyticsActive answers the TUI's once-on-connect check. The
// response carries the spec'd {active} plus the provider/errors state
// (the read-only global surface: an admin can see analytics is on
// without touching the config). A TUI User-Agent on this call IS the
// connect signal: one tui_connected event per process, forwarded only
// when analytics is configured.
func (s *Server) handleAnalyticsActive(w http.ResponseWriter, r *http.Request) {
	p := s.analytics
	provider := cfgfile.AnalyticsNone
	if p.active() {
		provider = p.provider.Name()
		// The dedup flag is only consumed when the UA actually matches:
		// a browser's active check (no TUI UA) must not spend the
		// process's one tui_connected.
		if isTUIUserAgent(r.UserAgent()) && !p.tuiSeen.Swap(true) {
			p.enqueue(analytics.Event{Name: "tui_connected"})
		}
	}
	s.writeJSON(w, http.StatusOK, map[string]any{
		"active":   p.active(),
		"provider": provider,
		"errors":   s.cfg.Errors.DSN != "",
	})
}

// analyticsEventBody is the TUI's event shape (the proposal's contract).
type analyticsEventBody struct {
	Name  string            `json:"name"`
	Props map[string]string `json:"props"`
}

// handleAnalyticsEvent is the TUI's forwarding lane: validate against
// the closed grammar, enqueue, 204. Malformed JSON is a 400 (a client
// bug the TUI developer needs to see); every VALID body gets 204 -
// forwarding outcome is never surfaced (fire-and-forget).
func (s *Server) handleAnalyticsEvent(w http.ResponseWriter, r *http.Request) {
	var body analyticsEventBody
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	allowed, ok := analyticsEventPolicy[body.Name]
	if !ok {
		// Unknown event names drop silently (204): the grammar is the
		// privacy law: the server forwards nothing outside it: and the
		// endpoint's contract is fire-and-forget regardless.
		w.WriteHeader(http.StatusNoContent)
		return
	}
	props := make(map[string]string, len(body.Props))
	for k, v := range body.Props {
		if !allowed[k] {
			continue
		}
		if len(v) > analyticsPropLen {
			v = v[:analyticsPropLen]
		}
		props[k] = v
	}
	ev := analytics.Event{Name: body.Name, Props: props}
	if body.Name == "tui_view" {
		// The ROUTE NAME lane: "tui/results", never a resolved path. The
		// SANITIZED props value is the source (whitelist-filtered +
		// length-capped above); the enum grammar then drops traversal /
		// query / token shapes the caps alone would pass through.
		view := props["view"]
		if !tuiViewRe.MatchString(view) {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		ev.URL = "tui/" + view
	}
	s.analytics.enqueue(ev)
	w.WriteHeader(http.StatusNoContent)
}

// errorsMiddleware wraps the handler tree with the core error plane's
// panic capture (obs.ErrorsPlane: initialized in cmd main before the
// server boots; nil there = no wrap, zero-telemetry intact).
func (s *Server) errorsMiddleware(next http.Handler) http.Handler {
	return obs.ErrorsPlane().Middleware(next)
}
