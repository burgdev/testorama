# plugins Specification (delta)

## ADDED Requirements

### Requirement: The sandbox soaks hold under host load

The warm-child soaks SHALL pass on a loaded host when every child spawn
is explained by a lawful retirement, no child dies or is killed, and
every key is golden. They SHALL fail when the warm path ends a child
after one job. The soaks SHALL NOT depend on the regex budget, which the
adversarial list pins at its default.

#### Scenario: A busy host retires children lawfully

- **WHEN** a soak runs while the host is loaded enough that a job costs
  several times its quiet-host CPU
- **THEN** children are retired at the CPU bound, every spawn is
  accounted for by a retirement, and the soak passes

#### Scenario: The workload is sized for a busy host

- **WHEN** a soak's job costs up to sixteen times its quiet-host CPU
- **THEN** it still ends below the retire line, so no job is killed by
  the hard CPU limit

#### Scenario: The warm path breaks

- **WHEN** the shipped binary's arm ends its child after one job
- **THEN** the soak fails because a spawn has no retirement to explain
  it

#### Scenario: Every codegen path is refused on the shipped binary

- **WHEN** the adversarial list runs `eval`, the `Function` constructor
  and a function's own constructor
- **THEN** each is refused as dynamic code, never as a breach
