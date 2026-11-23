# TorSplitDivider

The one split separator — the keyboard-resizable pane rule. The HOST
owns the geometry; the divider owns the interaction and the aria
triad (`min`/`max`/`now` in the view's units, px or %).

## When to use it

Any two-pane split (compare, master-detail).

## When NOT to use it

Drawers and sheets (`TorSheet`); collapsible folds (`TorCollapsible`).

## The API

| Prop | Type | Default | Meaning |
|---|---|---|---|
| `label` | `string` | required | names the pane being resized |
| `min` / `max` / `now` | `number` | required | the aria triad |
| `testid` | `string` | — | |

Emits `resize(clientX)`, `key(±1)`, `bound('min'\|'max')`, `reset`,
`dragend` — the host maps them onto ITS units.

## The contract

- Arrow keys step; Home/End hit the rails; double-click resets.
