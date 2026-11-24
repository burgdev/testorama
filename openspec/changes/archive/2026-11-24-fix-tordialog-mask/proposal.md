# The TorDialog mask-tap bug (ledgered from the S6b review)

## Why

The S6b code review found it live and documented it (not patched,
outside its zone): `onMaskClick`'s `layerOf(ev.target)` guard reads
the mask as INSIDE the dialog's own layer container, so **genuine
mask taps never close any TorDialog** — the mask renders, the cursor
points, nothing happens. The overlayFocus.spec documents the bug in
a comment ("the mask tap is a KNOWN BUG, ledgered").

## What changes

`web/src/components/ui/TorDialog.vue`'s mask-click path: the guard
must distinguish the mask element itself from the dialog panel (the
layer-of check on the MASK's target resolves to the dialog's layer —
the mask is part of the layer's chrome, so the check must test the
TARGET against the mask node, not layer membership). The fix keeps
`:mask-closable="false"` + `@mask-click` semantics: dialogs that
opt out stay inert; the dirty-guarded ones interpose the ask (the
token reveal's law); the default closable ones close.

## The oracle

A spec that opens a closable TorDialog, clicks the mask, and asserts
the dialog closed (and the dirty-guard variant interposes the ask —
matching the reveal test's contract). The overlayFocus comment's
"known bug" note retires.
