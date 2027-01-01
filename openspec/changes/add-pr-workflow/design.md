# Design: the pull request workflow

It updates the design of 2026-12-24 (`_work/briefs/pr-flow-design-opus-1224.md`,
untracked, on the box) with the owner's rulings of 2027-01-01 and the
CI shape of today. Where the two differ, section 9 says so.

## 1. What was measured

Logs are under `~/.tmp-ci/spec-add-pr-workflow-logs/`; the job times were
read from GitHub.

| Fact | Reading |
| --- | --- |
| A pull request's `ci` today (#81, four pull requests at once) | 45 min wall, 171 runner minutes, 22 jobs; jobs waited 4 to 22 min for a runner |
| The same legs, by running time | `web` 9.4, `ci-checks` 4.7, server shards 6.7 to 13.9, heavy rows 4.1 to 8.3, sweep shards 8.4 to 20.9, `web-security` 2.7, `e2e-pg-s3` 1.5 |
| `e2e-dogfood` on `main` | 8.5 min |
| `main`'s battery with eight journey shards (`05fc5e7c`) | 50 min wall, 432 runner minutes |
| `main`'s battery with sixteen | 36 to 46 min, modelled; the first run was still going when this was written |
| The concurrency limit | 20 jobs: during that first run, 20 ran and the rest waited up to 15 min |
| The slowest sweep package at `-race` | `internal/triage` 379 s; `cmd/devtool` 59 s |
| The last 120 commits on `main`, replayed against section 4's rules | 52 light, 11 full, 57 focused; of the focused, at most 3 touched journey files and 5 Go folders |
| `just lane-new` (the pilot of 2026-12-31) | 6.5 s; no type seed for the path, no binary |
| This day's journey snapshot | 26 h old: past the 24 h bound, so a lane made now gets no world |
| Copying a base build (devtool, binary, web bundle; 92 MB) | 0.05 s |
| Building it in the lane | the web bundle 32 to 45 s plus the Go build; the devtool 0.9 s warm |
| Two branches that each append to `openspec/FOLLOWUPS.md` | the second merge conflicts |
| `just journey nav.e2e.ts` | selects all 3,524 cells, not the file's 17: the recipe's own filter already matches every file |
| `main`'s settings | no protection, auto-merge off |

## 2. The life of a pull request

| Step | Who | What happens | Bound |
| --- | --- | --- | --- |
| 1. Assign | master | Regroups the queue by class (A16), names the box in the brief | |
| 2. Worktree | master | `just lane-new <change> origin/main <box>` | 30 s |
| 3. Spec (full road) | spec lane, then a fresh reviewer | The spec is the first commit and opens the draft | 1 h for the lane (proposed, Q3) |
| 4. Implement | worker lane | In the workspace; hands over at the box's end or before | 1 h a fix, 1 to 3 h a feature |
| 5. Open | master | Commits by pathspec, pushes, marks it ready | |
| 6. Check | CI and the reviewers, together | The focused checks; the reviews owed by tier | `ci`: 15 min with runners free |
| 7. Fix | a lane in the same workspace | One round answers both | 30 min (proposed, Q3) |
| 8. Merge | master | Folds, archive, ledger entry, `lane-review`, the merge armed | |
| 9. After | CI on `main` | The full battery, once per train | |

**R1. The draft opens at the first commit**, not at the lane's start:
before a commit there is nothing to check, and GitHub refuses a pull
request without one. A small change has its first commit at the handoff.

**R2. The master commits and pushes; the lane does not.** This keeps the
zone check and the bot's identity in one place. It costs the master one
step per handoff.

**R3. One pull request per lot.** A change with several lots opens one
per lot (`<change>-lot<n>`), and the last one archives the spec.

**R4. The time box.** `lane-new` takes the box in minutes (60 by default,
180 at most) and writes `box_minutes` and `box_ends_at` into
`_work/lane.json`. `just lane-box <change> <minutes>` starts the next
lane's box in the same workspace, and adds the old one to `boxes`, so the
pull request can report what it took. The box is a clock the lane reads,
not a kill: a stopped process leaves no handoff. The master's watcher
asks for the handoff when a box has ended and the lane still runs. The
master dispatches the lane as soon as the workspace stands; a lane that
starts later gets its own `just lane-box`.

**What a lane owes at the box's end**, in `_work/HANDOFF.md`: each task
done, half done or not started; the files touched; every red, with its
log; the next command; whether the tree builds. The next lane starts from
that file and the tree.

