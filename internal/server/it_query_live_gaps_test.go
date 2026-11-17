// TEST-VERIFY additions for the add-query-live-api change: scenario- and
// failure-mode-driven e2e tests filling verified gaps —
//  1. inner-join exclusion for EVERY RSQL operator on an absent property
//     (string + numeric, =out= included — the compiler must never compile
//     a key-scoped predicate to a plain NOT-IN outer join),
//  2. date-literal coercion on properties (lexical ISO-day semantics),
//  3. CSV export scenario "full filtered result ignoring limit/offset"
//     (sync stream + filtered async job download),
//  4. canonical registry events (testcase.first_seen, attachment.stored) on
//     the multiplexed SSE wire, not just in the outbox table,
//  5. subscriber registry under a connect/disconnect storm while events
//     broadcast — race-blind spot (mutex-guarded registry + broadcast).
package server_test

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
)

// setProp writes one testRun property directly (bypassing ingest) so filter
// fixtures can carry exact key/value shapes — carrying the numeric
// projection exactly as the write seam would (fable B3-01: ordering
// filters read num_value, and a raw seed without it would silently
// drop out of numeric ranges).
func setProp(t *testing.T, e *env, testRunID, key, value string) {
	t.Helper()
	if _, err := e.dbh.Write.Exec(`INSERT INTO testrun_properties (testrun_id, key, value, source, num_value)
		VALUES (?, ?, ?, 'file', ?)`, testRunID, key, value, model.PropNumProjection(value)); err != nil {
		t.Fatalf("set prop %s=%s: %v", key, value, err)
	}
}

// --- 1. inner-join exclusion for EVERY operator (esp. =out=) ----------------------

// TestQueryNegationInnerJoinAllOperators pins the invariant "key-scoped
// predicates are inner-join for every operator": a testRun without the key
// is excluded by every operator, including negations (!= and =out=) — the
// exact spot where a plain-column compilation would wrongly include it.
func TestQueryNegationInnerJoinAllOperators(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	ensureProject(t, e, "neg")
	base := time.Now().UnixMilli()
	a := directTestRun(t, e, "neg", 0, base, 0)   // env=staging, score=10
	b := directTestRun(t, e, "neg", 1, base+1, 0) // env=production, score=90
	directTestRun(t, e, "neg", 2, base+2, 0)      // bare: no env, no score
	setProp(t, e, a, "env", "staging")
	setProp(t, e, a, "score", "10")
	setProp(t, e, b, "env", "production")
	setProp(t, e, b, "score", "90")

	// want lists the refs that MUST match; "cur-2" (bare) must never appear.
	cases := []struct {
		filter string
		want   []string
	}{
		// string property, every operator
		{"env==staging", []string{"cur-0"}},
		{"env!=staging", []string{"cur-1"}},
		{"env=gt=production", []string{"cur-0"}}, // staging > production lexically
		{"env=ge=production", []string{"cur-0", "cur-1"}},
		{"env=lt=staging", []string{"cur-1"}},
		{"env=le=staging", []string{"cur-0", "cur-1"}},
		{"env=in=(production)", []string{"cur-1"}},
		{"env=out=(production)", []string{"cur-0"}},           // bare NOT included
		{"env=out=(nosuchvalue)", []string{"cur-0", "cur-1"}}, // inner join beats negation
		// numeric property (discovered numeric by literal), every operator
		{"score==10", []string{"cur-0"}},
		{"score!=10", []string{"cur-1"}},
		{"score=gt=10", []string{"cur-1"}},
		{"score=ge=10", []string{"cur-0", "cur-1"}},
		{"score=lt=90", []string{"cur-0"}},
		{"score=le=90", []string{"cur-0", "cur-1"}},
		{"score=in=(90)", []string{"cur-1"}},
		{"score=out=(90)", []string{"cur-0"}},           // bare NOT included
		{"score=out=(999)", []string{"cur-0", "cur-1"}}, // inner join beats negation
	}
	for _, c := range cases {
		status, _, body := getJSON(t, e,
			"/api/v1/projects/neg/testruns?limit=50&filter="+url.QueryEscape(c.filter))
		if status != 200 {
			t.Errorf("filter %q: status %d body %v", c.filter, status, body)
			continue
		}
		got := refsOf(listItems(t, body))
		for _, r := range got {
			if r == "cur-2" {
				t.Errorf("filter %q: bare testRun (no property) leaked in — inner join broken: %v", c.filter, got)
			}
		}
		eqRefs(t, got, c.want...)
	}
}

