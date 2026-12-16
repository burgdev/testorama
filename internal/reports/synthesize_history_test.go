// History-view synthesis tests (user-reported fix "Unknown date" +
// data/history-trend.json): per-test history entries must carry the time
// fields the vendored viewer's History tab derives dates from, and the
// mount must serve data/history-trend.json in the Allure-2 trend-point
// shape (buildOrder / reportName / statistic{...} / time{start,stop,
// duration}) from the same policy-filtered prior runs the dynamics chart
// reads.
//
// THE CITATION, re-read at the 3.34.1 re-vendor (openspec
// update-vendored-allure-report task 4.5): the history item is the
// component behind `data-testid="test-result-history-item"` in the vendored
// app bundle (the 3.16.0 build named it TrHistoryItem); its date rule is
// unchanged — `{stop, duration, start} => stop ? date(stop) : start &&
// duration ? date(start + duration) : undefined`, and `undefined` renders
// the `trHistory/unknown-date` string. The release changed history's KEY
// and ORDER around it (allure3#903: the retry hash, which our history
// synthesis keys on the raw adapter id instead — conformanceDeviations
// ["history-id"]; allure3#1034: the history array OLDEST FIRST, which the
// 3.34.1 viewer renders as given — our synthesized history walks the
// store's newest-first rows backwards since the re-vendor). The pinned
// fields stand: a change is a finding.
package reports_test

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/reports"
)

// loginResult rewrites the fixture's login result: same case identity
// (historyId/testCaseId), parameterizable timestamps. start=stop=0 with
// dropTimes pins the run-created_at fallback path.
func loginResult(t *testing.T, name string, start, stop int64, dropTimes bool) ingest.FileInput {
	t.Helper()
	// Same shape as the fixture login result; only the uuid differs so the
	// file name/content differ across runs (fresh raw versions, no dedup).
	body := `{
  "uuid": "%s",
  "historyId": "hist-login-1",
  "testCaseId": "tc-login-1",
  "name": "user can log in",
  "fullName": "AuthTests.user can log in",
  "status": "passed",
  "stage": "finished",
  "statusDetails": {},
  %s
  "labels": [ { "name": "suite", "value": "Auth tests" } ]
}
`
	// dropTimes omits start/stop entirely — the allure2 format has no
	// standalone duration (the parser derives it from stop-start), so a
	// timestamp-less result carries duration 0 and the history entry's
	// date rides the run-created_at fallback alone.
	uuid := fmt.Sprintf("fix-hist-%s-0000-0000-000000000001", name)
	times := fmt.Sprintf(`"start": %d, "stop": %d,`, start, stop)
	if dropTimes {
		times = ""
	}
	return ingest.FileInput{Name: name + "-result.json", Content: []byte(fmt.Sprintf(body, uuid, times))}
}

// viewerHasDate evaluates the vendored viewer's exact History-tab date
// predicate (TrHistoryItem.getDate) over one synthesized history entry:
// a date renders iff stop > 0, or start > 0 AND duration > 0.
func viewerHasDate(entry map[string]any) bool {
	num := func(k string) int64 {
		v, _ := entry[k].(float64)
		return int64(v)
	}
	stop, start, duration := num("stop"), num("start"), num("duration")
	return stop > 0 || (start > 0 && duration > 0)
}

