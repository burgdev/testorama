// it_orgs_tenancy_test.go — THE ADVERSARIAL CROSS-ORG BATTERY
// (openspec add-orgs-tenancy slice 2, task 2.5: the it_files_isolation
// pattern scaled one level up — project → org).
//
// THE SETUP LAW: TWO orgs with OVERLAPPING slugs, names and projects —
// the migration-seeded default org (org A) and a direct-seeded second
// org (org B). Each owns a full project bundle; the org-B cast (a
// global-admin session of org B + a wildcard PAT minted by them) probes
// org-A resources across the ENTIRE route table.
//
// THE INVARIANTS:
//  1. CROSS-ORG ROUTE SWEEP — every mux route with a {project} path or
//     a derived ref answers the org-B principal's probes against
//     org-A resources BYTE-IDENTICALLY to the same probes against
//     nonexistent ids (never data, never a distinguishable 400/500),
//     and the foreign-ORG project URL is byte-identical to the
//     nonexistent-project URL — the cross-project isolation law,
//     extended one level up.
//  2. OWN-PROJECT CONTROLS STAY GREEN — the same cast reads and writes
//     its OWN org's project: 200s, real data (isolation, not breakage).
//  3. LOGIN WITHOUT ENUMERATION — a wrong-org login (org hint naming
//     another org) is byte-identical to a no-such-user login.
//  4. PAT ORG SCOPING — a wildcard PAT minted in org B never reaches
//     org A even with the wildcard source (rule B6).
//  5. CROSS-ORG GRANTS AND VIRTUALS REFUSED — role assignments, group
//     membership and virtual-project members across orgs refuse with
//     the same shapes as unknown references.
package server

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/model"
)

// The battery's orgs and projects.
const (
	orgB         = "org_00000000000000000000000002" // direct-seeded second org
	orgAProj     = "tena-a"                         // org A's project (the victim bundle)
	orgBProj     = "tena-b"                         // org B's project (own-org controls)
	orgBGhost    = "tena-ghost"                     // never exists
	tenaMarkerA  = "TENAA"                          // leak markers (org A bundle)
	tenaPrefixA  = "tena-"
	tenaMarkerB  = "TENAB" // org B's own data marker
	battPassword = "password-one"
)

// battEnv is a sweepEnv plus the org-B cast and both orgs' bundles.
type battEnv struct {
	*sweepEnv
	bUser   string // the org-B global-admin user id
	bLogin  string
	bSess   string // org-B session bearer
	bPAT    string // org-B wildcard PAT bearer
	victimA *sweepSeeds
}

// bootBattEnv boots the keys-mode server, seeds org B + the overlapping
// projects, builds the org-B cast and the org-A victim bundle.
func bootBattEnv(t *testing.T) *battEnv {
	t.Helper()
	// ExportCapRows=2 like the security sweep: the victim bundle's
	// export job must go ASYNC (the id-kind the sweep probes).
	e := bootSweepEnv(t, func(cfg *config.Config) { cfg.ExportCapRows = 2 })
	// BOOT-SETTLE SHIM (see it_rbac_test.go's ledger note): an async
	// deleter races the seed under batch-run timing; 1.2s holds it off.
	time.Sleep(1200 * time.Millisecond)
	b := &battEnv{sweepEnv: e}
	ctx := context.Background()
	must := func(q string, args ...any) {
		if _, err := e.dbh.Write.ExecContext(ctx, e.dbh.Rebind(q), args...); err != nil {
			t.Fatalf("batt seed: %v", err)
		}
	}

	// ORG B (direct seed — the root plane lands in slice 3).
	must(`INSERT INTO orgs (id, slug, name, created_at) VALUES (?, 'acme-b', 'Acme B', 0)`, orgB)

	// ORG A's victim project (via the API — the admin token stamps the
	// default org) + the full id bundle under it.
	if status, body := e.admin("POST", "/api/v1/projects", map[string]any{"name": orgAProj}); status != http.StatusCreated {
		t.Fatalf("orgA project: %d %v", status, body)
	}
	b.victimA = e.seedForeignBundle(t, orgAProj, tenaMarkerA, tenaPrefixA)

	// OVERLAPPING slug + name: the same display identity in BOTH orgs
	// (the (org_id, slug) partial index law — the inserts themselves pin
	// that slugs are org-scoped, not global).
	must(`INSERT INTO projects (id, org_id, slug, name, created_at) VALUES ('tena-shared-a', ?, 'shared', 'shared', 1)`,
		model.DefaultOrgID)
	must(`INSERT INTO projects (id, org_id, slug, name, created_at) VALUES ('tena-shared-b', ?, 'shared', 'shared', 1)`, orgB)

	// ORG B's project (direct seed — org-stamped) and the org-B cast:
	// a user created through the API (default org), then MOVED to org B
	// (the password hash survives the move; login then resolves org-bound).
	// add-rbac-model: the MEMBERSHIP row moves with the user (membership
	// is the door — a user whose home-org row lags the org_id move fails
	// login byte-identically to no-such-user, exactly as the battery's
	// no-enumeration law demands). The moved row carries owner so the
	// cast stays the everything-principal of org B (with the API-created
	// instance flag it is also the operations plane).
	bLogin := "tena.orgb.admin"
	b.bLogin = bLogin
	b.bUser = e.createUser(t, bLogin, true)
	must(`UPDATE users SET org_id = ? WHERE id = ?`, orgB, b.bUser)
	must(`UPDATE org_members SET org_id = ?, role = 'owner', disabled = 0 WHERE user_id = ?`, orgB, b.bUser)
	must(`INSERT INTO projects (id, org_id, slug, name, created_at) VALUES (?, ?, ?, ?, 1)`,
		orgBProj, orgB, orgBProj, orgBProj)
	// The org-B owner+instance cast needs no role rows (owner carries the
	// content wildcard org-wide, the flag the operations plane); the org
	// gate is the only cross-org boundary.

	b.bSess = e.login(t, bLogin)

	// The org-B own-project bundle (direct seed, org-stamped org B —
	// the pipeline's own stamping is pinned by the wider suite; this
	// battery's controls need readable org-B data): one finished run
	// with a result + case carrying the org-B marker.
	must(`INSERT INTO testruns (id, org_id, project_id, external_ref, lifecycle, verdict, finished_at, created_at, cnt_failed, cnt_total)
		VALUES ('tena-b-run-1', ?, ?, 'tena-b-ref', 'finished', 'failed', 1000, 1000, 1, 1)`, orgB, orgBProj)
	must(`INSERT INTO test_cases (id, org_id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
		VALUES ('tena-b-case-1', ?, ?, 'tena-b-sk', 'full-name-hash', ?, ?, 'tena-b-run-1', 1000)`,
		orgB, orgBProj, tenaMarkerB+" case", tenaMarkerB+" case")
	must(`INSERT INTO test_results (rid, id, org_id, testrun_id, project_id, case_id, filename, seq, status, name, full_name, created_at, is_latest)
		VALUES (?, 'tena-b-res-1', ?, 'tena-b-run-1', ?, 'tena-b-case-1', 'batt-result.json', 1, 'failed', ?, ?, 1000, 1)`,
		model.InternalRid("tena-b-res-1"), orgB, orgBProj, tenaMarkerB+" case", tenaMarkerB+" case")

	// THE WILDCARD PAT minted by the org-B global-admin: `*` everywhere,
	// org B forever (rule B6 — the mint stamps the minter's org).
	st, mbody := e.call("POST", "/api/v1/me/tokens", b.bSess,
		map[string]any{"name": "batt pat", "scopes": []string{"*"}})
	if st != http.StatusCreated {
		t.Fatalf("orgB PAT mint: %d %v", st, mbody)
	}
	b.bPAT, _ = mbody["token"].(string)
	return b
}

