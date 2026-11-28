# docs Specification (delta)

## ADDED Requirements

### Requirement: A generated reference page compiles as MDX

Every generated reference page SHALL carry, beside its generator, an
oracle that runs in Tier 1 and proves that the page compiles as MDX
under the docs site's own compiler with the loader's plugins: a
dependency-free scan for a bare `<` outside a code span, a fence or a
comment always, and the real compile when the toolchain is installed.
The oracle SHALL be shown red on a bare angle bracket before it is
trusted, and SHALL NOT pass as a compile proof when it could not
compile.

#### Scenario: A type shape is written bare
- **WHEN** a generated page carries `plugin:<slug>` outside a code span
- **THEN** the oracle fails naming the line with the parser's words;
  the docs build does not fail today, because the site's snippet
  include re-parses included pages as plain CommonMark (ledgered for
  the docs site's owner), so the oracle is the gate that catches it

#### Scenario: The toolchain is absent
- **WHEN** the docs site's MDX compiler is not installed on the machine
  running Tier 1
- **THEN** the compile leg skips with a message naming the missing
  package, the scan leg still runs, and the strict docs build in
  Tier 2 remains the compile proof

#### Scenario: The oracle is proven
- **WHEN** a bare `<slug>` is planted in a scratch copy of the page
- **THEN** both legs fail naming it, and the red run is recorded in the
  change