// TestHistoryEntriesRenderDates is the field-presence IT for the user's
// "Unknown date" bug: a case that ran in a PRIOR testrun of the project
// gets a history entry in the current run's result detail, and that entry
// must satisfy the viewer's date predicate. Two flavors: a result with
// real start/stop, and a timestamp-less result whose entry must fall back
// to the prior run's created_at.
func TestHistoryEntriesRenderDates(t *testing.T) {
	t.Parallel()
	e := newReportEnv(t)
	prior := e.seed("histfix", "prior", "main", false)
	cur := e.seed("histfix", "cur", "main", false)
	e.touchCreated(prior, time.Now().Add(-time.Hour).UnixMilli())
	e.touchCreated(cur, time.Now().UnixMilli())
	snap := e.build(cur)

	// The login case exists in both runs — its current-run detail carries
	// exactly one history entry (the prior run's attempt).
	var loginID string
	for i := range snap.Latest {
		if snap.Latest[i].Name == "user can log in" {
			loginID = snap.Latest[i].ID
		}
	}
	if loginID == "" {
		t.Fatal("login case not found in the current run")
	}
	data, err := snap.Data("data/test-results/" + loginID + ".json")
	if err != nil {
		t.Fatalf("result detail: %v", err)
	}
	var detail struct {
		History []map[string]any `json:"history"`
	}
	if err := json.Unmarshal(data, &detail); err != nil {
		t.Fatalf("parse detail: %v", err)
	}
	if len(detail.History) != 1 {
		t.Fatalf("history entries = %d, want 1 (the prior run's attempt): %v", len(detail.History), detail.History)
	}
	entry := detail.History[0]
	if entry["id"] != prior {
		t.Errorf("history entry id = %v, want the prior testrun %s", entry["id"], prior)
	}
	if !viewerHasDate(entry) {
		t.Errorf("history entry %v does not satisfy the viewer date predicate — renders \"Unknown date\"", entry)
	}
	// The prior run's result carried real timestamps: the entry must carry
	// them through verbatim (start 1767139200000, stop 1767139201500).
	if got, _ := entry["start"].(float64); got != 1767139200000 {
		t.Errorf("history entry start = %v, want the prior result's start 1767139200000", entry["start"])
	}
	if got, _ := entry["stop"].(float64); got != 1767139201500 {
		t.Errorf("history entry stop = %v, want the prior result's stop 1767139201500", entry["stop"])
	}

	// Timestamp-less prior: the entry falls back to the prior RUN's
	// created_at (pinned above to now-30min) for start; with no parseable
	// duration the stop equals the fallback start (the viewer's predicate
	// is satisfied by stop>0 alone).
	priorNoTimes := e.seed("histfix2", "prior-notimes", "main", false)
	created := time.Now().Add(-30 * time.Minute).UnixMilli()
	e.touchCreated(priorNoTimes, created)
	e.appendToProject("histfix2", priorNoTimes, []ingest.FileInput{loginResult(t, "notimes", 0, 0, true)})
	cur2 := e.seed("histfix2", "cur2", "main", false)
	e.touchCreated(cur2, time.Now().UnixMilli())
	snap2 := e.build(cur2)
	loginID = ""
	for i := range snap2.Latest {
		if snap2.Latest[i].Name == "user can log in" {
			loginID = snap2.Latest[i].ID
		}
	}
	if loginID == "" {
		t.Fatal("login case not found in the second current run")
	}
	data, err = snap2.Data("data/test-results/" + loginID + ".json")
	if err != nil {
		t.Fatalf("result detail (no-times prior): %v", err)
	}
	detail.History = nil
	if err := json.Unmarshal(data, &detail); err != nil {
		t.Fatalf("parse detail (no-times prior): %v", err)
	}
	if len(detail.History) != 1 {
		t.Fatalf("history entries (no-times prior) = %d, want 1: %v", len(detail.History), detail.History)
	}
	entry = detail.History[0]
	if !viewerHasDate(entry) {
		t.Errorf("fallback history entry %v does not satisfy the viewer date predicate — renders \"Unknown date\"", entry)
	}
	if got, _ := entry["start"].(float64); int64(got) != created {
		t.Errorf("fallback history entry start = %v, want the prior run's created_at %d", entry["start"], created)
	}
	if got, _ := entry["stop"].(float64); int64(got) != created {
		t.Errorf("fallback history entry stop = %v, want the fallback start itself %d (no duration on a timestamp-less result)", entry["stop"], created)
	}
}

// TestHistoryEntriesOldestFirst pins the history array's ORDER at the
// 3.34.1 re-vendor: the release writes the history oldest first (allure3
// #1034) and its viewer renders the array as given — the store loads a
// case's prior runs newest first, so the synthesizer walks them backwards.
// Mutant: the forward walk (the 3.16.0 shape) reds here.
func TestHistoryEntriesOldestFirst(t *testing.T) {
	t.Parallel()
	e := newReportEnv(t)
	older := e.seed("historder", "older", "main", false)
	e.touchCreated(older, time.Now().Add(-2*time.Hour).UnixMilli())
	newer := e.seed("historder", "newer", "main", false)
	e.touchCreated(newer, time.Now().Add(-1*time.Hour).UnixMilli())
	cur := e.seed("historder", "cur", "main", false)
	e.touchCreated(cur, time.Now().UnixMilli())
	snap := e.build(cur)
	var loginID string
	for i := range snap.Latest {
		if snap.Latest[i].Name == "user can log in" {
			loginID = snap.Latest[i].ID
		}
	}
	if loginID == "" {
		t.Fatal("login case not found in the current run")
	}
	data, err := snap.Data("data/test-results/" + loginID + ".json")
	if err != nil {
		t.Fatalf("result detail: %v", err)
	}
	var detail struct {
		History []map[string]any `json:"history"`
	}
	if err := json.Unmarshal(data, &detail); err != nil {
		t.Fatalf("parse detail: %v", err)
	}
	var ids []string
	for _, h := range detail.History {
		ids = append(ids, fmt.Sprint(h["id"]))
	}
	if len(ids) != 2 || ids[0] != older || ids[1] != newer {
		t.Errorf("history order = %v, want oldest first [%s %s]", ids, older, newer)
	}
}

