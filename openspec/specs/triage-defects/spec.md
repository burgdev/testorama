# triage-defects Specification

## Purpose
TBD - created by archiving change add-triage-defects. Update Purpose after archive.
## Requirements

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



### Requirement: Mute with reason and expiry
Mutes SHALL carry reason + expiry (manual or defect-driven), be visible in the UI-facing
APIs, and lift automatically on expiry or defect resolution.

#### Scenario: Defect-driven mute lifts
- **WHEN** a defect transitions to fixed
- **THEN** mutes it drove are lifted and affected cases re-evaluate on the next run



### Requirement: Signature transparency and editable patterns
Defects and triage suggestions SHALL store the normalized signature lines
(status, message lines, ordered trace frames) alongside the hash, and the API
SHALL expose them plus the generated concrete regex pair (message regex; ordered
trace regex) round-tripped from the stored lines: `<n>` numbers, `<uuid>`,
`<ts>` epoch|ISO, `<hex>`, `<dur>` duration tokens each expand to a concrete
value pattern matching raw failure text. Each defect SHALL carry a recorded
`match_source` (`computed` | `override`); a pattern override SHALL replace (never
supplement) the computed fingerprint, be editable per defect via the triage API
(`PUT`/`DELETE /defects/{id}/pattern`), trigger a re-match of the defect's
occurrences on save (split = narrow, merge = broaden, absorb open suggestions it
covers), and be audited.

#### Scenario: The popover explains the fingerprint
- **WHEN** a defect created from a fingerprint suggestion is read
- **THEN** its payload carries the stored signature, the generated regex pair, and `matchSource`
- **AND** the generated regexes match fresh raw messages/traces of the same failure shape under noise

#### Scenario: Broadened override absorbs without duplicates
- **WHEN** a human broadens a defect's override to cover a shape with an open suggestion
- **THEN** the covered suggestion resolves confirmed and future failures of that shape attach via the override without opening duplicates



### Requirement: Evidence-based verification as a layered policy

The platform SHALL resolve one resolution policy per defect at
global > space (future) > project > per-defect override, merging
field-wise (`mode`, `n`, `withinDays`; absent fields inherit the next
plane; the built-in default is `occurrence` with `n` 3) and SHALL
state the source of every field on the effective read. Modes: `manual`
SHALL never auto-verify; `occurrence` SHALL verify a fixed defect
after N consecutive non-occurrences after `fixed_at` (explicitly
linked defects: N runs whose latest attempt of every linked case is
green; scope defects: N runs matching the scope with no
fingerprint/override match), where an occurrence resets the evidence
and a run exercising only part of the linked set or a flaky pass is
neutral; `quietWindow` SHALL keep the legacy rule (linked cases all
green after `fixed_at` / no scope-matching failure for the window).
The verify transition's triage row SHALL carry the policy snapshot
(mode, N, source). Fixing SHALL stay manual; the state machine and
written transitions are unchanged.

#### Scenario: N consecutive greens verify
- **WHEN** a defect with linked cases is fixed and the following three runs exercise every linked case with a green latest attempt
- **THEN** the sweep verifies it and the triage row names the rule (`occurrence policy N=3 (source: …)`) and the evidence

#### Scenario: A red run resets the streak
- **WHEN** a linked case fails in a run after `fixed_at`
- **THEN** the evidence count restarts (recurrence reopens the defect; a re-fixed defect needs N fresh greens)

#### Scenario: The bound surfaces, never flips
- **WHEN** the policy carries `withinDays` and the bound passes without N evidence runs
- **THEN** the defect stays fixed-unverified and exactly one `kind: "verify"` queue row surfaces for a human decision; confirming verifies, dismissing keeps waiting, and the row never re-mints on the same fix

#### Scenario: Per-field inheritance
- **WHEN** the global plane sets `quietWindow` and the project sets only `n`
- **THEN** the effective policy is quietWindow with the project's n, and the effective read names each field's plane

#### Scenario: Legacy window keeps working
- **WHEN** a deployment configured `verify_window_days` (triage.yaml or env)
- **THEN** boot maps it to the global quietWindow policy once (an admin-set row wins) and the legacy behavior is unchanged



### Requirement: Human re-open exempts a defect from auto-verify

