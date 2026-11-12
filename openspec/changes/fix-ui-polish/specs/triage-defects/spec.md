## MODIFIED Requirements

### Requirement: One runs surface for every defect kind

Defects, suggestions and mutes SHALL render their test-run listing
through one shared surface (the same grouping toggle with its persisted
preference, the same row grammar, the same counters); a suggestion is
a defect that is not confirmed yet, and the surfaces SHALL NOT fork.
The suggestion rides the queue-occurrences lane scoped to runs; the mute
rides its case's result history with cursor-complete pagination (no
silent caps).

The surface's polish laws (fix-ui-polish): the row carries no visible
status word (the shape-coded icon carries it in title/aria); the res_
id renders inside the row's expanded panel, never at list level; the
transient 'attached' mark reads the accent family, never the amber
diff mark; under By test name the branch chip leads the row's chips;
the tool row reads the loaded summary 'N test runs · N tests' with
'loaded so far' while a page remains, and carries Expand all /
Collapse all quiet verbs acting on the visible groups; the dead vs
reads text-muted with no opacity overlay; and the whole listing is a
keyboard tree (role=tree, one roving tab stop, bands level 1 and rows
level 2) where ↑/↓ walk the visible stops, →/← expand and collapse,
Home/End land on the ends, and Enter opens (a band toggles, a row
follows its result link).

#### Scenario: A suggestion beside a confirmed defect

- **WHEN** a user opens the runs tab of a suggestion and of a confirmed
  defect over the same data
- **THEN** both render the identical surface grammar (toggle, group
  headers, row columns, chips) with only the subject copy differing

#### Scenario: The row anatomy under the polish pass

- **WHEN** a failure row renders at list level
- **THEN** its status word is absent from the visible row and rides
  the status icon's title and aria-label
- **AND** no res_ id renders at list level; expanding the row shows
  the full result id in its panel

#### Scenario: The keyboard tree

- **WHEN** the listing has focus and the user presses arrow keys
- **THEN** ↑/↓ move focus between the visible group bands and rows,
  →/← expand and collapse them, and Enter opens the focused stop
  (a band toggles its group, a row opens its result in the run report)
