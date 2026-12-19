# Proposal: add-oidc-state-store

## Why

THE SOURCE: the docs micro's Kubernetes page (`2026-12-19-fix-micro-2026-12-18-docs`,
landed as PR #41) states the code's truth — its replica section, verbatim:
"session affinity for single sign-on and the hosted MCP endpoint — a
DEPLOYMENT REQUIREMENT of two or more replicas today (the sign-in state is
in memory by a recorded decision, `internal/auth/oidc.go`), whose cure as
a code fix is queued as its own change (the queued list below)". The
master's ruling it records, verbatim: "the session-affinity requirement's
cure is a code fix, queued as its own change: the sign-in round-trip's
state persisted so any replica finishes a login (the hosted MCP
transport's sessions with it); until it lands, the page states the
requirement."

THE BRIEF: "the sign-in state in the database, so two or more replicas
need no session affinity". An ACCESS change (security design, read as
such). ROUND 1 (GLM-5.4, FIX-FIRST): D1–D6 cured, F1–F8 folded
verbatim; the master RULED the three owner questions for now (design
§11: the verifier sealed NOW, the hosted MCP a sibling, the TTL
compiled) — the owner may overrule.

THE FACT TODAY (`internal/auth/oidc.go`): `OIDCProvider.pending`, a map
keyed by the state value under a mutex, holds each flow's PKCE verifier,
next path, client IP and expiry; `StartLogin` mints, sweeps the expired
entries (`sweepLocked`) and caps the store (eight live flows per IP,
4096 globally); `Redeem` consumes a flow by deleting it. The header
records the decision: "State is IN MEMORY by decision (design.md D4) …
multi-instance scale-out would revisit this." `routes_oidc.go` peeks the
next path (`StateNext`) and redeems through the same provider. A callback
that lands on another replica finds no flow and answers reason `state`.
This change is that revisit: the state moves into the database.

## What changes

- **ONE TABLE, ONE MIGRATION** (`00063_oidc_flow_states.sql`, one
  portable file, the next free number): `oidc_flow_states` keyed by the
  state's SHA-256 digest, carrying the issuer, the redirect URI (bounded
  at 2048 bytes), the PKCE verifier SEALED at rest, the next path, the
  client IP, the created time and the expiry; two indexes (the sweep's
  and the per-IP cap's). `sqlc` regenerated (a new query file;
  `models.go` gains the row). No config key, so `SchemaMinor` stays 8
  and the schema goldens are untouched (design §6).
