# triage-defects delta — add-triage-fingerprint-scope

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
two defects"). Matching SHALL run in order: per-defect pattern overrides first
(by regex, full confidence), computed fingerprints second (message + trace
normalized-identical under the effective anchor, full confidence), then the
message-only tier (same normalized message lines, different surviving trace)
which SHALL only produce a `confidence: "medium"` suggestion linked to the
candidate defect — never an auto-attach. Failures with no surviving trace frames
SHALL participate via the message-only tier. An overridden defect SHALL NOT be
matched by its computed fingerprint: its abandoned shape is unclaimed and
failures of it SHALL produce fresh suggestions (the no-resurrection rule). On
overlap between an override and a computed fingerprint, the override SHALL win.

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

## ADDED Requirements

### Requirement: Fingerprint knob planes and the flip law

The fingerprint's `case_scoped` and `signature_anchor` knobs SHALL resolve per
project at project > global (the settings-plane house pattern; the project
override wins): global = the `triage.fingerprint` settings row (partial JSON
object, strict unknown-key parse; a corrupt row logs loudly — rate-limited, one
line per plane per window, never per failed result — and falls back to the
next plane, never a 500), project = the `project_settings.fingerprint_policy`
key (partial object, absent fields inherit, shape-validated on write). The
global row's admin write surface today is the generic `PUT /api/v1/settings`
(admin, audited); a dedicated validated editor route is deferred (the
resolution-policy editor precedent is the follow-up; ledgered there).
triage.yaml / env values (`fingerprint.case_scoped`,
`fingerprint.signature_anchor`) SHALL seed the global row once at boot when
explicitly configured; an admin-set row always wins. Defaults SHALL be
`case_scoped: false` and `signature_anchor: "top"` (both statuses).

