# Tasks: add-docs-screenshots-ci

Two passes over one clone (`/home/tobias/.tmp-ci/docs-shots-ci-spec`,
branch `add-docs-screenshots-ci`): the SPEC (DONE, committed as
`8de692dd` after round 2's folds) and the IMPLEMENTATION (DONE in the
tree, uncommitted; its evidence under
`~/.tmp-ci/docs-shots-ci-logs/impl/`). The implementer never commits; the master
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

## 2. The implementation (DONE in the tree, uncommitted; the evidence under `~/.tmp-ci/docs-shots-ci-logs/impl/`)

- [x] 5. THE TABLE (design R5): `scripts/docs-shots.table.json` — the
      18 kinds with `name`, `alt`, `needs`, `path`, `ready`, `clicks`
      and the key's `webPaths`; `cases-list` → `cases-list`;
      `board-edit` → `builder-editbar` + `clicks: ["builder-settings"]`;
      `settings-notifications` RENAMED `preferences-notifications`
      (`/preferences/notifications`, `notif-create-open` + the click);
      `report-large`'s `needs` the discovered large run. The alts of the
      re-pinned kinds re-read against the captured PNGs of the local run.
- [x] 6. THE CAPTURE (`scripts/docs-screenshots.mjs`, design 4): the
      table imported in both modes; the orphaned pair removed before any
      write (R15); `discover` plus the largest finished run of ≥100
      results over the projects; the manifest `schema: 2` per kind (R7)
      written on every path, `webHash` over the web's source AND build
      inputs (R6); `--ensure` reading the per-kind states and writing
      the note's data (R8; a v1 manifest = every kind `old`); the gate as
      a function of the manifest (`--gate <manifest.json>`, R13);
      `--pr-body`, `--red-lines`; the env overrides the pin's fixtures
      read (`DOCS_SHOTS_DIR`, `DOCS_SHOTS_REG_DIR`, `DOCS_SHOTS_REPO` —
      unset in every recipe). The header corrected.
