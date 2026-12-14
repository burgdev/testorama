// Integration tests for triage/defects/mutes (openspec add-triage-defects,
// spec 12): failure → fingerprint → attach-or-suggest e2e over real uploads,
// recurring-failure attach + known rendering, scope suggestions (suggest
// only, no silent action), the defect lifecycle incl. both verified paths
// and mute lift, prefill links with markers, auth scopes (triager vs
// viewer), and outbox-consumer catch-up after restart. Race detector on
// (CI runs -race).
package server_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/server"
	"github.com/burgdev/testorama/internal/storage"
	"github.com/burgdev/testorama/internal/testutil/wait"
	"github.com/burgdev/testorama/internal/triage"
)

// triageEnv is a full server with a fast, cancellable triage consumer.
type triageEnv struct {
	ts     *httptest.Server
	dbh    *db.DB
	client *http.Client
	cancel context.CancelFunc
	srv    *server.Server
}

// newTriageEnv boots the server with fast matcher loops; triOpts tunes the
// triage settings (verify window etc.).
func newTriageEnv(t *testing.T, cfgOpts func(*config.Config), triOpts func(*triage.Settings)) *triageEnv {
	t.Helper()
	return newTriageEnvRaw(t, cfgOpts, triOpts, "")
}

// newTriageEnvRaw also pins a config dir (prefill-link tests).
func newTriageEnvRaw(t *testing.T, cfgOpts func(*config.Config), triOpts func(*triage.Settings), configDir string) *triageEnv {
	t.Helper()
	dir := t.TempDir()
	ctx := context.Background()
	d, err := server.OpenEnvDB(t, ctx, filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	st, err := storage.NewFS(filepath.Join(dir, "objects"))
	if err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{
		Addr:               ":0",
		DBURL:              "sqlite://" + filepath.Join(dir, "test.db"),
		StorageURL:         "fs://" + filepath.Join(dir, "objects"),
		DiskCapRatio:       0.90,
		AutoCreateProjects: true,
		ConfigDir:          configDir,
		// API-role default (openspec fix-test-mechanics-batch-6): keep
		// ops.Registry background jobs (analytics-rollup, audit-prune,
		// state-snapshot, usage-refresh, milestone-pull, quota, gc) off
		// so scheduled job.run / job.finished rows cannot race read-only
		// d0Snapshot brackets while triage.Consumer stays active;
		// callers needing worker jobs may override Roles in cfgOpts
		// (same precedent as itVisEnv in it_visibility_test.go).
		Roles: config.RoleAPI,
		Limits: config.Limits{
			MaxBodyBytes:      100 << 20,
			MaxFileBytes:      50 << 20,
			MaxMultipartParts: 20000,
			ZipBombFactor:     10,
		},
	}
	if cfgOpts != nil {
		cfgOpts(cfg)
	}
	settings := triage.DefaultSettings()
	settings.PollInterval = 40 * time.Millisecond
	settings.SweepInterval = 80 * time.Millisecond
	if triOpts != nil {
		triOpts(&settings)
	}
	svc := ingest.NewService(d, st, ingest.Options{
		AutoCreateProjects: true,
		DiskCapRatio:       cfg.DiskCapRatio,
		Disk:               ops.NewChecker(filepath.Join(dir, "objects")),
	})
	triCtx, cancel := context.WithCancel(context.Background())
	srv := server.NewWithOptions(cfg, d, st, svc, nil, server.Options{
		Triage:       &settings,
		TriageCtx:    triCtx,
		IPRatePerMin: -1, // poll loops exceed the 120/min pre-auth cap
	})
	t.Cleanup(func() { _ = d.Close() }) // registered before serveEnv: runs after the listener and the server closed
	ts := serveEnv(t, srv)
	// Registered after the server/db cleanup so it runs FIRST (LIFO):
	// stop the consumer loops before the pools close, or they log a burst
	// of closed-database errors on every test teardown.
	t.Cleanup(cancel)
	return &triageEnv{ts: ts, dbh: d, client: ts.Client(), cancel: cancel, srv: srv}
}

func (e *triageEnv) post(t *testing.T, url string, body any, hdr map[string]string) (int, map[string]any) {
	t.Helper()
	var rd *bytes.Reader
	switch b := body.(type) {
	case nil:
		rd = bytes.NewReader(nil)
	case []byte:
		rd = bytes.NewReader(b)
	default:
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		rd = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(http.MethodPost, e.ts.URL+url, rd)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	return e.do(t, req)
}

func (e *triageEnv) do(t *testing.T, req *http.Request) (int, map[string]any) {
	t.Helper()
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var body map[string]any
	buf := new(bytes.Buffer)
	_, _ = buf.ReadFrom(resp.Body)
	if buf.Len() > 0 {
		_ = json.Unmarshal(buf.Bytes(), &body)
	}
	return resp.StatusCode, body
}

func (e *triageEnv) get(t *testing.T, url string, hdr map[string]string) (int, map[string]any) {
	req, err := http.NewRequest(http.MethodGet, e.ts.URL+url, nil)
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	return e.do(t, req)
}

func (e *triageEnv) del(t *testing.T, url string) (int, map[string]any) {
	req, err := http.NewRequest(http.MethodDelete, e.ts.URL+url, nil)
	if err != nil {
		t.Fatal(err)
	}
	return e.do(t, req)
}

// put sends one JSON PUT (the pattern-override lane).
func (e *triageEnv) put(t *testing.T, url string, body any) (int, map[string]any) {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequest(http.MethodPut, e.ts.URL+url, bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	return e.do(t, req)
}

// uploadResult POSTs one allure2-shaped result JSON to the batch lane
// (a unique X-Testrun-Ref makes each upload its own testRun).
func (e *triageEnv) uploadResult(t *testing.T, result map[string]any, hdr map[string]string) (int, map[string]any) {
	t.Helper()
	raw, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequest(http.MethodPost,
		e.ts.URL+"/api/v1/projects/proj/uploads", bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Testrun-Ref", mstr(t, result, "uuid"))
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	return e.do(t, req)
}

// upload uploads without extra headers (the common test path).
func (e *triageEnv) upload(t *testing.T, result map[string]any) (int, map[string]any) {
	return e.uploadResult(t, result, nil)
}

// failedResult builds a failed allure2 result with a trace.
func failedResult(uuid, historyID, fullName, message, trace string) map[string]any {
	return map[string]any{
		"uuid": uuid, "historyId": historyID, "name": fullName, "fullName": fullName,
		"status": "failed", "stage": "finished",
		"statusDetails": map[string]any{"message": message, "trace": trace},
		"start":         time.Now().UnixMilli() - 1000, "stop": time.Now().UnixMilli(),
	}
}

func passedResult(uuid, historyID, fullName string) map[string]any {
	return map[string]any{
		"uuid": uuid, "historyId": historyID, "name": fullName, "fullName": fullName,
		"status": "passed", "stage": "finished",
		"start": time.Now().UnixMilli() - 500, "stop": time.Now().UnixMilli(),
	}
}

const (
	msgDeclined = "expected 'OK' got 'CARD_DECLINED'"
	msgTimeout  = "page.waitForSelector: Timeout 30000ms exceeded waiting for selector 'button.pay'"
)

func traceDeclined(line int) string {
	return fmt.Sprintf("AssertionError: expected 'OK' got 'CARD_DECLINED'\n    at ShopTests.checkout (shop.spec.ts:%d)\n    at runTest (runner.js:100)", line)
}

// eventuallyBound is the shared poll bound (openspec fix-server-red-set-2,
// R8: 8 s -> 20 s): d0Settle's cursor wait rides it, and under the
// battery's load a plane may need the margin — a real failure still reds,
// twelve seconds later.
const eventuallyBound = 20 * time.Second

// eventually polls fn until it returns true (bounded: eventuallyBound).
func eventually(t *testing.T, what string, fn func() bool) {
	t.Helper()
	deadline := time.Now().Add(eventuallyBound)
	for time.Now().Before(deadline) {
		if fn() {
			return
		}
		time.Sleep(30 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

// queueSuggestions fetches triage queue entries (state filter optional).
func (e *triageEnv) queueSuggestions(t *testing.T, state string) []map[string]any {
	t.Helper()
	url := "/api/v1/projects/proj/triage/queue"
	if state != "" {
		url += "?state=" + state
	}
	code, body := e.get(t, url, nil)
	if code != 200 {
		t.Fatalf("queue list: %d %v", code, body)
	}
	raw, _ := json.Marshal(body["data"])
	var items []map[string]any
	_ = json.Unmarshal(raw, &items)
	return items
}

func mstr(t *testing.T, m map[string]any, key string) string {
	t.Helper()
	v, ok := m[key].(string)
	if !ok {
		t.Fatalf("key %q missing/not string in %v", key, m)
	}
	return v
}

func mnum(t *testing.T, m map[string]any, key string) float64 {
	t.Helper()
	v, ok := m[key].(float64)
	if !ok {
		t.Fatalf("key %q missing/not numeric in %v", key, m)
	}
	return v
}

// --- e2e: failure → suggestion → confirm → recurring attach → fix → unmute → verified ---

func TestTriageFailureToDefectLifecycleE2E(t *testing.T) {
	t.Parallel()
	e := newTriageEnv(t, nil, nil)
	// occurrence, N=1: one all-green run verifies (the new default mode;
	// N keeps the lifecycle flow single-run).
	if code, b := e.put(t, "/api/v1/admin/triage/resolution-policy", map[string]any{"n": 1}); code != 200 {
		t.Fatalf("policy: %d %v", code, b)
	}

	// Two failing cases in testRun 1 (distinct signatures).
	if code, body := e.upload(t, failedResult("f1000000-0000-0000-0000-000000000001",
		"hist-checkout", "ShopTests.guest can check out", msgDeclined, traceDeclined(42))); code != 200 {
		t.Fatalf("upload 1: %d %v", code, body)
	}
	if code, body := e.upload(t, failedResult("f1000000-0000-0000-0000-000000000002",
		"hist-pay", "ShopTests.pay works", msgTimeout, "TimeoutError: page.waitForSelector: Timeout 30000ms exceeded\n    at ShopTests.pay (pay.spec.ts:9)")); code != 200 {
		t.Fatalf("upload 2: %d %v", code, body)
	}

	// Both failures land in the queue as open fingerprint suggestions.
	eventually(t, "two open fingerprint suggestions", func() bool {
		return len(e.queueSuggestions(t, "open")) == 2
	})
	var checkoutSugg map[string]any
	for _, s := range e.queueSuggestions(t, "open") {
		if strings.Contains(mstr(t, s, "sampleMessage"), "CARD_DECLINED") {
			checkoutSugg = s
		}
	}
	if checkoutSugg == nil {
		t.Fatal("checkout suggestion missing")
	}

	// Bulk-confirm both (queue bulk op): two defects, state known.
	ids := []string{}
	for _, s := range e.queueSuggestions(t, "open") {
		ids = append(ids, mstr(t, s, "id"))
	}
	code, body := e.post(t, "/api/v1/projects/proj/triage/queue/bulk",
		map[string]any{"ids": ids, "action": "confirm", "category": "product"}, nil)
	if code != 200 || mnum(t, body["data"].(map[string]any), "confirmed") != 2 {
		t.Fatalf("bulk confirm: %d %v", code, body)
	}
	eventually(t, "queue drained", func() bool { return len(e.queueSuggestions(t, "open")) == 0 })

	// Defect list: 2 known product defects.
	code, dbody := e.get(t, "/api/v1/projects/proj/defects?state=known&category=product", nil)
	if code != 200 {
		t.Fatalf("defects: %d %v", code, dbody)
	}
	defects := dbody["data"].([]any)
	if len(defects) != 2 {
		t.Fatalf("want 2 known defects, got %v", dbody)
	}
	var defectID string
	for _, d := range defects {
		dm := d.(map[string]any)
		if strings.Contains(mstr(t, dm, "title"), "CARD_DECLINED") {
			defectID = mstr(t, dm, "id")
		}
	}
	if defectID == "" {
		t.Fatalf("checkout defect not found: %v", defects)
	}

	// Confirm effects: link + occurrence + defect-driven mute; the case
	// view renders muted (zero-coupling join on the query layer's flag).
	code, dd := e.get(t, "/api/v1/projects/proj/defects/"+defectID, nil)
	if code != 200 {
		t.Fatalf("defect detail: %d %v", code, dd)
	}
	detail := dd["data"].(map[string]any)
	links := detail["links"].([]any)
	if len(links) != 1 {
		t.Fatalf("want 1 linked case, got %v", links)
	}
	caseID := mstr(t, links[0].(map[string]any), "caseId")
	eventually(t, "case muted in case view", func() bool {
		code, cb := e.get(t, "/api/v1/projects/proj/testcases", nil)
		if code != 200 {
			return false
		}
		for _, c := range cb["data"].([]any) {
			cm := c.(map[string]any)
			if cm["id"] == caseID {
				return cm["muted"] == true
			}
		}
		return false
	})
	code, mb := e.get(t, "/api/v1/projects/proj/mutes?case="+caseID, nil)
	if code != 200 || len(mb["data"].([]any)) != 1 {
		t.Fatalf("mutes for case: %d %v", code, mb)
	}

	// Recurring failure (testRun 2, same signature under noise: different
	// line numbers/uuid) → attaches to the defect, no new suggestion.
	if code, ub := e.upload(t, failedResult("f2000000-0000-0000-0000-000000000001",
		"hist-checkout", "ShopTests.guest can check out", msgDeclined+"\nretry 2 of 5 after 900ms", traceDeclined(99))); code != 200 {
		t.Fatalf("recurring upload: %d %v", code, ub)
	}
	eventually(t, "occurrence attached (recurring failure renders known)", func() bool {
		code, dd := e.get(t, "/api/v1/projects/proj/defects/"+defectID, nil)
		if code != 200 {
			return false
		}
		d := dd["data"].(map[string]any)["defect"].(map[string]any)
		return mnum(t, d, "occurrences") == 2 && d["state"] == "known"
	})
	if got := len(e.queueSuggestions(t, "open")); got != 0 {
		t.Fatalf("recurring failure re-opened triage (want suppression): %d open", got)
	}

	// Fix → mutes lift; then a green run auto-verifies (explicit-links path).
	code, tb := e.post(t, "/api/v1/projects/proj/defects/"+defectID+"/transition",
		map[string]any{"to": "fixed", "note": "fix shipped"}, nil)
	if code != 200 || mstr(t, tb["data"].(map[string]any), "state") != "fixed" {
		t.Fatalf("transition fixed: %d %v", code, tb)
	}
	eventually(t, "mute lifted on fixed (case unmuted)", func() bool {
		code, mb := e.get(t, "/api/v1/projects/proj/mutes?case="+caseID, nil)
		return code == 200 && len(mb["data"].([]any)) == 0
	})
	eventually(t, "case view unmuted", func() bool {
		code, cb := e.get(t, "/api/v1/projects/proj/testcases", nil)
		if code != 200 {
			return false
		}
		for _, c := range cb["data"].([]any) {
			if c.(map[string]any)["id"] == caseID {
				return c.(map[string]any)["muted"] != true
			}
		}
		return false
	})
	// A failure on a FIXED defect reopens it (verified path not yet taken).
	if code, ub := e.upload(t, failedResult("f3000000-0000-0000-0000-000000000001",
		"hist-checkout", "ShopTests.guest can check out", msgDeclined, traceDeclined(7))); code != 200 {
		t.Fatalf("regression upload: %d %v", code, ub)
	}
	eventually(t, "defect reopened to known", func() bool {
		code, dd := e.get(t, "/api/v1/projects/proj/defects/"+defectID, nil)
		if code != 200 {
			return false
		}
		d := dd["data"].(map[string]any)["defect"].(map[string]any)
		return d["state"] == "known" && mnum(t, d, "occurrences") == 3
	})
	// Fix again, then green run → auto-verified.
	if code, tb := e.post(t, "/api/v1/projects/proj/defects/"+defectID+"/transition",
		map[string]any{"to": "fixed"}, nil); code != 200 {
		t.Fatalf("re-fix: %d %v", code, tb)
	}
	if code, ub := e.upload(t, passedResult("p4000000-0000-0000-0000-000000000001",
		"hist-checkout", "ShopTests.guest can check out")); code != 200 {
		t.Fatalf("green upload: %d %v", code, ub)
	}
	eventually(t, "auto-verified (all linked cases green after fixed_at)", func() bool {
		code, dd := e.get(t, "/api/v1/projects/proj/defects/"+defectID, nil)
		if code != 200 {
			return false
		}
		d := dd["data"].(map[string]any)["defect"].(map[string]any)
		return d["state"] == "verified" && d["verifiedAt"] != nil
	})

	// Invalid transition is rejected by the machine.
	code, eb := e.post(t, "/api/v1/projects/proj/defects/"+defectID+"/transition",
		map[string]any{"to": "bogus"}, nil)
	if code != 400 {
		t.Fatalf("bogus transition: %d %v", code, eb)
	}
}

// --- scope suggestions: suggest only, never silent auto-attach ---

func TestTriageScopeSuggestionNoSilentAction(t *testing.T) {
	t.Parallel()
	e := newTriageEnv(t, nil, nil)

	// The project must exist before defects reference it (upload creates it).
	if code, ub := e.upload(t, passedResult("s0000000-0000-0000-0000-000000000000",
		"hist-nightly-seed", "Nightly.seed")); code != 200 {
		t.Fatalf("seed upload: %d %v", code, ub)
	}

	// Manual defect, known, scoped to nightly branches via RSQL over
	// testRun props (no fingerprint — scope-only defect).
	code, body := e.post(t, "/api/v1/projects/proj/defects", map[string]any{
		"title": "nightly infra flakiness", "scopes": []string{"rsql:branch==nightly"},
	}, nil)
	if code != 201 {
		t.Fatalf("create defect: %d %v", code, body)
	}
	code, tb := e.post(t, "/api/v1/projects/proj/defects/"+mstr(t, body["data"].(map[string]any), "id")+"/transition",
		map[string]any{"to": "known"}, nil)
	if code != 200 {
		t.Fatalf("transition known: %d %v", code, tb)
	}
	defectID := mstr(t, body["data"].(map[string]any), "id")

	// A failing nightly result: the testRun carries branch=nightly via
	// environment.properties riding the multipart batch.
	res := failedResult("s1000000-0000-0000-0000-000000000001", "hist-nightly-a",
		"Nightly.replication works", "connection refused", "ConnectionRefusedError: connect ECONNREFUSED 10.0.0.5:5432")
	raw, _ := json.Marshal(res)
	if code, ub := e.uploadMultipart(t, map[string][]byte{
		"s1000000-0000-0000-0000-000000000001-result.json": raw,
		"environment.properties":                           []byte("branch=nightly\n"),
	}, "nightly-1"); code != 200 {
		t.Fatalf("nightly upload: %d %v", code, ub)
	}

	// The scope defect SUGGESTS a link; it must not auto-attach.
	eventually(t, "scope suggestion appears", func() bool {
		for _, s := range e.queueSuggestions(t, "open") {
			if s["kind"] == "scope" && s["defectId"] == defectID {
				return true
			}
		}
		return false
	})
	code, dd := e.get(t, "/api/v1/projects/proj/defects/"+defectID, nil)
	if code != 200 {
		t.Fatalf("defect detail: %d %v", code, dd)
	}
	detail := dd["data"].(map[string]any)
	if n := len(detail["links"].([]any)); n != 0 {
		t.Fatalf("scope defect silently auto-linked %d cases (suggest only!)", n)
	}
	if n := len(detail["occurrences"].([]any)); n != 0 {
		t.Fatalf("scope defect silently attached %d occurrences", n)
	}

	// Confirm the scope suggestion → explicit link (human action).
	var suggID string
	for _, s := range e.queueSuggestions(t, "open") {
		if s["kind"] == "scope" {
			suggID = mstr(t, s, "id")
		}
	}
	code, cb := e.post(t, "/api/v1/projects/proj/triage/queue/"+suggID+"/confirm", map[string]any{}, nil)
	if code != 200 {
		t.Fatalf("confirm scope suggestion: %d %v", code, cb)
	}
	eventually(t, "case linked after confirm", func() bool {
		code, dd := e.get(t, "/api/v1/projects/proj/defects/"+defectID, nil)
		if code != 200 {
			return false
		}
		return len(dd["data"].(map[string]any)["links"].([]any)) == 1
	})
}

// uploadMultipart posts files with a testRun ref (props ride along).
func (e *triageEnv) uploadMultipart(t *testing.T, files map[string][]byte, testRunRef string) (int, map[string]any) {
	t.Helper()
	body, ct := multipartBody(t, files)
	req, err := http.NewRequest(http.MethodPost,
		e.ts.URL+"/api/v1/projects/proj/uploads?testrun_ref="+testRunRef, bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", ct)
	return e.do(t, req)
}

// --- verified: scope-only quiet-window path ---

func TestTriageScopeOnlyVerifiedWindow(t *testing.T) {
	t.Parallel()
	e := newTriageEnv(t, nil, func(s *triage.Settings) {
		s.VerifyWindow = 300 * time.Millisecond
	})
	// The legacy rule, pinned as the quietWindow policy (its window rides
	// the tuned VerifyWindow when the policy leaves withinDays unset).
	if code, b := e.put(t, "/api/v1/admin/triage/resolution-policy", map[string]any{"mode": "quietWindow"}); code != 200 {
		t.Fatalf("policy: %d %v", code, b)
	}

	if code, ub := e.upload(t, passedResult("s0000000-0000-0000-0000-000000000000",
		"hist-scope-seed", "Scope.seed")); code != 200 {
		t.Fatalf("seed upload: %d %v", code, ub)
	}

	code, body := e.post(t, "/api/v1/projects/proj/defects", map[string]any{
		"title": "staging disk full", "scopes": []string{"label:env=staging-full"},
	}, nil)
	if code != 201 {
		t.Fatalf("create scope defect: %d %v", code, body)
	}
	id := mstr(t, body["data"].(map[string]any), "id")
	for _, to := range []string{"known", "fixed"} {
		if code, tb := e.post(t, "/api/v1/projects/proj/defects/"+id+"/transition",
			map[string]any{"to": to}, nil); code != 200 {
			t.Fatalf("transition %s: %d %v", to, code, tb)
		}
	}

	// Backdate fixed_at past the verify window with no scope-matching
	// failure since (none was ever uploaded).
	if _, err := e.dbh.Write.ExecContext(context.Background(),
		`UPDATE defects SET fixed_at = ? WHERE id = ?`,
		time.Now().Add(-2*time.Second).UnixMilli(), id); err != nil {
		t.Fatal(err)
	}
	eventually(t, "scope-only defect auto-verified after quiet window", func() bool {
		code, dd := e.get(t, "/api/v1/projects/proj/defects/"+id, nil)
		if code != 200 {
			return false
		}
		return dd["data"].(map[string]any)["defect"].(map[string]any)["state"] == "verified"
	})
}

// --- mutes: manual with expiry auto-lifts; defect-driven lifts on fixed ---

func TestTriageMuteExpiryAutoLifts(t *testing.T) {
	t.Parallel()
	e := newTriageEnv(t, nil, nil)

	if code, ub := e.upload(t, failedResult("m1000000-0000-0000-0000-000000000001",
		"hist-mute", "Flaky.widget renders", msgTimeout, "TimeoutError: timeout")); code != 200 {
		t.Fatalf("upload: %d %v", code, ub)
	}
	// quiet box (-race): 1.19s (68ms non-race; TestTriageMuteExpiryAutoLifts, 2026-12-12);
	// 50x (1m0s) covers a 20-hog saturated -race run (4.23s measured).
	wait.For(t, wait.Bound{
		What:     "suggestion for the case",
		Quiet:    1200 * time.Millisecond,
		Multiple: 50,
		Every:    30 * time.Millisecond,
	}, func() bool { return len(e.queueSuggestions(t, "open")) == 1 })
	sg := e.queueSuggestions(t, "open")[0]
	caseID := mstr(t, sg, "caseId")

	// Manual mute with a far-future expiry (exercises CreateMute's future-until
	// path without racing the visibility check under load), then backdated past
	// now to exercise the real expiry sweep (matching TestTriageScopeOnlyVerifiedWindow).
	until := time.Now().Add(time.Hour).UnixMilli()
	code, mb := e.post(t, "/api/v1/projects/proj/mutes",
		map[string]any{"caseId": caseID, "reason": "infra flake window", "until": until}, nil)
	if code != 201 {
		t.Fatalf("create mute: %d %v", code, mb)
	}
	muteID := mstr(t, mb["data"].([]any)[0].(map[string]any), "id")

	// Visible while live…
	code, ml := e.get(t, "/api/v1/projects/proj/mutes?case="+caseID, nil)
	if code != 200 || len(ml["data"].([]any)) != 1 {
		t.Fatalf("mute visible: %d %v", code, ml)
	}
	// Backdate mutes.until past now so the sweep observes an expired mute.
	if _, err := e.dbh.Write.ExecContext(context.Background(),
		e.dbh.Rebind("UPDATE mutes SET until = ? WHERE id = ?"),
		time.Now().Add(-time.Second).UnixMilli(), muteID); err != nil {
		t.Fatal(err)
	}
	// …auto-lifted by the sweep on expiry (mutes lift = row deleted; the
	// active-only view hides expired rows before the sweep runs, so wait
	// on the all-rows view).
	// quiet box (-race): 93ms (62ms non-race; TestTriageMuteExpiryAutoLifts, 2026-12-12);
	// 600x (1m0s) covers a 20-hog saturated -race run (3.06s measured).
	wait.For(t, wait.Bound{
		What:     "mute expired and lifted",
		Quiet:    100 * time.Millisecond,
		Multiple: 600,
		Every:    30 * time.Millisecond,
	}, func() bool {
		code, ml := e.get(t, "/api/v1/projects/proj/mutes?case="+caseID+"&all=1", nil)
		return code == 200 && len(ml["data"].([]any)) == 0
	})
	// The sweep writes lift history: the expiry leaves a triage action row
	// (the raw DELETE it replaced wrote none).
	// quiet box (-race): 1.5ms (within one 30ms poll tick; TestTriageMuteExpiryAutoLifts, 2026-12-12);
	// 1000x (30s) covers a 20-hog saturated -race run (13.6ms measured).
	wait.For(t, wait.Bound{
		What:     "expiry lift history in the triage log",
		Quiet:    30 * time.Millisecond,
		Multiple: 1000,
		Every:    30 * time.Millisecond,
	}, func() bool {
		var n int64
		q := e.dbh.Rebind("SELECT COUNT(*) FROM triage WHERE note LIKE ?")
		if err := e.dbh.Read.QueryRowContext(context.Background(), q, "mute expired (case "+caseID+")%").Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n == 1
	})
	// Lifting an already-lifted mute is a 404.
	if code, _ := e.del(t, "/api/v1/projects/proj/mutes/"+muteID); code != 404 {
		t.Fatalf("double lift: want 404, got %d", code)
	}
	// Reason is required.
	if code, _ := e.post(t, "/api/v1/projects/proj/mutes",
		map[string]any{"caseId": caseID}, nil); code != 400 {
		t.Fatalf("mute without reason: want 400, got %d", code)
	}
}

// --- prefill links carry the marker ---

func TestTriagePrefillLinksCarryMarkers(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	links := `
- name: gitlab
  scope: defect
  title: "[{defect.category}] {test.full_name} failed on {props.branch}"
  body: |
    {test.message|first_line}
    Fingerprint: {defect.fingerprint}
    TestRun: {testrun.url}
  url: "https://gitlab.example/group/acme/-/issues/new?issue[title]={title}&issue[description]={body}"
- name: board
  scope: test
  title: "{test.name} needs a look"
  url: "https://board.example/new?title={title}"
`
	writeFileT(t, filepath.Join(dir, "links.yaml"), links)

	e := newTriageEnvRaw(t, func(c *config.Config) { c.BaseURL = "https://testorama.example" }, nil, dir)

	// A failing result + a confirmed defect give every namespace content.
	// The testRun carries branch=main so the props namespace substitutes.
	pfRes := failedResult("p1000000-0000-0000-0000-000000000001",
		"hist-prefill", "ShopTests.prefill target", msgDeclined, traceDeclined(3))
	pfRaw, _ := json.Marshal(pfRes)
	if code, ub := e.uploadMultipart(t, map[string][]byte{
		"p1000000-0000-0000-0000-000000000001-result.json": pfRaw,
		"environment.properties":                           []byte("branch=main\n"),
	}, "prefill-1"); code != 200 {
		t.Fatalf("upload: %d %v", code, ub)
	}
	eventually(t, "suggestion", func() bool { return len(e.queueSuggestions(t, "open")) == 1 })
	sg := e.queueSuggestions(t, "open")[0]
	code, cb := e.post(t, "/api/v1/projects/proj/triage/queue/"+mstr(t, sg, "id")+"/confirm",
		map[string]any{"category": "product"}, nil)
	if code != 200 {
		t.Fatalf("confirm: %d %v", code, cb)
	}
	defectID := mstr(t, cb["data"].(map[string]any), "defectId")
	caseID := mstr(t, sg, "caseId")

	// Templates list.
	code, lb := e.get(t, "/api/v1/projects/proj/links", nil)
	if code != 200 || len(lb["data"].([]any)) != 2 {
		t.Fatalf("links list: %d %v", code, lb)
	}

	// Defect-scoped render: marker injected, namespaces substituted,
	// title/body URL-encoded into the new-issue URL.
	code, pb := e.get(t, "/api/v1/projects/proj/testcases/"+caseID+"/prefill?template=gitlab&defect="+defectID, nil)
	if code != 200 {
		t.Fatalf("prefill: %d %v", code, pb)
	}
	pd := pb["data"].(map[string]any)
	title := mstr(t, pd, "title")
	if !strings.Contains(title, "[product] ShopTests.prefill target failed on main") {
		t.Errorf("title not substituted: %q", title)
	}
	bodyTxt := mstr(t, pd, "body")
	if !strings.Contains(bodyTxt, "<!-- testorama-defect:"+defectID+" -->") {
		t.Errorf("marker missing from body: %q", bodyTxt)
	}
	if !strings.Contains(bodyTxt, "expected 'OK' got 'CARD_DECLINED'") {
		t.Errorf("test.message|first_line not substituted: %q", bodyTxt)
	}
	if !strings.Contains(bodyTxt, "Fingerprint: ") {
		t.Errorf("defect.fingerprint not substituted: %q", bodyTxt)
	}
	if !strings.Contains(bodyTxt, "https://testorama.example/testruns/") {
		t.Errorf("testrun.url not substituted: %q", bodyTxt)
	}
	urlOut := mstr(t, pd, "url")
	if !strings.HasPrefix(urlOut, "https://gitlab.example/group/acme/-/issues/new?") {
		t.Errorf("url wrong: %q", urlOut)
	}
	if !strings.Contains(urlOut, "issue[title]=%5Bproduct%5D") {
		t.Errorf("rendered title not query-encoded into url: %q", urlOut)
	}

	// Test-scoped render works without a defect and injects no marker.
	code, pb2 := e.get(t, "/api/v1/projects/proj/testcases/"+caseID+"/prefill?template=board", nil)
	if code != 200 {
		t.Fatalf("prefill board: %d %v", code, pb2)
	}
	if b := mstr(t, pb2["data"].(map[string]any), "body"); strings.Contains(b, "testorama-defect") {
		t.Errorf("test-scope body should carry no marker: %q", b)
	}

	// Defect-scope template without ?defect= is a 400 with guidance.
	code, eb := e.get(t, "/api/v1/projects/proj/testcases/"+caseID+"/prefill?template=gitlab", nil)
	if code != 400 {
		t.Fatalf("defect-scope without defect: want 400, got %d %v", code, eb)
	}
}

func writeFileT(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// --- manual verify from known lifts defect-driven mutes ---

// Manual verify is allowed from ANY state — it can skip fixed, where the
// mutes lift happens. A verified defect must drive no mutes either way.
func TestTriageManualVerifyLiftsDefectMutes(t *testing.T) {
	t.Parallel()
	e := newTriageEnv(t, nil, nil)

	if code, ub := e.upload(t, failedResult("v1000000-0000-0000-0000-000000000001",
		"hist-verify", "Verify.manual skips fixed", msgTimeout, "TimeoutError: timeout")); code != 200 {
		t.Fatalf("upload: %d %v", code, ub)
	}
	eventually(t, "suggestion", func() bool { return len(e.queueSuggestions(t, "open")) == 1 })
	sg := e.queueSuggestions(t, "open")[0]
	caseID := mstr(t, sg, "caseId")
	code, cb := e.post(t, "/api/v1/projects/proj/triage/queue/"+mstr(t, sg, "id")+"/confirm",
		map[string]any{"category": "product"}, nil)
	if code != 200 {
		t.Fatalf("confirm: %d %v", code, cb)
	}
	defectID := mstr(t, cb["data"].(map[string]any), "defectId")

	// Known defect → the case carries a defect-driven mute.
	code, ml := e.get(t, "/api/v1/projects/proj/mutes?case="+caseID, nil)
	if code != 200 || len(ml["data"].([]any)) != 1 {
		t.Fatalf("defect-driven mute expected: %d %v", code, ml)
	}
	if mstr(t, ml["data"].([]any)[0].(map[string]any), "defectId") != defectID {
		t.Fatalf("mute not defect-driven: %v", ml)
	}

	// Manual verify straight from known (skipping fixed) → the mute lifts.
	code, tb := e.post(t, "/api/v1/projects/proj/defects/"+defectID+"/transition",
		map[string]any{"to": "verified", "note": "shipped and confirmed by hand"}, nil)
	if code != 200 || mstr(t, tb["data"].(map[string]any), "state") != "verified" {
		t.Fatalf("manual verify: %d %v", code, tb)
	}
	eventually(t, "mute lifted on manual verify", func() bool {
		code, ml := e.get(t, "/api/v1/projects/proj/mutes?case="+caseID+"&all=1", nil)
		return code == 200 && len(ml["data"].([]any)) == 0
	})
	// The lift wrote triage action history for the defect-driven mute.
	var n int64
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM triage WHERE defect_id = ? AND note LIKE 'mute lifted%'`, defectID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("want 1 lift-history row, got %d", n)
	}
}

// --- mutes list pagination ---

func TestTriageMutesListPagination(t *testing.T) {
	t.Parallel()
	e := newTriageEnv(t, nil, nil)

	// Three failing cases → three mutes (via suggestion caseIds). The
	// messages must NORMALIZE differently (distinct words, not numbers —
	// numbers collapse to <n>): under the unscoped default the case key
	// no longer splits same-shape failures, so three normalize-identical
	// failures would aggregate into ONE suggestion instead of three.
	for i, shape := range []string{"checkout", "search", "pay"} {
		if code, ub := e.upload(t, failedResult(
			fmt.Sprintf("g1000000-0000-0000-0000-00000000000%d", i+1),
			fmt.Sprintf("hist-page-%d", i+1), fmt.Sprintf("Page.case %d", i+1),
			fmt.Sprintf("boom %s", shape), fmt.Sprintf("BoomError: %s\n    at X (x.ts:1)", shape))); code != 200 {
			t.Fatalf("upload %d: %d %v", i+1, code, ub)
		}
	}
	eventually(t, "three suggestions", func() bool { return len(e.queueSuggestions(t, "open")) == 3 })
	caseIDs := []string{}
	for _, s := range e.queueSuggestions(t, "open") {
		caseIDs = append(caseIDs, mstr(t, s, "caseId"))
	}
	code, mb := e.post(t, "/api/v1/projects/proj/mutes",
		map[string]any{"caseIds": caseIDs, "reason": "pagination fixture"}, nil)
	if code != 201 || len(mb["data"].([]any)) != 3 {
		t.Fatalf("create mutes: %d %v", code, mb)
	}

	// Page 1: two of three, total 3, page envelope present.
	code, p1 := e.get(t, "/api/v1/projects/proj/mutes?limit=2", nil)
	if code != 200 {
		t.Fatalf("mutes page 1: %d %v", code, p1)
	}
	if len(p1["data"].([]any)) != 2 || mnum(t, p1["page"].(map[string]any), "total") != 3 {
		t.Fatalf("page 1 wrong: %v", p1)
	}
	// Page 2: the remaining one; no overlap with page 1.
	code, p2 := e.get(t, "/api/v1/projects/proj/mutes?limit=2&offset=2", nil)
	if code != 200 || len(p2["data"].([]any)) != 1 {
		t.Fatalf("page 2 wrong: %d %v", code, p2)
	}
	idOf := func(m map[string]any) string { return mstr(t, m, "id") }
	if idOf(p2["data"].([]any)[0].(map[string]any)) == idOf(p1["data"].([]any)[0].(map[string]any)) ||
		idOf(p2["data"].([]any)[0].(map[string]any)) == idOf(p1["data"].([]any)[1].(map[string]any)) {
		t.Fatalf("pages overlap: %v %v", p1["data"], p2["data"])
	}
	// The case filter composes with pagination.
	code, cf := e.get(t, "/api/v1/projects/proj/mutes?case="+caseIDs[0], nil)
	if code != 200 || len(cf["data"].([]any)) != 1 || mnum(t, cf["page"].(map[string]any), "total") != 1 {
		t.Fatalf("case filter + pagination: %d %v", code, cf)
	}
}

// --- auth scopes: viewer reads, triager writes ---

func TestTriageAuthScopesViewerVsTriager(t *testing.T) {
	t.Parallel()
	e := newTriageEnv(t, func(c *config.Config) {
		c.AuthMode = config.AuthKeys
		c.AdminToken = adminToken
		c.KeyPepper = "triage-test-pepper"
		c.RateReadPerMin = 0 // the queue poll loop would trip the default cap
	}, nil)

	adminHdr := map[string]string{"Authorization": "Bearer " + adminToken}
	mkKey := func(role string) string {
		code, kb := e.post(t, "/api/v1/admin/keys",
			map[string]any{"name": role, "projects": []string{"proj"}, "role": role}, adminHdr)
		if code != 201 {
			t.Fatalf("create %s key: %d %v", role, code, kb)
		}
		return mstr(t, kb, "token")
	}
	viewerTok, triagerTok := mkKey("viewer"), mkKey("triager")
	viewerHdr := map[string]string{"Authorization": "Bearer " + viewerTok}
	triagerHdr := map[string]string{"Authorization": "Bearer " + triagerTok}

	// Seed one failure via the admin token (results:write).
	if code, ub := e.uploadResult(t, failedResult("a1000000-0000-0000-0000-000000000001",
		"hist-auth", "Auth.scoped triage", msgTimeout, "TimeoutError: t"), adminHdr); code != 200 {
		t.Fatalf("seed upload: %d %v", code, ub)
	}
	eventually(t, "suggestion visible", func() bool {
		code, _ := e.get(t, "/api/v1/projects/proj/triage/queue", adminHdr)
		return code == 200 && len(e.queueSuggestionsAdmin(t)) == 1
	})
	suggID := mstr(t, e.queueSuggestionsAdmin(t)[0], "id")

	// Viewer: reads the queue (read:* covers triage:read), cannot write.
	if code, _ := e.get(t, "/api/v1/projects/proj/triage/queue", viewerHdr); code != 200 {
		t.Fatalf("viewer queue read: %d", code)
	}
	if code, _ := e.get(t, "/api/v1/projects/proj/defects", viewerHdr); code != 200 {
		t.Fatalf("viewer defects read: %d", code)
	}
	if code, eb := e.post(t, "/api/v1/projects/proj/triage/queue/"+suggID+"/confirm", map[string]any{}, viewerHdr); code != 403 {
		t.Fatalf("viewer confirm: want 403, got %d %v", code, eb)
	}
	if code, _ := e.post(t, "/api/v1/projects/proj/defects", map[string]any{"title": "x"}, viewerHdr); code != 403 {
		t.Fatalf("viewer defect create: want 403, got %d", code)
	}
	if code, _ := e.post(t, "/api/v1/projects/proj/mutes", map[string]any{"caseId": "c", "reason": "r"}, viewerHdr); code != 403 {
		t.Fatalf("viewer mute: want 403, got %d", code)
	}

	// Triager: writes land (defects:write / triage:write / mutes:write).
	code, cb := e.post(t, "/api/v1/projects/proj/triage/queue/"+suggID+"/confirm",
		map[string]any{"note": "triager confirms"}, triagerHdr)
	if code != 200 {
		t.Fatalf("triager confirm: %d %v", code, cb)
	}
	defectID := mstr(t, cb["data"].(map[string]any), "defectId")
	if code, tb := e.post(t, "/api/v1/projects/proj/defects/"+defectID+"/transition",
		map[string]any{"to": "fixed"}, triagerHdr); code != 200 {
		t.Fatalf("triager transition: %d %v", code, tb)
	}

	// Cross-project isolation: a key scoped to another project cannot
	// even see the queue (middleware isolation, spec 08).
	otherTok := func() string {
		code, kb := e.post(t, "/api/v1/admin/keys",
			map[string]any{"name": "other", "projects": []string{"otherproj"}, "role": "triager"}, adminHdr)
		if code != 201 {
			t.Fatalf("other key: %d %v", code, kb)
		}
		return mstr(t, kb, "token")
	}()
	// Cross-project denial is the 404-no-leak rule (spec 08): the other
	// project's key cannot learn that this route+project exists at all.
	if code, _ := e.get(t, "/api/v1/projects/proj/triage/queue",
		map[string]string{"Authorization": "Bearer " + otherTok}); code != 404 {
		t.Fatalf("cross-project queue read: want 404 (no-leak), got %d", code)
	}
}

func (e *triageEnv) queueSuggestionsAdmin(t *testing.T) []map[string]any {
	t.Helper()
	code, body := e.get(t, "/api/v1/projects/proj/triage/queue", map[string]string{"Authorization": "Bearer " + adminToken})
	if code != 200 {
		t.Fatalf("admin queue: %d", code)
	}
	raw, _ := json.Marshal(body["data"])
	var items []map[string]any
	_ = json.Unmarshal(raw, &items)
	return items
}

// --- consumer catch-up after restart ---

func TestTriageConsumerCatchUpAfterRestart(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	ctx := context.Background()
	d, err := server.OpenEnvDB(t, ctx, filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	st, err := storage.NewFS(filepath.Join(dir, "objects"))
	if err != nil {
		t.Fatal(err)
	}
	// The database closes LAST: registered before the boots, so it runs
	// after both servers' Close (a defer would run before every cleanup).
	t.Cleanup(func() { _ = d.Close() })
	boot := func() (*httptest.Server, context.CancelFunc) {
		settings := triage.DefaultSettings()
		settings.PollInterval = 40 * time.Millisecond
		settings.SweepInterval = 100 * time.Millisecond
		svc := ingest.NewService(d, st, ingest.Options{AutoCreateProjects: true})
		triCtx, cancel := context.WithCancel(context.Background())
		cfg := &config.Config{AutoCreateProjects: true, Limits: config.Limits{
			MaxBodyBytes: 100 << 20, MaxFileBytes: 50 << 20, MaxMultipartParts: 20000, ZipBombFactor: 10,
		}}
		srv := server.NewWithOptions(cfg, d, st, svc, nil,
			server.Options{Triage: &settings, TriageCtx: triCtx, IPRatePerMin: -1})
		ts := serveEnv(t, srv)
		return ts, cancel
	}

	ts1, cancel1 := boot()
	up := func(ts *httptest.Server, uuid, hist, name, msg string) int {
		raw, _ := json.Marshal(failedResult(uuid, hist, name, msg, msg+"\n    at X (x.ts:1)"))
		req, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/v1/projects/proj/uploads", bytes.NewReader(raw))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Testrun-Ref", uuid)
		resp, err := ts.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		return resp.StatusCode
	}
	queueLen := func(ts *httptest.Server) int {
		req, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/v1/projects/proj/triage/queue?state=open", nil)
		resp, err := ts.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var body map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&body)
		if body["data"] == nil {
			return 0
		}
		return len(body["data"].([]any))
	}

	// Phase 1: failure 1 processed live.
	if code := up(ts1, "c1000000-0000-0000-0000-000000000001", "hist-a", "A.one", "boom one"); code != 200 {
		t.Fatalf("upload 1: %d", code)
	}
	waitFor := func(ts *httptest.Server, n int, what string) {
		deadline := time.Now().Add(8 * time.Second)
		for time.Now().Before(deadline) {
			if queueLen(ts) == n {
				return
			}
			time.Sleep(30 * time.Millisecond)
		}
		t.Fatalf("timed out waiting for %s", what)
	}
	waitFor(ts1, 1, "first suggestion")

	// Stop the consumer (restart point); HTTP stays up; failure 2 arrives
	// while the matcher is down.
	cancel1()
	time.Sleep(120 * time.Millisecond) // let the loop observe the cancel
	if code := up(ts1, "c2000000-0000-0000-0000-000000000001", "hist-b", "B.two", "boom two"); code != 200 {
		t.Fatalf("upload 2 (consumer down): %d", code)
	}
	if n := queueLen(ts1); n != 1 {
		t.Fatalf("pre-restart queue should still hold 1 (consumer down), got %d", n)
	}

	// Phase 2: fresh server on the same DB → the consumer catches up on
	// the events that arrived while it was down (persisted cursor).
	ts2, cancel2 := boot()
	t.Cleanup(func() { cancel2(); ts2.Close() })
	t.Cleanup(func() { ts1.Close() })
	waitFor(ts2, 2, "catch-up processed the offline failure")
}

// --- prefill on a pruned case renders placeholders, 404 only for no-such-case ---

func TestTriagePrefillPrunedCaseVsMissingCase(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeFileT(t, filepath.Join(dir, "links.yaml"), `
- name: board
  scope: test
  title: "{test.full_name} [{test.status}]"
  url: "https://board.example/new?n={test.full_name}&t={title}"
`)
	e := newTriageEnvRaw(t, nil, nil, dir)

	if code, ub := e.upload(t, failedResult("q1000000-0000-0000-0000-000000000001",
		"hist-pruned", "Prune.case keeps name", msgTimeout, "TimeoutError: timeout")); code != 200 {
		t.Fatalf("upload: %d %v", code, ub)
	}
	eventually(t, "suggestion", func() bool { return len(e.queueSuggestions(t, "open")) == 1 })
	caseID := mstr(t, e.queueSuggestions(t, "open")[0], "caseId")

	// Retention sweep the case's results away (the case row stays).
	if _, err := e.dbh.Write.ExecContext(context.Background(),
		`DELETE FROM test_results WHERE case_id = ?`, caseID); err != nil {
		t.Fatal(err)
	}

	// Case exists, results gone → 200 with the case fields and empty
	// result fields (never a 404, never a crash on NULL scan).
	code, pb := e.get(t, "/api/v1/projects/proj/testcases/"+caseID+"/prefill?template=board", nil)
	if code != 200 {
		t.Fatalf("prefill on pruned case: want 200, got %d %v", code, pb)
	}
	pd := pb["data"].(map[string]any)
	title := mstr(t, pd, "title")
	if !strings.Contains(title, "Prune.case keeps name") || !strings.Contains(title, "[]") {
		t.Fatalf("pruned-case render wrong: title=%q", title)
	}
	if u := mstr(t, pd, "url"); !strings.Contains(u, "Prune.case+keeps+name") &&
		!strings.Contains(u, "Prune.case%20keeps+name") && !strings.Contains(u, "Prune.case%20keeps%20name") {
		t.Fatalf("full name not encoded into url: %q", u)
	}

	// A case that never existed → 404 with the case-not-found code.
	code, eb := e.get(t, "/api/v1/projects/proj/testcases/doesnotexist/prefill?template=board", nil)
	if code != 404 {
		t.Fatalf("missing case: want 404, got %d %v", code, eb)
	}
}

// --- URL-encoding e2e: values with & # ? stay ONE query parameter ---

func TestTriagePrefillValueCannotInjectURLStructure(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeFileT(t, filepath.Join(dir, "links.yaml"), `
- name: inject
  scope: test
  title: "{test.full_name}"
  url: "https://board.example/new?n={test.full_name}&extra=fixed&t={title}"
`)
	e := newTriageEnvRaw(t, nil, nil, dir)

	// A full name carrying URL metacharacters.
	hostile := "ShopTests.pay & refund #2 (issue ?)"
	if code, ub := e.upload(t, failedResult("i1000000-0000-0000-0000-000000000001",
		"hist-inject", hostile, msgDeclined, traceDeclined(1))); code != 200 {
		t.Fatalf("upload: %d %v", code, ub)
	}
	eventually(t, "suggestion", func() bool { return len(e.queueSuggestions(t, "open")) == 1 })
	caseID := mstr(t, e.queueSuggestions(t, "open")[0], "caseId")

	code, pb := e.get(t, "/api/v1/projects/proj/testcases/"+caseID+"/prefill?template=inject", nil)
	if code != 200 {
		t.Fatalf("prefill: %d %v", code, pb)
	}
	urlOut := mstr(t, pb["data"].(map[string]any), "url")
	u, err := url.Parse(urlOut)
	if err != nil {
		t.Fatalf("rendered url unparsable: %q (%v)", urlOut, err)
	}
	q := u.Query()
	// Exactly the template's declared parameters — the value injected none.
	if len(q) != 3 {
		t.Fatalf("injected parameters into url: %q → %v", urlOut, q)
	}
	if got := q.Get("n"); got != hostile {
		t.Fatalf("n must decode to the raw value, got %q", got)
	}
	if got := q.Get("extra"); got != "fixed" {
		t.Fatalf("later parameter eaten by the value: %q", got)
	}
	if u.Fragment != "" {
		t.Fatalf("value minted a fragment: %q", urlOut)
	}
}

// --- verify window is per-defect: failures BEFORE fixed_at never block ---

func TestTriageVerifyWindowIgnoresPreFixFailures(t *testing.T) {
	t.Parallel()
	e := newTriageEnv(t, nil, func(s *triage.Settings) {
		s.VerifyWindow = 300 * time.Millisecond
	})
	// quietWindow pinned (the pre-fix-failure rule is the window rule's).
	if code, b := e.put(t, "/api/v1/admin/triage/resolution-policy", map[string]any{"mode": "quietWindow"}); code != 200 {
		t.Fatalf("policy: %d %v", code, b)
	}

	// T0: a scope-matching failure arrives (branch=nightly).
	raw, _ := json.Marshal(failedResult("w1000000-0000-0000-0000-000000000001",
		"hist-window", "Window.quiet after fix", "connection refused",
		"ConnectionRefusedError: connect ECONNREFUSED"))
	if code, ub := e.uploadMultipart(t, map[string][]byte{
		"w1000000-0000-0000-0000-000000000001-result.json": raw,
		"environment.properties":                           []byte("branch=nightly\n"),
	}, "window-1"); code != 200 {
		t.Fatalf("upload: %d %v", code, ub)
	}

	// T1: scope-only defect, known → fixed. fixed_at lands strictly AFTER
	// the T0 failure (sleep guarantees the millisecond ordering), then the
	// window (300 ms) elapses naturally — the shared candidate scan (per
	// project) must filter per defect: the pre-fix failure must NOT block
	// verification, and a post-fix one would.
	time.Sleep(60 * time.Millisecond)
	code, body := e.post(t, "/api/v1/projects/proj/defects", map[string]any{
		"title": "nightly only flake", "scopes": []string{"rsql:branch==nightly"},
	}, nil)
	if code != 201 {
		t.Fatalf("create defect: %d %v", code, body)
	}
	id := mstr(t, body["data"].(map[string]any), "id")
	for _, to := range []string{"known", "fixed"} {
		if code, tb := e.post(t, "/api/v1/projects/proj/defects/"+id+"/transition",
			map[string]any{"to": to}, nil); code != 200 {
			t.Fatalf("transition %s: %d %v", to, code, tb)
		}
	}
	eventually(t, "verified despite pre-fix failure", func() bool {
		code, dd := e.get(t, "/api/v1/projects/proj/defects/"+id, nil)
		if code != 200 {
			return false
		}
		return dd["data"].(map[string]any)["defect"].(map[string]any)["state"] == "verified"
	})
}
