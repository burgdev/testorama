# test-strategy Specification (delta)

## MODIFIED Requirements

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
lifts. THE OWNER CHANGE'S CLOSEOUT: the sweep SHALL give every
annotation under the owner exactly one of three ends: FIXED (the spec
brought to the product's truth with the source line cited, or the
product fixed in the zone that owns it; the annotation deleted in the
same commit; the fix proven by a mutant that turns the test red at its
line), DELETED (only with the ruling that retired the assertion,
cited), or RE-QUARANTINED as a product red under the owner of the
product fault (the Owner line re-pointed, the evidence carried;
counted as lifted here and owed there). The sweep SHALL be ordered by
cause and by the zones of the UI change in flight, so that no spec
file has two owners at a time: a spec whose fix needs a product edit
in a zone SHALL go to that zone's lane, and the sweep's own lanes SHALL
take the cross-cutting causes and the files no zone owns, landing
before the zone lanes open on them. The owner change SHALL archive
only when the owner's count over the spec tree reads zero and the
whole suite, run in one reading of a pristine copy, exits zero with
no unhandled error; on that day the clause owed on the suite's green
SHALL be recorded as discharged, on the tasks that carried it, with
the landing sha. The owner of a re-quarantined row SHALL be an open
lane (the request routed to it under the UI change's rule, the row
lifted in its landing with its mutant) or an entry the ledger opens,
never a lane that has landed; that owner's change SHALL read the count
under its own owner at its closeout, zero or ledgered. The share of
product reds SHALL be counted at every landing: the count SHALL be of
every row whose end found the product wrong (FIXED as a product fault
in a zone and RE-QUARANTINED together), running across the landings;
at 40 the master is warned, and at 73 (about thirty percent of the
list) the fix lanes SHALL be routed to product zones instead, the order
with the UI lanes SHALL be re-planned, and the owner change SHALL be
blocked with the advice's words until the re-plan lands.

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

#### Scenario: The sweep lifts a stale spec
- **WHEN** a quarantined test fails on a selector, a name, a key or a
  route the product moved
- **THEN** the spec is rewritten to the product's current truth with
  the source line that holds it cited, the annotation is deleted in
  the same commit, and the mutant (the product line reverted in a
  scratch copy) turns the test red at its line, recorded before the
  copy is discarded

#### Scenario: The sweep finds a product fault in a zone
- **WHEN** a quarantined test is right and the product is wrong in a
  file a UI lane of the change in flight owns
- **THEN** that lane fixes the product and lifts the spec together
  under its own task, by this change's requirement: the fix restores a
  behaviour an existing spec already pins, so it changes no requirement
  a `web-ui-*` spec states and needs no delta; the row's record is this
  change's, the lane's landing record names the edit, and the mutant is
  the product fix reverted. A fix that would change a stated requirement,
  or that no open lane can take, is a product red under its owner
  change, which owes its own spec

#### Scenario: The sweep finds a product fault no lane can fix
- **WHEN** a quarantined test is right, the product is wrong, and no
  open lane owns the fault (a file outside every zone, a ruling
  needed, or the zone's lane retired)
- **THEN** the annotation stays with its Owner line re-pointed to the
  change that owns the fault (opened in the ledger with the row, the
  error and the product line at fault), its Reason line updated, and
  the row counts as lifted here and as owed there

#### Scenario: The sweep meets a spec of a retired feature
- **WHEN** a quarantined test pins a behaviour a ruling retired
- **THEN** the test is deleted with the change and the ruling cited,
  and a delete without its ruling is a review finding

#### Scenario: A flake lifts itself
- **WHEN** a listed test passes in some readings of identical code and
  fails in others (a toast read at an instant, a count read after a
  fixed sleep)
- **THEN** its pass does not end it: the spec is converted to wait on
  a stable fact through the shared helper, and the conversion is
  proven by the mutant that removes the fact's publication and by the
  second that proves the wait (the test-harness requirement)

#### Scenario: The sweep's lanes and the UI lanes share a file
- **WHEN** a sweep lane must edit a spec file a UI lane's zone owns
  (a cross-cutting cause, an error outside the list)
- **THEN** the sweep lane lands first, by the named lines only, and
  releases the file; the zone lane reads the sweep's record before it
  opens on the file, and two open lanes never share the file

#### Scenario: The product-red share passes the trigger
- **WHEN** the running count of product reds (every row whose end
  found the product wrong, both ends together) passes about thirty
  percent of the list at a landing
- **THEN** the fix lanes are routed to product zones, the order with
  the UI lanes is re-planned, and the owner change is blocked with the
  advice's words until the re-plan lands

#### Scenario: The owner change closes out
- **WHEN** the owner's grep over `web/tests` reads zero and the whole
  slice runs on a pristine copy
- **THEN** the checker reads only the other owners' quarantines, the
  run reads `Tests 0 failed` and `Errors 0 errors` and exits 0, the
  clause owed on the suite's green is recorded as discharged on the
  tasks that carried it with the landing sha, every re-quarantined row
  is named in the record with its owner (an open lane, or a ledger
  entry; never a lane that has landed), and the change archives
