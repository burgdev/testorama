# Proposal: fix-micro-2026-12-15-b

<change type="fix-micro" scope="ci, release">The second micro of 2026-12-15: the five git-cliff templates render only the commits the tool matched to a pull request (the first release's changelog preview rendered 3 471 entries, 3 465 of them inner commits of merge-commit PRs); the templates' comments corrected to say so; one static pin in `cmd/devtool/`</change>

## Why

THE OWNER'S RULING A13 (2026-12-03): a daily micro-change (`fix-micro-<date>`,
one spec-as-list, one lane that also implements, one review, one landing)
for the comment, doc, citation and config fixes of the day. No design; zero
`web/src`; zero Go product code.

THE OWNER'S STANDING WORDS (Dec 15), carried verbatim by the master's brief
as the ruling this change rides:

> "Do what you recommend .."

The master's recommendation they endorse, in the brief's words: "render only
commits the tool MATCHED TO A PULL REQUEST".

## The defect (measured, before)

Found by the master while previewing the first release's changelog, and
re-measured by this lane in a clone of `8d772194` (main) with git-cliff
2.14.2 and the real pull-request data (`GITHUB_TOKEN` in the environment):

| render (`--tag v0.1.0-alpha.1`)      | entries | version sections | group headings |
|--------------------------------------|--------:|-----------------:|---------------:|
| `.cliff/cliff.toml` (CHANGELOG.md)   |   3 471 |                1 |              4 |
| `.cliff/cliff-api.toml`              |       0 |                0 |              0 |
| `.cliff/cliff-cli.toml`              |       0 |                0 |              0 |
| `.cliff/cliff-plugin.toml`           |       0 |                0 |              0 |
| `.cliff/cliff-web.toml`              |       0 |                0 |              0 |

The main render's four groups: Features 1, Fixes 2, Documentation 1,
**Others 3 467** — raw commit subjects ("Fold code review round 2…",
"Merge main into…", "Archive fix-…"), and "Initial commit" at its line
3 492. The six pull-request entries came out right under their groups.

THE CAUSE: the repository merges its pull requests with MERGE COMMITS (PR
#1, the whole platform, carries about 3 400 commits), and git-cliff matches
only each merge commit to its pull request; every inner commit has no
pull-request data, so every `field = "github.pr_labels"` parser is skipped
for it and it falls through the message catch-all
`{ message = ".*", group = "<!-- 90 -->🌀 Others" }`. git-cliff's
documentation recommends squash merges for this reason and documents a
`merge_commit` field in the template context; its GitHub provider does not
associate pull-request context with the inner commits of a merge commit.
There is NO first-parent option in 2.14.2 (no `--first-parent` flag; git's
`log.firstParent` is ignored).

THE LAW IT BREAKS: `openspec/specs/ci-release/spec.md`, requirement
`Label-driven changelogs`: "Merged-PR titles SHALL populate CHANGELOG.md
grouped by type:* labels"; and the config's own header: "Entries are PR
titles".

## Spec delta ruling: the letter unchanged; ONE scenario added

The requirement's letter, read whole (`openspec/specs/ci-release/spec.md`,
`### Requirement: Label-driven changelogs`):

> "Merged-PR titles SHALL populate CHANGELOG.md grouped by type:* labels
> with `BREAKING` entries first (domains rendered per entry); PRs labeled
> `domain:api`/`domain:cli`/`domain:plugin`/`domain:web` SHALL additionally
> populate their per-domain changelog under changelogs/, and `INTERNAL` PRs
> SHALL be excluded. A PR with multiple type labels SHALL land in exactly
> one group, resolved by parser priority (breaking > feature > bug >
> deprecation > refactor > docs > deps > tooling > others). A per-domain
> changelog with no matching PRs SHALL NOT be written, and an existing one
> that renders empty SHALL be removed."

No sentence promises that a direct commit appears; the first sentence says
merged-PR titles populate the changelog. The master's reading stands: the
render is brought to the requirement's letter, and the letter loses no
word. (A grep of the spec for "direct commit", "Others", "unlabeled",
"merge commit" and "squash" finds nothing but the parser-priority word
"others" above.)

THE DECISION RECORDED FOR THE REVIEW: the brief's two instructions — "needs
NO delta" and the gate `openspec validate --strict` — meet on A4 ("specs
state behaviour: rulings, behaviour and acceptance: what a test pins").
openspec refuses a delta-less change ("Change must have at least one
delta", with or without `--strict`; every archived micro carries a
`specs/` folder). So ONE `MODIFIED` delta, `specs/ci-release/spec.md`,
carries the requirement WHOLE from the main spec's own bytes plus ONE
appended scenario, `Merge-commit pull requests render once, direct commits
never` — the acceptance the renders and the pin prove, in the master's
own three consequences. Assembled by the rooted assembler
`~/.tmp-ci/micro-1215b-logs/build-deltas.py` (kept in the logs folder, not
committed): `--check --root` exit 0, zero `CHECK FAILED`, `TOTAL lost
words: 0` (203 words in, 292 out). No other open change touches
`ci-release`.

## What Changes

THE LIST.

### Item 1: the group loop of all five body templates

