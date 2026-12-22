# Proposal: fix-docs-build-stale-include

## Why

The fact, as the brief of 2026-12-22 states it: in a clone whose docs
build was warm, after a change that edited ONLY an included file
(`examples/config/volume-watch/docker-compose.yml`: the tag on its image
line moved from alpha.4 to alpha.5), `./devtool docs build --quiet
--json` answered `"ok": true` in 42 s and the built page
`send-results/volume` STILL showed the old tag (and `search-index.json`
too): the page's markdown (`docs-site/docs/send-results/volume.md`,
which includes the example through
`--8<-- "examples/config/volume-watch/docker-compose.yml:compose"`)
was unchanged. After removing `docs-site/node_modules/.cache` (969 MB)
and `docs-site/.docusaurus`, the same build (80 s) showed the new tag.
CI builds cold (a fresh runner), so the published site was not
affected; a warm local build, a lane's or the master's, tells a
falsehood.

The lane reproduced it in its clone at `main` `9787ea4d` with three
builds through the lane's own command (design 1). Cold, the built page
showed the tree's tag. With a marker appended to the included file's
tag and the build run warm, `ok` came in 26.7 s and the page still
showed the old tag. With the same lying cache left on disk and the docs
framework's persistent-cache switch set in the environment, `ok` came
in 97.1 s and the page showed the marker. The root cause is named with
its evidence in design 2: the include is read by a plain file read
inside webpack, webpack's persistent filesystem cache keeps the
compiled page, and nothing tells webpack that the page depends on the
included file.

## What changes

- The strict docs build is COLD on every run. `_docs-build` runs the
  site's production build with `DOCUSAURUS_NO_PERSISTENT_CACHE=1`, the
  docs framework's own switch (design R1). The bundler cache is neither
  read nor written; the recipe removes no directory; `just docs serve`
  (the brief's "docs dev") is untouched. The cost is the cold compile
  on every run: 26.7 s warm against 97.1 s cold in the lane's clone
  today, 42 s against 80 s in the brief's reading.
- The docs leg of the committed-tree battery (`just battery-docs`)
  builds a SECOND time. After its drift check it changes, in its own
  clone, the image tag of the compose file the volume guide embeds,
  builds again, and reds naming the page and the included file when the
  second build keeps the first's content (design R3).
- Two teeth in `cmd/devtool`, both run by Tier 1's sweep (design R4): a
  unit pin, a static read of the recipe's line and of the leg's two probe
  calls, and an integration cell, the probe script's own refusals on a
  fabricated tree (it starts node).
- The words that move with them (design R6): the two recipes' comments,
  `docs-site/README.md`, the test-strategy page's leg row and
  last-gate section, `DEVELOPMENT.md`'s catchup-battery row.
- What stays (the brief's item 5): the docs lock's law (one build at a
  time; the leg's second build takes the lock like any build), the
  `--quiet --json` result line's shape, CI's cold build.

## Capabilities

### New capabilities

None.

### Modified capabilities

- `docs`: gains the requirement "A docs build tells the truth of the
  files its pages include" (the truth of an include across builds, the
  cold recipe, what the recipe may not do, its mutant).
- `ci-release`: "The committed tree is the last gate" gains the docs
  leg's second build and one scenario; every word of its letter stays.

## The brief's asks, carried verbatim

The owner's instructions are spec content. The brief's "What the spec
must state" (each a decision with its why; a ruling the lane takes is
named as the lane's for the reviewer):

> 1. THE ROOT CAUSE: which cache, keyed on what, why an included file's
> change is invisible to it (cite the plugin and the config by name).
> 2. THE CURE, ruled among: (a) the build recipe runs COLD by default
> (the cache directories removed before the build; `docs dev` keeps its
> own) with its cost named (about 40 s on this box); (b) the include
> made cache-aware (the included file becomes a dependency the cache
> honours: say HOW in this pipeline, with the evidence it works, or why
> it cannot); (c) both or another. Weigh truth over speed: a gate's
> build must tell the truth; say what a developer loses.
> 3. THE PIN: a test or gate cell that reds on a tree that carries the
> defect (a warm build after an included file changes must show the
> change): its shape, its cost (it builds twice), where it runs (a slow
> cell, the tier it belongs to: read `openspec/specs/test-strategy` and
> `ci-release` for the tiers), and the mutant it reds.
> 4. THE RECIPES' WORDS: the handbook's and the test-strategy page's
> lines on the docs build's cache, if any move (the nearest
> capabilities: find them: `ci-release`, `docs`, `test-strategy`).
> 5. WHAT STAYS: the lock's law (one build at a time: L2), the build's
> `--quiet --json` result line, CI's cold build.

| Ask | Where the spec answers it |
| --- | --- |
| 1. The root cause | Design 2, each link cited by its symbol in the installed sources |
| 2. The cure | Design R1 (option a, through the framework's switch) and R2 (option b: why not, from where the include lives) |
| 3. The pin | Design R3 (the docs leg's second build, its tier, its mutant) and R4 (the Tier 1 teeth); design 4's table |
| 4. The recipes' words | Design R6 |
| 5. What stays | Design R6's last bullet, the deltas (no word of the lock's requirement moves) |

## Impact

- Recipes: `justfile`, two recipes only: `_docs-build` (its build line
  and its comment block) and `battery-docs` (its probe steps and its
  comment block).
- New files: `scripts/docs-include-freshness.mjs` (the probe, `plant`
  and `verify`) and `cmd/devtool/docs_build_cache_test.go` (the
  Tier 1 teeth).
- Docs: `docs-site/README.md`, `docs-site/docs/developers/test-strategy.md`,
  `DEVELOPMENT.md`.
- Specs: `docs` (one requirement added), `ci-release` (one requirement
  modified, its letter carried whole).
- Lanes: every docs build in a warm clone takes the cold time from the
  landing on. The two production packs under
  `docs-site/node_modules/.cache/webpack/` left by earlier builds are read
  by nothing after the change (`just docs serve` keeps its own
  `client-development-en` under the same parent): dead weight
  (about 1 GB a clone; twelve clones under `$TMPDIR` carried one when
  this spec was written) until a developer removes it by hand.
- The committed-tree battery: its docs leg builds twice. Its wall
  grows by one cold build: about 100 s on a quiet box (B3), 187 s at
  the load the test-strategy page records for its one build.
- No UI review is owed (A18): the diff under `web/src` is empty, and
  the pages whose text changes are docs.
