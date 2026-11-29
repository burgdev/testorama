# test-strategy Specification (delta)

## ADDED Requirements

### Requirement: A bulk quarantine is a dated, owned list that only shrinks

A bulk quarantine (one owner for a suite's reds) SHALL be bounded four
ways. When a suite carries more reds than one change can disposition
one by one, each red may take the quarantine disposition (an in-file
expected-failure annotation that runs the test, with a reason and an
owner) under ONE owner, the change that will sweep them, and then:
the list of the quarantined tests SHALL be printed in the change's
proposal (file and title, each with its first error line), dated by
the run that read it, and only tests on that list SHALL carry that
owner; no new entry SHALL join the list (a red found later gets its
own disposition by its cause); the count SHALL only fall, since the
form lifts itself the day the test passes; and the owner change SHALL
NOT archive while one annotation under that owner remains. The suite's
verdict SHALL be read honestly: its failed count at zero, its
unhandled-error count at zero or with every error in the change's
table of unhandled errors under its disposition; exit zero SHALL be
reached only on an unhandled-error count of zero, and a clause owed on
the suite's green SHALL be discharged only on exit zero. The cost
SHALL be recorded in the change: an expected failure also passes on a
new failure mode, so every Reason line SHALL carry the error the
quarantine was placed for, and the sweep SHALL compare before it
lifts.

#### Scenario: The list is read at HEAD
- **WHEN** the change runs the whole slice at HEAD before it annotates
- **THEN** a listed test red there is annotated, a listed test that
  passes there is not (it lifted before the quarantine, and the list
  says so), and a red at HEAD that is not in the list gets its own
  disposition by its cause, never this owner

#### Scenario: An annotation joins the set
- **WHEN** a test of the list receives `it.fails` with the marker
- **THEN** the comment block directly above it holds QUARANTINE, a
  `Reason:` line with the test's first error line and its cluster, and
  `Owner: fix-web-red-set`; the test's body is unchanged (save the
  teardown edit of the error scenario below, and a declaration written
  as one `each` over listed tests, which becomes one expected-failure
  declaration per test with its statements unchanged); and
  `scripts/check-quarantine.sh` counts it

#### Scenario: A new red is found while the set stands
- **WHEN** a test outside the list is red at a landing
- **THEN** it is fixed in the change that owns its cause or quarantined
  under that owner, and an annotation under `fix-web-red-set` on a test
  outside the list is a review finding

#### Scenario: The count rises
- **WHEN** a landing leaves more annotations under the owner than the
  list names
- **THEN** the review returns a fix verdict naming the file, and the
  landing does not stand

#### Scenario: A quarantined test starts passing
- **WHEN** a fix lands behind a quarantined test and the test passes
- **THEN** the slice fails naming the unexpected pass, the change that
  landed the fix deletes the annotation and lowers the count in its
  record, and the count never rises again

#### Scenario: The owner change asks to archive
- **WHEN** `fix-web-red-set` has tasks left and an annotation under its
  owner remains
- **THEN** the archive is refused until the owner's grep over the spec
  tree reads zero, re-quarantines under a product owner counting as
  lifted here and as owed there

#### Scenario: A new failure mode hides behind an annotation
- **WHEN** a quarantined test fails for a reason other than its Reason
  line
- **THEN** the sweep, comparing the error it fixed with the recorded
  one, records a new finding routed with its evidence instead of
  lifting the annotation

#### Scenario: The slice's verdict after the quarantine
- **WHEN** every red of the list is annotated and the slice runs
- **THEN** the failed count reads 0; the unhandled-error count reads
  0, or every error is a row of the change's table of unhandled errors
  with its disposition; the exit code is 0 only on an unhandled-error
  count of 0, and a clause owed on the suite's green is discharged
  only on exit 0

#### Scenario: An error is ended at its test's teardown
- **WHEN** an unhandled error of the evidence run is attributable to a
  listed test (its latest test is a row of the list) and survives the
  annotation
- **THEN** the change ends the leak at that test's own teardown
  without touching its assertion, each edit against the error's row,
  and the after run's unhandled-error count falls by the number ended

#### Scenario: An error the change does not end
- **WHEN** an unhandled error originates in a test that is not on the
  list (a test that passes, or a file outside the list's files)
- **THEN** the change edits nothing for it, ledgers it to the sweep
  with its test and its line, and the slice's exit code stays 1 until
  the sweep ends it
