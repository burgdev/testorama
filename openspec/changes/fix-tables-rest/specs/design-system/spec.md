## MODIFIED Requirements

### Requirement: A column head has one form

A table's column heads SHALL be sentence case at `--tor-text-xs`, weight 500, in
`--color-text-muted`, with no letter-spacing, a sortable head's control included. The
head's padding, its band and its sort control are the host's. The rule reaches Test runs
flat and grouped, the projects table, Storage, the wide Defects table and the dashboards'
table widget (`WidgetRenderer`'s `.wtable th`), which join the tables that already wear
it. The compare pages' own tables (`ParamVariantTable`'s `.pvt-h`,
`CompareModeView`'s `.cmv-pdelta-table th`), under the report's type scale, are
not under this rule: they are UX24's returned item, after `fix-touch-floors` lot 2.

#### Scenario: Six tables beside Milestones

- **WHEN** Test runs, Test runs grouped, the projects table, Storage, the wide Defects
  table and a dashboard widget in its table form render at 1440
- **THEN** each visible head computes the size, weight, colour, case and tracking of the
  Milestones table's heads, and no head's height moves

## ADDED Requirements

### Requirement: A column head stands on its cells' side

In a table whose number cells are right-aligned, the head of such a column SHALL be
right-aligned too: it takes the cells' class, and the host's `th.num` rule says so. A
sortable head's control SHALL move whole: its word and its mark end at the values' edge.
A head over left-aligned cells SHALL stay left. The rule reaches the wide Defects
table's Count and Cases heads and Test runs grouped's Duration head; in a grouped list a
group head's cell of a number column SHALL stand on the same side as the run rows' cells
under it. The rule reaches the tables under the form above; the compare pages' own tables are not under it: `ParamVariantTable`'s Duration head (`.pvt-h-dur`) stands left over its right-aligned cells today, UX24's returned item, a small change of their own.

#### Scenario: The three heads and the dash

- **WHEN** the wide Defects table and Test runs grouped render at 1440
- **THEN** the Count, Cases and Duration heads compute the text alignment of the cells
  under them, and the group head's Duration cell that of the run rows' cells
