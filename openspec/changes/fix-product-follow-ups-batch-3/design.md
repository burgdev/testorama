# Design — fix-product-follow-ups-batch-3

Basis: A16 batch queued in `openspec/FOLLOWUPS.md` (2026-12-12 07:30 beat;
item anchors: 2026-12-07 10:23, 2026-12-08 01:35 & 06:51, 2026-12-11 01:01 &
01:12, 2026-12-12 06:00 & 06:16 beats) against tip `90932871`
(`design-testorama-allure-architecture`). RECORDS:
`fix-inline-cancels-composition-guard` (archived 2026-12-12 `90932871`,
design 8a/8b/8d/8e; `_work/briefs/code-review-fix-inline-cancels-composition-guard.prereview-glm54.md`
Ruling 6; `_work/briefs/ui-review-fix-inline-cancels-composition-guard.prereview-glm53.md`
Check 1b & O-1), `fix-filter-group-membership-persist` (archived 2026-12-11
`119e990c`, design 7), `fix-phone-tier-report-and-picker-defects` (archived
2026-12-11 `ca92af70`, design 6), `fix-house-picker-models-2` (archived
2026-12-11 `6ae1ba59`, UI-F2), `_work/briefs/ui-review-fix-compare-shell-contrast.prereview-glm53.md`
(P2-2 & P2-3), `_work/briefs/ui-review-fix-styleguide-390-frame.round1.md`
(N5), `_work/briefs/ui-review-fix-grouping-control-and-defect-head.round1.md`
(G2), `_work/briefs/reconfirmation-fix-no-value-groups-floor-and-legend-landed-opus.md`
(O1), `web/STYLEGUIDE.md`, `DESIGN.md`. CODE READ (symbols):
`DefectHeader.vue` (`startRename`, `saveRename`, `cancelRename`,
`onRenameEsc`), `DashboardGridEditor.vue` (`onKeydown`, `selectedId`),
`DashboardTabs.vue` (`moreQuery`, `more-search`), `DefectCasesSection.vue`
(`query`, `link-case-search`), `RunSwitcher.vue` (`rs-filter-x`),
`MilestonesTable.vue` (`commitRename`, `renameSettled`),
`FilterGroupsEditor.vue` (`commitRename`, `create`, `ungrouped`,
`groupFilters`, `assignToGroup`, `unassign`), `LabelKindRegistry.vue`
(`saveName`), `SpacesSection.vue` (`rename`), `GlobalSettingsSection.vue`
(`upsert`), `TemplateVarsEditor.vue` (`addVar`), `ResultsTreeSidebar.vue`
(`labelInputEl`, `menuOpen`), `LoginView.vue` (`submit`, `login`,
`password`, `sessionName`), `TorFilter.vue` (`onInputKeydown`,
`commitValueEdit`, `saveCurrent`, `commitRename`), `TorFilterLane.vue`
(`ops.commitValueEdit`), `web/src/api/types.ts` (`SavedFilter`),
`web/src/lib/collab.ts` (`canMaintainProject`, `myActor`),
`web/src/stores/auth.ts` (`useAuthStore`), `internal/auth/users.go`
(`UserStore.DeleteGroup`, `DeleteUser`), `internal/query/service.go`
(`FilterViewer.sees`, `FilterViewer.edits`, `listFiltersSync`,
`getFilterRow`, `CreateFilter`, `UpdateFilter`, `DeleteFilter`),
`internal/server/openapi.go` (`DELETE /api/v1/admin/groups/{id}`),
`StyleguideView.vue` (`.sg-rail-btn`), `web/src/styles/base.css`
(`.tor-row-on.tor-row-on.tor-row-on:hover`), `TorGroupLevels.vue`
(`.tgl-pick`, `.tgl-x`, `.tgl-add`, `.tgl-quick`), `TestRunGroupedList.vue`
(`.ghead-toggle`, `.gnarrow`), `CompareModeView.vue` (`.cmv-hist-row`,
`.cmv-hist-lead`, `.cmv-setbase`, `.cmv-hist-main`, `.cmv-hist-run`,
`.cmv-hist-current`, `.cmv-hist-meta`, `.cmv-hist-dims`).

THE MEASURE (clone `~/.tmp-ci/pfu3-spec`, branch `pfu3-spec`,
`web/node_modules` symlinked to worktree, no `pnpm install`). Built by hand
under `scripts/compile-slot.sh` (`GOFLAGS=-p=4 GOMAXPROCS=4`, binary sha256
`9c3efd635fccbb6e`, bundle `index-BMJda9r5.js`), served on `127.0.0.1:8983`
(`setsid nohup`, streams closed, pids recorded and stopped via
`scripts/stop-recorded-pid.sh`) in `auth=none` over clean demo seed + API
fixtures (`probe-tip.log` to `probe-tip-5.log`) and in `auth=single-admin`
over clean RBAC fixtures (`probe-rbac.log`), all under
`~/.tmp-ci/pfu3-spec-logs/`.

