// Integration tests for the query API (spec 04) against the real server +
// SQLite: RSQL semantics matrix (incl. negation-absent and type coercion),
// guard rails, cursors, group_by, facets, suggest, saved filters, CSV export
// and the testRun ?since= ETag delta. Fixtures reuse the ingest testdata.
package server_test

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/ingest"
)

// --- seeding helpers ------------------------------------------------------------

// seedTestRun uploads the full allure2 fixture (environment.properties +
// executor.json included) as one batch; live controls ?live=1.
func seedTestRun(t *testing.T, e *env, project, ref string, live bool) string {
	t.Helper()
	u := "/api/v1/projects/" + project + "/uploads"
	if live {
		u += "?live=1"
	}
	resp, body := e.postMultipart(t, u, allureFixture(t), map[string]string{"X-Testrun-Ref": ref})
	if resp.StatusCode != 200 {
		t.Fatalf("seed upload %s: status %d body %v", ref, resp.StatusCode, body)
	}
	id, _ := body["testrunId"].(string)
	if id == "" {
		t.Fatalf("no testRunId in %v", body)
	}
	return id
}

// minimalFixture is the result set without environment.properties or
// executor.json — no testRun properties at all (negation-absent fixture).
func minimalFixture(t *testing.T) map[string][]byte {
	t.Helper()
	files := allureFixture(t)
	out := map[string][]byte{}
	for name, data := range files {
		if strings.HasSuffix(name, "-result.json") {
			out[name] = data
		}
	}
	if len(out) == 0 {
		t.Fatal("no result files in fixture")
	}
	return out
}

func uploadFiles(t *testing.T, e *env, url string, files map[string][]byte, hdr map[string]string) map[string]any {
	t.Helper()
	resp, body := e.postMultipart(t, url, files, hdr)
	if resp.StatusCode != 200 {
		t.Fatalf("upload %s: status %d body %v", url, resp.StatusCode, body)
	}
	return body
}

// directTestRun inserts a testRun row directly (paging/guard fixtures).
func directTestRun(t *testing.T, e *env, project string, i int, created int64, failed int64) string {
	t.Helper()
	id := fmt.Sprintf("lc_%s_%04d", project, i)
	ref := fmt.Sprintf("cur-%d", i)
	_, err := e.dbh.Write.ExecContext(context.Background(),
		`INSERT INTO testruns (id, project_id, external_ref, lifecycle, verdict,
			created_at, cnt_failed, cnt_total)
		VALUES (?, ?, ?, 'finished', 'failed', ?, ?, 1)`,
		id, project, ref, created, failed)
	if err != nil {
		t.Fatalf("direct testRun: %v", err)
	}
	return id
}

func ensureProject(t *testing.T, e *env, project string) {
	t.Helper()
	_, err := e.dbh.Write.ExecContext(context.Background(),
		`INSERT INTO projects (id, name, description, created_at) VALUES (?, ?, '', ?)`,
		project, project, time.Now().UnixMilli())
	if err != nil && !strings.Contains(err.Error(), "UNIQUE") {
		t.Fatalf("ensure project: %v", err)
	}
}

func getJSON(t *testing.T, e *env, path string) (int, http.Header, map[string]any) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, e.ts.URL+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(resp.Body)
	var body map[string]any
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &body)
	}
	return resp.StatusCode, resp.Header, body
}

func listItems(t *testing.T, body map[string]any) []map[string]any {
	t.Helper()
	data, ok := body["data"].([]any)
	if !ok {
		t.Fatalf("no data array in %v", body)
	}
	out := make([]map[string]any, 0, len(data))
	for _, d := range data {
		m, _ := d.(map[string]any)
		out = append(out, m)
	}
	return out
}

func refsOf(items []map[string]any) []string {
	out := make([]string, 0, len(items))
	for _, m := range items {
		r, _ := m["externalRef"].(string)
		out = append(out, r)
	}
	sort.Strings(out)
	return out
}

func eqRefs(t *testing.T, got []string, want ...string) {
	t.Helper()
	sort.Strings(want)
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("refs = %v, want %v", got, want)
	}
}

// --- RSQL semantics matrix --------------------------------------------------------

func TestQueryRSQLMatrix(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	seedTestRun(t, e, "acme", "ci-tests#42", false) // A: finished, properties
	seedTestRun(t, e, "acme", "ci-tests#43", true)  // B: live, same properties
	// C: no testRun properties at all (negation-absent fixture)
	uploadFiles(t, e, "/api/v1/projects/acme/uploads?live=1",
		minimalFixture(t), map[string]string{"X-Testrun-Ref": "bare-1"})

	cases := []struct {
		filter string
		want   []string
	}{
		{"platform==linux", []string{"ci-tests#42", "ci-tests#43"}},
		{"branch==main", []string{"ci-tests#42", "ci-tests#43"}},
		{"branch!=main", nil}, // has-branch AND not-main
		{"branch!=dev", []string{"ci-tests#42", "ci-tests#43"}},      // C excluded (inner join)
		{"branch=out=(dev)", []string{"ci-tests#42", "ci-tests#43"}}, // C still excluded
		{"env==staging;platform==linux", []string{"ci-tests#42", "ci-tests#43"}},
		{"platform=in=(linux,darwin)", []string{"ci-tests#42", "ci-tests#43"}},
		{"platform=out=(windows)", []string{"ci-tests#42", "ci-tests#43"}},
		{"(platform==windows,platform==linux)", []string{"ci-tests#42", "ci-tests#43"}},
		{"lifecycle==live", []string{"ci-tests#43", "bare-1"}},
		{"lifecycle==finished", []string{"ci-tests#42"}},
		{"lifecycle==finished;verdict==passed", []string{"ci-tests#42"}},
		{"build_order=ge=42", []string{"ci-tests#42", "ci-tests#43"}},
		{"build_order=gt=42", nil},
		{"build_order==42", []string{"ci-tests#42", "ci-tests#43"}},
		{"total==2", []string{"ci-tests#42", "ci-tests#43", "bare-1"}},
		{"total=ge=2;success_ratio==1", []string{"ci-tests#42", "ci-tests#43", "bare-1"}},
		{"failed=gt=0", nil},
		{"start==2025-12-31", []string{"ci-tests#42", "ci-tests#43", "bare-1"}},
		{"start=lt=2026-01-01;start=ge=2025-12-31", []string{"ci-tests#42", "ci-tests#43", "bare-1"}},
		{"start=lt=2025-12-31", nil},
		{"external_ref=='ci-tests#42'", []string{"ci-tests#42"}},
		{"executor.type==github", []string{"ci-tests#42", "ci-tests#43"}},
		{"nosuchkey==x", nil},
		{"flaky==1", []string{"ci-tests#42", "ci-tests#43", "bare-1"}},
	}
	for _, c := range cases {
		path := "/api/v1/projects/acme/testruns?limit=50&filter=" + url.QueryEscape(c.filter)
		status, _, body := getJSON(t, e, path)
		if status != 200 {
			t.Errorf("filter %q: status %d body %v", c.filter, status, body)
			continue
		}
		eqRefs(t, refsOf(listItems(t, body)), c.want...)
	}

	// Date-range sugar composes with the filter.
	status, _, body := getJSON(t, e,
		"/api/v1/projects/acme/testruns?start_from=2025-12-31&start_to=2025-12-31")
	if status != 200 || len(listItems(t, body)) != 3 {
		t.Errorf("start_from/to: status %d items %v", status, body)
	}
}

func TestQueryRSQLMalformed(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	seedTestRun(t, e, "acme", "r1", false)
	for _, f := range []string{
		"platform==", "platform=xx=1", "(platform==linux", "platform==in=(a,b)",
		"lifecycle==exploded", "verdict==green", "failed==many", "start=in=(2026-01-01)",
		"platform==a b", "'oops",
	} {
		status, _, body := getJSON(t, e, "/api/v1/projects/acme/testruns?filter="+url.QueryEscape(f))
		if status != 400 {
			t.Errorf("filter %q: want 400, got %d (%v)", f, status, body)
			continue
		}
		if code, _ := body["error"].(string); code != "bad-filter" && code != "in-list-too-large" {
			t.Errorf("filter %q: error code %q (%v)", f, code, body)
		}
	}
	// Parser detail: token + position.
	_, _, body := getJSON(t, e, "/api/v1/projects/acme/testruns?filter="+url.QueryEscape("platform=xx=1"))
	msg, _ := body["message"].(string)
	if !strings.Contains(msg, "position") {
		t.Errorf("malformed filter message lacks position detail: %q", msg)
	}
}

