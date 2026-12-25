# Tasks: fix-user-menu-name-only

Rulings, pins and mutants are in `design.md`. Each cell is written first
and seen red, then the code. Focused cells run through the devtool;
`dev lint` runs once, at the end. The implementer never commits.

## 1. The before side

- [x] 1.1 Write `web/tests/journey/identity-menu.e2e.ts`, shots before
      assertions, and run it on the base build: the design's 20 shots are
      saved, the assertions red.
      Evidence: `journey-before.log`: 24 of 24 cells red, 20 shots saved.
- [x] 1.2 Write the unit cells in `identityChip.spec.ts` and
      `auth.spec.ts` and see them red.
      Evidence: `unit-red.log`: 17 red, 48 green.

## 2. The trigger

- [x] 2.1 `IdentityCluster.vue`: the name alone, `title`, `.tor-hit`
      (R1, R2).
      Evidence: `unit-green.log`, `journey-after.log`.
- [x] 2.2 Move the `.user-chip` family and `.chip-name` out of
      `App.vue`; delete `.avatar` and the `initials` helper (R3).
      Evidence: `journey-after.log` (the four states 1px, 28px); mutant `m03-rules-in-App`. One value not carried: the session chip's `0 10px 0 3px` padding is `0 10px`, the 3px being the removed avatar's inset (for the review).
- [x] 2.3 Correct the comments in `SpaceGlyph.vue` and `App.vue` that
      name the avatar.
      Evidence: the diff of `SpaceGlyph.vue` and `App.vue`.

## 3. The menu

- [x] 3.1 The panel on `TorPopover` with the head, the items, the
      separator and the arrow keys (R4, R5).
      Evidence: `unit-green.log`, `journey-after.log` (the keyboard cells).
- [x] 3.2 Its width, wrap and rows; delete `App.vue`'s `.whoami` rules
      and correct the comments that cite them (`App.vue`,
      `BottomBar.vue`) (R6).
      Evidence: `journey-after.log` (box inside the gutter, 44px rows at 390).
- [x] 3.3 `App.vue` passes identity and items to both homes; the Settings
      gate and the `?project=` target are unchanged.
      Evidence: `unit-green.log`; mutant `m08-settings-gate-dropped`.
- [x] 3.4 The roles summary in sentence case (`stores/auth.ts`).
      Evidence: `unit-green.log` (`auth.spec.ts`).
- [x] 3.5 `shellNavOverhaul.spec.ts`: the Settings cell opens the real
      menu and picks the item.
      Evidence: `unit-green.log`.

## 4. The docs

- [x] 4.1 `web-navigation.md`: what the menu holds, its keys, where it is
      on a phone.
      Evidence: `docs-build.json`: ok.

## 5. The checks

- [x] 5.1 The unit cells, `compareShell`, `bottomBar`,
      `mobileReportCompact` and `sidebarChrome` specs green; the law
      specs and `scripts/token-lint.sh` green.
      Evidence: `unit-zone-final.log`: 308 passed, 2 skipped; `token-lint.log`.
- [x] 5.2 The journey cell green, with `switcher-overflow-tab` and `nav`.
      Evidence: `journey-all.log`, the whole suite but `scale`: 596 passed, 7 skipped.
- [x] 5.3 Every mutant in the design's table red, each restored.
      Evidence: `mutants/unit.txt` (15 red), `mutants/journey.txt` (3 red), `mutants/escape-probe.log`.
- [x] 5.4 The key-view baselines pass without a retake. If one reds,
      stop and report the count.
      Evidence: RED and reported (`visual-ab/`): 11 of 18 views are red on the base
      build; `projects-overview (dark)` passes on base and read 1877 of 1296 px with
      the change. That one baseline is retaken (UI review, section 2), for two causes:
      the chip's 586 px and older seed drift of 1291 px that the base also shows.
      From a clean seeded world (`fold/keyviews-gate.txt`, `fold/counts.txt`) it
      passes, its actual hash-equal to the retake; the other 11 stay red.
- [x] 5.5 The after side of the evidence pair, with both logs.
      Evidence: `evidence-manifest.md`, `journey-before.log`, `journey-after.log`.
- [x] 5.6 `dev lint`, the vocabulary gate, the typos count.
      Evidence: `dev-lint.log` (0 issues), `land-check.log` (GREEN, vocabulary and typos among its gates).
