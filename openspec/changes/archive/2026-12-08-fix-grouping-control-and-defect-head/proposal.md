# Fix the landed look's gaps: the touch floor on every host, the wheel released, the focus re-homed, one head law

## Why

THE OWNER'S WORDS, verbatim: "Also make sure defect view and test run
look similiar." "Defect view is not good on mobile." "Fix the gaps and do
all the final changes needed ..".

THIS IS THE FIX-FORWARD of the LANDED `unify-defects-runs-look` (`7952ba49`,
archived `2026-12-08-unify-defects-runs-look`): a bundle carried VERBATIM
from two tier records where they state behaviour.

- **(A) The opus UI re-confirmation on the landed tree**,
  `_work/briefs/ui-reconfirmation-unify-defects-runs-look-landed-opus.md`:
  "VERDICT: FIX-FIRST, which on a landed change becomes a FIX-FORWARD. The
  owner's surface holds. [...] Two P1s are open, both caught only by
  measuring". Measured by `elementFromPoint` edge taps; 97 shots under
  `~/.tmp-ci/c1-opus-rv/shots/`.
- **(B) The sonnet code re-confirmation's N1**,
  `_work/briefs/code-reconfirmation-unify-defects-runs-look-landed-sonnet.md`
  (this change's first, narrow shape: kept whole in F3's row below).

THE ITEMS, the records' words verbatim (the finding, then its fix):

| # | The finding | The record's fix |
|---|---|---|
| F1, P1 | "Cases' Group by control falls under the 44 px touch floor." "At 390/360 touch, MEASURED by grid: the × is ~21 wide × ~36 tall (side taps land on the pick, the bottom 8 px on the status chips), the pick is 60×36, the add is 44×37": "the fix round's R2 rule (44 px boxes for `.tgl-pick.tor-hit` / `.tgl-x.tor-hit` at coarse) was authored in `RegistryLane.vue` as `.rl-quick :deep(...)`, so only the registry got it"; "The Test runs bar's × (20×44) shows the same gap, pre-existing" | "move the coarse 44 px box rule into the primitive's own style (`TorGroupLevels.vue`, `@media (pointer: coarse)`: `.tgl-pick.tor-hit`, `.tgl-x.tor-hit` min 44 x 44 inline-flex centred; `.tgl-add` min-height 44) and drop the registry's scoped copy. All three hosts then pass the floors pin." |
| F2, P1 | "The wheel traps at ≤640 px on a fine pointer." The quick row takes `scroll-snap-type: x proximity` under `(pointer: coarse), (max-width: 640px)`; "`useWheelSideways` prevents the wheel and writes `scrollLeft` while the strip is 'not at its end', and the snap rounds that write back. 100 px notches stall at 115 of 129, and 4 px trackpad steps never move at all. So the strip never reaches its end, every wheel is swallowed, and the list under the pointer is frozen. This breaks the composable's own N1 guardrail ('the page never traps')." | "(smallest, one place): in `useWheelSideways.onWheel`, read `scrollLeft` after the write; if it did not move, treat the strip as at its end (release or forward, never prevent). Alternatively, scope the snap to `(pointer: coarse)` only. The composable fix also covers a hybrid device's mouse." |
| F3, P2 | "Two commits drop focus to `<body>` in `TorGroupLevels`." (a) "`remove(i)` (the x) never re-homes focus: registry and Cases, all tiers." (b) "An add that reaches a host's ceiling unmounts the add trigger [...], so the picker's focus return hits a dead node. That is the registry's third level and Cases' only add (flat → Package), at every tier" | "`remove(i)` -> `refocusChip(i)`; in `onAdd`, when the write reaches `maxLevels` under `hostVocab`, call `refocusChip(levels.length)` so the new chip's pick takes focus. Both reuse the landed `refocusChip` watcher." |
| F4, P2 | "The lead-in and the Overview head disagree on screen." At H=0 the header "none with this defect", the Overview "0 with this defect"; over ten runs "the header counts its 10 dots and the Overview its 30 ticks" | "(a) `stripHead` gains the lead-in's `hits > 0 ? … : 'none with this defect'` branch (one ternary). (b) The window difference needs an owner ruling: keep it, or let the lead-in name its window ("Last 10 of 30 runs, …")." |
| F5, P2 | "Grouped defect rows open line 1 on 46 px of blank." Under Group by Status "its 20 px slot stays (the `v-else` empty `.sicon`) beside the 22 px hidden checkbox slot" | "under a status grouping, render no `.sicon` element (not an empty one), or let the overlay rule cover grouped rows as flat rows already do." |
| F6, P2 | "At 360 the registry head wraps, with the count under the verbs." It reads h1 / verbs / "4 defects"; "The Test runs head at 360 reads h1 / count / verbs" | "order the count before the verb cluster in the wrapped form, or let the cluster drop "Overview" into ⋮ under 380." |
| F7, P2 | "The add picker cuts "No grouping" to "N…" at 390." The shared `TorGroupByPicker` at the narrow tier | "stack the tile's description under the name, or single-column the picker under 640." |
| N1, P3 | (B) "`refocusChip` arms `refocusIdx` before `write`. A re-pick that leaves the levels unchanged (a used dimension moved to its own slot) never fires the `levels` watch. The armed index then stays stale and the next unrelated levels change (a Back navigation) pulls the focus to a chip." | "smallest: clear `refocusIdx` on the next tick if `levels` did not change, or arm only when `write` changes the value. This does not block." |

