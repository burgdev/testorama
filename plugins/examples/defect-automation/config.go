package main

// config.go — the plugin's settings: the named credential's flat string
// values (config.deliver) parsed into typed rules with per-project
// overrides. Strict by the repo's config discipline (spec 09): unknown
// keys and malformed values are LOUD errors, never silently-ignored
// typos — a typo'd `auto_resolve_after_run` would otherwise read as
// "rule off" and the automation would silently never fire.

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// Credential keys (all values arrive as strings — the named-credential
// grammar is flat).
const (
	keyAPIURL                = "api_url"
	keyAPIKey                = "api_key"
	keyAutoResolveAfterRuns  = "auto_resolve_after_runs"
	keyFlakyCountsAsPass     = "flaky_counts_as_pass"
	keyResolveOnIssueClosed  = "resolve_on_issue_closed"
	keyIssueClosedStates     = "issue_closed_states"
	keyEnabled               = "enabled"
	keyStatePath             = "state_path"
	projectOverridePrefix    = "project."
	maxAutoResolveAfterRuns  = 100
	defaultIssueClosedStates = "closed,done,resolved"
)

// settings is the resolved credential. err carries a validation failure
// (the plugin then answers health.check degraded and refuses events
// with the reason).
type settings struct {
	err error

	APIURL string
	APIKey string

	Enabled              bool
	AutoResolveAfterRuns int // 0 = rule off
	FlakyCountsAsPass    bool
	ResolveOnIssueClosed bool
	IssueClosedStates    []string
	StatePath            string
	Projects             map[string]*projectOverrides
}

// projectOverrides is the per-project layer: nil fields inherit the
// global value.
type projectOverrides struct {
	Enabled              *bool
	AutoResolveAfterRuns *int
	FlakyCountsAsPass    *bool
	ResolveOnIssueClosed *bool
}

// effective is the per-project resolution of the rules.
type effective struct {
	Enabled              bool
	AutoResolveAfterRuns int
	FlakyCountsAsPass    bool
	ResolveOnIssueClosed bool
}

// resolve computes the effective rules for one project (global defaults
// + the project's overrides).
func (s *settings) resolve(project string) effective {
	e := effective{
		Enabled:              s.Enabled,
		AutoResolveAfterRuns: s.AutoResolveAfterRuns,
		FlakyCountsAsPass:    s.FlakyCountsAsPass,
		ResolveOnIssueClosed: s.ResolveOnIssueClosed,
	}
	if o := s.Projects[project]; o != nil {
		if o.Enabled != nil {
			e.Enabled = *o.Enabled
		}
		if o.AutoResolveAfterRuns != nil {
			e.AutoResolveAfterRuns = *o.AutoResolveAfterRuns
		}
		if o.FlakyCountsAsPass != nil {
			e.FlakyCountsAsPass = *o.FlakyCountsAsPass
		}
		if o.ResolveOnIssueClosed != nil {
			e.ResolveOnIssueClosed = *o.ResolveOnIssueClosed
		}
	}
	return e
}

// anyRuleOn reports whether at least one rule can ever fire (global
// shape — health-check honesty; per-project kill switches are checked
// per event).
func (s *settings) anyRuleOn() bool {
	return s.err == nil && s.Enabled && (s.AutoResolveAfterRuns > 0 || s.ResolveOnIssueClosed)
}

// parseSettings validates the credential values. Every key must be
// known; every value well-formed; api_url and api_key are required for
// the plugin to act at all.
func parseSettings(credName string, vals map[string]string) (*settings, error) {
	s := &settings{
		Enabled:  true,
		Projects: map[string]*projectOverrides{},
	}
	knownGlobal := map[string]bool{
		keyAPIURL: true, keyAPIKey: true, keyAutoResolveAfterRuns: true,
		keyFlakyCountsAsPass: true, keyResolveOnIssueClosed: true,
		keyIssueClosedStates: true, keyEnabled: true, keyStatePath: true,
	}
	for k, v := range vals {
		if pid, sub, ok := strings.Cut(k, "."); !ok || pid != "project" {
			if !knownGlobal[k] {
				return nil, fmt.Errorf("credential %q: unknown key %q", credName, k)
			}
			if err := s.setGlobal(credName, k, v); err != nil {
				return nil, err
			}
			continue
		} else {
			// project.<pid>.<key>
			rest := strings.SplitN(sub, ".", 2)
			if len(rest) != 2 || rest[0] == "" || rest[1] == "" {
				return nil, fmt.Errorf("credential %q: key %q must be project.<projectId>.<setting>", credName, k)
			}
			if err := s.setProject(credName, rest[0], rest[1], v); err != nil {
				return nil, err
			}
		}
	}
	if s.APIURL == "" {
		return nil, fmt.Errorf("credential %q: api_url is required (the Testorama API this plugin acts on)", credName)
	}
	if !strings.HasPrefix(s.APIURL, "http://") && !strings.HasPrefix(s.APIURL, "https://") {
		return nil, fmt.Errorf("credential %q: api_url %q must be an http(s) URL", credName, s.APIURL)
	}
	s.APIURL = strings.TrimRight(s.APIURL, "/")
	if s.APIKey == "" {
		return nil, fmt.Errorf("credential %q: api_key is required (a dedicated key with defects:read, defects:write, tracker:read, results:read, testruns:read)", credName)
	}
	if len(s.IssueClosedStates) == 0 {
		s.IssueClosedStates = parseCSV(defaultIssueClosedStates)
	}
	return s, nil
}

