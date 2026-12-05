# plugins Specification (delta)

## ADDED Requirements

### Requirement: A plugin proposes tier-0 rules and never activates them

The system SHALL land every rule a plugin answers to `detector.rules`
as a row of the existing `custom_patterns` table per project, with the
lifecycle `proposed`, the provenance `proposed_by = plugin:<id>`, the
plugin's `rule_key`, and `content_hash` the SHA-256 of the proposed
regex pair, identified uniquely among plugin-origin rows (`proposed_by <>
''`, a partial unique index: every human row reads '' there) by
`(project_id, proposed_by, rule_key, content_hash)`, and a `proposed` row
SHALL be inactive: it SHALL never
load as a candidate, attach nothing, suggest nothing, and carry
`active = 0`. The booking SHALL run for every real project at every
spawn, one transaction per project, idempotent (the same event booked
twice writes nothing new), bounded to 100 rules per call and 100
live-or-waiting rows per plugin per project, and SHALL mint no defect
and write no link for a proposal. An empty `rules` list SHALL be a
valid answer that books nothing; a key missing from a later answer
SHALL change nothing (its rows stay live-or-waiting and count toward
the cap). Accepting a proposal (`accepted`)
SHALL make the accepting human its author (`created_by`) while
`proposed_by` keeps the plugin, SHALL run the human create path's whole
law on the final shape through the one law the create runs (the 2x2,
the pair dedup 409 on the FINAL pair whatever moved — a proposal whose
own pair an active row holds answers that 409, and the same accept with
an edited, unique pair is accepted — the exact breadth preview and its
409, the pattern-born mint for a standalone: a `proposed` row rehashes
no other rule's defect on an edit), SHALL write the lifecycle and the
whole final shape in one statement, SHALL honour the body's `active`
(`{"active": false}` accepts the row inactive: a human's rule, switched
off, its confirm-gate suggestions released, attaching nothing), and
SHALL revoke the key's other contents as `superseded`. A plugin whose
process is not running SHALL contribute no candidate from its
`auto_merged` rows, read once per batch through the attached host. No
MCP verb, boot key or manifest key SHALL be added for rules.

#### Scenario: A proposal matches nothing

- **WHEN** a failure matching a `proposed` rule's regex arrives in a project whose only custom is that proposal
- **THEN** the failure resolves through the computed ladder exactly as it would without the rule, and no suggestion names the proposal

#### Scenario: The same event twice writes one row set

- **WHEN** one `detector.rules` answer is booked twice into one project
- **THEN** the second booking writes no row and no summary audit row, and neither does any later booking that only re-skips (a held pair, a voided pattern-born defect, a tombstone, a cap refusal): a summary audit row needs a change

#### Scenario: The cap holds

- **WHEN** a plugin answers 100 rules and a project already holds 60 live-or-waiting rows of that plugin
- **THEN** 40 proposals land and the summary audit row counts 60 refused by the cap; a later spawn of the same answer, nothing left to land, writes no row

#### Scenario: Accept records the author

- **WHEN** a developer accepts a standalone proposal as proposed
- **THEN** the row reads `lifecycle = accepted`, `created_by` and `accepted_by` the developer, `proposed_by` still the plugin, its pattern-born defect exists in the same transaction, and a `pattern.accept` audit row is written

#### Scenario: A silent plugin

- **WHEN** a project holds an `auto_merged` rule of a plugin the attached host reports as not running
- **THEN** that rule is not a candidate for the batch, and the row is unchanged

#### Scenario: The fan-out reaches every real project

- **WHEN** the instance holds three real projects and one virtual project
- **THEN** a spawn's booking lands the proposals in the three real projects and none in the virtual one

### Requirement: The auto-merge opt-in is the project admin's switch

The system SHALL store the opt-in in `plugin_rule_optins` keyed by
`(project_id, plugin_id)` with `auto_merge` 0 or 1, `set_by` and
`set_at`, and the ABSENCE of a row SHALL mean OFF, so that every project
and every plugin start with auto-merge off. The read
(`GET /api/v1/projects/{project}/custom-patterns/plugin-opt-ins`) SHALL
ride `defects:read` and answer one entry per plugin that holds an
opt-in row or plugin-origin rows, with its flag, who set it and when,
and how many of its proposals wait and how many it merged. The write
(`PUT /api/v1/projects/{project}/custom-patterns/plugin-opt-ins/{id}`,
the `{id}` segment the plugin id, the route table's `pID` token,
body `{autoMerge: boolean}`) SHALL ride `plugins:write` at the project
plane, which among project roles only the admin's wildcard grants, SHALL
refuse a malformed plugin id with 400, and SHALL be audited
(`pattern.opt_in`, naming the admin and the counts of what the flip
did). Turning the switch ON SHALL, in one transaction, auto-merge, per
key, the newest `proposed` row of that plugin in that project whose
regex pair no active row of the project holds and whose pattern-born
defect is not voided, supersede the key's other contents
(`revoked_kind = superseded`) and release their open suggestions (each
row stays `open` with its candidate cleared), with
one audit row per merge; a proposal skipped for a held pair or a
voided pattern-born defect SHALL stay `proposed` and SHALL be counted
in the `pattern.opt_in` row, and the answer SHALL carry merged,
superseded and skipped counts. Turning it OFF SHALL, in one transaction,
revoke every `auto_merged` row of that plugin in that project
(`revoked_kind = optin_off`, `active = 0`) with one audit row per
revocation, release every open suggestion the revoked rows put in the
queue (each SHALL stay `open` with `defect_id` NULL, `proposed_by` and
`confidence` empty, so the next failure of its shape answers it as it
answers any open suggestion of that shape: an attach resolves it, a
candidate refills it, a candidate-less miss leaves it open; none SHALL
name the revoked rows' pattern-born defects; a row a human dismissed
SHALL NOT be touched), and SHALL NOT touch the plugin's `accepted` or
`proposed` rows; a booking's merge and a flip SHALL serialize on the
project's opt-in row (the booking's first statement takes the row's
lock), so no row merged under ON survives an OFF that commits; the OFF
SHALL apply from the
batch after the flip (the candidates load once per batch). A row revoked by
the switch SHALL merge again at a later booking while the switch is on;
a row revoked by a human or as superseded SHALL never merge again.

