# pull-request-flow Specification

## Purpose
How a change reaches `main`: one change per pull request and per worktree, focused checks on the pull request, the full battery on `main` once per train, the master assigning, reviewing and merging (the owner's rulings of 2026-01-01).
## Requirements
### Requirement: A change travels as one pull request from one worktree

Every change SHALL reach `main` through a pull request, the release
commit excepted. A pull request SHALL have one workspace, made by `just
lane-new`, and one branch, the change's name or `<change>-lot<n>` for a
lot. Smaller fixes and features of one class SHALL share one pull
request. The master SHALL assign the lanes, commit by strict pathspec,
push, and open the pull request as a draft at the branch's first commit:
the spec for a change on the full road, the handoff for a small change.
A lane SHALL NOT commit, push, open or merge. At most four pull requests
SHALL be open, drafts included, Dependabot's excepted. A pull request
opened by Dependabot or by the screenshots workflow has no lane, no
workspace, no time box and no ledger file of its own; the next ledger
entry names its merge.

Its title SHALL be the changelog line in plain words. Its body SHALL hold
the owner's request verbatim, what changed, the evidence, each review's
verdict and what was queued. It SHALL carry exactly one `type:` label or
`INTERNAL`. Each review verdict SHALL name the commit it read and SHALL
be posted on the pull request as one comment with its findings and how
each was closed.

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
hour for a bugfix, 1 to 3 hours for a feature. The box SHALL run from the
lane's start to its handoff, its end recorded in the workspace's
`_work/lane.json`. Review, checks and merge are outside it, and the pull
request SHALL report the whole time from assignment to merge.

At the box's end the lane SHALL hand back, finished or not, with
`_work/HANDOFF.md` naming each task's state, the files touched, every red
with its log, whether the tree builds and the next command.
`_work/HANDOFF.md` SHALL open with the box's start, its end and the minute
of the handoff, read from the clock. The master SHALL then ship the
finished items and return the rest to the queue. A limit for a spec lane,
a limit for a fix round and a second box are the owner's to rule
(`add-pr-workflow`, Q3), and this requirement sets none.

#### Scenario: A lane does not finish

- **WHEN** a bugfix lane's hour ends with one of three items open
- **THEN** it stops, the handoff names the open item and its next
  command, and the item goes back to the queue; a lane that takes it up
  while the pull request is open resumes in the same workspace

### Requirement: A pull request's checks are focused

On a pull request `ci.yaml`'s `plan` job SHALL read the whole diff, read
on the merge commit GitHub checks out, from its first parent (`main`) to
itself: what the squash will change on `main`. A rename counts on both
sides. It SHALL start only the legs the diff selects:

- `ci-checks` and `helm`: always;
- nothing more for the light set (`openspec/`, `_work/`, `docs/` and the
  root's `*.md` that no Go test reads), save the journeys that an added or
  edited `pr-checks.txt` names;
- `web`, `web-security` and `e2e-pg-s3`: for any path outside `openspec/`,
  `_work/`, `docs/` and the root's `*.md`;
- for any path outside `openspec/`, `_work/` and `docs/`, a root `*.md`
  that a Go test reads included: the source readers, one leg without the
  race detector, running by name the Go tests that read files outside
  their own package. The list lives in `scripts/pr-plan.sh`; a test that
  reads outside its package and is not on it SHALL fail the list's pin (a test that only compiles another package with `go build` imports it and does not read it);
- for a Go or SQL file, or a file under `internal/` or `cmd/`: the race
  run of each changed package, the four server shards without the slow
  families, and `e2e-dogfood`;
- for a folder outside `web/`, `internal/` and `cmd/`: the Go packages
  whose test files name that folder, the server shards when
  `internal/server` is one of them;
- for `web/src`, a journey file, a file the journeys share, or an added or
  edited `pr-checks.txt`: the pull request's journeys;
- for `go.mod`, `go.sum`, the justfile, `ci.yaml`, or a script or manifest
  that the plan or a leg's split reads: every Go leg.

When the diff cannot be read, every Go and web leg SHALL run. `ci` SHALL
fail when a selected leg did not succeed, a skipped one included. With
runners free, `ci` SHALL aim to end within 15 minutes of the push. A push
to `main` and a manual run SHALL run every leg, whatever the diff; the source readers and the pull request's journeys are not legs of such a run, since the Go shards and the journey shards run their tests.

#### Scenario: A fix in one Go package

- **WHEN** a pull request changes `internal/triage` alone
- **THEN** that package runs at `-race`, the server shards and
  `e2e-dogfood` run, no other package's race run starts, and `ci` is
  green on their success

#### Scenario: The branch is behind `main`

- **WHEN** `main` moved `go.mod` after the branch was cut and the pull
  request changes one view
- **THEN** no Go package leg starts

#### Scenario: A light pull request

- **WHEN** a pull request changes only files under `openspec/`, no
  `pr-checks.txt` among them, from its opening
- **THEN** `plan`, `ci-checks` and `helm` run and `ci` can be green

#### Scenario: A code change under a later light push

- **WHEN** the last push touches `openspec/` alone and the commit before
  it has no green `ci`
- **THEN** the legs of the whole diff run

#### Scenario: A late push that a leg reads

- **WHEN** a push behind a green head changes `DEVELOPMENT.md` alone, or
  adds a line to a `pr-checks.txt` alone
- **THEN** the legs of the whole diff run, the source readers or the newly
  named journey among them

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
freshly seeded world, each journey step bounded at 25 minutes.

`plan` SHALL ask for a named journey when `web/src`, or a file the
journeys share (`web/tests/journey/` outside `*.e2e.ts`,
`web/scripts/demo-seed.sh`), changed. It SHALL fail, naming the cure, when
it asks and no journey file is touched or named (a line `none: <reason>`
is an answer), and when a named file does not exist. It SHALL fail when a
file too long to run whole on a pull request (`touch-floors.e2e.ts`,
`touch-floors-settings.e2e.ts`) is owed without a title filter. The
viewer-cookie files SHALL select `e2e-dogfood` and no journey leg;
`scale.e2e.ts` SHALL select none, and the plan's line SHALL say it is run
by hand. A filter SHALL narrow its own file alone, and a named line that
runs no cell SHALL fail its leg: a named check that runs nothing is not a
check. Such a line is a wrong filter, and its author SHALL correct it in
`pr-checks.txt`. The mutants SHALL stay the implementer's, their logs read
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

#### Scenario: A named line matches no cell

- **WHEN** a `pr-checks.txt` line's filter matches no cell of its file
- **THEN** its leg fails, whatever the leg's other lines did

### Requirement: The master merges on the required checks

A pull request SHALL merge by squash when `ci`, `lane-review` and `just
security (all gates)` are green on its head. `lane-review` SHALL be a
commit status that the master sets on the commit every owed review
approved. It SHALL carry over to a later head only when the pull
request's own diff (the head against its merge base with `main`),
`openspec/` left out, is the one the reviewers read, a named verbatim
fold excepted. A merge of `main` without a conflict leaves that diff as
it was. A conflict resolved by hand changes it, and the resolved files
owe a re-check. The master SHALL arm each merge, for the exact head it
read; GitHub SHALL execute it. No lane SHALL set `lane-review`, arm a
merge or merge.

`scripts/lane-pr.sh` SHALL be the repository's only caller of GitHub's
merge and commit-status calls. `scripts/lane-pr.sh` SHALL act as the
bot's app and SHALL refuse under any other identity, naming it. Its
`merge` SHALL refuse a head without a green `lane-review`. `merge` SHALL
refuse unless `main` requires all three by name, and SHALL name the
missing one.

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
request that cures it SHALL merge. `merge` SHALL refuse while the newest
`ci` run on `main` that completed and was not cancelled is red, unless `--cure` names the red it
cures. `scripts/lane-pr.sh disarm <change>` SHALL cancel an armed merge.
When `main` turns red the master SHALL disarm every armed merge but the
cure's before anything else. After three merges without a completed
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

