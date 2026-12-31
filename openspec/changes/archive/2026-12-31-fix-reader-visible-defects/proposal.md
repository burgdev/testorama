# Proposal: fix-reader-visible-defects

## Why

One class: defects a reader can see on the report and the defects pages (and three
surfaces beside them), found on `main` by the reviews of the last two days, each older
than the change under review, each queued and none cured. The owner's order of
2026-12-31, verbatim: "4." (the queue's fourth entry, this batch). A16 combines like items
into one proposal and one spec with a section per item.

Nine items came in. Each was measured on `main` `b46995f5` before a word of its cure was
written. Eight stand; one (the report's tab strip) is no defect on `main` and returns.

| Item | What the reader meets |
|---|---|
| 1 | "Flaky" on a clean run prints `node "" matches no results under group_by=suite with this filter`, over all the rows it should have removed |
| 2 | A base picked from a later page is named by the trigger and missing from its own menu |
| 3 | A search that matches nothing reads "No open defects" beside "Open 4" |
| 4 | A `?q=` link narrows Defects with no word in the bar, and no way to take it off |
| 5 | With a mouse, the quick filter's key field is 18 px wide from 1024 up |
| 6 | The property keys table is cut at 1024, its verbs out of the card |
| 7 | Space on a wide grouped run scrolls the page; on every other run row it opens the run |
| 9 | A letter pressed just after a tap closes a filter panel is dropped |

## What changes

- **The tree's root always answers** (item 1). A root with no matching row is an empty level
  with status 200, no longer a 404. The tree says "No results match: clear a filter or the
  search." and the reader's open groups come back with the rows.
- **The base menu lists every base the page has read** (item 2), the current one marked.
- **The Overview says "No open defect matches."** under a search or a filter (item 3), and
  claims neither a page of a whole nor an oldest defect it cannot know.
- **`?q=` becomes a term of the one bar** (item 4): the link reads as `title~='…'`, a chip that
  comes off like any other.
- **The key field has a line of its own** from 1024 up (item 5).
- **The property keys table follows its own room** (item 6), the rule four tables already have.
- **Space opens a run in every form of the list** (item 7).
- **The letters are live from the tap that closes a panel** (item 9), not from the end of its fade.

## Impact

- Specs: `api-query`, `web-ui-reports`, `web-ui-compare`, `web-ui-shell`, `web-ui-dashboards`
  (each ADDED); `web-ui-defects` (two MODIFIED, one ADDED); `design-system` (one MODIFIED).
- **One contract change**: `GET …/tree` at the root answers 200 with no children where it
  answered 404 `tree-node-not-found`. A named node and an unknown test run still answer 404.
- No migration, no new route, no new field, no new control, no new token.
- Four lots: ten files or fewer each, save lot 1 at eleven (its second OpenAPI file is a generated copy of the first); the order and the shared files are in `design.md`.

## Not in this change

- Item 8, the report's tab strip: closed by measurement (`design.md`, "Returned").
- The `search` prop of `RegistryLane`, fed the empty string, and the report's `defectSearch`: tooling,
  returned.
- A hidden run opened by Enter or Space from the flat table or the narrow rows loses `?show=hidden`:
  returned to the queue.
