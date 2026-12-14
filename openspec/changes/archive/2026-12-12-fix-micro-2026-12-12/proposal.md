# Proposal: fix-micro-2026-12-12

<change type="fix-micro" scope="docs, justfile, skills, ledger">The daily micro of 2026-12-12</change>

## Why

THE OWNER'S STANDING RULING A13 (2026-12-03): "A daily micro-change:
comment, doc, citation and config fixes queue into one
`fix-micro-<date>` change: one spec-as-list, one lane, one GLM review,
one landing." THE MASTER'S BRIEF (2026-12-12): FOUR items, each with
its file, its exact change and its proof, collected from the Tier-3
battery's docs leg red on a real OpenAPI drift, the near-miss of 00:20
on a symlinked `web/node_modules`, the master hand's five new laws, and
the ledger's literal `$T` beat headings.

READ ON THE TIP `474c375c` (the worktree's current HEAD on
`design-testorama-allure-architecture`, direct child of `4c265b30` by
one ledger beat touching `openspec/FOLLOWUPS.md` alone, cloned into a
private self-contained clone with real private installs in both `web/`
and `docs-site/`): every anchor was verified before editing, with TWO
measured corrections recorded below (item 2: `_web-test` has no install
line — the working-tree `web/` recipes that run `pnpm install` are
`_web-install`, `_web-build-steps` under `_web-build`, `journey`,
`scale`, `visual` and `security-browser`, plus `_docs-install` over
`docs-site/node_modules`; item 4: the ledger holds 50 `## Beat ($T, `
headings from Dec 10 and Dec 11, not five, and 55 older Dec 5–6 `$T`
headings of other shapes returned untouched).

ONE DELTA is owed: item 2 codifies a fail-closed recipe guard in the
justfile, so `specs/ci-release/spec.md` carries `Three-tier verify
ladder` as a MODIFIED block cut from the current main spec's own bytes
through `build-deltas.py`, pure additions after unique anchors, lost
words 0. No design (a micro has none). No file under `web/src` and no
Go file changes (A18: no pixel moves, no binary rebuild owed).

## What Changes

THE LIST. Every measure was taken in the clone and logged under the
lane's scratch log directory.

### 1. THE DOCS GATE's RED (docs): dated OpenAPI copy re-cut from canonical spec

