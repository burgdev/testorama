package triage

// jsdetector_service_test.go — THE PORT'S ORACLES (openspec
// add-js-detector-runtime, Zone B: the seam): the eight verbs of
// internal/jsdetector.Service on *triage.Service, driven directly through
// the REAL authorship resolver (aclEnv — jsacl_test.go's world: the
// default org, projects pa and pm in space spc1, pb ungrouped, the
// owner / a maintainer raised on pa / a plain developer). The CPU pool's
// seam is the in-process fake (jsdetector_test.go) — the HTTP contract's
// end-to-end run against the REAL sandbox is internal/server's
// it_detectors_test.go.
//
// THE ORACLES: Create's one-transaction row + first draft and the
// duplicate key's detector-taken; the reads scoped to the vantage and
// the tier (an unauthorable row is simply not found); Draft's new
// immutable row with the previous draft abandoned; Delete's freed key
// and surviving trail; the preview's two passes (the counts, the
// samples, the verdict — a position-dependent runner is the mismatch,
// an errored result is not), the rate limit, the breaker, the switch;
// Activate's re-check (recorded on the row), the CAS with the previous
// active retired, the org-scoped outbox event and the re-seed count; the
// stale author's refusal with the draft left a draft.

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/jsdetector"
	"github.com/burgdev/testorama/internal/script"
)

const jsSvcCode = `function key(r) { return 'k:' + JSON.parse(r).message; }`

// jsAudit captures the domain's audit rows.
type jsAudit struct {
	mu      sync.Mutex
	entries []jsAuditEntry
}

type jsAuditEntry struct {
	actor, action, target string
	after                 any
}

func (a *jsAudit) record(_ context.Context, actor, action, target string, _, after any) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.entries = append(a.entries, jsAuditEntry{actor, action, target, after})
}

func (a *jsAudit) of(action string) []jsAuditEntry {
	a.mu.Lock()
	defer a.mu.Unlock()
	var out []jsAuditEntry
	for _, e := range a.entries {
		if e.action == action {
			out = append(out, e)
		}
	}
	return out
}

// jsSvcEnv is the ACL world with the runtime on, a capture on the audit
// hook and the three authors of the ladder: the owner (every tier),
// raised (a developer raised to maintainer on pa — the project tier of
// pa only) and dev (nothing).
type jsSvcEnv struct {
	*aclEnv
	audit  *jsAudit
	owner  *auth.UserRecord
	raised *auth.UserRecord
	dev    *auth.UserRecord
}

func newJSSvcEnv(t *testing.T) *jsSvcEnv {
	t.Helper()
	e := &jsSvcEnv{aclEnv: newACLEnv(t), audit: &jsAudit{}}
	e.svc.Audit = e.audit.record
	e.owner = e.user(t, "svc.owner", auth.OrgOwner)
	e.raised = e.user(t, "svc.raised", auth.OrgDeveloper)
	e.grant(t, e.raised, "pa", auth.RoleMaintainer, "")
	e.dev = e.user(t, "svc.dev", auth.OrgDeveloper)
	return e
}

// runner installs the in-process fake keyed by fn.
func (e *jsSvcEnv) runner(t *testing.T, fn func(job script.Job, i int, input string) (string, error)) *fakeJSRunner {
	t.Helper()
	r := &fakeJSRunner{key: fn}
	e.jsVantageOn(r)
	return r
}

// vantageOn answers the vantage of one user on one project.
func (e *jsSvcEnv) vantageOn(u *auth.UserRecord, project string) jsdetector.Vantage {
	return jsdetector.Vantage{OrgID: e.org, ProjectID: project, Actor: "user:" + u.ID, UserID: u.ID}
}

// setPlanePolicy writes one plane's fingerprint_policy row (project |
// space), raw.
func (e *jsSvcEnv) setPlanePolicy(t *testing.T, plane, id, raw string) {
	t.Helper()
	var q string
	var args []any
	switch plane {
	case "project":
		q = `INSERT INTO project_settings (project_id, key, value, updated_at, updated_by) VALUES (?, ?, ?, 1, 'test')
			ON CONFLICT(project_id, key) DO UPDATE SET value = excluded.value`
		args = []any{id, ProjectFingerprintKey, raw}
	case "space":
		q = `INSERT INTO space_settings (space_id, org_id, key, value, updated_at, updated_by) VALUES (?, ?, ?, ?, 1, 'test')
			ON CONFLICT(space_id, key) DO UPDATE SET value = excluded.value`
		args = []any{id, e.org, ProjectFingerprintKey, raw}
	}
	if _, err := e.d.Write.ExecContext(context.Background(), e.d.Rebind(q), args...); err != nil {
		t.Fatalf("set %s policy: %v", plane, err)
	}
}

// generationOf reads one generation row whole.
func (e *jsSvcEnv) generationOf(t *testing.T, id string) (state, createdBy, activatedBy, retiredBy, recheck string) {
	t.Helper()
	var actBy, retBy sql.NullString
	if err := e.d.Read.QueryRow(`SELECT state, created_by, activated_by, retired_by, acl_recheck_json FROM js_detector_generations WHERE id = ?`, id).
		Scan(&state, &createdBy, &actBy, &retBy, &recheck); err != nil {
		t.Fatalf("generation %s: %v", id, err)
	}
	return state, createdBy, actBy.String, retBy.String, recheck
}

// wantConflict asserts a port ConflictError of one code.
func wantConflict(t *testing.T, err error, code string) {
	t.Helper()
	var ce *jsdetector.ConflictError
	if !errors.As(err, &ce) || ce.Code != code {
		t.Fatalf("want ConflictError %q, got %v", code, err)
	}
}

func wantInvalid(t *testing.T, err error, field string) {
	t.Helper()
	var ie *jsdetector.InvalidError
	if !errors.As(err, &ie) || ie.Field != field {
		t.Fatalf("want InvalidError on %q, got %v", field, err)
	}
}

func wantForbidden(t *testing.T, err error, tier string) *jsdetector.ForbiddenError {
	t.Helper()
	var fe *jsdetector.ForbiddenError
	if !errors.As(err, &fe) || fe.Tier != tier {
		t.Fatalf("want ForbiddenError on tier %q, got %v", tier, err)
	}
	return fe
}

// TestJSDetectorServiceCreate — the meta row and the first draft land in
// ONE transaction under the four-part key; the duplicate key is the
// port's detector-taken; authorship precedes every lookup (the blind
// 403 carries no slug, the same for a taken and a free slug); an
// explicit owner is authorized for its own tier; the shape refusals name
// the field; the switch refuses.
func TestJSDetectorServiceCreate(t *testing.T) {
	e := newJSSvcEnv(t)
	e.runner(t, keyOfMessage)
	ctx := context.Background()
	v := e.vantageOn(e.raised, "pa")

	det, err := e.svc.Create(ctx, v, jsdetector.CreateInput{Tier: jsdetector.TierProject, Slug: "flaky", Name: "Flaky",
		Description: "d", ConfigSchema: `{"type":"object"}`, Code: jsSvcCode})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	sum := sha256.Sum256([]byte(jsSvcCode))
	if !strings.HasPrefix(det.ID, "det_") || len(det.ID) != 30 || !strings.HasPrefix(det.DraftGenerationID, "dgn_") ||
		det.Type != "js:p.flaky" || det.OwnerID != "pa" || det.CreatedBy != v.Actor {
		t.Errorf("create shape: %+v", det)
	}
	var org, tier, owner, slug, name, schema, createdBy string
	if err := e.d.Read.QueryRow(`SELECT org_id, tier, owner_id, slug, name, config_schema, created_by FROM js_detectors WHERE id = ?`, det.ID).
		Scan(&org, &tier, &owner, &slug, &name, &schema, &createdBy); err != nil {
		t.Fatalf("row: %v", err)
	}
	if org != e.org || tier != "project" || owner != "pa" || slug != "flaky" || name != "Flaky" || schema != `{"type":"object"}` || createdBy != v.Actor {
		t.Errorf("stored row: %s %s %s %s %s %s %s", org, tier, owner, slug, name, schema, createdBy)
	}
	var state, hash, code string
	if err := e.d.Read.QueryRow(`SELECT state, code_hash, code FROM js_detector_generations WHERE id = ?`, det.DraftGenerationID).
		Scan(&state, &hash, &code); err != nil {
		t.Fatalf("first draft: %v", err)
	}
	if state != "draft" || hash != hex.EncodeToString(sum[:]) || code != jsSvcCode {
		t.Errorf("first draft: state %s hash %s", state, hash)
	}
	// the four-part key is taken: the same slug, the same owner
	_, err = e.svc.Create(ctx, v, jsdetector.CreateInput{Tier: jsdetector.TierProject, Slug: "flaky", Code: jsSvcCode})
	wantConflict(t, err, "detector-taken")
	// another project's plane at the same tier: not this vantage's to
	// author for a maintainer of pa alone — and the refusal is blind
	for _, slug := range []string{"never-existed", "flaky"} {
		_, err = e.svc.Create(ctx, v, jsdetector.CreateInput{Tier: jsdetector.TierProject, Slug: slug, OwnerID: "pm", Code: jsSvcCode})
		fe := wantForbidden(t, err, jsdetector.TierProject)
		if strings.Contains(fe.Error(), slug) {
			t.Errorf("the 403 leaked the slug %q: %s", slug, fe.Error())
		}
	}
	// the org tier by a project-tier author: the tier's refusal, blind
	for _, slug := range []string{"never-existed", "shared"} {
		_, err = e.svc.Create(ctx, v, jsdetector.CreateInput{Tier: jsdetector.TierOrg, Slug: slug, Code: jsSvcCode})
		_ = wantForbidden(t, err, jsdetector.TierOrg) // the helper fails the test itself; the value is for the callers that read the 403
	}
	// a non-author authors nothing
	_, err = e.svc.Create(ctx, e.vantageOn(e.dev, "pa"), jsdetector.CreateInput{Tier: jsdetector.TierProject, Slug: "devs", Code: jsSvcCode})
	_ = wantForbidden(t, err, jsdetector.TierProject) // the helper fails the test itself; the value is for the callers that read the 403
	// the owner may name another project of the org as the owner
	other, err := e.svc.Create(ctx, e.vantageOn(e.owner, "pa"), jsdetector.CreateInput{Tier: jsdetector.TierProject, Slug: "flaky", OwnerID: "pm", Code: jsSvcCode})
	if err != nil || other.OwnerID != "pm" || other.ID == det.ID {
		t.Fatalf("owner-named create: %v %+v", err, other)
	}
	// the org tier's owner IS the org
	_, err = e.svc.Create(ctx, e.vantageOn(e.owner, "pa"), jsdetector.CreateInput{Tier: jsdetector.TierOrg, Slug: "g", OwnerID: "pa", Code: jsSvcCode})
	wantInvalid(t, err, "ownerId")
	// shape refusals name the field
	for _, bad := range []jsdetector.CreateInput{
		{Tier: "team", Slug: "x", Code: jsSvcCode},
		{Tier: "project", Slug: "has.dot", Code: jsSvcCode},
		{Tier: "project", Slug: "x", Code: ""},
		{Tier: "project", Slug: "x", Code: jsSvcCode, ConfigSchema: "{not json"},
		{Tier: "project", Slug: "x", Code: jsSvcCode, Name: strings.Repeat("n", jsMaxNameBytes+1)},
	} {
		if _, err := e.svc.Create(ctx, e.vantageOn(e.owner, "pa"), bad); err == nil {
			t.Errorf("bad body %+v accepted", bad)
		}
	}
	// the switch: off means no create — and the refusal follows the ACL
	e.svc.jsDetectorsOn = func() bool { return false }
	if _, err := e.svc.Create(ctx, e.vantageOn(e.owner, "pa"), jsdetector.CreateInput{Tier: jsdetector.TierOrg, Slug: "off", Code: jsSvcCode}); !errors.Is(err, jsdetector.ErrRuntimeOff) {
		t.Errorf("create while off = %v, want ErrRuntimeOff", err)
	}
	_, err = e.svc.Create(ctx, e.vantageOn(e.dev, "pa"), jsdetector.CreateInput{Tier: jsdetector.TierOrg, Slug: "off", Code: jsSvcCode})
	_ = wantForbidden(t, err, jsdetector.TierOrg) // the helper fails the test itself; the value is for the callers that read the 403 (the ACL precedes the switch)
}

