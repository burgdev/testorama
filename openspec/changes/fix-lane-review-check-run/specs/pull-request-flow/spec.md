## ADDED Requirements

### Requirement: The master compares the tree before each push

Before every push to a change's branch the master SHALL compare `git
status`, every untracked file listed by its own name, in the change's
workspace with the handoff's pathspec, the files
the master wrote itself (a fold, the archive, the ledger entry) added to
it. While they differ nothing SHALL be pushed.

#### Scenario: A file is left out

- **WHEN** the handoff names six files and five were committed
- **THEN** `git status` still lists the sixth, and the push waits until it
  is committed

#### Scenario: A file nobody named

- **WHEN** `git status` lists a file that is not on the handoff's list
- **THEN** nothing is pushed and the lane is asked about it

### Requirement: A small change logs its spec first and holds ten files

The small class SHALL be permanent. A small change's lane SHALL log its
spec, with the minute read from the clock, before its first code edit. A
small change SHALL touch at most ten files outside `openspec/`, test files
counted. An eleventh file SHALL send it to the full road, without
exception.

#### Scenario: The eleventh file

- **WHEN** a small change's lane finds that it must touch an eleventh file
- **THEN** it stops and hands back a spec for the full road

#### Scenario: Code before the spec

- **WHEN** the log shows a code edit before the spec's minute
- **THEN** the review returns the change

### Requirement: A Dependabot pull request owes a reading or a review

A Dependabot pull request SHALL merge on the master's reading alone when
it holds only patch and minor updates and touches only manifests,
lockfiles or pins. It SHALL owe a fresh-context review when it holds a
major update, a minor update of a 0.x package, any code change, or a
GitHub Actions bump in a workflow that holds secrets. A grouped update
SHALL be judged by its strictest member. A digest re-pin of the same tag
SHALL count as a patch.

#### Scenario: A patch of a stable package

- **WHEN** Dependabot bumps a 1.x module by a patch, in `go.mod` and
  `go.sum` alone
- **THEN** the master reads it, approves the commit it read and merges

#### Scenario: A minor update of a 0.x package in a group

- **WHEN** one of seven grouped updates is a minor one of a 0.x package
- **THEN** the pull request owes a review

## MODIFIED Requirements

### Requirement: The master merges on the required checks

A pull request SHALL merge by squash when `ci`, `lane-review` and `just
security (all gates)` are green on its head. `lane-review` SHALL be a
check run by the bot's App, created by the master on the head that every
owed review approved. Its title SHALL name the pull request and the
commit each review read.

`approve` SHALL take one commit for each owed review: the code review's
always (where the master's reading is enough, the commit the master
read), and the UI review's or the reason why none is owed. Each SHALL be
a commit id, never a ref's name. Without that
answer it SHALL refuse. Each review SHALL carry over to a later head only
when the pull request's own diff (the head against its merge base with
`main`), `openspec/` left out, is the one that review read, a named
verbatim fold excepted. A merge of `main` without a conflict leaves that
diff as it was. A conflict resolved by hand changes it, and the resolved
files owe a re-check. `approve` SHALL refuse a head that an owed review
does not cover, naming the review and the files. The reason and the folds
SHALL stand in the check run's summary.

The master SHALL arm each merge, for the exact head it read; GitHub SHALL
execute it. No lane SHALL set `lane-review`, arm a merge or merge.

Among the repository's scripts and recipes `scripts/lane-pr.sh` SHALL be
the only caller of GitHub's merge calls and the only one that creates or
changes a check run; none SHALL set a commit status.
`scripts/lane-pr.sh` SHALL act as the bot's app and SHALL refuse under
any other identity, naming it. Its `merge` SHALL read the newest
`lane-review` check run on the head and SHALL refuse unless it is a
success by the bot's App: a head without one, and a check run by any
other App, are refused. `merge` SHALL refuse unless `main` requires all
three by name, and SHALL name the missing one. It SHALL refuse unless
`main` requires `lane-review` from the bot's App.

Once `main` requires the three checks every pull request SHALL merge
through `scripts/lane-pr.sh`, those of Dependabot and of the screenshots
workflow included; until then the master merges by hand. `approve`, `merge`
and `disarm` SHALL accept a branch name with slashes, and `open` SHALL
accept a change's name alone.

A branch behind `main` SHALL merge as it is, unless GitHub reports a
conflict or a file it changes also changed on `main` since its last green
`ci`: then `main` is merged into it and `ci` runs again.

#### Scenario: New code after the approval

- **WHEN** a commit that touches `web/src` is pushed after the review
- **THEN** the new head carries no `lane-review`, `just lane-pr approve`
  refuses it without a named fold, and the pull request does not merge

#### Scenario: The archive after the approval

- **WHEN** the last push holds the spec's archive and the ledger entry
- **THEN** `approve` sets `lane-review` on the new head

#### Scenario: A UI fix that no code review read

- **WHEN** the code review read one commit, a fix then changed a
  component, and the UI review alone read that fix
- **THEN** `approve` refuses, names the code review, its commit and the
  component, and sets nothing

#### Scenario: The UI answer is missing

- **WHEN** `approve` runs with neither a UI review's commit nor a reason
  why none is owed
- **THEN** it refuses and names both ways to answer

#### Scenario: A mark by another App

- **WHEN** a workflow job named `lane-review` ends green on the head after
  the master's mark
- **THEN** `merge` refuses, names that App and arms nothing

#### Scenario: A mark that any source may set

- **WHEN** `main` requires `lane-review` without naming the bot's App as
  its source
- **THEN** `merge` refuses and names the setting

#### Scenario: A Dependabot branch

- **WHEN** the master approves and merges
  `dependabot/go_modules/gomod-production-1a2b3c`
- **THEN** both verbs act on that branch's pull request

#### Scenario: The head moves while a merge is armed

- **WHEN** a push arrives between the master's read and the merge
- **THEN** the merge does not happen for the new head

#### Scenario: `main` is not protected

- **WHEN** `just lane-pr merge` runs while `main` has no required checks
- **THEN** it refuses, names the settings, and merges nothing
