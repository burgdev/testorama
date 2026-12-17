# Tasks: fix-micro-2026-12-17-b

THE LAWS: private clone at `~/.tmp-ci/micro-1217b` on branch
`fix-micro-2026-12-17-b` from `bbea14462116b9e474e11073c1aa16411899fcf4`
(`main` at the dispatch); the worktree READ-ONLY; logs under
`~/.tmp-ci/micro-1217b-logs/`; `TMPDIR=~/.tmp-ci`; no design; zero
`web/src`; zero product code, zero Go, zero migrations (one workflow, one
Dependabot file, one docs page, the change folder); the box thermally
throttling: one heavy gate at a time; `dev lint` ONCE, at the end. The
owner's words are spec content, carried verbatim in the proposal.

## 1. The reads and the baselines (before any edit)

- [x] 1.1 Both sources read: the image change's code review record
  (`code-review-fix-image-hardening-2026-12-16.prereview-glm54.md`: §8, the
  queue notes Q2 and Q4) and the Opus confirmation
  (`train-confirmation-1216b-opus.md`: risks 5 and 7).
- [x] 1.2 The clone made by a plain local `git clone` of the bare repo (no
  lock on the worktree's index), the branch cut at `bbea1446`; `just
  dev-build`: "devtool: built ./devtool" (`04-dev-build.log`).
- [x] 1.3 The facts read, not assumed:
  - the nightly tier as it stands — `security.yml`'s `trivy` job: one
    `docker build -t testorama:scan .` on an `ubuntu-latest` runner, under
    no slot (`scripts/compile-slot.sh` is called from the justfile alone;
    `grep -rn "compile-slot\|stress-run" .github/` = 0), with no cache
    (no buildx, no cache key); the scan reads `severity: HIGH,CRITICAL`,
    `ignore-unfixed: true`, `exit-code: '0'`;
  - the report-only ruling — `openspec/changes/archive/2026-11-11-add-security-gates/design.md`
    (Risks: "CodeQL, Trivy, ZAP and Scorecard report only") and its
    `tasks.md` ("SARIF uploads, report-only exit-code 0"); the spec's
    "Nightly finding" scenario ("THEN the job fails") is the stale one;
  - the three Dockerfiles build the SPA and the binary in-image
    (`Dockerfile`'s `webdist` + `build`, `Dockerfile.ui`'s `build`,
    `Dockerfile.srv`'s `build`), so `docker.yml` and `release.yml` build
    each with `context: .` and the file alone — no host web build; the
    Go stages' `${TARGETARCH:-amd64}` covers the single-platform build;
  - Dependabot's docker file fetcher: `DOCKER_REGEXP =
    /dockerfile|containerfile/i` on the names of the directory's files,
    non-recursive (`dependabot-core`, `docker/lib/dependabot/docker/file_fetcher.rb`);
    the parser reads `FROM` lines (`file_parser.rb`), so
    `docker/Dockerfile.ui.dockerignore` yields nothing; a digest-only
    refresh of a versioned tag sits behind an experiment flag
    (`update_checker.rb`, `digest_only_update_suppressed?`);
  - `SECURITY.md` read in full: its Scope is the reporting scope; no scan
    scope stated; untouched. `DEVELOPMENT.md`: the gates list's "nightly
    Trivy" sentence (the nightly's only prose) and the BUILD:docker line
    "watches `/` alone" (false after item 3).

## 2. The items

- [x] 2.1 Item 1 — `.github/workflows/security.yml`, the `trivy` job: a
  matrix over three legs (`server`/`Dockerfile`/`testorama:scan`/`trivy-image`,
  `srv`/`Dockerfile.srv`/`testorama-srv:scan`/`trivy-image-srv`,
  `ui`/`docker/Dockerfile.ui`/`testorama-ui:scan`/`trivy-image-ui`),
  `fail-fast: false`; the build (`docker build -f "$DOCKERFILE" -t "$IMAGE"
  .`, the two values through `env`), the image scan (`image-ref: ${{
  matrix.image }}`; severity, `ignore-unfixed` and `exit-code: '0'` as
  before) and the image upload (`category: ${{ matrix.category }}`)
  written once; the config scan and its upload on the server leg
  (`if: matrix.name == 'server'`); the job's comment says the path and the
  category rule.
- [x] 2.2 Item 2 — the same file: `on.workflow_dispatch.inputs.tier`
  (`choice`, `[nightly, weekly]`, default `nightly`, required; the
  description a folded scalar — the plain one carried a second `: ` and
  failed the strict parse, see the conduct note); `gates.if` excludes the
  dispatch; `trivy`, `fuzz` and `zap` gain `|| (… == 'workflow_dispatch'
  && inputs.tier == 'nightly')`; `codeql` and `scorecard` gain the
  `weekly` clause; `cancel-in-progress: ${{ github.event_name !=
  'workflow_dispatch' }}` (the ci.yaml idiom); the header comment names the
  three images and the dispatch.
- [x] 2.3 Item 3 — `.github/dependabot.yml`: the `/docker` entry after the
  root one (weekly, cooldown 2 with the zizmor ignore, one group
  `docker-ui` over `version-updates` with `patterns: ['*']`, `prefix:
  docker`, the `node` major hold with its reason).
- [x] 2.4 Item 4 — `DEVELOPMENT.md`: the nightly paragraph after the gates
  list (ten lines and the blank line before them); the BUILD:docker line on
  Dependabot's reach rewritten (three lines for two). The file: +14 −2.
- [x] 2.5 The delta through the rooted assembler (task 4.1).

## 3. The pins and the mutants (each red, then restored)

- [x] 3.1 `micro-1217b-logs/rules-check.py` (not committed): 28 pins over
  the two parsed files, green on the tree (`02-rules-check-green.log`,
  "rules-check: OK", rc 0).
- [x] 3.2 The ten mutants, each applied by exact-text replacement to a
  scratch copy of the two files under `micro-1217b-logs/mut/` and run
  through the rules check (`03-mutants.log`, `mutants.py`): "mutants: 10
  of 10 red at their pin" — M1 the srv leg deleted → `three legs`; M2 the
  server category renamed → `three legs`; M3 `exit-code: '1'` → `the
  threshold as it reads`; M4 `-f` dropped → `the build path`; M5
  `default: weekly` → `the dispatch input`; M6 `gates.if` back → `the
  gates not dispatchable`; M7 the scorecard `if` back → `the scorecard
  clause`; M8 `cancel-in-progress: true` → `the concurrency carve-out`;
  M9 the `/docker` entry deleted → `two Dependabot entries`; M10 the UI
  entry's `ignore` deleted → `the ui entry's node hold`. The real files
  never mutated (the scratch root removed after the run; the tree green
  again after it).

## 4. The gates

- [x] 4.1 The rooted assembler (`micro-1217b-logs/build-deltas.py`, not
  committed; the docs-deploy lane's copy re-rooted, the image-hardening
  lane's exit rule): `--check --root` rc 0 — `== security :: CI security
  workflow and cadence: previous letter @bbea1446 390 words -> delta 440
  words; declared spans 2, replaced words 3 (declared), lost words 0`;
  "check ok: openspec/specs/security/spec.md untouched (equals the letter
  @bbea1446)"; "check ok: …/specs/security/spec.md matches derivation"
  (`01-deltas-build.log`, `07-deltas-check.log`).
- [x] 4.2 The strict parse: PyYAML `safe_load` on both files (the rules
  check's first act); `uvx check-jsonschema --builtin-schema
  vendor.github-workflows .github/workflows/security.yml` — "ok --
  validation done"; `--builtin-schema vendor.dependabot
  .github/dependabot.yml` — "ok -- validation done" (`06-schema.log`;
  check-jsonschema 0.40.0).
- [x] 4.3 `zizmor --pedantic --min-severity medium .github/` (1.32.0):
  "No findings to report. Good job! (50 ignored)" — 49 on the base commit
  (`05-zizmor.log`, `05b-zizmor-base.log`); the fiftieth is the UI entry's
  carried `dependabot-cooldown` ignore.
- [x] 4.4 `openspec validate fix-micro-2026-12-17-b --strict`: "Change
  'fix-micro-2026-12-17-b' is valid" (`08-validate.log`).
- [x] 4.5 `./devtool typos`: "typos: OK — 2 at or under the dictionary's
  recorded count 2" (`09-typos.log`; both pre-existing).
- [x] 4.6 `bash scripts/check-vocabulary.sh` with the change staged: "vocab:
  OK" (`10-vocab.log`).
- [x] 4.7 `./devtool lint` ONCE, at the end: rc 0 (`11-lint.log`).
- [x] 4.8 A18: `git diff --cached --stat -- web/src` empty; zero product
  code, zero Go, zero migration; one workflow (+75 −14), one Dependabot file
  (+24), one docs page (+14 −2), and the change folder (proposal, tasks,
  the delta).

## 5. The clone's commit

- [x] 5.1 One commit by strict pathspec on `fix-micro-2026-12-17-b` as
  `tbxy-agent[bot] <336722940+tbxy-agent[bot]@users.noreply.github.com>`,
  parent `bbea1446`; no other branch touched; the worktree untouched.
- [ ] 5.2 Park for the one GLM review (A13) and the master's landing.

## A conduct note

- The first draft of the `tier` input's `description` was a plain scalar
  carrying a second `: ` ("nightly: trivy; …"): the editor's YAML check
  passed it, the strict parse (PyYAML, the rules check's first act) red at
  `line 41, column 67: mapping values are not allowed here` — GitHub's
  parser would have refused the workflow the same way. Rewritten as the
  folded scalar `docker.yml` uses for its own input.
- The rules check itself was wrong twice before it was right (the leg
  dicts carry `name`; the Dependabot list has five entries): both fixed in
  the check, the files untouched — the check serves the files, not the
  other way round.
- The workflows are proven on `main` after landing (the brief): locally
  by parsing (strict YAML, the schemas, zizmor) and lint only; no run was
  dispatched from this lane.
