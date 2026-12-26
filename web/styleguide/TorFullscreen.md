# TorFullscreen

The fullscreen primitive — the **fullscreen** rung (5) of the
presentation ladder: immersing in ONE artifact that needs room. "If you
could drop it in an `<img>` or a code block, it is fullscreen; if it has
its own navigation (a tree, a list, tabs), it is zen" (§7.5). Not Naive:
a hand-rolled fixed overlay in its own layer container — the whole
viewport IS the panel, except in the windowed form below.

## When to use it

A long traceback, an attachment, a description, a big chart or widget,
image compare. Always through `composables/useOverlayRoute.ts` —
**the state is a link**.

## The API

| Prop | Type | Default | Meaning |
|---|---|---|---|
| `open` | `boolean` | required | the URL-derived show (`useOverlayRoute().isOpen`) — the host owns it |
| `urlKey` | `string` | `'fs'` | the query key the state lives in (§7.4's marker; L19) |
| `title` | `string` | required | the artifact's heading (the accessible name; focus target) |
| `subtitle` | `string` | — | context beside the title (the entity name, a meta line) |
| `windowed` | `boolean` | `false` | draw the artifact in a window over the page from 1024 up (below) |

Emits `close` (the ×, Esc, Back — the host drops `?fs=` through
`closeOverlay()`) and `pane-keydown`. Slots: `default` (the artifact),
`actions` (the header's cluster beside the ×).

## The windowed form

A host that asks (`windowed`) gets a dialog from 1024 px up: 90 % of the
window's width by 80 % of its height, at least 320 px tall or the window's
height, centred, over the dimmed page (`--tor-scrim`). The header gains
**Maximize** / **Restore** before the close control; it is not in the URL
and is forgotten on close. A click on the dimmed page closes, when the
press began there too: a selection dragged out of the text closes nothing.
Below 1024 the artifact fills the window, without dimming or Maximize, and
a resize across the line changes the form alone. The growth from the
opener ends at the window's box.

**Who may ask: the attachment alone.** It is still the fullscreen rung
(`?fs=`, the modal layer, Esc, Back, the focus return) and for reading:
the act dialog (`TorDialog`) is never in the URL and never shows reading
matter. Every other artifact keeps the whole window at every width;
another one asking for the window is a ruling of its own.

One scroller: `.tor-fs-body`. A windowed artifact must not centre its
content on the scroll axis (what overflows upwards cannot be reached);
centre it with auto margins.

## The contract

- **`?fs=<kind>:<key>`** (§7.4): shareable, bookmarkable, Back-closed.
  Open pushes, stepping between artifacts replaces; `fs` is a session
  flag (`CHROME_FLAGS`) — every other flag survives each write. A
  Navigate to another route drops `fs` (the artifact belonged to the
  old page). Kinds: `trace`, `att`, `desc`, `result` (the surfaces'
  vocabulary — the zones adopt them in S6).
- **The base-entry seed** (§7.3): a shared `?fs=` link opened as the
  tab's first entry `replace`s a base (flag-free) entry beneath itself
  and pushes the deep link back — Back lands on the overview state, a
  second Back leaves.
- Registers a **modal, URL-backed layer**: inert background; Esc
  closes (the stack); Back closes through the navigation itself.
- **Grows from the source rect** (§7.5's motion): the opener's rect is
  captured at open time (`openOverlay(kind, key, anchor)` → the layer
  stack's pending-rect slot); the panel translates+scales from it to
  the viewport — transform only, the move curve, 320ms; the exit
  shrinks back. Reduced motion: the 80ms opacity fade.
- Focus: the heading on open; the opener (the "Open fullscreen"
  button) on close. The artifact's scroller contains overscroll; the
  page never scrolls.

## Migrations (§7.8)

The traceback fullscreen, the description fullscreen, the report's
full-size result, the attachment preview, the run-globals full body —
all view-state flags today (Back leaves the page on a phone); S6
moves them onto `?fs=`.

The body fills the modal: `.tor-fs-body` sets no max-width of its own
(the reading cap is the prose column's, inside the body), so an
attachment that sizes itself by a percentage of its host, an ECharts
canvas at `width: 100%` or a `pre` at its designed measure, is no longer
cyclic (the cap measured a 24px body and a 0 by 540 canvas at
1440x900; add-ui-page-anatomy, step 5).
