package triage

import (
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strings"

	"github.com/burgdev/testorama/internal/ingest"
	"go.yaml.in/yaml/v3"
)

// Prefill-link templates (spec 12 "Prefill-link tier"): the zero-integration
// path - link templates with test/defect-scope placeholders open the
// tracker's new-issue URL with title/body prefilled; the human submits.
// The marker `<!-- testorama-defect:{id} -->` is mandatory whenever a
// defect is in scope (idempotent matching primitive, survives renames).
//
// The PoC's template engine was not ported with the config dir; this is
// the minimal substitution per the spec-12 settings example: namespaces
// {test.*} {defect.*} {testrun.*} {props.*}, the |first_line filter, and
// {title}/{body} refs inside url templates (query-encoded).

// MarkerPrefix is the mandatory marker's stable prefix.
const MarkerPrefix = "<!-- testorama-defect:"

// LinkTemplate is one links.yaml entry.
type LinkTemplate struct {
	Name  string `json:"name"`
	Title string `json:"title,omitempty"`
	Body  string `json:"body,omitempty"`
	URL   string `json:"url"`
	Scope string `json:"scope,omitempty"` // test | defect (informational grouping)
}

// LoadLinksFile reads a links.yaml directly (the no-manager path - the
// config manager surfaces the same file as DirConfig.Links).
func LoadLinksFile(path string) ([]LinkTemplate, error) {
	raw, err := os.ReadFile(path) //nolint:gosec // G304: the operator's configuration: the server hands ConfigDir/links.yaml (server.go), the no-manager path a links.yaml path of the operator's own (fix-lint-gosec, R-LG-4)
	if err != nil {
		return nil, fmt.Errorf("links: %w", err)
	}
	var list []map[string]any
	if err := yaml.Unmarshal(raw, &list); err != nil {
		return nil, fmt.Errorf("links: %s: %w", path, err)
	}
	return ParseTemplates(list)
}

// ParseTemplates converts opaque links.yaml entries ([]map[string]any from
// the config dir) into templates. Accepted keys: name, url (alias
// url_template), title, body, scope; unknown keys are loud (spec 09
// validation-on-load posture). Entries with scope "run" belong to the
// run-link-templates surface (add-link-templates) and are skipped - one
// links.yaml can carry both kinds (run links carry their own keys:
// label, icon, condition, …). A scope-LESS entry carrying any run-only
// key is skipped too: the run surface treats absent scope as run (the
// PoC default), so such an entry is a run link - without this skip its
// run-only keys would fail the whole prefill layer with unknown-key
// errors (parseRunLinks mirrors: case "", "run").
func ParseTemplates(raw []map[string]any) ([]LinkTemplate, error) {
	var out []LinkTemplate
	for i, m := range raw {
		if isRunEntry(m) {
			continue // run link templates (add-link-templates) - not prefills
		}
		t := LinkTemplate{}
		for k, v := range m {
			s, ok := v.(string)
			if !ok {
				s = fmt.Sprintf("%v", v)
			}
			switch k {
			case "name":
				t.Name = s
			case "url", "url_template":
				t.URL = s
			case "title", "title_template":
				t.Title = s
			case "body", "body_template":
				t.Body = s
			case "scope":
				t.Scope = s
			default:
				return nil, badReq("links.yaml entry %d: unknown key %q (name, url, title, body, scope)", i, k)
			}
		}
		if t.Name == "" || t.URL == "" {
			return nil, badReq("links.yaml entry %d: name and url are required", i)
		}
		if t.Scope != "" && t.Scope != "test" && t.Scope != "defect" {
			return nil, badReq("links.yaml entry %q: scope must be test or defect", t.Name)
		}
		out = append(out, t)
	}
	return out, nil
}

// runOnlyKeys are links.yaml keys only a run-link entry can carry (the
// run surface's vocabulary minus the shared name/url/url_template/scope).
// Every one of them is an unknown key to the prefill surface, so an
// entry skipped for carrying one could never have parsed as a prefill
// anyway - the skip can only add coexistence, never mask a real prefill.
var runOnlyKeys = []string{"label", "icon", "condition", "description", "sort_order", "enabled"}

// isRunEntry reports whether a links.yaml entry belongs to the run-link
// surface: explicit scope "run", or no scope at all while carrying any
// run-only key (the run surface's default-is-run rule).
func isRunEntry(m map[string]any) bool {
	sc, _ := m["scope"].(string)
	if sc == "run" {
		return true
	}
	if sc != "" {
		return false
	}
	for _, k := range runOnlyKeys {
		if _, ok := m[k]; ok {
			return true
		}
	}
	return false
}

