# mcp Specification (delta)

## MODIFIED Requirements

### Requirement: MCP tool server
`testo mcp` SHALL expose the query, triage, and report-data surfaces as typed MCP tools
over stdio, authenticated with the existing API key scope model, enabling LLM agents to
investigate and act on test failures without parsing CLI text or raw HTTP. The defect
tools SHALL include custom-pattern list and create (the tier-0 authoring surface:
`list_custom_patterns` reads a project's routing rules with their match counters;
`create_custom_pattern` authors one under the same 2×2, dedup and breadth-confirm laws
as the REST surface, defects:write).

#### Scenario: Agent investigates a failure
- **WHEN** an LLM agent calls the MCP tools to list failed test runs, get results with
  steps and messages, and search for correlated defects
- **THEN** it receives structured JSON per tool call, scoped to the key's projects

#### Scenario: Agent takes action
- **WHEN** an agent calls mute_case with a reason and duration
- **THEN** the mute is created via the triage API (same path as the web UI) with an
  audit row attributing the action

#### Scenario: Agent authors a routing rule
- **WHEN** an agent calls create_custom_pattern with a regex pair and a target defect
- **THEN** the tier-0 rule lands through the same audited path as the web editor
  (preview guard included: a >10% breadth refusal names the numbers until the caller
  confirms), and list_custom_patterns answers it back with mode, auto-merge and the
  match counters
