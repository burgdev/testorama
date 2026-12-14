# TorEmptyState

The page state ladder's EMPTY rung — a whole surface with nothing to
show (watermark + title + optional hint).

## When to use it

A list or page whose data loaded and is empty.

## When NOT to use it

A quiet fact inside a panel is `.tor-empty-note` (the rung BELOW);
a failed load is `TorErrorState`; a not-yet-load is `TorSkeleton`.

## The API

| Prop | Type | Default | Meaning |
|---|---|---|---|
| `title` | `string` | required | the headline ("No test runs yet") |
| `hint` | `string` | — | the guidance sentence |
| `block` | `boolean` | `false` | the body and the default slot span the state's whole content width (the create-flow List: a picker in the slot lays its cards out over the frame instead of shrinking to its own content; the title and the hint stay centered copy) |

Emits `retry` when a retry affordance makes sense.

## The contract

- Title in sentence case; the hint says what to DO next, once.
- The default slot is a centered row: a verb link, a button. `block` is
  for the zero-row List whose empty state IS the create flow (the
  dashboards landing and its manage twin, the page anatomy's design 9):
  off by default, every other empty state renders as before.
