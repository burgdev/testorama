// Integration tests for the upload lease (openspec add-upload-lease):
// the uploader handshake's endpoint shapes, the wire's derived
// uploading flag, and the proposal's adversarial regression pair —
// (1) a lease refreshed longer than every batch-derived timeout keeps
// the run live and uploading (no implicit finish, no timeout finish),
// (2) a killed uploader lapses to an honest timeout finish inside the
// grace window. Against the real server + SQLite.
//
// THE WALL-CLOCK LAW (openspec fix-server-red-set-2, R5): none of these
// tests holds a wall-clock window the battery's load can outlive. They
// boot on sturdyLiveOpts (it_live_test.go: a 10 s finisher timeout), the
// quiet periods are DATA — ageRunActivity moves the finisher's activity
// legs past the timeout instead of a clock running a timeout out — and
// every lapse is the finisher's own sweep, polled until the state is
// lawful.
package server_test

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

// activityAging is how far ageRunActivity moves the finisher's legs: well
// past sturdyLiveOpts' timeout, so an aged run IS stale to the finisher.
const activityAging = 60 * time.Second

// ageRunActivity moves the finisher's last-activity legs for one run d
// into the past, together: the run's created_at, its upload batches
// (created_at and completed_at), the heartbeat property's num_value (the
// source = 'heartbeat' row) and lease_refreshed_at — the four terms of
// stalePredSQLite (internal/live/finisher.go), so staleness is written
// on data and no test waits a timeout out. A leg named in keepFresh
// ("lease" or "heartbeat") is left where it is: that leg alone then
// carries the run (the adversarial pair's point (1), the heartbeat's
// live leg). A lapse leg keeps nothing: every leg aged, the finisher's
// next sweep finishes the run. A fifth leg added to the predicate would
// outlive this aging and red the lapse legs.
func ageRunActivity(t *testing.T, e *env, id string, d time.Duration, keepFresh ...string) {
	t.Helper()
	ms := d.Milliseconds()
	keep := map[string]bool{}
	for _, k := range keepFresh {
		keep[k] = true
	}
	exec := func(q string, args ...any) int64 {
		t.Helper()
		res, err := e.dbh.Write.Exec(q, args...)
		if err != nil {
			t.Fatalf("age the activity of %s: %v", id, err)
		}
		n, _ := res.RowsAffected()
		return n
	}
	var n int64
	if keep["lease"] {
		n = exec(`UPDATE testruns SET created_at = created_at - ? WHERE id = ?`, ms, id)
	} else {
		n = exec(`UPDATE testruns SET created_at = created_at - ?, lease_refreshed_at = CASE WHEN lease_refreshed_at IS NULL THEN NULL ELSE lease_refreshed_at - ? END WHERE id = ?`, ms, ms, id)
	}
	if n != 1 {
		t.Fatalf("age the activity of %s: %d testruns rows, want 1", id, n)
	}
	exec(`UPDATE upload_batches SET created_at = created_at - ?, completed_at = CASE WHEN completed_at IS NULL THEN NULL ELSE completed_at - ? END WHERE testrun_id = ?`, ms, ms, id)
	if !keep["heartbeat"] {
		exec(`UPDATE testrun_properties SET num_value = num_value - ? WHERE testrun_id = ? AND key = '_heartbeat_at' AND source = 'heartbeat'`, ms, id)
	}
}

// heartbeatStamp reads the stored _heartbeat_at: the heartbeat-SOURCED
// row's numeric projection, the finisher's own leg.
func heartbeatStamp(t *testing.T, e *env, id string) int64 {
	t.Helper()
	// num_value is REAL on SQLite (the driver answers a float64): the
	// millisecond stamp is exact in a float64's 53 bits.
	var at float64
	if err := e.dbh.Read.QueryRow(
		`SELECT MAX(num_value) FROM testrun_properties WHERE testrun_id = ? AND key = '_heartbeat_at' AND source = 'heartbeat'`, id).Scan(&at); err != nil {
		t.Fatalf("read the stored heartbeat of %s: %v", id, err)
	}
	return int64(at)
}

