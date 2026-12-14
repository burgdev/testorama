# TorStatusCount

ONE status chip — the filled capsule with the Allure status glyph in
the fixed square icon box plus the count numeral; `TorStatusCounts`
composes its row from these.

## When to use it

Alone inside a slotted host (the filter rows wrap these in their own
buttons).

## When NOT to use it

Standalone rows (`TorStatusCounts`); run rows (`TorCounterBar`).

## The API

| Prop | Type | Default | Meaning |
|---|---|---|---|
| `status` | `TorStatusKey` | required | the status (or `total`) |
| `count` | `number` | required | the numeral |
| `variant` | `'chip' \| 'stat'` | `chip` | the anatomy |
| `name` | `'show' \| 'auto' \| 'hide'` | `auto` | read by the GROUP |

## The contract

- The full figure stays SR-readable even at the compact rung.
