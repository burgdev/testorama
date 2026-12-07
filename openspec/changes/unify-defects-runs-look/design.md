# Design: unify-defects-runs-look

> FALLBACK DRAFT (the GLM profile, 2026-12-07): every ruling is opus's to
> re-confirm (A6); Q1 (a), Q2 and Q8 were the master's, now RULED by the owner's word of 2026-12-07;
> section 1's fourth question is this spec's own. THE FIX ROUND
> (FALLBACK, GLM; R1's F1 to F8, N1 to N12): F1, F2 and F4 carry the
> master's rulings; opus re-confirms every one (A6).

The owner (2026-12-06), verbatim: "Do a full ui review afterwards. I still see
many issues." The owner, the same day: "Also make sure defect view and test
run look similiar." And: "Defect view is not good on mobile." Register: design (UI). Basis: DESIGN.md
"Page anatomy" (the List, the Workspace, "Defects, the member's rulings"),
"Typography & spacing"; `web/STYLEGUIDE.md` ("The list row", "The fact line",
"The grouping levels", "The page anatomy", "A11y floors"); the chapters
`web/styleguide/{TorListRow,TorPaneHeader,TorMetaLine}.md`;
`openspec/specs/design-system/spec.md` ("Members of one archetype ... keep
their row orders", "TorPaneHeader", "TorListRow", "Grouping levels are one
primitive"); `openspec/specs/web-ui-defects/spec.md` (the registry's tree, its
chips, its floors); the archived `2026-12-07-unify-defects-runs-anatomy`
(PAR-D: its rule, its pins); the review `_work/briefs/full-ui-review-2026-12-07.md`
(its Method, DEF-1 to DEF-9, RPT-2, RPT-4, Q1, Q2, Q8) and its shots.

PROVENANCE. Every symbol was read at the clone's HEAD `472fbc53`; the
review's cells were shot at `092f841c`, and its own note holds the ten
commits between behaviour-neutral for these surfaces. The lanes' build is
the truth for pixels; the numbers quoted here are the review's measurements
or are named as estimates. `TorListRow.vue`, `RunListRow.vue`,
`TorGroupLevels.vue` and `registryRows.ts` were read in full for this design.

## 0. The rule, and the oracle

PAR-D's rule stands: THE LAWFUL FORM WINS; WHERE BOTH ARE LAWFUL, THE
REFERENCE'S RICHER ANATOMY WINS; THE ARCHETYPES STAY. The reference is Test
runs, the List master, read in its own lawful forms and never in its gaps
(PAR-D design 6): the narrow row `runs/RunListRow.vue` (the list's rhythm),
`TorPageHeader.vue` (the h1), `filter/TorGroupLevels.vue` (the Group by
control). One correction to the review's reading: the reference's narrow row
is NOT title first. Its recipe is `[['status', 'id', 'meta'], ['title',
'counts']]` with `separated`: the ref on line 1, the human title on line 2.
What the registry's row lacks is the reference's BOUNDARY, and that is the P0.

## 1. The rulings, each RULED by the owner's word of 2026-12-07

The implementation proceeds on each; an overturn is one fix round on the
files named. The proposal carries them under "THE OWNER'S".

- **Q1 (a), the head: YES.** `ui/TorPaneHeader.vue` takes `size` (`'md'` the
  default, `'xl'`); at level 1 `'xl'` reads `TorPageHeader.vue`'s own rule
  (`--tor-text-xl`/600/`--tor-tracking-tight`, one line, an ellipsis); level 2
  ignores it (never larger than level 1) and every other host keeps `md` (the
  report's parity pin at 15, Cases' 15 until its change). `RegistryLane.vue`'s
  pane head passes `size="xl"`. MEASURED at 390 (the review's shot): "Defects"
  at 24px is about 96px; today's cluster (Overview, Select, the live dot, the
  refresh, the one menu) spans 243px; the row holds 362: the compact head
  stays ONE row (PAR-D's Q3). OVERTURN (option (b), a List) (CLOSED): not this change.
- **Q2, one Group by control: YES, on each surface's own dimensions.**
  Section 5. OVERTURN (CLOSED): the two hand popovers return (`button.groupctl`,
  `span.groupsel`); the registry's tree returns to one level.
- **Q8, Defects at 390: OPUS'S THIRD OPTION.** Sort leads the quick row; below
  1024 and on coarse pointers the select-all leaves the quick row for the
  Select mode's bar (PAR-D's Q5) on every host (F1: the report's Defects tab
  passes the Select mode). Section 4. OVERTURN (a wrapped quick row) (CLOSED):
  `flex-wrap` returns to `.rl-quick` and the checkbox to its start.
- **THE ROW'S LINE ORDER: KEPT (the owner's).** The review's fix direction for
  DEF-1 reads "title first, then the id". That turns OWNER RULING 2
  (`RegistryRow.vue`: "a TWO-LINE tree row in the owner's own order",
  fix-defect-list-ux, asks 1 and 2), which `design-system`'s law says SHALL
  stay. THE MASTER'S RECOMMENDATION, FOR OPUS TO CONFIRM: the order stays.
  (1) It is the owner's word and the law's letter. (2) It IS the reference's
  narrow recipe (section 0), so no parity is gained by the flip. (3) The
  mis-pairing is the missing boundary's: whichever part ends a row abuts the
  next row's first line, and a title-first row would set its facts against
  the next row's title. (4) On a phone the title owns its line; the review's
  own DEF-9 shows what a title squeezed beside an id chip reads like.
  OVERTURN (CLOSED): `ROW_LINES` to `[['status', 'title'], ['id', 'meta', 'counts']]`,
  the scenario "A defect row keeps its order" re-worded, the baselines.
- **The strips' fades (F2): the owner's ruling is the DEFAULT; the
  fine-pointer fade is the fifth ruling, RULED by the owner's word of 2026-12-07.** The
  owner's words (fix-report-overview, verbatim; PAR-D's M4): "Transition is
  only needed when I can scroll it (only on mobile or with touch)." A strip
  fades only while it can scroll: at the touch tiers as today, at the
  fine-pointer tiers only a strip that overflows (section 4's wheel makes it
  scrollable). OVERTURN (CLOSED): the fades return under `(pointer: coarse),
  (max-width: 640px)` and design 4's three rows hold at every tier, no fade.

