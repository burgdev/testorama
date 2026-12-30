## MODIFIED Requirements

### Requirement: A letter after a Tab walk waits for the letters to be live

A journey SHALL wait for a filter bar it has Tabbed through to rest before
it presses one of a list's letters. The wait is the journey's own
discipline (the bar at rest is a stable fact: its overlay, its +N and its
class settle together), kept from fix-small-2026-12-29-list-keys-j7-world.
Since fix-registry-key-race it is no longer the product's need: the letters
are live the moment the focus leaves the bar (web-ui-defects, "The
registry's letters are live the moment the filter bar loses the focus").

#### Scenario: The Defects walk on a fast runner
- **WHEN** a J7 cell Tabs through the filter bar into the Defects list and
  its next letter is `j` or `x`, with tracing off
- **THEN** it waits until the bar has left its editing state, and the letter
  acts
