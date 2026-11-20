# security-invariants Specification

## ADDED Requirements

### Requirement: The webhook mapped lane is org-gated

A reused tracker name's webhook MUST NOT mutate the first org's
defects through surviving issue mappings.

#### Scenario: Name reuse

- **WHEN** org B registers a tracker name org A released, and org B's
  webhook receives an event for a mapping org A left behind
- **THEN** the mapped-link lane refuses the mutation

#### Scenario: The name dies with its mappings

- **WHEN** org A deletes a tracker (or an all-or-nothing replace drops
  the name) that carries live issue mappings
- **THEN** the mappings are removed in the same transaction that
  releases the name

### Requirement: Authz-deny rows carry the acting tenant

Every 403 the auth middleware answers MUST be audited with the
acting principal's tenant, so an org-bound admin's audit read shows
their own org's denied requests.

#### Scenario: Org-bound key denied

- **WHEN** an org-B key's request is denied (missing scope, star gate,
  origin gate, events-lane widening)
- **THEN** the authz.deny row is stamped with org B, never the default
  org fallback

### Requirement: SSE testRun topics are org-scoped

A testRun.<id> topic subscription MUST NOT stream a run outside the
subscriber's org — the project-topic law, extended to runs, covering
live frames and replay alike.

#### Scenario: Foreign-org run topic

- **WHEN** an unrestricted key bound to org A subscribes
  testrun.<id> for a run owned by org B (or for an id no run owns)
- **THEN** the subscription is refused with a uniform 404 that does
  not echo the id, and no frames stream

### Requirement: The text dictionaries carry a GC quota

The messages/traces dictionaries (content-addressed, global) MUST
reclaim rows whose last result reference died, at bounded per-pass
cost — the write side never grows an unreferenced plane.

#### Scenario: Last reference dies

- **WHEN** a dictionary row's every referencing test result is purged
  (the retention ladder) and a GC pass runs
- **THEN** the dictionary row (and its FTS index entry) is deleted,
  while referenced rows survive the same pass
