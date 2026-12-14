# Design: fix-filter-group-membership-persist

## 0. The world, and the emulation

THE WORLD: the lane's own server on 127.0.0.1:8987 (single-admin for the
roads with roles, then none mode for the browser; a clean seed each time),
built by hand from `ca80f6b7` (no install: `web/node_modules` is the
worktree's, symlinked). THE ROADS are the proposal's table; their pairs are
under `~/.tmp-ci/fgm-spec-logs/` (`roads.jsonl`, `roads2.jsonl`,
`cont/chips/`). THE EMULATION (restored at once, nothing committed): the
server change and each mutant applied to the clone by exact spans
(`cont/apply.py`), the pins run by the devtool; the wire change likewise
(`cont/apply-web.py`); the floor's geometry by a style tag on the tip's own
page (`cont/probe-floor2.mjs`). The probe cells as run (P1 to P8, W1 to W5)
are kept under `cont/probes/`: the implementer's reference, not a zone.
THE FIX ROUND (round 1's review; its logs under `fix1/`): the cells re-run
on the extended probes (P4's none-mode and editor legs, P8's editor create,
P9, W2b; kept under `fix1/probes/`; `fix1/apply.py` adds Z3 and M11, M12;
`fix1/apply-web.py` w8 and w3 on both notes), and the wrap and the fine
pointer measured by
`fix1/probe-wrap.mjs`: the tip's own page and bundle, the wire fix's READ
emulated at the network layer (a row answered with a `group` also carries
that group's id), the real `tor-hit` worn by the removes and the host's
rules by a style tag, three groups of five, ten and twenty-four members
seeded by the lawful wire.

## 1. The two concepts, and where each lives

| | The scope group | A filter group |
|---|---|---|
| Column | `saved_filters.group_id` | `saved_filters.group_name` |
| Wire | `groupId` | `group` |
| Rows | the user-management `groups` table (00002) | `filter_groups` (00015) |
| Meaning | who may SEE a filter whose scope is `group` | the display grouping |
| Law | auth-tenancy "Saved-filter scoping and per-viewer favorites" | web-ui-settings "Grouped saved filters" |
| Code | `FilterGroupID`, `sees`, the re-scoping branch of `UpdateFilter` | `CreateFilterGroup`, `UpdateFilterGroup`'s rename, `DeleteFilterGroup` |

They are ORTHOGONAL AXES: a group-scoped filter may also sit in a filter
group (a `groupId` and a `group` at once). One wire field cannot carry both,
and the server cannot "resolve" a filter group's id sent as `groupId` (a
road considered and REJECTED: the answer's `groupId` would mean two things
by scope, and a PUT of it on such a filter would be ambiguous).

## 2. The ruling

S1. A named scope group outside the group scope is REFUSED 400
`bad-filter-body`, in `CreateFilter` and in `UpdateFilter`, before any role
is asked; nothing is written. WHY: the law gives the group one home
("scoped personal (owner), group (members), or project (everyone)"), the
code's own posture is "Scope enforcement is at WRITE (never a silent
downgrade)" (`CreateFilter`'s doc), and the discard is the downgrade's silent
sibling: five weeks of a false success. Before the role: the body is wrong
whoever sends it, and the developer's 403 ("re-scoping a filter requires
the maintainer role") named an act the owner never attempted.
S2. An EMPTY `groupId` on another scope changes nothing (200): it asks for
what is stored (R6's unassign wire). The update runs as any update does on
the tip (`updated_at` moves with it): the scope and the group are as they
were, and nothing else is promised.
S3. Entering the group scope requires a group (400) that exists (404); an
unchanged scope and group are kept (R2 to R5): the tip's letter, pinned for
the create by `TestSavedFilterScopes`.
S4. Leaving the group scope CLEARS the stored group. THE LAW's SENTENCE:
"Saved filters SHALL be scoped personal (owner), group (members), or project
(everyone)": one filter, one scope; "group (members)" is the only scope a
group belongs to, and a kept one would revive unasked on a return to that
scope. A body naming a group on the way out is refused (S1; the tip: 200).
W1. The membership is the group's NAME: "SavedFilter SHALL carry a group ...
(rename follows the filters carrying the name, delete ungroups them)" and
the web's own type ("the group NAME the filter belongs to
(saved_filters.group_name; '' = ungrouped)"). `assignToGroup` PUTs
`{group: g.name}`; `unassign` PUTs `{group: ""}`; `groupFilters(g)` takes
the group and reads `f.group === g.name`.
W2. The chip is the SERVER's row: the write's answer replaces the row, and
the success note is spoken only when that answer carries the membership
ASKED FOR: after an assign the group's name (`group` equal to it); after an
unassign a ROW carrying no group (the field absent on the row: `SavedFilter`'s
`group` is `omitempty`, or empty). Any other answer (one carrying no row
among them), or a refusal, changes nothing and
speaks an error note. WHY: the tip painted the chip from a local guess over
a write that stored nothing; and an unassign's answer never carries a
membership, so one reading of "the same way" would speak an error over
every successful unassign.
W3. REACHABLE ALWAYS: a filter whose `group` names no filter group (a
session-local builder group's name, which "Templates on top" allows) stays
under Ungrouped; a bare "no name" test would drop it from the editor's reach.
F1. The chip's remove is an icon-only square trigger: STYLEGUIDE "A11y
floors" ("every icon-only square trigger's rule (no visible text: its hit
area stands 44 wide as well as 44 tall)") and `TorFilter.vue`'s own D-B
comment ("An icon-only trigger stands 44 WIDE under a coarse pointer with
its height kept: the box takes the width"): the button wears `tor-hit` and,
under the host's coarse rule, `min-width: 44px`, its glyph centred in the
widened box (the precedent icon buttons' shape); the group row takes
`min-height: 44px` there (the `.ung-row` precedent of the phone batch's fix
round: no later row's band eats the inset), and SO DO THE CHIP LINES: under
the same rule `.group-members` keeps its lines 44 apart (a 20 px chip line
and a row-gap of 24), because a later line's chips eat the inset of the line
above exactly as a later row would. MEASURED (a style tag on the tip's
page) at 390 touch, both themes: the remove HITS 44 by 45, the chip's
painted box grows by 32 (83 to 115), the rows 68 and 44 tall, a REAL tap
3 px inside the remove's right edge removes the chip. MEASURED AGAIN (the
round-1 review, five members in one group, the floor as ruled here and no
line pitch): the chips wrap to two lines 24 px apart and the first line's
first two removes HIT 44 BY 24, eaten from below by the second line's
removes; the row's own height cannot see it. THE FINE POINTER: the same
section's first clause ("24px interactive hit area on fine pointers ...
24 via the `::before` inset on 18px chips") is the remove's too: on a fine
pointer it hits at least 24 by 24 by a transparent inset centred on it,
inside the chip's own box (6 px either side of its 12: the gap and the
label's end on the left, the padding on the right), its rule UNDER
`(pointer: fine)`: a component `::before` outside a media query wins the
cascade over `.tor-hit::before` and opts the control out of the coarse
floor (base.css's own warning at `.tor-hit`); nothing painted moves at
1440. RE-MEASURED IN THE FIX ROUND (five, ten and twenty-four members in
one group, 390 touch, both themes): without the lines' pitch 26 of 39
removes hit 44 BY 24 (every remove with one under it on the next line,
eaten by it); with it (the lines 44 apart) 39 of 39 hit at least 44 by
44, and a real tap 3 px inside a second line's remove removes the chip; at
1440 with a mouse the fine inset gives 39 of 39 at least 24 by 24 (the
twenty-four's two lines included) and the painted boxes are unchanged.
NOT the chooser (which group shares a group-scoped filter: the save
form's and the named card's question, the house-picker batch's item 6 and its
queued wire change: another surface, its own UI review).

## 3. The server change, by symbol

In `UpdateFilter`, after `getFilterRow` (the no-oracle 404 stays first) and
BEFORE `contentChange`: a non-nil, non-empty `groupID` whose scope after the
body (`scope` when it is a valid scope, else the stored one) is not
`FilterScopeGroup` answers `errScopeGroupOutsideScope()`. The re-scoping
branch is untouched: its else keeps the clear (S4), its checks S3. In
`CreateFilter`, after `validFilterScope` (the vocabulary's 400 first, as
today) and before the role check: `scope != FilterScopeGroup && groupID != ""`
refuses the same way. The helper carries one message and one guidance (no
em-dash: UI copy); `UpdateFilter`'s doc comment gains the promise. The
OpenAPI (`internal/server/openapi.go`): `FilterBody` names `scope` and
`groupId`, `SavedFilter` those and `owner`, the PUT's description states the
refusal, `api/openapi-v1.json` is regenerated by `dev openapi`
(`TestOpenAPIGolden`).

## 4. The pins, and the mutants that red them

GO, the service (`internal/query/filter_scope_group_test.go`,
`TestSavedFilterScopeGroupWrites`, beside `TestSavedFilterScopes`' helpers):

| Pin | What it pins | On the tip | Red by |
|---|---|---|---|
| P1 | a named group on a project filter: 400, the row unmoved (`updated_at` too), by a maintainer and in none mode | RED (200) | M1 |
| P2 | the developer's own filter: 400, never 403; the group NAME is the owner's edit | RED (403) | M1, M2 |
| P3 | an empty group on another scope: 200, the scope and the group as they were (`updated_at` moves as on any update) | green | M3 |
| P4 | the create refuses and writes no row (scope omitted, personal, project), by a maintainer; and by an editor naming the project scope: 400, never the role check's 403 | RED (201; 403) | M4, M11 |
| P5 | leaving clears (the mover becomes the owner); naming a group on the way out: 400 | RED (its last leg) | M1, M5, M7, M10 |
| P6 | entering: no group 400, an unknown one 404, an existing one kept | green | M5, M8, M9, M10 |
| P7 | the keep: the name alone, the scope alone, both, the group alone | green | M6 |

GO, the wire (`internal/server/it_filter_scope_group_test.go`,
`TestSavedFilterScopeGroupWritesIT`, on `itVisEnv`): P8 the developer's road
answers 400 `bad-filter-body` with a guidance naming `group` and the row
unmoved; the maintainer's create and update refuse; the editor's create
naming the project scope answers 400, never 403; in and out of the group
scope. RED on the tip (403); red by M1, M2 and M11. THE BRIEF's MUTANT ("the else
branch restored reds the keep") is answered by the measure: the branch is
not the defect (the keep is green on the tip, P7), it is S4's clear and it
STAYS; P5 pins it (M7, dropped: red).

THE GO MUTANTS: M1 the update's guard dropped (P1, P2, P5); M2 the guard
placed inside the re-scoping branch after the role check (P2); M3 the empty
group's exemption dropped (P3); M4 the create's guard dropped (P4); M5 the
guard reading the stored scope alone (P5, P6); M6 reading the body's alone
(P7); M7 the clear dropped (P5); M8 the required-group check dropped on
update (P6); M9 the existence check dropped on update (P6); M10 the scope
test inverted in the re-scoping branch (P5, P6); M11 the create's guard
placed after the role check (P4's editor leg, P8); M12 the public document
left as the tip has it (P9). EACH RUN: the ruled change
plus one mutant, the pins by the devtool; every red is its named pin alone.

THE DOCUMENT (`TestSavedFilterOpenAPIDeclaresTheScopeGroup`, in the wire
file: no IT env needed; the house's precedent
`TestDetectionPolicyCandidatesOpenAPIDeclaresPlugins`): P9 the rendered
OpenAPI declares `FilterBody.scope` and `FilterBody.groupId`,
`SavedFilter.scope`, `SavedFilter.groupId` and `SavedFilter.owner`, and the
PUT's description states the refusal. WHY: the golden
(`TestOpenAPIGolden`) pins the artefact against the code, not an omission
both would share: green on a Z3 nobody touches. RED on the tip (neither
field declared); red by M12.

THE WEB, the unit tier (`web/tests/filterGroupsEditor.spec.ts`, a server
stub that stores a `group` alone and can answer 200 without storing, the
tip's road): W1 one PUT carrying `group`, never `groupId` (RED); W1b a fresh
mount lists the filter under its group and nowhere else (RED); W1c a write
answered without the membership paints no chip and speaks no success (RED);
W2 unassign by `{group: ""}`, a success note after it (RED); W2b an
unassign answered with the group still on the row keeps the chip and speaks
an error (RED: the tip removes the chip and speaks success); W3 the read: chips off `group`, a scope
group no membership (RED); W4 a refused assign leaves the row and speaks the
refusal (green, a guard); W5 a name naming no filter group stays under
Ungrouped (green, a guard). MUTANTS: w1 the wire back to `groupId` (W1, W1b,
W2); w2 the read back (W1b, W2, W2b, W3: no chip renders to remove); w3
the note unconditional (W1c, W2b);
w4 the row painted from the local guess (W1c); w5 the ungrouped list by the
bare name (W5); w6 the remove's coarse width dropped (F's pins); w7 the
group row's pitch dropped (F's journey leg); w8 the unassign's success read
as "the answer carries a group" (W2, W2b: an error note over a successful
unassign, a success note over a kept group); w9 the chip lines' pitch
dropped (F's journey leg, the wrapped
group); w10 the fine-pointer inset dropped (F's journey leg, 1440).

THE FLOOR: F-unit a source pin (the remove wears `tor-hit`; a `(pointer:
coarse)` block gives it `min-width: 44px`, `.grow` `min-height: 44px` and
`.group-members` the row-gap of F1; a fine-pointer rule gives the remove a
24 by 24 inset); F-journey at 390 touch, both themes, with a second group
holding five members so that its chips WRAP: every remove hits at least 44
by 44 walked from its centre (the wrapped lines' too), every group row
stands at least 44 tall, a real tap 3 px inside the remove's right edge
removes the chip; at 1440 with a mouse every remove hits at least 24 by 24
and the chip's PAINTED box is as written (on the tip: 12 by 15; and at 390,
the wrapped group: 44 by 24 under the floor alone).

THE JOURNEY (`web/tests/journey/settings-filter-group-membership.e2e.ts`):
J1 through the public API (idempotent, removed after): one filter group,
two saved filters; at 1440 and 390, both themes by the H1 recipe, pick the
group for the first: the chip lists under the group; RELOAD: still there,
the second under Ungrouped (RED on the tip: gone after the reload); the
chip's remove: back under Ungrouped after a reload; zero failed fetches.

## 5. The deltas

`~/.tmp-ci/fgm-spec-logs/cont/build-deltas.py` (kept with the lane's logs)
cuts each MODIFIED requirement from the main spec's own bytes, asserts each
anchor once and appends the spans: auth-tenancy, one paragraph and six
scenarios after "Saved-filter scoping and per-viewer favorites"; web-ui-
settings, one paragraph and three scenarios after "Grouped saved filters".
THE LOST WORDS: 0 and 0 (a word-level diff against each source block).
`--check` re-derives at the landing.

## 6. Zones, the order, the tiers

Z1 `internal/query/service.go` (S); Z2 two NEW Go test files; Z3
`internal/server/openapi.go` + `api/openapi-v1.json`; Z4
`web/src/components/settings/FilterGroupsEditor.vue` (W, F); Z5 the NEW unit
spec; Z6 the NEW journey file; Z7 the two deltas. FREE: the phone batch
(Z10's last owner) landed at `e68e2b76`; no open change names these files.
ONE LANE, ONE COMMIT; the halves may land apart (the server half complete
alone; between the two the editor's road answers 400 instead of a false
200). TIERS: the spec review (opus; GLM-5.4 round 1 written); the code
review at the product tier (sonnet: a Go write path); ONE UI review
(GLM-5.3, A19; opus where the master rules the tier: A18: the chips render
for the first time and widen at 390).

## 7. Found on the way, returned; hazards

RETURNED: the group row's Move up, Move down and Delete (24 by 25 at 390
touch: the floor's owner, the phone batch's own class); a deleted RBAC group
strands its group-scoped filters (MEASURED: a member's list holds it, the
delete answers 204, the member's list no longer, the admin's still does with
a dead `groupId`; `DeleteGroup` cascades memberships and roles by foreign
key, `saved_filters.group_id` has none and no sweep); the Ungrouped select
is offered for a filter the viewer cannot edit (an honest 403 after W1; a
disabled state with its reason would be the house's pattern); `SavedFilter`
(web) lacks `groupId` and `owner` (a micro).
HAZARDS: (1) a fresh install's first user is the instance owner (the lane's
first "developer" ran as an admin: retaken); (2) jsdom matches no pointer
media: F is a source pin there, a real measure in the journey; (3)
`settings-filters-floors.e2e.ts` seeds no membership and stays as it is;
(4) the golden OpenAPI test reds a hand edit of the JSON: regenerate;
(5) THE ROW's OWN WRAP AT 390, for the UI review's eye: the group row is a
wrapping flex row (the order, the grip, the name, the chips, a spacer,
three icon buttons), and once the chips do not fit beside the name they
take the row's full width (366) and the icon buttons drop to a line under
them (MEASURED: the ten-chip row 120 tall as written and 184 with the
floor; the five-chip row 69 as written, its Move up left beside the name
and its other two buttons on a second line under them, 140 with the
floor): the layout
the tip would render were its chips ever stored, a frame the pair reads.
