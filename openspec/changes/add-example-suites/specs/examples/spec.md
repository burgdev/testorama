# Example gallery — delta

## ADDED Requirements

### Requirement: The examples tree is the gallery
examples/ SHALL contain exactly: demo/ (THE demo app home — its test
suites at tests/python, tests/js, tests/c, tests/large, and its
reference config testorama.toml), config/ (the deploy wiring examples
ui-proxy/ and ui-split/ — server wiring, not the demo), plugins/ (the
example SERVER plugins — hello and ai-verdict; they document the
plugin protocol, not the ingest format, and predate the gallery), and
README.md (the index table). No test-run output or state may be
committed. (Mid-work update, task 1: the pre-existing examples/plugins/
stays — moving it is out of this lane's zone; the gallery index links
it as a pointer, not a runner.) (Mid-work update, task 8 — owner
ruling 'This should all be in the demo app / Examples/demo/tests/python':
the suites moved from examples/{python,js,c,large}/ into
examples/demo/tests/, the reference toml from examples/config/ into
examples/demo/testorama.toml, and examples/python/README.md folded
into the demo tree; the deploy wiring stays in examples/config/.)

#### Scenario: The tree stays layered
- **WHEN** the examples/ tree is listed
- **THEN** it contains exactly demo/, config/ (wiring only), plugins/ and
  README.md, with every runner suite under demo/tests/ and no committed
  test-run output or state anywhere in the tree

### Requirement: The demo app home owns the suites and the config
examples/demo/ SHALL be the demo app: its test suites under
examples/demo/tests/ (python, js, c, large — the gallery runners are
the demo's test suites, python first among equals as the demo tour's
engine) and the demo app's config at examples/demo/testorama.toml.

#### Scenario: One demo app home
- **WHEN** a runner suite or the demo config is looked for
- **THEN** it is found under examples/demo/ (tests/python, tests/js, tests/c,
  tests/large, testorama.toml) — never in a sibling of demo/ except the
  deploy wiring that belongs to examples/config/

### Requirement: The reference config is schema-complete
examples/demo/testorama.toml SHALL carry every knob the config schema
ships, commented, grouped by section, naming the env-var twin where one
exists.

#### Scenario: Doctor passes on the shipped file
- **WHEN** `testorama --config examples/demo/testorama.toml doctor` runs
- **THEN** the file validates as shipped (all defaults) and every schema knob
  is present, commented, with its env-var twin named

### Requirement: Runner suites are format-parity twins
The js and c suites SHALL emit the same status palette as the python
suite (stable pass, deterministic fail, broken, skip, flaky-with-retry,
a parameterized matrix with exactly one failing combo, attachments) so a
single Testorama project shows comparable reports across runners.

#### Scenario: Comparable reports across runners
- **WHEN** the python, js and c suites are uploaded into one Testorama project
- **THEN** each run shows the same palette and counters (9 passed, 2 failed,
  1 broken, 1 skipped, +1 flaky; total 13) with attachments of every flavor

### Requirement: The large suite scales the surfaces
examples/demo/tests/large/ SHALL provide hundreds of tests across many
hierarchy levels with seeded determinism (same seed = same report),
enough volume to exercise pagination, keyset cursors, lazy tree
loading, and the report under load; the generator is committed and
single-command.

#### Scenario: Same seed, same report
- **WHEN** the generator runs twice with the same seed
- **THEN** the regenerated result files are byte-identical and the report
  carries hundreds of cases across six hierarchy levels

## MODIFIED Requirements

(none — the demo capability's path move is carried in specs/demo/spec.md
in this change)
