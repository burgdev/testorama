# test-strategy Specification (delta)

## MODIFIED Requirements

### Requirement: A cell restores what it stubs

A test that stubs a global SHALL restore the stub inside the cell that
made it: a viewport stub lives inside its cell, and no stub of a shared
object (a spied getter on `document`, the clock, a method on an
element) SHALL outlive its own cell into the later cells of its file,
on a green or on a red; a file's run SHALL leave no stubbed global
behind it.
A mounted wrapper is owed the same: no wrapper a cell mounts that
bears a layer owner (a dialog, a popover, a sheet) SHALL outlive its
own cell, its registered cleanups run, with a layer open or closing.
A close in flight holds an exit timer that only the unmount clears,
and fired past the environment it throws where no cell can name it; so
a spec unmounts every wrapper it mounts in an afterEach, that hook
asserts the layer stack is empty once it has, and a leaked layer,
named, is drained: a leak reds at its own cell alone, never the cells
after it (fix-test-mechanics-batch-2, the dialog exit-timer leaker). Toast auto-dismissal timers carry the same obligation: a toast
pushed on real timers arms a dismissal timeout in `useToastStore`
that `wrapper.unmount()` does not cancel (Pinia's `install` does
not dispose stores on app unmount); when that timer fires in a later
cell, Pinia's action wrapper calls `setActivePinia` with the dead
cell's Pinia and hijacks the global active Pinia. Every new or
converted spec whose cells mount views pushing toasts on real timers
SHALL drain each cell's Pinia toast timers through `drainToasts` in
`afterEach` (after unmounting wrappers and before restoring real
timers) so no dismissal timer outlives its cell; the nineteen
pre-existing sibling mounted-view specs carrying bare
`useToastStore()` calls are ledgered as returned candidates, not
swept here (`fix-defects-inert-keys-toast`,
`web/tests/defectsWorkflows.spec.ts` and
`web/tests/helpers/stableFact.ts`).
 Where a cell's body cannot be trusted to restore (a red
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

#### Scenario: A wrapper outlives its cell with a close in flight
- **WHEN** a cell confirms a dialog's ask (its exit fade begins), ends
  without unmounting the wrapper, and the file's afterEach wipes the
  body alone
- **THEN** the hook that unmounts the spec's wrappers finds a layer
  still on the stack and reds at that cell, naming it, and drains the
  layer so the cells after it are judged on their own; a wrapper the
  cell already unmounted, by its own hand or by a cleanup it
  registered, is no leak; the mutant that leaves one wrapper untracked
  reds at that cell alone, in every file order

#### Scenario: A toast dismissal timer outlives its cell
- **WHEN** an earlier cell in a new or converted mounted-view spec
  pushes toasts on real timers (such as a short plain toast
  alongside a longer actionable toast) and its body ends without
  dismissing them
- **THEN** draining each of the cell's Pinias through `drainToasts`
  in `afterEach` (after wrapper unmount and before restoring real
  timers) cancels every pending dismissal timeout so later cells
  never suffer an active-Pinia hijack, while the mutant that omits
  draining (or clears `toasts` without cancelling timers) reds
  deterministically
