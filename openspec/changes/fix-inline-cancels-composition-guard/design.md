# Design — fix-inline-cancels-composition-guard

Basis: the follow-up queued in `openspec/FOLLOWUPS.md` (2026-12-10 20:47 beat,
verbatim in the proposal) and the master's spec brief, against tip `49ebc8a3`
(`design-testorama-allure-architecture`). RECORDS: `fix-house-picker-models-2`
(archived 2026-12-11, design 3, 8e and fix round `631be799`), `design-system`
"The popover keyboard contract" (Escape owned by the layer stack's
capture-phase listener, never a local Escape handler), `web/STYLEGUIDE.md`
("Esc in a text field"). CODE READ: `ResultsTreeSidebar.vue` (`labelInputEl`,
`menuOpen`, `TorPopover`), `MilestonesTable.vue` (`cancelRename`,
`commitRename`, `renameSettled`), `DefectHeader.vue` (`cancelRename`,
`saveRename`, `renameEl`), `ConsequenceStrip.vue` (`onKeydown`, `#fields`
callers `DismissSuggestionAsk.vue`, `MuteDefectCases.vue`,
`ResultDefectLinks.vue`), `CustomPatternEditor.vue` (`onKeydown`, `isAccept`,
mounted in `CustomPatternsSection.vue` inside `RegistryLane.vue`),
`FilterGroupsEditor.vue` (`editingId`, `commitRename`),
`LabelKindRegistry.vue` (`editingName`, `saveName`), `SpacesSection.vue`
(`renamingId`, `rename`), `TorFilterLane.vue` (`onValueEsc`), `TorFilter.vue`
(`onValueEditEsc`, `onInputKeydown`, `onTextKeydown`, `gripKey`),
`DashboardBoardView.vue` (`board:exit-focus`, `keepEditing`, `draftLayer`),
`TestRunReportView.vue` (`onPanelKeydown`), `DashboardGridEditor.vue`
(`onKeydown`), `ui/TorCodeEditor.vue` (`ESC_STEP`, verified in
`@codemirror/view` `InputState.handleEvent` and `ignoreDuringComposition`),
`defects/keymap.ts` (`installDefectsKeys`), `ui/keys.ts` (`onKeydown`,
`escHeldByTextValue`), `ui/layers.ts` (`onEsc`, `escHeldByEntry`).

THE MEASURE (clone `~/.tmp-ci/icg-spec`, branch `icg-spec`, base `49ebc8a3`,
private offline `web/node_modules`, no symlink). Built via `just dev web build
--quiet` (binary sha256 `e5b61c0273ba11ae`, bundle `index-Db0Qlw6l.js`), served
on `127.0.0.1:8989` (backgrounded via `setsid nohup`, streams closed, pid
recorded and stopped via `scripts/stop-recorded-pid.sh`) over a clean demo +
journey seed plus probe fixtures (one filter group, one space, one dashboard)
through the public API. Probed in Chromium with real CDP
`Input.imeSetComposition` (`probe-tip.log` to `probe-tip-4.log`) and Vitest
jsdom (`probe-unit.log`), all under `~/.tmp-ci/icg-spec-logs/`.

## 0. The batch under A16, and the full-tree audit

One class under A16 (layer-owned Escape vs guarded inline cancels), one spec,
one lane, one code review. Full-tree grep of every Escape handler outside the
five picker files (`TorGroupByPicker`, `TorFilterPicker`, `RunSwitcher`,
`MilestoneCombobox`, `ResultDefectLinks`), `TorFilter`, `TorInput` and
`layers.ts`:

