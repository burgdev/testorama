// Compare API integration tests (openspec add-report-v3, specs/compare):
// the run-pairing surface end-to-end — the paired-row shape with every
// transition class, the final-attempt pairing (retries + matrix
// siblings), the default-base resolver through the real ingest path,
// and the adversarial tails: cross-project base (404, no leak),
// base==current (refuses honestly), the hidden seam (runs AND results,
// the maintainer ?show=hidden view), scope denials, and cursor paging.
package server_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

// cmpUpload ingests one batch of allure2-shaped results into a fresh
// (auto-finished) run and returns the run id.
func cmpUpload(t *testing.T, e *authEnv, project, ref string, results []map[string]any) string {
	t.Helper()
	raw, _ := json.Marshal(results)
	status, _, b := e.call("POST", "/api/v1/projects/"+project+"/uploads?testrun_ref="+ref, adminToken,
		strings.NewReader(string(raw)), map[string]string{"Content-Type": "application/json"})
	if status != http.StatusOK {
		t.Fatalf("ingest %s: %d %v", ref, status, b)
	}
	id, _ := b["testrunId"].(string)
	if id == "" {
		t.Fatalf("no testrunId in %v", b)
	}
	return id
}

// cmpUploadAlpha is cmpUpload pinned to the alpha project.
func cmpUploadAlpha(t *testing.T, e *authEnv, ref string, results []map[string]any) string {
	return cmpUpload(t, e, "alpha", ref, results)
}

// cmpCaseBody builds one result body.
func cmpCaseBody(historyID, fullName, status, message string, start, stop int64) map[string]any {
	return map[string]any{
		"historyId": historyID, "name": fullName, "fullName": fullName,
		"status": status, "start": start, "stop": stop,
		"statusDetails": map[string]any{"message": message},
	}
}

// cmpRows maps the response data by stableKey→row (for assertions —
// caseId is a hashed row id, the stable key is the human-known one).
func cmpRows(t *testing.T, b map[string]any) map[string]map[string]any {
	t.Helper()
	out := map[string]map[string]any{}
	data, _ := b["data"].([]any)
	for _, it := range data {
		row, _ := it.(map[string]any)
		out[row["stableKey"].(string)] = row
	}
	return out
}

// cmpFinalRID reads the case's final-attempt result id straight from
// the DB (the pairing must answer exactly it).
func cmpFinalRID(t *testing.T, e *authEnv, run, historyID string) (string, string) {
	t.Helper()
	var rid, caseID string
	if err := e.dbh.Read.QueryRowContext(t.Context(), e.dbh.Rebind(
		`SELECT r.id, r.case_id FROM test_results r
		 JOIN test_cases c ON c.id = r.case_id
		 WHERE r.testrun_id = ? AND c.stable_key = ? AND r.is_latest = 1`), run, "hi:"+historyID).
		Scan(&rid, &caseID); err != nil {
		t.Fatalf("final rid for %s in %s: %v", historyID, run, err)
	}
	return rid, caseID
}

