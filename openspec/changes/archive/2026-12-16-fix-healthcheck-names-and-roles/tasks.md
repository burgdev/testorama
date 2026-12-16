# Tasks: fix-healthcheck-names-and-roles

THE LAWS: a private clone at `~/.tmp-ci/hc-names-impl` on
`fix-healthcheck-names-and-roles`, branched from the spec's tip
`2ed77357` (the fold commit on `6f183c75`) and merged with `main`
`fe181485` (no overlap: `openspec/FOLLOWUPS.md` alone; this spec was
written at `f1059352`); the worktree READ-ONLY; logs under
`~/.tmp-ci/hc-names-impl-logs/`; `TMPDIR=~/.tmp-ci`; Go tests only
through `./devtool test <Focus> <pkg>` under `scripts/compile-slot.sh`
(`just dev-build` once); `dev lint` ONCE, at the very end; never two
compile-heavy gates at once. A4: these tasks state what a test pins and
which mutant reds (`design.md` §6); the mechanics — helpers, fixtures,
legs — are the implementer's, checked in the code review. The owner's
standing word is in the proposal, verbatim, with its reading. The zone
is `design.md` §8. Every measurement named "on the tip" is re-read once
by the implementer at the pin's line before the cure (the handoff
carries both lines, red then green).

## 1. L1 and D2 — the name order (`internal/healthcheck/healthcheck.go`)

