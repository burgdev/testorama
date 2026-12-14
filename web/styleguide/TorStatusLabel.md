# TorStatusLabel

The quiet status word — the status as a tinted text label, no fill.

## When to use it

Dense rows, meta lines, table cells where a capsule is too loud.

## When NOT to use it

A first-class status column (`TorStatusChip`); counts
(`TorCounterBar`).

## The API

| Prop | Type | Default | Meaning |
|---|---|---|---|
| `status` | `string` | required | the wire status |
| `label` | `string` | palette | an override word |

## The contract

- Hue + word together (never color alone).
