# Design: fix-healthcheck-names-and-roles

The findings and their measurements are the proposal's; this file is
the shape of the cure and the reasons for it. Code is cited by symbol.

## 1. The laws, as the letter now reads them

`ci-release :: Container image` gains four sentences, one law each:

1. **The role with no listener (R3):** "The one exception is a role that
   binds no HTTP listener (`TESTORAMA_ROLES=worker`): the check SHALL
   dial nothing, exit 0 and print one line naming that the role has no
   listener to probe (a usage error still exits 2)."
2. **The wildcard probe (D1):** "A wildcard listen address (`0.0.0.0`,
   `::`, an empty host) SHALL be probed on the loopback of its own
   family first and, when that probe yields no HTTP answer, on the
   loopback of the other family."
3. **The refusals (the nit):** "An address the check cannot dial — not a
   TCP host and port, the config default's kernel-picked port (`0`), or
   any other port that is not a number from 1 to 65535 — SHALL be
   refused before any dial, the refusal naming which it is."
4. **The name order (L1, D2):** "The name the listener is verified under
   SHALL be taken from that certificate's DNS names and IP addresses
   alone, in this order: its first DNS name that is not a wildcard, its
   first IP address, its first wildcard DNS name; a certificate naming
   none of these SHALL be refused before the dial, the refusal naming
   the file, the lack and — when a common name is there — that a common
   name is no verification name."

The first three follow the server images' check sentence; the fourth
follows the TLS sentence, naming what it verifies under.

## 2. The name order — and why each step (L1, D2)

`certificateName(cert)` returns the first name found of:

1. **A DNS name that is not a wildcard.** Why first: the name every TLS
   stack verifies by plain equality, the issuer's chosen name to serve
   under, the name a client dials; the configured certificate always
   carries it.
2. **An IP address.** Why second: when no DNS name is there, the one
   exact name left; Go matches an IP `ServerName` against the
   certificate's IP addresses alone (`VerifyHostname`), as every stack does.
