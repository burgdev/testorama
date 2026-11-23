# ui-shell Specification (delta)

## ADDED Requirements

### Requirement: Mobile parity for the switcher, the status numbers, the defect counts, and the scroll hide

On narrow viewports the project switcher panel SHALL size to
`min(90vw, max-content)` with uniform row overflow (ellipsis, never
mixed wrapping) and touch targets of at least 44px; status pills
SHALL keep their numeric counts at every viewport (the count never
drops for an icon-only render); the run page's Defects tab and
run-scoped defect headers SHALL show both the defect and the
suggestion counts (the navigation-badge grammar); the defects list
SHALL hide its mobile header on scroll-down and reveal on scroll-up,
the same mechanism the tests list uses; a run's unattached failures
SHALL produce suggestions at scale (a 4000-failure run shows a
corresponding suggestion count, or the data bug is fixed where it
lives).

#### Scenario: The switcher opens full-width on a phone

- **WHEN** the project switcher opens on a 390px viewport with
  projects named longer than two characters
- **THEN** the panel spans up to 90vw and every project name renders
  fully or clips at the panel edge — never at two characters

#### Scenario: The status pills keep their numbers

- **WHEN** the cases page renders on a narrow viewport with counted
  statuses
- **THEN** every status pill shows its count (labels may drop, the
  number never)

#### Scenario: The run's Defects tab shows both numbers

- **WHEN** a run page's Defects tab renders with attached defects and
  open suggestions
- **THEN** the tab label carries both counts in the nav-badge grammar

#### Scenario: The defects header hides on scroll-down

- **WHEN** the defects list scrolls down on mobile
- **THEN** the header collapses like the tests list's (scroll-up
  reveals it; the never-shift law holds)
