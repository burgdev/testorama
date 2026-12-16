# Design: fix-image-hardening-2026-12-16

The fix round's decisions — the owner's four rulings of Dec 16 as
built. The problem and the evidence are the proposal's; this file is the
shape of the solution and the reasons it has this shape.

## D1. The server bases: one line, pinned by digest, in both files

`Dockerfile` and `Dockerfile.srv` take the same `FROM
gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87…`. One line
in both files because the two images are the same static binary family
on the same base: a divergence would be an accident nobody wants (the
first round's `DEVELOPMENT.md` wording, kept). By digest because a tag
is a promise a registry can re-point; the digest is the content. The
tag stays in the reference so `imagetools inspect` and Dependabot's
docker ecosystem (`directory: "/"`) can resolve and bump it weekly.

What the move costs: nothing the binary uses — it is CGO-free and static;
the image's six packages (`ca-certificates`, `tzdata`, `netbase`,
`media-types`, `base-files`, `tzdata-legacy`) exist for anyone who execs
into it with their own tooling. What it buys: 0 OS advisories on both
arches (the debian12 line is frozen with four).

## D2. The UI base: the numbered 1.30 line, pinned by digest

`nginxinc/nginx-unprivileged:1.30-alpine@sha256:f5116ed4…`, in both the
`nginx-check` stage and the final stage — the ship-check must parse with
the nginx the image ships. The numbered minor tag rather than
`stable-alpine`: "stable" is a word that moves from line to line (1.30
today, 1.32 later), and the base of a hardened image must not change
major behaviour under an unchanged spelling; the exact-patch tag
(`1.30.6-alpine`) is not taken because the minor tag plus the digest
already pins the content while keeping the procedure one lookup.
Never `latest`.

The base's 120 OS advisories are recorded, not hidden: they are the
Alpine 3.24 repository's, on packages the image does not run as the
server (nginx 16; curl/libcurl 48 — present in the base, unused by the
image, which has no `RUN` stage to remove them under the ci-release
letter). The remedy is the re-pin procedure, not an in-place upgrade.

## D3. The HEALTHCHECK cadence

`--interval=30s --timeout=5s --start-period=10s --start-interval=1s --retries=3`,
identical in the three Dockerfiles so one paragraph of documentation
covers them and nobody tunes one image against another.

| Knob | Value | Why |
| --- | --- | --- |
| `interval` | 30s | a liveness cadence; `/healthz` consults nothing, so the probe is cheap, and 30 s keeps the runtime's probe log quiet |
| `timeout` | 5s | above the check's own 3 s budget, so the check exits with its own line (kept in `docker inspect`) before the runtime kills it and logs a bare failure |
| `start-period` | 10s | the servers bind in under two seconds (measured 1.3 s and 2.4 s to healthy); 10 s is five times that, and failures inside it do not count |
| `start-interval` | 1s | without it the first probe lands at `interval` (30 s): `docker ps` would read `(health: starting)` for half a minute and a compose `service_healthy` dependency would wait as long |
| `retries` | 3 | three consecutive failures past the start period before `(unhealthy)` — measured 68 s after start against a dead port (the two mutants below); a liveness verdict must not flip on one refused dial |

`--start-interval` is an Engine 25+ field; older daemons drop it from
the JSON config and keep the rest.

## D4. The `healthcheck` subcommand

**Why a subcommand and not a shipped client**: the server images are
distroless `static` — no shell, no package manager, no curl; adding one
is an `apk`/`apt` surface on a hardened image and a `RUN` the ci-release
letter forbids. The binary is already there and already speaks HTTP.

**One helper, two binaries** (`internal/healthcheck`, stdlib plus
`internal/commands`' flag usage, so the serverless closure guard stays
green): `Command(ctx, prog, args, Target, stdout, stderr)` returns nil on
a 200 (exit 0), an error on any other outcome of the probe (exit 1), a
`commands.UsageError` on a flag problem (exit 2). The dial is one GET and
the first answer is its verdict — a redirect is not followed (the client
refuses with `http.ErrUseLastResponse`; a 3xx carrying a `Location` reads
as that 3xx, after exactly one request). The two mains differ only in how
they resolve the listen address, because their `serve`s already do:

- the fat binary: `config.FromEnv()` — `testorama.toml`, then
  `TESTORAMA_ADDR`, then the config default; the listener's TLS posture
  rides along through the ONE resolution `serve` uses (`tlsListenerOn`:
  `server.tls.cert_file` and `key_file` both set), and over TLS the check
  VERIFIES the listener against the server's own configured certificate —
  the leaf as its own root, the verification name taken from the
  certificate (its first DNS SAN a client may verify by, else its first
  IP SAN, else its common name) — and never skips verification (the
  semgrep law `go-insecure-skip-verify`: no exemption in production
  code). A listener presenting another certificate fails the handshake
  at the x509 check, the name before the trust (a certificate under
  another name: "certificate is valid for"; a stranger under the
  configured name: `x509: certificate signed by unknown authority`);
  a certificate file
  that cannot be read, carries no certificate or names nothing usable
  fails the check before the dial, with the cause named;
- the serverless flavor: env-only, and the platform's `PORT` — serve's
  address law, now in one function (`resolveListen`) both arms call.

**The address law**: a wildcard bind is dialed through the loopback of
its own family (`0.0.0.0` → `127.0.0.1`, `::` → `::1`) since the probe
runs in the server's own network namespace; the config default
(`127.0.0.1:0`, a kernel-picked port) is refused with the knob named — a
probe cannot guess a random port, and a silent 0 would be a lie.

**Liveness only**: `/readyz` is never the image's check; a server that
is up but not ready (a fresh database before its `jobs` pass, in the
serverless flavor) must stay running.

**No capture**: the fat arm exits without reporting to the error plane —
a failing probe every 30 s during an outage would be an event flood, and
a verdict is not a crash. Pinned at the binary level.

## D5. The UI's `/healthz`

An exact-match location in both variants, returning 200 with the body
`ok` and `Cache-Control: no-store`. Not proxied to the server in the
proxy variant: the UI container's health is its own; the server's
readiness is the server's `/readyz`. The probe greps for exactly `ok`
because the SPA fallback answers 200 for any unknown path — without the
body check, a removed location would still read healthy.

## D6. Compose

`depends_on: condition: service_healthy` where a service needs the
server up: the UI proxy (its upstream) and the split example's API edge.
The split example's static UI keeps a start-order dependency: a static
host needs no server, and making it wait would couple it to a server it
never calls.

## D7. Docs

One "Health checks" section in the self-hosting monitoring page (the
built-in checks: what each dials, interval, start period; the platform
probes: liveness `/healthz`, readiness `/readyz`; the fresh-database
`/readyz` 503 until the first `jobs` pass), one sentence in the
serverless page, and `DEVELOPMENT.md`'s `BUILD:docker` bullets: the two
bases with their digests, the re-pin procedure with the digest rule for
each, and the health checks' numbers and reasons.

## D8. Not in this change

Ruling 4 (the vendored Allure Report) is its own change. The nightly
workflow still scans `Dockerfile` alone (queue: scan all three).
Dependabot still watches `/` alone (queue: a `docker/` entry). The main
specs `server-ops :: UI container image` and `Health endpoints` are
added to, not contradicted; their letters are untouched.
