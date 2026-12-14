package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// audit accumulates everything the report needs: the ingest rows, the
// HTTP probe rows (with budgets + verdicts), the direct-SQL rows and
// the scratch world's entity handles.
type audit struct {
	h                *harness
	seriesRuns       int
	ingestCtxTimeout time.Duration
	tiny             bool // -tiny: dev shapes (fast self-check, not an audit)

	ingests []ingestRow
	http    []httpRow
	sql     []sqlRow
	summary []summaryRow

	runs          []runRef
	single        *runRef
	twin          *runRef
	budget        *runRef
	live          *runRef
	series        []runRef
	seriesLast    *runRef
	confirmedOnce bool

	// entities resolved by adoptEntities
	bigVideoResultID string // a failing result whose attachments include a 10-80 MB video
	videoHash        string
	videoSize        int64
	defectID         string  // the defect with the most occurrences
	defectCaseID     string  // its most-run case (the History tab target)
	queueSuggestID   string  // an open suggestion for confirm-into / dismiss probes
	dedupe           *runRef // the byte-identical re-upload run
}

// httpRow is one measured HTTP surface: reps timed calls (after one
// warmup) with TTFB / total / wire-size stats and a budget verdict on
// the median total.
type httpRow struct {
	Group   string // REPORT | DEFECTS | LISTS
	Surface string
	Detail  string // method + path template
	Reps    int
	TTFBmed time.Duration
	Min     time.Duration
	Med     time.Duration
	Max     time.Duration
	Wire    int64 // median wire bytes (compressed)
	Raw     int64 // median decoded bytes
	Budget  time.Duration
	Pass    bool
	err     error
}

// probeURL times one request: TTFB (first response byte), total, wire
// bytes as delivered (gzip passthrough — the browser's view) and
// decoded bytes.
func (h *harness) probeURL(ctx context.Context, method, path string, body []byte, contentType string) (httpRow, error) {
	r := httpRow{Detail: method + " " + stripQuery(path), Reps: 1}
	var bodyReader io.Reader
	if body != nil {
		bodyReader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, h.baseURL+path, bodyReader)
	if err != nil {
		return r, err
	}
	req.Header.Set("Accept-Encoding", "gzip")
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	var ttfb time.Duration
	start := time.Now()
	trace := &httptrace.ClientTrace{
		GotFirstResponseByte: func() { ttfb = time.Since(start) },
	}
	req = req.WithContext(httptrace.WithClientTrace(ctx, trace))
	resp, err := h.client.Do(req)
	if err != nil {
		return r, err
	}
	defer resp.Body.Close()
	r.TTFBmed = ttfb
	wire, err := io.Copy(io.Discard, resp.Body)
	if err != nil {
		return r, err
	}
	r.Wire, r.Raw = wire, wire
	if resp.Header.Get("Content-Encoding") == "gzip" {
		// Re-fetch decoded size: the first copy consumed the gzip body;
		// a second identical call measures the decoded payload.
		r.Raw = h.rawSize(ctx, method, path, body, contentType)
	}
	r.Med, r.Min, r.Max = time.Since(start), time.Since(start), time.Since(start)
	if resp.StatusCode/100 != 2 {
		return r, fmt.Errorf("%s %s: %s", method, path, resp.Status)
	}
	return r, nil
}

// rawSize re-issues the request without Accept-Encoding to learn the
// decoded payload size (servers answer identity then).
func (h *harness) rawSize(ctx context.Context, method, path string, body []byte, contentType string) int64 {
	var bodyReader io.Reader
	if body != nil {
		bodyReader = bytes.NewReader(body)
	}
	req, _ := http.NewRequestWithContext(ctx, method, h.baseURL+path, bodyReader)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	resp, err := h.client.Do(req)
	if err != nil {
		return 0
	}
	defer resp.Body.Close()
	n, _ := io.Copy(io.Discard, resp.Body)
	return n
}

