# test-strategy Specification (delta)

## ADDED Requirements

### Requirement: A terminal-rendering pin reads a modelled screen
A test that pins where bytes land on a terminal SHALL read the
terminal's byte stream through a screen model (a row, a column, a
region, the cursor are what it pins): the model keeps rows, the cursor,
the scroll region and the saved cursor, interprets every sequence the
stream contains, and fails naming any sequence it cannot interpret. A
search over the byte stream proves nothing about rows and SHALL NOT
stand for such a pin.
The pty such a test reads SHALL come from a test-only helper on
`golang.org/x/sys/unix` with per-GOOS files; where the helper has no
implementation the test file is absent by build tag and the change
names the absence (never a silent skip on a system that has the
toolchain).

#### Scenario: The model refuses what it cannot read
- **WHEN** the stream carries a sequence outside the model's set
- **THEN** the test fails naming the sequence; it never passes having
  ignored it

#### Scenario: The model is proven red under a named mutant
- **WHEN** the footer's row addressing is removed (the frame written
  without addressing row H)
- **THEN** the footer pin fails on the modelled screen, and passes again
  once the addressing is restored; the red run is recorded in the
  change that adds the model

#### Scenario: A pty the helper cannot open
- **WHEN** the helper cannot open a pty (no `/dev/ptmx`, a refused
  ioctl, an exhausted file table)
- **THEN** the test fails naming the cause; it never skips to green
