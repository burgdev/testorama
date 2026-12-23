// Integration tests for the project repository pair (openspec
// add-project-git-link): the PUT/DELETE round trip through the API with
// the audit rows (P1, P4), the named refusals' server legs, one per
// family (P2), the absent/404 laws (P3), the no-outbound law (P12: the
// probe's listener counts CONNECTIONS at its Accept, a dial that sends
// nothing included) and the detail's ETag law standing over the built
// links (P14).
package server_test

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// putRepo PUTs the pair body (any shape — the refusals send raw maps too).
func putRepo(t *testing.T, e *env, project string, body any) (int, map[string]any) {
	t.Helper()
	return putJSON(t, e, "/api/v1/projects/"+project+"/repo", body)
}

// repoAuditCount counts the audit rows for one repo action on the project.
func repoAuditCount(t *testing.T, e *env, action, project string) int {
	t.Helper()
	var n int
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM audit_log WHERE action = ? AND target = ?`,
		action, "project:"+project).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// storedRepo reads the pair columns straight off the row (the write's
// ground truth, independent of the API surface).
func storedRepo(t *testing.T, e *env, project string) (string, string) {
	t.Helper()
	var url, prov string
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT repo_url, repo_provider FROM projects WHERE id = ?`, project).Scan(&url, &prov); err != nil {
		t.Fatal(err)
	}
	return url, prov
}

// TestRepoRoundTripE2E is P1: the owner's shape normalizes on PUT, the
// project read carries the pair, the audit row lands once, and the same
// value again answers 200 and writes nothing.
func TestRepoRoundTripE2E(t *testing.T) {
	e := newEnv(t, nil)
	seedTestRun(t, e, "acme", "repo-1", true) // acme exists, real

	st, body := putRepo(t, e, "acme", map[string]string{
		"url": "https://Git.Example.com/team/tool.git/", "provider": "gitlab",
	})
	if st != 200 {
		t.Fatalf("repo put: %d %v", st, body)
	}
	data := dataMap(t, body)
	if data["url"] != "https://git.example.com/team/tool" || data["provider"] != "gitlab" {
		t.Fatalf("stored pair = %v (M1a: stored unnormalized)", data)
	}

	// The project read carries it (M1b: the read omits repo).
	st, _, body = getJSON(t, e, "/api/v1/projects/acme")
	if st != 200 {
		t.Fatalf("project get: %d %v", st, body)
	}
	repoData, ok := dataMap(t, body)["repo"].(map[string]any)
	if !ok {
		t.Fatalf("project read carries no repo: %v", body)
	}
	if repoData["url"] != "https://git.example.com/team/tool" || repoData["provider"] != "gitlab" {
		t.Fatalf("read pair = %v", repoData)
	}

	// The audit row, exactly once.
	if n := repoAuditCount(t, e, "project.repo.set", "acme"); n != 1 {
		t.Fatalf("project.repo.set rows = %d, want 1 (M1c)", n)
	}

	// The stored value again: 200, no write, no audit row.
	st, body = putRepo(t, e, "acme", map[string]string{
		"url": "https://git.example.com/team/tool", "provider": "gitlab",
	})
	if st != 200 {
		t.Fatalf("no-op put: %d %v", st, body)
	}
	if n := repoAuditCount(t, e, "project.repo.set", "acme"); n != 1 {
		t.Fatalf("the no-op wrote an audit row (M1c): %d", n)
	}
	url, prov := storedRepo(t, e, "acme")
	if url != "https://git.example.com/team/tool" || prov != "gitlab" {
		t.Fatalf("the no-op rewrote the row: (%q, %q)", url, prov)
	}
}