## 2. THE P0: the row's boundary (DEF-1)

- **The hairline.** `RegistryRow.vue`'s list `TorListRow` passes `separated`
  (the List master's `RunListRow.vue` and the grouped list's `.ghead-li` wear
  it: a 1px `--color-border-subtle` top border, none on a list's first row).
  `RegistryLane.vue`'s group row (`TorListRow.group-row`) passes it too, so
  group rows and defect rows read one rhythm, as `TestRunGroupedList.vue`'s do,
  hairline for hairline (F8): the reference drops the rule under an OPEN
  header (`.ghead-li.open + .tor-list-row { border-top: 0 }`). ADOPTED: an
  open group's first row wears no top hairline; a collapsed group's header
  keeps it to the next group (that pair's gap is 8px, no line). The tall
  variant (52px, 44px at 640 and below: the owner's ask 9) stays.
- **The air, ONE mechanism on BOTH rows (F5).** The chapter gives a hanging
  row its air between rows (a `--tor-space-1` inset above and below the lines
  "so a row's second line sits nearer its own title than the next row's");
  `TorListRow` carries it in `hang` alone, which wants a line-1 title, so it
  cannot serve this recipe (its title is line 2). BOTH rows read the air
  through the HOST's block inset, reading the chapter's token:
  `.tor-list-row.reg-row { padding-block: var(--tor-space-1) }` in
  `RegistryRow.vue` and the same rule on `.tor-list-row.group-row` in
  `RegistryLane.vue` (else a group row meets its first child at about 6px);
  lawful by L30's letter, which forbids a host's `--tor-row-height` and
  `.tor-row-on` alone, and by the indent's precedent. `TorListRow.vue` is
  outside this change's zones and has one tall host in the app; a second
  surface's tall row moves the inset into the primitive (the extraction
  threshold). RECORDED: a compact row reads about 52px with the inset over
  the owner's 44 floor; a wrapped title adds its second line inside the air.
- **At every width.** Above 640 the title is one line and the 52px floor
  already carries 8px of air; the hairline does the pairing. At 640 and below
  the title clamps at two lines (fix-defect-list-ux) and only the inset keeps
  it off the next row's chip.
- **In the report's Defects tab**, by construction: `TestRunReportView.vue`
  mounts the same `RegistryLane` (`view="list"`), so the same rows render.
  Pinned there (P1).
- **Untouched:** the table form (`as="tr"`, its cells' own border), the row's
  slots and order (OWNER RULING 2), the facts' wrap law (PAR-D's M7).

## 3. The head (DEF-3, Q1 (a); PAR-D's D3 amended)

| # | The ruling | By symbol |
|---|---|---|
| H1 | Q1 (a) (design 1); the Workspace keeps its two rows from 1024 and its one row below | `TorPaneHeader`'s `size`; `RegistryLane.vue`'s `rl-pane-head` |
| H2 | The count line reads the total and the reference's facts: "in N groups" (N the level-1 groups) and "loading N of M" while the walk runs. The lane breakdown LEAVES it: the chips are that breakdown (Open, Closed, Suggested, Dismissed, Muted carry it as badges two rows below). PAR-D's D3 put it in both places, and in the 360px pane the line wrapped onto a second line that led with a dot | `:count="{ n: totalCount, noun: 'defect' }"`, `countMeta` without the lane counts |
| H3 | An empty `title` renders no title element: the count line and the top row render as they do (the report's Defects tab, section 9) | `TorPaneHeader`'s `v-if="title"` on the heading |

## 4. The bar (DEF-4, Q8, RPT-4's rows)

- **Three rows, each ONE line, at every tier, pointer and pane width.**
  `RegistryLane.vue`'s `.rl-quick` and `.chiprow` lose `flex-wrap: wrap`: both
  are the touch strip everywhere (`nowrap`, `overflow-x: auto`, the hidden
  scrollbar, `useScrollFades`' `data-scroll`), the form each already wears
  under `(pointer: coarse), (max-width: 640px)`. THE FADES follow the owner's
  law (section 1, the fifth): a strip's edge fades only while it can scroll,
  at the touch tiers as today, at the fine-pointer tiers only one that
  overflows. The snap stays a touch-tier property (`scroll-snap-type` under
  the coarse and 640 query: a snap container rounds a wheel's pixel steps).
  The bar is never five rows.
- **The quick row's order, at every tier:** Sort, Group by, Category,
  Override (`button.sortctl`, the Group by control's root,
  `button.rl-qbtn[data-testid="registry-category"]`, `[data-testid="registry-override"]`).
  `.rl-quick-spacer` retires. Sort first is Q8; Group by second keeps the
  owner's feature on-screen at 360 (MEASURED on the review's shots: Sort about
  148px, a compact Group by 126px with a level set and 167px at None; 148 + 4
  + 167 = 319 of the 344 the default pane offers, 282 of the 358 a 390 page
  offers); the two quick filters trail.
- **The select-all, on EVERY host (F1, the master's ruling).** Below 1024 and
  on coarse pointers the quick row's checkbox (`label.rl-bulk`, `bulk-all`)
  does not render: the Select mode's bar (`.bulkbar`, rendered from zero
  selected since PAR-D's Q5) carries it at its start, "All shown", checked
  when every shown row is selected, firing `toggle-all` as today. From 1024
  on a fine pointer the quick row keeps its checkbox at its start, before
  Sort (the place it has today). The rule holds wherever the lane mounts: the
  report's Defects tab passes the Select mode (section 9), else its box was a
  phone's only entry into bulk selection (the condition is the Select verb's
  own, `selecting !== undefined && (!wide || coarse)`).
- **The wheel.** On a fine pointer an overflowing strip takes a vertical wheel
  as its horizontal scroll while it can still scroll that way; at its end the
  wheel passes to the scroll container under the pointer (the lane's
  `.lane-scroll` at the wide tiers, the page at 390; the page never traps).
  One composable serves both strips, `composables/useWheelSideways.ts` (named;
  UDL-D, no orphan). GUARDRAILS (N1): it acts only while the strip can scroll
  the wheel's way; a horizontal wheel (a trackpad's deltaX) is never touched;
  a focused control scrolls into view by the browser's focus scroll, so the
  tail is reachable without a pointer; no smooth scroll on a wheel. THE
  DESIGNER'S OWN ADDITION, for opus: without it the tail of a one-line strip
  at the 360px pane is reachable by a trackpad or Shift+wheel alone.
- **Not taken, RECORDED:** the status row's More overflow (the review's fix
  direction). The owner's M4 ruling stands (the strip stays, its hit areas
  whole); its tail is the triage queue's own lanes (Suggested leads the demo's
  904 with 891), which a fade reaches in one swipe and a menu in two taps; and
  one grammar for both strips is one thing to learn.

