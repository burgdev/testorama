# Design: improve-web-performance

Basis: the owner's order of December 26 ("make sure web performance is good and
feels snappy"), the owner's ruling in `add-web-scale` ("In flat make it a
proper infinity list, but dont load all into dom. … Same for hierarchy with
many tests"), DESIGN.md's motion system, the design-system laws, hard rule 6.

## The measured state

Base `acc352f3`, the seeded journey world plus the 10,000 result run, one
production build, Chromium, medians of three visits with an empty cache. "After"
is a throwaway prototype of the rulings below (not the implementation), measured
by the same scripts. The profiles:

| Profile | Screen | Processor | Line |
|---|---|---|---|
| Desktop | 1440 by 900 | 4 times slower | none |
| Phone | 390 by 844 | 4 times slower | 165 ms, 8 Mbit/s |
| Slow phone | 390 by 844 | 6 times slower | 562 ms, 1.4 Mbit/s |

The box is shared: the pairs below were taken in one hour with a clean idle
floor (16.5 ms, 16.7 at 4 times slower), no proof of a quiet box (R13). Busy
runs were two to three times slower; the measurements file keeps them apart.

### The report tree of 10,000 results, desktop screen

The tree arrives opened to the first failure: 2,703 rows and 36,320 elements.

| | Before, full speed | After | Before, 4 times slower | After |
|---|---|---|---|---|
| Rows mounted | 2,703 | 25 | 2,703 | 25 |
| Open a test | 504 ms | 48 | 2,280 | 160 |
| Next test | 464 | 48 | not run | 104 |
| Fold / open a group | 456 / 272 | 48 / 40 | not run | 80 / 96 |
| Commit / clear a filter | 32 / 192 | not run | not run | 104 / 72 |
| "Failed" quick filter | 1,120 | not run | not run | 192 |
| Report menu | 528 | not run | not run | 112 |
| Frames dropped in 2 s of scroll | 23 | 0 | not run | 7 |
| Main thread at rest, of 1.6 s | 653 ms | 148 | | |

The detail sheet on a phone, 6 times slower: opening 4,280 ms before and 240
after, closing 2,616 and 184.

Four causes. The tree is recursive and mounts every open row. Each leaf's number
walks its siblings: a level of 200 costs 200 times 200 reactive reads. Every
row's Preact islands paint twice on mount. At rest, the live dot's animated
shadow repaints the page each frame.

A live run (600 results, six waves of 20, 4 times slower): one wave costs 1,106
to 2,006 ms of main thread before and 139 to 419 after, median 1,191 and 148.

### The arrival

Script on the first visit (KB compressed) and seconds until the view's rows are
shown: the rows, not the largest paint, which on the report is a late code block
in some visits and the head in others.

| View | Script | After | Phone | After | Slow phone | After |
|---|---|---|---|---|---|---|
| Projects | 326 | 329 | 2.1 | 1.4 | 7.1 | 5.7 |
| Test runs | 385 | 388 | 3.2 | 2.9 | 11.1 | 8.6 |
| Report, a test open | 1,036 | 525 | 5.1 | 3.9 | 16.8 | 11.7 |
| Test case | 607 | 374 | 3.8 | 2.6 | 11.0 | 8.3 |
| Defects | 537 | 542 | 4.9 | 4.3 | 15.1 | 13.1 |
| Storage | 324 | not run | not run | | 9.6, busy box | |
| Settings | 410 | not run | not run | | 11.3, busy box | |