// TestRepoRefusalFamiliesE2E is P2's server legs — one refusal per
// family, each answering 400 under its code with THAT message, nothing
// written and no audit row. The full R1 to R13 table lives in
// internal/repo's own tests; these legs pin the API answer.
func TestRepoRefusalFamiliesE2E(t *testing.T) {
	e := newEnv(t, nil)
	seedTestRun(t, e, "acme", "repo-2", true)

	tests := []struct {
		name    string
		body    any
		code    string
		message string
	}{
		{"R0 empty object", map[string]any{}, "bad-repo-body",
			`The body needs a repository: {"url": "https://…", "provider": "gitlab"}.`},
		{"R1 half pair", map[string]any{"provider": "gitlab"}, "bad-repo",
			`Set the repository address and the provider together; to remove both, use DELETE.`},
		{"R2 the remote form", map[string]string{"url": "git@host:team/tool.git", "provider": "gitlab"}, "bad-repo",
			`The repository address must be a full web address starting with http:// or https://.`},
		{"R3 javascript", map[string]string{"url": "javascript:alert(1)", "provider": "gitlab"}, "bad-repo",
			`The repository address must use http or https; the scheme "javascript" is not allowed.`},
		{"R5 userinfo", map[string]string{"url": "https://user:pw@host/o/r", "provider": "gitlab"}, "bad-repo", //nolint:gosec // G101: the hostile input the R5 refusal must answer 400 on — a fixture, not a credential (fix-lint-gosec, R-LG-9)
			`The repository address must not carry a user name or a password; remove the "user:password@" part.`},
		{"R6 query", map[string]string{"url": "https://host/o/r?x=1", "provider": "gitlab"}, "bad-repo",
			`The repository address must not carry a query string; remove everything from "?" on.`},
		{"R7 fragment", map[string]string{"url": "https://host/o/r#f", "provider": "gitlab"}, "bad-repo",
			`The repository address must not carry a "#" fragment.`},
		{"R8 no path", map[string]string{"url": "https://gitlab.com", "provider": "gitlab"}, "bad-repo",
			`The repository address names no repository: it needs the path after the host, like https://gitlab.com/group/project.`},
		{"R9 dotdot", map[string]string{"url": "https://host/a/../r", "provider": "gitlab"}, "bad-repo",
			`The repository address's path has an empty segment, a "." or ".." segment, a backslash, a space or a control character.`},
		{"R10 space inside", map[string]string{"url": "https://host /o/r", "provider": "gitlab"}, "bad-repo",
			`The repository address contains whitespace or a control character.`},
		{"R11 too long", map[string]string{"url": "https://host/o/" + strings.Repeat("x", 2048), "provider": "gitlab"}, "bad-repo",
			`The repository address is longer than 2048 characters.`},
		{"R12 provider", map[string]string{"url": "https://host/o/r", "provider": "sourcehut"}, "bad-repo",
			`The provider must be "gitlab" or "github".`},
		{"R13 known host", map[string]string{"url": "https://github.com/o/r", "provider": "gitlab"}, "bad-repo",
			`The host "github.com" is GitHub's; the provider must be "github".`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			st, body := putRepo(t, e, "acme", tt.body)
			if st != 400 {
				t.Fatalf("status = %d, want 400: %v", st, body)
			}
			// The house error envelope is flat: {error, message, status}.
			if body["error"] != tt.code {
				t.Errorf("code = %v, want %s", body["error"], tt.code)
			}
			if body["message"] != tt.message {
				t.Errorf("message = %q, want %q", body["message"], tt.message)
			}
		})
	}
	// Nothing was written by any of them (the round trip's own PUT never
	// ran in this test): no pair, no audit rows.
	if url, _ := storedRepo(t, e, "acme"); url != "" {
		t.Fatalf("a refusal wrote an address: %q", url)
	}
	if n := repoAuditCount(t, e, "project.repo.set", "acme"); n != 0 {
		t.Fatalf("refusals wrote %d audit rows", n)
	}
}

