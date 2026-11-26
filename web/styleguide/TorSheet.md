# TorSheet

The sheet primitive — the **pane/sheet** rung (3) of the presentation
ladder: scanning items one after another in a master-detail surface.
At ≥1024 the detail is a split pane beside the list; below it, the
sheet IS the page (placement right, full width) or the compact menu
(placement bottom). Generalized the old `DetailSheet` (the shim is
gone — S7 relocated every host onto the primitive directly).

## When to use it

Master-detail on the compact tiers, and bottom menus (the BottomBar
"more" pattern, menus with more than 6 items on ≤640). Not for acting
(that's `TorDialog`) and not for one artifact in the whole viewport
(that's `TorFullscreen`). A sheet that holds a FORM declares `dirty`:
the guard below is every layer's (the authoring GUI once chose the
dialog for exactly this contract — the sheet carries it too, since
2026-11-26).

## The API

| Prop | Type | Default | Meaning |
|---|---|---|---|
| `open` | `boolean` | required | the URL-derived show — the host owns it (controlled) |
| `title` | `string` | required | the header's title (the selected thing's name) |
| `label` | `string` | `'Details'` | the dialog's accessible name |
| `backLabel` | `string` | `'Back'` | the back affordance's label |
| `placement` | `'right' \| 'bottom'` | `'right'` | the master-detail posture / the menu sheet |
| `urlKey` | `string` | — | the query key the selection lives in (§7.4's marker; L19) |
| `viewState` | `boolean` | `false` | a view-state sheet: Back closes it through the LAYER STACK, not the URL |
| `width` | `string` | `'100%'` | the right placement's width |
| `height` | `string` | `'auto'` | the bottom placement's height |
| `dirty` | `() => boolean` | — | declare unsaved input — the §7.3 guard (the `TorDialog` contract) |
| `dirtyLabel` | `string` | `'Discard changes?'` | the ask's wording |

Emits `close` (every close path — Back, Esc, the backdrop, the
`← Back` button; a dirty sheet asks first instead), `discard` (the
ask's Discard was answered) and `pane-keydown` (the payload's keydown,
the report's tree-j walk). Slots: `default` (the payload — it owns its
scroll), `actions` (the header's right cluster).

## The contract

- **The open state is the URL** (§7.4): the sheet is open exactly when
  the selection parameter is present. Open PUSHES, stepping REPLACES
  (one Back returns to the overview however many items you stepped
  through) — `composables/useSelectionRoute.ts` owns that law. The
  host derives `open` and writes the URL on `close`.
- Registers a **modal, URL-backed layer**: the inert set covers the
  page behind it; Esc closes (the stack's one owner); Back closes
  through the navigation itself (the URL param leaves — the stack
  never intercepts it). A `viewState` sheet is transient instead:
  Back is intercepted and closes the layer.
- **The dirty guard (§7.3 — `TorDialog`'s contract, ported
  2026-11-26).** With `dirty`, EVERY close path — Esc, the mask tap,
  the `← Back` row, the bottom sheet's ×, hardware Back and Forward
  — shows the INLINE ask inside the sheet ("Discard changes? · Keep
  editing · Discard", `role="alertdialog"`, focus on the SAFE action),
  never a native confirm and never a silent close. **Keep editing**
  declines and puts focus back where the user was (the field they
  were in); **Discard** closes and emits `discard`. A clean sheet
  closes on the first Esc.
- **What a Discard closes through depends on what OWES the close.** A
  Back over a dirty URL-backed sheet, or a blocked Forward, is closed
  BY THE REPLAYED TRAVERSAL (§7.3: "the traversal itself is what
  closes it"): the sheet pops its own layer, the stack fires the
  discard hook (the binding's settle-then-`go(delta)`), and the sheet
  emits NO `close` — a host URL write there would race the replay
  (the never-a-push law). Everything else owes nothing — Esc, the
  mask, the `← Back` row, a blocked page push, a Back over a
  view-state sheet — and the Discard IS the close: the sheet emits
  `close` and the host writes the URL as for any other close path.
- NDrawer carries `:trap-focus="false"` `:auto-focus="false"`
  `:animated="false"` `:close-on-esc="false"`; the panel teleports
  into the sheet's own layer container.
- The header is the law's `← Back · title · actions` row; the payload
  rides native scroll, unpadded; the body pads the home-indicator
  band; a right full-width sheet toggles `html.tor-detail-open` (the
  compact chrome steps aside).
- Motion: the spatial tier — the frame fades and rises through the
  token preset (320ms move curve); reduced motion drops to the 80ms
  opacity fade.

## Migrations (§7.8)

The report/defects/cases detail sheets ride the shim today (S6/S4
adopt the primitive directly); the compact report's run-summary sheet
becomes `#summary` (S6); the BottomBar drawers (S6b).