**What the master does with an unfinished lane**: ships the finished
items and returns the rest to the queue. Three limits are proposals, not
laws, until the owner answers Q3: 1 hour for a spec lane, 30 minutes for
a fix round, and one second box, named in the ledger entry, never a third.

## 3. Who merges

**R5. The master decides, GitHub executes.** The master sets
`lane-review`, then arms auto-merge; GitHub squashes when `ci` and the
security gates are green too. This joins the owner's two rulings: the master is "in charge of
assigning and merge PRs", and the merge is automatic on green checks
(the ruling names two; the security gates are the third, section 7).
Nothing merges that the master has not armed, and the master does not
wait for a runner.

`scripts/lane-pr.sh` is the only caller of GitHub's merge and status
calls in the repository. It acts as the bot's app and refuses under any
other identity, naming it: a Claude shell's own token is a user's, and a
required check bound to the app is not met by it. Its verbs are the
master's:

- `open <change>`: pushes the branch and opens the draft from
  `_work/pr.md`. It refuses a body without the owner's request, a title
  with an em dash, or labels without exactly one `type:` label or
  `INTERNAL`.
- `approve <change> <reviewed commit>`: sets `lane-review` on the head.
  It carries over to a later head only when the pull request's own diff
  (the head against its merge base with `main`), `openspec/` left out, is
  the one the reviewers read, a named verbatim fold excepted
  (`--folds <path>...`). A merge of `main` without a conflict leaves that
  diff as it was. A conflict resolved by hand changes it, and the
  resolved files owe a re-check.
- `disarm <change>`: cancels an armed merge. When `main` turns red the
  master disarms every armed merge but the cure's before anything else.
- `merge <change>`: arms the squash for the exact head it read. It
  refuses without `lane-review` on that head, refuses while the newest
  `ci` run on `main` that completed and was not cancelled is red, unless `--cure` names the red it
  cures, and refuses unless `main` requires all three checks by name,
  naming the missing one. It reads the branch's rules, which needs no
  admin right (`GET /repos/{owner}/{repo}/rules/branches/main`), so the
  settings are better a ruleset.

The last refusal matters: on a branch with no required checks the `gh`
command merges at once. Until the settings are on, the master merges
by hand after reading all three checks.

`lane-review` is a commit status, so a new push starts without it. It
guards against forgetting, not against a lane that holds an admin token
(the proposal's Q2).

## 4. The checks on a pull request

**R6. The plan job reads the whole diff of the pull request**, read on
the merge commit GitHub checks out, from its first parent (`main`) to
itself: what the squash will change on `main`. Renames count on both
sides. It starts these legs:

| The diff holds | Legs |
| --- | --- |
| anything | `plan`, `ci-checks`, `helm` |
| only `openspec/`, `_work/`, `docs/`, root `*.md` that no Go test reads (the light set) | no more, save the journeys that an added or edited `pr-checks.txt` names |
| any path outside `openspec/`, `_work/`, `docs/` and the root's `*.md` | `web` (type check, every unit, law and source-reading spec, eslint), `web-security`, `e2e-pg-s3` |
| any path outside `openspec/`, `_work/` and `docs/`, a root `*.md` that a Go test reads included | the source readers: one leg without the race detector, running by name the Go tests that read files outside their own package; the list lives in `scripts/pr-plan.sh`, and a test that reads outside its package and is not on it fails the list's pin |
| a Go or SQL file, or a file under `internal/` or `cmd/` | the race run of each changed package (a heavy row on its own runner, the others on the sweep shards that hold them), the four server shards without the slow families, `e2e-dogfood` |
| a folder outside `web/`, `internal/` and `cmd/` | the Go packages whose test files name that folder; the server shards when `internal/server` is one |
| `web/src`, a journey file, a file the journeys share, or an added or edited `pr-checks.txt` | the journey legs of R7 |
| `go.mod`, `go.sum`, the justfile, `ci.yaml`, or a script or manifest the plan or a leg's split reads | every Go leg, and R7 where it applies |

When the plan cannot read the diff, it starts every Go and web leg. The
Go packages that only import a changed one are left to `main`'s battery;
the server shards cover most of them through the API.

**R7. The journeys of a pull request** are the journey files it touches
plus those its `pr-checks.txt` names. The list lives in the change's
folder, one file per line, with an optional title filter:

```
filter-field.e2e.ts
touch-floors.e2e.ts :: Test runs
```

They run on up to four legs, whole files dealt by size, each leg on its
own server and world, with a step bound of 12 minutes. The plan asks for a
named journey when `web/src`, or a file the journeys share
(`web/tests/journey/` outside `*.e2e.ts`, `web/scripts/demo-seed.sh`),
changed. It reds, naming the cure, when it asks and no journey file is
touched or named (`none: <reason>` is an answer, and the reviewer reads
it), when a named file does not exist, and when a file whose cells
outlast the bound is owed without a filter: `touch-floors.e2e.ts` (1,256
cells, about 130 minutes) and `touch-floors-settings.e2e.ts` (12.7
minutes). The viewer-cookie files skip in the seeded world, so they
select `e2e-dogfood` and no journey leg; `scale.e2e.ts` selects none, and
the plan's line says it is run by hand. A filter narrows its own file
alone, and a named line that runs no cell fails its leg.

`scripts/journey-shards.sh` already runs named files alone on a fresh
world (`JOURNEY_SHARDS_FRESH=1`), and the legs use it. `just journey
<file>` cannot: see section 1.

Lot 1 adds three things. A leg's unfiltered files share one run and its world; each filtered line is a run of its own on its own freshly seeded world, inside the same 12 minutes. A failed journey leg uploads its shard logs. The source readers' leg builds the web bundle first, since the server's tests read it.

**R8. The mutants are not a CI job.** A mutant changes the product, and
CI checks the head as it is. The lane runs them, and the reviewer reads
their logs (A9).

**R9. Coverage moves to `main`'s battery**, the only run that still sees
every package.

**R10. The light set gains `openspec/`.** The master's last push (the
archive and the ledger entry) then costs the 5 minutes of `ci-checks`
instead of a full round. The fast path's other condition stays: the head
before it must be green. Two light-looking files are not light for it: a
root `*.md` that a Go test reads, and a `pr-checks.txt` whose lines the
push adds or changes. The archive moves that file and changes no line.

