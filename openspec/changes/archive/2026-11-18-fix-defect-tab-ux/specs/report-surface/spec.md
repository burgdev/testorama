# report-surface Specification

## MODIFIED Requirements

### Requirement: The Defects tab is the run-scoped triage master-detail

The Defects tab's left plane SHALL carry the defects-context
structured filter (status/category/testcase/testrun) scoped
`testrun==<this run>`, a defect PICKER (a combobox listing this run's
defects; each option keeps an open-the-defect-page affordance) and,
below it, the picked defect's tests in THIS run (the occurrence walk
joined with the loaded results), plus the merge-candidate suggestions
into this run's defects. Clicking a test SHALL open the report's own
detail in the RIGHT plane under the #rid push law; the master-detail
shall never be covered (switching defects always switches the test
list, no close-first trap). When no test is open the right plane
shows the run overview. When the defects feed lands with no defect
picked, the first defect SHALL be picked (view state); a picked
defect that leaves the list (filter, live settle) hands the pick to
the first remaining defect, or clears it honestly when none remain.

#### Scenario: The picker drives the test list

- **WHEN** the viewer picks a defect from the picker and the run
  carries three of its occurrences
- **THEN** the picker names the defect and the left plane lists those
  three tests by name; the right plane shows the run overview

#### Scenario: A test opens right, the list stays

- **WHEN** a test of the picked defect is clicked
- **THEN** its detail opens in the right plane (the URL gains its
  #rid hash) while the left plane still lists the defect's tests,
  the open test's row marked selected

#### Scenario: Switching defects never requires closing first

- **WHEN** a test is open and the viewer picks another defect in the
  picker
- **THEN** the left plane's test list switches to the new defect's
  tests immediately (no dialog, no close gesture needed)

#### Scenario: The open test survives only as a member

- **WHEN** a test is open and the viewer switches to a defect whose
  tests (its occurrence walk in this run) do not include the open
  test
- **THEN** the selection is cleared honestly (a dismissal: the hash
  is replaced away, no history entry), and the right plane returns
  to the run overview

#### Scenario: The suggestions ride the tab

- **WHEN** the registry queue carries a merge candidate whose
  defectId is one of this run's defects
- **THEN** the Defects tab lists it below the test list, marked as a
  suggestion with its occurrence count

## ADDED Requirements

### Requirement: The report surfaces show shape-matched loading skeletons

Every report fetch that can blank-pause SHALL render a shape-matched
skeleton (quiet rows on the pane surface, opacity shimmer, static
under reduced motion, never a spinner-only pause): the Defects tab's
defects feed and occurrence walk, the tests tree's and flat list's
first load, the Meta tab while the run detail is in flight, the
Attachments tab while the globals envelope is in flight, and the test
detail's document fetch. A skeleton shows only while its surface is
empty (a refresh or live settle never blanks loaded rows).

#### Scenario: The defects feed skeleton

- **WHEN** the Defects tab opens and the defects feed has not landed
- **THEN** the picker and the test list area render skeleton rows,
  and the feed's landing replaces them with the picker's options

#### Scenario: The occurrence walk skeleton

- **WHEN** a defect is picked and its occurrence walk is in flight
- **THEN** the test list area renders test-row-shaped skeletons until
  the walk lands

#### Scenario: The document fetch skeleton

- **WHEN** a test is opened and its document is in flight
- **THEN** the right pane renders a detail-shaped skeleton (heading,
  status chips, section blocks) until the document lands
