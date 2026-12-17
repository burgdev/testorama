package triage

// assertion_strict_test.go — the fifth fingerprint window's gates
// (openspec add-assertion-strict): the frozen corpus untouched, the
// strict corpus (equal under masked noise, different on the extras,
// the subset-of-exactly-one-top-group check at the DECODE level), the
// adversarial unambiguity suite over the fixed-width encoding, the
// differs-from-top regression gate, the case_top incomparability, the
// opt-in/seed/heal wiring, and the vocabulary matrices.

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// --- the fixtures ------------------------------------------------------------

type fpStrictFixtures struct {
	Groups      []fpGroup    `json:"groups"`
	StrictPairs []fpDistinct `json:"strict_pairs"`
}

func loadStrictFixtures(t *testing.T) fpStrictFixtures {
	t.Helper()
	raw, err := os.ReadFile("testdata/fingerprints_strict.json")
	if err != nil {
		t.Fatalf("read strict fixtures: %v", err)
	}
	var f fpStrictFixtures
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatalf("parse strict fixtures: %v", err)
	}
	return f
}

// strictReg is the production registry shape (the three builtins in
// NewService's registration order).
func strictReg() *DetectorRegistry {
	cfg := DefaultSettings().Fingerprint
	return NewDetectorRegistry(
		NewFingerprintDetector(cfg),
		NewMessageDetector(cfg),
		NewAssertionStrictDetector(cfg),
	)
}

// topInputOf renders TOP's hash input independently of the strict key
// (the subset oracle's other side): the status render, the M
// normalized message lines, the N top-window frames — each source
// from the exact functions hashTyped consumes.
func topInputOf(cfg FingerprintConfig, status, message, trace string) []string {
	frames := survivingFrames(cfg, trace)
	n := cfg.lines()
	if len(frames) > n {
		frames = frames[:n]
	}
	out := make([]string, 0, 1+len(frames)+1)
	out = append(out, strings.ToLower(strings.TrimSpace(status)))
	out = append(out, messageLinesOf(cfg, message)...)
	out = append(out, frames...)
	return out
}

// decodedSectionsOf answers the strict key's decoded sections (the
// pre-hash truth through the REAL encoder+decoder — the subset
// oracle's reader).
func decodedSectionsOf(t *testing.T, cfg FingerprintConfig, status, message, trace string) []string {
	t.Helper()
	secs, ok := AssertionStrictSections(cfg, status, message, trace)
	if !ok {
		t.Fatalf("strict sections: no fact for %q/%q", status, message)
	}
	frame := assertionStrictEncode(secs)
	got, err := assertionStrictDecode(frame)
	if err != nil {
		t.Fatalf("decode(encode(sections)) failed: %v", err)
	}
	if len(got) != len(secs) {
		t.Fatalf("round trip changed the section count: %d vs %d", len(got), len(secs))
	}
	for i := range got {
		if got[i] != secs[i] {
			t.Fatalf("round trip changed section %d: %q vs %q", i, got[i], secs[i])
		}
	}
	return got
}

// --- oracle 1: the frozen corpus is untouched --------------------------------

func TestAssertionStrictFrozenCorpusUntouched(t *testing.T) {
	// The four windows' formulas, tags and stored bytes are unchanged
	// (the frozen-oracle law): testdata/fingerprints.json is not edited
	// by this change (git names it) and its gates still pass in
	// fingerprint_test.go. Here: the strict landing changed no stored
	// hash of the frozen corpus — same groups, same four-window keys.
	f := loadFixtures(t)
	cfg := DefaultSettings().Fingerprint
	for _, g := range f.Groups {
		wantTop := Fingerprint(cfg, g.StableKey, g.Status, g.Inputs[0].Message, g.Inputs[0].Trace)
		for i, in := range g.Inputs[1:] {
			if got := Fingerprint(cfg, g.StableKey, g.Status, in.Message, in.Trace); got != wantTop {
				t.Errorf("%s [%s]: input %d drifted under top (%s vs %s)", g.Name, g.Lang, i+1, got, wantTop)
			}
		}
	}
	for _, d := range f.DistinctPairs {
		keyB, statusB := d.StableKeyB, d.StatusB
		if keyB == "" {
			keyB = d.StableKey
		}
		if statusB == "" {
			statusB = d.Status
		}
		a := Fingerprint(cfg, d.StableKey, d.Status, d.A.Message, d.A.Trace)
		b := Fingerprint(cfg, keyB, statusB, d.B.Message, d.B.Trace)
		if a == b {
			t.Errorf("%s: the frozen distinct pair collided (%s)", d.Comment, a)
		}
	}
}

// --- oracle 2: the strict corpus + the subset property ------------------------

