## ADDED Requirements

### Requirement: A defect compare reads each side under its own run

In defect mode the pair SHALL be read under each side's own testrun. Where the
default base's row is on no page the view has read, the view SHALL learn its run
from the defect's oldest occurrence. Where a named base's row lands with a later
page, the pair SHALL be read then. The view SHALL NOT ask for a document under
no run.

#### Scenario: The default base is on a later page

- **WHEN** a defect compare opens, the oldest occurrence's test sorts past the
  walk's first page, and no later page has been read
- **THEN** the pair stands; without the read of the oldest occurrence the pane
  says "a side could not be loaded" and the cell reds

#### Scenario: A named base on a later page, opened from its address

- **WHEN** an address that names a base from the walk's second page is opened
- **THEN** the pair stands once that page has landed, and no document was asked
  under no run