## 0. The batch under A16, and the measured audit

One A16 batch of small product follow-ups returned by recent reviews, one
spec, one implementation lane, one code review and one UI review (A10, A18:
Items 3, 5, 6 and 7 move pixels or responsive layout).

| Item | Surface / symbol(s) | Measured RED on tip `90932871` | Disposition |
|---|---|---|---|
| 1 | `DefectHeader` (`saveRename`, `cancelRename`) | Real Esc on edited draft fired `PATCH /defects/{id}` on unmount blur at 1440 (`cancelled-draft-1440-standalone`) & 390 (`cancelled-draft-390-sheet`) | **ABSORBED** |
| 2 | `DashboardGridEditor` (`onKeydown`) | Dirty Esc raised `unsaved-confirm` (`defaultPrevented=true`), STILL cleared `aria-current` `"true"` -> `null` | **ABSORBED** |
| 3 | `DashboardTabs` x2 (`more-search`), `DefectCasesSection` (`link-case-search`) | Full-tree grep: 3 `type="search"` left; CDP IME Esc cleared `"Extraka"` -> `""` (1440 & 390) and `"loginka"` -> `""` | **ABSORBED** |
| 4 | 18 text-input Enter commits in 11 non-picker files (audit below) | CDP IME Enter (`composing=true`) unmounted/committed/wrote/logged-in on every probed host (`PATCH`/`POST`/`PUT`, popover close, filter commit, `/login` -> `/projects`) | **ABSORBED** (pickers **RETURNED** in 8a) |
| 5 | `UserStore.DeleteGroup`, `listFiltersSync`, `getFilterRow`, `FilterGroupsEditor`, `SavedFilter` | Group delete `204` left dead `groupId` in maintainer/admin `GET /filters`, `GET/PUT /filters/{id}`; developer's `NSelect` on project filter fired `403 filter-forbidden`; type lacked `groupId`/`owner` | **ABSORBED** |
| 6 | `StyleguideView` `.sg-rail-btn`, `base.css` `.tor-row-on...:hover`, `TorGroupLevels` `.tgl-*:hover` | `TestRunGroupedList` ALREADY FIXED (`rgba(0,0,0,0)`); 390 touch tap stuck `.sg-rail-btn` (`0.13`/primary vs `0.10`/secondary light; `0.17`/primary vs `0.12`/secondary dark) & `.tgl-pick` (`oklab(.../0.121)` light, `.../0.186` dark) | **ABSORBED** (`TestRunGroupedList` untouched, 8d) |
| 7 | `CompareModeView` (history rail P2-2 & P2-3) | 390 base row: `.cmv-hist-current` (`w=65`) overflows `.cmv-hist-main` (`w=49`), overlaps `.cmv-hist-meta` by `14.0 px`, `.cmv-hist-run` `w=0`, empty `.cmv-hist-dims` steals `8 px`; `"Set as base"` wraps 2 lines (`h=38`, `nowrap=74 px` in `70 px` lead), bloating non-base rows `47 px` vs `34 px` | **ABSORBED** (P2-1 **RETURNED**, 8c) |

**Item 4 full-tree Enter audit (`web/src/`):**
- *In zone (18 bindings, 11 files, all text inputs):* `MilestonesTable` x2
  (wide & narrow `commitRename`), `DefectHeader` (`saveRename`),
  `FilterGroupsEditor` x2 (`commitRename`, `create`), `LabelKindRegistry`
  (`saveName`), `SpacesSection` (`@keyup.enter="rename"`),
  `GlobalSettingsSection` x2 (`upsert`), `TemplateVarsEditor` x3 (`addVar`),
  `ResultsTreeSidebar` (`tree-custom-label` `menuOpen = false`), `LoginView`
  x3 (`login`, `password`, `sessionName` `submit`), `TorFilter` x4
  (`onInputKeydown` raw Enter, `filter-value-edit`, `filter-save-name`,
  `filter-named-rename`), `TorFilterLane` x1 (`filter-value-edit`).
- *Excluded picker zone (RETURNED, 8a):* `TorGroupByPicker` (`onFilterKey`,
  `saveStar`), `TorFilterPicker` (`onFilterKey`), `TorFilterValueStep`
  (`addFree`), `RunSwitcher` (`onFilterKey`; measured RED in CDP: closed
  under IME Enter), `ResultDefectLinks` (`onFilterKey`), `MilestoneCombobox`
  (`onKeydown`).
- *Kept / non-editable:* `TorMarkdownEditor` (already checks `e.isComposing`;
  `229` parity noted in 8b); `TorFilter` dialog body `ctrl/meta+enter`
  chord; all button/row/card/treeitem/separator Enter handlers (zero text
  inputs: no composition can start).