THE MASTER'S RULINGS (the brief of 2026-12-08), verbatim where they decide:

- F4: "one law for both (the Overview head's wording and count; the lead-in
  reads from it)". The record's F4(b), "to the owner", is so ruled; its F4(a)
  is not taken (design D5).
- F5 to F7: "polish, ruled IN as the last items if each is a few lines: say
  which, with the cause". F7 rides (two rules); F5 and F6 do not (design 6).
- The order: "if C2's hunks touch `TorGroupLevels.vue` or
  `TorGroupByPicker.vue`, this change lands AFTER C2: state it". C2's touch
  the picker: AFTER C2 (design 7).

THE MASTER'S RULINGS, the fix round after the spec pre-review
(`_work/briefs/spec-review-fix-grouping-control-and-defect-head.prereview-glm54.md`,
R1 to R12, all applied), verbatim where they decide:

- F1 (R1): "'the registry moves nothing' must be TRUE: the floor is the BOX
  where a host's row does not yet provide a 44 px band, and the primitive's
  rule must NOT add height where the host already provides it (the
  registry's quick row: 44 before, 44 after: the strip's padding owns the
  band round a 32 px line)". (R2) "`.tgl-chip { min-height: 44px }` in the
  same coarse block plus the delta clause: the chip stands 44 at coarse on
  every host" that gives no band (design D1: the `band` prop).
- F2 (R3): "TAKE THE ALTERNATIVE: the scroll snap becomes a TOUCH-TIER
  PROPERTY ONLY (`(pointer: coarse)`): at 640 px or less on a fine pointer
  the strip scrolls free (no snap): the F2 mechanism (write first, read
  back; release when unmoved) STAYS for the coarse tier and the touch case"
  (design D2).
- Docs (R4): "`web/STYLEGUIDE.md`'s "A11y floors" line joins the change".

## What Changes

- **F1: the floor is the primitive's own box, where the host gives no band.**
  The R2 rule moves verbatim into `TorGroupLevels.vue`'s coarse block; there
  too the chip and the add take the floor as their own boxes (`min-height:
  44px`), so on a coarse pointer the chip, the add and their row stand 44 px
  tall where they stood 24 on Cases, Test runs and the dashboards (design
  D1). A host whose row already gives the 44 px band passes `band` (the
  registry's strip): there the chip takes the floor too, filling the row's
  band, and only its add keeps the lane's height; the registry moves nothing
  (its quick row measures 44 before and after).
  `RegistryLane.vue`'s R2 copy is dropped (its control-height rule and
  `::before` bands stay: the lane's grammar, not the floor).
- **F2: a write that does not move the strip is the strip's end; the snap a
  touch-tier property.** `useWheelSideways.onWheel` writes first and reads back
  (a move under half a pixel the wheel's way is none); an unmoved strip takes the at-end branch (forward to the release target, else the container under the pointer, while it can move the wheel's way; else released: never swallowed); `preventDefault` follows a write that moved, only. The registry's
  two snap rules scope to `(pointer: coarse)` alone: at a fine pointer the
  strips scroll free at every width; the read-back guards the touch tier and a
  hybrid's mouse (design D2).
- **F3 and N1: the focus re-homed, each return armed only on a change.**
  `write` answers whether its grammar changes the levels; `refocusChip(i, changed)`
  arms only on it. `remove(i)` returns the focus to the chip now at its slot (else
  the chip before, else the add button); an add reaching a host vocabulary's
  ceiling returns it to the new chip's pick button (design D3, D4).
- **F4: one head law.** `timelineHead(ticks)` in `overview/defectOverview.ts`;
  `OverviewTab.vue`'s `stripHead` and `DefectHeader.vue`'s `leadIn` both read
  from it: "Last N runs, H with this defect" over the whole feed, "0" at zero
  hits. The lead-in's "none" branch and ten-dot window leave; `DOTS` stays for
  the dots (design D5).
- **F7: the picker's row keeps its name.** `.tgp-type` and `.tgp-key` yield
  before `.tgp-name` (`TorGroupByPicker.vue`, two rules; the row height law
  stays; design D6).
- **F5 and F6 are carried, not fixed here** (Deferred): each is a visual
  ruling or a new row state, not a few lines.
- **No token, wire, grammar or migration change; one host-markup change:**
  the registry's `TorGroupLevels` passes `band`. Not breaking.
  `CasesView.vue`, `TestRunsView.vue` and the dashboards' two hosts need no
  edit: the primitive reaches them.

## Capabilities

### New Capabilities

(None.)

### Modified Capabilities

- `design-system`: MODIFIED requirement "Grouping levels are one primitive"
  (the main spec's block byte-exact plus: the 44 px floor as the primitive's
  own boxes, the chip's with them, on every host and the band host's
  exception; the remove button's and a ceiling add's focus
  return; the return armed only on a changed write, disarmed once fired; the
  picker's row keeping its name; four scenarios beside N1's). MODIFIED, not
  ADDED: each is a clause of the one control's one requirement.
- `web-ui-defects`: MODIFIED "The registry's filter bar is three one-line
  rows" (one sentence and two scenarios: an unmoved write is the strip's end,
  never swallowed; at a fine pointer the strip scrolls free at every width).
  MODIFIED "The defect header's
  history strip is labelled" (the lead-in equals the Overview head's words
  and count; three scenarios).

