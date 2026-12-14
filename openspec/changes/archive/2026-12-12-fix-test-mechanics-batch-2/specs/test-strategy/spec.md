# test-strategy Specification (delta)

## MODIFIED Requirements

### Requirement: The tiers and what each may depend on

The strategy SHALL name the test tiers (unit, integration, web unit,
journey, visual, on demand) and, for each, what a test in it may depend
on, what it SHALL NOT depend on, and its shape. The shape of a web
unit pin that reads a style block SHALL bind what it asserts to the
rule that holds it (the selector, the media prelude when the rule
stands under one, and the declaration in that rule's body, read by a
parse of the rules), never to a window of characters measured from
another rule: a window pins the length of whatever stands between the
two, a comment included. The same law binds a regular expression over
the file's text, a window by another name: it matches wherever the
characters stand (in a comment, under a media prelude, after the last
style tag) and stays green while the rule it means is gone from where
the reader sees it; fix-test-mechanics-batch-2 re-cuts the seven rows
of the cluster audit's step table the first sweep left (the day's
micro re-cut the eighth).
 The kinds SHALL be
defined by what a test does, not by the tier that runs it: a test that
starts a child process, opens a socket, reads a database file or a
container, or reads the wall clock as an input is an integration test
whichever recipe runs it (Tier 1's Go sweep runs both kinds). A unit
test SHALL NOT depend on the network, a child process, the wall clock
or another test's order. An integration test SHALL use only resources it owns (a
temp directory, an ephemeral port, a baseline-copy database, a process
or container it started) and SHALL NOT depend on a shared server, a
fixed port, the demo's state directory or a sibling's state. A journey
and a visual test SHALL run against the recipe's scratch server with
one worker and no retries.

#### Scenario: An integration test boots its own world
- **WHEN** an integration test needs a server, a database or storage
- **THEN** it starts them itself on an ephemeral port under
  `t.TempDir()`, and calls `t.Parallel()` only when it owns all of
  that state

#### Scenario: A test reaches outside its kind
- **WHEN** a test that is meant as a unit test opens a network
  connection or starts a process (so it is an integration test), or an
  integration test reads a fixed port
- **THEN** the review returns a fix verdict naming the dependency and
  the kind it breaks or the one it should be declared as

#### Scenario: The journeys share the scratch server
- **WHEN** the journey suite runs
- **THEN** every journey walks the recipe's seeded scratch server with
  one worker and zero retries, and none depends on a port other than
  the recipe's

#### Scenario: A comment grows between two rules
- **WHEN** a web unit pin fails on a landed change that moved no rule
  the pin names (a comment grew between the base rule and the rule the
  pin read by a window), and the product computes the landed ruling at
  every tier
- **THEN** the red is ruled a stale pin and re-cut to the landed ruling
  with the source line that holds it cited; the re-cut pin is shown
  green with the rules unmoved, whatever the comment between them, and
  red under a named mutant that moves the rule's media, deletes its
  declaration or drops its items' align; the product is never moved
  back to satisfy a window

#### Scenario: The text still carries the rule
- **WHEN** a web unit pin matched a rule by a regular expression over
  the file's text and a landed change moves that rule under a media
  prelude, or leaves its text in a comment while the live rule changes
- **THEN** the pin is re-cut to the rule's parse; the re-cut pin is
  shown green with the rule unmoved and red under the named mutant
  the regular expression passed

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
after it (fix-test-mechanics-batch-2, the dialog exit-timer leaker).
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
