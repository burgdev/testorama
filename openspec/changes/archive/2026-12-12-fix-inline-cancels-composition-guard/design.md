# Design — fix-inline-cancels-composition-guard

Basis: the follow-up queued in `openspec/FOLLOWUPS.md` (2026-12-10 20:47 beat,
verbatim in the proposal), the master's spec brief and round-1 ruling (taking
`TorFilter.onInputKeydown` and `TorFilter.onTextKeydown` into this change),
against tip `6783bb57` (`design-testorama-allure-architecture`; initial browser
probes run on `49ebc8a3`, zero product code changes between `49ebc8a3` and
`6783bb57`). RECORDS: `fix-house-picker-models-2` (archived 2026-12-11, design
3, 8e and fix round `631be799`), `design-system` "The popover keyboard contract",
`web/STYLEGUIDE.md` ("Esc in a text field"). CODE READ: `ResultsTreeSidebar.vue`
(`labelInputEl`, `menuOpen`, `TorPopover`), `MilestonesTable.vue`
(`cancelRename`, `commitRename`, `renameSettled`), `DefectHeader.vue`
(`cancelRename`, `saveRename`, `renameEl`), `ConsequenceStrip.vue` (`onKeydown`,
callers `DismissSuggestionAsk.vue`, `MuteDefectCases.vue`,
`ResultDefectLinks.vue`), `CustomPatternEditor.vue` (`onKeydown`, `isAccept`,
in `CustomPatternsSection.vue` inside `RegistryLane.vue`),
`FilterGroupsEditor.vue` (`editingId`, `commitRename`, `patch`),
`LabelKindRegistry.vue` (`editingName`, `saveName`, `patch`),
`SpacesSection.vue` (`renamingId`, `rename`), `TorFilterLane.vue` (`onValueEsc`),
`TorFilter.vue` (`onValueEditEsc`, `onInputKeydown`, `onTextKeydown`,
`gripKey`), `DashboardBoardView.vue` (`board:exit-focus`, `keepEditing`,
`draftLayer`), `DashboardBuilder.vue` (`board-builder:save`,
`board-builder:undo`), `CompareShell.vue`, `CompareFilterBar.vue`,
`KeyboardHelp.vue`, `App.vue` (`installGlobalKeys`), `TestRunReportView.vue`
(`onPanelKeydown`), `DashboardGridEditor.vue` (`onKeydown`),
`ui/TorCodeEditor.vue` (`ESC_STEP`, verified in `@codemirror/view`
`InputState.handleEvent` and `ignoreDuringComposition`), `defects/keymap.ts`
(`installDefectsKeys`), `ui/keys.ts` (`onKeydown`, `escHeldByTextValue`),
`ui/layers.ts` (`onEsc`, `escHeldByEntry`).

THE MEASURE (clone `~/.tmp-ci/icg-spec`, branch `icg-spec`, private offline
`web/node_modules`, no symlink). Built via `just dev web build --quiet` (binary
sha256 `e5b61c0273ba11ae`, bundle `index-Db0Qlw6l.js`), served on
`127.0.0.1:8989` (backgrounded via `setsid nohup`, streams closed, pid recorded
and stopped via `scripts/stop-recorded-pid.sh`) over a clean demo + journey
seed plus probe fixtures via the public API. Probed in Chromium with real CDP
`Input.imeSetComposition` (`probe-tip.log` to `probe-tip-4.log`) and Vitest
jsdom (`probe-unit.log`, `probe-f1-torfilter.log`), all under
`~/.tmp-ci/icg-spec-logs/`.

## 0. The batch under A16, and the full-tree audit

One class under A16 (layer-owned Escape vs guarded inline cancels), one spec,
one lane, one code review. Full-tree grep of every Escape handler outside the
five picker files (`TorGroupByPicker`, `TorFilterPicker`, `RunSwitcher`,
`MilestoneCombobox`, `ResultDefectLinks`), `TorInput` and `layers.ts`:

