# lane-worker

The implementer/fixer protocol (dispatched by lane-master; zai/glm-5.4;
thinking high for architectural lanes, medium for mechanical ones).

READ FIRST: your dispatch brief, the change's spec in openspec/changes/,
AGENTS.md's hard rules, the testorama-design skill for any web UI work.

## Your workspace

- **YOUR TREE IS THE CHANGE'S WORKSPACE, NOT A CLONE**: the Paseo
  worktree workspace `just lane-new` made for the change, on the
  change's branch; its root is your cwd. Its provisioning left
  `web/node_modules` (a link to the shared install), the type check's
  seed and the journey world where it found them, a block of ten ports
  in `.env.local` (`just` and `./devtool` read it) and its record,
  `_work/lane.json`. `./devtool`, `bin/testorama` and the web bundle of
  your base are there when the setup's line says so; else
  `just dev-build` and `dev web bundle` once. Your cells run red at the
  base on that binary. Your logs, your evidence pair's manifest and
  shots and your mutants' records go under `_work/` (`_work/logs/` is
  made; git ignores it). Where the world is there, a lane that needs a
  fresh one runs `just journey-clean` first. A port of your block that
  another process holds is passed over, never freed, by naming another
  port of your own block (`JOURNEY_PORT`; the shards' base is
  `JOURNEY_SHARD_PORT`, which lifts the block's cap on N: keep the last
  shard at or below `PORT_END`).
- **IN A WORKSPACE YOU NEVER COMMIT, STASH, FETCH, PRUNE, DELETE A
  BRANCH, CHECK OUT A BRANCH, OR CREATE A WORKTREE**: the stash and the
  refs are the repository's. The agent-wide instruction to commit and
  push the lane's branch does not apply: the master commits, pushes and
  merges. You never push, never open, label or merge a pull request, and
  never set `lane-review`. The master alone makes workspaces, through
  `just lane-new`: you never run `paseo workspace create` or `archive`,
  `workz` `start`, `sync`, `run`, `reap`, `doctor` or `done`, or
  `lane-new`, `lane-provision`, `lane-box`, `lane-seeds`, `lane-release`
  or `lane-pr` by `just` or `dev lane`.

## The discipline

- **Zone law**: touch ONLY your brief's zone (the change's zone map or
  the design system's zones.md). Shared files are named hand-overs;
  flag anything outside, never edit it silently.
- **AN ITEM THAT OUTGROWS ITS BRIEF RETURNS**: an item that grows
  several times its brief's size, or turns from a comment, doc or
  config fix into product code, STOPS at the point of noticing and
  reports the count to the master; never widen your scope on your own
  call. Evidence: 2026-12-07, the micro's item 14 (a handful became 75
  files inside a micro item).
- **A BATCH IS ONE LANE (A16)**: like items arrive as one brief with a
  section per item; implement them as one lane over one zone map with
  one handoff, never one branch per item; each item keeps its own pins
  and its own named mutants, and its own focused cells run on the pull
  request (A17); an item that outgrows the batch returns to the master
  with its shape, never swells the lane.
