# Nav polish: the cut-offs, the letter's own style, the mini rail's one line

## Why (the owner, follow-up on 6e37079, verbatim)

"Some icons are cutoff (e.g. settings, arrows, Dashboard (in top nav)).
The space selector does not look good. The Letter needs its own 'style'.
It is not properly centered. Review the mini nav. It jumps around, is
not centered, does not look professional."

## The measured defects (live playwright captures, DPR1+DPR2, both themes)

The landed overhaul's probes were source-string assertions in jsdom —
they never rendered a pixel. Live-DOM measurement against the demo
(found the gap between probe and reality):

1. **THE CUT-OFFS (the root cause is one line of code).** TorIcon's
   island props always carried `viewBox: ALLURE_VIEWBOX_PATCH[…]` —
   `undefined` for every unpatched icon. SvgIcon spreads our props
   over its own defaults, so `viewBox: undefined` OVERWRITES the
   vendored default; preact then drops the attribute entirely. The
   live DOM proves it: Settings, Dashboards (rail and the top-nav
   Dashboard crumb), the theme icons, the filter chevrons and the
   space chevron all render `viewBox=null` — the 24-unit path draws
   at 1 unit = 1 CSS px and is clipped to the px window (at 10px the
   space chevron, coordinates 6..18, barely enters the window —
   "reads as visual noise"). Bonus defect: alert-circle and eye are
   patched to a 24-grid but their paths are 16-grid — they render at
   67% of their intended size.
2. **The mini rail renders on THREE vertical lines.** The logo mark
   at cx=16 (the `.nav-head` never centers in pref-mini mode — the
   mini centering only existed inside the ≤1023 media block), the
   space mark at cx=22.5 (the chevron's `position:absolute` lands on
   the PreactIsland wrapper, which has `display:contents` — no box,
   no positioning — so the 10px chevron is a flow item and the
   mark+chevron group centers), every row icon at cx=27.5 (the 1px
   right border steals from the centered content; the expanded rows
   sit at cx=28).
3. **The jump.** The mini class flips instantly while
   `grid-template-columns` animates: rows go `justify-content:center`
   inside the still-220px column, so every icon slides during the
   transition and settles 0.5px off.
4. **The letter.** A bare character: same ink as the label, a
   word-space gap, no hierarchy — vision review: "reads as a typo,
   not a letter mark"; the classic `{{ name[0] }}` without its
   wrapper.

## What Changes

- **TorIcon**: the viewBox rides the island props ONLY when a patch
  exists (never `undefined`); the patch map carries each icon's TRUE
  grid (alert-circle and eye corrected to 16, folder and file-2 stay
  24 — the only four vendored icons without a native viewBox).
- **The rail's one-line law**: the sidenav keeps its horizontal
  padding in BOTH states and every mini-mode row anchors its slot at
  the same [16..40] band the expanded rows build — no
  justify-content flips, so no glyph moves during the width
  transition and the collapsed rail finally centers (logo, mark,
  rows, info button all on cx=28).
- **The letter's own style**: the SpaceGlyph letter becomes a
  monogram tile (the shell's identity grammar: intent-primary fill,
  control radius, 600 letter, optically centered — measured), and the
  mini chevron moves onto a real positioned wrapper with a lift-off
  ring (avatar-badge grammar) so it stops dragging the mark off the
  centerline.
- The selector's suffix chevron gains readable contrast.

## Capabilities

### ui-shell

- The rail centers and holds one grid — now with the live-measured
  centerline contract (one line for logo, mark, rows, and tail, both
  states, through the transition).
- Spaces show a letter or an operator icon — the letter gets its own
  designed treatment; icons render unclipped (the viewBox repair).
