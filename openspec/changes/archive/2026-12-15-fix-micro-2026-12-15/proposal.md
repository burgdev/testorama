# Proposal: fix-micro-2026-12-15

<change type="fix-micro" scope="ci, security, docs, ledger">The daily micro of 2026-12-15: three `ignore` rules with their reasons in `.github/dependabot.yml`, the one spec delta they owe, four stale action-pin comments, one doc line, and the day's three ledger beats</change>

## Why

THE OWNER'S RULING A13 (2026-12-03): a daily micro-change (`fix-micro-<date>`,
one spec-as-list, one lane, one GLM review, one landing) for the comment,
doc, citation and config fixes of the day. No design; zero `web/src`;
zero code.

THE OWNER'S WORDS (Dec 15), the ruling of this change, verbatim. Asked to
merge the open Dependabot PRs before the alpha, then shown two that could
not merge, the owner wrote:

> "Hold tag, merge the prs"

and then:

> "Do what you recommend .."

The master's recommendations the owner thereby endorsed:

1. events skipped before the outbox repair are not re-sent (no flood of
   stale notifications);
2. the same-millisecond ordering window of every id-ordered tail is
   accepted for the alpha and its cure is queued;
3. close Dependabot PRs #2 and #4.

This change is item 3's config half and the day's ledger. The facts, read
from the repository and the PRs' own records:

- PR #1 merged to `main` as `983e03c2` (Dec 14, 20:33 UTC; a merge
  commit whose tree equals the PR tip's).
- Dependabot opened #2 to #5. #3 (the actions group, nine updates) and
  #5 (33 Go modules) merged as `35f7b7a7` and `47286b8e`; #5 carried
  `regexp2` v2.14.0 and was held back by hand at v2.11.0 in `d07c90e9`.
- #2 (`docker: bump node from 24-alpine to 26-alpine`) failed the image
  build at once: Node 26 ships no Corepack, and `Dockerfile` gets pnpm
  through `corepack enable`.
- #4 (`web: bump the npm-web group in /web with 26 updates`) pulled
  seven majors at once: TypeScript 7, Vite 8, Vitest 5, Pinia 4, Vue
  Router 5, lucide 1.0, preact 11, plus a newer Allure component library.
- Both closed on Dec 15 with the reason on each.

## Spec deltas (item 2's ruling)

Only `openspec/specs/security/spec.md` states what Dependabot does
(`ci-release/spec.md` names it zero times; a grep over every main spec
finds the three places below and no other).