## 5. One Group by control (DEF-2, Q2)

- **The primitive's two additions (`components/filter/TorGroupLevels.vue`,
  passed to `TorGroupByPicker.vue`).** `groups: PickerGroup[]`: the host's
  dimension vocabulary; absent, today's `groupDims(context, registries)`.
  `maxLevels: number`: the surface's ceiling (default `MAX_GROUP_LEVELS`, 3).
  On a host vocabulary the control reads no run registry: the pickers list the
  dimensions and "No grouping" alone (no Favorites, Recent or Templates), the
  add button renders only under the ceiling (no gallery at it), no grouping
  preset is fetched and no `grouping_recent` entry is written (those are run
  groupings'). THE COMPACT TIER on a host vocabulary (N10) keeps its None chip
  and drops the add button's word alone: "Group by: [None] [+]" is about 167px;
  today's form (the chip dropped too) reads "Group by: +" with no value in the
  default 360px pane; Test runs' and the dashboards' is untouched.
  `lib/groupDims.ts` is C2's, untouched (section 10).
- **Defects.** `groups` is one group, Defect: Status, Category, Test case
  (`registryRows.ts`'s `GROUP_BY_OPTIONS` labels); `maxLevels` 3; `compact`
  while the lane's root is under 640px (measured); `quick-chips` false;
  `testid="registry-group"`. The lane's `button.groupctl` and its popover
  retire. The URL keeps `?group_by=` in the levels grammar (comma-joined, in
  order; a lone key as today; an unknown key drops; empty is None):
  `useDefectsRoute.ts`'s `parseGroupBy` parses `parseLevels` and keeps the
  known keys; `setGroupBy` takes the string. A host passing no `groupBy` (the
  report's Defects tab) leaves the state to the lane's memory, as today.
- **The tree.** `groupRegistryRows(rows, levels)` returns a tree: a
  `RegistryGroup` gains `groups` (its subgroups) and its `rows` (the rows
  whose next level key is absent, under the nearest ancestor they name: the
  R7 law, never an "Unknown" group). Status keeps `STATUS_GROUP_ORDER` at
  every level; the others sort by label. `defaultExpandedKeys(levels, tree)`:
  a Status group starts expanded for Suggested and Open alone, at every level;
  every other group starts expanded. The lane renders the tree recursively:
  each group a `TorListRow.separated` treeitem (`aria-level` its depth + 1,
  `aria-expanded`, `aria-controls` naming its child groups and rows); a row's
  `aria-level` is its group's + 1. A subgroup's own indent at the wide tiers
  (N12, for the UI review): one step per depth below 1, as the reference's
  `indentNarrow` steps every depth (16px a depth), read through the registry's
  `--tor-reg-depth`. The compact tier's zero indent (PAR-D's D17) holds at
  every depth; j/k walk the rendered rows in visual order. The
  state glyph drops whenever Status is a level (its state fact stays); the
  chips row drops whenever Status is a level (the active-chip affordance
  stays, the law of "Status grouping never hides an active chip filter").
- **Cases.** `groups` is one group, Test case: Package; `maxLevels` 1 (no add
  button at one level); `quick-chips` false; `testid="cases-grouping"`. Zero
  levels read "Group by: None" (the flat list), one level "Group by: Package"
  (the package tree). The host maps the control's grammar onto its own URL
  law, `?view=tree`, which every deep link and pin keeps. `span.groupsel`, its
  popover and `groupMenuOpen` retire from `CasesView.vue`.
- **The test ids.** PAR-D's P3 named `registry-group-<key>`; they become the
  primitive's: `registry-group` (the root), `registry-group-<i>` (a level's
  pick), `registry-group-remove-<i>`, `registry-group-add`,
  `group-levels-none`. `cases-group-flat` and `cases-group-package` (the hand
  menu's rows) retire for the primitive's: at zero levels `cases-grouping-add`
  picks Package (the list becomes the tree); at one level `cases-grouping-0`
  re-picks or removes (its "No grouping" row) and `cases-grouping-remove-0`
  removes (the tree returns to the list).

## 6. The detail (DEF-5, DEF-7, DEF-9)

- **DEF-5.** `.tor-hit` on `button.dtitle-rename`, on each `button.info-link`
  (`facts-open-*`), on `DefectView.vue`'s `button.dv-updated-link` ("Show
  changes") and on each of `OverviewTab.vue`'s three run links (its
  `shortId('run', ...)` anchors: the latest failure's, and the rail's
  Created-from and Last-found rows). The traceback viewer's buttons are C3's
  (ROUTED, the proposal).
- **DEF-9.** At the compact tier (640 and below) `TorEntityId` leaves
  `.dtitle-row` and leads the facts line; the title takes the whole row. From
  641 the chip rides the title row as today.
- **DEF-7, a labelled strip.** The dots keep FX-2's grammar (the owner round
  of 2026-11-10: filled, filled, hollow; no connecting line; at most ten) and
  gain a visible lead-in fact off the same timeline, before them, in the
  HOUSE'S GRAMMAR (F7; `OverviewTab.vue`'s timeline head): "Last N runs, H
  with this defect" (H the hit dots, N the dots rendered; N is ten or fewer)
  and, at H = 0, "Last N runs, none with this defect". A tick is one run that
  exercised the defect's cases (`defectOverview.ts`): the lead-in never claims
  the project's last runs, and a nopass tick is no failure (FX-2). The strip's
  meaning is in words; a reader never needs a dot's hue for the tally, and
  each dot's name stays its run and outcome.
