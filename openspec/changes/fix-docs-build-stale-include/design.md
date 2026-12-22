# Design: fix-docs-build-stale-include

## 1. The readings (2026-12-22, a clone at `main` `9787ea4d`)

Three builds, one reproduction, each through the lane's own command
and each under the docs lock's law (one at a time). The logs are under
`/home/tobias/.tmp-ci/docs-cache-logs/`: a build's `*.json` is the
devtool's `--json` result, its `*.page.txt` the read of the built page
(its tags stripped, since the syntax highlighter splits a tag across
spans) and of `search-index.json`, its `*.started` and `*.finished` the
stamps. The page read greps the compose image tag by its stem
(`v0.1.0-alpha` followed by whatever the tree gave it).

| Build | The tree | On disk before | The command | `ok` | Wall | Server / client compile | The page says | The index says |
|---|---|---|---|---|---|---|---|---|
| B1 | alpha.5 | nothing: no install, no `.docusaurus`, no `build` | `./devtool docs build --json` | true | 101.3 s (the install included) | 19.71 s / 57.09 s | `v0.1.0-alpha.5` | alpha.5 on 19 pages |
| B2 | the marker `-stalecheck` appended to the include's tag | B1's: the webpack packs (940 MB), `.docusaurus` (5 MB) | the same | true | 26.7 s | 3.83 s / 5.43 s | `v0.1.0-alpha.5`: STALE | no marker |
| B3 | the marker, the tree unchanged | B2's, untouched | the same, with `DOCUSAURUS_NO_PERSISTENT_CACHE=1` in the environment | true | 97.1 s | 17.55 s / 66.6 s | the marker: FRESH | the marker, once |

The box's load was not recorded by this lane: B3's client compile ran
a quarter slower than B1's (66.6 s against 57.09 s), so the cold figure
is one reading under an unknown load (97.1 s), and the brief's reading
in its own clone (42 s warm, 80 s cold) is the quieter one. The cost
this change adds is the difference, about 40 s to 70 s a build on this
box.

The third build was spent on the cure's mechanism rather than on a
plain cold rebuild: with the very packs that lied still on disk, the
build that ignores them came out fresh, and the packs were neither read
nor rewritten (sizes and timestamps identical after B3). The tree was
restored after B3; the clone's `build/`, which showed the marker, was
removed rather than rebuilt (a fourth build was not spent, and an
absent build tells no lie: `_docs-serve-prod` and the mobile check ask
for a build when it is missing).

What the artefacts say, read without a build (`after-b2-*.txt`,
`pack-record-for-volume-page.txt`, `pack-dependency-check.txt`):

- B2 rewrote the client packs and not the server's: `server-production-en`
  kept the sizes and timestamps B1 left. The server bundle renders the
  static HTML, so it reused every module of the page.
- The server pack names the page as a module of the mdx loader: the
  loader (`...mdx-loader/lib/index.js??ruleSet[1].rules[8].use[0]`)
  applied to `.../docs/send-results/volume.md`, beside its
  `Compilation/codeGeneration` entry.
- No pack names the included file's path (zero lines, relative or
  absolute), while the packs carry the old image tag 113 times
  (client) and 81 times (server), the compose section among what they
  hold, and the marker never.

## 2. The root cause

The chain, each link cited by its symbol in the installed sources (the
versions the lockfile pins: `@docusaurus/core`, `@docusaurus/mdx-loader`
and `@docusaurus/plugin-content-docs` 3.10.2; webpack 5.112).

1. THE INCLUDE IS A PLAIN FILE READ. `snippetPlugin` in
   `docs-site/remark/snippets.mjs`, registered in
   `docs-site/docusaurus.config.ts` for the classic preset's docs and
   again for the `api` docs instance (each with its `baseDirs`),
   resolves a snippet reference through `resolvePath` and reads the
   file with `fs.readFileSync`: in `snippetBody` for a fenced snippet
   and in the markdown-include branch for a nested page. It declares
   the file to nobody.
