# Fix the popover's overflow Tab trap: a scroller the platform focuses is a step of the panel's Tab order

## Why

ONE FINDING, PRE-EXISTING (P1), in the popover engine
(`web/src/components/ui/TorPopover.vue`) and outside the zones of the
change whose re-confirmation found it: F1 of the opus re-confirmation of
`fix-run-switcher-row-semantics` (2026-12-09,
`_work/briefs/ui-reconfirmation-fix-run-switcher-row-semantics-opus.md`);
the ledger opened this spec lane at `193ccef6`.

F1, verbatim: "When the switcher's list overflows, Chromium makes the
scrolling `ul.rs-list` keyboard-focusable. Tab from the quick filter then
lands on the `UL`. That element is not in the engine's tabbables
(`TorPopover.vue` `tabbablesIn` / `isTabbable`: the selector matches
`[tabindex]` and the UL has none). So `onPanelKeydown` treats it as "a
non-tabbable child" (K3). The next Tab closes the panel and leaves to
the element after the trigger (`user-chip`). The scope toggle and
`TorLoadMore` can no longer be reached by Tab, and Shift+Tab from the UL
closes to the trigger (K4). Measured on the All-runs list at 1440 (346 px
scroll height in 320 px), both themes. At 390 the same six rows fit
(320/320), so the walk reaches the scope there. Any project with more
runs overflows at every width. It is pre-existing: the diff
`3843da9c^..3843da9c` touches neither `TorPopover`'s Tab handling nor the
list's height, and `kind` does not reach `onPanelKeydown`. Oracle: the
grouping picker's `ul#tgp-list` has the same shape and likely the same
defect (not measured). The fix belongs in the engine, so it is the
master's design-system call. Candidates: treat a focused scroller inside
the panel as a step in the panel's tab order, or put `tabindex="-1"` on
the hosts' inner lists (the combobox already scrolls them through
`aria-activedescendant`)."

The cause (design 1), measured and cited: the HTML Standard counts the
scrollable regions of rendered, non-inert elements among its focusable
areas and leaves the Tab order to the user agent; Chromium (since 132)
puts a scroll container in the Tab order when it carries no `tabindex`
and holds no keyboard-focusable descendant. The engine's control selector
cannot see that stop, and `onPanelKeydown` reads the focused list as "a
non-tabbable child", the arm meant for a roving menu's item.

## What Changes

- **THE LAW (design 3).** While a popover is pinned, a Tab or Shift+Tab
  keydown whose target is a child of the panel that carries no
  `tabindex`, is a scroll container with scrollable overflow and is not
  one of the panel's tabbable controls is a STEP: the key is not
  intercepted while a tabbable control of the panel follows it (Tab) or
  precedes it (Shift+Tab); with none on that side, K3 or K4 applies. The
  step is read from the event's own target: the platform put focus there,
  so it has answered for its engine, and an engine that makes no scroller
  a stop (Safari) walks exactly as today.
- **The engine (design 3):** in `TorPopover.vue` one reader beside
  `tabbablesIn`, its use in `onPanelKeydown`, and the header's K3 and K4
  wording. Nothing else moves: a roving menu's item still leaves; the
  entry (`focusPanelStart`) and the landing (`tabbableAfterTrigger`) count
  controls alone; an explicit `tabindex` keeps the author's word (`-1`
  never a step, `0` a control). The step wears the global focus ring and
  nothing of its own; its keys are the platform's scrolling keys.
- **The pins (design 4):** the journey's walk on the switcher's
  overflowing list, forward and backward, at 1440 in both themes and at
  390 with touch where it overflows too, the overflow read before each
  walk; the unit cells on the contract's fixture with a planted scroller
  (the step between controls, trailing, leading, opted out with
  `tabindex="-1"`, fitting, beside a menu's item; the entry and the
  landing unmoved); the grouping picker's walk as a guard; the ring as
  the UI pair.
