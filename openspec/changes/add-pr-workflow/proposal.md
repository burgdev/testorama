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
  arms the merge; GitHub squashes once `ci` is green too.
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
- `journey-battery`: who remakes the journey world's snapshot.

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
  Recommended: allow the master, once, with the list as written.
- **Q2. May lanes keep a shell token with admin rights?** The token a
  lane's shell holds today could set `lane-review` or merge. The rules
  forbid it, but nothing stops it. Recommended: give lanes a read-only
  token.
- **Q3. Does the 1 hour cover the lane's work, or the whole pull request
  up to its merge?** The spec reads it as the lane's work, up to its
  handoff. Review, checks and merge come on top, and each pull request
  reports its whole time. Recommended: keep that, and look at the numbers
  after ten pull requests.
- **Q4. Does the small class (A20) become permanent?** Its trial is yours
  to close. Recommended: yes.
- **Q5. A larger GitHub plan?** The free plan runs 20 jobs at once, and
  one battery on `main` takes all of them. A pull request pushed during a
  battery waits. Recommended: measure for a week first.