One pipe added, before the grouping, on the one line that opens the
group loop. In `.cliff/cliff.toml`:

    {% for group, commits in commits | filter(attribute="remote.pr_number") | group_by(attribute="group") %}

and in `.cliff/cliff-{api,cli,plugin,web}.toml` the same line over each
domain gate's own list, `dom_commits` (the list each body builds from the
commits whose PR carries its domain label):

    {% for group, commits in dom_commits | filter(attribute="remote.pr_number") | group_by(attribute="group") %}

`remote.pr_number` is set only on a commit git-cliff matched to a pull
request; Tera's `filter` keeps the values whose attribute is truthy and
accepts the dotted path (PROVEN by the renders below). The filter runs
BEFORE `group_by`, so a group the filter empties never exists and no empty
heading remains.

THE CONSEQUENCES (the master's ruling, stated):

- a squash-merged PR (its one commit carries the PR) renders as before;
- a merge-commit PR renders ONCE, as its PR title; its inner commits never;
- a direct commit on `main` without a pull request is NOT rendered — the
  pipeline law forbids them; the release commit and the initial commit are
  the only ones, and the requirement's letter ("merged-PR titles") keeps
  the release commit out of its own section.

### Item 2: the comments that said otherwise

`.cliff/cliff.toml`: the header gains the law (only pull-request-matched
commits render; merge-commit PRs once, as their title; a direct commit not
at all); the parser table's `.*` row reads "🌀 Others (unlabeled PRs;
direct commits too — grouped, never rendered)"; the message catch-all's
paragraph says that the inner commits of a merge-commit PR land in Others
too, and closes: "Grouping is not rendering: the body template filters to
PR-matched commits (remote.pr_number) before it groups, so those commits
never print and no empty group heading remains." The catch-all line itself
stays: a commit without a pull request must still be GROUPED, or it lands
in git-cliff's built-in default group. `.cliff/cliff-{api,cli,plugin,web}.toml`:
the header paragraph on the template filter says it also renders only
pull-request-matched commits (the loop line's filter, identical in all
five templates). The five `commit_parsers` blocks are untouched and
byte-identical (md5 `dde675cf…` before and after).

### Item 3: the pin (`cmd/devtool/cliff_template_test.go`)

Static, always runs, no skip, no git-cliff, no network: it reads the five
configs off the tree.

- `TestCliffTemplatesRenderPullRequestsOnly`: for each config, the body's
  ONE group loop line equals the pinned line for its source list
  (`commits` for the main changelog, `dom_commits` for each domain gate);
  the filter's index precedes `group_by`'s; the five lines, with the
  source list reduced to a placeholder, are byte-identical; and a config
  that keeps the unconditional message catch-all `{ message = ".*"` MUST
  have the filter before the grouping (it groups every commit,
  PR-matched or not).
- `TestCliffParserBlocksAreIdentical`: the text between `commit_parsers = [`
  and the closing `]` is the same in all five, compared line by line.

### Item 4: the delta

`openspec/changes/fix-micro-2026-12-15-b/specs/ci-release/spec.md`:
`MODIFIED Requirements` / `Label-driven changelogs`, the requirement's
203 words verbatim plus the scenario above (89 words).

## Measured, after

The same five renders on the edited tree (`--tag v0.1.0-alpha.1`):

| render                               | entries | version sections | group headings |
|--------------------------------------|--------:|-----------------:|---------------:|
| `.cliff/cliff.toml`                  |       6 |                1 |              4 |
| `.cliff/cliff-api.toml`              |       0 |                0 |              0 |
| `.cliff/cliff-cli.toml`              |       0 |                0 |              0 |
| `.cliff/cliff-plugin.toml`           |       0 |                0 |              0 |
| `.cliff/cliff-web.toml`              |       0 |                0 |              0 |

