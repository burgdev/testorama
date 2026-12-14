package tracker

// webhook_orggate_test.go — the run-9 audit's MED (fix-audit-run9),
// red-first: the webhook's MAPPED-link lane is org-blind after tracker
// name reuse. trackers.name is a GLOBAL primary key; DeleteAPI used to
// release it while tracker_issues rows survived, and a foreign org
// re-registering the same name inherited the first org's (tracker,
// issue_key) mappings — a signed delivery then drove the FIRST org's
// defect (TouchLinkState, triage.Transition, defectNote). Two laws:
//
//   - the OPENER: a name dies WITH its mappings (DeleteAPI, and every
//     name a ReplaceAPI swap drops) — one transaction, no window;
//   - the GATE: the mapped branch compares the link's defect org with
//     the def's org (the adoption branch's law) — a foreign mapping is
//     not-ours: 200 applied=false, no mutation, no oracle.

import (
	"context"
	"testing"

	"github.com/burgdev/testorama/internal/triage"
)

// sharedDef builds an API-layer github def named "shared" whose
// state_map would drive a defect new → known on a closed issue — the
// exact mutation the audit probe observed landing cross-org.
func sharedDef(t *testing.T, repo string) Def {
	t.Helper()
	def, err := ParseBodyDef(map[string]any{
		"name": "shared", "type": "github", "base_url": "https://stub.invalid", "repo": repo,
		"state_map":  map[string]any{"closed": "known"},
		"timeout_ms": 2000, "rate_per_min": 6000,
	})
	if err != nil {
		t.Fatal(err)
	}
	return def
}

// mapIssue seeds one defect↔issue mapping (the surviving row class).
func mapIssue(t *testing.T, h *planeHarness, tracker, defect, project, key string) {
	t.Helper()
	if _, err := h.store.SaveLink(context.Background(), &IssueLink{
		ProjectID: project, Tracker: tracker, DefectID: defect, IssueKey: key, State: "open",
	}); err != nil {
		t.Fatalf("seed mapping %s/%s: %v", tracker, key, err)
	}
}

// closedEvent signs a GitHub "closed" delivery for one issue number
// with the name-bound secret.
func closedEvent(t *testing.T, delivery string, issue int, secret string) (string, []byte) {
	t.Helper()
	raw := mustJSON(t, map[string]any{
		"action": "closed",
		"issue":  map[string]any{"number": issue, "state": "closed", "body": ""},
	})
	return sign(secret, raw), raw
}

// foreignEffectsOnOrgA counts the WEBHOOK's mutation surfaces on org
// A's defect: tracker-actor triage notes and tracker-actor outbox
// events (defect.updated from defectNote, defect.state_changed from
// triage.Transition) for org A's project.
func foreignEffectsOnOrgA(t *testing.T, h *planeHarness) (notes, outbox int) {
	t.Helper()
	ctx := context.Background()
	if err := h.d.Read.QueryRowContext(ctx, h.d.Rebind(
		`SELECT COUNT(*) FROM triage WHERE defect_id = ? AND actor = 'tracker:shared'`), h.defect.ID).Scan(&notes); err != nil {
		t.Fatalf("count triage: %v", err)
	}
	if err := h.d.Read.QueryRowContext(ctx, h.d.Rebind(
		`SELECT COUNT(*) FROM event_outbox WHERE project_id = 'p1' AND actor = 'tracker:shared'
			AND event_type IN (?, ?)`),
		triage.EventDefectUpdated, triage.EventDefectStateChanged).Scan(&outbox); err != nil {
		t.Fatalf("count outbox: %v", err)
	}
	return notes, outbox
}