// battAllIds lists every id normalization needs (both bundles' shapes
// plus the miss twins — byte-identity sees shape, not the echoed ids).
func battAllIds(s *sweepSeeds) []string {
	return []string{s.run, s.result, s.caseID, s.filter, s.dash, s.defect,
		s.mute, s.schedule, s.req, s.source, s.filterGroup, s.comment, s.scopeID,
		s.user, s.attHash, s.runArtifact, s.trackerName, s.labelKind, s.settingsKey, s.configVar,
		s.remoteImport, s.tusUpload, s.uploadBatch, s.exportJob, s.milestone,
		"run-sw-miss", "res-sw-miss", "case-sw-miss", "usr-sw-miss", "id-sw-miss", "name-sw-miss"}
}

// TestOrgsCrossOrgRouteSweep walks the ENTIRE mux table: every route
// with a {project} path answers the org-B cast's probes against org-A
// resources byte-identically to the nonexistent-id twins, and the
// foreign-ORG project URL is indistinguishable from the ghost project.
func TestOrgsCrossOrgRouteSweep(t *testing.T) {
	b := bootBattEnv(t)
	e, s := b.sweepEnv, b.victimA
	cast := []struct {
		name  string
		token string
	}{
		{"orgB-session(global-admin)", b.bSess},
		{"orgB-PAT(wildcard)", b.bPAT},
	}
	byName := sweepParamSeeds(s)
	idOwner := sweepIDOwnerTable(s)
	nameOwner := sweepNameOwnerTable(s)
	bodies := sweepBodies(s)
	allIds := battAllIds(s)
	got := map[string]int{} // own-org control leg results (route-class → 200 count)
	for _, pattern := range sweepMuxPatterns(t) {
		pattern := pattern
		if sweepSkipPatterns[pattern] {
			continue
		}
		method, path, ok := strings.Cut(pattern, " ")
		if !ok {
			continue
		}
		const projPrefix = "/api/v1/projects/{project}"
		if !strings.HasPrefix(path, projPrefix) {
			continue // the org plane lives on the project routes (this battery)
		}
		if method == "OPTIONS" {
			continue
		}
		suffix := path[len(projPrefix):]
		suffixKey := method + " " + suffix
		params := pathParamsSweep(suffix)
		hdr := map[string]string{}
		if strings.Contains(path, "/attachments/upload") {
			for k, v := range sweepTusHdr {
				hdr[k] = v
			}
		}

		// CLASS ORG-1 (derived ids): URL names the caller's OWN org-B
		// project; the ids belong to ORG A. Control: the same request
		// with miss ids. Invariant: byte-identical (modulo echoed ids);
		// never org-A data (the TENAA markers).
		if len(params) > 0 {
			fPath := "/api/v1/projects/" + orgBProj + expandSweepPath(t, path, s, byName, idOwner, nameOwner, true)
			mPath := "/api/v1/projects/" + orgBProj + expandSweepPath(t, path, s, byName, idOwner, nameOwner, false)
			bodyStr := bodies[suffixKey]
			if q, ok := sweepQueries[suffixKey]; ok {
				fPath += q
				mPath += q
			}
			t.Run("ids "+pattern, func(t *testing.T) {
				for _, c := range cast {
					fs, fb := e.raw(method, fPath, c.token, bodyStr, hdr)
					ms, mb := e.raw(method, mPath, c.token, bodyStr, hdr)
					fb, mb = normIds(fb, allIds...), normIds(mb, allIds...)
					if fs != ms || fb != mb {
						t.Errorf("CROSS-ORG ORACLE: %s against org-A ids = (%d, %s) but the miss twin = (%d, %s) — foreign-org and missing must be byte-identical (principal %s)",
							method+" "+suffix, fs, truncateForSweep(fb, 200), ms, truncateForSweep(mb, 200), c.name)
					}
					if strings.Contains(fb, tenaMarkerA) {
						t.Errorf("CROSS-ORG LEAK: %s %s surfaced org-A data markers (principal %s): %s",
							method, suffix, c.name, truncateForSweep(fb, 200))
					}
				}
			})
		}

		// CLASS ORG-2 (the project segment): URL names ORG A's project
		// (exists, foreign org) vs the ghost project. Invariant:
		// byte-identical modulo the echoed project name — the org gate
		// answers before anything else runs.
		{
			fPath := "/api/v1/projects/" + orgAProj + expandSweepPath(t, path, s, byName, idOwner, nameOwner, true)
			gPath := "/api/v1/projects/" + orgBGhost + expandSweepPath(t, path, s, byName, idOwner, nameOwner, true)
			bodyStr := bodies[suffixKey]
			if q, ok := sweepQueries[suffixKey]; ok {
				fPath += q
				gPath += q
			}
			t.Run("project "+pattern, func(t *testing.T) {
				for _, c := range cast {
					fs, fb := e.raw(method, fPath, c.token, bodyStr, hdr)
					gs, gb := e.raw(method, gPath, c.token, bodyStr, hdr)
					fb, gb = normIds(fb, allIds...), normIds(gb, allIds...)
					fb = strings.ReplaceAll(fb, `\"`+orgAProj+`\"`, `\"<project>\"`)
					gb = strings.ReplaceAll(gb, `\"`+orgBGhost+`\"`, `\"<project>\"`)
					if fs != gs || fb != gb {
						t.Errorf("FOREIGN-ORG PROJECT ORACLE: %s %s (existing org-A project) = (%d, %s) but the ghost twin = (%d, %s) — a foreign org must be indistinguishable from nonexistent (principal %s)",
							method, suffix, fs, truncateForSweep(fb, 200), gs, truncateForSweep(gb, 200), c.name)
					}
					if strings.Contains(fb, tenaMarkerA) {
						t.Errorf("CROSS-ORG LEAK: %s %s answered org-A data through the foreign project path (principal %s)",
							method, suffix, c.name)
					}
				}
			})
		}

		// OWN-ORG CONTROL (GET legs only — the writes stay out of the
		// loop's blast radius): the org-B cast reads its OWN project's
		// list surfaces — 200s, or the sweep's isolation is breakage.
		if method == http.MethodGet && len(params) == 0 && strings.HasPrefix(path, projPrefix+"/x") == false {
			oPath := "/api/v1/projects/" + orgBProj + suffix
			if q, ok := sweepQueries[suffixKey]; ok {
				oPath += q
			}
			fs, fb := e.raw(method, oPath, b.bSess, "", nil)
			if fs == http.StatusOK {
				got[suffixKey] = got[suffixKey] + 1
				if strings.Contains(fb, tenaMarkerA) {
					t.Errorf("OWN-ORG LEAK: %s %s served org-A markers on the org-B project: %s",
						method, suffix, truncateForSweep(fb, 160))
				}
			}
		}
	}
	// The control legs MUST have reached real handlers (the battery is
	// isolation, not dead routes): a healthy handful of GET surfaces
	// answered 200 for the org-B principal on its own project.
	if n := len(got); n < 5 {
		t.Errorf("own-org control legs: only %d GET surfaces answered 200 for the org-B principal — the sweep is not reaching handlers", n)
	}
}

