# TorDialog

The dialog primitive — the **act** rung (4) of the presentation
ladder: a form, a multi-field creation, a confirmation whose
consequence is global or irreversible. Engine: `NModal` under the
layer stack, teleported into the dialog's own `data-tor-layer`
container.

## When to use it

Acting, until done, with the page paused: creating an entity, minting
a token, confirming a global consequence ("hide this testrun from
every list"). **Confirm in place before a dialog**: when the
consequence is local and visible (dismiss this suggestion, delete this
row), use the inline ask; a dialog is for the global, the off-screen
and the irreversible. Short help about the page itself (`?`) is the
licensed read exception. Never read-only content (reading is a peek,
a pane or a fullscreen); never `window.confirm`/`alert`/`prompt` (L18).

## The API

| Prop | Type | Default | Meaning |
|---|---|---|---|
| `open` | `boolean` (v-model) | required | the controlled show — the host owns it |
| `title` | `string` | required | the heading (the accessible name; focus lands here) |
| `transient` | `boolean` | `true` | dialogs are transient BY TYPE — never URL-backed (the L19 marker) |
| `width` | `number` | `560` | max panel width ≥641 (§7.7: 560 forms / 640 filter dialogs) |
| `dirty` | `() => boolean` | — | declare unsaved input — the §7.3 guard |
| `dirtyLabel` | `string` | `'Discard changes?'` | the ask's wording — NAME what is lost (`'Discard the unsaved note?'`); the default is the fallback |

Emits `update:open`, `close` (both after the leave begins) and
`discard` (the ask's Discard was answered). Slots: `default` (the
scrolling body), `footer` (the action row).

## The contract (what the wrapper owns)

- NModal carries `:trap-focus="false"` `:auto-focus="false"`
  `:mask-closable="false"` `:close-on-esc="false"` — the LAYER STACK
  owns Esc (one capture-phase owner, L15), the inert set (M3b) and
  focus (first field or the heading on open; the opener on close).
- **Not in the URL, ever** (§7.4): a shared link must never open a
  half-filled form. Back still closes it — the stack intercepts the
  traversal, closes one layer, cancels the navigation.
- **The dirty guard**: Esc, Back, Forward, a page-changing push or the
  backdrop tap on a dirty dialog shows the INLINE ask inside the panel
  ("Discard changes? · Keep editing · Discard"), never a native
  confirm. Keep editing declines; Discard closes and — when the block
  owed one — replays the blocked traversal through the binding's rule
  (settle, then `router.go(delta)`). `TorSheet` carries the same
  contract (the [TorSheet](TorSheet.md) chapter); its URL-backed
  Discard closes through the replayed traversal when a traversal owed
  it, the one place the two differ. Esc over a showing ask re-shows it
  and never changes what it owes (only a traversal's block sets that).
- **The ask is ONE look, shared with `TorSheet`** (base.css `.tor-ask`):
  the danger family owns the strip — the danger surface over the
  danger border — the label in primary ink at 600, and a rise-in on
  the fast token (120ms: a stop never makes the user wait; the 80ms
  fade alone under reduced motion). Keep editing is a `ghost`, Discard
  a `tor-btn danger` (the ghost anatomy in the danger ink — a global
  rule since the fix round; it used to render as a browser-default
  button); both wear `tor-hit`, the 44px coarse-pointer floor, and a
  coarse pointer parts them by a wider gap. Pass `dirtyLabel` that
  names the object ("Discard the unsaved note?").
- **Esc in a text field**: put `TorInput` in a dialog — a filled field
  clears on the first Esc and the dialog STAYS; the next Esc closes it
  (or asks, when dirty). An empty field's Esc closes on the first
  press. (The migration is pending: at this writing no product dialog
  carries one yet.) A raw `<input>` never holds that first Esc —
  before 2026-11-26 the stack granted it to every filled entry and
  nothing cleared, so Esc in a filled field did nothing at all; since
  then a raw filled field's Esc is the stack's at once (the
  [TorInput](TorInput.md) chapter).
- Compact (≤640): full screen — header (title · ×), scrolling body,
  sticky action footer above the safe area.
- A `TorPopover` inside the dialog stays reachable (its own container
  above the modal — M3a amended); closing the dialog closes it.
- Motion: the reveal tier (backdrop fade + panel scale through
  tokens); reduced motion re-steps it through the token block (L10).

## Migrations (§7.8)

The report hide confirmation (S6), import preview + mint/reveal (S6b —
the reveal is dirty by definition), create project (S6b), the issue
composer + KeyboardHelp (S4), FilterHelpDialog (S6b), the milestone
delete `window.confirm` (S5).
