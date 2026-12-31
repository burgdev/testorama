# TorPopover

The one popover engine (over Naive's `NPopover` — already installed,
already themed): positioning, flip and viewport clamp are Naive's; the
wrapper adds everything Naive leaves to the caller. Replaces the 18
hand-rolled popovers and `DefectTooltip`'s engine as the zones migrate.

## When to use it

Any click-outside surface: entity cards, menus, pickers, info
popovers. The entity card (S3) rides it.

Never a raw Naive `NPopover` in a `.vue` file outside
`components/ui/` (law L38): the primitive's keyboard contract reaches
every popover through the one engine.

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
| `kind` | `'dialog' \| 'menu' \| 'listbox'` | `'dialog'` | the panel's role. A popover's `kind` names what its panel is: mount `listbox` only on a panel that IS the listbox, its options and nothing else; a panel that holds a field, a list or any control mounts `dialog` and carries the `listbox` role on its inner list, under its own name (its list items presentational where they wrap the options: fix-listbox-hosts-kind) |
| `label` | `string` | required | the panel's accessible name |
| `width` | `number` | — | fixed panel width, clamped `min(W, 100vw - 16px)` (cards pass 340) |
| `disabled` | `boolean` | `false` | the trigger does nothing |
| `shiftIntoView` | `boolean` | `false` | the card's box is read on the FIRST frame it is placed (before that frame paints: the card never paints un-shifted) and the shift lands as an inline `translate` on the WRAPPER (the follower's content element, `.v-binder-follower-content`, which vueuc positions by `transform`; the card rides it and carries none of its own) bringing both side edges inside the viewport with an 8px gutter (Naive's flip mirrors a placement and leaves the panel where it lands; a wide card near either side edge runs past it at 390). While the panel is open the box is read AGAIN whenever it changes — the card's own size (a size observer on the card), or the follower's re-placement of the wrapper (its `transform`, vueuc's write at every sync) — and the engine's own writes (the shift and the park, both `translate`) never re-trigger the read (fix-popover-engine-retake). The translate holds through the exit fade and is cleared from the wrapper when the card unmounts; with the panel open the page never grows wider than its viewport. The host passes the prop, never reaches for the card or the wrapper |

| Event | Payload | Meaning |
|---|---|---|
| `update:open` | `boolean` | true when it opens (and when a re-click takes back a close the host began); false when a close has ENDED, after the exit fade |
| `closing` | `boolean` | true at the START of a close, whoever began it; false when the close is taken back and when it has ended. A host whose own state must not wait for the fade reads this one (the filter bar's keys, `TorFilter` `hasKeys`: a closing panel holds them only while the focus is still in it) |

The trigger slot receives `{ props, open, pin }` — `v-bind="props"`
wires the identity, `aria-expanded`/`aria-haspopup`/`aria-controls` AND
the mode's own event handlers (`pin` pins and focuses from any open
state). The default slot is the panel content.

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

## The keyboard contract

Every popover is `ui/TorPopover` (law L38: no raw `NPopover` outside
`components/ui/`), so every popover answers the keyboard one way. A
pinned popover behaves, for Tab and Shift+Tab, as its trigger's next
sibling (fix-a11y-floors-and-popovers, design 1):

| | Clause | What happens |
|---|---|---|
| K1 | Escape | Closes the topmost layer and returns focus to the trigger, through the layer stack's one capture-phase listener. Never a local Escape handler (L15). |
| K2 | Opening pinned (click, Enter, Space, the slot's `pin`) | Focus moves into the panel, with `preventScroll` (fix-popover-engine-retake): the follower places the panel one task after it mounts, and a plain focus on the unplaced panel scrolls a document that can scroll to the end of the body (measured on the Settings General section: 467px at 390, the panel off-screen above). The option changes nothing on a placed panel. K5's entry keeps the browser's own focus: its panel is placed. |
| K3 | Tab out of the end | Tab from the panel's last tabbable control (or a panel holding none, or a roving menu's item, a child that is no stop; a scroller the platform focused is a STEP, not an exit, while a control follows it) closes the popover and lands on the first tabbable element after the trigger, inside the trigger's own layer; none found: the trigger. |
| K4 | Shift+Tab out of the start | From the panel's first tabbable control, or from the panel (a scroller the platform focused is a STEP, not an exit, while a control precedes it), closes it and returns focus to the trigger. |
| K5 | Tab from the trigger | While a `dialog` or `menu` is pinned open and its trigger holds focus, Tab enters the panel (its first tabbable control, else the panel). A `listbox` is exempt: a picker's field keeps focus while its list is open. Shift+Tab from the trigger is never intercepted. |
| K6 | Focus leaving | Focus moving from the panel or the trigger to an element that is neither the trigger, nor the panel, nor this layer's container, nor a descendant layer's closes the popover, and focus stays where it went. Focus moving to nothing does not close it. |
| K7 | `aria-modal` | A popover panel never carries it: a popover is non-modal. `TorDialog`, `TorFullscreen` and `TorSheet` carry `aria-modal="true"` on their dialog element. |

A scroller the platform focuses is a step of the panel's Tab order.
Chromium (since 132) and Firefox make a scroll container with scrollable
overflow keyboard-focusable when it carries no `tabindex` and holds no
focusable child; Safari does not. The engine reads it from the keydown's
target: a child with no `tabindex` that scrolls is a step, not a roving
item, so K3 and K4 apply only at the edges, among the controls. An
explicit `tabindex` keeps the author's word (`-1` is no stop, `0` is a
control); K5 and the landing count controls alone.

Menus with a roving tabindex compose: Tab leaves the menu (the ARIA
menu pattern). Nested popovers compose: Tab out of a child lands after
the child's trigger, inside the parent's panel. A hover preview is
outside the contract (it takes and gives no focus). A host that binds
its own `@keydown` on the trigger (arrows, Enter) composes with K5: the
engine's handlers ride the trigger and panel elements, never the slot
props.

## Do / don't

- **Do**: bind the trigger slot props verbatim —
  `<button v-bind="props" type="button">`. Never add your own
  `@click` beside them (or `@pointerenter` on a hover-click trigger):
  Vue merges the two into an array and naive-ui calls it as a
  function, so the click throws before either handler runs. A dev
  build warns once per popover; watch the open state instead.
- **Do**: give every panel a `label` (its `aria-label`).
- **Do**: when the trigger is a composite that is no control (a bar of
  an input, tokens and actions), bind the slot's `ref` alone on its
  root; the state attributes (`aria-expanded`, `aria-haspopup`) belong
  to the openers inside it, each with its own.
- **Don't**: add your own Esc handler (L15), your own document
  pointerdown listener (L4), or your own keyframes (L12).
- **Don't**: use it for modal forms — that is `TorDialog` (rung 4).