func TestAssertionStrictCorpus(t *testing.T) {
	f := loadStrictFixtures(t)
	if len(f.Groups) < 4 || len(f.StrictPairs) < 3 {
		t.Fatalf("strict fixture suite shrank: %d groups, %d pairs", len(f.Groups), len(f.StrictPairs))
	}
	cfg := DefaultSettings().Fingerprint

	// GROUPS: equal under assertion_strict across masked noise, AND a
	// subset of exactly one top group (all inputs top-equal; the
	// decoded sections — hence the top input — identical).
	for _, g := range f.Groups {
		wantStrict := AssertionStrictKey(cfg, g.Status, g.Inputs[0].Message, g.Inputs[0].Trace)
		wantTop := Fingerprint(cfg, g.StableKey, g.Status, g.Inputs[0].Message, g.Inputs[0].Trace)
		if wantStrict == "" {
			t.Fatalf("%s: empty strict key", g.Name)
		}
		wantSecs := decodedSectionsOf(t, cfg, g.Status, g.Inputs[0].Message, g.Inputs[0].Trace)
		// the leading sections DECODE to exactly top's input
		wantTopInput := topInputOf(cfg, g.Status, g.Inputs[0].Message, g.Inputs[0].Trace)
		if len(wantSecs) < len(wantTopInput) {
			t.Fatalf("%s: strict sections shorter than top's input", g.Name)
		}
		for i, s := range wantTopInput {
			if wantSecs[i] != s {
				t.Fatalf("%s: leading section %d is %q, want top's %q (the subset-by-construction law)", g.Name, i, wantSecs[i], s)
			}
		}
		for i, in := range g.Inputs[1:] {
			if got := AssertionStrictKey(cfg, g.Status, in.Message, in.Trace); got != wantStrict {
				t.Errorf("%s [%s]: input %d split under assertion_strict — only masked noise varies\n  message: %q\n  trace:\n%s",
					g.Name, g.Lang, i+1, in.Message, in.Trace)
			}
			if got := Fingerprint(cfg, g.StableKey, g.Status, in.Message, in.Trace); got != wantTop {
				t.Errorf("%s [%s]: input %d split under top — the strict group would span two top groups", g.Name, g.Lang, i+1)
			}
			secs := decodedSectionsOf(t, cfg, g.Status, in.Message, in.Trace)
			if strings.Join(secs, "\x00") != strings.Join(wantSecs, "\x00") {
				t.Errorf("%s [%s]: input %d decoded to different sections — identical keys must decode identically", g.Name, g.Lang, i+1)
			}
		}
	}

	// STRICT PAIRS: different under assertion_strict while EQUAL under
	// top (the strictness is exactly the extras), and the decoded
	// LEADING sections stay equal (the subset property: both members
	// sit in ONE top group even where the strict key splits them).
	for _, d := range f.StrictPairs {
		keyB := d.StableKeyB
		if keyB == "" {
			keyB = d.StableKey
		}
		ta := Fingerprint(cfg, d.StableKey, d.Status, d.A.Message, d.A.Trace)
		tb := Fingerprint(cfg, keyB, d.Status, d.B.Message, d.B.Trace)
		if ta != tb {
			t.Errorf("%s: the pair must hash EQUAL under top, got %s vs %s", d.Comment, ta, tb)
		}
		sa := AssertionStrictKey(cfg, d.Status, d.A.Message, d.A.Trace)
		sb := AssertionStrictKey(cfg, d.Status, d.B.Message, d.B.Trace)
		if sa == "" || sb == "" || sa == sb {
			t.Errorf("%s: the pair must hash DIFFERENT under assertion_strict, got %q vs %q", d.Comment, sa, sb)
		}
		secsA := decodedSectionsOf(t, cfg, d.Status, d.A.Message, d.A.Trace)
		secsB := decodedSectionsOf(t, cfg, d.Status, d.B.Message, d.B.Trace)
		wantTopInput := topInputOf(cfg, d.Status, d.A.Message, d.A.Trace)
		for i := range wantTopInput {
			if secsA[i] != secsB[i] {
				t.Errorf("%s: leading section %d differs across the pair — the strict split must live in the EXTRAS, not top's input", d.Comment, i)
			}
			if secsA[i] != wantTopInput[i] {
				t.Errorf("%s: leading section %d is %q, want top's %q", d.Comment, i, secsA[i], wantTopInput[i])
			}
		}
	}
}

// --- oracle 3: the adversarial unambiguity suite ------------------------------