**R11. A wider check is one command**: the master starts `ci.yaml` by
hand on the branch, which runs what `main` runs.

**The three traps of Dec 24, today:**

1. *A required check that never runs blocks a pull request.* The
   screenshots refresh is ignored by path in `ci.yaml` and
   `security.yml`. Both drop their `pull_request` `paths-ignore`; the
   other three workflows keep theirs. The refresh then runs the legs of
   its folder. Its runs wait for an approval, which the master gives.
2. *The fast path* trusted only a later push. R6 reads the whole diff, so
   a pull request that is light from its opening is light at once.
3. *Required by name*: `ci`, `lane-review` and `just security (all
   gates)`. Never `build`, `docker` or `dogfood`, whose jobs may not run.

**The cost.** A web pull request starts at most 12 jobs in `ci.yaml`; Go
adds five and one for each heavy package or sweep shard it touches. The
security and dogfood workflows add about five more. The longest measured
leg is a server shard at 14 minutes. A journey leg needs about 5 minutes
before its cells, so one that uses its whole bound ends at 17 to 18. The
aim of 15 minutes holds when runners are free and the named journeys take
9 minutes or less. While a battery runs on
`main` all 20 are taken, and a pull request waits for the jobs that end
first. That is the price of the free plan (Q5), and the reason merges
go out together (A15).

**`main`** keeps what it runs today: every leg, the sixteen journey
shards, `touch_floors` from the plan job. Each merge starts it and
cancels the one before, so one battery completes per train.

## 5. Reviews, the ledger, the archive

**R12. The reviews stay by tier** (A19 and the model switch). Each
verdict names the commit it read, and the master posts it on the pull
request as one comment: the verdict, the findings, how each was closed.

**R13. The small class survives (A20).** The time box measures length,
the small class measures risk: a one-hour fix can still touch a
permission. A small change has one review of spec and code; every other
change has its spec reviewed first.

**R14. One ledger file per pull request**, `openspec/ledger/<date>-<change>.md`.
The brief asked for the entry in `FOLLOWUPS.md`; section 1 shows that two
open pull requests would then conflict each time, and each cure would be
another push and another `ci`. `FOLLOWUPS.md` gets one closing line.

**R15. The archive is the last commit**, after the approvals, with the
ledger entry. `approve` lets it through because it touches `openspec/`
alone. If two pull requests edit one requirement, the second conflicts,
merges `main` in and archives again.

**R16. The lander lane goes.** Its reads move: the zone check and the
cheap gates to the master's commit, the tests to `ci`, the type check's
seed to `just lane-seeds`.

## 6. The fast setup

**R17. The bound is 30 seconds**, the aim stays 10. `new` prints its
seconds, and when it took longer it names its slowest step.

