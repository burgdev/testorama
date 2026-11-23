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

Emits `retry` when a retry affordance makes sense.

## The contract

- Title in sentence case; the hint says what to DO next, once.
