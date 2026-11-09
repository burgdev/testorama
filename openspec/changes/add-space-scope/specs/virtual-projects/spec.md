# Virtual projects spec delta (add-space-scope)

## MODIFIED Requirements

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
next write) is the server half of this change and lands separately;
until it lands the wire shape of the writes is UNCHANGED (name,
members, predicate, position: no space field is invented).

#### Scenario: Virtual-of-virtual refused

- **WHEN** an admin creates a virtual project whose member list names another virtual project id
- **THEN** the write refuses with an error naming the virtual member id

#### Scenario: Bad predicate refused at write time

- **WHEN** an admin saves a virtual project whose predicate does not parse as testRun RSQL
- **THEN** the write refuses with the parse error, and no row is stored

## ADDED Requirements

### Requirement: The web member picker is space-first

The virtual-project create/edit surface (Settings, global scope) SHALL
require a SPACE selection before any member can be picked, and the
member picker's options SHALL be exactly the chosen space's real
projects: no project of another space, no ungrouped project, and no
virtual project is ever offered. Switching the space SHALL drop from
the draft every member the new space cannot hold, and members of the
edited virtual project that fall outside the chosen space SHALL be
named (never silently discarded). Client-side validation SHALL refuse
a save with no space or no member before any write leaves the browser.

#### Scenario: Cross-space assembly is impossible

- **WHEN** an admin opens the member picker after choosing the Payments space
- **THEN** the offered projects are exactly Payments' real projects, and no interaction with the picker can select a Shop or ungrouped project

#### Scenario: Switching the space prunes the draft

- **WHEN** two members of one space are picked and the admin switches the space selector to another space
- **THEN** both members leave the draft, and a save requires re-picking members of the new space

#### Scenario: Grandfathered mixed set edited

- **WHEN** an admin edits a virtual project whose members span several spaces
- **THEN** no space is preselected, and after picking one the members outside it are listed by name as dropped on save

### Requirement: The space binding is displayed honestly

Every surface that lists or edits a virtual project SHALL show its
space binding, DERIVED from the member projects until the server
carries a space field on the virtual-project wire: all members in one
space SHALL read as that space's name; members across several spaces
(or a space member plus an ungrouped member) SHALL read as Mixed; no
member in any space SHALL read as No space. The projects overview
cards and list rows SHALL keep the `(view)` marker for virtual
projects and add the derived space. Where the viewer cannot derive
(the listing row carries only the member count; the member ids need
the admin plane), the space SHALL be absent, never guessed.

#### Scenario: One-space view on the overview

- **WHEN** an admin opens the projects overview and a virtual project's members all sit in the Payments space
- **THEN** its card carries the (view) marker and the Payments space

#### Scenario: Mixed view on the overview

- **WHEN** a virtual project's members span two spaces (grandfathered)
- **THEN** its card carries the (view) marker and the Mixed label

#### Scenario: No derivation, no invention

- **WHEN** a viewer without admin reach opens the projects overview
- **THEN** virtual project cards carry the (view) marker and NO space label (nothing is fabricated)
