# Detector slice 3: assertion-strict (the fifth fingerprint window)

## Why (the owner's ruling, 2026-11-24: "Yes")

The owner greenlit assertion-strict; the canonical design
(add-detector-platform's "THE JS RUNTIME: CURRENT DESIGN" §
ASSERTION-STRICT) carries the review-hardened shape. This slice is
the NON-JS sibling on the shared type/domain-tag surface: a Go,
sync-placement builtin — no runtime, no sandbox, no new platform
machinery. The async substrate it would need (nothing — it is sync)
is NOT in scope; slice 4a owns that family.

## THE FORMULA (pinned exactly — the S3 review's item 1)

### The correction this spec folds (verbatim content, restated)

The canonical one-liner — "message lines literals kept + the first
surviving raw frame with its line number" — is WRONG as a subset
prescription read alone: `top` hashes status + M normalized message
lines + the FIRST N DISTINCT surviving normalized frames
(fingerprint.go `TypedFingerprints`/`hashTyped`, fingerprint_types.go:
138/:165), so a strict key of message + FIRST-frame-only would MERGE
results `top` separates (two failures with the same first frame but
different frames 2..N: one top group each, one merged strict group —
the strict group is then a subset of TWO top groups and the
refinement relation silently dies). RULE: the strict key contains
TOP'S FULL INPUT — status, the M normalized message lines, the N
top-window frames — PLUS the extras. No smaller-key subset proof is
owed (the review allowed "or prove the smaller key's subset"; we do
not take that branch — the counterexample above is the why).

### The key, section by section (every render pinned to the code)

