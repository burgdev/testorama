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

- [ ] S1. Write-path validation: create/update refuse a member set
       that does not share exactly one space (existing cross-space
       virtual projects grandfathered; validated on next write)
- [ ] S2. The space field on the wire: the virtual-project rows carry
       their space (listing + admin CRUD), so non-admin viewers see the
       binding without deriving it from member ids
- [ ] S3. Server tests: the validation law + the wire field (end to
       end, race); openapi golden regenerated

### Review ledger (claude-sonnet, GREEN 2026-11-10, musts: none)

Survived mutation -> follow-ups (non-blocking):
- [ ] Test the save-time memberValue narrowing: edit a VP whose known
      members prove one space but which also lists a deleted/unknown id;
      save; assert the PUT members contain only in-space ids (today the
      filter is correct but untested).
- [ ] outsideMembers falls back to the raw id for deleted projects -
      honest, but 'project was deleted' would read better than a bare id.
- [ ] openEdit before projects.items loads derives 'none' and starts
      space-less; safe but confusing - consider a loading guard.
