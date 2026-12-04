// Package tracker implements the issue-tracker integrations (openspec
// add-tracker-integrations): layered tracker definitions (trackers.yaml
// locked file layer + API-managed DB rows, mirrors links.yaml), per-defect
// issue creation through the shared template engine (internal/template —
// {defect.*}/{testrun.*}/{var.*}), a two-way sync (defect transitions →
// create/comment/close; verified tracker webhooks → defect notes/state),
// the defect↔issue link-back mapping, and an async job queue whose
// failures are visible status, never failed triage.
//
// Adapters: GitHub Issues and Jira REST (server-side, stdlib net/http —
// no new dependencies). Secrets (API token, webhook secret) are
// deployment-held only: trackers.yaml or TESTORAMA_TRACKER_<NAME>_TOKEN /
// _WEBHOOK_SECRET. The API never accepts or returns them.
package tracker

import (
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strings"

	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/template"
	"github.com/burgdev/testorama/internal/triage"
)

// Adapter types.
const (
	TypeGitHub = "github"
	TypeJira   = "jira"
)

// Template namespaces an issue/comment template may reference (the shared
// engine's vocabulary for this surface; URL-encoding is off — bodies are
// text, `|raw` is implicit through RenderOpts).
var Namespaces = []string{"defect", "testrun", "var"}

// Default per-def knobs.
const (
	DefaultTimeoutMS  = 10000
	MaxTimeoutMS      = 120000
	DefaultRatePerMin = 60
	MaxRatePerMin     = 6000 // 100 calls/s ceiling; production trackers default to 60
	DefaultCreateOn   = triage.StateKnown
	DefaultGitHubBase = "https://api.github.com"
	DefaultIssueTitle = "[{defect.category}] {defect.title}"
	DefaultIssueBody  = "Testorama defect {defect.id}: {defect.title}\n\nCategory: {defect.category} (state {defect.state} when filed)\nFingerprint: {defect.fingerprint|default:-}\nLatest failing test run: {testrun.title|default:-} ({testrun.id|default:-})\n{testrun.url}"
	DefaultCommentTpl = "Defect {defect.id} → {defect.state} (was {defect.from_state|default:created})"
	defaultCloseMap   = `{"fixed":"closed","verified":"closed","invalid":"closed"}`
	defaultStateMap   = `{"closed":"fixed","reopened":"known"}`
	envTokenSuffix    = "_TOKEN"
	envWebhookSuffix  = "_WEBHOOK_SECRET"
	envHostSuffix     = "_HOST" // B4-23: TESTORAMA_TRACKER_<NAME>_HOST — the operator's token-host declaration
	envTrackerPrefix  = "TESTORAMA_TRACKER_"
	// secretGuidanceText is the refusal guidance for API bodies carrying
	// secret-shaped fields (token / api_token / secret / password /
	// webhook_secret — parseDef refuses them when withSecrets is false).
	secretGuidanceText = "secrets are deployment-held: put them in trackers.yaml or TESTORAMA_TRACKER_<NAME>_TOKEN / _WEBHOOK_SECRET" //nolint:gosec // G101: a label, not a credential: the refusal guidance naming the environment variables' NAMES (the suffixes _TOKEN and _WEBHOOK_SECRET against gosec's credential pattern), never a value (fix-lint-gosec, R-LG-9)
)

// Def is one tracker definition. Token/WebhookSecret are resolved from the
// file layer / env only and are never serialized (View is the wire shape).
type Def struct {
	Name       string            `json:"name"`
	Type       string            `json:"type"`
	Enabled    bool              `json:"enabled"`
	BaseURL    string            `json:"base_url,omitempty"`
	Repo       string            `json:"repo,omitempty"`     // github owner/repo
	Project    string            `json:"project,omitempty"`  // jira project key
	Projects   []string          `json:"projects,omitempty"` // allowlist; empty = all
	IssueTitle string            `json:"issue_title,omitempty"`
	IssueBody  string            `json:"issue_body,omitempty"`
	CommentTpl string            `json:"comment_template,omitempty"`
	Labels     []string          `json:"labels,omitempty"`
	CreateOn   string            `json:"create_on,omitempty"`
	CloseMap   map[string]string `json:"close_map,omitempty"` // defect state → issue state
	StateMap   map[string]string `json:"state_map,omitempty"` // issue state → defect state
	TimeoutMS  int               `json:"timeout_ms,omitempty"`
	RatePerMin int               `json:"rate_per_min,omitempty"`

	// Secrets — file/env layer only (never DB, never API).
	Token         string `json:"-"`
	WebhookSecret string `json:"-"`

	// Org stamps the OWNING org of an API-layer row ("" on file-layer
	// defs — the deployment-wide layer serves every org by design). Never
	// serialized; it exists so effect-bearing lanes can bound cross-org
	// action (the webhook marker-adoption gate, add-audit-followups).
	Org string `json:"-"`

	// Layering: file (trackers.yaml) entries are locked; API rows editable.
	Locked bool   `json:"locked"`
	Origin string `json:"origin"` // "file" | "api"
}