| Site (component / symbol) | Class | Measured on `49ebc8a3` under IME Escape | Action |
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
| `TorFilterLane` (`onValueEsc`) | Inline cancel | Already guarded in `631be799` (`isComposing \|\| defaultPrevented`) | **DONE** |
| `ui/keys.ts` (`onKeydown`) | Key registry entry gate | Empty input `isComposing` fired `defects:Escape` & `board:exit-focus` | **GUARD** (1 line) |
| `defects/keymap.ts` (`installDefectsKeys`) | Keymap registrations | Rides `ui/keys.ts` | **KEEP** |
| `DashboardBoardView` (`board:exit-focus`) | Keymap surface binding | Rides `ui/keys.ts` (fixed by registry guard) | **KEEP** |
| `DashboardBoardView` (`.leave-bar` `keepEditing`) | Button-only dirty bar | `inputs: 0`; `defaultPrevented: true` at target from `board-draft` | **KEEP** (hazard 3) |
| `TestRunReportView` (`onPanelKeydown`) | Non-field pane ladder | Already checks `defaultPrevented` + `!inField`; hash unmoved | **KEEP** |
| `ui/TorCodeEditor` (`ESC_STEP`) | CodeMirror keymap | `@codemirror/view` `ignoreDuringComposition` + `defaultPrevented` | **KEEP** |
| `DashboardGridEditor` (`onKeydown`) | Non-editable grid card | `target !== currentTarget` (no input); dirty-ask leak returned | **RETURN** (8b) |

## 1. The law: layer closes struck, inline cancels guarded, registry entry gate

The picker batch (`fix-house-picker-models-2`, design 3) established the binary
distinction codified here into `design-system` ("The popover keyboard
contract"): (1) **Layer close (STRUCK):** any control inside a `TorPopover`,
`TorDialog`, `TorFullscreen` or `TorSheet` whose Escape closes that layer
carries NO local Escape handler; `ui/layers.ts` `onEsc` owns Escape in capture
phase on `window`, leaving `event.isComposing` unconsumed for the input method
and marking `event.preventDefault()` when it closes or asks the top layer.
(2) **Inline cancel (GUARDED):** an in-flow text field or inline editor with no
layer of its own keeps its local Escape handler, bound on `keydown` (never
`keyup`), with NO `.prevent` modifier on the Vue binding, matching
`TorFilter.onValueEditEsc` and `TorFilterLane.onValueEsc`:
`if (e.isComposing || e.defaultPrevented) return; e.preventDefault(); <cancel>`.
An input method's Escape stays untouched, a consumed Escape from an enclosing
layer never double-acts, and a real unconsumed Escape marks `defaultPrevented`
so bubbling keymap bindings do not also fire. (3) **Key registry entry gate
(`ui/keys.ts` `onKeydown`):** because a guarded inline cancel leaves an IME
Escape unprevented so the input method can cancel its composition, that event
bubbles to `window`; `ui/keys.ts` `onKeydown` MUST return early on
`ev.isComposing` beside `ev.defaultPrevented`, matching `layers.ts` `onEsc`,
else any empty inline field bypasses `escHeldByTextValue` and fires surface or
global Escape bindings.

## 2. Struck layer close: ResultsTreeSidebar

**Measure** (`probe-tip.log`). On `/projects/demo/testruns/<runId>`, opening
`tree-group-by` (`TorPopover`, `kind="menu"`), clicking `tree-group-custom`,
typing `"sev"` into `tree-custom-label` and sending CDP
`Input.imeSetComposition({ text: 'ka' })` then `Escape`: `layers.ts` left the
key unconsumed (`keydown@cap composing=true prevented=false`), and the input's
`@keydown.esc.prevent="menuOpen = false"` closed the popover (`popVisible:
false`, input `<gone>`, focus on `tree-group-by`). On a real Escape, `layers.ts`
capture-phase `onEsc` closes the popover and returns focus to `tree-group-by`
(`popVisibleReal: false`, `activeReal: "tree-group-by"`) even past
`.tree-menu-label-editor`'s `@keydown.stop` (bubble-phase stop cannot block a
capture-phase listener on `window`). **Ruling.** Strike
`@keydown.esc.prevent="menuOpen = false"` from `labelInputEl` in
`ResultsTreeSidebar.vue` (with a comment citing the popover keyboard contract).
IME Escape keeps the popover open and `tree-custom-label` mounted with its
text; real Escape closes through the stack onto `tree-group-by`. **Pins P1, P2,
J1.**

