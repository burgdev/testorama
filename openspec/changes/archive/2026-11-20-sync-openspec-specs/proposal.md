# Sync the main spec tree with the full archive replay

## Why

The catchup review (2026-11-21, third-attempt dispatch) found the main
specs under `openspec/specs/` drifted from the archived change deltas:

- 623 requirement deltas exist across the 208 archived changes; a
  chronological replay shows 249 of them never reached the main specs
  (the review's earlier pass counted 147 of 619 — four more archives
  landed since; this lane's replay is authoritative).
- 12 capabilities have deltas in the archive but no main spec dir at
  all: defect-automation, defect-view, deletion-hiding,
  dependency-policy, integration-hardening, report-grouping,
  run-artifacts, run-verdict, security-audit-skill, security-scanning,
  tenancy-isolation, web-hardening (the review listed 8; the last four
  archived after the review's cutoff).
- 18 of 82 main specs fail `openspec validate --strict` (requirements
  missing SHALL/MUST keywords or `#### Scenario:` blocks):
  case-collaboration, ci-test-tiers, compare, design-system, ingest,
  live-events, plugin-platform, query-api, query-builder,
  requirements-sources, scheduling, security-invariants, storage,
  storage-quotas, thin-client, triage-defects, ui-shell,
  virtual-projects.
- 3 recent archives carry unticked-but-delivered tasks:
  2026-11-19-fix-filter-blocks (all 5 tasks — landed a5c9200a),
  2026-11-19-fix-defect-surfaces-2 (task 5 — landed 67f66bd7),
  2026-11-19-optimize-read-paths (task 7 — landed a1b3949e).

## What Changes

1. Replay every archived change's ADDED/MODIFIED/REMOVED deltas onto
   the main specs, in archive-commit chronological order
   (last-writer-wins per requirement name):
   - ADDED requirements missing from a main spec are appended with the
     delta's exact wording.
   - MODIFIED requirements replace the main-spec body with the final
     (latest-delta) wording, verbatim.
   - No requirement has ever been REMOVED (the only REMOVED section in
     the archive is empty), so no main-spec requirement leaves its spec
     — main-only requirements stay untouched.
2. Create the 12 missing capability dirs, seeded from their archive
   deltas (exact wording; Purpose follows the standard archive
   placeholder naming the seeding change).
3. Repair the 18 failing specs: scenario text comes from the archived
   delta wherever one exists; where no delta scenario exists the
   scenario (and any normative SHALL wording needed to pass strict
   validation) is synthesized and marked with an HTML comment
   (`<!-- synthesized in sync-openspec-specs: ... -->`) — no unmarked
   invention.
4. Tick the 3 archives' delivered tasks with their landing commit refs.
5. The whole spec tree validates `openspec validate --all --strict`.

## Capabilities

This change does not add capability deltas — it repairs the spec tree
itself. Every capability with unapplied deltas is touched (46 existing
+ 12 new dirs, listed in the merge report).

## Impact

Docs/spec-only: no code, no schema, no behavior. Zone: `openspec/`
only. Files: `openspec/specs/**` (rewritten requirement bodies + 12 new
dirs), the 3 archives' `tasks.md`, and this change dir. Implementer
never commits.