| Site (component / symbol) | Class | Measured on tip under IME / consumed / real Escape | Action |
|---|---|---|---|
| `ResultsTreeSidebar` (`labelInputEl` -> `menuOpen = false`) | Layer close (in `TorPopover`) | `before: "sevka"` -> `popVisible: false`, input `<gone>` | **STRIKE** |
| `MilestonesTable` wide (`cancelRename`) | Inline cancel | `"Release 1.3ka"` -> `<gone>`, focus on `body` | **GUARD** |
| `MilestonesTable` narrow (`cancelRename`) | Inline cancel | `"Release 1.3ka"` -> `<gone>`, focus on `body` | **GUARD** |
| `DefectHeader` (`cancelRename`) | Inline cancel | `"ka"` -> `<gone>` (1440 & 390 `TorSheet`); 1440 blur sent `PATCH` | **GUARD** |
| `ConsequenceStrip` (`onKeydown`) | Inline cancel (`#fields` inputs) | `dismiss-ask-note` `"reason ka"` / `"hi ka"` -> strip `<gone>` | **GUARD** |
| `CustomPatternEditor` (`onKeydown`, `isAccept`) | Inline cancel (in-flow editor) | jsdom `isComposing` & `defaultPrevented` both emitted `cancel` | **GUARD** |
| `FilterGroupsEditor` (`editingId = null`) | Inline cancel (discovered) | `"Probe Groupka"` -> `<gone>`, focus on `body` | **GUARD** |
| `LabelKindRegistry` (`editingName = null`) | Inline cancel (discovered) | `"ka"` -> `<gone>`, focus on `body` | **GUARD** |
| `SpacesSection` (`@keyup.esc`, `renamingId = null`) | Inline cancel (discovered) | `"Probe Spaceka"` -> `<gone>` on `keyup.esc` | **GUARD** (`keydown`) |
| `TorFilter` (`onInputKeydown`) | Inline cancel (taken in, F1) | Real Esc blurred with `defaultPrevented: false` (`probe-f1-torfilter.log`) | **GUARD** (`preventDefault`) |
| `TorFilter` (`onTextKeydown`) | Inline cancel (taken in, F1) | `defaultPrevented: true` still cleared; real Esc omitted `preventDefault` | **GUARD** |
| `TorFilter` (`onValueEditEsc`) & `TorFilterLane` (`onValueEsc`) | Inline cancel | Already complete in `631be799` (`isComposing \|\| defaultPrevented` + `preventDefault`) | **DONE** |
| `ui/keys.ts` (`onKeydown`) | Key registry entry gate | Empty input `isComposing` fired `defects:Escape` & `board:exit-focus` | **GUARD** (1 line) |
| `defects/keymap.ts` (`installDefectsKeys`) | Keymap registrations | Rides `ui/keys.ts` | **KEEP** |
| `DashboardBoardView` (`board:exit-focus`) | Keymap surface binding | Rides `ui/keys.ts` (fixed by registry guard) | **KEEP** |
| `DashboardBoardView` (`.leave-bar` `keepEditing`) | Button-only dirty bar | `inputs: 0`; `defaultPrevented: true` at target from `board-draft` | **KEEP** (hazard 3) |
| `TestRunReportView` (`onPanelKeydown`) | Non-field pane ladder | Already checks `defaultPrevented` + `!inField`; hash unmoved | **KEEP** |
| `ui/TorCodeEditor` (`ESC_STEP`) | CodeMirror keymap | `@codemirror/view` `ignoreDuringComposition` + `defaultPrevented` | **KEEP** |
| `DashboardGridEditor` (`onKeydown`) | Non-editable grid card | `target !== currentTarget` (no input); dirty-ask leak returned | **RETURN** (8b) |

## 1. The law: layer closes struck, inline cancels guarded, registry entry gate

Codified into `design-system` ("The popover keyboard contract"): (1) **Layer
close (STRUCK):** any control inside a `TorPopover`, `TorDialog`,
`TorFullscreen` or `TorSheet` whose Escape closes that layer carries NO local
Escape handler; `ui/layers.ts` `onEsc` owns Escape in capture phase on `window`,
leaving `event.isComposing` unconsumed and calling `event.preventDefault()`
when it closes or asks the top layer. (2) **Inline cancel (GUARDED):** an
in-flow text field or inline editor with no layer of its own binds on `keydown`
(never `keyup`), with NO `.prevent` modifier on the Vue binding, following
`if (e.isComposing || e.defaultPrevented) return; e.preventDefault(); <act>`
(a text-mode filter with an empty value returns without `e.preventDefault()`,
preserving the filter law). (3) **Key registry entry gate (`ui/keys.ts`
`onKeydown`):** because a guarded inline cancel leaves an IME Escape
unprevented so the input method can cancel its composition, that event bubbles
to `window`; `ui/keys.ts` `onKeydown` (bubble phase) MUST return early on
`ev.isComposing` beside `ev.defaultPrevented`, matching `layers.ts` `onEsc`,
without blinding capture-phase `layers.ts`.

