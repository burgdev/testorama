# Proposal: improve-build-time

## Why

On the advisor's build-time proposals, 2026-12-26, the owner, verbatim:
"Okay, do all u recommanded". And, for the whole of the work, the
owner: "During you development make also make sure web performance is
good and feels snappy".

The advisor measured this box (the record:
`_work/briefs/buildtime-review-opus-1226.md`, git-ignored, in the
master's worktree). Two of the three causes are configuration:

1. **The web type check is never warm.** The app and test projects do
   not set `incremental`, so `vue-tsc -b` checks everything again on
   every run: 3:16 and 3.5 GB with nothing changed.
2. **Every new clone compiles our Go packages again.** Without
   `-trimpath`, Go's cache key holds the clone's directory: 1:48 before
   a new clone's first `internal/server` test starts, 6 s in a warm one.
3. **Contention.** The same type check took 1:34 at load 6 and 4:22 at
   load 20, and two of them at once need 7 GB of a 31 GB box that also
   runs Paseo, the demo and the lanes.

The lanes made 171 clones and 172 web builds in four days.

## What changes

- **The type check is incremental** and refuses to trust a timestamp it
  should not (R1). A warm check with nothing changed: 0.3 s.
- **A new clone starts from a seed** of the type check's cache, made at
  each landing (R1). A new clone's first check: about 20 s.
- **`-trimpath` in the devtool's Go flags**, so every clone shares one
  set of compiled packages (R2). Four test helpers that find the tree
  through the compiler's file names are fixed first.
- **The web gate** (R3): one type check or web bundle at a time on the
  machine, started only with 6 GB available; Go keeps its two slots;
  the web suite takes four workers on a loaded box; the kernel ends a
  build before it ends Paseo.
- **vue-tsc stays at 3.4.2 here** (R4): 3.4.4 peaks at 2.60 to 2.62 GB,
  above the 2.4 GB bar, and 3.4.5 is inside its cooldown; the follow-up
  `upgrade-vue-tsc` measures it from 2026-12-28 09:02 UTC.
- **A count, no code** (R5): how many of the lanes' web builds repeat a
  tree. The number goes into the record; a later change decides on a
  shared `web/dist`.

## What does not change

- No product code and no pixel: `web/src` has an empty diff. The
  owner's second sentence is held by that and by one check: the bundle
  built before and after this change is the same, file for file (the
  build's own dates aside), so the app loads and feels as it does today.
- The compile slot's law (A11) stands as written: at most two heavy
  gates at once, a web build among them.
- The whole web suite runs once per lane at its end and once at the
  battery. Running only the related specs was measured and DECLINED
  (R7): 124 of the 339 spec files read sources from disk, which
  `vitest related` cannot see, and adding them back removes the gain.
- The landing train's committed-tree check stays a full check
  (`--force`): it never reads a cache.

## Impact

- Code: the two web tsconfigs, `web/package.json`, a
  type-check wrapper and a seed script (new), `scripts/compile-slot.sh`,
  `scripts/web-workers.sh`, the four evidence-pair scripts, the
  `justfile`'s web recipes, `cmd/devtool`, three test files of
  `internal/server` and one of `cmd/testorama-srv`. The design's zone
  map names every file.
- Specs: `ci-release` (two requirements modified, two added),
  `test-harness` (one added).
- Docs: `DEVELOPMENT.md` gains "The lane caches"; the `lane-worker`
  and `lane-master` skills' command lines name the new entry points.
- Size: about 35 files outside `openspec/`, landed in two lots (the
  design's zone map): the Go flag and the web gate, then the type check.
- Reviews: the code review alone (A18), its proof the empty `web/src`
  diff.

## For the owner's decision (OPTIONAL, not part of this change until the owner says so)

**The question:** may reviewers, evidence pairs and journey rebuilds
build the web app without the type check?

It changes the lane law, so it is the owner's to rule. No requirement,
task or file of this change depends on it.

**The advisor's middle way:**
- the implementer checks types once before the handoff, logs it, and
  checks again after a fix round;
- reviewers, evidence pairs and journey rebuilds bundle only: their
  commit is already checked;
- the lander runs the full check with `--force`.

**What it saves:** at most 50 to 55 minutes of lane time a day at
today's check time (up to 116 of 172 builds would skip it). With this
change landed a check costs 0.3 s to about a minute in most clones, so the saving
shrinks to a small part of that. **Recommendation:** land this change,
read the lanes' logs for a few days, then decide.

**The exact lines it would change**, in
`.agents/skills/lane-worker/SKILL.md`:

- today: "**FAST checks during work** (the owner's ruling):
  build/vue-tsc, focused tests, zone lint."
- would read: "**FAST checks during work** (the owner's ruling): the
  bundle, focused tests, zone lint. THE TYPE CHECK runs once before the
  handoff and once after each fix round, its log named in the handoff;
  a reviewer, an evidence pair or a journey rebuild of that commit
  bundles only (`dev web bundle`)."

In `AGENTS.md`, A9 would gain one sentence: "The lane's logged type
check is one of the gates read; a handoff without it is returned."
It would also need a bundle-only script and recipe, and the four
evidence-pair scripts moved to it.
