# Tasks: fix-oidc-gate-keeps-on

THE LAWS: a private clone on a lane branch from `main` (this spec was
written at `559ed6a6`); the worktree READ-ONLY; logs under
`~/.tmp-ci/<lane>-logs/` (this spec's: `~/.tmp-ci/oidc-gate-logs/`);
`TMPDIR=~/.tmp-ci`; a PRIVATE `web/node_modules` (a real directory, never
a symlink; never an install through a symlinked one); every test through
the devtool (`dev test <Focus> <pkg>` focused, `dev build`, `dev check`),
`dev lint` ONCE at the end; THE BOX's caps. A4: the specs state what a
test pins and which mutants red; the mechanics (setups, fixtures, legs)
are the implementer's. The master's law is in the proposal, verbatim; the
owner list is the master's rulings of round 1 (design §5, ruled for
now). The design is `design.md` (nine sections, under 400 lines). No
pixel moves: `web/src` stays byte-identical (the A18 proof in 5.2).
Schema: none. This change lands FIRST among the lanes sharing its files
(design §9).

## 1. The policy — the two verdicts in the builder (design §3)

- [x] 1.1 `internal/auth/oidc_provision.go`: `resolveOIDCGate` is the one
  helper read on BOTH paths — both keys trimmed at their edges; a trimmed
  value that is empty is OFF, whatever the claim name; a claim name failing
  `cfgfile.ValidateOIDCRolesClaim` (the empty name included) or a value
  failing `cfgfile.ValidateOIDCRequireClaim` is CLOSED; otherwise ON.
  `BuildOIDCProvisioning` keeps its signature and, on the map's error,
  returns that policy beside the error (`AutoCreate` false, `Roles` nil,
  `TakeoverExisting` false, `DefaultRole` empty — the fallback). No
  validator moved or copied; no file under `internal/config` changes
  (`git diff --stat -- internal/config` empty; `config.go` sha256
  `8f05e923…` = HEAD's blob).
- [x] 1.2 `OIDCProvisioning.GateClosed bool` — set by the builder alone;
  the zero value keeps admitting everyone; `Admits` answers false on it
  before its standing read; `GateState()` answers `off`, `on` or `closed`
  (`oidc_provision.go`).
- [x] 1.3 The doc comments rewritten with the code: the type's ("every
  provision off — the required-claim gate among them: it admits every
  sign-in"), the builder's (the fallback named), `Admits`'s, the new
  `GateState`'s and `resolveOIDCGate`'s, and `initAuth`'s block (provisioning
  off and the gate's own verdict).

## 2. The server — the branch that stopped zeroing (design §3)

- [x] 2.1 `internal/server/middleware_auth.go`, `initAuth`'s OIDC block:
  the returned policy is the one mounted (no reassignment on the error);
  the error line carries `gate`, `require_claim` and the map's `err` (the
  entry); the `oidc login active` line carries `require_claim_gate` — the
  gate's state — at every boot.
- [x] 2.2 `internal/server/routes_oidc.go`, the gate branch: the
  `user.login.failed` row and the `no-account` slug unchanged; the log line
  says "the required-claim gate is closed (the configuration did not
  validate)" when the verdict is closed, the standing sentence otherwise
  (one branch).

## 3. The pins and the mutants (design §4)

- [x] 3.1 G1 — `TestOIDCJITBypassedValidationTurnsProvisioningOff`
  rewritten (its name kept, its comment to the new law), the legs (a)–(d)
  as the spec reads; the logger is a sink installed before the env is built
  (`captureBootLog`, a new mechanic in `it_oidc_provision_test.go`; the file
  calls no `t.Parallel()`).
