## MODIFIED Requirements

### Requirement: Focus does not grow the filter field

Focusing the filter field SHALL NOT change its height by itself: an empty
field SHALL be `--tor-control-h` tall at rest and focused, in the bar and in
the block layout, at every width. A field with no conditions SHALL reserve no
row for them. While the field is edited, its conditions and its text input
SHALL share the last line, and the field SHALL grow only when they do not fit
one line, by `--tor-filter-line` a line, to three lines at most in the bar
layout (`--tor-filter-max-h`) and to the block layout's five as before, then
scroll. In the bar layout that growth SHALL
happen in place, over what stands below, and SHALL NOT move the content under
the bar, except while the filter's own error line stands under it (the
requirement on the inline refusal). UNDER A COARSE POINTER (openspec
fix-touch-floors-rest, R7) a field WITH conditions SHALL be taller, so that
its conditions and verbs answer a finger: its lines 20 px apart, 46 at one
line (7 of it above the resting field and 7 below, so the first line does
not move) and 134 at three, without scrolling in the bar layout. An EMPTY
field SHALL stay `--tor-control-h` tall at rest and focused there too, and
what lies under the bar SHALL NOT move. A field holding a group is the one
exception to the three and five lines: the group's block puts its verbs over
its conditions, and under a coarse pointer the field MAY stand two fields'
height, 14 and five lines of 44 (298) before it scrolls, so the input row
covers none of the group's conditions.

#### Scenario: An empty field is focused
- **WHEN** the empty filter field on Test runs, Test cases, Defects, a test
  run's Tests tab and a board's Filter popover takes focus at 1440, 390 and
  360
- **THEN** its height reads 32 before and after, and the top of the content
  under it is the same number before and after; with the empty conditions row
  put back the height reads 60

#### Scenario: Conditions share the line with the input
- **WHEN** a Test runs field holding `verdict==failed` takes focus at 1440 and
  one holding three conditions takes focus at 390
- **THEN** the first stays 32 tall with the input beside the condition, the
  second is at most 88 tall and scrolls beyond that, and the list under the
  bar has not moved in either case; with the conditions given a full row of
  their own the first reads 60
- **AND** under a coarse pointer the first reads 46 and the second at most
  134 without scrolling, its first line where it stood, and the list under
  the bar has not moved; an empty field given the room of a full one reds
  the cell

#### Scenario: The field's lines under a finger
- **WHEN** a Test runs field holding three conditions takes focus at 390 with
  touch on
- **THEN** each condition's name and value answers a tap over 44 px tall, 20 px
  stand between the lines, the field does not scroll, and the list under it is
  where it was; with the 20 px dropped a value answers 24 tall and reds the cell

### Requirement: The one-height token law

Every inline item in the filter bar SHALL render at exactly the token
height (24px) and the bar at the control height (32px) at rest; a focused or
block field with conditions follows "Focus does not grow the filter
field" under a coarse pointer, enforced by a
component test across both themes and the composed-report scope.

#### Scenario: The and/or connector

- **WHEN** an and/or connector renders beside field and value chips
- **THEN** its height equals every other token (no line-box drift,
  app font, no italic)

## ADDED Requirements

### Requirement: A condition under a finger

Under `@media (pointer: coarse)`, in the filter bar on every surface, a condition's name SHALL
open the condition's card and a value SHALL do what it does today (a known list opens the
card, free text is edited in place), each answering a tap over 44 px tall, a value's button
filling its chip. The crosses inside a condition's chips and inside a
named filter's SHALL NOT be drawn; the condition's card SHALL offer "Remove condition",
drawn under a coarse pointer alone, which takes the condition out of the address, lets the
list read again and lands focus on the filter's input; a single value SHALL be unticked in
the card, as today.
Taking a condition's last value away in its card (its only value unticked, or "No value" switched off with
none ticked) SHALL take the condition out and close the card, under either pointer; a card whose condition
is gone SHALL write nothing more.
An unparsed condition's cross and a group's Ungroup and cross SHALL stay,
44 wide. The grips SHALL NOT be drawn in the bar; in the filter's dialog and the other block
fields they SHALL be drawn without a hover, 44 wide, with `touch-action: none`, so a finger's
drag reaches the drop; a group's block SHALL put its verbs on a first line and its conditions
under them. With a fine pointer the bar, its crosses and its grips SHALL be as today. The
bar at rest SHALL show what it shows today: at 390 one condition and "+1" for a filter of
two.

#### Scenario: The bar at rest under a finger
- **WHEN** the Defects, Test runs and Test cases lists render at 390 and 820 with touch on,
  a filter of two conditions in the address
- **THEN** the bar shows one condition and "+1" at 390 and two at 820, no cross and no grip
  is drawn in it, and the condition's name and value each answer 44 px tall; with a mouse
  the crosses are drawn and the bar shows the same conditions as at the tip; with the
  crosses drawn 44 wide the bar at 390 shows no condition and "+2", and reds the cell

#### Scenario: A condition is removed in its card
- **WHEN** a finger taps a condition's name at 390 with touch on, then "Remove condition"
- **THEN** the condition leaves the address, the list reads again with it gone, and focus
  stands on the filter's input; with a mouse the card shows no such verb; the verb drawn for
  every pointer reds the cell

#### Scenario: A condition is dragged by its grip
- **WHEN** in the filter's dialog at 390 with touch on a finger drags the first condition's
  grip behind the second
- **THEN** the pointer events reach the grip through twelve moves and a release, the drop
  zone lights, and the order in the address changes; on the tip the browser cancelled the
  gesture after one move; with `touch-action` dropped it does so again and reds the cell