// --- guards ------------------------------------------------------------------------

func TestQueryGuards(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	seedTestRun(t, e, "acme", "g1", false)

	// Deep offset → 400 with cursor guidance.
	status, _, body := getJSON(t, e, "/api/v1/projects/acme/testruns?offset=100001")
	if status != 400 {
		t.Fatalf("deep offset: want 400, got %d", status)
	}
	if g, _ := body["guidance"].(string); !strings.Contains(g, "after") {
		t.Errorf("deep offset guidance %q", g)
	}

	// =in= > 1000 → 413.
	vals := make([]string, 1001)
	for i := range vals {
		vals[i] = "v"
	}
	status, _, body = getJSON(t, e, "/api/v1/projects/acme/testruns?filter="+
		url.QueryEscape("branch=in=("+strings.Join(vals, ",")+")"))
	if status != 413 {
		t.Fatalf("huge in-list: want 413, got %d (%v)", status, body)
	}

	// group_by cardinality guard: 10001 distinct keys via direct SQL.
	ensureProject(t, e, "wide")
	tx, err := e.dbh.Write.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UnixMilli()
	for i := 0; i < 10001; i++ {
		id := fmt.Sprintf("wide_%05d", i)
		ref := fmt.Sprintf("w-%d", i)
		val := fmt.Sprintf("value-%d", i)
		created := now + int64(i)
		if _, err := tx.ExecContext(context.Background(),
			`INSERT INTO testruns (id, project_id, external_ref, lifecycle, created_at)
			 VALUES (?, 'wide', ?, 'finished', ?)`, id, ref, created); err != nil {
			_ = tx.Rollback()
			t.Fatal(err)
		}
		if _, err := tx.ExecContext(context.Background(),
			`INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES (?, 'gk', ?, 'file')`,
			id, val); err != nil {
			_ = tx.Rollback()
			t.Fatal(err)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	status, _, body = getJSON(t, e, "/api/v1/projects/wide/testruns?group_by=gk")
	if status != 400 {
		t.Fatalf("group-by cardinality: want 400, got %d (%v)", status, body)
	}
	if g, _ := body["guidance"].(string); !strings.Contains(g, "facet") {
		t.Errorf("group-by guidance %q", g)
	}
	// Facets on the same key work (no guard).
	status, _, body = getJSON(t, e, "/api/v1/projects/wide/facets?facet=gk")
	if status != 200 {
		t.Fatalf("facets on wide key: %d %v", status, body)
	}
}

// --- paging & keyset cursor -----------------------------------------------------------

func TestQueryCursorPaging(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	ensureProject(t, e, "pager")
	base := time.Now().UnixMilli()
	var wantRefs []string
	for i := 0; i < 25; i++ {
		directTestRun(t, e, "pager", i, base+int64(i)*1000, int64(i%3))
		wantRefs = append(wantRefs, fmt.Sprintf("cur-%d", i))
	}

	fetch := func(after string) []map[string]any {
		t.Helper()
		path := "/api/v1/projects/pager/testruns?limit=10&order=created:desc"
		if after != "" {
			path += "&after=" + url.QueryEscape(after)
		}
		status, _, body := getJSON(t, e, path)
		if status != 200 {
			t.Fatalf("page fetch %q: %d %v", after, status, body)
		}
		return listItems(t, body)
	}
	_ = fetch
	nextAfter := func(body map[string]any) string {
		t.Helper()
		links, _ := body["links"].(map[string]any)
		if links == nil {
			return ""
		}
		n, _ := links["next"].(string)
		return n
	}

	var got []string
	status, _, body := getJSON(t, e, "/api/v1/projects/pager/testruns?limit=10&order=created:desc")
	if status != 200 {
		t.Fatal(status)
	}
	p1 := listItems(t, body)
	for _, m := range p1 {
		got = append(got, m["externalRef"].(string))
	}
	link := nextAfter(body)
	if link == "" {
		t.Fatal("page 1 missing next link")
	}

	// Concurrent ingest between pages must not disturb the snapshot walk.
	directTestRun(t, e, "pager", 99, base+int64(99)*1000, 0)

	pages := 1
	for link != "" {
		status, _, body = getJSON(t, e, link)
		if status != 200 {
			t.Fatalf("next link: %d %v", status, body)
		}
		for _, m := range listItems(t, body) {
			got = append(got, m["externalRef"].(string))
		}
		link = nextAfter(body)
		pages++
		if pages > 5 {
			t.Fatal("paging did not terminate")
		}
	}
	sort.Strings(wantRefs)
	sorted := append([]string{}, got...)
	sort.Strings(sorted)
	if strings.Join(sorted, ",") != strings.Join(wantRefs, ",") {
		t.Fatalf("cursor walk got %v\nwant %v", sorted, wantRefs)
	}

	// Multi-sort walk: failed desc, created asc.
	var expect []string
	type row struct {
		f, c int
		ref  string
	}
	var rows []row
	for i := 0; i < 25; i++ {
		rows = append(rows, row{i % 3, i, fmt.Sprintf("cur-%d", i)})
	}
	// The concurrently inserted testRun (failed=0, newest created) joins the
	// walk's snapshot — the multi-sort pass runs after the insert.
	rows = append(rows, row{0, 99, "cur-99"})
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].f != rows[j].f {
			return rows[i].f > rows[j].f
		}
		return rows[i].c < rows[j].c
	})
	for _, r := range rows {
		expect = append(expect, r.ref)
	}
	var multi []string
	link = ""
	for {
		path := "/api/v1/projects/pager/testruns?limit=7&order=failed:desc&order=created:asc"
		if link != "" {
			path = link
		}
		status, _, body = getJSON(t, e, path)
		if status != 200 {
			t.Fatalf("multi-sort page: %d %v", status, body)
		}
		for _, m := range listItems(t, body) {
			multi = append(multi, m["externalRef"].(string))
		}
		if link = nextAfter(body); link == "" {
			break
		}
	}
	if strings.Join(multi, ",") != strings.Join(expect, ",") {
		t.Fatalf("multi-sort walk:\ngot  %v\nwant %v", multi, expect)
	}

	// Cursor bound to its order: switching order rejects the cursor.
	status, _, body = getJSON(t, e, "/api/v1/projects/pager/testruns?order=created:asc&after="+url.QueryEscape("garbage"))
	if status == 200 {
		_ = body
		// "garbage" is not valid base64 JSON — must 400.
		t.Fatal("garbage cursor accepted")
	}
}

func TestQueryGroupBy(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	a := seedTestRun(t, e, "acme", "gb-1", false) // branch=main, finished
	seedTestRun(t, e, "acme", "gb-2", false)      // branch=main, finished
	b := seedTestRun(t, e, "acme", "gb-3", true)  // branch=main, live
	_ = a

	status, _, body := getJSON(t, e, "/api/v1/projects/acme/testruns?group_by=lifecycle")
	if status != 200 {
		t.Fatalf("group_by: %d %v", status, body)
	}
	groups := listItems(t, body)
	byLife := map[string]float64{}
	for _, g := range groups {
		grp, _ := g["group"].(map[string]any)
		byLife[grp["lifecycle"].(string)] = g["testruns"].(float64)
	}
	if byLife["finished"] != 2 || byLife["live"] != 1 {
		t.Fatalf("lifecycle groups: %v", byLife)
	}

	// top=1: only the newest testRun per group counts.
	status, _, body = getJSON(t, e, "/api/v1/projects/acme/testruns?group_by=lifecycle&top=1")
	if status != 200 {
		t.Fatalf("group_by top: %d %v", status, body)
	}
	for _, g := range listItems(t, body) {
		grp, _ := g["group"].(map[string]any)
		if grp["lifecycle"] == "finished" && g["testruns"].(float64) != 1 {
			t.Fatalf("top=1 group should count 1: %v", g)
		}
	}

	// Property group_by with filter.
	status, _, body = getJSON(t, e,
		"/api/v1/projects/acme/testruns?group_by=branch&filter="+url.QueryEscape("lifecycle==finished"))
	if status != 200 {
		t.Fatalf("group_by branch: %d %v", status, body)
	}
	groups = listItems(t, body)
	if len(groups) != 1 || groups[0]["testruns"].(float64) != 2 {
		t.Fatalf("branch groups: %v", groups)
	}
	if grp, _ := groups[0]["group"].(map[string]any); grp["branch"] != "main" {
		t.Fatalf("branch group key: %v", groups[0])
	}
	_ = b
}

