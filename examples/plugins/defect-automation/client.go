package main

// client.go — the plugin's read/act surface over Testorama's public API
// (stdlib only, like the rest of the plugin — the wire contract is
// documented in docs/explanation/plugins.md and the OpenAPI artifact).
//
// Endpoints used (and the scopes the dedicated key needs):
//
//	GET  /api/v1/projects/{p}/testruns/{l}/results   results:read
//	GET  /api/v1/projects/{p}/defects?state=open     defects:read
//	GET  /api/v1/projects/{p}/defects/{id}           defects:read
//	GET  /api/v1/projects/{p}/defects/{id}/issues    tracker:read
//	POST /api/v1/projects/{p}/defects/{id}/transition defects:write
//
// Every error is classified: transport-class (network, 5xx, 429) is
// RETRYABLE (the caller answers the delivery with a protocol error so
// the router holds its cursor); 4xx is terminal (retrying the same
// request cannot fix a bad key or a gone defect).

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Page guards: a runaway paging loop (a server bug, a cursor that never
// advances) must degrade to a refusal, not spin forever.
const (
	maxResultPages  = 64
	maxDefectPages  = 64
	resultsPageSize = 500
	defectsPageSize = 200
	httpTimeout     = 20 * time.Second
)

// apiClient is the seam the engine speaks through (tests fake it).
type apiClient interface {
	// ListRunResults returns every result row of one finished run
	// (all pages), newest-page-first order preserved per page.
	ListRunResults(ctx context.Context, project, run string) ([]resultItem, error)
	// ListOpenDefects returns the project's open (new|known) defects.
	ListOpenDefects(ctx context.Context, project string) ([]defectItem, error)
	// GetDefect returns one defect's state and its linked case ids
	// (explicit links ∪ attached occurrence cases).
	GetDefect(ctx context.Context, project, id string) (*defectDetail, error)
	// ListIssues returns the defect's linked tracker issues with their
	// last known states.
	ListIssues(ctx context.Context, project, id string) ([]issueLink, error)
	// Transition applies one state-machine hop (to: known|fixed|…).
	Transition(ctx context.Context, project, id, to, note string) error
}

type resultItem struct {
	ID        string `json:"id"`
	CaseID    string `json:"caseId"`
	Status    string `json:"status"`
	Seq       int64  `json:"seq"`
	FlakyHint bool   `json:"flakyHint"`
}

type defectItem struct {
	ID    string `json:"id"`
	State string `json:"state"`
	Title string `json:"title"`
}

type defectDetail struct {
	State     string
	CaseIDs   []string // links ∪ occurrences, deduped
	CreatedAt int64    // unix ms — evidence gate: runs finishing before the defect existed never count
}

type issueLink struct {
	Tracker string `json:"tracker"`
	// issueRef is the merged chip view's field (add-defect-issues):
	// github/gitlab "owner/repo#N", custom "", tracker-filed rows the
	// issue key (github number | jira QA-123) — same content the old
	// issueKey carried on the auto-mapping rows.
	IssueKey string `json:"issueRef"`
	State    string `json:"state"`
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
// key, gone, raced). Transport-class failures (network, 5xx, 429) are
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
		e := &apiError{}
		if errors.As(err, &e) {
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

// postJSON issues one POST and treats 2xx as success.
func (c *apiClientHTTP) postJSON(ctx context.Context, path string, in, out any) error {
	raw, err := json.Marshal(in)
	if err != nil {
		return fmt.Errorf("encode body: %w", err)
	}
	status, body, err := c.do(ctx, http.MethodPost, path, raw)
	if err != nil {
		return err
	}
	if status < 200 || status >= 300 {
		return bodyErr(status, body)
	}
	if out != nil && len(body) > 0 {
		return json.Unmarshal(body, out)
	}
	return nil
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

// --- endpoint methods -----------------------------------------------------------

// ListRunResults pages through the run's results following links.next
// (keyset cursor), collecting every row.
func (c *apiClientHTTP) ListRunResults(ctx context.Context, project, run string) ([]resultItem, error) {
	var out []resultItem
	path := fmt.Sprintf("/api/v1/projects/%s/testruns/%s/results?limit=%d",
		url.PathEscape(project), url.PathEscape(run), resultsPageSize)
	for page := 0; page < maxResultPages; page++ {
		var res struct {
			Data  []resultItem `json:"data"`
			Links struct {
				Next string `json:"next"`
			} `json:"links"`
		}
		if err := c.getJSON(ctx, path, &res); err != nil {
			return nil, err
		}
		out = append(out, res.Data...)
		next := strings.TrimSpace(res.Links.Next)
		if next == "" {
			return out, nil
		}
		// links.next is server-relative (/api/...?after=…): resolve
		// against the base; a full URL (proxied deployments) is taken
		// as-is only when it points at the same host.
		if strings.HasPrefix(next, "/") {
			path = next
			continue
		}
		return nil, fmt.Errorf("results paging: unexpected next link %q", next)
	}
	return nil, fmt.Errorf("results paging: exceeded %d pages (run %s)", maxResultPages, run)
}

// ListOpenDefects pages through the project's open defects (offset
// paging; page.total bounds the walk).
func (c *apiClientHTTP) ListOpenDefects(ctx context.Context, project string) ([]defectItem, error) {
	var out []defectItem
	offset := 0
	for page := 0; page < maxDefectPages; page++ {
		path := fmt.Sprintf("/api/v1/projects/%s/defects?state=open&limit=%d&offset=%d",
			url.PathEscape(project), defectsPageSize, offset)
		var res struct {
			Data []defectItem `json:"data"`
			Page struct {
				Total int64 `json:"total"`
			} `json:"page"`
		}
		if err := c.getJSON(ctx, path, &res); err != nil {
			return nil, err
		}
		out = append(out, res.Data...)
		offset += len(res.Data)
		if len(res.Data) == 0 || int64(offset) >= res.Page.Total {
			return out, nil
		}
	}
	return nil, fmt.Errorf("defects paging: exceeded %d pages (project %s)", maxDefectPages, project)
}

// GetDefect reads one defect's detail: state + the linked case set
// (explicit links ∪ occurrence cases, deduped, order-stable).
func (c *apiClientHTTP) GetDefect(ctx context.Context, project, id string) (*defectDetail, error) {
	path := fmt.Sprintf("/api/v1/projects/%s/defects/%s", url.PathEscape(project), url.PathEscape(id))
	var res struct {
		Data struct {
			Defect struct {
				State     string `json:"state"`
				CreatedAt int64  `json:"createdAt"`
			} `json:"defect"`
			Links []struct {
				CaseID string `json:"caseId"`
			} `json:"links"`
			Occurrences []struct {
				CaseID string `json:"caseId"`
			} `json:"occurrences"`
		} `json:"data"`
	}
	if err := c.getJSON(ctx, path, &res); err != nil {
		return nil, err
	}
	d := &defectDetail{State: res.Data.Defect.State, CreatedAt: res.Data.Defect.CreatedAt}
	seen := map[string]bool{}
	for _, l := range res.Data.Links {
		if l.CaseID != "" && !seen[l.CaseID] {
			seen[l.CaseID] = true
			d.CaseIDs = append(d.CaseIDs, l.CaseID)
		}
	}
	for _, o := range res.Data.Occurrences {
		if o.CaseID != "" && !seen[o.CaseID] {
			seen[o.CaseID] = true
			d.CaseIDs = append(d.CaseIDs, o.CaseID)
		}
	}
	return d, nil
}

// ListIssues reads the defect's tracker issue links.
func (c *apiClientHTTP) ListIssues(ctx context.Context, project, id string) ([]issueLink, error) {
	path := fmt.Sprintf("/api/v1/projects/%s/defects/%s/issues", url.PathEscape(project), url.PathEscape(id))
	var res struct {
		Data struct {
			Issues []issueLink `json:"issues"`
		} `json:"data"`
	}
	if err := c.getJSON(ctx, path, &res); err != nil {
		return nil, err
	}
	return res.Data.Issues, nil
}

// Transition applies one defect state hop with the evidence note.
func (c *apiClientHTTP) Transition(ctx context.Context, project, id, to, note string) error {
	path := fmt.Sprintf("/api/v1/projects/%s/defects/%s/transition", url.PathEscape(project), url.PathEscape(id))
	return c.postJSON(ctx, path, map[string]string{"to": to, "note": note}, nil)
}
