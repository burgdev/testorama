# ui-shell Specification

## ADDED Requirements

### Requirement: Spaces loads commit monotonically

The spaces management section's load flow SHALL guard its state commit
with a monotonic sequence: only the latest in-flight load may write
list state, loading flags, or error state.

#### Scenario: A stale load resolves after a newer one

- **WHEN** an older load's feed resolves after a mutation-triggered
  load has already committed fresher state
- **THEN** the stale response is dropped — its spaces never appear and
  it cannot clear or set loading/error state owned by the newer load

### Requirement: A failed members fetch surfaces honestly

WHEN a space's detail fetch fails, the section SHALL show a per-row
"Members did not load." line and SHALL NOT render the no-members copy
under a nonzero project count; the rest of the table SHALL still load.

#### Scenario: One space's detail read fails

- **WHEN** the list feed succeeds but one space's detail request fails
- **THEN** that row keeps its project count and says the members did
  not load, while every other row renders its members normally

### Requirement: The last-runs strip counts the true history

The strip's count line SHALL name the true collapsed run total: the
"N of M runs" form whenever the pane or limit clips a deeper history,
and the "N runs so far" form ONLY when the entire history is thinner
than the strip's limit. The "Last N runs" heading keeps its fitted-N
meaning.

#### Scenario: A deep history under a small pane

- **WHEN** the history holds 12 runs and the pane fits 4 cells
- **THEN** the count line reads "4 of 12 runs" — never "4 runs so far"

#### Scenario: A young history

- **WHEN** the whole history holds fewer runs than the limit
- **THEN** the count line keeps the "N runs so far" form

### Requirement: The last-runs labels disambiguate at compact

The strip's cell labels SHALL drop the day on same-day neighbours (the
day rides only the day-change cell or a window's unshared edge), and no
two visible labels SHALL read identical — two runs inside one minute
disambiguate by the run-identity tail.

#### Scenario: Several runs share a day inside a multi-day window

- **WHEN** consecutive cells run on the same day
- **THEN** only the day-change cell carries the day; the same-day
  cells keep the short time-only form, so a 76px cell never truncates
  the minutes away into identical labels

#### Scenario: Two runs inside one minute

- **WHEN** two visible cells share the same formatted label
- **THEN** the later cell prefixes its run identity (e.g. "#N ·"),
  keeping every visible label distinct
