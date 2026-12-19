# Tasks: fix-key-create-returns-its-prefix

THE LAWS: a private clone on the lane branch
`fix-key-create-returns-its-prefix` from `main` (this spec was written at
`9c0f69d3`); the shared worktree READ-ONLY (`git --no-optional-locks`);
logs under `~/.tmp-ci/key-prefix-logs/`; `TMPDIR=~/.tmp-ci`; every Go test
through `./devtool test '<Focus>' '<pkg>'` (the package WITH its `./`
prefix) under `scripts/compile-slot.sh`; `dev lint` ONCE, at the very end;
never commit. A4: the specs state what a test pins and which mutants red;
the mechanics are the implementer's. No design (a one-line fix with its
pins); the delta is `specs/auth-tenancy/spec.md`, where the mint
requirement lives.

## 1. The cure

- [ ] 1.1 `internal/auth/store.go`, `(*KeyStore).Create`: the returned
  record's `Prefix` is the SAME SLICE the row gets — the token's first
  `displayPrefixChars` characters, computed ONCE and given to both (one
  value; the record's literal and the row's parameter each read it). ONE
  form (the master's ruling on D1): never "the row's parameter reads the
  record's" — under that form the line's removal empties record AND row
  while P1 stays green (the spec review ran it). No other line of the
  store moves; `Create`'s doc comment says the record is the row's,
  prefix included.
- [ ] 1.2 `internal/server/routes_admin.go`, the `mintedKey` doc comment:
  the parenthetical "(today's one exception: `prefix`, empty in the mint
  answer — `Create` returns its record without it; the queued micro)"
  leaves; the sentence reads the truth: `data` is the record the list and
  the read answer, field for field, with `token` added.

## 2. The pins

- [ ] 2.1 P1: `internal/server/it_key_mint_envelope_test.go`,
  `TestKeyMintEnvelope`: the two `delete(…, "prefix")` calls,
  `mintPrefix, readPrefix` and the prefix log line gone;
  `reflect.DeepEqual(read, data)` on the whole records; the function's
  doc comment and the inline comment state the whole equality (no "but").
- [ ] 2.2 P1b: `TestPATMintEnvelope`, the same file: `data["prefix"]`
  equals the token's own first six characters (`under[:6]`).
- [ ] 2.3 P2: `internal/auth/store_test.go`: `Create`'s record and
  `Get`'s record for its id carry one prefix, and it EQUALS
  `token[:displayPrefixChars]` — an equality, never a prefix-or-containment
  check (a containment check passes the whole token)
  (`TestKeyLifecycle`'s family, or a cell of its own).
- [ ] 2.4 The mutants, each alone and each red line recorded under the
  logs dir, reverted before the handoff: M1 (the record's prefix left
  empty, the row keeping the hint), M2 (the record's prefix another value
  than the row's — the whole token), M3 (the row's prefix dropped or
  widened, the record following it).

## 3. The spec (the spec pass — done, in the tree)

- [x] 3.1 The delta `specs/auth-tenancy/spec.md`: the whole requirement
  `The mint answer carries the token under data` with three declared
  spans — R1 REPLACED (the scenario's exception words → the truth), I1
  INSERTED (the law in the letter), I2 INSERTED (one new scenario, `The
  minted record carries its prefix`); written and checked by the rooted
  assembler (`~/.tmp-ci/key-prefix-logs/build-deltas.py --root`, then
  `--check --root`).

## 4. The gates

- [x] 4.1 (spec pass) `openspec validate fix-key-create-returns-its-prefix
  --strict` (`gate-validate.log`).
- [x] 4.2 (spec pass) `python3 build-deltas.py --check --root <clone>` rc 0,
  `TOTAL lost words: 0`, eight replaced words declared
  (`gate-deltas-check.log`).
- [x] 4.3 (spec pass) `bash scripts/check-vocabulary.sh`
  (`gate-vocab.log`) and the same grep over the change's own files
  (`gate-vocab-own-files.log`).
- [x] 4.4 (spec pass) the spelling count gate, `node scripts/typos-count.mjs
  --max 2` (the `dev typos` recipe; `gate-typos.log`).
- [ ] 4.5 (implementation pass) the focused cells:
  `./devtool test 'TestKeyMintEnvelope|TestPATMintEnvelope' './internal/server'`,
  `./devtool test 'TestKey' './internal/auth'`; `TestOpenAPIGolden` and
  `TestDeleteGroupOpenAPIDeclaresFilterCascadeAndDocsMatch` (the docs-match
  pin) green untouched (no artifact moves); the three
  mutants each red (2.4); `dev lint` ONCE at the end; an empty diff under
  `web/src` (the A18 proof, read with the proposal's recorded ruling).

## 5. The landing line

- [ ] 5.1 The landing's title is the changelog line (imperative,
  capitalized, no tag, pasteable verbatim): **Answer a minted key with
  its prefix**.
