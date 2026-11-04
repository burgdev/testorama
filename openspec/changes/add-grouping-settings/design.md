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

## Risks / Trade-offs

- Existing installs seeing fewer tabs by default — acceptable: the
  setting is one PATCH away; docs row shows the accepted values.
- Settings-plane surface growth — rides the existing key registry
  (grouping_options already declared); no schema bump.
