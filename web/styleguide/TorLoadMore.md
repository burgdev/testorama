# TorLoadMore

The pager footer — one copy for every "load more" surface (the ~20
hand-rolled footers with five copy variants migrate onto it in phase
E).

## When to use it

Any paged list footer (runs, cases, defects registry, activity,
changelog).

## When NOT to use it

Windowed infinite scroll is `add-web-scale`'s question — the button
stays the keyboard and AT path if windowing lands.

## The API

| Prop | Type | Default | Meaning |
|---|---|---|---|
| `shown` | `number` | required | how many items are rendered now |
| `total` | `number` | required | the full count (equal ⇒ the footer is gone) |
| `loading` | `boolean` | `false` | a page is in flight |
| `error` | `string \| null` | `null` | the failed page's reason (drives the retry row) |
| `label` | `string` | `'Load more'` | the verb (e.g. "Load older runs") |

Emits `load-more` and `retry`.

## The contract

- A ghost "Load more" + the mono counter "120 of 4,812"
  (`.tor-nums` + `toLocaleString`).
- While loading the LABEL STAYS and a 12px spinner fades in at the
  leading edge — never a text swap to "loading…".
- Errors read "Did not load. <reason>. Retry" with the retry inline —
  errors are never swallowed.
- Everything loads ⇒ the footer disappears.

## Do / don't

- **Do**: hand the component your real `total` — the counter is the
  honesty line.
- **Don't**: write your own pager copy ("load more pages", "More (N of
  M)") — sentence case "Load more" is the one spelling.
