# Tasks: fix-docs-build-stale-include

The zones (this change's zone map; nothing else is touched):

- `justfile`: `_docs-build` (its build line, its comment block) and
  `battery-docs` (its probe steps, its comment block). No other recipe.
- `scripts/docs-include-freshness.mjs`: new (the probe, `plant` and
  `verify`).
- `cmd/devtool/docs_build_cache_test.go`: new (the Tier 1 teeth).
- `docs-site/README.md`, `docs-site/docs/developers/test-strategy.md`,
  `DEVELOPMENT.md`: the words of design R6.
- `openspec/changes/fix-docs-build-stale-include/`: the lane's own.

The master alone: the landing by pathspec, the ledger line, the queue.

- [ ] 0. THE SPEC REVIEW OF RECORD (fresh context, against this change
      and the readings in design 1, which the reviewer may re-take on a
      clone of their own under the docs lock's law: one build at a
      time). It rules on R1 to R6, the carried letter of the MODIFIED
      requirement (byte-identical to `main` `9787ea4d`) and the two
      appended blocks, and the ADDED requirement's scenarios. Fix-first
      verdicts get a fix round. ORACLE: the review record under
      `_work/briefs/`.

- [ ] 1. THE RECIPE'S SWITCH (design R1; zone: `_docs-build`).
      Red-first: task 3's static pin, written before the edit, reds
      naming the recipe. Then the build line becomes
      `cd docs-site && DOCUSAURUS_NO_PERSISTENT_CACHE=1 pnpm run build`
      (a command prefix on the one line, no export, no `rm` of a cache
      directory), and the
      pin is green. The comment block gains three sentences beside the
      lock's law it already carries: the cold law (the bundler cache is
      neither read nor written), its why in one sentence (a changed
      include is invisible to the bundler's cache: design 2), and the
      measured cost.
      ORACLE: the pin green; on the lane's clone `./devtool docs build
      --quiet --json` reads `ok`, and `docs-site/node_modules/.cache/webpack`
      is absent after the build on a clone that never built, or keeps
      its sizes and timestamps on one that did (the B3 reading).
      MUTANT: the switch removed from the line (reds the pin).

- [ ] 2. THE PROBE SCRIPT (design R5; zone: the script). `plant <clone>`
      checks the three facts (the page's source names the include; the
      include carries the anchor line; the first build's page shows
      the anchor with its tags stripped), reds naming the pair when one
      fails, then appends `-docs-freshness-probe` to the anchor line's
      tag in the clone. `verify <clone>` reads the second build's page
      with its tags stripped and its `search-index.json`, and reds naming
      the page, the include and the marker when the marker is absent from
      either. Its lines carry the
      `battery-docs:` prefix. The pair table is the script's (R5 names
      it). ORACLE: task 3's refusal cells, red-first each.

- [ ] 3. THE TIER 1 TEETH (design R4; zone: the test file). Run
      focused through the devtool:
      `./devtool test 'DocsBuild|DocsBattery|DocsFreshness' ./cmd/devtool`
      (the focus names the cells of R4; the implementer's names may
      differ: the pins are read, not the names).
      - The static pin: the three facts of R4's first bullet, sliced
        per recipe; its comment names its three mutants.
      - The probe's refusals on a fabricated tree under `t.TempDir()`
        (a built page and a `search-index.json`: R4's second bullet);
        its comment names its two mutants.
      Each cell is written red under its named mutant (the mutant
        planted in a scratch copy of the justfile or of the script,
        never in the tree), then green on the tree.
      ORACLE: both cells green on the tree; each red under its mutant,
      the red lines kept in the change's `evidence.md`.

- [ ] 4. THE LEG'S SECOND BUILD (design R3; zone: `battery-docs`).
      The three steps of R3 after the drift check, in its order: the
      `plant` call, the second `just _docs-build`, the `verify` call;
      the last line's probe timing (`the include-freshness probe N s (a
      second build)`); the comment block's probe sentences (the order
      after the drift check, the cost).
      THE TWO RUNS (law L4) happen in throwaway clones under `$TMPDIR`,
      because the leg builds a sha and the lane's own clone is never
      committed to; each clone is removed after its run.
      THE RED RUN: a throwaway clone of the lane's clone with this
      change's tree and the mutant (R1's switch removed from
      `_docs-build`) committed there and pushed nowhere: `just
      battery-docs <that sha>` reds, its lines naming the page, the
      include and the marker. THE GREEN RUN: a throwaway clone with
      this change's tree committed as it stands: `just battery-docs
      <that sha>` green, its last line carrying both timings. Both
      runs' lines go into the change's `evidence.md` (the name fourteen
      archived changes use); task 5 writes the measured cost into the
      page's row. Both runs take the docs lock one at a time. The leg
      asserts nothing about a pack's presence under the clone's
      `node_modules/.cache` (design R3: an idea rejected, so it is not
      adopted later; the behavioural pin alone is the bar).

- [ ] 5. THE WORDS (design R6; zones: the two comment blocks,
      `docs-site/README.md`, the test-strategy page, `DEVELOPMENT.md`).
      Each sentence lands as R6 states it, and each is proven by a
      grep at the handoff: the README names the cold law, the by-hand removal
      and `just docs serve` outside it; the page's `just battery-docs`
      row names the probe and the two-build cost, its two stale
      `justfile:2133` citations are dropped (the row and the section
      name the recipe; a line number rots), and its last-gate section
      names the second build and the cold law; `DEVELOPMENT.md`'s
      catchup-battery row names the probe; the page's sentence "a cold
      clone adds the installs" is gone. No law is added to the page
      (R6). ORACLE: the greps in the handoff, the stale citation's count
      in the page reading 0 (the grep of record); the strict docs build
      green with the pages edited (they are pages of the site).

- [ ] 6. THE LANDING'S GATES. At the landing: the focused cells of
      task 3; `./devtool typos`; `bash scripts/check-vocabulary.sh`;
      `./devtool lint` once, at the very end. No UI review is owed
      (A18: the diff under `web/src` is empty and the pages that change
      are docs). The committed-tree check runs the leg itself: its
      first green run on the landed tree, with the probe's timing in
      its last line, is R3's second proof; the master reads it.

- [ ] 7. THE FOLLOW-UP RETURNED (design R2 and design 5). The lane
      hands the master one item for the queue, and the master ledgers
      it: `add-docs-include-cache-dependency`, the cache-aware include
      (a second loader on the mdx rule declaring each snippet
      reference through `this.addDependency`, attached by a local site
      plugin's `configureWebpack`), with its two open questions (the
      warm-build proof; the preview server's own cache and watcher).
      Not started here; R1's cold law stands until it lands green
      through task 4's cell. ORACLE: the ledger line.
