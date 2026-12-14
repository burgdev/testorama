package plugin

// analytics.go — the host side of the analytics-provider capability
// (openspec: add-plugin-platform): provider:analytics.collector.
//
// THE HOST OWNS THE SECURITY SURFACE (review round 1): the plugin's
// analytics.describe result is a PROPOSAL — script tag + CSP origins.
// The host validates the proposed origins against the OPERATOR
// ALLOWLIST before anything joins the Content-Security-Policy; a plugin
// can never widen the CSP by itself. ValidateAnalyticsProposal is the
// gate; the server lane applies its output to the policy.
//
// The wire shapes (AnalyticsDescribeInput/Result, AnalyticsEvent)
// match internal/plugins/analytics 1:1 — that package's native
// providers were lifted onto this capability with zero reshaping.

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
)

// AnalyticsProvider is one running analytics-collector plugin's surface.
type AnalyticsProvider interface {
	// ID is the plugin id.
	ID() string
	// Describe proposes the injection + CSP additions for one resolved
	// configuration (analytics.describe). The result is a PROPOSAL: the
	// host validates origins before extending CSP.
	Describe(ctx context.Context, in AnalyticsDescribeInput) (AnalyticsDescribeResult, error)
	// ForwardEvent sends one server-side event (analytics.forwardEvent).
	// Fire-and-forget: transport errors drop-and-count at the caller.
	ForwardEvent(ctx context.Context, in AnalyticsDescribeInput, event AnalyticsEvent) error
}

// analyticsProvider adapts one running pluginState to AnalyticsProvider.
type analyticsProvider struct {
	p *pluginState
}

func (a analyticsProvider) ID() string { return a.p.manifest.ID }

func (a analyticsProvider) Describe(ctx context.Context, in AnalyticsDescribeInput) (AnalyticsDescribeResult, error) {
	if a.p.curState() != StateRunning {
		return AnalyticsDescribeResult{}, fmt.Errorf("plugin %s: %w", a.p.manifest.ID, ErrNotRunning)
	}
	raw, err := a.p.callHook(ctx, MethodAnalyticsDescribe, in)
	if err != nil {
		return AnalyticsDescribeResult{}, err
	}
	var out AnalyticsDescribeResult
	if err := json.Unmarshal(raw, &out); err != nil {
		return AnalyticsDescribeResult{}, &ProtocolError{PluginID: a.ID(), Detail: fmt.Sprintf("%s result is not valid JSON: %v", MethodAnalyticsDescribe, err)}
	}
	if out.Name == "" || out.ScriptTag == "" {
		return AnalyticsDescribeResult{}, &ProtocolError{PluginID: a.ID(), Detail: fmt.Sprintf("%s result requires non-empty name and scriptTag", MethodAnalyticsDescribe)}
	}
	return out, nil
}

func (a analyticsProvider) ForwardEvent(ctx context.Context, in AnalyticsDescribeInput, event AnalyticsEvent) error {
	if a.p.curState() != StateRunning {
		return fmt.Errorf("plugin %s: %w", a.p.manifest.ID, ErrNotRunning)
	}
	raw, err := a.p.callHook(ctx, MethodAnalyticsForwardEvent, analyticsForwardEventParams{
		ScriptURL: in.ScriptURL, SiteID: in.SiteID, Event: event,
	})
	if err != nil {
		return err
	}
	var out analyticsForwardEventResult
	if err := json.Unmarshal(raw, &out); err != nil {
		return &ProtocolError{PluginID: a.ID(), Detail: fmt.Sprintf("%s result is not valid JSON: %v", MethodAnalyticsForwardEvent, err)}
	}
	return nil
}

// AnalyticsCollectors returns running analytics-collector providers,
// plugin id order.
func (h *Host) AnalyticsCollectors() []AnalyticsProvider {
	return collect(h, func(p *pluginState) bool {
		return p.curState() == StateRunning && p.manifest.HasCapability(CapAnalyticsCollector)
	}, func(p *pluginState) AnalyticsProvider { return analyticsProvider{p: p} })
}

