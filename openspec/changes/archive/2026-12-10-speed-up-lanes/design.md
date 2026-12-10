# Design: speed-up-lanes

## 1. The readings (2026-12-10)

- THE DIAGNOSIS: about eighty findings became forty-three landed
  changes in the Dec 8 to 10 wave (the ledger's count at the
  forty-third's close); about thirty items remained queued; each
  change six to eight serial model steps (a spec, two or three spec
  rounds, an implementation, a 22-minute committed-tree check after
  every landing AND every fix round, a code review, a UI review, fix
  rounds), and every change returns new items.
- THE PRECEDENT: add-compile-slot (2026-12-03, archived) — a process
  law as its own change: ONE ADDED delta in `ci-release` beside the
  gates it rules, AGENTS.md and the lane skills reworded at its
  landing, one review, no product code. This change is that shape for
  the throughput laws.
- THE QUOTA FACTS (the ledger, 2026-12-10): both fallback profiles in
  use hit the five-hour quota the same minute (429, code 1308, reset
  15:29); six lanes died; the pools are INDEPENDENT — glm-5.4 and
  flash spent, glm-5.3, glm-5-turbo and glm-4.7 answered one probe
  each — and the master's account-wide inference was wrong, disproved
  by one request. A per-minute rate (429, code 1302) killed this law's
  own first lane (four lanes on one pool at once; it had cloned
  nothing); it reopened after a pause.
- THE FLASH LESSON: flash's spec round 1 missed, in three specs of
  three (the compare's, the milestone picker's, the Defects tab's —
  each flash-approved at round 1, each caught by GLM-5.4 at round 2),
  what GLM-5.4 found: flash is folds and probes, never round 1.
- THE BRIEF-ERROR LESSON: two review briefs named a before from
  recollection of the log — once a ledger commit AFTER the landing,
  once the landing's own CHILD — and both reviewers caught it with
  git receipts; a before built at the named commits would have been
  a sham (an empty diff; the fix shipped twice).
- THE CHECK's COST: the committed-tree check runs about 22 minutes
  (the ledger's landing beats; the wave's landings each paid it in
  full after every landing and again after every fix round).

## 2. The rulings (the owner's, 2026-12-10; the final wording)

R1. **A16 LIKE ITEMS BATCH INTO ONE CHANGE.** Findings of one class
(one surface, one law, one tier) combine into ONE proposal and ONE
spec with a section per item, one implementation lane, one code
review, and one UI review where pixels move. The master regroups the
queue by class before opening a lane. A batch names every item it
absorbs and every item it returns. An item that outgrows the batch
returns to the queue, never swells it.
GUARD RAILS: the batch's one spec keeps the two-round law (A5) over
the batch as a whole; the zones stay disjoint (one owner per file,
at the batch's wider zone map); every item keeps its own pins and its
own named mutants (A9) — one review, never one diluted acceptance.

R2. **A17 ONE COMMITTED-TREE CHECK PER LANDING TRAIN.** The full
check (the build, the journeys, the cells, the 48 spec files, the
gates) runs ONCE, on the train's final commit (A15). Each landing
reads its own focused cells at its landing. A fix round's re-check is
the focused cells of the files it touched and their mutants, then the
train's check.
GUARD RAIL KEPT: nothing reaches the demo before its train's check
is green. The landing order inside a train still honours shared files
(one owner at a time — the entity id's one three-way merge was cheap
BECAUSE the compare landed first inside the wave).

R3. **A18 THE UI REVIEW IS OWED WHERE A CHANGE MOVES A PIXEL OR AN
INTERACTION.** A change that provably moves no pixel (a test, a
comment, a doc, a gate, a spec) owes the code review alone, its proof
a pixel-identical pair or an empty diff under `web/src`. A UI review
reads an evidence rig's manifest (before and after pairs, axe,
computed ratios) instead of building its own servers wherever the rig
exists (the rig is its own queued change: add-ui-evidence-rig).
GUARD RAIL: the proof is the reviewer's to verify — the empty diff
read from git, the pair compared — never the lane's word alone; and a
change that moves an interaction (a key, a focus order, a hit area)
is never a no-pixel change.

R4. **A19 CLAUDE IS RESERVED.** Lanes run on the fallbacks first:
GLM-5.4 for code, implementations and spec round 1; GLM-5.3 for
re-check rounds and UI reviews; GLM-5.3-flash for mechanical folds
and probes only (today's lesson: flash's round 1 missed, in three
specs of three, what GLM-5.4 found in round 2). Claude (opus, sonnet)
is used for ONE batched confirmation per landed train (one fresh
context reading several approved changes: their specs, their review
records, their diffs), for a contested ruling or a disagreement
between fallback rounds, and for nothing else. A spent pool (the
five-hour quota) is probed in its neighbouring pools with one request
each before anyone waits; a per-minute request limit is met with
fewer lanes at once, a pause, and a reopen.
GUARD RAILS: every fallback verdict stays marked PRE-REVIEW and is
re-confirmed at the standing tiers — the batched confirmation IS that
re-confirmation in one context, not a pass around it; the pipeline
law's tiers (opus for specs, UI and security) stand for product code
once Claude returns.

R5. **THE GUARD RAILS THAT DO NOT MOVE** (named, so the speed-up
never reads as their waiver): pins with named mutants and reviews by
mutation (A9); the fail-closed gates; the vocabulary, zones, validate
and lint gates; the archive simulation; the two-round spec law for
product code (A5); the ledger; implementers never land.

R6. **TWO RULES OF THE MASTER's HAND** (the lane-master skill, the
day's lessons): (i) A BEFORE IS READ FROM THE PARENT OPERATOR
(`<landing>^`), never named from recollection: no brief names a
before by hash — every brief says `<landing>^` and the reviewer reads
it from git. (ii) A LIMIT's SCOPE IS MEASURED: one request on a
neighbouring model pool before anyone waits on a quota (an inference
from two failures in the same minute was wrong; the probe was one
request).

## 3. The edits (the zones)

- `AGENTS.md` (the lane laws block): A16 to A19 appended after A15,
  the block's own style, ten lines or fewer each, dated 2026-12-10.
- `lane-master/SKILL.md`: a new section, "The speed-up", between the
  pipeline and the board rhythm — the batching, the train check, the
  no-pixel rule, Claude reserved, the quota and rate probes, the two
  rules of the master's hand.
- `lane-worker/SKILL.md` (The discipline): a batch is one lane — a
  section per item, each item's own pins and focused cells, an item
  that outgrows the batch returns to the master.
- `lane-spec-reviewer/SKILL.md`: a batch spec is reviewed as one —
  every item's acceptance present (what its test pins, which mutant
  reds), the two-round law (A5) over the batch as a whole.
- `lane-code-reviewer/SKILL.md`: the train check and the fix round's
  focused re-check (A17); the no-pixel proof (A18).
- `lane-ui-reviewer/SKILL.md`: the manifest-led review (A18); the
  no-pixel exemption; the before read from the parent (R6).

## 4. The appendix's corrections (the proposal's appendix, named here)

- The micro's held five are FOUR: the spy leak landed
  (`fix-run-switcher-spec-spy-leak`, 2026-12-09).
- The justfile's TMPDIR fixed names stay their own change (ruled not
  micro, 2026-12-09: recipe behaviour in a shared file).
- "The gate residuals' doc" is not in the ledger at the tip: carried
  from the master's brief, its citation owed at the micro's opening.
- `audit-phone-panel-widths` (P2) joins the phone-tier batch (1).
- The forty-third change's returns (a shared pick beyond the sixty
  loaded rows; the project-space redirect hang; DefectView's dangling
  separators and error block) arrived after the regrouping: the
  appendix's (9).

## 5. Out of scope

The rig's own change (add-ui-evidence-rig); the gates' mechanics (the
compile slot, the race slots, the battery's shape); every queued item
(each its own change under A16); the tests' own mechanics (A4: the
implementer's, checked at each batch's review).
