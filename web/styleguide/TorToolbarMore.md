# TorToolbarMore

The compact toolbar's secondary actions behind the ⋯ trigger — the
shell's More grammar on the TorPopover engine (outside-close, Esc and
the focus return ride the layer stack).

## When to use it

A list toolbar at the compact tier with more verbs than fit.

## When NOT to use it

Primary actions (they stay inline); navigation menus (the nav's own).

## The API

| Prop | Type | Default | Meaning |
|---|---|---|---|
| `label` | `string` | required | the trigger's accessible name |
| `items` | `TorToolbarMoreItem[]` | required | verbs and toggles |
| `testid` | `string` | — | the trigger's testid |

`TorToolbarMoreItem`: `key`, `label`, `icon?`, `on?`, `disabled?`,
`title?`, `testid?`, `action()`.

## The contract

- Toggle items carry their state as the check glyph — never color
  alone.
- On a coarse pointer the trigger stands 44 wide (its `.tor-hit` band
  is already 44 high) and keeps its height, so the head's row does not
  grow.