func TestComparePairsIT(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "alpha")

	base := cmpUploadAlpha(t, e, "cmp-base", []map[string]any{
		cmpCaseBody("keep", "S.keep", "passed", "", 1000, 1100),
		cmpCaseBody("flip", "S.flip", "passed", "", 1000, 1100),
		cmpCaseBody("heal", "S.heal", "failed", "old bug", 1000, 1100),
		cmpCaseBody("stuck", "S.stuck", "failed", "same bug", 1000, 1100),
		cmpCaseBody("body", "S.body", "passed", "old body", 1000, 1100),
		cmpCaseBody("gone", "S.gone", "passed", "", 1000, 1100),
		// The matrix case's base attempt (same fullName → same case).
		map[string]any{"name": "S.matrix", "fullName": "S.matrix", "status": "passed",
			"start": 1000, "stop": 1050, "parameters": []map[string]any{{"name": "p", "value": "1"}}},
	})
	cur := cmpUploadAlpha(t, e, "cmp-cur", []map[string]any{
		cmpCaseBody("keep", "S.keep", "passed", "", 2000, 2100),
		cmpCaseBody("flip", "S.flip", "failed", "new bug", 2000, 2400),
		cmpCaseBody("heal", "S.heal", "passed", "", 2000, 2100),
		cmpCaseBody("stuck", "S.stuck", "failed", "same bug", 2000, 2100),
		cmpCaseBody("body", "S.body", "passed", "new body", 2000, 2100),
		cmpCaseBody("fresh", "S.fresh", "passed", "", 2000, 2100),
		// Retry chain for "stuck": attempt 1 fails, attempt 2 (final)
		// fails with the same message — one row, still-failing, paired
		// on the final attempt's rid.
		cmpCaseBody("stuck", "S.stuck", "failed", "same bug", 2200, 2250),
		// Matrix siblings: same fullName, no historyId → one case; the
		// second (final) attempt carries the different parameters.
		map[string]any{"name": "S.matrix", "fullName": "S.matrix", "status": "passed",
			"start": 2000, "stop": 2050, "parameters": []map[string]any{{"name": "p", "value": "1"}}},
		map[string]any{"name": "S.matrix", "fullName": "S.matrix", "status": "failed",
			"start": 2100, "stop": 2150, "parameters": []map[string]any{{"name": "p", "value": "2"}},
			"statusDetails": map[string]any{"message": "matrix bug"}},
	})

	status, _, b := e.call("GET", "/api/v1/projects/alpha/testruns/"+cur+"/compare?base="+base+"&limit=100", adminToken, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("compare: %d %v", status, b)
	}
	// Envelope: explicit base named, current echoed, honest paging.
	if bm, _ := b["base"].(map[string]any); bm["id"] != base || bm["resolved"] != "explicit" {
		t.Fatalf("base envelope: %v", bm)
	}
	if cm, _ := b["current"].(map[string]any); cm["id"] != cur {
		t.Fatalf("current envelope: %v", cm)
	}
	if pm, _ := b["page"].(map[string]any); pm["total"] != float64(8) {
		t.Fatalf("page total: %v (want 8 pairs — retries/matrix deduped)", pm)
	}

	rows := cmpRows(t, b)
	want := map[string]struct {
		trans   string
		changed bool
	}{
		"hi:keep":  {"unchanged", false},
		"hi:flip":  {"newly-failing", true},
		"hi:heal":  {"fixed", true},
		"hi:stuck": {"still-failing", true},
		"hi:body":  {"content-changed", true},
		"hi:fresh": {"added", true},
		"hi:gone":  {"removed", true},
	}
	for key, w := range want {
		row, ok := rows[key]
		if !ok {
			t.Fatalf("missing pair %s in %v", key, rows)
		}
		if row["transition"] != w.trans || row["changed"] != w.changed {
			t.Errorf("%s: got (%v,%v) want (%s,%v)", key, row["transition"], row["changed"], w.trans, w.changed)
		}
	}
	// Side shape: {rid,status,duration} against the final attempts.
	flipRID, _ := cmpFinalRID(t, e, cur, "flip")
	if side, _ := rows["hi:flip"]["current"].(map[string]any); side["rid"] != flipRID || side["status"] != "failed" || side["duration"] != float64(400) {
		t.Errorf("flip current side: %+v (rid %s)", side, flipRID)
	}
	if side, _ := rows["hi:flip"]["base"].(map[string]any); side["status"] != "passed" || side["duration"] != float64(100) {
		t.Errorf("flip base side: %+v", side)
	}
	stuckRID, _ := cmpFinalRID(t, e, cur, "stuck")
	if side, _ := rows["hi:stuck"]["current"].(map[string]any); side["rid"] != stuckRID {
		t.Errorf("stuck must pair the FINAL retry attempt %s, got %+v", stuckRID, side)
	}
	// Matrix: exactly ONE row for the case, final attempt, newly-failing.
	matrixKey := ""
	for k := range rows {
		if strings.HasPrefix(k, "fn:") {
			matrixKey = k
		}
	}
	if matrixKey == "" {
		t.Fatal("matrix case row missing")
	}
	if row := rows[matrixKey]; row["transition"] != "newly-failing" {
		t.Errorf("matrix row: %v", row)
	}
	// Delta counts over the whole pairing.
	if dm, _ := b["delta"].(map[string]any); dm["newlyFailing"] != float64(2) || dm["fixed"] != float64(1) ||
		dm["stillFailing"] != float64(1) || dm["contentChanged"] != float64(1) ||
		dm["unchanged"] != float64(1) || dm["added"] != float64(1) || dm["removed"] != float64(1) {
		t.Fatalf("delta: %v", dm)
	}
}