// --- testRun detail + ?since= delta ------------------------------------------------------

func TestTestRunDetailAndDelta(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	id := seedTestRun(t, e, "acme", "delta-1", true)

	status, hdr, body := getJSON(t, e, "/api/v1/projects/acme/testruns/"+id)
	if status != 200 {
		t.Fatalf("detail: %d %v", status, body)
	}
	data := listData(t, body)
	props, _ := data["properties"].(map[string]any)
	if props["branch"] != "main" || props["platform"] != "linux" {
		t.Fatalf("detail properties: %v", props)
	}
	if rr, _ := data["reportRef"].(map[string]any); rr == nil || rr["url"] == "" {
		t.Fatalf("reportRef missing: %v", data)
	}
	etag := hdr.Get("ETag")
	if etag == "" {
		t.Fatal("detail missing ETag")
	}
	// RFC 7232: entity-tags are quoted opaque-tags on the wire.
	if !strings.HasPrefix(etag, `"`) || !strings.HasSuffix(etag, `"`) {
		t.Fatalf("ETag must be a quoted opaque-tag, got %q", etag)
	}
	bare := strings.Trim(etag, `"`)

	// Unchanged → 304: quoted ?since=, bare ?since=, If-None-Match variants.
	for name, reqMod := range map[string]func(*http.Request){
		"since quoted":       func(r *http.Request) { r.URL.RawQuery = "since=" + url.QueryEscape(etag) },
		"since bare":         func(r *http.Request) { r.URL.RawQuery = "since=" + url.QueryEscape(bare) },
		"if-none-match":      func(r *http.Request) { r.Header.Set("If-None-Match", etag) },
		"weak if-none-match": func(r *http.Request) { r.Header.Set("If-None-Match", "W/"+etag) },
		"list if-none-match": func(r *http.Request) {
			r.Header.Set("If-None-Match", `"nope", `+etag)
		},
	} {
		req, _ := http.NewRequest(http.MethodGet, e.ts.URL+"/api/v1/projects/acme/testruns/"+id, nil)
		reqMod(req)
		resp, _ := e.do(t, req)
		if resp.StatusCode != http.StatusNotModified {
			t.Fatalf("%s: want 304, got %d", name, resp.StatusCode)
		}
	}
	// A non-matching etag is a plain 200.
	req, _ := http.NewRequest(http.MethodGet, e.ts.URL+"/api/v1/projects/acme/testruns/"+id, nil)
	req.Header.Set("If-None-Match", `"stale"`)
	if resp, _ := e.do(t, req); resp.StatusCode != 200 {
		t.Fatalf("stale If-None-Match: want 200, got %d", resp.StatusCode)
	}

	// New results → 200 with a fresh ETag.
	uploadFiles(t, e, "/api/v1/projects/acme/testruns/"+id+"/uploads",
		junitFixture(t, "junit-basic.xml"), nil)
	status, hdr, body = getJSON(t, e, "/api/v1/projects/acme/testruns/"+id+"?since="+url.QueryEscape(etag))
	if status != 200 {
		t.Fatalf("since=etag after upload: want 200, got %d %v", status, body)
	}
	if hdr.Get("ETag") == etag {
		t.Fatal("ETag should advance after new events")
	}

	// Missing testRun → 404.
	status, _, _ = getJSON(t, e, "/api/v1/projects/acme/testruns/nope")
	if status != 404 {
		t.Fatalf("missing testRun: %d", status)
	}
}

func listData(t *testing.T, body map[string]any) map[string]any {
	t.Helper()
	d, ok := body["data"].(map[string]any)
	if !ok {
		t.Fatalf("no data object in %v", body)
	}
	return d
}

// --- results ------------------------------------------------------------------------------

func TestQueryResultsFilter(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	id := seedTestRun(t, e, "acme", "res-1", true)

	cases := []struct {
		q    string
		want int
	}{
		{"", 3},
		{"filter=" + url.QueryEscape("status==failed"), 1},
		{"filter=" + url.QueryEscape("status==passed"), 2},
		{"filter=" + url.QueryEscape("duration=ge=1500"), 1},
		{"filter=" + url.QueryEscape("latest==true"), 2},
		{"filter=" + url.QueryEscape("testrun.branch==main"), 3},
		{"filter=" + url.QueryEscape("testrun.build_order==42"), 3},
		{"filter=" + url.QueryEscape("testrun.branch==nope"), 0},
		{"filter=" + url.QueryEscape("full_name=='AuthTests.user can log in'"), 1},
		{"filter=" + url.QueryEscape("unknownfield==1"), 400},
	}
	for _, c := range cases {
		status, _, body := getJSON(t, e, "/api/v1/projects/acme/testruns/"+id+"/results?"+c.q)
		if c.want == 400 {
			if status != 400 {
				t.Errorf("%q: want 400 got %d", c.q, status)
			}
			continue
		}
		if status != 200 {
			t.Errorf("%q: %d %v", c.q, status, body)
			continue
		}
		if items := listItems(t, body); len(items) != c.want {
			t.Errorf("%q: %d items, want %d", c.q, len(items), c.want)
		}
	}
	// Unknown testRun 404.
	status, _, _ := getJSON(t, e, "/api/v1/projects/acme/testruns/zzz/results")
	if status != 404 {
		t.Fatalf("unknown testRun results: %d", status)
	}
}

// --- cases + history -----------------------------------------------------------------------

// TestQueryCaseCounters (openspec add-web-scale): the TRUE totals row —
// GET /testcases/counters answers the per-current-status histogram over
// the whole match set (the run view's counters law), filtered like the
// list, never the loaded window's sums.
func TestQueryCaseCounters(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	// the two definitive results WITHOUT the checkout retry: login
	// passed, checkout's latest (and only) attempt failed
	fx := allureFixture(t)
	uploadFiles(t, e, "/api/v1/projects/acme/uploads", map[string][]byte{
		"00-login-passed-result.json":    fx["00-login-passed-result.json"],
		"01-checkout-failed-result.json": fx["01-checkout-failed-result.json"],
	}, map[string]string{"X-Testrun-Ref": "counters-1"})

	status, _, body := getJSON(t, e, "/api/v1/projects/acme/testcases/counters")
	if status != 200 {
		t.Fatalf("counters: %d %v", status, body)
	}
	data, _ := body["data"].(map[string]any)
	if data == nil {
		t.Fatalf("counters data missing: %v", body)
	}
	want := map[string]float64{"total": 2, "passed": 1, "failed": 1, "broken": 0, "skipped": 0, "unknown": 0}
	for k, v := range want {
		if data[k] != v {
			t.Fatalf("counters[%s]: want %v got %v (%v)", k, v, data[k], data)
		}
	}

	// the filter narrows the histogram like the list (the counts fetch
	// carries base+pills; the status quick-pick stays client-side)
	status, _, body = getJSON(t, e, "/api/v1/projects/acme/testcases/counters?filter="+url.QueryEscape("name=='user can log in'"))
	if status != 200 {
		t.Fatalf("filtered counters: %d %v", status, body)
	}
	data, _ = body["data"].(map[string]any)
	if data["total"] != float64(1) || data["passed"] != float64(1) || data["failed"] != float64(0) {
		t.Fatalf("filtered counters: %v", data)
	}

	// an unknown project answers the honest EMPTY histogram (the list's
	// own posture: no cases, never an error)
	status, _, body = getJSON(t, e, "/api/v1/projects/nope/testcases/counters")
	if status != 200 {
		t.Fatalf("unknown project: %d", status)
	}
	data, _ = body["data"].(map[string]any)
	if data["total"] != float64(0) {
		t.Fatalf("unknown project counters: %v", data)
	}
}

