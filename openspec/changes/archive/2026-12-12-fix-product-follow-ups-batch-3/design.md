# Design — fix-product-follow-ups-batch-3

Basis: A16 batch queued in `openspec/FOLLOWUPS.md` (2026-12-12 07:30 beat;
item anchors: 2026-12-07 10:23, 2026-12-08 01:35 & 06:51, 2026-12-11 01:01 &
01:12, 2026-12-12 06:00 & 06:16 beats) and round-1 review findings F1-F6
(`_work/briefs/spec-review-fix-product-follow-ups-batch-3.round1-prereview-glm54.md`,
with master's engine grant on `ui/layers.ts` & `DashboardBoardView.vue`)
against tip `90932871` / `2443b65c` (`design-testorama-allure-architecture`,
zero product code changes between them). RECORDS:
`fix-inline-cancels-composition-guard` (`90932871`, design 8a/8b/8d/8e; code
& UI reviews), `fix-filter-group-membership-persist` (`119e990c`, design 7),
`fix-phone-tier-report-and-picker-defects` (`ca92af70`, design 6),
`fix-house-picker-models-2` (`6ae1ba59`, UI-F2),
`ui-review-fix-compare-shell-contrast.prereview-glm53.md` (P2-2/P2-3),
`ui-review-fix-styleguide-390-frame.round1.md` (N5),
`ui-review-fix-grouping-control-and-defect-head.round1.md` (G2),
`reconfirmation-fix-no-value-groups-floor-and-legend-landed-opus.md` (O1),
`web/STYLEGUIDE.md`, `DESIGN.md`. CODE READ (symbols): `DefectHeader.vue`
(`startRename`, `saveRename`, `cancelRename`), `ui/layers.ts`
(`LayerOptions`, `LayerEntry`, `pushLayer`, `onEsc`; all other callers
`TorDialog`, `TorSheet`, `TorFullscreen`, `TorPopover`),
`DashboardBoardView.vue` (`board-draft` `pushLayer`, `.leave-bar`
`keepEditing`), `DashboardGridEditor.vue` (`onKeydown`, `selectedId`),
`DashboardTabs.vue` (`moreQuery`, `more-search`), `DefectCasesSection.vue`
(`query`, `link-case-search`), `RunSwitcher.vue` (`rs-filter-x`),
`MilestonesTable.vue` (`commitRename`, `renameSettled`),
`FilterGroupsEditor.vue` (`commitRename`, `create`, `ungrouped`,
`groupFilters`), `LabelKindRegistry.vue` (`saveName`), `SpacesSection.vue`
(`rename`), `GlobalSettingsSection.vue` (`upsert`), `TemplateVarsEditor.vue`
(`addVar`), `ResultsTreeSidebar.vue` (`labelInputEl`, `menuOpen`),
`LoginView.vue` (`submit`, `login`, `password`, `sessionName`),
`TorFilter.vue` (`onInputKeydown`, `commitValueEdit`, `saveCurrent`,
`commitRename`), `TorFilterLane.vue` (`ops.commitValueEdit`),
`web/src/api/types.ts` (`SavedFilter`), `web/src/lib/collab.ts`
(`canMaintainProject`, `myActor`), `web/src/stores/auth.ts`,
`internal/auth/users.go` (`UserStore.DeleteGroup`),
`internal/query/service.go` (`FilterViewer.edits`, `listFiltersSync`,
`getFilterRow`), `internal/server/openapi.go`, `StyleguideView.vue`
(`.sg-rail-btn`), `web/src/styles/base.css` (`.tor-row-on...:hover`),
`TorGroupLevels.vue` (`.tgl-{pick,x,add,quick}`), `TestRunGroupedList.vue`,
`CompareModeView.vue` (`.cmv-hist-*`, `.cmv-setbase`).

THE MEASURE (clone `~/.tmp-ci/pfu3-spec`, branch `pfu3-spec`, symlinked
`web/node_modules`, no `pnpm install`; binary sha256 `9c3efd635fccbb6e`,
bundle `index-BMJda9r5.js`; servers on `127.0.0.1:8983` under `auth=none` &
`auth=single-admin`, stopped via `scripts/stop-recorded-pid.sh`). Spec logs:
`~/.tmp-ci/pfu3-spec-logs/` (`probe-tip.log`..`probe-tip-5.log`,
`probe-rbac.log`); round-1 review live proofs:
`~/.tmp-ci/pfu3-review-glm54-logs/` (`probe-review.log`,
`probe-review-2.log`, `probe-login-timing.log`).

## 0. The batch under A16, and the measured audit

One A16 batch, one spec, one implementation lane, one code review and one UI
review (A10, A18: Items 3, 5, 6 and 7 move pixels or layout).

| Item | Surface / symbol(s) | Measured RED on tip `90932871` | Disposition |
|---|---|---|---|
| 1 | `DefectHeader` (`saveRename`, `cancelRename`) | Real Esc on edited draft fired `PATCH /defects/{id}` on unmount blur at 1440 (`cancelled-draft-1440-standalone`) & 390 (`cancelled-draft-390-sheet`) | **ABSORBED** |
| 2 | `ui/layers.ts` (`onEsc`), `DashboardBoardView` (`board-draft`), `DashboardGridEditor` (`onKeydown`) | Dirty Esc raised `unsaved-confirm` (`defaultPrevented=true`), STILL cleared `aria-current`; clean Esc ALSO arrived `defaultPrevented=true` from `board-draft` (`probe-review.log`) | **ABSORBED** (round-1 engine grant) |
| 3 | `DashboardTabs` x2 (`more-search`), `DefectCasesSection` (`link-case-search`) | 3 `type="search"` left in `web/src/`; CDP IME Esc cleared `"Extraka"` -> `""` (1440 & 390) and `"loginka"` -> `""` | **ABSORBED** |
| 4 | 18 text-input Enter commits in 11 non-picker files (audit below) | CDP IME Enter (`composing=true`) committed writes/closed inputs/logged in on every probed host (`probe-tip*.log`, `probe-review.log`); unprevented `LoginView` keydown still fired `<form>` submit (`probe-review-2.log`) | **ABSORBED** (pickers **RETURNED**, 8a) |
| 5 | `UserStore.DeleteGroup`, `listFiltersSync`, `getFilterRow`, `FilterGroupsEditor`, `SavedFilter` | Group delete `204` left dead `groupId` in maintainer/admin `GET /filters` & `GET/PUT /filters/{id}`; developer's `NSelect` on project filter fired `403 filter-forbidden`; type lacked `groupId`/`owner` | **ABSORBED** |
| 6 | `StyleguideView` `.sg-rail-btn`, `base.css` `.tor-row-on...:hover`, `TorGroupLevels` `.tgl-*:hover` | `TestRunGroupedList` ALREADY FIXED (`rgba(0,0,0,0)`); 390 touch tap stuck `.sg-rail-btn` (`0.13`/primary vs `0.10`/secondary light; `0.17`/primary vs `0.12`/secondary dark) & `.tgl-pick` (`oklab(.../0.121)` light, `.../0.186` dark) | **ABSORBED** (`TestRunGroupedList` untouched, 8d) |
| 7 | `CompareModeView` (history rail P2-2 & P2-3) | 390 base row: `.cmv-hist-current` (`w=65`) overflows `.cmv-hist-main` (`w=49`), overlaps `.cmv-hist-meta` by `14.0 px`, `.cmv-hist-run` `w=0`, `.cmv-hist-status` `24 px`, empty `.cmv-hist-dims` steals `8 px`; `"Set as base"` wraps 2 lines (`h=38`, `nowrap=74 px` in `70 px` lead), bloating non-base rows `47 px` vs `34 px` | **ABSORBED** (P2-1 **RETURNED**, 8c) |

**Item 4 full-tree Enter audit (`web/src/`):**
- *In zone (18 bindings, 11 files, all text inputs):* `MilestonesTable` x2,
  `DefectHeader`, `FilterGroupsEditor` x2 (`commitRename`, `create`),
  `LabelKindRegistry`, `SpacesSection` (`@keyup.enter`),
  `GlobalSettingsSection` x2, `TemplateVarsEditor` x3, `ResultsTreeSidebar`
  (`tree-custom-label`), `LoginView` x3 (`login`, `password`, `sessionName`),
  `TorFilter` x4 (`onInputKeydown`, `filter-value-edit`, `filter-save-name`,
  `filter-named-rename`), `TorFilterLane` x1 (`filter-value-edit`).
- *Excluded picker zone (RETURNED, 8a):* `TorGroupByPicker` (`onFilterKey`,
  `saveStar`), `TorFilterPicker` (`onFilterKey`), `TorFilterValueStep`
  (`addFree`), `RunSwitcher` (`onFilterKey`, measured RED in CDP),
  `ResultDefectLinks` (`onFilterKey`), `MilestoneCombobox` (`onKeydown`).
- *Kept / non-editable:* `TorMarkdownEditor` (`e.isComposing` present;
  missing Safari/WebKit `229` noted in 8b); `TorFilter` dialog body
  `ctrl/meta+enter` chord; all non-input row/button/card Enter handlers.

## 1. Item 1: DefectHeader rename-blur save

**Measure** (`probe-tip.log`, `probe-tip-3.log`). On `/defects/{id}` at 1440
and 390, editing `defect-title-input` and pressing real Escape unmounts the
input and triggers browser `blur` -> `saveRename()`, sending `PATCH
/defects/{id}` with the cancelled draft. On Enter commit, unmount blur after
`editing = false` before refetch can also double-PATCH. **Ruling.** Mirror
`MilestonesTable`'s `renameSettled` ref in `DefectHeader.vue`: `startRename`
sets `renameSettled.value = false`; `cancelRename` sets `renameSettled.value
= true` BEFORE `editing.value = false`; `saveRename` returns early on
`renameSettled.value || !editing.value || saving.value`, sets
`renameSettled.value = true` before `PATCH`, and resets `false` in `catch`
so failed saves stay retryable. Uncancelled click-away `blur` commits once
(matching buttonless `MilestonesTable`/`FilterGroupsEditor`/`LabelKindRegistry`).
**Pins P1, J1.**

## 2. Item 2: DashboardGridEditor consumed Escape & clean `board-draft`

**Measure** (`probe-tip.log`, `probe-review.log`). On dirty
`/dashboards/{id}/edit`, Escape on focused selected `grid-item-w1` raises
`unsaved-confirm` (`defaultPrevented=true`), yet `DashboardGridEditor.onKeydown`
still clears `selectedId` (`aria-current`: `"true"` -> `null`). Round-1
review further proved (`PROBE ITEM2 CLEAN`): `DashboardBoardView` keeps
`board-draft` pushed on `ui/layers.ts` even when clean (`dirtyFlagBefore:
false`), and `layers.ts` `onEsc` calls `event.preventDefault()` unconditionally
whenever `stack.length > 0` before checking `top.dirty?.()`, so clean Escape
arrives at `grid-item-w1` already `defaultPrevented: true`. Guarding
`DashboardGridEditor` alone would break clean-board deselection.
**Ruling (master's round-1 engine grant).** (a) In `ui/layers.ts`, add
optional `escOnlyWhenDirty?: boolean` to `LayerOptions` / `LayerEntry`
(default `false`, copied in `pushLayer`). In `onEsc`, right after `const top
= stack.at(-1); if (!top) return`, add `if (top.escOnlyWhenDirty &&
!(top.dirty && top.dirty())) return` BEFORE `event.preventDefault()` and
`top.close()`. Every other `pushLayer` caller (`TorDialog`, `TorSheet`,
`TorFullscreen`, `TorPopover`) omits the flag and stays 100% unchanged; any
popover/dialog stacked above `board-draft` sits at `stack.at(-1)` and
consumes Escape as before. (b) In `DashboardBoardView.vue`, pass
`escOnlyWhenDirty: true` on `board-draft`'s `pushLayer` (keeping stack order
and `.leave-bar` `keepEditing` untouched). (c) In `DashboardGridEditor.vue`
`onKeydown`, on `e.key === 'Escape'`: return early if `e.defaultPrevented`;
when `selectedId.value !== null`, call `e.preventDefault()`, clear
`selectedId.value = null`, and `emit('select', null)`; when nothing is
selected, leave `defaultPrevented` false. **Pins P2a, P2b, J2.**

## 3. Item 3: Search inputs composing clear

**Measure** (`probe-tip.log`, `probe-tip-2.log`, `probe-tip-4.log`). Three
`<input type="search">` elements remain in `web/src/`: `DashboardTabs` wide
More popover (`more-search`), `DashboardTabs` 390 `TorSheet` (`more-search`),
and `DefectCasesSection` (`link-case-search`, styled by `.dlink-box
input[type='search']`). CDP `Input.imeSetComposition` + `Escape` wipes all
three (`"Extraka"` -> `""`, `"loginka"` -> `""`). **Ruling.** Switch all
three to `type="text"` (moving `DefectCasesSection`'s CSS selector to
`.dlink-search`). Add explicit `RunSwitcher`-pattern clear verbs
(`v-if="moreQuery"` `data-testid="more-search-clear"` `aria-label="Clear
dashboard search"` in `DashboardTabs`; `v-if="query"`
`data-testid="link-case-search-clear"` `aria-label="Clear case search"` in
`DefectCasesSection`): `type="button"`, `<TorIcon name="x" :size="12" />`,
clears query and refocuses its `<input>`, wears `tor-hit` + `min-width: 44px`
under `@media (pointer: coarse)`, and gates `:hover` under `@media (hover:
hover)`. Empty at rest: zero resting pixels move. **Pins P3, P4, P5, J3.**

## 4. Items 4 to 7

**4.4 Item 4: Inline Enter composition guard (18 bindings, 11 files).**
Measure (`probe-tip*.log`; `LoginView`: `~/.tmp-ci/pfu3-review-glm54-logs/probe-review.log`,
`probe-review-2.log`, `probe-login-timing.log`): under real CDP
`Input.imeSetComposition` + `Enter`, every probed host fired early (`PATCH`/
`POST`/`PUT`, popover close, `?filter=verdict==failed`, `filter-value-edit`
close, `POST /api/v1/auth/login`), and on `LoginView` leaving `keydown`
unprevented STILL fired `<form>` `submit` after microtasks and before
`setTimeout(..., 0)` (`PROBE ITEM4 SIM-FORM`: `submits=1`;
`probe-login-timing.log`: `imeSubmitGuard` via `setTimeout(..., 0)` gave
`afterIme: submits=0`, `afterReal: submits=1`, `afterBtn: submits=2`).
**Browser rationale (both arms required on Enter):** `e.isComposing` covers
W3C UI Events / Chromium / Firefox while composition is active;
`e.keyCode === 229` covers Safari/WebKit (and legacy CJK IMEs) where
`compositionend` fires BEFORE the confirming Enter `keydown`, leaving
`e.isComposing === false` while `e.keyCode === 229` still marks the IME
keystroke and Vue 3's `withKeys` matches `e.key === 'Enter'`.
**Ruling.** Every in-zone text-input Enter handler binds `@keydown.enter="on...Enter"`
(or `e.key === 'Enter'` in `TorFilter.onInputKeydown`), drops Vue's
`.prevent` modifier (which blocks OS IME confirmation before the handler),
moves `SpacesSection` off `@keyup.enter` onto `@keydown.enter`, returns
early on `e.isComposing || e.keyCode === 229 || e.defaultPrevented`, and
calls `e.preventDefault()` before committing. On `LoginView.vue` (inside
`<form @submit.prevent="onFormSubmit">`), standing down in `onInputEnter`
leaves `keydown` unprevented for the OS IME and arms a macrotask-scoped
`imeSubmitGuard` (`setTimeout(() => { imeSubmitGuard = false }, 0)`, never
`queueMicrotask`, cleared in `onBeforeUnmount`), which `onFormSubmit`
honours by dropping the trailing native submit (real Enter calls
`e.preventDefault()` and submits once; Sign-in button submits once).
**Pins P6-P16, J4.**

**4.5 Item 5: Deleted RBAC group's stranded filters, Ungrouped select, and
`SavedFilter` type.** Measure (`probe-rbac.log`): deleting RBAC group `grp_`
answered `204`; former member `bob` got `404`, while maintainer `carol` and
`admin` kept seeing dead `groupId` on `GET /filters` & `GET/PUT /filters/{id}`;
developer `bob` saw enabled `assign-<projId>` `NSelect` firing `403
filter-forbidden`; `SavedFilter` omitted `groupId` and `owner`.
**Ruling (server):** (a) `UserStore.DeleteGroup` (`internal/auth/users.go`)
runs in one transaction: `DELETE FROM groups WHERE id = ?` (`0` rows ->
`false, nil`), then `DELETE FROM saved_filters WHERE scope = 'group' AND
group_id = ?` (fails tx on error; `filter_favorites` cascades via FK;
`personal`, `project`, and other groups untouched; never widens to `project`),
commits, calls `invalidateAll()`. (b) Read-side invariant backstop in
`internal/query/service.go` (`listFiltersSync`, `getFilterRow`): require
`AND (f.scope != 'group' OR EXISTS(SELECT 1 FROM groups g WHERE g.id =
f.group_id))`, so pre-existing stranded rows omit from `GET /filters` and
answer `404` on `GET`/`PUT`/`DELETE /filters/{id}` for every viewer.
(c) Update `DELETE /api/v1/admin/groups/{id}` description in
`internal/server/openapi.go` and re-cut BOTH `api/openapi-v1.json` and
`docs-site/static/openapi-specs/2026-11-09.json`.
**Ruling (web):** (d) Widen `SavedFilter` (`web/src/api/types.ts`) with
`owner?: string` and `groupId?: string`. (e) In `FilterGroupsEditor.vue`,
add `canEditFilter(f: SavedFilter)` via `useAuthStore()`, `myActor` and
`canMaintainProject` (`@/lib/collab`) mirroring `FilterViewer.edits`
(admin/anonymous `true`; `personal` -> `!!me && f.owner === me`;
`group`/`project`/omitted -> `canMaintainProject`; `profile === null` ->
`false`, fail-closed). Render `<NSelect>` and `.member-x` ONLY when
`canEditFilter(f)` is true; non-editable ungrouped rows show quiet
`data-testid="assign-ro-<id>"` (`"Maintainer role required"`), and
`.ung-hint` switches to `"Ungrouped filters (read-only: maintainer role
required to organize shared filters):"` when none are editable.
**Pins G1-G4, P17, P18, J5.**

**4.6 Item 6: Touch hover stick (`fix-touch-hover-stick`).** Measure
(`probe-tip*.log`, 390 touch, both themes): `TestRunGroupedList` ALREADY
FIXED (`rgba(0,0,0,0)` after tap; untouched). Two named sites stay RED:
`StyleguideView` `.sg-rail-btn` sticks at `0.13`/primary vs `0.10`/secondary
light (`0.17`/primary vs `0.12`/secondary dark) via BOTH `.sg-rail-btn:hover`
and `base.css` `.tor-row-on.tor-row-on.tor-row-on:hover`; `TorGroupLevels`
`.tgl-pick` sticks at `oklab(.../0.121)` light and `oklab(.../0.186)` dark.
**Ruling.** Gate `.sg-rail-btn:hover` (`StyleguideView.vue`),
`.tor-row-on.tor-row-on.tor-row-on:hover` (`web/src/styles/base.css`, exact
selector kept for `defectsListUx.spec.ts`), and `.tgl-{pick,x,add,quick}:hover`
(`TorGroupLevels.vue`, splitting `:focus-visible` outside) inside
`@media (hover: hover)`. Base rules and `:focus-visible` stay outside; desktop
pointer hover stays byte-identical. **Pins P19-P21, J6.**

**4.7 Item 7: CompareModeView history row layout (P2-2 & P2-3).** Measure
(`probe-tip-2.log`, `probe-tip-3.log`): `"Set as base"` wraps 2 lines
(`h=38`, nowrap `74.0 px` in `70 px` lead), inflating non-base rows `47 px`
vs `34 px`; at 390 base row, `.cmv-hist-current` (`w=65`) overflows
`.cmv-hist-main` (`w=49`) and overlaps `.cmv-hist-meta` by `14.0 px`,
`.cmv-hist-run` clips to `0 px`, `.cmv-hist-status` is `24 px`
(`main.x 118 - lead.right 78 - 16px gaps = 24px`), and empty
`.cmv-hist-dims` steals an `8 px` gap. **Ruling.** In `CompareModeView.vue`:
(a) `.cmv-setbase` adds `white-space: nowrap` and `.cmv-hist-lead` widens to
`78px` (1 line; desktop rows uniform `34 px`); (b) `v-if="historyDims(h).length"`
on `.cmv-hist-dims`; (c) `.cmv-hist-main` adds `overflow: hidden`; (d) under
`@media (max-width: 640px)`, `.cmv-hist-row` sets `flex-wrap: wrap;
row-gap: 2px`, `.cmv-hist-main` takes `flex: 1 1 0; min-width: 0` (`252 px`
on line 1: readable `.cmv-hist-run` + unclipped `"this attempt"`), and
`.cmv-hist-meta` and `.cmv-hist-dims` take `flex-basis: 100%; padding-left:
calc(78px + 16px + 24px)` (`118px`, flush under `.cmv-hist-main`;
`.cmv-hist-dims` also `flex-wrap: wrap`) with `0 px` overlap. Contrast rules
(`statusContrast.spec.ts`, `compareAnatomy.spec.ts`, L21) untouched.
**Pins P22, J7.**

## 5. Pins and the mutants that red them

| # | Item / Site | Tier | The pin (written red-first) | Red (the mutant) |
|---|---|---|---|---|
| P1 | 1: `DefectHeader` | unit (`defectsHeaderFx.spec.ts`) | Edited draft + Escape + unmount `blur` -> 0 `PATCH` (RED on tip); Enter + `blur` -> 1 `PATCH`; uncancelled `blur` -> 1 `PATCH`; failed `PATCH` retryable | `renameSettled` dropped on cancel/save, or not reset in `catch` |
| P2a | 2: `ui/layers.ts` | unit (`ui/layers.spec.ts`) | Clean `escOnlyWhenDirty: true` layer leaves Esc unprevented and calls neither `close` nor `onDirtyAsk` (RED on tip); dirty marks `defaultPrevented` + `onDirtyAsk`; popover/dialog above still consumes Esc & closes | `escOnlyWhenDirty` branch dropped in `onEsc`, or `dirty()` skipped |
| P2b | 2: `DashboardGridEditor` | unit (`dashboardKeyboardUndo.spec.ts`) | Consumed Esc (`defaultPrevented: true`) keeps `aria-current="true"`, no `select(null)` (RED on tip); unconsumed Esc deselects & marks `defaultPrevented`; nothing selected leaves `defaultPrevented: false` | `e.defaultPrevented` or `e.preventDefault()` dropped in `onKeydown` |
| P3 | 3: `DashboardTabs` x2 | unit (`dashboardTabs.spec.ts`) | Wide & narrow `more-search` carry `type="text"` (RED on tip); `more-search-clear` absent empty, clears & refocuses when filled; source pin reads `.tor-hit`, `@media (pointer: coarse)` `min-width: 44px`, and `@media (hover: hover)` on clear verb | `type="search"` restored, clear verb dropped, or coarse/hover CSS rule dropped |
| P4 | 3: `DefectCasesSection` | unit (`defectsFloorsFx.spec.ts`) | `link-case-search` carries `type="text"` + `.dlink-search` styling (RED on tip); `link-case-search-clear` clears & refocuses; source pin reads `.tor-hit`, coarse `min-width: 44px`, and `@media (hover: hover)` | `type="search"` restored, stale `input[type='search']` selector, or clear verb / coarse / hover rule dropped |
| P5 | 3: Tree search law | unit (`dashboardTabs.spec.ts`) | Zero `<input ... type="search">` across `web/src/**/*.vue` outside comments (RED on tip: 3 sites) | Any `<input type="search">` restored in `web/src/` |
| P6-P15 | 4: Enter guards (11 files) | unit (`milestones.spec.ts`, `defectsHeaderFx.spec.ts`, `filterGroupsEditor.spec.ts`, `labelKinds.spec.ts`, `spacesManage.spec.ts`, `settingsAdminPlane.spec.ts` x2, `groupingSettings.spec.ts`, `auth.spec.ts` `P14`, `torFilter.spec.ts`) | Each ignores `isComposing: true`, `keyCode === 229`, `defaultPrevented: true` Enter (0 writes/nav, unprevented; `SpacesSection` ignores `keyup`); `P14` (`LoginView`) also fires `<form>` `submit` in same tick/microtask -> 0 `POST /auth/login`, real Enter -> 1, button after macrotask -> 1 (RED on tip); real Enter commits & sets `defaultPrevented` | `isComposing`, `229`, `defaultPrevented`, `preventDefault()`, or `imeSubmitGuard` dropped; `queueMicrotask` used for `imeSubmitGuard`; `.prevent` or `@keyup.enter` restored |
| P16 | 4: Enter source law | unit (`milestones.spec.ts`, red-first) | None of the 11 in-zone files binds `@keydown.enter.prevent` (on text inputs) or `@keyup.enter` outside comments (RED on tip: 11 files) | `.prevent` or `@keyup.enter` restored on any governed template |
| G1-G4 | 5: Go + OpenAPI | Go (`users_test.go`, `filter_scope_group_test.go`, `it_filter_scope_group_test.go`, `openapi_test.go`) | G1 `DeleteGroup` removes `scope='group'` filters + favorites in-tx, keeps other scopes; G2 direct orphan row omitted from `ListFilters` & `404` on `Get/Update/Delete` for all viewers; G3 live `single-admin` HTTP `DELETE /admin/groups/{id}` -> `204` + `404` for member/maintainer/admin; G4 OpenAPI + `docs-site` JSON match | In-tx delete dropped; `EXISTS(groups)` dropped from either reader; OpenAPI or docs copy stale |
| P17-P18 | 5: `SavedFilter` + `FilterGroupsEditor` | unit (`filterGroupsEditor.spec.ts`) | `SavedFilter` carries `groupId`/`owner`; developer sees `NSelect`/`.member-x` ONLY on own `personal`, `assign-ro-*` on shared (RED on tip); maintainer sees shared + own personal; admin/anonymous all; `null` fails closed; P18 W1-W5 & F-unit green with `beforeEach` seeding `anonymous` | `canEditFilter` dropped from `NSelect` or `.member-x`, or `null` failing open |
| P19-P21 | 6: Touch hover source pins | unit (`ui/StyleguideView.spec.ts`, `defectsListUx.spec.ts`, `torGroupLevels.spec.ts`) | `.sg-rail-btn:hover`, `.tor-row-on.tor-row-on.tor-row-on:hover`, and `.tgl-{pick,x,add,quick}:hover` sit inside `@media (hover: hover)`; base & `:focus-visible` sit OUTSIDE (RED on tip) | `@media (hover: hover)` dropped, or base/`:focus-visible` wrapped inside |
| P22 | 7: Compare layout pin | unit (`compareAnatomy.spec.ts`) | `.cmv-setbase` `white-space: nowrap`, `.cmv-hist-lead` `78px`, `.cmv-hist-main` `overflow: hidden`, `.cmv-hist-dims` `v-if`, `@media (max-width: 640px)` wraps `.cmv-hist-meta` at `calc(78px + 16px + 24px)` (RED on tip) | Any layout declaration or `v-if` dropped |
| J1-J7 | Items 1-7 live | journey (`product-follow-ups-batch-3.e2e.ts`) | J1 `DefectHeader` 1440+390 edited draft + Esc: 0 `PATCH`; J2 clean board grid Esc deselects AND dirty board grid Esc raises `unsaved-confirm` keeping `aria-current="true"`; J3 3 `type="text"` searches survive CDP IME Esc + clear verbs work; J4 CDP IME Enter on renames/settings/sidebar/filter + `LoginView` via `page.route` (`/me` 401, `/sessions` 401, `/auth/login` spy): 0 writes/submits, real Enter commits; J5 `FilterGroupsEditor` developer/read-only UI via `page.route` (`/me` developer + filters fixture; `G3` owns live `single-admin` group delete); J6 390 touch `.sg-rail-btn` & `.tgl-pick` resting paint (both themes) + 1440 mouse pair; J7 1440+390 Compare: 1-line verb, `0 px` overlap, `.cmv-hist-run` `w>0`, page `<=390`, axe 0 | Reverting each item's fix (or `escOnlyWhenDirty` / `imeSubmitGuard`) reds its J cell |

## 6. Hazards

1. **Enter IME roads, Vue `.prevent`, `@keyup.enter`, and `<form>` submit:**
   Both `e.isComposing` (Chromium/Firefox) and `e.keyCode === 229`
   (Safari/WebKit `compositionend`-before-`keydown` on confirming Enter,
   where Vue 3 `withKeys` still runs on `key === 'Enter'`) are required.
   Drop `.prevent` (blocks OS IME), move off `@keyup.enter` (runs after
   `compositionend`), and on `LoginView`'s `<form>` arm macrotask
   `imeSubmitGuard` (`setTimeout(..., 0)` — never `queueMicrotask`, cleared
   on unmount) so Chromium's trailing native `submit` is dropped while
   `keydown` stays unprevented for the OS IME (`probe-login-timing.log`).
2. **`ui/layers.ts` `escOnlyWhenDirty` vs other layers & `.leave-bar`:**
   `escOnlyWhenDirty` defaults `false`, so `TorDialog`, `TorSheet`,
   `TorFullscreen`, `TorPopover` are unaffected; popovers above `board-draft`
   still sit at `stack.at(-1)` and consume Escape; `DashboardBoardView`'s
   button-only `.leave-bar` (`keepEditing`) stays untouched because
   `board-draft` is dirty when `.leave-bar` is open.
3. **RBAC scoping, fail-closed auth, & dual OpenAPI copies:** Never widen a
   deleted group's filters to `project`. `FilterGroupsEditor.canEditFilter`
   fails closed on `auth.profile === null`; seed `anonymous` in
   `filterGroupsEditor.spec.ts` `beforeEach`. Re-cut BOTH
   `api/openapi-v1.json` AND `docs-site/static/openapi-specs/2026-11-09.json`
   (2026-12-12 03:08 beat lesson).
4. **Touch hover `:focus-visible`, `base.css` `.tor-row-on`, & Compare pins:**
   Keep `:focus-visible` outside `@media (hover: hover)` on `TorGroupLevels`;
   keep exact `.tor-row-on.tor-row-on.tor-row-on:hover {` in `base.css`
   (`defectsListUx.spec.ts`); leave Compare contrast/8-line grouped rules
   untouched and use `@media (max-width: 640px)` only (`token-lint.sh`).
5. **Clear verbs, `auth=none` journeys, & jsdom/CDP mechanics:** Rename
   `DefectCasesSection` `input[type='search']` CSS to `.dlink-search`; give
   clear verbs `.tor-hit` + coarse `min-width: 44px` + `@media (hover: hover)`.
   Journey runner uses `auth=none` (`503` on `/admin/groups`), so `J4` login
   & `J5` developer UI use `page.route` while `G3` tests live `single-admin`
   HTTP. In jsdom pass `cancelable: true` and define `keyCode: 229` cleanly.

## 7. Zones, deltas, review tier, and order

FOURTEEN ZONES:
- **Z1** `web/src/components/defects/DefectHeader.vue` (Items 1 & 4)
- **Z2** `web/src/components/ui/layers.ts` (`escOnlyWhenDirty` alone, round-1
  grant), `web/src/views/DashboardBoardView.vue` (`board-draft` `pushLayer`
  alone; `.leave-bar` untouched),
  `web/src/components/dashboards/DashboardGridEditor.vue` (Item 2)
- **Z3** `web/src/components/dashboards/DashboardTabs.vue`,
  `web/src/components/defects/DefectCasesSection.vue` (Item 3)
- **Z4** `MilestonesTable.vue`, `LabelKindRegistry.vue`, `SpacesSection.vue`,
  `GlobalSettingsSection.vue`, `TemplateVarsEditor.vue`,
  `ResultsTreeSidebar.vue`, `LoginView.vue` (Item 4)
- **Z5** `TorFilter.vue` (4 text-input Enter handlers alone),
  `TorFilterLane.vue` (`filter-value-edit` Enter alone) (Item 4)
- **Z6** `internal/auth/users.go` (`DeleteGroup`),
  `internal/query/service.go` (`listFiltersSync`, `getFilterRow`) (Item 5A)
- **Z7** `internal/server/openapi.go`, `api/openapi-v1.json`,
  `docs-site/static/openapi-specs/2026-11-09.json` (Item 5A docs)
- **Z8** `web/src/api/types.ts` (`SavedFilter`),
  `web/src/components/settings/FilterGroupsEditor.vue` (Items 4 & 5B/5C)
- **Z9** `StyleguideView.vue`, `web/src/styles/base.css`
  (`.tor-row-on...:hover` alone), `TorGroupLevels.vue` (`:hover` split alone)
- **Z10** `web/src/views/CompareModeView.vue` (history row layout alone)
- **Z11** Go tests: `internal/auth/users_test.go`,
  `internal/query/filter_scope_group_test.go`,
  `internal/server/it_filter_scope_group_test.go`, `internal/server/openapi_test.go`
- **Z12** Web unit specs: `ui/layers.spec.ts`, `defectsHeaderFx.spec.ts`,
  `dashboardKeyboardUndo.spec.ts`, `dashboardTabs.spec.ts`,
  `defectsFloorsFx.spec.ts`, `milestones.spec.ts`,
  `filterGroupsEditor.spec.ts` (**SHARED FILE with in-flight
  `fix-test-mechanics-batch-3` Item 4 — Hard Rule 3 serialization gate: never
  run both implementation lanes in parallel; either `fix-test-mechanics-batch-3`
  lands its 1-line void-await drop first and this lane rebases, or master
  grants explicit single-owner handoff**), `labelKinds.spec.ts`,
  `spacesManage.spec.ts`, `settingsAdminPlane.spec.ts`,
  `groupingSettings.spec.ts`, `auth.spec.ts`, `torFilter.spec.ts`,
  `ui/StyleguideView.spec.ts`, `defectsListUx.spec.ts`,
  `torGroupLevels.spec.ts`, `compareAnatomy.spec.ts`
- **Z13** New journey `web/tests/journey/product-follow-ups-batch-3.e2e.ts`
- **Z14** Six deltas (`auth-tenancy`, `web-ui-settings`, `web-ui-defects`,
  `web-ui-dashboards`, `design-system` x2, `web-ui-compare`) via rooted
  `~/.tmp-ci/pfu3-spec-logs/build-deltas.py --root`, `TOTAL lost words: 0`.

NOT TOUCHED: `TorPopover.vue`, `TorDialog.vue`, `TorFullscreen.vue`,
`TorSheet.vue`, `TorInput.vue`, `TorCodeEditor.vue`, `ui/keys.ts`,
`defects/keymap.ts`, the five pickers + value step (`TorGroupByPicker`,
`TorFilterPicker`, `TorFilterValueStep`, `RunSwitcher`, `ResultDefectLinks`,
`MilestoneCombobox`), `TestRunGroupedList.vue`, `DashboardBoardView.vue`
outside `board-draft`'s `pushLayer`, `TorMarkdownEditor.vue`, `tokens.css`,
`brand.css`.

REVIEW TIER (A10, A18, A19): code review (Go write path + `ui/layers.ts` +
web files) AND parallel UI review OWED (Items 3, 5, 6, 7 change visible
controls/hover paint/Compare layout; 1440 + 390 touch, both themes, pairs +
axe). ORDER: serialize past `fix-test-mechanics-batch-3` on
`filterGroupsEditor.spec.ts` -> Z6-Z7 (Go + OpenAPI) -> Z1-Z5 & Z8 (write P5
& P16 red-first) -> Z9-Z10 -> Z13 -> gates.

## 8. Found on the way, returned; and not taken

RETURNED WITH MEASURE, OWNER AND FOLLOW-UP SLUG:
(a) **Picker Enter-during-composition (6 excluded files):**
`TorGroupByPicker`, `TorFilterPicker`, `TorFilterValueStep`, `RunSwitcher`
(measured RED in CDP: closed under IME Enter), `ResultDefectLinks`,
`MilestoneCombobox` -> **`fix-picker-enter-composition-guard`** (owner:
picker queue).
(b) **`TorMarkdownEditor.vue` Safari/WebKit `keyCode === 229` arm:** checks
`e.isComposing` only, missing Safari/WebKit's `compositionend`-before-`keydown`
confirming-Enter road -> note (owner: markdown editor queue).
(c) **`CompareModeView` UI review P2-1 (dark row-hover wash presence):**
`1.15:1` vs rail is a house-wide `--color-row-bg-hover` token ruling ->
design-system token radar (owner: design system).
(d) **`TestRunGroupedList.vue` touch hover stick:** already landed and
archived (`fix-phone-tier-report-and-picker-defects` item 6, `ca92af70`),
verified green on tip (`rgba(0,0,0,0)`) -> closed, zero work owed.
(e) **Static scanner arm for IME input laws:** catching `<input
type="search">` and unguarded `@keydown.enter.prevent` / `@keyup.enter` on
text inputs -> **`add-ime-input-law-scanner-arm`** (owner: design-system law
scanner queue).

NOT TAKEN: promoting deleted RBAC groups' filters to `project` (scoping
leak); schema migration for `saved_filters` (unneeded: portable in-tx delete
+ `EXISTS`); sweeping unmeasured `:hover` rules in `base.css`.
