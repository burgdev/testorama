# Design: add-oidc-jit-provisioning

An access change, read from the code at `main` `a65e02b2`: the login
plane's callback (`internal/server/routes_oidc.go`, `handleOIDCCallback`),
the store (`internal/auth/users.go`), the identity mapping
(`internal/auth/oidc.go`, `OIDCIdentity`, `userinfo`), the config
(`internal/config/config.go`, `validateOIDCMerged`; `cfgfile/file.go`;
`schema.go`; `export.go`) and the root letters (`openspec/specs/mcp/spec.md`
— the SSO requirement lives THERE, not in `auth-tenancy`; hence a third
delta). No server was started for this spec; every fact below is read from
the tree. Round 1's fix pass (GLM-5.4, FIX-FIRST) rewrote §6 around the
master's four defaults (§12), D2's transaction, D3's steady state, D4's
export law and D7's bound. The user's item 4 and the owner's word are
carried verbatim in the proposal; this design decides what they left
silent and says why (§12).

## 1. The callback as it stands

`handleOIDCCallback`: the limiter (`oidcLimiterAllow`) first; state +
PKCE + userinfo (`Redeem`); then the BINDING decides —
`UserByOIDCIdentity(issuer, sub)`; a bound account is minted a session
whatever its `Disabled` flag (the flag is enforced only at resolve time
by `PrincipalFor`, so the audit reads `user.login` for a refused account
— §3 tightens it). No binding → the email bootstrap: unverified (or
absent) → `email-unverified`; `GetUserByEmail` → unknown, duplicate (the
store refuses to pick a row) or disabled → `no-account` ("no account
oracle"); found → `LinkOIDCIdentity` + `user.oidc.link`. Identity comes
from USERINFO only (`preferred_username`, `name`, `email`,
`email_verified` are already parsed; the ID token is never read).

The store: `CreateUser` validates the login handle (`loginRe`:
lowercase-first, 3–64 of `[a-z0-9_.-]`; it lowercases), the email, the
org, the role (default `viewer`), bounds no display name, and runs THE
FIRST-USER BOOTSTRAP — an empty `users` table makes the new row
`instance_admin` + `owner` (`TestFirstUserBootstrap`). `SetOrgMembership`
is a partial update (a `nil` role or `nil` disabled keeps that column)
under the last-owner guard (`ErrLastOwner`, one org-locked transaction —
`withLastOwnerGuard`'s law: "never a racy read-then-write").
`model.DefaultOrgID` is the migration-seeded org; v1 is single-org.
`org_members` has no `updated_by`: nothing records WHO last set a role.

## 2. The six keys (the config delta's letter is the law)

| `[auth]` key | env | default | validated at boot |
|---|---|---|---|
| `oidc_auto_create_users` | `TESTORAMA_OIDC_AUTO_CREATE_USERS` | `false` | boolean; needs the issuer + client pair |
| `oidc_roles_claim` | `TESTORAMA_OIDC_ROLES_CLAIM` | *(off)* | 1–128 chars of letters, digits, `_ - . : /`; needs the pair |
| `oidc_org_role_map` | `TESTORAMA_OIDC_ORG_ROLE_MAP` | *(off)* | `pattern=role` entries, commas between; needs the pair AND the claim |
| `oidc_default_role` | `TESTORAMA_OIDC_DEFAULT_ROLE` | `viewer` | one of `auth.OrgRoles`; needs the pair |
| `oidc_require_claim` | `TESTORAMA_OIDC_REQUIRE_CLAIM` | *(off)* | one value, 1–256 chars, no glob; needs the pair AND the claim |
| `oidc_takeover_existing` | `TESTORAMA_OIDC_TAKEOVER_EXISTING` | `false` | boolean; needs the pair AND the map |

THE MAP IS THE SWITCH. The role sync (§6) runs when the map is set; the
claim alone reads values for the required-claim gate and nothing else.
Why: an operator who sets only `oidc_roles_claim` for the gate must not
find every account re-roled to the default at its next sign-in.

THE MAP'S SHAPE. Entries in the written order; whitespace around an
entry and around its `=` is trimmed; the pattern is 1–256 characters
without `,` or `=` (a group name carrying either cannot be written —
queued, §12); `*` matches any run of characters INCLUDING `/`, `?` one
character, the match anchored and case-sensitive; the role is one of the
five. Refused at boot, naming the key and the entry: no `=`, an unknown
role, an empty entry (a trailing comma is one), a pattern written twice
(a shadowed entry is a misconfiguration, never a silent "first match
wins"). The map is parsed ONCE at boot (`auth.ParseOIDCRoleMap`, beside
`OrgRoles` — `config` already imports `auth`); the compiled policy (the
rules and the five scalar keys) rides `auth.OIDCConfig`, built in
`middleware_auth.go`, beside `s.cfg` — the sign-in path never parses a
string and no `Server` field is added (`server.go` is no lane's zone).
Mechanic for the implementer: `path.Match`'s `*` stops at `/`, so the
patterns translate to one anchored regexp each (M8b keeps it honest).

The file spelling round-trips through the TOML mirror as `oidc_scopes` does
(that key is a TOML array in the file and a comma-separated string in the
environment; the map is a string in both). `SchemaMinor` 7 → 8.

THE EXPORT LAW, PER SURFACE (the three disagreed in round 1's text):
`ExportTOML` and `oidcJSON` print the two flags and the default role with
their defaults under a configured pair — as `oidc_allow_missing_email_verified`
does today — and the claim, the map and the required value only when set;
the commented block that names the keys when the pair is off gains the
six; `ExportEnv` prints every key always, unset included, as it does
every key; `DiffSummary` (the `config import` preview) gains one `cmp`
line per key — today its fixed list names the issuer, the client and the
scopes only, so a map switched on by an import would show no diff line.

## 3. The callback's new order

0. THE LIMITER, FIRST — `oidcLimiterAllow`, as today; the new work adds
   no request and every step below sits under it (P23).
1. state, exchange, userinfo — unchanged.
2. THE REQUIRED-CLAIM GATE (§7): on every sign-in, before any lookup.
3. the binding lookup — unchanged. NEW: a bound account that is
   `Disabled` → `no-account` here (no session row, no `user.login` row).
4. no binding → the email bootstrap, unchanged up to `GetUserByEmail`:
   unverified → `email-unverified`; found (enabled) → bind; disabled or
   duplicate → `no-account`; NOT FOUND: auto-create off → `no-account`
   (today's letter, byte for byte); on → §4 and §6.
5. THE ROLE SYNC (§6) when the map is on — for a created account, a
   first binding and a bound return alike.
6. mint, `user.login`, cookie, redirect — unchanged.

The resource-server lane (`oidc_rs.go`: bearer access tokens mapped
through the binding) is untouched: it never creates, never re-roles
(P16). The binding law is untouched: a JIT account is bound by the same
`LinkOIDCIdentity`, and a changed email at the IdP never remaps it.

## 4. Creation (`auth.oidc_auto_create_users`)

- THE EMPTY INSTALL REFUSES. The JIT path counts `users` first: zero →
  `no-account`, a log line naming the cause. The first account is the
  operator's (`POST /api/v1/admin/users`, `TestFirstUserBootstrap`'s
  law) and never a sign-in's: the bootstrap mints the instance admin.
- THE CREATION NEVER BOOTSTRAPS. The store method the callback calls
  inserts the user row + the membership row + the record (§6) in ONE
  transaction with `instance_admin = 0` and the derived role, whatever
  the table holds — the count above is policy, this is the guarantee (a
  delete landing between a count and an insert cannot mint an admin
  through `CreateUser`'s own probe).
- THE LOGIN: `preferred_username` trimmed and lowercased, then
  `validateLogin`; not a handle (Zitadel's is often email-shaped) → the
  email's local part under the same rule; neither → `no-account` (the
  cause in the log). A login another account holds → `no-account` (the
  unique key would refuse anyway; the check comes first so nothing is
  half-made): the operator pre-creates that account with the verified
  email and the email bootstrap binds it — documented.
- THE DISPLAY NAME: `name` trimmed, CUT AT 128 RUNES
  (`utf8.RuneCountInString`; the house's bound — `(*Service).UpsertLabelKind`'s
  128 — counts an identifier's bytes; a name is prose, so the count is
  runes and a CJK name is not cut at 42 characters), blank → the login
  (M1e). The userinfo body may be 1 MiB; this is the first self-service
  write into `users.display_name`.
- THE ORG: `model.DefaultOrgID`. No knob: v1 is single-org (queued, §12).
- THE ROLE: the map's (§5) when the sync is on, else
  `oidc_default_role`; with the map on and the claim ABSENT at the
  creating sign-in, the default role (§5). NO PASSWORD: the row's hash
  is empty; the local login refuses as for any password-less account.
- THE RECORD: the creation writes it with the role it gave, the map on
  or off — an account the creation made is the map's from its first
  breath, never "pre-existing" (§6); an administrator's later edit is
  caught by the mark like any other.
- THE BINDING: `LinkOIDCIdentity` as today. A failed link is logged
  (`idp` reason) and heals itself — the next sign-in finds the account
  by its email and binds it.
- THE AUDIT: `user.oidc.create` (Actor `user:<id>`, Target
  `oidc:<issuer>:<sub>`, After `{login, email, display_name, org,
  org_role, instance_admin: false, via}`), then today's
  `user.oidc.link`, then today's `user.login`.

## 5. The derived role

The claim is read from USERINFO under `oidc_roles_claim`. SHAPES: an
array of strings is the list; one string is split on whitespace and
commas; non-string members are skipped (skipping can only LOSE a match —
fail-closed); any other JSON shape reads as the empty list. The list is
matched against the entries in the written order; the first entry whose
pattern matches ANY value wins; no match → `oidc_default_role`. `via` is
`map:<pattern>` or `default`; the matched value rides the audit row.

ABSENT IS NOT EMPTY (the master's default, §12.4). A MISSING claim — the
configured name absent from userinfo (a mistyped name; a failed Zitadel
action under the docs' own "Allowed To Fail") — changes NO role: the
sync writes one `user.oidc.role.absent` row naming the claim and the
stored role and nothing else. Only an EMPTY reading gives the default
role — an explicit `[]`, a blank string, or any other present shape
(the shapes above read it as the empty list); a MISSING claim never
does. Why: D1's sequence — an IdP dip
read as the empty list is a mass demotion to the default at one sign-in.
An account CREATED at such a sign-in gets the default role with its
record written and the same absent row. The gate (§7) refuses an absent
claim: the required value is not in it.

## 6. THE HAND IS STICKY (the master's default, §12.1; the ruling on D1)

The ask: "Apply the roles again at every login, so a role removed in
the IdP is also removed in Testorama." The brief's "a hand-granted role
is kept" needs the sync to know what it wrote and whether an
administrator wrote since. ONE MIGRATION (`00062`), TWO COLUMNS on
`users`, both `json:"-"`:

- `oidc_applied_role TEXT NOT NULL DEFAULT ''` — THE RECORD: the role
  the system (the creation or the map) last applied here; empty = a
  PRE-EXISTING account (made by an administrator, or bound by email
  before the map was turned on).
- `oidc_role_by_hand INTEGER NOT NULL DEFAULT 0` — THE MARK: an
  administrator's hand is on the role; the map stays off it until cleared.

The decision at every sign-in with the map on, taken in this order (C
the raw stored role of the membership row, suspended or not; A the
record; H the mark; R the derived role; K `oidc_takeover_existing`):

| # | the case | verdict |
|---|---|---|
| 1 | the claim ABSENT | nothing changes; one `user.oidc.role.absent` row (§5) |
| 2 | H set, C ≠ A | KEEP: sticky, whatever R — nothing written, no row |
| 3 | H set, C = A | RESUME: the mark clears, one `user.oidc.role.resumed` row, then 5–7 |
| 4 | A empty, K off | NAME: R ≠ C → one `user.oidc.role.deferred` row (C and the wanted R), nothing written; R = C → nothing, no row |
| 4′ | A empty, K on | TAKE OVER: R ≠ C → write R, record R, `user.oidc.role` row; R = C → record R, one `user.oidc.role.adopted` row (the guard may refuse a write → `user.oidc.role.refused`) |
| 5 | A set, C ≠ A | RELEASE: the mark is set, one `user.oidc.role.released` row (C, A); nothing else this sign-in |
| 6 | A set, C = A = R | nothing, no row — the steady state (D3) |
| 7 | A set, C = A ≠ R | APPLY: write R, record R, `user.oidc.role` row (the guard may refuse → `user.oidc.role.refused`) |

ONE TRANSACTION (D2): the org's governance lock (`UPDATE orgs SET
created_at = created_at WHERE id = ?` — the one `withLastOwnerGuard` and
`SetOrgMembership` take), the raw read of C, A and H, the verdict, the
membership write (the same upsert and last-owner guard
`SetOrgMembership` runs, inlined or through a `…Tx` seam — never by
wrapping it from outside) and the record/mark write are ONE transaction.
An administrator's edit either precedes the read (→ RELEASE at 5) or
follows the commit (→ at the next sign-in C ≠ A → RELEASE then); the
sync's write never overwrites it.

WHY STICKY (D1). Round 1's table re-adopted BY VALUE (C = R), and the
IdP could drift onto the hand value: an administrator demotes to
`viewer`; the IdP dips (an absent claim read as the default — `viewer`);
a silent re-arm; the group returns → `developer`: the demotion undone
with no row. The mark makes the hand explicit and independent of R; the
only way back is the administrator's own act — setting the role to the
RECORD'S value, which the last `user.oidc.role` row's after-value shows
(the queued wire field would show it on the user). The detection is lazy
(the first sign-in after the edit) and that is enough: between an edit
and its detection the map writes nothing but at that sign-in, where the
compare sees the edit. No admin control is added (`routes_users.go` is
the key-error lane's zone); "managed by the identity provider" is queued.

THE LOG-ONLY TAKE-OVER (the master's default, §12.2). The record tells
pre-existing accounts from the creation's; K (default off) turns NAME
into TAKE OVER. An administrator's hand on a pre-existing account is
invisible (no record) and needs no protection under NAME — nothing is
written; under TAKE OVER the operator declared the map the source for
every account, and each change has its row. Once adopted (A set), an
account follows the map whatever K is later set to. The docs say so
(task 4.1).

THE LAST OWNER: a write the guard refuses is `user.oidc.role.refused`
with `wanted` and the reason; the sign-in proceeds, the role stays, the
record stays (the next sign-in retries). A sole owner outside every
owner entry is refused — audited — at EVERY sign-in until a second owner
exists: the one repeating row, accepted in round 1; the docs' warning is
the cure. A SUSPENSION stays: the partial update keeps `org_members.disabled`.

## 7. The required-claim gate

`oidc_require_claim`: the list (§5) must contain that exact value, else
`no-account` — before the lookup, so an unauthorized subject never
creates an account, never binds, never mints, and learns nothing (one
shape with the other refusals). A bound subject is gated at its next
sign-in; an ABSENT claim refuses. LIVE SESSIONS ARE NOT REVOKED (the
master's default, §12.3; a claim-loss revocation is queued, §12). The
gate needs the claim key: a value with nothing to read it from refuses
the boot.

## 8. What never changes

- EVERY DEFAULT: with the six keys unset the callback is today's
  letter; the standing pins (`TestOIDCAdversarialIdentity`,
  `TestOIDCDuplicateEmailFailsClosed`, `TestOIDCMissingVerifiedClaimRefused`,
  `TestOIDCIdentityBindingSurvivesEmailChange`) stay green untouched (P19).
- THE LIMITER: the login plane's per-IP cap still answers 429 at the
  callback before the gate, the lookup or any write (P23).
- THE BINDING LAW (issuer, sub) — forever; the email never remaps.
- THE ADMIN FLAG: no claim, no map entry, no sync and no creation path
  writes `instance_admin`; a JIT account is false; a hand-set flag stays
  (P15). The first-user bootstrap is never run by a sign-in (P6).
- THE ADMIN SURFACE: the create ladder, `user.orgrole.set`'s ladder and
  its last-owner guard, per-project roles, groups, space grants,
  standing filters — the sync touches the home-org role alone.
- THE BEARER LANE: never creates, never re-roles (P16).
- THE UNVERIFIED LAW: an explicit `email_verified: false` never creates,
  the opt-in knob or not; a MISSING claim creates only under
  `oidc_allow_missing_email_verified`, as the bootstrap reads it (P3).

## 9. The refusals' one shape, the audit, the log

No new reason slug: every new cause lands `no-account` — the SPA has
one sentence for it and an account oracle stays shut (a caller cannot
tell a disabled account from a gated one). THE ONE UI SURFACE: that
sentence, `LoginView.vue`'s `SSO_REASONS['no-account']`, today says
"Ask an admin to create one" — false for a gated, disabled or duplicate
identity and misleading once accounts create themselves. It becomes "No
Testorama account is available for your single sign-on identity. Ask an
admin." — one string, its unit pin re-pinned (P21); the UI review is
owed for the text pair (A18); the owner may defer it (§12).

The `user.login.failed` row (`fail`) gains `After: {reason}` — the slug
only; the cause an administrator needs (which check, the subject) is in
the server log, never in the browser. New actions: `user.oidc.create`
(§4), then the ROLE ROWS — `user.oidc.role` (Before `{org_role}`, After
`{org_role, via, matched}`), `user.oidc.role.refused` (After `{org_role,
wanted, reason: last-owner}`), `user.oidc.role.released` (After
`{org_role, record}`), `user.oidc.role.resumed` (After `{org_role,
record}`), `user.oidc.role.deferred` (After `{org_role, wanted}`),
`user.oidc.role.adopted` (After `{org_role}`) and `user.oidc.role.absent`
(After `{claim, org_role}`); a kept
role writes no row (no change) and one log line. The two role rows take `Actor: system`,
`Target: user:<id>` — the map's act, not the user's (the house's
third-person actor, as `tus.upload_stored`); `user.oidc.create` keeps
`Actor: user:<id>`, `Target: oidc:<issuer>:<sub>`. The five rows round 1
added — `released`, `resumed`, `deferred`, `adopted`, `absent` — take the
same actor and target.

The boot line beside "oidc login active" records the six keys (the entry
count for the map) and, when the sync is on, that it applies to the
accounts it made at once and to the others only under the take-over key.

## 10. The pins and their mutants (A4: behaviour, not mechanics)

The stub issuer (`it_oidc_test.go`, `idpStub`/`idpUser`) gains
`groups` (any shape, absent included), a `name` and a `preferred_username`
of its own — mechanics, the implementer's. The legs:

| # | the pin (where) | reds when |
|---|---|---|
| P1 | creation on the first sign-in, map off: the account (login = `preferred_username` lowercased, display = `name` cut at 128 runes, canonical email, default org, default role, `instance_admin` false, no password, the record = that role), the binding, `user.oidc.create` + `user.oidc.link` + `user.login`, `sso=ok`, `/api/v1/me` (`internal/server`) | M1a the flag unread; M1b display = login; M1c a role other than the default key's; M1d `instance_admin` true; M1e an uncut long name |
| P2 | the login fallback: `alice.zhang@corp.example` → `alice.zhang`; an unusable local part → `no-account`; a taken login → `no-account`, one account, no binding | M2a no fallback; M2b a suffixed login on collision |
| P3 | an unverified email never creates: explicit false → `email-unverified`, nothing written; absent → created only under the opt-in | M3 creation ordered before the verified check |
| P4 | the duplicate still closed: two rows → `no-account`, no third account, no binding | M4 creation on the lookup's error |
| P5 | a disabled account refused on both paths: no session row, no `user.login` row, no new account | M5 the bound-path check removed |
| P6 | the empty install: count zero → `no-account`, nothing written; and the store's JIT creation called directly on an empty table writes `instance_admin` false and the derived role | M6a the count check removed; M6b the JIT path on the bootstrapping create |
| P7 | the gate: without the value, or with the claim absent → `no-account`, nothing created, bound or minted, the failed row carries the reason; a bound subject gated; with the value → in | M7a the gate after the creation; M7b the gate skipped for bound subjects |
| P8 | first match and glob: the five claims of the scenario (`internal/auth`, table-driven; one server leg) | M8a last match wins; M8b `*` stopping at `/`; M8c case folding; M8d no default on no match |
| P9 | the claim's shapes (array, string, non-strings skipped, other → empty) | M9 a non-list shape failing the sign-in |
| P10 | re-application at the second sign-in: `developer` → the default, the `user.oidc.role` row, the record; and the steady state (C = A = R): nothing written, no row | M10a sync only at creation; M10b the record not written; M10c an audit row on an unchanged role |
| P11 | a pre-existing account (record empty) under the key off: `user.oidc.role.deferred` names C and the wanted R, nothing written, at every sign-in; under the key on: applied with a `user.oidc.role` row, or `adopted` when equal; it follows the map ever after | M11 NAME ignored (applied without the key); M11b the deferred row missing |
| P12 | the sticky hand (`internal/auth`, store level; D1's sequence walked step by step): the edit (`viewer`) → `released`, the mark set; the dip (the claim absent) → the `absent` row, no change; the return (the map derives `viewer` — EQUAL to the stored hand value — then `developer`) → the role stays, no row, no write; the hand-back (C := A) → `resumed`, then the map applies; one transaction: a hand edit between the compare and the write (a hook) is not overwritten | M12 the compare dropped (always apply); M12b the mark ignored; M12c a hand value equal to the derived role re-arms the map; M12d the re-arm (`resumed`) row missing; M12e the compare outside the write's transaction |
| P13 | the last owner: sign-in succeeds, role kept, `user.oidc.role.refused` (repeated at every sign-in) | M13 the refusal turned into a failed sign-in |
| P14 | a suspension stays (role changes, `disabled` does not, `/me` answers no org role) | M14 the sync writing `disabled = false` |
| P15 | the admin flag untouched (created false; a hand-set flag stays) | M15 `owner` → flag; M15b the sync clearing a hand-set flag |
| P16 | the bearer lane never creates or re-roles, auto-create on | M16 JIT on the bearer lane |
| P17 | the boot matrix (`internal/config`): every malformed map shape (the trailing comma too), the cross-key laws (the take-over flag without the map included), the pair law, file and env spellings | M17 validation deferred to the sign-in |
| P18 | the schema golden (`schema_version` 1.8.0, six keys with defaults, the enum on the default role), the TOML mirror round-trip, `config export` per surface (the two flags and the default role under a configured pair, the three optional keys only when set, env always), `DiffSummary`'s lines | M18 a key missing from the mirror; M18b an import that turns the map on shows no diff line |
| P19 | the defaults keep today's law: the four standing pins unchanged | any default flipped |
| P20 | the migration on both engines (the house's up/down cycle; both columns) | M20 a column missing on Postgres |
| P21 | the SPA sentence (`web/tests/auth.spec.ts`) | the old sentence |
| P22 | one shape: every new cause lands `no-account` and its `user.login.failed` row carries the slug (`internal/server`) | M22 a distinct slug for one cause (the oracle); M22b the slug dropped from the row |
| P23 | the limiter: a drained per-IP bucket answers 429 at the callback before the gate or any lookup — no row beyond the limiter's own, no write | M23 the check moved below the new work |
| P24 | the absent claim: no role and no record change, one `user.oidc.role.absent` row; an empty list gives the default; a creation at such a sign-in gets the default with its record | M24 absent read as empty (the D1 dip) |

## 11. The zone

`internal/config/{config.go,file.go,cfgfile/file.go,schema.go,export.go}` and
the goldens `schemas/config.{latest,v1}.json`; `internal/auth/{oidc.go,
users.go}` + a new `oidc_provision.go` (the parser, the matcher, the
policy); `internal/db/migrations/00062_users_oidc_applied_role.sql` and `sqlc.yaml`'s schema list (the line that names it);
`internal/server/{routes_oidc.go,
middleware_auth.go}`; the tests beside them (`it_oidc_test.go`,
`config_oidc_test.go`, `schema_test.go`'s golden, `oidc_test.go`, the
migration test, `sqlc_pins_test.go` as the standing pin); `web/src/views/LoginView.vue`
(one string) + `web/tests/auth.spec.ts` (one pin); the docs:
`docs-site/docs/self-hosting/{auth.md,configuration.md,troubleshooting.md}`,
`docs-site/docs/developers/mcp.md` (the bearer sentence),
`examples/demo/testorama.toml`, `examples/compose/zitadel-postgres/README.md`.
NOT in the zone: `internal/server/server.go`, `routes_users.go`. The
key-error lane hands the master one line for `auth.md` (the key
response's `data.token`); this lane owns the page now — the master folds. `internal/config/file.go`
is IN the zone by the master's ruling (a zone-map correction, never a
scope growth): the six keys' file spelling reaches `Config` only through
its `[auth]` overlay.

## 12. What the ask left silent: the master's defaults and the rulings

THE MASTER'S DEFAULTS (round 1, 2026-12-18 — ruled FOR NOW; the owner may
overrule; each stays listed under what the owner rules):

1. THE HAND GRANT IS STICKY (§6, D1): once an administrator edits an
   account's org role by hand, the map no longer touches that role until
   an administrator clears the mark; every transition audited. The mark
   is `users.oidc_role_by_hand` beside the record `users.oidc_applied_role`,
   in the one migration; the hand-back is the administrator setting the
   role to the record's value.
2. THE TAKE-OVER OF PRE-EXISTING ACCOUNTS IS LOG-ONLY BY DEFAULT (§6):
   an account that existed before the map was turned on (record empty)
   gets a `user.oidc.role.deferred` row naming what the map WOULD change
   and no change; `oidc_takeover_existing` (default false) applies it;
   accounts the JIT itself created follow the map at once.
3. THE GATE does not revoke live sessions (§7); queued.
4. AN ABSENT CLAIM NEVER CHANGES A ROLE (§5): one `user.oidc.role.absent`
   row; only an explicitly EMPTY list maps to the default role.

THE RULINGS OF ROUND 1, STANDING: (5) the one refusal shape and the one
sentence (§9 — deferrable); (6) the login fallback and the collision
refusal, the default org (v1 single-org), any valid org role as the
default (owner included — round 1 read `owner` as the default as buying
nothing `*=owner` does not); (7) matching: case-sensitive, `*` spans `/`,
`?` one character, a pattern twice refuses the boot; (8) the bearer lane
untouched and the bound-disabled tightening (P5, P16); (9) the audit
names (§9) and the third delta (`mcp` — the SSO requirement lives there);
(10) `SchemaMinor` 7 → 8; migration `00062`; the first `config` delta;
(11) THE BYPASSED-VALIDATION FALLBACK (N1): a malformed map built in code
past the boot validation turns provisioning AND the gate OFF — today's law, pinned.

QUEUED, not absorbed: an org per claim (multi-org); a case-insensitive
match knob; claim-loss revocation of live sessions and the claim gating
the bearer plane (N2 — `oidc_require_claim` is a login gate today); the
record on the user wire and a "managed by the identity provider" control
in the admin UI (the key-error lane's zone); a group name carrying `,` or
`=` in the map (a TOML array spelling); a glob for `oidc_require_claim`;
Testorama groups synced from claims; a reason slug per cause; the
`CreateUser` probe inside its insert transaction (a micro-change).
