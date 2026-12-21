# Proposal: fix-micro-2026-12-21-release-pins

<change type="fix_micro" scope="docs, examples, README">A docs micro of ONE
item (A13's form: one spec-as-list, one lane that also implements, one GLM
review, one landing): `v0.1.0-alpha.4` was published at 06:27 UTC on Dec 21
(the release commit `ab7529bd`, the images
`ghcr.io/burgdev/testorama:v0.1.0-alpha.4` and
`ghcr.io/burgdev/testorama-client:v0.1.0-alpha.4`), and the docs and the
examples still pin `v0.1.0-alpha.3` everywhere a reader installs, pulls or
downloads. The lane re-pins every pin a reader acts on to
`v0.1.0-alpha.4` — the server images, the client recipes' `TESTORAMA_TAG`
and the client image, the composite action's ref, the upgrade page's
illustration with its migrate Job's name and image together — and leaves
every history mention untouched and named. Eighteen tagged mentions plus
the Job's name and the illustrated "from": twenty token moves, eighteen
changed lines, twelve files — and the fix round's two more: the master
merged `main` into the branch in between (the Helm chart's change, PR
#66, written before alpha.4 existed, landed and pinned alpha.3 twice
more on the Kubernetes page), so the lane re-pins those two lines too:
twenty tagged mentions, twenty-two token moves, twenty changed lines,
twelve files (the Kubernetes page already among them). No pixel moves
beyond the version string a
reader copies; no Go; the lane decides nothing about the cut (it already
happened — the pages land behind alpha.4's cut this once, named under
"Silent on the brief").

## Why

THE OWNER'S RULING A13 (2026-12-03): a daily micro-change
(`fix-micro-<date>`, one spec-as-list, no design, one lane that also
implements, one review, one landing) for the comment, doc, citation and
config fixes of the day. A4: this spec states what each file must name and
which grep holds it; the mechanics are the implementer's.

THE FACT, read from the master's brief and the tree: the release commit
`ab7529bd` ("Release v0.1.0-alpha.4") is `main` at the dispatch; the images
are published on ghcr under the tag. The form is the alpha.3 re-pin,
archived at
`openspec/changes/archive/2026-12-19-fix-micro-2026-12-19-release-pins/`
(proposal, tasks, delta): followed line for line in method — the same
greps, the same pins' shape, the migrate Job's name moved with its image,
the mutants in scratch copies, the evidence pair.

THE MASTER'S BRIEF (Dec 21), the item, in substance: classify EVERY
mention of `v0.1.0-alpha.3` over `README.md`, `docs-site/docs`,
`examples`, `DEVELOPMENT.md` — (a) a pin a reader acts on: re-pin to
`v0.1.0-alpha.4`; (b) history: untouched and named. The upgrade page's
migrate Job image and its name move together; the CI recipes'
`TESTORAMA_TAG` and the client image; the composite action's ref
(`uses: burgdev/testorama/.github/actions/upload@v0.1.0-alpha.4`).

## The reading (the classification, by grep)

