# Design: fix-grouping-control-and-defect-head

Basis: the opus UI re-confirmation of the landed `unify-defects-runs-look` (`_work/briefs/ui-reconfirmation-unify-defects-runs-look-landed-opus.md`, F1 to F7) and the sonnet code re-confirmation's N1 (`_work/briefs/code-reconfirmation-unify-defects-runs-look-landed-sonnet.md`), read against HEAD: `TorGroupLevels.vue`, `TorGroupByPicker.vue`, `useWheelSideways.ts`, `RegistryLane.vue`, `RegistryRow.vue`, `DefectHeader.vue`, `tabs/OverviewTab.vue`, `overview/defectOverview.ts`, `TorFilterBar.vue`, `base.css` (the `.tor-hit` law) and their pins. THE OWNER'S WORDS, verbatim: "Fix the gaps and do all the final changes needed ..". Where the master's brief of 2026-12-08 ruled, the ruling is named; the rest is the record's own fix, carried.

## 1. F1: the floor is the primitive's own box

THE CAUSE. The 44 px box rule (the fix round's R2) lives in `RegistryLane.vue`'s scoped style as `.rl-quick :deep(.tgl-pick.tor-hit), .rl-quick :deep(.tgl-x.tor-hit)`: the registry alone got it. `TorGroupLevels.vue`'s coarse block gives `.tgl-add` only `min-width: 44px`. The shared `.tor-hit` band (`base.css`: a `::before` 44 tall, as wide as its control) is eaten on the other two hosts: the x is 20 wide, its band with it, and Cases' quick row is a bare 24 px flex line in `TorFilterBar` with the status row's own bands 2 px under it, so the band measures 36 tall (the record's grid: the lower 8 px land on the status chips).

THE FIX. The R2 rule moves VERBATIM into `TorGroupLevels.vue`'s `@media (pointer: coarse)` block (its selectors ride `.tor-hit`, so the floors mutant that drops the class keeps its bite), and `.tgl-add` gains `min-height: 44px` beside its width. `RegistryLane.vue`'s R2 block is dropped; its two other rules stay, the lane's own grammar and not the floor: the tokens at `--tor-control-h` (M3) and the `::before` bands (the chip's 48, the x's square).

D1, a ruling recorded: on a coarse pointer the floor is the BOX. Cases' and Test runs' chip row stands 44 px tall where it stood 24; the registry moves nothing (its strip's padding already owns 44). The dashboards' two hosts inherit the same boxes with no edit.

## 2. F2: a write that does not move the strip is the strip's end

THE CAUSE. `RegistryLane.vue` gives `.rl-quick` `scroll-snap-type: x proximity` under `(pointer: coarse), (max-width: 640px)`. A snap container re-snaps a programmatic scroll (CSS Scroll Snap; the browser applies it in the write), so `useWheelSideways.onWheel`'s `scrollLeft` write rounds back: 100 px notches stall at the last snap point short of the end (115 of 129), 4 px trackpad steps round to 0. The handler decides "at its end" from `scrollLeft` BEFORE the write and calls `preventDefault` before writing, so a strip that never reaches `max - 1` swallows every wheel: the list under the pointer is frozen (the composable's N1 guardrail, "the page never traps").

THE FIX. In `onWheel` the write comes first, then the read-back: `node.scrollLeft === before` after the write is the strip's end, and the at-end branch runs for it, extracted as `forward(e, toEnd)` (the release target while it can move the wheel's way: prevented and written by the wheel's own pixels; else nothing, never prevented). `preventDefault` follows a write that moved, and only then. The check before the write stays: a strip already at its end writes nothing.

D2: the record's alternative (the snap scoped to `(pointer: coarse)` alone) is NOT taken: the master's ruling names the composable, which also covers a hybrid device's mouse at any width; the snap stays for fingers. Consequence, recorded: at a fine pointer of 640 px or less the strip moves by the snap's steps under the wheel; a step the snap rounds back is a step the strip cannot take, and the wheel goes to the list (a 4 px trackpad step never moves the strip there; the list scrolls instead).

## 3. F3 and N1: the focus re-homed, each return armed only on a change

THE CAUSE. `remove(i)` writes and never re-homes: the x leaves with its chip, the focus falls to body. `onAdd`'s dimension row writes and never re-homes; on a host vocabulary at the ceiling the add trigger unmounts (`v-if="!hostVocab || !atMax"`), so `TorGroupByPicker`'s `pick` returns the focus to a dead node: body (the registry's third level, Cases' only add, every tier). N1: `onChipPick` arms `refocusIdx` after `write` whatever the write changed; an unchanged re-pick never fires the `levels` watcher, and the armed index waits for a change the control did not write (a Back navigation) to pull the focus.