- **`Automated dependency updates`: no letter changes.** The sentence
  read: "`.github/dependabot.yml` SHALL open weekly, grouped update PRs
  for the gomod ecosystem (root), npm (`web/`), github-actions and
  docker. Security updates SHALL NOT wait for the weekly window." After
  this change it still holds word for word: the cadence, the four
  groups, the four ecosystems in their order and the cooldowns are
  byte-identical to the base commit (the gate below proves it), and no
  security update waits, because every rule is an `update-types` rule
  and the reference says: "`update-types` only affects *version* updates,
  not *security* updates. Security updates will always be created
  regardless of the `update-types` setting." Its scenario `Actions bump
  keeps pins` is untouched: the github-actions entry carries no ignore.
- **`Supply-chain hardening for installs`, scenario `Fresh malicious
  release`: the letter narrows.** The sentence read: "pnpm resolves the
  previous version, and Dependabot proposes the new one once it is older
  than the minimum release age." Rule (a) makes the second clause false
  for an npm major: a version update never proposes it. ONE `MODIFIED`
  delta is owed, `specs/security/spec.md`, adding one parenthetical to
  that THEN line: "(a minor or a patch: `dependabot.yml` ignores
  `version-update:semver-major` for npm, so a major is a deliberate
  change; a security update is never held back)". Assembled by the rooted
  assembler `~/.tmp-ci/micro-1215-logs/build-deltas.py` (kept in the logs
  folder, not committed) from the main spec's own bytes: `--check --root`
  exit 0, zero `CHECK FAILED`, `TOTAL lost words: 0` (187 words in, 211
  out, no run lost). No open change touches `security`.

## What Changes

THE LIST.

### Item 1: three `ignore` rules in `.github/dependabot.yml`

The file's comment style kept; every ignore carries its reason as a
comment above it; 30 lines added, none removed.

1. **(a) The `npm` ecosystem proposes only minor and patch updates.**
   As written:
   `ignore: - dependency-name: "*" / update-types: ["version-update:semver-major"]`.
   Reason in the file: the grouped update of Dec 15 (PR #4, closed)
   pulled seven majors at once (TypeScript 7, Vite 8, Vitest 5, Pinia 4,
   Vue Router 5, lucide 1.0, preact 11) plus a newer Allure component
   library; a major is a real change, taken one at a time.
2. **(b) The `docker` ecosystem ignores the major updates of the `node`
   image.** As written:
   `ignore: - dependency-name: "node" / update-types: ["version-update:semver-major"]`
   (the reference's Docker form: the full name of the repository). Reason
   in the file: Node 26 ships no Corepack and the Dockerfile gets pnpm
   through `corepack enable` (PR #2, closed: the image build failed at
   once); held until the Dockerfile installs pnpm without Corepack.
3. **(c) The `gomod` ecosystem ignores `github.com/dlclark/regexp2/v2`.**
   As written: `ignore: - dependency-name: github.com/dlclark/regexp2/v2
   / update-types: ["version-update:semver-major",
   "version-update:semver-minor", "version-update:semver-patch"]`. Reason
   in the file: the JS detector runtime names regexp2's resolved version
   in `script.EngineVersion` (`internal/script/doc.go`:
   `"goja-20261124180248.regexp2-2.11.0.rt1"`), so a new regexp2 is a new
   fingerprint generation for every stored detector fact;
   `TestEngineVersionMatchesModuleGraph` (`internal/script/engine_test.go`)
   reds on a plain bump (PR #5 carried v2.14.0; it was held back by hand
   in `d07c90e9`); a bump is a deliberate change.

**The decision on (c)'s form (the brief named a bare ignore; recorded
for the review; ACCEPTED by the master's ruling of Dec 15):** the brief's
words were "ignore
`github.com/dlclark/regexp2/v2`". A bare `dependency-name` ignore also
silences the dependency's SECURITY updates (the how-to: "you can
configure Dependabot to ignore those dependencies when it opens pull
requests for version updates and security updates"; its example, "For
Lodash, ignore all updates"). That would make the main spec's "Security
updates SHALL NOT wait for the weekly window" false for regexp2 and owe
a second delta. The three `update-types` levels give the same weekly
result (regexp2 v2 lives on the `/v2` path, so every release is a major,
a minor or a patch of it) and keep a security update flowing, where
`TestEngineVersionMatchesModuleGraph` reds by design and names the
fingerprint change. The file's comment says so. The master may fold the
bare form back in two lines if the ruling was the bare form.

### Item 2: the one owed delta

4. `openspec/changes/fix-micro-2026-12-15/specs/security/spec.md`:
   `MODIFIED Requirements` / `Supply-chain hardening for installs`, the
   parenthetical above on the `Fresh malicious release` THEN line; every
   other word from the main spec.

### Item 3: the day's ledger

5. `openspec/FOLLOWUPS.md`: three beats appended, each stamped with the
   hour written, each linking its records by name under `_work/briefs/`,
   reflowed by the master's ruling to about ten body lines (8, 10 and 12)
   with no fact dropped:
   - THE MERGE AND THE DEPENDABOT PRS (PR #1 as `983e03c2`; #3 and #5 as
     `35f7b7a7` and `47286b8e`; #2 and #4 closed with the reason);
   - TWO FLAKES AND A PRODUCT DEFECT (run `49476730541` on `47286b8e`;
     `TestNotifyRunLessUserBoundary`; the journey `report-tags-row`; the
     outbox writers' random ids; `fix-outbox-random-id-strand` in flight
     on `integrate-2026-12-15`);
   - THE OWNER'S RULINGS AND THE QUEUE (the two verbatim sentences; the
     three endorsed recommendations; the five queued changes plus the two
     the master returned to this micro's list, the pin-comment guard and
     F2; Opus's whitespace fold).

### The doc line the change makes stale (D2; accepted by the master's ruling: the same class as this micro)

6. `DEVELOPMENT.md`, Dependency policy: "Dependabot keeps everything
   fresh (weekly, grouped, 2-day cooldown)." became untrue for the three
   cases; the line now names them and points at the reasons in
   `.github/dependabot.yml`. A doc line made untrue by the config change,
   in A13's class; hard rule 5 (docs ship with the change).

### Item 4: four stale action-pin comments (F1; rides this micro by the master's ruling, A13)

PR #3 moved four SHA pins and left their trailing version comment behind:
Dependabot leaves a comment alone when text follows the version. The
spec's scenario `Actions bump keeps pins` ("THEN the PR updates both the
SHA and the trailing version comment") was false on four lines of `main`.
For each, the tag of the pinned commit was RESOLVED from the GitHub API
before the edit: `gh api repos/<owner>/<repo>/commits/<sha>` for the
commit, then `git ls-remote --tags` over the repository and the tags that
point at that commit (annotated tags read through their peeled `^{}`
line), cross-checked the other way with `gh api .../git/ref/tags/<tag>`.
Only the version in the comment changed; every other word of each line
stands. Log: `~/.tmp-ci/micro-1215-logs/f1-tag-resolution.log`,
`f1-comment-edits.log`.

7. `.github/workflows/release.yml:305`:
   `actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v4.4.0 (full history + tags: goreleaser needs them)`
   -> `# v7.0.1 (...)`. Resolved: the tags at `3d3c42e5` are `v7` and
   `v7.0.1` (the commit is "prep v7.0.1 release (#2531)", 2026-07-17);
   the full tag, as the 26 sibling lines of the same pin already read.
8. `.github/workflows/release.yml:348`: the same pin,
   `# v4.4.0 (full history + tags: goreleaser versions from the tag)`
   -> `# v7.0.1 (...)`. Resolved as item 7.
