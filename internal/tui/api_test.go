package tui

// api_test.go — the fetch layer against a real HTTP server (httptest):
// list decode carries the verdict split (knownFails/newFails), detail
// carries properties + reportRef, failures filter is the RSQL OR the
// CLI uses, and API errors surface as *apiclient.APIError.

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/apiclient"
)

// newTestClient builds a short-timeout client for one test server.
func newTestClient(base string) *apiclient.Client {
	return apiclient.New(base, "", 5*time.Second)
}

const listDoc = `{"data":[
  {"id":"l7f3","projectId":"acme","externalRef":"ci#42","title":"nightly","lifecycle":"finished","verdict":"unstable","finishReason":"explicit","createdAt":1735689600000,"startedAt":1735689601000,"endedAt":1735689700000,"finishedAt":1735689700000,"counters":{"passed":10,"failed":3,"broken":1,"skipped":2,"unknown":0,"total":16,"flaky":1,"knownFails":4,"newFails":0}},
  {"id":"l8k1","projectId":"acme","title":"smoke","lifecycle":"live","verdict":"","createdAt":1735689900000,"counters":{"passed":1,"failed":0,"broken":0,"skipped":0,"unknown":0,"total":1,"flaky":0,"knownFails":0,"newFails":0}}
],"page":{"total":2,"limit":50,"offset":0}}`

const detailJSON = `{"data":{
  "id":"l7f3","projectId":"acme","externalRef":"ci#42","title":"nightly","lifecycle":"finished","verdict":"failed","createdAt":1735689600000,"startedAt":1735689601000,"endedAt":1735689700000,"finishedAt":1735689700000,
  "counters":{"passed":10,"failed":2,"broken":1,"skipped":0,"unknown":0,"total":13,"flaky":0,"knownFails":2,"newFails":1},
  "knownFailsResolvedSince":1,
  "properties":{"executor.type":"jenkins","executor.name":"ci-box","build.name":"nightly","build.order":"42","build.url":"https://ci.example.test/nightly/42","report.url":"https://ci.example.test/nightly/42/report"},
  "reportRef":{"name":"nightly","url":"https://ci.example.test/nightly/42/report"}}}`

const resultsDoc = `{"data":[
  {"id":"r9a","caseId":"c1","name":"Login","fullName":"acme.Login","status":"failed","duration":1200,"message":"boom\nsecond line"},
  {"id":"r9b","caseId":"c2","name":"Checkout","fullName":"acme.Checkout","status":"broken","duration":800,"message":"teardown died"}
],"page":{"total":2,"limit":200,"offset":0}}`

func apiServer(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/projects/acme/testruns", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, listDoc)
	})
	mux.HandleFunc("/api/v1/projects/acme/testruns/l7f3", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, detailJSON)
	})
	mux.HandleFunc("/api/v1/projects/acme/testruns/l7f3/results", func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("filter"); got != "status==failed,status==broken" {
			t.Errorf("failures filter = %q, want the failed|broken RSQL OR", got)
		}
		fmt.Fprint(w, resultsDoc)
	})
	return httptest.NewServer(mux)
}

