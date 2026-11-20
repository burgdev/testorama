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

SPACE BOUND (owner ruling 2026-11-09, verbatim: "We dont need space
wide runs and dashboards, but virtual projects are space bound"): the
create/edit surfaces SHALL constrain a virtual project's members to
ONE space. The write-path server validation of the binding (members
share a space, existing cross-space rows grandfathered until their
next write) has landed (the server half of this change); the wire
shape of the writes stays UNCHANGED (name, members, predicate,
position: no space field is invented: the binding is derived
server-side from the members and stamped on the rows).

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



### Requirement: The web member picker is space-first

The virtual-project create/edit surface (Settings, global scope) SHALL
require a SPACE selection before any member can be picked, and the
member picker's options SHALL be exactly the chosen space's real
projects: no project of another space, no ungrouped project, and no
virtual project is ever offered. Switching the space SHALL drop from
the draft every member the new space cannot hold, and members of the
edited virtual project that fall outside the chosen space SHALL be
named (never silently discarded); a member id no longer in the
projects listing SHALL read as `deleted project <id>`, never a bare
id, and the save SHALL PUT only the in-space member ids. The editor
SHALL wait for the projects listing before opening an edit or create
(an empty member index SHALL NOT preselect a space from it): until
it loads the actions stay disabled with a loading note.
Client-side validation SHALL refuse a save with no space or no
member before any write leaves the browser.

#### Scenario: Cross-space assembly is impossible

- **WHEN** an admin opens the member picker after choosing the Payments space
- **THEN** the offered projects are exactly Payments' real projects, and no interaction with the picker can select a Shop or ungrouped project

#### Scenario: Switching the space prunes the draft

- **WHEN** two members of one space are picked and the admin switches the space selector to another space
- **THEN** both members leave the draft, and a save requires re-picking members of the new space

#### Scenario: Grandfathered mixed set edited

- **WHEN** an admin edits a virtual project whose members span several spaces
- **THEN** no space is preselected, and after picking one the members outside it are listed by name as dropped on save

#### Scenario: Deleted member named honestly, dropped on save

- **WHEN** an admin edits a virtual project whose known members prove one space but whose list also carries an id the projects listing no longer has
- **THEN** the space preselects, the gone member reads `deleted project <id>` in the outside list, and the save PUTs only the in-space member ids

#### Scenario: The editor waits for the member world

- **WHEN** the projects listing has not loaded yet and the admin clicks New or Edit
- **THEN** the action is disabled with a loading note; once the listing lands the editor opens with the space preselected (never a space-less start from an empty index)



### Requirement: The space binding is displayed honestly

Every surface that lists or edits a virtual project SHALL show its
space binding, taken from the WIRE FIELD first: the virtual-project
wire rows (the admin CRUD rows and the public projects listing)
carry spaceId/spaceName (stamped on every write, re-stamped when a
member moves), and a stamped field IS the binding: it SHALL NOT be
re-derived from members and 'Mixed' SHALL NOT override a stamp (a
stamped empty value means ungrouped). Only when the field is absent
SHALL the space be DERIVED from the member projects (old-server
tolerance): all members in one space SHALL read as that space's name;
members across several spaces (or a space member plus an ungrouped
member) SHALL read as Mixed (this fallback path ONLY); no member in
any space SHALL read as No space. The projects overview cards and
list rows SHALL keep the `(view)` marker for virtual projects and add
the binding; a stamped public-listing row SHALL show its space to
every viewer (no admin reach needed). Where the viewer cannot know
(no field, and no admin reach for the member ids), the space SHALL be
absent, never guessed.

#### Scenario: One-space view on the overview

- **WHEN** an admin opens the projects overview and a virtual project's members all sit in the Payments space
- **THEN** its card carries the (view) marker and the Payments space

#### Scenario: Mixed view on the overview

- **WHEN** an unstamped virtual project's members span two spaces (grandfathered) and the viewer derives them via the admin plane
- **THEN** its card carries the (view) marker and the Mixed label

#### Scenario: No derivation, no invention

- **WHEN** a viewer without admin reach opens the projects overview and a listing row carries no space field
- **THEN** virtual project cards carry the (view) marker and NO space label (nothing is fabricated)

#### Scenario: A stamp binds, full stop

- **WHEN** a virtual-project row carries spaceId/spaceName, even when the viewer's project index cannot resolve a single member (all deleted)
- **THEN** every surface reads that space from the field, the public listing shows it to viewers without admin reach, and no member-derived guess (Mixed included) overrides it



### Requirement: Scope-set resolution for project-keyed reads
Reads that key rows by project but cannot host the WHERE seam's compiled predicate SHALL
resolve through the scope's project id set: `[project]` for a real project, the EFFECTIVE
member set for a virtual one (resolved live at every read — dynamic membership by
construction: a member added or removed changes the view on the next request, with in-
process cache invalidation on the mutation making it immediate on the serving node). This
law SHALL cover:

- the failure-reason census' first-occurrence probe (the `since`/
  `sinceRun` fields walk every member's results; a NON-member's
  earlier occurrence is never the answer);
- the defect-grouped results tree's confirmed links (a member
  project's defects group under the virtual URL exactly as under the
  real one; a defect outside the member set never groups);
- the RSQL typed-property registry (the typed semantics of the
  aggregate view are the UNION of the members' confirmed
  property_keys, first-wins in stored member order — a key typed
  differently in two members keeps the earlier member's type, never a
  mix, and no key silently degrades to text comparison under a
  virtual URL);
- the synthesis report endpoints (report status and per-result
  attachments): when the URL project is a virtual id, the synthesis
  SHALL key on the run's REAL member project (resolved after the
  visibility gate proved the run viewable — the resolution redirects
  the build, never the access; a virtual-store failure on that path
  fails closed 503 like the query seam).


#### Scenario: Failure census across members

- **WHEN** a failure key's earliest occurrence lives in member A and the queried run lives in member B of the same virtual project, while an even earlier occurrence lives in a non-member project
- **THEN** the census through the virtual URL reports member A's occurrence as `since`/`sinceRun`, never the non-member's

#### Scenario: Defect tree through the virtual URL

- **WHEN** a member run's results carry confirmed-defect links in their (member) project and the tree is requested with group=defect through the virtual URL
- **THEN** the defect groups render exactly as under the real member URL, and a defect owned by a non-member project leaves its result a defectless leaf

#### Scenario: Typed filter semantics survive the virtual URL

- **WHEN** member A confirms `build.number` as int with runs carrying 10 and 9, and the filter `build.number=gt=9` runs through the virtual URL
- **THEN** only the 10-run matches (numeric semantics held — a text comparison would match nothing, since '10' sorts before '9')

#### Scenario: Report status through the virtual URL

- **WHEN** a viewer opens a member run's report-status endpoint under the virtual project's URL
- **THEN** the endpoint answers the run's synthesis (the mode envelope), byte-equivalent to the real member URL — not a 404 from a virtual-id project equality; a run outside the member set stays the honest 404

#### Scenario: Removing a member drops its runs immediately

- **WHEN** an admin PUTs a smaller member list and the same viewer re-reads the virtual project's run list
- **THEN** the removed member's runs are gone from the list on that very read, and its runs answer 404 through the virtual URL while the remaining members keep serving
