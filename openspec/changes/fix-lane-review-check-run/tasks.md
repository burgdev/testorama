# Tasks: fix-lane-review-check-run

Rulings (R), cells (C), mutants (M) and exact words (W) are in `design.md`. One lot, one lane, a box
of 60 minutes. The implementer never commits and never calls GitHub: every cell runs on the stand-in
`gh`.

## 1. The tool

- [ ] 1.1 The stand-in `gh` keeps check runs (name, head, status, conclusion, App, id, output) and the
      required checks' sources; its statuses go (R6).
- [ ] 1.2 C1 to C5 written and seen red on their own assertions; then `approve` (R1, R2).
- [ ] 1.3 C6 and C7 red; then `merge` (R3, R4).
- [ ] 1.4 C8 red; then the name check (R5).
- [ ] 1.5 C9 red; then the pin on the calls (R6). No test function is added or renamed: the readers'
      list of `scripts/pr-plan.sh` names them.
- [ ] 1.6 M1 to M16, and the standing M21 to M24, M31 to M34 and M36, each red, each log kept.

## 2. The words

- [ ] 2.1 W1 to W3 in AGENTS.md, W4 and W5 in the `lane-master` skill, word for word.
- [ ] 2.2 W6 in `DEVELOPMENT.md`; W7 in the justfile's and `delegates.go`'s comments and in the
      script's own header.

## 3. The gates

- [ ] 3.1 The focused run of `cmd/devtool` (the `LanePR` tests, `TestOnlyLanePRMergesOrSetsAStatus`,
      the recipe and `delegates` tests, the release checklist's), `dev build`, the vocabulary gate.
- [ ] 3.2 `openspec validate fix-lane-review-check-run --strict`; `dev lint` once, at the end.
- [ ] 3.3 The code review (Opus: it is the merge gate). No UI review: no screen moves.

## 4. The master's, on the pull request

- [ ] 4.1 C10, the proof on GitHub, run from this branch's own script before the merge.
- [ ] 4.2 The merge, by hand; the change archived by its last commit.
- [ ] 4.3 The App's permission and the settings asked of the owner, in section 3's order; after the first armed merge, GitHub read back: auto-merge
      is set and the pull request is still open.
