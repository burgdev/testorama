## ADDED Requirements

### Requirement: Native controls take the app's font

Every `button`, `input`, `select` and `textarea` SHALL inherit the font and the
ink of its surroundings unless its own class sets them. No visible control SHALL
compute to a font family outside `--tor-font-ui` and `--tor-font-mono`, and none
SHALL show the browser's own `outset` border.

#### Scenario: Settings, Preferences and the styleguide

- **WHEN** every section of Settings, Preferences and the styleguide is open at
  1440, in either theme
- **THEN** each visible native control computes to one of the two families and to
  no `outset` border; with the shared rule dropped, the order buttons in Labels
  and the switches in Appearance compute to Arial

#### Scenario: The Labels buttons are the house button

- **WHEN** a maintainer opens Settings, Labels and properties with a draft label
  kind listed
- **THEN** "Confirm" and the reload button read as small ghost buttons of the
  house, and the reload button has the accessible name "Reload the registry"

### Requirement: A live neutral control is raised and bordered

A live control without an accent, a status or a danger fill SHALL, where it
paints a box, rest on `--color-bg-raised` with its border in
`--color-border-default`, or in the quieter or dashed border its own class sets.
This SHALL hold for buttons, text fields and selects in both themes. A field,
chip or card whose own sheet paints a page surface keeps it. The grey
control fill SHALL NOT be the resting fill of a live control. A segmented
control's trough, a static chip and the pointer's hover wash keep it: under the
pointer a button SHALL still show its wash. A count or
badge inside a live control SHALL keep a fill that differs from the control's. A
select's chevron SHALL read at least 3:1.

#### Scenario: The head of Test runs

- **WHEN** Test runs renders at 1440 in either theme
- **THEN** "Show hidden", "CSV" and the project select rest on the raised surface
  (`#fcfdfd` light, `#1b2424` dark) with a visible border, and the select's
  chevron reads about 8.08:1 light and 8.70:1 dark; with the shared binding
  dropped they rest on `#d6dcdd` and `#2d3332` again

#### Scenario: A count inside a live chip

- **WHEN** run compare shows a chip with a count, "Added 4"
- **THEN** the count's capsule has another fill than the chip, and the number
  reads at least 4.5:1 on it

#### Scenario: A bare button keeps its hover wash

- **WHEN** the pointer rests on a borderless row button, such as a collapsible head
  in run compare, in either theme
- **THEN** the button shows the grey control fill, as before this change

#### Scenario: A static chip stays grey

- **WHEN** a list has no grouping and its bar reads "Group by: None"
- **THEN** "None", which takes no action, keeps the grey control fill

### Requirement: A disabled control reads as off and can be read

A disabled control that has a box SHALL rest on the grey control fill, with no
visible border and no opacity, its ink in `--color-text-secondary` at 4.5:1 or
more on every surface in both themes. A disabled primary button SHALL take the
same form. A disabled tab, menu item, icon button, count chip or bare Cancel or Edit verb SHALL be dimmed
whole, its ink at 3:1 or more in every part, and SHALL gain no box. A disabled
control that is pressed or checked SHALL keep its chosen fill, its ink at 4.5:1 or
more, except a count chip, which dims whole. A disabled select SHALL NOT
be lighter than a live one in the light theme. `TorInput`'s and the detector
editor's read-only text form, native checkboxes and radios, and `aria-disabled`
elements keep the forms ruled for them.

#### Scenario: A button that waits for a name

- **WHEN** Settings, Spaces shows "Create space" with the name field empty, in
  either theme
- **THEN** the button has the grey fill and no visible border, and its label
  reads at least 4.5:1 (about 5.94:1 light and 7.07:1 dark); once a name is typed
  it takes its live look

#### Scenario: Live and disabled selects

- **WHEN** a live select and a disabled one stand on the same surface
- **THEN** the live one is raised with a border and the disabled one grey without,
  in both themes; in the light theme the disabled one no longer reads `#fafafc`

#### Scenario: The first row cannot move up

- **WHEN** Settings, Labels lists the kinds, and "Move up" on the first row is
  disabled
- **THEN** its icon reads at least 3:1 (it read 1.50:1 light and 1.82:1 dark), is
  dimmer than "Move down" beside it, and has no box

#### Scenario: A reader without the right to edit sees the choice

- **WHEN** a project setting's mode switch is disabled because the reader may not
  edit it
- **THEN** the chosen segment keeps its accent fill and the others do not, and its
  label reads at least 4.5:1

#### Scenario: A zero count dims whole

- **WHEN** run compare has no newly failing pair
- **THEN** the disabled chip "Newly failing 0" is dimmed together with its red
  badge, and its label reads at least 3:1
