package server_test

// it_schedules_test.go — the scheduling plane end-to-end (openspec
// add-scheduling): CRUD over the wire (cron + every/anchor shapes, the
// validation matrix, next-run in list/get), the scope posture
// (schedules:write = maintainer bundle; viewer reads via read:*), and
// the full fire path — a due schedule's tick enqueues the REAL
// remote-import job against a stub report host, the import lands, and
// the next tick settles it ok; a dead URL settles error and arms the
// schedule.failed notify event.

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/config"
)

// schedCall is one admin-token API call returning status + parsed body.
func schedCall(t *testing.T, e *authEnv, method, path, body string) (int, map[string]any) {
	t.Helper()
	var rdr io.Reader
	if body != "" {
		rdr = strings.NewReader(body)
	}
	status, _, parsed := e.admin(method, path, rdr)
	return status, parsed
}

func mustSchedule(t *testing.T, e *authEnv, project, body string) map[string]any {
	t.Helper()
	status, parsed := schedCall(t, e, "POST", "/api/v1/projects/"+project+"/schedules", body)
	if status != http.StatusCreated {
		t.Fatalf("create schedule = %d: %v", status, parsed)
	}
	data, _ := parsed["data"].(map[string]any)
	if data == nil {
		t.Fatalf("create response missing data: %v", parsed)
	}
	return data
}

