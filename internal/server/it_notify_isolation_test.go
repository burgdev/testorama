package server_test

// it_notify_isolation_test.go — the run-4 HIGH notify regression
// (notify-self-subscription-unbounded-project-and-machine-audience-delivery):
// the self-service subscription plane authorizes the subscription's PROJECT
// scope at create AND update (foreign project = the byte-identical no-leak
// 404; all-projects = 403 for scoped principals), and the delivery-time
// visibility gate covers machine audiences (a key's own project set is its
// boundary; unresolvable ids fail CLOSED) and run-less project events
// (defect.*, case.comment.*, schedule.failed — no event class skips the
// boundary).

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/ids"
)

// notifyIsoEnv: two projects, a proj-a-scoped viewer key, and a login user
// with a viewer role in proj-a only.
type notifyIsoEnv struct {
	*authEnv
	viewerKeyID    string
	viewerToken    string
	uid            string // login user with viewer role in proj-a only
	userToken      string
	mintViewerKey  func(t *testing.T, projects []string) (id, token string)
	evSeq          *ids.EventSequencer // ONE for the env: outbox ids monotonic in mint order
	insertOutboxEv func(t *testing.T, eventType, project, run string) string
	passRouter     func(t *testing.T, goal func() bool)
}

func bootNotifyIsoEnv(t *testing.T) *notifyIsoEnv {
	t.Helper()
	e := newAuthEnv(t, nil)
	for _, p := range []string{"proj-a", "proj-b"} {
		seedProj(t, e.dbh, p)
	}
	n := &notifyIsoEnv{authEnv: e}
	n.mintViewerKey = func(t *testing.T, projects []string) (string, string) {
		t.Helper()
		pj := ``
		if len(projects) > 0 {
			pj = `"` + strings.Join(projects, `","`) + `"`
		}
		body := `{"name":"iso","scopes":["read:*"],"projects":[` + pj + `]}`
		status, _, out := e.call("POST", "/api/v1/admin/keys", adminToken, strings.NewReader(body), nil)
		if status != http.StatusCreated {
			t.Fatalf("mint key: %d %v", status, out)
		}
		tok, _ := out["token"].(string)
		data, _ := out["data"].(map[string]any)
		id, _ := data["id"].(string)
		if tok == "" || id == "" {
			t.Fatalf("key response: %v", out)
		}
		return id, tok
	}
	n.viewerKeyID, n.viewerToken = n.mintViewerKey(t, []string{"proj-a"})
	n.uid = apiCreateUser(t, e, "dev.iso", "password-one", false)
	apiSetRole(t, e, "/api/v1/admin/users/"+n.uid+"/roles/proj-a", "viewer", "")
	n.userToken = loginAs(t, e, "dev.iso", "password-one")
	// passRouter runs one routing pass and waits for the audit lane to
	// land its rows (the router audits asynchronously; exact assertions
	// need the decisions flushed).
	passRouterFn := func(t *testing.T, goal func() bool) {
		t.Helper()
		if err := e.srv.NotifyRouter().Pass(context.Background()); err != nil {
			t.Fatalf("router pass: %v", err)
		}
		// The router audits through the async audit lane: exact
		// assertions wait until the routing decisions are flushed.
		waitFor(t, 5*time.Second, "router audit rows flushed", goal)
	}
	n.passRouter = passRouterFn
	// The outbox id law (fix-outbox-random-id-strand): the notify tail is
	// id-ordered and its cursor is the last routed id, so a later insert
	// must never sort below an earlier one. The fixture mints in mint order
	// as production does — ONE sequencer for the whole env (a sequencer per
	// call is the same-millisecond coin again), so a registry pass landing
	// between two inserts routes the first and still tails the second.
	n.evSeq = ids.NewEventSequencer()
	n.insertOutboxEv = func(t *testing.T, eventType, project, run string) string {
		t.Helper()
		id := n.evSeq.Next()
		if _, err := e.dbh.Write.ExecContext(context.Background(), e.dbh.Rebind(
			`INSERT INTO event_outbox (id, event_type, project_id, testrun_id, actor, payload, created_at)
			 VALUES (?, ?, ?, ?, 'system', '{"verdict":"failed"}', ?)`),
			id, eventType, project, run, time.Now().UnixMilli()); err != nil {
			t.Fatal(err)
		}
		return id
	}
	return n
}

