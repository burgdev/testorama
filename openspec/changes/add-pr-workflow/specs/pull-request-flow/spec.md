# pull-request-flow Delta

## ADDED Requirements

### Requirement: A change travels as one pull request from one worktree

Every change SHALL reach `main` through a pull request, the release
commit excepted. A pull request SHALL have one workspace, made by `just
lane-new`, and one branch, the change's name or `<change>-lot<n>` for a
lot. Smaller fixes and features of one class SHALL share one pull
request. The master SHALL assign the lanes, commit by strict pathspec,
push, and open the pull request as a draft at the branch's first commit:
the spec for a change on the full road, the handoff for a small change.
A lane SHALL NOT commit, push, open or merge. At most four pull requests
SHALL be open, drafts included, Dependabot's excepted.

Its title SHALL be the changelog line in plain words. Its body SHALL hold
the owner's request verbatim, what changed, the evidence, each review's
verdict and what was queued. It SHALL carry exactly one `type:` label or
`INTERNAL`. Each review verdict SHALL name the commit it read and SHALL
be posted on the pull request.

#### Scenario: A change on the full road

- **WHEN** a spec lane hands over a change that is not small
- **THEN** the spec is the branch's first commit, a draft pull request
  opens with it, and no code is written before the spec is approved

#### Scenario: A small change

- **WHEN** a lane hands over a small change
- **THEN** spec and code are the first commit, the pull request is ready
  for review at once, and one review reads both

#### Scenario: A body without the owner's request

- **WHEN** `just lane-pr open <change>` runs with a body that lacks the
  owner's request, or with no type label and no `INTERNAL`
- **THEN** it ends non-zero, names what is missing and opens nothing

### Requirement: A lane works inside a time box

An implementing lane SHALL have a time box named in its brief: at most 1
hour for a bugfix, 1 to 3 hours for a feature. A spec lane SHALL have 1
hour and a fix round 30 minutes. The box SHALL run from the lane's start
to its handoff, its end recorded in the workspace's `_work/lane.json`.
Review, checks and merge are outside it, and the pull request SHALL
report the whole time from assignment to merge.

At the box's end the lane SHALL hand back, finished or not, with
`_work/HANDOFF.md` naming each task's state, the files touched, every red
with its log, whether the tree builds and the next command. The master
SHALL then ship the finished items and return the rest to the queue, or
grant one second box and name it in the ledger entry. A third box SHALL
NOT be granted: the work is split.

#### Scenario: A lane does not finish

- **WHEN** a bugfix lane's hour ends with one of three items open
- **THEN** it stops, the handoff names the open item and its next
  command, and a later lane resumes in the same workspace

#### Scenario: A second box runs out

- **WHEN** a lane's second box ends with work left
- **THEN** the open items return to the queue by name and the pull
  request ships without them

### Requirement: A pull request's checks are focused

On a pull request `ci.yaml`'s `plan` job SHALL read the whole diff, from
the pull request's base to its head, a rename counted on both sides, and
SHALL start only the legs the diff selects:

- `ci-checks` and `helm`: always;
- nothing more for the light set: `openspec/`, `_work/`, `docs/` and the
  root's `*.md`;
- `web`, `web-security` and `e2e-pg-s3`: for any other path;
- for a Go or SQL file, or a file under `internal/` or `cmd/`: the race
  run of each changed package, the four server shards without the slow
  families, and `e2e-dogfood`;
- for a folder outside `web/`, `internal/` and `cmd/`: the Go packages
  whose test files name that folder, the server shards when
  `internal/server` is one of them;
- for `web/src` or a journey file: the pull request's journeys;
- for `go.mod`, `go.sum`, the justfile, `ci.yaml`, or a script or manifest
  that the plan or a leg's split reads: every Go leg.

When the diff cannot be read, every Go and web leg SHALL run. `ci` SHALL
fail when a selected leg did not succeed, a skipped one included. With
runners free, `ci` SHALL aim to end within 15 minutes of the push. A push
to `main` and a manual run SHALL run every leg, whatever the diff.

#### Scenario: A fix in one Go package

- **WHEN** a pull request changes `internal/triage` alone
- **THEN** that package runs at `-race`, the server shards and
  `e2e-dogfood` run, no other package's race run starts, and `ci` is
  green on their success

#### Scenario: A light pull request

- **WHEN** a pull request changes only files under `openspec/`, from its
  opening