## 1. Item 1: DefectHeader rename-blur save

**Measure** (`probe-tip.log`, `probe-tip-3.log`). On `/defects/{id}` at 1440
and 390, opening `defect-rename`, filling `"cancelled-draft-..."` and
pressing real Escape unmounts `defect-title-input` and triggers browser
`blur` -> `saveRename()`, which sends `PATCH /defects/{id}` renaming the
defect to the cancelled draft. On an Enter commit, unmount blur after
`editing = false` before the parent refetches `props.defect.title` can also
double-PATCH. **Ruling.** Mirror `MilestonesTable`'s `renameSettled` ref in
`DefectHeader.vue`: `startRename()` sets `renameSettled.value = false`;
`cancelRename()` sets `renameSettled.value = true` BEFORE `editing.value =
false`; `saveRename()` returns early if `renameSettled.value ||
!editing.value || saving.value`, sets `renameSettled.value = true` before
the `PATCH` (preventing duplicate unmount-blur `PATCH`es), and resets
`renameSettled.value = false` in `catch` so a failed save leaves the open
input retryable. Uncancelled click-away `blur` still commits once (matching
`MilestonesTable`, `FilterGroupsEditor`, `LabelKindRegistry`: no Save button
exists on `DefectHeader`). **Pins P1, J1.**

## 2. Item 2: DashboardGridEditor consumed Escape

**Measure** (`probe-tip.log`). On `/dashboards/{id}/edit`, moving `w1` with
`ArrowRight` marks `board-draft` dirty. Pressing Escape on focused selected
`grid-item-w1` (`aria-current="true"`) lets `layers.ts` capture-phase
`onEsc` set `defaultPrevented=true` and raise `unsaved-confirm`, yet
`DashboardGridEditor.onKeydown` ignores `e.defaultPrevented` and still
clears `selectedId` (`aria-current`: `"true"` -> `null`). On a clean board,
real Escape deselects without calling `e.preventDefault()`. **Ruling.** In
`DashboardGridEditor.vue` `onKeydown`, on `e.key === 'Escape'`: return early
if `e.defaultPrevented`; when `selectedId.value !== null`, call
`e.preventDefault()`, clear `selectedId.value = null`, and `emit('select',
null)`; when nothing is selected, return without preventing default so
Escape reaches outer rungs. **Pins P2, J2.**

## 3. Item 3: Search inputs composing clear

**Measure** (`probe-tip.log`, `probe-tip-2.log`, `probe-tip-4.log`). Exactly
three `<input type="search">` elements exist in `web/src/`: `DashboardTabs`
wide More popover (`more-search`), `DashboardTabs` 390 `TorSheet`
(`more-search`), and `DefectCasesSection` (`link-case-search`, styled by
`.dlink-box input[type='search']`). Under Chromium CDP `Input.imeSetComposition`
+ `Escape`, all three wipe typed text (`"Extraka"` -> `""`, `"loginka"` ->
`""`). **Ruling.** Switch all three inputs to `type="text"` (moving
`DefectCasesSection`'s CSS selector to a class `.dlink-search` so resting
styling stays byte-identical). Add an explicit clear verb following
`RunSwitcher`'s `rs-filter-x` pattern on each search box (`v-if="moreQuery"`
in `DashboardTabs`, `data-testid="more-search-clear"`, `aria-label="Clear
dashboard search"`; `v-if="query"` in `DefectCasesSection`,
`data-testid="link-case-search-clear"`, `aria-label="Clear case search"`):
`type="button"`, `<TorIcon name="x" :size="12" />`, clears the query and
returns focus to its `<input>`, wears `tor-hit` + `min-width: 44px` under
`@media (pointer: coarse)`, and gates `:hover` under `@media (hover: hover)`.
Empty at rest: zero resting pixels move. **Pins P3, P4, P5, J3.**

## 4. Items 4 to 7

**4.4 Item 4: Inline Enter composition guard (18 bindings, 11 files).**
Measure (`probe-tip.log` to `probe-tip-5.log`, `probe-rbac.log`): under real
CDP `Input.imeSetComposition` + `Enter` (`composing=true`), every probed
binding fired early: `MilestonesTable` wide/narrow, `FilterGroupsEditor`
rename and `LabelKindRegistry` unmounted; `DefectHeader` sent `PATCH`;
`FilterGroupsEditor` create sent `POST`; `SpacesSection` (`@keyup.enter`)
sent `PUT`; `GlobalSettingsSection` and `TemplateVarsEditor` sent `PUT`;
`ResultsTreeSidebar` closed its popover; `LoginView` sent `POST /auth/login`
and navigated to `/projects`; `TorFilter` committed `?filter=verdict==failed`,
sent `POST /filters`, and closed `filter-value-edit`. **Ruling.** Every
in-zone text-input Enter handler binds on `@keydown.enter="on...Enter"` (or
`if (e.key === 'Enter')` in `TorFilter.onInputKeydown`), with NO `.prevent`
modifier on the Vue binding (`.prevent` runs before the handler and blocks
IME confirmation) and `SpacesSection` moved off `@keyup.enter` onto
`@keydown.enter`. Each handler guards:
`if (e.isComposing || e.keyCode === 229 || e.defaultPrevented) return`, then
calls `e.preventDefault()` and runs the commit. On `LoginView` (inside
`<form @submit.prevent="submit">`), leaving the event unprevented under
composition lets the browser suppress form submit natively while real Enter
prevents double-submit. **Pins P6-P16, J4.**