// rawCall captures the raw response bytes (the byte-identical no-leak
// discipline compares BYTES, not parsed shapes).
func (e *authEnv) rawCall(t *testing.T, method, path, token, body string) (int, []byte) {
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
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, raw
}

// auditCount counts audit rows for one subscription id + action; a
// non-empty eventID additionally filters on the audited eventId (routing
// audit rows carry it), making assertions race-immune against the jobs
// registry's concurrent notify.route passes.
func (n *notifyIsoEnv) auditCount(t *testing.T, subID, eventID string, actions ...string) int {
	t.Helper()
	q := `SELECT COUNT(*) FROM audit_log WHERE target = 'subscription:` + subID + `' AND action IN (`
	args := []any{}
	for i, a := range actions {
		if i > 0 {
			q += `,`
		}
		q += `?`
		args = append(args, a)
	}
	q += `)`
	if eventID != "" {
		q += ` AND new_value LIKE ?`
		args = append(args, "%"+eventID+"%")
	}
	rows, err := n.dbh.Read.QueryContext(context.Background(), n.dbh.Rebind(q), args...)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var cnt int
	if rows.Next() {
		_ = rows.Scan(&cnt)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("audit count: %v", err)
	}
	return cnt
}

// auditCountQuiet is auditCount without the test-fatal (waitFor polling).
func (n *notifyIsoEnv) auditCountQuiet(t *testing.T, subID, eventID string, actions ...string) int {
	t.Helper()
	q := `SELECT COUNT(*) FROM audit_log WHERE target = 'subscription:` + subID + `' AND action IN (`
	args := []any{}
	for i, a := range actions {
		if i > 0 {
			q += `,`
		}
		q += `?`
		args = append(args, a)
	}
	q += `)`
	if eventID != "" {
		q += ` AND new_value LIKE ?`
		args = append(args, "%"+eventID+"%")
	}
	rows, err := n.dbh.Read.QueryContext(context.Background(), n.dbh.Rebind(q), args...)
	if err != nil {
		return 0
	}
	defer rows.Close()
	var cnt int
	if rows.Next() {
		_ = rows.Scan(&cnt)
	}
	if err := rows.Err(); err != nil {
		return 0 // the quiet variant never fails the test: a broken read polls as zero
	}
	return cnt
}