2. THE INCLUDE RUNS INSIDE WEBPACK. A handbook page is compiled by
   `mdxLoader` in `@docusaurus/mdx-loader` (`loadMDXWithCaching`, then
   `compileToJSX` in the package's `utils`), a webpack loader on the
   rule that `createDocsMDXLoaderRule` in
   `@docusaurus/plugin-content-docs` registers for the docs
   directories. A compiled page is therefore a webpack module, and its
   generated code is what webpack's persistent filesystem cache stores.
3. THE CACHE IS KEYED ON THE MODULE'S SNAPSHOT, AND THE INCLUDE IS IN
   NO PART OF IT. `createBaseConfig` in `@docusaurus/core` configures
   `cache: { type: 'filesystem', name, version, buildDependencies }`:
   `getCacheName` gives `<client|server>-<mode>-<locale>` (the two
   directories found), `getCacheVersion` the Docusaurus version and a
   hash of the theme aliases, `getCacheBuildDependencies` the package's
   own `base.js`, `client.js` or `server.js`, and the site config. The
   packs live under `docs-site/node_modules/.cache/webpack/<name>/`.
   A cached module is reused while its snapshot holds: its resource
   (the page's markdown, unchanged), the modules it resolves, the
   files its loader declared through `this.addDependency`, and the
   build dependencies. `mdxLoader` declares exactly `options.dependencies`,
   a list fixed when `createDocsMDXLoaderRule` builds the rule; Docusaurus
   puts ONE entry there, the `__mdx-loader-dependency.json` that
   `createMdxLoaderDependencyFile` writes (the plugin's options and its
   versions metadata, rewritten each build: page-blind by design, the
   framework's own comment calls it "not a perfect solution"). Nothing
   of the vfile reaches webpack after the compile: `compileToJSX`
   returns `result.content` and `result.data.contentTitle` alone. So
   an edit to the included file leaves the page's module valid, and the
   warm build reuses the code compiled from the old include. The same
   blindness covers the plugin's own file: `snippets.mjs` is not a
   dependency of any module (the dependency file serializes the plugin
   function as `null`).
4. THE SEARCH INDEX INHERITS. `processDocInfos` in
   `@easyops-cn/docusaurus-search-local` reads each route's built
   `index.html` under the out dir when `postBuildFactory`'s
   `postBuild` runs, so a stale page gives a stale index.
5. `.docusaurus` IS NOT A CACHE OF COMPILED PAGES. It is the
   generated-files directory the build rewrites on every run (the
   registry, the routes, each doc's metadata); it holds no compiled
   page (no occurrence of the tag), and B3 came out fresh with it warm
   and untouched. (The site's `.gitignore` also lists
   `.docusaurus-cache/`: no installed package names it and no build of
   the reproduction wrote it.)

Where the defect lives: wherever a second build runs in one tree. CI
builds once per job on a fresh runner (`ci.yaml`'s `ci-checks` caches
the pnpm store only; `docs.yml` has every cache off), so no CI build is
warm. A lane's second `just check`, the master's, and the rebuild
`_docs-serve-prod` runs when it finds `build/` stale are warm.

## 3. Rulings

R1. THE CURE IS COLD BY DEFAULT (the brief's option a), through the
framework's own switch, never through a removal. The build line of
`_docs-build` becomes
`cd docs-site && DOCUSAURUS_NO_PERSISTENT_CACHE=1 pnpm run build`
(a command prefix on the one line and no export, so the generators and
no child that outlives the recipe see it). `createBaseConfig` reads the
variable in `getCache` and leaves webpack's `cache` unset, and a
production compile's default is no cache at all (webpack's own table).
The evidence it works on the installed version is B3: the lying packs
on disk, the build fresh, the packs untouched.

Why the switch and not `rm -rf` of the cache directories (the by-hand
cure of the fact): a removal makes the build cold but still pays the
cache's WRITE at the end of every build (940 MB in B1) for a directory
nothing will read again; a removal deletes a directory a running
`just docs serve` may be using (by `getCacheName`'s rule the preview
server's own pack would be `client-development-en`, under the same
parent: a reading from the source, section 5); and
`.docusaurus` needs no removal (design 2, item 5). The recipe removes
no directory. A cache left by earlier builds is dead weight (about
1 GB a clone) until a developer removes it by hand; the README says so
once, and no recipe does it for them.

What a developer loses: the warm compile, once per `just check` (its
one docs build), once per `just docs build`, and twice per
committed-tree check (R3). Measured today, 26.7 s becomes 97.1 s in the
lane's clone; the brief read 42 s becoming 80 s. What nobody loses:
`just docs serve`, the writing loop, is untouched. What is gained:
about 1 GB of disk a clone once the dead cache is removed, and a build
that cannot lie. No opt-in warm build is offered: the lint gate's
precedent stands (a reading from a reused cache is not evidence), and
a knob is the same defect at the end of a flag.

R2. THE INCLUDE IS NOT MADE CACHE-AWARE HERE (the brief's option b),
and the spec says why it cannot be done where the include lives. From
inside the remark plugin there is no path to webpack's dependency
graph: the transform receives a vfile, and `compileToJSX` hands webpack
`content` and `contentTitle` alone; the loader's one dependency hook,
`options.dependencies`, is fixed per rule, not per page (Docusaurus's
own use of it, the page-blind dependency file, is the proof). It could
be done BESIDE the plugin: a second loader on the same rule, running
on the page's raw source before the mdx loader, resolving every snippet
reference with the plugin's own resolver (markdown includes recursed)
and calling `this.addDependency` for each; attached through a local
site plugin's `configureWebpack` by finding the mdx loader's rule and
appending to its `use` list. That is webpack-internals work inside
another product's build, unproven until a warm build shows it, and it
covers the snippet seam alone: every other read the bundler cannot see
(the plugin's own file today) stays a lie. Truth over speed: R1 stands
now. If the cold cost ever hurts, the follow-up
`add-docs-include-cache-dependency` is the place, and R3's second build
is the bar it must clear: with the cache back on, the leg stays green
only if the include is truly a dependency. The lane returns the item to
the master's queue with this sketch (tasks 7).

R3. THE PIN IS THE DOCS LEG'S SECOND BUILD (the brief's item 3). The
committed-tree battery's docs leg, `battery-docs`, already builds the
landed sha whole in a private `git clone --local` under `$TMPDIR` that
its trap removes on every exit path: exactly the world a two-build
probe needs, since the probe edits a tracked file and nothing it
touches outlives the leg. After the drift check (`git status
--porcelain`, which must come first: the probe's edit is a tracked
change) the leg runs three steps:

1. `node "$d/scripts/docs-include-freshness.mjs" plant "$d"` reads
   the include's anchor line and the FIRST build's page, reds naming
   the pair when the page does not show the anchor (a rotted pair, or a
   build that embeds nothing: never a pass), then appends the marker
   to the include's anchor line in the clone;
2. `(cd "$d" && just _docs-build)`, the whole recipe under its lock,
   like any build (between the two builds a waiter may take the lock:
   it builds its own tree, and the clone is private);
3. `node "$d/scripts/docs-include-freshness.mjs" verify "$d"` reads
   the second build's page with its tags stripped and its
   `search-index.json`, and reds naming the page, the included file and
   the marker when the marker is absent from either.

The script is the clone's own (the landed sha's), as the build is. Its
lines carry the leg's `battery-docs:` prefix, and the leg's last line
times the probe apart (`the include-freshness probe N s (a second
build)`), as it times the first build today. The index is read with
the page although the search plugin builds it from the page (design 2,
item 4), so that a search plugin which ever kept a cache of its own
could not pass a lying index. The leg asserts NOTHING about a pack's
presence under the clone's `node_modules/.cache`: that idea was
considered and rejected (the review of record, Q3), because R2's
follow-up brings the cache back on, correctly, and the behavioural pin
alone is the bar.

The tier: beside the ladder, in the committed-tree battery (`just
check committed-full`, the master's gate after every landing; `just
battery-docs` by hand after a landing that touches no Go). Never Tier 1
or Tier 2: Tier 2's `just check` keeps its one docs build (a second
would tax every lane gate for an oracle the battery already runs), and
`just release` keeps its one (the same oracle on the same tree would
double that battery's docs time for nothing). The cell is slow by
nature, it builds twice: the leg goes from one cold build to two, and
its wall grows by one cold build, about 100 s on a quiet box (B3) and
187 s at the page's recorded load (its one build under a load of 6 to
12). No timing bound is
added or widened (L3 is untouched): the figure the page carries for
the leg is a cost, not a bound the recipe enforces, and it moves with
the second build.

THE MUTANT: R1's switch removed from the build line of `_docs-build`.
On that tree the leg's second build reuses the first's cache and the
page keeps the first's include: the leg reds naming the page, the
include and the marker. On the cured tree both builds are cold and the
leg is green. THE RED RUN (law L4) is task 4's: the implementer runs
the leg in a throwaway clone that carries the mutant, records the red
lines in the change's `evidence.md`, then the green run on a throwaway
clone of the cured tree, with both timings. The same cell guards an
upgrade of the docs framework: a version that stopped honouring the
switch would land red here, not in a lane's reading.

R4. TWO TEETH IN `cmd/devtool`, BOTH RUN BY TIER 1'S SWEEP (a unit pin and
an integration cell: the refusals start node), because the leg runs after
landings and takes minutes while the mutant must red in seconds
wherever the devtool's tests run (Tier 1's sweep of every non-server
package).

- THE STATIC PIN (the idiom of `TestJustfileWebGatesCarryThePoolCap`:
  the justfile read with `os.ReadFile`, a recipe's body sliced from
  its header to the next header). It pins three facts: the `_docs-build`
  body carries `DOCUSAURUS_NO_PERSISTENT_CACHE=1 pnpm run build` on its
  build line and no `rm` over `node_modules/.cache` or `.docusaurus`
  (a comment may name them: the pin reads commands, not prose); the
  `_docs-serve` body carries no such switch (R1: the
  preview server keeps its own); the `battery-docs` body carries the
  `plant` call after its `git status --porcelain` and before its last
  `just _docs-build`, and the `verify` call after it (R3's order).
- THE PROBE'S OWN REFUSALS (the idiom of `TestDocsShotsGate`: the node
  script run on a tree the test fabricates under `t.TempDir()`, no
  docs build). With a built page that carries the anchor, `plant`
  exits 0 and the include gains the marker; `verify` on a page without
  the marker, or with it on the page and not in the index, exits 1
  naming the page, the include and the marker (the defect, fabricated);
  `plant` on a first build's page without the
  anchor exits 1 naming the pair (rot, never a pass). Node's absence
  is handled as `typos_count_test.go` handles it.

Each test names its mutants in its comment (law L4): for the static
pin, the switch dropped from the line, a probe call dropped or moved
before the drift check, a removal added to the recipe; for the
refusals, a `verify` that exits 0 on a missing marker or reads the page alone, a `plant` that
skips the anchor check.

R5. THE PROBE'S PAIR IS ONE COMMITTED PAIR, and it rots loudly. The
page `docs-site/docs/send-results/volume.md` embeds the `compose`
section of `examples/config/volume-watch/docker-compose.yml`; its
built page is `docs-site/build/send-results/volume/index.html`. The
anchor is the section's image line (the `image:
ghcr.io/burgdev/testorama:` line, read from the tree when the leg
runs); the marker appends `-docs-freshness-probe` to that line's tag.
The pair is a table in the script. A discovery walk (every page, every
snippet, each route derived) was ruled out: a route's derivation
depends on front matter and on number prefixes, and a discovery bug
walks nothing and passes silently, the class law L4 forbids; a
committed pair that no longer holds reds naming itself and is re-pinned
in one line. `plant` checks three things before it edits: the page's
source names the include, the include carries the anchor line, and the
first build's page shows the anchor once its tags are stripped.
Nothing in `_docs-build` parses the compose file (the build reads it
as text, through the plugin), no other tracked file names it but the
page, and no step of the recipe reads `examples/` or an image tag, so
the marker trips no gate inside the leg and the marked file builds as
the tree's does.

R6. THE WORDS THAT MOVE (the brief's item 4), and the words that do
not. No line of the handbook or of the test-strategy page speaks of
the docs build's cache today; the lines that state what the build or
the leg costs, and the lines that describe the leg, move:

- `justfile`, the comment block of `_docs-build`: the cold law, its why
  (design 2 in a sentence) and the measured cost, beside the lock's law
  the block already carries.
- `justfile`, the comment block of `battery-docs`: the probe, its order
  after the drift check, and its cost (a second build).
- `docs-site/README.md`: one paragraph beside its sentence that names
  `just docs build` as the strict gate: the build is cold on every run,
  why (a changed include is invisible to the bundler's cache), the
  cost, the by-hand removal of the two production packs left by earlier
  builds (`just docs serve` keeps its own pack under the same parent),
  and that `just docs serve` is outside the cold law.
- `docs-site/docs/developers/test-strategy.md` (the test-strategy
  page): the batteries table's `just battery-docs` row gains the probe
  and its new cost; the last-gate section's description of the leg
  gains the second build, and its sentence "The whole build is three to
  four minutes; a cold clone adds the installs" gives way to the cold
  law's (the recipe builds cold on every clone; the leg builds twice).
- `DEVELOPMENT.md`: the catchup-battery row's description of the leg
  gains the probe.
- No law is added to the page: a law needs a ledgered item behind it
  (the page's own rule), and this change's sentence sits in the
  last-gate section as the lint section's fresh-cache paragraph does.
- What does not move: `ci-release`'s requirement "The docs build is
  serialized across lanes" (the lock's law, the brief's item 5: one
  build at a time, the wait ends on the fact), the three-tier ladder's
  text, the devtool's `Result` (the shape of the `--quiet --json` line:
  `ok`, `command`, `exit_code`, `duration_ms`, `tail`), every file
  under `.github/workflows` (CI's cold build).

## 4. The acceptance at a glance

| Pin | Where it runs | What it pins | The mutant that reds it | Cost |
|---|---|---|---|---|
| The static pin (`cmd/devtool`, the justfile read) | Tier 1's sweep | The recipe's build line carries the switch and its body has no `rm` over a cache directory; `_docs-serve` carries none; the leg's two calls stand in R3's order | The switch dropped; a probe call dropped or moved before the drift check; a removal added | Seconds |
| The probe's refusals (`cmd/devtool`, the script on a fabricated tree) | Tier 1's sweep | `verify` reds without the marker in the page or in the index and names page, include and marker; `plant` reds without the anchor and names the pair | A `verify` passing on a missing marker, or reading the page alone; a `plant` skipping the anchor check | Seconds |
| The leg's second build (`just battery-docs`) | Beside the ladder: the committed-tree battery after every landing, and by hand | A second build after an include changed shows the change | R1's switch removed from `_docs-build` | One more docs build (about 100 s cold on a quiet box, 187 s at the page's recorded load) |

## 5. Out of scope

- THE PREVIEW SERVER (`just docs serve`, the brief's "docs dev keeps
  its own") is untouched. A reading from the source, NOT RUN by this
  lane: `createBaseConfig` gives the dev server the same filesystem
  cache under its `client-development-en` name unless the switch is
  set, and webpack's watcher watches only the files it knows, so a
  restarted preview server after an include-only change, and a live
  one after an include is edited, are expected to keep the old include.
  Unverified; it is the follow-up's first question (a cache-aware
  include would serve the build and the preview server both).
- CI: cold by construction; no workflow changes.
- The cache-aware include itself (R2).
- The dead caches on the box: a developer's or the master's by-hand
  removal, never a recipe's.
