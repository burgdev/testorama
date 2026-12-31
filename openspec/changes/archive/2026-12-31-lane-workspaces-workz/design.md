# Design: lane workspaces through workz

## 1. The answer in short

A lane's workspace becomes a Paseo worktree workspace on the change's
own branch, provisioned by one command: the shared install linked, the
type check's seed and the journey world copied in, and a block of ten
ports that the journey recipes use by default. workz owns the port
blocks and their registry; Paseo owns the worktree's life; two scripts
of ours bind them to the repository's seeds, laws and recipes.

Creating the tree was never the cost: a clone and a worktree both take
about two seconds here. What the change buys is elsewhere: a server
that cannot sit on another lane's port, a tree that lives until its
change lands, and a branch that the pull request flow can push as it
is.

## 2. What was measured

Logs under `~/.tmp-ci/workz-spec-logs/` (load 5 to 8, other lanes
running; workz 0.15.0, Paseo 0.23.2, just 1.40.0, Docker 29.10.2).

### 2.1 The lane tree today

| Fact | Reading |
| --- | --- |
| `git clone` of the master's worktree (`landing-check.sh`'s form) | 1.6 to 2.1 s; 6,729 files, a 275 MB object store (hardlinked to the repository's) |
| `git clone --reference` (`gen-impl.sh`'s form) | 2.1 s |
| `git worktree add` of a new branch | 1.8 to 1.9 s; 6,101 files, 133 MB |
| the shared install | 715 MB in 44,260 files, in the master's worktree; the owner's checkout holds none |
| the journey default port 8891 | three lanes' servers live on 8941, 8951 and 8963 while this was read |
| the scratch root | 2,655 entries, 192 of them lane directories; `cleanup.sh` removes any untouched for 12 hours |

### 2.2 workz on this repository (a probe under the scratch root, removed after)

| Fact | Reading |
| --- | --- |
| `workz sync --isolated --no-install --json` | 0.03 s; writes a block of ten ports into a managed block of `.env.local` and one entry into `~/.config/workz/ports.json` |
| the allocator | takes the lowest free block from the base; it IGNORES live listeners (it handed out 8940 to 8949 over a foreign server on 8941, with no warning) |
| the base port | `[isolation] base_port` in `.workz.toml` (the file's name; `workz` reports `no .workz.toml (using defaults)` without it), read from the MAIN checkout only (a copy in the worktree changed nothing) |
| env files | copies `.env*` and the like from the main checkout (this repository tracks none; whether the owner's checkout holds any is read at lot 2) and writes the managed block of `.env.local`: the port record |
| `workz reap --dry-run` | named the foreign server on 8941 as the kill target of that block: a reap reaches ANY listener in a block |
| `workz done --no-reap --no-compose-down --force` | released the registry entry; printed `worktree directory already gone` while the directory stood (the probe's worktrees, like Paseo's, were not where `workz start` puts its own) |
| `workz doctor` | did not end in 60 s: one `lsof` per port of every allocation in the global registry (207 allocations, 2,070 ports); its full time is not measured |
| `workz sync` without `--no-install` | installed nothing: the lockfile is under `web/`, which its root-level detection does not see |
| `.workz.toml`'s `post_start` hook | runs under `workz start` only; `sync` never runs it |
| `symlink_add = ["web/node_modules"]` | links from the MAIN checkout's path; with none there, nothing |
| `node_modules = "clone"` | not tried: ext4 has no reflink, and workz says it then falls back to a full copy (715 MB a workspace) |

### 2.3 The seeds

| Fact | Reading |
| --- | --- |
| `web-types-seed.sh apply` | 0.06 s (measured on the no-seed path: a copy is two cache files) |
| the type seed's key | the relative path from `web/` to the install: the two archives on record fit `~/.tmp-ci/<name>`; a Paseo worktree (`/home/tobias/.paseo/worktrees/<id>/<slug>`) is a third key with NO seed on record |
| `journey-world-seed.sh apply` | 0.07 s to refuse (measured: 39 h old against the 24 h bound), so a lane seeds fresh (12.8 s warm, 51 s cold: the records); 0.16 s for an apply (the record of Dec 28) |
| `just` with `set dotenv-load` | rejected: with no file it searched the parent directories and loaded an unrelated `.env.local`; one odd line fails every recipe |

### 2.4 The Postgres leg

The server tests reach the Postgres dialect through testcontainers: 40
calls of `postgres.Run` in 38 files, one container per gated test, a
skip with `docker/Postgres unavailable` where Docker is absent (the
`pg-skip-guard` refuses a silent skip in CI). A container is 1.9 to 2.3
s on this box. CI's `e2e-pg-s3` job owns two containers of its own on
8951 to 8953. `createdb` is not on PATH; the lanes' world is SQLite.

The design reads "shared-DB" as the journey world: one seeded world per
landing, copied into each workspace in 0.16 s (the record of Dec 28). A
Postgres server shared by the gated tests (a database per test from a
template) would save about 2 s per gated test and needs a helper change
in 38 files and a server someone keeps running: it returns to the queue,
with these numbers. This is the lane's lean, pending the owner's word
(the proposal's question); the lots do not wait for it.

### 2.5 The pilot: one real `just lane-new` (2026-12-31)

Run by the master from the owner's checkout, with `origin/main` as the base;
the log is `~/.tmp-ci/master-logs/lane-new/pilot-1130.log`.

| Fact | Reading |
| --- | --- |
| the wall | 6.5 s by the command's own line, about 7 s from outside (the aim: ten); the create inside it was not timed on its own |
| the create's `--json` answer | not captured: the command prints none of it; it got the workspace's path from it (directly, or by its id through the list) and went on |
| one entry of `paseo workspace ls --json --background` | `workspaceId`, `project`, `name`, `isolation`, `status`, `cwd`, `background` (false for this one) |
| the record, `_work/lane.json` | `change`, `workspace_id`, `path`, `port`, `port_end`, `shared_web_modules`, `provisioned_at` |
| the block | 8960 to 8969, with a listener already on 8961 (another lane's server): named, not signalled |
| `workz sync`'s output | not captured, `copied` included; the owner's checkout holds no `.env*` file and the workspace only the `.env.local` workz wrote, so nothing was copied |
| `.env.local`'s managed block | `PORT`, `PORT_END`, `DB_NAME`, `DATABASE_URL`, `COMPOSE_PROJECT_NAME`, `REDIS_URL` (on 8961); the repository reads `PORT` and `PORT_END` alone |
| the type seed | none for this clone: the first check is full |
| the journey world | applied from a snapshot of `72de22f0`: 20 testruns, 22 files |

## 3. What workz replaces, what it cannot, what is refused

Replaced: the hand-picked port (a block per workspace, in a registry the
owner can read with `workz status` and `workz preview`); the workspace's
record of its own isolation (`.env.local`'s managed block).

Ours, and staying ours: the install link (the main checkout holds no
install; workz links from there), the type check's seed, the journey
world, the compile slot, the dispatch, the life of the tree (Paseo's).

Refused by design: `workz start` (Paseo places the worktrees; `start`
would cut them beside the owner's checkout and is the only caller of
the `post_start` hook), `workz run` (our recipes start servers under
`wait-own-server.sh`'s check), `reap` and `doctor` (above), `--create-db`
(no local Postgres; nothing to isolate), `node_modules = "clone"`,
`dotenv-load` in the justfile.

## 4. The flow

```
the master: just lane-new <change>            = scripts/lane-workspace.sh new <change>
  |
  |-- checks first (fail-closed, nothing made): workz, paseo and git on PATH;
  |     the shared install found (TESTORAMA_SHARED_WEB_MODULES, else the first
  |     worktree in `git worktree list` whose web/node_modules is a real install);
  |     the main checkout's .workz.toml holds [isolation];
  |     no local branch <change> and no worktree of that name
  |-- paseo workspace create --json --isolation worktree --mode branch-off
  |       --new-branch <change> --base origin/main --worktree-slug <change>
  |     -> { workspaceId, cwd }                       (owner: Paseo; ~2 s of worktree;
  |        the fields are read at lot 2; Paseo fetches the base first, 15 s at
  |        most, and takes the cached ref when the fetch fails)
  |-- read back: the branch is <change>, HEAD is the base's commit (resolved
  |     after the create); else non-zero, naming the workspace and its cure
  |-- provision <cwd>                                 (owner: scripts/lane-workspace.sh)
  |     |   a failed step: non-zero, naming the step, the id, the path and
  |     |   `just lane-provision <path>`; the id is read from Paseo by the path
  |     |-- workz sync --isolated --no-install --json <cwd>   0.03 s (owner: workz)
  |     |     the block ends at 9129 or below; a listener in it is named
  |     |-- ln -s <shared install> <cwd>/web/node_modules     (ours)
  |     |-- scripts/web-types-seed.sh apply <cwd>             (ours, 0.06 s)
  |     |-- scripts/journey-world-seed.sh apply <cwd>         (ours, 0.16 s; a refusal
  |     |                                                   is one line, never a failure)
  |     |-- mkdir _work/logs; write _work/lane.json          (the record)
  |-- one line: the workspace id, the path, the port block, the base's commit,
  |     the seconds
  v
create_agent({ workspaceId, initialPrompt, settings: { modeId: "auto" } })
  or paseo run --workspace <id> ...                 (owner: the master)
  the lane's cwd is the worktree; `just` and `./devtool` run there; the recipes
  read the port block through scripts/lane-port.sh
  |
  v  reviewers read <cwd>/_work and `git --no-optional-locks -C <cwd>`; the
  |  implementer is parked there (A7) until the change lands
  v
the landing: the master commits by pathspec IN the workspace (branch <change>);
  the read by zone runs there when the merged tree is the tested tip, else in a
  landing workspace (just lane-new <change>-landing <commit>);
  the landing train makes the type seed there (the lanes' layout) and, when the
  newest snapshot is older than half the bound, remakes the world after the
  landing's own journeys: just journey-clean, then just journey-world-seed make
  v
the master copies out the evidence that the ledger or the pull request names
  v
archive_workspace(<id>) -> Paseo removes the worktree   (owner: the master)
  Paseo refuses with its warnings when files are uncommitted or an agent runs;
  the master reads them and never forces past an uncommitted file
just lane-release <change>        (ours; the lot's workspace and the landing's)
  |-- the path from workz's registry: this repository's entry whose branch is
  |     <change>; no entry: non-zero
  |-- refused while that path exists, or a worktree on disk has <change> out
  |-- workz done --no-reap --no-compose-down --force <change>, from the main
  |     checkout; then the registry is read: the entry must be gone (owner: workz)
  |-- the local branch deleted when its tip is an ancestor of origin/main,
  |     else kept and named
```

| Script | Owner | Changed in |
| --- | --- | --- |
| `scripts/lane-port.sh` | this change: the block's first port from the managed block, nothing elsewhere | lot 1 |
| `scripts/lane-workspace.sh` | this change: `new`, `provision`, `release`, `show`; the only caller of workz and of the paseo CLI | lot 2 |
| `scripts/web-types-seed.sh`, `scripts/journey-world-seed.sh` | the scripts as they are; the world's recipe passes the port (lot 1) | the recipe alone, lot 1 |
| `justfile` | the journey defaults and the four `lane-*` recipes | lots 1 and 2 |
| `cmd/devtool` | `dev lane <new|provision|release|show>`: a delegate, under the compile budget | lot 2 |
| the master's helpers (outside the tree) | `gen-impl.sh` calls `just lane-new`; `queue-dispatch.sh` passes the workspace id; `landing-check.sh`, `journey-probe.sh`, `journey-probe-pair.sh` run in a landing workspace; `cleanup.sh` unchanged | the switch |

## 5. The lots, their order and their zones

1. **The config, the port and the recipes (7 files).** `.workz.toml`
   (new: `[isolation] base_port = 8960`, `port_range_size = 10`);
   `.gitignore` (`node_modules/` becomes `node_modules`, so a link is
   ignored; `/.env.local`); `scripts/lane-port.sh` (new); the
   `justfile`'s `journey_port` default (`JOURNEY_PORT`, else the
   workspace's port, else 8891) and the port `journey-world-seed`'s
   recipe hands its script; `scripts/journey-shards.sh` (its base is the
   block's second port in a workspace, 8901 elsewhere, and N no more
   than the block's ports left); `cmd/devtool/lane_port_test.go` (new);
   `DEVELOPMENT.md` (the section's first half). A lane or the owner can
   use the ports from this lot on: a workspace made by hand and `workz
   sync` run by hand.
2. **The command and the dispatch (8 files).** `scripts/lane-workspace.sh`
   (new); the `justfile`'s `lane-new`, `lane-provision`, `lane-release`,
   `lane-show` (group `setup`); `cmd/devtool/registry.go` and
   `delegates.go` (`dev lane`); `cmd/devtool/lane_workspace_test.go`
   (new), `delegates_test.go` and `help_test.go` (the command's name
   in its list); `DEVELOPMENT.md` (the dispatch). The master's helpers
   follow at the switch, outside the tree.
3. **The words (6 files).** `.agents/skills/lane-worker/SKILL.md`,
   `lane-master/SKILL.md`, `lane-code-reviewer/SKILL.md`,
   `lane-ui-reviewer/SKILL.md`, `AGENTS.md` (A1's sentence), and the
   remaining clone sentences of `DEVELOPMENT.md`.

The lots land in that order and are reviewed one by one (the code
review alone: the `web/src` diff is empty). Lot 3 waits for lot 2's
first real workspace.

## 6. The acceptance

Cells live in `cmd/devtool` (the scripts' pins, as `journey_world_seed_test.go`
and `web_types_seed_test.go` pin theirs); the mechanics are the
implementer's.

| Behaviour | Cell pins | Reds under |
| --- | --- | --- |
| `new` makes a workspace whose link resolves to the shared install, whose `.env.local` holds a block of ten, whose `_work/lane.json` names the change, the workspace id, the path, the ports and the install, and whose `git status --short` prints nothing; its line names the base's commit, and a listener in the block is named and lives | `TestLaneWorkspaceNewProvisions` (fake `paseo`, `workz` and install under a scratch root) | a `--isolated` dropped; an `--no-install` dropped; the link elsewhere; a field missing; a file not ignored; the commit not named; the listener not named |
| a tree Paseo made on `<change>-1` ends non-zero, named, unprovisioned | `TestLaneWorkspaceNewProvisions` (a fake `paseo` that answers with `<change>-1`) | the read-back dropped |
| the checks come first: with no install, no `.workz.toml` at the main checkout, no workz or no paseo, or a local branch or worktree of the name, nothing is made and the cure is named | `TestLaneWorkspaceNewRefusesFirst` | a check moved after the create (the fake paseo was called); the branch check dropped |
| the Paseo CLI exits non-zero at the create: `new` ends non-zero with its line and runs no step of `provision` | `TestLaneWorkspaceNewRefusesFirst` (a fake `paseo` that exits 1) | the exit code swallowed; `provision` called |
| a failure after the create is non-zero and names the step, the id, the path and the cure; a block above 9129 fails and names `just lane-release` | `TestLaneWorkspaceProvisionFailureIsNamed` (a fake `workz` that exits 1) | the exit code swallowed; a success line printed; the ceiling dropped |
| `provision` twice changes nothing that is there | `TestLaneWorkspaceProvisionIsIdempotent` | a replaced world or cache; a replaced link; a moved block |
| a stale or missing snapshot is one line and exit 0, with no world | `TestLaneWorkspaceWorldStaleIsALine` | a refusal as a failure; a world half-copied |
| `lane-port.sh` reads the managed block only; nothing elsewhere | `TestLanePortReadsTheManagedBlock`, and `just --evaluate journey_port` in a workspace prints the block's port, outside it 8891, where an unrelated recipe still runs | a `PORT=` line outside the block trusted; the default lost; the fallback outside the backtick |
| in a workspace the world recipe's script sees the block's first port | a cell in `lane_port_test.go` | the recipe's variable dropped |
| the shards' base is the block's second port in a workspace, and N is no more than the ports left in the block, with a line saying so | `TestJourneyShardsBase` (`journey_shards_test.go`'s form) | the base left at 8901; N not lowered |
| `release` is refused while the registry's path exists or a worktree on disk has the branch out; with no entry it is non-zero and calls nothing; after, `workz done` runs with `--no-reap --no-compose-down --force`, the entry is verified gone, a listener in the block is alive, a merged branch is deleted, another is kept and named; another repository's entry of the same branch stands | `TestLaneWorkspaceReleaseNeverReaps` (a listener the cell starts itself) | `--no-reap` dropped; the existence check dropped; the registry not read; the path read from `git worktree list`; the repository's prefix dropped; the ancestor check dropped; the worktree check dropped |
| the flow never calls `reap`, `doctor`, `run` or `start`, nor `sync` without `--no-install` | `TestLaneWorkspaceScriptNeverCalls`: a text pin over `scripts/` and the justfile for `workz` followed by `reap`, `doctor`, `run` or `start`, and for a `sync` without `--no-install` (the `vocabulary_gate_test.go` form) | one of them added, in the script or in another recipe |

Lot 2's handoff carries, from one real `just lane-new` that the master
runs: the wall on this box (the target: ten seconds), the fields of
`paseo workspace create --json`, one entry of `paseo workspace ls --json
--background`, and what `workz sync` printed, `copied` included.

## 7. The landing inside the flow

- **The one-build law's home is `_work/`.** The lot's logs
  (`dev --json` results, the type check's log, the mutants), the
  evidence pair's manifest and shots live under the workspace's
  `_work/`, which `fix-repo-layout` already ignores and where the
  evidence scripts already write. The built bundle, the binaries and
  the world stay where the recipes put them (`web/dist`, `bin/`,
  `.journey/`), all ignored. Reviewers read; the implementer is parked
  there until the landing (A7).
- **The read by zone** (`ruling-1228-landing-read-by-zone.md`) is
  unchanged in its zones. It runs in the lot's workspace when the
  merged tree is the tested tip; otherwise in a landing workspace made
  by the same command, provisioned the same way, its type check
  starting from the implementer's caches (`web-types-seed.sh apply
  <landing> <lot>`). A workspace never installs: its build is `dev web
  bundle`, its check `dev web types`; the battery with an install stays
  CI's and the quiet window's.
- **The seeds are made there.** The landing train runs
  `web-types-seed.sh make` in the landing workspace at the landed commit
  (the lanes' layout, so the lanes' key) and, when the newest snapshot
  is older than 12 hours, after the landing's own journeys `just
  journey-clean`, then `just journey-world-seed make`, since `make`
  refuses a tree that holds a world and the provisioning put one there.
  Until the first such `make`, a new workspace's first type check is
  full: the transition says so in its handoff.
- **`workz done` only at the landing**, and only for the registry.

## 8. The risks

1. **The pool against the journey ports.** The base is 8960: above the
   journey default (8891), the shards (8901), the DAST server (8903) and
   the Postgres and S3 leg's band (8951 to 8959), and clear of the demo
   (8670) and the owner's pool (3000 to 5449). The evidence pairs' bands
   start at 9130 (9130 to 9149, 9180 to 9199) and the viewer-cookie
   world is 9221 and 9222, so 17 blocks fit; `provision` fails on a
   block that ends above 9129 and names `just lane-release`. A second
   `sync` keeps a workspace's block (workz's `setup_isolation` reuses
   the registry's entry for the branch), so the release frees the
   landed workspaces' blocks and the workspace that took the high block
   is archived, released and made anew: `lane-provision` alone moves no
   block. The allocator ignores listeners (measured), so
   `wait-own-server.sh` stays
   the guard of every serve and `JOURNEY_PORT` still overrides.
2. **A reap kills a lane's server.** `reap`, `done` without
   `--no-reap` and `doctor --fix` reach any listener in a block
   (measured). The script passes `--no-reap --no-compose-down` always,
   never calls `reap` or `doctor`, and a pin holds it. The owner's own
   `workz reap --all` is the one command outside this change that
   reaches lane servers: it is named in `DEVELOPMENT.md`.
3. **The install on another filesystem.** The store, the install and
   the worktrees are on `/home` (ext4): a link crosses filesystems
   anyway; only a clone or copy would not. A workspace elsewhere keeps
   working through the link.
4. **The Paseo plugin's permission answer (A1).** Lanes run in bypass
   mode until the plugin answers; a workspace changes nothing there.
   The plugin's `worktree.create.after` hook (30 seconds at most; the
   provisioning is under a second) can call `provision` for workspaces
   made from Paseo's own screen: queued as `add-lane-plugin`.
5. **The seed's key is the layout.** Workspaces have one layout, so one
   seed serves them once it is made there (section 7). A re-created
   master's worktree moves the install and the key with it: one `make`
   per move, by the landing train.
6. **`.workz.toml` lives in the owner's checkout.** Until it is pulled
   there, `lane-new` refuses and names the one command. No default
   base port is invented: the owner's pool is not ours to share.
7. **`workz doctor` is unusable here**: never in the flow.
8. **Two instructions meet in a Paseo worktree.** The agent-wide
   `AGENTS.md` says a worktree workspace's branch is the lane's, to
   commit and push as it is; the pipeline law says implementers never
   commit. Lot 3 writes the winner into both lane skills: the master
   lands. The same instruction forbids another worktree: the master
   alone makes workspaces, through `just lane-new`. A lane also never
   stashes, fetches, prunes, deletes or checks out a branch in its
   workspace: the stash and the refs are the repository's.

## 9. What returns to the queue

- `add-lane-plugin`: the Paseo plugin (`worktree.create.after` calls
  `provision`; A1's allowlist answers permissions). Or a `paseo.json`
  whose `worktree.setup` calls `provision`, with no plugin to install:
  weigh it first; its risk is that it runs for every worktree of the
  repository.
- `shared-postgres-server-tests`: one Postgres for the gated tests (a
  database from a template per test; 40 calls in 38 files; a container
  is about 2 s today). Pending the owner's word on Q1.
- `pr-flow`: the pull request flow of Dec 24, on these workspaces. Three
  gaps for it: a squash merge leaves the branch's tip outside
  `origin/main`, so the release keeps the branch, and there the merged
  pull request must be the proof; Paseo cuts the branch with
  `--no-track`, so the first push sets the upstream; Paseo's
  `autoArchiveAfterMerge` (off by default, not set here) would archive
  at the merge, before the evidence is copied out and before
  `lane-release`: it stays off.
- An install in the owner's checkout, so workz's own `symlink_add` does
  the link and `TESTORAMA_SHARED_WEB_MODULES` retires: the owner's.

## 10. The rulings

- **R1 The block over a hand-picked port**, for the incidents of
  Dec 8 and Dec 9 (eleven and six stale servers, the port collisions).
- **R2 The registry is workz's; the directory is Paseo's.** `done` is
  called for its registry release only, after the archive: measured, it
  did not remove a directory here. The release reads the path and the
  branch from that registry, since git no longer lists an archived tree.
- **R3 `_work/`, not a new `.work/`**: the brief's `.work/` is the
  tree's ignored `_work/` (fix-repo-layout, R-RL1); a second directory
  would split the evidence.
- **R4 8960, ten ports**: a band clear of every fixed port of the
  repository (the demo, the journey default, the shards, the Postgres
  and S3 leg, the viewer-cookie world) and of the owner's pool, with 17
  blocks below the evidence pairs' bands.
- **R5 Fail-closed**: what can be checked is checked before the create;
  a later failure ends non-zero and names the workspace and its cure.
- **R6 Clones stay for what they are**: CI, a cold contributor, the
  master's own checks in its worktree; `landing-check.sh` moves to a
  landing workspace at the switch.
