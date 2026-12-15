# Tasks: fix-micro-2026-12-15-b

THE LAWS: private self-contained clone at `~/.tmp-ci/micro-1215b` on branch
`fix-micro-2026-12-15-b` from `8d772194fb8f65a75451513c924a5454170bbf06`
(that commit is `main`; the change contains only its own files on top of
it); the worktree READ-ONLY; logs under `~/.tmp-ci/micro-1215b-logs/`;
`TMPDIR=~/.tmp-ci`; no design; zero `web/src`; zero Go product code; Go
tests only through `./devtool` (built by `just dev-build`). The owner's
words are spec content, carried verbatim in the proposal.

## 1. Measure before

- [x] 1.1 Render the five configs of `8d772194` with `--tag v0.1.0-alpha.1` (`before-*.md`): main 3 471 entries, 1 version section, 4 group headings (Features 1, Fixes 2, Documentation 1, Others 3 467; "Initial commit" at line 3 492); api, cli, plugin, web 0 entries, 0 sections each (the header alone).

## 2. Edit the five templates and their comments; measure after

- [x] 2.1 Prove the form by rendering before editing five files: a scratch copy of the main config with the filter renders exit 0, 6 entries (Tera's `filter` accepts the dotted `remote.pr_number`).
- [x] 2.2 The loop line in all five bodies, the filter before the grouping: `.cliff/cliff.toml` `{% for group, commits in commits | filter(attribute="remote.pr_number") | group_by(attribute="group") %}`; `.cliff/cliff-{api,cli,plugin,web}.toml` the same over `dom_commits`. The five `commit_parsers` blocks untouched and byte-identical (md5 `dde675cf…` before and after).
- [x] 2.3 The comments: the main config's header (only pull-request-matched commits render; a merge-commit PR once, as its title; a direct commit not at all), the parser table's `.*` row ("unlabeled PRs; direct commits too — grouped, never rendered"), the catch-all's paragraph ("Grouping is not rendering…"); the four domain headers name the loop line's filter.
- [x] 2.4 Measure after (`after-*.md`): main 6 entries (Features #1; Fixes #8, #7; Documentation #6; Others #5, #3), 1 version section, 4 group headings, zero inner-commit subject, zero "Initial commit", zero entry without a `pull/N` link; api, cli, plugin, web 0 entries, 0 sections each.
- [x] 2.5 The release-commit proof: scratch branch, empty commit "Release v0.1.0-alpha.1", annotated tag on it, `--tag v0.1.0-alpha.1`: BEFORE config 3 472 entries with `- Release v0.1.0-alpha.1` at line 26; AFTER config 6 entries, no "Release v" line; tag and branch deleted, the lane branch at `8d772194` (`release-proof-before.md`, `release-proof-after.md`).
- [x] 2.6 The two findings recorded in the proposal, not acted on: #3 and #5 render under Others (their live labels carry `dependencies`, not `type:deps`; a label gap); the four domain loops are over `dom_commits` (the brief named the main config's line).

## 3. The pin (`cmd/devtool/cliff_template_test.go`)

- [x] 3.1 `TestCliffTemplatesRenderPullRequestsOnly`: each body's one group loop line equals the pinned line for its source list; the filter's index precedes `group_by`'s; the five lines identical once the source list is reduced; a config keeping the message catch-all must carry the filter before the grouping.
- [x] 3.2 `TestCliffParserBlocksAreIdentical`: the text between `commit_parsers = [` and `]` identical in the five, compared line by line.
- [x] 3.3 Green: `./devtool test --json Cliff ./cmd/devtool` — `ok github.com/burgdev/testorama/cmd/devtool 1.011s`.
- [x] 3.4 The mutants, each red, each restored (checksums identical to the pristine state), green again after: M1 the filter dropped from `cliff-web.toml` (four assertions red); M2 the filter moved after the grouping in `cliff.toml` (the order, the catch-all, the five-way identity red; on the real repository the same-pipe form fails the render — "Filter `filter` was called on an incorrect value" — and the inner-loop form prints an EMPTY `#### 🌀 Others` at `983e03c2`); M3 one parser block differing (`cliff-cli.toml`, `type:tooling` → `type:tools`; red at its line 9). Logs `mutant-M{1,2,3}.json`, `mutants-restored-green.json`.

## 4. The delta ruling

- [x] 4.1 Read `openspec/specs/ci-release/spec.md`, requirement `Label-driven changelogs`, whole. The sentence read is in the proposal; no sentence promises that a direct commit appears; "Merged-PR titles SHALL populate CHANGELOG.md" is the letter, and it loses no word.
- [x] 4.2 openspec refuses a delta-less change ("Change must have at least one delta", with or without `--strict`; every archived micro carries one): ONE `MODIFIED` delta `specs/ci-release/spec.md` carries the requirement whole plus one appended scenario, `Merge-commit pull requests render once, direct commits never` (the acceptance, A4). Written through the rooted assembler `~/.tmp-ci/micro-1215b-logs/build-deltas.py` (not committed): `--check --root` exit 0, zero `CHECK FAILED`, `TOTAL lost words: 0` (203 words in, 292 out). The decision recorded in the proposal for the review.

## 5. The gates

- [x] 5.1 `./devtool test '.' './cmd/devtool'`: exit 0 — `ok github.com/burgdev/testorama/cmd/devtool 17.429s` on the final file (`-run .`, race detector, compile slot 1 of 2; `gate-test.json`).
- [x] 5.2 The renders of 2 (`before-*.md`, `after-*.md`, `release-proof-*.md`).
- [x] 5.3 `./devtool docs build`: exit 0 in 121.8 s — `[SUCCESS] Generated static files in "build"`; a private `docs-site/node_modules`; no tracked file left dirty (`gate-docs.json`).
- [x] 5.4 `openspec validate fix-micro-2026-12-15-b --strict`: "Change 'fix-micro-2026-12-15-b' is valid"; `--all --strict`: 30 passed, 0 failed.
- [x] 5.5 `bash scripts/check-vocabulary.sh`: OK — 3168 files walked, no stray L-word outside the 41 allowlisted uses (after `git add`).
- [x] 5.6 `bash scripts/check-org-scope.sh`: PASS — "every query over tenant tables carries a tenant predicate or a reasoned global marker" (run although the change reads none of its inputs: migrations, sqlc queries).
- [x] 5.7 `./devtool typos`: OK — 2 findings over 4608 files at the dictionary's recorded count 2 (both pre-existing in `web/`, untouched here).
- [x] 5.8 `./devtool lint`: exit 0 — `lint-directives: green: 1258 Go file(s) walked`, `0 issues.` Ran twice, both told: the first red on this change's own test (`nolintlint`: an unused `//nolint:gosec` — gosec raises no G304 on a path built from the constant table); the directive removed, the test gate re-taken, the second green. The gate lines were written after it (markdown only).
- [x] 5.9 A18: `git diff --stat -- web/src` empty; zero Go product code, zero migration; `CHANGELOG.md` (the unreleased placeholder on `main`) untouched.

## 6. The clone commits and review

- [x] 6.1 One commit by strict pathspec on `fix-micro-2026-12-15-b` as `tbxy-agent[bot] <336722940+tbxy-agent[bot]@users.noreply.github.com>`, parent `8d772194`; no other branch touched (the clone's default local branch `alpha-1`, the worktree's HEAD branch, left as it is).
- [x] 6.2 Park for the one review (A13) and the master's landing.
