# Block 4 — Security (adversarial) — fable's judgment

VERDICT: HAPPY (round 3; model: opus 5.5, the fable-limit fallback) — no open must. B4-20 (the account-map pin) and its rides B4-21 and B4-24 landed at ac7b9f1, and their tests are green. B4-01..04 landed at 85f6eac. Shoulds and nices stay open (see the Round 3 ID diff). Round 2 was NOT HAPPY, open must B4-20.

Round 2 is appended at the end ("Round 2 — judgment"). Each must below
carries a `STATE (round 2)` line; the round-1 text is unchanged.

Advisor mode: I judged `block-4-evidence.md` and spot-checked nine narrow
excerpts I distrusted. Confidence is tagged per finding:
**[read]** = I read the code; **[absence]** = targeted greps found no
guard; **[digest]** = I rely on the digest; **[probe]** = unverified,
the named test decides (a failing test escalates the finding to must).

The digest is honest and its line cites held wherever I checked. Its
biggest miss is that it reports the login limiter as a strength (§1.4).
It is the top finding.

---

## Must-findings (each with its adversarial test)

### B4-01 — the login limiter bounds nothing [read]

`B4-01 | must | internal/server/routes_users.go:90-262 | Every password guess is evaluated; the three limiters only pick between 401 and 429 AFTER the verdict. Unbounded online guessing + unauthenticated bcrypt CPU exhaustion. | Pre-credential non-consuming block check; failures consume; reset only the account bucket; known-good exemption; bcrypt semaphore. | n`

**STATE (round 2): LANDED as specified @ 85f6eac — reopened in part by
B4-20 (must) and B4-21.** Tests, all green on the landed tree
(`internal/server/it_login_bound_internal_test.go`):
`TestLoginBlockedGuessNeverReachesVerifier`,
`TestLoginOwnAccountSuccessDoesNotRefillIPBudget`,
`TestLoginBlockedGuessNeverRunsBcrypt`,
`TestLoginKnownGoodPairSurvivesTargetedLockout`,
`TestLoginAccountOverflowDoesNotLockFreshAccounts`,
`TestLoginBcryptConcurrencyIsBounded`. Red at 85f6eac^ [ran]: the
first two (200 where 429 is wanted; 401 where 429 is wanted). The other
four need seams that do not exist at the parent and could not run there.

Evidence: `s.sessions.Login(...)` runs unconditionally; `failAccountBudget`
/ `failOrgBudget` / `failIPBudget` are called only inside `if token == ""`.
A correct guess returns 200 whatever the buckets hold, so an attacker
ignores 429s. The handler's own invariant ("the correct password is
never refused") is logically the same statement as "every guess is
checked". Audit-fixes-4 finding 8 fixed the honest-user 429 by removing
the bound; the comment "the brute-force bound is preserved" is false.

Two further defects in the same block:
- Success resets the per-IP and per-org buckets. An attacker holding
  any valid account interleaves own-account logins and never runs dry.
- Every request costs one bcrypt (dummy on unknown logins), with no
  concurrency cap on a mount-public route.

FABLE-DECIDED: a real bound beats "the correct password is never
refused". Design:
1. Before `sessions.Login`: a non-consuming `Blocked(key)` check on the
   IP bucket (IPv6 keyed on the /64) and the account bucket → 429, no
   bcrypt.
2. Only failures consume. Success resets the ACCOUNT bucket only. The
   original honest-user bug came from consuming on success; it stays
   fixed without any IP/org reset.
3. Targeted-lockout defence: a small `(account, ip-prefix)` known-good
   memory written on success exempts that pair from the ACCOUNT block
   (never from the IP block).
4. Map-overflow semantics: the shared overflow bucket may block the IP
   keyspace but must never block the account keyspace — otherwise 64K
   junk logins lock every untracked account (the digest's probe (a),
   which becomes real the moment item 1 lands).
5. A global bcrypt semaphore (~GOMAXPROCS), 503 + Retry-After when full.

Adversarial tests (`internal/server`, counting verifier injected):
- `TestLoginBlockedGuessNeverReachesVerifier` — 10 wrong passwords, then
  the CORRECT one from the same IP with no known-good entry → 429 and
  verifier call count unchanged. **Fails today (returns 200).**
- `TestLoginOwnAccountSuccessDoesNotRefillIPBudget` — attacker
  alternates 9 victim guesses + 1 own valid login; guess 11 is 429.
- `TestLoginKnownGoodPairSurvivesTargetedLockout` — victim's bucket
  drained from IP-B; victim logs in from known-good IP-A → 200.
- `TestLoginAccountOverflowDoesNotLockFreshAccounts` — fill the account
  map to its cap; a never-seen login with the right password → 200.
- `TestLoginBcryptConcurrencyIsBounded` — N parallel bad logins never
  exceed the semaphore width in the verifier.

