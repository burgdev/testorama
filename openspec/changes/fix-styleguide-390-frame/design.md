## Context

`StyleguideView.vue` lays out `.sg-head`, then `.sg-body` (a row: the
200 px `.sg-rail`, then `.sg-main`). Nothing changes at any breakpoint. The
`?sg-frame=390` flag only caps `.sg-main` at 390 px. `styleguide.vis.ts`
runs its 390 pass at a 390×844 viewport with that flag and shoots the
section element (`sg-section-*`). The shell at ≤640 is a one-column grid,
`'topbar' 'content' 'bottombar'`, with `.content` as THE scroll pane
(compact padding `--tor-space-3`) and `BottomBar` in its own grid row.

Measured on the tree: all 26 `*-390-*` baselines are 117 px wide. Desktop
sections are 924 px wide. The 390 heights reach 3478 px (TorDetailHeader).

## Goals / Non-Goals

**Goals:** a 390 styleguide shot shows the section as a phone page would:
full content width, whole, no bar over it. The frame is pinned so a
re-blessed column cannot pass again.

**Non-Goals:** the desktop `390px` toggle still previews a 390 column
inside the desktop tiers (its media queries stay desktop: a known limit,
unchanged). No primitive changes. No new sections enter the suite (13 stay
listed). The desktop clip is the master's to rule (proposal, "Found").

## Decisions

### D1. The rail becomes a one-row top strip at ≤640 (not the More pattern, not a select)

At `@media (max-width: 640px)`: `.sg-body` stacks as a column. `.sg-rail`
becomes one row with no wrapping, `overflow-x: auto`, full width, its inline
end border replaced by a bottom border. The buttons do not shrink and do not
wrap their labels. Each button carries `.tor-hit` (the 44 px coarse floor,
STYLEGUIDE A11y floors). The strip's block padding hosts the hit inset,
because a horizontal scroller clips vertical overflow. At every tier each
button also carries `.tor-ring-inset`, since the rail is a scroller at both
tiers and L14 applies. On mount and on each `openId` change, the active
button is scrolled into the strip's view with
`scrollIntoView({ block: 'nearest', inline: 'nearest' })`.

**Why the strip:**
- It is the same control, the same `openSection` writer and the same
  `sg-nav-*` testids (the flags journey stays valid), and the same
  `nav` + `aria-current` semantics. Nothing is new to learn or to test.
- The tabs law's More is built for user-owned dashboards (search, pin,
  reorder, a count). A fixed, alphabetical list in a dev harness needs
  none of that.
- A select hides the list behind a popup and brings a second control
  family (NSelect and its portal) into a route that has none.

### D2. The bar is fixed by the capture recipe, not by padding

