# web-ui-reports Specification

## ADDED Requirements

### Requirement: Stage headers toggle their section, and the subtree tri-state rides its own control

The composed test detail's stage headers (Set up, Test body, Tear down) SHALL
be boolean toggles: one activation closes the section and one opens it,
for every stage and every stage shape (leaf-only, expandable roots only,
nested). A header SHALL NOT drive its stage's subtree tri-state. A stage
with at least one expandable node (a root row or a branch) SHALL render
beside its header exactly one separate ghost icon button that cycles the
stage's subtree (all, the first level and none, on through the cycle; on
a stage whose expandable nodes are all roots, all and none) and SHALL
never close the section (activated on a closed section, it opens it and applies its act, so the act is seen); a leaf-only stage, one with none, SHALL
render none. With the shared fixtures hidden, the guard SHALL read the
visible rows: a stage whose every expandable node is hidden SHALL render
none, and the ghost's act SHALL still reach every node. Opening
or closing a section SHALL write nothing to the per-result step store: the
store (each step's open state and the tri-state's memory) SHALL survive a
close and reopen and a switch to another result and back, and SHALL NOT be
written to local storage. The ghost SHALL be a sibling of the header,
never inside it; a native button with an accessible name that states its
act and the stage; its glyph SHALL name the act it performs next; its hit
area SHALL meet the 24 px floor on fine pointers and the 44 px floor on coarse ones. The stage defaults SHALL
stay as ruled (Set up and Tear down collapsed, the Test body open, the
first failure opening its stage), and a selection change SHALL still reset
the three section flags.

#### Scenario: A leaf-only Set up closes and reopens

- **WHEN** a result's Set up holds two leaf steps (no step with content)
  and the reader activates the Set up header three times
- **THEN** the section is closed at the start, open with its two leaf
  rows after the first activation, closed with no body after the second,
  and open again after the third

#### Scenario: Tear down is symmetric

- **WHEN** the reader activates a leaf-only Tear down header three times
- **THEN** the section alternates open, closed, open, exactly as Set up

#### Scenario: A leaf-only Test body closes and reopens

- **WHEN** the Test body's only step with a child carries an attachment
  and nothing else (a leaf: an attachment is not content), and the
  reader activates the Test body header twice
- **THEN** the section, open at the start, is closed after the first
  activation and open again after the second

#### Scenario: A nested stage closes on the first activation

- **WHEN** a stage open at the start holds a root with an expandable
  child and the reader activates its header once, then once more
- **THEN** the section is closed after the first activation (the body is
  gone) and open again after the second; no shape needs a third or
  fourth activation to close

#### Scenario: The ghost renders only for a stage with an expandable node

- **WHEN** one stage has no expandable node, another's are all roots,
  and a third holds a root with an expandable child
- **THEN** the leaf-only stage renders no subtree control, the other two
  render exactly one each, beside their headers, while the section is
  open and while it is closed; on the stage of roots only the ghost's
  first activation closes every root row and its second opens them

#### Scenario: The ghost on a closed section shows its act

- **WHEN** a nested stage's section is closed and the reader activates its ghost
- **THEN** the section opens with the ghost's named act applied, and a further
  activation cycles the subtree with the section still open

#### Scenario: The ghost cycles the subtree without closing the section

- **WHEN** the section of a nested stage is open and the reader
  activates the ghost twice
- **THEN** the whole subtree is open after the first activation and the
  first level only after the second, while the header's expanded state
  stays true; further activations continue the cycle with the section
  still open

#### Scenario: The close keeps the reader's place

- **WHEN** the reader opens a nested row by its own caret, closes the
  stage by its header and opens it again
- **THEN** the nested row is open again: the close wrote nothing to the
  store

#### Scenario: The store survives a result switch

- **WHEN** the reader toggles steps and the ghost on one result, selects
  another result and returns
- **THEN** the stage's section is back at its default, its steps are at
  the reader's place once opened, the ghost's cycle continues where it
  stood, and nothing was written to local storage

#### Scenario: The ghost is a sibling of the header

- **WHEN** a nested stage renders
- **THEN** the ghost is a child of the header row, never of the header
  button, and the header button holds no interactive descendant

#### Scenario: An untouched stage opens on the store's default

- **WHEN** a result's Test body fails first and its Tear down holds a
  nested step that fails too (the Tear down starts collapsed), and the
  reader opens Tear down by its header
- **THEN** the failed nested path is open: roots open and the failure
  revealed, the state a stage opened by the first-failure rule shows

#### Scenario: The ghost's glyph names the next act

- **WHEN** the ghost's next act is to open the whole subtree, or to
  close it, or to show the first level only
- **THEN** its glyph is the double chevron down, the double chevron up,
  or the single chevron in the act's direction (down when it opens the
  roots, up when it closes the nested rows) respectively, and it changes
  after each activation (on a stage whose expandable nodes are all roots, the single chevron down opens them and the single chevron up closes them); its name reads the act and the stage ("Collapse
  all steps in Test body")

#### Scenario: The stage defaults are unchanged

- **WHEN** a result opens with no failure in its setup or teardown, or
  with its first failed or broken step in Set up
- **THEN** Set up and Tear down start collapsed and the Test body open
  in the first case, and Set up starts expanded in the second, as
  before this change
