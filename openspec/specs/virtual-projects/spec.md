# virtual-projects Specification

## Purpose
TBD - created by archiving change add-virtual-projects. Update Purpose after archive.
## Requirements
### Requirement: Virtual projects as read-only member views

A virtual project SHALL be an admin-created instance-level object: a
name, an ordered list of member projects, an optional RSQL predicate
over the testRun grammar, and a display position. Its id SHALL be
minted with a `vp_` prefix (never colliding with caller-chosen project
ids). Creation, update and deletion SHALL be admin-plane actions
(`virtual-projects:write` scope; `read:*` SHALL NOT unlock them); a
member SHALL be accepted only when it names an existing REAL project
(virtual-of-virtual SHALL be refused with the cycle named), members
SHALL be deduplicated preserving order, and a predicate that does not
parse as testRun RSQL SHALL be refused at write time.

#### Scenario: Virtual-of-virtual refused

- **WHEN** an admin creates a virtual project whose member list names another virtual project id
- **THEN** the write refuses with an error naming the virtual member id

#### Scenario: Bad predicate refused at write time

- **WHEN** an admin saves a virtual project whose predicate does not parse as testRun RSQL
- **THEN** the write refuses with the parse error, and no row is stored

### Requirement: Reads resolve at the WHERE seam, composed per member row

Every project-scoped read on a virtual project id SHALL resolve to the
effective member set at the same WHERE seam the standing filters use:
`project_id IN (effective members) AND <virtual predicate>`, composed
with the caller's standing boundary PER MEMBER ROW — a member the
principal has no access to SHALL contribute nothing (excluded, never
unrestricted); an accessible member contributes its own standing
boundary. By construction the viewer SHALL see exactly the union of
what they may see in each member, narrowed by the virtual predicate.
Resolution failures SHALL fail closed (refuse the read, never degrade
to an unbounded or partially-bounded query); a zero-member effective
set SHALL answer empty. Counts and totals SHALL be computed post-AND
(the honest counts law: two viewers with different visibility see
different totals on the same virtual project).

#### Scenario: Per-member standing composition

- **WHEN** a viewer bounded to `label.platform==web` in member A and unbounded in member B reads a virtual project's run list
- **THEN** the list contains B's runs and only A's web runs, with totals computed over exactly that set

#### Scenario: No access to any member

- **WHEN** a principal with access to none of the members requests any virtual-project route
- **THEN** the answer is the no-leak 404, byte-identical to an unknown project

### Requirement: Slice-1 read surface set, writes refused with guidance

On a virtual project the served surface SHALL be exactly the read set:
testRun lists/groups/counts/CSV, run detail, results + results tree +
counts/CSV, cases list/history/counts/CSV, properties, facets,
suggestions, dashboards list/get (honestly empty — no dashboards exist
for the id), report links (run-keyed, boundary-checked), and SSE
`project.<vp>` topics fanned over the effective member topics. Every
other project-scoped surface SHALL refuse 400 `virtual-project-readonly`
with guidance naming the real-project path (uploads, triage, defects,
mutes, requirements, saved filters, settings, metrics, snapshots,
trackers, links, and every write). Rows SHALL render with their REAL
project id, and grouping by member SHALL be available (the registry
`group` key).

#### Scenario: Upload to a virtual project

- **WHEN** any principal POSTs results or an upload batch to a virtual project id
- **THEN** the response is 400 with guidance to upload to a member (real) project

#### Scenario: Triage queue on a virtual project

- **WHEN** a viewer opens the triage queue path under a virtual project id
- **THEN** the response is 400 `virtual-project-readonly` naming triage as a real-project surface

#### Scenario: Metrics and snapshots enumerated as bypassed

- **WHEN** a viewer requests metrics or a snapshot under a virtual project id
- **THEN** the response is the same 400 refusal (slice 1 enumerates them bypassed-honest: their query planes are not virtualized)

### Requirement: Partial-visibility audit

An admin-plane endpoint SHALL report, for one virtual project, the
effective member coverage per user and per group — which members each
sees and which they are missing (group roles and direct assignments
resolved per member project, the global-admin flag seeing all) — plus
the inverted per-member gap list (which users and groups cannot see
each member). This is the data behind the member and user/group
exclamation markers.

#### Scenario: Group sees only some members

- **WHEN** a group holds a role in members A and B of virtual project over {A, B, C}
- **THEN** the audit reports the group as seeing [A, B] and missing [C], and member C's gap list names the group

### Requirement: Projects list and identity

GET /api/v1/projects SHALL include virtual projects the principal can
see (access to at least one member), each carrying `kind: "virtual"`
and the count of members EFFECTIVE for that principal (never the full
membership — hidden member existence is not leaked to non-admins).

#### Scenario: Project-scoped key sees its slice

- **WHEN** a key scoped to project A lists projects and a virtual project spans A and B
- **THEN** the virtual project is listed with memberCount 1 (A only), and a virtual project spanning only B and C is absent

