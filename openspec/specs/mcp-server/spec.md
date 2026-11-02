# mcp-server Specification

## Purpose
TBD - created by archiving change add-mcp-server. Update Purpose after archive.
## Requirements
### Requirement: MCP tool server
`testo mcp` SHALL expose the query, triage, and report-data surfaces as typed MCP tools
over stdio, authenticated with the existing API key scope model, enabling LLM agents to
investigate and act on test failures without parsing CLI text or raw HTTP.

#### Scenario: Agent investigates a failure
- **WHEN** an LLM agent calls the MCP tools to list failed test runs, get results with
  steps and messages, and search for correlated defects
- **THEN** it receives structured JSON per tool call, scoped to the key's projects

#### Scenario: Agent takes action
- **WHEN** an agent calls mute_case with a reason and duration
- **THEN** the mute is created via the triage API (same path as the web UI) with an
  audit row attributing the action