**4.5 Item 5: Deleted RBAC group's stranded filters, Ungrouped select, and
`SavedFilter` type.** Measure (`probe-rbac.log`): deleting RBAC group `grp_`
answered `204`; former member `bob` got `404`, while maintainer `carol` and
`admin` still received the filter on `GET /filters`, `GET /filters/{id}`,
and `PUT /filters/{id}` with dead `groupId`. In `FilterGroupsEditor`,
developer `bob` saw an enabled `assign-<projId>` `NSelect` on a project
filter; picking a group fired `PUT` -> `403 filter-forbidden`. `SavedFilter`
in `web/src/api/types.ts` omitted `groupId` and `owner`.
**Ruling (server):** (a) `UserStore.DeleteGroup` (`internal/auth/users.go`)
runs in one transaction: `DELETE FROM groups WHERE id = ?` (if 0 rows,
return `false, nil`), then `DELETE FROM saved_filters WHERE scope = 'group'
AND group_id = ?` (fails tx on error; `filter_favorites` cascades via FK;
`personal`, `project`, and other groups' filters untouched; never widens
visibility to `project` — least privilege), commits, calls `invalidateAll()`.
(b) Read-side invariant backstop in `internal/query/service.go`
(`listFiltersSync` and `getFilterRow`): require
`AND (f.scope != 'group' OR EXISTS(SELECT 1 FROM groups g WHERE g.id =
f.group_id))`, so pre-existing stranded rows never surface on `GET /filters`
or `GET`/`PUT`/`DELETE /filters/{id}` (`404`) for any viewer, admin and
maintainer included. (c) Update `DELETE /api/v1/admin/groups/{id}`
description in `internal/server/openapi.go` and regenerate BOTH
`api/openapi-v1.json` and `docs-site/static/openapi-specs/2026-11-09.json`.
**Ruling (web):** (d) Widen `SavedFilter` (`web/src/api/types.ts`) with
`owner?: string` and `groupId?: string`. (e) In `FilterGroupsEditor.vue`,
add `canEditFilter(f: SavedFilter)` via `useAuthStore()`, `myActor` and
`canMaintainProject` (`@/lib/collab`) mirroring `FilterViewer.edits` (admin
or none-mode `anonymous` -> `true`; `scope === 'personal'` -> `!!me &&
f.owner === me`; `group`/`project`/omitted -> `canMaintainProject`; `profile
=== null` -> `false`, fail-closed). Render `<NSelect>` on ungrouped rows and
`.member-x` on member chips ONLY when `canEditFilter(f)` is true; non-editable
ungrouped rows show a quiet read-only span (`data-testid="assign-ro-<id>"`,
`"Maintainer role required"`, no em-dash), and `.ung-hint` switches to
`"Ungrouped filters (read-only: maintainer role required to organize shared
filters):"` when none are editable. **Pins G1-G4, P17, P18, J5.**

**4.6 Item 6: Touch hover stick (`fix-touch-hover-stick`).** Measure
(`probe-tip.log` to `probe-tip-3.log`, 390 touch, light & dark):
`TestRunGroupedList` is ALREADY FIXED (`bg: rgba(0, 0, 0, 0)` after tap;
untouched). Two UI-review-named sites remain RED: (a) `StyleguideView`
`.sg-rail-btn` tapped at 390 touch sticks at `bg: rgba(9,47,93,0.13)` +
`color: rgb(21,32,31)` light (`rgba(174,202,244,0.17)` + `rgb(232,238,237)`
dark) vs resting `0.10`/`rgb(70,81,79)` light (`0.12`/`rgb(184,194,193)`
dark) because BOTH `.sg-rail-btn:hover` (color/bg) AND `base.css`
`.tor-row-on.tor-row-on.tor-row-on:hover` (selected hover bg) lack
`@media (hover: hover)`; (b) `TorGroupLevels` `.tgl-pick` tapped sticks at
`oklab(0.232684 ... / 0.121)` light and `oklab(0.94428 ... / 0.186)` dark.
**Ruling.** Gate `.sg-rail-btn:hover` (`StyleguideView.vue`),
`.tor-row-on.tor-row-on.tor-row-on:hover` (`web/src/styles/base.css`,
preserving exact selector spelling for `defectsListUx.spec.ts`), and
`.tgl-pick:hover`, `.tgl-x:hover`, `.tgl-add:hover`, `.tgl-quick:hover`
(`TorGroupLevels.vue`) inside `@media (hover: hover)`. Keep every base rule
and every `:focus-visible` rule OUTSIDE `@media (hover: hover)`. Desktop
pointer hover stays byte-identical. **Pins P19-P21, J6.**