`git grep -n -I 'v0\.1\.0-alpha\.3'` over the four zones answers eighteen
lines in thirteen files (seventeen pin lines in twelve files — the pull
line carries two tokens — and `DEVELOPMENT.md`'s one history line); the
migrate Job's name
(`testorama-migrate-v0-1-0-alpha-3`) and the illustrated "from"
(`v0.1.0-alpha.2`) are invisible to that pattern and named below. The
master's brief counts "thirty-four mentions in sixteen files"; the greps
answer eighteen lines in thirteen zone files (seventeen pin lines and the
history line), and the tree's
wider mentions (the OpenAPI snapshot, the fixtures, the comments, the
records) are history by class. The discrepancy is flagged to the master in
the handoff; the classification below is complete by the greps, and the
pins' P1/P2 scan the whole pin zone, so an unlisted pin would red them.

THE FIX ROUND (the merge with `main`): the master merged `main` into the
branch at `eb9c0612` — the Helm chart's change (PR #66, written before
alpha.4 existed) landed in between and added two pin lines to the
Kubernetes page, both where a reader acts: the chart's checkout (`git
clone --depth 1 --branch v0.1.0-alpha.3`) and its image-tag override
(`--set image.tag=v0.1.0-alpha.3`). The reading gains the file's two
lines: twenty lines in thirteen files (nineteen pin lines in twelve
files — the pull line carries two tokens — and the history line),
twenty-two token moves, twenty changed lines, twelve files (the
Kubernetes page already among them). The upgrade page's "from
v0.1.0-alpha.3" (the illustration the landed change itself moved) is
history and stays, named by P2's exception.

### (a) Pins a reader acts on — re-pinned to `v0.1.0-alpha.4` (twenty tagged mentions, twelve files)

| File | What a reader acts on (the line, named by its text) |
| --- | --- |
| `README.md` | the Docker quick start's `docker run` line's image (… `ghcr.io/burgdev/testorama:… serve`) |
| `docs-site/docs/quick-start.md` | the same command on the quick-start page |
| `docs-site/docs/self-hosting/install.md` | the same command on the install page |
| `docs-site/docs/self-hosting/kubernetes.md` | the Deployment's `image:` (container `testorama`) |
| `docs-site/docs/self-hosting/kubernetes.md` | the Helm section's checkout (`git clone --depth 1 --branch …`) and its image-tag override (`--set image.tag=…`) — the fix round's two, the merge's gain |
| `docs-site/docs/self-hosting/serverless.md` | the `# or:` prebuilt line (`ghcr.io/burgdev/testorama-srv:…`) |
| `docs-site/docs/self-hosting/upgrade.md` | the pull line's "to", twice (the `docker pull` and its `docker build -t testorama:…`) |
| `docs-site/docs/self-hosting/upgrade.md` | the run line (… `serve   # same flags as before`) |
| `docs-site/docs/self-hosting/upgrade.md` | the migrate Job's `image:` (… `# same version as the rollout`) |
| `docs-site/docs/send-results/ci.md` | the CI page's "today" value behind every recipe's `TESTORAMA_TAG` ("… pinned once per recipe as `TESTORAMA_TAG` …") |
| `docs-site/docs/send-results/cli.md` | the CLI page's "Download by tag (today …)" |
| `examples/ci/Jenkinsfile` | `TESTORAMA_TAG = '…'   // the tag the client is downloaded from: pin it` |
| `examples/ci/github-actions.yml` | `TESTORAMA_TAG: …` in `env` (read by `gh release download "$TESTORAMA_TAG"`) |
| `examples/ci/github-actions.yml` | the composite action's ref (`uses: burgdev/testorama/.github/actions/upload@…   # the tag: pin it`) |
| `examples/ci/gitlab-ci.yml` | the upload job's `TESTORAMA_TAG` (the uploader's fetch URL) |
| `examples/ci/gitlab-ci.yml` | the run job's `TESTORAMA_TAG` (the client archive's URL) |
| `examples/ci/gitlab-ci.yml` | the client image (`name: ghcr.io/burgdev/testorama-client:…   # the tag: pin it`) |
| `examples/config/volume-watch/docker-compose.yml` | the compose `image:` (the volume page embeds the file through the snippet seam) |

