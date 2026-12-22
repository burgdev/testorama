# Evidence: fix-docs-build-stale-include

The implementer's runs on the clone `/home/tobias/.tmp-ci/docs-cache-impl`
(branch `fix-docs-build-stale-include`, the approved spec at `2e22cc7b`
plus the change as it stands, uncommitted: the master lands). The logs
live under `/home/tobias/.tmp-ci/docs-cache-impl-logs/` and are never
committed; this file carries their result lines. Every build ran under
the docs lock's law, one at a time; every Go cell through the devtool
under the compile slot. The box's load during the leg's two runs was 4 to
5 (`load-before-green.txt`, `load-after-green.txt`): none of the timings
below is a quiet-box reading.

## 1. Red first (the cells before the cure)

- `pin-static-red-first.log`: `TestDocsBuildRecipeCarriesTheColdSwitch`
  written before the recipe moved, through
  `scripts/compile-slot.sh ./devtool test 'DocsBuild' './cmd/devtool'`,
  reds naming the recipe and the line:

  ```text
  justfile: the _docs-build recipe's build line carries no "DOCUSAURUS_NO_PERSISTENT_CACHE=1 pnpm run build": "cd docs-site && pnpm run build" — the bundler would reuse an earlier build's cache, and a changed include would stay invisible (fix-docs-build-stale-include, design R1)
  justfile: the battery-docs recipe runs `just _docs-build` on 1 lines; want 2 (the build, then the probe's second build) (fix-docs-build-stale-include, design R3)
  justfile: the battery-docs recipe carries no "docs-include-freshness.mjs" plant call — the marker is never planted and the second build proves nothing (fix-docs-build-stale-include, design R3)
  justfile: the battery-docs recipe carries no "docs-include-freshness.mjs" verify call — a stale second build would pass (fix-docs-build-stale-include, design R3)
  ```

  (The last two lines carry a stray quote in that log: the `probe`
  constant of the first draft ended in one; cured before any green run.)
