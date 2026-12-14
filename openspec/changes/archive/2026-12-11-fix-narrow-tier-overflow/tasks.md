# Tasks — fix-narrow-tier-overflow

THE PIPELINE LAW (AGENTS.md rule 2): "Spec, review, apply, check,
commit, review, check, commit". This spec is reviewed by GLM-5.4 (round
1; re-check rounds on GLM-5.3, A5 and A19) BEFORE any implementation;
the code review (GLM-5.4, PRE-REVIEW for the sonnet tier: product code;
by mutation, A9) and the UI review (GLM-5.3, PRE-REVIEW for the opus
tier; A18: interactions and pixels move at every item) run in parallel
on one commit (A10); a fix-first verdict gets one fix round to the same
implementer (A7); implementers never commit: the master lands by strict
pathspec, then the committed tree is re-checked. Commands go through the
devtool (`just dev ...`), never raw `npm` or `pnpm`; `dev lint` ONCE, at
the end; never two compile-heavy gates at once in the lane. Symbols, not
line numbers (A4); the test mechanics are the implementer's. ONE LANE
over ONE zone map (design 7), SEVEN items, each with its own pins and
mutants (design 5) and its own focused cells at the landing (A17). THE
PICKER FILES DO NOT MOVE, nor `ui/TorPopover.vue`, `ui/layers.ts`,
`ui/TorDialog.vue`, `ui/TorSheet.vue`, nor a token. THE ORDER: the two
files the picker batch's zone map still names (`MilestoneCombobox.vue`
its Z4, `milestoneCombobox.spec.ts` its Z7; that batch's fix round
landed at `631be799` without touching either) open after that batch's
close, one owner at a time (the master's order, design 7; met: that
batch closed at `6ae1ba59`). THE WORLD
every cell reads (design 0): the lane's own server on its private port,
the demo seed and the journey seed; each journey cell makes its own rows
through the public API (a 97-character milestone, filter groups of 1, 2,
3 and 5 members, a testrun with five global artifacts) and leaves none
behind; item 6's cell mocks the listing.

## 0. The before, on the tip

