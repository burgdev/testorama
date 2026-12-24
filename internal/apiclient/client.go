// Package apiclient is the shared thin HTTP client over Testorama's public
// v1 API (moved from cmd/testorama so the MCP server package — and any
// future in-process client — can reuse the exact transport the CLI uses:
// one client, zero duplicated wire logic). Covers raw-byte GETs for
// verbatim JSON passthrough, the wire views every lane decodes (counts,
// TestRunView, BatchResult) and the APIError type every lane renders.
//
// The backoff policy lives with its callers (spec 02: agents retry with
// exponential backoff; 4xx except 409/429 are not retryable).
package apiclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Counts mirrors the API counters object (spec 01 vocabulary).
type Counts struct {
	Passed  int64 `json:"passed"`
	Failed  int64 `json:"failed"`
	Broken  int64 `json:"broken"`
	Skipped int64 `json:"skipped"`
	Unknown int64 `json:"unknown"`
	Total   int64 `json:"total"`
	Flaky   int64 `json:"flaky"`
}

func (c Counts) String() string {
	return fmt.Sprintf("passed=%d failed=%d broken=%d skipped=%d unknown=%d total=%d flaky=%d",
		c.Passed, c.Failed, c.Broken, c.Skipped, c.Unknown, c.Total, c.Flaky)
}

// TestRunView mirrors the testrun API responses (lifecycle + verdict).
type TestRunView struct {
	ID          string `json:"id"`
	ProjectID   string `json:"projectId"`
	ExternalRef string `json:"externalRef,omitempty"`
	Title       string `json:"title,omitempty"`
	Lifecycle   string `json:"lifecycle"`
	Verdict     string `json:"verdict"`
	Counts      Counts `json:"counters"`
	CreatedAt   int64  `json:"createdAt"`
}

// PinOutcome mirrors the testrun pin/unpin routes' answer (the run's
// resulting state under data): {data: {id, projectId, pinned}} — the
// typed wire view the fat CLI's retention verbs decode (add-pin-to-
// cli-and-ui); the routes write, the view reads.
type PinOutcome struct {
	Data PinOutcomeData `json:"data"`
}

// PinOutcomeData is the outcome row: the run id, its project, the
// resulting pinned state (the retention ladder's exemption flag).
type PinOutcomeData struct {
	ID        string `json:"id"`
	ProjectID string `json:"projectId"`
	Pinned    bool   `json:"pinned"`
}

// BatchResult mirrors the batch ack (spec 02 agent protocol).
type BatchResult struct {
	BatchID      string `json:"batchId"`
	ProjectID    string `json:"projectId"`
	TestRunID    string `json:"testrunId"`
	TestRunTitle string `json:"testrunTitle,omitempty"`
	ExternalRef  string `json:"externalRef,omitempty"`
	Lifecycle    string `json:"lifecycle"`
	Verdict      string `json:"verdict"`
	Counts       Counts `json:"counters"`
	Created      bool   `json:"created"`
	// Files carries the per-file outcomes (fix-upload-dedup): stored /
	// noop (deduped: identical content already in this testRun) /
	// quarantined — the same accounting the remote-import lane derives
	// its "imported N, deduped M" line from.
	Files []FileOutcome `json:"files"`
}

// FileOutcome mirrors the ingest FileOutcome (the batch response's
// per-file status block).
type FileOutcome struct {
	Filename string `json:"filename"`
	Status   string `json:"status"` // stored | noop | quarantined | error | indexed
	Version  int    `json:"version"`
	Hash     string `json:"hash,omitempty"`
	Detail   string `json:"detail,omitempty"`
}

// FileOutcomeCounts summarizes a batch's file outcomes into the
// imported/deduped/quarantined vocabulary (noop = deduped: identical
// content already landed in this testRun).
func FileOutcomeCounts(files []FileOutcome) (stored, deduped, quarantined int) {
	for _, f := range files {
		switch f.Status {
		case "stored", "indexed":
			stored++
		case "noop":
			deduped++
		case "quarantined":
			quarantined++
		}
	}
	return stored, deduped, quarantined
}

