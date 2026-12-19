# Tasks: add-oidc-state-store

THE LAWS: a private self-contained clone on a lane branch from `main`
(this spec was written at `559ed6a6`); the worktree READ-ONLY; logs under
`~/.tmp-ci/oidc-state-logs/`; `TMPDIR=~/.tmp-ci`; every test through the
devtool (`./devtool test '<Focus>' '<pkg>'` focused, `dev build`, `dev
check`), `dev lint` ONCE at the very end of the implementation pass. A4:
the specs state what a test pins and which mutants red (design §4); the
mechanics are the implementer's. The brief's asks are in the proposal,
verbatim; the design is `design.md` (eleven sections); the deltas are
under `specs/` (three capabilities — `auth-tenancy` ADDED, `mcp` MODIFIED,
`docs` MODIFIED and ADDED; `build-deltas.py --check --root` under the
logs dir is their proof). Round 1's record:
`_work/briefs/spec-review-add-oidc-state-store.round1-prereview-glm54.md`
(D1–D6 cured below; F1–F8 folded verbatim, their greps in the fix
round's report). THE ORDER (design §10): the gate `fix-oidc-gate-keeps-on`
lands FIRST; this change takes `main` after it — the implementation pass
starts from, or rebases onto, the main that carries the gate, BEFORE
implementing.

## 0. The spec passes (this document's own gates)

- [x] 0.1 The spec written: `proposal.md`, `design.md` (382 lines —
  400 or fewer), `tasks.md`, the three deltas; the assembler
  `~/.tmp-ci/oidc-state-logs/build-deltas.py --check --root` rc 0 (0 lost
  words; 48 replaced inside the declared docs spans);
  `openspec validate add-oidc-state-store --strict` valid; the
  vocabulary gate over the untracked files; `./devtool typos`.
  EVIDENCE: `~/.tmp-ci/oidc-state-logs/{10-build-deltas,11-check-deltas,12-openspec-validate}.log`,
  `20-gate-vocab.log`, `21-gate-typos.log`.
- [x] 0.2 Round 1's fix pass (the author, A7): D1 — the counts inside
  `Put`'s transaction (design §3, §5; task 2.1, 2.2); D2 — the rebind
  adapter over the `*sql.Tx` (design §3, §8; task 2.1; P17); D3 — the
  redirect URI bounded at 2048 bytes (design §2, §6.7; task 3.1; P9);
  D4 — the bridge seam `internal/server/export_test.go` (design §10; task
  4.3); D5 — the threat stated exactly and THE VERIFIER SEALED NOW under
  the master's ruling (design §2, §6.5, §11.1; tasks 2.1, 2.2, 2.3, 3.2,
  4.1, 5.1; P19, P20); D6 — `oidcNext` re-run at the read (design §3,
  §6.8; task 4.2; P9); F1–F8 verbatim (the greps in the fix round's
  report); the three rulings written into design §11; the shared files
  and the order (design §10, above).
  EVIDENCE: `~/.tmp-ci/oidc-state-logs/30-fix-round1-greps.log`.

## 1. The migration and sqlc (design §2, §8; P18)

