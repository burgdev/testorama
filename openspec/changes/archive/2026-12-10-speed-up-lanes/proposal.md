# Proposal: speed-up-lanes

## Why

THE MASTER's DIAGNOSIS (2026-12-10, answered to the owner): about
eighty findings became forty-three landed changes in three days (the
Dec 8 to 10 wave, the ledger's own count at the forty-third's close),
and about thirty items remained queued — every change returning new
ones. Each change costs six to eight serial model steps by the
pipeline law: a spec, two or three spec rounds, an implementation, a
22-minute committed-tree check after every landing AND every fix
round, a code review, a UI review, fix rounds. The models themselves
are gated: Claude's weekly limit closed until Dec 13, and both
fallback profiles in use hit their five-hour quota the same morning.

THE OWNER's RULING (2026-12-10, VERBATIM): "Yes, do the lane speed up
changes. Make sure it is documented in the skill. Try to reduce
claude usage. If possible combine issues into one proposal/spec. We
need much better development speed with sinimilar quality and guard
rails .." (the owner's spelling kept).

(Provenance: the owner's words are the master's ledger entry of
2026-12-10, `openspec/FOLLOWUPS.md`, the beat "THE OWNER RULES THE
SPEED-UP"; the diagnosis is the same beat's three facts and one
fault.)

THE OWNER's FOUR LEVERS, each a law with its guard rail named (the
design refines the wording, keeps the substance): "combine issues
into one proposal/spec" → A16; "much better development speed" → A17
(one committed-tree check per landing train) and A18 (the UI review
owed where a pixel or an interaction moves, and only there); "try to
reduce claude usage" → A19 (Claude reserved); "make sure it is
documented in the skill" → the five lane skills carry the laws.
"sinimilar quality and guard rails" → the guard rails that do not
move, named in the design and kept.

## What changes

THE LAWS (A16 to A19, the owner's rulings of 2026-12-10; the final
wording is the design's R1 to R4, mirrored in AGENTS.md's lane laws
block):

- A16 LIKE ITEMS BATCH INTO ONE CHANGE.
- A17 ONE COMMITTED-TREE CHECK PER LANDING TRAIN.
- A18 THE UI REVIEW IS OWED WHERE A CHANGE MOVES A PIXEL OR AN
  INTERACTION.
- A19 CLAUDE IS RESERVED.
- THE GUARD RAILS THAT DO NOT MOVE, said so explicitly: pins with
  named mutants and reviews by mutation (A9); the fail-closed gates;
  the vocabulary, zones, validate and lint gates; the archive
  simulation; the two-round spec law for product code (A5); the
  ledger; implementers never land.
- TWO RULES OF THE MASTER's HAND (the lane-master skill, the day's
  lessons): a before is read from the parent operator (`<landing>^`),
  never named from recollection — no brief names a before by hash; a
  limit's scope is measured — one request on a neighbouring model
  pool before anyone waits on a quota.

THE EDITS (docs only; no server, no build; nothing under `web/src`):

- `AGENTS.md`: A16 to A19 in the lane laws block, the block's own
  style, ten lines or fewer each.
- `.agents/skills/lane-master/SKILL.md`: a new section, "The
  speed-up" — the batching, the train check, the no-pixel rule,
  Claude reserved, the quota and rate probes, the two rules of the
  master's hand.
- `.agents/skills/lane-worker/SKILL.md`: the batch implementation —
  one lane, a section per item, each item's own pins and focused
  cells.
- `.agents/skills/lane-spec-reviewer/SKILL.md`: a batch spec is
  reviewed as one — every item's acceptance present.
- `.agents/skills/lane-code-reviewer/SKILL.md`: the train check and
  the fix round's focused re-check; the no-pixel proof.
- `.agents/skills/lane-ui-reviewer/SKILL.md`: the manifest-led
  review; the no-pixel exemption; a before read from the parent.
- `openspec/changes/speed-up-lanes/`: this change — proposal, design,
  tasks, and ONE ADDED delta in `ci-release` (the precedent of
  add-compile-slot: a process law is a change with one delta, the
  docs reworded at its landing).

