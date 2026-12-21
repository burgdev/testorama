# Tasks: fix-micro-2026-12-21-release-pins

THE LAWS: private clone on branch `fix-micro-2026-12-21-release-pins` at
`ab7529bd` (`main` at the dispatch: the release commit); logs under
`~/.tmp-ci/release-pins-1221-logs/`; never commit (the master lands by
pathspec); never an install through the symlinked `web/node_modules`
(Playwright is READ from it by the docs checks; the docs site's install is
its own, private under `docs-site/`); `dev lint` NOT run (no Go file may
change); no design; zero `web/src`, zero Go, zero migrations, zero config;
one heavy gate at a time. `/usr/lib/go-1.27/bin` first on the PATH in
every shell. A13's form: this spec-as-list and its implementation are one
pass. THE FORM: the alpha.3 re-pin, archived at
`openspec/changes/archive/2026-12-19-fix-micro-2026-12-19-release-pins/`.

## 1. The reads and the baselines (before any edit)

- [x] 1.1 Read: the brief, AGENTS.md, the lane-worker skill, the archived
  alpha.3 re-pin whole (proposal, tasks, delta), the twelve zone files as
  they stand, the three client recipes, the two send-results pages,
  `DEVELOPMENT.md`'s three alpha.3 mentions, the upgrade page's Job name
  and "from", the release workflow's tag source
  (`type=raw,value=${{ github.ref_name }}`), and the wider tree's alpha.3
  mentions for the history classification (the OpenAPI snapshot's
  DEPRECATED-since text, the fixtures, the comments, the records).
- [x] 1.2 `just dev-build`: "devtool: built ./devtool" (`00-dev-build.log`).
- [x] 1.3 The pins, written once and run on the untouched tree FIRST
  (`release-pins.sh` under the lane's logs: P1a, P1b, P2, P2b, P4, P5 —
  the docs build is P3): RED at `ab7529bd`, rc 1 — P1a the alpha.4 image
  grep answering nothing, P1b the alpha.3 form answering the ten lines,
  P2 everything off-value and the "from" exception unseen, P4 the Job's
  name and image on alpha.3, P5a no diff (`10-pins-baseline.log`; two
  guard bugs fixed before the green run: the P1 lists' collation, the
  empty-pathspec when no diff — the files untouched by both).

## 2. The item (one lane, one zone map — the proposal's "The zone")

- [x] 2.1 The twelve files (the table in the proposal): the tagged token
  `v0.1.0-alpha.4`, the token alone, applied by exact-text replacement
  with per-file occurrence assertions (README 1, quick-start 1, install
  1, Kubernetes 1, serverless 1, the CI page 1, the CLI page 1, the
  Jenkinsfile 1, the GitHub Actions workflow 2, the GitLab CI file 3, the
  compose file 1; the upgrade page 4 + the Job's name + the illustrated
  "from", the "from" replaced after the tag so it lands on alpha.3).
- [x] 2.2 The upgrade page's migrate Job: its name
  (`testorama-migrate-v0-1-0-alpha-4`) and its `image:` moved together;
  the UI port note and the "two tags that exist" sentence untouched.

## 3. The pins and the mutants (red, then green; the mutants in copies)

- [x] 3.1 `release-pins.sh` green on the edited tree: "pins: OK" — P1a
  exactly the ten lines (nine server-image lines + the GitLab client
  image), P1b nothing, P2 every tagged mention alpha.4 but the two named
  exceptions each seen once, P2b DEVELOPMENT.md keeps its three history
  mentions, P4 the Job on alpha.4 in name and image, P5a exactly the
  twelve zone files (DEVELOPMENT.md absent), P5b eighteen lines each side
  differing by their alpha token alone (`11-pins-green.log`; the first
  green attempt red at P5b on the guard's own bug — the `+` prefix not
  stripped before the token-normalised comparison, the alpha.3 lane's
  same finding; fixed in the check, the files untouched).
- [x] 3.2 The mutants, each applied by exact-text replacement to a SCRATCH
  copy of the zone under the lane's logs `mut/` (never the tree) and read
  with `ROOT=<scratch>` (`12-mutants.log`, `mutants.sh`): M1 as nine
  (one per server-image line but the pull line), M2, M3, M4, M5, M6, M7,
  M8 — "16 of 16 red at their pins" (M3 red at P4 ONLY: the Job's name is
  invisible to the image greps; M1i and M2 red at P1b alone: a "to"
  revert shares its line with the named "from" exception, so P2's
  line-grained filter cannot see it — P1b, the image grep, holds it;
  named for the review). Three harness bugs fixed during the run (the
  red-extraction matching every pin line, the accumulated per-mutant
  logs, the "only" branch grepping the literal expectation) — the files
  untouched by all three. The scratch copies removed; the clone green
  again after the run (pins rc 0).

