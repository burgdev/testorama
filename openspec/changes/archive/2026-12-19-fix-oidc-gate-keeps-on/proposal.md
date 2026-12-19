# Proposal: fix-oidc-gate-keeps-on

## Why

The source is the alpha.3 train's batched confirmation (Opus,
`_work/briefs/train-confirmation-1218e-opus.md`, §2 and its Q1), carried
verbatim: "in #40, if a config bypasses validation with a malformed role
map, the required-group gate is switched off too. A pinned test proves an
existing account without the required group can then sign in, which
contradicts that test's own comment. Neither product boot path can reach
this, so it doesn't block the cut. I recommend keeping the gate on when
only the map is malformed, queued after the cut." The master queued it;
this is that change. The master's law for it, verbatim from the brief:
"a config that bypassed validation turns PROVISIONING off (today's law
for accounts and roles) but keeps the GATE on whenever its required-claim
pattern is set and well-formed (the gate is a restriction: switching a
restriction off is the fail-open; an unparsable required-claim pattern
fails CLOSED: the sign-in refused with today's refusal shape and an audit
row)".

The defect, as the code reads it (symbols, no line numbers):

1. **THE BUILDER RETURNS THE ZERO POLICY ON THE MAP'S ERROR.**
   `auth.BuildOIDCProvisioning` parses the role map
   (`auth.ParseOIDCRoleMap`) and on its error returns
   `OIDCProvisioning{}` beside it — the zero value the type documents as
   "every provision off". That zeroes `RequireClaim` and `RolesClaim`
   too, the two keys of a gate that never reads the map:
   `OIDCProvisioning.Admits` compares the claim's values to the required
   value and answers `true` the moment the value is empty.
