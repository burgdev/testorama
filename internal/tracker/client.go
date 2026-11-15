// Tracker clients: GitHub Issues and Jira REST over stdlib net/http.
// Every call carries its own timeout (per-def) and passes the per-tracker
// rate limiter (min-interval pacing, no external deps). Responses are
// bounded (16 KiB read cap — issue create/comment payloads are tiny; a
// runaway tracker cannot balloon the worker's memory).
package tracker

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/netguard"
)

// respCap bounds one response body read.
const respCap = 16 << 10

// respCapList bounds one LIST response body read (milestones/versions
// pages are an order of magnitude heavier than a single issue body;
// still bounded — a runaway tracker cannot balloon the worker).
const respCapList = 256 << 10

// CallError is a non-2xx tracker response (visible in job status).
type CallError struct {
	Tracker string
	Op      string
	Status  int
	Body    string // bounded excerpt
}

func (e *CallError) Error() string {
	ex := e.Body
	if len(ex) > 300 {
		ex = ex[:300] + "…"
	}
	return fmt.Sprintf("tracker %s: %s: HTTP %d: %s", e.Tracker, e.Op, e.Status, ex)
}

// Client is one tracker's HTTP lane (timeout + rate limit per call).
type Client struct {
	def        Def
	hc         *http.Client
	mu         sync.Mutex
	last       time.Time
	allowHosts []string // the operator's [trackers] allow_private_hosts (the token-over-http lane, B4-23)
}

// NewClient builds the lane, netguard-guarded BY DEFAULT (fix-b4-
// musts B4-02, FABLE-DECIDED: "the default flips to guarded"): every
// dial routes through the SSRF netguard — private destinations
// (loopback, RFC1918, link-local incl. cloud metadata, ULA, CGNAT …)
// refuse, redirects stay same-host, no env proxies. On-prem targets
// (Jira Data Center at a private address) are the OPERATOR's explicit
// choice: pass the config plane's [trackers] allow_private_hosts
// entries as opts.AllowHosts — never a tenant-writable surface. The
// refusal error names that key so on-prem operators land on the fix.
// Tests may inject a transport through SetTransport (a transport swap
// replaces the guard — stub lanes only) or allowlist the stub host.
func NewClient(def Def, opts netguard.Options) *Client {
	g := netguard.New(opts)
	return &Client{def: def, hc: &http.Client{
		Transport:     g.Transport(),
		CheckRedirect: g.CheckRedirect,
	}, allowHosts: opts.AllowHosts}
}

// SetTransport swaps the HTTP transport (tests point the lane at a stub).
func (c *Client) SetTransport(rt http.RoundTripper) { c.hc.Transport = rt }

// pace enforces the per-tracker min interval (rate_per_min → one call per
// 60/rate seconds; the wait honors the call's ctx).
func (c *Client) pace(ctx context.Context) error {
	interval := time.Minute
	if c.def.RatePerMin > 0 {
		interval = time.Minute / time.Duration(c.def.RatePerMin)
	}
	c.mu.Lock()
	next := c.last.Add(interval)
	if now := time.Now(); next.Before(now) {
		next = now
	}
	c.last = next
	c.mu.Unlock()
	if wait := time.Until(next); wait > 0 {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(wait):
		}
	}
	return nil
}

// do runs one JSON call with the def's timeout and auth headers.
func (c *Client) do(ctx context.Context, op, method, path string, body any, out any) error {
	return c.doCapped(ctx, respCap, op, method, path, body, out)
}

