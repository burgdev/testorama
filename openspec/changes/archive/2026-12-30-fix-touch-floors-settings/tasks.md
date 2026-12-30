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

- [x] 2.1 The owed list loses its seven entries for this change; K1, K3 and K4 red.
- [x] 2.2 `InheritableSetting`, then the two forms that stand in it.
- [x] 2.3 `LabelKindRegistry` and `PropertyTypeRegistry`: the rows, the chips on two lines
      with the second line under the first chip.
- [x] 2.4 Detection policy: the help link, the types' rows.
- [x] 2.5 M4, M6, M14.

## 3. Lot 3: reports, links, spaces

- [x] 3.1 K1, K7 and K8 red; `SPACES_PICKER` deleted.
- [x] 3.2 `ReportDefaultsForm`, `MetricsSettingsForm`, `FilterGroupsEditor`.
- [x] 3.3 `LinkTypesEditor`: the order pair side by side, the picker's grid.
- [x] 3.4 Spaces and Virtual projects; the three pickers named by their bucket (R6).
- [x] 3.5 M8, M13, M14.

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
- [x] 5.3 `ExportImportCard` and `ImportPreviewDialog`; the owed list holds nothing of
      this change, and `OWED_SIDEWAYS` loses its two entries (K7 on Connection & data at 320 runs again).
- [x] 5.4 M12, M14, M18; M1 on the import preview.

## 6. The gates of each lot

- [x] 6.1 The token lint; the law specs `designSystemLaw`, `glyphLaw`, `reportTypeFloor`,
      `touchFloors`; the unit specs that mount the lot's components.
- [x] 6.2 The lot's cells of `touch-floors.e2e.ts`, and `settings-sections.e2e.ts` whole.
- [x] 6.3 The after side of the evidence; what is equal by its sum is named.
- [x] 6.4 The code review and the full UI review on the same commit.
- [x] 6.5 At the last lot: the deltas applied, the change archived.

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

## Evidence of lot 2 (the lane's logs, under `~/.tmp-ci/tf-settings-impl-lot2-logs/`)

The first lane (Sonnet) built the devtool, the base binary and its seeded world; the
continuation (GLM-5.4, A19) wrote the cells, the cure and ran every gate. The base is
`c66cd9a2`; the base server (`testorama-base`, its own copy of the world) on 8962, the tip's
on 8963. A mutant's log names its edit (`mutants/<m>/<m>.diff`, the before copy beside it)
and the source restored to its sha256 (`mutants/<m>/<m>.result`; `final-tree.sha256`).

- 0.2 (lot 2's views): `base-j1j2.log` (20 failed, every one "under the floor"), the short
  controls per view in `base-short-controls.txt`: every one is in the design's lot 2 table but
  `button.displayname` (the named kind's rename verb, 37 to 84 by 23: the pencil's other
  state, cured by the band, B). The id chip on Detection policy is no control there
  (`TorEntityId` with `action: none`): nothing owed to lot 5 on that page.
- 2.1: the seven entries gone; the demo project's `labels` view and lot 2's nine staged views
  red at the base (`base-j1j2.log`), green at the tip (`tip-lot2-set-final.log`, 41 cells:
  J1 J2 J3 on ten views at 390 and 820, K3 K7 on the three labels views at 320, 390 and 820,
  K4 at 820, K10 at 320 and 390, K11 at 390, four K5 taps, D1 at 1440 and 820). The K cells
  at the base (`base-k-lot2.log`): K3 K7 and K10 red on every labels view, K5's four taps red
  ("the band answers outside the paint"); K4 green (`base-k4-lot2.log`: it holds what must not
  change); K11 green there too (the base's own verb margin served a wrapped pair in the
  table), red by M20 at the tip.
- 2.2: `.seg`, `.chain-toggle`, `.qual`, `.mode` wear `tor-hit`; `.inheritable` gap 20 under
  a coarse pointer. K2's pins (`PINS`, lot 2's block, read at the base) hold every box.
