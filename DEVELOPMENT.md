
# Developing Testorama

## The CLI surface

The CLI is verb-grouped (`test` / `defect` / `triage` / `set` / `admin`,
CI family flat) with two-level help and pflag-style flags. When adding
or changing a command: register its flags through a constructor shared
with the group help (see `internal/commands/full/groups.go`), keep the
curated short-form table collision-free, and update
`docs/send-results/cli.md` — the short-flag table and the rendered
group helps live there. Old flat
spellings must keep dispatching as hidden aliases (alias matrix pinned
in `cmd/testorama/testo_e2e_test.go`).

## Maintainer workflows

These five workflows lived as user-doc pages until the docs redo; they
are maintainer-only, so they live here now as the short form (commands
and pointers). The long-form pages are preserved in git history:
`git log -p -- the docs tree (docs/guides/, docs/self-hosting/, docs/developers/)`.

### Run the demo suite

`just demo all` takes a clean clone to a finished, queryable testrun:
`demo serve` starts an auth-free loopback server (port 8670, `DEMO_PORT`
overrides; SQLite + fs under `.demo/`), `demo live` runs the bundled
pytest suite (`examples/demo/tests/python`) through the live upload
lane, `demo all` adds a counter check, an SSE sample and the report
viewer URL. `demo tests` is local only (exits non-zero on purpose: the
suite ships a failure palette), `demo clean` wipes `.demo/`. Determinism:
`DEMO_SEED` (default 3) pins the flaky draw. The server migrates the DB
automatically at boot; `just demo rebuild` swaps in a fresh binary.
Migrations run explicitly with `testorama migrate`.

The seed's guard refuses a demo that grew past the standard seed
(`demo guard: … This looks like real data.`) — it protects real data.
Two lawful ways: `just docs screenshots` shoots a scratch demo of its
own (a fresh state directory, a free port; your `.demo/` is never
read), or `DEMO_FORCE=1` once you have decided the data is disposable.

### The docs screenshots