## 2. Struck layer close: ResultsTreeSidebar

**Measure** (`probe-tip.log`). On `/projects/demo/testruns/<runId>`, opening
`tree-group-by` (`TorPopover`, `kind="menu"`), clicking `tree-group-custom`,
typing `"sev"` into `tree-custom-label` and sending CDP
`Input.imeSetComposition({ text: 'ka' })` then `Escape`: `layers.ts` left the
key unconsumed (`composing=true prevented=false`), and the input's
`@keydown.esc.prevent="menuOpen = false"` closed the popover (`popVisible:
false`, input `<gone>`, focus on `tree-group-by`). On a real Escape, `layers.ts`
capture-phase `onEsc` closes the popover onto `tree-group-by` even past
`.tree-menu-label-editor`'s bubble-phase `@keydown.stop`. **Ruling.** Strike
`@keydown.esc.prevent="menuOpen = false"` from `labelInputEl` in
`ResultsTreeSidebar.vue` (with a comment citing the popover keyboard contract).
**Pins P1, P2, J1.**

## 3. The house's inline cancels

**3.1 MilestonesTable (two sites: wide table and narrow card).** Measure
(`probe-tip.log`): both rename inputs (`input[aria-label="Milestone name"]`)
bind `@keydown.esc.prevent="cancelRename()"`. At 1440 wide and 390 narrow, CDP
IME Escape (`"Release 1.3ka"`) unmounted the input (`<gone>`, focus on `body`;
`patches: []` via `renameSettled`). Ruling: replace both bindings with
`@keydown.esc="onRenameEsc"` running `if (e.isComposing || e.defaultPrevented)
return; e.preventDefault(); cancelRename()`. **Pins P3, P11, J2.**

**3.2 DefectHeader.** Measure (`probe-tip.log`, `probe-tip-2.log`): `renameEl`
(`defect-title-input`) binds `@keydown.esc.prevent="cancelRename"`. At 1440
desktop and inside 390 `TorSheet`, CDP IME Escape (`"ka"`) unmounted the input
(`body` focus; desktop unmount blur also fired `PATCH {"title":"ka"}` via
pre-existing `saveRename` bug returned as `fix-defect-header-rename-blur-save`
in 8a). Ruling: replace with `@keydown.esc="onRenameEsc"` behind both guards +
`e.preventDefault()`; `saveRename` untouched. **Pins P4, P11, J2.**

**3.3 ConsequenceStrip.** Measure (`probe-tip.log`, `probe-tip-2.log`,
`probe-unit.log`): in-flow `role="group"` confirm strip whose `#fields` slot
hosts `<input type="text">` (`DismissSuggestionAsk` `dismiss-ask-note`,
`MuteDefectCases` `mute-reason`) and which mounts inside `TorPopover`
(`ResultDefectLinks`) and `TorSheet` (390 `DefectView`). CDP IME Escape on
`dismiss-ask-note` destroyed the strip (`stripVisible: false`, focus on `body`);
jsdom `isComposing` and `defaultPrevented` both emitted `cancel`. Ruling: guard
`ConsequenceStrip.onKeydown` with `if (e.key !== 'Escape' || e.isComposing ||
e.defaultPrevented) return` before `e.preventDefault()`, `e.stopPropagation()`
and `emit('cancel')`. **Pins P5, P6, J3.**

**3.4 CustomPatternEditor.** Measure (`probe-unit.log`): mounted in-flow inside
`CustomPatternsSection` in `RegistryLane`'s scroller (no layer), holding
`RegexField` textareas and a title input. Under `isAccept`, both `isComposing`
and `defaultPrevented` Escape emitted `cancel`. Ruling: guard `onKeydown` with
`if (e.key !== 'Escape' || !isAccept.value || e.isComposing ||
e.defaultPrevented) return`; create/edit stay unaffected. **Pin P7.**

