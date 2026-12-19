# Design: fix-oidc-gate-keeps-on

Short by intent: the two verdicts, where the cure lives, what a test
pins and which mutants red, the owner list as the master ruled it, the
zone. One function changes law (`auth.BuildOIDCProvisioning`), one
branch stops zeroing (`Server.initAuth`), one boot line gains a field,
one refusal line grows a branch (`handleOIDCCallback`); nothing under
`internal/config` changes.

## 1. The law (the deltas' sentences, as they will read)

- `auth-tenancy :: Just-in-time accounts at first single sign-on` (a
  paragraph inserted after the gate's own, and two scenarios after "The
  required claim gates every sign-in"): "THE GATE IS A RESTRICTION AND
  STANDS ON ITS OWN. A configuration that reaches the server WITHOUT the
  boot's validation (one built in code; the environment and the file
  both refuse a malformed key at the boot) SHALL be read as two
  independent verdicts. A role map that does not parse turns
  PROVISIONING off, as before: no account is created, no role is derived
  or applied, no take-over. The gate's verdict SHALL be decided by its
  own two keys alone, never by the map's: the required value unset
  leaves it off, whatever the claim name; a required value and a claim name
  that each carry the shape the boot demands of them (...) leave it ON, gating exactly as the paragraph
  above; a required value that does not — one carrying a glob or a
  control character — or a claim name that is unset or not a claim name
  makes the gate CLOSED: every sign-in is refused with the one refusal
  shape (...), before any lookup or creation. Switching a restriction off
  is the fail-open; a restriction that cannot be read refuses. The boot's
  log SHALL name the fallback loudly — the map's entry, provisioning off
  and the gate's state (on, closed or off) — and its `oidc login active`
  line SHALL carry the configured required value and the gate's state
  (on, closed or off) at every boot."
- `config :: OIDC just-in-time provisioning keys` (a paragraph after
  "... The environment SHALL overlay the file as for every key.", and one
  scenario after "The environment overlays the file"): "THE BOOT IS THE
  FIRST LINE; THE POLICY IS THE SECOND. (...) A configuration that reaches
  that build without the boot's validation (...) is read by the
  auth-tenancy delta's letter (...) — never a glob read as a pattern,
  never a gate switched off by another key's fault. The two keys are
  judged as the environment reader hands them to the boot, trimmed at
  their edges. No check leaves the boot (...)."

Both deltas are MODIFIED blocks derived by the rooted assembler from
`559ed6a6` (main at the dispatch): four pure insertion spans, 0 replaced
words, 0 lost words. No other main spec states the gate (the archived
change's third delta, `mcp`, carries the SSO requirement and not the
fallback); `openspec/specs/docs` states no sentence of `auth.md`'s
single sign-on section, so the docs clause is a task, not a delta.

## 2. Today, as the code reads it (symbols)

- `auth.BuildOIDCProvisioning` parses the map with `auth.ParseOIDCRoleMap`
  and on its error returns `OIDCProvisioning{}` — the zero value the type
  documents as "every provision off" — beside the error. On success it
  trims the claim name and the required value and stores them unchecked:
  the shape law lives only in the boot (`cfgfile.ValidateOIDCRolesClaim`,
  `cfgfile.ValidateOIDCRequireClaim`, called by `config.validateOIDCProvisioning`
  on the merged view and by the file layer on its own spelling).
- `OIDCProvisioning.Admits` reads `RequireClaim` and the claim's values
  (`ClaimStrings(claims[p.RolesClaim])`): an empty value admits everyone;
  otherwise the list must carry that exact value. It never reads the map.
- `Server.initAuth` (`internal/server/middleware_auth.go`) calls the
  builder; on the error it logs "the configuration did not validate —
  every provision is OFF" and sets `prov = auth.OIDCProvisioning{}`; the
  `oidc login active` line then prints `require_claim` empty, and the
  role-sync warning is guarded by `SyncOn()`.
- `handleOIDCCallback` (`internal/server/routes_oidc.go`) runs the gate
  before any lookup: `!pol.Admits(ident.Claims)` → one log line ("the
  required claim is not held") and `fail(ctx, "no-account")` — the
  `user.login.failed` row (`Actor: oidc:<ip>`, `Target: auth.oidc`,
  `After: {reason}`) and the landing `sso=err&reason=no-account`.
- The two guards that make the cure safe: `SyncOn()` is
  `RolesClaim != "" && len(Roles) > 0` — the role sync (`ApplyOIDCOrgRole`,
  guarded by it) and the creation's mapped role (`oidcCreateAccount`,
  guarded by `AutoCreate` then `SyncOn()`) never run on a policy that
  keeps its claim name with an empty map.
