# Proposal: fix-micro-2026-12-22-release-pins

<change type="fix_micro" scope="docs, examples, README, DEVELOPMENT.md, lane-master skill">A
docs micro of TWO items (A13's form: one spec-as-list, one lane that also
implements, one GLM review, one landing). Item 1, THE PINS: `v0.1.0-alpha.5`
is published (Dec 22, 03:52 CET) and the docs and the examples still pin
`v0.1.0-alpha.4` everywhere a reader installs, pulls or downloads — the lane
re-pins every pin a reader acts on to `v0.1.0-alpha.5`, the upgrade page's
illustration moving FROM alpha.4 TO alpha.5, and leaves every history mention
untouched and named. Item 2, THE RELEASE STEP: the alpha.5 cut's first release
run FAILED at the Helm chart's release guard — `Chart.yaml`'s `appVersion` is
bumped BY HAND in the commit ahead of the cut, a step the master missed
because the handbook's "Cutting a release" never says it and the lane-master
skill has no release checklist; the handbook gains the step in its place in
the order and the skill gains a short release checklist section carrying the
same line. Prose only: no recipe, no workflow, no lane law changes. Nineteen
changed lines in twelve files (twenty tagged mentions: the pull line carries
two), two tokens the tagged grep does not see (the Job's name, the "from"),
two prose additions of one hunk each; no pixel moves beyond the version string
a reader copies; no Go; zero `web/src`.

## Why

THE OWNER'S RULING A13 (2026-12-03): a daily micro-change
(`fix-micro-<date>`, one spec-as-list, no design, one lane that also
implements, one review, one landing) for the comment, doc, citation and
config fixes of the day. A4: this spec states what each file must name and
which grep holds it; the mechanics are the implementer's.

THE FACTS, read from the master's brief and the tree: `main` at the dispatch
is `4b6cd40d`; the release `v0.1.0-alpha.5` is published (its images
`ghcr.io/burgdev/testorama:v0.1.0-alpha.5` and
`ghcr.io/burgdev/testorama-client:v0.1.0-alpha.5`); the cut's first release
run failed at the release workflow's `Guard — the chart's appVersion names
the tag` step (the chart still named alpha.3: the Helm change landed after
alpha.4's cut and the step was in no checklist the master read); the cure
commit `27ff2bfd` bumped the chart by hand and the tag moved to it. The
handbook's "What CI publishes" table names the guard in its `tag-guard` row,
but "Cutting a release" — the section a cut is read from — does not; the
lane-master skill carries no release checklist at all.

THE MASTER'S BRIEF (Dec 22), the two items in substance: (1) every
`v0.1.0-alpha.4` under `README.md`, `docs-site/docs/**` and `examples/**`
names `v0.1.0-alpha.5`; on the upgrade page the example moves FROM alpha.4
TO alpha.5, "from" and "to" staying two existing tags, honestly worded, the
"from" illustration keeping alpha.4 where the page shows the move; (2)
`DEVELOPMENT.md`'s "Cutting a release" gains the step in its place in the
order (the chart's `appVersion` names the tag, by hand, in the commit ahead
of the cut: the release guard refuses the tag otherwise, before any other
job spends a minute), and `.agents/skills/lane-master/SKILL.md` gains a short
release checklist section carrying the same line.

THE FORM: the two archived re-pins (`2026-12-19-…-release-pins`,
`2026-12-21-…-release-pins`), followed line for line in method — the same
greps, the same pins' shape, the migrate Job's name moved with its image,
the mutants in scratch copies, the deltas under the nearest capabilities.

## Item 1 — the pins

### The reading (the classification, by grep)

`git grep -n 'v0\.1\.0-alpha\.4' -- README.md docs-site/docs examples` at
`4b6cd40d` answers NINETEEN lines in twelve files — twenty tagged mentions,
the upgrade pull line carrying two (the `docker pull` and its `docker build
-t`). The same grep for `v0\.1\.0-alpha\.5` answers nothing. Two tokens the
tagged grep does not see move with their lines: the upgrade page's migrate
Job's name (`testorama-migrate-v0-1-0-alpha-4`, Kubernetes' name-safe form
of the tag, bound by its comment to "same version as the rollout") and the
pull line's illustrated "from" (`v0.1.0-alpha.3` becomes `v0.1.0-alpha.4`).
The brief says "twenty or the honest count": the honest count is nineteen
lines, twenty mentions.

### (a) Pins a reader acts on — re-pinned to `v0.1.0-alpha.5` (nineteen lines, twelve files)

| File | What a reader acts on (the line, named by its text) |
| --- | --- |
| `README.md` | the Docker quick start's `docker run` line's image (… `ghcr.io/burgdev/testorama:… serve`) |
| `docs-site/docs/quick-start.md` | the same command on the quick-start page |
| `docs-site/docs/self-hosting/install.md` | the same command on the install page |
| `docs-site/docs/self-hosting/kubernetes.md` | the Deployment's `image:` (container `testorama`) |
| `docs-site/docs/self-hosting/kubernetes.md` | the Helm section's checkout (`git clone --depth 1 --branch …`) |
| `docs-site/docs/self-hosting/kubernetes.md` | the Helm section's image-tag override (`--set image.tag=…`) |
| `docs-site/docs/self-hosting/serverless.md` | the `# or:` prebuilt line (`ghcr.io/burgdev/testorama-srv:…`) |
| `docs-site/docs/self-hosting/upgrade.md` | the pull line's "to", twice (the `docker pull` and its `docker build -t testorama:…`) |
| `docs-site/docs/self-hosting/upgrade.md` | the run line (… `serve   # same flags as before`) |
| `docs-site/docs/self-hosting/upgrade.md` | the migrate Job's `image:` (… `# same version as the rollout`) |
| `docs-site/docs/send-results/ci.md` | the CI page's "today" value behind every recipe's `TESTORAMA_TAG` |
| `docs-site/docs/send-results/cli.md` | the CLI page's "Download by tag (today …)" |
| `examples/ci/Jenkinsfile` | `TESTORAMA_TAG = '…'   // the tag the client is downloaded from: pin it` |
| `examples/ci/github-actions.yml` | `TESTORAMA_TAG: …` in `env` (read by `gh release download "$TESTORAMA_TAG"`) |
| `examples/ci/github-actions.yml` | the composite action's ref (`uses: burgdev/testorama/.github/actions/upload@…`) |
| `examples/ci/gitlab-ci.yml` | the upload job's `TESTORAMA_TAG` (the uploader's fetch URL) |
| `examples/ci/gitlab-ci.yml` | the run job's `TESTORAMA_TAG` (the client archive's URL) |
| `examples/ci/gitlab-ci.yml` | the client image (`name: ghcr.io/burgdev/testorama-client:…`) |
| `examples/config/volume-watch/docker-compose.yml` | the compose `image:` (the volume page embeds the file through the snippet seam) |

Plus the two tokens the tagged grep does not see: the illustrated "from"
(`from v0.1.0-alpha.3` becomes `from v0.1.0-alpha.4`, the pull line's
comment) and the migrate Job's name (`testorama-migrate-v0-1-0-alpha-5`),
each moved with its line. Twenty-two token moves, nineteen changed lines,
twelve files. Every recipe names the tag by a variable where a variable can
stand; the client image and the action's ref are literals (a job image and a
`uses:` ref take no variable), so the re-pin touches exactly the lines above
and nothing downstream of a variable.

### (b) History — untouched, named

In the zones:

- `docs-site/docs/self-hosting/upgrade.md`, the UI image's port note ("from
  `v0.1.0-alpha.1` or earlier"): true for a reader coming from alpha.1
  whatever the "to" is (the earlier re-pins' ruling, carried).
- `docs-site/docs/self-hosting/upgrade.md`, the pull line's illustrated
  "from" after this change (`from v0.1.0-alpha.4`): the ONE line the alpha.4
  grep keeps answering — the page shows a move between two tags that exist,
  and alpha.4 is the tag the reader moves from.
- `DEVELOPMENT.md`, its three alpha.3 history mentions (the mint-answer
  deprecation's "since" line and the two bare prose mentions): records,
  outside the pin zone, untouched (P2b of the earlier re-pins, carried as a
  read).

Outside the zones (flagged, not edited — every one history or already
current): `CHANGELOG.md` (the released sections); `openspec/FOLLOWUPS.md`
and the archived change folders (records); `deploy/helm/testorama/Chart.yaml`
(`appVersion: "v0.1.0-alpha.5"` already, the cure commit);
`.github/workflows/release.yml`'s guard comment (names no tag); the standing
`openspec/specs/docs/spec.md` (the delta's subject, moved by item 1's delta,
never by hand).

## Item 2 — the release step

**What changes**: `DEVELOPMENT.md`'s "Cutting a release" section gains, after
its one paragraph, an ordered list of the cut — the chart, the cut, the push
— with the chart's step FIRST: `deploy/helm/testorama/Chart.yaml`'s
`appVersion` names the tag about to be cut, bumped by hand in the commit
ahead of the cut; the release recipe writes nothing under `deploy/helm/`;
the release workflow's `tag-guard` refuses a tag the chart does not name,
before any other job spends a minute (the alpha.5 cut's first run failed
there). `.agents/skills/lane-master/SKILL.md` gains a "## The release
checklist" section after its pipeline section: the same line (the chart
names the tag: `Chart.yaml`'s `appVersion` is the tag about to be cut,
bumped BY HAND in the commit ahead of the cut), then the cut (`just
release cut`), the push and the release run watched from its first gate,
pointing at the handbook's section for the order. Each is ONE hunk of
additions; no existing line moves.

**What stays**: every word of both files but the additions — the remote-half
table's `tag-guard` row as it is (it already carries the step in its place
among the jobs); the lane laws (A1–A19) verbatim; no recipe (`justfile`), no
workflow, no script and no chart file changes: the step the prose names is
the one the Helm change already built.

## The zone (the implementation's files)

| File | What moves |
| --- | --- |
| `README.md` | the quick start's image line |
| `docs-site/docs/quick-start.md` | its Docker command's image line |
| `docs-site/docs/self-hosting/install.md` | its Docker command's image line |
| `docs-site/docs/self-hosting/serverless.md` | its `# or:` line (`testorama-srv`) |
| `docs-site/docs/self-hosting/kubernetes.md` | the Deployment's `image:`, the Helm section's checkout line and its `--set image.tag` override |
| `docs-site/docs/self-hosting/upgrade.md` | the pull line ("to" twice, the illustrated "from"), the run line, the migrate Job's name and `image:` |
| `docs-site/docs/send-results/ci.md` | the "today" value |
| `docs-site/docs/send-results/cli.md` | the "today" value |
| `examples/ci/Jenkinsfile` | `TESTORAMA_TAG` |
| `examples/ci/github-actions.yml` | `TESTORAMA_TAG` and the action's ref |
| `examples/ci/gitlab-ci.yml` | two `TESTORAMA_TAG` lines and the client image |
| `examples/config/volume-watch/docker-compose.yml` | the `image:` |
| `DEVELOPMENT.md` | "Cutting a release": one hunk of additions (the order) |
| `.agents/skills/lane-master/SKILL.md` | one hunk of additions (the release checklist) |

Fourteen tracked files, twenty-two token moves and two added blocks; the
change folder beside them (proposal, tasks, two deltas). Zero `web/src`,
zero Go, zero migrations, zero config, zero `openspec/specs/`: an empty diff
under `web/src` is the A18 proof; the docs pages' version string is what a
reader sees, so the cheap-form pair of the upgrade page (the page richest in
moves: four tagged tokens, the Job's name, the "from") is shot by the
recipe the earlier re-pins used — before at `4b6cd40d` in a scratch
worktree, after at the working tree — for the master's reading of A18.

## The pins and the mutants (the brief's P1–P3, M1–M3; `release-pins.sh` under the lane's logs, `ROOT=` reads a scratch copy)

- **P1** the brief's greps: `git grep -n 'v0\.1\.0-alpha\.4' -- README.md
  docs-site/docs examples` answers NOTHING but the upgrade page's "from"
  illustration — exactly one line, the pull line, carrying `illustrated:
  from v0.1.0-alpha.4` (P1b); the same grep for `alpha\.5` answers EVERY
  pinned line — exactly the nineteen lines above, twenty mentions (P1a the
  line-exact list, P1c the counts). RED at the baseline (the alpha.5 grep
  answers nothing; the alpha.4 grep answers nineteen lines), GREEN after.
- **P2** `DEVELOPMENT.md` under "Cutting a release" (its heading to the next
  `## ` heading) and the skill's "## The release checklist" section both
  match `appVersion`, `ahead of the cut` and `tag-guard` (P2a, P2b); the
  step stands BEFORE the cut in each — its first `appVersion` line precedes
  its first `just release` line (P2c, P2d: "in its place in the order").
  RED at the baseline (no `appVersion` in either section; no checklist
  section), GREEN after.
- **P3** the strict docs build (`./devtool docs build --quiet`) green, the
  tree clean after it: the generators rewrite nothing tracked.
- **P4** the upgrade page's migrate Job: its name
  (`testorama-migrate-v0-1-0-alpha-5`) and its `image:` name the same
  release; no alpha-4 name, no alpha.3 "from" (the name is invisible to the
  tagged grep).
- **P5** the diff guard: exactly the fourteen tracked files changed and the
  change folder's four untracked (P5a, P5d); every pin file differs from
  `HEAD` by its alpha token alone — the token-normalised files identical —
  with no line added or removed (P5b); the two prose files gain lines only,
  one hunk each (P5c).
- **P6** the vocabulary: no L-word in the change's files and the touched
  files (the gate itself walks tracked files; this covers the untracked
  change folder).
- **P7** no `file:line` citation in the change's files (A4: a line is cited
  by its text).
- **Mutants** (each applied by exact-text replacement to a COPY of the
  touched files under the lane's logs, never the tree; each reds its pin):
  - **M1** one pinned line set back to alpha.4 — one mutant per pin file
    (twelve: M1a–M1l) and two more for the pull line's two references (M1m
    the `docker pull`, M1n the `docker build -t`) → P1a (the line's text
    wrong), P1b, P1c — the pull line's single-reference mutants too (every
    P1 compares or counts the whole line).
  - **M2** the handbook's step removed (the copy's `DEVELOPMENT.md` restored
    to `HEAD`'s) → P2a, P2c.
  - **M3** the skill's section removed (the copy's skill restored to
    `HEAD`'s) → P2b, P2d.
  - **M4** the migrate Job's name back to `alpha-4` → P4 alone (the
    earlier re-pins' M3).
  - **M5** the illustrated "from" left at alpha.3 → every P1 and P4 (the
    kept line is compared whole by P1a and P1b, and no alpha.4 line remains
    for P1c's count).
  - **M6** the handbook's step moved AFTER the cut (the list reordered: the
    cut first) → P2c alone (the order is the pin).
  - **M7** the skill's step moved after the cut → P2d alone.

## The deltas (`specs/docs/spec.md`, `specs/ci-release/spec.md`)

**`docs` — OWED, one MODIFIED requirement carried whole** (the two earlier
re-pins' form): "Container image tags and user-facing quickstart examples
match the release workflows and binary" names alpha.4 five times in its
letter (the client-assets clause's "today" value, the ONE TAG VALUE clause's
"today" value, the quick-start scenario's example image, the recipes-pin
scenario's example archive name, the one-release scenario's THEN value) and
alpha.3 twice (the illustrated "from" and the mutant phrasing "an image line
back on"). A re-pin that left the letter standing would pin the law to a tag
the pages no longer name. Seven replacement spans: the five values to
alpha.5, the "from" and the mutant phrasing to alpha.4; the first-tag
descriptor ("`v0.1.0-alpha.3` was the first tag that carries both the
archives and the script") stays on alpha.3, true forever. No sibling deltas
are pending (`openspec/changes/` holds none).

**`ci-release` — OWED, one ADDED requirement with one scenario**: the nearest
capability by `ls openspec/specs` (its Helm requirement already binds the
chart, the recipe and the guard: "The tag SHALL be set per release by hand …
in the commit ahead of the cut"); what no standing letter says is that the
HANDBOOK and the SKILL state the step — the miss the alpha.5 cut exposed. A
delta form fits (ADDED beside the Helm requirement, its heading absent from
the standing spec), so the requirement is not carried whole: "The release
step is written where the release is cut from" — both sections SHALL name
the step (the chart's `appVersion`, by hand, in the commit ahead of the cut;
`tag-guard` refuses the tag otherwise, before any other job spends a minute),
before the cut in each, prose only; its scenario's pin is P2, its mutants
M2, M3, M6 and M7.

The assembler (`build-deltas.py` under the lane's logs, the lanes' rooted
form): the base letters cut from the root's own history at `4b6cd40d`, the
root specs untouched, each delta EQUAL to its derivation, the docs letter's
lost words zero, `--check --root` rc 0.

## Silent on the brief, decided by the lane (for the review)

1. **The count** ("twenty or the honest count"): nineteen lines in twelve
   files, twenty tagged mentions (the pull line carries two); plus the
   Job's name and the "from", twenty-two token moves. The pins scan the
   whole pin zone, so the classification is complete by evidence.
2. **The migrate Job's name** (`testorama-migrate-v0-1-0-alpha-5`): the
   brief's greps cannot see it (Kubernetes' name-safe form); its comment
   binds it to "same version as the rollout", so it moves with its image
   (the two earlier re-pins' decision, carried) and carries its own pin
   (P4) and mutant (M4).
3. **"The pages SHALL be committed ahead of that release's cut"**: true as
   standing discipline, but alpha.5's cut precedes this re-pin — the release
   landed first this once, as with alpha.3 and alpha.4. The upgrade law's
   "tags that exist" covers the pages' truth (both alpha.4 and alpha.5
   exist); the clause stays as written (it binds the pairing, not this
   lane's timing).
4. **The delta form of the release step**: ADDED under `ci-release`, beside
   the Helm requirement, rather than MODIFIED of it — the standing Helm
   letter already binds the chart, the recipe and the guard and loses no
   word; the new fact (two prose surfaces state the step) is a requirement
   of its own. The brief's fallback ("carry the nearest requirement whole
   … when no delta form fits") is not needed; named for the review.
5. **The words of the two additions**: the brief's (the chart's `appVersion`
   names the tag, by hand, in the commit ahead of the cut; the guard refuses
   the tag otherwise, before any other job spends a minute). The lane's
   own: the ORDER as a numbered list in the handbook (the chart, the cut,
   the push — the section's existing one-command/one-push sentence made
   explicit), the skill's section pointing at the handbook's for the order,
   and the why in one parenthetical each (the alpha.5 cut's first run).
6. **No recipe gains a preflight**: the ledger's line "the cut script's
   preflight gains the grep" names the master's own script, outside the
   repository; the brief says prose only, and the justfile, the workflows
   and the scripts are untouched (P5a).
