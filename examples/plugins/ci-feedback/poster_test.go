package main

// poster_test.go — the CI wire shapes against a real HTTP stub: paths,
// headers (tokens ONLY in headers), bodies (check-run + status JSON),
// the existence-probe matching, and the error classification matrix
// (401 terminal, 404 terminal, 422 terminal, 500 transport, 429
// transport, GitHub's rate-limited 403 → transport).

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

// stubCI records every request (method, path, auth header, body).
type stubCI struct {
	mu            sync.Mutex
	requests      []stubReq
	failPostWith  int    // non-zero: POSTs answer this status
	withRateMsg   bool   // a 403 carries the documented rate-limit marker
	retryAfter    string // failed POSTs carry this Retry-After header
	rateRemaining string // failed POSTs carry this X-RateLimit-Remaining header
}

type stubReq struct {
	Method string
	Path   string
	Auth   string // the Authorization or PRIVATE-TOKEN header value
	Body   string
}

func (s *stubCI) handle(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	body := make([]byte, r.ContentLength)
	_, _ = r.Body.Read(body)
	auth := r.Header.Get("Authorization")
	if auth == "" {
		auth = r.Header.Get("PRIVATE-TOKEN")
	}
	s.requests = append(s.requests, stubReq{r.Method, r.URL.EscapedPath() + "?" + r.URL.RawQuery, auth, string(body)})
	if r.Method == http.MethodPost && s.failPostWith != 0 {
		if s.retryAfter != "" {
			w.Header().Set("Retry-After", s.retryAfter)
		}
		if s.rateRemaining != "" {
			w.Header().Set("X-RateLimit-Remaining", s.rateRemaining)
		}
		w.WriteHeader(s.failPostWith)
		if s.failPostWith == 403 && s.withRateMsg {
			_ = json.NewEncoder(w).Encode(map[string]any{"message": "API rate limit exceeded"})
		} else {
			_ = json.NewEncoder(w).Encode(map[string]any{"message": "nope"})
		}
		return
	}
	switch {
	case strings.HasSuffix(r.URL.Path, "/check-runs") && r.Method == http.MethodGet:
		_ = json.NewEncoder(w).Encode(map[string]any{
			"total_count": 1,
			"check_runs":  []map[string]any{{"external_id": "testorama:run-1"}},
		})
	case strings.HasSuffix(r.URL.Path, "/check-runs") && r.Method == http.MethodPost:
		w.WriteHeader(201)
		_ = json.NewEncoder(w).Encode(map[string]any{"id": 123})
	case strings.Contains(r.URL.Path, "/statuses") && r.Method == http.MethodGet:
		_ = json.NewEncoder(w).Encode([]map[string]any{{"name": "testorama"}})
	case strings.Contains(r.URL.Path, "/statuses") && r.Method == http.MethodPost:
		_ = json.NewEncoder(w).Encode(map[string]any{"id": 7})
	default:
		w.WriteHeader(404)
	}
}

func newStubCI(t *testing.T) (*stubCI, *posterHTTP) {
	t.Helper()
	s := &stubCI{}
	ts := httptest.NewServer(http.HandlerFunc(s.handle))
	t.Cleanup(ts.Close)
	cfg := &settings{GitHubAPIURL: ts.URL, GitHubToken: "ghs_secret",
		GitLabAPIURL: ts.URL, GitLabToken: "glpat_secret"}
	return s, newPoster(cfg)
}

func TestPosterGitHubWire(t *testing.T) {
	s, p := newStubCI(t)
	ctx := context.Background()

	exists, err := p.GitHubCheckRunExists(ctx, "acme/pay-roll", validSHA(), "testorama", "testorama:run-1")
	if err != nil || !exists {
		t.Fatalf("probe = %v %v", exists, err)
	}
	// Path shape: owner and repo each escaped, check_name filter, the
	// full sha; token ONLY in the bearer header, never in the path.
	req := s.requests[0]
	if req.Path != fmt.Sprintf("/repos/acme/pay-roll/commits/%s/check-runs?check_name=testorama&per_page=100", validSHA()) {
		t.Fatalf("probe path = %s", req.Path)
	}
	if req.Auth != "Bearer ghs_secret" {
		t.Fatalf("auth = %q", req.Auth)
	}

	cr := githubCheckRun{Name: "testorama", HeadSHA: validSHA(), Status: "completed",
		Conclusion: "failure", ExternalID: "testorama:run-1"}
	if err := p.CreateGitHubCheckRun(ctx, "acme/payroll", cr); err != nil {
		t.Fatal(err)
	}
	last := s.requests[len(s.requests)-1]
	if !strings.HasSuffix(last.Path, "?") && !strings.HasSuffix(last.Path, "/repos/acme/payroll/check-runs") {
		t.Fatalf("create path = %s", last.Path)
	}
	var got githubCheckRun
	if err := json.Unmarshal([]byte(last.Body), &got); err != nil {
		t.Fatalf("body: %v: %s", err, last.Body)
	}
	if got.Name != "testorama" || got.Status != "completed" || got.Conclusion != "failure" {
		t.Fatalf("check run body = %s", last.Body)
	}
}

