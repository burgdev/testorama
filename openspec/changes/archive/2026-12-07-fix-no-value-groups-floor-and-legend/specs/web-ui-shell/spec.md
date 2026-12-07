# web-ui-shell Specification (delta)

## MODIFIED Requirements

### Requirement: The no value group on the Test runs list

The grouped list SHALL render the no value group's head reading "no value" (the existing
head-label law for an empty value) in the muted text token, at the wide cell and at the
compact row; the raw reserved key SHALL stay on `data-group`, `aria-controls` and the
test ids. The head SHALL sit last among its level's siblings. On a PROPERTY level the
head SHALL carry a keyboard-reachable link, beside the expand toggle, that narrows the
list with `(key=='',key=isnull=true)` (the empty compare OR the key-absent compare; the
`=isnull=` spelling is the B3-02 ruling's); a LABEL level's head SHALL carry no link (a
label kind is not filter-addressable on testruns) and neither SHALL a valued head. On a
PROPERTY level the leaf fetch of an expanded no value group SHALL use the same predicate,
so the header's count SHALL equal the runs a viewer sees on expanding it; this holds for
numeric-typed keys too (the empty compare answers on every property kind). A LABEL
level's leaf expansion is out of scope (a pre-existing gap, deferred). An empty or NULL
builtin column value (`external_ref`) SHALL render the same way: "no value", muted, last. Status SHALL never be conveyed
by colour alone: the head is muted text that names itself.

The head's expand toggle and, where it renders, its link SHALL reach a hit area of at
least 44 by 44 at the compact row under a coarse pointer (390 with touch), as SHALL
every valued head's toggle: the controls' own boxes meet the floor, so no clipping
ancestor can take it away, and a tap 1px inside each edge of a control's 44 by 44
square lands on that control and activates it. A hit area SHALL be measured by where a
tap lands (`document.elementFromPoint`, then a real tap), never by a pseudo-element's
computed size: a clipping ancestor clips the hit and leaves the computed style
unchanged.

#### Scenario: The head reads "no value" and is muted

- **WHEN** the list groups a project by `PLATFORM` where 31 of 43 testruns carry no
  value
- **THEN** the last head reads "no value" in the muted text token at 1440 and at 390,
  with `data-group` carrying the raw key

#### Scenario: The head sits last

- **WHEN** the no value group holds more testruns than some valued group
- **THEN** its head still renders after every valued head at its level

#### Scenario: The link narrows to the group's runs

- **WHEN** the link on the `PLATFORM` no value head is activated
- **THEN** the list's filter gains `(PLATFORM=='',PLATFORM=isnull=true)` and the rows
  shown are exactly the group's testruns

#### Scenario: The expansion reconciles with the header

- **WHEN** the `PLATFORM` no value group's head reads 31 and is expanded
- **THEN** the leaf fetch answers exactly 31 rows (the same OR predicate), page for page

#### Scenario: A label level's head has no link

- **WHEN** the list groups by `label.env` and the no value head renders
- **THEN** the head renders muted and last with the expand toggle alone, and no link
  renders on any valued head either

#### Scenario: A numeric property's no value group expands

- **WHEN** the list groups by `build_order` and the no value head is expanded or its link
  activated
- **THEN** the rows shown are exactly the group's testruns, with no error

#### Scenario: The empty run ref reads as no value

- **WHEN** the list groups by `external_ref` and some testruns carry none
- **THEN** their head reads "no value" in the muted text token and sits last

#### Scenario: The head's controls reach 44 by 44 at 390 with touch

- **WHEN** the list groups a project by a property at 390 on a touch screen and the no
  value head renders its toggle and its link
- **THEN** for each control the points walked out from its centre while they still
  resolve to it span at least 44 by 44, a tap 1px inside the toggle's top edge expands
  the group, a tap 1px inside the link's bottom edge narrows the list, and a valued
  head's toggle measures at least 44 by 44 the same way

#### Scenario: A clipped hit extension is seen as too small

- **WHEN** a head's control keeps a 44px hit extension only as a pseudo-element that an
  ancestor clips (a 26px title part with `overflow: hidden`)
- **THEN** the measure reads the smaller hit area (44 by 26) and a tap at the edge of
  the 44 by 44 square misses the control; a computed size of 44 fools no measure
