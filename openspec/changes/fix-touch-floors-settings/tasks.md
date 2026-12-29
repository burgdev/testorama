# Tasks: fix-touch-floors-settings

Rulings (R), cells (K, D) and mutants (M) are in `design.md`. Each cell is written first and
seen red, then the code. The five lots land apart: 1, then 2 with 4, then 3 with 5; the change
stays open, its deltas unapplied, until lot 5 lands. The implementer never commits.
`dev lint` and `dev web types` once, at the end of each lot.

## 0. The start of each lot

- [x] 0.1 The lane names its base on `main` and reads what moved there in its files.
- [x] 0.2 The lot's views are read once at the base: a short control that is not in the
      design's tables is named to the master before any code.
- [x] 0.3 The before side of the evidence, light and dark, 390 and 820, sums in its log.
- [x] 0.4 The file count is taken again. More than ten stops the lot and goes to the master.

## 1. Lot 1: the row layout and the source tables

- [x] 1.0 The rule in `base.css` worn by Runtime settings ALONE, its scoped sheet in place: K1 and K3 green at 320, 390 and 820, M1, M15 and M16 red. Only then the other four. A size that differs from the design by more than 2 px goes to the master.
- [x] 1.1 K1, K3, K4 and K8 red on Server, Template variables, Requirement sources and
      Milestone sources; `SERVER_WIDTH_AT_390` deleted.
- [x] 1.2 `base.css`: the shared row layout, its two tiers, the 45 px row above them (R1, R2).
- [x] 1.3 The five components wear it, with their floors (the design's lot 1 table).
- [x] 1.4 `STYLEGUIDE.md`: a settings table that does not fit becomes rows (R2); "A11y
      floors" names where a box may grow (R4).
- [x] 1.5 Export and Import on the owed list, owner lot 5.
- [x] 1.6 M1 to M5, M7, M10, M14 to M17.

## 2. Lot 2: labels, policies, the inherit row

- [ ] 2.1 The owed list loses its seven entries for this change; K1, K3 and K4 red.
- [ ] 2.2 `InheritableSetting`, then the two forms that stand in it.
- [ ] 2.3 `LabelKindRegistry` and `PropertyTypeRegistry`: the rows, the chips on two lines
      with the second line under the first chip.
- [ ] 2.4 Detection policy: the help link, the types' rows.
- [ ] 2.5 M4, M6, M14.

## 3. Lot 3: reports, links, spaces

- [ ] 3.1 K1, K7 and K8 red; `SPACES_PICKER` deleted.
- [ ] 3.2 `ReportDefaultsForm`, `MetricsSettingsForm`, `FilterGroupsEditor`.
- [ ] 3.3 `LinkTypesEditor`: the order pair side by side, the picker's grid.
- [ ] 3.4 Spaces and Virtual projects; the three pickers named by their bucket (R6).
- [ ] 3.5 M8, M13, M14.

## 4. Lot 4: Preferences

- [ ] 4.1 K1, K3, K6 red. My notifications staged by the cell's own answer.
- [ ] 4.2 `DefaultsSection` as `AppearanceSection` does it.
- [ ] 4.3 Notifications and tokens as rows; sessions; the "agent guide" link (R5). The handoff gives Preferences' heights before and after.
- [ ] 4.4 The key field inside its pane (R6).
- [ ] 4.5 M1 on My tokens, M9, M11, M14.

## 5. Lot 5: detectors, the id chip, export and import

- [ ] 5.0 The detector editor (new and edit), its preview with rows and the activate dialog are opened and read at 390 and 820; the sizes and cures go to the master and into the design before code. More than ten files, or a control that needs a new look: that part returns as its own change and the delta names it as owed.
- [ ] 5.1 K1 red on Detectors with two rows staged, and with the import preview open.
- [ ] 5.2 `DetectorsSection`; `TorEntityId`'s coarse inset and its unit pin.
- [ ] 5.3 `ExportImportCard` and `ImportPreviewDialog`; the owed list holds nothing of
      this change.
- [ ] 5.4 M12, M14, M18; M1 on the import preview.

## 6. The gates of each lot

- [x] 6.1 The token lint; the law specs `designSystemLaw`, `glyphLaw`, `reportTypeFloor`,
      `touchFloors`; the unit specs that mount the lot's components.
- [x] 6.2 The lot's cells of `touch-floors.e2e.ts`, and `settings-sections.e2e.ts` whole.
- [x] 6.3 The after side of the evidence; what is equal by its sum is named.
- [ ] 6.4 The code review and the full UI review on the same commit.
- [ ] 6.5 At the last lot: the deltas applied, the change archived.

## Evidence of lot 1 (the lane's logs, under `~/.tmp-ci/tf-settings-impl-lot1-logs/`)

The first lane (Sonnet) built the base binary and its seeded server and wrote the K and D cells;
the continuation (GLM-5.4, A19) finished them, wrote the cure and ran every gate. Each log is
named; a mutant's log names its edit (`mutants/<m>/<m>.diff`, the before copy beside it) and the
source restored to its sha256 (`mutants/<m>/<m>.result`).

- 0.1: the base `4e210892` on `main`; nothing of the nine files moved there since the spec.
- 0.2: the lot's views read at the base, `base-j1j2.log` and `base-short-controls.txt`: every
  short control is in the design's lot 1 table (the forms' own create verbs are the `.primary`
  family it names); nothing to report.