9. `.github/workflows/security.yml:271`: the same pin,
   `# v4.4.0 - - full history for scorecard provenance checks`
   -> `# v7.0.1 - - ...`. Resolved as item 7.
10. `.github/workflows/security.yml:50`:
    `astral-sh/setup-uv@36300bab3f61b84e19f32b6bd26b7897f3c7e951 # v10.3.3 - - caching intentionally NOT enabled (zizmor cache-poisoning)`
    -> `# v10.4.2 - - ...`. Resolved: the one tag at `36300bab` is
    `v10.4.2` (PR #3's own table says 10.3.3 -> 10.4.2); the reverse
    check, `v10.3.3` -> `68559e99cc807c1eb7e9238fd43a15bba460eec2`, the
    pin PR #3 replaced.

Proof: `git diff --word-diff` shows four tokens and nothing else; the two
workflow files parse (duplicate-key-refusing loader) and their parsed
documents equal the base commit's (a comment carries no data;
`parse-workflows.py`); a one-off sweep of every `uses:` pin under
`.github/workflows/` against the tags at its commit (`check-pin-comments.py`,
in the logs folder, not committed) reads 82 true, 0 stale after the edit
(78 true, 4 stale before), 15 pins with no version comment at all.

### The returned list (queued, each its own change or ruling)

- **A guard that keeps pin comments true**: every `uses:` pin's trailing
  `# vX.Y.Z` resolved against the tags at its commit, red on a stale one,
  so a Dependabot bump that skips a comment cannot land. Its first
  ruling: 15 pins carry no version comment (`docker/build-push-action` x7,
  `docker/setup-buildx-action` x1, `actions/upload-artifact` x2 bare;
  `github/codeql-action` x5 with a bundle-style comment) - is the
  comment mandatory on every pin?
- **F2, the spec-versus-config disagreement on the cooldown**: the
  security spec's `Supply-chain hardening for installs` says pnpm
  `minimumReleaseAge` "of at least 3 days"; `.github/dependabot.yml`
  (and `DEVELOPMENT.md`) say 48 hours / a 2-day cooldown, and the
  config's comment calls the 2 days a USER RULING ("48h is good",
  add-security-gates). Which one moves needs the owner's ruling; not
  touched here.

## How each rule is verified

- **YAML and shape** (`~/.tmp-ci/micro-1215-logs/validate-dependabot.py`):
  the file parses with a loader that refuses duplicate keys; the
  reference's constraints hold (`version: 2`; every entry has
  `package-ecosystem`, `directory`, `schedule.interval`; every ignore
  item's keys are a subset of `dependency-name`, `versions`,
  `update-types`; every `update-types` value is one of the three
  documented strings); with the three `ignore` keys removed the parsed
  document is IDENTICAL to the base commit's; all 77 base lines survive.
  Four mutants red and restored: a typo'd `update-types` value, a
  cooldown changed 2 to 7, the regexp2 rule as a bare name, a duplicate
  top-level key.
- **What Dependabot now proposes**, reasoned from the reference's
  process ("Check for all explicitly allowed dependencies. Then filter
  out any ignored dependencies or versions.") and modelled in the same
  script: PR #2's `node` 24-alpine to 26-alpine (major) is NOT proposed;
  PR #5's `regexp2` v2.11.0 to v2.14.0 (minor) and any patch of it are
  NOT proposed; PR #4's class (an npm major) is NOT proposed; the
  controls still are: an npm minor and patch in `npm-web`, `golang`
  1.27 to 1.28 in `docker`, another module's patch in `gomod-production`,
  an action major in `actions`, a patch one day old held by the
  cooldown. Every security update in the table is still raised; a bare
  regexp2 ignore is shown holding it back. The model is a model of the
  documented rule, not Dependabot; the weekly run after the landing is
  the live confirmation.
- **The delta**: `build-deltas.py --check --root` exit 0, zero
  `CHECK FAILED`, zero lost words.

## The Gates

- `validate-dependabot.py --root <clone> --base 47286b8e`: `RESULT: PASS`.
- `build-deltas.py --check --root`: exit 0, zero `CHECK FAILED`, zero
  lost words.
- `parse-workflows.py --base HEAD release.yml security.yml`: every file
  parses; parsed documents identical to the base (item 4).
- `check-pin-comments.py`: 0 stale after the edit.
- `openspec validate fix-micro-2026-12-15 --strict` valid.
- `bash scripts/check-vocabulary.sh` OK (after `git add`: the gate walks
  `git ls-files`).
- `bash scripts/check-org-scope.sh`: run although the change reads none
  of its inputs (migrations, sqlc queries).
- `./devtool typos` at the recorded count.
- A18: the empty diff under `web/src`; no code, no test, no migration.

## The files (eight)

`.github/dependabot.yml`; `.github/workflows/release.yml` and
`.github/workflows/security.yml` (four comment versions, item 4);
`DEVELOPMENT.md` (one doc line made untrue by the config change, the
same class as this micro); `openspec/FOLLOWUPS.md` (three beats); and
under `openspec/changes/fix-micro-2026-12-15/`: `proposal.md`, `tasks.md`,
`specs/security/spec.md`.
