# Proposal: fix-micro-2026-12-20b-a18

<change type="fix_micro" scope="AGENTS.md, .agents/skills/lane-ui-reviewer/SKILL.md, .agents/skills/lane-master/SKILL.md, .agents/skills/lane-worker/SKILL.md">A micro of ONE item of A13's class, text only (one spec-as-list, one lane that also implements, one GLM review, one landing): Opus's DELEGATED RULING on A18 (Dec 20; the owner: "I dont know what you mean, ask opus to decide this.") takes the law's text — A18 replaced WHOLE by the record's text, byte for byte; its two answers in the `ci-release` delta on "The lane throughput budget" in SHALL form, with a sibling scenario "The screen reached decides"; the two skills' A18 bullets and the lane-worker's handoff gain the ruling's sentences. No product code, no pixel moves, nothing a reader sees changes; ONE delta: ci-release's "The lane throughput budget", the requirement that carries the letter of A16 to A19.</change>

## Why

THE OWNER'S RULING A13 (2026-12-03): a daily micro-change (`fix-micro-<date>`,
one spec-as-list, no design, one lane that also implements, one review, one
landing) for the comment, doc, citation and config fixes of the day. A4: this
spec states what each pin holds and which mutant reds; the mechanics are the
implementer's. A19: a delegated ruling is Claude's lawful use; A8: a fold of
law text the master applies at the landing.

THE TWO RULINGS (the record `ruling-a18-opus.md`, Opus, Dec 20, read whole by
this lane at `main` `7edf5920`; VERDICT: RULED): Q1 (the screen reached) —
OWED: "A change that alters which screen a reader settles on, in any reachable
condition, owes the UI review in its cheap form. Its pair is shot on arrival
inside that condition, and the journey cell that stages the condition asserts
the screen reached. A fix that only removes a transient while the settled
screen is unchanged owes the code review alone, with its cell asserting the
transient gone. Replacing a wrong settled screen is NOT that exemption."
Q2 (the cheap form) — "KEEP the clause, now as a delegated ruling and not as
the master's reading. DEFINE 'the evidence pair' in the law's text: built by
the lane; base and tip; one committed recipe; commits and hashes logged;
every differing shot opened; axe and ratios where the data chooses a colour
or a role; a server only for a doubted side. Bound it: markup, a style or a
control owes the full form." The record's "For the master's fold (a micro,
A13)" names the places; the record's last part is "A18 as it should read
after this ruling (the whole entry)".

THE MASTER'S BRIEF (Dec 21, `~/.tmp-ci/master/brief-micro-a18-ruling.md`),
"What is asked", verbatim:

