# add-dashboard-refactoring: slice A (quick wins) — spec deltas

Status: implementing (slice A). Sources: proposal.md (user, verbatim),
design.md (claude-opus-5-5). This delta covers the slice A surfaces only;
slices B–E extend it as they land.

## ADDED Requirements

### Requirement: Dashboards lead the app; Projects lives in the navbar

The left menu SHALL carry Dashboards · Test runs · Test cases · Defects
(+ Storage below the fold, Settings below the separator) with NO Projects
entry; the projects overview stays a route reachable from the breadcrumb
root and a project-switcher footer action ("All projects"), and the
project switcher SHALL show a "Select project" placeholder (never
disappear) on project-less routes.

#### Scenario: The app opens on dashboards
- **WHEN** a visitor opens `/` with no prior state
- **THEN** the landing resolves the project (user pref `default_project` →
  `localStorage testorama.lastProject` → first known project → the
  projects overview when none exists) and replaces onto that project's
  dashboards section

#### Scenario: Switching projects lands on dashboards
- **WHEN** the caller switches projects from a global surface (settings,
  the projects overview, storage) or the first navigation into a project
- **THEN** the target is the dashboards section of the new project
  (FIRST_SECTION), never a hard-coded section

### Requirement: The dashboard create flow offers scope

The New-dashboard control SHALL open an inline popover (never a modal)
with a name, a start-from choice (blank · templates · copy of the
default board) and a visibility choice (Only me / Everyone in project);
the project option SHALL be disabled for callers without
project-settings:write, with the hint "Project dashboards are curated by
maintainers. Create it as yours, then ask a maintainer to publish it.",
and the default SHALL be project scope for a maintainer on a project
with no project boards yet, personal otherwise.

#### Scenario: A non-maintainer cannot create project dashboards
- **WHEN** a caller without project-settings:write opens the popover
- **THEN** "Everyone in project" is disabled with the maintainer hint and
  the create carries scope personal

#### Scenario: Scope moves from the context menu
- **WHEN** a maintainer opens a personal board's actions (list row or
  board header) or any caller opens a project board's actions
- **THEN** "Publish to project" (maintainers, personal → project) and
  "Make a personal copy" (project → personal copy) are offered, and
  editing a project board without maintain rights reads "Edit a copy"
  which forks a personal copy and opens it in edit mode

### Requirement: Edit mode is visible

The dashboard builder SHALL paint the snap lattice behind the widgets in
edit mode (lane and line tokens, neutral or accent, fading in over
200ms, always ≥6 spare rows below the last widget), every widget SHALL
carry an always-on edit bar (grip + title + Configure / Duplicate /
Remove; the bar is the drag handle), resize grips SHALL be visible
(corner grip plus right/bottom edge strips), and the drag/resize
placeholder SHALL read as a drop target carrying a live size badge in
grid units.

#### Scenario: The grid reads as a snap target
- **WHEN** edit mode opens
- **THEN** the lattice, per-widget chrome, and resize grips are visible
  without hover, the drop target is styled with the target tokens, and a
  size badge tracks the gesture in grid units (e.g. 8 × 5)

## MODIFIED Requirements

### Requirement: Theme contrast and type scale

`--color-text-secondary`/`--color-text-muted` on dark SHALL measure AA
(4.5:1) on every surface they touch (overlay included); the UI type
scale SHALL live in `--tor-text-*` tokens (base 15, cells 14, meta 13,
floor 12; titles 24, KPI 34) with raw `font-size: Npx` banned outside
tokens.css; the composed report surfaces SHALL be pinned to the pre-bump
scale via `.tor-type-v1` on their roots; chart text SHALL read the
scheme through registered chart themes so axis labels, legends, and
tooltips recolor on theme flips; non-hovered series SHALL dim to 0.55
opacity under series focus (never the library default ~0.1); category
axes SHALL rotate labels 0/45/90 by measured width and run labels SHALL
compose title and date (rich text, dates on the axis when titles carry
no signal).
