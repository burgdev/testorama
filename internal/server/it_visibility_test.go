// Standing-filter visibility + saved-filter scoping integration tests
// (openspec add-user-management slices 3+4): the D5 seam enforced through
// the real HTTP surface for login principals - lists, details, trees,
// facets, cases, history, CSV, suggestions, the triage plane, the report
// viewers, SSE topics, the me-plane hint and the envelope's
// visibility_active - plus the saved-filter scope matrix and per-viewer
// favorites over the same wire.
package server_test

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/ids"
)

// --- seeding ---------------------------------------------------------------------

// itVisRun seeds one run + property + case + result straight into the
// core tables (the read plane is what the boundary governs).
func itVisRun(t *testing.T, e *authEnv, id, platform, lifecycle string) string {
	t.Helper()
	ctx := context.Background()
	must := func(q string, args ...any) {
		if _, err := e.dbh.Write.ExecContext(ctx, e.dbh.Rebind(q), args...); err != nil {
			t.Fatalf("seed run %s: %v", id, err)
		}
	}
	//	Current-time stamps, not a fixed epoch: the heartbeat sweeper
	//	auto-finishes LIVE runs whose created_at predates the timeout, and
	//	the RETENTION ladder purges result rows past raw_failed_days +
	//	result_grace_days (210 d by default) — with epoch stamps (created_at=
	//	1000) the quota job's RunOnStart boot pass (~15 s after env boot, its
	//	phase-0 pre-quota sweep) hard-deleted the seeded result rows mid-test
	//	(3 of 4 gone; the live run's row survives the lifecycle guard) —
	//	case visibility collapsed and the bounded snapshot answered defects: []
	//	(add-straggler-fixes fix round; reproduced 4/5 on the lane tree).
	//	Per-call stamps keep the seeded order stable: the live run is
	//	inserted after its finished sibling and stays ahead of it.
	//
	//	EVERY stamped column matters: testruns.{created_at,finished_at} for
	//	the finisher, test_results.created_at + test_cases.first_seen_at for
	//	the retention purge. Callers that boot their own env with the default
	//	role set (pat/case-collab tests) still run the sweeper — these stamps
	//	are what keep their seeds sweep-proof.
	now := time.Now().UnixMilli()
	must(`INSERT INTO testruns (id, project_id, external_ref, lifecycle, verdict, finished_at, created_at, cnt_failed, cnt_total)
		VALUES (?, 'alpha', ?, ?, 'failed', ?, ?, 1, 1)`, id, "ref-"+id, lifecycle, now, now)
	if platform != "" {
		must(`INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES (?, 'label.platform', ?, 'file')`, id, platform)
	}
	must(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
		VALUES (?, 'alpha', ?, 'full-name-hash', ?, ?, ?, ?)`, "case-"+id, "sk-"+id, "fn-"+id, "n-"+id, id, now)
	must(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, name, full_name, created_at)
		VALUES (abs(random()), ?, ?, 'alpha', ?, 'f.json', 1, 'failed', ?, ?, ?)`, "res-"+id, id, "case-"+id, "n-"+id, "fn-"+id, now)
	return id
}

// itVisActor is one login principal with a role/boundary shape.
type itVisActor struct {
	name  string
	token string
}

// itVisEnv builds the full visibility cast: runs across two platforms,
// groups with standing predicates, direct user predicates, a bypassing
// maintainer, and an ordinary read key (no boundary by design).
func itVisEnv(t *testing.T) (e *authEnv, bounded, both, userPred, maint itVisActor) {
	t.Helper()
	return itVisEnvWith(t, nil)
}

// itVisEnvWith is itVisEnv with the caller's config opts applied on top
// of the API-role boot (the SSE marker body states its poll cadence
// through it — fix-test-mechanics-batch-11, item 1); the standing helper
// delegates here, so its other callers change nothing.
func itVisEnvWith(t *testing.T, opts func(*config.Config)) (e *authEnv, bounded, both, userPred, maint itVisActor) {
	t.Helper()
	// API-role boot (add-straggler-fixes fix round): the default role set
	// starts the job registry, whose quota job carries RunOnStart — a
	// boot pass ~15 s in runs the pre-quota RETENTION SWEEP in-process
	// against the test env (RunQuota phase 0 walks the gc ladder purge
	// even with quotas off). That sweep raced this family mid-test and is
	// what emptied the seeded rows behind "bounded snapshot defects: []"
	// (4/5 repro). This family exercises the HTTP read plane only — an
	// api-role process runs no maintenance jobs by construction
	// (config.RunsJobs), so no background writer can race the assertions.
	e = newAuthEnv(t, func(c *config.Config) {
		c.Roles = config.RoleAPI
		if opts != nil {
			opts(c)
		}
	})
	seedProj(t, e.dbh, "alpha")
	itVisRun(t, e, "run-im910", "im910", "finished")
	itVisRun(t, e, "run-im910-live", "im910", "live")
	itVisRun(t, e, "run-elara", "elara", "finished")
	itVisRun(t, e, "run-bare", "", "finished")

	// Groups: im910 members see label.platform == im910; elara members
	// see elara. A member of both sees the UNION.
	gIm910 := apiCreateGroup(t, e, "crew-im910")
	gElara := apiCreateGroup(t, e, "crew-elara")
	apiSetRole(t, e, "/api/v1/admin/groups/"+gIm910+"/roles/alpha", "viewer", "label.platform == im910")
	apiSetRole(t, e, "/api/v1/admin/groups/"+gElara+"/roles/alpha", "viewer", "label.platform == elara")

	mkActor := func(login string, groups []string, userFilter string, maintRole bool) itVisActor {
		uid := apiCreateUser(t, e, login, "password-one", false)
		for _, g := range groups {
			status, _, _ := e.call("POST", "/api/v1/admin/groups/"+g+"/members/"+uid, adminToken, nil, nil)
			if status != http.StatusOK {
				t.Fatalf("membership %s: %d", login, status)
			}
		}
		if userFilter != "" {
			apiSetRole(t, e, "/api/v1/admin/users/"+uid+"/roles/alpha", "viewer", userFilter)
		}
		if maintRole {
			// A DIRECT maintainer role on top of the bounded group: the
			// bypass comes with the settings-write role.
			apiSetRole(t, e, "/api/v1/admin/users/"+uid+"/roles/alpha", "maintainer", "")
		}
		return itVisActor{name: login, token: loginAs(t, e, login, "password-one")}
	}

	bounded = mkActor("dev.im910", []string{gIm910}, "", false)
	both = mkActor("dev.both", []string{gIm910, gElara}, "", false)
	userPred = mkActor("dev.userpred", []string{gIm910}, "lifecycle == finished", false)
	maint = mkActor("dev.maint", []string{gIm910}, "", true)
	return e, bounded, both, userPred, maint
}

// listRuns fetches the testruns list and returns ids + the page map.
func listRuns(t *testing.T, e *authEnv, token, filter string) ([]string, map[string]any) {
	t.Helper()
	path := "/api/v1/projects/alpha/testruns?limit=50"
	if filter != "" {
		path += "&filter=" + url.QueryEscape(filter)
	}
	status, _, body := e.call("GET", path, token, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("list runs: %d %v", status, body)
	}
	var ids []string
	if rows, ok := body["data"].([]any); ok {
		for _, r := range rows {
			if m, ok := r.(map[string]any); ok {
				ids = append(ids, m["id"].(string))
			}
		}
	}
	page, _ := body["page"].(map[string]any)
	return ids, page
}

