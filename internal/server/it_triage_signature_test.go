// Integration tests for the triage signature UX (openspec
// add-triage-signature-ux): transparent signatures on the defect
// payload, the message-only confidence tier through the queue API, and
// the editable pattern override end-to-end — narrow (split, no
// resurrection), broaden (absorb), clear (computed claim restored).
package server_test

import (
	"regexp"
	"strings"
	"testing"
)

const (
	sigMsgDeclined = "expected 'OK' got 'CARD_DECLINED'"
	// shape A: the checkout frame; shape B: a different surviving frame.
	traceShapeA = "AssertionError: expected 'OK' got 'CARD_DECLINED'\n    at ShopTests.checkout (shop.spec.ts:42)\n    at runTest (runner.js:100)"
	traceShapeB = "AssertionError: expected 'OK' got 'CARD_DECLINED'\n    at OtherTests.regression (other.spec.ts:9)"
)

// sigDefect fetches the defect view.
func (e *triageEnv) sigDefect(t *testing.T, id string) map[string]any {
	t.Helper()
	code, body := e.get(t, "/api/v1/projects/proj/defects/"+id, nil)
	if code != 200 {
		t.Fatalf("defect detail: %d %v", code, body)
	}
	return body["data"].(map[string]any)["defect"].(map[string]any)
}

// sigQueueOpen returns open fingerprint suggestions.
func (e *triageEnv) sigQueueOpen(t *testing.T) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, s := range e.queueSuggestions(t, "open") {
		if s["kind"] == "fingerprint" {
			out = append(out, s)
		}
	}
	return out
}

func TestTriageSignatureTransparencyAndTiersE2E(t *testing.T) {
	t.Parallel()
	e := newTriageEnv(t, nil, nil)

	// A failure lands in the queue carrying its transparent signature.
	if code, ub := e.upload(t, failedResult("a1000000-0000-0000-0000-000000000001",
		"hist-sig", "ShopTests.guest can check out", sigMsgDeclined, traceShapeA)); code != 200 {
		t.Fatalf("upload: %d %v", code, ub)
	}
	eventually(t, "signature-bearing suggestion", func() bool {
		for _, s := range e.sigQueueOpen(t) {
			if s["signature"] != nil {
				return true
			}
		}
		return false
	})
	var sugg map[string]any
	for _, s := range e.sigQueueOpen(t) {
		sugg = s
	}
	sig := sugg["signature"].(map[string]any)
	if sig["status"] != "failed" {
		t.Fatalf("signature status = %v, want failed", sig["status"])
	}
	if ms, ok := sig["message"].([]any); !ok || len(ms) != 1 || !strings.Contains(ms[0].(string), "card_declined") {
		t.Fatalf("signature message lines = %v", sig["message"])
	}

	// Confirm → the defect exposes the stored signature, the generated
	// regex pair, and the computed match source (the popover payload).
	code, cb := e.post(t, "/api/v1/projects/proj/triage/queue/"+mstr(t, sugg, "id")+"/confirm",
		map[string]any{"category": "product"}, nil)
	if code != 200 {
		t.Fatalf("confirm: %d %v", code, cb)
	}
	defectID := mstr(t, cb["data"].(map[string]any), "defectId")
	d := e.sigDefect(t, defectID)
	if d["matchSource"] != "computed" {
		t.Fatalf("matchSource = %v, want computed", d["matchSource"])
	}
	gp := d["generatedPattern"].(map[string]any)
	msgRe, err := regexp.Compile(mstr(t, gp, "message"))
	if err != nil {
		t.Fatalf("generated message pattern does not compile: %v", err)
	}
	// The generated pattern targets the halfway form (lowercased,
	// quote-stripped, whitespace-collapsed) — the contract the popover
	// documents and the override matcher applies.
	halfway := strings.Join(strings.Fields(strings.NewReplacer(
		"'", "", "\"", "", "`", "").Replace(strings.ToLower(sigMsgDeclined))), " ")
	if !msgRe.MatchString(halfway) {
		t.Fatalf("generated pattern %q must match the sample message (halfway %q)", gp["message"], halfway)
	}
	if mstr(t, gp, "trace") == "" {
		t.Fatal("generated trace pattern must be present")
	}

	// Same message, different surviving trace → MESSAGE-ONLY tier: a
	// medium-confidence suggestion linked to the defect, never an attach.
	if code, ub := e.upload(t, failedResult("a2000000-0000-0000-0000-000000000001",
		"hist-sig-b", "OtherTests.regression covers checkout", sigMsgDeclined, traceShapeB)); code != 200 {
		t.Fatalf("upload shape B: %d %v", code, ub)
	}
	eventually(t, "medium-confidence suggestion", func() bool {
		for _, s := range e.sigQueueOpen(t) {
			if s["confidence"] == "medium" && s["defectId"] == defectID {
				return true
			}
		}
		return false
	})
	if n := mnum(t, e.sigDefect(t, defectID), "occurrences"); n != 1 {
		t.Fatalf("message tier must never auto-attach: occurrences = %v, want 1", n)
	}

	// One-click merge: confirm the suggestion → attached to the defect.
	var tier2 map[string]any
	for _, s := range e.sigQueueOpen(t) {
		if s["confidence"] == "medium" {
			tier2 = s
		}
	}
	code, mb := e.post(t, "/api/v1/projects/proj/triage/queue/"+mstr(t, tier2, "id")+"/confirm", map[string]any{}, nil)
	if code != 200 || mstr(t, mb["data"].(map[string]any), "defectId") != defectID {
		t.Fatalf("one-click merge: %d %v", code, mb)
	}
	eventually(t, "merged occurrence attached", func() bool {
		return mnum(t, e.sigDefect(t, defectID), "occurrences") == 2
	})
}

