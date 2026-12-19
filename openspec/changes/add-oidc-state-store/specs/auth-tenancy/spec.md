# auth-tenancy Specification (delta)

## ADDED Requirements

### Requirement: The sign-in state lives in the database
The single sign-on flow's state — the PKCE verifier, the redirect URI the flow started with, the sanitized next path, the issuer that will redeem it, the client IP it was minted for and its expiry — SHALL live in the database (the table `oidc_flow_states`), written when a sign-in starts and deleted when its callback consumes it; no replica SHALL keep a flow state in memory, and a relying party built without the store SHALL refuse to sign in rather than fall back to memory. The state value itself SHALL NOT be stored: the row is keyed by its SHA-256 digest, which SHALL be the only form in which a live flow can be found. The PKCE verifier SHALL be SEALED at rest — AES-256-GCM under a key derived from the deployment pepper (`TESTORAMA_KEY_PEPPER`), the row's digest as additional data — so a reader of the raw column holds ciphertext and the seal opens only with the shared pepper; a row that does not open SHALL be refused as a state refusal and removed. The callback SHALL present the flow's stored redirect URI at the token endpoint, SHALL refuse a flow whose issuer is not the provider's configured issuer before any call to an issuer, and SHALL refuse an expired flow — removing its row in each case. A flow SHALL be single-use BY DELETION: the callback's delete claims the row, and a callback that loses that claim is refused as a replay; a replay mints no session and writes no `user.login` row. The next path SHALL be sanitized again when it is read — a row is data, not a verdict.

The per-IP concurrency cap (eight live flows) and the global cap (4096) SHALL be counted on the table across replicas, inside the start's one write transaction after its sweep. Expired rows SHALL be removed by the next sign-in start, in the same write — no periodic job exists for them, and a deployment that stops signing in keeps at most its last window's rows. The PKCE verifier SHALL never reach the logs; the sign-in limiter SHALL stay the callback's first check; a disabled bound account SHALL still be refused before any session row; the binding by issuer and subject SHALL be untouched. A `next` path longer than 2048 bytes SHALL be dropped to the default as an attack value is; a redirect URI longer than 2048 bytes SHALL refuse the start, and no row SHALL be written.

#### Scenario: A sign-in started on one replica finishes on another
- **WHEN** the flow start lands on one replica and the issuer's callback on another, both over one database
- **THEN** the second replica redeems the state: the PKCE exchange presents the verifier the first replica minted, the sign-in completes (`sso=ok`) and the row is gone

#### Scenario: A replayed state is refused
- **WHEN** the same state parameter and cookie arrive at the callback twice, on one replica or on two
- **THEN** the first callback claims the row and the second lands with reason `state`; exactly one session is minted and exactly one `user.login` row is written

#### Scenario: A state from another issuer is refused
- **WHEN** the configured issuer changed between the flow start and its callback, so the row's issuer is not the provider's
- **THEN** the callback refuses with reason `state` before any call to an issuer — the verifier never leaves for a foreign token endpoint — and the row is removed

#### Scenario: An expired state is refused
- **WHEN** a callback arrives for a flow past its ten-minute budget
- **THEN** it is refused with reason `state` and its row is removed, whether or not a sign-in start has swept since

#### Scenario: The exchange presents the flow's own redirect URI
- **WHEN** a sign-in starts and its callback arrives, whatever host the callback's request names
- **THEN** the token exchange presents the redirect URI stored with the flow — the one the authorize request carried — never one rebuilt from the callback's request, and the issuer, which requires the two to match, accepts it

#### Scenario: The verifier is sealed at rest
- **WHEN** a sign-in has started and the table is read with plain SQL
- **THEN** the `verifier` column holds neither the verifier nor the state — a base64 of nonce, ciphertext and tag — and the callback still presents the verifier the issuer's challenge was derived from

#### Scenario: A row from another pepper does not open
- **WHEN** a replica built with another pepper than the one that sealed a live row takes that row
- **THEN** the flow is refused with reason `state`, the row is removed, and no plaintext reaches the caller; a replica holding the sealing pepper opens it

#### Scenario: The caps count across replicas
- **WHEN** eight live flows from one client IP are spread over two replicas and a ninth starts on either
- **THEN** the ninth is refused `oidc-busy`; a flow from another IP is not; the global cap behaves the same; on SQLite two concurrent starts from one IP cannot overshoot, the counts sitting inside the start's one write

#### Scenario: The sweep rides the next sign-in start
- **WHEN** rows of flows nobody completed are past their budget and a sign-in starts on any replica
- **THEN** that start's write removes every expired row before it adds its own; the table never holds more than the caps allow at any moment, and no periodic job exists for it

#### Scenario: The verifier never reaches the logs
- **WHEN** a sign-in starts, completes or is refused for any cause, or the store fails
- **THEN** no log line carries the PKCE verifier or the state value, and the row carries the state only as its digest

#### Scenario: The row is data, not a verdict
- **WHEN** a row carries `next_path='//host'` (written by hand or shaped by a restore), or a start's base exceeds 2048 bytes
- **THEN** the first lands without `next`; the second is refused and writes no row

#### Scenario: A provider without the store refuses to sign in
- **WHEN** the relying party is built with no state store
- **THEN** a sign-in start fails with the store's own error class and nothing is minted in memory

#### Scenario: The standing refusals keep their order
- **WHEN** a callback arrives from a drained per-IP bucket, or for a bound account that is disabled
- **THEN** the limiter answers 429 before any store read, the disabled account is refused before any session row, and the (issuer, sub) binding decides the identity as before
