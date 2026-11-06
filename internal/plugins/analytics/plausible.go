package analytics

// plausible.go: the NATIVE Plausible adapter, implementing the
// describe/forwardEvent seam. Plausible's default script (script.js)
// AUTO-TRACKS pageviews by hooking pushState: that would leak
// resolved paths, so describe refuses every non-manual script variant
// (a boot-refusal: analytics stays off until the operator points
// script_url at script.manual.js or a manual combo variant). The SPA
// shim then calls plausible('pageview', {u: <route name>}): our
// sanitized name is the ONLY pageview that ever fires. Server-side
// forwards ride the /api/event endpoint (Plausible's server-side
// events API; self-hosted CE serves it too).

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"path"
	"strings"
)

// Plausible is the compiled-in Plausible provider (NamePlausible).
type Plausible struct{}

func init() { Register(NamePlausible, Plausible{}) }

func (Plausible) Name() string { return NamePlausible }

// Describe matches analytics.describe for Plausible.
func (Plausible) Describe(in DescribeInput) (DescribeResult, error) {
	// The data-content ban lives here: every Plausible script variant
	// WITHOUT "manual" in its name auto-tracks pageviews (script.js,
	// script.tagged-events.js, script.local.js, …) and would send
	// resolved URLs we never sanctioned. Refuse at boot with the fix
	// in the message.
	base := strings.ToLower(path.Base(strings.TrimSpace(in.ScriptURL)))
	if !strings.Contains(base, "manual") {
		return DescribeResult{}, fmt.Errorf(
			"plausible script_url must point at the MANUAL script variant (…/script.manual.js: auto-tracking stays off; combos like script.manual.tagged-events.js work too), got %q", in.ScriptURL)
	}
	if in.SiteID == "" {
		return DescribeResult{}, fmt.Errorf("plausible needs analytics.site_id (the domain configured in Plausible)")
	}
	tag := `<script defer src="` + html.EscapeString(in.ScriptURL) +
		`" data-domain="` + html.EscapeString(in.SiteID) + `"></script>`
	origins := scriptOrigins(in.ScriptURL)
	return DescribeResult{
		Name:         NamePlausible,
		ScriptTag:    tag,
		CSPScript:    origins,
		CSPConnect:   origins,
		ConfigSchema: nativeConfigSchema,
	}, nil
}

// ForwardEvent matches analytics.forwardEvent: POST {origin}/api/event
// with Plausible's server-side payload {domain, name, url, props}.
func (Plausible) ForwardEvent(ctx context.Context, client *http.Client, in ForwardEventInput) error {
	base := apiBase(in.ScriptURL)
	if base == "" {
		return fmt.Errorf("plausible forward: unparseable script url %q", in.ScriptURL)
	}
	body := map[string]any{
		"domain": in.SiteID,
		"name":   in.Event.Name,
	}
	if in.Event.URL != "" {
		// A route name ("tui/results"): the same sanitized shape the
		// SPA shim sends; Plausible requires an absolute URL, so tui
		// views ride the synthetic app:// scheme.
		if strings.Contains(in.Event.URL, "://") {
			body["url"] = in.Event.URL
		} else {
			body["url"] = "app://" + in.Event.URL
		}
	}
	if len(in.Event.Props) > 0 {
		body["props"] = in.Event.Props
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	return postJSON(ctx, client, base+"/api/event", raw)
}
