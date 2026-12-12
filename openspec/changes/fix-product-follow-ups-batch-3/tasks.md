# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): "Spec, review, apply, check, commit,
review, check, commit". THE BATCH LAW (A16 to A19): ONE lane implements
every item as ONE batch over one zone map (design 7), each item keeping its
own red-first pins and named mutants; the spec is reviewed before
implementation; implementers never commit (the master lands by strict
pathspec and re-checks the committed tree, A17). An item that outgrows its
brief STOPS and returns to the master; never widen a zone on your own call.
Commands go through `just dev`, never raw `npm` or `pnpm`; never run an
install through a symlinked `web/node_modules`; heavy Go runs under
`scripts/compile-slot.sh` with `GOFLAGS=-p=4 GOMAXPROCS=4`; `dev lint` runs
ONCE at the end. Symbols, not line numbers (A4); test mechanics are the
implementer's. SHARED-FILE SERIALIZATION (Hard Rule 3, round-1 F4):
`web/tests/filterGroupsEditor.spec.ts` overlaps in-flight
`fix-test-mechanics-batch-3` (Item 4: 1-line void-await drop on
`del.click()`); never run both implementation lanes in parallel — either
`fix-test-mechanics-batch-3` lands first and this lane rebases, or this lane
opens only after explicit single-owner handoff from the master. ORDER:
serialize past `fix-test-mechanics-batch-3` on `filterGroupsEditor.spec.ts`
-> Z6-Z7 (Go + OpenAPI) -> Z1-Z5 & Z8 (IME/Esc/RBAC web; write P5 & P16
red-first before editing) -> Z9-Z10 (touch hover & Compare) -> Z13
(journeys) -> gates.

## 0. The spec lane (done before this spec's approval)

- [x] 0.1 Full-tree audits on tip `90932871`: all `<input type="search">`
      in `web/src/` (3 remaining), all `.enter` / `key === 'Enter'`
      bindings (18 in-zone text-input commits across 11 files; 6 picker
      files excluded & returned), all earlier UI-review-named
      touch-hover-stick sites (`TestRunGroupedList` verified already fixed;
      `StyleguideView` + `base.css` `.tor-row-on` + `TorGroupLevels` red),
      and CompareModeView P2-2 & P2-3.
- [x] 0.2 Measured every item live on tip `90932871` (built binary sha256
      `9c3efd635fccbb6e`, bundle `index-BMJda9r5.js`, scratch servers on
      `127.0.0.1:8983` under `auth=none` and `auth=single-admin`, stopped
      via `scripts/stop-recorded-pid.sh`): real Chromium CDP
      `Input.imeSetComposition` probes (`probe-tip.log` to
      `probe-tip-5.log`) and live RBAC API + browser probes
      (`probe-rbac.log`) under `~/.tmp-ci/pfu3-spec-logs/`, plus round-1
      review live proofs (`probe-review.log`, `probe-review-2.log`,
      `probe-login-timing.log`) under `~/.tmp-ci/pfu3-review-glm54-logs/`.
- [x] 0.3 Cut all six deltas (seven MODIFIED requirement blocks:
      `auth-tenancy`, `web-ui-settings`, `web-ui-defects`,
      `web-ui-dashboards`, `design-system` x2, `web-ui-compare`, updated in
      round-1 fix round for `escOnlyWhenDirty`, `LoginView`
      `imeSubmitGuard`, Safari/WebKit `229`, clear-verb CSS, and Compare
      `24px` status width) from the current main specs via rooted
      `~/.tmp-ci/pfu3-spec-logs/build-deltas.py --root`: `TOTAL lost words:
      0`, `--check` green.

## 1. Z6-Z7 & Z11: Item 5A — RBAC group delete cascade & stranded-filter backstop (Go + OpenAPI)

