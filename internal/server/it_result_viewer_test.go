// Integration tests for the per-result report viewer + the result
// attachment listing (openspec: add-ui-complete): the
// /testruns/{testrun}/results/{result}/report mount serves the same shell /
// CSP-nonce / synthesized-data contract as the testRun mount over the
// single-result dataset, ETags revalidate (finished) or no-store (live),
// unknown ids 404 without an oracle, link-mode testRuns refuse, and the
// attachments API lists name/mime/size/missed + the viewer URL.
package server_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/reports"
)

// seedEmbeddedResult seeds an embedded-mode testRun and returns the testRun
// id + the results listing (id-ordered) for picking a result.
func seedEmbeddedResult(t *testing.T, e *env, project, ref string, live bool) (string, []map[string]any) {
	t.Helper()
	id := seedEmbedded(t, e, project, ref, live)
	resp, body := e.get(t, "/api/v1/projects/"+project+"/testruns/"+id+"/results?limit=50")
	if resp.StatusCode != 200 {
		t.Fatalf("results listing: status %d body %s", resp.StatusCode, body)
	}
	var env struct {
		Data []map[string]any `json:"data"`
	}
	if err := json.Unmarshal([]byte(body), &env); err != nil {
		t.Fatalf("results listing JSON: %v", err)
	}
	if len(env.Data) == 0 {
		t.Fatal("no results in the seeded testRun")
	}
	return id, env.Data
}

func resultID(r map[string]any) string {
	id, _ := r["id"].(string)
	return id
}

func TestResultViewerShell(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	id, results := seedEmbeddedResult(t, e, "res", "run-1", false)
	rid := resultID(results[0])
	mount := "/testruns/" + id + "/results/" + rid + "/report/"

	// Bare path redirects onto the trailing-slash mount.
	resp, err := e.client.Get(e.ts.URL + "/testruns/" + id + "/results/" + rid + "/report")
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if !strings.HasSuffix(resp.Request.URL.Path, mount) {
		t.Fatalf("bare result path did not redirect onto the mount: %s", resp.Request.URL.Path)
	}

	// The shell: same CSP/nonce contract as the testRun mount, per-RESULT
	// options (the test's own name + window, cacheKey = per-result etag).
	status, hdr, body := getRaw(t, e, mount)
	if status != 200 {
		t.Fatalf("shell status = %d: %s", status, body)
	}
	page := string(body)
	for _, want := range []string{"window.allureReportOptions", `"cacheKey":"`, `<div id="app"></div>`} {
		if !strings.Contains(page, want) {
			t.Errorf("result shell missing %q", want)
		}
	}
	if csp := hdr.Get("Content-Security-Policy"); !strings.Contains(csp, "default-src 'self'") {
		t.Errorf("result shell CSP = %q", csp)
	}
	nonce := cspShellNonce(t, hdr.Get("Content-Security-Policy"))
	assertScriptsNonceTagged(t, page, nonce)
	if cc := hdr.Get("Cache-Control"); cc != "no-cache" {
		t.Errorf("result shell cache-control = %q, want no-cache", cc)
	}
	// The report name is the TEST's (per-result meta), not the testRun's.
	name, _ := results[0]["name"].(string)
	if name != "" && !strings.Contains(page, name) {
		t.Errorf("result shell should carry the test name %q", name)
	}

	// Vendored entrypoints serve from the per-result mount too (the
	// base-URL script makes every fetch relative to it): main.js is
	// required, main.css optional (the 3.34.1 manifest carries none).
	js, css, err := reports.ShellAssets()
	if err != nil {
		t.Fatal(err)
	}
	assets := []string{js, "brand.css"}
	if css != "" {
		assets = append(assets, css)
	}
	for _, asset := range assets {
		status, _, _ = getRaw(t, e, mount+asset)
		if status != 200 {
			t.Errorf("asset %s from the result mount: status %d", asset, status)
		}
	}
}

