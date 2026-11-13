## ADDED Requirements

### Requirement: Parity capture proves selection

The parity screenshot chore SHALL prove, before capturing any
*-selected pair, that the intended test node is actually selected (the
detail pane rendered for it), and SHALL fail loudly when the selection
cannot be made — never capture a silently unselected pair.

Rationale: the recorded awesome-selected capture gap — the
best-effort text-click fallback can miss, weakening the pair evidence
without any signal.

#### Scenario: The awesome tree selection lands

- **WHEN** the chore selects a node in the vendored awesome report
- **THEN** the capture waits for the node's detail surface to render
  and only then screenshots

#### Scenario: The selection cannot be made

- **WHEN** the node row cannot be located or the detail pane does not
  render within the timeout
- **THEN** the chore fails with an error naming the view and node — no
  screenshot is written for that pair