## 4. The gates

- [x] 4.1 P3, twice — the strict docs build (`./devtool docs build --quiet
  --json`), started in the background (the pid recorded in
  `20-docs-build-before.pid` / `22-docs-build-after.pid`, the streams
  closed, each exited by its own): BEFORE at `ab7529bd` (the tree the
  pair's before side reads) `"ok": true` (`20-docs-build-before.log`);
  AFTER on the edited tree `"ok": true` (`22-docs-build-after.log`); the
  tree clean after both — the generators rewrote nothing tracked.
- [x] 4.2 The two docs checks on MY build: the mobile check (every route
  the build writes, the phone widths 412/390/360/320) rc 0
  (`24-mobile-check-full.log`, `--quiet`: zero pan lines); the hit-area
  check (every Copy button 44 by 44 under a coarse pointer) rc 0
  (`25-hit-check.log`). Playwright READ from the symlinked
  `web/node_modules`; the docs site's install is its own private
  `docs-site/node_modules` (the recipe's `_docs-install`, the symlink
  guard green).
- [x] 4.3 `openspec validate fix-micro-2026-12-21-release-pins --strict`
  (`26-validate.log`).
- [x] 4.4 The vocabulary gate with the change folder staged (the gate
  walks `git ls-files`): "vocab: OK" (`27-vocab.log`); the gate's own
  grep by hand over the change folder and the zone: no hit; the banned
  word appears in no file this lane wrote.
- [x] 4.5 `./devtool typos` (`28-typos.log`).
- [x] 4.6 actionlint over the changed workflow example
  (`examples/ci/github-actions.yml`; the GitLab CI file and the
  Jenkinsfile are not GitHub workflows): clean (`29-actionlint.log`).
- [x] 4.7 The pins the alpha.3 re-pin left, grepped: every recipe names
  the tag by a variable where a variable can stand — one literal
  `TESTORAMA_TAG` per recipe (GitLab: one per job) read through
  `${TESTORAMA_TAG}` (the Jenkinsfile's two stages, the GitLab curl
  URLs, the GitHub Actions `gh release download "$TESTORAMA_TAG"`);
  the client image and the action's ref are literals (a job image and a
  `uses:` ref take no variable) and are pinned by P1a/P2. Recorded in
  the proposal's pins table (`30-pins-left.log`).
- [x] 4.8 A18: `git diff --stat -- web/src` empty; `git status -- '*.go'`
  empty; no pixel moves — the version string in code blocks and commands
  is what a reader sees, so the cheap-form pair of ONE changed page is
  shot: the upgrade page, before (the tree at `ab7529bd`, the pages on
  alpha.3) and after (the same commit plus this lane's working diff, on
  alpha.4), by ONE recipe (`just docs mobile-check --pages
  /self-hosting/upgrade/ --widths 1280 --shots <dir> --themes light`),
  the commits and the sha256s in `pair/PAIR-MANIFEST.txt` (before
  `4662dcf8…`, after `eb40ee01…`, same cssHeight 3581 — the layout
  identical, the version string moved; `31-a18.log`). The devtool's docs
  delegate cannot carry recipe flags (pflag refuses `--pages` before the
  pass-through), so the flagged runs went through `just docs` direct —
  the same recipe the devtool wraps; named per the skill's exception.
- [x] 4.9 No `file:line` citation in the change's files (A4: cited by the
  line's text) — grep rc 1 over the change folder (`31-a18.log`).