// measure runs warmup + reps timed calls and folds them into one row
// (medians + min/max over the reps).
func (a *audit) measure(ctx context.Context, group, surface, method, path string, budget time.Duration, body []byte, contentType string) error {
	full, err := a.h.probeURL(ctx, method, path, body, contentType) // warmup
	if err != nil {
		row := httpRow{Group: group, Surface: surface, Detail: method + " " + stripQuery(path), Budget: budget, err: err}
		a.http = append(a.http, row)
		return fmt.Errorf("%s: %w", surface, err)
	}
	rows := []httpRow{full}
	for i := 0; i < a.h.reps-1; i++ {
		r, err := a.h.probeURL(ctx, method, path, body, contentType)
		if err != nil {
			return fmt.Errorf("%s: %w", surface, err)
		}
		rows = append(rows, r)
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Med < rows[j].Med })
	med := rows[len(rows)/2]
	row := httpRow{
		Group: group, Surface: surface, Detail: med.Detail, Reps: len(rows),
		TTFBmed: med.TTFBmed, Min: rows[0].Med, Med: med.Med, Max: rows[len(rows)-1].Med,
		Wire: med.Wire, Raw: med.Raw, Budget: budget, Pass: med.Med <= budget,
	}
	a.http = append(a.http, row)
	fmt.Printf("  %-34s %7.0fms ttfb %6.0fms  wire %8s  %s\n",
		surface, float64(row.TTFBmed.Microseconds())/1000, float64(row.Med.Microseconds())/1000,
		humanBytes(row.Wire), verdict(row.Pass))
	return nil
}

func verdict(pass bool) string {
	if pass {
		return "PASS"
	}
	return "FAIL"
}

func stripQuery(p string) string {
	if i := strings.IndexByte(p, '?'); i >= 0 {
		return p[:i]
	}
	return p
}

func (h *harness) postJSON(ctx context.Context, path string, in any, out any) error {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, h.baseURL+path, body)
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := h.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("POST %s: %s %s", stripQuery(path), resp.Status, body)
	}
	if out != nil {
		return json.NewDecoder(resp.Body).Decode(out)
	}
	return nil
}

// adoptEntities resolves the probe targets from the scratch DB: a
// failing result owning a 10-80 MB video attachment, the busiest
// defect, its most-run case, and an open suggestion.
func (a *audit) adoptEntities(ctx context.Context) error {
	db, err := a.h.openDB()
	if err != nil {
		return err
	}
	defer db.close()

	// A latest result owning the largest attachment (the owner's named
	// surface: ONE test detail listing the big 10-80 MB videos; in -tiny
	// dev mode that is the largest image — status-agnostic: heavy media
	// land on passing cases too).
	if err := db.queryRowContext(ctx, `SELECT r.id, a.hash, a.size
		FROM attachments a JOIN test_results r ON r.id = a.result_id
		WHERE a.testrun_id = ? AND r.is_latest = 1 AND r.hidden = 0
		ORDER BY a.size DESC LIMIT 1`, a.single.ID).Scan(&a.bigVideoResultID, &a.videoHash, &a.videoSize); err != nil {
		return fmt.Errorf("no result with attachments in the single-4000 run: %w", err)
	}
	// The busiest defect + its most-run case.
	if err := db.queryRowContext(ctx, `SELECT defect_id FROM defect_occurrences GROUP BY defect_id ORDER BY COUNT(*) DESC LIMIT 1`).Scan(&a.defectID); err != nil {
		return fmt.Errorf("no defect occurrences found (the series world did not build): %w", err)
	}
	if err := db.queryRowContext(ctx, `SELECT case_id FROM defect_occurrences WHERE defect_id = ?
		GROUP BY case_id ORDER BY COUNT(DISTINCT testrun_id) DESC LIMIT 1`, a.defectID).Scan(&a.defectCaseID); err != nil {
		return fmt.Errorf("defect %s has no case: %w", a.defectID, err)
	}
	var open int
	if err := db.queryRowContext(ctx, `SELECT COUNT(*) FROM triage_suggestions WHERE state = 'open'`).Scan(&open); err == nil && open > 0 {
		if err := db.queryRowContext(ctx, `SELECT id FROM triage_suggestions WHERE state = 'open' ORDER BY occurrences DESC LIMIT 1`).Scan(&a.queueSuggestID); err != nil {
			// fall back to any open row
			_ = db.queryRowContext(ctx, `SELECT id FROM triage_suggestions WHERE state = 'open' LIMIT 1`).Scan(&a.queueSuggestID)
		}
	}
	return nil
}