- **THEN** `plan`, `ci-checks` and `helm` run and `ci` can be green

#### Scenario: A code change under a later light push

- **WHEN** the last push touches `openspec/` alone and the commit before
  it has no green `ci`
- **THEN** the legs of the whole diff run

#### Scenario: A selected leg was skipped

- **WHEN** the plan selected the server shards and they end `skipped`
- **THEN** `ci` fails and names the leg

#### Scenario: The plan cannot tell

- **WHEN** the base commit cannot be read
- **THEN** every Go and web leg runs

### Requirement: A pull request runs its own journeys

The journeys of a pull request SHALL be the journey files it touches and
those named in the `pr-checks.txt` files its diff adds or changes, one
file per line with an optional title filter after `::`. They SHALL run on
at most four legs, whole files dealt by size, each on its own server and
freshly seeded world, each journey step bounded at 12 minutes.

`plan` SHALL fail, naming the cure, when `web/src` changed and no journey
file is touched or named (a line `none: <reason>` is an answer), when a
named file does not exist, and when `touch-floors.e2e.ts` is owed without
a title filter. The mutants SHALL stay the implementer's, their logs read
in review.

#### Scenario: A screen changes and names its journey

- **WHEN** a pull request changes a view and its `pr-checks.txt` names
  `filter-field.e2e.ts`
- **THEN** that file's cells run on the pull request and no other file's

#### Scenario: A screen changes and names nothing

- **WHEN** a pull request changes `web/src`, touches no journey file and
  has no `pr-checks.txt`
- **THEN** `plan` fails and names the file to write

#### Scenario: The touch floors are touched

- **WHEN** a pull request changes `touch-floors.e2e.ts` and names no
  filter for it
- **THEN** `plan` fails and says that the file needs one

### Requirement: The master merges on two green checks

A pull request SHALL merge by squash when `ci` and `lane-review` are both
green on its head. `lane-review` SHALL be a commit status that the master
sets on the commit every owed review approved. It SHALL carry over to a
later head only when nothing outside `openspec/` moved since, a named
verbatim fold excepted. The master SHALL arm each merge, for the exact
head it read; GitHub SHALL execute it. No lane SHALL set `lane-review`,
arm a merge or merge.

`scripts/lane-pr.sh` SHALL be the repository's only caller of GitHub's
merge and commit-status calls. Its `merge` SHALL refuse a head without a
green `lane-review`, and SHALL refuse while `main` requires no checks,
where an automatic merge would not wait.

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

#### Scenario: The head moves while a merge is armed

- **WHEN** a push arrives between the master's read and the merge
- **THEN** the merge does not happen for the new head

#### Scenario: `main` is not protected

- **WHEN** `just lane-pr merge` runs while `main` has no required checks
- **THEN** it refuses, names the settings, and merges nothing

### Requirement: The full battery runs on main once per train

Each merge SHALL start `main`'s battery and cancel the one before it. A
train is what merged up to a battery that completed. No ready pull
request SHALL wait to fill a train. While `main` is red only the pull
request that cures it SHALL merge. After three merges without a completed
green battery the next SHALL wait for one, the cure excepted.

Where a standing requirement or a test's comment says "landing", it SHALL
be read as the merge of a pull request, and "landing train" as a train.

#### Scenario: Two pull requests merge within minutes

- **WHEN** a second pull request merges while the first one's battery
  runs
- **THEN** the first battery is cancelled, the second runs whole, and its
  verdict is the train's

#### Scenario: The battery is red

- **WHEN** a battery on `main` ends red
- **THEN** every merge but the cure's waits, and the cure is a pull
  request

### Requirement: The ledger entry and the archive ride the pull request

Each pull request SHALL add one ledger file,
`openspec/ledger/<date>-<change>.md`, of ten lines or fewer that links the
records and names what was queued. `openspec/FOLLOWUPS.md` SHALL stay
readable and take no new entry. The change's spec SHALL be archived by
the pull request's last commit, after the approvals; a lot that is not
the last SHALL leave the spec open.

#### Scenario: Two open pull requests

- **WHEN** two pull requests each add their ledger entry and one merges
- **THEN** the other still merges without a conflict in the ledger

#### Scenario: The last lot

- **WHEN** the last lot of a change merges
- **THEN** the same squash carries the archived spec and its deltas are
  in `openspec/specs/`
