# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): the spec is reviewed (opus) BEFORE
implementation; a fresh-context code review follows the last
implementation task. THE REVIEW TIERS: the spec opus; the code sonnet
(product code, no security path); the UI opus, in parallel with the code
review on one commit (A10). THE FALLBACK OF 2026-12-06: this spec's review
is a GLM lane's FALLBACK VERDICT while the Claude window is closed; opus
confirms it later (A6). THE ORDER (design 7): improve-dashboards
lands first; PAR-R opens on the tree that carries its landing and rebases,
and this change LANDS after it. PAR-P and PAR-D share no file with it and
may open earlier by the master's call under A14. Every task names its ZONE
(design 7) and its ORACLE (design 8's pins; design 9's sheets; the deltas'
scenarios). Implementers never commit; the master lands by strict pathspec
and re-checks the committed tree. Commands go through the devtool (`just
dev ...`); focused runs only (`dev test <Focus> <pkg>`); `dev lint` ONCE, at
the end; the whole suites and the battery in the quiet window the master
names. Evidence logs carry the machine's load on their first line and live
under `$HOME/.tmp-ci/` with the prefix `udra-`.

## 0. The spec review, the owner's word, the zone map (zone PAR-N)

- [x] 0.1 THE OPUS SPEC REVIEW (A5, two rounds): rules on the five rulings
      (Q1 to Q5: the master's recommendations, carried PENDING THE OWNER'S
      WORD), the other rulings of designs 2 to 6, the two ROUTED
      items for improve-dashboards (R2's copy, no A8 fold: an assertion
      moves with it; R3's row: both handed to the master at DASH-G's and
      DASH-L's landings or fix rounds), the zones (design 7) and
      the pins (design 8). ORACLE: the review record; `openspec validate
      unify-defects-runs-anatomy --strict` valid; the vocabulary gate (the
      forbidden word in the change: 0); no em dash in a title; `dev typos`
      at its recorded count.
- [x] 0.2 The zone map: append the `PAR-P`, `PAR-D`, `PAR-R` and `PAR-N`
      buckets of design 7 to
      `openspec/changes/archive/2026-11-24-add-design-system/zones.md`.
      ORACLE: `just check-design-zones` green and `--wave PAR-P,PAR-D`
      names no shared file.
- [x] 0.3 THE OWNER'S WORD on Q1 to Q5: the master reads the proposal's
      section to the owner when the window opens. No task blocks on it; an
      overturn is recorded here as one fix round on the files that
      question's overturn branch names (design 1).

## 1. Wave 1: the desktop parity (zones PAR-P, PAR-D, then PAR-R)

- [x] 1.1 (PAR-D) THE BUG FIRST (M9): `RegistryRow.vue` scopes the
      stretched open verb's rule to the list row (`.reg-row .dopen`).
      ORACLE: P8's first clause on the table at 1440 (every title back in
      its cell). The master may lift this one-line fix out as the day's
      micro-change (A13).
- [x] 1.2 (PAR-P) L30's ancestor arm in `web/tests/designLaw/scan.ts` (a
      TREE ROW: a native row tag carrying `role="treeitem"`, repeated by an
      ancestor `<template v-for>`; notes and auxiliary items under the same
      template pass), its law text in
      `laws.ts`; `migratedViews.ts`: the Defects entry's `rows` grows
      `RegistryRow.vue`, `runs/RunsRow.vue` and `runs/RunsGroupHeader.vue`;
      the two-sided fixture in `designSystemLaw.fixtures.spec.ts`.
      ORACLE: P4; `designSystemLaw.spec.ts` green on the landed tree.
- [x] 1.3 (PAR-D, Q1) `DefectsView.vue` drops `tor-type-v1` from the root;
      `RegistryRow.vue`'s compact rule on `.facts` goes and the id and
      kind chips read `--tor-text-min`; `web/tests/defectsFloorsFx.spec.ts`
      reduces to the floor. ORACLE: P5's static clause; the FX-4 scenario
      "the registry reads the app scale at every tier".