// TestWebhookMappedLaneRefusesForeignOrgAfterNameReuse — the audit's
// probe, inverted: org A maps issue 42 on tracker "shared" and deletes
// the tracker; org B re-registers the SAME name (the secret is
// name-bound, so a signed redelivery verifies); the delivery for issue
// 42 must NOT touch org A's defect — no state transition, no note, no
// outbox event, and the link row is gone with the name (the opener).
func TestWebhookMappedLaneRefusesForeignOrgAfterNameReuse(t *testing.T) {
	h := newPlaneHarness(t, newGHStub())
	ctx := context.Background()
	seedOrgB(t, h) // org B exists (the FK for its tracker rows)

	// Org A (the harness's root org) owns "shared" and maps issue 42.
	t.Setenv("TESTORAMA_TRACKER_SHARED_WEBHOOK_SECRET", "whsec_shared")
	if err := h.store.ReplaceAPI(ctx, "", []Def{sharedDef(t, "org-a/shared")}, "test"); err != nil {
		t.Fatal(err)
	}
	mapIssue(t, h, "shared", h.defect.ID, "p1", "42")

	// THE OPENER: delete releases the global name — the mappings die
	// with it (same transaction).
	if deleted, delErr := h.store.DeleteAPI(ctx, "", "shared"); delErr != nil || !deleted {
		t.Fatalf("delete tracker: %v %v", deleted, delErr)
	}
	if link, lerr := h.store.LinkByIssue(ctx, "shared", "42"); lerr != nil || link != nil {
		t.Fatalf("mapping survived DeleteAPI: %v %+v — the name-reuse opener is open", lerr, link)
	}

	// Org B re-registers the same name with the SAME name-bound secret
	// value (the audit's genuine-redelivery shape).
	if err := h.store.ReplaceAPI(ctx, orgScopeOrgB, []Def{sharedDef(t, "org-b/shared")}, "test"); err != nil {
		t.Fatal(err)
	}
	sig, raw := closedEvent(t, "reuse-1", 42, "whsec_shared")
	applied, _, err := h.plane.HandleWebhook(ctx, "shared", sig, "reuse-1", raw)
	if err != nil {
		t.Fatalf("foreign mapped event errored: %v", err)
	}
	if applied {
		t.Fatal("foreign-org mapped event applied: org A's defect must be untouchable via org B's same-named webhook")
	}
	if st := h.defectState(t); st != triage.StateNew {
		t.Fatalf("org A's defect transitioned to %q via org B's webhook — cross-tenant state write", st)
	}
	notes, outbox := foreignEffectsOnOrgA(t, h)
	if notes != 0 || outbox != 0 {
		t.Fatalf("foreign mapped event left notes=%d outbox=%d on org A's defect — want zero writes", notes, outbox)
	}
}

// TestWebhookMappedLaneSurvivingMappingStillRefusesForeignOrg — the
// gate is defense in depth for mappings that survive the opener (rows
// written before this fix, or any lane that leaves them behind): a
// live mapping under a foreign org's same-named def is not-ours.
func TestWebhookMappedLaneSurvivingMappingStillRefusesForeignOrg(t *testing.T) {
	h := newPlaneHarness(t, newGHStub())
	ctx := context.Background()
	seedOrgB(t, h)

	// Org A maps issue 42; the mapping SURVIVES (simulated pre-fix row:
	// re-created by hand the way a legacy DeleteAPI would have left it).
	t.Setenv("TESTORAMA_TRACKER_SHARED_WEBHOOK_SECRET", "whsec_shared")
	mapIssue(t, h, "shared", h.defect.ID, "p1", "42")
	if err := h.store.ReplaceAPI(ctx, orgScopeOrgB, []Def{sharedDef(t, "org-b/shared")}, "test"); err != nil {
		t.Fatal(err)
	}
	if link, lerr := h.store.LinkByIssue(ctx, "shared", "42"); lerr != nil || link == nil {
		t.Fatalf("test setup: surviving mapping missing (%v %+v)", lerr, link)
	}

	sig, raw := closedEvent(t, "survive-1", 42, "whsec_shared")
	applied, _, err := h.plane.HandleWebhook(ctx, "shared", sig, "survive-1", raw)
	if err != nil || applied {
		t.Fatalf("surviving foreign mapping applied=%v err=%v — the mapped-lane gate must refuse", applied, err)
	}
	if st := h.defectState(t); st != triage.StateNew {
		t.Fatalf("org A's defect transitioned to %q through a surviving mapping", st)
	}
	notes, outbox := foreignEffectsOnOrgA(t, h)
	if notes != 0 || outbox != 0 {
		t.Fatalf("surviving foreign mapping left notes=%d outbox=%d — want zero writes", notes, outbox)
	}
}