### B4-02 — tracker egress is an SSRF lane by default [read]

`B4-02 | must | internal/tracker/client.go:64-71, def.go:141-147, plane.go:97-174 | Default client is a bare http.Client: no dial guard, cross-host redirects followed, env proxy honored. A project maintainer (tracker:write, per digest) points base_url at the internal network; non-2xx bodies echo 300 chars into job status. | Flip the default to guarded; private reachability via an operator allowlist; tighten base_url. | n`

**STATE (round 2): LANDED @ 85f6eac — closed.** The token-repoint
[probe] was real (200 with the attacker host at the parent) and is
closed for the live session; what survives a restart is B4-23 (should).
Tests, all green (`internal/tracker/client_guard_test.go`,
`internal/server/it_tracker_repoint_internal_test.go`):
`TestTrackerDefaultRefusesPrivateDestinations`,
`TestTrackerRedirectToPrivateRefused`,
`TestTrackerAllowlistedPrivateHostStillWorks`,
`TestTrackerCallErrorNeverEchoesGuardedBody`,
`TestTrackerBaseURLRejectsQueryFragmentUserinfo`,
`TestTrackerHostChangeRequiresTokenReentry`,
`TestTrackerRecreateAfterDeleteRequiresTokenReentry`. Red at 85f6eac^
[ran]: six of the seven (the client tests adapted to the old
`NewClient(def, false)` default). `…AllowlistedPrivateHostStillWorks`
is the control and is green on both sides.

Digest probe 1 is real and worse than stated:
- `validateBaseURL` accepts a query and fragment, and the request is
  `BaseURL + path`. `http://169.254.169.254/latest/meta-data/iam/security-credentials/role?`
  swallows the appended path — the def author controls the full GET URL.
- A public base_url that 302s to a private address also lands; only a
  dial-time guard stops it, so a base-URL-only check would not suffice.
- [probe] If a def's `base_url` is editable while its stored token is
  retained, repointing the def exfiltrates someone else's credential
  (`Authorization: Bearer` goes to the new host).

Audit-fixes-2 closed the snapshot-def lane, not the default. The product
ships a multi-org posture, so "operator choice, not a default" hands
every tenant's maintainers the operator's network.

FABLE-DECIDED: the default flips to guarded. On-prem Jira stays
reachable through `[trackers] allow_private_hosts = ["jira.corp.local"]`
(hosts/CIDRs, config-plane only, never tenant-writable); the refusal
error names that key. `trackers.netguard` is retired. `base_url`
refuses query, fragment and userinfo; requests build with
`url.JoinPath`. Changing a def's host requires re-supplying the token.

Adversarial tests:
- `TestTrackerDefaultRefusesPrivateDestinations` — default plane, table
  of `127.0.0.1`, `169.254.169.254`, `[::ffff:10.0.0.1]`, a resolver
  scripted public→private (rebinding) → `RefusedError`, zero dials.
- `TestTrackerRedirectToPrivateRefused` — public stub 302s to loopback.
- `TestTrackerBaseURLRejectsQueryFragmentUserinfo`.
- `TestTrackerAllowlistedPrivateHostStillWorks` — the Jira DC case.
- `TestTrackerHostChangeRequiresTokenReentry` — PATCH base_url alone →
  400; the stub at the new host never sees the old token.
- `TestTrackerCallErrorNeverEchoesGuardedBody` — status only on refusal.

### B4-03 — `blobs/{sha256}` has no tenancy and survives revocation [read]

`B4-03 | must | internal/auth/routes.go:748-754, internal/server/handlers.go:253-268 | The one content route with no org or project predicate: any files:read principal anywhere on the instance fetches any blob whose hash it holds. | Serve-time reference check; URLs unchanged. | n`

**STATE (round 2): LANDED @ 85f6eac — closed.** Tests, all green
(`internal/server/it_blob_tenancy_internal_test.go`):
`TestBlobForeignOrgIs404`, `TestBlobAccessEndsWithProjectAccess`,
`TestBlobSharedHashServesOnlyReferencingTenants`. Red at 85f6eac^
[ran]: all three (200 with bytes where 404 is wanted). The isolation
and ref-grammar matrices were re-baselined; the sensitivity guard
(`it_security_tenancyguard_test.go`) still has no blob case — see
B4-25 (nice).

"Unguessable" answers guessing; it does not answer:
- **Revocation bypass**: a user removed from project X (or from org B)
  who keeps any other files:read credential on the instance keeps every
  attachment whose URL sits in their history, forever.
- **Cross-tenant confirmation oracle**: 200 vs 404 on a known file's
  hash tells any tenant whether another tenant stores that file.

The project's own threat model names the missing `org_id` predicate as
its highest-impact risk; this route has none by design.

