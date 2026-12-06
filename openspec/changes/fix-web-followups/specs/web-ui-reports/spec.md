## MODIFIED Requirements

### Requirement: The report's selection back law

Opening a test result SHALL push, from every open path (tree row,
search hit, a defect's test row in the Defects tab), a browser history
entry that carries the `#<resultId>` hash; browser Back from an open
test detail SHALL deselect and return to the report's overview inside
the report (never navigate away from it), and browser Forward SHALL
re-open the detail. Rapid stepping between results (prev/next buttons
and the arrow keys) SHALL replace the current selection entry instead
of adding entries, so a walk of any length leaves Back landing on the
unselected report. Dismissing the selection (the `(< back)` button,
Overview, the close affordance) SHALL replace — a dismissal is not a
navigation.

Below the wide tier, a test result opened while the run-summary sheet
is open (`#summary`, the Overview button's destination) SHALL keep its
selection and SHALL add exactly one history entry: the selection's own
push, whose canonical hash drops the summary segment. No further
navigation SHALL be issued on the selection's behalf from the
selection's state (a write decided before the route has moved reads
the previous hash and supersedes the push). Browser Back from that
detail SHALL return to the run-summary sheet on its own `#summary`
entry, a second Back SHALL land on the bare report, and no two
adjacent history entries SHALL carry the same report URL. A route
hash that carries both a result id and the summary segment (a
hand-made link; no write of the report produces it) SHALL settle, by
a replace, on the selection's canonical hash.

#### Scenario: Back from a test detail returns to the overview

- **WHEN** a test is opened from the tree and browser Back is pressed
- **THEN** the report stays on screen with the selection cleared (the
  overview pane) and the URL hash empty

#### Scenario: Forward re-opens the detail

- **WHEN** Back has returned to the overview from an opened detail and
  browser Forward is pressed
- **THEN** the same result is selected again (the hash watcher's
  deep-link law)

#### Scenario: Stepping never piles entries

- **WHEN** a test is opened and the next/next stepping is used twice
  before browser Back is pressed
- **THEN** Back lands on the unselected report overview, not on an
  intermediate stepped selection

#### Scenario: A defect's test row is its own entry

- **WHEN** a test is opened from the Defects tab's test list and
  browser Back is pressed
- **THEN** Back returns to the defect's test list inside the report,
  never out of the report

#### Scenario: A selection under the run-summary sheet keeps the selection

- **WHEN** below the wide tier the run-summary sheet is open on
  `#summary` and a leaf of the tree is picked
- **THEN** the route settles on `#<resultId>`, the sheet shows that
  test's detail, and the selection stands (no replace follows the
  push)

#### Scenario: Back from a detail under the sheet reopens the overview sheet

- **WHEN** a test was picked under the run-summary sheet and browser
  Back is pressed once, then once more
- **THEN** the first Back shows `#summary` with the sheet labelled
  "Run overview", and the second shows the empty hash with the sheet
  closed; each Back moves

#### Scenario: A hand-made link carrying both settles on the selection

- **WHEN** the report is opened on a hand-made `#<resultId>&summary`
  link
- **THEN** the route settles on `#<resultId>` by a replace (the
  history's length unchanged by the fold) and the sheet shows that
  test's detail

## ADDED Requirements

### Requirement: The Defects tab's empty state speaks of this test run

The report's Defects tab SHALL carry, when it is empty with no chip,
search, structured filter, category or override active, a copy that
is true of THIS test run, given by the report (the registry lane's
host): "No defects in this test run" as the title, with the hint
"Nothing failed in this test run." when nothing in the run failed or
broke (the run's counters decide; no defects request is made), and
"None of its failures is linked to a defect." when the run has
failures and the tab's rows (that run's defect rows and its open
suggestions) are empty. Under a
chip, a search, a filter, a category or the override toggle the tab
SHALL keep the registry's own filtered-miss copy. The tab's footer
link to Defects SHALL stay the act the empty state points to.

#### Scenario: A clean test run

- **WHEN** a finished test run with no failed and no broken result
  renders its Defects tab
- **THEN** the empty state reads "No defects in this test run" and
  "Nothing failed in this test run.", and no defects request was made

#### Scenario: Failures, none linked to a defect

- **WHEN** a test run with failures renders its Defects tab and the
  run's defect rows and open suggestions are both empty
- **THEN** the empty state reads "No defects in this test run" and
  "None of its failures is linked to a defect."

#### Scenario: A filter or a search keeps the registry's miss copy

- **WHEN** the Defects tab carries a search or a filter that matches
  no row
- **THEN** the empty state is the registry's own filtered miss ("No
  matching rows"), never the run's copy

#### Scenario: The Defects page keeps the registry's copy

- **WHEN** the Defects page renders an empty registry with nothing
  active
- **THEN** its empty state reads "No defects yet", unchanged