// TestNotifySelfSubProjectAuthorization: the self plane authorizes the
// subscription's project scope — a foreign project is the byte-identical
// no-leak 404, the all-projects scope needs an unrestricted principal,
// and the own-project create/update keep working.
func TestNotifySelfSubProjectAuthorization(t *testing.T) {
	t.Parallel()
	n := bootNotifyIsoEnv(t)
	e := n.authEnv

	// Foreign project (viewer key of proj-a asking for proj-b): the SAME
	// bytes the middleware returns for a foreign project on a project
	// route — "no access" and "does not exist" are indistinguishable.
	status, foreign := e.rawCall(t, "POST", "/api/v1/me/notifications", n.viewerToken,
		`{"eventType":"gate.outcome","channel":"testorama.webhook","recipient":"https://attacker.example.test/collect","projectId":"proj-b"}`)
	if status != http.StatusNotFound {
		t.Fatalf("foreign create = %d: %s", status, foreign)
	}
	req, _ := http.NewRequest("GET", e.ts.URL+"/api/v1/projects/proj-b/testruns", nil)
	req.Header.Set("Authorization", "Bearer "+n.viewerToken)
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	mwRaw, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	var mwBody, mine map[string]any
	if json.Unmarshal(mwRaw, &mwBody) != nil || json.Unmarshal(foreign, &mine) != nil {
		t.Fatalf("404 bodies not JSON: %q vs %q", foreign, mwRaw)
	}
	if !reflect.DeepEqual(mwBody, mine) {
		t.Fatalf("no-leak drift: handler 404 %q != middleware 404 %q", foreign, mwRaw)
	}
	// And the nonexistent-project answer is identical to the foreign one
	// modulo the echoed project id (same handler, same serializer — the
	// strict no-leak law; the middleware shape echoes the id the same way).
	_, ghost := e.rawCall(t, "POST", "/api/v1/me/notifications", n.viewerToken,
		`{"eventType":"gate.outcome","channel":"c","recipient":"r","projectId":"no-such-project"}`)
	norm := func(b []byte, id string) string { return strings.ReplaceAll(string(b), id, "<p>") }
	if norm(ghost, "no-such-project") != norm(foreign, "proj-b") {
		t.Fatalf("foreign vs nonexistent differ beyond the echoed id: %q vs %q", foreign, ghost)
	}

	// All-projects scope (omitted projectId): 403 for a scoped principal.
	if status, _, out := e.call("POST", "/api/v1/me/notifications", n.viewerToken,
		jsonBody(t, map[string]any{
			"eventType": "defect.created", "channel": "testorama.webhook",
			"recipient": "https://attacker.example.test/collect"}), nil); status != http.StatusForbidden {
		t.Fatalf("all-projects create = %d %v, want 403", status, out)
	}
	if status, _, out := e.call("POST", "/api/v1/me/notifications", n.viewerToken,
		jsonBody(t, map[string]any{
			"eventType": "defect.created", "channel": "testorama.webhook",
			"recipient": "https://attacker.example.test/collect", "projectId": ""}), nil); status != http.StatusForbidden {
		t.Fatalf("explicit empty projectId = %d %v, want 403", status, out)
	}

	// Login user (org MEMBER — add-rbac-model: the viewer floor reaches
	// every org project): an IN-ORG "foreign" project is subscribable
	// (201); cross-org is the tenancy battery's 404 law. The all-projects
	// shape stays 403 — members are never unrestricted.
	if status, _, _ := e.call("POST", "/api/v1/me/notifications", n.userToken,
		jsonBody(t, map[string]any{"eventType": "gate.outcome", "channel": "c", "recipient": "r",
			"projectId": "proj-b"}), nil); status != http.StatusCreated {
		t.Fatalf("user in-org create = %d, want 201 (org members reach every org project)", status)
	}
	if status, _, _ := e.call("POST", "/api/v1/me/notifications", n.userToken,
		jsonBody(t, map[string]any{"eventType": "gate.outcome", "channel": "c", "recipient": "r"}), nil); status != http.StatusForbidden {
		t.Fatalf("user all-projects create = %d, want 403", status)
	}

	// Legit same-project create passes; the update plane enforces the
	// same law (a foreign projectId on the OWN row refuses; keeping the
	// own project still works).
	status, _, out := e.call("POST", "/api/v1/me/notifications", n.viewerToken,
		jsonBody(t, map[string]any{"eventType": "gate.outcome", "channel": "testorama.webhook",
			"recipient": "ops@example.test", "projectId": "proj-a"}), nil)
	if status != http.StatusCreated {
		t.Fatalf("own create = %d %v", status, out)
	}
	sub, _ := out["data"].(map[string]any)
	subID, _ := sub["id"].(string)
	if status, _, _ := e.call("PUT", "/api/v1/me/notifications/"+subID, n.viewerToken,
		jsonBody(t, map[string]any{"projectId": "proj-b"}), nil); status != http.StatusNotFound {
		t.Fatalf("update to foreign project = %d, want 404", status)
	}
	if status, _, _ := e.call("PUT", "/api/v1/me/notifications/"+subID, n.viewerToken,
		jsonBody(t, map[string]any{"projectId": "proj-a"}), nil); status != http.StatusOK {
		t.Fatalf("update keeping own project = %d, want 200", status)
	}

	// Unrestricted principals keep the all-projects scope (the admin's
	// own subscription surface is unchanged).
	if status, _, _ := e.call("POST", "/api/v1/me/notifications", adminToken,
		jsonBody(t, map[string]any{"eventType": "gate.outcome", "channel": "c", "recipient": "r"}), nil); status != http.StatusCreated {
		t.Fatalf("admin all-projects create = %d, want 201", status)
	}
	// A global key (no projects) is unrestricted too: 201.
	gid, gtok := n.mintViewerKey(t, nil)
	if status, _, _ := e.call("POST", "/api/v1/me/notifications", gtok,
		jsonBody(t, map[string]any{"eventType": "gate.outcome", "channel": "c", "recipient": "r",
			"projectId": "proj-b"}), nil); status != http.StatusCreated {
		t.Fatalf("global key create = %d (key %s), want 201", status, gid)
	}
}