// --- 2. date-literal coercion on properties --------------------------------------

// TestQueryPropertyDateCoercion pins the property date contract: a
// YYYY-MM-DD literal on a TEXT property compares lexically on the ISO day
// (== expands to the day's timestamps; ranges are day-bounded), and the
// absent-property testRun is excluded (inner join) even under date negation.
func TestQueryPropertyDateCoercion(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	ensureProject(t, e, "dates")
	base := time.Now().UnixMilli()
	vals := []string{ // deploy_date per testRun; cur-4 has none
		"2025-12-30T23:59:59Z", // cur-0: day before
		"2025-12-31T00:00:00Z", // cur-1: day start
		"2025-12-31T23:59:59Z", // cur-2: day end
		"2026-01-01T00:00:00Z", // cur-3: next day
	}
	for i, v := range vals {
		id := directTestRun(t, e, "dates", i, base+int64(i), 0)
		setProp(t, e, id, "deploy_date", v)
	}
	directTestRun(t, e, "dates", 4, base+4, 0) // bare

	cases := []struct {
		filter string
		want   []string
	}{
		{"deploy_date==2025-12-31", []string{"cur-1", "cur-2"}}, // full day, timestamps included
		{"deploy_date!=2025-12-31", []string{"cur-0", "cur-3"}}, // bare excluded
		{"deploy_date=ge=2025-12-31", []string{"cur-1", "cur-2", "cur-3"}},
		{"deploy_date=lt=2025-12-31", []string{"cur-0"}},
		{"deploy_date=gt=2025-12-30", []string{"cur-1", "cur-2", "cur-3"}},              // gt day → >= next day
		{"deploy_date=le=2026-01-01", []string{"cur-0", "cur-1", "cur-2", "cur-3"}},     // le day → < day+1 (cur-3 is 01-01T00:00)
		{"deploy_date=out=(2025-12-30T23:59:59Z)", []string{"cur-1", "cur-2", "cur-3"}}, // exact NOT IN, bare excluded
	}
	for _, c := range cases {
		status, _, body := getJSON(t, e,
			"/api/v1/projects/dates/testruns?limit=50&filter="+url.QueryEscape(c.filter))
		if status != 200 {
			t.Errorf("filter %q: status %d body %v", c.filter, status, body)
			continue
		}
		got := refsOf(listItems(t, body))
		for _, r := range got {
			if r == "cur-4" {
				t.Errorf("filter %q: bare testRun leaked into date predicate: %v", c.filter, got)
			}
		}
		eqRefs(t, got, c.want...)
	}
}

// --- 3. CSV export: full filtered stream ignoring limit/offset + filtered job ----

// TestCSVExportFullStreamIgnoresPaging is the spec scenario "Export large
// result" scaled to test proportions: a filter matching many rows with
// limit/offset present must stream the FULL filtered set — paging params
// are ignored on the CSV path — and only matching rows.
func TestCSVExportFullStreamIgnoresPaging(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	ensureProject(t, e, "csvfull")
	base := time.Now().UnixMilli()
	var wantRefs []string
	_ = wantRefs // refs asserted via row parity + order below
	for i := 0; i < 30; i++ {
		id := directTestRun(t, e, "csvfull", i, base+int64(i)*1000, 0)
		if i%2 == 0 { // 15 keep + 15 drop
			setProp(t, e, id, "export_flag", "keep")
			wantRefs = append(wantRefs, fmt.Sprintf("cur-%d", i))
		} else {
			setProp(t, e, id, "export_flag", "drop")
		}
	}

	req, _ := http.NewRequest(http.MethodGet, e.ts.URL+
		"/api/v1/projects/csvfull/testruns?format=csv&filter="+
		url.QueryEscape("export_flag==keep")+"&limit=2&offset=5&order=created:desc", nil)
	status, raw, _ := doRaw(t, e, req)
	if status != 200 {
		t.Fatalf("filtered csv stream: %d %s", status, raw)
	}
	lines := strings.Split(strings.TrimSpace(raw), "\n")
	if len(lines) != 16 { // header + all 15 matching rows (NOT 2 with limit, NOT 10 with offset)
		t.Fatalf("csv lines = %d, want 16 (full filtered set, paging ignored)\n%s", len(lines), raw)
	}
	var gotRefs []string
	for _, ln := range lines[1:] {
		cols := strings.Split(ln, ",")
		if len(cols) < 2 {
			t.Fatalf("csv row missing external_ref column: %q", ln)
		}
		var n int
		if _, err := fmt.Sscanf(cols[1], "cur-%d", &n); err != nil {
			t.Fatalf("bad csv row %q: %v", ln, err)
		}
		if n%2 == 1 {
			t.Errorf("csv row cur-%d does not match filter export_flag==keep", n)
		}
		gotRefs = append(gotRefs, cols[1])
	}
	// Order check: requested created:desc → refs cur-28,26,…,0.
	wantOrder := make([]string, 0, 15)
	for i := 28; i >= 0; i -= 2 {
		wantOrder = append(wantOrder, fmt.Sprintf("cur-%d", i))
	}
	if strings.Join(gotRefs, ",") != strings.Join(wantOrder, ",") {
		t.Fatalf("csv order:\ngot  %v\nwant %v", gotRefs, wantOrder)
	}
}

