# Design: fix-report-stage-toggle

## 0. The words, and the two rulings

THE OWNER'S REPORT (2026-12-06, verbatim): "Set up and teardown step in
a test run is not collabsable and open again .."

The diagnosis: `_work/briefs/diagnosis-report-setup-teardown-collapse.md`
(read it whole). The master's rulings, carried as this change's law:

- **R1, the header.** The stage header is a boolean toggle
  (`!sectionOpen`): one click closes the section, one click opens it,
  for every stage (Set up, Tear down, Test body) and every stage shape.
- **R2, THE PARITY FOLD.** The tri-state (first, all, none) becomes a
  SEPARATE sibling ghost `IconButton` beside the header, rendered only
  for a nested stage, as the vendored awesome report wears it. THE WHY,
  recorded (AGENTS.md rule 6): the fused control was the drift. Its
  memory is the store's own law.

What binds and does not move (ours by ruling, `2026-11-22-fix-report-steps`):
Set up and Tear down start collapsed, the Test body open; the first
failure opens its stage; the stage durations; the shared-fixture fade and
toggle; a selection change resets the section flags; no localStorage.

The stage shapes, as the diagnosis names them and this design uses them:

| Shape | The stage's expandable nodes (`collectExpandable`) | Today, per header click |
|---|---|---|
| A, leaf-only | none (a step whose only child is an attachment is a leaf) | opens once, never closes |
| B, expandable roots only | roots, no nested one | opens, closes, opens (by accident of the cycle) |
| C, nested | a root plus at least one non-root node | four clicks to close |

## 1. The mechanism, by symbol

All in `web/src/components/report/ComposedResultDetail.vue` unless named.

**The header (R1).** `stageToggle(stageId, steps, sectionOpen)` returns
`!sectionOpen` and nothing else; `onSetupToggle`, `onTestToggle` and
`onTeardownToggle` receive that flag into `setupTouched`, `testTouched`
and `teardownTouched`; `setupOpen`, `testOpen`, `teardownOpen`,
`firstFailureStage` and the selection watcher that nulls the flags on a
result change stay as they are. Whether the name `stageToggle` survives
a one-line function is the implementer's.

**Opening writes nothing.** The `applyStage(stageId, steps, 'first')`
that today rides every open is removed with the cycle. An untouched
stage opens on the store's default, `isOpen`'s law in `stepExpansion.ts`:
roots open, and `openedByDefault` for the rest, which is the failed path.
That is the state a stage opened by the first-failure rule already
shows; today a manually opened stage hid a failed nested path instead.

**Closing writes nothing.** A close is the `v-if` on `.steps-body`:
`StepRows` unmounts, the store (`expansionOf`, a module `Map` keyed by
the result uid) keeps every per-step entry and the tri-state memory.
The reopen shows the reader's place.

