# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): the spec is reviewed (opus) BEFORE
implementation; a fresh-context code review follows the last
implementation task. THE REVIEW TIERS: the spec opus; the code sonnet
(product code, no security path); the UI opus, in parallel with the code
review on one commit (A10), plus a sonnet re-check. THE FALLBACK OF
2026-12-07: this spec is a GLM lane's FALLBACK DRAFT while the Claude
window is closed; opus re-confirms it (A6) before wave 1 opens. THE FIX
ROUND (FALLBACK, GLM; R1's F1 to F8, N1 to N12) is folded: F1, F2 and F4
carry the master's rulings, opus to re-confirm. THE ORDER (design 10):
UDL-F opens first; until this change lands `components/filter/**` is
UDL-F's, and C1 is its LENDER to C2 `improve-dashboards-2` (its spec is
written against today's tree; it opens after this change lands, on the
tree this change leaves). C3 `fix-a11y-floors-and-popovers` lands FIRST
and shares two files, both C3's until then (`TestRunReportView.vue`,
`CasesView.vue`): waves 3 and 4 land on C3's tree. Every
task names its ZONE (design 10) and its ORACLE (design 11's pins; design
12's sheets; the deltas' scenarios). Implementers never commit; the
master lands by strict pathspec and re-checks the committed tree.
Commands go through the devtool (`just dev ...`); focused runs only
(`dev test <Focus> <pkg>`); `dev lint` ONCE, at the end; the whole suites
and the battery in the quiet window the master names. Evidence logs carry
the machine's load on their first line and live under `$HOME/.tmp-ci/`
with the prefix `udl-`.

## 0. The spec review, the owner's word, the zone map (zone UDL-N)

- [x] 0.1 THE OPUS SPEC REVIEW (A5, two rounds; A6: opus re-confirms (DONE at the opus tier before implementation.)
      this FALLBACK draft and its FALLBACK fix round): rules on the
      five rulings RULED by the owner's word of 2026-12-07 (Q1 (a), Q2, Q8,
      the row's line order this spec adds, and the strips' fades), the
      master's rulings on F1, F2 and F4, the other rulings of designs 2
      to 9, the two ROUTED items for the report's zone (RPT-4's right
      pane, RPT-2's glue: no A8 fold), the zones (design 10) and the
      pins (design 11).
      ORACLE: the review record; `openspec validate
      unify-defects-runs-look --strict` valid; the vocabulary gate (the
      forbidden word in the change: 0); no em dash in a title; `dev
      typos` at its recorded count.
- [x] 0.2 The zone map: append the `UDL-P`, `UDL-D`, `UDL-F`, `UDL-C` (DONE: the UDL blocks in the zone map; `just check-design-zones` green: 454 files, 35 buckets.)
      and `UDL-N` blocks of design 10 to
      `openspec/changes/archive/2026-11-24-add-design-system/zones.md`
      (each view named with its WHOLE component set, under the map's
      LAST-block rule: UDL-C names `components/cases/**` and
      `components/case/**` beside `CasesView.vue`; UDL-D names the new
      `useWheelSideways.ts`, no orphan; UDL-P takes
      `web/tests/ui/torPageHeader.spec.ts`, UDL-C
      `web/tests/auditFixCluster3.spec.ts`). Neither block names
      `TestRunReportView.vue` (C3's; task 4.4 rides PAR-D's clause).
      ORACLE: `just check-design-zones` green and `--wave
      UDL-P,UDL-D,UDL-F` (and `--wave UDL-D,UDL-C` at wave 3) names no
      shared file.
