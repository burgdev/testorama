# auth-tenancy Specification (delta)

## MODIFIED Requirements

### Requirement: Just-in-time accounts at first single sign-on
The single sign-on callback SHALL create an account for a subject that has no binding and whose verified email no account carries only while `auth.oidc_auto_create_users` is on (env `TESTORAMA_OIDC_AUTO_CREATE_USERS`; default off — the existing-account law stands untouched). A created account SHALL carry the login derived from the `preferred_username` claim (trimmed and lowercased; when absent or not a valid login handle, the email's local part under the same rule; when neither is valid, no account), the display name from the `name` claim (the login when the claim is absent or blank; cut at 128 runes), the email in its canonical storage form, the default org (`model.DefaultOrgID` — a user lives in one org and v1 is single-org), the home-org role `auth.oidc_default_role` gives (default `viewer`) or the role the role map gives when it is on, `instance_admin` false and no password — never the empty install's first-user bootstrap. The creation SHALL write the account's record (below) with the role it gave, the map on or off.

While `auth.oidc_roles_claim` and `auth.oidc_org_role_map` are both set, EVERY single sign-on — a creation, a first binding through the email, a bound subject's return — SHALL derive the org role from that claim of the userinfo (a flat list of strings; the FIRST map entry, in the order written, whose pattern matches any value wins; `*` matches any run of characters and `?` one, the match anchored and case-sensitive; no match gives `auth.oidc_default_role`) and apply it under ONE LAW — THE HAND IS STICKY. Each account carries a record of the role the system (its creation or the map) last applied and a mark that an administrator's hand is on the role: a role an administrator set by hand to any other value is kept, and nothing is written. The sync is the one writer of the home-org role outside the admin routes, and every application and refusal is audited.

THE RECORD DECIDES THE MAP'S REACH. An account whose record is empty — one that existed before the map was turned on — SHALL NOT be changed while `auth.oidc_takeover_existing` is off (the default): an audit row names the stored role and the role the map would give, and nothing is written; with the key on, the map is applied to it and it follows the map from then on. An account the creation made follows the map at once. An account whose stored role differs from its record SHALL be marked at that sign-in — from then on the map never touches its role, whatever it derives — until an administrator sets the role back to the record's value (the mark clears and the map resumes from that sign-in). A MISSING claim SHALL change nothing: an audit row names it; only an explicitly empty list gives the default role. The compare, the verdict and the writes of one sign-in SHALL be ONE transaction under the org's governance lock, and a stored role that equals both the record and the derived role writes nothing and no row.

The sync SHALL NEVER write the instance-admin flag, lift a suspended membership, demote the org's last active owner (that sign-in proceeds with the role unchanged and the refusal is audited), or touch a per-project role, a group membership, a space grant, a standing filter or the subject binding.

`auth.oidc_require_claim` (default empty, off) SHALL refuse every single sign-on whose claim does not carry that exact value — before any account lookup or creation, for a bound subject as for a new one, a missing claim included; live sessions are not revoked by it.

THE GATE IS A RESTRICTION AND STANDS ON ITS OWN. A configuration that reaches the server WITHOUT the boot's validation (one built in code; the environment and the file both refuse a malformed key at the boot) SHALL be read as two independent verdicts. A role map that does not parse turns PROVISIONING off, as before: no account is created, no role is derived or applied, no take-over. The gate's verdict SHALL be decided by its own two keys alone, never by the map's: the required value unset leaves it off, whatever the claim name; a required value and a claim name that each carry the shape the boot demands of them (`cfgfile.ValidateOIDCRequireClaim`, `cfgfile.ValidateOIDCRolesClaim`, read on both keys trimmed at their edges as the environment reader hands them over) leave it ON, gating exactly as the paragraph above; a required value that does not — one carrying a glob or a control character — or a claim name that is unset or not a claim name makes the gate CLOSED: every sign-in is refused with the one refusal shape (reason `no-account`, the `user.login.failed` row carrying the slug, the cause in the server log), before any lookup or creation. Switching a restriction off is the fail-open; a restriction that cannot be read refuses. The boot's log SHALL name the fallback loudly — the map's entry, provisioning off and the gate's state (on, closed or off) — and its `oidc login active` line SHALL carry the configured required value and the gate's state (on, closed or off) at every boot.

The resource-server lane (issuer access tokens presented as Bearer credentials) SHALL never create an account and SHALL never apply the role map: it maps through the binding the login plane made, as before.

#### Scenario: The first sign-in creates the account
- **WHEN** auto-creation is on and a subject whose verified email no account carries completes the callback, the role map off
- **THEN** an account exists with the login `preferred_username` lowercased, the display name `name` cut at 128 runes, the email in canonical form, the default org, the default role, `instance_admin` false and no password, and its record reads that role; its binding is written; the audit holds `user.oidc.create`, `user.oidc.link` and `user.login` for it; the browser lands `sso=ok` and `GET /api/v1/me` answers the new account

#### Scenario: The login falls back, then refuses
- **WHEN** `preferred_username` is absent or not a valid login handle (an email-like `alice.zhang@corp.example`)
- **THEN** the login is the email's local part under the same rule (`alice.zhang`); when that is not a valid handle either, or when the derived login belongs to another account, no account is created and the browser lands with reason `no-account`

#### Scenario: An unverified email never creates an account
- **WHEN** userinfo reports `email_verified` false for a subject no account carries, auto-creation on or off
- **THEN** no account and no binding are written and the browser lands with reason `email-unverified`; a MISSING claim creates only under the standing opt-in (`auth.oidc_allow_missing_email_verified`), exactly as the email bootstrap reads it

#### Scenario: A duplicate email still closes the door
- **WHEN** two account rows carry the subject's verified email (legacy data under the unique index)
- **THEN** no account is created and no binding is written; the browser lands with reason `no-account`, as before

#### Scenario: A disabled account is still refused
- **WHEN** the account behind the subject — already bound, or found by its verified email — is disabled
- **THEN** the sign-in is refused with reason `no-account` before any session row and before any `user.login` row; no new account is created for that email

#### Scenario: An empty install never creates the first account
- **WHEN** the users table is empty and a subject signs in, auto-creation on
- **THEN** no account is created and the browser lands with reason `no-account`; the first account stays the operator's to create (`TestFirstUserBootstrap`'s law: it is the instance admin and the default org's owner)

#### Scenario: The required claim gates every sign-in
- **WHEN** `auth.oidc_require_claim` names a value and a subject's claim does not carry it, or carries nothing
- **THEN** the sign-in is refused with reason `no-account` before any lookup or creation — no account, no binding, no session — whether the subject is new or bound; a live session of that subject is not revoked

#### Scenario: A malformed map built past the validation turns provisioning off and keeps the gate on
- **WHEN** a configuration built in code, past the boot validation, carries a role map the boot would refuse (an entry with an unknown role), a well-formed claim name and a well-formed required value
- **THEN** an unknown verified email creates no account and no binding (reason `no-account`); a pre-existing account signs in WITH the required value and keeps its role (no `user.oidc.create`, `user.oidc.role` or `user.oidc.role.*` row); a pre-existing account WITHOUT the required value, or with the claim absent, is refused with reason `no-account` — no session cookie, no `user.login` row, one `user.login.failed` row carrying the slug; the boot's log names the map's entry, provisioning off and the gate on, and its `oidc login active` line carries the configured required value and the gate on

#### Scenario: A malformed required value built past the validation closes the gate
- **WHEN** a configuration built in code, past the boot validation, carries a required value the boot would refuse — one carrying a glob — or a required value whose claim name is unset, the role map well-formed or not
- **THEN** every sign-in is refused with reason `no-account` before any lookup or creation — a subject whose claim matches the glob, or carries the value under a claim the gate was not told to read, included — no session is minted, the `user.login.failed` row carries the slug and the cause is in the server log; the required value unset leaves the gate off, as before

#### Scenario: First match wins
- **WHEN** the map reads `platform-admin=owner,team-*-admin=maintainer,team-*-dev=developer` and a subject's claim is `[team-a-dev, platform-admin]`
- **THEN** the role is `owner` — the entry `platform-admin` is written first; the value order does not matter — and a claim `[team-b-admin, team-b-dev]` gives `maintainer`, a claim `[contractors]` gives the default role, and `[Platform-Admin]` gives the default role too (the match is case-sensitive); `team-a/x-dev` matches `team-*-dev` (`*` spans `/`)

#### Scenario: The claim's shapes
- **WHEN** the claim is an array of strings, one string, an array with non-string members, or any other JSON shape
- **THEN** an array of strings is the list; one string is split on whitespace and commas; non-string members are skipped; any other shape reads as the empty list — the default role, and a refusal under a required claim; never a failure of the sign-in

#### Scenario: An absent claim changes no role
- **WHEN** the configured claim is MISSING from the userinfo of a sign-in (a mistyped claim name, a failed action at the issuer), while an account's stored role differs from what the map would give
- **THEN** no role and no record change, whatever the map would give; one `user.oidc.role.absent` row names the claim and the stored role and nothing else is written; an explicitly EMPTY list is the empty list and gives the default role; an account CREATED at such a sign-in gets the default role with its record written

#### Scenario: The role is applied again at the next sign-in
- **WHEN** an account the map last gave `developer` signs in again and its claim no longer matches any entry
- **THEN** the org role is the default role after that sign-in (`GET /api/v1/me` answers it), the audit holds a `user.oidc.role` row with the before and after roles and the map entry or `default` that gave it, and the record reads the new role

#### Scenario: The steady state writes nothing
- **WHEN** an account's stored role equals both its record and the derived role at a sign-in
- **THEN** nothing is written and no row; the one refusal that repeats is the org's only active owner outside every owner entry — refused and audited at every sign-in until a second owner exists, which the docs warn about

#### Scenario: A pre-existing account is named, not changed
- **WHEN** an account made by hand (record empty, role `maintainer`) is bound by its email and signs in with the map on and `auth.oidc_takeover_existing` off, its claim giving the default role
- **THEN** the role stays `maintainer`, nothing is written, and one `user.oidc.role.deferred` row names the stored role and the role the map would give — at every such sign-in until an administrator acts or the key is turned on

#### Scenario: The take-over key applies the map to existing accounts
- **WHEN** `auth.oidc_takeover_existing` is on and that account signs in
- **THEN** the role becomes the derived role with a `user.oidc.role` row and the record follows — or, when the stored role already equals it, the record is written with a `user.oidc.role.adopted` row and no change — and the account follows the map from then on, whatever the key is later set to

#### Scenario: A hand-granted role is kept, and the hand is sticky
- **WHEN** an administrator sets an account's org role to any value other than its record (the map last applied `developer`; the administrator sets `maintainer`, later `viewer`), and the account then signs in while the map derives `developer`, then with the claim absent, then while it derives `viewer` — equal to the stored hand value — then `developer` again
- **THEN** at the first such sign-in the account is marked and one `user.oidc.role.released` row names the stored role and the record; at every later sign-in the role stays as the administrator left it — a derived role equal to the stored one re-arms nothing — with no role row and no write

#### Scenario: Handing the role back
- **WHEN** that administrator sets the role to the record's value (the last `user.oidc.role` row's after-value) and the account signs in
- **THEN** the mark clears with a `user.oidc.role.resumed` row and the map governs the account again from that sign-in — the derived role applies, with a `user.oidc.role` row when it differs from the stored role