Every guide page embeds light and dark captures of the product, committed
under `docs-site/static/screenshots/` with a per-kind manifest. They
follow the web: `just docs screenshots` builds the web and the binary
from the tree, serves a scratch demo of its own (a fresh state
directory — `DOCS_SHOTS_HOME` to keep one, else the run's temp — on
`DOCS_SHOTS_PORT` or a free port; never your `.demo/` or the demo
port), runs the product seed plus `web/scripts/docs-seed.sh` (a space,
a dashboard, the generated large suite with seed 42, a known defect —
every kind's entity), captures the kinds of `scripts/docs-shots.table.json`
in both themes, and stops the server. It exits non-zero when any kind
fails or is skipped: the manifest (per kind: `captured`, `failed`,
`skipped`, `old`, `placeholder`) and the registry are written
regardless — the honest record — and a failed or skipped kind keeps its
previous pair's own date. The manifest also carries `webHash`, the
content address of the web's source and build inputs, which
`--ensure` (every docs build) compares with the build's own tree: the
note on the guides index says "N of T kinds captured <date>", then the
web verdict, then the older and missing kinds — never fresh over an old
or missing kind, never stale over an equal tree.

In CI, `.github/workflows/docs-screenshots.yml` runs the recipe on a
push to `main` that changes a page under `docs-site/` (the refresh's own
directory, `docs-site/static/screenshots/`, excepted) and on a manual
dispatch (`gh workflow run docs-screenshots.yml --ref main`); a change
to the web alone starts no capture, so dispatch it after one. On green
it commits the pairs and the manifest on ONE branch,
`docs/screenshots-refresh`, opens or updates ONE pull request
(`type:docs`, `INTERNAL`; only `docs-site/static/screenshots/` rides
it) and publishes its verdict as a check run on the pull request's
head, `docs screenshots capture`. The standing pull request is found OPEN only: after a merge the next capture opens a new one, and while the repository setting "Allow GitHub Actions to create and approve pull requests" is off the job cannot — it prints `docs-shots: refresh pushed; the pull request is the master's to open`, stays green on the capture's outcome, and the master's hourly beat opens it. `ci.yaml` and
`security.yml` ignore no path on a pull request; the other three
`pull_request` workflows keep their `paths-ignore` of that directory.
The refresh then runs the legs of its folder. Its runs wait for an
approval, which the master gives. The job never pushes to `main`.

### Dogfooding (Testorama on its own tests)

`internal/dogfood` wraps [allure-go](https://github.com/ozontech/allure-go)
so Testorama's own Go tests emit real adapter output, ingested by the
production parser and upload lanes:

```sh
just dogfood-test    # suite only (writes internal/dogfood/allure-results/)
just dogfood-loop    # suite -> ephemeral server -> testo upload -> REST verify
just dogfood-clean
```

Opt in per package with `dogfood.Main(m)` in `TestMain` (inert without
`TESTORAMA_DOGFOOD=1`). CI runs the loop on every PR
(`dogfood.yml`). The round-trip test asserts parser parity with real
adapter output: all four statuses, retry chains, hook steps,
`executor.json`/`environment.properties`. If an adapter drifts, this
fails before a user notices. `DOGFOOD_PORT` moves the ephemeral server
off 18086.

### The verification battery

Layered gates, each seeing what the others cannot:

| Layer | Command | What it catches |
| --- | --- | --- |
| Journey suite | `just journey` | Playwright reachability of every section on a seeded scratch server (port 8891, `.journey/`), zero failed fetches on every page |
| Catchup battery | `just check committed-full` | build + vet + lint (`scripts/lint-directives.sh`, the void-directive guard, then the plain `golangci-lint run ./...` on a fresh, private cache; any finding is red) + race suite (its sweep at `go test -p RACE_P`, bounded by the slot rule `RACE_P x RACE_SLOTS <= ncpu/2`; the packages of `scripts/test-heavy.txt` alone under their ceilings, a list that only shrinks: the once-migrated database template copied per test, `internal/testutil/dbtemplate`, runs inside each routed package's own binary, so the sweep gains nothing new to run, and a row leaves when its leaving reading shows the package under 20 m at `RACE_P` with the slot held) + web gates + token lint on a clean `git archive` of HEAD, then the docs leg (`just battery-docs`: the whole docs build in a local clone at the sha, offline installs, a drift check, then the include-freshness probe: a marker planted on a file a page embeds and a second build, red when the second build kept the first's content) |
| Token lint | `just check web` | every `var(--tor-*)` used in `web/` is defined in `tokens.css`/`brand.css` |
| Build badge | `just web build` stamp | stale embedded dist served as fresh (sidenav footer + About on Settings, Global scope, Server) |
| Parity pairs | `just parity-capture` | OUR report vs the vendored AWESOME report, same seeded run (review evidence, not a gate) |
| Saturated run | `just test-saturated` | Tier 1 under one busy loop per core for the whole run; a test red only there is a load-class defect of the test (the rig runs on the shared box only). Tier 2 and Tier 3 instead promise green on a quiet box with a race slot held at `RACE_P`, and make no promise under the rig |
| CI PR/release matrix | `.github/workflows/ci.yaml` & `release.yml` (`_ci-checks`, `_test-tier2-sweep`, `_test-tier2-heavy`, `_test-tier2-server`, `_ci-merge-cover`) | On 2-vCPU GitHub runners, the race-slot rule fixes `RACE_P=1` and `RACE_SLOTS=1` per runner. Rather than serializing ~140–240 min of Tier 2 onto one runner, CI shards Tier 2 across parallel 2-vCPU legs (6 LPT sweep shards via `scripts/go-sweep-shard.sh`, 1 runner per `scripts/test-heavy.txt` row, 4 `internal/server` shards via `SERVER_SHARD_INDEX` at `SERVER_SHARD_PARALLEL=2` after `just web build`, `ci-checks`, and `web`). **A pull request's checks are focused**: the `plan` job reads the whole diff (`scripts/pr-plan.sh`) and starts only the legs the diff selects, the journey files the pull request touches or names (`pr-checks.txt`) run on at most four legs, `ci` requires every selected leg, a skipped one failing it, and no coverage profile is merged. **The full battery runs on `main`, once per train**: a push to `main` runs every leg, merges all shard profiles into `go-coverage-profile` in the `ci` gate job, and keeps full `internal/server` (`TESTORAMA_SKIP_SLOW=0`) plus the Tier-3 tail in two jobs: `journeys` (`just journey --shard=N/16`, sixteen runners, each with its own scratch server and seed; `touch-floors.e2e.ts` is left out, and the log says so, when nothing under `web/`, `scripts/journey*`, the justfile or `ci.yaml` changed since the last green `main` run: `scripts/journey-plan.sh`) and `e2e-dogfood` (`just e2e`, `just dogfood-loop`, `just journey-viewer-cookie`); the web gates and the docs build are the `web` and `ci-checks` jobs'. There the `ci` gate requires every leg, `web-security` included (the source readers and the pull request's journeys excepted: the Go shards and the journey shards run their tests). `ci.yaml` cancels superseded runs, pushes to `main` included (a superseded commit on `main` shows a failed `ci` job and no green run: that is the cancellation, not a red tree). Each merge starts `main`'s battery and cancels the one before it; a train is what merged up to a battery that completed. A red `main` stops every merge but its cure, and the cure is a pull request too. After three merges without a completed green battery the next merge waits for one. A release and the demo read the green battery of the exact commit they take. `release.yml` tag runs are never cancelled. A manual run of `ci.yaml` (`gh workflow run ci.yaml -f all_journeys=true`) runs what a push runs, with every journey file. `scripts/ci-fast-path.sh` skips Go/web matrices on ledger/brief/docs-only PR `synchronize` pushes ONLY when the previous head's latest `ci.yaml` run concluded `success` (failing closed otherwise) while keeping `ci-checks` (strict docs build) active; two light-looking files are not light for it, a root `*.md` that a Go test reads and a `pr-checks.txt` whose lines the push adds or changes. Local single-box `just check` and `just release` stay unchanged |

The [test strategy](https://burgdev.github.io/testorama/developers/test-strategy/)
is the law these gates are written by: the tiers and what each may
depend on, the eight laws of a test, the load contract and the rig's
report line, the serial manifest, the one wait helper, the two race
slots and their `-p` rule, the heavy-package manifest and the database
template fixture, the focused run's timeout, and the last gate. Read it before
adding a timing bound, a wait, a kill or a product time bar: the bar
asserts in the non-race build and is only recorded under the race
detector (L3).

First journey run on a machine: `cd web && pnpm exec playwright install
chromium` once. `just journey-clean` stops the scratch server and wipes
state.

### The lane caches

Many trees of this repository (lane workspaces and clones) are built on one
machine. The rules below keep them from repeating each other's work and from
crowding each other out.

**One set of compiled Go packages.** The devtool adds `-trimpath` to
every command's `GOFLAGS`, so Go's cache key no longer holds the tree's
directory and a new tree reuses what another has compiled. Calling
`just` directly, export it yourself: `GOFLAGS="-p=4 -trimpath"`. A
`GOFLAGS` that already says `-trimpath=false` is left as it is. The
cache fills once, and once more after each Go upgrade. Under the flag
the compiler records module paths instead of directories, so a test
finds the repository from its working directory and never through
`runtime.Caller` (a static test refuses it, since CI runs without the
flag).

**One web type check or bundle at a time.** They go through
`scripts/compile-slot.sh --web`, which `just web build`, `dev web
bundle`, the type-check steps of the web gates, `dev web types`, `just
--justfile web/justfile build|check`, the evidence-pair scripts and the
seed's `make` all use.
Such a run waits for three things at once: the one web slot, the
memory, and one of the two compile slots, and holds none of them while
it waits; its one line says what is missing.

| Variable | What it does |
| --- | --- |
| `TESTORAMA_WEB_MIN_GB` | the memory a web run needs to start, in whole GB (default 6, or half the machine's memory when that is less; `0` turns the rule off; not asked under CI) |
| `TESTORAMA_COMPILE_SLOTS=0` | turns the whole gate off, slots and memory (the quiet window) |
| `TESTORAMA_WEB_WORKERS` | the web suite's worker count; unset, it is half the cores, or four when the one-minute load is above 12 |

What runs through the slot script also asks the kernel to end it first
when memory runs out (`oom_score_adj` 900), before the session that
started it.

**The type check is incremental.** `pnpm run check` and the first half of
`pnpm run build` are `web/scripts/type-check.mjs`: `vue-tsc -b` with its
cache in the tree (`web/*.tsbuildinfo`, git-ignored, never in a shared
`node_modules`). `vue-tsc` alone trusts file times and can pass a broken
tree, so the script looks first: when anything a project reads changed
after the last green check started (by its change time, which `cp -p` and
`touch` cannot set back), or the installed dependencies differ, it makes
`vue-tsc` compare contents and prints one line saying why. A check
with nothing changed takes under a second. A false alarm costs one
content check, never a wrong pass.

A cache is read only when the same checker and configuration made it: the
script records the path to `node_modules`, the TypeScript and vue-tsc
versions, the checker's entries in the installed lockfile and the
tsconfig files (`web/type-check.identity.tsbuildinfo`). On any difference
it prints `type-check: cache refused:` with what differs, removes the
caches and checks everything. Every check ends with one `type-check:
verdict:` line: reused or full, its time and its peak memory.

`dev web types` (`just web types`) is the type check alone, through the
web gate and with no install, so it works in a tree (a clone's or a lane
workspace's) whose `node_modules` is a link. Run the check through these or
`pnpm run`, never `vue-tsc` by hand: a direct run skips the guard. A lane's
script needs neither `--force`, which discards the cache, nor `rm -rf
node_modules/.tmp`, which holds no cache of ours and reaches into every
tree's install through the link. `--force` belongs to the seed's `make`
and to `just check committed-full`.

**Types are checked once per lane.** A commit that is checked is not
checked again by everyone who builds it:

| Who | What runs |
| --- | --- |
| the implementer, once before the handoff and after each fix round | `dev web types`, its log named in the handoff; a handoff without it is returned |
| a reviewer, an evidence pair, a journey rebuild of that commit | the bundle alone: `dev web bundle` |
| the master, where it checks a merged tree on the box | the check from the implementer's caches (`apply <tree> <from>`, then `dev web types`) |
| the seed's `make`, run by `just lane-seeds` after a merge | the full check with `--force` |
| CI's web job, on the pull request and again on `main` | its check |

`dev web bundle` (`just web bundle`) writes the build stamp, runs `pnpm
run build:bundle` (`vite build` and nothing else), embeds the app and
builds `bin/testorama`, through the web gate and with no install.
`dev web build` still installs and checks. The evidence-pair builds (the
four scripts and the viewer-cookie recipe's `capture-before`) call `pnpm
exec vite build` themselves, because the before tree they
build may predate the `build:bundle` script; in such a tree, do the same
by hand, under the web gate. A green bundle says nothing about types.

**One layout, one seed.** A cache is only good for one path from `web/` to
the real `node_modules`, so trees of one layout share one seed. Lane
workspaces have one layout (`web/node_modules` a link to the shared
install); a clone elsewhere is another layout, with its own seed or none.

**A new tree starts from a seed, a merged tree checked on the box from
the implementer's caches.** `scripts/web-types-seed.sh` has two verbs:

| Verb | Who and when | What it does |
| --- | --- | --- |
| `make` | `just lane-seeds`, in the base workspace at the merged commit | refuses a tree with changes under `web/`, runs the forced check, and only when it is green replaces the seed |
| `apply <tree>` | whoever creates a tree (`just lane-new` for a workspace), once `web/node_modules` is in place | copies the seed's caches in with their times at the epoch, so the first check compares contents with them; keeps a cache that is there |
| `apply <tree> <from>` | the master, where it checks a merged tree on the box, before its type check; `<from>` is the implementer's tree | the same with `<from>`'s caches, or the seed where it has none; adds nothing beside caches another checker or configuration made |

Seeds live under `$TMPDIR/testorama-web-types-seed/`
(`TESTORAMA_WEB_TYPES_SEED_DIR` names another directory), one per path to
`node_modules`, TypeScript version and vue-tsc version. A change of any of
those, or of the Vue compiler options, makes the first check a full one. A
changed source file costs that file and what imports it. A stale seed is
slower, never wrong; with no seed `apply` says why and succeeds.

**A journey world can be copied too.** `just journey-world-seed make`
seeds one world in a tree that has none and keeps its database and blobs;
`just journey-world-seed apply <tree>` copies them into that tree's
`.journey/`, and the next journey recipe finds every run present. The
snapshot is keyed by the tree's two seed scripts, the fixtures they
upload, the migrations, the test plugin and the serve recipe, and is
refused when any of them differs or when it is more than 24 hours old (the
seed's runs and milestones age with it). **A lane that needs a fresh
world** (a migration, a fixture change, a change to what ingest or triage
stores) applies nothing, and in a workspace, which is provisioned with the
snapshot, drops it: `just journey-clean`, then the journey recipe
seeds as always. The key refuses the first two by itself; it cannot see
the third. Snapshots live under `$TMPDIR/testorama-journey-world-seed/`
(`TESTORAMA_JOURNEY_WORLD_SEED_DIR`). `just lane-seeds` remakes the
snapshot when the newest is older than half the age bound or of other
inputs.

**Journey files on local shards.** `just journey-shards <N> <file>...`
runs the named files on N servers and N worlds at once, one Playwright
process each, and adds their counts into one summary; a red shard reds the
run. Apply needs a current snapshot (`JOURNEY_SHARDS_FRESH=1` makes each
shard seed its own instead). Shard when the box has 8 GB available as a
whole and no measurement lane runs; the script's own cap is 2 GB a shard,
and it lowers N and says so. With at least N files each shard runs whole
files, dealt largest first. With fewer, the cells of a file are split, so a
cell that relies on an earlier cell of its file can red at a cut
(`JOURNEY_SHARDS_SPLIT=file` keeps files whole and lowers N to the file
count). One run at a time goes in a tree; the next run stops the servers a
killed one left, and `just journey-clean` refuses while a run is going.
Ports 8901 up (`JOURNEY_SHARD_PORT`). Logs and artifacts go to
`$TMPDIR/journey-shards/<run>/`. Not for evidence pairs: the shards would
share one shots directory.

### The lane workspaces

A lane works in a workspace: a Paseo worktree workspace on the change's own
branch, provisioned by one command, `just lane-new <change>`, with the shared
install linked, the three seeds copied in (the type check's, the journey
world and the base's build) and a block of ports of its own (openspec
lane-workspaces-workz). A workspace is not a clone: it lives until its
pull request merges, and nothing it starts sits on another lane's port.

**A block of ten ports.** workz gives each workspace the lowest free block
of ten from the repository's base port, 8960 (`.workz.toml`, which workz
reads from the main checkout alone: a copy in a worktree is ignored), records
it in its registry (`workz status`, `workz preview`) and writes it into the
managed block of the workspace's `.env.local`, between two markers:

```
# >>> workz managed — do not edit between these markers >>>
PORT=8960
PORT_END=8969
...
# <<< workz managed <<<
```

`scripts/lane-port.sh` prints the block's first port (`--end`: its last;
`--next`: its second), reading that block alone: a `PORT=` line outside the
markers is not trusted, and outside a workspace the script prints nothing.
The justfile's `journey_port` is `JOURNEY_PORT`, else the block's first port,
else 8891, so `just journey`, `just visual`, `just scale` and `just
journey-world-seed` bind the workspace's port with no variable, and `just
journey-shards` binds from the block's second port, lowering N to the ports
the block holds with a line saying so. Outside a workspace the defaults are
8891 and 8901, as before.

| Port | Who holds it |
| --- | --- |
| 8670 | the demo |
| 8891 | the journey server, outside a workspace |
| 8901 up | the shards, outside a workspace |
| 8903 | the DAST server |
| 8951 to 8959 | CI's Postgres and S3 leg |
| 8960 up | the lane workspaces' blocks, ten each |
| 9130 to 9149, 9180 to 9199 | the evidence pairs' bands |
| 9221 and 9222 | the viewer-cookie world |

Seventeen blocks fit below the evidence pairs' bands; a workspace whose block
would end above 9129 is refused by its provisioning and named for `just
lane-release`. The allocator reads its registry and no
listener (measured: it handed out a block over a live server), so
`scripts/wait-own-server.sh` stays the guard of every serve, and
`JOURNEY_PORT` still overrides the block.

**Two ignores.** A workspace's `web/node_modules` is a link to the shared
install, and its `.env.local` is workz's record of its block: both are
ignored, `node_modules` without a trailing slash (so a link is ignored too)
and `/.env.local`.

**The owner's one command that reaches lane servers.** `workz reap --all`
kills every listener in every allocated block, the lanes' servers included:
it is the owner's alone. The repository's scripts and recipes never call
`workz reap`, `workz doctor`, `workz run` or `workz start`, and never
`workz sync` without `--no-install`.

**The command.** `scripts/lane-workspace.sh` is the only caller of workz and
of the Paseo CLI in the repository, and the master alone runs it: `just
lane-new <change> [<base>] [<box>]` (`dev lane new`), `just lane-provision
<path>`, `just lane-box <change> <minutes>`, `just lane-seeds`, `just
lane-release <change>` and `just lane-show <change>`, six recipes of the
`setup` group that are each one line to the script. A lane never makes a
workspace (the rule against a nested worktree stands), and the master's
brief names the workspace.

`new` checks first and makes nothing on a refusal, naming the cure: workz,
the Paseo CLI, git and python3 on PATH; the shared install
(`TESTORAMA_SHARED_WEB_MODULES`, else the first tree in `git worktree list`
whose `web/node_modules` is a real directory holding a type check); an
`.workz.toml` with an `[isolation]` section at the main checkout (until the
owner's checkout is fast-forwarded, this refusal is the one met: the cure is
that fast-forward); no local branch and no worktree of the name (Paseo
would cut `<change>-1` from the old branch; the cures are `just
lane-provision <path>` for a live workspace and the branch's removal for a
dead one). Then it asks Paseo for a worktree workspace on `<change>` cut
from `<base>` (`origin/main` by default; name it as a remote ref, as
`refs/heads/<name>` or as a commit, since Paseo resolves a bare branch name
remote-first and the read-back resolves it as git does; Paseo fetches it
first and takes the cached ref when the fetch fails), reads the branch and
HEAD back (the base resolved after the create: another branch or commit
ends non-zero, naming
the workspace and `paseo workspace archive <id>`), and provisions. When the
Paseo CLI itself fails, nothing of the provisioning runs.

`provision <path>` runs six steps, each once: the port block (`workz sync
--isolated --no-install --json <path>`, from the main checkout; a block that
ends above 9129 is refused and names `just lane-release`; a port of the
block that already has a listener is named in one line and nothing is
signalled); the link (`web/node_modules` to the shared install, where the
workspace has none: a link is left as it is, a real directory is a private
install and is left alone); the type check's seed and the journey world's
snapshot (`scripts/web-types-seed.sh apply` and
`scripts/journey-world-seed.sh apply`, run from the script's tree into the
workspace; a refusal is one line and never a failure); the base's build
(`scripts/lane-base-seed.sh apply`, where a refusal is one line and no
failure); and the record,
`_work/lane.json`, naming the change, the workspace id (read from Paseo by
the path), the path, the first and the last port, the shared install, the
moment and the time box with its end. A step that fails ends the command non-zero, names the step, the
workspace id, the path and `just lane-provision <path>`, prints no success
line and leaves the workspace as it is. Run twice, provision changes nothing
that is there. `_work/` is ignored, so the workspace's `git status --short`
prints nothing.

The streams: stdout is one line on success (the workspace made or released,
its id, its path, its ports and the base's commit); stderr carries every
note, warning and failure.

**The time box.** A bugfix PR is max 1h, features 1-3h (the owner,
2027-01-01). `lane-new` takes the box in minutes (60 by default, 180 at
most) and writes `box_minutes` and `box_ends_at` into `_work/lane.json`.
`just lane-box <change> <minutes>` starts the next lane's box in the same
workspace, and adds the old one to `boxes`, so the pull request can
report what it took. The box is a clock the lane reads, not a kill: a
stopped process leaves no handoff. It runs from the lane's start to its
handoff. Ten minutes before the end the lane starts nothing new. At the
end it hands back, finished or not: `_work/HANDOFF.md` opens with the
box's start, its end and the minute of the handoff, read from the clock,
and names what is done, what is left, every red and the next command.
The master then ships the finished items and returns the rest to the
queue.

**The base build.** `scripts/lane-base-seed.sh make` stores the devtool,
the binary, the web bundle and its embed file of one commit; `apply`
copies them in when no path outside `openspec/`, `_work/`, `docs/` and
the root's `*.md` differs between that commit and the workspace's.
Otherwise it says so in one line and the lane builds. So a cell can run
red at the base in the lane's first minute.

**The seeds.** `just lane-seeds`, run by the master after a merge, and at
any beat that finds the newest journey world older than 12 hours, in a
standing workspace on branch `lane-base` (made once, with `just lane-new
lane-base`), fast-forwards to `origin/main`, then makes the base build,
the type check's seed and, when it is older than 12 hours or its inputs
moved, the journey world. No lane and no merge waits for it.

**The flow.** The master runs `just lane-new <change> origin/main <box>`
from its own worktree (ten seconds is the aim and thirty the bound: past
it one line names the slowest step; the base's commit is in the line,
since Paseo may have cut from the cached ref) and dispatches the lane
with the workspace id (`create_agent({ workspaceId, initialPrompt,
settings: { modeId: "auto" } })`), or runs it in that workspace; the
lane's cwd is the worktree, where `just`, `./devtool` and the recipes
read the port block through `scripts/lane-port.sh`. The lot's logs, the
evidence pair's manifest and shots and the mutants' records live under
the workspace's `_work/`; the workspace lives until the pull request
merges (A7), and the implementer never commits, pushes, stashes, fetches,
prunes, deletes or checks out a branch there, nor makes another worktree.
Reviewers read `_work` and the tree through `git --no-optional-locks -C
<path>` and build nothing. A workspace never installs: its build is
`dev web bundle`, its check `dev web types`.

**The pull request.** One change, one pull request, one worktree: the
branch is the change's name (`<change>-lot<n>` for a lot). The draft
opens at the first commit: the spec on the full road, the handoff for a
small change. At the handoff the master reads the zone, runs the cheap
gates, commits by strict pathspec in the change's workspace, pushes, and
marks the pull request ready. The reviews are dispatched on that commit
at once: CI and the reviewers run together. One fix round answers both.

**`just lane-pr <verb>`** (`dev lane pr`). `scripts/lane-pr.sh` is the
only caller of GitHub's merge and status calls in the repository. It acts
as the bot's app and refuses under any other identity, naming it. Its
verbs are the master's:

- `open <change>`: pushes the branch and opens the draft from
  `_work/pr.md` (a `Title:` line, a `Labels:` line, an empty line and the
  body, the owner's request verbatim under a heading that says `owner's
  request`). It refuses a body without the owner's request, a title with
  an em dash, or labels without exactly one `type:` label or `INTERNAL`.
- `approve <change> <reviewed commit>`: sets `lane-review` on the head.
  It carries over to a later head only when the pull request's own diff
  (the head against its merge base with `main`), `openspec/` left out, is
  the one the reviewers read, a named verbatim fold excepted
  (`--folds <path>...`). A merge of `main` without a conflict leaves that
  diff as it was. A conflict resolved by hand changes it, and the
  resolved files owe a re-check.
- `merge <change>`: arms the squash for the exact head it read. It
  refuses without `lane-review` on that head, refuses while the newest
  `ci` run on `main` that completed and was not cancelled is red, unless
  `--cure` names the red it cures, and refuses unless `main` requires all
  three checks by name, naming the missing one. Until the settings are
  on, the master merges by hand after reading all three checks.
- `disarm <change>`: cancels an armed merge. When `main` turns red the
  master disarms every armed merge but the cure's before anything else.

**The merge.** When the reviews approve and `ci` and the security gates
are green, the master applies the verbatim folds (A8), archives the spec
on the branch, adds the ledger entry
(`openspec/ledger/<date>-<change>.md`), pushes, then approves and merges.
A branch behind `main` merges as it is, unless GitHub reports a conflict
or a file of it changed on `main` since its last green `ci`: then `main`
is merged into it and `ci` runs again. A lot that is not the change's
last leaves the spec open.

**After the merge**, in order: the master copies out the evidence the
ledger or the pull request names (Paseo's archive removes `_work/` with
the tree, unasked); `archive_workspace(<id>)` (Paseo refuses on
uncommitted files or a running agent: the master reads the warning and
never forces past an uncommitted file); then `just lane-release
<change>`. The release reads the path and the branch from workz's
registry (this repository's entry, keyed `<repository>/<branch slug>`),
refuses while the path exists or a worktree on disk has the branch checked
out, runs `workz done --no-reap --no-compose-down --force <change>` from
the main checkout, reads the registry again (non-zero while the entry
stands), and deletes the local branch when its tip is an ancestor of
`origin/main`, or when GitHub names a merged pull request whose head is
that tip (a squash leaves the tip outside `origin/main`), and otherwise,
a GitHub that does not answer included, keeps and names it. A second
`sync` keeps a workspace's block, so `lane-provision` alone moves none:
the workspace that took a block above the ceiling is archived, released
and made anew.

### Database dialect floor

SQLite is the default and zero-config backend. The optional Postgres
backend has a documented floor of **PostgreSQL 16+** (owner ruling,
2026-11-19: "We can have PG 16+ as requirement, not problem") — older
releases are not a compatibility target, and SQL shapes may rely on
PG16 behavior (e.g. alias-less derived tables in `FROM`, which PG ≤15
reject). The test lanes' Postgres containers pin `postgres:17-alpine`,
the floor's representative.

### Security gates

One aggregate command, run by lanes, the orchestrator and CI alike:

```sh
just security           # every gate, exit codes collected
just security semgrep   # one gate, fail-fast (go|deps|secrets|semgrep|actions|web|licenses)
just security-setup     # one-time: install the pinned scanners
```

Gates: govulncheck (reachable Go CVEs), osv-scanner (npm HIGH+),
gitleaks (full history), semgrep (ERROR rules; repo rules cover SQL
building, timeouts, cookie flags, `InsecureSkipVerify`, `v-html`),
zizmor (workflow hardening), `pnpm audit`, license checks. Scanner
versions are pinned in the justfile security section on purpose: an
upgrade changes gate results, so it must be a deliberate commit. No
blanket excludes: suppressions are inline and specific, baselines carry
a review date, gitleaks allowlists name one fixture file each. CI adds
blocking `dependency-review` on PRs, nightly Trivy, weekly CodeQL +
Scorecard; SARIF lands in the Code scanning view. Private reporting:
SECURITY.md.

The nightly (`security.yml`, 03:23 UTC) builds the three shipped images
from their Dockerfiles — `Dockerfile`, `Dockerfile.srv` and
`docker/Dockerfile.ui` — and scans each one (HIGH and CRITICAL that have
a fix; report-only: the findings land in the Code scanning view, one
category per image, and the job itself stays green), plus the one config
scan of the Dockerfiles and compose examples. GitHub drops or delays
schedule runs; to force a tier on a ref after a landing, run
`gh workflow run security.yml` (the nightly; `-f tier=weekly` for the
weekly tier). A dispatch queues behind a run still in flight on that
ref instead of cancelling it.

CodeQL (`openspec/changes/fix-codeql-first-sweep/`, updated by
`openspec/changes/fix-guards-complete-legible/`): `.github/codeql/codeql-config.yml`
(wired from `.github/workflows/security.yml` alongside `queries: security-extended`)
ignores only non-shipped paths (`'openspec/**'`, `'internal/script/bench/**'`,
`'web/tests/**'`) and excludes `go/log-injection` because Go's structured
`log/slog` handlers (`NewJSONHandler`, `NewTextHandler`, `prettyHandler`)
quote/escape both messages and attribute values (re-enable if an unstructured
raw-line logger is ever introduced). Six false-positive `go/request-forgery`
CodeQL alerts in `internal/importfmt/` (`Location.openArchive`,
`Location.headSize`, `Location.rangeGet`, `Location.rangeGetSuffix`,
`Location.httpOpenOnce`, `Location.fetchPrefixCap` — guarded by `netguard.Guard`,
`guardedImportClient`, `acceptRemoteImport`, `importfmt.safeRel`, and
`importfmt.underRoot`, where CodeQL's `RequestForgeryCustomizations.qll`
models no transport-level SSRF barrier; pinned by `internal/netguard` and
`TestRemoteImportSSRFDefaultDeny`) were dismissed by the owner in the Code
scanning UI as **False positive** on 2026-12-16 (alerts 48–53). `go/request-forgery` stays enabled
in `.github/codeql/codeql-config.yml` so every other outbound HTTP fetch in
the codebase remains covered. (The two `go/bad-redirect-check` `*Server`
taint smears in `storage.ValidateKey` and `importfmt.safeRel` originally
listed by `fix-codeql-first-sweep` were retired by completing their `//` and
`/\` prefix checks in `fix-guards-complete-legible`.)

### Dependency policy

Every new dependency (Go module, npm package, GitHub Action) answers
five questions before it ships, recorded in the lane's report:

1. **Need**: what does it do that ~100 lines of our own cannot? Runtime
   or build-time only?
2. **License**: inside the allowlist (MIT/BSD/ISC/Apache-2.0/MPL-2.0
   class; no strong copyleft as a dependency; `licenses/` + `NOTICE`
   updated when the set changes)?
3. **Maintenance health**: recent releases, triaged issues, reputable
   org for Actions.
4. **Footprint**: what lands transitively (`go-licenses report`, pnpm
   licenses) before/after.
5. **Reach and install behavior**: lifecycle scripts (pnpm
   `onlyBuiltDependencies` is the curated allowlist), phone-home,
   surfaces it can touch.

Mechanical enforcement rides in `just security` (license gates,
dependency-review on PRs) plus supply-chain hardening: pnpm
`minimumReleaseAge` 48h cooldown, no fork `replace` directives in
`go.mod` (`GOFLAGS=-mod=readonly` in every gate), SHA-pinned Actions.
Dependabot keeps everything fresh (weekly, grouped, 2-day cooldown);
npm majors, the `node` image's majors and any `regexp2` bump are
deliberate changes, ignored with their reasons in `.github/dependabot.yml`
(a security update is never held back).

**Web third-party notices.** `just web build` never hand-writes them:
inside `vite build`, the `testorama-third-party-notices` plugin
(`web/scripts/third-party-notices.ts`, installed by `web/vite.config.ts`)
reads the installed production tree (`pnpm licenses list --prod`) and emits
`web/dist/third-party-notices.txt` with the bundle — every package with its
version, licence id, copyright line, source and full licence text (the
Allure packages ship no licence file, so their Apache-2.0 text comes from
this repository's `licenses/apache-2.0.txt`, named as such) — and adds a
one-line banner pointing at it to every built JS/CSS asset BEFORE the asset
names are hashed (openspec fix-licence-notice-hardening): a post-ordered
`renderChunk` hook for the scripts and a re-emission for the stylesheets, so
the banner's bytes are in every bannered asset's hash — an edited banner
ships under new names, the same banner builds the same names, and the
`immutable` promise of `/assets/` holds for the banner too. (Vite prepends
its module-preload helper — `const __vite__mapDeps=…` — to each chunk that
dynamically imports chunks after the hash, so there the banner is the second
line; everywhere else the first.) The list is the install tree, not the
artifact, and its preamble says so:
a listed package may reach no built asset. `elkjs` (installed under
`@allurereport/web-components` through mermaid; admitted by the owner under
the EPL-2.0 arm on 2026-12-16 as a NAME-level exception in
`just _sec-licenses`) is one — as measured, no built asset carries its code
(`grep -r elkjs web/dist/assets` finds nothing; the one `mermaid` token is
the library's CSS class name) while 8 MB of it sit in `node_modules`. The
Eclipse Public License asks for a prominent notice when the Program is
distributed; the notice names the package regardless, so the day a library
build does emit the mermaid chunk the obligation is already met. The
converse gap is stated too: Vite's own runtime helpers (the modulepreload
polyfill and `__vite__mapDeps`; a devDependency, MIT) are bundled without
being listed. Re-measure both facts at a dependency change. The Go binary
embeds `web/dist`, so the running app serves the file at
`/third-party-notices.txt` (text/plain, an exact bundle file the SPA
fallback never swallows, under its stable unhashed name and served
`no-cache` like every unhashed bundle file — pinned by
`TestUIThirdPartyNotices` in `internal/server`; the build-level pins, a small
project through the real plugin, are `web/tests/thirdPartyNotices.spec.ts`).
Regenerate the file by hand with `node scripts/third-party-notices.ts` from
`web/` (Node 24): it writes the notice file ONLY, never a built asset — a
banner written after the names are hashed would ship new bytes under old
`immutable` names; the build adds the banner before the hash, and source
maps stay off (`build.sourcemap: false`, which the plugin refuses to turn on
until its hook returns a map).

**The vendored viewer's notice.** The embedded Allure Awesome viewer
(`internal/reports/vendor/awesome/` — Allure Report 3.34.1, vendored whole
from `@allurereport/plugin-awesome@3.34.1`'s static build by the rule "the
release that ships the app's `@allurereport/web-components` version") is a
second embedded tree with a notice of its own. Unlike the web app's bundle,
the viewer's Mermaid feature chunks DO carry `elkjs` 0.9.3
(`org.eclipse.elk` — another release than the web app's), beside mermaid,
cytoscape, katex, DOMPurify, Prism, the fonts and the rest of the release
tag's closure. `internal/reports/vendor_licenses.yml` is the inventory —
the tree's identity, one row per embedded library with its version from the
release tag's lockfile, its own licence file's copyright line and a presence
marker the bytes carry — and `go generate ./internal/reports` renders it
into the notice the binary serves on every viewer mount beside `brand.css`
(`…/report/awesome/third-party-notices.txt`, text/plain; the offline export
writes the same file) and into `VENDORED.md`'s licence table: never
hand-written. elkjs is named there under the EPL-2.0 arm of the same
2026-12-16 ruling, distributed unmodified, its source stated. `just security
licenses` checks the embedded tree against the inventory as the license
gate's third leg — the tree's identity, every row's presence marker, the
copyleft family strings and the licence identifiers against the allowlist —
where the two gates above walk Go modules and `web/` only.

**Re-vendoring the viewer** is `internal/reports/vendor/awesome/VENDORED.md`'s
ten-step checklist, in order: the release by the rule (a components update
without the re-vendor reds the version pin); the tarball's integrity against
the registry; the reference report regenerated with the MATCHING `allure`
CLI (never an older one); the shell fragments copied from
`@allurereport/core-api`'s `static.js` (the shell mirror is compared byte
for byte with that reference's `index.html`); the fetch contract
re-recorded by a headless click-through; every gap the release opened in
the data contract closed or listed; the brand binding's specificity check;
the inventory re-made, the licence texts added and `go generate` re-run;
the parity specs re-pinned. `dev test . ./internal/reports` pins each step,
and `just security licenses` the last.

## Cutting a release

One command prepares a release locally, one push publishes it. Changelog
entries are PR titles — already changelog-ready by PR convention — grouped
by the labels of the merged PR, wodore-style git-cliff with a GitHub
remote, adapted to Testorama's three-axis label scheme.

The order, each step before the next:

1. **The chart names the tag** — by hand, in the commit ahead of the cut:
   `deploy/helm/testorama/Chart.yaml`'s `appVersion` is the tag about to
   be cut, with its `v`. The release recipe writes nothing under
   `deploy/helm/`, and the release workflow's `tag-guard` refuses a tag
   the chart does not name — before any other job spends a minute (the
   alpha.5 cut's first run failed there: the chart still named alpha.3).
2. **The quiet-box run is green** — before the cut: `just scale quiet-box`
   green on a quiet box, turbo off, the log named; or the owner's waiver
   in the ledger (the journey battery's strict form is owed by hand before
   a release — `openspec/specs/journey-battery`, "The quiet-box run"; the
   alpha.8 confirmation's D1 found the step on no list).
3. **The cut**: `just release cut <level> [--pre <channel>]` (the local
   half, below) prepares the release commit and the tag, never pushed.
4. **The push** publishes both (the remote half, below).

## Labels — the three axes

Every merged PR becomes a changelog entry based on its labels (seed list:
`.github/labels.yml`):

| Axis | Labels | Rule | Effect |
| --- | --- | --- | --- |
| Type | `type:feature` `type:bug` `type:deprecation` `type:refactor` `type:docs` `type:deps` `type:tooling` `type:others` | **required, exactly one** | CHANGELOG.md group (🚀 Features, 🐛 Fixes, ⏳ Deprecations, 🏭 Refactor, …) |
| Breaking | `BREAKING` | optional | Entry moves to the 💥 Breaking changes group (first) and forces a higher bump level (see below) |
| Domain | `domain:api` `domain:cli` `domain:web` `domain:plugin` `domain:core` `domain:db` `domain:infra` | optional, multiple | Rendered as chips (`api` `db`) on the entry; `domain:api`/`cli`/`web`/`plugin` also list the PR in the matching `changelogs/*.md` |

A pull request's title is the changelog line, in plain words. It carries
one `type:` label, its `domain:` labels, or `INTERNAL`; `just lane-pr
open` refuses labels without exactly one `type:` label or `INTERNAL`.

Two more: `INTERNAL` skips a PR from every changelog entirely, and PRs
with no type label fall back to 🌀 Others — nothing is silently dropped.

`BREAKING` and `INTERNAL` are uppercase on purpose: they are modifiers,
not axis values — `BREAKING` never changes *which* type group an entry
would land in (it overrides it) and `INTERNAL` is a pure skip flag.
The `BUILD:*` labels (below) are uppercase for the same reason: they
are CI triggers, orthogonal to every axis.

### Multiple type labels — priority, not duplication

A PR with several type labels lands in **exactly one** group. The
commit-parser order in `.cliff/*.toml` *is* the priority:

> `BREAKING` > feature > bug > deprecation > refactor > docs > deps >
> tooling > others

Rule of thumb: **label exactly one type**. If two feel right, the
higher-priority one was correct. (Same for a `BREAKING` + `type:*` pair:
`BREAKING` wins — the entry lands in Breaking changes.)

### What about "improvements"?

- improvement a **user** can feel → `type:feature`
- internal rework with no behavior change → `type:refactor`
- not changelog-worthy at all → `INTERNAL`

### The operator callout

A PR labeled both `BREAKING` and `domain:db` additionally renders the
operator callout under its entry:

> ⚠️ **Operator action required** — DB-affecting breaking change: back up
> your database before upgrading; rolling back is not supported.

## The changelog layout

| File | Contents |
| --- | --- |
| `CHANGELOG.md` (repo root) | Everything — all types, all domains, breaking first. Linked from the docs nav to GitHub, not embedded. |
| `changelogs/API.md` | Only `domain:api` PRs, same grouping |
| `changelogs/CLI.md` | Only `domain:cli` PRs |
| `changelogs/PLUGIN.md` | Only `domain:plugin` PRs |
| `changelogs/WEB.md` | Only `domain:web` PRs |

A per-domain changelog is written **only when it has content**: a domain
with no matching PRs yet has no file, and a file that renders empty is
removed by the next `just release cut` — `plugin`/`web` stay out of the repo
until their first PR. On the docs site, the *Changelog* section renders
these files as pages (`just docs changelogs` materializes
`docs/changelog/*.md`; domains without a changelog get a placeholder
page).

## PR build labels

Two opt-in labels put build artifacts in the reviewer's hands (wodore
pattern). They never affect changelog content — a `BUILD:*` PR still
carries its normal `type:*`/`domain:*` labels. Removing a label does
not retract a check that already ran — it stays on the PR until it
closes, and pushes while unlabeled build nothing; re-add the label to
rebuild (its `labeled` event fires the workflow again).

### `BUILD:docker` — image builds

- **Native multi-arch builds:** every build stage across `Dockerfile`,
  `Dockerfile.srv`, and `docker/Dockerfile.ui` pins
  `--platform=$BUILDPLATFORM` (Go cross-compiles natively via
  `GOARCH=${TARGETARCH:-amd64}`, Node builds the arch-independent SPA
  once, and `nginx -t` validates both configs natively), while the final
  distroless/nginx-unprivileged stages only pull their target-platform base and
  `COPY` outputs (zero QEMU emulation). The CLIENT image
  (`docker/Dockerfile.client`, `openspec add-prerelease-client-assets`) is
  the one exception by the owner's ruling: its Go build stage is pinned the
  same way, but its final stage sits on Debian 13 slim and carries ONE
  `RUN` (the tools' `apt-get install`), so the `linux/arm64` leg's install
  executes under emulation — the repository's one emulated step (measured
  174s on 2026-12-18; the same step native on amd64: 27s). Each job that
  builds it registers the emulator first (`docker/setup-qemu-action`).
  Job timeouts are bounded to
  `45m` on `docker.yml`'s `pr` check and `50m` on `docker.yml`'s `edge`
  and `release.yml`'s `docker` push jobs; the client image adds about
  three minutes to each, inside their margins.
- **The client image** (`ghcr.io/burgdev/testorama-client`, the siblings'
  template `-ui`/`-srv`; the user's wording was `testo-client`, departed
  from in the image's name alone — the binary inside is `testo-client`):
  a CI JOB image with the thin client, `scripts/testo.sh` and what the
  script needs (bash, curl, zip, the CA bundle), on Debian 13 slim by
  digest; uid 65532, `HOME=/tmp`, `ENTRYPOINT` the binary, `CMD
  --version`, and NO `HEALTHCHECK` (it binds no listener; GitLab's runner
  overrides the entrypoint with `entrypoint: [""]`). Same three paths as
  its siblings: the PR build-only check, `:edge`, the release tag.
- **On the PR:** a build-only docker check (multi-arch, no registry
  push, no auth) — reviewers see the image build without registry
  pollution.
- **On merge to `main`:** the rolling `edge` image is refreshed **only
  if the merged PR carried the label** — the workflow resolves the PR
  behind a main push via the GitHub API and skips unlabeled merges.
  Merges without the label build nothing (that is the CI saving).
  Caveat: that lookup matches the PR's commits, so a **rebase merge**
  (rewritten SHAs) can resolve no PR at all — the edge build is then
  skipped; refresh it with the manual fallback below.
- **Fallback:** *Actions → docker → Run workflow* with **add_edge**
  builds/pushes `edge` manually (also the path for direct pushes to
  main, which have no PR to resolve labels from).
- **Unprivileged UI image** (`openspec fix-image-hardening-2026-12-16`):
  `docker/Dockerfile.ui`'s final stage is nginx's own unprivileged build
  (the numbered `nginxinc/nginx-unprivileged:1.31-alpine`, pinned by
  digest — below; `USER 101`): the entrypoint script, `nginx -t`, the
  master and the workers never run as root, the listen port is 8080
  (the compose examples map `8090:8080`), and the image's only writes
  are the installed variant (`/etc/nginx/conf.d/default.conf`) and
  `/tmp/testorama/env.js`. The proof, on a running container:
  `docker exec <ui> ps -o pid,user,comm` lists every nginx process as
  `nginx`.
- **Base digests, and the re-pin procedure:** every final-stage base is
  pinned by its multi-arch index digest — `gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87…`
  in `Dockerfile` and `Dockerfile.srv` (the same line in both),
  `nginxinc/nginx-unprivileged:1.31-alpine@sha256:b5047b9b…` in
  `docker/Dockerfile.ui` (the `nginx-check` stage and the final stage
  take the same line). History, so the rule is not re-learned: the two
  server images sat on `static-debian12:nonroot@sha256:afa5c872…` until
  2026-12-16, and distroless removed its debian12 builds on 2026-09-10
  (`GoogleContainerTools/distroless` commit `3833bee1`, PR #2156), so
  that tag is frozen with four unfixable advisories (ca-certificates
  `DLA-4845-1`; tzdata `DLA-4792-1`, `DLA-4854-1`, `DLA-4867-1`) — the
  move to the supported line was the owner's ruling of that day
  (`openspec/changes/fix-image-hardening-2026-12-16`). The UI base is a
  NUMBERED tag, never the floating `stable-alpine` and never `latest`
  (the same digest under three names on 2026-12-16: `1.30.6-alpine`,
  `1.30-alpine`, `stable-alpine`). The UI base sat on
  `1.30-alpine@sha256:f5116ed4…` (nginx's stable line, 1.30.6) until
  2026-12-17, when Dependabot's first `/docker` bump (PR #25) moved it to
  the mainline `1.31-alpine` (1.31.7;
  `openspec/changes/update-ui-base-nginx-131`): the stable tag still shipped
  1.30.6 with nginx's six HIGH/CRITICAL advisories open on it, and the 1.31
  image closes them. The re-pin procedure, for every bump:
  1. `docker buildx imagetools inspect <image:tag>` prints the index
     digest (`Digest:` at the top, the per-arch children below it);
  2. paste the same `image:tag@sha256:…` into every Dockerfile that
     names the base (both server files; both UI stages; the client's final
     stage — `debian:13-slim@sha256:8aa5a7bf…` since
     `openspec add-prerelease-client-assets`, the owner's standing base
     for the repository's server images);
  3. rebuild the images and read the count:
     `trivy image --scanners vuln --pkg-types os --platform linux/amd64 <image>`
     (and `linux/arm64`, and the base by its digest) — zero OS
     advisories on the two server images; the UI base's count is the
     Alpine repo's (120 on 2026-12-16: nginx 16, curl/libcurl 48; by the
     nightly's threshold — HIGH and CRITICAL with a fix — 36 on the 1.30
     base and 30 on the 1.31 base on 2026-12-17, the six nginx ones closed
     by the bump, the rest Alpine's own packages awaiting a newer build of
     the base), which the zero-`RUN` final stage cannot `apk upgrade`
     away, so the pin is re-resolved instead.
  Dependabot's docker ecosystem watches `/` (the two server Dockerfiles)
  and `/docker` (`docker/Dockerfile.ui`, `docker/Dockerfile.client`); a
  bump — Dependabot's PR or a
  re-pin by hand — takes this procedure, its step 3 read before merge.
- **The in-image health checks** (`HEALTHCHECK` in the three listener
  Dockerfiles; the client image carries none — it binds no listener:
  Dockerfiles; `docker run`, Compose and Swarm run it — Kubernetes
  ignores it and uses its own probes):
  `--interval=30s --timeout=5s --start-period=10s --start-interval=1s --retries=3`.
  The start period covers a server that binds in under two seconds
  five times over; the 1s start interval makes `docker ps` read
  `(healthy)` within a second or two (and a compose
  `depends_on: condition: service_healthy` unblocks as fast); the 5s
  timeout sits above the check's own 3s budget so the check exits with
  its own line; three failures past the start period mark a container
  `(unhealthy)`. The two server images run the binary itself —
  `testorama healthcheck` / `testo-server healthcheck`
  (`internal/healthcheck`: one GET to the configured listener's
  `/healthz`, exit 0 on 200, 1 otherwise; a role that binds no HTTP
  listener (`TESTORAMA_ROLES=worker`) exits 0 without a dial; a
  wildcard address asks the loopback of its own family, then the
  other's; distroless has no curl); the
  UI image runs busybox `wget` against its own `location = /healthz`
  (both nginx variants; the body must read `ok`, so a missing location
  cannot hide behind the SPA fallback). Liveness only: `/readyz` is the
  platform's readiness probe. Change the cadence in the three
  listener Dockerfiles together.

### `BUILD:cli` — binary snapshot builds

A PR labeled `BUILD:cli` builds the full release target matrix
(linux/darwin × amd64/arm64 + windows/amd64 — 5 targets) with
`goreleaser build --snapshot` plus `checksums.txt`:

- the binaries are uploaded as a run artifact `cli-<sha8>`
  (14-day retention),
- a **single PR comment** (marker-based upsert, newest on top) lists
  the latest of the last 5 builds: commit, target table, run link and
  the `gh run download <run> -n cli-<sha8> -D testorama-cli` command
  (GitHub login required to download),
- when the PR closes or merges, its `cli-*` artifacts are deleted
  (snapshots are disposable — released binaries come from the release
  flow),
- pushes while labeled rebuild automatically; the label can be added
  any time — the `labeled` event triggers the build.

Draft PRs build nothing; publish the draft first.

## `just release cut` — the local half

```console
$ export GITHUB_TOKEN="$(gh auth token)"   # labels come from the GitHub API
$ just release cut minor
release: v0.0.0 → v0.1.0 — regenerating CHANGELOG.md + changelogs/
release: v0.1.0 committed and tagged (NOT pushed). Next steps:
  1. review:    git show v0.1.0
  2. publish:   git push origin main v0.1.0
  3. CI:        release.yml builds binaries + ghcr images (server, UI, client) + GitHub Release + docs
```

What it does:

1. Computes the next version from the latest **strict** `vX.Y.Z` tag
   (`v0.0.0` before the first release) — `major`, `minor` or `patch`.
   Prerelease tags never feed the version math: the bump base is the
   latest stable tag, always. With `--pre <channel>` the target becomes
   that version's next prerelease instead (below).
2. `git-cliff --tag vX.Y.Z -o` regenerates **CHANGELOG.md** and every
   non-empty **changelogs/\*.md** for the new tag (the level is explicit;
   git-cliff's auto-bump is not used). Empty domain renders leave no
   file. At a pre-release cut, `scripts/changelog-prerelease.py restore`
   then puts every earlier pre-release section of CHANGELOG.md back as its
   own tag holds it, byte for byte: the render prints pull-request-matched
   commits alone, and a pre-release's hand-worded lines live in the tagged
   file (below, "Changelog lifecycle").
3. **Breaking gate:** lists PRs labeled `BREAKING` merged since the last
   tag (`gh pr list`). If the chosen level is below what breaking changes
   require, it prints the list and asks for confirmation. Without a
   usable `gh` (missing or not authenticated) the check is skipped with a
   notice — verify manually before shipping. No `GITHUB_TOKEN` at all →
   the recipe stops before touching anything.
4. Commits `Release vX.Y.Z` and creates the **annotated** tag.
5. **Never pushes.** The push is the human review step — inspect the
   release commit, then `git push origin <branch> vX.Y.Z`.

### Bump rules

| Line | Breaking means | Everything else |
| --- | --- | --- |
| `0.x` (pre-1.0) | **minor** — `just release cut minor` (warned if you pick `patch`) | patch; minor for features is fine |
| `1.0+` | **major** — `just release cut major` (warned if you pick minor/patch) | minor for features, patch for fixes |

The warning lists the offending PRs and requires an explicit `y` to
proceed.

## Prereleases — `--pre rc|beta|alpha`

Ship an RC before the stable cut. The level stays explicit — the target
version is the same bump a stable cut would make, then the next
prerelease number **of that target version**:

```console
$ export GITHUB_TOKEN="$(gh auth token)"
$ just release cut minor --pre rc  # v0.1.0 → target v0.2.0 → tag v0.2.0-rc.1
…
$ just release cut minor --pre rc  # again: v0.2.0-rc.1 exists → v0.2.0-rc.2
…
$ just release cut minor           # the stable cut: v0.2.0 (folds the RCs)
```

### What a prerelease publishes — and deliberately does not

Since `openspec add-prerelease-client-assets` (the owner's ruling of Dec
18, reversing the Dec 15 "no pre release"): a prerelease IS a GitHub
Release, marked prerelease.

| | stable `vX.Y.Z` | prerelease `vX.Y.Z-<pre>.N` |
| --- | --- | --- |
| Binaries | GitHub Release assets | GitHub prerelease assets — the same archives, `checksums.txt` and notes as a stable cut |
| ghcr image | `vX.Y.Z`, `X.Y`, `latest` | `vX.Y.Z-<pre>.N` only — **no promotion**: `latest` never points at an RC |
| GitHub Release | yes (notes = the folded changelog section) | yes, marked `prerelease` (notes = the prerelease's folded section); never `releases/latest` |
| Docs deploy | yes | no (prereleases don't churn the public site) |

Why a release object now: the alpha.3 report asked for it — a CI recipe
needs a URL a plain curl can fetch a client from, and a 14-day run
artifact is no install path. The object is marked prerelease, so GitHub
never answers it as `releases/latest` (that redirect resolves to the
latest full release only) and the docs' recipes pin the tag. The
publish is idempotent: before `goreleaser release`,
`scripts/verify-release.sh before-publish` deletes every draft carrying
the tag (a first publish that failed midway leaves one — the release is
created as a draft and undrafted only after every upload — and so does a
tag deleted and pushed again), a published release is left to
goreleaser's replace mode (`mode: replace`, `replace_existing_artifacts`),
and after it `after-publish` counts every release carrying the tag,
drafts included (exactly one, not a draft; the eleven assets by name;
the checksums; the prerelease flag; never `latest`; the documented
download works). Everything about an RC is findable from the tag.

### Changelog lifecycle: transient sections, fold on stable

Each prerelease gets **its own changelog section** — `## [X.Y.Z-rc.N] -
date`, diffing against the previous prerelease of the same version —
with an auto-note directly under the header:

> Pre-release (rc) — not the stable cut; the client's archives on the
> GitHub prerelease vX.Y.Z-rc.N, images tagged vX.Y.Z-rc.N

So RC reviewers see exactly what changed between RCs; nothing is
overwritten. Because `just release cut` re-renders the changelog from tags
every time, git-cliff would keep re-rendering prerelease sections of
older releases forever — `scripts/changelog-prerelease.py` (run by the
recipe) applies the lifecycle rules instead:

- **prerelease cut:** keep the target version's prerelease sections
  (with the note) and put every earlier one back as its own tag holds it
  (`changelog-prerelease.py restore`, byte for byte: the render prints
  pull-request-matched commits alone, so a pre-release's notes paragraph
  and its hand-worded lines live in the tagged file — without the step
  they vanished at the next cut, the alpha.8 confirmation's D2); fold
  away prerelease sections of every other version
  (their entries already live in the released stable sections),
- **stable cut:** fold **all** same-version prerelease sections into the
  single `## [X.Y.Z]` section — union of entries, deduplicated by PR
  number — and drop the prerelease sections and their notes. The
  long-run changelog shows stable sections only; RC sections exist
  transiently while the RCs iterate.

The stable GitHub Release notes are extracted from that folded
`CHANGELOG.md` section (release.yml), so they match the changelog
byte-for-byte and include every RC-era PR.

**A dated deprecation is restated at the cut that removes it:** the
top-level `token` of a mint answer (deprecated since `v0.1.0-alpha.3` in
favour of `data.token`) is removed at the first release cut on or after
2027-02-15, and that cut's notes must restate the removal — its
announcement lives in the alpha.3 notes alone, a prerelease's notes do
not survive the stable fold (its entries do; at every later pre-release
cut its section stands as its tag holds it), and the changelog is
re-rendered whole at every cut.

## What CI publishes — the remote half

Pushing a `vX.Y.Z` (or `vX.Y.Z-<pre>.N`) tag triggers
`.github/workflows/release.yml`; the `ci` guard classifies the shape
and the jobs split accordingly:

| Job | stable `vX.Y.Z` | prerelease `vX.Y.Z-<pre>.N` |
| --- | --- | --- |
| `tag-guard` → `ci` | `tag-guard` enforces strict `vX.Y.Z` or `vX.Y.Z-(rc\|beta\|alpha).N` (rejecting `v1.2.3-weird` immediately), refuses a tag the Helm chart's `appVersion` does not name (`deploy/helm/testorama/Chart.yaml` — bumped BY HAND with the handbook's pinned tag, in the commit ahead of the cut; the release recipe writes nothing under `deploy/helm/`), and reads `scripts/test-heavy.txt`; parallel sharded Tier-2 legs (`ci-checks` + `_web-vitest`, 6 `go-sweep` shards, `go-heavy`, 4 `go-server` shards at `RACE_P=1 RACE_SLOTS=1`, caching off) converge in `ci`, which exports `shape` as the gate for everything below | same |
| `goreleaser` | In order: the notes (`changelog-prerelease.py extract`, written to `$RUNNER_TEMP/release-notes.md` — OUTSIDE the checkout: goreleaser validates the git state first and refuses a dirty tree), `scripts/verify-release.sh before-publish`, `goreleaser release --release-notes <that file>` (binaries for linux/darwin × amd64/arm64 + windows/amd64 as `tar.gz`/`zip`, `checksums.txt`, the GitHub Release whose body is the folded section of `CHANGELOG.md` — loaded by goreleaser's changelog pipe, so `.goreleaser.yml` does not disable it), `gh release edit --notes-file <that file>` (idempotent), `scripts/verify-release.sh after-publish`; `contents: write` on the job alone (openspec fix-release-publish-notes) | the same five steps; goreleaser's `prerelease: auto` marks the release by the tag (the old `prerelease` job and its 14-day run artifact are gone) |
| `docker` | Multi-arch ghcr.io images tagged `vX.Y.Z`, `X.Y`, `latest` (the server, `-ui`, `-srv`, `-client`; the version injected via `--build-arg`; the emulator registered for the client image's install) | the same images tagged `vX.Y.Z-<pre>.N` only — no `X.Y`/`latest` promotion |
| `docs` | Docusaurus site → GitHub Pages (own job, pages-scoped permissions) | — (no docs churn on prereleases) |

Every push to `main` **whose merged PR carried `BUILD:docker`**
additionally refreshes the rolling `edge` image
(`.github/workflows/docker.yml`; manual fallback: workflow_dispatch
with the `add_edge` input). Binaries and images report their
version: `testorama --version` prints the tag on release images and
`edge-<short sha>` on edge images (ldflags-injected); local builds fall
back to `dev-<sha>` or `dev`.

A push to `main` that changes a page under `docs-site/` also deploys the
docs site built from that commit (`.github/workflows/docs.yml`, openspec
add-docs-deploy), and no other push does. The docs embed the CLI help and
the API spec generated from the code: after a change to those alone,
dispatch it by hand (`gh workflow run docs.yml --ref main`, or any other
ref to re-deploy). The `ci` workflow's `ci checks` job still runs the
strict docs build on every push (`just _ci-checks`), so a broken build
reds `main` without a deploy. It runs the same `just docs build` chain as the
release workflow's `docs` job above, under the `pages` concurrency
group, which never cancels
a deploy in flight. The stable cut's own docs deploy lands after its CI
and wins by ordering; a prerelease deploys nothing. After the build the
docs mobile check (`just docs mobile-check`, openspec
fix-docs-mobile-overflow) loads the built pages at the phone widths
412, 390, 360 and 320; a page whose document is wider than the screen
fails the run before its upload — a page that pans never deploys. The
docs hit-area check follows it (`just docs hit-check`, openspec
fix-docs-copy-button-floor): every Copy button's hit area measures 44 by
44 under a coarse pointer, at the default root font size and at 14 px,
and a button under the floor fails the run the same way. The release
workflow's `docs` job runs no mobile check.

The deploy is hardened against the artifact service's listing (openspec
harden-docs-deploy-retries): `actions/deploy-pages` lists the run's
artifacts once and retries nothing — its `error_count` and
`reporting_interval` inputs govern the status poll after a deployment
exists, not that fetch — and the listing at times lags the upload (five
of the workflow's first fifteen runs failed that way). The workflow
therefore waits, at most five minutes, until the run lists the artifact
it just uploaded and no other `github-pages` artifact, and deletes the
run's stale `github-pages` artifact before the upload. A failed deploy is
therefore fixed by re-running the failed job: the re-run finds one
artifact, and a fresh dispatch is no longer needed.

## One-time setup

- **Labels** — seed from `.github/labels.yml` (e.g. with
  `gh label create`, or [crazy-max/ghaction-github-labeler]). `BREAKING`,
  `INTERNAL` and most `type:*` labels already exist on GitHub; the
  `domain:*` set, `type:deprecation` and the `BUILD:*` pair still need
  seeding.
- **GitHub Pages** — enable *Source: GitHub Actions* in repo Settings →
  Pages (the docs workflows use the actions deployment). Done
  2026-12-17: build type `workflow`, HTTPS enforced, the `github-pages`
  environment (openspec add-docs-deploy).
- **Registry** — nothing: `GITHUB_TOKEN` with `packages: write` pushes to
  ghcr.io automatically.

Tooling for local releases: [git-cliff] (labels need the GitHub API) and
optionally `gh` for the breaking-change gate.

### Before the first release

The label→group pipeline has been verified against real labeled merged
PRs, but this repository itself has no merged PRs yet. After the **first
labeled PR** merges, sanity-check the grouping before cutting v0.1.0:

```console
$ export GITHUB_TOKEN="$(gh auth token)"
$ git-cliff --config .cliff/cliff.toml --unreleased        # type groups + chips
$ git-cliff --config .cliff/cliff-api.toml --unreleased    # domain filter
```

[crazy-max/ghaction-github-labeler]: https://github.com/crazy-max/ghaction-github-labeler
[git-cliff]: https://git-cliff.org

## Alpha policy (until first stable)

- **No schema versioning ceremony**: the published surface is exactly
  `schemas/config.v1.json` + `config.latest.json`; breaking changes
  regenerate them in place. No minor snapshots accumulate, no version
  bumps, no compat promises. (`just release cut`-time exact snapshots may
  return post-1.0.)
- Demo port is 8670 (`DEMO_PORT` overrides); tailscale-style binds need
  `DEMO_ADDR=0.0.0.0:…` + `TESTORAMA_AUTH_INSECURE_BIND=1`.
- **Squash-at-quiescence list** (non-bisectable pairs — atomic, fix by
  squashing when no lane writes): `505b2b8`+`1174160` (event constants),
  `d5060f0`+`c73dbad` (user WIP pair; ReportSnapshotProp definition
  split), and the window `7d2e253..c377c21` (streaming swept the verdict
  junit_test pin two commits before model.Counts.NewFails existed; the
  verdict commit missed routes_templates + its ~14-file consumer layer,
  which the mislabeled docs catch-all `c377c21` then absorbed along with
  a stray streaming IT — every interior tree is red; catch-up #5). Do it
  at first-release prep at the latest.
- **Shared-file rule** (catch-up #5 root cause — three entanglement
  incidents: cfgfile, junit_test, routes_templates/model): lane briefs
  MUST declare shared-file touchpoints (files another lane's zone owns
  or that carry another lane's content). Before any pathspec commit,
  diff every file outside the lane's declared zone and ask whose content
  it carries; if it's foreign, either stage it with the owner's commit
  or restore it — never guess. When a lane finishes, its final message
  must enumerate every touched file including files outside its zone.
