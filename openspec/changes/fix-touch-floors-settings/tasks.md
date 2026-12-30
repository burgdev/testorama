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

- [x] 4.1 K1, K3, K6 red. My notifications staged by the cell's own answer.
- [x] 4.2 `DefaultsSection` as `AppearanceSection` does it.
- [x] 4.3 Notifications and tokens as rows; sessions; the "agent guide" link (R5). The handoff gives Preferences' heights before and after.
- [x] 4.4 The key field inside its pane (R6).
- [x] 4.5 M1 on My tokens, M9, M11, M14.

## 5. Lot 5: detectors, the id chip, export and import

- [x] 5.0 The detector editor (new and edit), its preview with rows and the activate dialog are opened and read at 390 and 820; the sizes and cures go to the master and into the design before code. More than ten files, or a control that needs a new look: that part returns as its own change and the delta names it as owed.
- [x] 5.1 K1 red on Detectors with two rows staged, and with the import preview open.
- [x] 5.2 `DetectorsSection`; `TorEntityId`'s coarse inset and its unit pin.
- [x] 5.3 `ExportImportCard` and `ImportPreviewDialog`; the owed list holds nothing of lot 5
      (lot 2's seven `labels` entries stay until lot 2 lands), and `OWED_SIDEWAYS` loses its two entries (K7 on Connection & data at 320 runs again).
- [x] 5.4 M12, M14, M18; M1 on the import preview.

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

## Evidence of lot 4 (the lane's logs, under `~/.tmp-ci/tf-settings-impl-lot4-logs/`)

The first lane (Sonnet) built the base binary (`testorama-base`, `edge-c66cd9a2`), seeded the world and wrote lot 4's
cells; the continuation (GLM-5.4, A19) wrote the cure, the D1 boxes, the mutants and the pair, and ran every gate.
Each log is named; a mutant's log names its edit (`mutants/<m>/<m>.diff`, the before copy and the mutant beside it)
and the source restored to its sha256 (`mutants/<m>/<m>.result`).

- 4.1: red at the base `base-cells.log` (60 cells: 50 red, 10 green: K1 on every view at 390 and 820, K3 at 320, 390
  and 820, K4, K6 at 820, K5, the Defaults switches at 820, D1); green at the tip `cont-tip6-final-lot4.log` (62 of 64:
  the two reds are K7 on Connection & data at 320, lot 5's `ExportImportCard` standing 17 px past a 264 px topic, red
  at the base with the same reading: `cont-wide-connection-320.log`).
- 4.2: the three switches banded, the clip box let go under a coarse pointer, the labels on one line, the row's phone
  form at every width; at 320 the grouping switch's padding alone steps down so both labels keep one line in 264 px
  (with 16 px the switch stood 300 wide and scrolled the pane by 20).
- 4.3: My notifications and My tokens as rows, the tokens in the EARLY tier (below 1024), not the 640 one the design
  reads: with the cell's own rows the table stood 781 px wide at 820, its pane scrolling by 321, and given room to
  wrap about 460 px at its columns' minimums with the Activity column 54 wide on eleven lines
  (`cont-tokens-table-820.log`); the handoff gives Preferences' heights before and after (the pair's READ.md).
  My sessions keeps its table: rows 45 and Revoke 44 wide under a coarse pointer. The "agent guide" link banded, its
  paragraph 12 px of room (R5).
- 4.4: the key field takes its slot's width, 260 at most; K6 green at 390 and 820 (`cont-tip6-final-lot4.log`).
- 4.5: `mutant-m1.log` (K3 red at 320, 390 and 820), `mutant-m9.log` (K1 and K5 red), `mutant-m11.log` (K6 red at
  820), `mutant-m14.log` (D1 red at 1440 and 820), each restored by its sum; M1 and M14 re-run on the final source
  after the Activity column kept its one line on the wide tier (the first round under `mutants/round1-*`).
- 6.1: `gate-land-check.log` (token lint, design law, vocabulary, typos 2 of 2, GREEN), `gate-vitest.log` (10 files by
  name, 198 passed, 1 skipped), `gate-vitest-related.log` (68 files, 1228).
- 6.2: `gate-touch-floors-whole.log` (355 on a fresh world at port 8964, 353 passed; the same 2 reds as above; a
  second whole run `gate-touch-floors-whole-2.log` agrees), `gate-nav-whole.log` (16, 1 skipped),
  `gate-settings-sections-whole.log` (79, 20 pair-only skipped), `gate-control-look-whole.log` (50, 82 pair-only
  skipped), `gate-loading-states-settings.log` (4), `gate-visual.log` (`coarseFloor`, `a11y`: 14).
- The pair (6.3's after side): `_work/shots/fix-touch-floors-settings/lot4/` (untracked): `before/` at `c66cd9a2`,
  `after/` at the tip, `READ.md` by `readpair.py`: 120 shots a side, light and dark at 320, 390, 820, 820 with a mouse
  and 1440; at 1440 16 equal by their sums, the other 8 by 6 px in the rail's foot.
- The gates: `gate-build.log`, `gate-openspec.log`, `gate-file-line.log` (none), `gate-types.log`, `gate-lint.log`.
- The fix round (`fixround/`), on the merge of `eac8c172`: red at `0f74883e` `red-at-0f74883e.log` (7), green
  `final-lot4.log` (38, 2 `fixme` owed to lot 5: K7 on Connection & data at 320); `mutant-f1-tier`, `f1-all-segments`,
  `f1-no-rule`, `f2-nowrap` and `f2-padding`, each red and restored by its sum; `gate-touch-floors.log` (355, 2
  skipped), `gate-types.log`, `gate-lint.log`; the shots in `_work/shots/fix-touch-floors-settings/lot4/fixround/`.

## Evidence of lot 5 (the lane's logs, under `~/.tmp-ci/tf-settings-impl-lot5-logs/`)

The first lane (Sonnet) built the base binary (`testorama-base`, `bde9e1d4`), seeded the base world, measured the lot's views,
wrote lot 5's cells and drafted the cure; the continuation (GLM-5.4, A19) completed the base red, finished the cure, ran the
green, the four mutants, the pair and every gate. Each log is named; a mutant's log names its edit (`mutants/<m>/<m>.diff`,
the before copy and the mutant beside it) and the source restored to its sha256 (`mutants/<m>/<m>.result`).

