# Design: fix-report-anatomy

## 0. The ruling, and what binds

The owner's words (2026-12-04, about 09:00), verbatim, in order, on the
master's offer of `seven`, `wrap` or `prefix` for the report head's run
id: "58px", then "Then use 88".

Read as law (the master's reading, carried unchanged):

- **R1, the form**: the id renders its full display form, the entity
  prefix plus the last seven characters (`RUN-2S4RW67`, AGENTS.md hard
  rule 7), the full id in `title`. No shorter form, no front-cut.
- **R2, the place**: the id sits ON THE SUB ROW (`.rp-sub`, the row
  under the h1 that `TorPaneHeader`'s count line was cut from), ON ONE
  LINE: the id never breaks inside itself.
- **R3, the height**: the head's height stays equal (145 px at 1440,
  140 at 390 on the nightly parity run, 125 at 820) and the page below
  the head does not move.
- **R4, the source**: the 30 px missing at 1440 and the 6 missing at 390
  come from the sub row's own content or spacing, named by
  measurement; never the type size, never the id's form.

Lane E's record (`_work/briefs/impl-anatomy-e.report.md`, its section
0) is the before: 58 px free at 1440 and 82 at 390 against the 88 the
id needs (80 px of id plus the row's 8 px gap); the top row has 68;
the fact line is full on real runs.

## 1. How it was measured

A demo copy built from the tip (`6210f0bd`): the web bundle and the
binary built in a clone (`dev demo rebuild` with `DEMO_PORT=8677`),
the live demo's database copied through SQLite's online backup (the
demo on 8670 untouched), served on `127.0.0.1:8677`. A read-only
Playwright probe (Chromium; a fresh context per cell; UTC; reduced
motion; localStorage cleared, then the theme key) opened each run's
report at 1440, 820 and 390 in both themes and read every child of
`.rp-sub`: its box, paddings, borders, font size, and the leaf boxes
inside the milestone control; the row's width, gap and line count;
the head (`.rp-head`) and title block heights. The probe, its log and
the method: `$HOME/.tmp-ci/fa-report-probe/` (`subrow.mjs`,
`matrix.log`).

Light and dark measured identical to the tenth of a pixel on every
cell (the geometry is theme-free); one column per width below.

## 2. The measured sub row (the parity run, `ci-nightly#1`)

The run: verdict failed, lifecycle finished, finish explicit,
milestone "Release 1.3" assigned manually. The demo copy reproduces
lane E's journey-seed numbers to the pixel (57.9 free at 1440, 81.9
at 390, the head 145 and 140).

| Item of `.rp-sub` (in order) | 1440 | 820 | 390 |
|---|---:|---:|---:|
| `TorStatusChip` compact, "failed" (text 32, padding 9 + 9, border 1 + 1) | 52.0 | 52.0 | 52.0 |
| the lifecycle word, "finished" (`.rp-dim`, 12 px) | 44.0 | 44.0 | 44.0 |
| `MilestoneCombobox` compact, "Release 1.3" + "manual" | 172.1 | 172.1 | 172.1 |
| of which: border 1 + 1, padding 8 + 8 | 18.0 | 18.0 | 18.0 |
| of which: the tag glyph 12 + its gap 6 | 18.0 | 18.0 | 18.0 |
| of which: the name "Release 1.3" | 64.0 | 64.0 | 64.0 |
| of which: the source badge "manual" 48.1 + its gap 6 | 54.1 | 54.1 | 54.1 |
| of which: the caret 12 + its gap 6 | 18.0 | 18.0 | 18.0 |
| the row's gaps, 2 x 8 | 16.0 | 16.0 | 16.0 |
| **used** | **284.1** | **284.1** | **284.1** |
| the row's width (the title block's 12 + 12 padding inside the pane) | 342 | 740 | 366 |
| **free** | **57.9** | **455.9** | **81.9** |
| the id plus its gap (lane E's real `TorEntityId`: 80 + 8) | 88 | 88 | 88 |
| **short** | **30.1** | none | **6.1** |
| the head (`.rp-head`) / the title block | 145 / 100 | 125 / 80 | 140 / 95 |

The id's own width: lane E measured the rendered `TorEntityId` at 80
px at every width. The probe's CSS replica of it (the scoped rules
copied inline: inline-flex, gap 3, `--tor-text-min`, mono) read 80.0 at
1440 and 82.5 at 820 and 390, unexplained; the chosen source must
therefore leave a spare of at least 3 px at every width, and the gate
(section 6) measures the real component, never the replica.

