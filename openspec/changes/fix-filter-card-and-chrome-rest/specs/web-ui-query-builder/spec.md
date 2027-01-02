## ADDED Requirements

### Requirement: An open condition card follows its condition

While a condition's card is open, any edit made in the same filter bar SHALL leave the card on the same
condition, wherever the edit has moved it: a connector switched, a condition moved by its grip, a group made or
undone, another condition or value taken out. Every verb of the card SHALL act on that condition and on no other.
Of two equal conditions the card SHALL keep its own. The card SHALL show what its condition holds: a value taken
out or edited in the bar SHALL change in the card too, and the card's next change SHALL NOT bring the old value
back.

When its condition is gone, or the filter is replaced from outside the bar, the card SHALL close and write
nothing. Where the filter is the page's address the card SHALL close when the address changes, as today.

#### Scenario: A connector beside the card

- **WHEN** in the filter's dialog, at 390 with touch on and at 1440 with a mouse, the filter is
  `verdict==failed,branch==main,branch==dev`, the card of `branch==main` is open, the reader switches the first
  "or" and then uses the card to take its condition out or to change it
- **THEN** `branch==main` is the condition that changes and `branch==dev` stands; the card kept on its old place
  reds the cell

#### Scenario: A move, an Ungroup and a cross beside the card

- **WHEN** with a card open another condition is moved before its condition by the grip, a group before it is
  ungrouped, or a condition before it is removed by its cross
- **THEN** the card's next change lands on its own condition each time

#### Scenario: A value crossed out under its own card

- **WHEN** the card of `branch=in=(main,dev)` is open, the reader takes `main` out by its cross and then adds `x`
  in the card
- **THEN** the condition holds `dev` and `x`; the ticks kept from the opening bring `main` back and red the cell

#### Scenario: The condition is gone

- **WHEN** the card's condition is removed by its own cross or with its group, or the host replaces the filter
- **THEN** the card closes and the filter is written by nothing else