func TestTriagePatternOverrideOwnershipE2E(t *testing.T) {
	t.Parallel()
	e := newTriageEnv(t, nil, nil)

	// Build the defect (shape A) and merge shape B in via the message tier.
	if code, ub := e.upload(t, failedResult("b1000000-0000-0000-0000-000000000001",
		"hist-own", "ShopTests.guest can check out", sigMsgDeclined, traceShapeA)); code != 200 {
		t.Fatalf("upload A: %d %v", code, ub)
	}
	eventually(t, "suggestion opens", func() bool { return len(e.sigQueueOpen(t)) == 1 })
	sugg := e.sigQueueOpen(t)[0]
	code, cb := e.post(t, "/api/v1/projects/proj/triage/queue/"+mstr(t, sugg, "id")+"/confirm", map[string]any{}, nil)
	if code != 200 {
		t.Fatalf("confirm: %d %v", code, cb)
	}
	defectID := mstr(t, cb["data"].(map[string]any), "defectId")
	if code, ub := e.upload(t, failedResult("b2000000-0000-0000-0000-000000000001",
		"hist-own-b", "OtherTests.regression covers checkout", sigMsgDeclined, traceShapeB)); code != 200 {
		t.Fatalf("upload B: %d %v", code, ub)
	}
	eventually(t, "medium suggestion", func() bool {
		for _, s := range e.sigQueueOpen(t) {
			if s["confidence"] == "medium" {
				return true
			}
		}
		return false
	})
	for _, s := range e.sigQueueOpen(t) {
		if s["confidence"] == "medium" {
			if code, mb := e.post(t, "/api/v1/projects/proj/triage/queue/"+mstr(t, s, "id")+"/confirm", map[string]any{}, nil); code != 200 {
				t.Fatalf("merge B: %d %v", code, mb)
			}
		}
	}
	eventually(t, "both shapes on the defect", func() bool {
		return mnum(t, e.sigDefect(t, defectID), "occurrences") == 2
	})

	// Validation: both-empty and non-compiling overrides are 400s.
	if code, eb := e.put(t, "/api/v1/projects/proj/defects/"+defectID+"/pattern",
		map[string]any{}); code != 400 {
		t.Fatalf("both-empty override: %d %v", code, eb)
	}
	if code, eb := e.put(t, "/api/v1/projects/proj/defects/"+defectID+"/pattern",
		map[string]any{"message": "boom("}); code != 400 {
		t.Fatalf("bad regex: %d %v", code, eb)
	}

	// NARROW: trace regex claims only shape A → shape B's occurrence
	// splits off, re-enters triage as a fresh (plain) suggestion.
	code, pb := e.put(t, "/api/v1/projects/proj/defects/"+defectID+"/pattern", map[string]any{
		"message": `(?i)expected\s+ok\s+got\s+card_declined`,
		"trace":   `(?i)at\s+shoptests\.checkout`,
	})
	if code != 200 {
		t.Fatalf("save override: %d %v", code, pb)
	}
	pd := pb["data"].(map[string]any)
	if mnum(t, pd, "detached") != 1 {
		t.Fatalf("narrowed override must split 1 occurrence: %v", pd)
	}
	d := pd["defect"].(map[string]any)
	if d["matchSource"] != "override" || d["patternOverride"] == nil {
		t.Fatalf("defect must record the override: %v", d)
	}
	eventually(t, "split occurrence re-enters triage", func() bool {
		for _, s := range e.sigQueueOpen(t) {
			if s["defectId"] == nil && strings.Contains(mstr(t, s, "sampleTrace"), "regression") {
				return true
			}
		}
		return false
	})
	if n := mnum(t, e.sigDefect(t, defectID), "occurrences"); n != 1 {
		t.Fatalf("post-split occurrences = %v, want 1", n)
	}

	// NO RESURRECTION: a fresh shape-B failure (same case) aggregates the
	// suggestion, never re-attaches to the overridden defect.
	if code, ub := e.upload(t, failedResult("b3000000-0000-0000-0000-000000000001",
		"hist-own-b", "OtherTests.regression covers checkout", sigMsgDeclined, traceShapeB)); code != 200 {
		t.Fatalf("upload B2: %d %v", code, ub)
	}
	eventually(t, "abandoned shape aggregates", func() bool {
		for _, s := range e.sigQueueOpen(t) {
			if strings.Contains(mstr(t, s, "sampleTrace"), "regression") && mnum(t, s, "occurrences") == 2 {
				return true
			}
		}
		return false
	})
	if n := mnum(t, e.sigDefect(t, defectID), "occurrences"); n != 1 {
		t.Fatalf("resurrection! abandoned shape re-attached: occurrences = %v, want 1", n)
	}

	// The override still claims its own shape.
	if code, ub := e.upload(t, failedResult("b4000000-0000-0000-0000-000000000001",
		"hist-own", "ShopTests.guest can check out", sigMsgDeclined, traceShapeA)); code != 200 {
		t.Fatalf("upload A2: %d %v", code, ub)
	}
	eventually(t, "override attaches its shape", func() bool {
		return mnum(t, e.sigDefect(t, defectID), "occurrences") == 2
	})

	// BROADEN: message-only override absorbs the open suggestion and
	// future would-be suggestions without duplicates — and the save
	// REPORTS the absorption (nobody human-resolved that suggestion).
	// THE ABSORB-ATTACH FIX (design A9): the absorbed suggestion's
	// current-run result lands on the defect NOW (attachTx + linkCaseTx,
	// the confirm-merge path) — the Queue drains AND the Runs tab grows.
	code, pb = e.put(t, "/api/v1/projects/proj/defects/"+defectID+"/pattern", map[string]any{
		"message": `(?i)expected\s+ok\s+got\s+card_declined`,
	})
	if code != 200 {
		t.Fatalf("broaden: %d %v", code, pb)
	}
	if pd := pb["data"].(map[string]any); mnum(t, pd, "detached") != 0 || mnum(t, pd, "absorbed") != 1 || mnum(t, pd, "attached") != 1 {
		t.Fatalf("broaden must detach 0, absorb 1 and ATTACH its result (the fix): %v", pd)
	}
	// THE NO-BACKFILL LAW (web-ui-defects: the rescan on save is RETIRED —
	// the owner's ruling of 2026-11-24, "usually no backfill on pattern
	// change" — in favor of an opt-in long-running backfill; openspec
	// fix-server-red-set-2, R6b): the save reports retriageStarted false,
	// and the defect's count once the queue is empty is the SYNCHRONOUS
	// absorb-attach's — 3 = A + B's merge + the absorbed suggestion's
	// current-run result. Nothing else lands: the abandoned-shape failure
	// that only aggregated a suggestion is defect-less and STAYS so until
	// an explicit backfill claims it (the leg this test used to wait for
	// was the retired expectation).
	if pd := pb["data"].(map[string]any); pd["retriageStarted"] != false {
		t.Fatalf("broaden must report retriageStarted false (the no-backfill law, web-ui-defects): %v", pd)
	}
	eventually(t, "open suggestion absorbed", func() bool {
		return len(e.sigQueueOpen(t)) == 0
	})
	eventually(t, "the absorbed suggestion's result on the defect, and nothing more", func() bool {
		return mnum(t, e.sigDefect(t, defectID), "occurrences") == 3
	})
	if code, ub := e.upload(t, failedResult("b5000000-0000-0000-0000-000000000001",
		"hist-own-d", "OtherTests.regression covers checkout", sigMsgDeclined, traceShapeB)); code != 200 {
		t.Fatalf("upload B3: %d %v", code, ub)
	}
	// 4 = A + B's merge + the absorbed suggestion's attach + B3 (one less
	// than the retired pass promised: the no-backfill law of 2026-11-24).
	eventually(t, "broadened override absorbs future failures", func() bool {
		return mnum(t, e.sigDefect(t, defectID), "occurrences") == 4
	})
	if got := len(e.sigQueueOpen(t)); got != 0 {
		t.Fatalf("absorbed shape must not duplicate queue entries: %d open", got)
	}

	// CLEAR: computed fingerprint matching returns.
	code, db := e.del(t, "/api/v1/projects/proj/defects/"+defectID+"/pattern")
	if code != 200 {
		t.Fatalf("clear override: %d %v", code, db)
	}
	if d := e.sigDefect(t, defectID); d["matchSource"] != "computed" || d["patternOverride"] != nil {
		t.Fatalf("cleared defect must be computed: %v", d)
	}
	// The clear is a narrowing to the computed shape A: the two shape-B
	// rows the override held (the absorbed suggestion's attach and B3)
	// SPLIT back into one open suggestion linked to the defect, and only
	// the override tier's own-shape claims stay — 2 = A + A2.
	eventually(t, "the clear splits the shape-B rows back into triage", func() bool {
		return mnum(t, e.sigDefect(t, defectID), "occurrences") == 2
	})
	if code, ub := e.upload(t, failedResult("b6000000-0000-0000-0000-000000000001",
		"hist-own", "ShopTests.guest can check out", sigMsgDeclined, traceShapeA)); code != 200 {
		t.Fatalf("upload A3: %d %v", code, ub)
	}
	eventually(t, "computed fingerprint claims again", func() bool {
		// 3 = A + A2 (override tier) + A3's computed-fingerprint claim.
		// The Queue-only abandoned-shape failure is NOT among them (the
		// no-backfill law, the owner's ruling of 2026-11-24), and neither
		// are the split shape-B rows (they wait in the queue).
		return mnum(t, e.sigDefect(t, defectID), "occurrences") == 3
	})
	// Clear is rejecting when nothing is overridden.
	if code, eb := e.del(t, "/api/v1/projects/proj/defects/"+defectID+"/pattern"); code != 409 {
		t.Fatalf("second clear must conflict: %d %v", code, eb)
	}
}