// --- slice 3: enforcement ----------------------------------------------------------

func TestVisibilitySurfacesIT(t *testing.T) {
	t.Parallel()
	e, bounded, both, userPred, maint := itVisEnv(t)

	// The bounded viewer sees only im910 runs; the envelope says a
	// boundary is active and the total is honest (post-AND).
	ids, page := listRuns(t, e, bounded.token, "")
	if len(ids) != 2 || ids[0] != "run-im910-live" || ids[1] != "run-im910" {
		t.Fatalf("bounded list: %v", ids)
	}
	if page["visibility_active"] != true {
		t.Fatalf("envelope hint missing: %v", page)
	}
	if page["total"].(float64) != 2 {
		t.Fatalf("honest total: %v", page)
	}

	// Member of both groups: the UNION.
	ids, _ = listRuns(t, e, both.token, "")
	if len(ids) != 3 {
		t.Fatalf("union list: %v", ids)
	}

	// User predicate ANDs on top of the group boundary: finished only.
	ids, _ = listRuns(t, e, userPred.token, "")
	if len(ids) != 1 || ids[0] != "run-im910" {
		t.Fatalf("user-pred list: %v", ids)
	}

	// Maintainer bypasses (must see everything they configure) - and the
	// envelope stays silent (no boundary).
	ids, page = listRuns(t, e, maint.token, "")
	if len(ids) != 4 {
		t.Fatalf("maintainer bypass: %v", ids)
	}
	if _, has := page["visibility_active"]; has {
		t.Fatalf("bypass envelope must stay silent: %v", page)
	}

	// Crafted RSQL cannot escape the boundary.
	ids, _ = listRuns(t, e, bounded.token, "label.platform != im910")
	if len(ids) != 0 {
		t.Fatalf("negation escape: %v", ids)
	}
	ids, _ = listRuns(t, e, bounded.token, "label.platform == elara, label.platform == bare")
	if len(ids) != 0 {
		t.Fatalf("or-escape: %v", ids)
	}
	// Narrowing still works on top of the boundary.
	ids, _ = listRuns(t, e, bounded.token, "lifecycle == live")
	if len(ids) != 1 || ids[0] != "run-im910-live" {
		t.Fatalf("narrow: %v", ids)
	}

	// Detail: invisible run answers the same 404 as a missing one.
	status, _, _ := e.call("GET", "/api/v1/projects/alpha/testruns/run-elara", bounded.token, nil, nil)
	if status != http.StatusNotFound {
		t.Fatalf("invisible detail: %d", status)
	}
	status, _, _ = e.call("GET", "/api/v1/projects/alpha/testruns/run-im910", bounded.token, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("visible detail: %d", status)
	}

	// Results + tree: invisible run = 404.
	for _, path := range []string{
		"/api/v1/projects/alpha/testruns/run-elara/results",
		"/api/v1/projects/alpha/testruns/run-elara/results/tree?group_by=suite",
	} {
		if status, _, _ = e.call("GET", path, bounded.token, nil, nil); status != http.StatusNotFound {
			t.Fatalf("%s: %d", path, status)
		}
	}
	if status, _, _ = e.call("GET", "/api/v1/projects/alpha/testruns/run-im910/results?limit=50", bounded.token, nil, nil); status != http.StatusOK {
		t.Fatalf("visible results: %d", status)
	}
	if status, _, body := e.call("GET", "/api/v1/projects/alpha/testruns/run-im910/results/tree?group_by=suite", bounded.token, nil, nil); status != http.StatusOK {
		t.Fatalf("visible tree: %d %v", status, body)
	}

	// Cases: only cases appearing in visible runs (2 of 4).
	status, _, body := e.call("GET", "/api/v1/projects/alpha/testcases?limit=50", bounded.token, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("cases: %d", status)
	}
	if rows, ok := body["data"].([]any); !ok || len(rows) != 2 {
		t.Fatalf("cases visible set: %v", body["data"])
	}

	// Facets + properties bounded.
	status, _, body = e.call("GET", "/api/v1/projects/alpha/facets?facet=label.platform", bounded.token, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("facets: %d", status)
	}
	if data, _ := body["data"].(map[string]any); data["total"].(float64) != 2 {
		t.Fatalf("facet total: %v", data)
	}
	status, _, body = e.call("GET", "/api/v1/projects/alpha/properties", bounded.token, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("properties: %d", status)
	}
	if rows, ok := body["data"].([]any); !ok || len(rows) != 1 {
		t.Fatalf("properties bounded: %v", body["data"])
	}

	// CSV export bounded (header + 2 rows).
	req, _ := http.NewRequest("GET", e.ts.URL+"/api/v1/projects/alpha/testruns?format=csv", nil)
	req.Header.Set("Authorization", "Bearer "+bounded.token)
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	lines := 0
	sc := bufio.NewScanner(resp.Body)
	for sc.Scan() {
		lines++
	}
	if lines != 3 {
		t.Fatalf("csv rows: %d", lines)
	}

	// Suggestions: values bounded; the boundary surfaces read-only.
	status, _, body = e.call("GET", "/api/v1/query/suggest?project=alpha&q=label.platform==", bounded.token, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("suggest values: %d", status)
	}
	if data, _ := body["data"].(map[string]any); strings.Contains(fmt.Sprint(data), "elara") {
		t.Fatalf("suggest leaked elara: %v", data)
	}
	status, _, body = e.call("GET", "/api/v1/query/suggest?project=alpha&q=", bounded.token, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("suggest keys: %d", status)
	}
	if !strings.Contains(fmt.Sprint(body), "standing-filter") ||
		!strings.Contains(fmt.Sprint(body), "label.platform == im910") {
		t.Fatalf("standing predicates not surfaced: %v", body)
	}

	// The me plane names the boundary (slices 1-2 shape, surfaced).
	status, _, body = e.call("GET", "/api/v1/me", bounded.token, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("me: %d", status)
	}
	if !strings.Contains(fmt.Sprint(body), "standing_filters") ||
		!strings.Contains(fmt.Sprint(body), "bypasses_standing_filters") {
		t.Fatalf("me boundary shape: %v", body)
	}

	// An ordinary API key (machine principal) carries NO boundary by
	// design - keys have no group/user identity to bound.
	status, _, kbody := e.call("POST", "/api/v1/admin/keys", adminToken,
		jsonBody(t, map[string]any{"name": "ci-key", "scopes": []string{"read:*"}, "projects": []string{"alpha"}}), nil)
	if status != http.StatusCreated {
		t.Fatalf("create key: %d %v", status, kbody)
	}
	keyTok, _ := kbody["token"].(string)
	if keyTok == "" {
		t.Fatal("no key token")
	}
	ids, page = listRuns(t, e, keyTok, "")
	if len(ids) != 4 {
		t.Fatalf("key principal: %v", ids)
	}
	if _, has := page["visibility_active"]; has {
		t.Fatalf("key envelope must stay silent: %v", page)
	}
}