THE FIX. `write(next)` answers `serializeLevels(next) !== serializeLevels(levels.value)` and keeps its clear on entry. `refocusChip(i, changed)` arms only when `changed`. The callers: `onChipPick`'s three rows pass the answer (N1, as the narrow design had it); `remove(i)` calls `refocusChip(i, write(removeLevel(levels.value, i)))` (a level always leaves: armed); `onAdd`'s dimension row computes `next = appendLevel(levels.value, value)`, writes, and under `hostVocab` at `next.length >= maxLevels` calls `refocusChip(next.length - 1, changed)`: the new chip's index (the record's `levels.length` on a fresh append; a moved dimension's slot otherwise). The landed watcher lands it: `at(i) ?? at(i - 1) ?? add ?? root`.

D3: after the x the chain lands on the chip NOW AT the removed slot (the one that slid into it), else the chip before, else the add button: `refocusChip(i)`, the record's and the master's index; the chip picker's "No grouping" row keeps `i - 1`. D4: the timing needs no new clock: the picker's own return (`pick`'s `nextTick` on `triggerEl`) finds the trigger unmounted (null, a no-op) on a host that writes back in the same flush, and the watcher lands its focus after the write-back's tick on a route-driven one (Cases). N1's first option (disarm on a tick) stays rejected: the route-driven host re-renders a tick later than the emit.

## 4. F4: one head law

THE CAUSE. `DefectHeader.vue`'s `leadIn` slices the feed to `DOTS` (N the ten dots, H over them) and carries a "none" branch; `OverviewTab.vue`'s `stripHead` counts the whole feed (N all ticks) and carries none: two laws on one feed (H of 0: "none" against "0"; thirty runs: "10" against "30").

THE FIX, the master's ruling verbatim: "one law for both (the Overview head's wording and count; the lead-in reads from it)". One pure derivation, `timelineHead(ticks)`, in `overview/defectOverview.ts` (the timeline lib: `DefectTimelineTick`, `SPARK_RUNS`; "pure derivation only"): `"Last N runs, H with this defect"` over the WHOLE feed, N its length, H the ticks with `occurrences > 0`. `stripHead` calls it (its "Occurrences by run" at an empty feed stays); `leadIn` calls it (its `false` at an empty feed and at `kind !== 'defect'` stays). The "none" branch and the ten-dot window leave the lead-in; `DOTS` stays for the dots.

D5: the record's F4(a) (the Overview gains the "none" branch) is NOT taken: the ruling names the Overview head's wording, whose "0" is the house's honest figure, the badge's own. Consequence, recorded: past ten runs the head reads the feed's count ("Last 30 runs, 30 with this defect") and ten dots follow (FX-2's dot law unchanged); at zero hits both read "0 with this defect".

## 5. F7: the picker's row keeps its name (it rides)

