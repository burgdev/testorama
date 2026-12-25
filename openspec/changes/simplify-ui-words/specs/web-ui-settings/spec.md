## ADDED Requirements

### Requirement: A setting is explained in one line and its key is in the tooltip
An inheritable setting SHALL show its name and at most one hint. Its stored key
SHALL be the tooltip of the name and SHALL NOT be visible text, on every section
that renders such a row. On the project's General page each section SHALL be
explained in one line that says what the reader gets. What a line says about a
choice SHALL be what the server does with it: Metrics "Auto" finds metrics in
CSV and JSON attachments, and "Strict" differs from it only in skipping JSON
that is not marked as metrics. The page's description SHALL state the order in
which a value is found: the project's own, its space's, the global one. A
section that needs a project SHALL say "Upload a first test run", never
"testrun".

#### Scenario: The grouping tabs
- **WHEN** a project's General page renders
- **THEN** "Grouping tabs" shows with the hint "The tabs a report shows, in this
  order.", `grouping_options` is the name's tooltip and is nowhere in the visible
  text; a row that prints the key reds the cell

#### Scenario: The metrics choices
- **WHEN** the Metrics section renders
- **THEN** Auto reads "Finds metrics in CSV and JSON attachments." and Strict
  reads "Like Auto, but skips JSON that is not marked as metrics."; neither says
  that Strict limits which columns are accepted

#### Scenario: No project yet
- **WHEN** General, Detectors, Detection policy or Milestones opens at the project
  scope of a server without projects
- **THEN** the text says "Upload a first test run" and holds no "testrun", and the
  section's action stays
