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
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/ops"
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
		s.remoteImport, s.tusUpload, s.uploadBatch, s.exportJob, s.milestone, s.detector,
		"run-sw-miss", "res-sw-miss", "case-sw-miss", "usr-sw-miss", "id-sw-miss", "name-sw-miss"}
}

// TestOrgsCrossOrgRouteSweep walks the ENTIRE mux table: every route
// with a {project} path answers the org-B cast's probes against org-A
// resources byte-identically to the nonexistent-id twins, and the
// foreign-ORG project URL is indistinguishable from the ghost project.
func TestOrgsCrossOrgRouteSweep(t *testing.T) {
	t.Parallel()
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
	t.Parallel()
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
	t.Parallel()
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
	t.Parallel()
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
	t.Parallel()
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
	t.Parallel()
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
	t.Parallel()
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
	t.Parallel()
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

	// ORG VIEW, instance plane: unchanged — every project, org_id null,
	// and the ROLLUP's figures. The law here is the archived requirement
	// "Usage snapshots and the storage analytics read": the instance
	// plane reads the latest bucket, never the ledger live, and the
	// ledger's changes appear only after the next pass or a manual
	// refresh. So this leg FORCES the rollup state first — the refresh
	// verb after its seeds — and asserts on the verb's OWN response and
	// on the read after it, each against the ledger's union read after
	// the refresh (the boot bundle seeds its own blobs — the constant is
	// not stable, the figure against the ledger IS the assertion). It
	// never reads a state that depends on whether a boot pass of the job
	// registry (analytics-rollup, +5 s after the registry starts) wrote a
	// bucket before the seeds: that read raced the pass and answered its
	// pre-seed figure (fix-usage-view-instance-plane; one residual
	// window stays, named in the change: a pass that reads the ledger
	// before the seeds and overwrites the org row after the refresh).
	before := time.Now().UnixMilli() // the wall clock, immediately before the refresh
	st, body = e.admin("POST", "/api/v1/admin/usage/refresh?scope=org", nil)
	if st != http.StatusOK {
		t.Fatalf("operator usage refresh: %d %v", st, body)
	}
	var instanceUnion int64
	if err := e.dbh.Read.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(size), 0) FROM blobs WHERE refcount > 0`).Scan(&instanceUnion); err != nil {
		t.Fatal(err)
	}
	if instanceUnion <= 4000 {
		t.Fatalf("ledger union = %d — the seeded blobs (1000+4000) must be live", instanceUnion)
	}
	data, _ = body["data"].(map[string]any)
	assertInstancePlane := func(label string) {
		t.Helper()
		if data["org_id"] != nil {
			t.Fatalf("%s org_id = %v, want null (instance plane unchanged)", label, data["org_id"])
		}
		asOf, _ := data["as_of"].(float64)
		if int64(asOf) < before {
			t.Fatalf("%s as_of = %d, want not earlier than %d (the wall clock immediately before the refresh): the refresh must stamp its own pass, never a boot pass's bucket nor the live fallback's 0", label, int64(asOf), before)
		}
		if blob := data["blob_bytes"].(float64); int64(blob) != instanceUnion {
			t.Fatalf("%s blob_bytes = %v, want the ledger union %d (the refresh writes the org-total row from the ledger's live union at its pass)", label, blob, instanceUnion)
		}
	}
	assertInstancePlane("operator usage refresh")
	st, body = e.admin("GET", "/api/v1/admin/usage?scope=org", nil)
	if st != http.StatusOK {
		t.Fatalf("operator usage view: %d %v", st, body)
	}
	data, _ = body["data"].(map[string]any)
	assertInstancePlane("operator usage view")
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

// --- add-audit-fixes-4: the ORG-STAMP ENFORCEMENT SWEEP -------------------------
//
// Run-8's family (findings 1-4) was one class: lanes the middleware's
// star gate admits with NARROW org-stamped scopes (deliberate
// delegations) whose handlers never consulted the stamp. The battery
// below drives every FIXED lane with an org-B narrow-scope key (the
// audit's principal) plus the session/PAT cast; TestOrgStampLaneInventory
// (bottom) holds the route-table inventory so a NEW stamp-carrying lane
// cannot land unclassified.

// TestOrgsStampCarryingLanesEnforced (findings 1-4): the settings plane
// is instance-plane-only for org-stamped callers (admin-token rotation
// above all), the user/group project-role lanes org-resolve their
// target, the audit read is org-filtered (and the write path stamps the
// actor's org), and key revocation resolves inside the caller's org.
func TestOrgsStampCarryingLanesEnforced(t *testing.T) {
	t.Parallel()
	b := bootBattEnv(t)
	e := b.sweepEnv
	ctx := context.Background()

	// ORG A's victim surface: a user + group + the org-A session for the
	// audit write-path leg.
	aUser := e.createUser(t, "tena.stamp.orga", false)
	aGroup := e.adminMustGroup(t, "tena-stamp-orga-group", model.DefaultOrgID)
	aSess := e.login(t, "tena.stamp.orga")

	// The audit's principal: the org-B NARROW-scope key (rule B6 stamp,
	// star-gate-passing explicit scopes) — one per family under test.
	setKey := e.battMintOrgKey(t, "batt-stamp-settings", orgB, []string{"settings:read", "settings:write"})
	roleKey := e.battMintOrgKey(t, "batt-stamp-roles", orgB, []string{"users:write", "groups:write"})
	auditKey := e.battMintOrgKey(t, "batt-stamp-audit", orgB, []string{"audit:read"})
	keysKey := e.battMintOrgKey(t, "batt-stamp-keys", orgB, []string{"keys:read", "keys:write"})

	// FINDING 1 (HIGH): the instance settings plane refuses org-stamped
	// callers — above all the admin-token rotation (an org-stamped
	// settings:write key used to rotate auth.admin_token and the NEW
	// token authenticated as instance admin).
	rotated := "tor_BattRotatedAdminTokenZZ0123456789abcdef"
	t.Run("settings instance-plane", func(t *testing.T) {
		probes := []struct {
			name   string
			method string
			path   string
			body   string
		}{
			{"settings list", http.MethodGet, "/api/v1/settings", ""},
			{"settings set", http.MethodPut, "/api/v1/settings", `{"name":"ui.density","value":"compact"}`},
			{"admin-token rotation", http.MethodPut, "/api/v1/settings", `{"name":"auth.admin_token","value":"` + rotated + `"}`},
			{"settings delete", http.MethodDelete, "/api/v1/settings/ui.density", ""},
			{"settings export", http.MethodGet, "/api/v1/settings/export", ""},
			{"settings import", http.MethodPost, "/api/v1/settings/import", `{"apply":true,"doc":{"schema_version":1,"plane":"global"}}`},
			{"config export", http.MethodGet, "/api/v1/admin/config/export", ""},
		}
		for _, pr := range probes {
			st, body := e.raw(pr.method, pr.path, setKey, pr.body, nil)
			if st != http.StatusForbidden {
				t.Errorf("%s: org-stamped settings key = (%d, %s), want the 403 instance-plane refusal", pr.name, st, truncateForSweep(body, 160))
			}
		}
		// The rotation NEVER took effect: the operator token still
		// authenticates, and the forged rotation value does not.
		if st, _ := e.raw(http.MethodGet, "/api/v1/admin/audit", sweepAdminToken, "", nil); st != http.StatusOK {
			t.Fatalf("operator token after the refused rotation: %d — the rotation must not have taken effect", st)
		}
		if st, _ := e.raw(http.MethodGet, "/api/v1/admin/audit", rotated, "", nil); st != http.StatusUnauthorized {
			t.Fatalf("forged rotation token = %d, want 401", st)
		}
		// CONTROLS: the instance plane keeps the whole surface — the
		// operator sets+reads a setting, the instance_admin session (the
		// bSess cast's operations flag) reads too.
		if st, _ := e.admin("PUT", "/api/v1/settings", map[string]any{"name": "ui.density", "value": "compact"}); st != http.StatusOK {
			t.Fatalf("operator settings set: %d", st)
		}
		if st, _ := e.admin("GET", "/api/v1/settings", nil); st != http.StatusOK {
			t.Fatalf("operator settings list: %d", st)
		}
		if st, _ := e.call("GET", "/api/v1/settings", b.bSess, nil); st != http.StatusOK {
			t.Fatalf("instance_admin session settings list: %d — the operations plane passes by design", st)
		}
		// (The rotation CONTROL runs LAST — see the rotation subtest at
		// the bottom: rotating kills the boot operator token, which the
		// other legs' e.admin seeding still needs.)
	})

	// FINDING 2 (HIGH): the user/group project-role lanes resolve the
	// target inside the CALLER's org — foreign targets are the
	// byte-identical no-leak 404 of the ghost twins, the rows never move.
	t.Run("role lanes org-resolved", func(t *testing.T) {
		ghostUser, ghostGroup := "usr-sw-miss", "grp-sw-miss"
		cast := []struct {
			name  string
			token string
		}{
			{"orgB-key(users+groups:write)", roleKey},
			{"orgB-session(global-admin)", b.bSess},
		}
		probes := []struct {
			name   string
			method string
			tpl    string // %s = the target segment
			body   string
		}{
			{"user role set", http.MethodPut, "/api/v1/admin/users/%s/roles/" + orgAProj, `{"role":"viewer"}`},
			{"user role clear", http.MethodDelete, "/api/v1/admin/users/%s/roles/" + orgAProj, ""},
			{"group role set", http.MethodPut, "/api/v1/admin/groups/%s/roles/" + orgAProj, `{"role":"viewer"}`},
			{"group role clear", http.MethodDelete, "/api/v1/admin/groups/%s/roles/" + orgAProj, ""},
		}
		for _, pr := range probes {
			t.Run(pr.name, func(t *testing.T) {
				fUser := fmt.Sprintf(pr.tpl, map[bool]string{true: aUser, false: aGroup}[strings.HasPrefix(pr.tpl, "/api/v1/admin/users/")])
				mUser := fmt.Sprintf(pr.tpl, map[bool]string{true: ghostUser, false: ghostGroup}[strings.HasPrefix(pr.tpl, "/api/v1/admin/users/")])
				for _, c := range cast {
					fs, fb := e.raw(pr.method, fUser, c.token, pr.body, nil)
					ms, mb := e.raw(pr.method, mUser, c.token, pr.body, nil)
					if fs != ms || fb != mb {
						t.Errorf("CROSS-ORG ORACLE [%s / %s]: foreign target = (%d, %s) but the ghost twin = (%d, %s) — a foreign-org target must be byte-identical to nonexistent",
							pr.name, c.name, fs, truncateForSweep(fb, 200), ms, truncateForSweep(mb, 200))
					}
					if fs == http.StatusOK || fs == http.StatusNoContent {
						t.Errorf("CROSS-ORG LEAK [%s / %s]: the org-A target answered %d to the org-B principal", pr.name, c.name, fs)
					}
				}
			})
		}
		// DB honesty: no cross-org role rows were created or cleared.
		for _, q := range []string{
			`SELECT COUNT(*) FROM user_project_roles WHERE user_id = ? AND project_id = ?`,
			`SELECT COUNT(*) FROM group_project_roles WHERE group_id = ? AND project_id = ?`,
		} {
			var n int
			args := []any{aUser, orgAProj}
			if strings.Contains(q, "group_project_roles") {
				args = []any{aGroup, orgAProj}
			}
			if err := e.dbh.Read.QueryRowContext(ctx, e.dbh.Rebind(q), args...).Scan(&n); err != nil || n != 0 {
				t.Errorf("org-A role rows after the attack: %d (err %v) — the lanes must not grant across orgs", n, err)
			}
		}
		// OWN-ORG CONTROL: the same key governs its own org fully.
		if st, _ := e.call("PUT", "/api/v1/admin/users/"+b.bUser+"/roles/"+orgBProj, roleKey, map[string]any{"role": "viewer"}); st != http.StatusOK {
			t.Fatalf("own-org user role set: %d", st)
		}
		if st, _ := e.call("DELETE", "/api/v1/admin/users/"+b.bUser+"/roles/"+orgBProj, roleKey, nil); st != http.StatusNoContent {
			t.Fatalf("own-org user role clear: %d", st)
		}
		bGroup := e.adminMustGroup(t, "tena-stamp-orgb-group", orgB)
		if st, _ := e.call("PUT", "/api/v1/admin/groups/"+bGroup+"/roles/"+orgBProj, roleKey, map[string]any{"role": "viewer"}); st != http.StatusOK {
			t.Fatalf("own-org group role set: %d", st)
		}
		if st, _ := e.call("DELETE", "/api/v1/admin/groups/"+bGroup+"/roles/"+orgBProj, roleKey, nil); st != http.StatusNoContent {
			t.Fatalf("own-org group role clear: %d", st)
		}
		// INSTANCE-PLANE CONTROL: the operator still grants org-A roles.
		if st, _ := e.admin("PUT", "/api/v1/admin/users/"+aUser+"/roles/"+orgAProj, map[string]any{"role": "viewer"}); st != http.StatusOK {
			t.Fatalf("operator org-A role grant: %d — the instance plane must stay open", st)
		}
	})

	// FINDING 3 (MED): the audit WRITE path stamps the acting org; the
	// READ is org-filtered for org-bound principals, whole-stream for
	// the instance plane.
	t.Run("audit org-stamped", func(t *testing.T) {
		// Write-path legs: one audited action per org (prefs.set rides
		// the session principal's org — the orgPlane law).
		if st, _ := e.call("PUT", "/api/v1/me/prefs", aSess, map[string]any{"values": map[string]any{"theme": "dark"}}); st != http.StatusOK {
			t.Fatalf("orgA prefs seed: %d", st)
		}
		if st, _ := e.call("PUT", "/api/v1/me/prefs", b.bSess, map[string]any{"values": map[string]any{"theme": "light"}}); st != http.StatusOK {
			t.Fatalf("orgB prefs seed: %d", st)
		}
		// WRITE PATH: each actor's row carries that actor's org.
		var aOrg, bOrg string
		if err := e.dbh.Read.QueryRowContext(ctx, e.dbh.Rebind(
			`SELECT org_id FROM audit_log WHERE actor = ? AND action = 'prefs.set'`),
			"user:"+aUser).Scan(&aOrg); err != nil || aOrg != model.DefaultOrgID {
			t.Fatalf("orgA actor's row org_id = %q (err %v), want %s — the write path must stamp the ACTING org", aOrg, err, model.DefaultOrgID)
		}
		if err := e.dbh.Read.QueryRowContext(ctx, e.dbh.Rebind(
			`SELECT org_id FROM audit_log WHERE actor = ? AND action = 'prefs.set'`),
			"user:"+b.bUser).Scan(&bOrg); err != nil || bOrg != orgB {
			t.Fatalf("orgB actor's row org_id = %q (err %v), want %s", bOrg, err, orgB)
		}
		// READ: the org-B audit key sees ONLY org-B rows (its own
		// org's actions — never org-A's prefs row, never the operator's
		// key.create rows); the instance plane sees both.
		st, body := e.call("GET", "/api/v1/admin/audit?limit=500", auditKey, nil)
		if st != http.StatusOK {
			t.Fatalf("orgB audit list: %d %v", st, body)
		}
		rows, _ := body["data"].([]any)
		sawB, sawA, sawOp := false, false, false
		for _, rr := range rows {
			m, _ := rr.(map[string]any)
			actor, _ := m["actor"].(string)
			switch actor {
			case "user:" + b.bUser:
				sawB = true
			case "user:" + aUser:
				sawA = true
			case "admin":
				sawOp = true
			}
		}
		if !sawB {
			t.Errorf("orgB audit read missed its own org's prefs.set row (write-path stamping broken?)")
		}
		if sawA {
			t.Errorf("CROSS-ORG LEAK: org-B audit read served org-A's actor row (user:%s)", aUser)
		}
		if sawOp {
			t.Errorf("org-B audit read served operator-actor rows — org-bound principals must not see the instance stream")
		}
		st, body = e.admin("GET", "/api/v1/admin/audit?limit=500", nil)
		if st != http.StatusOK {
			t.Fatalf("operator audit list: %d", st)
		}
		rows, _ = body["data"].([]any)
		whole := map[string]bool{}
		for _, rr := range rows {
			m, _ := rr.(map[string]any)
			whole[m["actor"].(string)] = true
		}
		if !whole["user:"+aUser] || !whole["user:"+b.bUser] || !whole["admin"] {
			t.Errorf("instance-plane audit read lost rows: has orgA=%v orgB=%v admin=%v — the whole stream must survive",
				whole["user:"+aUser], whole["user:"+b.bUser], whole["admin"])
		}
	})

	// FINDING 4 (MED): key revocation resolves inside the caller's org —
	// an org-A victim key survives the org-B keys:write attack, and dies
	// only for its own plane or the operator.
	t.Run("key revoke org predicate", func(t *testing.T) {
		victimTok := e.battMintOrgKey(t, "batt-victim-a", model.DefaultOrgID, []string{"keys:read"})
		victimID := func() string {
			var id string
			if err := e.dbh.Read.QueryRowContext(ctx, e.dbh.Rebind(
				`SELECT id FROM api_keys WHERE name = 'batt-victim-a'`)).Scan(&id); err != nil {
				t.Fatal(err)
			}
			return id
		}()
		victimAlive := func() bool {
			st, _ := e.raw(http.MethodGet, "/api/v1/admin/keys", victimTok, "", nil)
			return st == http.StatusOK
		}
		if !victimAlive() {
			t.Fatal("victim key precondition: must authenticate before the attack")
		}
		// The attack: org-B keys:write revoking the org-A key — the
		// byte-identical 404 of the unknown-id twin, never 200.
		fs, fb := e.raw(http.MethodDelete, "/api/v1/admin/keys/"+victimID, keysKey, "", nil)
		ms, mb := e.raw(http.MethodDelete, "/api/v1/admin/keys/key-sw-miss", keysKey, "", nil)
		if fs != ms || fb != mb {
			t.Errorf("CROSS-ORG ORACLE [key revoke]: foreign key = (%d, %s) but the ghost twin = (%d, %s)", fs, truncateForSweep(fb, 160), ms, truncateForSweep(mb, 160))
		}
		if fs != http.StatusNotFound {
			t.Errorf("org-B keys:write revoking the org-A key = %d, want the no-leak 404", fs)
		}
		if !victimAlive() {
			t.Fatal("CROSS-ORG DAMAGE: the org-A victim key died to the org-B revoke — cross-tenant credential DoS")
		}
		// OWN-ORG CONTROL: the same key revokes its own org's key.
		bTok := e.battMintOrgKey(t, "batt-victim-b", orgB, []string{"keys:read"})
		var bID string
		if err := e.dbh.Read.QueryRowContext(ctx, e.dbh.Rebind(
			`SELECT id FROM api_keys WHERE name = 'batt-victim-b'`)).Scan(&bID); err != nil {
			t.Fatal(err)
		}
		if st, _ := e.call("DELETE", "/api/v1/admin/keys/"+bID, keysKey, nil); st != http.StatusOK {
			t.Fatalf("own-org revoke: %d", st)
		}
		if st, _ := e.raw(http.MethodGet, "/api/v1/admin/keys", bTok, "", nil); st != http.StatusUnauthorized {
			t.Fatalf("revoked own-org key = %d, want 401", st)
		}
		// INSTANCE-PLANE CONTROL: the operator revokes the org-A victim.
		if st, _ := e.admin("DELETE", "/api/v1/admin/keys/"+victimID, nil); st != http.StatusOK {
			t.Fatalf("operator revoke: %d", st)
		}
		if victimAlive() {
			t.Fatal("victim key must be dead after the operator's revoke")
		}
	})

	// FIX-ROUND MUST-1: the DECLARED-OPEN wave closed. Every lane the
	// route-table inventory carried as open is now either instance-plane
	// (config family, notifications admin, plugins, /status), org-store
	// scoped (the tracker family, predating the sweep) or proven non-tenant
	// (the analytics TUI plane). The three subtests below are the
	// adversarial regressions: org-stamped narrow key per lane, uniform
	// byte-shape, DB honesty, own-plane + operator controls.
	t.Run("config-family instance-plane", func(t *testing.T) {
		cfgKey := e.battMintOrgKey(t, "batt-stamp-config", orgB, []string{"config:read", "config:write"})
		notifyKey := e.battMintOrgKey(t, "batt-stamp-notify", orgB, []string{"notify:read", "notify:write"})
		pluginsKey := e.battMintOrgKey(t, "batt-stamp-plugins", orgB, []string{"plugins:read", "plugins:write"})
		statusKey := e.battMintOrgKey(t, "batt-stamp-status", orgB, []string{"status:read"})

		// The uniform refusal shape, captured from the finding-1 gate
		// itself (the settings lane): every family's 403 must be the SAME
		// bytes modulo the surface name.
		st0, shape0 := e.raw(http.MethodGet, "/api/v1/settings", setKey, "", nil)
		if st0 != http.StatusForbidden {
			t.Fatalf("settings refusal precondition: %d %s", st0, shape0)
		}
		wantShape := strings.Replace(shape0, "settings is the instance plane", "<surface> is the instance plane", 1)

		probes := []struct {
			name    string
			method  string
			path    string
			key     string
			body    string
			surface string
		}{
			{"config status", http.MethodGet, "/api/v1/admin/config/status", cfgKey, "", "config status"},
			{"config reload", http.MethodPost, "/api/v1/admin/config/reload", cfgKey, "", "config reload"},
			{"resolution-policy get", http.MethodGet, "/api/v1/admin/triage/resolution-policy", setKey, "", "triage resolution policy"},
			{"resolution-policy put", http.MethodPut, "/api/v1/admin/triage/resolution-policy", setKey, `{"mode":"occurrence","n":3}`, "triage resolution policy"},
			{"vars list", http.MethodGet, "/api/v1/config/vars", cfgKey, "", "template vars"},
			{"vars set", http.MethodPut, "/api/v1/config/vars", cfgKey, `{"vars":[{"name":"batt.stamp.var","value":"x"}]}`, "template vars"},
			{"vars delete", http.MethodDelete, "/api/v1/config/vars/batt.stamp.var", cfgKey, "", "template vars"},
			{"links list", http.MethodGet, "/api/v1/config/links", cfgKey, "", "run-link templates"},
			{"links put", http.MethodPut, "/api/v1/config/links", cfgKey, `{"links":[{"name":"batt-stamp","url_template":"https://x.example.test/{props.branch}"}]}`, "run-link templates"},
			{"links delete", http.MethodDelete, "/api/v1/config/links/batt-stamp", cfgKey, "", "run-link templates"},
			{"links preview", http.MethodPost, "/api/v1/config/links/preview", cfgKey, `{"url_template":"https://x.example.test/{props.branch}"}`, "run-link templates"},
			// The typed-link registry (openspec fix-server-red-set-2, R1): the
			// same uniform refusal, the surface exactly as the gate names it.
			{"link-types list", http.MethodGet, "/api/v1/config/link-types", cfgKey, "", "link types"},
			{"link-types put", http.MethodPut, "/api/v1/config/link-types", cfgKey, `{"types":[{"key":"issue","label":"Issue","icon":"link","hasState":true}]}`, "link types"},
			{"req-sources list", http.MethodGet, "/api/v1/config/requirements-sources", cfgKey, "", "requirement sources"},
			{"req-sources create", http.MethodPost, "/api/v1/config/requirements-sources", cfgKey, `{"name":"batt-stamp-req","labelName":"requirement","linkType":"requirement"}`, "requirement sources"},
			{"req-sources patch", http.MethodPatch, "/api/v1/config/requirements-sources/src-sw-miss", cfgKey, `{"enabled":false}`, "requirement sources"},
			{"req-sources delete", http.MethodDelete, "/api/v1/config/requirements-sources/src-sw-miss", cfgKey, "", "requirement sources"},
			{"mst-sources list", http.MethodGet, "/api/v1/config/milestone-sources", cfgKey, "", "milestone sources"},
			{"mst-sources create", http.MethodPost, "/api/v1/config/milestone-sources", cfgKey, `{"name":"batt-stamp-mst","propertyKey":"milestone","keyPattern":"^(\\d+\\.\\d+)","nameTemplate":"v{g1}"}`, "milestone sources"},
			{"mst-sources patch", http.MethodPatch, "/api/v1/config/milestone-sources/src-sw-miss", cfgKey, `{"enabled":false}`, "milestone sources"},
			{"mst-sources delete", http.MethodDelete, "/api/v1/config/milestone-sources/src-sw-miss", cfgKey, "", "milestone sources"},
			{"status", http.MethodGet, "/api/v1/status", statusKey, "", "status"},
			{"notifications list", http.MethodGet, "/api/v1/notifications", notifyKey, "", "notifications"},
			{"notifications create", http.MethodPost, "/api/v1/notifications", notifyKey, `{"audience":"user:x","channel":"inapp"}`, "notifications"},
			{"notifications get", http.MethodGet, "/api/v1/notifications/sub-sw-miss", notifyKey, "", "notifications"},
			{"notifications put", http.MethodPut, "/api/v1/notifications/sub-sw-miss", notifyKey, `{"enabled":false}`, "notifications"},
			{"notifications delete", http.MethodDelete, "/api/v1/notifications/sub-sw-miss", notifyKey, "", "notifications"},
			{"plugin register (mint)", http.MethodPost, "/api/v1/plugins", pluginsKey, `{"id":"batt-stamp-plg"}`, "plugin credentials"},
			{"plugin list", http.MethodGet, "/api/v1/plugins", pluginsKey, "", "plugin registry"},
			{"plugin verify", http.MethodPost, "/api/v1/plugins/verify", pluginsKey, `{"token":"x"}`, "plugin credentials"},
			{"plugin get", http.MethodGet, "/api/v1/plugins/plg-sw-miss", pluginsKey, "", "plugin registry"},
			{"plugin health", http.MethodGet, "/api/v1/plugins/plg-sw-miss/health", pluginsKey, "", "plugin registry"},
			{"plugin disable", http.MethodPost, "/api/v1/plugins/plg-sw-miss/disable", pluginsKey, "", "plugin registry"},
			{"plugin enable", http.MethodPost, "/api/v1/plugins/plg-sw-miss/enable", pluginsKey, "", "plugin registry"},
			{"plugin token mint", http.MethodPost, "/api/v1/plugins/plg-sw-miss/token", pluginsKey, `{}`, "plugin credentials"},
			{"plugin token revoke", http.MethodDelete, "/api/v1/plugins/plg-sw-miss/token", pluginsKey, "", "plugin credentials"},
			{"plugin unregister", http.MethodDelete, "/api/v1/plugins/plg-sw-miss", pluginsKey, "", "plugin registry"},
		}

		// DB honesty snapshot: the barrage must move nothing.
		count := func(q string) int64 {
			var n int64
			if err := e.dbh.Read.QueryRowContext(ctx, e.dbh.Rebind(q)).Scan(&n); err != nil {
				t.Fatalf("honesty census: %v (%s)", err, q)
			}
			return n
		}
		census := map[string]string{
			"template_vars":      `SELECT COUNT(*) FROM template_vars`,
			"link_templates":     `SELECT COUNT(*) FROM link_templates`,
			"link_types":         `SELECT COUNT(*) FROM link_types`,
			"global req sources": `SELECT COUNT(*) FROM requirement_sources WHERE project_id = ''`,
			"global mst sources": `SELECT COUNT(*) FROM milestone_sources WHERE project_id = ''`,
			"resolution policy":  `SELECT COUNT(*) FROM settings WHERE name = 'triage.resolution'`,
			"subscriptions":      `SELECT COUNT(*) FROM notify_subscription`,
			"plugin grants":      `SELECT COUNT(*) FROM plugin_tokens`,
		}
		before := map[string]int64{}
		for k, q := range census {
			before[k] = count(q)
		}

		for _, pr := range probes {
			st, body := e.raw(pr.method, pr.path, pr.key, pr.body, nil)
			if st != http.StatusForbidden {
				t.Errorf("%s: org-stamped narrow key = (%d, %s), want the 403 instance-plane refusal", pr.name, st, truncateForSweep(body, 160))
				continue
			}
			norm := strings.Replace(body, pr.surface+" is the instance plane", "<surface> is the instance plane", 1)
			if norm != wantShape {
				t.Errorf("%s: refusal shape drifted from the settings gate — got %s want %s", pr.name, truncateForSweep(norm, 200), truncateForSweep(wantShape, 200))
			}
		}

		// DB honesty: nothing moved.
		for k, q := range census {
			if n := count(q); n != before[k] {
				t.Errorf("DB honesty [%s]: %d rows before the barrage, %d after — the 403 must precede every mutation", k, before[k], n)
			}
		}

		// The org-bound WILDCARD PAT is refused too (the middleware's star
		// gate — a different 403, same tenant boundary).
		if st, _ := e.raw(http.MethodGet, "/api/v1/status", b.bPAT, "", nil); st != http.StatusForbidden {
			t.Errorf("org-bound wildcard PAT on /status = %d, want 403 (star gate)", st)
		}

		// INSTANCE-PLANE CONTROLS: the operator drives one lane per family
		// end to end (the wiring refusals — 503 no-manager / plugins-off on
		// this scratch server — prove the gate PASSED; 401/403 would not).
		if st, body := e.admin("GET", "/api/v1/admin/config/status", nil); st != http.StatusOK && st != http.StatusServiceUnavailable {
			t.Errorf("operator config status: %d %v", st, body)
		}
		if st, body := e.admin("POST", "/api/v1/admin/config/reload", nil); st != http.StatusOK && st != http.StatusServiceUnavailable && st != http.StatusConflict {
			t.Errorf("operator config reload: %d %v", st, body)
		}
		if st, _ := e.call("PUT", "/api/v1/config/vars", sweepAdminToken, map[string]any{"vars": []map[string]any{{"name": "batt_cfgctl", "value": "x", "description": "fixround control"}}}); st != http.StatusOK {
			t.Fatalf("operator vars set: %d", st)
		}
		if st, _ := e.call("DELETE", "/api/v1/config/vars/batt_cfgctl", sweepAdminToken, nil); st != http.StatusOK {
			t.Fatalf("operator vars delete: %d", st)
		}
		if st, _ := e.call("PUT", "/api/v1/config/links", sweepAdminToken, map[string]any{"links": []map[string]any{{"name": "batt-stamp-ctl", "url_template": "https://x.example.test/{props.branch}"}}}); st != http.StatusOK {
			t.Fatalf("operator links put: %d", st)
		}
		st, rbody := e.admin("POST", "/api/v1/config/requirements-sources", map[string]any{"name": "batt-stamp-req", "labelName": "requirement", "linkType": "requirement"})
		if st != http.StatusCreated {
			t.Fatalf("operator req-source create: %d %v", st, rbody)
		}
		reqID, _ := rbody["data"].(map[string]any)["id"].(string)
		if st, _ := e.admin("DELETE", "/api/v1/config/requirements-sources/"+reqID, nil); st != http.StatusNoContent {
			t.Fatalf("operator req-source delete: %d", st)
		}
		st, mbody := e.admin("POST", "/api/v1/config/milestone-sources", map[string]any{"name": "batt-stamp-mst", "propertyKey": "milestone", "keyPattern": `^(\d+\.\d+)`, "nameTemplate": "v{g1}"})
		if st != http.StatusCreated {
			t.Fatalf("operator mst-source create: %d %v", st, mbody)
		}
		mstID, _ := mbody["data"].(map[string]any)["id"].(string)
		if st, _ := e.admin("DELETE", "/api/v1/config/milestone-sources/"+mstID, nil); st != http.StatusNoContent {
			t.Fatalf("operator mst-source delete: %d", st)
		}
		if st, _ := e.admin("PUT", "/api/v1/admin/triage/resolution-policy", map[string]any{"mode": "occurrence", "n": 3}); st != http.StatusOK {
			t.Fatalf("operator resolution-policy put: %d", st)
		}
		var policyRows int64
		if err := e.dbh.Read.QueryRowContext(ctx, e.dbh.Rebind(
			`SELECT COUNT(*) FROM settings WHERE name = 'triage.resolution'`)).Scan(&policyRows); err != nil || policyRows != 1 {
			t.Errorf("operator policy row: %d (err %v), want 1 — the control lane must actually write", policyRows, err)
		}
		if st, _ := e.admin("GET", "/api/v1/notifications", nil); st != http.StatusOK {
			t.Errorf("operator notifications list: %d", st)
		}
		if st, _ := e.admin("GET", "/api/v1/plugins", nil); st != http.StatusOK && st != http.StatusServiceUnavailable {
			t.Errorf("operator plugins list: %d (200 or the plugins-off 503 — never the gate)", st)
		}
		// /status: the operator sees the full instance payload (the shape
		// decision: storage_usage is the instance-wide ledger view).
		st, sbody := e.admin("GET", "/api/v1/status", nil)
		if st != http.StatusOK {
			t.Fatalf("operator status: %d %v", st, sbody)
		}
		if _, ok := sbody["data"].(map[string]any)["storage_usage"]; !ok {
			t.Errorf("operator status payload lost storage_usage: %v", sbody)
		}
		// The instance_admin session (the operations plane) passes too.
		if st, _ := e.call("GET", "/api/v1/status", b.bSess, nil); st != http.StatusOK {
			t.Errorf("instance_admin session status: %d — the operations plane passes by design", st)
		}
	})

	// The tracker family is ORG-STORE scoped (the store predicates the
	// caller org — a pre-existing fix): the org-B key's replace lands in
	// org B only, org A's layer survives untouched, and the preview's
	// by-name lookup resolves inside the caller's layer (the fix-round
	// gap: the store's Def(name) walked the whole instance's merged
	// layer, making a foreign org's tracker config previewable by name).
	t.Run("tracker lanes org-store", func(t *testing.T) {
		cfgKey := e.battMintOrgKey(t, "batt-stamp-trk", orgB, []string{"config:read", "config:write"})
		orgOf := func(name string) string {
			var org string
			if err := e.dbh.Read.QueryRowContext(ctx, e.dbh.Rebind(
				`SELECT org_id FROM trackers WHERE name = ?`), name).Scan(&org); err != nil {
				t.Fatalf("tracker row %s: %v", name, err)
			}
			return org
		}
		// ORG A's victim layer, seeded via the OPERATOR (whose unstamped
		// writes land the default org — orgIfSet's law).
		if st, body := e.admin("PUT", "/api/v1/config/trackers", map[string]any{"trackers": []map[string]any{{
			"name": "gh-orga", "type": "github", "base_url": "https://gh.example.test", "repo": "acme/app",
		}}}); st != http.StatusOK {
			t.Fatalf("orgA tracker seed: %d %v", st, body)
		}
		if org := orgOf("gh-orga"); org != model.DefaultOrgID {
			t.Fatalf("orgA tracker landed org %q, want the default org", org)
		}
		// The org-B replace: its own layer only.
		if st, body := e.call("PUT", "/api/v1/config/trackers", cfgKey, map[string]any{"trackers": []map[string]any{{
			"name": "gh-orgb", "type": "github", "base_url": "https://gh-b.example.test", "repo": "acme/b",
		}}}); st != http.StatusOK {
			t.Fatalf("orgB tracker replace: %d %v", st, body)
		}
		if org := orgOf("gh-orgb"); org != orgB {
			t.Fatalf("orgB tracker landed org %q, want %s (the caller's stamp)", org, orgB)
		}
		if org := orgOf("gh-orga"); org != model.DefaultOrgID {
			t.Fatalf("CROSS-ORG DAMAGE: org A's tracker row moved to %q under the org-B replace", org)
		}
		// The org-B list sees its own layer, never org A's.
		st, body := e.call("GET", "/api/v1/config/trackers", cfgKey, nil)
		if st != http.StatusOK {
			t.Fatalf("orgB tracker list: %d %v", st, body)
		}
		raw, _ := json.Marshal(body)
		if bytes.Contains(raw, []byte("gh-orga")) {
			t.Errorf("CROSS-ORG LEAK: org-B tracker list carries org A's gh-orga")
		}
		if !bytes.Contains(raw, []byte("gh-orgb")) {
			t.Errorf("orgB tracker list lost its own gh-orgb")
		}
		// PREVIEW: a foreign org's tracker NAME is the byte-identical 404
		// of a ghost name (the org-scoped lookup; the echoed name is the
		// requester's own string, normalized like every battery leg); the
		// own-org name passes the lookup and refuses at the defect instead.
		fs, fb := e.raw(http.MethodPost, "/api/v1/config/trackers/preview", cfgKey, `{"name":"gh-orga","defect_id":"defect-sw-miss"}`, nil)
		ms, mb := e.raw(http.MethodPost, "/api/v1/config/trackers/preview", cfgKey, `{"name":"trk-sw-miss","defect_id":"defect-sw-miss"}`, nil)
		fb, mb = strings.ReplaceAll(fb, "gh-orga", "<name>"), strings.ReplaceAll(mb, "trk-sw-miss", "<name>")
		if fs != ms || fb != mb {
			t.Errorf("CROSS-ORG ORACLE [tracker preview]: org A's tracker name = (%d, %s) but the ghost twin = (%d, %s)", fs, truncateForSweep(fb, 200), ms, truncateForSweep(mb, 200))
		}
		if fs != http.StatusNotFound {
			t.Errorf("org-B preview of org A's tracker name = %d, want the no-leak 404", fs)
		}
		ost, obody := e.raw(http.MethodPost, "/api/v1/config/trackers/preview", cfgKey, `{"name":"gh-orgb","defect_id":"defect-sw-miss"}`, nil)
		if ost != http.StatusNotFound || !strings.Contains(obody, "defect-not-found") {
			t.Errorf("own-org preview = (%d, %s): the def lookup must PASS (the refusal names the defect, not the tracker)", ost, truncateForSweep(obody, 160))
		}
	})

	// The analytics lanes are the PROVEN NON-TENANT plane: reachable by
	// org-bound principals BY DESIGN (the TUI session ruling), and the
	// enforcement is the payload law — the active check answers three
	// global fields, byte-identical for every principal, and the event
	// lane's closed grammar never carries tenant data.
	t.Run("analytics non-tenant", func(t *testing.T) {
		aTri := e.battMintOrgKey(t, "batt-nontenant-a", model.DefaultOrgID, []string{"results:read"})
		bTri := e.battMintOrgKey(t, "batt-nontenant-b", orgB, []string{"results:read"})
		as, ab := e.raw(http.MethodGet, "/api/v1/analytics/active", aTri, "", nil)
		bs, bb := e.raw(http.MethodGet, "/api/v1/analytics/active", bTri, "", nil)
		if as != http.StatusOK || bs != http.StatusOK {
			t.Fatalf("analytics active: orgA=%d orgB=%d — the TUI plane serves org-bound principals by design", as, bs)
		}
		if ab != bb {
			t.Errorf("NON-TENANT SHAPE BROKEN: org A's active body ≠ org B's — the lane must not address principals (%s vs %s)", truncateForSweep(ab, 120), truncateForSweep(bb, 120))
		}
		var payload map[string]any
		if err := json.Unmarshal([]byte(ab), &payload); err != nil {
			t.Fatalf("active body: %v", err)
		}
		if len(payload) != 3 || payload["active"] == nil || payload["provider"] == nil || payload["errors"] == nil {
			t.Errorf("active payload keys = %v, want exactly {active, provider, errors} — no tenant data may ride the shape", payload)
		}
		// The event lane: the closed grammar drops smuggled props (204
		// fire-and-forget; the DATA-CONTENT BAN is the enforcement).
		if st, _ := e.raw(http.MethodPost, "/api/v1/analytics/event", bTri, `{"name":"tui_view","props":{"view":"results","user":"`+tenaMarkerA+`"}}`, nil); st != http.StatusNoContent {
			t.Errorf("org-B analytics event = %d, want 204 (fire-and-forget)", st)
		}
	})

	// ROTATION CONTROL, LAST (the boot operator token dies with it): the
	// operator CAN rotate the admin token through the settings lane — the
	// lane works for the instance plane; the refusal above was the ORG
	// STAMP, never the lane itself. The rotated token authenticates as
	// instance admin and the boot token stops (digest sync).
	t.Run("admin-token rotation control", func(t *testing.T) {
		if st, _ := e.admin("PUT", "/api/v1/settings", map[string]any{"name": "auth.admin_token", "value": rotated}); st != http.StatusOK {
			t.Fatalf("operator rotation: %d", st)
		}
		if st, _ := e.raw(http.MethodGet, "/api/v1/admin/audit", sweepAdminToken, "", nil); st != http.StatusUnauthorized {
			t.Fatalf("boot operator token after rotation: %d, want 401", st)
		}
		if st, _ := e.raw(http.MethodGet, "/api/v1/admin/audit", rotated, "", nil); st != http.StatusOK {
			t.Fatalf("rotated operator token: %d, want 200 (the running middleware's digest stays in sync)", st)
		}
	})
}

// TestOrgsAttachmentRefOrgStampSweepSurvival (finding 5, MED): the tus
// attachment INSERT and the comment-attachment INSERT stamp org_id
// explicitly — a non-default-org attachment row survives the GC blob
// sweep (the mark scan sees the owning-org pair) and its bytes are
// metered to its org's ledger. The run-8 reproduction: the default-org
// stamp left the owning-org blob unmarked and the sweep DELETED the
// live foreign-org blob.
func TestOrgsAttachmentRefOrgStampSweepSurvival(t *testing.T) {
	t.Parallel()
	b := bootBattEnv(t)
	e := b.sweepEnv
	ctx := context.Background()

	// --- TUS LEG: a real upload into org B's project -------------------------
	content := []byte("orgb-attachment-payload-for-the-sweep")
	sum := sha256.Sum256(content)
	hashHex := hex.EncodeToString(sum[:])

	// The run + a result DECLARING the attachment source, seeded DIRECT
	// (org-stamped org B — this box's /home sits at the 90% disk cap, so
	// the ingest API's disk guard 507s intermittently; the seed's org
	// stamp is exactly what the tus plane's own resolution would produce
	// for this project, which is what the lane under test carries).
	must := func(q string, args ...any) {
		if _, err := e.dbh.Write.ExecContext(ctx, e.dbh.Rebind(q), args...); err != nil {
			t.Fatalf("orgB seed: %v", err)
		}
	}
	runID := "tena-b-run-att"
	caseID := "tena-b-case-att"
	nowMs := time.Now().UnixMilli()
	must(`INSERT INTO test_cases (id, org_id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
		VALUES (?, ?, ?, 'tena-b-case-att', 'full-name-hash', 'orgB att case', 'orgB att case', ?, ?)`,
		caseID, orgB, orgBProj, runID, nowMs)
	must(`INSERT INTO testruns (id, org_id, project_id, external_ref, lifecycle, verdict, finished_at, created_at, cnt_failed, cnt_total)
		VALUES (?, ?, ?, 'tena-b-att', 'finished', 'passed', ?, ?, 0, 1)`, runID, orgB, orgBProj, nowMs, nowMs)
	must(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, name, full_name, attachments_json, created_at)
		VALUES (abs(random()), 'tena-b-res-att', ?, ?, ?, 'f.json', 1, 'passed', 'orgB attachment run', 'orgB attachment run', ?, ?)`,
		runID, orgBProj, caseID, `[{"name":"orgb-att.bin","source":"orgb-att.bin","type":"application/octet-stream"}]`, nowMs)
	// Creation-with-upload: one POST carries the whole body.
	mount := "/api/v1/projects/" + orgBProj + "/testruns/" + runID + "/attachments/upload"
	meta := "filename " + base64.StdEncoding.EncodeToString([]byte("orgb-att.bin"))
	req, err := http.NewRequest(http.MethodPost, e.ts.URL+mount, bytes.NewReader(content))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Tus-Resumable", "1.0.0")
	req.Header.Set("Authorization", "Bearer "+sweepAdminToken)
	req.Header.Set("Upload-Length", fmt.Sprint(len(content)))
	req.Header.Set("Upload-Metadata", meta)
	req.Header.Set("Content-Type", "application/offset+octet-stream")
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("tus upload = %d", resp.StatusCode)
	}
	// The completion pool runs behind the response: wait for the row.
	deadline := time.Now().Add(10 * time.Second)
	var attOrg string
	for time.Now().Before(deadline) {
		_ = e.dbh.Read.QueryRowContext(ctx, e.dbh.Rebind(
			`SELECT org_id FROM attachments WHERE hash = ?`), hashHex).Scan(&attOrg)
		if attOrg != "" {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	if attOrg != orgB {
		t.Fatalf("tus attachments row org_id = %q, want %s — the INSERT must stamp the owning org (finding 5)", attOrg, orgB)
	}

	// --- COLLAB LEG: a comment attachment in org B ---------------------------
	// (the case row is seeded above — the result row needed its id)
	csum := sha256.Sum256([]byte("orgb-comment-attachment-payload"))
	cHash := hex.EncodeToString(csum[:])
	cst, cbody := e.admin("POST", "/api/v1/projects/"+orgBProj+"/testcases/"+caseID+"/comments", map[string]any{
		"body": "orgB attachment comment",
		"attachments": []map[string]any{{
			"name": "orgb-comment.bin", "mime": "application/octet-stream",
			"data": base64.StdEncoding.EncodeToString([]byte("orgb-comment-attachment-payload")),
		}},
	})
	if cst != http.StatusCreated && cst != http.StatusOK {
		t.Fatalf("orgB comment: %d %v", cst, cbody)
	}
	var refOrg string
	if err := e.dbh.Read.QueryRowContext(ctx, e.dbh.Rebind(
		`SELECT org_id FROM case_comment_attachments WHERE hash = ?`), cHash).Scan(&refOrg); err != nil || refOrg != orgB {
		t.Fatalf("case_comment_attachments row org_id = %q (err %v), want %s — the INSERT must stamp the owning org", refOrg, err, orgB)
	}

	// --- METERING: the ledger rows are stamped to org B -----------------------
	for _, h := range []string{hashHex, cHash} {
		var n int
		if err := e.dbh.Read.QueryRowContext(ctx, e.dbh.Rebind(
			`SELECT COUNT(*) FROM blobs WHERE org_id = ? AND hash = ? AND refcount > 0`), orgB, h).Scan(&n); err != nil || n != 1 {
			t.Fatalf("metering ledger row (org %s, %s…): n=%d err=%v — the quota joins key on (org_id, hash); a default-org stamp means unmetered bytes", orgB, h[:8], n, err)
		}
	}
	// The usage view meters the bytes to org B (the org-bound union).
	ust, ubody := e.admin("GET", "/api/v1/admin/usage?scope=org", nil)
	if ust != http.StatusOK {
		t.Fatalf("usage view: %d", ust)
	}
	data, _ := ubody["data"].(map[string]any)
	if blob, _ := data["blob_bytes"].(float64); blob < float64(len(content)) {
		t.Fatalf("org-B usage blob_bytes = %v — must include the attachment payload (%d bytes)", blob, len(content))
	}

	// --- SWEEP SURVIVAL: age the clock past grace, run the real GC ------------
	// With the bug, the attachments row carried the DEFAULT org: the
	// mark scan never marked (orgB, hash), the pre-delete re-check
	// counted zero, and the sweep deleted the LIVE org-B blob. With the
	// fix the mark set covers the owning-org pairs.
	gcNow := time.Now().Add(30 * 24 * time.Hour)
	summary, err := ops.RunGC(ctx, e.dbh, e.store, ops.RetentionView{
		Global: ops.Ladder{AttachmentsLargeDays: 3650, AttachmentsDays: 3650, RawPassedDays: 3650, RawFailedDays: 3650, ResultGraceDays: 3650, TestRunDays: 9999, LargeSizeBytes: 1 << 40}, Projects: map[string]ops.ProjectRetention{},
	}, ops.GCOptions{GraceDays: 7, Now: func() time.Time { return gcNow }})
	if err != nil {
		t.Fatalf("gc run: %v (%+v)", err, summary)
	}
	// The blob object is still in the store, its ref rows and ledger
	// rows still live — silent data loss is the bug this pins.
	rc, gerr := e.store.Get(ctx, orgB+"/blobs/"+hashHex)
	if gerr != nil {
		t.Fatalf("owning-org blob DELETED by the sweep (silent data loss): %v (summary %+v)", gerr, summary)
	}
	_ = rc.Close()
	var live int
	if err := e.dbh.Read.QueryRowContext(ctx, e.dbh.Rebind(
		`SELECT COUNT(*) FROM attachments WHERE org_id = ? AND hash = ? AND deleted_at IS NULL`), orgB, hashHex).Scan(&live); err != nil || live != 1 {
		t.Fatalf("attachment row after sweep: n=%d err=%v", live, err)
	}
	if err := e.dbh.Read.QueryRowContext(ctx, e.dbh.Rebind(
		`SELECT COUNT(*) FROM blobs WHERE org_id = ? AND hash = ?`), orgB, hashHex).Scan(&live); err != nil || live != 1 {
		t.Fatalf("ledger row after sweep: n=%d err=%v — the sweep deletes the ledger only with the blob", live, err)
	}
	// The comment attachment's blob survives the same sweep (mark scan
	// covers case_comment_attachments).
	if rc, err := e.store.Get(ctx, orgB+"/blobs/"+cHash); err != nil {
		t.Fatalf("comment attachment blob DELETED by the sweep: %v", err)
	} else {
		_ = rc.Close()
	}
}

// stampLaneDisposition declares, for EVERY route the middleware resolves
// to KindGlobal (the admin/instance planes an org-stamped NARROW-scope
// key can reach — the star gate admits deliberate explicit delegations),
// how the org stamp is enforced on that lane. A new KindGlobal lane with
// no entry REDS TestOrgStampLaneInventory: classify it (and probe it)
// before it ships. This is the run-8 systemic recommendation — the
// route-table inventory that keeps the org-stamp family closed.
//
// Fix-round MUST-1 law: "open" is REFUSED — every lane a narrow key can
// hold is either gated (instance-gate), org-scoped at its store
// (org-store/org-filter/spaces-precheck/gov-plane/org-stamped-create) or
// PROVEN non-tenant (non-tenant: the payload law is the enforcement and
// the battery pins the shape — no tenant data in, no tenant data out).
type stampLaneDisposition struct {
	kind string // instance-gate | org-store | org-filter | spaces-precheck | gov-plane | org-stamped-create | non-tenant
	note string // where the enforcement lives / the payload law for non-tenant
}

var stampLaneInventory = map[string]stampLaneDisposition{
	// --- instance-plane gate (add-audit-fixes-4 finding 1; probed by
	// TestOrgsStampCarryingLanesEnforced) ----------------------------------
	"GET /api/v1/settings":            {"instance-gate", "instancePlaneGate: settings list"},
	"PUT /api/v1/settings":            {"instance-gate", "instancePlaneGate: admin-token rotation above all"},
	"DELETE /api/v1/settings/{name}":  {"instance-gate", "instancePlaneGate: settings delete"},
	"GET /api/v1/settings/export":     {"instance-gate", "instancePlaneGate: global-plane export"},
	"POST /api/v1/settings/import":    {"instance-gate", "instancePlaneGate: global-plane import"},
	"GET /api/v1/admin/config/export": {"instance-gate", "instancePlaneGate: config export"},

	// --- org-scoped key store (finding 4 + rule B6; probed) ------------------
	"POST /api/v1/admin/keys":        {"org-store", "Create clamps to the caller's org (B6)"},
	"GET /api/v1/admin/keys":         {"org-store", "List(org) filters on the stamp"},
	"GET /api/v1/admin/keys/{id}":    {"org-store", "Get(org, id): foreign = not-found"},
	"DELETE /api/v1/admin/keys/{id}": {"org-store", "Revoke(org, id) (finding 4): foreign = not-found, victim stays valid"},

	// --- org-filtered audit (finding 3; probed) -------------------------------
	"GET /api/v1/admin/audit": {"org-filter", "ListAuditOrg for org-bound principals; instance plane whole-stream"},

	// --- usage analytics (add-audit-fixes-3 finding 2) ------------------------
	"GET /api/v1/admin/usage":          {"org-store", "orgRootStamp binds the view (TestOrgsUsageViewOrgBound)"},
	"POST /api/v1/admin/usage/refresh": {"org-store", "the freshness verb answers the SAME org-bound envelope (orgRootStamp); the recompute itself is instance-wide derived data"},

	// --- the orgs root plane (add-audit-fixes-3 finding 4 + orgScope) ---------
	"POST /api/v1/admin/orgs":        {"instance-gate", "org creation is instance-plane (org.create.denied)"},
	"GET /api/v1/admin/orgs":         {"org-store", "org-bound principals list their own org only"},
	"PUT /api/v1/admin/orgs/{id}":    {"org-store", "orgScope: foreign org = no-leak 404"},
	"DELETE /api/v1/admin/orgs/{id}": {"org-store", "orgScope + the delete census"},

	// --- spaces (add-audit-fixes-3 finding 1: GetSpace org scoping +
	// spaceOrgGate on settings/role lanes) --------------------------------------
	"POST /api/v1/admin/spaces":                            {"spaces-precheck", "create clamps to the caller's org"},
	"GET /api/v1/admin/spaces":                             {"spaces-precheck", "List(s.org(r))"},
	"GET /api/v1/admin/spaces/{id}":                        {"spaces-precheck", "GetSpace(s.org(r), id)"},
	"PUT /api/v1/admin/spaces/{id}":                        {"spaces-precheck", "GetSpace pre-check"},
	"DELETE /api/v1/admin/spaces/{id}":                     {"spaces-precheck", "GetSpace pre-check"},
	"PUT /api/v1/admin/spaces/{id}/icon":                   {"spaces-precheck", "GetSpace pre-check on the icon set (fix-nav-selectors); the store write re-checks org+id"},
	"DELETE /api/v1/admin/spaces/{id}/icon":                {"spaces-precheck", "GetSpace pre-check on the icon clear"},
	"GET /api/v1/admin/spaces/{id}/settings":               {"spaces-precheck", "spaceOrgGate (TestOrgsSpacesSettingsRoleLanesNoLeak)"},
	"PUT /api/v1/admin/spaces/{id}/settings":               {"spaces-precheck", "spaceOrgGate"},
	"DELETE /api/v1/admin/spaces/{id}/settings/{key}":      {"spaces-precheck", "spaceOrgGate"},
	"POST /api/v1/admin/spaces/{id}/projects/{project}":    {"spaces-precheck", "GetSpace pre-check on assign"},
	"DELETE /api/v1/admin/spaces/{id}/projects/{project}":  {"spaces-precheck", "GetSpace pre-check on unassign"},
	"PUT /api/v1/admin/users/{id}/space-roles/{space}":     {"spaces-precheck", "spaceOrgGate"},
	"DELETE /api/v1/admin/users/{id}/space-roles/{space}":  {"spaces-precheck", "spaceOrgGate"},
	"PUT /api/v1/admin/groups/{id}/space-roles/{space}":    {"spaces-precheck", "spaceOrgGate"},
	"DELETE /api/v1/admin/groups/{id}/space-roles/{space}": {"spaces-precheck", "spaceOrgGate"},

	// --- virtual projects (org-scoped store) -----------------------------------
	"GET /api/v1/admin/virtual-projects":                 {"org-store", "vstore.List(s.org(r))"},
	"POST /api/v1/admin/virtual-projects":                {"org-store", "create stamps the caller org"},
	"GET /api/v1/admin/virtual-projects/{id}":            {"org-store", "vstore.Get(s.org(r), id)"},
	"PUT /api/v1/admin/virtual-projects/{id}":            {"org-store", "vstore.Update(s.org(r), …)"},
	"DELETE /api/v1/admin/virtual-projects/{id}":         {"org-store", "vstore.Delete(s.org(r), id)"},
	"GET /api/v1/admin/virtual-projects/{id}/visibility": {"org-store", "org-scoped visibility read"},

	// --- explicit project create -------------------------------------------------
	"POST /api/v1/projects": {"org-stamped-create", "the project lands in the CALLER's org (s.org(r))"},

	// --- instance-plane gate, fix-round MUST-1 (the DECLARED-OPEN wave
	// closed): the config family, the notifications admin plane, the
	// plugin registry/credential lanes and /status are INSTANCE planes —
	// the stores carry no org dimension (every org's data at once) or
	// mint instance credentials; org-stamped narrow delegations stop at
	// the tenant boundary with the uniform instance-plane-only 403
	// (probed: TestOrgsStampCarryingLanesEnforced/config-family). --------
	"GET /api/v1/admin/config/status":            {"instance-gate", "instancePlaneGate: config load state + drift"},
	"POST /api/v1/admin/config/reload":           {"instance-gate", "instancePlaneGate: reload re-wires the whole instance"},
	"GET /api/v1/admin/triage/resolution-policy": {"instance-gate", "instancePlaneGate: the inheritance root every org's defects read"},
	"PUT /api/v1/admin/triage/resolution-policy": {"instance-gate", "instancePlaneGate: the inheritance root policy"},
	"GET /api/v1/config/vars":                    {"instance-gate", "instancePlaneGate: template vars interpolate every org's surfaces"},
	"PUT /api/v1/config/vars":                    {"instance-gate", "instancePlaneGate: template vars"},
	"DELETE /api/v1/config/vars/{name}":          {"instance-gate", "instancePlaneGate: template vars"},
	"GET /api/v1/config/links":                   {"instance-gate", "instancePlaneGate: the run-link registry every org renders"},
	"PUT /api/v1/config/links":                   {"instance-gate", "instancePlaneGate: run-link registry"},
	"DELETE /api/v1/config/links/{name}":         {"instance-gate", "instancePlaneGate: run-link registry"},
	// The typed-link registry (b6494da3) landed without a disposition:
	// both handlers open with the same gate as the run-link registry
	// (openspec fix-server-red-set-2, R1; probed: link-types list/put).
	"GET /api/v1/config/link-types":                   {"instance-gate", "instancePlaneGate: the link-type registry every org's links surfaces render"},
	"PUT /api/v1/config/link-types":                   {"instance-gate", "instancePlaneGate: link-type registry replace"},
	"POST /api/v1/config/links/preview":               {"instance-gate", "instancePlaneGate: the links family's editor companion"},
	"GET /api/v1/config/requirements-sources":         {"instance-gate", "instancePlaneGate: the base list every project inherits"},
	"POST /api/v1/config/requirements-sources":        {"instance-gate", "instancePlaneGate: global requirement sources"},
	"PATCH /api/v1/config/requirements-sources/{id}":  {"instance-gate", "instancePlaneGate: global requirement sources"},
	"DELETE /api/v1/config/requirements-sources/{id}": {"instance-gate", "instancePlaneGate: global requirement sources"},
	"GET /api/v1/config/milestone-sources":            {"instance-gate", "instancePlaneGate: the base rules every project inherits"},
	"POST /api/v1/config/milestone-sources":           {"instance-gate", "instancePlaneGate: global milestone rules"},
	"PATCH /api/v1/config/milestone-sources/{id}":     {"instance-gate", "instancePlaneGate: global milestone rules"},
	"DELETE /api/v1/config/milestone-sources/{id}":    {"instance-gate", "instancePlaneGate: global milestone rules"},
	"GET /api/v1/status":                              {"instance-gate", "SHAPE DECISION: instance observability (config drift, plugin health, the INSTANCE-WIDE storage usage) — org-bound principals keep their own view on admin/usage?scope=org"},
	"POST /api/v1/plugins":                            {"instance-gate", "instancePlaneGate: registration MINTS credentials"},
	"GET /api/v1/plugins":                             {"instance-gate", "instancePlaneGate: registry (every plugin's scopes + token state)"},
	"POST /api/v1/plugins/verify":                     {"instance-gate", "instancePlaneGate: credential verification oracle"},
	"GET /api/v1/plugins/{id}":                        {"instance-gate", "instancePlaneGate: registry"},
	"GET /api/v1/plugins/{id}/health":                 {"instance-gate", "instancePlaneGate: live process probe"},
	"POST /api/v1/plugins/{id}/disable":               {"instance-gate", "instancePlaneGate: stops the plugin's lanes for every org"},
	"POST /api/v1/plugins/{id}/enable":                {"instance-gate", "instancePlaneGate: registry state"},
	"POST /api/v1/plugins/{id}/token":                 {"instance-gate", "instancePlaneGate: credential mint (shown once)"},
	"DELETE /api/v1/plugins/{id}/token":               {"instance-gate", "instancePlaneGate: credential revoke (instance-wide stop)"},
	"DELETE /api/v1/plugins/{id}":                     {"instance-gate", "instancePlaneGate: unregister = revoke + stop"},
	"GET /api/v1/notifications":                       {"instance-gate", "instancePlaneGate: EVERY org's subscriptions (delivery addresses)"},
	"POST /api/v1/notifications":                      {"instance-gate", "instancePlaneGate: any-audience subscriptions"},
	"GET /api/v1/notifications/{id}":                  {"instance-gate", "instancePlaneGate: any org's subscription row"},
	"PUT /api/v1/notifications/{id}":                  {"instance-gate", "instancePlaneGate: mute/redirect any org's subscription"},
	"DELETE /api/v1/notifications/{id}":               {"instance-gate", "instancePlaneGate: delete any org's subscription"},

	// --- org-scoped key store (the tracker family predates the sweep —
	// the store predicates the caller org; the preview's by-name lookup
	// was org-scoped by this fix-round). ---------------------------------------
	"GET /api/v1/config/trackers":           {"org-store", "Effective(org): the caller's layer + the deployment file layer"},
	"PUT /api/v1/config/trackers":           {"org-store", "ReplaceAPI(org): swaps only the caller org's rows"},
	"DELETE /api/v1/config/trackers/{name}": {"org-store", "DeleteAPI(org, name)"},
	"POST /api/v1/config/trackers/preview":  {"org-store", "def lookup resolves Effective(org) (fix-round) + the defect isolation check"},

	// --- PROVEN NON-TENANT (the TUI analytics plane): rides results:read
	// — the SAME session/PAT the TUI holds, org-bound in every org-mode
	// deployment BY DESIGN (the add-pluggable-analytics ruling). The
	// payload law is the enforcement: the active check answers three
	// global fields with no org dimension, the event lane forwards the
	// closed grammar only (DATA-CONTENT BAN). Probed shape in the stamp
	// battery (analytics non-tenant). ------------------------------------------
	"GET /api/v1/analytics/active": {"non-tenant", "three global fields {active, provider, errors}; byte-identical for every principal"},
	"POST /api/v1/analytics/event": {"non-tenant", "closed event grammar only — no tenant data can ride the lane"},
}

// TestOrgStampLaneInventory holds the class closed (run-8's systemic
// recommendation): every KindGlobal route MUST carry an inventory
// disposition, every disposition kind other than "open" MUST name a
// real enforcement, and the inventory may never go stale (an entry for
// a lane that no longer resolves reds too — dead classifications lie).
// Fix-round MUST-1: "open" is REFUSED outright — a lane whose scope a
// narrow key can hold is never acceptable as open; gate it
// (instance-gate), scope it org-first (org-store/org-filter/…) or prove
// it non-tenant with a payload law the battery pins (non-tenant).
func TestOrgStampLaneInventory(t *testing.T) {
	t.Parallel()
	seen := map[string]bool{}
	for _, pattern := range sweepMuxPatterns(t) {
		method, path, ok := strings.Cut(pattern, " ")
		if !ok || method == "OPTIONS" {
			continue
		}
		segs := strings.Split(path, "/")
		for i, s := range segs {
			if strings.HasPrefix(s, "{") && strings.HasSuffix(s, "}") {
				segs[i] = "probe-id"
			}
		}
		rt, _, ok2 := auth.ResolveRoute(method, strings.Join(segs, "/"))
		if !ok2 || rt.Kind != auth.KindGlobal {
			continue
		}
		seen[pattern] = true
		d, okd := stampLaneInventory[pattern]
		if !okd {
			t.Errorf("ORG-STAMP INVENTORY GAP: %s resolves KindGlobal (an org-stamped narrow-scope key reaches it) but carries no disposition — classify it in stampLaneInventory and, unless genuinely instance-public, probe it in the stamp battery", pattern)
			continue
		}
		switch d.kind {
		case "instance-gate", "org-store", "org-filter", "spaces-precheck", "gov-plane", "org-stamped-create", "non-tenant":
			if strings.TrimSpace(d.note) == "" {
				t.Errorf("%s: disposition %q carries no note — name the enforcement (or the payload law for non-tenant)", pattern, d.kind)
			}
		case "open":
			t.Errorf("%s: disposition REFUSED (fix-round MUST-1) — a lane whose scope a narrow key can hold is never open; gate it (instancePlaneGate), scope it org-first, or prove it non-tenant and probe the shape", pattern)
		default:
			t.Errorf("%s: unknown disposition kind %q", pattern, d.kind)
		}
	}
	for pattern := range stampLaneInventory {
		if !seen[pattern] {
			t.Errorf("ORG-STAMP INVENTORY STALE: %s no longer resolves KindGlobal — delete or reclassify its entry", pattern)
		}
	}
	if len(seen) < 60 {
		t.Fatalf("inventory walk saw only %d KindGlobal lanes — the walk broke, fix the test", len(seen))
	}
}
