# triage-defects Specification (delta)

## ADDED Requirements

### Requirement: One runs surface for every defect kind

Defects, suggestions and mutes SHALL render their test-run listing
through one shared surface (the same grouping toggle with its persisted
preference, the same row grammar, the same counters); a suggestion is a
defect that is not confirmed yet, and the surfaces SHALL NOT fork. The
suggestion rides the queue-occurrences lane scoped to runs; the mute
rides its case's result history with cursor-complete pagination (no
silent caps).

#### Scenario: A suggestion beside a confirmed defect

- **WHEN** a user opens the runs tab of a suggestion and of a confirmed
  defect over the same data
- **THEN** both render the identical surface grammar (toggle, group
  headers, row columns, chips) with only the subject copy differing

### Requirement: Pattern edits re-triage existing results

Saving a defect pattern edit SHALL kick a re-triage pass that replays
the project's failed and broken results through the updated matcher:
unattached matches attach, occurrences the override now outranks move,
first-match stamps stay frozen (the snapshot law), and unaffected
results are no-ops. A save arriving while a pass runs SHALL mark it
dirty and trigger a full rescan; the pass exposes progress and supports
a manual re-run.

#### Scenario: A pattern change moves an occurrence

- **WHEN** an edited pattern now matches a failure that belonged to
  another defect with lower rank
- **THEN** the occurrence moves to the edited defect, both sides'
  counters recompute, and the original first-match stamps are unchanged