// TestRepoAbsentAndVirtualE2E is P3: a project without a repository reads
// repo ABSENT (never null); a virtual project's id answers the project
// read's 404 on both routes.
func TestRepoAbsentAndVirtualE2E(t *testing.T) {
	e := newEnv(t, nil)
	seedTestRun(t, e, "acme", "repo-3", true)

	st, _, body := getJSON(t, e, "/api/v1/projects/acme")
	if st != 200 {
		t.Fatalf("project get: %d %v", st, body)
	}
	if _, present := dataMap(t, body)["repo"]; present {
		t.Fatalf("repo present on a project without one (M3: the key present and null): %v", body)
	}

	// A virtual id: kind='virtual' on the projects row (the listing's
	// own shape); GetProject's law answers 404 for it on both routes.
	if _, err := e.dbh.Write.ExecContext(context.Background(),
		`INSERT INTO projects (id, name, kind, created_at) VALUES ('pro_virtual1', 'virtual one', 'virtual', 1)`); err != nil {
		t.Fatal(err)
	}
	st, body = putRepo(t, e, "pro_virtual1", map[string]string{"url": "https://host/o/r", "provider": "gitlab"})
	if st != 404 {
		t.Fatalf("virtual PUT = %d (M3b): %v", st, body)
	}
	st, body = deleteURL(t, e, "/api/v1/projects/pro_virtual1/repo")
	if st != 404 {
		t.Fatalf("virtual DELETE = %d (M3b): %v", st, body)
	}
	if st, body := putRepo(t, e, "pro_nosuch", map[string]string{"url": "https://host/o/r", "provider": "gitlab"}); st != 404 {
		t.Fatalf("unknown project PUT = %d: %v", st, body)
	}
}

