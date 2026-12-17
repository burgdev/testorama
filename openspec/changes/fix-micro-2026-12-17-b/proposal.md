# Proposal: fix-micro-2026-12-17-b

<change type="fix_micro" scope="security">The micro of Dec 17, b: the nightly scan's reach and trigger — the `security.yml` nightly builds and scans the three shipped images (one matrix leg per Dockerfile, the build and the scan written once), the workflow gains a `workflow_dispatch` of a tier so the nightly can be forced after a landing, Dependabot gains the `/docker` entry for the UI base, and DEVELOPMENT.md says both</change>

## Why

THE OWNER'S RULING A13 (2026-12-03): a daily micro-change (`fix-micro-<date>`,
one spec-as-list, no design, one lane that also implements, one review, one
landing) for the comment, doc, citation and config fixes of the day. A16: like
items batch into one change, a section per item. A4: this spec states what
each pin holds and which mutant reds; the mechanics are the implementer's.

THE SOURCES, read first by this lane:

- The image change's code review record,
  `_work/briefs/code-review-fix-image-hardening-2026-12-16.prereview-glm54.md`:
  its queue notes Q2 ("`.github/dependabot.yml`: add a docker entry
  `directory: "/docker"` so the UI base is watched at all") and Q4 ("The
  nightly scans `Dockerfile` alone: both nginx bases carry CRITICALs that
  never reach code scanning"); its §8 ("`.github/dependabot.yml` has one
  docker entry, `directory: "/"` (it does not watch `docker/Dockerfile.ui`)").
- The Opus confirmation of the Dec 16 train,
  `_work/briefs/train-confirmation-1216b-opus.md`, risks 5 and 7: "It still
  builds `Dockerfile` alone, so the UI base's 120 advisories and the srv image
  never reach code scanning. The eight alerts close only when the nightly next
  reads the edge image"; "Dependabot does not watch `docker/`, so the UI base
  is re-pinned by hand."
- The master's dispatch (Dec 17): the facts — GitHub did not run today's
  scheduled run at all (dropped or delayed) and the workflow has no
  `workflow_dispatch`, so the eight open image alerts (four Debian advisories
  on the old base and four image-file findings, all fixed on `main`) have no
  way to be re-read; the four items; the gates.

The change is built on `bbea1446` (`main` at the dispatch), in a private
clone; the worktree is read-only.

## The items (spec-as-list — a section per item, with its source)

### 1. The nightly's reach: the three images (`.github/workflows/security.yml`, the `trivy` job)

**Source**: Q4 and Opus's risk 5 (above).

**The job as it stands** (read, not assumed): the nightly tier is the `trivy`
job, gated `github.event_name == 'schedule' && github.event.schedule ==
'23 3 * * *'`; it builds ONE image with a plain `docker build -t
testorama:scan .` on an ephemeral `ubuntu-latest` runner — under no slot
(`scripts/compile-slot.sh` is the justfile's, called from no workflow; CI
keeps the slot on for the recipes it runs, and a docker build takes none)
and with no cache (no buildx, no `cache-from`; the base pulls and the two
in-image builds are cold every night); it scans that image (Trivy, HIGH and
CRITICAL, `ignore-unfixed: true`, `exit-code: '0'` — report-only by the
add-security-gates design: "CodeQL, Trivy, ZAP and Scorecard report only"),
scans the configs (the Dockerfiles and the compose examples; that scan reads
files, not images), and uploads two SARIF files under the categories
`trivy-image` and `trivy-config`.

**What changes**: the job becomes a matrix of three legs — `server`
(`Dockerfile`, `testorama:scan`), `srv` (`Dockerfile.srv`,
`testorama-srv:scan`), `ui` (`docker/Dockerfile.ui`, `testorama-ui:scan`) —
with `fail-fast: false`, so one image's build failure neither hides nor
cancels the others. The build, the image scan and the image SARIF upload are
written ONCE, parametrised by the leg (`matrix.file`, `matrix.image`,
`matrix.category`; the two shell values through `env`, never interpolated
into `run:`). The config scan and its upload ride the server leg (as today:
after the build, in the same job).

**The build path per image**: one `docker build -f "$DOCKERFILE" -t "$IMAGE"
.` per leg — the smallest true path, the one `docker.yml` and `release.yml`
take per image reduced to one platform: the same file, the same root
context (`.`), the runner's own platform (`$BUILDPLATFORM` = `TARGETARCH`,
the fallback `${TARGETARCH:-amd64}` of the Go stages). The UI image needs no
host web build: all three Dockerfiles build the SPA and the binary in-image
(`Dockerfile`'s `webdist`, `Dockerfile.ui`'s `build`, `Dockerfile.srv`'s
`build` stage), which is why `docker.yml` builds `docker/Dockerfile.ui` with
`context: .` and no `just web build` step; BuildKit reads
`docker/Dockerfile.ui.dockerignore` for that file by its own rule. What the
nightly does NOT take over from those two workflows: the multi-arch matrix
and the registry push (a scan needs one platform and a local image).

