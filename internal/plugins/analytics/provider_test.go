package analytics

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"
)

// TestRegistryNativeProviders: the two NATIVE providers are registered
// at boot (init), and only those two (the closed native set: every
// other tool is a plugin build).
func TestRegistryNativeProviders(t *testing.T) {
	names := Names()
	if len(names) != 2 || names[0] != NamePlausible || names[1] != NameUmami {
		t.Fatalf("native registry = %v, want exactly [plausible umami]", names)
	}
	for _, n := range names {
		if _, ok := Lookup(n); !ok {
			t.Errorf("Lookup(%q) miss", n)
		}
	}
	if _, ok := Lookup("matomo"); ok {
		t.Error("Lookup(matomo) must miss: non-native tools are plugin builds, not registry entries")
	}
	if _, ok := Lookup(NameNone); ok {
		t.Error("Lookup(none) must miss: none is the unconfigured token, not a provider")
	}
}

// describeOf fetches a provider and runs describe (the seam every
// test below exercises).
func describeOf(t *testing.T, name string, in DescribeInput) DescribeResult {
	t.Helper()
	p, ok := Lookup(name)
	if !ok {
		t.Fatalf("Lookup(%q) miss", name)
	}
	res, err := p.Describe(in)
	if err != nil {
		t.Fatalf("%s describe: %v", name, err)
	}
	return res
}

// TestUmamiDescribeAutoTrackOff: THE data-content ban: umami's rendered
// tag must turn the tracker's own tracking off by the switch the tracker
// reads, data-auto-track (the SPA tracks route names itself). The tag is
// compared whole: the script URL, the site id and that one switch.
// describe also carries the CSP origins and the config fragment.
func TestUmamiDescribeAutoTrackOff(t *testing.T) {
	res := describeOf(t, NameUmami, DescribeInput{
		ScriptURL: "https://umami.example.com/script.js", SiteID: "web-123",
	})
	want := `<script defer src="https://umami.example.com/script.js" data-website-id="web-123" data-auto-track="false"></script>`
	if res.ScriptTag != want {
		t.Errorf("umami tag:\n got %s\nwant %s", res.ScriptTag, want)
	}
	if !reflect.DeepEqual(res.CSPScript, []string{"https://umami.example.com"}) ||
		!reflect.DeepEqual(res.CSPConnect, []string{"https://umami.example.com"}) {
		t.Errorf("umami CSP origins = %v / %v", res.CSPScript, res.CSPConnect)
	}
	if res.ConfigSchema == nil || res.ConfigSchema["site_id"] == nil {
		t.Errorf("umami describe lacks the config fragment: %v", res.ConfigSchema)
	}
	// Attribute injection stays escaped; missing site id refuses.
	p, _ := Lookup(NameUmami)
	if _, err := p.Describe(DescribeInput{ScriptURL: `https://x.example/a"b`, SiteID: `w"i`}); err != nil {
		t.Fatalf("escaped describe should succeed: %v", err)
	}
	res2, err := p.Describe(DescribeInput{ScriptURL: "https://x.example/script.js"})
	if err == nil || !strings.Contains(err.Error(), "site_id") {
		t.Fatalf("describe without site_id = (%v, %v), want refusal naming site_id", res2, err)
	}
}

// TestUmamiForwardEvent: the server-side forward rides POST
// {origin}/api/send with the umami v2 event payload shape (website,
// name, url, props) and a non-empty User-Agent (umami rejects blank
// UAs as bot traffic).
func TestUmamiForwardEvent(t *testing.T) {
	var gotPath, gotUA string
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotUA = r.URL.Path, r.Header.Get("User-Agent")
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &gotBody)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	p, _ := Lookup(NameUmami)
	err := p.ForwardEvent(context.Background(), srv.Client(), ForwardEventInput{
		ScriptURL: srv.URL + "/script.js", SiteID: "web-1",
		Event: Event{Name: "tui_view", URL: "tui/results", Props: map[string]string{"view": "results"}},
	})
	if err != nil {
		t.Fatalf("forward: %v", err)
	}
	if gotPath != "/api/send" {
		t.Errorf("forward path = %q, want /api/send", gotPath)
	}
	if strings.TrimSpace(gotUA) == "" {
		t.Error("forward carried no User-Agent (umami rejects blank UAs)")
	}
	payload, _ := gotBody["payload"].(map[string]any)
	if payload == nil {
		t.Fatal("forward body missing payload object")
	}
	if payload["website"] != "web-1" || payload["name"] != "tui_view" ||
		payload["url"] != "tui/results" ||
		!reflect.DeepEqual(payload["props"], map[string]any{"view": "results"}) {
		t.Errorf("forward payload = %v", payload)
	}
	if gotBody["type"] != "event" {
		t.Errorf("forward type = %v, want event", gotBody["type"])
	}
}