// TestSchedulesCRUDHTTP: the CRUD matrix + validation refusals.
func TestSchedulesCRUDHTTP(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "alpha")

	// create (every + anchor): 201, next-run computed, enabled default.
	d := mustSchedule(t, e, "alpha", `{"name":"nightly","every":"24h","anchor":"02:00",
		"action":{"type":"import","url":"https://ci.example.test/artifacts/42/"}}`)
	if d["enabled"] != true || d["every"] != "24h" || d["anchor"] != "02:00" {
		t.Fatalf("create shape: %v", d)
	}
	if nr, _ := d["nextRunAt"].(float64); nr <= 0 {
		t.Fatalf("no nextRunAt: %v", d)
	}
	id, _ := d["id"].(string)

	// create (cron) works alongside.
	d2 := mustSchedule(t, e, "alpha", `{"name":"workhours","cron":"*/30 9-17 * * 1-5",
		"action":{"type":"import","url":"https://ci.example.test/artifacts/7/"}}`)
	if d2["cron"] != "*/30 9-17 * * 1-5" {
		t.Fatalf("cron shape: %v", d2)
	}

	// validation matrix → 400 with honest codes.
	bad := map[string]string{
		"both cadences":   `{"name":"x","cron":"* * * * *","every":"1h","action":{"type":"import","url":"https://x.test/"}}`,
		"no cadence":      `{"name":"x","action":{"type":"import","url":"https://x.test/"}}`,
		"bad cron":        `{"name":"x","cron":"99 * * * *","action":{"type":"import","url":"https://x.test/"}}`,
		"bad every":       `{"name":"x","every":"nope","action":{"type":"import","url":"https://x.test/"}}`,
		"every too low":   `{"name":"x","every":"5s","action":{"type":"import","url":"https://x.test/"}}`,
		"anchor no every": `{"name":"x","cron":"* * * * *","anchor":"02:00","action":{"type":"import","url":"https://x.test/"}}`,
		"bad action":      `{"name":"x","every":"1h","action":{"type":"test-plan","url":"https://x.test/"}}`,
		"bad url":         `{"name":"x","every":"1h","action":{"type":"import","url":"/relative"}}`,
		"url userinfo":    `{"name":"x","every":"1h","action":{"type":"import","url":"https://u:p@x.test/"}}`,
		"unknown fmt":     `{"name":"x","every":"1h","action":{"type":"import","url":"https://x.test/","format":"nope"}}`,
		"raw secret":      `{"name":"x","every":"1h","action":{"type":"import","url":"https://x.test/","token":"abc"}}`,
		"no action":       `{"name":"x","every":"1h"}`,
		"unknown field":   `{"name":"x","every":"1h","action":{"type":"import","url":"https://x.test/"},"bogus":1}`,
	}
	for name, body := range bad {
		status, parsed := schedCall(t, e, "POST", "/api/v1/projects/alpha/schedules", body)
		if status != http.StatusBadRequest {
			t.Errorf("%s: status = %d (%v)", name, status, parsed)
		}
	}

	// duplicate name → 409.
	status, _ := schedCall(t, e, "POST", "/api/v1/projects/alpha/schedules",
		`{"name":"nightly","every":"24h","action":{"type":"import","url":"https://ci.example.test/x/"}}`)
	if status != http.StatusConflict {
		t.Fatalf("duplicate name = %d", status)
	}

	// list carries both + next-run.
	status, parsed := schedCall(t, e, "GET", "/api/v1/projects/alpha/schedules", "")
	if status != 200 {
		t.Fatalf("list: %d", status)
	}
	items, _ := parsed["data"].([]any)
	if len(items) != 2 {
		t.Fatalf("list len = %d", len(items))
	}
	for _, it := range items {
		m, _ := it.(map[string]any)
		if nr, _ := m["nextRunAt"].(float64); nr <= 0 {
			t.Fatalf("list item without nextRunAt: %v", m)
		}
	}

	// update: full replace (every → cron), streak/slot recomputed.
	status, parsed = schedCall(t, e, "PUT", "/api/v1/projects/alpha/schedules/"+id,
		`{"name":"nightly2","cron":"15 3 * * *","action":{"type":"import","url":"https://ci.example.test/artifacts/43/"}}`)
	if status != 200 {
		t.Fatalf("update: %d %v", status, parsed)
	}
	upd, _ := parsed["data"].(map[string]any)
	if upd["cron"] != "15 3 * * *" || upd["name"] != "nightly2" {
		t.Fatalf("updated shape: %v", upd)
	}

	// disable → enabled false, enable → back, nextRun future.
	status, _ = schedCall(t, e, "POST", "/api/v1/projects/alpha/schedules/"+id+"/disable", "")
	if status != 200 {
		t.Fatalf("disable: %d", status)
	}
	status, parsed = schedCall(t, e, "GET", "/api/v1/projects/alpha/schedules/"+id, "")
	got, _ := parsed["data"].(map[string]any)
	if got["enabled"] != false {
		t.Fatalf("not disabled: %v", got)
	}
	status, parsed = schedCall(t, e, "POST", "/api/v1/projects/alpha/schedules/"+id+"/enable", "")
	if status != 200 {
		t.Fatalf("enable: %d", status)
	}
	got, _ = parsed["data"].(map[string]any)
	if got["enabled"] != true {
		t.Fatalf("not enabled: %v", got)
	}
	if nr, _ := got["nextRunAt"].(float64); nr <= float64(time.Now().UnixMilli()) {
		t.Fatalf("enable did not recompute a future slot: %v", got)
	}

	// delete + get-after-delete 404.
	if status, _ := schedCall(t, e, "DELETE", "/api/v1/projects/alpha/schedules/"+id, ""); status != 204 {
		t.Fatalf("delete: %d", status)
	}
	if status, _ := schedCall(t, e, "GET", "/api/v1/projects/alpha/schedules/"+id, ""); status != 404 {
		t.Fatalf("get after delete: %d", status)
	}

	// unknown project 404s (no existence games).
	if status, _ := schedCall(t, e, "GET", "/api/v1/projects/nope/schedules", ""); status != 404 {
		t.Fatalf("unknown project: %d", status)
	}
}