- [x] 0.1 The cells of design 5, written first and run on the tip. ORACLE:
      RED where design 0 measured: P1.2 (the verbs 24 by 24 at 390 touch,
      the one-member row split), P2.1 and P2.2 (no title), P3.3 (axe
      `button-name` 2 and 3; 24 by 24 at 820 and 1024 touch), P4.2 (the
      document 1080 and 1228 at 1024; 24 by 24 at 1024 touch), P5.2 and
      P6.1 (the host's face; 121 and 120 px), P7.2 (dark 4.5028). The F-unit
      pins (P1.1, P3.1, P3.2, P4.1, P5.1, P7.1) RED at their source legs.
      TIP-GREEN controls kept as written: the 1440 fine-pointer legs of
      P1.2, P3.3 and P4.2, and P4.2's 820 touch leg; the link mode in P5.2;
      the light leg of P7.2.
- [x] 0.2 The first cell of item 3 opens the fullscreen header by
      `att-modal` and reads its island verbs (design 1.3's reading): if a
      verb there stands outside the pattern, it is a fold inside Z3, and
      its measure joins the handoff.
- [x] 0.3 The before pair for the UI review, both themes: the Filters page
      at 390 touch and 1440, the milestone panel, the Attachments sheet at
      390 and 820 touch and the plane at 1024 touch and 1440, the
      Milestones page at 1024 mouse and touch and at 1440, the History
      chip and the styleguide's two entity-id sections, the picker's verb
      under the pointer, a canvas ghost and a sheet's ghost.

## 1. Z1: the group row's verbs are one unit (item 1)

- [x] 1.1 `FilterGroupsEditor.vue`: the three row verbs (Move up, Move
      down, Delete group) inside one `.grow-verbs` container (`display:
      inline-flex; gap: var(--tor-space-2); margin-left: auto; flex:
      none`); the spacer span removed; the buttons themselves moved, their
      refs and handlers untouched (hazard 1).
- [x] 1.2 Under `@media (pointer: coarse)` each `.grow-verbs .iconbtn`
      takes `min-width: 44px; min-height: 44px` (the box floor, no
      `tor-hit`), with the comment naming the measure (design 1.1).
- [x] 1.3 P1.1 green (`filterGroupsEditor.spec.ts`); P1.2 green
      (`settings-filter-group-membership.e2e.ts`); m1-a to m1-d red each at its pin, and m1-d2 (the box floor dropped for bands: 24 wide at the page).

## 2. Z2: the milestone row's title (item 2)

- [x] 2.1 `MilestoneCombobox.vue`: each milestone row's `title` is
      `opt.name`; the create and clear rows carry none.
- [x] 2.2 P2.1 green (`milestoneCombobox.spec.ts`); P2.2 green
      (`milestone-picker-keyboard-model.e2e.ts`); m2-a and m2-b red.

## 3. Z3: the chip's verbs are named, the floor by the pointer (item 3)

- [x] 3.1 `AttachmentChip.vue`: every `IconButton` mount passes (the
      row's four, the fullscreen header's three; the viewer mounts carry
      none) `title` and `'aria-label'` through `island-props` (the text
      its wrapper carried); no wrapper `span` keeps a `:title` beside a
      verb (one tooltip). The fullscreen header's mounts included (task
      0.2).
- [x] 3.2 The four floor declarations move under `@media (pointer:
      coarse)`; `.att-mime { max-width: 12ch }` stays under `(max-width:
      640px)`. The fullscreen header's verbs, outside the pattern on the tip (unnamed;
      24 by 24 at every tier: task 0.2's reading), take the same floor through a fifth
      declaration in that block, `.att-fs-verb :deep(button)` (P3.3 reads them at the page;
      P3.2 reads the four).
- [x] 3.3 P3.1 and P3.2 green (`attachmentChipVerbs.spec.ts`, new); P3.3
      green (`report-attachments-sheet.e2e.ts`); m3-a to m3-d red.

## 4. Z4: the wrap contains its positioned parts; the tablet's floor (item 4)

- [x] 4.1 `MilestonesTable.vue`: `.tbl-wrap { position: relative }`, its
      comment naming the containing-block cause and the measure.
- [x] 4.2 The absolutely positioned descendants inside the wrap,
      enumerated before and after (hazard 5); the row menu's and the
      confirm strip's placement unchanged.
- [x] 4.3 The expand verb (`MilestonesTable.vue`) and the row menu's
      trigger (`MilestoneRowMenu.vue`) wear `tor-hit`; under `@media
      (pointer: coarse)` both stand `min-width: 44px`. The wide tier's
      table alone: the narrow rows' two triggers keep their 24 by 24
      boxes.
- [x] 4.4 P4.1 green (`milestones.spec.ts`); P4.2 green
      (`ds-milestones-list.e2e.ts`, a 1024 cell); m4-a to m4-f red.

## 5. Z5: the id's face; the registry's comment (items 5 and 6)

- [x] 5.1 `TorEntityId.vue`: the interactive reset declares
      `font-weight: inherit` and no `font` shorthand; its comment names
      the cascade (the order over the root's size, the specificity over
      `.tor-mono`) and the three mounts' measures.
- [x] 5.2 `DetectorsSection.vue`: the id column's comment re-taken (the
      chip's width follows the id grammar's face: 107 px whatever the
      characters; the track 128 px leaves 21; the tip read 121 and 120 on
      the real rows, 125 on a scratch mount); `--det-id-col` unchanged.
- [x] 5.3 P5.1 green (`ui/TorEntityId.spec.ts`); P5.2 and P7.2's faces
      green (`entityIdPrefixOnFill.e2e.ts`); P6.1 green
      (`detectors-id-column.e2e.ts`, new, the listing mocked); m5-a to
      m5-c and m6-a red.