func TestCompareDefaultBaseIT(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "alpha")
	mk := func(ref string, at int64) string {
		id := cmpUploadAlpha(t, e, ref, []map[string]any{cmpCaseBody("c-"+ref, "S."+ref, "passed", "", 1000, 1100)})
		// Deterministic clock: the resolver orders candidates by
		// (created_at, id), never by ingest wall time.
		if _, err := e.dbh.Write.ExecContext(t.Context(), e.dbh.Rebind(
			`UPDATE testruns SET created_at = ? WHERE id = ?`), at, id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	main1 := mk("d-main-1", 1000)
	dev := mk("d-dev", 1500)
	main2 := mk("d-main-2", 2000)
	cur := mk("d-cur", 3000)
	// Branch labels on every result (the resolver's majority fallback).
	for id, br := range map[string]string{main1: "main", dev: "develop", main2: "main", cur: "main"} {
		if _, err := e.dbh.Write.ExecContext(t.Context(), e.dbh.Rebind(
			`INSERT INTO test_labels (lid, result_id, name, value, created_at)
			 SELECT abs(random()), id, 'branch', ?, 1 FROM test_results WHERE testrun_id = ? AND is_latest = 1`), br, id); err != nil {
			t.Fatal(err)
		}
	}

	// Default (branch): the previous finished run on main.
	status, _, b := e.call("GET", "/api/v1/projects/alpha/testruns/"+cur+"/compare", adminToken, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("compare: %d %v", status, b)
	}
	if bm, _ := b["base"].(map[string]any); bm["id"] != main2 || bm["resolved"] != "default" || bm["policy"] != "branch" {
		t.Fatalf("branch default base: %v", bm)
	}

	// Policy all: the newest prior of ANY branch (develop).
	if _, err := e.dbh.Write.ExecContext(t.Context(), e.dbh.Rebind(
		`INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES (?, 'report.history', 'all', 'file')`), cur); err != nil {
		t.Fatal(err)
	}
	if status, _, b = e.call("GET", "/api/v1/projects/alpha/testruns/"+cur+"/compare", adminToken, nil, nil); status != 200 {
		t.Fatalf("all: %d", status)
	}
	if bm, _ := b["base"].(map[string]any); bm["id"] != main2 || bm["policy"] != "all" {
		t.Fatalf("all default base: %v (main2 is the newest prior — develop is older)", bm)
	}
	// Make develop the NEWEST prior: all → develop.
	if _, err := e.dbh.Write.ExecContext(t.Context(), e.dbh.Rebind(
		`UPDATE testruns SET created_at = 2500 WHERE id = ?`), dev); err != nil {
		t.Fatal(err)
	}
	if status, _, b = e.call("GET", "/api/v1/projects/alpha/testruns/"+cur+"/compare", adminToken, nil, nil); status != 200 {
		t.Fatalf("all-2: %d", status)
	}
	if bm, _ := b["base"].(map[string]any); bm["id"] != dev {
		t.Fatalf("all default base after clock move: %v", bm)
	}

	// Baseline policy: develop configured as a baseline merges in.
	if _, err := e.dbh.Write.ExecContext(t.Context(), e.dbh.Rebind(
		`UPDATE testrun_properties SET value = 'baseline' WHERE testrun_id = ? AND key = 'report.history'`), cur); err != nil {
		t.Fatal(err)
	}
	if _, err := e.dbh.Write.ExecContext(t.Context(), e.dbh.Rebind(
		`INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES (?, 'report.history.baselines', '["develop"]', 'file')`), cur); err != nil {
		t.Fatal(err)
	}
	if status, _, b = e.call("GET", "/api/v1/projects/alpha/testruns/"+cur+"/compare", adminToken, nil, nil); status != 200 {
		t.Fatalf("baseline: %d", status)
	}
	if bm, _ := b["base"].(map[string]any); bm["id"] != dev || bm["policy"] != "baseline" {
		t.Fatalf("baseline default base: %v", bm)
	}

	// Hidden prior: skipped; the maintainer view restores it.
	if status, _, _ = e.call("POST", "/api/v1/projects/alpha/testruns/"+dev+"/hide", adminToken,
		strings.NewReader(`{"reason":"bad build"}`), nil); status != 200 {
		t.Fatalf("hide dev: %d", status)
	}
	if status, _, b = e.call("GET", "/api/v1/projects/alpha/testruns/"+cur+"/compare", adminToken, nil, nil); status != 200 {
		t.Fatalf("after hide: %d", status)
	}
	if bm, _ := b["base"].(map[string]any); bm["id"] != main2 {
		t.Fatalf("hidden prior must be skipped: %v", bm)
	}
	if status, _, b = e.call("GET", "/api/v1/projects/alpha/testruns/"+cur+"/compare?show=hidden", adminToken, nil, nil); status != 200 {
		t.Fatalf("show=hidden: %d", status)
	}
	if bm, _ := b["base"].(map[string]any); bm["id"] != dev {
		t.Fatalf("show=hidden must restore the hidden prior: %v", bm)
	}

	// No eligible prior at all: the honest 404 naming the policy.
	if _, err := e.dbh.Write.ExecContext(t.Context(), e.dbh.Rebind(
		`UPDATE testrun_properties SET value = 'release-x' WHERE testrun_id = ? AND key = 'branch'`), cur); err != nil {
		t.Fatal(err)
	}
	// (cur's own branch comes from its result labels; flip them instead.)
	if _, err := e.dbh.Write.ExecContext(t.Context(), e.dbh.Rebind(
		`UPDATE test_labels SET value = 'release-x' WHERE result_id IN (SELECT id FROM test_results WHERE testrun_id = ?)`), cur); err != nil {
		t.Fatal(err)
	}
	if status, _, eb := e.call("GET", "/api/v1/projects/alpha/testruns/"+cur+"/compare", adminToken, nil, nil); status != 404 {
		t.Fatalf("no-eligible-base: %d %v", status, eb)
	} else if eb["error"] != "no-eligible-base" {
		t.Fatalf("no-eligible-base code: %v", eb["error"])
	}
}

func TestCompareAdversarialIT(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "alpha")
	seedProj(t, e.dbh, "beta")
	base := cmpUploadAlpha(t, e, "adv-base", []map[string]any{cmpCaseBody("a", "S.a", "passed", "", 1000, 1100)})
	cur := cmpUploadAlpha(t, e, "adv-cur", []map[string]any{cmpCaseBody("a", "S.a", "failed", "boom", 2000, 2100)})
	other := cmpUpload(t, e, "beta", "adv-beta", []map[string]any{cmpCaseBody("a", "S.a", "passed", "", 1000, 1100)})

	get := func(path, token string) (int, map[string]any) {
		s, _, bb := e.call("GET", path, token, nil, nil)
		return s, bb
	}

	// Cross-project base: plain 404, no oracle which side missed.
	if s, bb := get("/api/v1/projects/alpha/testruns/"+cur+"/compare?base="+other, adminToken); s != 404 {
		t.Fatalf("cross-project base: %d %v", s, bb)
	}
	// base==current refuses honestly.
	if s, bb := get("/api/v1/projects/alpha/testruns/"+cur+"/compare?base="+cur, adminToken); s != 400 || bb["error"] != "base-equals-current" {
		t.Fatalf("base==current: %d %v", s, bb)
	}
	// Unknown ids on either side: 404.
	if s, _ := get("/api/v1/projects/alpha/testruns/nope/compare?base="+base, adminToken); s != 404 {
		t.Fatalf("unknown current: %d", s)
	}
	if s, _ := get("/api/v1/projects/alpha/testruns/"+cur+"/compare?base=nope", adminToken); s != 404 {
		t.Fatalf("unknown base: %d", s)
	}

	// Hidden CURRENT run: 404 without the maintainer view; back with it.
	if s, _, _ := e.call("POST", "/api/v1/projects/alpha/testruns/"+cur+"/hide", adminToken, nil, nil); s != 200 {
		t.Fatalf("hide current: %d", s)
	}
	if s, _ := get("/api/v1/projects/alpha/testruns/"+cur+"/compare?base="+base, adminToken); s != 404 {
		t.Fatalf("hidden current: %d", s)
	}
	if s, b := get("/api/v1/projects/alpha/testruns/"+cur+"/compare?base="+base+"&show=hidden", adminToken); s != 200 {
		t.Fatalf("hidden current show=hidden: %d", s)
	} else if rows := cmpRows(t, b); rows["hi:a"]["transition"] != "newly-failing" {
		t.Fatalf("hidden current pairing: %v", rows)
	}
	if s, _, _ := e.call("POST", "/api/v1/projects/alpha/testruns/"+cur+"/unhide", adminToken, nil, nil); s != 200 {
		t.Fatal("unhide current")
	}

	// Hidden BASE run: 404; show=hidden pairs it again.
	if s, _, _ := e.call("POST", "/api/v1/projects/alpha/testruns/"+base+"/hide", adminToken, nil, nil); s != 200 {
		t.Fatal("hide base")
	}
	if s, _ := get("/api/v1/projects/alpha/testruns/"+cur+"/compare?base="+base, adminToken); s != 404 {
		t.Fatalf("hidden base: %d", s)
	}
	if s, _ := get("/api/v1/projects/alpha/testruns/"+cur+"/compare?base="+base+"&show=hidden", adminToken); s != 200 {
		t.Fatalf("hidden base show=hidden: %d", s)
	}
	if s, _, _ := e.call("POST", "/api/v1/projects/alpha/testruns/"+base+"/unhide", adminToken, nil, nil); s != 200 {
		t.Fatal("unhide base")
	}

	// Hidden RESULT: the pair falls back to base-only (removed); the
	// maintainer view pairs it again.
	rid, _ := cmpFinalRID(t, e, cur, "a")
	if s, _, _ := e.call("POST", "/api/v1/projects/alpha/testruns/"+cur+"/results/"+rid+"/hide", adminToken, nil, nil); s != 200 {
		t.Fatalf("hide result: %d", s)
	}
	s, b := get("/api/v1/projects/alpha/testruns/"+cur+"/compare?base="+base, adminToken)
	if s != 200 {
		t.Fatalf("after result hide: %d", s)
	}
	if rows := cmpRows(t, b); rows["hi:a"]["transition"] != "removed" {
		t.Fatalf("hidden result must leave the base-only pair: %v", rows["hi:a"])
	}
	if s, b = get("/api/v1/projects/alpha/testruns/"+cur+"/compare?base="+base+"&show=hidden", adminToken); s != 200 {
		t.Fatalf("result show=hidden: %d", s)
	}
	if rows := cmpRows(t, b); rows["hi:a"]["transition"] != "newly-failing" {
		t.Fatalf("maintainer view must pair the hidden result: %v", rows["hi:a"])
	}

	// Viewer role reads compare (read:* covers results:read); a key
	// without results:read is refused with the scope named.
	uid := apiCreateUser(t, e, "cmpviewer", "password-one", false)
	apiSetRole(t, e, "/api/v1/admin/users/"+uid+"/roles/alpha", "viewer", "")
	vtok := loginAs(t, e, "cmpviewer", "password-one")
	if s, _ := get("/api/v1/projects/alpha/testruns/"+cur+"/compare?base="+base, vtok); s != 200 {
		t.Fatalf("viewer compare: %d", s)
	}
	if s, _ := get("/api/v1/projects/alpha/testruns/"+cur+"/compare?base="+base+"&show=hidden", vtok); s != 200 {
		t.Fatalf("viewer show=hidden is ignored (ordinary view), not an error: %d", s)
	}
	_, narrow := e.createKey(`{"name": "no-compare", "scopes": ["testruns:read"]}`)
	if s, bb := get("/api/v1/projects/alpha/testruns/"+cur+"/compare?base="+base, narrow); s != 403 {
		t.Fatalf("narrow key: %d %v", s, bb)
	}

	// Cursor paging: walk every page, no dupes, tamper refuses.
	var seen []string
	cursor := ""
	for i := 0; ; i++ {
		path := "/api/v1/projects/alpha/testruns/" + cur + "/compare?base=" + base + "&limit=1"
		if cursor != "" {
			path += "&cursor=" + cursor
		}
		s, bb := get(path, adminToken)
		if s != 200 {
			t.Fatalf("page %d: %d %v", i, s, bb)
		}
		data, _ := bb["data"].([]any)
		for _, it := range data {
			seen = append(seen, it.(map[string]any)["stableKey"].(string))
		}
		links, _ := bb["links"].(map[string]any)
		next, _ := links["next"].(string)
		if next == "" {
			break
		}
		if i > 10 {
			t.Fatal("cursor walk does not terminate")
		}
		// links.next is a ready-made URL — follow it verbatim.
		s2, b2 := get(next, adminToken)
		if s2 != 200 {
			t.Fatalf("next link: %d %v", s2, b2)
		}
		data2, _ := b2["data"].([]any)
		for _, it := range data2 {
			seen = append(seen, it.(map[string]any)["stableKey"].(string))
		}
		links2, _ := b2["links"].(map[string]any)
		next2, _ := links2["next"].(string)
		if next2 == "" {
			break
		}
		cursor = strings.TrimPrefix(next2, "/api/v1/projects/alpha/testruns/"+cur+"/compare?")
		_ = next
	}
	if len(seen) != 1 || seen[0] != "hi:a" {
		// one case in this fixture → exactly one pair across all pages
		t.Fatalf("cursor walk: %v", seen)
	}
	if s, bb := get("/api/v1/projects/alpha/testruns/"+cur+"/compare?base="+base+"&cursor=%21%21bad", adminToken); s != 400 || bb["error"] != "bad-cursor" {
		t.Fatalf("tampered cursor: %d %v", s, bb)
	}
	// Bad limit guard.
	if s, bb := get("/api/v1/projects/alpha/testruns/"+cur+"/compare?base="+base+"&limit=zero", adminToken); s != 400 || bb["error"] != "bad-limit" {
		t.Fatalf("bad limit: %d %v", s, bb)
	}
}

