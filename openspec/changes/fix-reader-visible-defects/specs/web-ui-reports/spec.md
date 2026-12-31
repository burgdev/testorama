## ADDED Requirements

### Requirement: A report tree with no row says so in the reader's words

Where the root of the report tree answers with no row, the tree SHALL show no row of an earlier
answer and one note: under a filter, "No results match: clear a filter or the search.", the flat
list's own words; with no filter, "No results in this test run." The note SHALL speak of the read that answered: while a read under another filter is out, it keeps the words of the standing answer. No text of the server's error
SHALL stand for it. An empty answer under a filter, brought by the filter's change or by a live wave, SHALL
NOT close the groups the reader has open: when a later filter lists them again they SHALL stand open
with their rows re-read. Over a tree with no row no level button SHALL read as open, and a press on one SHALL forget no group the reader has opened. A live wave that answers with rows SHALL prune the open groups as before. A
root whose read FAILED SHALL keep its alert, and no note SHALL stand beside it.

#### Scenario: Flaky on a clean run

- **WHEN** the reader opens a group of a run of 8 passed results and presses Flaky, at 1440 and
  at 390
- **THEN** the tree shows no row and the note "No results match: clear a filter or the search.",
  no alert stands and no request of the page answers 400 or more; the earlier rows kept red the cell

#### Scenario: The way back

- **WHEN** the reader then takes Flaky off
- **THEN** the 8 results return and the group the reader opened stands open; the open set pruned by
  the empty answer reds the cell

#### Scenario: A wave while the filter matches nothing

- **WHEN** a live wave re-reads the tree while Flaky matches nothing, and the reader then takes Flaky off
- **THEN** the group the reader opened stands open; the skip kept to the filter's change alone reds the test

#### Scenario: A run with no result

- **WHEN** the reader opens the Tests tab of a run with no result, with no filter (such a run arrives on Meta)
- **THEN** the tree reads "No results in this test run." and shows no alert
