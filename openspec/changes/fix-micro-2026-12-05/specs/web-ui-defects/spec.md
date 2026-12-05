## ADDED Requirements

### Requirement: The customs section's editors keep keyboard focus

The custom-patterns section's create editor SHALL open with focus on
its message field; its Cancel SHALL return focus to the New verb that
opened it; a landed create SHALL land focus on the created rule's Edit
in the main list, else on the New verb. The editor's delete confirm
SHALL return focus to the Delete verb that armed it on Cancel and on
Escape, and a confirmed delete SHALL land focus on the section's
toggle. When the verb a cancelled confirm strip would return to is
disabled or absent (the draft turned unsavable while the strip was
armed), the editor's message field SHALL take focus. Every focus return
named here SHALL leave the focused element inside its scroller's visible
box (scrolled to the nearest edge, instantly), so the keyboard's ring is
on screen. No path of the create editor, the edit editor or their
confirm strips SHALL leave focus on the body.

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
