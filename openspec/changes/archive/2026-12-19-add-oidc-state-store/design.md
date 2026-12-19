# Design: add-oidc-state-store

An access change, read from the code at `main` `559ed6a6`: the relying
party (`internal/auth/oidc.go`: `OIDCProvider`, `oidcFlow`, `StartLogin`,
`sweepLocked`, `StateNext`, `Redeem`), its handlers
(`internal/server/routes_oidc.go`: `handleOIDCLogin`,
`handleOIDCCallback`, `oidcNext`, `oidcBase`), the provider's construction
(`internal/server/middleware_auth.go`, beside `NewSessionStore`), the
stores' house shape (`internal/auth/store.go` through `dbqueries`; the
sessions' reaped rows in `sessions.go`), the migration law (`sqlc.yaml`,
`internal/db/sqlc_pins_test.go`, `TestMigrationUpDownUpCycle`) and the
pages that state the truth. No server was started for this spec; every
fact is read from the tree. The brief's asks are carried in the proposal;
this design decides what they left silent and says why (§6, §11). Round
1's fix pass (GLM-5.4, FIX-FIRST) took the transaction (D1), named the
rebinding path (D2), bounded the redirect URI (D3), added the bridge
seam (D4), stated the threat exactly and SEALED the verifier under the
master's ruling (D5, §6.5), re-ran `oidcNext` at the read (D6) and folded
F1–F8 verbatim.

## 1. The state as it stands

`StartLogin`: discovery, then `state` and `verifier` from `randomURL(32)`
(43 chars); under the mutex `sweepLocked` drops the expired flows, the
per-IP count (eight, `oidcPerIPFlows`) and the global count (4096,
`maxPendingFlows`) refuse with `ErrOIDCBusy`; `p.pending[state]` stores
`oidcFlow{verifier, next, ip, expires}`. `Redeem`: parameter == cookie ==
a live entry, deleted at once ("single-use, even on failure below"), the
expiry checked, the exchange with `f.verifier` and the caller's
redirect URI, userinfo. `StateNext` peeks the next path for the landing.
`handleOIDCLogin` sets the cookie (`oidcStateTTLSeconds`, 600) and maps
`ErrOIDCBusy` to 503, everything else to the 502 discovery shape;
`handleOIDCCallback` maps the sentinels to the slugs `state`, `exchange`,
`idp`. A flow minted on one process is unknown on another: the Kubernetes
page's deployment requirement.

## 2. The home: one table, keyed by the state's digest

`oidc_flow_states` (migration `00063`, ONE portable file — SQLite and
Postgres; the fresh-schema policy keeps Down a plain `DROP TABLE`):

| column | shape | holds |
|---|---|---|
| `state_hash` | `TEXT PRIMARY KEY` | the hex SHA-256 of the state value (`DigestToken`): the value itself is never stored |
| `issuer` | `TEXT NOT NULL` | the configured issuer that will redeem the flow |
| `redirect_uri` | `TEXT NOT NULL` | the URI the authorize request carried (≤ 2048 bytes, §6.7); presented again at the token endpoint |
| `verifier` | `TEXT NOT NULL` | the PKCE verifier SEALED at rest (§6.5): `base64url(nonce ‖ ciphertext ‖ tag)`, AES-256-GCM under a key derived from the deployment pepper, the row's digest as additional data (~96 chars) |
| `next_path` | `TEXT NOT NULL` | the sanitized `?next=` (`''` = the default; ≤ 2048 bytes) |
| `client_ip` | `TEXT NOT NULL` | the client IP the per-IP cap counts |
| `created_at`, `expires_at` | `BIGINT NOT NULL` | unix ms; `expires = created + RequestTTL` |

Two indexes: `ix_oidc_flow_states_expires` on `expires_at` (the sweep,
the global count) and `ix_oidc_flow_states_ip_expires` on `(client_ip,
expires_at)` (the per-IP count). No tenant column: the row is born before
any principal exists; `check-org-scope.sh` sees no tenant-owned table.

No CHECK constraint on the row: Postgres prints the failing row — the verifier included — in a violation's DETAIL, and `writeErr` logs the error's text; the primary key's violation names the public digest alone. P8's store-failure leg (a closed DB) cannot see a future CHECK, so the table carries none.
(The seal of §6.5 would make that printed value a ciphertext; the
constraint is still not added.)

