// Milestone pull tests (add-analytics-foundations section 5, Phase B):
// the ListMilestones client shapes (GitHub milestones / Jira project
// versions, pagination, error shapes, config refusals) and the pull
// engine's hybrid law — creates, adoption, the manual-clobber refusal,
// the freeze on entering released, never-delete, idempotency, and the
// strictly one-way verb surface.
package tracker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/netguard"
	"github.com/burgdev/testorama/internal/triage"
)

// msStub is one tracker-shaped stub: it records every request (the
// one-way assertion reads this) and serves configurable raw pages.
type msStub struct {
	mu       sync.Mutex
	pages    map[string]string // path suffix → raw body ("" default)
	requests []string          // "METHOD path"
}

func (m *msStub) handle(w http.ResponseWriter, r *http.Request) {
	m.mu.Lock()
	m.requests = append(m.requests, r.Method+" "+r.URL.Path+"?"+r.URL.RawQuery)
	m.mu.Unlock()
	m.serve(w, r)
}

// serve answers from the page map without recording (handlers that
// already recorded through route delegate here).
func (m *msStub) serve(w http.ResponseWriter, r *http.Request) {
	m.mu.Lock()
	body, ok := m.pages[r.URL.Path]
	m.mu.Unlock()
	if !ok {
		body = m.pages[""]
	}
	if body == "" {
		w.WriteHeader(404)
		_, _ = w.Write([]byte(`{"message":"no page"}`))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(body))
}

func (m *msStub) set(pages map[string]string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.pages = pages
}

func (m *msStub) verbs() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]string, len(m.requests))
	copy(out, m.requests)
	return out
}

// route wraps one page-serving function with the request recorder (the
// pagination tests answer pages from inline closures).
func (m *msStub) route(fn func(w http.ResponseWriter, r *http.Request)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		m.mu.Lock()
		m.requests = append(m.requests, r.Method+" "+r.URL.Path+"?"+r.URL.RawQuery)
		m.mu.Unlock()
		fn(w, r)
	}
}

// ghMilestonesPage renders n GitHub milestone entries (v1.i style).
func ghMilestonesPage(first, n int, state string) string {
	items := make([]string, n)
	for i := 0; i < n; i++ {
		items[i] = fmt.Sprintf(`{"number":%d,"title":"v1.%d","state":%q,"description":"batch %d",`+
			`"html_url":"https://stub.example/m/%d","due_on":"2026-02-0%dT12:00:00Z"}`,
			first+i, first+i, state, first+i, first+i, (first+i)%9+1)
	}
	return "[" + strings.Join(items, ",") + "]"
}

// pullHarness wires one sqlite world + plane + stub server.
type pullHarness struct {
	d     *db.DB
	store *Store
	plane *Plane
	stub  *msStub
	ts    *httptest.Server
}

// setPull writes the gate setting (JSON-string shaped, like the settings
// API stores it; "" writes nothing).
func (h *pullHarness) setPull(t *testing.T, project, tracker string) {
	t.Helper()
	if tracker == "" {
		return
	}
	ctx := context.Background()
	if _, err := h.d.Write.ExecContext(ctx, h.d.Rebind(
		`INSERT INTO project_settings (project_id, key, value, updated_at, updated_by)
		 VALUES (?, ?, ?, 1, 'test')`), project, MilestonePullSetting, `"`+tracker+`"`); err != nil {
		t.Fatal(err)
	}
}

// newPullHarnessWithURL builds a harness whose def points at a stub serving

// msRow is one milestones row as the tests read it back.
type msRow struct {
	id         string
	kind       string
	status     string
	origin     string
	trackerRef string
	startsAt   int64
	endsAt     int64
	releasedAt int64
	desc       string
	updatedBy  string
}

func (h *pullHarness) row(t *testing.T, name string) (msRow, bool) {
	t.Helper()
	var r msRow
	var st, en, rel any
	err := h.d.Read.QueryRowContext(context.Background(), h.d.Rebind(`
		SELECT id, kind, status, origin, COALESCE(tracker_ref,''), starts_at, ends_at, released_at,
		       COALESCE(description,''), COALESCE(updated_by,'')
		FROM milestones WHERE project_id = 'p1' AND name = ?`), name).
		Scan(&r.id, &r.kind, &r.status, &r.origin, &r.trackerRef, &st, &en, &rel, &r.desc, &r.updatedBy)
	if err != nil {
		return r, false
	}
	r.startsAt, r.endsAt, r.releasedAt = int64Of(st), int64Of(en), int64Of(rel)
	return r, true
}

