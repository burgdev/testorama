## ADDED Requirements

### Requirement: The Test runs tab follows its pane

`RunsSurface` SHALL be a size container, and its layout SHALL change where its pane is 767 px
or less wide, with a mouse as with a finger: the tool line wraps (the grouping switch, then
the two verbs, the summary at the right); a row puts compare, the caret and the status
first, then the test's name, whole, on as many lines as it needs, and under it, inside the
same link, the message, "changed" and the match chip, with the retry count over the duration
at the right and, under By test name, the branch and the properties on a last line; a run's
head puts the caret, the id, the title, the count and the time first, then the branch, then
the properties (under By test name the name takes the first line whole and the count stands
under it); the head SHALL NOT be sticky there. No test name and no run title in a row SHALL
be cut, and no line of the tab SHALL be wider than its pane. Above 767 px the tab SHALL keep
today's layout and its sticky head. The split strip's cross, the confidence link and the
driving defect's link SHALL meet the floor on a coarse pointer as the design-system
requirement says.

#### Scenario: The tab in a narrow pane

- **WHEN** the defect's Test runs tab renders in a pane of 326 px (390), 394 (1024), 550
  (1180) or 732 (1366, with a mouse), grouped by run and by test name, with retries and
  properties on the wire
- **THEN** no test name and no run title is cut, no line of the tab is wider than its pane,
  the head is not sticky, and with a mouse the layout is the same; on the tip the test's
  name had 0 px on two rows of three at 390 and at 1024, the tool line was 571 px wide in
  326, and the head stood 181 px tall at 320 over its own rows

#### Scenario: The tab in a wide pane

- **WHEN** the same tab renders in a pane of 784 px (1440), with touch on and with a mouse
- **THEN** each row is on one line and the head sticks, as at the tip; the layout keyed on
  the window instead of the pane reds the cell at 1024

#### Scenario: The three controls of the page under a finger

- **WHEN** the defect page renders at 390 and 820 with touch on after a real hand-off from
  the compare view, a suggestion with a confidence, and a mute driven by a defect
- **THEN** the split strip's cross answers 44 wide with 22 px between its lines, the
  confidence link 44 tall, on one line or two, and the driving defect's link 44 tall; on the
  tip they answered 16 by 16, 22 (at 820) and 20 tall

### Requirement: The wide defect pages answer a finger

From 1024 up, under `@media (pointer: coarse)`, the defect page and its list SHALL meet the
floor on every control: the head's way back, its compare caret (44 wide), Change state and
its rename pencil; the compare picker's cross and dots (44 wide, the dots wrapping with 22 px
between their lines), its three verbs and All occurrences; the right bar's icons (44 wide,
the bar 46 tall), on the report and on Test cases too; the Overview's test link and the
list's Show the table; and the list's head (its heads that sort, its select-all 44 wide) and
its rows in the table form (the checkbox 44 wide, the title banded, Confirm and Demute
banded), as the design-system requirement on the wide tables says. The list's keyboard help
SHALL NOT be drawn under a coarse pointer, while `?` SHALL still open it from a keyboard.
With a fine pointer every box and baseline SHALL stay as today.

#### Scenario: The defect page at 1024 with touch

- **WHEN** the defect page renders at 1024, 1180 and 1440 with touch on, its Overview tab,
  the compare picker open by `Shift+C`, the split view and the list in its table form, the
  rail expanded and collapsed
- **THEN** every control's hit area spans at least 44 px tall (44 wide where it is
  icon-only), no point of a control's paint answers another (the rename pencil's among
  them, with the rail collapsed), the list's head shows no keyboard help and `?` opens it,
  and at 1440 with a mouse no box differs; on the tip the picker's cross was 24 by 24, its
  dots 22, the right bar's icons 30 and 42 tall, and the select-all 20 by 19
