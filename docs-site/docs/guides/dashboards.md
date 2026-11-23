import Shot from '@site/src/components/Shot'

# Dashboards

Dashboards are grids of chart widgets, one JSON document per board:
the Grafana model (a 24-column grid, a widget type, a guided query).
Project dashboards are curated by maintainers for everyone; personal
dashboards belong to you alone. Three templates ship built-in
(Last test runs, Trends, Quality) and "save as" turns any of them
into your own board.

<Shot name="dashboard-board" alt="A dashboard: trend charts and KPI tiles over the project's runs">
  A dashboard: trend charts and KPI tiles over the project's runs.
</Shot>

## The builder

Open a board's **Edit** action and the grid appears: drag handles,
resize grips, and a right panel for the selected widget's
configuration (query, filters, display) or the board's settings
(name, pinned and quick filters, time range, auto-refresh, delete).
Keyboard: arrows move, Shift+arrows resize, Delete removes (with
undo), Enter configures. Ctrl+Z walks a 50-step history, Ctrl+S
saves, and leaving with unsaved changes asks first. Configuration
edits preview on the grid immediately.

<Shot name="board-edit" alt="The dashboard builder: drag handles, resize grips, the config pane">
  The builder: drag handles, resize grips, the configuration pane.
</Shot>

## Widgets

| Type | Reads |
| --- | --- |
| `verdict-trend` | pass/fail/broken/skipped counts per run |
| `counts-bar` | run or result counts grouped by any key |
| `verdict-pie` | the latest run's status mix |
| `metric-line` | a metric-history series |
| `quality-stack` | known/new/flaky counts per run |
| `kpi` | one number tile over the latest run (pass rate, new fails, ...) |

Charts that plot per-run data are clickable: click a bar and
Testorama opens that run's report. Run ids shown short (`RUN-` plus
the last 7 characters of the id) hover to the full id.

## The filter bar

One row under the tabs composes every widget's population:

- **Pinned filters** (lock glyph) are fixed by the author; viewers
  cannot remove them.
- **Quick filters** are author-declared menus over the project's
  facets.
- **+ Filter** builds an ad-hoc filter with the same chip builder the
  run list uses; in edit mode it can be pinned to the board.
- The **time range** narrows every widget's window.
- **Group by** applies a board-wide dimension: every runs-source
  counts-bar widget re-buckets to follow it (a `grouped by …` mark on
  the widget names the active dimension), while label-kind and metric
  widgets keep their own grouping. Like every selection it lives in
  the URL, and Reset clears it.

Selections live in the URL, so a filtered board is a shareable link.

## Fullscreen, TV, auto-refresh

The ⟳ control picks the cadence: Off, 30s, 1m, 5m, or On run finish.
The choice lives in the URL (`?refresh=60`), so a cadence is a shareable
link, and a finished run refreshes the board through the live event
stream even between ticks. **Fullscreen** (`⛶`) is the board's zen
mode (`?zen=1`): the app chrome strips away for a wall screen while
the surface keeps its tab strip and slim header — old `?nav=0` board
links keep working as the same mode, read in place (the address bar
keeps the alias spelling); **TV/kiosk** mode (`&tv=1`) scales the
board up 1.25×, hides interactive affordances, and auto-hides the
header until the pointer moves. Esc leaves fullscreen.

## Focus and embed

A widget's `⋯` menu offers **View larger** (one widget across the
board, Esc returns) and **Copy embed code**: a same-origin iframe for
the widget's standalone page, inheriting the board's filter grammar,
refresh cadence and theme. Embeds work on the Testorama origin (an
internal page, a plugin UI): the session cookie authenticates and
every visibility rule applies. Cross-origin embeds (Confluence, wikis)
are blocked by the content-security policy; API keys never ride URLs.

## Metric history

The numbers your tests *measure* (boot time, sensor readings, memory)
have their own page: how they ride along as attachments, the series
model, and where they surface. See [Metrics](metrics.md).

## Scoping and sharing

Personal boards are invisible to everyone else; only a maintainer
re-scopes a board between personal and project. Every mutation is
audited. A viewer's standing visibility boundary applies to every
widget query: a bounded viewer's chart never leaks a hidden run.
