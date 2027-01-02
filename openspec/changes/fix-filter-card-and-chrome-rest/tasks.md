# Tasks: fix-filter-card-and-chrome-rest

Rulings (R), cells (C) and mutants (M) are in `design.md`. Each cell is written first and seen red at the lot's
base on its own assertion, then the code. The three lots share no file and may run at once. Lot 2 never runs
beside lot 3 of `fix-false-claims-rest`. The change stays open, its deltas unapplied, until the last lot lands.
The implementer never commits. `dev lint` and `dev web types` once, at the end of each lot.

## 0. The start of each lot

- [ ] 0.1 The lane names its base on `main` and reads what moved there in the lot's files.
- [ ] 0.2 The lot's figures are read again at the base. One that differs in kind, or by more than 2 px, goes to
      the master before any code.
- [ ] 0.3 The before side of the evidence, its sums and commit in its log.
- [ ] 0.4 The file count is taken again. A file outside the lot's list stops the lot and goes to the master.

## 1. Lot 1: the filter's card, the name, the comment (items 1, 2, 3)

- [ ] 1.1 C1 to C5 red, C6 green; the card follows its condition (R1), reads it again (R2), closes without it (R3).
- [ ] 1.2 The local renamed (R5); the comment folded (R6).
- [ ] 1.3 M1 to M6. `filter-field.e2e.ts` and the three `torFilter` unit specs whole.

## 2. Lot 2: the dialog's corners, the base menu, the tag menu (items 4, 5, 8)

- [ ] 2.1 C7 red; the last part's corners (R7); the guide's page says it. The comment over the inline ask in
      `ui/TorDialog.vue` ("This panel declares nothing of its own for it") is corrected: the corners are the panel's.
- [ ] 2.2 C8 red, C9 green; the menu's bound (R8) and the inner list's (R9). The 24 variants are a fixture of
      the journey's own.
- [ ] 2.3 C10 red; the sentence said while the menu is open (R14, R15).
- [ ] 2.4 M7 to M15. `compare-base.e2e.ts` whole; the tag menu's cells of `web-performance.e2e.ts`.

## 3. Lot 3: the milestone row, the editor's headings (items 6, 7)

- [x] 3.1 C12 and C14 red, C13 green; the word and the hint on line 2 at 640 and below (R11), the wrap (R12), the
      gap where the two share a line (R13). The two moved pins re-pinned. The comments in
      `MilestonesTable.vue` that describe the narrow lines say what stands on each at 640 and below.
- [x] 3.2 C11 red; both panels at level 2 (R10).
- [x] 3.3 The guide's `TorListRow` page names the phone row of Milestones.
- [x] 3.4 M16 to M20. `milestones.spec.ts` and `ds-milestones-list.e2e.ts` whole; of the floors' sweep the
      milestones views at every width, in both themes and with both rails. At 320 with touch on, the verbs of a
      "manual" row (the chevron, the menu, "N runs") measured once: the chevron and the menu 44 x 44, "N runs"
      44 tall and as wide as its text (34 for "2 runs"), the figures in the handoff.

## 4. The gates of each lot

- [ ] 4.1 The token lint; `designSystemLaw`, `glyphLaw`, `reportTypeFloor`; the unit specs that mount the lot's
      components.
- [ ] 4.2 The lot's journey files; `pr-checks.txt` names them.
- [ ] 4.3 The after side of the evidence; what is equal by its sum is named.
- [ ] 4.4 The code review and the UI review of the lot's form on the same commit.
- [ ] 4.5 At the last lot: the deltas applied, the change archived.
