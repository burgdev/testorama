## ADDED Requirements

### Requirement: The result view reads no serious accessibility finding

What draws a test SHALL read no serious and no critical axe finding: a test
opened in the report, its external page and the test case page, on any tab, at
1440 and 390, in both themes. One finding stands outside this requirement: the
markdown editor's hidden file input has no accessible name (axe `label`,
critical), on the test case page's comment composer and description editor; it
is queued.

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

These cures SHALL move no pixel.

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
  report's back verb or the test case page, the markdown editor's hidden file
  input excepted
