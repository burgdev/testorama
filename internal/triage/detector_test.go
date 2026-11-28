package triage

// detector_test.go — the detector platform's slice-1 law tests
// (openspec add-detector-interface): the registry's placement answers
// (the vocabulary law — IsAsyncType, never a prefix check), the full
// type-name vocabulary (plugin: | js:g|s|p.<slug>), the two builtins'
// Detect byte-parity with the historical formulas (the domain-tag law),
// the suggest-role claim law (first claimant wins — the message tier's
// registry point read answers the oldest defect of the message), and
// the async-primary stamp law carried to the js: names.

import (
	"context"
	"encoding/json"
	"testing"
)

// TestDetectorRegistryPlacement — THE VOCABULARY LAW: placement is the
// registry's answer. The registered sync types (the four windows +
// the message identity, "" reading as the historical top) are sync;
// every async-family name (plugin: | js:g|s|p.<slug>, registered or
// not — host-forced) and every unknown spelling is async, never
// trusted onto the sync paths.
func TestDetectorRegistryPlacement(t *testing.T) {
	reg := NewDetectorRegistry(
		NewFingerprintDetector(DefaultSettings().Fingerprint),
		NewMessageDetector(DefaultSettings().Fingerprint),
	)
	for _, sync := range []string{"", FPTypeTop, FPTypeBottom, FPTypeCaseTop, FPTypeCaseBottom, FPTypeMessage} {
		if !reg.IsSyncType(sync) {
			t.Fatalf("IsSyncType(%q) = false, want true (the registered sync placement)", sync)
		}
		if reg.IsAsyncType(sync) {
			t.Fatalf("IsAsyncType(%q) = true, want false", sync)
		}
	}
	for _, async := range []string{
		"plugin:failing-file", "js:g.global-rule", "js:s.space-rule", "js:p.proj-rule",
		"not-a-type", "top-ish", "message2",
	} {
		if reg.IsAsyncType(async) {
			continue // the law: never sync
		}
		t.Fatalf("IsAsyncType(%q) = false, want true (async family or unknown — never a sync path)", async)
	}
	// the nil registry (hand-built contexts) reads the compiled-in
	// builtin placement table — the builtins are part of the binary.
	var nilReg *DetectorRegistry
	if !nilReg.IsSyncType(FPTypeMessage) || !nilReg.IsSyncType(FPTypeTop) {
		t.Fatal("the nil registry must answer the compiled-in builtin placements")
	}
	if nilReg.IsSyncType("plugin:x") {
		t.Fatal("the nil registry must never answer an async name sync")
	}
}

// TestDetectorSelectorVocabulary — AsyncSelection answers the
// SELECTOR question ("", auto and every concrete builtin type are not
// async selections; a concrete async spelling is), and
// ValidFingerprintType accepts the full vocabulary while the
// suggest-only message type stays OUT of the selector vocabulary.
func TestDetectorSelectorVocabulary(t *testing.T) {
	reg := NewDetectorRegistry(
		NewFingerprintDetector(DefaultSettings().Fingerprint),
		NewMessageDetector(DefaultSettings().Fingerprint),
	)
	for _, sel := range []string{"", FPTypeAuto, FPTypeTop, FPTypeBottom, FPTypeCaseTop, FPTypeCaseBottom, FPTypeMessage} {
		if reg.AsyncSelection(sel) {
			t.Fatalf("AsyncSelection(%q) = true, want false (a builtin selector value, never an async type)", sel)
		}
	}
	for _, sel := range []string{"plugin:failing-file", "js:p.proj-rule"} {
		if !reg.AsyncSelection(sel) {
			t.Fatalf("AsyncSelection(%q) = false, want true", sel)
		}
	}
	valid := []string{FPTypeAuto, FPTypeTop, FPTypeBottom, FPTypeCaseTop, FPTypeCaseBottom,
		"plugin:failing-file", "plugin:a", "js:g.rule", "js:s.rule", "js:p.rule-2"}
	for _, v := range valid {
		if !ValidFingerprintType(v) {
			t.Fatalf("ValidFingerprintType(%q) = false, want true (the full vocabulary)", v)
		}
	}
	invalid := []string{"", FPTypeMessage, "message-ish", "js:x.rule", "js:g.Upper", "js:g.a.b",
		"plugin:a.b", "js:rule", "plugin:"}
	for _, v := range invalid {
		if ValidFingerprintType(v) {
			t.Fatalf("ValidFingerprintType(%q) = true, want false", v)
		}
	}
	// the async-family name shape (validity, not placement)
	for _, v := range []string{"plugin:failing-file", "js:g.rule", "js:s.rule", "js:p.rule"} {
		if !IsAsyncTypeName(v) {
			t.Fatalf("IsAsyncTypeName(%q) = false, want true", v)
		}
	}
	for _, v := range []string{"top", FPTypeMessage, "auto", "js:x.rule", "js:g.a.b", "plugin:"} {
		if IsAsyncTypeName(v) {
			t.Fatalf("IsAsyncTypeName(%q) = true, want false", v)
		}
	}
}

