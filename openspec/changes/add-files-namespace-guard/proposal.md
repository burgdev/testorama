# Add /files namespace guard (audit run-2 HIGH fix)

## Why

audit-runner run-2 (pinned cloudflare security-audit-skill, sandboxed)
confirmed a HIGH finding against the /files read path, demonstrated
with a bounded offline harness (real middleware + migrated SQLite
keystore + FS storage):

**Cross-project read of state snapshots and staged upload bytes via
/files/{ref} - non-p/ storage namespaces bypass project isolation.**

- `auth.FilesRoute` maps ONLY `p/{project}/…` refs to the isolated
  KindProject; EVERY other ref becomes KindCapability with an empty
  project - sound for unguessable content-addressed `blobs/{sha256}`,
  but the namespace also holds `meta/{project}/state-v{N}.json` and
  `state-latest.json` (guessable: caller-chosen slugs + small ints)
  and `tus-staging/{id}` (pre-promotion upload bytes).
- `checkProject` has no KindCapability case → non-p/ refs get a flat
  `files:read` check and NO project binding. Any read:* viewer key
  reads every other project's full state document (defects, mutes,
  filters, settings, template vars, tracker definitions) plus a
  project-existence oracle and raw staged bytes.
- Harness proof: proj-a key with read:* → 404 on
  /files/p/proj-b/… (isolation holds there) but 200 +
  HANDLER-REACHED + the foreign bytes on
  /files/meta/proj-b/state-latest.json and /files/tus-staging/{id}.

Full record: /home/tobias/git/burgdev/audit-runner/out/run-2/
(findings.json fingerprint
server-files-route-meta-namespace-isolation-bypass; READ-ONLY).

## What changes

**Namespace allowlist at the last trusted decision point** -
the `filesRefAllowed` guard in internal/server/handlers.go (checked in
handleFiles immediately after `validateFileRef`):

- ONLY `p/{project}/…` and `blobs/{64 lowercase hex}` refs may be
  served.
- Everything else (`meta/`, `tus-staging/`, future prefixes) is
  refused with the storage-miss 404 - byte-identical to a miss, so
  no namespace oracle.
- The allowlist is ALSO defense-in-depth for future namespaces: a
  new prefix is not served until explicitly added here.

Why the server-side allowlist over extending FilesRoute's meta/
mapping: narrower - it additionally closes tus-staging/ and every
future namespace in one place.

## Regression cases (from the finding record; adversarial per the
security-critical law)

1. p-ref foreign project → 404, handler NOT reached (isolation
   positive - must keep working)
2. meta-ref foreign project → 404 storage-miss shape, handler
   reached but refused (no foreign bytes)
3. tus-staging ref → same refusal
4. blobs/{64hex} valid ref → allowed (capability URL - unguessable
   premise HOLDS for this namespace)
5. unknown namespace (e.g. `futurens/x`) → same refusal (forward
   guard)
6. malformed blobs ref (wrong length / uppercase) → refused

## Zone

internal/server/handlers.go (validateFileRef), ONE new test file
internal/server/it_files_isolation_test.go. Nothing else.

## Re-audit

After landing, audit-runner re-runs the scoped audit against current
source to close the loop.
