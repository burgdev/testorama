package tracker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/netguard"
)

// ghStub is a GitHub-shaped stub: it records requests and answers with
// minimal-but-correct payloads.
type ghStub struct {
	mu       sync.Mutex
	creates  []map[string]any
	comments map[string][]string
	states   map[string]string
	auth     []string
	nextNum  int
	failWith int
	hits     []time.Time // arrival timestamps (pacing assertions)
}

func newGHStub() *ghStub {
	return &ghStub{comments: map[string][]string{}, states: map[string]string{}, nextNum: 41}
}

func (g *ghStub) handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		g.mu.Lock()
		defer g.mu.Unlock()
		g.hits = append(g.hits, time.Now())
		if g.failWith != 0 {
			w.WriteHeader(g.failWith)
			_, _ = w.Write([]byte(`{"message":"stub boom"}`))
			return
		}
		g.auth = append(g.auth, r.Header.Get("Authorization"))
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		switch {
		case r.Method == "POST" && r.URL.Path == "/repos/org/repo/issues":
			g.creates = append(g.creates, body)
			g.nextNum++
			num := g.nextNum
			g.states[fmt.Sprintf("%d", num)] = "open"
			_ = json.NewEncoder(w).Encode(map[string]any{"number": num,
				"html_url": fmt.Sprintf("https://stub.example/org/repo/issues/%d", num)})
		case r.Method == "POST" && len(r.URL.Path) > len("/repos/org/repo/issues/") &&
			r.URL.Path[len(r.URL.Path)-len("/comments"):] == "/comments":
			key := r.URL.Path[len("/repos/org/repo/issues/") : len(r.URL.Path)-len("/comments")]
			g.comments[key] = append(g.comments[key], body["body"].(string))
			w.WriteHeader(201)
		case r.Method == "PATCH":
			key := r.URL.Path[len("/repos/org/repo/issues/"):]
			g.states[key] = body["state"].(string)
			_ = json.NewEncoder(w).Encode(map[string]any{"number": key, "state": body["state"]})
		default:
			w.WriteHeader(404)
		}
	})
}

// lastHits returns the n most recent arrival timestamps.
func (g *ghStub) lastHits(n int) []time.Time {
	g.mu.Lock()
	defer g.mu.Unlock()
	if len(g.hits) < n {
		return nil
	}
	out := make([]time.Time, n)
	copy(out, g.hits[len(g.hits)-n:])
	return out
}

// hitCount reports how many requests the stub has served.
func (g *ghStub) hitCount() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return len(g.hits)
}

func TestGitHubClientCreateCommentClose(t *testing.T) {
	t.Parallel()
	stub := newGHStub()
	ts := httptest.NewServer(stub.handler())
	t.Cleanup(ts.Close)

	def := Def{Name: "gh", Type: TypeGitHub, BaseURL: ts.URL, Repo: "org/repo",
		Token: "tok", Labels: []string{"testorama"}, TimeoutMS: 2000, RatePerMin: 6000}
	def.ApplyDefaults()
	c := NewClient(def, netguard.Options{AllowHosts: []string{"127.0.0.1"}})

	key, url, err := c.CreateIssue(context.Background(), "[product] boom", "body text", def.Labels)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if key != "42" || url != "https://stub.example/org/repo/issues/42" {
		t.Fatalf("key/url: %s %s", key, url)
	}
	if stub.auth[0] != "Bearer tok" {
		t.Fatalf("auth header: %s", stub.auth[0])
	}
	if stub.creates[0]["title"] != "[product] boom" || stub.creates[0]["body"] != "body text" {
		t.Fatalf("create payload: %v", stub.creates[0])
	}
	if stub.creates[0]["labels"].([]any)[0] != "testorama" {
		t.Fatalf("labels: %v", stub.creates[0]["labels"])
	}

	if err := c.Comment(context.Background(), key, "defect moved"); err != nil {
		t.Fatalf("comment: %v", err)
	}
	if stub.comments["42"][0] != "defect moved" {
		t.Fatalf("comment recorded: %v", stub.comments)
	}
	if err := c.SetState(context.Background(), key, "closed"); err != nil {
		t.Fatalf("close: %v", err)
	}
	if stub.states["42"] != "closed" {
		t.Fatalf("state: %v", stub.states)
	}
	// Anything not "open" closes (github state vocabulary).
	if err := c.SetState(context.Background(), key, "done-variant"); err != nil {
		t.Fatalf("close variant: %v", err)
	}
	if stub.states["42"] != "closed" {
		t.Fatalf("state variant: %v", stub.states)
	}
}