#### Scenario: Off by default

- **WHEN** a plugin proposes rules into a project with no opt-in row
- **THEN** every proposal lands `proposed` and nothing merges

#### Scenario: Only the project admin flips it

- **WHEN** a project maintainer, a developer, a viewer and the content-blind org admin each call the PUT, and the project admin and the org owner call it
- **THEN** the first four answer 403 before any handler runs and no row changes, and the last two set the row and write `pattern.opt_in`

#### Scenario: On merges the waiting proposals

- **WHEN** the project admin turns the switch on while two proposals of different keys wait
- **THEN** both become `auto_merged` in one transaction, two `pattern.auto_merge` rows name the admin as `accepted_by`, and the `pattern.opt_in` row says two merged

#### Scenario: Only the newest content of a key merges

- **WHEN** two contents of ONE key wait and the project admin turns the switch on
- **THEN** the newest becomes `auto_merged`, the other becomes `revoked` with `revoked_kind = superseded` and its open suggestions are released (still `open`, no candidate), and the `pattern.opt_in` row says one merged and one superseded

#### Scenario: A held pair is skipped and the flip survives

- **WHEN** a waiting proposal's regex pair is held by an active human-authored rule and the switch is turned on
- **THEN** the transaction commits, that row stays `proposed`, the `pattern.opt_in` row and the answer count one skipped, and a human create of a pair an active plugin row holds answers 409

#### Scenario: Off revokes every merged rule at once