**The threshold as it reads today**, kept word for word: `severity:
HIGH,CRITICAL`, `ignore-unfixed: true`, `exit-code: '0'`. The job stays
report-only (the finding's "red" is the Code scanning alert; the design's
ruling of 2026-11-11 stands).

**The categories**: one per image — the server image keeps `trivy-image`
(the category its eight open alerts were filed under: code scanning closes a
fixed alert only when the next analysis of ITS category no longer carries
it; a renamed category would leave the eight open for ever and file the
findings twice), the two new ones are `trivy-image-srv` and `trivy-image-ui`;
`trivy-config` is unchanged.

### 2. The trigger: `workflow_dispatch` of a tier (`.github/workflows/security.yml`)

**Source**: the dispatch's fact — "GitHub did not run today's scheduled run at
all (dropped or delayed) and the workflow has no `workflow_dispatch`, so
eight image alerts stay open with no way to force the scan"; Opus's risk 5
("Watch the next nightly" — the watch needs a way to run it).

**What changes**: `on.workflow_dispatch` with one `choice` input, `tier`
(`nightly` | `weekly`, default `nightly`, required) — the smallest true form,
since the workflow already separates its tiers cleanly by their `if`s: the
nightly jobs (`trivy`, and the `fuzz`/`zap` stubs behind their repo
variables) also run on a dispatch naming `nightly`; the weekly jobs
(`codeql`, `scorecard`) on one naming `weekly`; the PR/push tier (`gates`:
`just security`) is NOT dispatchable — it rides every push and PR already,
and a forced scan has no use for a second full gate run. So
`gh workflow run security.yml` is the nightly, forced on a ref after a
landing, and `-f tier=weekly` the weekly. The two `fuzz`/`zap` stubs gain
the nightly clause too, so "the nightly tier" stays whole when they are
enabled.

**The concurrency carve-out**: the group stays `security-${{ github.ref }}`
and `cancel-in-progress` becomes `${{ github.event_name != 'workflow_dispatch'
}}` (the ci.yaml idiom). A dispatch is run precisely after a landing, when
the landing's push run (the gates and CodeQL) may still be in flight on
`main`; with `true` it would cancel that run — and a `nightly` dispatch does
not re-run CodeQL. A dispatch queues behind the run in flight instead;
pushes, PRs and schedules cancel as before.

### 3. Dependabot: the `/docker` entry (`.github/dependabot.yml`)

**Source**: Q2 and Opus's risk 7 (above).