func TestAssertionStrictUnambiguity(t *testing.T) {
	// THE ADVERSARIAL UNAMBIGUITY LAW: distinct tuples ⇒ distinct
	// encodings; decode(encode(t)) == t. The fixture list MUST carry
	// every class the spec names.
	tuples := [][]string{
		{"failed", "expected 'ok'", "at a (a.ts:1)"},
		{"failed", `expected "ok"`, "at a (a.ts:1)"},                        // double quotes
		{"failed", "expected `ok`", "at a (a.ts:1)"},                        // backtick quotes
		{"failed", "line one\nline two", "at a (a.ts:1)"},                   // embedded \n INSIDE section bytes
		{"failed", "line one\rline two", "at a (a.ts:1)"},                   // embedded \r INSIDE section bytes
		{"failed", "\x00\x00\x00\x05 lookalike", "at a (a.ts:1)"},           // count-like prefix
		{"failed", "\x00\x00\x00\x00\x00\x00\x00\x0clong", "at a (a.ts:1)"}, // length-like prefix
		{"failed", "12", "at a (a.ts:1)"},                                   // the text 12 as a whole line
		{"failed", "预计失败 shopping 🛒", "at 商店.规格.ts:42"},                     // multi-byte UTF-8 (CJK, emoji)
		{"failed", "e\u0301chou\u0301", "at a (a.ts:1)"},                    // combining marks
		{"failed", "boom \xff\xfe bytes", "at a (\xffb.ts:9)"},              // INVALID UTF-8 (raw 0xFF/0xFE)
		{"failed", "", "at a (a.ts:1)"},                                     // empty beside non-empty
		{"failed", "expected 'ok'", ""},                                     // ...the mirror
		{"", "expected 'ok'", "at a (a.ts:1)"},                              // empty status section
		{"failed", "ab", "c", ""},                                           // the concatenation class…
		{"failed", "a", "bc", ""},                                           // …["ab","c"] vs ["a","bc"]
		{"failed", "a", "", "b", ""},                                        // empty middle sections
		{"failed", "a", "b"},                                                // a shorter tuple
	}
	seen := map[string]int{}
	for i, tup := range tuples {
		enc := assertionStrictEncode(tup)
		if !bytes.HasPrefix(enc, []byte(assertionStrictTag)) {
			t.Fatalf("tuple %d: the encoding lost the tag", i)
		}
		dec, err := assertionStrictDecode(enc)
		if err != nil {
			t.Fatalf("tuple %d: decode failed: %v", i, err)
		}
		if strings.Join(dec, "\x00") != strings.Join(tup, "\x00") {
			t.Fatalf("tuple %d: round trip changed the tuple: %q vs %q", i, dec, tup)
		}
		if j, dup := seen[string(enc)]; dup {
			t.Fatalf("tuples %d and %d encode IDENTICALLY — the framing is ambiguous", j, i)
		}
		seen[string(enc)] = i
	}
	// corrupt frames refuse (the decoder never reads past or short of
	// a boundary silently)
	for name, frame := range map[string][]byte{
		"no tag":       []byte("\x00\x00\x00\x00"),
		"short count":  append([]byte(assertionStrictTag), 1, 2),
		"short length": append([]byte(assertionStrictTag), 0, 0, 0, 1, 0, 0),
		"short section": append(append([]byte(assertionStrictTag), 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 5),
			'o', 'n', 'e'),
		"trailing": append(append([]byte(assertionStrictTag), 0, 0, 0, 0), 0),
	} {
		if _, err := assertionStrictDecode(frame); err == nil {
			t.Errorf("%s: the decoder accepted a corrupt frame", name)
		}
	}
	// KEY-LEVEL invalid UTF-8 (message/trace are Go strings and carry
	// raw bytes): deterministic, byte-preserving in the raw frame,
	// never a panic; a valid-UTF-8 lookalike never collides it.
	cfg := DefaultSettings().Fingerprint
	msgBad := "expected \xff5"
	traceBad := "AssertionError: boom \xff\n    at Shop.checkout (\xffshop.spec.ts:42)"
	k1, k2 := AssertionStrictKey(cfg, "failed", msgBad, traceBad), AssertionStrictKey(cfg, "failed", msgBad, traceBad)
	if k1 == "" || k1 != k2 {
		t.Fatalf("invalid UTF-8 must be deterministic, got %q vs %q", k1, k2)
	}
	if AssertionStrictKey(cfg, "failed", "expected 5", traceBad) == k1 {
		t.Fatal("an invalid-UTF-8 literal must not collide its masked lookalike")
	}
	secs, _ := AssertionStrictSections(cfg, "failed", msgBad, traceBad)
	if !bytes.Contains([]byte(secs[len(secs)-1]), []byte{0xff}) {
		t.Fatal("the RAW frame section must preserve invalid UTF-8 bytes")
	}
}

// --- oracle 4: differs-from-top (the missing-branch regression) ----------------

func TestAssertionStrictDiffersFromTop(t *testing.T) {
	cfg := DefaultSettings().Fingerprint
	reg := strictReg()
	// equal top inputs, different extras (the literal delta)
	msgA, msgB := "expected 5", "expected 6"
	trace := "AssertionError\n    at ShopTests.checkout (shop.spec.ts:42)\n    at runTest (runner.js:100)"
	sk := "tc-differs-1"

	if Fingerprint(cfg, sk, "failed", msgA, trace) != Fingerprint(cfg, sk, "failed", msgB, trace) {
		t.Fatal("the fixture must hash EQUAL under top")
	}
	ka := FingerprintOfType(cfg, reg, FPTypeAssertionStrict, sk, "failed", msgA, trace)
	kb := FingerprintOfType(cfg, reg, FPTypeAssertionStrict, sk, "failed", msgB, trace)
	if ka == "" || kb == "" || ka == kb {
		t.Fatalf("the strict selector must separate the extras, got %q vs %q — a missing explicit branch answers TOP's hash under the strict name", ka, kb)
	}
	// the strict key is its OWN identity: never any window's hash, never
	// the message key, never v1/v2/m1-colliding
	others := []string{
		FingerprintOfType(cfg, reg, FPTypeTop, sk, "failed", msgA, trace),
		FingerprintOfType(cfg, reg, FPTypeBottom, sk, "failed", msgA, trace),
		FingerprintOfType(cfg, reg, FPTypeCaseTop, sk, "failed", msgA, trace),
		FingerprintOfType(cfg, reg, FPTypeCaseBottom, sk, "failed", msgA, trace),
		FingerprintOfType(cfg, reg, FPTypeMessage, sk, "failed", msgA, trace),
	}
	for i, o := range others {
		if ka == o || kb == o {
			t.Fatalf("the strict key collided window %d's hash — the a1 tag must keep the families disjoint", i)
		}
	}
	// the single-hash path and the detector's batch path agree
	ans, err := NewAssertionStrictDetector(cfg).Detect(context.Background(), []FingerprintRequest{{
		ResultID: "x", Status: "failed", Message: msgA, Trace: trace,
	}}, nil)
	if err != nil || len(ans) != 1 || len(ans[0].Facts) != 1 || ans[0].Facts[0].Hash != ka {
		t.Fatalf("the detector's Detect must equal FingerprintOfType's strict answer: %+v err=%v", ans, err)
	}
	// key DETERMINATION (the hash-opaque oracle): same input ⇒ same
	// key, the distinguished inputs ⇒ different keys — nothing else.
	if AssertionStrictKey(cfg, "failed", msgA, trace) != ka {
		t.Fatal("AssertionStrictKey and FingerprintOfType disagreed")
	}
}