- 0.3: the before side of the pair, `pair-before.log` and `pair-before-2.log` (140 shots).
- 0.4: nine files outside `openspec/` (`git status --short`), the zone's nine.
- 1.0: Runtime settings alone, green `tip10-server-3.log` (K1, K3 at 320, 390 and 820; K5; D1);
  red `mutant-m1.log`, `mutant-m15.log`, `mutant-m16.log`. The rows read 110 and 131 at 390, 110 at
  820: the prototype's own readings (`cure6.json`).
- 1.1: red at the base `base-j1j2.log` (28 J1), `base-k3-k4-k5-d1-k8.log` (K3, K5, D1 820, K8),
  `base-j3-pins.log`; K4's head row and scroll green at the base (they hold what must not change: M3 reds them); its 45 px reading was added after that run, and the base's rows read 36 to 40 in the pair;
  green at the tip `tip-lot1-set-final.log` (75). `SERVER_WIDTH_AT_390` deleted.
- 1.2: `base.css`, the two tiers and the 45 px row; token lint green (`gate-land-check-2.log`).
- 1.3: the five components; the rows read 157, 203 and 251, 219 and 267 at 390 (`READ.md`).
- 1.4: `web/STYLEGUIDE.md`, two bullets under "A11y floors".
- 1.5: the owed list holds Export and Import for lot 5 (`touch-floors.e2e.ts`, `OWED`).
- 1.6: `mutant-m1` to `m5`, `m7`, `m10`, `m14` to `m17`, each red; 1.6's cells: K3 (M1, M2, M4, M5,
  M15, M16), K4 (M3, M7), D1 (M14, M17), J3 (M10). M7 reds through K4's reading of the row's
  height: under Chromium's collapsed hairline a 44 px `td` still leaves the verb its 44 by the hit.
- 6.1: `gate-land-check-2.log` (token lint, the law specs, typos 2 of 2, vocabulary, GREEN),
  `gate-vitest-2.log` (30 files by name, 967; `related` 72 files, 1351).
- 6.2: `gate-touch-floors-whole-final.log` (286 on a fresh world), `gate-settings-sections-whole-final.log`
  (79, 20 pair-only skipped), `gate-control-look-whole-final.log` (50, 82 pair-only skipped),
  `gate-loading-states-settings-final.log` (4), `gate-visual-final.log` (`coarseFloor`, `a11y`: 14).
- 6.3: `_work/shots/fix-touch-floors-settings/lot1/` (untracked): `before/` at `4e210892`, `after/`
  at the tip, `READ.md` by `readpair.py`: 140 shots a side, light and dark at 320, 390, 820, 820 with
  a mouse and 1440; equal by their sums at 1440: 13, the other 15 by at most 75 pixels of rounding.
- The gates: `gate-build.log`, `gate-openspec.log`, `gate-file-line.log` (none), `gate-types.log`
  (green, full check), `gate-lint.log`.
- The fix round (`fixround/`): red at `c34b9df4` `red-c34b9df4.log`, green `green-new-cells.log`; `mutant-m19`,
  `m19b` and `m20` to `m23`, each red; after the last edit `gate-types.log`, `vitest-named.log` (967),
  `vitest-related.log` (1351), `gate-touch-floors-whole.log` (293); the shots in `fixround/pair/`.