- **RPT-2, the defect half.** `.dhead-info` leaves `styles/detail-chrome.css`'s
  `.info-data` (whose left-border separators led a wrapped line with "|") and
  joins through `TorMetaLine`: the pill and the dots are rich items through
  the `item` slot (section 7), the counts its string items and links. FX-1's
  4px row gap (F6): the line is inline and a flex `row-gap` around one inline
  span is dead; RULED a measured gap: at least 4px between the wrapped lines'
  em boxes (their leading). FX-1 is carried under MODIFIED with that clause.

## 7. `TorMetaLine` (RPT-2, the primitive; the design-system owner)

- **The break law reverses.** Today a `wbr` precedes every separator, so a
  wrapped line STARTS with its dot (the lane F ruling the chapter records).
  Ruled: the separator rides INSIDE the item it follows, the `wbr` after its
  span; a wrapped line never starts with a separator and may end on one; the
  last item carries none, so no line ENDS on a dangling dot, and a host that
  hides an item hides its SPAN (`:has(> .info-history)`: the dots under a
  520px container), taking its separator: never the content alone (two dots).
- **Rich items.** An item may be `{ key: string }`: the primitive renders
  `<slot name="item" :item :index />` in its place, between the same
  separators, inside the item span (nowrap, as a string item). Dropped items
  (`''`, `false`, `null`, `undefined`) drop with their separators, as today.
