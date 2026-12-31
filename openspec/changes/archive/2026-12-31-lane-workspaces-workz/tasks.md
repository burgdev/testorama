# Tasks: lane-workspaces-workz

Three lots of ten files or fewer, landed in order and reviewed one by
one (the code review alone: the `web/src` diff is empty). The design's
section 6 names every cell and its mutants; test mechanics are the
implementer's. Implementers never commit. Nothing here installs: a
workspace's build is `dev web bundle`, its check `dev web types`. Logs
under the lane workspace's `_work/logs/`.

No lot changes a file under `web/`, so by the landing read's zones no
web gate is owed: no type check, no vitest, no journey. The gates of
every lot are `dev test <Focus> ./cmd/devtool`, `dev build`, `dev lint`
once at the end, `bash scripts/check-vocabulary.sh`, and
`node scripts/typos-count.mjs --max 2 --root .` (`dev typos` too when
`_typos.toml` changes).

## 0. Before the implementation

- [ ] 0.1 The spec review of record (AGENTS.md rule 2, A5), under
      `_work/briefs/`.
- [ ] 0.2 The measurements of the design's section 2 re-read at this
      change's base with the load named: a clone, a worktree, the two
      applies, one `workz sync --isolated --no-install`.
- [ ] 0.3 The owner's one step, asked for in the handoff: the checkout
      at `/home/tobias/git/burgdev/testorama` fast-forwarded to `main`
      once lot 1 is on it, so it carries `.workz.toml`. Lot 2's `new`
      refuses until then, by design. It is at the first commit today, so
      this fills the whole tree there.

## 1. Lot 1: the config, the port and the recipes (7 files)

Zone: `.workz.toml`, `.gitignore`, `scripts/lane-port.sh`,
`scripts/journey-shards.sh`, the justfile's `journey_port` and
`journey-world-seed` recipes,
`cmd/devtool/lane_port_test.go`, `DEVELOPMENT.md`.

- [ ] 1.1 `.workz.toml`: `[isolation]` with `base_port = 8960` and
      `port_range_size = 10`, its comment naming the ports it clears
      and that workz reads it from the main checkout.
- [ ] 1.2 `.gitignore`: `node_modules/` becomes `node_modules` (a link
      is ignored too); `/.env.local`.
- [ ] 1.3 `scripts/lane-port.sh`, red first: the managed block alone
      (`TestLanePortReadsTheManagedBlock`: a `PORT=` line outside the
      block is not trusted; nothing and exit 1 outside a workspace).
      Mutants: the markers ignored; the exit 0 outside.
- [ ] 1.4 The justfile's `journey_port`: `JOURNEY_PORT`, else the
      block's first port, else 8891. Pin: `just --evaluate journey_port`
      in a workspace with a block and without one
      (`TestJourneyPortDefaults`). Mutants: the default chain cut at
      either link. The fallback to 8891 sits inside the backtick: `just`
      evaluates it for every recipe, and a non-zero exit there fails
      them all. The pin also runs an unrelated recipe outside a
      workspace. The `journey-world-seed` recipe's body becomes
      `@JOURNEY_PORT={{ journey_port }} bash
      scripts/journey-world-seed.sh {{ args }}`; a cell in
      `lane_port_test.go` pins that in a workspace the recipe's script
      sees the block's first port. Mutant: the recipe's variable
      dropped.
