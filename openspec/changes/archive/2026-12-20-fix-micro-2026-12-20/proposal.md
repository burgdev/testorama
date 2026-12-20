# Proposal: fix-micro-2026-12-20

<change type="fix_micro" scope="AGENTS.md, .agents/skills/lane-master/SKILL.md, .agents/skills/lane-code-reviewer/SKILL.md, docs-site/README.md">A micro of FIVE items of A13's class, text only (one spec-as-list, one lane that also implements, one GLM review, one landing): the owner's two rulings of Dec 20 take their sentences in the lane laws — A18 reads by the screen ("Screen decides."), A19 never lets Claude stand in for a GLM lane ("Dont use claude as glm fallback."); the lane-master skill gains four lines of the day's landing and review practice; the code reviewer's skill gains one (the case runs the tree's body); the docs README's hit-check section names the two harness faults its script's header names. Two devtool queue items are RETURNED (tooling code: their own change). No product code, no pixel moves, nothing a reader sees changes; ONE delta: ci-release's "The lane throughput budget", the requirement that carries the letter of A16 to A19.</change>

## Why

THE OWNER'S RULING A13 (2026-12-03): a daily micro-change (`fix-micro-<date>`,
one spec-as-list, no design, one lane that also implements, one review, one
landing) for the comment, doc, citation and config fixes of the day. A16:
like items batch into one change, a section per item, and a batch names every
item it returns. A4: this spec states what each pin holds and which mutant
reds; the mechanics are the implementer's.

THE MASTER'S BRIEF (Dec 20, `~/.tmp-ci/master/brief-micro-2026-12-20.md`),
the items, verbatim:

> 1. AGENTS.md, A18: add the owner's ruling of Dec 20 (the ledger's RULING
> entry, verbatim "Screen decides."): one sentence in A18's text: "THE SCREEN
> DECIDES: a change that alters what a reader sees owes the UI review whatever
> file produces the change; an empty diff under `web/src` is no proof when the
> server's data moves a cell; for such a change the review may take the cheap
> form and read the evidence pair." Keep the list's style (capitals for the
> law's voice, as its neighbours).
> 2. AGENTS.md, A19: add the owner's ruling of Dec 20 (verbatim "Dont use
> claude as glm fallback."): one sentence: "CLAUDE NEVER STANDS IN FOR A GLM
> LANE: on a spent pool the neighbouring GLM tiers are probed, one request
> each, else the lane waits for the reset, named in the ledger."
> 3. `.agents/skills/lane-master/SKILL.md`: four lines where its landing and
> review text fits: (a) the landing asks "what does the reader see
> differently?" before "does a pixel move?"; (b) THE MERGE AND THE LEDGER GO
> AS ONE PUSH (the merge commit made locally over `main` with the pull
> request's head as a parent, the archive and the ledger commit on top,
> pushed once: one battery a landing, none cancelled); (c) a fix round to an
> archived author goes through a new lane that resumes, or a send in the
> background (the CLI's send blocks); (d) a push waits while any battery on
> `main` runs: the count is a condition of the push, not a line above it.
> 4. `.agents/skills/lane-code-reviewer/SKILL.md`: one line: THE REVIEWER's
> CASE RUNS THE TREE's BODY, never the author's probe (a probe may carry the
> cure the tree lacks).
> 5. `docs-site/README.md`, the hit-check section: the confirmation's F1,
> exact: old (two lines): `fault (no or stale build, a false tier or root, a
> page without a rendered` / `button). The docs workflow runs it right after
> the mobile check. By hand:`; new: `fault (no or stale build, a false tier or
> root, a page without a rendered` / `button, a page that never signals
> hydration, a scroller's edge over a square). The docs workflow runs it
> right after the mobile check. By hand:` (copy each old line from the file
> byte for byte first).
> 6. The devtool's two queue items are NOT in this micro (tooling code:
> their own change): name them in the proposal's returned list (the refusal
> of an older `go` by name; a focused web test gate).

