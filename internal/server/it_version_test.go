// Integration tests for API versioning (spec 10): resolution-order matrix
// against a synthetic registry, echo/unsupported headers through the real
// server, and the golden fixture gate — a fixed scenario replayed per
// supported version and canonically compared (sorted keys, normalized
// floats, volatile fields scrubbed). The scenario spans the JSON surface,
// both CSV export variants (streaming under the cap, async 202 + job over
// it — the gate env pins the cap at one row to hit both with the fixture),
// and the health/projects envelopes; text/csv responses pin the header
// line + row count (values embed volatile ids/timestamps). Any diff reds
// the build; the remedy for an intentional one is the reviewed regen (in
// alpha a breaking change lands in every version; from the first customer,
// cut a dated version — the owner's ruling of 2026-12-02: "We are in alpha
// without customer, just add breaking api changes"). The red-probe test
// proves the gate actually reds.
package server_test

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/apiversion"
	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/server"
	"github.com/burgdev/testorama/internal/storage"
)

// updateGolden regenerates the fixture goldens and the OpenAPI artifact:
//
//	go test ./internal/server -update-golden
var updateGolden = flag.Bool("update-golden", false, "rewrite golden fixture/API files")

// --- resolution matrix ---------------------------------------------------------

// newVersionedEnv mirrors newEnv (it_test.go) but mounts a custom version
// registry + project default so the resolution matrix can exercise dated,
// removed and deprecated versions that the production registry does not
// have yet. Own helper, own file: the shared one stays untouched.
func newVersionedEnv(t *testing.T, reg *apiversion.Registry, deflt string) *env {
	t.Helper()
	dir := t.TempDir()
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	st, err := storage.NewFS(filepath.Join(dir, "objects"))
	if err != nil {
		t.Fatalf("open storage: %v", err)
	}
	cfg := &config.Config{
		Addr:               ":0",
		DBURL:              "sqlite://" + filepath.Join(dir, "test.db"),
		StorageURL:         "fs://" + filepath.Join(dir, "objects"),
		DiskCapRatio:       0.90,
		AutoCreateProjects: true,
		Limits: config.Limits{
			MaxBodyBytes:      100 << 20,
			MaxFileBytes:      50 << 20,
			MaxMultipartParts: 20000,
			ZipBombFactor:     10,
		},
	}
	svc := ingest.NewService(d, st, ingest.Options{
		AutoCreateProjects: true,
		DiskCapRatio:       cfg.DiskCapRatio,
		Disk:               ops.NewChecker(filepath.Join(dir, "objects")),
	})
	srv := server.NewWithVersions(cfg, d, st, svc, nil, reg, deflt)
	t.Cleanup(func() { _ = d.Close() }) // registered before serveEnv: runs after the listener and the server closed
	ts := serveEnv(t, srv)
	return &env{ts: ts, dbh: d, store: st, svc: svc, client: ts.Client()}
}

// verGet issues one request against /api/v1/health with an optional
// Testorama-Version header and returns the status + selected headers.
func verGet(t *testing.T, e *env, version string) (int, http.Header) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, e.ts.URL+"/api/v1/health", nil)
	if err != nil {
		t.Fatal(err)
	}
	if version != "" {
		req.Header.Set(apiversion.HeaderVersion, version)
	}
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	_, _ = io.Copy(io.Discard, resp.Body)
	return resp.StatusCode, resp.Header
}

func matrixRegistry() *apiversion.Registry {
	return apiversion.New(
		[]apiversion.Version{
			{Code: "2024-03-01", Released: "2024-03-01"},
			{Code: "2024-09-01", Released: "2024-09-01", Deprecated: true, Sunset: "2025-09-01"},
		},
		[]apiversion.Version{{Code: "2023-06-01", Released: "2023-06-01"}},
	)
}

