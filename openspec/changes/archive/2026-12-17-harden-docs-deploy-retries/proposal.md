# Proposal: harden-docs-deploy-retries

<change type="fix_micro" scope="ci-release">The `docs` workflow's deploy no longer fails on the artifact service's listing lag, and a re-run of a failed deploy works: the workflow deletes the run's stale `github-pages` artifact before the upload, waits — at most five minutes — until the run lists the artifact the attempt uploaded and no other, then deploys; the job gains `actions: write`; DEVELOPMENT.md says both</change>

## Why

A MICRO CHANGE under A13 (spec-as-list, no design, one lane that also
implements, one review, one landing): one config file, one doc, one delta.
THE BRIEF'S READING, CORRECTED FIRST — because item 1 as briefed would
have changed nothing:

- The brief read the failures as the deploy step running out of "its ten
  retries (`error_count: 10`, `reporting_interval: 5000`)" in a "50-second
  fetch window". **At the pinned sha the action has no fetch window and no
  retry**: `actions/deploy-pages@368f8252` calls `getArtifactMetadata` ONCE,
  in `Deployment.create` (`dist/index.js`: `main` → `deployment.create` →
  one `artifactClient.listArtifacts()`; a zero count throws at once), and
  reads `error_count` and `reporting_interval` only in `Deployment.check`,
  the **deployment-status poll after a deployment was created** — a stage
  none of the failed runs ever reached. `action.yml` confirms the names and
  units (`error_count`, default `10`, "Maximum number of status report
  errors before cancelling a deployment"; `reporting_interval`, default
  `5000`, milliseconds). Every one of the sixteen attempt logs shows ONE
  "Fetching artifact metadata" line, 0.25–0.53 s after the upload's
  "successfully finalized". `error_count: 60` would have been a no-op with
  a false comment beside it; the brief's own alternative — "or the cleanest
  equivalent" — is what this change builds: the workflow itself holds the
  window.