// TestCSVExportFilteredJob pins the async half of the export scenario:
// over-cap filtered CSV → 202 job → the job's download carries ONLY
// matching rows (the filter rides into the job), truncated at the cap.
func TestCSVExportFilteredJob(t *testing.T) {
	t.Parallel()
	e := newEnv(t, func(c *config.Config, _ *ingest.Options) {
		c.ExportCapRows = 10
	})
	ensureProject(t, e, "csvbig")
	base := time.Now().UnixMilli()
	for i := 0; i < 25; i++ {
		id := directTestRun(t, e, "csvbig", i, base+int64(i)*1000, 0)
		if i < 15 {
			setProp(t, e, id, "export_flag", "keep")
		} else {
			setProp(t, e, id, "export_flag", "drop")
		}
	}
	req, _ := http.NewRequest(http.MethodGet, e.ts.URL+
		"/api/v1/projects/csvbig/testruns?format=csv&filter="+url.QueryEscape("export_flag==keep")+
		"&limit=3", nil)
	status, raw, parsed := doRaw(t, e, req)
	if status != http.StatusAccepted {
		t.Fatalf("filtered over-cap export: want 202, got %d %s", status, raw)
	}
	job := listData(t, parsed)["job"].(string)
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		s, _, sb := getJSON(t, e, "/api/v1/exports/"+job)
		if s == 200 && listData(t, sb)["status"] == "done" {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	req, _ = http.NewRequest(http.MethodGet, e.ts.URL+"/api/v1/exports/"+job+"/download", nil)
	dlStatus, dlRaw, _ := doRaw(t, e, req)
	lines := strings.Split(strings.TrimSpace(dlRaw), "\n")
	if dlStatus != 200 || len(lines) != 11 { // header + cap 10
		t.Fatalf("filtered job download: status %d lines %d\n%s", dlStatus, len(lines), dlRaw)
	}
	for _, ln := range lines[1:] {
		cols := strings.Split(ln, ",")
		var n int
		if _, err := fmt.Sscanf(cols[1], "cur-%d", &n); err != nil {
			t.Fatalf("bad csv row %q: %v", ln, err)
		}
		if n >= 15 { // rows 15-24 carry export_flag=drop
			t.Errorf("job download row %q violates the filter", cols[1])
		}
	}
}

// --- 4. registry events on the multiplexed SSE wire -------------------------------

// TestSSERegistryEventsOnStream asserts the registry events that are only
// checked against the outbox table elsewhere (testcase.first_seen,
// attachment.stored) actually ride the multiplexed SSE stream with ids —
// the stream is the transport, the table is not — alongside the other
// registry + view-only events of one batch.
func TestSSERegistryEventsOnStream(t *testing.T) {
	t.Parallel()
	e := newEnv(t, liveOpts)
	conn := openSSE(t, e, "", "")
	defer conn.close()

	uploadFiles(t, e, "/api/v1/projects/acme/uploads",
		allureFixture(t), map[string]string{"X-Testrun-Ref": "registry-1"})

	// Collect frames until the full expected set is present (wire order:
	// started, testcase.first_seen×N, ONE batch.ingested summary (the
	// per-result rows never ride the wire — B5-06 coalescing), finished,
	// then standalone attachment.stored and view-only project.activity).
	want := map[string]string{
		"project.created":     "",
		"testrun.started":     "",
		"testcase.first_seen": "caseId",
		"batch.ingested":      `"results":3`,
		"testrun.finished":    "implicit-batch",
		"attachment.stored":   `"screenshot"`, // result's declared attachment name + hash
		"project.activity":    "",
	}
	got := map[string]sseFrame{}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) && len(got) < len(want) {
		for _, f := range conn.drain(150 * time.Millisecond) {
			if sub, ok := want[f.event]; ok && strings.Contains(f.data, sub) {
				if _, seen := got[f.event]; !seen {
					got[f.event] = f
				}
			}
		}
	}
	// View-only events (project.activity, testrun.progress) are derived in
	// the manager, not outbox rows — they carry no id; registry events must.
	viewOnly := map[string]bool{"project.activity": true, "testrun.progress": true}
	for event := range want {
		f, ok := got[event]
		if !ok {
			t.Errorf("registry event %s never rode the SSE stream (got %d/%d)", event, len(got), len(want))
			continue
		}
		if f.id == "" && !viewOnly[event] {
			t.Errorf("%s frame missing outbox id: %s", event, f.data)
		}
	}
	if len(got) != len(want) {
		t.Fatalf("SSE registry coverage %d/%d", len(got), len(want))
	}
	// Spot-check of the coalescing law here (the full pin is
	// TestSSEOneFramePerBatch): no per-result frame may trail the
	// collected set either.
	for _, f := range conn.drain(300 * time.Millisecond) {
		if f.event == "result.ingested" {
			t.Fatalf("result.ingested frame rode the wire: %s", f.data)
		}
	}
	if at := got["attachment.stored"].data; !strings.Contains(at, `"hash"`) {
		t.Fatalf("attachment.stored payload lacks hash: %s", at)
	}
}