// TestResultViewerDataFiles pins the per-result dataset over HTTP: one
// leaf in the tree, one test in the counters, the chosen attempt's detail,
// the retry chain, ETag revalidation on a finished testRun, and no-store on
// a live one.
func TestResultViewerDataFiles(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	id, results := seedEmbeddedResult(t, e, "res", "run-1", false)
	// Pick a result with a retry sibling (checkout case): the LAST-listed
	// results are the oldest first (order seq asc by default? the listing
	// default order is seq asc) — find the case with 2 attempts.
	caseCount := map[string]int{}
	caseOf := map[string]string{}
	for _, r := range results {
		c, _ := r["caseId"].(string)
		caseCount[c]++
		caseOf[resultID(r)] = c
	}
	rid := ""
	for _, r := range results {
		c := caseOf[resultID(r)]
		latest, _ := r["isLatest"].(bool)
		if caseCount[c] == 2 && latest {
			rid = resultID(r)
		}
	}
	if rid == "" {
		t.Fatal("fixture should carry a case with a retry chain")
	}
	mount := "/testruns/" + id + "/results/" + rid + "/report/"

	// Counters: exactly one test, retries folded.
	status, hdr, body := getRaw(t, e, mount+"widgets/statistic.json")
	if status != 200 {
		t.Fatalf("statistic status = %d: %s", status, body)
	}
	var stat map[string]any
	_ = json.Unmarshal(body, &stat)
	if stat["total"] != float64(1) {
		t.Errorf("per-result statistic = %v, want total=1", stat)
	}

	// Tree: one leaf.
	_, _, body = getRaw(t, e, mount+"widgets/default/tree.json")
	var tree struct {
		LeavesByID map[string]any `json:"leavesById"`
	}
	_ = json.Unmarshal(body, &tree)
	if len(tree.LeavesByID) != 1 {
		t.Errorf("per-result tree leaves = %d, want 1", len(tree.LeavesByID))
	}

	// The chosen attempt's detail carries the retry chain.
	_, _, body = getRaw(t, e, mount+"data/test-results/"+rid+".json")
	var detail map[string]any
	_ = json.Unmarshal(body, &detail)
	if detail["id"] != rid {
		t.Errorf("detail id = %v, want %s", detail["id"], rid)
	}
	if retries, _ := detail["retries"].([]any); len(retries) != 1 {
		t.Errorf("detail retries = %v, want 1 sibling attempt", detail["retries"])
	}

	// A sibling case's detail must NOT resolve (scoped dataset).
	other := ""
	for _, r := range results {
		if caseOf[resultID(r)] != caseOf[rid] {
			other = resultID(r)
		}
	}
	if other != "" {
		if s, _, _ := getRaw(t, e, mount+"data/test-results/"+other+".json"); s != 404 {
			t.Errorf("foreign case detail from the result mount: status %d, want 404", s)
		}
	}

	// ETag revalidation (finished testRun): If-None-Match answers 304.
	etag := strings.Trim(hdr.Get("ETag"), `"`)
	if etag == "" {
		t.Fatal("per-result data file carries no ETag")
	}
	req, _ := http.NewRequest(http.MethodGet, e.ts.URL+mount+"widgets/statistic.json", nil)
	req.Header.Set("If-None-Match", `"`+etag+`"`)
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusNotModified {
		t.Errorf("If-None-Match on per-result data: status %d, want 304", resp.StatusCode)
	}
	// The per-result ETag is NOT the testRun viewer's ETag (the awesome
	// style carries the run mount's dataset — D0.4 relocation).
	_, lhdr, _ := getRaw(t, e, "/testruns/"+id+"/report/awesome/widgets/statistic.json")
	if strings.Trim(lhdr.Get("ETag"), `"`) == etag {
		t.Error("per-result ETag collides with the testRun viewer ETag")
	}

	// Live testRun: per-result data files revalidate every fetch
	// (mutable-while-live) — the validator rides, no freshness window.
	liveID, liveResults := seedEmbeddedResult(t, e, "res", "run-live", true)
	lmount := "/testruns/" + liveID + "/results/" + resultID(liveResults[0]) + "/report/"
	_, lhdrc, _ := getRaw(t, e, lmount+"widgets/statistic.json")
	if cc := lhdrc.Get("Cache-Control"); cc != "private, no-cache" {
		t.Errorf("live per-result data cache-control = %q, want private, no-cache", cc)
	}
}