THE APPENDIX: the queue regrouped by class — eight changes where the
queue held about thirty-five items, every item's name verified
against the ledger and the archived changes (what landed is dropped,
named where it went; corrections to the master's list are marked).

## Impact

- Docs only, no code: this change moves no pixel (its own A18: an
  empty diff under `web/src`), so it owes the code review alone — one
  review — and lands as its own train's single change.
- The gates: `openspec validate speed-up-lanes --strict`; `bash
  scripts/check-vocabulary.sh`; `dev typos` at the recorded count 2;
  AGENTS.md's hard-rule count unchanged (nine); the design under 200
  lines (A4's law is 400).
- Nothing else: the gates' mechanics (the compile slot, the race
  slots), the evidence rig (its own change, add-ui-evidence-rig), and
  every queued item (each its own change under A16) are untouched.

## Appendix: the queue regrouped by class

Every item is verified against `openspec/FOLLOWUPS.md` and the
archived changes at the tip `d57309c5` (2026-12-10). The queue is
living: items return, and the master regroups by class before each
lane opens (A16).

(0) THE RED UNIT SPEC ON THE TIP — first item of the test batch (5):
`web/tests/intentTokenMigration.spec.ts`, a styleguide section's
`.sg-pill` reads a status hue without a ledger entry (red on the tip,
confirmed by the master; it sits outside the check's 48-file list,
which is why every landing check stayed green around it). The
ledger's `fix-tor-meta-line-intent-token`, raised to the front, is
absorbed here.

(1) fix-phone-tier-report-and-picker-defects: the Attachments tab's
preview below wide (1440 opens the plane; 820 and 390 open nothing —
the Defects tab change's class); the attach picker's panel 25 px past
the left edge at 390 (returned by the entity id lane); the filter
bar's plus verb by pointer (its mousedown flips the bar to editing
and the click lands on the bar — returned by the milestone picker's
UI review, P2, pre-existing TorFilter behaviour); the wide pane's
defect pager promising arrows and Esc (neither key acts there).
CORRECTION: the master's own queued sweep `audit-phone-panel-widths`
(P2: every phone-tier panel against the two grammars, the command
menu first) is this class's audit and joins the batch.

(2) fix-contrast-sites-3: `.pvt-setbase` on the dark hover fill (4.11
dark, under AA); the interactive chip's tail under AA when pressed
and its padding of 0 (one file); the Attach verb's label on the
cursor row 3.23 dark; the editor's active mode pill (the accent text
at 4.47 — the ledger's `fix-editor-active-mode-pill-contrast`, P2);
the compare target row's differs value (under AA in the light theme,
P2, pre-existing on both sides of the compare landing).

(3) fix-house-picker-models-2: the grouping and filter pickers' rows
as tab stops (4 of 10 and 11 of 17 tabbables); the grouping picker's
ArrowUp from nowhere (it takes the first row where the run switcher
and the milestone picker take the last: the house split, to rule);
the first-Escape law (with the inline save form's Escape); the
milestone picker's settle scroll (a candidate ruling: a deliberate
improvement over the house shape, to be recorded as such); the
picker's cursor not parked when the first row is linked (returned by
the entity id lane).

(4) fix-popover-engine-retake: the retake after a host-begun close
(the hidden panel with its layer retaken, the trigger dead until an
outside press or Escape — measure first, then the engine's own
change); the retake's landing on the panel (the engine's retake moves
focus to the bare panel one tick after the component re-asserted);
the popover hosts' shift audit; the TorPopover spec's spy leak.

(5) fix-test-mechanics-batch (eleven items; OPENED on GLM-5.3, its
spec in its lane's clone): the red spec first (item 0); the
twenty-six character-window pins (`fix-character-window-pins`, P3);
the journey's fixed waits (`fix-journey-fixed-waits`, P3); the
ds-runs-narrow flake (the two-line-rows cell,
`fix-ds-runs-narrow-two-line-flake`); the defectsPattern flake (once
in three family runs) and the seed's settling; the registry row-name
settle poll under load (its timeout or its step); the
mobileDefectsComments gate (confirm when no open defect WITH
OCCURRENCES exists); the entity id spec's one-word typing fix (the
props interface as a type alias, its tooling ignore comment landed);
the quick strip snap parity audit; the named card's group scope; the
earlier query deadline and touch-hover items (`fix-query-deadline`,
`fix-touch-hover-stick`).

(6) add-ui-evidence-rig (A18's rig: before and after pairs, axe,
computed ratios — the manifest a UI review reads instead of building
its own servers).

(7) fix-l21-cross-file-arm (G7 with its wording).

(8) fix-micro-2026-12-10 (A13's classes): the seventeen stale
scanner-cannot-see comments (7 under `web/src`, 9 under `web/tests`,
1 in `openspec/specs`, plus a wrapped variant); the fixtures file's
unpinned bracket strip (T1's one-line pin, with O1's no-ASCII-letter
ids and O2's MUTED_COLOR conjunct); the gate residuals' doc —
CORRECTION: no ledger line found at the tip; the master's brief names
it, so it stays, its citation owed at the micro's opening; the
micro's held five — CORRECTION: four remain (the spy leak LANDED as
`fix-run-switcher-spec-spy-leak`, 2026-12-09): the report-live cell's
serial position, the picker head's unreferenced id (dead markup), the
house python interpolation, the touch-floor aside's wording; the
justfile's TMPDIR fixed names — CORRECTION: ruled NOT micro on
2026-12-09 (`fix-justfile-tmpdir-fixed-names`, a spec'd change:
recipe behaviour in a shared file), so it stays its own change, not
this micro's; the rest the ledger holds (the polish list, the
docs-site pidfile paragraph's rotted citations, RegistryRow's two
citations held for a reading).

(9) CORRECTION (returned after the regrouping, at the forty-third
change's close): fix-defect-view-surface — a shared pick beyond the
Defects tab's sixty loaded rows hands on at reload; the intermittent
project-space redirect hang (Opening...) when a second alias
navigation interrupts resolution mid-boot; DefectView's dangling
separators and its scroll-less-looking error block (both hosts, its
own surface). The master regroups these with (1) or opens them as
their own class at the lane's opening.

Eight batches where the queue held about thirty-five items: (0) rides
(5); (6) and (7) stand alone; the rest batch by class; (9) is the
first return the regrouping already owes its place to.
