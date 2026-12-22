# Proposal: fix-micro-2026-12-22-release-command

<change type="fix_micro" scope="DEVELOPMENT.md, openspec/specs/ci-release (by delta)">A
docs-and-spec micro of TWO items plus one read (A13's form: one
spec-as-list, one lane that also implements, one review, one landing).
Item 1, THE HANDBOOK: the `release` recipe is a DISPATCH since `51754eda`
(Nov 12) — `just release` with no argument runs the Tier-3 verify battery
(hours), `just release cut [major|minor|patch] [--pre rc|beta|alpha]` runs
the version cut (`_release-cut`), and anything else prints the usage and
exits 2 — and the handbook's "`just release` — the local half" still teaches
`just release minor`, `just release minor --pre rc`, `just release minor`
(six lines, two of them table rows) and its heading names the bare form: the
heading and the six lines name the cut as the recipe takes it. Item 2, THE
STANDING LETTER: the `ci-release` letter's three scenarios (and the
"Prerelease flow" requirement's own lead sentence) say the same old forms;
the correction is a delta — two MODIFIED requirements carried whole, four
replacement spans, the command form alone. Item 3, THE CALLERS: every
`just release` invocation under `.github/workflows`, `scripts/` and the
`justfile` read — the battery or the cut, or a DEFECT reported. Prose and
one delta only: no recipe, no workflow, no script changes; no pixel moves
(`DEVELOPMENT.md` is not a docs-site page); zero `web/src`, zero Go.

## Why

THE OWNER'S RULING A13 (2026-12-03): a daily micro-change
(`fix-micro-<date>`, one spec-as-list, no design, one lane that also
implements, one review, one landing) for the comment, doc, citation and
config fixes of the day. A4: this spec states what each file must name and
which grep holds it; the mechanics are the implementer's.

THE FACTS, read from the tree at `b3bbdd17` (`main` at the dispatch): the
justfile's `release` recipe takes `what="" *rest` and cases on the first
word — empty dispatches to `_ci-release` (the Tier-3 battery), `cut` to
`_release-cut` with the rest, anything else prints the two-line usage and
exits 2 (run for real on the untouched tree: all four old forms the docs
teach print the usage and exit 2; `p0-old-forms-run.log`). `_release-cut`
takes an optional level (default `patch`) and an optional `--pre <channel>`,
order-free, and prints the release lines the handbook's transcript shows.
A dry-run of the dispatch prints its whole `case` script for ANY argument —
its static `cut)` line is no evidence; the interpolated `case "<what>" in`
line and the args on the `_release-cut` line are (the lane's reading of
P2, below).

THE REVIEW THAT FOUND IT (the release-pins micro, Q1): a master who follows
"Cutting a release" (whose step 2 already names `just release cut <level>
[--pre <channel>]`, landed today) and then reads "below" meets commands that
do not run.

## Item 1 — the handbook (`DEVELOPMENT.md`)

**What changes** (seven lines, the heading and six under it, by exact-text
replacement; no line added or removed):

| Where | The line, named by its text | What it names after |
| --- | --- | --- |
| the heading | ``## `just release` — the local half`` | ``## `just release cut` — the local half`` |
| the transcript | `$ just release minor` | `$ just release cut minor` |
| the bump-rules table, `0.x` row | **minor** — `just release minor` (warned if you pick `patch`) | **minor** — `just release cut minor` (…) |
| the bump-rules table, `1.0+` row | **major** — `just release major` (warned if you pick minor/patch) | **major** — `just release cut major` (…) |
| the prerelease block | `$ just release minor --pre rc   # v0.1.0 → target v0.2.0 → tag v0.2.0-rc.1` | `$ just release cut minor --pre rc` (same comment, same column) |
| the prerelease block | `$ just release minor --pre rc   # again: v0.2.0-rc.1 exists → v0.2.0-rc.2` | `$ just release cut minor --pre rc` (same) |
| the prerelease block | `$ just release minor            # the stable cut: v0.2.0 (folds the RCs)` | `$ just release cut minor` (same) |

**What stays**: the transcript's output lines — each is a line
`_release-cut` prints today (P7 reads the recipe's `echo` strings and
matches every transcript output line against them): `release: v0.0.0 →
v0.1.0 — regenerating CHANGELOG.md + changelogs/`, the committed-and-tagged
line and its three numbered next steps (review, publish, CI). The
prerelease block's `…` elisions and its comments (the target version and
the tag the recipe computes for `v0.1.0`, `minor`, `rc`) are arithmetic the
recipe performs; unchanged. "What it does", the bump rules' prose, the
prerelease prose and the remote-half section are untouched.

