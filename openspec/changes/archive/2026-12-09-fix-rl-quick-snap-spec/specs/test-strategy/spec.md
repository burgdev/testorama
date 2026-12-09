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
two, a comment included. The kinds SHALL be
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
