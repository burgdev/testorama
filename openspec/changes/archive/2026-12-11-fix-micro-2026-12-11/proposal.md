# Proposal: fix-micro-2026-12-11

<change type="fix-micro" scope="web, docs, skills">The daily micro of 2026-12-11</change>

## Why

THE OWNER'S STANDING RULING A13 (2026-12-03): "A daily micro-change:
comment, doc, citation and config fixes queue into one
`fix-micro-<date>` change: one spec-as-list, one lane, one GLM review,
one landing." THE MASTER'S BRIEF (2026-12-11): FIVE items, each with
its file, its exact change and its proof, collected from two review
records of the day's landings (a code review's O1, a UI review's R2)
and the master's own readings (the red pin, the missing A11 bullet,
the hand's lesson: the picker spec's fourth review hung five hours on
a foreground server, 2026-12-10).
READ ON THE TIP `35d3c604` (the worktree's HEAD, cloned to the lane's
branch `micro11`): every anchor below was found where the brief or its
record names it, with ONE correction (item 4: the file stands under
`web/src/components/detectors/`, not `settings/`; one
`DetectorsSection.vue` in the tree) and ONE finding (item 5e: already
carried by the lane-master skill; no edit).

THE LIST IS PROSE; ONE DELTA, by THE MASTER's RULING of 2026-12-11 on
the lane's return (the gate is not waived: a change that codifies a law
owes a delta): item 2 names a clause the design-system spec's floors
requirement did not carry — under a fine pointer an icon-only square
trigger's hit area stands at least 24 by 24 — so `specs/design-system/
spec.md` carries that requirement as a MODIFIED block cut from the main
spec's own bytes, one sentence and one scenario added, lost words 0
(under "The delta", below). No design (a micro has none). Each item
names its class, its file, the exact change and its proof (the oracle
the lane ran and the review replays). An item that turned out to need
logic STOPS and RETURNS to the master, named (the lane-worker's law);
none did.

## What Changes

THE LIST. The quoted OLD text is the anchor (lines move, text does
not); the NEW text is applied word for word as written here. The lane's
record: `~/.tmp-ci/micro11-logs/` (the before and after copies of the
ten files, the word counts, the gates' logs).

### 1. A PIN (tests): the step-up rule read by its parse

**File**: `web/tests/auditFixCluster2.spec.ts`. **Class**: a test pin
re-cut (no product file moves).

**THE FINDING**: the cell `ParamVariantTable.vue: the fill-tier text
reads secondary` is RED on the tip — `1 failed | 28 passed (29)`
(`02-baseline-auditFixCluster2.log`) — since the compare landing
`5f64aaa2` ("Land fix-compare-base-row-tint-contrast") added a third
comma part to the rule the cell pins. The rule at
`web/src/components/report/compare/ParamVariantTable.vue` (the last
rule of its style block):

```
.pvt-row:hover .pvt-label,
.pvt-row.target .pvt-label,
.pvt-row.base .pvt-label {
  color: var(--color-text-secondary);
}
```

The old pin was a regular expression over the file's TEXT
(`/.pvt-row:hover \.pvt-label\s*,\s*\.pvt-row\.target \.pvt-label\s*{…/`),
so it pinned the selector list's wording up to the brace: the class the
first batch swept (`openspec/changes/archive/2026-12-10-fix-test-mechanics-batch/design.md`,
section 1, "fix-character-window-pins": "re-cut to a rule parse where a
rule is what it means — the quick rail's shape: a local cssRules
reader, the pin naming the selector, the media prelude and the
declaration"). The product stood; the pin was the stale one.

**THE CHANGE**: the row leaves the `STEPS_TO_SECONDARY` table (a
three-line pointer comment takes its place) and the cell is re-cut in
the same `describe`, under the SAME name, after the loop:

- a local reader `styleRules(file)`: the SFC's style text (its
  `<style>` blocks alone), its comments gone, walked by balanced braces
  into rules `{ selector, under, body }`; an at-rule's block is walked
  under its prelude (`under`, `''` at the base) — the quick rail's walk
  (`web/tests/mobileReportCompact.spec.ts`, `cssRules`), local here as
  every unit spec's reader is;
- `commaMembers(selector)`: the selector list split at its commas, each
  member trimmed and its white space folded;
- `declarations(body)`: the body's declarations as `[property, value]`;
- THE PIN: exactly one rule AT THE BASE whose comma members include all
  three of `.pvt-row:hover .pvt-label`, `.pvt-row.target .pvt-label`
  and `.pvt-row.base .pvt-label` (fix-l21-muted-words-on-class-fills:
  the hover and the target row; fix-compare-base-row-tint-contrast: the
  base row), and that rule declares `color: var(--color-text-secondary)`.

**WHAT IT PINS**: the law's coverage and its token, read from the rule
that holds them. A FOURTH comma part added later does not stale the
pin; a part dropped does.

**THE PROOF** (the lane's, `10-mutants-summary.log`): the re-cut cell
green against the tip's product (`Tests 29 passed (29)`, the other
seven cells of the loop untouched and green); M1, the base part dropped
from the rule — RED at
the pin's selector-list message ("the step-up rule, at the base:
expected [] to have a length of 1"); M1b, the target part dropped —
RED at the same message; M2, the token swapped to
`var(--color-text-muted)` — RED at the pin's declaration message (the
diff names both tokens); M3, the rule wrapped in `@media (pointer:
coarse)` — RED (it no longer stands at the base); the class's own
proof, a comment grown between the rule's comment and the rule — GREEN;
each mutant restored and the file verified byte-equal to HEAD; eslint
on the spec file with no finding; `vue-tsc -p tsconfig.vitest.json`
(the build's type check covers the tests) exit 0.

### 2. THE LAW LINES (docs): the laws NAME the fine-pointer hit rule

**Class**: doc lines, verbatim from the code review of
fix-filter-group-membership-persist
(`_work/briefs/code-review-fix-filter-group-membership-persist.prereview-glm54.md`,
ruling 3 and O1: "the laws should NAME it, in the micro (A13)": the
house's first fine-pointer HIT rule, the Settings chip's remove, a 24
by 24 inset under `(pointer: fine)`; "NO LAW FORBIDS IT"). Three doc
lines; and THE DELTA the first of them owes (2d, below): the floors
requirement gains the fine-pointer clause.

2a. `web/STYLEGUIDE.md`, "A11y floors": after "24 via the `::before`
inset on 18px chips);" (the semicolon kept), this text, wrapped at the
bullet's width:

```
 a control
  narrower than 24 inside a chip or a row takes the same inset as the
  component's OWN rule under `@media (pointer: fine)`
  (`position: relative` on the control,
  `::before { content: ''; position: absolute; inset: calc(50% - 12px) }`),
  never outside a media query (a bare component `::before` wins the cascade
  over `.tor-hit::before` and opts the control out of the coarse floor; the
  first: the Settings chip's remove, fix-filter-group-membership-persist);
```

2b. `web/STYLEGUIDE.md`, the L8 line: append to
"- Breakpoints **640** and **1023** only (L8)." the sentence
" A pointer query (`(pointer: coarse)`, `(pointer: fine)`) is not a
width line: L8 reads width alone." (one line, as the patch says
"append"; the file carries 45 lines longer than 90 columns).

2c. `web/src/styles/base.css`, the `.tor-hit` comment's last sentence
(lines 930 to 931): `(the 24px fine-pointer floor is the primitives'
own ::before law)` becomes `(the 24px fine-pointer floor is the
component's own ::before inset under (pointer: fine): STYLEGUIDE
"A11y floors")`, the comment's ` * ` prefix kept:

```
 * the component's own ::before inset under (pointer: fine): STYLEGUIDE
 * "A11y floors"). */
```

2d. THE DELTA: `openspec/changes/fix-micro-2026-12-11/specs/design-system/spec.md`
— the main spec's requirement "The coarse-pointer floor reaches the
named sites" as a MODIFIED block, cut by a script from the main spec's
own bytes (`30-delta-cut.log`): the block's 88 lines and 798 words
verbatim; ONE sentence spliced after "a text control keeps its own
width." — "Under a fine pointer an icon-only square trigger's hit area
SHALL stand at least 24 by 24, its painted geometry unchanged (the
house's first fine-pointer hit rule: the filter groups editor's chip
remove, fix-filter-group-membership-persist)." — and ONE scenario
appended, "A fine pointer gives an icon-only square trigger a 24 by 24
hit area" (WHEN a fine pointer; THEN the component's own rule under
`@media (pointer: fine)` centres a transparent `::before` inset of 24
by 24, `inset: calc(50% - 12px)`, the painted box unchanged, read by
the F-unit cell of `web/tests/filterGroupsEditor.spec.ts`; its mutants
named there: the fine rule dropped, the rule bare outside its media
block). No other word of the block moves.

**THE PROOF**: each OLD text greps 0 and each NEW text 1 over the tree
(`08-oracles.log`); the word count of each file grows by exactly the
inserted words (`07-wordcount.txt`); the LAW specs by file
(`glyphLaw.spec.ts`, `designSystemLaw.spec.ts` — it reads
`web/STYLEGUIDE.md` and `base.css` — and `reportTypeFloor.spec.ts`)
green; `bash scripts/token-lint.sh` OK (no token, no `@media` line
added under `web/src`: the lint reads `web/src` alone). THE DELTA's
PROOF: lost words 0 (a multiset of the main block's words over the
delta's), the main block's words in order inside the delta's, byte
identity once the two insertions are lifted out, 173 words gained =
the sentence's 34 + the scenario's 139 (`30-delta-cut.log`); the two
mutants run on `FilterGroupsEditor.vue` against the F-unit cell — the
fine block dropped RED at "the remove hosts its inset", the `::before`
rule bare instead RED at the same line, bare beside the fine block RED
at "no ::before of the remove outside a media query" — each restored,
the file byte-equal to HEAD (`32-delta-mutants.log`); `openspec
validate fix-micro-2026-12-11 --strict` valid (`31-validate-strict.log`).

### 3. A DOC LINE: AGENTS.md's laws block gains A11

**File**: `AGENTS.md`. **Class**: doc.

**THE FINDING**: the lane-laws block lists A1 to A10 and A12 to A19;
the paragraph above it cites "(A11)" and no bullet carries the letter.

**THE CHANGE**: one bullet between A10 and A12, the block's own style,
its letter the Commands paragraph's ("the heavy gates take a
machine-wide compile slot of two") and `scripts/compile-slot.sh`'s
header ("at most two of testf, lint, build and web build at once,
machine-wide"; "The slot is held for the command's whole life (a testf
holds it while its tests run, not only its compile)"; "the slot never
nests"):

```
- **A11 The compile slot**: the heavy gates (`testf`, lint, build, web
  build) take a machine-wide compile slot of two — at most two at once
  across every worktree — through `scripts/compile-slot.sh`; a gate
  holds its slot for its whole life, not only its compile, and the slot
  never nests.
```

**THE PROOF**: the letters A1 to A19 each open exactly one bullet of
the block (a regex over the `- **A<n>` openers: nineteen, no repeat,
no gap: `08-oracles.log`); the bullet stands between A10 and A12; the
Hard rules still numbered 1 to 9; the word count grows by the bullet's
50 words.

### 4. A COMMENT: the chip's width in the Detectors registry

**File**: `web/src/components/detectors/DetectorsSection.vue` (the
brief's `settings/` path corrected: one file of that name in the tree).
**Class**: comment, VERBATIM from the UI review of
fix-contrast-sites-3
(`_work/briefs/ui-review-fix-contrast-sites-3.prereview-glm54.md`, R2:
measured 115 px before and 125 px after, in the 128 px column; the
comment stale twice). OLD (lines 560 to 563, the second to the fourth
line of the comment):

```
     whatever a chip's own width (the chip is 12 mono characters and a
     copy mark; the column leaves it room: measured 107-113px across the
     themes, 128px here) */