**The mechanism (corrects SG-2's diagnosis):** `BottomBar` is the shell
grid's row, not a fixed overlay. `.content` is the pane and already ends in
the compact page padding. A section taller than the pane is clipped by it;
the element shot's box runs past the pane's bottom, so it captures the bar
row and blank pixels below. Bottom padding on `.sg-main` would add pixels
inside the clipped scroller and leave the image as it is.

**The fix: fit the viewport to the section** in the 390 pass of
`styleguide.vis.ts`. For each section:
1. Set the viewport to 390×844 and call `prepare`.
2. Read the pane's overflow (`.content` `scrollHeight − clientHeight`).
3. If the overflow is positive, set the viewport to 390×(844 + overflow)
   and wait two animation frames.

The pane then holds the whole section and the bar sits under it. Each
section starts from 844, so every height is deterministic. Desktop is not
fitted (proposal, "Found").

### D3. The section gets a phone page's content width

At ≤640 `.sg-main` sets its inline padding to 0 and its block padding to
`--tor-space-3`. `.content`'s compact padding is the page gutter, so the
section is exactly as wide as a routed page's content: 390 − 2×12 = 366.
With the old `--tor-space-6` padding inside the gutter the width would be
318, which is a styleguide-only width that no page has.

### D4. The pins: four preconditions in the 390 pass, plus the desktop guard

These run before each 390 shot, on every one of the 13 sections in both
themes:

| Pin | Asserts | Mutant that reds it |
|---|---|---|
| P1 width | the section's box width equals `.content`'s content-box width (clientWidth minus its inline padding), ±1 px | delete the ≤640 block (the column returns: 117 px, as measured today); keep `.sg-main`'s inline padding at ≤640 (318) |
| P2 whole | after the fit: `.content` does not overflow (`scrollHeight ≤ clientHeight`), and the section's bottom ≤ `bottom-bar`'s top | drop the fit step (every section taller than the pane reds; TorDetailHeader and TorListRow do so in both themes) |
| P3 one row | every `sg-rail-btn` has the same top as the first | let the strip wrap (`flex-wrap: wrap`) |
| P4 active seen | the active button's box lies inside the strip's box, horizontally | drop the `scrollIntoView` call (TorSection's and TorPopover's buttons sit past 366 px of strip) |

**The desktop guard (existing, not new):** the 26 desktop baselines stay
byte-identical, and the desktop pass runs green untouched. Mutant: write the
strip rules outside the media query, and the desktop shots red.

The pins' count is **four new assertions** (P1 to P4) plus the 26 re-taken
images. The implementer chooses the mechanics: one helper called per
section, `boundingBox` or `evaluate`, and so on.

### D5. The re-take: the lane's hand, once, read by eye

**Who:** the lane. The 26 images and `styleguide.vis.ts` are in its zone,
and `dev visual update` is the devtool's documented path for a lane that
changes visuals on purpose (`planVisual`).

**Recipe:**
1. Make the code changes and the pins.
2. Run `dev visual update` once in the clone.
3. `git status` the snapshot dirs. Keep the 26 `styleguide-*-390-*` files.
   Restore every other changed image (`git restore`) and LIST each by name
   in the report as found drift, not blessed.
4. Run `dev visual` once and expect it green.
5. Hand over each new image and its old one for the eye read.

If a desktop styleguide image changed, D1 or D3 leaked out of the media
query. That is a defect to fix, not to restore.

**The eye-read law:** the lane opens every one of the 26 images and writes
one line per image in its report:

`<file> <w>×<h> · last element visible: <name> · whole: yes|no · bar: absent|present · ids whole: yes|n/a`

- Every image is 366 px wide.
- No bar pixels appear, and nothing is blank below the content.
- The five `TorEntityIdCard` ids read whole (prefix and full 7-char tail).

The difference from the old image must be explained by the frame alone:
width, unclipped height, the bar gone. If the primitive's own rendering
differs in any other way, the lane stops, does not commit that image, and
names it for the master.

A defect the primitive itself shows at 390 (not the frame's fault) is
recorded as a finding with the image named. The baseline still records the
honest render, and the fix belongs to its own change. The UI review
(sonnet) repeats the read on the 26 images together with the old ones.

### D6. Zones

The lane owns:
- `web/src/views/StyleguideView.vue`
- `web/tests/visual/styleguide.vis.ts`
- `web/tests/visual/__screenshots__/styleguide.vis.ts-snapshots/*-390-*`
  (26 images)

The master owns the A8 fold of `web/STYLEGUIDE.md`'s one line. Nothing else
is touched.

## Risks / Trade-offs

- **A taller viewport changes viewport-height layout.** The 13 listed
  sections do not size by `vh` or `dvh` (no sheet or fullscreen section is
  in the list), and P2 catches a section that would overflow anyway.
- **A 36-button strip is hard to scan on a phone.** P4 keeps the current
  section in view, and the reader at 390 is the suite plus a developer.
  The desktop rail stays the browse surface.
- **`scrollIntoView` could scroll an ancestor.** With `block: 'nearest'`
  the strip is already in view at the pane's top, so the pane does not
  move. P2's measurement runs after it.