- [x] 3.2 G2 `TestOIDCJITMalformedGateUnderMalformedMapCloses` (the glob's
  match refused; the claim name unset: the value's holder refused; each
  refusal's log line naming the CLOSED gate) and G3
  `TestOIDCJITMalformedGateUnderWellFormedMapCloses` (the glob's match
  refused, the role kept, no session; the refusal's log line naming the
  CLOSED gate; the boot line's `require_claim_gate=closed`; no error line)
  — `internal/server`, with `assertClosedRefusal`.
- [x] 3.3 G4 — `TestOIDCProvisioningGateVerdict` (`internal/auth`): eleven
  rows (three OFF, two ON, six CLOSED) × three maps (unset, well-formed,
  malformed); every row reads `GateState()` beside its verdict; the
  glob, control-character and over-256 rows hold the RAW value exactly
  (admitted by a literal read, refused by the verdict); the padded row
  reads trimmed and ON; under the malformed map the fallback rides each
  verdict. `TestOIDCProvisioningDerive`'s error leg pins the fallback
  policy beside the error (off and on); `TestOIDCProvisioningAdmits` pins
  the zero value (admits) and the closed verdict (refuses the holder).
- [x] 3.4 G5 — `TestOIDCProvisioningEnvValidationMatrix` and
  `TestOIDCProvisioningTOMLFileSpelling` UNCHANGED and green
  (`ok … internal/config 1.044s`, `impl/g5-focused.log`); `internal/config`
  untouched (`git diff --stat -- internal/config` empty; `config.go` sha256
  `8f05e923…` = HEAD's blob).
- [x] 3.5 The mutants by mutation (`impl/mutants.py`; each applied once,
  run under `./devtool test … -v`, restored from the saved copy, sha256
  verified equal to the pristine file — `impl/mutant-<id>.log` and
  `.summary`): M1 reds G1 (c) and G2 (both legs) and G4, G3 green; M2 (a
  malformed value treated as unset) reds G2's glob leg, G3 and G4, G1 and
  G2's claim-unset leg green — and M2b (a glob read as a pattern) the same
  shape; M3 reds G1 (b) and G4, G2 and G3 green; M4 reds G3 (its two log
  legs) and G4 (the accessor, the raw-value legs), G1 and G2 green; M5 reds
  G1 (a) and G4; M6 reds G5's five malformed-map cells and the TOML
  file-spelling's malformed-map cell (the only file touched outside the
  zone, for the mutation alone — restored, sha256 `8f05e923…` = HEAD);
  M7a (a new slug), M7b (the log line dropped) and M7c (the row skipped)
  each red G1 (c), G2 (both legs) and G3. Every red is a pin's red (no
  build failure in any mutant log).

## 4. The docs (they ship with the change)

- [x] 4.1 `docs-site/docs/self-hosting/auth.md`, the role sync's third law:
  the one clause ("a restriction that stands on its own: it never depends on
  the role map, and only unsetting the key turns it off"); the strict docs
  build green (`impl/docs-build.log`: `onBrokenLinks: throw`,
  `Client: Compiled successfully in 1.60m`, `check-explorer-assets: OK`;
  the built page `build/self-hosting/auth/index.html` carries the clause).

## 5. The gates (the lane's)

- [x] 5.1 `./devtool test` (just testf, under `scripts/compile-slot.sh`)
  for G1–G3 (`ok … internal/server 7.081s`, `impl/g1-g3-focused.log`), the
  whole `TestOIDC` family (`ok … 14.208s`, `impl/oidc-family-focused.log`),
  G4 (`3 PASS, ok … internal/auth 1.031s`, `impl/g4-focused-final.log`), G5
  (`impl/g5-focused.log`); `dev build` (`impl/build.log`, rc 0);
  `./devtool typos` (`impl/typos.log`: the recorded pre-existing pair, rc
  0); `dev lint` once, at the end (`impl/lint.log`: lint-directives green
  over 1298 Go files, golangci-lint `0 issues.`, rc 0).
- [x] 5.2 The handoff: the files-touched list COMPLETE —
  `internal/auth/oidc_provision.go`, `internal/auth/oidc_provision_test.go`,
  `internal/server/middleware_auth.go`, `internal/server/routes_oidc.go`,
  `internal/server/it_oidc_provision_test.go`,
  `docs-site/docs/self-hosting/auth.md` (shared with `add-oidc-state-store`:
  `middleware_auth.go`, `routes_oidc.go`, `auth.md` — design §9, this change
  lands FIRST), and this change's `tasks.md`; the gates' green lines; the
  mutants' red lines; the A18 proof (`git diff --stat -- web/src` empty)
  and the no-config-change proof (`git diff --stat -- internal/config`
  empty).

## 6. The spec's own gates (this file's author; evidence under
`/home/tobias/.tmp-ci/oidc-gate-logs/`)

- [x] 6.1 The rooted assembler: `python3 build-deltas.py --check --root
  <clone>` rc 0, `TOTAL lost words: 0` (`gate-deltas-check.log`;
  two MODIFIED requirements, four pure insertion spans, 0 replaced
  words; the deltas were WRITTEN by the same derivation,
  `gate-deltas-write.log`).
- [x] 6.2 `openspec validate fix-oidc-gate-keeps-on --strict`
  (`gate-validate.log`: "Change 'fix-oidc-gate-keeps-on' is valid").
- [x] 6.3 `bash scripts/check-vocabulary.sh` over the tracked tree
  (`gate-vocab.log`: OK, 3255 files) and the banned word's grep over this
  change's untracked files (`gate-vocab-untracked.log`): 0 hits.
- [x] 6.4 `./devtool typos` (`gate-typos.log`): 2 findings over 4902 files,
  both the dictionary's recorded pre-existing pair (`TestRunReportView.vue`,
  `navRailRound3.spec.ts`), none in this change — at the recorded count 2.