// APIError mirrors the API error envelope; Retryable is derived from the
// status by the client (not part of the wire format).
type APIError struct {
	Status   int    `json:"status"`
	Code     string `json:"error"`
	Message  string `json:"message"`
	Guidance string `json:"guidance,omitempty"`
	// BatchCap carries the server's advertised files-per-batch cap off a
	// batch-too-large refusal's X-Max-Batch-Files header (add-chunked-
	// uploads): a chunking client re-plans under it without parsing
	// prose. 0 = absent.
	BatchCap int `json:"-"`
	// RetryAfterSeconds carries the server's Retry-After header off a 429
	// or 503 answer (add-storage-backpressure): the seconds the CLI's shared
	// Retry waits at least before its next attempt. 0 = absent.
	RetryAfterSeconds int `json:"-"`
}

func (e *APIError) Error() string {
	if e.Guidance != "" {
		return fmt.Sprintf("%d %s: %s (%s)", e.Status, e.Code, e.Message, e.Guidance)
	}
	return fmt.Sprintf("%d %s: %s", e.Status, e.Code, e.Message)
}

func (e *APIError) Retryable() bool {
	if e.Status == http.StatusConflict || e.Status == http.StatusTooManyRequests {
		return true // ingest-race, testrun-closed retries, rate limit
	}
	return e.Status >= 500
}

// Client talks to one Testorama server's public v1 API.
type Client struct {
	base   string // origin, e.g. http://127.0.0.1:8080
	apiKey string
	hc     *http.Client
	// maxResp is the per-client response cap (fix-b5-quick B5-03): 0 =
	// the MaxResponseBytes default. The upload lanes size it to the
	// batch they posted (BatchAckCap) so a committed batch's ack — one
	// per-file outcome per uploaded file — can never trip the fixed
	// default and report failure for landed data.
	maxResp int
}

// New builds a client for one server origin. apiKey may be empty (auth
// mode none / anonymous read).
func New(base, apiKey string, timeout time.Duration) *Client {
	return &Client{
		base:   strings.TrimRight(base, "/"),
		apiKey: apiKey,
		hc:     &http.Client{Timeout: timeout},
	}
}

// MaxResponseBytes caps one response body: a bigger body is an explicit
// error, never silently truncated bytes (a truncated document would fail
// downstream json.Unmarshal with a confusing syntax error instead of
// telling the caller to narrow the query).
const MaxResponseBytes = 1 << 22 // 4 MiB

// BatchAckCap sizes the response cap for one batch upload call: the
// default plus a per-file ack budget (one FileOutcome JSON ≈ 220B —
// filename + sha256 + status; 512B leaves a 2x margin for long paths).
// The Block 5 incident: a committed 56,250-file batch's ack (~10MiB)
// tripped the 4MiB default, the CLI reported rc=2 for LANDED data, and
// the retry loop re-POSTed everything (the upload_files shadow-row
// multiplier). A non-positive file count falls back to the default.
func BatchAckCap(files int) int {
	if files <= 0 {
		return MaxResponseBytes
	}
	return MaxResponseBytes + files*512
}

// SetMaxResponseBytes overrides the per-client response cap (n <= 0
// restores the MaxResponseBytes default). The bounded-read guarantee
// holds at any setting: a bigger-than-cap body is still an explicit
// error, never silently truncated bytes.
func (c *Client) SetMaxResponseBytes(n int) {
	if n <= 0 {
		c.maxResp = 0
		return
	}
	c.maxResp = n
}

// Base returns the server origin (scheme://host:port, no trailing slash).
func (c *Client) Base() string { return c.base }

// APIKey returns the configured bearer token ("" in auth mode none).
func (c *Client) APIKey() string { return c.apiKey }

