# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): "Spec, review, apply, check, commit,
review, check, commit". THE BATCH LAW (A16 to A19): ONE lane implements
every item as ONE batch over one zone map (design 7), each site keeping
its own red-first pins and named mutants; the spec is reviewed before
implementation; implementers never commit (the master lands by strict
pathspec and re-checks the committed tree, A17). An item that outgrows
its brief STOPS and returns to the master; never widen a zone on your
own call. Commands go through `just dev`, never raw `npm` or `pnpm`;
never run an install through a symlinked `web/node_modules`; `dev lint`
runs ONCE, at the end. Symbols, not line numbers (A4); test mechanics
are the implementer's. ORDER: Z10 (`ui/keys.ts`) first, then Z1 (struck
layer close), then Z2-Z9 (writing P11 red-first in Task 3.1 before any
rename file moves), then Z11 journeys, then gates.

## 0. The spec lane (done before this spec's approval)

- [x] 0.1 Full-tree grep of every Escape handler in `web/src/` outside
      the five picker files, `TorInput` and `layers.ts`; every site
      classified (struck layer close, guarded inline cancel, key
      registry entry gate, or kept/returned).
- [x] 0.2 Measured on `49ebc8a3` / `6783bb57` (zero product code changes
      between them; binary sha256 `e5b61c0273ba11ae`, bundle
      `index-Db0Qlw6l.js`, scratch server on `127.0.0.1:8989`, stopped
      via `scripts/stop-recorded-pid.sh`): real Chromium CDP
      `Input.imeSetComposition` probes (`probe-tip.log` to
      `probe-tip-4.log`) and Vitest jsdom probes (`probe-unit.log`,
      `probe-f1-torfilter.log`), all under `~/.tmp-ci/icg-spec-logs/`.
- [x] 0.3 Verified `TorFilter.onValueEditEsc` and `TorFilterLane.onValueEsc`
      complete (`631be799`), `TorCodeEditor.ESC_STEP` guarded in
      `@codemirror/view`, `TestRunReportView.onPanelKeydown` gated on
      `defaultPrevented` + `!inField`, `DashboardBoardView.keepEditing`
      button-only under `board-draft`'s capture-phase `defaultPrevented`,
      and all seven `ui/keys.ts` consumers audited.
- [x] 0.4 Cut the `design-system` delta ("The popover keyboard contract")
      from the current main spec via rooted
      `~/.tmp-ci/icg-spec-logs/build-deltas.py` (`--root`, cwd default):
      0 words lost, `--check` green.

## 1. Z10: key registry entry gate (`ui/keys.ts`)

- [x] 1.1 Write pin P12 in `web/tests/nav/keys.spec.ts`: (a) surface and
      global `Escape` bindings ignore `ev.isComposing: true` even on an
      empty `<input>` while non-composing empty fires and non-empty is
      held by `escHeldByTextValue`; (b) with an open `pushLayer`, real
      cancelable Escape closes the layer via `layers.ts` without firing
      a registered `Escape` binding (non-blinding guard), while
      `isComposing: true` leaves both layer and binding untouched;
      (c) a `mod: true` binding (`Ctrl+S`/`Ctrl+Z` class) ignores
      `isComposing: true` and still runs non-composing inside `<input>`.
      Read the three `isComposing` legs RED on the tip.
- [x] 1.2 In `web/src/components/ui/keys.ts` (`onKeydown`), guard the
      entry with `if (ev.defaultPrevented || ev.isComposing) return`
      (do NOT touch scope handling or `defects/keymap.ts`).
- [x] 1.3 Verify P12 and all standing cells in `nav/keys.spec.ts` green;
      verify the mutant (`ev.isComposing` dropped) reds all three
      `isComposing` legs of P12.

## 2. Z1: struck layer close (`ResultsTreeSidebar.vue`)

- [x] 2.1 Write pins P1 (IME Escape keeps `TorPopover` and
      `tree-custom-label` open; real cancelable Escape closes via
      `layers.ts` and returns focus to `tree-group-by`) and P2 (source
      law: no Escape handler on `tree-custom-label` outside comments)
      in `web/tests/groupingSettings.spec.ts`; read both RED on the tip.
- [x] 2.2 In `web/src/components/report/ResultsTreeSidebar.vue`, strike
      `@keydown.esc.prevent="menuOpen = false"` from `labelInputEl`
      (keep `.tree-menu-label-editor`'s `@keydown.stop` and add a short
      comment citing the popover keyboard contract).
