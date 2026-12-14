# TorCounterBar

The run totals row — ONE line of status chips per run/group: the
counts group (`TorStatusCounts`) plus this wrapper's own vocabulary:
the counts sentence for screen readers, the flaky chip OUTSIDE the
group (flaky is not a status), and the live-patch flash.

## When to use it

Anywhere a run's (or group's) verdict counts render as a row.

## When NOT to use it

Stats blocks without flaky/flash (`TorStatusCounts` directly).

## The API

| Prop | Type | Default | Meaning |
|---|---|---|---|
| `counts` | `StatusCounts` | required | the seven-field counts object |
| `flash` | `number` | `0` | the live-patch sequence (mount value never flashes) |

## The contract

- Worst-first; tabular figures; zero counters render no chip; Total
  leads in the neutral capsule (never a status fill).
- Flaky rides outside the group as the amber annotation with its bomb
  glyph — never a sixth status.
