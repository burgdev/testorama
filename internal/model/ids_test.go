// ids_test.go — the ID grammar contract (openspec add-orgs-tenancy
// tasks 1.1/1.2): shape, validation, determinism (including the
// adversarial collision properties), time-sortability, and the
// internal-rid derivation.
package model

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestNewIDShape(t *testing.T) {
	for _, p := range []string{PrefixOrg, PrefixSpace, PrefixProject, PrefixRun,
		PrefixResult, PrefixUser, PrefixGroup, PrefixDefect, PrefixDashboard} {
		id := NewID(p)
		if len(id) != 30 || !strings.HasPrefix(id, p) {
			t.Fatalf("NewID(%q) = %q: want %d chars with the prefix", p, id, 30)
		}
		if !ValidID(id) {
			t.Fatalf("NewID(%q) = %q fails the boundary regex", p, id)
		}
		if got := IDKind(id); got != p {
			t.Fatalf("IDKind(%q) = %q, want %q", id, got, p)
		}
	}
}

func TestValidIDRejectsMalformed(t *testing.T) {
	filler := "01" + strings.Repeat("A", 24) // a valid 26-char Crockford body
	bad := []string{
		"", "run_", "run_abc", // too short
		"run_" + "0" + filler,                    // 27-char body
		"runx" + filler,                          // no underscore separator
		"xyz_" + filler,                          // unregistered prefix
		"run_" + filler + "x",                    // trailing garbage
		"run_" + filler + " ",                    // whitespace
		"run_" + "01I" + strings.Repeat("0", 23), // I, L, O, U banned in Crockford
		"l" + strings.Repeat("a", 24),            // the retired 24-hex shape
		"r" + "01" + strings.Repeat("A", 24),     // right length, wrong shape (1+26)
		filler,                                   // no prefix
		"tor_" + filler,                          // secrets are never ids
		// First body char beyond 7: valid Crockford, impossible timestamp
		// (the top 2 bits of the 50-bit span are always zero — slice-1
		// review: pro_ZZZZ… used to pass ValidID but can never round-trip
		// IDTimestamp).
		"pro_" + strings.Repeat("Z", 26),
		"run_" + "8" + strings.Repeat("0", 25),
	}
	for _, s := range bad {
		if ValidID(s) {
			t.Errorf("ValidID(%q) = true, want false", s)
		}
	}
	if !ValidID("run_" + filler) {
		t.Fatal("a well-formed 26-char Crockford body must validate")
	}
}

func TestIDKindCatchesTypeConfusion(t *testing.T) {
	runID := NewID(PrefixRun)
	resID := NewID(PrefixResult)
	if IDKind(runID) != PrefixRun || IDKind(resID) != PrefixResult {
		t.Fatal("kind extraction broken")
	}
	// The parse-time check a run-scoped handler performs: a result id
	// offered where a run id is required must NOT read as a run id.
	if IDKind(resID) == PrefixRun {
		t.Fatal("type confusion: res_ id parsed as run_")
	}
	if IDKind("not-an-id") != "" {
		t.Fatal("malformed input must yield empty kind")
	}
}