func TestFetcherListDecodesVerdictSplit(t *testing.T) {
	srv := apiServer(t)
	defer srv.Close()
	f := newFetcher(nil, "acme", 50)
	f.cl = newTestClient(srv.URL)
	rows, total, err := f.listRuns(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if total != 2 || len(rows) != 2 {
		t.Fatalf("got %d rows (total %d), want 2/2", len(rows), total)
	}
	n := rows[0]
	if n.Verdict != "unstable" || n.Counters.KnownFails != 4 || n.Counters.NewFails != 0 {
		t.Fatalf("row 0 verdict split: %+v", n)
	}
	if n.FinishReason != "explicit" || n.EndedAt == 0 || n.StartedAt == 0 {
		t.Fatalf("row 0 timing fields: %+v", n)
	}
	if rows[1].Lifecycle != "live" || rows[1].Name() != "smoke" {
		t.Fatalf("row 1: %+v", rows[1])
	}
	if n.Name() != "nightly" || rows[1].ID != "l8k1" {
		t.Fatal("Name() fallbacks")
	}
}

func TestFetcherDetailAndFailures(t *testing.T) {
	srv := apiServer(t)
	defer srv.Close()
	f := newFetcher(nil, "acme", 50)
	f.cl = newTestClient(srv.URL)

	d, err := f.runDetail(context.Background(), "l7f3")
	if err != nil {
		t.Fatal(err)
	}
	if d.Verdict != "failed" || d.Counters.NewFails != 1 || d.KnownFailsResolvedSince != 1 {
		t.Fatalf("detail verdict facts: %+v", d)
	}
	if d.Properties["executor.type"] != "jenkins" || d.Properties["build.url"] == "" {
		t.Fatalf("executor provenance missing: %v", d.Properties)
	}
	if d.ReportRef == nil || !strings.Contains(d.ReportRef.URL, "/report") {
		t.Fatalf("reportRef: %+v", d.ReportRef)
	}

	fails, total, err := f.runFailures(context.Background(), "l7f3")
	if err != nil {
		t.Fatal(err)
	}
	if total != 2 || len(fails) != 2 {
		t.Fatalf("failures: %d (total %d)", len(fails), total)
	}
	if fails[0].FullName != "acme.Login" || fails[0].Duration != 1200 || !strings.Contains(fails[0].Message, "second line") {
		t.Fatalf("failure rows: %+v", fails[0])
	}
}

func TestFetcherSurfacesAPIErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprint(w, `{"status":401,"error":"unauthorized","message":"bad key"}`)
	}))
	defer srv.Close()
	f := newFetcher(nil, "acme", 50)
	f.cl = newTestClient(srv.URL)
	_, _, err := f.listRuns(context.Background())
	if err == nil || !strings.Contains(err.Error(), "unauthorized") {
		t.Fatalf("want APIError surfaced, got %v", err)
	}
}

// TestRunDurationDerivation pins the wall-clock derivation: ended−started
// first, finished as end fallback, and the live tick for in-progress
// runs (a live run's age grows with `now`).
func TestRunDurationDerivation(t *testing.T) {
	now := time.UnixMilli(2_000_000)
	cases := []struct {
		name string
		row  RunRow
		want int64
	}{
		{"ended", RunRow{StartedAt: 1_000, EndedAt: 1_500}, 500},
		{"finished-fallback", RunRow{CreatedAt: 900, StartedAt: 1_000, FinishedAt: 1_400}, 400},
		{"live-tick", RunRow{CreatedAt: 1_500, StartedAt: 1_600, Lifecycle: "live"}, 2_000_000 - 1_600},
		{"nothing", RunRow{CreatedAt: 1_000}, 0},
	}
	for _, c := range cases {
		if got := runDuration(c.row, now); got != c.want {
			t.Errorf("%s: got %d want %d", c.name, got, c.want)
		}
	}
}

func TestFormattingHelpers(t *testing.T) {
	if got := fmtDur(950); got != "950ms" {
		t.Errorf("fmtDur(950) = %q", got)
	}
	if got := fmtDur(1200); got != "1.2s" {
		t.Errorf("fmtDur(1200) = %q", got)
	}
	if got := fmtDur(185000); got != "3m05s" {
		t.Errorf("fmtDur(185000) = %q", got)
	}
	if got := fmtDur(0); got != "—" {
		t.Errorf("fmtDur(0) = %q", got)
	}
	if got := truncateRunes("abcde", 4); got != "abc…" {
		t.Errorf("truncateRunes = %q", got)
	}
	if got := padRunes("ab", 4); got != "ab  " {
		t.Errorf("padRunes = %q", got)
	}
	if got := padRunes("abcdef", 3); got != "ab…" {
		t.Errorf("padRunes truncates = %q", got)
	}
	if got := countsCell(Counts{Passed: 1, Failed: 2, Broken: 3, Skipped: 4, Total: 10}); got != "1/2/3/4/10" {
		t.Errorf("countsCell = %q", got)
	}
	if got := fmtClock(0); got != "--:--:--" {
		t.Errorf("fmtClock(0) = %q", got)
	}
}
