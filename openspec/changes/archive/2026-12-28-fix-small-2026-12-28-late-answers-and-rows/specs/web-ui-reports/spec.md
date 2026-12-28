## ADDED Requirements

### Requirement: A History row holds its words
Nothing in a row of the report's History tab SHALL stand past the row's right
edge: defect chips that do not fit on one line SHALL wrap inside the row. The
row's run label, "this testrun" or the testrun's name, SHALL never be squeezed
so that its words stack letter by letter: a row with defect chips that is too
narrow for one line SHALL move its later items to the next, and a long run name
SHALL wrap beside the row's status icon, never on a line under it. Under a
coarse pointer every control of the row SHALL keep its 44 px.

#### Scenario: Three chips and the count on a phone
- **WHEN** a row carries four defects at 390 under a coarse pointer
- **THEN** nothing stands past the row's right edge; with the chips not wrapping
  the pin fails, and with no room between two chip lines the tap-floor pin fails

#### Scenario: The current run's row on a narrow pane
- **WHEN** that row is shown at 820 under a coarse pointer
- **THEN** "this testrun" is one line inside its own box; with the row not
  wrapping, or with the label's basis left at zero, the pin fails

#### Scenario: A run name longer than the pane
- **WHEN** a row with defect chips names a run longer than its pane at 820
- **THEN** the name wraps beside the status icon; with the label's width not
  bounded the pin fails
