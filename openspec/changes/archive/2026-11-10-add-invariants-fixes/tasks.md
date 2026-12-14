# Tasks

- [x] 1. INV-1A: unify the upload-not-found refusal shape (same
       encoding across middleware + handler) + drop the ledger.
       Delivered: handleBatchStatus's miss 404 now emits the middleware's
       writeAuthErr encoding (map literal, json.Encoder — byte-identical
       including key order + trailing newline); the sweep's INV-1A ledger
       entry dropped for a strict foreign≡miss byte-identity guard
- [x] 2. INV-1B: auth-before-run-resolution on the 5 bare report
       mounts + drop the ledger. Delivered: viewerGuard split into
       viewerAuthenticate (the demand — 401/400 with no run dependency)
       + viewerProjectGate (org/isolation/scope after the run lookup) in
       routes_reports.go; the three resolving mounts (report viewer,
       result viewer, bare-attachment shell) demand auth BEFORE
       TestRunProjectID — the anonymous 401-vs-404 oracle closes; both
       sweep legs (anon + authed) now strict byte-identity guards
- [x] 3. INV-2A: standing boundary on the mutes list (the
       compileTestRunWhere seam) + drop the ledger. Delivered:
       triage.ListMutes composes visFragment with the new muteListTie
       (caseTie's shape against the list's `c` alias) into BOTH the
       count and the page query; the sweep's INV-2A ledger dropped for a
       strict hidden-absent + visible-present guard (session AND PAT —
       the StandingResolver's minter lane)
- [x] 4. INV-3A: projects in adminResources (or equivalent) + drop
       the ledger. Delivered the EQUIVALENT (the whole-resource add
       would break `read:*` → projects:read on the KindProjectList
       listing): scope.go's new globalOnlyScopes ({projects,write} — the
       only KindGlobal-only pair) makes grantsInEvery require explicit
       resource-matching grants, never a role wildcard — mirroring
       adminResources exactly; the property test's two INV-3A ledger
       entries dropped (strict property = the regression guard)
- [x] 5. Review (claude-sonnet GREEN 2026-11-10: all four invariants verified at HEAD with their strict guards; full auth + triage suites green)