// doCapped is do with an explicit response-body bound (list calls read
// bigger pages; every other shape keeps the small issue-body cap).
func (c *Client) doCapped(ctx context.Context, cap int64, op, method, path string, body any, out any) error {
	// TOKEN-BEARING REQUESTS NEED HTTPS (fix-b4-23 B4-23, FABLE-
	// DECIDED): the finding's ride-along — an https→http change on the
	// SAME host passed, because only the host (not the scheme) gated
	// the credential. A bearer over cleartext http is a wire-tap away
	// from exfiltration. The ONLY http lane for a token is the
	// operator's explicit say-so: the host on [trackers]
	// allow_private_hosts (the same list that admits private
	// destinations). Checked BEFORE anything dials or paces — a plain
	// error, never a netguard refusal (nothing was dialed).
	if c.def.Token != "" {
		if u, perr := url.Parse(c.def.BaseURL); perr == nil && u.Scheme == "http" &&
			!allowlistedHost(c.allowHosts, u.Hostname()) {
			return fmt.Errorf("tracker %s: %s: token-bearing requests need https unless the host is on [trackers] allow_private_hosts in testorama.toml (the operator allowlist)",
				c.def.Name, op)
		}
	}
	if err := c.pace(ctx); err != nil {
		return err
	}
	cctx, cancel := context.WithTimeout(ctx, time.Duration(c.def.TimeoutMS)*time.Millisecond)
	defer cancel()
	var rdr io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rdr = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(cctx, method, c.requestURL(path), rdr)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.def.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.def.Token)
	}
	req.Header.Set("User-Agent", "testorama-tracker")
	if c.def.Type == TypeGitHub {
		req.Header.Set("Accept", "application/vnd.github+json")
		req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		if netguard.Refused(err) {
			// Name the operator's lane (fable B4-02: "the refusal error
			// names that key"): an on-prem target is one config entry away,
			// and the message says which one — status-only, never body
			// bytes (nothing was dialed, nothing was read).
			return fmt.Errorf("tracker %s: %s: %w (private destinations need [trackers] allow_private_hosts in testorama.toml — the operator allowlist, never the API)",
				c.def.Name, op, err)
		}
		return fmt.Errorf("tracker %s: %s: %w", c.def.Name, op, err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, cap))
	if err != nil {
		return fmt.Errorf("tracker %s: %s: read response: %w", c.def.Name, op, err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &CallError{Tracker: c.def.Name, Op: op, Status: resp.StatusCode, Body: string(raw)}
	}
	if out != nil && len(raw) > 0 {
		if err := json.Unmarshal(raw, out); err != nil {
			return fmt.Errorf("tracker %s: %s: decode response: %w", c.def.Name, op, err)
		}
	}
	return nil
}

// allowlistedHost mirrors the netguard allowlist's host semantics for
// the token-over-http lane: exact hostnames (case-insensitive), IP
// literals and CIDRs — an entry admits its host the way it admits the
// host's private destinations. Kept local (netguard's own matcher is
// unexported); fail-closed: garbage and empty entries match nothing.
func allowlistedHost(entries []string, host string) bool {
	h := strings.ToLower(strings.TrimSpace(host))
	if h == "" {
		return false
	}
	if ip := net.ParseIP(h); ip != nil {
		for _, e := range entries {
			e = strings.TrimSpace(e)
			if eIP := net.ParseIP(e); eIP != nil && ip.Equal(eIP) {
				return true
			}
			if _, n, err := net.ParseCIDR(e); err == nil && n.Contains(ip) {
				return true
			}
		}
		return false
	}
	for _, e := range entries {
		if strings.EqualFold(strings.TrimSpace(e), h) {
			return true
		}
	}
	return false
}

// requestURL joins the def's base URL with one call path. NEVER
// string concatenation (fix-b4-musts B4-02): a base carrying a query
// used to swallow the appended path wholesale (the def author owned
// the full GET URL). url.JoinPath cleans ./ and ../ segments and
// keeps the path's own query separate; validateBaseURL refuses
// query/fragment/userinfo bases outright, so this is defense in depth
// against a hand-built Def that skipped validation.
func (c *Client) requestURL(path string) string {
	base, err := url.Parse(c.def.BaseURL)
	if err != nil {
		return c.def.BaseURL + path // unparseable: the request fails loudly
	}
	p, query, _ := strings.Cut(path, "?")
	u := base.JoinPath(p)
	if query != "" {
		u.RawQuery = query
	}
	return u.String()
}

// --- create / comment / state -----------------------------------------------------

// CreateIssue files one issue; returns the issue key (github: number,
// jira: QA-123) and its browsable URL (the link-back).
func (c *Client) CreateIssue(ctx context.Context, title, body string, labels []string) (key, url string, err error) {
	if c.def.Type == TypeGitHub {
		payload := map[string]any{"title": title, "body": body}
		if len(labels) > 0 {
			payload["labels"] = labels
		}
		var out struct {
			Number  int    `json:"number"`
			HTMLURL string `json:"html_url"`
		}
		if err := c.do(ctx, "create issue", http.MethodPost,
			"/repos/"+c.def.Repo+"/issues", payload, &out); err != nil {
			return "", "", err
		}
		return fmt.Sprintf("%d", out.Number), out.HTMLURL, nil
	}
	fields := map[string]any{
		"project":   map[string]string{"key": c.def.Project},
		"summary":   title,
		"issuetype": map[string]string{"name": "Bug"},
	}
	if body != "" {
		fields["description"] = body
	}
	if len(labels) > 0 {
		fields["labels"] = labels
	}
	var out struct {
		Key string `json:"key"`
	}
	if err := c.do(ctx, "create issue", http.MethodPost,
		"/rest/api/2/issue", map[string]any{"fields": fields}, &out); err != nil {
		return "", "", err
	}
	return out.Key, c.def.BaseURL + "/browse/" + out.Key, nil
}

