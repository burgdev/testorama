## Context

The API surface is stable and versioned. MCP is a transport wrapper — zero new API
endpoints, just typed tool calls over the existing service layer.

## Goals / Non-Goals

**Goals:** an agent can fully investigate and act on test failures through MCP tools.
**Non-Goals:** MCP resources for every endpoint (tools > resources for actions); streaming.

## Decisions

- mark3labs/mcp-go (MIT, the de-facto Go MCP library) — stdio transport (subprocess).
- Tool schema mirrors the REST API shapes (test runs, results, cases, defects) so the
  OpenAPI doc doubles as tool documentation.
- get_report_data returns the SYNTHESIZED report data (same JSON the embedded viewer
  consumes) — agents get structured step trees, not HTML.
- Auth: TESTORAMA_API_KEY env var (the same key the CLI uses); scoped to the key's
  projects. Server validates tool calls against the resource:action scope model.
- Failure-analysis prompt template: context injection (recent failures + correlated
  defects + case history) so the agent starts with the right data.
