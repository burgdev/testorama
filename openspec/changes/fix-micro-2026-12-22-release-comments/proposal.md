# Proposal: fix-micro-2026-12-22-release-comments

<change type="fix_micro" scope=".github/workflows/release.yml, .cliff/*.toml, openspec/specs/ci-release (by delta)">A
comment micro of ONE class in TWO surfaces (A13's form: one spec-as-list,
one lane that also implements, one review, one landing; A16: like items
batch — the release flow's comments). THE CLASS: SEVENTEEN comment lines in
six files still name the version cut as the bare `just release` — the
justfile's `release` recipe has been a DISPATCH since `51754eda` (Nov 12):
no argument runs the Tier-3 verify battery, `cut` runs the version cut
(`_release-cut`), anything else prints the usage and exits 2. Fourteen of
the lines sit in the five git-cliff configs (`.cliff/cliff.toml` and its
four domain configs), three in the release workflow (its header, loose
twice over: the cut never pushes — the cut makes the tag, a maintainer
pushes it). Each correction adds the one word `cut` after `just release`;
the header alone is re-worded, in the brief's own words. COMMENTS ALONE:
no directive, key, pattern, tag or value moves (the workflow parsed as
YAML and each config parsed as TOML equal `main`'s documents); no pixel
moves; zero Go, zero `web/`, zero recipes.

## Why

THE OWNER'S RULING A13 (2026-12-03): a daily micro-change
(`fix-micro-<date>`, one spec-as-list, no design, one lane that also
implements, one review, one landing) for the comment, doc, citation and
config fixes of the day. A4: this spec states what each file must name and
which pin holds it; the mechanics are the implementer's. A16: the findings
of one class combine into ONE proposal and ONE spec with a section per
item.

THE FACTS, read from the tree at `9787ea4d` (`main` at the dispatch): the
justfile's `release` recipe takes `what="" *rest` and cases on the first
word — empty dispatches to `_ci-release` (the Tier-3 battery), `cut` to
`_release-cut` with the rest, anything else prints the two-line usage and
exits 2. `_release-cut` is the ONLY recipe that runs the five git-cliff
configs (its two `git-cliff --config` calls, `CHANGELOG.md` through
`cliff.toml` and each domain changelog through `cliff-<domain>.toml`); it
computes the next version — a strict `vX.Y.Z`, or `vX.Y.Z-<pre>.N` with
`--pre`, the two shapes the configs' `tag_pattern` and the workflow's
`tag-guard` mirror — commits "Release <tag>", creates the annotated tag
and NEVER pushes (its own comment and its last echo say so; the push is
the maintainer's next step, and the tag's push triggers
`.github/workflows/release.yml`). The bare `just release` (`_ci-release`)
runs no git-cliff and makes no tag.

THE REVIEW THAT FOUND IT (the release-command micro, landed at `78091580`,
archived at `9787ea4d` — its Q1): the same class outside that micro's
zone, queued as one micro (the ledger's beat of 10:09). Its N2: the lines
that name the BATTERY as the bare form are true and stay (thirteen, all
outside this zone: the handbook's ladder table, `ci.yaml`'s comment, the
justfile's own five comments, `scripts/server-slow-it.txt`, the docs
site's test-strategy page, the standing letter's three lines and one
ledger line — read one by one in the tasks).

## The item — seventeen comment lines, each named by its text

Every line below is a comment (a `#` line) and means the CUT; after the
change each names it as the recipe takes it. One token moves in each but
the header.

**`.github/workflows/release.yml`** — three:

| The line, before | After |
| --- | --- |
| `# triggered by \`just release\` pushing a tag. Two shapes, split in the ci` + `# guard below (DEVELOPMENT.md):` (the header's second and third lines) | `# triggered by the push of a tag \`just release cut\` made. Two shapes,` + `# split in the ci guard below (DEVELOPMENT.md):` |
| `# (mirrored by the tag_pattern in .cliff/*.toml and just release).` (the tag-guard's comment) | `# (mirrored by the tag_pattern in .cliff/*.toml and just release cut).` |
| `# \`just release\` commit): git-cliff's --latest here would be scoped` (the publish job's release-notes comment) | `# \`just release cut\` commit): git-cliff's --latest here would be scoped` |

The header was loose twice over — the cut never pushes, and it is not
`just release` that makes the tag; the brief's words replace the clause
("triggered by the push of a tag `just release cut` made"), and its two
lines re-wrap because the correction is longer than the line: the words
"Two shapes," move up to the second line and "split in the ci" down to
the third; the file's line count is unchanged. The tag-guard line carries
no backticks (its author's style): the word `cut` alone is added.

**`.cliff/cliff.toml`** — two:

| The line, before | After |
| --- | --- |
| `# The release flow runs this via \`just release\` (justfile, release block),` | `# The release flow runs this via \`just release cut\` (justfile, release block),` |
| `# No tags exist yet — v0.0.0 is the base the first \`just release\` bumps from.` | `# No tags exist yet — v0.0.0 is the base the first \`just release cut\` bumps from.` |

**`.cliff/cliff-api.toml`, `cliff-cli.toml`, `cliff-plugin.toml`, `cliff-web.toml`** — three each (twelve), the same three sentences with the domain's changelog name (`API.md`, `CLI.md`, `PLUGIN.md`, `WEB.md`):

| The line, before | After |
| --- | --- |
| `# commits — \`just release\` then leaves changelogs/<DOMAIN>.md unwritten (and` | `# commits — \`just release cut\` then leaves changelogs/<DOMAIN>.md unwritten (and` |
| `# (the release flow runs this via \`just release\`, justfile release block)` | `# (the release flow runs this via \`just release cut\`, justfile release block)` |
| `# No tags exist yet — v0.0.0 is the base the first \`just release\` bumps from.` | `# No tags exist yet — v0.0.0 is the base the first \`just release cut\` bumps from.` |

Seventeen corrections over eighteen physical lines (the header's two); no
line added or removed in any file; no changed line longer than
eighty-one columns — the five "bumps from" lines land at eighty-one (77 +
the word), one over the conventional eighty, kept as the one-token fix the
brief rules (the family's own comment lines reach eighty-six in
`cliff.toml` and eighty-five in the workflow on `main`; no line-length
linter exists) — the optional re-wrap is named in "Silent on the brief".

## What stays

- **The battery's lines** (N2's list, outside this zone, true): untouched,
  and not this change's.
- **The adverb**: "just release notes them" (the four domain configs) and
  "just release notes each one" (`cliff.toml`) — five lines, byte-identical
  to `main`'s after the change (P1d).
- **The pointers** "(justfile, release block)": a place in the justfile
  (its `### release ###` block holds the dispatch and the cut), still
  where they say.
- **Every file's data**: the workflow parsed as YAML equals `main`'s
  document (P2); each config parsed as TOML equals `main`'s (P3); every
  line that differs from `main`'s copy is a comment line on both sides
  (P5b), and every hunk but the header is `main`'s text plus the one word
  (P5c).
- **The recipe's own pins on these files**: the devtool's static tests
  that read them stay green (P4).

## The zone (the implementation's files)

| File | What moves |
| --- | --- |
| `.github/workflows/release.yml` | the header's two lines, the tag-guard comment, the release-notes comment (four lines) |
| `.cliff/cliff.toml` | two comment lines |
| `.cliff/cliff-api.toml` | three comment lines |
| `.cliff/cliff-cli.toml` | three comment lines |
| `.cliff/cliff-plugin.toml` | three comment lines |
| `.cliff/cliff-web.toml` | three comment lines |
| `openspec/changes/fix-micro-2026-12-22-release-comments/proposal.md` | new |
| `openspec/changes/fix-micro-2026-12-22-release-comments/tasks.md` | new |
| `openspec/changes/fix-micro-2026-12-22-release-comments/specs/ci-release/spec.md` | new (the assembler's derivation) |

Six tracked files, eighteen lines substituted, no line added or removed;
three new files. Zero `openspec/specs/` by hand, zero `justfile`, zero
scripts, zero Go, zero `web/`, zero `docs-site/` (A18: no pixel moves; the
workflow's and the configs' comments render on no page and in no product
surface).

## The pins and the mutants (`release-comments.sh` under the lane's logs; `ROOT=` reads a scratch copy)

- **P1** the brief's grep: P1a ``grep -F '`just release`'`` over `.cliff/`
  and `release.yml` answers NOTHING (the brief's own `git grep` on the
  clone is logged beside it; at the baseline it answers sixteen). P1b the
  wider net — every `just release` in the two surfaces that is neither
  `just release cut` nor the adverb `just release notes`: nothing (at the
  baseline seventeen: the tag-guard's line carries no backticks, and P1a
  cannot see it). P1c the positive — `just release cut` per file: two in
  `cliff.toml`, three in each domain config, three in the workflow:
  seventeen. P1d the adverb's five lines are byte-identical to `main`'s.
- **P2** the workflow's structure is unchanged: P2a both versions (the
  `main` one cut from the clone's history, the tip's read from the tree)
  parsed as YAML with the tree's own library (`go.yaml.in/yaml/v3`, the one
  `release_workflow_test.go` reads the workflow with) and compared as
  data: EQUAL. P2b the same with PyYAML: EQUAL.
- **P3** each config still parses and equals its `main` version as data:
  P3a with the tree's own `github.com/BurntSushi/toml` (in `go.mod`):
  EQUAL, five files; P3b with python's `tomllib`: EQUAL, five files.
- **P4** the recipe's own checks over these files, run through the
  devtool: the devtool's static pins that read the five configs
  (`cliff_template_test.go`: the body's pull-request filter, the five
  identical parser blocks) and the workflow parsed as YAML
  (`release_workflow_test.go`, `helm_chart_test.go`'s release guard) —
  `./devtool test` over `./cmd/devtool`; and the justfile's own workflow
  check, `_sec-actions` (zizmor over `.github/`). Green before, green
  after (they read data, not comments). Beside them, an extra witness no
  recipe runs: actionlint, clean on both versions.
- **P5** the comment law: P5a the tracked changes are exactly the six
  files; P5b every line that differs from `main`'s copy is a comment line
  on both sides; P5c every hunk but the header is `main`'s text with the
  one word inserted (exactly one `just release` per hunk), and the header
  hunk is its exact ruled text, seen once; P5d no changed line over
  eighty-one columns (the five at eighty-one are named; a runaway line
  reds).
- **P6** no `file:line` citation in the change's files (A4).
- **P7** the vocabulary over the change's UNTRACKED files (the gate walks
  `git ls-files`, tracked only): the L-word never; no space-separated
  spelling of testrun or testcase.
- **P8** A18 and the Go rule: no file under `web/` or `docs-site/`, no Go
  file, the justfile, `scripts/` and `openspec/specs/` untouched.
- **Mutants**, each applied by exact-text replacement to a COPY of the six
  files under the lane's logs (never the tree), each red at its pins:
  - **M1** one config comment set back (the "release flow runs this via"
    line of `cliff.toml`) → P1a, P1b, P1c.
  - **M1b** the workflow's release-notes comment set back → P1a, P1b, P1c.
  - **M1c** the tag-guard's comment set back → P1b, P1c — P1a stays green:
    the brief's grep is blind to a line without backticks (why P1b exists).
  - **M2** a directive changed in the workflow (the publish job's
    `persist-credentials` flipped) → P2a, P2b (and P5b, P5c: not a comment).
  - **M2b** a value changed in a config (`initial_tag`) → P3a, P3b (and
    P5b, P5c).
  - **M3** the header set back to its two old lines → P1a, P1b, P1c, P5c.
  - **M4** a comment-LOOKING line inside a config's body template (a Tera
    comment inside the multi-line string — data to TOML, not a comment)
    changed → P3a, P3b (and P5b, P5c, P5d: that line is eighty-six columns
    on `main`, so any change to it is a changed line over the limit).

## The delta (the assembler)

`build-deltas.py` under the lane's logs (the lanes' rooted form): a comment
fix fits no delta form of its own, so the brief's form — the nearest
requirement of each surface carried WHOLE with ONE scenario appended:
"Label-driven changelogs" (the five configs; its "Release prep" scenario
already names `just release cut`) gains "The configs' comments name the
cut as the recipe takes it"; "Tag-triggered release automation" (the
workflow) gains "The workflow's comments name the cut as the recipe takes
it". The base letter is cut from the root's own history at `9787ea4d`, the
root spec untouched, the delta EQUAL to its derivation (each block a
prefix, each scenario the whole suffix), zero lost words and zero gained
outside the scenarios, the scenario counts one more each (five and
eleven), `--check --root` rc 0.

## Silent on the brief, decided by the lane (for the review)

1. **Two requirements, not one.** The brief says "the nearest requirement";
   the class spans two surfaces whose nearest requirements differ — the
   configs' fourteen lines are "Label-driven changelogs"' files, the
   workflow's three are "Tag-triggered release automation"'s. One
   requirement would hang the workflow's lines under the changelogs'
   requirement, or the configs' under the workflow's. Each is carried
   whole with one scenario (A16: a section per item).
2. **The tag-guard line has no backticks.** The brief's P1 (the backticked
   form) does not see it; P1b is the wider net and M1c proves the
   blindness. The line's style is kept (the word `cut` alone), as the
   two backticked siblings keep theirs.
3. **The header's wording and wrap.** The brief's own words ("triggered by
   the push of a tag `just release cut` made"); its two lines re-wrap —
   eighteen physical lines move for seventeen corrections; no file changes
   its line count.
4. **P2's and P3's tools.** The brief offers a node one-liner or python; the
   lane takes the tree's OWN libraries as the first witness (the same
   `go.yaml.in/yaml/v3` the workflow's static pin parses with; the
   `BurntSushi/toml` in `go.mod`) — compiled once from sources kept
   outside the tree, in the clone's module context — and PyYAML and
   `tomllib` as the second; both witnesses, both pins, before and after.
5. **P4's set.** Nothing under `scripts/ci` names cliff or a workflow
   lint; the justfile's own checks over these files are the devtool's
   static pins that read them (three test files) and `_sec-actions`; all
   run, before and after.
6. **`dev lint`**: not run — no Go file changes (the archived micros' rule).
7. **A18**: no pixel moves — an empty diff under `web/` and `docs-site/`;
   no page names the six files; the workflow's comments render nowhere.
   The code review alone is owed.
8. **The five "bumps from" lines run to eighty-one columns.** The one
   word takes each from 77 to 81, one over the conventional eighty. The
   brief rules each a one-token fix; the previous micro's review, on a
   79-column result of the same class, wrote "a re-wrap is the master's
   option, not part of the fold"; the
   family's own comment lines reach eighty-six (`cliff.toml`) and
   eighty-five (the workflow) on `main`; no line-length linter exists. The
   lane keeps the one-token fix. If the master wants the wrap, its exact
   text is, in each of the five configs:
   `# No tags exist yet — v0.0.0 is the base the first \`just release cut\``
   then `# bumps from.` on a line of its own — one line more per file, and
   P5c's hunk rule widened for those five hunks.