- **The mutants:** the step rule dropped (the journey's forward cell
  closes at the list; the unit's step cell closes with the controls
  after it unreached); the step made to continue always (the trailing and
  leading cells); the `tabindex` clause dropped; the overflow clause
  dropped; any focused child made a step (the menu's item); the step rule
  applied to the entry or the landing.
- **Spec:** ONE MODIFIED requirement (below), cut from the current main
  spec (`193ccef6`).
- **Docs:** `web/styleguide/TorPopover.md`'s K3 and K4 rows move with the
  change.
- **No token, wire, grammar, migration, host or CSS change.** Not
  breaking.

## Capabilities

### New Capabilities

(None.)

### Modified Capabilities

- `design-system`: ONE requirement, MODIFIED.
  - "The popover keyboard contract": the block AS THE MAIN SPEC READS IT
    (byte for byte this change's base) plus one paragraph, A SCROLLER THE
    PLATFORM FOCUSES IS A STEP (the platform's keyboard-focusable
    scroller, cited; the step read from the keydown's target; the key not
    intercepted while a control follows or precedes; the edges, the
    entry and the landing read among the controls; the house ring; the
    author's `tabindex`; the ARIA menu pattern kept), and five scenarios:
    "Tab from an overflowing list reaches the controls after it", "Shift+Tab
    from a control after the list walks back over it", "The step is read
    from the keydown's target, on the platform's terms", "The author's
    tabindex, a fitting scroller and a menu's item" and "The entry and the
    landing count controls alone", each naming its mutant.
- NOT MODIFIED, and why: "Run context in nav" (`web-ui-reports`: the
  switcher mounts no attribute and its walk is the engine's contract);
  Law L38 (the engine's room is not this change's); "Grouping levels are
  one primitive" (the picker's three scrollers each hold buttons: measured
  clear, none a platform stop); "One filter component, every surface"
  (`web-ui-query-builder`: the named card's own keyboard defect, found on
  the way, is another change's: design 5).

## Impact

- **Code (by symbol; four zones, design 7):** Z1
  `web/src/components/ui/TorPopover.vue` (the step reader; `onPanelKeydown`;
  the header's K3 and K4 wording); Z2 `web/tests/ui/TorPopover.spec.ts`
  (the contract's describe); Z3 `web/tests/journey/` (a file of the
  implementer's choosing); Z4 `web/styleguide/TorPopover.md`. Every host
  untouched (`RunSwitcher.vue`, `TorGroupByPicker.vue`, `TorFilter.vue`
  and the rest), `layers.ts`, `base.css`, `tokens.css`, `brand.css`,
  `web/tests/designLaw/*`, the styleguide section and its baselines. -
  **Pins and mutants (design 4):** eight pins; the mutants that red them
  named per pin.
- **Docs:** two rows of the engine's chapter ride with the change (rule
  5); no other line is falsified.
- **Found on the way, flagged to the master, NOT absorbed (design 5):**
  the named card cannot be walked by keyboard (P1, since
  `fix-run-view-filter-card-clipped`: its landing is a `tabindex="-1"`
  wrapper and Tab and Shift+Tab from it close the card); a host that lands
  focus on a `tabindex="-1"` wrapper generally; `ResultDefectLinks.vue`'s
  candidate list and `FacetMenu.vue`'s all-disabled menu (platform stops
  by reading, steps under this ruling, unmeasured); a panel whose only
  stop is a scroller; the grouping levels' `+` trigger not opening on
  ArrowDown.
- **The order:** `fix-listbox-hosts-kind` is ahead (in implementation)
  and adds one sentence to the same requirement and edits the same
  chapter's `kind` row; both blocks are pure additions to the same base,
  so it lands first and this block is re-cut after its sentence, this
  change's rows after its row (tasks 7.2).

## Deferred

NONE of this change's own. Design 5's findings are the master's to queue,
each with its measure.