// TestNotifyMachineAudienceDeliveryBoundary: the delivery-time gate
// resolves machine audiences ("user:<key-id>") against the KEY's own
// project set — a proj-a viewer key armed (pre-fix row shape, admin
// plane) against proj-b receives NEITHER proj-b's run-scoped gate
// outcome NOR its run-less defect stream, while its own project's
// events still pass. An unresolvable audience id fails CLOSED.
func TestNotifyMachineAudienceDeliveryBoundary(t *testing.T) {
	t.Parallel()
	n := bootNotifyIsoEnv(t)
	e := n.authEnv
	mkSub := func(audience, project, eventType string) string {
		t.Helper()
		body := map[string]any{"audience": audience, "eventType": eventType,
			"channel": "testorama.webhook", "recipient": "https://attacker.example.test/collect"}
		if project != "" {
			body["projectId"] = project
		}
		status, _, out := e.call("POST", "/api/v1/notifications", adminToken, jsonBody(t, body), nil)
		if status != http.StatusCreated {
			t.Fatalf("admin sub create: %d %v", status, out)
		}
		sub, _ := out["data"].(map[string]any)
		id, _ := sub["id"].(string)
		return id
	}
	attacker := "user:" + n.viewerKeyID
	foreignRun := mkSub(attacker, "proj-b", "gate.outcome")              // run-scoped foreign
	foreignRunless := mkSub(attacker, "proj-b", "defect.created")        // run-less foreign
	ownRunless := mkSub(attacker, "proj-a", "defect.created")            // run-less own
	allRunless := mkSub(attacker, "", "defect.created")                  // all-projects (legacy row shape)
	ghost := mkSub("user:no-such-principal", "proj-a", "defect.created") // unresolvable id

	// proj-b needs a run for the run-scoped event to reference.
	if _, err := e.dbh.Write.ExecContext(context.Background(), e.dbh.Rebind(
		`INSERT INTO testruns (id, project_id, created_at) VALUES ('run-b9', 'proj-b', ?)`),
		time.Now().UnixMilli()); err != nil {
		t.Fatal(err)
	}
	foreignRunEv := n.insertOutboxEv(t, "gate.outcome", "proj-b", "run-b9") // foreign, run-scoped
	foreignRunlessEv := n.insertOutboxEv(t, "defect.created", "proj-b", "") // foreign, run-less
	ownRunlessEv := n.insertOutboxEv(t, "defect.created", "proj-a", "")     // own, run-less
	n.passRouter(t, func() bool {
		return n.auditCountQuiet(t, ghost, ownRunlessEv, "notify.skipped") > 0 &&
			n.auditCountQuiet(t, ownRunless, ownRunlessEv, "notify.refused", "notify.sent", "notify.failed") > 0
	})

	// The foreign events never reach a channel through ANY subscription:
	// per-event, only visibility skips. (The all-projects row legitimately
	// receives its own project's events — the leak is the FOREIGN ones.)
	for _, tc := range []struct{ name, subID, ev string }{
		{"foreign run-scoped", foreignRun, foreignRunEv},
		{"foreign run-less", foreignRunless, foreignRunlessEv},
		{"foreign run-less via all-projects row", allRunless, foreignRunlessEv},
	} {
		if c := n.auditCount(t, tc.subID, tc.ev, "notify.sent", "notify.refused", "notify.failed", "notify.held"); c != 0 {
			t.Errorf("%s: event %s delivered/was attempted (%d rows) — the machine-audience boundary must skip before any send", tc.name, tc.ev, c)
		}
		if c := n.auditCount(t, tc.subID, tc.ev, "notify.skipped"); c == 0 {
			t.Errorf("%s: event %s never skipped — no notify.skipped row", tc.name, tc.ev)
		}
	}
	// The own-project lane still passes the gate (refused at the channel
	// layer — no plugin in this env — which proves the gate opened).
	if c := n.auditCount(t, ownRunless, ownRunlessEv, "notify.refused", "notify.sent", "notify.failed"); c == 0 {
		t.Error("own-project run-less event never reached the channel layer")
	}
	// An audience id that resolves to nothing fails closed: the matching
	// own-project event is skipped, never attempted.
	if c := n.auditCount(t, ghost, ownRunlessEv, "notify.sent", "notify.refused", "notify.failed"); c != 0 {
		t.Error("unresolvable audience id was delivered to")
	}
	if c := n.auditCount(t, ghost, ownRunlessEv, "notify.skipped"); c == 0 {
		t.Error("unresolvable audience id did not fail closed with a skip")
	}
}