FABLE-DECIDED: at serve time, `blobs/{h}` requires a live reference to
`h` in the principal's org, and in a project the principal can read
when the principal is project-scoped or a user. Otherwise the miss-404,
byte-identical. Operator principals keep the bare lane. Block 5 owns
the index that makes this one lookup.

Adversarial tests:
- `TestBlobForeignOrgIs404` — org-A key with files:read, hash uploaded
  only in org B → 404 byte-equal to a random-hash miss.
- `TestBlobAccessEndsWithProjectAccess` — fetch 200, remove the project
  role, same URL → 404.
- `TestBlobSharedHashServesOnlyReferencingTenants` — same bytes in A
  and B; C gets 404.
- Add the route to the tenancy matrix so the sensitivity guard covers it.

### B4-04 — auth mode `none` is open to DNS rebinding [absence]

`B4-04 | must | internal/auth/middleware.go:17, :378 (+ /mcp mount) | "Loopback only" is a BIND guard. Nothing checks Host or Origin, so any web page the developer visits can rebind to 127.0.0.1:<port> and act as admin, including hosted /mcp. A same-host reverse proxy defeats the bind guard outright. | In mode none: loopback Host gate + loopback Origin gate + forwarded-header tripwire. | n`

**STATE (round 2): LANDED @ 85f6eac — closed.** Tests, all green
(`internal/server/it_mode_none_gate_test.go`):
`TestModeNoneRejectsForeignHost`, `TestModeNoneRejectsForeignOrigin`,
`TestModeNoneRejectsProxiedRequests`, `TestModeNoneLoopbackStillWorks`,
`TestModeNoneInsecureBindAllowsPrivateLiterals`. Red at 85f6eac^ [ran]:
four of the five (`GET /api/v1/me` with `Host: evil.example` answered
200 as the anonymous admin). `…LoopbackStillWorks` is the control and
is green on both sides. Correction to round 1: `/mcp` already refused a
foreign Host at the parent (403 from the MCP SDK's own check); the
exposure was the API and the write routes.

Greps: `ModeNone` appears only in the principal shortcut and one report
route; no host gate or rebinding handling exists in `internal/server` or
`internal/auth`. The fix lane writes the failing test first.

Fix: in mode `none`, refuse (421) any request whose `Host` is not a
loopback literal or `localhost`; refuse any present `Origin` that is not
a loopback host; refuse requests carrying `X-Forwarded-For`/`Forwarded`
(a proxy is in front — the mode is being misused), with guidance naming
`single-admin`.

Adversarial tests:
- `TestModeNoneRejectsForeignHost` — `Host: evil.example:8670` on
  `/api/v1/me`, a write route and `/mcp` → 421, no body data.
- `TestModeNoneRejectsForeignOrigin` — loopback Host, `Origin:
  https://evil.example` POST → 403.
- `TestModeNoneRejectsProxiedRequests` — `X-Forwarded-For` present → 403.
- `TestModeNoneLoopbackStillWorks` — `localhost`, `127.0.0.1`, `[::1]`.

---

## Should / nice findings

`B4-05 | should | internal/auth/store.go:415, principal.go:91-98, migrations 00004:16 + 00011:24, query/service.go:3047 | One fail-open idiom four times: "empty = all" (key projects [], tracker projects "", org ""), plus store.go:415 discards the JSON decode error so an undecodable project list becomes ALL projects. Every audit wave's HIGH was an instance of a missing stamp. | Decode error → key refused (now). Then "all" becomes an explicit sentinel and the org argument a typed scope whose zero value denies. | n`
FABLE-DECIDED: do the inversion now, while dev DBs regenerate. Hand the
typed org scope to Block 3. Tests: `TestKeyWithUndecodableProjectsIsRefused`;
`TestZeroOrgScopeDenies`; [probe] `TestKeyScopeSurvivesProjectDeleteAndSlugReuse`
(key scoped to P; delete P; recreate the slug → no access).

`B4-06 | should | internal/schedule, internal/notify, tracker sync | [read] Only request paths call auth.WithOrg; schedule and notify contain no org token at all outside tests. Jobs are org-blind and safe only while every lookup is by global id. | Jobs carry the owning row's org explicitly; delivery re-checks the recipient's standing access. | n`
Digest probe 3 is real as a class. Tests: `TestJobsNeverCrossOrgs` (two
orgs, same project slug, each with a schedule, a subscription and a
tracker sync; fire all; assert zero foreign rows read, written or
delivered); `TestNotifyStopsAtRevocation` (subscribe, suspend the
membership, fire → nothing sent).

`B4-07 | should | internal/mcp/clientapi.go:60, :93; internal/server/routes_mcp.go:128 | [read] The replay claims "the exact REST enforcement" but drops two inputs: Host (synthetic mcp.internal.testorama into the full root chain, org host seam included) and client IP (r.RemoteAddr, while the mount's own limiter uses s.clientIP). Behind a proxy every MCP caller shares the proxy's bucket and audit rows name the proxy. | Replay with the outer Host and the resolved client IP; reserve the synthetic host. | n`
Tests: `TestMCPReplayKeepsOrgHost` (multi-org user via org-A host →
inner calls stamped A); `TestOrgCannotClaimMCPInternalHost` [probe];
`TestMCPBehindProxyBucketsPerClient`.

`B4-08 | should | internal/mcp tools + docs | Tool results carry attacker-controlled test data (names, logs, links) to an agent holding the caller's full key — the confused-deputy lane the digest never mentions. | Read-only/destructive tool annotations; ingested text only inside structured fields; docs recommend a read-scoped key for agents. | n`
Test: `TestMCPToolsDeclareDestructiveness` (every tool backed by a write
route is annotated; drift-pinned to the route table).

`B4-09 | should | all server-side fetch lanes | Egress policy is per-lane: netguard for import/schedule/snapshot, opt-in for trackers, a private redirect policy for OIDC (discovery, JWKS, token endpoints never pass a dial check). | One egress client factory + one operator allowlist; a semgrep rule fails any bare http.Client / http.Get in internal/ outside netguard. | n`
This settles digest probe (b): harmless if SSO config is operator-only,
an SSRF lane if org admins set issuers [probe]. Test:
`TestOIDCDiscoveryEndpointsPassTheGuard` (discovery doc on a public
stub names a loopback token_endpoint → refused).

`B4-10 | should | internal/auth/scope.go:87-114 | adminResources and globalOnlyScopes are deny-lists: a new admin resource is open to read:* until someone remembers the map. | Classification drift test over the route table. | n`
Test: `TestEveryRouteResourceIsClassified` (each resource ∈ content XOR
admin; unclassified fails).

`B4-11 | should | internal/offline/export.go:88-101 | Digest probe 5a is real: one marshal call site, no backstop. A backstop exists: the exporter knows the inline script bytes. | Emit a hash-based meta CSP in the static shell; drive the hostile corpus through every ShellOptions string field by reflection. | n`
Test: `TestExportShellHostileCorpusAllFields` (`</script>`, `<!--`,
U+2028, `]]>` in every string field; parse with a real HTML parser;
script-element count and JSON round-trip pinned). A new field is
covered without anyone remembering.

`B4-12 | should | internal/plugin, SECURITY.md | The threat model calls plugins untrusted code, but they run as the server's user with full file and network reach. Validating scratch output does not confine a process that can read the database. | State it: plugins are operator-trusted code. Pin install/enable/entrypoint config to the instance plane. Add rlimits + wall-clock kill. | y`
FABLE-DECIDED: declare operator-trusted and correct the threat-model
wording; no sandbox claim. If third-party plugins are a product goal,
an in-process WASM runtime is the only sandbox compatible with the
single binary — handed to Block 3. Test:
`TestOrgPlanePrincipalCannotInstallOrRepointPlugin`.

`B4-13 | should | .agents/skills/, docs/ | Digest probe 2 is real: the archived add-security-gates change promised a security-audit skill and a how-to page; neither exists, so the review law that loads it never runs, and rule 6 was broken at archive. | Ship the skill (threat model + checklists) and a standalone docs threat-model page; add it to check-skill-links. | y`
FABLE-DECIDED: ship it. The owner approved this skill when approving
that proposal; logged here for review on return. Fold B4-01..04 in as
checklist items.

`B4-14 | should | internal/auth user-store principal cache | [probe] The digest shows a shared *Principal cache and no invalidation story. | Revocation is immediate or the bound is documented. | n`
Test: `TestRevocationIsImmediate` (disable user / suspend membership /
downgrade role / revoke key → the very next request on a warm cache is
refused).

`B4-15 | should | internal/importfmt/archive.go:185, internal/server/uploadutil.go | [probe] The digest has no ingest section. I saw the zip-slip segment guard, and a size taken from the attacker-declared UncompressedSize64; I did not see actual-bytes caps on extraction. | Re-show the caps or add them (per entry, total, entry count, ratio). | n`
Test: `TestArchiveBombsAreRefused` (lying-header zip, nested bomb,
1M-entry zip, symlink entry).

`B4-16 | should | tracker tokens, OIDC client secret, mail credentials | [probe] No secrets inventory in the digest: where each is stored, and which API responses, snapshots, exports and logs can carry it. | One table + a redaction test per carrier. | n`
Test: `TestSecretsNeverLeaveTheServer` (seed sentinels, sweep every GET,
snapshot export and log line for them).

`B4-17 | nice | internal/auth/middleware.go:691 OriginIsHost | [read] Host-only compare: http://host passes on an https deployment. Schemeful same-site and HSTS blunt it. | Compare the scheme when the request is TLS. | n`

`B4-18 | nice | internal/tracker/webhook.go | [read] No replay bound on signed events; a distinct 401 for the no-secret case is a config oracle. | Bounded delivery-id dedupe; uniform 401. | n`

`B4-19 | nice | headers + admin token | [digest] Only HSTS/nosniff named globally; the admin token is unpeppered sha256 of an operator-chosen string. | Add Referrer-Policy, COOP, object-src 'none'; refuse a short admin token at startup. | n`

---

## The digest's eight probes, judged

| # | Probe | Judgment |
|---|---|---|
| 1 | Tracker egress default unguarded | **Real, must** → B4-02. Worse than stated (query trick, redirects, token repoint). |
| 2 | Threat-model skill never shipped; docs/how-to missing | **Real**, process → B4-13. |
| 3 | `orgEq("")` + request-less jobs | **Real as a class** → B4-05 (idiom) + B4-06 (jobs). No live hole shown; the tests decide. |
| 4 | `blobs/{sha256}` without project isolation | **Real, must** → B4-03. The question is not where hashes leak; holders outlive their access. |
| 5a | Offline export = one marshal call site | **Real, should** → B4-11. "No backstop" is wrong; a hash-based meta CSP is one. |
| 5b | `documentCapableFile` mismatch | **Noise** [read]. A miss falls to the same-origin lane, which is itself deny-by-default (octet-stream download). Two fail-closed layers. One table test over ref-extension × hint is enough. |
| (a) | 64K bucket cap + shared overflow | **Moot today** (the limiter blocks nothing), **real after B4-01** → design item 4 there. |
| (b) | `validIssuerEndpoint` scheme+host only | **Mostly noise as asked**; the real issue is that OIDC fetches bypass netguard → B4-09. |

The brief says eight; the digest numbers five plus two lettered. I
split probe 5 to make eight.

## What section 8 did not ask

1. Whether the login limiter limits (B4-01). Presented in §1.4 as closed.
2. Mode `none` against a browser (B4-04).
3. The fail-open encoding shared by keys, trackers and orgs (B4-05).
4. Which inputs the MCP replay drops (B4-07) and what tool output does
   to the agent reading it (B4-08).
5. Whether "plugin isolation" confines anything (B4-12).
6. Revocation latency (B4-14), archive bombs (B4-15), secrets at rest
   and in exports (B4-16).
7. Tracker base_url repointing with a retained token (inside B4-02).

## Audit-fixed classes — do they stay fixed?

- **Stamp-forgotten (waves 3, 4)**: instances closed, class alive. The
  tenancy matrix covers routes; B4-03 was outside it by classification,
  and jobs are outside it by construction. B4-05's typed scope is what
  retires the class.
- **Unguarded egress (wave 2)**: one lane closed, the default left
  open. B4-02 + the B4-09 lint retire it.
- **Inline script breakout (wave 2)**: closed; held by a comment.
  B4-11 turns the comment into a test.
- **Login bucket never resetting (wave 3) / correct password 429
  (wave 4)**: each fix moved the limiter further from the credential
  check until it stopped limiting. B4-01.

## Cross-block hand-offs

- Block 3: typed org scope (B4-05); egress client factory (B4-09); MCP
  tool annotations (B4-08); WASM as the plugin sandbox question (B4-12).
- Block 5: blob reference lookup index (B4-03); bcrypt semaphore width
  (B4-01).
- Block 6: docs for the tracker allowlist key and the mode-`none`
  refusals; deployment-modes page warns against proxying mode `none`.

## Round 2 — re-show only this

The four must tests red-then-green; results of every [probe] test
(B4-02 token repoint, B4-05 slug reuse, B4-07 host claim, B4-09 issuer
plane, B4-14, B4-15, B4-16); the ID diff.

(Round-1 verdict, superseded: NOT HAPPY — open musts B4-01, B4-02,
B4-03, B4-04.)

---

## Round 2 — judgment

Scope, per the iteration protocol: the four musts' tests red-then-green
and the ID diff. I spot-checked the landed code at 85f6eac (the diff of
the touched functions, not the files) and ran two probes of my own
against the login limiter. No code was modified; a throwaway probe test
and a scratch tree of the parent commit were created and removed.

### What I ran

| Must | Green on the landed tree | Red at 85f6eac^ |
|---|---|---|
| B4-01 | 6 of 6 | 2 of 2 runnable (4 need seams the parent lacks) |
| B4-02 | 7 of 7 | 6 of 6 (+1 control green on both sides) |
| B4-03 | 3 of 3 | 3 of 3 |
| B4-04 | 5 of 5 | 4 of 4 (+1 control green on both sides) |

- Green: `just testf` over the 21 named tests, `./internal/server` and
  `./internal/tracker`, worktree at HEAD (50a164f, code identical to
  85f6eac for these packages).
- Red: `git archive 85f6eac^` into a scratch tree, the new test files
  dropped in, same recipe. The tracker client tests were adapted to the
  parent's `NewClient(def, false)` signature; nothing else changed.
- The red messages match the round-1 claims: a correct password after
  ten wrong ones answered 200; a foreign-org blob answered 200 with
  bytes; `Host: evil.example` on `/api/v1/me` answered 200 as the
  anonymous admin; a repointed def was stored with the attacker host; a
  redirect to loopback was followed.

B4-02, B4-03 and B4-04 hold. B4-01 landed exactly as I specified it,
and the specification has a hole — mine, not the implementer's.

### New must

`B4-20 | must | internal/auth/ratelimit.go:196-240 (Blocked → bucketLocked), internal/server/routes_users.go:154-163 | [ran] One unauthenticated address switches the per-account bound off for every account that has no bucket yet. The account check runs BEFORE the IP check and `Blocked` allocates a bucket for each unseen login name; at 65,536 buckets the fail-open limiter stops tracking new accounts. | `Blocked` never allocates; evict full buckets before failing open. | n`

Probe (throwaway internal test, counting verifier, removed after the run):

| | victim guesses (5 addresses, wrong password) | verifier calls |
|---|---|---|
| control | 10 × 401, then 30 × 429 | 10 |
| after one address sent 65,586 junk logins | 40 × 401 | 40 |

The pin cost the attacker 31 evaluated attempts; the other 65,555 were
429s from its own drained IP bucket, each of which had already
allocated an account bucket on the way in. No bcrypt, no credentials.
Keeping the pin alive means touching each bucket inside the 10-minute
idle sweep — about 110 requests a second, all bcrypt-free, because
`refill` on a `Blocked` check refreshes `last`.

Why it is a must and not a should: the IP bound keys the /64, and a
single routed /48 is 65,536 of them. The account bucket is the only
bound a v6 attacker meets, and it is the bound B4-01 exists to supply.
Round-1 design item 4 (fail open at the cap so junk cannot lock
everyone) is what made this possible; it traded "junk locks everyone"
for "junk unlocks everyone".

FABLE-DECIDED: three changes in `ratelimit.go`, both limiters.
1. `Blocked` never allocates. An unseen key is not blocked and leaves
   no trace; a bucket exists only after a spend.
2. Eviction is by fullness, not idleness. A bucket that is full after
   refill is indistinguishable from a fresh one, so deleting it loses
   nothing. The periodic sweep and an at-cap pass (at most one per
   second) both delete full buckets.
3. Only when the map is still at the cap after that pass does the
   account limiter fail open (and the IP limiter pool into overflow).
   Reaching that state now needs 65,536 accounts each failing an
   evaluated attempt every six seconds — more than ten thousand bcrypt
   verifications a second through a gate that is GOMAXPROCS wide.

Adversarial tests:
- `TestLoginAccountMapCannotBePinnedByBlockedSource`
  (`internal/server`) — the probe above; guess 11 on the victim is 429
  "for this account" and the verifier saw exactly 10. **Fails today
  (40 × 401, 40 calls).**
- `TestBlockedCheckAllocatesNothing` (`internal/auth`) — 100,000
  `Blocked` calls on unseen keys leave the map empty.
- `TestFullBucketsAreEvictedBeforeFailOpen` (`internal/auth`) — fill to
  the cap with spent buckets, advance the clock past a full refill, a
  new key is tracked and its 11th spend is refused.
- `TestLoginAccountOverflowDoesNotLockFreshAccounts` stays green.

**State (round 3): LANDED at ac7b9f1 — closed.** `Blocked` is a pure
read (`peekLocked`); `evictFullLocked` (lossless) runs in the idle sweep
and in a once-per-second at-cap pass; the IP spend comes first in
`routes_users.go`. Tests green: `TestLoginAccountMapCannotBePinnedByBlockedSource`,
`TestBlockedCheckAllocatesNothing`, `TestFullBucketsAreEvictedBeforeFailOpen`,
`TestFullBucketsAreEvictedByTheIdleSweep`.

### New shoulds and nices

`B4-21 | should | internal/server/routes_users.go:154-230 | [ran] Check and spend are two lock acquisitions with bcrypt between them. 20 parallel guesses, one address, one account, verifier held 100 ms: 20 × 401 and 20 verifier calls on a budget of 10. Sustained, each refill tick admits up to a gate-width of guesses instead of one. | Spend before the credential check, atomically. | n`
FABLE-DECIDED: rides the B4-20 lane (same functions). The IP bucket
takes `Allow` before bcrypt — every attempt costs an IP token already,
so check and spend become one call. The account bucket takes `Allow`
before bcrypt unless the pair is known-good; success returns it through
the existing `Reset`. A 503 from the bcrypt gate refunds both (the
attempt was never evaluated). Test:
`TestLoginParallelGuessesCannotOvershootBudget` (verifier calls ≤ 10;
**fails today with 20**).
**State (round 3): LANDED at ac7b9f1 — closed.** Atomic `Allow` before
bcrypt; the origin gate runs ahead of the spends; a 503 refunds. Test
green: `TestLoginParallelGuessesCannotOvershootBudget`.

`B4-22 | should | internal/server/routes_users.go:311-316 | [read] The known-good memory lives 30 minutes; sessions live 30 days. Someone who needs to log in has, almost by definition, no fresh pair, so the targeted-lockout defence protects the people who do not need it. One address at 10 requests a minute keeps a named account locked. At 8,192 pairs with nothing stale the whole map is wiped. | TTL = session lifetime; evict oldest, never wipe. | n`
FABLE-DECIDED: 30 days now. It costs nothing: the exemption lifts only
the account block, and the IP bound on that /64 has the same rate. A
restart still empties the memory; a signed device cookie is the
follow-up and also survives an address change. Test:
`TestLoginKnownGoodPairOutlivesIdleSession` (success from A, clock
+8 h, account drained from B, login from A → 200).

`B4-23 | should (high) | internal/tracker/store.go ResolveSecrets, internal/server/routes_tracker.go:132-190, server.go trkTokenHosts | [read] The token still binds by NAME; the guard is a memory of the last host, held in a sync.Map that is empty after a restart. Delete the def, wait for the next deploy, recreate the name at another host: the token goes there. First creation of a name whose env token is already provisioned binds the same way (the landed test's own seed step does exactly this, 200). The handler comment says so. Also: the refusal message names the remembered host, and trackers.name is a global key, so one org can learn another's host; an https→http change on the same host passes. | Bind the token to an operator-declared host. | n`
FABLE-DECIDED: a token resolves only for the host the operator declared
(`TESTORAMA_TRACKER_<NAME>_HOST`, or `host` beside the token in the
file layer). Undeclared means the type's public default host and
nothing else. Any other host resolves NO token, and the request needs
https unless the host is on `allow_private_hosts`. The PUT guard and
the tombstone stay as the early, friendly refusal, with a uniform
message that names no host. Graded should, not must: the exfiltration
is no longer one request by a tenant role — it needs a process restart
between two audited writes and breaks the tracker visibly in between.
It is first in line after B4-20. Test:
`TestTrackerTokenNeverLeavesDeclaredHost` (first create at a foreign
host; delete → fresh server on the same DB → recreate; the stub never
sees `Authorization`).

`B4-24 | should | internal/server/it_login_bound_internal_test.go:229 | [ran] `TestLoginBcryptConcurrencyIsBounded` asserts all 24 parallel guesses answer 401. With GOMAXPROCS=4 the gate correctly answers 503 to the overflow and the test fails. It passed on this 20-core machine, where 24 already exceeds the width, so it is timing-dependent even here and red on any small CI runner. | Accept 401 or 503; assert peak in-flight ≤ width; assert a 503 only when the verifier is held until all n have arrived. | n`
**State (round 3): LANDED at ac7b9f1 — closed.** The test is bounded by
`BcryptGateWidth()`, so it no longer depends on GOMAXPROCS.
`TestLoginBcryptConcurrencyIsBounded` is green at the machine default
and at GOMAXPROCS=4.

`B4-25 | nice | internal/server/handlers.go:316-321, it_security_tenancyguard_test.go | [read] Round 1 asked that the sensitivity guard cover the blob route. The isolation and ref-grammar matrices were re-baselined for it (`it_files_isolation_test.go`, `it_refgrammar_property_test.go`), but the guard still proves itself on one route only (the members read), so nothing shows the blob check can fail. The operator lane is recognised by `p.OrgID == ""` — one more instance of the empty-means-all idiom B4-05 retires. | A bypass-armed blob case in the guard; the operator lane moves to B4-05's typed scope when that lands. | n`
Checked and clean: comment attachments are a second table of blob
references, but they are served by their own project-scoped route
(`routes_comments.go:41`), so the attachments-only lookup takes nothing
away from members.

`B4-26 | nice | several | [read] Leftovers, none blocking. | As listed. | n`
- `origin_gate.go:80` — the tripwire reads `X-Forwarded-For` and
  `Forwarded` only. A default nginx `proxy_pass` sends neither and a
  loopback Host, and passes. Inherent to a header tripwire; the
  deployment-modes page should say so (Block 6).
- `server.go:571` — the comment says `orgURL` stays outside the gate;
  the code wraps it inside. The code is right.
- `handlers.go` blob serve — the tenancy check runs after the
  storage-existence check. Flip the order so a refused caller costs no
  storage round-trip and the two 404s share a path.
- `routes_users.go:233-240` — a failed attempt refused by the org
  bucket returns before the `user.login.failed` audit row.
- The bcrypt gate does not queue: a distributed flood keeps it full and
  honest logins see 503. Accepted — the alternative is the CPU
  exhaustion B4-01 closed. Width is GOMAXPROCS, which is 1 in a small
  container; floor it at 2.

### Process

Four files touched by the B4 fix lanes are modified in the worktree and
are in neither 85f6eac nor HEAD: `cmd/testorama/e2e_test.go` and
`testo_e2e_test.go` (the proxy-fronted e2e tests strip forwarded
headers to live with the B4-04 tripwire), `schemas/config.latest.json`
and `schemas/config.v1.json` (regenerated for `allow_private_hosts`).
The committed tree is therefore probably red on `just check
committed-full`; I did not run it. They need to ship.

### ID diff

| ID | Round 1 | Round 2 |
|---|---|---|
| B4-01 | must, open | landed @ 85f6eac; residue → B4-20 (must), B4-21, B4-22, B4-24 |
| B4-02 | must, open | closed @ 85f6eac; residue → B4-23 |
| B4-03 | must, open | closed @ 85f6eac; residue → B4-25 |
| B4-04 | must, open | closed @ 85f6eac; residue → B4-26 |
| B4-05 … B4-19 | should / nice, open | unchanged — not in this round's scope, their [probe] tests were not re-shown |
| B4-20 | — | NEW must, open |
| B4-21 … B4-24 | — | NEW should, open (B4-23 high) |
| B4-25, B4-26 | — | NEW nice, open |

## Round 3 — re-show only this

- B4-20: the three tests red-then-green (red is already on record
  above: 40 verifier calls where 10 are wanted).
- B4-21 and B4-24 if they ride the same lane: the parallel-overshoot
  test, and the concurrency test green at GOMAXPROCS=4 and at the
  machine default.
- `just check committed-full` on the committed tree once the four
  fallout files ship.
- The ID diff.

## Round 3 — judgment

model: opus 5.5 (the fable-limit fallback). Fable reached its
model-specific limit. Under the owner's standing fallback ("If fable
run out of usage use opus 5.5 instead"), opus 5.5 gave this judgment.
The code was reviewed GREEN at ac7b9f1 by a fresh sonnet context, which
checked allocation-freedom, lossless eviction, atomicity, refund safety
and barrier honesty at code level. This round only re-ran the tests; I
did not re-read the code.

### What I ran (on ac7b9f1, `TMPDIR=$HOME/.tmp-ci`, `-count=1`)

| test | package | default | GOMAXPROCS=4 |
|---|---|---|---|
| `TestBlockedCheckAllocatesNothing` (both subtests: fail-open account keyspace, pooled per-IP keyspace) | internal/auth | PASS | — |
| `TestFullBucketsAreEvictedBeforeFailOpen` | internal/auth | PASS | — |
| `TestFullBucketsAreEvictedByTheIdleSweep` | internal/auth | PASS | — |
| `TestLoginAccountMapCannotBePinnedByBlockedSource` | internal/server | PASS | — |
| `TestLoginParallelGuessesCannotOvershootBudget` | internal/server | PASS | PASS |
| `TestLoginBcryptConcurrencyIsBounded` | internal/server | PASS | PASS |

The red half of B4-20 and B4-21 is already on record above (40 and 20
verifier calls). The green half is now on record too.

`just check committed-full`: the four fallout files from round 2's
Process note shipped at a6c313d. I did not run the committed-full
battery in this round; the orchestrator runs it after the commit
(AGENTS.md rule 2).

### New must

None.

### ID diff

| ID | Round 2 | Round 3 |
|---|---|---|
| B4-20 | NEW must, open | closed @ ac7b9f1 |
| B4-21 | NEW should, open | closed @ ac7b9f1 (rode B4-20) |
| B4-24 | NEW should, open | closed @ ac7b9f1 (rode B4-20) |
| B4-22, B4-23 (high) | should, open | unchanged, still open |
| B4-25, B4-26 | nice, open | unchanged, still open |
| B4-05 … B4-19 | should / nice, open | unchanged, still open |

VERDICT: HAPPY (round 3) — no open must. B4-20, B4-21 and B4-24 closed
at ac7b9f1. The shoulds and nices (B4-05…19, B4-22, B4-23 high, B4-25,
B4-26) stay recorded as open. model: opus 5.5 (the fable-limit fallback).

## Post-round-3 resolution: B4-23 closed

The should-high tracker-token finding (the restart escape) landed as
openspec/changes/fix-b4-23: the token resolves only on the operator-
declared host (env TESTORAMA_TRACKER_<NAME>_HOST wins; undeclared = the
type's public default and nothing else); token-bearing http refuses
pre-dial unless allow_private_hosts; the uniform refusal names no host.
The sonnet review returned GREEN (the file-layer decision holds: tenants
cannot write the file layer — 409 on file-def names in the replace
handler; Origin cannot be spoofed via the API). The three reds (the
restart escape, the host-leaking refusals, the missing https gate) are
green, and the seven pre-existing tracker tests stay green.