The runs that already wrap today (the exception states, section 5):

| Run (demo copy) | sub row items | used | 1440 | 820 | 390 |
|---|---|---:|---|---|---|
| `live-run-44`, finished by timeout | chip 52, "finished" 44, "finished by timeout" 105, milestone "Unassigned" 117.4, gaps 24 | 342.4 | 2 lines, head 155 | 1 line, 125 | 1 line, 120 |
| `scale-nightly#1`, finished by implicit-batch | chip 52, "finished" 44, "finished by implicit-batch" 137, "Unassigned" 117.4, gaps 24 | 374.4 | 2 lines, 165 | 1 line, 125 | 2 lines, 165 |

The two hidden runs of the demo render no title block (their report
page shows the hidden state); they were not measured.

## 3. The candidates, and the chosen source

Each candidate is named with the pixels it frees on the parity run's
row once the id is in it (three gaps), whether it lies in this
change's zone (the report view and its sub row), and its harm. The
row has no separator glyphs; its separators are the flex gap (C2,
C3). The fact line's ` · ` separators (`TorMetaLine`, 6 px sides) sit
on the other row and free nothing here.

| # | Candidate | Frees | In zone | Harm |
|---|---|---:|---|---|
| C1 | the resting lifecycle word "finished" (and its gap) | 52.0 | yes | the resting state is said by absence; every other state keeps its word |
| C2 | the row gap 8 to 4 (`--tor-space-1`) | 12.0 | yes | the chips crowd; the head's other rows keep 8 |
| C3 | the row gap 8 to 0 | 24.0 | yes | the items touch; still 6.1 short at 1440 |
| C4 | the milestone's source badge "manual" | 54.1 | no | hides "manual always wins" from the glance; `MilestoneCombobox.vue` is shared with `UnassignedRunsLane.vue` |
| C5 | the milestone's tag glyph | 18.0 | no | the name loses its "milestone" cue |
| C6 | the milestone's caret | 18.0 | no | the dropdown loses its affordance |
| C7 | the milestone trigger's padding 8 to 4 | 8.0 | no | the control's box law |
| C8 | the status chip's padding 9 to 5 | 8.0 | no (`ui/TorStatusChip`) | every chip's shape |
| C9 | the title block's side padding 12 to 8 | 8.0 | yes | moves the h1 and the fact line; the fact line may change rows |
| C10 | the type size | | | forbidden (the brief; the 12 px floor) |
| C11 | the id's form (`seven`, no prefix, wrapped) | | | forbidden (R1, R2) |

Gaps alone cannot do it: with every gap at 0 the row needs 348.1 px of
a 342 px row at 1440 (C3).

**THE CHOSEN SOURCE: C1, the resting lifecycle word.** A finished
run's sub row stops printing "finished".

Why C1 is the least harmful:

