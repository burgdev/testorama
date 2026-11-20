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


### Requirement: Compressed wire serving with named exclusions
The server SHALL negotiate gzip content-coding on `Accept-Encoding: gzip`
(q-values respected) for responses with compressible content types (JSON,
text, JavaScript, SVG) above a small size threshold, and SHALL stamp
`Vary: Accept-Encoding` on every response eligible for compression —
including identity-served ones — so shared caches never mix encodings.

#### Scenario: A heavy JSON response compresses
- **WHEN** a client sends `Accept-Encoding: gzip` for an API response whose body exceeds 1 KiB (a results page, a tree root, the testruns list)
- **THEN** the response carries `Content-Encoding: gzip` and `Vary: Accept-Encoding`, and the body gunzips to the exact identity payload at a fraction of its size

#### Scenario: Sub-threshold responses stay identity
- **WHEN** an eligible response body is at or below the threshold (~1 KiB, e.g. a health or error envelope)
- **THEN** no `Content-Encoding` is applied (the CPU and framing overhead would exceed the saving)

#### Scenario: The live-update stream is never compressed
- **WHEN** the SSE events stream (`text/event-stream`) is served to a gzip-capable client
- **THEN** the response stays identity — frame flushing must not pass through a compressor

#### Scenario: Attachment and blob bytes are never compressed
- **WHEN** the `/files/` byte plane or a run-artifact body is served
- **THEN** the response stays identity — stored bytes ship in their stored encoding, opaque to the server

#### Scenario: Secret-bearing responses are never compressed
- **WHEN** a token-mint route answers (`/api/v1/auth/*` login/session/OIDC claim, `/api/v1/me/tokens`, `/api/v1/admin/keys`)
- **THEN** the response body is never content-coded (BREACH: no compression oracle may exist next to a minted secret)

#### Scenario: Brotli
- **WHEN** no stdlib brotli implementation exists and the lane does not own go.mod
- **THEN** gzip-only is shipped and brotli is recorded as deferred, not silently dropped