The platform SHALL exempt a defect from automatic verification for its
lifetime when a human-in-origin actor (any actor other than the
system's own recurrence automation and plugins) re-opens it
(fixed/verified → known). The exemption SHALL survive the next fixed
transition and SHALL end at a verified or invalid transition; a
system-driven recurrence re-open SHALL never pin it. The exemption
SHALL be stated on the defect's effective-policy read.

#### Scenario: Automation never fights the human
- **WHEN** a human re-opens a verified defect and it is later fixed again with N green runs
- **THEN** the sweep leaves it fixed (exempt) until a human verifies or voids it

#### Scenario: The system reopen does not pin
- **WHEN** a recurring failure re-opens a fixed defect through the consumer
- **THEN** the defect is not exempt and a later fix can auto-verify



### Requirement: Resolution policy surfaces

The platform SHALL expose the effective policy with per-field
provenance per project (and per defect through the defect detail),
per-defect overrides via the defects API, the global policy via an
admin-validated surface (stored as the `triage.resolution` settings
row), and the project layer via the project settings KV
(`resolution_policy`, shape-validated). Policy writes SHALL refuse
unknown fields and out-of-bounds values naming the accepted shapes;
corrupt stored rows SHALL fall back to the next plane loudly (log),
never 500.

#### Scenario: The defect view names the source
- **WHEN** a defect detail is read
- **THEN** the payload carries the effective policy, the headline source, the raw override, and the exemption flag

#### Scenario: Junk refuses honestly
- **WHEN** a policy write carries an unknown field, an unknown mode, or n outside 1-50
- **THEN** the write refuses with a 400 naming the accepted vocabulary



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



### Requirement: One runs surface for every defect kind

Defects, suggestions and mutes SHALL render their test-run listing
through one shared surface (the same grouping toggle with its persisted
preference, the same row grammar, the same counters); a suggestion is
a defect that is not confirmed yet, and the surfaces SHALL NOT fork.
The suggestion rides the queue-occurrences lane scoped to runs; the mute
rides its case's result history with cursor-complete pagination (no
silent caps).

The surface's polish laws (fix-ui-polish): the row carries no visible
status word (the shape-coded icon carries it in title/aria); the res_
id renders inside the row's expanded panel, never at list level; the
transient 'attached' mark reads the accent family, never the amber
diff mark; under By test name the branch chip leads the row's chips;
the tool row reads the loaded summary 'N test runs · N tests' with
'loaded so far' while a page remains, and carries Expand all /
Collapse all quiet verbs acting on the visible groups; the dead vs
reads text-muted with no opacity overlay; and the whole listing is a
keyboard tree (role=tree, one roving tab stop, bands level 1 and rows
level 2) where ↑/↓ walk the visible stops, →/← expand and collapse,
Home/End land on the ends, and Enter opens (a band toggles, a row
follows its result link).

#### Scenario: A suggestion beside a confirmed defect

- **WHEN** a user opens the runs tab of a suggestion and of a confirmed
  defect over the same data
- **THEN** both render the identical surface grammar (toggle, group
  headers, row columns, chips) with only the subject copy differing

#### Scenario: The row anatomy under the polish pass

- **WHEN** a failure row renders at list level
- **THEN** its status word is absent from the visible row and rides
  the status icon's title and aria-label
- **AND** no res_ id renders at list level; expanding the row shows
  the full result id in its panel

#### Scenario: The keyboard tree

- **WHEN** the listing has focus and the user presses arrow keys
- **THEN** ↑/↓ move focus between the visible group bands and rows,
  →/← expand and collapse them, and Enter opens the focused stop
  (a band toggles its group, a row opens its result in the run report)



### Requirement: Pattern edits re-triage existing results

Saving a defect pattern edit SHALL kick a re-triage pass that replays
the project's failed and broken results through the updated matcher:
unattached matches attach, occurrences the override now outranks move,
first-match stamps stay frozen (the snapshot law), and unaffected
results are no-ops. A save arriving while a pass runs SHALL mark it
dirty and trigger a full rescan; the pass exposes progress and supports
a manual re-run.

#### Scenario: A pattern change moves an occurrence

- **WHEN** an edited pattern now matches a failure that belonged to
  another defect with lower rank
- **THEN** the occurrence moves to the edited defect, both sides'
  counters recompute, and the original first-match stamps are unchanged



### Requirement: The defects registry filters structurally

The defects registry SHALL carry both the text search and the
structured filter (the unified TorFilter), including a test-run
dimension listing only one run's defects.

#### Scenario: Only defects from one test run

- **WHEN** the owner filters the registry to a specific testrun
- **THEN** only defects with occurrences in that run are listed



### Requirement: The run page carries a Defects tab

The test run page SHALL show a Defects tab listing only the defects
related to that run: a master-detail whose left plane carries the
defects-context structured filter (status/category/testcase/testrun)
scoped `testrun==<this run>`, the run's defect rows, and the
merge-candidate suggestions into this run's defects; selecting a
defect shows all tests with that defect in this run in the right
plane. Each row keeps an open-the-defect-page affordance.

#### Scenario: Opening a test run

- **WHEN** the owner opens a test run and picks the Defects tab
- **THEN** the tab lists that run's defects and no others, with the
  structured filter scoped to the run

#### Scenario: The structured filter narrows within the run

- **WHEN** the viewer adds `status==known` on the tab's filter
- **THEN** the tab's defect rows narrow to this run's defects with
  that status (the run scope stays ANDed)



### Requirement: Filter popups never clip behind the rail

Quick-filter popups on the defects surface SHALL render above the
navigation rail at every viewport tier.

#### Scenario: The Category popup opens

- **WHEN** the owner opens the Category quick filter
- **THEN** the popup is fully visible, overlapping the rail, never
  clipped by it



