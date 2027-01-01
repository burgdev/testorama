# Proposal: add-pr-workflow

## Why

THE OWNER's order of 2027-01-01, 09:45, verbatim:

> Yes, do the runner optimization. Make sure to finish alpha 8, then change to a proper PR workflow. You are still in charge of assigning and merge PRs. Still bundle smaller features and bugfixes into one PR. Each PR gets a worktree, worktree setup needs to be fast. A bugfix PR is max 1h, features 1-3h ..

THE OWNER's ruling of 2026-12-25, 14:40, verbatim, "Use the opus
defaults.", which took the second of the fourteen recommended decisions
(the master's record of it):

> THE PR FLOW: switch AFTER alpha.8; draft pull requests before the switch (CI results during review); AUTO-MERGE on two green checks (`ci`, and `lane-review` set by the orchestrator: it proves a review was recorded, not that a person agreed: the owner knows); the admin settings list at the switch.

Alpha.8 is released and the runner optimization has landed, so the
order is due.

Today a change lands straight on `main` and learns 36 to 50 minutes
later whether the tree holds. A red then stops everything behind it:
by the ledger, `main` went red and was cured ten times between Dec 25
and Jan 1. A pull request finds most of those reds while the reviewers
read, and stops only itself.

## What Changes

- **One change, one pull request, one worktree.** The master assigns a
  lane, `just lane-new` makes its workspace, and a draft pull request
  opens at the change's first commit. Small fixes and features of one
  class share one pull request (A16).
- **A time box.** A bugfix lane runs at most 1 hour, a feature lane 1 to
  3 hours. At the end of its box a lane hands back what it has, and the
  next lane resumes in the same workspace.
- **Focused checks on the pull request**, aimed at 15 minutes: the plan
  job reads the diff and starts only the legs it needs. Journeys run on a
  pull request for the first time: the files it touches or names.
- **The full battery on `main`, once per train.** The sixteen journey
  shards and the touch-floors rule stay as they are.
- **The master merges.** It sets `lane-review` on the reviewed commit and
  arms the merge; GitHub squashes once `ci`, the security gates and
  `lane-review` are green.
- **The setup stays fast and gives more**: at most 30 seconds, and the
  workspace starts with the base's built binary, the devtool, the type
  check's seed and a fresh journey world.
- **The ledger rides the pull request**, one file per pull request under
  `openspec/ledger/`.
- **The words follow**: AGENTS.md, five lane skills, `DEVELOPMENT.md` and
  the test strategy page.

## Capabilities

### New Capabilities

- `pull-request-flow`: the life of a pull request, the time box, the
  focused checks, `lane-review` and the merge, the ledger entry.

### Modified Capabilities

- `ci-release`: what CI runs on a pull request and on `main`, the
  coverage profile's place, the last gate, the lane throughput budget.
- `lane-workspaces`: the setup's bound, the base build, the time box,
  the release after a squash.
- `journey-battery`: who remakes the journey world's snapshot; the touch
  floors' rule is `main`'s, and a pull request runs the cells it names.

## Impact

- CI: `ci.yaml`, `security.yml`, the plan's scripts and their pins.
- Tooling: `scripts/lane-workspace.sh`, two new scripts, the justfile,
  `dev lane`.
- Words: AGENTS.md, the lane skills, `DEVELOPMENT.md`, the test strategy.
- No product code, route, migration or screen.
- GitHub settings on `main`, by the owner (design, section 7).

## Questions for the owner

None of these blocks lots 1 and 2. Q1 and Q2 are needed at the switch.

- **Q1. Who applies the GitHub settings?** They are listed in the design,
  section 7. Either you apply them, or you allow the master to.
  Recommended: allow the master, once, after the pilot has merged, with
  the corrected list, each setting read back into the ledger.
- **Q2. May lanes keep a shell token with admin rights?** A Claude lane's
  shell holds the token of the account `TBxy` (a user, admin), not the
  bot's. It could set a status or merge. The rules forbid it, but nothing
  stops it. Recommended: give lanes a read-only token. It is a guard
  against mistakes, not a wall: all lanes run as one user on one box.
- **Q3. What does the 1 hour cover?** The spec reads it as one lane's
  work, up to its handoff. On top come, by the spec's own limits: 1 hour
  for a spec lane on the full road, 30 minutes for a fix round, and one
  second box when the master grants it (never a third). Review, checks and
  merge are outside it, and each pull request reports its whole time.
  Recommended: accept these for ten pull requests, then decide on the
  numbers.
- **Q4. Does the small class (A20) become permanent?** Its trial is yours
  to close. Recommended: yes, with one condition: the spec is logged
  before the first code edit. The ledger names two lanes in two days that
  coded first.
- **Q5. A larger GitHub plan?** The free plan runs 20 jobs at once, and
  one battery on `main` takes all of them. A pull request pushed during a
  battery waits. Recommended: measure for a week first. The free relief to
  try first is `max-parallel` on `main`'s journey matrix, which leaves
  runners for pull requests.
- **Q6. Does a Dependabot pull request owe a review?** Hard rule 2
  says "every change, no exceptions", and `lane-review` means "every owed
  review approved", so until you answer each one owes a review.
  Recommended: patch and minor updates merge on
  green checks by the master's reading; a major update, or one that
  changes code, gets a review.