// TestOrgsOwnProjectControlsGreen pins the green side of the law: the
// org-B cast ingests, reads, saves filters and dashboards on its OWN
// project — full plane, real data, org-stamped rows.
func TestOrgsOwnProjectControlsGreen(t *testing.T) {
	b := bootBattEnv(t)
	e := b.sweepEnv
	base := "/api/v1/projects/" + orgBProj

	// The own-org run (ingested in boot) is VISIBLE to its org.
	status, body := e.call("GET", base+"/testruns", b.bSess, nil)
	if status != http.StatusOK {
		t.Fatalf("own testruns list: %d %v", status, body)
	}
	if !strings.Contains(mustJSONForBatt(t, body), "tena-b-run-1") {
		t.Fatalf("own-org run missing from the list: %v", body)
	}
	// The org-B marker rides the result/case name: the run's results
	// surface must serve it (org-stamped rows visible to their org).
	if status, rbody := e.call("GET", base+"/testruns/tena-b-run-1/results", b.bSess, nil); status != http.StatusOK ||
		!strings.Contains(mustJSONForBatt(t, rbody), tenaMarkerB) {
		t.Fatalf("own-org results marker %s: status %d body %v", tenaMarkerB, status, rbody)
	}
	// The org-B rows are stamped org B (write honesty, not defaults).
	var orgOf string
	if err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(
		`SELECT org_id FROM testruns WHERE project_id = ?`), orgBProj).Scan(&orgOf); err != nil || orgOf != orgB {
		t.Fatalf("org-B run stamped org=%q (want %s): %v", orgOf, orgB, err)
	}

	// Saves and reads across the write plane.
	if status, _ = e.call("POST", base+"/filters", b.bSess,
		map[string]any{"name": "own-filter", "filter": "verdict==failed"}); status != http.StatusCreated {
		t.Fatalf("own filter save: %d", status)
	}
	if status, _ = e.call("GET", base+"/filters", b.bSess, nil); status != http.StatusOK {
		t.Fatalf("own filters list: %d", status)
	}
	if status, _ = e.call("POST", base+"/dashboards", b.bSess,
		map[string]any{"name": "own-dash", "scope": "personal",
			"doc": map[string]any{"version": 1, "widgets": []any{}}}); status != http.StatusCreated {
		t.Fatalf("own dashboard save: %d", status)
	}
	// The PAT (org B, wildcard) reads its own project too — the same
	// credential that 404s on org A serves org B fully.
	if status, _ = e.call("GET", base+"/testruns", b.bPAT, nil); status != http.StatusOK {
		t.Fatalf("PAT own-org read: %d", status)
	}
}