- [ ] 1.5 `scripts/journey-shards.sh`: the base is the block's second
      port in a workspace (`TestJourneyShardsBase`, in
      `journey_shards_test.go`'s form). Mutant: the base left at 8901.
      In a workspace N is lowered to the ports left in the block and the
      line says so, pinned in the same cell. Mutant: N not lowered.
- [ ] 1.6 `DEVELOPMENT.md`: the first half of "The lane workspaces":
      the ports, the block, the two ignores, and the one command of
      the owner's that reaches lane servers (`workz reap --all`).
- [ ] 1.7 The gates of the lot; the handoff names each cell's red and
      green logs.

## 2. Lot 2: the command and the dispatch (8 files)

Zone: `scripts/lane-workspace.sh`, the justfile's `lane-*` recipes,
`cmd/devtool/registry.go`, `cmd/devtool/delegates.go`,
`cmd/devtool/lane_workspace_test.go`, `cmd/devtool/delegates_test.go`,
`cmd/devtool/help_test.go`, `DEVELOPMENT.md`.

- [ ] 2.1 `scripts/lane-workspace.sh provision`, red first
      (`TestLaneWorkspaceProvisionIsIdempotent`,
      `TestLaneWorkspaceWorldStaleIsALine`, with a fake `workz` that
      writes a managed block, logs its argv and answers the same block
      the second time, as the real one does). Mutants: a `sync`
      without `--isolated`; one without `--no-install`; a replaced
      world; the stale refusal made a failure. Also
      `TestLaneWorkspaceProvisionFailureIsNamed` (a fake `workz` that
      exits 1; a block above 9129), and a listener of the cell's own in
      the block, named and alive. Mutants: the exit code swallowed; the
      ceiling dropped; the listener not named.
- [ ] 2.2 `scripts/lane-workspace.sh new`: the checks first, then the
      Paseo CLI (`workspace create ... --json`), then `provision`
      (`TestLaneWorkspaceNewProvisions`,
      `TestLaneWorkspaceNewRefusesFirst`, with a fake `paseo`). The
      workspace's `git status --short` prints nothing. Mutants: a check
      moved after the create; a field missing from `_work/lane.json`;
      the link elsewhere. `TestLaneWorkspaceNewRefusesFirst` gains the
      existing branch and worktree, and a fake `paseo` that exits 1,
      where `provision` is not called; `TestLaneWorkspaceNewProvisions`
      gains a fake `paseo` that answers with `<change>-1`, and the
      line's base commit. Mutants: the branch check dropped; the
      read-back dropped; the commit not named; the create's exit code
      swallowed.
- [ ] 2.3 `scripts/lane-workspace.sh release` and `show`
      (`TestLaneWorkspaceReleaseNeverReaps`: a listener of the cell's
      own alive afterwards; the registry read after `done`). Mutants:
      `--no-reap` dropped; the existence check dropped. The same cell
      gains: a name with no entry; a live workspace switched to another
      branch; another worktree on the branch; an entry of another
      repository with the same branch, which stands; a merged branch
      deleted and another kept and named. Mutants: the path read from
      `git worktree list`; the repository's prefix dropped; the ancestor
      check dropped; the worktree check dropped.
- [ ] 2.4 `TestLaneWorkspaceScriptNeverCalls`: a text pin over
      `scripts/` and the justfile for `workz` followed by `reap`,
      `doctor`, `run` or `start`, and for a `sync` without
      `--no-install`. Mutant: one of them added, in the script or in
      another recipe.
- [ ] 2.5 The justfile's `lane-new`, `lane-provision`, `lane-release`
      and `lane-show` (group `setup`), each a line to the script;
      `dev lane <new|provision|release|show>` in the devtool's registry
      and delegates, its plan pinned in `delegates_test.go` and its
      name in `help_test.go`'s list.
- [ ] 2.6 `DEVELOPMENT.md`: the dispatch half of the section: the flow
      of the design's section 4, the brief's shorter shape, the
      landing in a workspace.
- [ ] 2.7 The gates of the lot. Only the master makes workspaces, so the
      master runs one real `just lane-new <throwaway>` on this box,
      archives it and releases it, and the handoff carries its output
      (tasks 2.8 to 2.10). Until 0.3 is done the handoff names the
      refusal instead, and 2.8 to 2.10 stay owed by the first `lane-new`
      after it.
- [ ] 2.8 The handoff shows the measured wall of the real `just
      lane-new`, and of `paseo workspace create` inside it.
- [ ] 2.9 The handoff shows the exact fields of the `--json` answer of
      `paseo workspace create`. `provision` reads the id from `paseo
      workspace ls --json --background` (the list omits background
      workspaces without the flag): an entry's `cwd` names the path and
      its `workspaceId` the id, and the handoff shows one entry.
- [ ] 2.10 The handoff names what `workz sync` printed, its `copied`
      list included: whether the owner's checkout holds env files that
      it copies.

## 3. Lot 3: the words (6 files), in the first lane workspace

This lot is the pilot: it runs in a lane workspace made by lot 2's
command. Zone: the four lane skills, `AGENTS.md`, `DEVELOPMENT.md`.

- [ ] 3.1 `.agents/skills/lane-worker/SKILL.md`: the workspace replaces
      the clone (the layout, the link rule, the logs under `_work/`),
      and the law that a lane in a Paseo worktree never commits,
      stashes, fetches, prunes, deletes or checks out a branch, or
      creates a worktree.
- [ ] 3.2 `.agents/skills/lane-master/SKILL.md`: step 3's clone layout
      becomes `just lane-new`; the dispatch through the workspace id;
      the landing from the workspace; the evidence copied out, then the
      archive (never forced past an uncommitted file), then the release
      of the lot's and the landing's workspace; the seeds made in the
      landing workspace; the snapshot remade by a landing at half the
      bound (`just journey-clean`, then `just journey-world-seed make`);
      and the words of 3.4's bracket: the agent-wide instruction to
      commit and push the lane's branch does not apply, the master
      lands, and the master alone makes workspaces, through `just
      lane-new`.
- [ ] 3.3 `.agents/skills/lane-code-reviewer/SKILL.md` and
      `lane-ui-reviewer/SKILL.md`: the workspace's `_work` is what a
      review reads; the builds stay `dev web bundle`.
- [ ] 3.4 `AGENTS.md` A1's sentence: the bracket after "until it is
      installed, lanes run in bypass mode" becomes, in these words:
      "(they work in the Paseo worktree workspace that `just lane-new`
      made for the change; the master's worktree is read-only for them
      by rule; in either, the agent-wide instruction to commit and push
      the lane's branch does not apply: the master lands; and the master
      alone makes workspaces, through `just lane-new`)". No other law
      moves; the owner's rulings stay theirs.