// setGlobal applies one global setting key.
func (s *settings) setGlobal(credName, k, v string) error {
	where := fmt.Sprintf("credential %q: %s", credName, k)
	switch k {
	case keyAPIURL:
		s.APIURL = strings.TrimSpace(v)
	case keyAPIKey:
		s.APIKey = strings.TrimSpace(v)
	case keyStatePath:
		s.StatePath = strings.TrimSpace(v)
	case keyEnabled:
		b, err := parseBool(v)
		if err != nil {
			return fmt.Errorf("%s: %v", where, err)
		}
		s.Enabled = b
	case keyAutoResolveAfterRuns:
		n, err := parseInt(v, 0, maxAutoResolveAfterRuns)
		if err != nil {
			return fmt.Errorf("%s: %v (0 = rule off, cap %d)", where, err, maxAutoResolveAfterRuns)
		}
		s.AutoResolveAfterRuns = n
	case keyFlakyCountsAsPass, keyResolveOnIssueClosed:
		b, err := parseBool(v)
		if err != nil {
			return fmt.Errorf("%s: %v", where, err)
		}
		if k == keyFlakyCountsAsPass {
			s.FlakyCountsAsPass = b
		} else {
			s.ResolveOnIssueClosed = b
		}
	case keyIssueClosedStates:
		list := parseCSV(v)
		if len(list) == 0 {
			return fmt.Errorf("%s: needs at least one state (comma-separated, e.g. %q)", where, defaultIssueClosedStates)
		}
		s.IssueClosedStates = list
	}
	return nil
}

// setProject applies one project.<pid>.<key> override.
func (s *settings) setProject(credName, pid, k, v string) error {
	where := fmt.Sprintf("credential %q: project.%s.%s", credName, pid, k)
	o := s.Projects[pid]
	if o == nil {
		o = &projectOverrides{}
		s.Projects[pid] = o
	}
	switch k {
	case keyEnabled:
		b, err := parseBool(v)
		if err != nil {
			return fmt.Errorf("%s: %v", where, err)
		}
		o.Enabled = &b
	case keyAutoResolveAfterRuns:
		n, err := parseInt(v, 0, maxAutoResolveAfterRuns)
		if err != nil {
			return fmt.Errorf("%s: %v (0 = rule off, cap %d)", where, err, maxAutoResolveAfterRuns)
		}
		o.AutoResolveAfterRuns = &n
	case keyFlakyCountsAsPass:
		b, err := parseBool(v)
		if err != nil {
			return fmt.Errorf("%s: %v", where, err)
		}
		o.FlakyCountsAsPass = &b
	case keyResolveOnIssueClosed:
		b, err := parseBool(v)
		if err != nil {
			return fmt.Errorf("%s: %v", where, err)
		}
		o.ResolveOnIssueClosed = &b
	default:
		return fmt.Errorf("credential %q: unknown project setting %q (known: %s, %s, %s, %s)",
			credName, k, keyEnabled, keyAutoResolveAfterRuns, keyFlakyCountsAsPass, keyResolveOnIssueClosed)
	}
	return nil
}

// sortedProjectIDs renders the override projects (error detail).
func (s *settings) sortedProjectIDs() []string {
	out := make([]string, 0, len(s.Projects))
	for pid := range s.Projects {
		out = append(out, pid)
	}
	sort.Strings(out)
	return out
}

// --- small parsers -------------------------------------------------------------

func parseBool(v string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "true", "1", "yes", "on":
		return true, nil
	case "false", "0", "no", "off":
		return false, nil
	}
	return false, fmt.Errorf("want a boolean (true/false), got %q", v)
}

func parseInt(v string, min, max int) (int, error) {
	n, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil {
		return 0, fmt.Errorf("want an integer, got %q", v)
	}
	if n < min || n > max {
		return 0, fmt.Errorf("out of range [%d, %d]", min, max)
	}
	return n, nil
}

// parseCSV parses the issue_closed_states set. Entries are stored in
// the SAME normalized form the engine looks issues up by
// (normalizeIssueState: lowercase, trim, spaces→underscores) so a
// configured multi-word state ("In Progress") matches the tracker's
// "In Progress" — parseCSV alone lowercases and would leave a space
// where the lookup key has an underscore.
func parseCSV(v string) []string {
	var out []string
	for _, part := range strings.Split(v, ",") {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, normalizeIssueState(part))
		}
	}
	return out
}
