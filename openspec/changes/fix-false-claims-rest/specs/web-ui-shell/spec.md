## ADDED Requirements

### Requirement: Every press on a run opens its link's address

In Test runs, every press that opens a run SHALL open the address that run's link carries: Enter and
Space on the link, a press on the row, and Enter or a press on a card, in the flat table, the grouped
table, the narrow rows and the cards, wherever that press opens a run. The address of a hidden run
SHALL carry `?show=hidden`. The address of a run that is not hidden SHALL carry no `show`, also where
the list itself is shown under `?show=hidden`.

#### Scenario: A hidden run from the flat list

- **WHEN** a maintainer lists hidden runs at 1440, 820 and 390 and opens a hidden one by Enter, by
  Space and by a press on its row
- **THEN** each ends at the link's address with `?show=hidden` and the report's header names the run;
  a push without the query reads "Test run not found" and reds the cell

#### Scenario: A hidden run from a group and from a card

- **WHEN** the same run is opened from the grouped list's narrow rows and from its card
- **THEN** each ends at the same address

#### Scenario: A run that is not hidden, in the same list

- **WHEN** a run that is not hidden is opened from a list under `?show=hidden`
- **THEN** its address carries no `show`; the page's own flag pushed reds the cell
