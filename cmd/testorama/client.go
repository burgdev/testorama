// Shared HTTP client for the agent, publish and testo commands (change
// add-agent-publishing, extended by add-cli-logging): one thin client
// over the public v1 API — testrun create (idempotent), zip batch uploads
// with X-Testrun-Ref, heartbeat, explicit finish, raw-byte GETs for the
// query family's --json passthrough — plus the wire views (counts,
// testRunView, batchResult) and the API error type every lane renders.
// The backoff policy lives next to its callers in watch.go (spec 02:
// agents retry with exponential backoff; 4xx except 409/429 are not
// retryable).
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// counts mirrors the API counters object (spec 01 vocabulary).
type counts struct {
	Passed  int64 `json:"passed"`
	Failed  int64 `json:"failed"`
	Broken  int64 `json:"broken"`
	Skipped int64 `json:"skipped"`
	Unknown int64 `json:"unknown"`
	Total   int64 `json:"total"`
	Flaky   int64 `json:"flaky"`
}

func (c counts) String() string {
	return fmt.Sprintf("passed=%d failed=%d broken=%d skipped=%d unknown=%d total=%d flaky=%d",
		c.Passed, c.Failed, c.Broken, c.Skipped, c.Unknown, c.Total, c.Flaky)
}

// testRunView mirrors the testrun API responses (lifecycle + verdict).
type testRunView struct {
	ID          string `json:"id"`
	ProjectID   string `json:"projectId"`
	ExternalRef string `json:"externalRef,omitempty"`
	Title       string `json:"title,omitempty"`
	Lifecycle   string `json:"lifecycle"`
	Verdict     string `json:"verdict"`
	Counts      counts `json:"counters"`
	CreatedAt   int64  `json:"createdAt"`
}

// batchResult mirrors the batch ack (spec 02 agent protocol).
type batchResult struct {
	BatchID      string `json:"batchId"`
	ProjectID    string `json:"projectId"`
	TestRunID    string `json:"testrunId"`
	TestRunTitle string `json:"testrunTitle,omitempty"`
	ExternalRef  string `json:"externalRef,omitempty"`
	Lifecycle    string `json:"lifecycle"`
	Verdict      string `json:"verdict"`
	Counts       counts `json:"counters"`
	Created      bool   `json:"created"`
}

// apiError mirrors the API error envelope; Retryable is derived from the
// status by the client (not part of the wire format).
type apiError struct {
	Status   int    `json:"status"`
	Code     string `json:"error"`
	Message  string `json:"message"`
	Guidance string `json:"guidance,omitempty"`
}

func (e *apiError) Error() string {
	if e.Guidance != "" {
		return fmt.Sprintf("%d %s: %s (%s)", e.Status, e.Code, e.Message, e.Guidance)
	}
	return fmt.Sprintf("%d %s: %s", e.Status, e.Code, e.Message)
}

func (e *apiError) Retryable() bool {
	if e.Status == http.StatusConflict || e.Status == http.StatusTooManyRequests {
		return true // ingest-race, testrun-closed retries, rate limit
	}
	return e.Status >= 500
}

// client talks to one Testorama server's public v1 API.
type client struct {
	base   string // origin, e.g. http://127.0.0.1:8080
	apiKey string
	hc     *http.Client
}

func newClient(base, apiKey string, timeout time.Duration) *client {
	return &client{
		base:   strings.TrimRight(base, "/"),
		apiKey: apiKey,
		hc:     &http.Client{Timeout: timeout},
	}
}

// call performs one request; body may be nil. On HTTP ≥400 it returns an
// *apiError. A streaming body (io.Reader) is used as-is with chunked
// transfer-encoding.
// callRaw performs one request and returns the response body bytes.
// The --json flag paths pass these bytes through verbatim so the CLI's
// machine output is the API's own schema, never a re-encoding.
// maxResponseBytes caps one response body: a bigger body is an explicit
// error, never silently truncated bytes (a truncated document would fail
// downstream json.Unmarshal with a confusing syntax error instead of
// telling the user to narrow the query).
const maxResponseBytes = 1 << 22 // 4 MiB

func (c *client) callRaw(ctx context.Context, method, path, contentType string,
	body io.Reader, extra map[string]string) ([]byte, error) {
	_, data, err := c.callRawStatus(ctx, method, path, contentType, body, extra)
	return data, err
}

// callRawStatus is callRaw that also reports the HTTP status code — the
// idempotent testrun create answers 201 for a fresh testrun and 200 for an
// existing one, which is how the agent lanes detect testrun-ref reuse.
func (c *client) callRawStatus(ctx context.Context, method, path, contentType string,
	body io.Reader, extra map[string]string) (int, []byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, body)
	if err != nil {
		return 0, nil, err
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	for k, v := range extra {
		req.Header.Set(k, v)
	}
	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil {
		return resp.StatusCode, nil, err
	}
	if len(data) > maxResponseBytes {
		return resp.StatusCode, nil, fmt.Errorf(
			"response exceeds the %d MiB client cap (GET %s); narrow it with --limit or a filter",
			maxResponseBytes>>20, path)
	}
	if resp.StatusCode >= 400 {
		ae := &apiError{Status: resp.StatusCode}
		if jsonErr := json.Unmarshal(data, ae); jsonErr != nil || ae.Code == "" {
			ae.Code = http.StatusText(resp.StatusCode)
			ae.Message = strings.TrimSpace(string(data))
		}
		return resp.StatusCode, nil, ae
	}
	return resp.StatusCode, data, nil
}

// call performs one request; body may be nil. extra headers ride along
// (e.g. X-Testrun-Ref). On HTTP ≥400 it returns an *apiError. A streaming
// body (io.Reader) is used as-is with chunked transfer-encoding.
func (c *client) call(ctx context.Context, method, path, contentType string,
	body io.Reader, out any, extra map[string]string) error {
	data, err := c.callRaw(ctx, method, path, contentType, body, extra)
	if err != nil {
		return err
	}
	if out != nil {
		if err := json.Unmarshal(data, out); err != nil {
			return fmt.Errorf("decode response: %w", err)
		}
	}
	return nil
}

// callBytes is call with an in-memory body.
func (c *client) callBytes(ctx context.Context, method, path, contentType string,
	body []byte, out any, extra map[string]string) error {
	var rdr io.Reader
	if body != nil {
		rdr = bytes.NewReader(body)
	}
	return c.call(ctx, method, path, contentType, rdr, out, extra)
}

// callBytesRaw is callBytes for the testo family: it always returns the
// response body bytes so --json can pass the API's schema through
// verbatim; out (when non-nil) still decodes for TTY rendering.
func (c *client) callBytesRaw(ctx context.Context, method, path, contentType string,
	body []byte, out any, wantRaw bool, extra map[string]string) ([]byte, error) {
	var rdr io.Reader
	if body != nil {
		rdr = bytes.NewReader(body)
	}
	data, err := c.callRaw(ctx, method, path, contentType, rdr, extra)
	if err != nil {
		return nil, err
	}
	if out != nil {
		if err := json.Unmarshal(data, out); err != nil {
			return nil, fmt.Errorf("decode response: %w", err)
		}
	}
	if wantRaw {
		return data, nil
	}
	return nil, nil
}
