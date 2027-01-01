# Tasks: add-pr-workflow

Rulings (R) and mutants (M) are in `design.md`; the laws' exact text is in
`laws.md`. Each pin is written first and seen red. Lots 1 and 2 share no
file and may run at once; lot 3 waits for both. Each lot is a feature box
of 1 to 3 hours. The implementer never commits.

## 0. The start of each lot

- [ ] 0.1 The lane names its base on `main` and reads what moved there in
      the lot's files.
- [ ] 0.2 The file count is taken again. A file outside the lot's list
      stops the lot and goes to the master.

## 1. Lot 1: the CI shape

- [ ] 1.1 The plan's selection (R6), red first on each row of the table;
      M1 to M5, M25, M26 and M35.
- [ ] 1.2 The pull request's journeys (R7): the touched and the named
      files, the title filter, the three reds; M6 to M8, M27 to M30
      and M38.
- [ ] 1.3 The sweep shards take the plan's package list; a shard left
      empty is not started, and the docker guard reads the same list.
- [ ] 1.4 `ci` requires every selected leg; M9 and M10. `main` and a
      manual run as today; M11.
- [ ] 1.5 `openspec/` in the light set (R10); M12, M13 and M37.
- [ ] 1.6 Coverage on the full runs (R9).
- [ ] 1.7 `ci.yaml` and `security.yml` drop the `pull_request`
      `paths-ignore`; M14. The comments of the workflows follow.
- [ ] 1.8 The gates: the whole `cmd/devtool` package, actionlint, `dev
      lint` once.
- [ ] 1.9 The proof: the lot's own pull request, its run by job and
      minute, and a later push that touches `openspec/` alone.

## 2. Lot 2: the tooling

- [ ] 2.1 The base build's `make` and `apply` (R18), and the step in
      `provision`; M15.
- [ ] 2.2 `just lane-seeds` (R19).
- [ ] 2.3 The time box in `new` and `just lane-box` (R4); M16 and M17.
- [ ] 2.4 The 30 s line (R17); M18.
- [ ] 2.5 The release after a squash (R20); M19 and M20.
- [ ] 2.6 `scripts/lane-pr.sh` with `open`, `approve`, `merge`
      and `disarm` (section 3); M21 to M24, M31 to M34 and M36.
- [ ] 2.7 `dev lane` and the justfile carry the new verbs; the gates as
      1.8.
- [ ] 2.8 The bot's rights are probed by the master, by the bot's app: a
      commit status set and read, and the app's `statuses: write` named;
      before task 4.3.
- [ ] 2.9 The proof: the pilot's time before; after, three real `just
      lane-new` runs by the master, as section 11 says.

## 3. Lot 3: the words

- [ ] 3.1 AGENTS.md as `laws.md` sections 1 and 2 have it.
- [ ] 3.2 The five skills as sections 3 and 4 have it. The release
      checklist's pin stays green.
- [ ] 3.3 `DEVELOPMENT.md`: the battery's CI row, the lane workspaces'
      flow and landing, the labels.
- [ ] 3.4 The test strategy page: the tiers' CI lines, and the sentence
      that says no pull request is open by the owner's choice.
- [ ] 3.5 `openspec/FOLLOWUPS.md` gets its closing line;
      `openspec/ledger/README.md` says what an entry holds.
- [ ] 3.6 No docs build in the lane: `main`'s docs workflow and
      `ci-checks` are the check.

## 4. The switch (the master and the owner)

- [ ] 4.1 The owner's answers to Q1 and Q2; Q3's answer decides A22's
      limits and the last sentence of `pull-request-flow`'s time box, Q4's answer A20's last sentences.
- [ ] 4.2 The pilot, `fix-touch-rest` lot 2, merged by hand with the
      settings off; its time by step.
- [ ] 4.3 The settings of section 7 applied and read back.
- [ ] 4.4 The next pull request merges by itself on the three required checks.
- [ ] 4.5 After ten pull requests the master reports to the owner: the
      time of each, the wait for runners, the reds on `main`.

## 5. The gates of each lot

- [ ] 5.1 `openspec validate add-pr-workflow --strict`, the vocabulary,
      `dev typos`.
- [ ] 5.2 The code review (opus: the process and the CI gate). No UI
      review: nothing under `web/` moves.
- [ ] 5.3 At the last lot: the deltas applied, the change archived.