// Comment appends one comment to a linked issue.
func (c *Client) Comment(ctx context.Context, issueKey, body string) error {
	if c.def.Type == TypeGitHub {
		return c.do(ctx, "comment", http.MethodPost,
			"/repos/"+c.def.Repo+"/issues/"+issueKey+"/comments",
			map[string]string{"body": body}, nil)
	}
	return c.do(ctx, "comment", http.MethodPost,
		"/rest/api/2/issue/"+issueKey+"/comment", map[string]string{"body": body}, nil)
}

// SetState moves an issue to a target state (github: open|closed — anything
// not "open" closes; jira: finds the transition whose name or to-name
// matches case-insensitively, e.g. close_map value "Done").
func (c *Client) SetState(ctx context.Context, issueKey, state string) error {
	if c.def.Type == TypeGitHub {
		gh := "closed"
		if strings.EqualFold(state, "open") {
			gh = "open"
		}
		return c.do(ctx, "set state "+state, http.MethodPatch,
			"/repos/"+c.def.Repo+"/issues/"+issueKey, map[string]string{"state": gh}, nil)
	}
	var out struct {
		Transitions []jiraTransition `json:"transitions"`
	}
	if err := c.do(ctx, "list transitions", http.MethodGet,
		"/rest/api/2/issue/"+issueKey+"/transitions?expand=transitions", nil, &out); err != nil {
		return err
	}
	for _, t := range out.Transitions {
		if strings.EqualFold(t.Name, state) || strings.EqualFold(t.To.Name, state) {
			return c.do(ctx, "transition "+state, http.MethodPost,
				"/rest/api/2/issue/"+issueKey+"/transitions",
				map[string]string{"id": t.ID}, nil)
		}
	}
	return &CallError{Tracker: c.def.Name, Op: "transition " + state, Status: 0,
		Body: fmt.Sprintf("no available transition matches %q on %s (available: %s)",
			state, issueKey, transitionNames(out.Transitions))}
}

// jiraTransition is one entry of a Jira transition listing.
type jiraTransition struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	To   struct {
		Name string `json:"name"`
	} `json:"to"`
}

func transitionNames(ts []jiraTransition) string {
	var names []string
	for _, t := range ts {
		names = append(names, t.Name)
	}
	return strings.Join(names, ", ")
}

// --- milestone pull (Phase B, read-only) ---------------------------------------

// RemoteMilestone is one tracker-side milestone (GitHub milestone / Jira
// project version) as seen by the one-way pull (add-analytics-foundations
// section 5). Status already speaks our vocabulary (open|released|
// archived — Jira released→released, archived→archived, GitHub
// closed→released); the ms fields are 0 when the tracker has none. Ref is
// the tracker-side identity (GitHub html_url, Jira version id) stored on
// milestones.tracker_ref.
type RemoteMilestone struct {
	Name        string
	Status      string
	StartsAt    int64 // ms
	EndsAt      int64 // ms
	ReleasedAt  int64 // ms
	Description string
	Ref         string
}

// Milestone list paging bounds: a def cannot fan the pull into an
// unbounded walk (per-page size + page cap + the total cap the sync
// engine also enforces defensively).
const (
	milestonePageSize  = 50  // jira maxResults; github per_page rounds up
	milestonePagesCap  = 10  // 10 × 50 = 500 tracker-side milestones max
	milestonesTotalCap = 500 // hard ceiling regardless of page shape
)

// ListMilestones pulls the tracker's milestone list (read-only — the
// pull is one-way by construction: the only verbs here are GETs). Same
// lane discipline as every other call: per-tracker pacing, the def's
// timeout, and CallError on non-2xx.
func (c *Client) ListMilestones(ctx context.Context) ([]RemoteMilestone, error) {
	if c.def.Type == TypeGitHub {
		return c.listGitHubMilestones(ctx)
	}
	return c.listJiraVersions(ctx)
}

// ghMilestone is one GitHub milestone entry.
type ghMilestone struct {
	Title       string `json:"title"`
	State       string `json:"state"` // open | closed
	Description string `json:"description"`
	HTMLURL     string `json:"html_url"`
	DueOn       string `json:"due_on"`
	ClosedAt    string `json:"closed_at"`
}

func (c *Client) listGitHubMilestones(ctx context.Context) ([]RemoteMilestone, error) {
	if c.def.Repo == "" {
		return nil, fmt.Errorf("tracker %s: list milestones: github def has no repo", c.def.Name)
	}
	out := make([]RemoteMilestone, 0, milestonePageSize)
	for page := 1; page <= milestonePagesCap; page++ {
		var ms []ghMilestone
		path := fmt.Sprintf("/repos/%s/milestones?state=all&per_page=%d&page=%d",
			c.def.Repo, milestonePageSize, page)
		if err := c.doCapped(ctx, respCapList, "list milestones", http.MethodGet, path, nil, &ms); err != nil {
			return nil, err
		}
		for _, m := range ms {
			rm := RemoteMilestone{
				Name:        strings.TrimSpace(m.Title),
				Status:      model.MilestoneOpen,
				EndsAt:      parseTrackerDate(m.DueOn),
				ReleasedAt:  parseTrackerDate(m.ClosedAt),
				Description: m.Description,
				Ref:         m.HTMLURL,
			}
			if strings.EqualFold(m.State, "closed") {
				rm.Status = model.MilestoneReleased
			}
			out = append(out, rm)
		}
		if len(ms) < milestonePageSize || len(out) >= milestonesTotalCap {
			break
		}
	}
	return out, nil
}