// View is the API wire shape of a definition: secrets collapse to
// has-value flags, everything else is public.
type View struct {
	Name             string            `json:"name"`
	Type             string            `json:"type"`
	Enabled          bool              `json:"enabled"`
	BaseURL          string            `json:"base_url,omitempty"`
	Repo             string            `json:"repo,omitempty"`
	Project          string            `json:"project,omitempty"`
	Projects         []string          `json:"projects"`
	IssueTitle       string            `json:"issue_title"`
	IssueBody        string            `json:"issue_body"`
	CommentTpl       string            `json:"comment_template"`
	Labels           []string          `json:"labels"`
	CreateOn         string            `json:"create_on"`
	CloseMap         map[string]string `json:"close_map"`
	StateMap         map[string]string `json:"state_map"`
	TimeoutMS        int               `json:"timeout_ms"`
	RatePerMin       int               `json:"rate_per_min"`
	HasToken         bool              `json:"has_token"`
	HasWebhookSecret bool              `json:"has_webhook_secret"`
	Locked           bool              `json:"locked"`
	Origin           string            `json:"origin"`
}

// BadBaseURLError names the tracker definition whose base_url failed the
// http(s) scheme gate (catch-up review #4 F2): validate() refuses every
// non-http(s) scheme and schemeless/hostless form at BOTH layers — file
// defs and API bodies — the same family the link-template scheme gate
// enforces for rendered URLs. The typed shape lets callers and tests
// match on the refusal specifically, not on message text.
type BadBaseURLError struct {
	Tracker string
	BaseURL string
}

func (e *BadBaseURLError) Error() string {
	return fmt.Sprintf("tracker %q: base_url must be an absolute http(s) URL like \"https://jira.example.com\" with no query, fragment or userinfo, got %q",
		e.Tracker, e.BaseURL)
}

// validateBaseURL is the scheme + shape gate: absolute http(s) with a
// host. javascript:/data:/file:/ftp: and protocol-relative //host forms
// refuse (fail closed on parse errors too), and — fix-b4-musts B4-02
// — so do query strings, fragments and userinfo: a query SWALLOWS
// every appended request path (the def author owned the full GET
// URL), a fragment is the same trick, and userinfo rides credentials
// to a host the def author chose. Both layers parse through here.
func validateBaseURL(name, raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "http" && u.Scheme != "https" || u.Host == "" {
		return &BadBaseURLError{Tracker: name, BaseURL: raw}
	}
	if u.RawQuery != "" || u.Fragment != "" || u.ForceQuery || u.User != nil {
		return &BadBaseURLError{Tracker: name, BaseURL: raw}
	}
	return nil
}

var nameRe = regexp.MustCompile(`^[a-z][a-z0-9-]{0,63}$`)

// BaseHost answers the base URL's host (scheme-normalized port kept),
// "" when unset or unparseable — the identity a host-change guard
// compares (fix-b4-musts B4-02: a def's HOST is where its retained
// bearer token would travel).
func BaseHost(raw string) string {
	if raw == "" {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return ""
	}
	return strings.ToLower(u.Host)
}

// effectiveHost answers the def's EFFECTIVE base host — the URL's
// host, or the type's public default when the def carries none (a
// github def without base_url lives at api.github.com once
// ApplyDefaults runs). This is the destination a resolved token would
// travel to, computable BEFORE ApplyDefaults (ResolveSecrets runs
// first in Effective).
func (d *Def) effectiveHost() string {
	if d.BaseURL == "" {
		return publicDefaultHost(d.Type)
	}
	return BaseHost(d.BaseURL)
}