**3.5 The three discovered Settings inline renames.** Measure (`probe-tip.log`):
all three red in Chromium CDP: `FilterGroupsEditor`
(`@keydown.esc.prevent="editingId = null"`, `"Probe Groupka"` -> `<gone>`;
`commitRename` guards `editingId.value !== g.id` before `PATCH`),
`LabelKindRegistry` (`@keydown.esc.prevent="editingName = null"`, `"ka"` ->
`<gone>`; `saveName` guards `editingName.value !== k.kind` before `PUT`), and
`SpacesSection` (`@keyup.esc="renamingId = null"`, `"Probe Spaceka"` -> `<gone>`).
Ruling: each binds `@keydown.esc="onRenameEsc"` (dropping `.prevent` on the
first two, moving `SpacesSection` from `@keyup.esc` to `@keydown.esc`) behind
`if (e.isComposing || e.defaultPrevented) return; e.preventDefault(); <clear>`.
**Pins P8, P9, P10, P11, J3.**

**3.6 TorFilter (`onInputKeydown` & `onTextKeydown`, taken in per round-1 F1)
and TorFilterLane.** Measure (`probe-f1-torfilter.log`): `TorFilter.onValueEditEsc`
and `TorFilterLane.onValueEsc` are already complete (`631be799`), but
`TorFilter.onInputKeydown` blurred `filter-input` on real Escape with
`defaultPrevented: false` (leaking an empty input into bubbling keymaps), and
`TorFilter.onTextKeydown` checked only `!e.isComposing` (clearing under
`defaultPrevented: true` and omitting `e.preventDefault()` on real Escape).
Ruling: add `e.preventDefault()` before `inputEl.value?.blur()` in
`onInputKeydown`; in `onTextKeydown`, return early on
`e.key !== 'Escape' || e.isComposing || e.defaultPrevented || !props.filter`,
then call `e.preventDefault()` and `emit('update:filter', '')` (an empty filter
still passes Escape unprevented per the filter law). **Pin P13.**

## 4. The read-and-kept sites and the key registry entry guard

**4.1 `ui/keys.ts` `onKeydown` entry gate and `defects/keymap.ts`.** Measure
(`probe-tip.log`, `probe-tip-4.log`, `probe-unit.log`): `ui/keys.ts` owns the
app's single bubble-phase `window` keydown listener across seven consumers:
(1) `App.vue` (`installGlobalKeys`: `?`, `/`, `f`, `tor:zen-esc`, `g`-go,
reserved `Ctrl+K`), (2) `defects/keymap.ts` (`installDefectsKeys`: surface
`Escape` + triage keys), (3) `DashboardBoardView.vue` (`board:exit-focus`),
(4) `DashboardBuilder.vue` (`board-builder:save` `Ctrl+S`, `board-builder:undo`
`Ctrl+Z` / `Ctrl+Shift+Z`, `mod: true`), (5) `CompareShell.vue`
(`j`/`k`/`ArrowDown`/`ArrowUp`/`b`/`d`/`s`), (6) `CompareFilterBar.vue` (`/`),
(7) `KeyboardHelp.vue` (`defects:help-close` `?`, `scope: 'layer'`). Because
`ui/keys.ts` `onKeydown` omits `ev.isComposing` and `escHeldByTextValue` returns
`false` on `value === ''`, an empty-input `isComposing` Escape fired
`defects:Escape` (navigated to `/defects`, `detailVisible: false`) and
`board:exit-focus` (stripped `?focus=w1`). Ruling: change `ui/keys.ts`
`onKeydown`'s entry gate to `if (ev.defaultPrevented || ev.isComposing) return`.
Capture-vs-bubble invariant: `ui/layers.ts` `onEsc` runs in capture phase on
`window` (with its own `event.isComposing` guard) strictly BEFORE `ui/keys.ts`
(bubble phase), so `ui/keys.ts` cannot blind layer close on real Escape, and on
IME Escape both stand down. Scope code and `defects/keymap.ts` stay untouched.
**Pins P12, J3.**

