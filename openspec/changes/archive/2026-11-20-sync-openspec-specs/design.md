# Design — archive replay onto the main specs

## Ordering

Archives are replayed in the git commit order of their addition to
`openspec/changes/archive/` (208 dirs; date-prefixed names agree with
git order, the few undated dirs are placed by their archive commit).

## Per-capability replay state

For each capability across all archives (delta files
`specs/<cap>/spec.md`, sections `## ADDED/MODIFIED/REMOVED
Requirements`, requirement blocks `### Requirement: <name>`):

- ADDED establishes the requirement with that delta's body.
- MODIFIED overwrites the body (last writer wins).
- REMOVED drops the requirement — none exist in this archive (the only
  REMOVED section, 2026-11-12-add-storage-v2, is empty), so nothing is
  ever removed from a main spec.
- ADDED of an already-present name is treated as MODIFIED (re-assert);
  MODIFIED of a never-added name is treated as ADDED — both occur
  because earlier deltas were skipped when the change was archived.

## Merge into `openspec/specs/<cap>/spec.md`

- Existing main-spec requirements keep their position and order.
  Bodies whose canonical (final replayed) wording differs are replaced
  with the delta wording verbatim.
- Main-only requirements (never touched by any delta) are copied
  through unchanged.
- Requirements present in the canonical state but missing from the main
  spec are appended in archive-chronological order.
- New capability dirs get the standard archive-generated shape:
  `# <cap> Specification`, `## Purpose` (the archive placeholder
  naming the seeding change), `## Requirements`, then the requirement
  blocks in chronological order.

## Repairs (step 4)

Strict validation needs every requirement to contain SHALL/MUST and at
least one `#### Scenario:` block. After the replay, failures that
remain are requirements whose own delta wording lacks these. Scenario
content is taken from the archived delta where one exists; otherwise a
minimal WHEN/THEN scenario (and, where needed, a normative-keyword
rewording that preserves meaning) is written and marked with
`<!-- synthesized in sync-openspec-specs -->`.

## Safety

- Dry-run first: the tool writes nothing until the report is reviewed.
- Only `openspec/` paths are touched; the worktree's other lanes
  (fix-audit-run9) are left alone.
- `git diff` scoped to `openspec/` is the review surface; no commits.