## 3. The house's inline cancels

**3.1 MilestonesTable (two sites: wide table and narrow card).** Measure
(`probe-tip.log`): both the wide `<table>` rename input and narrow card rename
input (`input[aria-label="Milestone name"]`) bind
`@keydown.esc.prevent="cancelRename()"`. At 1440 wide and 390 narrow, CDP IME
Escape (`"Release 1.3ka"`) unmounted the input (`visibleAfter: false`,
`after: "<gone>"`, focus on `body`; `patches: []` because `renameSettled`
guards unmount blur). Ruling: replace both template bindings with
`@keydown.esc="onRenameEsc"` using `if (e.isComposing || e.defaultPrevented)
return; e.preventDefault(); cancelRename()`. **Pins P3, J2.**

**3.2 DefectHeader.** Measure (`probe-tip.log`, `probe-tip-2.log`): `renameEl`
(`defect-title-input`) binds `@keydown.esc.prevent="cancelRename"`. At 1440
desktop and inside 390 `TorSheet`, CDP IME Escape (`"ka"`) unmounted the input
(`visibleAfter: false`, focus on `body`; at 390 `sheetStillOpenAfterIme:
true`). On desktop, unmount blur also fired `@blur="saveRename"` and sent
`PATCH {"title":"ka"}` (pre-existing `saveRename` bug also observed on desktop
and 390 `TorSheet` real Escape; returned in 8a because `saveRename` is outside
the keydown-only zone). Ruling: replace `@keydown.esc.prevent="cancelRename"`
with `@keydown.esc="onRenameEsc"` behind the two-mark guard + `e.preventDefault()`.
Under IME Escape the input stays mounted so unmount blur never fires. **Pins
P4, J2.**

**3.3 ConsequenceStrip.** Measure (`probe-tip.log`, `probe-tip-2.log`,
`probe-unit.log`): in-flow `role="group"` confirm strip (no layer) whose
`#fields` slot hosts real `<input type="text">` fields (`DismissSuggestionAsk`
`dismiss-ask-note`, `MuteDefectCases` `mute-reason`) and which mounts inside
`TorPopover` (`ResultDefectLinks`) and `TorSheet` (390 `DefectView`). On both
`DefectsView` (`"reason ka"`) and `TestRunReportView` Defects tab (`"hi ka"`),
CDP IME Escape on `dismiss-ask-note` fired `ConsequenceStrip.onKeydown`,
destroying the strip (`stripVisible: false`, focus on `body`). In jsdom, both
`isComposing: true` and `defaultPrevented: true` emitted `cancel`. Ruling:
guard `ConsequenceStrip.onKeydown` with `if (e.key !== 'Escape' ||
e.isComposing || e.defaultPrevented) return` before `e.preventDefault()`,
`e.stopPropagation()` and `emit('cancel')`. The `defaultPrevented` guard also
stops double-acting and focus races when `layers.ts` already consumed Escape
for an enclosing `TorPopover` or `TorSheet`. **Pins P5, P6, J3.**

**3.4 CustomPatternEditor.** Measure (`probe-unit.log`): mounted in-flow inside
`CustomPatternsSection` in `RegistryLane`'s scroller (no layer), holding
`RegexField` textareas (`custom-pattern-msg-input`,
`custom-pattern-trace-input`) and a title input. Under `isAccept`, `onKeydown`
cancels the accept editor and returns focus to the proposal row's Accept
button. In jsdom, both `isComposing: true` and `defaultPrevented: true` Escape
on `custom-pattern-msg-input` emitted `cancel`. Ruling: guard `onKeydown` with
`if (e.key !== 'Escape' || !isAccept.value || e.isComposing ||
e.defaultPrevented) return`; create and edit modes stay unaffected. **Pin P7.**