- [x] 1.4 (PAR-D) `useDefectsRoute.ts` gains `groupBy` and `setGroupBy`
      on `?group_by=`; `RegistryLane.vue` renders the Group by control in
      the `quick` slot ("Group by: None", the menu of four keys, the test
      ids on the items); the rail, the session key and its loader retire (the
      lane's optional `groupBy` prop and `set-group-by` emit; the report host
      passes none, and there the lane's own memory holds the pick). ORACLE:
      P3; the grouping scenarios.
- [x] 1.5 (PAR-D, Q2) `RegistryLane.vue`: the sort trigger in the List's
      grammar (the control height, `.tor-hit`, the arrow, the direction
      pair in the menu); the placeholder; the menu ("Defects menu", an
      icon per item, the table items from 1024 up); the refresh verb beside
      the live dot (the Defects page: the report's tab has no live dot and
      renders none); `countMeta` gains "in N groups". ORACLE: the scenario
      "the head beside the reference"; P6's sort and refresh clauses.
- [x] 1.6 (PAR-D) `RegistryLane.vue`: group rows on `TorListRow` (the
      treeitem root, `aria-controls`, the toggle in the title slot, the
      pluralized count and the lane breakdown in the meta slot);
      `RegistryRow.vue`: no indent for a child row at the compact tier.
      ORACLE: P2; the tree scenario.
- [x] 1.7 (PAR-D) The walk in `DefectsView.vue`'s `load()`: the token per
      load, the staging (no row on screen moves), the one sort at the
      settle, "loading N of M", the failure note with Retry; the two
      postures (an input change paints at once; a refresh holds the
      rendered rows until the landing), the live true-up never walking,
      the survival filters and the classify at the landing;
      `RegistryLane.vue`'s `pageNote` retires on the Defects page (the
      lane's `walked` prop and `pageTotals`; the report host passes no
      `walked`). ORACLE: P9; the walk's two scenarios.
