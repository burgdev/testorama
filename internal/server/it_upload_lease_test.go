// Integration tests for the upload lease (openspec add-upload-lease):
// the uploader handshake's endpoint shapes, the wire's derived
// uploading flag, and the proposal's adversarial regression pair —
// (1) a lease refreshed longer than every batch-derived timeout keeps
// the run live and uploading (no implicit finish, no timeout finish),
// (2) a killed uploader lapses to an honest timeout finish inside the
// grace window. Against the real server + SQLite, live-tuned loops.
package server_test

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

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
// heartbeat endpoint (404 unknown/foreign, 409 not-live).
func TestUploadLeaseBeginAndRefusalShapes(t *testing.T) {
	e := newEnv(t, liveOpts)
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
// the moment its session begins.
func TestUploadLeaseStartedEvent(t *testing.T) {
	e := newEnv(t, liveOpts)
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
// uploading on the wire; a COLD lease restores the implicit finish.
func TestLeaseCarryingBatchStaysLive(t *testing.T) {
	e := newEnv(t, liveOpts)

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

	// COLD lease: stamp the refresh into the past; the very next
	// headerless batch restores the implicit finish (warm, not merely
	// open, is the law).
	cold := time.Now().UnixMilli() - 10*60*1000 // 10 minutes ago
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
func TestLeaseOutlivesBatchQuietPeriods(t *testing.T) {
	// liveOpts: HeartbeatTimeout 250ms, sweeps 50ms. The constructor
	// aligned the lease grace with the same knob.
	e := newEnv(t, liveOpts)
	id := seedTestRun(t, e, "acme", "lease-adv", true)

	// Control shape: without any lease activity the finisher would close
	// this run within ~timeout+sweep. Refresh the lease (the uploader's
	// quiet-phase heartbeat) at 100ms for well past every timeout —
	// no batches land in this window at all.
	refresh := func() bool {
		req, _ := http.NewRequest(http.MethodPost,
			e.ts.URL+"/api/v1/projects/acme/testruns/"+id+"/upload-lease", nil)
		resp, _ := e.doQuiet(req)
		return resp == 200
	}
	if !refresh() {
		t.Fatal("first lease refresh failed")
	}
	deadline := time.Now().Add(1200 * time.Millisecond)
	for time.Now().Before(deadline) {
		if !refresh() {
			t.Fatal("lease refresh failed mid-loop")
		}
		time.Sleep(100 * time.Millisecond)
	}
	// (1) still live AND positively uploading — no implicit finish, no
	// timeout finish, no zombie.
	_, _, dbody := getJSON(t, e, "/api/v1/projects/acme/testruns/"+id)
	if d := listData(t, dbody); d["lifecycle"] != "live" || d["uploading"] != true {
		t.Fatalf("refreshed lease should keep the run uploading: %v", d)
	}

	// (2) the uploader dies: stop refreshing, the existing heartbeat/
	// timeout law takes over — honest timeout finish inside the window.
	lapse := time.Now().Add(5 * time.Second)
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
