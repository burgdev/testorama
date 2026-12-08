# TorFilterBar

The filter rows of the List and the Workspace (add-ui-page-anatomy,
design 1 and 2), in the report's order: SEARCH, then QUICK, then
STATUS (`TestRunReportView.vue`'s `rp-controls`). Cut from the
Workspace master.

## When to use it

Every surface with a filter: a List (Test runs: D1 moves the filter
out of the shell's top bar into the page's bar), a Workspace (the
report, Cases, Defects, the compare modes), the Board (the
`DashboardFilterBar` sits inside it as the search row).

## When NOT to use it

The edit surface's own pickers (`DashboardSettingsPanel.vue`,
`WidgetConfigPanel.vue`: a panel's search and a widget picker, L28's
licensed sites) and `CompareFilterBar` (it filters pairs by transition,
not a `TorFilter` grammar: a kept file, design 9).

## The API

| Slot | Meaning |
|---|---|
| `search` | EXACTLY one `TorFilter` (L29). The host places it: `ui/` never imports a filter (L5: `TorFilter` is `components/filter/`) |
| `quick` | the quick chips (`TorFilterQuickChips` or the surface's quick row); the Board's and Cases' "Group by: Flat" control rides here |
| `status` | `TorStatusCounts` |

| Prop | Type | Default | Meaning |
|---|---|---|---|
| `label` | `string` | none | the search landmark's accessible name (`role="search"`): set it when a page carries two bars |

An empty slot renders no row: a List with no counts shows the search
row and the body follows.

The styleguide's search and quick rows are stand-ins, and its note
says so: `TorFilter` and `TorFilterQuickChips` read the store and the
API, so the pure section cannot render them. The chip stand-in copies
the real chip (the quick-height token, its resting tokens: the raised
surface, the default border, the secondary ink; the pressed accent
fill with the leading check: never colour alone).

## What it owns

- **The search row**: `--tor-control-h` (the one-height law, 32px) at
  `--tor-filter-gap`, wrapped in `role="search"`; the rows sit
  `--tor-space-2` apart, and `--tor-space-3` apart under a coarse
  pointer (`(pointer: coarse)`): a row's `.tor-hit` controls draw 44px
  bands over 32px boxes and a touch strip owns that reach as padding,
  so at the fine gap two rows' bands would overlap
  (unify-defects-runs-anatomy, M3).
- **The order**: search, quick, status, as siblings.
- **Below 1024** (the house 1023 line, L8): the quick and status rows
  wrap per the filter geometry, each wrapped chip line
  `--tor-filter-line` tall (the token height plus the gap).
- **L29 in dev**: the bar counts the `TorFilter` components its search
  slot renders and warns when there is more than one. The law itself is
  the scan (`designSystemLaw`'s tag-stack walk); this is its dev-time
  echo.

## What the host owns

The bar's chrome: the report's sticky, raised, ruled `rp-controls` is
the report's because its list scrolls under it. The primitive paints
no surface and no rule.

## Do / don't

- **Do**: one `TorFilter` in `search`, bound to the route's `filter`
  and `?saved=` through the view's own query patch (the Test runs
  mount, task 1.3).
- **Do**: put the Group by control in `quick`, reading "Group by: Flat"
  or "Group by: By package" (design 5); never in the pane head.
- **Do**: open the grouping picker UNDER ITS TRIGGER
  (`placement="bottom-start"`, improve-dashboards-2 R6.3) — its start
  edge at the trigger's, flipping at the viewport's edge; never over
  the sidebar.
- **Don't**: render a second filter in the bar, or a `TorFilter`
  outside one (the shell's top bar is no exception: P removes it).
- **Don't**: write the rows' heights by hand: the search row is the
  control height, the chip lines the filter line.