- [x] 1.1 `internal/db/migrations/00063_oidc_flow_states.sql`: ONE
  portable file, a header in the house voice (the change, the reversed
  decision, the columns' meanings — the verifier SEALED, design §6.5), `--
  +goose Up` creating `oidc_flow_states` with the eight columns of design
  §2's table and the two indexes, `-- +goose Down` dropping the table. No
  CHECK constraint (design §2). Append the file to `sqlc.yaml`'s schema
  list after the `00062` line — `TestSqlcSchemaListIsTheSQLiteView` reds
  until it does.
  EVIDENCE: the migration file; `sqlc.yaml`'s line; `TestSqlcSchemaListIsTheSQLiteView` green.
  IMPL (1.1): `internal/db/migrations/00063_oidc_flow_states.sql` (the key column NOT NULL too: SQLite's non-integer PRIMARY KEY does not imply it), `sqlc.yaml`'s line; `91-db-pins-final.log`: `TestSqlcSchemaListIsTheSQLiteView` PASS; M18 red (`mutants/M18.log`).
- [x] 1.2 `internal/db/queries/oidc_flow_states.sql`: the six queries of
  design §8 (`InsertOIDCFlowState :exec`, `GetOIDCFlowState :one`,
  `TakeOIDCFlowState :execrows`, `SweepOIDCFlowStates :execrows`,
  `CountLiveOIDCFlowStatesForIP :one`, `CountLiveOIDCFlowStates :one`),
  `?` placeholders, each with a `-- tenancy: global -- <reason>` line
  (design §8's sentence), ASCII ONLY in the comments and no empty-string
  literal in a comment line (sqlc v1.30.0). Regenerate through `dev sqlc`
  (never by hand): `oidc_flow_states.sql.go` and `models.go` (the
  `OidcFlowState` row).
  EVIDENCE: the query file; `dev sqlc`'s log; `TestSqlcGeneratedIsCurrent` green.
  IMPL (1.2): `internal/db/queries/oidc_flow_states.sql` (the marker `-- tenancy: global -- <reason>` on each of the six), `dev sqlc` (`10-dev-sqlc.log`), `oidc_flow_states.sql.go` + `models.go` regenerated; `TestSqlcGeneratedIsCurrent` PASS (`91-db-pins-final.log`); `50-org-scope.log` PASS.
- [x] 1.3 `internal/db/upgrade_00063_test.go`: the shape after Up on both
  engines (the table, the two indexes by name, the columns' NOT NULLs),
  nothing left after Down, the up/down cycle green
  (`TestMigrationUpDownUpCycle` stands);
  `TestMigrationsCoverAllStaticallyReferencedTables` green with the
  generated queries' references. The Postgres half takes
  `upgrade_00059_test.go`'s container helper (skips without the docker
  socket; CI's R10 guard keeps it honest).
  EVIDENCE: the test file; `./devtool test 'Upgrade00063\|Sqlc\|Migration' internal/db` green; M18 (an index missing) red.
  IMPL (1.3): `internal/db/upgrade_00063_test.go`; `91-db-pins-final.log`: `TestUpgrade00063Shape`, `TestUpgrade00063Postgres` (docker), `TestMigrationUpDownUpCycle` (`23-db-pins.log`), `TestMigrationsCoverAllStaticallyReferencedTables` PASS.

## 2. The store (design §2, §3, §6.5; P1–P3, P16, P17, P19, P20)

- [x] 2.1 `internal/auth/oidc_state.go` (new): `OIDCFlowRecord` (the
  eight fields), `ErrOIDCStore`, `ErrOIDCSeal`, `NewOIDCStateStore(d
  *db.DB, pepper []byte)`; THE SEAL — `sealVerifier`/`openVerifier`:
  AES-256-GCM, a fresh 96-bit nonce, the key HKDF-SHA256 of the pepper
  (extract under the zero salt, one expand block with the info
  `testorama/oidc-flow-verifier`, `crypto/hmac` + `crypto/sha256` —
  standard library only), the row's digest as additional data; the column
  `base64url(nonce ‖ ciphertext ‖ tag)`; `Put(ctx, rec) (verdict, error)`
  — ONE transaction on the write pool (`Write.BeginTx`): the sweep
  `SweepOIDCFlowStates(now)`, the two counts (`expires_at > now`, the
  predicate kept), the verdict (`PutOK` / the per-IP cap / the global
  cap), then the insert — the verifier sealed before it; the store's
  failures `ErrOIDCStore`; `Take(ctx, stateHash) (rec, claimed, err)` —
  the read, the delete-claim (`TakeOIDCFlowState`'s rows affected: 1 =
  won, 0 = lost), the open: `(rec, true, nil)` to exactly one caller,
  `(zero, false, nil)` for unknown or lost, `(zero, false, ErrOIDCSeal)`
  for a row that does not open (removed all the same). D2: the
  transaction's statements and counts run through a PRIVATE `DBTX`
  adapter over the `*sql.Tx` that applies `d.Rebind`, given to
  `dbqueries.New` — never `WithTx` bare (`dbqueries.RebindDB` wraps a
  `*sql.DB` alone). The state value never reaches the store (the provider
  digests it).
  EVIDENCE: `oidc_state.go`; the store pins green (`oidc_state_test.go`).
  IMPL (2.1): `internal/auth/oidc_state.go`: `OIDCFlowRecord`, `ErrOIDCStore`, `ErrOIDCSeal`, `hkdfSHA256`, `seal`/`open`, `Put` (ONE `Write.BeginTx`: sweep, two counts, the verdict, the insert, COMMIT on a refusal too), `Take` (read, delete-claim, open), `OIDCStateDigest`, `txRebindDB` (the private `DBTX` adapter, never `WithTx` bare).
- [x] 2.2 The store pins (`oidc_state_test.go`, SQLite through
  `testDB`): P1 THE REPLICA PIN (two stores over one `*db.DB`) — M1 red;
  P2 THE RACE (N concurrent `Take`s, one winner) — M2 red; P3 THE SWEEP —
  M3 red; P4's store half (the verdict after eight puts from one IP across
  two stores; a concurrent pair from one IP cannot overshoot on SQLite) —
  M4, M4b red; P9 THE ROW (the digest column, never the value); P16 THE
  FAILURE'S CLASS (a store over a closed `*db.DB`) — M16 red; P19 THE
  SEAL AT REST (a plain-SQL read of the raw column; the round trip; a
  ciphertext copied into another row does not open; the KDF's RFC 5869
  Test Case 1 vector) — M19 red; P20 THE
  PEPPER (pepper A seals, pepper B refuses: `ErrOIDCSeal`, the row
  removed, no plaintext; A opens) — M20 red.
- [x] 2.3 The Postgres leg (P17): a `startPG`-shaped helper in the auth
  tests (a copy of `internal/ops/gc_postgres_test.go`'s: testcontainers
  `postgres:17-alpine`, `db.Open`, `Migrate`, skip without docker); P1,
  P2, P9 and P20 on it — P1's run is `Put`'s transaction through the
  rebind adapter (D2's net: `WithTx` bare is a `$n` syntax error there).
  EVIDENCE: `oidc_state_pg_test.go` (or the same file's PG leg); its skip line when docker is absent; CI's leg runs it.
  IMPL (2.3): `internal/auth/oidc_state_pg_test.go` (`startPG`, testcontainers `postgres:17-alpine`): `TestOIDCStateStorePostgres` PASS on docker (`22-auth-pg-leg.log`) — P1, P2, P9, P19, P20 and the sweep/verdicts through the adapter; M17 (`WithTx` bare) red there (`mutants/M17.log`).
  IMPL (2.2): `internal/auth/oidc_state_test.go`: `TestOIDCStateStoreReplicaPin` (P1), `…TakeRace` (P2), `…Sweep` (P3), `…Caps` (P4's store half, with the deterministic counts-inside leg), `…RowShape` (P9), `…FailureClass` (P16), `…SealAtRest` (P19), `…Pepper` (P20), `TestHKDFSHA256RFC5869` (the RFC's cases 1 and 3) — `90-auth-pins-final.log` (36 PASS); mutants red: M1, M2, M3, M4, M4b, M16, M19, M20 (`mutants/M*.log`).

## 3. The provider (design §3, §6.7; P4–P8, P11)

- [x] 3.1 `internal/auth/oidc.go`: `NewOIDCProvider(cfg, store)`; the
  header rewritten (the PKCE paragraph and the "State is IN MEMORY by
  decision (design.md D4)" paragraph → the database row, the supersession
  recorded; `grep -c "IN MEMORY" internal/auth` = 0); `pending`,
  `pendCount`, `sweepLocked` and `StateNext` removed (the mutex guards the
  discovery cache alone); `StartLogin` — discovery, the redirect URI
  bound (`ErrOIDCRedirectURI` past 2048 bytes, before any write), the
  mint, `Put`, the two cap verdicts mapped to `ErrOIDCBusy` with today's
  texts; `Redeem(ctx, stateParam, cookieState, code)` — the binding
  check, `Take`, `ErrOIDCSeal` → `ErrOIDCState` "cannot be opened" (the
  cause logged), the expiry, the issuer, the exchange with `rec.Verifier`
  and `rec.RedirectURI`, userinfo; the next path answered with the
  identity (its carrier is the implementer's); a nil store →
  `ErrOIDCStore` from both state calls.
  EVIDENCE: `oidc.go`; `TestOIDCFlowBoundNext` re-pinned on the new carrier.
  IMPL (3.1): `internal/auth/oidc.go`: `NewOIDCProvider(cfg, store)`, `ErrOIDCRedirectURI`, `OIDCMaxRedirectURIBytes`/`OIDCMaxNextBytes`, `OIDCIdentity.Next`, `StartLogin` (the bound, `Put`, the verdicts → `ErrOIDCBusy` with today's texts), `Redeem(ctx, stateParam, cookieState, code)` (Take, `ErrOIDCSeal` → `ErrOIDCState`, the expiry, the issuer before any issuer call, the exchange with the row's URI and verifier); `pending`, `sweepLocked`, `StateNext` gone; `grep -c "IN MEMORY" internal/auth` = 0; `TestOIDCFlowBoundNext` re-pinned on `Next`.
- [x] 3.2 The provider pins (`oidc_test.go`, re-based on `testDB`):
  `newTestProvider` builds the store (the test pepper); the standing pins
  keep their names and laws (`TestOIDCPKCERoundTrip`,
  `TestOIDCVerifierTheft`, `TestOIDCStateBinding`, `TestOIDCStateExpiry`,
  `TestOIDCDiscoveryPoisoning`, `TestOIDCUserInfoStrictness`,
  `TestOIDCFlowBoundNext`, `TestOIDCPerIPFlowCap`, `TestOIDCRedirectPolicy`);
  new: P4 THE CAPS ACROSS REPLICAS (two providers over one DB) — M4 red;
  P5 EXPIRY (the `Now` seam; the row gone) — M5 red; P6 ISSUER (the
  stub's token-endpoint counter at zero) — M6 red; P7 REDIRECT URI (the
  stub records the authorize request's `redirect_uri` per code and the
  token endpoint requires equality) — M7 red; P8 NO LOGS (the capturing
  handler of `log_secrets_law_test.go`: the start, a success, every
  refusal, a store failure) — M8 red; P9's legs (the `redirect_uri`
  column ≤ 2048 bytes — M9b; a 2049-byte base refuses the start, no row)
  — M9 red; P11 NO FALLBACK — M11 red.
  EVIDENCE: `oidc_test.go`, `log_secrets_law_test.go`'s NEW OIDC leg; the mutants under `mutants/`.
  IMPL (3.2): `internal/auth/oidc_test.go` re-based on `testDB` (the stub gains the `redirect_uri` law and `tokenCalls`): the nine standing pins green; new `TestOIDCCapsAcrossReplicas` (P4), `…StateExpiry` (P5, the row gone, no token call), `…StateForeignIssuer` (P6), `…RedeemPresentsStoredRedirectURI` (P7), `…RedirectURIBound` (P9b), `…ProviderWithoutStore` (P11), `…StoreFailureClass` (P16) — `90-auth-pins-final.log`; M5, M6, M7, M9, M9b, M11 red.
- [x] 3.3 `internal/auth/lint_resources_z7_internal_test.go`: the
  constructor's second argument (a nil store — the seams it reaches never
  touch the state); `internal/auth/secrets_class_law_test.go`: the header
  comment gains the clause of design §6.5 (the verifier is a replayed
  protocol secret, SEALED at rest in the state row under the
  pepper-derived key; the SHAPE law stands). A VERBATIM-TRIVIAL fold if
  the reviewer prefers.
  EVIDENCE: both files; the package's lint pins green.
  IMPL (3.3): `lint_resources_z7_internal_test.go` (the nil store), `secrets_class_law_test.go` (the header's at-rest clause); `log_secrets_law_test.go`'s NEW OIDC leg `TestOIDCFlowSecretsNeverLogged` (P8, the capture's sentinel) PASS; M8 red.

## 4. The handlers and the wiring (design §3, §6.8, §10; P10, P12–P15)

- [x] 4.1 `internal/server/middleware_auth.go`: the provider is built
  with `auth.NewOIDCStateStore(s.db, pepper)` beside `NewSessionStore`
  (the same pepper `initAuth` resolved); the boot line "oidc login
  active" gains `state_store=database` and `verifier=sealed`.
  EVIDENCE: `middleware_auth.go`; P12 proves the wiring.
  IMPL (4.1): `internal/server/middleware_auth.go`: `auth.NewOIDCStateStore(s.db, pepper)` beside the provider; the boot line's `state_store=database`, `verifier=sealed`; `TestOIDCStateRowIsTheFlow` (P12) and `TestOIDCStateReplicaAtTheServer` (P13) PASS; M12/M13 (no store at the wiring) red on both.
- [x] 4.2 `internal/server/routes_oidc.go`: `handleOIDCLogin` maps
  `ErrOIDCRedirectURI` to 400 with an operator pointer, `ErrOIDCStore` to
  a logged `s.writeErr`, between the 503 and the 502;
  `handleOIDCCallback` drops the `StateNext` call, maps `ErrOIDCStore` to
  a logged `s.writeErr` before the switch, reads the next path from
  `Redeem`'s answer and RE-RUNS it through `oidcNext` before
  `oidcFinish` (D6); `oidcNext` drops a path longer than 2048 bytes to
  the default (P10); the file's header comment names the store. The
  cookie, the deletion cookie, the limiter, the audit rows and the slugs
  are untouched.
  EVIDENCE: `routes_oidc.go`; `./devtool test 'OIDC' internal/server` green.
  IMPL (4.2): `internal/server/routes_oidc.go`: the 400 `oidc-redirect-uri`, the two `ErrOIDCStore` → logged `writeErr`, the `StateNext` call gone, `next := oidcNext(ident.Next)`, `oidcNext`'s 2048-byte bound, the header; `TestOIDCStateRowIsData` (P9c), `TestOIDCNextBoundAtTheServer` (P10), `TestOIDCStateReplayAtTheServer` (P14), `TestOIDCStateStoreFailureAtTheServer` PASS (`92-server-oidc-family-final.log`, 33 PASS); M9c, M10 red; M2 at the wire (`mutants/M2wire.log`) red.
- [x] 4.3 `internal/server/export_test.go` (D4): ONE exported swap for
  P13 — a test file of package server, no production file touched (the
  bridge's own doctrine): e.g. `SwapOIDCProvider = func(s *Server, p
  *auth.OIDCProvider) { s.oidc = p }`. `it_oidc_test.go`: the stub gains
  the OAuth `redirect_uri` law (recorded per code at authorize, required
  equal at the token endpoint); the helpers unchanged.
  `it_oidc_state_test.go` (new): P12 THE WIRING (one row after the start
  — the digest of the cookie's value, the `next_path`; none after the
  callback); P13 THE REPLICA AT THE SERVER (a FRESH provider over
  `e.dbh` and the same pepper replaces `e.srv.oidc` through the swap
  between the start and the callback: `sso=ok`, a session, the row gone)
  — M13 red; P14 THE REPLAY (the same callback and cookie twice:
  `sso=ok`, then `sso=err&reason=state`; one session row, one
  `user.login` row); P9's `//host` row lands without `next` — M9c red;
  P10 (a 2049-byte `?next=` lands without `next`; a 2049-byte base → 400).
  EVIDENCE: `export_test.go`, `it_oidc_state_test.go` green; the standing `TestOIDC*` and jit pins green untouched (P15).
  IMPL (4.3): `internal/server/export_test.go`: `SwapOIDCProvider` (one exported swap, a test file of package server); `it_oidc_test.go`'s stub records `redirect_uri` per code and requires equality at the token endpoint; `it_oidc_state_test.go` (new): P12, P13, P14, P9's `//host` row, P10, the store failure's 500.

## 5. The docs (design §9; the `docs` delta)

- [x] 5.1 `docs-site/docs/self-hosting/auth.md`: "The sign-in state"
  under "Single sign-on (OIDC)" — a database row per round-trip, redeemable for ten minutes at most; its row is removed by the next sign-in start
  (single-use by deletion); any replica finishes a sign-in another
  started; the verifier sealed with a key derived from
  `TESTORAMA_KEY_PEPPER` (with more than one replica every replica runs
  the same pepper — already the sessions' law) and never logged; the
  hosted MCP endpoint still needs session affinity (the link to the
  Kubernetes page).
- [x] 5.2 `docs-site/docs/self-hosting/kubernetes.md`: the replica
  bullet, the count and the scenario per the `docs` delta (the two
  bullets — single sign-on in the database with its sealed verifier, the
  hosted MCP endpoint in memory — citing `(*OIDCStateStore).Put` and
  `.Take`, `internal/auth/oidc_state.go`; session affinity for the hosted
  MCP endpoint alone at two or more replicas).
- [x] 5.3 `docs-site/docs/self-hosting/serverless.md`: "Multi-instance
  correctness" gains the clause of the `docs` delta's ADDED letter (one
  bullet after "Live test runs").
  EVIDENCE: the three pages; `dev docs` (the build) green; `grep -c "in memory by a recorded decision" docs-site` = 0.
  IMPL (5.3): `docs-site/docs/self-hosting/serverless.md`: the two bullets after "Live test runs"; `40-docs-build.log`: the strict docs build SUCCESS (`[SUCCESS] Generated static files`, `check-explorer-assets: OK`); `grep -c "in memory by a recorded decision" docs-site` = 0.
  IMPL (5.2): `docs-site/docs/self-hosting/kubernetes.md`: the two bullets and the count per the `docs` delta (`(*OIDCStateStore).Put` / `.Take`, `internal/auth/oidc_state.go`; session affinity for the hosted MCP endpoint alone at two or more replicas).
  IMPL (5.1): `docs-site/docs/self-hosting/auth.md`: "The sign-in state" under the single sign-on section — the sharing law ("with more than one replica every replica runs the same pepper, already the sessions' law"), the seal, no session affinity for single sign-on, the hosted MCP endpoint's.

## 6. The gates and the handoff

- [x] 6.1 Focused: `./devtool test 'OIDC' internal/auth`, `'OIDC' internal/server`,
  `'Upgrade00063\|Sqlc\|Migration' internal/db`, `'Secrets\|LintResources' internal/auth`;
  `dev build`; `dev check`; `dev lint` ONCE at the end;
  `bash scripts/check-org-scope.sh` (the new queries);
  `bash scripts/check-vocabulary.sh`; `./devtool typos`.
  EVIDENCE: the logs under `~/.tmp-ci/oidc-state-logs/`; the mutants under `mutants/` (each red on its pin, every file restored, sha256 before == after).
  IMPL (6.1): `90-auth-pins-final.log` (36 PASS), `91-db-pins-final.log`, `92-server-oidc-family-final.log` (33 PASS), `22-auth-pg-leg.log`, `60-dev-build.log` rc 0, `80-dev-lint.log` (7 hygiene findings on the first run, fixed without directives) → `81-lint-scoped.log` 0 issues → `82-dev-lint-final.log`: the whole tree, 0 issues; `50-org-scope.log` PASS, `70-gate-vocab.log` OK, `71-gate-typos.log` OK (2, the recorded count); the mutants under `mutants/`: 22 runs, every pin red, every file restored (sha256 before == after in each log). `dev check` (the Tier-2 battery) NOT run: the master's quiet-window job.
- [x] 6.2 The handoff names: the files-touched list (the master's
  pathspec), the test tails, the mutants run and where they redded, the
  empty diff under `web/src` (A18's proof: no pixel, the code review
  alone), and anything the spec was silent on.

## 7. The review rounds

- [x] 7.1 The spec review (opus, the security design read as such):
  round 1 GLM-5.4 FIX-FIRST — D1–D6 cured, F1–F8 folded (task 0.2); the
  master's three rulings written into design §11 for now (the owner may
  overrule). Round 2 on GLM-5.3: APPROVED or APPROVED-WITH-FOLDS (A5).
  RECORD: round 1 GLM-5.4 FIX-FIRST (D1–D6, F1–F8); round 2 GLM-5.3
  APPROVED-WITH-FOLDS (two folds applied by the master); the spec
  committed as `95b2cf80`; the three rulings in design §11.
  RECORD (the fix round, A7 — the code review GLM-5.4 FIX-FIRST on `54f7c447`):
  D1 — `handleOIDCCallback` logs the seal failure's cause (one Warn gated on
  `errors.Is(err, auth.ErrOIDCSeal)`, the chain's text: the class and the
  cipher's verdict, no bytes); pinned by `TestOIDCSealFailureIsLogged`
  (`it_oidc_state_test.go`: the capture installed before the env boots, the
  provider swapped for another pepper's — the line names the cause, no line
  carries the state value or a secret's shape); M-D1 (the Warn removed) red
  (`~/.tmp-ci/oidc-state-logs/fix/mutants/M-D1.log`). D2 — the nonce's
  freshness is OWNED by P19 (`assertFreshNonces`: two seals of one verifier
  under one digest, and two ROWS with one verifier read raw, differ in
  their twelve nonce bytes, never all zero); M-nonce (`rand.Read(nonce[:0])`)
  red (`fix/mutants/M-nonce.log`). D3 — P8 reads the ERROR TEXTS the
  handlers log: every error the seams return in the leg is checked for the
  known secrets and for a minted secret's shape (a 43-char base64url run);
  the leg gains the table-gone store (the put's own statements fail) and a
  KNOWN record's put; the server's store-failure pin asserts no logged line
  carries the shape; M8b (`… put: sweep: %w (record %+v)`) red at the auth
  pin (`fix/mutants/M8b.log`) AND the server pin
  (`fix/mutants/M8b-server.log`). F1 — the `auth.md` line folded verbatim
  (`grep -c "a row no callback consumed is swept by the next start" docs-site/docs/self-hosting/auth.md` = 1).
  EVIDENCE: `fix/{20-auth-family,21-server-family,22-db-pins}.log` (39 + 34
  + 6 PASS, 0 FAIL, 0 SKIP; the Postgres leg ran on Docker),
  `fix/31-dev-lint.log` 0 issues (one run), `fix/40-docs-build.log` SUCCESS,
  `fix/41-gate-vocab.log`, `fix/42-gate-typos.log`. THE MERGE of main with
  the gate (`fix-oidc-gate-keeps-on`, PR #46) awaits the master's word; the
  one conflict (`middleware_auth.go`: the gate's comment after the
  `})` the store rewrites) resolves to the union.
- [ ] 7.2 The code review (the tier the master names for an access
  change): its fix round on the same clone (A7); the master lands by
  pathspec from a clone on the main that carries the gate (design §10),
  strikes the queue entry in `openspec/FOLLOWUPS.md` (the sign-in state
  in the database) and archives the change.
