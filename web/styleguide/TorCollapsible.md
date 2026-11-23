# TorCollapsible

The one fold — a titled section that opens and closes; the report's
summary folds' grammar.

## When to use it

Metadata folds, globals folds — panels whose content is secondary to
the scansion.

## When NOT to use it

Overlays (the ladder: dialogs/sheets/popovers own Esc); details that
are primary content.

## The API

| Prop | Type | Default | Meaning |
|---|---|---|---|
| `title` | `string` | required | the section label |
| `count` | `number` | — | the optional badge |
| `open` | `boolean` | `false` | the default state (uncontrolled) |

Slots: default (body), `head` (trailing head content).

## The contract

- The header is the whole click target (`aria-expanded` +
  `aria-controls`, Enter/Space native).
- The closed body leaves the tab order AND the a11y tree (inert +
  delayed visibility) while keeping its geometry.