// TestResultViewerTreeLeafDataWalk pins the uid mapping end-to-end on BOTH
// mounts: every leaf the tree names must resolve to its data files — the
// leaf's nodeId addresses data/test-results/{nodeId}.json, and every uid
// the leaf carries (its `id`, the history id when the upload had one, and
// the detail's testCase.id) addresses data/test-env-groups/{uid}.json.
// This is the contract the vendored viewer's click-through exercises
// (review B1: a leaf uid that Data() disagrees with 404s in the pane).
func TestResultViewerTreeLeafDataWalk(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	id, results := seedEmbeddedResult(t, e, "res", "run-1", false)
	rid := resultID(results[0])

	walk := func(t *testing.T, mount string) {
		t.Helper()
		status, _, body := getRaw(t, e, mount+"widgets/default/tree.json")
		if status != 200 {
			t.Fatalf("tree status = %d: %s", status, body)
		}
		var tree struct {
			LeavesByID map[string]struct {
				NodeID string `json:"nodeId"`
				ID     string `json:"id"`
				Name   string `json:"name"`
			}
		}
		if err := json.Unmarshal(body, &tree); err != nil {
			t.Fatal(err)
		}
		if len(tree.LeavesByID) == 0 {
			t.Fatal("tree carries no leaves")
		}
		for _, leaf := range tree.LeavesByID {
			// The leaf's own detail file (nodeId → test-results).
			s, _, b := getRaw(t, e, mount+"data/test-results/"+leaf.NodeID+".json")
			if s != 200 {
				t.Errorf("leaf %s: data/test-results/%s.json status %d body %s", leaf.Name, leaf.NodeID, s, b)
				continue
			}
			var detail struct {
				TestCase struct {
					ID string `json:"id"`
				} `json:"testCase"`
			}
			if err := json.Unmarshal(b, &detail); err != nil {
				t.Fatalf("leaf %s detail JSON: %v", leaf.Name, err)
			}
			// Every uid the viewer or the tree can carry must address the
			// case's env-group file: the leaf `id` (history id when present)
			// AND testCase.id (case id) — same case either way.
			for _, uid := range []string{leaf.ID, detail.TestCase.ID} {
				if uid == "" {
					continue
				}
				if s, _, b := getRaw(t, e, mount+"data/test-env-groups/"+uid+".json"); s != 200 {
					t.Errorf("leaf %s: data/test-env-groups/%s.json status %d body %s", leaf.Name, uid, s, b)
				}
			}
		}
	}

	t.Run("testRun mount", func(t *testing.T) { walk(t, "/testruns/"+id+"/report/awesome/") })
	t.Run("result mount", func(t *testing.T) {
		walk(t, "/testruns/"+id+"/results/"+rid+"/report/")
	})
}

