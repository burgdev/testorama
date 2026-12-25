import Shot from '@site/src/components/Shot'

# Dashboards

Dashboards are grids of chart widgets, one JSON document per board:
the Grafana model (a 24-column grid, a widget type, a guided query).
Project dashboards are curated by maintainers for everyone; personal
dashboards belong to you alone. Three templates ship built-in
(Last test runs, Trends, Quality) and "save as" turns any of them
into your own board.

## What the section opens on

- A project with a dashboard you can see opens on it: the one you
  looked at last in this tab, else the default.
- A project with test runs and no dashboard opens on **Last test
  runs**, a read-only default view of the project's own data. Nothing
  is saved by looking at it. **Save as my dashboard** makes your
  personal copy and opens it; **New dashboard** starts another one.
- A project without test runs offers the three templates to start from.
  So does a virtual project without a dashboard.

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

A pass rate is rounded down to its one decimal: 100.0% means every
test passed.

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
- **Group by** groups the board in up to three levels: one chip per
  level (`verdict › env.os`), each chip re-picking its own dimension,
  `+` adding a level, the `x` on a chip removing it; Alt+Left and
  Alt+Right move the level you are focused on. Every runs-source
  widget follows the levels (the `grouped by …` mark names each one),
  while label-kind and metric widgets keep their own grouping. Under
  two or three levels a trend's axis names the first level as bands
  and the deeper levels inside them, and a counts bar stacks the second
  level as colored series. A `verdict` level's labels carry their
  status dot (a hollow ring for `no results`), so a column or a band
  says its verdict at a glance. The `+` also opens the saved groupings: the
  ones you starred, the last five you used (Recent) and the templates;
  a starred grouping is one click away as a quick chip on wide screens.
  An author can set the board's own default grouping in the builder's
  settings; Reset returns to it. Like every selection it lives in the
  URL, so a grouped board is a shareable link.

Selections live in the URL, so a filtered board is a shareable link.

## Switch a chart's form

Every chart widget offers more than one shape. In view mode a small
chart icon beside the widget's `...` menu — visible at rest, its
tooltip naming itself — opens the list of forms; pick one and the
chart morphs into it. What is offered depends on the
widget: a verdict trend or quality stack can be stacked bars (the
default), lines, a stacked area, steps, 100% stacked, horizontal bars
or a table; under a board grouping the same widgets offer stacked
bars, horizontal bars, 100% stacked and a table (a line across groups
sorted by size would draw a trend that does not exist). A counts bar
can be bars, horizontal bars or a donut; a metric line can be lines,
steps, bars or an area. The table form is a real table, with one
column per grouping level (on a phone the last level alone, the whole
path in its title), scrolling inside the widget. A donut's legend is
one row; point at a slice for its name under its band. A grouped bar
chart's legend is one row too; point at a bar for every series in it.
Lines, steps and areas give every series its own symbol, so a status is
never told by color alone. Charts that plot runs stay clickable in every
form: bars, points and the table's run cells open the run's report.

Your choice is yours: it is saved to your account at once (per board
and widget) and follows you to other browsers; on a shared screen or
embedded widget the author's form shows instead. An author sets a
widget's default form in Edit (Display, Form); a widget you switched
away from it carries a muted "your view" mark, and the board's Reset
returns every widget to the author's forms. The URL never carries a
form.

## Fullscreen, TV, auto-refresh

The ⟳ control picks the cadence: Off, 30s, 1m, 5m, or On run finish.
The choice lives in the URL (`?refresh=60`), so a cadence is a shareable
link, and a finished run refreshes the board through the live event
stream even between ticks. **Fullscreen** (`⛶`) is the board's zen
mode (`?zen=1`): the app chrome strips away for a wall screen while
the surface keeps its tab strip (the tabs alone — the strip's tools
step aside; the shell's "Exit zen" pill is the one exit) and slim
header — old `?nav=0` board links keep working as the same mode, read
in place (the address bar keeps the alias spelling); **TV/kiosk** mode
(`&tv=1`) scales the board up 1.25×, drops the tab strip entirely
(nobody switches boards on a wall), hides interactive affordances, and
auto-hides the header — which names the board — until the pointer
moves. Esc leaves fullscreen.

## Tabs, More, and boards

The tab strip is the quick access. Tabs that do not fit the strip
collapse behind **More**, and its count is honest: it counts the
boards you cannot see, not every board — with nothing hidden it reads
"More" alone. The board you are on always has its tab in the strip: when
it would fall behind More, the tabs before it give way so that it and its
⋯ stay whole. Each board appears once in the list under it (a pinned
board under Pinned, the rest under their scope). On a phone the board
you are on always leads the strip, the rest follow as far as they fit,
and the count names the rest.

## Focus and embed

A widget's `⋯` menu offers **View larger** (one widget across the
board, Esc returns) and **Copy embed code**: a same-origin iframe for
the widget's standalone page, inheriting the board's filter grammar,
refresh cadence and theme. Embeds work on the Testorama origin (an
internal page, a plugin UI): the session cookie authenticates and
every visibility rule applies. Cross-origin embeds (Confluence, wikis)
are blocked by the content-security policy; API keys never ride URLs.
The standalone widget page names its widget once and — opened
top-level, not inside an iframe — offers the way back: a `‹` link
naming the board that opens the board with this widget focused in
place, your filters riding along.

## Reading the numbers

A KPI tile prints its count the way the house prints numbers
("4,000"), and its as-of line reads "Latest run · 10h ago" — the
relative form in the line, the exact stamp on hover.

## Metric history

The numbers your tests *measure* (boot time, sensor readings, memory)
have their own page: how they ride along as attachments, the series
model, and where they surface. See [Metrics](metrics.md).

## Scoping and sharing

Personal boards are invisible to everyone else; only a maintainer
re-scopes a board between personal and project. Every mutation is
audited. A viewer's standing visibility boundary applies to every
widget query: a bounded viewer's chart never leaks a hidden run.