// --- oracle 5: the incomparability gate ---------------------------------------

func TestAssertionStrictIncomparability(t *testing.T) {
	cfg := DefaultSettings().Fingerprint
	scoped := cfg
	scoped.CaseScoped = true
	msgA, msgB := "expected 5", "expected 6"
	trace := "AssertionError\n    at ShopTests.checkout (shop.spec.ts:42)\n    at runTest (runner.js:100)"

	// pair 1: SAME case stable key + signature, DIFFERENT literals —
	// case_top merges, assertion_strict separates
	if Fingerprint(scoped, "tc-inc-1", "failed", msgA, trace) != Fingerprint(scoped, "tc-inc-1", "failed", msgB, trace) {
		t.Fatal("fixture: case_top must merge the literal pair (same case, same signature)")
	}
	sa, sb := AssertionStrictKey(cfg, "failed", msgA, trace), AssertionStrictKey(cfg, "failed", msgB, trace)
	if sa == sb {
		t.Fatal("assertion_strict must separate the literal pair case_top merges")
	}
	// mirror pair: SAME literals and lines, DIFFERENT case —
	// assertion_strict merges (unscoped by signature — no stable key
	// input), case_top separates
	if Fingerprint(scoped, "tc-inc-2", "failed", msgA, trace) == Fingerprint(scoped, "tc-inc-3", "failed", msgA, trace) {
		t.Fatal("fixture: case_top must separate the case pair")
	}
	// THE EDGE SET (never a rank): assertion_strict refines top and
	// ONLY top; case_top refines top; neither's edge set reaches the
	// other — no warning surface may rank one above the other.
	reg := strictReg()
	edges := map[string][]string{}
	for _, d := range reg.Detectors() {
		for _, tt := range d.Types() {
			edges[tt.Name] = tt.Refines
		}
	}
	if stringSliceEq(edges[FPTypeAssertionStrict], []string{FPTypeTop}) {
		// ok
	} else {
		t.Fatalf("assertion_strict's edges must be exactly [top], got %v", edges[FPTypeAssertionStrict])
	}
	if !stringSliceEq(edges[FPTypeCaseTop], []string{FPTypeTop}) || !stringSliceEq(edges[FPTypeCaseBottom], []string{FPTypeBottom}) {
		t.Fatalf("the case windows' edges must be [top] / [bottom], got %v / %v", edges[FPTypeCaseTop], edges[FPTypeCaseBottom])
	}
	if len(edges[FPTypeTop]) != 0 || len(edges[FPTypeBottom]) != 0 || len(edges[FPTypeMessage]) != 0 {
		t.Fatalf("top/bottom/message carry no edges, got %v %v %v", edges[FPTypeTop], edges[FPTypeBottom], edges[FPTypeMessage])
	}
	reaches := func(from, to string) bool {
		for _, e := range edges[from] {
			if e == to {
				return true
			}
		}
		return false
	}
	if reaches(FPTypeAssertionStrict, FPTypeCaseTop) || reaches(FPTypeCaseTop, FPTypeAssertionStrict) {
		t.Fatal("assertion_strict and case_top are INCOMPARABLE — neither's edge set reaches the other")
	}
}

// --- §6: trace-less failures carry no strict fact ------------------------------