**4.2 DashboardBoardView (`board:exit-focus` and `.leave-bar` `keepEditing`).**
`board:exit-focus` rides `ui/keys.ts` (covered by 4.1; untouched). `.leave-bar`
(`unsaved-confirm`, `@keydown.esc.stop.prevent="keepEditing"`) holds ZERO text
inputs (`inputs: 0`; buttons alone: `TorFilter.gripKey` ruling), and real Escape
on `unsaved-keep` arrives with `defaultPrevented: true` already set by
`layers.ts` on dirty `board-draft` (`probe-tip.log`); guarding
`defaultPrevented` would break real Escape. Both stay untouched (hazard 3; 8c).

**4.3 TestRunReportView, TorCodeEditor, DashboardGridEditor.**
`TestRunReportView.onPanelKeydown` (`probe-tip-3.log`) already checks
`e.defaultPrevented` and `!inField` (hash unmoved under empty-input `isComposing`
Escape; untouched). `ui/TorCodeEditor` `ESC_STEP` is guarded in
`@codemirror/view` (`ignoreDuringComposition`, `defaultPrevented`; untouched).
`DashboardGridEditor.onKeydown` (`probe-tip.log`) is gated on
`e.target !== e.currentTarget` on the non-editable grid card (no input; dirty
deselect leak returned in 8b).

## 5. Pins and the mutants that red them