1. **It is redundant on the run it leaves.** The lifecycle has three
   values (`Lifecycle`: live, finished, closed). Live keeps "live now"
   with its pulsing dot (and the top row's live dot and the run
   switcher's live mark beside it); closed keeps "closed"; a
   non-explicit finish keeps "finished by <reason>". Finished-by-
   explicit-finish is the resting state, and the fact line already
   reads "started … · ran 3m 2s" for it. The three states stay
   distinguishable: word plus dot, word, no word.
2. **It removes a stutter.** A run finished by timeout reads today
   "failed finished finished by timeout"; after, "failed finished by
   timeout".
3. **It frees the most** (52 px, at every width): 21.9 px spare at
   1440, 45.9 at 390 on the parity run, past the 3 px replica margin.
4. **It stays in the zone and in the row**: no shared component, no
   primitive, no other row moves; every changed pixel lies inside the
   masked head region.

Rejected combinations: C2 with C5 and C6 also reaches 48 px but
reaches into a shared component and strips two affordances; C2 is not
needed once C1 lands, and the row keeps its 8 px gap (the head's
rhythm).

The arithmetic after C1, the id last with its gap:

| Run | items + gaps | 1440 (342) | 820 (740) | 390 (366) |
|---|---:|---|---|---|
| `ci-nightly#1` | 52 + 172.1 + 80 + 16 = 320.1 | 1 line, spare 21.9 | 1 line | 1 line, spare 45.9 |
| `live-run-44` (timeout) | 52 + 105 + 117.4 + 80 + 24 = 378.4 | 2 lines (2 today) | 1 line | **2 lines (1 today)** |
| `scale-nightly#1` (implicit-batch) | 52 + 137 + 117.4 + 80 + 24 = 410.4 | 2 lines (2 today) | 1 line | 2 lines (2 today) |

On lane E's journey-seed runs (the gate's runs; its sub-row free
widths measured with "finished" in the row): `journey-xss#1` 113, 511,
137 free becomes 165, 563, 189; the bare 1440 mount 179 becomes 231;
the empty run 89 and 113 (1440, 390) become 141 and 165: the id fits
on one line on every gate run.

## 4. The id: form and place

