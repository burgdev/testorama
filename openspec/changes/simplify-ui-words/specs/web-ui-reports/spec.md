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
- **THEN** the dialog reads "The next cleanup deletes whatever in this run is past
  its keep time. Choose Keep forever again before then to protect it."; a dialog
  that does not name the deletion reds the cell
