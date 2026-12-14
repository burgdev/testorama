# web-ui-defects Specification (delta)

## MODIFIED Requirements

### Requirement: Fingerprint matching on ingest

Failures SHALL fingerprint-match existing defects (attach the occurrence, suppress
re-triage) or produce triage suggestions; matching is conservative by default.
The signature SHALL be `status + first M message lines + the anchored window of
N distinct surviving trace frames` (M configurable via `fingerprint.message_lines`,
default 1; N via `trace_lines`, default 3). The anchor SHALL be `top` (the first
N surviving frames, default for both statuses), `bottom` (the last N surviving
frames, the raise chain), or `auto` (broken -> bottom, failed -> top), resolved
per project through the fingerprint knob planes. The case stable key SHALL NOT
enter the fingerprint hash by default (the owner's ruling: "Do not use test
cases in the fingerprint"); the `case_scoped` knob restores the historical
case-keyed hash. The bottom-anchored window SHALL also be computed and stored as
the `rootCause` signature (informational, never the matching key unless the
anchor knob selects bottom). Two failures with the same raise chain but a
different first message line and different entry frames SHALL remain different
fingerprints under every anchor (no merge-by-message-normalization default; the
conquest-vs-orthanc ruling: "I agree with the two different paths it should be
two defects"). Matching SHALL run in order: tier-0 custom patterns first (by
regex, full confidence — priority then created_at among customs), per-defect
pattern overrides second (by regex, full confidence — subsumed into tier-0 by
the custom-patterns migration), computed fingerprints third (message + trace
normalized-identical under the effective anchor, full confidence), then the
message-only tier (same normalized message lines, different surviving trace)
which SHALL only produce a `confidence: "medium"` suggestion linked to the
candidate defect — never an auto-attach. A custom pattern with a referenced
target and `auto_merge` off SHALL likewise produce a suggestion on the target
(the confirm gate; for a SUPPLEMENT-mode custom the computed `match` link
STILL lands on the computed defect — the suggestion is the target's, and
confirming it writes the `custom`-kind link, never a match steal);
`auto_merge` on attaches directly. Failures with no
surviving trace frames SHALL participate via the message-only tier. An inactive
custom target or defect SHALL be skipped; a target merged away SHALL re-point
its custom to the survivor at merge time; a muted target still attaches. A
custom or override SHALL NOT be shadowed by the computed fingerprint it
replaces: its abandoned shape is unclaimed and failures of it SHALL produce
fresh suggestions (the no-resurrection rule). On overlap between a custom, an
override, and a computed fingerprint, the custom SHALL win (priority), then the
override, then the computed. Every `match`-kind write SHALL consult the
result's current holder: live paths (the ingest stamp, the consumer, the
confirm verbs, the generic backfill) SHALL keep an existing foreign primary —
a tier-0 routing records its visibility as a `custom`-kind evidence link
instead — and ONLY the re-triage pass and the custom-pattern backfill SHALL
move the primary (delete-then-attach, both sides recounted).

#### Scenario: Recurring failure

- **WHEN** the same failure signature arrives in a later test run
- **THEN** the result attaches to the existing defect and renders as a known failure

#### Scenario: The same failure shape across cases is one defect by default

- **WHEN** two different cases fail with the same status, message lines and anchored trace frames
- **THEN** both results attach to the same defect (the stable key is not in the hash)
- **AND** a deployment that turns `case_scoped` on splits them again (the historical shape)

#### Scenario: The anchor moves the trace window, never the message

- **WHEN** a project selects the bottom anchor and eleven per-test failures share one raise chain with per-test entry frames
- **THEN** their fingerprints collapse onto the message line's namespaces (2 defects for the conquest-vs-orthanc shape)
- **AND** the first message lines still split different namespaces (bottom never normalizes the message away)

#### Scenario: Auto anchors by fail type

- **WHEN** a project selects the auto anchor and the same suite fails with broken (infra) and failed (assertion) variants of the same shape
- **THEN** the broken variants match on their bottom (raise-chain) window and the failed variants keep their top (failing-line) window

