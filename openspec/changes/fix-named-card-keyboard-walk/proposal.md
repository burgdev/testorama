# Fix the named card's keyboard walk: the named card is no menu

## Why

ONE FINDING, A REGRESSION (P1) of `fix-run-view-filter-card-clipped`
(landed 2026-12-09 at `80ab482f`, archived under
`openspec/changes/archive/2026-12-09-`). THE RECORD:
`fix-switcher-overflow-tab-trap`'s design, section 5, (a), verbatim:
"(a) THE NAMED CARD CANNOT BE WALKED BY KEYBOARD (P1, since
`fix-run-view-filter-card-clipped`). Its landing on open is the host's
wrapper `div.torf-pop.named[tabindex="-1"]`; Tab AND Shift+Tab from it
close the card (K3's and K4's non-tabbable-child arm), so its seven
controls (Edit expression, Rename, the three scope buttons, an icon
button, Remove) are reached by pointer alone. Measured on the tip and
under B2 (probe 7). The fix is the host's: land on the engine's panel
or on the first control. A change of its own." (The measure names the
seventh control: the quick-filter checkbox.)

The measure, on both trees (design 1). BEFORE the landing
(`649793b3`): Enter on the named token lands on the card's wrapper with
the house ring, Tab walks into the card (the expression block first
where the expression is long, then Edit expression, Rename, the scope
buttons, the checkbox, Remove from query) and on through the page with
the card open. NOW (`46a92390`): the same landing, now the engine
panel's child; Tab from it CLOSES the card and lands after the filter's
root; Shift+Tab from it CLOSES the card on the input. The engine's own
entry (Tab from the bar's last control) still lands on Edit
expression, but no keyboard path reaches the bar with the card open: by
keyboard alone none of the seven controls is reached. A click on the
card's words, then Tab: the same close.

The cause (design 2), measured and cited: the landing kept by the
morning's change outlives the engine's K2 on the wrapper, a
`tabindex="-1"` child of the panel; the engine's `onPanelKeydown` lists
the panel's tabbables, finds it at -1 and reads it as a roving menu's
item (the ARIA menu pattern: Tab leaves). The wrapper is a dialog's
content holding seven controls.

## What Changes

- **THE LAW (design 3).** THE NAMED CARD IS NO MENU. While it is open
  on a page surface, a forward Tab pressed on any part of the card that
  is no tabbable control of the card (the landing itself; the expression
  block where the platform makes that scrolling region
  keyboard-focusable) is left to
  the browser's own Tab walk and does not close the card: from the
  landing it rests on the expression block where the platform makes it
  a stop, otherwise on Edit expression, and every control is reached in
  turn to the last, whose Tab closes the card as from any panel's end.
  Shift+Tab from the landing and from any such part closes the card and
  returns focus to the bar's input, as from the first control.
- **The fix (design 3): in the filter's zone; the engine does not
  move.** One rule in `TorFilter.vue`'s `onPanelKeydown` (the wrapper's
  own binding, where the expand shortcut already rides): that keydown is
  stopped below the engine's panel, the technique the archived change
  used for the bar's guard. The landing, the wrapper's `tabindex`, the
  ring, the shortcut, the inline variant, K5's entry, K3 at the last
  control and K4 stay as they are.
