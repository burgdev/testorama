package main

// poster.go — the CI surfaces: GitHub check runs (Checks API) and
// GitLab commit statuses. Each surface gets an EXISTENCE PROBE and a
// CREATE — the engine probes before creating so an at-least-once
// replay, even across a crash between post and state save, never
// double-posts (check runs carry external_id = testorama:<run>;
// GitLab statuses are listed and matched by the run-unique name
// <status_name>/<run> the engine composes).
//
// Error classification mirrors the Testorama client (client.go):
// transport-class (network, 5xx, 429, a rate-limited 403) is RETRYABLE
// — the engine answers the delivery with a protocol error so the
// router holds its cursor and redelivers; every other 4xx (401 bad
// token, 403 forbidden, 404 unknown repo/sha, 422 bad shape) is
// terminal — refused at once, audited, recorded. Tokens travel ONLY
// in headers (Authorization / PRIVATE-TOKEN), never in a URL, never
// in a log line.

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ciHTTPTimeout bounds one CI API call. The host's event-deliver
// budget is short (the plugins.yaml per-call timeout); a slower
// answer becomes a wire timeout, which the router treats as a
// transport hold and redelivers — the same retry loop, one layer up.
const ciHTTPTimeout = 10 * time.Second

// GitHub wire constants (Checks API, REST).
const (
	githubAPIVersion  = "2022-11-28"
	githubStatusDone  = "completed"
	githubStatusQueue = "queued"
	externalIDPrefix  = "testorama:"
	// maxGitHubAnnotations is the API's per-check-run annotation cap.
	maxGitHubAnnotations = 50
	// maxGitLabDescription is GitLab's description length cap.
	maxGitLabDescription = 255
	// maxGitLabStatusName bounds the composed status name (the
	// conventional 255-char field cap; the base is trimmed, the run
	// id — the uniqueness — is kept intact).
	maxGitLabStatusName = 255
	// maxProbePages bounds Link-header pagination on the existence
	// probes: 10 pages × per_page=100 = 1000 same-name entries scanned.
	// Beyond that (a pathological commit with >1000 same-name entries
	// BEFORE the probed one) the probe answers not-found — the one
	// documented false-negative window, disclosed in the README; a
	// duplicate post there is the honest failure mode, never a lost
	// one.
	maxProbePages = 10
)

// githubCheckRun is the create-check-run body.
type githubCheckRun struct {
	Name        string        `json:"name"`
	HeadSHA     string        `json:"head_sha"`
	Status      string        `json:"status"` // completed | queued
	Conclusion  string        `json:"conclusion,omitempty"`
	CompletedAt string        `json:"completed_at,omitempty"` // ISO 8601
	ExternalID  string        `json:"external_id,omitempty"`
	Output      *githubOutput `json:"output,omitempty"`
}

type githubOutput struct {
	Title       string             `json:"title"`
	Summary     string             `json:"summary"`
	Annotations []githubAnnotation `json:"annotations,omitempty"`
}

type githubAnnotation struct {
	Path      string `json:"path"`
	StartLine int    `json:"start_line"`
	EndLine   int    `json:"end_line"`
	Level     string `json:"annotation_level"` // notice | warning | failure
	Message   string `json:"message"`
	Title     string `json:"title,omitempty"`
}

// gitlabCommitStatus is the create-commit-status body.
type gitlabCommitStatus struct {
	State       string `json:"state"` // success | failed | pending
	Name        string `json:"name"`
	TargetURL   string `json:"target_url,omitempty"`
	Description string `json:"description,omitempty"`
}

