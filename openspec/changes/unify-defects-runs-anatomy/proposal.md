# Unify the Defects and Test runs anatomy, with the mobile wave

## Why

The owner's words (2026-12-06), verbatim: "Also make sure defect view
and test run look similiar." and "Defect view is not good on mobile."

Both surfaces were surveyed and measured, not assumed: the survey
`_work/briefs/defects-runs-parity-survey.md` (2026-12-06, read-only on
the worktree; source `898d55b3`, its paths unchanged through
`9ba6fa40`; every symbol this spec cites re-verified at `cbbfa9b2`)
tables 25 differences (D1 to D25) and 17 mobile defects (M1 to M17).
The shots: Playwright at 390 and 360, light and dark, a coarse pointer,
a fresh context per shot, GETs only against the demo (`c942d0a5`).

- **Two anatomies under one law.** Defects is a Workspace and Test runs
  a List (DESIGN.md "Page anatomy"): the archetypes stay. What differs
  inside the SHARED slots is drift: the Group by control rides a rail
  inside the scroller against the Workspace law (D9); the group rows,
  the table rows and the detail's Test runs tab rows are hand rows
  against L30 (D15, D19, D25); the registry stops at its first pages in
  silence (38 of 904 rows listed on `examples-huge`, with no note:
  D18); the words say "registry" and "rows" where the reference says
  "defects" (D24).
- **On a phone.** At 390 the registry shows 14 text runs under 12px
  (`demo`; 24 on `examples-huge`), 23 surface-owned controls under the
  44px touch floor, five labels truncated by a tenth or more, one
  sideways scroller, and the Overview STACKED for 499px under the list
  against the law "never a stack" (M8). The detail sheet spends 305px
  of 844 on a bar that says the title twice and "Defects" twice (M11),
  shows three of six tabs (M12), and offers no way to select one row
  for the bulk verbs (M16). The first row sits at y323; the
  reference's at y281.
- **A bug found in passing.** "Show as table" is broken at every tier:
  the Title column is blank and every title piles at the page's
  top-left (M9).
- **The reference is no oracle where it is not lawful itself.** Its
  four gaps are named so the oracle stays honest (design 6).

## What changes

1. **One head, one bar** (design 2): the registry keeps its
   `TorPaneHeader` and `TorFilterBar`; the shared slots converge on the
   reference's: the count line gains the grouping scope and the
   loading fact, a manual refresh joins the live dot, the sort trigger
   takes the List's `sortctl` grammar, the Group by control moves into
   the `quick` slot reading "Group by: None" with its state the host's
   (the Defects page's URL),
   the ⋮ items wear icons and say "Defects", the placeholder keeps its
   promise in one short line (D3 to D10).
2. **One body** (design 3): group rows and the table rows are
   `TorListRow`s; the registry walks its pages and says so ("loading N
   of M"; a refresh never clobbers the walked list), the note "showing the
   first page" retires on the page; the table is
   offered from 1024 up only; the empty state says "No defects match
   this filter" with "Clear the filters" (D15 to D20).
3. **The detail and its Test runs tab** (design 4): the sheet's bar
   carries one title and one action row; the tabs' tail rides a More
   menu on a phone; the lifecycle track wraps; the runs tab's rows and
   run group heads are `TorListRow`s with every pinned behaviour kept
   (D21 to D25, M10 to M14).
4. **One noun** (design 3): "Defects" / "defects" in every name and
   state; "registry" and "rows" leave the user-facing words (D24).
5. **The mobile wave** (design 5): the head in one row below 1024 (a
   primitive change: all three Workspaces and the three compare views'
   level-1 heads move together), the
   registry's type scale (the report's scale leaves its root), a
   visible Select verb, the Overview as a verb that opens a sheet and
   never a stack, the 12px floor and the 44px touch floor held by every
   registry control, the facts never truncated (M1 to M17).
6. **The reference's own gaps** (design 6): an unknown `?group_by=` no
   longer crashes Test runs into an error state; its header controls
   reach the touch floor; its wide hand group head and its "Group by
   nothing" copy go to their lawful forms (the last two through
   improve-dashboards, the files' owner).
7. **The bug** (design 3, D19): the stretched open verb's rule is
   scoped to the list row, so the table's titles return to their
   cells; it lands first in the desktop wave.

## THE OWNER'S: BLOCKED on five rulings, the master's recommendation each

The survey put five questions to the owner. Each is carried here as
**PENDING THE OWNER'S WORD**: the master's recommendation is written
into the design, the implementation proceeds on it, and the owner may
overturn any of them. An overturn is one fix round on the files the
design names under that question; nothing else in the change depends
on the answer.

- **Q1: may the registry drop the report's type scale
  (`.tor-type-v1`)?** It reads 15px titles and 11px chips today; Cases
  wears it too. THE MASTER'S RECOMMENDATION: yes. The registry's root
  (`DefectsView.vue`) drops the class and reads the List archetype's
  scale (md 16, the chips 12); the 11px step, and with it the compact
  rule that shrank every fact, has nothing left to license. Cases
  follows in its own change. The three Workspaces' titles then part in
  size: Defects 16, the report's 15 (its parity pin) and Cases' 15 until
  its change. (design 1, Q1.)
- **Q2: a manual refresh on the registry, as the List has?** THE
  MASTER'S RECOMMENDATION: yes. One refresh verb beside the live dot,
  at every tier. (design 1, Q2.)
- **Q3: below 1024, may a level-1 `TorPaneHeader` be ONE row?** THE
  MASTER'S RECOMMENDATION: yes, as a zone P change, so all three
  Workspaces (the report, Cases, Defects) move together, and with them
  the three compare views' level-1 heads. (design 1,
  Q3.)
