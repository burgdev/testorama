// The orgs-slice-2 law pointed at the S0 defect-view surfaces: lives in
// the internal test package beside bootBattEnv and the sweep helpers it
// borrows (add-defect-view-refactoring S0, orgs slice 2). The D0
// surfaces' pointed pins (pattern preview + case-runs, formerly the
// deleted TestDefectD0CrossOrgNoLeak in it_defectview_d0_orgs_test.go)
// are folded into the same boot — identical invariant, one env.
package server

import (
	"net/http"
	"strings"
	"testing"
)

// --- the orgs-slice-2 law, pointed at the S0 surfaces -----------------------------
//
// The route sweep (TestOrgsCrossOrgRouteSweep) walks every new pattern
// generically; this pointed probe pins the three S0 shapes the refactored
// defect view leans on hardest: a foreign-ORG project URL is
// byte-indistinguishable from a ghost project (the wildcard PAT never
// learns the routes' data exists), and org-A ids under the caller's own
// org-B project are byte-identical to miss twins.
func TestDefectS0CrossOrgNoLeak(t *testing.T) {
	t.Parallel()
	b := bootBattEnv(t)
	e := b.sweepEnv
	s := b.victimA

	// CLASS ORG-2: the foreign-ORG project law's core — every S0/D0
	// surface answers the byte-exact no-leak project 404 for org A's project
	// and never org-A data. (The ghost twin's byte-identity is only stable
	// for org-bound non-wildcard principals; this env's cast is owner +
	// wildcard PAT, for which a ghost project legitimately reaches
	// handlers — the pre-existing AllProjects nuance, not this change's
	// law. The dead ORG-2 legs of the orgs sweep — double-prefixed paths
	// since it landed — are reported to the orgs owner.)
	for _, probe := range []struct{ name, suffix string }{
		{"occurrences", "/defects/" + s.defect + "/occurrences"},
		{"timeline", "/defects/" + s.defect + "/timeline"},
		{"activity", "/defects/" + s.defect + "/activity"},
		{"compare", "/defects/" + s.defect + "/compare"},
		{"merge", "/defects/" + s.defect + "/merge"},
		{"patch", "/defects/" + s.defect},
		{"batch timeline", "/defects/timeline?ids=" + s.defect},
		// The D0 pair (folded): the refactored view's two read surfaces.
		{"pattern preview", "/defects/" + s.defect + "/pattern/preview"},
		{"case-runs", "/defects/" + s.defect + "/case-runs"},
	} {
		method := http.MethodGet
		body := ""
		if probe.name == "merge" {
			method, body = http.MethodPost, `{"into":"`+s.defect+`"}`
		}
		if probe.name == "patch" {
			method, body = http.MethodPatch, `{"title":"x"}`
		}
		if probe.name == "pattern preview" {
			// The D0 preview is the POST shape (the folded probe's body).
			method, body = http.MethodPost, `{"message":"sw"}`
		}
		fSt, fRaw := e.raw(method, "/api/v1/projects/"+orgAProj+probe.suffix, b.bSess, body, nil)
		if fSt != 404 || !strings.Contains(fRaw, `"project-not-found"`) {
			t.Errorf("ORG-2 %s: foreign-org project = (%d, %s) — want the byte-exact no-leak project 404",
				probe.name, fSt, truncateForSweep(fRaw, 160))
		}
		if strings.Contains(fRaw, tenaMarkerA) || strings.Contains(fRaw, s.defect) {
			t.Errorf("ORG-2 %s leaked org-A markers: %s", probe.name, truncateForSweep(fRaw, 160))
		}
		// The ghost leg never surfaces org-A data whatever it answers.
		_, gRaw := e.raw(method, "/api/v1/projects/"+orgBGhost+probe.suffix, b.bSess, body, nil)
		if strings.Contains(gRaw, tenaMarkerA) {
			t.Errorf("ORG-2 %s ghost leg leaked org-A markers: %s", probe.name, truncateForSweep(gRaw, 160))
		}
	}

	// CLASS ORG-1: org-A defect ids under the caller's OWN org-B project
	// are byte-identical to miss twins (modulo echoed ids) — the S0
	// surfaces plus the folded D0 pair.
	for _, probe := range []struct{ name, suffix, missSuffix string }{
		{"occurrences", "/defects/" + s.defect + "/occurrences", "/defects/id-sw-miss/occurrences"},
		{"compare", "/defects/" + s.defect + "/compare", "/defects/id-sw-miss/compare"},
		{"merge", "/defects/" + s.defect + "/merge", "/defects/id-sw-miss/merge"},
		{"pattern preview", "/defects/" + s.defect + "/pattern/preview", "/defects/id-sw-miss/pattern/preview"},
		{"case-runs", "/defects/" + s.defect + "/case-runs", "/defects/id-sw-miss/case-runs"},
	} {
		method, body := http.MethodGet, ""
		if probe.name == "merge" {
			// into != the path id (the self-merge guard must not fire
			// before the ownership 404 does — the sweep's body shape).
			method, body = http.MethodPost, `{"into":"org1-other-target"}`
		}
		if probe.name == "pattern preview" {
			method, body = http.MethodPost, `{"message":"sw"}`
		}
		fSt, fRaw := e.raw(method, "/api/v1/projects/"+orgBProj+probe.suffix, b.bSess, body, nil)
		mSt, mRaw := e.raw(method, "/api/v1/projects/"+orgBProj+probe.missSuffix, b.bSess, body, nil)
		fRaw = strings.ReplaceAll(fRaw, s.defect, "id-sw-miss")
		if fSt != mSt || fRaw != mRaw {
			t.Errorf("ORG-1 %s: org-A ids = (%d, %s) but miss twin = (%d, %s) — foreign and missing must be byte-identical",
				probe.name, fSt, truncateForSweep(fRaw, 160), mSt, truncateForSweep(mRaw, 160))
		}
	}
}
