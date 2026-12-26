package analytics

// umami.go: the NATIVE Umami adapter (one of the two compiled-in
// providers), implementing the describe/forwardEvent seam. Umami's
// script tracks by itself by default; the describe result carries
// data-auto-track="false" in the rendered tag (the data-content ban)
// and the SPA shim (lib/analytics.ts) sends route names itself through
// the tracker's function form.
// Server-side forwards ride the /api/send endpoint (umami v2 event
// API) with a synthetic server User-Agent: umami rejects blank UAs.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
)

// Umami is the compiled-in Umami provider (NameUmami).
type Umami struct{}

func init() { Register(NameUmami, Umami{}) }

func (Umami) Name() string { return NameUmami }

// Describe matches analytics.describe for Umami.
func (Umami) Describe(in DescribeInput) (DescribeResult, error) {
	if in.SiteID == "" {
		return DescribeResult{}, fmt.Errorf("umami needs analytics.site_id (the website id)")
	}
	// data-auto-track="false": the tracker's own tracking OFF: the SPA
	// tracks ROUTE NAMES via the shim (lib/analytics.ts), never resolved
	// paths. data-auto-pageview is read only from tracker v3.2.0 on.
	tag := `<script defer src="` + html.EscapeString(in.ScriptURL) +
		`" data-website-id="` + html.EscapeString(in.SiteID) +
		`" data-auto-track="false"></script>`
	origins := scriptOrigins(in.ScriptURL)
	return DescribeResult{
		Name:      NameUmami,
		ScriptTag: tag,
		// Script and ingest share one origin for both native providers.
		CSPScript:    origins,
		CSPConnect:   origins,
		ConfigSchema: nativeConfigSchema,
	}, nil
}

// ForwardEvent matches analytics.forwardEvent: POST {origin}/api/send
// with umami's v2 event payload {type: "event", payload: {…}}.
func (Umami) ForwardEvent(ctx context.Context, client *http.Client, in ForwardEventInput) error {
	base := apiBase(in.ScriptURL)
	if base == "" {
		return fmt.Errorf("umami forward: unparseable script url %q", in.ScriptURL)
	}
	payload := map[string]any{
		"website":  in.SiteID,
		"hostname": "testorama-server",
		"language": "server",
		"referrer": "",
		"url":      in.Event.URL,
		"name":     in.Event.Name,
	}
	if len(in.Event.Props) > 0 {
		payload["props"] = in.Event.Props
	}
	body, err := json.Marshal(map[string]any{
		"type": "event", "payload": payload,
	})
	if err != nil {
		return err
	}
	return postJSON(ctx, client, base+"/api/send", body)
}

// nativeConfigSchema is the config fragment both native providers
// describe (the protocol's analytics.describe surface): the two knobs
// [analytics] already carries.
var nativeConfigSchema = map[string]any{
	"script_url": map[string]any{"type": "string", "description": "the provider's script URL"},
	"site_id":    map[string]any{"type": "string", "description": "the tool's site/website id"},
}

// postJSON is the shared forward transport: POST, JSON body, the
// synthetic server UA, and a bounded timeout when the caller's client
// carries none.
func postJSON(ctx context.Context, client *http.Client, url string, body []byte) error {
	if client == nil {
		client = &http.Client{}
	}
	if client.Timeout == 0 {
		client = &http.Client{Timeout: forwardTimeout}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", forwardUserAgent)
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	drainLimited(resp.Body)
	if resp.StatusCode >= 300 {
		return fmt.Errorf("analytics forward: %s answered %s", url, resp.Status)
	}
	return nil
}

// drainLimited reads-and-discards a (small) response body so the
// connection can be reused, capped at 4 KiB: provider ingest answers
// are a line of JSON at most, and a pathological answer must never pin
// memory.
func drainLimited(r interface{ Read([]byte) (int, error) }) {
	_, _ = r.Read(make([]byte, 4096))
}