func TestAPIVersionResolutionOrderMatrix(t *testing.T) {
	t.Parallel()
	e := newVersionedEnv(t, matrixRegistry(), "2024-03-01")

	// No header → project default.
	code, h := verGet(t, e, "")
	if code != 200 || h.Get(apiversion.HeaderVersion) != "2024-03-01" {
		t.Fatalf("default: code=%d echo=%q", code, h.Get(apiversion.HeaderVersion))
	}
	// Header beats default.
	code, h = verGet(t, e, "2024-09-01")
	if code != 200 || h.Get(apiversion.HeaderVersion) != "2024-09-01" {
		t.Fatalf("header beats default: code=%d echo=%q", code, h.Get(apiversion.HeaderVersion))
	}
	// Explicit latest header also wins.
	code, h = verGet(t, e, "latest")
	if code != 200 || h.Get(apiversion.HeaderVersion) != "latest" {
		t.Fatalf("explicit latest: code=%d echo=%q", code, h.Get(apiversion.HeaderVersion))
	}
	// Unknown header → 400 + the supported list; no echo (no effective version).
	code, h = verGet(t, e, "1999-01-01")
	if code != 400 {
		t.Fatalf("unknown header: code=%d", code)
	}
	if got := h.Get(apiversion.HeaderSupported); got != "2024-03-01, 2024-09-01, latest" {
		t.Fatalf("Supported-Versions = %q", got)
	}
	if h.Get(apiversion.HeaderVersion) != "" {
		t.Fatal("a rejected request must not echo an effective version")
	}
	// A header naming a removed version is rejected the same way (headers
	// are explicit — no flooring).
	code, h = verGet(t, e, "2023-06-01")
	if code != 400 || h.Get(apiversion.HeaderSupported) == "" {
		t.Fatalf("removed header: code=%d supported=%q", code, h.Get(apiversion.HeaderSupported))
	}

	// No header, no default → latest.
	eLatest := newVersionedEnv(t, matrixRegistry(), "")
	code, h = verGet(t, eLatest, "")
	if code != 200 || h.Get(apiversion.HeaderVersion) != "latest" {
		t.Fatalf("latest fallback: code=%d echo=%q", code, h.Get(apiversion.HeaderVersion))
	}
}

func TestAPIVersionFloorAndDeprecationThroughServer(t *testing.T) {
	t.Parallel()
	// Project default pinned to a removed version floors to the oldest
	// supported version and marks the response (spec 10 removal policy —
	// this is the path key pins will take when add-auth-config lands).
	e := newVersionedEnv(t, matrixRegistry(), "2023-06-01")
	code, h := verGet(t, e, "")
	if code != 200 || h.Get(apiversion.HeaderVersion) != "2024-03-01" ||
		h.Get(apiversion.HeaderFloored) != "2023-06-01" {
		t.Fatalf("floored default: code=%d headers=%v", code, h)
	}

	// Deprecated effective version signals deprecation + sunset.
	code, h = verGet(t, e, "2024-09-01")
	if code != 200 || h.Get(apiversion.HeaderDeprecated) != "2024-09-01" ||
		h.Get(apiversion.HeaderSunset) != "2025-09-01" {
		t.Fatalf("deprecation: code=%d headers=%v", code, h)
	}
}

func TestAPIVersionEchoOnEveryAPIResponse(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	checks := []struct {
		name string
		run  func() (*http.Response, error)
	}{
		{"health", func() (*http.Response, error) { return e.client.Get(e.ts.URL + "/api/v1/health") }},
		{"projects list", func() (*http.Response, error) { return e.client.Get(e.ts.URL + "/api/v1/projects") }},
		{"testRun create", func() (*http.Response, error) {
			return e.client.Post(e.ts.URL+"/api/v1/projects/echoproj/testruns",
				"application/json", strings.NewReader(`{"external_ref":"echo-1"}`))
		}},
		{"handler 404 (batch)", func() (*http.Response, error) {
			return e.client.Get(e.ts.URL + "/api/v1/uploads/nope")
		}},
		{"mux 404 (unknown path)", func() (*http.Response, error) {
			return e.client.Get(e.ts.URL + "/api/v1/nope")
		}},
		{"handler 400 (bad json)", func() (*http.Response, error) {
			return e.client.Post(e.ts.URL+"/api/v1/projects/echoproj/testruns",
				"application/json", strings.NewReader("{"))
		}},
		{"unsupported version 400 (no echo — no effective version)", func() (*http.Response, error) {
			req, _ := http.NewRequest(http.MethodGet, e.ts.URL+"/api/v1/health", nil)
			req.Header.Set(apiversion.HeaderVersion, "1999-01-01")
			return e.client.Do(req)
		}},
	}
	for _, c := range checks {
		resp, err := c.run()
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		_ = resp.Body.Close()
		want := "latest"
		if strings.Contains(c.name, "no echo") {
			want = ""
		}
		if got := resp.Header.Get(apiversion.HeaderVersion); got != want {
			t.Errorf("%s: echo = %q, want %q", c.name, got, want)
		}
	}

	// The /files read path is not part of the versioned API: no echo.
	resp, err := e.client.Get(e.ts.URL + "/files/nowhere")
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.Header.Get(apiversion.HeaderVersion) != "" {
		t.Error("/files must not carry the version echo header")
	}
}

