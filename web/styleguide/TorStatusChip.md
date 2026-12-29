# TorStatusChip

The filled status capsule — the status as a word in a filled pill. It is the
form of a status in a head.

## When to use it

The head of a page, a pane or a card: the report's head, a detail header, an
entity card.

## When NOT to use it

A row of a list or a table, a first-class status column included, and meta
lines (`TorStatusLabel`); the compact tier's
letter glyph (`TorStatusLetter`); counts by status (`TorCounterBar`).

## The API

| Prop | Type | Default | Meaning |
|---|---|---|---|
| `status` | `string` | required | the wire status (`failed`, `passed`…) |
| `compact` | `boolean` | `false` | accepted from the heads that pass it; the pill has one size |

## The contract

- The word comes from the one status palette — never hand-spelled.
