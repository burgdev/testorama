# Tasks: fix-micro-2026-12-18-docs

THE LAWS: private clone on branch `fix-micro-2026-12-18-docs` from
`2095ffa2374664bfeba926cabf584fb2d0ad1fe4` (`main` at the dispatch; the spec
was written on its own branch `spec-fix-micro-2026-12-18-docs` and the master
carries the folder over); the worktree READ-ONLY (reads with
`git --no-optional-locks`); logs under `~/.tmp-ci/docs-micro-1218-logs/`;
`TMPDIR=~/.tmp-ci`; no design; zero `web/src`, zero Go, zero migrations, zero
config; the box: one heavy gate at a time, `dev lint` ONCE at the very end.
The report's own identifiers never reach the tree
(`forbidden-strings.txt` in the lane's logs). The owner's and the user's words
are spec content, carried verbatim in the proposal.

## 1. The reads and the baselines (before any edit)

- [x] 1.1 Read: this proposal (every item, pin and mutant), the user's report
  (read-only; items 5, 11, 12), the nine pages and the four embedded example
  files as they stand, and the code each citation names (`02-reads.log`
  lists every file:line the spec read).
- [x] 1.2 `just dev-build`: "devtool: built ./devtool" (`00-dev-build.log`,
  built in the spec pass; the same binary drove this pass's gates).
- [x] 1.3 The pins, written once and run on the untouched tree FIRST
  (`docs-pins.sh` under the lane's logs, 31 pins — the proposal's plus PXB,
  the forbidden-strings sweep over every touched file; rc 1 on any red):
  21 RED at `e63f0213` (`10-pins-baseline.log`), the 8 green ones the
  guards (P1c, P1e, P5c, P7b, PXB by nature; P2d, P3c, P5e under their
  mutants M6b, M6, M15b). The tag pins run against the clone's tags
  (`git tag --list`: `v0.1.0-alpha.1`, `v0.1.0-alpha.2`).

## 2. The items (one lane, one zone map — the proposal's "The zone")

- [x] 2.1 Item 1 — `docs-site/docs/send-results/ci.md`,
  `examples/ci/gitlab-ci.yml`, `examples/ci/Jenkinsfile`,
  `examples/ci/github-actions.yml`, `examples/ci/README.md`: one
  `scripts/testo.sh` recipe per system, fetched by a pinned tag variable
  (raw by tag; the action `@v0.1.0-alpha.2`); the `run` snippets and the
  binary-download prose gone, and the framing that presupposed them gone
  with them (the intro, the table's row, each lead-in, the snippet
  markers, `examples/ci/README.md`: the bash uploader is THE recipe; no
  "fallback"; nothing on where a binary comes from) — the three files
  carry one `upload` snippet each (`after_script`, the `post` block,
  `if: always()`), ci.md's why line is the master's wording; the
  table keeps `testo run`/`testo upload` as the binary path with a link to
  the CLI page; no client image, no release assets; the why sentence in the
  master's wording (a prerelease is never `releases/latest`: that redirect
  resolves to the latest full release only, so the recipe pins a tag) and
  never the withdrawn "publish images and tags only".
- [x] 2.2 Item 2 — `quick-start.md`: the tag `v0.1.0-alpha.2`; the `:edge`
  tracks `main` sentence after the tag policy; the same pin in
  `install.md`, `serverless.md` and `examples/config/volume-watch/docker-compose.yml`.
- [x] 2.3 Item 3 — `README.md`: the Docker quick start on 8080 (both lines),
  the tag equal to quick-start.md's, the one sentence that names 8670 as
  the developer demo recipe's port.
- [x] 2.4 Item 4 — `upgrade.md`: the basic upgrade between two existing
  tags; the migrate Job's image line and name on `v0.1.0-alpha.2`; the
  Bump-rules sentence; no `v1.x`.
- [x] 2.5 Item 5 — `monitoring.md`: the scrape token and the Secret, the
  scrape configuration, the ServiceMonitor, the never-sentence, the five
  alerts (the proposal's table, `absent(testorama_up)`); the probe rows kept.
- [x] 2.6 Item 6 — `docs-site/docs/index.md`: the one "tracks `main`" line.
- [x] 2.7 Item 7 — NEW `docs-site/docs/self-hosting/kubernetes.md` (239
  lines; the
  proposal's seven parts, the replica statement with its eleven citations
  and the count as the code's truth with its conditions — migrations once
  through the migrate Job and `--no-migrate` at two or more replicas,
  session affinity a deployment requirement — at most 240 lines);
  `docs-site/sidebars.ts` (after `self-hosting/reverse-proxy`);
  the index's "Host it" door; the links from install.md (Next steps),
  upgrade.md (the fleet section) and monitoring.md (the probe block).
- [x] 2.8 Item 8 — `set-up-for-your-team.md`: the one `[::]:8080` note after
  the bind example; the example line unchanged.
- [x] 2.9 Item 9 — `auth.md`: the mint sentence, verbatim, as one paragraph
  after the personal-access-token cap paragraph.

## 3. The pins and the mutants (each red, then restored)

- [x] 3.1 `docs-pins.sh` green on the edited tree: "pins: OK (31 pins)"
  (`11-pins-green.log`; the check's tag regex read `v0.1.0-alpha.2` as
  `v0.1.0` on the first run — fixed in the check, the files untouched).
- [x] 3.2 The mutants, each applied by exact-text replacement to a SCRATCH
  copy of the touched files under the logs' `mut/` (never the tree), read
  against the pins with `ROOT=<scratch>` (`12-mutants.log`, `mutants.py`):
  M1–M29 with M6b and M15b, "31 of 31 red at their pin"; the scratch
  removed and the tree green again after the run. (Conduct note: P7c and
  P9a printed their FAIL from an embedded python without counting it, so
  the script exited 0 on a red pin — the first run shows the six mutants
  red at their pins with rc 0; the counter fixed, the run repeated.)
- [x] 3.3 The YAML, parsed (PyYAML `safe_load_all` on every fenced `yaml`
  block of the Kubernetes and monitoring pages, and the two YAML
  examples): 8 blocks, 0 bad (`13-yaml.log`); P7c reads the Deployment
  facts off the parsed document; `kubeconform -strict` (Kubernetes 1.31)
  over the page's Deployment and Service: Valid 2, Invalid 0. `promtool`
  is not on the box: the Prometheus blocks are parse-checked alone.

## 4. The gates

- [x] 4.1 The strict docs build: `./devtool docs build --quiet --json` in
  the background (pid recorded in `20-docs-build.pid`, stopped by that
  pid's own exit), `"ok": true`, `exit_code: 0`, 162 s (`20-docs-build.log`:
  the snippet seam resolved the three `upload` recipes, the versions
  check OK, Docusaurus built, the explorer assets OK); `git status --short`
  after it names ONLY the zone's 17 files — the generators rewrote nothing
  tracked. The built site carries `/self-hosting/kubernetes/` and the
  index's "tracks `main`" line.
- [x] 4.2 `openspec validate fix-micro-2026-12-18-docs --strict`: "Change
  'fix-micro-2026-12-18-docs' is valid" (`21-validate.log`).
- [x] 4.3 The rooted assembler `--check --root <clone>` rc 0: `declared
  spans 3, replaced words 1 (declared), lost words 0`
  (`22-deltas-check.log`); `openspec/specs/` and the change folder's
  delta untouched by this pass.
- [x] 4.4 `bash scripts/check-vocabulary.sh` with the touched files staged:
  "vocab: OK — 3246 files walked" (`23-vocab.log`).
- [x] 4.5 `./devtool typos`: "typos: OK — 2 at or under the dictionary's
  recorded count 2" (both pre-existing under `web/`; `24-typos.log`).
- [x] 4.6 `./devtool lint`: NOT run — the master's word for this pass ("not
  needed for a docs micro unless a Go file changes: none may"); zero Go
  files touched (`git status -- '*.go'` empty).
- [x] 4.7 A18: `git diff --stat -- web/src` empty; the files-touched list
  is the zone map's every row: 17 files (16 modified, the new page).

## 5. The handoff

- [x] 5.1 The handoff report (the lane-worker skill's format): per item
  what changed with the pin's line; the files-touched list COMPLETE; the
  pin baseline numbers against the green run; what the spec was silent on
  and the decision; then PARK for the one GLM review (A13, A7).
