# ci-release Specification (delta)

## MODIFIED Requirements

### Requirement: The lane throughput budget

Findings of one class (one surface, one law, one tier) SHALL batch
into one change: one proposal and one spec with a section per item,
one implementation lane, one code review, and one UI review where the
change moves a pixel or an interaction. A batch SHALL name every item
it absorbs and every item it returns, and an item that outgrows its
batch SHALL return to the queue, never swell it. The full
committed-tree check SHALL run once per landing train, on the train's
final commit; each landing SHALL read its own focused cells at its
landing, and a fix round's re-check SHALL be the focused cells of the
files it touched and their mutants, then the train's check. Nothing
SHALL reach the demo before its train's check is green. A change that
provably moves no pixel (a test, a comment, a doc, a gate, a spec)
SHALL owe the code review alone, its proof a pixel-identical pair or
an empty diff under `web/src`, verified by the reviewer and never
taken from the lane's word alone.
THE SCREEN DECIDES (the owner's ruling of 2026-12-20): a change
that alters what a reader sees SHALL owe the UI review whatever file
produces the change; an empty diff under `web/src` SHALL be no proof
when the server's data moves a cell; and for such a change the UI
review MAY take the cheap form and read the evidence pair
(ruled on the owner's delegation, 2026-12-20); a change
that also moves markup, a style or a control SHALL owe the full form.
THE EVIDENCE PAIR SHALL be the lane's: the before built at the
change's base on `main`, the after at the reviewed tip, both shot by
ONE committed recipe (the surface's own journey cells, or the rig),
each side's log naming its commit and every shot's sha256; the
reviewer SHALL open every shot that differs, read axe and the
computed ratios where the data chooses a colour or a role, and build
a server only for a side it doubts. THE SCREEN REACHED DECIDES TOO: a
change that alters which screen a reader settles on, in any reachable
condition (a redirect's target, a route swapped, a state replacing a
state; inside a race, a failure or a role), SHALL owe the UI review
in its cheap form, its pair shot on arrival INSIDE that condition and
the journey cell that stages the condition asserting the screen
reached; an arrival shot byte-identical to the screen's reviewed shot
SHALL prove the reviewed screen arrived whole. A fix that only removes
a transient (a flash, a bounce, an error that heals) while the settled
screen is unchanged SHALL owe the code review alone, its cell asserting
the transient gone; replacing a wrong SETTLED screen SHALL NOT be that
exemption.
 A UI review SHALL read an evidence
rig's manifest (before and after pairs, axe, computed ratios) instead
of building its own servers wherever a rig exists. Claude (opus,
sonnet) SHALL be reserved for one batched confirmation per landed
train (one fresh context reading several approved changes: their
specs, their review records, their diffs), a contested ruling, a
disagreement between fallback rounds, and nothing else; the fallbacks
SHALL run first (GLM-5.4 for code, implementations and spec round 1;
GLM-5.3 for re-check rounds and UI reviews; GLM-5.3-flash for
mechanical folds and probes only), every fallback verdict marked
PRE-REVIEW and re-confirmed at the standing tiers. A spent model pool
SHALL be probed in its neighbouring pools with one request each
before any lane waits, and a per-minute request limit SHALL be met
with fewer lanes at once, a pause, and a reopen.
CLAUDE SHALL NEVER STAND IN FOR A GLM LANE (the owner's ruling of
2026-12-20): on a spent GLM pool the neighbouring GLM tiers SHALL be
probed, one request each, and otherwise the lane SHALL wait for the
reset, named in the ledger.

#### Scenario: Like items open as one change

- **WHEN** the queue holds findings of one class (one surface, one
  law, one tier)
- **THEN** they open as one change: one proposal, one spec with a
  section per item, one implementation lane, one code review, and one
  UI review where pixels move

#### Scenario: An item outgrows its batch

- **WHEN** an item grows past its batch's shape
- **THEN** it returns to the queue named, and the batch never swells

#### Scenario: One check per train

- **WHEN** a train's landings are ready in one quiet window
- **THEN** the full check runs once, on the train's final commit, and
  each landing has already read its own focused cells at its landing

#### Scenario: A fix round's re-check

- **WHEN** a fix round lands mid-train
- **THEN** its re-check is the focused cells of the files it touched
  and their mutants, then the train's check on the final commit

#### Scenario: Nothing ships before the train's check

- **WHEN** a train's check is not green
- **THEN** nothing in the train reaches the demo

#### Scenario: A no-pixel change owes the code review alone

- **WHEN** a change proves it moves no pixel: an empty diff under
  `web/src` or a pixel-identical pair
- **THEN** it owes the code review alone, the proof verified by the
  reviewer, never taken from the lane's word alone

#### Scenario: The UI review reads the rig

- **WHEN** an evidence rig exists for the surface under review
- **THEN** the UI review reads the rig's manifest (before and after
  pairs, axe, computed ratios) instead of building its own servers

#### Scenario: Claude's one confirmation

- **WHEN** a train lands
- **THEN** one fresh Claude context reads the approved changes' specs,
  review records and diffs as the train's batched confirmation of the
  fallback verdicts; Claude serves a contested ruling or a
  disagreement between fallback rounds otherwise, and nothing else

#### Scenario: A spent pool is probed before anyone waits

- **WHEN** a pool's five-hour quota is spent
- **THEN** its neighbouring pools are probed with one request each
  before any lane waits, and a per-minute request limit is met with
  fewer lanes at once, a pause, and a reopen

#### Scenario: The screen decides whether a UI review is owed

- **WHEN** a change alters what a reader sees and no file under
  `web/src` changes: the server's data moves a cell
- **THEN** the change owes the UI review whatever file produces the
  change, an empty diff under `web/src` is no proof, and the review
  may take the cheap form: it reads the evidence pair (before and
  after by one recipe, axe, the computed ratios) and builds no
  server of its own; the landing asks "what does the reader see
  differently?" before "does a pixel move?"

#### Scenario: The screen reached decides

- **WHEN** a change alters which screen a reader settles on in a
  reachable condition: a redirect's target, a route swapped, a state
  replacing a state; inside a race, a failure or a role
- **THEN** it owes the UI review in its cheap form: its pair is shot on
  arrival inside that condition, before at the base and after at the
  tip by the journey cell that stages the condition, and that cell
  asserts the screen reached; an arrival shot byte-identical to the
  screen's reviewed shot proves the reviewed screen arrived whole; a
  fix that only removes a transient (a flash, a bounce, an error that
  heals) while the settled screen is unchanged owes the code review
  alone instead, its cell asserting the transient gone, and a fix that
  replaces a wrong settled screen is never that exemption

#### Scenario: Claude never stands in for a GLM lane

- **WHEN** a GLM pool is spent and its neighbouring GLM tiers are
  probed with one request each
- **THEN** none answering, the lane waits for the reset, the wait
  named in the ledger, and Claude is not dispatched for the lane;
  Claude serves its batched confirmation, a contested ruling or a
  disagreement between fallback rounds, and nothing else
