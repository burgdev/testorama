## MODIFIED Requirements

### Requirement: Law L32, section headings are TorSection

Section headings in a migrated detail body SHALL be `TorSection`. No
`text-transform: uppercase` SHALL be declared outside
`web/src/components/ui/` in the reach, except on the licensed set the
fixture pins, by form or by file. By form: a `.tor-eyebrow` selector
(the one licensed uppercase style in `base.css`, not a section
heading), the strip's More menu's group headings (`DashboardTabs.vue`),
and a label at `--tor-text-2xs` or `--tor-text-xs` with
`--tor-tracking-caps` (the `settings/GlobalSettingsSection.vue` form;
the fixture SHALL key the form on size and tracking, never on the text
colour: a secondary label and a rule declaring no colour both pass).
A `th` or `[role=columnheader]` selector is licensed by NO form: in
capitals it SHALL fail, at that size and tracking too (a column head is
sentence case, openspec refine-shell-and-tables).
By file: the four compare label files (`report/compare/AttachmentPairView.vue`,
`AttachmentsSection.vue`, `ChangeList.vue`, `TextCompare.vue`: five
uppercase rules at `--tor-text-min`, the pair anatomy's own), the two
`.origin-chip` files (`analytics/MilestoneSourcesCard.vue` and
`settings/RequirementsSourcesSection.vue`: an origin badge, not a
section heading, 2xs and uppercase with no caps tracking, so the form
does not pass it) and the report's view file (`views/TestRunReportView.vue`:
its own two rules at `--tor-text-min`, `.rp-rtests-h` and the
element-less `.rp-defect-state`, the report's internals, which lane E's
four swaps leave alone). The four hand copies of the muted form pass
the scan by their form; their move onto `.tor-eyebrow` SHALL be their
lanes' task for the four the re-reviews named: `cases/CaseMembersPanel.vue` (A2),
`analytics/LastRunsStrip.vue` (C), `CompareModeView.vue` (D) and
`PreferencesView.vue`'s rail (F). The form's other copies (chips,
control and column labels, Settings' `.nav-group` sub-nav groups)
SHALL pass the scan by their form and stay; the licensed style is not
made the form's one source in this change.

#### Scenario: A planted violation fails red

- **WHEN** a scratch copy of a migrated detail view declares
  `text-transform: uppercase` on a section title class
- **THEN** the gate fails under L32 naming the selector

#### Scenario: The licensed set passes

- **WHEN** a migrated view renders its sub-nav's group labels through
  `.tor-eyebrow`
- **THEN** L32 passes

#### Scenario: A capital column head fails

- **WHEN** a table declares `text-transform: uppercase` on its `th` or on
  `[role=columnheader]`, with or without `--tor-text-xs` and
  `--tor-tracking-caps`
- **THEN** the gate fails under L32 naming the selector

#### Scenario: The origin badges pass

- **WHEN** `MilestoneSourcesCard.vue` or `RequirementsSourcesSection.vue`
  keeps its `.origin-chip` uppercase without caps tracking
- **THEN** L32 passes for those files by name, and fails for the same
  rule in any other file of the zone until its lane moves it

#### Scenario: The hand copies pass by their form

- **WHEN** `CaseMembersPanel.vue` keeps its `.owner-label` at
  `--tor-text-xs` with `--tor-tracking-caps`
- **THEN** L32 passes it by its form (the move onto `.tor-eyebrow` is
  lane A2's task, not the law's finding)

## ADDED Requirements

### Requirement: A column head has one form

A table's column heads SHALL be sentence case at `--tor-text-xs`, weight 500, in
`--color-text-muted`, with no letter-spacing, a sortable head's control included. The
head's padding, its band and its sort control are the host's. The rule reaches Test runs
flat and grouped, the projects table, Storage and the wide Defects table, which join the
tables that already wear it. The compare pages' own tables (`ParamVariantTable`'s
`.pvt-h`, `CompareModeView`'s `.cmv-pdelta-table th`), under the report's type scale, are
not under this rule: they are UX24's returned item, after `fix-touch-floors` lot 2.

#### Scenario: Five tables beside Milestones

- **WHEN** Test runs, Test runs grouped, the projects table, Storage and the wide Defects
  table render at 1440
- **THEN** each visible head computes the size, weight, colour, case and tracking of the
  Milestones table's heads, and no head's height moves

### Requirement: A status has two forms, one for rows and one for heads

A test status or a verdict in a row of a list or a table SHALL be the dot and the word
(`TorStatusLabel`). In the head of a page, a pane or a card it SHALL be the filled pill
(`TorStatusChip`). There SHALL be no third form. The report's tree, whose status is
Allure's icon (hard rule 6), is not under this rule; nor is a count pill or a chart mark.
The pattern editor's preview (`PatternEditor`) and the report comparison's list
(`ReportCompareView`) still wear the pill in a row: they are UX24's returned rows, a small
change of their own after `fix-touch-floors` lot 2 and `fix-loading-states` lot 3. A
milestone's verdict SHALL keep its own words, its lock when frozen and its title; a
verdict with nothing measured ("no case data") SHALL wear the neutral hollow mark and no
status colour. A lifecycle word, a triage chip, a match tag and a defect's glyph are not
statuses under this rule.

#### Scenario: The rows

- **WHEN** Milestones with an open census and Unassigned runs render
- **THEN** every status in their rows is a dot and a word, with no fill and no border

#### Scenario: The heads

- **WHEN** a test run's report and a run's card render
- **THEN** the status in their heads is the filled pill

#### Scenario: A milestone without case data

- **WHEN** a milestone has no measured test case
- **THEN** its verdict reads "no case data" beside the hollow neutral mark, not in the
  colour of "unknown"