// leaseStamp reads the stored lease stamp: lease_refreshed_at, the column the
// finisher's lease leg (stalePredSQLite) and the wire's warmth window read — the
// one a refresh must move (the review's F2: the heartbeat stamp's twin). No open
// lease scans NULL, which is a failure of the read's own precondition.
func leaseStamp(t *testing.T, e *env, id string) int64 {
	t.Helper()
	var at int64
	if err := e.dbh.Read.QueryRow(
		`SELECT lease_refreshed_at FROM testruns WHERE id = ?`, id).Scan(&at); err != nil {
		t.Fatalf("read the stored lease stamp of %s: %v", id, err)
	}
	return at
}

// postLease POSTs the lease endpoint once.
func postLease(t *testing.T, e *env, project, id string) (int, map[string]any) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodPost,
		e.ts.URL+"/api/v1/projects/"+project+"/testruns/"+id+"/upload-lease", nil)
	resp, body := e.do(t, req)
	return resp.StatusCode, body
}

// TestUploadLeaseBeginAndRefusalShapes: begin on a live run answers the
// grace + stamp, refreshes are idempotent, and the refusals mirror the
// heartbeat endpoint (404 unknown/foreign, 409 not-live). On
// sturdyLiveOpts (R5): the run is live for the whole shape walk — the
// finisher cannot time it out between two consecutive calls.
func TestUploadLeaseBeginAndRefusalShapes(t *testing.T) {
	e := newEnv(t, sturdyLiveOpts)
	id := seedTestRun(t, e, "acme", "lease-1", true)

	code, body := postLease(t, e, "acme", id)
	if code != 200 {
		t.Fatalf("begin: %d %v", code, body)
	}
	data, _ := body["data"].(map[string]any)
	if data["uploading"] != true {
		t.Fatalf("begin response: %v", body)
	}
	if ms, _ := data["graceMs"].(float64); ms <= 0 {
		t.Fatalf("begin response graceMs: %v", body)
	}
	// Refresh is the same call (idempotent open).
	if code, _ := postLease(t, e, "acme", id); code != 200 {
		t.Fatalf("refresh: %d", code)
	}
	// Unknown run: 404 (well-formed run_ grammar, unknown body — the
	// grammar refusal is a separate 400 below).
	if code, _ := postLease(t, e, "acme", "run_01MMMMMMMMMMMMMMMMMMMMMMMM"); code != 404 {
		t.Fatalf("unknown run begin: %d", code)
	}
	// Foreign project's run: same 404 (no cross-project oracle).
	other := seedTestRun(t, e, "other", "lease-foreign", true)
	if code, _ := postLease(t, e, "acme", other); code != 404 {
		t.Fatalf("foreign-project begin: %d", code)
	}
	// Not a run_ id at all: 400.
	req, _ := http.NewRequest(http.MethodPost,
		e.ts.URL+"/api/v1/projects/acme/testruns/nope/upload-lease", nil)
	if resp, _ := e.do(t, req); resp.StatusCode != 400 {
		t.Fatalf("bad-id begin: %d", resp.StatusCode)
	}
	// Finished run: 409, the heartbeat refusal shape.
	req2, _ := http.NewRequest(http.MethodPost,
		e.ts.URL+"/api/v1/projects/acme/testruns/"+id+"/finish", nil)
	if resp, _ := e.do(t, req2); resp.StatusCode != 200 {
		t.Fatalf("finish: %d", resp.StatusCode)
	}
	if code, body := postLease(t, e, "acme", id); code != 409 || body["error"] != "testRun-not-live" {
		t.Fatalf("finished-run begin: %d %v", code, body)
	}
}

