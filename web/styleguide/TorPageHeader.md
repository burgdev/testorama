# TorPageHeader

The page header of the List, the Board and the Settings family
(add-ui-page-anatomy, design 1 and 2): one `<header>` with exactly one
h1 at the page-title rule, the count line under it, the actions on the
count line at the right, the description on one line under the title
row. Cut from the List master
(`TestRunsView.vue`'s `.head`, `.title`, `.subtitle`, `.actions`).

## When to use it

A page whose archetype is a List (Test runs, Milestones, Projects,
Dashboards-manage, the dashboards landing with no board, Storage,
Space), the Board, and a Settings-family page (Settings,
Preferences): the page name is the h1, the total is the count.

## When NOT to use it

A pane's title is `TorPaneHeader` (the Workspace's left and right
panes, a Settings topic); an entity's own page is `TorDetailHeader`.
A view never writes its own page-title rule (L27).

## The API

| Prop | Type | Default | Meaning |
|---|---|---|---|
| `title` | `string` | required | the page name (sentence case) |
| `count` | `{ n: number; noun: string }` | none | "7 test runs": the SINGULAR noun, pluralized by the one helper `pluralize(n, noun)` (`lib/plural.ts`) |
| `meta` | `MetaLineItem[]` | none | the facts after the count (a `TorMetaLine` pass-through: "2 open", "2 suggested"), separated by the separator law |
| `level` | `1 \| 2` | `1` | h1 by default; 2 changes the element only (the rule stays the page-title rule) |
| `counting` | `boolean` | `false` | the count is not read yet: one block holds the count line's height, so nothing under the header moves when the number lands. The host passes no `count` until its read has answered (a passed one is drawn) |
| `unread` | `boolean` | `false` | no count because the first read FAILED: the line's place stays held at its height, empty (no block, no meta), so the error state lands where the rows go and nothing above it moves |
| `oneRow` | `boolean` | `false` | below 1024 the title and the actions share one row and the count line stands under both (see "One row below 1024") |

| Slot | Meaning |
|---|---|
| `nav` | above the title: the Board's tab strip |
| `actions` | the primary action first, then `TorToolbarMore`; right-aligned, on the count line; wraps under the title below 1024 (beside the title with `oneRow`) |
| `description` | one line under the title row, the header's full width, ellipsized at a readable measure; when the text cuts (measured), a "?" trigger opens the whole sentence in a `TorPopover` |

The root is a `<header>`; the host's `data-testid` and attributes land
on it. The actions container is a `role="toolbar"` named
"<title> toolbar" (the List master's own name, derived).

## What it owns

- **The page-title rule**: `--tor-text-xl` / 600 / `--tor-tracking-tight`,
  one line, ellipsized; the full text rides `title` only while it is
  cut. No other file copies the rule (L27).
- **The count line**: `--tor-text-sm` on `--color-text-secondary` with
  `.tor-nums`, two pixels under the title (the master's `.subtitle`
  margin). The count comes first, then the breakdown (design 5).
- **The order**: the title, the count line, the actions at the count
  line's right, the description row under both. The title row is
  `align-items: flex-end` and the count line ends the text block, so
  that is the line the actions bottom-align with; the description row
  is the row's sibling inside the header, never a line of the text
  block (a description inside it dropped the actions onto the
  description line: the opus UI review's F4).
- **The spacing below the header**: `--tor-space-4` (the List master's
  page gap, `TestRunsView.vue`'s `.testruns`). The header owns it: a
  page that stacks its rows with a gap sets none between the header
  and the row under it.
- **The actions below 1024**: the row turns to a column, the actions
  sit under the title, right-aligned, the title keeps its whole line
  (the phone scenario), and the description row follows under them.
  The breakpoint is the house 1023 line (L8).

## One row below 1024

`oneRow` is for a list whose first row matters more than a second head
line: the title and the actions share one wrapping row, the actions at
its right, and the count line stands under both across the full width.
Actions that do not fit beside the title wrap under it, still at the
right; a title wider than the page ends in an ellipsis. The count line
takes no part in the fit, so a count that changes while the list loads
("loading 1,000 of 4,000") moves neither the title nor the actions.
From 1024 up the prop changes nothing.

The Test runs list passes it, and it alone. Test cases and Defects
have the form already; every other page keeps the actions under the
title until a change gives it the prop.

## Do / don't

- **Do**: pass the singular noun (`{ n: 1, noun: 'milestone' }` reads
  "1 milestone"; `{ n: 0, noun: 'test run' }` reads "0 test runs", and
  the count line stays on an empty page: the List's empty state keeps
  the count).
- **Do**: put the primary action first in `actions`, then the one
  `TorToolbarMore` (the slot brings the menu; the header renders none
  of its own, L33).
- **Don't**: copy the title rule into a view, type a count with
  `{{ n }}` and a hand plural, or add a gap of your own under the
  header.
- **Don't**: put the Board's Edit in `actions`: the Board's header has
  no actions slot (the one Edit is the strip's, design 1).