- **THE VERIFIER IS SEALED AT REST** (the master's ruling on round 1):
  AES-256-GCM under a key derived from the deployment pepper
  (`TESTORAMA_KEY_PEPPER` — the one every replica already shares for
  sessions), standard library only, no new key, no `SchemaMinor`; a
  reader of the raw column holds ciphertext, and the seal opens only
  with the shared pepper (design §2, §6.5; P19, P20).
- **THE FLOW**: a row is WRITTEN when a sign-in starts and DELETED when
  its callback consumes it — single-use by deletion. The callback reads
  the flow once and claims it with the delete; the loser of two racing
  callbacks is refused as a replay, on one replica or on two. The next
  path rides the consumed row to the landing (`StateNext` goes).
- **THE REPLICA LAW**: any replica redeems a flow another replica
  started; no replica keeps a flow state in memory. A provider built
  without the store refuses to sign in — there is NO memory fallback.
- **THE INVARIANTS, each pinned with its mutant** (design §4): a state
  minted on one replica is honored on another (two stores over one
  database); a replayed state is refused; a state from another issuer is
  refused before any call to an issuer; an expired state is refused and
  removed; the exchange presents the flow's OWN redirect URI; the
  verifier never reaches the logs; the limiter stays first; a disabled
  bound account is still refused; the binding by issuer and subject is
  untouched.
- **THE CAPS COUNT ACROSS REPLICAS**: the per-IP cap (eight live flows)
  and the global cap (4096) are counted on the table, inside the start's
  one write transaction — exact on SQLite; on Postgres a racing batch
  may overshoot by its own width, the limiter bounding the rate and the
  sweep the time (design §5).
- **THE SWEEP RIDES THE NEXT SIGN-IN START**: the start's write removes
  every expired row before it adds its own, in one transaction. No
  periodic job: the table never holds more than the caps allow at any
  moment, and a deployment that stops signing in keeps at most its last
  window's rows (design §5).
- **THE COST** (design §5): per start ONE write transaction (the sweep,
  two indexed counts, the insert); per callback one indexed read and one
  delete by primary key — beside the session, binding and audit writes
  the sign-in already makes through SQLite's single writer.
- **THE PERSISTED VALUES ARE DATA**: a `?next=` longer than 2048 bytes
  is dropped to the default like an attack value (the row's size bound)
  and re-run through `oidcNext` at the read; a redirect URI longer than
  2048 bytes refuses the start, no row (design §6.7, §6.8).
- **THE HOSTED MCP ENDPOINT IS A SIBLING** (ruled, design §11.2): its
  sessions stay in memory (`WithStateful(true)`); its own change is
  queued. After this change single sign-on needs no session affinity at
  two or more replicas while the hosted MCP endpoint still does (design
  §7).
- **THE DOCS**: `auth.md` gains "The sign-in state" under its single
  sign-on section; the Kubernetes page's replica bullet, its count and
  its scenario; `serverless.md`'s "Multi-instance correctness" gains the
  clause the docs micro returned to the queue, with the new truth. The
  code comments that cited the recorded decision are rewritten; the
  decision (`2026-11-05-add-mcp-oidc/design.md`, D4) is superseded and
  recorded (design §9).
- **THE DELTAS**: `auth-tenancy` ADDED (the store's law); `mcp` MODIFIED
  (the single sign-on requirement names where the state lives and that
  a replay is refused on any replica); `docs` MODIFIED (the Kubernetes
  requirement's bullet, count and scenario) and ADDED (the serverless
  page's clause). No `config`, `storage` or `server-ops` delta (design §6).

## What does NOT change

- **THE PROTOCOL**: authorization code + PKCE S256, public client, no
  client secret, no ID-token validation (D2 stands), userinfo over the
  validated discovery chain, the outbound redirect law, discovery
  poisoning refused.
- **THE COOKIE BINDING**: parameter == the httpOnly `tor_oidc_state`
  cookie == a live flow; the cookie's attributes and its ten-minute
  Max-Age; the deletion cookie at the finish.
- **THE TEN-MINUTE BUDGET** (`OIDCConfig.RequestTTL`, the test seam).
- **THE REFUSAL SHAPES AND REASONS**: `state`, `exchange`, `idp`,
  `no-account`, `email-unverified`; the audit rows (`user.login`,
  `user.login.failed` with the slug); the honest 503/502 at the start —
  a store failure adds a logged 500 at either seam and a too-long base a
  400 at the start (design §6.6, §6.7).
- **THE IDENTITY MAPPING**: the (issuer, sub) binding decides forever;
  the email bootstrap; just-in-time creation and the role map as the
  jit change left them; the required-claim gate; the disabled account
  refused before any session row.
- **THE LIMITER**: the login plane's per-IP cap, per replica, still the
  callback's first check.
- **THE BEARER LANE** (`oidc_rs.go`): untouched.
- **NO PIXEL**: the diff under `web/src` is empty (A18's proof); the
  change owes the code review alone.

## The acceptance (A4: behaviour, never mechanics; design §4)

| the ask, verbatim | carried by | pinned by |
|---|---|---|
| "the sign-in state in the database, so two or more replicas need no session affinity" | auth-tenancy: "The sign-in state lives in the database"; mcp: the store sentence; design §2, §3 | P1, P12, P13; M1, M13 |
| "the one-time use (a consumed state is refused: the pin)" | auth-tenancy: "A replayed state is refused" | P2, P14; M2 |
| "a state minted on one replica is honored on another (the pin: two stores over one database)" | auth-tenancy: "A sign-in started on one replica finishes on another" | P1, P13; M1 |
| "a state from another issuer is refused; an expired state is refused" | auth-tenancy: "A state from another issuer is refused", "An expired state is refused" | P5, P6; M5, M6 |
| "the PKCE verifier never leaves the store in logs" | auth-tenancy: "The verifier never reaches the logs" | P8; M8 |
| "the limiter first; a disabled bound account still refused; the binding by issuer and subject untouched" | auth-tenancy: "The standing refusals keep their order" | P15 (the standing pins untouched) |
| "the expiry and its sweep (who deletes expired rows: the callback's read, a periodic job in the ops registry, or both); the size bound" | auth-tenancy: "The sweep rides the next sign-in start"; design §5, §6 | P3, P10; M3, M10 |
| "one read and one delete per sign-in; the store's growth bounded by the sweep; SQLite's single writer" | design §5 | P3, P4 |
| "the migration (NEW, the next free number; `sqlc` regenerated; `SchemaMinor` bumped), the schema's snapshots" | design §6, §8 | P18; M18 |
| "session affinity no longer required for single sign-on; the hosted MCP's state: in scope or not" | docs: the Kubernetes bullet and count, the serverless clause (ruled: the hosted MCP a sibling); design §7, §9, §11.2 | the `docs` delta's scenarios (task 5.2, 5.3) |
| the master's ruling (round 1): "a reader of the raw column holds ciphertext; the seal opens only with the shared pepper" | auth-tenancy: "The verifier is sealed at rest", "A row from another pepper does not open"; design §2, §6.5, §11.1 | P19, P20; M19, M20 |

## Queued (returned to the master, not absorbed)

- THE HOSTED MCP ENDPOINT'S SESSIONS (`internal/mcp/hosted.go`,
  `WithStateful(true)`): out of memory — a sibling change (design §7).
- A TTL KEY (`auth.oidc_state_ttl`): ruled compiled for now; its shape is
  written in design §6.2 should the owner overrule.
- A REASON SLUG PER CAUSE at the callback (the jit change's queue): a
  store failure lands the honest 500 today (design §6).
- A BOOT-TIME SWEEP: the next sign-in start sweeps; a boot pass is not
  needed for the bound and is not added.

## The gates this spec owes (evidence under `/home/tobias/.tmp-ci/oidc-state-logs/`)

The rooted assembler `build-deltas.py --check --root` rc 0 (0 lost
words); `openspec validate add-oidc-state-store --strict`;
`bash scripts/check-vocabulary.sh` over the untracked files;
`./devtool typos` — recorded in `tasks.md` and the lane's report.