// RenderNS carries the substitution namespaces.
type RenderNS struct {
	Test struct {
		FullName  string
		Name      string
		Message   string
		Status    string
		StableKey string
	}
	Defect *struct {
		ID          string
		Title       string
		Category    string
		State       string
		Fingerprint string
	}
	TestRun *struct {
		ID          string
		URL         string
		ExternalRef string
		Title       string
	}
	Props map[string]string
}

var placeholderRe = regexp.MustCompile(`\{([a-zA-Z0-9_.]+)(\|first_line)?\}`)

// Render substitutes one template. Inside the URL, EVERY substituted
// value - {title}, {body}, and all namespace placeholders - is
// percent-encoded: a substituted value is data and must never inject
// URL structure (branch=x&y stays one query-parameter value, never a
// second parameter; # cannot mint a fragment). Title and body render
// raw (they are the values, not the URL).
func (t LinkTemplate) Render(ns RenderNS) (title, body, urlOut string, aerr *ingest.APIError) {
	title = substitute(t.Title, ns, false)
	body = substitute(t.Body, ns, false)
	// Marker law (run-5 MED + fix round, spec 12): the append guard
	// requires THIS defect's EXACT marker as the TRAILING token — presence
	// anywhere is not enough. Untrusted rendered text (defect titles carry
	// failure messages) can contain the genuine marker for THIS defect
	// followed by a forged marker naming a DIFFERENT id; suppressing the
	// append then would leave the FORGED marker last, and DefectFromMarker
	// takes the LAST one (adoption hijack). Appending whenever the exact
	// marker is not the trailing token keeps the authoritative marker
	// last, always.
	if ns.Defect != nil {
		marker := MarkerPrefix + ns.Defect.ID + " -->"
		if !strings.HasSuffix(strings.TrimRight(body, " \n"), marker) {
			if body != "" {
				body += "\n"
			}
			body += marker
		}
	}
	urlOut = t.URL
	// {title}/{body} first: the encoded result cannot contain '{' (it is
	// %7B), so it can never re-enter placeholder substitution.
	urlOut = strings.ReplaceAll(urlOut, "{title}", url.QueryEscape(title))
	urlOut = strings.ReplaceAll(urlOut, "{body}", url.QueryEscape(body))
	urlOut = substitute(urlOut, ns, true)
	return title, body, urlOut, nil
}

// substitute replaces {namespace.key} placeholders (optional |first_line
// filter). Unknown placeholders stay literal (visible, debuggable). With
// encode=true every resolved value is percent-encoded (URL context).
func substitute(tpl string, ns RenderNS, encode bool) string {
	return placeholderRe.ReplaceAllStringFunc(tpl, func(m string) string {
		g := placeholderRe.FindStringSubmatch(m)
		key, filter := g[1], g[2] == "|first_line"
		val, ok := lookupNS(key, ns)
		if !ok {
			return m // unknown placeholder stays literal (visible, debuggable)
		}
		if filter {
			val = firstLineOf(val)
		}
		if encode {
			return url.QueryEscape(val)
		}
		return val
	})
}

func lookupNS(key string, ns RenderNS) (string, bool) {
	parts := strings.SplitN(key, ".", 2)
	if len(parts) != 2 {
		return "", false
	}
	switch parts[0] {
	case "test":
		switch parts[1] {
		case "full_name":
			return ns.Test.FullName, true
		case "name":
			return ns.Test.Name, true
		case "message":
			return ns.Test.Message, true
		case "status":
			return ns.Test.Status, true
		case "stable_key":
			return ns.Test.StableKey, true
		}
	case "defect":
		if ns.Defect == nil {
			return "", false
		}
		switch parts[1] {
		case "id":
			return ns.Defect.ID, true
		case "title":
			return ns.Defect.Title, true
		case "category":
			return ns.Defect.Category, true
		case "state":
			return ns.Defect.State, true
		case "fingerprint":
			return ns.Defect.Fingerprint, true
		}
	case "testrun":
		if ns.TestRun == nil {
			return "", false
		}
		switch parts[1] {
		case "id":
			return ns.TestRun.ID, true
		case "url":
			return ns.TestRun.URL, true
		case "external_ref":
			return ns.TestRun.ExternalRef, true
		case "title":
			return ns.TestRun.Title, true
		}
	case "props":
		if v, ok := ns.Props[parts[1]]; ok {
			return v, true
		}
	}
	return "", false
}

func firstLineOf(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return strings.TrimSpace(s[:i])
	}
	return strings.TrimSpace(s)
}
