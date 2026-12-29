## ADDED Requirements

### Requirement: A letter after a Tab walk waits for the letters to be live

A journey SHALL wait for a filter bar it has Tabbed through to rest before
it presses one of a list's letters: the bar holds its editing state after
the focus has left it, the list's keymap yields while it does, and the press
is dropped, not queued.

#### Scenario: The Defects walk on a fast runner
- **WHEN** a J7 cell Tabs through the filter bar into the Defects list and
  its next letter is `j` or `x`, with tracing off
- **THEN** it waits until the bar has left its editing state, and the letter
  acts; without the wait, a letter that lands while the bar still holds that
  state is dropped and the cell reds
