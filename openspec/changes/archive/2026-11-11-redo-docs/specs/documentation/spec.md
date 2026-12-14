# documentation Specification (delta)

## ADDED Requirements

### Requirement: The docs tree is the seven-tab, audience-ordered structure

The documentation SHALL ship as the seven-tab tree (Get started, Guides,
Send results, Self-hosting, Developers, Reference, Changelog) ordered by
audience (users, then senders, then self-hosters, then developers), with
every page reachable in the nav and the llms.txt index listing every page.

#### Scenario: A user lands on the docs

- **WHEN** a reader opens the docs root
- **THEN** the quick-start path reaches a working server without touching
  developer or maintainer content

### Requirement: Code samples embed from examples via the checked snippet seam

Documentation prose SHALL embed runnable code from `examples/` through the
snippet seam (quoted file:section references with `check_paths` enabled);
a broken reference fails the strict build, and no page carries an
openspec reference.

#### Scenario: An example file renames a section

- **WHEN** an embedded example section marker is renamed or removed
- **THEN** the strict docs build fails with the unresolved snippet path

### Requirement: Generated reference pages carry drift gates

The CLI, configuration, plugin, and HTTP API reference pages SHALL be
generated from their sources (pflag help, config schema, plugin registry,
the committed OpenAPI artifact) with committed thin wrappers pinned by
drift tests; the reference regenerates at build time and hand edits fail.

#### Scenario: A wrapper is hand-edited

- **WHEN** a committed wrapper diverges from the generated template
- **THEN** the drift test fails naming the file