**3.5 The three discovered Settings inline renames.** Measure (`probe-tip.log`):
full-tree grep found three Settings inline rename inputs of the same class
under A16, all red on `49ebc8a3` in Chromium CDP: `FilterGroupsEditor`
(`@keydown.esc.prevent="editingId = null"`, `"Probe Groupka"` -> `<gone>`;
`commitRename` guards `editingId.value !== g.id`), `LabelKindRegistry`
(`@keydown.esc.prevent="editingName = null"`, `"ka"` -> `<gone>`; `saveName`
guards `editingName.value !== k.kind`), and `SpacesSection`
(`@keyup.esc="renamingId = null"`, `"Probe Spaceka"` -> `<gone>`; `keyup` adds
the hazard that `compositionend` can clear `isComposing` before `keyup` runs).
Ruling: each binds `@keydown.esc="onRenameEsc"` (dropping `.prevent` on the
first two and moving `SpacesSection` from `@keyup.esc` to `@keydown.esc`) with
`if (e.isComposing || e.defaultPrevented) return; e.preventDefault(); <clear
editing state>`. **Pins P8, P9, P10, P11, J3.**

**3.6 Already done: TorFilterLane.** `TorFilterLane.onValueEsc` landed in
`631be799` with `if (e.isComposing || e.defaultPrevented) return;
e.preventDefault(); props.ops.cancelValueEdit()` on
`@keydown.esc.stop="onValueEsc"`. Verified on `49ebc8a3`; untouched.

## 4. The read-and-kept sites and the key registry entry guard

**4.1 `ui/keys.ts` `onKeydown` entry gate and `defects/keymap.ts`.** Measure
(`probe-tip.log`, `probe-tip-4.log`, `probe-unit.log`): `defects/keymap.ts`
(`installDefectsKeys`) registers declarative bindings into `ui/keys.ts`, which
owns the bubble-phase `window` keydown listener. `ui/keys.ts` `onKeydown`
checks `ev.defaultPrevented` without `ev.isComposing`, and `escHeldByTextValue`
returns `false` on any empty input (`value === ''`). Measured live on
`49ebc8a3`: an `isComposing: true` Escape on an empty input inside `DefectsView`
fired `defects:Escape` (`prevented: true`, navigated to `/defects`,
`detailVisible: false`), and on a focused board (`?focus=w1`) fired
`board:exit-focus` (`prevented: true`, stripped `?focus=w1`); in jsdom it fired
a registered surface Escape binding. Because `DismissSuggestionAsk` Note,
`MuteDefectCases` Reason, `CustomPatternEditor` trace and cleared rename inputs
can be empty, guarding those inline cancels without guarding `ui/keys.ts`
leaves `defects:Escape` able to cancel the strip or close the defect detail
anyway. Ruling: add `|| ev.isComposing` to the first guard in `ui/keys.ts`
`onKeydown` (`if (ev.defaultPrevented || ev.isComposing) return`). Do NOT touch
`ui/keys.ts` scope code (`ordered`, `topModalLayer`, `escHeldByTextValue`,
`candidates`) or `defects/keymap.ts`. **Pins P12, J3.**

**4.2 DashboardBoardView (`board:exit-focus` and `.leave-bar` `keepEditing`).**
Measure (`probe-tip.log`, `probe-tip-4.log`): `board:exit-focus` is a
`ui/keys.ts` surface binding (covered by 4.1; untouched). `.leave-bar`
(`unsaved-confirm`, `@keydown.esc.stop.prevent="keepEditing"`) holds ZERO text
inputs (`inputs: 0`; buttons `Keep editing`, `Discard`, `Save` alone), so no
IME composition starts there (`TorFilter.gripKey` ruling). Crucially, on a real
Escape from `unsaved-keep`, `layers.ts` capture-phase `onEsc` runs FIRST on the
dirty `board-draft` layer and sets `defaultPrevented: true` before the event
reaches `.leave-bar` (measured at target: `defaultPrevented: true, isComposing:
false, cancelable: true`). Adding a `defaultPrevented` guard to `keepEditing`
breaks real Escape on the leave bar. Both sites stay untouched (hazard 3; 8c).

