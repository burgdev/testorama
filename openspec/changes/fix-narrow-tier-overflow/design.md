# Design: fix-narrow-tier-overflow

## 0. The record, and what binds

THE TIP `22754d2c` (the dispatch's `31582a27`: one ledger beat between
them, `FOLLOWUPS.md` alone). THE BRANCH STOOD AT `854efcc1` when this
was written: since the measured tip the picker batch's fix round landed
(`ResultDefectLinks.vue`'s one script hunk, `tokens.css`'s one picker
token) and a spec landed; none of this change's zones moved and the main
specs are byte-identical (the deltas re-derived on it). THE RIG: the
clone `~/.tmp-ci/nto-spec` (the brief's clone, on its own branch), built
by the recipe's own steps by hand (no install: `web/node_modules` is the
worktree's, symlinked; one compile slot; the binary sha256
`3b8b5c25ee648bd6`, the bundle `index-Dhq2r7QE.js`). ONE SERVER on
127.0.0.1:8986, four starts and four stops by its recorded pid with the
exe and the cwd read (the anonymous state: items 1 to 5 and 7, restarted
once for a probe; the single-admin state twice, the JS detector runtime
off then on: item 6's real rows; `servers-close.log`: none left, the
port free). THE SEED: the demo and journey seeds, the two standing
worlds (`worlds.mjs`), and the lane's extras (`seed-extras.mjs`): four
filter groups of 2, 3, 1 and 5 members and three ungrouped filters; a
97-character milestone; a testrun with five global artifacts (a stdout
and a stderr capture, a text, a CSV and an HTML file); on the admin
state the owner's two project-tier detectors. THE TOOLS (`tools.mjs`):
the hit box by `elementFromPoint` walked from the centre, 1 px at a
time, while the point resolves inside the control (the first foreign
resolution names what ate the edge); the ink over the painted chain
composited root to element in sRGB and WCAG's ratio; the computed faces
and boxes; axe (a page holding the HTML artifact's sandboxed `blob:`
iframe refuses axe's blank finish page, 3 of 4: the in-page road); the
H1 theme recipe. THE SCRIPTS: `measure-a.mjs` (items 1, 2, 4, 5),
`measure-b.mjs` (item 3), `measure-c.mjs` (item 7: the tip and five
candidates read live as injected style), `registry-scratch.mjs`,
`registry-real.mjs`, the probes (`probe-overflow`, `-narrow-rows`,
`-ms-floor`, `-ghosts`, `-html`), their logs under `measure/`, the shots
under `~/.tmp-ci/nto-spec-shots/`. Every "after" below is the ruling
EMULATED on the tip's build, read by the same tools.

| # | On the tip (both themes identical) | Emulated after |
|---|---|---|
| 1 | 390 touch: the three verbs hit 24 by 24 on all four rows; the one-member row splits (tops 746.8, 746.8, 782.8: Delete alone under); 1440: inline, 24 by 24, rows 37 | 390: one line, right-aligned, 44 by 44; rows 148 to 168 (5, 3 members), 72 to 124, 73 to 92; 1440 unchanged |
| 2 | 1440 and 390: the name 236 wide of 614 (97 characters, 62 per cent hidden), `rowTitle` and `nameTitle` null; the trigger's title whole | an attribute: no pixel |
| 3 | no verb named: axe `button-name` 2 (text), 3 (CSV, HTML) at 390t, 820t, 1024t, 1440; the verbs 44 by 44 at 390t, 24 by 24 at 820t and 1024t, 24 by 24 at 1440; the main verb 44, 28, 24, 24 tall | axe 0; 44 by 44 at 390t, 820t, 1024t (the main 44 tall, rows 48); 1440 unchanged |
| 4 | 1024: the document 1080 (the demo's two names) and 1228 (the 97-character name); at 1024 touch `innerWidth` 1080 and 1228; the Actions head's `span.tor-sr` at x 1080 and 1228; at 1024 touch the expand verb 24 by 24, the trigger 24 by 24, the run link 8 by 20 | document 1024, `innerWidth` 1024; the expand verb 44 by 44, the trigger 44 by 44, the row 53.9 both ways |
| 5 | the History chip IBM Plex Sans 13 px, line 19.5 (117 by 18); the copy chip 15 px, 22.5 (142 by 18); the text-mode copy 15 px, 22.5 (114 by 22.5); the span and link modes JetBrains Mono 12 px, line 12 | JetBrains Mono 12 px, line 12: 107 by 18, 122 by 18, 95 by 12 |
| 6 | the real rows 121 and 120 px in the 128 px track (7 and 8 spare, IBM Plex Sans 14 px); the scratch mount 125 (3 spare) | 107 both (21 spare) |
| 7 | dark 4.5028 on `#646d6d` (the single layer 7.0801 on `#465050`; at rest on the cursor row 5.0212); light 10.2345 (single 12.9186) | dark 7.0801 on `#465050`; light unchanged |

WHAT BINDS: the floor is the POINTER's, never the width's (`STYLEGUIDE`
"A11y floors"; the phone batch's ruling); an icon-only square trigger
stands 44 wide under a coarse pointer with its height kept, and 24 by 24
on a fine one; a hit area is MEASURED. The id grammar is `.tor-mono
.tor-nums` at `--tor-text-min`. A ghost's washes are translucent by
design (8.3 and 12.1 per cent of the ink in light, 14 and 18.6 in dark:
`brand.css`), so a ghost on a hovered row doubles the wash.

## 1. Items 1 to 3: the phone tier's rows, panel and sheet

### 1.1 Item 1: the group row's wrap and its verbs' floor

**Cause.** `.grow` is a wrapping flex row; `.spacer` (`flex: 1`) and
each `.iconbtn` are separate flex items: a line with room for one or
two verbs keeps them and wraps the rest with no spacer before them
(the measure shows both shapes: the wider rows put the three together,
right-aligned, under; the one-member row with a wide chip puts Delete
alone under). The verbs are 24 by 24 with no coarse floor.

**Ruling.** One container, `.grow-verbs` (`display: inline-flex; gap:
var(--tor-space-2); margin-left: auto; flex: none`), holds the three;
the spacer span goes (its role is the container's auto margin, which
absorbs the free space of ITS OWN line, wrapped or not). Under
`@media (pointer: coarse)` each `.grow-verbs .iconbtn` takes the BOX
floor (`min-width: 44px; min-height: 44px`; the standing centreing
keeps the glyph mid-box): the `.ung-row` precedent ("the BOX floor on
the row, never `.tor-hit`"). A band is refused by measure: three verbs
8 px apart, each band reaching 10 beyond its box, a later sibling's
band eats the inset. The row's standing `min-height: 44px` and
`row-gap: 12px` (fgm) stay.

**Pixels.** Coarse only: each row grows by the verbs' line (24 to 44) and the
verbs' boxes widen to 44. Fine: byte-identical at 1440 (the container inline on
the name's line at the same right edge); at 1024 the five-member row's split
heals (measured). The confirm strip (`flex-basis: 100%`) is untouched.

### 1.2 Item 2: the milestone panel's long name carries a title

**Cause.** `.mst-opt-name` is `flex: 1; min-width: 0; overflow: hidden;
text-overflow: ellipsis; nowrap`; the row `button[role="option"]`
carries no `title`. The compact frame's law puts the trigger's full
name in the trigger's title; the panel's rows never took one.

**Ruling.** Each milestone row carries `:title="opt.name"`, the create
and clear rows none (their text is the reader's typed name or
"Unassigned": never cut). The house's pattern for an ellipsis (the
table's name cell, the trigger, the id's full id). The accessible name
is already the DOM's whole text: the title serves the sighted pointer.
Not taken: a wrap at the phone tier (the rows one line each under a
264 px cap; design 8 returns the touch reader's road).

### 1.3 Item 3: the Attachments sheet's chip verbs: names, the floor by the pointer

**Cause (names).** Each island verb is a `PreactIsland` whose
`island-props` passes no `title` or `'aria-label'`; the wrapper
`span[title]` carries the text. The house's pattern
(`ResultErrorBlock.vue`, `TracebackView.vue`, `RunGlobalsFold.vue`)
passes `title`, `'aria-label'` and a hit class through the props.
**Cause (floor).** The chip's floor rules stand under `@media
(max-width: 640px)`, a width line: at 820 touch (the sheet) and 1024
touch (the plane) they never fire.

**Ruling.** (a) Every island verb mount in the file passes `title` and
`'aria-label'` with the text its wrapper carried; the wrapper's own
`:title` goes (one tooltip). The row's four verbs by source (the
switch, the syntax toggle, fullscreen, download: a cell renders three
at once, two for a plain text file) and the header's three take the
names; the cells measure the ones they render; the fullscreen header's
three mounts share the shape BY SOURCE (the lane's
probe could not open the fullscreen under a headless click: a reading,
a hypothesis until the implementer's first axe cell opens it by its
testid). (b) The four floor declarations (`.att-row` and `.att-main`
`min-height: 44px`; `.att-actions` `gap: 0; align-self: stretch`; its
buttons `min-width` and `min-height: 44px`) move under `@media
(pointer: coarse)`; `.att-mime { max-width: 12ch }` stays on the width
line. Every mount of the chip takes both.

**Pixels.** Coarse from 641 up: the row 32 to 48, the verbs 24 to 44;
fine at 640 or below the width line's floor goes (44 to 24: the
pointer's law, hazard 4); fine from 641, and at 390 touch: nothing.

## 2. Item 4: the milestones table at 1024

**(a) The document's overflow.** The wrap is a scroll container
(`overflow-x: auto`, 756 wide; its table 868 or 1016) and `position:
static`. The Actions head's screen-reader text, `span.tor-sr`
(`position: absolute`), has for containing block the nearest
positioned ancestor: none inside the wrap, so the document's. Overflow
clips nothing whose containing block is the viewport or an ancestor of
the clipping box: the span's static position rides the overflowing
table to its right edge (x 1080, 1228) and extends the document's
scrollable area. No ancestor reports it (`body.scrollWidth` 1024,
`documentElement.scrollWidth` 1080); on a touch tablet the mobile
viewport takes that width for its layout width (the page scaled out).
THE FIX: `position: relative` on `.tbl-wrap` (one declaration): the
wrap becomes the containing block, its guard clips the span with the
table, the document reads 1024 (emulated, both name lengths) and the
touch layout viewport stays 1024. The guard's own scroll from 1024 to
about 1136 is the designed one ("the overflow guard of a List table
that may still overflow from 1024 up") and stays. `td.acts` keeps its
`position: relative` (the menus anchor to the cell).

**(b) The tablet's floor.** At 1024 touch the table is the wide
tier's: the expand verb and the row menu's trigger 24 by 24, the run
link 8 by 20. RULING: under `(pointer: coarse)` the two triggers wear
the house's band (`tor-hit`) and stand 44 wide (`min-width: 44px`):
emulated 44 by 44 with the row unchanged at 53.9 (nothing paints
outside the band). The run link and the narrow tier's own rows are
returned (design 8). THE SCOPE IS THE WIDE TIER's TABLE ALONE: below
1024 with touch on the two triggers keep their 24 by 24 boxes and the
narrow row its pixels (the band and the wide box, unscoped, read 44 by
24 and 44 by 34 on the narrow rows: returned with the floor, design
8). The tier reaches the row menu's trigger from its host row; the
mechanic is the implementer's.

## 3. Items 5 and 6: the id's face, the registry's column

**Item 5, cause.** The interactive reset `.tor-eid-btn { font: inherit
}` (scoped, 0,2,0) stands later than `.tor-eid { font-size:
var(--tor-text-min); line-height: 1 }` (equal specificity: the order
wins) and outranks `.tor-mono` (0,1,0): the shorthand resets the
family, the size, the line-height and the variant longhands on every
button-mode id. The link mode has no reset and reads mono 12 (the
control). **Ruling.** The reset declares `font-weight: inherit` and no
`font` shorthand: the weight is the one longhand the grammar leaves to
the host (the tip's behaviour kept); the family returns by `.tor-mono`
(a class outranks the UA's `button` rule), the size and the line-height
by the root rule. The text mode's hit insets (`-6px`, `-16px -6px`) were
cut for a 12 px line: they now reach 24 tall on a fine pointer and 44
under a coarse one, as written (the tip read 34.5 and 54.5 by the
host's line). **Pixels (every pointer).** Every interactive id's box:
the History chip 117 to 107 wide, the copy chip 142 to 122, the
text-mode copy 114 by 22.5 to 95 by 12; the styleguide's eight
entity-id baselines and every baseline that shows an interactive id
(design 7, Z9) are re-taken.

**Item 6.** The registry's id track is fixed (`--det-id-col: 8rem`: 128
px) "so every name starts at the same edge whatever a chip's own
width": true only for a constant-width chip. In the proportional face
the real rows read 121 and 120 (the ids' glyphs differ: 7 and 8 px
spare), the scratch mount 125 (3 px); in the grammar's face 107 on
both (21 px spare; the column's original 107 to 113 was the mono
chip's). RULING: ABSORBED BY ITEM 5; the track's value stays; the
comment is re-taken to name the dependence and the numbers (A13's
class, here by A16); a journey cell mounts the section's real rows
over a MOCKED listing (the registry lists nothing on an anonymous
server: the create answers 403), reading the face and the spare.

## 4. Item 7: the ghost verb's own hover, the family's pair re-taken

The tip, the pointer on the cursor row's verb: dark 4.5028 (`#e8eeed` on
`#646d6d`: the row's hover wash then the verb's, 18.6 per cent each,
over the overlay), light 10.2345. The candidates read live (both themes
on the cursor row; "Show archived" on the Milestones canvas in dark):

| Candidate | dark cursor | light cursor | dark canvas | Verdict |
|---|---|---|---|---|
| the tip | 4.5028 | 10.2345 | `#373d3c` | the finding |
| the rest wash and a strong border | 5.0212 | 11.0354 | `#2d3332` | refused: the hover loses its wash everywhere |
| no wash, a strong border | 7.0801 | 12.9186 | no box | refused: a ghost with no box on a plain page |
| the wash over `--color-bg-primary` | 8.7134 | 12.3114 | `#3b4242` | refused: darker than the overlay's own box |
| the wash over `--color-bg-raised` | 7.8062 | 12.8568 | `#414a49` | refused: moves the overlay's box 5 levels |
| the wash over `--color-bg-overlay` | 7.0801 | 12.9186 | `#465050` | taken, the dark theme alone |

**Ruling.** In the dark theme the family's hover paints its wash over
`--color-bg-overlay`: `background-color: var(--color-bg-overlay)` and a
flat `background-image: linear-gradient(var(--color-control-bg-hover),
var(--color-control-bg-hover))` (the entity-id chip's shape). The
hovered verb's ground is its own wherever it sits: the doubled wash is
hidden under it and the cursor row reads the family's own hovered pair
on the overlay (7.0801). The planes that paint `--color-bg-overlay`
(popovers, dialogs, menus: where verbs cluster) keep the tip's box pixel
for pixel; off them in dark the box is that ground instead of the
surface's wash (the canvas `#373d3c` to `#465050`, a card `#3b4242`, a
raised card `#414a49`, to `#465050`, a sheet's and a fullscreen's frame
too (both paint `--color-bg-primary`: in a sheet `#3b4242` to `#465050`,
its pair 8.71 to 7.08)): the UI review reads them. The dark-only shape
is the danger family's own (`:root[data-theme='dark']
.tor-btn.danger:active`). The light theme is untouched: its doubled pair
(10.2345) has no finding, and an under-layer there would fade the canvas
hover box (`#ced4d5` to `#dfe3e3` on `#e8edee`).

**The family's margin (the ruling the ledger asked for).** A ghost
verb's label under the pointer reads at least 7:1 on every ground the
house paints, a hovered row's wash included: 7 is the family's thinnest
legitimate pair (the overlay's hovered pair in dark, 7.0801, rounded
down). The gate's letter (4.5) passes the tip's 4.5028: the gate's own
margin question stays with `fix-contrast-gate-mechanics`; the margin is
the journey's pin. Scoped sheets that repaint the family's hover
(eleven: hazard 8) declare the family's own token: the dark rule gives
them the same under-layer.

## 5. Every pin with its mutant

Each pin reds on the tip unless named a control; each mutant reds
exactly its pin. F-unit: a source read in a unit cell (jsdom lays
nothing out). The hit boxes are the house's sweep.

| Pin | Cell | Reads | Mutant (reds) |
|---|---|---|---|
| P1.1 F-unit | `filterGroupsEditor.spec.ts` | the three row verbs share ONE parent carrying `grow-verbs`; the row holds no `.spacer`; `.grow-verbs` declares `margin-left: auto`; under `(pointer: coarse)` `.grow-verbs .iconbtn` declares `min-width` and `min-height: 44px`; no `tor-hit` on them | m1-c the container unwrapped; m1-b the coarse block dropped; m1-d `tor-hit` added to a verb |
| P1.2 | `settings-filter-group-membership.e2e.ts`, a pin | 390 touch, both themes, groups of 1, 2, 3, 5 members (the journey's world): each verb's hit 44 by 44; the three on ONE line (tops within 1 px); right-aligned (the last verb's right at the row's content edge, 1 px); a tap 1 px inside Move down's edge on the first row moves the group; 1440 mouse: 24 by 24, inline | m1-a `margin-left: auto` dropped (left-aligned under); m1-b (24 by 24); m1-c (the wide-chip row splits); m1-d at P1.1 alone (a band on a 44 box adds nothing at the page: its inset is zero); m1-d2 the box floor dropped for a band on each verb (24 wide: a band is as wide as its box) |
| P2.1 | `milestoneCombobox.spec.ts` | a long and a short milestone listed: each milestone row's `title` is its name; the create and clear rows carry none | m2-a the title dropped; m2-b the title bound on the name span |
| P2.2 | `milestone-picker-keyboard-model.e2e.ts`, a pin | a 97-character milestone (the journey's): at 1440 and 390, both themes, its name span ellipsized (`scrollWidth > clientWidth`) and the ROW's `title` the whole name; the row's height a short name's | m2-a, m2-b |
| P3.1 | `attachmentChipVerbs.spec.ts` (new) | every `IconButton` mount in `AttachmentChip.vue` passes `title` and `'aria-label'` in its `:island-props` (the row's four and the fullscreen header's three; the three viewer mounts carry neither); no wrapper `span` carries `:title` beside a verb | m3-a one verb's two keys dropped (named); m3-d the wrapper's title kept |
| P3.2 | the same | the four floor declarations stand under `(pointer: coarse)` and under no width line (the fullscreen header's verbs take the floor through a fifth there, `.att-fs-verb :deep(button)`: hazard 3's fold, read by P3.3); `.att-mime`'s `max-width` under `(max-width: 640px)` alone | m3-b the floor moved back to the width line; m3-c the floor ungated |
| P3.3 | `report-attachments-sheet.e2e.ts`, pins | the journey's own testrun (a file, two captures) and a CSV: at 390 and 820 touch (the sheet) and 1024 touch (the plane), both themes: axe `button-name` zero over the sheet or the chip; every verb's accessible name non-empty; each verb 44 by 44, the main verb 44 tall; 1440 mouse: 24 by 24, the row 32 | m3-a (axe 1); m3-b (820 and 1024 touch); m3-c (1440) |
| P4.1 | `milestones.spec.ts` | `.tbl-wrap` declares `position: relative`; the wide tier's expand verb and the trigger carry `tor-hit`; under `(pointer: coarse)` both stand `min-width: 44px` | m4-a the position dropped; m4-c the coarse block dropped; m4-e `tor-hit` off the trigger; m4-f the coarse rule unscoped (it reaches the narrow tier) |
| P4.2 | `ds-milestones-list.e2e.ts`, a 1024 cell | the journey's world with a 97-character milestone: at 1024 mouse and touch `documentElement.scrollWidth` equals `innerWidth`, the wrap alone scrolls; at 1024 touch the expand verb 44 by 44, the trigger 44 by 44 once the wrap scrolls its column into view, the row 53.9 as with a mouse; at 1440 touch the verbs 44 by 44; 1440 mouse: 24 by 24 (the pixel pair is the UI review's, task 0.3); 820 touch: the narrow rows' two triggers 24 by 24, their boxes the tip's | m4-a (1080 and 1228); m4-c (24 by 24); m4-d the floor on a width line (1440 touch); m4-e; m4-f (820 touch: 44 wide) |
| P5.1 | `ui/TorEntityId.spec.ts` | the reset rule declares no `font` shorthand, no `font-family`, no `font-size`, and `font-weight: inherit`; the root keeps `font-size: var(--tor-text-min)` and `line-height: 1`; the three interactive templates' class lists carry `tor-mono tor-nums` | m5-a `font: inherit` back; m5-b `font-family: inherit` in its place; m5-c `tor-mono` off the copy button |
| P5.2 | `entityIdPrefixOnFill.e2e.ts`, a pin (tip-red) | 1440, both themes: the History chip, the styleguide's copy chip and its text-mode copy compute the `--tor-font-mono` family at 12 px and line 12, the plain id beside them the same (the control); the link mode the same before and after | m5-a (13 px sans); m5-b (the host's family); m5-c (the UA's family) |
| P6.1 | `detectors-id-column.e2e.ts` (new) | a mocked listing of two project-tier detectors: 1440, both themes: each chip mono 12, 107 wide, its right edge at least 12 px inside the track's end, the name at the track's end plus the gap; 390: the same face in the stacked row's free track | m5-a (the row's face, 120 and 121); m6-a `--det-id-col` at `100px` (the room) |
| P7.1 | `statusContrast.spec.ts` (the family's site beside V1) | `base.css` holds one `:root[data-theme='dark'] .tor-btn.ghost:hover:not(:disabled)` rule declaring `background-color: var(--color-bg-overlay)` and a flat `background-image` of `--color-control-bg-hover`; the base hover rule keeps its wash and ink; the site measures the label over [the overlay, the verb's ground, its wash] at 4.5 or more in dark | m7-a the rule dropped; m7-b the token swapped to `--color-bg-primary`; m7-c the dark scope dropped |
| P7.2 | `entityIdPrefixOnFill.e2e.ts`, a pin (tip-red in dark) | 1440, both themes, the pointer on the cursor row's verb: the pair 7.0 or more (dark about 7.08, light about 10.23) by the journey's compositing; the Milestones page's "Show archived" under the pointer: dark `#465050` (1 level), light `#ced4d5` | m7-a (dark 4.50); m7-b (dark `#3b4242` on the canvas); m7-c (light `#dfe3e3`) |

## 6. The hazards

1. **Item 1's container is a DOM change**: the three buttons are moved,
   never re-created (their refs survive, `setRowTrigger` for the delete
   popover's return focus among them); the `li`'s drag handlers are
   untouched.
2. **Item 1's row grows at the phone tier** (20 px a row): the S-C2
   overflow-uniformity cells and the filters journeys re-run; the
   standing `row-gap: 12px` parts the chips' lines from the verbs'
   (measured: no verb's box is eaten).
3. **Item 3's fullscreen header is a reading**: the implementer's first
   axe cell opens it by `att-modal` and its verbs' testids, both
   themes; a verb outside the pattern there is a fold inside the zone.
4. **Item 3's fine pointer at 640 or below loses the width line's
   floor**: every baseline and journey that shows a chip at 390 without
   touch is named in the handoff (the styleguide's sections carry no
   chip: read, not measured).
5. **Item 4's positioned wrap** takes for containing block every
   absolutely positioned descendant that had the document's: the
   implementer enumerates them before and after (`probe-overflow.mjs`
   lists one, the Actions head's span) and reads the row menu's and the
   confirm strip's placement unchanged; the tablet cell scrolls the
   wrap to its Actions column before the trigger's sweep.
6. **Item 5 moves every interactive id's box**: the eight entity-id
   baselines and every baseline that shows an interactive id (Z9) are
   re-taken; a baseline or journey that pins an interactive id's width
   or hit count is read standing before the handoff; a host column sized
   to the proportional chip is wider than its chip after, never
   narrower.
7. **Item 5's weight**: `font-weight: inherit` keeps the tip's
   behaviour (a host at 500 shows both modes 500). A unit cell
   computes no font: P5.1 reads the source, P5.2 the page.
8. **Item 7's specificity** (0,6,0) outranks every scoped hover rule on
   a `.tor-btn.ghost` in dark: eleven sheets found, all on the family's
   token; a host that later paints another wash in dark loses it to
   the family's ground (the rule's comment says so).
9. **The journeys' worlds**: P1.2, P2.2, P3.3 and P4.2 write through
    the public API on the journey's own rows (a 97-character milestone,
    five-member groups, a five-artifact testrun), hidden or renamed at
    the end as their files' cleanups do; P6.1 mocks and writes nothing.

## 7. Zones, the deltas, the order and the tiers

TEN ZONES. Z1 `web/src/components/settings/FilterGroupsEditor.vue` (item
1). Z2 `web/src/components/milestones/MilestoneCombobox.vue` (item 2;
its order stands in THE ORDER below). Z3
`web/src/components/report/AttachmentChip.vue` (item 3). Z4
`web/src/components/milestones/MilestonesTable.vue` and
`web/src/components/milestones/MilestoneRowMenu.vue` (item 4; the second
is the table's own row control: a named extension of the brief's
"MilestonesTable.vue", one class, its band the wide mount's `band` prop since the
fix round). Z5 `web/src/components/ui/TorEntityId.vue` (item 5) and
`web/src/components/detectors/DetectorsSection.vue` (item 6: its comment). Z6
`web/src/styles/base.css` (item 7: one rule; since the fix round, item 4b's coarse
floor too, keyed on the wide table's marker class so the table sources keep the
tier lines' media). Z7
the unit cells: `web/tests/filterGroupsEditor.spec.ts`, `milestoneCombobox.spec.ts`,
`attachmentChipVerbs.spec.ts` (new), `milestones.spec.ts`, `ui/TorEntityId.spec.ts`,
`statusContrast.spec.ts`. Z8 the journeys:
`settings-filter-group-membership.e2e.ts`, `milestone-picker-keyboard-model.e2e.ts`,
`report-attachments-sheet.e2e.ts`, `ds-milestones-list.e2e.ts`,
`entityIdPrefixOnFill.e2e.ts`, `detectors-id-column.e2e.ts` (new). Z9
the docs and baselines: `web/styleguide/TorEntityId.md` (one sentence),
`web/STYLEGUIDE.md` (the island pattern names the verb; a floor stands
on the pointer's media), the eight entity-id PNGs under
`web/tests/visual/__screenshots__/` and every other baseline that shows
an interactive id (the styleguide sections mounting one:
`TorDetailHeader`, `TorListRow`, `TorPopover` among them), each named at
the first visual run. Z10 the five delta files. NOT TOUCHED: the picker
files, `ui/TorPopover.vue`, `ui/layers.ts`, `ui/TorDialog.vue`,
`ui/TorSheet.vue`, `tokens.css`, `brand.css`, `App.vue`, the shell.

THE DELTAS (each MODIFIED block cut from the CURRENT main spec's own
bytes by `~/.tmp-ci/nto-spec-logs/build-deltas.py`; `--check` the
landing's proof; every span a pure addition: zero words lost):
design-system MODIFIED "The coarse-pointer floor reaches the named
sites" (three table rows, the tiers paragraph, three scenarios) and
"The milestone picker's panel is a dialog over its list" (one
scenario), ADDED "A List table's wide wrap is the containing block of
its rows' positioned parts" and "A ghost verb's hover keeps the
family's margin on any ground"; web-ui-settings MODIFIED "Grouped saved
filters" (a paragraph, a scenario), ADDED "The Detectors registry's id
column keeps the chip room"; web-ui-reports MODIFIED "The Attachments
tab is the globals master-detail" (one scenario); web-ui-shell
MODIFIED "One entity id rendering" (a paragraph, a scenario);
web-ui-defects MODIFIED "The defect picker's Attach verb reads the
hover tier on the cursor's row" (a supersession paragraph, a scenario).

THE ORDER: the two files the picker batch's zone map still names
(`MilestoneCombobox.vue` its Z4, `milestoneCombobox.spec.ts` its Z7;
that batch's fix round landed at `631be799` without touching either)
open after that batch's close, one owner at a time (the master's order;
met: the batch closed at `6ae1ba59`); then items 5 and 6, item 4 with
its two halves together, the rest in the dispatch's order; one commit
per item (A10: one fix round answers both reviews). THE TIERS: GLM-5.4
the implementation and the spec's round 1, GLM-5.3 the re-checks and the
UI review. THE UI REVIEW's SUBJECTS: the Filters page at 390 touch and
1440 (item 1); the milestone panel at 1440 and 390 (item 2); the
Attachments sheet at 390 and 820 touch and the plane at 1024 touch and
1440 (item 3); the Milestones page at 1024 mouse and touch and at 1440
(item 4); every interactive id's mount and the styleguide's two sections
(items 5 and 6); the picker's verb, the canvas ghosts and a sheet's
ghost in both themes (item 7).

## 8. The returned items

- **The phone tier's own milestones rows** (390 and 820 touch: the same
  two triggers 24 by 24). MEASURED, both shapes: the house's band plus
  a 44 wide box reads 44 by 24 on the expand verb (the band eaten by
  the row's own counts line) and 44 by 34 or 44 on the trigger; a 44 by
  44 box reaches the floor on both and grows every row 44 to 64. A
  TorListRow budget ruling (the two lines' room under a coarse
  pointer): the owner's. The page has no S-C5 sweep (the landed sweep
  reads the Defects surface alone): the test batch's.
- **The milestones run link** (a text link: 8 by 20 at 1024 touch, 28
  by 18 at 390 and 820 touch): its floor is the counts line's height
  (the band is eaten by the next row): the same budget ruling.
- **The registry chip's coarse hit**: 132 by 42 at 390 touch (2 px
  eaten, unmeasured where): the test batch's: the registry's own S-C5
  sweep, never run.
- **A long milestone name on a touch device**: no `title` is reachable
  by touch; the panel (after item 2), the table's name cell and the
  trigger all carry one and show a cut name; a sighted keyboard reader
  under the arrows is in the same case (the rows take no focus): a
  wrap rule at the phone tier is the owner's ruling.
- **An id at 11 px in the Defects tab** (`ResultDefectsTab.vue`'s
  `.rdt-idc { font-size: var(--tor-text-2xs) }`: the token reads 11 in
  its scale scope, below the 12 px content floor): a host's override
  on the primitive's size; the primitive's or the micro's class.
- **The danger family's doubled wash** (`.tor-btn.danger:hover` on a
  hovered row): unread, a hypothesis of the same class; the button
  family's next batch measures it.
- **The gate's margin**: the contrast gate passes 4.5028 at its 4.5
  floor: `fix-contrast-gate-mechanics`' queue.
- **Observations, no action**: the registry's real rows read 121 and 120
  where the scratch mount read 125 (the proportional face follows the
  id's glyphs: the fixed track's reason).
