# web-ui-reports Specification (delta)

## ADDED Requirements

### Requirement: The detail carries a test's fixtures where the Allure report does

The result document (`setup`, `teardown`) SHALL carry a result's set-up
and tear-down stages from its containers, and the composed detail's Set
up and Tear down groups and the vendored viewer's data SHALL render them:
each fixture node carrying its name, its status (an absent or
unrecognized status rendered unknown), its steps, its attachments as
children of the steps that own them, its own timing (no duration when it
has no stop), its statusDetails and, when it carries them, its `error`
(message and trace: the key the vendored viewer's fixture mapper reads,
the oracle's own node shape). A fixture's attachments SHALL surface
under their fixture alone: never folded into the Test body and never in
the document's top-level attachments array; the composed detail's
Attachments tab SHALL list them with the origin of their stage. The
shared-fixture census SHALL count container fixtures as it counts carrier
stages. The parity oracle SHALL be the committed Allure report over the
committed allure-pytest corpus, compared by the conformance test, its
remaining differences recorded.

#### Scenario: The composed detail of a container-fed test
- **WHEN** a test's container carries a before and an after, each with a
  step and an attachment
- **THEN** Set up and Tear down list the fixtures with their statuses,
  steps and attachment children, the fixture rows show their own
  durations, and a failed fixture opens its stage by the first-failure
  rule

#### Scenario: The vendored viewer's data
- **WHEN** the vendored mount's data/test-results file of that test is
  read
- **THEN** its setup and teardown arrays carry the same fixtures, with
  durations where the fixtures have stops

#### Scenario: Parity with the reference
- **WHEN** the committed corpus is ingested and its passed test's
  document is compared with the reference report's record
- **THEN** setup and teardown carry the same entries in the same order
  (two befores, three afters), the failed test's groups are empty on
  both sides, and the recorded differences are the node shape and the
  stop-less fixture's absent duration

#### Scenario: A fixture's attachment stays under its fixture
- **WHEN** a fixture's attachment is linked
- **THEN** it appears as the child of its step in its stage group and in
  the Attachments tab with its stage's origin, and neither in the Test
  body's fold nor in the top-level attachments array

#### Scenario: A late container refreshes the document
- **WHEN** the document of a result was fetched and its container lands
  afterwards
- **THEN** the next fetch carries the fixtures (the run's stamp moved with
  the container's rows)