- [x] 2.3 Verify P1, P2 and all standing cells in
      `groupingSettings.spec.ts` green; verify the mutant (handler
      restored) reds both P1 and P2.

## 3. Z2-Z5: inline cancels (Milestones, DefectHeader, ConsequenceStrip, CustomPatternEditor)

- [x] 3.1 In `web/tests/milestones.spec.ts`, write BOTH pin P3 (wide
      table and narrow card rename inputs ignore `isComposing` and
      `defaultPrevented` Escape; real unconsumed Escape cancels, marks
      `defaultPrevented` and sends no `PATCH` on blur) AND pin P11
      (source check: none of `MilestonesTable.vue`, `DefectHeader.vue`,
      `FilterGroupsEditor.vue`, `LabelKindRegistry.vue` or
      `SpacesSection.vue` binds `@keydown.esc.prevent` or `@keyup.esc`
      outside comments). Read P3 RED on tip and P11 RED across all six
      templates BEFORE editing any rename file.
- [x] 3.2 In `web/src/components/milestones/MilestonesTable.vue`,
      replace both `@keydown.esc.prevent="cancelRename()"` bindings
      (wide and narrow) with `@keydown.esc="onRenameEsc"` where
      `onRenameEsc` checks `if (e.isComposing || e.defaultPrevented)
      return`, calls `e.preventDefault()` and runs `cancelRename()`.
- [x] 3.3 Write pin P4 in `web/tests/defectsHeaderFx.spec.ts`
      (`defect-title-input` ignores `isComposing` and `defaultPrevented`
      Escape with no `PATCH`; real unconsumed Escape cancels and marks
      `defaultPrevented`); read RED on tip.
- [x] 3.4 In `web/src/components/defects/DefectHeader.vue`, replace
      `@keydown.esc.prevent="cancelRename"` with
      `@keydown.esc="onRenameEsc"` using the same two-mark guard and
      `e.preventDefault()` before `cancelRename()` (do NOT touch
      `saveRename`: returned as `fix-defect-header-rename-blur-save`).
