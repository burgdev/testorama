## Context

The report tree offers a hard-coded tab set (Suites/Behaviors/Packages/
Files) and renders "unknown"-labeled parent nodes when a result lacks
intermediate labels. The user has required (three times): grouping is
defined in the settings with one default (Suites only), and unknown
levels are dropped exactly as Allure does (the vendored
@allurereport/web-components tree builder is the behavioral oracle).
Today `grouping_options` exists as an unused settings key (the web lane
flagged the gap); the tree API serves fixed groupers.

## Goals / Non-Goals

**Goals:**
- `grouping_options` (project settings plane) becomes the single source
  for which grouping tabs exist and their order; default `["suites"]`.
- Web derives its tabs from the same list (no hard-coded tab arrays).
- Unknown-level dropping in tree building, per the vendored Allure
  source, cited in code.

**Non-Goals:**
- Single-child chain collapse (Allure's second nicety) — separate change
  if wanted.
- New grouping kinds (story/epic splits beyond today's groupers).
- User-scoped grouping preferences (project-scoped only, session-local
  tab choice persists in the browser).

## Decisions

- **LEDGER (fix-round, known + accepted — do not "fix")**:
  `grouping_options` is shape-validated on EVERY settings plane's write
  (project, space, user — validateSettingValue is plane-agnostic) while
  only the PROJECT plane's read (`EffectiveGroupings`) consumes it. A
  user-pref or space row carrying the key validates but never applies.
  Accepted: the planes are open KVs with shared shape rules; splitting
  validation per plane would special-case one key against the registry
  pattern. Revisit only if a plane needs its own grouping semantics.
- **Server-driven tab list**: the tree API already knows the groupers;
  it returns the effective list (settings-derived) so web/ never
  hard-codes tabs. Rationale: one source of truth, and virtual projects
  compose the same way.
- **Validation**: subset of known groupers, duplicates rejected, order
  preserved verbatim; invalid value = 400 with the accepted list.
- **Unknown-skip semantics**: skip the LEVEL, attach the result to its
  nearest known ancestor — never synthesize an "unknown" node. A
  fixture with missing intermediate labels pins zero unknown-named
  nodes across every grouping kind.
- **Default**: `["suites"]` when the key is absent — the user's explicit
  choice (today's multi-tab default disappears behind the setting).
- **Restore precedence (fix-round item 3)**: session pick (newest by
  construction — beats a stale durable after a failed pref write) >
  the durable per-project map (`grouping_last`, one key, project →
  choice) > the project default. A hidden-remembered choice falls back
  to the FIRST VISIBLE grouping, never the project default.

## Risks / Trade-offs

- Existing installs seeing fewer tabs by default — acceptable: the
  setting is one PATCH away; docs row shows the accepted values.
- Settings-plane surface growth — rides the existing key registry
  (grouping_options already declared); no schema bump.

## Hierarchy parity deep-dive (task 4.2 — findings + dispositions)

Vision-critic rounds on the screenshot pairs (ours vs vendored awesome,
  same runs, light+dark), reviewed against the vendored source:

- **FOLDED (P1)**: group rows now wear Allure's own `TreeStatusBar`
  from `@allurereport/web-components` (PreactIsland + `statusFilter:
  'total'` + `reportStatistic` = the run total, threaded as `runTotal`
  through the TreeNodeRow recursion). The hand-rolled per-status stadium
  pills are gone — reuse over re-invention, the skill's law. Critic
  round 3 verdict: bar parity PASS (position, shape, fill, centered
  count).
- **False positives, documented**: the leaf ordinal (upstream `TreeItem`
  REQUIRES `groupOrder` — awesome prints it; ux-overhaul P1-9 added
  ours after the audit) and row height (36px pinned in CSS).
- **Kept deliberately (speced for a future change if ever wanted)**:
  duration format `2.4s` vs awesome's `2s 400ms`; retry-marker
  placement (inline before the name vs right meta zone); ~30px indent
  step vs awesome's ~20px; the selected-row left accent stripe (ours is
  the ux-overhaul P1-5 leaf-only selection band); filter-chip zero
  counts and search placeholder copy. These are the redesign's settled
  decisions, reviewed and kept.