// AnalyticsProposal is the validated output of ValidateAnalyticsProposal:
// what the host may actually apply (the script tag when its origin is
// allowlisted, and the CSP origins that passed the operator allowlist).
type AnalyticsProposal struct {
	Name       string
	ScriptTag  string   // "" when the script origin is not allowlisted
	CSPScript  []string // only allowlisted origins
	CSPConnect []string // only allowlisted origins
	// Rejected lists the origins the proposal carried that the operator
	// allowlist refused (surfaced in logs/boot alarms — visible, never
	// silently dropped AND never silently applied).
	Rejected []string
}

// ValidateAnalyticsProposal enforces the operator allowlist over one
// analytics.describe PROPOSAL. Rules:
//
//   - every proposed origin (script-src AND connect-src) must be
//     allowlisted verbatim (scheme://host[:port]) to join the CSP;
//   - the script tag's own origin must be allowlisted for the tag to
//     be injected at all — a tag the CSP would immediately block is a
//     misconfiguration, not a degraded mode;
//   - an EMPTY allowlist disables provider injection entirely (the
//     operator has not opted into any analytics egress).
//
// Malformed origins never match (an allowlist entry that does not parse
// matches nothing; a proposed origin that does not parse is rejected).
func ValidateAnalyticsProposal(proposal AnalyticsDescribeResult, allowlist []string) AnalyticsProposal {
	allowed := map[string]bool{}
	for _, o := range allowlist {
		if u, err := url.Parse(strings.TrimSpace(o)); err == nil && u.Scheme != "" && u.Host != "" {
			allowed[schemeHost(u)] = true
		}
	}
	out := AnalyticsProposal{Name: proposal.Name}
	take := func(origins []string) (kept []string) {
		for _, o := range origins {
			key := normalizeOrigin(o)
			if key != "" && allowed[key] {
				kept = append(kept, key)
			} else {
				out.Rejected = append(out.Rejected, o)
			}
		}
		return kept
	}
	out.CSPScript = take(proposal.CSPScript)
	out.CSPConnect = take(proposal.CSPConnect)
	// The script tag's origin: derive from the tag's src attribute.
	if src := scriptTagSrc(proposal.ScriptTag); src != "" {
		if u, err := url.Parse(src); err == nil && u.Scheme != "" && u.Host != "" && allowed[schemeHost(u)] {
			out.ScriptTag = proposal.ScriptTag
		} else {
			out.Rejected = append(out.Rejected, src)
		}
	}
	return out
}

// schemeHost renders scheme://host[:port] (the CSP origin form).
func schemeHost(u *url.URL) string {
	if u.Port() == "" || (u.Scheme == "https" && u.Port() == "443") || (u.Scheme == "http" && u.Port() == "80") {
		return u.Scheme + "://" + u.Hostname()
	}
	return u.Scheme + "://" + u.Host
}

// normalizeOrigin canonicalizes one proposed origin for matching
// ("" when unparseable — never matches).
func normalizeOrigin(o string) string {
	u, err := url.Parse(strings.TrimSpace(o))
	if err != nil || u.Scheme == "" || u.Host == "" {
		return ""
	}
	return schemeHost(u)
}

// scriptTagSrc extracts src="…" from a script tag (the proposal's own
// origin claim). Best-effort attribute scan; "" when absent.
func scriptTagSrc(tag string) string {
	lower := strings.ToLower(tag)
	i := strings.Index(lower, "src")
	if i < 0 {
		return ""
	}
	rest := tag[i+3:]
	rest = strings.TrimLeft(rest, " \t")
	if !strings.HasPrefix(rest, "=") {
		return ""
	}
	rest = strings.TrimLeft(rest[1:], " \t")
	if len(rest) < 2 {
		return ""
	}
	q := rest[0]
	if q != '"' && q != '\'' {
		// unquoted value
		if j := strings.IndexAny(rest, " \t>"); j > 0 {
			return rest[:j]
		}
		return rest
	}
	if j := strings.IndexByte(rest[1:], q); j >= 0 {
		return rest[1 : 1+j]
	}
	return ""
}