- The count: **fifteen runs, five failed (six failed attempts), ten
  deployed** — not seven, four, three. `50060191911` (`726c01d5`, 13:08) is
  a fifth failure the brief does not list. (The lane's `05-run-list.log` is
  one page of twelve: the three earliest runs — `50004853369`,
  `50005534695`, `50009075603` — deployed through the same steps
  at gaps of 0.41 s, 0.33 s and 0.33 s; the review's count.)
- "The three runs that succeeded were lone pushes with no heavy `ci`
  uploading in parallel": every push-triggered `docs` run — the ten
  successes included — has its own same-sha `ci` run started the same
  second (`docs 50110188531` 17:09:58 ↔ `ci 50110188596` 17:09:58), and
  five of the ten successes had another run's shard upload within ±60 s
  of their fetch (the successes' nearest at −15…+9 s, the failures' at
  −34…+17 s — no separation). PR #28's own `ci` (`50128236843`) had
  finished at 18:57:55,
  before the 18:58:52 and 18:59:12 pushes. So "a heavy `ci` uploading in
  parallel" does not separate the two populations; it is the suspected
  cause, stated as such wherever this change states it.

THE FACTS (read on 2026-12-17 before any edit; `gh run view --log` and the
jobs API; logs under `~/.tmp-ci/docs-retries-logs/`, `05`–`14`): each
attempt's upload finalized with an id, then the deploy fetched once.

| run | attempt (push) | upload finalized → fetch (UTC) | gap | found | outcome |
| --- | --- | --- | --- | --- | --- |
| 50004853369 | 1 (`4272da5c`) | 07:56:59.889 → 07:57:00.299 | 0.41 s | 1 | deployed |
| 50005534695 | 1 (`63c72042`) | 08:02:53.766 → 08:02:54.101 | 0.33 s | 1 | deployed |
| 50009075603 | 1 (`5ee87ac3`) | 08:23:51.284 → 08:23:51.614 | 0.33 s | 1 | deployed |
| 50009459407 | 1 (`bbea1446`) | 08:28:21.131 → 08:28:21.658 | 0.53 s | 1 | deployed |
| 50018506792 | 1 (`55943102`) | 09:20:01.590 → 09:20:01.989 | 0.40 s | 1 | deployed |
| 50021337673 | 1 (`5361ce90`) | 09:36:37.372 → 09:36:37.833 | 0.46 s | 1 | deployed |
| 50026142822 | 1 (`8be5b63a`) | 10:01:27.236 → 10:01:27.558 | 0.32 s | 1 | deployed |
| 50060191911 | 1 (`726c01d5`) | 13:12:26.380 → 13:12:26.757 | 0.38 s | 0 | failed: "No artifacts named … were found" |
| 50061424730 | 1 (`db3d7c31`) | 13:18:04.025 → 13:18:04.345 | 0.32 s | 0 | failed, the same |
| 50061966821 | 1 (`94677e3b`) | 13:22:15.553 → 13:22:15.848 | 0.30 s | 0 | failed, the same |
| 50061966821 | 2 (the re-run, 14:08) | 14:11:32.330 → 14:11:32.583 | 0.25 s | 2 | failed: "Multiple artifacts named … Artifact count is 2" |
| 50072748400 | 1 (dispatch, `94677e3b`) | 14:16:37.262 → 14:16:37.671 | 0.41 s | 1 | deployed |
| 50073854831 | 1 (`9140b5a7`) | 14:22:35.986 → 14:22:36.347 | 0.36 s | 1 | deployed |
| 50110188531 | 1 (`c63d854c`) | 17:14:07.795 → 17:14:08.248 | 0.45 s | 1 | deployed |
| 50132478537 | 1 (`9aa605f6`) | 19:01:56.575 → 19:01:56.907 | 0.33 s | 0 | failed: "No artifacts named …" |
| 50132544212 | 1 (`163d03b6`) | 19:06:47.678 → 19:06:48.148 | 0.47 s | 0 | failed, the same |

- The five listing failures fall in two bursts of `main` pushes — 13:08:20,
  13:14:53, 13:17:44 and 18:58:52, 18:59:12 — each with a heavy `ci` run
  alive (`12-contention.log`, `13-window-*.log`); the lag-failed artifacts
  are listed today (`14-run-artifacts.log`): the listing is eventually
  consistent, and its delay is not observable from outside (the action never
  waited).
- The re-run's run lists BOTH attempts' artifacts through
  `GET /repos/{o}/{r}/actions/runs/{run_id}/artifacts` (17125041901 and
  17119708070; `14-run-artifacts.log`), and the action refuses two.
- `actions/upload-pages-artifact@fc324d35` (v5.0.0) exposes `artifact_id`
  ("The ID of the artifact that was uploaded") from the inner
  `upload-artifact`'s `artifact-id`.
- The token: GitHub's REST reference gives "List workflow run artifacts"
  the permission `"Actions" repository permissions (read)` and "Delete an
  artifact" `"Actions" repository permissions (write)`; the workflow-syntax
  reference: "For each of the available permissions … you can assign one of
  the access levels: `read` (if applicable), `write`, or `none`. `write`
  includes `read`. If you specify the access for any of these permissions,
  all of those that are not specified are set to `none`." — `actions` and
  `pages` are two entries of that table, so **`pages: write` does not
  include `actions`**, and the `docs` job, specifying `contents`, `pages`
  and `id-token`, holds `actions: none` today. The repository's precedent
  says the same: `build.yml`'s `cleanup` job carries `actions: write #
  artifact deletion` for this very DELETE; `ci.yaml`'s `plan` carries
  `actions: read`.

THE READING: the artifact service's listing sometimes lags the upload's
finalize; under what load is unknown (the bursts above are the
correlation, not a proof). What is certain is the action's single fetch a
third of a second behind the finalize — and that a re-run of such a failure
then trips over the first attempt's artifact.

## What Changes

### 1. `.github/workflows/docs.yml` — the fetch window (item 1)

No `deploy-pages` input is added (it takes none that apply). Two steps
around the upload, values through `env:`, no action pin moved (6 of 6 read
back), no `${{ }}` inside a `run:` body:

- **`Wait until this attempt's github-pages artifact is listed`** (after
  the upload, before the deploy; the upload gains `id: upload`): polls
  `GET …/actions/runs/${GITHUB_RUN_ID}/artifacts` through `gh` until the
  run's `github-pages` ids are exactly `${{ steps.upload.outputs.artifact_id
  }}` — **at most five minutes: 61 polls five seconds apart** (the brief's
  60 × 5 s arithmetic) — then one interval more, because the deploy lists
  through the artifact service's own API and this wait through the REST
  API (two read paths over one store). A failed poll is a miss, never an
  abort; a listing that never comes fails the step with `::error::` naming
  the ids seen and the remedy. Waiting for THIS attempt's id alone (not
  "at least one") also waits out a stale artifact whose deletion has not
  propagated, and never lets the deploy take the stale one.
- The comment above it states the measured record (one fetch, no retry;
  the five runs; the same gap in the ten successes; the bursts; the ±60 s
  uploads beside five successes) and names load as the suspected cause.

### 2. `.github/workflows/docs.yml` — the re-run (item 2) and the permission

- **`Delete this run's stale github-pages artifact (a re-run's)`** (before
  the upload): lists the run's `github-pages` artifacts and DELETEs each by
  id through `gh api --method DELETE`, `GH_TOKEN: ${{ github.token }}`. A
  first attempt lists none and deletes nothing; a failed call fails the
  step under the runner's `bash -e` (an assignment's status is the call's)
  — never a silent skip, since a skipped cleanup only moves the failure to
  the deploy's "Multiple artifacts".
- **The permission ruling: `actions: write`** is added to the `docs` job
  with its reason in the comment above it — the DELETE needs it (REST:
  write), the listing needs only its read, and `pages: write` does not
  carry either (the quotes above). The workflow's default stays
  `contents: read`; the job's block names every scope it holds.

### 3. `DEVELOPMENT.md` (item 3)

One paragraph after the `main`-push docs deploy paragraph: the reason for
the wait (the action fetches once; the listing lags; five of the first
fifteen runs), and the re-run note — a failed deploy is fixed by re-running
the failed job; a fresh dispatch is no longer needed.

### 4. The spec (item 4)

ONE `MODIFIED` delta, `ci-release` :: `Tag-triggered release automation`
— the letter the docs deploy lives in. It states no retry or re-run
behaviour, so the requirement is carried WHOLE and two pure insertions are
declared through the rooted assembler (`docs-retries-logs/build-deltas.py`,
the docs-deploy lane's copy re-rooted at `163d03b6`; not committed): the
law after the docs paragraph (the wait; the re-run's one artifact), and ONE
scenario at the end ("A failed deploy is fixed by re-running the job").
Previous letter 555 words → delta 726; declared spans 2, replaced 0, lost
0; `--check --root` rc 0. The root spec is not this change's to edit.

## The proof (what can be proved locally) and the pins

A workflow has no unit pin in this repository — its pins are the file's
bytes and, here, the two `run:` bodies executed as the runner would:

| Proof | Result |
| --- | --- |
| the two `run:` bodies, read from the PARSED workflow and run under `bash -e` against a `--jq`-aware stub `gh` and a stub `sleep` (`20-steps-harness.py`) | 12 of 12 (`21-steps-harness.log`): cleanup — a first attempt deletes nothing; a re-run deletes the stale id; other names are skipped and every `github-pages` id goes in order; a failed listing fails the step; a failed DELETE fails the step. Wait — listed at once: 1 poll + the one grace interval; a lag of two polls: 3 polls, 3 sleeps; a failed poll (502) is a miss; the stale id beside the new one waits until it is gone; ANOTHER id alone keeps waiting; never listed: 61 polls, 60 sleeps, rc 1, the `::error::` with the ids and the remedy; an empty `artifact_id` is refused before any poll |
| the two listing expressions against the REAL API, GET only (`22-real-gh-listings.log`) | the re-run's run yields both ids (`17125041901`, `17119708070`; the wait's shape `17125041901 17119708070`), a lone run one, no match the empty string |
| the workflow parses; every step, pin, permission read back (`30-check-workflow.sh`, `31-check-workflow.log`) | 10 steps; pins unchanged 6 of 6; job permissions `contents, pages, id-token, actions: write`; no template expression inside a `run:` body; `deploy-pages` carries no `with` |
| the repository's workflow gate: `zizmor --pedantic --min-severity medium` (1.32.0, the pin of `just _sec-zizmor`) on the file and on `.github/` | No findings on either (`31-check-workflow.log`); the whole-tree run's "50 ignored" is the base commit's own count (`32-zizmor-baseline.log`) |
| the delta through the rooted assembler | `--check --root` rc 0; 555 → 726 words, 0 replaced, 0 lost (`41-deltas-check.log`); the diff against the root's requirement: 0 deletions, the 16 added lines of the two spans (`42-delta-vs-root.diff`) |
| `openspec validate harden-docs-deploy-retries --strict`; the vocabulary gate; `./devtool typos`; `./devtool lint` once at the end | the `tasks.md` gates, their logs named there |

## What the brief was silent on, and this lane's decision (for the review)

- **Item 1's mechanism**: the brief's example (`error_count: 60`) does not
  reach the fetch (the code and all sixteen logs say so); the item's
  stated goal — a fetch window of at least five minutes — is built as the
  pre-deploy wait instead. Same class (workflow config), same size as the
  item-2 step it sits beside; flagged here first so the master can rule.
- **"Exactly this attempt's id" rather than "at least one"**: the upload's
  `artifact_id` output makes the wait immune to the stale/new race (the
  stale artifact listed alone while the new one is not yet would otherwise
  pass "at least one" and deploy the stale build).
- **One grace interval after the listing**: the deploy and this wait read
  the run's artifacts through two APIs; the interval costs five seconds on
  a three-to-four-minute job and covers a slower second path.
- **The cleanup fails closed**: a cleanup that cannot list has not cleaned
  up; a silent no-op would only move the failure to the deploy.
- **The comment and the docs say "suspected", not "measured"**: the brief's
  correlation did not survive the jobs-API read (`12-contention.log`).

## Returned to the queue (named, never dropped)

- **The listing lag's actual duration is unmeasured**: the five-minute
  bound is the brief's, not a measurement. If a deploy ever exhausts it,
  the `::error::` line carries the polls and the ids — the first data point
  for a re-sizing.
- **A re-run begun before the failed attempt's artifact is listed** cannot
  delete what is not listed; the wait then holds the deploy until the
  listing shows this attempt's id alone, or fails with both ids named.
  Human-paced re-runs make this remote; it is recorded, not solved.
