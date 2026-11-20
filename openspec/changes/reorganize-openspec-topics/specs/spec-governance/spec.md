# spec-governance Specification

## ADDED Requirements

### Requirement: The main specs group by topic

The main specification tree SHALL organize requirements into topic
specs (one per product domain surface, e.g. TUI, Web UI Defects, API
Defects) of roughly 20 to 100 requirements each, preserving exact
requirement wording and carrying a provenance index of the source
capabilities each topic absorbed.

#### Scenario: A future change delta

- **WHEN** a new change carries spec deltas
- **THEN** its capability name is a topic name from the taxonomy

### Requirement: The topic roster

The topic taxonomy SHALL be exactly these topics: `tui`,
`web-ui-shell`, `web-ui-reports`, `web-ui-compare`,
`web-ui-dashboards`, `web-ui-defects`, `web-ui-settings`,
`web-ui-query-builder`, `api-platform`, `api-query`, `ingest`,
`testruns`, `storage`, `server-ops`, `security`, `auth-tenancy`,
`analytics`, `integrations`, `cli`, `plugins`, `mcp`, `config`,
`ci-release`, `docs` (plus `spec-governance` itself). A genuinely
new domain SHALL be added to the roster by the owner's ask (a new
topic), never as a micro-capability dir beside it; an existing
capability with no home extends the topic it blurs least, with its
secondary homes named in that topic's source index.

#### Scenario: A change deltas against a topic

- **WHEN** a change modifies defect-triage behavior
- **THEN** its delta lives at `specs/web-ui-defects/spec.md` in the
  change dir, and a brand-new TUI surface lands at `specs/tui/spec.md`
  rather than as a new capability dir
