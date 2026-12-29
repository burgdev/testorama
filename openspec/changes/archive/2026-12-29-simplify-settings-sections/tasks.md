# Tasks: simplify-settings-sections

Rulings (R, N), cells (J, U) and mutants are in `design.md`. Each cell is written first and seen
red, then the code. The two lots land apart; the change stays open, its deltas unapplied, until
lot 2 lands. The implementer never commits. `dev lint` once, at the end of each lot.

## 1. Lot 1: the list, the switch, the addresses

- [x] 1.1 `fix-version-label-scope-view` and lot 1b of `fix-loading-states` are on `main`. If lot 3
      of `fix-touch-floors` is too, read what it moved in `SettingsView.vue`.
- [x] 1.2 `settings-sections.e2e.ts` with J1 to J3 and `settingsAddress.spec.ts` with U1, red at the
      base; the base side of the pair shot.
- [x] 1.3 The list with its scopes, the labels, the two headings (R1 to R3); U2, U4, U5.
- [x] 1.4 The merges and Server's About (R4, N7); U3.
- [x] 1.5 Two scopes; the Space scope, its select, its reads and the empty pages leave (R5, N6);
      the caption leaves (R8).
- [x] 1.6 The addresses and the switch (R6, R7, N2 to N5, N10); U7.
- [x] 1.7 The two sentences outside Settings (N8): the loader's is pinned by
      `projectsfile_repo_test.go`, the space page's is read in the UI review.
- [x] 1.8 The tests of "The tests that move"; the sweep's two lists.
- [x] 1.9 The docs: DESIGN.md's Settings paragraph (two scopes, no caption, no `.nav-group`);
      the four guides: the new names, General for the repository, Server for the server-wide
      detection policy; "Variables" leaves the guide's list of what the web edits.
- [x] 1.10 Every mutant of lot 1's cells red, the source restored by its sum.
- [x] 1.11 The pair in light and dark at 390 and 1440, sums and axe in one manifest.
- [x] 1.12 The gates: token lint, the law specs (`designSystemLaw`, `glyphLaw`, `reportTypeFloor`),
      the type check once, the focused Go test of `internal/config`, `openspec validate --strict`,
      typos, vocabulary, lint.
- [x] 1.13 For the master at the landing: the two folds of the design's "Order" into
      `fix-loading-states` and `fix-touch-floors`, or a MODIFIED requirement here for the one
      that has archived.

## Evidence of lot 1 (the lane's logs, under `~/.tmp-ci/settingssections-impl-lot1-logs/`)

Each log is numbered; a mutant's log names its edit and the source's sum before, mutated and
restored (the edits were made in a copy, never in the clone).

