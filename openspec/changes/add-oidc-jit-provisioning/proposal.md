# Proposal: add-oidc-jit-provisioning

## Why

THE SOURCE: the user's report on `v0.1.0-alpha.2`, forwarded by the owner
on Dec 18 with "Make sure to implement all this. Run multiple lanes if
possible ..", its item 4, verbatim (the master's copy for the lanes; the
deployment's hostnames stay out of this repository):

> ### 4. Create accounts on first SSO login, with roles from claims
> Today a login only works if an admin has already created an account with the same verified e-mail (`routes_oidc.go`, "no auto-provisioning"). For a company IdP this means every user is created by hand.
> Wanted (opt-in):
> - `TESTORAMA_OIDC_AUTO_CREATE_USERS=true`: the first login with a verified e-mail creates the account (login from `preferred_username`, display name from `name`).
> - `TESTORAMA_OIDC_ROLES_CLAIM=groups`: a claim holding a list of strings (Zitadel sends a flat `groups` list).
> - `TESTORAMA_OIDC_ORG_ROLE_MAP`, for example `platform-admin=owner,team-*-admin=maintainer,team-*-dev=developer` (globs allowed, first match wins), with `TESTORAMA_OIDC_DEFAULT_ROLE=viewer` as the fallback.
> - Apply the roles again at every login, so a role removed in the IdP is also removed in Testorama. Keep the existing binding by issuer and subject.
> - Optional: `TESTORAMA_OIDC_REQUIRE_CLAIM`, so that only users with a given group may log in.

The owner's earlier word the same day, on this item: the owner said
"User oidc create issue is highers prio. If it is landed create a new
alpha release build ..". THE TOP PRIORITY of the alpha.3 queue.

ROUND 1 (GLM-5.4, FIX-FIRST): D1–D7 cured, F1–F6 folded verbatim; the
master ruled the record's four owner questions FOR NOW (design §12 — the
owner may overrule): the hand grant is sticky, the take-over of
pre-existing accounts is log-only by default, the gate does not revoke
live sessions, an absent claim never changes a role.

THE FACT TODAY (`internal/server/routes_oidc.go`, `handleOIDCCallback`):
the first sign-in bootstraps through the verified email onto an EXISTING
account and binds it; an unknown or duplicate email fails CLOSED — "no
auto-provisioning" is a written decision there. For a company IdP every
account is made by hand. This change replaces that decision ONLY while
an operator opts in, and makes the identity provider the source of the
org role the same way.

## What changes

- **SIX KEYS, OFF BY DEFAULT** (`[auth]` in `testorama.toml`, or env):
  `oidc_auto_create_users` (`TESTORAMA_OIDC_AUTO_CREATE_USERS`, false),
  `oidc_roles_claim` (`TESTORAMA_OIDC_ROLES_CLAIM`, off),
  `oidc_org_role_map` (`TESTORAMA_OIDC_ORG_ROLE_MAP`, off),
  `oidc_default_role` (`TESTORAMA_OIDC_DEFAULT_ROLE`, `viewer`),
  `oidc_require_claim` (`TESTORAMA_OIDC_REQUIRE_CLAIM`, off),
  `oidc_takeover_existing` (`TESTORAMA_OIDC_TAKEOVER_EXISTING`, false).
  Every one is validated on the merged view at boot — a malformed map
  (a trailing comma included) fails the boot naming its key and the
  entry, never a sign-in; each needs the single sign-on pair; the map and
  the required value need the claim; the take-over flag needs the map
  (design §2, the config delta). `config export` names the keys per
  surface and the import preview carries a line per key (design §2).
- **JUST-IN-TIME CREATION.** With the flag on, a subject with no binding
  and a VERIFIED email no account carries gets an account at the
  callback: login from `preferred_username` (lowercased; the email's
  local part when that is not a handle; no account when neither is or
  the login is taken), display name from `name`, the canonical email,
  the default org, the default role or the mapped one, `instance_admin`
  false, no password, the display name cut at 128 runes, the record
  written with the role it gave; then the binding today's path writes
  (design §4).
- **THE EMPTY INSTALL NEVER CREATES.** The first account stays the
  operator's act (`TestFirstUserBootstrap`'s law); the creation the
  callback uses never runs the first-user bootstrap whatever the table
  holds (design §4).
- **THE ROLE MAP.** With the map set, every sign-in — a creation, a
  first binding, a bound return — derives the org role from the claim (a
  flat list of strings; first entry in the written order wins; `*` and
  `?` as globs, case-sensitive; no match → the default) and applies it
  (design §5).
