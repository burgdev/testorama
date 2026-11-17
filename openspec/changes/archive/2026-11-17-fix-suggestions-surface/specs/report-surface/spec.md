## MODIFIED Requirements

### Requirement: The Defects tab is the run-scoped triage master-detail

The Defects tab's left plane SHALL carry the defects-context
structured filter (status/category/testcase/testrun) scoped
`testrun==<this run>`, this run's defect rows, and BOTH suggestion
lanes: the merge-candidate **suggestions** into this run's defects (the
registry's queue feed, defectId-scoped) and THIS RUN'S PENDING
suggestions (the open fingerprint suggestions whose failures occurred in
this run — the registry's "suggested" state, scoped to the run: a run
with zero confirmed defects still lists them); selecting a defect SHALL
show all tests with that defect in THIS run in the right plane (the
defect's occurrences, joined with the loaded results), where a test
click opens the report's own detail under the #rid push law. Each
defect row keeps an open-the-defect-page affordance, and each pending
suggestion row keeps an open-the-suggestion's-surface affordance (the
registry deep link) plus the confirm tier law: a T0 row (single
occurrence, no merge candidate) confirms in place — the defect is
created, its failures attach, and the tab's rows update live; a tiered
row routes to the registry detail where the consequence strip lives.

The tab's copy SHALL answer the confirmed-vs-pending vocabulary
honestly: defects are confirmed entities, and a failing run's
unconfirmed failures pend as suggestions until a human confirms them.

#### Scenario: Selecting a defect shows its tests

- **WHEN** a defect is selected on the Defects tab and the run carries
  three of its occurrences
- **THEN** the right plane lists those three tests by name and
  clicking one opens its detail (the URL gains its #rid hash)

#### Scenario: The suggestions ride the tab

- **WHEN** the registry queue carries a merge candidate whose
  defectId is one of this run's defects
- **THEN** the Defects tab lists it under the defects, marked as a
  suggestion with its occurrence count

#### Scenario: A failing run with zero confirmed defects lists its pending suggestions

- **WHEN** a run fails and none of its failures matched a confirmed
  defect (every failure fell to the fingerprint-miss tier)
- **THEN** the Defects tab lists the run's pending fingerprint
  suggestions with their per-run occurrence counts — never an empty
  tab over pending triage
- **AND** each row links to the suggestion's own surface (the
  registry's ?s= detail)

#### Scenario: The T0 confirm fires from the run's tab

- **WHEN** a pending suggestion with one occurrence and no merge
  candidate is confirmed on the Defects tab
- **THEN** the defect is created, its failure attaches, and the tab's
  confirmed-defect rows and pending rows update live (no manual
  reload)

#### Scenario: A tiered suggestion routes to the strip

- **WHEN** a pending suggestion is a merge candidate or carries more
  than one occurrence
- **THEN** its confirm verb routes to the registry detail where the
  consequence strip states the merge/attach consequence before it
  fires (one strip implementation, never two)
