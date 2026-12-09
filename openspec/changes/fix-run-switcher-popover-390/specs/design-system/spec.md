# design-system Specification (delta)

## MODIFIED Requirements

### Requirement: Law L38, one popover engine

Law L38 (`web/tests/designSystemLaw.spec.ts`) SHALL flag every
`<NPopover` or `<n-popover` tag in a `.vue` file under `web/src`
outside `web/src/components/ui/`: one violation per tag, named by file
and line. L38 SHALL sit in the ratchet loop (`LAW_IDS`: L1 to L25, L37,
L38) with EMPTY known lists on every slice and no waiver. The six raw
sites in `components/dashboards/**` (the board's More, a variable's
values, the ad hoc filter, the time range, the widget palette, New
dashboard) SHALL render through `TorPopover`. `NDropdown` SHALL stay
outside L38.

THE ENGINE OWNS ITS ROOM. A popover's panel SHALL render inside the
positioning wrapper its follower places (the `.v-binder-follower-content`
element, placed by vueuc through its own `transform` at every placement),
and the WRAPPER's box, not the panel's paint alone, SHALL stay inside the
viewport: the document's width follows the wrapper's box, so a wrapper left
at its trigger's edge while its panel shifts away overhangs the page (a
390px viewport reading 470 wide, the bottom tab bar lifted off the bottom).
Where a panel carries `shiftIntoView`, the shift `measureShift` reads SHALL
land on THE WRAPPER, as the individual `translate` property (never
`transform`, which the follower rewrites at every placement), in the frame
the first placed box is read, and the panel SHALL carry no translate of its
own; the wrapper outlives the panel (the follower keeps it mounted once
shown), so the shift SHALL be cleared from the wrapper when the panel
unmounts and only then (`A shifted card paints in place` times it and
keeps it through the exit fade). With a panel open, the page SHALL NOT
grow wider than its viewport:
`document.documentElement.scrollWidth` SHALL equal the viewport's width on
a page clean at rest, read from the context, never from `window.innerWidth`,
which grows with the page.
THE FLIP IS THE FOLLOWER's; THE ROOM IS THE ENGINE's. The follower's own
`flip` mirrors a placement whose room falls short and leaves the mirrored
panel where it lands (a `bottom-start` trigger right of the viewport's
centre becomes `bottom-end`: the panel's right edge on the trigger's, its
left edge past the viewport), and vueuc's `internalShift`, the one slide
it offers, is wired by no Naive popover: the flip SHALL never be read as
room-keeping. The shift `measureShift` reads SHALL bring BOTH edges to the
gutter, the right first and then the left, whichever the follower left
outside; the prop is the host's to pass (`web/styleguide/TorPopover.md`'s
`shiftIntoView` row), and the scenario below reads every host that passes
it.

#### Scenario: A raw popover outside ui/ is caught

- **WHEN** a component outside `components/ui/` ships an `<NPopover`
  or `<n-popover` tag
- **THEN** the law gate fails naming the file and the line, and no
  known list may take it

#### Scenario: The engine itself passes

- **WHEN** the gate runs after this change
- **THEN** `TorPopover.vue` is the only file under `web/src` with an
  `<NPopover` tag, L38 reads the corpus with no violation, its known
  lists and waivers are empty, and `LAW_IDS` is L1 to L25, L37 and L38

#### Scenario: An open panel never widens the page

- **WHEN** a 390px viewport with a coarse pointer opens, from its
  right-hand trigger, each of these panels that carry `shiftIntoView` in
  turn (today `TorGroupByPicker`: a chip's picker on the board's filter bar
  and on the Test runs list, the add-level picker on the Cases list and on
  the Defects registry; and `RunSwitcher`, the report trail's switcher,
  whose flipped placement overhangs the LEFT edge where the others
  overhang the right) and a frame sampler reads the document, the wrapper,
  the panel and `BottomBar` from before each open through the panel's own
  Esc, then alike at 360 on the board's filter bar, the Cases list and the
  report trail

- **THEN** in every frame with a width `document.documentElement.scrollWidth`
  equals the viewport's width, the wrapper's box lies wholly inside the
  viewport at the 8px gutter with the panel's box inside it, the wrapper
  carries the shift and the panel none of its own, every closing frame
  keeps it, and `BottomBar` reads its rest box (its bottom edge at the
  viewport's bottom); a page scroll while the panel is open (the follower
  re-places the wrapper) keeps it inside; where the shift is left on the
  panel alone or written as `transform`, the document reads wider and the
  bar leaves its box