// publicDefaultHost is the type's public default host — what an
// UNDECLARED token binds, and nothing else (fix-b4-23 B4-23): github's
// api.github.com; jira has NO public default (an undeclared jira token
// binds nothing until the operator declares its host — the breakage
// is visible and the declaration is one env var away).
func publicDefaultHost(typ string) string {
	if typ == TypeGitHub {
		return BaseHost(DefaultGitHubBase)
	}
	return ""
}

// ApplyDefaults fills empty optional fields with the surface defaults
// (defaults live in code so file and API layers agree).
func (d *Def) ApplyDefaults() {
	if d.BaseURL == "" {
		if d.Type == TypeJira {
			d.BaseURL = "" // jira has no universal default; required at validate
		} else {
			d.BaseURL = DefaultGitHubBase
		}
	}
	if d.IssueTitle == "" {
		d.IssueTitle = DefaultIssueTitle
	}
	if d.IssueBody == "" {
		d.IssueBody = DefaultIssueBody
	}
	if d.CommentTpl == "" {
		d.CommentTpl = DefaultCommentTpl
	}
	if d.CreateOn == "" {
		d.CreateOn = DefaultCreateOn
	}
	if d.CloseMap == nil {
		_ = json.Unmarshal([]byte(defaultCloseMap), &d.CloseMap)
	}
	if d.StateMap == nil {
		_ = json.Unmarshal([]byte(defaultStateMap), &d.StateMap)
	}
	if d.TimeoutMS <= 0 {
		d.TimeoutMS = DefaultTimeoutMS
	}
	if d.RatePerMin <= 0 {
		d.RatePerMin = DefaultRatePerMin
	}
}

// View renders the wire shape (never the secrets).
func (d *Def) View() View {
	d.ApplyDefaults()
	v := View{
		Name: d.Name, Type: d.Type, Enabled: d.Enabled,
		BaseURL: d.BaseURL, Repo: d.Repo, Project: d.Project,
		Projects: d.Projects, IssueTitle: d.IssueTitle, IssueBody: d.IssueBody,
		CommentTpl: d.CommentTpl, Labels: d.Labels, CreateOn: d.CreateOn,
		CloseMap: d.CloseMap, StateMap: d.StateMap,
		TimeoutMS: d.TimeoutMS, RatePerMin: d.RatePerMin,
		HasToken: d.Token != "", HasWebhookSecret: d.WebhookSecret != "",
		Locked: d.Locked, Origin: d.Origin,
	}
	if v.Projects == nil {
		v.Projects = []string{}
	}
	if v.Labels == nil {
		v.Labels = []string{}
	}
	return v
}

