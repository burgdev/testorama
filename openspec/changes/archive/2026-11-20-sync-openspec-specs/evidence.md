# Evidence — sync-openspec-specs

## Merge stats

Replay: all 208 archived changes, git-commit chronological order
(`archive_order.txt`), last-writer-wins per requirement name per
capability. No REMOVED requirement deltas exist in the archive (the only
REMOVED section, 2026-11-12-add-storage-v2, is empty), so nothing left
any main spec. Requirement totals: 430 (HEAD) -> 578 (worktree), +148,
zero lost (per-file counts verified both directions).

| outcome | count |
|---|---|
| requirements appended (missing from main, exact newest delta wording, vocabulary-swept) | 148 |
| requirement bodies replaced (main matched an older delta; newest delta wording wins) | 7 |
| bodies kept ahead-of-archive (main matched NO delta — newer than every archive wording; preserved, never regressed) | 9 |
| requirements already correct (untouched) | 414 |
| capability dirs rewritten | 92 |
| new capability dirs created | 12 |

Vocabulary sweep applied to everything written: launch(es) -> test
run(s) (3 requirement names + bodies; repo law 1). No `/launches`-style
URLs were affected (the one legacy-path mention lives in the
allowlisted api-vocabulary spec).

The review's counts (147 of 619 deltas, 8 capabilities) were its
earlier snapshot; this replay (authoritative, four archives later)
found 249 unapplied deltas across 623, resolving to the 148+7+9
requirement-level outcomes above, and 12 missing capabilities (the
review's 8 plus dependency-policy, security-audit-skill,
security-scanning, web-hardening).

## New capability dirs (12)

defect-automation, defect-view, deletion-hiding, dependency-policy,
integration-hardening, report-grouping, run-artifacts, run-verdict,
security-audit-skill, security-scanning, tenancy-isolation,
web-hardening — each seeded from its archive deltas with the standard
archive Purpose placeholder naming the seeding change.

## Repaired specs (strict validation)

- 28 word-identical reflows: openspec's validator reads the FIRST
  non-empty body line as the requirement text; SHALL/MUST was merely
  wrapped onto a later line. Reflow joins the first line through the
  keyword — words unchanged, no marker needed.
- 1 archive-donor splice: cli-logging "Structured logging with format
  control" regained its scenario verbatim from
  2026-11-01-add-cli-logging.
- 37 marked syntheses (see below).
- All 18 review-named failing specs plus the 12 new dirs now validate
  --strict; whole tree: 95/95 items green.

## Syntheses list (37 markers)

Every synthesis carries `<!-- synthesized in sync-openspec-specs: ...
-->`. No other wording was invented.

- compare (3): Attachment comparison by kind (normative lead +
  scenario); The compare section anatomy (normative lead); scenario
  marker on the appended scenario.
- defect-view (3): scenario bodies under the three archived headers
  that carried none (The tab set; Activity always shown; Issues tab).
- plugin-platform (6): normative leads over the six design-note
  requirement bodies (Capability grammar & registry; Format
  conversion; Version law; First-party plugins; Analytics; Docs) —
  each with one appended scenario.
- query-builder (5): one scenario each (Direct dropdown entry;
  Context-aware comparator selection; Templates on top; Ad-hoc groups;
  Result grouping with collapsible headers).
- report-surface (7): normative leads on six bodies that are bare
  WHEN/THEN bullets (Report styles namespace; Error body renders
  inside the test body; Detail tabs honesty; Severity and tags
  treatment (+scenario); Report height fits its pane box; Draggable
  split bounds; Tag/label popup toggle semantics).
- reports (4): one scenario each (Traceback clipping and title
  actions; History mode power; Run context in nav; Live ordering and
  flat view).
- security-invariants (6): one scenario each (Standing-filter
  visibility sweep; PAT scope monotonicity; Ref grammars under the
  attack table; Hostile snapshot corpus; Browser-driven regressions;
  Rate-limiter load properties).
- ui-refactor (2): Projects landing view toggle (lead + scenario);
  Parameterized run chrome (lead).
- deletion-hiding (1): Scope bundles carry the hiding scopes
  (scenario).

## Task ticks (3 archives)

- 2026-11-19-fix-filter-blocks tasks 1-5 -> (landed a5c9200a)
- 2026-11-19-fix-defect-surfaces-2 task 5 -> (landed 67f66bd7)
- 2026-11-19-optimize-read-paths task 7 -> (landed a1b3949e)

## Validation evidence

- `openspec validate --all --strict` -> `Totals: 95 passed, 0 failed
  (95 items)`
- All 8 review-named capabilities exist and validate individually.
- All 18 review-named failing specs validate individually.
- Vocabulary: `grep -ri launch openspec/specs/` -> only the
  allowlisted api-vocabulary legacy-path line;
  scripts/check-vocabulary.sh fails ONLY on the pre-existing
  docs-site/src/pages/index.tsx comment (landed 307b90b0, outside
  this lane's zone — reported to the orchestrator, not touched).
