# Evidence: unify-defects-runs-anatomy (the implementer's record, waves 1 and 2)

The lane's record (GLM, resumed 2026-12-06 after an opus lane fell to its
limit; the fix round of 2026-12-07) for the code review (A9, by mutation)
and the UI review (A10, on the pairs). The shots, the pairs, the diff images
and the logs are TRANSIENT (`$HOME/.tmp-ci`); this file carries the
readings. The work sits in the clone `$HOME/.tmp-ci/udra-clone`, branch
`unify-defects-runs-anatomy`: the spec's tip `88b96357`, waves 1 and 2 in
28 commits rebased twice (onto `caa98c37`, then onto `d91ed596` once
improve-dashboards landed), then the fix round and zone R (section 9), then the re-check R2's
fix round (section 10). Every commit is the bot's; nothing is pushed. Sections 0 to 8 are waves 1 and 2 as
they stood at `3e42dd56` (the hashes there are the first rebase's; section 9
carries the second rebase's mapping); section 9 is the fix round.

## 0. Resume, not restart

- The predecessor's 21 commits were rebased onto the moved tip (25 commits,
  no file shared) before any work: `81e63c24 cc6e6e2f`, `1074af8c 4822faf6`,
  `2d8900f2 77c82314`, `3dbfd2d4 6981e739`, `8ac7ef4c 02c6b36e`,
  `7d93d226 3009db89`, `0ed4b621 c026803b`, `503022c0 1d7979a9`,
  `73059277 7b53babc`, `0c18d2e4 0c7ef181`, `e441b0c0 a59deb75`,
  `8c282e4b f4b49a7b`, `1a5af489 41121e26`, `3682c8e5 37288186`,
  `e82dc79d 1029e84c`, `1f2b9b7f ed316ef8`, `f226cc54 c2d1dc86`,
  `6fadf7eb 2ebc6f22`, `5968c834 ffab3897`, `ee2853ca 916287a3`,
  `d272ec37 74f2a44e` (old, new). The tag `udra-pre-rebase` keeps the old
  tip in the clone.
- The claims were verified, not trusted: the zone's 58 spec files at the
  rebased tip (section 1), the type check in four builds, and every pin's
  NAMED MUTANT applied once (section 2): twelve pins red on their mutant.
- DONE-BY-PREDECESSOR (verified here): 1.1 to 1.10 and 2.1 to 2.8, the
  TorPaneHeader, TorSheet and TorFilterBar rows and chapters. COMPLETED-BY-ME:
  0.2, 2.9, 2.10 (a) and (c) and the defects route of (b), the zone's lint,
  the Total chip's accessible name, two controls M3's list left under the
  floor, the tasks' ticks and this record. ROUTED: 1.11 (zone R, P13).

## 1. The gates

- THE ZONE RUN at the rebased tip `74f2a44e` (`udra-logs/w2-resume-zone.log`,
  58 files, two workers): 57 files passed, 971 tests passed and 1 skipped;
  ONE file failed, `defectsPattern.spec.ts` "the message-tier suggestion
  merges via the confirm endpoint": a success toast read one
  `flushPromises()` after the click (`defectsPattern.spec.ts:850`). Alone at
  the same tip the file reads 20 passed (`w2-resume-pattern-head.log`). It
  is the ledger's LOAD-CLASS cluster ("a toast read at an instant",
  `openspec/FOLLOWUPS.md`, which names this file at `:545` and
  `defectsWorkflows` at `:849`); the predecessor's own zone run
  (`w1-1.9-zone.log`) shows the same file's toast flake at load 8. The
  handler is byte-identical to the tip's (`confirmSuggestion`: the API call,
  three sync calls, the toast).
- THE ZONE RUN at the final tree `879d17aa` (`udra-logs/w2-final-zone.log`,
  the same 58 files, two workers): 58 files passed, 972 tests passed and 1
  skipped, EXIT 0.
- The type check (`vue-tsc -b`, inside `dev web build`): EXIT 0 in the four
  builds (`w2-webbuild-mut.log`, `w2-webbuild-mut-p5r.log`,
  `w2-webbuild-after.log`, `w2-webbuild-final.log`, `w2-webbuild-final-d.log`).
- The zone's eslint over the 49 web files the lane touches: one error and
  seventy-eight new warnings at the wave's tip, the base's three warnings
  and no error after `c0a3c1bb` (the runs tab's rows' indentation, one
  attribute order, TorSheet's title default, one useless escape: the error
  that would have reddened web lint at the committed-tree check).
- `dev docs build`: EXIT 0 (`w2-docs-build.log`), the oracle of 2.9.
- The vocabulary gate: OK (3050 files, 0). `dev typos`: 2 findings, the
  dictionary's recorded count 2 (`w2-typos.log`), neither in a file of this
  lane.
- `dev lint`, once, at the end (the code tree `879d17aa`): the void-directive
  guard green over 1231 Go files, then golangci-lint 0 issues, EXIT 0
  (`w2-lint.log`). The lane changes no Go file.

## 2. The pins, and the mutant each one reds on (A4, A9)

Every pin P1 to P12 was shown red ONCE on the mutant design 8 names, at two
workers, the file reverted and the tree verified clean after each
(`udra-logs/mutants.py`, `journey-mut.sh`, `journey-mut-p5r.sh`; the logs
`udra-logs/w2-mut-*.log`). P13 is zone R's (routed). P14 is section 4 to 6.