func TestDeterministicIDAdversarialProperties(t *testing.T) {
	const ts = int64(1730000000123)
	// Same inputs -> same id (same-millisecond re-mint; rebuild parity).
	a := DeterministicID(PrefixRun, ts, DefaultOrgID, "proj", "ref#1")
	b := DeterministicID(PrefixRun, ts, DefaultOrgID, "proj", "ref#1")
	if a != b {
		t.Fatalf("same inputs minted different ids: %s vs %s", a, b)
	}
	if !ValidID(a) || IDKind(a) != PrefixRun {
		t.Fatalf("deterministic mint %q is not grammar-conforming", a)
	}
	// Different org -> different id (tenancy is part of identity).
	if a == DeterministicID(PrefixRun, ts, "org_00000000000000000000000002", "proj", "ref#1") {
		t.Fatal("different org must mint a different id")
	}
	// Different project -> different id, same ref bytes.
	if a == DeterministicID(PrefixRun, ts, DefaultOrgID, "other", "ref#1") {
		t.Fatal("different project must mint a different id")
	}
	// Different ref -> different id, same org+project.
	if a == DeterministicID(PrefixRun, ts, DefaultOrgID, "proj", "ref#2") {
		t.Fatal("different ref must mint a different id")
	}
	// No concatenation ambiguity: parts are NUL-joined.
	if DeterministicID(PrefixRun, ts, "ab", "c") == DeterministicID(PrefixRun, ts, "a", "bc") {
		t.Fatal("part boundaries must be unambiguous")
	}
	// The timestamp is embedded and extractable.
	got, ok := IDTimestamp(a)
	if !ok || got != ts {
		t.Fatalf("IDTimestamp(%q) = %d,%v; want %d", a, got, ok, ts)
	}
	// SLICE-1 REVIEW RULING 1, pinned: the deterministic id KEEPS the ULID
	// timestamp — it is NOT a pure content hash. Same identity inputs at a
	// DIFFERENT millisecond mint a DIFFERENT id, so the id alone is NOT the
	// idempotency contract: re-upload dedupe rides the natural-key unique
	// indexes (ingest.TestReuploadDedupeByNaturalKey pins it end-to-end).
	// Time-sortability (rule 11's partition routing) is what the timestamp
	// half buys.
	if a == DeterministicID(PrefixRun, ts+1, DefaultOrgID, "proj", "ref#1") {
		t.Fatal("different timestamp must mint a different id")
	}
	later := DeterministicID(PrefixRun, ts+5, DefaultOrgID, "proj", "ref#1")
	if a >= later {
		t.Fatalf("deterministic ids must sort by their timestamp: %s >= %s", a, later)
	}
}

func TestDeterministicIDDistinctAcrossFamilies(t *testing.T) {
	const ts = int64(1730000000123)
	// res_ and run_ mints over IDENTICAL identity inputs stay distinct
	// (prefix separation) — same bytes, different entity.
	if DeterministicID(PrefixRun, ts, "x") == DeterministicID(PrefixResult, ts, "x") {
		t.Fatal("prefixes must separate families")
	}
}

func TestNewIDTimeSortable(t *testing.T) {
	// Lexical order follows timestamp order: earlier mint sorts first.
	earlier := NewID(PrefixRun)
	time.Sleep(2 * time.Millisecond)
	later := NewID(PrefixRun)
	if earlier >= later {
		t.Fatalf("ids minted in order must sort lexically: %s >= %s", earlier, later)
	}
	te, _ := IDTimestamp(earlier)
	tl, _ := IDTimestamp(later)
	if te >= tl {
		t.Fatalf("embedded timestamps must be non-decreasing: %d >= %d", te, tl)
	}
}

func TestNewIDUniqueness(t *testing.T) {
	const n = 2000
	seen := make(map[string]struct{}, n)
	for i := 0; i < n; i++ {
		id := NewID(PrefixResult)
		if _, dup := seen[id]; dup {
			t.Fatalf("duplicate random id after %d mints: %s", i, id)
		}
		seen[id] = struct{}{}
	}
}

func TestIDTimestampRejectsMalformed(t *testing.T) {
	if _, ok := IDTimestamp("run_short"); ok {
		t.Fatal("short id must not parse")
	}
	if _, ok := IDTimestamp("run_01aaaaaaaaaaaaaaaaaaaaaaI"); ok {
		t.Fatal("body with banned chars must not parse")
	}
	// A timestamp span beyond 48 bits (first char 8-Z) has no minter and
	// must not round-trip — the slice-1 review's pro_ZZZZ case.
	if ts, ok := IDTimestamp("pro_" + strings.Repeat("Z", 26)); ok {
		t.Fatalf("out-of-range timestamp span parsed as %d, want ok=false", ts)
	}
}