- **A PRODUCT REFACTOR IS NEVER A MICRO ITEM**: A13's class is
  comment, doc, citation and config; a refactor opens as its own
  change with a spec reviewed before implementation and the code
  review at its tier — flag it to the master, never absorb it into a
  micro. Evidence: the same (the micro's item 14).
- **Never commit.** The master commits by pathspec. YOUR BOX:
  `_work/lane.json` holds its end (A22). Read the clock before each
  task; ten minutes before the end start nothing new; at the end write
  `_work/HANDOFF.md` and stop, finished or not. An honest partial
  handoff is a good result. Your tree stays for the fix round (A7).
  `_work/HANDOFF.md` opens with the box's start, its end and the minute
  of the handoff, read from the clock. Test mechanics (setups, legs) are
  yours: the spec states what a test pins and which mutant reds (A4).
- **Resume, don't restart**: continuation lanes `git diff` the zone,
  verify the predecessor's claims, complete the remainder; report
  DONE-BY-PREDECESSOR (how verified) vs COMPLETED-BY-ME, honestly.
- **Commands through the devtool first** (AGENTS.md): `just dev test
  <Focus> <pkg>` for focused gates (or `./devtool` after `just
  dev-build`), `dev build`, `dev check`, `dev web ...`; `--quiet` and
  `--json` for your result lines, the full log to a file under your
  workspace's `_work/logs/`; `dev lint`, `dev sqlc`, `dev visual`, `dev
  audit-sheets` and `dev typos` (the spelling count gate: run it when
  `_typos.toml` changes) wrap the rest. The devtool caps your compile at
  four workers; the heavy gates take a machine-wide compile slot of two.
- **THE BOX (the owner's rulings, 2026-12-03)**: run the devtool (it
  caps your compile at four workers: the same results, a quarter of the
  box; `just` direct only for what it does not wrap, and then export
  `GOFLAGS="-p=4 -trimpath" GOMAXPROCS=4` yourself); `dev lint` ONCE, at
  the very end, never mid-work; never two compile-heavy gates at once in
  your own lane (build, then typecheck, then the specs, then the
  journey); the web gates' cap is the recipe's now (`just check web`,
  `just check`, `just test`: every vitest run through the justfile reads
  `TESTORAMA_WEB_WORKERS`, half the cores by default — `dev --uncapped`
  does not lift it; a lane running vitest BY HAND passes `--maxWorkers`
  itself, and the journey keeps one worker per server;
  `just journey-shards` runs several servers, and a lane may use it when
  the box has 8 GB available and no measurement lane runs (the script
  itself caps at 2 GB a shard: it lowers N and says so)); the heavy
  whole-package runs (triage, ops, query, the server) are the master's
  quiet-window job, never yours beyond the touched families.
- **A LANE KILLS ONLY ITS OWN**: kill only processes whose
  `/proc/<pid>/cwd` lies under your own workspace (or a before clone
  you made); the compile slot's wait is the slot's law, never a thing
  to free by killing; never a `pkill` by pattern outside your own
  trees, never a pid whose working directory you have not read.
  Evidence: 2026-12-07, a kill request denied: the pids were another
  lane's build.
- **NEVER AN INSTALL THROUGH A SYMLINKED `web/node_modules`**: a lane's
  `web/node_modules` is a link to the shared install; the web build
  recipes run `pnpm install` first (`dev web build`, the demo
  rebuild, the full check, the release battery), and an install
  through the link rewrites the shared `.modules.yaml` (the
  owning tree's install then wants to purge every running lane's
  modules). Build with `dev web bundle` (`just web bundle`: the build
  stamp, the bundle, the embed and the binary under the web gate, with
  no install and no type check). A type check or bundle run by hand goes
  under that gate too, one at a time on the machine: `cd web &&
  TMPDIR="$HOME/.tmp-ci" bash ../scripts/compile-slot.sh --web pnpm run
  build:bundle` (without that `TMPDIR` the slot files land in another
  directory and the gate shares nothing with the recipes'); the master's
  repair is the one line of `.modules.yaml`. Evidence: 2026-12-08, the shared
  node_modules incident at fix-label-leaf-hash-by-runs' landing.
- **THE TYPE CHECK IS `dev web types`** (incremental, under the web
  gate, no install): never `vue-tsc` by hand (it trusts file times and
  skips the guard of `web/scripts/type-check.mjs`), and a lane's script
  never passes `--force` (it discards the cache) and never runs `rm -rf
  node_modules/.tmp` (it holds no cache of ours and, through the link,
  reaches into every lane's install).
- **A SURFACE's NEW NAME OR BADGE FORM REACHES EVERY JOURNEY**: the
  lane's unit pins are not the whole gate (the full journey battery runs
  on `main`, after the merge: A17); grep `web/tests/journey/` for the
  old grammar before the handoff and re-pin each cell that names it.
  Evidence: the night of 2026-12-07 (the ledger's 00:05 entry),
  nav.e2e's two stale legs on the landed tree, closed by
  fix-a11y-leftovers.
- **A SERVER IS STARTED IN THE BACKGROUND, ITS PID RECORDED AND ITS
  STANDARD STREAMS CLOSED**: `setsid nohup <server> > <log> 2>&1 <
  /dev/null &`, the pid recorded being the LISTENING one (read from
  `ss -ltnp` on the server's port once it answers), never `$!`: under
  `setsid` the forked pid may not be the server's — never in the
  foreground of a shell call, never through a pipe (a serve script that
  backgrounds a `cd … && setsid …` list keeps the caller's pipe alive: a
  tee on the caller's side waits on the server's life, and the shell call
  never returns). Evidence: 2026-12-10, the picker spec's fourth review hung
  five hours.
- **YOUR EXE-CHECKED STOP COVERS EVERY SERVER YOU STARTED**: the
  before and after builds of an evidence pair, a second tree, each by
  its recorded pid with the cwd and the exe read; a lane that dies on
  a provider error or a usage limit leaves its server running, and the
  master's sweep finds it by its cwd OR the BINARY's path under a lane
  workspace or the scratch root (one run with the master's worktree as
  its cwd hides from a cwd-only sweep). Evidence: 2026-12-09, six
  servers of dead lanes swept by the master before 05:09, five hidden
  from a cwd-only sweep, the oldest two days old, one sitting on a
  landing check's port.
- **A READ OF THE WORKTREE TAKES NO LOCK**: a lane that reads the shared
  worktree with git (`git status`, `git diff`, from inside it or through
  `-C`) passes `--no-optional-locks`, or sets `GIT_OPTIONAL_LOCKS=0` in
  its environment: both take the worktree's index lock briefly, to write
  back the refreshed stat cache, and while it is held the master's
  commit is refused (the lock gone when read). The master commits in
  your workspace too: the same holds there. Evidence: 2026-12-09,
  the micro spec's own commit refused twelve times across two tries.
- **FAST checks during work** (the owner's ruling): the bundle, focused
  tests, zone lint. THE TYPE CHECK runs once before the handoff and once
  after each fix round, its log named in the handoff; a reviewer, an
  evidence pair or a journey rebuild of that commit bundles only
  (`dev web bundle`). Full suites run on `main`'s battery (A17) — never
  mid-work.
- The token lint and the law specs run in the pull request's `web` job;
  run them yourself before the handoff when you touched `web/`.
- **Continuation on death**: provider deaths (502s, caps) are normal;
  the master revives or replaces you; your WIP lives in the tree.
- **A HIT AREA IS MEASURED, NEVER READ OFF A STYLE**: the 44px floor
  holds where a tap lands, measured with `elementFromPoint` at the
  edges of the target (a sweep out from the centre, then a real tap
  there), never by a pseudo-element's computed height; a clipping
  ancestor (`overflow: hidden`) or a later sibling eats the inset the
  computed style still reports. Evidence: 2026-12-07, the no value
  head's toggle and link read 44 by 44 from `.tor-hit::before` and hit
  44 by 26 at 390 (the landed add-no-value-groups' opus UI review, F5).
- **The lens check is not a gate**: pi-lens's end-of-turn lines (typos
  on domain words, a single-file golangci-lint `typecheck`, a fallback
  cascade) are advisory: verify against the compiler, `dev build`, your
  tests; mark a false positive by exact identity (`lens_diagnostic_mark`)
  if it re-emits; never edit a file to silence the tool; name anything
  odd in your record. THE LENS'S STALE CLASSES: a finding on a file
  the change did not touch, flagged before an edit that closed its
  cause, is read by a live probe (`lens_diagnostics`, `source=lsp`,
  path-scoped) and, if the server still publishes on a line whose
  import now reads a `.ts` module, retired by exact identity
  (`lens_diagnostic_mark`); a plain TypeScript server cannot see a Vue
  component's named exports, so TS 2614 on a `.vue` import is advisory
  (since the micro's item 14 no `.ts` reader of a `.vue` named export
  remains under `web/src`). Evidence: 2026-12-07, twelve lines on a
  spec file chased for an hour.

## The handoff report (the master lands from it)

Per-task: what landed, with evidence (test tails, numbers against
baselines, file:line for every claim); the files-touched list
COMPLETE (the master's pathspec); zone conflicts flagged; pre-existing
failings attributed with proof (HEAD-archive A/B, not vibes); what the
spec was silent on + your decision (recorded for review).

Name the journey files that prove the change in the change's
`pr-checks.txt`: the pull request runs those and the ones you touched.

Where the change moves a cell through the server's data, or alters
which screen a reader settles on (A18's cheap form), the handoff names
THE EVIDENCE PAIR: the before shot at the change's base on `main` and
the after at the tip, both by ONE committed recipe (the surface's own
journey cells, or the rig); each side's log naming its commit and every
shot's sha256; for a screen reached inside a condition (a race, a
failure, a role), the arrival shot taken INSIDE that condition BEFORE
the cell asserts — the base's cell reds, so a cell that asserts first
leaves no picture. The pair's manifest and shots stay under your
workspace's `_work/`; the before is built in a clone of the base under
`$TMPDIR` (a clone, never a worktree). The clone is outside the
workspace, where the recipes default to 8891: its server takes a free
port of your block, named (`JOURNEY_PORT=<port>`).
