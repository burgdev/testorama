package tracker

// orgscope_test.go — the audit-4 round-2 residual's TRACKER-PLANE sites,
// closed by add-audit-followups:
//
//   - webhook.go's HandleWebhook resolves the def by name over the whole
//     instance (SAFE per-site: trackers.name is a global PK, and the HMAC
//     over the def's own secret is the auth) — but the MARKER ADOPTION
//     path was not org-bounded: a foreign tenant's tracker with a valid
//     signature could adopt ANY defect id via a forged marker and then
//     drive its state. The gate: an API-layer def adopts only defects in
//     its own org; file-layer defs (Org "") are the deployment-wide
//     operator layer and adopt across orgs by design.
//   - plane.go's runJob resolved the def instance-wide too: a tracker
//     name freed by delete and re-created by ANOTHER org would pick up
//     this org's queued job (foreign credentials, foreign repo). The
//     lookup now walks the DEFECT's org layer; foreign = "was removed",
//     fail closed.

import (
	"context"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/triage"
)

// orgScopeOrgB is the second tenant for these tests (id-shape legal,
// distinct from the root default).
const orgScopeOrgB = "org_tb_orgscope_0000000001"

// seedOrgB seeds org B, a project inside it, and one defect in that
// project. Returns the defect id.
func seedOrgB(t *testing.T, h *planeHarness) string {
	t.Helper()
	ctx := context.Background()
	must := func(q string, args ...any) {
		if _, err := h.d.Write.ExecContext(ctx, h.d.Rebind(q), args...); err != nil {
			t.Fatalf("orgB seed: %v", err)
		}
	}
	must(`INSERT INTO orgs (id, slug, name, created_at) VALUES (?, 'org-b', 'Org B', 0)`, orgScopeOrgB)
	must(`INSERT INTO projects (id, org_id, slug, name, created_at) VALUES ('p-b', ?, 'p-b', 'p-b', 0)`, orgScopeOrgB)
	d, err := h.tri.CreateDefect(ctx, "tester", "p-b", "foreign tenant defect", "product", "", nil, nil, "seed")
	if err != nil {
		t.Fatalf("orgB defect: %v", err)
	}
	return d.ID
}

