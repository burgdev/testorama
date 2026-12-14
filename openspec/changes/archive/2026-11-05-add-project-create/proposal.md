# Explicit project creation (API + GUI)

## Why

The user hit the wall: with auto-create off there is NO way to create
a project (no API endpoint, no GUI button — verified). Auto-create is
the only door, and CI-locked installs deliberately close it.

## What Changes

- **POST /api/v1/projects** {name, description?} — admin-scoped
  (projects:write), 409 on collision, audited (project.created), the
  OpenAPI golden updated. Mirrors the house route pattern.
- **GUI**: a "New project" action on the projects landing (the
  card/list toggle view) — name + optional description dialog, admin-
  gated, creates and navigates to the (empty) project.
- **Docs**: configure-server's auto-create section gains the explicit-
  create alternative.
- **Parity check** (diagnostic task): verify the remote-import ENQUEUE
  and scoped-token paths honor the auto-create seam identically to the
  batch upload (the user's 404 may be a missed seam, not config).

## Tasks

- [x] 1.1 The API route + scopes + audit + golden + ITs (create, collision, permission)
- [x] 1.2 The GUI action (dialog + navigation, admin-gated) + web tests
- [x] 1.3 The seam-parity diagnostic (remote-import enqueue, scoped tokens) + fix if a lane missed it
- [ ] 1.4 Docs + review (sonnet-5.5) + commit + demo rebuild + archive

## CONFIRMED ROOT CAUSE (task 1.3 — user reproduced via URL import)

The auth middleware's project-existence gate (middleware.go:417-420)
404s project-scoped routes for unknown projects. The remote-import
ENQUEUE (POST /projects/{p}/remote-import) is project-scoped but NOT
an ingest route — the gate fires before the job's auto-creating batch
ingest can run. Result: with auto-create ON (the default), a URL
import to a NEW project name 404s while a --results-dir upload to the
same name succeeds. THE FIX: the enqueue route gets the same
auto-create awareness /uploads has (exempt from the middleware gate
when auto_create is on; the identity-tier design already promises
resolve-or-create provisioning for the project-scoped lane).

## DIAGNOSTIC OUTCOME (task 1.3, lane glm-5.3)

The line reference above was stale: the project-existence gate that
404s the enqueue is the server's `requireProject` inside
`acceptRemoteImport` (internal/server/routes_remoteimport.go), NOT the
auth middleware (the middleware never checks project existence — only
principal reach). The symptom and the fix location stand as confirmed:
the project-scoped enqueue and its status route now carry the same
auto-create awareness `/uploads` has (`requireProjectAutoCreate`), and
the middleware needed no change.
