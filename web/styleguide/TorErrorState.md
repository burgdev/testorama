# TorErrorState

The page state ladder's ERROR rung — a failed surface, `role="alert"`,
the reason and the retry verb.

## When to use it

A page-level fetch failure.

## When NOT to use it

Row-level or field-level errors (inline marks); absent resources are
`TorResourceState`.

## The API

| Prop | Type | Default | Meaning |
|---|---|---|---|
| `message` | `string` | required | what failed ("Test runs did not load") |
| `guidance` | `string` | — | the next step |

Emits `retry`.

## The contract

- Errors are never swallowed: the reason renders, retry is a verb.