**The ghost (R2).** One `PreactIsland` of Allure's `IconButton`
(`style: 'ghost'`) as a SIBLING of the header button inside
`.steps-head-row`, after the header and before the shared-fixture
toggle. It renders when the stage is nested: `collectExpandable(steps)`
holds a non-root node (`some(n => !n.isRoot)`); shapes A and B render
none. It renders for as long as the stage is nested, the section open or
closed (the oracle's header carries its action in both states). Its
click calls `expansion.nextStageState(stageId, steps)` then
`expansion.applyStage(stageId, steps, next)` and touches no section
flag. Its glyph names the act it will perform next (the oracle's
four-way map): `chevron-up-double` for all, `chevron-down-double` for
none, the single chevron for the first-level act, each through the
registry (`torAllureId`, law L24). Being a sibling, its click cannot
reach the header.

**The Test body's row.** The Test body's header is a direct child of its
section today; it gains the `.steps-head-row` wrapper its two siblings
have, so the ghost has a row to sit in.

**`stepExpansion.ts`**: `nextStageState`, `applyStage` and
`lastStageToggle` keep their behaviour and gain the ghost as their one
caller; the head comment that says "Stage headers cycle a TRI-STATE" is
corrected to name the subtree control. No function is deleted.

## 2. The parity note: the oracle measured, and the ruling's deltas

The vendored awesome report on the demo (`/testruns/<run>/report/awesome/#<res>`),
read-only, a fresh context per cell, 2026-12-06. The dist of this build
names the three headers `Zd` (Set up), `ef` (Test body) and `tf` (Tear
down); only `ef` passes `actions`, and it does so whenever the body has
items.

| Aspect | The vendored report (measured) | Ours, this change | Why ours differs |
|---|---|---|---|
| Which stages | the Test body's header only | every nested stage, all three | our Set up and Tear down carry the same fused cycle today; the fold removes the fusion everywhere it exists, not on the body alone |
| When | whenever the body has items; on a leaf-only body the click changes nothing visible (the named result: no row moves, `collapsedTrees` unchanged after two clicks) | nested stages only (R2) | no control without an act |
| Placement | inside the header's `actions` slot (their header is a `div`) | a SIBLING in `.steps-head-row` | our header is a `<button>`; a button inside a button is invalid HTML (the fix-report-steps fix round) |
| Name | none: no `title`, no `aria-label` | both, naming the act and the stage | our a11y floors; the island precedent (`TracebackView`'s syntax toggle) |
| Box | 22 x 22 px at 1440 and at 390 (`size xs`) | the 24 px hit floor | STYLEGUIDE "A11y floors": 24 px on fine pointers, 44 on coarse |
| Glyph | the next act: single or double chevron, up or down | the same, through the registry | L24, L25 |
| Memory | localStorage `collapsedTrees` | the per-result store, in memory | ours by ruling (kept) |
| Defaults | all three sections open | Set up and Tear down collapsed; the first failure opens | ours by ruling (kept) |

ONE POINT IS OPEN FOR THE SPEC REVIEW (measured, not ruled): on a shape
B body the oracle's ghost has a visible act, it collapses and expands
every root row (the second click wrote the roots to `collapsedTrees`);
the nested guard of R2 forgoes that act. The alternative guard is
`collectExpandable(steps).length > 0` (any expandable node: B and C,
never A), and pin P2's fixtures would read "leaf-only" against
"expandable". This design carries R2 as ruled.

## 3. The pins and their mutants

What the tests pin (the mechanics are the implementer's, A4). Every
mutant is run on a scratch copy and is RED where the table says.

| # | The pin | Mutant | Red on |
|---|---|---|---|
| P1 | A leaf-only stage closes and reopens: Set up of two leaf steps starts closed; one click opens (two leaf rows), the second closes (no body), the third opens. The same three clicks on Tear down, and on a leaf-only Test body (a step whose only child is an attachment) | `!sectionOpen` to `true` | the second click leaves it open |
| | | `!sectionOpen` to `sectionOpen` | the first click never opens |
| | | the fix on ONE handler alone (the other two keep the cycle) | the other two stages' pins: a Set-up-only fix reds |
| P2 | The ghost renders only for a nested stage: none on shape A and on shape B, exactly one beside the header on shape C | the guard to `true` | the ghost on the leaf-only stage |
| P3 | The four-click case is gone: on a nested Test body the header's first click closes, the second reopens | the header calling `nextStageState` again | the first click leaves it open |
| | The ghost cycles first, all, first (and on through none) with the section open throughout | the ghost touching a section flag | `aria-expanded` leaves `"true"` |
| P4 | The store's persistence: a nested row opened by its own caret, the stage closed by the header and reopened, the row is open again; after a switch to another result and back, the stage opens on the same place and the ghost's alternation continues; nothing is written to localStorage | the close writing the store (`applyStage(..., 'none')` in the header) | the row is closed after the reopen |
| | | the state dropped on the close or the unmount (`drop`) | the place is lost after the switch |
| P5 | The ghost is a sibling: a child of `.steps-head-row`, never of the header button; the header holds no interactive descendant (the shared-fixture toggle's pin, extended) | the ghost nested in the header | the DOM pin |
| P6 | An untouched stage opens on the store's default: a Tear down whose nested step fails, behind a body that fails first, starts closed; its header's click shows the failed path open | `applyStage(..., 'first')` kept on the open | the failed nested row closed |
| P7 | The glyph names the next act: it differs between the all act and the none act and changes after a click | a static glyph | the glyph pin |

The unit pin "steps: the stage header cycles the awesome tri-state
(collapsed, first, all, first)" pinned the FUSED cycle through the
header; it is re-homed: the header pins P3's first line, the ghost
carries the cycle.

## 4. Keyboard, focus, copy, motion

- Both controls are native buttons: the header is ours, the ghost is
  Allure's `IconButton` (a `<button>` in the vendored dist, measured).
  Enter and Space act; Tab walks header, ghost, then the shared-fixture
  toggle, in DOM order.
- Focus (L14): the header keeps `tor-ring-inset`; the ghost wears the
  global ring, as every island icon button in the report does. No
  component writes its own ring.
- Icons (L24, L25): `torAllureId` feeds the island; the four names are
  in the registry; no size outside the ladder.
- Copy: sentence case, no em dash, the stage's name in the act: "Expand
  all steps in Test body", "Collapse all steps in Test body", "Show the
  first level only in Test body", in `title` and `aria-label`.
- Motion: the header's caret keeps its token-driven turn; nothing new
  animates (L10, L11); reduced motion as today. No new breakpoint (L8).

## 5. The UI review's oracle (opus, on the pairs)

The cells: 1440 and 390, light and dark, BEFORE (the tip this change
branches from) and AFTER, a fresh context per shot, localStorage
cleared, reduced motion, the clock frozen. The BEFORE is re-shot on the
tip: the diagnosis's shots (`$HOME/.tmp-ci/diag-setup-teardown/shots/`)
cover ours at 1440 light and dark and at 390 light, and the oracle at
1440 and 390 light; the dark 390 cells and the ghost's states are new.

The data, on the demo's testrun the diagnosis names
(`examples-huge`, `run_01M8YRG0X4TY4E9GTN1077W9A8`), read from its
documents on 2026-12-06:

| Shape | Where | Result |
|---|---|---|
| A, leaf-only | Set up, Tear down and Test body | `res_01M8YRG6GWTH2QDCQ2P5TTJMNR`, "admin can merge an order" (six body steps; the one with a child carries an attachment only) |
| B, expandable roots only | the Test body | `res_01M8YRG73J9STXQFJSQ6RXRSZ5`, "admin can archive the invoice (mode 2)", broken |
| C, nested | not on the demo's data (a bounded sample: the testrun's first 200 of 4000 results, and the latest testrun of the four other projects, carry none) | the named result, on the wire |

Shape C is shot on the wire: Playwright's route on the document endpoint
adds an expandable child to the named result's first Set up step and its
first body step (the anatomy lane's technique for its band cells); the
unit pins hold the shape regardless (P2, P3).

The states, per cell: fresh; Set up opened (one click), closed (the
second), reopened (the third); Tear down, the same three; the Test body
closed (one click; it starts open) and reopened; then, on C (and on B
if the review widens the guard), the ghost: one click (all), a second
(first level), the section open throughout, the section closed with the
ghost still present.

The pairs: ours and the vendored report on the same result and viewport,
the diagnosis's `repro.mjs` as the starting script, extended to both
themes; `.parity/` and `$HOME/.tmp-ci` are transient, the verdict text
filed under the change is the record.

The reading: ours AFTER matches the oracle's readings on the toggle
(`aria-expanded` and the body alternating with each click, at both
widths and in both themes, on the three shapes); the ghost reads as the
oracle's on the body (a ghost icon button at the header's right edge),
titled where theirs is mute; the hit area measures 24 px or more at
390; the header's height is unchanged on every cell.

## 6. Zones and the order

One lane, one zone:

- `web/src/components/report/ComposedResultDetail.vue`: the header's
  handler, the ghost and its skin, the Test body's row wrapper. Sole
  owner: this lane.
- `web/src/components/report/stepExpansion.ts`: the head comment.
- `web/tests/composedResultDetail.spec.ts`: the pins.
- `openspec/changes/fix-report-stage-toggle/` and its delta.

Read-only neighbours: `reportTypeFloor.spec.ts` (its entry for the
component; the ghost adds no text), `designSystemLaw.spec.ts`,
`glyphLaw.spec.ts`, `StepRows.vue`, `ui/TorIcon.vue` (the registry
already carries the four names), `CHANGELOG.md` (the master's at the
landing). No docs page describes the cycle; none moves.

ORDER: this change lands AFTER `fix-web-followups`, which edits
`.tag-chip.more-chip` in this component and `.shared-note` in
`StepRows.vue` (two style rules, far from the stage header); A14's cap
and the ledger's order say so. Reviews (A5, A9, A10): spec opus, two
rounds at most; code sonnet, by mutation; UI opus on the pairs, in
parallel with the code review on one commit; implementers never commit.

## 7. Risks

- [The ghost on a closed section acts on nothing visible] it is the
  oracle's anatomy (measured); the UI review reads the closed cell and
  may rule it hidden while closed.
- [The nested guard forgoes the oracle's act on shape B] section 2's
  open point; one predicate decides it, before implementation.
- [The body's new row wrapper moves the header's box] the row is the
  flex row the other two stages already use; the header's height is a
  reading of every cell (section 5).
- [A reader relied on the header's cycle] the cycle is one Tab stop
  away, on the stage's own control, where the oracle keeps it.