- **The leading expression block (design 3.2; the master's note A):**
  ruled REACHED FROM THE LANDING, as before the morning's landing. A
  landing on the first control never reaches it; `tabindex="0"` makes it
  a stop that scrolls nothing when the expression fits; the engine's
  panel as the landing reaches it at four measured costs (no ring, the
  shortcut dead on the landing, the click on the words trapped, an order
  dependency on the sibling's step). The record's two host fixes were
  measured against the taken one.
- **The pins (design 4):** the journey's walk from the landing at 1440
  with a long and a short saved filter (the token present and the
  block's overflow or fit read before each walk), at 390 with a fine
  pointer; Shift+Tab and Escape from the landing; a click on the card's
  words then Tab; the unit cells on the wrapper and the block (reach,
  `defaultPrevented`, the card after the fade) with three guards (the
  landing's Shift+Tab, the last control's Tab, the picker's wrapper);
  the archived landing and shortcut pins kept on the named card; the
  landing's ring as the UI pair.
- **The mutants:** the rule dropped (the journey's first Tab closes the
  card; the unit's two forward cells close it); the rule covering the
  landing alone (the long walk closes at the block); the rule stretched
  to Shift+Tab, to the controls, to every panel (one guard each); the
  landing moved off the wrapper (the ring and the shortcut).
- **Spec:** ONE MODIFIED requirement (below), cut from the current main
  spec (`46a92390`).
- **Docs:** the block is the doc; no other line names the named card's
  keys.
- **No engine, token, wire, grammar, migration, host or CSS change.**
  Not breaking.

## Capabilities

### New Capabilities

(None.)

### Modified Capabilities

- `web-ui-query-builder`: ONE requirement, MODIFIED.
  - "One filter component, every surface": the block AS THE MAIN SPEC
    READS IT (byte for byte this change's base) plus one law, THE NAMED
    CARD SHALL BE WALKABLE BY KEYBOARD (the landing: the card's content
    wrapper with the house ring; the forward Tab from a non-control part
    left to the browser; the expression block then Edit expression; the
    controls in turn; Shift+Tab as from the first control; the engine's
    contract unmoved), and four scenarios: "The named card is walked by
    keyboard from its landing", "A click on the card's words, then Tab",
    "The card's step is the named card's and the forward key's alone"
    and "The landing keeps the ring and the expand shortcut", each
    naming its mutant.
- NOT MODIFIED, and why: design-system "The popover keyboard contract"
  (the engine does not move: K3's non-tabbable-child arm stays the ARIA
  menu pattern; `fix-switcher-overflow-tab-trap` owns that block's next edits;
  `fix-listbox-hosts-kind`, archived, owns none); web-ui-defects
  "Manual secondary defect links" (`ResultDefectLinks` lands on its
  search, a control: its candidate list is the sibling's finding (c));
  the compare surfaces (`FacetMenu` lands on its first checkbox: the
  sibling's finding (d)).

## Impact

- **Code (by symbol; four zones, design 8):** Z1
  `web/src/components/filter/TorFilter.vue` (`onPanelKeydown`: the named
  card's step, its condition and comment); Z2
  `web/tests/torFilter.spec.ts` (beside the landing cell); Z3
  `web/tests/journey/named-card-keyboard-walk.e2e.ts` (new); Z4 the
  spec block. `TorPopover.vue` untouched, `layers.ts`, `base.css`,
  `TorFilterPicker.vue`, `TorFilterValueStep.vue`, `web/styleguide/*`,
  `web/STYLEGUIDE.md`, `web/tests/designLaw/*` untouched.
- **Pins and mutants (design 4):** eight pins; the mutants that red
  them named per pin.
- **Docs:** the block (rule 5); no other line is falsified.
- **The kin hosts, by reading only (design 5):** `ResultDefectLinks`'
  candidate list and `FacetMenu`'s all-disabled menu land on a control
  or the engine's own panel: this defect is not theirs, their scrollers
  are the sibling's; by the sweep of the hosts' own script TorFilter's
  named wrapper is the only landing on a `tabindex="-1"` wrapper that
  holds tabbable controls.
- **Found on the way, flagged to the master, NOT absorbed (design 6):**
  at 390 a long expression's named token sits behind the bar's `+N`
  chip; the engine's panel paints no ring when keyboard-focused; the
  engine's two entries differ (K2 the panel, K5 the first control); the
  expression block wrapped only since the morning's landing; a token
  worn `edited` on a deep link.
- **The order:** after fix-filter-picker-empty-listbox (design 3.5): the
  same requirement block (re-cut at the landing) and torFilter.spec.ts
  (Z2 opens after its landing); the design-system block untouched; the
  rule composes with the sibling's step in either order.

## Deferred

NONE of this change's own. Design 6's findings are the master's to
queue, each with its measure.
