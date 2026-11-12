// The pointed cross-org law on the D0 defect-view surfaces (add-defect-view-refactoring
// R1): lives in the internal package beside bootBattEnv and the sweep helpers it borrows
// (the S0 orgs battery's pattern — it_defectview_s0_orgs_test.go).
package server

import (
	"net/http"
	"strings"
	"testing"
)

// TestDefectD0CrossOrgNoLeak: a foreign ORG's defect id under the
// caller's own org-B project is byte-identical to a miss twin on both
// new surfaces (the route sweep walks them generically; this is the
// pointed pin), and the foreign-ORG project URL answers the byte-exact
// no-leak project 404.
func TestDefectD0CrossOrgNoLeak(t *testing.T) {
	t.Parallel()
	b := bootBattEnv(t)
	e := b.sweepEnv
	s := b.victimA

	for _, probe := range []struct{ name, suffix, missSuffix string }{
		{"preview", "/defects/" + s.defect + "/pattern/preview", "/defects/id-sw-miss/pattern/preview"},
		{"case-runs", "/defects/" + s.defect + "/case-runs", "/defects/id-sw-miss/case-runs"},
	} {
		method, body := http.MethodPost, `{"message":"sw"}` // GET ignores bodies; the POST preview carries one
		if probe.name == "case-runs" {
			method, body = http.MethodGet, ""
		}
		fSt, fRaw := e.raw(method, "/api/v1/projects/"+orgBProj+probe.suffix, b.bSess, body, nil)
		mSt, mRaw := e.raw(method, "/api/v1/projects/"+orgBProj+probe.missSuffix, b.bSess, body, nil)
		fRaw = strings.ReplaceAll(fRaw, s.defect, "id-sw-miss")
		if fSt != mSt || fRaw != mRaw {
			t.Errorf("ORG-1 %s: org-A ids = (%d, %s) but miss twin = (%d, %s) — foreign and missing must be byte-identical",
				probe.name, fSt, truncateForSweep(fRaw, 160), mSt, truncateForSweep(mRaw, 160))
		}
		if strings.Contains(fRaw, tenaMarkerA) {
			t.Errorf("ORG-1 %s leaked org-A markers: %s", probe.name, truncateForSweep(fRaw, 160))
		}
		// The foreign-ORG project URL is the byte-exact no-leak 404.
		pSt, pRaw := e.raw(method, "/api/v1/projects/"+orgAProj+probe.suffix, b.bSess, body, nil)
		if pSt != 404 || !strings.Contains(pRaw, `"project-not-found"`) {
			t.Errorf("ORG-2 %s: foreign-org project = (%d, %s)", probe.name, pSt, truncateForSweep(pRaw, 160))
		}
	}
}