// SetTransport swaps the HTTP transport (add-cli-verbosity: the CLI
// debug lane wraps it with a logging RoundTripper; nil restores the
// default). The client keeps its own timeout wrapper either way.
func (c *Client) SetTransport(rt http.RoundTripper) {
	if rt != nil {
		c.hc.Transport = rt
	}
}

// CallRaw performs one request and returns the response body bytes. The
// --json flag paths pass these bytes through verbatim so machine output is
// the API's own schema, never a re-encoding. body may be nil; a streaming
// body (io.Reader) is used as-is with chunked transfer-encoding.
func (c *Client) CallRaw(ctx context.Context, method, path, contentType string,
	body io.Reader, extra map[string]string) ([]byte, error) {
	_, data, err := c.CallRawStatus(ctx, method, path, contentType, body, extra)
	return data, err
}

// CallRawStatus is CallRaw that also reports the HTTP status code — the
// idempotent testrun create answers 201 for a fresh testrun and 200 for an
// existing one, which is how the agent lanes detect testrun-ref reuse.
func (c *Client) CallRawStatus(ctx context.Context, method, path, contentType string,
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
	cap := c.maxResp
	if cap <= 0 {
		cap = MaxResponseBytes
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, int64(cap)+1))
	if err != nil {
		return resp.StatusCode, nil, err
	}
	if len(data) > cap {
		return resp.StatusCode, nil, fmt.Errorf(
			"response exceeds the %d MiB client cap (GET %s); narrow it with --limit or a filter",
			cap>>20, path)
	}
	if resp.StatusCode >= 400 {
		ae := &APIError{Status: resp.StatusCode}
		if jsonErr := json.Unmarshal(data, ae); jsonErr != nil || ae.Code == "" {
			ae.Code = http.StatusText(resp.StatusCode)
			ae.Message = strings.TrimSpace(string(data))
		}
		// The advertised batch cap (add-chunked-uploads): the error writer
		// stamps X-Max-Batch-Files on batch-too-large refusals — capture it
		// so the upload lanes can re-chunk under the cap adaptively.
		if v := resp.Header.Get("X-Max-Batch-Files"); v != "" {
			if n, err := strconv.Atoi(v); err == nil {
				ae.BatchCap = n
			}
		}
		// The retry hint (add-storage-backpressure): the server stamps
		// Retry-After on its 429 storage-slow and 503 storage-busy answers —
		// the shared Retry raises its wait to it.
		if v := resp.Header.Get("Retry-After"); v != "" {
			if n, err := strconv.Atoi(v); err == nil && n > 0 {
				ae.RetryAfterSeconds = n
			}
		}
		return resp.StatusCode, nil, ae
	}
	return resp.StatusCode, data, nil
}

// Call performs one request; body may be nil. extra headers ride along
// (e.g. X-Testrun-Ref). On HTTP ≥400 it returns an *APIError.
func (c *Client) Call(ctx context.Context, method, path, contentType string,
	body io.Reader, out any, extra map[string]string) error {
	data, err := c.CallRaw(ctx, method, path, contentType, body, extra)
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

// CallBytes is Call with an in-memory body.
func (c *Client) CallBytes(ctx context.Context, method, path, contentType string,
	body []byte, out any, extra map[string]string) error {
	var rdr io.Reader
	if body != nil {
		rdr = bytes.NewReader(body)
	}
	return c.Call(ctx, method, path, contentType, rdr, out, extra)
}

// CallBytesRaw is CallBytes that always returns the response body bytes so
// --json can pass the API's schema through verbatim; out (when non-nil)
// still decodes for TTY rendering.
func (c *Client) CallBytesRaw(ctx context.Context, method, path, contentType string,
	body []byte, out any, wantRaw bool, extra map[string]string) ([]byte, error) {
	var rdr io.Reader
	if body != nil {
		rdr = bytes.NewReader(body)
	}
	data, err := c.CallRaw(ctx, method, path, contentType, rdr, extra)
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
