// Shared HTTP client for the agent and publish commands (change
// add-agent-publishing): one thin client over the public v1 API — launch
// create (idempotent), zip batch uploads with X-Launch-Ref, heartbeat,
// explicit finish — plus the backoff policy both commands share (spec 02:
// agents retry with exponential backoff; 4xx except 409/429 are not
// retryable).
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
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

// launchView mirrors the launch API responses (lifecycle + verdict).
type launchView struct {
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
	BatchID     string `json:"batchId"`
	ProjectID   string `json:"projectId"`
	LaunchID    string `json:"launchId"`
	LaunchTitle string `json:"launchTitle,omitempty"`
	ExternalRef string `json:"externalRef,omitempty"`
	Lifecycle   string `json:"lifecycle"`
	Verdict     string `json:"verdict"`
	Counts      counts `json:"counters"`
	Created     bool   `json:"created"`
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
		return true // ingest-race, launch-closed retries, rate limit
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
// call performs one request; body may be nil. extra headers ride along
// (e.g. X-Launch-Ref). On HTTP ≥400 it returns an *apiError. A streaming
// body (io.Reader) is used as-is with chunked transfer-encoding.
func (c *client) call(ctx context.Context, method, path, contentType string,
	body io.Reader, out any, extra map[string]string) error {
	var rdr io.Reader
	if body != nil {
		rdr = body
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, rdr)
	if err != nil {
		return err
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
		return err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<22))
	if err != nil {
		return err
	}
	if resp.StatusCode >= 400 {
		ae := &apiError{Status: resp.StatusCode}
		if jsonErr := json.Unmarshal(data, ae); jsonErr != nil || ae.Code == "" {
			ae.Code = http.StatusText(resp.StatusCode)
			ae.Message = strings.TrimSpace(string(data))
		}
		return ae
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

// retry retries fn with exponential backoff (base delay doubling, capped at
// 30 s — spec 02 agent protocol). Only retryable failures (network errors,
// 5xx, 409, 429) consume attempts; anything else returns immediately.
func retry(ctx context.Context, attempts int, baseDelay time.Duration, fn func() error) error {
	var err error
	delay := baseDelay
	for attempt := 0; attempt < attempts; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(delay):
			}
			delay *= 2
			if delay > 30*time.Second {
				delay = 30 * time.Second
			}
		}
		if err = fn(); err == nil {
			return nil
		}
		var ae *apiError
		if errors.As(err, &ae) && !ae.Retryable() {
			return err
		}
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
	}
	return err
}
