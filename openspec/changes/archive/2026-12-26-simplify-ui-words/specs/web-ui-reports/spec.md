## MODIFIED Requirements

### Requirement: Keep forever in the report's actions menu
The report's 3-dot menu SHALL offer the retention pin beside the Hide item,
gated by the caller's principal: "Keep forever" on an unpinned run (one click,
no dialog — granting the sweep's protection needs no confirmation) and "Stop
keeping forever…" on a pinned run (an explicit confirmation dialog whose copy
names the consequence: cleanup can delete what is past its keep time, and sooner over quota). The
menu item's label SHALL carry the state (the Hide item's own grammar — no
checkbox, no pressed state), and the dialog SHALL be the primitive's (the
hide family's shape: transient, a title question, a body naming that
deletion and the way back, Cancel and the action button). Both
verbs SHALL post the run's pin and unpin routes with a reason naming the
surface, answer a toast on success (the pin naming the exemption, the unpin
naming the next cleanup), and refetch the run; an error renders through the
house error path. The control SHALL render only for a principal whose own
profile carries `testruns:write` on the run's project (admins and the
auth=none anonymous-admin inherit; the server's 403 stays the final word on
every click) — hidden, never disabled, for a reader without it. The pinned
state SHALL show on the report's sub row as a pinned tag (the pin glyph and
the word "pinned", a title sentence naming the exemption and the quota law)
in the hidden tag's own form, ungated. The report's live consumer SHALL treat
the run's pin and unpin events as a refresh of the run.

#### Scenario: Pin is one click and the state shows
- **WHEN** a principal with the run write scope opens an unpinned run's menu and picks Keep forever
- **THEN** the POST fires with the reason, the toast names the exemption, the refetched run's sub row shows the pinned tag, and the menu item reads Stop keeping forever… on reopen; an item that ignores the run's pinned state, a hard-coded label, reds the cell

#### Scenario: Unpin confirms and names the cleanup
- **WHEN** the same principal picks Stop keeping forever… on a pinned run
- **THEN** the confirmation dialog opens with the title question and the body naming what cleanup can delete, Cancel leaves the run pinned, and confirming posts the unpin, toasts that the next cleanup includes the run and clears the tag; a one-click unpin with no dialog reds the cell

#### Scenario: The permission's two states
- **WHEN** the same report renders for a principal whose profile carries the run write scope on the project, and for one whose does not
- **THEN** the menu offers the item to the first and not the second (hidden, never disabled), and the sub row's tag shows for both (the state is data, not an action); an ungated item reds the cell

#### Scenario: An open view follows the pin events
- **WHEN** another principal pins or unpins the run while its report is open
- **THEN** the run's pin or unpin event on the stream refreshes the report, and the tag and the item's label follow without a manual reload; a consumer that ignores the events reds the cell

## ADDED Requirements

### Requirement: Keeping a run forever is said in the verb's own words
The words around "Keep forever" SHALL use the verb and the word "cleanup", and
SHALL NOT say "retention sweep", "ladder", "tier" or "TTL". Keeping a run SHALL
answer "Kept forever: cleanup will skip this run". Ending it SHALL answer "No
longer kept forever: the next cleanup includes this run". The confirmation SHALL
still name the consequence, a deletion, and the way back. The pinned tag of the
report and the pinned chip of the runs list SHALL carry one tooltip, "Kept
forever: cleanup skips this run. Its files still count toward the quota.", and
keep the word "pinned".

#### Scenario: A run is kept
- **WHEN** a reader with the right picks Keep forever
- **THEN** the toast reads "Kept forever: cleanup will skip this run" and the
  pinned tag's tooltip is the same sentence the runs list's chip carries; the
  quota half dropped in either place reds the cell

#### Scenario: Keeping it ends
- **WHEN** the reader picks Stop keeping forever…
- **THEN** the dialog reads "Cleanup can delete this run's data once it is past
  its keep time, or sooner if storage is over quota. Choose Keep forever again to
  protect it."; a dialog that does not name the deletion reds the cell
