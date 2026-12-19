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

- [ ] 1.1 `internal/auth/oidc_provision.go`, `BuildOIDCProvisioning`: on
  the map's error, return the FALLBACK policy beside the error (which
  still names the entry): `AutoCreate` false, `Roles` nil,
  `TakeoverExisting` false, `DefaultRole` empty, the gate's two keys kept
  and resolved. The gate's resolution is one helper read on BOTH paths:
  the two keys trimmed at their edges (as the builder trims today); a
  trimmed value that is empty is OFF; a claim name that fails
  `cfgfile.ValidateOIDCRolesClaim` (the empty name included) or a value
  that fails `cfgfile.ValidateOIDCRequireClaim` is CLOSED; otherwise ON.
  `auth` already imports `cfgfile` (`proxy.go`): no validator is moved
  or copied, and no file under `internal/config` changes.
- [ ] 1.2 `OIDCProvisioning` carries the closed verdict in one field set
  by the builder alone — the zero value keeps admitting everyone (the
  gate OFF); `Admits` answers false on the closed verdict before its
  standing read; a small accessor (`GateState`, or the implementer's
  name) answers `off`, `on` or `closed` for the log lines.
- [ ] 1.3 The doc comments rewritten with the code (design §3's list):
  the type's ("every provision off" now names the gate's verdict), the
  builder's, `Admits`'s, and `initAuth`'s block ("an embedder that
  skipped it gets every provision OFF" → provisioning off and the gate's
  own verdict).

## 2. The server — the branch that stopped zeroing (design §3)

- [ ] 2.1 `internal/server/middleware_auth.go`, `initAuth`'s OIDC block:
  the returned policy is the one mounted (no reassignment on the error);
  the error line names provisioning off, the gate's state, the required
  value and the map's entry; the `oidc login active` line carries one
  more field, the gate's state, at every boot (and its `require_claim`
  the configured value under the fallback).
- [ ] 2.2 `internal/server/routes_oidc.go`, the gate branch: the
  `user.login.failed` row and the `no-account` slug unchanged; the log
  line names a closed gate when the verdict is closed (one branch).

## 3. The pins and the mutants (design §4)

- [ ] 3.1 G1 — `TestOIDCJITBypassedValidationTurnsProvisioningOff`
  rewritten (its name kept, its comment to the new law), the legs (a)
  provisioning off, (b) the gate on and the holder admitted with the role
  kept and no provisioning row, (c) the gate on and the account without
  the value — then with the claim absent — refused with the one
  `user.login.failed` row carrying the slug, the refusal's log line
  reading the ON gate's standing sentence with the claim name, (d) the
  boot's error line (provisioning off, the gate on, the entry) and the
  `oidc login active` line's `require_claim` and gate `on` (the logger
  installed before the env is built, in a sequential test).
- [ ] 3.2 G2 (the malformed map, the value `team-*-users`: the glob's
  match refused; the claim name unset: the value's holder refused; each
  refusal's log line naming the CLOSED gate) and G3 (the WELL-FORMED
  map, the value `team-*-users`: the glob's match refused, the role
  kept, no session, the refusal's log line naming the CLOSED gate and
  the boot's `oidc login active` line carrying the gate `closed`) —
  `internal/server`.
- [ ] 3.3 G4 — the unit table (`internal/auth`): the builder's error leg
  returns the fallback policy beside the error; OFF admits everyone, ON
  by the exact value, CLOSED (a glob, a control character, over 256
  characters, the claim name unset or malformed) refuses everyone, each
  row reading `GateState()` beside its verdict; the glob and the
  control-character rows add a subject holding the RAW value exactly
  (admitted by a literal read, refused by the closed verdict); a padded
  value reads trimmed and ON.
- [ ] 3.4 G5 — `TestOIDCProvisioningEnvValidationMatrix` and
  `TestOIDCProvisioningTOMLFileSpelling` UNCHANGED and green; their tails
  in the handoff beside the proof that `internal/config` is untouched.
- [ ] 3.5 The mutants M1–M7 by mutation (design §4), each reds the pins
  named for it and no other — M1 G1 (c) + G4; M2 G2 + G4; M3 G1 (b); M4
  G3 (its two log legs) + G4 (the accessor); M5 G1 (a); M6 G5; M7 G1
  (c), G2 — the red lines recorded in the handoff (A9: the reviewer
  re-runs them).

## 4. The docs (they ship with the change)

- [ ] 4.1 `docs-site/docs/self-hosting/auth.md`, the role sync's third
  law: the one clause (design §8) — the gate is a restriction that stands
  on its own; it never depends on the role map, and only unsetting the
  key turns it off.

## 5. The gates (the lane's)

- [ ] 5.1 `dev test <Focus> <pkg>` for G1–G3 (`internal/server`), G4
  (`internal/auth`) and G5's two (`internal/config`); `dev build`;
  `./devtool typos`; `dev lint` once, at the end.
- [ ] 5.2 The handoff: the files-touched list COMPLETE (the master's
  pathspec; the three files shared with `add-oidc-state-store` named —
  design §9: this change lands FIRST); the gates' green lines; the seven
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
