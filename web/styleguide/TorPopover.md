# TorPopover

The one popover engine (over Naive's `NPopover` — already installed,
already themed): positioning, flip and viewport clamp are Naive's; the
wrapper adds everything Naive leaves to the caller. Replaces the 18
hand-rolled popovers and `DefectTooltip`'s engine as the zones migrate.

## When to use it

Any click-outside surface: entity cards, menus, pickers, info
popovers. The entity card (S3) rides it.

## When NOT to use it

Dialogs with forms (`TorDialog`, S-N), URL-backed sheets
(`TorSheet`/`TorFullscreen`, S-N), tooltips that are pure hover text
on Allure-owned report surfaces (the embedded viewer owns its own).

## The API

| Prop | Type | Default | Meaning |
|---|---|---|---|
| `open` | `boolean` (v-model) | required | the controlled show |
| `trigger` | `'click' \| 'hover-click' \| 'manual'` | `'click'` | click toggles · hover previews + click pins · manual is v-model only |
| `placement` | `PopoverPlacement` | `'bottom-start'` | Naive's placement |
| `kind` | `'dialog' \| 'menu' \| 'listbox'` | `'dialog'` | the panel's role |
| `label` | `string` | required | the panel's accessible name |
| `width` | `number` | — | fixed panel width, clamped `min(W, 100vw - 16px)` (cards pass 340) |
| `disabled` | `boolean` | `false` | the trigger does nothing |

The trigger slot receives `{ props, open }` — `v-bind="props"` wires
the identity, `aria-expanded`/`aria-haspopup`/`aria-controls` AND the
mode's own event handlers. The default slot is the panel content.

## The contract (what the wrapper owns)

- Naive motion is OFF (`:animated="false"`); the panel animates with
  the `tor-pop` token preset (200ms in, 120ms opacity-only out) —
  reduced motion covers it through the token block (L10).
- The teleport target is the popover's OWN layer container, always —
  including one opened inside a modal layer or another popover (M3a,
  amended by the S2 opus review: the panel in the parent's container
  left the popover's own container empty, so pointerdowns inside the
  panel read as outside). It is still the parent layer's CHILD for the
  sibling/parent rules, and the inert rule exempts its container (a
  non-modal container above the top modal is never inert).
- Esc closes and focus returns to the trigger — through the layer
  stack's ONE capture-phase listener; the stack marks the Esc consumed
  (`preventDefault`) so legacy bubbling handlers do not double-fire.
- Outside `pointerdown` closes — ONE document listener for the whole
  app (module-scope registry, shared by every instance), registered
  only while a popover is open; a pointerdown inside a DESCENDANT
  layer's panel is not outside.
- Siblings replace (same layer parent), children nest (a picker inside
  a card stays while the card stays); closing a parent closes children
  first.
- Route change closes it (the transient close in the binding's
  `afterEach` — no router import here).
- `visualViewport` rule: a WIDTH change closes; height-only or scale
  changes reposition (the soft keyboard never closes your picker).
- Menu/listbox arrow roving is NOT here — pickers keep their own
  roving and adopt only the open/close/outside/Esc core.

## Do / don't

- **Do**: bind the trigger slot props verbatim —
  `<button v-bind="props" type="button">`. Never add your own
  `@click` beside them (or `@pointerenter` on a hover-click trigger):
  Vue merges the two into an array and naive-ui calls it as a
  function, so the click throws before either handler runs. A dev
  build warns once per popover; watch the open state instead.
- **Do**: give every panel a `label` (its `aria-label`).
- **Don't**: add your own Esc handler (L15), your own document
  pointerdown listener (L4), or your own keyframes (L12).
- **Don't**: use it for modal forms — that is `TorDialog` (rung 4).