// TestULIDLayoutMatchesSpec pins the body layout against the ULID
// specification's own reference example (github.com/ulid/spec:
// 01ARZ3NDEKTSV4RRFFQ69G5ART encodes timestamp 1469922850259): the
// 48-bit timestamp is top-padded with 2 zero bits into the first 10
// chars — byte-identical to canonical ULIDs, not merely ULID-shaped.
// This is what makes the first body char 0-7 for EVERY 48-bit timestamp
// (the idRe cap) and keeps time-sortability over the canonical alphabet.
func TestULIDLayoutMatchesSpec(t *testing.T) {
	const specTS = uint64(1469922850259)
	var e [10]byte // zero entropy: only the timestamp chars are asserted
	if got := encodeULIDBody(specTS, e)[:10]; got != "01ARZ3NDEK" {
		t.Fatalf("timestamp chars for the spec example = %q, want 01ARZ3NDEK (canonical ULID layout)", got)
	}
	// First char across the whole 48-bit range: 0 at the epoch, 7 at the
	// max — never beyond, so no minted id can violate idRe's [0-7] cap.
	if got := encodeULIDBody(0, e)[0]; got != '0' {
		t.Fatalf("first char at ts=0 = %q, want '0'", got)
	}
	if got := encodeULIDBody(1<<48-1, e)[0]; got != '7' {
		t.Fatalf("first char at max ts = %q, want '7' (48-bit timestamps never exceed it)", got)
	}
	// Round trip across the range, including the extremes.
	for _, ts := range []uint64{0, 1, specTS, 1 << 40, 1 << 47, 1<<48 - 1} {
		id := encodeULIDBody(ts, e)
		got, ok := IDTimestamp(PrefixRun + id)
		if !ok || got != int64(ts) { //nolint:gosec // G115: the fixture's timestamp, at most 1<<48-1 (the 48-bit ULID span), far below MaxInt64 (fix-lint-gosec, R-LG-1)
			t.Errorf("IDTimestamp round trip for ts=%d = %d,%v", ts, got, ok)
		}
	}
}

// TestValidIDImpliesTimestampRoundTrip pins the boundary contract the
// slice-1 review asked for: EVERY id ValidID accepts decodes through
// IDTimestamp (the old body regex accepted first chars 8-Z, which no
// 48-bit timestamp produces and which did not round-trip).
func TestValidIDImpliesTimestampRoundTrip(t *testing.T) {
	ids := []string{
		NewID(PrefixRun), NewID(PrefixResult),
		DeterministicID(PrefixRun, 0, DefaultOrgID, "p", "ref"),
		DeterministicID(PrefixResult, 1<<48-1, "r", "f", "1"), // max-48-bit ts
		DefaultOrgID,
		"pro_" + "7" + strings.Repeat("0", 25), // highest in-range span
	}
	for _, id := range ids {
		if !ValidID(id) {
			t.Fatalf("setup: %q must be grammar-conforming", id)
		}
		ts, ok := IDTimestamp(id)
		if !ok || ts < 0 || ts > 1<<48-1 {
			t.Errorf("IDTimestamp(%q) = %d,%v — valid ids must round-trip in 48 bits", id, ts, ok)
		}
	}
}

func TestInternalRidProperties(t *testing.T) {
	// Deterministic: same key -> same rid (rebuild parity).
	a, b := InternalRid("a", "b"), InternalRid("a", "b")
	if a != b {
		t.Fatal("same inputs must derive the same rid")
	}
	// Distinct for distinct keys, non-negative, int64 range.
	seen := map[int64]struct{}{}
	for i := 0; i < 500; i++ {
		r := InternalRid("k", string(rune('a'+i%26)), fmt.Sprintf("%d", i))
		if r < 0 {
			t.Fatalf("rid must be a non-negative int64, got %d", r)
		}
		if _, dup := seen[r]; dup && i < 100 {
			t.Fatalf("unexpected rid collision at %d", i)
		}
		seen[r] = struct{}{}
	}
	// Unambiguous joins.
	if InternalRid("ab", "c") == InternalRid("a", "bc") {
		t.Fatal("part boundaries must be unambiguous")
	}
}

