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
  SEPARATE sibling ghost `IconButton` beside the header, rendered for
  every stage with an expandable node, as the vendored awesome report
  wears it. THE GUARD (the master's ruling for the review):
  `collectExpandable(steps).length > 0`, any expandable node, a root row
  or a branch; shapes B and C render one, shape A none. THE WHY,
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
toggle. It renders when the stage has an expandable node: THE GUARD
`collectExpandable(steps).length > 0`, a root row or a branch (the
master's ruling for the review: never a dead control on a leaf-only
stage, never a lost expand-all on a root-expandable body); shape A
renders none, B and C one. With the shared fixtures hidden the guard reads
the visible list (`visibleSetupSteps`, `visibleTeardownSteps`): a stage
whose every expandable node is hidden renders none, while its act still
reaches every node. The test-level error row (`TEST_ERROR_KEY`) sits
outside `collectExpandable` and outside the guard: a body of leaf steps and
its error row renders no ghost, and the row's own caret stays its control.
It renders for as long as the stage keeps
one, the section open or closed (the oracle's header carries its action
in both states). On B its cycle is all and none only (`nextStageState`
on a list of roots). Its
click calls `expansion.nextStageState(stageId, steps)` then
`expansion.applyStage(stageId, steps, next)`; on a closed section it first sets the stage's
touched flag true (opens it), and it never closes one. Its glyph names the act it will perform next, in the oracle's
directions (down opens, up closes; `ro` and `Qd` in the dist):
`chevron-down-double` for all, `chevron-up-double` for none, and for the
first-level act the single chevron the way it moves: `chevron-down` when
the rows stand collapsed (it opens the roots), `chevron-up` when the
subtree stands expanded (it closes the nested rows), each through the
registry (`torAllureId`, law L24); on a stage of roots only (B) the all and none acts wear the single chevrons, down and up (`ro`'s `hasOnlyLeafResults` branch). The header's caret is keyed by the
state (down when open) and is not the ghost's model. Being a sibling,
its click cannot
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
| Which stages | the Test body's header only | every stage with an expandable node, all three | our Set up and Tear down carry the same fused cycle today; the fold removes the fusion everywhere it exists, not on the body alone |
| When | whenever the body has items. On a leaf-only body its node list is the section alone, so the ghost is a SECOND HEADER: one click closes the section (`Rn(sectionId, false)`, read in the dist), the next opens it; the diagnosis's "unchanged after two clicks" is that round trip | stages with an expandable node, B and C (R2's guard) | no control without an act: on a leaf-only stage the oracle's act is the header's own, which ours already is |
| Placement | inside the header's `actions` slot (their header is a `div`) | a SIBLING in `.steps-head-row` | our header is a `<button>`; a button inside a button is invalid HTML (the fix-report-steps fix round) |
| Name | none: no `title`, no `aria-label` | both, naming the act and the stage | our a11y floors; the island precedent (`TracebackView`'s syntax toggle) |
| Box | 22 x 22 px at 1440 and at 390 (`size xs`) | the 24 px hit floor (`size: 's'`, `iconSize: 's'`; the package's `xs` is 22 px, and `iconSize: 'xs'` on an icon button is 32 by 20) | STYLEGUIDE "A11y floors": 24 px on fine pointers, 44 on coarse |
| Glyph | keyed by the STATE (`ro` in the dist): single-down when collapsed, double-down at the first level, double-up otherwise; on a list of roots single-down or single-up | keyed by the ACT, the oracle's directions (down opens, up closes) | the oracle's key misreads its own next act on a partly open subtree (double-up, next click: all) and at the first level after an all (double-down, next click: none); ours names the act, as its title does; L24, L25 |
| Memory | localStorage `collapsedTrees` | the per-result store, in memory | ours by ruling (kept) |
| Defaults | all three sections open | Set up and Tear down collapsed; the first failure opens | ours by ruling (kept) |
| The section | a node of the same list: the ghost OPENS a closed section (collapsed reads `first`) and CLOSES it at `none` (`Rn(sectionId, ...)`, read in the dist) | it OPENS a closed section (the oracle's open, kept), never closes one: the header alone closes (R1) | a click must show its act (Hard rule 8); our section is a per-selection flag outside the store, so the open races nothing; the close stays the header's |

THE OPEN POINT IS CLOSED (the master's ruling for the review): on a shape
B body the ghost has a visible act, it collapses and expands every root
row; the guard is `collectExpandable(steps).length > 0` (any expandable
node: B and C, never A), and pin P2's fixtures read "leaf-only" against
"expandable". A ghost built on the draft's nested predicate reds P2's
shape-B cell.

## 3. The pins and their mutants

What the tests pin (the mechanics are the implementer's, A4). Every
mutant is run on a scratch copy and is RED where the table says.

| # | The pin | Mutant | Red on |
|---|---|---|---|
| P1 | A leaf-only stage closes and reopens: Set up of two leaf steps starts closed; one click opens (two leaf rows), the second closes (no body), the third opens. The same three clicks on Tear down, and on a leaf-only Test body (a step whose only child is an attachment) | `!sectionOpen` to `true` | the second click leaves it open |
| | | `!sectionOpen` to `sectionOpen` | the first click never opens |
| | | the fix on ONE handler alone (the other two keep the cycle) | the other two stages' pins: a Set-up-only fix reds |
| P2 | The ghost renders only for a stage with an expandable node: none on shape A, exactly one beside the header on shape B and on shape C; on B its first click closes every root row, the second opens them | the guard to `true` | the ghost on the leaf-only stage |
| | | the guard to the draft's `some(n => !n.isRoot)` | no ghost on the shape-B stage |
| P2b | Under "hide fixtures" the guard reads the visible rows: a stage whose every expandable node is hidden renders no ghost; a stage with one visible expandable node keeps its ghost, and its act still reaches every node | the guard back on the unfiltered lists | the ghost beside the all-shared note |
| | | the act on the visible list | the ghost names the visible rows' act ("Collapse all steps in Tear down" where the whole subtree stands at its first level) |
| P3 | The four-click case is gone: on a nested Test body the header's first click closes, the second reopens | the header calling `nextStageState` again | the first click leaves it open |
| | The ghost cycles first, all, first (and on through none) with the section open throughout | the ghost closing an open section | `aria-expanded` leaves `"true"` |
| | The ghost on a closed section opens it with its act applied; it never closes a section | the ghost leaving a closed section closed | the body absent after the click |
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
  package's own `:focus-visible` ring (1 px in `--color-focus-ring`, the
  stylesheet of `@allurereport/web-components`), as every island icon
  button in the report does. No component of ours writes a ring.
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
closed (one click; it starts open) and reopened; then, on C, the ghost:
one click (all), a second (first level), the section open throughout,
the section closed with the ghost still present, and its click opening it; on B, the ghost: one
click (none: every root row closes), a second (all).

The pairs: ours and the vendored report on the same result and viewport,
the diagnosis's `repro.mjs` as the starting script, extended to both
themes; `.parity/` and `$HOME/.tmp-ci` are transient, the verdict text
filed under the change is the record.

The reading: ours AFTER matches the oracle's readings on the toggle
(`aria-expanded` and the body alternating with each click, at both
widths and in both themes, on the three shapes); the ghost reads as the
oracle's on the body (a ghost icon button at the header's right edge),
titled where theirs is mute; the hit area measures 24 px or more at 1440 and 44 px or more at
390 under a coarse pointer; the header's height is unchanged on every cell.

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
`StepRows.vue` (two style rules, far from the stage header): it lands
first, and this change's implementation opens on the tree that carries
its landing (one owner per file, rule 3); A14's cap and the ledger's
order say so. Reviews (A5, A9, A10): spec opus, two
rounds at most; code sonnet, by mutation; UI opus on the pairs, in
parallel with the code review on one commit; implementers never commit.

## 7. Risks

- [The ghost on a closed section sets rows the reader cannot see] RULED
  here, not left to the UI review (A5): it STAYS while the section is
  closed. The header row keeps one shape (a control that came and went
  with the section would shift the header at every toggle), its glyph
  and name change at the click, and the click opens the section, so
  what it set is seen (the oracle's open, section 2's row "The section");
  it never closes a section.
- [The nested guard forgoes the oracle's act on shape B] CLOSED by the
  ruling: the guard is `collectExpandable(steps).length > 0` (section 2).
- [The body's new row wrapper moves the header's box] the row is the
  flex row the other two stages already use; the header's height is a
  reading of every cell (section 5).
- [A reader relied on the header's cycle] the cycle is one Tab stop
  away, on the stage's own control, where the oracle keeps it.
