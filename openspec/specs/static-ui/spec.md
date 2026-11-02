# static-ui Specification

## Purpose
TBD - created by archiving change add-static-ui. Update Purpose after archive.
## Requirements
### Requirement: Runtime-configurable SPA

The web dist MUST ship a runtime env.js (placeholder values) loaded
before the bundle; empty values MUST mean same-origin (embedded mode
byte-identical to today). The API client MUST route through apiBase()
and report links through reportBase() from that env.

#### Scenario: Same-origin default

- **WHEN** env.js values are empty
- **THEN** all requests and report links are relative — identical to
  the embedded binary's UI

#### Scenario: Split deployment config

- **WHEN** a container sets TESTORAMA_API_URL and rewrites env.js at
  startup
- **THEN** the SPA calls that API origin and links report URLs there
  without any rebuild

### Requirement: UI container image

The repo MUST build an nginx-based UI image: multi-stage (pnpm build →
nginx + startup env.js rewrite), SPA route fallback, env.js served
no-store, hashed assets immutable; a proxy variant proxies /api and
report mounts to the server (same-origin, no config).

#### Scenario: Startup rewrite

- **WHEN** the container starts with env vars set
- **THEN** env.js contains the values and clients see them on next
  visit (no-store)

### Requirement: Server CORS for split mode

The server MUST support an http.cors_origins allowlist (default empty:
no CORS headers) covering the API surface for cross-origin UIs.

#### Scenario: Allowed origin

- **WHEN** the UI origin is allowlisted
- **THEN** preflight and actual API requests from it succeed

#### Scenario: Default denies

- **WHEN** no origins are configured
- **THEN** no CORS headers are emitted

