# documentation Specification

## Purpose
TBD - created by archiving change add-documentation-site. Update Purpose after archive.
## Requirements
### Requirement: Guides-first documentation
The site SHALL provide task-oriented how-to guides for the core flows (upload from CI,
live watching, filtering, deploy, rebuild/restore) with copy-pasteable, tested snippets.

#### Scenario: New user quickstart
- **WHEN** a reader follows the quickstart verbatim
- **THEN** they get a running server, an uploaded result set, and a viewed test run

### Requirement: Generated API reference
API reference pages SHALL be generated from OpenAPI artifacts and CI-gated against drift;
/docs SHALL be served unauthenticated by the binary for air-gapped installs.

#### Scenario: Endpoint change without docs
- **WHEN** an endpoint changes and docs are not regenerated
- **THEN** CI fails the drift check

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

### Requirement: The HTTP API page is the full-bleed explorer

The HTTP API section landing SHALL render the vendored Scalar explorer
full-bleed: no docs side navigation, page TOC, tabs bar or footer around
it, with the explorer's own sidebar as the only navigation and the
telemetry-off configuration byte-identical to the reviewed block. The
generated tag pages remain reachable as the section's children, and the
hand-written landing is protected from generator overwrite.

#### Scenario: Opening the API section

- **WHEN** a reader opens the HTTP API page
- **THEN** the explorer fills the viewport under the docs header with
  no second navigation chrome, and the operation sidebar lists short
  names only

### Requirement: OpenAPI summaries are short imperative names

Every operation's summary SHALL be a short imperative verb phrase (at
most 40 characters); the removed detail SHALL move verbatim into the
operation's description so nothing is lost, and the drift tests keep
the committed artifact in sync.

#### Scenario: A long legacy summary

- **WHEN** an operation's summary exceeds 40 characters
- **THEN** the generator fails or the spec is regenerated with the
  short name and the sentence preserved in the description

### Requirement: The quick-start's first command works

The system SHALL provision or document the provisioning of the testo
alias such that the quick-start's first command succeeds on a fresh
install.

#### Scenario: A fresh checkout follows the quick-start

- **WHEN** a new user follows quick-start.md from a clean install
- **THEN** the first hands-on command runs without undefined-command
  errors

### Requirement: The query language reference exists

The documentation SHALL carry a complete RSQL reference covering the
operators, the field kinds, and the literal laws.

#### Scenario: Following a link to the reference

- **WHEN** any page links to the query-language reference
- **THEN** the reference renders with the operator table and the
  per-kind semantics, not a stub