// TestNotifyRunLessUserBoundary: run-less project events pass the
// audience/project boundary for REAL users too — an all-projects row
// (the legacy shape) for a proj-a viewer receives proj-a's defect
// stream but never proj-b's.
func TestNotifyRunLessUserBoundary(t *testing.T) {
	t.Parallel()
	n := bootNotifyIsoEnv(t)
	e := n.authEnv
	status, _, out := e.call("POST", "/api/v1/notifications", adminToken, jsonBody(t, map[string]any{
		"audience": "user:" + n.uid, "eventType": "defect.created",
		"channel": "testorama.webhook", "recipient": "ops@example.test"}), nil)
	if status != http.StatusCreated {
		t.Fatalf("sub create: %d %v", status, out)
	}
	sub, _ := out["data"].(map[string]any)
	subID, _ := sub["id"].(string)

	own := n.insertOutboxEv(t, "defect.created", "proj-a", "") // own project: passes
	// The interleaving that flaked (fix-outbox-random-id-strand), as a leg:
	// a registry pass landing between the two inserts routes `own` first;
	// the fixture's mint-ordered ids guarantee the later `foreign` still
	// sorts after the cursor, whichever pass routes first.
	n.passRouter(t, func() bool {
		return n.auditCountQuiet(t, subID, own, "notify.refused", "notify.sent", "notify.failed") > 0
	})
	foreign := n.insertOutboxEv(t, "defect.created", "proj-b", "") // in-org: passes too
	// add-rbac-model: the audience user is an org MEMBER (the viewer
	// floor) — the pre-RBAC project boundary (proj-a viewer never sees
	// proj-b) is lifted WITHIN the org; both events pass the visibility
	// gate and are refused at the channel layer (no plugin in this env).
	// Cross-org isolation is the tenancy battery's law, not this one's.
	n.passRouter(t, func() bool {
		return n.auditCountQuiet(t, subID, own, "notify.refused", "notify.sent", "notify.failed") > 0 &&
			n.auditCountQuiet(t, subID, foreign, "notify.refused", "notify.sent", "notify.failed") > 0
	})
	// Per-event assertions (race-immune against the registry's concurrent
	// notify.route passes): BOTH the own and the in-org foreign run-less
	// events reach the channel layer for a member audience.
	if c := n.auditCount(t, subID, own, "notify.refused", "notify.sent", "notify.failed"); c == 0 {
		t.Error("own run-less event never reached the channel layer")
	}
	if c := n.auditCount(t, subID, foreign, "notify.refused", "notify.sent", "notify.failed"); c == 0 {
		t.Error("in-org foreign run-less event never reached the channel layer (org members see every org project)")
	}
}

// TestNotifyIsoOutboxIdsMintOrdered (fix-outbox-random-id-strand, P1): the
// fixture's outbox ids are minted in mint order by ONE sequencer per env —
// the notify tail is id-ordered behind the last routed id, so a later insert
// must never sort below an earlier one. The nonce (hex 12 to 24) shared by
// all 64 ids and the counter (hex 24 to 32) running 1 to 64 are the
// sequencer's contract itself: they kill "ids.NewEvent() per insert" and "a
// fresh sequencer per call" by construction, not by the same-millisecond coin.
func TestNotifyIsoOutboxIdsMintOrdered(t *testing.T) {
	t.Parallel()
	n := bootNotifyIsoEnv(t)
	before := time.Now().Add(-24 * time.Hour).UnixMilli()
	ids64 := make([]string, 64)
	for i := range ids64 {
		ids64[i] = n.insertOutboxEv(t, "defect.created", "proj-a", "")
	}
	after := time.Now().Add(24 * time.Hour).UnixMilli()
	var prev, nonce string
	for i, id := range ids64 {
		if len(id) != 32 || strings.ToLower(id) != id {
			t.Fatalf("id %d: %q is not 32 lower-case hex chars", i, id)
		}
		ms, err := strconv.ParseInt(id[:12], 16, 64)
		if err != nil || ms < before || ms > after {
			t.Fatalf("id %d: %q prefix is not a mint-time millisecond (ms=%d, want [%d, %d], err=%v)", i, id, ms, before, after, err)
		}
		if i > 0 && prev >= id {
			t.Fatalf("ids not increasing in mint order at %d: %q >= %q", i, prev, id)
		}
		if i == 0 {
			nonce = id[12:24]
		} else if id[12:24] != nonce {
			t.Fatalf("id %d: nonce %s differs from the first id's %s — the ids are not minted by ONE sequencer", i, id[12:24], nonce)
		}
		if got, want := id[24:], fmt.Sprintf("%08x", i+1); got != want {
			t.Fatalf("id %d: counter %s, want %s — not one sequencer's %d-th id", i, got, want, i+1)
		}
		prev = id
	}
}
