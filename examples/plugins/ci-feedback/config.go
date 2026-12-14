package main

// config.go — the plugin's settings: the named credential's flat
// string values (config.deliver) parsed into typed configuration with
// per-project overrides. Strict by the repo's config discipline
// (spec 09): unknown keys and malformed values are LOUD errors, never
// silently-ignored typos — a typo'd `gitlab_token` would otherwise
// read as "GitLab poster off" and statuses would silently never post.

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// Credential keys (all values arrive as strings — the named-credential
// grammar is flat).
const (
	keyAPIURL               = "api_url"
	keyAPIKey               = "api_key"
	keyGitHubToken          = "github_token"
	keyGitHubAPIURL         = "github_api_url"
	keyGitHubCheckName      = "github_check_name"
	keyGitLabToken          = "gitlab_token"
	keyGitLabAPIURL         = "gitlab_api_url"
	keyGitLabStatusName     = "gitlab_status_name"
	keyUnstable             = "unstable"
	keyMaxTransportAttempts = "max_transport_attempts"
	keyEnabled              = "enabled"
	keyStatePath            = "state_path"

	// per-project override keys (project.<pid>.<key>).
	keyProjEnabled    = "enabled"
	keyProjGitHubRepo = "github_repo"
	keyProjGitLabProj = "gitlab_project"
	keyProjUnstable   = "unstable"

	projectOverridePrefix = "project."
)

// unstable conclusions (what an UNSTABLE verdict maps to; the
// proposal's "unstable configured" mapping policy).
const (
	unstableNeutral = "neutral" // GitHub neutral; GitLab success + disclosed description (default)
	unstableSuccess = "success" // never blocks
	unstableFailure = "failure" // unstable blocks the merge
)

// Bounds: per (run, target) transport attempts before the honest
// give-up (each router redelivery is one attempt — the plugin never
// sleeps inside one delivery, the host's per-call timeout is short).
const (
	defaultMaxTransportAttempts = 5
	minMaxTransportAttempts     = 1
	maxMaxTransportAttempts     = 50

	defaultGitHubAPIURL     = "https://api.github.com"
	defaultGitHubCheckName  = "testorama"
	defaultGitLabAPIURL     = "https://gitlab.com/api/v4"
	defaultGitLabStatusName = "testorama"
)

// settings is the resolved credential. err carries a validation
// failure (the plugin then answers health.check degraded and refuses
// events with the reason).
type settings struct {
	err error

	APIURL string
	APIKey string

	GitHubToken      string
	GitHubAPIURL     string
	GitHubCheckName  string
	GitLabToken      string
	GitLabAPIURL     string
	GitLabStatusName string

	Unstable             string // neutral|success|failure
	MaxTransportAttempts int
	Enabled              bool
	StatePath            string
	Projects             map[string]*projectOverrides
}

// projectOverrides is the per-project layer: nil fields inherit the
// global value.
type projectOverrides struct {
	Enabled    *bool
	GitHubRepo *string
	GitLabProj *string
	Unstable   *string
}

// effective is the per-project resolution of the posting policy.
type effective struct {
	Enabled    bool
	GitHubRepo string // "" = fall back to run properties
	GitLabProj string // "" = fall back to run properties
	Unstable   string
}

// resolve computes the effective policy for one project (global
// defaults + the project's overrides).
func (s *settings) resolve(project string) effective {
	e := effective{
		Enabled:    s.Enabled,
		GitHubRepo: "",
		GitLabProj: "",
		Unstable:   s.Unstable,
	}
	if o := s.Projects[project]; o != nil {
		if o.Enabled != nil {
			e.Enabled = *o.Enabled
		}
		if o.GitHubRepo != nil {
			e.GitHubRepo = *o.GitHubRepo
		}
		if o.GitLabProj != nil {
			e.GitLabProj = *o.GitLabProj
		}
		if o.Unstable != nil {
			e.Unstable = *o.Unstable
		}
	}
	return e
}

// anyTargetOn reports whether at least one poster can ever fire
// (health-check honesty; per-project kill switches are checked per
// event).
func (s *settings) anyTargetOn() bool {
	return s.err == nil && s.Enabled && (s.GitHubToken != "" || s.GitLabToken != "")
}