and its law for the form: the spec as a list written (proposal, tasks; "a
delta only where a standing capability's text changes"), implemented in the
same pass, each pin red at baseline then green; `openspec validate
fix-micro-2026-12-20 --strict`, the vocabulary gate over the files written,
`./devtool typos`; the docs site builds only if the README changed in a way
the site renders.

THE TREE, read by this lane at `23ba454c` (`main` at the dispatch; the lane's
reads and logs under `~/.tmp-ci/micro-1220-logs/`, each pin's red and green
run named below). THE SOURCES (the ledger, `openspec/FOLLOWUPS.md`, read at
the same commit): the RULING entries of Dec 20 — "Dont use claude as glm
fallback." (the entry headed `CLAUDE IS NEVER A GLM LANE's FALLBACK`) and
"Screen decides." (the entry headed `A CHANGE THAT ALTERS WHAT A READER SEES
OWES THE UI REVIEW, WHATEVER FILE PRODUCES THE CHANGE`), each ending the
owner's words before the master's reading begins; the beats of 13:09 (the fix
round sent in the background: the CLI's send blocks the master's shell), 15:11
(the reviewer's case ran the author's probe, not the tree's body; the ledger
push cancelled three workflow runs: the count is now a condition of the push)
and 16:12 (the confirmation's F1; THE MERGE AND THE LEDGER GO AS ONE PUSH; the
devtool's two queue items).

## The zone (the implementation's files)

| File | What moves |
| --- | --- |
| `AGENTS.md` | two sentences: the last sentence of A18 (item 1) and of A19 (item 2) |
| `.agents/skills/lane-master/SKILL.md` | four sentences in the pipeline: step 4 (one), step 5 (two), step 7 (one) |
| `.agents/skills/lane-code-reviewer/SKILL.md` | one sentence in "Verify by mutation, not by re-running" |
| `docs-site/README.md` | one line of the hit-area section (its first line unchanged) |

Plus the change folder (`proposal.md`, `tasks.md`,
`specs/ci-release/spec.md`). Zero `web/` (guard G3), zero Go, zero
migrations, nothing the server embeds or the site renders (the A18 proof,
below). `openspec/specs/` is untouched by the lane (guard G2): the delta
carries the requirement, the archive lands it.

## The items (spec-as-list — a section per item, with its pins)

The pins are in `micro-pins.sh` under the lane's logs (rc 1 on any red): a
grep per pin, wrap-proof — a block's lines are folded to one line and its
whitespace collapsed before the phrase is counted, so a re-wrap never reds a
pin and a rewording always does. Each phrase is the brief's own text. The
baseline is the tree at `23ba454c`, read in a scratch copy
(`04-pins-baseline-red.log`: 19 of 20 red; P5a green, the README's unchanged
first line); the tree after the edits: 24 of 24 green
(`05-pins-tree-green.log`). The mutants (`item-mutants.py`,
`06-mutants.log`) are applied by exact-text replacement to SCRATCH copies of
the four files, read with `ROOT=<scratch>`, removed after; the tree is never
mutated (`git diff --stat` identical before and after). CONDUCT NOTE: the
first run of each (kept as `04a-…INVALID…` and `06a-…INVALID…`) is the lane's
own tooling at fault — a `local` expansion under `set -u` in the pin script,
then three driver defects (a wrapped anchor, pin ids cut at a space, a
capitalised insertion) — not the files'; both re-run clean.

### 1. A18 gains the screen ruling (`AGENTS.md`)

**The facts at `23ba454c`**: A18's letter reads by the diff — "a change that
provably moves no pixel (a test, a comment, a doc, a gate, a spec) owes the
code review alone, its proof a pixel-identical pair or an empty diff under
`web/src`" — and the ledger's case (PR #54, the key's prefix: no web file
changed, yet the token list showed a prefix where it showed an ellipsis) was
landed by that letter and confirmed in Opus's train review. The owner's
ruling of Dec 20, verbatim "Screen decides.", reads A18 by the screen from
today; the ledger queued its sentence for this micro.

**What changes**: one sentence, the brief's text verbatim, appended as A18's
last sentence (the list's style: capitals for the law's voice, wrapped at the
neighbours' width): "THE SCREEN DECIDES: a change that alters what a reader
sees owes the UI review whatever file produces the change; an empty diff
under `web/src` is no proof when the server's data moves a cell; for such a
change the review may take the cheap form and read the evidence pair."

**Pins**: P1a the sentence, exactly once, inside A18's block (from its
bullet to A19's); P1b the sentence exactly once in the whole file (no
duplicate). **Mutants**: M1 the sentence moved into A19's block → P1a red
alone; M1b "whatever file produces the change" reworded to "whatever web
file produces the change" (the diff's reading again) → P1a, P1b red.

### 2. A19 gains the Claude ruling (`AGENTS.md`)

**The facts at `23ba454c`**: A19 reserves Claude for the batched
confirmation, a contested ruling and a disagreement between fallback rounds,
and probes a spent pool "in neighbouring pools, one request each, before
anyone waits". On Dec 18 and 19, while the GLM pool was spent, Claude ran two
implementation continuations and three reviews — the master's reading of the
heartbeat, not a standing ruling (the ledger: "not a precedent"). The
owner's ruling of Dec 20, verbatim "Dont use claude as glm fallback.", makes
it one; the ledger queued its sentence for this micro.

**What changes**: one sentence, the brief's text verbatim, appended as A19's
last sentence: "CLAUDE NEVER STANDS IN FOR A GLM LANE: on a spent pool the
neighbouring GLM tiers are probed, one request each, else the lane waits for
the reset, named in the ledger."

**Pins**: P2a the sentence, exactly once, inside A19's block (to the next
`## ` heading); P2b exactly once in the whole file. **Mutant**: M2 "the
neighbouring GLM tiers are probed" reworded to "the neighbouring pools are
probed" (the pre-ruling reading) → P2a, P2b red.