func TestPosterGitLabWire(t *testing.T) {
	s, p := newStubCI(t)
	ctx := context.Background()

	exists, err := p.GitLabStatusExists(ctx, "acme/group/pay-roll", validSHA(), "testorama")
	if err != nil || !exists {
		t.Fatalf("probe = %v %v", exists, err)
	}
	req := s.requests[0]
	// The full path is URL-encoded (GitLab's nested-path convention),
	// and the token rides the PRIVATE-TOKEN header.
	if !strings.Contains(req.Path, "/projects/acme%2Fgroup%2Fpay-roll/repository/commits/") {
		t.Fatalf("probe path = %s", req.Path)
	}
	if req.Auth != "glpat_secret" {
		t.Fatalf("auth = %q", req.Auth)
	}

	st := gitlabCommitStatus{State: "failed", Name: "testorama", TargetURL: "http://l"}
	if err := p.CreateGitLabStatus(ctx, "acme/payroll", validSHA(), st); err != nil {
		t.Fatal(err)
	}
	last := s.requests[len(s.requests)-1]
	if !strings.Contains(last.Path, "/projects/acme%2Fpayroll/statuses/") {
		t.Fatalf("create path = %s", last.Path)
	}
	var got gitlabCommitStatus
	if err := json.Unmarshal([]byte(last.Body), &got); err != nil || got.State != "failed" {
		t.Fatalf("status body: %v: %s", err, last.Body)
	}
}

func TestPosterErrorClassification(t *testing.T) {
	for _, tc := range []struct {
		code     int
		terminal bool
	}{
		{401, true}, {403, true}, {404, true}, {422, true},
		{429, false}, {500, false}, {502, false}, {503, false},
	} {
		s := &stubCI{failPostWith: tc.code}
		ts := httptest.NewServer(http.HandlerFunc(s.handle))
		cfg := &settings{GitHubAPIURL: ts.URL, GitHubToken: "t", GitLabAPIURL: ts.URL, GitLabToken: "t"}
		p := newPoster(cfg)
		err := p.CreateGitHubCheckRun(context.Background(), "a/b",
			githubCheckRun{Name: "n", HeadSHA: validSHA()})
		if err == nil {
			ts.Close()
			t.Fatalf("%d: no error", tc.code)
		}
		if got := terminalErr(err); got != tc.terminal {
			t.Fatalf("%d: terminal=%v (err %v)", tc.code, got, err)
		}
		ts.Close()
	}
	// GitHub's primary rate limit answers 403 with the documented
	// message — reclassified transport, never a permanent refusal.
	s := &stubCI{failPostWith: 403, withRateMsg: true}
	ts := httptest.NewServer(http.HandlerFunc(s.handle))
	defer ts.Close()
	p := newPoster(&settings{GitHubAPIURL: ts.URL, GitHubToken: "t",
		GitLabAPIURL: ts.URL, GitLabToken: "t"})
	err := p.CreateGitHubCheckRun(context.Background(), "a/b", githubCheckRun{Name: "n", HeadSHA: validSHA()})
	if err == nil || terminalErr(err) {
		t.Fatalf("rate-limited 403 must be transport: %v", err)
	}
	if !strings.Contains(err.Error(), "rate limit") {
		t.Fatalf("rate-limited 403 lost its marker: %v", err)
	}
	// Network failure is transport.
	p = newPoster(&settings{GitHubAPIURL: "http://127.0.0.1:1", GitHubToken: "t",
		GitLabAPIURL: "http://127.0.0.1:1", GitLabToken: "t"})
	if err := p.CreateGitHubCheckRun(context.Background(), "a/b", githubCheckRun{Name: "n", HeadSHA: validSHA()}); terminalErr(err) {
		t.Fatalf("network failure classified terminal: %v", err)
	}
}

// TestTerminalErrSeesWrappedAPIError pins the errors.As: the *apiError
// reaches the ack decision through a wrap, terminal or transport by
// its status alone, whatever layer wrapped it.
func TestTerminalErrSeesWrappedAPIError(t *testing.T) {
	if !terminalErr(fmt.Errorf("post: %w", &apiError{Status: http.StatusNotFound})) {
		t.Fatal("a wrapped 404 must read terminal")
	}
	if terminalErr(fmt.Errorf("post: %w", &apiError{Status: http.StatusServiceUnavailable})) {
		t.Fatal("a wrapped 503 must read transport")
	}
}

// --- Link pagination on the existence probes ---------------------------------------