// TestWebhookMappedLaneOwnOrgStillApplies — the control: the mapped
// lane keeps working for the OWNING org (no over-blocking): org B's
// def drives org B's defect new → known, note + outbox land.
func TestWebhookMappedLaneOwnOrgStillApplies(t *testing.T) {
	h := newPlaneHarness(t, newGHStub())
	ctx := context.Background()
	orgBDefect := seedOrgB(t, h)

	t.Setenv("TESTORAMA_TRACKER_SHARED_WEBHOOK_SECRET", "whsec_shared")
	if err := h.store.ReplaceAPI(ctx, orgScopeOrgB, []Def{sharedDef(t, "org-b/shared")}, "test"); err != nil {
		t.Fatal(err)
	}
	mapIssue(t, h, "shared", orgBDefect, "p-b", "7")

	sig, raw := closedEvent(t, "own-1", 7, "whsec_shared")
	applied, _, err := h.plane.HandleWebhook(ctx, "shared", sig, "own-1", raw)
	if err != nil || !applied {
		t.Fatalf("own-org mapped event applied=%v err=%v — the gate must not over-block", applied, err)
	}
	var state string
	d, _, _, _, _, gerr := h.tri.GetDefect(ctx, "p-b", orgBDefect)
	if gerr != nil {
		t.Fatalf("load org B defect: %v", gerr)
	}
	state = d.State
	if state != triage.StateKnown {
		t.Fatalf("own-org defect state = %q, want %q (the state map must drive)", state, triage.StateKnown)
	}
	var notes, outbox int
	if err := h.d.Read.QueryRowContext(ctx, h.d.Rebind(
		`SELECT COUNT(*) FROM triage WHERE defect_id = ? AND note LIKE 'tracker shared:%'`), orgBDefect).Scan(&notes); err != nil || notes == 0 {
		t.Fatalf("own-org tracker note missing: %d (%v)", notes, err)
	}
	if err := h.d.Read.QueryRowContext(ctx, h.d.Rebind(
		`SELECT COUNT(*) FROM event_outbox WHERE project_id = 'p-b' AND actor = 'tracker:shared'
			AND event_type IN (?, ?)`),
		triage.EventDefectUpdated, triage.EventDefectStateChanged).Scan(&outbox); err != nil || outbox == 0 {
		t.Fatalf("own-org tracker outbox event missing: %d (%v)", outbox, err)
	}
}

// TestReplaceAPIDropsTakeTheirMappings — the opener's ReplaceAPI half:
// an all-or-nothing swap that DROPS a name releases the global PK; the
// dropped name's mappings must die in the same transaction.
func TestReplaceAPIDropsTakeTheirMappings(t *testing.T) {
	h := newPlaneHarness(t, newGHStub())
	ctx := context.Background()
	seedOrgB(t, h)

	// Root org layer holds "shared" (mapped) + a second tracker "solo"
	// (mapped) that SURVIVES the swap.
	t.Setenv("TESTORAMA_TRACKER_SOLE_SURVIVOR_WEBHOOK_SECRET", "whsec_solo")
	solo, err := ParseBodyDef(map[string]any{
		"name": "sole-survivor", "type": "github", "base_url": "https://stub.invalid", "repo": "a/solo",
		"timeout_ms": 2000, "rate_per_min": 6000,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := h.store.ReplaceAPI(ctx, "", []Def{sharedDef(t, "org-a/shared"), solo}, "test"); err != nil {
		t.Fatal(err)
	}
	mapIssue(t, h, "shared", h.defect.ID, "p1", "42")
	mapIssue(t, h, "sole-survivor", h.defect.ID, "p1", "43")

	// The swap drops "shared", keeps "sole-survivor".
	if err := h.store.ReplaceAPI(ctx, "", []Def{solo}, "test"); err != nil {
		t.Fatal(err)
	}
	if link, lerr := h.store.LinkByIssue(ctx, "shared", "42"); lerr != nil || link != nil {
		t.Fatalf("dropped name's mapping survived the swap: %v %+v", lerr, link)
	}
	if link, lerr := h.store.LinkByIssue(ctx, "sole-survivor", "43"); lerr != nil || link == nil {
		t.Fatalf("kept name's mapping died in the swap: %v %+v", lerr, link)
	}

	// And the released name cannot be armed again: re-register under a
	// foreign org, signed delivery for the old issue key, zero writes.
	t.Setenv("TESTORAMA_TRACKER_SHARED_WEBHOOK_SECRET", "whsec_shared")
	if err := h.store.ReplaceAPI(ctx, orgScopeOrgB, []Def{sharedDef(t, "org-b/shared")}, "test"); err != nil {
		t.Fatal(err)
	}
	sig, raw := closedEvent(t, "drop-1", 42, "whsec_shared")
	applied, _, werr := h.plane.HandleWebhook(ctx, "shared", sig, "drop-1", raw)
	if werr != nil || applied {
		t.Fatalf("dropped-then-reregistered name applied=%v err=%v", applied, werr)
	}
	if st := h.defectState(t); st != triage.StateNew {
		t.Fatalf("org A defect state after drop+reregister = %q, want new", st)
	}
}
