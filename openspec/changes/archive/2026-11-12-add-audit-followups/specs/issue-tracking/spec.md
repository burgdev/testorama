# issue-tracking spec delta: org-scoped def resolution (add-audit-followups)

## MODIFIED Requirements

### Requirement: Tracker definition layering

Tracker definitions layer a SHALL deployment-owned file layer over per-org
API rows; by-name resolution MUST walk the CALLER's effective layer
(the file layer plus the caller org's API rows). A tracker name owned
by another org MUST be indistinguishable from a nonexistent one on
every org-scoped surface (no cross-org existence oracle). The
deployment's file layer remains visible to every org by design, and
the operator's instance scope ("") sees all rows.

#### Scenario: Foreign tracker name on the issue-create route

- **WHEN** a tenant names a tracker that exists only in another org's
  API layer
- **THEN** the response is the same no-leak 404 (tracker-not-found,
  name-normalized byte-identity with a nonexistent name) while a
  same-org def that exists but does not serve the project keeps the
  honest 409

### Requirement: Tracker adapter sync

The tracker plane reacts SHALL to defect events and inbound webhooks through
the applicable definitions; adoption of an unlinked issue is by the
body marker. Effect-bearing resolution MUST be org-bounded: the
webhook lane's name resolution stays instance-wide (the public mount
has no caller org; trackers.name is a global primary key and the HMAC
signature over the def's own secret is the auth), but MARKER ADOPTION
MUST be gated to the def's owning org — an API-layer tracker adopts
only defects in its own org; file-layer defs (the deployment-wide
operator layer) adopt across orgs. The job lane (create/comment/close)
MUST resolve the def inside the DEFECT's org (defect → project → org):
a foreign def — including a name freed by delete and re-created by
another org — MUST refuse as if the definition was removed, never act
with the foreign def's credentials.

#### Scenario: Forged marker cannot hijack adoption

- **WHEN** untrusted defect text (title, failure message) embeds a defect marker
- **THEN** the rendered issue body still carries this defect's exact appended marker
  and adoption resolves to the last marker in the body — never the forged one

#### Scenario: Foreign-org marker is not adopted

- **WHEN** a validly-signed webhook from an API-layer tracker carries a
  body marker naming a defect in another org
- **THEN** the event is acknowledged as not-ours (applied=false, no
  link row, no state drive); the same marker naming a defect in the
  tracker's own org is adopted

#### Scenario: Freed tracker name cannot pick up a queued job

- **WHEN** a queued tracker job's named definition is deleted and the
  name is re-created by another org before the job runs
- **THEN** the job fails closed with the removal refusal and the
  foreign tracker endpoint is never called