// TestSchedulesScopeRoles: viewer reads (read:* wildcard), editor is
// refused the write (schedules:write is the MAINTAINER bundle), key
// with the explicit scope writes.
func TestSchedulesScopeRoles(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "alpha")

	uid := apiCreateUser(t, e, "dev", "password-one", false)
	apiSetRole(t, e, "/api/v1/admin/users/"+uid+"/roles/alpha", "developer", "")
	dev := loginAs(t, e, "dev", "password-one")
	uid2 := apiCreateUser(t, e, "boss", "password-one", false)
	apiSetRole(t, e, "/api/v1/admin/users/"+uid2+"/roles/alpha", "maintainer", "")
	boss := loginAs(t, e, "boss", "password-one")

	body := `{"name":"nightly","every":"24h","action":{"type":"import","url":"https://ci.example.test/42/"}}`

	// viewer-ish: a read-only key reads the list (read:* covers schedules:read).
	_, vtoken := e.createKey(`{"name":"v","projects":["alpha"],"scopes":["read:*"]}`)
	status, _, _ := e.call("GET", "/api/v1/projects/alpha/schedules", vtoken, nil, nil)
	if status != 200 {
		t.Fatalf("read key list: %d", status)
	}
	status, _, _ = e.call("POST", "/api/v1/projects/alpha/schedules", vtoken, strings.NewReader(body), nil)
	if status != http.StatusForbidden {
		t.Fatalf("read key create = %d", status)
	}

	// editor: reads, cannot write.
	status, _, _ = e.call("GET", "/api/v1/projects/alpha/schedules", dev, nil, nil)
	if status != 200 {
		t.Fatalf("editor list: %d", status)
	}
	status, _, parsed := e.call("POST", "/api/v1/projects/alpha/schedules", dev, strings.NewReader(body), nil)
	if status != http.StatusForbidden {
		t.Fatalf("editor create = %d %v", status, parsed)
	}

	// maintainer: creates (the bundle carries schedules:write).
	status, _, parsed = e.call("POST", "/api/v1/projects/alpha/schedules", boss, strings.NewReader(body), nil)
	if status != http.StatusCreated {
		t.Fatalf("maintainer create = %d %v", status, parsed)
	}

	// a key minted the explicit scope writes too (keys carry scopes
	// verbatim — no role sugar needed).
	_, mtoken := e.createKey(`{"name":"m","projects":["alpha"],"scopes":["schedules:write","read:*"]}`)
	status, _, _ = e.call("POST", "/api/v1/projects/alpha/schedules", mtoken,
		strings.NewReader(`{"name":"viastu","every":"24h","action":{"type":"import","url":"https://ci.example.test/9/"}}`), nil)
	if status != http.StatusCreated {
		t.Fatalf("scoped key create = %d", status)
	}
}

// schedRow reads the schedule row straight from the DB — the polling
// loops use this, NOT the API: the pre-auth per-IP rate limiter
// (120/min, shared by every test behind 127.0.0.1) would 429 a 50 ms
// HTTP poll burst in the full-suite run. The HTTP surface keeps a
// bounded number of assertion calls.
func schedRow(t *testing.T, e *authEnv, id string) (pending string, failures float64, outcome string, nextRunAt float64) {
	t.Helper()
	var pend string
	var cf int
	var out string
	var nr int64
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT pending_job, consecutive_failures, last_outcome, next_run_at FROM schedules WHERE id = ?`, id).
		Scan(&pend, &cf, &out, &nr); err != nil {
		t.Fatalf("schedule row read: %v", err)
	}
	return pend, float64(cf), out, float64(nr)
}

// importOutcomeDB reads the fired import's durable jobs-table outcome
// ("" while running).
func importOutcomeDB(t *testing.T, e *authEnv, job string) string {
	t.Helper()
	var out string
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT last_outcome FROM jobs WHERE name = ?`, "remote-import:"+job).Scan(&out); err != nil {
		return "" // no row yet (not claimed)
	}
	return out
}

