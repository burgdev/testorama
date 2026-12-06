# Design: unify-defects-runs-anatomy

The owner (2026-12-06), verbatim: "Also make sure defect view and test run look
similiar." and "Defect view is not good on mobile." Register: design (UI). Basis:
DESIGN.md "Page anatomy" (the archetypes, the member table), "Typography & spacing"
(the type scale, the Allure parity pin, the content floor `--tor-text-min`, the
filter geometry) and "The defect lifecycle grammar"; `web/STYLEGUIDE.md` ("A11y
floors", "The list row", "The pager", "The copy laws", "The page anatomy");
`openspec/specs/design-system/spec.md` (the primitive requirements, L30 to L36,
the anatomy's copy); `openspec/specs/web-ui-shell/spec.md` ("Tab strips scroll with
an overflow affordance"); `openspec/specs/web-ui-dashboards/spec.md` ("Quick access
is a tab strip": the tabs law); the archived `2026-12-05-add-ui-page-anatomy`
(designs 2, 5, 7 and 9); the survey `_work/briefs/defects-runs-parity-survey.md`.

PROVENANCE. The survey read `898d55b3`; between it and HEAD (`cbbfa9b2`)
fix-web-followups landed (`TorPopover.vue`'s dev warning, the milestone frame
token, two colour lines): no ruling below turns on those lines, and every symbol
cited here was re-verified at HEAD. ONE ESTIMATE, labelled as one: an AFTER
layout approximated by injected styles over the demo's BEFORE build
(`$HOME/.tmp-ci/parity-spec-shots/estimate.cjs`; GETs only, a fresh context).
It reproduces the survey's BEFORE (first row y323, the chips 491px in 374, the
reference y281) and sizes two variants of the chip row (design 5, M4). The lanes'
build is the truth; the estimate only sizes design 8's budget.

## 0. The rule, and the reference

**The lawful form wins; where both are lawful, the reference's richer anatomy
wins; the archetypes stay.** The reference is Test runs, the List master
(`views/TestRunsView.vue`). Defects stays a Workspace (the anatomy design's R1:
the slots are unified, the layouts kept): nothing here moves it onto the List.
What converges is every element the two share: the head's count and verbs, the
filter bar's controls, the rows and the group rows, the long list, the empty
state's words, the detail's head and tabs, the words. The reference is no oracle
where it is not lawful itself: its four gaps are design 6, so citing it never
spreads a defect.

## 1. The five rulings, each PENDING THE OWNER'S WORD

The implementation proceeds on each; the owner may overturn; the overturn's
cost is named. The proposal carries them under "THE OWNER'S".

- **Q1, the registry's type scale: YES.** `DefectsView.vue`'s root drops
  `tor-type-v1` (a recorded copy of the report's head, not one of DESIGN.md's
  four parity roots). The registry reads the app scale: `--tor-text-md` 16,
  `--tor-text-xs` 12, and `--tor-text-2xs` equals `--tor-text-min`, so the 11px
  step has nothing left to license. Recorded consequences: the per-use ledger of
  `defectsFloorsFx.spec.ts` reduces to "no content rule under
  `--tor-text-min`"; the detail's COPIES of the report's chrome (the tab strip,
  the "Latest failure" card) grow one pixel with their host (they are the
  registry's copies; the embedded islands carry their own styles); every size
  moves at every tier, so the baselines refresh WITH their diff images (P14).
  Cases keeps its class (its own change). OVERTURN: the class stays and M2
  closes by two rules instead (`.facts` and the chips read `--tor-text-min`):
  the same files, one task longer.
- **Q2, a manual refresh: YES.** `button[data-testid="registry-refresh"]` beside
  the live dot in the pane head's `actions`, at every tier: the registered
  `refresh` glyph, `aria-label` "Refresh defects", `--tor-control-h` plus
  `.tor-hit`. It runs `load(true)`, the live classify path: an arrival lands in
  place only at the top of the list with the pointer clear and otherwise waits
  at `TorNewItemsPill` (the live-updates law). No Auto pill: the registry's
  arrivals already wait at the pill, so there is nothing to pause.
- **Q3, one row below 1024: YES, in zone P.** In `ui/TorPaneHeader.vue`, below
  1024 (the 1023 line, L8's) a level-1 header renders ONE wrapping row: the h1
  first, then the top row's parts at its right in their order (`back`, `nav`,
  the live dot, `actions`); a part that does not fit wraps under the title,
  right-aligned, as `TorPageHeader`'s actions do; the count line renders under
  that row and spans its width; the separate top row renders from 1024 up only.
  Level 2 is unchanged. The report, Cases and Defects move together with no edit
  to their files; their compact baselines refresh. In the registry zen and the
  help trigger ride the `TorToolbarMore` below 1024 (the List's own compact
  rule), so at 390 the row holds "Defects", "Overview", "Select", the live dot
  and the one menu. OVERTURN (two rows stay): the media rule goes; zone P
  shrinks to `TorSheet` and the scan.
- **Q4, the tabs on a phone: THE TABS LAW, a More menu.** In `DefectView.vue`
  below 1024 the tabs beyond the measured strip width collapse into a More menu
  (DESIGN.md's tabs law; the precedent by symbol is `DashboardTabs.vue`'s
  `recomputeOverflow`): the tabs that fit render, in `TABS` order; the rest are
  items of one `TorPopover` `kind="menu"` whose trigger reads "More" with the
  registered `more` glyph, and reads the active tab's label while the active
  tab is among them; an item carries its tab's label and count and activates
  it; a `ResizeObserver` re-measures. From 1024 the strip keeps its scroll and
  fade (`useScrollFades`). The measuring rides one small composable
  (`composables/useTabOverflow.ts`, new). NO new `ui/` primitive: two sites
  stand (the dashboards' strip and this one) and the extraction threshold is
  three. OVERTURN (wrap): the tablist takes `flex-wrap: wrap` below 1024 and
  the composable is not created.
- **Q5, selecting on a phone: A VISIBLE SELECT VERB, never a long-press.**
  `button.tor-pane-header-verb.tor-hit[data-testid="registry-select"]` in the
  pane head's `nav`, beside the Overview verb, rendered at the compact tier and
  on coarse pointers. It enters selection mode (a flag in
  `composables/useRegistryBulk.ts`): every row's checkbox is revealed; a tap on
  a row toggles its selection and never opens it; the bulk bar renders from
  zero selected, its verbs disabled at zero and a "Done" verb that leaves the
  mode; Esc leaves it (the last rung of `escLadder()`); the keyboard's `x` and
  `X` are unchanged. OVERTURN (a long-press): the verb goes and the row grows a
  pointer timer; the laws' "every hover affordance has a tap and a keyboard
  equivalent" still asks for the verb, so the overturn is recorded, not advised.

## 2. The head and the bar (D1 to D10)

| # | The ruling | By symbol |
|---|---|---|
| D1 | The primitive stays `TorPaneHeader` at level 1: the Workspace's archetype | `RegistryLane.vue`'s `rl-pane-head` |
| D2 | Q1 (design 1) | `DefectsView.vue`'s root |
| D3 | The count line keeps the breakdown and gains the reference's facts: under grouping "in N groups" (N the rendered groups); while the walk runs "loading N of M" (design 3, D18) | `:count="{ n: totalCount, noun: 'defect' }"`, `countMeta` |
| D4 | Q2 (design 1); the `TorLiveDot` stays the registry's own state, as today | the `actions` slot |
| D5 | The one menu reads "Defects menu"; each `moreItems` entry wears an `icon` (a registered glyph name, never a new one); "Show as table" and "Show as list" from 1024 up (D19); zen and help join below 1024 (Q3) | `TorToolbarMore`, `moreItems` |
| D6 | The bar's three rows stay (search, quick, status) | `TorFilterBar` |
| D7 | The placeholder takes the Cases form: one short line that keeps the promise, "Search defects: words, status==open, category==product"; the `aria-label` keeps the whole promise (titles, messages, test cases) | the `TorFilter`'s `placeholder` |
| D8 | The sort trigger takes the List's grammar at every tier: one control at `--tor-control-h` with `.tor-hit`, "Sort: <key>", the direction an arrow glyph (`sort-up`, `sort-down`), a caret; its menu lists `SORT_MENU` and the direction pair ("Ascending", "Descending"); a re-click on the same key still flips the direction; its text never collapses to an icon (m6) | `button.sortctl.tor-hit[data-testid="registry-sort"]`; the grammar is `TestRunTable.vue`'s `.sortctl` and `.sort-dir`; `.sortbtn` retires |
| D9 | The Group by control rides the `quick` slot at every tier (the Workspace law, design 2): one control reading "Group by: None" (None, Status, Category or Test case) with a caret, opening a `TorPopover` menu of `role="menuitemradio"` items (the `registry-group-<key>` test ids move to the items); the state rides the URL as `?group_by=`, an absent or unknown value reading None; the rail retires | `button.groupctl.tor-hit[data-testid="registry-group"]`; `useDefectsRoute.ts` gains `groupBy` and `setGroupBy` through `writeQuery`; `.rl-group-rail`, `GROUP_SESSION_KEY`, `loadGroupBy` and `pickGroup`'s session write retire |
| D10 | The lane chips stay in the `status` slot (the recorded reason: the lane words are not palette statuses) | `div.chiprow[data-testid="registry-chips"]` |

## 3. The body, the bug, the words (D11 to D20, D24)

- **Not moved (R1, recorded):** the body's two forms (D11), the row's slot order
  (D12: the owner's "OWNER RULING 2", id first and the title on line 2), the row
  heights (D13), the text facts against counters (D14).
- **THE BUG (M9), first.** `.dopen { position: absolute; inset: 0 }` in
  `RegistryRow.vue` is the list row's stretched open verb. Unscoped, it catches
  the table row's title button too, whose containing block is the page section
  (`.defects { position: relative }`): every title lands at the page's top-left
  and the Title column reads blank at every tier. Ruling: the rule is scoped to
  the list row (`.reg-row .dopen`). P8. The master may lift this one-line fix
  out as the day's micro-change (A13); it lands first in either case.
- **D15, group rows.** `TorListRow as="li"` per group in `RegistryLane.vue`, its
  root the treeitem (`role="treeitem"`, `aria-level="1"`, `aria-expanded`, and
  `aria-controls` naming its rows): `#title` the toggle
  `button.ghead-toggle.tor-ring-inset` (the chevron and the label: the
  treeitem's activation target, as the tree law says); `#meta` the
  pluralized count through `pluralize` ("2 defects"), then the lane
  breakdown when the group mixes lanes ("2 open · 1 suggested": the head's
  own grammar). `#status` and `#counts` stay empty: a lane has no single
  state glyph (the lifecycle grammar gives glyphs to states, and the lanes
  Open and Closed each hold several), and no sums are invented (D14). One
  line at every tier. The hand `li.group` and its "(n)" pill retire.
- **D16, the expand.** `aria-controls` as above. No group notes: the walk (D18)
  loads the whole set, so no group is paged. The state glyph still drops
  under Group by Status (one control per dimension, as today); the state
  FACT stays, because the Open lane holds New and Open alike.
- **D17, the child rows.** At the compact tier (640 and below) a child row's
  indent is 0: the group row above says the group, and the 38px indent ate the
  title's width (M6). The narrow and wide tiers keep the indent.
- **D18, the walk.** `load()` keeps its first pages (the first paint is today's).
  Then each source whose `page.total` exceeds its rows is walked on `offset`
  (one request per source in flight; the page size the implementer's, inside
  the server's), under a token per load: a new load (a search, a filter, a
  refresh, an unmount) drops the last. The pages STAGE: `countMeta` reads
  "loading N of M" as they arrive (N the rows fetched, M the sum of the five
  row feeds' totals) and the rows on screen do not move; when the walk settles
  the staged rows land in the list, which takes its sort ONCE (the merge of
  five client-sorted sources makes a page-at-a-time landing a shuffle under
  the reader). `pageNote` ("showing the first page") retires; a source whose
  page fails ends its walk, lands what it fetched, and raises one note under
  the list with Retry, "Could not load every defect." (the reference's `gnote`
  grammar). The DOM window is DEFERRED (the proposal).
- **D19, the table.** From 1024 up "Show as table" renders
  `table.reg[data-testid="registry-table"]` with its sortable heads (`aria-sort`,
  as today) and body rows `TorListRow as="tr"` (`RegistryRow` in table mode on
  the primitive: L30's letter). Below 1024 it is NOT offered: the menu item and
  the Overview's "Show the table" verb hide, and `laneView` reads list. The
  Workspace's body is the two-line list at every tier (the anatomy's law), and a
  table that becomes that list is no alternative: chosen over the List tables'
  tier switch because that switch would render the rows the pane already shows.
- **D20, the empty state's words.** "No defects match this filter" with the verb
  "Clear the filters" (`tor-verb`; it clears the chips, the search, the
  structured filter, Category and Override); "No defects yet" stays. "No matching
  rows", "No rows" and "No {set} rows match {via}." retire.
- **D24, one noun.** "Defects" and "defects" in every name and state: "Registry
  menu" to "Defects menu", "Sort the registry" to "Sort defects", "Group the
  registry by" to "Group defects by", the list's `aria-label` "The defect
  registry" to "Defects", "Resize the defect registry" to "Resize the Defects
  pane", "Back to the registry" to "Back to Defects". Code identifiers and URLs
  keep `registry` (the test ids, the storage keys): the gate is the
  user-facing strings (P11).

## 4. The detail, its sheet, its Test runs tab (D21 to D25, M10 to M14)

- **D21 stays:** the right pane at wide, the `TorSheet` below 1024, the cold
  deep link opening the sheet.
- **D22.** The hand `header.dhead` (`DefectHeader.vue`) stays at wide by design
  9's recorded exception. In the sheet (`sheet`) `nav.dhead-crumb` ("Defects /
  New") does not render: the bar's "‹ Defects" is the one parent name (design
  5's ONE back) and the state is the pill's to say.
- **M11.** `TorSheet` takes no `title` from the registry: the primitive's
  `title` becomes optional and renders no `.tor-sheet-title` without one
  (`label` keeps naming the dialog); `h2.dtitle-main` is the one title. The bar
  carries the back and the pager cluster only. Below 1024 Change state and
  Compare ride the `TorToolbarMore` of `.dactions` (the `TorDetailHeader`
  contract: one primary, then More), so the action row is one at 390 and at 360;
  the `details.dmenu.state-menu` and the Compare split keep their wide form.
- **M12.** Q4 (design 1).
- **M13.** `DefectLifecycleTrack.vue` below 1024: `.ltrack-row` wraps, one
  `.ltrack-node` per line (glyph and word whole), the `.ltrack-exit` on its own
  line; the connectors between the nodes hide there (a wrapped connector joins
  nothing). From 1024 the track is today's.
- **M14.** `OverviewTab.vue`'s strip: a strip whose every tick is zero renders
  no tick (the sentence above it already says "0 with this defect"); a strip with
  a hit keeps its ticks, each with its `title` (`tickTitle`).
- **M15.** Kept: the error card is the report's parity component.
- **D25, the Test runs tab.** `RunsRow.vue` renders `TorListRow as="li"` with the
  tree's marks on its root (`role="treeitem"`, `aria-level="2"`, the roving
  tabindex, `aria-expanded` where the row discloses): `#status` the match badge
  (shape and word, as today); `#title` the test's full name as the result link
  (`router-link.r-main`); `#id` the res_ id (auxiliary mono, `action="none"`);
  `#meta` the run and branch facts; `#actions` the compare verb and the attempts
  disclosure. They are SIBLINGS (the no-nesting law).
  `RunsGroupHeader.vue` renders `TorListRow as="li"` (`role="treeitem"`,
  `aria-level="1"`): `#status` the run's verdict through `TorStatusLabel` where
  the feed carries it; `#title` the run link BESIDE the disclosure
  `button.r-gtoggle` (the M8 contract: the toggle holds only its chevron);
  `#meta` the group's "n of M failed with this defect". `TorCounterBar` and
  `RunTriage` are NOT worn: the occurrences feed carries no run counters, and no
  wire field is added here (the proposal, deferred 2). The pager keeps its
  recorded walk ("Load more", no count) until the feed sends a total. Every
  `defectsRuns*.spec.ts` stays green but for the roots; the test ids stay.

## 5. The mobile wave's own rows (M1 to M17)

| # | The ruling | Where |
|---|---|---|
| M1 | Q3 (design 1) | `TorPaneHeader.vue`, `RegistryLane.vue` |
| M2 | The facts read `--tor-text-min` at every tier: the compact rule `@media (max-width: 640px) { .facts { font-size: var(--tor-text-2xs) } }` goes; with Q1 the id and kind chips read 12 too | `RegistryRow.vue` |
| M3 | Every registry control reads `--tor-control-h` and wears `.tor-hit` (44 on a coarse pointer): the chips, the sort and Group by triggers, Category and Override, zen and help, the bulk bar's buttons, the Overview's fact buttons, Custom patterns' toggle; the select-all label wears `tor-hit-box`; the chip row takes the quick row's hit padding (`padding-block: 9px; margin-block: -9px`), which its touch strip lacks today | `RegistryLane.vue`, `RegistryRow.vue`, `DefectsOverview.vue`, `CustomPatternsSection.vue` |
| M4 | The chip strip STAYS (the owner's ruling: "Transition is only needed when I can scroll it (only on mobile or with touch)"); its hit areas are whole (M3) and its fade is `useScrollFades`' (`data-scroll`); the squeeze law is today's (Total's word drops first). The wrap was measured and not chosen: the first row falls from y283 to y319 at 390, and a badge-only chip is a mark without its word (M14's law), so the chips keep their words | `RegistryLane.vue` |
| M5, M6 | D9 and D15 to D17 (design 3) | `RegistryLane.vue`, `RegistryRow.vue` |
| M7 | The reference's rule (`RunListRow.vue`: a minimum, then the wrap): `.facts` keeps a minimum of its first two facts; when line 1 cannot hold the status, id and kind chips beside it, the facts group (with the sparkline) drops WHOLE to its own right-aligned line under line 1 (a third line is fine; a truncated fact is not); the kind chip keeps its word (M10's law) | `RegistryRow.vue` |
| M8 | The Overview is a verb, never a stack: `button.tor-pane-header-verb.tor-hit[data-testid="registry-overview-btn"]` in the pane head's `nav` (the Workspace's form: the report's and Cases' `onOverviewButton`). Wide, it clears the selection (the pane is the Overview). Below 1024 it opens the Overview in a `TorSheet` (`route-bound`, `back-name="Defects"`, `label="Defects overview"`, no title: the Overview's own level-2 header is the title), the URL unchanged; a number tapped sets its chip (`onOverviewFilter`) and closes the sheet; a latest row opens that defect's sheet (`openDefect`). The stacked `div.def-scroll[data-testid="defect-detail-scroll"]` renders from 1024 up only. Two older pins retire by name and are replaced: `mobileDefectsLayout.spec.ts`'s "the defects page stacks at the narrow tier" and `defectsCompactSheet.spec.ts`'s "with NOTHING selected the stacked OVERVIEW stays below the list" | `DefectsView.vue`, `RegistryLane.vue` |
| M9 | The bug (design 3) | `RegistryRow.vue` |
| M10 | D7 | `RegistryLane.vue` |
| M11 | Design 4; P10 | `DefectsView.vue`, `DefectHeader.vue`, `TorSheet.vue` |
| M12 | Q4 | `DefectView.vue` |
| M13, M14 | Design 4 | `DefectLifecycleTrack.vue`, `OverviewTab.vue` |
| M16 | Q5; the bulk bar's buttons at the control height | `RegistryLane.vue`, `useRegistryBulk.ts` |
| M17 | Custom patterns at the compact tier: the chevron, "Custom patterns" and a count badge at the control height; the byline (`.cps-byline`) moves inside the opened body. Its place (the first block in the scroller) is the recorded P0 ruling and stays | `CustomPatternsSection.vue` |

## 6. The reference's own gaps (zone R)

- **R1.** `TestRunsView.vue` assigns `groups.value = env.data` unchecked: an
  unknown `?group_by=` answers `data: null`, and the `.forEach` that follows
  throws the page into `TorErrorState` at every tier. Ruling: an unknown or null
  answer renders the ungrouped list and the key leaves the URL; never the error
  state. P13.
- **R2.** `TorGroupByPicker.vue` reads "Group by" + "nothing" against the
  anatomy's copy law ("Group by: None"). The file is improve-dashboards'
  (DASH-G: the `mode` prop, the Recent gallery), and that change's delta and
  zero-level chip read "nothing" today. ROUTED, not taken: the copy is a
  VERBATIM-TRIVIAL fold for the master at DASH-G's landing (A8: a message
  string, no logic): the picker's zero-level word "nothing" to "None". Zone R
  verifies it after the rebase (P13) and opens no edit on the file.
- **R3.** `TestRunGroupedList.vue`'s wide single-key head is a hand `tr.ghead`
  (its compact twin `TorListRow.ghead-li` is lawful). The file is
  improve-dashboards' (DASH-L reworks the grouped list in its wave 3). ROUTED
  the same way: DASH-L carries the row if its rework touches it; else zone R
  lands it after the rebase. P13.
- **R4.** The reference's header controls are 32px with no hit pseudo on a
  coarse pointer (the live pill, the refresh, the Group by trigger). Ruling:
  `.tor-hit` on each, in zone R. The lawful form is the control height plus the
  pseudo (`button.sortctl.tor-hit[data-testid="testrun-sort-trigger"]` measures
  151 by 42 today), never "what Test runs does". The reference's 42px rows are
  the List row's recorded height and are not this change's.

## 7. The zones, and the order

The `PAR-` prefix (parity): the map already owns S, C, D, F, E, A1, A1b, A2, B
and P.

| Zone | Files | Opens |
|---|---|---|
| PAR-P | `web/src/components/ui/TorPaneHeader.vue`, `web/src/components/ui/TorSheet.vue`; `web/src/views/styleguide/sections/TorPaneHeader.vue`, `TorSheet.vue` (their fixtures); `web/tests/ui/torPaneHeader.spec.ts`; the three specs that mount `TorSheet` (`web/tests/mobileReportCompact.spec.ts`, `web/tests/ui/askLook.spec.ts`, `web/tests/ui/exitRace.spec.ts`: read, edited only if the optional title moves them); `web/tests/designLaw/migratedViews.ts` (the Defects entry's `rows`), `scan.ts`, `laws.ts`; `web/tests/designSystemLaw.spec.ts`, `designSystemLaw.fixtures.spec.ts` | the scan in wave 1; the two primitives in wave 2 |
| PAR-D | `web/src/views/DefectsView.vue`; `web/src/components/defects/RegistryLane.vue`, `RegistryRow.vue`, `registryRows.ts`, `DefectHeader.vue`, `DefectView.vue`, `DefectLifecycleTrack.vue`, `overview/DefectsOverview.vue`, `overview/DefectBars.vue`, `tabs/OverviewTab.vue`, `CustomPatternsSection.vue`, `runs/RunsSurface.vue`, `runs/RunsRow.vue`, `runs/RunsGroupHeader.vue`; `web/src/composables/useDefectsRoute.ts`, `useRegistryBulk.ts`, `useTabOverflow.ts` (new); `web/tests/defects*.spec.ts` (among them `defectsFloorsFx.spec.ts`, whose ledger Q1 voids, and the `defectsRuns*.spec.ts`, the runs tab's roots), `web/tests/mobileDefectsLayout.spec.ts`; the journeys `ds-defects-sheet.e2e.ts`, `ds-defects-zen.e2e.ts`, `mobileDefectsComments.e2e.ts` | waves 1 and 2 |
| PAR-R | `web/src/views/TestRunsView.vue`; `web/src/components/runs/TestRunGroupedList.vue`; `web/tests/runsFilterBar.spec.ts`; the journeys `ds-runs-*.e2e.ts` | after improve-dashboards lands |
| PAR-N | `DESIGN.md` ("Page anatomy"), `web/STYLEGUIDE.md` (the TorPaneHeader and TorSheet rows), `web/styleguide/TorPaneHeader.md`, `web/styleguide/TorSheet.md`, the design-system zone map; the visual baselines by pathspec | with each wave |

DISJOINT from the three in flight: improve-dashboards (DASH-S, C, G, L, D),
fix-server-red-set-2 (the `internal/server` tests, the justfile) and
fix-report-stage-toggle (`ComposedResultDetail.vue`): no file is shared but
improve-dashboards' DASH-L and DASH-G with PAR-R. THE ORDER: improve-dashboards
lands first; PAR-R opens on the tree that carries its landing and rebases, and
this change LANDS after it. PAR-P and PAR-D share no file with it and may open
earlier by the master's call under A14. `DESIGN.md` and `web/STYLEGUIDE.md` are
shared by section (theirs: the dashboards; ours: the page anatomy and two rows);
the `runs` and `report` baselines are refreshed once each by whichever lands
second. `migratedViews.ts` takes one small diff. Untouched by name: every other
`components/ui/` primitive, `TorGroupByPicker.vue`, `DashboardTabs.vue`,
`components/report/**` and the Go tree. The master runs
`just check-design-zones --wave PAR-P,PAR-D` at each dispatch. The straddlers
that name both zones' files (`web/tests/intentTokenMigration.spec.ts`,
`refreshStates.spec.ts`, `reportBackNavigation.spec.ts`,
`reportDefectsPicker.spec.ts`, `reportDefectsTabLink.spec.ts`,
`reportRunSuggestions.spec.ts`, `reportV3List.spec.ts`) take ONE owner at the
brief, by the master's call, and are read by eye at each opening.

## 8. The pins, and the mutant each one reds on (A4, A9)

Behaviour first; the test mechanics are the implementer's, checked in the code
review. Each mutant, named after "red", must fail its pin.

| Pin | What it pins | Red |
|---|---|---|
| P1 | At 390 with nothing selected `[data-testid="defect-detail-scroll"]` is absent and the head carries `[data-testid="registry-overview-btn"]`; tapping it opens the sheet (`[data-testid="detail-sheet"]`) holding the Overview's heading; at 1440 with a selection the same verb clears the selection and the Overview pane renders | Restore the stacked branch below 1024 in `DefectsView.vue` |
| P2 | Every group row's root carries `.tor-list-row` and `role="treeitem"` with `aria-expanded` and `aria-controls`; its meta reads "2 defects" through `pluralize`, then the lane breakdown for a mixed group; the count line reads "in 2 groups" under grouping | Revert to the hand `li.group` |
| P3 | The Group by control sits inside `.tor-filter-bar`'s quick row and reads "Group by: None" (or Status, Category, Test case); `?group_by=status` survives a reload; an unknown value reads None | Read the session key again |
| P4 | A planted `<template v-for><li class="group" role="treeitem">` in a SCRATCH copy of a rows file fails `designSystemLaw.spec.ts` under L30; the look-alike `<li>` under a `<template v-for>` outside a list container passes | Remove the ancestor arm of L30's grammar |
| P5 | `RegistryRow.vue` holds no `font-size: var(--tor-text-2xs)` rule on `.facts`; and at 390 no text run under 12px renders inside `[data-testid="registry-list"]` | Re-add the compact rule |
| P6 | At 390 with `hasTouch`, the effective hit box (an `elementFromPoint` probe) of `[data-testid^="status-"]`, `registry-sort`, `registry-group`, `registry-category`, `registry-override`, `registry-refresh`, `custom-patterns-toggle` and `.bulkbar .btn` is at least 44 in both directions | Remove the chip row's hit padding |
| P7 | At 390 the chip strip's hit areas are not clipped: the probe 20px above and below the first and last visible chip resolves to that chip; the strip's `data-scroll` is `start` while it overflows and `none` where every chip fits (1440's wide pane) | Give the strip back an un-padded clipping box |
| P8 | In table mode at 1440 each `.dname` sits inside its own row (its `offsetParent` lies inside its `tr`) and every body row carries `.tor-list-row`; at 390 the menu offers no "Show as table" | Restore the unscoped `.dopen { position: absolute; inset: 0 }` |
| P9 | With a three-page fixture (25 a page, 60 on one source) the registry lists 60 rows; the count line reads "loading N of 60" as the pages stage and "60 defects" after; no row on screen moves between the first paint and the landing; no "showing the first page" note renders; a search typed mid-walk drops the stale pages | Revert to the single first-page fetch |
| P10 | At 390 with a selection the sheet bar carries no `.tor-sheet-title`; "Defects" reads once above the tabs; `.dactions` is one line box at 390 and at 360; every tab in `TABS` is reachable (in the strip, or an item of the More menu) | Restore `:title="sheetTitle"`; restore the crumb |
| P11 | A grep over `web/src/components/defects/**` and `views/DefectsView.vue` finds no "registry" in a user-facing attribute or string (`aria-label`, `title`, `label`, `placeholder`, `back-name`, a menu item's label) and no "rows" in an empty-state title or hint | Re-add "Registry menu" |
| P12 | In the detail's Test runs tab every row and run group head root carries `.tor-list-row`; no `div.r-row[role="treeitem"]` or `div.r-head[role="treeitem"]` remains; the walk's "Load more" (`runs-load-more`) still renders while the cursor is set; the run toggle holds only its chevron | Revert `RunsRow.vue` to the hand `div` |
| P13 (zone R) | An unknown `?group_by=` renders Test runs' ungrouped list, never `TorErrorState`; the picker's zero-level trigger reads "Group by: None"; `TestRunGroupedList.vue` holds no `tr.ghead`; at 390 `live-auto`, `manual-refresh` and the Group by trigger measure 44 on a coarse pointer | Remove the null guard |
| P14 | The visual baselines: the `defects` keyView's cells at 1440, 820, 390 and 360 in both themes, and the `report` and `cases` cells at the compact tiers (Q3), each refreshed WITH its diff image (`runs` only if R4 moves a pixel); the first registry row at 390 (`demo`) at or above y305 (BEFORE 323, the reference 281, the estimate 283); the measured manifest, each after cell against its before: text runs under 12px inside the registry 14 to 0 and 24 to 0; surface-owned controls under 44px on touch 23 to 0 and 16 to 0; no label ellipsized or clipped by a non-scrolling ancestor; no new axe contrast failure; `scrollGate` where the before passed | A baseline without a diff image fails the review, by the rule |

## 9. The UI review's oracle (opus, in parallel with the code review: A10)

1. **The pairs, same data, same recipe.** The BEFORE is the survey's shots; the
   AFTER is the same list regenerated in the lane's clone by the same
   `shoot.cjs`. Read in pairs: `runs-390-light` with `defects-390-light`, the
   360 and dark twins, `runs-390-light-grouped-verdict` with
   `defects-390-light-group-status`, `runs-390-light-report` with
   `defects-390-light-row-selected`, `cases-390-light-overview` with the
   registry's Overview sheet, and the wide four.
2. **The glance test** (the anatomy design 7's eight questions) per sheet, on
   the Workspaces' own row for Defects and the Lists' for Test runs; question 1
   (the title's y) asked ACROSS the two surfaces, with Q3's ruling as its
   expected answer.
3. **The measured manifest** (design 8, P14) and the tiers of the skill: opus
   for the surface audit (both themes, 1440 and 390), sonnet for the component
   states at 360, glm-5.3-flash for did-it-render.
4. **Q1's pairs at every tier** (1440, 820, 390, 360), light and dark, the
   detail selected and not: the type moved everywhere, so everywhere is shot.

## 10. Risks, and what is not ruled here

- [The walk shuffles rows under the reader] RULED: the pages stage, one
  landing and one sort at the settle, a token drops stale pages (D18). The
  number is the lane's to measure on `examples-huge`.
- [The runs tab's rebuild breaks a pinned behaviour] RULED: every
  `defectsRuns*.spec.ts` stays green but for roots; the test ids stay; the
  task is the desktop wave's last.
- [Q3 moves the report and Cases at 390] RULED: by design (zone P); their cells
  refresh with diff images and the UI review reads them beside the BEFORE.
- [The chip strip hides a lane on a phone] RECORDED: the owner's ruling; the
  wrap is one rule and its cost is measured (M4).
- Not ruled here: the proposal's "Deferred, BLOCKED" list (Cases' scale, the
  occurrences total, the DOM window, the compact h1's size, Custom patterns'
  place on a phone, the group row's sums, M15, the narrow tier, the head's
  fold).