// TestDetectorRegistrationCollisions — one owner per identity family:
// a duplicate detector id or type name is an honest error.
func TestDetectorRegistrationCollisions(t *testing.T) {
	cfg := DefaultSettings().Fingerprint
	reg := NewDetectorRegistry(NewFingerprintDetector(cfg))
	if err := reg.Register(NewFingerprintDetector(cfg)); err == nil {
		t.Fatal("a duplicate detector id must error")
	}
	if err := reg.Register(&stubDetector{id: "other", types: []DetectorType{{Name: FPTypeTop, Role: RolePrimary}}}); err == nil {
		t.Fatal("a duplicate type name must error")
	}
	if err := reg.Register(nil); err == nil {
		t.Fatal("a nil detector must error")
	}
	if len(reg.Detectors()) != 1 {
		t.Fatalf("failed registrations must not land, got %d detectors", len(reg.Detectors()))
	}
}

// stubDetector is a minimal registration-collision probe.
type stubDetector struct {
	id    string
	types []DetectorType
}

func (d *stubDetector) ID() string                    { return d.id }
func (d *stubDetector) Placement() DetectorPlacement  { return PlacementSync }
func (d *stubDetector) Types() []DetectorType         { return d.types }
func (d *stubDetector) Needs() []DetectorNeed         { return nil }
func (d *stubDetector) ConfigSchema() json.RawMessage { return nil }
func (d *stubDetector) Detect(context.Context, []FingerprintRequest, json.RawMessage) ([]ResultTypedFingerprints, error) {
	return nil, nil
}