// probe runs the measured surfaces (task 2): report detail loading,
// defect stuff, lists/dashboards — each with an explicit budget.
func (a *audit) probe(ctx context.Context, only string) error {
	fmt.Println("audit: probing surfaces")
	steps := []struct {
		name string
		fn   func(context.Context) error
	}{
		{"report", a.probeReport},
		{"defects", a.probeDefects},
		{"lists", a.probeLists},
	}
	for _, s := range steps {
		if only != "" && !strings.Contains(s.name, only) {
			continue
		}
		if err := s.fn(ctx); err != nil {
			return fmt.Errorf("%s: %w", s.name, err)
		}
	}
	if only != "" && !strings.Contains("gc", only) {
		return nil
	}
	return a.probeGC(ctx)
}

// probeReport measures the owner's named surface: report detail
// loading at the 4000/1GB and 10000 shapes — the report open, the
// tree's first expansion, the flat list, ONE test detail (attachments
// incl. the 10-80 MB videos), the history tab at the series depth.
func (a *audit) probeReport(ctx context.Context) error {
	h, p := a.h, a.h.project
	for _, shape := range []struct {
		label  string
		run    *runRef
		offset int // deep results page (the OFFSET cost at the shape's tail)
	}{{"4000", a.single, 3900}, {"10000", a.budget, 9900}} {
		r := shape.run
		base := fmt.Sprintf("/api/v1/projects/%s/testruns/%s", p, r.ID)
		fmt.Printf("  [report @ %s]\n", shape.label)
		if err := a.measure(ctx, "REPORT", "report status ("+shape.label+")", http.MethodGet, base+"/report", 100*time.Millisecond, nil, ""); err != nil {
			return err
		}
		if err := a.measure(ctx, "REPORT", "tree root suite ("+shape.label+")", http.MethodGet, base+"/results/tree?group_by=suite", 400*time.Millisecond, nil, ""); err != nil {
			return err
		}
		// The tree's first expansion: expand the first group node the
		// root returned (the SPA's lazy level).
		node, err := h.firstTreeNode(ctx, base+"/results/tree?group_by=suite")
		if err != nil {
			return err
		}
		if node != "" {
			if err := a.measure(ctx, "REPORT", "tree expand depth-2 ("+shape.label+")", http.MethodGet, base+"/results/tree?group_by=suite&node="+url.QueryEscape(node), 200*time.Millisecond, nil, ""); err != nil {
				return err
			}
		}
		if err := a.measure(ctx, "REPORT", "results flat page 1 ("+shape.label+")", http.MethodGet, base+"/results?limit=100", 200*time.Millisecond, nil, ""); err != nil {
			return err
		}
		if err := a.measure(ctx, "REPORT", "results tail page ("+shape.label+")", http.MethodGet, fmt.Sprintf("%s/results?limit=100&offset=%d", base, shape.offset), 400*time.Millisecond, nil, ""); err != nil {
			return err
		}
		if err := a.measure(ctx, "DEFECTS", "failure census ("+shape.label+")", http.MethodGet, base+"/failure-groups", 400*time.Millisecond, nil, ""); err != nil {
			return err
		}
	}
	// ONE test detail (the 4000 run's failing case with the big video).
	base := fmt.Sprintf("/api/v1/projects/%s/testruns/%s", p, a.single.ID)
	det := base + "/results/" + a.bigVideoResultID
	if err := a.measure(ctx, "REPORT", "test detail document", http.MethodGet, det+"/document", 150*time.Millisecond, nil, ""); err != nil {
		return err
	}
	if err := a.measure(ctx, "REPORT", "test detail attachments (10-80MB listed)", http.MethodGet, det+"/attachments", 100*time.Millisecond, nil, ""); err != nil {
		return err
	}
	// The attachment stream: TTFB is the interactive metric; the total
	// rides the local-disk bandwidth of a 10-80 MB video (budget on the
	// full stream, wire size reported).
	if err := a.measure(ctx, "REPORT", "attachment stream (video)", http.MethodGet, det+"/attachments/"+a.videoHash, 1*time.Second, nil, ""); err != nil {
		return err
	}
	if a.defectCaseID != "" {
		if err := a.measure(ctx, "REPORT", "case history (series depth)", http.MethodGet,
			fmt.Sprintf("/api/v1/projects/%s/testcases/%s/results?limit=100", p, a.defectCaseID), 200*time.Millisecond, nil, ""); err != nil {
			return err
		}
	}
	return nil
}

