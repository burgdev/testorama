# TUI v2: k9s-style — command mode, search, mouse, wizard, steps & attachments

## Why

User feedback on slice 1 (2026-11, verbatim decisions): arrows broken
(up/down do nothing — j/k only); want k9s-like vim interface (`:` command
mode, `/` search); no live-feed pane needed; mouse support; no required
-a/-p flags (pick interactively at startup, `:projects` to switch);
`:testruns`/`:runs`, `:testcases`/`:cases`, `:settings`, `:dashboards`;
proper steps rendering; attachments open in $EDITOR.

## What changes (internal/tui rewrite of the interaction layer; API unchanged)

### Input

- Arrows AND j/k everywhere (the slice-1 bug: arrows unmapped); g/G,
  enter, esc, `?` help; `/` filter-as-you-type on the current table
  (name/ref/verdict match); `:` command mode with completion + history:
  `:projects` `:runs|:testruns` `:cases|:testcases` `:settings`
  `:dashboards` `:q`; n/N within search.
- Mouse: enable cell-motion; wheel scrolls, click selects/activates,
  click on header sorts.

### Startup wizard + navigation model

- Missing `-a` → input prompt (URL remembered per session); missing
  `-p` → project picker (list from the API, `/` filters); both flags
  still work for scripts. Project switch via `:projects` re-roots every
  view.
- Views: runs (default), cases, case detail (history), run detail,
  result detail (below), settings (connection + theme + keybindings
  display), dashboards (placeholder pane, metric charts later).

### Result detail (the "properly show steps" ask)

- Steps tree: all three stage groups (SET UP / TEST BODY / TEAR DOWN)
  with timing, status icons, expand/collapse (enter/space), parameters,
  error blocks; metadata rows; history strip (prev verdicts).
- Attachments: list with size/type; `o` (or enter) downloads via the
  existing attachments API to a temp file and opens `$EDITOR`
  (fallback `$PAGER`; images/binaries → `xdg-open` if present, else the
  path is printed). `$EDITOR` runs with the TUI suspended (tea.Exec).

### Presentation

- Status overlay/legend with symbols + counts (user's pattern):
  `✓ 9  ✗ 2  ✱ 1  ↷ 1` — coherent set across passed/failed/broken/
  skipped + flaky/retry/new/known; colors from the shared palette,
  readable in both themes.
- The live-feed pane is REMOVED (SSE still silently ticks the runs
  table; no dedicated pane). Known-later nits from slice 1 ride along
  if touched.

## Impact

- Zone: internal/tui/**, internal/commands/full/tui{,_test}.go, docs/
  how-to/tui-dashboard.md. API: none (all endpoints exist incl.
  attachments). Thin gate must stay green (nostyle closure).
