## storage: /files serving contract

### ADDED: namespace allowlist

The /files/{ref} read path serves ONLY two namespaces:

- `p/{project}/...` - project isolation enforced by auth.FilesRoute
  (KindProject)
- `blobs/{64 lowercase hex}` - content-addressed capability URLs (the
  unguessability premise holds only here)

Every other storage namespace (`meta/` state snapshots, `tus-staging/`
bytes, and any future prefix) is REFUSED with the byte-identical
storage-miss 404 (code not-found, message "no such object") - never a
distinct status, so the refusal is not a namespace oracle. Syntax
failures (empty/./.. segments) keep the uniform 400 bad-ref.

Regression coverage (adversarial): p/ foreign-project isolation,
meta/ foreign deny with byte-content assertion, tus-staging deny with
byte assertion, blobs valid allow, unknown namespace deny, malformed
blob refs deny, unauthenticated stays 401.
