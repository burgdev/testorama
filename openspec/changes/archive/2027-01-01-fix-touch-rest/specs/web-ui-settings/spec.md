## ADDED Requirements

### Requirement: The property type's editor stands in from its ground

In the property keys, in the table form and in the rows, the editor of a key's type SHALL stand at least 8 px in
from the edges of its tinted ground on every side. Save type and Cancel SHALL stand side by side on one
line and SHALL wrap as one. The page SHALL NOT scroll sideways with the editor open.

#### Scenario: The editor at every form

- **WHEN** a key's type is edited at 390, 820, 1024 and 1440, with a mouse and with touch on, with
  "derive fields by regex" off and on
- **THEN** the label "Type" starts 8 px inside the ground (it stood at 0), Save type and Cancel share one
  line (at 390 and 820 they stood on two), and the page does not scroll sideways; the inset or the group
  taken away reds the cell
