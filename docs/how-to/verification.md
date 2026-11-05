# Verify like the battery does (journeys, catchup, tokens, build badge, parity pairs)

The layered verification battery (openspec change `add-test-strategy`)
exists because every targeted gate was green while real surfaces were
broken: a section nobody could navigate to, tabs that did not rebind
the tree, a missing design token, a stale embedded UI served as fresh.
This page is how to run each layer and what each one sees that the
others cannot.

## 1. Journey suite — user reachability (the hard gate)

```sh
just journey          # ~40s warm; rides the demo seed machinery
just journey-clean    # stop the scratch server + wipe .journey/ state
```

What it does:

- builds the server with the **embedded dist**, starts it on a SCRATCH
  port (`8891`, `JOURNEY_PORT` to override) with a scratch SQLite DB
  under `.journey/` — never the demo's `8670`, never `.demo/`;
- seeds through the public API: the demo product data
  (`web/scripts/demo-seed.sh`, idempotent) plus the journey extras
  (`web/tests/journey/seed-journey.sh` — an ECharts attachment with
  grouping labels, and a dedicated hide/unhide target);
- runs the Playwright journeys in `web/tests/journey/*.e2e.ts` —
  navigation reachability of every section, run-open landing directly
  on the two-panel report, grouping tabs rebinding the tree,
  create-from-template dashboards with non-zero KPIs, the ECharts
  attachment rendering, hide-via-3-dot with confirmation, the history
  link opening the exact same test in the other run;
- asserts **zero failed fetches** (no HTTP ≥ 400) on every page — the
  one assertion that catches pages rendering from cache while their API
  calls die. The only allowlisted probe is
  `GET /api/v1/auth/sessions → 503 login-unavailable` (the login door's
  designed "login is off" answer in auth=none mode).

First run on a machine: `cd web && pnpm exec playwright install
chromium` once (the browsers live in `~/.cache/ms-playwright`).

The scratch server runs with `TESTORAMA_RATE_READ=6000` and
`TESTORAMA_IP_RATE_PER_MIN=-1` (pre-auth per-IP cap off): a single
loopback gate client is exactly the "busy local client" that knob
exists for. Production defaults are untouched.

## 2. Catchup battery — commits verify clean HEAD

```sh
just check committed-full
```

The orchestrator's standing commit gate: `git archive HEAD` into a
temp dir, then build + vet + lint + the full race suite + the web
gates (type-check, vitest, eslint) + the token lint — **on the archived
tree, never the working tree** (lanes share it) and never
targeted-only. Docs builds stay in `just check full`'s tier (a cold
archive resolves the docs toolchain from the network).

## 3. Token lint — design tokens resolve

```sh
just check web      # runs it as part of the web gates
bash scripts/token-lint.sh   # or directly
```

Every `var(--tor-*)` referenced in `web/` (in styles, and as quoted
names in TS) must be defined in `web/src/styles/tokens.css` or
`brand.css` — the only two files allowed to define tokens. A missing
token is invisible to unit tests (jsdom does not resolve custom
properties) and silently degrades the UI; here it is a hard failure
with the referencing file listed.

## 4. Build badge — stale serving at a glance

`just web build` stamps the dist with the git short SHA + UTC time
(`scripts/gen-web-buildinfo.sh` → `web/src/generated/buildInfo.ts`).
The sidenav footer and Settings → About show it. A browser displaying
an old stamp is serving an old embedded bundle — check the binary, not
the worktree. (After web changes, `just demo rebuild`, not
`just demo restart`.)

## 5. Parity screenshot pairs — the board-keeper chore

```sh
just parity-capture
```

Captures OUR report and the vendored AWESOME report on the same seeded
run, per canonical view, light + dark, into `.parity/pairs/<stamp>/`.
Run it after demo rebuilds and diff the pairs (vision critic round)
when reviewing hierarchy/tree/tab/icon changes — see the
`allure-parity` skill. It is a chore, not a gate: the pairs are review
evidence.
