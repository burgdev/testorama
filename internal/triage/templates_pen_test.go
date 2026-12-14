// Pen-test round for prefill-link rendering (12-finding fixes): the
// exact hostile values from the fix review — a props value shaped like
// injected query structure, {title} in the URL, and |first_line ordering
// — asserted by round-trip decode, not substring sniffing.
package triage

import (
	"net/url"
	"strings"
	"testing"
)

// branch = "x&y=z#frag?q" must arrive as ONE query-parameter value:
// no injected second parameter, no minted fragment, no eaten later
// parameters. {title} encodes the RENDERED title (first_line already
// applied — the filter runs before encoding).
func TestRenderHostilePropsBranchCannotInjectURLStructure(t *testing.T) {
	var ns RenderNS
	ns.Test.Name = "pay & refund #2 (issue ?)"
	ns.Test.Status = "failed"
	ns.Test.Message = "declined & settled #7 ?9\nsecond line never renders"
	ns.Props = map[string]string{"branch": "x&y=z#frag?q"}
	tpl := LinkTemplate{
		Name:  "t",
		Title: "{test.message|first_line}", // multi-line: filter must apply pre-encode
		URL:   "https://tracker.example/new?b={props.branch}&n={test.name}&t={title}",
	}
	title, body, urlOut, aerr := tpl.Render(ns)
	if aerr != nil {
		t.Fatal(aerr)
	}
	if title != "declined & settled #7 ?9" {
		t.Fatalf("title must be the raw first line, got %q", title)
	}
	if strings.Contains(body, MarkerPrefix) {
		t.Fatalf("no defect in scope: marker must not appear, got %q", body)
	}
	u, err := url.Parse(urlOut)
	if err != nil {
		t.Fatalf("rendered url unparsable: %q (%v)", urlOut, err)
	}
	if u.Fragment != "" {
		t.Fatalf("value minted a fragment: %q", urlOut)
	}
	q := u.Query()
	if len(q) != 3 {
		t.Fatalf("parameter set changed by substituted values: %q → %v", urlOut, q)
	}
	if got := q.Get("b"); got != "x&y=z#frag?q" {
		t.Fatalf("props.branch must round-trip as one value, got %q", got)
	}
	if got := q.Get("n"); got != "pay & refund #2 (issue ?)" {
		t.Fatalf("namespace value must round-trip raw, got %q", got)
	}
	if got := q.Get("t"); got != "declined & settled #7 ?9" {
		t.Fatalf("{title} must carry the FILTERED title (first_line before encoding), got %q", got)
	}
	if strings.Contains(urlOut, "x&y=z") || strings.Contains(urlOut, "#frag") {
		t.Fatalf("raw hostile value leaked into the url: %q", urlOut)
	}
}

// {defect.title} with hostile content inside {title}: same rule — the
// value is data. Encoding must not depend on which namespace fed it.
func TestRenderHostileDefectTitleEncodedInURL(t *testing.T) {
	var ns RenderNS
	ns.Test.Name = "case"
	ns.Defect = &struct {
		ID          string
		Title       string
		Category    string
		State       string
		Fingerprint string
	}{ID: "d1", Title: "regression ?a=b & c#frag", Category: "product", State: "known"}
	tpl := LinkTemplate{Name: "t", Title: "{defect.title}", URL: "https://t.example/new?x=fixed&t={title}"}
	title, _, urlOut, _ := tpl.Render(ns)
	u, err := url.Parse(urlOut)
	if err != nil {
		t.Fatalf("unparsable: %q (%v)", urlOut, err)
	}
	q := u.Query()
	if len(q) != 2 || q.Get("x") != "fixed" {
		t.Fatalf("parameter structure changed: %q → %v", urlOut, q)
	}
	if got := q.Get("t"); got != title || got != "regression ?a=b & c#frag" {
		t.Fatalf("defect title must round-trip raw, got %q (title %q)", got, title)
	}
	if u.Fragment != "" {
		t.Fatalf("fragment minted: %q", urlOut)
	}
}
