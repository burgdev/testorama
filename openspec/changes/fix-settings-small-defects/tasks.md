# Tasks: fix-settings-small-defects

Rulings (R), cells (C) and mutants (M) are in `design.md`. Each cell is written first and seen red
at the lot's base (C3 by its ink alone; C8 and C10 are new), then the code. Lot 3 may run beside
lot 1; lot 2 waits for lot 1. The change stays open, its deltas unapplied, until the last lot
lands. The implementer never commits. `dev lint` and `dev web types` once, at the end of each lot.

## 0. The start of each lot

- [x] 0.1 The lane names its base on `main` and reads what moved there in the lot's files; it asks
      the master who holds `base.css` and `STYLEGUIDE.md`.
- [x] 0.2 The lot's figures are read again at the base. One that differs from the design by more
      than 0.1 in a ratio or 2 px in a width goes to the master before any code.
- [x] 0.3 The before side of the evidence pair, its sums and commit in its log.
- [x] 0.4 The file count is taken again. More than ten stops the lot and goes to the master.

## 1. Lot 1: the inks (items 1, 3, 6)

- [x] 1.1 `settings-defects.e2e.ts` with its own stage and its `@pair` cells; C1, C2, C4 and C5 red,
      C3 red by its ink.
- [x] 1.2 `base.css`: the shared off row (R1, R2); the four tables wear it and lose their opacity.
- [x] 1.3 Label kinds: the hidden kind's two inks and the name's hover (R1, R3); the draft chip (R11).
- [x] 1.4 `FilterGroupsEditor`: the chip's remove (R8).
- [x] 1.5 `ConsequenceStrip`: the opaque ground (R7), read on a defect page too.
- [x] 1.6 `STYLEGUIDE.md`: an off row is quiet by its ink, never by opacity.
- [x] 1.7 M1 to M7.

## 2. Lot 2: the room (items 2, 5)

- [ ] 2.1 C6, C7 and C9 red. Read on the page before any code: J1 and J2 with touch on the four
      tables' rows at 1024 and 1180, at rest and with the confirm strip open; the bands of Defaults'
      segments with touch at 916, 1023 and 1096; the four tables at 1024 with the rail closed; the
      global Requirement sources at 1024 with touch. A project's Milestone sources is read at 641 and
      744 with touch (511 px of room at 641 against 518 needed); if it is cut, it comes back as a
      finding with its numbers, never a silent widening of R4.
- [ ] 2.2 `base.css`: the third block, under the container's name (R4, R6); C8.
- [ ] 2.3 The four hosts name their container (Milestone sources in the project scope alone); the tier rules of `MyTokens` and
      `LabelKindRegistry` repeat inside it.
- [ ] 2.4 `MyTokens`: the dates wrap between each other, with a gap (R5).
- [ ] 2.5 `DefaultsSection`: the row follows its section's room (R10), its head comment too.
- [ ] 2.6 K14 at 1024 re-pinned as the design says; `touch-floors-settings.e2e.ts` whole.
- [ ] 2.7 `STYLEGUIDE.md`, "A settings table that does not fit becomes rows": the four tables and
      their room.
- [ ] 2.8 M8 to M13 and M16. The handoff asks the master for the fold in "The coarse-pointer floor reaches
      the named sites".

## 3. Lot 3: the expiry (item 4)

- [ ] 3.1 C10 and C11 written; C11 red.
- [ ] 3.2 `relTimeUntil` in `lib/format.ts`; `MySessions` reads it under Expires (R9).
      `MySessions` binds the strip's `:verb-testid` (the page held the template string as its test
      id).
- [ ] 3.3 M14, M15, M17.

## 4. The gates of each lot

- [ ] 4.1 The token lint; `designSystemLaw`, `glyphLaw`, `reportTypeFloor`, `statusContrast` and
      `touchFloors`; the unit specs that mount the lot's components.
- [ ] 4.2 The lot's journey file; `settings-sections.e2e.ts` whole for lots 1 and 2.
- [ ] 4.3 The after side of the evidence; what is equal by its sum is named.
- [ ] 4.4 The code review and the full UI review on the same commit.
- [ ] 4.5 At the last lot: the deltas applied, the change archived.

## Lot 1's note (2026-12-30, the implementer; the change stays open)

Lot 1 was implemented on `main` `21994cb3` (the spec's `05ae312c` is in it; merged clean:
no file of the lot moved there but `STYLEGUIDE.md`, elsewhere in it). The figures were read
again at the base with the design's own tool and equal the design's, ratio by ratio and axe
node by axe node (`~/.tmp-ci/settings-small-impl-lot1-logs/base/ink-before.log`). The file
count is ten (task 0.4). C1 to C5 are red at the base (C3 by its ink alone: its ratios pass;
C5 in light alone: its dark chip already read 7.84) and green at the tip; M1 to M7 are red in
their cells, each restored by sum. The pair: 40 shots a side, one recipe, one database, at
1440 and 390, light and dark, under the clone's `_work/shots/fix-settings-small-defects/lot1/`
with a manifest a side; every shot differs by its inks and nothing else moves. Where the spec
was silent: the marker `tor-row-off` sits on the row, beside the class its table reads (the
shared rule reads the cells' markers alone: Milestone sources' order number is muted by its
own `.ord` rule, as R2 names it); the strip
"in a dialog" of the Evidence is the detector editor's delete ask, the one strip that stands
in a dialog. Reported, not fixed: the detector editor's code tokens (its CodeMirror lines)
read under 4.5:1 by axe in light (seven nodes, before and after alike).