THE CAUSE. `TorGroupByPicker.vue`: `.tgp-name { flex: 1 }` (basis 0: the name is the row's shrinking item) and `.tgp-type { flex: none }` (the note never shrinks); at 390 the panel is narrow and "One flat list, no groups" takes the row, so "No grouping" reads "N…".

THE FIX. The row's decorations yield before its name: `.tgp-name` takes its words as its basis (`flex: 1 1 auto`); `.tgp-type`, and `.tgp-key` (the registry path C2's R6.2 prints beside the name), shrink first and clip with an ellipsis (`min-width: 0`, a shrink weight far above the name's). Two rules; the row height law (`--tor-filter-picker-row-h`) stays.

D6: the record's two shapes (the description stacked under the name; a single column under 640) each move the row's height or the panel's columns, a law's change; the yield is the few lines the master's gate asks for. It lands on C2's picker (section 7).

## 6. F5 and F6: not here (carried, never dropped)

F5 (`RegistryRow.vue`): dropping the empty `.sicon` is one line, but the `.mark` slot that "ALWAYS holds its space under a GROUP" (22 px) stays, and the record's second shape (the overlay rule over grouped rows) is a new row state plus a visual ruling on the grouped rows' line 1 at every tier: not a few lines. F6: the wrapped head's ORDER is the page anatomy's (a `TorPageHeader` ruling at a new breakpoint) or a verb into the menu (a behaviour): not a few lines. Both queue into the polish change with their causes (proposal, Deferred).

## 7. Zones and the landing order

| Zone | Files, by symbol | Items |
|---|---|---|
| Z1 the primitive | `components/filter/TorGroupLevels.vue` (`write`, `refocusChip`, `onChipPick`, `remove`, `onAdd`, the coarse block, the comment above `refocusIdx`); `components/filter/TorGroupByPicker.vue` (`.tgp-name`, `.tgp-type`, `.tgp-key`); `tests/torGroupLevels.spec.ts` (new describes at the end) | F1, F3, N1, F7 |
| Z2 the composable | `composables/useWheelSideways.ts` (`onWheel`, `forward`) | F2 |
| Z3 the lane | `components/defects/RegistryLane.vue` (the R2 block dropped) | F1 |
| Z4 the head | `components/defects/overview/defectOverview.ts` (`timelineHead`), `DefectHeader.vue` (`leadIn`), `tabs/OverviewTab.vue` (`stripHead`); `tests/defectsHeaderFx.spec.ts`, `tests/defectsFactsFx.spec.ts` | F4 |
| Z5 the journeys | `tests/journey/ds-defects-floors.e2e.ts`, `ds-cases-grouping.e2e.ts`, `ds-runs-floors.e2e.ts`, `ds-defects-look.e2e.ts`, `ds-runs-narrow.e2e.ts` | the pins |

`views/CasesView.vue` and `views/TestRunsView.vue` (the brief's zones) need no edit: the hosts' markup is unchanged, the primitive reaches them, their journeys are the pins. `RegistryRow.vue`, `TorFilterBar.vue`, `base.css`, `lib/groupDims.ts` untouched.

THE ORDER: AFTER C2 (`improve-dashboards-2`). Verified read-only in `~/.tmp-ci/idb2-clone` (branch `idb2-c2-impl`, at `ae6f6e5e`): C2's hunks touch `TorGroupByPicker.vue` (the placement `bottom-start` with `shift-into-view`, R6.2's name-and-key printing, the viewport shift removed) and `tests/torGroupLevels.spec.ts` (eight one-line label-casing hunks in its first five describes; this change appends after them), never `TorGroupLevels.vue` nor `useWheelSideways.ts`. The brief's condition is met by the picker, and C2's own delta re-cuts "Grouping levels are one primitive": this change's block is re-verified byte-exact against the main spec as the landing finds it.

## 8. Pins and the mutants that red them

| # | Tier | The pin | Red (the mutant) |
|---|---|---|---|
| P1 | unit, `torGroupLevels.spec.ts` | N1: a re-pick of the chip's own level emits the grammar held and arms nothing; a sentinel keeps the focus across a levels change the control did not write | the arming unconditional (the landed shape): the focus lands on `gl-0` |
| P2 | unit, the fold-C pin, untouched | a changed re-pick returns the focus to the re-rendered chip's pick; "No grouping" at the ceiling to the add | the arming dropped (the record's mutant 3) |
| P3 | unit | F3(a): at `verdict,env.os` the x on chip 0 lands the focus on `gl-0`, now `data-level="env.os"`; at one level, on `gl-add`; never body | `remove` without its `refocusChip`: body |
| P4 | unit | F3(b): a host vocabulary (`groups`, `maxLevels` 1): the add's pick lands the focus on `gl-0`, the new chip, with `gl-add` gone; never body | `onAdd` without the ceiling call: body |
| P5 | journey, `hitBox` (the edge walk) at 390 touch | F1: the registry (floors P6, as today); Cases from flat the add 44 x 44, after the add the pick and the x 44 x 44 (`ds-cases-grouping`, 390 and 360); Test runs under one level the pick and the x 44 x 44 (`ds-runs-floors`) | the primitive's coarse block emptied: red on all three hosts |
| P6 | journey, FINE pointer, 640 and 390 | F2: 100 px notches move the strip; once a notch moves it no more, the next wheels move the lane's scroller (640) or the container under the pointer (390); 4 px steps at the strip's start move the list or the page: never nothing | the no-move branch prevented again (the landed shape) |
| P7 | unit, `defectsHeaderFx.spec.ts`, `defectsFactsFx.spec.ts` | F4: the lead-in reads "Last 3 runs, 0 with this defect" at zero hits (two pins re-worded), "Last 30 runs, 30 with this defect" over ten dots past ten runs, and equals `stripHead` on the same feed | the old lead-in back (the ten-dot window, the "none" branch) |
| P8 | journey, 390 | F7: the Test runs add picker's "No grouping" name is whole (`scrollWidth <= clientWidth`), the note clipped | `.tgp-type { flex: none }` back: "N…" again |

A9: the mutants run on the shared caches and are logged. A4: the mechanics are the implementer's; two hazards to honour: P3 and P4 assert by testid and `data-level`, never chip text (C2 re-cases the labels); P6 is a fine-pointer context (no `hasTouch`), the trap's own.

## 9. The review tiers

The spec review: GLM-5.4, the routine tier (the master's brief). The code review: sonnet, a fresh context (product code, hard rule 2). The UI review: opus, for F1 and F7 alone, the items that render differently (the 44 px chip row at 390 and 360 touch on Cases, Test runs and the registry; the picker's row at 390; both themes; screenshots as evidence, hard rule 8); F2, F3, N1 and F4 render nothing new and are pinned at the unit and journey tiers. Re-check rounds on sonnet (A6); code and UI in parallel on one commit (A10).