#### Scenario: One sign-in, one transaction
- **WHEN** an administrator's role edit lands while a sign-in's compare and its writes are in flight
- **THEN** the edit either precedes the compare (the account is marked; the edit stands) or follows the commit (at the next sign-in the stored role differs from the record; the account is marked then) — the sync's write never overwrites it

#### Scenario: The last owner is never demoted by the map
- **WHEN** the org's only active owner signs in with the map on and a claim matching no entry
- **THEN** the sign-in succeeds, the role stays `owner`, and the audit holds a `user.oidc.role.refused` row naming the last-owner guard and the role the map wanted

#### Scenario: A suspended membership stays suspended
- **WHEN** an account the map gave a role has its membership suspended by an administrator and signs in again with a claim that maps to another role
- **THEN** the stored role changes, the suspension flag does not, and `GET /api/v1/me` answers no org role — the sync never lifts a suspension

#### Scenario: The instance-admin flag never comes from a claim
- **WHEN** a claim maps to `owner` and the account is created, and when an account that is instance admin by hand signs in under a claim that maps to the default role
- **THEN** the created account's flag is false and the hand-set flag stays set — no claim, no map entry and no sync writes the flag, and the first-user bootstrap is never run by a sign-in

#### Scenario: The bearer lane never creates or re-roles
- **WHEN** an issuer access token for a subject with no binding is presented as a Bearer credential, auto-creation on or off
- **THEN** it is refused as before — no account, no binding — and a token for a bound subject resolves to the account's stored roles, the map untouched

#### Scenario: The refusals keep one shape
- **WHEN** a sign-in is refused for a cause this requirement adds (the required claim, the empty install, a login that cannot be derived or is taken, a disabled bound account)
- **THEN** the browser lands with reason `no-account` (no new reason slug, no account oracle), the `user.login.failed` audit row carries the reason slug, and the cause an administrator needs is in the server log with the subject — never in the browser; the login plane's per-IP rate cap still answers 429 at the callback before the gate, the lookup or any write