The main render, whole: Features (#1); Fixes (#8, #7); Documentation (#6);
Others (#5, #3). Zero inner-commit subject, zero "Initial commit", zero
entry without a `pull/N` link. The four domain renders hold their header
alone (no PR carries a domain label yet), so the cut writes none — as
before.

THE RELEASE-COMMIT PROOF: on a scratch branch, an empty commit "Release
v0.1.0-alpha.1" and an annotated tag `v0.1.0-alpha.1` on it; rendered
with `--tag v0.1.0-alpha.1`: the BEFORE config (`.cliff/cliff.toml` of
`8d772194`) renders 3 472 entries, line 26 `- Release v0.1.0-alpha.1`; the
AFTER config renders 6 entries and no "Release v" line. Tag and branch
deleted; the lane branch stayed at `8d772194`.

## Two findings the review should know (recorded, not acted on)

1. **#3 and #5 render under 🌀 Others, not Dependencies — a LABEL gap, not
   a template one.** The brief expected "NO Others group" with "#3 and #5
   under Dependencies". The live labels (read with `gh pr view`): #3
   `[BUILD:docker,dependencies,github_actions]`, #5
   `[BUILD:docker,dependencies,go]` — Dependabot's own `dependencies`
   label, no `type:deps`; nothing in `.github/` maps one to the other (no
   labeler workflow). With the parser set as written (label-driven,
   `type:*` only) both fall to the `github.pr_labels` `.*` catch-all, so
   they did BEFORE this change too (lines 52 and 55 of the before render,
   inside Others), and still do. The Others group therefore remains with
   exactly those two PR entries — never an inner commit. #6 carries
   `type:deps,type:docs` and lands in Documentation, its first-matching
   type group (docs precedes deps in the parser order). The remedies are
   the master's call, none taken here: (a) add `type:deps` to #3 and #5 on
   GitHub before the cut (a label action); (b) a parser rule matching
   `dependencies` into Dependencies — a config change outside this ruling,
   owed to all five blocks by the config's own law.
2. **The brief's loop line is the main config's; the four domain configs
   loop over `dom_commits`.** The brief said the loop is
   `commits | group_by(attribute="group")` in all five; on `main` four
   read `dom_commits | group_by(attribute="group")` (their domain gate's
   list, built in the body). Decision: the filter goes on the same line,
   immediately before `group_by`, in all five, over each config's own
   list; the pin asserts the exact line per config AND the five lines
   identical once the source list is reduced to a placeholder, so the
   lockstep the brief asked for is held exactly and the one real
   difference is pinned by name. (A literal identity would need the
   domain bodies to shadow the context's `commits` — rejected.)

## How each rule is verified

- THE RENDERS (above): the five before, the five after, the release-commit
  pair. Logs `before-*.md`, `after-*.md`, `release-proof-*.md` under
  `~/.tmp-ci/micro-1215b-logs/`.
- THE PIN, green: `./devtool test --json Cliff ./cmd/devtool` —
  `ok github.com/burgdev/testorama/cmd/devtool 1.011s`.
- THE PIN'S MUTANTS, each red, each restored (checksums identical to the
  pristine state after each), the pin green again after the three:
  - **M1, the filter dropped from ONE config** (`cliff-web.toml`): red on
    four assertions — the loop line, the order, the catch-all it keeps
    ("keeps the unconditional message catch-all `{ message = ".*"` while
    the body does not filter"), and the five lines differing.
  - **M2, the filter moved AFTER the grouping** (`cliff.toml`): red on the
    order, the catch-all, and the five-way identity. On the real
    repository the two placements show what the order prevents: the
    same-pipe form (`commits | group_by | filter`) FAILS the render (exit
    1, "Filter `filter` was called on an incorrect value": `group_by` has
    yielded a map; 0 bytes written); the inner-loop form (the heading
    printed, then `commits | filter` inside) prints an **EMPTY
    `#### 🌀 Others`** at `983e03c2` (main right after #1 merged, where
    Others holds inner commits only) — the fixed config prints no Others
    heading there. At today's HEAD that heading keeps #3 and #5 (finding 1).
  - **M3, one parser block made to differ** (`cliff-cli.toml`,
    `type:tooling` → `type:tools`): red at "its line 9", the differing
    line named.
- `CHANGELOG.md` on `main` is the unreleased placeholder (header plus
  `## [Unreleased]`); the cut writes the file, never a hand: untouched.

## The Gates

- `./devtool test '.' './cmd/devtool'`: exit 0 — `ok github.com/burgdev/testorama/cmd/devtool 17.429s` on the final file (`-run .`, race detector, compile slot 1 of 2; `gate-test.json`).
- `openspec validate fix-micro-2026-12-15-b --strict`: "Change 'fix-micro-2026-12-15-b' is valid"; `--all --strict`: 30 passed, 0 failed.
- `./devtool docs build`: exit 0 in 121.8 s — `[SUCCESS] Generated static files in "build"`; a private `docs-site/node_modules`; no tracked file left dirty (`gate-docs.json`).
- `bash scripts/check-vocabulary.sh`: OK — 3168 files walked, no stray L-word outside the 41 allowlisted uses (after `git add`).
- `bash scripts/check-org-scope.sh`: PASS — "every query over tenant tables carries a tenant predicate or a reasoned global marker" (run although the change reads none of its inputs).
- `./devtool typos`: OK — 2 findings over 4608 files at the dictionary's recorded count 2 (both pre-existing in `web/`: `TestRunReportView.vue:7079`, `navRailRound3.spec.ts:6`; none in this change's files).
- `./devtool lint`: exit 0 — `lint-directives: green: 1258 Go file(s) walked, no void //nolint directive`, `0 issues.` Ran twice, both told: the first run red on this change's own test (`nolintlint`: a `//nolint:gosec` on the `os.ReadFile` line was UNUSED — gosec raises no G304 on a path built from the constant table); the directive removed, the test gate re-taken on the final file, the second run green. No other finding.
- A18: the empty diff under `web/src`; no Go product code, no migration.

## The files (nine)

`.cliff/cliff.toml`, `.cliff/cliff-api.toml`, `.cliff/cliff-cli.toml`,
`.cliff/cliff-plugin.toml`, `.cliff/cliff-web.toml`;
`cmd/devtool/cliff_template_test.go`; and under
`openspec/changes/fix-micro-2026-12-15-b/`: `proposal.md`, `tasks.md`,
`specs/ci-release/spec.md`.
