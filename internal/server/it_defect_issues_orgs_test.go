// The pointed cross-org law on the defect-issue surfaces (openspec
// add-defect-issues): lives in the internal package beside bootBattEnv
// and the sweep helpers it borrows (the S0/D0 orgs batteries' pattern).
// Pins: foreign-ORG defect ids under the caller's own project are
// byte-identical to miss twins on every new endpoint; the foreign-ORG
// project URL is the no-leak project 404; and the org-admin ruling —
// content-blind 403, byte-identical for real and missing own-org
// defects (a real org-B defect with a real link row is seeded so the
// 403 provably never depends on existence).
package server

import (
	"net/http"
	"strings"
	"testing"
)

func TestDefectIssuesCrossOrgNoLeak(t *testing.T) {
	t.Parallel()
	b := bootBattEnv(t)
	e, s := b.sweepEnv, b.victimA

	// Seed one manual link on the org-A victim defect (the admin token
	// stamps org A) so a real link id exists for the delete probe.
	st, lbody := e.admin("POST", "/api/v1/projects/"+orgAProj+"/defects/"+s.defect+"/issues",
		map[string]any{"url": "https://github.com/acme/app/issues/42", "title": "TENAA chip"})
	if st != http.StatusCreated {
		t.Fatalf("seed org-A issue link: %d %v", st, lbody)
	}
	linkID, _ := lbody["data"].(map[string]any)["issue"].(map[string]any)["id"].(string)
	if linkID == "" {
		t.Fatal("seeded link id missing")
	}

	probes := []struct {
		name       string
		method     string
		suffix     string
		missSuffix string
		body       string
	}{
		{"list", http.MethodGet, "/defects/" + s.defect + "/issues", "/defects/id-sw-miss/issues", ""},
		{"draft", http.MethodGet, "/defects/" + s.defect + "/issue-draft", "/defects/id-sw-miss/issue-draft", ""},
		{"link", http.MethodPost, "/defects/" + s.defect + "/issues", "/defects/id-sw-miss/issues", `{"url":"https://github.com/acme/app/issues/1"}`},
		{"unlink", http.MethodDelete, "/defects/" + s.defect + "/issues/" + linkID, "/defects/id-sw-miss/issues/" + linkID, ""},
		{"create", http.MethodPost, "/defects/" + s.defect + "/issues/create", "/defects/id-sw-miss/issues/create", `{"tracker":"gh"}`},
	}
	for _, p := range probes {
		fSt, fRaw := e.raw(p.method, "/api/v1/projects/"+orgBProj+p.suffix, b.bSess, p.body, nil)
		mSt, mRaw := e.raw(p.method, "/api/v1/projects/"+orgBProj+p.missSuffix, b.bSess, p.body, nil)
		fRaw = strings.ReplaceAll(fRaw, s.defect, "id-sw-miss")
		fRaw = strings.ReplaceAll(fRaw, linkID, "id-sw-miss")
		if fSt != mSt || fRaw != mRaw {
			t.Errorf("DI-ORG %s: org-A ids = (%d, %s) but miss twin = (%d, %s) — foreign and missing must be byte-identical",
				p.name, fSt, truncateForSweep(fRaw, 160), mSt, truncateForSweep(mRaw, 160))
		}
		if strings.Contains(fRaw, tenaMarkerA) {
			t.Errorf("DI-ORG %s leaked org-A markers: %s", p.name, truncateForSweep(fRaw, 160))
		}
		// The foreign-ORG project URL is the byte-exact no-leak 404.
		pSt, pRaw := e.raw(p.method, "/api/v1/projects/"+orgAProj+p.suffix, b.bSess, p.body, nil)
		if pSt != 404 || !strings.Contains(pRaw, `"project-not-found"`) {
			t.Errorf("DI-ORG %s: foreign-org project = (%d, %s)", p.name, pSt, truncateForSweep(pRaw, 160))
		}
	}

	// The org-admin ruling (content-blind 403): a REAL org-B defect with
	// a REAL manual link answers byte-identically to a miss twin —
	// existence is not leakable data to the admin plane.
	if _, err := e.dbh.Write.Exec(`INSERT INTO defects (id, org_id, project_id, title, state, category, created_at, updated_at)
		VALUES ('tena-b-defect-1', ?, ?, 'TENAB defect', 'known', 'product', 1000, 1000)`, orgB, orgBProj); err != nil {
		t.Fatalf("seed org-B defect: %v", err)
	}
	if _, err := e.dbh.Write.Exec(`INSERT INTO external_links (id, org_id, project_id, owner_kind, owner_id, type_key, url, tracker, ref, title, added_by, added_at)
		VALUES ('tena-b-link-1', ?, ?, 'defect', 'tena-b-defect-1', 'issue', 'https://github.com/acme/b/issues/5', 'github', 'acme/b#5', 'TENAB chip', 'seed', 1000)`,
		orgB, orgBProj); err != nil {
		t.Fatalf("seed org-B link: %v", err)
	}
	adminLogin := "tena.orgb.contentblind"
	u := e.createUser(t, adminLogin, false)
	if _, err := e.dbh.Write.Exec(`UPDATE users SET org_id = ? WHERE id = ?`, orgB, u); err != nil {
		t.Fatal(err)
	}
	if _, err := e.dbh.Write.Exec(`UPDATE org_members SET org_id = ?, role = 'admin', disabled = 0 WHERE user_id = ?`, orgB, u); err != nil {
		t.Fatal(err)
	}
	adminSess := e.login(t, adminLogin)
	for _, p := range probes {
		real := strings.ReplaceAll(strings.ReplaceAll(p.suffix, s.defect, "tena-b-defect-1"), linkID, "tena-b-link-1")
		rSt, rRaw := e.raw(p.method, "/api/v1/projects/"+orgBProj+real, adminSess, p.body, nil)
		mSt, mRaw := e.raw(p.method, "/api/v1/projects/"+orgBProj+p.missSuffix, adminSess, p.body, nil)
		if rSt != 403 || rSt != mSt || rRaw != mRaw {
			t.Errorf("DI-ADMIN %s: real = (%d, %s) but miss = (%d, %s) — org-admin must be content-blind 403, byte-identical",
				p.name, rSt, truncateForSweep(rRaw, 160), mSt, truncateForSweep(mRaw, 160))
		}
	}
}