func TestJiraClientCreateCommentTransition(t *testing.T) {
	t.Parallel()
	var mu sync.Mutex
	var created map[string]any
	comments := map[string][]string{}
	state := ""
	var auth []string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		auth = append(auth, r.Header.Get("Authorization"))
		var body map[string]any
		if r.Body != nil {
			_ = json.NewDecoder(r.Body).Decode(&body)
		}
		switch {
		case r.Method == "POST" && r.URL.Path == "/rest/api/2/issue":
			created = body
			_ = json.NewEncoder(w).Encode(map[string]any{"key": "QA-7", "id": "10001"})
		case r.Method == "POST" && r.URL.Path == "/rest/api/2/issue/QA-7/comment":
			comments["QA-7"] = append(comments["QA-7"], body["body"].(string))
			w.WriteHeader(201)
		case r.Method == "GET" && r.URL.Path == "/rest/api/2/issue/QA-7/transitions":
			_ = json.NewEncoder(w).Encode(map[string]any{"transitions": []map[string]any{
				{"id": "11", "name": "Start Progress", "to": map[string]any{"name": "In Progress"}},
				{"id": "31", "name": "Done", "to": map[string]any{"name": "Done"}},
			}})
		case r.Method == "POST" && r.URL.Path == "/rest/api/2/issue/QA-7/transitions":
			if body["id"] != "31" {
				w.WriteHeader(400)
				_, _ = w.Write([]byte(`{"errorMessages":["wrong transition"]}`))
				return
			}
			state = "Done"
			w.WriteHeader(204)
		default:
			w.WriteHeader(404)
		}
	}))
	t.Cleanup(ts.Close)

	def := Def{Name: "jira", Type: TypeJira, BaseURL: ts.URL, Project: "QA",
		Token: "jtok", TimeoutMS: 2000, RatePerMin: 6000}
	def.ApplyDefaults()
	c := NewClient(def, netguard.Options{AllowHosts: []string{"127.0.0.1"}})

	key, url, err := c.CreateIssue(context.Background(), "sum", "desc", nil)
	if err != nil || key != "QA-7" || url != ts.URL+"/browse/QA-7" {
		t.Fatalf("create: %s %s %v", key, url, err)
	}
	fields := created["fields"].(map[string]any)
	if fields["project"].(map[string]any)["key"] != "QA" || fields["summary"] != "sum" || fields["description"] != "desc" {
		t.Fatalf("create fields: %v", fields)
	}
	if err := c.Comment(context.Background(), key, "note"); err != nil {
		t.Fatalf("comment: %v", err)
	}
	if err := c.SetState(context.Background(), key, "done"); err != nil { // case-insensitive match
		t.Fatalf("transition: %v", err)
	}
	if state != "Done" {
		t.Fatalf("state: %s", state)
	}
	if err := c.SetState(context.Background(), key, "Nonexistent"); err == nil {
		t.Fatal("unmatched transition must fail visibly")
	}
}

func TestClientCallErrorSurfacesStatus(t *testing.T) {
	t.Parallel()
	stub := newGHStub()
	stub.failWith = 502
	ts := httptest.NewServer(stub.handler())
	t.Cleanup(ts.Close)
	def := Def{Name: "gh", Type: TypeGitHub, BaseURL: ts.URL, Repo: "org/repo",
		Token: "t", TimeoutMS: 2000, RatePerMin: 6000}
	def.ApplyDefaults()
	_, _, err := NewClient(def, netguard.Options{AllowHosts: []string{"127.0.0.1"}}).CreateIssue(context.Background(), "t", "b", nil)
	callErr := &CallError{}
	if ok := errors.As(err, &callErr); !ok { // CreateIssue answers the typed error bare
		t.Fatalf("want CallError, got %v", err)
	}
	if callErr.Status != 502 {
		t.Fatalf("status: %d", callErr.Status)
	}
}

