// Adversarial battery for the defect-issue surface (openspec
// add-defect-issues backend): the manual link store (URL parse table,
// newest-first, idempotent re-add, delete), the composer draft matrix
// (sections × formats), the sync create against a stub tracker (marker
// law, explicit overrides, double-create guard), the 409 no-tracker
// guidance, and the scope matrix on the defects:read/write planes.
// Cross-org byte-identity + the org-admin content-blind 403 live in the
// internal-package twin (it_defect_issues_orgs_test.go) beside
// bootBattEnv, the S0/D0 orgs batteries' pattern.
package server_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/config"
)

// diEnv is a trackerEnv with auth-keyed variants minted (scope matrix).
type diEnv struct {
	*trackerEnv
}

// linkOf posts one manual link and returns the stored row (or the error body).
func (e *diEnv) linkOf(t *testing.T, defectID, url string) (int, map[string]any) {
	t.Helper()
	return e.post(t, "/api/v1/projects/proj/defects/"+defectID+"/issues",
		map[string]any{"url": url})
}

func issuesOf(t *testing.T, e *trackerEnv, defectID string, auth ...string) []map[string]any {
	t.Helper()
	var hdr map[string]string
	if len(auth) > 0 { // keys-mode envs: the bearer on the list read
		hdr = map[string]string{"Authorization": "Bearer " + auth[0]}
	}
	code, body := e.req(t, http.MethodGet, "/api/v1/projects/proj/defects/"+defectID+"/issues", nil, hdr)
	if code != 200 {
		t.Fatalf("list issues: %d %v", code, body)
	}
	raw, _ := json.Marshal(dataMap(t, body)["issues"])
	var out []map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// putAPITrackerNoAuto is putAPITracker with create_on=invalid — a state
// the seeded defect never enters, so the tailer's auto-create lane stays
// quiet and the SYNC create is the only one (no create-queued race).
func putAPITrackerNoAuto(t *testing.T, e *trackerEnv, stubURL string) {
	t.Helper()
	code, body := e.req(t, http.MethodPut, "/api/v1/config/trackers", map[string]any{
		"trackers": []map[string]any{{
			"name": "gh-api", "type": "github", "base_url": stubURL, "repo": "acme/app",
			"create_on": "invalid", "rate_per_min": 6000, "timeout_ms": 2000,
		}},
	}, nil)
	if code != 200 {
		t.Fatalf("put trackers (no auto): %d %v", code, body)
	}
}

// TestDefectIssueLinkStoreE2E: the URL parse table (github/gitlab parse
// to tracker+ref; PRs, foreign hosts → custom; junk/schemes → 400),
// newest-first listing, idempotent re-add, and delete.
func TestDefectIssueLinkStoreE2E(t *testing.T) {
	t.Parallel()
	e := &diEnv{newTrackerEnv(t, nil, "")}
	defectID := e.seedDefect(t)

	parseTable := []struct {
		url      string
		tracker  string
		ref      string
		wantCode int
	}{
		{"https://github.com/acme/app/issues/142", "github", "acme/app#142", 201},
		{"https://gitlab.com/group/proj/-/issues/7", "gitlab", "group/proj#7", 201},
		{"https://gitlab.com/acme/app/issues/9", "gitlab", "acme/app#9", 201},
		{"https://github.com/acme/app/pull/5", "custom", "", 201},            // PR is not an issue URL
		{"https://jira.example/browse/QA-123", "custom", "", 201},            // foreign host: custom
		{"https://github.com/acme/app/issues/notanumber", "custom", "", 201}, // unparsable tail
		{"javascript:alert(1)", "", "", 400},                                 // scheme refuse
		{"ftp://example.com/x", "", "", 400},                                 // non-http scheme
		{"not a url at all", "", "", 400},                                    // not a URL
		{"", "", "", 400},                                                    // empty
	}
	stored := map[string]string{} // url → id
	for i, row := range parseTable {
		code, body := e.linkOf(t, defectID, row.url)
		if code != row.wantCode {
			t.Fatalf("parse[%d] %q: code %d (want %d): %v", i, row.url, code, row.wantCode, body)
		}
		if code != 201 {
			continue
		}
		issue := dataMap(t, body)["issue"].(map[string]any)
		if mstr(t, issue, "tracker") != row.tracker || mstr(t, issue, "issueRef") != row.ref {
			t.Fatalf("parse[%d] %q: stored %+v (want %s/%s)", i, row.url, issue, row.tracker, row.ref)
		}
		stored[row.url] = mstr(t, issue, "id")
	}

	// Distinct added_at pins: same-ms adds would tie into random id order
	// (values sit ABOVE the real now so DESC keeps them first).
	now := time.Now().UnixMilli()
	setAdded := func(id string, at int64) {
		if _, err := e.dbh.Write.Exec(`UPDATE external_links SET added_at = ? WHERE id = ?`, at, id); err != nil {
			t.Fatal(err)
		}
	}
	setAdded(stored["https://github.com/acme/app/issues/142"], now+3000)
	setAdded(stored["https://jira.example/browse/QA-123"], now+2000)
	setAdded(stored["https://gitlab.com/group/proj/-/issues/7"], now+1000)

	// Newest first across the manual rows.
	got := issuesOf(t, e.trackerEnv, defectID)
	if len(got) != 6 {
		t.Fatalf("issue count: %d", len(got))
	}
	if mstr(t, got[0], "url") != "https://github.com/acme/app/issues/142" ||
		mstr(t, got[1], "url") != "https://jira.example/browse/QA-123" ||
		mstr(t, got[2], "url") != "https://gitlab.com/group/proj/-/issues/7" {
		t.Fatalf("newest-first order: %+v", got[:3])
	}
	if mstr(t, got[0], "source") != "manual" {
		t.Fatalf("manual rows must carry source=manual: %+v", got[0])
	}

	// Re-pasting the same URL refreshes, never duplicates.
	code, body := e.linkOf(t, defectID, "https://github.com/acme/app/issues/142")
	if code != 201 {
		t.Fatalf("re-add: %d %v", code, body)
	}
	if again := dataMap(t, body)["issue"].(map[string]any); mstr(t, again, "id") != stored["https://github.com/acme/app/issues/142"] {
		t.Fatalf("re-add minted a new row: %+v", again)
	}
	if n := len(issuesOf(t, e.trackerEnv, defectID)); n != 6 {
		t.Fatalf("re-add duplicated: %d rows", n)
	}

	// Delete removes exactly the named row; unknown ids answer 404; a
	// defect-scoped miss answers the defect's own 404.
	d := "/api/v1/projects/proj/defects/" + defectID + "/issues/"
	if code, _ := e.req(t, http.MethodDelete, d+stored["https://gitlab.com/group/proj/-/issues/7"], nil, nil); code != 204 {
		t.Fatalf("delete: %d", code)
	}
	if code, _ := e.req(t, http.MethodDelete, d+"dfi_does_not_exist", nil, nil); code != 404 {
		t.Fatalf("delete unknown: %d", code)
	}
	if code, _ := e.req(t, http.MethodDelete, "/api/v1/projects/proj/defects/dfc_nope/issues/dfi_x", nil, nil); code != 404 {
		t.Fatalf("delete missing defect: %d", code)
	}
	if n := len(issuesOf(t, e.trackerEnv, defectID)); n != 5 {
		t.Fatalf("post-delete count: %d", n)
	}

	// The list includes tracker-filed rows (source=tracker) merged with
	// manual rows — pinned end-to-end in the create test below.
}

// TestDefectIssueDraftMatrixE2E: the composer's section × format matrix.
func TestDefectIssueDraftMatrixE2E(t *testing.T) {
	t.Parallel()
	e := &diEnv{newTrackerEnv(t, func(c *config.Config) { c.BaseURL = "http://testorama.example" }, "")}
	defectID := e.seedDefect(t)

	// Environment slice: branch/commit/build on the occurrence's run.
	var runID string
	if err := e.dbh.Read.QueryRow(
		`SELECT testrun_id FROM defect_occurrences WHERE defect_id = ? LIMIT 1`, defectID).Scan(&runID); err != nil {
		t.Fatalf("seed run: %v", err)
	}
	for _, kv := range [][2]string{{"branch", "release-9"}, {"commit", "abc1234"}, {"build", "812"}} {
		if _, err := e.dbh.Write.Exec(
			`INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES (?, ?, ?, 'ci')`,
			runID, kv[0], kv[1]); err != nil {
			t.Fatal(err)
		}
	}

	draft := func(t *testing.T, query string) (int, map[string]any) {
		t.Helper()
		return e.get(t, "/api/v1/projects/proj/defects/"+defectID+"/issue-draft"+query)
	}

	// Default render: every section but patterns; markdown shape.
	code, body := draft(t, "")
	if code != 200 {
		t.Fatalf("draft: %d %v", code, body)
	}
	d := dataMap(t, body)
	title, islice := mstr(t, d, "title"), d["body"].(string)
	if !strings.Contains(title, "["+defectID[:12]+"]") || !strings.Contains(title, "CARD_DECLINED") {
		t.Fatalf("default title: %q", title)
	}
	for _, want := range []string{
		"CARD_DECLINED",             // assertion message
		"<details>", "shop.spec.ts", // traceback collapsed
		"**Environment**", "release-9", "abc1234", "812", // env
		"**Frequency**", "1 occurrences across 1 runs", // frequency
		"**Affected cases**", "ShopTests.guest can check out", // cases
		"**Recent runs**", "http://testorama.example/testruns/", // deep links
		"<summary>History (last runs)</summary>", // timeline (collapsed)
	} {
		if !strings.Contains(islice, want) {
			t.Fatalf("default markdown body missing %q:\n%s", want, islice)
		}
	}
	if strings.Contains(islice, "message:") || strings.Contains(islice, "trace:") {
		t.Fatalf("patterns must default OFF:\n%s", islice)
	}
	if strings.Contains(islice, "<!-- testorama-defect:") {
		t.Fatalf("the DRAFT is clean copy text — the marker rides the create path only:\n%s", islice)
	}
	if secs := fmt.Sprint(d["sections"]); strings.Contains(secs, "patterns") {
		t.Fatalf("sections echo: %s", secs)
	}

	// Section subset: only what was asked for.
	code, body = draft(t, "?sections=title,message")
	if code != 200 {
		t.Fatalf("subset: %d", code)
	}
	d = dataMap(t, body)
	if b := d["body"].(string); strings.Contains(b, "Environment") || strings.Contains(b, "shop.spec.ts") {
		t.Fatalf("subset leaked sections:\n%s", b)
	}

	// Patterns on: the regex pair renders (generated or override —
	// whatever the defect carries), collapsed.
	code, body = draft(t, "?sections=patterns")
	if code != 200 {
		t.Fatalf("patterns: %d", code)
	}
	if b := dataMap(t, body)["body"].(string); !strings.Contains(b, "message:") || !strings.Contains(b, "trace:") {
		t.Fatalf("patterns body:\n%s", b)
	}

	// Plain text: no markdown syntax, separators + indentation instead.
	code, body = draft(t, "?format=text")
	if code != 200 {
		t.Fatalf("text format: %d", code)
	}
	d = dataMap(t, body)
	tb := d["body"].(string)
	for _, banned := range []string{"**", "<details>", "```", "- ["} {
		if strings.Contains(tb, banned) {
			t.Fatalf("text body carries markdown %q:\n%s", banned, tb)
		}
	}
	for _, want := range []string{"ASSERTION", "----", "shop.spec.ts", "release-9", "HISTORY"} {
		if !strings.Contains(tb, want) {
			t.Fatalf("text body missing %q:\n%s", want, tb)
		}
	}

	// Refusals: unknown section, unknown format, missing defect.
	if code, _ := draft(t, "?sections=nope"); code != 400 {
		t.Fatalf("unknown section: %d", code)
	}
	if code, _ := draft(t, "?format=html"); code != 400 {
		t.Fatalf("unknown format: %d", code)
	}
	if code, _ := e.get(t, "/api/v1/projects/proj/defects/dfc_nope/issue-draft"); code != 404 {
		t.Fatalf("missing defect draft: %d", code)
	}
}

// TestDefectIssueCreateTrackerE2E: the sync create against a stub
// tracker — composer render + marker law, explicit overrides, link-back
// merge (URL-deduped), and the double-create guard.
func TestDefectIssueCreateTrackerE2E(t *testing.T) {
	t.Parallel()
	stub := newStubGitHub()
	stubTS := httptest.NewServer(stub)
	t.Cleanup(stubTS.Close)
	e := &diEnv{newTrackerEnv(t, nil, "")}
	putAPITrackerNoAuto(t, e.trackerEnv, stubTS.URL)
	defectID := e.seedDefect(t)

	// Create with no title/body: the composer's default render is filed.
	code, body := e.post(t, "/api/v1/projects/proj/defects/"+defectID+"/issues/create",
		map[string]any{"tracker": "gh-api"})
	if code != 201 {
		t.Fatalf("create: %d %v", code, body)
	}
	out := dataMap(t, body)
	if mstr(t, out, "tracker") != "gh-api" || mstr(t, out, "key") == "" {
		t.Fatalf("create body: %v", out)
	}
	issue := out["issue"].(map[string]any)
	if mstr(t, issue, "source") != "manual" || !strings.Contains(mstr(t, issue, "url"), "/issues/") {
		t.Fatalf("created link row: %+v", issue)
	}

	// What the tracker received: composer title (short id), body
	// (message + traceback + marker), labels from the def.
	stub.mu.Lock()
	creates := len(stub.creates)
	first := map[string]any{}
	if creates > 0 {
		for k, v := range stub.creates[0] {
			first[k] = v
		}
	}
	stub.mu.Unlock()
	if creates != 1 {
		t.Fatalf("tracker creates: %d", creates)
	}
	ftitle, _ := first["title"].(string)
	fbody, _ := first["body"].(string)
	if !strings.Contains(ftitle, "["+defectID[:12]+"]") || !strings.Contains(ftitle, "CARD_DECLINED") {
		t.Fatalf("filed title: %q", ftitle)
	}
	for _, want := range []string{"CARD_DECLINED", "shop.spec.ts", "<!-- testorama-defect:" + defectID + " -->"} {
		if !strings.Contains(fbody, want) {
			t.Fatalf("filed body missing %q:\n%s", want, fbody)
		}
	}

	// The merged chip list shows the created issue exactly once (the
	// mapping row and the manual row URL-dedupe).
	links := issuesOf(t, e.trackerEnv, defectID)
	if len(links) != 1 || mstr(t, links[0], "url") != mstr(t, issue, "url") {
		t.Fatalf("merged list after create: %+v", links)
	}

	// Double-create on the same tracker: 409 issue-exists (one mapping
	// per defect+tracker is the plane's own dedupe law).
	code, body = e.post(t, "/api/v1/projects/proj/defects/"+defectID+"/issues/create",
		map[string]any{"tracker": "gh-api"})
	if code != 409 || !strings.Contains(fmt.Sprint(body), "issue-exists") {
		t.Fatalf("double create: %d %v", code, body)
	}

	// Explicit title/body on a SECOND tracker are honored verbatim
	// (marker still enforced).
	code, body = e.req(t, http.MethodPut, "/api/v1/config/trackers", map[string]any{
		"trackers": []map[string]any{
			{"name": "gh-api", "type": "github", "base_url": stubTS.URL, "repo": "acme/app",
				"create_on": "invalid", "rate_per_min": 6000, "timeout_ms": 2000},
			{"name": "gh-two", "type": "github", "base_url": stubTS.URL, "repo": "acme/app",
				"create_on": "invalid", "rate_per_min": 6000, "timeout_ms": 2000},
		},
	}, nil)
	if code != 200 {
		t.Fatalf("put second tracker: %d %v", code, body)
	}
	code, body = e.post(t, "/api/v1/projects/proj/defects/"+defectID+"/issues/create",
		map[string]any{"tracker": "gh-two", "title": "T-override", "body": "B-override"})
	if code != 201 {
		t.Fatalf("override create: %d %v", code, body)
	}
	stub.mu.Lock()
	if len(stub.creates) != 2 {
		stub.mu.Unlock()
		t.Fatalf("tracker creates after override: %d", len(stub.creates))
	}
	ov := stub.creates[1]
	stub.mu.Unlock()
	if ov["title"] != "T-override" {
		t.Fatalf("override title: %v", ov["title"])
	}
	if ob, _ := ov["body"].(string); ob != "B-override\n\n<!-- testorama-defect:"+defectID+" -->" {
		t.Fatalf("override body (marker enforced): %q", ob)
	}

	// Unknown tracker name: 404; a def that exists but serves another
	// project: 409 (pinned in the no-tracker test's sibling coverage).
	if code, _ := e.post(t, "/api/v1/projects/proj/defects/"+defectID+"/issues/create",
		map[string]any{"tracker": "ghost"}); code != 404 {
		t.Fatalf("unknown tracker: %d", code)
	}
}

// TestDefectIssueCreateNoTrackerE2E: no tracker serving the project →
// 409 with the config guidance; an unnamed tracker with several defs →
// 400 asking to choose.
func TestDefectIssueCreateNoTrackerE2E(t *testing.T) {
	t.Parallel()
	stub := newStubGitHub()
	stubTS := httptest.NewServer(stub)
	t.Cleanup(stubTS.Close)
	e := &diEnv{newTrackerEnv(t, nil, "")}
	defectID := e.seedDefect(t)

	// No trackers at all.
	code, body := e.post(t, "/api/v1/projects/proj/defects/"+defectID+"/issues/create", map[string]any{})
	if code != 409 {
		t.Fatalf("no-tracker create: %d %v", code, body)
	}
	if raw, _ := json.Marshal(body); !strings.Contains(string(raw), "no-tracker") ||
		!strings.Contains(string(raw), "config/trackers") {
		t.Fatalf("no-tracker guidance: %v", body)
	}

	// Two trackers serving the project, none named: pick one (400).
	putAPITracker(t, e.trackerEnv, stubTS.URL)
	code, body = e.req(t, http.MethodPut, "/api/v1/config/trackers", map[string]any{
		"trackers": []map[string]any{
			{"name": "gh-api", "type": "github", "base_url": stubTS.URL, "repo": "acme/app", "rate_per_min": 6000},
			{"name": "gh-two", "type": "github", "base_url": stubTS.URL, "repo": "acme/app", "rate_per_min": 6000},
		},
	}, nil)
	if code != 200 {
		t.Fatalf("put two trackers: %d %v", code, body)
	}
	code, body = e.post(t, "/api/v1/projects/proj/defects/"+defectID+"/issues/create", map[string]any{})
	if code != 400 || !strings.Contains(fmt.Sprint(body), "tracker-required") {
		t.Fatalf("ambiguous tracker: %d %v", code, body)
	}
	if raw, _ := json.Marshal(body); !strings.Contains(string(raw), "gh-api") || !strings.Contains(string(raw), "gh-two") {
		t.Fatalf("ambiguity must list the names: %v", body)
	}
}

// diSeedDefectAuthed mirrors seedDefect with the admin bearer on every
// call (keys-mode envs: anonymous uploads 401).
func (e *diEnv) diSeedDefectAuthed(t *testing.T) string {
	t.Helper()
	result := failedResult("e1000000-0000-0000-0000-000000000001", "tr-checkout",
		"ShopTests.guest can check out", msgDeclined, traceDeclined(42))
	raw, _ := json.Marshal(result)
	req, _ := http.NewRequest(http.MethodPost, e.ts.URL+"/api/v1/projects/proj/uploads", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Testrun-Ref", mstr(t, result, "uuid"))
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("upload: %d", resp.StatusCode)
	}
	var suggID string
	eventually(t, "fingerprint suggestion", func() bool {
		code, qb := e.req(t, http.MethodGet, "/api/v1/projects/proj/triage/queue?state=open", nil,
			map[string]string{"Authorization": "Bearer " + adminToken})
		if code != 200 {
			return false
		}
		items, ok := qb["data"].([]any)
		if !ok {
			return false
		}
		for _, s := range items {
			m := s.(map[string]any)
			if strings.Contains(mstr(t, m, "sampleMessage"), "CARD_DECLINED") {
				suggID = mstr(t, m, "id")
				return true
			}
		}
		return false
	})
	code, body := e.req(t, http.MethodPost, "/api/v1/projects/proj/triage/queue/"+suggID+"/confirm",
		map[string]any{"category": "product"}, map[string]string{"Authorization": "Bearer " + adminToken})
	if code != 200 {
		t.Fatalf("confirm: %d %v", code, body)
	}
	out := body["data"].(map[string]any)
	return mstr(t, out, "defectId")
}

// TestDefectIssueScopeMatrixE2E: the defects:read/write planes (viewer
// reads, defects:write links/unlinks/creates; tracker:write no longer
// reaches the issue plane).
func TestDefectIssueScopeMatrixE2E(t *testing.T) {
	t.Parallel()
	e := &diEnv{newTrackerEnv(t, func(c *config.Config) {
		c.AuthMode = config.AuthKeys
		c.AdminToken = adminToken
		c.KeyPepper = "di-pepper"
	}, "")}
	defectID := e.diSeedDefectAuthed(t)

	mint := func(name string, scopes ...string) string {
		body, _ := json.Marshal(map[string]any{"name": name, "projects": []string{"proj"}, "scopes": scopes})
		req, _ := http.NewRequest(http.MethodPost, e.ts.URL+"/api/v1/admin/keys", strings.NewReader(string(body)))
		req.Header.Set("Authorization", "Bearer "+adminToken)
		resp, err := e.client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = resp.Body.Close() }()
		var out map[string]any
		_ = json.Unmarshal(mustRead(t, resp.Body), &out)
		return mstr(t, out, "token")
	}
	viewer := mint("di-viewer", "read:*")
	writer := mint("di-writer", "defects:write")
	triager := mint("di-triager", "tracker:write")

	call := func(method, path, token string, body any) int {
		rd, _ := json.Marshal(body)
		if body == nil {
			rd = nil
		}
		req, _ := http.NewRequest(method, e.ts.URL+path, strings.NewReader(string(rd)))
		req.Header.Set("Authorization", "Bearer "+token)
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		resp, err := e.client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
		return resp.StatusCode
	}
	base := "/api/v1/projects/proj/defects/" + defectID
	link := map[string]any{"url": "https://github.com/acme/app/issues/77"}

	// Reads ride defects:read (viewer via read:*).
	if code := call(http.MethodGet, base+"/issues", viewer, nil); code != 200 {
		t.Fatalf("viewer list: %d", code)
	}
	if code := call(http.MethodGet, base+"/issue-draft", viewer, nil); code != 200 {
		t.Fatalf("viewer draft: %d", code)
	}
	// Writes need defects:write; tracker:write must not reach the plane.
	if code := call(http.MethodPost, base+"/issues", viewer, link); code != 403 {
		t.Fatalf("viewer link: %d", code)
	}
	if code := call(http.MethodPost, base+"/issues", triager, link); code != 403 {
		t.Fatalf("tracker:write link: %d", code)
	}
	if code := call(http.MethodPost, base+"/issues/create", triager, map[string]any{}); code != 403 {
		t.Fatalf("tracker:write create: %d", code)
	}
	if code := call(http.MethodPost, base+"/issues", writer, link); code != 201 {
		t.Fatalf("writer link: %d", code)
	}
	// DELETE: writer yes, viewer no.
	var linkID string
	for _, row := range issuesOf(t, e.trackerEnv, defectID, viewer) {
		if mstr(t, row, "url") == "https://github.com/acme/app/issues/77" {
			linkID = mstr(t, row, "id")
		}
	}
	if linkID == "" {
		t.Fatal("seeded link missing")
	}
	if code := call(http.MethodDelete, base+"/issues/"+linkID, viewer, nil); code != 403 {
		t.Fatalf("viewer delete: %d", code)
	}
	if code := call(http.MethodDelete, base+"/issues/"+linkID, writer, nil); code != 204 {
		t.Fatalf("writer delete: %d", code)
	}
}

