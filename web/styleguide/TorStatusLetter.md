# TorStatusLetter

The compact tier's status glyph — one letter in the status hue, the
full word in the `aria-label` (never color alone).

## When to use it

The ≤640 report surfaces where a chip does not fit.

## When NOT to use it

Wide tiers (`TorStatusChip` / `TorStatusLabel`).

## The API

| Prop | Type | Default | Meaning |
|---|---|---|---|
| `status` | `string` | required | the wire status |

## The contract

- The letter IS the glyph; unknown statuses read `U`, never a blank.