func TestAPIVersionUnknownHeaderBody(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	req, _ := http.NewRequest(http.MethodGet, e.ts.URL+"/api/v1/health", nil)
	req.Header.Set(apiversion.HeaderVersion, "2020-01-01")
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != 400 {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	if got := resp.Header.Get(apiversion.HeaderSupported); got != "2026-11-09, latest" {
		t.Fatalf("Supported-Versions = %q, want 2026-11-09, latest", got)
	}
	var body map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body["error"] != "unsupported-version" {
		t.Fatalf("error code = %v", body["error"])
	}
	if g, _ := body["guidance"].(string); !strings.Contains(g, "latest") || !strings.Contains(g, "2026-11-09") {
		t.Fatalf("guidance should list supported versions: %v", body)
	}
}

// --- golden fixture gate ---------------------------------------------------------

// gateScrub is the explicit volatile-field list (spec 10): server-generated
// ids and clock timestamps change between runs even with identical input;
// fixture-stable values (startMs/stopMs, content hashes, counters, seqs)
// stay in the golden to keep the gate sharp.
var gateScrub = map[string]bool{
	"id": true, "testrunId": true, "batchId": true, "caseId": true, "firstSeenTestRunId": true,
	// retryOf names another result id: the deterministic res_ mint embeds
	// the mint-time timestamp (add-orgs-tenancy rule 2), so it is volatile
	// between runs exactly like id (the pre-tenancy pure-hash ids were
	// time-independent, which is why this was not scrubbed before).
	"retryOf":   true,
	"createdAt": true, "updatedAt": true, "finishedAt": true, "heartbeatAt": true,
	"lastSeen": true, "firstSeen": true,
	"lastTestRunAt": true, // projects list embeds the newest testRun timestamp
	"next":          true, // keyset cursor encodes volatile timestamps
	// async export job envelopes embed the volatile job id in several
	// fields; the envelope shape (not the id) is the contract
	"job": true, "statusUrl": true, "downloadUrl": true,
}

// gateStep is one scenario request. The scenario is fixed: identical input
// every run, replayed per supported version.
type gateStep struct {
	name    string
	method  string
	path    string // {testRun}/{batch}/{case}/{export} instantiated from captures
	query   string
	headers map[string]string
	body    []byte
	files   func(t *testing.T) map[string][]byte // multipart when set
	capture func(t *testing.T, body map[string]any, vars map[string]string)
	// waitFor, when set, retries the request (bounded) until it returns
	// true on the decoded body — for the async export job's terminal state.
	waitFor func(body map[string]any) bool
	// postProcess mutates the canonicalized gate response after the step,
	// for fields that are legitimately racy at response time.
	postProcess func(t *testing.T, resp *gateResp)
}

func gateScenario() []gateStep {
	return []gateStep{
		{name: "health", method: "GET", path: "/api/v1/health"},
		{name: "create-testRun", method: "POST", path: "/api/v1/projects/gateproj/testruns",
			body: []byte(`{"external_ref":"gate-1","title":"Fixture gate"}`),
			capture: func(t *testing.T, body map[string]any, vars map[string]string) {
				if id, _ := body["id"].(string); id != "" {
					vars["{testRun}"] = id
				} else {
					t.Fatal("create-testRun: no id")
				}
			}},
		{name: "heartbeat", method: "POST", path: "/api/v1/projects/gateproj/testruns/{testRun}/heartbeat"},
		{name: "batch-upload", method: "POST", path: "/api/v1/projects/gateproj/uploads", query: "live=1",
			headers: map[string]string{"X-Testrun-Ref": "gate-1"},
			files:   func(t *testing.T) map[string][]byte { return allureFixture(t) },
			capture: func(t *testing.T, body map[string]any, vars map[string]string) {
				if id, _ := body["batchId"].(string); id != "" {
					vars["{batch}"] = id
				} else {
					t.Fatal("batch-upload: no batchId")
				}
			}},
		{name: "upload-status", method: "GET", path: "/api/v1/uploads/{batch}"},
		{name: "testRun-upload-noop", method: "POST", path: "/api/v1/projects/gateproj/testruns/{testRun}/uploads",
			files: func(t *testing.T) map[string][]byte { return allureFixture(t) }},
		{name: "finish", method: "POST", path: "/api/v1/projects/gateproj/testruns/{testRun}/finish",
			body: []byte(`{"finish_reason":"explicit"}`)},
		{name: "testRuns-list", method: "GET", path: "/api/v1/projects/gateproj/testruns"},
		{name: "testRun-detail", method: "GET", path: "/api/v1/projects/gateproj/testruns/{testRun}"},
		// The milestone field's BOTH wire legs (add-test-strategy B3): the
		// unassigned null above, then create + assign + re-read so the
		// ASSIGNED block shape ({id scrubbed, name, source}) is pinned at
		// every supported version — the drift class 32629a6 introduced
		// without a cut (the 2026-11-09 version exists for exactly this
		// field; before these steps the goldens pinned only the null leg,
		// so a rename of `source` or `name` inside the block could never
		// red the gate).
		{name: "milestone-create", method: "POST", path: "/api/v1/projects/gateproj/milestones",
			body: []byte(`{"name":"gate-ms"}`),
			capture: func(t *testing.T, body map[string]any, vars map[string]string) {
				if id, _ := body["data"].(map[string]any)["id"].(string); id != "" {
					vars["{milestone}"] = id
				} else {
					t.Fatal("milestone-create: no data.id")
				}
			}},
		{name: "milestone-assign", method: "POST", path: "/api/v1/projects/gateproj/testruns/{testRun}/milestone",
			body: []byte(`{"milestoneId":"{milestone}"}`)},
		{name: "testRun-detail-assigned", method: "GET", path: "/api/v1/projects/gateproj/testruns/{testRun}"},
		{name: "testRun-results", method: "GET", path: "/api/v1/projects/gateproj/testruns/{testRun}/results",
			capture: func(t *testing.T, body map[string]any, vars map[string]string) {
				data, _ := body["data"].([]any)
				if len(data) == 0 {
					t.Fatal("testRun-results: empty")
				}
				ids := make([]string, 0, len(data))
				for _, d := range data {
					if m, ok := d.(map[string]any); ok {
						if id, _ := m["caseId"].(string); id != "" {
							ids = append(ids, id)
						}
					}
				}
				sort.Strings(ids)
				vars["{case}"] = ids[0]
			}},
		{name: "cases", method: "GET", path: "/api/v1/projects/gateproj/testcases"},
		{name: "case-history", method: "GET", path: "/api/v1/projects/gateproj/testcases/{case}/results"},
		// CSV variant, streaming path: one testRun ≤ the gate's one-row cap,
		// so this answers 200 text/csv (header line + row count pinned).
		{name: "testRuns-list-csv", method: "GET", path: "/api/v1/projects/gateproj/testruns",
			query: "format=csv"},
		// CSV variant, async path: three results > the cap → 202 + job
		// envelope; the job id is volatile (scrubbed) and the job state
		// observed at 202 time is scheduling-dependent (queued/running/done)
		// — blank it; the polled terminal state is pinned by the next step.
		{name: "testRun-results-csv-202", method: "GET", path: "/api/v1/projects/gateproj/testruns/{testRun}/results",
			query: "format=csv",
			postProcess: func(t *testing.T, resp *gateResp) {
				if d, ok := resp.Body.(map[string]any); ok {
					if data, ok := d["data"].(map[string]any); ok {
						data["status"] = "<job-state-at-202-is-racy>"
					}
				}
			},
			capture: func(t *testing.T, body map[string]any, vars map[string]string) {
				data, _ := body["data"].(map[string]any)
				if id, _ := data["job"].(string); id != "" {
					vars["{export}"] = id
				} else {
					t.Fatal("testRun-results-csv-202: no job id in 202 body")
				}
			}},
		{name: "export-status", method: "GET", path: "/api/v1/exports/{export}",
			waitFor: func(body map[string]any) bool {
				data, _ := body["data"].(map[string]any)
				return data != nil && data["status"] == "done"
			}},
		{name: "export-download", method: "GET", path: "/api/v1/exports/{export}/download"},
		{name: "properties", method: "GET", path: "/api/v1/projects/gateproj/properties"},
		{name: "facets", method: "GET", path: "/api/v1/projects/gateproj/facets", query: "facet=status"},
		{name: "suggest", method: "GET", path: "/api/v1/query/suggest",
			query: "project=gateproj&q=" + url.QueryEscape("status==passed")},
		{name: "filter-create", method: "POST", path: "/api/v1/projects/gateproj/filters",
			body: []byte(`{"name":"Gate fails","filter":"status==failed"}`)},
		{name: "filter-list", method: "GET", path: "/api/v1/projects/gateproj/filters"},
		{name: "projects-list", method: "GET", path: "/api/v1/projects"},
		{name: "close", method: "POST", path: "/api/v1/projects/gateproj/testruns/{testRun}/close"},
		{name: "upload-after-close-409", method: "POST", path: "/api/v1/projects/gateproj/uploads",
			headers: map[string]string{"X-Testrun-Ref": "gate-1"},
			files:   func(t *testing.T) map[string][]byte { return minimalFixture(t) }},
	}
}

// gateIDRe matches grammar-conforming entity ids (add-orgs-tenancy rule 1)
// ANYWHERE in a value — error prose embeds run ids ("testRun run_… is
// closed"), and the deterministic mint's embedded timestamp makes every id
// volatile between runs. The pre-tenancy pure-hash ids were time-independent,
// which is why value-level scrubbing did not exist.
var gateIDRe = regexp.MustCompile(`\b(org|spc|pro|run|res|usr|grp|dfc|dsh)_[0-9A-HJKMNP-TVWXYZ]{26}\b`)

// gateBody canonicalizes one response body: scrub volatile fields (and
// id-shaped tokens inside values), normalize numbers, re-key through the
// canonical pipeline so goldens round-trip.
func gateBody(raw []byte) (any, error) {
	raw = gateIDRe.ReplaceAll(raw, []byte("<scrubbed:id>"))
	canonical, err := apiversion.CanonicalJSON(raw, gateScrub)
	if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(canonical))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	return apiversion.Canonicalize(v, nil), nil
}

