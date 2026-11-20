# report-grouping Specification

## Purpose
TBD - created by archiving change add-grouping-settings. Update Purpose after archive.

## Requirements

### Requirement: Grouping tabs come from settings
The hierarchy dropdown's grouping tabs SHALL come from the project's
`grouping_options` setting — an ordered subset of
`suites | behaviors | packages` (Files is no longer part of the
vocabulary; the custom-label entry SHALL always remain) — rendered
exactly as configured, in order. The Flat list mode SHALL always be
offered and pinned first (a display mode, never a setting entry,
never hide-able). An EMPTY `grouping_options` SHALL be the stored
hide-all: only Flat (and the custom-label entry) renders. Only an
ABSENT setting SHALL answer the default — Suites plus the always-on
Flat.

*(Evolved by add-report-refinements item 9 — the user's law, verbatim:
"Flat must be selectable; drop Files from the dropdown; the hierarchy
grouping is CONFIGURED IN SETTINGS (grouping by level):
flat/package/behaviour/suites are the default set, every entry
hide-able (and hide-all), only Flat + Suites visible by default; keep
the custom-label option; REMEMBER the user's last choice (e.g. always
show Flat after they enabled it)." Available-vs-visible are two
concepts: the setting governs what EXISTS; Flat and the default
visibility govern what RENDERS.)*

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
The user's last explicit grouping choice SHALL be remembered durably
per user AND per project (the user-pref plane, `grouping_last`) — a
tab, Flat, or a custom label — and SHALL restore as the opening
choice. A remembered choice the settings no longer offer SHALL fall
back to the first visible grouping; the project's default group_by
SHALL apply only when no remembered choice exists. The session mirror
SHALL win over the stored preference when the two disagree (a failed
preference write must not strand a stale choice).

#### Scenario: Durable remember-last

- **WHEN** a user picks Flat (or any offered grouping) and later opens
  the report in a fresh session
- **THEN** the report opens with the remembered choice for that project

#### Scenario: Hidden-remembered fallback

- **WHEN** the remembered tab was hidden from the project's settings
- **THEN** the report opens with the first visible grouping (never the
  project default) for that project

### Requirement: Unknown levels never render
Tree building SHALL drop parent levels whose label is unknown or absent
— matching the vendored Allure report's tree builder — instead of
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