**4.3 TestRunReportView, TorCodeEditor, DashboardGridEditor.**
`TestRunReportView.onPanelKeydown` (`probe-tip-3.log`) already checks
`if (e.defaultPrevented) return` and `if (!inField) onDefectDetailClose()`: an
empty-input `isComposing` Escape inside `.rp-right` left `#tab=defects&pick=...`
untouched while real Escape on the close button dismissed the pick; untouched
(no reachable red oracle). `ui/TorCodeEditor` `ESC_STEP` is verified in
`@codemirror/view` (`InputState.handleEvent` bails on `ignoreDuringComposition`
before `runHandlers`, which stops on `defaultPrevented`); untouched.
`DashboardGridEditor.onKeydown` (`probe-tip.log`) is gated on
`e.target !== e.currentTarget` on the non-editable `<div tabindex="0">` card
(no composition possible); its dirty-draft `defaultPrevented` deselect leak
(`aria-current` cleared behind `unsaved-confirm`) is returned in 8b.

## 5. Pins and the mutants that red them

| # | Site / Class | Tier | The pin (written red-first where noted) | Red (the mutant) |
|---|---|---|---|---|
| P1 | `ResultsTreeSidebar` | unit (`groupingSettings.spec.ts`) | `isComposing: true` Escape on `tree-custom-label` keeps `TorPopover` open and text intact (RED on tip); real cancelable Escape closes via `layers.ts` onto `tree-group-by` (guard) | `@keydown.esc.prevent="menuOpen = false"` restored on `tree-custom-label` |
| P2 | `ResultsTreeSidebar` | unit (source law, `groupingSettings.spec.ts`) | `ResultsTreeSidebar.vue` outside comments declares no `.esc` or `Escape` keydown handler on `tree-custom-label` (RED on tip) | Any local Escape handler restored on `tree-custom-label` |
| P3 | `MilestonesTable` x2 | unit (`milestones.spec.ts`) | Wide table and narrow card rename inputs ignore `isComposing` and `defaultPrevented` Escape (input stays mounted, draft intact; RED on tip); real unconsumed Escape cancels, marks `defaultPrevented`, no `PATCH` on blur (guard) | `e.isComposing` dropped, `e.defaultPrevented` dropped, or `.prevent` restored on either binding |
| P4 | `DefectHeader` | unit (`defectsHeaderFx.spec.ts`) | `defect-title-input` ignores `isComposing` and `defaultPrevented` Escape (mounted, draft intact, no `PATCH`; RED on tip); real unconsumed Escape cancels and marks `defaultPrevented` (guard) | `e.isComposing` dropped, `e.defaultPrevented` dropped, or `.prevent` restored |
| P5 | `ConsequenceStrip` | unit (`overlayFocus.spec.ts`) | Inside a `#fields` text input and on root, `isComposing` and `defaultPrevented` Escape emit no `cancel` and leave `defaultPrevented` untouched (RED on tip); real unconsumed Escape emits `cancel` once, sets `defaultPrevented`, stops propagation (guard) | `e.isComposing` or `e.defaultPrevented` dropped in `ConsequenceStrip.onKeydown` |
| P6 | `ConsequenceStrip` in `TorPopover` | unit (`overlayFocus.spec.ts`) | Inside an open `TorPopover`, a real cancelable Escape is consumed by `layers.ts` (`defaultPrevented: true`) and `ConsequenceStrip` does NOT also emit `cancel` (RED on tip) | `e.defaultPrevented` dropped from `ConsequenceStrip.onKeydown` |
| P7 | `CustomPatternEditor` | unit (`defectsCustomPatterns.spec.ts`) | In `isAccept` mode, `isComposing` and `defaultPrevented` Escape on `custom-pattern-msg-input` emit no `cancel` (RED on tip); real unconsumed Escape emits `cancel` and marks `defaultPrevented`; create/edit still ignore Escape (guards) | `e.isComposing` or `e.defaultPrevented` dropped from `CustomPatternEditor.onKeydown` |
| P8 | `FilterGroupsEditor` | unit (`filterGroupsEditor.spec.ts`) | Group rename input ignores `isComposing` and `defaultPrevented` Escape (stays open; RED on tip); real unconsumed Escape cancels, marks `defaultPrevented`, no `PUT` on blur (guard) | Guard dropped or `.prevent` restored |
| P9 | `LabelKindRegistry` | unit (`labelKinds.spec.ts`) | Display-name rename input ignores `isComposing` and `defaultPrevented` Escape (stays open; RED on tip); real unconsumed Escape cancels, marks `defaultPrevented`, no `PUT` on blur (guard) | Guard dropped or `.prevent` restored |
| P10 | `SpacesSection` | unit (`spacesManage.spec.ts`) | Space rename input ignores `isComposing` and `defaultPrevented` Escape on `keydown` AND ignores `keyup` Escape (stays open; RED on tip); real unconsumed `keydown` Escape cancels and marks `defaultPrevented` (guard) | Guard dropped, or `@keyup.esc` restored instead of `@keydown.esc` |
| P11 | Rename source law | unit (source check across specs) | None of `MilestonesTable`, `DefectHeader`, `FilterGroupsEditor`, `LabelKindRegistry`, `SpacesSection` binds `@keydown.esc.prevent` or `@keyup.esc` outside comments (RED on tip) | `.prevent` or `@keyup.esc` restored on any of the six rename templates |
| P12 | `ui/keys.ts` | unit (`nav/keys.spec.ts`) | Registered surface and global `Escape` bindings do NOT run when `ev.isComposing` is true even on an empty `<input>` (`value === ''`) (RED on tip); non-composing Escape on empty input runs, non-empty still held by `escHeldByTextValue` (guards) | `ev.isComposing` dropped from `ui/keys.ts` `onKeydown` |
| J1 | Class 1: struck layer close | journey (`inline-cancels-composition-guard.e2e.ts`) | `ResultsTreeSidebar` `tree-custom-label` in `TorPopover`: real CDP `Input.imeSetComposition` + Escape keeps popover and input open (RED on tip); real Escape closes onto `tree-group-by` | Local `@keydown.esc.prevent` restored on `tree-custom-label` |
| J2 | Class 2a: inline renames | journey (same file, 1440 & 390) | `MilestonesTable` (wide 1440 and narrow 390) and `DefectHeader` (1440): real CDP IME Escape keeps each rename input open with zero `PATCH` requests (RED on tip); real Escape closes the input | `e.isComposing` dropped on any rename handler |
| J3 | Class 2b + registry: strip, Settings & empty-field keymap | journey (same file, 1440) | `ConsequenceStrip` (`DismissSuggestionAsk` Note on `DefectsView`), `FilterGroupsEditor`, `LabelKindRegistry` and `SpacesSection`: real CDP IME Escape keeps each open (RED on tip); empty-input `isComposing` Escape on `DefectsView` leaves defect detail mounted (RED on tip via `ui/keys.ts`) | Guard dropped on `ConsequenceStrip`, any Settings rename, or `ui/keys.ts` |

