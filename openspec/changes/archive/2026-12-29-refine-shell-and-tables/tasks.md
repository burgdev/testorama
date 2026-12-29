# Tasks: refine-shell-and-tables

Rulings (R), cells (J, U) and their mutants are in `design.md`. Each cell is written
first and seen red at the lot's base, then the code. The lots land apart, never side by
side; the deltas stay unapplied until the last one. The implementer never commits.
`dev lint` once, at the end of each lot.

## 0. The start of each lot

- [x] 0.1 The lots named under "Shared files and the order" are on `main`. The lane names
      its base and reads what they changed in its files; a move is reported first.
      (Each lot named its base in its handoff; lots 1 to 4 are on `main` at `e659130b`, lot 5's
      base. `main` moved to `c66cd9a2` during lot 5, `fix-touch-floors-settings` lot 1: no file of
      the zone, merged with no conflict; the gates its files touch are rerun there,
      `HANDOFF.md`.)
- [x] 0.2 The file count is taken again, baselines beside it and not in it (D1). An
      eleventh file goes to the master before code.
      (Lot 5: six files moved of the seven in its zone, `defectsWorkflows.spec.ts` read and
      untouched; no baseline retaken, the design's row.)

## 1. Lot 1: the shell's project (UX22)

- [x] 1.1 J1, J2, J3, U1 and U2 red; the before shots saved.
      (Red at the base: `J-red-base.log`, `U-red-base.log`; green: `J-green.log`, `U-green.log`,
      `journey-nav.log`. Before shots from the base's binary: the pair of 1.7.)
- [x] 1.2 `lib/shellProject.ts` holds the one chain; `badgeProject` and the fallback in
      `goToPlace` go; `SettingsView` reads it (R1).
      (J1, J2; mutants `J1-badge-items0`, `J1-keys-items0`, `J2-settings-fallback`.)
- [x] 1.3 `stores/navBadges.ts`: counts belong to a project (R2).
      (U1; mutants `U1-check-removed`, `U1-clear-removed`, `U1-storage-cleared`.)
- [x] 1.4 The rail's line, the list's name and the titles (R3, R4). The highlight is not
      touched (R5).
      (J3, U2; mutants `J3-line-24px`, `J3-line-every-page`, `J3-title-without-name`,
      `J3-list-without-name`, `J3-bar-items0`, `U2-raw-id`.)
- [x] 1.5 `DESIGN.md`: the rail names its project on a page without one.
      (`DESIGN.md`, under "Page anatomy"; `land-check.log`.)
- [x] 1.6 `App.vue`, the template comment that opens "RIGHT-ANCHORED ROWS" (verbatim, no
      logic) becomes: `<!-- ICON-FIRST ROWS (owner round 2026-11-10: "Why is normal left navbar text right oriented? Should be left.", superseding the 2026-11-09 right-anchor grammar): [icon][label][chip] — the glyphs form one crisp column at the inline-start grid (the centerline law below), labels read left from it; the chip stays beside the label (G6). Mini keeps the same grid (labels clip out of flow, chips unmount). -->`
- [x] 1.7 The mutants, the pair, the `projects-overview` baselines, the UI review.
      (Done: the mutants, `mutants/`; the pair, `_work/shots/refine-shell-and-tables/lot1/manifest.json`,
      untracked; the baselines, `visual-final.log`. The UI review APPROVED,
      `_work/briefs/ui-review-refine-shell-and-tables-lot1.opus.md`; the code review
      APPROVED-WITH-FOLDS, `_work/briefs/code-review-refine-shell-and-tables-lot1.opus.md`; ticked at
      the landing by the master's ruling of 2026-12-29.)

## 2a. Lot 2a: four column heads (UX24)

- [x] 2a.1 J4 red for Test runs, the projects table, Storage and the wide Defects table; the
      before shots saved.
      (Red at the base: `J4-red-base.log`; green: `J4-green.log`. Before shots from the base's
      binary: the pair of 2a.5.)
- [x] 2a.2 The four hosts take the form (R6).
      (J4. The wide Defects table also holds its head at 35px, which the smaller type lost half
      a pixel of; mutant `case`, the height pin's red.)
- [x] 2a.3 The note in `defectsFloorsFx.spec.ts` follows the registry's heads.
      (`vitest-laws.log`.)
- [x] 2a.4 `STYLEGUIDE.md`: the form of a column head.
      ("A column head has one form"; `land-check.log`.)
- [x] 2a.5 The mutants, the pair, the `runs` baselines, the UI review. The `defects`
      baselines do not move.
      (Done: the mutants, `mutants/`; the pair,
      `_work/shots/refine-shell-and-tables/lot2a/manifest.json`, untracked; the `runs` baselines,
      `visual-update.log` and `visual-final.log`; the `defects` baselines unmoved,
      `visual-compare.log` and `baseline-sums.log`. The UI review APPROVED-WITH-FOLDS,
      `_work/briefs/ui-review-refine-shell-and-tables-lot2a.opus.md`; the code review
      APPROVED-WITH-FOLDS, `_work/briefs/code-review-refine-shell-and-tables-lot2a.opus.md`; ticked at
      the landing.)

## 2b. Lot 2b: Test runs grouped, and the law (UX24)

- [x] 2b.1 U3 red, and J4 red for Test runs grouped; the before shots saved.
      (Red at the base: `U3-red-base.log`, `J4-red-base.log`; green: `U3-green.log`, `J4-green.log`.
      Before shots from the base's binary: the pair of 2b.4.)
- [x] 2b.2 `TestRunGroupedList.vue` takes the form (R6).
      (J4; mutants `J4-size`, `J4-weight`, `J4-colour`, `J4-case`, `J4-tracking`, seven reds each,
      one per head, and `J4-size` an eighth, the head's height; the head keeps its 36.5 px.)
- [x] 2b.3 L32 loses the licence (R7); its fixture follows.
      (U3; mutants `U3-th-licence-back`, `U3-form-checked-first`; `L32-grouped-capitals`, the capitals
      back in the grouped list, reds the law's reach. `vitest-laws.log`.)
- [x] 2b.4 The mutants, the pair, the UI review.
      (Done: the mutants, `mutants/`; the pair,
      `_work/shots/refine-shell-and-tables/lot2b/manifest.json`, untracked, its read `pair.log`.
      The UI review APPROVED,
      `_work/briefs/ui-review-refine-shell-and-tables-lot2b.opus.md`; the code review
      APPROVED-WITH-FOLDS, `_work/briefs/code-review-refine-shell-and-tables-lot2b.opus.md`; ticked at
      the landing.)

## 3. Lot 3: the status forms (UX24)

- [x] 3.1 U4 and U5 red; the before shots saved.
      (Red at the base: `U-red-base.log`, the journey cell `J-red-base.log`; green: `U-green.log`,
      `J-green.log`. Before shots from the base's binary: the pair of 3.5.)
- [x] 3.2 Milestones and Unassigned runs take `TorStatusLabel` (R8). `PatternEditor` and
      `ReportCompareView` are not touched: they are returned.
      (U4, U5; mutants `U4-pill-back-unassigned`, `U4-pill-back-census`. At 640 and below the census's
      status column takes 5.25rem, which holds "unknown" whole; `J-width` reds without it.)
- [x] 3.3 `.mst-verdict` goes, with its six token entries; `verdictBadge`'s empty case in
      `milestones.ts` takes the neutral mark (R9).
      (U4, U5; mutants `U4-bordered-rule-back`, `U5-empty-is-unknown`, `U5-lock-dropped-wide`,
      `U5-lock-dropped-narrow`.)
- [x] 3.4 The two component pages and `STYLEGUIDE.md` say which form goes where.
      (`styleguide/TorStatusChip.md`, `styleguide/TorStatusLabel.md`, `STYLEGUIDE.md` "A status has
      two forms"; `law-readers.log`.)
- [x] 3.5 The mutants, the pair with its contrast ratios, the UI review.
      (The implementer's part done: `mutants/summary.log`, `mutants/J-width.log`; the pair,
      `_work/shots/refine-shell-and-tables/lot3/manifest.json`, untracked. The UI review
      APPROVED-WITH-FOLDS, `_work/briefs/ui-review-refine-shell-and-tables-lot3.opus.md`; its re-check
      over the re-shot pair, `_work/briefs/recheck-refine-shell-and-tables-lot3.opus.md`.)

## 4. Lot 4: Test runs and Test cases (UX34)

- [x] 4.1 U6, J5, J5a and J6 red; the tab-stop table of the base saved.
      (Red at the base: `U6-red-base.log`, `J-red-base.log`, 21 red; its 5 green cells are
      guards: Space, Unassigned's three stops, Ctrl+Enter on a wide grouped run, left and right.
      The table: `tabStops` in the manifest of 4.6.)
- [x] 4.2 `lib/listWalk.ts` (R11), the last key kept per list for the visit (R10).
      (U6: `listWalk.spec.ts`, `U6-green.log`; mutants `mutants/U6-*.log`.)
- [x] 4.3 Test runs, flat and grouped, wide and narrow (R10, R12, R13): the run's link is
      the stop at both tiers. Unassigned runs keeps its stops.
      (J5, J6, `J-green.log`; mutants `mutants/J5-*.log`, `J6-*.log`,
      `J5a-runlistrow-no-stop.log`. The fix round: the stop's row kept mounted outside the window
      has its mutant, `fixround/J5-stop-unmounted.log`.)
- [x] 4.3a The foot of a group: "Show n more", "Show all n in this group", Retry (R12a).
      (J5a, `J-green.log`; "never the page, not for a frame" red before the focus moved ahead of
      the render, `J5a-flash-red.log`; mutants `mutants/J5a-notes-out-of-walk.log`,
      `J5a-focus-left-to-control.log`. The fix round: the last "Show n more" of a group whose
      rows are all loaded red at the reviewed tip, `fixround/F1-red-a2e228c2.log`, green with
      the cure, `fixround/F1-green.log`; mutant `fixround/J5a-last-reveal-falls.log`.)
- [x] 4.4 Test cases, flat and tree (R10 to R13).
      (J5, J6, `J-green.log`; mutant `mutants/J6-arrows-bound-on-row.log`.)
- [x] 4.5 `STYLEGUIDE.md`: a list is one tab stop.
      (`STYLEGUIDE.md` "A list is one tab stop".)
- [x] 4.6 The mutants, the pair equal by sum at rest, the tab-stop table after, the UI review.
      (The implementer's part done: the mutants above; the pair,
      `_work/shots/refine-shell-and-tables/lot4/manifest.json`, untracked: 24 of 24 rest shots
      equal by sum, the tab stops inside each list 13 to 150 before and 1 after. The journeys over
      the screens the lot moved, `journeys.log`: 42 files, 1214 green, 10 red that the base
      reds too over the same world (`J1-popover-base.log`: popover-engine J1's page does not
      scroll in the journey world), 100 skipped by their own gates; on the tree with `main`
      `4e210892` merged, `journeys-merged.log` 136 green. The gates: `types-2.log`,
      `vitest-related-2.log`, `vitest-laws-2.log`, `land-check.log`, `lint.log`, `openspec.log`,
      `vocabulary.log`, `typos.log`. The UI review: `ui-review-refine-shell-and-tables-lot4.opus.md`,
      approved with folds, and the re-check of the fix round,
      `recheck-refine-shell-and-tables-lot4.opus.md`. The fix round: the pair's after side
      re-shot at its tip, `_work/shots/refine-shell-and-tables/lot4/fixround/manifest.json`
      (24 of 24 rest shots equal), Unassigned runs' link ring before and after,
      `.../lot4/fixround/unassigned/manifest.json`; the gates under `fixround/`.)

## 5. Lot 5: Defects (UX34)

- [x] 5.1 J7 and J7a red; J8 read at the base.
      (Red at the base `e659130b`: `J-red-base.log`, 11 red, J7 nine and J7a two; J8's two cells
      green there, the guard. The unit pin red at the base: `U-red-base.log`.)
- [x] 5.2 The lane and its rows, on the Defects page and in a test run report's Defects tab
      (R10 to R14); the checkbox leaves the Tab order on the page alone (R13).
      `ResultDefectsTab.vue` is not touched.
      (`RegistryLane.vue`: `useListWalk` over the heads and rows, `onListKeydown`,
      `onListFocusIn`, `stepRow`, the head's toggle a stop; `RegistryRow.vue`: the open verb
      first in the row's DOM, `offStop`, `keysSelect`, `boxTabindex`; `DefectsView.vue`:
      `moveCursor` over `stepRow`, `keys-select`; `defectsFrameV3.spec.ts`: the R14 pin. Green:
      `J-green.log`, 13, and at the tip with `main` `c66cd9a2` merged, `J-green-merged.log`, 13;
      `U-tip.log`, `U-related.log`; mutants `mutants/J7-*`, `J7a-*`, `J8-*`.)
- [x] 5.3 `DESIGN.md`, Accessibility: the three lists by name.
      (`DESIGN.md`, "Test runs, Test cases and Defects are each one Tab stop"; lot 3's queued
      line beside it, "tinted verdict pills", in the record's exact text.)
- [x] 5.4 The mutants, the pair equal by sum, the tab-stop table after, the UI review.
      (The implementer's part done: the mutants, `mutants/`, six red; the pair,
      `_work/shots/refine-shell-and-tables/lot5/manifest.json`, untracked: 20 of 20 rest shots
      equal, before `e659130b` and after the tip with `main` `c66cd9a2` merged, the stops
      inside each list 95, 51, 6 and 98 before and 1, 1, 2 and 2 after, its read
      `pair-read-merged.log`. The journeys over the screens the lot moved, `journeys.log` and
      `journeys-merged-*.log`; the gates: `land-check.log`, `web-types-merged.log`,
      `vitest-related` = `U-related.log`, `U-readers-laws.log`, `lint` = `dev-lint.log`,
      `openspec.log`, `vocabulary.log`, `typos.log`. The UI review:
      `ui-review-refine-shell-and-tables-lot5.opus.md`, approved with folds; the code
      review `code-review-refine-shell-and-tables-lot5.opus.md`, approved with folds;
      their folds applied at the landing.)

## 6. The gates of each lot

- [x] 6.1 Token lint, the law specs (`designSystemLaw`, `glyphLaw`, `reportTypeFloor`),
      the type check once, `openspec validate refine-shell-and-tables --strict`, typos,
      vocabulary, `dev lint` once.
      (Each lot ran them in its own handoff; lot 5's: `token-lint.log`, `U-readers-laws.log`
      (54 files, 1320 green), `web-types-merged.log`, `openspec.log`, `typos.log` (2, the
      recorded count), `vocabulary.log`, `dev-lint.log` (0 issues), and `land-check.log` over
      the whole.)
