# auth-tenancy Specification (delta)

## ADDED Requirements

### Requirement: Org stamps are enforced on every lane

Every API lane that resolves a tenant-scoped resource SHALL enforce the
caller's org stamp before reading or writing: a resource outside the
caller's org answers the byte-identical not-found response as a nonexistent
resource (no existence oracle, no status-code tell), on every principal
shape (session, org-stamped key, wildcard PAT). Store seams key on
(org, resource) with the empty-string org reserved for the instance plane.

#### Scenario: A foreign space's settings lane

- **WHEN** an org-A-stamped key with spaces scopes calls any of the seven
  space settings or space-role lanes on an org-B space
- **THEN** the response is byte-identical to the same call against a
  nonexistent space, org-B's rows are untouched, and the own-org control
  lane still succeeds

### Requirement: Storage accounting carries the owning org

Blob registration, upload rows, and attachment references SHALL stamp the
owning org at write time: byte-identical content imported by two orgs
never shares a blob object, a purge of one org's object never invalidates
another org's live artifact, and GC/quota joins attribute bytes to the
owning org only.

#### Scenario: Two orgs import the same archive

- **WHEN** org A and org B each import a byte-identical report archive
- **THEN** two org-keyed blob objects exist with org-stamped upload rows,
  and deleting org A's stored object leaves org B's report serving
  byte-exact

### Requirement: Login limiters spend on failures only

Login rate-limit buckets (per-account, per-org-hint, per-IP) SHALL consume
budget on failed attempts only; a correct-credential login SHALL reset the
spender's buckets, and response shapes SHALL stay uniform across known and
unknown accounts (no enumeration).

#### Scenario: A drained org bucket and a correct login

- **WHEN** failures have drained the per-org-hint bucket and the victim
  then submits correct credentials with the hint
- **THEN** the login succeeds with a token and the bucket resets
