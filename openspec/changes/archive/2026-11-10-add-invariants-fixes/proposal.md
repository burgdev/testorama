# Add invariants fixes (INV-1A/1B/2A/3A from the sweeps)

## Why

add-security-invariants' sweeps found 4 live findings, each pinned as
a known-violation ledger (a new violation fails red; a fixed ledger
that stops reproducing fails red until dropped). This change fixes
them; each ledger drops on the fix landing.

## The findings

1. **INV-1A** (MED): `GET /api/v1/uploads/{id}` — ResolveUploadProject's
   refusal and the handler's batch-not-found differ by BYTES only
   (map vs struct encoding) — a batch-existence oracle. FIX: unify the
   refusal shape (same encoding, same body) across both paths.
2. **INV-1B** (MED): bare `/testruns/{run}/report*` + `/attachments/{hash}`
   (5 mounts) — run resolution precedes the auth demand:
   unauthenticated gets 401-vs-404; authenticated foreign principals
   get `project-not-found` naming the run's project vs the miss's
   `report-unavailable` — an existence + membership oracle on
   deterministic run ids. FIX: resolve auth BEFORE the run lookup on
   these mounts (the no-leak 404 covers both absent and foreign).
3. **INV-2A** (MED): `GET /projects/{p}/mutes` — triage.ListMutes
   applies NO standing boundary (the run-3 fix bounded the write
   plane only). Bounded viewers see hidden-case mutes: case ids,
   full names, reasons, creators. FIX: apply the same
   compileTestRunWhere hidden-seam to the mutes list query.
4. **INV-3A** (HIGH): a delegated project-admin self-mints
   `projects:write` — a scope whose only route is KindGlobal
   (POST /api/v1/projects). patCeiling's wildcard-refusal covers
   adminResources (the run-4 fix) but NOT `projects`. FIX: add
   `projects` to adminResources (or the equivalent: scopes whose
   routes are exclusively KindGlobal require explicit grants, never
   a role-sourced wildcard).

## Zone

internal/server (the upload/report/mutes handlers), internal/auth
(pat.go's adminResources), internal/triage (the mutes query). Sequenced
AFTER orgs slice-1 lands (it owns internal/auth + the migration).

## Depends on

orgs slice-1 (zone + the mites/pat.go surfaces it's rewriting).
