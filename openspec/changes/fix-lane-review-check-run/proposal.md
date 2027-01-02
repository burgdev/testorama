# Proposal: fix-lane-review-check-run

## Why

THE OWNER, 2027-01-02, 10:48, verbatim (the master's record of it):

> Finish all what is open, use opus advisor if it needs a decision

The open decision was the review mark. `lane-review` is a commit status today, and the bot's App may
only read statuses: GitHub answers `lane-pr approve` with 403. So no pull request has ever carried the
mark, #83 to #85 were merged by hand, and the settings that protect `main` cannot be switched on.

The advisor's ruling (D2), verbatim:

> `lane-review`: none of (a), (b) or (c); use a check run

The App may write check runs. The master proved it: as the App (slug `tbxy-agent`) it created the
check run `lane-review-probe` on `bbd86d21`. A check run is also the stronger mark, because a user's
token can set a status but cannot create a check run.

The same record names four weak points of #83 to #85 that belong to this tool or to the words around
it, and two rulings that AGENTS.md must carry. They ride along (A16).

| Item | What goes wrong today | Source in the advisor's record |
|---|---|---|
| 1 | `approve` cannot set the mark: 403 | D2 |
| 2 | #84 merged a UI fix that no code review had read: `approve` takes one commit for all reviews | Risks, 1 |
| 3 | `merge` would accept the mark from anybody who can write it | D2, D3 |
| 4 | `lane-pr` refuses `dependabot/...` and `docs/screenshots-refresh` | Risks, 3 |
| 5 | A file left out of a commit is caught only by memory | Risks, 4 |
| 6 | The small class is still "a trial"; Dependabot's review rule is unanswered | D4 (Q4, Q6) |

## What changes

- **`approve` creates a check run** named `lane-review` on the pull request's head.
- **One commit for each owed review.** The code review's commit is always named. The UI review's is
  named too, or the reason why none is owed. A review that did not read the head's code refuses.
- **`merge` accepts only the App's own mark**, the newest one on the head, and only when `main`
  requires the mark from that App.
- **Branch names with slashes are accepted** by `approve`, `merge` and `disarm`. Every pull request,
  Dependabot's included, merges through `lane-pr`.
- **The commit status goes**, from the script and from its tests.
- **Five law texts** move in AGENTS.md and the `lane-master` skill, and the handbook follows.

## Impact

- Specs: `pull-request-flow` (one MODIFIED, three ADDED).
- Seven files, one lot (`design.md`, section 4). No product code, route, migration or screen.
- `approve` has a new form, and the old form is refused. The master is its only caller.
- **After the merge the owner grants the App `statuses: write` and applies the settings on `main`**, once (`design.md`, section 3). Until
  then `merge` refuses and the master merges by hand, this change's own pull request included.

## Not in this change

- Lanes' tokens (`add-pr-workflow`, Q2): still the owner's.
- The bypass for the release commit: to settle before the next release (the advisor's D3).
- The other advisor items on the tooling: `plan` listing each line's cells, comments posted from a
  file, the armed merge read back by the tool.
