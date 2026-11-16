# ui-shell Specification

## ADDED Requirements

### Requirement: The rail centers and holds one grid

The navigation rail SHALL center its icon column on the rail's actual
width, render every glyph on one size-and-stroke grid with one gap
token, and keep each icon's size and position identical between the
collapsed and expanded states.

#### Scenario: The collapsed rail

- **WHEN** the rail is collapsed
- **THEN** every icon centers on the rail's true centerline at one glyph
  size with one stroke weight

### Requirement: Spaces show a letter or an operator icon

A space without an operator icon SHALL render its first letter in the
icon box; an uploaded icon (svg or png, cropped, downscaled, stored as a
database blob) renders in its place.

#### Scenario: The space without an icon

- **WHEN** a space has no uploaded icon
- **THEN** its selector entry shows the space's first letter

### Requirement: The bottom bar holds five full labels

At compact widths the bottom bar SHALL show five items with Milestones
in More and no truncated label.

#### Scenario: The 390 bottom bar

- **WHEN** the viewport is 390 wide
- **THEN** five items render with full labels
