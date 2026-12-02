package triage

// detector_fixround_test.go — the fix round's law tests (the opus code
// review's must-fixes): the heal counting only sync types (a plugin
// row must never mask a missing message fact), the message-claim
// seeding pass's legacy order proof (known > new > fixed > verified,
// then age; insert-if-absent; the inactive-holder takeover), the
// suggest-claim surfaces (hidden from the Signature tab, the remove
// verb's 409), and the override ruling (design call (a): override
// defects hold no message claims — born-override attaches skip them,
// the flip releases them).

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/ingest"
)

// TestHealCountsOnlySyncTypes — MUST-FIX 2: a pre-change result
// carrying the four builtin rows PLUS a plugin row counts FOUR against
// the sync set (five expected) — the missing message fact heals; the
// plugin row is never touched (facts are frozen).
func TestHealCountsOnlySyncTypes(t *testing.T) {
	e := newTypedEnv(t)
	ctx := context.Background()

	e.seedResultFull(t, "ph1", "c1", "failed", "boom heal", "at H.Code.first (h.ts:1)")
	e.poll(t)
	cfg := DefaultSettings().Fingerprint
	mk := MessageKey(cfg, "failed", "boom heal")
	now := time.Now().UnixMilli()
	// the pre-change shape: no message row, one plugin row — the row
	// TOTAL equals the sync count (5), the trap the old probe fell into
	if _, err := e.d.Write.ExecContext(ctx,
		`DELETE FROM result_fingerprints WHERE result_id = 'ph1' AND fp_type = 'message'`); err != nil {
		t.Fatal(err)
	}
	if _, err := e.d.Write.ExecContext(ctx,
		`INSERT INTO result_fingerprints (result_id, org_id, project_id, fp_type, hash, created_at)
		 VALUES ('ph1', 'org_00000000000000000000000001', 'p1', 'plugin:mask-row', 'deadbeef', ?)`, now); err != nil {
		t.Fatal(err)
	}

	// the consumer's heal (SeedFingerprintsIfMissing) completes the
	// message fact THROUGH the plugin row
	if err := e.svc.SeedFingerprintsIfMissing(ctx, FactSeedInput{
		ProjectID: "p1", ResultID: "ph1", Status: "failed",
		Message: "boom heal", Trace: "at H.Code.first (h.ts:1)", StableKey: "sk-c1",
	}); err != nil {
		t.Fatal(err)
	}
	facts := e.factsOf(t, "ph1")
	if facts[FPTypeMessage] != mk {
		t.Fatalf("the heal must complete the message fact through the plugin row: %q, want the m1 hash", facts[FPTypeMessage])
	}
	if facts["plugin:mask-row"] != "deadbeef" {
		t.Fatalf("the heal must never touch the plugin row (facts are frozen), got %q", facts["plugin:mask-row"])
	}

	// pass A of the admin backfill: the SAME shape on another result
	e.seedResultFull(t, "ph2", "c2", "failed", "boom heal", "at H.Code.first (h.ts:1)")
	e.poll(t)
	if _, err := e.d.Write.ExecContext(ctx,
		`DELETE FROM result_fingerprints WHERE result_id = 'ph2' AND fp_type = 'message'`); err != nil {
		t.Fatal(err)
	}
	if _, err := e.d.Write.ExecContext(ctx,
		`INSERT INTO result_fingerprints (result_id, org_id, project_id, fp_type, hash, created_at)
		 VALUES ('ph2', 'org_00000000000000000000000001', 'p1', 'plugin:mask-row', 'deadbeef', ?)`, now); err != nil {
		t.Fatal(err)
	}
	rep, err := e.svc.BackfillFingerprints(ctx, "p1", 10)
	if err != nil {
		t.Fatal(err)
	}
	if rep.FactsSeeded == 0 {
		t.Fatal("pass A must heal the plugin-masked message fact")
	}
	if got := e.factsOf(t, "ph2")[FPTypeMessage]; got != mk {
		t.Fatalf("pass A must complete the message fact, got %q", got)
	}
}