// TestParseNextLink pins the Link-header extraction (RFC 8288 shapes
// as GitHub and GitLab emit them: quoted and unquoted rel, next among
// other relations, none).
func TestParseNextLink(t *testing.T) {
	cases := []struct {
		h    string
		want string
	}{
		{`<http://x.test/p?page=2>; rel="next", <http://x.test/p?page=9>; rel="last"`, "http://x.test/p?page=2"},
		{`<http://x.test/p?page=9>; rel="last", <http://x.test/p?page=2>; rel="next"`, "http://x.test/p?page=2"},
		{`<http://x.test/p?page=2>; rel=next`, "http://x.test/p?page=2"},
		{`<http://x.test/p?page=2>; rel="last"`, ""},
		{`rel="next"`, ""}, // no <...> target
		{"", ""},
	}
	for _, c := range cases {
		if got := parseNextLink(c.h); got != c.want {
			t.Errorf("parseNextLink(%q) = %q, want %q", c.h, got, c.want)
		}
	}
}

// TestPosterProbeFollowsPagination pins the fix for the first-page-only
// probe: with >100 same-name entries on a commit, the entry can sit on
// page 2 — the probe must follow the Link header and find it, or a
// crash-recovery replay would double-post. Both surfaces.
func TestPosterProbeFollowsPagination(t *testing.T) {
	ctx := context.Background()
	t.Run("github check runs", func(t *testing.T) {
		var mu sync.Mutex
		gets := 0
		var ts *httptest.Server
		ts = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			mu.Lock()
			gets++
			mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			if r.URL.Query().Get("page") == "2" {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"total_count": 101,
					"check_runs":  []map[string]any{{"external_id": "testorama:run-42"}},
				})
				return
			}
			others := make([]map[string]any, 100)
			for i := range others {
				others[i] = map[string]any{"external_id": fmt.Sprintf("testorama:other-%d", i)}
			}
			w.Header().Set("Link", fmt.Sprintf(`<%s%s&page=2>; rel="next"`, ts.URL, r.URL.RequestURI()))
			_ = json.NewEncoder(w).Encode(map[string]any{"total_count": 101, "check_runs": others})
		}))
		defer ts.Close()
		p := newPoster(&settings{GitHubAPIURL: ts.URL, GitHubToken: "t"})
		exists, err := p.GitHubCheckRunExists(ctx, "acme/payroll", validSHA(), "testorama", "testorama:run-42")
		if err != nil || !exists {
			t.Fatalf("probe = %v %v — page-2 entry must be found", exists, err)
		}
		mu.Lock()
		defer mu.Unlock()
		if gets != 2 {
			t.Fatalf("probe issued %d GETs, want 2 (page 1 + followed next)", gets)
		}
	})
	t.Run("gitlab statuses", func(t *testing.T) {
		var mu sync.Mutex
		gets := 0
		var ts *httptest.Server
		ts = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			mu.Lock()
			gets++
			mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			if r.URL.Query().Get("page") == "2" {
				_ = json.NewEncoder(w).Encode([]map[string]any{{"name": "testorama/run-2"}})
				return
			}
			others := make([]map[string]any, 100)
			for i := range others {
				others[i] = map[string]any{"name": fmt.Sprintf("other-%d", i)}
			}
			w.Header().Set("Link", fmt.Sprintf(`<%s%s&page=2>; rel="next"`, ts.URL, r.URL.RequestURI()))
			_ = json.NewEncoder(w).Encode(others)
		}))
		defer ts.Close()
		p := newPoster(&settings{GitLabAPIURL: ts.URL, GitLabToken: "t"})
		exists, err := p.GitLabStatusExists(ctx, "acme/payroll", validSHA(), "testorama/run-2")
		if err != nil || !exists {
			t.Fatalf("probe = %v %v — page-2 entry must be found", exists, err)
		}
		mu.Lock()
		defer mu.Unlock()
		if gets != 2 {
			t.Fatalf("probe issued %d GETs, want 2", gets)
		}
	})
}

// TestPosterProbePaginationBound pins the documented residual: an
// entry beyond maxProbePages pages of same-name entries answers
// not-found (the loud bound — disclosed, never silent).
func TestPosterProbePaginationBound(t *testing.T) {
	var mu sync.Mutex
	gets := 0
	var ts *httptest.Server
	ts = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		gets++
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Link", fmt.Sprintf(`<%s%s&page=999>; rel="next"`, ts.URL, r.URL.RequestURI()))
		_ = json.NewEncoder(w).Encode([]map[string]any{{"name": "other"}})
	}))
	defer ts.Close()
	p := newPoster(&settings{GitLabAPIURL: ts.URL, GitLabToken: "t"})
	exists, err := p.GitLabStatusExists(context.Background(), "acme/payroll", validSHA(), "testorama/run-x")
	if err != nil || exists {
		t.Fatalf("beyond-bound probe = %v %v, want false nil", exists, err)
	}
	mu.Lock()
	defer mu.Unlock()
	if gets != maxProbePages {
		t.Fatalf("probe issued %d GETs, want the %d-page bound", gets, maxProbePages)
	}
}

