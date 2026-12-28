# Tasks: simplify-settings-sections

Rulings (R, N), cells (J, U) and mutants are in `design.md`. Each cell is written first and seen
red, then the code. The two lots land apart; the change stays open, its deltas unapplied, until
lot 2 lands. The implementer never commits. `dev lint` once, at the end of each lot.

## 1. Lot 1: the list, the switch, the addresses

- [ ] 1.1 `fix-version-label-scope-view` and lot 1b of `fix-loading-states` are on `main`. If lot 3
      of `fix-touch-floors` is too, read what it moved in `SettingsView.vue`.
- [ ] 1.2 `settings-sections.e2e.ts` with J1 to J3 and `settingsAddress.spec.ts` with U1, red at the
      base; the base side of the pair shot.
- [ ] 1.3 The list with its scopes, the labels, the two headings (R1 to R3); U2, U4, U5.
- [ ] 1.4 The merges and Server's About (R4, N7); U3.
- [ ] 1.5 Two scopes; the Space scope, its select, its reads and the empty pages leave (R5, N6);
      the caption leaves (R8).
- [ ] 1.6 The addresses and the switch (R6, R7, N2 to N5, N10); U7.
- [ ] 1.7 The two sentences outside Settings (N8): the loader's is pinned by
      `projectsfile_repo_test.go`, the space page's is read in the UI review.
- [ ] 1.8 The tests of "The tests that move"; the sweep's two lists.
- [ ] 1.9 The docs: DESIGN.md's Settings paragraph (two scopes, no caption, no `.nav-group`);
      the four guides: the new names, General for the repository, Server for the server-wide
      detection policy; "Variables" leaves the guide's list of what the web edits.
- [ ] 1.10 Every mutant of lot 1's cells red, the source restored by its sum.
- [ ] 1.11 The pair in light and dark at 390 and 1440, sums and axe in one manifest.
- [ ] 1.12 The gates: token lint, the law specs (`designSystemLaw`, `glyphLaw`, `reportTypeFloor`),
      the type check once, the focused Go test of `internal/config`, `openspec validate --strict`,
      typos, vocabulary, lint.
- [ ] 1.13 For the master at the landing: the two folds of the design's "Order" into
      `fix-loading-states` and `fix-touch-floors`, or a MODIFIED requirement here for the one
      that has archived.

## 2. Lot 2: the strip

- [ ] 2.1 Lot 1 is on `main`. If lot 3 of `fix-touch-floors` is too, its cells for the two strips
      stay green on this lot's strip, at 390 and at 820.
- [ ] 2.2 J4 to J6 and U6 red at the base.
- [ ] 2.3 The reveal out of `PaneTabStrip` into `useStripReveal`, its own cells green unedited (R9).
- [ ] 2.4 Settings: one line below 1024, the fade, the reveal.
- [ ] 2.5 Preferences: the fade and the reveal at 640 and below, the account entries that arrive
      after the sign-in probe included, in the fade too (`useScrollFades`).
- [ ] 2.6 STYLEGUIDE, "Patterns", Settings: the strip below 1024 and its composable.
- [ ] 2.7 Every mutant of lot 2's cells red; the pair; the gates of 1.12 without the Go test.