| # | Site / Class | Tier | The pin (written red-first where noted) | Red (the mutant) |
|---|---|---|---|---|
| P1 | `ResultsTreeSidebar` | unit (`groupingSettings.spec.ts`) | `isComposing: true` Escape on `tree-custom-label` keeps `TorPopover` and text open (RED on tip); real cancelable Escape closes via `layers.ts` onto `tree-group-by` (guard) | `@keydown.esc.prevent="menuOpen = false"` restored on `tree-custom-label` |
| P2 | `ResultsTreeSidebar` | unit (source law, `groupingSettings.spec.ts`) | `ResultsTreeSidebar.vue` outside comments declares no `.esc` or `Escape` keydown handler on `tree-custom-label` (RED on tip) | Any local Escape handler restored on `tree-custom-label` |
| P3 | `MilestonesTable` x2 | unit (`milestones.spec.ts`) | Wide and narrow rename inputs ignore `isComposing` and `defaultPrevented` Escape (mounted, draft intact; RED on tip); real unconsumed Escape cancels, marks `defaultPrevented`, no `PATCH` on blur (guard) | `e.isComposing` dropped, `e.defaultPrevented` dropped, `e.preventDefault()` dropped, or `.prevent` restored on either binding |
| P4 | `DefectHeader` | unit (`defectsHeaderFx.spec.ts`) | `defect-title-input` ignores `isComposing` and `defaultPrevented` Escape (mounted, draft intact, no `PATCH`; RED on tip); real unconsumed Escape cancels and marks `defaultPrevented` (guard) | `e.isComposing`, `e.defaultPrevented`, or `e.preventDefault()` dropped, or `.prevent` restored |
| P5 | `ConsequenceStrip` | unit (`overlayFocus.spec.ts`) | Inside a `#fields` input and on root, `isComposing` and `defaultPrevented` Escape emit no `cancel` and leave `defaultPrevented` untouched (RED on tip); real unconsumed Escape emits `cancel` once, sets `defaultPrevented`, stops propagation (guard) | `e.isComposing`, `e.defaultPrevented`, or `e.preventDefault()` dropped in `ConsequenceStrip.onKeydown` |
| P6 | `ConsequenceStrip` in `TorPopover` | unit (`overlayFocus.spec.ts`) | Inside an open `TorPopover`, real cancelable Escape is consumed by `layers.ts` (`defaultPrevented: true`) and `ConsequenceStrip` does NOT also emit `cancel` (RED on tip) | `e.defaultPrevented` dropped from `ConsequenceStrip.onKeydown` |
| P7 | `CustomPatternEditor` | unit (`defectsCustomPatterns.spec.ts`) | Under `isAccept`, `isComposing` and `defaultPrevented` Escape on `custom-pattern-msg-input` emit no `cancel` (RED on tip); real unconsumed Escape emits `cancel` and marks `defaultPrevented`; create/edit ignore Escape (guards) | `e.isComposing`, `e.defaultPrevented`, or `e.preventDefault()` dropped in `CustomPatternEditor.onKeydown` |
| P8 | `FilterGroupsEditor` | unit (`filterGroupsEditor.spec.ts`) | Group rename input ignores `isComposing` and `defaultPrevented` Escape (stays open; RED on tip); real unconsumed Escape cancels, marks `defaultPrevented`, no `PATCH` on blur (guard) | `e.isComposing`, `e.defaultPrevented`, or `e.preventDefault()` dropped, or `.prevent` restored |
| P9 | `LabelKindRegistry` | unit (`labelKinds.spec.ts`) | Display-name rename input ignores `isComposing` and `defaultPrevented` Escape (stays open; RED on tip); real unconsumed Escape cancels, marks `defaultPrevented`, no `PUT` on blur (guard) | `e.isComposing`, `e.defaultPrevented`, or `e.preventDefault()` dropped, or `.prevent` restored |
| P10 | `SpacesSection` | unit (`spacesManage.spec.ts`) | Space rename input ignores `isComposing` and `defaultPrevented` Escape on `keydown` AND ignores `keyup` Escape (stays open; RED on tip); real unconsumed `keydown` Escape cancels and marks `defaultPrevented` (guard) | `e.isComposing`, `e.defaultPrevented`, or `e.preventDefault()` dropped, or `@keyup.esc` restored |
| P11 | Rename source law | unit (`milestones.spec.ts`, written red-first in Task 3.1 before any rename edit) | None of `MilestonesTable`, `DefectHeader`, `FilterGroupsEditor`, `LabelKindRegistry`, `SpacesSection` binds `@keydown.esc.prevent` or `@keyup.esc` outside comments (RED on tip for all 6 templates) | `.prevent` or `@keyup.esc` restored on any of the six rename templates |
| P12 | `ui/keys.ts` | unit (`nav/keys.spec.ts`) | (a) Surface/global `Escape` ignores `ev.isComposing: true` even on empty `<input>` (RED on tip), non-composing empty fires, non-empty held by `escHeldByTextValue`; (b) with open `pushLayer`, real Escape closes layer via `layers.ts` without firing binding (non-blinding guard), `isComposing` leaves both layer and binding untouched (RED on tip); (c) `mod: true` binding (`Ctrl+S`/`Ctrl+Z` class) ignores `isComposing: true` (RED on tip) and still runs non-composing inside `<input>` (guard) | `ev.isComposing` dropped from `ui/keys.ts` `onKeydown` |
| P13 | `TorFilter` x2 | unit (`torFilter.spec.ts`) | `onInputKeydown` real unconsumed Escape blurs AND sets `defaultPrevented: true` (RED on tip; `isComposing`/`defaultPrevented` guards stay green); `onTextKeydown` ignores `defaultPrevented: true` (RED on tip), non-empty real Escape emits `''` AND sets `defaultPrevented: true` (RED on tip), empty filter leaves `defaultPrevented: false`, `isComposing` emits nothing (guards) | `e.preventDefault()` dropped from `onInputKeydown` or `onTextKeydown`, or `e.defaultPrevented` / `e.isComposing` dropped |
| J1 | Class 1: struck layer close | journey (`inline-cancels-composition-guard.e2e.ts`) | `ResultsTreeSidebar` `tree-custom-label` in `TorPopover`: CDP `Input.imeSetComposition` + Escape keeps popover and input open (RED on tip); real Escape closes onto `tree-group-by` | Local `@keydown.esc.prevent` restored on `tree-custom-label` |
| J2 | Class 2a: inline renames | journey (same file, 1440 & 390) | `MilestonesTable` (wide 1440, narrow 390) and `DefectHeader` (1440): CDP IME Escape keeps each rename input open with zero `PATCH` (RED on tip); real Escape closes the input | `e.isComposing` dropped on any rename handler |
| J3 | Class 2b + registry: strip, Settings & empty-field keymap | journey (same file, 1440) | `ConsequenceStrip` (`DismissSuggestionAsk` Note on `DefectsView`), `FilterGroupsEditor`, `LabelKindRegistry`, `SpacesSection`: CDP IME Escape keeps each open (RED on tip) AND real unconsumed Escape closes/cancels each (guard); empty-input `isComposing` Escape on `DefectsView` leaves defect detail mounted (RED on tip via `ui/keys.ts`) | Guard dropped on `ConsequenceStrip`, any Settings rename, or `ui/keys.ts`, or `@keyup.esc` restored on `SpacesSection` |