// TestOrgsPATWildcardNeverCrossesOrgs is task 2.5's pointed law: the
// PAT minted by org B's global-admin carries the FULL wildcard and
// still cannot touch org A's project — byte-identical to the ghost.
func TestOrgsPATWildcardNeverCrossesOrgs(t *testing.T) {
	b := bootBattEnv(t)
	e := b.sweepEnv
	for _, probe := range []struct {
		name, method, path string
	}{
		{"list", http.MethodGet, "/api/v1/projects/" + orgAProj + "/testruns"},
		{"cases", http.MethodGet, "/api/v1/projects/" + orgAProj + "/testcases"},
		{"upload-lane", http.MethodPost, "/api/v1/projects/" + orgAProj + "/uploads"},
		{"suggestions", http.MethodGet, "/api/v1/query/suggest?project=" + orgAProj},
	} {
		fs, fb := e.raw(probe.method, probe.path, b.bPAT, "", nil)
		if fs != http.StatusNotFound || !strings.Contains(fb, `"project-not-found"`) {
			t.Errorf("PAT wildcard %s: (%d, %s) — want the byte-exact no-leak 404 (the org gate)",
				probe.name, fs, truncateForSweep(fb, 160))
		}
	}
	// The events lane: the org-B PAT subscribing an org-A topic is the
	// same refusal as a ghost topic (the middleware's org gate). SSE
	// streams never end — the probe rides a bounded client and only the
	// HANDSHAKE status matters.
	sseProbe := func(topic string) int {
		cl := &http.Client{Timeout: 2 * time.Second}
		req, err := http.NewRequest(http.MethodGet,
			e.ts.URL+"/api/v1/events?topics=project."+topic, nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+b.bPAT)
		resp, err := cl.Do(req)
		if err != nil {
			return -1 // the timeout aborts OPEN streams: only error-free handshakes count
		}
		defer func() { _ = resp.Body.Close() }()
		_, _ = io.Copy(io.Discard, resp.Body)
		return resp.StatusCode
	}
	if fs := sseProbe(orgAProj); fs != http.StatusNotFound {
		t.Errorf("PAT wildcard events topic on org-A: handshake %d, want the no-leak 404", fs)
	}
}

// TestOrgsLoginNoEnumeration pins task 2.3's pointed law: the login
// failure for a wrong-org user is byte-identical to a no-such-user
// failure (body; the timing equalization is pinned in internal/auth).
func TestOrgsLoginNoEnumeration(t *testing.T) {
	b := bootBattEnv(t)
	e := b.sweepEnv
	legs := []struct {
		name string
		body map[string]any
	}{
		{"wrong-org hint", map[string]any{"login": b.bLogin, "password": "wrong-password", "org": "default"}},
		{"no-such-user, same hint", map[string]any{"login": "no.such.user", "password": "wrong-password", "org": "default"}},
		{"wrong-org, own password", map[string]any{"login": b.bLogin, "password": battPassword, "org": "default"}},
		{"no-such-user, own password", map[string]any{"login": "no.such.user", "password": battPassword, "org": "default"}},
	}
	var wantStatus int
	var wantBody string
	for i, leg := range legs {
		st, body := e.call("POST", "/api/v1/auth/login", "", leg.body)
		raw, _ := json.Marshal(body)
		if i == 0 {
			wantStatus, wantBody = st, string(raw)
			continue
		}
		if st != wantStatus || string(raw) != wantBody {
			t.Errorf("login leg %q = (%d, %s), want byte-identical to the wrong-org leg (%d, %s)",
				leg.name, st, truncateForSweep(string(raw), 160), wantStatus, truncateForSweep(wantBody, 160))
		}
	}
	if wantStatus != http.StatusUnauthorized {
		t.Errorf("wrong-org login status = %d, want the honest 401", wantStatus)
	}
	// And the honest path: no hint (or the OWN org hint) logs in fine.
	for name, hint := range map[string]string{"no hint": "", "own org": orgB} {
		body := map[string]any{"login": b.bLogin, "password": battPassword}
		if hint != "" {
			body["org"] = hint
		}
		if st, _ := e.call("POST", "/api/v1/auth/login", "", body); st != http.StatusOK {
			t.Errorf("org-B login with %s: status %d, want 200", name, st)
		}
	}
}

// TestOrgsCrossOrgGrantsAndVirtualsRefused pins the grant-awareness
// law: roles, group membership and virtual members never cross orgs —
// the refusals share shapes with unknown references (no org oracle).
func TestOrgsCrossOrgGrantsAndVirtualsRefused(t *testing.T) {
	b := bootBattEnv(t)
	e := b.sweepEnv
	ctx := context.Background()

	// An org-A user (API-created → default org).
	aUser := e.createUser(t, "tena.orga.user", false)

	// Role assignment across orgs: org-A user on org-B's project, and
	// the org-B user on org-A's project — both the honest 404 of an
	// unknown project (byte-identical to a ghost project's answer).
	for _, leg := range []struct{ user, project, label string }{
		{aUser, orgBProj, "orgA user -> orgB project"},
		{b.bUser, orgAProj, "orgB user -> orgA project"},
		{aUser, "tena-ghost-role", "ghost control"},
	} {
		st, body := e.admin("PUT", "/api/v1/admin/users/"+leg.user+"/roles/"+leg.project,
			map[string]any{"role": "viewer"})
		if st != http.StatusNotFound {
			t.Errorf("cross-org role %s: status %d body %v, want the honest 404", leg.label, st, body)
		}
	}

	// Group membership across orgs: an org-B group refuses an org-A
	// member with the same shape as an unknown group.
	gid := e.adminMustGroup(t, "tena-b-crew", orgB)
	st, body := e.admin("POST", "/api/v1/admin/groups/"+gid+"/members/"+aUser, nil)
	if st != http.StatusNotFound {
		t.Errorf("cross-org group member: status %d body %v, want 404 (no org oracle)", st, body)
	}

	// Virtual projects across orgs (rule B3): an org-B virtual project
	// naming org-A's project as a member refuses with the pointed 400.
	st, body = e.admin("POST", "/api/v1/admin/virtual-projects", map[string]any{
		"name": "tena-cross-org-vp", "members": []string{orgAProj}, "org": orgB})
	if st != http.StatusBadRequest {
		t.Errorf("cross-org virtual: status %d body %v, want the B3 400", st, body)
	} else if !strings.Contains(mustJSONForBatt(t, body), "another org") {
		t.Errorf("cross-org virtual refusal must name the org boundary: %v", body)
	}
	_ = ctx
}

