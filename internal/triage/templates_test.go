package triage

import (
	"net/url"
	"strings"
	"testing"
)

// Every substituted value inside a URL is percent-encoded: a value is
// data, never URL structure. branch=x&y#z?w must stay ONE query-parameter
// value — no injected second parameter, no fragment.
func TestRenderURLEncodesAllPlaceholders(t *testing.T) {
	var ns RenderNS
	ns.Test.FullName = "ShopTests.guest can check out"
	ns.Test.Name = "guest can check out"
	ns.Test.Message = "expected 'OK' got 'CARD_DECLINED'"
	ns.Test.Status = "failed"
	ns.Props = map[string]string{"branch": "x&y#z?w", "build": "a b+c"}
	tpl := LinkTemplate{
		Name:  "t",
		Title: "{test.name}",
		URL:   "https://tracker.example/new?b={props.branch}&k={props.build}&n={test.name}&t={title}",
	}
	title, _, urlOut, aerr := tpl.Render(ns)
	if aerr != nil {
		t.Fatal(aerr)
	}
	if strings.Contains(urlOut, "x&y") || strings.Contains(urlOut, "x#z") {
		t.Fatalf("raw &/# leaked into url: %q", urlOut)
	}
	u, err := url.Parse(urlOut)
	if err != nil {
		t.Fatalf("rendered url unparsable: %v", err)
	}
	q := u.Query()
	if got := q.Get("b"); got != "x&y#z?w" {
		t.Fatalf("props.branch must survive as one decoded value, got %q", got)
	}
	if got := q.Get("k"); got != "a b+c" {
		t.Fatalf("props.build round-trip: got %q", got)
	}
	if got := q.Get("n"); got != title {
		t.Fatalf("namespace placeholder in url must decode to the raw value, got %q", got)
	}
	if len(q["t"]) != 1 || q.Get("t") != title {
		t.Fatalf("title must be one intact query value: %v", q)
	}
	if u.Fragment != "" {
		t.Fatalf("value must not mint a fragment: %q", urlOut)
	}
}

// The |first_line filter applies BEFORE encoding; title and body render
// raw outside the URL.
func TestRenderFirstLineFilterThenEncode(t *testing.T) {
	var ns RenderNS
	ns.Test.Message = "line one\nline two"
	tpl := LinkTemplate{
		Name: "t",
		Body: "{test.message|first_line}",
		URL:  "https://t.example/new?m={test.message|first_line}",
	}
	_, body, urlOut, _ := tpl.Render(ns)
	if body != "line one" {
		t.Fatalf("body must be raw first line, got %q", body)
	}
	if !strings.Contains(urlOut, "m=line+one") && !strings.Contains(urlOut, "m=line%20one") {
		t.Fatalf("filtered value must be encoded into url: %q", urlOut)
	}
}

// Unknown placeholders stay literal (visible, debuggable) — even in URLs.
func TestRenderUnknownPlaceholderStaysLiteral(t *testing.T) {
	tpl := LinkTemplate{URL: "https://t.example/new?x={nope}"}
	_, _, urlOut, _ := tpl.Render(RenderNS{})
	if !strings.Contains(urlOut, "{nope}") {
		t.Fatalf("unknown placeholder must stay literal: %q", urlOut)
	}
}