### 3. The lane-master skill's four lines (`.agents/skills/lane-master/SKILL.md`)

**The facts at `23ba454c`**: the skill's pipeline (steps 4 to 7) carries the
review, the landing and the archive without the day's four lessons: the
landing judged by the diff; the merge, the archive and the ledger pushed
separately (four of the day's six merges paid a cancelled battery run); a
fix round sent to an author by a blocking call; a push made while a battery
ran (three workflow runs cancelled: "the script printed the count and did not
gate on it").

**What changes**: four sentences, each where the skill's own text fits it:

- step 4 (the review): "A FIX ROUND TO AN ARCHIVED AUTHOR GOES THROUGH A NEW
  LANE THAT RESUMES, OR A SEND IN THE BACKGROUND (the CLI's send blocks)."
  (the brief's (c), after "VERBATIM-TRIVIAL items the master folds at
  landing (A8)");
- step 5 (the landing): 'THE LANDING ASKS "what does the reader see
  differently?" BEFORE "does a pixel move?" (the owner's ruling of 2026-12-20,
  "Screen decides.": A18).' (the brief's (a)) and "A PUSH WAITS WHILE ANY
  BATTERY ON `main` RUNS: the count is a condition of the push, not a line
  above it." (the brief's (d));
- step 7 (the archive): "THE MERGE AND THE LEDGER GO AS ONE PUSH (the merge
  commit made locally over `main` with the pull request's head as a parent,
  the archive and the ledger commit on top, pushed once): one battery a
  landing, none cancelled." (the brief's (b), verbatim, after "Evidence:
  2026-12-06, a change stood twice on the branch for fifteen minutes").

**What stays**: every other line of the skill — the "speed-up" list's A18
bullet ("No pixel, no UI review (A18)") reads as it did: the brief names the
landing, not that bullet; the heartbeat is the master's own schedule text,
already reworded (the ledger's beat of 12:14), not a file of this
repository.

**Pins**: P3a and P3d (a) and (d) inside step 5's block (to step 6); P3c (c)
inside step 4's block (to step 5); P3b (b) inside step 7's block (to the next
`## `); P3e each of the four exactly once in the whole file. **Mutants**: M3a
(d) moved into step 7 → P3d red alone; M3b "BACKGROUND" reworded to
"FOREGROUND" (the blocking send) → P3c and P3e(c) red; M3c (b) moved into
step 5 → P3b red alone; M3d (a) moved into the speed-up list's A18 bullet →
P3a red alone (P3e(a) green: the phrase is still once in the file — the
placement pins read the block, the count pin reads the file).

### 4. The reviewer's case runs the tree's body (`.agents/skills/lane-code-reviewer/SKILL.md`)

**The facts at `23ba454c`**: the skill's "Verify by mutation" section reads
the lane's logged gates and runs focused tests and mutants; on Dec 20 a code
re-check APPROVED-WITH-FOLDS a tree its own case could not pass: it ran the
author's probe, which carried the cure the tree lacked (the ledger's lesson
for every re-check brief, twice recorded).

**What changes**: one line, the brief's text verbatim, after the section's
first sentence ("…the master's quiet-window committed-tree check (A9)."):
"THE REVIEWER's CASE RUNS THE TREE's BODY, never the author's probe (a probe
may carry the cure the tree lacks)." No date is added: the section's heading
carries its rulings' date, the sentence is the brief's.

