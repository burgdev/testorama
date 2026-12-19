# docs Specification (delta)

## MODIFIED Requirements

### Requirement: Guides-first documentation
The site SHALL provide task-oriented how-to guides for the core flows (upload from CI,
live watching, filtering, deploy, rebuild/restore) with copy-pasteable, tested snippets.

THE MINT EXAMPLES MIRROR THE WIRE: a guide that shows a key or a
personal token being minted shows the 201 answer as the server sends it
— the record under `data` with its plaintext token beside it as
`data.token`, the same value again at the top level while that field
stays — and names `data.token` as the field to read.

#### Scenario: New user quickstart
- **WHEN** a reader follows the quickstart verbatim
- **THEN** they get a running server, an uploaded result set, and a viewed test run

#### Scenario: The mint example mirrors the answer
- **WHEN** the mint answer's shape changes
- **THEN** the guide's mint example and its sentence change with it in
  the same change (the key-mint guide shows `data.token` and the
  deprecated top-level `token`; the API page's credential section says
  which to read); an example still on the old shape alone is a drift
  the review reads by grep