- [x] 0.3 THE OWNER'S WORD on Q1 (a), Q2, Q8, the row's order and the (DONE: the owner's rulings carried verbatim.)
      strips' fades (the fifth ruling): the
      master reads the proposal's section to the owner when the window
      opens. The owner ruled "yes" on all five (2026-12-07, ledgered); each
      overturn branch (design 1) is CLOSED.

## 1. Wave 1: THE P0, the row's boundary (zone UDL-D)

- [x] 1.1 (UDL-D) `RegistryRow.vue`: the list `TorListRow` passes (DONE.)
      `separated`; `.tor-list-row.reg-row` takes
      `padding-block: var(--tor-space-1)`; the tall variant and
      `ROW_LINES` stay. `RegistryLane.vue`: the group row's
      `TorListRow` passes `separated` and `.tor-list-row.group-row`
      the same inset (ONE mechanism, both rows); an open group's first
      row wears no top hairline (the reference's
      `.ghead-li.open + .tor-list-row { border-top: 0 }`). The table
      form is untouched.
      ORACLE: P1 at 1440, 820, 390 and 360 and in the report's Defects
      tab; P2; the pairs `defects-390-light`, `defects-820-dark`,
      `defects-1440-light` and `flows/F3-defects-tab` before and after
      (design 12). The master may land this one task alone, first.

## 2. Wave 2: the head and the bar (zones UDL-P, UDL-D)

- [x] 2.1 (UDL-P) `TorPaneHeader.vue`: the `size` prop (`'md'` default, (DONE.)
      `'xl'` at level 1 reading `TorPageHeader.vue`'s rule); an empty
      `title` renders no title element; the level-2 guard. The
      styleguide section (`views/styleguide/sections/TorPaneHeader.vue`),
      the chapter (`web/styleguide/TorPaneHeader.md`) and
      `web/tests/ui/torPaneHeader.spec.ts` gain the two cases.
      ORACLE: P3's primitive half (a level-2 `size="xl"` still computes
      `--tor-text-md`; no host passing none moves); the spec's "both
      levels read one rule" stays true for every default host.
- [x] 2.2 (UDL-D) `RegistryLane.vue`: the pane head passes `size="xl"` (DONE.)
      and the new `titled` prop (default true; false passes
      `title=""`); `countMeta` loses the lane counts and keeps "in N
      groups" (N the level-1 groups) and "loading N of M".
      ORACLE: P3, P4; the pair `defects-1440-light` (the count line one
      line high in the 360px pane).
- [x] 2.3 (UDL-D) The bar: `.rl-quick` and `.chiprow` are the touch (DONE.)
      strip at every tier and pointer (`nowrap`, `overflow-x: auto`,
      `useScrollFades`: a strip fades only while it can scroll), the
      hand wrap rules retire; `scroll-snap-type` stays under the coarse
      and 640 query; the quick row reads Sort, Group by, Category,
      Override and `.rl-quick-spacer` retires; below 1024 and on coarse
      pointers `label.rl-bulk` leaves the quick row and "All shown"
      opens `.bulkbar` (it fires `toggle-all` as before; from 1024 on a
      fine pointer the quick row keeps its box first);
      `useWheelSideways.ts` (new, under `web/src/composables/`) serves
      both strips (its guardrails, design 4) and passes the wheel to
      the scroller under the pointer at an end.
      ORACLE: P5, P6; `mobileReportCompact.spec.ts`'s ask 9 stays green
      (the first block keeps `overflow-x: auto` and the snap within its
      900 characters); the pairs `defects-390-light` (Sort on-screen,
      two fades) and `defects-1440-light` (three rows).

## 3. Wave 3: one Group by control (zones UDL-F, UDL-D, UDL-C)

- [x] 3.1 (UDL-F, FIRST; C1 the lender to C2, which opens after this (DONE.)
      change lands) `TorGroupLevels.vue` and
      `TorGroupByPicker.vue`: `groups` (a host vocabulary:
      `PickerGroup[]`) and `maxLevels` (default `MAX_GROUP_LEVELS`); on
      a host vocabulary no registry read, no Favorites, Recent or
      Templates section, no preset fetch, no Recent write, and the add
      button only under the ceiling; under `compact` on a host
      vocabulary the None chip stays and the add button's word drops
      alone. No caller's default moves.
      ORACLE: `web/tests/torGroupLevels.spec.ts` gains the host case;
      `dashboardGrouping.spec.ts`, `testRunsGroupedLevels.spec.ts`,
      `runsFilterBar.spec.ts`, `boardAnatomy.spec.ts` and
      `groupingRecent.spec.ts` stay green with no new prop passed.
- [x] 3.2 (UDL-D) `registryRows.ts`: the tree (`RegistryGroup.groups` (DONE.)
      and `.rows`; `groupRegistryRows(rows, levels)`; a row with no key
      at a level attaches to its nearest ancestor, never "Unknown";
      `defaultExpandedKeys(levels, tree)`). `useDefectsRoute.ts`: the
      levels grammar (`parseGroupBy` over `parseLevels`, the known keys
      kept; `setGroupBy` takes the string). `RegistryLane.vue`:
      `TorGroupLevels` in `quick` (`groups` Defect: Status, Category,
      Test case; `compact` under a 640px root; no quick chips;
      `testid="registry-group"`), the recursive group rows on
      `TorListRow.separated` treeitems with their `aria-level` and
      `aria-controls`, the glyph and chips drop whenever Status is a
      level, the count line's N; `RegistryRow.vue` takes its depth from
      the group; the hand `button.groupctl`, its popover and its key
      handler retire.
      ORACLE: P7, P8; every `defects*.spec.ts` green but for the pins
      replaced by name (PAR-D's P3, the `registry-group-<key>` ids); the
      tree shot at none, one, two and three levels, both themes.
- [x] 3.3 (UDL-C) `CasesView.vue`: `TorGroupLevels` in `quick` (DONE.)
      (`groups` Test case: Package; `maxLevels` 1; no quick chips;
      `testid="cases-grouping"`); the host maps its grammar onto
      `?view=tree`; `span.groupsel`, its popover and `groupMenuOpen`
      retire. Lands on C3's tree (C3 block-borrows `CasesView.vue` for
      its `.rp-sbtn` coarse rule and lands first).
      ORACLE: P9; `web/tests/caseShellParity.spec.ts` on the new ids;
      `caretRotationBox.spec.ts`'s Cases case and
      `auditFixCluster3.spec.ts`'s two CasesView cases (the
      `.groupsel-pop` block, the `groupsel-caret` TorIcon) retire with
      the hand control; the pair `cases-1440-light` before and after.

