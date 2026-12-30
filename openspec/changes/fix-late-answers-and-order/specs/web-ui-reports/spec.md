## ADDED Requirements

### Requirement: The report's Defects tab states what its feeds read
The report's Defects tab SHALL state only what its two feeds (the run's
defect rows and its open suggestions) said for the run of the address.
The pager over an open defect or suggestion SHALL wait for both feeds:
until both feeds have landed or failed for this run its text SHALL be
empty with its place held, and its Previous and Next verbs SHALL take no
action. A failed feed SHALL never read as an empty tab: with no row landed
the tab shows the error state with Retry, which asks the feeds again; with
rows landed they stay, and one note under the list names the failure with
Retry. Rows read under a former search or filter SHALL NOT stay under a new
one whose read failed. A filter the server refuses is no failed feed: its
refusal stands in the filter bar and the tab stays up. The empty copy ("No
defects in this test run") SHALL stand only
when both feeds answered and the tab's rows are empty.

#### Scenario: The pager waits for the queue
- **WHEN** the run's defect rows have answered and its open suggestions
  are still being read
- **THEN** the pager shows no number and Next does nothing; when the
  queue answers the pager reads the whole list ("1 / 5" for one defect
  and four suggestions); the pager counting the half-read list reds the
  cell

#### Scenario: A feed fails with nothing landed
- **WHEN** the run's defect rows answer 500 and its open suggestions
  answer empty
- **THEN** the tab shows the error state with Retry and no "No defects in
  this test run"; Retry asks the feeds again and the rows land; the
  failed read drawn as the empty copy reds the cell

#### Scenario: A feed fails under landed rows
- **WHEN** the run's defect rows land one row and its open suggestions
  answer 500
- **THEN** the row stands with one note naming the failure and a Retry, no
  "none" sentence, and the pager reads the landed list ("1 / 1"); the note
  left out reds the cell, and a pager held empty under the failure reds it

### Requirement: The case page names a run's latest attempt by one rule
The case page SHALL pick a run's latest attempt by the start-time rule,
the rule its strip already uses: the attempt with the greatest start time,
ties by the greater sequence; the wire's order SHALL never decide it. The
header's status fallback, its title and identity fallbacks, and the defect
line's target (the case's newest failed or broken attempt by the same
rule, the newest testrun first) SHALL all follow it, so the header, the
defect line and the rows cannot disagree about a run.

#### Scenario: The wire answers the older attempt first
- **WHEN** a run's two attempts both failed (the older broke, the newer
  failed on an assertion, so their statuses differ), a defect sits on the
  newer one, and the history arrives with the older attempt first
- **THEN** the header's chip is the newer attempt's status, the defect
  line names the newer attempt's defect and its testrun, and its verb
  targets the newer attempt's result, never "No defect linked yet"; any
  of the readers taking the wire's first row reds the pin

#### Scenario: The case's own read failed
- **WHEN** the case's read fails and the history arrives with the older
  attempt first
- **THEN** the title and the identity fall back to the newer attempt's
  name; the first row taken reds the pin

## MODIFIED Requirements

### Requirement: Per-run history collapse

The History tab SHALL show at most one entry per testrun (the latest
attempt of the case in that run), with the retry count as a marker
and the current run's entry identified; per-attempt detail remains in
the Retries tab. The collapsed set is the default view, and each
run's earlier attempts SHALL be expandable in place (the attempt-count
marker toggles them).
The latest attempt of a run SHALL be one rule's, whatever order the rows
arrive in: the attempt with the greatest start time, ties by the greater
sequence (the start-time rule, the case page's strip's own). A run's
earlier attempts SHALL stand newest first by the same rule, and the
entry's representative SHALL feed every reader of the entry: its status,
its chips and the client filter's match.

#### Scenario: A retried case across two runs

- **WHEN** a case has 8 attempts in the current run and 3 in the
  prior run
- **THEN** the History tab lists 2 entries (one per run), each
  carrying its attempt count, and the tab badge reads the same count
  as the list

#### Scenario: The retries are sometimes of interest

- **WHEN** the viewer clicks a run entry's attempt-count marker
- **THEN** that run's earlier attempts expand inline under the entry
  (collapsed again by re-clicking the marker)

#### Scenario: The wire answers the older attempt first

- **WHEN** a run's two attempts arrive with the older first
- **THEN** the entry's status, chips and filter match are the newer
  attempt's, and the earlier attempt stands under the entry; the entry
  taking the first row reds the pin

### Requirement: The report's two panes state one run
The report's overview pane SHALL take the run's facts (the start time,
the duration, the totals, the environment and the executor)
from the same read of the test run as the left pane's head, so the two panes
never differ: not after a switch to another run, and not while a live run
moves. On a switch the overview, the left head and the report's other readers of the
run (the Meta tab, the milestone control, the actions menu's Keep forever and Hide
verbs, the live state, the external report's card, entry and links) SHALL never
show the previous run under the new run's address; until the new run is read
the overview shows its loading state, the left head's title is the new
run's short id with no verdict, no lifecycle word and no live dot, the Meta tab names
no property of the former run, and the actions menu offers no Keep forever, Hide or
Unhide verb. A
switch whose read fails shows the
error state, never the former run.
The trend SHALL be read again for the new run.

The report SHALL state one time for a run, named for what it is: "started" and
the run's start in both panes. A run without a start (no result carried a time)
SHALL read "created" and the time the server registered it in both panes, never
"started" and never "uploaded". Where that time differs from the start, the
overview's time SHALL carry it in its title ("created …"); it is not printed as
a second time.

#### Scenario: Start and upload differ
- **WHEN** a run started on Oct 21 is uploaded on Dec 3 and its report opens
- **THEN** both panes read "started" for Oct 21, the left head's date in its
  title, and no visible text names Dec 3; printing the upload time in the
  overview reds the cell

#### Scenario: A run without a start
- **WHEN** the report of a run with no results opens
- **THEN** both panes read "created" with the same time and neither says
  "started" or "uploaded"

#### Scenario: The switch to another run
- **WHEN** the overview of a failed run is open and the reader opens a passed
  run through a bar of the trend or through the run switcher
- **THEN** the overview's start time, duration and totals are the passed
  run's, as is the left head; reading the run only when the overview mounts
  reds the cell

#### Scenario: The new run's read is held
- **WHEN** the report of a failed run is open and the reader switches to
  another run whose read is held back
- **THEN** the left head's title is `RUN-` and the new run's last 7
  characters, no verdict, lifecycle word or live dot stands in the head, the Meta
  tab names no property of the former run, the actions menu offers no Keep forever,
  Hide or Unhide verb, no external report's card stands, and the overview
  shows its loading state; a reader taking the former run
  until the answer reds the cell

#### Scenario: A live run moves
- **WHEN** the report of a live run without results is open on its overview and
  a failed result arrives
- **THEN** without a reload the left head changes to "failed" and the
  overview's totals count the result