// parseSettings validates the credential values. Every key must be
// known; every value well-formed; api_url and api_key are required for
// the plugin to read run detail at all; at least one CI token must be
// configured or every delivery is a no-op (loud, not silent).
func parseSettings(credName string, vals map[string]string) (*settings, error) {
	s := &settings{
		Enabled:  true,
		Projects: map[string]*projectOverrides{},
	}
	knownGlobal := map[string]bool{
		keyAPIURL: true, keyAPIKey: true,
		keyGitHubToken: true, keyGitHubAPIURL: true, keyGitHubCheckName: true,
		keyGitLabToken: true, keyGitLabAPIURL: true, keyGitLabStatusName: true,
		keyUnstable: true, keyMaxTransportAttempts: true,
		keyEnabled: true, keyStatePath: true,
	}
	for k, v := range vals {
		if pid, sub, ok := strings.Cut(k, "."); !ok || pid != projectOverridePrefix[:7] {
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
		return nil, fmt.Errorf("credential %q: api_url is required (the Testorama API this plugin reads)", credName)
	}
	if !strings.HasPrefix(s.APIURL, "http://") && !strings.HasPrefix(s.APIURL, "https://") {
		return nil, fmt.Errorf("credential %q: api_url %q must be an http(s) URL", credName, s.APIURL)
	}
	s.APIURL = strings.TrimRight(s.APIURL, "/")
	if s.APIKey == "" {
		return nil, fmt.Errorf("credential %q: api_key is required (a dedicated key with testruns:read ONLY — the plugin is report-only)", credName)
	}
	if s.GitHubToken == "" && s.GitLabToken == "" {
		return nil, fmt.Errorf("credential %q: no CI target configured — set github_token and/or gitlab_token (the commit-status/check-run poster to post through)", credName)
	}
	if s.GitHubAPIURL == "" {
		s.GitHubAPIURL = defaultGitHubAPIURL
	}
	s.GitHubAPIURL = strings.TrimRight(s.GitHubAPIURL, "/")
	if s.GitHubCheckName == "" {
		s.GitHubCheckName = defaultGitHubCheckName
	}
	if s.GitLabAPIURL == "" {
		s.GitLabAPIURL = defaultGitLabAPIURL
	}
	s.GitLabAPIURL = strings.TrimRight(s.GitLabAPIURL, "/")
	if s.GitLabStatusName == "" {
		s.GitLabStatusName = defaultGitLabStatusName
	}
	if s.Unstable == "" {
		s.Unstable = unstableNeutral
	}
	if s.MaxTransportAttempts == 0 {
		s.MaxTransportAttempts = defaultMaxTransportAttempts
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
	case keyGitHubToken:
		s.GitHubToken = strings.TrimSpace(v)
	case keyGitLabToken:
		s.GitLabToken = strings.TrimSpace(v)
	case keyGitHubAPIURL, keyGitLabAPIURL:
		u := strings.TrimSpace(v)
		if !strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://") {
			return fmt.Errorf("%s: %q must be an http(s) URL", where, u)
		}
		if k == keyGitHubAPIURL {
			s.GitHubAPIURL = u
		} else {
			s.GitLabAPIURL = u
		}
	case keyGitHubCheckName:
		n := strings.TrimSpace(v)
		if err := validSurfaceName(n); err != nil {
			return fmt.Errorf("%s: %w", where, err)
		}
		s.GitHubCheckName = n
	case keyGitLabStatusName:
		n := strings.TrimSpace(v)
		if err := validSurfaceName(n); err != nil {
			return fmt.Errorf("%s: %w", where, err)
		}
		s.GitLabStatusName = n
	case keyUnstable:
		u := strings.ToLower(strings.TrimSpace(v))
		if err := validUnstable(u); err != nil {
			return fmt.Errorf("%s: %w (neutral = GitHub neutral / GitLab success with disclosure)", where, err)
		}
		s.Unstable = u
	case keyMaxTransportAttempts:
		n, err := parseInt(v, minMaxTransportAttempts, maxMaxTransportAttempts)
		if err != nil {
			return fmt.Errorf("%s: %w (each router redelivery is one attempt)", where, err)
		}
		s.MaxTransportAttempts = n
	case keyEnabled:
		b, err := parseBool(v)
		if err != nil {
			return fmt.Errorf("%s: %w", where, err)
		}
		s.Enabled = b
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
	case keyProjEnabled:
		b, err := parseBool(v)
		if err != nil {
			return fmt.Errorf("%s: %w", where, err)
		}
		o.Enabled = &b
	case keyProjGitHubRepo:
		r := strings.TrimSpace(v)
		// An empty value is REJECTED, not silently applied: an empty
		// override would shadow nothing and fall back to run properties
		// — silently disabling the documented target lock. Unset the
		// key to fall back; set it to pin.
		if r == "" {
			return fmt.Errorf("%s: must not be empty (unset the key to fall back to run properties)", where)
		}
		if err := validGitHubRepo(r); err != nil {
			return fmt.Errorf("%s: %w (want owner/name, e.g. acme/payroll)", where, err)
		}
		o.GitHubRepo = &r
	case keyProjGitLabProj:
		p := strings.TrimSpace(v)
		// Same law as github_repo: an empty override is a silent
		// unlock — rejected loudly instead.
		if p == "" {
			return fmt.Errorf("%s: must not be empty (unset the key to fall back to run properties)", where)
		}
		if err := validGitLabProject(p); err != nil {
			return fmt.Errorf("%s: %w (want the project path, e.g. acme/payroll or acme/group/payroll)", where, err)
		}
		o.GitLabProj = &p
	case keyProjUnstable:
		u := strings.ToLower(strings.TrimSpace(v))
		if err := validUnstable(u); err != nil {
			return fmt.Errorf("%s: %w", where, err)
		}
		o.Unstable = &u
	default:
		return fmt.Errorf("credential %q: unknown project setting %q (known: %s, %s, %s, %s)",
			credName, k, keyProjEnabled, keyProjGitHubRepo, keyProjGitLabProj, keyProjUnstable)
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

// --- shape validators -------------------------------------------------------------

// validGitHubRepo accepts exactly owner/name (one slash, both halves
// non-empty, GitHub-name characters). A URL is refused — operators
// paste repo URLs; failing loudly beats silently posting to the wrong
// path.
func validGitHubRepo(r string) error {
	owner, repo, ok := strings.Cut(r, "/")
	if !ok || strings.Contains(repo, "/") ||
		!validNameSegment(owner) || !validNameSegment(repo) {
		return fmt.Errorf("%q is not an owner/name pair", r)
	}
	return nil
}

// validGitLabProject accepts one-or-more non-empty slash-separated
// segments (group/project, group/subgroup/project) — GitLab paths are
// nested; numeric ids also pass (digits are a valid single segment).
func validGitLabProject(p string) error {
	if p == "" {
		return fmt.Errorf("empty project path")
	}
	for _, seg := range strings.Split(p, "/") {
		if !validNameSegment(seg) {
			return fmt.Errorf("%q has an invalid path segment %q", p, seg)
		}
	}
	return nil
}

// validNameSegment: non-empty, no whitespace, no control characters —
// conservative for both GitHub and GitLab path shapes and immune to
// path traversal (no "..", no "/", no percent tricks: '%' excluded).
func validNameSegment(s string) bool {
	if s == "" || len(s) > 100 {
		return false
	}
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
		case r == '-' || r == '_' || r == '.':
			if s == "." || s == ".." {
				return false
			}
		default:
			return false
		}
	}
	return s != "." && s != ".."
}

// validSurfaceName bounds the check-run / status name (shown in CI
// UIs; no control characters, no whitespace runs).
func validSurfaceName(n string) error {
	if n == "" {
		return fmt.Errorf("must not be empty")
	}
	if len(n) > 100 {
		return fmt.Errorf("longer than 100 characters")
	}
	for _, r := range n {
		if r < 0x20 || (r >= 0x7f && r <= 0x9f) {
			return fmt.Errorf("carries control character %q", r)
		}
	}
	return nil
}

func validUnstable(u string) error {
	switch u {
	case unstableNeutral, unstableSuccess, unstableFailure:
		return nil
	}
	return fmt.Errorf("want neutral, success or failure, got %q", u)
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
