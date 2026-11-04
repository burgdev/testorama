package main

// client.go — the plugin's read surface over Testorama's public API
// (stdlib only, like the rest of the plugin — the wire contract is
// documented in docs/explanation/plugins.md and the OpenAPI artifact).
//
// ONE endpoint (and the one scope the dedicated key needs):
//
//	GET  /api/v1/projects/{p}/testruns/{run}   testruns:read
//
// That is the whole footprint: CI feedback is REPORT-ONLY — the key
// carrying exactly `testruns:read` is the structural guarantee the
// plugin can never mutate a run, whatever a CI post does.
//
// Every error is classified: transport-class (network, 5xx, 429) is
// RETRYABLE (the caller answers the delivery with a protocol error so
// the router holds its cursor); 4xx is terminal (retrying the same
// request cannot fix a bad key or a gone run).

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

const httpTimeout = 20 * time.Second

// apiClient is the seam the engine speaks through (tests fake it).
type apiClient interface {
	// GetRunDetail returns one run's public shape: verdict, counters,
	// gate result, finishedAt, external ref, title and the public
	// properties (where the conventional commit fields live).
	GetRunDetail(ctx context.Context, project, run string) (*runDetail, error)
}

// runDetail is what the engine needs from one finished run.
type runDetail struct {
	ID          string
	ExternalRef string
	Title       string
	Verdict     string
	FinishedAt  int64 // unix ms
	Properties  map[string]string
}

// apiError carries the HTTP status; IsTerminal classifies it.
type apiError struct {
	Status  int
	Code    string
	Message string
}

func (e *apiError) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("api %d %s: %s", e.Status, e.Code, e.Message)
	}
	return fmt.Sprintf("api %d: %s", e.Status, e.Message)
}

// IsTerminal reports whether retrying cannot help (bad request, bad
// key, gone). Transport-class failures (network, 5xx, 429) are
// retryable.
func (e *apiError) IsTerminal() bool {
	return e.Status >= 400 && e.Status < 500 && e.Status != http.StatusTooManyRequests
}

// terminal reclassifies any error for the engine's ack decision.
func terminalErr(err error) bool {
	var ae *apiError
	return errorsAs(err, &ae) && ae.IsTerminal()
}

// errorsAs is errors.As without importing errors twice in callers (kept
// tiny; the plugin is stdlib-only).
func errorsAs(err error, target **apiError) bool {
	for err != nil {
		if e, ok := err.(*apiError); ok {
			*target = e
			return true
		}
		u, ok := err.(interface{ Unwrap() error })
		if !ok {
			return false
		}
		err = u.Unwrap()
	}
	return false
}

// apiClientHTTP is the production client.
type apiClientHTTP struct {
	base string
	key  string
	hc   *http.Client
}

func newAPIClient(base, key string) *apiClientHTTP {
	return &apiClientHTTP{base: base, key: key, hc: &http.Client{Timeout: httpTimeout}}
}

// getJSON issues one GET and decodes into out.
func (c *apiClientHTTP) getJSON(ctx context.Context, path string, out any) error {
	status, body, err := c.do(ctx, http.MethodGet, path, nil)
	if err != nil {
		return err
	}
	if status != http.StatusOK {
		return bodyErr(status, body)
	}
	return json.Unmarshal(body, out)
}

func (c *apiClientHTTP) do(ctx context.Context, method, path string, body []byte) (int, []byte, error) {
	var rdr io.Reader
	if body != nil {
		rdr = strings.NewReader(string(body))
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, rdr)
	if err != nil {
		return 0, nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.key)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		return 0, nil, fmt.Errorf("api unreachable: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return resp.StatusCode, nil, fmt.Errorf("read response: %w", err)
	}
	return resp.StatusCode, raw, nil
}

// bodyErr renders a non-2xx response into an *apiError.
func bodyErr(status int, body []byte) error {
	var e struct {
		Code    string `json:"error"`
		Message string `json:"message"`
	}
	_ = json.Unmarshal(body, &e)
	if e.Code == "" && e.Message == "" {
		e.Message = strings.TrimSpace(string(body))
		if len(e.Message) > 200 {
			e.Message = e.Message[:200]
		}
	}
	return &apiError{Status: status, Code: e.Code, Message: e.Message}
}

// GetRunDetail reads one run's public shape. The detail carries the
// finish-time verdict snapshot + gate result + the public properties
// (environment.properties keys like GIT_SHA ride here) — everything
// the mapping needs besides the event payload itself.
func (c *apiClientHTTP) GetRunDetail(ctx context.Context, project, run string) (*runDetail, error) {
	path := fmt.Sprintf("/api/v1/projects/%s/testruns/%s", url.PathEscape(project), url.PathEscape(run))
	var res struct {
		Data struct {
			ID          string            `json:"id"`
			ExternalRef string            `json:"externalRef"`
			Title       string            `json:"title"`
			Verdict     string            `json:"verdict"`
			FinishedAt  int64             `json:"finishedAt"`
			Properties  map[string]string `json:"properties"`
		} `json:"data"`
	}
	if err := c.getJSON(ctx, path, &res); err != nil {
		return nil, err
	}
	return &runDetail{
		ID:          res.Data.ID,
		ExternalRef: res.Data.ExternalRef,
		Title:       res.Data.Title,
		Verdict:     res.Data.Verdict,
		FinishedAt:  res.Data.FinishedAt,
		Properties:  res.Data.Properties,
	}, nil
}