func TestVisibilityTriagePlaneIT(t *testing.T) {
	t.Parallel()
	e, bounded, _, _, _ := itVisEnv(t)
	ctx := context.Background()
	must := func(q string, args ...any) {
		if _, err := e.dbh.Write.ExecContext(ctx, e.dbh.Rebind(q), args...); err != nil {
			t.Fatal(err)
		}
	}
	// One defect tied to a visible run, one to an invisible run, one
	// untied; one queue entry per run.
	for i, run := range []string{"run-im910", "run-elara"} {
		must(`INSERT INTO defects (id, project_id, title, state, category, created_by, created_at, updated_at, occurrences)
			VALUES (?, 'alpha', ?, 'new', 'product', 'tester', 1, 1, 1)`, "d-"+run, run)
		must(`INSERT INTO defect_occurrences (defect_id, result_id, project_id, case_id, testrun_id, created_at)
			VALUES (?, ?, 'alpha', ?, ?, 1)`, "d-"+run, "res-"+run, "case-"+run, run)
		must(`INSERT INTO triage_suggestions (id, project_id, kind, fingerprint, case_id, result_id, category, state, occurrences, first_seen_at, last_seen_at, updated_at)
			VALUES (?, 'alpha', 'fingerprint', ?, ?, ?, 'product', 'open', 1, 1, 1, 1)`, "s-"+run, "fp-"+run, "case-"+run, "res-"+run)
		_ = i
	}
	must(`INSERT INTO defects (id, project_id, title, state, category, created_by, created_at, updated_at, occurrences)
		VALUES ('d-untied', 'alpha', 'untied', 'new', 'product', 'tester', 1, 1, 1)`)

	// Defects list: only the visible-run defect survives the boundary.
	status, _, body := e.call("GET", "/api/v1/projects/alpha/defects?state=all", bounded.token, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("defects: %d %v", status, body)
	}
	if rows, ok := body["data"].([]any); !ok || len(rows) != 1 {
		t.Fatalf("defects visible set: %v", body["data"])
	} else if m, _ := rows[0].(map[string]any); m["id"] != "d-run-im910" {
		t.Fatalf("defects row: %v", rows[0])
	}
	// Invisible defect detail = 404.
	if status, _, _ = e.call("GET", "/api/v1/projects/alpha/defects/d-run-elara", bounded.token, nil, nil); status != http.StatusNotFound {
		t.Fatalf("invisible defect: %d", status)
	}
	// The untied defect is invisible under a boundary (no visible tie).
	if status, _, _ = e.call("GET", "/api/v1/projects/alpha/defects/d-untied", bounded.token, nil, nil); status != http.StatusNotFound {
		t.Fatalf("untied defect: %d", status)
	}
	// Queue: only the visible-run entry.
	status, _, body = e.call("GET", "/api/v1/projects/alpha/triage/queue", bounded.token, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("queue: %d", status)
	}
	if rows, ok := body["data"].([]any); !ok || len(rows) != 1 {
		t.Fatalf("queue visible set: %v", body["data"])
	}
}

