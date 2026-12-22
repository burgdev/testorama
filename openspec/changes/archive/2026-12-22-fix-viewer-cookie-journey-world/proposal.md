# Proposal: fix-viewer-cookie-journey-world

<change type="fix" scope="web/tests/journey/viewerCookie.e2e.ts, web/tests/journey/viewerCookieLoop.e2e.ts, web/tests/journey/viewerCookieWorld.ts, web/tests/journey/viewer-cookie-recipe.sh, justfile, .github/workflows/ci.yaml, .gitignore">A FOLLOW-UP of the archived P0 `fix-report-viewer-session-cookie` (landed on `main` at `ca0cf880`): its three journey cells read the world the lane's own hand-run recipe writes (`.journey-viewer/world.json`) and, under the seeded journey gate (`just journey`, on every push to `main`), FAILED on its absence — three reds in the tier-3 tail. The tree's law for a journey that needs another world is the skip that names it (the `settings-detection-policy-plugins` precedent): each cell now SKIPS under the seeded gate, naming the world and the recipe, and RUNS under its own recipe, `just journey-viewer-cookie`, which ci.yaml's tier-3 tail runs after the journey gate on every push to `main`. No product code; no pixel moves (the diff under `web/src` is empty); two deltas: `journey-battery` ("A journey states its own preconditions") and `ci-release` ("Three-tier verify ladder").</change>

## Why

