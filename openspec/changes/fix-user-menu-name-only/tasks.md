# Tasks: fix-user-menu-name-only

Rulings, pins and mutants are in `design.md`. Each cell is written first
and seen red, then the code. Focused cells run through the devtool;
`dev lint` runs once, at the end. The implementer never commits.

## 1. The before side

- [ ] 1.1 Write `web/tests/journey/identity-menu.e2e.ts`, shots before
      assertions, and run it on the base build: the design's 20 shots are
      saved, the assertions red.
- [ ] 1.2 Write the unit cells in `identityChip.spec.ts` and
      `auth.spec.ts` and see them red.

## 2. The trigger

- [ ] 2.1 `IdentityCluster.vue`: the name alone, `title`, `.tor-hit`
      (R1, R2).
- [ ] 2.2 Move the `.user-chip` family and `.chip-name` out of
      `App.vue`; delete `.avatar` and the `initials` helper (R3).
- [ ] 2.3 Correct the comments in `SpaceGlyph.vue` and `App.vue` that
      name the avatar.

## 3. The menu

- [ ] 3.1 The panel on `TorPopover` with the head, the items, the
      separator and the arrow keys (R4, R5).
- [ ] 3.2 Its width, wrap and rows; delete `App.vue`'s `.whoami` rules
      and correct the comments that cite them (`App.vue`,
      `BottomBar.vue`) (R6).
- [ ] 3.3 `App.vue` passes identity and items to both homes; the Settings
      gate and the `?project=` target are unchanged.
- [ ] 3.4 The roles summary in sentence case (`stores/auth.ts`).
- [ ] 3.5 `shellNavOverhaul.spec.ts`: the Settings cell opens the real
      menu and picks the item.

## 4. The docs

- [ ] 4.1 `web-navigation.md`: what the menu holds, its keys, where it is
      on a phone.

## 5. The checks

- [ ] 5.1 The unit cells, `compareShell`, `bottomBar`,
      `mobileReportCompact` and `sidebarChrome` specs green; the law
      specs and `scripts/token-lint.sh` green.
- [ ] 5.2 The journey cell green, with `switcher-overflow-tab` and `nav`.
- [ ] 5.3 Every mutant in the design's table red, each restored.
- [ ] 5.4 The key-view baselines pass without a retake. If one reds,
      stop and report the count.
- [ ] 5.5 The after side of the evidence pair, with both logs.
- [ ] 5.6 `dev lint`, the vocabulary gate, the typos count.