// poster is the seam the engine speaks through (tests fake it).
type poster interface {
	// GitHubCheckRunExists reports whether a check run with the
	// external id already exists on the commit (first page of the
	// check-runs listing, filtered by check name).
	GitHubCheckRunExists(ctx context.Context, repo, sha, checkName, externalID string) (bool, error)
	// CreateGitHubCheckRun posts one check run (201 expected).
	CreateGitHubCheckRun(ctx context.Context, repo string, cr githubCheckRun) error
	// GitLabStatusExists reports whether a status with the name
	// already exists on the commit (first page of the statuses
	// listing).
	GitLabStatusExists(ctx context.Context, project, sha, name string) (bool, error)
	// CreateGitLabStatus posts one commit status (200/201 expected).
	CreateGitLabStatus(ctx context.Context, project, sha string, st gitlabCommitStatus) error
}

// posterHTTP is the production poster over both CI REST surfaces.
type posterHTTP struct {
	ghBase  string
	ghToken string
	glBase  string
	glToken string
	hc      *http.Client
}

func newPoster(cfg *settings) *posterHTTP {
	return &posterHTTP{
		ghBase: cfg.GitHubAPIURL, ghToken: cfg.GitHubToken,
		glBase: cfg.GitLabAPIURL, glToken: cfg.GitLabToken,
		hc: &http.Client{Timeout: ciHTTPTimeout},
	}
}

// --- GitHub -----------------------------------------------------------------------

// GitHubCheckRunExists lists the commit's check runs filtered by
// name and matches the external id, following the listing's Link
// pagination (bounded at maxProbePages).
func (p *posterHTTP) GitHubCheckRunExists(ctx context.Context, repo, sha, checkName, externalID string) (bool, error) {
	u := fmt.Sprintf("%s/repos/%s/commits/%s/check-runs?check_name=%s&per_page=100",
		p.ghBase, escapeRepo(repo), url.PathEscape(sha), url.QueryEscape(checkName))
	for page := 1; page <= maxProbePages; page++ {
		var res struct {
			TotalCount int `json:"total_count"`
			CheckRuns  []struct {
				ExternalID string `json:"external_id"`
			} `json:"check_runs"`
		}
		next, err := p.ghCall(ctx, http.MethodGet, u, nil, &res)
		if err != nil {
			return false, err
		}
		for _, cr := range res.CheckRuns {
			if cr.ExternalID == externalID {
				return true, nil
			}
		}
		if next == "" {
			return false, nil // last page: genuinely absent
		}
		u = next
	}
	return false, nil // pagination bound reached — see maxProbePages
}

// CreateGitHubCheckRun posts one completed check run.
func (p *posterHTTP) CreateGitHubCheckRun(ctx context.Context, repo string, cr githubCheckRun) error {
	u := fmt.Sprintf("%s/repos/%s/check-runs", p.ghBase, escapeRepo(repo))
	_, err := p.ghCall(ctx, http.MethodPost, u, cr, nil)
	return err
}

// ghCall issues one GitHub API call (bearer token, the pinned API
// version, JSON both ways) and returns the Link header's rel="next"
// target for the probe's pagination ("" when absent). out == nil
// discards the response body.
func (p *posterHTTP) ghCall(ctx context.Context, method, fullURL string, in, out any) (string, error) {
	resp, err := p.do(ctx, method, fullURL, in,
		func(r *http.Request) {
			r.Header.Set("Authorization", "Bearer "+p.ghToken)
			r.Header.Set("Accept", "application/vnd.github+json")
			r.Header.Set("X-GitHub-Api-Version", githubAPIVersion)
		})
	if err != nil {
		return "", err
	}
	if resp.status < 200 || resp.status >= 300 {
		return "", ciBodyErr("github", resp)
	}
	if out != nil && len(resp.body) > 0 {
		if err := json.Unmarshal(resp.body, out); err != nil {
			return "", err
		}
	}
	return resp.next(p.ghBase), nil
}

// --- GitLab -----------------------------------------------------------------------

