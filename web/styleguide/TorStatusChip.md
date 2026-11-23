# TorStatusChip

The filled status capsule — the status as a word in a tinted pill.

## When to use it

Lists where the status is a first-class column.

## When NOT to use it

Dense rows and meta lines (`TorStatusLabel`); the compact tier's
letter glyph (`TorStatusLetter`); counts by status (`TorCounterBar`).

## The API

| Prop | Type | Default | Meaning |
|---|---|---|---|
| `status` | `string` | required | the wire status (`failed`, `passed`…) |
| `compact` | `boolean` | `false` | the tighter row variant |

## The contract

- The word comes from the one status palette — never hand-spelled.
