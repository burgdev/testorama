# Triage signature UX: tunable message lines, match confidence, transparent + editable signatures

## Why

User workshop 2026-11-04 on the fingerprint model (shipped in
add-triage-defects): the hash is opaque ("no mystic" wanted), matching
is binary, and over-merged defects cannot be split. The normalized
lines already contain everything needed to generate concrete regexes —
surface them.

## What Changes

### 1. Tunable signature shape

`MessageLines` joins `TraceLines` in FingerprintConfig (default 1:
first line of the message — the current behavior; raise for
multi-line assertion styles). triage.yaml + env, per project.

### 2. Match confidence tiers

- **Full** (message + trace normalized-identical): auto-attach the
  occurrence, suppress re-triage — today's behavior.
- **Message-only** (same normalized message, different surviving trace
  frames): create a SUGGESTION only, marked `confidence: medium`; never
  auto-attach. The suggestion links both defects' contexts so a human
  merges in one click when it is the same failure.
Empty-trace results simply match on the message tier.

### 3. Signature transparency + editable patterns

- The normalized signature lines are STORED on the defect/suggestion
  (alongside the hash).
- Every normalized line round-trips to a concrete regex: `<n>` ->
  `\d+(?:\.\d+)?`, `<uuid>` -> the UUID pattern, `<ts>` -> epoch|ISO
  alternatives, `<hex>` -> `0x…|long-hex-run`, `<dur>` -> the duration
  pattern. One generated regex for the message, one for the trace
  frames (ordered).
- The UI shows an info popover per defect/suggestion: the normalized
  signature, the generated regexes, recent matching examples — the
  fingerprint explained in plain sight.
- The generated regex is EDITABLE per defect: save an override ->
  re-match that defect's occurrences (split = narrow the regex; merge =
  broaden it or hand-link). The computed fingerprint remains the
  automatic default; overrides are explicit, audited, and visible.

#### Override ownership (the no-resurrection rule)

An override REPLACES the computed fingerprint for that defect — never
  supplements it. Matching order: manual overrides first (by regex),
  computed fingerprints after. A defect with `match_source: override`
  is never touched by the default fingerprint matcher, and its old
  fingerprint becomes UNCLAIMED — failures matching the abandoned
  shape produce fresh suggestions (never auto-attached back to the
  overridden defect). On overlap, override precedence wins: the human
  edit is authoritative. This makes split and merge both safe:
  narrowing cannot be resurrected by the automatic runner; broadening
  absorbs future would-be suggestions without duplicates.

### 4. External-failure stance (documented, no code change)

External errors (db connection lost): noise normalizes and vendor
driver frames are excluded, so the caller chain usually stabilizes;
genuinely differing stacks over-split by design — one human merge.

### Explicitly not (deferred)

- Allure categories.json ingestion — marginal triage value over
  fingerprints + scope defects; revisit only with a concrete use case.

## Impact

Zones: internal/triage (signature storage, tier matching, regex
generation + override re-match), migrations (signature lines column +
pattern override on defects — next free number), the triage API
payloads, web/TUI triage surfaces (popover + editor — rides the web
wave's queue after the settings IA), docs. Sequenced behind the current
web wave deadline work.