#### Scenario: Message-only match suggests a merge

- **WHEN** a failure shares the normalized message with an active computed defect but the surviving trace frames differ
- **THEN** a suggestion opens with `confidence: "medium"` and the candidate defect linked, carrying both contexts
- **AND** the occurrence is not attached until a human confirms (one-click merge: attach + case link, no fingerprint rewrite)

#### Scenario: Override splits an over-merged defect

- **WHEN** a human saves a narrowed pattern override on a defect
- **THEN** occurrences the pattern no longer matches are detached and re-enter the matching order as fresh suggestions
- **AND** future failures of the abandoned fingerprint shape produce suggestions instead of re-attaching

#### Scenario: A custom pattern outranks the computed signature

- **WHEN** an incoming result matches a tier-0 custom (replace mode) whose target differs from the defect its computed fingerprint would name
- **THEN** the result attaches to the custom's target and the computed match is suppressed

#### Scenario: A supplement-mode custom keeps both

- **WHEN** a supplement-mode custom with `auto_merge` on matches a result whose computed fingerprint names a DIFFERENT defect than the custom's target
- **THEN** the computed `match` link lands on the computed defect and a `custom`-kind link lands on the target; clearing the custom releases only the `custom` link

#### Scenario: A supplement-mode custom with auto_merge off gates its target

- **WHEN** a supplement-mode custom with `auto_merge` off matches a result whose computed fingerprint attaches to the computed defect
- **THEN** the computed `match` link lands AND an open suggestion names the custom's target (proposed by the custom, medium confidence)
- **AND** confirming that suggestion writes the target's `custom`-kind link — the computed defect keeps its `match` link (never a steal)

#### Scenario: Live matching never steals a primary

- **WHEN** a tier-0 custom routes a result another defect already holds the `match` link of (a replayed consumer event, the generic backfill)
- **THEN** the existing primary stays and the routing lands as a `custom`-kind evidence link — never a constraint error, never a retry-forever poison pill

### Requirement: Signature transparency and editable patterns

