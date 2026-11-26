# fix-esc-sheet-guard: the Esc law made true, and the sheet's guard

## Why

Two design-system follow-ups from `openspec/FOLLOWUPS.md`, greenlit by
the owner ("3 do it"). The ledger's wording, carried verbatim:

> **The sheet's unsaved-changes guard** — TorSheet lacks the dirty-guard
> TorDialog carries; the authoring GUI chose the dialog for that reason.
> The guard belongs in the sheet as a design-system change every form
> inherits (the opus UX review's ruling).

> **The Esc-in-a-filled-text-field law** — `layers.ts`'s
> `escConsumedByTextInput` exception lets a text field WITH a value keep
> the first Esc "so it can clear itself" — but `TorInput` never clears on
> Esc, so in EVERY filled text field of ANY dialog, Esc does nothing
> (twice from a filled name field: nothing, the name not cleared). The
> exception's premise (the field handles Esc) is false for the house
> input. The fix belongs to the owner of `layers.ts` / §7.3: either
> TorInput gains the clear-on-Esc the exception assumes, or the exception
> narrows to fields that actually consume Esc.

## A record written after the landing

The implementation landed at `e9188f38` (18 files, from the lane's
isolated tree) BEFORE this spec, the fresh-context code review and the
opus UI review existed. That is the master's violation of the pipeline
law, recorded here rather than papered over: tasks 10 and 11 are the
owed reviews, run on the landed commit; a fix-first verdict gets its
fix round.

## What shipped

- **The exception became an explicit opt-in.** `data-tor-esc-self` (plus
  `escHeldByEntry`) on a text entry says "I handle Esc myself". A raw
  filled input, or any contenteditable without it, passes Esc to the
  stack at once. Named for the contract, not one implementation:
  `TorInput` clears, `TorCodeEditor` steps focus out.
- **`TorInput` did not exist** — every dialog used raw `<input>`s. It is
  now the T2 text-field primitive: a filled field clears on the first
  Esc (the model empties, `clear` fires, the live region says
  "Cleared"); an empty field's Esc is the stack's; never a consumed key
  or an IME's Esc; `:esc-clear="false"` opts out.
- **The sheet carries the dialog's dirty contract**: `dirty` /
  `dirtyLabel` / `discard`, the inline ask bar (`role="alertdialog"`,
  focus on Keep editing), interposed by Esc, mask tap, the ← Back row,
  the bottom sheet's ×, hardware Back and Forward.
- **What a Discard closes through**: a Back over a dirty URL-backed
  sheet (or a blocked Forward) closes by the REPLAYED traversal (the
  sheet emits no `close` — a host URL write would race the replay);
  everything else closes through the host. A precise probe,
  `dirtyAskReplayOwed`, separates owed from merely asked.
- **A decision reversed mid-lane, recorded**: narrowing `keys.ts`'s twin
  predicate regressed the fullscreen registry (its ad-hoc builder sits
  in a raw popover on no layer, and answers a different question: may a
  mode EXIT fire from a filled field). `keys.ts` is untouched; the
  distinction is documented in `layers.ts`.
- **A pre-existing defect fixed in passing (the master's ruling:
  accepted)**: the SECOND open of any `TorSheet` was inert. Closing
  nulled the teleport target, NDrawer parked its container on `<body>`,
  and the next open's `recomputeInert()` marked it. Two lines, pinned
  red-then-green.
- **Recorded, not touched**: `tests/defectsFrameV3.spec.ts` fails 16
  tests at pure HEAD (same lines) — ledgered.

Evidence: `_work/ds-followups/` (README, gates-isolated.log, A1–A6 and
B1–B5 screenshot sets both themes at 1440 and 390).
