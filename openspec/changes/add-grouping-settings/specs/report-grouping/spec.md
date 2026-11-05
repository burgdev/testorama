## ADDED Requirements

### Requirement: Grouping tabs come from settings

The grouping tabs offered by the report and run-detail tree surfaces are
the project's `grouping_options` setting, in order — never a hard-coded
set. Absent the setting, exactly one tab exists: Suites.

#### Scenario: Settings-driven tab list

- **WHEN** a project sets `grouping_options` to `["behaviors","suites"]`
- **THEN** the report tree and run-detail tree offer exactly Behaviors
  and Suites tabs, in that order, and no other grouping tabs render

#### Scenario: Default is Suites only

- **WHEN** the setting is absent
- **THEN** exactly one grouping tab renders: Suites

#### Scenario: Invalid values refused honestly

- **WHEN** the setting names an unknown grouper or contains duplicates
- **THEN** the settings write is refused with the accepted-grouper list

## MODIFIED Requirements

### Requirement: Grouping tabs come from settings

*(Evolved by add-report-refinements item 9 — the user's law, verbatim:
"Flat must be selectable; drop Files from the dropdown; the hierarchy
grouping is CONFIGURED IN SETTINGS (grouping by level):
flat/package/behaviour/suites are the default set, every entry
hide-able (and hide-all), only Flat + Suites visible by default; keep
the custom-label option; REMEMBER the user's last choice (e.g. always
show Flat after they enabled it).")*

Two distinct concepts govern the hierarchy dropdown:

- **AVAILABLE** (the settings plane): `grouping_options` is an ordered
  subset of `suites | behaviors | packages` — Files is no longer part
  of the vocabulary, and the custom-label entry always remains.
- **VISIBLE** (what renders): the Flat list mode is ALWAYS offered and
  pinned first (it is a display mode, not a grouping tab — never a
  setting entry, never hide-able); the grouping tabs render exactly as
  configured, in order. An EMPTY `grouping_options` is the stored
  hide-all: only Flat (and the custom-label entry) renders. Only an
  ABSENT setting answers the default — Suites plus the always-on Flat.

#### Scenario: Settings-driven tab list

- **WHEN** a project sets `grouping_options` to `["behaviors","suites"]`
- **THEN** the report tree and run-detail tree offer exactly Behaviors
  and Suites tabs, in that order, and no other grouping tabs render

#### Scenario: Default is Flat + Suites visible

- **WHEN** the setting is absent
- **THEN** the hierarchy dropdown offers exactly the Flat entry and one
  grouping tab: Suites

#### Scenario: Hide-all

- **WHEN** the setting is present but empty (`[]`)
- **THEN** the dropdown offers only the Flat entry (plus custom label);
  no grouping tab renders

#### Scenario: Files is not a tab

- **WHEN** the setting names `files`
- **THEN** the settings write is refused — `files` is no longer in the
  accepted list (`suites | behaviors | packages`)

#### Scenario: Invalid values refused honestly

- **WHEN** the setting names an unknown grouper or contains duplicates
- **THEN** the settings write is refused with the accepted-grouper list

### Requirement: Remembered grouping choice

The user's last explicit grouping choice (a tab, Flat, or a custom
label) is remembered DURABLY on the user-pref plane (`grouping_last`) —
across sessions and devices — and restores as the opening choice. A
remembered choice the settings no longer offer falls back to the first
visible grouping; the project's default group_by applies only when no
remembered choice exists.

#### Scenario: Durable remember-last

- **WHEN** a user picks Flat (or any offered grouping) and later opens
  the report in a fresh session
- **THEN** the report opens with the remembered choice

#### Scenario: Hidden-remembered fallback

- **WHEN** the remembered tab was hidden from the project's settings
- **THEN** the report opens with the first visible grouping instead

## ADDED Requirement: Unknown levels never render

Tree building drops parent levels whose label is unknown or absent —
matching the vendored Allure report's tree builder — instead of
synthesizing "unknown" nodes.

#### Scenario: Missing intermediate label

- **WHEN** a result carries labels for a deeper level but not an
  intermediate one of the active grouping (e.g. Behaviors with a story
  but no feature)
- **THEN** no node named "unknown" (any casing) is produced and the
  result attaches to its nearest known ancestor

#### Scenario: Pinned across groupers

- **WHEN** the conformance fixture with missing intermediate labels runs
- **THEN** zero unknown-named nodes exist in every grouping kind

#### Scenario: Mixed same-level trees

- **WHEN** one run mixes results that carry suite labels with results
  that carry none
- **THEN** the suite folder and the bare results render at the SAME
  level (the Allure builder's root holds groups and leaves side by
  side) — no wrapper is synthesized around either