// TestForwardEventErrorSurfaces: transport/HTTP failures return as
// errors (the proxy drops-and-counts; it never retries).
func TestForwardEventErrorSurfaces(t *testing.T) {
	p, _ := Lookup(NameUmami)
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	err := p.ForwardEvent(ctx, nil, ForwardEventInput{
		ScriptURL: "https://analytics.invalid.example/script.js", SiteID: "w",
		Event: Event{Name: "x"},
	})
	if err == nil {
		t.Fatal("forward to unreachable host returned nil")
	}
}

// TestPlausibleDescribeManualScript: describe refuses every
// auto-tracking script variant (script.js, tagged-events, local) and
// accepts the manual variants: the data-content ban enforced at the
// provider seam (a boot-refusal when it fails).
func TestPlausibleDescribeManualScript(t *testing.T) {
	p, _ := Lookup(NamePlausible)
	bad := []string{
		"https://p.example.com/script.js",
		"https://p.example.com/script.tagged-events.js",
		"https://p.example.com/js/script.local.js",
	}
	for _, u := range bad {
		if _, err := p.Describe(DescribeInput{ScriptURL: u, SiteID: "example.com"}); err == nil {
			t.Errorf("Describe(%q) accepted an auto-tracking script", u)
		} else if !strings.Contains(err.Error(), "manual") {
			t.Errorf("Describe(%q) error lacks the manual-script fix: %v", u, err)
		}
	}
	good := []string{
		"https://p.example.com/script.manual.js",
		"https://p.example.com/script.manual.tagged-events.js",
		"https://p.example.com/js/script.local.manual.js",
	}
	for _, u := range good {
		if _, err := p.Describe(DescribeInput{ScriptURL: u, SiteID: "example.com"}); err != nil {
			t.Errorf("Describe(%q) refused a manual variant: %v", u, err)
		}
	}
	if _, err := p.Describe(DescribeInput{ScriptURL: "https://p.example.com/script.manual.js"}); err == nil {
		t.Error("Describe accepted an empty site id")
	}
}

// TestPlausibleDescribeTag: data-domain carries the site id; no
// umami attributes leak into the tag.
func TestPlausibleDescribeTag(t *testing.T) {
	res := describeOf(t, NamePlausible, DescribeInput{
		ScriptURL: "https://p.example.com/script.manual.js", SiteID: "example.com",
	})
	for _, want := range []string{
		`src="https://p.example.com/script.manual.js"`,
		`data-domain="example.com"`,
	} {
		if !strings.Contains(res.ScriptTag, want) {
			t.Errorf("plausible tag missing %q:\n%s", want, res.ScriptTag)
		}
	}
	if strings.Contains(res.ScriptTag, "data-auto-pageview") || strings.Contains(res.ScriptTag, "data-website-id") {
		t.Errorf("plausible tag carries umami attributes: %s", res.ScriptTag)
	}
}

// TestPlausibleForwardEvent: the server-side forward rides POST
// {origin}/api/event with {domain, name, url, props}; the synthetic
// app:// scheme wraps the route name (plausible wants absolute URLs).
func TestPlausibleForwardEvent(t *testing.T) {
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/event" {
			t.Errorf("forward path = %q, want /api/event", r.URL.Path)
		}
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &gotBody)
		w.WriteHeader(http.StatusAccepted)
	}))
	defer srv.Close()

	p, _ := Lookup(NamePlausible)
	err := p.ForwardEvent(context.Background(), srv.Client(), ForwardEventInput{
		ScriptURL: srv.URL + "/script.manual.js", SiteID: "example.com",
		Event: Event{Name: "tui_view", URL: "tui/results", Props: map[string]string{"view": "results"}},
	})
	if err != nil {
		t.Fatalf("forward: %v", err)
	}
	if gotBody["domain"] != "example.com" || gotBody["name"] != "tui_view" ||
		gotBody["url"] != "app://tui/results" ||
		!reflect.DeepEqual(gotBody["props"], map[string]any{"view": "results"}) {
		t.Errorf("forward body = %v", gotBody)
	}
}

// TestScriptOrigins: CSP origin derivation for the two directives the
// injection extends.
func TestScriptOrigins(t *testing.T) {
	cases := map[string][]string{
		"https://umami.example.com/script.js": {"https://umami.example.com"},
		"http://127.0.0.1:3000/script.js":     {"http://127.0.0.1:3000"},
		"https://[::1]:9000/script.manual.js": {"https://[::1]:9000"},
		"not a url":                           nil,
		// the CSP-injection family (fix-round finding 3): ; , ' and
		// whitespace must never become a CSP-splicing origin
		"https://a.com;script-src/x.js": nil,
		"https://a.com,connect-src/x":   nil,
		"https://a.com'/x":              nil,
		"https://a .com/x":              nil,
	}
	for in, want := range cases {
		if got := scriptOrigins(in); !reflect.DeepEqual(got, want) {
			t.Errorf("scriptOrigins(%q) = %v, want %v", in, got, want)
		}
	}
}