**R18. A workspace starts from a base build.** `scripts/lane-base-seed.sh
make` stores the devtool, the binary, the web bundle and its embed file
of one commit; `apply` copies them in when no path outside
`openspec/`, `_work/`, `docs/` and the root's `*.md` differs between that commit and the workspace's. Otherwise it says so in
one line and the lane builds. So a cell can run red at the base in the
lane's first minute.

**R19. One command keeps every seed fresh.** `just lane-seeds`, run by
the master after a merge, and at any beat that finds the newest journey
world older than 12 hours, in a standing workspace on branch `lane-base`,
fast-forwards to `origin/main`, then makes the base build, the type
check's seed and, when it is older than 12 hours or its inputs moved, the
journey world. It runs in the background and nothing waits for it. Today
the world is remade at a landing, and no step makes a base build.

**R20. `lane-release` learns the squash.** A squashed branch's tip is not
in `origin/main`, so today every branch would stay. The release deletes
it when a merged pull request's head is that tip, and otherwise keeps and
names it, as now.

## 7. Releases, the demo, the protection

**The release**: the chart's bump rides a pull request; the cut and its
commit stay as they are, from a commit with a green battery. The bot's
bypass exists for that commit.

**The demo** stays stopped until the owner asks for it.

**The docs workflows** stay as they are on `main`: a push that changes a
page under `docs-site/`, or a manual start (the micro of 2026-12-29).
The brief says "manual until asked"; the tree says this, by the later
ruling. No lane builds the docs.

