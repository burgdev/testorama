# TorSkeleton

The page state ladder's LOADING rung: a placeholder in the shape of
what comes (`base.css`'s `.tor-shimmer` carrier: one fill, one loop, no
private copy, L12).

## When to use it

A place that waits for its first read: a list's rows, a pane, a card,
a board.

## When NOT to use it

Refreshes of already-painted data (keep the stale paint); short
inline waits (a button's own spinner); a count line or a status pill's
number (the headers' `counting` and `TorStatusCount` hold those).

## The API

| Prop | Type | Default | Meaning |
|---|---|---|---|
| `shape` | `'table' \| 'rows' \| 'detail' \| 'lines' \| 'board' \| 'cards'` | `table` | what comes |
| `rows` | `number` | `8` | the row, line or card count of `table`, `rows`, `lines` and `cards`: the host's constant (short panels pass 3 or 6), never a total read from the data to come |
| `titled` | `boolean` | `true` | `board` alone: `false` leaves the title out, for a board whose head is drawn while its widgets are read |

| Shape | Draws | For |
|---|---|---|
| `table` | six columns under a head row at 1024 and up; the `rows` form below, by CSS alone | the full-page Lists |
| `rows` | a round mark, a long line over a short one, at the list row's height (45 under a coarse pointer) | a list in a pane (Test cases, Defects), or one with no columns (a space's members) |
| `detail` | a title, a line of facts, three sections of lines | a test case page, a defect, an unread run's overview |
| `lines` | text lines | a card, a description, a form, a Settings section whose project or space is unread |
| `board` | a title and four cards | a dashboard, from the dashboards' address to its widgets |
| `cards` | a grid of card frames in the cards' columns (280px floor), each with three bars | the Projects cards from 1024 up (the host passes `table` below, which draws rows) |

## The contract

- The blocks are `aria-hidden`; beside them stands the word "Loading…"
  for a screen reader, inside a region with `aria-busy` that is not
  live: nothing is announced on its own.
- No live dot: the dot says live.
- The fill and the shimmer are `.tor-shimmer`'s
  (`--color-border-default`), off under reduced motion. A wearer sets
  its size and its radius, never a fill: a scoped fill beats the class.

## What stands while a list is read

- Nothing is said before it is read: no count, no "0", no "none", no
  "No … yet". A failed first read is the error state's, never a zero.
- The head is there from the first frame (title, verbs, filter); the
  header's `counting` holds the count line, and the placeholder stands
  where the rows go.