- **WHEN** the project admin turns the switch off while three rules of that plugin are `auto_merged` and a fourth was accepted by a human
- **THEN** the three become `revoked` with `optin_off` in one transaction, three `pattern.revoke` rows are written, every suggestion the three opened is released: it still reads `open` with `defect_id` NULL and `proposed_by` and `confidence` empty, and none names the three rows' pattern-born defects; a later failure of a released shape no defect attaches leaves its row open, a later failure of a released shape the computed ladder attaches resolves its row to the attached defect, and neither row reads `dismissed`; a suggestion a human dismissed is untouched; none of the three loads again, and the accepted row is untouched

#### Scenario: A plugin id the host does not know

- **WHEN** the PUT names a well-formed plugin id that is not loaded and holds no rows
- **THEN** the row is written (a no-op switch) and the read lists it; a malformed id answers 400

### Requirement: An auto-merged rule is fenced five ways

The system SHALL fence every `auto_merged` rule five ways. (1) PRIORITY:
the tier-0 candidates SHALL load human-authored rows (`authored`,
`accepted`) before every plugin-authored row, whatever the priorities,
so that a human rule matching a failure always preempts a plugin rule.
(2) NO TARGET: a plugin rule SHALL be standalone (`target_defect_id`
NULL) by construction: the wire refusing any target field, every
lifecycle writer spelling the NULL, every hand-written path that
reaches a plugin row adopting it for the human first (the human
becomes its author), and a cross-column CHECK refusing the shape, so it
can never be a `replace` over a defect a human linked. (3) THE CONFIRM
GATE: an `auto_merged` row SHALL be stored with the routing flag OFF and
`mode = supplement`, so the customs pass lets the computed ladder
proceed untouched and the rule's contribution is one open confirm-gate
suggestion on its own pattern-born defect per distinct failure shape it
matches (the mint is keyed on the failure's computed fingerprint, never
on the rule: N shapes give N suggestions, shapes already attached to
known defects included); it SHALL never attach a failure, suppress the
computed ladder, or write a link. (4) ONE SWITCH: the opt-in SHALL
revoke every `auto_merged` rule of that plugin in one transaction when
turned off and release the suggestions they opened in that transaction
(the rows stay `open` with their candidate cleared, never dismissed: a
dismiss would silence the shape for good), and a plugin that is not
running SHALL contribute no candidate. (5)
AUDIT: one `pattern.auto_merge` row SHALL be written per auto-merge IN
the same transaction as the merge, with the plugin as actor and the
opt-in's admin as `accepted_by`. The auto-merge writer SHALL never write
a defect's state: a proposal whose pattern hash owns an `invalid`
(voided) pattern-born defect SHALL stay `proposed` and be counted, and
only an accept MAY reactivate it. A merge SHALL supersede the key's
other contents exactly as an accept does. A human edit of an
`auto_merged` row SHALL be an accept (the human becomes its author and
the row leaves the fence); a `PATCH` on a `proposed` or `revoked` row
SHALL answer 409 `pattern-not-a-proposal`.

#### Scenario: The human rule wins whatever the priorities

- **WHEN** a human-authored rule at priority -100 and an auto-merged rule of a plugin at priority 100 match one failure
- **THEN** the human rule answers it and the plugin's suggestion is not minted

#### Scenario: The merged rule suggests and never attaches

- **WHEN** a failure matches an auto-merged rule and its computed fingerprint names a computed defect
- **THEN** the computed match link lands on the computed defect, exactly one open suggestion names the rule's pattern-born defect (proposed by the custom tier, medium confidence), no custom-kind link and no match link lands on the pattern-born defect

#### Scenario: A merged rule never names a target

- **WHEN** the rows of a project are read after a booking merged three rules
- **THEN** every merged row reads `target_defect_id` NULL, `mode` supplement, `auto_merge` 0, `created_by` equal to `proposed_by`, and its pattern-born defect exists

#### Scenario: The hostile rule's cost is the shape count