func TestAssertionStrictNoFactWithoutSurvivingFrame(t *testing.T) {
	cfg := DefaultSettings().Fingerprint
	for name, tc := range map[string]struct{ message, trace string }{
		"no trace":   {"boom no trace", ""},
		"all vendor": {"boom vendor", "    at Object.run (/repo/node_modules/playwright/index.js:881)"},
		"all blank":  {"boom blank", "\n   \n\t\n"},
	} {
		if k := AssertionStrictKey(cfg, "failed", tc.message, tc.trace); k != "" {
			t.Errorf("%s: a trace-less failure must mint NO strict fact, got %q", name, k)
		}
		if _, ok := AssertionStrictSections(cfg, "failed", tc.message, tc.trace); ok {
			t.Errorf("%s: sections answered ok for a fact-less input", name)
		}
	}
	// the detector carries no row for it (the Detector contract) and
	// the other windows' matching is unchanged (their facts still
	// compute — the four-window seeding is untouched).
	ans, err := NewAssertionStrictDetector(cfg).Detect(context.Background(), []FingerprintRequest{{
		ResultID: "r1", Status: "failed", Message: "boom no trace", Trace: "",
	}}, nil)
	if err != nil || len(ans) != 1 || len(ans[0].Facts) != 0 {
		t.Fatalf("the trace-less result must carry no strict row: %+v err=%v", ans, err)
	}
	facts := TypedFingerprints(cfg, "sk", "failed", "boom no trace", "")
	if len(facts) != 4 {
		t.Fatalf("the four windows still compute on a trace-less failure, got %d facts", len(facts))
	}
}

// --- the tag + the warning are pinned ------------------------------------------

func TestAssertionStrictTagAndWarningPinned(t *testing.T) {
	if assertionStrictTag != "a1\n" {
		t.Fatalf("the gen-0 domain tag is pinned, got %q", assertionStrictTag)
	}
	want := "Line numbers and literal values split groups: identical messages at different lines or with different values are different defects under assertion_strict."
	if AssertionStrictWarning != want {
		t.Fatalf("the warning string is pinned, got %q", AssertionStrictWarning)
	}
	d := NewAssertionStrictDetector(DefaultSettings().Fingerprint)
	ts := d.Types()
	if len(ts) != 1 || ts[0].Warning != want {
		t.Fatalf("the registry entry must carry the pinned warning, got %+v", ts)
	}
}

// --- the detector's metadata + the registry wiring ------------------------------

func TestAssertionStrictDetectorMetadata(t *testing.T) {
	d := NewAssertionStrictDetector(DefaultSettings().Fingerprint)
	if d.ID() != "assertion-strict" {
		t.Fatalf("the detector id is the KEBAB spelling, got %q", d.ID())
	}
	if !detectorIDRe.MatchString(d.ID()) {
		t.Fatalf("the detector id must match detectorIDRe, got %q", d.ID())
	}
	if d.ID() == FPTypeAssertionStrict {
		t.Fatal("ids and type names are different vocabularies — never the underscore spelling")
	}
	if d.Placement() != PlacementSync {
		t.Fatalf("the strict detector is sync, got %v", d.Placement())
	}
	ts := d.Types()
	if len(ts) != 1 || ts[0].Name != FPTypeAssertionStrict || ts[0].Role != RolePrimary ||
		ts[0].Confidence != ConfidenceHigh || ts[0].Strictness != StrictnessAssertion ||
		!stringSliceEq(ts[0].Refines, []string{FPTypeTop}) {
		t.Fatalf("the type metadata is pinned, got %+v", ts)
	}
	needs := d.Needs()
	if len(needs) != 3 {
		t.Fatalf("Needs = the three text fields, got %v", needs)
	}
	for _, n := range needs {
		if n == NeedStableKey {
			t.Fatal("NO stable_key — the strict key is unscoped")
		}
	}
	if d.ConfigSchema() != nil {
		t.Fatal("ConfigSchema is nil (no configurable surface)")
	}

	reg := strictReg()
	// registration third (after fingerprint and message — the settings
	// list order): SyncFactTypes lists the fifth name last of the
	// builtins, never inside the four.
	sync := reg.SyncFactTypes()
	want := []string{FPTypeTop, FPTypeBottom, FPTypeCaseTop, FPTypeCaseBottom, FPTypeMessage, FPTypeAssertionStrict}
	if !stringSliceEq(sync, want) {
		t.Fatalf("SyncFactTypes order is pinned, got %v", sync)
	}
	if stringSliceEq(BuiltinFingerprintTypes, []string{FPTypeTop, FPTypeBottom, FPTypeCaseTop, FPTypeCaseBottom}) {
		// the always-computed four are unchanged (NOT extended)
	} else {
		t.Fatal("BuiltinFingerprintTypes must stay the four always-computed windows")
	}
	if reg.IsAsyncType(FPTypeAssertionStrict) || !reg.IsSyncType(FPTypeAssertionStrict) {
		t.Fatal("the registry answers assertion_strict sync")
	}
	if reg.TypeRole(FPTypeAssertionStrict) != RolePrimary {
		t.Fatal("the registry answers assertion_strict primary")
	}
	var nilReg *DetectorRegistry
	if !nilReg.IsSyncType(FPTypeAssertionStrict) {
		t.Fatal("the nil registry must answer the compiled-in placement (builtinSyncTypes)")
	}
	// the suggest family is unchanged: assertion_strict is not one
	for _, st := range reg.SuggestTypes() {
		if st == FPTypeAssertionStrict {
			t.Fatal("assertion_strict is a primary, never a suggest type")
		}
	}
}

// --- the selector vocabulary ----------------------------------------------------

