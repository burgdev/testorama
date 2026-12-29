## ADDED Requirements

### Requirement: A letter after a Tab walk waits for the letters to be live

A journey SHALL wait for a filter bar it has Tabbed through to rest before
it presses one of a list's letters: the bar holds its editing state after
the focus has left it, the list's keymap yields while it does, and the press
is dropped, not queued.

#### Scenario: The Defects walk on a fast runner
- **WHEN** the J7 cells press `j` or `x` straight after the Tab walk, with
  tracing off
- **THEN** they pass; with the wait removed they red