func TestClientTimeoutPerCall(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(300 * time.Millisecond)
		_, _ = w.Write([]byte(`{}`))
	}))
	t.Cleanup(ts.Close)
	def := Def{Name: "gh", Type: TypeGitHub, BaseURL: ts.URL, Repo: "org/repo",
		TimeoutMS: 40, RatePerMin: 6000}
	def.ApplyDefaults()
	_, _, err := NewClient(def, netguard.Options{AllowHosts: []string{"127.0.0.1"}}).CreateIssue(context.Background(), "t", "b", nil)
	if err == nil {
		t.Fatal("slow tracker must time out")
	}
}

func TestClientRateLimitPacesCalls(t *testing.T) {
	t.Parallel()
	stub := newGHStub()
	ts := httptest.NewServer(stub.handler())
	t.Cleanup(ts.Close)
	// 6000/min → one call per 10ms; two calls must span ≥ 8ms.
	def := Def{Name: "gh", Type: TypeGitHub, BaseURL: ts.URL, Repo: "org/repo",
		TimeoutMS: 2000, RatePerMin: 6000}
	def.ApplyDefaults()
	c := NewClient(def, netguard.Options{AllowHosts: []string{"127.0.0.1"}})
	start := time.Now()
	if _, _, err := c.CreateIssue(context.Background(), "t1", "b", nil); err != nil {
		t.Fatal(err)
	}
	if err := c.Comment(context.Background(), "42", "n"); err != nil {
		t.Fatal(err)
	}
	if elapsed := time.Since(start); elapsed < 8*time.Millisecond {
		t.Fatalf("rate limiter not pacing: %s", elapsed)
	}
}

// TestClientDefaultRefusesPrivateBaseURL (fix-b4-musts B4-02, the
// flipped law): the DEFAULT lane routes through the SSRF netguard — an
// httptest server is a LOOPBACK destination, so the default client
// refuses before any connection and the stub sees zero requests; the
// refusal names the operator allowlist key. The ALLOWLISTED lane (the
// on-prem Jira Data Center shape) dials the same stub fine: the
// operator's explicit config choice, never a tenant's.
func TestClientDefaultRefusesPrivateBaseURL(t *testing.T) {
	t.Parallel()
	stub := newGHStub()
	ts := httptest.NewServer(stub.handler())
	t.Cleanup(ts.Close)

	def := Def{Name: "gh", Type: TypeGitHub, BaseURL: ts.URL, Repo: "org/repo",
		TimeoutMS: 2000, RatePerMin: 6000}
	def.ApplyDefaults()

	// Default: refused, zero connections, the error names the knob.
	_, _, err := NewClient(def, netguard.Options{}).CreateIssue(context.Background(), "t", "b", nil)
	if err == nil {
		t.Fatal("default lane must refuse a loopback base_url")
	}
	if !netguard.Refused(err) || !strings.Contains(err.Error(), "private") {
		t.Fatalf("want a netguard private refusal, got: %v", err)
	}
	if !strings.Contains(err.Error(), "allow_private_hosts") {
		t.Fatalf("the refusal must name the operator allowlist key: %v", err)
	}
	if n := stub.hitCount(); n != 0 {
		t.Fatalf("default lane reached the stub %d times — the guard must refuse pre-dial", n)
	}

	// Operator allowlist: the same loopback base_url is admitted (the
	// Jira DC arm — TestTrackerAllowlistedPrivateHostStillWorks carries
	// the full Jira-shape pin).
	if _, _, err := NewClient(def, netguard.Options{AllowHosts: []string{"127.0.0.1"}}).CreateIssue(context.Background(), "t", "b", nil); err != nil {
		t.Fatalf("allowlisted lane must dial the private target: %v", err)
	}
	if n := stub.hitCount(); n != 1 {
		t.Fatalf("allowlisted lane: want exactly 1 stub hit, got %d", n)
	}
}