- [x] 7. THE COMPLETE SEED (`web/scripts/docs-seed.sh`, design 5): the
      space and the assignments by id, the Trends board from the
      template, the large suite (seed 42) through the binary's `watch
      --once` (its counters polled, bounded — they fill after the
      finish ack), the known defect; private scratch, idempotent, every
      step asserting its fact. The first fresh run took the suggestion
      path (`defect: suggestion sug_… confirmed (dfc_…)`,
      `31-seed-test-docs.log`, `20-local-run.log`). Two defects of the
      first draft were found by the local runs and cured: the counters
      read before they filled, and the JSON reads named the wrong file
      (`20-local-run-attempt1.log`, `-attempt2.log`).
- [x] 8. THE REFUSAL'S SENTENCE (R12): `web/scripts/demo-seed.sh`'s
      guard message, the justfile's `_demo-clean` guard message,
      `DEVELOPMENT.md`'s demo section — each names `just docs
      screenshots` and `DEMO_FORCE=1` in one sentence (the message pin;
      M4 red without it).
- [x] 9. THE RECIPE (design 3): `_docs-screenshots: _web-build` in the
      justfile — the scratch home (`DOCS_SHOTS_HOME` or the run's
      temp), `DOCS_SHOTS_PORT` or a free port, the server started in the
      background with its pid recorded and its streams closed, the
      healthz window, the two seeds, the capture, `--ensure`, the
      exe-checked stop and the removal in the EXIT trap;
      `/.docs-shots/` in `.gitignore`; the recipe's comment corrected.
- [x] 10. THE NOTE (`docs-site/src/components/FreshnessNote.tsx`,
      design 6): the per-kind copy from `shots-meta.json` — the count,
      then the web verdict, then the older and missing lists; the stale
      class when the web is stale OR a kind is old or missing. The
      before/after pair of the built guides index: `guides-before.png`
      ("Screenshots: captured 2026-12-19 from the demo build (8de692d)
      — regenerate with just docs screenshots.") and `guides-after.png`
      ("Screenshots: 18 of 18 kinds captured 2026-12-19 (8de692d),
      matching the web source of this build."); the docs site built
      twice (`50-docs-build-before.log`, `52-docs-build-after.log`).
- [x] 11. THE PAGES: `notifications.md` (the embed renamed; "The
      Preferences page (Notifications)"; the caption) and `testruns.md`
      (the generated suite, seed 42, 360+ tests). The built
      notifications guide embeds `preferences-notifications-{light,dark}.png`
      and names `settings-notifications` zero times.
- [x] 12. THE WORKFLOW (`.github/workflows/docs-screenshots.yml`, design
      7 and R14) as the validated sketch; the five `pull_request`
      workflows' `paths-ignore` for `docs-site/static/screenshots/**`
      alone; `actionlint -shellcheck='' -pyflakes=''` (ci.yaml linted
      explicitly) and `zizmor --pedantic --min-severity medium` on all
      six files, clean (`61-gates.log`).
- [x] 13. THE STATIC PIN (`cmd/devtool/docs_shots_test.go`, design 8):
      the literal rule, the dynamic-prefix-plus-key rule, `.vue`/`.ts`
      walked; the workflow's `paths` read as text; the gate on fixture
      manifests; the meta by content address in a temp repository (a
      depth-1 clone whose boundary commit touched nothing under the
      keyed paths reads fresh); the message pin. THE PINS GREEN:
      `03-pins-verbose.json` — six PASS. THE MUTANTS RED, each restored
      with its sha256 equal before and after (`40-mutants-summary.log`,
      `41-mutants-summary-b.log`, `42-mutants-M7.log`, `mutants/M*.log`):
      M1 `settings-nav-notifications` reads present (the key rule off);
      M2 the three live `settings-nav-*` read absent; M3 every .vue-only
      id absent; M4 `demo-seed.sh` without the sentence; M5 `--gate`
      exits 0 over a failed kind; M6 an old kind over an equal tree
      reads fresh; M7 the depth-1 checkout reads stale over an equal
      tree (the named case); M9 `web/vite.config.ts` missing from
      `paths`; M8 retired. The pins green after every revert
      (`mutants/final-green.log`).
- [x] 14. THE DOCS: `DEVELOPMENT.md` gains "The docs screenshots" under
      Maintainer workflows and the two lawful ways in the demo section.
- [x] 15. THE LOCAL RUN (design R11, the ruling R-D5): the web's
      private install in this clone (the symlink removed; the shared
      worktree's modules untouched — `10-web-install.log`), then
      `DOCS_SHOTS_HOME=~/.tmp-ci/docs-shots-ci-logs/impl/home
      DOCS_SHOTS_PORT=8693 just docs screenshots` — the recipe exit 0:
      the slot taken for `_web-build`, the scratch server on 8693
      started unslotted and stopped by its recorded pid, **36 of 36
      captured, none failed, none skipped**, `18/18 kinds captured`, the
      registry 18 real, the meta `state: fresh, web: fresh`, `webHash
      6e28058285a661b7…` equal to a hand recomputation
      (`20-local-run.log`). The 36 PNGs and the manifest are in the
      tree; `settings-notifications-{light,dark}.png` deleted;
      `preferences-notifications-{light,dark}.png` new. The gates: the
      vocabulary gate (OK, 3259 files), `./devtool typos` (2 at the
      recorded count), the quarantine gate, `dev lint` ONCE at the end
      (`60-lint.log`; `61-gates.log`).

## 2b. The fix round (round 1 of both reviews: code GLM-5.4 D1–D3, F1–F2; UI GLM-5.3 D1→F1, D2, D3, F2 — DONE in the tree, uncommitted; the evidence under `~/.tmp-ci/docs-shots-ci-logs/impl/fix1/`)

- [x] 19. CODE D1 — the refresh push's lease (`.github/workflows/docs-screenshots.yml`,
      the commit step): `expected=$(git ls-remote origin
      refs/heads/docs/screenshots-refresh | cut -f1)`; `git push
      "--force-with-lease=refs/heads/docs/screenshots-refresh:${expected}"
      origin docs/screenshots-refresh` (an empty expectation = must-not-exist);
      the check-run step's conclusion follows the job's TRUE outcome
      (`CAPTURE`, `COMMIT`, `PR` all `success` — never a success on a
      stale pull-request head while the job is red; the PR step gains
      `id: pr`). THE PIN `TestDocsShotsRefreshPushLease` extracts the two
      lines AS SHIPPED and runs them in scratch single-ref checkouts:
      run 1 (the branch absent) lands, run 2 (the branch exists) lands
      (`forced update`), run 3 (the branch moved between the reading and
      the push) refused (`stale info`, the human's commit left on the
      remote). Design R1, R10 and §7 corrected; the proposal's appendix
      regenerated from the file (equal, verified).
- [x] 20. CODE D2 — `ensure()` in `scripts/docs-screenshots.mjs`: a
      `captured` kind whose pair is not on disk joins `missing` (never
      counted captured, never fresh over an absent pair); the pin's new
      leg (the light PNG of a captured kind removed → `missing` names it,
      `captured` = total−1, `state` stale, the registry placeholder; the
      gate still green — the manifest is its own truth).
- [x] 21. CODE D3 — `TestDocsShotsWorkflowPaths` names R2's set whole
      (17 globs: the table's 7 + the 10 others incl.
      `examples/demo/tests/large/**`, the two docker files,
      `FreshnessNote.tsx`). THE RULING on the large suite in `webHash`:
      OUT — it is the demo's data, not web source (a change there moves
      `report-large`'s pixels; the trigger refreshes it; the key claims
      the web source alone) — design R6, the table's note.
- [x] 22. CODE F1 — the job comment: 72 → 36 shots (the design §9 and
      the proposal's cell too). CODE F2 — the script header's `--ensure`
      usage as given.
- [x] 23. UI D2/D3 — `discover()`'s compare base: the run sharing the
      MOST CASES with the chosen run (`caseId`/`stableKey`/`fullName`/
      `name` over each candidate's results; ties keep the palette order;
      no shared case → no base). RE-CAPTURED by the recipe on the same
      shape (a fresh `DOCS_SHOTS_HOME`, port 8693 — `90-recapture.log`):
      the pairs now show a real change list with a content diff and two
      full report panes (the paths and what they show: the handoff).
- [x] 24. UI F1 — `docs-site/src/pages/index.tsx`'s landing-hero alt as
      given (`16-test Python suite` → 0; `10-test nightly suite` → 1).
      UI F2 — `notifications.md`: `digest and quiet hours` → `digest`
      (`digest and` → 0).
- [x] 25. The gates re-run: the pins (seven PASS, `80-pins-verbose.json`),
      the mutants M1–M7, M9–M12 each red and restored (`81-mutants.log`,
      `mutants/M*.log`), actionlint + zizmor on the workflows, the docs
      build, `dev lint` once at the end (`85-lint.log`).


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
| the refresh push's lease (D1) | a second capture over an existing branch (a single-ref checkout) | M10 the bare `--force-with-lease` → the second push rejected (`stale info`) — red expected |
| `--ensure` (D2) | a `captured` kind without its pair on disk | M11 the `hasPair &&` dropped → it reads captured — red expected |
| the trigger pin (D3) | any of R2's 17 globs absent from the workflow's `paths` | M12 `examples/demo/tests/large/**` dropped — red expected (each of the four by name) |
