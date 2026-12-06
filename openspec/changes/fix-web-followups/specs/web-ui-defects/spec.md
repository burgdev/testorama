## MODIFIED Requirements

### Requirement: The customs section's editors keep keyboard focus

The custom-patterns section's create editor SHALL open with focus on
its message field; its Cancel SHALL return focus to the New verb that
opened it; a landed create SHALL land focus on the created rule's Edit
in the main list, else on the New verb. The editor's delete confirm
SHALL return focus to the Delete verb that armed it on Cancel and on
Escape, and a confirmed delete SHALL land focus on the section's
toggle. When the verb a cancelled confirm strip would return to is
disabled or absent (the draft turned unsavable while the strip was
armed), the editor's message field SHALL take focus.

When a proposal leaves the proposals group by a landed accept, focus
SHALL land on the Accept verb of the proposal that followed it in the
group's order, else on the accepted rule's Edit in the main list, else
on the section's toggle. A confirmed revoke SHALL land focus by the
same law (the revoked row is a tombstone with no verb of its own). The
revoke strip's Cancel, and Escape inside that strip, SHALL return
focus to the row's Revoke verb. Each of these returns, and the landed
create's fallback to the New verb, is a focus return named here.

A save confirmed under an armed strip and refused by the pair-dedup
409 SHALL land focus, once the strip has left the DOM, on the error's
own verb ("Show the existing pattern") when the refusal named the
existing row, else on the editor's message field.

Every focus return named here SHALL leave the focused element inside
its scroller's visible box (scrolled to the nearest edge, instantly),
so the keyboard's ring is on screen. No path of the create editor, the
edit editor, the accept editor, their confirm strips or the revoke
strip SHALL leave focus on the body.

#### Scenario: The create editor opens

- **WHEN** the New standalone pattern verb is activated by the
  keyboard
- **THEN** the editor is open and focus stands on its message regex
  field

#### Scenario: Cancel in the create editor

- **WHEN** the create editor's Cancel is activated
- **THEN** the editor is closed and focus stands on the New standalone
  pattern verb

#### Scenario: A landed create

- **WHEN** a create is confirmed and the list has re-read
- **THEN** focus stands on the created rule's Edit verb in the main
  list, or on the New verb when the list renders no Edit for it

#### Scenario: The else-New fallback is revealed

- **WHEN** a create lands and the re-read list renders no Edit verb
  for the created rule
- **THEN** the New verb holds focus and is scrolled into view to its
  nearest edge

#### Scenario: The return is in view

- **WHEN** the create editor's Cancel, or a landed create, returns focus after the editor's own height scrolled the section's head out of view (390 and 1440)
- **THEN** the focused verb is inside its scroller's visible box with its ring showing

#### Scenario: The delete confirm returns

- **WHEN** Delete arms the confirm strip and the strip's Cancel, or
  Escape inside it, is activated
- **THEN** the strip is closed and focus stands on the row editor's
  Delete verb

#### Scenario: A confirmed delete

- **WHEN** the delete confirm's verb is activated and the list has
  re-read without the row
- **THEN** focus stands on the section's toggle

#### Scenario: The verb went disabled under the strip

- **WHEN** the save confirm is armed and the draft returns to the
  row's own shape (not dirty; the checked answer not stale, so the
  strip stays armed and its verb is disabled), and the strip's Cancel
  is activated
- **THEN** focus stands on the editor's message regex field, not on
  the body

#### Scenario: The verbs stay enabled

- **WHEN** a strip's Cancel or Escape finds its verb enabled
- **THEN** that verb takes focus, as before this change

#### Scenario: The last proposal's accept lands on the accepted rule's Edit

- **WHEN** the group's only proposal is accepted and the list has
  re-read
- **THEN** the accepted rule's Edit verb in the main list holds focus
  and is scrolled into view to its nearest edge

#### Scenario: A lone proposal's confirmed revoke lands on the section's toggle

- **WHEN** the group's only proposal is revoked and confirmed, and the
  list has re-read with the row as a tombstone
- **THEN** the section's toggle holds focus and is scrolled into view
  to its nearest edge

#### Scenario: Cancel on the revoke strip reveals the Revoke verb

- **WHEN** the revoke strip's Cancel, or Escape inside it, is
  activated
- **THEN** the row's Revoke verb holds focus and is scrolled into
  view to its nearest edge

#### Scenario: A save refused by the dedup 409 lands on the error's verb

- **WHEN** the save confirm strip is armed, its verb is activated and
  the server answers the pair-dedup 409 naming the existing pattern
- **THEN** the strip is gone, the error reads the product copy with
  its verb, and "Show the existing pattern" holds focus, never the
  body

#### Scenario: A dedup 409 without a row id lands on the message field

- **WHEN** the same refusal answers without naming the existing row
- **THEN** the editor's message regex field holds focus, never the
  body

## ADDED Requirements

### Requirement: The registry's empty copy is the host's on an unfiltered pane

The registry lane (`RegistryLane`) SHALL keep its own copy for its
unfiltered empty state ("No defects yet" and its hint) and SHALL
accept from its host an optional replacement pair (a title and a
hint) that applies to that unfiltered state ALONE. Under any chip,
search, structured filter, category or override toggle the lane's
filtered-miss copy SHALL be its own, whatever the host passed. The
Defects page SHALL pass no pair; the report's Defects tab SHALL pass
the pair the report's requirement names. The hint SHALL be ONE
guidance sentence and the title and hint SHALL follow the copy laws
(sentence case, no em dash).

#### Scenario: The Defects page keeps the registry's copy

- **WHEN** the Defects page mounts the lane with an empty registry and
  nothing active
- **THEN** the empty state reads "No defects yet" with the registry's
  own hint

#### Scenario: A host pair on an unfiltered pane

- **WHEN** a host mounts the lane with a title and a hint and the
  registry is empty with nothing active
- **THEN** the empty state reads the host's title and hint

#### Scenario: A host pair never reaches a filtered miss

- **WHEN** a host passes a pair and the lane is empty under a search,
  a filter, a category or the override toggle
- **THEN** the empty state reads the lane's own filtered-miss copy
  ("No matching rows"), not the host's