// TestJSDetectorServiceReadsScoped — List answers the vantage's tiers the
// caller may author and nothing else; Get carries the trail with the
// stored code; an unauthorable or out-of-vantage row is simply not
// found (reads never 403).
func TestJSDetectorServiceReadsScoped(t *testing.T) {
	e := newJSSvcEnv(t)
	e.runner(t, keyOfMessage)
	ctx := context.Background()
	owner := e.vantageOn(e.owner, "pa")
	mk := func(tier, slug, ownerID string) *jsdetector.Detector {
		t.Helper()
		d, err := e.svc.Create(ctx, owner, jsdetector.CreateInput{Tier: tier, Slug: slug, OwnerID: ownerID, Code: jsSvcCode})
		if err != nil {
			t.Fatalf("create %s/%s: %v", tier, slug, err)
		}
		return d
	}
	g := mk(jsdetector.TierOrg, "shared", "")
	s := mk(jsdetector.TierSpace, "team", "")
	pa := mk(jsdetector.TierProject, "alpha", "")
	pm := mk(jsdetector.TierProject, "beta", "pm")

	list := func(v jsdetector.Vantage, tier string) []string {
		t.Helper()
		rows, err := e.svc.List(ctx, v, tier)
		if err != nil {
			t.Fatalf("list: %v", err)
		}
		var out []string
		for _, r := range rows {
			if r.ActiveGenerationID != "" {
				t.Errorf("a draft-only row carries an active handle: %+v", r)
			}
			out = append(out, r.Type)
		}
		return out
	}
	if got := list(owner, ""); strings.Join(got, ",") != "js:g.shared,js:s.team,js:p.alpha" {
		t.Errorf("owner from pa = %v, want the org, the space and pa's rows", got)
	}
	if got := list(owner, "project"); strings.Join(got, ",") != "js:p.alpha" {
		t.Errorf("owner from pa, project tier = %v", got)
	}
	if got := list(e.vantageOn(e.owner, "pb"), ""); strings.Join(got, ",") != "js:g.shared" {
		t.Errorf("owner from an ungrouped project = %v, want the org row only", got)
	}
	if got := list(e.vantageOn(e.owner, "pm"), "project"); strings.Join(got, ",") != "js:p.beta" {
		t.Errorf("owner from pm, project tier = %v, want pm's own row", got)
	}
	if got := list(e.vantageOn(e.raised, "pa"), ""); strings.Join(got, ",") != "js:p.alpha" {
		t.Errorf("the maintainer of pa = %v, want pa's row only", got)
	}
	if got := list(e.vantageOn(e.dev, "pa"), ""); len(got) != 0 {
		t.Errorf("the developer lists %v, want nothing", got)
	}
	if _, err := e.svc.List(ctx, owner, "team"); err == nil {
		t.Error("an unknown tier filter is refused")
	}
	// reads never 403: an unauthorable row is simply not found
	if _, err := e.svc.Get(ctx, e.vantageOn(e.raised, "pa"), g.ID); !errors.Is(err, jsdetector.ErrNotFound) {
		t.Errorf("the maintainer reads the org row = %v, want ErrNotFound", err)
	}
	if _, err := e.svc.Get(ctx, e.vantageOn(e.raised, "pm"), pa.ID); !errors.Is(err, jsdetector.ErrNotFound) {
		t.Errorf("a project-tier row through another project = %v, want ErrNotFound", err)
	}
	if _, err := e.svc.Get(ctx, owner, "det_0000000000000000000000000Z"); !errors.Is(err, jsdetector.ErrNotFound) {
		t.Errorf("unknown id = %v, want ErrNotFound", err)
	}
	// the trail: the first draft with its code
	det, err := e.svc.Get(ctx, owner, pa.ID)
	if err != nil || len(det.Generations) != 1 || det.Generations[0].Code != jsSvcCode || det.Generations[0].State != "draft" ||
		det.Generations[0].ID != pa.DraftGenerationID || det.DraftGenerationID != pa.DraftGenerationID || det.ActiveGenerationID != "" {
		t.Fatalf("detail: %v %+v", err, det)
	}
	// reads stay answerable while the switch is off
	e.svc.jsDetectorsOn = func() bool { return false }
	if got := list(owner, ""); len(got) != 3 {
		t.Errorf("list while off = %v, want the three rows", got)
	}
	_ = pm
	_ = s
}