## Impact

- **Code (by symbol; five zones, design 7):** Z1 `TorGroupLevels.vue` (`band`,
  `write`, `refocusChip`, `onChipPick`, `remove`, `onAdd`, the coarse block),
  `TorGroupByPicker.vue` (`.tgp-name`, `.tgp-type`, `.tgp-key`) and
  `web/STYLEGUIDE.md` (the floor's two lines); Z2 `useWheelSideways.ts`
  (`onWheel`, `forward`) and its source pin `tests/defectsLook.spec.ts`
  (re-worded); Z3 `RegistryLane.vue` (the R2 block dropped, `band` passed, the
  two snap rules' media); Z4 `defectOverview.ts` (`timelineHead`),
  `DefectHeader.vue` (`leadIn`), `OverviewTab.vue` (`stripHead`); Z5 the
  journeys, `tests/runsFilterBar.spec.ts` (guarded, unedited) and the unit
  pins. `RegistryRow.vue`, `TorFilterBar.vue`, `base.css`, `lib/groupDims.ts`
  and the dashboards' two hosts untouched. The brief's paths, corrected: the
  primitive is `web/src/components/filter/TorGroupLevels.vue` (no
  `components/ui/` copy) and its pin `web/tests/torGroupLevels.spec.ts`.
- **The order:** AFTER C2 (`improve-dashboards-2`): C2's hunks touch the picker, the pin file and the dashboards journey (`dashboards.e2e.ts`, this change's Z5) (verified read-only in `~/.tmp-ci/idb2-clone`: first at
  `ae6f6e5e`, then at `1f693887`, three commits on; the tip moves and is
  re-read at the landing), and its delta re-cuts the same requirement; the
  block is re-verified byte-exact at the landing.
- **Pins and mutants (design 8):** eight pins; the mutants that red them are
  named per pin (the primitive's block emptied, the band rule dropped, the
  release removed, the snap's media rule back, the two `refocusChip` calls
  dropped, the old lead-in back, the note's `flex: none` back, the arming
  unconditional and dropped).
- **Docs:** `web/STYLEGUIDE.md` rides the change (design 1, task 1.5): its
  "A11y floors" line names the grouping add trigger among the triggers whose
  height is kept at coarse, and "same technique, visual geometry unchanged";
  both are reversed here (the add and the chip stand 44 tall where the host
  gives no band), so the line is amended and "The grouping levels" gains the
  box law with its band exception. No chapter in `web/styleguide/` or
  `DESIGN.md` describes the floor's home, the wheel's release, the focus
  return or the head's law; the styleguide line on the re-pick's focus
  queues into the micro-change.
- **Review tiers (design 9):** the spec review at GLM-5.4 (the routine tier,
  the master's brief); the code review at sonnet (product code); the UI review
  at opus for F1 and F7, which render differently (screenshots at 390 and 360,
  both themes; the registry's quick row beside them, unmoved).
- **Parity note (hard rule 6):** Allure's report has no grouping-level chips,
  no wheel-borrowed strip and no lead-in beside a timeline; no parity question
  arises.

## Deferred

Carried verbatim, never dropped; each names its home.

- **F5** (`RegistryRow.vue`): dropping the `v-else` empty `.sicon` is one line,
  but the `.mark` slot that "ALWAYS holds its space under a GROUP" (22 px)
  stays, and the record's second shape (the overlay rule over grouped rows) is
  a new row state plus a visual ruling on the grouped rows' line 1 at every
  tier. Queues into the polish change.
- **F6** (the registry head at 360): the wrapped form's order is the page
  anatomy's (a `TorPageHeader` ruling at a new breakpoint) or a verb into the
  menu (a behaviour). Queues into the polish change.
- **N2** (the record's count note; the master's A8 fold, not this change's
  file): the archived `tasks.md` of `unify-defects-runs-look` reads "the four
  journeys 44 of 44" in its 6.3; the record counts 42 (cases 3, floors 7,
  look 28, sheet 4), all passing. VERBATIM-TRIVIAL: "44 of 44" should read
  "42 of 42".
- **A styleguide line, not taken here:** a clause on the focus return in
  `web/STYLEGUIDE.md`'s "The grouping levels" passage, a doc line inside C2's
  DB2-D hunk; the file rides this change for the floor's lines alone, and the
  focus line queues into the micro-change (A13).