// validate is the save-time check shared by both layers: name shape, type
// + type-specific fields, template validity against the namespaces, state
// vocabulary, knob bounds.
func (d *Def) validate() error {
	if !nameRe.MatchString(d.Name) {
		return fmt.Errorf("tracker name %q must be [a-z][a-z0-9-]{0,63}", d.Name)
	}
	switch d.Type {
	case TypeGitHub:
		if d.Repo == "" || !strings.Contains(d.Repo, "/") {
			return fmt.Errorf("github tracker %q needs repo: \"owner/repo\"", d.Name)
		}
	case TypeJira:
		if d.Project == "" {
			return fmt.Errorf("jira tracker %q needs project (the key issues file under, e.g. QA)", d.Name)
		}
		if d.BaseURL == "" {
			return fmt.Errorf("jira tracker %q needs base_url (e.g. https://jira.example.com)", d.Name)
		}
	default:
		return fmt.Errorf("tracker %q: type must be github or jira, got %q", d.Name, d.Type)
	}
	d.ApplyDefaults()
	// Scheme gate (catch-up review #4 F2): base_url reaches a live
	// http.Client — a javascript:/data:/file: or schemeless form must
	// never get that far, whichever layer wrote it (file or API body;
	// both parse through here). Runs after ApplyDefaults so the GitHub
	// default (https://api.github.com) is checked too — and github defs
	// with an explicit base_url get the identical gate as jira ones.
	if err := validateBaseURL(d.Name, d.BaseURL); err != nil {
		return err
	}
	for _, tpl := range []struct{ what, text string }{
		{"issue_title", d.IssueTitle}, {"issue_body", d.IssueBody}, {"comment_template", d.CommentTpl},
	} {
		if err := template.Validate(tpl.text, Namespaces...); err != nil {
			return fmt.Errorf("tracker %q: %s: %w", d.Name, tpl.what, err)
		}
	}
	if !validDefectState(d.CreateOn) {
		return fmt.Errorf("tracker %q: create_on must be a defect state (new|known|fixed|verified|invalid), got %q", d.Name, d.CreateOn)
	}
	for from, to := range d.CloseMap {
		if !validDefectState(from) {
			return fmt.Errorf("tracker %q: close_map key %q must be a defect state", d.Name, from)
		}
		if to == "" {
			return fmt.Errorf("tracker %q: close_map[%q] needs a target issue state", d.Name, from)
		}
	}
	for from, to := range d.StateMap {
		if from == "" {
			return fmt.Errorf("tracker %q: state_map needs non-empty issue states as keys", d.Name)
		}
		if !validDefectState(to) {
			return fmt.Errorf("tracker %q: state_map[%q] must map to a defect state, got %q", d.Name, from, to)
		}
	}
	if d.TimeoutMS > MaxTimeoutMS {
		return fmt.Errorf("tracker %q: timeout_ms caps at %d, got %d", d.Name, MaxTimeoutMS, d.TimeoutMS)
	}
	if d.RatePerMin > MaxRatePerMin {
		return fmt.Errorf("tracker %q: rate_per_min caps at %d, got %d", d.Name, MaxRatePerMin, d.RatePerMin)
	}
	return nil
}

func validDefectState(s string) bool {
	switch s {
	case triage.StateNew, triage.StateKnown, triage.StateFixed, triage.StateVerified, triage.StateInvalid:
		return true
	}
	return false
}

// AppliesTo reports whether the definition serves one project (empty
// allowlist = every project).
func (d *Def) AppliesTo(project string) bool {
	if len(d.Projects) == 0 {
		return true
	}
	for _, p := range d.Projects {
		if p == project {
			return true
		}
	}
	return false
}

// --- parsing --------------------------------------------------------------------

// stringer coerces a YAML/JSON scalar to string (yaml.v3 decodes ints as
// int, bools as bool — the file layer's shape is human-written).
func stringer(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	if v == nil {
		return ""
	}
	return fmt.Sprintf("%v", v)
}

// parseDef reads one definition from an opaque map (trackers.yaml entry or
// API body). withSecrets gates the secret keys: the file layer accepts
// them (that is where they live); the API layer refuses them with 400.
func parseDef(m map[string]any, withSecrets bool) (Def, error) {
	d := Def{Enabled: true}
	for k, v := range m {
		switch k {
		case "name":
			d.Name = strings.ToLower(strings.TrimSpace(stringer(v)))
		case "type":
			d.Type = strings.ToLower(strings.TrimSpace(stringer(v)))
		case "enabled":
			if b, ok := v.(bool); ok {
				d.Enabled = b
			} else {
				return d, fmt.Errorf("enabled must be a boolean, got %v", v)
			}
		case "base_url", "url":
			d.BaseURL = strings.TrimRight(strings.TrimSpace(stringer(v)), "/")
		case "repo":
			d.Repo = strings.TrimSpace(stringer(v))
		case "project":
			d.Project = strings.TrimSpace(stringer(v))
		case "projects":
			list, err := strSlice(v)
			if err != nil {
				return d, fmt.Errorf("projects: %w", err)
			}
			d.Projects = list
		case "issue_title", "title_template":
			d.IssueTitle = stringer(v)
		case "issue_body", "body_template":
			d.IssueBody = stringer(v)
		case "comment_template", "comment_tpl":
			d.CommentTpl = stringer(v)
		case "labels":
			list, err := strSlice(v)
			if err != nil {
				return d, fmt.Errorf("labels: %w", err)
			}
			d.Labels = list
		case "create_on":
			d.CreateOn = strings.TrimSpace(stringer(v))
		case "close_map":
			mm, err := strMap(v)
			if err != nil {
				return d, fmt.Errorf("close_map: %w", err)
			}
			d.CloseMap = mm
		case "state_map":
			mm, err := strMap(v)
			if err != nil {
				return d, fmt.Errorf("state_map: %w", err)
			}
			d.StateMap = mm
		case "timeout_ms":
			n, ok := toInt(v)
			if !ok {
				return d, fmt.Errorf("timeout_ms must be an integer, got %v", v)
			}
			d.TimeoutMS = n
		case "rate_per_min":
			n, ok := toInt(v)
			if !ok {
				return d, fmt.Errorf("rate_per_min must be an integer, got %v", v)
			}
			d.RatePerMin = n
		case "token", "api_token", "secret", "password":
			if !withSecrets {
				return d, &ingest.APIError{Status: 400, Code: "tracker-secret-field",
					Message:  fmt.Sprintf("field %q is a secret and never accepted via the API", k),
					Guidance: secretGuidanceText}
			}
			d.Token = strings.TrimSpace(stringer(v))
		case "webhook_secret":
			if !withSecrets {
				return d, &ingest.APIError{Status: 400, Code: "tracker-secret-field",
					Message:  fmt.Sprintf("field %q is a secret and never accepted via the API", k),
					Guidance: secretGuidanceText}
			}
			d.WebhookSecret = strings.TrimSpace(stringer(v))
		default:
			return d, fmt.Errorf("unknown key %q (name, type, enabled, base_url, repo, project, projects, issue_title, issue_body, comment_template, labels, create_on, close_map, state_map, timeout_ms, rate_per_min)", k)
		}
	}
	if err := d.validate(); err != nil {
		return d, err
	}
	return d, nil
}