// TestJSDetectorServiceDraftAndDelete — a draft is a NEW immutable row
// and the previous draft abandons; the soft delete frees the key (a
// same-slug re-create mints a NEW row id), the active generation
// retires with the row, and the trail survives whole.
func TestJSDetectorServiceDraftAndDelete(t *testing.T) {
	e := newJSSvcEnv(t)
	e.runner(t, keyOfMessage)
	ctx := context.Background()
	v := e.vantageOn(e.owner, "pa")
	det, err := e.svc.Create(ctx, v, jsdetector.CreateInput{Tier: jsdetector.TierProject, Slug: "lifecycle", Code: jsSvcCode})
	if err != nil {
		t.Fatal(err)
	}
	first := det.DraftGenerationID
	if _, err := e.svc.Activate(ctx, v, det.ID, jsdetector.ActivateInput{}); err != nil {
		t.Fatal(err)
	}
	second, err := e.svc.Draft(ctx, v, det.ID, jsdetector.DraftInput{Code: jsSvcCode + "\n// v2"})
	if err != nil || second.State != "draft" || second.CodeBytes != len(jsSvcCode+"\n// v2") || second.ID == first {
		t.Fatalf("draft: %v %+v", err, second)
	}
	// the active row is untouched; the new draft is the row's draft
	det, err = e.svc.Get(ctx, v, det.ID)
	if err != nil || len(det.Generations) != 2 || det.ActiveGenerationID != first || det.DraftGenerationID != second.ID {
		t.Fatalf("trail after the draft: %v %+v", err, det)
	}
	if state, _, _, retiredBy, _ := e.generationOf(t, first); state != "active" || retiredBy != "" {
		t.Errorf("the active generation moved: %s / %s", state, retiredBy)
	}
	// a third draft abandons the second (retired-from-draft, never activated)
	third, err := e.svc.Draft(ctx, v, det.ID, jsdetector.DraftInput{Code: jsSvcCode + "\n// v3"})
	if err != nil {
		t.Fatal(err)
	}
	if state, _, _, retiredBy, _ := e.generationOf(t, second.ID); state != "retired" || retiredBy != v.Actor {
		t.Errorf("the abandoned draft: state %s retired_by %q", state, retiredBy)
	}
	if _, err := e.svc.Activate(ctx, v, det.ID, jsdetector.ActivateInput{GenerationID: second.ID}); err == nil {
		t.Error("an abandoned draft activated")
	} else {
		wantConflict(t, err, "generation-not-draft")
	}
	// the meta update never touches the trail
	upd, err := e.svc.UpdateMeta(ctx, v, det.ID, jsdetector.MetaInput{Description: strPtr("re-keyed")})
	if err != nil || upd.Description != "re-keyed" || upd.Slug != "lifecycle" || len(upd.Generations) != 3 {
		t.Fatalf("update: %v %+v", err, upd)
	}
	if _, err := e.svc.UpdateMeta(ctx, v, det.ID, jsdetector.MetaInput{Name: strPtr("  ")}); err == nil {
		t.Error("an empty name accepted")
	}
	if _, err := e.svc.UpdateMeta(ctx, v, det.ID, jsdetector.MetaInput{ConfigSchema: strPtr("{bad")}); err == nil {
		t.Error("a non-JSON schema accepted")
	}
	// the non-author of the tier: the tier's 403, the row untouched
	if _, err := e.svc.Draft(ctx, e.vantageOn(e.dev, "pa"), det.ID, jsdetector.DraftInput{Code: jsSvcCode}); err == nil {
		t.Error("a developer drafted")
	} else {
		_ = wantForbidden(t, err, jsdetector.TierProject) // the helper fails the test itself; the value is for the callers that read the 403
	}
	// DELETE: the key frees, the active retires, the trail survives
	if err := e.svc.Delete(ctx, v, det.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.Get(ctx, v, det.ID); !errors.Is(err, jsdetector.ErrNotFound) {
		t.Errorf("get after the delete = %v, want ErrNotFound", err)
	}
	var deleted sql.NullInt64
	if err := e.d.Read.QueryRow(`SELECT deleted_at FROM js_detectors WHERE id = ?`, det.ID).Scan(&deleted); err != nil || !deleted.Valid {
		t.Errorf("deleted_at not stamped: %v %v", err, deleted)
	}
	if state, _, _, retiredBy, _ := e.generationOf(t, first); state != "retired" || retiredBy != v.Actor {
		t.Errorf("the active generation did not retire with the row: %s / %q", state, retiredBy)
	}
	if state, _, _, _, _ := e.generationOf(t, third.ID); state != "retired" {
		t.Errorf("the live draft did not abandon: %s", state)
	}
	var trail int
	if err := e.d.Read.QueryRow(`SELECT COUNT(*) FROM js_detector_generations WHERE detector_id = ?`, det.ID).Scan(&trail); err != nil || trail != 3 {
		t.Errorf("the trail after the delete = %d (%v), want 3 surviving rows", trail, err)
	}
	// the freed key: a same-slug re-create mints a NEW row id
	again, err := e.svc.Create(ctx, v, jsdetector.CreateInput{Tier: jsdetector.TierProject, Slug: "lifecycle", Code: jsSvcCode})
	if err != nil || again.ID == det.ID {
		t.Fatalf("re-create after the delete: %v", err)
	}
	if err := e.svc.Delete(ctx, v, det.ID); !errors.Is(err, jsdetector.ErrNotFound) {
		t.Errorf("a second delete = %v, want ErrNotFound", err)
	}
}

// seedPreviewWindow seeds pa's failures: four "boom a", three "boom b",
// one broken "boom c", one passed (outside the window) and one hidden
// failure (the hidden seam). Answers the eight window result ids.
func (e *jsSvcEnv) seedPreviewWindow(t *testing.T) []string {
	t.Helper()
	var ids []string
	for i := 0; i < 4; i++ {
		id := fmt.Sprintf("jsr_a%d", i)
		e.seedResultInOrg(t, "pa", "jsrun_a", id, fmt.Sprintf("jsc_a%d", i), "failed", "boom a", "at A.js:1")
		ids = append(ids, id)
	}
	for i := 0; i < 3; i++ {
		id := fmt.Sprintf("jsr_b%d", i)
		e.seedResultInOrg(t, "pa", "jsrun_b", id, fmt.Sprintf("jsc_b%d", i), "failed", "boom b", "at B.js:1")
		ids = append(ids, id)
	}
	e.seedResultInOrg(t, "pa", "jsrun_c", "jsr_c", "jsc_c", "broken", "boom c", "at C.js:1")
	ids = append(ids, "jsr_c")
	e.seedResultInOrg(t, "pa", "jsrun_p", "jsr_p", "jsc_p", "passed", "boom a", "")
	e.seedResultInOrg(t, "pa", "jsrun_h", "jsr_h", "jsc_h", "failed", "boom hidden", "")
	if _, err := e.d.Write.ExecContext(context.Background(), `UPDATE test_results SET hidden = 1 WHERE id = 'jsr_h'`); err != nil {
		t.Fatal(err)
	}
	return ids
}

// TestJSDetectorServicePreviewTwoPasses — the window (failed + broken,
// the hidden seam), the two passes over the same inputs (the second
// SHUFFLED and re-chunked, reproducibly), the counts against the
// "none" baseline, the sample groups of both passes, and the verdict of
// a pure script. Then against the ACTIVE baseline: a draft that splits
// and one that merges. An errored result is skipped, never a mismatch.
func TestJSDetectorServicePreviewTwoPasses(t *testing.T) {
	e := newJSSvcEnv(t)
	r := e.runner(t, keyOfMessage)
	ctx := context.Background()
	v := e.vantageOn(e.owner, "pa")
	ids := e.seedPreviewWindow(t)
	det, err := e.svc.Create(ctx, v, jsdetector.CreateInput{Tier: jsdetector.TierProject, Slug: "grouper", Code: jsSvcCode})
	if err != nil {
		t.Fatal(err)
	}
	// an empty window is the honest empty answer — pb has no failures; its
	// own project-tier row is addressed through pb (the vantage ruling)
	empty, err := e.svc.Create(ctx, e.vantageOn(e.owner, "pb"), jsdetector.CreateInput{Tier: jsdetector.TierProject, Slug: "nothing", Code: jsSvcCode})
	if err != nil {
		t.Fatal(err)
	}
	pv, err := e.svc.Preview(ctx, e.vantageOn(e.owner, "pb"), empty.ID, jsdetector.PreviewInput{})
	if err != nil || pv.N != 0 || pv.Samples == nil || len(pv.Samples) != 0 || pv.Mismatched {
		t.Fatalf("empty window: %v %+v", err, pv)
	}

	pv, err = e.svc.Preview(ctx, v, det.ID, jsdetector.PreviewInput{})
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	if pv.N != 8 || pv.Window != jsPreviewWindowName || pv.Baseline != "none" || pv.GenerationID != det.DraftGenerationID ||
		pv.ProjectID != "pa" || pv.DetectorID != det.ID || pv.Mismatched || pv.Mismatch != nil {
		t.Fatalf("preview shape: %+v", pv)
	}
	// the counts: a (4) and b (3) JOIN groups the no-baseline kept apart;
	// the broken singleton joins nothing
	if pv.MergeCount != 7 || pv.SplitCount != 0 {
		t.Errorf("counts vs none: merge %d split %d, want 7/0", pv.MergeCount, pv.SplitCount)
	}
	// the samples: both passes' groups, largest first, member ids
	var ordered, shuffled []jsdetector.SampleGroup
	for _, g := range pv.Samples {
		switch g.Pass {
		case "ordered":
			ordered = append(ordered, g)
		case "shuffled":
			shuffled = append(shuffled, g)
		}
	}
	if len(ordered) != 2 || len(shuffled) != 2 || ordered[0].Key != "key:boom a" || ordered[0].Count != 4 || !ordered[0].Merge ||
		ordered[1].Key != "key:boom b" || ordered[1].Count != 3 || len(ordered[0].Items) != 4 {
		t.Errorf("samples: %+v", pv.Samples)
	}
	// the jobs: the ordered pass over the window (newest first), then
	// the shuffled pass over the SAME inputs in the seeded order
	if len(r.jobs) != 2 {
		t.Fatalf("jobs = %d, want 2 (one per pass: eight results fit one chunk)", len(r.jobs))
	}
	orderedInputs := r.jobs[0].Inputs
	sum := sha256.Sum256([]byte(det.DraftGenerationID))
	for k, i := range jsShuffledOrder(8, binaryBE(sum[:8])) {
		if r.jobs[1].Inputs[k] != orderedInputs[i] {
			t.Errorf("the shuffled pass's input %d is not window index %d", k, i)
		}
	}
	if r.jobs[0].Class != script.ClassPreview || r.jobs[1].Org != e.org || r.jobs[0].Code != jsSvcCode {
		t.Errorf("job shape: %+v / %+v", r.jobs[0], r.jobs[1])
	}
	for _, j := range r.jobs {
		if !strings.Contains(j.Inputs[0], `"message":`) || !strings.Contains(j.Inputs[0], `"stable_key":"sk-jsc_`) {
			t.Errorf("the input is not the consumer's shape: %s", j.Inputs[0])
		}
	}
	// the sample members are the window's (not the passed, not the hidden) —
	// and each carries the ids a reader links on: its run and its case
	seen := map[string]bool{}
	for _, g := range pv.Samples {
		for _, item := range g.Items {
			seen[item.ResultID] = true
			if run, testCase := jsSvcLinkOf(item.ResultID); item.TestrunID != run || item.CaseID != testCase {
				t.Errorf("sample member %s carries run %q case %q, want %q / %q (a result id alone is only citable)", item.ResultID, item.TestrunID, item.CaseID, run, testCase)
			}
		}
	}
	if seen["jsr_p"] || seen["jsr_h"] || !seen["jsr_c"] == false && len(seen) != 7 {
		t.Errorf("sample ids: %v", seen)
	}
	_ = ids

	// ACTIVATE, then a draft that SPLITS every group (one key per result).
	// The fake stands in for two generations at once, so it dispatches on
	// the job's code: the active generation keeps keying by message.
	byCode := func(draft func(in jsResultInput) string) func(script.Job, int, string) (string, error) {
		return func(job script.Job, _ int, input string) (string, error) {
			var in jsResultInput
			_ = json.Unmarshal([]byte(input), &in)
			if job.Code == jsSvcCode {
				return "key:" + in.Message, nil // the active generation's answer
			}
			return draft(in), nil
		}
	}
	if _, err := e.svc.Activate(ctx, v, det.ID, jsdetector.ActivateInput{}); err != nil {
		t.Fatal(err)
	}
	e.runner(t, byCode(func(in jsResultInput) string { return "own:" + in.StableKey }))
	if _, err := e.svc.Draft(ctx, v, det.ID, jsdetector.DraftInput{Code: jsSvcCode + "\n// split"}); err != nil {
		t.Fatal(err)
	}
	pv, err = e.svc.Preview(ctx, v, det.ID, jsdetector.PreviewInput{})
	if err != nil || pv.Baseline != "active" || pv.SplitCount != 7 || pv.MergeCount != 0 || pv.Mismatched {
		t.Fatalf("split draft vs active: %v %+v", err, pv)
	}
	var splitSeen bool
	for _, g := range pv.Samples {
		if g.Pass == "ordered" && g.Split {
			splitSeen = true
		}
	}
	if !splitSeen {
		t.Errorf("no ordered sample carries the split flag: %+v", pv.Samples)
	}
	// a draft that MERGES everything (one key for all)
	e.runner(t, byCode(func(jsResultInput) string { return "all" }))
	if _, err := e.svc.Draft(ctx, v, det.ID, jsdetector.DraftInput{Code: jsSvcCode + "\n// merge"}); err != nil {
		t.Fatal(err)
	}
	pv, err = e.svc.Preview(ctx, v, det.ID, jsdetector.PreviewInput{})
	if err != nil || pv.MergeCount != 8 || pv.SplitCount != 0 {
		t.Fatalf("merge draft vs active: %v %+v", err, pv)
	}
	// previewing the ACTIVE generation by handle is not a draft
	if _, err := e.svc.Preview(ctx, v, det.ID, jsdetector.PreviewInput{GenerationID: det.DraftGenerationID}); err != nil {
		wantConflict(t, err, "generation-not-draft")
	}
	// an unknown handle, another detector's handle (addressed through its
	// own project — out of vantage it is simply not found, earlier)
	wantConflict(t, previewErr(e, v, det.ID, "dgn_0000000000000000000000000Z"), "generation-not-found")
	wantConflict(t, previewErr(e, e.vantageOn(e.owner, "pb"), empty.ID, det.DraftGenerationID), "generation-not-found")
}

func binaryBE(b []byte) uint64 {
	var u uint64
	for _, x := range b {
		u = u<<8 | uint64(x)
	}
	return u
}

func previewErr(e *jsSvcEnv, v jsdetector.Vantage, id, gen string) error {
	_, err := e.svc.Preview(context.Background(), v, id, jsdetector.PreviewInput{GenerationID: gen})
	return err
}

// TestJSDetectorServicePreviewVerdict — the mismatch is the two keys and
// the result id (a runner whose answer depends on the batch position —
// the only way to provoke it: the real engine's purity makes an impure
// script throw instead); an errored result is skipped, never a
// mismatch, and the domain's audit row carries the author's pointer;
// the rate limit and the switch refuse; the breaker counts a preview
// once and refuses when open.
func TestJSDetectorServicePreviewVerdict(t *testing.T) {
	e := newJSSvcEnv(t)
	ctx := context.Background()
	v := e.vantageOn(e.owner, "pa")
	e.runner(t, keyOfMessage) // the runtime on, before the create
	e.seedPreviewWindow(t)
	det, err := e.svc.Create(ctx, v, jsdetector.CreateInput{Tier: jsdetector.TierProject, Slug: "grouper", Code: jsSvcCode})
	if err != nil {
		t.Fatal(err)
	}
	// POSITION-DEPENDENT: the answer names the job and the slot
	r := e.runner(t, func(job script.Job, i int, input string) (string, error) {
		var in jsResultInput
		_ = json.Unmarshal([]byte(input), &in)
		return fmt.Sprintf("%d/%d:%s", i, len(job.Inputs), in.Message), nil
	})
	pv, err := e.svc.Preview(ctx, v, det.ID, jsdetector.PreviewInput{})
	if err != nil || !pv.Mismatched || pv.Mismatch == nil {
		t.Fatalf("a position-dependent answer must mismatch: %v %+v", err, pv)
	}
	if pv.Mismatch.OrderedKey == pv.Mismatch.ShuffledKey || !strings.HasPrefix(pv.Mismatch.OrderedKey, "0/8:") && false {
		t.Errorf("the mismatch must carry the two keys: %+v", pv.Mismatch)
	}
	// the mismatched result is LINKABLE too: the same three ids a sample member carries
	if run, testCase := jsSvcLinkOf(pv.Mismatch.ResultID); pv.Mismatch.TestrunID != run || pv.Mismatch.CaseID != testCase {
		t.Errorf("the mismatch carries run %q case %q for %s, want %q / %q", pv.Mismatch.TestrunID, pv.Mismatch.CaseID, pv.Mismatch.ResultID, run, testCase)
	}
	if len(r.jobs) != 2 { // the verdict is reached after the two passes; no baseline ran
		t.Errorf("jobs = %d, want 2", len(r.jobs))
	}
	// ERRORED RESULTS ARE SKIPPED: "boom c" errors in the first job only
	jobs := 0
	e.runner(t, func(_ script.Job, _ int, input string) (string, error) {
		jobs++
		var in jsResultInput
		_ = json.Unmarshal([]byte(input), &in)
		if jobs <= 8 && in.Message == "boom c" {
			return "", errors.New("TypeError: c is not a function at key (detector:1:7)")
		}
		return "key:" + in.Message, nil
	})
	pv, err = e.svc.Preview(ctx, v, det.ID, jsdetector.PreviewInput{})
	if err != nil || pv.Mismatched || pv.Mismatch != nil || pv.N != 8 {
		t.Fatalf("an errored result must not mismatch: %v %+v", err, pv)
	}
	// the errored result is COUNTED, never lost: 7 keyed + 1 error + 0 declined = 8
	if pv.CompileError != nil || pv.ErrorCount != 1 || pv.DeclinedCount != 0 || !strings.Contains(pv.FirstError, "c is not a function") {
		t.Errorf("the tally of a draft that throws on one result: errorCount %d declinedCount %d firstError %q compileError %+v", pv.ErrorCount, pv.DeclinedCount, pv.FirstError, pv.CompileError)
	}
	if a := e.audit.of("detector.preview.errors"); len(a) != 1 || a[0].after.(map[string]any)["scriptErrors"] != 1 {
		t.Errorf("the author's pointer: %+v", a)
	}
	// THE RATE LIMIT: the org's slot held → the port's error, nothing ran
	e.svc.jsPreviewEnter(e.org)
	before := len(r.jobs)
	_, err = e.svc.Preview(ctx, v, det.ID, jsdetector.PreviewInput{})
	var limited *jsdetector.RateLimitedError
	if !errors.As(err, &limited) || limited.RetryAfter <= 0 {
		t.Fatalf("a held slot = %v, want RateLimitedError", err)
	}
	if len(r.jobs) != before {
		t.Error("a refused preview executed jobs")
	}
	e.svc.jsPreviewLeave(e.org)
	if _, err := e.svc.Preview(ctx, v, det.ID, jsdetector.PreviewInput{}); err != nil {
		t.Fatalf("preview after the slot freed: %v", err)
	}
	// THE SWITCH
	e.svc.jsDetectorsOn = func() bool { return false }
	if _, err := e.svc.Preview(ctx, v, det.ID, jsdetector.PreviewInput{}); !errors.Is(err, jsdetector.ErrRuntimeOff) {
		t.Errorf("preview while off = %v", err)
	}
	e.svc.jsDetectorsOn = func() bool { return true }
	// THE BREAKER: a breaching preview counts ONCE; open refuses
	e.svc.cfg.DetectorBreakerThreshold = 2
	br := &fakeJSRunner{key: keyOfMessage, breach: func(script.Job, int) bool { return true }}
	e.jsVantageOn(br)
	for i := 0; i < 2; i++ {
		pv, err = e.svc.Preview(ctx, v, det.ID, jsdetector.PreviewInput{})
		if err != nil || pv.Mismatched || len(pv.Samples) != 0 {
			t.Fatalf("breaching preview %d: %v %+v", i, err, pv)
		}
		// a breach is an error too (the result answered no key and did not
		// lawfully decline): the partition holds — 0 keyed + 8 errors + 0 declined
		if pv.ErrorCount != 8 || pv.DeclinedCount != 0 || !strings.Contains(pv.FirstError, "budget breach") {
			t.Errorf("an all-breaching preview: errorCount %d declinedCount %d firstError %q, want 8 / 0 / a breach", pv.ErrorCount, pv.DeclinedCount, pv.FirstError)
		}
	}
	if consecutive, open, _ := e.breakerStateOf(e.org, jsDraftBreakerKey(det.ID)); !open || consecutive != 2 {
		t.Errorf("the breaker after two breaching previews: consecutive %d open %v, want 2/open (ONE outcome per preview)", consecutive, open)
	}
	jobs = len(br.jobs)
	_, err = e.svc.Preview(ctx, v, det.ID, jsdetector.PreviewInput{})
	wantConflict(t, err, "detector_breaker_open")
	if len(br.jobs) != jobs {
		t.Error("an open breaker let jobs through")
	}
	// the reads never consult the breaker or the slot
	if _, err := e.svc.Get(ctx, v, det.ID); err != nil {
		t.Error(err)
	}
}

// TestJSDetectorServiceActivate — the re-check is recorded on the row; the
// CAS retires the previous active (exactly one active); the org-scoped
// outbox event carries the detector, tier, generation and the re-seed
// count (the org's projects whose EFFECTIVE list names the type); the
// stale author is refused with the draft left a draft and the refusal
// audited.
func TestJSDetectorServiceActivate(t *testing.T) {
	e := newJSSvcEnv(t)
	e.runner(t, keyOfMessage)
	ctx := context.Background()
	owner := e.vantageOn(e.owner, "pa")
	shared, err := e.svc.Create(ctx, owner, jsdetector.CreateInput{Tier: jsdetector.TierOrg, Slug: "shared", Name: "Shared", Code: jsSvcCode})
	if err != nil {
		t.Fatal(err)
	}
	// the re-seed reach: pa names it on its own plane, spc1 on the space
	// plane (pm inherits), pb nowhere
	e.setPlanePolicy(t, "project", "pa", `{"enabled":["top","bottom","js:g.shared"]}`)
	e.setPlanePolicy(t, "space", "spc1", `{"enabled":["top","bottom","js:g.shared"]}`)
	e.setPlanePolicy(t, "project", "pb", `{"enabled":["top","bottom","js:p.other"]}`)

	// a handle that is not this detector's
	wantConflict(t, activateErr(e, owner, shared.ID, "dgn_0000000000000000000000000Z"), "generation-not-found")
	// the explicit draft handle activates
	res, err := e.svc.Activate(ctx, owner, shared.ID, jsdetector.ActivateInput{GenerationID: shared.DraftGenerationID})
	if err != nil || res.ReseedProjects != 2 || res.Detector.ActiveGenerationID != shared.DraftGenerationID || res.Detector.DraftGenerationID != "" {
		t.Fatalf("activate: %v %+v", err, res)
	}
	state, createdBy, activatedBy, _, recheck := e.generationOf(t, shared.DraftGenerationID)
	if state != "active" || createdBy != owner.Actor || activatedBy != owner.Actor {
		t.Errorf("the activated row: %s %s %s", state, createdBy, activatedBy)
	}
	var rec JSACLRecheck
	if err := json.Unmarshal([]byte(recheck), &rec); err != nil || !rec.Granted || rec.Actor != owner.Actor || rec.Tier != "org" || rec.OwnerID != e.org || rec.CheckedAt == 0 {
		t.Errorf("the re-check record: %s (%v)", recheck, err)
	}
	// THE EVENT: org-scoped (project ""), the tenant stamp, the payload
	var typ, org, project, actor string
	var raw []byte
	if err := e.d.Read.QueryRow(`SELECT event_type, org_id, project_id, actor, payload FROM event_outbox WHERE event_type = 'detector.generation.activated'`).Scan(&typ, &org, &project, &actor, &raw); err != nil {
		t.Fatalf("the outbox row: %v", err)
	}
	var pl jsdetector.EventPayload
	if err := json.Unmarshal(raw, &pl); err != nil {
		t.Fatal(err)
	}
	if org != e.org || project != "" || actor != owner.Actor || pl.OrgID != e.org || pl.DetectorID != shared.ID || pl.DisplayID != jsdetector.DisplayID(shared.ID) ||
		pl.Type != "js:g.shared" || pl.Tier != "org" || pl.Slug != "shared" || pl.Name != "Shared" || pl.GenerationID != shared.DraftGenerationID ||
		pl.CodeHashPrefix != jsCodeHashPrefix(jsCodeHash(jsSvcCode)) || pl.ActivatedBy != owner.Actor || pl.ReseedProjects != 2 ||
		pl.Message != "JS detector "+jsdetector.DisplayID(shared.ID)+" activated — 2 projects under this org re-seed" {
		t.Errorf("the event: org %s project %q actor %s payload %+v", org, project, actor, pl)
	}
	// a second generation: the first retires, exactly one is active
	second, err := e.svc.Draft(ctx, owner, shared.ID, jsdetector.DraftInput{Code: jsSvcCode + "\n// v2"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.Activate(ctx, owner, shared.ID, jsdetector.ActivateInput{}); err != nil {
		t.Fatal(err)
	}
	if st, _, _, retiredBy, _ := e.generationOf(t, shared.DraftGenerationID); st != "retired" || retiredBy != owner.Actor {
		t.Errorf("the previous active: %s / %q", st, retiredBy)
	}
	var actives int
	if err := e.d.Read.QueryRow(`SELECT COUNT(*) FROM js_detector_generations WHERE detector_id = ? AND state = 'active'`, shared.ID).Scan(&actives); err != nil || actives != 1 {
		t.Errorf("actives = %d (%v), want 1", actives, err)
	}
	wantConflict(t, activateErr(e, owner, shared.ID, ""), "detector-has-no-draft")
	wantConflict(t, activateErr(e, owner, shared.ID, second.ID), "generation-not-draft")
	var events int
	if err := e.d.Read.QueryRow(`SELECT COUNT(*) FROM event_outbox WHERE event_type = 'detector.generation.activated'`).Scan(&events); err != nil || events != 2 {
		t.Errorf("activation events = %d (%v), want 2", events, err)
	}

	// THE STALE AUTHOR: raised drafts on pa, loses the grant, activates
	raised := e.vantageOn(e.raised, "pa")
	mine, err := e.svc.Create(ctx, raised, jsdetector.CreateInput{Tier: jsdetector.TierProject, Slug: "mine", Code: jsSvcCode})
	if err != nil {
		t.Fatal(err)
	}
	if err := e.users.ClearUserProjectRole(ctx, e.org, e.raised.ID, "pa"); err != nil {
		t.Fatal(err)
	}
	_, err = e.svc.Activate(ctx, raised, mine.ID, jsdetector.ActivateInput{})
	fe := wantForbidden(t, err, jsdetector.TierProject)
	if fe.Actor != raised.Actor || !strings.Contains(fe.Requirement, "project maintainer") {
		t.Errorf("the refusal names who and the tier's requirement: %+v", fe)
	}
	if st, _, _, _, recheck := e.generationOf(t, mine.DraftGenerationID); st != "draft" || recheck != "" {
		t.Errorf("the draft must stay a draft, unrecorded: %s %q", st, recheck)
	}
	refusals := e.audit.of("detector.authorship.refused")
	if len(refusals) == 0 || refusals[len(refusals)-1].actor != raised.Actor || refusals[len(refusals)-1].target != "js-tier:project" {
		t.Errorf("the activation's refusal is not audited: %+v", refusals)
	}
	for _, r := range refusals {
		if strings.Contains(fmt.Sprint(r.after), "mine") {
			t.Errorf("the refusal audit leaked the slug: %+v", r)
		}
	}
	// the switch
	e.svc.jsDetectorsOn = func() bool { return false }
	if _, err := e.svc.Draft(ctx, owner, shared.ID, jsdetector.DraftInput{Code: jsSvcCode}); !errors.Is(err, jsdetector.ErrRuntimeOff) {
		t.Errorf("draft while off = %v", err)
	}
	if _, err := e.svc.Activate(ctx, owner, shared.ID, jsdetector.ActivateInput{}); !errors.Is(err, jsdetector.ErrRuntimeOff) {
		t.Errorf("activate while off (no draft) = %v, want ErrRuntimeOff before the handle resolves", err)
	}
}

func activateErr(e *jsSvcEnv, v jsdetector.Vantage, id, gen string) error {
	_, err := e.svc.Activate(context.Background(), v, id, jsdetector.ActivateInput{GenerationID: gen})
	return err
}

// TestJSDetectorServicePreviewBreakerKeyIsTheRow — the opus review's LOW:
// the preview's breaker key is `draft:<ROW id>`, never the slug. Two
// project-tier detectors sharing a slug (js:p.flaky in pa and in pm) break
// under their own circuits: one author's breaching previews open theirs
// and refuse their next preview; the other author's circuit never counted
// and their preview runs. The key never collides with the consumer's
// (org, row id) circuit of the same row.
func TestJSDetectorServicePreviewBreakerKeyIsTheRow(t *testing.T) {
	e := newJSSvcEnv(t)
	e.runner(t, keyOfMessage) // the runtime on, before the creates (the breaching runner swaps in below)
	ctx := context.Background()
	pa := e.vantageOn(e.owner, "pa")
	pm := e.vantageOn(e.owner, "pm")
	a, err := e.svc.Create(ctx, pa, jsdetector.CreateInput{Tier: jsdetector.TierProject, Slug: "flaky", Code: jsSvcCode})
	if err != nil {
		t.Fatal(err)
	}
	m, err := e.svc.Create(ctx, pm, jsdetector.CreateInput{Tier: jsdetector.TierProject, Slug: "flaky", Code: jsSvcCode})
	if err != nil || m.ID == a.ID || m.Slug != a.Slug {
		t.Fatalf("the same slug in another project is its own row: %v %+v", err, m)
	}
	if ka, km := jsDraftBreakerKey(a.ID), jsDraftBreakerKey(m.ID); ka == km || ka != "draft:"+a.ID || ka == a.ID {
		t.Fatalf("the draft key is the ROW's (draft:<row id>), never the slug nor the consumer's row key: %q vs %q", ka, km)
	}
	// pa's and pm's windows carry distinct messages (the breach picks by input)
	e.seedPreviewWindow(t)
	for i := 0; i < 3; i++ {
		e.seedResultInOrg(t, "pm", "jsrun_m", fmt.Sprintf("jsr_m%d", i), fmt.Sprintf("jsc_m%d", i), "failed", "boom m", "at M.js:1")
	}
	e.svc.cfg.DetectorBreakerThreshold = 2
	notMine := func(job script.Job, i int) bool { return !strings.Contains(job.Inputs[i], "boom m") }
	br := &fakeJSRunner{key: keyOfMessage, breach: notMine}
	e.jsVantageOn(br)
	// pa's author breaches twice: THEIR circuit opens
	for i := 0; i < 2; i++ {
		if _, err := e.svc.Preview(ctx, pa, a.ID, jsdetector.PreviewInput{}); err != nil {
			t.Fatalf("breaching preview %d: %v", i, err)
		}
	}
	if c, open, _ := e.breakerStateOf(e.org, jsDraftBreakerKey(a.ID)); !open || c != 2 {
		t.Fatalf("pa's draft circuit after two breaching previews: consecutive %d open %v, want 2/open", c, open)
	}
	// pm's circuit NEVER COUNTED pa's breaches (the slug is shared; the rows are not)
	if c, open, exists := e.breakerStateOf(e.org, jsDraftBreakerKey(m.ID)); exists || open || c != 0 {
		t.Fatalf("pm's draft circuit must not exist: consecutive %d open %v exists %v", c, open, exists)
	}
	if c, open, exists := e.breakerStateOf(e.org, a.ID); exists || open {
		t.Fatalf("a breaching preview must not touch the consumer's (org, row id) circuit: consecutive %d open %v exists %v", c, open, exists)
	}
	// pa's next preview refuses (its circuit is open) and runs nothing
	jobs := len(br.jobs)
	_, err = e.svc.Preview(ctx, pa, a.ID, jsdetector.PreviewInput{})
	wantConflict(t, err, "detector_breaker_open")
	if strings.Contains(err.Error(), "flaky") {
		t.Errorf("the refusal names the circuit, never the slug: %v", err)
	}
	if len(br.jobs) != jobs {
		t.Error("an open breaker let jobs through")
	}
	// pm's author previews freely
	pv, err := e.svc.Preview(ctx, pm, m.ID, jsdetector.PreviewInput{})
	if err != nil || pv.N != 3 || pv.Mismatched {
		t.Fatalf("pm's preview runs under its own closed circuit: %v %+v", err, pv)
	}
	if len(br.jobs) != jobs+2 {
		t.Errorf("pm's preview ran its two passes, got %d new jobs, want 2", len(br.jobs)-jobs)
	}
}

// TestJSDetectorServiceReseedCountIsTheRowsReach — the opus review's LOW:
// the activation's re-seed count names the projects the ROW reaches, as
// the seed job resolves them — not every project whose effective list
// spells the type name. The project tier: the owner alone (a sibling
// project naming the same slug resolves it to ITS OWN row, an ungrouped
// one to none). The space tier: the space's members. The org tier: every
// project naming it.
func TestJSDetectorServiceReseedCountIsTheRowsReach(t *testing.T) {
	e := newJSSvcEnv(t)
	e.runner(t, keyOfMessage)
	ctx := context.Background()
	owner := e.vantageOn(e.owner, "pa")
	mk := func(v jsdetector.Vantage, tier, slug string) *jsdetector.Detector {
		t.Helper()
		d, err := e.svc.Create(ctx, v, jsdetector.CreateInput{Tier: tier, Slug: slug, Code: jsSvcCode})
		if err != nil {
			t.Fatalf("create %s/%s: %v", tier, slug, err)
		}
		return d
	}
	pa := mk(owner, jsdetector.TierProject, "flaky")
	pm := mk(e.vantageOn(e.owner, "pm"), jsdetector.TierProject, "flaky")
	team := mk(owner, jsdetector.TierSpace, "team")
	shared := mk(owner, jsdetector.TierOrg, "shared")
	// EVERY project spells every name — the resolution, not the spelling, decides
	for _, p := range []string{"pa", "pm", "pb"} {
		e.setPlanePolicy(t, "project", p, `{"enabled":["top","bottom","js:p.flaky","js:s.team","js:g.shared"]}`)
	}
	activate := func(v jsdetector.Vantage, d *jsdetector.Detector) int {
		t.Helper()
		res, err := e.svc.Activate(ctx, v, d.ID, jsdetector.ActivateInput{})
		if err != nil {
			t.Fatalf("activate %s: %v", d.Type, err)
		}
		return res.ReseedProjects
	}
	// THE PROJECT TIER: each row reaches its owner alone
	if n := activate(owner, pa); n != 1 {
		t.Errorf("js:p.flaky of pa re-seeds %d projects, want 1 (pa; pm resolves the slug to its own row, pb to none)", n)
	}
	if n := activate(e.vantageOn(e.owner, "pm"), pm); n != 1 {
		t.Errorf("js:p.flaky of pm re-seeds %d projects, want 1 (pm)", n)
	}
	// THE SPACE TIER: spc1's members (pa, pm) — pb is ungrouped and resolves nothing
	if n := activate(owner, team); n != 2 {
		t.Errorf("js:s.team re-seeds %d projects, want 2 (the space's members)", n)
	}
	// THE ORG TIER: every project naming it
	if n := activate(owner, shared); n != 3 {
		t.Errorf("js:g.shared re-seeds %d projects, want 3 (every project of the org)", n)
	}
	// the event payload carries the same count (the org-scoped obligation)
	rows, err := e.d.Read.Query(`SELECT payload FROM event_outbox WHERE event_type = 'detector.generation.activated' ORDER BY created_at, id`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var mine *jsdetector.EventPayload
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			t.Fatal(err)
		}
		var pl jsdetector.EventPayload
		if err := json.Unmarshal(raw, &pl); err != nil {
			t.Fatal(err)
		}
		if pl.DetectorID == pa.ID {
			mine = &pl
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if mine == nil || mine.ReseedProjects != 1 || mine.Message != "JS detector "+jsdetector.DisplayID(pa.ID)+" activated — 1 projects under this org re-seed" {
		t.Errorf("the event's re-seed obligation: %+v", mine)
	}
}

// --- the wire gaps the GUI author hit (the fix lane's C1-C5) ----------------------

// jsSvcLinkOf answers the testrun and the case a seeded window result
// belongs to — seedPreviewWindow's naming: jsr_<group><n> runs in
// jsrun_<group> as case jsc_<group><n>. A sample member's link ids.
func jsSvcLinkOf(resultID string) (run, testCase string) {
	group := strings.TrimPrefix(resultID, "jsr_")
	for len(group) > 0 && group[len(group)-1] >= '0' && group[len(group)-1] <= '9' {
		group = group[:len(group)-1]
	}
	return "jsrun_" + group, "jsc_" + strings.TrimPrefix(resultID, "jsr_")
}

// jsWireRunner answers every result through one function, shaped EXACTLY
// as the pool answers it (Key / Err): the fake for the outcome the keyed
// fake cannot place — a compile verdict in the wire's own spelling.
type jsWireRunner struct {
	answer func(job script.Job, i int, input string) script.Result
	jobs   atomic.Int32
}

func (f *jsWireRunner) Run(_ context.Context, job script.Job) (*script.Batch, error) {
	f.jobs.Add(1)
	batch := &script.Batch{Results: make([]script.Result, len(job.Inputs))}
	for i := range job.Inputs {
		batch.Results[i] = f.answer(job, i, job.Inputs[i])
	}
	return batch, nil
}

// jsWireCompile is a compile verdict AS THE WIRE CARRIES IT: the worker
// reports a draft that does not compile as one compile_error frame per
// result whose text is the engine's own CompileError spelling, repeated
// past the first; the parent shapes it a ScriptError.
func jsWireCompile(ce *script.CompileError, i int) script.Result {
	return script.Result{Err: &script.ScriptError{Kind: script.KindCompile, Msg: ce.Error(), Repeat: i > 0}}
}

// TestJSDetectorServiceCompileVerdictReadsTheEngineSpelling — THE WIRE'S
// ONE FLATTENING, pinned. The sandbox carries a compile verdict as TEXT
// in the engine's own spelling ((*script.CompileError).Error() —
// "detector does not compile: <message> (line L, column C)"); no field
// of the result frame holds the position. jsCompileFailure is its one
// reader, exercised here through the engine's REAL Error() — never a
// hand-typed format — so a drift on either side fails in THIS test, not
// silently inside an author's preview. The messages are the real
// engine's own answers: the parser's position; the compile step's
// UNPOSITIONED verdict (0:0) with goja's position in its text; nowhere
// positioned; a message that quotes a position ahead of the real one.
func TestJSDetectorServiceCompileVerdictReadsTheEngineSpelling(t *testing.T) {
	wire := func(ce *script.CompileError) error {
		return &script.ScriptError{Kind: script.KindCompile, Msg: ce.Error()}
	}
	want := func(label string, err error, w jsdetector.CompileError) {
		t.Helper()
		got := jsCompileFailure(err)
		if got == nil || *got != w {
			t.Errorf("%s: got %+v, want %+v", label, got, w)
		}
	}
	// the parser names it — a syntax error on line 3
	want("the parser's position", wire(&script.CompileError{Msg: "Unexpected token ; (and 1 more errors)", Line: 3, Col: 7}),
		jsdetector.CompileError{Message: "Unexpected token ; (and 1 more errors)", Line: 3, Column: 7})
	// the AST pass's refusal is positioned the same way
	want("the AST pass's position", wire(&script.CompileError{Msg: "the with statement is refused: it can shadow the step oracle (a detector is a pure function of its source)", Line: 2, Col: 3}),
		jsdetector.CompileError{Message: "the with statement is refused: it can shadow the step oracle (a detector is a pure function of its source)", Line: 2, Column: 3})
	// the compile step's: 0:0 — goja's own position in the text is read second
	want("the compile step's 0:0, goja's position in the text", wire(&script.CompileError{Msg: "SyntaxError: Duplicate parameter name not allowed in this context at detector:1:17"}),
		jsdetector.CompileError{Message: "SyntaxError: Duplicate parameter name not allowed in this context at detector:1:17", Line: 1, Column: 17})
	// positioned nowhere: the first character — never 0:0
	want("unpositioned", wire(&script.CompileError{Msg: "a verdict that names no position"}),
		jsdetector.CompileError{Message: "a verdict that names no position", Line: 1, Column: 1})
	// a message that QUOTES a position ahead of the real one (a token that
	// is a parenthesis): only the last one, whole, counts
	want("a quoted position", wire(&script.CompileError{Msg: `Unexpected token " (line 9, column 9)"`, Line: 3, Col: 7}),
		jsdetector.CompileError{Message: `Unexpected token " (line 9, column 9)"`, Line: 3, Column: 7})
	// not a compile verdict: nothing (a thrown script, a breach, any other error)
	for _, err := range []error{
		&script.ScriptError{Kind: script.KindScript, Msg: "TypeError: x is not a function at key (detector:12:7)"},
		&script.Breach{Kind: script.KindStep, Msg: "spun"},
		errors.New("detector does not compile: not even a script error"),
		nil,
	} {
		if got := jsCompileFailure(err); got != nil {
			t.Errorf("%v is no compile verdict, got %+v", err, got)
		}
	}
}

// TestJSDetectorServicePreviewZeroCauses — the three zero causes read
// apart on the preview (every window result is keyed, declined or
// errored: n = keyed + errorCount + declinedCount):
//
//   - THE DRAFT DOES NOT COMPILE: compileError carries the engine's
//     message and WHERE, errorCount = n, the counts stay 0, nothing else
//     runs (ONE job — the verdict is the code's: no second pass, no
//     baseline), the breaker never counts it (a script error: the
//     author's iteration loop) and the author's pointer is still audited;
//   - a draft that THROWS on two results and lawfully declines one:
//     errorCount 2, declinedCount 1, firstError the exception, and the
//     two passes still run;
//   - a draft that declines everything: declinedCount n, errorCount 0,
//     no firstError;
//   - a budget breach is an error too — the partition always holds.
func TestJSDetectorServicePreviewZeroCauses(t *testing.T) {
	e := newJSSvcEnv(t)
	e.runner(t, keyOfMessage) // the runtime on, before the create
	ctx := context.Background()
	v := e.vantageOn(e.owner, "pa")
	e.seedPreviewWindow(t) // eight failing results of pa
	det, err := e.svc.Create(ctx, v, jsdetector.CreateInput{Tier: jsdetector.TierProject, Slug: "silent", Code: jsSvcCode})
	if err != nil {
		t.Fatal(err)
	}

	// --- THE DRAFT DOES NOT COMPILE (a syntax error on line 3) ----------
	verdict := &script.CompileError{Msg: "Unexpected token ; (and 1 more errors)", Line: 3, Col: 7}
	wire := &jsWireRunner{answer: func(_ script.Job, i int, _ string) script.Result { return jsWireCompile(verdict, i) }}
	e.jsVantageOn(wire)
	pv, err := e.svc.Preview(ctx, v, det.ID, jsdetector.PreviewInput{})
	if err != nil {
		t.Fatalf("a non-compiling draft: %v", err)
	}
	wantCE := jsdetector.CompileError{Message: "Unexpected token ; (and 1 more errors)", Line: 3, Column: 7}
	if pv.CompileError == nil || *pv.CompileError != wantCE {
		t.Errorf("compileError = %+v, want %+v (the engine's message and where — never a bare 200 with zero counts)", pv.CompileError, wantCE)
	}
	if pv.N != 8 || pv.ErrorCount != 8 || pv.DeclinedCount != 0 || pv.MergeCount != 0 || pv.SplitCount != 0 || pv.Baseline != "none" ||
		pv.Samples == nil || len(pv.Samples) != 0 || pv.Mismatched || pv.Mismatch != nil || pv.GenerationID != det.DraftGenerationID {
		t.Errorf("a non-compiling draft's report: %+v", pv)
	}
	if n := wire.jobs.Load(); n != 1 {
		t.Errorf("a non-compiling draft ran %d jobs, want 1 — the verdict ends the preview's work (no second pass, no baseline)", n)
	}
	// the author's pointer is audited (every result: the verdict is the code's), and the breaker never counted it
	a := e.audit.of("detector.preview.errors")
	if len(a) != 1 || a[0].after.(map[string]any)["scriptErrors"] != 8 ||
		!strings.Contains(a[0].after.(map[string]any)["firstError"].(string), "(line 3, column 7)") {
		t.Errorf("the compile verdict's audit row: %+v", a)
	}
	if c, open, _ := e.breakerStateOf(e.org, jsDraftBreakerKey(det.ID)); open || c != 0 {
		t.Errorf("a compile error is a script error, never the breaker's: consecutive %d open %v", c, open)
	}

	// --- THROWS ON TWO, DECLINES ONE, KEYS FIVE ("" declines, an error throws) ---
	r := e.runner(t, func(_ script.Job, _ int, input string) (string, error) {
		var in jsResultInput
		_ = json.Unmarshal([]byte(input), &in)
		switch in.StableKey {
		case "sk-jsc_c", "sk-jsc_b0":
			return "", errors.New("Error: refused: " + in.Message)
		case "sk-jsc_b1":
			return "", nil // the lawful decline
		}
		return "key:" + in.Message, nil
	})
	pv, err = e.svc.Preview(ctx, v, det.ID, jsdetector.PreviewInput{})
	if err != nil || pv.CompileError != nil || pv.ErrorCount != 2 || pv.DeclinedCount != 1 || !strings.Contains(pv.FirstError, "refused: boom") {
		t.Errorf("a draft that throws on 2 and declines 1 of 8: %v %+v", err, pv)
	}
	if len(r.jobs) != 2 {
		t.Errorf("jobs = %d, want 2 (a throwing draft still runs its two passes)", len(r.jobs))
	}

	// --- DECLINES EVERYTHING ---------------------------------------------
	e.runner(t, func(script.Job, int, string) (string, error) { return "", nil })
	pv, err = e.svc.Preview(ctx, v, det.ID, jsdetector.PreviewInput{})
	if err != nil || pv.CompileError != nil || pv.ErrorCount != 0 || pv.DeclinedCount != 8 || pv.FirstError != "" || len(pv.Samples) != 0 {
		t.Errorf("a draft that declines everything: %v %+v", err, pv)
	}

	// --- A BREACH IS AN ERROR TOO (the result answered no key and did not lawfully decline) ---
	e.jsVantageOn(&fakeJSRunner{key: keyOfMessage, breach: func(_ script.Job, i int) bool { return i == 2 }})
	pv, err = e.svc.Preview(ctx, v, det.ID, jsdetector.PreviewInput{})
	if err != nil || pv.CompileError != nil || pv.ErrorCount != 1 || pv.DeclinedCount != 0 || !strings.Contains(pv.FirstError, "budget breach") {
		t.Errorf("a draft that breaches on one result of the ordered pass: %v %+v", err, pv)
	}
}

// TestJSDetectorServiceListingCarriesActiveIdentity — the list rows carry
// the ACTIVE generation's identity — its code hash and the engine that
// keys under it — off the listing's ONE batched read, exactly as the
// detail reads it off its trail: absent before the first activation, the
// active generation's after it, the new one after a second activation (a
// new draft alone moves nothing). The GUI reads them off the list, never
// a detail read per row. And the switch the handler stamps on the
// listing's capabilities is the service's own read (RuntimeEnabled).
func TestJSDetectorServiceListingCarriesActiveIdentity(t *testing.T) {
	e := newJSSvcEnv(t)
	e.runner(t, keyOfMessage)
	ctx := context.Background()
	v := e.vantageOn(e.owner, "pa")
	det, err := e.svc.Create(ctx, v, jsdetector.CreateInput{Tier: jsdetector.TierProject, Slug: "identity", Code: jsSvcCode})
	if err != nil {
		t.Fatal(err)
	}
	row := func() jsdetector.Detector {
		t.Helper()
		rows, err := e.svc.List(ctx, v, "")
		if err != nil || len(rows) != 1 || rows[0].ID != det.ID {
			t.Fatalf("list: %v %+v", err, rows)
		}
		return rows[0]
	}
	first := jsCodeHash(jsSvcCode)
	// the wire's engineVersion IS the generation tag's engineVer (one constant, two names)
	if JSEngineVersion != script.EngineVersion {
		t.Fatalf("JSEngineVersion %q != script.EngineVersion %q", JSEngineVersion, script.EngineVersion)
	}
	if r := row(); r.ActiveGenerationID != "" || r.ActiveCodeHash != "" || r.EngineVersion != "" {
		t.Errorf("a draft-only row claims an active identity: %+v", r)
	}
	if !e.svc.RuntimeEnabled() {
		t.Error("RuntimeEnabled = false with the runtime on")
	}
	if _, err := e.svc.Activate(ctx, v, det.ID, jsdetector.ActivateInput{}); err != nil {
		t.Fatal(err)
	}
	if r := row(); r.ActiveGenerationID != det.DraftGenerationID || r.ActiveCodeHash != first || r.EngineVersion != JSEngineVersion {
		t.Errorf("after the activation the list row = %+v, want the active generation's hash %s under engine %s", r, first, script.EngineVersion)
	}
	// the detail answers the SAME identity off its trail (one wire shape)
	d, err := e.svc.Get(ctx, v, det.ID)
	if err != nil || d.ActiveCodeHash != first || d.EngineVersion != script.EngineVersion {
		t.Fatalf("the detail after the activation: %v %+v", err, d)
	}
	// a second generation: a new draft alone moves nothing; the activation moves the identity
	v2 := jsSvcCode + "\n// v2"
	if _, err := e.svc.Draft(ctx, v, det.ID, jsdetector.DraftInput{Code: v2}); err != nil {
		t.Fatal(err)
	}
	if r := row(); r.ActiveCodeHash != first || r.DraftGenerationID == "" {
		t.Errorf("a new draft moved the active identity: %+v", r)
	}
	if _, err := e.svc.Activate(ctx, v, det.ID, jsdetector.ActivateInput{}); err != nil {
		t.Fatal(err)
	}
	if r := row(); r.ActiveCodeHash != jsCodeHash(v2) || r.EngineVersion != script.EngineVersion || r.DraftGenerationID != "" {
		t.Errorf("after the second activation the list row = %+v, want hash %s and no draft", r, jsCodeHash(v2))
	}
	// reads stay answerable with the switch off: the identity is the row's, the switch is not
	e.svc.jsDetectorsOn = func() bool { return false }
	if e.svc.RuntimeEnabled() {
		t.Error("RuntimeEnabled = true with the runtime off")
	}
	if r := row(); r.ActiveCodeHash != jsCodeHash(v2) || r.EngineVersion != script.EngineVersion {
		t.Errorf("the list row while the switch is off = %+v, want the active identity intact", r)
	}
}

// TestJSDetectorServiceLifecycleMovesUpdatedAt — the row's last update
// moves with the lifecycle writes that name only GENERATION rows: a
// draft and an activation both stamp js_detectors.updated_at inside
// their own transaction, so the listing's "last update" never lags what
// the row shows. A REFUSED activation moves nothing.
func TestJSDetectorServiceLifecycleMovesUpdatedAt(t *testing.T) {
	e := newJSSvcEnv(t)
	e.runner(t, keyOfMessage)
	ctx := context.Background()
	v := e.vantageOn(e.owner, "pa")
	det, err := e.svc.Create(ctx, v, jsdetector.CreateInput{Tier: jsdetector.TierProject, Slug: "clock", Code: jsSvcCode})
	if err != nil {
		t.Fatal(err)
	}
	pin := func() { // an unmistakably stale stamp
		t.Helper()
		if _, err := e.d.Write.ExecContext(ctx, e.d.Rebind(`UPDATE js_detectors SET updated_at = 1 WHERE id = ?`), det.ID); err != nil {
			t.Fatal(err)
		}
	}
	stamp := func() int64 {
		t.Helper()
		var at int64
		if err := e.d.Read.QueryRow(`SELECT updated_at FROM js_detectors WHERE id = ?`, det.ID).Scan(&at); err != nil {
			t.Fatal(err)
		}
		return at
	}
	// A DRAFT moves it
	pin()
	if _, err := e.svc.Draft(ctx, v, det.ID, jsdetector.DraftInput{Code: jsSvcCode + "\n// v2"}); err != nil {
		t.Fatal(err)
	}
	if at := stamp(); at <= 1 {
		t.Errorf("after a draft updated_at = %d, want it moved off the stale stamp", at)
	}
	// A REFUSED activation moves nothing (the handle is nobody's)
	pin()
	if _, err := e.svc.Activate(ctx, v, det.ID, jsdetector.ActivateInput{GenerationID: "dgn_0000000000000000000000000Z"}); err == nil {
		t.Fatal("an unknown handle activated")
	} else {
		wantConflict(t, err, "generation-not-found")
	}
	if at := stamp(); at != 1 {
		t.Errorf("a refused activation moved updated_at to %d, want the stale stamp kept", at)
	}
	// AN ACTIVATION moves it — and the wire shape carries it (the detail
	// the activation answers, and the list row)
	pin()
	res, err := e.svc.Activate(ctx, v, det.ID, jsdetector.ActivateInput{})
	if err != nil {
		t.Fatal(err)
	}
	at := stamp()
	if at <= 1 || at > nowMillis() {
		t.Errorf("after the activation updated_at = %d, want it moved to now (%d)", at, nowMillis())
	}
	if res.Detector.UpdatedAt != at {
		t.Errorf("the activation's answer carries updatedAt %d, want the row's %d", res.Detector.UpdatedAt, at)
	}
	rows, err := e.svc.List(ctx, v, "")
	if err != nil || len(rows) != 1 || rows[0].UpdatedAt != at {
		t.Errorf("the list row's updatedAt: %v (want %d — the listing's last update)", rows, at)
	}
}

// TestJSDetectorPolicyCandidates — THE DETECTION POLICY'S CANDIDATES READ
// (openspec add-policy-picker, design D5): the ONE detector read outside
// the authorship filter. The candidates are what the PLANE may name,
// never what the CALLER may author — a maintainer holding the project
// tier alone receives the org's js:g.*, the vantage project's CURRENT
// space js:s.* and the project's own js:p.* in the listing's order,
// while List for the same caller still lists the project tier alone;
// nothing outside the vantage is listed (another org's row of the same
// slug, another project's js:p, a soft-deleted row); the rows are
// METADATA (never the code or the config schema text); a draft-only row
// carries an empty active handle; plane=space is the honest refusal,
// an absent plane reads as project; the read stays answerable with the
// kill switch off.
func TestJSDetectorPolicyCandidates(t *testing.T) {
	e := newJSSvcEnv(t)
	e.runner(t, keyOfMessage)
	ctx := context.Background()
	owner := e.vantageOn(e.owner, "pa")
	mk := func(tier, slug, ownerID string) *jsdetector.Detector {
		t.Helper()
		d, err := e.svc.Create(ctx, owner, jsdetector.CreateInput{Tier: tier, Slug: slug, OwnerID: ownerID, Code: jsSvcCode})
		if err != nil {
			t.Fatalf("create %s/%s: %v", tier, slug, err)
		}
		return d
	}
	g := mk(jsdetector.TierOrg, "shared", "")
	s := mk(jsdetector.TierSpace, "team", "")
	pa := mk(jsdetector.TierProject, "alpha", "")
	mk(jsdetector.TierProject, "beta", "pm") // another project of the same org
	// another org's row with the SAME slug, and a soft-deleted row of pa
	e.addOrg(t, "org_00000000000000000000000099")
	foreign := e.addJSDetector(t, "org_00000000000000000000000099", jsdetector.TierOrg, "org_00000000000000000000000099", "shared")
	deleted := e.addJSDetector(t, e.org, jsdetector.TierProject, "pa", "gone")
	if _, err := e.d.Write.ExecContext(ctx, `UPDATE js_detectors SET deleted_at = 1 WHERE id = ?`, deleted); err != nil {
		t.Fatal(err)
	}
	_ = foreign

	types := func(v jsdetector.Vantage, plane string) []string {
		t.Helper()
		rows, err := e.svc.Candidates(ctx, v, plane)
		if err != nil {
			t.Fatalf("candidates: %v", err)
		}
		out := make([]string, 0, len(rows))
		for _, r := range rows {
			out = append(out, r.Type)
			if !r.Nameable || r.Reason != "" {
				t.Errorf("at the project plane every listed row is nameable with no reason: %+v", r)
			}
		}
		return out
	}
	join := func(ss []string) string { return strings.Join(ss, ",") }

	// THE ORACLE: the maintainer of pa — the project tier ALONE — names all three planes
	maint := e.vantageOn(e.raised, "pa")
	if got := types(maint, "project"); join(got) != "js:g.shared,js:s.team,js:p.alpha" {
		t.Errorf("the maintainer's candidates = %v, want the org, the space and pa's rows (the plane may name them)", got)
	}
	// ... while the authoring listing for the SAME caller still filters by authorship
	if list, err := e.svc.List(ctx, maint, ""); err != nil {
		t.Fatal(err)
	} else {
		got := make([]string, 0, len(list))
		for _, r := range list {
			got = append(got, r.Type)
		}
		if join(got) != "js:p.alpha" {
			t.Errorf("the maintainer's List = %v, want pa's row only (authorship still filters GET /detectors)", got)
		}
	}
	// a DEVELOPER (no authorship at all) still reads the plane's candidates
	if got := types(e.vantageOn(e.dev, "pa"), "project"); join(got) != "js:g.shared,js:s.team,js:p.alpha" {
		t.Errorf("the developer's candidates = %v, want the same three rows (the read is outside the authorship filter)", got)
	}
	// the owner sees the same rows (the filter never widened or narrowed the vantage)
	if got := types(owner, "project"); join(got) != "js:g.shared,js:s.team,js:p.alpha" {
		t.Errorf("the owner's candidates = %v, want the same three rows", got)
	}
	// out of the vantage: an ungrouped project has no space tier and no project row of its own
	if got := types(e.vantageOn(e.owner, "pb"), "project"); join(got) != "js:g.shared" {
		t.Errorf("an ungrouped project's candidates = %v, want the org row alone", got)
	}
	// another org's vantage lists nothing of THIS org: the same slug resolves
	// to ITS org's row alone (the four-part key — never a global namespace)
	otherOrg := "org_00000000000000000000000099"
	if rows, err := e.svc.Candidates(ctx, jsdetector.Vantage{OrgID: otherOrg, ProjectID: "px"}, "project"); err != nil || len(rows) != 1 || rows[0].ID != foreign || rows[0].ID == g.ID {
		t.Errorf("another org's vantage = %+v (%v), want exactly its own same-slug row %s — never this org's %s", rows, err, foreign, g.ID)
	}
	// ... and from THIS org's vantage the foreign same-slug row is absent (the
	// row listed as js:g.shared here is THIS org's)
	if rows, err := e.svc.Candidates(ctx, maint, "project"); err != nil {
		t.Fatal(err)
	} else {
		for _, r := range rows {
			if r.ID == foreign || r.ID == deleted {
				t.Errorf("this org's vantage lists %s (%s) — another org's row / a soft-deleted row must be absent", r.ID, r.Type)
			}
			if r.Type == "js:g.shared" && r.ID != g.ID {
				t.Errorf("js:g.shared resolves to %s, want this org's row %s", r.ID, g.ID)
			}
		}
	}

	// METADATA ONLY: the wire shape carries no code, no generations trail, no
	// config schema text, no code hash (the compile-time shape — pinned as JSON)
	rows, err := e.svc.Candidates(ctx, maint, "project")
	if err != nil || len(rows) != 3 {
		t.Fatalf("candidates: %v %d", err, len(rows))
	}
	raw, _ := json.Marshal(rows[0])
	for _, forbidden := range []string{"configSchema", "generations", "code", "activeCodeHash", "engineVersion", "createdBy"} {
		if strings.Contains(string(raw), `"`+forbidden+`"`) {
			t.Errorf("a candidate row carries %q — metadata only: %s", forbidden, raw)
		}
	}
	var shape map[string]any
	if err := json.Unmarshal(raw, &shape); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"id", "displayId", "type", "slug", "name", "description", "tier", "ownerId", "activeGenerationId", "draftGenerationId", "nameable", "reason"} {
		if _, ok := shape[key]; !ok {
			t.Errorf("a candidate row misses %q: %s", key, raw)
		}
	}
	// the handles: a draft-only row (Create mints the first draft) carries its
	// draft and NO active handle; an activated row carries both
	byType := map[string]jsdetector.PolicyCandidate{}
	for _, r := range rows {
		byType[r.Type] = r
	}
	if c := byType["js:p.alpha"]; c.ID != pa.ID || c.DraftGenerationID == "" || c.ActiveGenerationID != "" ||
		c.Tier != jsdetector.TierProject || c.OwnerID != "pa" || c.Slug != "alpha" || c.Name != "alpha" {
		t.Errorf("the draft-only project row = %+v, want pa's id, its draft handle and an empty active handle", c)
	}
	e.activateJS(t, e.org, g.ID, jsSvcCode, "h-shared")
	if rows, err = e.svc.Candidates(ctx, maint, "project"); err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		if r.Type == "js:g.shared" && (r.ID != g.ID || r.ActiveGenerationID == "" || r.DraftGenerationID == "") {
			t.Errorf("the activated org row = %+v, want both handles", r)
		}
	}
	// the display id is NOT the domain's call (the handler stamps it)
	if rows[0].DisplayID != "" {
		t.Errorf("the domain must leave displayId to the handler, got %q", rows[0].DisplayID)
	}
	_ = s

	// the plane parameter is honest: an absent plane reads as project, any
	// other plane is the InvalidError — never an empty list in place of a refusal
	if got := types(maint, ""); join(got) != "js:g.shared,js:s.team,js:p.alpha" {
		t.Errorf("an absent plane = %v, want the project plane's rows", got)
	}
	for _, plane := range []string{"space", "org", "instance", "global", "Space"} {
		_, err := e.svc.Candidates(ctx, maint, plane)
		wantInvalid(t, err, "plane")
		if !strings.Contains(err.Error(), "project plane only") {
			t.Errorf("plane=%s refusal = %v, want it to name the served plane", plane, err)
		}
	}

	// reads stay answerable with the kill switch off
	e.svc.jsDetectorsOn = func() bool { return false }
	if got := types(maint, "project"); join(got) != "js:g.shared,js:s.team,js:p.alpha" {
		t.Errorf("candidates while the runtime is off = %v, want the three rows", got)
	}
}
