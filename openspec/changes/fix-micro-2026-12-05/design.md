# Design: fix-micro-2026-12-05 (the UI half)

One lane, five items, each its proposal line. The laws and tokens are
cited; the diffs and the pairs are the oracles. The owner's words of
2026-12-05, verbatim: "Make sure we can finish everything today".

## 1. The ring: the class goes, L37 forbids the pairing

THE BASIS: base.css "THE FOCUS RING" (DESIGN.md §5.1.7, candidate D):
the halo is an OUTLINE on its own layer above every shadow;
`.tor-ring-inset` is for rows and tabs INSIDE a scroller, where an
outer ring would clip. The eight verbs are free-standing buttons, so
the halo is their ring (the customs editor's verb since `52a6bcdb`).
No CSS moves: Q1's alternative, an inset ring that contrasts on a
fill, is a second ring colour for one class pair.

L37, THE NEXT FREE ID (the anatomy's laws hold L26 to L36), sits IN
the ratchet loop (`LAW_IDS`): its known lists are empty by
construction (the eight sites are fixed in the same commit) and the
closeout block pins them empty. THE GRAMMAR: a static `class` or
`v-bind:class` attribute whose tokens include `tor-btn`, `primary`
and `tor-ring-inset`, any order, a multi-line attribute included;
`.vue` and `.ts` under `web/src`. A ghost or danger verb keeps its
inset ring (its fill is not the ring's colour): not flagged. A
`:class` BINDING is invisible (the template laws' documented limit,
L21's arm). The waiver marker counts as for every ratchet law; none
stands. `LAW_IDS` grows, so the two registry pins (L1 to L25) read L1
to L25 and L37.

## 2. The create editor's focus law (the item-8 law)

The section owns the focus (the `v-if` swap removes the verb): New
opens the editor and the message field takes focus; Cancel returns to
New, re-mounted by the same `v-if`. A LANDED CREATE follows the accept
law's last step: the created rule's Edit in the main list, else New.
The return reveals its target (block 'nearest'): the tall editor's
collapse leaves New or the new row's Edit above the scroller's top.
Fix round 2 (the master's ruling on the re-check): EVERY return in the
section reveals its target by the default (`reveal = true`); the three
opens pass `false`: an open never scrolls.
Q2 names open and Cancel; its title is "the create editor drops focus
to BODY", and a landed create dropped there too (the strip's verb went
with the editor). That third path is the lane's reading, stated for
the spec review to keep or strike.

## 3. The delete strip and the disabled verb

Pins like the item-8 one: arm Delete, then Cancel and Escape: Delete
focused; confirm: the section's toggle focused (`onDeleted`, stated in
the plugin rules' design 9, entry 6). `cancelStrip` focuses its verb
only when the verb is there and ENABLED; else the message field. The
reachable case: a strip armed, then the 2×2 block put back to the
row's shape (not dirty, the checked answer not stale, so the strip
stays armed and its verb reads disabled).

## 4. The legend at 390: the builder's hide mode, the labels untouched

THE BASIS: the chart language's legend rule (fix-audit-cluster-3,
finding 9): a body that cannot hold the legend's row drops the block
in auto mode; the tooltip lists every series with its colour. The
run-totals card above the trend is the sheet's colour key.
`RunOverviewView` passes the builder's `display.legend = 'hide'` at
the compact tier (640px and below, `useViewport`), nothing above it.

- NOT `compact` in the context: that is the whole compact chart law,
  and its label budget would turn the sheet's one full run label into
  two stubs truncated to the slot.
- NOT a measured width threshold: a number tuned to one font and five
  words (P2-1's lesson: a measured value is not a token).
- The chart is KEYED by the tier: ECharts merges options, so a legend
  already drawn would outlive the option that dropped it (a window
  narrowed across 640 with the sheet open).

## 5. The masks and the baselines

`SHARED_MASKS` gains `[data-testid="nav-info-text"]` (the rail's tail
line; the bottom sheet's tail row wears the same testid) and
`[data-testid="about-ui-build"]`. THE MEASURED RECIPE (the suite is
`describe.serial`, so each cell ran alone): on the tree before this
change, without the masks, eight of the twelve keyViews cells were red
(the stamp ALONE put the runs cells 1,857 and 1,863 pixels over the
1,296 threshold); with the masks every cell's count grows by one
constant, the pink box (about 7,500 pixels: it differs from the stamp
text a baseline carries), and the tree with this change reads the same
counts as the tree before it with the masks (items 1 to 4 move no pixel
at 1440). So the brief's two report cells are among eight already red,
and all twelve refresh: a half-refreshed set would leave ten cells red
by this change's own box. A pin holds the two selectors in the list and
their testids in the source.

## 6. The evidence and the gates

Pairs from the before binary and the after binary, one demo seed, a
demo copy on :8681, never :8670: 1440, 820 and 390, both themes, the
clock frozen, reduced motion. Item 1: the five policy verbs focused by
the keyboard, the detectors' three by their class lists. Gates through the devtool; single spec files at two
workers; `just lint` once at the end; the full `just check web` last,
after the readings' sentinel (`READINGS-DONE`).
