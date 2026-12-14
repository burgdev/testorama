# Tasks

- [x] 1. Replay tool: chronological (git-add-date) replay of all 208
      archives' ADDED/MODIFIED/REMOVED deltas per capability;
      last-writer-wins per requirement name; dry-run report reviewed
      before any write (merge2.py dry run: 7 replaces / 148 appends /
      9 kept-ahead / 12 new dirs, no REMOVED deltas exist)
- [x] 2. Apply the replay: 148 missing requirements appended with exact
      (vocabulary-swept) delta wording, 7 stale bodies replaced with the
      newest archived wording, 9 ahead-of-archive bodies preserved
      (never regressed), 414 untouched — 92 spec files rewritten
- [x] 3. Create the 12 missing capability dirs from their archive
      deltas (defect-automation, defect-view, deletion-hiding,
      dependency-policy, integration-hardening, report-grouping,
      run-artifacts, run-verdict, security-audit-skill,
      security-scanning, tenancy-isolation, web-hardening)
- [x] 4. Repair the failing specs to pass --strict: 28 word-identical
      reflows (validator reads the first body line; keyword was merely
      line-wrapped off it), 1 archive-donor scenario splice
      (cli-logging), 36 marked syntheses across 14 specs (normative
      leads, scenario bodies, scenarios) — every synthesis carries a
      `<!-- synthesized in sync-openspec-specs: ... -->` comment
- [x] 5. Tick the delivered tasks in the 3 recent archives with commit
      refs (fix-filter-blocks tasks 1-5 -> landed a5c9200a;
      fix-defect-surfaces-2 task 5 -> landed 67f66bd7;
      optimize-read-paths task 7 -> landed a1b3949e)
- [x] 6. Gates: `openspec validate --all --strict` fully green (95/95);
      vocabulary gate clean (`grep -ri launch` over openspec/specs =
      the single allowlisted api-vocabulary legacy-path mention);
      merge-stats + syntheses report in the lane handoff