The row's size: 64 + the issuer (the operator's) + 2048 (the redirect
URI) + ~96 + 2048 (§6.8) + 45 + 16 bytes — about 4.3 KB at most, about
18 MB at the global cap. THE DIGEST IS THE REAL GUARD of the session
plane, not a tidy key: the state is public by protocol (it rides the
browser's URL and the issuer's logs), so there is nothing to pepper, but
a reader of the table who held a live state VALUE could set the cookie
in their own browser and redeem a flow whose code they hold; the digest
keeps that preimage out of the row. A 256-bit random value has no
dictionary, so the digest is bare.

## 3. The flow, in the store's terms

THE STORE (`internal/auth/oidc_state.go`, `OIDCStateStore` over
`dbqueries` on both pools — the key store's shape; built with the
deployment pepper, `NewOIDCStateStore(d, pepper)`): `Put(ctx, rec)` — ONE
transaction on the write pool: the sweep `DELETE … WHERE expires_at <=
now`, then the two indexed counts (`expires_at > now`, the predicate kept
so the queries stand alone), then the insert unless a cap was reached —
answering a verdict (`PutOK`, the per-IP cap, the global cap) and an
error only for a store failure; `Take(ctx, stateHash)` — the read, then
the delete-claim: the row and `true` to exactly one caller, `false` for
unknown or lost, an error for a store failure. The verifier is sealed in
`Put` and opened in `Take` (§6.5); a row that does not open is removed
and answered `ErrOIDCSeal`. `Take` claims first and asks afterwards — the
row is consumed whatever the verdict, today's law.