## 6. Hazards

1. **The keymap's Escape scope law against an inline cancel (`ui/keys.ts` vs
   inline fields):** `ui/keys.ts` `onKeydown` runs in bubble phase on `window`
   after component handlers and checks `escHeldByTextValue`, which returns
   `true` ONLY while `input.value !== ''`. Two failure modes follow: (a) on a
   REAL Escape in an empty inline field (cleared rename or empty
   `DismissSuggestionAsk` Note), omitting `e.preventDefault()` lets Escape
   bubble into `ui/keys.ts` and ALSO fire `defects:Escape` or `tor:zen-esc`,
   closing the detail or exiting zen in the same keypress; every inline cancel
   MUST call `e.preventDefault()` after its guards pass. (b) On an IME Escape
   (`isComposing: true`), the inline cancel MUST NOT call `e.preventDefault()`,
   so the unprevented event bubbles to `window`; without `ev.isComposing` at
   `ui/keys.ts` `onKeydown` entry, any empty inline field fails
   `escHeldByTextValue` and fires `defects:Escape` / `board:exit-focus` /
   `tor:zen-esc` (proven red in Chromium and jsdom).
2. **Vue `.prevent` runs BEFORE the handler:** Vue 3's `withModifiers` runs
   `e.preventDefault()` before calling `@keydown.esc.prevent="fn"`, making
   `if (e.defaultPrevented) return` inside `fn` unconditionally dead. Drop
   `.prevent` from every guarded `@keydown.esc` and call `e.preventDefault()`
   inside the handler after the guard.