**The settings on `main`** (the owner's, Q1):

| Setting | Value |
| --- | --- |
| Require a pull request | on, 0 approvals: the lanes share one bot, and an author cannot approve its own |
| Required checks | `ci` and `just security (all gates)` from GitHub Actions; `lane-review` from the bot |
| Up to date before merging | off: the overlap rule covers it |
| Force pushes, deletion | blocked |
| Bypass | the bot. GitHub cannot limit it to the release commit, so whoever holds the bot's token can push to `main`: one more reason for Q2. |
| Merge methods | squash only; message from the pull request's title and body |
| Auto-merge; delete merged branches | on |

Dependabot's pull requests get no lane and no worktree. Each owes a review
(hard rule 2) until the owner answers Q6. No merge queue: it would add a
battery to each merge.

**The overlap rule.** A branch behind `main` merges as it is, unless
GitHub reports a conflict or a file it changes also changed on `main`
since its last green `ci`. Then `main` is merged into it and `ci` runs
again.

**A bad merge** is reverted by a pull request; one change is one commit.

## 8. The transition

| Work in flight | Ruling |
| --- | --- |
| `fix-touch-rest` lot 1 (a lane has its code) | lands the old way, with the approved spec |
| `fix-touch-rest` lot 2 | a pull request, and the pilot; the old way only if its lane starts before lot 2 of this change lands |
| `fix-touch-rest` lot 3 | a pull request, after lot 2 |
| `fix-false-claims-rest` lot 3 | a pull request, once the owner answers Q-O1; never open beside `fix-touch-rest` lot 2 (both write `CompareModeView.vue`, `compare-base.e2e.ts`, `defectCompareGroups.spec.ts`): the second is cut from the first's merge |
| this change's lot 1 | a draft pull request merged by hand: it proves its own CI shape |
| this change's lots 2 and 3 | pull requests, merged by hand |

The line is whether a lane holds code: moving a half-done clone into a
worktree would cost more than it saves.

**The switch**: lots 1 to 3 merge; the pilot runs with the settings still
off; the owner applies them; the next pull request merges by itself. To
undo it, turn the settings off.

## 9. Changes from the design of Dec 24

| Dec 24 | Now | Why |
| --- | --- | --- |
| all journeys on every pull request | the files it touches or names | the owner's time boxes; with eight shards the slowest took 50 min |
| full Go suites on every pull request | the changed packages and the server | a sweep shard takes up to 21 min |
| the pull request opens at the handoff | a draft at the first commit | the ruling of Dec 25 |
| queued work becomes GitHub issues | it stays in the ledger entry | the master assigns from its queue |
| workers in clones | worktrees | the owner's order |

What this gives up: a red in a journey nobody named shows on `main` and
not on the pull request. One of that week's three reds was of that kind.
`main`'s battery and A17's stop are the net.

## 10. Lots

| Lot | Files | Count |
| --- | --- | --- |
| 1. The CI shape | `ci.yaml`, `security.yml`; `scripts/`: `pr-plan.sh` (new), `ci-fast-path.sh`, `journey-plan.sh`, `go-sweep-shard.sh`; `cmd/devtool/`: `pr_plan_test.go` (new), `ci_fast_path_test.go`, `journey_plan_test.go`, `docs_shots_test.go` | 10 |
| 2. The tooling | `scripts/`: `lane-workspace.sh`, `lane-base-seed.sh` (new), `lane-pr.sh` (new); the justfile; `cmd/devtool/`: `registry.go`, `delegates.go`, `delegates_test.go`, `lane_workspace_test.go`, `lane_base_seed_test.go` (new), `lane_pr_test.go` (new) | 10 |
| 3. The words | AGENTS.md; five skills; `DEVELOPMENT.md`; `docs-site/docs/developers/test-strategy.md`; `openspec/FOLLOWUPS.md`; `openspec/ledger/README.md` (new) | 10 |

No file is in two lots. One exception: lot 2 adds its new tests' names to the readers' list in `scripts/pr-plan.sh`, after lot 1 has merged. Lots 1 and 2 may run at once. Lot 3 goes last:
the words must not promise what the tools do not do yet. Each lot is a
feature box of 1 to 3 hours.

## 11. Acceptance

What each pin reads, and the mutant that reds it. Homes are proposals.

| Behaviour | Pin | Mutants |
| --- | --- | --- |
| R6's table, row by row, on scratch repositories | `pr_plan_test.go` | M1 a changed package dropped; M2 the server shards off on a Go change; M3 the last push's diff read instead of the whole pull request's; M4 a rename read without its source; M25 a reader dropped from the list; M26 `DEVELOPMENT.md` answered light with no reader leg; M35 the diff taken from `main`'s tip to the head |
| an unreadable diff starts everything | the same | M5 the error answers light |
| R7: touched and named files, the filter, the three reds | the same | M6 the touched file left out; M7 `web/src` with no file passes; M8 `touch-floors` unfiltered passes; M27 `scale` dealt to a leg; M28 a filter matching nothing passes; M29 a filter narrows its neighbour; M30 the viewer-cookie files dealt to a seeded world; M38 `web/scripts/demo-seed.sh`, or a Go file alone, changed with a journey named, and no journey leg starts |
| `ci` fails on a selected leg that did not succeed, and on a leg skipped that the plan had selected | the same, over the aggregator's step | M9 `skipped` accepted for a selected leg; M10 a journey leg missing from `needs` |
| `main` and a manual run still run every leg, sixteen shards, `touch_floors` | `journey_plan_test.go` | M11 a `pull_request` rule applied to a push |
| `openspec/` is light, behind a green head only | `ci_fast_path_test.go` | M12 `openspec/` removed; M13 the head's proof skipped; M37 `DEVELOPMENT.md`, or a new line in a `pr-checks.txt`, pushed alone behind a green head answers `run=false` |
| `ci.yaml` and `security.yml` ignore no path on a pull request; the other three do | `docs_shots_test.go` | M14 the ignore put back |
| the base build is applied for an equal tree, refused in one line for another | `lane_base_seed_test.go` | M15 the commit not compared |
| the box is written, restarted, and kept by a second `provision` | `lane_workspace_test.go` | M16 `provision` resets it; M17 181 minutes accepted |
| `new` names its slowest step past 30 s | the same, with a slow fake | M18 the bound not read |
| `release` deletes a squashed branch on proof, keeps it without | the same, with a fake `gh` | M19 deleted without proof; M20 a failed `gh` read as proof |
| `approve` and `merge` refuse as section 3 says | `lane_pr_test.go`, with a fake `gh` | M21 a moved path let through; M22 the merge not tied to the head; M23 `lane-review` not required, accepted; M31 a red `main` accepted without `--cure`, a cancelled run after the red one included; M33 `main`'s files counted as the PR's; M34 a hand-resolved file let through; M36 a user token accepted |
| `disarm` cancels an armed merge | the same | M32 `disarm` that leaves the merge armed |
| no script or recipe but `lane-pr.sh` merges or sets a status | the same | M24 a merge call in the justfile |

**Proofs on the real thing**, named in the handoffs:

- Lot 1: its own pull request's run, by job and minute, and a second push
  that touches `openspec/` alone. `ci.yaml` is in its diff, so the Go legs
  run in full; the focused selection's first real run is the pilot's.
- Lot 2: the setup, before and after. Before: the pilot's 6.5 s, plus the
  timed first `just dev-build` and `dev web bundle` a lane needs today.
  After: three real `just lane-new` runs by the master, one of them while
  lanes work, each at 30 s or less, the slowest named with its slowest
  step, with the binary answering and the world there. The first red
  cell's minute is named on both sides.
- The pilot: its whole time from assignment to merge, by step.