- [x] 6.5 The design 400 lines or fewer (`gate-design-lines.log`: 302 at
  the first pass; 361 after round 1).
- [x] 6.6 Round 1 (fix-first) cured in this pass: D1–D3 in `design.md`
  §1, §2, §3, §4 (G1 (c) and (d), G2, G3, G4, M5), §5 (the owner list as
  the master ruled it), §7 R4 and §9; in both deltas (F2's both-keys
  trim, D3's boot-line sentence — re-derived through the assembler,
  `gate-deltas-write.log`); in `tasks.md` 2.1, 3.1–3.3, 3.5, 5.2; F1–F4
  folded as given (`gate-folds.log`: every record grep 1); the
  no-line-number gate (`gate-no-line-numbers.log`: one hit, the PR
  number inside the verbatim quote of the proposal's Why — the record's
  own accepted hit, and the only one).

## 7. The implementation lane's evidence (2026-12-19; logs under
`/home/tobias/.tmp-ci/oidc-gate-logs/impl/`)

- G1–G3 `TestOIDCJITBypassedValidationTurnsProvisioningOff`,
  `TestOIDCJITMalformedGateUnderMalformedMapCloses`,
  `TestOIDCJITMalformedGateUnderWellFormedMapCloses`
  (`internal/server/it_oidc_provision_test.go`), `-race -count=1`: `ok
  … internal/server 7.081s` (`g1-g3-focused.log`); the whole `TestOIDC`
  family green (`ok … 14.208s`, `oidc-family-focused.log`).
- G4 `TestOIDCProvisioningGateVerdict` + the grown
  `TestOIDCProvisioningDerive` / `TestOIDCProvisioningAdmits`
  (`internal/auth/oidc_provision_test.go`): three PASS, `ok … internal/auth
  1.031s` (`g4-focused-final.log`).
- G5 unchanged and green: `ok … internal/config 1.044s`
  (`g5-focused.log`); `internal/config` byte-identical to HEAD.
- The mutants (`mutants.py`; `mutant-<id>.log` + `.summary`; every restore
  sha256-equal): M1 → G1 (c) "a pre-existing account without the value =
  sso=ok", G2 both legs sso=ok, G4's error leg and table; G3 green. M2 →
  G2's glob leg sso=ok, G3 sso=ok, G4 "GateState = off, want closed"; G1
  and G2's claim-unset leg green (M2b: the same shape, G4 "GateState =
  on, want closed"). M3 → G1 (b) "WITH the required claim = no-account",
  G4; G2, G3 green. M4 → G3 "the closed gate's log line = []" (and the boot
  line), G4 "GateState = on, want closed"; G1, G2 green. M5 → G1 (a) "an
  unknown email = true, want no-account", G4 "the fallback keeps a
  provision"; G2, G3 green. M6 → G5: the five malformed-map cells
  "accepted, want error …" and the TOML cell "malformed map accepted from
  the file". M7a → "reason=gate" on G1 (c), G2, G3; M7b → "the gate's
  standing sentence logged 0 times" / "the closed gate's log line = []";
  M7c → "user.login.failed rows = 1, want 3" / "no user.login.failed row".
- `dev build` rc 0 (`build.log`); the strict docs build rc 0
  (`docs-build.log`); `./devtool typos` rc 0 (`typos.log`); `dev lint`
  once, at the end: `0 issues.`, rc 0 (`lint.log`).