func TestAssertionStrictSelectorVocabulary(t *testing.T) {
	cfg := DefaultSettings().Fingerprint
	if got := ResolveMatchType(cfg, FPTypeAssertionStrict, "failed", false); got != FPTypeAssertionStrict {
		t.Fatalf("ResolveMatchType must return the strict selector verbatim, got %q", got)
	}
	if got := ResolveMatchType(cfg, FPTypeAssertionStrict, "broken", true); got != FPTypeAssertionStrict {
		t.Fatalf("ResolveMatchType must return the strict selector verbatim (asyncOK is irrelevant), got %q", got)
	}
	if !ValidFingerprintType(FPTypeAssertionStrict) {
		t.Fatal("assertion_strict is stored-row and selector vocabulary")
	}
	if ValidFingerprintType("assertion-strict") {
		t.Fatal("the kebab spelling is a DETECTOR id, never a type name")
	}
	// alternateAnchorOf reads strict as the TOP family (the default
	// arm answers bottom — the raise chain, never another strict key)
	if got := alternateAnchorOf(FPTypeAssertionStrict); got != FPTypeBottom {
		t.Fatalf("alternateAnchorOf(assertion_strict) = %q, want bottom", got)
	}
}

// --- the raw-frame pass IS the surviving-frames pass -----------------------------

func TestSurvivingFramesWithRawConsistency(t *testing.T) {
	cfg := DefaultSettings().Fingerprint
	traces := []string{}
	for _, f := range []fpStrictFixtures{loadStrictFixtures(t)} {
		for _, g := range f.Groups {
			for _, in := range g.Inputs {
				traces = append(traces, in.Trace)
			}
		}
	}
	for _, d := range loadFixtures(t).DistinctPairs {
		traces = append(traces, d.A.Trace, d.B.Trace)
	}
	traces = append(traces,
		"at A (a.ts:1)\r\nat B (b.ts:2)\r\nat A (a.ts:1)\r\n",
		"    at Object.run (/repo/node_modules/x.js:1)\n\n   \nat Real (r.ts:3)\nat Real (r.ts:3)",
		"only line \xff bytes",
	)
	for i, trace := range traces {
		pairs := survivingFramesWithRaw(cfg, trace)
		frames := survivingFrames(cfg, trace)
		if len(pairs) != len(frames) {
			t.Fatalf("trace %d: the raw pass and the normalized pass disagree on survivors (%d vs %d)", i, len(pairs), len(frames))
		}
		lines := strings.Split(trace, "\n")
		for j := range pairs {
			if pairs[j].norm != frames[j] {
				t.Fatalf("trace %d frame %d: normalized columns disagree (%q vs %q)", i, j, pairs[j].norm, frames[j])
			}
			// the raw column is the exact split line minus AT MOST one \r
			if pairs[j].raw != lines[searchRawOrigin(lines, pairs[j].raw)] &&
				pairs[j].raw+"\r" != lines[searchRawOrigin(lines, pairs[j].raw)] {
				t.Fatalf("trace %d frame %d: raw column %q is not a split line minus one \\r", i, j, pairs[j].raw)
			}
		}
	}
	// ONE \r stripped, never more: a raw line ending \r\r keeps one
	pairs := survivingFramesWithRaw(cfg, "at A (a.ts:1)\r\r")
	if pairs[0].raw != "at A (a.ts:1)\r" {
		t.Fatalf("exactly one trailing \\r must be stripped, got %q", pairs[0].raw)
	}
}

// searchRawOrigin finds the split index of a raw line (the ONE-\r
// structural check's helper; -1 fails the caller's equality).
func searchRawOrigin(lines []string, raw string) int {
	for i, l := range lines {
		if l == raw || l == raw+"\r" {
			return i
		}
	}
	return -1
}

// --- oracle 6a: the detector-granularity skip + the seed/heal wiring ----------

func TestAssertionStrictComputeWhenActive(t *testing.T) {
	e := newTypedEnv(t)
	ctx := context.Background()
	in := FactSeedInput{ProjectID: "p1", ResultID: "r-skip", Status: "failed",
		Message: "expected 5", Trace: "AssertionError\n    at ShopTests.checkout (shop.spec.ts:42)"}

	// nil ActiveSync = the LEGACY FULL SET (shapesOfResultTx's pre-facts
	// branch): every registered sync detector answers — strict included.
	full := e.svc.syncDetectorFacts(ctx, in)
	sawStrict := false
	for _, f := range full {
		if f.Type == FPTypeAssertionStrict {
			sawStrict = true
		}
	}
	if !sawStrict {
		t.Fatal("the legacy full set must include the strict fact")
	}

	// the STOCK active set (the default): the detector is not called at
	// all — no strict row ever stores.
	stock := e.svc.syncDetectorFacts(ctx, FactSeedInput{ProjectID: in.ProjectID, ResultID: in.ResultID,
		Status: in.Status, Message: in.Message, Trace: in.Trace,
		ActiveSync: e.svc.activeSyncTypes(DefaultSettings().Fingerprint)})
	for _, f := range stock {
		if f.Type == FPTypeAssertionStrict {
			t.Fatal("the stock active set must never seed a strict fact")
		}
	}
	for _, want := range []string{FPTypeTop, FPTypeBottom, FPTypeMessage} {
		found := false
		for _, f := range stock {
			if f.Type == want {
				found = true
			}
		}
		if !found {
			t.Fatalf("the stock set still seeds %s", want)
		}
	}

	// ENABLED: the entry lands in ActiveTypes (apply()'s split through
	// isBuiltinWindow) and activeSyncTypes carries it — the facts seed.
	e.setPolicy(t, "p1", `{"enabled":["top","bottom","assertion_strict"]}`)
	cfg := e.svc.fpCfgFor(ctx, e.d.Read, "p1")
	found := false
	for _, w := range cfg.ActiveTypes {
		if w == FPTypeAssertionStrict {
			found = true
		}
	}
	if !found {
		t.Fatalf("enabled[] must land assertion_strict in ActiveTypes, got %v", cfg.ActiveTypes)
	}
	act := e.svc.activeSyncTypes(cfg)
	found = false
	for _, w := range act {
		if w == FPTypeAssertionStrict {
			found = true
		}
	}
	if !found {
		t.Fatalf("activeSyncTypes must carry the fifth window, got %v", act)
	}
	enabled := e.svc.syncDetectorFacts(ctx, FactSeedInput{ProjectID: in.ProjectID, ResultID: in.ResultID,
		Status: in.Status, Message: in.Message, Trace: in.Trace, ActiveSync: act})
	sawStrict = false
	for _, f := range enabled {
		if f.Type == FPTypeAssertionStrict {
			sawStrict = true
		}
	}
	if !sawStrict {
		t.Fatal("the enabled active set must seed the strict fact")
	}
}