- **WHEN** an auto-merged `.*` rule stands in a project and N distinct failure shapes arrive
- **THEN** N open confirm-gate suggestions name its pattern-born defect (shapes already attached to known defects included), nothing attaches to it, and turning the switch off leaves 0 of them open naming its pattern-born defect while the N shapes' rows stay `open` with no candidate (`defect_id` NULL, `proposed_by` and `confidence` empty)

#### Scenario: A voided pattern-born defect stays voided

- **WHEN** a proposal's pattern hash owns a defect a human voided (`invalid`) and the switch is on
- **THEN** the row stays `proposed`, counted (always in the flip's answer and `pattern.opt_in` row; in a booking's summary row only when that booking changed a row), the defect still reads `invalid`, and a later accept of the row reactivates it

#### Scenario: A merge supersedes the key's other contents

- **WHEN** content A of a key is `auto_merged` and a later booking brings content B of the same key with the switch on
- **THEN** B merges, A becomes `revoked` with `revoked_kind = superseded`, A's open suggestions are released (still `open`, no candidate), and the summary counts one superseded

#### Scenario: The accept body may give it a target, the plugin may not

- **WHEN** a developer accepts a proposal with `targetDefectId` set and `mode` replace
- **THEN** the accepted row is a replace custom over that target authored by the developer, and the next spawn's identical proposal is a no-op on that row

#### Scenario: An edit adopts

- **WHEN** a developer PATCHes an auto-merged rule's regex
- **THEN** the row becomes `accepted` with the developer as author, and a PATCH on a proposed row answers 409 `pattern-not-a-proposal`

#### Scenario: A tombstone stays revoked

- **WHEN** a plugin re-proposes a content a human revoked, with the switch on
- **THEN** the row stays `revoked`, the booking changes nothing, and no row and no summary audit row is written

### Requirement: Every plugin rule transition is audited

The system SHALL write `plugin.rules_rejected` (actor `system`) once per
refused `detector.rules` answer, `pattern.propose` (actor
`plugin:<id>`) per booking that changed a row (an insert, merge,
re-merge or supersede) and ONLY per such a booking, naming the counts
of new proposals, merges and re-merges, siblings superseded and the
skips it met (tombstones, held pairs, voided pattern-born defects, cap
refusals); a booking that only re-skips (a held pair, a voided
pattern-born defect, a tombstone or a cap refusal persist from spawn to
spawn) SHALL write no row, while the ON flip's answer and its
`pattern.opt_in` row SHALL always count their skips; `pattern.auto_merge`
(actor `plugin:<id>`, target `pattern:<id>`, `accepted_by` the
opt-in's admin) once per auto-merge and re-merge IN the merge's
transaction, `pattern.opt_in` (actor the admin) per flip with the switch
as it was before the flip and the counts of what it did, `pattern.accept`
(actor the human) per accept,
`pattern.revoke` (actor the human — the accepting human for a sibling
an accept supersedes, the row's `revoked_by` — or `system` for the
switch's and the booking's revocations, the kind named) per revocation. The in-transaction rows
SHALL carry the project's org as their tenant stamp and bounded
before/after snapshots with the audit writer's truncation marker, and
SHALL be written through a statement the booking's own transaction
carries, so a merge without its row is impossible.

#### Scenario: N merges, N rows, in the same transaction

- **WHEN** a booking merges three rules and the transaction is aborted after the merges
- **THEN** no rule reads `auto_merged` and no `pattern.auto_merge` row exists; when it commits, three exist, each naming the admin whose opt-in allowed it

#### Scenario: The switch's revocations are rows too

- **WHEN** the switch is turned off and three rules are revoked
- **THEN** three `pattern.revoke` rows with actor `system` and kind `optin_off` exist beside the admin's `pattern.opt_in` row

#### Scenario: A refused answer is one row per spawn

- **WHEN** a plugin answers `detector.rules` with a target field on two spawns
- **THEN** two `plugin.rules_rejected` rows exist, each naming the field, and no rules row exists for that plugin
