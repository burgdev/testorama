# Query builder v2: grouped facet dropdowns, chained builder, templates on top, group-by + latest-per-group

## Why

The current filter builder works well (user: "already very good") but
needs: direct dropdown entry (no plus-first), grouped first-level lists,
context-aware comparator/value selection with auto-`in`, saved templates
selectable on top, ad-hoc groups, and result grouping with latest-per-
group. (User decision 2026-11 — verbatim UX spec below.)

## The builder UX (user's spec, verbatim semantics)

Target query shape: `label.serial in [SN0030, SN0045] and
label.platform == elara900`

1. **Direct dropdown**: clicking into an empty filter opens the first
   list immediately (the + button stays as an alternative entry).
2. **First list GROUPED**: label / variables / environment / build /
   … (groups from the project's label-kind registry + property kinds).
3. **Second level**: all kinds in the chosen group, searchable, click
   to pick (→ `label.serial`).
4. **Comparator dropdown**: per kind — multi-select of values switches
   the comparator to `in` automatically; scalar-only comparators
   (`>`, `<`, ranges) disabled for non-numeric kinds.
5. **Value dropdown**: actual observed values for the chosen kind
   (the existing suggestion surface: key|operator|value kinds), multi-
   select for `in`; values always removable.
6. **AND/OR chaining**: after a term, pick the connector, start again.
7. **Templates on top**: saved filters (now groupable — see
   add-project-properties) selectable as a starting point at the top of
   the builder; the current query savable with a name from the builder.
8. **Ad-hoc groups**: regroup/rename groups for THIS query on the fly
   (session-local; persisting is an explicit save action).

## Result grouping (new query surface)

- `group_by=<kind>` on the results/testruns lists: rows grouped by the
  chosen kind with collapsible group headers + per-group counts.
- **Latest-per-group**: `latest_per_group=1` — collapse each group to
  its newest row (e.g. one row per device serial, per platform) — the
  "just the last for each group" ask. Composable with filters; the
  CSV export respects it.

## Impact

- Backend: query surface (group_by + latest_per_group params, grouped
  suggestions), saved-filter groups column (rides add-project-properties).
- Web: the builder component (big slice — the web lane), list group
  rendering. TUI later (`:`-commands can reuse the backend params).