func int64Of(v any) int64 {
	switch n := v.(type) {
	case int64:
		return n
	default:
		return 0
	}
}

func (h *pullHarness) count(t *testing.T) int {
	t.Helper()
	var n int
	if err := h.d.Read.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM milestones WHERE project_id = 'p1'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// seedMilestone inserts one row directly (the pre-existing-entity
// fixtures: manual / ingest origins, renames + aliases).
func (h *pullHarness) seedMilestone(t *testing.T, id, name, origin, status string, startsAt, endsAt int64) {
	t.Helper()
	ctx := context.Background()
	if _, err := h.d.Write.ExecContext(ctx, h.d.Rebind(`
		INSERT INTO milestones (id, project_id, name, kind, status, origin, starts_at, ends_at,
			description, created_at, updated_at, updated_by)
		VALUES (?, 'p1', ?, 'milestone', ?, ?, ?, ?, 'seeded', 100, 100, 'seed')`),
		id, name, status, origin, nullMs(startsAt), nullMs(endsAt)); err != nil {
		t.Fatal(err)
	}
}

func nullMs(v int64) any {
	if v > 0 {
		return v
	}
	return nil
}

// ghDef answers a github def pointing at the stub (fast pacing).
func ghDef(baseURL string) Def {
	d := Def{Name: "gh-main", Type: TypeGitHub, BaseURL: baseURL, Repo: "org/repo",
		Enabled: true, TimeoutMS: 2000, RatePerMin: 6000}
	d.ApplyDefaults()
	return d
}

// jiraDef answers a jira def pointing at the stub.
func jiraDef(baseURL string) Def {
	d := Def{Name: "jira-main", Type: TypeJira, BaseURL: baseURL, Project: "QA",
		Enabled: true, TimeoutMS: 2000, RatePerMin: 6000}
	d.ApplyDefaults()
	return d
}

const (
	ghMSPath  = "/repos/org/repo/milestones"
	jiraVPath = "/rest/api/2/project/QA/versions"
)

// default GitHub world: v1.0 released (closed), v1.1 open.
func defaultGHPages() map[string]string {
	return map[string]string{ghMSPath: `[` +
		`{"number":1,"title":"v1.0","state":"closed","description":"first","html_url":"https://stub.example/m/1",` +
		`"due_on":"2026-02-10T12:00:00Z","closed_at":"2026-02-11T09:30:00Z"},` +
		`{"number":2,"title":"v1.1","state":"open","description":"next","html_url":"https://stub.example/m/2",` +
		`"due_on":"2026-03-10T12:00:00Z"}]`}
}

// --- interval knob -------------------------------------------------------------

func TestMilestonePullIntervalFromEnv(t *testing.T) {
	t.Parallel()
	cases := []struct {
		env  string
		want time.Duration
		err  bool
	}{
		{env: "", want: DefaultMilestonePullInterval},
		{env: "3h", want: 3 * time.Hour},
		{env: "0", want: 0},
		{env: "90s", want: 90 * time.Second},
		{env: "bogus", err: true},
		{env: "-1s", err: true},
	}
	for _, c := range cases {
		got, err := MilestonePullIntervalFromEnv(func(string) string { return c.env })
		if c.err {
			if err == nil {
				t.Errorf("env %q: expected error", c.env)
			}
			continue
		}
		if err != nil {
			t.Errorf("env %q: %v", c.env, err)
			continue
		}
		if got != c.want {
			t.Errorf("env %q: got %s want %s", c.env, got, c.want)
		}
	}
}

// --- client: ListMilestones ------------------------------------------------------

func stubClient(t *testing.T, def Def, stub *msStub) *Client {
	t.Helper()
	ts := httptest.NewServer(http.HandlerFunc(stub.handle))
	t.Cleanup(ts.Close)
	def.BaseURL = ts.URL // tests point the lane at the stub
	return NewClient(def, netguard.Options{AllowHosts: []string{"127.0.0.1"}})
}

func TestListMilestonesGitHubMapping(t *testing.T) {
	t.Parallel()
	stub := &msStub{pages: defaultGHPages()}
	c := stubClient(t, ghDef("https://stub.example"), stub)
	ms, err := c.ListMilestones(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(ms) != 2 {
		t.Fatalf("got %d milestones, want 2", len(ms))
	}
	v10, v11 := ms[0], ms[1]
	if v10.Status != "released" || v11.Status != "open" {
		t.Errorf("status mapping: got %q / %q, want released / open", v10.Status, v11.Status)
	}
	wantRel, _ := time.Parse(time.RFC3339, "2026-02-11T09:30:00Z")
	if v10.ReleasedAt != wantRel.UnixMilli() {
		t.Errorf("released_at: got %d want %d", v10.ReleasedAt, wantRel.UnixMilli())
	}
	wantDue, _ := time.Parse(time.RFC3339, "2026-02-10T12:00:00Z")
	if v10.EndsAt != wantDue.UnixMilli() {
		t.Errorf("ends_at: got %d want %d", v10.EndsAt, wantDue.UnixMilli())
	}
	if v11.ReleasedAt != 0 {
		t.Errorf("open milestone carries released_at %d", v11.ReleasedAt)
	}
	if v10.Ref != "https://stub.example/m/1" || v10.Description != "first" {
		t.Errorf("ref/description mapping: %q / %q", v10.Ref, v10.Description)
	}
	for _, v := range stub.verbs() {
		if !strings.HasPrefix(v, "GET ") {
			t.Errorf("one-way violation: %q", v)
		}
	}
}

func TestListMilestonesGitHubPagination(t *testing.T) {
	t.Parallel()
	// Two full pages (milestonePageSize each) + a short third page.
	pages := map[string]string{
		ghMSPath: ghMilestonesPage(0, milestonePageSize, "open"),
	}
	stub := &msStub{pages: pages}
	ts := httptest.NewServer(stub.route(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("page") == "2" {
			_, _ = w.Write([]byte(ghMilestonesPage(milestonePageSize, milestonePageSize, "open")))
			return
		}
		if r.URL.Query().Get("page") == "3" {
			_, _ = w.Write([]byte(ghMilestonesPage(2*milestonePageSize, 7, "open")))
			return
		}
		stub.serve(w, r)
	}))
	t.Cleanup(ts.Close)
	c := NewClient(ghDef(ts.URL), netguard.Options{AllowHosts: []string{"127.0.0.1"}})
	ms, err := c.ListMilestones(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if want := 2*milestonePageSize + 7; len(ms) != want {
		t.Fatalf("got %d milestones, want %d", len(ms), want)
	}
	if got := stub.verbs(); len(got) != 3 {
		t.Fatalf("got %d requests, want 3 pages", len(got))
	}
}

func TestListMilestonesJiraShapes(t *testing.T) {
	t.Parallel()
	paged := map[string]string{jiraVPath: `{"startAt":0,"maxResults":50,"total":2,"isLast":true,"values":[` +
		`{"id":"101","name":"2.0","description":"next","released":false,"archived":false,` +
		`"startDate":"2026-01-05","releaseDate":"2026-04-01"},` +
		`{"id":"100","name":"1.0","description":"first","released":true,"archived":false,` +
		`"startDate":"2025-09-01","releaseDate":"2026-01-15"}]}`}
	c := stubClient(t, jiraDef("https://stub.example"), &msStub{pages: paged})
	ms, err := c.ListMilestones(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(ms) != 2 {
		t.Fatalf("got %d versions, want 2", len(ms))
	}
	v20, v10 := ms[0], ms[1]
	if v20.Status != "open" || v10.Status != "released" {
		t.Errorf("status mapping: %q / %q, want open / released", v20.Status, v10.Status)
	}
	wantStart, _ := time.Parse("2006-01-02", "2026-01-05")
	if v20.StartsAt != wantStart.UnixMilli() {
		t.Errorf("start date: got %d want %d", v20.StartsAt, wantStart.UnixMilli())
	}
	wantRel, _ := time.Parse("2006-01-02", "2026-01-15")
	if v10.ReleasedAt != wantRel.UnixMilli() || v10.EndsAt != wantRel.UnixMilli() {
		t.Errorf("release date: released_at=%d ends_at=%d want %d", v10.ReleasedAt, v10.EndsAt, wantRel.UnixMilli())
	}
	if v10.Ref != "100" {
		t.Errorf("ref: got %q want the version id", v10.Ref)
	}

	// Legacy bare array + the archived flag.
	legacy := map[string]string{jiraVPath: `[{"id":"9","name":"0.9","released":false,"archived":true}]`}
	c2 := stubClient(t, jiraDef("https://stub.example"), &msStub{pages: legacy})
	ms2, err := c2.ListMilestones(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(ms2) != 1 || ms2[0].Status != "archived" {
		t.Fatalf("legacy array: got %+v", ms2)
	}
}

func TestListMilestonesJiraMultiPage(t *testing.T) {
	t.Parallel()
	stub := &msStub{}
	ts := httptest.NewServer(stub.route(func(w http.ResponseWriter, r *http.Request) {
		start := 0
		if v := r.URL.Query().Get("startAt"); v != "" {
			if n, err := strconv.Atoi(v); err == nil {
				start = n
			}
		}
		if start != 0 {
			_, _ = w.Write([]byte(`{"startAt":` + strconv.Itoa(start) +
				`,"maxResults":50,"total":51,"isLast":true,"values":[{"id":"1","name":"tail"}]}`))
			return
		}
		items := make([]string, milestonePageSize)
		for i := range items {
			items[i] = fmt.Sprintf(`{"id":"%d","name":"v%d"}`, i, i)
		}
		_, _ = w.Write([]byte(`{"startAt":0,"maxResults":50,"total":51,"isLast":false,"values":[` +
			strings.Join(items, ",") + `]}`))
	}))
	t.Cleanup(ts.Close)
	c := NewClient(jiraDef(ts.URL), netguard.Options{AllowHosts: []string{"127.0.0.1"}})
	ms, err := c.ListMilestones(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(ms) != milestonePageSize+1 {
		t.Fatalf("got %d versions, want %d", len(ms), milestonePageSize+1)
	}
}

func TestListMilestonesConfigRefusals(t *testing.T) {
	t.Parallel()
	gh := ghDef("https://stub.example")
	gh.Repo = ""
	if _, err := NewClient(gh, netguard.Options{AllowHosts: []string{"127.0.0.1"}}).ListMilestones(context.Background()); err == nil ||
		!strings.Contains(err.Error(), "no repo") {
		t.Errorf("github without repo: got %v", err)
	}
	jr := jiraDef("https://stub.example")
	jr.Project = ""
	if _, err := NewClient(jr, netguard.Options{AllowHosts: []string{"127.0.0.1"}}).ListMilestones(context.Background()); err == nil ||
		!strings.Contains(err.Error(), "no project key") {
		t.Errorf("jira without project: got %v", err)
	}
}

func TestListMilestonesHTTPErrorShape(t *testing.T) {
	t.Parallel()
	stub := &msStub{pages: map[string]string{ghMSPath: ""}} // 404 body
	c := stubClient(t, ghDef("https://stub.example"), stub)
	_, err := c.ListMilestones(context.Background())
	var ce *CallError
	if !errors.As(err, &ce) {
		t.Fatalf("want *CallError, got %T %v", err, err)
	}
	if ce.Op != "list milestones" || ce.Status != 404 {
		t.Errorf("call error shape: %+v", ce)
	}
}

// --- engine: the hybrid law ------------------------------------------------------

func TestRunMilestonePullCreatesTrackerEntities(t *testing.T) {
	t.Parallel()
	h := newPullHarnessWithURL(t, ghDef, defaultGHPages())
	h.setPull(t, "p1", "gh-main")
	sum, err := h.plane.RunMilestonePull(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if sum.ProjectsConfigured != 1 || sum.TrackersPulled != 1 || sum.MilestonesSeen != 2 || sum.Created != 2 {
		t.Fatalf("counters: %+v", sum)
	}
	v10, ok := h.row(t, "v1.0")
	if !ok {
		t.Fatal("v1.0 not created")
	}
	if v10.origin != "tracker" || v10.status != "released" || v10.kind != "milestone" {
		t.Errorf("v1.0 row: %+v", v10)
	}
	wantRel, _ := time.Parse(time.RFC3339, "2026-02-11T09:30:00Z")
	if v10.releasedAt != wantRel.UnixMilli() {
		t.Errorf("v1.0 released_at: got %d want tracker's closed_at", v10.releasedAt)
	}
	if v10.trackerRef != "https://stub.example/m/1" || v10.updatedBy != "tracker:gh-main" {
		t.Errorf("v1.0 ref/by: %q / %q", v10.trackerRef, v10.updatedBy)
	}
	if v10.desc != "first" {
		t.Errorf("v1.0 description on create: %q", v10.desc)
	}
	v11, _ := h.row(t, "v1.1")
	if v11.status != "open" || v11.releasedAt != 0 {
		t.Errorf("v1.1 row: %+v", v11)
	}
	for _, v := range h.stub.verbs() {
		if !strings.HasPrefix(v, "GET ") {
			t.Errorf("one-way violation: %q", v)
		}
	}
}

// pullHarnessWithURL builds a harness whose def points at a stub serving
// the given pages (the def's base URL must be the stub's).
func newPullHarnessWithURL(t *testing.T, mkDef func(string) Def, pages map[string]string) *pullHarness {
	t.Helper()
	dir := t.TempDir()
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+dir+"/test.db")
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if _, err := d.Write.ExecContext(ctx,
		`INSERT INTO projects (id, name, description, created_at) VALUES ('p1', 'p1', '', 0)`); err != nil {
		t.Fatal(err)
	}
	stub := &msStub{pages: pages}
	ts := httptest.NewServer(http.HandlerFunc(stub.handle))
	t.Cleanup(ts.Close)
	store := NewStore(d, nil, nil)
	// The operator-allowlist arm (fix-b4-musts B4-02): the guard is
	// always on, the loopback stub is admitted like an on-prem target.
	plane := NewPlane(d, triage.NewService(d, triage.DefaultSettings()), store,
		PlaneOptions{AllowPrivateHosts: []string{"127.0.0.1"}})
	if err := store.ReplaceAPI(ctx, "", []Def{mkDef(ts.URL)}, "test"); err != nil {
		t.Fatal(err)
	}
	return &pullHarness{d: d, store: store, plane: plane, stub: stub, ts: ts}
}

func TestRunMilestonePullNeverClobbersManual(t *testing.T) {
	t.Parallel()
	h := newPullHarnessWithURL(t, ghDef, defaultGHPages())
	h.setPull(t, "p1", "gh-main")
	h.seedMilestone(t, "mst_manual1", "v1.0", "manual", "open", 1, 2)
	sum, err := h.plane.RunMilestonePull(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if sum.SkippedHuman != 1 {
		t.Fatalf("skipped_human: %d (summary %+v)", sum.SkippedHuman, sum)
	}
	row, _ := h.row(t, "v1.0")
	if row.origin != "manual" || row.status != "open" || row.startsAt != 1 || row.updatedBy != "seed" {
		t.Errorf("manual row was touched: %+v", row)
	}
	if _, ok := h.row(t, "v1.1"); !ok {
		t.Fatal("the other milestone was not created")
	}
}

func TestRunMilestonePullAdoptsIngestEntities(t *testing.T) {
	t.Parallel()
	h := newPullHarnessWithURL(t, ghDef, defaultGHPages())
	h.setPull(t, "p1", "gh-main")
	h.seedMilestone(t, "mst_ing1", "v1.0", "ingest", "open", 0, 0)
	sum, err := h.plane.RunMilestonePull(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if sum.Adopted != 1 || sum.Created != 1 {
		t.Fatalf("adopted=%d created=%d, want 1/1 (%+v)", sum.Adopted, sum.Created, sum)
	}
	row, _ := h.row(t, "v1.0")
	if row.id != "mst_ing1" || row.origin != "tracker" || row.status != "released" {
		t.Errorf("adoption: %+v", row)
	}
	if row.startsAt != 0 {
		t.Errorf("adoption changed starts_at: %+v", row)
	}
}

func TestRunMilestonePullUpdatesAndFreezesOnRelease(t *testing.T) {
	t.Parallel()
	openPages := map[string]string{ghMSPath: `[` +
		`{"number":1,"title":"v1.0","state":"open","html_url":"https://stub.example/m/1",` +
		`"due_on":"2026-02-10T12:00:00Z"}]`}
	h := newPullHarnessWithURL(t, ghDef, openPages)
	h.setPull(t, "p1", "gh-main")
	if _, err := h.plane.RunMilestonePull(context.Background()); err != nil {
		t.Fatal(err)
	}
	row, _ := h.row(t, "v1.0")
	if row.status != "open" || row.releasedAt != 0 {
		t.Fatalf("first pull: %+v", row)
	}

	// The tracker releases v1.0 (and gains v1.1): the next pull syncs
	// status + the tracker's release date, and the transition counts as
	// frozen.
	h.stub.set(defaultGHPages())
	sum, err := h.plane.RunMilestonePull(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if sum.Updated != 1 || sum.Frozen != 1 || sum.Created != 1 {
		t.Fatalf("second pull counters: %+v", sum)
	}
	row, _ = h.row(t, "v1.0")
	wantRel, _ := time.Parse(time.RFC3339, "2026-02-11T09:30:00Z")
	if row.status != "released" || row.releasedAt != wantRel.UnixMilli() {
		t.Errorf("released row: %+v", row)
	}
}

func TestRunMilestonePullUnreleaseReenablesLive(t *testing.T) {
	t.Parallel()
	h := newPullHarnessWithURL(t, ghDef, defaultGHPages())
	h.setPull(t, "p1", "gh-main")
	if _, err := h.plane.RunMilestonePull(context.Background()); err != nil {
		t.Fatal(err)
	}
	// The tracker reopens the milestone (an unrelease): leaving the
	// frozen set keeps released_at (history) and moves status back.
	openPages := map[string]string{ghMSPath: `[` +
		`{"number":1,"title":"v1.0","state":"open","html_url":"https://stub.example/m/1"}]`}
	h.stub.set(openPages)
	sum, err := h.plane.RunMilestonePull(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if sum.Updated != 1 {
		t.Fatalf("counters: %+v", sum)
	}
	row, _ := h.row(t, "v1.0")
	if row.status != "open" {
		t.Errorf("unreleased row: %+v", row)
	}
	if row.releasedAt == 0 {
		t.Errorf("unrelease erased released_at history: %+v", row)
	}
}

func TestRunMilestonePullNeverDeletes(t *testing.T) {
	t.Parallel()
	h := newPullHarnessWithURL(t, ghDef, defaultGHPages())
	h.setPull(t, "p1", "gh-main")
	if _, err := h.plane.RunMilestonePull(context.Background()); err != nil {
		t.Fatal(err)
	}
	// The tracker drops v1.0 from its list entirely.
	h.stub.set(map[string]string{ghMSPath: `[` +
		`{"number":2,"title":"v1.1","state":"open","html_url":"https://stub.example/m/2"}]`})
	if _, err := h.plane.RunMilestonePull(context.Background()); err != nil {
		t.Fatal(err)
	}
	if h.count(t) != 2 {
		t.Fatalf("milestones after tracker-side removal: %d, want 2 (never delete)", h.count(t))
	}
	if _, ok := h.row(t, "v1.0"); !ok {
		t.Fatal("v1.0 vanished")
	}
}

func TestRunMilestonePullIdempotent(t *testing.T) {
	t.Parallel()
	h := newPullHarnessWithURL(t, ghDef, defaultGHPages())
	h.setPull(t, "p1", "gh-main")
	if _, err := h.plane.RunMilestonePull(context.Background()); err != nil {
		t.Fatal(err)
	}
	sum, err := h.plane.RunMilestonePull(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if sum.Created != 0 || sum.Updated != 0 || sum.Adopted != 0 || sum.Frozen != 0 || sum.SkippedHuman != 0 {
		t.Fatalf("second identical pass wrote: %+v", sum)
	}
	if sum.MilestonesSeen != 2 {
		t.Fatalf("seen: %d", sum.MilestonesSeen)
	}
}

func TestRunMilestonePullResolvesThroughAlias(t *testing.T) {
	t.Parallel()
	h := newPullHarnessWithURL(t, ghDef, defaultGHPages())
	h.setPull(t, "p1", "gh-main")
	// A locally-renamed entity: name "1.0 Stable", alias keeps the old
	// tracker name "v1.0" resolving.
	h.seedMilestone(t, "mst_ren1", "1.0 Stable", "tracker", "open", 0, 0)
	if _, err := h.d.Write.ExecContext(context.Background(), h.d.Rebind(
		`INSERT INTO milestone_aliases (project_id, milestone_id, name, created_at, created_by)
		 VALUES ('p1', 'mst_ren1', 'v1.0', 1, 'test')`)); err != nil {
		t.Fatal(err)
	}
	sum, err := h.plane.RunMilestonePull(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if sum.Created != 1 || sum.Updated != 1 {
		t.Fatalf("counters: %+v", sum)
	}
	row, ok := h.row(t, "1.0 Stable")
	if !ok {
		t.Fatal("renamed entity gone")
	}
	if row.id != "mst_ren1" || row.status != "released" || row.trackerRef != "https://stub.example/m/1" {
		t.Errorf("alias-resolved row not synced: %+v", row)
	}
	if _, forked := h.row(t, "v1.0"); forked {
		t.Fatal("pull forked a second entity under the alias name")
	}
	if h.count(t) != 2 {
		t.Fatalf("entity count: %d, want 2 (renamed + v1.1)", h.count(t))
	}
}

func TestRunMilestonePullJiraEndToEnd(t *testing.T) {
	t.Parallel()
	pages := map[string]string{jiraVPath: `{"startAt":0,"maxResults":50,"total":2,"isLast":true,"values":[` +
		`{"id":"101","name":"2.0","released":false,"archived":false,"startDate":"2026-01-05","releaseDate":"2026-04-01"},` +
		`{"id":"100","name":"1.0","released":true,"archived":false,"releaseDate":"2026-01-15"}]}`}
	h := newPullHarnessWithURL(t, jiraDef, pages)
	h.setPull(t, "p1", "jira-main")
	sum, err := h.plane.RunMilestonePull(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if sum.Created != 2 || sum.TrackersPulled != 1 {
		t.Fatalf("counters: %+v", sum)
	}
	v20, _ := h.row(t, "2.0")
	wantStart, _ := time.Parse("2006-01-02", "2026-01-05")
	if v20.origin != "tracker" || v20.startsAt != wantStart.UnixMilli() || v20.trackerRef != "101" {
		t.Errorf("jira 2.0 row: %+v", v20)
	}
	v10, _ := h.row(t, "1.0")
	wantRel, _ := time.Parse("2006-01-02", "2026-01-15")
	if v10.status != "released" || v10.releasedAt != wantRel.UnixMilli() {
		t.Errorf("jira 1.0 row: %+v", v10)
	}
}

func TestRunMilestonePullUnknownTrackerRecordedNotFatal(t *testing.T) {
	t.Parallel()
	h := newPullHarnessWithURL(t, ghDef, defaultGHPages())
	h.setPull(t, "p1", "does-not-exist")
	sum, err := h.plane.RunMilestonePull(context.Background())
	if err != nil {
		t.Fatalf("a bad setting must not fail the pass: %v", err)
	}
	if sum.TrackersPulled != 0 || len(sum.Errors) != 1 || !strings.Contains(sum.Errors[0], "does-not-exist") {
		t.Fatalf("summary: %+v", sum)
	}
}

func TestRunMilestonePullNoSettingNoCalls(t *testing.T) {
	t.Parallel()
	h := newPullHarnessWithURL(t, ghDef, defaultGHPages())
	sum, err := h.plane.RunMilestonePull(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if sum.ProjectsConfigured != 0 || len(h.stub.verbs()) != 0 {
		t.Fatalf("ungated world hit the tracker: %+v / %v", sum, h.stub.verbs())
	}
}

func TestRunMilestonePullOffAndUnsetValuesSkip(t *testing.T) {
	t.Parallel()
	for _, val := range []string{`"off"`, `""`} {
		h := newPullHarnessWithURL(t, ghDef, defaultGHPages())
		ctx := context.Background()
		if _, err := h.d.Write.ExecContext(ctx, h.d.Rebind(
			`INSERT INTO project_settings (project_id, key, value, updated_at, updated_by)
			 VALUES ('p1', ?, ?, 1, 'test')`), MilestonePullSetting, val); err != nil {
			t.Fatal(err)
		}
		sum, err := h.plane.RunMilestonePull(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if sum.ProjectsConfigured != 0 || len(h.stub.verbs()) != 0 {
			t.Fatalf("value %s still pulled: %+v", val, sum)
		}
	}
}

func TestRunMilestonePullInvalidNameSkippedLoudly(t *testing.T) {
	t.Parallel()
	pages := map[string]string{ghMSPath: `[` +
		`{"number":3,"title":"","state":"open","html_url":""},` +
		`{"number":4,"title":"ok","state":"open","html_url":"https://stub.example/m/4"}]`}
	h := newPullHarnessWithURL(t, ghDef, pages)
	h.setPull(t, "p1", "gh-main")
	sum, err := h.plane.RunMilestonePull(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(sum.Errors) != 1 || sum.Created != 1 {
		t.Fatalf("summary: %+v", sum)
	}
}

func TestRunMilestonePullSummaryReportShape(t *testing.T) {
	t.Parallel()
	s := &MilestonePullSummary{ProjectsConfigured: 1, TrackersPulled: 1, MilestonesSeen: 2,
		Created: 2, Errors: []string{"boom"}}
	r := s.Report()
	if r["created"] != int64(2) || r["errors"] == nil {
		t.Fatalf("report: %#v", r)
	}
	if _, has := r["errors"]; !has {
		t.Fatal("errors missing")
	}
	// Raw JSON smoke: the payload must serialize (the job row stores it).
	if _, err := json.Marshal(s.Report()); err != nil {
		t.Fatal(err)
	}
}

// Two remotes resolving to ONE local row (the merge case: alias "v1.0" →
// entity "1.0 Stable", the tracker still lists both names): the exact-name
// remote owns the row, the alias claimant is refused loudly, and the row
// does not flip-flop on later passes.
func TestRunMilestonePullAliasCollisionNoFlipFlop(t *testing.T) {
	t.Parallel()
	pages := map[string]string{ghMSPath: `[` +
		`{"number":1,"title":"v1.0","state":"closed","html_url":"https://stub.example/m/old","closed_at":"2026-02-11T09:30:00Z"},` +
		`{"number":2,"title":"1.0 Stable","state":"open","html_url":"https://stub.example/m/new"}]`}
	h := newPullHarnessWithURL(t, ghDef, pages)
	h.setPull(t, "p1", "gh-main")
	h.seedMilestone(t, "mst_ren1", "1.0 Stable", "tracker", "open", 0, 0)
	if _, err := h.d.Write.ExecContext(context.Background(), h.d.Rebind(
		`INSERT INTO milestone_aliases (project_id, milestone_id, name, created_at, created_by)
		 VALUES ('p1', 'mst_ren1', 'v1.0', 1, 'test')`)); err != nil {
		t.Fatal(err)
	}
	for pass := 1; pass <= 3; pass++ {
		sum, err := h.plane.RunMilestonePull(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if len(sum.Errors) != 1 || !strings.Contains(sum.Errors[0], "alias") {
			t.Fatalf("pass %d: the alias claimant must be refused loudly: %+v", pass, sum.Errors)
		}
		row, _ := h.row(t, "1.0 Stable")
		if row.status != "open" || row.trackerRef != "https://stub.example/m/new" || row.releasedAt != 0 {
			t.Fatalf("pass %d: row flip-flopped to the alias claimant: %+v", pass, row)
		}
		if pass > 1 && (sum.Updated != 0 || sum.Frozen != 0) {
			t.Fatalf("pass %d wrote: %+v", pass, sum)
		}
	}
}

// The 500-milestone ceiling is never silent: the pass says so in its error
// list (job row) and pulls exactly the ceiling.
func TestRunMilestonePullCeilingIsLoud(t *testing.T) {
	t.Parallel()
	h := newPullHarnessWithURL(t, ghDef, defaultGHPages())
	h.setPull(t, "p1", "gh-main")
	h.ts.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pg, _ := strconv.Atoi(r.URL.Query().Get("page"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(ghMilestonesPage((pg-1)*milestonePageSize, milestonePageSize, "open")))
	})
	sum, err := h.plane.RunMilestonePull(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if h.count(t) != milestonesTotalCap || sum.Created != milestonesTotalCap {
		t.Fatalf("count=%d created=%d, want %d", h.count(t), sum.Created, milestonesTotalCap)
	}
	if len(sum.Errors) != 1 || !strings.Contains(sum.Errors[0], "ceiling") {
		t.Fatalf("ceiling truncation must be reported: %+v", sum.Errors)
	}
}
