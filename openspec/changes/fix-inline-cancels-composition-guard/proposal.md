# Fix inline cancels across the house: composition guard, consumed-key guard, and struck layer close

## Why

A16's batch (AGENTS.md A16 to A19): the follow-up queued when
`fix-house-picker-models-2` ruled the split between layer closes and
inline cancels (`openspec/FOLLOWUPS.md`, 2026-12-10 20:47 beat:
"THE FOLLOW-UP QUEUED: the inline cancels across the house learn the
composition guard (the milestones table, the defect header, the results
sidebar, the filter lane)"), measured first against `49ebc8a3` and
extended on `6783bb57` (`design-testorama-allure-architecture`, zero
product code changes between them; clone `~/.tmp-ci/icg-spec`, branch
`icg-spec`, built binary sha256 `e5b61c0273ba11ae`, bundle
`index-Db0Qlw6l.js`, scratch server on `127.0.0.1:8989`, logs under
`~/.tmp-ci/icg-spec-logs/`).

THE LAW (`fix-house-picker-models-2`, archived 2026-12-11, design 3 and
fix round `631be799`; `design-system` "The popover keyboard contract"):

- **A layer close** (any Escape handler inside a `TorPopover`,
  `TorDialog`, `TorFullscreen` or `TorSheet` whose Escape closes that
  layer) belongs to the layer stack's capture-phase listener
  (`ui/layers.ts` `onEsc`) alone, never a local Escape handler: a local
  handler bypasses `layers.ts`'s `isComposing` guard and closes the
  layer under an input method's Escape.
- **An inline cancel** (an in-flow text field or inline editor with no
  layer of its own, where a real Escape is its only cancel, clear or
  blur road) keeps its local Escape handler behind both of the stack's
  marks (`if (e.isComposing || e.defaultPrevented) return`), with NO
  `.prevent` modifier on the Vue binding (`.prevent` sets
  `defaultPrevented` before the handler reads it), calling
  `e.preventDefault()` inside once both guards pass and the handler
  acts (an empty text-mode filter returns without preventing default,
  preserving the filter law), bound on `keydown` (never `keyup`).
- **The key registry entry gate (`ui/keys.ts` `onKeydown`)**: read and
  measured live on `DefectsView` and `DashboardBoardView`, an empty
  inline field fails `escHeldByTextValue`, so an unprevented
  `isComposing` Escape bubbles to `window` and fires `defects:Escape`
  (closing the defect detail or cancelling an open `ConsequenceStrip`
  whose Note/Reason field starts empty), `board:exit-focus` (dropping
  `?focus=w1`) or `tor:zen-esc`. Guarding the inline cancels therefore
  requires `ev.isComposing` at `ui/keys.ts`'s bubble-phase `onKeydown`
  entry (one expression beside `ev.defaultPrevented`, across all seven
  registry consumers, without blinding `ui/layers.ts`'s capture-phase
  `onEsc`; scope code untouched).

THE FULL-TREE AUDIT (every Escape handler in `web/src/` outside the five
picker files, `TorFilterLane`, `TorInput` and `layers.ts`, measured in
Chromium with real CDP `Input.imeSetComposition` and in jsdom):

1. **Struck layer close (1 site):** `ResultsTreeSidebar.vue`
   (`labelInputEl` inside `<TorPopover>`, `@keydown.esc.prevent="menuOpen = false"`):
   under an input method's Escape (`before: "sevka"`), the local
   handler closed the popover (`popVisible: false`, input `<gone>`);
   real Escape is already served by `layers.ts` capture phase even past
   `.tree-menu-label-editor`'s `@keydown.stop`. STRUCK.
2. **Inline cancels guarded (10 sites in 8 components, one class under
   A16):**
   - `MilestonesTable.vue` (2 sites: wide table and narrow card
     `@keydown.esc.prevent="cancelRename()"`): at both 1440 and 390,
     input-method Escape (`"Release 1.3ka"`) unmounted the rename input
     and dropped focus to `body`.
   - `DefectHeader.vue` (`@keydown.esc.prevent="cancelRename"`): at 1440
     and inside 390 `TorSheet`, input-method Escape (`"ka"`) unmounted
     the rename input (and at 1440 its unmount blur fired a `PATCH`
     renaming the defect to `"ka"`, a pre-existing `saveRename` bug
     returned as `fix-defect-header-rename-blur-save` in design 8a).
   - `ConsequenceStrip.vue` (`onKeydown`): hosts real text inputs in its
     `#fields` slot (`DismissSuggestionAsk` Note, `MuteDefectCases`
     Reason) and mounts inside `TorPopover` (`ResultDefectLinks`) and
     `TorSheet` (`DefectView`); input-method Escape on
     `dismiss-ask-note` (`"reason ka"`, `"hi ka"`) destroyed the strip
     and dropped focus to `body`.
   - `CustomPatternEditor.vue` (`onKeydown` under `isAccept`): in-flow
     plugin-proposal accept editor inside `CustomPatternsSection` (no
     layer), holding `RegexField` textareas and title input; both
     `isComposing` and `defaultPrevented` Escape emitted `cancel`.
   - Three Settings inline renames discovered by the full-tree grep
     (exact twins of `MilestonesTable` under A16, all measured red in
     Chromium CDP): `FilterGroupsEditor.vue` (`"Probe Groupka"` ->
     `<gone>`), `LabelKindRegistry.vue` (`"ka"` -> `<gone>`) and
     `SpacesSection.vue` (`@keyup.esc="renamingId = null"`,
     `"Probe Spaceka"` -> `<gone>`; moved to `@keydown.esc`).
   - `TorFilter.vue` (2 sites taken in by the master's round-1 ruling so
     the law's letter is whole at landing; the picker batch is archived
     and its file free): `onInputKeydown` blurred on real Escape without
     calling `e.preventDefault()`, and `onTextKeydown` checked only
     `!e.isComposing` (clearing under `defaultPrevented: true` and
     omitting `e.preventDefault()` on non-empty clear; measured red in
     `probe-f1-torfilter.log`). `TorFilter.onValueEditEsc` and
     `TorFilterLane.onValueEsc` are already complete (`631be799`).
3. **Key registry entry gate (1 line):** `ui/keys.ts` `onKeydown` adds
   `|| ev.isComposing` beside `ev.defaultPrevented`; `defects/keymap.ts`
   and `ui/keys.ts` scope code stay untouched.
4. **Read, measured and intentionally untouched (5 sites):**
   `DashboardBoardView.vue` `board:exit-focus` (keymap surface binding,
   covered by `ui/keys.ts`) and `.leave-bar` `keepEditing` (zero inputs;
   buttons only; sits under dirty `board-draft` whose capture-phase
   `onEsc` already marks `defaultPrevented: true` at target, so adding
   `defaultPrevented` there would break real Escape);
   `TestRunReportView.vue` `onPanelKeydown` (non-field wide-pane close
   ladder, already gated on `e.defaultPrevented` and `!inField`, green
   on tip); `TorCodeEditor.vue` `ESC_STEP` (CodeMirror 6's
   `ignoreDuringComposition` and `defaultPrevented` verified in
   `@codemirror/view`); `DashboardGridEditor.vue` `onKeydown`
   (non-editable grid card `<div>` with `target !== currentTarget`;
   its dirty-draft `defaultPrevented` deselect leak returned in
   design 8b).

## Owner requirements

| Source (verbatim) | Ruling & Design section | Pins |
|---|---|---|
| `FOLLOWUPS.md`: "the inline cancels across the house learn the composition guard (the milestones table, the defect header, the results sidebar, the filter lane)" | `MilestonesTable` x2, `DefectHeader`, `ConsequenceStrip`, `CustomPatternEditor`, 3 discovered Settings renames, plus `TorFilter` x2 guarded (Design 3); `ResultsTreeSidebar` struck as layer close (Design 2); `TorFilterLane` verified done in `631be799` (Design 3.6) | P1-P11, P13, J1-J3 |
| Brief: "an INLINE CANCEL is no layer close and keeps its road BEHIND THE COMPOSITION GUARD (`isComposing`), and a kept blur respects a consumed key (`defaultPrevented`); a LAYER CLOSE's handler is the engine's alone (struck)" | Codified in Design 1 and `design-system` delta ("The popover keyboard contract") | P1-P13, J1-J3 |
| Brief: "grep every Escape handler outside the picker files; for each: is it an inline cancel, a layer close, or the keymap's own scope handling?" | Full-tree audit table (Design 0); every named site and 4 discovered sites measured live and classified | Design 0, 2-4, 8 |
| Brief: "defects/keymap.ts and ui/keys.ts (the keymap's scope handling: the engine's: read, do not touch unless a site's guard needs it)" | `defects/keymap.ts` and `ui/keys.ts` scope code untouched; `ui/keys.ts` `onKeydown` gains `ev.isComposing` across all 7 consumers because empty-field inline cancel guards empirically need it (Design 4.1, 6) | P12, J3 |
| Master's round-1 ruling (F1): "the filter bar's two handlers enter this change's zones (the picker batch is landed and closed: its files are free; the same class, the same guard, their own pins and mutants): so the letter is whole at the landing" | `TorFilter.onInputKeydown` (`e.preventDefault()`) and `TorFilter.onTextKeydown` (`defaultPrevented` guard + `e.preventDefault()` when non-empty) enter Z9 with pin P13 (Design 3.6, 5, 7) | P13 |
| Brief: "FOR EACH SITE: its red cell first, its fix, its mutant" | Every site has its tip-red cell, fix and red mutant (Design 2-5) | P1-P13, J1-J3 |
| Brief: "DELTA owed: design-system's layer-owned Escape requirement MODIFIED where the letter moves: the sites named as the house's inline cancels: through `build-deltas.py`, zero words lost" | `specs/design-system/spec.md` cut by rooted `~/.tmp-ci/icg-spec-logs/build-deltas.py` (`--root`), 0 words lost | Design 7, Task 6.1 |

## What

- Strike `@keydown.esc.prevent="menuOpen = false"` from
  `ResultsTreeSidebar.vue`'s custom-label input inside `<TorPopover>`.
- Guard the ten house inline cancels behind
  `if (e.isComposing || e.defaultPrevented) return` (with no `.prevent`
  modifier on Vue bindings, calling `e.preventDefault()` inside once
  guards pass and the handler acts, and `SpacesSection` moved from
  `@keyup.esc` to `@keydown.esc`): `MilestonesTable.vue` (wide +
  narrow), `DefectHeader.vue`, `ConsequenceStrip.vue`,
  `CustomPatternEditor.vue`, `FilterGroupsEditor.vue`,
  `LabelKindRegistry.vue`, `SpacesSection.vue`, and `TorFilter.vue`
  (`onInputKeydown` + `onTextKeydown`).
- Guard `ui/keys.ts` `onKeydown` entry with `ev.isComposing` beside
  `ev.defaultPrevented` (scope resolution untouched; all 7 consumers
  and `layers.ts` capture-vs-bubble non-blinding invariant documented
  and pinned).
- Pin every site in its home unit spec (red-first + mutants including
  `e.preventDefault()` dropped + source-law pins on `ResultsTreeSidebar`
  and the six rename templates) and add one Playwright CDP journey file
  with one cell per class.

## The zones

IN ZONE (keydown handlers alone on product files):
`web/src/components/report/ResultsTreeSidebar.vue`,
`web/src/components/milestones/MilestonesTable.vue`,
`web/src/components/defects/DefectHeader.vue`,
`web/src/components/defects/ConsequenceStrip.vue`,
`web/src/components/defects/CustomPatternEditor.vue`,
`web/src/components/settings/FilterGroupsEditor.vue`,
`web/src/components/settings/LabelKindRegistry.vue`,
`web/src/components/settings/SpacesSection.vue`,
`web/src/components/filter/TorFilter.vue` (`onInputKeydown` and
`onTextKeydown` alone),
`web/src/components/ui/keys.ts` (`onKeydown` entry gate only; scope
handling untouched), their home unit specs (`groupingSettings.spec.ts`,
`milestones.spec.ts`, `defectsHeaderFx.spec.ts`, `overlayFocus.spec.ts`,
`defectsCustomPatterns.spec.ts`, `filterGroupsEditor.spec.ts`,
`labelKinds.spec.ts`, `spacesManage.spec.ts`, `torFilter.spec.ts`,
`nav/keys.spec.ts`), one new journey file
`web/tests/journey/inline-cancels-composition-guard.e2e.ts`, and one
delta file `specs/design-system/spec.md`.

OUTSIDE (untouched): the five picker files (`TorGroupByPicker`,
`TorFilterPicker`, `RunSwitcher`, `MilestoneCombobox`,
`ResultDefectLinks`), `TorFilterLane.vue`, `TorFilter.vue` outside
`onInputKeydown`/`onTextKeydown`, popover and layer primitives
(`ui/TorPopover.vue`, `ui/layers.ts`, `ui/TorInput.vue`,
`ui/TorCodeEditor.vue`), `defects/keymap.ts`, `ui/keys.ts` scope code,
`DashboardBoardView.vue`, `TestRunReportView.vue`,
`DashboardGridEditor.vue`, `DefectHeader.vue` `saveRename`, every CSS
and token file.

## The delta owed

- `design-system` MODIFIED "The popover keyboard contract" (pure
  additions via rooted `~/.tmp-ci/icg-spec-logs/build-deltas.py`: the
  house split between layer closes and inline cancels naming every
  site, the `ui/keys.ts` entry gate and non-blinding invariant, plus
  two scenarios; 0 words lost).

## The returns (design 8)

1. `DefectHeader.vue` `saveRename` unmount-blur `PATCH` bug (measured
   red on both 1440 desktop real Escape and 390 `TorSheet` real Escape)
   -> follow-up change `fix-defect-header-rename-blur-save` (owner:
   defects surface queue).
2. `DashboardGridEditor.vue` `onKeydown` deselect leak behind dirty
   `unsaved-confirm` (`defaultPrevented` unchecked on grid card) ->
   follow-up change `fix-dashboard-grid-esc-consumed` (owner:
   dashboards surface queue).
3. `DashboardBoardView.vue` `.leave-bar` `keepEditing` relying on
   ignoring `board-draft`'s capture-phase `defaultPrevented` (button-only
   today) -> design note, no-op today (owner: dashboards surface;
   revisit only if `.leave-bar` migrates to a layer ask or adds a field).
4. Three remaining `type="search"` inputs (`DashboardTabs` twice,
   `DefectCasesSection` once) with browser-native Escape-clear on IME ->
   follow-up change `fix-search-input-type-ime-clear` (owner: web UI
   input hygiene queue).
5. Enter-during-composition across inline renames (`@keydown.enter.prevent`
   on `MilestonesTable`, `DefectHeader`, `FilterGroupsEditor`,
   `LabelKindRegistry`, and `@keyup.enter` on `SpacesSection`) ->
   follow-up change `fix-inline-enter-composition-guard` (owner: web UI
   IME hygiene queue).
6. Static scanner arm (L15 extension) for local Escape handlers inside
   `TorPopover` and unguarded `@keydown.esc.prevent` / `@keyup.esc` ->
   follow-up change `add-escape-law-scanner-arm` (owner: design-system
   law scanner queue).
