# The nav rail and the selectors: centered, stable, lettered, impeccable

## Why (the owner, 2026-11-16, verbatim)

"Left menu is not centered correct (space selector). Show the First
Letter, E.g. [A] instead of the icon. Add the option to add a space icon
(svg or png, with crop option and reduce it before storing. Store as blob
in DB). When I open and close the menu I think the icons are not the same
size and the 'move'. Also the Testorama should be left aligned in normal
mode. Change the Project Icon, it does not look good. Improve design of
Space and project selector (use impeccable)."

The measured defects (the owner's screenshot): the icon column centers
on x~28 — the OLD 56px rail's centerline — while the rail is ~75px wide
(everything hugs the left); glyph sizes range 13-18px with mixed strokes;
the gaps are ad-hoc (20/31/40px); the bottom item floats unanchored; the
expand chevron has no inset. Plus B0R2-01 (the Block-0 round-2 must):
the bottom bar still carries six items with 'Dashboar…' truncation at
390 — the five-item rule (Milestones into More, labels full) was never
delivered.

## What Changes

The rail re-centered on its true width, one glyph grid (size+stroke),
one gap token, the bottom anchored; the space selector's letter fallback
([A]); the space icon pipeline (svg/png upload, crop, downscale,
DB blob) with the server seam; the collapsed/expanded size stability
(the icons neither resize nor move); the wordmark left-aligned expanded;
a new project icon; the impeccable pass over both selectors.

## Capabilities

### ui-shell

- The rail centers on its width; icons share one grid; spaces show the
  letter or the operator's icon; the bottom bar holds five full labels.
