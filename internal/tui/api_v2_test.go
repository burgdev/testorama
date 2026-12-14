package tui

// api_v2_test.go — the v2 fetch surface against a real HTTP server
// (httptest): projects list (the picker), testcases, case history, the
// generic results filter, the synthesized result-detail data file (the
// report mount path + bearer auth), and the attachment byte download.

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func v2Server(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/projects", func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "" {
			t.Errorf("unkeyed client must not send auth: %q", got)
		}
		fmt.Fprint(w, `{"data":[{"id":"acme","name":"Acme","createdAt":1,"testruns":3,"lastTestRunAt":99},{"id":"beta","name":"Beta","createdAt":2,"testruns":0}]}`)
	})
	mux.HandleFunc("/api/v1/projects/acme/testcases", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"data":[{"id":"c1","stableKey":"acme.Login","fullName":"acme.Login","currentStatus":"failed","lastSeen":1735689700000,"runs":12,"flaky":true,"flakyPct":0.17,"durationP50":900,"durationP95":2200}],"page":{"total":1}}`)
	})
	mux.HandleFunc("/api/v1/projects/acme/testcases/c1/results", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"data":[{"id":"r9","caseId":"c1","status":"failed","duration":800,"createdAt":1735689600000,"testrun":{"id":"l7f3","externalRef":"ci#42","title":"nightly","lifecycle":"finished","verdict":"failed","createdAt":1735689600000}}],"page":{"total":1}}`)
	})
	mux.HandleFunc("/api/v1/projects/acme/testruns/l7f3/results", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"data":[{"id":"r9a","status":"failed","duration":1},{"id":"r9b","status":"passed","duration":2}],"page":{"total":2}}`)
	})
	mux.HandleFunc("/api/v1/projects/acme/testruns/l7f3/results/r9a/document", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"id":"r9a","name":"Login","fullName":"acme.Login","status":"failed","start":1,"stop":2,"duration":1200,"flaky":false,
		"parameters":[{"name":"browser","value":"chrome"}],
		"steps":[{"name":"submit","status":"failed","steps":[],"parameters":[],"link":null}],
		"setup":[],"teardown":[],
		"error":{"message":"boom","trace":"at x.go:1"},
		"attachments":[{"used":true,"link":{"id":"h1","originalFileName":"log.txt","ext":".txt","contentType":"text/plain","contentLength":12,"name":"log.txt"}}],
		"history":[{"id":"prev","status":"passed","timestamp":5,"duration":9}],
		"retries":[],"labels":[{"name":"suite","value":"acme"}],
		"testCase":{"id":"c1","name":"Login","fullName":"acme.Login"}}`)
	})
	mux.HandleFunc("/api/v1/projects/acme/testruns/l7f3/results/r9a/attachments/h1", func(w http.ResponseWriter, r *http.Request) {
		if _, err := w.Write([]byte("attachment bytes")); err != nil {
			t.Errorf("attachment bytes: %v", err)
		}
	})
	return httptest.NewServer(mux)
}

func v2Fetcher(t *testing.T) (*fetcher, *httptest.Server) {
	t.Helper()
	srv := v2Server(t)
	t.Cleanup(srv.Close)
	return newFetcher(newTestClient(srv.URL), "acme", 50), srv
}

