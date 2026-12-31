## ADDED Requirements

### Requirement: Space opens a focused run in every form of the list

In Test runs, Space without Ctrl, Alt, Meta or Shift on a run's focused link SHALL open that run, as
Enter does, in the flat table, in the grouped table and in the narrow rows, and SHALL NOT scroll the
page. In the wide grouped table the address SHALL be the link's own, `?show=hidden` of a hidden run
included, and Enter SHALL stay the browser's on the link. In every form a press with Ctrl, Meta or
Shift SHALL stay the browser's. Space on another control of the row SHALL stay that control's.

#### Scenario: A wide grouped run

- **WHEN** Test runs is grouped at 1440, the focus is on a run's link and the reader presses Space
- **THEN** the run opens at the link's address and the list has not scrolled (it scrolled 333 px and
  opened nothing); the walk's keys alone on that row red the cell

#### Scenario: A new tab

- **WHEN** the reader presses Ctrl+Enter on the same link
- **THEN** the run opens in a new tab, as before