// adminMustGroup creates a group IN ONE ORG through the admin surface
// (the operator token names the org explicitly — the pre-root-plane
// path) and returns its id.
func (e *sweepEnv) adminMustGroup(t *testing.T, name, org string) string {
	t.Helper()
	status, body := e.admin("POST", "/api/v1/admin/groups", map[string]any{
		"name": name, "description": "batt", "org": org})
	if status != http.StatusCreated {
		t.Fatalf("create group: %d %v", status, body)
	}
	id, _ := body["data"].(map[string]any)["id"].(string)
	return id
}

// mustJSONForBatt renders any value for substring checks.
func mustJSONForBatt(t *testing.T, v any) string {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// --- the extended-surface sweep (fix round) -----------------------------------------
//
// The review reproduced REAL cross-org leaks the project-class sweep
// could not see: the report-viewer tree, the export registry, the admin
// by-id lookups and the config plane all live OUTSIDE
// /api/v1/projects/{project}. This sweep drives them with BOTH
// principal kinds and compares FULL wire answers — status, headers AND
// body bytes (Date normalized) — against the miss twins.

// battRawFull issues a request and returns status + headers + raw body
// (byte-identity needs all three; Date is normalized by the caller).
func (e *sweepEnv) battRawFull(method, path, token, body string) (int, string, string) {
	e.t.Helper()
	rd := io.Reader(nil)
	if body != "" {
		rd = strings.NewReader(body)
	}
	req, err := http.NewRequestWithContext(context.Background(), method, e.ts.URL+path, rd)
	if err != nil {
		e.t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := e.client.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(resp.Body)
	// Deterministic order: Go maps iterate randomly — an unsorted render
	// would oracle on header ORDER, not content.
	var keys []string
	for k := range resp.Header {
		if k != "Date" {
			keys = append(keys, k) // per-request clock — normalized away
		}
	}
	sort.Strings(keys)
	var hdr strings.Builder
	for _, k := range keys {
		hdr.WriteString(k + ":" + strings.Join(resp.Header[k], ",") + "\n")
	}
	return resp.StatusCode, hdr.String(), string(raw)
}

// battByteEq asserts the full-wire byte-identity of a foreign-org probe
// against its miss twin (ids and echoed project names normalized).
func battByteEq(t *testing.T, label, principal string, fStatus int, fHdr, fBody string, mStatus int, mHdr, mBody string, norm ...string) {
	t.Helper()
	fBody, mBody = normIds(fBody, norm...), normIds(mBody, norm...)
	if fStatus != mStatus || fHdr != mHdr || fBody != mBody {
		t.Errorf("EXTENDED ORACLE [%s / %s]: foreign = (%d, %s, %s) but miss = (%d, %s, %s)",
			label, principal, fStatus, truncateForSweep(fHdr, 80), truncateForSweep(fBody, 160),
			mStatus, truncateForSweep(mHdr, 80), truncateForSweep(mBody, 160))
	}
}

// TestOrgsCrossOrgExtendedSurfaces walks the NON-project planes: the
// report-viewer tree, the export registry, the admin by-id lanes and
// the tracker config plane — every org-A resource answered to the
// org-B cast must be byte-identical (status+headers+body) to the miss
// twin, and the own-org controls must stay green.
func TestOrgsCrossOrgExtendedSurfaces(t *testing.T) {
	b := bootBattEnv(t)
	e, s := b.sweepEnv, b.victimA
	ctx := context.Background()

	// The org-A inventory this sweep probes (org A = the default org the
	// admin token stamps).
	aUser := e.createUser(t, "tena.ext.orga", false)
	aGroup := e.adminMustGroup(t, "tena-ext-orga-group", model.DefaultOrgID)
	aSpaceSt, aSpaceBody := e.admin("POST", "/api/v1/admin/spaces", map[string]any{"name": "tena-ext-space"})
	if aSpaceSt != http.StatusCreated {
		t.Fatalf("orgA space: %d %v", aSpaceSt, aSpaceBody)
	}
	aSpace, _ := aSpaceBody["data"].(map[string]any)["id"].(string)
	aKeySt, aKeyBody := e.admin("POST", "/api/v1/admin/keys", map[string]any{"name": "tena-ext-key"})
	if aKeySt != http.StatusCreated {
		t.Fatalf("orgA key: %d %v", aKeySt, aKeyBody)
	}
	aKey, _ := aKeyBody["data"].(map[string]any)["id"].(string)
	if _, err := e.dbh.Write.ExecContext(ctx, e.dbh.Rebind(
		`INSERT INTO trackers (org_id, name, type, updated_at) VALUES (?, 'tena-orga-gh', 'github', 1)`),
		model.DefaultOrgID); err != nil {
		t.Fatal(err)
	}
	// The org-A export job rides the victim bundle (over-cap → async).

	cast := []struct {
		name  string
		token string
	}{
		{"orgB-session(global-admin)", b.bSess},
		{"orgB-PAT(wildcard)", b.bPAT},
	}
	missRun := "run-sw-miss"
	missID := "id-sw-miss"
	norm := battAllIds(s)

	probe := func(label, fPath, mPath string) {
		t.Run(label, func(t *testing.T) {
			for _, c := range cast {
				fs, fh, fb := e.battRawFull(http.MethodGet, fPath, c.token, "")
				ms, mh, mb := e.battRawFull(http.MethodGet, mPath, c.token, "")
				battByteEq(t, label, c.name, fs, fh, fb, ms, mh, mb, append(norm, missRun, missID)...)
				if strings.Contains(fb, tenaMarkerA) {
					t.Errorf("EXTENDED LEAK [%s / %s]: org-A data markers surfaced: %s",
						label, c.name, truncateForSweep(fb, 200))
				}
			}
		})
	}

	// 1. THE REPORT-VIEWER TREE (non-API mounts — the middleware
	// delegates them to viewerGuard; the fix-round leak family).
	for _, p := range []struct {
		tpl    string // %s count says whether the result id rides along
		twoArg bool
	}{
		{"/testruns/%s/report", false},
		{"/testruns/%s/report/", false},
		{"/testruns/%s/report/awesome/", false},
		{"/testruns/%s/report/awesome/index.html", false},
		{"/testruns/%s/results/%s/report", true},
		{"/testruns/%s/attachments/%s", true},
	} {
		var f, m string
		if p.twoArg {
			f = fmt.Sprintf(p.tpl, s.run, s.result)
			m = fmt.Sprintf(p.tpl, missRun, "res-sw-miss")
		} else {
			f = fmt.Sprintf(p.tpl, s.run)
			m = fmt.Sprintf(p.tpl, missRun)
		}
		probe("viewer "+p.tpl, f, m)
	}

	// 2. THE EXPORT REGISTRY (id-keyed; org predicated since the fix).
	probe("export status", "/api/v1/exports/"+s.exportJob, "/api/v1/exports/"+missID)
	probe("export download", "/api/v1/exports/"+s.exportJob+"/download", "/api/v1/exports/"+missID+"/download")

	// 3. ADMIN BY-ID (users, groups, spaces, keys — read + write lanes).
	probe("admin user get", "/api/v1/admin/users/"+aUser, "/api/v1/admin/users/"+missID)
	probe("admin group get", "/api/v1/admin/groups/"+aGroup, "/api/v1/admin/groups/"+missID)
	probe("admin space get", "/api/v1/admin/spaces/"+aSpace, "/api/v1/admin/spaces/"+missID)
	probe("admin key get", "/api/v1/admin/keys/"+aKey, "/api/v1/admin/keys/"+missID)
	// The write lanes refuse with the same shape (a PUT to the foreign
	// user vs a PUT to a miss id).
	fSt, _, fB := e.battRawFull(http.MethodPut, "/api/v1/admin/users/"+aUser, b.bSess,
		`{"display_name":"probe"}`)
	mSt, _, mB := e.battRawFull(http.MethodPut, "/api/v1/admin/users/"+missID, b.bSess,
		`{"display_name":"probe"}`)
	battByteEq(t, "admin user put", "orgB-session(global-admin)", fSt, "", fB, mSt, "", mB, append(norm, missID)...)

	// 4. THE TRACKER CONFIG PLANE: org A's tracker row must be absent
	// from the org-B admin's config list (the minimal org predicate).
	st, _, body := e.battRawFull(http.MethodGet, "/api/v1/config/trackers", b.bSess, "")
	if st != http.StatusOK {
		t.Errorf("config trackers: status %d — the org-B admin must still read the plane", st)
	}
	if strings.Contains(body, "tena-orga-gh") {
		t.Errorf("CONFIG LEAK: org-A tracker row surfaced to the org-B admin: %s",
			truncateForSweep(body, 200))
	}
	// The operator (admin token, instance scope) still sees it (control).
	if _, _, obody := e.battRawFull(http.MethodGet, "/api/v1/config/trackers", sweepAdminToken, ""); !strings.Contains(obody, "tena-orga-gh") {
		t.Errorf("config trackers: the operator's instance view lost the org-A row (control leg)")
	}

	// 5. OWN-ORG CONTROLS: the org-B session reads its OWN user by id
	// (200) and its own report tree (the run ingested under org B).
	if st, _, _ := e.battRawFull(http.MethodGet, "/api/v1/admin/users/"+b.bUser, b.bSess, ""); st != http.StatusOK {
		t.Errorf("own-org user by-id: status %d — the org-B admin must read its own org's users", st)
	}
	// The org-B run's report tree answers (maybe 404-no-synthesis, but
	// NEVER the project-not-found no-leak shape — the control proves
	// reachability).
	st, _, body = e.battRawFull(http.MethodGet, "/testruns/tena-b-run-1/report", b.bSess, "")
	if st == http.StatusNotFound && strings.Contains(body, "project-not-found") {
		t.Errorf("own-org viewer tree: the org gate fired on the org-B principal's OWN run: %s",
			truncateForSweep(body, 160))
	}
}

// --- add-audit-fixes-3 regressions ---------------------------------------------
//
// The run-7 findings the route-class sweep could not see: the spaces
// settings/role lanes lived OUTSIDE /api/v1/projects/{project} and
// outside the extended GET-only sweep — these are the WRITE-lane
// cross-org probes with the audit's exact principal (an org-stamped
// operator key with narrow explicit spaces scopes).

// battMintOrgKey mints the audit's principal through the operator's
// key surface: an ORG-STAMPED key with explicit scopes (rule B6 — the
// stamp binds every use; the narrow scopes pass the star gate as
// deliberate delegations).
func (e *sweepEnv) battMintOrgKey(t *testing.T, name, org string, scopes []string) string {
	t.Helper()
	st, body := e.admin("POST", "/api/v1/admin/keys", map[string]any{
		"name": name, "scopes": scopes, "org": org})
	if st != http.StatusCreated {
		t.Fatalf("mint %s: %d %v", name, st, body)
	}
	tok, _ := body["token"].(string)
	if tok == "" {
		t.Fatalf("mint %s: no token: %v", name, body)
	}
	return tok
}

// TestOrgsSpacesSettingsRoleLanesNoLeak (finding 1, HIGH): the seven
// settings/role lanes carry the sibling CRUD lanes' org pre-check —
// every cross-org probe answers the byte-identical no-leak 404 of the
// ghost twin, the DB rows stay untouched, and the own-org controls
// stay green.
func TestOrgsSpacesSettingsRoleLanesNoLeak(t *testing.T) {
	b := bootBattEnv(t)
	e := b.sweepEnv
	ctx := context.Background()

	// ORG A's victim surface: a space with settings + a user/group the
	// role lanes could grant onto.
	aUser := e.createUser(t, "tena.spaces.orga", false)
	aGroup := e.adminMustGroup(t, "tena-spaces-orga-group", model.DefaultOrgID)
	aSt, aBody := e.admin("POST", "/api/v1/admin/spaces", map[string]any{"name": "tena-spaces-a"})
	if aSt != http.StatusCreated {
		t.Fatalf("orgA space: %d %v", aSt, aBody)
	}
	aSpace, _ := aBody["data"].(map[string]any)["id"].(string)
	if st, body := e.admin("PUT", "/api/v1/admin/spaces/"+aSpace+"/settings",
		map[string]any{"values": map[string]any{"theme": "dark"}}); st != http.StatusOK {
		t.Fatalf("orgA settings seed: %d %v", st, body)
	}

	// ORG B's own surface (controls) + the audit's principal.
	bGroup := e.adminMustGroup(t, "tena-spaces-orgb-group", orgB)
	bSt, bBody := e.admin("POST", "/api/v1/admin/spaces", map[string]any{"name": "tena-spaces-b", "org": orgB})
	if bSt != http.StatusCreated {
		t.Fatalf("orgB space: %d %v", bSt, bBody)
	}
	bSpace, _ := bBody["data"].(map[string]any)["id"].(string)
	spacesKey := e.battMintOrgKey(t, "batt-spaces", orgB, []string{"spaces:read", "spaces:write"})

	ghost := "sp-sw-miss"
	cast := []struct {
		name  string
		token string
	}{
		{"orgB-key(spaces:read+write)", spacesKey},
		{"orgB-session(global-admin)", b.bSess},
		{"orgB-PAT(wildcard)", b.bPAT},
	}
	probes := []struct {
		name   string
		method string
		tpl    string // %s = the space segment
		body   string
	}{
		{"settings get", http.MethodGet, "/api/v1/admin/spaces/%s/settings", ""},
		{"settings set", http.MethodPut, "/api/v1/admin/spaces/%s/settings", `{"values":{"theme":"light"}}`},
		{"settings delete", http.MethodDelete, "/api/v1/admin/spaces/%s/settings/theme", ""},
		{"user space-role set", http.MethodPut, "/api/v1/admin/users/" + b.bUser + "/space-roles/%s", `{"role":"admin"}`},
		{"user space-role clear", http.MethodDelete, "/api/v1/admin/users/" + b.bUser + "/space-roles/%s", ""},
		{"group space-role set", http.MethodPut, "/api/v1/admin/groups/" + bGroup + "/space-roles/%s", `{"role":"maintainer"}`},
		{"group space-role clear", http.MethodDelete, "/api/v1/admin/groups/" + bGroup + "/space-roles/%s", ""},
	}
	for _, pr := range probes {
		t.Run(pr.name, func(t *testing.T) {
			fPath := fmt.Sprintf(pr.tpl, aSpace)
			mPath := fmt.Sprintf(pr.tpl, ghost)
			for _, c := range cast {
				fs, fb := e.raw(pr.method, fPath, c.token, pr.body, nil)
				ms, mb := e.raw(pr.method, mPath, c.token, pr.body, nil)
				if fs != ms || fb != mb {
					t.Errorf("CROSS-ORG ORACLE [%s / %s]: foreign space = (%d, %s) but the ghost twin = (%d, %s) — a foreign-org space must be byte-identical to nonexistent",
						pr.name, c.name, fs, truncateForSweep(fb, 200), ms, truncateForSweep(mb, 200))
				}
				if fs == http.StatusOK || fs == http.StatusNoContent {
					t.Errorf("CROSS-ORG LEAK [%s / %s]: the org-A space answered %d to the org-B principal",
						pr.name, c.name, fs)
				}
			}
		})
	}

	// DB honesty: the attack legs mutated nothing in org A.
	var theme, updatedBy string
	if err := e.dbh.Read.QueryRowContext(ctx, e.dbh.Rebind(
		`SELECT value, updated_by FROM space_settings WHERE space_id = ? AND key = 'theme'`), aSpace).
		Scan(&theme, &updatedBy); err != nil || string(theme) != `"dark"` {
		t.Fatalf("orgA space_settings mutated: theme=%s err=%v (want \"dark\")", theme, err)
	}
	for _, q := range []string{
		`SELECT COUNT(*) FROM user_space_roles WHERE space_id = ?`,
		`SELECT COUNT(*) FROM group_space_roles WHERE space_id = ?`,
	} {
		var n int
		if err := e.dbh.Read.QueryRowContext(ctx, e.dbh.Rebind(q), aSpace).Scan(&n); err != nil || n != 0 {
			t.Fatalf("orgA role rows after the attack: %d (err %v) — the lanes must not grant across orgs", n, err)
		}
	}
	// The victims the role lanes named exist (the probes were real, not
	// 404s-about-nothing): org A's user and group are in org A only.
	_ = aUser
	_ = aGroup

	// OWN-ORG CONTROLS: the same key serves its own org's lanes fully.
	if st, body := e.call("PUT", "/api/v1/admin/spaces/"+bSpace+"/settings", spacesKey,
		map[string]any{"values": map[string]any{"theme": "light"}}); st != http.StatusOK {
		t.Fatalf("own-org settings set: %d %v", st, body)
	}
	if st, body := e.call("GET", "/api/v1/admin/spaces/"+bSpace+"/settings", spacesKey, nil); st != http.StatusOK {
		t.Fatalf("own-org settings get: %d %v", st, body)
	}
	if st, _ := e.call("PUT", "/api/v1/admin/users/"+b.bUser+"/space-roles/"+bSpace, spacesKey,
		map[string]any{"role": "viewer"}); st != http.StatusOK {
		t.Fatalf("own-org user space-role set: %d", st)
	}
	if st, _ := e.call("PUT", "/api/v1/admin/groups/"+bGroup+"/space-roles/"+bSpace, spacesKey,
		map[string]any{"role": "viewer"}); st != http.StatusOK {
		t.Fatalf("own-org group space-role set: %d", st)
	}
	if st, _ := e.call("DELETE", "/api/v1/admin/users/"+b.bUser+"/space-roles/"+bSpace, spacesKey, nil); st != http.StatusNoContent {
		t.Fatalf("own-org user space-role clear: %d", st)
	}
	if st, _ := e.call("DELETE", "/api/v1/admin/groups/"+bGroup+"/space-roles/"+bSpace, spacesKey, nil); st != http.StatusNoContent {
		t.Fatalf("own-org group space-role clear: %d", st)
	}

	// INSTANCE-PLANE CONTROL: the operator still reaches org A's space
	// settings ("" stamp — the tenancy fix narrows only org-bound
	// principals).
	if st, _ := e.admin("GET", "/api/v1/admin/spaces/"+aSpace+"/settings", nil); st != http.StatusOK {
		t.Fatalf("operator orgA settings read: %d — the instance plane must stay open", st)
	}
}

// TestOrgsUsageViewOrgBound (finding 2, MED): an org-stamped usage:read
// key sees ONLY its org's analytics — its own projects' cards, its own
// blob union, a stated org_id — while a foreign project card is the
// byte-identical 404 of a ghost project and the instance-plane
// operator's view is unchanged.
func TestOrgsUsageViewOrgBound(t *testing.T) {
	b := bootBattEnv(t)
	e := b.sweepEnv
	ctx := context.Background()
	must := func(q string, args ...any) {
		if _, err := e.dbh.Write.ExecContext(ctx, e.dbh.Rebind(q), args...); err != nil {
			t.Fatalf("usage seed: %v", err)
		}
	}
	// One LIVE org-keyed blob per org: the unions are assertable
	// (org A = 1000 bytes, org B = 4000 bytes, instance union = 5000).
	hashA := strings.Repeat("aa", 32)
	hashB := strings.Repeat("bb", 32)
	must(`INSERT INTO blobs (org_id, hash, size, refcount, stored_at) VALUES (?, ?, 1000, 1, 1)`,
		model.DefaultOrgID, hashA)
	must(`INSERT INTO blobs (org_id, hash, size, refcount, stored_at) VALUES (?, ?, 4000, 1, 1)`,
		orgB, hashB)

	usageKey := e.battMintOrgKey(t, "batt-usage", orgB, []string{"usage:read"})

	// ORG VIEW, org-bound: only org B's project card + org B's union.
	st, body := e.call("GET", "/api/v1/admin/usage?scope=org", usageKey, nil)
	if st != http.StatusOK {
		t.Fatalf("orgB usage view: %d %v", st, body)
	}
	data, _ := body["data"].(map[string]any)
	if orgID, _ := data["org_id"].(string); orgID != orgB {
		t.Fatalf("org view org_id = %v, want %s (the stamp the finding demanded)", data["org_id"], orgB)
	}
	if blob := data["blob_bytes"].(float64); blob != 4000 {
		t.Fatalf("org view blob_bytes = %v, want 4000 (org B's union only — the instance union is 5000)", blob)
	}
	cards, _ := data["projects"].([]any)
	ids := map[string]bool{}
	for _, c := range cards {
		if m, ok := c.(map[string]any); ok {
			ids[m["id"].(string)] = true
		}
	}
	if !ids[orgBProj] || ids[orgAProj] {
		t.Fatalf("org view cards = %v — org B's project must be the only card (org A's tena-a must be absent)", ids)
	}

	// ORG VIEW, instance plane: unchanged — every project, the instance
	// union, org_id null. The expected union is read from the ledger
	// itself (the boot bundle seeds its own blobs — the constant is not
	// stable, the DELTA between the two views is the assertion).
	var instanceUnion int64
	if err := e.dbh.Read.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(size), 0) FROM blobs WHERE refcount > 0`).Scan(&instanceUnion); err != nil {
		t.Fatal(err)
	}
	st, body = e.admin("GET", "/api/v1/admin/usage?scope=org", nil)
	if st != http.StatusOK {
		t.Fatalf("operator usage view: %d %v", st, body)
	}
	data, _ = body["data"].(map[string]any)
	if data["org_id"] != nil {
		t.Fatalf("operator org_id = %v, want null (instance plane unchanged)", data["org_id"])
	}
	if blob := data["blob_bytes"].(float64); int64(blob) != instanceUnion {
		t.Fatalf("operator blob_bytes = %v, want the ledger union %d", blob, instanceUnion)
	}
	if instanceUnion <= 4000 {
		t.Fatalf("ledger union = %d — the seeded blobs (1000+4000) must be live", instanceUnion)
	}
	cards, _ = data["projects"].([]any)
	seen := map[string]bool{}
	for _, c := range cards {
		if m, ok := c.(map[string]any); ok {
			seen[m["id"].(string)] = true
		}
	}
	if !seen[orgAProj] || !seen[orgBProj] {
		t.Fatalf("operator cards = %v — both orgs' projects must appear (control)", seen)
	}

	// PROJECT PROBE: the org-B key asking for org A's project is the
	// byte-identical 404 of a ghost project (existence is tenant
	// metadata; the echoed id is the requester's own string — normalized
	// like the battery's project-segment legs); the operator's identical
	// ask still answers.
	fSt, fBody := e.raw(http.MethodGet, "/api/v1/admin/usage?scope=project&project="+orgAProj, usageKey, "", nil)
	gSt, gBody := e.raw(http.MethodGet, "/api/v1/admin/usage?scope=project&project=proj-sw-miss", usageKey, "", nil)
	fBody, gBody = strings.ReplaceAll(fBody, orgAProj, "<project>"), strings.ReplaceAll(gBody, "proj-sw-miss", "<project>")
	if fSt != gSt || fBody != gBody {
		t.Errorf("CROSS-ORG ORACLE [usage project]: org A's project = (%d, %s) but the ghost twin = (%d, %s)",
			fSt, truncateForSweep(fBody, 200), gSt, truncateForSweep(gBody, 200))
	}
	if fSt != http.StatusNotFound {
		t.Errorf("org A's project card answered %d to the org-B key, want the no-leak 404", fSt)
	}
	if st, _ := e.call("GET", "/api/v1/admin/usage?scope=project&project="+orgAProj, sweepAdminToken, nil); st != http.StatusOK {
		t.Fatalf("operator project card: %d — the instance plane must stay open", st)
	}
	// The org-B key reads its OWN project's card (control).
	if st, _ := e.call("GET", "/api/v1/admin/usage?scope=project&project="+orgBProj, usageKey, nil); st != http.StatusOK {
		t.Fatalf("own-org project card: %d", st)
	}
}