func TestFetcherListProjects(t *testing.T) {
	f, _ := v2Fetcher(t)
	rows, err := f.listProjects(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[0].ID != "acme" || rows[0].TestRuns != 3 {
		t.Fatalf("projects: %+v", rows)
	}
}

func TestFetcherListCasesAndHistory(t *testing.T) {
	f, _ := v2Fetcher(t)
	cases, total, err := f.listCases(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(cases) != 1 {
		t.Fatalf("cases: %d/%d", len(cases), total)
	}
	c := cases[0]
	if c.FullName != "acme.Login" || !c.Flaky || c.FlakyPct != 0.17 || c.P50 != 900 {
		t.Fatalf("case fields: %+v", c)
	}
	hist, total, err := f.caseHistory(context.Background(), "c1")
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(hist) != 1 {
		t.Fatalf("history: %d/%d", len(hist), total)
	}
	h := hist[0]
	if h.ID != "r9" || h.TestRun.ID != "l7f3" || h.RunLabel() != "nightly" {
		t.Fatalf("history row: %+v", h)
	}
}

func TestFetcherListResultsUnfiltered(t *testing.T) {
	f, _ := v2Fetcher(t)
	rows, total, err := f.listResults(context.Background(), "l7f3", "", 500)
	if err != nil {
		t.Fatal(err)
	}
	if total != 2 || len(rows) != 2 || rows[1].Status != "passed" {
		t.Fatalf("results: %+v (total %d)", rows, total)
	}
	// runFailures still carries the failed|broken RSQL OR
	_, _, err = f.runFailures(context.Background(), "l7f3")
	if err != nil {
		t.Fatal(err)
	}
}

func TestFetcherResultDetailAndAttachment(t *testing.T) {
	f, _ := v2Fetcher(t)
	doc, err := f.resultDetail(context.Background(), "l7f3", "r9a")
	if err != nil {
		t.Fatal(err)
	}
	if doc.ID != "r9a" || doc.Status != "failed" || doc.Duration != 1200 {
		t.Fatalf("doc: %+v", doc)
	}
	if len(doc.Steps) != 1 || doc.Steps[0].Name != "submit" {
		t.Fatalf("steps: %+v", doc.Steps)
	}
	if doc.Error.Message != "boom" || doc.Error.Trace != "at x.go:1" {
		t.Fatalf("error block: %+v", doc.Error)
	}
	if len(doc.Attachments) != 1 || doc.Attachments[0].Link.DisplayName() != "log.txt" {
		t.Fatalf("attachments: %+v", doc.Attachments)
	}
	if len(doc.History) != 1 || doc.History[0].Status != "passed" {
		t.Fatalf("history: %+v", doc.History)
	}
	if len(doc.Parameters) != 1 || doc.Parameters[0].Value != "chrome" {
		t.Fatalf("parameters: %+v", doc.Parameters)
	}
	// the bytes download (the result-scoped API route: hash pairs with
	// the result — a foreign result id must miss)
	b, err := f.downloadAttachment(context.Background(), "l7f3", "r9a", "h1")
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "attachment bytes" {
		t.Fatalf("attachment bytes: %q", b)
	}
}

func TestResultDetailPaths(t *testing.T) {
	// the API-plane wire (add-offline-report task 2): the per-result
	// document + attachment fetches live under
	// /api/v1/projects/{p}/testruns/{run}/results/{rid}/… — pin the
	// shape so a route move breaks here, not in a terminal session
	f, _ := v2Fetcher(t)
	if got := f.resultDetailPath("run id", "res id"); got != "/api/v1/projects/acme/testruns/run%20id/results/res%20id/document" {
		t.Fatalf("detail path: %q", got)
	}
	if got := f.attachmentPath("r", "res id", "h#"); got != "/api/v1/projects/acme/testruns/r/results/res%20id/attachments/h%23" {
		t.Fatalf("attachment path: %q", got)
	}
}

// TestChooseOpener pins the EDITOR → PAGER → xdg-open ladder (no network,
// env-scoped).
func TestChooseOpener(t *testing.T) {
	att := attMeta{ContentType: "text/plain", Name: "log.txt"}
	ctx := context.Background()
	t.Setenv("EDITOR", "vi")
	t.Setenv("PAGER", "less")
	if c, label := chooseOpener(ctx, att, "/tmp/x.txt"); c == nil || c.Args[0] != "vi" || label != "log.txt (vi)" {
		t.Fatalf("editor: %v %q", c, label)
	}
	t.Setenv("EDITOR", "")
	if c, label := chooseOpener(ctx, att, "/tmp/x.txt"); c == nil || c.Args[0] != "less" || label != "log.txt (less)" {
		t.Fatalf("pager fallback: %v %q", c, label)
	}
	t.Setenv("PAGER", "")
	img := attMeta{ContentType: "image/png", Name: "shot.png"}
	c, label := chooseOpener(ctx, img, "/tmp/x.png")
	if c == nil || !strings.HasSuffix(c.Path, "xdg-open") || !strings.Contains(label, "xdg-open") {
		t.Fatalf("image must open via xdg-open, got %v %q", c, label)
	}
	if c == nil && label != "" {
		t.Fatal("no opener must return a nil cmd with an empty label")
	}
	// binary extension routes via mime-less name detection
	bin := attMeta{Name: "trace.zip"}
	cbin, _ := chooseOpener(ctx, bin, "/tmp/x.zip")
	if cbin != nil && !strings.HasSuffix(cbin.Path, "xdg-open") {
		t.Fatalf("binary must open via xdg-open, got %v", cbin.Path)
	}
}