func TestAssertionStrictSeedOnEnableHealAndMarker(t *testing.T) {
	e := newSeedEnv(t)

	// history BEFORE the enable, through the full event path; the
	// consumer's heal runs under the STOCK set — no strict facts.
	e.seedFew(t, 3)
	e.poll(t)
	if got := e.countFacts(t, FPTypeAssertionStrict); got != 0 {
		t.Fatalf("stock projects never pay the fifth render, got %d strict facts", got)
	}

	// THE ENABLE: the seed job grows the assertion_strict window unit
	// and the bounded pass backfills the history under the marker
	// discipline.
	e.setPolicy(t, "p1", `{"enabled":["top","bottom","assertion_strict"]}`)
	e.seedDiscoverOnly(t)
	if !e.svc.seedHasPending() {
		t.Fatal("the enable must grow the seed unit for the fifth window")
	}
	e.seedDrain(t)
	if got := e.countFacts(t, FPTypeAssertionStrict); got != 3 {
		t.Fatalf("the enabled window's history must seed (3 failures), got %d facts", got)
	}
	m := e.seedMarkerOf(t, "p1", FPTypeAssertionStrict)
	if m.CompletedAt == 0 || m.Seeded != 3 {
		t.Fatalf("the marker must record the completed pass, got %+v", m)
	}
	// idempotent: a completed marker leaves nothing pending
	e.seedDiscoverOnly(t)
	if e.svc.seedHasPending() {
		t.Fatal("a completed marker must leave nothing pending")
	}

	// NEW failures after the enable: the consumer's heal seeds their
	// strict facts (the completeness probe counts the ACTIVE set). (The
	// ids sort AFTER the drained events' ids — the outbox tails by id.)
	e.seedResultFull(t, "srx9", "scx9", "failed",
		"expected 5", "AssertionError\n    at ShopTests.checkout (shop.spec.ts:42)")
	e.poll(t)
	facts := e.factsOf(t, "srx9")
	if facts[FPTypeAssertionStrict] == "" {
		t.Fatalf("the healed result must carry the strict fact, got %v", facts)
	}
	if facts[FPTypeTop] == "" || facts[FPTypeBottom] == "" || facts[FPTypeMessage] == "" {
		t.Fatalf("the other tiers seed unchanged, got %v", facts)
	}
}

// --- oracle 6b: the vocabulary matrices (triage parse plane) -------------------