Because fingerprints are computed at ingest and stored on defects and
suggestions, a knob flip SHALL NOT version-cut: new-formula results must never
silently over-split existing defects. A flip SHALL be completed by the
admin recompute pass (`testorama admin fingerprint-recompute`): every stored
fingerprint, signature and message key is recomputed from each defect's seed
result (its earliest occurrence) under the current effective config; the pass
writes NOTHING for rows whose recomputed identity is unchanged (a free re-run
bumps no updated_at), and OVERRIDDEN defects keep their dormant stored
identity (their earliest occurrence post-merge can be the merged source's;
rewriting the dormant columns from it would leave ClearPatternOverride
restoring the wrong shape — they are skipped and counted in the report). Open
fingerprint suggestions are re-keyed the same way; a row whose recomputed
identity an ACTIVE computed defect now owns SHALL resolve confirmed with its
result attached and its case linked (the absorb-attach shape — had the
failure arrived under the current formula it would have attached, and
attachTx's suppress rule would have resolved the row); colliding open rows
fold into the EARLIEST row by first_seen (id as tiebreak; occurrences summed,
last-seen maxed, the survivor keeping its own defect pointer and inheriting
the folded row's only when it has none). Two defects that collapse onto the
same recomputed fingerprint SHALL NOT auto-merge: matching prefers the
ordered first (known > new > fixed, oldest first) and the twin stays for a
human merge. The pass SHALL be idempotent, chunked, per project or global,
and SHALL report recomputed / skipped (seedless, overridden) / folded /
absorbed counts. The identical portable SQL SHALL run on both SQLite and
Postgres.

The upgrade flip SHALL NOT be silent (the formula stamp): a settings row
`triage.fingerprint.formula` SHALL carry the formula generation the stored
fingerprints speak. A fresh database (no defects) is stamped `v2` at boot; a
database WITH defects and no stamp SHALL warn on EVERY boot, naming
`testorama admin fingerprint-recompute`, until the pass runs; every completed
recompute pass stamps the row. Boot-log surface only (no UI).

#### Scenario: The flip never silently over-splits

- **WHEN** an upgrading deployment flips from the historical case-scoped hash to the unscoped default and runs the recompute
- **THEN** stored defects match new results again (recomputed under the new formula) and the report states what moved
- **AND** two case-split defects that collapse onto one fingerprint both remain defects until a human merges them

#### Scenario: The upgrade flip is never silent (the formula stamp)

- **WHEN** a database carrying defects boots without the `triage.fingerprint.formula` marker
- **THEN** the boot log warns on every boot, naming `testorama admin fingerprint-recompute` (a fresh database is stamped at first boot and never warns)
- **AND** a completed recompute stamps the marker; the next boot is silent

#### Scenario: A twin merge lands the occurrences in the survivor

- **WHEN** three recompute-collapsed twins share one fingerprint and a human merges the middle twin into the newest survivor
- **THEN** the merge answers already-covered (the survivor's pattern already covers the source's shape) and the detached occurrences attach to the SURVIVOR
- **AND** the ordered-first twin never claims them by shared fingerprint (the survivor is pinned; the source still voids)

#### Scenario: A corrupt global row never breaks matching

- **WHEN** the `triage.fingerprint` settings row holds junk
- **THEN** the row is ignored with a loud (rate-limited) log and the next plane (project override, then defaults) answers

### Requirement: The registry bulk MERGE verb

The defect registry's bulk bar SHALL offer one Merge verb for a multi-selection
of two or more defects in open or fixed states: the triager picks the survivor
(one of the selected), and each other selected defect merges into it through
the atomic merge flow (pattern broadened or its honest reason stated, source
voided, occurrences re-enter and attach to the survivor, optional retire),
landing every occurrence in the survivor. The verb SHALL state its consequence
before it fires (the strip copy names the survivor and that the non-survivors
stop matching). A selection of medium-confidence message-tier suggestions
(merge candidates with a linked defect) SHALL get the same Merge verb: each
row confirms as the one-click merge (attach + case link, no fingerprint
rewrite) behind a consequence strip. Plain fingerprint misses and verify rows
SHALL NOT offer Merge (nothing to merge into); a mixed defects-plus-suggestions
selection SHALL refuse honestly, as before.

#### Scenario: Many defects land in one survivor

- **WHEN** a triager selects three defects, picks the survivor and confirms the merge strip
- **THEN** the two non-survivors are voided and their occurrences attach to the survivor — a broadened survivor claims them through its fresh override, an already-covered survivor is PINNED them (recompute-collapsed twins share the survivor's fingerprint and matching alone would prefer the ordered-first twin), and only a non-representable union (opposite wildcards, a patternless target) re-enters triage with the honest reason stated
- **AND** the copy states the consequence first, names the survivor, and contains no em-dash

#### Scenario: Message-tier suggestions merge in bulk

- **WHEN** a triager selects three medium-confidence suggestions and fires Merge
- **THEN** each attaches its occurrence and links its case to its own candidate defect
- **AND** no fingerprint is rewritten anywhere

### Requirement: The root-cause signature surface and fast merge

The bottom-anchored root-cause window SHALL be stored on every defect and suggestion
(`signature.rootCause`, informational — never the matching key unless the anchor knob
selects bottom) and hashed into an indexed `root_cause_key`. The defect detail SHALL
answer the shared-by-root-cause group (`rootCauseGroup`: the other mergeable defects
sharing the key, capped with honest totals, visibility-gated, plus the count of open
suggestions riding the chain). The signature card SHALL render the root-cause lines as
info and, when twins exist, offer FAST MERGE: one verb (behind a two-step confirm —
merges are always T2) merges every listed twin into THE VIEWED DEFECT (the context is
the pick) through the atomic merge flow; the merged pattern keeps them attached going
forward, and open suggestions the pattern covers absorb while the rest stay queued.

#### Scenario: Eleven tests, one raise chain

- **WHEN** a triager opens a per-test defect whose root-cause group lists the other tests failing on the same raise chain
- **THEN** the card names the twin count and the open suggestions riding the chain
- **AND** fast merge lands every twin's occurrences in the viewed defect, stating the consequence before it fires