// TestBuiltinDetectorsDetectParity — THE DOMAIN-TAG LAW: the two
// builtins' Detect answers are the historical formulas BYTE-FOR-BYTE
// (gen-0's tag is the legacy tag; the migration changes who answers,
// never what the hashes are — the equivalence oracle's gate).
func TestBuiltinDetectorsDetectParity(t *testing.T) {
	cfg := DefaultSettings().Fingerprint
	fp := NewFingerprintDetector(cfg)
	msg := NewMessageDetector(cfg)

	// the interface's own shape: ids, placements, types metadata
	if fp.ID() != DetectorIDFingerprint || fp.Placement() != PlacementSync {
		t.Fatalf("fingerprint detector: id=%s placement=%s", fp.ID(), fp.Placement())
	}
	if msg.ID() != DetectorIDMessage || msg.Placement() != PlacementSync {
		t.Fatalf("message detector: id=%s placement=%s", msg.ID(), msg.Placement())
	}
	if ts := msg.Types(); len(ts) != 1 || ts[0].Name != FPTypeMessage ||
		ts[0].Role != RoleSuggest || ts[0].Confidence != ConfidenceMedium || ts[0].Strictness != StrictnessMessage {
		t.Fatalf("the message type must declare suggest/medium/message, got %+v", ts)
	}
	for _, tt := range fp.Types() {
		if tt.Role != RolePrimary || tt.Confidence != ConfidenceHigh {
			t.Fatalf("the fingerprint types must declare primary/high, got %+v", tt)
		}
	}
	// Needs: the message detector never reads the trace or the case key
	msgNeeds := map[DetectorNeed]bool{}
	for _, n := range msg.Needs() {
		msgNeeds[n] = true
	}
	if msgNeeds[NeedTrace] || msgNeeds[NeedStableKey] {
		t.Fatalf("the message formula reads status+message only, got %v", msg.Needs())
	}

	batch := []FingerprintRequest{
		{ResultID: "r1", Status: "failed", Message: "boom one", Trace: "at A.first (a.ts:1)\nat A.second (a.ts:2)", StableKey: "sk-1"},
		{ResultID: "r2", Status: "broken", Message: "conn refused\nafter 3ms", Trace: "at B.root (b.ts:9)", StableKey: "sk-2"},
	}
	fpAns, err := fp.Detect(context.Background(), batch, nil)
	if err != nil {
		t.Fatal(err)
	}
	msgAns, err := msg.Detect(context.Background(), batch, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(fpAns) != 2 || len(msgAns) != 2 {
		t.Fatalf("one answer per request: fp=%d msg=%d", len(fpAns), len(msgAns))
	}
	for i, r := range batch {
		want := TypedFingerprints(cfg, r.StableKey, r.Status, r.Message, r.Trace)
		got := fpAns[i]
		if got.ResultID != r.ResultID {
			t.Fatalf("answer %d rides result %s, want %s", i, got.ResultID, r.ResultID)
		}
		if len(got.Facts) != len(want) {
			t.Fatalf("result %s: %d facts, want %d", r.ResultID, len(got.Facts), len(want))
		}
		for j, f := range want {
			if got.Facts[j] != f {
				t.Fatalf("result %s fact %d = %+v, want the historical %+v", r.ResultID, j, got.Facts[j], f)
			}
		}
		if mh := msgAns[i].Facts; len(mh) != 1 || mh[0].Type != FPTypeMessage || mh[0].Hash != MessageKey(cfg, r.Status, r.Message) {
			t.Fatalf("result %s: message fact %+v, want the historical m1 hash", r.ResultID, mh)
		}
	}
}

// TestMessageDetectorSuggestRoleClaims — THE SUGGEST-ROLE CLAIM LAW +
// the registry point read: two defects sharing one message identity —
// the FIRST minted holds the (message, key) claim forever (a suggest
// claim is a routing hint, never stolen), the message tier's candidate
// is that oldest defect (the legacy oldest-first answer, now through
// the registry), and the read survives the legacy column's absence.
func TestMessageDetectorSuggestRoleClaims(t *testing.T) {
	e := newTypedEnv(t)
	ctx := context.Background()

	msg := "boom shared identity"
	traceA := "at Share.Code.first (a.ts:1)\nat Share.Code.second (a.ts:2)"
	traceB := "at Other.Code.first (b.ts:1)\nat Other.Code.second (b.ts:2)"
	traceC := "at Third.Code.first (c.ts:1)\nat Third.Code.second (c.ts:2)"
	traceD := "at Fourth.Code.first (d.ts:1)\nat Fourth.Code.second (d.ts:2)"
	traceE := "at Fifth.Code.first (e.ts:1)\nat Fifth.Code.second (e.ts:2)"

	// two PLAIN misses of the same message (no defect exists yet: no
	// candidate), confirmed in mint order keyed by their seed result —
	// D1 is whichever defect confirmed FIRST and claims the message
	// shape FIRST (never trust list ordering: identify by ResultID).
	e.seedResultFull(t, "m1", "mc1", "failed", msg, traceA)
	e.seedResultFull(t, "m2", "mc2", "failed", msg, traceB)
	e.poll(t)
	items, _, err := e.svc.ListSuggestions(ctx, "p1", "open", "fingerprint", "", 10, 0)
	if err != nil || len(items) != 2 {
		t.Fatalf("two plain-miss suggestions, got %d (%v)", len(items), err)
	}
	var first, second *Suggestion
	for i := range items {
		switch items[i].ResultID {
		case "m1":
			first = &items[i]
		case "m2":
			second = &items[i]
		}
	}
	if first == nil || second == nil {
		t.Fatalf("the two rows must ride their seed results, got %+v", items)
	}
	d1, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", first.ID, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	d2, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", second.ID, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	// the confirms kick the async members-pass lane: converge it before
	// the assertions (the lane's writes must never race the reads)
	awaitRetriage(t, e.svc, d1.DefectID)
	awaitRetriage(t, e.svc, d2.DefectID)
	// D1 owns traceA's shape, D2 traceB's — the fixture's ownership map
	if got := e.resultDefect(t, "m1"); got != d1.DefectID {
		t.Fatalf("m1 must attach to D1, got %s", got)
	}
	if got := e.resultDefect(t, "m2"); got != d2.DefectID {
		t.Fatalf("m2 must attach to D2, got %s", got)
	}
	claims1 := e.claimsOf(t, "p1", d1.DefectID)
	if claims1[FPTypeMessage] == "" {
		t.Fatal("D1's mint attach must claim the message shape")
	}
	// the suggest-role law: D2's later member gain does NOT steal it
	if got := e.claimsOf(t, "p1", d2.DefectID)[FPTypeMessage]; got != "" {
		t.Fatalf("a suggest-role claim must never be stolen, D2 carries %s", got)
	}

	// a THIRD shape of the same message: the message tier's registry
	// point read answers D1 — the first-confirmed defect of the message.
	e.seedResultFull(t, "m3", "mc3", "failed", msg, traceC)
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if sg == nil {
		t.Fatal("the third shape must mint a message-tier suggestion")
	}
	if sg.Confidence != ConfidenceMedium || sg.DefectID != d1.DefectID {
		t.Fatalf("message tier must suggest D1 %s at medium, got defect=%q confidence=%q",
			d1.DefectID, sg.DefectID, sg.Confidence)
	}

	// the read is the CLAIM, not the legacy column: blank D1's
	// message_key and the tier still answers it.
	if _, err := e.d.Write.ExecContext(ctx,
		`UPDATE defects SET message_key = '' WHERE id = ?`, d1.DefectID); err != nil {
		t.Fatal(err)
	}
	e.seedResultFull(t, "m4", "mc4", "failed", msg, traceD)
	e.poll(t)
	sg = e.openFingerprintSuggestion(t)
	if sg == nil || sg.DefectID != d1.DefectID {
		t.Fatalf("the registry claim must answer without the column, got %+v", sg)
	}

	// a member attach to D2 (its own top shape recurs) re-claims nothing
	e.seedResultFull(t, "m5", "mc2", "failed", msg, traceB)
	e.poll(t)
	if got := e.resultDefect(t, "m5"); got != d2.DefectID {
		t.Fatalf("D2's shape must attach to D2, got %s", got)
	}
	if got := e.claimsOf(t, "p1", d2.DefectID)[FPTypeMessage]; got != "" {
		t.Fatal("the member attach must not steal the message claim")
	}
	if got := e.claimsOf(t, "p1", d1.DefectID)[FPTypeMessage]; got == "" {
		t.Fatal("D1 must keep the message claim")
	}
	_ = traceE // the fixture's fifth window, kept for future widening
}

// TestAsyncSelectionStampLawJSNames — the async-primary stamp law
// carried to the js: names (the vocabulary law: placement is the
// registry's answer, the prefix family does not matter): a project
// selecting an unregistered js:p. type seeds the sync facts at ingest
// but stamps NOTHING — the consumer owns the attach (its fallback
// resolution lands under the builtin rule while no js producer is
// registered).
func TestAsyncSelectionStampLawJSNames(t *testing.T) {
	e := newStampEnv(t)
	ctx := context.Background()

	msg := "boom js stamp"
	trace := "at Js.Code.first (j.ts:1)\nat Js.Code.second (j.ts:2)"
	// a defect of the shape exists FIRST (minted under the default rule)
	e.upload(t, "js-run-1", "js-r1", "failed", msg, trace)
	e.poll(t)
	d := e.confirmFirstSuggestion(t)
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, d.ID); got != 1 {
		t.Fatalf("harness: occurrences = %d, want 1", got)
	}

	// the project selects an (unregistered) js type: the ingest stamp
	// seeds facts ONLY — no attach, no suggestion from the stamp.
	if _, err := e.d.Write.ExecContext(ctx, e.d.Rebind(
		`INSERT INTO project_settings (project_id, key, value, updated_at, updated_by) VALUES ('p1', ?, ?, ?, 'test')
		 ON CONFLICT(project_id, key) DO UPDATE SET value = excluded.value`),
		ProjectFingerprintKey, `{"match_type":"js:p.ghost-rule"}`, nowMillis()); err != nil {
		t.Fatal(err)
	}
	e.upload(t, "js-run-2", "js-r2", "failed", msg, trace)
	var stamped string
	if err := e.d.Read.QueryRowContext(ctx,
		`SELECT COALESCE(defect_id,'') FROM test_results WHERE filename = 'js-r2-result.json'`).Scan(&stamped); err != nil {
		t.Fatal(err)
	}
	if stamped != "" {
		t.Fatalf("an async-selected project must stamp NOTHING at ingest, got %s", stamped)
	}
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, d.ID); got != 1 {
		t.Fatalf("the stamp must not attach for an async primary: occurrences = %d, want 1", got)
	}
	// the SYNC facts still seeded (the whole registry floor — the
	// detector migration's five types)
	var facts int
	if err := e.d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM result_fingerprints f JOIN test_results r ON r.id = f.result_id
		 WHERE r.filename = 'js-r2-result.json'`).Scan(&facts); err != nil {
		t.Fatal(err)
	}
	if want := len(activeFloorOf(t, e.tri, "p1")); facts != want {
		t.Fatalf("the async primary's sync facts: %d rows, want %d (the active set)", facts, want)
	}

	// the consumer owns the attach: the unregistered js type falls back
	// to the builtin rule (logged), the shape attaches there.
	e.poll(t)
	if err := e.d.Read.QueryRowContext(ctx,
		`SELECT COALESCE(defect_id,'') FROM test_results WHERE filename = 'js-r2-result.json'`).Scan(&stamped); err != nil {
		t.Fatal(err)
	}
	if stamped != d.ID {
		t.Fatalf("the consumer's fallback must attach the shape, got %q, want %s", stamped, d.ID)
	}
}
