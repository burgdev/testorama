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
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/burgdev/testorama/internal/netguard"
)

// respCap bounds one response body read.
const respCap = 16 << 10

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
	def  Def
	hc   *http.Client
	mu   sync.Mutex
	last time.Time
}

// NewClient builds the lane. guarded = trackers.netguard (the
// cloud-trackers-only hardening opt-in): every dial routes through the
// SSRF netguard — private destinations (loopback, RFC1918, link-local,
// cloud metadata, ULA …) refuse, redirects stay same-host. Default
// (unguarded) keeps on-prem Jira Data Center working: private base_urls
// are a legitimate deployment target, so the guard is an operator
// choice, not a default. Tests may inject a transport through def
// (unguarded lanes only — a transport swap replaces the guard).
func NewClient(def Def, guarded bool) *Client {
	c := &Client{def: def, hc: &http.Client{}}
	if guarded {
		g := netguard.New(netguard.Options{}) // AllowPrivate stays false
		c.hc = &http.Client{Transport: g.Transport(), CheckRedirect: g.CheckRedirect}
	}
	return c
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
	req, err := http.NewRequestWithContext(cctx, method, c.def.BaseURL+path, rdr)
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
		return fmt.Errorf("tracker %s: %s: %w", c.def.Name, op, err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, respCap))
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
