## MODIFIED Requirements

### Requirement: A letter after a Tab walk waits for the letters to be live

A journey SHALL wait for a filter bar that had the focus to rest before it
presses one of a list's letters, whether the focus left it by a Tab walk or
by a blur: the wait is the journey's own discipline (the bar at rest is a
stable fact: its overlay, its +N and its class settle together), kept from
fix-small-2026-12-29-list-keys-j7-world. Since fix-registry-key-race it is
no longer the product's need: the letters are live the moment the focus
leaves the bar (web-ui-defects, "The registry's letters are live the moment
the filter bar loses the focus"). The wait is the shared helper
(`filterAtRest`), never a sleep.

#### Scenario: The Defects walk on a fast runner
- **WHEN** a J7 cell Tabs through the filter bar into the Defects list and
  its next letter is `j` or `x`, with tracing off
- **THEN** it waits until the bar has left its editing state, and the letter
  acts; without the wait, a letter that lands while the bar still holds that
  state is dropped and the cell reds

#### Scenario: A refused filter, then the letters
- **WHEN** a cell blurs the filter bar after a refused filter and presses `j`
  then `x` over the list the refusal has emptied
- **THEN** it waits until the bar has left its editing state first, so the
  letters are live and still select nothing because no row stands; without
  the wait the letters are dropped and the cell proves nothing