// --- 5. subscriber registry under a connect/disconnect storm ---------------------

// TestSSESubscriberStormUnderIngest hammers Subscribe/Unsubscribe (connect,
// partial read, abrupt close) from many goroutines while batches broadcast
// events — the mutex-guarded registry's race-blind spot under -race. The
// real assertions: one stable all-topics subscriber sees EVERY result
// event in strictly increasing id order, and the broker still serves new
// subscribers after the storm.
func TestSSESubscriberStormUnderIngest(t *testing.T) {
	t.Parallel()
	e := newEnv(t, liveOpts)
	stable := openSSE(t, e, "", "")
	defer stable.close()

	const stormers = 10
	var wg sync.WaitGroup
	start := make(chan struct{})
	topics := []string{"", "*", "project.storm1", "project.storm2", "testrun.nope"}
	for i := 0; i < stormers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			for round := 0; round < 4; round++ {
				c := openSSE(t, e, topics[i%len(topics)], "")
				// Partial read: let a few frames land, then drop abruptly.
				time.Sleep(time.Duration(20+i*5) * time.Millisecond)
				c.close()
			}
		}(i)
	}
	// Stormers only connect/read/close — every assertion lives on the main
	// goroutine below (a goroutine must not t.Fatal mid-storm).
	close(start)
	// Ingest concurrently with the storm: 4 batches × 3 results across two projects.
	batches := 4
	for i := 0; i < batches; i++ {
		project := "storm1"
		if i%2 == 1 {
			project = "storm2"
		}
		uploadFiles(t, e, "/api/v1/projects/"+project+"/uploads",
			allureFixture(t), map[string]string{"X-Testrun-Ref": fmt.Sprintf("storm-%d", i)})
	}
	wg.Wait()

	// Stable subscriber: exactly batches×1 batch.ingested frames (one
	// summary per committed batch — B5-06), ids strictly increasing.
	wantBatches := batches
	var seen []string
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) && len(seen) < wantBatches {
		for _, f := range stable.drain(150 * time.Millisecond) {
			if f.event == "batch.ingested" {
				seen = append(seen, f.id)
				if f.id == "" {
					t.Fatal("batch.ingested frame without outbox id")
				}
			}
			if f.event == "result.ingested" {
				t.Fatalf("per-result frame rode the wire under storm: %s", f.data)
			}
		}
	}
	if len(seen) != wantBatches {
		t.Fatalf("stable subscriber saw %d batch.ingested frames, want %d (ids %v)", len(seen), wantBatches, seen)
	}
	for i := 1; i < len(seen); i++ {
		if seen[i-1] >= seen[i] {
			t.Fatalf("out-of-order frame ids on stable stream: %v", seen)
		}
	}

	// Post-storm liveness: a fresh subscriber receives the next batch.
	fresh := openSSE(t, e, "", "")
	defer fresh.close()
	uploadFiles(t, e, "/api/v1/projects/storm1/uploads",
		allureFixture(t), map[string]string{"X-Testrun-Ref": "post-storm"})
	fresh.wait(t, 5*time.Second, "batch.ingested", "")
}