- [ ] 1.1 Write Go pins G1 (`internal/auth/users_test.go`: `DeleteGroup`
      removes `scope='group'` `saved_filters` + `filter_favorites`, keeps
      `personal`, `project`, and other groups' filters), G2
      (`internal/query/filter_scope_group_test.go`: direct-inserted
      stranded `scope='group'` filter with missing `group_id` absent from
      `ListFilters` and `404` on `GetFilter`/`UpdateFilter`/`DeleteFilter`
      for member, maintainer, and admin), G3
      (`internal/server/it_filter_scope_group_test.go`: end-to-end
      `DELETE /api/v1/admin/groups/{id}` -> `204`, absent from every
      viewer's `GET /filters`, `404` on `GET`/`PUT`/`DELETE /filters/{id}`),
      and G4 (`internal/server/openapi_test.go`: `DELETE /admin/groups/{id}`
      description states group-scoped filter cascade and both JSON copies
      match). Read G1-G4 RED on tip.
- [ ] 1.2 In `internal/auth/users.go` (`UserStore.DeleteGroup`), wrap
      `DELETE FROM groups WHERE id = ?` and `DELETE FROM saved_filters
      WHERE scope = 'group' AND group_id = ?` in one transaction (fail tx
      on sweep error; return `false, nil` when group row absent; call
      `s.invalidateAll()` after commit).
- [ ] 1.3 In `internal/query/service.go` (`listFiltersSync` and
      `getFilterRow`), add the portable read-side invariant backstop
      `AND (f.scope != 'group' OR EXISTS(SELECT 1 FROM groups g WHERE g.id
      = f.group_id))`.
- [ ] 1.4 In `internal/server/openapi.go`, update `DELETE
      /api/v1/admin/groups/{id}` description to state that memberships,
      role assignments, and group-scoped saved filters cascade; regenerate
      `api/openapi-v1.json` via `just dev openapi` AND update
      `docs-site/static/openapi-specs/2026-11-09.json` to match.
- [ ] 1.5 Verify G1-G4 and focused Go packages (`internal/auth`,
      `internal/query`, `internal/server` filter/openapi tests) green under
      `scripts/compile-slot.sh`; verify both mutants (in-tx `saved_filters`
      delete dropped; `EXISTS(groups)` backstop dropped from each reader)
      red their pins.

## 2. Z1-Z2 & Z12: Items 1 & 2 — DefectHeader blur save & DashboardGridEditor consumed Escape

- [ ] 2.1 Write pin P1 in `web/tests/defectsHeaderFx.spec.ts` (edited draft
      + real Escape + unmount `blur` sends 0 `PATCH`; Enter + unmount
      `blur` sends 1 `PATCH`; uncancelled click-away `blur` sends 1
      `PATCH`; failed `PATCH` leaves input retryable). Read P1 RED on tip.
- [ ] 2.2 In `web/src/components/defects/DefectHeader.vue`, add
      `renameSettled` (`startRename` resets to `false`; `cancelRename` sets
      `true` BEFORE `editing = false`; `saveRename` guards
      `renameSettled || !editing || saving`, sets `renameSettled = true`
      before `PATCH`, and resets `false` in `catch`).
- [ ] 2.3 Write pin P2a in `web/tests/ui/layers.spec.ts` (clean
      `escOnlyWhenDirty: true` layer leaves cancelable Escape unprevented
      and calls neither `close` nor `onDirtyAsk`; dirty marks
      `defaultPrevented: true` and calls `onDirtyAsk`; a standard popover or
      dialog stacked above it still consumes Escape and closes) and pin P2b
      in `web/tests/dashboardKeyboardUndo.spec.ts` (consumed Escape
      `defaultPrevented: true` keeps `aria-current="true"` and emits no
      `select(null)`; unconsumed Escape deselects and sets
      `defaultPrevented: true`; nothing selected leaves `defaultPrevented:
      false`). Read P2a and P2b RED on tip.
- [ ] 2.4 In `web/src/components/ui/layers.ts`, add optional
      `escOnlyWhenDirty?: boolean` to `LayerOptions` / `LayerEntry` (copied
      in `pushLayer`) and return early in `onEsc` when
      `top.escOnlyWhenDirty && !(top.dirty && top.dirty())` BEFORE
      `event.preventDefault()` and `top.close()` (every other layer caller
      — `TorDialog`, `TorSheet`, `TorFullscreen`, `TorPopover` — untouched);
      in `web/src/views/DashboardBoardView.vue`, pass
      `escOnlyWhenDirty: true` on `board-draft`'s `pushLayer` (`.leave-bar`
      `keepEditing` untouched); in
      `web/src/components/dashboards/DashboardGridEditor.vue` (`onKeydown`),
      return early on `e.defaultPrevented` in the Escape branch and call
      `e.preventDefault()` when `selectedId.value !== null` before clearing
      and emitting `select(null)`.
- [ ] 2.5 Verify P1, P2a, P2b, `ui/layers.spec.ts`, `dashboardsUxOverhaul.spec.ts`,
      and standing tests green; verify mutants (`renameSettled` dropped on
      cancel/commit or not reset in `catch`; `escOnlyWhenDirty` check or
      `dirty()` dropped in `onEsc`; `escOnlyWhenDirty: true` dropped on
      `board-draft`; `e.defaultPrevented` or `e.preventDefault()` dropped
      in `DashboardGridEditor.onKeydown`) red their pins.

## 3. Z3 & Z12: Item 3 — Remaining `type="search"` inputs & clear verbs

- [ ] 3.1 Write pins P3 & P5 in `web/tests/dashboardTabs.spec.ts` (`more-search`
      wide & narrow carry `type="text"`, `more-search-clear` absent when
      empty, clears `moreQuery` and refocuses input when filled, plus source
      assertions that `more-search-clear` wears `.tor-hit`, `@media
      (pointer: coarse)` `min-width: 44px`, and `@media (hover: hover)` on
      its `:hover`; tree pin P5 asserts zero `<input ... type="search">`
      across `web/src/**/*.vue` outside comments) and P4 in
      `web/tests/defectsFloorsFx.spec.ts` (`link-case-search` carries
      `type="text"` + `.dlink-search` styling, `link-case-search-clear`
      clears `query` and refocuses input, plus source assertions for
      `.tor-hit`, `@media (pointer: coarse)` `min-width: 44px`, and
      `@media (hover: hover)`). Read P3-P5 RED on tip.
- [ ] 3.2 Update `web/src/components/dashboards/DashboardTabs.vue` (both
      `more-search` inputs) and
      `web/src/components/defects/DefectCasesSection.vue`
      (`link-case-search`, updating `.dlink-box input[type='search']` to
      `.dlink-search`) to `type="text"` with explicit `RunSwitcher`-pattern
      clear verbs (`v-if` when non-empty, `type="button"`, accessible
      `aria-label`, focus returned to input, `.tor-hit` + coarse
      `min-width: 44px`, `:hover` under `@media (hover: hover)`).
- [ ] 3.3 Verify P3-P5 and standing tests green; verify mutants
      (`type="search"` restored on any of the 3 sites, clear verb dropped,
      `.dlink-search` selector left stale, or `.tor-hit` / `@media (pointer:
      coarse)` `min-width: 44px` / `@media (hover: hover)` dropped on either
      clear verb) red their pins.

## 4. Z1, Z4, Z5, Z8 & Z12: Item 4 — Inline Enter composition guard (18 bindings, 11 files)

- [ ] 4.1 BEFORE editing any Enter binding, write source-law pin P16 in
      `web/tests/milestones.spec.ts` verifying none of the 11 in-zone files
      binds `@keydown.enter.prevent` on text inputs or `@keyup.enter`
      outside comments. Read P16 RED across all 11 files on tip.
- [ ] 4.2 Write unit pins P6-P15 in each host's home spec
      (`milestones.spec.ts`, `defectsHeaderFx.spec.ts`,
      `filterGroupsEditor.spec.ts`, `labelKinds.spec.ts`,
      `spacesManage.spec.ts`, `settingsAdminPlane.spec.ts` for
      `GlobalSettingsSection` & `TemplateVarsEditor`,
      `groupingSettings.spec.ts` for `ResultsTreeSidebar`, `auth.spec.ts`
      for `LoginView` `P14`, `torFilter.spec.ts` for `TorFilter` x4 &
      `TorFilterLane`): each ignores `isComposing: true`, `keyCode === 229`,
      and `defaultPrevented: true` Enter (leaving event unprevented and
      emitting zero writes/navigations; `SpacesSection` also ignores
      `keyup` Enter; `P14` on `LoginView` also dispatches `<form>` `submit`
      in the same tick / after microtasks and verifies 0 `POST /auth/login`
      while real Enter submits once and clicking Sign-in after a macrotask
      submits once), while real uncomposed Enter commits and sets
      `defaultPrevented`. Read P6-P15 RED on tip.
- [ ] 4.3 Update all 18 text-input Enter bindings across Z1, Z4, Z5 and Z8
      to `@keydown.enter="on...Enter"` (dropping `.prevent` from Vue
      bindings, moving `SpacesSection` off `@keyup.enter` onto
      `@keydown.enter`, and guarding `TorFilter.onInputKeydown`'s Enter
      branch) with `if (e.isComposing || e.keyCode === 229 ||
      e.defaultPrevented) return; e.preventDefault(); <commit>`. In
      `LoginView.vue`, when `onInputEnter` stands down, leave `keydown`
      unprevented for the OS IME and arm a macrotask-scoped
      `imeSubmitGuard` (`setTimeout(() => { imeSubmitGuard = false }, 0)`,
      never `queueMicrotask`, cleared in `onBeforeUnmount`) checked by
      `<form @submit.prevent="onFormSubmit">`.
- [ ] 4.4 Verify P6-P16 and all standing tests green; verify mutants
      (`e.isComposing`, `e.keyCode === 229`, `e.defaultPrevented`, or
      `e.preventDefault()` dropped; `imeSubmitGuard` dropped or narrowed to
      `queueMicrotask` on `LoginView`; `.prevent` or `@keyup.enter`
      restored) red their pins.

## 5. Z8 & Z12: Item 5B/5C — `SavedFilter` type & `FilterGroupsEditor` edit-rights gate

- [ ] 5.1 Widen `SavedFilter` in `web/src/api/types.ts` with optional
      `owner?: string` and `groupId?: string`.
- [ ] 5.2 In `web/tests/filterGroupsEditor.spec.ts`, seed
      `useAuthStore().profile = { kind: 'anonymous' }` in `beforeEach` (so
      standing W1-W5 remain green under `auth=none`) and write pin P17
      covering developer (own personal editable; project, group, foreign
      personal show `assign-ro-*` with no `NSelect` and chips render
      without `.member-x`), maintainer (shared + own personal editable;
      foreign personal read-only), admin/anonymous (all editable), and
      `profile === null` (fail-closed). Read P17 RED on tip.
- [ ] 5.3 In `web/src/components/settings/FilterGroupsEditor.vue`, add
      `canEditFilter(f: SavedFilter)` using `useAuthStore()`, `myActor` and
      `canMaintainProject` (`@/lib/collab`); gate `<NSelect>` and
      `.member-x` on `canEditFilter`; render quiet read-only caption
      (`data-testid="assign-ro-<id>"`, `"Maintainer role required"`) when
      non-editable and update `.ung-hint` when no ungrouped filter is
      editable.
- [ ] 5.4 Verify P17, P18 (W1-W5 & F-unit), and `vue-tsc` green; verify
      mutants (`canEditFilter` dropped from `NSelect` or `.member-x`, or
      `null` profile failing open) red P17.

## 6. Z9-Z10 & Z12: Items 6 & 7 — Touch hover stick & CompareModeView history row layout

- [ ] 6.1 Write source pins P19 (`web/tests/ui/StyleguideView.spec.ts`),
      P20 (`web/tests/defectsListUx.spec.ts`), and P21
      (`web/tests/torGroupLevels.spec.ts`) asserting `.sg-rail-btn:hover`,
      `.tor-row-on.tor-row-on.tor-row-on:hover`, and
      `.tgl-{pick,x,add,quick}:hover` sit inside `@media (hover: hover)`
      while every base rule and `:focus-visible` rule sits OUTSIDE it. Read
      P19-P21 RED on tip.
- [ ] 6.2 Gate `.sg-rail-btn:hover` (`StyleguideView.vue`),
      `.tor-row-on.tor-row-on.tor-row-on:hover` (`web/src/styles/base.css`,
      preserving exact selector text), and `.tgl-{pick,x,add,quick}:hover`
      (`TorGroupLevels.vue`, splitting `:focus-visible` outside) inside
      `@media (hover: hover)`.
- [ ] 6.3 Write source pin P22 in `web/tests/compareAnatomy.spec.ts`
      asserting `.cmv-setbase` `white-space: nowrap`, `.cmv-hist-lead`
      `78px`, `.cmv-hist-main` `overflow: hidden`, `.cmv-hist-dims` `v-if`,
      and `@media (max-width: 640px)` wrap of `.cmv-hist-meta` with
      `padding-left: calc(78px + 16px + 24px)`. Read P22 RED on tip.
- [ ] 6.4 Update `web/src/views/CompareModeView.vue` with the P2-2 and P2-3
      fixes (`padding-left: calc(78px + 16px + 24px)` aligning `.cmv-hist-meta`
      and `.cmv-hist-dims` flush under `.cmv-hist-main`, keeping every
      contrast rule and the 8-line grouped secondary rule untouched).
- [ ] 6.5 Verify P19-P22, `statusContrast.spec.ts`, `compareAnatomy.spec.ts`,
      and `designSystemLaw.spec.ts` green; verify mutants (dropping
      `@media (hover: hover)`, wrapping base/`:focus-visible` inside it, or
      dropping any Compare layout rule/`v-if`) red their pins.

## 7. Z13: Journey cells (Chromium CDP, 1440 & 390 touch, light & dark)

- [ ] 7.1 Create `web/tests/journey/product-follow-ups-batch-3.e2e.ts` with
      cells J1-J7:
      - J1: `DefectHeader` 1440 + 390 edited draft + real Escape sends 0
        `PATCH` and preserves original title on reload.
      - J2: Clean `DashboardGridEditor` focused widget + real Escape
        deselects (`board-draft` `escOnlyWhenDirty: true` leaves key
        unconsumed); dirty `DashboardGridEditor` focused widget + real
        Escape raises `unsaved-confirm` AND keeps `aria-current="true"`.
      - J3: All 3 `type="text"` search inputs (`DashboardTabs` 1440 & 390,
        `DefectCasesSection`) keep text under CDP IME Escape, and each
        clear verb empties and refocuses its input.
      - J4: Real CDP `Input.imeSetComposition` + `Enter` across inline
        renames, settings forms, `ResultsTreeSidebar`, `TorFilter`, and
        `LoginView` (via `page.route` mocking `/api/v1/me` 401,
        `/api/v1/auth/sessions` 401, and spying on `/api/v1/auth/login`)
        leaves inputs mounted with 0 writes/submits; real uncomposed Enter
        commits.
      - J5: `FilterGroupsEditor` developer/read-only UI under `auth=none`
        journey server via `page.route` (`/api/v1/me` returning a developer
        profile without `project-settings:write` + project/group/personal
        filters fixture: `assign-ro-*` with no `NSelect` on shared filters,
        `NSelect` + `.member-x` on own personal filter; Go integration test
        `G3` owns live `auth=single-admin` HTTP `DELETE /admin/groups/{id}`
        cascade verification because `auth=none` answers `503`).
      - J6: 390 touch tap on `/_styleguide` `.sg-rail-btn` and grouped runs
        `.tgl-pick` keeps resting paint in both themes (light `0.10` /
        dark `0.12` on `.sg-rail-btn`, transparent on `.tgl-pick`), while
        1440 mouse hover paints and leaving clears.
      - J7: Compare history at 1440 & 390 in both themes: `"Set as base"`
        renders on 1 line, 390 base row has `0 px` overlap between
        `.cmv-hist-current` and `.cmv-hist-meta`, `.cmv-hist-run` width >
        0, page width <= 390, and axe color-contrast reports 0 violations.
- [ ] 7.2 Read J1-J7 RED on the tip build and GREEN after edits; verify key
      mutants red their journey cells.

## 8. The deltas, the gates, and the handoff

- [ ] 8.1 Run
      `python3 ~/.tmp-ci/pfu3-spec-logs/build-deltas.py --root "$(git rev-parse --show-toplevel)" --check`:
      exit 0, `TOTAL lost words: 0`.
- [ ] 8.2 Run all gates: focused Go tests (`internal/auth`, `internal/query`,
      `internal/server` under `scripts/compile-slot.sh`), all touched web
      unit specs + `statusContrast.spec.ts`, the three law specs
      (`designSystemLaw.spec.ts`, `glyphLaw.spec.ts`,
      `reportTypeFloor.spec.ts`), `vue-tsc`, `bash scripts/token-lint.sh`,
      `bash scripts/check-vocabulary.sh`, `bash scripts/check-quarantine.sh`,
      `just dev typos`, `openspec validate fix-product-follow-ups-batch-3
      --strict`, zone eslint, and `just dev lint` ONCE at the end.
- [ ] 8.3 Handoff report: complete files-touched list (strict pathspec),
      red-before/green-after tails and mutant matrix, before/after visual
      pairs for Items 3, 5, 6 and 7 (A18: UI review owed), and design 8's
      five returns verbatim with owners and follow-up slugs
      (`fix-picker-enter-composition-guard`, `TorMarkdownEditor` note,
      `CompareModeView` P2-1 token radar, `TestRunGroupedList` closed
      verification, `add-ime-input-law-scanner-arm`).