// TestUploadLeaseStartedEvent: the OPEN (not the refresh) lands a
// testrun.upload_started frame on the stream — live UIs flip the run
// the moment its session begins. On sturdyLiveOpts (R5): the begin
// finds the run live whatever the load between the seed and the call.
func TestUploadLeaseStartedEvent(t *testing.T) {
	e := newEnv(t, sturdyLiveOpts)
	conn := openSSE(t, e, "", "")
	defer conn.close()

	id := seedTestRun(t, e, "acme", "lease-evt", true)
	if code, _ := postLease(t, e, "acme", id); code != 200 {
		t.Fatalf("begin: %d", code)
	}
	fr := conn.wait(t, 5*time.Second, "testrun.upload_started", id)
	if !strings.Contains(fr.data, `"uploading":true`) {
		t.Fatalf("upload_started payload: %s", fr.data)
	}
}

// TestLeaseCarryingBatchStaysLive: a batch with X-Testrun-Lease: 1 opens
// the lease and suppresses the implicit batch finish; later batches
// WITHOUT the header refresh the open lease; the run presents
// uploading on the wire; a COLD lease restores the implicit finish. On
// sturdyLiveOpts (R5): the lease's grace (the finisher's timeout,
// AlignLeaseGrace) outlives the load between two consecutive batches.
func TestLeaseCarryingBatchStaysLive(t *testing.T) {
	e := newEnv(t, sturdyLiveOpts)

	// First batch carries the handshake and NO live=1 — the implicit
	// finish it would normally carry is suppressed by its own stamp.
	resp, body := e.postMultipart(t, "/api/v1/projects/acme/uploads",
		minimalFixture(t), map[string]string{"X-Testrun-Ref": "lease-batch", "X-Testrun-Lease": "1"})
	if resp.StatusCode != 200 {
		t.Fatalf("lease batch: %d %v", resp.StatusCode, body)
	}
	if body["lifecycle"] != "live" {
		t.Fatalf("lease batch lifecycle = %v, want live (implicit finish suppressed)", body["lifecycle"])
	}
	id, _ := body["testrunId"].(string)

	// The wire carries the positive state: list + detail, no heuristics.
	status, _, lbody := getJSON(t, e, "/api/v1/projects/acme/testruns")
	if status != 200 {
		t.Fatalf("list: %d", status)
	}
	found := false
	for _, it := range listItems(t, lbody) {
		if it["id"] == id {
			found = true
			if it["uploading"] != true || it["leaseRefreshedAt"] == nil {
				t.Fatalf("list row for leased run: %v", it)
			}
		}
	}
	if !found {
		t.Fatalf("leased run %s not in list", id)
	}
	_, _, dbody := getJSON(t, e, "/api/v1/projects/acme/testruns/"+id)
	if d := listData(t, dbody); d["uploading"] != true {
		t.Fatalf("detail uploading: %v", d)
	}

	// A headerless batch refreshes the OPEN lease and still does not
	// implicitly finish.
	resp, body = e.postMultipart(t, "/api/v1/projects/acme/uploads",
		minimalFixture(t), map[string]string{"X-Testrun-Ref": "lease-batch"})
	if resp.StatusCode != 200 || body["lifecycle"] != "live" {
		t.Fatalf("headerless batch on leased run: %d %v", resp.StatusCode, body)
	}

	// COLD lease: stamp the refresh ten minutes into the past — cold at
	// any grace; the very next headerless batch restores the implicit
	// finish (warm, not merely open, is the law).
	cold := time.Now().UnixMilli() - 10*60*1000
	if _, err := e.dbh.Write.Exec(
		`UPDATE testruns SET lease_refreshed_at = ? WHERE id = ?`, cold, id); err != nil {
		t.Fatalf("cold-stamp: %v", err)
	}
	resp, body = e.postMultipart(t, "/api/v1/projects/acme/uploads",
		minimalFixture(t), map[string]string{"X-Testrun-Ref": "lease-batch"})
	if resp.StatusCode != 200 {
		t.Fatalf("cold batch: %d %v", resp.StatusCode, body)
	}
	_, _, dbody = getJSON(t, e, "/api/v1/projects/acme/testruns/"+id)
	if d := listData(t, dbody); d["lifecycle"] != "finished" || d["finishReason"] != "implicit-batch" {
		t.Fatalf("cold-lease batch should implicitly finish: %v", d)
	}
}