// probeDefects measures the owner's named surface: the defect world at
// the series shape — the defects tab, defect detail, occurrences
// across runs, confirm-into, the dismissed filter.
func (a *audit) probeDefects(ctx context.Context) error {
	h, p := a.h, a.h.project
	if a.defectID == "" {
		return fmt.Errorf("no defect resolved — seed the series first")
	}
	fmt.Printf("  [defects @ series (defect %s)]\n", a.defectID)
	if err := a.measure(ctx, "DEFECTS", "defects tab (open, project)", http.MethodGet,
		fmt.Sprintf("/api/v1/projects/%s/defects?state=open&limit=50", p), 400*time.Millisecond, nil, ""); err != nil {
		return err
	}
	if a.seriesLast != nil {
		if err := a.measure(ctx, "DEFECTS", "defects tab (run-scoped)", http.MethodGet,
			fmt.Sprintf("/api/v1/projects/%s/defects?state=all&filter=testrun==%s&limit=50", p, a.seriesLast.ID), 400*time.Millisecond, nil, ""); err != nil {
			return err
		}
	}
	det := fmt.Sprintf("/api/v1/projects/%s/defects/%s", p, a.defectID)
	if err := a.measure(ctx, "DEFECTS", "defect detail", http.MethodGet, det, 200*time.Millisecond, nil, ""); err != nil {
		return err
	}
	if err := a.measure(ctx, "DEFECTS", "defect occurrences (all runs)", http.MethodGet, det+"/occurrences?limit=50", 300*time.Millisecond, nil, ""); err != nil {
		return err
	}
	if err := a.measure(ctx, "DEFECTS", "defect timeline", http.MethodGet, det+"/timeline", 200*time.Millisecond, nil, ""); err != nil {
		return err
	}
	// Confirm-into: a write probe against the live queue (mutates the
	// scratch world — that is the point).
	if a.queueSuggestID != "" {
		start := time.Now()
		var out struct {
			DefectID string `json:"defectId"`
		}
		if err := h.postJSON(ctx, fmt.Sprintf("/api/v1/projects/%s/triage/queue/%s/confirm", p, a.queueSuggestID), map[string]any{}, &out); err != nil {
			return fmt.Errorf("confirm-into: %w", err)
		}
		a.summary = append(a.summary, summaryRow{Group: "DEFECTS", Name: "confirm-into (write)", Value: fmt.Sprintf("%.0fms → defect %s", float64(time.Since(start).Microseconds())/1000, out.DefectID), Pass: time.Since(start) <= 500*time.Millisecond})
		// Dismiss another suggestion, then the dismissed filter.
		var q struct {
			Data []struct {
				ID string `json:"id"`
			} `json:"data"`
		}
		if err := h.getJSON(ctx, fmt.Sprintf("/api/v1/projects/%s/triage/queue?state=open&limit=10", p), &q); err == nil && len(q.Data) > 0 {
			if err := h.postJSON(ctx, fmt.Sprintf("/api/v1/projects/%s/triage/queue/%s/dismiss", p, q.Data[0].ID), nil, nil); err != nil {
				fmt.Printf("  dismiss: %v\n", err)
			}
		}
		if err := a.measure(ctx, "DEFECTS", "triage queue (dismissed filter)", http.MethodGet,
			fmt.Sprintf("/api/v1/projects/%s/triage/queue?state=dismissed&limit=50", p), 300*time.Millisecond, nil, ""); err != nil {
			return err
		}
	}
	if err := a.measure(ctx, "DEFECTS", "triage queue (open)", http.MethodGet,
		fmt.Sprintf("/api/v1/projects/%s/triage/queue?state=open&limit=50", p), 400*time.Millisecond, nil, ""); err != nil {
		return err
	}
	return nil
}