- [ ] 3.5 `DEVELOPMENT.md`: the remaining clone sentences of "The lane
      caches" name a tree (a clone's or a workspace's).
- [ ] 3.6 The gates of the lot; the vocabulary gate over the skills.

The pilot's note (tasks 2.8 to 2.10; the readings are the design's section
2.5):

- 2.8: the real `just lane-new` took 6.5 s by its own line (about 7 s
  wall). `paseo workspace create` inside it was not timed: unmeasured (at
  most the 6.5 s).
- 2.9: one entry of `paseo workspace ls --json --background` is shown; the
  fields of `paseo workspace create --json` were not captured: unmeasured.
  Another `just lane-new` captures neither, since the command prints
  neither: they close by a create run by hand, or stay unmeasured.
- 2.10: what `workz sync` printed was not captured; the owner's checkout
  holds no env file, so it copied none.
- The type seed: none for this clone, so the first check is full.
- Queue line: the allocator reads no listener (the design's risk 1; this
  block came with a server on 8961). A lane whose block holds another's
  listener passes over it with `JOURNEY_PORT` (the shards:
  `JOURNEY_SHARD_PORT`) and kills nothing.

## 4. The switch (the master's, outside the tree)

- [ ] 4.1 `gen-impl.sh` calls `just lane-new <change>` and the brief
      carries the workspace instead of a clone; `queue-dispatch.sh`
      passes the workspace id; the spec lane, the implementation lane
      and its fix rounds run in the one workspace of the change.
- [ ] 4.2 `landing-check.sh`, `journey-probe.sh` and
      `journey-probe-pair.sh` run in a landing workspace made by the
      same command; the type seed's `make` runs there, and the world's
      pair (`just journey-clean`, then `just journey-world-seed make`).
- [ ] 4.3 The first landing under the flow copies the evidence out,
      archives the workspace and runs `just lane-release`; the ledger
      line names both.
- [ ] 4.4 `add-lane-plugin`, `shared-postgres-server-tests` and
      `pr-flow` are queued as issues with this design's numbers (the
      design's section 9).
