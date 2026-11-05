

## 1. Tasks (from the proposal, restated with delivered state)

- [x] 1.1 The API route + scopes + audit + golden + ITs (create, collision,
  permission: viewer-key 403, project-scoped-wildcard 403, explicit
  projects:write key 201, anonymous 401, bad-name 400s)
- [x] 1.2 The GUI action (dialog + navigation, admin-gated) + web tests
  (gating matrix, create+navigate, blank description omitted, 409 inline
  error, blank-name submit disabled, Esc closes)
- [x] 1.3 The seam-parity diagnostic (remote-import enqueue, scoped tokens)
  + fix: the project-scoped enqueue AND its status route carry the
  /uploads auto-create awareness (202 + first-batch provisioning with
  auto-create on; honest 404 with explicit-create guidance off). Pinned by
  TestRemoteImportIdentityAutoCreateSeam + AutoCreateOffRefuses.
- [x] 1.4 Docs: configure-server's auto-create section carries the
  explicit-create alternative (curl + scope + collision + the URL-import
  behavior). Review/commit/demo-rebuild/archive are the orchestrator's
  lane steps.