// pollScheduleStatus polls the schedule row until its pending import
// reaches want (via the API view), returning the row.
func pollScheduleStatus(t *testing.T, e *authEnv, project, id, want string, timeout time.Duration) map[string]any {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		_, parsed := schedCall(t, e, "GET", "/api/v1/projects/"+project+"/schedules/"+id, "")
		d, _ := parsed["data"].(map[string]any)
		if d != nil {
			if pj, _ := d["pendingJob"].(string); pj == "" && want == "" {
				return d
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("schedule %s never reached %q", id, want)
	return nil
}

// TestScheduleTickFiresImport — THE fire path: a due schedule's tick
// enqueues the real remote-import job against the stub report host; the
// import finishes; the next tick settles ok (streak stays clean); the
// fired job is inspectable through the standard project-scoped status
// route (the ownership audit row the fire writes).
func TestScheduleTickFiresImport(t *testing.T) {
	t.Parallel()
	// The stub report host is 127.0.0.1 — the netguard default denies
	// private destinations, so this test opts in like every remote-import
	// IT that runs against a local fixture.
	e := newAuthEnv(t, func(c *config.Config) { c.Imports.AllowPrivateHosts = true })
	seedProj(t, e.dbh, "alpha")
	fixture, _ := serveImportFixture(t)

	// A schedule due NOW (every 1h, slot 5m stale → on-time window).
	d := mustSchedule(t, e, "alpha", fmt.Sprintf(
		`{"name":"reimport","every":"1h","action":{"type":"import","url":%q}}`,
		fixture.URL+"/report/"))
	id, _ := d["id"].(string)

	// Drive the tick through the REAL leased registry lane (the same
	// lane the background 30 s loop runs — the DB lease serializes the
	// two; whether THIS call or the loop fired the slot, the row state
	// below is the assertion).
	runTick := func() {
		t.Helper()
		if _, err := e.srv.RunScheduleTick(context.Background()); err != nil {
			t.Fatalf("tick: %v", err)
		}
	}

	// Age the slot into the past (on-time: less than a period), then
	// tick — the fire lands as a pending import on the row (DB polls in
	// the loops; HTTP asserts below stay bounded — the per-IP limiter).
	if _, err := e.dbh.Write.ExecContext(context.Background(),
		`UPDATE schedules SET next_run_at = ? WHERE id = ?`,
		time.Now().Add(-5*time.Minute).UnixMilli(), id); err != nil {
		t.Fatal(err)
	}
	runTick()
	pollDB := func(desc string, cond func() bool, timeout time.Duration) {
		t.Helper()
		deadline := time.Now().Add(timeout)
		for time.Now().Before(deadline) {
			if cond() {
				return
			}
			time.Sleep(50 * time.Millisecond)
		}
		t.Fatalf("timed out waiting for %s", desc)
	}
	var jobID string
	pollDB("fire", func() bool {
		jobID, _, _, _ = schedRow(t, e, id)
		return jobID != ""
	}, 35*time.Second) // covers the background lane's own 30 s pass

	// The pending import is inspectable through the STANDARD status
	// route (the system-actor ownership audit row binds it to the
	// project — scheduled imports answer like any other).
	_, parsed := schedCall(t, e, "GET", "/api/v1/projects/alpha/schedules/"+id, "")
	rowv, _ := parsed["data"].(map[string]any)
	statusURL, _ := rowv["pendingStatusUrl"].(string)
	if statusURL == "" {
		t.Fatalf("no pendingStatusUrl: %v", rowv)
	}
	if status, sparsed := schedCall(t, e, "GET", statusURL, ""); status != 200 {
		t.Fatalf("pending import status: %d %v", status, sparsed)
	}
	pollDB("import terminal", func() bool {
		return importOutcomeDB(t, e, jobID) != ""
	}, 30*time.Second)
	if out := importOutcomeDB(t, e, jobID); out != "ok" {
		t.Fatalf("scheduled import outcome: %q", out)
	}

	// Settle: streak clean, outcome ok, slot advanced into the future.
	runTick()
	var outcome string
	var failures float64
	var nextAt float64
	pollDB("settle", func() bool {
		var pend string
		pend, failures, outcome, nextAt = schedRow(t, e, id)
		return pend == ""
	}, 35*time.Second)
	if outcome != "ok" || failures != 0 {
		t.Fatalf("settle state: outcome=%q failures=%v", outcome, failures)
	}
	if nextAt <= float64(time.Now().UnixMilli()) {
		t.Fatalf("slot not advanced after fire: %v", nextAt)
	}

	// The fire + settle are audited.
	var fires int
	qr, err := e.dbh.Read.QueryContext(context.Background(),
		`SELECT COUNT(*) FROM audit_log WHERE action IN ('schedule.fire','schedule.settle')`)
	if err != nil || !qr.Next() || qr.Scan(&fires) != nil || fires < 2 {
		t.Fatalf("audit rows: %v (%v)", fires, err)
	}
	_ = qr.Close()
}

// TestScheduleTickFailureAlerts: a dead URL fails the import; repeated
// fires bump the streak and at the threshold the schedule.failed outbox
// event exists for the notify router (project-scoped).
func TestScheduleTickFailureAlerts(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, func(c *config.Config) { c.Imports.AllowPrivateHosts = true })
	seedProj(t, e.dbh, "alpha")
	// A host that always 500s (fetch failure → import error).
	dead := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(dead.Close)

	d := mustSchedule(t, e, "alpha", fmt.Sprintf(
		`{"name":"deadci","every":"1h","action":{"type":"import","url":%q}}`, dead.URL+"/report/"))
	id, _ := d["id"].(string)

	// Threshold 3 (the default): three fire+settle cycles, each through
	// the leased tick lane, waiting on the ROW state via DB reads (the
	// background lane may service any pass — the lease serializes the
	// writers; HTTP polls would trip the shared per-IP rate limiter).
	pollDB := func(desc string, cond func() bool, timeout time.Duration) {
		t.Helper()
		deadline := time.Now().Add(timeout)
		for time.Now().Before(deadline) {
			if cond() {
				return
			}
			time.Sleep(50 * time.Millisecond)
		}
		t.Fatalf("timed out waiting for %s", desc)
	}
	var lastJob string
cycles:
	for i := 1; i <= 3; i++ {
		if _, err := e.dbh.Write.ExecContext(context.Background(),
			`UPDATE schedules SET next_run_at = ? WHERE id = ?`,
			time.Now().Add(-5*time.Minute).UnixMilli(), id); err != nil {
			t.Fatal(err)
		}
		if _, err := e.srv.RunScheduleTick(context.Background()); err != nil {
			t.Fatal(err)
		}
		// Fire → pending import → the import fails against the dead
		// host → settle bumps the streak to i. The poll tolerates the
		// settle lapping a sample window (a fast-failed import + a
		// background tick between two 50 ms reads): progress is
		// pending != "" OR the streak already at i.
		var jobID string
		var failures float64
		pollDB(fmt.Sprintf("cycle %d fire", i), func() bool {
			jobID, failures, _, _ = schedRow(t, e, id)
			return jobID != "" || failures == float64(i)
		}, 35*time.Second)
		if jobID == "" && failures == float64(i) {
			// fired, failed and settled between two samples — done.
			continue cycles
		}
		lastJob = jobID
		pollDB(fmt.Sprintf("cycle %d import error", i), func() bool {
			return importOutcomeDB(t, e, jobID) == "error"
		}, 60*time.Second)
		// Settle → streak i.
		var outcome string
		pollDB(fmt.Sprintf("cycle %d settle", i), func() bool {
			var pend string
			if _, err := e.srv.RunScheduleTick(context.Background()); err != nil {
				t.Fatal(err)
			}
			pend, failures, outcome, _ = schedRow(t, e, id)
			return pend == "" && failures == float64(i)
		}, 35*time.Second)
		if outcome != "error" {
			t.Fatalf("cycle %d outcome: %q", i, outcome)
		}
		_ = lastJob
		continue cycles
	}

	// The schedule.failed outbox row exists, project-scoped, with the
	// streak in the payload — exactly what a notify subscription on the
	// event type matches.
	var payload string
	err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT payload FROM event_outbox WHERE event_type = 'schedule.failed' AND project_id = 'alpha'
		 ORDER BY created_at DESC LIMIT 1`).Scan(&payload)
	if err != nil {
		t.Fatalf("no schedule.failed event: %v", err)
	}
	var pl map[string]any
	if json.Unmarshal([]byte(payload), &pl) != nil || pl["consecutiveFailures"].(float64) != 3 {
		t.Fatalf("event payload: %s", payload)
	}
	if pl["name"] != "deadci" || pl["url"] != dead.URL+"/report/" {
		t.Fatalf("event payload fields: %s", payload)
	}
}

// TestScheduleTickEnqueueRefused: an enqueue-time refusal (SSRF: the
// deployment denies private destinations by default) counts as a failed
// fire immediately — no pending job, honest outcome.
func TestScheduleTickEnqueueRefused(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "alpha")

	d := mustSchedule(t, e, "alpha",
		`{"name":"internal","every":"1h","action":{"type":"import","url":"https://127.0.0.1:1/report/"}}`)
	id, _ := d["id"].(string)
	_, err := e.dbh.Write.ExecContext(context.Background(),
		`UPDATE schedules SET next_run_at = ? WHERE id = ?`,
		time.Now().Add(-5*time.Minute).UnixMilli(), id)
	if err != nil {
		t.Fatal(err)
	}

	sch := e.srv.Scheduler()
	if _, err := sch.Tick(context.Background()); err != nil {
		t.Fatal(err)
	}
	_, parsed := schedCall(t, e, "GET", "/api/v1/projects/alpha/schedules/"+id, "")
	row, _ := parsed["data"].(map[string]any)
	if row["lastOutcome"] != "error" || row["consecutiveFailures"].(float64) != 1 {
		t.Fatalf("refused enqueue state: %v", row)
	}
	if pj, _ := row["pendingJob"].(string); pj != "" {
		t.Fatalf("refused enqueue parked a pending job: %v", row)
	}
}
