## ADDED Requirements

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
