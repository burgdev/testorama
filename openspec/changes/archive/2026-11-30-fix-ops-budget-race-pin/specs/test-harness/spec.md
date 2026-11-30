# test-harness Specification (delta)

## ADDED Requirements

### Requirement: The storage view's read-path budget asserts in the build that measures the product

`TestStorageViewReadPathBudget` SHALL assert its four-second guard on the
storage view's read path only in the non-race build, and under the race
detector SHALL record the read path's reading with the build's name and
skip the guard with a skip that names the reading, the budget and the
reason; it SHALL NOT pass on the bar silently in either build. The
zero-pinned pass's gate SHALL stay asserted in both builds.

#### Scenario: The race build reads the guard
- **WHEN** the test runs in a build with the race detector
- **THEN** the test logs the read path's reading with the build's name,
  skips the four-second guard naming that reading, the budget and the
  reason, and still asserts the zero-pinned pass's gate before the skip

#### Scenario: The non-race build asserts the guard
- **WHEN** the test runs in a build without the race detector
- **THEN** the four-second guard is asserted exactly as before this
  requirement, and a read path over the budget fails the test

#### Scenario: The zero-pinned gate keeps its teeth
- **WHEN** the EXISTS gate's budget is set to zero in a scratch copy
- **THEN** the test fails at the zero-pinned pass's gate in both builds

#### Scenario: The non-race guard keeps its teeth
- **WHEN** the four-second budget is set to zero in a scratch copy
- **THEN** the non-race build fails at the guard and the race build still
  skips by name

#### Scenario: The product's margin is spent
- **WHEN** the non-race build's quiet reading of the read path rises above
  two seconds, half the guard
- **THEN** the reading is routed to the storage view's owner with its
  evidence, and a product fix is owed before any bar is widened
