## MODIFIED Requirements

### Requirement: A letter after a Tab walk waits for the letters to be live

A journey SHALL wait for a filter bar that had the focus to rest before it
presses one of a list's letters, whether the focus left it by a Tab walk or
by a blur: the bar holds its editing state after the focus has left it, the
list's keymap yields while it does, and the press is dropped, not queued. The
wait is the shared helper (`filterAtRest`), never a sleep.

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