| Pin | The mutant, as applied | Red (the log) |
|---|---|---|
| P1 | `DefectsView.vue`: the right pane's `v-if="splitLayout && !belowWide"` loses `&& !belowWide` (the stacked branch renders below 1024 again) | 1 failed: "at 390 with nothing selected no Overview block renders under the list..." (`w2-mut-P1.log`) |
| P2 | `RegistryLane.vue`: the group row's `TorListRow` root reverted to a hand `li.group[role="treeitem"]` under the ancestor `<template v-for>` (no `.tor-list-row`, no level, expanded or controls) | 3 failed: the treeitem test, the source test ("the hand li.group ... gone"), and L30 itself in `designSystemLaw.spec.ts` (`w2-mut-P2.log`) |
| P3 | "Read the session key again": `useDefectsRoute.ts` seeds `groupBy` from `sessionStorage` when the URL is silent. "Ignore the pick where no `groupBy` is passed": the lane's `pickGroup` drops the pick on a host without state | 1 failed each: "a key pre-seeded with another grouping is neither read nor kept" (`w2-mut-P3b.log`); "a host with no grouping ... a pick groups the rows" (`w2-mut-P3.log`) |
| P4 | `designLaw/scan.ts`: `isHandRowRoot`'s ancestor arm returns false | 1 failed: "L30's ancestor arm ... fails red inside a list container" (`w2-mut-P4.log`) |
| P5 | The compact rule re-added on `.facts`: `font-size: var(--tor-text-2xs)` under 640 | The STATIC clause reds: "the registry reads the app scale at every tier (P5's static clause)" (`w2-mut-P5s.log`). The RUNTIME clause (the journey) is GREEN on that mutant, by Q1's own consequence: on the app scale 2xs IS `--tor-text-min` (12px), so the token rule moves no text under the floor. The probe's own liveness is shown by the same rule at a RAW 11px: the journey reds with 32 text runs ("11px Suggested .fact", `w2-mut-journey-P5r.log`), P6 and P7 green beside it |
| P6 | The chip row's hit padding removed and the filter bar's coarse gap back to 8px (one build) | The journey reds: six chips at 32 high ("status-...[n]: 73x32", `w2-mut-journey-P5P6P7.log`) |
| P7 | The strip's clipping box un-padded (the same padding rule: P6's and P7's mutants share it) | The journey reds: "status-total at dy -20 resolved to BUTTON.rl-qbtn" (the strip clips its chips' hit band, the same log) |
| P8 | `RegistryRow.vue`: `.reg-row .dopen` back to the unscoped `.dopen { position: absolute; inset: 0 }` | 1 failed: "the stretched open verb is scoped to the list row" (`w2-mut-P8.log`) |
| P9 | The single first-page fetch (`needsWalk = false`) and the first pages painted over a refresh (`paint()` whatever the posture) | 4 failed: all four walk scenarios (`w2-mut-P9.log`) |
| P10 | `:title` restored on the detail's TorSheet; the crumb's `v-if="!sheet"` removed | 1 failed: "the sheet's bar and header at 390 (M11)" (`w2-mut-P10.log`) |
| P11 | "Registry menu" re-added on the one menu's label | 2 failed: the P11 grep and "D5: the one menu reads Defects menu" (`w2-mut-P11.log`) |
| P12 | `RunsRow.vue`'s root `as="div"` (the hand `div.r-row[role="treeitem"]` again) | 1 failed: "every row and run group head root is a TorListRow treeitem" (`w2-mut-P12.log`) |
| the select-all (M3, this lane's addition to P6's probe) | The width rule removed at RUNTIME (`min-width: 0` injected): no second build | The journey's own walk: the label 44 x 44 as built, 13 x 44 under the mutant (`w2-mut-P6-selectall.log`) |

The journeys on the clean builds: `ds-defects-floors.e2e.ts` 3 passed on
`74f2a44e` (`w2-after-journey-floors.log`), on `f919cb93`
(`w2-final-journey-floors.log`) and on the final tree with the select-all's
probe (`w2-finalD-journey-floors.log`), each against the lane's own server
on 127.0.0.1:8962, seeded fresh (the predecessor's scratch state removed
first).

## 3. The evidence build

- The AFTER is the lane's final tree built by `dev web build` (vue-tsc, vite,
  the embed, the Go binary), served by the journey recipe's scratch server on
  a fresh port (8962), its database the recipe's own fresh seed. Never the
  shared demo on 8670.
- The BEFORE is the base tip `caa98c37` built the same way in its own
  worktree (`$HOME/.tmp-ci/udra-base`, its node_modules from the machine's
  store), served the same way on 8963 with the same seed: the same data as
  the AFTER, which the survey's BEFORE (the shared demo, four defects) is
  not. Both BEFOREs are read below.
- The shot recipe is the survey's `shoot.cjs` (a fresh context per shot,
  localStorage empty, isMobile + hasTouch, DPR 2, reduced motion, GETs
  only), grown in `$HOME/.tmp-ci/udra-shots/shoot2.cjs` by the pairs at 1440
  (a fine pointer, DPR 1) and 820 (the narrow tier, a coarse pointer), an axe
  color-contrast pass, the first registry row's y and the scroll gate. Three
  state shots follow the change's own selectors (the Group by control is a
  menu now, the search entry wears the TorFilter's test id, the seed has no
  open defect so the Suggested chip is the enabled lane); `defects-390-light-table`
  RETIRES (D19: below 1024 the menu offers no "Show as table";
  `defects-1440-light-table` replaces it).

## 4. The visual suite (P14 a): the baselines and their diff images

`just visual` through the devtool (`JOURNEY_PORT=8962`), 24 cells:

- ROUND 1, the tree before the refresh (`w2-after-visual-1.log`): the
  serial chain stopped at `runs (light)` (the three live runs' triage chips:
  a seed-timing cell, green in every later run and on the base build), so
  the defects cells were compared alone for their diff images
  (`w2-after-visual-diff.log`, `w2-after-visual-diff2.log`,
  `w2-after-visual-diff3-{1,2,3}.log`).
- THE LANE'S SIX baselines refresh, each WITH its diff, actual and expected
  image under `$HOME/.tmp-ci/udra-shots/visual-diff/round1-mine/`:
  `defects-light` (29930 pixels, 3 per cent), `defects-dark` (29325, 3 per
  cent), `styleguide-TorPaneHeader-{light,dark}-{desktop,390}` (the desktop
  section 924 x 814 to 924 x 856: the fixture shows the compact rule).
