# Fix product follow-ups batch 3: IME & Escape hygiene, RBAC group filter cascade, touch hover stick, and compare row layout

## Why

A16's batch (AGENTS.md A16 to A19): the small product follow-ups returned by
recent code and UI reviews and queued together in `openspec/FOLLOWUPS.md`
(2026-12-12 07:30 beat), each measured first against tip `90932871`
(`design-testorama-allure-architecture`, clone `~/.tmp-ci/pfu3-spec`, branch
`pfu3-spec`, built binary sha256 `9c3efd635fccbb6e`, bundle
`index-BMJda9r5.js`, scratch servers on `127.0.0.1:8983` under `auth=none`
and `auth=single-admin`, stopped via `scripts/stop-recorded-pid.sh`, logs
under `~/.tmp-ci/pfu3-spec-logs/`).

Every queued item was measured live before ruling what this batch absorbs
and what it returns:

1. **Defect header rename-blur save (`fix-defect-header-rename-blur-save`)**
   — returned in `fix-inline-cancels-composition-guard` design 8a and
   confirmed by both its reviews (`_work/briefs/code-review-fix-inline-cancels-composition-guard.prereview-glm54.md`
   Ruling 6, `_work/briefs/ui-review-fix-inline-cancels-composition-guard.prereview-glm53.md`
   Check 1b & O-1; `openspec/FOLLOWUPS.md` 2026-12-12 06:16 beat).
   Measured RED on tip: editing `defect-title-input` and pressing real
   `Escape` fires `PATCH /api/v1/projects/demo/defects/{id}` with the
   cancelled draft on unmount blur at both 1440 standalone and 390 compact.
   **ABSORBED.**
2. **Dashboard grid consumed Escape (`fix-dashboard-grid-esc-consumed`)**
   — returned in `fix-inline-cancels-composition-guard` design 8b.
   Measured RED on tip: on a dirty board edit, pressing real `Escape` on a
   focused selected widget (`grid-item-w1`) lets `layers.ts` mark
   `defaultPrevented=true` and raise `unsaved-confirm`, yet
   `DashboardGridEditor.onKeydown` still runs and clears `aria-current`
   from `"true"` to `null`; furthermore, round-1 review proved live
   (`~/.tmp-ci/pfu3-review-glm54-logs/probe-review.log`) that
   `DashboardBoardView` keeps `board-draft` pushed on `ui/layers.ts` even
   while clean, causing `layers.ts` `onEsc` to mark clean Escape
   `defaultPrevented=true` unconditionally. Per the master's round-1 engine
   grant, `ui/layers.ts` adds `escOnlyWhenDirty?: boolean` and
   `DashboardBoardView`'s `board-draft` passes `escOnlyWhenDirty: true`
   (every other layer caller untouched). **ABSORBED.**