- **Not taken here:** the report's own fact line (ROUTED, section 9).

## 8. The Custom patterns section (DEF-6, DEF-8)

- **DEF-8.** `.cps` ALREADY closes with the section rule
  (`CustomPatternsSection.vue`, `.cps { border-bottom: 1px solid
  var(--color-border-subtle) }`; the 1440 shot shows it); it gains
  `margin-bottom: var(--tor-space-2)`, and the list's first row under it wears
  no top hairline (the primitive's first-child rule), so ONE line stands with
  air between the section and the suggestions and they no longer read as the
  header's children. The change is the margin alone (P12's mutant: remove it).
- **DEF-6.** The empty branch renders the create verb under its note:
  `button[data-testid="custom-patterns-new"]` ("New standalone pattern",
  `.tor-hit`) inside the `custom-patterns-empty` branch, firing `startCreate`
  as the populated branch's does. `defectsCustomPatterns.spec.ts` pins both.

## 9. The report's Defects tab (RPT-4), and the ROUTED items

- **Taken.** `RegistryLane` takes `titled` (default true). The report's host
  passes `:titled="false"`: the lane's head passes `title=""` (H3), so no
  heading reads "Defects" under the Defects tab; the count line and the top
  row (the actions) stay. The chips are one line by section 4. THE SELECT MODE
  (F1): the same host passes `selecting` with the lane's `select` and
  `select-done` events, so the tab carries the Select verb and the bulk bar as
  the page does. THE EDIT in `TestRunReportView.vue` is those attributes and
  the flag's lines, no other (PAR-D's clause: the lane's props move it); C3
  owns the file and lands first (section 10).
