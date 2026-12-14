# Proposal: fix-micro-2026-12-05 (the UI half)

## Why

The owner's ruling A13 (2026-12-03): comment, doc, citation and config
fixes queue into one daily micro-change: one spec as a list, one lane,
one review, one landing. His standing ruling of 2026-12-05, verbatim:
"Make sure we can finish everything today". These five UI items were
routed to this change by the ledger (`openspec/FOLLOWUPS.md`), each
with the record that found it. This is the UI half; the tooling half
is another lane's lineage (the master merges the two lists).

## What changes (the list)

1. THE INVISIBLE RING ON EIGHT FILLED PRIMARIES (the plugin rules' UI
   review, round 6, Q1;
   `_work/briefs/ui-review-plugin-supplied-rules.round6.md`).
   `tor-ring-inset` turns the global halo OFF and paints the ring
   INSIDE the border box in `--color-focus-ring`; the primary button's
   fill is that token (light: `--color-intent-primary-bg` and
   `--color-focus-ring` are both teal-600), so a focused
   `tor-btn primary tor-ring-inset` shows nothing at all. Eight verbs
   ship so: `DetectorsSection.vue` (New detector),
   `DetectorActivateDialog.vue` (Activate detector),
   `DetectorEditor.vue` (Save), `DetectionPolicyChain.vue` (Add
   plugin), `DetectionPolicyForm.vue` (Rewrite, Stop overriding, the
   rewrite confirm) and `DetectionPolicyActiveTypes.vue` (Add plugin).
   The class goes (as `52a6bcdb` did for the customs editor's main
   verb) and a law, L37, forbids the pairing (the ratchet lists stay
   EMPTY: a law, not an entry).
2. THE CREATE EDITOR DROPS FOCUS TO THE BODY (Q2, the same record).
   Enter on "New standalone pattern" opens the editor with focus on
   the body; its Cancel leaves it there. The item-8 law applies: the
   message field takes focus on open, New takes it back on Cancel.
3. THE DELETE STRIP'S RETURN AND THE FALLBACK (sonnet's code review,
   round 6, N1 and N2;
   `_work/briefs/code-review-plugin-supplied-rules.round6.md`). The
   delete confirm's return to Delete and the section toggle's focus
   after a confirmed delete are stated (the plugin rules' design 9,
   entry 6) but unpinned: both are pinned. `cancelStrip` aims at a
   commit verb that can be `disabled` (a draft turned unsavable while
   its strip was armed): `focus()` on a disabled button is a no-op and
   focus falls to the body; the message field takes it instead.
4. THE LEGEND OVER THE AXIS LABEL AT 390 (the report head's UI review,
   P2-2; `_work/briefs/ui-review-report-anatomy.round1.md`). In the
   run-summary sheet the five verdict words wrap inside the ~300px
   trend body and "unknown" paints over the plot's top y-axis label.
   The trend carries no legend at the compact tier.
5. THE BUILD STAMP IN THE VISUAL BASELINES (the anatomy closeout's
   R2). The nav's build line and Settings' UI build stamp change with
   every build (`sha · HH:MM`); both go into `SHARED_MASKS`. Measured,
   the stamp alone kept two of the twelve keyViews cells red and the
   mask's box turns every cell that shows the rail: the twelve refresh
   (the report cells among them; design 5).

## Out of scope (the ledger only)

The compact frame's measured 108.1 px as a token (P2-1); the zone-P
outer-margin question (R1).

## Impact

Web only: eight class attributes, two components, one chart option,
the law gate and its fixtures, the visual helpers and the twelve keyViews baselines,
three doc lines. No API, no migration.