**Pins**: P4a the sentence exactly once in the file; P4b inside the "Verify
by mutation" section (to the next `## `). **Mutant**: M4 the sentence moved
into "The method" → P4b red alone (P4a green).

### 5. The README names the two harness faults its script names (`docs-site/README.md`)

**The facts at `23ba454c`**: the hit-area section's fault list reads "2 is a
harness fault (no or stale build, a false tier or root, a page without a
rendered button)". The script's own header (`scripts/docs-hit-check.mjs`)
names two more: "a page that never signals hydration, a scroller's edge over
a square" (its hydration signal's bound and its centred square's clipping
ancestors — both landed with `fix-test-mechanics-batch-10`, which the `docs`
spec's scenario "The check's settle is the hydration signal" already
states). The train's confirmation named it F1 (the README lacks the two fault
classes the script's header names) and queued it to the micro.

**What changes**: the brief's exact lines. The old two lines were copied
from the file and compared byte for byte BEFORE the edit
(`02-item5-byte-check.log`: both identical to the brief's "old"); the edit
replaces the second line alone — the first is the brief's "new" first line
too, unchanged — and the result was compared again
(`03b-item5-byte-check-after.log`: both lines identical to the brief's
"new"). Nothing is rewrapped: the second line is one source line, as it was.

**What stays**: the rest of the section and the file; the script (its header
is the source). The `docs` spec states ONE of the two faults as a harness
fault (the hydration signal) and carries no scenario for the scroller's
edge over a square, which the script fires: that scenario is RETURNED
(item 6), not this micro's to write.
`docs-site/README.md` is NOT rendered by the docs site: Docusaurus renders
`docs/` (`path: 'docs'`), `src/pages/` and `api/` (`docusaurus.config.ts`);
no config, remark plugin, page or script of the site reads the file (grep
over `docs-site/` for `README`: two pages, one linking the examples' plugin
README, one the examples' README in prose; the snippet plugin's reads resolve
page-relative, `docs-site/` and the repository root, and no page's snippet
names it). NO docs build is owed.

**Pins**: P5a the first line, once (unchanged); P5b the new second line as a
WHOLE line, once (line-exact, the brief's form); P5c the old second line,
gone; P5d and P5e each fault class once in the file; P5f both classes, with
the sentence's continuation, inside the hit-area section (to the next `## `).
**Mutants**: M5a the old line restored → P5b, P5c, P5d, P5e, P5f red (the
baseline's shape for this item); M5b the first line reworded ("a page with no
rendered") → P5a red alone; M5c the two classes duplicated under another
heading → P5d, P5e red alone (P5f green: the section is still right).

### 6. RETURNED: not in this micro (A16 — the batch names what it returns)

- **The devtool's refusal of an older `go` by name** — tooling code, its own
  change (the ledger: the lanes' inherited shell resolves `go` to Debian's
  1.18, which cannot read the module's `go 1.27.5` line; the cure in use is
  `/usr/lib/go-1.27/bin` first on the PATH, as this lane did; the queue item:
  refuse the older `go` by name with the path to the required one).
- **A focused web test gate in the devtool** — tooling code, its own change
  (the ledger: the devtool's web gate has no focused form; a lane's
  `vitest <file>` is refused as "one gate required"; the whole gate read 331
  files for one pin).
- **The lane laws' heading dates** (the lane's finding, one word for the
  master): `AGENTS.md`'s "## The lane laws (the owner's rulings, 2026-12-03
  and 2026-12-10)" does not name Dec 20, whose two rulings this change adds
  to A18 and A19. The brief names the two sentences alone, so the heading is
  byte-identical to `23ba454c` (guard G1); its one-word amendment ("and
  2026-12-20") is the master's call.
- **The `docs` spec's scenario for the scroller's-edge harness fault** (this
  review's finding, pre-existing since `fix-test-mechanics-batch-10`):
  `scripts/docs-hit-check.mjs` faults when "a scroll container's edge would
  cut the band" and its header names "a scroller's edge over a square";
  `openspec/specs/docs/spec.md` has no scenario for it (its hydration
  scenario states the other fault alone): a doc fix of the spec, its own
  micro item, with its pin and mutant.

## The deltas

- `specs/ci-release/spec.md`: ONE MODIFIED requirement, "The lane throughput
  budget" (items 1 and 2), carried WHOLE from the root spec at `23ba454c` —
  its letter is where the lane laws live under `openspec/specs/`: A16's
  batching, A17's one check per train, A18's no-pixel proof ("a change that
  provably moves no pixel … SHALL owe the code review alone, its proof a
  pixel-identical pair or an empty diff under `web/src`") and A19's
  reservation and spent-pool probe are its sentences; no sibling change is
  open on it (`openspec/changes/` holds the archive alone) — plus THREE pure
  insertions: the screen ruling's sentence (after the no-pixel proof's), the
  Claude ruling's sentence (after the spent-pool probe's, the requirement's
  last), and two scenarios appended ("The screen decides whether a UI review
  is owed"; "Claude never stands in for a GLM lane").
- By the rooted assembler under the lane's logs (`build-deltas.py --check
  --root <clone>`, rc 0; `07-assembler-write-and-check.log`): the previous
  letter is cut from the root's own history at `23ba454c`, the root spec's
  working-tree block equals it, each span's anchor occurs once, 696 → 964
  words, 0 replaced, 0 lost, 11 scenarios (9 standing, 2 added).
- NO delta for items 3, 4 and 5: the skills' files are not under
  `openspec/specs/` and no requirement carries their text (grep over the 28
  root specs for the push, the archived author, the background send, the
  author's probe, the tree's body: nothing); the `docs` spec states the
  hydration fault the README now names and not the scroller's-edge fault
  (item 6 returns that scenario), so this micro writes no `docs` delta.

## The A18 proof of this change (by the screen, the new letter)

Nothing a reader sees changes: the four files are the agents' law and
skills and a developer README the site does not render; `web/` is untouched
(G3); no file of the change is embedded in the binary (the module's
`go:embed` targets: the migrations, the config schema's file, the vendored
report, the web dist — `09-embed-check.log`). The code review alone is owed.

## Silent on the brief, decided by the lane (for the review)

1. **"AGENTS.md and the skills are not under `openspec/specs/`: say so in
   the proposal"** is true of the FILES and false of the lane laws' LETTER:
   `openspec/specs/ci-release/spec.md`'s requirement "The lane throughput
   budget" states A16 to A19. By the brief's own rule ("a delta only where a
   standing capability's text changes") items 1 and 2 owe one, items 3 to 5
   owe none. (openspec refuses a delta-less change either way — measured
   here, the folder moved aside for one run: `Change must have at least one
   delta`, rc 1, `10-validate-delta-less.log`.)
2. **Where the four lines go** (item 3): the pipeline's steps 4, 5 and 7 —
   the review, the landing and the archive — since the brief says "where its
   landing and review text fits"; the "speed-up" list's dated bullets were
   considered and not chosen (the ledger calls (a) a line of "the landing
   checklist", which is step 5).
3. **The two sentences' place in A18 and A19**: the last sentence of each
   law (the brief: "one sentence in A18's text", "one sentence"). Inserted
   mid-sentence they would break the neighbours' grammar.
4. **Item 4's line carries no date**: the brief's text verbatim; the
   section's heading already dates its rulings.
5. **Item 5's pin P5b is line-exact** because the brief gives exact lines;
   the other pins are wrap-proof folds.
6. **The lane-laws heading** is returned (item 6), not edited.
7. **The pins live in the lane's log script**, not a committed test: a pin
   over prose in Go would turn every later rewording into a Go change (the
   Dec 19 micro's decision 5, kept).
8. **The vocabulary gate** is run with the change folder added
   intent-to-add (`git add -N`), so the gate's own walk (`git ls-files`)
   reads the new files; nothing is staged beyond that marker and nothing
   committed.