**4.7 Item 7: CompareModeView history row layout (P2-2 & P2-3).** Measure
(`probe-tip-2.log`, `probe-tip-3.log`): at 1440 & 390, `"Set as base"` wraps
2 lines (`h=38`, natural nowrap `74.0 px` in `70 px` lead), inflating
non-base rows to `47 px` vs base row `34 px`; at 390, base row
`.cmv-hist-current` (`w=65`) overflows `.cmv-hist-main` (`w=49`) and
overlaps `.cmv-hist-meta` (`x=175`) by `14.0 px` while `.cmv-hist-run` clips
to `0 px` and empty `.cmv-hist-dims` steals an `8 px` gap. **Ruling.** In
`CompareModeView.vue`: (a) `.cmv-setbase` adds `white-space: nowrap` and
`.cmv-hist-lead` widens to `78px` (single line at both widths; desktop rows
uniform `34 px`); (b) add `v-if="historyDims(h).length"` on
`.cmv-hist-dims`; (c) `.cmv-hist-main` adds `overflow: hidden`; (d) under
`@media (max-width: 640px)`, `.cmv-hist-row` sets `flex-wrap: wrap;
row-gap: 2px`, `.cmv-hist-main` takes `flex: 1 1 0; min-width: 0`, and
`.cmv-hist-meta` and `.cmv-hist-dims` take `flex-basis: 100%; padding-left:
calc(78px + 16px + 16px)` (`.cmv-hist-dims` also `flex-wrap: wrap`), giving
`.cmv-hist-main` `260 px` on line 1 (readable `.cmv-hist-run` + unclipped
`"this attempt"`) and `.cmv-hist-meta` line 2 with `0 px` overlap. All
contrast rules (`statusContrast.spec.ts`, `compareAnatomy.spec.ts`, L21)
stay untouched. **Pins P22, J7.**

## 5. Pins and the mutants that red them

