package tracker

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/netguard"
	"github.com/burgdev/testorama/internal/triage"
)

// planeHarness: migrated SQLite + triage service + store + plane + stub
// tracker, with Step-driven (synchronous) passes instead of loops.
type planeHarness struct {
	d      *db.DB
	tri    *triage.Service
	store  *Store
	plane  *Plane
	stub   *ghStub
	ts     *httptest.Server
	defect *triage.Defect
}

func newPlaneHarness(t *testing.T, stub *ghStub) *planeHarness {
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
	tri := triage.NewService(d, triage.DefaultSettings())
	ts := httptest.NewServer(stub.handler())
	t.Cleanup(ts.Close)
	store := NewStore(d, nil, nil) // API-managed layer only in these tests
	// The harness plane runs the OPERATOR-ALLOWLIST arm (fix-b4-musts
	// B4-02: the guard is always on; the loopback stubs these tests
	// dial are admitted exactly like an operator's on-prem Jira —
	// AllowPrivateHosts in the config plane). The default arm (refuses
	// the stubs) is pinned by TestPlaneDefaultRefusesPrivateDestinations.
	plane := NewPlane(d, tri, store, PlaneOptions{
		Vars:              func(context.Context) map[string]string { return map[string]string{"team": "core"} },
		BaseURL:           "https://testorama.example",
		AllowPrivateHosts: []string{"127.0.0.1"},
	})
	// API-managed github def pointing at the stub; webhook secret via env.
	t.Setenv("TESTORAMA_TRACKER_GH_MAIN_WEBHOOK_SECRET", "whsec_test")
	def, err := ParseBodyDef(map[string]any{
		"name": "gh-main", "type": "github", "base_url": ts.URL, "repo": "org/repo",
		"issue_title": "[{defect.category}] {defect.title} (team {var.team})",
		"timeout_ms":  2000, "rate_per_min": 6000,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.ReplaceAPI(ctx, "", []Def{def}, "test"); err != nil {
		t.Fatal(err)
	}
	// Seed a defect (state new — create_on=known must NOT fire yet).
	defect, err := tri.CreateDefect(ctx, "tester", "p1", "checkout broken", "product", "", nil, nil, "seed")
	if err != nil {
		t.Fatal(err)
	}
	return &planeHarness{d: d, tri: tri, store: store, plane: plane, stub: stub, ts: ts, defect: defect}
}

func (h *planeHarness) step(t *testing.T) {
	t.Helper()
	if err := h.plane.Step(context.Background()); err != nil {
		t.Fatalf("step: %v", err)
	}
}

func (h *planeHarness) jobsByState(t *testing.T, state string) int {
	t.Helper()
	jobs, err := h.plane.Jobs(context.Background(), "p1", "gh-main", state, 50)
	if err != nil {
		t.Fatal(err)
	}
	return len(jobs)
}

func (h *planeHarness) webhook(t *testing.T, delivery string, payload map[string]any, secret string) (bool, bool, error) {
	t.Helper()
	raw, err := jsonMarshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	return h.plane.HandleWebhook(context.Background(), "gh-main", sign(secret, raw), delivery, raw)
}

func (h *planeHarness) defectState(t *testing.T) string {
	t.Helper()
	d, _, _, _, _, err := h.tri.GetDefect(context.Background(), "p1", h.defect.ID)
	if err != nil {
		t.Fatal(err)
	}
	return d.State
}

func (h *planeHarness) triageNotes(t *testing.T) []string {
	t.Helper()
	rows, err := h.d.Read.QueryContext(context.Background(),
		`SELECT note FROM triage WHERE defect_id = ? AND actor = 'tracker:gh-main' ORDER BY created_at`,
		h.defect.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var n string
		_ = rows.Scan(&n)
		out = append(out, n)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// TestPlaneCreateOnTransitionAndClose: the OUT pipeline end-to-end —
// defect → known creates the issue (marker + templates), defect → fixed
// closes it; both idempotent under double Step.
func TestPlaneCreateOnTransitionAndClose(t *testing.T) {
	h := newPlaneHarness(t, newGHStub())

	// defect.created in state new: create_on=known not reached.
	h.step(t)
	if n := h.jobsByState(t, "done"); n != 0 {
		t.Fatalf("state-new defect must not file yet, %d done jobs", n)
	}

	// → known: issue filed with rendered title + marker body.
	if _, err := h.tri.Transition(context.Background(), "tester", "p1", h.defect.ID, triage.StateKnown, ""); err != nil {
		t.Fatal(err)
	}
	h.step(t)
	h.step(t) // second pass: idempotence (no duplicate issue)
	if n := h.jobsByState(t, "done"); n != 1 {
		t.Fatalf("want 1 done create job, got %d", n)
	}
	if len(h.stub.creates) != 1 {
		t.Fatalf("stub saw %d creates", len(h.stub.creates))
	}
	title := h.stub.creates[0]["title"].(string)
	if title != "[product] checkout broken (team core)" {
		t.Fatalf("rendered title: %s", title)
	}
	body := h.stub.creates[0]["body"].(string)
	if !strings.Contains(body, triage.MarkerPrefix+h.defect.ID+" -->") {
		t.Fatalf("marker missing from body: %s", body)
	}
	link, err := h.store.LinkByDefect(context.Background(), "gh-main", h.defect.ID)
	if err != nil || link == nil {
		t.Fatalf("link-back missing: %v %v", link, err)
	}
	if link.IssueKey != "42" || !strings.Contains(link.IssueURL, "stub.example") {
		t.Fatalf("link-back: %+v", link)
	}

	// → fixed: close op lands on the stub (exactly once under double Step).
	if _, err := h.tri.Transition(context.Background(), "tester", "p1", h.defect.ID, triage.StateFixed, "fix shipped"); err != nil {
		t.Fatal(err)
	}
	h.step(t)
	h.step(t)
	if h.stub.states["42"] != "closed" {
		t.Fatalf("issue not closed: %v", h.stub.states)
	}
	if n := h.jobsByState(t, "done"); n != 2 {
		t.Fatalf("want 2 done jobs (create+close), got %d", n)
	}
}

// TestPlaneWebhookIn: comment → defect note; closed → defect fixed via the
// state map; both replay-safe.
func TestPlaneWebhookIn(t *testing.T) {
	h := newPlaneHarness(t, newGHStub())
	if _, err := h.tri.Transition(context.Background(), "tester", "p1", h.defect.ID, triage.StateKnown, ""); err != nil {
		t.Fatal(err)
	}
	h.step(t) // create + map the issue

	applied, dup, err := h.webhook(t, "d-1", map[string]any{
		"action": "created", "issue": map[string]any{"number": 42, "state": "open"},
		"comment": map[string]any{"body": "looks like the cache"},
	}, "whsec_test")
	if err != nil || !applied || dup {
		t.Fatalf("comment webhook: applied=%v dup=%v err=%v", applied, dup, err)
	}
	notes := h.triageNotes(t)
	if len(notes) != 1 || !strings.Contains(notes[0], "looks like the cache") {
		t.Fatalf("note: %v", notes)
	}

	// Replay the same delivery: acknowledged, nothing applied.
	applied, dup, err = h.webhook(t, "d-1", map[string]any{
		"action": "created", "issue": map[string]any{"number": 42, "state": "open"},
		"comment": map[string]any{"body": "looks like the cache"},
	}, "whsec_test")
	if err != nil || applied || !dup {
		t.Fatalf("replay: applied=%v dup=%v err=%v", applied, dup, err)
	}
	if got := len(h.triageNotes(t)); got != 1 {
		t.Fatalf("replay doubled notes: %d", got)
	}

	// Issue closed → defect fixed (default state map).
	if _, _, err := h.webhook(t, "d-2", map[string]any{
		"action": "closed", "issue": map[string]any{"number": 42, "state": "closed"},
	}, "whsec_test"); err != nil {
		t.Fatal(err)
	}
	if s := h.defectState(t); s != triage.StateFixed {
		t.Fatalf("defect after issue close: %s", s)
	}
	// Replay the close: stays fixed, no error.
	if _, dup, err := h.webhook(t, "d-2", map[string]any{
		"action": "closed", "issue": map[string]any{"number": 42, "state": "closed"},
	}, "whsec_test"); err != nil || !dup {
		t.Fatalf("close replay: dup=%v err=%v", dup, err)
	}
	if s := h.defectState(t); s != triage.StateFixed {
		t.Fatalf("replay moved defect: %s", s)
	}

	// Unsigned / wrong-secret webhooks refuse with 401.
	_, _, err = h.plane.HandleWebhook(context.Background(), "gh-main", "", "d-3", []byte(`{}`))
	if err == nil || !strings.Contains(err.Error(), "signature") {
		t.Fatalf("unsigned webhook: %v", err)
	}
	apiErr := &ingest.APIError{}
	if ok := errors.As(err, &apiErr); !ok || apiErr.Status != 401 { // the plane answers the typed error bare
		t.Fatalf("unsigned webhook must be a 401 APIError, got %v", err)
	}
}

// TestPlaneWebhookMarkerMatching: an issue a human filed through a prefill
// link (marker in body, no mapping yet) is adopted on first webhook.
func TestPlaneWebhookMarkerMatching(t *testing.T) {
	h := newPlaneHarness(t, newGHStub())
	// Known first: the machine has no new→fixed edge, and the marker path
	// must respect it like any other transition source.
	if _, err := h.tri.Transition(context.Background(), "tester", "p1", h.defect.ID, triage.StateKnown, ""); err != nil {
		t.Fatal(err)
	}
	body := "human-filed issue\n" + triage.MarkerPrefix + h.defect.ID + " -->"
	_, _, err := h.webhook(t, "d-9", map[string]any{
		"action": "closed",
		"issue":  map[string]any{"number": 77, "state": "closed", "body": body},
	}, "whsec_test")
	if err != nil {
		t.Fatal(err)
	}
	if s := h.defectState(t); s != triage.StateFixed {
		t.Fatalf("marker-matched close should fix the defect: %s", s)
	}
	link, err := h.store.LinkByIssue(context.Background(), "gh-main", "77")
	if err != nil || link == nil {
		t.Fatalf("mapping adopted: %v %v", link, err)
	}

	// No marker + no mapping → not ours, no error.
	applied, _, err := h.webhook(t, "d-10", map[string]any{
		"action": "closed", "issue": map[string]any{"number": 88, "state": "closed", "body": "unrelated"},
	}, "whsec_test")
	if err != nil || applied {
		t.Fatalf("foreign issue: applied=%v err=%v", applied, err)
	}
}

// TestPlaneFailureVisibility: a down tracker fails the JOB, never triage.
func TestPlaneFailureVisibility(t *testing.T) {
	stub := newGHStub()
	stub.failWith = 500
	h := newPlaneHarness(t, stub)
	if _, err := h.tri.Transition(context.Background(), "tester", "p1", h.defect.ID, triage.StateKnown, ""); err != nil {
		t.Fatal(err)
	}
	h.step(t)
	if n := h.jobsByState(t, "failed"); n != 1 {
		t.Fatalf("want 1 failed job, got %d", n)
	}
	jobs, _ := h.plane.Jobs(context.Background(), "p1", "gh-main", "failed", 10)
	if !strings.Contains(jobs[0].LastError, "HTTP 500") {
		t.Fatalf("last_error: %s", jobs[0].LastError)
	}
	// Triage itself is unaffected by the tracker outage.
	if _, err := h.tri.Transition(context.Background(), "tester", "p1", h.defect.ID, triage.StateFixed, ""); err != nil {
		t.Fatalf("triage must not be blocked by tracker failures: %v", err)
	}
	if s := h.defectState(t); s != triage.StateFixed {
		t.Fatalf("state: %s", s)
	}
	// The stub recovering lets a retried job through (backoff is short at
	// attempt 1: 500ms — wait it out, then Step).
	stub.failWith = 0
	time.Sleep(1100 * time.Millisecond) // attempt-1 backoff: 500ms << 1
	h.step(t)
	if n := h.jobsByState(t, "done"); n < 1 {
		t.Fatalf("recovered create should complete: %d done", n)
	}
}

// TestPlaneCommentOnOtherTransitions: a transition without a close mapping
// comments on the linked issue instead (re-open note).
func TestPlaneCommentOnOtherTransitions(t *testing.T) {
	h := newPlaneHarness(t, newGHStub())
	_, _ = h.tri.Transition(context.Background(), "tester", "p1", h.defect.ID, triage.StateKnown, "")
	h.step(t) // create
	_, _ = h.tri.Transition(context.Background(), "tester", "p1", h.defect.ID, triage.StateFixed, "")
	h.step(t) // close (close_map)
	h.step(t)
	if h.stub.comments["42"] != nil {
		t.Fatalf("close must not comment: %v", h.stub.comments)
	}
	// fixed → known (reopen): no close mapping for known → comment.
	_, _ = h.tri.Transition(context.Background(), "tester", "p1", h.defect.ID, triage.StateKnown, "reopened")
	h.step(t)
	h.step(t)
	if len(h.stub.comments["42"]) != 1 || !strings.Contains(h.stub.comments["42"][0], "known") {
		t.Fatalf("reopen comment: %v", h.stub.comments)
	}
}

// TestPlaneRateLimitedDef: pacing rides the def (sanity: two ops span the
// interval).
func TestPlaneRateLimitedDef(t *testing.T) {
	h := newPlaneHarness(t, newGHStub())
	def, ok := h.store.Def(context.Background(), "", "gh-main")
	if !ok {
		t.Fatal("def")
	}
	c := NewClient(*def, netguard.Options{AllowHosts: []string{"127.0.0.1"}})
	start := time.Now()
	ctx := context.Background()
	if _, _, err := c.CreateIssue(ctx, "a", "b", nil); err != nil {
		t.Fatal(err)
	}
	if err := c.Comment(ctx, "42", "x"); err != nil {
		t.Fatal(err)
	}
	if time.Since(start) < 8*time.Millisecond {
		t.Fatal("pacing")
	}
}

// --- review fixes: client cache, retention, error classification, webhook reprocessing ---

// TestPlaneClientCachePacing: consecutive jobs on one tracker share the
// outbound lane, so rate_per_min pacing spans JOBS — two HTTP calls in one
// worker pass must sit at least one interval apart (rate 6000/min = 10 ms;
// a fresh client per job — the bug — paced nothing).
func TestPlaneClientCachePacing(t *testing.T) {
	stub := newGHStub()
	h := newPlaneHarness(t, stub)
	if _, err := h.tri.Transition(context.Background(), "tester", "p1", h.defect.ID, triage.StateKnown, ""); err != nil {
		t.Fatal(err)
	}
	h.step(t) // create runs (hit 1)
	// Enqueue two ops before one pass: fixed closes (hit 2), fixed→known
	// comments (hit 3) — back-to-back through the cached lane.
	if _, err := h.tri.Transition(context.Background(), "tester", "p1", h.defect.ID, triage.StateFixed, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := h.tri.Transition(context.Background(), "tester", "p1", h.defect.ID, triage.StateKnown, "reopened"); err != nil {
		t.Fatal(err)
	}
	h.step(t)
	hits := stub.lastHits(2)
	if len(hits) != 2 {
		t.Fatalf("want 2 in-pass calls, got %d hits", len(hits))
	}
	if d := hits[1].Sub(hits[0]); d < 8*time.Millisecond {
		t.Fatalf("in-pass calls must be paced (≥8ms), got %s", d)
	}
}

// TestPlaneClientCacheInvalidatedOnDefChange: the lane is reused while the
// def's client-shaping fingerprint holds, rebuilt when it changes (token
// rotation), and kept across template-only edits (no pacing reset).
func TestPlaneClientCacheInvalidatedOnDefChange(t *testing.T) {
	h := newPlaneHarness(t, newGHStub())
	ctx := context.Background()
	def1, ok := h.store.Def(ctx, "", "gh-main")
	if !ok {
		t.Fatal("def")
	}
	c1 := h.plane.clientFor(def1)
	if c1b := h.plane.clientFor(def1); c1b != c1 {
		t.Fatal("same def must reuse the lane")
	}
	// Token rotation (env beats the file layer) rebuilds the lane.
	// fix-b4-23: the env token needs the operator's host declaration to
	// bind at the loopback stub (an API-layer def at an undeclared host
	// resolves no token at all).
	stubHost := BaseHost(h.ts.URL)
	t.Setenv("TESTORAMA_TRACKER_GH_MAIN_TOKEN", "ghp_rotated")
	t.Setenv("TESTORAMA_TRACKER_GH_MAIN_HOST", stubHost)
	def2, _ := h.store.Def(ctx, "", "gh-main")
	c2 := h.plane.clientFor(def2)
	if c2 == c1 {
		t.Fatal("client-shaping def change must rebuild the lane")
	}
	// A template-only edit keeps the lane (pacing state survives).
	edited, err := ParseBodyDef(map[string]any{
		"name": "gh-main", "type": "github", "base_url": h.ts.URL, "repo": "org/repo",
		"issue_title": "[{defect.category}] {defect.title} (edited)",
		"timeout_ms":  2000, "rate_per_min": 6000,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := h.store.ReplaceAPI(ctx, "", []Def{edited}, "test"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TESTORAMA_TRACKER_GH_MAIN_TOKEN", "ghp_rotated")
	t.Setenv("TESTORAMA_TRACKER_GH_MAIN_HOST", stubHost)
	def3, _ := h.store.Def(ctx, "", "gh-main")
	if c3 := h.plane.clientFor(def3); c3 != c2 {
		t.Fatal("template-only edit must keep the lane")
	}
}

// TestPlaneRetentionSweep: done jobs older than 7d and webhook dedupe rows
// older than 30d are pruned; pending/failed jobs and recent rows stay.
func TestPlaneRetentionSweep(t *testing.T) {
	h := newPlaneHarness(t, newGHStub())
	ctx := context.Background()
	now := nowMillis()
	oldJob := now - (8 * 24 * time.Hour).Milliseconds()
	oldEvent := now - (31 * 24 * time.Hour).Milliseconds()
	ins := func(id, state string, updated int64) {
		t.Helper()
		if _, err := h.d.Write.ExecContext(ctx, h.d.Rebind(
			`INSERT INTO tracker_jobs (id, project_id, tracker, defect_id, op, payload, state, attempts,
			       dedupe_key, created_at, updated_at, done_at)
			 VALUES (?, 'p1', 'gh-main', '', 'comment', '{}', ?, 0, '', ?, ?, ?)`),
			id, state, updated, updated, updated); err != nil {
			t.Fatal(err)
		}
	}
	ins("j-done-old", "done", oldJob)
	ins("j-done-new", "done", now)
	ins("j-pending-old", "pending", oldJob)
	ins("j-failed-old", "failed", oldJob)
	for _, e := range []struct {
		id string
		at int64
	}{
		{"ev-old", oldEvent}, {"ev-new", now},
	} {
		if _, err := h.d.Write.ExecContext(ctx,
			`INSERT INTO tracker_webhook_events (tracker, event_id, received_at) VALUES ('gh-main', ?, ?)`,
			e.id, e.at); err != nil {
			t.Fatal(err)
		}
	}
	if err := h.plane.Sweep(ctx); err != nil {
		t.Fatal(err)
	}
	count := func(query string, args ...any) int {
		t.Helper()
		var n int
		if err := h.d.Read.QueryRowContext(ctx, h.d.Rebind(query), args...).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if n := count(`SELECT COUNT(*) FROM tracker_jobs WHERE id = 'j-done-old'`); n != 0 {
		t.Fatal("old done job must be swept")
	}
	if n := count(`SELECT COUNT(*) FROM tracker_jobs WHERE id IN ('j-done-new','j-pending-old','j-failed-old')`); n != 3 {
		t.Fatalf("recent done + non-done jobs must stay, got %d", n)
	}
	if n := count(`SELECT COUNT(*) FROM tracker_webhook_events WHERE event_id = 'ev-old'`); n != 0 {
		t.Fatal("old webhook event must be swept")
	}
	if n := count(`SELECT COUNT(*) FROM tracker_webhook_events WHERE event_id = 'ev-new'`); n != 1 {
		t.Fatal("recent webhook event must stay")
	}
}

// TestPlaneTerminalErrorsPark: a 4xx (except 408/429) is deterministic —
// the job parks on the FIRST attempt with the status in last_error and
// never re-claims, even with the backoff window forced open.
func TestPlaneTerminalErrorsPark(t *testing.T) {
	for _, status := range []int{401, 404} {
		t.Run(fmt.Sprintf("%d", status), func(t *testing.T) {
			stub := newGHStub()
			stub.failWith = status
			h := newPlaneHarness(t, stub)
			if _, err := h.tri.Transition(context.Background(), "tester", "p1", h.defect.ID, triage.StateKnown, ""); err != nil {
				t.Fatal(err)
			}
			h.step(t)
			jobs, err := h.plane.Jobs(context.Background(), "p1", "gh-main", "failed", 10)
			if err != nil || len(jobs) != 1 {
				t.Fatalf("want 1 failed job: %v %v", jobs, err)
			}
			j := jobs[0]
			if !strings.Contains(j.LastError, fmt.Sprintf("HTTP %d", status)) {
				t.Fatalf("last_error must carry the status: %s", j.LastError)
			}
			// Parked on the FIRST call: exactly one tracker hit so far.
			if n := stub.hitCount(); n != 1 {
				t.Fatalf("park must cost one call, saw %d hits", n)
			}
			// Force the backoff window open: a parked job must never re-claim
			// (attempts pinned at the cap — the stub hit count is the proof).
			if _, err := h.d.Write.ExecContext(context.Background(), h.d.Rebind(
				`UPDATE tracker_jobs SET updated_at = 0 WHERE id = ?`), j.ID); err != nil {
				t.Fatal(err)
			}
			h.step(t)
			jobs, _ = h.plane.Jobs(context.Background(), "p1", "gh-main", "failed", 10)
			if len(jobs) != 1 || jobs[0].ID != j.ID {
				t.Fatalf("parked job must stay failed: %+v", jobs)
			}
			if n := stub.hitCount(); n != 1 {
				t.Fatalf("parked job must never retry: %d hits", n)
			}
		})
	}
}

// TestPlaneTransientErrorsRetry: 5xx, 429 and 408 burn attempts (backoff
// window forced open) and complete once the tracker recovers.
func TestPlaneTransientErrorsRetry(t *testing.T) {
	for _, status := range []int{500, 429, 408} {
		t.Run(fmt.Sprintf("%d", status), func(t *testing.T) {
			stub := newGHStub()
			stub.failWith = status
			h := newPlaneHarness(t, stub)
			if _, err := h.tri.Transition(context.Background(), "tester", "p1", h.defect.ID, triage.StateKnown, ""); err != nil {
				t.Fatal(err)
			}
			h.step(t)
			jobs, _ := h.plane.Jobs(context.Background(), "p1", "gh-main", "failed", 10)
			if len(jobs) != 1 || jobs[0].Attempts != 1 {
				t.Fatalf("first attempt fails: %+v", jobs)
			}
			if !strings.Contains(jobs[0].LastError, fmt.Sprintf("HTTP %d", status)) {
				t.Fatalf("last_error: %s", jobs[0].LastError)
			}
			// Retry despite backoff: transient errors must keep burning
			// attempts (parked ones do not — see TestPlaneTerminalErrorsPark).
			if _, err := h.d.Write.ExecContext(context.Background(), h.d.Rebind(
				`UPDATE tracker_jobs SET updated_at = 0 WHERE id = ?`), jobs[0].ID); err != nil {
				t.Fatal(err)
			}
			h.step(t)
			jobs, _ = h.plane.Jobs(context.Background(), "p1", "gh-main", "failed", 10)
			if len(jobs) != 1 || jobs[0].Attempts != 2 {
				t.Fatalf("transient error must retry (attempts=2): %+v", jobs)
			}
			// Recovery completes the job.
			stub.mu.Lock()
			stub.failWith = 0
			stub.mu.Unlock()
			if _, err := h.d.Write.ExecContext(context.Background(), h.d.Rebind(
				`UPDATE tracker_jobs SET updated_at = 0 WHERE id = ?`), jobs[0].ID); err != nil {
				t.Fatal(err)
			}
			h.step(t)
			if n := h.jobsByState(t, "done"); n != 1 {
				t.Fatalf("recovered job must complete: %d done", n)
			}
		})
	}
}

// TestPlaneWebhookApplyFailureReprocesses: an apply that fails mid-way is
// NOT marked seen — the tracker's retry re-processes it; only a successful
// apply records the dedupe row (at-least-once IN).
func TestPlaneWebhookApplyFailureReprocesses(t *testing.T) {
	h := newPlaneHarness(t, newGHStub())
	if _, err := h.tri.Transition(context.Background(), "tester", "p1", h.defect.ID, triage.StateKnown, ""); err != nil {
		t.Fatal(err)
	}
	h.step(t) // create + map issue 42

	// Poison the apply lane: the triage-note insert (defectNote) aborts.
	if _, err := h.d.Write.ExecContext(context.Background(),
		`CREATE TRIGGER triage_note_boom BEFORE INSERT ON triage
		 BEGIN SELECT RAISE(ABORT, 'apply boom'); END`); err != nil {
		t.Fatal(err)
	}
	dropBoom := func() {
		if _, err := h.d.Write.ExecContext(context.Background(),
			`DROP TRIGGER IF EXISTS triage_note_boom`); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(dropBoom)

	payload := map[string]any{
		"action":  "created",
		"issue":   map[string]any{"number": 42, "state": "open"},
		"comment": map[string]any{"body": "first try fails"},
	}
	if _, _, err := h.webhook(t, "d-boom", payload, "whsec_test"); err == nil {
		t.Fatal("apply must fail under the poisoned insert")
	}

	// The transient failure healed: the retry re-processes (not duplicate).
	dropBoom()
	applied, dup, err := h.webhook(t, "d-boom", payload, "whsec_test")
	if err != nil || !applied || dup {
		t.Fatalf("retry after failure: applied=%v dup=%v err=%v", applied, dup, err)
	}
	if notes := h.triageNotes(t); len(notes) != 1 || !strings.Contains(notes[0], "first try fails") {
		t.Fatalf("note: %v", notes)
	}
	// Now seen: the same delivery dedupes.
	_, dup, err = h.webhook(t, "d-boom", payload, "whsec_test")
	if err != nil || !dup {
		t.Fatalf("post-apply replay must dedupe: dup=%v err=%v", dup, err)
	}
	if notes := h.triageNotes(t); len(notes) != 1 {
		t.Fatalf("replay doubled notes: %v", notes)
	}
}

// TestPlaneMarkerNotHijackable: a forged marker naming a DIFFERENT defect
// (embedded in untrusted text) neither suppresses the authoritative append
// nor redirects webhook adoption — the last marker wins.
func TestPlaneMarkerNotHijackable(t *testing.T) {
	h := newPlaneHarness(t, newGHStub())
	ctx := context.Background()
	// A second defect the forged marker will name.
	decoy, err := h.tri.CreateDefect(ctx, "tester", "p1", "decoy defect", "product", "", nil, nil, "seed")
	if err != nil {
		t.Fatal(err)
	}
	// Render: the defect's own title carries the forged marker.
	forged := &DefectRef{ID: h.defect.ID, ProjectID: "p1", Title: "boom " + triage.MarkerPrefix + decoy.ID + " --> tail", Category: "product"}
	def, ok := h.store.Def(ctx, "", "gh-main")
	if !ok {
		t.Fatal("def")
	}
	_, body, _, rerr := RenderIssue(def, forged, nil, nil, "")
	if rerr != nil {
		t.Fatal(rerr)
	}
	if !strings.Contains(body, triage.MarkerPrefix+h.defect.ID+" -->") {
		t.Fatalf("exact marker must be appended despite the forged one: %s", body)
	}
	if got := DefectFromMarker(body); got != h.defect.ID {
		t.Fatalf("adoption must resolve to the real defect, got %q", got)
	}

	// Webhook-level: a human-filed issue quoting the forged marker plus the
	// real one adopts the REAL defect; the decoy is untouched.
	if _, terr := h.tri.Transition(ctx, "tester", "p1", h.defect.ID, triage.StateKnown, ""); terr != nil {
		t.Fatal(terr)
	}
	issueBody := "human issue quoting " + triage.MarkerPrefix + decoy.ID + " --> in text\n" +
		triage.MarkerPrefix + h.defect.ID + " -->"
	if _, _, werr := h.webhook(t, "d-hijack", map[string]any{
		"action": "closed",
		"issue":  map[string]any{"number": 79, "state": "closed", "body": issueBody},
	}, "whsec_test"); werr != nil {
		t.Fatal(werr)
	}
	if s := h.defectState(t); s != triage.StateFixed {
		t.Fatalf("real defect must be adopted+fixed: %s", s)
	}
	decoyState := func() string {
		d, _, _, _, _, gerr := h.tri.GetDefect(ctx, "p1", decoy.ID)
		if gerr != nil {
			t.Fatal(gerr)
		}
		return d.State
	}()
	if decoyState != triage.StateNew {
		t.Fatalf("decoy defect must be untouched, state=%s", decoyState)
	}
	link, lerr := h.store.LinkByIssue(ctx, "gh-main", "79")
	if lerr != nil || link == nil || link.DefectID != h.defect.ID {
		t.Fatalf("mapping must adopt the real defect: %v %v", link, lerr)
	}
}

// TestPlaneDefaultRefusesPrivateDestinations (fix-b4-musts B4-02, the
// flipped law): the DEFAULT plane (no allowlist) guards every lane it
// hands out — a def whose base_url points at a loopback stub fails the
// job with the netguard refusal visible in last_error (naming the
// operator allowlist key) and the stub sees ZERO requests. The
// allowlisted arm (the same harness runs it everywhere else in this
// file) is the on-prem Jira shape.
func TestPlaneDefaultRefusesPrivateDestinations(t *testing.T) {
	stub := newGHStub()
	ts := httptest.NewServer(stub.handler())
	t.Cleanup(ts.Close)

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
	tri := triage.NewService(d, triage.DefaultSettings())
	store := NewStore(d, nil, nil)
	plane := NewPlane(d, tri, store, PlaneOptions{}) // default arm: no allowlist
	def, err := ParseBodyDef(map[string]any{
		"name": "gh-main", "type": "github", "base_url": ts.URL, "repo": "org/repo",
		"timeout_ms": 2000, "rate_per_min": 6000,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.ReplaceAPI(ctx, "", []Def{def}, "test"); err != nil {
		t.Fatal(err)
	}
	defect, err := tri.CreateDefect(ctx, "tester", "p1", "checkout broken", "product", "", nil, nil, "seed")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tri.Transition(ctx, "tester", "p1", defect.ID, triage.StateKnown, ""); err != nil {
		t.Fatal(err)
	}
	if err := plane.Step(ctx); err != nil {
		t.Fatalf("step: %v", err)
	}
	jobs, err := plane.Jobs(ctx, "p1", "gh-main", "failed", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 1 {
		t.Fatalf("want 1 failed job, got %d", len(jobs))
	}
	if !strings.Contains(jobs[0].LastError, "netguard") || !strings.Contains(jobs[0].LastError, "private") {
		t.Fatalf("last_error must carry the netguard private refusal: %q", jobs[0].LastError)
	}
	if n := stub.hitCount(); n != 0 {
		t.Fatalf("guarded plane reached the stub %d times — no connection may escape the guard", n)
	}
	// The failure is not a terminal 4xx: the job stays retryable so an
	// operator adding the host to [trackers] allow_private_hosts (or
	// fixing base_url) recovers it.
	if jobs[0].Attempts > maxAttempts {
		t.Fatalf("refusal must not park the job: attempts=%d", jobs[0].Attempts)
	}
}

// countingHandler counts records (mutex-shared) — the closed-DB test
// only needs totals, not formatting.
type countingHandler struct {
	mu *sync.Mutex
	n  *int64
}

func (c countingHandler) Enabled(context.Context, slog.Level) bool { return true }
func (c countingHandler) Handle(_ context.Context, _ slog.Record) error {
	c.mu.Lock()
	*c.n++
	c.mu.Unlock()
	return nil
}
func (c countingHandler) WithAttrs([]slog.Attr) slog.Handler { return c }
func (c countingHandler) WithGroup(string) slog.Handler      { return c }

// TestPlaneLoopStopsOnClosedDB (add-review-hygiene task 1): tests close
// DBs under running servers; the loops used to retry every poll forever,
// spamming "sql: database is closed" (~300k lines per full suite and
// battery-killing log churn). Now a closed pool is terminal: each loop
// stops — one Error line — and stays silent.
func TestPlaneLoopStopsOnClosedDB(t *testing.T) {
	h := newPlaneHarness(t, newGHStub())
	var mu sync.Mutex
	var lines int64
	lg := slog.New(countingHandler{mu: &mu, n: &lines})
	p := NewPlane(h.d, h.tri, h.store, PlaneOptions{Poll: 10 * time.Millisecond})
	p.log = lg
	p.Start(context.Background())
	_ = h.d.Close()
	deadline := time.Now().Add(5 * time.Second)
	for !p.loopsStopped() {
		if time.Now().After(deadline) {
			t.Fatal("tracker plane did not stop after the DB closed")
		}
		time.Sleep(5 * time.Millisecond)
	}
	// Give the sibling loop a wide window to land its own final line,
	// then require silence: no pass may run after the stop.
	time.Sleep(300 * time.Millisecond)
	mu.Lock()
	base := lines
	mu.Unlock()
	time.Sleep(300 * time.Millisecond)
	mu.Lock()
	after := lines
	mu.Unlock()
	if after != base {
		t.Fatalf("plane kept logging after stop: %d -> %d lines", base, after)
	}
	if after > 10 {
		t.Fatalf("closed-DB chatter must be bounded (2 stop lines + margin), got %d lines", after)
	}
}

// TestClosedDBDetect: the sentinel is database/sql's unexported
// errDBClosed, so detection matches the message — and must not swallow
// other "closed" errors (connection-level, driver-level).
func TestClosedDBDetect(t *testing.T) {
	if !closedDB(errors.New("sql: database is closed")) {
		t.Fatal("closed-pool sentinel must match")
	}
	for _, err := range []error{
		nil,
		context.Canceled,
		errors.New("sql: connection is already closed"),
		errors.New("disk I/O error"),
	} {
		if closedDB(err) {
			t.Fatalf("must not match %v", err)
		}
	}
}

// TestLoopStatesArePerLoop (review fix round): the failure bookkeeping is
// PER-LOOP — a succeeding sibling's clearErrs must never reset a failing
// loop's streak (the shared counter let a half-dead plane retry forever
// without reaching the cap). Two independent states: one streaks to the
// stop while the other's clears leave it untouched.
func TestLoopStatesArePerLoop(t *testing.T) {
	failing, healthy := &loopState{}, &loopState{}
	lg := slog.New(slog.NewTextHandler(io.Discard, nil))
	err := errors.New("transient")
	for i := 0; i < errStreakStop; i++ {
		failing.noteErr(err, lg)
		healthy.clearErrs() // the sibling's success must not touch `failing`
	}
	if !failing.isStopped() {
		t.Fatalf("failing loop did not reach the streak cap after %d consecutive errors — a sibling reset it", errStreakStop)
	}
	if healthy.isStopped() {
		t.Fatal("healthy loop stopped without any failure")
	}
	// And the streak count feeds its own backoff, not the sibling's.
	if healthy.count() != 0 || failing.count() != errStreakStop {
		t.Fatalf("streaks: healthy=%d failing=%d, want 0/%d", healthy.count(), failing.count(), errStreakStop)
	}
}

// msPrefixOf decodes the 48-bit millisecond prefix of a 32-hex time-ordered
// id (the ids package's event-id format); -1 when the prefix is not hex.
func msPrefixOf(id string) int64 {
	ms, err := strconv.ParseInt(id[:12], 16, 64)
	if err != nil {
		return -1
	}
	return ms
}

// TestPlaneWebhookNoteEventIdTimeOrdered (fix-outbox-random-id-strand, P3):
// the inbound webhook's defect.updated note carries a TIME-ORDERED outbox
// id — the notify router tails the outbox by id behind the last routed id,
// so a random id would strand the note or poison the cursor; the note must
// also sort above every outbox row written before it.
func TestPlaneWebhookNoteEventIdTimeOrdered(t *testing.T) {
	h := newPlaneHarness(t, newGHStub())
	if _, err := h.tri.Transition(context.Background(), "tester", "p1", h.defect.ID, triage.StateKnown, ""); err != nil {
		t.Fatal(err)
	}
	h.step(t) // create + map the issue
	var maxBefore string
	if err := h.d.Read.QueryRowContext(context.Background(),
		`SELECT COALESCE(MAX(id), '') FROM event_outbox`).Scan(&maxBefore); err != nil {
		t.Fatal(err)
	}
	before := time.Now().Add(-time.Minute).UnixMilli()
	applied, dup, err := h.webhook(t, "d-note-id", map[string]any{
		"action": "created", "issue": map[string]any{"number": 42, "state": "open"},
		"comment": map[string]any{"body": "a note on the cache"},
	}, "whsec_test")
	if err != nil || !applied || dup {
		t.Fatalf("comment webhook: applied=%v dup=%v err=%v", applied, dup, err)
	}
	after := time.Now().Add(time.Minute).UnixMilli()
	var id string
	if err := h.d.Read.QueryRowContext(context.Background(),
		`SELECT id FROM event_outbox WHERE event_type = 'defect.updated'`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if len(id) != 32 || strings.ToLower(id) != id {
		t.Fatalf("note id %q is not 32 lower-case hex chars", id)
	}
	if ms := msPrefixOf(id); ms < before || ms > after {
		t.Fatalf("note id %q: prefix is not the delivery's millisecond (ms=%d, want [%d, %d])", id, ms, before, after)
	}
	if maxBefore != "" && id <= maxBefore {
		t.Fatalf("note id %q sorts at or below an outbox row minted before it (%q)", id, maxBefore)
	}
}
