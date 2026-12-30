## ADDED Requirements

### Requirement: The registry's table row keeps every cell on its line

In the registry's TABLE anatomy every cell of a row SHALL be a table cell that ends on
the row's line: no cell SHALL declare a display other than the table's own, and a cell
that needs a flex layout SHALL carry it on a wrapper inside. The Status cell's glyph
SHALL stand on the row's line with the title and the verb.

#### Scenario: The Status cell

- **WHEN** the registry's table anatomy renders at 1440
- **THEN** the Status cell computes a table-cell display, its bottom edge stands within
  half a pixel of the row's other cells', and its glyph's centre within half a pixel of
  the row's line (the title's or the verb's)