- Through `TorEntityId`, `kind="run"`, `:id` the run's id, the default
  text form (no action, no glyph, no chip): `RUN-` plus the last seven
  characters (the display form `lib/entityId` owns), the full id in
  `title`, the prefix muted and the tail in primary ink (the
  primitive's two-tone).
- LAST in the sub row, after the milestone control, so the reading
  order stays verdict, state, milestone, id; where an exception state
  wraps the row (section 5), the id moves to the next line whole.
- One line by construction: the primitive is `inline-flex` and
  `nowrap`; nothing in the host may override its `white-space`,
  `display` or width.
- The h1 stays the run's name (with its `shortId` fallback, S6).

## 5. Where the row's content runs long (a ruling for the review)

The sub row's content varies by run: the milestone's name (capped at
22ch, about 158 px), a non-explicit finish reason (105 to 137 px on the
demo), the hidden tag. The net budget of this change is the id's 88 px
less the freed 52: **a run's sub row has 36 px less room than today**.
So a row that today holds one line owes the id those 36 px, and the
milestone control's name pays them (E1 below); a row that wraps today
keeps its line count or loses one. Measured:

- the id never breaks inside itself (R2 holds on every run);
- every gate run keeps its height (section 3: the least free after is
  the parity run's 21.9 at 1440);
- **one measured demo cell grows**: `live-run-44` (finished by timeout)
  at 390, its sub row from one line to two, the head 120 to 140 px
  (+20); the other exception cells keep their line counts;
- by arithmetic, the floor follows the WIDEST verdict chip (the chip's
  width follows its word: failed 52, passed and broken 60, skipped 64,
  unknown 72, no results 76 measured, 78 by the code review): after the
  widest chip, the id (80 px, measured at every width) and the control's
  frame (108.1 px with the manual badge), the 342 px row at 1440 leaves
  342 - 78 - 16 - 80 - 108.1 = 59.9 px of name and the 366 px row at 390
  leaves 83.9: the floor is ONE value, 59 px (fix round 1; the first
  figure, 85 px, was measured with the "failed" chip alone and let the id
  add a line on every other verdict). A smaller basis costs the narrower
  chips nothing: the control still grows to the line's leftover. A manual
  milestone name wider than the leftover is ellipsized and one line
  before stays one line after; a wider name wraps today already.

RULING E1 (the opus review, round 1): the id never adds a line. A sub
row on one line before this change is on one line after, on every run,
and no head grows. The rest of the 36 px comes from the milestone
control's NAME in its compact form (the report's alone:
`UnassignedRunsLane` passes no `compact`): it yields width before the
row wraps, ellipsized down to a floor this section names by
measurement, its full name in the trigger's existing `title`. A row
whose name cannot yield enough above the floor (a finish reason or the
hidden tag beside a short name) takes the id, whole, onto the second
line (+20 px), as long rows wrap today. A row that wraps today on its
name alone may close to one line (the UI review reads it). ZONE:
compact-only rules in `MilestoneCombobox.vue` (`milestones/**`), a
grant to this change (design 9). MECHANISM: in a wrapping flex row a
line breaks on each item's max-content, so an ellipsis alone never
yields before the break; the compact control's root is computed for
the break at its frame plus the floor and grows back to its natural
width (for example `flex: 1 1 <frame + floor>; min-width: 0;
max-width: max-content`, its trigger and name free to shrink), and
the floor is ONE name width at every width: the smaller of the
measured pair, taken after the widest verdict chip (59 px, the fix
round's figure; see the arithmetic above).

## 6. The pixel gate's law for this view

The before is the tip with the exemption (after `add-ui-page-anatomy`
task 5); the after is this change. The cells: the sweep's 36 report
cells (`report`, `-bare`, `-compare`, `-detail`, `-empty`, `-external`,
three widths, two themes) plus lane E's 52 (the sweep's run and the
parity run at three widths and two themes, and the compact summary
sheet), the clock frozen, reduced motion, fonts settled.

- **G1, the masks**: the four regions lane E's letter had, painted on
  both sides: the pane head (`.rp-head`, the whole head box, so the
  sub row's changes lie inside it), the filter bar, the id's box, the
  pill's word; plus the tooling's volatile stamp.
- **G2, the head's height**: on every cell the head box's height after
  equals the before, to the pixel.
- **G3, the page below unmoved**: outside the masks, Playwright's
  comparator at the visual suite's threshold (`maxDiffPixelRatio`
  0.001) passes on every cell, and the top of the first element under
  the head (the pane tabs strip) sits at the same y.
- **G4, the id on one line**: on every cell the id's box height is one
  line (its prefix and tail share one top), and its text is the
  display form.

## 7. The three equal swaps, and the INTERIM rules

From lane E's labelled, unlanded patch for the sub-row placement
(`E-attempt-r1-subrow-NOT-LANDED.patch`, re-applied on the tip, not
copied blind):

1. The pane head onto `TorPaneHeader` level 1, two rows: the top row
   (the crumb row and the Overview verb in `nav`; the live dot, the
   fullscreen and the more menu in `actions`, each slot one wrapper at
   the master's 8 px pitch); the title row (the run's h1) followed by
   the host's title-block tail (the sub row and the fact line), the
   one unit the scroll fold returns.
2. The filter bar onto `TorFilterBar` (the one `TorFilter` with its
   `searchGrammar` hook in `search`; the quick row and the counts in
   theirs).
3. The verdict pill and the defect chips lowercase: `.ov-verdict`
   (`RunOverviewView.vue`) and `.rdt-chip` (`ResultDefectsTab.vue`)
   lose `text-transform: capitalize` (R-U4).

The six INTERIM host rules (lane E's report section 4, a to f), each
named beside the hand rule it copies, each with zone P as its removal
owner on the anatomy's closeout list (the precedent of A2, D and F):
(a) the h1's 4 px under it; (b) the fold's three rules on the
primitive's title row, and the fold's `frees` measuring both the
primitive's row and the host's tail; (c) the compact top row 44 px
with 0/4 padding and a 4 px gap; (d) the compact verb 32 px, padding
2/8; (e) the compact title at sm on one line, 2 px under; (f) the
compact filter bar's 4 px gap.

The overview pane's title stays (lane E's parity check: OUR addition,
the vendored report carries one title; recorded, not swapped).

## 8. The exemption lifted

`TestRunReportView.vue` leaves `ANATOMY_EXEMPT` and joins
`MIGRATED_VIEWS` (`rows: []`) in the same commit that puts it on the
anatomy. L26 to L36 then read it: one `TorPaneHeader` (L26), no hand
page-title rule (L27: `.rp-title`'s md/600 rule retired by swap 1), the
filter inside `TorFilterBar` (L28, L29), the status word's case (L36).
`KEPT_FILES` is unchanged (the report's internals stay outside the
reach).

## 9. Zones

One lane, one zone: `web/src/views/TestRunReportView.vue`; the two
capitalize lines in `report/RunOverviewView.vue` and
`report/ResultDefectsTab.vue` (kept files: the removals are tasks);
`web/tests/designLaw/migratedViews.ts` (the one entry moved; the
shared file's owner at the landing is this lane); the report's specs
(`web/tests/testRunReport*.spec.ts`, `reportBackNavigation.spec.ts`,
`mobileReportCompact` and the other pins on the old head's classes),
its journeys (`ds-report-*.e2e.ts`) and its visual baselines
(`report-*`).

THE MASTER'S ZONE GRANT (2026-12-04): `MilestoneCombobox.vue`'s existing
opt-in `compact` prop (a class with no rules today;
default off; only the report's sub row passes
it; `UnassignedRunsLane` does not) is GRANTED to this change: no open
change owns the milestones zone today; its first rules add a
truncating name
with an ellipsis while the control's existing tooltip keeps the full
name; nothing else in that file moves.

Not touched: `MilestoneCombobox.vue` outside its compact rules (by the
grant above), `ui/**` (zone P's), the tree, the status letters,
`.tor-type-v1`, `ComposedResultDetail`.

## 10. Acceptance, and the mutants

What the tests pin (the mechanics are the implementer's, A4):

- the sub row of a finished, explicitly finished run holds no
  "finished" word; a live run's holds "live now"; a closed run's
  "closed"; a timeout finish "finished by timeout" once;
- the id: text `RUN-` plus the last seven characters of the run id,
  `title` the full id, the last child of the sub row;
- G1 to G4 on every gate cell (the pixel gate, the lane's evidence);
- L26 to L36 green with the report listed; the visual baselines
  refreshed with their diffs read.

The mutants, each red:

| Mutant | Red on |
|---|---|
| the id wrapped to two lines (the host sets the id `white-space: normal` with a width that drops the tail under the prefix) | G4 (two tops); G2 (the head taller) |
| the head 20 px taller (a 20 px margin under the sub row) | G2 on every cell (145 to 165, 140 to 160) and G3 below |
| the pane tabs strip 4 px lower, the head's height equal | G3 (the strip's top and the comparator outside the masks) |
| the word "finished" restored on resting runs | G2 on the parity cells (the id alone wraps to a second line: 145 to 165 at 1440, 140 to 160 at 390) and the sub-row pin |
| the prefix dropped (the tail alone) | the id pin and the display law's scenario (the delta); a hand-built `RUN-${…}` string is L1's red |
| "closed" or "finished by timeout" dropped with the resting word | the sub-row pin |
| the hidden tag dropped with the resting word | the sub-row pin |
| the report listed in `ANATOMY_EXEMPT` while still in `MIGRATED_VIEWS` | the anatomy block's listed-once check |
| the report moved back to `ANATOMY_EXEMPT` | the growth check against a base that lists it: run at the committed-tree re-check and recorded there (in the lane's clone the base predates the entry and the check passes) |
| the compact rules reduced to the name's ellipsis alone (no basis at the floor) | the band cell of task 5.3 (the id wraps, the head +20) |

## 11. Review tiers and the order

Spec: opus, two rounds at most (A5). Code: sonnet, by mutation (A9).
UI: opus on the pairs, both themes, three widths (the parity surface),
in parallel with the code review on one commit (A10). Lands AFTER
`add-ui-page-anatomy` task 5, which adds the exemption this change
lifts; the before cells are shot on that tree.

## 12. Risks

- The real id renders wider than 80 px at some width: the spare is
  21.9 at 1440 and 45.9 at 390; G2 and G4 catch any overflow; the lane
  logs the real width at each width and recomputes section 5's band
  from it (task 5.1).
- Long content: section 5's band of milestone names yields through the
  compact prop (E1, overturned by the opus review: the id never adds a
  line); a yielded name is read whole in its `title`, and the UI
  review reads the band's cells; a row whose name cannot yield enough
  takes the id onto a second line (+20 px).
- The six INTERIM rules outlive their reason if zone P never absorbs
  them: each carries its removal owner.
