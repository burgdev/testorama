## MODIFIED Requirements

### Requirement: The quick filter's key has a line of its own in the settings panel

From 1024 up a quick filter's key field in the builder's settings panel SHALL take the whole width
of its row, and its label, its default, Multi and its remove verb
SHALL stand on the line under it, with a mouse and with touch. No control of the row SHALL overlap
another. Below 1024 the row SHALL keep the form it has there. Under a coarse pointer the row's
controls SHALL keep the floors they have. The placeholder of the default SHALL stand whole in its field,
at every width and under both pointers: it reads "Default", and the field's accessible name SHALL go on
naming the quick filter it belongs to.

#### Scenario: A laptop with a mouse

- **WHEN** the settings of a board with one quick filter are open at 1024, 1280 and 1440 with a mouse
- **THEN** the key field is as wide as its row (266 px; it was 18) and overlaps no neighbour; the
  rule left under the coarse pointer alone reds the cell

#### Scenario: Below the panel

- **WHEN** the same settings are open at 1023
- **THEN** the row keeps the form and the widths it had

#### Scenario: The default's placeholder

- **WHEN** the same settings are open with an empty default at 820, 1024 and 1440, with a mouse and with
  touch on
- **THEN** the placeholder's words are no wider than the field's content; "Default value" (77 px in 46 to
  57) reds the cell
