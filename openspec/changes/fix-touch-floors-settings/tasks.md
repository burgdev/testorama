# Tasks: fix-touch-floors-settings

Rulings (R), cells (K, D) and mutants (M) are in `design.md`. Each cell is written first and
seen red, then the code. The five lots land apart: 1, then 2 with 4, then 3 with 5; the change
stays open, its deltas unapplied, until lot 5 lands. The implementer never commits.
`dev lint` and `dev web types` once, at the end of each lot.

## 0. The start of each lot

- [ ] 0.1 The lane names its base on `main` and reads what moved there in its files.
- [ ] 0.2 The lot's views are read once at the base: a short control that is not in the
      design's tables is named to the master before any code.
- [ ] 0.3 The before side of the evidence, light and dark, 390 and 820, sums in its log.
- [ ] 0.4 The file count is taken again. More than ten stops the lot and goes to the master.

## 1. Lot 1: the row layout and the source tables

- [ ] 1.0 The rule in `base.css` worn by Runtime settings ALONE, its scoped sheet in place: K1 and K3 green at 320, 390 and 820, M1, M15 and M16 red. Only then the other four. A size that differs from the design by more than 2 px goes to the master.
- [ ] 1.1 K1, K3, K4 and K8 red on Server, Template variables, Requirement sources and
      Milestone sources; `SERVER_WIDTH_AT_390` deleted.
- [ ] 1.2 `base.css`: the shared row layout, its two tiers, the 45 px row above them (R1, R2).
- [ ] 1.3 The five components wear it, with their floors (the design's lot 1 table).
- [ ] 1.4 `STYLEGUIDE.md`: a settings table that does not fit becomes rows (R2); "A11y
      floors" names where a box may grow (R4).
- [ ] 1.5 Export and Import on the owed list, owner lot 5.
- [ ] 1.6 M1 to M5, M7, M10, M14 to M17.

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

- [ ] 6.1 The token lint; the law specs `designSystemLaw`, `glyphLaw`, `reportTypeFloor`,
      `touchFloors`; the unit specs that mount the lot's components.
- [ ] 6.2 The lot's cells of `touch-floors.e2e.ts`, and `settings-sections.e2e.ts` whole.
- [ ] 6.3 The after side of the evidence; what is equal by its sum is named.
- [ ] 6.4 The code review and the full UI review on the same commit.
- [ ] 6.5 At the last lot: the deltas applied, the change archived.