- [x] 1.8 (PAR-D) `RegistryRow.vue` in table mode on `TorListRow as="tr"`
      in `RegistryLane.vue`; the table offered from 1024 up (the menu item
      and the Overview's verb hide below; `laneView` reads list).
      ORACLE: P8; the table's two scenarios.
- [x] 1.9 (PAR-D) The words: "Defects" in every name (design 3, D24,
      its list included: the lane's strings, `PatternEditor.vue`'s (both its
      messages), `DismissSuggestionAsk.vue`'s, `KeyboardHelp.vue`'s intro and
      `DefectsView.vue`'s pager fallback "N rows" to "N defects"); the empty
      state's filtered copy, its Muted-and-Closed hint and "Clear the filters"
      in `RegistryLane.vue`, `DefectsView.vue` binding the new `@update:search`.
      ORACLE: P11; the empty copy's scenarios.
- [x] 1.10 (PAR-D, the wave's last) The detail's Test runs tab:
      `runs/RunsRow.vue` and `runs/RunsGroupHeader.vue` on `TorListRow`
      with the tree's roles on the roots, the attempts list onto `TorListRow`,
      the M8 sibling law kept, the test ids kept, the two
      standing pins kept (the res_ id off the list, the compare verb
      first); the pager's walk untouched. ORACLE: P12; every
      `defectsRuns*.spec.ts` green but for roots.
- [x] 1.11 (PAR-R, after improve-dashboards lands and this change rebases)
      `TestRunsView.vue`: the null guard on the groups answer (an unknown
      key renders the ungrouped list) and `.tor-hit` on the live pill, the
      refresh and the Group by trigger; `TestRunGroupedList.vue`: the wide
      hand head onto `TorListRow as="tr"` if DASH-L left it; verify the
      picker's "Group by: None" (the routed patch: no edit here).
      ORACLE: P13.

## 2. Wave 2: the mobile wave (zones PAR-P, PAR-D, PAR-N)

- [x] 2.1 (PAR-P, Q3) `ui/TorPaneHeader.vue`: the one wrapping row below
      1024; its chapter, the styleguide fixture, `web/tests/ui/torPaneHeader.spec.ts`.
      ORACLE: "One row below 1024"; P14's recipe (b) for `report`, `cases`
      and the compare views.
- [x] 2.2 (PAR-P) `ui/TorSheet.vue`: `title` optional (no title span
      without one; the actions keep their place at the right:
      `margin-left: auto` on `.tor-sheet-actions`); its chapter
      (`web/styleguide/TorSheet.md`); the three
      specs that mount it read. ORACLE: "A sheet without a title".
- [x] 2.3 (PAR-D, M8) The Overview verb in `RegistryLane.vue`'s `nav`
      (`registry-overview-btn`, the Defects page's: the report's Defects tab
      mounts the lane without it); `DefectsView.vue`: the stacked branch from
      1024 up only, the verb's wide form reading the list anatomy (`view`
      list) whatever the view was, the Overview's `TorSheet` below 1024 (a
      number sets its
      chip and closes, a latest row opens the defect, no "Show the
      table"); `mobileDefectsLayout.spec.ts`'s "the defects page stacks at
      the narrow tier" and `defectsCompactSheet.spec.ts`'s "with NOTHING
      selected the stacked OVERVIEW stays below the list" retire by name,
      their replacements written. ORACLE: P1; the journeys
      `ds-defects-sheet.e2e.ts` and `ds-defects-zen.e2e.ts` green.
- [x] 2.4 (PAR-D, Q5) The Select verb (`registry-select` in `nav`) and
      selection mode (`useRegistryBulk.ts`, `RegistryLane.vue`,
      `RegistryRow.vue`, the last rung of `DefectsView.vue`'s `escLadder()`
      and of `escAvailable()`, which mirrors the ladder step for step); the
      bulk bar's buttons at the control height. Below 1024 zen and the help
      trigger ride the lane's `TorToolbarMore` (Q3's row). ORACLE: "one row
      selected on a phone".
- [x] 2.5 (PAR-D, M11) `DefectsView.vue`: the detail sheet takes no
      title; `DefectHeader.vue`: no crumb in the sheet, and Change state
      and Compare ride `defect-more-menu` below 1024. ORACLE: P10's bar
      and action-row clauses; "the sheet's bar and header at 390".
- [x] 2.6 (PAR-D, Q4) `composables/useTabOverflow.ts` (new) and
      `DefectView.vue`'s More menu below 1024 (the strip and its fade from
      1024). ORACLE: P10's tab clause; "the tabs and the track on a phone".
- [x] 2.7 (PAR-D) `DefectLifecycleTrack.vue` wraps below 1024 (M13);
      `tabs/OverviewTab.vue`'s all-zero strip renders no tick (M14);
      `CustomPatternsSection.vue` at the compact tier: the chevron, the
      name and a count badge, the byline inside the body (M17).
      ORACLE: P6's `custom-patterns-toggle` clause; the lifecycle
      scenario.