| # | Item / Site | Tier | The pin (written red-first) | Red (the mutant) |
|---|---|---|---|---|
| P1 | 1: `DefectHeader` | unit (`defectsHeaderFx.spec.ts`) | Edited draft + real Escape + unmount `blur` sends 0 `PATCH` (RED on tip); Enter + unmount `blur` sends 1 `PATCH`; uncancelled `blur` sends 1 `PATCH`; failed `PATCH` stays retryable | `renameSettled` dropped on `cancelRename` or `saveRename`, or not cleared in `catch` |
| P2 | 2: `DashboardGridEditor` | unit (`dashboardKeyboardUndo.spec.ts`) | Consumed Escape (`defaultPrevented: true`) keeps `aria-current="true"` and emits no `select(null)` (RED on tip); unconsumed Escape deselects and sets `defaultPrevented: true`; nothing selected leaves `defaultPrevented: false` | `e.defaultPrevented` guard or `e.preventDefault()` dropped in `onKeydown` |
| P3 | 3: `DashboardTabs` x2 | unit (`dashboardTabs.spec.ts`) | Wide & narrow `more-search` carry `type="text"` (RED on tip); `more-search-clear` absent when empty, visible when filled, clears `moreQuery` and refocuses input | `type="search"` restored on either template, or clear verb dropped |
| P4 | 3: `DefectCasesSection` | unit (`defectsFloorsFx.spec.ts`) | `link-case-search` carries `type="text"` + `.dlink-search` styling (RED on tip); `link-case-search-clear` clears `query` and refocuses input | `type="search"` restored, `.dlink-search` selector left as `input[type='search']`, or clear verb dropped |
| P5 | 3: Tree search law | unit (`dashboardTabs.spec.ts`) | Zero `<input ... type="search">` across all `web/src/**/*.vue` outside comments (RED on tip naming 3 sites) | Any `<input type="search">` restored in `web/src/` |
| P6-P15 | 4: Enter guards (10 hosts) | unit (each host's home spec: `milestones.spec.ts`, `defectsHeaderFx.spec.ts`, `filterGroupsEditor.spec.ts`, `labelKinds.spec.ts`, `spacesManage.spec.ts`, `settingsAdminPlane.spec.ts` x2, `groupingSettings.spec.ts`, `auth.spec.ts`, `torFilter.spec.ts` covering `TorFilter` x4 + `TorFilterLane`) | Each host ignores `isComposing: true`, `keyCode === 229`, and `defaultPrevented: true` Enter (stays mounted / 0 writes / unprevented; `SpacesSection` also ignores `keyup` Enter; RED on tip); real uncomposed Enter commits and marks `defaultPrevented` | `e.isComposing`, `e.keyCode === 229`, `e.defaultPrevented`, or `e.preventDefault()` dropped, `.prevent` restored on binding, or `@keyup.enter` restored on `SpacesSection` |
| P16 | 4: Enter source law | unit (`milestones.spec.ts`, red-first before edits) | None of the 11 in-zone files binds `@keydown.enter.prevent` (on text inputs) or `@keyup.enter` outside comments (RED on tip for all 11) | `.prevent` or `@keyup.enter` restored on any governed template |
| G1 | 5: `DeleteGroup` cascade | Go unit (`internal/auth/users_test.go`) | Deleting RBAC group removes its `scope='group'` `saved_filters` and `filter_favorites` in-tx; leaves `personal`, `project`, and other groups' filters untouched (RED on tip: row survives) | In-tx `DELETE FROM saved_filters` dropped |
| G2 | 5: Stranded read backstop | Go unit (`internal/query/filter_scope_group_test.go`) | Direct-inserted `scope='group'` row with missing `group_id` absent from `ListFilters` and `404` on `GetFilter`/`UpdateFilter`/`DeleteFilter` for member, maintainer, and admin (RED on tip: maintainer/admin see dead `groupId`) | `EXISTS(SELECT 1 FROM groups ...)` dropped from `listFiltersSync` or `getFilterRow` |
| G3 | 5: End-to-end RBAC delete | Go IT (`internal/server/it_filter_scope_group_test.go`) | `DELETE /api/v1/admin/groups/{id}` -> `204`; member, maintainer & admin `GET /filters` omit it; `GET`/`PUT`/`DELETE /filters/{id}` -> `404`; other scopes intact (RED on tip) | Cascade or read backstop dropped |
| G4 | 5: OpenAPI + docs parity | Go unit (`internal/server/openapi_test.go`) | `DELETE /api/v1/admin/groups/{id}` declares group-scoped filter cascade; `api/openapi-v1.json` & `docs-site/static/openapi-specs/2026-11-09.json` match generated spec | Description left stale or docs copy out of sync |
| P17 | 5: `SavedFilter` + `FilterGroupsEditor` | unit (`filterGroupsEditor.spec.ts`) | Typecheck accepts `groupId`/`owner` on `SavedFilter`; developer sees `NSelect` & `.member-x` ONLY on own `personal` filter and `assign-ro-*` on `project`/`group` filters (RED on tip); maintainer sees shared + own personal; admin/anonymous sees all; `profile === null` fails closed | `canEditFilter` dropped from `NSelect` or `.member-x`, or `null` profile fails open |
| P18 | 5: Standing wire guards | unit (`filterGroupsEditor.spec.ts`) | W1-W5 & F-unit stay green with `beforeEach` seeding `auth.profile = { kind: 'anonymous' }` | Regression in membership wire or coarse floor |
| P19-P21 | 6: Touch hover source pins | unit (`ui/StyleguideView.spec.ts`, `defectsListUx.spec.ts`, `torGroupLevels.spec.ts`) | `.sg-rail-btn:hover`, `.tor-row-on.tor-row-on.tor-row-on:hover`, and `.tgl-{pick,x,add,quick}:hover` sit inside `@media (hover: hover)`; base rules and `:focus-visible` rules sit OUTSIDE (RED on tip) | `@media (hover: hover)` dropped, or base / `:focus-visible` wrapped inside it |
| P22 | 7: Compare layout source pin | unit (`compareAnatomy.spec.ts`) | `.cmv-setbase` declares `white-space: nowrap`, `.cmv-hist-lead` `78px`, `.cmv-hist-main` `overflow: hidden`, `.cmv-hist-dims` wears `v-if`, `@media (max-width: 640px)` wraps `.cmv-hist-meta` (RED on tip); all standing contrast/anatomy cells green | Any layout declaration or `v-if` dropped |
| J1-J7 | Items 1-7 live | journey (`web/tests/journey/product-follow-ups-batch-3.e2e.ts`) | J1 `DefectHeader` 1440+390 real Esc on edited draft: 0 `PATCH`, title kept; J2 dirty board grid Esc: `unsaved-confirm` opens AND `aria-current="true"` kept; J3 3 `type="text"` searches keep text under CDP IME Esc + clear verb works; J4 CDP IME Enter on renames/settings/sidebar/filter/login commits nothing, real Enter commits; J5 RBAC server/web developer sees read-only caption on shared filter; J6 390 touch tap on `.sg-rail-btn` & `.tgl-pick` keeps resting paint (both themes) + 1440 mouse hover paints & clears; J7 1440+390 Compare history: `"Set as base"` 1 line, 390 base row `0 px` overlap & `.cmv-hist-run` `w > 0`, page `<= 390` | Reverting each item's fix reds its J cell |

## 6. Hazards

1. **Keymap Escape & Enter laws (Vue `.prevent` & `@keyup.enter`):** Vue's
   `@keydown.enter.prevent` calls `e.preventDefault()` BEFORE the handler,
   breaking IME confirmation; `@keyup.enter` runs AFTER `compositionend`
   clears `isComposing`. Always drop `.prevent`, bind on `keydown`, check
   `e.isComposing || e.keyCode === 229 || e.defaultPrevented`, then call
   `e.preventDefault()` on commit. On `LoginView`, unprevented IME Enter lets
   `<form @submit.prevent>` stay natively suppressed during composition.
2. **`DashboardGridEditor` vs `DashboardBoardView` `.leave-bar`:**
   `DashboardGridEditor` MUST check `e.defaultPrevented` on Escape, whereas
   `DashboardBoardView`'s button-only `.leave-bar` (`keepEditing`) MUST stay
   untouched (`board-draft` already marks `defaultPrevented: true`).
3. **RBAC scoping & fail-closed auth store:** Never promote a deleted
   group's saved filters to `project` (visibility leak). In
   `FilterGroupsEditor`, `canEditFilter` fails closed when `auth.profile ===
   null`; update `filterGroupsEditor.spec.ts`'s `beforeEach` to seed
   `anonymous` so W1-W5 test the unlocked posture while new pins test every
   role plus `null`. Also re-cut BOTH `api/openapi-v1.json` AND
   `docs-site/static/openapi-specs/2026-11-09.json` so `just docs build`
   never drifts (2026-12-12 03:08 beat lesson).
4. **Touch hover `:focus-visible` & `base.css` `.tor-row-on` cascade:**
   Splitting `.tgl-*:hover` from `:focus-visible` MUST keep `:focus-visible`
   outside `@media (hover: hover)` (otherwise keyboard focus paint vanishes
   on touch-primary devices). In `base.css`, keep the exact selector
   `.tor-row-on.tor-row-on.tor-row-on:hover {` inside `@media (hover: hover)`
   so `defectsListUx.spec.ts` stays green and specificity (`0,4,0`) stays
   intact on fine pointers.
5. **CompareModeView contrast/anatomy pins & coarse floor:** Do NOT reorder
   or alter `.cmv-hist-row:hover`, `.cmv-hist-row.target`, `.cmv-setbase`
   color/background rules, or the 8-line grouped secondary-color rule
   (`statusContrast.spec.ts`, `compareAnatomy.spec.ts`, L21). Use ONLY
   `@media (max-width: 640px)` (`token-lint.sh`).
6. **DefectCasesSection selector & clear-verb touch floor:** Switching
   `DefectCasesSection` to `type="text"` orphans `.dlink-box
   input[type='search']` unless renamed to `.dlink-search`. Both new clear
   verbs wear `tor-hit` + coarse `min-width: 44px` and `@media (hover: hover)`.
7. **jsdom `cancelable: true` & CDP timing:** jsdom ignores `preventDefault()`
   unless `cancelable: true`; test `keyCode: 229` via `Object.defineProperty`
   (or init); Chromium IME journeys use real CDP `Input.imeSetComposition`.

## 7. Zones, deltas, review tier, and order

FOURTEEN ZONES:
- **Z1** `web/src/components/defects/DefectHeader.vue` (Items 1 & 4)
- **Z2** `web/src/components/dashboards/DashboardGridEditor.vue` (Item 2)
- **Z3** `web/src/components/dashboards/DashboardTabs.vue`,
  `web/src/components/defects/DefectCasesSection.vue` (Item 3)
- **Z4** `web/src/components/milestones/MilestonesTable.vue`,
  `web/src/components/settings/LabelKindRegistry.vue`,
  `web/src/components/settings/SpacesSection.vue`,
  `web/src/components/settings/GlobalSettingsSection.vue`,
  `web/src/components/settings/TemplateVarsEditor.vue`,
  `web/src/components/report/ResultsTreeSidebar.vue`,
  `web/src/views/LoginView.vue` (Item 4)
- **Z5** `web/src/components/filter/TorFilter.vue` (4 text-input Enter
  handlers alone), `web/src/components/filter/TorFilterLane.vue`
  (`filter-value-edit` Enter alone) (Item 4)
- **Z6** `internal/auth/users.go` (`DeleteGroup`),
  `internal/query/service.go` (`listFiltersSync`, `getFilterRow`) (Item 5A)
- **Z7** `internal/server/openapi.go`, `api/openapi-v1.json`,
  `docs-site/static/openapi-specs/2026-11-09.json` (Item 5A docs)
- **Z8** `web/src/api/types.ts` (`SavedFilter`),
  `web/src/components/settings/FilterGroupsEditor.vue` (Items 4 & 5B/5C)
- **Z9** `web/src/views/StyleguideView.vue`, `web/src/styles/base.css`
  (`.tor-row-on...:hover` alone),
  `web/src/components/filter/TorGroupLevels.vue` (`:hover` split alone)
  (Item 6)
- **Z10** `web/src/views/CompareModeView.vue` (history row layout alone)
  (Item 7)
- **Z11** Go tests: `internal/auth/users_test.go`,
  `internal/query/filter_scope_group_test.go`,
  `internal/server/it_filter_scope_group_test.go`,
  `internal/server/openapi_test.go`
- **Z12** Web unit specs: `defectsHeaderFx.spec.ts`,
  `dashboardKeyboardUndo.spec.ts`, `dashboardTabs.spec.ts`,
  `defectsFloorsFx.spec.ts`, `milestones.spec.ts`,
  `filterGroupsEditor.spec.ts`, `labelKinds.spec.ts`, `spacesManage.spec.ts`,
  `settingsAdminPlane.spec.ts`, `groupingSettings.spec.ts`, `auth.spec.ts`,
  `torFilter.spec.ts`, `ui/StyleguideView.spec.ts`, `defectsListUx.spec.ts`,
  `torGroupLevels.spec.ts`, `compareAnatomy.spec.ts`
- **Z13** New journey `web/tests/journey/product-follow-ups-batch-3.e2e.ts`
- **Z14** Six deltas (`auth-tenancy`, `web-ui-settings`, `web-ui-defects`,
  `web-ui-dashboards`, `design-system` x2, `web-ui-compare`) via rooted
  `~/.tmp-ci/pfu3-spec-logs/build-deltas.py --root`, `TOTAL lost words: 0`.

NOT TOUCHED: `ui/TorPopover.vue`, `ui/TorDialog.vue`, `ui/TorFullscreen.vue`,
`ui/TorSheet.vue`, `ui/TorInput.vue`, `ui/TorCodeEditor.vue`, `ui/layers.ts`,
`ui/keys.ts`, `defects/keymap.ts`, the five pickers + value step
(`TorGroupByPicker`, `TorFilterPicker`, `TorFilterValueStep`, `RunSwitcher`,
`ResultDefectLinks`, `MilestoneCombobox`), `TestRunGroupedList.vue`,
`DashboardBoardView.vue`, `TorMarkdownEditor.vue`, `tokens.css`, `brand.css`.

REVIEW TIER (A10, A18, A19): code review (Go write path + 18 web files) AND
parallel UI review OWED (Items 3, 5, 6, 7 change visible controls/touch hover
paint/responsive Compare layout; 1440 + 390 touch, both themes, before/after
pairs + axe). ORDER: Z6-Z7 (Go + OpenAPI) -> Z1-Z5 & Z8 (IME/Esc/RBAC web;
write P5 & P16 red-first before editing) -> Z9-Z10 (touch hover & Compare) ->
Z13 (journeys) -> gates.

## 8. Found on the way, returned; and not taken

RETURNED WITH MEASURE, OWNER AND FOLLOW-UP SLUG:
(a) **Picker Enter-during-composition (6 excluded files):**
`TorGroupByPicker` (`onFilterKey`, `saveStar`), `TorFilterPicker`
(`onFilterKey`), `TorFilterValueStep` (`addFree`), `RunSwitcher`
(`onFilterKey`; measured RED in CDP: closed under IME Enter),
`ResultDefectLinks` (`onFilterKey`), `MilestoneCombobox` (`onKeydown`) —
outside this batch's picker-excluded zone -> follow-up
**`fix-picker-enter-composition-guard`** (owner: picker queue).
(b) **`TorMarkdownEditor.vue` `keyCode === 229` parity:** already checks
`e.isComposing` (green under CDP); optional legacy `keyCode === 229` parity
-> note (owner: markdown editor queue).
(c) **`CompareModeView` UI review P2-1 (dark row-hover wash presence):**
`1.15:1` vs rail is a house-wide `--color-row-bg-hover` token ruling ->
stays with design-system token radar (owner: design system).
(d) **`TestRunGroupedList.vue` touch hover stick:** already landed and
archived in `fix-phone-tier-report-and-picker-defects` item 6 (`ca92af70`),
re-verified green on tip `90932871` (`rgba(0,0,0,0)` after 390 touch tap) ->
closed, zero work owed.
(e) **Static scanner arm for IME input laws:** catching `<input
type="search">` and unguarded `@keydown.enter.prevent` / `@keyup.enter` on
text inputs -> follow-up **`add-ime-input-law-scanner-arm`** (owner:
design-system law scanner queue).

NOT TAKEN: promoting deleted RBAC groups' saved filters to `project` scope
(security/scoping leak); adding a schema migration for `saved_filters`
(unneeded: atomic in-tx delete + `EXISTS` backstop is portable across SQLite
and Postgres); sweeping unmeasured `:hover` rules across `base.css` (class
grows by measurement alone).