## 6. Hazards

1. **The keymap's Escape scope law & shared primitive blast radius (`ui/keys.ts`
   vs `ui/layers.ts` vs inline cancels):** `ui/keys.ts` serves seven consumers
   (`App.vue`, `defects/keymap.ts`, `DashboardBoardView`, `DashboardBuilder`
   `mod: true` `Ctrl+S`/`Ctrl+Z`, `CompareShell`, `CompareFilterBar`,
   `KeyboardHelp` `scope: 'layer'`) via ONE bubble-phase `window` listener,
   strictly AFTER `ui/layers.ts` capture-phase `onEsc` (which owns layer close
   and its own `event.isComposing` guard, so `ui/keys.ts`'s `ev.isComposing`
   check cannot blind `layers.ts`). Because `escHeldByTextValue` returns `true`
   only while `value !== ''`: (a) every acting inline cancel MUST call
   `e.preventDefault()` on real Escape so empty fields do not double-fire
   `defects:Escape`/`tor:zen-esc`; (b) on `isComposing: true` the inline cancel
   leaves the event unprevented for the IME, so `ui/keys.ts` MUST bail on
   `ev.isComposing` at entry before `escHeldByTextValue` and `mod: true`.
2. **Vue `.prevent` runs BEFORE the handler:** `@keydown.esc.prevent="fn"` marks
   `defaultPrevented` via `withModifiers` before `fn(e)` runs, making
   `if (e.defaultPrevented) return` dead. Drop `.prevent` from guarded bindings
   and call `e.preventDefault()` inside the handler after the guard.
3. **`DashboardBoardView` `.leave-bar` `keepEditing` trap:** `draftLayer` sits
   dirty on `layers.ts`, so real Escape on `unsaved-keep` arrives with
   `defaultPrevented: true` already set by `layers.ts` capture-phase `onEsc`;
   guarding `keepEditing` on `defaultPrevented` breaks real Escape (and
   `dashboardsUxOverhaul.spec.ts` uses a non-cancelable event so it misses it).
4. **`SpacesSection` `@keyup.esc` timing:** `compositionend` can clear
   `isComposing` before `keyup`; move to `@keydown.esc="onRenameEsc"`.
5. **`DefectHeader` pre-existing `saveRename` blur on real Escape:** cancelling
   an edited draft triggers unmount `blur` -> `PATCH` (returned in 8a); in J2's
   real-Escape guard on `DefectHeader`, keep the seeded title unedited before
   the real Escape.
6. **`ConsequenceStrip` inside `TorPopover` / `TorSheet` & `ResultsTreeSidebar`
   `@keydown.stop`:** capture-phase `layers.ts` runs before bubble handlers;
   `e.defaultPrevented` stops `ConsequenceStrip` double-acting, and bubble
   `@keydown.stop` on `.tree-menu-label-editor` never blocks `layers.ts` closing
   `TorPopover`.
7. **jsdom `cancelable: true` & CDP timing:** jsdom ignores `preventDefault()`
   unless `KeyboardEvent` carries `cancelable: true`; Chromium IME probes use
   `cdp.send('Input.imeSetComposition', ...)` then `page.keyboard.press('Escape')`.

## 7. Zones, the delta, the review tier, and the order

TWELVE ZONES. Z1 `web/src/components/report/ResultsTreeSidebar.vue` (strike
`@keydown.esc.prevent`). Z2 `web/src/components/milestones/MilestonesTable.vue`
(both rename inputs). Z3 `web/src/components/defects/DefectHeader.vue` (rename
keydown only). Z4 `web/src/components/defects/ConsequenceStrip.vue`
(`onKeydown`). Z5 `web/src/components/defects/CustomPatternEditor.vue`
(`onKeydown`). Z6 `web/src/components/settings/FilterGroupsEditor.vue` (rename
input). Z7 `web/src/components/settings/LabelKindRegistry.vue` (rename input).
Z8 `web/src/components/settings/SpacesSection.vue` (`keyup` -> `keydown`). Z9
`web/src/components/filter/TorFilter.vue` (`onInputKeydown` & `onTextKeydown`
alone). Z10 `web/src/components/ui/keys.ts` (`onKeydown` entry `ev.isComposing`
only; scope code untouched). Z11 unit specs (`groupingSettings.spec.ts`,
`milestones.spec.ts`, `defectsHeaderFx.spec.ts`, `overlayFocus.spec.ts`,
`defectsCustomPatterns.spec.ts`, `filterGroupsEditor.spec.ts`,
`labelKinds.spec.ts`, `spacesManage.spec.ts`, `torFilter.spec.ts`,
`nav/keys.spec.ts`) + journey
`web/tests/journey/inline-cancels-composition-guard.e2e.ts`. Z12 delta
`specs/design-system/spec.md` (derived by rooted
`~/.tmp-ci/icg-spec-logs/build-deltas.py --root <repo>`, 0 words lost).

