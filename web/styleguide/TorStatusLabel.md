# TorStatusLabel

The status as a dot and a word, no fill and no border. It is the form of a
status in a row.

## When to use it

Every test status or verdict in a row of a list or a table, a milestone's
verdict included; meta lines.

## When NOT to use it

The head of a page, a pane or a card (`TorStatusChip`); counts
(`TorCounterBar`).

## The API

| Prop | Type | Default | Meaning |
|---|---|---|---|
| `status` | `string` | required | the wire status |
| `label` | `string` | palette | an override word |

## The contract

- Hue + word together (never color alone).
- `no-results` is no status: a muted word and a hollow dot. Nothing measured
  takes it.
