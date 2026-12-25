## MODIFIED Requirements

### Requirement: The registry's filter bar is three one-line rows

The registry's `TorFilterBar` SHALL hold three rows before the list at
every tier, pointer and pane width: the search row, the quick row and
the status strip, each ONE line (the strip's form: no wrap, a sideways
scroll; its edge fades only while it can scroll, by the owner's fade
ruling "Transition is only needed when I can scroll it": at the touch
tiers as before, and at the fine-pointer tiers only a strip that
overflows (openspec unify-defects-runs-look, the fifth ruling, RULED by the owner's word of 2026-12-07); the snap stays a touch-tier property; the owner's
M4 ruling stands for the status chips). The quick row's parts SHALL
read, in order, the sort trigger, the Group by control, Category and
Override, with no spacer. While the server refuses the filter, the bar's
refusal line stands in the search row under the field, and that row alone is
taller, by the line and by the edited field's second line (openspec
simplify-filter-field, "The inline refusal line carries its verbs and covers
nothing"). Below 1024 and on a coarse pointer the
select-all SHALL leave the quick row for the Select mode's bar, which
SHALL carry "All shown" at its start from zero selected, on EVERY host
that mounts the lane: the report's Defects tab SHALL pass the Select
mode, the same verb and bar as the Defects page's (openspec
unify-defects-runs-look, Q8 and its fix round's F1, RULED by the owner's word of 2026-12-07); from 1024 on a fine pointer the quick row SHALL keep
its select-all box at its start. On a fine pointer an overflowing
strip SHALL take a vertical wheel as its sideways scroll while it can
still scroll that way, and at its end SHALL pass the wheel to the
scroll container under the pointer (the lane's scroller at the wide
tiers, the page on a phone); a write that does not move the strip (at
the touch tier a snap container rounds the step back) IS that end, and
the wheel SHALL be passed on or forwarded, never swallowed, and a
forwarded wheel SHALL move its target in the wheel's own direction (a
wheel up moves it up); on a fine
pointer the strip SHALL scroll free at every width (no snap: a wheel
step moves it by its own pixels); it SHALL NOT
act where the strip cannot
scroll that way, touch a horizontal wheel, or add smooth scrolling,
and a focused control's scroll into view SHALL stay the browser's.

#### Scenario: a fine pointer at 640px or less

- **WHEN** the registry renders at 640 or 390 on a fine pointer and the
  viewer wheels down over an overflowing strip in 100px notches and in
  4px trackpad steps, then on past the strip's end

- **THEN** the strip scrolls free (no snap at a fine pointer): each
  step moves it by its own pixels, a 4px step 4px, until its end, where
  every later wheel moves the lane's scroller or the container under
  the pointer: no wheel leaves everything still while anything under
  the pointer can scroll

#### Scenario: a touch tier with a wheel

- **WHEN** the registry renders at 390 on a coarse pointer and a mouse
  wheels over an overflowing strip in a step its snap rounds back (4px
  at the strip's start, a notch from the last item's start)

- **THEN** that wheel moves the container under the pointer and none is
  swallowed: the strip never traps a wheel at any tier

#### Scenario: the 360px pane at 1440

- **WHEN** the registry renders in its default 360px pane on a fine
  pointer

- **THEN** the bar is three rows (search, quick, status), the quick row
  shows the sort trigger and the Group by control inside the pane, and
  the first defect row's top lies below the status row's bottom

#### Scenario: a phone

- **WHEN** the registry renders at 390 on a coarse pointer

- **THEN** the sort trigger's box lies inside the viewport, both
  strips are one line with a fade where they overflow, the quick row
  holds no select-all box, and pressing Select shows the bar with "All
  shown"

#### Scenario: the report's Defects tab on a phone

- **WHEN** the report's Defects tab renders at 390 on a coarse pointer

- **THEN** its Select verb renders with the tab's actions, its quick
  row holds no select-all box, and pressing Select shows the bar with
  "All shown"

#### Scenario: a strip that fits on a fine pointer

- **WHEN** the registry renders at 1440 on a fine pointer with a strip
  that fits its pane

- **THEN** that strip carries no `data-scroll` value and no edge fade,
  and one that overflows fades at the edge that holds more

#### Scenario: the wheel on a fine pointer

- **WHEN** the quick row overflows and the viewer wheels down over it

- **THEN** the strip scrolls sideways and the page does not, until the
  strip's end, where the page scrolls