> 1. `AGENTS.md`: A18 REPLACED WHOLE by the record's text ("A18 as it should
> read after this ruling (the whole entry)"): copy it byte for byte from the
> record.
> 2. The `ci-release` delta on "The lane throughput budget": the pair's
> definition and the reached-screen sentence in SHALL form; the cheap form's
> attribution "(ruled on the owner's delegation, 2026-12-20)".
> 3. A sibling scenario "The screen reached decides" (for the race case and
> its transient exemption).
> 4. The lane-ui-reviewer skill's "A NO-PIXEL CHANGE IS EXEMPT" bullet and
> the lane-master skill's A18 bullet gain the two sentences; the lane-worker
> skill's handoff names the pair's duties (base and tip, one recipe, commits
> and hashes, the arrival shot taken before the cell asserts).
> 5. A pin script in the first micro's shape over every sentence you add
> (green at the tip, red on the base, mutants on scratch copies); the tasks
> ticked with real paths.
> 6. The gates: `openspec validate fix-micro-2026-12-20b-a18 --strict`; the
> assembler for the delta in the first micro's shape with its `--check
> --root`; the vocabulary gate over the files you wrote (never write the
> banned word); `./devtool typos`.

and the brief's law for the form: "The form:
`openspec/changes/archive/2026-12-20-fix-micro-2026-12-20/` (the day's first
micro: its proposal as a list, its tasks, its delta on "The lane throughput
budget", its pin script over the law's sentences)."

THE TREE, read by this lane at `7d58aa82` (`main` at the dispatch; the lane's
reads and logs under `~/.tmp-ci/micro-a18-logs/`, each pin's red and green run
named below). THE SOURCES (read at the same commit): the ledger's RULING
entry of Dec 20 headed "RULING (Dec 20, DELEGATED to Opus by the owner,
verbatim: "I dont know what you mean, ask opus to decide this."; the record
`ruling-a18-opus.md`): A18's two open questions", which queues this micro and
names the attribution "ruled on the owner's delegation, 2026-12-20"; the
owner's own RULING entry of Dec 20 ("Screen decides."), whose cheap-form
clause the first micro wrote as the master's reading and this ruling now
stands by delegation; the first micro's archive (the form).

## The zone (the implementation's files)

| File | What moves |
| --- | --- |
| `AGENTS.md` | A18 replaced whole: 12 lines become 30 (the first 11 byte-identical, the twelfth extended, then the ruling's sentences) |
| `openspec/changes/fix-micro-2026-12-20b-a18/specs/ci-release/spec.md` | the delta: two pure insertions in "The lane throughput budget" |
| `.agents/skills/lane-ui-reviewer/SKILL.md` | the "A NO-PIXEL CHANGE IS EXEMPT" bullet gains the ruling's sentences |
| `.agents/skills/lane-master/SKILL.md` | the "No pixel, no UI review (A18)" bullet gains the ruling's sentences |
| `.agents/skills/lane-worker/SKILL.md` | "The handoff report" gains one paragraph: the pair's duties |

Plus the change folder (`proposal.md`, `tasks.md`). Zero `web/` (guard G3),
zero Go, zero migrations, `openspec/specs/` untouched by the lane (guard G2):
the delta carries the requirement, the archive lands it. The ledger
(`openspec/FOLLOWUPS.md`) is NOT in the zone: the record's ledger line (the
cheap form stands by Opus's delegated ruling; #61 the one landing that would
have owed more) is the master's own fold, as the brief's list leaves it out.

## The item (spec-as-list — one item, one section, with its pins)

The pins are in `micro-pins.sh` under the lane's logs (rc 1 on any red): a
grep per pin, wrap-proof — a block's lines are folded to one line and its
whitespace collapsed before the phrase is counted, so a re-wrap never reds a
pin and a rewording always does; plus one byte-exact pin (P1a, `cmp` of A18's
block against the record's text, cut from the record by a script, never
retyped: sha256 `398e93e9…`, the same in the record and in the tree). The
baseline is the tree at `7d58aa82`, read in a scratch copy
(`04-pins-baseline-red.log`: 2 of 56 green — P1h and P4k, the two "kept"
pins — 54 red); the tree after the edits: all green with the six guards
(`05-pins-tree-green.log`). The mutants (`item-mutants.py`, `06-mutants.log`)
are applied by exact-text replacement to SCRATCH copies of the five files and
the change folder, read with `ROOT=<scratch> NOGUARD=1`, removed after; the
tree is never mutated (`git diff --stat` identical before and after).

### 1. Opus's delegated ruling takes A18's text (`AGENTS.md`, the delta, the three skills)

**The facts at `7d58aa82`**: A18 ends "for such a change the review may take
the cheap form and read the evidence pair." — the cheap form undefined (who
builds the pair, at which commits, by which recipe, how the reviewer verifies
it), and nothing on the screen a reader REACHES: the login door's fix (PR
#61) was reviewed by its steady-state pair while the race it cured settled a
reader on the bare door before and on the no-account sentence after. The
owner delegated the two questions to Opus; the record RULED (Q1 OWED with a
named exemption; Q2 KEPT by delegated ruling, DEFINED and BOUNDED) and wrote
the whole entry.

**What changes**:

- `AGENTS.md`: A18 replaced WHOLE by the record's text, byte for byte (the
  record's block cut by a script into `a18-new.txt`, compared by `cmp` to
  the tree's block before and after: the tree's old block equals the
  record's "current A18" block, sha256 `57df75f2…`; the tree's new block
  equals the record's "should read" block, sha256 `398e93e9…`). The first 11
  lines are byte-identical; the twelfth ("and read the evidence pair.")
  is extended by the bound's parenthetical; four sentences follow: THE
  EVIDENCE PAIR's definition, THE SCREEN REACHED DECIDES TOO, and the
  exemption ("Exempt, the code review alone: …; replacing a wrong SETTLED
  screen is not that exemption."). A19 and every other law are untouched.
- The delta (item 2 of the brief): the root's "The lane throughput budget"
  carried whole at `7d58aa82` plus TWO pure insertions by the rooted
  assembler (`build-deltas.py`, the first micro's shape): (a) after the
  cheap-form sentence — the attribution "(ruled on the owner's delegation,
  2026-12-20)" as the brief's exact parenthetical, the bound, the pair's
  definition and the reached-screen sentence with its exemption, each in
  SHALL form; (b) the sibling scenario "The screen reached decides" (item
  3 of the brief), after its sibling "The screen decides whether a UI review
  is owed": the race case (a redirect's target, a route swapped, a state
  replacing a state; inside a race, a failure or a role), the pair shot on
  arrival inside that condition before at the base and after at the tip by
  the journey cell that stages the condition, the cell asserting the screen
  reached, the byte-identical arrival shot proving the screen arrived whole,
  and the transient exemption with its limit (a fix that replaces a wrong
  settled screen is never that exemption). The first micro's attribution on
  the SCREEN DECIDES sentence ("the owner's ruling of 2026-12-20") stays
  byte-identical: it IS the owner's ruling; only the cheap form's clause is
  re-attributed, as the record says ("not by the master's reading").
- The lane-ui-reviewer skill's "A NO-PIXEL CHANGE IS EXEMPT" bullet and the
  lane-master skill's "No pixel, no UI review (A18)" bullet (item 4 of the
  brief) gain THE TWO SENTENCES — the two rulings' sentences as the record
  wrote them for A18, VERBATIM (THE EVIDENCE PAIR's definition; THE SCREEN
  REACHED DECIDES TOO; and the exemption sentence, which the record says
  "has to be named exactly": a skill that names the owed without the exempt
  would demand the pair of a transient-only fix) — behind a one-clause
  lead-in each, the same text in both skills: "The cheap form (ruled on the
  owner's delegation, 2026-12-20) reads the evidence pair; a change that
  also moves markup, a style or a control owes the full form." (the brief's
  attribution and the ruling's bound, which the bullets had no cheap-form
  sentence to hang on). Everything before the appended text is
  byte-identical to `7d58aa82`.
- The lane-worker skill's "The handoff report" (item 4 of the brief) gains
  one paragraph naming the pair's duties: the before shot at the change's
  base on `main` and the after at the tip, both by ONE committed recipe (the
  surface's own journey cells, or the rig); each side's log naming its
  commit and every shot's sha256; and, for a screen reached inside a
  condition, the arrival shot taken INSIDE that condition BEFORE the cell
  asserts (the record's mechanics note: the base's cell reds, so a cell that
  asserts first leaves no picture — the record keeps it out of the law's
  text and places it in the briefs; the handoff is where the lane reads it).

**Pins** (the ids of `micro-pins.sh`): P1a A18's block == the record's text
(`cmp`); P1b–P1e the kept sentence with its bound, the pair, the reached
screen and the exemption, each once INSIDE A18's block; P1f each of the four
once in the whole file; P1g the old twelfth line's ending gone; P1h A19's
sentence kept. P2a–P2i the delta's requirement block: the attribution as the
brief's exact parenthetical, the first micro's sentence kept once, the bound,
the pair's definition, the reviewer's duties, the reached-screen sentence,
the byte-identical proof, the exemption with its limit, and "the owner's
ruling): a change" never (the attribution is the delegation's); P2j twelve
scenario headings (eleven standing, one sibling). P3a–P3h the sibling
scenario: its heading once, its race case, its arrival pair (before at the
base, after at the tip, the cell asserting the screen reached), its
byte-identical proof, its exemption with the limit, the two neighbouring
scenarios kept, and the sibling standing AFTER its sibling. P4a–P4e the
ui-reviewer's bullet (the lead-in, the pair, the reached screen, the
exemption inside the bullet; each once in the file); P4f–P4k the master's
bullet (the same, plus its SCREEN DECIDES sentence kept); P4l–P4p the
worker's handoff (base and tip by one recipe, commits and hashes, the arrival
shot BEFORE the cell asserts, inside the section and once in the file). P5a–c
the change folder's three files and the tasks ticked. G1–G6 the guards (the
lane laws' heading; `openspec/specs/` and `web/` untouched; no `file:line`
citation in the change's files (A4); the banned word in none of the written
files; one diff hunk per skill).

**Mutants** (`item-mutants.py`, each on a scratch copy, each red exactly
where expected and nowhere else): M1a the exemption sentence dropped from A18
→ P1a, P1e, P1f; M1b the exemption inverted ("is that exemption too") → P1a,
P1e, P1f; M1c "ONE committed recipe" reworded to "any recipe" → P1a, P1c,
P1f; M1d the bound dropped (the old twelfth line restored) → P1a, P1b, P1g,
P1f; M1e "INSIDE that condition" reworded to "outside that condition" →
P1a, P1d, P1f; M1f the whole old A18 restored → P1a to P1g red, P1h green;
M2a the attribution reworded to "(the owner's ruling)" → P2a, P2i; M2b the
bound dropped from the delta → P2c; M2c "INSIDE" reworded to "OUTSIDE" in the
delta → P2f; M2d the exemption inverted in the delta → P2h; M2e "a server
only for a side it doubts" reworded to "a server for every side" → P2e;
M2f the base reworded to "wherever the lane finds it" → P2d; M3a the
sibling's heading renamed → P3a–P3e, P3h; M3b the exemption clause dropped
from the sibling → P3e; M3c the exemption inverted in the sibling → P3e;
M3d the sibling moved before its sibling → P3h alone; M4a the
ui-reviewer's sentences moved into "The verdict" → P4a–P4d alone (P4e
green: still once in the file); M4b the master's exemption's last clause
dropped → P4i, P4j; M4c the reviewer "opens the first shot" → P4b, P4e;
M4d the master's "INSIDE that condition" reworded → P4h, P4j; M4e the
master's attribution reworded to "the owner's ruling of 2026-12-20" → P4f,
P4j; M4f the worker's "BEFORE the cell asserts" reworded to "AFTER" → P4n,
P4o; M4g the worker's paragraph moved into "The discipline" → P4l–P4n alone.

### 2. RETURNED: not in this micro (A16 — the change names what it returns)

- **The ledger's line** (the record: "the RULING entry for 'Screen
  decides.' gains a line saying the cheap form now stands by Opus's
  delegated ruling of Dec 20, and records #61 as the one landing that would
  have owed more"): `openspec/FOLLOWUPS.md` is the master's own file and the
  brief's list names it nowhere; the ledger's entry of the ruling already
  says both ("KEPT, by delegated ruling"; "#61 would have owed more"), so
  nothing is lost by its staying the master's.
- **The record's "cost from tomorrow" and its retroactive reading of #61**
  (no retroactive review): rulings for the master's briefs, not law text;
  they stay in the record.

## The deltas

- `specs/ci-release/spec.md`: ONE MODIFIED requirement, "The lane throughput
  budget", carried WHOLE from the root spec at `7d58aa82` plus TWO pure
  insertions (the attribution, the bound, the pair's definition and the
  reached-screen sentence with its exemption; the sibling scenario). No
  sibling change is open on it (`openspec/changes/` holds the archive, the
  README and this change alone).
- By the rooted assembler under the lane's logs (`build-deltas.py --check
  --root <clone>`, rc 0; `07-assembler-write-and-check.log`): the previous
  letter is cut from the root's own history at `7d58aa82`, the root spec's
  working-tree block equals it, each span's anchor occurs once, 964 → 1336
  words, 0 replaced, 0 lost, 12 scenarios (11 standing, 1 added); no line
  over 76 columns.
- NO delta for the skills: their files are not under `openspec/specs/` and
  their bullets restate the law whose letter the requirement carries (the
  first micro's decision 1).

## The A18 proof of this change (by the screen, the law's own letter)

Nothing a reader sees changes: the five files are the agents' law, a spec
delta and the skills; `web/` is untouched (G3); no file of the change is
embedded in the binary. The code review alone is owed — by this change's own
new letter too: the settled screen of every reader is unchanged and no
transient is removed.

## Silent on the brief, decided by the lane (for the review)

1. **"The two sentences" the skills gain** are read as the two rulings'
   sentences as the record wrote them for A18 — THE EVIDENCE PAIR's
   definition and THE SCREEN REACHED DECIDES TOO — carried VERBATIM (a
   rewording of a ruling is not the lane's to make), with the exemption
   sentence, which the record says "has to be named exactly", and behind a
   one-clause lead-in carrying the brief's attribution and the bound (the
   bullets had no cheap-form sentence to hang the bound on).
2. **The delta's attribution is a pure insertion on its own line** (the
   parenthetical opens a line of its own after "read the evidence pair"):
   the first micro's assembler
   form counts replaced words, and re-wrapping the cheap-form sentence's
   lines would have replaced them; folded, the sentence reads "…read the
   evidence pair (ruled on the owner's delegation, 2026-12-20); a change
   that also moves markup, a style or a control SHALL owe the full form."
3. **The sibling scenario is ONE scenario** (the brief: "a sibling
   scenario"), its THEN carrying the transient exemption with its limit; a
   second scenario ("A transient removed is exempt") was considered and not
   written.
4. **The record's mechanics note** (the base's cell reds, so the arrival
   shot is taken before the cell asserts) is placed in the lane-worker's
   handoff alone, as the record places it ("for the briefs … not part of
   the law's text").
5. **The ledger is returned** (item 2 of this list): the master's file, not
   in the brief's list.
6. **The pins live in the lane's log script**, not a committed test: a pin
   over prose in Go would turn every later rewording into a Go change (the
   Dec 19 micro's decision 5, kept; the first micro's decision 7).
7. **The vocabulary gate** is run with the change folder added
   intent-to-add (`git add -N`), so the gate's own walk (`git ls-files`)
   reads the new files; nothing is staged beyond that marker and nothing
   committed.
