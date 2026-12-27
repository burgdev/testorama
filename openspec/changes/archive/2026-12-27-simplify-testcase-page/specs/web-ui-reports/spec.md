# web-ui-reports, the delta of simplify-testcase-page

## ADDED Requirements

### Requirement: The test case page tells its history once
The Test runs tab of a test case SHALL hold one history: a section named "Runs"
with the count of the case's runs, headed by the last-runs strip and followed by
the list, newest first. No other chart, strip or list of the same runs SHALL
stand on the tab.

The list SHALL show one row per run: the run's latest attempt by the strip's own
rule, with its status, the run's name as a link to that test in the report, the
failure's first line, the duration and the age. The age of a row and of an opened
attempt SHALL carry that attempt's absolute date and time, as the hover title and
as hidden text that a screen reader reads after the age. A run with earlier attempts SHALL
carry the count toggle of the report's History ("×2"), closed by default, which
opens those attempts in place, each a link to itself.

The strip SHALL stand from two runs up. With one run the row alone says it.

With no run to show, the tab SHALL hold one empty state, "No runs to show" with
"Its runs were removed or are hidden. A new result brings the history back.", and
the header SHALL state no duration.

#### Scenario: A deep history with retries
- **WHEN** a case with 14 runs and 16 attempts is opened at 1440 and at 390
- **THEN** the tab has one "Runs" section with 14 rows, the strip above them, two
  rows with "×2", and no "Runs over time" and no "History"

#### Scenario: The attempts of a retried run
- **WHEN** the reader presses "×2" on a run that failed and then passed
- **THEN** the failed attempt opens under the row with its message and links to
  that attempt, and pressing again closes it

#### Scenario: A run keeps its date
- **WHEN** a row or an opened attempt is read, also for a run older than the
  strip's cells
- **THEN** its age holds the absolute date and time in its title and in its text

#### Scenario: One run
- **WHEN** a case with one run is opened
- **THEN** its row stands under "Runs" and there is no strip

#### Scenario: No run is left
- **WHEN** a case whose runs were removed or hidden is opened
- **THEN** one empty state says so, and the header holds no p50 and no p95

### Requirement: A test case has one run count
The count of a test case's runs SHALL be the number of runs, never of attempts,
and one number SHALL feed every place that shows it: the badge of the Test runs
tab and the badge of the Runs heading. The header's facts SHALL NOT repeat it.
Where the page has read every attempt of the history, it SHALL be the number of runs
read. Where it has not, it SHALL be the case's own count from the server, or the
number of runs read where that is larger or the case's own read failed.

Where the list holds fewer runs than the count, a line under it SHALL say so:
"The newest 80 of 240 runs."

#### Scenario: Retries do not raise the count
- **WHEN** a case has 14 runs and 16 attempts
- **THEN** both badges read 14, and the header's facts hold no count

#### Scenario: More runs than the page reads
- **WHEN** the case has 240 runs and the page read the attempts of the newest 80
- **THEN** both badges read 240 and the line under the list reads "The newest 80
  of 240 runs."

#### Scenario: Retention removed the older runs
- **WHEN** the case's own count still says 14 and its whole history is 3 runs
- **THEN** both badges read 3 and no line stands under the list

### Requirement: The test case page names the case at its first paint
The page SHALL ask for the case, its history and its mutes at the same time, and
SHALL draw its header when all three have answered. The header's title SHALL be
the case's name, else its full name, else the name of its newest result, else its
short id (`CASE-` and the last 7 characters). The last of the facts SHALL be the
case's full name, else its stable key, else (the read of the case failed) the full
name of its newest result. A full id SHALL NOT be shown as the
title or among the facts at any moment. Until then the page SHALL show no title, and
after a move to another case in place it SHALL NOT show the last case's name or
runs. A second read of the same case SHALL keep the page drawn. A failed read of the case or of the mutes
SHALL leave the history standing; the comment count SHALL hold nothing back.

#### Scenario: A slow line
- **WHEN** every read is held back by 300 ms
- **THEN** the first title drawn is the case's name, and the full id is never
  drawn

#### Scenario: From one case to another in place
- **WHEN** the reader follows a link to another case and its reads are held back
- **THEN** neither the first case's name nor its runs stand under the new address

#### Scenario: The case's own read fails
- **WHEN** the history answers and the read of the case fails
- **THEN** the title is the name of the newest result, the last fact is that
  result's full name (never the mute's reason) and the runs are listed

### Requirement: The latest failure's defects take one line when there are none
Where the latest failure has no defect, the section on the test case page SHALL
read "No defect linked yet." and nothing more, and the verb SHALL read "Attach a
defect", there and on the result's Defects tab, and so SHALL it read until the links
have answered or where their read failed, without the sentence. With one defect or
more the verb SHALL read "Attach another defect". The section's heading, the confirm that names
the run and the role that sees the verb SHALL be unchanged.

#### Scenario: No defect yet
- **WHEN** a case with a failing run and no defect link is opened by a reader who
  may triage