**The anchor**: the heading's slug moves with it (`just-release--the-local-half`
becomes `just-release-cut--the-local-half`). No link to either exists under
`README.md`, `docs-site/docs/**`, `DEVELOPMENT.md` or `.agents/**`, nor
anywhere in the tree (the one `DEVELOPMENT.md#…` link in the tree points at
the demo suite's heading); `DEVELOPMENT.md` is not a docs-site page, so no
rendered anchor exists. "Cutting a release"'s pointer "(the local half,
below)" finds the heading by its words, which stay.

**The same-class neighbours, NOT edited (reported, with their patches)**:
two prose lines outside the section name the cut as the bare `just release`
— the changelog-layout paragraph's "a file that renders empty is removed by
the next `just release`" and the prerelease section's "Because `just
release` re-renders the changelog from tags every time". The brief counts
six lines by its P1 (which needs a level after `just release`); these two
carry none. The lane leaves them (the lane-worker's rule: never widen the
scope on one's own call) and hands the master their one-token patches.

## Item 2 — the standing letter (`openspec/specs/ci-release/spec.md`, by delta)

The letter is the delta's SUBJECT, never edited by hand: the archive moves
it. The delta (`specs/ci-release/spec.md` under this change) is one
`## MODIFIED Requirements` block carrying TWO requirements whole:

- **Prerelease flow** — two spans: its lead sentence's `` `just release
  --pre <channel>` `` becomes `` `just release cut --pre <channel>` `` (the
  level stays optional as written: the recipe defaults it), and the "RC
  cut" scenario's WHEN `` `just release --pre rc minor` `` becomes
  `` `just release cut minor --pre rc` ``.
- **Label-driven changelogs** — two spans: the "Release prep" scenario's
  WHEN `` `just release minor` `` becomes `` `just release cut minor` ``, the
  "Breaking below level warns" scenario's WHEN `` `just release patch` ``
  becomes `` `just release cut patch` ``.

The brief says "three scenarios"; the letter carries the old form on FOUR
lines — the three scenarios' WHENs and the "Prerelease flow" lead sentence —
and the brief's own P1 regex catches the fourth (`just release --pre`); a
MODIFIED requirement is carried whole, so the lead sentence travels with its
requirement. Every other word of both requirements stands (the assembler's
lost-words count: zero). The letter's own lines that already say "`just
release` (Tier 3)", "The version-cut flow SHALL be `just release cut
[major|minor|patch] [--pre rc|beta|alpha]`" and "the release recipe
(`_release-cut`) SHALL" are in neither block or untouched by its spans.

## Item 3 — the callers (a read; a defect would be reported, never side-fixed)

`grep -rn 'just release' .github/workflows scripts justfile`: every hit is
a COMMENT except one `run:` — `just _ci-release-tail`, a private recipe
named directly, not the dispatch. The comments name the bare form as the
Tier-3 battery (true) or the cut as `just release cut [major|minor|patch]
[--pre X]` (true). No caller passes a level or `--pre` to `just release`:
no defect. The release workflow's header comment ("triggered by `just
release` pushing a tag") is loose prose — the cut never pushes; the human
does — not a caller; named for the master, outside this change's zone.

## The zone (the implementation's files)

| File | What moves |
| --- | --- |
| `DEVELOPMENT.md` | the heading and six command lines (seven substitutions) |
| `openspec/changes/fix-micro-2026-12-22-release-command/proposal.md` | new |
| `openspec/changes/fix-micro-2026-12-22-release-command/tasks.md` | new |
| `openspec/changes/fix-micro-2026-12-22-release-command/specs/ci-release/spec.md` | new (the assembler's derivation) |

One tracked file, seven substituted lines, no line added or removed; three
new files. Zero `openspec/specs/` by hand, zero `justfile`, zero
workflows, zero scripts, zero `web/`: `git diff --stat -- web/src` empty
(A18: no pixel moves).

## The pins and the mutants (`release-command.sh` and `transcript-check.py` under the lane's logs; `ROOT=` reads a scratch copy)

- **P1** the brief's regex, verbatim: P1a over `DEVELOPMENT.md`, `README.md`,
  `docs-site/docs` answers nothing (the brief's own `git grep` on the clone
  beside it); P1b the standing letter answers EXACTLY its four delta'd
  lines, named by text (it is the delta's subject: the archive moves it);
  P1c the delta — the letter as the delta makes it, each requirement carried
  whole — answers nothing. RED at the baseline (six and four lines; no
  delta), GREEN after.
- **P2** every form shown runs: P2a the concrete forms the handbook and the
  delta show include `minor`, `minor --pre rc`, `major`, `patch`; P2b the
  dry-run `just -n release cut <level> [--pre <channel>]` for every level ×
  {none, rc, beta, alpha} and the level-less `--pre {rc,beta,alpha}` (fifteen),
  each printing the interpolated `case "cut" in` and `exec just _release-cut
  <args>` with the exact args — logged in full.
- **P3** the anchor: P3a no link to `#just-release…` or `local-half` under
  the four roots; P3b "Cutting a release"'s pointer finds a `## ` heading
  that reads `` `just release cut` — the local half `` and no heading names
  the bare form as a half; P3c every `DEVELOPMENT.md#fragment` link in the
  tree resolves. P3d the strict docs build COLD: its own log.
- **P4** the zone: P4a `DEVELOPMENT.md` the only tracked change; P4b
  `openspec/specs`, the justfile, the workflows, the scripts and `web`
  untouched; P4c the change folder's three files the lane's only untracked.
- **P5** the vocabulary (no L-word, no space-separated spelling of testrun
  or testcase) over the change's files and the handbook's added lines.
- **P6** no `file:line` citation in the change's files (A4).
- **P7** every output line of the console blocks under the heading is a line
  `_release-cut` prints today (its `echo` strings, variables standing for
  the transcript's values).
- **P8** one order: every `` `just release cut …` `` form in the handbook and
  the delta reads `cut`, the level, then `--pre` (the usage's bracketed
  `[--pre <channel>]` admitted).
- **Mutants**, each applied by exact-text replacement to a COPY of the zone
  under the lane's logs (never the tree), each red at its pin:
  - **M1** one handbook command set back (`$ just release cut minor` →
    `$ just release minor`) → P1a, P1a', P2a.
  - **M1b** one table row set back (`just release cut major` → `just release
    major`) → P1a, P1a'.
  - **M2** one scenario's form set back in a copy of the delta (the "Breaking
    below level warns" WHEN) → P1c, P2a.
  - **M3** the heading set back → P3b, P7.
  - **M4** a transcript line the recipe does not print → P7.
  - **M5** a form in the other order (`just release cut --pre rc minor`) → P8.

## The delta (the assembler)

`build-deltas.py` under the lane's logs (the lanes' rooted form): the base
letter cut from the root's own history at `b3bbdd17`, the root spec
untouched, each span's anchor occurring exactly once in its block, the
delta EQUAL to its derivation, zero lost words and zero gained outside the
spans over both requirements, the scenario counts preserved (four and four),
`--check --root` rc 0.

## Silent on the brief, decided by the lane (for the review)

1. **P1 over `openspec/specs`**: the brief's grep cannot answer "nothing"
   there at the handoff — the standing letter is the delta's subject and
   moves at the archive, never by hand. P1 is pinned in three parts: the
   handbook/README/docs nothing; the standing letter exactly its four named
   lines; the delta (the letter as the delta makes it) nothing. The master's
   archive makes the second part vanish.
2. **The fourth line**: the brief says "three scenarios"; the "Prerelease
   flow" lead sentence carries the old form too and the brief's P1 regex
   catches it — carried in the same MODIFIED block (a requirement travels
   whole).
3. **The one order**: `cut <level> --pre <channel>` everywhere — the usage
   line's, "Cutting a release"'s and the brief's own order. `_release-cut`
   is order-free; the "RC cut" WHEN's `--pre rc minor` is re-ordered to
   `minor --pre rc` for that one reading (P8), the only words that move.
4. **What P2 proves**: the dry-run prints the dispatch's static `cut)` line
   for every argument, so "prints `exec just _release-cut …`" alone holds
   at the baseline for the old forms too; P2 reads the INTERPOLATED `case`
   line and the exact args on the `_release-cut` line instead.
5. **The two neighbours** (item 1, last paragraph): reported with their
   patches in the handoff, not edited.
6. **The transcript**: kept whole — every output line is one the recipe
   prints today (P7); nothing to trim.
7. **The cold build**: `docs-site/node_modules` is absent in the clone, so
   the build is cold by construction; nothing to remove (named, logged).