// csvSummary pins a text/csv response's contract without its volatile
// values: the header line (column names and their order — a header or
// format change reds the gate) plus the data-row count. Row values embed
// per-run ids and clock timestamps, so they deliberately stay out. Types
// are JSON-shaped ([]any / int64) so golden round-trips DeepEqual cleanly.
func csvSummary(raw []byte) (any, error) {
	r := csv.NewReader(bytes.NewReader(raw))
	records, err := r.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(records) == 0 {
		return nil, fmt.Errorf("csv: empty body (no header line)")
	}
	hdr := make([]any, len(records[0]))
	for i, c := range records[0] {
		hdr[i] = c
	}
	return map[string]any{"csvHeader": hdr, "dataRows": int64(len(records) - 1)}, nil
}

type gateResp struct {
	Status int `json:"status"`
	Body   any `json:"body"`
}

type goldenDoc struct {
	Version string               `json:"version"`
	Steps   map[string]*gateResp `json:"steps"`
}

// runGateScenario replays the fixed scenario against e at the given
// version, returning the canonical response set.
func runGateScenario(t *testing.T, e *env, version string) map[string]*gateResp {
	t.Helper()
	vars := map[string]string{"{testRun}": "", "{batch}": "", "{case}": "", "{export}": "", "{milestone}": ""}
	steps := map[string]*gateResp{}
	for _, st := range gateScenario() {
		path := st.path
		for k, v := range vars {
			if v != "" {
				path = strings.ReplaceAll(path, k, v)
			}
		}
		u := e.ts.URL + path
		if st.query != "" {
			u += "?" + st.query
		}
		var payload []byte
		if st.body != nil {
			payload = st.body
			for k, v := range vars {
				if v != "" {
					payload = bytes.ReplaceAll(payload, []byte(k), []byte(v))
				}
			}
		}
		if st.files != nil {
			body, ct := multipartBody(t, st.files(t))
			payload = body
			if st.headers == nil {
				st.headers = map[string]string{}
			}
			st.headers["Content-Type"] = ct
		}
		// One attempt, or many while waitFor is unsatisfied (async export
		// job): every retry rebuilds the request so the body reader is fresh.
		var resp *http.Response
		var raw []byte
		deadline := time.Now().Add(10 * time.Second)
		for {
			var rdr io.Reader
			if payload != nil {
				rdr = bytes.NewReader(payload)
			}
			req, err := http.NewRequest(st.method, u, rdr)
			if err != nil {
				t.Fatalf("%s: %v", st.name, err)
			}
			req.Header.Set(apiversion.HeaderVersion, version)
			for k, v := range st.headers {
				req.Header.Set(k, v)
			}
			resp, err = e.client.Do(req)
			if err != nil {
				t.Fatalf("%s: %v", st.name, err)
			}
			raw, _ = io.ReadAll(resp.Body)
			_ = resp.Body.Close()
			if st.waitFor == nil {
				break
			}
			var probe map[string]any
			if json.Unmarshal(raw, &probe) == nil && st.waitFor(probe) {
				break
			}
			if time.Now().After(deadline) {
				t.Fatalf("%s: never reached the awaited state; last body: %.200s", st.name, raw)
			}
			time.Sleep(50 * time.Millisecond)
		}

		// Every scenario response is served at the requested version.
		if got := resp.Header.Get(apiversion.HeaderVersion); got != version {
			t.Errorf("%s: echo = %q, want %q", st.name, got, version)
		}

		// JSON bodies canonicalize; text/csv bodies pin header line + row
		// count (row values embed volatile ids/timestamps); EMPTY bodies
		// (the bare 204s — milestone-assign) pin as null so bodyless
		// responses stay in the gate's contract (status still compared).
		var body any
		var cerr error
		switch {
		case len(bytes.TrimSpace(raw)) == 0:
			body = nil
		case strings.HasPrefix(resp.Header.Get("Content-Type"), "text/csv"):
			body, cerr = csvSummary(raw)
		default:
			body, cerr = gateBody(raw)
		}
		if cerr != nil {
			t.Fatalf("%s: canonicalize: %v (raw: %.200s)", st.name, cerr, raw)
		}
		steps[st.name] = &gateResp{Status: resp.StatusCode, Body: body}
		if st.postProcess != nil {
			st.postProcess(t, steps[st.name])
		}
		if st.capture != nil {
			var decoded map[string]any
			if err := json.Unmarshal(raw, &decoded); err != nil {
				t.Fatalf("%s: decode for capture: %v", st.name, err)
			}
			st.capture(t, decoded, vars)
		}
	}
	return steps
}