// TestPosterProbeForeignNextLinkIgnored pins the SSRF guard: a next
// link pointing off the configured CI host is NOT followed (the token
// must never travel to a host the operator did not configure).
func TestPosterProbeForeignNextLinkIgnored(t *testing.T) {
	var evilGets int32
	evil := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&evilGets, 1)
		_ = json.NewEncoder(w).Encode([]map[string]any{})
	}))
	defer evil.Close()
	var mu sync.Mutex
	gets := 0
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		gets++
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Link", fmt.Sprintf(`<%s/steal?page=2>; rel="next"`, evil.URL))
		_ = json.NewEncoder(w).Encode([]map[string]any{{"name": "other"}})
	}))
	defer ts.Close()
	p := newPoster(&settings{GitLabAPIURL: ts.URL, GitLabToken: "secret"})
	exists, err := p.GitLabStatusExists(context.Background(), "acme/payroll", validSHA(), "testorama/run-x")
	if err != nil || exists {
		t.Fatalf("foreign-link probe = %v %v, want false nil", exists, err)
	}
	mu.Lock()
	if gets != 1 {
		t.Fatalf("probe issued %d GETs, want 1 (next not followed)", gets)
	}
	mu.Unlock()
	if n := atomic.LoadInt32(&evilGets); n != 0 {
		t.Fatalf("the foreign host was called %d times — the token must never leave the configured CI host", n)
	}
}

// TestPosterThrottleHintsFoldIntoHeldError pins the 403-heuristic
// fix: the server's own backoff guidance (Retry-After, the remaining
// counter) rides IN the held error the router audits — the ~2s
// redeliveries stay the router's, but the evidence stops being
// dropped with the response headers.
func TestPosterThrottleHintsFoldIntoHeldError(t *testing.T) {
	// GitHub's rate-limited 403: message marker + both headers.
	s := &stubCI{failPostWith: 403, withRateMsg: true, retryAfter: "57", rateRemaining: "0"}
	ts := httptest.NewServer(http.HandlerFunc(s.handle))
	defer ts.Close()
	p := newPoster(&settings{GitHubAPIURL: ts.URL, GitHubToken: "t"})
	err := p.CreateGitHubCheckRun(context.Background(), "a/b", githubCheckRun{Name: "n", HeadSHA: validSHA()})
	if err == nil || terminalErr(err) {
		t.Fatalf("rate-limited 403 must be transport: %v", err)
	}
	for _, want := range []string{"rate limit", "retry-after 57", "rate-limit-remaining 0"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("held error missing %q: %v", want, err)
		}
	}
	// A 429 carries the same guidance fold (GitLab's spelling).
	s2 := &stubCI{failPostWith: 429, retryAfter: "30"}
	ts2 := httptest.NewServer(http.HandlerFunc(s2.handle))
	defer ts2.Close()
	p2 := newPoster(&settings{GitLabAPIURL: ts2.URL, GitLabToken: "t"})
	err = p2.CreateGitLabStatus(context.Background(), "a/b", validSHA(), gitlabCommitStatus{State: "failed"})
	if err == nil || terminalErr(err) {
		t.Fatalf("429 must be transport: %v", err)
	}
	if !strings.Contains(err.Error(), "retry-after 30") {
		t.Fatalf("429 held error lost the guidance: %v", err)
	}
	// No headers sent → no hint suffix: the message stays the API's own.
	s3 := &stubCI{failPostWith: 429}
	ts3 := httptest.NewServer(http.HandlerFunc(s3.handle))
	defer ts3.Close()
	p3 := newPoster(&settings{GitLabAPIURL: ts3.URL, GitLabToken: "t"})
	err = p3.CreateGitLabStatus(context.Background(), "a/b", validSHA(), gitlabCommitStatus{State: "failed"})
	if err == nil || strings.Contains(err.Error(), "retry-after") {
		t.Fatalf("hint invented without headers: %v", err)
	}
}

func TestISOTimeAndTruncation(t *testing.T) {
	if got := isoTime(1730000000000); got != "2024-10-27T03:33:20Z" {
		t.Fatalf("isoTime = %s", got)
	}
	if got := isoTime(0); got != "" {
		t.Fatalf("isoTime(0) = %s", got)
	}
	d := truncateDescription(strings.Repeat("a", 300))
	if len(d) != maxGitLabDescription { // 255 bytes, ellipsis included
		t.Fatalf("truncated length = %d", len(d))
	}
	if !strings.HasSuffix(d, "…") {
		t.Fatalf("truncation lost the ellipsis: %q", d[len(d)-10:])
	}
}