func TestAssertionStrictVocabularyTriage(t *testing.T) {
	ok := func(t *testing.T, raw string) FingerprintPolicy {
		t.Helper()
		p, set, err := ParseFingerprintPolicy([]byte(raw))
		if err != nil || !set {
			t.Fatalf("%s must parse, got err=%v set=%v", raw, err, set)
		}
		return p
	}
	refuse := func(t *testing.T, raw, wantIn string) {
		t.Helper()
		_, _, err := ParseFingerprintPolicy([]byte(raw))
		if err == nil {
			t.Fatalf("%s must refuse", raw)
		}
		if !strings.Contains(err.Error(), wantIn) {
			t.Fatalf("%s refused without naming %q: %v", raw, wantIn, err)
		}
	}

	p := ok(t, `{"enabled":["top","bottom","assertion_strict"]}`)
	if len(p.Enabled) != 3 || p.Enabled[2] != FPTypeAssertionStrict {
		t.Fatalf("enabled[] must carry the fifth word verbatim, got %v", p.Enabled)
	}
	ok(t, `{"primary":"assertion_strict"}`)
	ok(t, `{"match_type":"assertion_strict"}`) // the legacy dialect spells it 1:1
	// suggest refuses it (a primary, not a routing hint)
	refuse(t, `{"suggest":["assertion_strict"]}`, "suggest")
	// the fallback refusal names the FOUR (the holes rule)
	refuse(t, `{"fallback":"assertion_strict"}`, "top | bottom | case_top | case_bottom")
	// the same-layer coherence 400 names the fifth word
	refuse(t, `{"primary":"assertion_strict","enabled":["top","bottom"]}`, FPTypeAssertionStrict)
	// the kebab spelling is a DETECTOR id, never a type name
	refuse(t, `{"enabled":["assertion-strict"]}`, "enabled entry")
	// the accepted-list error names all five windows + the async families
	_, _, err := ParseFingerprintPolicy([]byte(`{"enabled":["nope"]}`))
	if err == nil || !strings.Contains(err.Error(), "assertion_strict") {
		t.Fatalf("the enabled message must name the fifth word: %v", err)
	}
	// ValidateFingerprintPolicy (the stored-write stack) carries the same matrix
	if err := ValidateFingerprintPolicy(FingerprintPolicy{Primary: FPTypeAssertionStrict}); err != nil {
		t.Fatalf("primary must validate: %v", err)
	}
	if err := ValidateFingerprintPolicy(FingerprintPolicy{Fallback: FPTypeAssertionStrict}); err == nil {
		t.Fatal("the fallback refusal must hold on the write stack")
	}
}

// --- the related surface under a strict-matched defect -------------------------

func TestAssertionStrictRelatedAnchorProbesBottom(t *testing.T) {
	e := newTypedEnv(t)
	ctx := context.Background()

	// strict primary, coherent enabled[]: matching runs under the
	// fifth window; the bottom window stays active for the related
	// surface.
	e.setPolicy(t, "p1", `{"primary":"assertion_strict","enabled":["top","bottom","assertion_strict"]}`)

	// two failures: same message, DIFFERENT first frames (two strict
	// identities), same last three frames (one raise chain).
	common := "at Common.one (c1.ts:1)\nat Common.two (c2.ts:1)\nat Common.three (c3.ts:1)"
	e.seedResultFull(t, "rsa", "csa", "failed", "boom shared", "at A.first (a.ts:1)\n"+common)
	e.seedResultFull(t, "rsb", "csb", "failed", "boom shared", "at B.first (b.ts:1)\n"+common)
	e.poll(t)
	items, _, err := e.svc.ListSuggestions(ctx, "p1", "open", "fingerprint", "", 10, 0)
	if err != nil || len(items) != 2 {
		t.Fatalf("expected two open suggestions (the strict window split them), got %d (%v)", len(items), err)
	}
	dA, err := e.svc.ConfirmSuggestion(ctx, "user:t", "p1", items[0].ID, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	// A CONFIRM KICKS THE PROJECT'S RE-TRIAGE LANE (confirmSuggestion ->
	// StartFingerprintReTriage -> kickReTriageLane: a goroutine on a
	// background context that outlives the request), and this test used to
	// end with both passes still running. The env's cleanup then closed the
	// database under them, a pass failed and stamped its FinishedAt through
	// nowMillis (a read of the package's nowFunc), and the next test in file
	// order, TestBreakerTripResetAudit, wrote that same variable for its
	// frozen clock: the data race main's race battery read (run 49864859666,
	// fix-test-mechanics-batch-7). The service has no stop or wait for the
	// lane (Service.Close closes the JS runtime alone; the lane is unreached
	// by shutdown, retriage.go), so the wait is the package's one,
	// awaitRetriage, registered as a cleanup per confirm: it runs before the
	// env's own cleanups (testing runs them last-registered first) and on a
	// red path alike, and the pass's last clock read is thereby ordered
	// before this test's end.
	t.Cleanup(func() { awaitRetriage(t, e.svc, dA.DefectID) })
	dB, err := e.svc.ConfirmSuggestion(ctx, "user:t", "p1", items[1].ID, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { awaitRetriage(t, e.svc, dB.DefectID) })
	if dA.Defect.FpType != FPTypeAssertionStrict || dB.Defect.FpType != FPTypeAssertionStrict {
		t.Fatalf("the defects must be born assertion_strict-typed, got %q / %q",
			dA.Defect.FpType, dB.Defect.FpType)
	}
	if dA.Defect.Fingerprint == dB.Defect.Fingerprint {
		t.Fatal("the fixture must differ under the strict window")
	}
	// the related surface under a strict-matched defect probes the
	// BOTTOM window (alternateAnchorOf's default arm — the top family)
	g, err := e.svc.RelatedByAlternateAnchor(ctx, "p1", dA.DefectID)
	if err != nil {
		t.Fatal(err)
	}
	if g.FpType != FPTypeBottom {
		t.Fatalf("a strict-minted defect queries the %s anchor, got %s", FPTypeBottom, g.FpType)
	}
	found := false
	for _, m := range g.Members {
		if m.ID == dB.DefectID {
			found = true
			if m.SharedHash == "" || m.FpType != FPTypeBottom {
				t.Fatalf("the member must name the shared bottom hash: %+v", m)
			}
		}
	}
	if !found {
		t.Fatalf("the raise-chain sibling %s must surface, got %+v", dB.DefectID, g.Members)
	}
}