`AssertionStrictKey(cfg, status, message, trace)` — a pure function
in internal/triage (fingerprint_types.go's family), inputs exactly
the four text fields, no I/O, deterministic (the correctness law):

1. **status** — `strings.ToLower(strings.TrimSpace(status))` — the
   SAME render `hashTyped` writes (fingerprint_types.go:160).
2. **M normalized message lines** — `messageLinesOf(cfg, message)`
   VERBATIM (fingerprint.go:385): the first `cfg.messageLines()`
   lines of `strings.Split(message, "\n")`, each through
   `NormalizeLine` (fingerprint.go:365), empty lines keeping their
   place. The SAME M pass — no second M knob, no re-split.
3. **N top-window frames** — the first N of
   `survivingFrames(cfg, trace)` (fingerprint.go:402): ordered
   DISTINCT surviving NORMALIZED frames, dedupe on the normalized
   text, exclusion matching the RAW line (`isExcluded`), N =
   `cfg.lines()`. The SAME pass — the top window and the strict
   window are slices of ONE sequence, so they can never disagree
   about which frames survived (the survivingFrames contract).
4. **M literals-kept message lines** — the same split, the same
   first-M walk, but through `literalsKeptLine` (NEW, sits beside
   NormalizeLine): `TrimSpace` → `ToLower` → `reSpaces` collapse —
   and NOTHING ELSE. The five masking replacements of NormalizeLine
   (`reUUID`→`<uuid>`, `reEpochMs`/`reISOStamp`→`<ts>`,
   `reHex0x`/`reHexRun`→`<hex>`, `reDuration`→`<dur>`,
   `reNumber`→`<n>`) and the quote strip (`reQuote`) DO NOT RUN:
   numbers, hex, uuids, durations, timestamps, and the three quote
   characters survive as printed. "Literals kept" means exactly
   this: case- and whitespace-insensitive, value- and quote-
   SENSITIVE. `expected 5` ≠ `expected 6`; `'OK'` ≠ `"OK"` ≠ `OK`.
5. **the first RAW frame** — the raw trace line that produced
   `survivingFrames(cfg, trace)[0]`: the pass of §3 re-run tracking
   the raw line beside the normalized one (same skip rules: blank
   after normalize, duplicate normalized, excluded raw). RAW means:
   the exact bytes of `strings.Split(trace, "\n")[i]` with ONE
   suffix `"\r"` stripped (CRLF tolerance) and NOTHING else — no
   trim, no case fold, no quote strip, no masking, no whitespace
   collapse; invalid UTF-8 preserved as bytes. The frame's printed
   line number (`shop.spec.ts:42`'s `:42`) is inside these bytes —
   that IS the "with its line number" of the canonical formula; the
   message literals of §4 keep their numbers the same way (the
   plural "line numbers" — both surfaces carry them).
6. **no surviving frame ⇒ NO FACT** — a trace-less failure, an
   all-vendor trace, an all-blank trace mints no assertion_strict
   row (the Detector contract: a result with no fact under a type
   carries no row; an empty hash never enters the registry). There
   is no "hash of the extras alone" — the extras refine a top
   identity, they are not one.

The stable key rides the boot config like every builtin (M/N/exclude
are boot-global; facts freeze at first write — the flip law).

### THE ENCODING (the S3 review's item 2)

The key sections are framed so no boundary can shift:

- **Tag**: the domain tag `"a1\n"` — assertion_strict's OWN gen-0
  tag, not v1/v2/m1 (the generation-tag law; the tag string is
  pinned by test, and slice 4a's `domainTag(type, gen)` wraps it
  when the async families land).
- **Frame**: after the tag, a fixed-width section COUNT (uint32
  big-endian), then per section a fixed-width byte LENGTH (uint64
  big-endian) followed by exactly that many bytes. Sections in the
  fixed order §1–§5: status, the M normalized lines, the N frames,
  the M literals-kept lines, the raw frame. EMPTY sections are
  still emitted (length 0) — the count and the order are constant
  per config, and a missing middle section can never be read as a
  shorter list.
- **The stored hash**: `hex(sha256(tag || frame))` — same column
  shape as every stored fact; the hash is OPAQUE (below).
- **Why fixed-width**: decimal+delimiter framings admit
  delimiter-lookalikes; the canonical's "length-prefixed" is
  satisfied unambiguously by BE binary lengths, and Go renders them
  without allocation surprises. (Decimal framing was allowed by the
  review; BE binary is the pick, pinned here so the oracle is
  exact.)

**THE ADVERSARIAL UNAMBIGUITY LAW**: distinct tuples ⇒ distinct
encodings. The gate is decode-injectivity over a fixture list that
MUST include: single/double/backtick quotes; embedded `\n` and
`\r` INSIDE section bytes; delimiter-lookalikes (a message line
whose bytes begin with length-like or count-like patterns, e.g.
`"\x00\x00\x00\x05"` or the text `12` as a whole line); multi-byte
UTF-8 (CJK, emoji, combining marks); INVALID UTF-8 (raw `0xFF`
sequences — message/trace are Go strings and can carry them);
empty-string sections beside non-empty ones; and the concatenation
class (`["ab","c"]` vs `["a","bc"]` — same concatenation, different
sections ⇒ different encodings). The test asserts: encode(tuple A)
≠ encode(tuple B) for every distinct pair, and decode(encode(t))==t
for the round trip.

**THE SUBSET-BY-CONSTRUCTION PROOF** (the property the encoding
buys): the leading sections of any strict key DECODE to exactly
top's input — same status render, same M normalized lines, same N
frames — so identical strict keys ⇒ identical top inputs ⇒
identical `top` hashes. Every assertion_strict group is therefore a
subset of exactly ONE top group, by construction, not empirically.
The oracle still CHECKS it on the corpus (below) — the proof is the
design's argument, the test is the gate.

**THE HASH IS OPAQUE**: no test, no doc, no UI asserts or displays
any property of the hash bytes beyond equality/inequality between
keys of inputs. The oracle checks KEY DETERMINATION (same input ⇒
same key; the distinguished inputs ⇒ different keys), never hash
prefixes or hex content.

### STRICTNESS IS A REFINEMENT RELATION (never a linear rank)

`DetectorType` (detector.go:56) gains `Refines []string`
(json `refines`) — the machine-readable refinement edges:
`case_top`→[`top`], `case_bottom`→[`bottom`],
`assertion_strict`→[`top`]; `top`/`bottom`/`message` carry none.
`assertion_strict` and `case_top` are INCOMPARABLE (neither's edge
set reaches the other) — the over-merge warning logic (when a
picker lands) must branch on edges, never on a rank. The existing
`Strictness` field stays as a DISPLAY label only; its doc comment
(the "Ordered loose → strict … will register above window" promise,
detector.go:78) is CORRECTED in this slice to say so — the ordering
vocabulary is a rendering hint, correctness is the edge set. The
incomparability gate: a fixture pair sharing `case_top` but
differing under `assertion_strict` (different literals, same case
stable key + signature), and the mirror pair (same literals+lines,
different case) — each type separates what the other merges.

## THE EXTENSION POINTS (the S3 review's item 3 — ALL of them)

Every site the fifth name must reach, with the ruling per site.
"The vocabulary law": the TYPE name is the bare word
`assertion_strict` (const `FPTypeAssertionStrict`,
fingerprint_types.go's const block).

1. **`BuiltinFingerprintTypes`** (fingerprint_types.go:49) — NOT
   extended. It stays the four always-computed windows (the ingest
   seeding order's core, the millions bar's builtin floor). The
   strict type is OPT-IN via enabled[] (the default-active ruling:
   top + bottom only).
2. **THE COMPUTING PATH** (named, per the review): the fifth type
   registers under its OWN sync detector — `assertion-strict`
   (kebab id, the `detectorIDRe` shape, detector.go's builtin ids
   block; NEVER the underscore spelling — ids and type names are
   different vocabularies) — `PlacementSync`,
   `Types() = [{Name: assertion_strict, Role: primary,
   Confidence: high, Strictness: "assertion", Refines: [top]}]`,
   `Needs() = {status, message, trace}` (NO stable_key — the strict
   key is unscoped), `ConfigSchema() = nil`. Its `Detect` renders
   §1–§6 per result. Compute-when-active is honored at DETECTOR
   granularity: `syncDetectorFacts` (facts.go:81) gains the skip —
   a sync detector whose registered types are ALL outside the
   caller's `ActiveSync` filter is not called at all. Stock
   projects (default active set) never pay the fifth render; the
   nil-ActiveSync callers (the legacy full set —
   `shapesOfResultTx`'s pre-facts branch) DO get it, which is
   correct there (the full set is the full set). The registry
   wiring (server/service construction) registers it third, after
   `fingerprint` and `message` (registration order = the settings
   list order).
3. **`ValidFingerprintType`** (fingerprint_types.go:66) — gains
   `FPTypeAssertionStrict` in the builtin case list (selector and
   stored-row vocabulary).
4. **`scopeAndAnchorOf` / `cfgForType`** (fingerprint_types.go:108/
   :125) — NOT extended, by design: they decompose the FOUR-window
   family (scope × anchor) and assertion_strict is not expressible
   in those knobs. Their doc comments gain the guard note.
5. **`FingerprintOfType`** (fingerprint_types.go:195) — an EXPLICIT
   `case FPTypeAssertionStrict: return AssertionStrictKey(...)`
   BEFORE the `cfgForType` fall-through (the `FPTypeMessage`
   precedent at :208). Without it the fall-through silently answers
   TOP's hash under the strict name — the regression the review
   caught; the differs-from-top gate (below) fails exactly that bug.
6. **`ResolveMatchType`** (fingerprint_types.go:221) — the concrete
   selector case list (":226") gains `FPTypeAssertionStrict`
   (returns the selector verbatim). Without it the default branch
   silently degrades a strict selector to the anchor rule.
7. **`isBuiltinWindow`** (fpolicy.go:303) — gains it. This is what
   lets enabled[] carry the name: `apply()` (fpolicy.go:597) splits
   enabled[] into ActiveTypes/PluginTypes through this predicate,
   so the strict entry lands in `cfg.ActiveTypes`, seeds at ingest
   (`MatchFailureTx` matcher.go:410 via `activeSyncTypes`), heals
   (`SeedFingerprintsIfMissing` facts.go:213), and joins the seed
   job's window units (seed_job.go:205 — a non-stock active set
   creates the `triage.detection.seed:<project>:assertion_strict`
   unit; the stock probe is unchanged).
8. **The enabled-entry validation + message**
   (fpolicy.go:271 `validateDetectionFields`) — the accepted-list
   error string names the fifth word: "top | bottom | case_top |
   case_bottom | assertion_strict | plugin:<id> | js:<g|s|p>.<slug>".
9. **`selectorWindows`** (fpolicy.go:316) — gains
   `FPTypeAssertionStrict → [FPTypeAssertionStrict]` (a primary
   spelled beside enabled[] needs itself active — the same-layer
   coherence law; the mirror `querySelectorWindows`,
   query/settings.go:335, gains it identically).
10. **`validBuiltinFallback`** (fpolicy.go:331) + the message
    (:341) — NOT gained, WITH THE REASON PINNED: the fallback must
    be "a stored fact family that always exists"; assertion_strict
    has HOLES by §6 (trace-less failures mint no fact), so a
    fallback selection could strand exactly the failures that need
    it. A policy spelling `fallback: "assertion_strict"` is the
    honest 400 naming the four.
11. **`ValidFingerprintTypes`** (fpolicy.go:353) and the
    primary/match_type error texts — the vocabulary strings gain
    the fifth word (both dialects' messages:
    `validateDetectionFields` :258 and `ParseFingerprintPolicy`'s
    match_type check :230).
12. **The suggest-entry rejection** (fpolicy.go:265) — no code
    change (the shape check already refuses every non-message
    builtin), but the message text may name that assertion_strict
    is a primary like the other windows.
13. **query/settings.go's hand-copied validator** (the HTTP 400
    surface — validateSettingValue's `FingerprintPolicyKey` case
    :321 + `validateLegacyPolicyField` :349 +
    `validateDetectionPolicyField` :392 + `isQueryBuiltinWindow`
    :324 + `querySelectorWindows` :335): `match_type` and `primary`
    accept the fifth word; `fallback` does NOT (same rule as 10,
    same message shape); `enabled` accepts it via the window
    predicate; the enabled/primary messages name it. Both packages'
    vocabularies move IN ONE CHANGE (the mirror law — the two sides
    reference each other in comments; a split would 400 on the
    query plane what the triage plane accepts).
14. **`builtinSyncTypes`** (detector.go:313) — gains
    `FPTypeAssertionStrict: true` (the nil-registry fallback table;
    hand-built test contexts resolve placement without an
    instance).
15. **`SyncFactTypes`/`SuggestTypes`** — no code change; behavior
    noted: `SyncFactTypes` (detector.go:435) now lists the fifth
    name (registration order) — its consumers are informational
    listings; the fact-COMPLETENESS probe uses `activeSyncTypes`
    (the active count — facts.go:213), which stays correct because
    the strict detector is skipped when inactive (point 2).
16. **`alternateAnchorOf`** (related.go:30) — assertion_strict
    reads as the TOP family: the default arm answers `bottom` (the
    raise chain), same as top/auto/plugin selectors. Explicit test
    (the related surface under a strict-matched defect probes the
    bottom window).
17. **OpenAPI help** (internal/server/openapi.go — the settings
    key descriptions naming the fingerprint_policy vocabulary):
    the fifth word joins the enumerations.
18. **No migration** — `fp_type` is TEXT with no CHECK (verified:
    00051's facts table, 00006's aliases; 00055 rebuilds kept TEXT)
    — the fifth value ships in code. defects/suggestions rows typed
    `assertion_strict` appear only as projects opt in.

### THE UI WARNING (scoped to the surfaces that exist)

The canonical text: "THE UI WARNS: line numbers split groups —
identical messages at different lines are different defects under
this window; the enable flow and preview say so." Today there is NO
dedicated detection-policy editor UI (the policy planes are written
through the settings KV API; verified — no fingerprint_policy
component under web/src). This slice ships the warning's CONTENT
and METADATA now, and the rendering rides the first picker:

- The warning string is pinned once in internal/triage (beside the
  type's registry entry, e.g. a `Warning` field or the Refines
  metadata rendering) so every future surface reads the same words:
  "Line numbers and literal values split groups: identical messages
  at different lines or with different values are different defects
  under assertion_strict."
- The honest-400 surfaces (point 13's messages) carry the semantics
  in their text.
- The OpenAPI description of the policy key says it.
- The enable-flow/preview RENDERING (a picker banner) is carried by
  the web settings surface that will own policy editing — recorded
  here as the boundary, not dropped: when that surface lands, it
  MUST render the pinned string for the fifth type (and for any
  type whose Refines edges it renders).

## THE ORACLES (the gates)

1. **The existing types byte-identical** (the corpus equivalence):
   `testdata/fingerprints.json` UNTOUCHED — every group still
   hashes equal under top/bottom/case_*/message, every distinct
   pair still differs, and the four windows' stored hashes are
   unchanged by the code (no fixture edits, no formula drift; the
   frozen-oracle law).
2. **The strict corpus** (NEW file
   `testdata/fingerprints_strict.json`, same JSON shape): groups
   whose inputs differ ONLY in masked-noise (paths, retry counts,
   timestamps, vendor frames) hash EQUAL under assertion_strict;
   pairs differing in a literal value, a quote style, or a line
   number hash DIFFERENT while hashing EQUAL under top (the
   strictness is exactly the extras); every strict group is a
   subset of exactly one top group (checked by decoding both keys'
   inputs — the subset oracle the canonical names).
3. **The adversarial unambiguity suite** (the encoding law above).
4. **The differs-from-top gate**: on a fixture pair with equal top
   inputs and different extras, `FingerprintOfType(cfg, reg,
   "assertion_strict", …)` differs — the exact regression a missing
   explicit branch (point 5) would produce — and both differ from
   the four windows' hashes.
5. **The incomparability gate** (the refinement-relation tests of
   the strictness section).
6. **The vocabulary gates**: enabled[]/primary/suggest/fallback
   accept/reject matrices on BOTH validation planes (triage parse +
   query KV write), including the fallback 400 and the same-layer
   coherence 400 naming the fifth word; the seed-on-enable gate (a
   project flipping enabled[] to include assertion_strict grows the
   seed unit + the marker; the heal path backfills new failures).
7. **The suite gates**: `just testf Fingerprint`/`Detector`/
   `Facts`/`Policy` (internal/triage) + the query settings tests +
   `just build`; full suites once, post-review, per the lane law.

## What does NOT change

- The four windows' formulas, tags, and stored bytes (oracle 1).
- The park/fallback machinery (slice 4a — this slice adds no
  unavailability path; assertion_strict is sync and always
  computable when active).
- The policy planes' shape, the dialects, the resolution chain
  (only vocabulary entries extend).
- No schema migration of any kind.