// putOrgDef installs an API-layer def under org ("" = the operator's
// instance layer, which orgIfSet stamps with the root org).
func putOrgDef(t *testing.T, h *planeHarness, org, name, secretEnvSuffix, stubURL string) {
	t.Helper()
	t.Setenv("TESTORAMA_TRACKER_"+strings.ToUpper(strings.NewReplacer("-", "_").Replace(name))+secretEnvSuffix, "whsec_"+name)
	def, err := ParseBodyDef(map[string]any{
		"name": name, "type": "github", "base_url": stubURL, "repo": "acme/" + name,
		"rate_per_min": 6000, "timeout_ms": 2000,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := h.store.ReplaceAPI(context.Background(), org, []Def{def}, "test"); err != nil {
		t.Fatalf("put def %s under %q: %v", name, org, err)
	}
}

// TestWebhookMarkerAdoptionOrgGated: a validly-signed webhook from an
// API-layer tracker adopts ONLY its own org's defects via the body
// marker — a foreign-org marker id is not-ours (200, applied=false, no
// link, no state drive); the own-org control adopts.
func TestWebhookMarkerAdoptionOrgGated(t *testing.T) {
	h := newPlaneHarness(t, newGHStub())
	foreignDefect := seedOrgB(t, h)
	// org B's tracker, resolved by name like the public mount does.
	putOrgDef(t, h, orgScopeOrgB, "gh-b", "_WEBHOOK_SECRET", h.ts.URL)

	wh := func(delivery, markerDefect string) (bool, bool, error) {
		body := "human-filed issue\n" + triage.MarkerPrefix + markerDefect + " -->"
		raw := mustJSON(t, map[string]any{
			"action": "created",
			"issue":  map[string]any{"number": 91, "state": "open", "body": body},
		})
		return h.plane.HandleWebhook(context.Background(), "gh-b",
			sign("whsec_gh-b", raw), delivery, raw)
	}

	// FOREIGN marker (root-org defect through org B's tracker): not ours.
	applied, _, err := wh("orgscope-1", h.defect.ID)
	if err != nil || applied {
		t.Fatalf("foreign marker adoption: applied=%v err=%v — a foreign-org defect id must not be adopted", applied, err)
	}
	if link, lerr := h.store.LinkByIssue(context.Background(), "gh-b", "91"); lerr != nil || link != nil {
		t.Fatalf("foreign marker created a link: %v %+v — the adoption gate must refuse before SaveLink", lerr, link)
	}

	// OWN-ORG control (org B's defect through org B's tracker): adopted
	// — the link exists (an "other"-kind event acknowledges without
	// applying; the ADOPTION is the effect under test).
	if _, _, aerr := wh("orgscope-2", foreignDefect); aerr != nil {
		t.Fatalf("own-org marker adoption: %v", aerr)
	}
	if link, lerr := h.store.LinkByIssue(context.Background(), "gh-b", "91"); lerr != nil || link == nil || link.DefectID != foreignDefect {
		t.Fatalf("own-org adoption link: %v %+v", lerr, link)
	}
}

// TestRunJobDefectOrgScoped: the job lane resolves the def inside the
// DEFECT's org — a foreign org's same-named def never acts on this
// org's queued job (freed name re-created by another tenant included),
// and the own-org def does.
func TestRunJobDefectOrgScoped(t *testing.T) {
	h := newPlaneHarness(t, newGHStub())
	ctx := context.Background()
	seedOrgB(t, h) // org B exists (the FK for its tracker rows)

	// CONTROL first — the own-org def (gh-main, the harness's root-org
	// row) files the issue for the root defect.
	if _, err := h.plane.EnqueueCreate(ctx, "p1", "gh-main", h.defect.ID); err != nil {
		t.Fatal(err)
	}
	h.step(t)
	if n := len(h.stub.creates); n != 1 {
		t.Fatalf("own-org control: stub saw %d creates, want 1", n)
	}

	// FOREIGN def, distinct name: org B's gh-b must not act on the
	// root-org defect's job.
	putOrgDef(t, h, orgScopeOrgB, "gh-b", "_WEBHOOK_SECRET", h.ts.URL)
	if _, err := h.plane.EnqueueCreate(ctx, "p1", "gh-b", h.defect.ID); err != nil {
		t.Fatal(err)
	}
	h.step(t)
	if err := lastJobError(t, h, "gh-b"); err == nil || !strings.Contains(err.Error(), `"gh-b" was removed`) {
		t.Fatalf("foreign def job: last_error = %v, want the fail-closed removal refusal", err)
	}
	if n := len(h.stub.creates); n != 1 {
		t.Fatalf("foreign def (distinct name) acted: stub saw %d creates, want still 1", n)
	}

	// FREED NAME: delete the root-org gh-main, let org B re-create the
	// SAME name (the global PK is free now) — the queued job for the
	// root defect must still refuse, never act through org B's def.
	if deleted, delErr := h.store.DeleteAPI(ctx, "", "gh-main"); delErr != nil || !deleted {
		t.Fatalf("free the name: %v %v", deleted, delErr)
	}
	putOrgDef(t, h, orgScopeOrgB, "gh-main", "_WEBHOOK_SECRET", h.ts.URL)
	if _, err := h.plane.EnqueueCreate(ctx, "p1", "gh-main", h.defect.ID); err != nil {
		t.Fatal(err)
	}
	h.step(t)
	if n := len(h.stub.creates); n != 1 {
		t.Fatalf("freed-name job acted through the foreign def: stub saw %d creates, want still 1", n)
	}

	// Own-org restore control: the same name back in the root layer
	// unblocks the lane (the refusal above was the org wall, not rot) —
	// on a FRESH defect, since the control defect already carries the
	// gh-main link (OpCreate is idempotent by design).
	if rerr := h.store.ReplaceAPI(ctx, "", rootDefs(t, h), "test"); rerr != nil {
		t.Fatalf("restore root def: %v", rerr)
	}
	second, cerr := h.tri.CreateDefect(ctx, "tester", "p1", "restore control defect", "product", "", nil, nil, "seed")
	if cerr != nil {
		t.Fatal(cerr)
	}
	if _, err := h.plane.EnqueueCreate(ctx, "p1", "gh-main", second.ID); err != nil {
		t.Fatal(err)
	}
	h.step(t)
	if n := len(h.stub.creates); n != 2 {
		t.Fatalf("own-org restore control: stub saw %d creates, want 2", n)
	}
}

// rootDefs rebuilds the harness's original root-org def (the restore
// control's ReplaceAPI payload).
func rootDefs(t *testing.T, h *planeHarness) []Def {
	t.Helper()
	def, err := ParseBodyDef(map[string]any{
		"name": "gh-main", "type": "github", "base_url": h.ts.URL, "repo": "org/repo",
		"issue_title": "[{defect.category}] {defect.title} (team {var.team})",
		"timeout_ms":  2000, "rate_per_min": 6000,
	})
	if err != nil {
		t.Fatal(err)
	}
	return []Def{def}
}

// lastJobError reads the newest job's last_error for one tracker.
func lastJobError(t *testing.T, h *planeHarness, tracker string) error {
	t.Helper()
	var last string
	err := h.d.Read.QueryRowContext(context.Background(), h.d.Rebind(
		`SELECT last_error FROM tracker_jobs WHERE tracker = ? ORDER BY created_at DESC, id DESC LIMIT 1`),
		tracker).Scan(&last)
	if err != nil {
		return nil // absent job or empty error — callers assert non-nil
	}
	if last == "" {
		return nil
	}
	return errString(last)
}

// errString lifts a stored last_error into an error for containment checks.
type errString string

func (e errString) Error() string { return string(e) }

func mustJSON(t *testing.T, v map[string]any) []byte {
	t.Helper()
	raw, err := jsonMarshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}