- [x] 5.4 The eight entity-id styleguide baselines and every other
      baseline that shows an interactive id (enumerated at the first
      visual run) re-taken by the suite's own recipe; every baseline and
      journey that pins an interactive id's width or hit count read
      standing and named (hazard 6).

## 6. Z6: the ghost family's dark hover (item 7)

- [x] 6.1 `base.css`: one rule, `:root[data-theme='dark'] .tor-btn.ghost:
      hover:not(:disabled)`, painting `background-color:
      var(--color-bg-overlay)` under a flat `background-image` layer of
      `--color-control-bg-hover`; its comment names the finding, the
      margin (7:1 on any ground) and the hosts the specificity outranks.
- [x] 6.2 P7.1 green (`statusContrast.spec.ts`: the rule's shape and the
      site over [the overlay, the verb's ground, its wash]); P7.2 green
      (`entityIdPrefixOnFill.e2e.ts`: the cursor row's pair 7.0 or more
      in both themes; the canvas ghost's grounds); m7-a to m7-c red.

## 7. Z7 and Z8: the cells and the re-pins

- [x] 7.1 The standing neighbours read green on the change:
      `filterGroupsEditor.spec.ts`, `milestoneCombobox.spec.ts`,
      `milestones.spec.ts`, `ui/TorEntityId.spec.ts`,
      `jsDetectorsSection.spec.ts`, `attachmentParity.spec.ts`,
      `attachmentBack.spec.ts`, `reportAttachmentsSheet.spec.ts`,
      `statusContrast.spec.ts`, `designSystemLaw.spec.ts`,
      `glyphLaw.spec.ts`, `reportTypeFloor.spec.ts`.
- [x] 7.2 The journeys' cells green in both theme orders: the five files
      design 7 names plus the new one; the S-C2 overflow-uniformity cells
      and the filters floors cell (`settings-filters-floors.e2e.ts`)
      re-run for the taller rows (hazard 2).
- [x] 7.3 `vue-tsc` and eslint clean; `bash scripts/token-lint.sh` green.

## 8. Z9 and Z10: the docs and the deltas

- [x] 8.1 `web/styleguide/TorEntityId.md`: one sentence (the interactive
      reset declares no `font` shorthand: the face is the grammar's on
      every mode). `web/STYLEGUIDE.md`: the island pattern names the verb
      (`title`, `'aria-label'` through the props); a floor stands on the
      pointer's media, never a width line.
- [x] 8.2 The five delta files stand as the lane's script cut them;
      `python3 ~/.tmp-ci/nto-spec-logs/build-deltas.py --check` green on
      the tip the change lands on (zero words lost).

## 9. The lane's gates

- [x] 9.1 `openspec validate fix-narrow-tier-overflow --strict`;
      `bash scripts/check-vocabulary.sh` (the word count zero).
- [x] 9.2 `dev lint` ONCE, at the end; the lane's servers stopped by
      their recorded pids, the exe and the cwd read.

## 10. Reviews and landing (the master)

- [x] 10.1 The code review (GLM-5.4, by mutation: every named mutant red
      at its pin) and the UI review (GLM-5.3) in parallel on one commit
      (A10); one fix round to the same implementer (A7).
- [x] 10.2 The landing by strict pathspec (Z1 to Z10), then the
      committed-tree check: the focused cells of every touched file, the
      web gates (`token-lint.sh`, `glyphLaw.spec.ts`,
      `designSystemLaw.spec.ts`, `reportTypeFloor.spec.ts`), the battery
      in the train's quiet window (A17).
- [x] 10.3 The returned items (design 8) ledgered with their measures:
      the phone tier's own milestones rows and the run link (a
      TorListRow budget ruling), the registry chip's coarse hit, a long
      name on touch and under the keyboard's cursor, the 11 px id, the
      danger family's doubled wash, the gate's margin.