- 5.0: the lot's 14 views read at the base, `base-dump.jsonl` and `base-short-controls.txt` (538 live controls at 390 and
  820, 160 short), the same at the tip `tip2-cured-controls.txt` (0 short; one box moved: Reload 36 to 44 wide). Every short
  control is cured by B, W or G; none takes X; the activate dialog was whole at the base. Nine files, one unchanged. The
  measured table is in the lane's handoff for the design.
- 5.1: red at the base `base-lot5-j1.log` (28: 24 red, J1 alone on 12 views at 390 and 820) and `cont-base-cells-2.log`
  (25: 10 red, the two Connection & data cells of lot 4 among them; 15 green: the holds).
- 5.2: `DetectorsSection.vue`, `DetectorEditor.vue`, `DetectorPreviewPanel.vue`, `TorEntityId.vue` (the chip's inset 14);
  `TorEntityId.spec.ts` pins it twice, red under the base's bytes `mutant-m12-unit.log`, green `vitest-named.log`.
- 5.3: `ExportImportCard.vue` (the band on Export and Import; `.what { min-width: min(260px, 100%) }`), `ImportPreviewDialog.vue`
  (the band on Cancel and Apply; the changes as rows at 640 and below, the roles written; the pair in a wrapper that draws
  no box in the table; under a finger above the tier the value cell is a cell again and the wrapper carries the flex line, its
  rows 45 at the least and growing with their lines: the fix round, F1, K4 at 820 and 1024, M29); `OWED` loses lot 5's four entries (lot 2's seven for `labels` stay until lot 2 lands) and `OWED_SIDEWAYS` its two; K7 on Connection & data at 320 green
  (`cont-tip2-lot5.log`).
- 5.4: `mutant-m12.log` (J1 red, the chips answer 43), `mutant-m18.log` (J1 red, the tiers answer 34), `mutant-m1.log` (K3
  red at 320 and 390), `mutant-m14.log` (D1 red at 1440 and 820), each restored by its sha256.
- 6.1: `gate-land-check.log` (openapi, gofmt, tidy-pin, api-fixture, openspec, vocabulary, design-law, token-lint, typos 2 of 2:
  GREEN), `vitest-named.log` (20 files, 640 passed, 1 skipped), `vitest-related.log` (127 files, 3929).
- 6.2: green at the tip `cont-tip2-lot5.log` (53); `gate-touch-floors-whole.log` (408 on a fresh world at port 8977, the
  final binary), `gate-nav-whole.log` (16, 1 skipped), `gate-control-look-whole.log` (50, 82 pair-only skipped),
  `gate-loading-states-settings.log` (4), `gate-visual.log` (`coarseFloor`, `a11y`: 14).
- 6.3: `_work/shots/fix-touch-floors-settings/lot5/` (untracked): `before/` at `bde9e1d4`, `after/` at the tip, `READ.md` by
  `readpair.py`: 172 shots a side, light and dark at 320, 390, 820, 820 with a mouse and 1440; with a mouse at 1440, 22
  equal by their sums; the other ten: two by 6 to 9 px in the rail's foot, one by a single tinted pixel (Server, dark), three by
  rounding (3 to 9 px), two by the code editor's gutter edge (52 to 57 px: its anti-aliased bottom row one row lower, both phases
  on each side's own shots), two by the Edit view's trail text (2915 px: a capture race on the base's own screen, a shot of the
  base equal to the tip's byte for byte, its boxes equal to a thousandth: `probe-double1` to `probe-double4`,
  `probe-edit-boxes.jsonl`).
- The gates: `gate-build.log`, `gate-openspec.log`, `gate-file-line.log` (none), `gate-types.log` (green, full check),
  `gate-typos.log` (2 of 2), `gate-lint.log` (0 issues).
- The fix round (`fixround/`), on the merge of `e113f338`: red at `eeb8455b` `red-k4-final-eeb8455b.log` (K4 at 820 and at 1024:
  the rows 45.5, 45 and 45; the room under each value's last line 21, -21 and 0), green `green-lot5-tip-final.log` (54 of 54);
  `mutant-m29.log` red with the tip's own reading, the source restored by its sha256; the re-shot pair
  `_work/shots/fix-touch-floors-settings/lot5/fixround/` (8 shots a side at 820 and 1024 with touch, `READ.md`); after the
  last edit `gate-types.log`, `gate-touch-floors-whole.log` (409 on a fresh world at port 8977), `gate-nav-whole.log` (16, 1
  skipped), `gate-control-look-whole.log` (50, 82 pair-only skipped), `gate-visual.log` (14), `gate-land-check.log`,
  `gate-openspec.log`, `gate-vocabulary.log`, `gate-typos.log`, `gate-lint.log`.