// TestMessageClaimSeedingOrder — MUST-FIX 3's day-one agreement: the
// seeding pass writes the message claim in the LEGACY probe's order —
// state rank (known beats new regardless of age), then age —
// insert-if-absent, and takes over only when the existing holder is
// inactive.
func TestMessageClaimSeedingOrder(t *testing.T) {
	e := newTypedEnv(t)
	ctx := context.Background()

	msg := "boom seeding order"
	traceA := "at Ord.Code.first (o.ts:1)\nat Ord.Code.second (o.ts:2)"
	traceB := "at Ord.Code.first (o.ts:1)\nat Ord.Elsewhere (e.ts:9)"
	e.seedResultFull(t, "so1", "sc1", "failed", msg, traceA)
	e.seedResultFull(t, "so2", "sc2", "failed", msg, traceB)
	e.poll(t)
	items, _, err := e.svc.ListSuggestions(ctx, "p1", "open", "fingerprint", "", 10, 0)
	if err != nil || len(items) != 2 {
		t.Fatalf("two plain suggestions, got %d (%v)", len(items), err)
	}
	var first, second *Suggestion
	for i := range items {
		switch items[i].ResultID {
		case "so1":
			first = &items[i]
		case "so2":
			second = &items[i]
		}
	}
	dA, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", first.ID, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	dB, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", second.ID, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	// the confirms kick the async members-pass lane: converge it before
	// writing again (the house awaitRetriage pattern — the lane's chunk
	// transactions must never race this test's writes under load)
	awaitRetriage(t, e.svc, dA.DefectID)
	awaitRetriage(t, e.svc, dB.DefectID)
	cfg := DefaultSettings().Fingerprint
	mk := MessageKey(cfg, "failed", msg)
	// the live world already claimed on mint: the first CONFIRM holds it
	// (dA). Craft the legacy-order trap: make dB NEW but OLDER — the
	// legacy probe prefers the KNOWN defect (dA) whatever the ages.
	if _, err := e.d.Write.ExecContext(ctx,
		`UPDATE defects SET state = 'new', created_at = created_at - 60000 WHERE id = ?`, dB.DefectID); err != nil {
		t.Fatal(err)
	}
	// drop the live claim: the SEEDING pass must now pick dA (rank
	// before age — exactly the legacy column probe's answer)
	if _, err := e.d.Write.ExecContext(ctx,
		`DELETE FROM defect_fingerprint_aliases WHERE project_id = 'p1' AND fp_type = 'message'`); err != nil {
		t.Fatal(err)
	}
	rep, err := e.svc.BackfillFingerprints(ctx, "p1", 10)
	if err != nil {
		t.Fatal(err)
	}
	if rep.MessageClaims == 0 {
		t.Fatal("the seeding pass must write the message claim")
	}
	if owner := e.messageClaimOwner(t, mk); owner != dA.DefectID {
		t.Fatalf("the seeding order must follow the legacy probe (known beats older-new): owner %s, want %s", owner, dA.DefectID)
	}
	// insert-if-absent: a re-run never takes a claim off an ACTIVE holder
	rep2, err := e.svc.BackfillFingerprints(ctx, "p1", 10)
	if err != nil {
		t.Fatal(err)
	}
	if owner := e.messageClaimOwner(t, mk); owner != dA.DefectID {
		t.Fatalf("the re-run must keep the active holder, got %s", owner)
	}
	if rep2.MessageClaims != 0 {
		t.Fatalf("a converged world re-seeds nothing, got %d", rep2.MessageClaims)
	}
	// THE INACTIVE-HOLDER TAKEOVER (design call (b)): void the holder,
	// re-run — the claim migrates to the next defect of the message
	if _, err := e.d.Write.ExecContext(ctx,
		`UPDATE defects SET state = 'invalid' WHERE id = ?`, dA.DefectID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.BackfillFingerprints(ctx, "p1", 10); err != nil {
		t.Fatal(err)
	}
	if owner := e.messageClaimOwner(t, mk); owner != dB.DefectID {
		t.Fatalf("an inactive holder's claim must migrate to the successor, got %s", owner)
	}
}

// messageClaimOwner answers the (message, key) claim's defect ("" none).
func (e *typedEnv) messageClaimOwner(t *testing.T, mk string) string {
	t.Helper()
	var owner string
	_ = e.d.Read.QueryRowContext(context.Background(),
		`SELECT defect_id FROM defect_fingerprint_aliases WHERE project_id = 'p1' AND fp_type = 'message' AND fingerprint = ?`, mk).Scan(&owner)
	return owner
}

// TestSuggestClaimsHiddenAndRemoveRefused — MUST-FIX 1: the Signature
// tab never lists a suggest-role claim, and the remove verb answers a
// 409 for one (the split would detach the whole defect and re-attach
// it: invisible churn).
func TestSuggestClaimsHiddenAndRemoveRefused(t *testing.T) {
	e := newTypedEnv(t)
	ctx := context.Background()

	e.seedResultFull(t, "sr1", "c1", "failed", "boom surfaces", "at Sr.Code.first (s.ts:1)")
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	out, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	awaitRetriage(t, e.svc, out.DefectID) // converge the kicked members pass first
	// the defect HOLDS a message claim (the mint attach wrote it)…
	cfg := DefaultSettings().Fingerprint
	mk := MessageKey(cfg, "failed", "boom surfaces")
	if owner := e.messageClaimOwner(t, mk); owner != out.DefectID {
		t.Fatalf("harness: the mint must claim the message shape, got %q", owner)
	}
	// …but the Signature tab never LISTS it
	claims, err := e.svc.ListFingerprintClaims(ctx, "p1", out.DefectID)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range claims {
		if c.FpType == FPTypeMessage {
			t.Fatalf("a suggest-role claim must never surface in the Signature tab: %+v", c)
		}
	}
	if len(claims) == 0 {
		t.Fatal("harness: the primary claims must still list")
	}
	// the remove verb refuses with a 409 naming the shape
	_, err = e.svc.RemoveFingerprintClaim(ctx, "human", "p1", out.DefectID, FPTypeMessage, mk, "")
	var apiErr *ingest.APIError
	if !errors.As(err, &apiErr) || apiErr.Status != 409 {
		t.Fatalf("removing a suggest-only claim must 409, got %v", err)
	}
	if !strings.Contains(apiErr.Message, "suggest-only") {
		t.Fatalf("the 409 must name the shape honestly, got %q", apiErr.Message)
	}
	// and the refusal changed nothing
	if owner := e.messageClaimOwner(t, mk); owner != out.DefectID {
		t.Fatal("the refused remove must leave the claim in place")
	}
}

// TestOverrideDefectsHoldNoMessageClaims — the design call (a): an
// override defect never GAINS a message claim (born-override attaches
// skip it) and a pattern save on a computed defect RELEASES its
// message claim.
func TestOverrideDefectsHoldNoMessageClaims(t *testing.T) {
	e := newTypedEnv(t)
	ctx := context.Background()

	msg := "boom override ruling"
	traceA := "at Ov.Code.first (o.ts:1)\nat Ov.Code.second (o.ts:2)"
	traceB := "at Ov.Code.first (o.ts:1)\nat Ov.Elsewhere (e.ts:9)"
	cfg := DefaultSettings().Fingerprint
	mk := MessageKey(cfg, "failed", msg)

	// a born-override defect (confirm WITH a pattern): its attach claims
	// the primary shapes but never the message
	e.seedResultFull(t, "ov1", "c1", "failed", msg, traceA)
	e.poll(t)
	sgA := e.openFingerprintSuggestion(t)
	outA, err := e.svc.ConfirmSuggestionWithPattern(ctx, "human", "p1", sgA.ID, "", "", "",
		`boom override ruling`, `ov\.code\.second`)
	if err != nil {
		t.Fatal(err)
	}
	if outA.Defect.MatchSource != MatchOverride {
		t.Fatalf("harness: the defect must be born override, got %s", outA.Defect.MatchSource)
	}
	if owner := e.messageClaimOwner(t, mk); owner == outA.DefectID {
		t.Fatal("a born-override defect must never gain a message claim")
	}
	if claims := e.claimsOf(t, "p1", outA.DefectID); len(claims) == 0 {
		t.Fatal("harness: the primary shapes must still claim on the override defect")
	}
	awaitRetriage(t, e.svc, outA.DefectID) // converge the kicked members pass first

	// a computed defect of the same message: its mint claims the message,
	// and a pattern save RELEASES it (the pattern is the newer statement)
	e.seedResultFull(t, "ov2", "c2", "failed", msg, traceB)
	e.poll(t)
	sgB := e.openFingerprintSuggestion(t)
	outB, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sgB.ID, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	awaitRetriage(t, e.svc, outB.DefectID) // converge before the pattern save (the lane must not race it)
	if owner := e.messageClaimOwner(t, mk); owner != outB.DefectID {
		t.Fatalf("harness: the computed mint must claim the message, got %q", owner)
	}
	if _, err := e.svc.SavePatternOverride(ctx, "human", "p1", outB.DefectID, msg, `ov\.elsewhere`, ""); err != nil {
		t.Fatal(err)
	}
	if owner := e.messageClaimOwner(t, mk); owner != "" {
		t.Fatalf("the pattern save must release the message claim, still held by %s", owner)
	}
}