- THE OTHER KEY VIEWS PASS UNCHANGED against their committed baselines, on
  the final build (`w2-finalD-visual.log`): runs, report, cases, board and
  projects-overview, both themes (12 of 12). Q3 is compact-only and the
  bar's gap coarse-only, as the design says.
- On the final build the a11y gate's key pages pass in both themes (the
  Total chip, section 7) and the styleguide's two dark cells pass on their
  own; with the foreign cells placed for the run only, all four styleguide
  cells pass (`udra-logs`, the run after `w2-finalD-visual.log`).
- NOT this lane's, left as the tip has them (the A/B on the base build is in
  section 6): on the base build `caa98c37`, built and served the same way, the SAME five
  cells are red and no other (`w2-base-visual.log`): the a11y gate's "the
  report + a board" (`key-board-light`: aria-required-children,
  aria-required-parent and list on the dashboards' tab strip, the in-flight
  fix-dashboards-tabs-a11y's files), `runs (light)` (the live runs' triage
  chips: a seed-timing cell), the perf probe at 4x throttle (a card-open
  LoAF frame: the box, not the tree), and the styleguide's light-desktop
  (TorEntityIdCard's baseline was never committed) and light-390 cells
  (TorEntityId one wrapped line off its committed baseline). The four
  TorEntityIdCard cells and the refreshed TorEntityId, TorMetaLine and
  TorPageHeader 390 cells are this machine's reading of cells that are not
  the lane's: kept for the master under `visual-diff/foreign-refreshed/`,
  committed by nobody.

## 5. The measured manifest (P14 c)

`$HOME/.tmp-ci/udra-shots/manifest-vs-survey.md` (every shot) and
`manifest-base-vs-after.md` (the base build against the final build, the
same seed). The registry's cells at 390 and 360, the survey's BEFORE (four
defects, the shared demo) against the AFTER (ten suggestions, the seed):

| Cell (defects-390-light unless named) | BEFORE (the survey) | AFTER |
|---|---|---|
| The title | 15px/600 at y92 | 16px/600 at y60 (Q1's recorded consequence; the reference's is 24 at y60) |
| Text runs under 12px, the viewport / the registry | 14 / 14 | 0 / 0 (the same at 360 and in both themes) |
| Surface-owned controls with an effective hit under 44px (the shell's and the TorFilter's own aside) | 23 | 12 by this probe, NONE under the floor by the journey's: ten read 42 high because the probe steps 2px from the centre and lands on the band's boundary (a perfect 44 band; the reference's own `sortctl` reads 151 x 42 in the survey), the select-all's label reads 43 x 43 (a 44 band; it read 13 wide before this lane's rule), and the one TorToolbarMore trigger is 26 wide (the List master's own is 26 x 42 on Test runs) |
| Labels truncated by 10 per cent or more (the shell's and screen-reader-only text aside) | 1 (Custom patterns' byline, M17) | 0 (the same at 360 and in the selected state, where the BEFORE had the sheet's title too) |
| The page's sideways overflow (the scroll gate) | 0 | 0 |
| Sideways scrollers in the filter block | 1 (the chip strip) | 2: the quick row joins the chip strip under the owner's fade law ("Transition is only needed when I can scroll it"), 492 in 374 at 390: Category, Override and Group by show, Sort waits one swipe behind the edge fade |
| The first registry row's y | 323 | 298 (the budget 305; the reference 281); 306 at 820 |
| axe color-contrast failures | not measured by the survey | 0 at 390, 360 and 820 in both themes; 1 at 1440 light (`.nav-badge-chip`, the SHELL's suggestion badge at 4.34:1 on this seed), the same on the base build (section 6) |
| Failed fetches and page errors | 0 | 0 on every shot |

The rich registry (examples-huge, the "24 to 0" cell) was NOT measured: the
lane's server carries no examples-huge (the documented 1GB upload, minutes
on a loaded box; `dev examples huge` is the heavy gate the lane does not
run). The CSS that closed the demo cell (14 to 0) is one rule on one
component, and P5's journey pins the registry list itself; the cell stays
open for the master's quiet window.

## 6. The A/B on the base build, and the audit sweep (P14 b)

- THE BASE BUILD is `caa98c37` in its own worktree, built by `dev web
  build`, served on 8963 with the same fresh seed, stopped after its runs.
- THE LABEL-IN-NAME FINDING, by the lane's axe probe on the Defects page at
  1440 (`axe-probe.cjs`, `w2-base-axe-probe.log`): the base build shows
  ten `label-content-name-mismatch` nodes in both themes (the shell's nav
  item, the Total chip as "Total (every row)", eight rows); the final build
  shows the same list WITHOUT the chip (section 7, item 1).
- THE MEASURED MANIFEST, the base build against the final build on the SAME
  seed (`udra-shots/manifest-base-vs-after.md`; the pairs
  `udra-shots/pairs/before-after-defects-{390,360}-{light,dark}.png`):

| Cell | BEFORE (`caa98c37`) | AFTER (`879d17aa`) |
|---|---|---|
| Text runs under 12px, the viewport, defects at 390 light / 390 dark / 360 light / 820 light / 1440 light | 16 / 17 / 14 / 11 / 11 | 0 / 0 / 0 / 0 / 0 |
| The title | 15px/600 at y92 (390), y96 (1440) | 16px/600 at y60 (390), y96 (1440) |
| Labels truncated by 10 per cent or more (the shell's and screen-reader-only text aside), 390 light / the selected state | 1 / 2 | 0 / 0 |
| The page's sideways overflow | 0 | 0 |
| axe color-contrast failures, 390 / 360 / 820 / 1440 light | 0 / 0 / 0 / 1 | 0 / 0 / 0 / 1 (the shell's `.nav-badge-chip`, the same node) |
| The reference, Test runs at 390 light (every cell) | 24 owned under 44, 0 under 12, 0 truncated | the same numbers: zone R is untouched |

- THE AUDIT SWEEP (P14 b), the defects route at 390, 820 and 1440 in both
  themes (`node scripts/screenshot-sweep.mjs --phases base,open,state,focus
  --filter defects`; never the scale phase, which seeds examples-huge):
  BEFORE 92 cells, AFTER 98 (base 12, open 58 to 64, state 20, focus 2), no
  cell error in either; each run exits non-zero by its own design under a
  filter (the unattempted routes read as missing). The base cells
  (`udra-shots/sweep-cells.md`):

| Cell | minFontPx | smallInteractive under 44 (under 24) | axe contrast | scrollGate |
|---|---|---|---|---|
| defects light 390 | 11 to 12 | 30 (8) to 21 (2) | none to none | pass to pass |
| defects dark 390 | 11 to 12 | 30 (8) to 21 (2) | none to none | pass to pass |
| defects light 820 | 11 to 12 | 43 (8) to 35 (2) | none to none | pass to pass |
| defects dark 820 | 11 to 12 | 43 (8) to 35 (2) | none to none | pass to pass |
| defects light 1440 | 11 to 12 | 43 (8) to 42 (2) | 1 to 1 (the shell's badge) | pass to pass |
| defects dark 1440 | 11 to 12 | 43 (8) to 42 (2) | none to none | pass to pass |

The sweep's `smallInteractive` counts raw boxes, the shell's collapsed rail
and the TorFilter's own included; the two left under 24 at every width are
the shell's. NOT RUN: the sweep of the report, cases and compare routes
(the same command with `--filter report`, `testcases`, `compare`, on a
quieter box).

## 7. What the spec was silent on, the decisions, the remainders

1. THE TOTAL CHIP's accessible name (2.8's consequence, `7e6bba0d`): D24
   renamed `aria-label="Total (every row)"` to "Total (every defect)" and the
   a11y gate's known entry (`a11y-known.json`, keyed by the old selector)
   stopped matching: the gate reddened on the six key pages (dark). The list's
   own law: the owning zone lane deletes its entry when it fixes the finding.
   Fixed: the name is bound to the count and carries the visible text
   ("Total 10", as "Open 2" reads beside it), which holds with the word
   dropped under the 430px squeeze; the entry left the list.
   `web/tests/designLaw/a11y-known.json` is OUTSIDE the zone map's PAR lists:
   edited as the named consequence, flagged here for the review.
2. TWO CONTROLS M3's LIST LEFT UNDER THE FLOOR (`879d17aa`): the select-all's
   label wore `tor-hit-box` as the spec says, but that pseudo is as wide as
   its control and the control is a 13px checkbox (13 x 44 on a phone); under
   a coarse pointer or at 640 and below the label now stands 44 wide, and the
   floors journey probes the LABEL. "Show the table" (the Overview's verb,
   wide only) was a 21px line box against the fine-pointer floor of 24; it
   reads the inline item's height token as its minimum and moves no pixel of
   the 1440 keyView.
3. THE DETAIL SHEET's INNER CONTROLS are still under the touch floor at 390,
   measured in the selected state (14 by the probe): the sheet's own back
   (83 x 32) and pager icons (30 x 30), the triage strip's verbs (28 high),
   "Open signature" (22 high), and the traceback viewer's own buttons (a
   parity component). M3 rules the LIST's controls and M11 the bar's and
   header's ANATOMY; neither rules these floors: for the ledger, each one
   rule (a `.tor-hit` on TorSheet's back is the primitive's).
4. THE QUICK ROW SCROLLS at 390 (section 5): lawful under the owner's fade
   law and the only way to the first row's budget (a wrapped quick row puts
   it at about 338). Flagged for the UI review: Sort sits one swipe in.
5. THE STRADDLERS of design 7: read by eye at the rebased tip and at the
   final tree, green in both zone runs, no stale mention of what the lane
   retired; `reportV3List.spec.ts` was 1.9's edit. Untouched here.
6. THE ZONE MAP (0.2): `useTabOverflow.ts` was an ORPHAN under rule 3 (the
   gate red on the lane's tree). PAR-P, PAR-D and PAR-N are appended; PAR-D
   names `defects/**` whole (as B does) so DefectsView's reach does not
   narrow under the LAST-block rule (the gate still reads 177 files) and
   never names `TestRunReportView.vue`; PAR-R waits for zone R's opening (a
   block naming `TestRunsView.vue` today would narrow the List master's reach
   from A1's to two files).
7. NOT RUN, for the master's call: the audit sweep of the report, cases and
   compare routes (the defects route is swept before and after, section 6);
   the examples-huge cells (section 5); `dev check` and the whole suites
   (3.1 and 3.3 are the master's gates by THE BOX).
8. The predecessor's scratch probe `web/tests/journey/zz-udra-probe.e2e.ts`
   is untracked and uncommitted: delete it at the landing.

## 8. The evidence paths (all under `$HOME/.tmp-ci`)

- The logs: `udra-logs/` (`w2-*.log`; the mutants `w2-mut-*.log`; each
  log's first line carries the time, the load and the head).
- The shots: `udra-shots/after/` (36 PNG and their JSON, the final build)
  and `udra-shots/before/` (the base build); the pairs, Defects BESIDE Test
  runs at 1440, 820, 390 and 360 in both themes: `udra-shots/pairs/pair-after-*.png`,
  and BEFORE/AFTER of the registry at 390 and 360:
  `udra-shots/pairs/before-after-defects-*.png`.
- The diff images: `udra-shots/visual-diff/round1-mine/` (the lane's six
  baselines), `refreshed-mine/` (the six as committed),
  `foreign-refreshed/` (what this machine renders for the cells that are not
  the lane's: for the master).
- The manifests: `udra-shots/manifest-vs-survey.md`,
  `udra-shots/manifest-base-vs-after.md`, `udra-shots/sweep-cells.md`.
- The sweeps: `udra-shots/sweep/after/` and `udra-shots/sweep/before/`
  (each with `manifest.json` and `inventory.json`).
- The scripts: `udra-shots/shoot2.cjs`, `pairs.sh`, `manifest.py`,
  `sweep-cells.py`, `axe-probe.cjs`, `hitbox-probe.cjs`;
  `udra-logs/run.sh`, `mutants.py`, `journey-mut*.sh`, `after-1*.sh`,
  `after-2.sh`, `base-1.sh`.

## 9. The fix round (one round for both reviews, A7 and A10) and zone R

Both verdicts at `0b6d80cc` were FIX-FIRST (the code review R1 and the UI
review R1, confirmed by opus); the master's rulings rode with them. Zone R
opened once improve-dashboards landed (`b4a617ca`).

### 9.1 The rebase and the commits

- THE SECOND REBASE: the twenty-eight commits onto `d91ed596` (twenty-six
  commits over `caa98c37`; two files shared by section, no conflict).
  Old, new: `cc6e6e2f 31dcaede`, `4822faf6 ddd28ef6`, `77c82314 25f038bf`,
  `6981e739 f0b0a154`, `02c6b36e 01d70009`, `3009db89 019132bb`,
  `c026803b 31b941e0`, `1d7979a9 bc245eab`, `7b53babc 8209945b`,
  `0c7ef181 0746efb0`, `a59deb75 633c8db3`, `f4b49a7b 038995cf`,
  `41121e26 e4b5c9cb`, `37288186 9e0e8bdb`, `1029e84c 35769dbb`,
  `ed316ef8 0148418d`, `c2d1dc86 3ba5be6e`, `2ebc6f22 45df104a`,
  `ffab3897 e0600201`, `916287a3 372179a8`, `74f2a44e ca1adf1e`,
  `c0a3c1bb ef6a522f`, `9aadb726 ea96d580`, `90f059ab a5c70fbc`,
  `7e6bba0d af0722bc`, `f919cb93 a6074e53`, `879d17aa 31152c59`,
  `0b6d80cc 3e42dd56` (the tag `udra-pre-rebase2` keeps the old tip).
- THE ROUND'S COMMITS: `65f0964a` (zone R: R1, R3, R4 and P13),
  `96e39edd` (both reviews' fixes and the master's floors),
  `682ae19f` (the floors journey's one duplicate declaration, caught by
  vue-tsc in the build), `a6373ac5` (the Group by trigger 44 wide),
  `4c859637` (the refresh 44 wide; the journey probe reads a settled sheet
  and a fractional edge costs no pixel), `0eebb39b` (the baselines: Defects
  for the placeholder, Test runs for improve-dashboards' own look),
  `27a4aec6` (the one menu trigger 44 wide and its height kept: the first
  row's budget), `adcf1eb9` (the Defects key view pins the title sort), and
  the commit carrying this record and the tasks.

### 9.2 Per finding

| Finding | Done | Where |
|---|---|---|
| F1 the live frame mid-walk | YES | `trueUp` takes no token while a load is in flight (`loadInFlight`: the first pages or the walk); the frame re-arms and the true-up runs once after the landing. Two pins (the walk; the first pages, which left the skeleton up before) and the delta spec's law and scenario |
| F2 the journey pinning the retired stack | YES | `mobileDefectsComments.e2e.ts`: the stacked-column, seam and overview-under-nav clauses RETIRE BY NAME (the delta spec); the replacement reads the same truths inside the Overview sheet; green on the final build |
| F3 the group toggle 24px | YES | the control height, the hit pseudo, a 44px row on a coarse pointer; P6 probes it under a grouping |
| F4 the disabled tab's reason | YES | the menu item carries `aria-describedby` and the sr-only span; pinned on a suggestion's menu |
| F5 the Select verb's dead press | YES | pressed, a tap emits `select-done`; pinned |
| F6 the dead tail | YES | the tail asserts the two emits |
| T1, T2, T3 (A8) | APPLIED | in `96e39edd` (the master names them at the landing) |
| R3 the facts' ellipsis | DECLINED | the facts drop by CSS alone (a one-line box clipping its wrapped tail) and CSS cannot see its own overflow: an indicator needs a ResizeObserver and a flag, not one rule. M7's letter stands; the ledger's |
| P0-1 the checkbox over the title | YES | the status part is the overlay's containing block (line 1's icon slot); a journey pin at 390 at zero, one and two selected; shots at 390, 360 and 820, both themes |
| P0-2 the menu off the left edge | YES | the sheet's header marks itself `in-sheet`; the menu is static there and opens from the action row's left edge; journey pins at 390, 360 and 820, Change state expanded too (the mutant read left -40.0 at all three) |
| P1 the placeholder | YES | "Search: words, status==open" (183px in the app font against fields of 240, 210 and 216); the delta spec's string, the design's D7 and the two specs follow (the spec fold) |
| THE FLOORS (the master's ruling) | YES | the sheet's back and close (the hit pseudo, the close 44 wide), the sheet bar's pager verbs (44 squares), the triage strip's verbs and the header's verbs, menu trigger and items (44 high on a coarse pointer), the one menu trigger (44 wide, its height kept). The primitives `TorSheet`, `TorToolbarMore` and `TorGroupLevels` are OUTSIDE the zone map's PAR lists: edited under the ruling, flagged |
| P1-R (Sort one swipe in) | THE OWNER'S | a ruling, not a lane fix: unchanged, for the owner's word |
| 3b, the sheet's other controls | THE LEDGER's | after this round one registry control in the sheet reads under the floor by the survey's probe: "Open signature" (22 high); the traceback viewer's own buttons (24px, a parity component) and its Wrap (24) are the report's |

### 9.3 Zone R (task 1.11, P13)

- R1: an unknown `?group_by=` answered `data: null` and threw Test runs into
  `TorErrorState`; the fetch sees a non-array answer for what it is, moves
  the token and clears the key: the ungrouped list renders and the key leaves
  the URL.
- R2: improve-dashboards' before this zone opened (the control reads
  "Group by: None" at wide, the word and the name stay on the compact diet);
  P13 re-pins it on the Test runs host.
- R3: the wide single-key group head is `TorListRow as="tr"` (no hand
  `tr.ghead`).
- R4: the live pill (and its two sibling pills) and the refresh wear the hit
  pseudo; the refresh and the Group by trigger stand 44 wide on a coarse
  pointer.
- P13's four clauses in `runsFilterBar.spec.ts`; the live clause is the new
  journey `ds-runs-floors.e2e.ts` (green on the final build).

### 9.4 The pins and their reds (the round's new ones)

UNIT mutants (`udra-logs/r2/mutants.py`, the logs `udra-logs/r2/r2-mut-*.log`,
each on the committed tree, the file reverted after): F1 (2 failed), F3, F4,
F5, F6 (3), P0-1, P0-2, P1 (2 files), FLOORS, R1, R2, R3, R4, R4b: each red
once on its named mutant.

JOURNEY mutants, ONE build with every rule and class the new live pins name
reverted (`r2-journey-mut.sh`, `r2-mut-journeys.log`), P5 and P7 green
beside: P6 red (`registry-menu 26x44`, the group toggles `86x24` and
`52x25`, `detail-sheet-back 84x32`, `.dactions .btn.primary 91x28`), P0-1
red (14 rows with the checkbox crossing the title), P0-2 red at 390, 360 and
820 (the menu's left edge -40.0), P13 red (`live-auto 71x32`,
`manual-refresh 32x32`, `group-by-add 30x44`). Two rules were added on the
evidence of the final builds' own reds, which stand as their mutants: the
Group by trigger's width (read `30x44` before `a6373ac5`) and the refresh's
width (read `32x44` before `4c859637`); the one menu trigger's square
(`27a4aec6`) is the FLOORS pin's (the source pin refuses `min-height`).

### 9.5 The gates

- THE ZONE RUN at the fix round's tree (`r2-zone.log`, 62 files with
  runsFilterBar, testRunsGroupedLevels, torGroupLevels and
  dashboardGrouping): 62 passed, 1068 passed and 1 skipped.
- `vue-tsc -b`: exit 0 in every build (it reads the journey files: it
  refused the duplicate declaration before `682ae19f`).
- THE ZONE'S FIVE JOURNEYS on the final build (`r2-journeys.log`):
  `ds-defects-floors` (P5, P6, P0-1, P0-2 at three widths, P7),
  `ds-runs-floors` (P13), `ds-defects-sheet` (2), `ds-defects-zen` (2),
  `mobileDefectsComments` (2): 14 passed.
- THE VISUAL SUITE (`r2-visual-2.log` with the four cells refreshed):
  19 passed; the three reds are the base build's too (the perf probe on this
  box, the two foreign styleguide cells); the a11y gate's five tests pass
  now that fix-dashboards-tabs-a11y has landed. The twelve key views pass
  twice in a row after `adcf1eb9` (on the lane's used seed: section 10,
  N3, re-captures them on the recipe's fresh seed).
- `dev lint`, once, at the end (`r2-lint.log`, at `0eebb39b`): the
  void-directive guard green over 1233 Go files, golangci-lint 0 issues.
  The commits after it change a CSS rule, a spec assertion, a visual
  test's URL and PNGs: no Go.
- `dev docs build`: EXIT 0 (`r2-docs-build.log`). The vocabulary gate: OK.
  `dev typos`: 2, the recorded count (`r2-typos.log`).

### 9.6 The baselines (P14 a)

- Defects at 1440 in both themes: the placeholder (28253 and 28043 pixels,
  3 per cent), then the title sort (`adcf1eb9`, 17602 pixels in light: the
  rows in the title's order and "Sort: Title").
- Test runs at 1440 in both themes: the committed baselines predated
  improve-dashboards' own look (the picker read "Group by nothing", no
  levels row, no verdict column) and that change landed without refreshing
  them; by design 7's rule (the runs and report baselines are refreshed
  once each by whichever lands second) this landing refreshed them (44899
  and 44804 pixels, 4 per cent, none this change's: the base build
  `d91ed596` fails the same cell by the same measure, `r2-base-visual.log`).
- WHY THE TITLE SORT: two fresh seeds and no code change read 2366 pixels
  of difference on the Defects key view (the default sort is Updated and
  the seed's ingest timing orders two rows differently; the diff image
  `visual-diff-r2/defects-light-f3/`). The title sort is a seed constant.
  `keyViews.vis.ts` is the visual suite's file, outside the PAR lists:
  flagged.
- NOT this lane's: `board-light` and `board-dark` fail by the same 67900
  pixels on the base build and on this one (a fresh seed against
  improve-dashboards' committed cells, `r2-board-base.log`), and the four
  TorEntityIdCard cells and three 390 styleguide cells read as in round 1.
- The diff, actual and expected images: `udra-shots/visual-diff-r2/`.

### 9.7 Round 2's evidence (the UI review's list)

`udra-shots/r2/` (35 PNG and `r2-manifest.json`), the final build, a fresh
seed, the lane's own server:

- SELECTION MODE at 390, 360 and 820, light and dark, at zero, one and two
  selected (`select-<width>-<theme>-<n>.png`): on every row the checkbox
  sits on line 1 over the state icon and none crosses the title (10 rows a
  shot, 2 with a two-line title at 390 and 360, 10 at 820: crosses 0,
  off-icon 0, in all 18 shots).
- THE HEADER'S MORE MENU on a real defect's sheet (`menu-<width>-<theme>.png`,
  `-state.png` with Change state expanded): the list spans x16 to 196 at
  390, 360 and 820 (left edge at or right of 0, right edge inside), eight
  items then ten, every item 44 high.
- THE PLACEHOLDER whole at 390 (240px of field), 360 (210) and in the 1440
  split (216): 183px (`placeholder-<width>.png`).
- TEST RUNS' HEAD at 390 (`runs-390-<theme>.png`): the one menu trigger
  44 wide, the refresh 44 wide, the Group by trigger 44 wide (their hit
  bands 44 high, `ds-runs-floors` green).
- The pairs, Defects beside Test runs at 1440, 820, 390 and 360 in both
  themes, and before/after of the registry at 390 and 360:
  `udra-shots/pairs-r2/`. The survey's recipe on the final build:
  `udra-shots/after-r2/` (36 shots), its manifests
  `udra-shots/manifest-r2-vs-survey.md` and `manifest-r2-base-vs-after.md`:
  at 390 text under 12px 16 to 0, labels truncated 1 to 0, no contrast
  failure, the first row at y298 (the budget 305; a 44-square menu trigger
  had put it at 310 before `27a4aec6`).

### 9.8 Recipe (b), the audit sweep of the report, cases and compare routes

BEFORE the base build `d91ed596` on 8963, AFTER the final build on 8962
(`udra-shots/sweep-r2/{before,after}/`, `udra-shots/sweep-cells-r2.md`):
208 cells before, 252 after (base 84, open 140, state 20, focus 8), no cell
errored in either. On every base cell of the four routes the scroll gate
passes and axe's color-contrast reads no violation, before and after;
minFontPx 11 before AND after on the report, Cases and compare cells (the
parity scale's licensed 11px step on those surfaces: Q1's recorded
consequence, not this change's to move) and 12 on the defects cells; no
measure moved the wrong way on any cell. (Q3 moved six heads at the compact
tier: the sweep's own cells carry the before and the after.)

### 9.9 Recipe (c), the examples-huge cells, and the walk's render cost (B-1)

The owner's demo database, a consistent read-only snapshot (`sqlite3
.backup` from a `mode=ro` open: the shared demo on 8670 untouched), served
by two binaries on their own ports with an empty storage: AFTER the final
build (8964), BEFORE `d91ed596` (8965). Never a build, a seed or a write of
the owner's state.

- THE CELLS at 390 light (`udra-shots/manifest-huge-base-vs-after.md`):
  text runs under 12px in the viewport 24 to 0 (the "24 to 0" cell closed;
  41 to 0 scrolled), surface-owned controls under 44 by the survey's probe
  16 to 11 (the eleven are perfect 44 bands read 42 by the probe's step, as
  on the demo), labels truncated 1 to 0, the page's sideways overflow 0,
  axe color-contrast none, the title 15px at y92 to 16px at y66. On the
  owner's data the count line wraps ("904 defects · 12 open · 891
  suggested · 1 dismissed"): the first row at y319 (BEFORE 323).
- THE WALK (`r2-huge-*.log`): 38 rows listed before (the first pages, and
  no note with Total on), 904 after, in 2.1 s; the count line the same
  whole-set truth on both; no page error.
- THE RENDER COST (the steer of 2026-12-07; `huge-cost.cjs`, three runs a
  cell on a quiet box, load 1.3 to 2.5; the medians, `r2-cost-*.log`):

| Cell | time to the first row | time to the last row | long tasks: count, total, longest | DOM elements | JS heap | one style recalc + layout of the list | 30 scroll frames: max, mean, over 25ms |
|---|---|---|---|---|---|---|---|
| AFTER 1440 (904 rows) | 314 ms (294 to 661) | 686 ms (670 to 1321) | 4, 470 ms, 264 ms (longest to 447) | 32,888 | 65 MB | 5.8 ms (4.6 to 7.1) | 17 ms, 16.3 ms, 0 |
| AFTER 390 (904 rows) | 263 ms (263 to 411) | 593 ms (564 to 858) | 4, 404 ms, 227 ms (longest to 284) | 31,995 | 65 MB | 5.0 ms (4.5 to 6.0) | 17 ms, 16.3 ms, 0 |
| BEFORE 1440 (38 rows) | 260 ms (249 to 325) | the same | 2, 111 ms, 57 ms | 3,401 | 15 MB | 0.3 ms | 17 ms, 16.6 ms, 0 |
| BEFORE 390 (38 rows) | 360 ms (338 to 458) | the same | 2, 168 ms, 95 ms | 3,420 | 16 MB | 0.6 ms | 17 ms, 16.7 ms, 0 |

  Read: the walk lands 904 rows about 0.4 s after the first paint, in ONE
  long task of 0.2 to 0.45 s (the landing and its sort); the DOM is ten
  times the first pages' (33k against 3.4k elements) and the heap four times
  (65 against 15 MB); a whole-list style recalc with layout costs 5 to 7 ms
  against under 1 ms, inside a 16.7 ms frame; a programmatic scroll of the
  904-row page holds the frame at every width (no frame over 25 ms in 30).
  The proposal's deferred item 3 (the registry's window) has its number.

### 9.10 Remainders and flags

1. P1-R (Sort one swipe in at 390 and 360): the owner's word, unchanged.
2. The sheet's one registry control still under the floor by the probe:
   "Open signature" (22 high); the traceback viewer's buttons and Wrap are
   the report's parity component: the ledger's.
3. On the owner's data the count line wraps at 390 (the first row at 319
   against 323 before; the demo's budget holds at 298): the UI review's 3g.
4. The visual suite's `keyViews.vis.ts` and the three primitives
   (`TorSheet`, `TorToolbarMore`, `TorGroupLevels`) edited outside the zone
   map's PAR lists, each under a ruling or the baseline's own determinism.
5. Pre-existing on the base build and left as committed: `board-light` and
   `board-dark`, the four TorEntityIdCard cells and three 390 styleguide
   cells, the perf probe on this box.
6. The scratch probe `web/tests/journey/zz-udra-probe.e2e.ts`: untracked,
   delete at the landing.
7. The UI review's P2 notes 3c to 3k (density at 360 by the clock, the
   child row's indent, the count under a filter, the reference's own result
   name at 390, Custom patterns' byline at 1440, the help's "row"): the
   ledger's, untouched here.
8. THE ZONE MAP: the PAR-R block is appended at the zone's opening
   (A1's whole component set beside the view, so TestRunsView's reach stays
   whole under the LAST-block rule: the gate reads it as zone PAR-R and
   `designSystemLaw.spec.ts` passes; the waves PAR-P,PAR-D and
   PAR-R,PAR-D,PAR-P share no file). `check-design-zones` is red on the tip
   for a file that is not this lane's: improve-dashboards'
   `web/src/composables/useGroupingRecent.ts` (`b4a617ca`) matches no
   bucket, an orphan under rule 3 on `d91ed596` as on this tree: one line
   in the map, its owner's.

## 10. The re-check R2's fix round (N1 to N3 and the six folds)

The combined re-check R2 (`_work/briefs/recheck-unify-defects-runs-anatomy.round2.md`,
a fallback verdict) held every finding of both R1 reviews and asked for
three small items and six A8 folds. The tree before: `4146dee6`; after:
the commits below. No rebase in this round (the master's call): the tip
moved by twenty-four commits (specs and folds of other changes), one file
shared (`TorGroupLevels.vue`: this change's `.tgl-add` rule, the tip's
comment rewording): a throwaway merge of this tree with the tip
auto-merges that file with no conflict.

### 10.1 The commits

- `a5a4f8c3`: N1, the token's neutral default, with its zone line; N2 =
  VT-1, the test title's escape.
- `5bf81b83`: VT-2 to VT-4c, the record's exact texts.
- `09a02293`: N3, the four key-view cells re-captured on the recipe's
  fresh seed.
- The commit carrying this section and the task's line.

### 10.2 N1: the token lint

`scripts/token-lint.sh` was red on this change's own `--tor-reg-depth`
(`RegistryRow.vue` sets it inline per row and reads it at the D17 indent,
from `f0b0a154`; defined in neither tokens file): the first step of
`just check web`, run by nobody in either round. `tokens.css` declares it
beside `--tor-tree-indent`, NEUTRAL 0 (the `--tor-row-accent` pattern: the
name stays, the D17 pins with it); every row sets the property inline, so
no pixel can move. The zone line: `tokens.css` in PAR-D.

- On this branch the lint's one remaining line is the base's own
  (`TorGroupLevels.vue`'s comment, improve-dashboards': the re-check's O6,
  fixed on the tip by `7884e948`).
- THIS TREE ON THE TIP reads green: a throwaway worktree at `4146dee6`,
  `git merge --no-commit origin/design-testorama-allure-architecture`
  (auto-merging that one file, no conflict), N1's `tokens.css` laid over:
  `token-lint: OK — 120 var() refs + 14 quoted refs, all defined`.

### 10.3 N2: the one ESLint error

The escaped apostrophe in the floors journey's P0-2 title
(`no-useless-escape`): `eslint` on the file 0 errors, and
`eslint . --quiet` over the whole web 0 errors on the final tree.

### 10.4 N3: the four cells on the recipe's fresh seed

The Defects and Test runs cells of `0eebb39b` and `adcf1eb9` were
captured on a USED seed (the zone's journeys had run on that state, and
`just visual` reuses a live server). RE-CAPTURED per the recipe
(`udra-logs/r3/capture.sh`): `journey-clean`, a fresh `_journey-serve`,
NO journey before the capture; each cell first compared against its
committed baseline (the diff image kept), then refreshed alone
(`--update-snapshots -g` on the one title); then the whole suite once on
the same fresh seed; the five journeys AFTER (they write the seed).

| Cell | The committed (used-seed) cell on the fresh seed | After the re-capture, on the fresh seed |
|---|---|---|
| `runs (light)` | 1313 pixels (0.1 per cent) | green |
| `runs (dark)` | 1319 pixels | green |
| `defects (light)` | 25600 pixels (2 per cent) | green |
| `defects (dark)` | 25340 pixels | green |

- Exactly four PNGs changed (`git status` under the key views: 4).
- THE WHOLE SUITE on that fresh seed (`r3-visual.log`): 17 passed, 4
  failed. Green: the a11y gate's seven; the key views projects-overview,
  runs, report, defects and cases (ten cells). The reds are not this
  lane's: `board (light)` (improve-dashboards' committed cells against a
  fresh seed, the master's; `board (dark)` did not run: the chain is
  serial), the perf probe on this box, the two foreign styleguide cells.
- The diff, actual and expected images of the four:
  `udra-shots/visual-diff-r3/<cell>/`; the committed and the fresh cells
  beside them (`committed/`, `fresh/`).
- The journeys after the token default and the capture: 14 passed
  (`r3-journeys.log`).

### 10.5 The folds and the scripts

- VT-1 rode with N2; VT-2 (the delta's enumeration), VT-3 (the
  STYLEGUIDE's 44px bullet), VT-4a (TorToolbarMore's contract), VT-4b
  (TorSheet's chapter), VT-4c (DESIGN.md's add trigger) in `5bf81b83`,
  the record's exact texts.
- THE SCRIPTS (the re-check's O4): `mutants.py`'s FLOORS entry and
  `journey-mut.sh` carried the trigger's removed `min-height`; both
  corrected to the width alone (a first correction dropped a bracket and
  is corrected again; both compile). The FLOORS unit mutant re-run on the
  final tree with the corrected runner: red once
  (`udra-logs/r3/r2-mut-FLOORS.log`). The journey-mutant script was not
  re-run: its one log predates `27a4aec6`, and the width's own red stands
  in it (`registry-menu 26x44`: the rule removed entirely).

### 10.6 The gates of this round

- The zone's spec list at `a5a4f8c3`'s tree (N1 and N2 in): 62 files,
  1068 passed and 1 skipped (`udra-logs/r3/r3-zone.log` with
  `r3-zone-resultGrouping.log`).
- The build: EXIT 0 (`r3-webbuild.log`); the floors journey and the
  zone's four others: 14 passed.
- `dev lint`, once, at the end (`r3-lint.log`, at `09a02293`): the
  void-directive guard green, golangci-lint 0 issues.
- `dev docs build`: EXIT 0 (`r3-docs-build.log`); `dev typos` 2, the
  recorded count; the vocabulary gate OK; `openspec validate --strict`
  valid; `token-lint.sh` as 10.2 reads; `eslint . --quiet` 0 errors.
- `check-design-zones.sh`: the one orphan is improve-dashboards'
  `useGroupingRecent.ts` on the tip, as in round 2.