- 2.3: Label kinds wears `tor-tbl-rows tor-tbl-rows-early` (rows below 1024, the chips' line
  beside "Hidden" from 641), the property keys `tor-tbl-rows`; the arrows, the pencil, Reset
  and Reload stand 44 wide; the chips wrap in `tor-cell-chips`, 22 px apart under a coarse
  pointer; the type editor's lines 22 px apart; above the tiers Confirm and Hide stand on one
  line, 4 px apart. K3 reads the rows (the roles, the words, the cells' names, the wrapped
  chip under the first); K10 the two lines of offers; K11 a key's wrapped verbs.
- 2.4: the help link's band; a type's row 44 (`min-height`); the h4 heads h3. The J1 cells on
  the detection views assert axe's `heading-order` gone (red at the base on
  `set-detection-manual`, `base-j1j2.log`).
- 2.5: `mutant-m4.log` (K3, nine cells, "no column word before the value"), `mutant-m6.log`
  (J2 on `set-labels` at 390: 5 of 25 points of the upper offers answer the lower line; K10
  at 320 and 390), `mutant-m14.log` (D1 at 1440: "room of the floor under a fine pointer",
  the boxes; D1 at 820); `mutant-m20.log` (lot 1's mutant on lot 2's K11 and lot 1's K9), each
  on the final tree.
- 6.1 (lot 2): `gate-vitest-named.log` (64 files, 1496 passed, 1 skipped: the law specs, the
  specs naming the lot's files, those mounting its components), `gate-vitest-related.log`
  (28 files, 441 passed).
- 6.2 (lot 2): `gate-touch-floors-whole.log` (330 on a fresh world: lot 1's 293 and lot 2's
  37), `gate-settings-sections-whole.log` (79, 20 skipped), `gate-control-look-whole.log`
  (50, 82 skipped), `gate-loading-states-settings.log` (4), `gate-visual.log` (14).
- 6.3 (lot 2): `_work/shots/fix-touch-floors-settings/lot2/` (untracked): `before/` at
  `c66cd9a2`, `after/` at the tip, 100 shots a side, light and dark at 320, 390, 820, 820 with
  a mouse and 1440; `READ.md` by `readpair.py`: at 1440 twelve equal by their sums, the other
  eight within 46 pixels, 7 of them by more than two levels; at 820 with a mouse the labels views move (the
  early tier), the rest equal.
- The gates: `gate-land-check.log` (GREEN, 9 ok, 0 red, 2 not owed), `gate-build.log`,
  `gate-openspec.log` (valid), `gate-file-line.log` (none), `gate-types.log` (green; its first
  run red on one line of the test's staging, `gate-types-1-red.log`, fixed with the same
  runtime values), `gate-lint.log`.
- The fix round (`fixround/`), on the merge of `main` `bde9e1d4` (lot 4 landed, the list-keys cure;
  the merge commit `c33dfd6e`): red at `ae83e8a6` `red-at-ae83e8a6.log` (17) and
  `red-k13-at-ae83e8a6.log` (2), green `tip-set-1.log` and `tip-set-2.log` (131 each); the mutants
  M29 to M40 (`mutant-M29.log` to `mutant-M40.log`; lot 4's round took M24 to M28), each red and
  restored by its sha256, M32 and M37 again under the reader of direct children (one wrapper is
  one part: lot 4's flowing wrappers in My tokens);
  `gate-touch-floors-whole-merged-2.log` (406, 2 `fixme` owed to lot 5: K7 on Connection & data
  at 320), `gate-settings-sections-whole-merged.log` (79, 20 pair-only skipped),
  `gate-control-look-whole-merged.log` (50, 82 pair-only skipped), `gate-visual-merged.log` (14),
  `gate-types-merged-2.log`; the shots in `_work/shots/fix-touch-floors-settings/lot2/fixround/`
  (the after side re-shot at the merged tree, `pair-after-merged.log`, 291 shots beside the
  pre-merge 291 in `after-premerge/`; the before side at `c66cd9a2`, `pair-before.log` and
  `pair-before-lot1-views.log`).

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

## Evidence of lot 3 (the lane's logs, under `~/.tmp-ci/tf-settings-impl-lot3-logs/`)

The first lane (Sonnet) built the base binary (`testorama-base`, `bde9e1d4`), seeded the fresh world, staged the lot's
views on the wire (no list of the lot's reaches a server: every write is answered) and wrote its cells; the continuation
(GLM-5.4, A19) wrote the cure, the mutants and the pair, and ran every gate. Each log is named; a mutant's log names its
edit (`mutants/<m>/<m>.diff`, the before copy beside it) and the source restored to its sha256 (`mutants/<m>/<m>.result`).

- 3.1: red at the base `base-cells.log` (60 cells, 43 red: K1 on every view at 390 and 820, J3 on the W verbs, K5, K7 on
  Reports and the open picker at 320; D1 green, as it holds what must not change) and `base-k8.log` (axe's `label` on the
  Spaces pickers, with the allowance deleted); green at the tip `tip6-cells.log` (60). The OWED list carries the inherit
  row on Reports (`.seg`, `.chain-toggle`) for lot 2 until it lands.
- 3.2: the tab chips take the 44 box (R4), their verbs and a hierarchy's delete stand 44 wide, the add verbs the band; the
  Metrics remove stands 44 wide, Add column the band; at 320 the Use select gives way to 168 (R2) and a hierarchy's head
  wraps where its name would fall under 130; the group's name and Add wear the band, the row's lines stand 24 apart.
- 3.3: the order pair side by side, 44 by 28 each; the icon trigger 44 wide; the open/closed label and the remove verb
  the 44 box; the picker's icons 44 squares, five in a row at the compact tier and ten above, the picker never past its
  row (`min(127px, calc(100% - 476px))`, `left: 0` at the compact tier); the error's dismiss the house square.
- 3.4: the five verbs of Spaces and the five of Virtual projects the band; the member rows and the cards' lines 20 apart;
  the three pickers named on the wrapper and on the field (`input-props`: Naive's wrapper name never reaches the filter
  input), each by its own words and its project or space. `SpaceIconEditor.vue` needed nothing: its verbs are `.tor-btn`s
  and whole at the base (the design's "hit 36" did not reproduce at `bde9e1d4`: 45).
- 3.5: `mutants/m8/mutant-m8.log` (J1 and J2 red on `set-links` and `set-links-refused` at 390 and 820: the upper arrow
  answers 29 and loses 5 of 25 points), `mutants/m14/mutant-m14.log` (D1 red at 1440 and 820: the link views' boxes),
  `mutants/m13/mutant-m13.log` (K8 red at 390 and 1440: five `label` nodes), each restored by its sum; the same three
  edits on the tree before the last folds under `mutants/round1-*` and `mutants/round2-*`.
- 6.1: `gate-land-check.log` (openapi, gofmt, tidy-pin, api-fixture, openspec, vocabulary, design law, token lint, typos:
  9 ok, 0 red, 2 not owed), `gate-vitest-2.log` (17 files by name, 478 passed, 1 skipped; `gate-vitest.log`, the first run,
  red on two source pins of `filterGroupsEditor.spec.ts` that read the row's 12 px line gap, re-pinned at its 24 px token:
  the one file outside the zone's nine, counted), `gate-vitest-related.log` (76 files, 1401).
- 6.2: `gate-touch-floors-whole.log` (417 cells on a fresh world at port 8974: 415 passed, 2 skipped, lot 4's two owed to
  lot 5), `gate-settings-sections-whole.log` (79, 20 pair-only skipped), `gate-control-look-whole.log` (50, 82 pair-only
  skipped), `gate-loading-states-settings.log` (4), `gate-visual.log` (`coarseFloor`, `a11y`: 14).
- 6.3: `_work/shots/fix-touch-floors-settings/lot3/` (untracked): `before/` at `bde9e1d4` (the base binary `d56731ba`),
  `after/` at the tip (the bundle `af18ccf0`), `READ.md` by `readpair.py`: 188 shots a side, light and dark at 320, 390,
  820, 820 with a mouse and 1440, and the two focus views at 390 and 820, one database and one clock; at 1440 16 equal by
  their sums, the other 20 within 30 px of
  raster noise on corner and glyph edges; at 820 with a mouse 28 equal, the other 8 within 48 px; axe's
  `label` findings stand on 60 before shots and no after shot (the pickers, R6).
- The gates: `gate-bundle.log`, `gate-build.log`, `gate-openspec.log`, `gate-file-line.log` (none), `fixround/gate-types.log`
  (green after the last edit), `gate-lint.log`.

### Lot 3, the fix round (both reviews, one round; logs under `fixround/`)

On the tree with lot 2 merged (`4a90f1a8`); lot 2's two owed entries for the inherit row on Reports are gone.

- Code F1 (the UI review's F2): Link types' row wraps under a finger at every width, the remove verb at the right above
  640. K7 red at `48c1d0a8` at 744, 768, 1024, 1180 and at 820 with a Label cleared (`red-48c.log`: 42, 18, 186, 30 and
  154 px past the row; no width withdrawn); `base-bde9.log`: the base fits at 744, 768 and 1180. M41, M47.
- Code F2 (the UI review's F1): the key's basis is its least width; a row is 162 tall at 360 and 390 (198 before), K17. M42.
- Code F3: each card, bucket and move picker's focused field says its words, K8 in `touch-floors.e2e.ts`; green at
  `48c1d0a8` (the code was right), M43 and M44 red.
- UI F3 and F4: the bucket's picker 8 under its name (K18, M45); the move area's lines 12 apart (K19, M46).
- M8, M13 and M14 again, red. M13 and `settings-sections`' K8 read axe only under `SETTINGS_SHOTS`: the whole file ran
  with it.
- The sweep still reads no filterable picker (`readControls`): queued for the journey's next owner, as both reviews file it.
- Gates: `gate-types.log` (green), `gate-touch-floors-whole.log` (486: 484 passed, 2 skipped),
  `gate-settings-sections-whole.log` (188: 164 passed, 24 skipped), `gate-control-look.log` (50, 82 skipped),
  `gate-visual.log` (14), `gate-vitest.log` (17 files, 478 passed, 1 skipped), `gate-land-check.log` (9 ok),
  `gate-lint.log`.
- The pair: `_work/shots/fix-touch-floors-settings/lot3-fix/` (untracked), 34 shots a side, `before/` at `bde9e1d4`,
  `after/` on the merged tree; no after shot scrolls sideways or holds an axe node.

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
  rows 45 at the least and growing with their lines: the fix round, F1, K4 at 820 and 1024, M48); `OWED` and `OWED_SIDEWAYS` hold nothing of this change (lot 5 took its four entries and its two; lot 2 its seven at its own landing); K7 on Connection & data at 320 green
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
  `mutant-m29.log` (its number then) red with the tip's own reading, the source restored by its sha256; the re-shot pair
  `_work/shots/fix-touch-floors-settings/lot5/fixround/` (8 shots a side at 820 and 1024 with touch, `READ.md`); after the
  last edit `gate-types.log`, `gate-touch-floors-whole.log` (409 on a fresh world at port 8977), `gate-nav-whole.log` (16, 1
  skipped), `gate-control-look-whole.log` (50, 82 pair-only skipped), `gate-visual.log` (14), `gate-land-check.log`,
  `gate-openspec.log`, `gate-vocabulary.log`, `gate-typos.log`, `gate-lint.log`.
