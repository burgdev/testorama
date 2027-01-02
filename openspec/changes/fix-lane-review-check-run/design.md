# Design: fix-lane-review-check-run

It amends section 3 of the archived design of `add-pr-workflow` ("Who merges"). What is not named here
stays: the bot's identity, the carry-over rule, the red `main`, the cure, the disarm.

## 1. What was read

- **The cause.** `approve` in `scripts/lane-pr.sh` posts to the commit-status route. The App's
  registration has `statuses: read` and `checks: write` (the advisor's D2), so GitHub answers 403.
- **The probe** (the master's): the check run `lane-review-probe`, id 165003794745, on `bbd86d21`,
  created by the App whose slug is `tbxy-agent`. The App's id is 5155956.
- **#84.** The code re-check read `a4101542`. The UI fix `b154452d` then changed two components, and
  only a UI re-check read it. `approve` takes one commit, so the gap was invisible to it.
- **The name check** is one pattern for all four verbs and holds no slash. The branches on `origin`
  that need one: `dependabot/go_modules/...`, `dependabot/npm_and_yarn/web/...`,
  `dependabot/github_actions/...`, `dependabot/docker/docker/...`, `docs/screenshots-refresh`.

**Who could make a green `lane-review`**, once this change and the settings are in place:

| Who | Can they? | What stops it |
|---|---|---|
| a user's token, by a commit status | it can set one | the required check names the App as its source |
| a user's token, by a check run | no | GitHub lets Apps alone create check runs |
| a workflow job named `lane-review` in a pull request | it makes a green check run | its App is GitHub Actions: R3 and R4 both refuse it |
| whoever holds the bot's token | yes | nothing: it is the master's identity |
| an admin | can switch the settings off | nothing here (`add-pr-workflow`, Q2) |

## 2. Rulings

### R1. The mark is a check run on the head (item 1)

`approve` creates one check run on the pull request's head: named `lane-review`, completed, its
conclusion `success`. Its title names the commit each review read and the pull request:

> code read at `1a2b3c4d5e6f`, UI read at `2b3c4d5e6f7a`, pull request #86

Where no UI review is owed the title says `no UI review owed`. Its summary holds the full commit ids,
the reason when no UI review is owed, and each fold named by `--folds`. So anybody who opens the check
on GitHub can hold it against the verdicts posted on the pull request.

*Why a success alone:* a head that is not approved has no mark, and that already blocks it. A later
push starts without one, as with a status.

A failed call ends non-zero, says that nothing was set, and prints no success line.

### R2. One commit for each owed review (item 2)

```
approve <change> <reviewed commit> (--ui <commit> | --no-ui "<why>") [--folds <path>...]
```

- `<reviewed commit>` is the commit the **code review** read. Every change owes one (A10). For a
  Dependabot pull request that owes none beyond the master's reading (W3), it is the commit the master
  read.
- `--ui` is the commit the **UI review** read, in its full or its cheap form (A18). One review that
  read both, as for a small change, is named twice.
- `--no-ui` says why A18 owes no UI review. The reason is required and lands in the check's summary.
- Neither, or both: refused. The refusal names both flags.
- Each commit is a commit id. A ref's name is refused, for `--ui` as for the code review: it would
  resolve to a head nobody read.

**Each commit named is held to today's carry-over rule on its own**: the head, `openspec/` left out, is
what that review read, or that with `main` merged in without a conflict; a named verbatim fold is
excepted, for both reviews. A review that fails it is a missing review: the refusal names the review,
its commit and the files, and nothing is set. When both fail, both are named at once.

*Why the script asks and does not decide:* A18 cannot be read off a diff. A change under `internal/`
can move a cell, and a change under `web/src` can move no pixel. An answer that must be given, and that
stands on the pull request in words, is what a tool can hold.

*Its limit:* the script proves that the named commits cover the head. It does not prove that a review
took place: that is the verdict's comment on the pull request.

*Its price:* a commit that changes only a test after the UI review reds the UI answer as well. The
reviewer's one-line re-check, naming the new commit, answers it.

### R3. `merge` accepts the App's newest mark alone (item 3)

`merge` reads the check runs named `lane-review` on the exact head it will arm, and takes the newest.
It goes on only when that one is completed, its conclusion is `success` and its App's slug is
`tbxy-agent`. Otherwise it arms nothing and says which it met: no mark, a mark that is not a success,
or a mark by another App, whose slug it names. An answer it cannot read is a refusal.

The newest is the one with the highest id, whatever the order of GitHub's answer: a check run carries no
creation time, and its `started_at` is not one (a queued job's moves when it starts). A foreign mark that is newer
than the App's refuses, although the App's own is still there: somebody wrote it, and the master should
look. The cure is a new `approve`. A foreign mark that is older changes nothing.

### R4. `merge` reads the required check's source (item 3)

`merge` refuses today unless `main` requires all three checks by name. For `lane-review` it also
refuses unless a rule that requires it names the App 5155956 as the check's source (one is enough: GitHub
applies every rule). A rule with no source is met by a
status that any user's token can set, which would undo this change. The refusal names `lane-review`,
the App and the settings' place in `DEVELOPMENT.md`.

The sources of the other two are in the owner's table (section 3) and are not read: this change makes
`lane-review` alone.

### R5. Every pull request merges through `lane-pr` (item 4)

`approve`, `merge` and `disarm` accept a branch name of several parts separated by slashes. Each part
starts with a letter or a digit and holds letters, digits, dots, underscores and hyphens. Any other
name is refused before GitHub or git is asked: an empty part, a leading hyphen, a space, and above all
a colon or a plus, which `git fetch` would read as an instruction to write a ref.

`open` keeps today's pattern. It opens a change, whose name has no slash; Dependabot and the
screenshots workflow open their own.

*Why not by hand:* once `main` requires the mark, only the App can set it, so a merge by hand needs
`approve` anyway. And `merge` holds what a button does not: a red `main`, and the exact head.

The screenshots pull request owes no review beyond the master's look at its pairs; the commit it read
and a `--no-ui` reason say so. Its workflow runs still wait for the master's approval, as
`DEVELOPMENT.md` says.

Until the settings are on, `merge` refuses, and the master merges by hand after reading all three
checks, as today.

### R6. The commit status goes (item 1)

No line of `scripts/lane-pr.sh` sets or reads a commit status, and the stand-in `gh` of
`cmd/devtool/lane_pr_test.go` no longer keeps any. The pin that no script and no recipe but
`lane-pr.sh` merges or sets a status now covers a call that creates or changes a check run too. Reading
check runs stays free. Setting a commit status is refused everywhere, `lane-pr.sh` included.

`.github/workflows/docs-screenshots.yml` creates a check run of its own, under its own name and as
GitHub Actions. It is a workflow, not a script or a recipe, and the pin does not read workflows.

### R7. The words (items 5 and 6)

Exact texts. A passage not named here stays.

**W1. AGENTS.md, A23**, from "it sets `lane-review`" to "`just lane-pr merge`);" becomes:

> it sets `lane-review`, a check run of the bot's App, on the pull request's head, and names one commit
> for each owed review: the code review's (where the master's reading is enough, the commit the master
> read), and the UI review's or why A18 owes none. The head may
> differ from each of them only under `openspec/`, in a named verbatim fold and by a merge of `main`
> without a conflict. It then arms the merge (`just lane-pr approve`, `just lane-pr merge`);

**W2. AGENTS.md, A20**, from "THE TRIAL" to "is the owner's to rule." becomes:

> THE CLASS IS PERMANENT (the advisor's ruling on the owner's delegation, 2027-01-02), on two
> conditions. The spec is logged before the first code edit: its minute, read from the clock, in a file
> under `_work/logs/`. Ten files means ten, test files counted: an eleventh sends the change to the
> full road, and the master makes no exception.

**W3. AGENTS.md, hard rule 2**, gains at its end:

> A DEPENDABOT PULL REQUEST owes the master's reading alone when it holds only patch and minor updates
> and touches only manifests, lockfiles or pins (the advisor's ruling on the owner's delegation,
> 2027-01-02). It owes a fresh-context review for a major update, a minor one of a 0.x package, any
> code change, or a GitHub Actions bump in a workflow that holds secrets. A grouped update is judged by
> its strictest member: one 0.x module that moves by a minor makes the whole group owe the review. A
> digest re-pin of the same tag counts as a patch.

**W4. The `lane-master` skill, step 5**, gains after its first sentence:

> BEFORE EVERY PUSH (this one, a fix round's, the archive's) compare `git status --short -uall` with the handoff's
> pathspec, plus the folds, the archive and the ledger entry you wrote yourself: before the commit it
> lists exactly those files, after the commit it lists none. A difference either way stops the push: a
> file left out is committed, a file nobody named goes back to the lane.

**W5. The `lane-master` skill, step 6**, from "then `just lane-pr approve" to "`just lane-pr merge
<change>`." becomes:

> then `just lane-pr approve <change> <code review's commit>` with `--ui <UI review's commit>` or
> `--no-ui "<why A18 owes none>"` (a verbatim fold outside `openspec/` is named, last: `--folds
> <path>...`) and `just lane-pr merge <change>`. Dependabot's and the screenshots workflow's pull
> requests take the same two commands under their branch's full name.

**W6. `DEVELOPMENT.md`**, where it describes `just lane-pr`: the first sentence says that the script is
the only caller of GitHub's merge calls and the only creator of the review mark; the `approve` bullet
says R1 and R2; the `merge` bullet says R3 and R4; one sentence says R5; the sentence on merging by hand until the settings are on stays. A new paragraph, "The settings
on `main`", holds section 3's table, its order, and that no release is pushed until its path has its own change. The refusals of `merge` that name the settings point there, and no
longer to an archived design.

**W7. Two comments and a header**: the justfile's note above the lane recipes and the one above
`lane-pr` (the new form of `approve`), the comment of `laneActions` in `cmd/devtool/delegates.go`, and
the usage text of `lane-pr.sh`. Each says "status calls" or shows the old form today.

## 3. The settings on `main`

The owner applies them once, after this change has merged (the advisor's D3). The bot cannot: its App
has no administration permission. The order: the permission, the three checks by name, then their sources.
The mark stays a check run although the App may then set a status: only a check run is out of reach of a
user's token.

| Setting | Value |
|---|---|
| The App's permission, first | commit statuses: read AND WRITE, accepted on the installation. GitHub's rule for a ruleset: an App is a check's source only when it holds `statuses:write`, has recently submitted a check run, and the check is already required by name. The App reads statuses only today |
| Form | a ruleset on `main`: `merge` reads the branch's rules, which an older branch protection does not show |
| Pull request required | yes, 0 approvals |
| Required checks | `ci` and `just security (all gates)` from GitHub Actions (15368); `lane-review` from the App `tbxy-agent` (5155956) |
| Branches up to date before merging | OFF: GitHub's default is on, and a branch behind `main` merges as it is |
| Force push, deletion | blocked |
| Merge | squash only; the message from the pull request's title and body |
| Auto-merge, delete merged branches | on |
| Bypass | none for now |

With no bypass the release commit, which is pushed straight to `main`, is refused, while
the tag in the same `git push` may be accepted and start the release from a commit that is not on `main`.
So no release is pushed once the settings are on until the release path has its own change.

A pull request already open when the settings go on needs one `approve` in the new form. None carries an
old mark, since no status was ever set.

## 4. The lot

One lot, a box of 60 minutes, seven files outside `openspec/`:

| File | Why |
|---|---|
| `scripts/lane-pr.sh` | R1 to R6 |
| `cmd/devtool/lane_pr_test.go` | the cells, the stand-in, the pin |
| `AGENTS.md` | W1 to W3 (the master's grant) |
| `.agents/skills/lane-master/SKILL.md` | W4, W5 (the master's grant) |
| `DEVELOPMENT.md` | W6 |
| `justfile`, `cmd/devtool/delegates.go` | W7: comments alone |

`docs-site/docs/developers/test-strategy.md` does not name the mark, so it stays out.
`cmd/devtool/delegates_test.go` stays too: its rows pin that words pass through, and they still do.

Full road, not the small class: it is the merge gate, a security surface. The code review is Opus. No
UI review: no screen moves.

## 5. Acceptance

Every cell but C10 runs on the stand-in `gh`; no request leaves the box. Each is seen red first on its
own assertion. The cells live inside the standing test functions, whose names the plan's readers' list
holds.

| Cell | What it pins | Mutants |
|---|---|---|
| C1 (R1) | `approve` on a head that moved under `openspec/` since the review creates one completed, successful `lane-review` on the HEAD; the title names both commits and the number | M1 the mark put on the reviewed commit; M2 a commit left out of the title |
| C2 (R2) | neither `--ui` nor `--no-ui`, both, and an empty or blank reason: each refused naming the flags, nothing created | M3 a missing answer read as "none owed" |
| C3 (R2) | #84's shape: the code read at A, product code changed at B, the UI read at B: refused naming the code review, A and the file. The mirror names the UI review. Both read at B: created. `--ui` with the branch's name: refused as no commit id | M4 the code review's commit not checked; M5 the UI review's not checked; M16 a ref's name taken for the UI review's commit |
| C4 (R1, R2) | the summary holds the reason and each fold. The standing carry-over cells (the archive, new code, a fold, a moved path, a clean merge, a rebase, a conflict by hand) hold in the new form | M6 the reason or a fold dropped; the standing M21, M33, M34 |
| C5 (R1) | GitHub refuses the creation: non-zero, no success line | M7 the failure swallowed |
| C6 (R3) | `merge` refuses: no mark; a mark on another commit; the newest not a success, in either order of the answer; the newest by another App, its slug named; an unreadable answer. It arms on the App's newest success, an older foreign mark beside it | M8 the App not read; M9 the first in the answer, or the latest `started_at`, taken for the newest; M10 any success on the head accepted; the standing M23 |
| C7 (R4) | `merge` refuses when `main` requires `lane-review` from no source, and from another App | M11 the source not read |
| C8 (R5) | `approve`, `merge` and `disarm` work on `dependabot/go_modules/gomod-1a2b`. `open` refuses it. A leading slash, a trailing one, an empty part, a part with a leading hyphen, a colon, a plus and a space are refused by every verb, with no call made | M12 a slash refused; M13 a colon accepted; M14 `open` accepts a slash |
| C9 (R6) | the pin matches a call that creates or changes a check run, by REST and by GraphQL, and not one that reads; it finds the script's own three calls (the arm, the disarm, the mark) and no status call in any file | M15 a status call put back into `lane-pr.sh`; the standing M24 |

**C10, the proof on GitHub.** The master runs it, before the merge, from this branch's own script, on
this change's own pull request, while the settings are still off:

1. `approve` ends green, and the check run on the head reads `lane-review`, `success`, `tbxy-agent`.
2. `merge` gets past the mark and refuses because `main` requires nothing. That refusal comes after the
   read of the mark, so it proves R3 on GitHub's real answer. A red `main` would refuse earlier and
   prove nothing: the step then waits for a green one.

What C10 cannot prove is that GitHub itself counts the check run as the required one. The first armed
merge after the settings does: the master reads back that auto-merge is set and that the pull request
merges on its checks.