// TestCompareCursorPinsDefaultBaseIT pins the cursor pin: links.next
// carries ?base=<resolved> whenever the DEFAULT base was used, so a run
// landing mid-walk (created between base and current) cannot drift the
// pairing — page 2+ pairs the page-1 base instead of re-resolving and
// dying on the cursor fingerprint (400 bad-cursor).
func TestCompareCursorPinsDefaultBaseIT(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "alpha")
	three := []map[string]any{
		cmpCaseBody("p0", "S.p0", "passed", "", 1000, 1100),
		cmpCaseBody("p1", "S.p1", "failed", "bug", 1000, 1100),
		cmpCaseBody("p2", "S.p2", "passed", "", 1000, 1100),
	}
	mk := func(ref string, at int64) string {
		id := cmpUploadAlpha(t, e, ref, three)
		if _, err := e.dbh.Write.ExecContext(t.Context(), e.dbh.Rebind(
			`UPDATE testruns SET created_at = ? WHERE id = ?`), at, id); err != nil {
			t.Fatal(err)
		}
		if _, err := e.dbh.Write.ExecContext(t.Context(), e.dbh.Rebind(
			`INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES (?, 'branch', 'main', 'file')`), id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	main2 := mk("pin-main-2", 2000) // ← the default base for cur
	cur := mk("pin-cur", 3000)

	// Page 1 (limit 1): default-resolved base + a next link that must
	// pin it.
	s1, _, b1 := e.call("GET", "/api/v1/projects/alpha/testruns/"+cur+"/compare?limit=1", adminToken, nil, nil)
	if s1 != http.StatusOK {
		t.Fatalf("page 1: %d %v", s1, b1)
	}
	if bm, _ := b1["base"].(map[string]any); bm["id"] != main2 || bm["resolved"] != "default" {
		t.Fatalf("page 1 base: %v", bm)
	}
	links1, _ := b1["links"].(map[string]any)
	next1, _ := links1["next"].(string)
	if next1 == "" {
		t.Fatal("page 1 must have a next link")
	}
	if !strings.Contains(next1, "base="+main2) {
		t.Fatalf("links.next must pin the resolved base: %s", next1)
	}
	if pm, _ := b1["page"].(map[string]any); pm["total"] != float64(3) {
		t.Fatalf("page.total counts pairs: %v", pm)
	}

	// Mid-walk drift: a new finished run lands BETWEEN base and current
	// — the default resolver would now pick IT for cur.
	_ = mk("pin-drift", 2500)

	// Follow the pinned link verbatim: 200, the SAME base, the walk
	// continues (no fingerprint 400, no re-resolution to the drift run).
	s2, _, b2 := e.call("GET", next1, adminToken, nil, nil)
	if s2 != http.StatusOK {
		t.Fatalf("pinned page 2: %d %v (the cursor fingerprint would kill a drifted base)", s2, b2)
	}
	if bm, _ := b2["base"].(map[string]any); bm["id"] != main2 || bm["resolved"] != "explicit" {
		t.Fatalf("page 2 base must stay pinned to %s, got %v", main2, bm)
	}
	// The walk is coherent: the two limit-1 pages carry distinct pairs.
	seen := map[string]bool{}
	for _, bb := range []map[string]any{b1, b2} {
		for _, it := range bb["data"].([]any) {
			seen[it.(map[string]any)["stableKey"].(string)] = true
		}
	}
	if len(seen) != 2 {
		t.Fatalf("two limit-1 pages must carry 2 distinct pairs, got %v", seen)
	}
}
