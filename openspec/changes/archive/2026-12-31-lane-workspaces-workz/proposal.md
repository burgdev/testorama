# Proposal: lane-workspaces-workz

## Why

THE OWNER's words of 2026-12-28, verbatim (the speed program, as the
master keeps them in `records/ruling-1228-fast-lane.md` beside its
neighbours):

> workz/shared-DB lane workspaces

THE OWNER's words of 2026-12-30, verbatim (the order):

> Do workz ... We need to speed up development.

The words of 2026-12-24 name what the workspaces serve, verbatim:

> We should also soon change to a PR oriented development flow. But
> first finish all open tasks.

A lane today works in a plain clone under the scratch root, with its
`web/node_modules` linked by hand and its server on a port it picks
itself. The clone has no owner and no life: the master's twelve-hour
sweep has removed a parked implementer's clone under it. The pull
request flow designed on Dec 24 (`_work/briefs/pr-flow-design-opus-1224.md`)
needs the opposite: one branch per change that a lane works on, a tree
that lives until the change lands, and a server that cannot sit on
another lane's port. Paseo's worktree workspaces are that tree; workz
is the tool that provisions them.

## What Changes

- **A lane workspace replaces the lane clone.** `just lane-new <change>`
  (`dev lane new <change>`) asks Paseo for a worktree workspace on
  branch `<change>` off `origin/main` and provisions it: the shared
  install linked, the type check's seed and the journey world's snapshot
  copied in, a block of ten ports of its own, and `_work/` for the lot's
  build and logs. A name already in use is refused (Paseo would cut
  `<change>-1` from the old branch), and a step that fails after the
  create ends non-zero, naming the workspace and its cure.
- **The ports come from workz.** `workz sync --isolated --no-install`
  gives each workspace a block from the repository's base port (8960),
  and the journey recipes default to it: `just journey`, `just visual`,
  `just scale`, `just journey-shards` and `just journey-world-seed` bind
  the workspace's ports without a variable. Outside a workspace the
  defaults are today's.
- **One command, one owner per step.** `scripts/lane-workspace.sh`
  (`new`, `provision`, `release`, `show`) is the only caller of workz
  and of the Paseo CLI in the repository; it never calls `workz reap`,
  `doctor`, `run` or `start`, and never `sync` without `--no-install`.
- **The release is the landing's.** `just lane-release <change>` runs
  after Paseo archived the workspace: the path is read from workz's
  registry, the entry goes, a merged branch goes with it, nothing is
  signalled.
- **The seeds are made where the lanes run.** The type check's seed is
  keyed by the path to the install, so the landing train makes it in a
  lane workspace; the world's snapshot is remade by a landing (`just
  journey-clean`, then `make`) when the newest is older than half its
  age bound (today's is refused as stale: 39 hours old against 24).
- **The words follow**: the `lane-worker`, `lane-master`,
  `lane-code-reviewer` and `lane-ui-reviewer` skills, A1's sentence in
  `AGENTS.md`, and `DEVELOPMENT.md` name the workspace where they name
  a clone.

## The numbers, today against the target

Read on the shared box on 2026-12-30 between load 5 and 8, with other
lanes running (the logs: `~/.tmp-ci/workz-spec-logs/measure-*.log`).

| Step | Today (a clone) | Target (a workspace) |
| --- | --- | --- |
| the tree | `git clone` 1.6 to 2.1 s, a 275 MB object store beside it (hardlinked: no extra bytes here) | `git worktree add` 1.8 to 1.9 s, no object store; Paseo's own step unmeasured (budgeted to 7 s) |
| the install | a hand-made link | `workz sync --isolated --no-install`: 0.03 s, then the link |
| the type check's seed | 0.06 s; no seed on record for the worktree layout, so a first check is full (1:15 to 2:00 in the records) | 0.06 s once the seed is made in a workspace; the first check then about 20 s |
| the journey world | the snapshot refused (39 h old; 0.07 s to refuse); a fresh seed 12.8 s with a warm Go cache, 51 s on a cold one | `apply` 0.16 s (the record) while a snapshot is under 24 h old |
| the server's port | hand-picked; the default 8891 collides (three lanes were live on 8941, 8951 and 8963 during the measuring) | a block of ten, 0.03 s |
| the life | removed by `cleanup.sh` after 12 untouched hours | Paseo archives it at the landing |

The target for the whole of `just lane-new` is ten seconds.

## Impact

- Code: a `.workz.toml`, two scripts, the justfile's journey defaults
  and four `lane-*` recipes, the devtool's `lane` delegate, their pins,
  the ignore file's two lines. No product Go, no `web/src`, no
  migration, no route: the empty `web/src` diff is the proof that no
  pixel moves (A18), so the code review alone is owed.
- Specs: a new capability, `lane-workspaces`; one requirement modified
  in `journey-battery`, two in `ci-release`.
- Docs: `DEVELOPMENT.md` gains the lane workspaces; four skills and
  `AGENTS.md` change their words (lot 3, after the command works).
- Lots of ten files or fewer, in order: the config, the port and the
  recipes; the command and the dispatch; the words.
- Needs the owner once: the owner's checkout at
  `/home/tobias/git/burgdev/testorama` is the main worktree every Paseo
  workspace is cut from, and workz reads `.workz.toml` from there (a
  copy in a worktree is ignored: measured). It carries the file once
  `main` is fast-forwarded there.
- Not the small class (A20): it changes the lane law's words and the
  dispatch; the spec is reviewed before implementation (Opus round 1).

## For the owner's decision

One question (Q1): what "shared-DB" means. The owner's words are
"workz/shared-DB lane workspaces" and no record says more.

- (a) One seeded journey world, copied into each workspace: 0.16 s
  against 13 to 51 s for a fresh seed. In this change.
- (b) One Postgres server for all lanes, a database per lane: saves
  about 2 s per Postgres test, costs a helper change in 38 files and a
  server someone keeps running. Queued with its numbers.

The design answers (a) now and (b) from the queue: lanes run on SQLite,
and a focused run starts one or two containers. That is the lane's lean,
pending the owner's word. The lots do not wait for the answer; (b) would
be its own change.

The pull request flow's own decisions (when, drafts, who merges, the
branch protection) stay in its design.
