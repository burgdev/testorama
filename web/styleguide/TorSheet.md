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
| `title` | `string` | none | the header's title (the selected thing's name); withheld, the bar carries the back and the actions only, the actions keeping their place at the right (`label` still names the dialog): a payload with its own heading (the defect sheet's h2) never says its title twice |
| `label` | `string` | `'Details'` | the dialog's accessible name |
| `backLabel` | `string` | `'Back'` | the back affordance's label |
| `placement` | `'right' \| 'bottom'` | `'right'` | the master-detail posture / the menu sheet |
| `urlKey` | `string` | — | the query key the selection lives in (§7.4's marker; L19) |
| `viewState` | `boolean` | `false` | a view-state sheet: Back closes it through the LAYER STACK, not the URL |
| `width` | `string` | `'100%'` | the right placement's width |
| `height` | `string` | `'auto'` | the bottom placement's height |
| `dirty` | `() => boolean` | — | declare unsaved input — the §7.3 guard (the `TorDialog` contract); read LIVE (the host may swap or drop it while the sheet is open) |
| `dirtyLabel` | `string` | `'Discard changes?'` | the ask's wording — NAME what is lost (`'Discard the unsaved note?'`); the default is the fallback |

## A sheet without a title

`title` is the host's to give (openspec unify-defects-runs-anatomy, so
the defect sheet never says its title twice). Given, the bar reads
`‹ Back · title · actions` as today. Withheld, no `.tor-sheet-title`
renders: the bar carries the back ("‹ Defects") and the slotted actions
only, the actions keeping their place at the bar's right, and the
dialog's accessible name is still the `label`. Give the payload its own
heading (an `h2` at the content floor or above) when you withhold the
title: a sheet always has exactly one.

## The floor on a touch screen

On a coarse pointer the bar's back and the close wear `.tor-hit` (a
44px band), and the bottom placement's close stands 44 wide; the back
is as wide as its words.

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
  — shows the INLINE ask inside the sheet, never a native confirm and
  never a silent close. **Keep editing** declines and puts focus back
  where the user was (the field they were in); **Discard** closes and
  emits `discard`. A clean sheet closes on the first Esc; Esc over a
  showing ask re-shows it and never changes what it owes (only a
  traversal's block sets that), and an IME's Esc ends the composition
  — never an ask.
- **The ask is ONE look, shared with `TorDialog`** (base.css
  `.tor-ask`): the danger family owns the strip — the danger surface
  over the danger border — the label in primary ink at 600, and a
  rise-in on the fast token (120ms; the 80ms fade alone under reduced
  motion). Keep editing is a `ghost`, Discard a `tor-btn danger` (a
  global rule since the fix round — it used to render as a
  browser-default button); both wear `tor-hit`, the 44px coarse-pointer
  floor, and a coarse pointer parts them by a wider gap.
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
  **The fallback wins**: the replay reaches the host only through
  that hook, so with NO discard hook wired (a standalone host, a
  harness that never ran `App.vue`'s wiring) or no layer left, an
  owed Discard emits `close` too — a host is never left with an
  on-screen sheet that has no layer (no Esc, no inert).
  **Known, bounded**: on the replay-owed path the host's `open` only
  turns false when the replayed traversal lands, so the sheet plays no
  exit there — it sits layerless (no Esc, no inert) until the replay
  lands or the 400ms cap releases its root.
- **The exit race is closed**: once a close has begun (the layer is
  gone while Naive's slide-out still shows the mask, the Back row and
  the ×), mask, × and Back-row taps are ignored — no second `close`,
  no ask that would greet the next open; every open starts with the ask
  reset. TorDialog's shorter 120ms leave is guarded the same way.
- NDrawer carries `:trap-focus="false"` `:auto-focus="false"`
  `:animated="false"` `:close-on-esc="false"`; the panel teleports
  into the sheet's own layer container. (`animated` is inert: NDrawer
  has no such prop in Naive 2.45 — Naive's own slide is on.)
- The header is the law's `← Back · title · actions` row; the payload
  rides native scroll, unpadded; the body pads the home-indicator
  band; a right full-width sheet toggles `html.tor-detail-open` (the
  compact chrome steps aside).
- Motion, as measured. **Enter**: Naive's own 300ms slide-in (from
  the right; the bottom placement from below) beside the frame's
  token preset (`tor-rise-in`, 320ms — the spatial tier; the 80ms fade
  under reduced motion). **Exit** (restored in the fix round): Naive's
  200ms slide-out and the mask's fade, played in the popped root — the
  LAYER leaves at once (inert lifts, focus returns, Esc is free), the
  root outlives the drawer's leave and is released when it reports.
  Nothing plays under reduced motion: the root goes with the pop.

## Hosts (§7.8)

Every host is on the primitive directly (the `DetailSheet` shim is
 gone): the report's testcase and run-overview sheet, the compact
defect sheet, the case overview, and the two view-state menu sheets
(the BottomBar's and the dashboard tabs' "more"). None declares
`dirty` yet — a sheet that holds a form does (see *When to use
it*).