- **Q4: the detail's tabs on a phone: wrap, or a More menu?** THE
  MASTER'S RECOMMENDATION: the tabs law: the tail rides a More menu.
  (design 1, Q4.)
- **Q5: how does a phone SELECT one row for the bulk verbs: a Select
  verb, or a long-press?** THE MASTER'S RECOMMENDATION: a visible
  Select verb, never a long-press. (design 1, Q5.)

## Deferred, BLOCKED with the wording

1. **Cases' type scale.** The master's words: "Cases in its own
   change". `CasesView.vue` keeps `.tor-type-v1` here.
2. **The occurrences feed's total.** The detail's Test runs tab keeps
   its recorded walk ("Load more", no count) until
   `handleDefectOccurrences` and `handleQueueOccurrences`
   (`internal/server/routes_triage_views.go`, `routes_triage.go`) send
   a total; then the pager is `TorLoadMore`. A server change, outside
   this change's web zones: BLOCKED on a change slot.
3. **The registry's window.** The walk renders every row. A registry
   past the DOM budget (the lane measures `examples-huge`, 904 rows)
   needs `useVirtualList` as the List has it: BLOCKED on that number.
4. **The compact h1's size.** The Workspace's h1 reads md (16px after
   Q1) against the List's xl (24px): the law's letter. Whether a
   phone's page title should read the List's size is the owner's call
   (the report's long run titles are the counter-example); BLOCKED on
   the owner's word.
5. **Custom patterns on a phone.** The disclosure stays the first
   block in the scroller (the recorded P0 placement ruling) and costs
   one control-height row before the first defect. Whether it moves
   below the rows on a phone is the owner's call; BLOCKED on the
   owner's word.
6. **The group row's sums.** None are invented: the registry's rows
   carry text facts, not palette counters (D14, recorded).
7. **The error card (M15).** The report's parity component: kept, not
   compared with the vendored report here.
8. **The narrow tier and a physical device.** 641 to 1023 was not shot
   (the lane shoots it; the sheet posture holds there); everything was
   Chromium's emulation, no software keyboard.
9. **The head's fold at compact.** `useScrollFold` never fires at
   compact on either surface (the page, not the lane, scrolls):
   recorded (E1), not revived.

## Impact

- Web, zone D (Defects): `web/src/views/DefectsView.vue`;
  `web/src/components/defects/{RegistryLane,RegistryRow}.vue`,
  `registryRows.ts`, `DefectHeader.vue`, `DefectView.vue`,
  `DefectLifecycleTrack.vue`, `overview/{DefectsOverview,DefectBars}.vue`,
  `tabs/OverviewTab.vue`, `CustomPatternsSection.vue`,
  `runs/{RunsSurface,RunsRow,RunsGroupHeader}.vue`, `PatternEditor.vue`,
  `DismissSuggestionAsk.vue` and `KeyboardHelp.vue` (their copy strings);
  `web/src/views/TestRunReportView.vue` (the registry's second host, the
  report's Defects tab: read, edited only if the lane's props move it);
  `web/src/composables/{useDefectsRoute,useRegistryBulk}.ts` and the
  new `useTabOverflow.ts`; the specs `web/tests/defects*.spec.ts`,
  `mobileDefectsLayout.spec.ts`, the journeys `ds-defects-{sheet,zen}.e2e.ts`,
  `mobileDefectsComments.e2e.ts`.
- Web, zone P (the primitives and the law's scan):
  `web/src/components/ui/{TorPaneHeader,TorSheet,TorFilterBar}.vue`, their
  chapters and specs; `web/tests/designLaw/{migratedViews,scan,laws}.ts`,
  `web/tests/designSystemLaw{,.fixtures}.spec.ts`.
- Web, zone R (the reference's gaps; improve-dashboards' files until it
  lands): `web/src/views/TestRunsView.vue`,
  `web/src/components/runs/TestRunGroupedList.vue`;
  `web/tests/runsFilterBar.spec.ts`, the journeys `ds-runs-*.e2e.ts`.
- Docs: DESIGN.md ("Page anatomy": the Workspace's compact head rule
  and the Defects member's rulings), `web/STYLEGUIDE.md` (the
  TorPaneHeader and TorSheet rows), `web/styleguide/TorPaneHeader.md` and
  `web/styleguide/TorSheet.md`, `web/styleguide/TorFilterBar.md` (its
  coarse gap), the design-system zone map.
- Specs: `web-ui-defects` (the bulk of the change), `design-system`
  (zone P), `web-ui-shell` (the tab strip's law and Test runs'
  unknown grouping key). No delta in `testruns` or `api-*`: no wire
  field changes.
- No migration, no server change: the three list endpoints page on
  `offset` today (`limit`, `offset`, `page.total`); the 1440 baseline of
  the `defects` keyView refreshes with its diff image (the `report`,
  `cases` and `runs` keyViews pass unchanged where no pixel of theirs
  moves), and the compact tiers are evidenced by the sweep and the
  survey's recipe.
