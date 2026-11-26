# TorInput

The one text field — the single-line text entry every form reaches
for, and the ONE field the layer stack's Esc exception holds for
(§7.3's filter law, made true). Born from the design-system follow-up
of 2026-11-26: the stack used to grant the first Esc to EVERY filled
text entry on the assumption the entry clears itself, and no house
field ever did — so in every filled field of every dialog, Esc did
nothing at all (measured live: twice from a filled name field,
nothing, the name not cleared). The exception now keys on an opt-in,
and this primitive is what makes its premise true.

## When to use it

Any single-line text entry inside a layer (a dialog's name field, a
sheet's form, a popover's input) — and anywhere else a text field is
wanted. It is the house field: the same intent appears in every
create/edit form (the extraction threshold is cleared many times
over), while each surface still carried its own raw `<input>` and its
own copy of the field's CSS.

## When NOT to use it

A code document (`TorCodeEditor` — its text opts into the same law
and steps focus out instead of clearing), a multi-line note (a
`<textarea>`; a primitive waits for its third real use), a search box
a surface clears its own way (pass `:esc-clear="false"`, or keep the
raw field).

## The API

| Prop | Type | Default | Meaning |
|---|---|---|---|
| `modelValue` | `string` (v-model) | `''` | the value |
| `type` | `'text' \| 'search' \| 'url' \| 'tel' \| 'email' \| 'password' \| 'number'` | `'text'` | the native type — text-like only |
| `placeholder` | `string` | — | the hint word (secondary on the fill, L21) |
| `disabled` | `boolean` | `false` | read-only text: the surface behind, no entry border |
| `readonly` | `boolean` | `false` | selectable, not editable |
| `escClear` | `boolean` | `true` | the Esc-clear law's opt-OUT |

Emits `update:modelValue` (v-model), `input` (the native event) and
`clear` (the Esc-clear ran). Exposes `focus()` / `blur()`.

Attrs fall through to the native input (single root): `data-testid`,
`aria-*`, `name`, `autocomplete`, `autofocus`, `maxlength`,
`inputmode`, a host's `class` (`tor-mono`). A host's own `@keydown`
and `@focus` listeners merge with the field's.

## The contract

- **THE LAW (§7.3, the filter law).** A **filled** field clears itself
  on the first Esc — the model empties, `clear` fires, the polite
  live region says "Cleared" — and the layer it sits in **stays
  open**. The **next** Esc is the stack's: it closes the layer, or
  asks a dirty one. An **empty** field's Esc is the stack's from the
  first press. Esc twice from a filled field closes its dialog.
- **The law is for fields that can be EDITED.** A **read-only or
  disabled** field never clears — the clear is a write to the model,
  and such a field may not write: it drops the opt-in, so its Esc is
  the stack's from the first press, like an empty field's. (The UI
  review of the landing found Esc emptying a read-only v-model field.)
- **The opt-in is the field's own.** The input wears
  `data-tor-esc-self` while `escClear` is on and the field is neither
  read-only nor disabled; that attribute is the whole of the stack's
  exception (`ui/layers.ts` reads it, nothing else). A raw `<input>`
  has no such hold: its Esc is the stack's whether filled or empty.
- **One key, two owners, no double-fire (L15).** The stack's listener
  is capture-phase on `window`: it sees the key first and, finding an
  opted-in entry with a value, leaves it alone (not consumed, not
  prevented). The key then reaches this element's own `keydown`, where
  the clear happens and the event is marked consumed
  (`preventDefault()`) — the contract every legacy bubbling handler
  (the board's exit, the key registry) reads as "not mine". The field
  never closes a layer; the stack never clears a field.
- **What is never taken:** an already-consumed key, and an IME's Esc
  (`isComposing` — the composition owns it).
- **The model is the source of truth.** After the clear the DOM shows
  exactly the model: a host that binds `:model-value` without
  listening for the update declines the clear and keeps its value on
  screen — never a field that reads empty while the form holds text.
- **The look is the one control grammar** (the settings inputs' field
  surface, the detector editor's `.det-input`, `TorInlineForm`'s
  `.tor-iff-in`, `TorCodeEditor`'s theme): the control fill
  (`--color-control-bg`), the default border, the control radius,
  text-sm. The border steps to `--color-border-strong` while focused —
  the composite field's pattern. The RING is base.css's global
  `:focus-visible` rule (L14: this file declares no ring). On a
  coarse pointer base.css's field floor grows the box to 44px on its
  own (the element IS a native input). **A host's class owns the font
  family**: the UA font reset sits at zero specificity
  (`:where(.tor-input)`), so `tor-mono` — or any single-class rule a
  host binds — applies (a scoped `font: inherit` used to outrank it
  and the monospace demo rendered in the body font).
- **Tokens only.** No raw values; quiet text on the fill is secondary,
  never muted (L21); no opacity (L22); no motion (a field does not
  animate).

## Do / don't

- **Do**: bind it with `v-model`; keep your `data-testid` and
  `aria-label` on it (they land on the input).
- **Do**: write the placeholder as a HINT (`e.g. nightly flaky set`),
  never the words a likely value would use — the field emptying to
  its placeholder is the visible cue of a clear, and a still image
  must be able to tell cleared from filled.
- **Do**: reach for `:esc-clear="false"` when the value must survive
  Esc (a one-time token reveal) — the field then drops the opt-in and
  its filled Esc is the stack's, like any raw field's.
- **Don't**: add `data-tor-esc-self` to a raw input that does not
  handle Esc — the attribute is a promise the stack believes.
- **Don't**: listen for Escape on `window` / `document` to "make Esc
  work" (L15) — put a TorInput in the layer, or let the stack close it.
