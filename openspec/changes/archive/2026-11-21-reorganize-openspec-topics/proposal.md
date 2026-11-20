# Reorganize the main specs into topic groups

## Why (the owner, 2026-11-20, verbatim)

"Review the openspec specs, I think we can group them better, combine
as much as possible to have specs by topic, e.g. TUI, Web UI Defects,
API Defects, Web UI Test Runs, Web UI Dashboards... It is not a
problem to have between 20 and 100 spec per topic."

## What Changes

The 92 capability dirs under openspec/specs/ collapse into a small
set of TOPIC specs (the owner's sketch: TUI; Web UI per surface —
Defects, Test Runs, Dashboards, ...; API per domain — Defects, ...;
plus the non-UI domains: Ingest, Storage, Server/Ops, Security,
Config, CLI, CI/Release, Docs, Plugins, MCP). 20-100 requirements
per topic spec is the target size; a topic may exceed it only when
splitting would blur the domain.

Rules:
1. Requirement wording is EXACTLY preserved (the sync law — the
   deltas are the law; only the grouping moves).
2. Each topic spec carries a short index header naming the source
   capabilities it absorbed (traceability: a reader can find which
   old dir any requirement came from).
3. The taxonomy is derived from the 92 dirs' CONTENT (read them; do
   not guess from names). Where a capability spans topics (e.g.
   query-api serving both web and API), it lands in its dominant
   home and the index notes the secondary.
4. openspec validate --all --strict green over the NEW tree; the old
   dirs removed; nothing lost (the sync's per-file verification
   method: every requirement in the old tree appears exactly once in
   the new).
5. The spec-governance spec (from sync-openspec-specs) gains the
   topic-taxonomy law + the archive rule (future changes' deltas
   target the TOPIC names).