// TestDefectIssueMarkerLawAndDoubleClickE2E (review): (1) the marker is the
// body's TRAILING token even when untrusted text already carries this
// defect's genuine marker followed by a forged one (the adoption-hijack
// shape — presence anywhere must not suppress the append); (2) a double
// click (two concurrent creates against a slow tracker) files exactly ONE
// issue — the loser gets the 409, never a second filing.
func TestDefectIssueMarkerLawAndDoubleClickE2E(t *testing.T) {
	t.Parallel()
	stub := newStubGitHub()
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(400 * time.Millisecond)
		stub.ServeHTTP(w, r)
	}))
	t.Cleanup(slow.Close)
	e := &diEnv{newTrackerEnv(t, nil, "")}
	putAPITrackerNoAuto(t, e.trackerEnv, slow.URL)
	defectID := e.seedDefect(t)
	url := "/api/v1/projects/proj/defects/" + defectID + "/issues/create"

	// (1) genuine-then-forged marker inside a caller-supplied body.
	genuine := "<!-- testorama-defect:" + defectID + " -->"
	forged := "<!-- testorama-defect:dfc_FORGED0000000000000 -->"
	code, body := e.post(t, url, map[string]any{"tracker": "gh-api", "title": "T", "body": "x\n" + genuine + "\n" + forged})
	if code != 201 {
		t.Fatalf("create: %d %v", code, body)
	}
	stub.mu.Lock()
	filed, _ := stub.creates[0]["body"].(string)
	stub.mu.Unlock()
	if !strings.HasSuffix(strings.TrimRight(filed, " \n"), genuine) {
		t.Fatalf("the authoritative marker must be the TRAILING token:\n%s", filed)
	}
	if strings.Count(filed, "testorama-defect:dfc_FORGED") != 1 {
		t.Fatalf("body altered beyond the marker append:\n%s", filed)
	}

	// (2) double click on a fresh defect.
	e2 := &diEnv{newTrackerEnv(t, nil, "")}
	stub2 := newStubGitHub()
	slow2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(400 * time.Millisecond)
		stub2.ServeHTTP(w, r)
	}))
	t.Cleanup(slow2.Close)
	putAPITrackerNoAuto(t, e2.trackerEnv, slow2.URL)
	d2 := e2.seedDefect(t)
	u2 := "/api/v1/projects/proj/defects/" + d2 + "/issues/create"
	codes := make(chan int, 2)
	for i := 0; i < 2; i++ {
		go func() {
			c, _ := e2.post(t, u2, map[string]any{"tracker": "gh-api"})
			codes <- c
		}()
	}
	a, b := <-codes, <-codes
	if !((a == 201 && b == 409) || (a == 409 && b == 201)) {
		t.Fatalf("double click: want one 201 + one 409, got %d + %d", a, b)
	}
	stub2.mu.Lock()
	n := len(stub2.creates)
	stub2.mu.Unlock()
	if n != 1 {
		t.Fatalf("double click filed %d issues, want exactly 1", n)
	}
}