- **THEN** the heading names the run, the line reads "No defect linked yet." and
  the verb "Attach a defect"

#### Scenario: One defect
- **WHEN** a defect is attached
- **THEN** the verb reads "Attach another defect"

### Requirement: The test case page's runs answer a finger
On a coarse pointer each run link, attempt link, count toggle and attach verb SHALL
answer over at least 44 px of height, measured where the tap lands. A run's name
SHALL NOT be cut while its row's failure message has room to give.

#### Scenario: Taps at 390
- **WHEN** the page is swept with `elementFromPoint` at 390 with a coarse pointer
  and one run's attempts open
- **THEN** each run link, attempt link, count toggle and attach verb answers over
  44 px or more, and no two of them overlap

## MODIFIED Requirements

### Requirement: The test case page puts results before metadata
The test case page SHALL follow the detail's law: its first tab, Test runs,
SHALL lead with the case's results, told once: after the defects of the latest
failure, where there is one, stands one section, Runs. Its description and
promoted labels SHALL stand in a tab named Metadata, second in the strip, addressed as
`?tab=metadata`. Everything the description card does (edit, pin, reset to
latest) SHALL work there. The other tabs SHALL keep their order.

#### Scenario: The landing tab shows results first
- **WHEN** a test case with a description and runs is opened
- **THEN** Test runs is open, no description or label stands above the runs,
  and Metadata is the second tab

#### Scenario: The description is edited in its new place
- **WHEN** a reader with the permission edits the description on Metadata
- **THEN** the edit is saved and pinned as before, and the reader stays on
  Metadata

### Requirement: The result view reads no serious accessibility finding

What draws a test SHALL read no serious and no critical axe finding: a test
opened in the report, its external page and the test case page, on any tab, at
1440 and 390, in both themes.

The markdown editor's hidden file input SHALL be named "Attach files" and SHALL
stand outside the Tab order, at every mount that takes files; the visible Attach
button SHALL stay the one keyboard and pointer path to the file picker. An editor
that takes no files (the description's) SHALL hold no file input.

A control whose accessible name is not its own text SHALL hold the words it
shows in that name (WCAG 2.5.3, Label in Name):

- a last-runs cell's name SHALL start with the cell's label, followed by "this
  run" where the cell is the viewed run, and then say the run, the status, the
  time, the duration and the retries; its hover title SHALL be unchanged;
- a History row's count toggle SHALL be named from its shown count ("×2")
  followed by its sentence; its title and `aria-expanded` SHALL be unchanged;
- the report's back verb SHALL hold its shown word in its name: where the
  sentence of its title does not hold the word, the name SHALL be the word, a
  colon and the sentence; the title SHALL be unchanged.

The status mark of a History row, of an earlier attempt and of a Retries row
SHALL be an image named by the status word.

No control of the view SHALL stand inside another. On the Defects tab a
suggestion row's Confirm SHALL be a sibling of the row's button, next in the
focus order after it and before the expanded detail; pressing it SHALL NOT open
or close the row. Pointing at Confirm SHALL keep the row's hover fill and its
stepped text. The error item's head SHALL stay one button with no focusable
element inside it.

These names, roles and places SHALL move no pixel.

#### Scenario: A last-runs cell is found by what it shows

- **WHEN** the strip draws the viewed run and an earlier one
- **THEN** each cell's name starts with its label, the viewed run's with its
  label and "this run", and each name holds the status

#### Scenario: The count toggle is found by its count

- **WHEN** a History row holds two attempts of one run
- **THEN** its toggle's name starts with "×2" and reads "Show" when closed and
  "Hide" when open

#### Scenario: A status mark has a role that takes a name

- **WHEN** History with an open run, and Retries, are drawn
- **THEN** every status mark is an image named by its status, and axe reads no
  `aria-prohibited-attr`

#### Scenario: Confirm is not inside the row

- **WHEN** the Defects tab draws a pending suggestion
- **THEN** no focusable element stands inside the row's button, Confirm follows
  the row in the focus order, and pressing Confirm sends the confirm and leaves
  the row closed

#### Scenario: The back verb over a picked defect

- **WHEN** a test is open over a defect of the Defects tab, so the verb reads
  "Defects" and its title "Back to the defect details"
- **THEN** its name reads "Defects: Back to the defect details", and where the
  sentence holds the word ("Back to test runs") the name is the sentence

#### Scenario: The view under axe

- **WHEN** a failed test with a history, retries and a pending suggestion is read
  by axe on Results, History, Retries and Defects, and its external page and its
  test case page are read, at 1440 and 390, in both themes
- **THEN** no serious and no critical finding stands in the test's detail, the
  report's back verb or the test case page

#### Scenario: The composer under axe
- **WHEN** the Comments tab of a test case is read by axe with its composer
  drawn
- **THEN** no `label` finding stands, and Tab goes from Attach to the next
  visible control without a stop on the file input

#### Scenario: The description editor under axe
- **WHEN** the description editor is open on Metadata
- **THEN** no `label` finding stands and the editor holds no file input
