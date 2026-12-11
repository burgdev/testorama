# Fix the filter group membership: the Settings' Filters section assigns by the group's name, and a scope group named outside the group scope is refused, never discarded

## Why

THE FINDING, verbatim from the ledger (`openspec/FOLLOWUPS.md`, the beat
"the phone batch's spec, round 1 FIX-FIRST on three logic defects ... A SERVER
DEFECT CONFIRMED ON THE TIP and queued first", 2026-12-10, the 19:10 entry):

> A SERVER DEFECT CONFIRMED ON THE TIP BY THE MASTER (for its own change,
> QUEUED FIRST in the server's order: fix-filter-group-membership-persist, P1:
> a write that accepts data and discards it): in `internal/query/service.go`
> (about line 2767) the update path takes a filter whose scope is not the
> group scope through an else branch that CLEARS FilterGroupID whatever the
> client sent, and the request answers 200; the group scope's own check reads
> the RBAC groups table (a 404 when absent): the membership never persists,
> since 7a334dd6 (2026-11-03, the user-management change).

THE RETURN it answers, verbatim (the phone batch's proposal, archived as
`2026-12-11-fix-phone-tier-report-and-picker-defects`, "Returns"):
"RETURNED with its
evidence (design 7): the Settings' filter groups membership never persists.
`PUT /filters/{id}` with `groupId` (the editor's own call) answers 200 and
drops it: the server clears the id outside `scope=group` and group scope
validates it against the RBAC `groups` table. A server and settings defect,
its own change; until it lands the second file's member-chip rules revive
with no pixel."

TWO CONCEPTS WEAR THE WORD "GROUP" (the schema's own comments,
`internal/db/migrations`): THE SCOPE GROUP is `saved_filters.group_id`
("grp_ id for group scope", 00003), the wire field `groupId`, validated
against the user-management `groups` table (00002): who may SEE a filter
whose scope is `group` (auth-tenancy "Saved-filter scoping and per-viewer
favorites": "group (members)"). A FILTER GROUP is a row of `filter_groups`
(00015: "the settings-surface half of saved-filter grouping; SavedFilter
carries the group NAME"): the display grouping, whose membership is
`saved_filters.group_name`, the wire field `group` (web-ui-settings "Grouped
saved filters": "rename follows the filters carrying the name, delete
ungroups them"). `internal/model` declares none of the three types:
`SavedFilter` and `FilterGroup` live in `internal/query`, the
user-management group (`GroupRecord`) in `internal/auth`. The Settings'
Filters section (`FilterGroupsEditor.vue`) writes the second concept
through the first one's field.

## The measure on the tip

MEASURED on `ca80f6b7` through the public API of the lane's own server
(127.0.0.1:8987, a clean seed, `dev-ca80f6b789a4`; every pair in the lane's
`roads.jsonl` and `roads2.jsonl`; this spec sits on `db4fc04a`, the files it
reads unmoved between the two): project `fgm-proj`, the RBAC group
`crew-a`, the filter group `Regression`, a maintainer and a plain developer.
THE MEMBERSHIP'S FATE is read back from the stored row after every write.

| Road | The request | On the tip | The stored truth |
|---|---|---|---|
| R1 | create, scope `group`, a valid RBAC group | 201 | kept |
| R2 | PUT the same scope and group, a changed name (also: the name alone; the scope alone) | 200 | KEPT |
| R3 | PUT scope `group` + a valid group on a personal and on a project filter | 200 | kept |
| R4 | PUT scope `group` with no group (a personal filter; `groupId: ""` on a group filter) | 400 `bad-filter-body` | unchanged |
| R5 | PUT scope `group` + an unknown id (a bare word; a filter GROUP's id) | 404 `group-not-found` | unchanged |
| R6 | THE EDITOR's WIRE: PUT `{name, filter, groupId: <filter group id>}` on a project and on a personal filter | **200** | **dropped**: no `groupId`, no `group`: not a member |
| R7 | PUT scope `personal` on a group filter; scope `project` + its own group | 200; 200 | cleared; cleared (the body's group discarded) |
| R8 | THE LAWFUL WIRE: PUT `{group: "Regression"}` on a personal filter; the entity renamed after | 200; 200 | stored; the rename follows |
| R9 | create naming a `groupId` with the scope omitted, and with scope `project` | **201, 201** | **dropped** (the create shares it) |
| R10 | the editor's wire by a maintainer on a project filter | 200 | dropped |
| R10' | the editor's wire by a plain developer on their OWN filter | **403** `filter-scope-forbidden` | unchanged; the lawful wire on the same filter: 200 |
| R11 | the save form's Group option (`{group: "", scope: "group"}`): a developer, then a maintainer; the named card's `{scope: "group"}` by a developer | 403; 400; 403 | the chooser's roads |
| R13 | the editor's wire on a GROUP-scoped filter | 404 `group-not-found` | unchanged |
| R14 | the lawful unassign: PUT `{group: ""}` | 200 | cleared |

IN THE BROWSER on the same tip (none mode, the tip's own bundle; 1440 with
a mouse in the light theme and 390 with touch in the dark): picking a group
for a filter toasts `"fgm alpha" assigned` and paints its chip; after the
reload the chip is gone and the filter is back under Ungrouped, every stored
`group` empty, zero failed fetches: a false success end to end. FIRST
RENDER ANYWHERE OF THE CHIP (it could never persist): the chip 83 by 20,
its remove 12 by 14, HIT 12 by 15 at 390 touch (the floor is 44); the group
row's three icon buttons hit 24 by 25 there.

THREE CORRECTIONS TO THE BRIEF, by the measure: (1) the brief's road (the
same `groupId` and a changed name) KEEPS the scope group (R2): roads (a),
(b) and (d) stand as the tip has them; the discarded write is a `groupId` on
a filter OUTSIDE the group scope (R6, R7, R9, R10). (2) The web's save form
sends no `groupId`: it sends `group` (the folder's name) and `scope`
(`TorFilter.saveCurrent`; R11): the wire that is wrong is the Settings
editor's alone, born in `20e93fa8` (2026-11-04, six web files, no server
file), the day after `7a334dd6` gave `groupId` its meaning; before that the
decoder ignored the unknown field. The membership has never persisted since
the editor's membership UX shipped. (3) `openspec/specs/api-platform` carries
no filter endpoint (five requirements: version resolution, the fixture gate,
deprecation signaling, one vocabulary, the detector wire): the promise's
homes are auth-tenancy and web-ui-settings, and
its public document is the OpenAPI, whose `FilterBody` and `SavedFilter`
name neither `scope` nor `groupId` at all (`internal/server/openapi.go`): the
field the editor sent was never on the public document.

VOCABULARY: a STANDING filter is the row-level visibility predicate
(auth-tenancy); this change is about SAVED filters and says so.

## What Changes

- **S. THE SERVER PROMISES WHAT IT KEEPS (auth-tenancy).** `groupId` has a
  home in the group scope alone. A create or an update naming one while the
  filter's scope is not `group` (after the body's own scope change) is
  refused 400 `bad-filter-body` before any role is asked, its guidance naming
  the `group` field; nothing is written. The scope group's other roads stand
  as measured: (a) kept while the scope and the group are; (b) entering the
  group scope requires a group (400) and (d) an existing one (404); (c)
  leaving it CLEARS the stored group, by the law's one-scope sentence.
- **W. THE EDITOR WRITES THE NAME (web-ui-settings).** `FilterGroupsEditor`
  assigns by PUT `{group: <the group's name>}` and unassigns by
  `{group: ""}`, reads the chips off `group`, replaces the row by the write's
  answer and speaks success only when that answer carries the membership. A
  filter whose group names no filter group stays under Ungrouped.
- **F. THE CHIP's REMOVE TAKES THE FLOOR, BOTH OF THEM.** The change wakes a
  12 by 15 tap target; the remove is an icon-only square trigger and stands
  at least 24 by 24 on a fine pointer (a transparent inset: nothing painted
  moves) and 44 by 44 under a coarse pointer by the house's shape, its
  glyph centred in the widened box; the group row AND ITS CHIP LINES take
  the pitch that keeps the extension whole (five members in one group wrap
  at 390: MEASURED, the first line's first two removes hit 44 by 24 without
  the lines' pitch).
- **THE PUBLIC DOCUMENT NAMES THE FIELDS.** In the OpenAPI `FilterBody`
  gains `scope` and `groupId`, `SavedFilter` those and `owner`, and the
  PUT's description states the refusal.
- **NO WIRE SHAPE CHANGE.** No endpoint, parameter or migration. The roads
  that move: an update or a create naming a `groupId` outside the group
  scope (200 and dropped, or 201: now 400; an editor's own 403 on the
  update, and an editor's 403 on a create naming the project scope: now
  400), and an update leaving the group scope with a `groupId` in its body (200
  and dropped: now 400). The chooser (WHICH group shares a group-scoped filter: the save form
  and the named card offer the scope without one, R11) is NOT this change's:
  the house-picker batch's item 6 and its queued wire change own it.

## Capabilities

### Modified Capabilities

- `auth-tenancy`: ONE requirement, MODIFIED: "Saved-filter scoping and
  per-viewer favorites" (item S): one added paragraph and six scenarios.
- `web-ui-settings`: ONE requirement, MODIFIED: "Grouped saved filters"
  (items W and F): one added paragraph and three scenarios.
- Both cut from the main spec's own bytes by the lane's script, pure
  additions: THE LOST WORDS ARE ZERO in each (design 5).
- NOT MODIFIED, and why: `api-platform` (no filter letter exists to cut);
  `web-ui-query-builder` ("Templates on top" reads the membership by group
  entity, session group and Ungrouped, and "savable with a name (and
  optional group)" is the save form's lawful wire: no letter moves);
  `design-system` (the floor's letter exists: STYLEGUIDE "A11y floors"; the
  chip conforms to it).

## Impact

- **Code (by symbol; design 6):** Z1 `internal/query/service.go`
  (`CreateFilter`, `UpdateFilter` and its doc comment, the new
  `errScopeGroupOutsideScope`); Z2 the Go pins (two NEW files);
  Z3 `internal/server/openapi.go` and the regenerated
  `api/openapi-v1.json`; Z4 `web/src/components/settings/FilterGroupsEditor.vue`;
  Z5 the unit pin (one NEW spec file); Z6 the journey cell (one NEW file);
  Z7 the two deltas. NOT touched: `internal/query/settings.go` (the filter
  groups' own roads stand), `TorFilter.vue` (the chooser's zone),
  `web/src/api/types.ts`, every migration, token and style value.
- **Pins and mutants (design 4):** nine Go pins (seven at the service, one
  over the wire, one on the document), eight unit pins on the web, the
  floor's two, one journey. RED on the tip: the Go P1, P2, P4, P5, P8 and
  P9; the unit W1, W1b, W1c, W2, W2b and W3; the journey J1 and the floor's
  journey leg. Twelve Go mutants and six web mutants were run (M11, M12 and
  w8 in the fix round), each red exactly its named pins (w2 and w8 red W2b
  as well: measured); the floor's other four are read off the browser's
  measure (the as-written build: the remove 12 by 15, the group rows 37
  tall; the floor without the lines' pitch: 26 of 39 removes at 44 by 24).
- **Emulated in the clone, restored at once (design 0):** with the server
  change applied the eight standing neighbours stay green (five in
  `internal/query`, three in `internal/server`), the new pins beside them;
  with the wire change applied the editor's standing cells stay green
  (three files, 127 passed) and vue-tsc and eslint are clean.
- **The UI review (A18):** ONE, for the web half: the chips render for the
  first time and widen by 32 px at 390. The pair is before (the chip from the
  local guess, gone at the reload; the remove 12 by 15) and after (the chip
  persisted; 44 by 44; a five-member group's chip lines 44 apart), 1440
  and 390, both themes; at 1440 the painted pair is identical and the
  remove hits 24 by 24.
- **A NOTE FOR THE OWNER, the lost assignments:** every assignment made in
  the Settings' Filters section since `20e93fa8` (2026-11-04) was discarded
  at write time (200 for a maintainer, an admin or the none mode's single
  user; 403 for a developer's own filter). NOTHING WAS EVER STORED, so no
  migration can recover it: `group_id` never held a filter group's id and
  `group_name` was never written by that editor. The only trace is each
  filter's `updated_at`. The assignments are to be made again once this
  lands; no read ever depended on them (the templates list and the
  suggestions read `group_name`, which stayed empty), so nothing else moved.
- **The order:** ONE CHANGE, not a batch of like items: one defect with two
  halves and the floor it wakes (the name is met only whole), under the
  owner's standing law on scope (the ruling of 2026-12-10, verbatim: "If
  possible combine issues into one proposal/spec. We need much better
  development speed with sinimilar quality and guard rails .."; the owner's
  spelling kept). One lane, one commit; the halves may also land apart when
  the master needs the server's order first (design 6): the server half is
  complete alone, the wire half needs no server change (R8).
- **Found on the way, returned (design 7):** the group row's three icon
  buttons (24 by 25 at 390 touch: the floor's owner); a deleted RBAC group
  strands its group-scoped filters (MEASURED: the member saw it, the delete
  answered 204, the member sees nothing, the admin lists it with a dead
  `groupId`; no foreign key, no sweep: its own change); the Ungrouped list
  offers its select for a filter the viewer
  cannot edit (honest 403 after this change); the chip's remove leaves the
  focus nowhere once the chip is gone (Enter on it drops the focus to the
  body; the grouping chip's shape, "the chip now at the removed slot, else
  the one before it", is the house's remedy: the UI review's call or its
  own item); the web's `SavedFilter` type
  lacks `groupId` and `owner` (a micro).

## Deferred

None of this change's own. The chooser stays with the house-picker batch; the
returns above are the master's to queue, each with its measure.