Defects and triage suggestions SHALL store the normalized signature lines
(status, message lines, ordered trace frames) alongside the hash, and the API
SHALL expose them plus the generated concrete regex pair (message regex; ordered
trace regex) round-tripped from the stored lines: `<n>` numbers, `<uuid>`,
`<ts>` epoch|ISO, `<hex>`, `<dur>` duration tokens each expand to a concrete
value pattern matching raw failure text. Each defect SHALL carry a recorded
`match_source` (`computed` | `override`; the CHECK constraint is unchanged).
The migration SHALL NOT reset it: `override` marks a defect whose own
computed shape a replace custom abandoned. It is set on the ORIGINAL target
at create time (and on a supplement-to-replace edit), and cleared when no
active replace custom originally targeted it (or on a replace-to-supplement
edit); a merge re-point does NOT flip the survivor (the survivor's own
legitimate fingerprint stays live); supplement-mode targets stay
`'computed'` — the computed tier, the message-only tier and the
alias claim gate all key on this value, and resetting it would resurrect the
old fingerprint the override meant to abandon (the no-resurrection rule).
Their pattern lives on in `custom_patterns` — the pattern row is the
provenance — and the `override_*` columns retire. The editable pattern surface
SHALL be custom patterns (tier-0 routing rules, replace or supplement with a
reference; standalone customs create their pattern-born defect in the same
transaction — fp_type per the pattern's column, fingerprint = the normalized
pattern hash, signature = the pattern's normalized lines, `message_key` empty so
the message-only tier never sees it; editing a standalone custom's regex
rehashes the defect's fingerprint/signature in the same transaction). The
per-defect endpoints (`PUT`/`DELETE /defects/{id}/pattern`) SHALL delegate to
custom-pattern upserts and be deprecated in OpenAPI after the migration;
project-level customs live at `/projects/{id}/custom-patterns` (CRUD, dedup 409
on an identical active pattern, mandatory preview —
`POST /projects/{id}/custom-patterns/preview` (the defect-scoped
`/defects/{id}/pattern/preview` stays as a delegating alias) — with the
breadth confirm above 10% of the project's failures), and every authoring verb SHALL be audited.
A broadening save resolves the open suggestions it covers (a bounded set, never
a backfill) and does not touch attached results.

#### Scenario: The popover explains the fingerprint
- **WHEN** a defect created from a fingerprint suggestion is read
- **THEN** its payload carries the stored signature, the generated regex pair, and `matchSource`
- **AND** the generated regexes match fresh raw messages/traces of the same failure shape under noise

#### Scenario: Broadened override absorbs without duplicates
- **WHEN** a human broadens a defect's override to cover a shape with an open suggestion
- **THEN** the covered suggestion resolves confirmed and future failures of that shape attach via the override without opening duplicates

#### Scenario: A standalone custom pattern

- **WHEN** a user creates a custom pattern without a signature reference
- **THEN** a pattern-born defect is created in the same transaction, and the
  next matching incoming result attaches to it

#### Scenario: A migrated override defect is not matched by its old shape

- **WHEN** a defect whose override was migrated into a replace-mode custom
  recurs with the abandoned fingerprint shape
- **THEN** it is not attached and produces a fresh suggestion (the
  `match_source='override'` gate survives the migration)

### Requirement: Pattern edits re-triage existing results

Saving a defect pattern edit SHALL narrow synchronously: the defect's own
non-matching occurrences detach (bounded — never a project-wide scan by
default), and released occurrences re-resolve through the matching order as
fresh suggestions, releasing both occurrence links and fingerprint aliases;
first-match stamps stay frozen (the snapshot law), both sides' counters
recompute, and unaffected results are no-ops. The prior synchronous
project-wide rescan on every save is RETIRED (the owner's ruling: "usually no
backfill on pattern change") in favor of an opt-in long-running backfill: the
chunked, resumable job (`/projects/{id}/custom-patterns/{pid}/backfill` with
status and cancel) runs below consumer priority. Patterns SHALL carry
`match_count` and `last_matched_at`; the preview reports the historical match
count; a pattern with zero matches shows the backfill call to action.

#### Scenario: A pattern change moves an occurrence

- **WHEN** the optional backfill runs for an edited pattern that now
  matches a failure that belonged to another defect with lower rank
- **THEN** the occurrence moves to the edited defect, both sides'
  counters recompute, and the original first-match stamps are unchanged

#### Scenario: The no-backfill default

- **WHEN** a custom pattern is created and results that would match it already
  exist
- **THEN** those existing results are untouched until the optional backfill
  runs; only new incoming results attach

## ADDED Requirements

### Requirement: Manual secondary defect links

A user SHALL attach a second defect to a result by hand (`POST
/results/{id}/defects`, detach via DELETE; triage role, audited) while automatic
matching keeps choosing one `match` link (at most one per result, enforced by a
partial unique index). Custom supplement links carry their own `custom` kind.
Re-triage SHALL move only the `match` link; `manual` and `custom` links survive.
The frozen first-match stamp (`test_results.defect_id`) is never rewritten; the
primary is read from the link kind. Tree grouping picks the primary; occurrence
recounts and auto-verify/reopen evidence count `match` links only — and the
same ruling governs EVERY occurrence surface (deliberate, review fix 12): the
defect's occurrence evidence list, the timeline's occurrence counts, the
case-runs case set, the query grammar's `testcase`/`testrun` filters, the
snapshot boundary tie and the fingerprint-claims seeding all count `match`
links only, because manual/custom rows are evidence — their surface is the
result's defect-links list (the primary first, then the evidence rows).
The `link_kind` migration SHALL name the row matching `test_results.defect_id` the
`match` (else the earliest `created_at`) and mark all other pre-existing rows
`manual`.

#### Scenario: The manual secondary survives re-triage

- **WHEN** a result carries a manual secondary link and re-triage moves its
  primary to another defect
- **THEN** the manual link survives the move and the occurrence recount stays
  keyed to the primary
