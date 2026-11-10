# Tasks

Rescoped by the owner ruling 2026-11-09 (verbatim, recorded in
proposal.md): 'We dont need space wide runs and dashboards, but
virtual projects are space bound'. The dashboards/metrics/exports
scope work of tasks 2-6 below is DROPPED (rejected by the ruling, not
deferred); the change delivers SPACE-BOUND VIRTUAL PROJECTS instead:
the web member-picker constraint + the binding display (this lane) and
the server write-path validation + wire field (a separate lane).

## Web half (this lane)

- [x] W1. The space-first member picker: the virtual-project
       create/edit surface (Settings, global scope, new section) with
       a space selector BEFORE members; the member options are exactly
       the chosen space's real projects (cross-space selection
       impossible in the UI); switching the space prunes the draft and
       names out-of-space members; client-side validation before any
       write (no invented space field on the wire)
- [x] W2. The binding display: the projects overview cards + list rows
       show virtual projects with the (view) marker and the space
       DERIVED from members (one space = its name; mixed = Mixed;
       none = No space); where the viewer cannot derive, the space is
       absent, never guessed (honest degradation until the server
       field lands)
- [x] W3. Docs: the how-to page carries the ruling + the picker;
       spec delta specs/virtual-projects/spec.md (MODIFIED read-only
       requirement + ADDED picker/display requirements)
- [x] W4. Gates: focused spec
       (web/tests/virtualProjectsSpaceBinding.spec.ts), full vitest
       suite, `just check` + `just lint`, vocabulary + token lint

## Server half (separate lane; the Go side conflicts with a running lane)

- [x] S1. Write-path validation: create/update refuse a member set
       that does not share exactly one space (existing cross-space
       virtual projects grandfathered; validated on next write)
- [x] S2. The space field on the wire: the virtual-project rows carry
       their space (listing + admin CRUD), so non-admin viewers see the
       binding without deriving it from member ids
- [x] S3. Server tests: the validation law + the wire field (end to
       end, race); openapi golden regenerated

### Review ledger (space-bound Go review, FIX-FIRST 2026-11-10,
### 1 must + 1 fold-worthy minor — both delivered in the fix lane)

- [x] MUST 1 — the 00039 backfill SQL had no test (nothing exercised
      the path ALREADY-STORED rows take; every write-path test stamps
      via the new code): delivered
      internal/db/migrations/virtual_project_space_backfill_test.go —
      seeds same-space (two rows, different spaces), mixed, ungrouped+
      spaced, all-ungrouped, and zero-member virtual projects at schema
      38 (direct inserts, pre-migration), applies 00039 alone, asserts
      the derivation law (same-space -> that space; mixed/null-mix/
      all-ungrouped/zero-member -> NULL); SQLite always, Postgres when
      docker is usable (both green).
- [x] Fold minor 1 — stale binding after a member moves space
      (AssignProject/UnassignProject changed projects.space_id without
      re-deriving the VP binding: reads served the OLD space id AND
      NAME until the next write, and the old name could reach a viewer
      who can no longer see that space): fixed via option (a) — the
      surgical re-stamp. internal/auth/spaces.go restampVirtualBindings
      (the 00039 derivation verbatim, scoped to the moved project's
      virtual projects) runs in both assign and unassign paths;
      TestVirtualProjectBindingFollowsMemberMove pins the immediate
      follow (diverging move -> binding empty; converging move -> the
      NEW space id+name on admin read and public listing; unassign
      likewise), and TestVirtualProjectSpaceGrandfathered now asserts
      the post-move binding is empty instead of the stale space. The
      read-side resolver TTL memo (middleware/query/SSE) converges
      within its 15s window — the same accepted cross-mutation
      staleness as every other write on that path; the admin CRUD and
      the public listing read the store directly and are immediate.
- [x] Minor 2 — member project deletions DO cascade (confirmed, no
      accepted-behavior carve-out needed): 00021 virtual_project_members
      carries project_id REFERENCES projects(id) ON DELETE CASCADE, so a
      deleted member project leaves no dangling member row to block a
      rename-only edit; the migration test probes it behaviorally
      (delete a member project -> zero dangling member rows), SQLite FK
      enforcement is ON (db.Open _pragma foreign_keys) and Postgres
      enforces natively.

### Review ledger (claude-sonnet, GREEN 2026-11-10, musts: none)

Survived mutation -> follow-ups (non-blocking), delivered by the
2026-11-10 close-out lane (web-side, with the wire re-point below):

- [x] Test the save-time memberValue narrowing: edit a VP whose known
      members prove one space but which also lists a deleted/unknown id;
      save; assert the PUT members contain only in-space ids (today the
      filter is correct but untested): delivered -
      web/tests/virtualProjectsSpaceBinding.spec.ts 'save narrows the
      members to the picked space: a deleted/unknown id never rides
      along (follow-up a)' edits vp_ghost (pay-api + pay-web prove
      Payments, 'ghost' is in no listing), asserts the space
      preselects, the member value already excludes the ghost, and
      the PUT body carries exactly ['pay-api', 'pay-web'].
- [x] outsideMembers falls back to the raw id for deleted projects -
      honest, but 'project was deleted' would read better than a bare
      id: delivered - VirtualProjectsSection memberLabel: an id the
      project index carries names the live project; one it does not
      reads `deleted project <id>` (never a bare id); pinned by
      '(follow-up b)' (the outside line reads 'deleted project ghost'
      exactly) and by the stamped-row test ('deleted project ghost1,
      deleted project ghost2').
- [x] openEdit before projects.items loads derives 'none' and starts
      space-less; safe but confusing - consider a loading guard:
      delivered - the editor now waits for the member world: while the
      projects listing has not loaded, New and every Edit stay disabled
      with a 'Loading projects' note (data-testid vp-projects-loading);
      '(follow-up c)' pins the deferred-listing race end to end (guard
      holds -> listing lands -> buttons unlock -> edit opens with the
      space preselected, never a 'none' start).

### Close-out lane (2026-11-10): the wire re-point

The space field is REAL on the wire now (Go 57c791a: spaceId/
spaceName on the admin CRUD rows and the public projects listing,
stamped on every write, re-stamped on member moves). The web side
re-pointed to it:

- [x] web/src/lib/vpSpace.ts vpSpaceOf: prefer the row's spaceId/
      spaceName when present (a stamp IS the binding; no
      member-derived mixed-guess ever overrides it: Mixed survives
      ONLY on the no-field fallback path, the old-server tolerance).
      deriveVpSpace keeps the pure member rule for that fallback.
- [x] VirtualProjectsSection: the space chips and the editor's space
      preselect read through vpSpaceOf (a stamped row binds even when
      no member resolves in the index).
- [x] DashboardView: the public listing row's own spaceId/spaceName
      shows on the cards/list subline with NO admin reach; unstamped
      rows fall back to the admin-list derivation (fetched only when
      such rows exist); no field + no admin reach stays honestly
      space-less.
- [x] Tests: vpSpaceOf unit laws (stamp wins over a would-be-mixed
      member set; stamp survives deleted members; no-field fallback,
      Mixed only there) + section/dashboard wiring; spec delta updated
      (the binding-display requirement now states the wire-first law;
      the picker requirement carries the deleted-member naming, the
      save narrowing and the loading guard).