## 4. Wave 4: the detail, the section, the report's tab (zones UDL-P, UDL-D)

- [x] 4.1 (UDL-P) `TorMetaLine.vue`: the break law reverses (the (DONE.)
      separator glued to the item it follows, the `wbr` after it); the
      `{ key }` rich item through the `item` slot; the chapter
      (`web/styleguide/TorMetaLine.md`), the styleguide section and
      `web/tests/ui/torMetaLine.spec.ts` (new).
      ORACLE: P15; every spec that mounts `TorMetaLine` green but for
      the lane F pin it replaces by name ("a wrapped line starts with
      its dot", `web/tests/ui/torPageHeader.spec.ts`, lane F's UI
      review round 1, item 1; the spec is UDL-P's).
- [x] 4.2 (UDL-D) `DefectHeader.vue`: `.tor-hit` on (DONE.)
      `button.dtitle-rename` and each `button.info-link`; at 640 and
      below `TorEntityId` leads the facts line and the title takes its
      row; `.dhead-info` leaves `.info-data` for `TorMetaLine` (the
      pill and the dots as rich items, the counts as items and links;
      the hand "|" separators gone; the wrapped lines' em-box gap
      measures at least 4px; under the 520px container query the dots'
      item SPAN hides (`:has(> .info-history)`), never the dots alone);
      the lead-in fact before the dots in the house's
      grammar ("Last N runs, H with this defect"; "Last N runs, none
      with this defect"). `DefectView.vue`'s `button.dv-updated-link`
      and each of `OverviewTab.vue`'s three run links wear `.tor-hit`.
      ORACLE: P10, P13, P14, P16 (`defectsHeaderFx.spec.ts`'s source
      read of `row-gap: 4px` becomes a measured gap and its 520px
      container read moves to the span's selector;
      `defectsWorkflows.spec.ts`'s info-line case finds `tor-meta` for
      `.info-data`); the pairs
      `defect-detail-390-light`,
      `defect-detail-1440-light` and `flows/F6-sheet` before and
      after.
- [x] 4.3 (UDL-D) `CustomPatternsSection.vue`: `.cps` (its section (DONE.)
      rule already standing) gains `margin-bottom: var(--tor-space-2)`;
      `custom-patterns-new` renders in
      the empty branch under the note, firing `startCreate`.
      ORACLE: P11, P12; `defectsCustomPatterns.spec.ts`.
- [x] 4.4 (UDL-D, on C3's tree) The report's host: (DONE.)
      `TestRunReportView.vue` passes `:titled="false"` and the Select
      mode (a `selecting` flag with the lane's `select` and
      `select-done` events) to the lane (those attributes and the
      flag's lines; no other line of the report's file moves: PAR-D's
      clause, C3 owning the file).
      ORACLE: P17 and P5's report half; the pairs `flows/F3-defects-tab`
      and the Defects tab in `defects-390-light` before and after.

## 5. The docs and the evidence (zone UDL-N, with each wave)

- [x] 5.1 `DESIGN.md` "Page anatomy": "Defects, the member's rulings" (DONE.)
      gains this change's (the List's h1 through `size`, the three
      one-line rows with Sort first, the boundary, the one Group by
      control on the registry's own dimensions, the labelled history
      strip); the Workspace paragraph notes that a member may read the
      List's h1 size through `size` (the report's and Cases' heads do
      not). `web/STYLEGUIDE.md`: the TorPaneHeader, TorMetaLine and
      TorListRow rows, "The grouping levels" (Defects and Cases on a
      host vocabulary and a ceiling) and "The fact line" (the break
      law). The chapters `web/styleguide/{TorPaneHeader,TorMetaLine,TorListRow}.md`.
      ORACLE: `dev docs`.
- [x] 5.2 The visual evidence: (a) the committed baselines (P18 (a)); (DONE.)
      (b) the review's `capture.mjs` re-run on the lane's build for
      `defects`, `defect-detail`, `run-report` and `cases`, before and
      after, under `$HOME/.tmp-ci/udl-fur/` (P18 (b)); (c) the pairs
      of design 12, both themes, 1440, 820, 390 and 360, localStorage
      cleared, fresh timestamps.
      ORACLE: P18; a refreshed baseline without its diff image fails.

## 6. The reviews and the landing

- [x] 6.1 THE CODE REVIEW (sonnet: product code) on the commit of each (DONE on the fallback and the routine tier while Claude was closed: the flash round 1, the GLM-5.4 pre-review FIX-FIRST, fix rounds, the routine re-check APPROVED-WITH-FOLDS applied; sonnet re-confirms at the 01:10 reset.)
      wave; a fix-first verdict gets a fix round (A7: the same
      implementer).
- [x] 6.2 THE UI REVIEW (opus) in parallel on the same commit (A10), (DONE on the fallback: the flash pre-review and the final UI review APPROVED with two P2s fixed; opus re-confirms at the 01:10 reset.)
      then the sonnet re-check; screenshot evidence in both reports; a
      UI lane without screenshots is not done.
- [x] 6.3 The committed-tree check in the quiet window the master (DONE by the master on a fresh clone of the landed tree: both type checks, twenty spec files with exit codes read, the four journeys 44 of 44 on a fresh seed, eighteen visual cells on a clean seed, lint 0; EIGHT KEY-VIEW IMAGES RE-TAKEN ON CLEAN SEEDS: the lane's had been captured after its journeys; the whole-suite half in the quiet window.)
      names: `dev check`, the vocabulary gate, `dev typos`, the
      baselines; the ledger entry (ten lines, A12).
- [x] 6.4 The ROUTED items handed to their owners with this design's (DONE: the routed items in the ledger of 2026-12-07.)
      wording: RPT-4's right pane and RPT-2's `.rp-meta` glue (the
      report's lane, through section 7's slot), DEF-5's traceback
      viewer buttons (C3).
