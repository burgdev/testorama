# Tasks

- [x] 1. `TorInput` — the T2 text-field primitive; clear on the first Esc, the live region, `:esc-clear="false"`. ZONE: `ui/TorInput.vue`. ORACLE: `tests/ui/TorInput.spec.ts` (11).
- [x] 2. `layers.ts` — the exception is the opt-in `data-tor-esc-self` (`escHeldByEntry`); no contenteditable consumes Esc by default. ORACLE: `tests/ui/layers.spec.ts`.
- [x] 3. `TorCodeEditor` wears the opt-in; its step-out unchanged. ORACLE: `tests/torCodeEditor.spec.ts` asserts the opt-in.
- [x] 4. `TorSheet` — the dirty contract and the ask bar, interposed on every close path. ORACLE: B1–B5, both themes, 1440 and 390.
- [x] 5. The replay-owed probe (`dirtyAskReplayOwed`, `askTopDirtyLayer(replayOwed)`) in `layers.ts` + `useLayerRouter.ts`.
- [x] 6. The second-open inert defect (pre-existing): fixed, pinned in `tests/nav/primitives.spec.ts`.
- [x] 7. The docs: `STYLEGUIDE.md`, the `TorInput` chapter + section + index row, the `TorDialog` / `TorSheet` / `TorCodeEditor` chapters.
- [x] 8. Landed: `e9188f38`, 18 files by pathspec from the isolated tree.
- [ ] 10. The fresh-context code review of `e9188f38` (owed — the landing ran ahead of it).
- [ ] 11. The opus UI review live at 1440 and 390, both themes (owed), from a pristine `git archive` build — which is also the pristine-HEAD verification.
- [ ] 12. Archive.