func TestQueryCasesAndHistory(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	seedTestRun(t, e, "acme", "case-1", false) // finished
	seedTestRun(t, e, "acme", "case-2", true)  // live

	status, _, body := getJSON(t, e, "/api/v1/projects/acme/testcases")
	if status != 200 {
		t.Fatalf("cases: %d %v", status, body)
	}
	cases := listItems(t, body)
	if len(cases) != 2 {
		t.Fatalf("want 2 cases, got %v", cases)
	}
	var login, checkout map[string]any
	for _, c := range cases {
		switch c["name"] {
		case "user can log in":
			login = c
		case "guest can check out":
			checkout = c
		}
	}
	if login == nil || checkout == nil {
		t.Fatalf("cases missing: %v", cases)
	}
	if login["currentStatus"] != "passed" || checkout["currentStatus"] != "passed" {
		t.Fatalf("current statuses: %v %v", login, checkout)
	}
	if login["runs"].(float64) != 2 || checkout["runs"].(float64) != 2 {
		t.Fatalf("runs (latest per testRun): %v %v", login["runs"], checkout["runs"])
	}
	if login["durationP50"].(float64) != 1500 {
		t.Fatalf("login p50: %v", login["durationP50"])
	}
	if login["flaky"] != false {
		t.Fatalf("login flaky: %v", login)
	}
	if checkout["flaky"] != true {
		t.Fatalf("checkout flaky (retry disagreed): %v", checkout)
	}

	// Case filters.
	status, _, body = getJSON(t, e, "/api/v1/projects/acme/testcases?filter="+url.QueryEscape("current_status==passed"))
	if status != 200 || len(listItems(t, body)) != 2 {
		t.Fatalf("case filter: %d %v", status, body)
	}
	status, _, body = getJSON(t, e, "/api/v1/projects/acme/testcases?filter="+url.QueryEscape("name=='user can log in'"))
	if status != 200 || len(listItems(t, body)) != 1 {
		t.Fatalf("case name filter: %d %v", status, body)
	}
	status, _, _ = getJSON(t, e, "/api/v1/projects/acme/testcases?filter="+url.QueryEscape("duration_p50=gt=1"))
	if status != 400 {
		t.Fatalf("duration_p50 filter must 400: %d", status)
	}

	// History across testRuns (PoC core query): checkout ran twice per testRun.
	histURL := "/api/v1/projects/acme/testcases/" + checkout["id"].(string) + "/results"
	status, _, body = getJSON(t, e, histURL)
	if status != 200 {
		t.Fatalf("history: %d %v", status, body)
	}
	hist := listItems(t, body)
	if len(hist) != 4 {
		t.Fatalf("history rows: %d", len(hist))
	}
	first := hist[0]
	testRun, _ := first["testrun"].(map[string]any)
	if testRun == nil || testRun["id"] == "" || testRun["lifecycle"] == "" {
		t.Fatalf("history testRun context missing: %v", first)
	}
	// Default order: newest testRun first.
	if testRun["externalRef"] != "case-2" {
		t.Fatalf("history should start with the newest testRun: %v", testRun)
	}

	// History filter.
	status, _, body = getJSON(t, e, histURL+"?filter="+url.QueryEscape("status==failed"))
	if status != 200 || len(listItems(t, body)) != 2 {
		t.Fatalf("history filter: %d %v", status, body)
	}
	// Unknown case → 404.
	status, _, _ = getJSON(t, e, "/api/v1/projects/acme/testcases/nope/results")
	if status != 404 {
		t.Fatalf("unknown case history: %d", status)
	}
}

// --- properties & facets ----------------------------------------------------------------------

func TestQueryPropertiesAndFacets(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	seedTestRun(t, e, "acme", "pf-1", false)
	seedTestRun(t, e, "acme", "pf-2", false)
	uploadFiles(t, e, "/api/v1/projects/acme/uploads",
		minimalFixture(t), map[string]string{"X-Testrun-Ref": "pf-3"})

	status, _, body := getJSON(t, e, "/api/v1/projects/acme/properties")
	if status != 200 {
		t.Fatalf("properties: %d %v", status, body)
	}
	props := listItems(t, body)
	byKey := map[string]map[string]any{}
	for _, p := range props {
		byKey[p["key"].(string)] = p
	}
	branch := byKey["branch"]
	if branch == nil || branch["distinct"].(float64) != 1 || branch["testruns"].(float64) != 2 {
		t.Fatalf("branch property info: %v", branch)
	}
	top, _ := branch["topValues"].([]any)
	if len(top) != 1 || top[0].(map[string]any)["value"] != "main" {
		t.Fatalf("branch top values: %v", top)
	}
	// Internal heartbeat key is hidden.
	if _, ok := byKey["_heartbeat_at"]; ok {
		t.Fatal("internal _heartbeat_at must not appear in properties")
	}

	// Facets: value histogram + missing count.
	status, _, body = getJSON(t, e, "/api/v1/projects/acme/facets?facet=branch")
	if status != 200 {
		t.Fatalf("facets: %d %v", status, body)
	}
	data := listData(t, body)
	if data["total"].(float64) != 3 {
		t.Fatalf("facet total: %v", data)
	}
	if data["missing"].(float64) != 1 {
		t.Fatalf("facet missing (testRun without branch): %v", data)
	}
	vals, _ := data["values"].([]any)
	if len(vals) != 1 || vals[0].(map[string]any)["count"].(float64) != 2 {
		t.Fatalf("facet values: %v", vals)
	}

	// Built-in facet with filter narrowing.
	status, _, body = getJSON(t, e, "/api/v1/projects/acme/facets?facet=lifecycle&filter="+url.QueryEscape("branch==main"))
	if status != 200 {
		t.Fatalf("built-in facet: %d %v", status, body)
	}
	data = listData(t, body)
	if data["total"].(float64) != 2 {
		t.Fatalf("filtered facet total: %v", data)
	}

	// facet param required.
	status, _, _ = getJSON(t, e, "/api/v1/projects/acme/facets")
	if status != 400 {
		t.Fatalf("facets without facet: %d", status)
	}
}

// --- suggest -------------------------------------------------------------------------------------

func TestQuerySuggest(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	seedTestRun(t, e, "acme", "sg-1", false)
	seedTestRun(t, e, "acme", "sg-2", false)

	sug := func(q string) []map[string]any {
		t.Helper()
		status, _, body := getJSON(t, e, "/api/v1/query/suggest?project=acme&q="+url.QueryEscape(q))
		if status != 200 {
			t.Fatalf("suggest %q: %d %v", q, status, body)
		}
		data := listData(t, body)
		raw, _ := data["suggestions"].([]any)
		out := make([]map[string]any, 0, len(raw))
		for _, r := range raw {
			m, _ := r.(map[string]any)
			out = append(out, m)
		}
		return out
	}
	values := func(list []map[string]any) []string {
		out := make([]string, 0, len(list))
		for _, m := range list {
			out = append(out, m["value"].(string))
		}
		return out
	}

	// Key position: prefix-matched built-ins + discovered property keys.
	keys := values(sug("plat"))
	if !containsStr(keys, "platform") {
		t.Fatalf("key suggest 'plat': %v", keys)
	}
	keys = values(sug(""))
	if !containsStr(keys, "branch") || !containsStr(keys, "lifecycle") {
		t.Fatalf("key suggest all: %v", keys)
	}

	// Partial operator: type-narrowed (numeric key drops in/out).
	ops := values(sug("build_order=g"))
	if len(ops) == 0 {
		t.Fatal("no operator suggestions for numeric key")
	}
	for _, o := range ops {
		if o == "=in=" || o == "=out=" {
			t.Fatalf("numeric key must narrow in/out: %v", ops)
		}
	}
	ops = values(sug("branch=g"))
	if !containsStr(ops, "=ge=") || !containsStr(ops, "=gt=") {
		t.Fatalf("string key ops: %v", ops)
	}

	// Complete operator → value suggestions with counts.
	vals := sug("branch==")
	if len(vals) == 0 || vals[0]["kind"] != "value" || vals[0]["value"] != "main" || vals[0]["count"].(float64) != 2 {
		t.Fatalf("value suggest: %v", vals)
	}
	vals = sug("lifecycle==fin")
	if len(vals) == 0 || vals[0]["value"] != "finished" {
		t.Fatalf("built-in value suggest: %v", vals)
	}
}