3. **A wildcard DNS name.** Why it verifies: Go's `VerifyHostname`
   grants every DNS name in the certificate an exact match when the name
   asked for is not a valid hostname input ("always allow perfect
   matches", `matchExactly`) — and a `*` makes the asked-for name one.
   So `ServerName = *.internal` verifies a certificate carrying the DNS
   name `*.internal` and refuses a certificate carrying only a name the
   wildcard covers (measured: `x509: certificate is valid for
   host.internal, not *.internal`). The wildcard is a verification name
   exactly as the normal one is, not a relaxation. Why last: the exact
   names are verified by every stack without Go's leniency, and a
   certificate carrying one is meant to be served under it. "A wildcard"
   keeps `main`'s predicate — a DNS name containing `*` — a reordering,
   not a redefinition.
4. **No common-name step.** Why none exists: Go's verifier reads the DNS
   names and the IP addresses alone; the common name survives in it only
   as the text of an error. Go 1.15 stopped falling back to the common
   name when the SAN is absent (`GODEBUG=x509ignoreCN=0` kept the old
   behaviour for one release); Go 1.17 removed the switch (golang/go
   commit `02ce411`, "crypto/x509: remove GODEBUG=x509ignoreCN=0 flag",
   fixing #24151). Measured on `main`: a certificate naming only its
   common name fails the dial, `x509: certificate relies on legacy
   Common Name field, use SANs instead`. A fourth step would be a name
   that never verifies — the first brief's order is corrected by its
   second.

**The refusal a nameless certificate meets.** A certificate carrying no
DNS name and no IP address is refused BEFORE the dial — the refusal the
nameless certificate meets today (`names nothing to verify the listener
under`, the file named) — and the line names the cause: the lack (no DNS
name, no IP address) and, when the certificate carries a common name,
that a common name is not a verification name in this Go, with the remedy
(a `subjectAltName`). The reading of the brief's "(the x509 error)": the
cause named is the x509 rule; the alternative — dialling with the common
name so Go's own line surfaces — is `main`'s behaviour and is not taken
(a dead name kept for a message's sake, no file named, a handshake spent).

**The fold.** `certificateName`'s comment and error text are corrected
in this change's implementation (tasks 1.2, 1.3); the package doc's "the
name taken from the certificate itself" stays true.

## 3. The role with no listener (R3)

**The predicate** is `config.ServesHTTP(role)`: true for the empty role,
`all` and `api`, false for `worker` — the call `Serve` makes before it
logs "worker-only role: HTTP listener disabled" and blocks on its
context. One role model, two readers.

**The layers.** `full.Healthcheck` already resolves the configuration
with `config.FromEnv()`: `server.roles` from the discovered
`testorama.toml`, then `TESTORAMA_ROLES`; no other layer carries the
role (`applyDir` and `dbOverrideRegistry` touch none of it), and the
env is the container's for the server and the HEALTHCHECK exec alike.
`serve` takes no `--roles` flag. Two spellings still part the two
views, and neither is a role flag: a file pinned by the persistent
`--config FILE`, which the image's `HEALTHCHECK` does not repeat
(measured through the real binary: the server's `--config <pinned>`
resolves `roles: worker`, the bare arm `roles: all`; the arm repeating
the flag reads the pinned file); and the discovered file itself,
boot-time for the server and re-read by every probe — a `server.roles`
edited after boot moves the arm's view alone. The cure holds for the
documented layers; a deployment that pins its file repeats the flag on
its own `HEALTHCHECK`, as it repeats `serve --addr`, and the role is
changed with a restart (tasks 5.1; P9).

**Two decisions on that paragraph.** (1) The image's own line cannot
carry the flag: `HEALTHCHECK … CMD ["/usr/local/bin/testorama",
"healthcheck"]` is baked at build, `--config FILE` is the operator's at
run, no env spelling of the file exists (`cfgfile`'s one pin is the
flag, process-local), and the shell-less exec form expands nothing — an
image cannot know a file it was never told. (2) The docs line is the
whole duty here: the documented shapes — env-only, the discovered file
(the working directory, the XDG dir, `/etc`), the env — are the
container's for PID 1 and the check alike; the pin is the one exception,
documented with `serve --addr`. The stronger rule — an env spelling for
the pinned file, which the container's env would carry to the check by
itself — is a knob of the config package, not of the probe: queued.

**The ruling: the cure, not the docs line.** (1) The arm reads the role
through the server's own layers for every documented spelling (above),
so the brief's condition for a docs line — "an image check cannot know
the server's role" — holds for the pin alone, which the docs cover.
(2) Before PR #17 a worker container carried no check and was never
marked unhealthy; exit 0 restores that state and tells the truth in the
probe's line, which `docker inspect` keeps — a docs line alone leaves
every worker deployment `(unhealthy)` until each operator finds it, and
Swarm replaces the worker in a loop meanwhile. (3) A stronger probe of
the worker — a pulse from the job registry — would be a new surface, not
this change's (queued).

**The order of the verdicts** (one law): the flags first — a usage error
still exits 2, help still prints its page — then the role — the line,
exit 0 — then the address (§5), then the certificate file (the TLS
refusals), then the dial. A role that binds nothing has no port to refuse
and no certificate to read: on `main` it meets the kernel-picked refusal
when `TESTORAMA_ADDR` is unset and the file's read failure when TLS is
configured.

**The line.** One line on stdout, nothing on stderr, exit 0. The
spelling is the implementer's; three parts are law: the pass line's
prefix (`<prog>: healthcheck ok — `), the words "no listener to probe in
this role", and the role's knob and value as `serve`'s own log line names
it. One spelling that satisfies them:

```
testorama: healthcheck ok — no listener to probe in this role (TESTORAMA_ROLES=worker)
```

**The shape** is the implementer's — one way: a `Target` field the fat arm
sets from `!config.ServesHTTP(cfg.Roles)` (a fact about the listener, not
the config package; the serverless closure stays as it is), answered by
`healthcheck.Command` after its flag parse.

**The serverless flavor** gets no role verdict: `serve` refuses
`TESTORAMA_ROLES=worker` at boot (the flavor has no worker lane), so its
container never runs a check in that role; its arm changes through the
shared helper in every other respect (§8). Kubernetes ignores
`HEALTHCHECK`; a worker pod has no HTTP liveness probe to set.

## 4. The wildcard probe (D1)

**The mechanism** (measured in fresh network namespaces; `21-`, `22-`):
a wildcard listen — `[::]:0`, `:0` and `0.0.0.0:0` alike — is one
dual-stack socket bound to `[::]`; without IPv6 it still accepts
`127.0.0.1` (the mapped path) while a dial to `::1` cannot be sourced
(`cannot assign requested address`). The listener is never the problem;
the probe's single candidate is.

**The candidates.** `Target.URL()`'s one loopback becomes an ordered pair
for the two wildcard shapes; every other address is one candidate, as
today:

| the configured address | asked first | asked second |
| --- | --- | --- |
| `0.0.0.0:<port>`, `:<port>` | `127.0.0.1:<port>` | `[::1]:<port>` |
| `[::]:<port>` (the host `::`) | `[::1]:<port>` | `127.0.0.1:<port>` |
| an explicit address, a name (`localhost:<port>`) | itself | — |

The empty host keeps its reading of today: the IPv4 wildcard's shape.

**The hand-over.** The second loopback is asked only when the first
yields NO HTTP answer — a refused dial, a dial that cannot be sourced, a
failed handshake, a connection closed before an answer. The first HTTP
answer, whatever its status, is the verdict, as the letter's law already
says: a 503 on the first loopback is not bypassed by a 200 on the second
(one server, one answer — a "try until one says 200" loop would hide a
real failure behind the other family's success). Over TLS both attempts
verify against the same file under the same name; each attempt is its
own URL, so the request's `Host` is the loopback actually dialled.

**The lines.** The pass line names the loopback that answered — `GET
http://127.0.0.1:8080/healthz 200` under a `[::]` bind: the operator
reads that the IPv6 loopback did not answer. When no loopback answers,
the failure names every candidate actually asked, the LAST one asked last
(the lane's decision, code-reviewed): the same-family failure in the one
real case is "cannot assign requested address", a fact of the container;
the other family's refusal names the listener's state; a listener reached
and refusing the handshake (TLS, another certificate) keeps its own line.

**The budget.** One `--timeout` covers both attempts (a loopback dial
answers or fails at once); the second loopback is asked only while
budget remains, so the line names the last candidate actually asked.

## 5. The refusals name their cause (the nit)

Three causes, three messages, each naming the knob (`TESTORAMA_ADDR`,
or `--addr`):

| the value | the cause named | on `main` |
| --- | --- | --- |
| no host-and-port at all (`8080`, `::8080`, `tcp://0.0.0.0:8080`) | not a TCP host and port, the parser's reason | the same (kept) |
| a port that is no number from 1 to 65535 (`unix:///run/x.sock`, `:http`, `:`, `0.0.0.0:abc`, `0.0.0.0:-1`, `0.0.0.0:65536`) | the port quoted, refused as no TCP port number | "a kernel-picked port cannot be probed" — wrong |
| the port `0` (`127.0.0.1:0`, `:0`, `[::1]:0`, `localhost:0`) | a kernel-picked port cannot be probed — the config default's shape | the same (kept, now for `0` alone) |

Why: the refusal is the operator's only clue when a serving container
reads `(unhealthy)`; a message that misdescribes the value sends them to
the wrong knob. The wording is the implementer's; the pins read the cause
words of the middle column.

## 6. What a test pins and which mutant reds (A4)

### 6.1 The name order — `TestCertificateName` (`internal/healthcheck`)

| # | the certificate (CN; DNS; IP) | `certificateName` answers |
| --- | --- | --- |
| N1 | `a-cn`; `first.internal`, `second.internal` | `first.internal` |
| N2 | `a-cn`; `*.internal`, `host.internal` | `host.internal` — a wildcard never outranks a DNS name |
| N3 | `a-cn`; `*.internal`; `127.0.0.1` | `127.0.0.1` — an IP address outranks a wildcard and the common name |
| N4 | `a-cn`; —; `127.0.0.1`, `::1` | `127.0.0.1` — never the common name |
| N5 | `wild-only`; `*.internal` | `*.internal` (on `main`: `wild-only`) |
| N6 | `a-cn`; `*.corp`, `*.internal` | `*.corp` — the first wildcard |
| N7 | `testorama.local`; none | REFUSED (on `main`: `testorama.local`) |
| N8 | nothing | REFUSED |

The dial, through `Check` (`TestCheckTLS…`):

- **P1 — a wildcard-only certificate verifies.** The file names only
  `*.internal` and its common name is `wild-only`; the stub presents it;
  `Check` is nil. ON THE TIP: `x509: certificate is valid for *.internal,
  not wild-only`. The common name MUST differ from the wildcard: a pair
  whose common name equals its wildcard passes on the tip by the exact
  match and pins nothing.
- **P2 — the wildcard still binds the handshake to the configured
  certificate** (a control): the same file, a stub presenting a
  certificate naming only `host.internal` — a name the wildcard covers —
  fails naming `x509:`.
- **P3 — the arm over TLS with a wildcard-only pair** (`cmd/testorama`,
  the real binary, the pair and the address on the env): exit 0, the
  pass line naming the https dial and `TLS, verified against <file>`.
  ON THE TIP: exit 1, `not wild-only`.
- **P4 — a certificate naming only a common name is refused before the
  dial**: the file is a common-name-only certificate, the address a dead
  one (`0.0.0.0:9`, the spelling of the existing refusal subtests); the
  failure names the file and "names nothing to verify the listener
  under". ON THE TIP (and under M6): the dial happens — `connection
  refused` at a dead address, `legacy Common Name field` before a live
  listener — naming neither the file nor the lack.

| mutant of the cured `certificateName` | reds |
| --- | --- |
| M1 the wildcard is never a name (the tip's skip) | N5, N6; P1, P3 (`not wild-only`) |
| M2 the common name before the wildcard (the tip's order, the wildcard appended last) | N5, N6; P1, P3 |
| M3 the wildcard before a DNS name | N2 |
| M4 the wildcard before an IP address | N3 |
| M5 the common name before an IP address | N4 |
| M6 the common name kept as a last step | N7; P4 (the dial's line instead of the refusal) |

The empty pool and the dropped `ServerName` red P1 as they red every TLS
pin: the wildcard is verified, not trusted.

### 6.2 The role with no listener — through the real binary (`cmd/testorama`)

- **P5 — the role reads healthy without a dial.** `TESTORAMA_ROLES=worker`
  and `TESTORAMA_ADDR` the wildcard form of a LIVE stub's port: exit 0;
  stdout exactly one line with the three parts of §3; no `GET ` in it;
  the stub saw no request; stderr empty. ON THE TIP: the arm dials (the
  GET line).
- **P6 — the same verdict for every address and certificate.** In the
  role: a dead port, the address unset, an unreadable TLS pair — each the
  same line, exit 0. ON THE TIP: `connection refused`, the kernel-picked
  refusal, the file named.
- **P7 — the flags still come first.** In the role: `--bogus` exits 2;
  `--help` prints the page.
- **P8 — the role read through the layers `serve` reads.** With
  `server.roles = "worker"` in a `testorama.toml` in the arm's working
  directory: the same line; with `TESTORAMA_ROLES=api` over it: the dial.
- **P9 — a file pinned by `--config` is the arm's when the arm repeats
  the flag.** `server.roles = "worker"` in a toml OUTSIDE discovery (not
  the cwd, not the XDG dir, not `/etc`), a live listener at the env's
  address: the arm as the image runs it prints the GET line (the role is
  `all` to it — the pinned file is the server's alone); the same toml
  through `--config FILE` on the arm prints the role's line. ON THE TIP:
  both dial.
- **The controls**: the existing `TestE2EHealthcheckArm` (the role unset
  — `all` — dials) and, in the new test, `TESTORAMA_ROLES=api` with a
  live listener: the GET line.

| mutant | reds |
| --- | --- |
| R-M1 the role verdict dropped (the arm dials as on `main`) | P5 (the GET line; the stub sees a request), P6, P8, P9 |
| R-M2 the verdict before the flags | P7 (`--bogus` exits 0) |
| R-M3 the verdict after the address or the certificate | P6 |
| R-M4 the wrong predicate (`config.RunsJobs`, or the call inverted) | the controls (the `all` role prints the line instead of dialling); P5, P8 |
| R-M5 the verdict spelled a failure (exit 1 with the line) | P5, P6 |

### 6.3 The wildcard probe — `Check` (`internal/healthcheck`)

- **V1 — an IPv6 wildcard reached only on IPv4.** `Addr` `[::]:<port>`;
  a stub listening on `127.0.0.1` only: nil, the reported dial
  `http://127.0.0.1:<port>/healthz`. ON THE TIP: the `[::1]` dial fails
  (`connection refused` on a host with IPv6; `cannot assign requested
  address` in a container without).
- **V2 — an IPv4 wildcard reached only on IPv6** (the law's other
  half). `Addr` `0.0.0.0:<port>`; a stub listening on `[::1]` only: nil,
  the reported dial `http://[::1]:<port>/healthz`. ON THE TIP: refused.
- **V3 — the same family is asked first.** A stub on both loopbacks
  records the first connection's remote address: `[::]` → `::1`,
  `0.0.0.0` → `127.0.0.1`; the reported dial names it.
- **V4 — the first answer is the verdict.** `Addr` `[::]:<port>`; a stub
  on `[::1]` answering 503 and one on `127.0.0.1` (the same port number)
  answering 200: `Check` fails naming 503, and the IPv4 stub saw no
  request.
- **V5 — no loopback answers: the line names the last one asked.**
  `Addr` `[::]:<port>` with the port closed on both families: the
  failure names `127.0.0.1:<port>` and the refusal.
- **V6 — an explicit address is asked once.** `Addr` `127.0.0.1:<port>`
  with the port closed: the failure names `127.0.0.1` (no `[::1]` is
  asked); the empty host behaves as `0.0.0.0` (the existing
  `TestTargetURL` row stays true for the first candidate).
- **V7 — the arm through the real binary.** `TESTORAMA_ADDR=[::]:<port>`
  with an IPv4-only live stub: exit 0, the line names
  `http://127.0.0.1:<port>/healthz`. ON THE TIP: exit 1.

| mutant | reds |
| --- | --- |
| V-M1 the other family never tried (the tip's single candidate) | V1, V2, V7 |
| V-M2 the other family asked first | V3 |
| V-M3 the second asked until one says 200 | V4 (reads 200) |
| V-M4 the first failure reported when none answers | V5 |
| V-M5 both candidates for an explicit address | V6 |
| V-M6 the line always names the first candidate | V1, V2 (the reported dial) |

### 6.4 The refusals — `TestTargetURL`

- **F1** `8080` → refused as not a TCP host and port (kept).
- **F2** `unix:///run/testorama.sock`, `:http`, `0.0.0.0:abc` → refused
  naming the port and that it is no TCP port number — never the
  kernel-picked words. ON THE TIP: "a kernel-picked port".
- **F3** `0.0.0.0:-1`, `0.0.0.0:65536` → the same port refusal.
- **F4** `127.0.0.1:0`, `:0`, `[::1]:0`, `localhost:0` → the
  kernel-picked refusal with `TESTORAMA_ADDR` named (kept).
- **The mutant**: the three causes collapsed back into one message (the
  tip's) — F2, F3 red.

### 6.5 The proofs in the images (the server image rebuilt from the tip)

- **The worker-role container reads `(healthy)`**: `TESTORAMA_ROLES=worker`
  on the image's own env; the health log carries the role's line.
- **The `[::]` container without IPv6 reads `(healthy)`**: the run of
  `23-d1-image-ipv6-disabled.log` on the cured image; the health log
  names the IPv4 loopback.
- **The wildcard-only pair over TLS reads `(healthy)`** (the pair's
  common name differing from its wildcard, mounted read-only).

## 7. The spec letter's change

Four sentences, quoted in §1, inserted by the rooted assembler
(`build-deltas.py`, re-rooted at `f1059352` — the letter after PR #17's
archive, 801 words): the first three after the server images' check
sentence, the fourth after the TLS sentence; pure additions (995 words;
0 replaced, 0 lost). The root spec is untouched; the archive applies
the delta at the landing. **No scenario is added**: the four qualify the
one check the scenario "Every image reports its health" already drives,
their acceptance is the pins of §6, and that scenario's WHEN ("a
container … starts with its listener configured") does not cover a
worker-role container, so its "a dead port … turns its container
`(unhealthy)`" does not contradict the exception, which names itself as
the one.

## 8. The zone, A18, what stays

The zone: `internal/healthcheck/{healthcheck.go,healthcheck_test.go}`,
`internal/commands/full/healthcheck.go` (and its unit pin, if placed
there), the healthcheck test files of `cmd/testorama` (and a new one for
the role and the wildcard pair), the root help's `healthcheck` line in
`cmd/testorama/main.go`, `docs-site/docs/self-hosting/{monitoring,reverse-proxy}.md`,
`DEVELOPMENT.md`'s in-image-check bullet, and the change folder. Zero
`web/src` (A18: the code review alone — an empty `git diff --stat --
web/src` is the proof). Zero migration. The serverless flavor's own
code is untouched (`cmd/testorama-srv`, its env-only resolver); its arm
changes through the shared helper like the fat binary's, and its e2e
cell stays green (task 7.1). No file of another open change is touched.

## 9. Not in this change — the proposal's "Queued"

The Opus confirmation's residual 2 (the expired or rotated certificate;
`scheme: HTTPS`), a self-hosting page for the roles knob, the worker's own
liveness, an env spelling for the pinned config file.
