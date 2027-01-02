# Proposal: fix-filter-card-and-chrome-rest

## Why

One class: small web defects, each a few lines, left in the queue by `fix-touch-floors-rest`,
`fix-reader-visible-defects` and `fix-touch-rest`. A16 combines them into one proposal and one spec with a
section per item. Each was reproduced on a server built from `main` `bbd86d21`, and each cure was tried on a
built prototype.

| Item | What the reader meets | Where | From |
|---|---|---|---|
| 1 | In the filter's dialog a condition's card stays open while something else edits the filter, and then writes to a neighbour: "Remove condition" on `branch==main` takes `branch==dev` out | every host that holds a draft: the dialog, a board's pinned filter; 390 and 1440 | `recheck-fix-touch-floors-rest-lot3`, ruling 2: `fix-filter-card-stale-address` |
| 2 | Nothing: a local name hides a computed one in the Defects page's code | none | `code-review-fix-reader-visible-defects-lot2`: "Micro queue: `pagerTotal`'s local `narrowed`" |
| 3 | Nothing: a comment names an address key that is retired | none | the same line: "The `(?q=)` comment on `RegistryLane`'s `update:search`" |
| 4 | The help dialogs' lower corners are square over the panel's rounded border; the "Discard changes?" strip's too | 641 px and up, both themes | `recheck-fix-ci-journey-shards-and-cases-budget`, its queue line |
| 5 | The compare's base menu ends below a short screen, with the default base in the part that is cut | 320x568, 568x320, 844x390 | `ui-review-fix-touch-rest-lot2`, P2 |
| 6 | In the board editor a screen reader's headings jump from level 1 to level 3 | 641 px and up | `code-review-fix-touch-floors-settings-lot2` and later axe lists |
| 7 | On a phone a milestone's name shrinks to one letter, or to nothing, beside its verdict and "released" | 320 to 390 | the queue, 2026-12-29, `refine-shell-and-tables` lot 3 |
| 8 | In the report's tag menu a failed load is drawn and not said aloud | every width | `code-review-improve-web-performance-lot2`, Q1 |

## What changes

- **An open condition card follows its condition** (item 1), by place and by content, and closes when the
  condition is gone or the filter is replaced from outside.
- **The last part of a dialog wears the panel's corners** (item 4).
- **The base menu ends on the screen** wherever its trigger's foot stands in the upper half (item 5), in the three modes.
- **The editor's two panels are headed at level 2** (item 6): the settings panel and, pulled in, the widget's.
- **On a phone a milestone's lifecycle word stands on the row's second line** (item 7), so the name has room.
- **A failed tag load is said aloud** while the menu is open (item 8).
- A rename and a comment (items 2 and 3) that no reader sees.

## Impact

- Specs: ADDED in `web-ui-query-builder`, `web-ui-reports`, `web-ui-dashboards`, `web-ui-shell` and
  `design-system`; MODIFIED: "The base menu opens on the screen, at its mark" (`web-ui-compare`) and
  "TorListRow" (`design-system`, its narrow form's one exception).
- No migration, route, field, permission, dependency, token or new control.
- Three lots on disjoint files, 5, 8 and 7 files (`design.md`, "The lots").

## Pulled in

Each has the cause and the file of its item: the widget panel's heading (item 6); the "Discard changes?"
strip's corners (item 4); the Matrix menu's inner list (item 5); a milestone's rename field, 18 px wide on a
phone (item 7).

## Not in this change

Returned to the queue, each with its reason in `design.md`, "Returned": the filter's selection that names
places; the grip's Up arrow on a row of one condition; `RegistryLane`'s `search` prop.