// jiraVersion is one Jira project version entry.
type jiraVersion struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Released    bool   `json:"released"`
	Archived    bool   `json:"archived"`
	StartDate   string `json:"startDate"`
	ReleaseDate string `json:"releaseDate"`
}

// jiraVersionsPage is the paged wrapper (`values` on current servers,
// `items` on older Jira; a legacy bare array is handled by the caller).
type jiraVersionsPage struct {
	Values     []jiraVersion `json:"values"`
	Items      []jiraVersion `json:"items"`
	StartAt    int           `json:"startAt"`
	MaxResults int           `json:"maxResults"`
	Total      int           `json:"total"`
	IsLast     *bool         `json:"isLast"`
}

func (c *Client) listJiraVersions(ctx context.Context) ([]RemoteMilestone, error) {
	if c.def.Project == "" {
		return nil, fmt.Errorf("tracker %s: list milestones: jira def has no project key", c.def.Name)
	}
	out := make([]RemoteMilestone, 0, milestonePageSize)
	startAt := 0
	for fetched := 0; fetched < milestonePagesCap; fetched++ {
		path := fmt.Sprintf("/rest/api/2/project/%s/versions?startAt=%d&maxResults=%d",
			url.PathEscape(c.def.Project), startAt, milestonePageSize)
		var raw json.RawMessage
		if err := c.doCapped(ctx, respCapList, "list milestones", http.MethodGet, path, nil, &raw); err != nil {
			return nil, err
		}
		page, err := decodeJiraVersions(raw)
		if err != nil {
			return nil, fmt.Errorf("tracker %s: list milestones: decode response: %w", c.def.Name, err)
		}
		if len(page.versions) == 0 {
			break
		}
		for _, v := range page.versions {
			rm := RemoteMilestone{
				Name:        strings.TrimSpace(v.Name),
				Status:      model.MilestoneOpen,
				StartsAt:    parseTrackerDate(v.StartDate),
				EndsAt:      parseTrackerDate(v.ReleaseDate),
				Description: v.Description,
				Ref:         v.ID,
			}
			switch {
			case v.Released:
				rm.Status = model.MilestoneReleased
				rm.ReleasedAt = rm.EndsAt
			case v.Archived:
				rm.Status = model.MilestoneArchived
			}
			out = append(out, rm)
		}
		startAt += len(page.versions)
		if page.last || len(page.versions) < milestonePageSize || len(out) >= milestonesTotalCap {
			break
		}
	}
	return out, nil
}

// decodedJiraVersions is one decoded response page, normalized across
// the three shapes Jira has shipped (values page, items page, bare array).
type decodedJiraVersions struct {
	versions []jiraVersion
	last     bool
}

func decodeJiraVersions(raw []byte) (decodedJiraVersions, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return decodedJiraVersions{last: true}, nil
	}
	if trimmed[0] == '[' { // legacy bare array
		var vs []jiraVersion
		if err := json.Unmarshal(trimmed, &vs); err != nil {
			return decodedJiraVersions{}, err
		}
		return decodedJiraVersions{versions: vs, last: true}, nil
	}
	var p jiraVersionsPage
	if err := json.Unmarshal(trimmed, &p); err != nil {
		return decodedJiraVersions{}, err
	}
	vs := p.Values
	if len(vs) == 0 {
		vs = p.Items
	}
	last := p.IsLast != nil && *p.IsLast
	if p.Total > 0 && startAtOf(p)+len(vs) >= p.Total {
		last = true
	}
	return decodedJiraVersions{versions: vs, last: last}, nil
}

// startAtOf answers the page's reported offset (0 when absent).
func startAtOf(p jiraVersionsPage) int { return p.StartAt }

// parseTrackerDate parses the tracker-side date shapes into unix ms:
// RFC3339 datetimes (GitHub, timestamped Jira fields), bare calendar
// dates (Jira startDate/releaseDate), and Jira's uncolonized offset
// form. Unparseable or empty input answers 0 — a bad date never fails
// the pull.
func parseTrackerDate(s string) int64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02", "2006-01-02T15:04:05.999-0700"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UnixMilli()
		}
	}
	return 0
}
