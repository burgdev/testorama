# TorStatusCounts

The counts ROW without the run vocabulary: worst-first chips (or
Allure's stats row), Total leading, and the name ladder
(`ui/useNameFit.ts`) that fits narrow panes — 0 names+full · 1 names
off · 2 compact numerals · 3 wrap.

## When to use it

Counts rows in report and filter surfaces; interactive hosts slot
their own buttons around `TorStatusCount` children.

## When NOT to use it

Run rows with flaky/flash (`TorCounterBar`).

## The API

| Prop | Type | Default | Meaning |
|---|---|---|---|
| `counts` | `StatusCounts` | required | the counts object |
| `variant` | `'chip' \| 'stat'` | `chip` | the capsule row or the stats row |
| `name` | `'show' \| 'auto' \| 'hide'` | `auto` | the ladder's start |
| `statuses` | `TorStatusKey[]` | worst-five | which statuses render |
| `total` | `boolean` | `true` | the leading Total |
| `zero` | `'omit' \| 'show'` | `omit` | filter rows show zeros |
| `overflow` | `'wrap' \| 'scroll'` | `wrap` | the narrow answer |

## The contract

- The group owns the rung; children and slotted chips answer to it.
- The divider after Total is the stat variant's own (hides at wrap).