- 1.1: the clone's base `8f0b5287` (lot 1b of `fix-loading-states`, `fix-touch-floors` archived);
  `upstream/main` `6f5e8cb2` (lot 3 of `fix-loading-states` archived) merged at `fa7a27c4`
  (`24-pre-merge.*`, `25-post-merge.*`: the lane's 31 diffs identical before and after).
- 1.2: red at the base, `01-units-base-red.log` (37 failed) and `05-journey-base-red.log`; the
  base side of the pair, `05`, `12`, `14` and the manifest's `before`.
- 1.3: green `06-units-green.log` (256); red `17-mutant-U2a`, `U2b`, `U4`, `U5a`, `U5b`.
- 1.4: red `17-mutant-U3a`, `U3b`.
- 1.5: green `11-journey-after.log`, `20-journey-sections-final.log`; red `17-mutant-U5b`.
- 1.6: red `17-mutant-U1a` to `U1e`, `U7a` to `U7d`, `18-mutant-J2a` to `J2c`.
- 1.7: red `07-go-config-red.log`, green `08-go-config-green.log`; the space page's sentence is
  the pair's `space-empty-*` shots.
- 1.8: green `06`, `16-journey-*.log` (one per file; `touch-floors` re-pinned about About, then
  `19-journey-touch-floors-about.log`), `20`, `21-a11y.log`, `28-merged-journey-loading-states.log`,
  `31-merged-law-and-readers.log`, `32-merged-vitest-related.log`.
- 1.9: `DESIGN.md`, the four guides (the lane's diff, read at the continuation).
- 1.10: `17-mutant-*.log` (U1 to U7, the control) and `18-mutant-*.log` (J1 to J3), each red.
- 1.11: `_work/shots/simplify-settings-sections/lot1/manifest.json` (untracked): before
  `8f0b5287` (`05`, `12`, `14`), after `fa7a27c4+tree` (`29-pair-after-merged.log`; the lane's
  after at `652f47f6+tree` kept beside it in `lot1-at-652f47f6/`, logs `11`, `13`, `15`): 82
  shots a side, light and dark at 390 and 1440, every sha256, axe's findings per shot.
- 1.12: `35-token-lint.log`, `31` (the law specs), `36-types.log`, `08` and `39` (the Go cell and
  the package), `40-openspec-validate.log`, `34-typos.log`, `33-vocabulary.log`, `37-lint.log`,
  `27-dev-build-merged.log`, `38-land-check.log` (GREEN).
- 1.13: both changes archived on `main` (`6f5e8cb2`): the two MODIFIED requirements in
  `specs/web-ui-shell/spec.md` and `specs/design-system/spec.md`, the archived words plus the
  design's folds (`40-deltas-vs-main.txt`); validated strictly (`40-openspec-validate.log`).

## 2. Lot 2: the strip

- [x] 2.1 Lot 1 is on `main`. If lot 3 of `fix-touch-floors` is too, its cells for the two strips
      stay green on this lot's strip, at 390 and at 820.
- [x] 2.2 J4 to J6 and U6 red at the base.
- [x] 2.3 The reveal out of `PaneTabStrip` into `useStripReveal`, its own cells green unedited (R9).
- [x] 2.4 Settings: one line below 1024, the fade, the reveal.
- [x] 2.5 Preferences: the fade and the reveal at 640 and below, the account entries that arrive
      after the sign-in probe included, in the fade too (`useScrollFades`).
- [x] 2.6 STYLEGUIDE, "Patterns", Settings: the strip below 1024 and its composable.
- [x] 2.7 Every mutant of lot 2's cells red; the pair; the gates of 1.12 without the Go test.

## Evidence of lot 2 (the lane's logs, under `~/.tmp-ci/settingssections-impl-lot2-logs/`)

The base is `f0ec86c4` (lot 1 and lot 3 of `fix-touch-floors` on `main`). A mutant's log names its
edit and the source's sum before, mutated and restored (the edits were made in a copy, never in the
clone). The strip cells run from `settings-sections.e2e.ts`: J4 and J5 (the first and the last
section of each scope), J6 (Preferences' two), beside three the lane added for the delta's own
scenarios (the column above 640, the account entries that come late at 640, with the first and the
last open) and the phone's states under no motion preference.

- 2.1: `01-lot1-lot3-on-main.log`; lot 3's cells on this strip: `12-journey-touch-floors-strips.log`
  (11 passed: the sweeps of `labels` and `preferences` at 390 and 820, J6 at 320 and 390, D1 at 1440).
- 2.2: red at the base: `02-u6-base-red.log` (8 failed: the reveal's module absent, the fade's two
  cells on their assertion); `05-journey-base-red.log` and `05b-journey-base-red-late.log` (50 red:
  the wrap at 820, the open entry off the screen at 390, no fade).
- 2.3: green `06-u6-and-strip-readers.log` (94: U6, `useScrollFades`' six, `PaneTabStrip`'s four
  readers unedited); the report's own journey cells `13-journey-test-view-results-first-strip.log`
  (6 passed, P10's linked last tab in view).
- 2.4: green `08-journey-after-strip.log` (20), the whole file `17-journey-settings-sections-whole.log`
  (70 passed, 20 skipped without shots); red `20-mutant-J4a`, `J4b` (`scrollIntoView`), `J4c`, `J5a`.
- 2.5: green the same runs; red `20-mutant-J6a`, `J6b`, `J6c` (the fade watched from the mount
  alone); `19-mutant-U6b`.
- 2.6: `web/STYLEGUIDE.md`, the Settings entry of "Patterns".
- 2.7: red `19-mutant-U6a` to `U6f` and `20-mutant-J4a` to `J6c`, each restored by its sum; the pair
  `_work/shots/simplify-settings-sections/lot2/manifest.json` (untracked; 50 shots a side, light
  and dark at 390, 820 and 1440, every sha256, axe and the computed ratios per shot; logs `09`,
  `10`); the gates `21-vitest-related.log` (198 files, 5371 passed), `fixround/08-types.log` (the final
  type check, after the fix round's last edit), `23-dev-build.log`,
  `18-a11y.log` (12), `15-journey-nav.log`, `16-journey-popover-engine.log`,
  `24-openspec-vocabulary-tokens.log`, `25-typos.log`, then lint and land-check (the handoff names
  their logs). The UI review is the reviewers'.
- The fix round (the code and UI reviews of `740bb16b`; logs under `fixround/`): Preferences' entries
  wear `.tor-ring-inset`; both strips state `scroll-padding-inline`, and `useStripReveal` brings an
  entry focused by the keyboard that far in (Chromium leaves a partly visible one where it is, so the
  CSS line alone left all five walks red: `04-new-cells-css-only.log`). Red at `740bb16b`: `02-red-at-tip.log`;
  green: `10-settings-sections-whole.log`; the mutants: `mutant-*.log`.