func gateGoldenPath(version string) string {
	return filepath.Join("testdata", "apiversion", "golden-"+version+".json")
}

// compareGate diffs a replay against a golden; returns per-step mismatches.
func compareGate(got, want map[string]*gateResp) []string {
	var out []string
	for name, w := range want {
		g, ok := got[name]
		if !ok {
			out = append(out, fmt.Sprintf("%s: missing from replay", name))
			continue
		}
		if g.Status != w.Status {
			out = append(out, fmt.Sprintf("%s: status %d != %d", name, g.Status, w.Status))
			continue
		}
		if !reflect.DeepEqual(g.Body, w.Body) {
			gj, _ := json.MarshalIndent(g.Body, "", "  ")
			wj, _ := json.MarshalIndent(w.Body, "", "  ")
			out = append(out, fmt.Sprintf("%s: body drift without a version bump\ngot:\n%.1200s\nwant:\n%.1200s",
				name, gj, wj))
		}
	}
	for name := range got {
		if _, ok := want[name]; !ok {
			out = append(out, fmt.Sprintf("%s: unexpected step in replay", name))
		}
	}
	sort.Strings(out)
	return out
}

// loadGateGolden reads a golden file and re-canonicalizes its bodies through
// the same pipeline as fresh responses (UseNumber + normalize), so both sides
// of the DeepEqual carry identical Go types.
func loadGateGolden(t *testing.T, path string) map[string]*gateResp {
	t.Helper()
	raw, err := os.ReadFile(path) //nolint:gosec // G304: the test's own golden file: the path gateGoldenPath builds under this package's testdata (fix-lint-gosec, R-LG-4)
	if err != nil {
		t.Fatalf("read golden %s: %v", path, err)
	}
	var doc struct {
		Version string `json:"version"`
		Steps   map[string]struct {
			Status int             `json:"status"`
			Body   json.RawMessage `json:"body"`
		} `json:"steps"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("golden %s: %v", path, err)
	}
	want := map[string]*gateResp{}
	for name, st := range doc.Steps {
		body, cerr := gateBody(st.Body)
		if cerr != nil {
			t.Fatalf("golden %s step %s: %v", path, name, cerr)
		}
		want[name] = &gateResp{Status: st.Status, Body: body}
	}
	return want
}

// gateExportOpts pins the CSV export cap at one row so the small gate
// fixture crosses it on the results list (3 rows > cap → async 202 + job)
// while the testRun list (1 row ≤ cap) takes the streaming path — both CSV
// export variants without inflating the fixture.
func gateExportOpts(c *config.Config, _ *ingest.Options) { c.ExportCapRows = 1 }

// TestAPIVersionFixtureGate is the CI contract (spec 10): the fixed
// scenario replays against every supported version and the canonically
// compared response set must match the committed golden. Any response
// drift reds here; an intentional one regenerates the goldens with
// -update-golden under review (in alpha a breaking change lands in every
// version; from the first customer, cut a dated version). /api/v1/events
// (SSE) is intentionally out: its frames are timing-dependent, not
// replayable.
//
// GOLDEN REGEN 2026-11-06 (add-review-hygiene fix round, orchestrator
// ruling — NO version cut, additive-within-major per the API law): two
// drift sources landed in one regen —
//  1. case-history entries gained testrun.properties (branch,
//     build.*, device, env, executor.*, platform, report.url) — the
//     add-report-v3 fillHistoryProps per-entry fill, landed without a
//     golden pass;
//  2. testRun-results data[2].flaky false→true — the N3 fix
//     (add-review-hygiene task 5): the row-level flaky flag the ingest
//     recount now writes where the bug suppressed it.
//
// GOLDEN REGEN 2026-11-12 (add-test-strategy B3 — NO version cut:
// harness-side scenario EXTENSION, the responses themselves are
// unchanged): three steps added so the milestone field's ASSIGNED leg
// is pinned at every version — milestone-create, milestone-assign
// (the gate's first bare 204: empty bodies now pin as null), and
// testRun-detail-assigned (the {name, source} block). Before this the
// goldens carried only the explicit-null leg, so a rename inside the
// block could never red the gate; TestMilestoneFieldCutPinned pins
// the cut's own documentation.
//
// GOLDEN REGEN 2026-12-02 (the owner's ruling of 2026-12-02, verbatim: "We
// are in alpha without customer, just add breaking api changes"): NO
// version cut, NO field gated; the case-history entries gained `defects`
// (fillHistoryDefects, 67f66bd7, 2026-11-19), written into every
// version; every version's golden regenerates carrying it, one line
// each, under review.
func TestAPIVersionFixtureGate(t *testing.T) {
	t.Parallel()
	reg := apiversion.Default()
	for _, version := range reg.Codes() {
		t.Run(version, func(t *testing.T) {
			e := newEnv(t, gateExportOpts)
			got := runGateScenario(t, e, version)
			path := gateGoldenPath(version)
			if *updateGolden {
				doc := goldenDoc{Version: version, Steps: got}
				var buf bytes.Buffer
				enc := json.NewEncoder(&buf)
				enc.SetEscapeHTML(false)
				enc.SetIndent("", "  ")
				if err := enc.Encode(doc); err != nil {
					t.Fatal(err)
				}
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil { //nolint:gosec // G301: the repository's testdata directory, created by -update-golden: 0755 is the tree's directory mode (fix-lint-gosec, R-LG-3)
					t.Fatal(err)
				}
				if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil { //nolint:gosec // G306: a golden file committed to the tree, written by -update-golden: 0644 is the repository's file mode (fix-lint-gosec, R-LG-3)
					t.Fatal(err)
				}
				t.Logf("golden updated: %s", path)
				return
			}
			if _, err := os.Stat(path); err != nil {
				t.Fatalf("no golden for version %q (generate with -update-golden): %v", version, err)
			}
			want := loadGateGolden(t, path)
			if diffs := compareGate(got, want); len(diffs) > 0 {
				for _, d := range diffs {
					t.Errorf("fixture gate: %s", d)
				}
				t.Fatalf("response drift at version %q (spec 10: the gate compares exact shapes at every version); "+
					"if the change is intentional, regenerate with -update-golden under review (in alpha a breaking change lands in every version; from the first customer, cut a dated version)", version)
			}
		})
	}
}

// TestAPIVersionFixtureGateRedsOnShapeChange proves the gate detects
// drift: an injected response shape change (a rename and an added field —
// the classic accidental break) must produce mismatches against the
// committed golden. The injection lives in the test, so production code is
// never actually changed — the "revert" is automatic.
func TestAPIVersionFixtureGateRedsOnShapeChange(t *testing.T) {
	t.Parallel()
	e := newEnv(t, gateExportOpts)
	got := runGateScenario(t, e, "latest")

	// Inject 1: field rename (data → items) in the list envelope.
	if d, ok := got["testRuns-list"].Body.(map[string]any); ok {
		if v, seen := d["data"]; seen {
			delete(d, "data")
			d["items"] = v
		}
	}
	// Inject 2: additive field in the detail envelope — still drift for a
	// server that must pin exact shapes per version.
	if d, ok := got["testRun-detail"].Body.(map[string]any); ok {
		d["unexpectedField"] = true
	}
	// Inject 3: CSV header change (id → guid column rename) in the
	// streaming CSV step — the header line is part of the pinned contract.
	if d, ok := got["testRuns-list-csv"].Body.(map[string]any); ok {
		if h, ok := d["csvHeader"].([]any); ok && len(h) > 0 {
			h[0] = "guid"
		}
	}

	if _, err := os.Stat(gateGoldenPath("latest")); err != nil {
		t.Skipf("golden not generated yet (run -update-golden first): %v", err)
	}
	want := loadGateGolden(t, gateGoldenPath("latest"))
	diffs := compareGate(got, want)
	if len(diffs) == 0 {
		t.Fatal("injected shape change was NOT detected — the fixture gate is toothless")
	}
	joined := strings.Join(diffs, "\n")
	for _, step := range []string{"testRuns-list", "testRun-detail", "testRuns-list-csv"} {
		if !strings.Contains(joined, step) {
			t.Errorf("expected the gate to flag %s; diffs:\n%s", step, joined)
		}
	}
}