- **ROUTED, BLOCKED (the report's zone):** (a) "the right pane keeps the
  previously selected test": what the right plane shows when the Defects tab
  opens is the report's state (C3 holds its tree); (b) RPT-2's glue at
  `.rp-meta`: the hand `build {{ buildOrder }}` element becomes the fact
  line's first rich item through section 7's slot. Neither is an A8 fold.

## 10. The zones, and the order

The `UDL-` prefix (unify-defects-runs-look); the map's blocks add ownership
for the change's life and name each view's WHOLE component set.

| Zone | Files | Opens |
|---|---|---|
| UDL-P | `web/src/components/ui/TorPaneHeader.vue`, `TorMetaLine.vue`; `web/src/views/styleguide/sections/{TorPaneHeader,TorMetaLine}.vue`; `web/styleguide/{TorPaneHeader,TorMetaLine}.md`; `web/tests/ui/torPaneHeader.spec.ts`, `web/tests/ui/torPageHeader.spec.ts` (its lane F pin, task 4.1), `web/tests/ui/torMetaLine.spec.ts` (new) | with wave 1, through S2 |
| UDL-D | `web/src/views/DefectsView.vue`; `web/src/components/defects/**`; `web/src/composables/{useDefectsRoute,useRegistryBulk,useWheelSideways}.ts` (the last new: the strips' wheel, named, no orphan); `web/tests/defects*.spec.ts`, `mobileDefectsLayout.spec.ts`; the journeys `ds-defects-*.e2e.ts` | wave 1 |
| UDL-F | `web/src/components/filter/{TorGroupLevels,TorGroupByPicker}.vue`; `web/tests/torGroupLevels.spec.ts` | FIRST: this change's until it lands, then the LENDER of `components/filter/**` to C2 |
| UDL-C | `web/src/views/CasesView.vue` (its `groupsel` block, `setGrouping`, the imports) with `web/src/components/cases/**` and `web/src/components/case/**` (the view's WHOLE set: under the LAST-block rule a block naming the view owns its whole reach); `web/tests/caseShellParity.spec.ts`, `caretRotationBox.spec.ts`, `auditFixCluster3.spec.ts` (their hand-control cases retire) | after UDL-F lands, on C3's tree |
| UDL-N | `DESIGN.md` ("Page anatomy"), `web/STYLEGUIDE.md` (four passages), `web/styleguide/{TorListRow,TorPaneHeader,TorMetaLine}.md`, the zone map, the visual baselines by pathspec | with each wave |

THE TWO IN FLIGHT, in the ruled order (C4, C3, C1, C2; F4). C3
`fix-a11y-floors-and-popovers` lands FIRST and shares two files with this
change (the rest of its tree disjoint), both C3's until then:
`views/TestRunReportView.vue` (C3's, the report tree; never named in a UDL
block, which would take the view's whole reach; task 4.4's attributes land on
its tree) and `views/CasesView.vue` (C3 block-borrows it for its `.rp-sbtn`
coarse rule; UDL-C's edit follows): waves 3 and 4 land on C3's tree. C2
`improve-dashboards-2` has its spec (written against today's tree) and opens
after this change lands: until then `components/filter/**` is UDL-F's and C1
is its LENDER (C2's design 9 (a) records the loan and rebases its "Grouping
levels" block on C1's). Untouched by name: `TorListRow.vue`, `RunListRow.vue`,
`TestRunsView.vue`, `lib/groupDims.ts`, `styles/detail-chrome.css`, the Go
tree. The master runs `just check-design-zones --wave UDL-P,UDL-D,UDL-F` at
each dispatch, and `--wave UDL-D,UDL-C` from wave 3.
THE ORDER: wave 1 is THE P0 (one commit of UDL-D, lifted out if the master
wills, A13 alike); wave 2 the head and the bar (UDL-P, UDL-D); wave 3 the
grouping (UDL-F, then UDL-D and UDL-C); wave 4 the detail, the section, the
report's tab (UDL-D, UDL-P); UDL-N with each.

## 11. The pins, and the mutant each one reds on (A4, A9)

Behaviour first; the test mechanics are the implementer's, checked in the
code review. Each mutant, named after "red", must fail its pin.

| Pin | What it pins | Red |
|---|---|---|
| P1 (THE P0) | At 1440 (the 360px pane), 820, 390 and 360, every registry row and group row inside `[data-testid="registry-list"]` carries `.tor-list-row-sep` and computes a 1px top border in `--color-border-subtle`, the list's first row and an open group's first row none (that pair's gap is 8px, no line; a collapsed group's header keeps the hairline to the next group); each row's block padding computes 4px, the group row's too; the gap from a row's last line's bottom to the next row's first line's top is at least 8px (4, the hairline, 4, nominal) at every tier, with a wrapped title at 390 and 360 (BEFORE: 2px, the line gap). The same holds in the report's Defects tab (`[data-testid="run-defects-body"]`) | Remove `separated` from `RegistryRow.vue`'s list form; remove the block inset from either host rule; drop the open-header rule |
| P2 | `ROW_LINES` still reads `[['status', 'id', 'meta', 'counts'], ['title']]`; at every tier the title part's top is below the id part's bottom (OWNER RULING 2 kept) | Flip the recipe to title first |
| P3 | Q1 (a): at 1440 and 390 the registry's h1 computes 24px/600; the report's and Cases' level-1 h1s still compute 15px and the compare views' `--tor-text-md`; at 390 the h1 and the Overview verb share one row and the count line sits under both | Drop `size="xl"` from the lane's head (none for the compact row) |
| P4 | The count line reads "904 defects", with " · in 7 groups" under grouping and " · loading 100 of 904" while the walk runs, and never a lane count; at the 360px pane it is one line high | Restore the breakdown in `countMeta` |
| P5 | Q8: the quick row's parts in order are `registry-sort`, the Group by root, `registry-category`, `registry-override`; no `.rl-quick-spacer`; below 1024 and on a coarse pointer `bulk-all` is absent from the quick row and present in `bulk-bar` once Select is pressed (and absent when the mode is off and nothing is selected); from 1024 on a fine pointer it is the quick row's first part; at 390 `registry-sort`'s box lies inside the viewport; the same in the report's Defects tab, whose Select verb renders below 1024 and on a coarse pointer (F1) | Restore the spacer and the old order; restore the quick-row checkbox below 1024; move the box into the bar at every tier (the fine-pointer half); drop the Select mode from the report's host |
| P6 | The strips: at 1440, 820 and 390, fine and coarse, `.rl-quick` and `[data-testid="registry-chips"]` compute `flex-wrap: nowrap` and are one line high; where one overflows its `data-scroll` is `start`, `middle` or `end` and its edge fades, where one fits neither; `scroll-snap-type` computes `none` on a fine pointer above 640; at the 360px pane the bar is three rows and the first defect row's top is below the status row's bottom; on a fine pointer at that pane a vertical wheel over `.rl-quick` moves its `scrollLeft` and not the page's `scrollY` until its end, then the scroll container under the pointer (the lane's `.lane-scroll` at the wide tiers, the page at 390) scrolls; a horizontal wheel moves nothing | Restore either `flex-wrap: wrap`; remove the wheel; never release at the end (the second half) |
| P7 | Q2, Defects' control: the quick slot holds one `[data-testid="registry-group"][role="group"]` reading "Group by: None" at every tier (the 360px pane too: its None chip stays and the add button's word drops alone); its pickers list Status, Category, Test case and "No grouping" alone (no verdict, env or build; no Favorites, Recent or Templates); `?group_by=status,category` survives a reload with the chips "Status › Category"; `?group_by=branch` reads None, ungrouped; a pick writes no `grouping_recent` value and fetches no preset; a third level is offered, a fourth is not; in the report's Defects tab a pick groups the rows and neither URL nor storage changes | Pass `context="defects"` with no `groups`; keep `recent.remember` |
| P8 | Q2, the tree: with `?group_by=status,category` and a fixture of two Suggested rows (one with category "ui", one with none), one Open and one Dismissed: Suggested is a level-1 group holding a level-2 group "Ui" with the first row and the second row DIRECTLY under it, no "Unknown"; every group root is `role="treeitem"` with its `aria-level`, `aria-expanded` and `aria-controls` naming each child group and row; a row under "Ui" carries `aria-level="3"`; Suggested and Open start expanded and every other Status group collapsed, at every level, while under Category at level 1 every group starts expanded; with Status a level no row shows the state glyph and the chips row is absent while, with a chip active, the filter note renders (the note is `v-if` on an active chip set); the count line reads "in 3 groups" | Group by the first level alone; synthesize an "Unknown" group |
| P9 | Q2, Cases: `CasesView.vue` holds no `.groupsel`; its quick slot holds `[data-testid="cases-grouping"][role="group"]` reading "Group by: None" flat and "Group by: Package" at `?view=tree`; its picker lists Package and "No grouping"; no add button at one level; a pick writes `view` and nothing else; `caseShellParity.spec.ts` passes on the new ids (`cases-grouping-0`, `cases-grouping-add`, `cases-grouping-remove-0`); `caretRotationBox.spec.ts`'s Cases case ("the cases grouping caret") and `auditFixCluster3.spec.ts`'s two CasesView cases (the `.groupsel-pop` block, the `groupsel-caret` TorIcon) RETIRE with the hand control (the primitive has no caret) | Restore the hand popover |
| P10 | DEF-5: at 390 with a coarse pointer the effective hit box (an `elementFromPoint` probe) of `defect-rename`, each `facts-open-*` link, "Show changes" and each of the overview's three run links measures at least 44px TALL (the shared .tor-hit law's never-sideways clause: the inline fact links and the rail's run links are adjacent inline targets, their floor is the height) and the square rename trigger measures at least 44px both ways | Remove `.tor-hit` from any one |
| P11 | DEF-6: with zero custom patterns the opened section renders `custom-patterns-empty` and `custom-patterns-new`, and the verb opens `custom-patterns-create-editor` | Leave the verb in the populated branch alone |
| P12 | DEF-8: `.cps` computes a 1px bottom border in `--color-border-subtle` and a margin below; the first suggestion row after it computes `border-top-width: 0`; the toggle's bottom to that row's top is at least 8px | Remove the margin (the rule already stands) |
| P13 | DEF-7: for a timeline of ten hit dots the lead-in reads "Last 10 runs, 10 with this defect", for three dots with no hit "Last 3 runs, none with this defect", and a nopass dot counts in N and never in H; at most ten dots render; each dot link's accessible name names its run; H equals the Test runs tab's badge when the timeline is ten or shorter | Remove the lead-in |
| P14 | DEF-9: at 390 the id chip's top is below the title's bottom and the title's width is at least 300px (BEFORE about 240); at 1440 the chip and the title share the row | Restore the chip to `.dtitle-row` at the compact tier |
| P15 | RPT-2, the primitive: in a 120px box no rendered line starts with "·" (a Range probe per line) and each separator sits on the line of the item it follows; a `{ key }` item through the `item` slot takes a separator on each side; a dropped item takes none; a rich item whose span the host hides takes its separator with it, one mid-dot left between its neighbours | Move the `wbr` back before the separator; render a separator outside its item's span |
| P16 | RPT-2, the header: `.dhead-info` holds `[data-testid="tor-meta"]`; its rendered text holds no "|"; its font-size computes the primitive's `--tor-text-sm`; at 390 its wrapped line does not start with a separator; whole facts still wrap, never words, and the gap between wrapped lines' em boxes (the line pitch less the font size) measures at least 4px; under a 520px box the dots are gone and no two mid-dots stand side by side (rendered probes: `defectsHeaderFx.spec.ts`'s source read of `row-gap: 4px` retires with the inline line) | Restore `.info-data`; set the fact line's line-height to 1; hide the dots' content alone |
| P17 | RPT-4: in the report's Defects tab `[data-testid="run-defects-body"]` holds no heading whose text is "Defects"; its count line renders; P1's, P5's and P6's probes hold there (F1: the tab's Select verb renders below 1024 and on a coarse pointer, its bar from Select) | Restore the lane's title for the report's host; drop the tab's Select mode |
| P18 | The recipes, each whole: (a) the committed baselines: the `defects` keyView at 1440 in both themes and the `cases` keyView refreshed WITH their diff images (Cases' quick row moves), the `report` and `runs` keyViews re-compared unchanged; the `styleguide-TorPaneHeader-{light,dark}-{desktop,390}` and `styleguide-TorMetaLine-{light,dark}-{desktop,390}` baselines (their sections change) with their diff images; all six keyViews re-compare: any that moved through the break law (a wrapped fact line in the overview's cards) is refreshed with its diff image and named; (b) the review's own `capture.mjs` re-run on the lane's build for `defects`, `defect-detail`, `run-report` (its Defects tab) and `cases`, before and after: rows with no boundary 0 (BEFORE every one); Defects' h1 24px at every tier (BEFORE 16), the report's 13px h1 at 390 untouched by this change; rows before the first defect at 1440: three filter rows and the Custom patterns row (BEFORE five and one); at 390 Sort on-screen, two strips each with a fade (BEFORE Sort off-screen); at 360 the head's cluster (245 + 8) wraps under the 82 to 96px title (Q3's rule, lawful: 336 held); the sheet's controls under 44px on touch 0 at this change's sites (BEFORE five); no new axe failure; `scrollGate` where the before passed | A refreshed baseline without a diff image fails the review, by the rule |

## 12. The UI review's oracle (opus, in parallel with the code review: A10)

1. **The pairs, same data, same recipe.** BEFORE is the review's cells
   (`~/.tmp-ci/fur/shots/`); AFTER the same list regenerated by `capture.mjs`
   on the lane's build. Read in pairs: `runs-390-light` with `defects-390-light`
   and the 360 and dark twins; `runs-820-dark` with `defects-820-dark`;
   `runs-1440-light` with `defects-1440-light`; `cases-390-light` and
   `cases-1440-light` before with after (the one control);
   `flows/F3-defects-tab` and `flows/F6-sheet`, `defect-detail-390-light`,
   `defect-detail-1440-light` before with after.
2. **The glance test** (the anatomy design's eight questions) per sheet, on
   the Workspaces' row for Defects and the Lists' for Test runs; question 1
   (the title's y) asked across the two surfaces with Q1 (a) as its expected
   answer (24 beside 24); the P0's own question: point at a title, name its id.
3. **The tiers of the skill:** opus for the surface audit (both themes, 1440,
   820, 390, 360), sonnet for the component states and the re-check (the
   strips at their two scroll ends, the tree at three levels, the sheet's
   controls), glm-5.3-flash for did-it-render.
4. **Q2's tree at every level count** (none, one, two, three), both themes.

## 13. Risks, and what is not ruled here

- [The compact row grows past the owner's 44] RULED: 44 stays the floor; the
  air is the chapter's own token, and the P0 is the owner's word.
- [The wheel traps the page] RULED: it passes to the scroller under the
  pointer at the strip's end; P6 pins both halves.
- [Q2 moves Cases' pins] RULED: two specs move to the primitive's ids (P9);
  the URL law is Cases' own.
- [The grouping primitive is C2's file] RULED: C1 is the lender (section 10):
  C1 lands first and C2's spec is written against the tree this change
  leaves; two optional props change no caller's defaults.
- Not ruled here: the proposal's "Deferred, BLOCKED" list (the report's right
  pane and fact line, the traceback viewer, Cases' scale, the List option,
  the More overflow, Custom patterns' place, the narrow tier, Settings).