// GitLabStatusExists lists the commit's statuses and matches the
// name, following the listing's Link pagination (bounded at
// maxProbePages).
func (p *posterHTTP) GitLabStatusExists(ctx context.Context, project, sha, name string) (bool, error) {
	u := fmt.Sprintf("%s/projects/%s/repository/commits/%s/statuses?per_page=100",
		p.glBase, url.PathEscape(project), url.PathEscape(sha))
	for page := 1; page <= maxProbePages; page++ {
		var res []struct {
			Name string `json:"name"`
		}
		next, err := p.glCall(ctx, http.MethodGet, u, nil, &res)
		if err != nil {
			return false, err
		}
		for _, st := range res {
			if st.Name == name {
				return true, nil
			}
		}
		if next == "" {
			return false, nil // last page: genuinely absent
		}
		u = next
	}
	return false, nil // pagination bound reached — see maxProbePages
}

// CreateGitLabStatus posts one commit status.
func (p *posterHTTP) CreateGitLabStatus(ctx context.Context, project, sha string, st gitlabCommitStatus) error {
	u := fmt.Sprintf("%s/projects/%s/statuses/%s", p.glBase, url.PathEscape(project), url.PathEscape(sha))
	_, err := p.glCall(ctx, http.MethodPost, u, st, nil)
	return err
}

// glCall issues one GitLab API call (private token, JSON both ways)
// and returns the Link header's rel="next" target for the probe's
// pagination ("" when absent). out == nil discards the body.
func (p *posterHTTP) glCall(ctx context.Context, method, fullURL string, in, out any) (string, error) {
	resp, err := p.do(ctx, method, fullURL, in,
		func(r *http.Request) {
			r.Header.Set("PRIVATE-TOKEN", p.glToken)
		})
	if err != nil {
		return "", err
	}
	if resp.status < 200 || resp.status >= 300 {
		return "", ciBodyErr("gitlab", resp)
	}
	if out != nil && len(resp.body) > 0 {
		if err := json.Unmarshal(resp.body, out); err != nil {
			return "", err
		}
	}
	return resp.next(p.glBase), nil
}

// --- shared plumbing -----------------------------------------------------------

// ciResp is one CI API answer: status, (bounded) body, and the
// headers the throttle classifier and the probe pagination read.
type ciResp struct {
	status int
	body   []byte
	hdr    http.Header
}

// next returns the Link header's rel="next" target ("" when there is
// none). The URL arrives OFF THE WIRE — it is resolved against, and
// constrained to, the configured CI host: a hostile or misconfigured
// CI answer must not turn the probe into a request to an arbitrary
// host carrying the CI token.
func (r *ciResp) next(base string) string {
	target := parseNextLink(r.hdr.Get("Link"))
	if target == "" {
		return ""
	}
	u, err := url.Parse(target)
	if err != nil || !u.IsAbs() {
		return ""
	}
	b, err := url.Parse(base)
	if err != nil {
		return ""
	}
	if u.Host != b.Host {
		return ""
	}
	return u.String()
}

// parseNextLink extracts the rel="next" target from one Link header
// (`<url>; rel="next", <url>; rel="last"` — quoting optional per RFC
// 8288, as both CI APIs emit it).
func parseNextLink(h string) string {
	if h == "" {
		return ""
	}
	for _, part := range strings.Split(h, ",") {
		segs := strings.Split(part, ";")
		if len(segs) < 2 {
			continue
		}
		target := strings.TrimSpace(segs[0])
		if !strings.HasPrefix(target, "<") || !strings.HasSuffix(target, ">") {
			continue
		}
		for _, p := range segs[1:] {
			rel := strings.TrimSpace(p)
			if rel == `rel="next"` || rel == `rel='next'` || rel == "rel=next" {
				return strings.Trim(target, "<>")
			}
		}
	}
	return ""
}

