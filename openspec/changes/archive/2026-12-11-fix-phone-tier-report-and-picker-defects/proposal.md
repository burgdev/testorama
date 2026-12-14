# Fix the phone-tier report and picker defects: the Attachments preview below wide, the attach picker's panel, the filter bar's plus verb, the pane's titled keys, the phone panel sweep, the stuck hover, the dead rules outside the style blocks

## Why

THE OWNER's SPEED-UP RULING (2026-12-10, VERBATIM, the ledger's beat
"THE OWNER RULES THE SPEED-UP", `openspec/FOLLOWUPS.md`; the spelling
kept): "Yes, do the lane speed up changes. Make sure it is documented
in the skill. Try to reduce claude usage. If possible combine issues
into one proposal/spec. We need much better development speed with
sinimilar quality and guard rails .."

This is the SECOND BATCH under that ruling (the law archived as
`speed-up-lanes`; AGENTS.md A16 to A19). A16, LIKE ITEMS BATCH INTO ONE
CHANGE: one proposal, one spec with a section per item, one
implementation lane, one code review, ONE UI REVIEW: this batch moves
pixels and interactions (A18). Every item was measured on the tip
`57c0528d` before it was specified, at 390 with touch, 820, 1024 and
1440 in both themes, by the spec's lane and again by its continuation
(the record under `~/.tmp-ci/phn-spec-logs/`: the lane's sixteen logs
and shots at the root, the continuation's under `cont/`; `cont/README.md`
names every file): a hand build of the justfile's own web steps (the
install left out), binary sha256 `442f39b910d08a9c`, bundle
`index-r7r3Fx48.js`, a private server on 8978 on a CLEAN seed (the demo
seed and the journey seed) plus three idempotent seeds (a run with three
globals, a run with tagged results, a filter group with saved filters).

THE ITEMS, each verified against `openspec/FOLLOWUPS.md` or the
master's brief:

1. **THE ATTACHMENTS TAB's PREVIEW BELOW WIDE** (P2; returned by
   `fix-defects-tab-390-no-detail`, archived 2026-12-10, its design 7:
   "the Attachments tab's preview is the same class"). Measured on the
   tip: at 1440 and 1024 every input (a click, Enter, on each of the
   tab's three rows) opens the right plane (6 of 6 each, both themes);
   at 820 and 390 touch, in both themes, 9 of 9 inputs (a click, Enter,
   a real tap on each row) open NOTHING: the row bands (`sel`,
   `aria-pressed`), the hash stays `#tab=attachments`, no request
   follows, no sheet mounts. The Defects tab change's landed shape fits
   it: the sheet below wide where the test details are, the pick as URL
   state at every tier.
2. **THE ATTACH PICKER's PANEL AT 390 SITS PAST THE LEFT EDGE** (P2; the
   ledger's instance of the queued `audit-popover-hosts-shift`: "at 390
   the attach panel hangs 25 px off the left edge"). Measured: the panel
   [-25, 349] at 390 on the report detail's Defects tab, both themes, at
   open and with a search answered; [-9, 365] on the case view's mount
   (the same host); inside at 640, 820, 1024 and 1440. RULED THE
   HOST's (design 2): the engine's shift is its documented opt-in
   ("Hosts pass the prop, never reach for the card or the wrapper") and
   the host passes none. It stays in this batch; nothing returns to the
   popover-engine batch.
3. **THE FILTER BAR's PLUS VERB OPENS NOTHING BY POINTER** (P2; the
   milestone picker's UI review, 2026-12-10: "pre-existing TorFilter
   behaviour"). Measured at all four tiers in both themes: the pointer
   click's target is the bar (`DIV.torf-bar`, editing), the picker never
   mounts (8 of 8); Enter opens (8 of 8); typing then the plus opens (8
   of 8). The cause and the guard are the +N overflow counter's own
   landed class (design 3).
4. **THE WIDE PANE's DEFECT PAGER PROMISES KEYS THAT DO NOT ACT**
   (returned by `fix-defects-tab-390-no-detail`, design 7). Measured at
   1440 and 1024, both themes, focus on the picked row and focus inside
   the pane: the bar's titles promise "Previous row (←)", "Next row (→)",
   "Close the detail (Esc)" and "Full size: the whole content area
   (Shift+F)"; 80 presses, none acts. FOUND ON THE WAY, the same class
   at the sheet tier: a step pops and re-pushes the sheet's layer (the
   leave and enter motion re-run, focus falls to the new layer root), so
   the arrow after a step is dead (design 4).