// toInt coerces YAML ints (int) and JSON numbers (float64) alike.
func toInt(v any) (int, bool) {
	switch n := v.(type) {
	case int:
		return n, true
	case float64:
		if n == float64(int(n)) {
			return int(n), true
		}
	}
	return 0, false
}

func strSlice(v any) ([]string, error) {
	switch t := v.(type) {
	case []string:
		return t, nil
	case []any:
		out := make([]string, 0, len(t))
		for _, e := range t {
			out = append(out, stringer(e))
		}
		return out, nil
	case string:
		if t == "" {
			return nil, nil
		}
		return strings.Split(t, ","), nil
	}
	return nil, fmt.Errorf("want a list, got %v", v)
}

func strMap(v any) (map[string]string, error) {
	switch t := v.(type) {
	case map[string]string:
		return t, nil
	case map[string]any:
		out := map[string]string{}
		for k, e := range t {
			out[k] = stringer(e)
		}
		return out, nil
	case string:
		out := map[string]string{}
		if t == "" {
			return out, nil
		}
		if err := json.Unmarshal([]byte(t), &out); err != nil {
			return nil, fmt.Errorf("want a JSON object, got %q", t)
		}
		return out, nil
	}
	return nil, fmt.Errorf("want a map, got %v", v)
}

// ParseFileDefs converts trackers.yaml entries (opaque maps from the
// config dir) into locked definitions. Secret fields are accepted here —
// the file is deployment-held. An entry failing validation fails the whole
// file (loud, like the run-link parser).
func ParseFileDefs(raw []map[string]any) ([]Def, error) {
	var out []Def
	names := map[string]bool{}
	for i, m := range raw {
		d, err := parseDef(m, true)
		if err != nil {
			// %w: the typed refusal (e.g. *BadBaseURLError) stays
			// matchable through the file-layer context.
			return nil, fmt.Errorf("trackers.yaml: entry %d: %w", i, err)
		}
		if names[d.Name] {
			return nil, fmt.Errorf("trackers.yaml: duplicate tracker name %q", d.Name)
		}
		names[d.Name] = true
		d.Locked, d.Origin = true, "file"
		out = append(out, d)
	}
	return out, nil
}

// ParseBodyDef parses one API-submitted definition (secrets refused).
func ParseBodyDef(m map[string]any) (Def, error) {
	return parseDef(m, false)
}

// SortDefs orders a definition set by name (stable listing).
func SortDefs(defs []Def) {
	sort.Slice(defs, func(i, j int) bool { return defs[i].Name < defs[j].Name })
}