// TestRepoClearE2E is P4: DELETE clears (204, the read goes absent, the
// audit row carries the pair that left); on none, 204 and no row.
func TestRepoClearE2E(t *testing.T) {
	e := newEnv(t, nil)
	seedTestRun(t, e, "acme", "repo-4", true)

	// On none: 204, no audit row.
	st, body := deleteURL(t, e, "/api/v1/projects/acme/repo")
	if st != 204 {
		t.Fatalf("clear on none = %d: %v", st, body)
	}
	if n := repoAuditCount(t, e, "project.repo.clear", "acme"); n != 0 {
		t.Fatalf("the no-op clear wrote an audit row (M4a): %d", n)
	}

	// Set, then clear.
	if st, body := putRepo(t, e, "acme", map[string]string{"url": "https://git.example.com/team/tool", "provider": "gitlab"}); st != 200 {
		t.Fatalf("put: %d %v", st, body)
	}
	st, body = deleteURL(t, e, "/api/v1/projects/acme/repo")
	if st != 204 {
		t.Fatalf("clear = %d: %v", st, body)
	}
	if url, _ := storedRepo(t, e, "acme"); url != "" {
		t.Fatalf("clear left the columns set (M4b): %q", url)
	}
	_, _, body = getJSON(t, e, "/api/v1/projects/acme")
	if _, present := dataMap(t, body)["repo"]; present {
		t.Fatalf("repo present after clear: %v", body)
	}
	if n := repoAuditCount(t, e, "project.repo.clear", "acme"); n != 1 {
		t.Fatalf("project.repo.clear rows = %d, want 1", n)
	}
	var before string
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT old_value FROM audit_log WHERE action = 'project.repo.clear' AND target = 'project:acme'`).Scan(&before); err != nil {
		t.Fatalf("audit before snapshot: %v", err)
	}
	if !strings.Contains(before, "https://git.example.com/team/tool") {
		t.Fatalf("the clear's before is not the pair that left: %q", before)
	}
}

// TestRepoNoOutboundE2E is P12: the address points at a listener that
// counts CONNECTIONS at its Accept (the package's countingListener: a
// dial that sends nothing is counted there, where an HTTP handler's
// counter never sees it); the PUT, the project read, a detail and a
// report status leave it at zero — the server refuses BY NAME and builds
// links from stored strings, it never contacts the repository host, by
// connection as by request. M12 is a probe in the route's handler.
func TestRepoNoOutboundE2E(t *testing.T) {
	e := newEnv(t, nil)
	id := seedTestRun(t, e, "acme", "repo-5", true)

	lst, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	// The count is written from the probe's accept goroutine and read from
	// the test's: the listener's own atomic carries it.
	counts := &countingListener{Listener: lst}
	probe := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(200)
	}))
	probe.Listener = counts
	probe.Start()
	t.Cleanup(probe.Close)
	// noContact reads the accepted count after a leg: a connection made on
	// any leg is caught by the first read after it, and the message names
	// that first leg (the count is cumulative).
	noContact := func(leg string) {
		t.Helper()
		if n := counts.accepted.Load(); n != 0 {
			t.Fatalf("the server reached the repository host: %d connection(s), first counted after the %s (M12: a probe)", n, leg)
		}
	}

	addr := "http://" + lst.Addr().String() + "/o/r"
	st, body := putRepo(t, e, "acme", map[string]string{"url": addr, "provider": "gitlab"})
	if st != 200 {
		t.Fatalf("put: %d %v", st, body)
	}
	noContact("PUT")
	if _, _, body := getJSON(t, e, "/api/v1/projects/acme"); body == nil {
		t.Fatal("project read failed")
	}
	noContact("project read")
	if st, _, _ := getJSON(t, e, "/api/v1/projects/acme/testruns/"+id); st != 200 {
		t.Fatal("detail failed")
	}
	noContact("detail")
	if st, _, _ := getJSON(t, e, "/api/v1/projects/acme/testruns/"+id+"/report"); st != 200 {
		t.Fatal("report status failed")
	}
	noContact("report status")
}

// TestRepoETagLawE2E is P14: the detail's links-caveat 304 law covers the
// built links too — with the pair set and a sha on the run the
// conditional GET answers 200 (fresh bytes carry the links); a run
// without values still 304s. M14 is a 304 over links.
func TestRepoETagLawE2E(t *testing.T) {
	e := newEnv(t, nil)
	fixture := allureFixture(t)
	files := map[string][]byte{}
	for k, v := range fixture {
		files[k] = v
	}
	files["environment.properties"] = []byte("git.commit=deadbeefdeadbeefdeadbeefdeadbeefdeadbeef\n")
	resp := uploadFiles(t, e, "/api/v1/projects/acme/uploads?live=1", files,
		map[string]string{"X-Testrun-Ref": "repo-6"})
	id, _ := resp["testrunId"].(string)
	if id == "" {
		t.Fatalf("no testRunId: %v", resp)
	}

	// No pair yet: the conditional GET (If-None-Match of the etag the
	// detail carries) answers 304.
	_, hdr, _ := getJSON(t, e, "/api/v1/projects/acme/testruns/"+id)
	etag := hdr.Get("ETag")
	if etag == "" {
		t.Fatal("detail missing ETag")
	}
	req, _ := http.NewRequest(http.MethodGet, e.ts.URL+"/api/v1/projects/acme/testruns/"+id, nil)
	req.Header.Set("If-None-Match", etag)
	if r, _ := e.do(t, req); r.StatusCode != http.StatusNotModified {
		t.Fatalf("without values: want 304, got %d", r.StatusCode)
	}

	// The pair set: the run now carries a commit link — the conditional
	// GET answers 200 (a 304 over links is M14).
	if st, body := putRepo(t, e, "acme", map[string]string{"url": "https://git.example.com/team/tool", "provider": "gitlab"}); st != 200 {
		t.Fatalf("put: %d %v", st, body)
	}
	req, _ = http.NewRequest(http.MethodGet, e.ts.URL+"/api/v1/projects/acme/testruns/"+id, nil)
	req.Header.Set("If-None-Match", etag)
	r, body := e.do(t, req)
	if r.StatusCode != http.StatusOK {
		t.Fatalf("with values: want 200, got %d (M14: a 304 over links)", r.StatusCode)
	}
	links, ok := dataMap(t, body)["links"].([]any)
	if !ok || len(links) != 1 {
		t.Fatalf("links on the 200 body: %v", body)
	}
	first := links[0].(map[string]any)
	if first["name"] != "commit" || first["value"] != "deadbeefdeadbeefdeadbeefdeadbeefdeadbeef" {
		t.Fatalf("commit link = %v", first)
	}
	if u, _ := first["url"].(string); u != "https://git.example.com/team/tool/-/commit/deadbeefdeadbeefdeadbeefdeadbeefdeadbeef" {
		t.Fatalf("commit url = %v", first)
	}
}