2. **THE SERVER ZEROES IT AGAIN.** `Server.initAuth`
   (`internal/server/middleware_auth.go`) logs "the configuration did not
   validate — every provision is OFF" and sets `prov =
   auth.OIDCProvisioning{}`; the `oidc login active` line then prints
   `require_claim` empty.
3. **THE PIN PROVES THE FAIL-OPEN.** `TestOIDCJITBypassedValidationTurnsProvisioningOff`
   (`internal/server/it_oidc_provision_test.go`) builds a configuration
   in code with the map `team-dev=superuser` and the required value
   `testorama-users`, and asserts that a pre-existing account signing in
   with `groups=["team-a-dev"]` is ADMITTED — while its own comment says
   "never a gate that fails open or closed at a map it cannot read". The
   archived change's design §12 ruling 11 pinned it as "today's law" (its
   N1, the code review's finding); this change reverses that ruling's
   gate half, and its provisioning half stands.

Neither product path reaches it: `config.FromEnv` runs
`validateOIDCProvisioning` on the merged view and the file layer
(`internal/config/cfgfile`) validates its own spelling, so a malformed
map fails the boot naming its key and its entry. The branch is the
embedder's — a configuration built in code — and there it is a configured
access gate failing OPEN because of an unrelated key's fault.

## The new law (the two verdicts; the deltas' letter)

A configuration that reaches the server WITHOUT the boot's validation is
read as TWO INDEPENDENT VERDICTS:

- **PROVISIONING** — a role map that does not parse turns it off, as
  before: no account is created, no role is derived or applied, no
  take-over. Today's law for accounts and roles, unchanged.
- **THE GATE** — decided by its own two keys alone, never by the map's.
  The required value unset leaves it off, whatever the claim name. A required value and a claim
  name that each carry the shape the boot demands (`cfgfile.ValidateOIDCRequireClaim`,
  `cfgfile.ValidateOIDCRolesClaim`, read on both keys trimmed at their
  edges as the environment reader hands them over) leave it ON, gating
  exactly as a boot-validated configuration does. A required value that
  does not — one carrying a glob or a control character — or a claim
  name that is unset or not a claim name makes it CLOSED: every sign-in
  is refused with the ONE refusal shape — reason `no-account`, the
  `user.login.failed` audit row carrying the slug (actor `oidc:<ip>`,
  target `auth.oidc`), the cause in the server log — before any lookup
  or creation. No new slug, no new audit action (the standing ruling 5).

Switching a restriction off is the fail-open; a restriction that cannot
be read refuses. The boot's log names the fallback loudly — the map's
entry, provisioning off and the gate's state — and its `oidc login
active` line carries the configured required value and the gate's state
(on, closed or off) at every boot.

## What does NOT change

- **THE BOOT, BOTH PATHS.** No file under `internal/config` changes. The
  environment matrix (`TestOIDCProvisioningEnvValidationMatrix`) and the
  file spelling (`TestOIDCProvisioningTOMLFileSpelling`) stay green
  untouched: a malformed map, a malformed required value and a malformed
  claim name still fail the boot naming the key. The policy build is the
  SECOND line, reading the boot's own validators; it moves no check out
  of the first.
- **THE GATE ON A BOOT-VALIDATED CONFIGURATION** — `TestOIDCJITRequiredClaimGates`
  (the archived P7) unchanged: before any lookup or creation, a bound
  subject gated at its next sign-in, a missing claim refused, live
  sessions not revoked.
- **PROVISIONING UNDER THE FALLBACK** — no creation, no re-role, no
  take-over, exactly as the pin's first half reads today.
- **THE REFUSAL'S SHAPE AND THE SENTENCE** — `no-account`, the one
  `user.login.failed` row, the server log's cause; `LoginView.vue`'s
  sentence untouched. `web/src` stays byte-identical (the A18 proof: an
  empty diff; no UI review is owed).
- **SCHEMA** — none: no migration, no wire change, no new key, no change
  to the schema golden or `config export`.
- **THE STANDING QUEUED ITEMS** of the archived change (claim-loss
  revocation; the bearer plane not gated by the claim) stay queued.

## The owner list — the master's rulings (round 1; ruled for now, the owner may overrule)

Each ruled by the master on the round-1 review; each is restated with
its reason in `design.md` §5.

1. **THE FAIL-CLOSED SHAPE — RULED FOR NOW.** A required value or claim
   name that fails its shape at a policy built past the validation
   CLOSES the gate — every sign-in refused with today's shape — rather
   than switching the gate off (the fail-open this change removes) or
   reading the value leniently (a glob matched as a pattern). A
   restriction that cannot be read refuses; the owner may overrule.
2. **ONE LAW AT EVERY POLICY BUILT PAST THE VALIDATION — RULED.** The
   gate's verdict is decided by its two keys alone at EVERY such build —
   under a well-formed map as under a malformed one. Today the
   well-formed-map path trims the required value and gates with it,
   unchecked; a glob there matches nothing by accident. The only
   observable gain on those rows is the verdict and its two log lines,
   and G3 and G4 pin exactly that; no path a product boot can reach
   changes.
3. **BOTH KEYS TRIMMED AT THE SECOND LINE — RULED.** The two keys are
   judged trimmed at their edges, as `envOr` hands them to the boot and
   as `BuildOIDCProvisioning` reads them today — so a padded key in code
   gates exactly as the same key set in the environment does. (The FILE
   layer copies its bytes and refuses padding at the boot — a
   pre-existing asymmetry between the two product paths, for both keys,
   queued below, not this change's.)
4. **A REQUIRED VALUE WITHOUT ITS CLAIM IS CLOSED — RULED.** A gate told
   no claim to read refuses every sign-in — today's outcome by accident
   (`claims[""]` is absent), now by decision, the boot's own cross-key
   law ("needs the claim it reads") read at the second line.
5. **THE ZERO VALUE KEEPS ADMITTING EVERYONE — RULED.**
   `OIDCProvisioning{}` is "every provision off" with the gate OFF, as its
   documentation says; the closed verdict is set by the builder alone,
   never by a zero field.
6. **THE LOG — RULED.** The boot names the gate's state at EVERY boot
   (one field on `oidc login active`, so a closed gate never looks
   healthy); the map's error line names provisioning off, the state and
   the entry; a closed gate's refusal names the closed gate in the
   server log (one branch, pinned); the row and the slug do not change.
7. **THE PIN KEEPS ITS NAME — RULED.**
   `TestOIDCJITBypassedValidationTurnsProvisioningOff` is the pin the
   archived record and the ledger cite; its comment and its assertions
   are rewritten to the new law.

## Queued (returned to the master, not absorbed — A16)

- The file layer's no-trim of a padded required value against the
  environment reader's trim: `auth.oidc_require_claim = " x "` fails the
  boot while `TESTORAMA_OIDC_REQUIRE_CLAIM=" x "` boots trimmed. The same
  asymmetry holds for the claim name (`auth.oidc_roles_claim = " groups "`
  fails the boot; the environment boots trimmed): the micro item
  names both keys. A one-line alignment in `internal/config`, its own
  micro item; noticed while reading the two paths.
- The archived change's queued items stand as queued.

## The gates this spec owes (evidence under `/home/tobias/.tmp-ci/oidc-gate-logs/`)

The rooted assembler `build-deltas.py --check --root` rc 0, 0 lost
words; `openspec validate fix-oidc-gate-keeps-on --strict`; `bash
scripts/check-vocabulary.sh` and a grep for the banned word over the
untracked files; `./devtool typos`; the design 400 lines or fewer —
recorded in `tasks.md` §6.