NOT TOUCHED: the five picker files (`TorGroupByPicker`, `TorFilterPicker`,
`RunSwitcher`, `MilestoneCombobox`, `ResultDefectLinks`), `TorFilterLane.vue`,
`TorFilter.vue` outside `onInputKeydown`/`onTextKeydown`, `ui/TorPopover.vue`,
`ui/layers.ts`, `ui/TorInput.vue`, `ui/TorCodeEditor.vue`, `defects/keymap.ts`,
`ui/keys.ts` scope code, `DashboardBoardView.vue`, `TestRunReportView.vue`,
`DashboardGridEditor.vue`, `DefectHeader.vue` `saveRename`, all CSS/token files,
`web/STYLEGUIDE.md`.

REVIEW TIER (A18): zero CSS, token or layout lines move (zero resting pixels
change), while keyboard Escape interaction changes across the touched surfaces;
code review verifies all pins and mutants, and any UI review checks keyboard
interaction with zero pixel drift. ORDER: Z10 (`ui/keys.ts`) first, then Z1
(struck layer close), then Z2-Z9 (P11 written red-first in Task 3.1 before any
rename edit), then Z11 journeys, then gates.

## 8. Found on the way, returned; and not taken

RETURNED WITH MEASURE, OWNER AND FOLLOW-UP SLUG:
(a) **`DefectHeader.saveRename` unmount-blur `PATCH` bug** (measured red on 1440
desktop real Escape `PATCH {"title":"real-esc-draft-desktop"}` and 390
`TorSheet` real Escape `PATCH {"title":"edited-draft-in-sheet-probe"}`) ->
follow-up change **`fix-defect-header-rename-blur-save`** (owner: defects
surface queue; outside this change's keydown-only zone).
(b) **`DashboardGridEditor.onKeydown` deselect leak** (dirty dashboard real
Escape raised `unsaved-confirm` AND cleared `aria-current` from `"true"` to
`null`) -> follow-up change **`fix-dashboard-grid-esc-consumed`** (owner:
dashboards surface queue).
(c) **`DashboardBoardView` `.leave-bar` `keepEditing`** (relies on ignoring
`board-draft`'s capture-phase `defaultPrevented`; button-only today) -> design
note, no-op today (owner: dashboards surface; revisit only if migrated to a
layer ask or given an input).
(d) **Three remaining `type="search"` inputs** (`DashboardTabs.vue` twice,
`DefectCasesSection.vue` once: browser-native Escape-clear on IME) -> follow-up
change **`fix-search-input-type-ime-clear`** (owner: web UI input hygiene
queue).
(e) **Enter-during-composition across inline renames** (`@keydown.enter.prevent`
in `MilestonesTable`, `DefectHeader`, `FilterGroupsEditor`, `LabelKindRegistry`,
and `@keyup.enter` in `SpacesSection`) -> follow-up change
**`fix-inline-enter-composition-guard`** (owner: web UI IME hygiene queue).
(f) **Static scanner arm (L15 extension)** catching local Escape handlers inside
`TorPopover` and unguarded `@keydown.esc.prevent` / `@keyup.esc` -> follow-up
change **`add-escape-law-scanner-arm`** (owner: design-system law scanner
queue).

NOT TAKEN: adding `e.defaultPrevented` to `DashboardBoardView.keepEditing`
(breaks real Escape, hazard 3); adding a dead `isComposing` branch to
`TestRunReportView.onPanelKeydown` (no reachable red oracle, A9); editing
`DefectHeader.saveRename` (out of keydown-only zone); editing `defects/keymap.ts`
or `ui/keys.ts` scope resolution.