- `refusals-red-first.log`: `TestDocsFreshnessProbeRefusals` written
  before the script existed, red: `Cannot find module
  '.../scripts/docs-include-freshness.mjs'` (`MODULE_NOT_FOUND`), the
  cell's own line under it: `want exit 0, a battery-docs line naming the
  marker and the include, nothing on stderr`.
- Green on the tree after the recipe and the script landed
  (`teeth-green-task4b.log`): `ok github.com/burgdev/testorama/cmd/devtool
  1.461s` for the focus
  `DocsBuild|DocsBattery|DocsFreshness`.

## 2. The static pin under its mutants (each in a scratch copy, never the tree)

`scratch.sh` clones the lane's working tree into a throwaway under
`$TMPDIR` and commits it there (pushed nowhere); `mutants.py` applies ONE
mutant and prints its diff (`mutant-<name>.diff`: the file's sha256 before
and after); `run-mutants.sh` runs the cell there through the scratch's own
devtool (`mutant-<name>.log`, `.rc`). Every mutant red, rc 1, naming the
recipe and the line:

| Mutant | The edit | The red line (the static pin's `t.Errorf`) |
| --- | --- | --- |
| `m1-switch-dropped` | `cd docs-site && pnpm run build` (the switch gone) | the _docs-build recipe's build line carries no "DOCUSAURUS_NO_PERSISTENT_CACHE=1 pnpm run build": "cd docs-site && pnpm run build" |
| `m2-removal-added` | `rm -rf docs-site/node_modules/.cache/webpack` added before the build line | the _docs-build recipe removes a cache directory: "rm -rf docs-site/node_modules/.cache/webpack" — the recipe removes nothing |
| `m3-serve-switch` | the switch prefixed to `_docs-serve`'s `docusaurus start` line | the _docs-serve recipe carries the persistent-cache switch: "@port=..." — the preview server is outside the cold law |
| `m4-plant-dropped` | the leg's `plant` block removed | the battery-docs recipe carries no "docs-include-freshness.mjs" plant call |
| `m5-plant-before-drift` | the `plant` block moved before the drift check | the battery-docs recipe's order is build 40, drift 48, plant 42, build 57, verify 59 (body lines); want the first build, the drift check, plant, the second build, verify |
| `m6-verify-dropped` | the leg's `verify` block removed | the battery-docs recipe carries no "docs-include-freshness.mjs" verify call — a stale second build would pass |
| `m7-one-build` | the second `just _docs-build` removed | the battery-docs recipe runs `just _docs-build` on 1 lines; want 2 |

Summaries: `mutants-static-summary.txt`, `mutants-refusals-summary.txt`.

## 3. The probe's refusals under their mutants (the script, in a scratch copy)

| Mutant | The edit | The cases that red (and only those) |
| --- | --- | --- |
| `m8-verify-blind` | `if (!onPage \|\| !inIndex) {` becomes `if (false) {` | "verify on a stale page and index: exit 0; want 1", and both half cases (the marker on the page alone; in the index alone) |
| `m9-verify-page-alone` | `const inIndex = index.includes(...)` becomes `const inIndex = onPage` | "verify with the marker on the page and not in the index: exit 0; want 1" alone |
| `m10-plant-no-anchor` | `if (!firstPage.includes(anchor)) {` becomes `if (false) {` | "plant on a page without the anchor: exit 0; want 1" alone |

## 4. The docs leg's two runs (`just battery-docs <sha>`, a throwaway clone each)

`run-leg.sh` clones the lane's tree into `$TMPDIR/docs-cache-scratch-<name>`,
commits the mutant there when one is named, and runs the leg from the
throwaway by its own recipe (under the compile slot, `GOFLAGS=-p=4
GOMAXPROCS=4`). The leg makes its own private clone under
`$TMPDIR/battery-docs.*`, removed by its trap on every exit path (checked
after each run: none left). The throwaway is removed after its run.

### THE RED RUN (`leg-red.log`: the mutant `m1-switch-dropped` committed at `2cc8d985`)

The first build cold (`Server: Compiled successfully in 25.85s`, `Client:
Compiled successfully in 1.42m`); the second build WARM on the pack the
first wrote (`Server: Compiled successfully in 7.95s`, `Client: Compiled
successfully in 10.45s`), and the page still the first build's:

```text
battery-docs: planted "-docs-freshness-probe" on the anchor line of examples/config/volume-watch/docker-compose.yml ("image: ghcr.io/burgdev/testorama:v0.1.0-alpha.5-docs-freshness-probe"; the page docs-site/docs/send-results/volume.md embeds the `compose` section, and the first build's page shows the anchor)
battery-docs: verify refused: the second build kept the first build's content of the include examples/config/volume-watch/docker-compose.yml — the marker "-docs-freshness-probe" is absent from both:
battery-docs:   the page docs-site/build/send-results/volume/index.html does not show the marked line "image: ghcr.io/burgdev/testorama:v0.1.0-alpha.5-docs-freshness-probe"
battery-docs:   the index docs-site/build/search-index.json does not carry the marked tag "v0.1.0-alpha.5-docs-freshness-probe"
battery-docs:   the page docs-site/docs/send-results/volume.md embeds the include, and the clone's tree carries the marker
battery-docs:   the docs build reused an earlier build's cache: on a tree whose _docs-build carries DOCUSAURUS_NO_PERSISTENT_CACHE=1, this red means the docs framework stopped honouring the switch (fix-docs-build-stale-include, design 2)
battery-docs: red at 2cc8d98592dfb45f1228f6056016bf530c91bcee: the second docs build kept the first build's include (the docs build reused an earlier build's cache: _docs-build's DOCUSAURUS_NO_PERSISTENT_CACHE=1 is gone from the tree, or the docs framework stopped honouring it)
```

rc 1; the wall 3 m 08 s (13:30:18 to 13:33:26). The leg names the page,
the include and the marker, as the spec's mutant requires.

### THE GREEN RUN (`leg-green.log`: the change's tree as it stands, committed at `cd479e91`)

Both builds cold (`Server 31.53s / Client 1.66m`, then `Server 24.84s /
Client 1.30m`), the marker on the page and in the index:

```text
battery-docs: cd479e914167b1edf096735e9982e1c88e68638b (a local clone under /home/tobias/.tmp-ci/battery-docs.bLiGEx, removed on exit)
battery-docs: planted "-docs-freshness-probe" on the anchor line of examples/config/volume-watch/docker-compose.yml ("image: ghcr.io/burgdev/testorama:v0.1.0-alpha.5-docs-freshness-probe"; the page docs-site/docs/send-results/volume.md embeds the `compose` section, and the first build's page shows the anchor)
battery-docs: fresh: the second build's page docs-site/build/send-results/volume/index.html and the index docs-site/build/search-index.json carry "v0.1.0-alpha.5-docs-freshness-probe" of the include examples/config/volume-watch/docker-compose.yml (the page docs-site/docs/send-results/volume.md embeds it)
battery-docs: green at cd479e914167b1edf096735e9982e1c88e68638b (the docs build 156 s, the include-freshness probe 111 s (a second build, 111 s of it), the leg 275 s; no clone left under /home/tobias/.tmp-ci)
```

rc 0; the wall 4 m 37 s (13:33:44 to 13:38:21). Both builds timed in the
last line, as the `ci-release` scenario asks; the probe timed apart, as
design R3 asks. The page's row carries these two readings (156 s and
111 s under a load of 4 to 5).

## 5. The gates (each logged once; `--quiet --json` results read as JSON)

| Gate | The log | The result |
| --- | --- | --- |
| The docs build through the changed recipe, on the lane's clone (which never built) | `docs-build-final.json` | `"ok": true`, `duration_ms` 146770 (the install included), `Server: Compiled successfully in 28.67s`, `Client: Compiled successfully in 1.52m`; `docs-site/node_modules/.cache` absent after it (`docs-build-final.cache-after.txt`); the tree's status identical before and after (`docs-build-final.status-before.txt`, `-after.txt`: the generators moved no tracked file) |
| The docs leg by its recipe (the green run of section 4) | `leg-green.log` | green, both builds timed (section 4) |
| The docs leg on the mutant (the red run of section 4) | `leg-red.log` | red naming page, include and marker (section 4) |
| `scripts/compile-slot.sh ./devtool test 'DocsBuild\|DocsBattery\|DocsFreshness' './cmd/devtool'` | `teeth-green-task4b.log`, and after the lint's fix `fixround-teeth.log` | `ok github.com/burgdev/testorama/cmd/devtool 1.461s` (both) |
| The whole `./cmd/devtool`, once | `devtool-whole.log` | `ok github.com/burgdev/testorama/cmd/devtool 32.594s` (`-race`, `-count=1`) |
| `./devtool build` | `devtool-build.json` | `"ok": true`, 2648 ms |
| `openspec validate fix-docs-build-stale-include --strict` | `openspec-validate.txt`, `-2.txt` (after the ticks) | `Change 'fix-docs-build-stale-include' is valid`, rc 0 |
| The assembler `--check --root .` | `assembler-check.txt` (`build-deltas.py` and `docs-added.spec.md` copied from the spec lane's logs, identical: `assembler-identity.txt`) | `docs/spec.md: on-disk == derivation`, `ci-release/spec.md: on-disk == derivation; previous letter 445 words, lost 0`, `assembler: OK`, rc 0 |
| `./devtool typos` | `typos.json` | `"ok": true`, `typos: 2 findings over 5116 files ... OK — 2 at or under the dictionary's recorded count 2` (the two recorded, outside this change) |
| `bash scripts/check-vocabulary.sh`, and the L-word plus the two-word forms over the untracked files by hand | `check-vocabulary.txt`, `vocab-untracked.txt` | `vocab: OK — 3337 files walked`; 0 in the zone's files; the two-word hits are four pre-existing lines outside this change's edits (three of the test-strategy page, `DEVELOPMENT.md`'s "a finished, queryable test run": handbook drift reported to the master, not side-fixed) |
| `file:line` citations over the change's files | `file-line-citations.txt` | 1: the spec's own quotation of the stale citation in `tasks.md` (round 2 of the review ruled it lawful and self-liquidating; the page's copy reads 0) |
| `./devtool lint`, once | `lint.json` | red on ONE finding, this change's: QF1001, could apply De Morgan's law (staticcheck), at the static pin's one-line order condition in `TestDocsBuildRecipeCarriesTheColdSwitch`; the void-directive guard green (1337 files) |
| The fix round's re-check (A17: the focused cells and their mutant, the package's lint) | `fixround-teeth.log`, `fixround-m5.txt`, `fixround-lint-pkg.log` | the focused cells `ok 1.461s`; `m5-plant-before-drift` still red at the order check's `t.Errorf` in `TestDocsBuildRecipeCarriesTheColdSwitch`; `golangci-lint run ./cmd/devtool/...` on a fresh private cache under `FAIL_ON_WARNINGS=1`: `0 issues.` Its exit 2 is the scope's artifact: the `.golangci.yml` exclusion rule for `internal/ingest/`'s G701 is unused when that package is not linted, a warning the whole-tree run does not raise (its one finding was the QF1001). The whole-tree lint's next run is the master's committed-tree check. |

The shellcheck the brief names over the recipes: `dev lint` reads Go
alone (`scripts/lint-directives.sh`, then `golangci-lint run ./...`; the
workflow files' actionlint runs in CI), so none was owed; the justfile's
parse was checked by `just -n battery-docs` and `just --list`
(`justfile-parse.log`).
