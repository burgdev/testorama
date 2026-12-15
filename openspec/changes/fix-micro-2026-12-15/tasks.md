# Tasks: fix-micro-2026-12-15

THE LAWS: private self-contained clone at `~/.tmp-ci/micro-1215` on branch
`fix-micro-2026-12-15` from `47286b8e7f2142c188666d16dfb4c545abb4c30b`
(that commit is `main`; the change contains only its own files on top of
it); the worktree READ-ONLY; logs under `~/.tmp-ci/micro-1215-logs/`;
`TMPDIR=~/.tmp-ci`; no design; zero `web/src`; zero code. The owner's
words are spec content, carried verbatim in the proposal.

## 1. Item 1: three `ignore` rules in `.github/dependabot.yml`

- [x] 1.1 (a) npm: `ignore: - dependency-name: "*" / update-types: ["version-update:semver-major"]`; the reason as the comment above it (PR #4's seven majors at once; a major is a real change, taken one at a time).
- [x] 1.2 (b) docker: `ignore: - dependency-name: "node" / update-types: ["version-update:semver-major"]` (the reference's Docker form, the repository's full name); the reason as the comment (Node 26 ships no Corepack; `corepack enable` in `Dockerfile`; PR #2 closed; held until pnpm installs without Corepack).
- [x] 1.3 (c) gomod: `ignore: - dependency-name: github.com/dlclark/regexp2/v2 / update-types: [semver-major, semver-minor, semver-patch]`; the reason as the comment (`script.EngineVersion`, `TestEngineVersionMatchesModuleGraph`, PR #5's v2.14.0 held in `d07c90e9`). The form decision (the three levels, not the bare name, so a security update still flows) is recorded in the proposal and in the file's comment.
- [x] 1.4 The YAML and shape gate (`~/.tmp-ci/micro-1215-logs/validate-dependabot.py --root <clone> --base 47286b8e`): parses with a duplicate-refusing loader; the reference's constraints hold; with the three `ignore` keys removed the document is identical to the base commit; all 77 base lines survive; the three rules modelled against the reference's process for PR #2, PR #4's class, PR #5 and six controls; four mutants red and restored (`gate-dependabot-mutants.log`).

## 2. Item 2: the delta ruling

- [x] 2.1 Read `openspec/specs/ci-release/spec.md` (names Dependabot zero times) and `openspec/specs/security/spec.md` (three places). Ruling: `Automated dependency updates` keeps its letter (the sentence read is in the proposal; `update-types` never touches security updates); `Supply-chain hardening for installs`, scenario `Fresh malicious release`, narrows (an npm major is never proposed).
- [x] 2.2 Write the ONE `MODIFIED` delta `specs/security/spec.md` through the rooted assembler (`~/.tmp-ci/micro-1215-logs/build-deltas.py`, not committed): `--check --root` exit 0, zero `CHECK FAILED`, `TOTAL lost words: 0`.

## 3. Item 3: the day's ledger (`openspec/FOLLOWUPS.md`)

- [x] 3.1 Beat THE MERGE AND THE DEPENDABOT PRS: PR #1 as `983e03c2` (Dec 14, 20:33 UTC, merge commit, tree identical to the PR tip); the push CI green including the Tier-3 tail; `:edge` for linux/amd64 and linux/arm64; #2 to #5; #3 and #5 as `35f7b7a7` and `47286b8e` once the `BUILD:docker` label made the image check run; #2 and #4 closed with the reason.
- [x] 3.2 Beat TWO FLAKES AND A PRODUCT DEFECT: run `49476730541` on `47286b8e`; `TestNotifyRunLessUserBoundary` (1 of 30 under the race detector); the journey `report-tags-row` (one 8-second timeout in the Tier-3 tail; 10 of 10 alone; queued); the three outbox writers' random ids (992 of 1 000; 990 of 1 000); the five records by name; `fix-outbox-random-id-strand` in flight on `integrate-2026-12-15`.
- [x] 3.3 Beat THE OWNER'S RULINGS AND THE QUEUE: the two verbatim sentences; the three endorsed recommendations; the five queued changes; Opus's whitespace fold on `openspec/specs/integrations/spec.md`.

## 4. The doc line (D2; accepted by the master's ruling: the same class as this micro)

- [x] 4.1 `DEVELOPMENT.md`, Dependency policy: "keeps everything fresh" now names the three deliberate changes and points at their reasons in `.github/dependabot.yml`.

## 4b. Item 4: four stale action-pin comments (F1; rides this micro by the master's ruling, A13)

- [x] 4b.1 Resolve each pinned commit's tag BEFORE the edit: `gh api repos/<owner>/<repo>/commits/<sha>`, then `git ls-remote --tags` over the repository and the tags at that commit (annotated tags read through the peeled `^{}` line), cross-checked the other way with `gh api .../git/ref/tags/<tag>` (`f1-tag-resolution.log`): `actions/checkout@3d3c42e5` = `v7` and `v7.0.1` (the commit "prep v7.0.1 release (#2531)"); `astral-sh/setup-uv@36300bab` = `v10.4.2` (and `v10.3.3` = `68559e99`, the pin PR #3 replaced).
- [x] 4b.2 Correct only the version in the four comments, every other word kept: `release.yml:305` and `:348` and `security.yml:271` (`# v4.4.0` to `# v7.0.1`, as the 26 sibling lines of the same pin already read); `security.yml:50` (`# v10.3.3` to `# v10.4.2`). `git diff --word-diff` shows four tokens and nothing else; `parse-workflows.py --base HEAD`: both files parse (duplicate-key-refusing loader) and their parsed documents equal the base's (10 and 7 jobs).
- [x] 4b.3 The sweep `check-pin-comments.py` (in the logs folder, not committed) over every `uses:` pin under `.github/workflows/`: 78 true and 4 stale before, 82 true and 0 stale after; 15 pins carry no version comment at all (the queued guard's first ruling).
- [x] 4b.4 Returned to the queue, named in the proposal's returned list and in the ledger's queue beat: the guard that keeps action-pin comments true (not built here); F2, the cooldown's spec-versus-config disagreement (the spec's 3 days against the config's 48h, which the config's comment calls the owner's ruling; the owner's ruling needed).

## 5. The gates

- [x] 5.1 `validate-dependabot.py`: `RESULT: PASS` (`gate-dependabot-yaml.log`; 4 update entries, no duplicate keys, the document identical to the base minus the three ignore keys, 77 base lines kept).
- [x] 5.2 `build-deltas.py --check --root`: exit 0, zero `CHECK FAILED`, `TOTAL lost words: 0` (187 words in, 211 out; `gate-deltas-check.log`).
- [x] 5.3 `openspec validate fix-micro-2026-12-15 --strict`: "Change 'fix-micro-2026-12-15' is valid" (`--all --strict`: 30 passed, 0 failed).
- [x] 5.4 `bash scripts/check-vocabulary.sh`: OK, 3159 files walked with the change staged, no stray L-word (the gate walks `git ls-files`, so it was re-run after `git add`).
- [x] 5.5 `./devtool typos`: OK, 2 findings over 4587 files at the dictionary's recorded count 2 (both pre-existing in `web/`, untouched here); `./devtool` built by `just dev-build` under `scripts/compile-slot.sh`.
- [x] 5.6 A18: `git diff --stat -- web/src` empty; zero code, zero test, zero migration (eight files: the config, two workflow comment lines' files, one doc line, the ledger, the proposal, the tasks, the delta).
- [x] 5.7 `parse-workflows.py --root <clone> --base HEAD .github/workflows/release.yml .github/workflows/security.yml`: `RESULT: PASS` (every file parses; parsed documents identical to the base; `f1-comment-edits.log`).
- [x] 5.8 `check-pin-comments.py --root <clone>`: `82 ok, 0 stale, 15 without a version comment` after the edit (4 stale before).
- [x] 5.9 `bash scripts/check-org-scope.sh`: run although the change reads none of its inputs (migrations, sqlc queries).

## 6. The clone commits and review

- [x] 6.1 Two commits by strict pathspec on `fix-micro-2026-12-15` as `tbxy-agent[bot] <336722940+tbxy-agent[bot]@users.noreply.github.com>` (the config, the doc line and the change folder; then the ledger), parent `47286b8e`; no other branch touched.
- [x] 6.2 Park for the one GLM review (A13) and the master's landing.
- [x] 6.3 The master's ruling round: a NEW commit on `62ddaf38` by strict pathspec as `tbxy-agent[bot]` (the four pin comments, the proposal, the tasks, the ledger's queue beat), never an amend; no other branch touched.
