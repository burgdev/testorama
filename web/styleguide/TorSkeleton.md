# TorSkeleton

The page state ladder's LOADING rung — the shimmer skeleton
(`base.css`'s `.tor-shimmer` carrier; no private keyframes, L12).

## When to use it

A surface that is fetching its first paint.

## When NOT to use it

Refreshes of already-painted data (keep the stale paint); short
inline waits (a button's own spinner).

## The API

| Prop | Type | Default | Meaning |
|---|---|---|---|
| `rows` | `number` | `8` | the row count (short panels pass 3) |

## The contract

- `aria-hidden` — a skeleton never announces itself.
- The shimmer is the one ambient carrier (base.css), off under
  reduced motion.
