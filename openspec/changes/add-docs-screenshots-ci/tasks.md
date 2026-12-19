# Tasks: add-docs-screenshots-ci

Two passes over one clone (`/home/tobias/.tmp-ci/docs-shots-ci-spec`,
branch `add-docs-screenshots-ci`): the SPEC (this pass, DONE in the
tree, uncommitted; round 1's cure folded) and the IMPLEMENTATION (after
the spec review's round 2). The implementer never commits; the master
lands by strict pathspec and re-checks the committed tree. No file
under `web/src/` changes (A18: the proof is the empty diff under
`web/src`; the code review alone). The lane commits NO pair: it leaves
the 36 pairs and the manifest of its ONE local run in the tree (design
R11, the master's ruling R-D5); the master lands them with the change.
The evidence of every tick lives under
`/home/tobias/.tmp-ci/docs-shots-ci-logs/` (round 1's cure under
`fix1/`).

## 1. The spec (DONE in the tree, uncommitted; round 1 cured)

- [x] 1. The change dir: `proposal.md` (the owner's words verbatim;
      the two shapes with their cost and the recommendation; the three
      selectors' fate; the deltas; what the owner rules; the returned
      items; the validated workflow as the appendix), `design.md` (400
      lines: the facts measured on `main` `ffdb38b2` with their
      evidence files; the rulings R1–R16 with R-D1, R-D3 and R-D5 as
      ruled; the recipe, the capture, the seed, the note, the workflow,
      the pins, the cost, the zone), this file.
- [x] 2. The deltas through the rooted assembler
      (`build-deltas.py` under the logs dir; base `ffdb38b2`; the root
      specs untouched): `docs` — one RENAMED (`The captures are
      generated, never committed` → `… from the tree and committed as a
      refresh`) and three MODIFIED (`Generated screenshot pairs on guide
      pages` 101 → 109; the renamed letter 88 → 837; `Honest
      placeholders and freshness` 71 → 552, the root's date-bound "Stale
      captures" scenario removed in a declared span — F3) — and
      `ci-release` — one MODIFIED (`Tag-triggered release automation`
      726 → 1481); 31 replaced words, all inside declared spans; 0
      lost; `--check --root` rc 0 (`fix1/10`, `fix1/11`).
- [x] 3. The gates: `openspec validate add-docs-screenshots-ci
      --strict` green; the design 400 lines or fewer; the vocabulary
      gate over the untracked change dir (no L-word); `./devtool
      typos` at the recorded count; every workflow sketch — the new
      `docs-screenshots.yml` and the five `pull_request` workflows with
      their `paths-ignore` blocks — through `actionlint
      -shellcheck='' -pyflakes=''` and `zizmor --pedantic --min-severity
      medium` (`fix1/40-fix-round1.md`); no line-number citation.
- [x] 4. Round 1's cure (D1–D7, F1–F8; the master's rulings R-D1,
      R-D3, R-D5): per defect and per fold, the file and section and
      the grep, in `fix1/40-fix-round1.md`; round 2's folds K1–K4 (the
      ignore set is the screenshots directory alone; the 3,000-file
      limit; the check-run guard; M9's file) in `fix1/50-folds-r2.md`.

## 2. The implementation (after round 2)

- [ ] 5. THE TABLE (design R5): `scripts/docs-shots.table.json` — the
      18 kinds with `name`, `alt`, `needs`, `path`, `ready`, `clicks`;
      `cases-list` → `cases-list`; `board-edit` → `builder-editbar` +
      `clicks: ["builder-settings"]`; `settings-notifications` RENAMED
      `preferences-notifications` (`/preferences/notifications`,
      `notif-create-open` + the click); `report-large`'s `needs` the
      discovered large run. The alts and the pages' captions re-read
      against the captured surfaces (`03-selector-presence.txt`).
- [ ] 6. THE CAPTURE (`scripts/docs-screenshots.mjs`, design 4): the
      table imported in both modes; the orphaned pair removed before
      any write (R15: every `<kind>-{light,dark}.png` outside the
      table); `discover` plus the largest finished run of ≥100 results
      over the projects; the manifest `schema: 2` per kind (R7) written
      on every path, `webHash` over the web's source AND build inputs
      (R6); `--ensure` reading the per-kind states and writing the
      note's data (R8; a v1 manifest = every kind `old`); the gate as a
      function of the manifest (`--gate <manifest.json>`, R13);
      `--pr-body`, `--red-lines`. The header corrected.
- [ ] 7. THE COMPLETE SEED (`web/scripts/docs-seed.sh`, design 5): the
      space and the assignments, the Trends board, the large suite
      (seed 42) through the binary's `watch --once`, the known defect;
      private scratch, idempotent, every step asserting its fact. The
      first fresh run records which defect path it took.
- [ ] 8. THE REFUSAL'S SENTENCE (R12): `web/scripts/demo-seed.sh`'s
      guard message, the justfile's `_demo-clean` guard message,
      `DEVELOPMENT.md`'s demo section — each names `just docs
      screenshots` and `DEMO_FORCE=1` in one sentence.
- [ ] 9. THE RECIPE (design 3): `_docs-screenshots: _web-build` in the
      justfile — the scratch home (`DOCS_SHOTS_HOME` or the run's
      temp), `DOCS_SHOTS_PORT` or a free port, the server with its pid
      recorded and its streams closed, the healthz window, the two
      seeds, the capture, `--ensure`, the exe-checked stop and the
      removal in the EXIT trap; `/.docs-shots/` in `.gitignore`; the
      recipe's comment corrected (the pairs are committed; the
      fragments are retired).
- [ ] 10. THE NOTE (`docs-site/src/components/FreshnessNote.tsx`,
      design 6): the per-kind copy from `shots-meta.json` — the count,
      then the web verdict, then the older and missing lists; the stale
      class when the web is stale OR a kind is old or missing; never
      fresh over an old or missing kind, never stale over an equal
      `webHash`; a before/after pair of the built guides index in the
      record (the docs-site text and the pairs move; the master rules
      on A18).
- [ ] 11. THE PAGES: `docs-site/docs/guides/notifications.md` (the
      embed renamed; "The settings page (Notifications)" → "The
      Preferences page (Notifications)"; the caption) and
      `testruns.md` (the large report's sentence: the generated suite,
      seed 42, 360+ tests — the 758 imported report leaves the docs).
- [ ] 12. THE WORKFLOW (`.github/workflows/docs-screenshots.yml`, design
      7 and R14 — its own file, no `needs`, its own concurrency group):
      `on.push` over R2's `paths` (the web's source and build inputs,
      the exact capture files, the seeds, the large suite, the
      justfile, the workflow, the note) + `workflow_dispatch`; the
      toolchain steps as the deploy job's (caches off); the web install
      and chromium; `just docs screenshots` (30 m step bound, 45 m
      job); the commit step (`!gh auth git-credential`, the bot
      identity, EVERY green capture pushes — R16 — and its output
      `refresh_sha`); the pull request step (`gh pr edit`/`create`,
      `type:docs`, `INTERNAL`, the body from `--pr-body`, the run link
      through `env:`); the check-run step (`if: always()`; `checks:
      write`; `POST repos/$GITHUB_REPOSITORY/check-runs` with the head
      = `refresh_sha`, on red the open pull request's `headRefOid`, else
      the pushed commit); the red step (`--red-lines` into the open
      pull request's body). THE FIVE `pull_request` WORKFLOWS
      (`build.yml`, `ci.yaml`, `docker.yml`, `dogfood.yml`,
      `security.yml`): `paths-ignore` for `docs-site/static/screenshots/**`
      alone (never the shot table, which is code and must run CI), the
      comment stating R-D1.
      `actionlint -shellcheck='' -pyflakes=''` and `zizmor --pedantic
      --min-severity medium` on all six files, clean.
- [ ] 13. THE STATIC PIN (`cmd/devtool/docs_shots_test.go`, design 8):
      the literal rule, the dynamic-prefix-plus-key rule, `.vue`/`.ts`
      walked; green on the landed table; red on `cases-table`,
      `board-menu`, `settings-nav-notifications` (the key rule); the
      workflow's `paths` read as text (every glob of R2's set present).
      The mutants M1 (the key rule dropped → notifications greens: red),
      M2 (the dynamic rule dropped → the three live `settings-nav-*`
      red: green expected), M3 (`.vue` skipped → every kind red), M9
      (`web/vite.config.ts` dropped from `paths:` → red), M5 (`--gate` over a
      fixture manifest with a `failed` kind exiting 0 → red, no
      browser); M8 retired with the plan step. THE MESSAGE PIN (the
      `seed_scratch_test.go` L4 style): the three texts name both
      lawful ways.
- [ ] 14. THE DOCS: `DEVELOPMENT.md` gains "The docs screenshots" under
      Maintainer workflows — the scratch demo, the workflow, the one
      pull request and its check run, the merge rule's exception, the
      note's law, the two lawful ways; the first-refresh sentence (the
      lane's local run supplies the pairs).
- [ ] 15. THE LOCAL RUN (design R11, the ruling R-D5): the lane runs
      `just docs screenshots` ONCE under the box's rules (a fresh
      `DOCS_SHOTS_HOME`, its own `DOCS_SHOTS_PORT`, the compile slot,
      the web build by the recipe's steps — never an install through
      the symlinked `web/node_modules`) and attaches the exit code, the
      manifest and the per-kind log to its record — the red gate
      exercised before `main`. The 36 pairs and the manifest stay in
      the tree; the orphaned `settings-notifications-{light,dark}.png`
      is deleted (R15); `preferences-notifications-{light,dark}.png`
      are new. Then the lane's gates through the devtool: `dev test
      DocsShots ./cmd/devtool` (the pins; their logs), the mutants each
      red and restored (sha256 before and after), the six workflow
      files' lint, `dev lint` ONCE at the end; the vocabulary gate;
      `dev typos`.

## 3. The landing and the first CI run

- [ ] 16. The master lands by pathspec (the zone of design 10 — the
      workflow, the five `paths-ignore` blocks, the scripts, the
      note, the pages, the pins, the docs, the 36 pairs and the
      manifest, the orphaned pair deleted; the empty diff under
      `web/src` read); the committed-tree check runs the strict docs
      build over the new manifest and the new note (every kind
      `captured`, `web` fresh — the web source of the landing equals
      the lane's).
- [ ] 17. The push touches R2's set: the workflow's first run
      re-captures the same web source, opens the pull request
      `docs/screenshots-refresh` and publishes its check run on the
      head; the five `pull_request` workflows create no run (their
      `paths-ignore`); the master merges or closes it — the note reads
      fresh either way. A red first run names the kind; the master
      mends it through the pipeline law, never a silent merge.
- [ ] 18. The first web-touching landing after that: the workflow runs
      beside the deploy, the pull request carries the refreshed pairs
      and the per-kind table, the check run is the green, and the
      master's merge rule reads the absent runs as skipped (its
      documented exception) — the record of the owner's question
      answered.

## 4. The acceptance (what a test pins, which mutant reds)

| Pin | Red when | The named mutant |
| --- | --- | --- |
| the static pin, the key rule | `settings-nav-notifications` is in the table (its key left `SettingsView.vue`) | M1 drops the rule: the id greens — red expected |
| the static pin, the dynamic rule | a live `settings-nav-*` id (its key in `TOPICS`) | M2 drops the rule: the three red — green expected |
| the static pin, the walk | every `.vue` id | M3 skips `.vue`: every kind red — red expected |
| the static pin, the trigger | a glob of R2's set absent from the workflow's `paths` | M9 drops `web/vite.config.ts`: red expected |
| the message pin | a guard message without one of the two ways | M4 drops the sentence from one of the three texts |
| the gate (R13) | a manifest with a kind not `captured` | M5 `--gate` exits 0 over a `failed` kind — the workflow greens over a partial capture: red expected (a fixture manifest, no browser) |
| `--ensure` (R8) | one kind `old` or `placeholder` | M6 marks the meta fresh when the web matches and a kind is old — the note lies: red expected |
| `--ensure` (R6) | the listing differs from `webHash` | M7 compares dates again — the shallow probe's case reads stale over an equal tree: red expected |
| (retired) the plan step | — | M8 retired with the plan step (R14: GitHub's own `paths` filter) |