- **THE HAND IS STICKY (the master's default).** One migration (`00062`),
  two columns on `users`: the record `oidc_applied_role` (the role the
  creation or the map last applied; empty = an account that existed
  before the map was turned on) and the mark `oidc_role_by_hand`. Once an
  administrator edits an account's org role by hand, the map no longer
  touches it until an administrator sets the role back to the record's
  value; every transition is audited (`released`, `resumed`). The brief's
  "a hand-granted role is kept", made exact — round 1's D1 showed a
  re-adopt by value undoing an administrator's demotion (design §6).
- **THE TAKE-OVER OF PRE-EXISTING ACCOUNTS IS LOG-ONLY BY DEFAULT (the
  master's default).** An account with an empty record gets a
  `user.oidc.role.deferred` row naming what the map would change, and no
  change; `oidc_takeover_existing` applies it; accounts the creation
  made follow the map at once (design §6).
- **AN ABSENT CLAIM NEVER CHANGES A ROLE (the master's default).** A
  missing claim writes one `user.oidc.role.absent` row; only an
  explicitly empty list gives the default role (design §5).
- **ONE TRANSACTION, A SILENT STEADY STATE.** The compare, the verdict
  and the writes of one sign-in are one transaction under the org's
  governance lock (D2); an unchanged role writes nothing and no row (D3).
  The last active owner is never demoted (the sign-in proceeds, the
  refusal is audited); a suspended membership stays suspended.
- **THE REQUIRED CLAIM.** `oidc_require_claim` refuses every sign-in
  whose claim lacks that exact value or is absent, before any lookup or
  creation; live sessions are not revoked (design §7).
- **THE INSTANCE-ADMIN FLAG NEVER COMES FROM A CLAIM** — nor from the
  map, the sync or the creation; a hand-set flag stays (design §8).
- **ONE REFUSAL SHAPE.** The new causes land `no-account` (no account
  oracle), each with its reason slug on the failed-login audit row; a
  disabled BOUND account is refused at the callback before any session
  row; the limiter stays the callback's first check (design §9).
- **THE ONE UI SURFACE.** `LoginView.vue`'s `no-account` sentence
  becomes "No Testorama account is available for your single sign-on
  identity. Ask an admin." (today it says "Ask an admin to create one") —
  one string and its unit pin; the UI review is owed for the text pair;
  the owner may defer it (design §9; §12, ruling 5).
- **THE DOCS.** The OIDC section of `docs-site/docs/self-hosting/auth.md`
  gains the keys, the laws, the audit actions and a worked Zitadel
  walkthrough (the `groupsClaim` action, the roles, the env block from
  the ask); `configuration.md`'s key table gains the row; the demo
  `testorama.toml` and the compose README say the flag exists;
  `SchemaMinor` 7 → 8 with the regenerated schema goldens (tasks 4).
- **THE THIRD DELTA.** The brief named `auth-tenancy` and `config`; the
  single sign-on requirement lives in `mcp`, so its "existing accounts
  only" letter is MODIFIED there (the auth-tenancy and config letters
  are ADDED).

## What does NOT change

- **THE DEFAULTS.** With the six keys unset, the callback is today's
  letter byte for byte: no creation, the same refusals, the same
  binding, the limiter first — the four standing pins stay green
  untouched (P19).
- **THE BINDING LAW.** (issuer, sub) decides forever; a changed email at
  the IdP never remaps an account; a JIT account is bound the same way.
- **THE UNVERIFIED LAW.** An explicit `email_verified: false` never
  creates, the opt-in knob or not; a missing claim creates only under
  `oidc_allow_missing_email_verified`, as the email bootstrap reads it.
- **THE DUPLICATE AND THE DISABLED ACCOUNT.** Still closed; the
  duplicate never picks a row, the disabled account is refused on both
  paths.
- **THE BEARER LANE.** The resource-server lane never creates and never
  re-roles: it maps through the binding the login plane made.
- **THE ADMIN SURFACE.** The create ladder, the org-role ladder and its
  last-owner guard, per-project roles, groups, space grants, standing
  filters; the admin paths never write the record.
- **THE SESSION MACHINERY** and the login door.

## The acceptance (A4: behaviour, never mechanics; design §10)

The pins P1 to P21 and their named mutants are the design's §10 table;
the owner-requirements table below maps each ask to its letter.

| the ask, verbatim | carried by | pinned by |
|---|---|---|
| "`TESTORAMA_OIDC_AUTO_CREATE_USERS=true`: the first login with a verified e-mail creates the account (login from `preferred_username`, display name from `name`)" | auth-tenancy: "The first sign-in creates the account", "The login falls back, then refuses"; design §4 | P1, P2; M1a–M1d, M2a–M2b |
| "a claim holding a list of strings (Zitadel sends a flat `groups` list)" | config: the keys; auth-tenancy: "The claim's shapes"; design §2, §5 | P9, P17; M9 |
| "`TESTORAMA_OIDC_ORG_ROLE_MAP`, for example `platform-admin=owner,team-*-admin=maintainer,team-*-dev=developer` (globs allowed, first match wins), with `TESTORAMA_OIDC_DEFAULT_ROLE=viewer` as the fallback" | auth-tenancy: "First match wins"; config: "A malformed map fails at boot", "The import preview names the keys"; design §2, §5 | P8, P17, P18; M8a–M8d, M17, M18, M18b |
| "Apply the roles again at every login, so a role removed in the IdP is also removed in Testorama" | auth-tenancy: "The role is applied again at the next sign-in", "The steady state writes nothing", "A hand-granted role is kept, and the hand is sticky", "Handing the role back", "One sign-in, one transaction", "A pre-existing account is named, not changed", "The take-over key applies the map to existing accounts", "An absent claim changes no role", "The last owner is never demoted…", "A suspended membership stays suspended"; design §5, §6 | P10–P14, P24; M10a–M10c, M11, M11b, M12–M12e, M13, M14, M24 |
| "Keep the existing binding by issuer and subject" | mcp: "The subject binding survives IdP email changes" (standing); auth-tenancy: "The bearer lane never creates or re-roles" | P16, P19 |
| "Optional: `TESTORAMA_OIDC_REQUIRE_CLAIM`, so that only users with a given group may log in" | auth-tenancy: "The required claim gates every sign-in"; config: the keys; design §7 | P7; M7a–M7b |
| the brief's: the duplicate still closed, the disabled still refused, the unverified never creates, the admin flag never from a claim | auth-tenancy: "A duplicate email still closes the door", "A disabled account is still refused", "An unverified email never creates an account", "The instance-admin flag never comes from a claim"; design §8 | P3, P4, P5, P15; M3, M4, M5, M15, M15b |
| the brief's: a malformed map fails at boot, never at login | config: "A malformed map fails at boot", "The keys need each other and the door" | P17; M17 |
| the brief's: the audit events (creation; each role change) | design §9: `user.oidc.create`, the role rows `user.oidc.role`, `.refused`, `.released`, `.resumed`, `.deferred`, `.adopted`, `.absent` | P1, P10, P13 |
| the master's four defaults (round 1): the sticky hand; the log-only take-over under `oidc_takeover_existing`; the gate without revocation; an absent claim changes nothing | design §12.1–12.4; the letters above; config: the sixth key | P11, P12, P7, P24; M11, M12, M12c–M12e, M24 |
| the record's D6: one refusal shape with its slug on the row; the limiter first | auth-tenancy: "The refusals keep one shape"; the mcp root's per-IP cap | P22, P23; M22, M22b, M23 |

## Queued (returned to the master, not absorbed)

- AN ORG PER CLAIM (multi-org) and an org knob for the created account.
- A CASE-INSENSITIVE match knob; a glob for `oidc_require_claim`; a
  TOML array spelling for the map (group names carrying `,` or `=`).
- CLAIM-LOSS REVOCATION of live sessions under the required claim.
- THE RECORD ON THE WIRE and "managed by the identity provider" in the
  admin UI (the admin sees a kept hand grant nowhere today but the log).
- TESTORAMA GROUPS synced from claims (project roles from IdP groups).
- THE `CreateUser` PROBE inside its insert transaction under the default
  org's governance lock — the admin path's own first-user TOCTOU (found
  in round 1; benign today: both callers hold the operator plane); a
  micro-change.
- THE CLAIM GATING THE BEARER PLANE (the code review's N2): `oidc_require_claim`
  is a login gate today; a holder of a valid issuer access token for a bound
  subject is not gated on the bearer lane — the sibling of claim-loss
  revocation, queued.
- AN ADMIN CONTROL to clear the mark ("managed by the identity provider")
  — `routes_users.go` is the key-error lane's zone today; the hand-back
  works without it (the role set to the record's value).
- A REASON SLUG PER CAUSE (the one-shape law keeps the oracle shut; a
  slug per cause is the owner's call if the honest sentence is not enough).
- THE SPA SENTENCE may be deferred by the owner (§12, ruling 5):
  the one UI surface of this change.

## The gates this spec owes (evidence under `/home/tobias/.tmp-ci/oidc-jit-logs/`)

The rooted assembler `build-deltas.py --check --root` rc 0 (0 lost
words); `openspec validate add-oidc-jit-provisioning --strict`;
`bash scripts/check-vocabulary.sh`; `./devtool typos` — recorded in
`tasks.md` and the lane's report.