### Requirement: Defect deep links stay open beyond the registry's pages
A defect-detail URL (the report's Defects tab links, pasted links, bookmarks) SHALL open
the defect's detail pane regardless of whether the defect appears in the registry feed's
loaded pages — the URL is the truth; registry page caps, searches and filters never clear a
defect id the route names.

#### Scenario: A defect past page one of the registry

- **WHEN** a defect beyond the registry's first open/closed pages is
  deep-linked (the report's Defects tab row on a registry with more
  than one page)
- **THEN** the defect's detail pane opens; the selection is not
  cleared by the registry feed landing

### Requirement: The triage queue carries a run dimension

The queue endpoint (`GET /triage/queue`) SHALL scope its feed to a test
run on `?testrun=<id>`: a fingerprint-kind suggestion is in the run iff
a failed/broken result of the run carries its fingerprint (computed
under the project's effective config — the matcher's own tier-2 law,
never a stored-hash-only guess), and a scope-kind suggestion iff its
case carries a failed/broken result in the run. Each run-scoped row
SHALL answer `runOccurrences` (how many of the run's failures ride it)
alongside its whole-history occurrence counter, and a run with no
failures SHALL answer the honest empty list. The dimension composes
with the existing state/kind/category filters and the visibility
boundary (an invisible run is the same honest empty list).

#### Scenario: The failing run's pending suggestions

- **WHEN** a run's failures fell to the fingerprint-miss tier and the
  queue is read with `?testrun=<that run>&state=open`
- **THEN** the feed lists exactly the open suggestions whose
  fingerprints the run's failures carry, each with `runOccurrences`
  counting the run's own failures on that suggestion

#### Scenario: The confirmed defect's suggestion never appears

- **WHEN** a run's failure attached to a confirmed defect at ingest
  (tier 1/2 attach, no suggestion minted)
- **THEN** the run-scoped open feed does not list it (attachment
  suppresses re-triage; there is no row to scope)

#### Scenario: A green run answers empty

- **WHEN** the queue is read with `?testrun=` naming a run without
  failed/broken results
- **THEN** the feed is the honest empty list




### Requirement: The pattern web surface (popover, editor, merge, split)
The defects view SHALL surface the defect-signature model on the existing
triage API, without modals: popovers and inline confirm strips only.

- **The signature popover** SHALL render, per defect AND per triage
  suggestion, the stored normalized signature lines (status, message
  lines, trace frames), the generated message/trace regex pair (from the
  defect payload, or generated client-side from the suggestion's stored
  lines), recent matching examples, and a plain-language token legend
  (`<n>` numbers, `<uuid>`, `<ts>`, `<hex>`, `<dur>` durations).
- **The pattern editor** SHALL offer the editable regex pair prefilled
  from the defect's current effective pattern (override when set, else
  generated); save SHALL PUT `/defects/{id}/pattern` with the consequence
  stated in an inline confirm (rows that fall out re-enter triage as
  fresh suggestions; open suggestions the pattern covers are absorbed;
  while overridden the computed fingerprint is unclaimed); clear SHALL
  DELETE the override with its consequence stated (computed matching
  returns, previously split occurrences are never silently re-merged).
- **Split preview**: while editing, the editor SHALL preview which recent
  occurrences would re-enter triage under the draft pattern, evaluated
  against each occurrence's real failure text (the per-result document
  endpoint), before any save.
- **Merge**: the message-tier suggestion's one-click merge SHALL be
  surfaced in the queue lane (the confirm endpoint: attach + case link,
  no fingerprint rewrite) with copy stating exactly that; a
  merge-two-defects action SHALL compose the override API (broaden the
  target's pattern to cover the source's shape, then void the source's
  pattern so its occurrences re-link and its abandoned fingerprint stays
  unclaimed per the no-resurrection rule), with the composition stated
  in the confirm copy.
- **match_source visibility**: overridden defects SHALL carry a marker in
  the registry and the detail pane, with the popover explaining
  precedence: overrides match first, computed fingerprints after; the
  human edit is authoritative.

#### Scenario: The popover explains the fingerprint in the UI
- **WHEN** a maintainer opens the signature popover on a defect or a fingerprint suggestion
- **THEN** the stored signature lines, the generated regex pair, and recent examples render, and no modal is used

#### Scenario: The editor round-trips the override API
- **WHEN** a maintainer narrows the pattern and confirms the inline save strip
- **THEN** the client PUTs the override, states how many previewed rows will re-enter triage, and toasts the server's detached/absorbed counts
- **AND** clear DELETEs the override back to computed matching

#### Scenario: Merge two defects composes the override API
- **WHEN** a maintainer merges defect A into target B
- **THEN** B's pattern is broadened to cover A's shape first, then A's pattern is voided so its occurrences re-match (attaching to B where the broadened pattern claims them) and A's abandoned fingerprint stays unclaimed
- **AND** the queue's message-tier merge reuses the suggestion confirm endpoint and never rewrites the fingerprint