**File**: `docs-site/static/openapi-specs/2026-11-09.json`. **Class**:
generated artifact recut (exact precedent: commit `beb3fa88`, "Re-cut
the dated OpenAPI copy with the canonical spec").

**THE FINDING**: on the tip, `node scripts/docs-versions-check.mjs`
exited 1:
`static/openapi-specs/2026-11-09.json differs from api/openapi-v1.json — while no shaper CLI exists, dated artifacts are the canonical spec as of their cut date (recut or drop the divergence)`.
Both files carry 267 paths and 342 schemas (`api/openapi-v1.json`:
1,015,661 bytes, 33,873 lines; `2026-11-09.json`: 1,014,052 bytes,
33,852 lines); the divergence is confined to `FilterBody` (`groupId`,
`scope`), `SavedFilter` (`group` description, `groupId`, `owner`,
`scope`), and the two paths `/api/v1/projects/{project}/filters` and
`/api/v1/projects/{project}/filters/{id}`, moved by the Dec 11 server
defect landing.

**THE CHANGE**: `cp api/openapi-v1.json docs-site/static/openapi-specs/2026-11-09.json`.
Confirmed what is committed vs gitignored (`docs-site/.gitignore`):
`docs-site/static/openapi-specs/2026-11-09.json` is the ONLY tracked
OpenAPI copy in `docs-site/static/openapi-specs/`. `current.json`
(`/static/openapi-specs/current.json`), the generated API reference
pages (`/api/`), the Scalar explorer copy
(`/static/assets/explorer/openapi-v1.json`), `/static/schemas/`,
`/.generated/`, `/src/generated/`, `/build/` and `/.docusaurus/` are
all gitignored and regenerated on every `just _docs-build`.

**THE PROOF**: `cmp api/openapi-v1.json docs-site/static/openapi-specs/2026-11-09.json`
byte-identical (1,015,661 bytes, 33,873 lines);
`node scripts/docs-versions-check.mjs` OK ("API axis: registry
[2026-11-09] ↔ dated specs in lockstep; handbook axis: semver-only []
↔ snapshots"); `just _docs-build` green in the clone (121 s: 778
generated API pages scanned, `current.json` refreshed byte-identical
to `api/openapi-v1.json`, Docusaurus build SUCCESS,
`check-explorer-assets` OK); `git status --porcelain` shows zero
tracked or untracked drift from the build.

### 2. THE RIG's GUARD (justfile + delta): refuse symlinked `node_modules` before install

**Files**: `justfile`, `openspec/changes/fix-micro-2026-12-12/specs/ci-release/spec.md`.
**Class**: config / gate guard + spec delta.

**THE FINDING**: on 2026-12-12 at 00:20, `just journey` ran `cd web &&
pnpm install --frozen-lockfile` in a clone whose `web/node_modules`
was a symlink to the shared worktree install; pnpm resolved to remove
the modules directory and stopped only for a missing TTY. Measuring
every `pnpm install` line in `justfile` showed that `_web-test` has NO
install line (`_web-test` runs the lints, type-check, vitest and
eslint directly); the working-tree recipes that invoke `pnpm install`
against `web/` are ALL SIX: `_web-install`, `_web-build-steps` (under
`_web-build`), `journey`, `scale`, `visual` and `security-browser`,
plus `_docs-install` against `docs-site/node_modules`. (`battery-docs`
and `_check-committed-full` install into fresh `mktemp -d`
clones/archives where no `node_modules` exists.)

**THE CHANGE**:

- Add internal helper recipe `_web-guard-modules` in `justfile`:
  checks `[ -L web/node_modules ]` (catching both a live symlink and a
  dangling symlink), prints a clear error to stderr naming
  `web/node_modules` as a symlink and stating the law that a clone
  running the gate carries a real, private install, and exits 2 before
  any install runs.
- Wire `_web-guard-modules` as prerequisite on `_web-install`,
  `_web-build` (before the compile slot), `_web-build-steps`,
  `journey` (BEFORE `_journey-serve`, so no scratch server is started
  or orphaned), `scale` (before `_journey-serve`), `visual` (before
  `_journey-serve`) and `security-browser`.
- Add the same `[ -L docs-site/node_modules ]` check at the top of
  `_docs-install` before its install check.
- Neighbour test check: inline `justfile` guards (`testf`'s `GOFLAGS`
  guard, `_server-bundle-state`, `test-serial.txt` / `test-heavy.txt`
  guards, `_docs-build` and `battery-docs` locks) carry no committed
  test file in the tree; script-backed tests live under
  `cmd/devtool/*_test.go`, which are Go files excluded by this micro's
  no-Go-file gate. Existing `TestJustfileWebGatesCarryThePoolCap`
  continues to pass (`ok`).
- THE DELTA (`specs/ci-release/spec.md`): `### Requirement: Three-tier
  verify ladder` cut from the current `openspec/specs/ci-release/spec.md`
  through `build-deltas.py`, adding one sentence stating the
  working-tree `pnpm install` symlink refusal law and one scenario
  (`The journey recipe refuses a symlinked node_modules before
  installing`). Main 371 words -> delta 528 words; lost words 0.

**THE PROOF**: `just --list` parses clean; scratch-directory test
harness over a copy of `justfile` with trap `pnpm` and `go` stubs
passes all 24 assertions:
- live symlink `web/node_modules`: all 8 targets (`_web-guard-modules`,
  `_web-install`, `_web-build`, `_web-build-steps`, `journey`,
  `scale`, `visual`, `security-browser`) exit 2 naming the symlink and
  law with `pnpm=0` and `go=0`, and `.journey/` is not created;
- dangling symlink `web/node_modules`: exits 2 with `pnpm=0` and `go=0`;
- real directory or absent `web/node_modules`: guard exits 0 and
  `_web-install` reaches `pnpm`;
- `docs-site/node_modules`: live and dangling symlinks exit 2 with
  `pnpm=0`; real dir exits 0 without calling `pnpm`; absent reaches
  `pnpm`;
- named mutants in the scratch copy: M1a (drop `_web-guard-modules`
  from `journey`) enters `_journey-serve` (`go=1`, `.journey/`
  created); M1b (drop guard and serve from `journey`) reaches `pnpm`
  on symlinked `web/node_modules`; M2 (drop guard from `_web-install`)
  reaches `pnpm` on symlinked `web/node_modules`; M3 (replace `-L`
  with `-e`) lets a dangling symlink slip through to `pnpm`.
- `build-deltas.py --check`: exit 0, `TOTAL lost words 0`.

### 3. THE HAND's LAWS (skills): five bullets in `lane-master`

**File**: `.agents/skills/lane-master/SKILL.md`. **Class**: doc.

**THE CHANGE**: five one-law bullets appended in the house form right
after `**THE REVIEW OF A REVIEW** (2026-12-11)` at the end of `## The
speed-up` (zero existing lines moved):

- `**A LEDGER BEAT's TIME IS READ FROM THE CLOCK** (2026-12-12): the
  commit helper stamps it; never estimated.`
- `**A CLONE IS NAMED AS A CLONE IN PROSE** (2026-12-12): never by its
  branch or a check's label (the typos gate reads them as words: five
  refusals in one day).`
- `**A BRIEF CITES THE LEDGER's BEATS, NEVER ITS LINES** (2026-12-12):
  lines move.`
- `**THE LANDING CHECK's ORDER IS THE LAW FOR ANY CLONE THAT RUNS THE
  GATE's RECIPES** (2026-12-12): a real install, then the web build
  and the embed before a Go build (the gate's own journey recipe
  built a server with no web app otherwise).`
- `**A STALE COMPILE-SLOT FILE IS CLEARED BEFORE A WAIT BEGINS**
  (2026-12-12): never under a helper's loop.`

**THE PROOF**: `.agents/skills/lane-master/SKILL.md` grows from 204 to
217 lines (+13) and 1,832 to 1,955 words (+123); `git diff` shows pure
additions; `bash scripts/check-skill-links.sh` OK; `./devtool typos`
at 2.

### 4. THE LEDGER's LITERAL `$T` BEAT HEADINGS (ledger): scripted pass over `openspec/FOLLOWUPS.md`

**File**: `openspec/FOLLOWUPS.md`. **Class**: doc / ledger repair.

**THE FINDING**: the brief estimated five older `## Beat ($T, `
headings; an exact scan over `openspec/FOLLOWUPS.md` found **50**
headings starting with `## Beat ($T, ` (37 on Dec 10, 13 on Dec 11,
from the Dec 10 09:14 quota beat through the Dec 11 06:02 picker
landing beat).

**THE DERIVATION**: `git log --reverse --since=2026-12-09
--format="COMMIT %H|%ad|%cd|%s" --date=format:"%Y-%m-%d %H:%M %z" -p
-- openspec/FOLLOWUPS.md` matched every one of the 50 `+## Beat ($T, `
lines to its unique introducing ledger-beat commit (50 of 50 with
match count 1). For every commit, author minute equals committer
minute in `+0100`, the commit's month and day match the heading's
printed date, and every derived minute sits strictly monotonically
between its immediately adjacent real-clock `## Beat (HH:MM, ...)`
headings.

**THE CHANGE**: a deterministic Python pass replaced ONLY the leading
`## Beat ($T, ` prefix on those 50 lines with `## Beat (<HH:MM>, `:

- Dec 10 (37 beats): `d3d21f63` 09:14, `21bcf520` 10:14, `d57309c5` 10:22,
  `66657756` 10:38, `84074639` 10:43, `57c0528d` 10:52, `995f84dc` 10:57,
  `222f46ed` 11:07, `6f8c27a6` 14:10, `26075ed5` 15:07, `a191f51e` 15:19,
  `2ef95e43` 15:34, `28244048` 16:07, `3c0f52e4` 16:31, `3c7d542d` 16:35,
  `81b40182` 16:54, `fcd61507` 17:09, `ac6c1de1` 17:17, `7afb24da` 17:21,
  `6419bdb0` 17:31, `50942d13` 17:39, `12779d90` 17:46, `7ee6b856` 18:05,
  `b68df29c` 18:13, `4995f2d8` 18:16, `97d5bebf` 18:30, `f96f0212` 18:58,
  `1f9ade2a` 19:41, `9dc40749` 19:49, `75a8472f` 20:20, `fb613832` 20:26,
  `df79d0cf` 20:47, `73d0478e` 21:36, `994253eb` 21:53, `24f09132` 22:14,
  `ef54af30` 23:06, `a844bae5` 23:46.
- Dec 11 (13 beats): `f07e1aa9` 00:20, `ca80f6b7` 00:33, `9869a9dc` 01:01,
  `a098fb15` 01:12, `eb487de1` 01:40, `8a0254d8` 01:59, `0f951f95` 03:12,
  `39539ad0` 03:30, `896463e3` 03:35, `951bee68` 04:12, `02b0e034` 04:46,
  `024aa7bc` 04:55, `90ef5ddd` 06:02.

**THE PROOF**: `grep -c '^## Beat (\$T, ' openspec/FOLLOWUPS.md` reads
0 (down from 50); line count 32,212 unchanged; word count 342,859
unchanged; `git diff --numstat openspec/FOLLOWUPS.md` reads `50 50`
(only those 50 headings touched; every invariant asserted fail-closed
in the script).

## Returned (none absorbed)

- **Older Dec 5–6 `$T` headings of other shapes in `openspec/FOLLOWUPS.md`**:
  55 non-`## Beat ($T, ` headings carrying literal `$T` (shapes
  `(2026-12-05, $T by the box clock)`, `(2026-12-06, $T by the box
  clock)`, `resumed $T on 2026-12-05`, `closed again at $T`) were left
  untouched because they fall outside the brief's `## Beat ($T, `
  pattern.

## The gates

Vocabulary (`bash scripts/check-vocabulary.sh`), typos (`./devtool
typos` at the recorded 2), `openspec validate fix-micro-2026-12-12
--strict`, deltas check (`build-deltas.py --check`, lost words 0),
`just _docs-build` green in the self-contained clone, `just --list`
parse, symlink-guard test harness and 4 mutants, `check-skill-links.sh`,
and the no-pixel / no-Go proof (`git diff <base>..<tip> -- web/src`
empty; `git diff --name-only <base>..<tip> -- '*.go'` empty).
