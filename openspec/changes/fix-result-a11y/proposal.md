# The result view reads no serious accessibility finding

## Why

The UX review of 2026-12-25, entry UX33, "Axe on the result view and its
neighbours", and row 4 of the UX queue: three serious rules open on a test
opened in the report, on the external page and on the test case page. The entry
carries no words of the owner to quote.

Measured again on `main` `706fa53f`, with axe over a test opened in the report,
the external page and the test case page, at 1440 and 390, in both themes:

| Rule, impact | Where | Since |
|---|---|---|
| `label-content-name-mismatch`, serious | the last-runs cells (History, external, test case page) | 2026-11-09 |
| `label-content-name-mismatch`, serious | the attempt count toggle of a History row | 2026-11-13 |
| `label-content-name-mismatch`, serious | the report's back verb over a picked defect | 2026-12-10 |
| `aria-prohibited-attr`, serious | the status marks of History and Retries rows | 2026-11-03 |
| `nested-interactive`, serious | a suggestion row on Defects: Confirm inside the row's button | 2026-11-19 |

All five are older than the landings of 2026-12-26.

The review named two more, `nested-interactive` on the error item's head and
`aria-hidden-focus` on its caret. Neither fires on `706fa53f`:
`improve-test-view-steps-attachments` replaced the caret's button with a glyph.
This change keeps them cured with a cell.

## What Changes

Names and roles, and one control moved out of another. No pixel moves.

1. A last-runs cell's accessible name starts with the words the cell shows.
2. A History row's count toggle is named from its shown count.
3. A status mark in History and Retries is an image named by its status.
4. A suggestion row's Confirm stands beside the row's button.
5. The report's back verb holds its shown word in its name.

## Capabilities

Added to `web-ui-reports`: "The result view reads no serious accessibility
finding". No requirement the test view's parts wrote covers names and roles
across the view's tabs, so it is ADDED and none is modified.

## Impact

- `web/`: four source files. No API, server, CLI, database or docs change (no
  guide names these controls by their accessible names).
- Returned, not this change: the shell's and the sheet bar's landmarks and the
  external page's nested `main` (moderate; UX33's cure names the last two), the
  moderate `heading-order` findings, and the markdown editor's hidden file input
  (critical, in UX33's table; queued as an XS micro). So the test case page still
  reads that one critical finding.

## The small class's entry list (A20)

- Ten files in all, three of them under `openspec/`, tests counted: the list is
  in `tasks.md`, "The files".
- No migration, route, field, permission or format change, no security surface,
  no new screen or control.
