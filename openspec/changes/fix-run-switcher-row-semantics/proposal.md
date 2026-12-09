# Fix the run switcher's row semantics: the active row's time text clears AA in the dark theme, the listbox role sits on the list, and an option is named by its row

## Why

THREE FINDINGS, ONE COMPONENT (`web/src/components/report/RunSwitcher.vue`),
all pre-existing, all on the panel the predecessor's UI review measured
with the switcher open: the opus UI review of `fix-run-switcher-popover-390`
(2026-12-09, `_work/briefs/ui-review-fix-run-switcher-popover-390.opus.md`:
axe over the page with the switcher open, tags wcag2a/aa and wcag21a/aa, in
both themes, on a list that held one row, the active one). The master's
ruling (the ledger at `0a42b5f9`): "the three findings are a NEW CHANGE, not
a fix round on an approved one".

U1 (P1), verbatim: "In the dark theme the active row's time, `.rs-when`
("6m ago", `--color-text-muted` `#a2afae`), reads 3.67 on the row's
composite `#465050` (axe `color-contrast`; my token math gives 3.68). It is
the live word's sibling on the same first-seen row, at the same 13 px. This
change brings the live word to AA, but the row still has one word under 4.5
in dark. The fix is one rule, in the same component, after `.rs-when`:
`.rs-opt.active .rs-when { color: var(--color-text-secondary); }` This gives
4.57 dark (`#b8c2c1` on `#465050`) and 6.37 light (`#46514f` on `#dfe3e3`;
today's light muted is 4.74)." Its cause (design 1): the time text is the
muted tier on every row, and the row's hover fill is the pair the
muted-on-fill law (design-system's L21) forbids, at a site the law's
scanner cannot see (the fill arrives through a `:class` binding).

U2 (P2), verbatim: "axe `aria-required-children` (critical) on
`.tor-pop[role=listbox]`: the listbox holds the quick-filter combobox, the
inner listbox and the scope `button`. The role belongs on the inner list,
not on the popover card (`TorPopover` `kind="listbox"` as `RunSwitcher`
mounts it)." Its cause (design 2): the primitive puts `kind` on the panel
as its role, and the switcher mounted the one kind whose panel must be
the listbox alone.

U3 (P2), verbatim: "axe `label-content-name-mismatch` (serious) on the
active `role=option` `li`: its `aria-label` omits text the row shows (2.5.3
Label in Name)." On the review's page the list held one row, the active one;
the `aria-label` sits on every option, so every option carried it (design
3). A synthetic reproduction on the installed engine (Chromium 156,
axe-core 4.14.1; design 3) confirms the three findings on the tip's shape
and clears them on the fix's: the names and axe verdicts the pins read are
measured, not inferred.

## What Changes

- **U1, one rule.** `.rs-opt.active .rs-when { color:
  var(--color-text-secondary); }` with its comment (design 1): 4.57 dark
  on the page's composite (4.56 by the gate's unrounded one) where the
  muted tier read 3.67, and 6.37 light (4.74 before: unlike the live
  word's, the light computed colour moves a step). No token sheet is
  edited; the plain rows keep the muted tier; the row's fill, the title,
  the chips and the marks stay as they are. - **U2, one attribute.**
  `kind="dialog"` on the switcher's `TorPopover` (design 2): the panel is
  a named dialog holding the quick filter, the list and the footer; the
  inner list already carries `role="listbox"` and its name, and nothing
  moves to it; the trigger's `aria-haspopup` reads `dialog`. By the
  engine's keyboard contract a Tab from the trigger of the open panel now
  enters it (rare by construction; pinned; the UI review walks it). -
  **U3, one attribute leaves.** The option's `aria-label` (design 3): an
  option is named by its content, the row's words space-joined by the
  engine (the archived picker's law). - **The pins (design 4):** U1 by the
  contrast gate's walk (the live-word walk's measurer: the active row's
  time text per theme, red before at 3.67 in dark, green after) and its
  source law; U2 and U3 by unit cells on the real engine (the roles and
  names after open, the trigger's Tab; no naming attribute on any option)
  and by a journey's axe scan over the open panel at every impact level
  (both themes at 390 with touch) with Chromium's accessible name read
  for every option. - **The mutants:** the rule dropped (U1: dark 3.67);
  the `listbox` kind mounted again (U2: the roles, two listboxes, the
  critical finding); the old name put back (U3: the attribute, no option
  found by its row's words, the serious finding). - **The journey's
  scroll step:** RULED left as it is and queued (design 8). - **Spec:**
  ONE MODIFIED requirement (below), cut from the block as the
  predecessor's OPEN delta leaves it. - **Docs:** none falsified (design
  6). - **No token, wire, grammar, migration, primitive or engine
  change.** Not breaking.

## Capabilities

### New Capabilities

(None.)

### Modified Capabilities

- `web-ui-reports`: ONE requirement, MODIFIED.
  - "Run context in nav" (the switcher's own): the block AS THE
    PREDECESSOR'S OPEN DELTA LEAVES IT (`fix-run-switcher-popover-390`
    landed its code at `3ba676a6` and is not archived at HEAD `0a42b5f9`:
    the main spec still reads the five lines; the delta's block, byte for
    byte, is this change's base) plus two paragraphs and five scenarios:
    THE ACTIVE ROW's TIME TEXT READS THE SECONDARY TEXT TIER (on the
    active row the time text reads `--color-text-secondary`, never the
    muted tier: the muted-on-fill law at a site its scanner cannot see;
    at least 4.5:1 in both themes, 4.57 dark and 6.37 light on the page's
    composite, 4.56 and 6.37 by the gate's unrounded one, 3.67 and 4.74
    before) and THE PANEL IS A DIALOG, THE LIST IS THE LISTBOX, AN OPTION
    IS NAMED BY ITS ROW (the popover mounts the engine's `dialog` kind;
    the `listbox` role sits on the inner list alone under its own name;
    every option is named by its content and carries neither `aria-label`
    nor `aria-labelledby`); the scenarios "The time text on the active
    row in the dark theme", "The gate measures the active row's time
    text", "The open panel's roles in the unit tier", "An option is named
    by its row" and "The open panel under axe", each naming its mutant.
- NOT MODIFIED, and why: "A live word reads the accent text pair" (the
  time text is on every row, live or finished: it is not a live word, and
  that requirement's law and count enumerate the three live rules: design
  1 rules its home); `design-system` (no law's text moves: the keyboard
  contract holds for every kind as written and Law L38 is the engine's
  room; the MISSING sentence, with the two other hosts that break it
  today, is routed to the master with its exact text: designs 2 and 5).

## Impact

- **Code (by symbol; four zones, design 6):** Z1
`web/src/components/report/RunSwitcher.vue` (U1's `.rs-opt.active .rs-when`
rule and comment; U2's `kind`; U3's `:aria-label` off the option; one
clause of the header comment); Z2 `web/tests/reportV3RunSwitcher.spec.ts`
(U2's and U3's unit cells; the standing `aria-haspopup` assertion moved to
`dialog`); Z3 `web/tests/statusContrast.spec.ts` (U1's site through the
live-word measurer and its source law); Z4 `web/tests/journey/` (the scan
and the name read, in a file of the implementer's choosing).
`TorPopover.vue`, `TorGroupByPicker.vue`, `brand.css`, `tokens.css`,
`web/tests/designLaw/*` and the styleguide untouched;
`ds-runs-narrow.e2e.ts` is the picker body inset's zone while that lane
runs (read and mirrored, never edited); `assertPanelInsideGutter`'s scroll
step unedited (design 8). - **Pins and mutants (design 4):** seven pins;
the mutants that red them named per pin. - **Docs:** none ride (design 6).
- **Found on the way, flagged to the master, NOT absorbed (design 5):**
two more muted words on the same active row (`.rs-mark-base`,
`.rs-mark-hidden`: 3.67 in dark, the fold being the one declaration's
selector list); the other two `kind="listbox"` hosts
(`ResultDefectLinks.vue`, `MilestoneCombobox.vue`); the design-system
sentence on what a kind means; L21's template arm blind to `:class`
fills; the predecessor's Law L38 scroll clause, unexercisable on the
report page. - **The order:** the predecessor's archive (its 7.5) lands
first, or this change's block is re-cut at its landing (tasks 7.2). No
zone overlaps the picker body inset's (in implementation).

## Deferred

QUEUED BY RULING, never dropped (design 8): THE PREDECESSOR's JOURNEY
SCROLL STEP. The master's wording: "The journey's scroll step on freshly
created empty testruns (the review's note: it may scroll nothing): RULE
whether this change strengthens it (a seeded run with content at 390x520,
as the reviewer did) or leaves it (queued)." The review's note (N2): "The
live report does not scroll at 390x844 on the demo seed, so the scroll
check needs a shorter viewport or more results. The implementer's journey
`scroll` leg on its empty `rsp390-*` testruns may also be a no-op." RULED:
left as it is. To make it honest is the journey battery's own law ("A
journey waits on a stable fact": poll the scroll position, state the row
count that makes the scroll possible) and asks for a content-bearing
testrun, a viewport whose pane overflows and, for Law L38's re-placement,
the bare mount: a small change of its own, behind this one.