// probeLists measures the list/dashboard surfaces: the runs list, the
// trend/stack widgets over the series, compare of two 4000 runs.
func (a *audit) probeLists(ctx context.Context) error {
	h, p := a.h, a.h.project
	fmt.Println("  [lists/dashboards]")
	if err := a.measure(ctx, "LISTS", "runs list (page 50)", http.MethodGet,
		fmt.Sprintf("/api/v1/projects/%s/testruns?limit=50", p), 200*time.Millisecond, nil, ""); err != nil {
		return err
	}
	// One batched dashboards/data request: verdict trend + quality
	// stack + kpi over the series window (the dashboard board's wire).
	widgetBody := map[string]any{"queries": []map[string]any{
		{"ref": "trend", "type": "verdict-trend", "query": map[string]any{"source": "runs", "window": map[string]any{"limit": 30}}},
		{"ref": "stack", "type": "quality-stack", "query": map[string]any{"source": "runs", "window": map[string]any{"limit": 30}}},
		{"ref": "kpi", "type": "kpi", "query": map[string]any{"source": "runs"}},
	}}
	b, _ := json.Marshal(widgetBody)
	if err := a.measure(ctx, "LISTS", "dashboards batch (trend+stack+kpi)", http.MethodPost,
		fmt.Sprintf("/api/v1/projects/%s/dashboards/data", p), 800*time.Millisecond, b, "application/json"); err != nil {
		return err
	}
	// The batch must carry real chart data, not per-widget errors (a fast
	// error envelope would otherwise pass the budget).
	var widgetOut struct {
		Data struct {
			Results []struct {
				Ref   string          `json:"ref"`
				Data  json.RawMessage `json:"data"`
				Error json.RawMessage `json:"error"`
			} `json:"results"`
		} `json:"data"`
	}
	if err := h.postJSON(ctx, fmt.Sprintf("/api/v1/projects/%s/dashboards/data", p), widgetBody, &widgetOut); err != nil {
		return fmt.Errorf("dashboards data sanity: %w", err)
	}
	for _, res := range widgetOut.Data.Results {
		if len(res.Error) > 0 && string(res.Error) != "null" {
			return fmt.Errorf("widget %s answered an error: %s", res.Ref, res.Error)
		}
		if len(res.Data) == 0 || string(res.Data) == "null" {
			return fmt.Errorf("widget %s answered no data", res.Ref)
		}
	}
	if len(widgetOut.Data.Results) != 3 {
		return fmt.Errorf("dashboards batch answered %d results, want 3", len(widgetOut.Data.Results))
	}
	if a.twin != nil {
		if err := a.measure(ctx, "LISTS", "compare 4000x4000 (page 1000)", http.MethodGet,
			fmt.Sprintf("/api/v1/projects/%s/testruns/%s/compare?base=%s&limit=1000", p, a.twin.ID, a.single.ID), 1500*time.Millisecond, nil, ""); err != nil {
			return err
		}
	}
	_ = h
	return nil
}

// probeGC times one dry-run GC pass over the scratch world (the blob
// inventory walk + retention ladder + tombstone projection — the
// sweep the owner asked to see over the 1GB run; dry-run keeps the
// audit re-runnable).
func (a *audit) probeGC(ctx context.Context) error {
	fmt.Println("  [gc]")
	wall, _, err := a.h.runTimed(ctx, "gc-dry-run",
		[]string{
			"TESTORAMA_ADDR=" + strings.TrimPrefix(a.h.baseURL, "http://"),
			"TESTORAMA_DB=sqlite://" + a.h.dbPath,
			"TESTORAMA_STORAGE=fs://" + filepath.Join(a.h.dir, "data"),
			"TESTORAMA_AUTH=none",
		}, a.h.binServer, "admin", "job", "run", "gc", "--dry-run")
	pass := wall <= 60*time.Second
	a.summary = append(a.summary, summaryRow{Group: "GC", Name: "gc sweep (dry-run, 1GB world)",
		Value: fmt.Sprintf("%.1fs", wall.Seconds()), Pass: pass})
	fmt.Printf("  %-34s %7.1fs  %s\n", "gc sweep (dry-run)", wall.Seconds(), verdict(pass))
	return err
}

// firstTreeNode fetches the tree and returns the first expandable group
// node's path ("" when none).
func (h *harness) firstTreeNode(ctx context.Context, path string) (string, error) {
	var out struct {
		Data struct {
			Children []struct {
				Path       string `json:"path"`
				Expandable bool   `json:"expandable"`
			} `json:"children"`
		} `json:"data"`
	}
	if err := h.getJSON(ctx, path, &out); err != nil {
		return "", err
	}
	for _, n := range out.Data.Children {
		if n.Expandable && n.Path != "" {
			return n.Path, nil
		}
	}
	return "", nil
}