**What changes**: a second `docker` entry, `directory: "/docker"`, after the
root one, with the same rules: `interval: weekly`, the 2-day cooldown (the
owner's ruling, the zizmor ignore carried), one group over `version-updates`
with `patterns: ['*']`, `prefix: docker`. Its group is NAMED `docker-ui`
(a name per entry, never a collision with `docker`). It carries the root
entry's `node` major hold too: the UI build stage gets pnpm through
`corepack enable` as well (`docker/Dockerfile.ui`), the reason the root
entry names (PR #2, the Node 26 image without Corepack). The nginx base is
left to Dependabot's tag bumps and to DEVELOPMENT.md's re-pin procedure.

**Why the entry reaches the file**: Dependabot's docker file fetcher takes
every file of the directory whose NAME matches `/dockerfile|containerfile/i`
(`dependabot-core`, `docker/lib/dependabot/docker/file_fetcher.rb`), not
recursively — so `/` lists `Dockerfile` and `Dockerfile.srv` and never
`docker/Dockerfile.ui`, and `/docker` lists `Dockerfile.ui` (and
`Dockerfile.ui.dockerignore`, which matches the same regex and yields no
dependency: the parser reads `FROM` lines only).

### 4. The docs (`DEVELOPMENT.md`; `SECURITY.md` read, untouched)

**Source**: the brief's item 4.

**What changes**: a nightly paragraph after the gates list (the sentence
"nightly Trivy" kept) saying what the nightly scans — the three images by
their Dockerfiles, one category per image, HIGH and CRITICAL that have a
fix, report-only — and how to force it: `gh workflow run security.yml`
(`-f tier=weekly`), a dispatch queuing behind a run in flight. And the
BUILD:docker paragraph's line "Dependabot's docker ecosystem watches `/`
alone (the two server Dockerfiles); the UI base is re-pinned by hand" —
false the moment item 3 lands — becomes the two directories and the rule
that every re-pin, Dependabot's or by hand, takes the procedure's step 3.

**`SECURITY.md`**: read in full. Its Scope is the REPORTING scope ("In scope:
anything shipped by this repository … Out of scope for now: the vendored
Allure viewer bundles"); it states no scan's scope and is not this change's.

## Spec deltas (the ruling)

ONE delta, `security` :: `CI security workflow and cadence`, through the
rooted assembler (`micro-1217b-logs/build-deltas.py`, not committed; the
docs-deploy lane's copy re-rooted, with the image-hardening lane's exit rule
— `1 if (lost or status)` — because this letter MODIFIES a clause: a declared
replaced word is the edit, a lost word is the defect). The previous letter is
cut from the root's own history (`bbea1446:openspec/specs/security/spec.md`,
390 words); two declared spans, each asserted to occur once:

- the nightly bullet's clause: "Trivy image scan of the Dockerfile build,"
  becomes "Trivy image scans of the three shipped image builds
  (`Dockerfile`, `Dockerfile.srv`, `docker/Dockerfile.ui`)," — the three
  replaced words are declared, inside the span;
- after the weekly bullet, one insertion of three sentences, one law each:
  each scheduled tier SHALL also run on a manual dispatch naming it, on the
  ref given; a dispatch SHALL queue behind a run in flight on that ref
  instead of cancelling it; the PR/push tier SHALL NOT be dispatchable (the
  ci-release precedent: "A manual dispatch SHALL re-deploy the ref it is
  given").

The gate line reads `declared spans 2, replaced words 3 (declared), lost
words 0`, rc 0. The root spec is not this change's to edit; the delta is
re-derived into it at the archive. The requirement's scenarios are carried
whole — including "Nightly finding" ("THEN the job fails"), which contradicts
the design's report-only ruling and the workflow's `exit-code: '0'`: a
pre-existing mismatch, returned to the queue below, not this change's letter.

No other letter changes: item 3 is covered by the Automated dependency
updates requirement's "docker" word; items 1's mechanics (the matrix, the
categories, the build path) and 3's rules are the implementer's (A4).

## The pins and the mutants (config: a rules check over the parsed files, each mutant red, then restored)

The pins live in `micro-1217b-logs/rules-check.py` (not committed): the two
files parsed (PyYAML, the `on` key read under YAML 1.1's boolean), the
workflow's shape asserted (the dispatch input; `gates` not dispatchable; the
`trivy` matrix's three legs with their file, image and category; the server
leg's category `trivy-image`; the build step's command; the scan's severity,
exit code and `ignore-unfixed`; the config steps on the server leg; the
nightly clause on the dispatch; the weekly jobs' clause; the concurrency
expression), and the Dependabot file's rules asserted (two docker entries,
`/` and `/docker`, the same interval, cooldown, grouping rules and prefix;
the `node` major hold in both).

| Pin | Red by |
| --- | --- |
| three legs | the `srv` leg deleted |
| the server leg's category | `trivy-image` renamed `trivy-image-server` |
| the threshold as it reads | `exit-code: '0'` → `'1'` |
| the build path | the build step's `-f "$DOCKERFILE"` dropped |
| the dispatch input | `default: nightly` → `weekly` |
| the gates not dispatchable | `gates.if` back to `!= 'schedule'` |
| the weekly clause | the `scorecard` `if` back to the schedule alone |
| the concurrency carve-out | `cancel-in-progress` back to `true` |
| two Dependabot entries | the `/docker` entry deleted |
| the `node` hold on the UI entry | the `ignore` block deleted from it |

## What the brief was silent on, and this lane's decision (for the review)

- **The job's redness.** The brief reads "the job red on any HIGH or
  CRITICAL as today's threshold reads"; today's threshold reads `severity:
  HIGH,CRITICAL`, `ignore-unfixed: true`, `exit-code: '0'`, and the
  add-security-gates design rules "CodeQL, Trivy, ZAP and Scorecard report
  only" (`design.md`, Risks; `tasks.md` 10: "report-only exit-code 0"). The
  letter "the job fails" in the spec's "Nightly finding" scenario is the
  stale one. Kept report-only (no behaviour change beyond the reach); the
  scenario is returned to the queue as a VERBATIM-TRIVIAL fold.
- **The trigger's form.** The `tier` choice over a bare dispatch: a bare one
  would run the PR/push gates (`just security`: the toolchain and every
  scanner installed, ~15 min) to force a scan, and still miss the nightly
  unless its `if` were loosened; the tiers are separated cleanly by their
  `if`s, which is the brief's own condition for the choice.
- **The concurrency carve-out** (item 2): one expression, the ci.yaml idiom;
  without it the trigger cancels the very run it follows.
- **The `fuzz`/`zap` stubs** gain the nightly clause: two lines each, so
  `tier=nightly` is the whole nightly tier the day their variables are set.
- **The `/docker` entry's `node` hold**: the brief names the schedule and
  the grouping; the hold's reason holds for the UI build stage verbatim, and
  a Node 26 PR would fail the same way PR #2 did.
- **DEVELOPMENT.md's BUILD:docker line** (the Dependabot reach): the brief
  names the nightly paragraph; that line becomes false with item 3 and is
  corrected in the same file.
- **The delta's second span** (the dispatch): the brief names the nightly's
  letter; the ci-release precedent states a dispatch as a letter, and A4
  wants the behaviour stated. Three sentences, one law each.
- **The config scan rides the server leg**, as today (after the build, in
  the same job): the smallest true form; a failed server build skips it, as
  it does today.
- **No `timeout-minutes` on the job**: the ci-release letter binds "every
  CI multi-arch docker build job"; the nightly's single-arch build is
  outside that class and was outside the brief — a queue note.

## Returned to the queue (named, never dropped)

- **The "Nightly finding" scenario's stale clause** (security spec): "THEN
  the job fails" against the design's report-only ruling and the workflow's
  `exit-code: '0'` — a VERBATIM-TRIVIAL fold for the master: "THEN the
  finding appears in the repo's code scanning alerts, the job stays green
  (report-only), and PR jobs are unaffected".
- **A `timeout-minutes` for the `trivy` job**: three parallel build legs
  under the 360-minute default; the ci-release letter's class (multi-arch
  build jobs) does not cover it — the master's call whether to widen that
  letter.
- **Dependabot's digest-only refresh of a versioned tag** is behind a
  Dependabot experiment flag (`docker_digest_only_update_suppression`,
  `docker/lib/dependabot/docker/update_checker.rb`): whether the nginx pin's
  digest moves by a Dependabot PR or only by the hand procedure is not
  this lane's to promise; DEVELOPMENT.md keeps the hand procedure as the
  certain road.
- **The nightly's dropped schedule run of Dec 17**: GitHub's own cadence;
  the dispatch is the remedy this change ships, the watch is the owner's.