- [x] 3.5 Write pins P5 (inside a `#fields` text input and on the root,
      `isComposing` and `defaultPrevented` Escape emit no `cancel` and
      leave `defaultPrevented` untouched; real unconsumed Escape emits
      `cancel`, sets `defaultPrevented` and stops propagation) and P6
      (inside a `TorPopover`, a real cancelable Escape consumed by
      `layers.ts` does not also fire `ConsequenceStrip`'s `cancel`) in
      `web/tests/overlayFocus.spec.ts`; read both RED on tip.
- [x] 3.6 In `web/src/components/defects/ConsequenceStrip.vue`, update
      `onKeydown` to `if (e.key !== 'Escape' || e.isComposing ||
      e.defaultPrevented) return` before `e.preventDefault()`,
      `e.stopPropagation()` and `emit('cancel')`.
- [x] 3.7 Write pin P7 in `web/tests/defectsCustomPatterns.spec.ts`
      (`isAccept` mode ignores `isComposing` and `defaultPrevented`
      Escape on `custom-pattern-msg-input`; real unconsumed Escape
      emits `cancel` and marks `defaultPrevented`; create/edit still
      ignore Escape); read RED on tip.
- [x] 3.8 In `web/src/components/defects/CustomPatternEditor.vue`,
      update `onKeydown` to `if (e.key !== 'Escape' || !isAccept.value
      || e.isComposing || e.defaultPrevented) return`.
- [x] 3.9 Verify P3-P7 and standing specs green (P11 remains red only on
      the three Settings files until Task 4.2); verify each named mutant
      (`e.isComposing` dropped, `e.defaultPrevented` dropped,
      `e.preventDefault()` dropped, `.prevent` restored) reds its pin.

## 4. Z6-Z9: Settings inline renames and TorFilter (`onInputKeydown`, `onTextKeydown`)

- [x] 4.1 Write pins P8 (`web/tests/filterGroupsEditor.spec.ts`, real
      Escape cancels, marks `defaultPrevented`, no `PATCH` on blur), P9
      (`web/tests/labelKinds.spec.ts`, real Escape cancels, marks
      `defaultPrevented`, no `PUT` on blur) and P10
      (`web/tests/spacesManage.spec.ts`, ignores `isComposing` and
      `defaultPrevented` on `keydown` AND ignores `keyup` Escape; real
      unconsumed `keydown` Escape cancels and marks `defaultPrevented`);
      read all three RED on tip.
- [x] 4.2 Update `FilterGroupsEditor.vue`, `LabelKindRegistry.vue` and
      `SpacesSection.vue` so each rename input binds
      `@keydown.esc="onRenameEsc"` (dropping `.prevent` on the first two
      and moving `SpacesSection` from `@keyup.esc` to `@keydown.esc`)
      with `if (e.isComposing || e.defaultPrevented) return;
      e.preventDefault(); <clear editing state>`.
- [x] 4.3 Verify P8-P10, P11 (now green across all six templates) and
      standing specs green; verify each mutant (`e.isComposing`,
      `e.defaultPrevented`, or `e.preventDefault()` dropped; `.prevent`
      or `@keyup.esc` restored) reds its pin.
- [x] 4.4 Write pin P13 in `web/tests/torFilter.spec.ts`:
      `onInputKeydown` real unconsumed Escape blurs AND sets
      `defaultPrevented: true` (RED on tip); `onTextKeydown` ignores
      `defaultPrevented: true` (RED on tip), non-empty real Escape emits
      `''` AND sets `defaultPrevented: true` (RED on tip), empty filter
      leaves `defaultPrevented: false`, `isComposing` emits nothing.
- [x] 4.5 In `web/src/components/filter/TorFilter.vue`, add
      `e.preventDefault()` before `inputEl.value?.blur()` in
      `onInputKeydown`, and update `onTextKeydown` to return early on
      `e.key !== 'Escape' || e.isComposing || e.defaultPrevented ||
      !props.filter` before calling `e.preventDefault()` and
      `emit('update:filter', '')` (touch no other part of `TorFilter.vue`).
- [x] 4.6 Verify P13 and all standing cells in `torFilter.spec.ts`
      green; verify each mutant (`e.preventDefault()` dropped from
      either handler, `e.defaultPrevented` or `e.isComposing` dropped)
      reds P13.

## 5. Z11: journey cells (one cell per class, Chromium CDP)

- [x] 5.1 Create `web/tests/journey/inline-cancels-composition-guard.e2e.ts`
      with three cells using real CDP `Input.imeSetComposition` +
      `page.keyboard.press('Escape')`:
      - J1 (struck layer close): `ResultsTreeSidebar` `tree-custom-label`
        inside `TorPopover` stays open under IME Escape and closes back
        to `tree-group-by` under real Escape.
      - J2 (inline renames): `MilestonesTable` (wide 1440 and narrow
        390) and `DefectHeader` (1440, following design 6 hazard 5)
        stay open with zero `PATCH` under IME Escape and close under
        real Escape.
      - J3 (confirm strip, Settings renames & empty-field keymap):
        `ConsequenceStrip` (`DismissSuggestionAsk` Note on `DefectsView`),
        `FilterGroupsEditor`, `LabelKindRegistry` and `SpacesSection`
        stay open under IME Escape AND close/cancel under real
        unconsumed Escape (guard); empty-input `isComposing` Escape on
        `DefectsView` leaves the defect detail open (`ui/keys.ts`).
- [x] 5.2 Read J1-J3 RED on the tip build and GREEN after the edits;
      verify key mutants red their journey cell.

## 6. The delta, the gates, and the handoff

- [x] 6.1 Run `python3 ~/.tmp-ci/icg-spec-logs/build-deltas.py --root "$(git rev-parse --show-toplevel)" --check`
      against the active repository root: exit 0, `TOTAL lost words: 0`.
- [x] 6.2 Run the web and repo gates: all touched unit specs, the three
      law specs (`designSystemLaw.spec.ts`, `glyphLaw.spec.ts`,
      `reportTypeFloor.spec.ts`), `vue-tsc`, `bash scripts/token-lint.sh`,
      `bash scripts/check-vocabulary.sh`, `just dev typos`,
      `openspec validate fix-inline-cancels-composition-guard --strict`,
      the zone's eslint, and `just dev lint` ONCE at the end.
- [x] 6.3 Handoff report: complete files-touched list (strict pathspec),
      red-before/green-after tails and mutant matrix, zero resting-pixel
      change note (no CSS/token/layout edits; keyboard Escape
      interactions verified on touched surfaces), and design 8's six
      returned items verbatim with their owners and follow-up slugs
      (`fix-defect-header-rename-blur-save`,
      `fix-dashboard-grid-esc-consumed`, `DashboardBoardView` design
      note, `fix-search-input-type-ime-clear`,
      `fix-inline-enter-composition-guard`, `add-escape-law-scanner-arm`).