3. **`DashboardBoardView` `.leave-bar` `keepEditing` trap:** `draftLayer`
   (`board-draft`) sits dirty on `layers.ts`, so real Escape on `unsaved-keep`
   arrives with `e.defaultPrevented === true` set by `layers.ts` capture-phase
   `onEsc` (measured in Chromium). Adding a `defaultPrevented` guard to
   `keepEditing` breaks real Escape on the leave bar (and
   `dashboardsUxOverhaul.spec.ts` uses a non-cancelable jsdom event so it would
   NOT catch that regression).
4. **`SpacesSection` `@keyup.esc` timing:** `compositionend` can fire between
   `keydown` and `keyup`, leaving `e.isComposing === false` on `keyup`; move to
   `@keydown.esc="onRenameEsc"`.
5. **`DefectHeader` pre-existing `saveRename` blur on real Escape:** cancelling
   an EDITED draft triggers unmount `blur` -> `saveRename` -> `PATCH` (returned
   in 8a). In J2's real-Escape guard on `DefectHeader`, do NOT edit the seeded
   title before the final real Escape so J2 tests this change's law cleanly
   without depending on 8a.
6. **`ConsequenceStrip` inside `TorPopover` / `TorSheet`:** `layers.ts` runs in
   capture phase on `window`, so `e.stopPropagation()` never blocks the stack;
   `e.defaultPrevented` stops double-acting when the layer consumed Escape.
7. **`ResultsTreeSidebar` `@keydown.stop`:** `.tree-menu-label-editor` carries
   bubble-phase `@keydown.stop`, which cannot block `layers.ts` capture-phase
   `onEsc`, so real Escape still closes `TorPopover` after the strike.
8. **jsdom `cancelable: true` & CDP timing:** `preventDefault()` is a no-op in
   jsdom unless `KeyboardEvent` sets `cancelable: true`. Playwright's real IME
   probe uses `cdp.send('Input.imeSetComposition', ...)` then
   `page.keyboard.press('Escape')` in Chromium.

## 7. Zones, the delta, the review tier, and the order

ELEVEN ZONES. Z1 `web/src/components/report/ResultsTreeSidebar.vue` (strike
`@keydown.esc.prevent`). Z2 `web/src/components/milestones/MilestonesTable.vue`
(both rename inputs). Z3 `web/src/components/defects/DefectHeader.vue` (rename
keydown only). Z4 `web/src/components/defects/ConsequenceStrip.vue`
(`onKeydown`). Z5 `web/src/components/defects/CustomPatternEditor.vue`
(`onKeydown`). Z6 `web/src/components/settings/FilterGroupsEditor.vue` (rename
input). Z7 `web/src/components/settings/LabelKindRegistry.vue` (rename input).
Z8 `web/src/components/settings/SpacesSection.vue` (rename input, `keyup` ->
`keydown`). Z9 `web/src/components/ui/keys.ts` (`onKeydown` entry `ev.isComposing`
only; scope code untouched). Z10 unit specs (`groupingSettings.spec.ts`,
`milestones.spec.ts`, `defectsHeaderFx.spec.ts`, `overlayFocus.spec.ts`,
`defectsCustomPatterns.spec.ts`, `filterGroupsEditor.spec.ts`,
`labelKinds.spec.ts`, `spacesManage.spec.ts`, `nav/keys.spec.ts`) + journey
`web/tests/journey/inline-cancels-composition-guard.e2e.ts`. Z11 delta
`specs/design-system/spec.md` (derived by
`~/.tmp-ci/icg-spec-logs/build-deltas.py`, `--check` the gate, 0 words lost).