THE OWNER's P0 report asked (archived proposal, verbatim): "Add an
end-to-end test for the browser path: log in (password and OIDC), then
open a run's report and its iframe assets with only the cookie, and
expect 200." That ask is truly answered only when CI RUNS the cell: a
cell that only a lane's hand-run recipe exercises is a cell no push to
`main` proves. The P0 landed the cells; the tier-3 tail (which runs on
pushes to `main` only, so the pull request's `ci` was green) found them
red on the missing world. This change makes the cells skip where their
world cannot exist and runs them where it does.

THE MASTER's BRIEF (Dec 21, `~/.tmp-ci/master/brief-fixround2-viewer-cookie.md`),
"THE FAILURE" and "What is asked", verbatim:

> ## THE FAILURE (CI, the train's battery on `ca0cf880`, job "tier 3 tail", `ci` run `50866125619`)
>
> The journey gate on `main` (`just journey`: the seeded recipe, an auth-free server without an issuer) runs EVERY `web/tests/journey/*.e2e.ts`: the P0's three cells read the world file the lane's own hand-run recipe writes (`.journey-viewer/world.json`: the run id, the attachment hash, the result id) and fail on its absence:
> - `viewerCookie.e2e.ts:105` "password login → every mount answers 200 with only the cookie" (30.1 s)
> - `viewerCookie.e2e.ts:120` "OIDC login through the loopback IdP → every mount answers 200 with only the cookie" (8.4 s)
> - `viewerCookieLoop.e2e.ts:96` "the refusing mount: the state, not a second redirect" (`ENOENT …/.journey-viewer/world.json`)
> 559 others passed; 4 skipped. The pull request's `ci` was green because the tier-3 tail runs on pushes to `main` only.
>
> ## What is asked
>
> 1. THE GUARD: each of the three cells skips, with a reason naming the world and the recipe, when the world file is absent: "this journey needs the viewer-cookie recipe's world (a logged-in server and the loopback identity provider): run just <the recipe> first" (the precedent's voice). The seeded gate then reports three skips, not three failures.
> 2. THE CELLS RUN IN CI: the tier-3 tail (`.github/workflows/ci.yaml`: the job "tier 3 tail (e2e, journeys, dogfood, web, docs)"): add ONE step after the journey gate that runs the viewer-cookie recipe's own world (`web/tests/journey/viewer-cookie-recipe.sh serve|run|stop`: read it: its build step, its ports (9221, 9222: fixed: can they collide with the job's other servers? read the job's steps) and its seeding) so the three cells are exercised on every push to `main`: a `just` recipe that wraps the three phases with the compile slot and stops the servers by their recorded pids even on failure (a trap); actionlint over the workflow; the job-level context laws (no `shell:` or `env: runner.*` at job level). The step must FAIL the job when a cell fails (no swallowed exit code) and must print each cell's outcome.
> 3. THE PROOF (locally, in your clone): (a) the seeded gate's behaviour toward the three cells: run the journey gate filtered to them under the seeded recipe (`./devtool web journey -- --grep viewerCookie` or the recipe's filter: read its flags): three SKIPPED with the reason, rc 0; (b) your new `just` recipe whole: serve, run (three cells PASSED), stop: rc 0, no listener left on the band; (c) a mutant of the guard (the skip removed: the three cells FAIL again on the missing world under the seeded recipe): red, then restored byte for byte.
> 4. THE SPEC of the follow-up (`openspec/changes/fix-viewer-cookie-journey-world/`: a spec as a list in the micros' form: proposal, tasks; a delta only where a standing capability's text changes: the CI's journey gate (`ci-release`?) if the law says every journey cell runs under the seeded gate: read and say): the owner's end-to-end ask ("add an end-to-end test for the browser path") is truly answered only when CI runs it: say so in the proposal.
> 5. The gates: the vocabulary gate (never write the banned word); `./devtool typos`; `openspec validate fix-viewer-cookie-journey-world --strict`; actionlint; shellcheck on the recipe; `bash -n`.

## What the tree's law says (read before the deltas)

- `journey-battery`, "A journey states its own preconditions": "Every
  journey SHALL state the world it needs in its own setup … and set it,
  or walk in by URL", and the scenario "Each journey file runs alone":
  "WHEN any journey file runs alone against a freshly seeded scratch
  server THEN it passes, and so does the whole suite in one serial run."
  So YES: the law has every journey cell pass under the seeded gate —
  with one ruled carve-out, the scale family ("The scale family states
  its precondition": a skip that reports the floor it measured, and a
  recipe of its own, `just scale`). The viewer-cookie cells are a second
  family of that class: a world the seeded server cannot state (auth=keys
  with the loopback IdP stub as the issuer). The delta says so: the skip
  that names the world and the recipe, the gate's three skips, and the
  cells under their own recipe on every push to `main`.
- `ci-release`, "Three-tier verify ladder": "pushes to `main` run the
  Tier-3 tail (`just _ci-release-tail`, embedding `web/dist` via
  `_web-build` before `journey`)" and "Local single-box `just check`
  (`_ci`), `just release` (`_ci-release`) … SHALL stay unchanged." The
  step is added to the workflow's `release-e2e` job AFTER
  `_ci-release-tail`, as the brief names it; `_ci-release-tail` itself
  is untouched, so the local `just release` battery does NOT run these
  cells (a fold of `just journey-viewer-cookie` into `_ci-release-tail`
  would cover both with one line — the master's call; the brief named
  the step). The delta amends the bullet that enumerates what the push
  to `main` runs.

## What Changes

- **THE GUARD** (`web/tests/journey/viewerCookieWorld.ts`, new): the one
  read of `.journey-viewer/world.json`, shared by the three cells; when
  the file is absent the cell ends as a SKIP whose reason is, verbatim,
  "this journey needs the viewer-cookie recipe's world (a logged-in
  server and the loopback identity provider): run just
  journey-viewer-cookie first (web/tests/journey/viewer-cookie-recipe.sh
  serve writes .journey-viewer/world.json)" — the precedent's `skip`
  shape (`test.skip(true, reason)`, the `never` return). The two cells
  of `viewerCookie.e2e.ts` and the one of `viewerCookieLoop.e2e.ts`
  drop their own `world()` readers and call it FIRST (the world is the
  precondition, read before any login). With the skip removed the three
  cells fail on the missing file (ENOENT) — the mutant, below.
- **THE RECIPE'S RUN READS ITS OUTCOMES BACK**
  (`web/tests/journey/viewer-cookie-recipe.sh`): `run` keeps the list
  reporter for the reader and adds the JSON reporter (its file under the
  state dir); a new `report <run.json>` phase prints each cell's
  outcome — PASSED, SKIPPED with its reason, FAILED with its first
  error line — and exits 0 only when every cell passed and at least one
  ran. `run` keeps playwright's exit code and the read-back's own
  verdict: under the cells' OWN recipe a skip is a red (the world is
  that recipe's to state: a skip there means `serve` did not state it),
  so the CI step cannot go green on three skips. Extra arguments reach
  playwright (`run --grep …`).
- **THE `just` RECIPE** (`justfile`: `journey-viewer-cookie` and its
  steps `_journey-viewer-cookie-steps`, the `_web-build` /
  `_web-build-steps` shape): ONE take of the compile slot around the
  three phases (A11); it refuses (exit 2) when `web/distembed_gen.go`
  is absent (the SPA is `_web-build`'s: CI runs it first, locally `just
  web build`; this recipe never installs and never rebuilds the SPA, so
  a clone with a symlinked `web/node_modules` may run it), builds
  `.journey-viewer/testorama` from the current tree with
  `_web-build-steps`' own flags (`-trimpath -ldflags="-s -w"`: in CI a
  relink from that build's cache), then `serve`, `run`, and — through an
  EXIT trap, so after a failed `serve` or `run` too, the exit code kept
  — `stop`, which stops both servers by their recorded pids.
- **THE CI STEP** (`.github/workflows/ci.yaml`, job `release-e2e`): one
  step after `just _ci-release-tail`, `timeout-minutes: 30`, `run: just
  journey-viewer-cookie`. No collision with the job's other servers: the
  job's steps are serial on one runner and the tail's own servers are
  stopped by the time this step runs (`journey-clean` on 8891,
  `dogfood-clean` on 18086); 9221 and 9222 appear nowhere else in the
  tree. No job-level `shell:` or `env: runner.*` is introduced (the step
  is a plain `run:`).
- **THE SCRATCH STATE IS IGNORED** (`.gitignore`): `/.journey-viewer/`
  beside `/.journey/` — the P0's recipe wrote its binary, database and
  objects there without an ignore line, so every clone that ran it
  carried them as untracked (outside the brief's named files; one line;
  flagged in the handoff for the master's pathspec).
- **Spec deltas**: `journey-battery` (MODIFIED "A journey states its own
  preconditions": the paragraph on a journey whose world another recipe
  states; "Each journey file runs alone" gains the skip; a new scenario
  "A journey needs another world than the seeded gate's" with the
  mutant) and `ci-release` (MODIFIED "Three-tier verify ladder": the
  bullet that enumerates the push to `main`'s runs gains the step; the
  install-guard paragraph states what the recipe does not do; a new
  scenario "The viewer-cookie cells run under their own world").
  Assembled from the root text by `~/.tmp-ci/viewer-cookie-journey-logs/build-deltas.py`
  (`--check`: TOTAL lost lines: 0).

## The zone (the implementation's files)

`web/tests/journey/viewerCookie.e2e.ts`, `web/tests/journey/viewerCookieLoop.e2e.ts`,
`web/tests/journey/viewerCookieWorld.ts` (new), `web/tests/journey/viewer-cookie-recipe.sh`,
`justfile`, `.github/workflows/ci.yaml`, `.gitignore`, and this change's
own `openspec/changes/fix-viewer-cookie-journey-world/`. Nothing under
`web/src`; no Go; no SQL.

## Decisions the brief was silent on (recorded for the review)

1. **A shared module for the guard** rather than a `skip` per file: one
   wording, one path, one `existsSync`, imported by both cells (the
   `storedZip.ts` class of helper: not a `*.e2e.ts`, so never a test file).
2. **The world is read before the login** in the two cells of
   `viewerCookie.e2e.ts` (the P0 read it after): the precondition comes
   first, so the skip costs no navigation and the mutant fails all
   three cells the same way (ENOENT) — in CI the two login cells failed
   at the login door first (30.1 s and 8.4 s) and only the loop cell on
   the file.
3. **A skip is a red under the cells' own recipe** (`report`): the brief
   asked that the step fail when a cell fails; a step that went green on
   three skips would not exercise the cells, which is the step's whole
   purpose. Playwright exits 0 on skips, so the recipe reads the JSON.
4. **The binary is built with `_web-build-steps`' flags**, not
   `_journey-serve`'s version ldflags: the cells read no version, and
   the tail's own `_web-build` has just compiled that variant (a relink,
   not a third full compile of the tree on a two-vCPU runner).
5. **`.gitignore`** — outside the brief's named files (above).
6. **shellcheck's one finding is HEAD's**: SC2337 at the seed's
   `curl … | grep -q cookie-journey` (shellcheck 0.12's check; HEAD's
   line 173 = this change's 179, shifted by six header lines); the lines
   this change wrote carry none. Left as found and named in the handoff
   with its one-line fold.

## Impact

- Spec deltas: `journey-battery` (MODIFIED "A journey states its own
  preconditions"), `ci-release` (MODIFIED "Three-tier verify ladder").
- No pixel moves: the diff under `web/src` is empty — the code review
  alone is owed (A18's no-pixel class).
- CI: one step, about one minute on the runner (the binary relinks from
  `_web-build`'s cache; boot and seed about ten seconds; the three
  cells about five).