3. **Remaining `type="search"` inputs composing clear
   (`fix-search-input-ime-clear`)** — returned in
   `fix-inline-cancels-composition-guard` design 8d (carrying forward
   `fix-house-picker-models-2` UI-F2). Full-tree grep finds exactly three
   `<input type="search">` elements remaining in `web/src/`: `DashboardTabs`
   wide More popover (`more-search`), `DashboardTabs` 390 `TorSheet`
   (`more-search`), and `DefectCasesSection` (`link-case-search`, plus its
   `input[type='search']` CSS rule). All three measured RED in Chromium CDP:
   `Input.imeSetComposition` + `Escape` wipes `"Extraka"` and `"loginka"` to
   `""`. **ABSORBED** (switched to `type="text"` with an explicit clear verb
   following `RunSwitcher`'s pattern).
4. **Inline Enter composition guard (`fix-inline-enter-composition-guard`)**
   — returned in `fix-inline-cancels-composition-guard` design 8e. Full-tree
   grep of `.enter` and `key === 'Enter'` finds 18 unguarded text-input
   Enter commit bindings in 11 non-picker files (`MilestonesTable` x2,
   `DefectHeader`, `FilterGroupsEditor` rename + create, `LabelKindRegistry`,
   `SpacesSection` `@keyup.enter`, `GlobalSettingsSection` x2,
   `TemplateVarsEditor` x3, `ResultsTreeSidebar` `tree-custom-label`,
   `LoginView` x3, `TorFilter` x4, `TorFilterLane` x1), every representative
   measured RED in Chromium CDP (`Input.imeSetComposition` + `Enter` commits
   writes, closes inputs/popovers, or logs in while `isComposing=true`).
   **ABSORBED** (non-picker text-input Enter hosts); the five excluded
   picker files (plus `TorFilterValueStep`) are **RETURNED** with live proof
   (`RunSwitcher` closed under CDP IME Enter) as
   `fix-picker-enter-composition-guard`.
5. **Deleted RBAC group's stranded saved filters, Ungrouped select, and
   `SavedFilter` type** — returned in `fix-filter-group-membership-persist`
   design 7 (`openspec/FOLLOWUPS.md` 2026-12-11 01:12 beat). Measured RED on
   tip (`single-admin` server): `DELETE /api/v1/admin/groups/{id}` answers
   `204`, former member loses the group-scoped filter (`404`), while
   maintainer and admin still receive it on `GET /filters`, `GET /filters/{id}`
   and `PUT /filters/{id}` with dead `groupId`; in `FilterGroupsEditor`, a
   developer sees an enabled Ungrouped `NSelect` on a project-scoped filter
   whose pick fires a doomed `403 filter-forbidden`; `web/src/api/types.ts`
   `SavedFilter` lacks `groupId` and `owner`. **ABSORBED.**
6. **Touch hover stick (`fix-touch-hover-stick`)** — queued in
   `openspec/FOLLOWUPS.md` (2026-12-08 01:35 beat, O1 of
   `_work/briefs/reconfirmation-fix-no-value-groups-floor-and-legend-landed-opus.md`;
   re-named in 2026-12-11 11:52 and 2026-12-12 07:30 beats). Measured on tip
   at 390 touch in both themes: `TestRunGroupedList` (`.ghead-toggle`,
   `.gnarrow`) is **ALREADY FIXED** (`fix-phone-tier-report-and-picker-defects`
   item 6, archived 2026-12-11 `ca92af70`: transparent after tap). Two
   earlier UI-review-named touch-hover-stick sites remain RED on tip:
   `StyleguideView` `.sg-rail-btn` + `base.css` `.tor-row-on` hover
   (N5 of `_work/briefs/ui-review-fix-styleguide-390-frame.round1.md`,
   2026-12-07 10:23 beat: stuck at `0.13`/primary vs `0.10`/secondary light,
   `0.17`/primary vs `0.12`/secondary dark) and `TorGroupLevels`
   (`.tgl-pick`, `.tgl-x`, `.tgl-add`, `.tgl-quick`; G2 of
   `_work/briefs/ui-review-fix-grouping-control-and-defect-head.round1.md`,
   2026-12-08 06:51 beat: stuck `--color-control-bg-hover` after tap).
   **ABSORBED** (the three files with measured stick; `TestRunGroupedList`
   verified done and untouched).
7. **Compare shell's two layout P2s** — returned in
   `_work/briefs/ui-review-fix-compare-shell-contrast.prereview-glm53.md`
   (P2-2 and P2-3; `openspec/FOLLOWUPS.md` 2026-12-12 06:00 beat). Measured
   RED on tip: at 390 the base row's `.cmv-hist-current` (`w=65`) overflows
   `.cmv-hist-main` (`w=49`) and overlaps `.cmv-hist-meta` by **14.0 px**
   while `.cmv-hist-run` clips to **0 px** (and empty `.cmv-hist-dims`
   steals an 8 px trailing gap); at 1440 and 390 `"Set as base"` wraps to
   **2 lines** (`38 px` tall in a `70 px` lead vs `74.0 px` natural nowrap
   width), bloating non-base rows to `47 px` against the base row's `34 px`.
   Both are small CSS fixes plus one `v-if`. **ABSORBED.**

## Owner requirements

| Source (verbatim / beat) | Ruling & Design section | Pins |
|---|---|---|
| Brief item 1: `fix-defect-header-rename-blur-save` (2026-12-12 06:16 beat; inline cancels design 8a): "on an unmount blur the header PATCHes the typed title even when the rename was cancelled: a save only on commit" | `DefectHeader` settles rename (`renameSettled`) before unmount on Escape cancel and before commit `PATCH` (retryable on error); Design 1 | P1, J1 |
| Brief item 2 & round-1 engine grant: `fix-dashboard-grid-esc-consumed` (design 8b; `_work/briefs/spec-review-fix-product-follow-ups-batch-3.round1-prereview-glm54.md` F1): "a key the layer stack consumed still reaching the grid's own handler" + `ui/layers.ts` `escOnlyWhenDirty` | `ui/layers.ts` `onEsc` leaves Escape unconsumed when `top.escOnlyWhenDirty && !top.dirty?.()`; `DashboardBoardView` `board-draft` passes `escOnlyWhenDirty: true` (other layers untouched); `DashboardGridEditor.onKeydown` honours `e.defaultPrevented` and calls `e.preventDefault()` when deselecting; Design 2 | P2a, P2b, J2 |
| Brief item 3: `fix-search-input-ime-clear` (design 8d): "every remaining `type=search` field in the house clears its typed text under an input method's Escape ... find the others ... the run switcher's clear-verb pattern if a clear is owed" | All 3 remaining `type="search"` inputs (`DashboardTabs` x2, `DefectCasesSection` x1) move to `type="text"` with explicit `RunSwitcher`-pattern clear verbs + source pin; Design 3 | P3, P4, P5, J3 |
| Brief item 4: `fix-inline-enter-composition-guard` (design 8e): "an Enter that commits a rename or an edit under a composition (`isComposing` or the 229 keyCode): the inline commits across the house, SpacesSection's `keyup.enter` among them: grep the enter bindings ... measure each with a real CDP composition" | All 18 non-picker text-input Enter commit bindings across 11 files move to `@keydown.enter` (no `.prevent`, `SpacesSection` off `@keyup.enter`) behind `e.isComposing \|\| e.keyCode === 229 \|\| e.defaultPrevented` + `e.preventDefault()`; excluded pickers returned with live proof; Design 4 | P6-P16, J4 |
| Brief item 5 (2026-12-11 01:12 beat): "a deleted RBAC group strands its saved filters; the Ungrouped select is offered for filters the user cannot edit; the `SavedFilter` type lacks `groupId` and `owner`" | `UserStore.DeleteGroup` atomically deletes `scope='group'` filters in-tx; `listFiltersSync` & `getFilterRow` add `EXISTS(groups)` backstop; OpenAPI + docs JSON updated; `SavedFilter` adds `groupId`/`owner`; `FilterGroupsEditor` gates `NSelect` & `member-x` on `canEditFilter`; Design 4.5 | G1-G4, P17, P18, J5 |
| Brief item 6 (`fix-touch-hover-stick`; 2026-12-07 10:23, 2026-12-08 01:35 & 06:51 beats): "a hover style that sticks after a tap on touch devices: the sites the earlier UI reviews named: a CSS fix by the pointer's media" | `TestRunGroupedList` verified already fixed; `@media (hover: hover)` wraps `.sg-rail-btn:hover` (`StyleguideView`), `.tor-row-on...:hover` (`base.css`), and `.tgl-*:hover` (`TorGroupLevels`, keeping `:focus-visible` outside); Design 4.6 | P19-P21, J6 |
| Brief item 7 (`ui-review-fix-compare-shell-contrast.prereview-glm53.md` P2-2 & P2-3; 2026-12-12 06:00 beat): "the 390 base-row graze ... the set-base verb's two-line wrap: measure both; fix if small, else return with numbers" | Both measured small and absorbed: `.cmv-setbase` `white-space: nowrap` in `78px` `.cmv-hist-lead`, `v-if` on `.cmv-hist-dims`, `.cmv-hist-main` `overflow: hidden`, `@media (max-width: 640px)` clean two-line wrap; Design 4.7 | P22, J7 |
| Brief deltas: "each capability whose law moves ... MODIFIED blocks cut from the CURRENT main spec through a `build-deltas.py` with a `--root` argument, zero words lost" | 6 capabilities, 7 MODIFIED blocks cut by `~/.tmp-ci/pfu3-spec-logs/build-deltas.py --root`, `TOTAL lost words: 0`; Design 7 | Task 8.1 |

## What

- **Item 1**: Guard `DefectHeader.saveRename` with `renameSettled` so Escape
  cancel settles before unmount (zero `PATCH` on unmount blur) and commit
  sends at most one `PATCH` (retryable on error).
- **Item 2**: Add `escOnlyWhenDirty?: boolean` to `ui/layers.ts`
  (`onEsc` leaves Escape unconsumed when `top.escOnlyWhenDirty &&
  !top.dirty?.()`; `TorDialog`, `TorSheet`, `TorFullscreen`, `TorPopover`
  untouched), pass `escOnlyWhenDirty: true` on `DashboardBoardView.vue`'s
  `board-draft` layer (`.leave-bar` untouched), and guard
  `DashboardGridEditor.onKeydown`'s Escape branch with `e.defaultPrevented`
  plus `e.preventDefault()` when deselecting.
- **Item 3**: Replace all three remaining `<input type="search">` inputs
  (`DashboardTabs` x2, `DefectCasesSection` x1 + its CSS selector) with
  `type="text"` and explicit `RunSwitcher`-pattern clear verbs.
- **Item 4**: Guard all 18 non-picker text-input Enter commit handlers
  across 11 files behind `e.isComposing || e.keyCode === 229 ||
  e.defaultPrevented` (covering both Chromium/Firefox `isComposing` and
  Safari/WebKit `compositionend`-before-`keydown` `keyCode === 229`),
  dropping `.prevent` from Vue bindings, moving `SpacesSection` from
  `@keyup.enter` to `@keydown.enter`, and arming a macrotask-scoped
  `imeSubmitGuard` (`setTimeout(..., 0)`) on `LoginView.vue`'s `<form>` so
  Chromium's native trailing submit is dropped while `keydown` stays
  unprevented for the OS IME.
- **Item 5**: Cascade-delete `scope='group'` saved filters atomically inside
  `UserStore.DeleteGroup`, add read-side `EXISTS(groups)` backstop in
  `listFiltersSync` and `getFilterRow`, update `DELETE /admin/groups/{id}`
  OpenAPI + docs copy, widen `SavedFilter` with `groupId`/`owner`, and gate
  `FilterGroupsEditor`'s Ungrouped `NSelect` and chip `member-x` on viewer
  edit rights (`canEditFilter`).
- **Item 6**: Gate `.sg-rail-btn:hover` (`StyleguideView.vue`),
  `.tor-row-on.tor-row-on.tor-row-on:hover` (`base.css`), and `.tgl-*:hover`
  (`TorGroupLevels.vue`, splitting `:focus-visible` outside) behind
  `@media (hover: hover)`.
- **Item 7**: Keep `CompareModeView` `.cmv-setbase` single-line in a `78px`
  lead, render `.cmv-hist-dims` conditionally, clip `.cmv-hist-main`, and
  wrap `.cmv-hist-meta`/`.cmv-hist-dims` onto a clean second line under
  `@media (max-width: 640px)`.

## The zones

IN ZONE: `DefectHeader.vue`, `ui/layers.ts` (`escOnlyWhenDirty` option &
`onEsc` clean-pass alone, per master's round-1 grant),
`DashboardBoardView.vue` (`board-draft` `pushLayer` option alone;
`.leave-bar` untouched), `DashboardGridEditor.vue`, `DashboardTabs.vue`,
`DefectCasesSection.vue`, `MilestonesTable.vue`, `FilterGroupsEditor.vue`,
`LabelKindRegistry.vue`, `SpacesSection.vue`, `GlobalSettingsSection.vue`,
`TemplateVarsEditor.vue`, `ResultsTreeSidebar.vue`, `LoginView.vue`,
`TorFilter.vue` (its four text-input Enter handlers alone),
`TorFilterLane.vue` (its value-edit Enter handler alone),
`web/src/api/types.ts` (`SavedFilter` alone), `StyleguideView.vue`,
`web/src/styles/base.css` (`.tor-row-on...:hover` alone),
`TorGroupLevels.vue` (`:hover` split alone), `CompareModeView.vue` (history
row layout alone), `internal/auth/users.go` (`DeleteGroup`),
`internal/query/service.go` (`listFiltersSync`, `getFilterRow`),
`internal/server/openapi.go`, `api/openapi-v1.json`,
`docs-site/static/openapi-specs/2026-11-09.json`, their home Go/web unit
specs (including `web/tests/ui/layers.spec.ts`; shared-file serialization
with in-flight `fix-test-mechanics-batch-3` on
`web/tests/filterGroupsEditor.spec.ts` recorded in Design 7), one new
journey file `web/tests/journey/product-follow-ups-batch-3.e2e.ts`, and the
six delta files.

OUTSIDE (untouched): popover & dialog primitives (`TorPopover`, `TorDialog`,
`TorFullscreen`, `TorSheet`, `TorInput`, `TorCodeEditor`), `ui/keys.ts`,
`defects/keymap.ts`, the five pickers and picker value step
(`TorGroupByPicker`, `TorFilterPicker`, `TorFilterValueStep`, `RunSwitcher`,
`ResultDefectLinks`, `MilestoneCombobox`), `TestRunGroupedList.vue` (already
fixed), `DashboardBoardView.vue` outside `board-draft`'s `pushLayer`,
`TorMarkdownEditor.vue`, and all token files (`tokens.css`, `brand.css`).

## The deltas owed

Six capabilities, seven MODIFIED blocks cut via rooted
`~/.tmp-ci/pfu3-spec-logs/build-deltas.py --root` (`TOTAL lost words: 0`):
`auth-tenancy`, `web-ui-settings`, `web-ui-defects`, `web-ui-dashboards`,
`design-system` (2 blocks), and `web-ui-compare`.

## The returns (design 8)

1. Picker Enter-during-composition across the five excluded pickers +
   `TorFilterValueStep` (measured RED on `RunSwitcher`: closed on CDP IME
   Enter) -> follow-up `fix-picker-enter-composition-guard` (owner: picker
   queue).
2. `TorMarkdownEditor.vue` missing Safari/WebKit `keyCode === 229` arm on
   confirming Enter beside its existing `e.isComposing` guard -> note for
   markdown editor queue.
3. `CompareModeView` UI review P2-1 (dark `--color-row-bg-hover` subtle
   wash presence, 1.15:1 vs rail) -> design-system token radar (owner:
   design system).
4. `TestRunGroupedList.vue` touch hover stick -> verified ALREADY LANDED
   and green on tip (`fix-phone-tier-report-and-picker-defects` item 6).
5. Static scanner arm catching `<input type="search">` and unguarded
   `@keydown.enter.prevent` / `@keyup.enter` on text inputs -> follow-up
   `add-ime-input-law-scanner-arm` (owner: design-system law scanner queue).