// TestHistoryTrendShape pins data/history-trend.json: one Allure-2-shaped
// point per policy-filtered prior run (oldest first) plus the current run
// last, every point carrying counters, a time window and a buildOrder.
func TestHistoryTrendShape(t *testing.T) {
	t.Parallel()
	e := newReportEnv(t)
	prior1 := e.seed("trend", "prior-1", "main", false)
	prior2 := e.seed("trend", "prior-2", "main", false)
	cur := e.seed("trend", "cur", "main", false)
	e.touchCreated(prior1, 1_000)
	e.touchCreated(prior2, 2_000)
	e.touchCreated(cur, 3_000)
	snap := e.build(cur)

	data, err := snap.Data("data/history-trend.json")
	if err != nil {
		t.Fatalf("data/history-trend.json: %v", err)
	}
	var points []struct {
		BuildOrder int64  `json:"buildOrder"`
		Name       string `json:"name"`
		ReportName string `json:"reportName"`
		Statistic  struct {
			Total  int64 `json:"total"`
			Passed int64 `json:"passed"`
		} `json:"statistic"`
		Time struct {
			Start    int64 `json:"start"`
			Stop     int64 `json:"stop"`
			Duration int64 `json:"duration"`
		} `json:"time"`
		ReportURL string `json:"reportUrl"`
	}
	if err := json.Unmarshal(data, &points); err != nil {
		t.Fatalf("parse history-trend: %v", err)
	}
	if len(points) != 3 { // 2 priors + current — branch policy keeps both main-branch priors
		t.Fatalf("history-trend points = %d, want 3 (prior-1, prior-2, current): %s", len(points), data)
	}
	// Oldest first, buildOrder ascending, current last.
	if points[0].Name != "prior-1" || points[1].Name != "prior-2" || points[2].Name != "current" {
		t.Errorf("point order = [%s, %s, %s], want [prior-1, prior-2, current]",
			points[0].Name, points[1].Name, points[2].Name)
	}
	for i, p := range points {
		if p.BuildOrder != int64(i+1) {
			t.Errorf("point %d buildOrder = %d, want %d", i, p.BuildOrder, i+1)
		}
		if p.Statistic.Total != 2 || p.Statistic.Passed != 2 {
			t.Errorf("point %s statistic = %+v, want total=2 passed=2 (the fixture run counters)", p.Name, p.Statistic)
		}
		if p.Time.Start <= 0 || p.Time.Stop < p.Time.Start || p.Time.Duration < 0 {
			t.Errorf("point %s time = %+v, want a sane window (start>0, stop>=start)", p.Name, p.Time)
		}
		if p.ReportName == "" {
			t.Errorf("point %s carries no reportName", p.Name)
		}
	}
	if points[0].Time.Start != 1767139200000 || points[1].Time.Start != 1767139200000 {
		// Prior runs stamp their window from the fixture results' own
		// start/stop (started_at/ended_at at finish); created_at is only the
		// fallback for runs that never got a window.
		t.Errorf("prior time windows = %+v / %+v, want the fixture result window start 1767139200000", points[0].Time, points[1].Time)
	}
	// The executor.json reportUrl lands as the run's report.url property
	// (file source) and rides as reportUrl on the trend point.
	const execURL = "https://ci.example.com/job/ci-tests/42/allure/"
	if points[0].ReportURL != execURL || points[1].ReportURL != execURL {
		t.Errorf("prior reportUrls = %q / %q, want the executor reportUrl %q on both", points[0].ReportURL, points[1].ReportURL, execURL)
	}

	// Policy discipline: the trend file honors the history policy exactly
	// like the dynamics chart (branch default keeps same-branch priors).
	other := e.seed("trend", "prior-feat", "feature-x", false)
	e.touchCreated(other, 2_500)
	_ = reports.PolicyBranch // documented dependency: same filtered s.Trend
	snap = e.build(cur)
	data, err = snap.Data("data/history-trend.json")
	if err != nil {
		t.Fatal(err)
	}
	points = points[:0]
	if err := json.Unmarshal(data, &points); err != nil {
		t.Fatal(err)
	}
	for _, p := range points {
		if p.Name == "prior-feat" {
			t.Errorf("branch policy leaked the feature-branch prior %s into history-trend", p.Name)
		}
	}
}