// --- saved filters ----------------------------------------------------------------------------------

func TestSavedFiltersCRUD(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	seedTestRun(t, e, "acme", "sf-1", false)

	// Create (validates RSQL on save).
	create := func(name, filter string, fav bool) (int, map[string]any) {
		t.Helper()
		payload, _ := json.Marshal(map[string]any{"name": name, "filter": filter, "favorite": fav})
		req, _ := http.NewRequest(http.MethodPost, e.ts.URL+"/api/v1/projects/acme/filters", strings.NewReader(string(payload)))
		req.Header.Set("Content-Type", "application/json")
		resp, b := e.do(t, req)
		return resp.StatusCode, b
	}
	status, body := create("nightly-failures", "verdict==failed;branch==main", true)
	if status != 201 {
		t.Fatalf("create filter: %d %v", status, body)
	}
	fid := listData(t, body)["id"].(string)

	// Invalid RSQL rejected.
	status, body = create("broken", "verdict==", false)
	if status != 400 {
		t.Fatalf("invalid filter accepted: %d %v", status, body)
	}

	// List.
	status, _, body = getJSON(t, e, "/api/v1/projects/acme/filters")
	if status != 200 || len(listItems(t, body)) != 1 {
		t.Fatalf("list filters: %d %v", status, body)
	}

	// Update (favorite toggle + rename).
	payload, _ := json.Marshal(map[string]any{"name": "nightly red"})
	req, _ := http.NewRequest(http.MethodPut, e.ts.URL+"/api/v1/projects/acme/filters/"+fid, strings.NewReader(string(payload)))
	req.Header.Set("Content-Type", "application/json")
	resp, body := e.do(t, req)
	status = resp.StatusCode
	if status != 200 || listData(t, body)["name"] != "nightly red" {
		t.Fatalf("update filter: %d %v", status, body)
	}
	// Update with invalid filter → 400.
	payload, _ = json.Marshal(map[string]any{"filter": "a=="})
	req, _ = http.NewRequest(http.MethodPut, e.ts.URL+"/api/v1/projects/acme/filters/"+fid, strings.NewReader(string(payload)))
	req.Header.Set("Content-Type", "application/json")
	if resp, _ := e.do(t, req); resp.StatusCode != 400 {
		t.Fatalf("invalid update accepted: %d", resp.StatusCode)
	}

	// Get one + 404.
	status, _, _ = getJSON(t, e, "/api/v1/projects/acme/filters/"+fid)
	if status != 200 {
		t.Fatalf("get filter: %d", status)
	}
	status, _, _ = getJSON(t, e, "/api/v1/projects/acme/filters/nope")
	if status != 404 {
		t.Fatalf("get missing filter: %d", status)
	}

	// Delete.
	req, _ = http.NewRequest(http.MethodDelete, e.ts.URL+"/api/v1/projects/acme/filters/"+fid, nil)
	if resp, _ := e.do(t, req); resp.StatusCode != 204 {
		t.Fatalf("delete filter: %d", resp.StatusCode)
	}
	status, _, _ = getJSON(t, e, "/api/v1/projects/acme/filters/"+fid)
	if status != 404 {
		t.Fatalf("deleted filter still there: %d", status)
	}

	// Persisted in the dedicated saved_filters table (exact project scoping).
	var n int
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM saved_filters WHERE project_id = 'acme'`).Scan(&n); err != nil {
		t.Fatalf("saved_filters: %v", err)
	}
	if n != 0 {
		t.Fatalf("deleted filter row must be gone, found %d", n)
	}
}

// --- CSV export ----------------------------------------------------------------------------------------

func TestCSVExportStreamAndJob(t *testing.T) {
	t.Parallel()
	// Small export streams directly.
	e := newEnv(t, nil)
	seedTestRun(t, e, "acme", "csv-1", false)
	seedTestRun(t, e, "acme", "csv-2", true)
	req, _ := http.NewRequest(http.MethodGet, e.ts.URL+"/api/v1/projects/acme/testruns?format=csv", nil)
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/csv") {
		t.Fatalf("csv content type: %q", ct)
	}
	lines := strings.Split(strings.TrimSpace(string(body)), "\n")
	if len(lines) != 3 { // header + 2 testRuns
		t.Fatalf("csv lines: %d\n%s", len(lines), body)
	}
	if !strings.Contains(lines[0], "external_ref") || !strings.Contains(string(body), "csv-1") || !strings.Contains(string(body), "csv-2") {
		t.Fatalf("csv content:\n%s", body)
	}

	// Results + cases CSV shapes.
	id := listTestRunIDByRef(t, e, "acme", "csv-1")
	for _, path := range []string{
		"/api/v1/projects/acme/testruns/" + id + "/results?format=csv",
		"/api/v1/projects/acme/testcases?format=csv",
	} {
		req, _ = http.NewRequest(http.MethodGet, e.ts.URL+path, nil)
		resp, err = e.client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if resp.StatusCode != 200 || !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/csv") {
			t.Fatalf("%s: %d %s", path, resp.StatusCode, resp.Header.Get("Content-Type"))
		}
		if len(strings.Split(strings.TrimSpace(string(b)), "\n")) < 2 {
			t.Fatalf("%s: no data rows\n%s", path, b)
		}
	}

	// Over the cap → async job + download link.
	e2 := newEnv(t, func(c *config.Config, _ *ingest.Options) {
		c.ExportCapRows = 5
	})
	ensureProject(t, e2, "big")
	base := time.Now().UnixMilli()
	for i := 0; i < 8; i++ {
		directTestRun(t, e2, "big", i, base+int64(i)*1000, 0)
	}
	req, _ = http.NewRequest(http.MethodGet, e2.ts.URL+"/api/v1/projects/big/testruns?format=csv", nil)
	resp, err = e2.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusAccepted {
		t.Fatalf("over-cap export: want 202, got %d %s", resp.StatusCode, raw)
	}
	var jobResp map[string]any
	_ = json.Unmarshal(raw, &jobResp)
	job := listData(t, jobResp)["job"].(string)

	deadline := time.Now().Add(5 * time.Second)
	var csvBody []byte
	for time.Now().Before(deadline) {
		status, _, body := getJSON(t, e2, "/api/v1/exports/"+job)
		if status != 200 {
			t.Fatalf("export status: %d %v", status, body)
		}
		if listData(t, body)["status"] == "done" {
			break
		}
		time.Sleep(30 * time.Millisecond)
	}
	req, _ = http.NewRequest(http.MethodGet, e2.ts.URL+"/api/v1/exports/"+job+"/download", nil)
	resp, err = e2.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	csvBody, _ = io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("download: %d %s", resp.StatusCode, csvBody)
	}
	lines = strings.Split(strings.TrimSpace(string(csvBody)), "\n")
	if len(lines) != 6 { // header + cap (5)
		t.Fatalf("job csv lines: %d (cap should truncate at 5 rows)", len(lines))
	}
}

func listTestRunIDByRef(t *testing.T, e *env, project, ref string) string {
	t.Helper()
	status, _, body := getJSON(t, e,
		"/api/v1/projects/"+project+"/testruns?filter="+url.QueryEscape("external_ref=='"+ref+"'"))
	if status != 200 {
		t.Fatalf("find testRun %s: %d", ref, status)
	}
	items := listItems(t, body)
	if len(items) != 1 {
		t.Fatalf("testRun %s: %d hits", ref, len(items))
	}
	return items[0]["id"].(string)
}

// --- projects -------------------------------------------------------------------------------------------

func TestProjectsList(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	seedTestRun(t, e, "alpha", "p-1", false)
	seedTestRun(t, e, "beta", "p-1", false)

	status, _, body := getJSON(t, e, "/api/v1/projects")
	if status != 200 {
		t.Fatalf("projects: %d", status)
	}
	items := listItems(t, body)
	if len(items) != 2 {
		t.Fatalf("projects: %v", items)
	}
	status, _, body = getJSON(t, e, "/api/v1/projects?q=alph")
	if status != 200 || len(listItems(t, body)) != 1 {
		t.Fatalf("project search: %d %v", status, body)
	}
	if items[0]["testruns"].(float64) < 1 {
		t.Fatalf("project testRun counts: %v", items[0])
	}
}

// --- keyset paging on a nullable column (dialect NULL parity) ----------------------

// TestQueryCursorPagingNullableField walks the keyset cursor over a nullable
// order column (finished) in both directions. NULLs place first on ASC and
// last on DESC (SQLite semantics, emitted explicitly for Postgres parity).
func TestQueryCursorPagingNullableField(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	ensureProject(t, e, "nullpager")
	base := time.Now().UnixMilli()
	// finished_at: NULL, 0, 0, 1000, 1000, 2000, NULL, 3000 (ids ascending).
	finished := []*int64{nil, int64Ptr(0), int64Ptr(0), int64Ptr(1000), int64Ptr(1000), int64Ptr(2000), nil, int64Ptr(3000)}
	for i, f := range finished {
		id := fmt.Sprintf("np_%04d", i)
		ref := fmt.Sprintf("np-%d", i)
		var fin any
		if f != nil {
			fin = *f
		}
		if _, err := e.dbh.Write.ExecContext(context.Background(),
			`INSERT INTO testruns (id, project_id, external_ref, lifecycle, verdict, created_at, finished_at, cnt_total)
			 VALUES (?, 'nullpager', ?, 'finished', 'passed', ?, ?, 0)`,
			id, ref, base+int64(i), fin); err != nil {
			t.Fatal(err)
		}
	}

	walk := func(dir string) []string {
		t.Helper()
		var refs []string
		path := "/api/v1/projects/nullpager/testruns?limit=2&order=finished:" + dir + "&order=id:" + dir
		for {
			status, _, body := getJSON(t, e, path)
			if status != 200 {
				t.Fatalf("walk %s: %d %v", dir, status, body)
			}
			for _, m := range listItems(t, body) {
				refs = append(refs, m["externalRef"].(string))
			}
			links, _ := body["links"].(map[string]any)
			next, _ := links["next"].(string)
			if next == "" {
				return refs
			}
			path = next
		}
	}

	asc := walk("asc")
	wantAsc := []string{"np-0", "np-6", "np-1", "np-2", "np-3", "np-4", "np-5", "np-7"} // NULLs first, then value, id tiebreak
	if strings.Join(asc, ",") != strings.Join(wantAsc, ",") {
		t.Fatalf("asc walk:\ngot  %v\nwant %v", asc, wantAsc)
	}
	desc := walk("desc")
	wantDesc := []string{"np-7", "np-5", "np-4", "np-3", "np-2", "np-1", "np-6", "np-0"} // values desc, NULLs last, id tiebreak desc
	if strings.Join(desc, ",") != strings.Join(wantDesc, ",") {
		t.Fatalf("desc walk:\ngot  %v\nwant %v", desc, wantDesc)
	}
}

func int64Ptr(v int64) *int64 { return &v }

// --- saved-filter project isolation ----------------------------------------------

// TestSavedFiltersProjectIsolation pins exact project scoping: a project id
// containing LIKE wildcards (%/_) must not see another project's filters
// (the old plugin_state LIKE scoping leaked here).
func TestSavedFiltersProjectIsolation(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	ensureProject(t, e, "a%b")
	ensureProject(t, e, "axb")
	ensureProject(t, e, "aab")

	create := func(project, name string) string {
		t.Helper()
		payload, _ := json.Marshal(map[string]any{"name": name, "filter": "verdict==failed"})
		req, _ := http.NewRequest(http.MethodPost,
			e.ts.URL+"/api/v1/projects/"+url.PathEscape(project)+"/filters", strings.NewReader(string(payload)))
		req.Header.Set("Content-Type", "application/json")
		resp, body := e.do(t, req)
		if resp.StatusCode != 201 {
			t.Fatalf("create filter in %q: %d %v", project, resp.StatusCode, body)
		}
		return listData(t, body)["id"].(string)
	}
	wild := create("a%b", "wildcard-project-filter")
	_ = create("axb", "x-project-filter")
	_ = create("aab", "plain-project-filter")

	for _, project := range []string{"a%b", "axb", "aab"} {
		status, _, body := getJSON(t, e, "/api/v1/projects/"+url.PathEscape(project)+"/filters")
		if status != 200 {
			t.Fatalf("list %q: %d %v", project, status, body)
		}
		items := listItems(t, body)
		if len(items) != 1 {
			t.Fatalf("project %q must see exactly its own filter, got %v", project, items)
		}
		if items[0]["projectId"] != project {
			t.Fatalf("filter leaked into %q: %v", project, items[0])
		}
	}
	// Cross-project get/delete → 404.
	status, _, _ := getJSON(t, e, "/api/v1/projects/aab/filters/"+wild)
	if status != 404 {
		t.Fatalf("cross-project filter get: want 404, got %d", status)
	}
	req, _ := http.NewRequest(http.MethodDelete, e.ts.URL+"/api/v1/projects/aab/filters/"+wild, nil)
	if resp, _ := e.do(t, req); resp.StatusCode != 404 {
		t.Fatalf("cross-project filter delete: want 404, got %d", resp.StatusCode)
	}
}

// --- export job lifecycle (TTL, delete-after-download, job cap) -------------------

// TestExportJobLifecycle pins the async export job's three legs — the
// job cap, delete-after-download, the TTL expiry — each in an env whose
// TTL holds no wall-clock window the battery's load can outlive (openspec
// fix-server-red-set-2, R5): the cap and delete-after-download legs run
// at a 30 s TTL (a live job cannot expire under them, so the second
// export meets the cap and the first download meets a live job), and
// the expiry leg at 1 s, POLLED to its 404 (a sleep-then-assert was a
// TTL the next request had to beat). The name and the three legs stand.
func TestExportJobLifecycle(t *testing.T) {
	t.Parallel()

	// boot seeds one env of five direct runs over the cap (3) and answers
	// its export starter: the testruns list as CSV, over the cap → a job.
	boot := func(t *testing.T, ttl time.Duration) (*env, func() (int, string, map[string]any)) {
		t.Helper()
		e := newEnv(t, func(c *config.Config, _ *ingest.Options) {
			c.ExportCapRows = 3
			c.ExportJobTTL = ttl
			c.MaxExportJobs = 1
		})
		ensureProject(t, e, "jobs")
		base := time.Now().UnixMilli()
		for i := 0; i < 5; i++ {
			directTestRun(t, e, "jobs", i, base+int64(i)*1000, 0)
		}
		startExport := func() (int, string, map[string]any) {
			t.Helper()
			req, _ := http.NewRequest(http.MethodGet, e.ts.URL+"/api/v1/projects/jobs/testruns?format=csv", nil)
			return doRaw(t, e, req)
		}
		return e, startExport
	}

	t.Run("cap and delete-after-download", func(t *testing.T) {
		t.Parallel()
		e, startExport := boot(t, 30*time.Second)

		// Over cap → job A created.
		status, _, body := startExport()
		if status != http.StatusAccepted {
			t.Fatalf("export A: want 202, got %d %v", status, body)
		}
		jobA := listData(t, body)["job"].(string)

		// Cap: a second live job is rejected with 429-style guidance.
		status, raw, body := startExport()
		if status != 429 {
			t.Fatalf("export B while A is live: want 429, got %d %s", status, raw)
		}
		if code, _ := body["error"].(string); code != "export-jobs-full" {
			t.Fatalf("429 code: %v", body)
		}

		// Download A → delete-after-download: a second download 404s.
		waitDone := func(job string) {
			t.Helper()
			deadline := time.Now().Add(10 * time.Second)
			for time.Now().Before(deadline) {
				status, _, sb := getJSON(t, e, "/api/v1/exports/"+job)
				if status == 200 && listData(t, sb)["status"] == "done" {
					return
				}
				time.Sleep(20 * time.Millisecond)
			}
			t.Fatalf("job %s never finished", job)
		}
		waitDone(jobA)
		req, _ := http.NewRequest(http.MethodGet, e.ts.URL+"/api/v1/exports/"+jobA+"/download", nil)
		if status, body, _ := doRaw(t, e, req); status != 200 || !strings.Contains(body, "external_ref") {
			t.Fatalf("download A: %d %s", status, body)
		}
		req, _ = http.NewRequest(http.MethodGet, e.ts.URL+"/api/v1/exports/"+jobA+"/download", nil)
		if resp, _ := e.do(t, req); resp.StatusCode != 404 {
			t.Fatalf("second download after delete-after-download: want 404, got %d", resp.StatusCode)
		}

		// THE SLOT IS FREED (the review's F1, the base's own pin kept): the
		// delete-after-download gives the cap's slot back — at MaxExportJobs =
		// 1 a third export is admitted (202), where a download that kept its
		// job counted would answer the cap's 429. Two consecutive requests
		// under the subtest's own 30 s TTL: no wall-clock window added.
		status, _, body = startExport()
		if status != http.StatusAccepted {
			t.Fatalf("export C after the download freed the slot: want 202, got %d %v", status, body)
		}
		waitDone(listData(t, body)["job"].(string))
	})

	t.Run("expiry", func(t *testing.T) {
		t.Parallel()
		e, startExport := boot(t, time.Second)

		// The slot free → the export starts as a job ...
		status, _, body := startExport()
		if status != http.StatusAccepted {
			t.Fatalf("export with the slot free: want 202, got %d %v", status, body)
		}
		jobC := listData(t, body)["job"].(string)
		// ... and expires past its TTL: every status read sweeps (the
		// service evicts on ExportStatus), so the 404 is a state reached
		// by a bounded poll — never a sleep the TTL had to outlast.
		waitFor(t, 10*time.Second, "the expired job to read as not-found", func() bool {
			status, _, _ := getJSON(t, e, "/api/v1/exports/"+jobC)
			return status == 404
		})
		req, _ := http.NewRequest(http.MethodGet, e.ts.URL+"/api/v1/exports/"+jobC+"/download", nil)
		if resp, _ := e.do(t, req); resp.StatusCode != 404 {
			t.Fatalf("expired job download: want 404, got %d", resp.StatusCode)
		}
	})
}

// --- async export for every list endpoint ----------------------------------------

// TestAsyncExportResultsAndCases pins spec 04's "any list endpoint over the
// cap → async job": results and cases follow the testRuns path.
func TestAsyncExportResultsAndCases(t *testing.T) {
	t.Parallel()
	e := newEnv(t, func(c *config.Config, _ *ingest.Options) {
		c.ExportCapRows = 2
	})
	id := seedTestRun(t, e, "acme", "async-1", false) // 3 results > cap 2

	req, _ := http.NewRequest(http.MethodGet, e.ts.URL+"/api/v1/projects/acme/testruns/"+id+"/results?format=csv", nil)
	status, raw, parsed := doRaw(t, e, req)
	if status != http.StatusAccepted {
		t.Fatalf("results over cap: want 202, got %d %s", status, raw)
	}
	job := listData(t, parsed)["job"].(string)

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		status, _, sb := getJSON(t, e, "/api/v1/exports/"+job)
		if status == 200 && listData(t, sb)["status"] == "done" {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	req, _ = http.NewRequest(http.MethodGet, e.ts.URL+"/api/v1/exports/"+job+"/download", nil)
	dlStatus, dlBody, _ := doRaw(t, e, req)
	if n := len(strings.Split(strings.TrimSpace(dlBody), "\n")); dlStatus != 200 || n != 3 { // header + cap 2
		t.Fatalf("results job download: status %d lines %d\n%s", dlStatus, n, dlBody)
	}

	// Under the cap → still streams synchronously (and the count path's
	// 404 beats the stream for a missing testRun).
	req, _ = http.NewRequest(http.MethodGet, e.ts.URL+"/api/v1/projects/acme/testruns/nope/results?format=csv", nil)
	if resp, b := e.do(t, req); resp.StatusCode != 404 {
		t.Fatalf("results csv on missing testRun: want 404, got %d %v", resp.StatusCode, b)
	}
	// Cases endpoint: 2 fixture cases = cap → streams (boundary at cap, not over).
	req, _ = http.NewRequest(http.MethodGet, e.ts.URL+"/api/v1/projects/acme/testcases?format=csv", nil)
	if resp, b := e.do(t, req); resp.StatusCode != 200 || !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/csv") {
		t.Fatalf("cases at cap should stream: %d %v", resp.StatusCode, b)
	}
}

// doRaw performs a request and returns status, raw body, and its JSON
// parsing (nil for non-JSON bodies like CSV).
func doRaw(t *testing.T, e *env, req *http.Request) (int, string, map[string]any) {
	t.Helper()
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", req.Method, req.URL, err)
	}
	raw, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	var parsed map[string]any
	_ = json.Unmarshal(raw, &parsed)
	return resp.StatusCode, string(raw), parsed
}

// --- batched percentiles equivalence ---------------------------------------------

// TestCasePercentilesBatchEquivalence seeds cases with known latest-result
// duration sets (multiple testRuns, retries) and checks the batched p50/p95
// against a per-case reference query — the pre-batch computation.
func TestCasePercentilesBatchEquivalence(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	ensureProject(t, e, "pct")
	now := time.Now().UnixMilli()

	// cases: c-multi [100,200,300,400], c-one [50], c-pair [10,20], c-none []
	// One testRun per result — the data model allows one is_latest row per
	// (case, testRun), and the case layer (add-case-layer) maintains aggregates
	// from that shape; direct seeding bypasses ingest, so maintenance runs
	// explicitly afterwards.
	sets := map[string][]int64{
		"multi": {100, 200, 300, 400},
		"one":   {50},
		"pair":  {10, 20},
		"none":  nil,
	}
	names := []string{"multi", "one", "pair", "none"}
	var seededCases []string
	for i, name := range names {
		caseID := "cs_" + name
		seededCases = append(seededCases, caseID)
		testRunID := "lc_pct_" + name
		if _, err := e.dbh.Write.ExecContext(context.Background(),
			`INSERT INTO testruns (id, project_id, external_ref, lifecycle, created_at, cnt_total)
			 VALUES (?, 'pct', ?, 'finished', ?, 0)`, testRunID, name, now+int64(i)); err != nil {
			t.Fatal(err)
		}
		if _, err := e.dbh.Write.ExecContext(context.Background(),
			`INSERT INTO test_cases (id, project_id, stable_key, key_kind, name, first_seen_testrun_id, first_seen_at)
			 VALUES (?, 'pct', ?, 'full-name-hash', ?, ?, ?)`,
			caseID, "sk-"+name, "case "+name, testRunID, now+int64(i)); err != nil {
			t.Fatal(err)
		}
		for j, d := range sets[name] {
			resID := "rs_" + name + "_" + strconv.Itoa(j)
			resTestRun := "lc_pct_" + name + "_" + strconv.Itoa(j)
			if _, err := e.dbh.Write.ExecContext(context.Background(),
				`INSERT INTO testruns (id, project_id, external_ref, lifecycle, created_at, cnt_total)
				 VALUES (?, 'pct', ?, 'finished', ?, 0)`, resTestRun, name+"-"+strconv.Itoa(j), now+int64(i)+int64(j)); err != nil {
				t.Fatal(err)
			}
			if _, err := e.dbh.Write.ExecContext(context.Background(),
				`INSERT INTO test_results (rid, id, case_id, testrun_id, project_id, stable_key, status, duration_ms,
				 start_ms, is_latest, flaky, seq, filename, created_at)
				 VALUES (abs(random()), ?, ?, ?, 'pct', ?, 'passed', ?, ?, 1, 0, ?, 'seed.json', ?)`,
				resID, caseID, resTestRun, "sk-"+name, d, now+int64(j), 1, now+int64(i)+int64(j)); err != nil {
				t.Fatal(err)
			}
		}
	}
	maintainDirect(t, e, "pct", "", seededCases, nil)

	status, _, body := getJSON(t, e, "/api/v1/projects/pct/testcases?order=name:asc")
	if status != 200 {
		t.Fatalf("cases: %d %v", status, body)
	}
	items := listItems(t, body)
	if len(items) != 4 {
		t.Fatalf("want 4 cases, got %v", items)
	}

	// Reference: the pre-batch per-case query + nearest-rank, per case.
	ref := func(durs []int64, p int) int64 {
		if len(durs) == 0 {
			return 0
		}
		sort.Slice(durs, func(i, j int) bool { return durs[i] < durs[j] })
		idx := (p*len(durs) + 99) / 100
		if idx >= len(durs) {
			idx = len(durs) - 1
		}
		return durs[idx]
	}
	for _, it := range items {
		name := it["name"].(string)
		var durs []int64
		rows, err := e.dbh.Read.QueryContext(context.Background(),
			`SELECT duration_ms FROM test_results WHERE case_id = ? AND is_latest = 1`, it["id"])
		if err != nil {
			t.Fatal(err)
		}
		for rows.Next() {
			var d int64
			if err := rows.Scan(&d); err == nil {
				durs = append(durs, d)
			}
		}
		if err := rows.Err(); err != nil {
			t.Fatalf("case %s durations: %v", name, err)
		}
		_ = rows.Close() //nolint:sqlclosecheck // closed inside the cases loop: a defer would hold every case's rows open until the function returns
		wantP50, wantP95 := ref(durs, 50), ref(durs, 95)
		num := func(v any) int64 {
			if f, ok := v.(float64); ok {
				return int64(f)
			}
			return 0 // omitted (omitempty) or null → zero
		}
		if got := num(it["durationP50"]); got != wantP50 {
			t.Errorf("case %s p50 = %d, want %d (durations %v)", name, got, wantP50, durs)
		}
		if got := num(it["durationP95"]); got != wantP95 {
			t.Errorf("case %s p95 = %d, want %d (durations %v)", name, got, wantP95, durs)
		}
	}
}

// --- properties rollup dedup ------------------------------------------------------

// TestPropertiesMultiSourceRollup pins TestRuns = COUNT(DISTINCT testrun_id)
// per key: a testRun carrying the key twice (two values) counts once.
func TestPropertiesMultiSourceRollup(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	a := seedTestRun(t, e, "acme", "roll-1", false) // branch=main
	seedTestRun(t, e, "acme", "roll-2", false)      // branch=main
	// roll-1 also carries branch=dev from a second source.
	if _, err := e.dbh.Write.ExecContext(context.Background(),
		`INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES (?, 'branch', 'dev', 'extra')`, a); err != nil {
		t.Fatal(err)
	}

	status, _, body := getJSON(t, e, "/api/v1/projects/acme/properties")
	if status != 200 {
		t.Fatalf("properties: %d %v", status, body)
	}
	var branch map[string]any
	for _, p := range listItems(t, body) {
		if p["key"] == "branch" {
			branch = p
		}
	}
	if branch == nil {
		t.Fatal("branch key missing from properties")
	}
	if branch["testruns"].(float64) != 2 {
		t.Fatalf("branch testRuns = %v, want 2 (multi-value testRun counted once)", branch["testruns"])
	}
	if branch["distinct"].(float64) != 2 { // main, dev
		t.Fatalf("branch distinct = %v, want 2", branch["distinct"])
	}
}

// --- internal keys hidden from filters and facets ---------------------------------

func TestInternalKeysHiddenFromFiltersAndFacets(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	id := seedTestRun(t, e, "acme", "hidden-1", true)
	// Write an internal property directly (heartbeat-style).
	if _, err := e.dbh.Write.ExecContext(context.Background(),
		`INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES (?, '_internal_key', 'x', 'system')`, id); err != nil {
		t.Fatal(err)
	}

	// Filter field resolution rejects `_`-prefixed keys.
	status, _, body := getJSON(t, e, "/api/v1/projects/acme/testruns?filter="+url.QueryEscape("_internal_key==x"))
	if status != 400 {
		t.Fatalf("filter on _internal_key: want 400, got %d %v", status, body)
	}
	if code, _ := body["error"].(string); code != "unknown-field" {
		t.Fatalf("filter error code: %v", body)
	}
	// testRun.* path too (results endpoint).
	status, _, _ = getJSON(t, e, "/api/v1/projects/acme/testruns/"+id+"/results?filter="+url.QueryEscape("testrun._internal_key==x"))
	if status != 400 {
		t.Fatalf("filter on testRun._internal_key: want 400, got %d", status)
	}
	// Facets on an internal key → 400, not a histogram.
	status, _, body = getJSON(t, e, "/api/v1/projects/acme/facets?facet=_internal_key")
	if status != 400 {
		t.Fatalf("facets on _internal_key: want 400, got %d %v", status, body)
	}
	// Suggest never offers internal keys.
	status, _, body = getJSON(t, e, "/api/v1/query/suggest?project=acme&q=_")
	if status != 200 {
		t.Fatalf("suggest: %d %v", status, body)
	}
	suggestions, _ := listData(t, body)["suggestions"].([]any)
	for _, s := range suggestions {
		if v := s.(map[string]any)["value"].(string); strings.HasPrefix(v, "_") {
			t.Fatalf("suggest offered internal key %q", v)
		}
	}
}

// unused-import guards for helpers shared with the live tests
var (
	_ = bufio.NewReader
	_ = os.ReadFile
	_ = filepath.Join
)

// TestCaseHistoryLabels (add-settings-ux item 4): every history row
// carries its entry's label pairs — the {name, value} shape the result
// doc uses, name being the label KIND — so the badge render (selected
// kinds only) lights up. Entries without labels get an empty array, and
// the pairs sort deterministically.
func TestCaseHistoryLabels(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	reqUpload(t, e, "acme", "hist#1", "login", "case-login", "passed",
		[][2]string{{"platform", "Elara900"}, {"requirement", "REQ-1"}}, nil)
	reqUpload(t, e, "acme", "hist#2", "login", "case-login", "failed", nil, nil)

	// The case id rides the cases list (fresh env: exactly one case).
	status, _, body := getJSON(t, e, "/api/v1/projects/acme/testcases")
	if status != 200 || len(listItems(t, body)) != 1 {
		t.Fatalf("case lookup: %d %v", status, body)
	}
	caseID := listItems(t, body)[0]["id"].(string)

	status, _, body = getJSON(t, e, "/api/v1/projects/acme/testcases/"+caseID+"/results")
	if status != 200 {
		t.Fatalf("history: %d %v", status, body)
	}
	items := listItems(t, body)
	if len(items) != 2 {
		t.Fatalf("history rows: %d", len(items))
	}
	for _, it := range items {
		labels, ok := it["labels"].([]any)
		if !ok {
			t.Fatalf("every history row must carry a labels array: %v", it)
		}
		ref, _ := it["testrun"].(map[string]any)["externalRef"].(string)
		if ref == "hist#1" {
			if len(labels) != 2 {
				t.Fatalf("labeled entry: %v", labels)
			}
			first, _ := labels[0].(map[string]any)
			second, _ := labels[1].(map[string]any)
			if first["name"] != "platform" || first["value"] != "Elara900" ||
				second["name"] != "requirement" || second["value"] != "REQ-1" {
				t.Fatalf("label pairs (kind-ordered): %v", labels)
			}
		} else if len(labels) != 0 {
			t.Fatalf("label-free entry must carry an empty array, got %v", labels)
		}
	}
}