Plus two tokens the tagged grep does not see, moved with their lines (the
form): the upgrade page's illustrated "from" (`v0.1.0-alpha.2` becomes
`v0.1.0-alpha.3`, the pull line's comment) and the migrate Job's name
(`testorama-migrate-v0-1-0-alpha-3` becomes
`testorama-migrate-v0-1-0-alpha-4`, Kubernetes' name-safe form). The
recipes name the tag by a variable everywhere a variable can stand — one
literal `TESTORAMA_TAG` per recipe (GitLab: one per job), read through
`${TESTORAMA_TAG}`; the client image and the action's ref are literals
because a job image and a `uses:` ref take no variable — so the re-pin
touches exactly the lines above and nothing downstream of a variable.

### (b) History — untouched, named

In the four zones:

- `DEVELOPMENT.md`, the mint-answer deprecation's "since" line ("deprecated
  since `v0.1.0-alpha.3` in favour of `data.token`"): true forever, and the
  removal ruling names that release.
- `DEVELOPMENT.md`, the two bare "alpha.3" prose mentions ("the alpha.3
  report asked for it"; "the announcement lives in the alpha.3 notes
  alone"): records of why things are.
- `docs-site/docs/self-hosting/upgrade.md`, the UI image's port note
  ("from `v0.1.0-alpha.1` or earlier"): the port moved at alpha.2, so the
  note is true for a reader coming from alpha.1 whatever the "to" is (the
  alpha.3 re-pin's ruling, carried).
- `docs-site/docs/self-hosting/upgrade.md`, the sentence "the commands
  show a move between two tags that exist, never the next one": true on
  this page's reference time, and doubly so now (both the "from"
  `v0.1.0-alpha.3` and the "to" `v0.1.0-alpha.4` exist at the landing).

Outside the four zones (flagged, not edited — every one history by class):
the OpenAPI snapshot's DEPRECATED-since text
(`docs-site/static/openapi-specs/2026-11-09.json`,
`api/openapi-v1.json`, `internal/server/openapi.go`); the release-process
comments (`.github/workflows/release.yml`, `.github/workflows/ci.yaml`,
`.goreleaser.yml`, `docker/Dockerfile.client`, `scripts/ci/e2e-pg-s3.sh`,
`internal/storage/s3_garage_test.go`); the verify-release fixtures and
their tests under `scripts/testdata/verify-release/` and `cmd/devtool/`;
`CHANGELOG.md`; the standing specs' own history lines
(`openspec/specs/docs/spec.md` "the alpha.3 prerelease's notes",
`openspec/specs/ci-release/spec.md` the alpha.3 report); the archived
change folders and `openspec/FOLLOWUPS.md` (records).

## The zone (the implementation's files)

| File | What moves |
| --- | --- |
| `README.md` | the quick start's image line |
| `docs-site/docs/quick-start.md` | its Docker command's image line |
| `docs-site/docs/self-hosting/install.md` | its Docker command's image line |
| `docs-site/docs/self-hosting/serverless.md` | its `# or:` line (`testorama-srv`) |
| `docs-site/docs/self-hosting/kubernetes.md` | the Deployment's `image:`, the Helm section's checkout line and its `--set image.tag` override (the fix round's two) |
| `docs-site/docs/self-hosting/upgrade.md` | the pull line ("to" twice, the illustrated "from"), the run line, the migrate Job's name and `image:` |
| `docs-site/docs/send-results/ci.md` | the "today" value |
| `docs-site/docs/send-results/cli.md` | the "today" value |
| `examples/ci/Jenkinsfile` | `TESTORAMA_TAG` |
| `examples/ci/github-actions.yml` | `TESTORAMA_TAG` and the action's ref |
| `examples/ci/gitlab-ci.yml` | two `TESTORAMA_TAG` lines and the client image |
| `examples/config/volume-watch/docker-compose.yml` | the `image:` |

Twelve files, twenty changed lines, twenty-two token moves; the change folder
beside them. `DEVELOPMENT.md` is read-only history: not in the diff (P5
guards it). Zero `web/src`, zero Go, zero migrations, zero config: an
empty diff under `web/src` is the A18 proof; the docs pages' version
string is what a reader sees, so the cheap-form pair of one changed page
is shot anyway (task 4.8).

## The item (spec-as-list — one section, with its pins)

### 1. One tag value: every pin a reader acts on names `v0.1.0-alpha.4`

**What changes**: the twenty tagged mentions' tag, `v0.1.0-alpha.3` to
`v0.1.0-alpha.4`, and nothing else on their lines — the flags, the
subcommands, the comments and the line breaks stay as they are. The fix
round's two of the twenty are the Helm chart's checkout line and its
`--set image.tag` override on the Kubernetes page (the merge's gain),
each re-pinned in its own line, its tag alone. On the
upgrade page the illustration moves from alpha.3 to alpha.4: the pull
line's "to" (both references), the run line, the migrate Job's `image:`,
the illustrated "from" (`from v0.1.0-alpha.2` becomes
`from v0.1.0-alpha.3`), and the Job's name
(`testorama-migrate-v0-1-0-alpha-4`), so the example a fleet operator
copies names one release in its Job and its image.

**What stays**: every word of every file but the alpha tokens; the four
in-zone history mentions and the out-of-zone history named under "The
reading"; the UI port note on alpha.1; the "two tags that exist" sentence;
`DEVELOPMENT.md` whole.

**Pin** (a command over the tree; rc 1 on any red; `release-pins.sh` under
the lane's logs; `ROOT=` reads a scratch copy for the mutants):

- P1a the image grep (`testorama[a-z-]*:v0\.1\.0-alpha\.4` over
  `README.md docs-site/docs examples`) answers exactly the ten lines: the
  nine server-image lines (the pull line's two references share one line)
  and the GitLab client image.
- P1b the same grep for `v0\.1\.0-alpha\.3` answers NOTHING.
- P1c the Helm chart's checkout line (`git clone --depth 1 --branch
  v0\.1\.0-alpha\.4`) answers exactly once on the Kubernetes page, its
  alpha.3 form never (the fix round's first; a `--branch` value, not an
  image reference, so it carries its own pin).
- P1d the chart's image-tag override (`--set image.tag=v0\.1\.0-alpha\.4`)
  exactly once, its alpha.3 form never (the fix round's second).
- P2 one tag value: every `v0\.1\.0-alpha\.[0-9]` in the pin zone
  (README, the six self-hosting/quick-start pages, the two send-results
  pages, `examples/ci`, the volume-watch compose) is `N=4`, except
  exactly two named lines, each seen once: the pull line's illustrated
  "from" (alpha.3) and the UI image's port note (alpha.1).
- P2b `DEVELOPMENT.md` keeps exactly its three alpha.3 history mentions
  and gains no `v0.1.0-alpha.4`.
- P4 the upgrade page's migrate Job: its name
  (`testorama-migrate-v0-1-0-alpha-4`) and its `image:` name the same
  release, alpha.4, and no alpha-3 name remains (the name is invisible to
  the image grep).
- P5 the diff guard, the fix round's shape: exactly three files changed
  since the merge with `main` (the Kubernetes page re-pinned by the fix
  round + the change folder's proposal and tasks, both extended by it;
  `DEVELOPMENT.md` and the delta absent), the page's two changed lines
  each side differing from their original by the alpha token alone; the
  change folder's lines are the spec's own prose, outside the token law
  (named).

**Mutants** (each applied by exact-text replacement to a COPY of the
touched files under the lane's logs, never the tree; each reds its pin):

- M1 a server-image line back to alpha.3 — nine mutants, one per
  server-image line but the pull line (the README, the quick-start page,
  the install page, the serverless page, the Kubernetes page, the compose
  file, the upgrade page's run line and its Job image, and the pull line's
  first reference) → P1a loses a line, P1b answers, P2 — but M1i, the pull
  line's first reference, reds at P1b ALONE: the line keeps its second
  reference and its named "from", so P1a still lists it and P2's
  line-grained filter exempts it.
- M2 the pull line's second "to" (its `docker build -t` reference; M1i
  carries the first) back to alpha.3 → P1b alone, for the same reason; both
  references back at once red at P1a and P1b (the review's R2b).
- M3 the migrate Job's name back to `alpha-3` → P4 alone.
- M4 the illustrated "from" left at alpha.2 → P2 (the named exception
  unseen).
- M5 the UI image's port note moved to alpha.4 (a wrong edit) → P2.
- M6 a client recipe back to alpha.3 (`examples/ci/Jenkinsfile`) → P2.
- M7 the composite action's ref left at alpha.3 → P2.
- M8 the CI page's "today" value left at alpha.3 → P2.
- M9a the Helm chart's checkout line back to alpha.3 (the fix round's
  first) → P1c, P2.
- M9b the chart's `--set image.tag` override back to alpha.3 (the fix
  round's second) → P1d, P2.

## The delta (`specs/docs/spec.md`)

OWED — the brief asks the lane to say whether it is. The standing
requirement "Container image tags and user-facing quickstart examples
match the release workflows and binary" names alpha.3 five times in its
letter (the client-assets clause's "today" value with the
first-tag-carries-both descriptor, the ONE TAG VALUE clause's "today"
value, the quick-start scenario's example image, the recipes-pin
scenario's example archive name, the one-release scenario's THEN value)
and names alpha.2 twice (the illustrated "from" and the mutant phrasing
"an image line back on"). A re-pin that left the letter standing would pin
the law to a tag the pages no longer name: the delta is owed. ONE MODIFIED
requirement, carried whole from today's letter (no sibling deltas are
pending — `openspec/changes/` holds none), with five spans moved: the two
"today" values to alpha.4 (the first-tag descriptor re-anchored honestly
to alpha.3, which it names), the scenario image, the archive name, the
THEN value to alpha.4; the "from" and the mutant phrasing to alpha.3; the
history line in the standing spec's earlier requirement ("the alpha.3
prerelease's notes") is not this requirement's and stays. (For the review:
the master's brief says "the alpha.3 re-pin owed none"; the archived
alpha.3 re-pin carries `specs/docs/spec.md` and its proposal explains the
delta — the premise is wrong on the facts, the operative rule — a delta
only where a standing capability's text changes — answers OWED here, and
this lane follows the rule, not the premise.)

## Silent on the brief, decided by the lane (for the review)

1. **The count** ("thirty-four mentions in sixteen files"): the brief's
   own reading grep answers eighteen lines in thirteen zone files
   (seventeen pin lines in twelve files plus the history line; + the Job's
   name and the illustrated "from" = twenty token
   moves); the wider tree's mentions are history by class and named under
   "The reading". No unexplained mention was found; the pins scan the
   whole pin zone, so the classification is complete by evidence. Flagged
   for the master.
2. **The composite action's ref** (`uses:
   burgdev/testorama/.github/actions/upload@v0.1.0-alpha.4`): the tag ref
   is not in this clone and the clone has no remote to fetch it from, so
   `git ls-tree v0.1.0-alpha.4 .github/actions/upload` cannot run as
   written; the lane ran it against the release commit `ab7529bd` (the
   brief's FACT names it the release commit the tag was cut from): the
   action's `action.yml` (blob `e50645f0`) is in that tree, and the action
   existed at alpha.3 (the alpha.3 re-pin already pinned that ref). The
   limitation is named; the ref resolves.
3. **"The pages SHALL be committed ahead of that release's cut"**: true as
   standing discipline, but alpha.4's cut precedes this re-pin — the
   release landed first this once (the master dispatched the re-pin after
   the publication). The upgrade law's "tags that exist, or are imminent"
   covers the pages' truth (alpha.4 exists); the clause stays as written
   (it binds the pairing, not this lane's timing).
4. **The first-tag descriptor**: "the first tag that carries both the
   archives and the script" was written of alpha.3; the delta re-anchors
   it to alpha.3 by name (kept true) and moves the "today" value to
   alpha.4 (which carries both as every release does — the recipes'
   comment says so).
5. **The evidence pair** (A18, the cheap form): the version string IS what
   a reader sees on the docs pages, so the lane shoots the one changed
   page richest in moves — the upgrade page (four tagged tokens + the
   Job's name + the "from") — before (at `ab7529bd`) and after (the
   working tree), by ONE recipe (`docs mobile-check --shots`, width 1280,
   light theme), the commits and the sha256s recorded in the lane's logs.
6. **The fix round's silent items** (the master's fix-round brief, the
   merge at `eb9c0612`): (a) the pin script's P1a want list moves the
   Kubernetes image line to its post-merge place — the Helm change's
   intro gained a line above the Deployment, so the image grep answers
   one line further down; the pin's form is line-exact and moves with
   it. (b) P5's diff guard changes shape: the change's own zone edits
   landed (the master's commit) and the merge moved the tip, so the
   working diff since the merge is the fix round's — the zone file plus
   the change folder's two, the token law scoped to the zone file (the
   change folder's lines are this spec's own prose). (c) The delta is
   untouched: the standing letter as modified already covers the two
   lines ("no other page, command or `image:` SHALL name an older tag"),
   so no new delta is owed. (d) The fix round's evidence pair re-shoots
   the Kubernetes page (the merge's page, named by the brief), the same
   one recipe, before at the merge commit and after at the working
   tree.