// TestResultViewerMisses pins the fallback paths: unknown result, unknown
// testRun, malformed ids, link-mode testRuns — all honest 404 JSON, never a
// broken report.
func TestResultViewerMisses(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	id, _ := seedEmbeddedResult(t, e, "res", "run-1", false)

	for _, tc := range []struct {
		path, want string
	}{
		{"/testruns/" + id + "/results/no-such-result/report/", "no such result"},
		{"/testruns/" + id + "/results/../../unknown-testrun/report/", "no such test run"}, // the client cleans ../.. before the wire; the cleaned miss is still a 404
		{"/testruns/unknown-testrun/results/whatever/report/", "no such test run"},
	} {
		status, _, body := getRaw(t, e, tc.path)
		if status != 404 {
			t.Errorf("%s: status %d, want 404", tc.path, status)
			continue
		}
		if !strings.Contains(string(body), tc.want) {
			t.Errorf("%s: body %q lacks %q", tc.path, body, tc.want)
		}
	}

	// Link-mode testRun: refused with the external pointer (the UI shows the
	// link card instead — spec 06 + add-ui-complete).
	linkID, linkResults := seedEmbeddedResult(t, e, "res", "run-link", false)
	setProp := func(key, value string) {
		t.Helper()
		if _, err := e.dbh.Write.Exec(
			`INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES (?, ?, ?, 'api')
			 ON CONFLICT (testrun_id, key, source) DO UPDATE SET value = excluded.value`, linkID, key, value); err != nil {
			t.Fatalf("set prop %s: %v", key, err)
		}
	}
	setProp("report.mode", "link")
	setProp("report.url", "https://ci.example.com/report")
	status, _, body := getRaw(t, e, "/testruns/"+linkID+"/results/"+resultID(linkResults[0])+"/report/")
	if status != 404 || !strings.Contains(string(body), "link mode") {
		t.Errorf("link-mode result viewer: status %d body %s", status, body)
	}
}

// TestResultAttachmentsAPI pins the listing endpoint the UI chips read.
func TestResultAttachmentsAPI(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	id, results := seedEmbeddedResult(t, e, "res", "run-1", false)

	// Find the attempt carrying the screenshot (the failed first attempt).
	var withAtt, withoutAtt string
	for _, r := range results {
		if latest, _ := r["isLatest"].(bool); !latest {
			withAtt = resultID(r)
		} else {
			withoutAtt = resultID(r)
		}
	}
	if withAtt == "" || withoutAtt == "" {
		t.Fatal("fixture should carry an attempt with an attachment and one without")
	}

	status, _, body := getRaw(t, e, "/api/v1/projects/res/testruns/"+id+"/results/"+withAtt+"/attachments")
	if status != 200 {
		t.Fatalf("attachments listing: status %d body %s", status, body)
	}
	var env struct {
		Data []map[string]any `json:"data"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		t.Fatal(err)
	}
	if len(env.Data) != 1 {
		t.Fatalf("attachments = %d items, want 1 (screenshot)", len(env.Data))
	}
	a := env.Data[0]
	if a["mime"] != "image/png" || a["missed"] != false {
		t.Errorf("attachment item = %v", a)
	}
	url, _ := a["url"].(string)
	if !strings.HasPrefix(url, "/testruns/"+id+"/report/awesome/data/attachments/") {
		t.Errorf("attachment url = %q", url)
	}
	// The URL streams real bytes with the strict allowlist applied.
	if s, h, _ := getRaw(t, e, url); s != 200 || !strings.HasPrefix(h.Get("Content-Type"), "image/") {
		t.Errorf("attachment url fetch: status %d content-type %q", s, h.Get("Content-Type"))
	}

	// Attachment-free result: empty data array.
	status, _, body = getRaw(t, e, "/api/v1/projects/res/testruns/"+id+"/results/"+withoutAtt+"/attachments")
	if status != 200 || !strings.Contains(string(body), `"data":[]`) {
		t.Errorf("attachment-free listing: status %d body %s", status, body)
	}

	// Unknown result: 404 JSON (no oracle).
	status, _, body = getRaw(t, e, "/api/v1/projects/res/testruns/"+id+"/results/nope/attachments")
	if status != 404 || !strings.Contains(string(body), "result-not-found") {
		t.Errorf("unknown result attachments: status %d body %s", status, body)
	}
	// Foreign project: testRun not found from that scope.
	status, _, _ = getRaw(t, e, "/api/v1/projects/other/testruns/"+id+"/results/"+withAtt+"/attachments")
	if status != 404 {
		t.Errorf("foreign project attachments: status %d, want 404", status)
	}
}