// TestLeaseOutlivesBatchQuietPeriods — the proposal's adversarial
// regression (1): an upload paused between batches longer than EVERY
// existing timeout stays live and uploading while its lease is
// refreshed (the finisher counts the lease as activity), then lapses
// honestly (2) once the uploader dies: reason timeout, inside the grace
// window — never a forever-live zombie.
//
// The quiet period is DATA (R5): the run's every other activity leg is
// aged past sturdyLiveOpts' timeout (ageRunActivity), so the lease stamp
// alone carries it across ten finisher sweeps; the lapse is data too:
// the lease aged with the rest, the finisher's own sweep finishes the
// run, and the poll is bounded.
func TestLeaseOutlivesBatchQuietPeriods(t *testing.T) {
	e := newEnv(t, sturdyLiveOpts)
	id := seedTestRun(t, e, "acme", "lease-adv", true)

	// The uploader's quiet-phase heartbeat: the lease refresh.
	refresh := func() bool {
		req, _ := http.NewRequest(http.MethodPost,
			e.ts.URL+"/api/v1/projects/acme/testruns/"+id+"/upload-lease", nil)
		resp, _ := e.doQuiet(req)
		return resp == 200
	}
	if !refresh() {
		t.Fatal("first lease refresh failed")
	}
	// THE STAMP MOVES (the review's F2, the base's own pin kept): every
	// refresh RE-STAMPS the lease — the column the finisher's lease leg reads,
	// read back after the open and after each refresh and strictly advancing
	// (the heartbeat test's own shape; the 100 ms sleeps separate the writes).
	// Data, never a clock: the 10 s timeout cannot tell a refresh that writes
	// from one that does not — this read can.
	prev := leaseStamp(t, e, id)
	// (1) Every other leg goes quiet past the timeout — on data. From
	// here the lease stamp ALONE keeps the run live: the finisher's next
	// sweep would finish it on any aged leg were the lease not counted.
	ageRunActivity(t, e, id, activityAging, "lease")
	for i := 1; i <= 3; i++ {
		time.Sleep(100 * time.Millisecond)
		if !refresh() {
			t.Fatalf("lease refresh %d failed: the run lapsed while its lease was warm", i)
		}
		at := leaseStamp(t, e, id)
		if at <= prev {
			t.Fatalf("lease refresh %d did not re-stamp the lease: lease_refreshed_at %d did not advance past %d", i, at, prev)
		}
		prev = at
	}
	// Ten sweeps at least (more under load): still live AND positively
	// uploading — no implicit finish, no timeout finish, no zombie.
	time.Sleep(tenSweeps)
	_, _, dbody := getJSON(t, e, "/api/v1/projects/acme/testruns/"+id)
	if d := listData(t, dbody); d["lifecycle"] != "live" || d["uploading"] != true {
		t.Fatalf("refreshed lease should keep the run uploading: %v", d)
	}

	// (2) the uploader dies: the lease stamp ages with every other leg,
	// the heartbeat/timeout law takes over — honest timeout finish inside
	// the window, polled (bounded) until the state is lawful.
	ageRunActivity(t, e, id, activityAging)
	lapse := time.Now().Add(10 * time.Second)
	for time.Now().Before(lapse) {
		_, _, dbody = getJSON(t, e, "/api/v1/projects/acme/testruns/"+id)
		if d := listData(t, dbody); d["lifecycle"] == "finished" {
			if d["finishReason"] != "timeout" {
				t.Fatalf("lapsed lease finish reason = %v, want timeout", d["finishReason"])
			}
			return
		}
		time.Sleep(60 * time.Millisecond)
	}
	t.Fatal("killed uploader's lease never lapsed to a timeout finish")
}