- [x] 2.8 (PAR-D, and PAR-P for the bar's coarse gap; M2, M3, M4, M7) The
      floors: every registry control at
      the control height with `.tor-hit` (`registry-category`,
      `registry-override`, zen, help, the refresh, the triggers, the
      chips, the bulk bar, the Overview's fact buttons); the chip strip
      keeps its place and takes the quick row's hit padding (under a coarse
      pointer `ui/TorFilterBar.vue`'s row gap reads `--tor-space-3`, with its
      chapter and `web/tests/ui/torFilterBar.spec.ts`); the
      select-all label wears `tor-hit-box`; the facts' minimum and their
      own right-aligned line (`RegistryRow.vue`). ORACLE: P5, P6, P7.
- [x] 2.9 (PAR-N) Docs: `DESIGN.md` ("Page anatomy": the Workspace's
      compact head rule, the Defects member's rulings), `web/STYLEGUIDE.md`
      (the TorPaneHeader and TorSheet rows), the two chapters
      (`web/styleguide/TorPaneHeader.md`, `web/styleguide/TorSheet.md`); the
      straddler specs of design 7 read and updated by their one owner.
      ORACLE: `dev docs build` green.
- [x] 2.10 (PAR-N) VISUAL VERIFICATION (the testorama-design process): the
      survey's shot list regenerated in the lane's clone by the same
      recipe, the pairs of design 9, both themes, 1440 and 390 and 360,
      localStorage cleared, the narrow tier (641 to 1023) shot too; P14's
      recipe (a) (`defects` refreshed WITH its diff image; `report`, `cases`
      and `runs` re-compared), and P14's recipe (b) for `report`, `cases`
      and the compare views.
      ORACLE: the measured manifest of P14, each after cell against its
      before.
      - DONE in the fix round (`evidence.md`, sections 4 to 6 and 9.6 to
        9.9): recipe (a) whole; recipe (b) for the defects, report, cases
        and compare routes before and after; recipe (c) whole, the
        examples-huge cells by a read-only snapshot of the owner's database
        served by the lane's own binaries.

## 3. The gates, the reviews, the landing

- [x] 3.1 Each wave: `just dev build`, `just dev check`, and the focused
      `just dev test <Focus> <pkg>` runs its tasks name; the logs under
      `$HOME/.tmp-ci/udra-*`.
- [x] 3.2 THE CODE REVIEW (sonnet, fresh context) and THE UI REVIEW (opus)
      in parallel on one commit (A10); a fix-first verdict gets one fix
      round answering both; the risky mutants of design 8 run on the shared
      caches (A9).
- [x] 3.3 `dev lint` ONCE, at the end; `dev typos`; the vocabulary gate;
      the whole suites and the battery in the quiet window the master
      names.
- [x] 3.4 The landing by strict pathspec after improve-dashboards, rebased
      onto its tree, and the committed-tree check (a train if other
      changes are ready, A15).
- [x] 3.5 Hand the proposal's "Deferred, BLOCKED" list to the master for
      the ledger: recorded there, built by its own changes, not here.

## 4. The fix round (one round for both reviews, A7 and A10) and zone R

- [x] 4.1 THE CODE REVIEW R1 (`_work/briefs/code-review-unify-defects-runs-anatomy.round1.md`):
      F1 the true-up race mid-walk (two pins), F2 the journey pinning the
      retired stack (retired by name, its replacement written), F3 the group
      toggle at the floor, F4 the disabled tab's reason in the More menu,
      F5 the Select verb un-presses, F6 the dead tail asserts, T1 to T3
      applied. DECLINED with its reason: the facts' ellipsis (R3: not one
      rule). ORACLE: each pin red once on its named mutant; the zone's
      five journeys green.
- [x] 4.2 THE UI REVIEW R1 (`_work/briefs/ui-review-unify-defects-runs-anatomy.round1.md`):
      P0-1 the checkbox over the title, P0-2 the header menu off the left
      edge, P1 the placeholder (the spec fold: the delta's string, the
      design's D7, two specs). THE MASTER'S RULINGS: the 44px touch floor
      for the detail sheet's back, pager and triage verbs and the one menu
      trigger's width. P1-R is the owner's word. ORACLE: the floors journey
      (P6, P0-1, P0-2 at three widths), round 2's shots at 390, 360 and 820
      in both themes.
- [x] 4.3 ZONE R (1.11, P13): R1 the unknown key, R2 improve-dashboards'
      (re-pinned), R3 the wide group head, R4 the header controls.
- [x] 4.4 THE REMAIN OF 2.10: recipe (b) for the report, cases and compare
      routes before and after; the examples-huge cells; the walk's render
      cost (the steer of 2026-12-07) in `evidence.md` 9.9.
- [x] 4.5 THE RE-CHECK R2 (`_work/briefs/recheck-unify-defects-runs-anatomy.round2.md`):
      N1 the depth token's neutral default (with its zone line), N2 the
      one ESLint error, N3 the four key-view cells re-captured on the
      recipe's fresh seed, the six A8 folds in the record's exact texts.
      ORACLE: `token-lint.sh`, `eslint . --quiet`, the four cells green on
      a fresh seed; `evidence.md` 10.
