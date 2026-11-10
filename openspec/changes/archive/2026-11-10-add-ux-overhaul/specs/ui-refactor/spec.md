# ui-refactor Specification (ux-overhaul delta: the owner round 2026-11-09)

Owner asks, verbatim (proposal.md "Owner round 2026-11-09"): 'the logo
needs to be centered, move everything to the right' · 'increase icons
(and text size in normal mode) as well.' · 'The server info "tooltip"
is vertical (2nd image). Do not use question mark icon, but (i) info.
It also moves (the three icons on the bottom), I am not sure what
exactly. But measure both positions, it is not allowed to move up or
down.' · 'In the project overview I just wanna see the project cards,
not recent run cards. The project name is the most important, mabe add
a small tren graph or dots (I prefer graph with pas courve ..) And the
circle with the latest number'

## ADDED Requirements

### Requirement: The nav rail's expanded layout (owner round 2026-11-09)

The expanded navigation rail SHALL center the brand row horizontally in
the rail's width, and every nav row (main items, tail items, the
build-stamp row) SHALL be right-anchored: the label first, the badge
chip beside the label, the icon in a right-hand column adjacent to the
rail's divider. Expanded-mode icons SHALL render at 18px and labels at
the 16px type token (`--tor-text-md`). The mini rail (56px, lane G's
ratified grammar) keeps its centered icons, 16px glyphs, and dot
badges, and the badge chip keeps its auto-margin-free placement (the
row owns the right anchor).

#### Scenario: The logo is centered, everything else is to the right

- **WHEN** the rail renders expanded
- **THEN** the brand row's center matches the rail's center (measured
  delta ≤ 1px), and each nav row reads `[label][badge chip][icon]` with
  the icons forming one right-aligned column at the divider

#### Scenario: Icon and text sizes in normal mode

- **WHEN** the rail renders expanded
- **THEN** nav icons render at 18px and labels at `--tor-text-md`
  (16px); in mini the icons stay 16px

### Requirement: The build-stamp popover overlays, never pushes (owner round 2026-11-09)

The rail's build-info popover (mini mode) SHALL size to its content
(`width: max-content`, capped at `min(280px, calc(100vw - 80px))`) so it
never collapses to a one-character-per-line vertical column (the bug:
`left: calc(100% + 10px)` places the box beyond its containing block,
making shrink-to-fit resolve to min-content, which `overflow-wrap:
anywhere` reduces to one character). The popover SHALL render
absolutely positioned out of flow: opening or closing it MUST NOT
insert, remove, reorder, or move any node in the rail's tail (the
Storage, Settings, and info rows stay byte-identical). The build-stamp
concept SHALL use the `(i)` info icon, never a question mark.

#### Scenario: The tooltip is never vertical

- **WHEN** the popover opens in the mini rail
- **THEN** it renders one horizontal mono line (measured 279px wide on
  a 1440px viewport, capped at 280px), wrapping only at the cap

#### Scenario: The three bottom icons do not move

- **WHEN** the popover opens or closes (hover preview, pin, tap-away,
  Escape)
- **THEN** every tail row's and the info button's position is unchanged
  (measured before/after: identical bounding boxes)

### Requirement: The projects overview shows only project cards (owner round 2026-11-09)

The projects overview (cards view) SHALL render ONLY project cards; the
recent-runs rail SHALL NOT render on any install size. Each card SHALL
carry the project NAME as its hero element (the largest text on the
card), a pass-rate TREND CURVE derived from the project's recent runs
list (the per-project `/testruns` probe, newest first, capped at the
trend length; a lone dot when exactly one run plots; nothing before the
first run), and a CIRCLE: an SVG ring whose arc length is the latest
run's pass rate, whose hue is the latest run's verdict (status hues,
never intent), with the pass-rate number centered; the ring's aria-label
names the verdict so color is never the only signal. A project with no
runs renders the empty ring and the honest "no runs yet" state. The
list view (the projects table) keeps its columns unchanged.

#### Scenario: No recent-run cards anywhere

- **WHEN** the overview renders with two or more projects that have
  runs
- **THEN** no recent-runs section or recent-run card renders

#### Scenario: The card anatomy (name hero, curve, circle)

- **WHEN** a project with runs renders as a card
- **THEN** the name is the hero text, the ring shows the latest pass
  rate with the verdict hue class, and the curve plots one point per
  run with a pass rate, oldest to newest

#### Scenario: The trend derives from the runs list

- **WHEN** the overview loads
- **THEN** each project is probed once at `/testruns` with
  `limit=12&order=created:desc`, and the plotted points are that list's
  pass rates reversed (oldest → newest); runs with zero results never
  plot