// rawVisCall fires one request with a bearer token and returns the raw
// body (the byte-identity probes need bytes, not parsed maps).
func rawVisCall(t *testing.T, e *authEnv, method, path, token, body string) (int, string) {
	t.Helper()
	req, err := http.NewRequest(method, e.ts.URL+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(raw)
}

// TestVisibilityDefectS0SurfacesIT (add-defect-view-refactoring fix-round
// finding 6): the S0 defect-view surfaces behind the standing boundary.
// A defect tied only to an out-of-boundary run is the BYTE-IDENTICAL 404
// of an unknown id on occurrences, timeline, activity, compare AND the
// merge write (the boundary fires before any handler arithmetic); the
// batched timeline silently skips hidden ids (no existence oracle).
func TestVisibilityDefectS0SurfacesIT(t *testing.T) {
	t.Parallel()
	e, bounded, _, _, _ := itVisEnv(t)
	ctx := context.Background()
	must := func(q string, args ...any) {
		t.Helper()
		if _, err := e.dbh.Write.ExecContext(ctx, e.dbh.Rebind(q), args...); err != nil {
			t.Fatal(err)
		}
	}
	// d-vis: tied to the visible im910 run. d-hid: tied ONLY to the
	// invisible elara run. Both carry an occurrence row so the paged
	// surfaces would have rows to leak if the boundary broke.
	for _, s := range []struct{ d, run string }{
		{"d-s0-vis", "run-im910"}, {"d-s0-hid", "run-elara"},
	} {
		must(`INSERT INTO defects (id, project_id, title, state, category, created_by, created_at, updated_at, occurrences)
			VALUES (?, 'alpha', ?, 'new', 'product', 'tester', 1, 1, 1)`, s.d, s.d)
		must(`INSERT INTO defect_occurrences (defect_id, result_id, project_id, case_id, testrun_id, created_at)
			VALUES (?, ?, 'alpha', ?, ?, 1)`, s.d, "res-"+s.run, "case-"+s.run, s.run)
	}

	// Reads: every S0 surface 404s byte-identically for the hidden id.
	for _, suffix := range []string{"occurrences", "timeline", "activity", "compare"} {
		if st, _ := rawVisCall(t, e, http.MethodGet,
			"/api/v1/projects/alpha/defects/d-s0-vis/"+suffix, bounded.token, ""); st != http.StatusOK {
			t.Fatalf("visible control %s: %d (over-strong boundary?)", suffix, st)
		}
		fSt, fRaw := rawVisCall(t, e, http.MethodGet,
			"/api/v1/projects/alpha/defects/d-s0-hid/"+suffix, bounded.token, "")
		mSt, mRaw := rawVisCall(t, e, http.MethodGet,
			"/api/v1/projects/alpha/defects/d-s0-ghost/"+suffix, bounded.token, "")
		if fSt != 404 || mSt != 404 {
			t.Fatalf("%s: hidden=%d ghost=%d (want 404/404)", suffix, fSt, mSt)
		}
		fNorm := strings.ReplaceAll(fRaw, "d-s0-hid", "d-s0-ghost")
		if fNorm != mRaw {
			t.Fatalf("%s: hidden 404 not byte-identical to ghost: %s vs %s", suffix, fNorm, mRaw)
		}
	}

	// Batched timeline: hidden ids are silently ABSENT (a sparkline
	// degrades; a batch read is no existence oracle).
	status, _, body := e.call("GET", "/api/v1/projects/alpha/defects/timeline?ids=d-s0-hid,d-s0-vis,d-s0-ghost",
		bounded.token, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("batch timeline: %d %v", status, body)
	}
	batch, _ := body["data"].(map[string]any)
	if len(batch) != 1 {
		t.Fatalf("batch must answer ONLY the visible id: %v", batch)
	}
	if _, ok := batch["d-s0-vis"]; !ok {
		t.Fatalf("batch missing the visible id: %v", batch)
	}

	// Merge: the boundary hides the SOURCE too. `bounded` is a viewer,
	// so a 403 would say nothing about the boundary — fire the write as
	// a DEVELOPER inside the same standing group (defects:write reaches
	// the handler; the boundary still hides the elara-tied defect).
	g := apiCreateGroup(t, e, "crew-s0merge")
	apiSetRole(t, e, "/api/v1/admin/groups/"+g+"/roles/alpha", "viewer", "label.platform == im910")
	uid := apiCreateUser(t, e, "dev.s0merge", "password-one", false)
	apiSetRole(t, e, "/api/v1/admin/users/"+uid+"/roles/alpha", "developer", "")
	if st, _, mb := e.call("POST", "/api/v1/admin/groups/"+g+"/members/"+uid, adminToken, nil, nil); st != http.StatusOK {
		t.Fatalf("group membership: %d %v", st, mb)
	}
	devTok := loginAs(t, e, "dev.s0merge", "password-one")
	mergeBody := `{"into":"d-s0-vis"}`
	fSt, fRaw := rawVisCall(t, e, http.MethodPost,
		"/api/v1/projects/alpha/defects/d-s0-hid/merge", devTok, mergeBody)
	mSt, mRaw := rawVisCall(t, e, http.MethodPost,
		"/api/v1/projects/alpha/defects/d-s0-ghost/merge", devTok, mergeBody)
	if fSt != 404 || mSt != 404 {
		t.Fatalf("merge: hidden=%d ghost=%d (want 404/404 — the boundary before the handler)", fSt, mSt)
	}
	if fNorm := strings.ReplaceAll(fRaw, "d-s0-hid", "d-s0-ghost"); fNorm != mRaw {
		t.Fatalf("merge: hidden 404 not byte-identical to ghost: %s vs %s", fNorm, mRaw)
	}
	// And the visible defect really was not mutated through the write.
	var occ int
	if err := e.dbh.Read.QueryRowContext(ctx, e.dbh.Rebind(
		`SELECT occurrences FROM defects WHERE id = 'd-s0-vis'`)).Scan(&occ); err != nil {
		t.Fatal(err)
	}
	if occ != 1 {
		t.Fatalf("visible target mutated through the boundary-hidden merge: %d", occ)
	}
}

// sseReader is a minimal SSE client bound to a token.
type sseReader struct {
	resp   *http.Response
	lines  chan string
	closed chan struct{}
	once   sync.Once
}

func openVisSSE(t *testing.T, e *authEnv, token, topics string) *sseReader {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	req, _ := http.NewRequestWithContext(ctx, "GET",
		e.ts.URL+"/api/v1/events?topics="+topics, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "text/event-stream")
	resp, err := e.client.Do(req)
	if err != nil {
		cancel()
		t.Fatalf("sse connect: %v", err)
	}
	r := &sseReader{resp: resp, lines: make(chan string, 256), closed: make(chan struct{})}
	go func(body io.Reader) {
		defer cancel()
		defer close(r.closed)
		sc := bufio.NewScanner(body)
		for sc.Scan() {
			select {
			case r.lines <- sc.Text():
			case <-ctx.Done():
				return
			}
		}
	}(resp.Body)
	// The stream is read by the goroutine until close(); the test's cleanup
	// closes the body too (idempotent) so a test that fails before it cannot
	// hold the stream open. The read reached no end the test asserts, so the
	// close's error is discarded.
	t.Cleanup(func() { _ = resp.Body.Close() })
	// wait for the connected comment
	deadline := time.After(5 * time.Second)
	for {
		select {
		case line := <-r.lines:
			if strings.HasPrefix(line, ":") {
				return r
			}
		case <-deadline:
			r.close()
			t.Fatal("sse connect timeout")
		}
	}
}

func (r *sseReader) close() {
	r.once.Do(func() { _ = r.resp.Body.Close() }) // the stream was read to its lines or abandoned on the deadline: the close's error has no meaning
}

// sseVisibilityCast is the visibility boundary's cast of the SSE marker
// body (sseMarkerBody, it_virtual_test.go — fix-test-mechanics-batch-11,
// item 1's second file): dev.im910's stream on project.alpha, the
// invisible run's row seeded FIRST, the visible run's LAST as the
// awaited marker. The cadence is the caller's, stated by the env through
// itVisEnvWith.
var sseVisibilityCast = sseCast{
	name: "the visibility boundary",
	what: "the marker frame run-im910 reaches project.alpha",
	env: func(t *testing.T, poll time.Duration) (*authEnv, string, string) {
		e, bounded, _, _, _ := itVisEnvWith(t, func(c *config.Config) { c.SSEPollInterval = poll })
		return e, bounded.token, "project.alpha"
	},
	marker:    "run-im910",
	forbidden: []string{"run-elara"},
	rows:      []sseSeedRow{{run: "run-elara", project: "alpha"}, {run: "run-im910", project: "alpha"}},
}

// TestVisibilitySSEIT: the standing filter is enforced at the SSE frame
// boundary — the visible run's frame reaches dev.im910's stream and the
// invisible run's never does. The awaited frame is the LAST-seeded row
// (the marker), so its arrival is the fact that the invisible row was
// already broadcast and judged by the gate; every line the wait consumes
// is checked for the invisible run (fix-test-mechanics-batch-11, item 1:
// the fixed sleep and the post-marker drain are gone, and with them the
// reader helper that swallowed a forbidden frame arriving before the
// awaited one).
func TestVisibilitySSEIT(t *testing.T) {
	t.Parallel()
	sseMarkerBody(t, sseVisibilityCast, sseProductPoll, ssePollsBound, 0)
}

func TestVisibilityReportViewerIT(t *testing.T) {
	t.Parallel()
	e, bounded, _, _, maint := itVisEnv(t)

	// The viewer tree (session principal): invisible run = the same 404
	// a build miss produces; visible run serves the shell.
	status, _, _ := e.call("GET", "/testruns/run-elara/report/testorama/", bounded.token, nil, nil)
	if status != http.StatusNotFound {
		t.Fatalf("invisible viewer tree: %d", status)
	}
	status, _, _ = e.call("GET", "/testruns/run-im910/report/testorama/", bounded.token, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("visible viewer tree: %d", status)
	}
	// The maintainer (bypass) sees both.
	status, _, _ = e.call("GET", "/testruns/run-elara/report/testorama/", maint.token, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("maintainer viewer tree: %d", status)
	}

	// The report-status API: invisible = 404 with the run-not-found
	// shape, visible = not that shape.
	status, _, body := e.call("GET", "/api/v1/projects/alpha/testruns/run-elara/report", bounded.token, nil, nil)
	if status != http.StatusNotFound {
		t.Fatalf("report status invisible: %d %v", status, body)
	}
	status, _, body = e.call("GET", "/api/v1/projects/alpha/testruns/run-im910/report", bounded.token, nil, nil)
	if status == http.StatusNotFound && strings.Contains(fmt.Sprint(body), "no such test run") {
		t.Fatalf("report status visible run must not 404-as-missing: %v", body)
	}

	// Result attachments listing: invisible run = 404.
	if status, _, _ = e.call("GET", "/api/v1/projects/alpha/testruns/run-elara/results/res-run-elara/attachments", bounded.token, nil, nil); status != http.StatusNotFound {
		t.Fatalf("attachments invisible: %d", status)
	}
}

// --- slice 4: saved-filter scoping --------------------------------------------------

func TestSavedFilterScopesIT(t *testing.T) {
	t.Parallel()
	e, bounded, both, _, maint := itVisEnv(t)

	// The editor-shaped viewer (bounded viewer has no filters:write - use
	// the me-token of an editor). Grant bounded the editor role via a
	// second project group? Simpler: bounded IS a viewer; the IT pins the
	// HTTP shape for the roles we have: viewer (403 at the middleware for
	// writes), maintainer (shared saves OK).
	filtersPath := "/api/v1/projects/alpha/filters"

	// Viewer cannot write filters at all (filters:write missing - 403 at
	// the middleware, named scope).
	status, _, body := e.call("POST", filtersPath, bounded.token,
		jsonBody(t, map[string]any{"name": "nope", "filter": "lifecycle == finished"}), nil)
	if status != http.StatusForbidden {
		t.Fatalf("viewer filter write: %d %v", status, body)
	}

	// Maintainer saves shared scopes.
	status, _, body = e.call("POST", filtersPath, maint.token,
		jsonBody(t, map[string]any{"name": "everyone", "filter": "lifecycle == finished", "scope": "project"}), nil)
	if status != http.StatusCreated {
		t.Fatalf("maintainer project save: %d %v", status, body)
	}
	sharedID, _ := body["data"].(map[string]any)["id"].(string)

	// Editor: mint the editor role for the bounded user's second identity.
	// (Direct assignment of editor to a fresh user keeps the cast clean.)
	uid := apiCreateUser(t, e, "dev.editor", "password-one", false)
	apiSetRole(t, e, "/api/v1/admin/users/"+uid+"/roles/alpha", "developer", "")
	editorTok := loginAs(t, e, "dev.editor", "password-one")

	// Editor saves PERSONAL (default and explicit).
	status, _, body = e.call("POST", filtersPath, editorTok,
		jsonBody(t, map[string]any{"name": "mine", "filter": "lifecycle == finished"}), nil)
	if status != http.StatusCreated {
		t.Fatalf("editor personal save: %d %v", status, body)
	}
	mineID, _ := body["data"].(map[string]any)["id"].(string)
	if sc, _ := body["data"].(map[string]any)["scope"].(string); sc != "personal" {
		t.Fatalf("default scope: %v", body["data"])
	}

	// Editor group/project saves are REFUSED 403 (never downgraded).
	status, _, body = e.call("POST", filtersPath, editorTok,
		jsonBody(t, map[string]any{"name": "shared", "filter": "lifecycle == finished", "scope": "project"}), nil)
	if status != http.StatusForbidden || !strings.Contains(fmt.Sprint(body), "maintainer") {
		t.Fatalf("editor project save: %d %v", status, body)
	}
	status, _, _ = e.call("POST", filtersPath, editorTok,
		jsonBody(t, map[string]any{"name": "shared", "filter": "lifecycle == finished", "scope": "group", "groupId": "whatever"}), nil)
	if status != http.StatusForbidden {
		t.Fatalf("editor group save: %d", status)
	}

	// Group filter by a maintainer, owned by the im910 crew group.
	gIm910 := ""
	if rows, _, _ := e.call("GET", "/api/v1/admin/groups", adminToken, nil, nil); rows == 200 {
		// resolve the group id from the admin list
		_, _, gb := e.call("GET", "/api/v1/admin/groups", adminToken, nil, nil)
		if list, ok := gb["data"].([]any); ok {
			for _, g := range list {
				if m, ok := g.(map[string]any); ok && m["name"] == "crew-im910" {
					gIm910, _ = m["id"].(string)
				}
			}
		}
	}
	if gIm910 == "" {
		t.Fatal("crew-im910 group not found")
	}
	status, _, body = e.call("POST", filtersPath, maint.token,
		jsonBody(t, map[string]any{"name": "crew", "filter": "lifecycle == finished", "scope": "group", "groupId": gIm910}), nil)
	if status != http.StatusCreated {
		t.Fatalf("maintainer group save: %d %v", status, body)
	}

	// Read visibility per viewer over the wire:
	// - the editor (no membership) sees project + own personal, NOT crew
	// - the bounded viewer (im910 crew member, no writes) sees project + crew
	// - the both viewer sees the same shared plane
	seen := func(token string) map[string]bool {
		out := map[string]bool{}
		_, _, b := e.call("GET", filtersPath, token, nil, nil)
		if list, ok := b["data"].([]any); ok {
			for _, f := range list {
				if m, ok := f.(map[string]any); ok {
					out[m["name"].(string)] = true
				}
			}
		}
		return out
	}
	if got := seen(editorTok); got["mine"] != true || got["everyone"] != true || got["crew"] != false {
		t.Fatalf("editor sees: %v", got)
	}
	if got := seen(bounded.token); got["crew"] != true || got["everyone"] != true || got["mine"] != false {
		t.Fatalf("crew member sees: %v", got)
	}
	if got := seen(both.token); got["crew"] != true || got["mine"] != false {
		t.Fatalf("both member sees: %v", got)
	}
	// Invisible personal filter = 404.
	if status, _, _ = e.call("GET", filtersPath+"/"+mineID, bounded.token, nil, nil); status != http.StatusNotFound {
		t.Fatalf("foreign personal filter: %d", status)
	}

	// Favorites are per-viewer: the crew member favorites the shared
	// filter; the editor's view of it stays unfavored.
	status, _, _ = e.call("PUT", filtersPath+"/"+sharedID, bounded.token,
		jsonBody(t, map[string]any{"favorite": true}), nil)
	if status != http.StatusForbidden {
		// bounded is a viewer: no filters:write - favoriting rides the
		// write route, so viewers cannot favorite (editor+ only).
		t.Fatalf("viewer favorite: %d", status)
	}
	status, _, _ = e.call("PUT", filtersPath+"/"+sharedID, editorTok,
		jsonBody(t, map[string]any{"favorite": true}), nil)
	if status != http.StatusOK {
		t.Fatalf("editor favorite: %d", status)
	}
	_, _, b := e.call("GET", filtersPath, editorTok, nil, nil)
	if list, ok := b["data"].([]any); ok {
		for _, f := range list {
			if m, _ := f.(map[string]any); m["name"] == "everyone" && m["favorite"] != true {
				t.Fatalf("editor favorite not stored: %v", m)
			}
		}
	}
	// The maintainer's view: still unfavored (a personal act).
	_, _, b = e.call("GET", filtersPath, maint.token, nil, nil)
	if list, ok := b["data"].([]any); ok {
		for _, f := range list {
			if m, _ := f.(map[string]any); m["name"] == "everyone" && m["favorite"] == true {
				t.Fatalf("favorite leaked across viewers: %v", m)
			}
		}
	}

	// Suggestions surface the viewer's OWN favorites inline (spec 04).
	status, _, sb := e.call("GET", "/api/v1/query/suggest?project=alpha&q=", editorTok, nil, nil)
	if status != http.StatusOK || !strings.Contains(fmt.Sprint(sb), "saved-filter") {
		t.Fatalf("saved-filter suggestions: %d %v", status, sb)
	}
}

// --- review-fix surfaces: snapshot, metrics, requirements, notify ------------------

// TestVisibilitySnapshotIT (review fix, CRITICAL): the snapshot export is
// per-principal - a boundary viewer's fresh export is a VIEW whose
// case/run-derived sections match the gated list endpoints; the STORED
// lanes and ?store=1 refuse under a boundary (a bounded export must
// never become a persisted, silently-partial state version); a bypassing
// maintainer gets the whole state.
func TestVisibilitySnapshotIT(t *testing.T) {
	t.Parallel()
	e, bounded, _, _, maint := itVisEnv(t)
	ctx := context.Background()
	must := func(q string, args ...any) {
		if _, err := e.dbh.Write.ExecContext(ctx, e.dbh.Rebind(q), args...); err != nil {
			t.Fatal(err)
		}
	}
	// Case-keyed state: mutes on a visible and an invisible case;
	// defects tied to each via links; scopes + tracker issues riding them.
	for _, run := range []string{"run-im910", "run-elara"} {
		must(`INSERT INTO defects (id, project_id, title, state, category, created_by, created_at, updated_at)
			VALUES (?, 'alpha', ?, 'new', 'product', 'tester', 1, 1)`, "ds-"+run, run)
		must(`INSERT INTO defect_links (defect_id, case_id, created_at) VALUES (?, ?, 1)`, "ds-"+run, "case-"+run)
		must(`INSERT INTO mutes (id, project_id, case_id, reason, created_by, created_at)
			VALUES (?, 'alpha', ?, ?, 'tester', 1)`, "mute-"+run, "case-"+run, "mute on "+run)
	}
	must(`INSERT INTO defect_scopes (id, defect_id, scope_type, scope_value) VALUES ('sc-im910', 'ds-run-im910', 'label', 'x')`)
	must(`INSERT INTO defect_scopes (id, defect_id, scope_type, scope_value) VALUES ('sc-elara', 'ds-run-elara', 'label', 'y')`)

	fetch := func(token string) map[string]any {
		t.Helper()
		req, _ := http.NewRequest("GET", e.ts.URL+"/api/v1/projects/alpha/snapshot", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := e.client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("snapshot export: %d", resp.StatusCode)
		}
		var doc map[string]any
		if err := json.NewDecoder(resp.Body).Decode(&doc); err != nil {
			t.Fatal(err)
		}
		return doc
	}
	defectList := func(doc map[string]any) []string {
		secs, _ := doc["sections"].(map[string]any)
		ds, _ := secs["defects"].(map[string]any)
		out := []string{}
		if rows, ok := ds["defects"].([]any); ok {
			for _, r := range rows {
				if m, ok := r.(map[string]any); ok {
					out = append(out, m["id"].(string))
				}
			}
		}
		return out
	}
	muteCases := func(doc map[string]any) []string {
		secs, _ := doc["sections"].(map[string]any)
		ms, _ := secs["mutes"].(map[string]any)
		out := []string{}
		if rows, ok := ms["mutes"].([]any); ok {
			for _, r := range rows {
				if m, ok := r.(map[string]any); ok {
					out = append(out, m["case_id"].(string))
				}
			}
		}
		return out
	}

	// Seeded-rows canary (add-straggler-fixes fix round): the flake this
	// round chased surfaced as an empty defect list 30 lines later; the
	// real event was a background remover deleting the seeded rows after
	// itVisEnv returned. The api-role boot + current-time stamps make
	// that impossible by construction — if this guard ever fires again, a
	// NEW remover exists; fail here, with the counts, not on the symptom.
	for _, table := range []string{"testruns", "test_results"} {
		var n int
		if err := e.dbh.Read.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM `+table+` WHERE project_id = 'alpha'`).Scan(&n); err != nil || n != 4 {
			t.Fatalf("seeded rows vanished before the snapshot fetch: %s has %d rows (err=%v) — a background remover raced the test", table, n, err)
		}
	}

	// The bounded viewer: only visible-run-tied defects and visible-case
	// mutes - matching the gated defects/cases endpoints.
	bDoc := fetch(bounded.token)
	if ids := defectList(bDoc); len(ids) != 1 || ids[0] != "ds-run-im910" {
		t.Fatalf("bounded snapshot defects: %v", ids)
	}
	if cs := muteCases(bDoc); len(cs) != 1 || cs[0] != "case-run-im910" {
		t.Fatalf("bounded snapshot mutes: %v", cs)
	}
	// Links ride both gates (defect shipped AND case visible).
	if secs, _ := bDoc["sections"].(map[string]any); strings.Contains(fmt.Sprint(secs["defects"]), "case-run-elara") {
		t.Fatal("bounded snapshot leaked an invisible case link")
	}
	if !strings.Contains(fmt.Sprint(bDoc), "sc-im910") || strings.Contains(fmt.Sprint(bDoc), "sc-elara") {
		t.Fatal("bounded snapshot scopes must ride the shipped defect set")
	}

	// The bypassing maintainer gets the whole state.
	mDoc := fetch(maint.token)
	if ids := defectList(mDoc); len(ids) != 2 {
		t.Fatalf("maintainer snapshot defects: %v", ids)
	}
	if cs := muteCases(mDoc); len(cs) != 2 {
		t.Fatalf("maintainer snapshot mutes: %v", cs)
	}

	// Stored lanes refuse under a boundary; ?store=1 refuses too.
	for _, path := range []string{
		"/api/v1/projects/alpha/snapshot?stored=1",
		"/api/v1/projects/alpha/snapshot?version=1",
		"/api/v1/projects/alpha/snapshot?store=1",
	} {
		if status, _, body := e.call("GET", path, bounded.token, nil, nil); status != http.StatusForbidden {
			t.Fatalf("bounded %s: %d %v", path, status, body)
		}
	}
	// The maintainer is REFUSED on ?store=1 (ruling, add-straggler-fixes
	// item 3): the uniform lane rule (2736094, audit wave 2) makes storing
	// a complete-document surface — it persists instance-global config
	// sections too — and config/plugins are admin-plane resources no
	// project role bundles (read:* never unlocks them; only config:read
	// AND plugins:read, or the instance admin, pass). Unbounded is
	// necessary, no longer sufficient. Empirically this refusal landed
	// with 2736094, not the run-artifacts window the bisect named.
	if status, _, body := e.call("GET", "/api/v1/projects/alpha/snapshot?store=1", maint.token, nil, nil); status != http.StatusForbidden || body["error"] != "snapshot-global-sections" {
		t.Fatalf("maintainer store=1: %d %v", status, body)
	}
	// The instance admin persists a full version (proving store=1 works
	// with the global read caps) - and the bounded viewer still cannot
	// read it back.
	if status, hdr, _ := e.call("GET", "/api/v1/projects/alpha/snapshot?store=1", adminToken, nil, nil); status != http.StatusOK {
		t.Fatalf("admin store=1: %d", status)
	} else if hdr.Get("X-Testorama-Snapshot-Version") == "" {
		t.Fatal("store=1 must name the persisted version")
	}
	if status, _, _ := e.call("GET", "/api/v1/projects/alpha/snapshot?stored=1", bounded.token, nil, nil); status != http.StatusForbidden {
		t.Fatalf("bounded stored read after persist: %d", status)
	}
}

// TestVisibilityMetricsIT (review fix, HIGH): the metrics surface serves
// per-case series across runs - the boundary gates the registry counts,
// the series points and run summaries, and the chart shape (an
// invisible-only metric 404s).
func TestVisibilityMetricsIT(t *testing.T) {
	t.Parallel()
	e, bounded, _, _, maint := itVisEnv(t)
	ctx := context.Background()
	seed := func(id, run, name string, val float64) {
		if _, err := e.dbh.Write.ExecContext(ctx, e.dbh.Rebind(
			`INSERT INTO metric_rows (rid, id, project_id, testrun_id, result_id, case_id, name, unit, type,
			   value_num, captured_at, dims_json, identity_json, dense, quarantine, created_at)
			 VALUES (abs(random()), ?, 'alpha', ?, ?, ?, ?, 'ms', 'number', ?, 1000, '{}', '{}', 0, 0, 1)`),
			id, run, "res-"+run, "case-"+run, name, val); err != nil {
			t.Fatal(err)
		}
	}
	seed("m1", "run-im910", "dur", 10)
	seed("m2", "run-im910", "dur", 20)
	seed("m3", "run-elara", "dur", 30)
	seed("m4", "run-elara", "secret", 99)

	registry := func(token string) []string {
		status, _, body := e.call("GET", "/api/v1/projects/alpha/metrics", token, nil, nil)
		if status != http.StatusOK {
			t.Fatalf("registry: %d %v", status, body)
		}
		out := []string{}
		if rows, ok := body["data"].([]any); ok {
			for _, r := range rows {
				if m, ok := r.(map[string]any); ok {
					out = append(out, m["name"].(string))
				}
			}
		}
		return out
	}
	if got := registry(bounded.token); len(got) != 1 || got[0] != "dur" {
		t.Fatalf("bounded registry: %v", got)
	}
	if got := registry(maint.token); len(got) != 2 {
		t.Fatalf("maintainer registry: %v", got)
	}
	// Series: only the visible run's points.
	status, _, body := e.call("GET", "/api/v1/projects/alpha/metrics/series?name=dur", bounded.token, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("series: %d %v", status, body)
	}
	data, _ := body["data"].(map[string]any)
	if data["total"].(float64) != 2 {
		t.Fatalf("bounded series total: %v", data["total"])
	}
	if runs, ok := data["runs"].([]any); ok {
		for _, r := range runs {
			if m, _ := r.(map[string]any); m["testrunId"] == "run-elara" {
				t.Fatal("invisible run summary leaked into the series")
			}
		}
	}
	// Chart: the invisible-only metric 404s for the bounded viewer.
	if status, _, _ = e.call("GET", "/api/v1/projects/alpha/metrics/secret/chart", bounded.token, nil, nil); status != http.StatusNotFound {
		t.Fatalf("invisible-only chart: %d", status)
	}
	if status, _, _ = e.call("GET", "/api/v1/projects/alpha/metrics/secret/chart", maint.token, nil, nil); status != http.StatusOK {
		t.Fatalf("maintainer chart: %d", status)
	}
}

// TestVisibilityRequirementsIT (review fix, HIGH): coverage counts, the
// detail's case list, the matrix columns and the link write oracle all
// ride the boundary over HTTP.
func TestVisibilityRequirementsIT(t *testing.T) {
	t.Parallel()
	e, bounded, _, _, maint := itVisEnv(t)
	ctx := context.Background()
	must := func(q string, args ...any) {
		if _, err := e.dbh.Write.ExecContext(ctx, e.dbh.Rebind(q), args...); err != nil {
			t.Fatal(err)
		}
	}
	must(`INSERT INTO requirements (id, project_id, key, title, status, source, created_at, updated_at, updated_by)
		VALUES ('req-1', 'alpha', 'REQ-1', 'login works', 'active', 'manual', 1, 1, 'tester')`)
	for _, c := range []string{"case-run-im910", "case-run-elara"} {
		must(`INSERT INTO requirement_links (requirement_id, case_id, project_id, source, created_at, created_by)
			VALUES ('req-1', ?, 'alpha', 'manual', 1, 'tester')`, c)
		must(`INSERT INTO case_aggregates (case_id, project_id, current_status, last_seen) VALUES (?, 'alpha', 'passed', 1000)`, c)
	}
	// List: coverage counts visible cases only.
	status, _, body := e.call("GET", "/api/v1/projects/alpha/requirements", bounded.token, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("list: %d %v", status, body)
	}
	if rows, ok := body["data"].([]any); !ok || len(rows) != 1 {
		t.Fatalf("list rows: %v", body["data"])
	} else if m, _ := rows[0].(map[string]any); m["cases"].(float64) != 1 {
		t.Fatalf("bounded coverage count: %v", m)
	}
	// Detail: the invisible linked case is absent.
	status, _, body = e.call("GET", "/api/v1/projects/alpha/requirements/REQ-1", bounded.token, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("detail: %d", status)
	}
	if d, ok := body["data"].(map[string]any); ok {
		if cases, ok := d["cases"].([]any); !ok || len(cases) != 1 {
			t.Fatalf("bounded detail cases: %v", d["cases"])
		}
	}
	// Matrix: only the visible run is a column.
	status, _, body = e.call("GET", "/api/v1/projects/alpha/requirements/matrix", bounded.token, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("matrix: %d", status)
	}
	if d, ok := body["data"].(map[string]any); ok {
		if runs, ok := d["runs"].([]any); !ok || len(runs) != 1 {
			t.Fatalf("bounded matrix runs: %v", d["runs"])
		}
	}
	// Write oracle: an invisible case id is the same case-not-found as a
	// missing one. The writer needs requirements:write - an editor inside
	// the bounded group carries BOTH the write scope and the boundary
	// (the group row's filter ANDs over the direct editor role).
	uid := apiCreateUser(t, e, "dev.editor2", "password-one", false)
	gIm910 := ""
	if _, _, gb := e.call("GET", "/api/v1/admin/groups", adminToken, nil, nil); true {
		if list, ok := gb["data"].([]any); ok {
			for _, g := range list {
				if m, ok := g.(map[string]any); ok && m["name"] == "crew-im910" {
					gIm910, _ = m["id"].(string)
				}
			}
		}
	}
	if gIm910 == "" {
		t.Fatal("crew-im910 group not found")
	}
	if status, _, _ := e.call("POST", "/api/v1/admin/groups/"+gIm910+"/members/"+uid, adminToken, nil, nil); status != http.StatusOK {
		t.Fatalf("membership: %d", status)
	}
	apiSetRole(t, e, "/api/v1/admin/users/"+uid+"/roles/alpha", "developer", "")
	editorTok := loginAs(t, e, "dev.editor2", "password-one")
	status, _, body = e.call("POST", "/api/v1/projects/alpha/requirements/REQ-1/links", editorTok,
		jsonBody(t, map[string]any{"caseIds": []string{"case-run-elara"}}), nil)
	if status != http.StatusBadRequest || !strings.Contains(fmt.Sprint(body), "case-not-found") {
		t.Fatalf("bounded invisible link: %d %v", status, body)
	}
	if status, _, _ = e.call("POST", "/api/v1/projects/alpha/requirements/REQ-1/links", maint.token,
		jsonBody(t, map[string]any{"caseIds": []string{"case-run-elara"}}), nil); status != http.StatusOK {
		t.Fatalf("maintainer link: %d", status)
	}
}

// TestVisibilityNotifyDeliveryIT (review fix, MED): a boundary user's
// subscription receives only visible-run events - the invisible event
// skips with a notify.skipped/visibility audit row; the visible one
// reaches the channel layer (refused there: no plugin wired in this
// env - which proves it passed the gate).
func TestVisibilityNotifyDeliveryIT(t *testing.T) {
	t.Parallel()
	e, bounded, _, _, _ := itVisEnv(t)
	// The bounded user's own subscription (me plane forces the audience;
	// run-4 fix: a scoped principal names one project it can read - the
	// empty all-projects scope is refused for non-global principals).
	status, _, body := e.call("POST", "/api/v1/me/notifications", bounded.token,
		jsonBody(t, map[string]any{
			"eventType": "testrun.finished", "channel": "testorama.email",
			"recipient": "dev@example.test", "projectId": "alpha"}), nil)
	if status != http.StatusCreated {
		t.Fatalf("me create: %d %v", status, body)
	}
	// Two finished-run events: one visible, one invisible. Ids come from
	// the shared id mint - the notify cursor tails `id > cursor` in the
	// outbox's id ordering, and ad-hoc strings can sort outside it.
	ctx := context.Background()
	ev := func(id, run string) {
		if _, err := e.dbh.Write.ExecContext(ctx, e.dbh.Rebind(
			`INSERT INTO event_outbox (id, event_type, project_id, testrun_id, actor, payload, created_at)
			 VALUES (?, 'testrun.finished', 'alpha', ?, 'system', '{"verdict":"failed"}', ?)`),
			id, run, time.Now().UnixMilli()); err != nil {
			t.Fatal(err)
		}
	}
	ev(ids.New(), "run-im910")
	ev(ids.New(), "run-elara")
	if err := e.srv.NotifyRouter().Pass(ctx); err != nil {
		t.Fatalf("router pass: %v", err)
	}
	skips := func(reason string) int {
		rows, err := e.dbh.Read.QueryContext(ctx,
			`SELECT COUNT(*) FROM audit_log WHERE action = 'notify.skipped' AND new_value LIKE ?`,
			`%`+reason+`%`)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var n int
		if rows.Next() {
			_ = rows.Scan(&n)
		}
		if err := rows.Err(); err != nil {
			t.Fatalf("notify.skipped audit count: %v", err)
		}
		return n
	}
	if n := skips("visibility"); n == 0 {
		t.Fatal("invisible event was not skipped with reason visibility")
	}
	// The visible event passed the gate (the channel layer refused it -
	// no plugin in this env - which still proves delivery was attempted).
	rows, err := e.dbh.Read.QueryContext(ctx,
		`SELECT COUNT(*) FROM audit_log WHERE action IN ('notify.refused','notify.sent','notify.failed')`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var delivered int
	if rows.Next() {
		_ = rows.Scan(&delivered)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("delivery audit count: %v", err)
	}
	if delivered == 0 {
		t.Fatal("visible event never reached the channel layer")
	}
	// And the cursor advanced: a second pass delivers nothing new.
	if err := e.srv.NotifyRouter().Pass(ctx); err != nil {
		t.Fatalf("second pass: %v", err)
	}
	rows2, err := e.dbh.Read.QueryContext(ctx,
		`SELECT COUNT(*) FROM audit_log WHERE action IN ('notify.refused','notify.sent','notify.failed')`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows2.Close()
	var again int
	if rows2.Next() {
		_ = rows2.Scan(&again)
	}
	if err := rows2.Err(); err != nil {
		t.Fatalf("redelivery audit count: %v", err)
	}
	if again != delivered {
		t.Fatalf("re-delivery after terminal skip: %d vs %d", again, delivered)
	}
}

// TestAsyncExportStandingBoundary is the run-3 regression
// (query-async-export-standing-boundary-drop): the detached export job
// must resolve the standing-filter boundary from the REQUESTING
// principal - the downloaded CSV may only contain rows the same viewer
// sees interactively. (The sync stream under the cap was always bounded;
// the async lane ran on a principal-free context.Background().)
func TestAsyncExportStandingBoundary(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, func(cfg *config.Config) { cfg.ExportCapRows = 2 })
	seedProj(t, e.dbh, "alpha")
	ctx := context.Background()
	must := func(q string, args ...any) {
		t.Helper()
		if _, err := e.dbh.Write.ExecContext(ctx, e.dbh.Rebind(q), args...); err != nil {
			t.Fatal(err)
		}
	}
	seed := func(id, platform string, created int64) {
		must(`INSERT INTO testruns (id, project_id, external_ref, lifecycle, verdict, finished_at, created_at, cnt_failed, cnt_total)
			VALUES (?, 'alpha', ?, 'finished', 'failed', ?, ?, 1, 1)`, id, "ref-"+id, created, created)
		must(`INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES (?, 'label.platform', ?, 'file')`, id, platform)
	}
	// Three boundary-visible runs + two out-of-boundary runs, both NEWER
	// than every visible one (the CSV write caps at exportCap rows,
	// newest first - a boundary drop would surface the foreign rows, a
	// LIMIT-shaped leak cannot hide behind ordering).
	seed("run-vis-a", "im910", 1000)
	seed("run-vis-b", "im910", 1100)
	seed("run-vis-c", "im910", 1200)
	seed("run-out-elara", "elara", 2000)
	seed("run-out-bare", "elara", 3000)

	g := apiCreateGroup(t, e, "crew-async")
	apiSetRole(t, e, "/api/v1/admin/groups/"+g+"/roles/alpha", "viewer", "label.platform == im910")
	uid := apiCreateUser(t, e, "dev.async", "password-one", false)
	if status, _, _ := e.call("POST", "/api/v1/admin/groups/"+g+"/members/"+uid, adminToken, nil, nil); status != http.StatusOK {
		t.Fatalf("membership: %d", status)
	}
	tok := loginAs(t, e, "dev.async", "password-one")

	// The interactive listing is bounded: only the two visible runs.
	status, _, body := e.call("GET", "/api/v1/projects/alpha/testruns?limit=50", tok, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("list: %d %v", status, body)
	}
	visible := map[string]bool{}
	if rows, ok := body["data"].([]any); ok {
		for _, r := range rows {
			if m, ok := r.(map[string]any); ok {
				visible[m["id"].(string)] = true
			}
		}
	}
	if len(visible) != 3 || !visible["run-vis-a"] || !visible["run-vis-b"] || !visible["run-vis-c"] {
		t.Fatalf("interactive listing not bounded: %v", visible)
	}

	// format=csv with visible count (3) over the cap (2) → the async job.
	status, _, body = e.call("GET", "/api/v1/projects/alpha/testruns?format=csv", tok, nil, nil)
	if status != http.StatusAccepted {
		t.Fatalf("csv = %d %v, want 202 (async job)", status, body)
	}
	d, _ := body["data"].(map[string]any)
	jobID, _ := d["job"].(string)
	if jobID == "" {
		t.Fatalf("no job id: %v", body)
	}
	// Poll until done, then download ONCE.
	waitFor(t, 20*time.Second, "export job done", func() bool {
		st, _, jb := e.call("GET", "/api/v1/exports/"+jobID, tok, nil, nil)
		if st != http.StatusOK {
			return false
		}
		jm, _ := jb["data"].(map[string]any)
		return jm != nil && jm["status"] == "done"
	})
	req, _ := http.NewRequest("GET", e.ts.URL+"/api/v1/exports/"+jobID+"/download", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("download = %d: %s", resp.StatusCode, raw)
	}
	// Every exported id must appear in the SAME viewer's interactive
	// listing - the out-of-boundary runs (including the newest) must be
	// absent.
	got := map[string]bool{}
	for _, line := range strings.Split(string(raw), "\n") {
		for _, id := range []string{"run-vis-a", "run-vis-b", "run-vis-c", "run-out-elara", "run-out-bare"} {
			if strings.Contains(line, ","+id+",") || strings.HasSuffix(line, ","+id) || strings.HasPrefix(line, id+",") {
				got[id] = true
			}
		}
	}
	if got["run-out-elara"] || got["run-out-bare"] {
		t.Fatalf("BOUNDARY DROP: async export includes out-of-boundary runs: %v (csv: %s)", got, raw)
	}
	// The newest visible runs fill the capped CSV (run-vis-a falls to the
	// cap, not to the boundary).
	if !got["run-vis-b"] || !got["run-vis-c"] {
		t.Fatalf("async export lost visible runs: %v (csv: %s)", got, raw)
	}
}