// TestInternalRidHotPlaneKeySpaces pins uniqueness over the REAL input
// shapes of the two composite-consumers the slice-1 review called out as
// untested (labels and metrics; results and attachments ride
// res_-unique ids already covered by the sweep above):
//
//   - test_labels.lid   = InternalRid(resultID, name, value)
//   - metric_rows.rid   = InternalRid(rowId)  // "m"+hash24 row ids
//
// The hot-plane composite PK (created_at, rid) tolerates a collision
// only when two rows share BOTH the same millisecond AND the same
// 63-bit hash — a distinct-rid sweep over realistic cardinalities pins
// the practical half of that contract.
func TestInternalRidHotPlaneKeySpaces(t *testing.T) {
	// Labels: a realistic per-run label universe — 4 results × 30 names ×
	// 20 values = 2400 distinct tuples, each lid must be distinct.
	results := []string{
		NewID(PrefixResult),
		DeterministicID(PrefixResult, 1, "r", "a.json", "0"),
		DeterministicID(PrefixResult, 2, "r", "a.json", "1"),
		DeterministicID(PrefixResult, 3, "r", "b.json", "0"),
	}
	names := []string{"tag", "severity", "layer", "epic", "owner", "suite",
		"package", "class", "browser", "env", "platform", "milestone",
		"component", "story", "feature", "team", "priority", "job",
		"branch", "repo", "stage", "milestone2", "jira", "req", "kind", "group",
		"lane", "batch", "worker", "shard"}
	values := []string{"smoke", "regress", "P0", "P1", "P2", "P3", "api",
		"ui", "e2e", "unit", "chrome", "firefox", "webkit", "linux", "mac",
		"prod", "staging", "dev", "nightly", "pr"}
	lid := make(map[int64]string, len(results)*len(names)*len(values))
	for _, r := range results {
		for _, n := range names {
			for _, v := range values {
				rid := InternalRid(r, n, v)
				if rid < 0 {
					t.Fatalf("label rid negative: %d", rid)
				}
				if prev, dup := lid[rid]; dup {
					t.Fatalf("label rid collision: (%s) and (%s) both mint %d", prev, r+"|"+n+"|"+v, rid)
				}
				lid[rid] = r + "|" + n + "|" + v
			}
		}
	}
	// Metrics: distinct row ids ("m"+24-hex, the rowID shape in
	// internal/metrics) must mint distinct rids.
	mrid := make(map[int64]string, 2000)
	for i := 0; i < 2000; i++ {
		rowID := fmt.Sprintf("m%024x", uint64(i)*2654435761+123456789)
		rid := InternalRid(rowID)
		if rid < 0 {
			t.Fatalf("metric rid negative: %d", rid)
		}
		if prev, dup := mrid[rid]; dup {
			t.Fatalf("metric rid collision: %s and %s both mint %d", prev, rowID, rid)
		}
		mrid[rid] = rowID
	}
}

func TestIDRegexAlphabetMatchesCrockford(t *testing.T) {
	// Body positions 2..26 accept exactly the Crockford alphabet: every
	// alphabet char validates at a non-first position, every banned
	// letter does not.
	for _, c := range crockford {
		if c == '0' {
			continue // position 2 is already '0' in the filler below
		}
		id := "run_0" + string(c) + strings.Repeat("A", 24)
		if !ValidID(id) {
			t.Errorf("alphabet char %q rejected by the regex", c)
		}
	}
	for _, c := range []byte{'I', 'L', 'O', 'U'} {
		id := "run_0" + string(c) + strings.Repeat("A", 24)
		if ValidID(id) {
			t.Errorf("banned char %q accepted by the regex", c)
		}
	}
	// The FIRST body char is the timestamp's top and only spans 0-7
	// (a 48-bit timestamp top-pads the 50-bit char span with 2 zero bits):
	// 0-7 validate, everything else the alphabet offers is an impossible
	// timestamp and must be rejected at the boundary.
	tail := strings.Repeat("0", 25)
	for _, c := range "01234567" {
		if !ValidID("run_" + string(c) + tail) {
			t.Errorf("first char %q (in-range timestamp top) rejected by the regex", c)
		}
	}
	for _, c := range "89ABCDEFGHJKMNPQRSTVWXYZ" {
		if ValidID("run_" + string(c) + tail) {
			t.Errorf("first char %q accepted — no 48-bit timestamp produces it", c)
		}
	}
	// Sanity: the classes in the regex spell the same alphabet.
	if !strings.Contains(idRe.String(), "[0-7][0-9A-HJKMNP-TVWXYZ]{25}") {
		t.Fatalf("regex class drifted from the Crockford alphabet: %s", idRe.String())
	}
}
