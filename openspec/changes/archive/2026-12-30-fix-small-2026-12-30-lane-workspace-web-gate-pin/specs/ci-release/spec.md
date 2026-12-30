## ADDED Requirements

### Requirement: A read of the installed type checker is no web build or check

The web gate's pin SHALL take a READ of the installed type checker out of
a line before it reads the line for a web build or check, and the rest of
the line SHALL be read as any other: a run beside a read is still a site.
The pin is `TestEveryWebBuildAndCheckGoesThroughTheGate`
(`cmd/devtool/web_gate_test.go`). The reads SHALL be forms, each by its
exact text with its reason, in one list (`webReads`): an allowlist of
forms, never of lines or of files. A new read SHALL join the list by its
exact form, with its reason; a line that runs the checker SHALL go through
the web gate (`scripts/compile-slot.sh --web`) or not exist.

#### Scenario: The lane workspace's shared-install check
- **WHEN** the pin reads `scripts/lane-workspace.sh`, whose
  `holds_type_check` loops over `typescript vue-tsc` to read each
  package's installed version, and whose `shared_install` names the two
  packages in its refusal
- **THEN** it counts no web build or check on either line, and its sites
  are exactly the lawful list (`want`)

#### Scenario: The cure reverted
- **WHEN** the two forms of `scripts/lane-workspace.sh` are gone from
  `webReads`
- **THEN** the pin fails naming the loop head and the refusal, and the
  sites it lists hold that script twice

#### Scenario: A run beside a read's form
- **WHEN** a line of a script carries a read's form and runs the checker:
  the loop head made a one-liner that runs `vue-tsc`, or a refusal made to
  carry `pnpm run check`
- **THEN** the pin fails on that line