NOT TOUCHED: the five picker files, `TorFilter.vue`, `TorFilterLane.vue`,
`ui/TorPopover.vue`, `ui/layers.ts`, `ui/TorInput.vue`, `ui/TorCodeEditor.vue`,
`defects/keymap.ts`, `ui/keys.ts` scope code, `DashboardBoardView.vue`,
`TestRunReportView.vue`, `DashboardGridEditor.vue`, `DefectHeader.vue`
`saveRename`, all CSS and token files, `web/STYLEGUIDE.md`.

REVIEW TIER (A18): zero CSS, token or layout lines move (zero resting pixels
change), while keyboard Escape interaction changes on the report tree menu,
Milestones table, Defects header/strips and Settings Filters/Labels/Spaces;
code review verifies all pins and mutants, and any UI review verifies keyboard
interaction with zero resting-pixel drift. ORDER: Z9 (`ui/keys.ts`) first, then
Z1 (struck layer close), then Z2-Z8 (inline cancels), then Z10 journeys, then
gates.

## 8. Found on the way, returned; and not taken

RETURNED WITH THE MEASURE: (a) **`DefectHeader.saveRename` unmount-blur `PATCH`
bug**: `saveRename` never checks `if (!editing.value) return`, so cancelling an
edited title via real Escape on 1440 desktop sent
`PATCH {"title":"real-esc-draft-desktop"}` (`probe-tip-2.log`), and closing 390
`TorSheet` via real Escape with an edited rename sent
`PATCH {"title":"edited-draft-in-sheet-probe"}` (`probe-tip.log`); outside the
keydown-only zone. (b) **`DashboardGridEditor.onKeydown` deselect leak**: on a
dirty dashboard draft, real Escape on a selected widget card both raised
`unsaved-confirm` (`defaultPrevented: true`) and cleared `aria-current` from
`"true"` to `null` (`probe-tip.log`); non-editable card, not an IME site.
(c) **`DashboardBoardView` `.leave-bar` `keepEditing`**: relies on ignoring
`board-draft`'s capture-phase `defaultPrevented` (`probe-tip.log`); button-only
today, no composition risk, noted if ever migrated to a layer ask or given an
input. (d) **`TorFilter.onTextKeydown`**: checks `!e.isComposing` without
`!e.defaultPrevented`; picker file, out of zone. (e) **Three remaining
`type="search"` inputs** (`DashboardTabs.vue` twice, `DefectCasesSection.vue`
once): browser-native Escape-clear during IME composition (`ResultDefectLinks`
UI-F2 class), not local Escape handlers. (f) **`@keydown.enter.prevent` during
IME composition** across inline renames: separate key class. (g) **Static
scanner arm (L15 extension)** catching local Escape handlers inside
`TorPopover` and unguarded `@keydown.esc.prevent` / `@keyup.esc` across
`web/src`.

NOT TAKEN: adding `e.defaultPrevented` to `DashboardBoardView.keepEditing`
(breaks real Escape, hazard 3); adding a dead `isComposing` check to
`TestRunReportView.onPanelKeydown`'s `!inField` branch (no reachable red
oracle, A9); editing `DefectHeader.saveRename` (out of keydown-only zone);
editing `defects/keymap.ts` or `ui/keys.ts` scope resolution.