The test cases page was not loaded: its budget of 450 is the build's graph with
R6 (417 KB) and about 4 percent (today's median is 410). On the slow phone a
prototype of R6 and R7 alone (report 12.7, test case 9.7) leaves the rest to R9.

**On the desktop profile the gain is small, except on the largest run.** Five
rounds, the three builds in turn, median and range of the time to the rows:

| | Base | R6 and R7 | All |
|---|---|---|---|
| Report, 10,000 results | 3,068 (2,686-3,383) | 2,142 (1,759-2,585) | 2,317 (1,438-3,046) |
| Report, small run | 2,269 (1,530-2,337) | 1,927 (1,763-2,122) | 2,225 (1,671-2,960) |
| Test case | 1,508 (960-1,926) | 1,305 (1,216-1,749) | 1,396 (1,207-1,702) |
| First paint, the three pages | 672 to 788 | 696 to 724 | 884 to 960 |

The small report and the test case stay inside the spread (the first paint: R9).

The five biggest files, compressed: `metricCharts` with the chart engine 224 KB
(report, test case, test cases, dashboards), `ComposedResultDetail` with the
markdown renderer 223 (report), `vendor` 209 (every view), `TorCodeEditor` 146
(no view at arrival), `useRegistryBulk` 72 (report, Defects).

- The report loads two engines that a test without a chart and without markdown
  never uses. A comment in `ReportDetailBody.vue` says the chart engine must
  stay out; `AttachmentChip`, `MetricPlot` and `metricCharts` import it anyway.
- A view's files are asked for after the shell has run. On the slow phone that
  is about 5 s in, then 30 to 90 files share six connections.
- On a phone the report's head grows from 35 to 84 px when the run lands and
  pushes the tabs down by 69 (layout shift 0.193); the test case head grows by
  23 (0.184).

### The probe that is red at the base

`perf.vis.ts` measures three motions on the styleguide at 4 times slower. On a
quiet box it is red for one frame, counted twice: the whole card mounts in one
frame (87.5 ms wall, 21.9 of budget time against 16.7, script alone), and the
dropped-frame check counts the same moment again as 66.7 ms wall. The probe's
own faults show on a busy box (20 dropped frames): that check reads the whole
run, it holds a slowed wall time against 25 ms, and no idle floor is measured.

## Rulings

**R1. The tree is one flat list of its open rows, windowed.** The component that
owns the tree walks the open levels once and yields rows with their depth, leaf
number, position and set size; the house helper picks the window. *Why flat*: a
nested tree cannot be windowed by one scroller, and the test cases tree is
already built this way. *Parity* (hard rule 6): the same rows at the same
heights with the same pixels, so this is no difference. The prototype's first
screen at rest differed from the base in the live dot alone (24 pixels, R5), on
the largest and a small run at 1440 and 390. *Heights are measured, not
assumed*: a row stands 36 px, 30 at 640 px and under, 44 on a coarse pointer, and
the load-more row 36 at every tier; the estimate for a row not yet mounted is
that of its kind and tier. The prototype used 36 px for every row, and at 390 px
without touch its scrollbar stood for 97,317 px instead of 81,249. P1 and P2 run
at 390 with a coarse pointer too. The nesting containers
leave the markup; level, position and set size replace what they told a screen
reader. *What is lost*: the browser's own find no longer sees rows out of view,
as on the test cases list today. The filter field finds them.

**R2. What a reader does to a row survives the window.** The keyboard walks the
flat list, not the document. The focused row stays mounted outside the window. The
reveal belongs to the expand act, so rows that the scroll mounts do not animate.
The report's flat list, up to 500 rows a page, gets the same window. Rows that a
live wave adds above the window do not move the reader: the row at the top of the
scrollport keeps its place. Below 1024 the failed tests of `improve-run-view`
stand above the tree in the same scroller, and come, grow and leave without the
tree's size changing. The helper reads the tree's place again only when the rows,
the tree's size or the scroller's change, so it also follows what stands above it.

**R3. The helper never mounts the whole set.** Today `useVirtualList` answers
"no scroller yet" and "no box" with every row. The report hits both: a detail
link renders the tree before its scroller is known, and a search hides the tree
with `v-show`. *In the unit world*, which has no layout, the helper's old answer
keeps the existing specs true; how the two worlds are told apart is the
implementer's, but a browser never gets the old answer. The unit cells of P5 and
P6 stage the browser's world and assert its answer.

**R4. An island paints once per change.** `PreactIsland` paints on mount and
again from its watcher. One of the two leaves. The mount's effects run with its
paint: the design system may finish a view in one (`CodeViewer` highlights
there), and held to the next frame the reader sees it unfinished.

**R5. The live dot's ring moves by transform and opacity**, as the motion system
says and as the keyframes' own comment describes. The ring is the same size at
the start and the end, over the same time. Its middle frames are a scaled disc
where today a shadow spreads. That is a difference, recorded here; the UI review
reads it at both themes, and under reduced motion the dot is as today.

**R6. Heavy parts load when something needs them.** The chart engine and the
markdown renderer sit behind the parts that draw them; the pure option check
leaves `metricCharts` for a module without the engine; the Defects tab's views
and the metric history load with their tab or section. *Place is held*, so the
late part moves nothing. A Markdown document's held box keeps its source text's
shape; its landing may move what stands under it by the difference between the
source's and the drawn document's height, once — the frame's 150 px first stand
is gone. A box the host sizes, like the chart's, moves nothing.

**R7. The search index is asked for by its readers**: the tag menu when it
opens, a label filter when one is active. The rows' own data carries the full
name, so the name search needs no index. While the index is on its way, a label
filter shows what the server returned for it.

**R8. One small read of the mount stays on arrival** (the master's ruling). The
index was the only thing the report asked of the report mount, so without it a
mount that refuses a live session would go unseen. After the first paint, behind
the report's own reads, the page asks once for the mount's `statistic.json`,
with the address's `show=hidden` as the index has it today. A refusal takes the
standing path: the state replaces the page. Any other failure is silent, as
today. Retry repeats this read, and the index's only if a reader had asked for
it. The standing requirement "A refused session shows the state, never a second
redirect" is untouched and not in the delta; `viewerCookieLoop.e2e.ts` stays as
it is and pins this. No settled screen changes, so R8 owes no UI read. *Its
cost* on the 10,000 result run: 69 bytes for 1,128 KB; 24 to 80 ms of server
time, or 0.4 to 1.2 s when it is the first to build the report's data, as the
index is today (0.6 to 1.1). Five visits each on the desktop profile, on a box
that was not quiet: first paint 504 without and 512 with, rows 3,466 (3,416 to
3,573) and 3,677 (3,370 to 4,080). The ranges overlap; a small delay is not
ruled out. That probe sent the read at the first paint itself; R8 sends it once
the report's own reads have answered or failed. The "After" columns and the
ranked table come from prototypes without it. A switch to another run is an
arrival: it reads that run's mount once, like the index today.

**R9. The build names each view's files, and the document asks for them.** A
build step writes the list from the bundle's own graph into a small script in
the head (11 KB raw, 3 KB compressed in the prototype). It reads the path and
adds the links. *Its condition*: it wins 1.0 to 2.5 s to the rows on a slow
phone, and costs about 0.2 s of first paint on a fast line. The phones pay too:
on the slow one the report's first paint went from 4.2 to 5.0 s and the test
case's from 4.3 to 4.7; on the 4G phone three of five views paint 0.2 to 0.3 s
later than the base. A low priority for
the links is the first thing to try. It lands as its own lot, and only if the
median first paint of five rounds is, on each page and on the desktop and phone
profiles, no later than the slowest of lot 2's five; otherwise it moves to the second change with its numbers. *Why not the server*: the server
would need the router's table; the list belongs to the build. It is an own file,
not an inline script, so the content policy stays as it is.

**R10. The phone heads hold their height.** The report's status and fact rows and
the test case's fact line stand at their final height before the facts. Below the
wide tier the title takes its own line, and it and the two rows under it are one
line each (the fact line's `wbr` hidden: it breaks `nowrap`): wrapped, each grew
the head on arrival. Time and duration never shrink; the external reference and
the milestone's name yield with an ellipsis, each full in its title ("finished by"
and the build's number only after them), and the status row wraps only when the
least widths do not fit (a pinned or hidden run on a phone). *Ruled* (the master,
December 27): the title's clamp is the phone tier's, extended, with the full name
on hover, and a tablet's head stands 119 px where it stood 96, the requirement's
price; two reserved lines were not taken. The attention card's list holds its room
from the run's answer, as many rows as the counters say. Below the wide tier the
tests pane's body waits for the run's own read before it shows: a failed run's
attention card above the tree has a height no earlier read can know, and a
standing skeleton would move when it lands. The tree's and the flat list's
skeletons show from the run's answer; the blank window is the run's read alone.

**R11. A count gates, a clock is asked on a quiet box.** The same click took 504
ms on a quiet box and 1,336 on a busy one. So bytes, files, rows and requests
are cells in the journey gate, and times live in the scale family behind its
reference (R13). *Named surfaces*: a view over a time budget when this lands is listed
with its number, may not get worse by more than 10 percent, and leaves the list
when cured. A view over its script budget while lot 2 is not built is named in
the gate too, at its measured KB, and may not pass that by more than 5 percent:
Test case 607, Test cases 670, the report 1,042. Lot 2 removes the three names.
Expected at the landing, the largest paint on the phone in seconds:

| View | Base | Prototype of all lots | What lifts it |
|---|---|---|---|
| Report, a test open | 5.1 | 4.4 | lots 2 and 3 in part, then the second change |
| Defects | 4.9 | 4.3 | lot 3 in part, then the second change (the doubled reads) |
| Test case | 3.9 | 2.6 | lots 2 and 3, then the second change |
| Test runs | 2.9 | 2.5 | lot 3 to the line, then the second change |

The scroll of the test runs list is named too; its cure is in the second change.
That the second change brings the four under 2.5 s is not measured. Storage,
Settings, the test cases and the largest run have no number on this profile yet:
task 1.1 takes them, and one that is over joins the list.

**R12. The probe judges its windows.** It reads the frames inside an
interaction, takes the reference first (R13), and compares wall with wall. The
card's opening stays over budget at 22 ms, named; the second change cures it.

**R13. A timed cell never reds for the box** (the master's ruling). Before it
judges, it times a fixed piece of work: a map of 60,000 counted strings filled
and sorted, then 1,500 small elements built and laid out, the median of five, on
an empty page of the same browser at the same slow-down. The page holds none of
our code, so a slow product cannot pass for a slow box. The load average and the
idle floor are no longer asked. *Why*, on four threads with busy loops beside:

| Busy loops | Idle floor | Reference, of its quiet 148 ms | Small report's largest paint |
|---|---|---|---|
| 0, twice | 16.7 ms | 0.96 to 1.07 | 1,648 and 1,772 ms |
| 2 | 16.7 | 1.70 to 1.83 | 2,172 |
| 4 | 16.7 | 1.93 to 2.03 | 3,004 |
| 8 | 16.7 | 1.66 to 2.15 | 3,632 |

*The factor is 1.25*: over the quiet spread (1.07), under the least contention
measured (1.70), both at 4 times slower; at full speed and at 6 times slower no
quiet spread was measured, and task 5.0 takes them before a cell uses them. Unpinned at a load of 5 to 6, the reference stood at 1.77 times
in the median and 18 of 20 takes were over the factor: such a box judges nothing.
*The mechanism*: the reference runs before and after each visit, and a visit
counts only with both inside the factor. Inside it, the limit is multiplied by
the slower of the two, never made tighter. A median over its limit whose visits
spread more than 1.5 times takes two more; still so, it is "unsteady" and not
measured. Defects (976 to 4,328 at a load near 2) is that case. *What two readings cannot
see* is a burst that starts and ends between them. It can only slow a visit, so
it never lets a slow page pass; it can red a sound one that stands near its
limit. So a red is judged a second time from the start and must repeat. A rare
false red remains in the plain run; it is run again on a quiet box before anyone
acts on it. *And the ratio's price*: a slowdown smaller than the ratio passes,
so each line prints it. *The record*, by
processor and browser version, is written by its own command alone. *The
record's condition*: on a laptop processor the 1x reference stepped from 25 to 35
ms and reached 95 with the box near idle, so no statistic of the takes holds
1.25; the record is taken with the clock held, and committed. *Two ways to
run*: `just scale` reports what it could not measure and fails nothing for it;
`just scale quiet-box`, owed before a release, reds on it. It runs by hand: the
owner's "no nightly run (yet)" stands.

**R14. The gate gets a large run.** P1 to P4, P6 and P8 cannot fail on the small
runs. `seed-journey.sh --rows` seeds 600 results in three suites (220, 200, 180)
in a project of its own, `perf-rows`, as `--testview` does, so no visual baseline
moves on a fresh world. The name sorts after `demo`: two settings journeys take
the first project of the list. The
unwindowed tree mounts 204 rows of it on arrival and 584 with every level open;
the prototype 25. It costs three posts, 175 KB and 0.4 to 0.7 s.

### A conflict with the brief, for the master

The brief's 2.5 s "on the mobile profile" fixes no line. On the slow phone no
view work reaches it: the shell alone (about 340 KB with its styles, 1.9 s, and
three round trips of 562 ms) puts the first paint at 4.1 to 4.8 s today. So the
spec gates 2.5 s on the desktop and phone profiles and keeps the slow phone as a
recorded goal; a gate there needs a much smaller shell first (not measured).

## Ranked by the reader's gain for its cost

| | Change | Gain | Cost |
|---|---|---|---|
| 1 | The windowed tree, with leaf numbers, helper and islands (R1 to R4) | Open a test on the largest run 504 to 48 ms; with the live dot (R5), a live wave 1,191 to 148 | Large: keyboard, positions, reveal |
| 2 | The search index on demand, a small read in its place (R7, R8) | 1,128 KB less on the largest run; rows 3,068 to 2,142 ms with R6 | Small |
| 3 | Heavy parts late (R6) | Script of the report 1,036 to 525 KB, of the test case 607 to 374; 4.1 and 1.4 s on the slow phone | Middle |
| 4 | Early request of a view's files (R9) | 1.0 to 2.5 s on the slow phone, every view; first paint 0.2 s later on a fast line | Middle: a build step |
| 5 | The live dot (R5) | No repaint at rest | Small |
| 6 | The phone heads (R10) | Layout shift 0.19 to under 0.1, expected | Small |

The windowed tree and the live dot were measured together, at rest and in the
live run (55 rows mounted before, 25 after); the share of each is not known.

## Pins

Counts are cells of `web-performance.e2e.ts` on the 600 result run (R14) unless
named. "Scale" is the timed family, on the 10,000 result run. Every pin's mutant is run once and seen red.

| Pin | Asserts | Mutant that reds it |
|---|---|---|
| P1 | Under 100 tree rows, in the gate and again in scale; the tree's height with its spacers is the sum of the open rows | Render `flatRows` whole |
| P2 | At the middle and the end the rows cover the scrollport, at 1440 and 390, and at 390 again after "Show all" of 50 failed tests above the tree | Drop the upper spacer; keep the tree's old place in the scroller; the lower one dropped, or a fixed 36 px row at 390, reds P1 |
| P3 | Thirty Downs from the last mounted row land thirty rows on, in view | Walk the mounted rows |
| P4 | Position and set size against the loaded level | Count the window |
| P5 | Unit: 2,700 rows, no scroller yet: under 100 mounted | The old whole-set answer |
| P6 | Unit and journey: a filter committed and cleared: never 100 rows, the place kept | The same answer for a hidden box |
| P7 | Leaf numbers equal the base's over a mixed level | Count groups as leaves |
| P8 | A focused row scrolled away keeps the focus | Unmount it |
| P9 | A row the scroll mounts runs no animation | Reveal on every mount |
| P10 | Unit: one paint per mount, one per change | Restore the mount paint |
| P11 | Source scan: the pulse names transform and opacity only | Restore the shadow |
| P12 | A test without chart or markdown: neither engine among the files | A static import of either |
| P13 | A late part's failure shows Retry in the danger text; the Defects pane holds in rows, never a table; a landing moves no row | Drop the held height; the muted text; the table skeleton |
| P14 | On arrival no index request and one small read of the mount, after the first paint; one index request on the tag menu, none on its second opening; a switch to another run reads that run's mount once | Fetch the index on arrival; send the small read at setup; leave it out of the switch |
| P15 | `viewerCookieLoop.e2e.ts` as it stands: a refusing mount, no filter in the address: the state replaces the page, and again after Retry | Drop the small read; leave it out of Retry |
| P16 | Every file in the build's list exists, every static dependency is in it | Drop one file from the list |
| P17 | The report's script is asked for before the shell's has run | Remove the head's script |
| P18 | 390 px, report and test case, and a passing and a failing run at 820 and 641 under a long title and fact line: head, tabs and what follows the card stand, layout shift under 0.1 | The empty head; the title or the fact line wrapping; the card's room not held |
| P19 | Scale: the budgets for input, scroll and largest paint | The unwindowed tree |
| P20 | Bytes per view within the spec's table; two requests before the first paint | A static chart import on the report |
| P21 | The probe ignores a slow frame outside its windows and reds one inside | Read the whole run |
| P22 | A live wave adds rows above the scrollport: its top row is the same row at the same place | Leave the scroll position when rows land above |
| P23 | A label filter committed before the tag menu was opened: one index request; the server's rows show while it is held back, and the filter's after it | Filter against the empty index |
| P24 | An address the list does not know: no early request, the page works | Ask for the report's files on every address |
| P25 | Unit: the judge's table: a slow reference before or after drops the visit; the limit follows the ratio up, never down; unsteady; no record; one judgement over and the next within is no red | Red at the first judgement; skip the reference after the visit; judge without the ratio; tighten on a fast box |
| P26 | Scale, its record halved: the plain run stops at its first reference, says "not measured: busy box" and exits 0; the quiet-box run exits 1 naming every timed cell | Judge anyway; pass a missing measurement in the quiet-box run |
| P27 | The 600 result run's fixture: the tree stands for 204 rows and one load-more row on arrival, 584 and one with all levels open, by its height | Seed one suite |
| P28 | Unit: the mount's effects have run when the mount returns, no frame waited for, one paint, preact's scheduler handed back; a mount effect that throws still leaves a tree the unmount tears down | Mount with a plain `render`; keep the borrowed scheduler; mark the island alive after the effects |

## Zone

Lot 1: `ResultsTreeSidebar.vue`, `TreeNodeRow.vue`, `preactIsland.ts`,
`virtualList.ts`, `base.css` (the live dot), and in `TestRunReportView.vue` the
keyboard walk and the flat list. Lot 2: `TestRunReportView.vue` (the index, the
tabs' views, the head), `AttachmentChip.vue`, `DescriptionSection.vue`,
`ComposedResultDetail.vue`, `metricCharts.ts` and its new sibling,
`CaseDetailView.vue`, `TorDetailHeader.vue` (its height on a phone), the new
components that hold a late part, and the unit specs that mount one. Lot 3:
`vite.config.ts` and one build script. Tests: `web-performance.e2e.ts` (new),
`scale.e2e.ts`, `perf.vis.ts`, the reference and its record (new; they replace
`scale-floor.mjs`), `seed-journey.sh`, the `scale` recipe in the `justfile`, the
allowlist line in `check-vocabulary.sh`, `test-strategy.md`, and the unit specs
that read the tree or the helper: `treeStylesRevival`, `tokensRootBlock`,
`treeRoving`, `liveTreeMerge`, `phantomSelection`, `reportV3List`,
`testRunReport`, `mobileReportCompact`, `preactIsland`, `virtualList`. Lot 1 also
touches `tokens.css` (the reveal's class). `ReportCompareView.vue` hosts the same
tree in its own scroller: it is not edited, and lot 1's cells visit it once.
About fourteen files in lot 2 and five in lot 3. Lot 1 stands at about thirty,
ten of them the harness and its docs (tasks 5.0, 5.1, 5.3), which touch no
product file and can land first if the master wants lot 1 smaller.

`TestRunReportView.vue` has one owner at a time (the master's ruling): lot 1
starts after lot 3 of `simplify-ui-words` and part B of the test view have
landed. `improve-run-view` and part B have landed (`cda284a4`, `1b9e2fd3`), both
after this design's base: they added the failed tests to the run view and rebuilt
the attachments. The numbers here are of `acc352f3`; task 1.1 takes them again.

## Size, and what goes to a second change

Three lots here: the tree, the arrival, the early request. A second change, `improve-web-arrival`, takes what needs its own
measurement:

- the shell's `vendor` file: it carries components that only late views use;
- the runs list's scroll: 31 to 43 frames dropped in two seconds at full speed
  on 120 runs (the family's 2,000 were not measured), though it is windowed. Each row mounts 75 elements, and `useNameFit` writes
  and then reads the width of every row that mounts, 329 ms of the two seconds;
- the doubled arrival reads (Defects reads its eight lanes twice, the runs list
  its first page twice). The second read closes a real gap between the fetch and
  the live connection, so its cure is a question of correctness first;
- merging the many small files, once the early request is measured;
- the card's opening, 22 ms in one frame.

## Tried and not taken

| Idea | Measured | Verdict |
|---|---|---|
| Viewport tier read at setup | Layout shift 0.193 to 0.204 | Out |
| A windowed tree without R3 | Commit a filter 880 ms, clear 616, on a busy box | R3 added |
| The idle floor or the load average as the verdict | The floor read 16.7 ms while the page took 2.1 times as long | R13 |
| Shell script by the server | Not measured | R9 says why |
| Splitting `TestRunReportView` | 7,758 lines, 26 KB compressed in all | Not tried, no gain to find |
