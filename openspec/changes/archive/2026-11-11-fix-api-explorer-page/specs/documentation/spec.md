# documentation Specification (delta)

## ADDED Requirements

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
