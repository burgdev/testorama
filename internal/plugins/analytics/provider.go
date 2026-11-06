package analytics

// provider.go: the provider seam + the boot registry. Core owns
// NOTHING provider-specific: it resolves the configured provider name
// through this registry at boot and delegates via two methods whose
// shapes MATCH the future plugin-protocol methods 1:1 (openspec
// add-plugin-platform, user ruling: plugins speak PUBLIC JSON-RPC,
// never internal signals):
//
//	analytics.describe     → Provider.Describe     (injection + CSP for one config)
//	analytics.forwardEvent → Provider.ForwardEvent (one server-side event)
//
// Every type crossing this seam is plain JSON-shaped data: the
// add-plugin-platform lane lifts this package into a stdio JSON-RPC
// process with zero reshaping. The package imports NOTHING from
// server/config internals (provider tokens are protocol constants
// here; the config layer spells its own copies).

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

// Provider name tokens (protocol vocabulary; cfgfile validates the
// same spellings as [analytics] provider values).
const (
	NameNone      = "none"
	NameUmami     = "umami"
	NamePlausible = "plausible"
)

// Event is one analytics event: the analytics.forwardEvent payload.
// URL carries a ROUTE NAME ("tui/results"), never a resolved path;
// Props carry feature-variant properties only (mode: "diff"|"dual" …).
// The host enforces the closed event grammar before anything reaches
// a provider: providers may assume a pre-validated event.
type Event struct {
	Name  string            `json:"name"`
	URL   string            `json:"url,omitempty"` // route name; "" for non-view events
	Props map[string]string `json:"props,omitempty"`
}

// DescribeInput is the resolved provider configuration describe
// renders from (plain data: the wire shape of describe's params).
type DescribeInput struct {
	ScriptURL string `json:"scriptUrl"`
	SiteID    string `json:"siteId"`
}

// DescribeResult is the analytics.describe payload: everything the
// host needs for the SPA shell injection and the CSP merge.
type DescribeResult struct {
	Name string `json:"name"`
	// ScriptTag is the complete <script …></script> element injected
	// before </head>; the rendered tag MUST disable auto-pageview
	// tracking (the data-content ban: the SPA tracks ROUTE NAMES via
	// its shim, never resolved paths).
	ScriptTag string `json:"scriptTag"`
	// CSPScript lists origins joining CSP script-src (the script's own origin).
	CSPScript []string `json:"cspScript,omitempty"`
	// CSPConnect lists origins joining CSP connect-src (the provider's beacons).
	CSPConnect []string `json:"cspConnect,omitempty"`
	// ConfigSchema is the provider's config fragment (the protocol's
	// describe surface; native providers carry their two knobs).
	ConfigSchema map[string]any `json:"configSchema,omitempty"`
}

// ForwardEventInput mirrors analytics.forwardEvent: one event plus the
// resolved configuration the forward targets.
type ForwardEventInput struct {
	ScriptURL string `json:"scriptUrl"`
	SiteID    string `json:"siteId"`
	Event     Event  `json:"event"`
}

// Provider is the internal seam matching the plugin-protocol methods.
// Implementations are the compiled-in native adapters (umami.go,
// plausible.go, registered via init()); a protocol-speaking process
// plugin implements the same two shapes over stdio JSON-RPC.
type Provider interface {
	// Name is the provider's token (NameUmami, NamePlausible…).
	Name() string
	// Describe matches analytics.describe: render the injection + CSP
	// additions for one resolved configuration. An error is a
	// boot-refusal: the host keeps analytics OFF, loudly (log +
	// event-stream alarm); the message names the fix.
	Describe(in DescribeInput) (DescribeResult, error)
	// ForwardEvent matches analytics.forwardEvent: send one event to
	// the provider's server-side API (the TUI proxy lane). Transport
	// errors return; the host drops-and-counts, never retries and
	// never surfaces outcomes to the caller (fire-and-forget).
	ForwardEvent(ctx context.Context, client *http.Client, in ForwardEventInput) error
}

// registry holds the compiled-in providers, keyed by token. Registered
// once from adapter init()s; read on every boot.
var (
	regMu sync.RWMutex
	reg   = map[string]Provider{}
)

// Register adds one provider at boot. Called from adapter init()
// (compiled-in lane); a duplicate name is a build bug and panics
// loudly at init time rather than booting the wrong adapter.
func Register(name string, p Provider) {
	if name == "" || p == nil {
		panic(fmt.Sprintf("analytics: provider %q registered incomplete (build bug)", name))
	}
	regMu.Lock()
	defer regMu.Unlock()
	if _, dup := reg[name]; dup {
		panic(fmt.Sprintf("analytics: provider %q registered twice (build bug)", name))
	}
	reg[name] = p
}

// Lookup resolves a provider by its token.
func Lookup(name string) (Provider, bool) {
	regMu.RLock()
	defer regMu.RUnlock()
	p, ok := reg[name]
	return p, ok
}

// Names lists the registered provider tokens, sorted (boot logs, docs).
func Names() []string {
	regMu.RLock()
	defer regMu.RUnlock()
	out := make([]string, 0, len(reg))
	for name := range reg {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// hostShapeRe is the CSP-splice-safe host grammar, mirrored from
// cfgfile.ValidHostShape (fix-round finding 3): url.Parse accepts
// hosts like "a.com;script-src" verbatim, and such a host joined into
// a CSP would start a NEW directive. Duplicated here on purpose: the
// plugin seam imports NOTHING from config internals (the plugin-
// platform ruling), so the guard lives beside its defensive use too.
var hostShapeRe = regexp.MustCompile(`^[A-Za-z0-9.\-\[\]:]+$`)

// scriptOrigins derives the CSP origins for a script URL
// (scheme://host[:port]: both native providers serve script and
// ingest API on the same origin). DEFENSIVE host-shape guard
// (fix-round finding 3): config validation already refuses
// URL-unsafe hosts, but a hand-built Config that slips through must
// never splice CSP directives: hosts outside the
// letters/digits/dots/dashes/colons/brackets grammar answer nil, not
// an origin.
func scriptOrigins(scriptURL string) []string {
	u, err := url.Parse(strings.TrimSpace(scriptURL))
	if err != nil || u.Scheme == "" || u.Host == "" {
		return nil
	}
	if !hostShapeRe.MatchString(u.Host) {
		return nil
	}
	return []string{u.Scheme + "://" + u.Host}
}

// apiBase derives the provider API root from the script URL: both
// native providers serve their server-side API on the SAME origin as
// the script. "" for an unparseable URL (describe already refused the
// boot on those).
func apiBase(scriptURL string) string {
	if o := scriptOrigins(scriptURL); len(o) == 1 {
		return o[0]
	}
	return ""
}

// forwardUserAgent is the UA on server-side forwards. Both providers
// require a User-Agent on their ingest APIs (blank UAs are rejected as
// bot traffic); it carries NO deployment-identifying data.
const forwardUserAgent = "Testorama-server (analytics forwarding; self-hosted)"

// forwardTimeout bounds one server-side forward when the caller's
// client carries no timeout.
const forwardTimeout = 5 * time.Second
