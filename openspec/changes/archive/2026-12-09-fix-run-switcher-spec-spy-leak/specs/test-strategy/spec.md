# test-strategy Specification (delta)

## ADDED Requirements

### Requirement: A cell restores what it stubs

A test that stubs a global SHALL restore the stub inside the cell that
made it: a viewport stub lives inside its cell, and no stub of a shared
object (a spied getter on `document`, the clock, a method on an
element) SHALL outlive its own cell into the later cells of its file,
on a green or on a red; a file's run SHALL leave no stubbed global
behind it. Where a cell's body cannot be trusted to restore (a red
path, a timeout whose `finally` waits for the body to settle), the
hook that owns the stub's scope SHALL assert the stub is gone, so a
leaked stub reds at its own cell in every cell order.

#### Scenario: A stub outlives its cell
- **WHEN** a cell leaves a global stubbed and a later cell reads the
  stubbed value where the real one was due
- **THEN** the review returns a fix verdict naming the stub and its
  cell; the cell restores the stub in its own body, and the mutant
  that drops the restore reds in every cell order, at the leaking
  cell itself
