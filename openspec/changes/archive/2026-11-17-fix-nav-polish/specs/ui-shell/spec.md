# ui-shell Specification

## MODIFIED Requirements

### Requirement: The rail centers and holds one grid

The navigation rail SHALL center its icon column on the rail's true
centerline, render every glyph on one size-and-stroke grid with one
gap token, and keep each icon's size and position identical between
the collapsed and expanded states — including through the width
transition itself.

#### Scenario: The collapsed rail

- **WHEN** the rail is collapsed
- **THEN** the logo mark, the space mark, every row icon and the
  build-info button center on ONE vertical line (the slot column
  [16..40] of the 56px rail), measured in the live DOM

#### Scenario: The width transition

- **WHEN** the rail collapses or expands
- **THEN** no glyph changes size or horizontal position at any frame
  (the row geometry does not flip between anchor modes mid-animation)

## ADDED Requirements

### Requirement: Every vendored glyph renders whole

An icon rendered through the vendored SvgIcon SHALL draw with its
native viewBox at every pixel size the shell renders. Icons the
vendored set ships without a viewBox SHALL carry a patch whose grid
matches the icon's true path grid.

#### Scenario: An unpatched icon

- **WHEN** TorIcon renders a concept with no patch entry
- **THEN** the island props omit the viewBox key entirely (never
  `undefined`, which would overwrite the vendored default and clip
  the path to raw coordinate units)

#### Scenario: A patched icon

- **WHEN** TorIcon renders a patched concept
- **THEN** the patch grid matches the icon's path grid in the
  vendored bundle (16-grid icons patched to 16, 24-grid to 24)

### Requirement: The space letter is a designed mark

A space without an operator icon SHALL render its first letter as a
monogram tile — the shell's identity grammar (intent-primary fill,
control radius, 600 weight, optically centered ink), a distinct
visual unit beside icon glyphs, not a bare character sharing the
label's ink.

#### Scenario: The letter mark

- **WHEN** a space has no uploaded icon
- **THEN** its letter renders inside a filled, rounded tile whose ink
  center lands within 1px of the tile's geometric center, in the
  selector trigger, every dropdown row, the mini rail and the
  settings preview

#### Scenario: The mini rail's switcher affordance

- **WHEN** the rail is collapsed and more than one space exists
- **THEN** the corner chevron renders on a positioned wrapper (it
  must not participate in the mark's flex centering) with a lift-off
  ring, and the mark stays on the rail's centerline
