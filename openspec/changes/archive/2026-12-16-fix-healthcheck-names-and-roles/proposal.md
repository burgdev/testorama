<change type="fix" scope="healthcheck, cli, docs, ci-release">The container health check of the two server images (the `healthcheck` subcommand, PR #17) has four defects and one misdescribing message, found by the A19 confirmation of the second train of Dec 16; one probe, one package, so they are cured in one change: (L1) a certificate whose only DNS name is a wildcard reads `(unhealthy)` for ever, although it verifies; (D2) a common name is no verification name in this Go — the planned common-name step is dropped and the comment that claimed the opposite is corrected; (R3) the full image in the worker-only role (`TESTORAMA_ROLES=worker`), which binds no HTTP listener, reads `(unhealthy)` for ever; (D1) a `[::]` bind in a container without IPv6 reads `(unhealthy)` while the server serves; and an address that is not a TCP host and port is refused as a "kernel-picked port". Four sentences join the `ci-release :: Container image` letter, one law each; no pixel moves.</change>

## Why

### The findings, and their evidence (measured on `main` `f1059352` before any edit; the logs under `/home/tobias/.tmp-ci/hc-names-spec-logs/`)

| Item | Found by | What the code does today | Measured here | The cure |
| --- | --- | --- | --- | --- |
| L1 | the Opus confirmation (`_work/briefs/train-confirmation-1216b-opus.md`, residual 1) | `certificateName` skips every DNS name carrying `*` and falls to the common name | a wildcard-only certificate (CN `wild-only`): `certificate is valid for *.internal, not wild-only` — exit 1 through the arm (`11-`, `14-`) | the wildcard is the third name, after the exact ones (`design.md` §2) |
| D2 | the Sonnet half (`_work/briefs/train-confirmation-1216b-sonnet.md`, D2) | the comment calls the common name "the fallback Go's verifier grants only to a certificate without SANs" | a common-name-only certificate fails the dial: `x509: certificate relies on legacy Common Name field, use SANs instead` (`11-`) | no common-name step; the refusal names the cause (§2) |
| R3 | the Opus confirmation (residual 3) | `full.Healthcheck` dials whatever `cfg.Roles` says | `TESTORAMA_ROLES=worker`: a live listener is dialled, a dead port reads `connection refused`, an unset address reads the kernel-picked refusal (`14-`) | the arm exits 0 with one line when `config.ServesHTTP` is false (§3) |
| D1 | the Sonnet half (D1) | `Target.URL()` dials `::1` for a `::` wildcard | in the image with IPv6 disabled and `TESTORAMA_ADDR=[::]:8080`: the server answers on `127.0.0.1:8080`, every probe reads `dial tcp [::1]:8080: connect: cannot assign requested address` (`23-`) | the other family's loopback is asked when the first reaches no listener (§4) |
| the nit | the Sonnet half (D2b); the Opus confirmation (residual 8) | one message — "a kernel-picked port" — for a named port, an out-of-range port and a URL | `unix:///tmp/x`, `:http`, `0.0.0.0:65536` all read "a kernel-picked port cannot be probed" (`12-`) | three causes, three messages (§5) |

The owner's standing word, carried verbatim: **"Fix the open issues first .."**
Its reading here: the open issues are the two residual risks the Opus
confirmation ranked first and third and the two the Sonnet half found by
reading what mutation cannot show; none is left for a later change, and
all four are one class — the one probe the server images carry — so they
batch into one change with one lane (A16).

### The asks, verbatim (the master's two briefs; spec content)

The first brief: "THE CURE: try names in this order: a normal DNS name,
an IP address, a wildcard name, then the CN only when the certificate
has no other names." — its fourth step is SUPERSEDED by the second brief
(D2, below); the first three stand. "the arm SHALL exit 0 with one line
naming that there is no listener to probe in this role (read `config`'s
role model for the predicate: name the symbol), or, if the law's reading
is that an image check cannot know the server's role, a docs line
telling operators to override `healthcheck` for that role: rule which in
the design, with the reason." "the server images' check sentence gains
the name order and the no-listener role: one law per sentence".

The second brief: "THE CURE: for a `::` wildcard the probe tries `::1`
first, then `127.0.0.1` (a plain `0.0.0.0` wildcard dials `127.0.0.1` as
today); one law in the delta ("a wildcard bind is probed on its loopback
of the same family, then the other"), a unit pin for each, the mutant
named (the second family never tried)." "state the law truly: the name
is chosen among the SANs (a normal DNS name, an IP, a wildcard); a
certificate naming none is refused with the cause named (the x509
error), and the design says why no CN step exists (cite Go's change);
the comment on `certificateName` is a fold of this change's
implementation." "a `unix://` address gets the "kernel-picked port"
message, which does not describe it: name the address's shape in that
refusal (a fold for the implementation if the spec's letter covers it)."

## L1 — the wildcard skip turns a verifiable certificate into a failure

Over TLS `tlsClientConfig` builds the probe's trust from the configured
file (`server.tls.cert_file`): every certificate in it is a root, so the
leaf is its own root, and the name the listener is verified under comes
from the leaf through `certificateName`: the first DNS name without a
`*`, else the first IP address, else the common name. Go's verifier
(`VerifyHostname`) then compares that name with the certificate's DNS
names. A wildcard-only certificate therefore falls to its common name,
which is not among the DNS names: the handshake fails.

Measured on `main` (`11-scratch-tip-probe.log`; the same shapes the
round-4 reviewer measured):

| the certificate | `certificateName` | `Check` |
| --- | --- | --- |
| `*.internal`, CN `wild-only` | `wild-only` | FAILS: `x509: certificate is valid for *.internal, not wild-only` |
| `*.internal`, CN `*.internal` | `*.internal` | passes (the common name happens to equal the wildcard) |
| `*.internal`, `host.internal`, CN `a-cn` | `host.internal` | passes |
| `127.0.0.1`, CN `a-cn` | `127.0.0.1` | passes |
| CN `testorama.local`, no SAN | `testorama.local` | FAILS: `x509: certificate relies on legacy Common Name field, use SANs instead` |

The fact the cure rests on, measured with a bare TLS client against the
same stubs (`TestScratchWildcardServerName`, `11-`): with `ServerName`
set to the wildcard itself the wildcard-only certificate verifies
(`err = <nil>`), a certificate naming only `host.internal` — a name the
wildcard covers — is REFUSED (`x509: certificate is valid for host.internal, not *.internal`),
and the verifier's source says why: a name carrying `*` is not a valid
hostname input, and for those `VerifyHostname` grants every DNS name in
the certificate an exact match (`matchExactly`: "always allow perfect
matches"). The wildcard is a verification name; the skip alone made it
fail.

Who is hit: built-in TLS with a wildcard-only certificate — the common
shape from an internal CA, `*.corp.example` — under the image's
`HEALTHCHECK`: the container reads `(unhealthy)` for ever, a Compose
dependent on `service_healthy` — the ui-proxy example's UI — never
starts, and Swarm replaces the task in a loop. Before PR #17 these
deployments carried no check.

## D2 — a common name is no verification name in this Go

The package's comment says the common name is "the fallback Go's
verifier grants only to a certificate without SANs", and the unit table
pins `certificateName` returning it for a SAN-less certificate. The
verifier grants nothing of the kind (`$GOROOT/src/crypto/x509/verify.go`,
Go 1.27.5): `VerifyHostname` reads `DNSNames` and `IPAddresses` alone;
the common name survives in the verifier in exactly one place, the text
of an error — `x509: certificate relies on legacy Common Name field, use
SANs instead` — which the table above shows at the dial. The change is
Go's: Go 1.15 stopped falling back to the common name when the SAN is
absent (`GODEBUG=x509ignoreCN=0` kept the old behaviour), and Go 1.17
removed the switch (golang/go commit `02ce411`, "crypto/x509: remove
GODEBUG=x509ignoreCN=0 flag", fixing #24151).

So the first brief's fourth step — "the CN only when the certificate has
no other names" — is a name that never verifies: a common-name-only
certificate fails on `main` and would fail after it. The law is stated
truly: the name is chosen among the DNS names and the IP addresses; a
certificate naming none is refused before the dial, the cause named
(`design.md` §2).

A docs consequence, measured: the self-hosting lab recipe for a
self-signed pair (`docs-site/docs/self-hosting/reverse-proxy.md`,
"Serving TLS directly") is `openssl req -x509 … -subj
"/CN=testorama.local"` — on OpenSSL 3.0.2 it makes a certificate with NO
SAN extension, the very shape the check refuses (and no current browser
accepts); its curve name, `P256`, is one OpenSSL rejects ("invalid
curve"; `prime256v1` and `P-256` work). The recipe gains a
`subjectAltName` and a curve name OpenSSL knows.

## R3 — the worker-only role has no listener to probe

`serve` in the worker-only role (`config.ServesHTTP(eff.Roles)` false)
logs "worker-only role: HTTP listener disabled", binds nothing and blocks
on its context. The arm `full.Healthcheck` resolves the same
configuration (`config.FromEnv()`) and dials regardless of the role.
Measured through the real binary (`14-scratch-tip-e2e.log`):

| the container | the arm on `main` |
| --- | --- |
| `TESTORAMA_ROLES=worker`, a listener alive at the address | dials it: `healthcheck ok — GET http://127.0.0.1:…/healthz 200` |
| `TESTORAMA_ROLES=worker`, `TESTORAMA_ADDR=0.0.0.0:8080`, nothing bound (the real worker container) | exit 1, `connection refused` — `(unhealthy)` for ever |
| the role, `TESTORAMA_ADDR` unset | exit 1, the kernel-picked refusal |
| the role, an unreadable TLS pair | exit 1, the file named (the certificate is read) |
| `server.roles = "worker"` in `testorama.toml`, a dead port | exit 1, `connection refused` (the file's role is read) |
| the file's `worker`, `TESTORAMA_ROLES=api` in the env | dials (the env wins, as for `serve`) |
| `serve --config <pinned>` with `server.roles = "worker"` outside discovery; the bare arm | the server resolves `roles: worker`, the arm `roles: all` — the pin is process-local, the image's `HEALTHCHECK` repeats nothing (the round-1 review's `30-config-pin-role.log`) |

Who is hit: a full-image container with `TESTORAMA_ROLES=worker` — a
knob documented only in the demo's `testorama.toml` — reads `(unhealthy)`
for ever; Swarm replaces the worker in a loop; a Compose dependent on
`service_healthy` never starts. The ruling is the cure, not the docs
line: the arm reads the role through the layers the server reads, for
every documented spelling; the one it cannot see — a file pinned by
`--config` — is the operator's to repeat, and the docs say so
(`design.md` §3).

## D1 — a `::` bind in a container without IPv6

`Target.URL()` maps a wildcard bind to ONE loopback "of its own family":
`::` and `[::]` to `::1`, `0.0.0.0` and an empty host to `127.0.0.1`.
Reproduced in the image the confirmation lane built from the tip
(`local/testorama:c1216b`; `23-d1-image-ipv6-disabled.log`): with
`--sysctl net.ipv6.conf.all.disable_ipv6=1` and `TESTORAMA_ADDR=[::]:8080`
the server serves — `healthcheck --addr 127.0.0.1:8080` answers 200 —
while the image's own probe reads, every time, `GET
http://[::1]:8080/healthz: … dial tcp [::1]:8080: connect: cannot assign
requested address`.

The mechanism, measured with a stdlib-only probe in fresh network
namespaces (`probe6.go`, `21-`, `22-`), correcting the record's wording
("Go falls back to an IPv4 bind"): a wildcard listen — `[::]:0`, `:0`
and `0.0.0.0:0` alike — is ONE dual-stack socket bound to `[::]` with or
without IPv6; without IPv6 it still accepts `127.0.0.1` (the IPv4-mapped
path) while a dial to `::1` cannot be sourced. The listener is never the
problem; the probe's single candidate is. With IPv6 on, both loopbacks
reach it and `:8080`, `localhost:8080` pass as well (the confirmation's
own runs).

## The nit — one message for three different mistakes

Measured on `main` (`12-scratch-url-shapes.log`): `:http`, `:`, `:0`,
`0.0.0.0:abc`, `0.0.0.0:-1`, `0.0.0.0:65536`, `[::1]:0`, `localhost:0`
and every `unix://…` value read "a kernel-picked port cannot be probed" —
true of the port `0` alone; `8080`, `::8080` and `tcp://0.0.0.0:8080`
read "invalid listen address" with the parser's reason. The refusal is
the operator's only clue when a serving container reads `(unhealthy)`;
a message that misdescribes the value sends them to the wrong knob.

## What changes

- **The name order (L1, D2)** — `certificateName`: the first DNS name
  that is not a wildcard, else the first IP address, else the first
  wildcard DNS name; a certificate naming none of these is refused before
  the dial, the refusal naming the file, the lack and — when a common name
  is there — that a common name does not verify in this Go. The comment
  that claimed Go's fallback is corrected; the unit row "no SANs: the
  common name" becomes a refusal.
- **The role with no listener (R3)** — `full.Healthcheck` reads the role
  through the layers `serve` reads; when `config.ServesHTTP(cfg.Roles)`
  is false the arm prints one line on stdout and exits 0 without a dial,
  after the flags and before any address or certificate refusal. The
  serverless flavor gets no role verdict; its arm changes through the
  shared helper like the fat binary's.
- **The wildcard probe (D1)** — `Target.URL()`'s one loopback becomes an
  ordered pair for the two wildcard shapes (own family first); `Check`
  asks the second only when the first reaches no listener; the pass line
  names the loopback that answered; a failure names the last one asked.
- **The refusals (the nit)** — `Target.URL()` refuses three causes with
  three messages: not a TCP host and port; a port that is not a number
  from 1 to 65535; the kernel-picked port (now the port `0` alone).
- **The letter** — `ci-release :: Container image` gains four sentences,
  one law each, after the server images' check sentence and after the TLS
  sentence (`design.md` §7).
- **The docs** — `docs-site/docs/self-hosting/monitoring.md` "Health
  checks": the role's line, the two loopbacks, the name order and the
  common name; `reverse-proxy.md`'s lab recipe: a `subjectAltName`, a
  curve name OpenSSL knows; `DEVELOPMENT.md`'s in-image-check bullet and
  the root help's `healthcheck` line: one clause each.

## What does NOT change

- The TLS law: the check verifies, never skips; the leaf as its own
  root; a listener under another certificate fails; a file that cannot be
  read fails before the dial.
- The cadence and the three `HEALTHCHECK` lines, the UI image's check;
  the serverless flavor's own code (`cmd/testorama-srv`, its env-only
  resolver).
- `openspec/specs/ci-release/spec.md`: untouched here (the delta is the
  change's; the archive applies it).
- No pixel: zero edits under `web/src` (A18: the code review alone).

## Queued (returned to the master, not absorbed — A16)

- **The Opus confirmation's residual 2** — an expired certificate, or
  one rotated on disk without a restart, reads `(unhealthy)`; the
  Kubernetes probe needs `scheme: HTTPS` — is the same docs paragraph.
  Two sentences, ready to fold here if the master wills; not absorbed:
  they are not in the briefs.
- **A self-hosting page for the roles knob** (`server.roles` /
  `TESTORAMA_ROLES`): documented only in the demo's `testorama.toml`.
- **The worker's own liveness** (a pulse from the job registry the arm
  could read): a new surface; the worker's liveness stays the runtime's
  restart on a dead process, as before PR #17.
- **An env spelling for the pinned config file** (`TESTORAMA_CONFIG_FILE`):
  today the file is pinned by the `--config FILE` flag alone, which the
  image's `HEALTHCHECK` cannot repeat; an env spelling would carry the
  server's file to the check by itself. A knob of the config package
  (schema, export, docs), not of the probe: its own change; until then
  the docs line is the duty (`design.md` §3).

## The gates this spec owes (evidence under `/home/tobias/.tmp-ci/hc-names-spec-logs/`)

The rooted assembler `build-deltas.py --check --root` rc 0, 0 lost
words; `openspec validate fix-healthcheck-names-and-roles --strict`;
`bash scripts/check-vocabulary.sh`; `./devtool typos` — recorded in
`tasks.md`.