```

NEW, R2's text word for word:

```
     whatever a chip's own width (the chip is the prefix, seven characters and a
     copy mark, in the row's own text face; the column leaves it
     little room: measured 115px before fix-contrast-sites-3 and 125px
     after it, in 128px here) */
```

**THE PROOF**: OLD 0 and NEW 1 (`08-oracles.log`); the word count
grows by the replacement's difference (34 − 22 = 12, the file's delta);
the comment sits inside `<style scoped>` where no rule moves: `git
diff` shows comment lines alone (A18: the two touched files under
`web/src` are identical to HEAD once their `/* */` comments are folded
away, `20-websrc-diff-lines.txt`); token lint OK.

### 5. THE SKILLS (docs): the hand's law, learned at the cost of five hours

**Class**: doc; the owner's skills, no new skill and no new section:
one bullet per law in the lists each skill already has. THE LAW (the
brief's): "A SERVER IS STARTED IN THE BACKGROUND WITH ITS PID RECORDED
AND ITS STANDARD STREAMS CLOSED (setsid nohup, the output to a file,
the input from dev null), never in the foreground of a shell call,
never through a pipe (a serve script that backgrounds a cd-and-setsid
list keeps the caller's pipe alive: a tee on the caller's side waits on
the server's life: the shell call never returns; evidence: 2026-12-10,
the picker spec's fourth review hung five hours)."

5a. `.agents/skills/lane-worker/SKILL.md`: the bullet
"**A SERVER IS STARTED IN THE BACKGROUND, ITS PID RECORDED AND ITS
STANDARD STREAMS CLOSED**: …" before "YOUR EXE-CHECKED STOP COVERS
EVERY SERVER YOU STARTED" (the start before the stop).
5b. `.agents/skills/lane-code-reviewer/SKILL.md`: the bullet "A server
you need is started in the background, its pid recorded, its standard
streams closed (`setsid nohup … > log 2>&1 < /dev/null &`), …" before
the method list's port-and-stop bullet ("A private port assigned to
you …").
5c. `.agents/skills/lane-ui-reviewer/SKILL.md`: the same bullet, before
its port-and-stop bullet.
5d. `.agents/skills/lane-spec-reviewer/SKILL.md`: the bullet "A probe
that needs a server starts it in the background, …" as the method
list's last item (the skill spoke of servers nowhere; the hung review
was a spec review's).
5e. `.agents/skills/lane-master/SKILL.md`:
(a) "**THE BEAT READS A LONG LANE's LAST UPDATE, NEVER ITS STATUS**
(2026-12-11): running is a fact; a lane silent for an hour is a finding
— stop ITS server by its verified pid and the blocked call returns."
as its own bullet after "Heartbeat hourly …" (the board rhythm);
(b) "**A RE-CHECK RE-MEASURES ONLY WHAT THE TWO RECORDS DISAGREE ON**
(2026-12-11): where they agree, read their logs and replay the mutants
alone; at most one build.",
(c) "**A LANDING's FOCUSED CELLS INCLUDE EVERY STANDING SPEC THAT PINS A
TOUCHED FILE** (2026-12-11), and the train check runs the whole unit
suite." (its evidence: this change's item 1),
(d) "**THE REVIEW OF A REVIEW** (2026-12-11): a finding ledgered from a
reading is a hypothesis; the measure is the finding." — three bullets
after "TWO RULES OF THE MASTER's HAND", in the speed-up's list;
(e) NO BRIEF NAMES A BEFORE BY HASH: **PRESENT ALREADY, NO EDIT** —
the lane-master skill's "TWO RULES OF THE MASTER's HAND (2026-12-10):
(i) A BEFORE IS READ FROM THE PARENT OPERATOR — no brief names a
before by hash: every brief says `<landing>^` and the reviewer reads
it from git", and the lane-ui-reviewer's "THE BEFORE IS READ FROM THE
PARENT OPERATOR". A second statement would be the duplicate; the
lane-code-reviewer carries the line nowhere (named for the master,
not absorbed).

**THE PROOF**: each new bullet's words, white space folded, sit once
in its skill (the two reviewers share one bullet text, once in each;
"the picker spec's fourth review hung five hours" five times over the
five skills: `08-oracles.log`); each skill's word count grows by its
bullet's words (`07-wordcount.txt`); the skills' line counts:
lane-worker 144 to 152, lane-code-reviewer 72 to 79, lane-ui-reviewer
54 to 61, lane-spec-reviewer 46 to 53, lane-master 189 to 204; no
skill's existing line moves (`git diff`: additions alone).

## The delta (the master's ruling of 2026-12-11)

THE LANE RETURNED the conflict of the first round (a delta-less change
against a gate that refuses one) and THE MASTER RULED: "THE GATE IS
NOT WAIVED: THE DELTA IS OWED … in naming the house's FIRST fine-pointer
hit rule … the change states a clause the design-system spec's floors
law does not carry: a law's letter, so a delta, by the law the master
wrote on Dec 10 (a change that codifies a law owes a delta)." WRITTEN
(item 2d): the floors requirement MODIFIED from the main spec's own
bytes, one sentence, one scenario, lost words 0. `openspec validate
fix-micro-2026-12-11 --strict`: valid; the two neighbouring changes
validate with it (`31-validate-strict.log`).

## Returned (the master's queue; none absorbed)

- THE WHOLE SUITE's `Errors 1` (the first round's run,
  `12-whole-suite.log`): ONE unhandled error, a `TorDialog` exit timer
  (`TorDialog.vue`'s close path → `popLayer` → `ui/layers.ts:356`,
  `document is not defined`) firing after its file's jsdom teardown,
  attributed by vitest to `milestoneSources.spec.ts` — the file running
  next in that worker, the victim, not the cause. THE CLASS is ledgered
  (`openspec/FOLLOWUPS.md`, 2026-11-29: "a close timer firing after
  jsdom teardown (`document is not defined` in `ui/layers.ts:356`)");
  `TorDialog` clears its timer on unmount, so the leaker is a spec
  whose wrapper outlives its file with a dialog close in flight. THE
  LOG NAMES NO LEAKER: the default reporter printed no per-file line
  under a non-TTY, and a worker's file order is recorded nowhere. A
  ONE-LEVEL NARROWING, a suspect and not a proof: of the specs that
  mount and never call `unmount(` and name a dialog, one mounts a
  component that itself renders a `TorDialog` —
  `web/tests/defectsDetailRealRouter.spec.ts` (`DefectsView.vue`); a
  wrapper embedding a dialog two levels down escapes the grep. The fix
  by class: every spec that mounts a `TorDialog`-bearing wrapper
  unmounts it in `afterEach` (the `milestoneCombobox.spec.ts` shape,
  `1a382af1`).
- THE OTHER SEVEN ROWS of `STEPS_TO_SECONDARY` in
  `web/tests/auditFixCluster2.spec.ts`, the same regex-over-text class
  (a regular expression over the file's characters, never a rule's
  parse), green and untouched: seven rows in seven files —
  `report/compare/ParamVariantTable.vue` (`.pvt-c-dur`),
  `report/compare/BaseTrigger.vue` (`.bt-label`),
  `settings/LinkTypesEditor.vue` (`.badge`),
  `settings/MetricsSettingsForm.vue` (`.mode-hint`),
  `settings/TemplateVarsEditor.vue` (`.addrow-lbl`),
  `filter/TorGroupByPicker.vue` (`.tgp-value.none`),
  `views/CasesView.vue` (`.quiet-toggle`); the file carries 24
  regex-over-source pins in all. QUEUED by the master for the next test
  batch (the first batch's sweep missed them).

## The gates (the lane's; the logs under `~/.tmp-ci/micro11-logs/`)

The cluster audit spec green (`cd web && pnpm exec vitest run
tests/auditFixCluster2.spec.ts --maxWorkers=2`); THE WHOLE UNIT SUITE
green (`cd web && pnpm exec vitest run --maxWorkers=2`: 0 failed); the
LAW specs by file green; `openspec validate fix-micro-2026-12-11
--strict` valid; `bash scripts/check-vocabulary.sh`; `./devtool
typos` at the recorded count 2; every edit's neighbours read before and
after, each splice proven by a word count; eslint on the touched test
file. No server; nothing under bare `/tmp`; the worktree read only.