- [x] 4.10 The delta's rooted check — run by THE REVIEW, not the lane
  (the lane wrote no assembler; the review's `rv-build-deltas.py <scratch>
  ab7529bd`, rc 0): the standing letter untouched, the seven declared
  spans each anchored once, the delta's word stream identical to the
  letter plus the spans, six scenarios both sides, "TOTAL lost words: 0".

## 5. The handoff

- [x] 5.1 The handoff report (the lane-worker skill's format): what moved
  per file with the greps; the pins' red and green logs; the mutants'
  log; the pair's manifest; the COMPLETE files-touched list (twelve zone
  files + the change folder's three); what the brief was silent on and
  the decisions (the proposal's "Silent on the brief"); then PARK for
  the one GLM review (A13, A7). NEVER COMMIT — the master lands by
  strict pathspec.

## 6. The fix round (the merge with `main`, `eb9c0612`)

THE FINDING (the master's, at the landing): the Helm chart's change (PR
#66, written before alpha.4 existed) landed through the merge and pinned
alpha.3 twice more on the Kubernetes page — the chart's checkout line
and its `--set image.tag` override, both where a reader acts; the
change's own pin script read RED on the merged tree. The first pass's
zone edits are LANDED (the master's commit); the fix round's diff since
the merge is the two lines plus this change folder's extension. Logs
under `~/.tmp-ci/release-pins-1221-logs/fixround/`.

- [x] 6.1 The pins extended FIRST, then the baseline: the script's P1
  set gains the two lines (P1c the checkout line, P1d the
  `--set image.tag` override — both invisible to the image greps, each
  carries its own pin), P1a's Kubernetes entry moves to its post-merge
  line (the Helm intro gained a line above the Deployment), P5 takes the
  fix round's diff shape (the zone file + the change folder's two, the
  token law scoped to the zone file) — then RED on the clean merged
  tree, rc 1: P1c and P1d red, P2 naming the two off-value lines
  (`01-pins-baseline-merge.log`; the pre-extension read
  `00-pins-at-tip-before-script-fix.log` kept as the master's landing
  record).
- [x] 6.2 The two lines re-pinned, each in its own line, its tag alone:
  the checkout line and the `--set image.tag` override on the Kubernetes
  page (`git diff`: exactly two hunks, one line each side; the zone's
  alpha.3 grep answers nothing but the named exceptions).
- [x] 6.3 The change extended: the proposal's reading gains the file's
  two lines and the counts (twenty lines in thirteen files, twenty-two
  token moves, twenty changed lines, twelve files), the zone table and
  the "What changes" list gain them, the pins gain P1c/P1d and P5's new
  shape, the mutants gain M9a/M9b, "Silent on the brief" gains the fix
  round's items; the delta UNTOUCHED (the standing letter as modified
  already covers the two lines).
- [x] 6.4 The pins GREEN at the tip, rc 0 — P1a exactly the ten lines
  (the Kubernetes image line at its post-merge place), P1b nothing, P1c
  and P1d each once, P2 every tagged mention alpha.4 but the two named
  exceptions, P2b, P4, P5a exactly the fix round's three files, P5b the
  token-alone law on the zone file (`02-pins-green.log`).
- [x] 6.5 The mutants where they apply, in SCRATCH copies read with
  `ROOT=<scratch>`: M9a the checkout line back to alpha.3 → red at P1c
  and P2; M9b the `--set image.tag` override back → red at P1d and P2;
  M1d re-run (the Kubernetes image back) → red at P1a, P1b and P2 — the
  P1a entry's post-merge move verified (`03-mutants-M9a.log`,
  `03-mutants-M9b.log`, `03-mutants-M1d.log`); the scratch removed, the
  clone green after the run.
- [x] 6.6 P3, twice — the strict docs build (`./devtool docs build
  --quiet --json`, started in the background, the pid recorded in
  `04-docs-build-before.pid` / `06-docs-build-after.pid`, the streams
  closed, each exited by its own): BEFORE on the clean merged tree (the
  tree the pair's before side reads) `"ok": true`
  (`04-docs-build-before.log`); AFTER on the edited tree `"ok": true`
  (`06-docs-build-after.log`); the tree clean of tracked rewrites after
  both.
- [x] 6.7 The two docs checks on MY build, scoped to the merge's page
  (`/self-hosting/kubernetes/`): the mobile check (the phone widths
  412/390/360/320) rc 0, zero pans (`08-mobile-check-k8s.log`); the
  hit-area check rc 0 (`09-hit-check-k8s.log`). Playwright READ from the
  symlinked `web/node_modules`; the docs site's install its own private
  `docs-site/node_modules`.
- [x] 6.8 A18, the cheap-form pair of the Kubernetes page (the brief's
  page): before (the clean merged tree, the two lines on alpha.3) and
  after (the same commit plus the fix round's working diff, on alpha.4),
  by ONE recipe (`just docs mobile-check --pages
  /self-hosting/kubernetes/ --widths 1280 --shots <dir> --themes light
  --json <manifest>`), the commits and the sha256s in
  `pair/PAIR-MANIFEST.txt` (`05-pair-before.log`, `07-pair-after.log`);
  `git diff --stat -- web/src` empty, `git status --short -- '*.go'`
  empty (`13-a18.log`).
- [x] 6.9 `openspec validate fix-micro-2026-12-21-release-pins --strict`
  (`10-validate.log`).
- [x] 6.10 The vocabulary gate (the gate walks `git ls-files`; the
  change folder is tracked at the merge) (`11-vocab.log`).
- [x] 6.11 `./devtool typos` (`12-typos.log`).
- [x] 6.12 The handoff: the two lines with the greps (the alpha.3 count
  in the zone: ONE, the history line), the pin script's tails, the
  pair's manifest, the COMPLETE files-touched list since the merge; then
  PARK (A7 — the fix round returns to the same agent). NEVER COMMIT —
  the master lands by strict pathspec.