// do issues one request with JSON in/out and header decoration.
func (p *posterHTTP) do(ctx context.Context, method, fullURL string, in any, headers func(*http.Request)) (*ciResp, error) {
	var rdr io.Reader
	if in != nil {
		raw, err := json.Marshal(in)
		if err != nil {
			return nil, fmt.Errorf("encode body: %w", err)
		}
		rdr = strings.NewReader(string(raw))
	}
	req, err := http.NewRequestWithContext(ctx, method, fullURL, rdr)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if headers != nil {
		headers(req)
	}
	resp, err := p.hc.Do(req)
	if err != nil {
		return nil, fmt.Errorf("ci unreachable: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}
	return &ciResp{status: resp.StatusCode, body: raw, hdr: resp.Header}, nil
}

// ciBodyErr renders a non-2xx CI response into an *apiError. A 403
// carrying rate-limit evidence (GitHub's primary rate limit answers
// 403, not 429) is reclassified transport — retryable — so a busy
// hour never turns into a permanent refusal. The server's own
// backoff guidance (Retry-After, the rate-limit-remaining counters)
// is folded into the throttle message: the held error is what the
// router audits and the operator reads — the redelivery cadence
// stays the router's, but the "stop hammering, retry after X" signal
// the CI API sent must survive the hop instead of being dropped with
// the response headers. A permission 403 (no rate-limit markers)
// stays terminal, untouched.
func ciBodyErr(system string, resp *ciResp) error {
	body := resp.body
	var e struct {
		Message string `json:"message"`
	}
	_ = json.Unmarshal(body, &e)
	msg := strings.TrimSpace(e.Message)
	if msg == "" {
		msg = strings.TrimSpace(string(body))
		if len(msg) > 200 {
			msg = msg[:200]
		}
	}
	if resp.status == http.StatusForbidden && rateLimited(body) {
		return &apiError{Status: http.StatusTooManyRequests, Code: system + "-rate-limit",
			Message: "rate limited: " + msg + throttleHint(resp.hdr)}
	}
	if resp.status == http.StatusTooManyRequests {
		return &apiError{Status: resp.status, Code: system,
			Message: msg + throttleHint(resp.hdr)}
	}
	return &apiError{Status: resp.status, Code: system, Message: msg}
}

// throttleHint renders the response's own backoff guidance as a
// message suffix ("" when the API sent none). GitHub spells the
// remaining counter X-RateLimit-Remaining; GitLab drops the X-.
func throttleHint(h http.Header) string {
	var parts []string
	if ra := strings.TrimSpace(h.Get("Retry-After")); ra != "" {
		parts = append(parts, "retry-after "+ra)
	}
	rem := strings.TrimSpace(h.Get("X-RateLimit-Remaining"))
	if rem == "" {
		rem = strings.TrimSpace(h.Get("Ratelimit-Remaining"))
	}
	if rem != "" {
		parts = append(parts, "rate-limit-remaining "+rem)
	}
	if len(parts) == 0 {
		return ""
	}
	return " (" + strings.Join(parts, ", ") + ")"
}

// rateLimited inspects the documented rate-limit message markers on a
// 403 body (GitHub's primary rate limit answers 403, not 429).
func rateLimited(body []byte) bool {
	return strings.Contains(strings.ToLower(string(body)), "rate limit")
}

// escapeRepo renders owner/name for a path segment (each half
// escaped; the slash is the separator).
func escapeRepo(repo string) string {
	owner, name, _ := strings.Cut(repo, "/")
	return url.PathEscape(owner) + "/" + url.PathEscape(name)
}

// isoTime renders unix ms as ISO 8601 (GitHub's completed_at shape).
func isoTime(ms int64) string {
	if ms <= 0 {
		return ""
	}
	return time.UnixMilli(ms).UTC().Format(time.RFC3339)
}

// truncateDescription bounds a GitLab description to the API's cap,
// ellipsis INCLUDED, on a rune boundary (never mid-rune).
func truncateDescription(s string) string {
	if len(s) <= maxGitLabDescription {
		return s
	}
	const ell = "…" // 3 bytes
	limit := maxGitLabDescription - len(ell)
	r := []rune(s)
	b := string(r)
	for len(b) > limit && len(r) > 0 {
		r = r[:len(r)-1]
		b = string(r)
	}
	return b + ell
}