THE TRANSACTION'S REBINDING (D2). `dbqueries.RebindDB` wraps a `*sql.DB`
alone and `(*Queries).WithTx` wraps the bare `*sql.Tx`, so a `?`
placeholder would reach pgx un-rebound. `Put` runs its two statements and
its counts through a private `DBTX` adapter over the `*sql.Tx` that
applies `d.Rebind` (in `oidc_state.go`, in zone) given to
`dbqueries.New` — never `WithTx` bare; P17's Postgres leg runs `Put`
through it (P1's Postgres run does).

`StartLogin(ctx, redirectURI, next, ip)` keeps its signature: discovery;
a redirect URI past 2048 bytes is refused (`ErrOIDCRedirectURI`, §6.7)
before anything is written; `state` and `verifier` as today; `Put`; the
provider maps the two cap verdicts to `ErrOIDCBusy` with today's texts
(the store's failures stay `ErrOIDCStore`). `sweepLocked`, `pending`,
`pendCount` and `LiveCounts`-on-the-read-pool do not exist; the mutex
guards the discovery cache alone.

`Redeem(ctx, stateParam, cookieState, code)` loses its redirect-URI
parameter and answers the identity AND the next path from the one read —
whether the path rides `OIDCIdentity` or a small result struct is the
implementer's. Order: parameter == cookie (else `ErrOIDCState`, as today);
`Take(DigestToken(stateParam))` — `false` → `ErrOIDCState` "unknown or
already-used"; `ErrOIDCSeal` → `ErrOIDCState` "cannot be opened", the
cause in the server log; `now > expires` → `ErrOIDCState` "expired";
`issuer != cfg.IssuerURL` → `ErrOIDCState` "another issuer", BEFORE any
call to an issuer (the verifier never leaves for a foreign token
endpoint); then the exchange with `rec.Verifier` and `rec.RedirectURI`,
then userinfo. `StateNext` is removed; its standing pin
(`TestOIDCFlowBoundNext`) re-pins the new carrier. THE NEXT PATH IS
RE-RUN THROUGH `oidcNext` before the landing — a row is data, not a
verdict (D6).

THE ERROR CLASS: the store's failures wrap a new sentinel,
`ErrOIDCStore`, and are never one of the flow's refusals. The handlers:
at the start, `ErrOIDCBusy` → 503, `ErrOIDCRedirectURI` → 400 with an
operator pointer, `ErrOIDCStore` → logged and `s.writeErr` (the session
mint's precedent in the same file), the rest → today's 502; at the
callback, `ErrOIDCStore` → logged and `s.writeErr`, the switch
unchanged. No new reason slug, no SPA change.

A PROVIDER WITHOUT A STORE: `NewOIDCProvider(cfg, store)` with a nil
store answers `ErrOIDCStore` ("no state store") from `StartLogin` and
`Redeem`; `Discovery` and the unit seams that never touch the state keep
working. There is NO memory fallback: the only home is the database.

## 4. The pins and their mutants (A4: behaviour, not mechanics)

Store and provider pins in `internal/auth` (`oidc_state_test.go`,
`oidc_test.go`), on SQLite through `testDB`; P1, P2, P9 and P20 also on
Postgres through the house's container helper (`startPG`'s shape:
testcontainers, `Migrate`, skip without the docker socket — CI's R10
guard keeps that skip from being silent), and P18 on both engines. Server
pins in `internal/server/it_oidc_state_test.go`.

| # | the pin (where) | reds when |
|---|---|---|
| P1 | THE REPLICA PIN (`internal/auth`): `Put` on store A, `Take` on store B — two stores over one `*db.DB` — answers the record whole (issuer, redirect URI, verifier OPENED, next, IP, created, expires); a second `Take`, on A or B, is `false` | M1 `Put` keeps a process-local map and writes no row (or writes on first read) |
| P2 | THE RACE: N concurrent `Take`s of one digest — exactly one `true` (the Postgres leg is where the race is real) | M2 `Take` peeks without the delete |
| P3 | THE SWEEP: three expired rows and two live; a `Put` on another store removes the three, keeps the two | M3 the sweep statement dropped from `Put` |
| P4 | THE CAPS ACROSS REPLICAS (sequential): eight `StartLogin`s from one IP over two providers; the ninth, on either, `ErrOIDCBusy` with today's text; another IP passes; the global cap likewise; on SQLite a concurrent pair from one IP cannot overshoot (the counts sit inside `Put`'s transaction) | M4 the per-IP count kept in memory per process; M4b the counts moved out of the transaction |
| P5 | EXPIRY (`Now` seam): a flow past `RequestTTL` redeems to `ErrOIDCState` and its row is gone | M5 the expiry check dropped |
| P6 | ISSUER: a row written under issuer X, a provider configured with Y: `ErrOIDCState`, the stub's token endpoint never called, the row gone | M6 the check dropped (`ErrOIDCExchange`, the token endpoint called) |
| P7 | REDIRECT URI: the stub records the authorize request's `redirect_uri` per code and the token endpoint requires equality (the OAuth law); `Redeem` with no URI parameter succeeds | M7 the exchange rebuilds the URI from a parameter |
| P8 | NO LOGS (`log_secrets_law_test.go`'s capturing handler): through a start, a success, every refusal and a store failure (a closed DB), neither the verifier nor the state value appears in the stream | M8 a log line carrying the verifier |
| P9 | THE ROW: after a start the row's `state_hash` is the 64-hex digest of the cookie's value — never the value; `next_path` is the sanitized path or `''` for an attack value; the `redirect_uri` column is at most 2048 bytes (a longer base refuses the start, no row); a row written by hand with `next_path='//host'` lands without `next` | M9 the state stored in the clear; M9b the redirect bound dropped; M9c the read trusting the row's path |
| P10 | THE NEXT BOUND (`internal/server`): `oidcNext` drops a 2049-byte path to `''` as it drops `//host` | M10 the bound dropped |
| P11 | NO FALLBACK: a provider with a nil store — `StartLogin` and `Redeem` answer `ErrOIDCStore`; nothing is minted | M11 a memory fallback |
| P12 | THE WIRING (`internal/server`): after `oidcStart` the table holds exactly one row whose digest matches the cookie and whose `next_path` is the next; after the callback, none; `sso=ok` | M12 the provider built without the store (no row after the start) |
| P13 | THE REPLICA AT THE SERVER: after `oidcStart`, `e.srv.oidc` is swapped for a FRESH provider over `e.dbh` (the bridge's exported swap, §10) and the callback answers `sso=ok`, mints the session, empties the row | M13 the provider built without the store |
| P14 | THE REPLAY AT THE SERVER: the same callback URL and cookie twice — `sso=ok`, then `sso=err&reason=state`; one session row, one `user.login` row | M2 at the wire |
| P15 | THE STANDING PINS untouched and green: `TestOIDCAdversarialState`, `TestOIDCAdversarialIdentity`, `TestOIDCIdentityBindingSurvivesEmailChange`, `TestOIDCMissingVerifiedClaimRefused`, `TestOIDCDuplicateEmailFailsClosed`, the jit pins (`TestOIDCJITDisabledAccountRefused`, `TestOIDCJITLimiterFirst`, `TestOIDCJITEmptyInstallNeverCreates` — the first-user bootstrap) | any default flipped |
| P16 | THE STORE FAILURE'S CLASS (`internal/auth`): a store over a closed `*db.DB` — `StartLogin` answers `ErrOIDCStore`, not `ErrOIDCState`, `ErrOIDCBusy` or `ErrOIDCDiscovery` | M16 the failure wrapped as a flow refusal |
| P17 | THE POSTGRES LEG: P1, P2, P9 and P20 on Postgres — `Put`'s transaction through the rebind adapter (D2) | a dialect-only defect; `WithTx` bare (the `$n` syntax error) |
| P18 | THE MIGRATION (`internal/db`, `upgrade_00063_test.go`): the table and both indexes after Up on both engines, nothing left after Down, the up/down cycle green; `TestMigrationsCoverAllStaticallyReferencedTables`, `TestSqlcSchemaListIsTheSQLiteView`, `TestSqlcGeneratedIsCurrent` green | M18 an index missing |
| P19 | THE SEAL AT REST (`internal/auth`): a plain-SQL read of the raw `verifier` column after a start holds neither the verifier nor the state — a base64 of 12 + 43 + 16 bytes; `open(seal(v))` is `v` under the same pepper, and a ciphertext copied into another row does not open (the digest is the seal's additional data); the key derivation answers an RFC 5869 test vector (Test Case 1) — the KDF is HKDF-SHA256, not a look-alike | M19 the column written in the clear |
| P20 | THE PEPPER: a row sealed under pepper A is refused by a store built with pepper B — `ErrOIDCSeal`, the row removed, no plaintext to the caller; a pepper of A's value opens it | M20 a key not derived from the pepper |

## 5. The sweep, the bound, the cost

WHO DELETES EXPIRED ROWS: the next sign-in start, in the same
transaction as its own counts and insert (`Put`); and the callback, which
removes any row it is presented (expired, foreign-issuer, unopenable or
consumed). NO PERIODIC JOB: each mint first removes everything expired,
so after every start the table holds exactly the live flows (at most the
global cap plus the race's overshoot on Postgres) — the count never grows past
the caps while sign-ins happen, and a deployment that stops signing in
keeps at most its last window's rows forever after. A job in the ops
registry would cost a lease, an audit class, the CLI's job list and the
docs' job table to delete rows that are already bounded; the sessions'
precedent (reaped on read, no job) is the house's own. A boot pass is not
added: the bound needs none.

THE CAPS' RACE. On SQLite the single writer makes the counts exact: both
sit INSIDE `Put`'s transaction (D1), after the sweep, before the insert.
On Postgres (READ COMMITTED) two starts from one IP may both count seven
and both insert; the overshoot is bounded by the width of a racing batch,
the per-IP limiter bounds its rate (ten a minute per IP per replica) and
the sweep its life (ten minutes). The caps are an abuse bound, not a law
— the limiter is the law — so no global lock is taken (a sign-in is
human-paced).

THE COST. Per start: ONE write transaction — a DELETE that usually
removes nothing, two indexed counts over at most 4096 rows, an INSERT.
Per callback: one read by primary key and one DELETE by primary key —
the brief's "one read and one delete" — where today's handler read twice
(`StateNext`, then `Redeem`). The sign-in already writes through the same
pools (the session mint, the binding upsert, the audit rows).

SQLITE'S SINGLE WRITER. `Put` takes the write lock ONCE (`_txlock=immediate`
at `BEGIN`): the sweep, the counts and the insert are one acquisition, so
a start waits its turn behind ingest under `busy_timeout` once; the
callback's delete is one more short write. Two human-paced writes per
sign-in join the four the sign-in already makes; no new class of
contention.

## 6. What the facts were silent on: the decisions

1. THE NONCE — NO COLUMN. The brief's column list names a nonce; the
   relying party sends none and reads no ID token (D2 stands: userinfo
   over id-token validation), so nothing would read it. It returns with
   the id-token validation it belongs to.
2. THE TTL — NO KEY. Ten minutes stays compiled (`OIDCConfig.RequestTTL`,
   the test seam; the cookie's Max-Age mirrors it) — RULED (§11.3).
3. `SchemaMinor` STAYS 8: it versions `testorama.toml` alone, and no key
   is added; `schemas/config.{latest,v1}.json` are untouched. The
   snapshot that DOES change is sqlc's (`models.go`, `dev sqlc`).
4. THE DIGEST WITHOUT THE PEPPER (§2): the state is public by protocol;
   the pepper guards bearer secrets, and a 256-bit random has no
   dictionary.
5. THE VERIFIER IS SEALED AT REST — the master's ruling on round 1,
   reversing this section's first decision (the unsealed column). THE
   THREAT, exactly: the row carries the verifier; the verifier is inert
   without the code, which never reaches the database; with a stolen
   authorization code — the other half of a public client's exchange — a
   DB reader redeems the code at the ISSUER directly (an issuer-scoped
   access token for that one identity, whatever `auth.oidc_scopes`
   grants), never a Testorama session (the state's preimage is not in
   the row); the window is the row's TTL intersected with the code's life
   at the issuer, live flows only. Today the same code thief gains
   nothing, so an unsealed column traded a one-compromise attack for a
   two-compromise one — a real, small defence-in-depth loss that the
   secrets class law's letter (archived add-orgs-tenancy rule 9: "OIDC
   verifiers … hash-only at rest"; `secrets_class_law_test.go` pins the
   SHAPE) was written to prevent. Round 1 recorded that departure as a
   RULING; the master reversed it: SEALED NOW, because it is cheap —
   about thirty lines. The seal: AES-256-GCM, a fresh 96-bit nonce per
   row, the key HKDF-SHA256 of the deployment pepper (RFC 5869: extract
   under the zero salt, one expand block with the info
   `testorama/oidc-flow-verifier`, hand-rolled from `crypto/hmac` and
   `crypto/sha256` — standard library only, the house's own precedent
   (`internal/server/usercontent.go` derives its pepper subkey with one
   stdlib HMAC and an info string; x/crypto is already a DIRECT
   dependency through bcrypt, so `x/crypto/hkdf` would add no module —
   the precedent is the reason, not a dependency necessity), and the
   hand-roll is owned: the derivation answers an RFC 5869 test vector
   (Test Case 1, its IKM/salt/info/OKM copied from the RFC) so a subtly
   wrong KDF — swapped HMAC arguments, a missing counter byte — reds
   instead of round-tripping), the row's
   digest as additional data; the column holds
   `base64url(nonce ‖ ciphertext ‖ tag)`. No key, no config, no
   `SchemaMinor`; the pepper is the one every replica already shares for
   sessions (the Kubernetes page's law), key-separated from the token
   hashes by HKDF's info. Two pins (P19, P20). An ephemeral pepper (no
   `TESTORAMA_KEY_PEPPER` set — the dev-only warning) is PER PROCESS: a
   state minted on one replica is refused on another (the seal does not
   open: reason `state`, the row removed), so
   the two-replica promise needs the pepper set and shared — the
   sessions' own law, the Kubernetes page already commanding
   `TESTORAMA_KEY_PEPPER` always — and a restart mid-round-trip fails
   the sign-in, today's behaviour; a rotation fails the live flows (ten
   minutes; the user restarts). The envelope keeper
   (`add-secret-store`) stays for operator-entered secrets.
6. THE STORE FAILURE IS A 500, NOT A REASON SLUG (§3): the mint's own
   precedent in the handler; a slug per cause is the jit change's queue.
7. THE REDIRECT URI IS THE FLOW'S, AND BOUNDED (§3, D3): the OAuth law —
   the token request's `redirect_uri` equals the authorize request's — is
   kept by the row, not rebuilt from a callback that may arrive under
   another host; and a URI past 2048 bytes (a Host header can reach Go's
   1 MB default — the row's true ceiling otherwise) is an attack value's
   peer: the start refuses, no row.
8. THE PERSISTED VALUES ARE DATA: the next path is bounded at 2048 bytes
   (dropped to the default, never refused — a 2 KB path is generous) and
   re-run through `oidcNext` at the read (D6): a row a writer or a
   restore shaped lands without `next`.
9. THE CLIENT IP IS STORED (the row lives ten minutes at most; the
   audit log keeps IPs 180 days) because the per-IP cap must count across
   replicas. A deployment that never signs in again keeps its last rows — IPs included, at most the cap — until a start; the audit-prune job does not touch this table. A boot-time sweep (one DELETE at the provider's construction) would close that for privacy alone; the bound needs none (§5) — the owner's call, not added here.
10. THE BOOT LINE "oidc login active" gains `state_store=database` and
    `verifier=sealed`: an operator's grep.
11. THE STORE-FREE UNIT SEAMS: `NewOIDCProvider(cfg, nil)` still answers
    `Discovery` and the exchange seams the lint tests reach; only the two
    state calls refuse.
12. NO `storage` OR `server-ops` DELTA: the table is the auth domain's
    (its sweep law is the auth-tenancy letter's) and no job joins the
    registry (§5).

## 7. The hosted MCP endpoint: a sibling

`internal/mcp/hosted.go` builds the transport with `WithStateful(true)`:
mcp-go's session registry is in-process (only its `EventStore` is
pluggable), chosen so a terminated or swept session id stops validating
("real termination"); the library's stateless mode is the multi-instance
answer and trades that termination away. Moving it means either that
trade or a store seam inside a third-party transport — a decision for
the `mcp` capability, its own pins (`TestMCPHosted*`) and its own zone,
not a row this design can add. RULED (§11.2): a SIBLING,
`add-mcp-session-store`; until it lands the pages say that at two or
more replicas single sign-on needs no session affinity while the hosted
MCP endpoint still does.

## 8. The migration, sqlc, the legs

- `internal/db/migrations/00063_oidc_flow_states.sql`: `-- +goose Up`
  creates the table and the two indexes; `-- +goose Down` drops the
  table. `sqlc.yaml`'s schema list gains its line after `00062`
  (`TestSqlcSchemaListIsTheSQLiteView` reds until it does).
- `internal/db/queries/oidc_flow_states.sql`: `InsertOIDCFlowState`
  (`:exec`), `GetOIDCFlowState` (`:one`), `TakeOIDCFlowState`
  (`:execrows`), `SweepOIDCFlowStates` (`:execrows`),
  `CountLiveOIDCFlowStatesForIP` and `CountLiveOIDCFlowStates` (`:one`),
  `?` placeholders, each with a `-- tenancy: global -- <reason>` line (ASCII hyphens — the file is ASCII-only; `check-org-scope.sh` requires a reason after the dash; a statement touching no tenant table passes WITHOUT a marker, so the marker is the convention, not the lint's demand — the table has no org_id/project_id, `check-org-scope.sh` sees no tenant-owned table). ASCII ONLY in that file's
  comments and no empty-string literal in a comment line (sqlc v1.30.0's
  byte-offset rewrite — `plugin_rules.sql`'s header records why).
- `dev sqlc` regenerates `oidc_flow_states.sql.go` and `models.go`;
  `TestSqlcGeneratedIsCurrent` pins the output. `Put`'s transaction
  runs through the private `DBTX` adapter of §3 (D2), never `WithTx`
  bare.
- The Postgres leg: a `startPG`-shaped helper in the auth tests (a copy
  of `internal/ops/gc_postgres_test.go`'s); `upgrade_00063_test.go`'s
  Postgres half takes `upgrade_00059_test.go`'s.

## 9. The docs and the superseded decision

- `docs-site/docs/self-hosting/auth.md`: under "Single sign-on (OIDC)",
  "The sign-in state": a database row per round-trip, redeemable for ten minutes at most; its row is removed by the next sign-in start
  (single-use by deletion); any replica finishes a sign-in another
  started; the verifier sealed with a key derived from
  `TESTORAMA_KEY_PEPPER` — with more than one replica every replica runs
  the same pepper, already the sessions' law — and never logged; the
  hosted MCP endpoint still needs session affinity (a link to the
  Kubernetes page).
- `docs-site/docs/self-hosting/kubernetes.md`: the replica bullet and
  the count per the `docs` delta; the page cites
  `(*OIDCStateStore).Put` / `.Take` in `internal/auth/oidc_state.go`.
- `docs-site/docs/self-hosting/serverless.md`: "Multi-instance
  correctness" gains the single sign-on and hosted MCP clause the docs
  micro returned to the queue, with the new truth.
- `internal/auth/oidc.go`'s header: the PKCE paragraph and the "State is
  IN MEMORY by decision (design.md D4)" paragraph are rewritten to the
  database; `grep -c "IN MEMORY" internal/auth` is 0.
- THE REVERSED DECISION is D4 of
  `openspec/changes/archive/2026-11-05-add-mcp-oidc/design.md` ("State +
  verifier live in a bounded (4096), swept, 10-minute store on the
  server — the same single-binary decision the hosted MCP transport's
  stateful sessions make"). The archive is never edited; this section
  supersedes it: the store keeps its bounds, its sweep and its budget and
  moves into the database, where every replica reads it. The brief's
  "`DESIGN.md` D4" is that design's D4 (the code comment's "design.md"):
  the root `DESIGN.md` is the web design system and carries no
  architecture decision — nothing is edited there.

## 10. The zone, the shared files, the order

`internal/db/migrations/00063_oidc_flow_states.sql`; `sqlc.yaml` (one
line); `internal/db/queries/{oidc_flow_states.sql, *.sql.go, models.go}`
(regenerated); `internal/db/upgrade_00063_test.go`; `internal/auth/
{oidc.go, oidc_state.go, oidc_test.go, oidc_state_test.go,
lint_resources_z7_internal_test.go (the constructor's second argument),
secrets_class_law_test.go (one comment clause), log_secrets_law_test.go
(a NEW OIDC leg: P8's capture)}`; `internal/server/{routes_oidc.go, middleware_auth.go
(the store argument, the pepper, the boot-line keys), it_oidc_test.go
(the stub's `redirect_uri` law, the re-based helpers), it_oidc_state_test.go,
export_test.go (one exported swap for P13: a test file of package server, no production file touched — the bridge's own doctrine)}`;
`docs-site/docs/self-hosting/{auth.md, kubernetes.md, serverless.md}`.
NOT in the zone: `internal/mcp/hosted.go`, `internal/server/server.go`,
`internal/config/**`, `schemas/**`, `web/**` (A18: the empty diff under
`web/src` is the proof), `openspec/specs/**` (archived later),
`openspec/FOLLOWUPS.md` (the master strikes the queue entry at the
landing).

THE SHARED FILES with `fix-oidc-gate-keeps-on`, three:
`internal/server/routes_oidc.go` (the gate edits the callback's
required-claim branch; this change the start's error mapping, the
`StateNext` removal, the `ErrOIDCStore` mapping, `oidcNext`'s bound and
the header — different hunks), `internal/server/middleware_auth.go`
(the gate edits the `BuildOIDCProvisioning` lines; this change adds the
store argument to the very `auth.NewOIDCProvider(auth.OIDCConfig{` call
beside them — ADJACENT hunks, the real collision) and
`docs-site/docs/self-hosting/auth.md` (the gate one clause on the gate;
this change the new subsection — different regions). No delta collision.
THE ORDER: the gate lands FIRST; this change takes `main` after it — the
implementation pass starts from, or rebases onto, the main that carries
the gate, BEFORE implementing — and the master lands by pathspec from a
clone on the CURRENT main, never by copying those three files from the
old one; the focused gates re-run on the rebased tree.

## 11. What the owner rules — RULED for now (the master, round 1's fix round; the owner may overrule)

1. THE VERIFIER'S SEALING: SEALED NOW (§2, §6.5) — a pepper-derived
   AES-256-GCM seal, standard library only, no new key, no `SchemaMinor`
   change; the column sealed at rest; two pins (P19: a reader of the raw
   column holds ciphertext; P20: the seal opens only with the shared
   pepper). Round 1's unsealed column was a ruling; this reverses it.
2. THE HOSTED MCP ENDPOINT'S STATEFUL SESSION: a SIBLING change (mcp-go's
   registry is in-process); the Kubernetes page stays honest for it —
   after this change single sign-on needs no session affinity at two or
   more replicas while the hosted MCP endpoint still does (§7).
3. THE TTL: COMPILED ten minutes, no config key, `SchemaMinor` unchanged
   (§6.2).