5. **audit-phone-panel-widths** (P2; the master's queued sweep: "every
   phone-tier panel against the two grammars"). THE SWEEP (design 5): 24
   surface runs at 390 in both themes plus a created board's view, the
   defect detail page, the case detail page, the report detail's own
   tabs and the dashboards landing again once a board exists: 124 engine
   panels read. FINDINGS (this batch's): the report
   head's milestone combobox, the panel [72, 422]: 32 px past the RIGHT
   edge and the document widened to 422 (three report surfaces, both
   themes); the page header's description popover, the panel [-12, 378]:
   12 px past the LEFT edge (the Milestones page). None clipped; none
   under the 44 px floor where the floor law reaches (the sub-44 reads
   are controls outside the table: returned with their numbers).
6. **fix-touch-hover-stick** (P2; the no-value groups lane's O1: "the
   stuck hover square after a tap (the smallest removal
   `@media (hover: hover)`)", returned from the test batch as a CSS
   removal in `web/src`). Measured at 390 and 820 touch, both themes: a
   real tap on a group head's toggle paints the hover fill and it STICKS
   until a tap elsewhere (23 of 24 fresh contexts; the one miss is the
   head's node re-keyed after the expansion); at 1024 and 1440 with a
   mouse, hover paints and leaving clears.
7. **THE RESULT DETAIL's TAGS ROW LOSES ITS BASE RULE** (the master's
   seventh item, verified on the tip). Measured: `ComposedResultDetail.vue`'s
   base `.tags-below` rule (display flex, wrap, gap 8px, padding 0 24px,
   min-height 22px) stands after the file's last `</style>` (line 3927
   at the tip): the built CSS carries one `.tags-below` rule alone (the
   phone tier's padding), the rule dead since `9628e6c6` (2026-11-04)
   and `f9ce2e2d`'s 8 px gap (the owner's pass) never shipped; live, the
   tags row computes `display: block`, gap `normal`, and its chips stand
   edge to edge (0 px) at 1440 and 390, both themes, against
   web-ui-reports' standing "tag chips render with 8px gaps". FOUND BY
   THE SCAN ON THE TIP: `FilterGroupsEditor.vue` carries nine rules
   after its `</style>` (dead since `20e93fa8`, 2026-11-04); the
   Settings' ungrouped-filter rows render unstyled (design 7).

## What Changes

- **Item 1, the posture and the pick (design 1).** Below 1024 a picked
  Attachments row opens the report's detail SHEET (the primitive the test
  detail and the Defects pick already use), carrying the wide plane's
  payload whole: the shared AttachmentChip in its expanded posture, a
  dialog labelled "Attachment preview" whose Back reads "Attachments", no
  title. The pick is URL state at every tier: the hash's `pick` segment,
  its kind read from the id's own grammar (a `dfc_`/`sug_` id is the
  Defects tab's pick, a bare artifact id the Attachments tab's), so a
  share link `#tab=attachments&pick=<id>` and a reload reopen the preview
  on the desktop too. No auto-pick at any tier. EVERY reader of the pick
  judges its kind (a tab reads its own kind's pick alone). A pick whose
  row left the landed globals clears by a replace.
- **Item 2, the attach picker's panel (design 2).** The host
  (`ResultDefectLinks.vue`) passes the engine's `shift-into-view`: the
  panel rests at the 8 px gutter on both mounts. The engine is untouched.
- **Item 3, the plus verb (design 3).** The `filter-add` button gains the
  pointerdown focus guard (the +N overflow counter's own landed shape):
  the bar never flips to editing under the cursor mid-click, the click
  lands on the verb, the picker opens by pointer as by Enter. Verified by
  an in-page patch on the tip at all four tiers.
- **Item 4, the pane's titled keys (design 4).** While the defect detail
  owns the wide plane, the pane's keydown answers the keys its bar's
  titles promise FROM THE PANE (the registry's own posture): ← and → step
  the pick (replacing, the registry's guard), Escape runs the close
  ladder (the full-width state first, then the pick's dismissal), Shift+F
  toggles the detail's full width. And the sheet's step no longer closes
  the sheet: the pick's image and its URL agree at every render, so the
  layer stays and focus stays where the step found it.
- **Item 5, the sweep's two findings and its standing pin (design 5).**
  The milestone combobox passes `shift-into-view` and the engine's fixed
  `width` 350, its settled width (the engine measures its shift once, at
  the first placed frame, 306 wide before its rows land: the shift alone
  left the grown card at [72, 422]); it rests at [32, 382]. The page
  header's description popover is capped by its host to the card grammar
  at the phone tier (92vw: the shift alone
  would push it past the RIGHT edge, [8, 398]) and passes the shift too
  (after, emulated: [19, 378]). The sweep becomes a standing journey cell
  and its law a clause of the design-system's mobile panel widths law.
- **Item 6, the hover guard (design 6).** The runs list's group head
  toggle and narrow control hover rules gain `@media (hover: hover)`: a
  tap keeps the resting paint; the desktop's hover is unchanged.
- **Item 7, the move and the scan (design 7).** Both files' dead rules
  move inside their style blocks as written (no value change). A new law
  in the design-law ratchet, its grammar line G8 (G7 is the queued
  cross-file arm's letter): NO RULE OUTSIDE A STYLE BLOCK: the scan reads
  every `.vue` file's top level and reds any text outside every block,
  a stray `</style>`, a nested or an unclosed style block; its known
  lists EMPTY; its fixtures the pair and the near shapes; the tree pin
  (every `.vue` under `web/src` passes, its self-check leg in the same
  test) reds on the tip naming `ComposedResultDetail.vue:3927` and
  `FilterGroupsEditor.vue:582`; the computed-style cell and a journey
  cell pin the tags row's flex, wrap, 8 px gap and padding.
- **Spec:** THREE requirements MODIFIED in web-ui-reports and TWO in
  design-system, every MODIFIED block cut from the current main specs by
  a script that fails loudly on drift (`cont/build-deltas.py`). By the
  first batch's precedent (its round 1: "a batch carries a delta only for
  the item that MOVES LAW") the other items carry none: items 2 and 5's
  hosts adopt Law L38's standing "the prop is the host's to pass", item 3
  restores a law web-ui-query-builder already states (its scenarios
  click the add action), item 6 is a one-site CSS removal with no law to
  state, item 7's product fix restores web-ui-reports' standing tags law
  (its cell pins it; the law that moves is the scanner's).
- **No token, wire, migration or engine change. Not breaking.** The hash
  grammar gains a kind reading for an existing segment; no segment is
  renamed, so every share link cut before this change keeps its meaning.

## Capabilities

### New Capabilities

(None.)

### Modified Capabilities

- `web-ui-reports`, THREE requirements MODIFIED:
  - "The Attachments tab is the globals master-detail": the posture (the
    sheet below wide, the plane from 1024), the pick as URL state and its
    kind, the sheet's payload and label, the no-auto-pick law, the clear;
    five scenarios.
  - "The report's tab rides the URL hash": the pick segment's grammar
    gains the Attachments kind (the id's own grammar names its kind, a
    pick write carries its own tab, the fold names both kinds); three
    scenarios re-cut, one added.
  - "The report's selection back law": the pick's history modes cover
    both kinds; the pane's titled keys from the pane; the sheet's step
    keeps the sheet open; three scenarios added.
- `design-system`, TWO requirements MODIFIED:
  - "The mobile panel widths follow the two grammars": the edge clause
    (inside the viewport at the gutter; a host whose panel is as wide as
    the viewport caps it first) and the sweep's standing scenario.
  - "The ratchet's known lists are empty and the audit-cluster-2 debt is
    closed": the grammar line G8 (the law of its own in the ratchet loop)
    and two scenarios (a rule outside a style block reds the gate naming
    its file and line; the tags row's base rule reaches the built page).

## Impact

- **Code (by symbol; design 9):** Z1 `web/src/views/TestRunReportView.vue`
  (items 1 and 4); Z2 `web/src/lib/reportHash.ts` (item 1); Z3
  `web/src/components/defects/ResultDefectLinks.vue` (item 2); Z4
  `web/src/components/filter/TorFilter.vue` (item 3); Z5
  `web/src/components/milestones/MilestoneCombobox.vue` (item 5); Z6
  `web/src/components/ui/TorPageHeader.vue` (item 5); Z7
  `web/src/components/runs/TestRunGroupedList.vue` (item 6); Z8 the cells
  (design 9); Z9 `web/src/components/report/ComposedResultDetail.vue`
  and Z10 `web/src/components/settings/FilterGroupsEditor.vue` (item 7:
  the moves); Z11 the law (`web/tests/designLaw/laws.ts`,
  `web/tests/designLaw/scan.ts`,
  `web/tests/designSystemLaw.fixtures.spec.ts`,
  `web/tests/designSystemLaw.spec.ts`); Z12 item 7's cells; Z13 its docs
  (`DESIGN.md`'s law list, `web/STYLEGUIDE.md`'s law paragraph). NOT
  touched: `ui/TorPopover.vue` (the engine), `ui/TorSheet.vue`,
  `AttachmentChip.vue`, `DefectView.vue`, `RegistryLane.vue`,
  `DefectsView.vue`, every `known/*.json`, every token, the journeys'
  `helpers.ts`, the seed scripts.
- **Shared files:** Z3 is also the contrast batch's Z2
  (`fix-contrast-sites-3`, its items 3 and 6: style rules; this batch's
  edit is one template attribute): one owner at a time, by opening —
  the lane that opens first owns the file, the other rebases after that
  landing. The contrast batch's Z7,
  `web/tests/journey/entityIdPrefixOnFill.e2e.ts`, is NOT this batch's:
  the attach-panel cell (task 2.1) sits in the
  `run-switcher-popover-390.e2e.ts` family or a sibling, never that
  file. Z1 is the tree's hottest file (the archived Defects
  tab change's own warning). The first batch (`fix-test-mechanics-batch`,
  `web/tests` only) LANDED on the worktree's tip (`dfc94a2d`) after this
  clone's base: the implementer works on the tip that holds it, and any
  re-pin in a file it touched is named in the handoff: Z12's
  `composedResultDetail.spec.ts` (its item 8 cell reads the base
  `.tags-below` rule from the tail after the last `</style>`; item 7's
  move reds it; the cell re-cuts with the move).
- **The UI review (A18):** one review for the whole batch: the pairs and
  journey cells of design 8, both themes, 1440, 820 and 390, the
  Settings' Filters pair among them (item 7's second file).
- **The order:** a P2 live on the phone; the Attachments sibling has been
  nothing-at-all below wide since the compact posture (`c1ead7b4`,
  2026-11-14); the tags row has lost its rule since 2026-11-04.

## Returns, and what this batch takes from the queue

- RETURNED with its measure (design 4): on a POINTER open the sheet's
  focus rests on the layer root (`layers.ts`: "on open the layer's
  container receives focus"), one level above the frame whose keydown
  carries the arrows: the sheet's arrows wait for a tap into its body.
  The registry's own sheet shares the posture (measured at 820). An
  engine question (TorSheet and the layer stack), not this batch's.
- RETURNED with its evidence (design 7): the Settings' filter groups
  membership never persists. `PUT /filters/{id}` with `groupId` (the
  editor's own call) answers 200 and drops it: the server clears the id
  outside `scope=group` and group scope validates it against the RBAC
  `groups` table. A server and settings defect, its own change; until it
  lands the second file's member-chip rules revive with no pixel.
- RETURNED with their numbers (design 5): the sweep's sub-44 controls
  outside the floor law's table: the master's to rule if the floor
  should widen.
- TAKEN from batch (4) `fix-popover-engine-retake`: the two instances the
  ledger holds under `audit-popover-hosts-shift` (the attach panel, the
  milestone panel) close here as hosts' fixes; that batch's audit keeps
  its remaining hosts and the engine's default.

## Deferred

(None. The spans found on the way are absorbed and named in the proposal;
the sweep's non-findings are recorded in design 5.)