- The two readers of a padded key: `config.envOr` trims before the
  merged-view validation; the file layer's `setStr` copies the bytes and
  `ValidateOIDCRequireClaim` and `ValidateOIDCRolesClaim` refuse padding.
  So `TESTORAMA_OIDC_REQUIRE_CLAIM=" x "` and
  `TESTORAMA_OIDC_ROLES_CLAIM=" groups "` boot trimmed, while
  `oidc_require_claim = " x "` and `oidc_roles_claim = " groups "` fail
  the boot — a pre-existing asymmetry, both keys, queued (the proposal).

The table this change turns (a configuration built in code, past the
validation; "today" read from the code above):

| map; claim; required value | today | after |
|---|---|---|
| malformed; `groups`; `testorama-users` | provisioning off; gate OFF — a subject without the value admitted | provisioning off; gate ON — without the value refused, with it admitted |
| malformed; `groups`; unset | provisioning off; gate off | unchanged |
| malformed; `groups`; `team-*-users` | provisioning off; gate OFF — everyone admitted | provisioning off; gate CLOSED — everyone refused |
| malformed; unset; `testorama-users` | provisioning off; gate OFF — everyone admitted | provisioning off; gate CLOSED — everyone refused |
| well-formed; `groups`; `team-*-users` | provisioning as configured; the literal `team-*-users` matches nothing — closed by accident | provisioning as configured; gate CLOSED by decision |
| well-formed; unset; `testorama-users` | provisioning as configured; `claims[""]` is absent — closed by accident | provisioning as configured; gate CLOSED by decision |
| well-formed; `groups`; `" testorama-users "` | provisioning as configured; gate on with the trimmed value | unchanged (the environment reader's reading, now the letter) |
| well-formed; `groups`; `testorama-users` | the standing law (P7) | unchanged |

The first and the fourth row are the fail-open. The fifth and the sixth
are closed already and only gain a decision, the accessor that names it
and its two log lines — and one refusal they do not have today: a
subject whose claim carries the RAW glob string is ADMITTED by today's
literal read (G4's raw-value rows). G3 and G4 pin exactly those
differences. No row is a configuration a product boot admits: the boot
refuses the malformed map, the glob, the claim-less value and the
malformed claim name before any server is built.

## 3. The cure — one function, one branch

**`auth.BuildOIDCProvisioning`** keeps its signature. On the map's error
it returns the FALLBACK policy beside the error (which still names the
entry, for the boot line): `AutoCreate` false, `Roles` nil,
`TakeoverExisting` false, `DefaultRole` empty, and the gate's two keys
resolved; on success the same gate resolution runs. The resolution is
one helper, read on both paths (ONE LAW): trim both keys as the builder
already does; a trimmed value that is empty is OFF; a claim name that
fails `cfgfile.ValidateOIDCRolesClaim` (an empty name included — a value
with nothing to read it from) or a value that fails
`cfgfile.ValidateOIDCRequireClaim` is CLOSED; otherwise ON. Mechanic for
the implementer: `OIDCProvisioning` gains one field carrying the closed
verdict (say `GateClosed bool`), documented as set by the builder alone —
the zero value stays "every provision off" with the gate OFF, so
`Admits` keeps admitting everyone on it; `Admits` answers false on the
closed verdict before its standing read; a small `GateState() string`
(`off`, `on`, `closed`) feeds the log lines. The import is already
there: `auth` imports `cfgfile` (`internal/auth/proxy.go`) and `cfgfile`
imports neither `auth` nor `config`, so the validators are neither moved
nor duplicated and `internal/config` is untouched.

**`Server.initAuth`** stops reassigning: the returned policy is the one
mounted, and the error line names what the fallback is — provisioning
off, the gate's state (`prov.GateState()`), the required value and the
map's entry — at every boot, as loudly as today. The `oidc login active`
line gains one field, the gate's state (`off`, `on`, `closed`), at every
boot — under a well-formed map no error line fires, so a closed gate is
named nowhere else; under the fallback its `require_claim` carries the
configured value (it printed the zeroed one).

**`handleOIDCCallback`**'s gate branch keeps the row and the slug; its
log line gains one branch — a closed gate says so (the configuration did
not validate) instead of "the required claim is not held" — so an
administrator reading a refusal is not sent to the identity provider's
groups for a cause the boot already named.

**The comments that state the old law** are rewritten with the code:
the type's doc ("The zero value is every provision off"), the builder's
doc, `Admits`' doc, `initAuth`'s block ("an embedder that skipped it gets
every provision OFF, loudly — never a half-read map"), the callback's
gate comment, the test file's header (its P-list gains the new legs) and
the pin's own comment.

## 4. What a test pins (A4: behaviour, never mechanics)

The stub issuer and the JIT harness are the archived change's
(`it_oidc_test.go`'s `idpStub`, `newJITEnv`, `signIn`, `auditRows`,
`rowsFor`, `assertFailedRow`, `withLoginClock`). The boot's log is
capturable: the server reads `slog.Default()` when it is built, so a test
that installs a default logger before `newJITEnv` reads the lines once —
a swap that is safe only in a sequential test
(`it_oidc_provision_test.go` calls no `t.Parallel()`, and its
`withLoginClock` already demands one: `auth.Now` is the package's; no
test in `internal/server` swaps the default logger today — a new
mechanic). Setups and legs are the implementer's.

**G1 — the rewritten pin** (`TestOIDCJITBypassedValidationTurnsProvisioningOff`,
`internal/server`; the configuration of today's pin kept: auto-creation
on, claim `groups`, map `team-dev=superuser`, value `testorama-users`).
(a) PROVISIONING OFF: an unknown verified email holding the value lands
`no-account`; no account, no binding. (b) THE GATE ON, ADMITTED: the
pre-existing account (`maintainer` by hand) signs in WITH the value —
`sso=ok`, a session cookie, `GET /api/v1/me` answers `maintainer`, a
`user.login` row — and no `user.oidc.create`, `user.oidc.role` or
`user.oidc.role.*` row exists. (c) THE GATE ON, REFUSED: the same account
WITHOUT the value, then with the claim ABSENT — `no-account`, no cookie,
no new session row, no `user.login` row, one `user.login.failed` row
carrying `reason: no-account`, and the refusal's log line reads "the
required claim is not held" with the claim name (the ON gate's standing
sentence — it must not change). (d) THE LOG: the boot's error line names
provisioning off, the gate on and the entry (`superuser`); the `oidc
login active` line carries `require_claim=testorama-users` and the gate
`on`. Mutants: M1 reds (c); M3 reds (b); M5 reds (a); M7 reds (c).

**G2 — a malformed gate under the malformed map** (`internal/server`).
The configuration of G1 with the value `team-*-users`: a subject holding
`groups=["team-a-users"]` — the glob's match — lands `no-account`,
nothing written, the failed row carrying the slug. Then the configuration
of G1 with the claim name UNSET and a subject carrying `testorama-users`
under `groups`: `no-account`, nothing written; each refusal's log line
names the CLOSED gate. Mutant: M1 reds both refusals (the keys zeroed, the gate
off); M2 reds the glob's refusal; M7 reds the two log lines.

**G3 — a malformed gate under a WELL-FORMED map** (`internal/server`).
Map `team-*-dev=developer`, claim `groups`, value `team-*-users`: the
pre-existing account holding `["team-a-users", "team-a-dev"]` is refused
`no-account`, is not re-roled, gets no session and no `user.login` row;
the refusal's log line names the CLOSED gate (not 'the required claim is
not held') and the boot's `oidc login active` line carries the gate
`closed` (design §3). Mutant: M4 reds G3's two log legs and G4's
accessor rows — today's literal read refuses the same subjects, so the
refusal legs alone pass under M4 (the table's fifth and sixth rows:
closed by accident).

**G4 — the policy's unit table** (`internal/auth`,
`TestOIDCProvisioningAdmits` grows; the builder's error leg beside
`TestOIDCProvisioningDerive`'s). `BuildOIDCProvisioning` with a
malformed map returns the fallback policy beside the error naming the
entry: `AutoCreate` false, `SyncOn` false, `TakeoverExisting` false, the
two gate keys kept; and the table — OFF (the value unset) admits
everyone; ON admits by the exact value and refuses a missing claim and a
list without it; CLOSED (a glob; a control character; a value over 256
characters; a claim name unset, over 128 characters, or carrying a
space) refuses everyone, EACH row reading `GateState() == "closed"`
beside its refusal (a literal read refuses them too — the accessor is
what M4 drops); the glob and the control-character rows add a subject
holding the RAW value exactly, which the literal read ADMITS and the
closed verdict refuses; the OFF and ON rows read their own state (`off`,
`on`); a padded value reads trimmed and ON. Mutants: M1–M3 by a row; M4
by the accessor on every CLOSED row.

**G5 — the boot still refuses** (`internal/config`, UNCHANGED and
green): `TestOIDCProvisioningEnvValidationMatrix` (every malformed map
shape, a required value with a glob, a claim name with a space, the
cross-key laws) and `TestOIDCProvisioningTOMLFileSpelling` ("a malformed
map in the file fails the boot naming the key"). Mutant: M6 reds the
cell of the check that moved.

**The mutants, named.** M1 THE GATE OFF AGAIN — the map's error zeroes
the gate's two keys (today's line restored). M2 A MALFORMED VALUE
ADMITTED — the builder reads a glob as a pattern, or treats a malformed
value as unset. M3 THE GATE CLOSED UNCONDITIONALLY — the fallback refuses
every sign-in. M4 THE SHAPE LAW ONLY ON THE MAP'S ERROR PATH — the
well-formed-map build keeps today's unchecked read. M5 PROVISIONING LEFT
ON UNDER THE FALLBACK — the fallback keeps creation (`AutoCreate`);
a kept take-over flag is inert without a map (`SyncOn()`), so (a) is
its red. M6 THE BOOT STOPS REFUSING — a check moves out of the boot into
the policy build. M7 THE REFUSAL'S SHAPE CHANGES — a new slug, a missing
row, a missing cause in the log. Each reds at least the pins named for it;
the handoff records each red line, named or not (A9: the reviewer re-runs
them).

## 5. The owner list — the master's rulings (round 1; ruled for now, the owner may overrule)

The round-1 review's seven items, each ruled by the master; the reasons
are the record's own, verified there by reading and running.

1. **THE FAIL-CLOSED SHAPE — RULED FOR NOW.** A required value or claim
   name that fails its shape at a policy built past the validation
   CLOSES the gate — every sign-in refused with today's `no-account`,
   the one `user.login.failed` row, the slug; never OFF (the fail-open
   this change removes), never a glob read as a pattern (a widening the
   boot itself names as a mistake). A restriction that cannot be read
   refuses; CLOSED costs availability only and is loud — at the boot
   (ruling 6) and at each refusal (G1 (c), G2, G3).
2. **ONE LAW AT EVERY POLICY BUILT PAST THE VALIDATION, the well-formed
   map included — RULED.** A change on rows no product boot reaches:
   the boot refuses the door off, an empty or malformed claim name and a
   malformed value before any server is built, and both validators
   refuse surrounding whitespace, so every string that passes them is a
   fixed point of the trim — the second line sees the string the boot
   saw. The only observable gain on those rows is the verdict and its
   two log lines (and the raw-value subject of G4); G3 and G4 pin
   exactly that.
3. **BOTH KEYS TRIMMED AT THE SECOND LINE — RULED.** The two keys are
   read trimmed at their edges, as the environment reader hands them
   over (`envOr`, the builder today, the map's parser around its
   entries). The file layer's refusal of padding is a pre-existing
   asymmetry — it holds for both keys — queued for both (the proposal).
4. **A VALUE WITHOUT ITS CLAIM IS CLOSED — RULED.** OFF would be the
   fail-open; today's outcome is the same by accident (`claims[""]` is
   absent), logged as "not held" with an empty claim name — CLOSED by
   decision is that outcome with a cause.
5. **THE ZERO VALUE ADMITS — RULED.** The closed verdict is the
   builder's alone; no zero field ever refuses. In product code the zero
   value was constructed only at the builder's error return and
   `initAuth`'s reassignment — both removed here; the zero value is the
   configured default (`oidc_require_claim` off), never a dropped
   restriction.
6. **THE LOG — RULED (the reviewer's way on D3).** The boot names the
   gate's state at EVERY boot — one field on `oidc login active`, so a
   closed gate under a well-formed map, where no error line fires,
   never looks healthy; the map's error line keeps naming provisioning
   off, the state and the entry; a closed gate's refusal names it in the
   log (G2, G3 pin it); the row and the slug do not change (ruling 5).
   The lines leak nothing the boot does not already print: the map's
   entry (operator configuration), the required value (on the Info line
   today), the subject and the claim NAME at a refusal — never a claim
   value, a secret or a token.
7. **THE PIN KEEPS ITS NAME — RULED.** "Bypassed validation turns
   provisioning off" stays true; the gate's half was never in the name.
   The state store's standing jit pins keep citing it (§9).

## 6. Alternatives considered and rejected

- **Zeroing only the map's half in `initAuth`**: the builder would keep
  returning a zero policy on the map's error, and the next caller would
  inherit the fail-open. The cure belongs where the policy is made.
- **A door shut — refuse every sign-in under the fallback**: it refuses
  the gate's legitimate holders; M3 is its name.
- **A malformed value read as OFF**: the fail-open by another route; M2.
- **Validating the raw, untrimmed value**: a padded value in code would
  close a gate the same value in the environment boots with trimmed; the
  builder's and the reader's trim is one reading.
- **Moving the validators into `auth`**: no behaviour, churn under
  `internal/config`, and G5's "no file changes there" is the cleaner
  proof that no check left the boot.
- **A reason slug or an audit action of its own for the closed gate**:
  ruling 5 — one shape, no account oracle; the cause is in the log.
- **A new key to make the fallback explicit**: nothing to configure —
  the branch exists for a configuration that skipped the configuration
  layer's own law.

## 7. Risks and their bounds

- R1 — the verdict is computed once, at the build; the sign-in path
  still validates nothing (the archived law). A regression reds G4.
- R2 — the well-formed-map rows (G3) tighten a path no product boot
  reaches; the product paths refuse those values at the boot (G5).
- R3 — `RolesClaim` kept under the fallback: the sync and the creation's
  mapped role are guarded by `SyncOn()`, which needs the map; the
  warning line is guarded the same way. G1 (b)'s "keeps its role" leg
  reds a regression.
- R4 — G1 (d) and G3 ride `slog.Default()` being read at the server's
  build; the logger is installed before the env is built, the lines are
  read once, and the swap stays in a sequential test (§4).
- R5 — one clause in `auth.md`; no pixel moves (`web/src` empty — the
  A18 proof); the docs build runs at the master's committed-tree check.

## 8. The docs (the one clause)

`docs-site/docs/self-hosting/auth.md`, the role sync's third law ("An
absent claim changes nothing ... Gate such users with
`oidc_require_claim`.") gains one clause: the gate is a restriction that
stands on its own — it never depends on the role map, and only unsetting
the key turns it off. The page's "Every key is checked at boot" sentence
and the Zitadel walkthrough's commented `TESTORAMA_OIDC_REQUIRE_CLAIM`
line stay as they are.

## 9. The zone

Owned: `internal/auth/oidc_provision.go` (the builder, the gate's
resolution, `Admits`, the type's doc, the new field and its accessor);
`internal/auth/oidc_provision_test.go` (G4);
`internal/server/middleware_auth.go` (`initAuth`'s OIDC block and its
comments); `internal/server/routes_oidc.go` (the gate branch's log line
and comment); `internal/server/it_oidc_provision_test.go` (G1–G3, the
header); `docs-site/docs/self-hosting/auth.md` (the one clause); this
change's directory. Untouched: `internal/config/**` (G5 green as it
stands), `web/src/**` (the A18 proof), `openspec/specs/**` (the master
archives), the migrations (schema: none), `cmd/**`.
SHARED WITH `add-oidc-state-store` (in flight; its design §10 owns the
same files): `middleware_auth.go` (both grow the `oidc login active`
line — here the gate's state, there `state_store=database`),
`routes_oidc.go` (it edits the callback's state calls above the gate
branch) and `auth.md` (it edits "The sign-in state"; here the role
sync's third law). One owner at a time: the first to land lands whole
and the second rebases those three hunks and re-runs its focused cells;
the pin's name is kept (decision 7), so the state store's standing jit
pins cover it when it lands second. G1 (d)'s logger capture lives in
`it_oidc_provision_test.go`, never in `it_oidc_test.go` (the state
store's). RULED (the master, round 1): this change lands FIRST and the
state-store lane merges `main` after it.
