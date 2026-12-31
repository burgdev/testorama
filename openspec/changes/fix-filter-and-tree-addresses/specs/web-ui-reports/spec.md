## ADDED Requirements

### Requirement: The report tree asks only for levels its parent lists

The report tree SHALL ask for a group's level only after the fresh answer
of that group's parent lists the group, whenever it re-reads its levels (a
filter change, a live wave, a remount). A group the filter dropped SHALL NOT
be requested. Where the parent's answer failed, or was cut at the level's cap, the rows a live wave still holds for that parent stand in for it.

#### Scenario: A filter drops an open group

- **WHEN** groups are open at two depths and a filter drops one at each
- **THEN** no request names a dropped group, and the groups that remain
  stay open with their rows re-read