- [x] 1.1 `certificateName` returns the first DNS name that is not a wildcard, else the first IP address, else the first wildcard DNS name (a DNS name containing `*`, `main`'s predicate); a certificate naming none is refused. No common-name step (`design.md` §2).
- [x] 1.2 The refusal (`tlsClientConfig`'s "names nothing to verify the listener under") names the file, the lack (no DNS name, no IP address) and — when the certificate carries a common name — that a common name is not a verification name in this Go, with the remedy (a `subjectAltName`). The error text of `certificateName` no longer says "common name".
- [x] 1.3 The fold (the master's): `certificateName`'s comment states the order and its reasons as §2 does — the false sentence "the fallback Go's verifier grants only to a certificate without SANs" is gone; `tlsClientConfig`'s comment and the package doc read true.
- [x] 1.4 The unit pins N1–N8 of `TestCertificateName` (`design.md` §6.1): the rows "a wildcard is skipped for the next DNS SAN", "only IP SANs: the first IP" and "no SANs: the common name" are re-named to the new law's words; N3, N5, N6 are new; N7 flips to a refusal (red on the tip).
- [x] 1.5 The dial pins P1–P4 (`design.md` §6.1): P1 the wildcard-only certificate verifies (its common name `wild-only`, NOT its wildcard); P2 the stranger under a covered name fails naming `x509:`; P3 the arm over TLS with the wildcard-only pair (`cmd/testorama`, through the real binary); P4 the common-name-only certificate is refused before the dial (a dead address; the file and the lack named).
- [x] 1.6 The mutants M1–M6 (`design.md` §6.1), each applied to the cured function, each red at its named row or pin, restored by byte copy with the md5 equal before and after; the four red lines in the handoff (A9: the reviewer re-runs them).

## 2. R3 — the role with no listener (`internal/commands/full/healthcheck.go`, the shared helper)

- [x] 2.1 `full.Healthcheck` reads the role through the layers `serve` reads (`config.FromEnv()`); when `config.ServesHTTP(cfg.Roles)` is false the arm prints the role's line on stdout and exits 0 without a dial — after the flags, before any address is resolved and before the certificate file is read (`design.md` §3). The serverless flavor's arm gets no role verdict: its closure stays as it is, the shared helper under it changes as §8 says, and its cell stays green (task 7.1).
- [x] 2.2 The line carries the three parts of §3: the pass line's prefix, "no listener to probe in this role", the role's knob and value as `serve`'s log line names it.
- [x] 2.3 The pins P5–P9 through the real binary (`design.md` §6.2): the live listener never dialled (the stub sees no request), the same verdict for a dead port, an unset address and an unreadable pair, the flags first (`--bogus` 2, `--help` the page), the role through `testorama.toml` and the env's override; the pinned file through `--config` repeated on the arm (P9); the controls (`TestE2EHealthcheckArm`, and `TESTORAMA_ROLES=api` in the new test).
- [x] 2.4 The mutants R-M1–R-M5 (`design.md` §6.2), each red at its pin, restored with the md5 equal.

## 3. D1 — the wildcard probe (`internal/healthcheck/healthcheck.go`)

- [x] 3.1 `Target`'s address resolves to the ordered candidates of `design.md` §4 (`0.0.0.0` and the empty host: `127.0.0.1`, then `::1`; `::` and `[::]`: `::1`, then `127.0.0.1`; an explicit address or a name: itself, once); `Check` asks the second only when the first yields no HTTP answer; the first answer is the verdict; the pass line names the loopback that answered; a failure names the last candidate actually asked (the second is asked only while budget remains).
- [x] 3.2 The pins V1–V7 (`design.md` §6.3): the two single-family stubs, the order, the verdict (a 503 on the first loopback is final), the failure's line, the explicit address asked once, and the arm through the real binary. A pin that needs the IPv6 loopback skips, naming the lack, on a host without one.
- [x] 3.3 The mutants V-M1–V-M6 (`design.md` §6.3), each red at its pin, restored with the md5 equal.

## 4. The nit — the refusals name their cause (`internal/healthcheck/healthcheck.go`)

- [x] 4.1 `Target.URL()`'s refusals are three (`design.md` §5): not a TCP host and port (the parser's reason); a port that is no number from 1 to 65535 (the port quoted); the kernel-picked port (the port `0` alone, the knob named as today).
- [x] 4.2 The pins F1–F4 of `TestTargetURL`; the mutant (the three collapsed back into the tip's one message) reds F2 and F3.

## 5. The docs

- [x] 5.1 `docs-site/docs/self-hosting/monitoring.md`, "Health checks": one paragraph in the requirement's vocabulary — the role with no HTTP listener (`TESTORAMA_ROLES=worker`) reads healthy without a dial and its line says so; a wildcard address is probed on the loopback of its own family first, then the other's (a `[::]` bind stays healthy in a container without IPv6); over TLS the name is taken from the certificate's DNS names and IP addresses in the order of the letter, and a certificate naming none — a common name alone — fails the check with the cause named. The same paragraph says where the check reads the role and the address — the discovered file and the env only: a file pinned by `--config FILE` is invisible to the image's `HEALTHCHECK`, as `serve --addr` is (repeat the flag on your own check: `testorama --config FILE healthcheck`), and `server.roles` is changed with a restart, for the server reads the file once at boot and the check at every probe.
- [x] 5.2 `docs-site/docs/self-hosting/reverse-proxy.md`, the lab recipe: the curve name `prime256v1` (OpenSSL rejects `P256`), `-addext "subjectAltName=DNS:testorama.local"`, and one sentence saying why (the check and every current browser read the DNS names alone; a common name alone is refused).
- [x] 5.3 `DEVELOPMENT.md`'s "The in-image health checks" bullet and the root help's `healthcheck` line (`cmd/testorama/main.go`): one clause each naming the two new facts (a role with no listener exits 0 without a dial; a wildcard address asks both loopbacks).

## 6. The proofs in the images (the server image rebuilt from the tip, under the compile slot)

- [x] 6.1 The worker-role container: `TESTORAMA_ROLES=worker` on the image's env; `docker ps` reads `(healthy)`; the health log carries the role's line.
- [x] 6.2 The `[::]` container without IPv6 (the run of `23-d1-image-ipv6-disabled.log` on the cured image): `(healthy)`; the health log names `http://127.0.0.1:8080/healthz`.
- [x] 6.3 The wildcard-only pair over TLS (its common name `wild-only`, mounted read-only): `(healthy)`; the line names the TLS dial and the file.
- [x] 6.4 Every container of the proofs removed by its own name; nothing left running.

## 7. The lane's gates

- [x] 7.1 `./devtool test` focused: the healthcheck cells of `./internal/healthcheck`, of `./cmd/testorama` (`TestE2EHealthcheck*`), of `./cmd/testorama-srv` (`TestSrvHealthcheckArm`: the shared helper is that flavor's arm too), of `./internal/commands/full` (if 2.1 adds its unit pin there); then `dev build`; `just _sec-semgrep` (TLS code touched): 0 findings.
- [x] 7.2 The focused mutants of 1.6, 2.4, 3.3, 4.2 on the committed tests; `dev lint` once, at the very end; `./devtool typos`; `bash scripts/check-vocabulary.sh`.
- [x] 7.3 A18: `git diff --stat -- web/src` empty — the code review alone (no pixel moves).
- [x] 7.4 The handoff: the files-touched list COMPLETE (the master's pathspec); every pin's red-on-the-tip and green-on-the-cure line; every mutant's red line; the three image proofs' `docker ps` lines; every container and server stopped by its recorded pid or name.

## 8. The commit and the park

- [x] 8.1 One commit by strict pathspec on the lane branch as `tbxy-agent[bot] <336722940+tbxy-agent[bot]@users.noreply.github.com>`; no other branch touched; the worktree untouched.
- [x] 8.2 Park (A7): the fix round returns to this lane.

## 9. The spec's own gates (this file's author; evidence under `/home/tobias/.tmp-ci/hc-names-spec-logs/`)

- [x] 9.1 The rooted assembler `build-deltas.py` (a copy of the image change's, re-rooted at `f1059352`): `--check --root` rc 0, `TOTAL replaced words (declared): 0`, `TOTAL lost words: 0` (801 → 995 words; `gate-deltas-check.log`).
- [x] 9.2 `openspec validate fix-healthcheck-names-and-roles --strict` (`gate-validate.log`); `--all --strict` (`gate-validate-all.log`).
- [x] 9.3 `bash scripts/check-vocabulary.sh` (`gate-vocab.log`).
- [x] 9.4 `./devtool typos` (`gate-typos.log`), the count at or under the dictionary's recorded one.
- [x] 9.5 The measurements recorded: `10-`/`11-` (the name and the dial per shape, the bare wildcard `ServerName`, the common-name-only certificate), `12-` (the refusal per address shape), `13-`/`14-` (the role and the wildcard pair through the real binary), `20-`/`21-`/`22-` (the network-namespace probe, IPv6 on and off), `23-` (the image with IPv6 disabled). The scratch tests are deleted from the clone; copies are under the logs dir.
