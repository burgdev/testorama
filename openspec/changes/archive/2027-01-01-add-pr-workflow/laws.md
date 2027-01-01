# The laws' text (lot 3 applies it word for word)

Numbers stay, so every reference to a law still resolves. A law not
named here keeps its text.

## 1. AGENTS.md, the lane laws

**A1**, its last parenthesis reads:

> (they work in the Paseo worktree workspace that `just lane-new` made
> for the change; the master's worktree is read-only for them by rule;
> in either, the agent-wide instruction to commit and push the lane's
> branch does not apply: the master commits, pushes, opens the pull
> request and merges it; and the master alone makes workspaces, through
> `just lane-new`)

**A2**, "wakes on a lane's finish" becomes:

> wakes on a lane's finish, on the end of a pull request's checks and on
> the end of `main`'s battery

**A7** is replaced:

> - **A7 The state is parked, not the agent**: a change's workspace lives
>   until its pull request merges. An implementer that still runs takes
>   its own fix round. An idle one may be archived (the owner,
>   2026-12-25: "On everyheart beat archive not used subagents. They use
>   memory otherwise"), and a fresh lane resumes in the same workspace
>   from `_work/HANDOFF.md`. The cap of six counts running subagents.

**A8**, "which the master applies at the landing and names in the
commit" becomes:

> which the master applies on the pull request's branch and names in the
> commit, before it sets `lane-review`

**A9**, its sentences from "Whole suites" to "the independent run"
become:

> The pull request's `ci` is the independent run. Whole suites run on
> `main`'s battery.

**A13**, "one landing" becomes "one pull request".

**A14** is replaced:

> - **A14 At most four open pull requests**, drafts included;
>   Dependabot's do not count. A slot freed by a merge goes to an open
>   pull request's next step before a new one opens.

**A15** is replaced:

> - **A15 Merge trains**: ready pull requests merge one after another,
>   and none waits to fill a train. Each merge starts `main`'s battery
>   and cancels the one before it. A train is what merged up to a
>   battery that completed.

**A17** is replaced:

> - **A17 One battery per train**: a pull request runs the checks its
>   diff selects; the full battery (every journey shard, the e2e suite,
>   the slow server families) runs on `main`, once per train. A red
>   `main` stops every merge but its cure, and the cure is a pull request
>   too. After three merges without a completed green battery the next
>   merge waits for one. A release and the demo read the green battery of
>   the exact commit they take.

**A20**, the text from "THE TRIAL" to the end goes, if the owner answers
Q4 with yes, and this sentence takes its place. Until then it stays.

> The lane logs its spec before its first code edit.

This sentence is added in either case:

> The time box (A22) does not make a change small: a one-hour fix that
> touches a migration, a permission or a route takes the full road.

**A21 to A24** are added:

> - **A21 One change, one pull request, one worktree**: the branch is the
>   change's name (`<change>-lot<n>` for a lot). The draft opens at the
>   first commit: the spec on the full road, the handoff for a small
>   change. The title is the changelog line, in plain words. The body
>   holds the owner's request verbatim, what changed, the evidence, the
>   review verdicts and what was queued. One `type:` label, its `domain:`
>   labels, or `INTERNAL`. Smaller fixes and features of one class share
>   one pull request (A16).
> - **A22 The time box** (the owner, 2027-01-01: "A bugfix PR is max 1h,
>   features 1-3h"): the brief names the box, `_work/lane.json` holds its
>   end, and it runs from the lane's start to its handoff. Ten minutes
>   before the end the lane starts nothing new. At the end it hands back,
>   finished or not: `_work/HANDOFF.md` names what is done, what is left,
>   every red and the next command. The master then ships the finished
>   items and returns the rest to the queue.
> - **A23 The master merges**: it sets `lane-review` on the pull request's
>   head, which may differ from the commit the reviewers approved only
>   under `openspec/`, in a named verbatim fold and by a merge of `main`
>   without a conflict, then arms the merge (`just lane-pr approve`,
>   `just lane-pr merge`); GitHub squashes when `ci`, the security gates
>   and `lane-review` are green. When `main` turns red it disarms every
>   armed merge but the cure's (`just lane-pr disarm`). No lane sets
>   `lane-review`, merges or arms a merge.
> - **A24 The ledger rides the pull request**: one file,
>   `openspec/ledger/<date>-<change>.md`, ten lines (A12), with its queue
>   lines. `openspec/FOLLOWUPS.md` stays readable and takes no new entry.
>   A line that belongs to no pull request goes into the next one's
>   entry; one that a release needs first gets a pull request of its own.

**A22** gains these sentences only if the owner accepts the limits of Q3.
Until then they are no law:

> A spec lane has 1 hour and a fix round 30 minutes. The master may grant
> one second box and says so in the ledger entry; there is never a third.

## 2. AGENTS.md, the hard rules

**Hard rule 2** is replaced:

> 2. **THE PIPELINE LAW**: spec, review, implement, pull request, checks
>    and review together, fix, merge, check `main`. Every change, no
>    exceptions: the spec exists and is reviewed (opus) BEFORE
>    implementation (a SMALL change, A20, has its spec and its code
>    reviewed in one record after the implementation); a fresh-context
>    code review after (GLM for routine changes, sonnet for product code,
>    opus for specs, UI and security: the owner's ruling of 2026-12-03);
>    UX work additionally gets the opus UI review; fix-first verdicts get
>    a fix round; implementers never commit, push or merge: the master
>    commits by strict pathspec to the change's branch and merges its
>    pull request. Skipping a review step is a violation, not an
>    optimization.

**Hard rule 5** gains one sentence:

> The spec is archived by the last commit of the change's last pull
> request.

## 3. The lane skills

| File | Today's words | The new words |
| --- | --- | --- |
| `lane-worker`, "IN A WORKSPACE YOU NEVER COMMIT" | "does not apply: the master lands." | "does not apply: the master commits, pushes and merges. You never push, never open, label or merge a pull request, and never set `lane-review`." |
| `lane-worker`, "Your workspace" | "There is no `./devtool` yet: `just dev-build` once." | "`./devtool`, `bin/testorama` and the web bundle of your base are there when the setup's line says so; else `just dev-build` and `dev web bundle` once. Your cells run red at the base on that binary." |
| `lane-worker`, "Never commit." | "You are PARKED, not archived, until your change lands: expect your own fix round (A7)." | "YOUR BOX: `_work/lane.json` holds its end (A22). Read the clock before each task; ten minutes before the end start nothing new; at the end write `_work/HANDOFF.md` and stop, finished or not. An honest partial handoff is a good result. Your tree stays for the fix round (A7)." |
| `lane-worker`, "The handoff report" | (added) | "Name the journey files that prove the change in the change's `pr-checks.txt`: the pull request runs those and the ones you touched." |
| `lane-worker`, "FAST checks during work" | "Full suites run ONCE, post-final-review, on the committed tree (the master's catchup)" | "Full suites run on `main`'s battery (A17)" |
| `lane-master`, step 2 | (added) | "The spec is the branch's first commit, and it opens the draft pull request (`just lane-pr open`). `_work/pr.md` holds a `Title:` line, a `Labels:` line, an empty line and the body, the owner's request verbatim under a heading that says `owner's request`." |
| `lane-master`, step 3 | "`just lane-new <change> [<base>]`" | "`just lane-new <change> origin/main <box>` (minutes: 60 for a fix, 60 to 180 for a feature)" |
| `lane-master`, step 3 | "The lander checks the merged tree from the implementer's caches [...] and CI's web job keeps its check." | "The pull request's `web` job is the second check." |
| `lane-master`, steps 5 to 7 | the whole text of Land, Catchup and Archive | section 4 below |
| `lane-master`, "One check per train (A17)" | the whole item | "**One battery per train (A17)**: the pull request's checks are focused; `main`'s battery is the full one. Read it before you merge anything else on a red." |
| `lane-master`, "The board rhythm" | "landings ready in one quiet window ship as a train (A15)" | "ready pull requests merge one after another (A15); every beat reads the open pull requests, their checks and the boxes that ended" |
| `lane-master`, "The board rhythm" | "an implementer is PARKED until its change lands and gets its own fix round (A7); archived on landing" | "a change's workspace is parked until its pull request merges (A7)" |
| `lane-master`, "The board rhythm" | "At most four changes in flight" | "At most four open pull requests" |
| `lane-master`, "The board rhythm" | "the heavy whole-package runs and the battery are the master's quiet-window job (step 6)" | "the heavy whole-package runs on the box are the master's quiet-window job; the battery is `main`'s" |
| `lane-code-reviewer` | "THE INDEPENDENT RUN IS THE LANDER's; whole suites and the cold-cache lint run once, at the master's quiet-window committed-tree check." | "THE INDEPENDENT RUN IS THE PULL REQUEST's `ci`: read its result on the commit you review, and name the commit in your verdict. Whole suites run on `main`'s battery." |
| `lane-code-reviewer` | "the master applies it at landing" | "the master applies it on the branch" |
| `lane-code-reviewer` | (added) | "Read the change's `pr-checks.txt`: a screen or a state the change moves with no journey file named is a finding." |
| `lane-spec-reviewer`, "The verdict" | (added) | "The verdict names the commit you read." |
| `lane-ui-reviewer`, "The verdict" | (added) | "The verdict names the commit you read." |

The "THE WEB GATES AT EVERY LANDING" paragraphs of `lane-worker`,
`lane-master` and `lane-code-reviewer` become one sentence in each. In
`lane-worker`: "The token lint and the law specs run in the pull
request's `web` job; run them yourself before the handoff when you
touched `web/`." In `lane-master`: "The token lint and the law specs run
in the pull request's `web` job; the implementer runs them before its
handoff when it touched `web/`." In `lane-code-reviewer`: "The token
lint and the law specs run in the pull request's `web` job: read its
result there, and run neither (A9)." The release checklist section stays
as it is, since a devtool pin reads it.

## 4. `lane-master`, steps 5 to 7

> 5. **Open and check**: at the handoff read the zone (`git diff
>    --name-only` against the brief's list), run the cheap gates, commit
>    by STRICT PATHSPEC in the change's workspace, push, and mark the
>    pull request ready. Dispatch the reviews on that commit at once: CI
>    and the reviewers run together. One fix round answers both.
> 6. **Merge**: when the reviews approve and `ci` and the security gates
>    are green, apply the
>    verbatim folds (A8), archive the spec on the branch
>    (`openspec-archive-change`), add the ledger entry (A24), push, then
>    `just lane-pr approve <change> <reviewed commit>` (a verbatim fold
>    outside `openspec/` is named: `--folds <path>...`) and `just lane-pr
>    merge <change>`. A branch behind `main` merges as it is, unless
>    GitHub reports a conflict or a file of it changed on `main` since
>    its last green `ci`: then merge `main` into it and let `ci` run
>    again; files resolved by hand owe a re-check before `approve`. A lot that is not the change's last leaves the spec open.
> 7. **After the merge**: copy out of `_work/` the evidence the pull
>    request names; `archive_workspace(<id>)` (it refuses on an
>    uncommitted file: read the warning, never force); `just lane-release
>    <change>`; start `just lane-seeds` in the base workspace. The base
>    workspace is made once, with `just lane-new lane-base`. Read
>    `main`'s battery when it ends. The demo stays stopped until the
>    owner asks for it.
