# Tasks: add-oidc-jit-provisioning

THE LAWS: a private self-contained clone on a lane branch from `main`
(this spec was written at `a65e02b2`; round 1's fix pass kept the base);
the worktree READ-ONLY; logs under `~/.tmp-ci/oidc-jit-logs/`;
`TMPDIR=~/.tmp-ci`; every test through the devtool (`./devtool test
'<Focus>' '<pkg>'` under `scripts/compile-slot.sh` focused, `dev build`,
`dev check`), `dev lint` ONCE at the very end of the implementation pass.
A4: the specs state what a test pins and which mutants red (design §10);
the mechanics are the implementer's. The owner's standing word is in the
proposal, verbatim. The design is `design.md` (twelve sections); the
deltas are under `specs/` (three capabilities — `mcp` MODIFIED,
`auth-tenancy` and `config` ADDED; `build-deltas.py --check --root` under
the logs dir is their proof). Round 1's record:
`_work/briefs/spec-review-add-oidc-jit-provisioning.round1-prereview-glm54.md`
(D1–D7 cured below; F1–F6 folded verbatim).

## 1. The six keys (config; design §2; the config delta)

- [x] 1.1 `internal/config/cfgfile/file.go`: the `[auth]` mirror gains
  `oidc_auto_create_users` (`*bool`), `oidc_roles_claim`, `oidc_org_role_map`,
  `oidc_default_role`, `oidc_require_claim` (`*string`), `oidc_takeover_existing`
  (`*bool`), each with an operator-facing doc comment (the schema's hover);
  the `validKeys` list of `auth` gains the six; `validateConfigFile` runs
  the shape checks with file context (`keyPos`), naming the key and — for
  the map — the offending entry (a trailing comma is an empty entry).
  EVIDENCE: `internal/config/cfgfile/file.go` (`Auth`, `KeySet`, `validateConfigFile`); `22-config-all.log` green.
- [x] 1.2 `internal/auth/oidc_provision.go` (new): `ParseOIDCRoleMap(raw
  string) ([]OIDCRoleRule, error)` (entries in the written order; outer
  whitespace trimmed; a pattern without `,` or `=`, 1–256 characters; a
  role in `OrgRoles`; an entry without `=`, an unknown role, an empty
  entry and a pattern twice are errors naming the entry),
  `ValidateOIDCRolesClaim`, `ValidateOIDCRequireClaim`,
  `(rules) Match(values []string) (role, pattern string, ok bool)` (each
  pattern one anchored regexp — `path.Match`'s `*` stops at `/`; M8b) and
  `ClaimStrings(raw any) []string` + `ClaimPresent(raw any) bool` (design
  §5's shapes; absent is not empty). `config` already imports `auth`; the
  parser is called from the merged validator so the boot fails there.
  EVIDENCE: `internal/auth/oidc_provision.go` (`ParseOIDCRoleMap`, `OIDCRoleMap.Match`, `ClaimStrings`, `ClaimPresent`, `BuildOIDCProvisioning`, `OIDCLoginHandle`, `OIDCDisplayName`); `15-auth-pins.log`; M8a–M8d, M9, M2a red (`mutants/`).
- [x] 1.3 `internal/config/config.go`: the six `Config` fields; the env
  overlay (`envOr`, `envBool`) beside `TESTORAMA_OIDC_SCOPES`;
  `validateOIDCMerged` (or a sibling it calls, run BEFORE its
  "issuer and client both empty → nothing to validate" return) enforces:
  each key needs the pair; the map and the required value need the claim;
  the take-over flag needs the map; the default role is one of the five;
  the map parses. Boot error text follows the house shape (`config:
  TESTORAMA_… (or auth.…): …`).
  EVIDENCE: `internal/config/config.go` (`Config` fields, the env overlay, `validateOIDCProvisioning` before `validateOIDCMerged`) and the keys' FILE spelling, the `[auth]` overlay in `internal/config/file.go` (in the zone by the master's ruling — design §11); `TestOIDCProvisioningEnvValidationMatrix` green; M17 red.
- [x] 1.4 `internal/config/schema.go`: `SchemaMinor` 7 → 8; hints — the
  default role's `enum` built from `auth.OrgRoles` (never a hand list);
  `examples` for the claim and the map; `schemaDefaults` for the default
  role and the two flags; regenerate the goldens (`just config-schema`):
  `schemas/config.latest.json`, `schemas/config.v1.json`.
  EVIDENCE: `schema.go` (`SchemaMinor` 8, hints, defaults), `schema_test.go` (validators, enums, want table, 1.8.0); the goldens regenerated: `13-config-golden.log`, `TestSchemaGolden` green.
- [x] 1.5 `internal/config/export.go`, THE LAW PER SURFACE (D4):
  `ExportTOML` and `oidcJSON` print the two flags and the default role
  with their defaults under a configured pair (as
  `oidc_allow_missing_email_verified` does) and the claim, the map and the
  required value only when set; the commented block that names the keys
  when the pair is off gains the six; `ExportEnv` prints every key always,
  unset included, as it does every key; `DiffSummary` gains one `cmp`
  line per key (today its fixed list names the issuer, the client and the
  scopes only). `examples/demo/testorama.toml` gains the commented keys
  with their defaults and env names (the demo documents every key).
  EVIDENCE: `export.go` (four surfaces) and `examples/demo/testorama.toml`; `TestOIDCProvisioningExports` green; M18b red.
- [x] 1.6 P17 and P18: `internal/config/config_oidc_test.go` — the boot
  matrix: every malformed map shape (no `=`, unknown role, empty entry, a
  trailing comma, a pattern twice), the cross-key laws (map without claim,
  require without claim, the take-over flag without the map, any key
  without the pair, a claim name with a space, a default role outside the
  five), the file and the env spellings, env over file; `TestSchemaGolden`
  green with `schema_version` `1.8.0`; the TOML mirror round-trip
  (`TestOIDCTOMLMirror`'s shape); `TestOIDCExports`' shape per surface:
  none of the three optional keys, the three defaults only under a
  configured issuer, env always; `DiffSummary` carries the lines. M17:
  validation deferred to the sign-in reds the matrix; M18: a key missing
  from the mirror reds the golden and the round-trip; M18b: an import that
  turns the map on shows no diff line.

## 2. The store and the policy (auth; design §4, §5, §6)
  EVIDENCE: P17 and P18 green — `70-overlay-pins.log` (every `TestOIDCProvisioning*`, `--- PASS` quoted, the TOML spelling's three legs included) and `71-config-all-final.log` (the whole package, 0 FAIL: the goldens, `TestSchemaMirrorsClosedKeySet`, `TestSchemaDefaultsMirrorDefaultConfig`); M18 red on `TestSchemaMirrorsClosedKeySet`; M18c — the overlay's `setStr` line of one key dropped: that key's TOML leg red, the env leg green (`mutants/M18c.log`).
- [x] 2.1 `internal/db/migrations/00062_users_oidc_applied_role.sql`: ONE
  portable file (`-- +goose Up` / `-- +goose Down`), a header in the house
  voice, two `ALTER TABLE users ADD COLUMN` statements —
  `oidc_applied_role TEXT NOT NULL DEFAULT ''` (the record) and
  `oidc_role_by_hand INTEGER NOT NULL DEFAULT 0` (the mark) — and the two
  `DROP COLUMN` in Down (00060's precedent); P20: the house's up/down cycle
  test green on both engines (M20: a column missing on Postgres reds it). Append the file to `sqlc.yaml`'s schema list after the `00061` line — `TestSqlcSchemaListIsTheSQLiteView` reds until it does; `dev sqlc` stays unneeded (no sqlc query reads `users`).
  EVIDENCE: `internal/db/migrations/00062_users_oidc_applied_role.sql`, `dev sqlc` (`10-dev-sqlc.log`, `models.go` regenerated), `11-db-pins.log` (`TestSqlcSchemaListIsTheSQLiteView`, the up/down cycle green); M20 red.
- [x] 2.2 `internal/auth/users.go`: `UserRecord` gains `OIDCAppliedRole`
  and `OIDCRoleByHand` (`json:"-"`), read by `scanUser` (the `userCols`
  list gains both columns); the JIT creation — `CreateUserFromOIDC(ctx,
  NewUser, applied string)` (or an option on `CreateUser`): user row +
  membership row + the record in ONE transaction, `instance_admin = 0`
  and the GIVEN role whatever the table holds (the first-user bootstrap is
  never run on this path), the display name cut at 128 runes (D7; M1e),
  `ErrLoginTaken` / `ErrEmailTaken` as today. P6's second leg (M6b).
  EVIDENCE: `users.go`: `UserRecord.OIDCAppliedRole`/`OIDCRoleByHand` (`json:"-"`), `userCols`/`userMemberCols`/the scanners, `CreateUserFromOIDC` (refuses a password, the flag, an empty email); `TestCreateUserFromOIDCNeverBootstraps` green; M1d, M1e, M6b red.
- [x] 2.3 `internal/auth/users.go`: `CountUsers(ctx) (int, error)` (the
  empty-install probe) and `ApplyOIDCOrgRole(ctx, org, userID, derived
  role, via, matched, takeover bool) (verdict, before, err)`: design §6's
  decision table IN ORDER (absent → keep → resume → name / take over →
  release → steady state → apply), and D2's law — ONE transaction: the
  governance lock (`UPDATE orgs SET created_at = created_at WHERE id = ?`),
  the raw read of the stored role, the record and the mark, the verdict,
  the membership write (the same upsert and last-owner guard
  `SetOrgMembership` runs — a `…Tx` seam it shares, never a wrapper around
  it) and the record/mark write; `ErrLastOwner` mapped to the REFUSED
  verdict (the caller proceeds); a test hook between the compare and the
  write (M12e); the principal cache invalidated.
  EVIDENCE: `users.go`: `CountUsers`, `ApplyOIDCOrgRole` (the table in order, ONE transaction under the governance lock, the `oidcRoleSyncHook`), `setOrgMembershipTx` (the seam `SetOrgMembership` now shares); `TestApplyOIDCOrgRole*` green; M10b–M15b red.
- [x] 2.4 The store-level pins (`internal/auth/oidc_test.go` or a new
  `oidc_provision_test.go`, `users_test.go`), table-driven where a table
  reads best: P8 (the scenario's five claims; `team-a/x-dev` under
  `team-*-dev`; case) and P9 (an array, one string, non-strings skipped,
  an object → empty) — M8a–M8d, M9; P24 (absent vs empty) — M24; P6's
  second leg; P10's record semantics and the steady state (C = A = R
  writes nothing) — M10b, M10c; P11 (NAME under the key off, TAKE OVER /
  ADOPTED under it on) — M11, M11b; P12 — D1's sequence walked step by
  step (the edit → `released` and the mark; the claim absent → the
  `absent` row; `viewer` equal to the hand value, then `developer` → no
  write, no row; C := A → `resumed`, then the map applies; the hook leg
  of M12e) — M12, M12b, M12c, M12d, M12e; P13
  (the last owner, repeated) — M13; P14 (the suspension) — M14; P15 at
  the store — M15, M15b.

## 3. The callback (server; design §3, §4, §7, §9)
  EVIDENCE: `internal/auth/oidc_provision_test.go`, `users_oidc_test.go`; `15-auth-pins.log`, `23-auth-families.log` green.
- [x] 3.1 `internal/auth/oidc.go`: `OIDCIdentity` gains the raw userinfo
  claims map (or `Roles any` under the configured name; `ClaimStrings` /
  `ClaimPresent` read it at use). `auth.OIDCConfig` carries the compiled policy (the five keys
  resolved at boot — and the sixth, the take-over flag, beside them);
  built in `internal/server/middleware_auth.go`, where the boot line
  beside "oidc login active" records the six keys (the entry count; when
  the sync is on, that it applies to the accounts it made at once and to
  the others only under the take-over key). No `Server` field
  (`server.go` is no lane's zone).
  EVIDENCE: `internal/auth/oidc.go` (`OIDCIdentity.Claims`, `OIDCConfig.Provisioning`), `middleware_auth.go` (the policy built once, the boot line, the sync's warning); no `Server` field; `server.go` untouched.
- [x] 3.2 `internal/server/routes_oidc.go`, `handleOIDCCallback`, in the
  order of design §3: the limiter stays FIRST (P23; M23); the
  required-claim gate, an absent claim refusing (P7; M7a, M7b); the
  bound-disabled refusal before the mint (P5; M5); the JIT creation on the
  email bootstrap's NOT-FOUND branch (the empty-install probe P6 / M6a;
  the login fallback and the collision refusal P2 / M2a, M2b; the
  verified law P3 / M3; the duplicate P4 / M4; the display name cut P1 /
  M1e; the record written at creation; the `user.oidc.create` row; the
  binding through `LinkOIDCIdentity`); the role sync for every path
  through `ApplyOIDCOrgRole` (P10–P14, P24; M10a–M10c, M11, M11b, M12–M12e,
  M13, M14, M24; the admin flag P15 / M15, M15b), each verdict's audit row
  as design §9 names it (`Actor: system`, `Target: user:<id>` for the
  role rows); `fail` records the reason slug in `After` (P22; M22, M22b).
  EVIDENCE: `routes_oidc.go`: `handleOIDCCallback` in design §3's order, `oidcCreateAccount`, `errOIDCNoAccount`, `fail`'s reason slug; `21-server-jit.log` green.
- [x] 3.3 The stub issuer (`it_oidc_test.go`, `idpUser`) gains `groups`
  (any shape, absent included), a `name` and a `preferred_username` of its
  own, read from the authorize query; the legs P1–P7, one server leg of
  P8, P10–P16, P22 (every new cause's Location and its
  `user.login.failed` row), P23 (a drained per-IP bucket: 429 at the
  callback, no row beyond the limiter's, no write) and P24 in
  `it_oidc_test.go` (a new file `it_oidc_provision_test.go` reads well);
  P16 rides `TestMCPHostedCredentialMatrix`'s recipe with auto-create on.
  EVIDENCE: `it_oidc_test.go`'s stub gains `groups`/`name`/`preferred_username`; `it_oidc_provision_test.go` (P1–P8, P10–P16, P22–P24 server legs) green: `21-server-jit.log`, `42-final-server.log`.
- [x] 3.4 P19: the four standing pins unchanged and green
  (`TestOIDCAdversarialIdentity`, `TestOIDCDuplicateEmailFailsClosed`,
  `TestOIDCMissingVerifiedClaimRefused`,
  `TestOIDCIdentityBindingSurvivesEmailChange`); the callback's header
  comment and the "no auto-provisioning" sentence in `routes_oidc.go`
  name the flag.

## 4. The docs (design §11)
  EVIDENCE: `20-server-standing.log`, `24-server-families.log` green (the four standing pins unchanged; the callback's comments name the flag).
- [x] 4.1 `docs-site/docs/self-hosting/auth.md`: a new subsection under
  "Single sign-on (OIDC)", "Accounts created at first sign-in, roles
  from claims": the keys table (file, env, default), the laws (boot
  validation — a trailing comma in the map fails it; the map is the
  switch; the sticky hand — an administrator's edit takes the account out
  of the map's reach until an administrator sets the role back to the
  record's value, the last `user.oidc.role` row's after-value; the
  log-only take-over of pre-existing accounts and its key; an absent
  claim changes no role, loudly; a sole owner outside every owner entry
  is refused at every sign-in until a second owner exists; the
  required-claim gate; the empty install; the opt-in's reach — under `oidc_allow_missing_email_verified` a MISSING claim creates accounts too, a creation-time trust as much as a mapping-time one; the login cure — a login that cannot be derived or is taken lands `no-account`, and an administrator pre-creates the account with the verified e-mail so the e-mail bootstrap binds it), the audit actions
  (every role row named), and the worked Zitadel walkthrough: the roles
  as project role keys (`platform-admin`, `team-<name>-admin`,
  `team-<name>-dev`), the `groupsClaim` action (Zitadel's own example:
  `api.v1.claims.setClaim("groups", …)` from `ctx.v1.user.grants`),
  attached to the "Complement Token" flow under BOTH triggers ("Pre
  Userinfo creation" and "Pre access token creation" — Testorama reads
  userinfo), "Allowed To Fail" checked, the administrators granted
  `platform-admin` FIRST, then the env block of the ask with
  `auth.example.com` for the issuer. Never the report's hostnames.
  EVIDENCE: `docs-site/docs/self-hosting/auth.md`: the keys table, the laws, the audit actions, the Zitadel walkthrough with the action script and the env block (`auth.example.com`); `30-docs-build.log` SUCCESS.
- [x] 4.2 `docs-site/docs/self-hosting/configuration.md`: the key table
  gains one row for the six keys pointing at the auth page;
  `troubleshooting.md`'s SSO row says when an account is created and
  lists the three new `no-account` causes; `docs-site/docs/developers/mcp.md`'s
  "no auto-provisioning" sentence is scoped to the bearer lane (true
  there whatever the flag); `examples/compose/zitadel-postgres/README.md`'s
  "there is no auto-provisioning" gains "(unless
  `TESTORAMA_OIDC_AUTO_CREATE_USERS=true`)". The key-error lane's line for
  this page (the key response's `data.token`) is the master's fold.

## 5. The one UI surface (design §9; the UI review is owed; deferrable)
  EVIDENCE: `configuration.md` row, `troubleshooting.md` SSO row, `developers/mcp.md` bearer sentence, the compose README's sentence; `30-docs-build.log` SUCCESS.
- [ ] 5.1 DEFERRED by the master's ruling on round 2 (2026-12-18): the
  sentence is a follower's, NOT this change's — this change moves no
  pixel and owes the code review alone (A18); `LoginView.vue` and
  `auth.spec.ts` are untouched, P21 is dropped from this change's pins.
  The text as approved, for the follower: `web/src/views/LoginView.vue`: `SSO_REASONS['no-account']` =
  "No Testorama account is available for your single sign-on identity.
  Ask an admin." — the one string; `web/tests/auth.spec.ts`: the pin
  expects "No Testorama account is available" (P21). A text pair of the
  error state (before/after, both themes, 1440 and 390) is the UI
  review's evidence. If the owner defers it, the task is dropped whole
  and the sentence stays as it is.

## 6. The gates and the handoff

- [x] 6.1 Focused: `./devtool test 'OIDC' internal/server`,
  `'OIDC' internal/auth`, `'OIDC' internal/config`, `'Schema' internal/config`,
  `'Sqlc' internal/db`, `'Migration' internal/db` (the Focus strings the
  implementer names); `dev build`; `dev check`; `dev lint` ONCE at the
  end; `bash scripts/check-vocabulary.sh`; `./devtool typos`.
  EVIDENCE: `40-final-auth.log`, `71-config-all-final.log` (the whole
  config package green), `42-final-server.log`, `50-dev-build.log` rc 0,
  `51-dev-lint.log` (0 issues — the third whole-tree run; the first two
  were red on the test files' hygiene alone, fixed without directives),
  `72-lint-scoped.log` / `73-lint-scoped-no-fow.log` (the touched
  packages after the overlay: 0 issues), `gate-vocab.log`,
  `gate-typos.log`; the mutants under `mutants/` (43 of 43 red on their
  pins, every file restored, sha256 before == after).
- [x] 6.2 The handoff names: the files-touched list (the master's
  pathspec), the test tails, the mutants run and where they redded, the
  zone note (the `auth.md` fold for the sibling lane), and anything the
  spec was silent on.

## 7. The review rounds

- [x] 7.1 Round 1 (GLM-5.4, FIX-FIRST): D1–D7 cured in design §2–§6, §9,
  §10, §11 and the two ADDED letters; F1–F6 folded verbatim (their greps
  in the lane's record). Round 2's verdict and folds land here (the
  master applies VERBATIM-TRIVIAL items, A8; a logic change re-opens
  design §6). Round 2 (GLM-5.3): APPROVED-WITH-FOLDS — F7 (design §5's
  absent sentence) applied by the master; the SPA sentence deferred (5.1).
  The master's zone ruling (2026-12-18): `internal/config/file.go` is this
  change's — a zone-map correction (design §11), never a scope growth.
- [x] 7.2 The code review (GLM-5.4, FIX-FIRST on D1), the fix round on
  `c21be6cd`: D1 — `&& !u.Disabled` deleted from `setOrgMembershipTx`'s
  last-owner guard in `internal/auth/users.go` (the master's ruling: the
  seam is the admin route's guard lifted out UNCHANGED — byte for byte
  main's `SetOrgMembership` body, the upsert's raw-string indentation
  restored too); the pin `TestSetOrgMembershipGuardsUserDisabledSoleOwner`
  (`users_oidc_test.go`): RED on the tip with the clause
  (`80-guard-pin-tip-red.log`), GREEN after the cure
  (`81-guard-pin-cured-green.log`). F1 — the walkthrough's two lines in
  `auth.md`, the record's exact text (its greps 1/1 and 0/0). N1 —
  `TestOIDCJITBypassedValidationTurnsProvisioningOff`
  (`it_oidc_provision_test.go`, `82-n1-pin.log`): a malformed map built in
  code past the boot validation turns provisioning AND the gate off —
  today's law, pinned (design §12.11). N2 queued (design QUEUED, the
  proposal). N3 recorded, no change. Re-run on the cured tree: `dev build`
  (`90-fix-build.log`), the auth package whole (`91-fix-auth-whole.log`,
  `ok … 281.417s`), the sticky-hand/transaction/last-owner pins quoted
  (`94-fix-auth-apply-pins.log`), the config `TestOIDCProvision*`
  (`92-fix-config-provision.log`), the server `TestOIDC` — 25 PASS, 0 FAIL
  (`93-fix-server-oidc.log`); M12e, M12c, M12d red and restored
  (`mutants/M12{e,c,d}.log`); gofmt clean; `dev lint` 0 issues
  (`95-fix-dev-lint.log` — the fifth run in all); vocabulary, typos,
  `openspec validate --strict`, the assembler 0 lost.
