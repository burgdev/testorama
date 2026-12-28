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
| `count` | `number` | none | the numeral; absent: not read, never drawn as 0 |
| `unread` | `boolean` | `false` | no number because the read FAILED: no block, no "loading" |
| `variant` | `'chip' \| 'stat'` | `chip` | the anatomy |
| `name` | `'show' \| 'auto' \| 'hide'` | `auto` | read by the GROUP |

## The contract

- The full figure stays SR-readable even at the compact rung.
- Without a number the pill keeps its hue and its icon, a short
  `.tor-shimmer` block stands where the number comes, and its name is
  "Failed, loading" (the status's own word). The host disables the
  control around it, so it dims and takes no click. A read number of 0
  says "0".
