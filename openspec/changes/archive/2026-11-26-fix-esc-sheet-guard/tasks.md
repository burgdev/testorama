# Tasks

- [x] 1. `TorInput` — the T2 text-field primitive; clear on the first Esc, the live region, `:esc-clear="false"`. ZONE: `ui/TorInput.vue`. ORACLE: `tests/ui/TorInput.spec.ts` (11).
- [x] 2. `layers.ts` — the exception is the opt-in `data-tor-esc-self` (`escHeldByEntry`); no contenteditable consumes Esc by default. ORACLE: `tests/ui/layers.spec.ts`.
- [x] 3. `TorCodeEditor` wears the opt-in; its step-out unchanged. ORACLE: `tests/torCodeEditor.spec.ts` asserts the opt-in.
- [x] 4. `TorSheet` — the dirty contract and the ask bar, interposed on every close path. ORACLE: B1–B5, both themes, 1440 and 390.
- [x] 5. The replay-owed probe (`dirtyAskReplayOwed`, `askTopDirtyLayer(replayOwed)`) in `layers.ts` + `useLayerRouter.ts`.
- [x] 6. The second-open inert defect (pre-existing): fixed, pinned in `tests/nav/primitives.spec.ts`.
- [x] 7. The docs: `STYLEGUIDE.md`, the `TorInput` chapter + section + index row, the `TorDialog` / `TorSheet` / `TorCodeEditor` chapters.
- [x] 8. Landed: `e9188f38`, 18 files by pathspec from the isolated tree.
- [x] 9. The fresh-context code review of `e9188f38`: FIX-FIRST — one P1, five P2.
- [x] 10. The opus UI review live at 1440 and 390, both themes, from a pristine `git archive` build of `e9188f38` (also the pristine-HEAD verification: `vue-tsc -b` clean, vite built): FIX-FIRST — one P0, three P1, three P2. Report: `_work/ds-followups/review-ui/README.md`.
- [x] 11. Fix round 1: all sixteen items with pins (the six from the code review, the three it could not verify, the seven from the UI review), plus two fixes the evidence run surfaced (a bottom sheet's mask tap did nothing; the ask's focus contract). The sheet's exit animation, which the original change had lost, was restored behind a kept root with a 400ms cap. The round was interrupted twice by the providers' usage caps and finished on sonnet.
- [x] 12. The re-reviews: the code review APPROVED with three notes; the opus UI review live FIX-FIRST (a tap on the fading mask re-showed the ask and the next open started with it; no pressed feedback on the danger button in dark; a stale section note). Round 3 fixed them (a close request is ignored unless the sheet is open and has a layer; a dark-only pressed token; the note; the owed-Discard path documented; the new lint warnings silenced with reasons) and the opus re-check APPROVED live. The code review's notes are closed.
- [x] 13. Archive.

Landed: the change itself at `e9188f38` (18 files) and its fix rounds at `23cf2ae1` (20 files). The committed tree was verified on a pristine archive: the zone check, the release build, eslint with 0 errors, 304 tests and none failing, the vocabulary gate. The delta stays in the archive unsynced, like the earlier archives; the owner may call for a sync.
