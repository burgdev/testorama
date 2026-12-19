# Proposal: fix-key-create-returns-its-prefix

## Why

THE ORIGIN — the key-and-error change's code review (PR #38,
`code-review-fix-alpha3-key-and-error-contract.prereview-glm54.md`, R1),
condensed:

> P1's record equality is 'every field but `prefix`' in the pin vs plain
> 'equals' in the approved spec: pre-existing (`Create` returns its record
> without `Prefix`), outside the zone, documented by the author, no named
> red weakened. Recommended: queue the one-line micro and fold the four
> sentences to the truth.

And the alpha.3 release's pull request: "Known as landed: the mint answer's
record equals the read's on every field but the prefix, which the key
store's `Create` leaves empty today; the one-line cure is queued as a
micro."

This is that cure. It is PRODUCT CODE (one line in `(*KeyStore).Create`),
so A13's micro form does not apply: a short spec, one review of the spec,
the implementation, one code review.

THE FACT (read on `main` at `9c0f69d3`): `(*KeyStore).Create`
(`internal/auth/store.go`) builds the record it RETURNS without `Prefix`
and writes the ROW with `Prefix: token[:displayPrefixChars]`; every row
reader (`record`, behind `Get`, `List` and `AuthenticateContext`) fills
`Prefix: row.Prefix`. Both mint routes — `handleKeyCreate`
(`internal/server/routes_admin.go`) and `handlePATMint`
(`internal/server/routes_users.go`, through `(*KeyStore).MintPAT`) —
answer `Create`'s record under `data` (`mintedKey`), so the mint answer's
`prefix` is `""` while the same key's read and list rows answer the hint
(`tor_` and two characters). The artifact documents `KeyView.prefix` as
"display hint tor_xxxx"; the wire keeps that promise everywhere but in
the mint answer.

THE FOUR SENTENCES that document the exception (the review's "fold to the
truth"): the envelope pin's doc comment and its inline comment
(`TestKeyMintEnvelope`, `internal/server/it_key_mint_envelope_test.go`),
the `mintedKey` doc comment (`internal/server/routes_admin.go`), and the
approved scenario itself (`auth-tenancy`, `The mint answer carries the
token under data`: "on every field but `prefix` (empty in the mint answer
today)").

## What changes

- **THE CURE, IN ONE FORM.** `(*KeyStore).Create` fills the returned
  record's `Prefix` with the SAME SLICE the row gets — the token's first
  `displayPrefixChars` characters, computed once and given to both. Never
  "the row reads the record's": under that form the line's removal empties
  record and row alike and P1 stays green (spec review round 1, D1, run).
  Nothing else in the store moves: no cache holds `Create`'s record, no
  audit row names the prefix, the token is still answered once and never
  stored.
- **THE PIN MADE WHOLE.** `TestKeyMintEnvelope`'s P1: `data` without
  `token` equals the record the key read answers, on EVERY field,
  `prefix` included — the two `delete(…, "prefix")` calls and the prefix
  log line gone, `reflect.DeepEqual` on the whole records.
- **THE STORE'S OWN PIN (P2).** `internal/auth`: the record `Create`
  returns carries the prefix `Get` answers for its id, and that prefix
  EQUALS the token's first six characters (`token[:displayPrefixChars]`)
  — an equality, never a prefix-or-containment check (a containment check
  passes the whole token).
- **THE PAT MINT IN LOCKSTEP (P1b).** `TestPATMintEnvelope`: the me
  plane's `data.prefix` is the token's own first characters (the cure
  reaches it through `MintPAT`; the route's answer is pinned on its own).
- **THE FOUR SENTENCES** fold to the truth as landed: the two comments in
  the pin, the `mintedKey` comment, and the scenario (a declared
  replacement in the delta).
- **THE UI'S MINTED ROW, for free.** `MyTokens.vue` prepends the mint
  answer's `data` to its list and renders the Prefix column as
  `{{ t.prefix }}…`; today the freshly minted row's cell reads a bare `…`
  until the next load — with the cure it reads the hint like every other
  row. No file under `web/src` changes.

## The compatibility reading — every reader of the mint answer

| the reader | what it reads | depends on an empty `prefix`? |
|---|---|---|
| the admin UI, `MyTokens.vue` (the PAT mint) | `data` (prepended to the list; the Prefix column renders `prefix` + `…`), `data.name`, the top-level `token` | NO — it renders the field; an empty one drew a bare `…`. The web's own mint mock (`web/tests/overlayFocus.spec.ts`) already answers a prefix |
| the CLI, `patWire` (`internal/commands/full/login.go`) | `token`; `data.id` and `data.name` are decoded, `pr.Data` never read | NO |
| the e2e battery, `cmd/testorama/mcp_e2e_test.go` | `token` | NO |
| the two handlers' audit rows | name, projects, scopes, pin — never the prefix | NO |
| the Go readers of `Create`'s record | none reads `rec.Prefix`; the store tests read `ExpiresAt`, `Scopes`, `ID`, `Name`, `Projects`, `CreatedBy` | NO test pins an empty one (`TestKeyList` pins the LIST's prefix shape) |
| the docs — the key-mint guide (`set-up-for-your-team.md` §3), the API page (`developers/api.md`), `auth.md` | examples elide with `…`; no page names a mint answer's prefix; the artifact's `KeyView.prefix` is "display hint tor_xxxx" | NO — nothing to fold, no recut (no schema moves) |
| the examples' READMEs | the curl alone | NO |

A field that was `""` on every mint answer now carries the hint the
artifact documents — additive in alpha; no reader branches on it. The
alpha.3 pull request's "known as landed" sentence is retired by this
change's landing line (the master's).

## What does NOT change

- **THE MINT'S SECURITY POSTURE.** The token once, under `data.token` and
  the top-level `token`; the record type gains nothing; the prefix is six
  characters of the token, as every row's already was.
- **THE ARTIFACT AND ITS DATED COPY** (no schema moves), **THE DOCS** (no
  sentence names the gap), **THE TOP-LEVEL `token`'S REMOVAL** (its own
  dated change, queued).
- **`web/src`**: an empty diff. **The journeys**: no cell mints a token.

## The acceptance (A4: behaviour, never mechanics)

| # | the pin | where | reds when |
|---|---|---|---|
| P1 | the admin mint's `data` without `token` equals the record the key read answers for `data.id`, on every field, `prefix` included | Go: `internal/server`, `TestKeyMintEnvelope` | the record's `prefix` empty or another value than the read's, the ROW keeping the hint |
| P1b | the PAT mint's `data.prefix` is the token's own first six characters | the same file, `TestPATMintEnvelope` | the PAT answer's `prefix` empty, another cut, or longer than the hint |
| P2 | `Create`'s returned record and `Get`'s record for its id carry one prefix, and it EQUALS the token's first six characters (`token[:displayPrefixChars]`) — an equality, never a prefix-or-containment check | Go: `internal/auth`, the store tests | the record's `prefix` left empty or another value than the row's; either side longer or shorter than the hint |

| # | the mutant | reds |
|---|---|---|
| M1 | the record's `Prefix` left empty, the ROW keeping the hint (the record's read of the one value dropped) | P1, P1b, P2 |
| M2 | the record's `Prefix` another value than the row's (the whole token; a longer cut) | P1, P1b, P2 |
| M3 | the ROW's prefix dropped or widened, the record following it (the one expression wrong — the value dropped, widened or another cut; the line removed only under the forbidden form) | P1b, P2 (and `TestKeyList`'s shape rule on the empty leg); P1 is blind here by design — both sides carry the one value |

M2 and M3 are the ones that matter: a plaintext under the name of the hint
would reach the mint answer and the UI's freshly minted row (M2, the record
alone), and through the row the key list, the read, the PAT list and every
client that reads a key (M3) — P1b and P2 are the pins that never let it land.

## Queued (returned to the master, not absorbed)

- **THE UI REVIEW'S QUESTION (A18) — RULED.** The diff under `web/src` is
  empty and one pixel moves — the freshly minted row's Prefix cell, from a bare
  `…` to the hint: the product's own data change, no web file touched. The
  master ruled the code review alone is owed (A18's letter: the empty diff
  under `web/src` is the proof; spec review round 1).
- **`MyTokens.vue`'s prepended row carries `token`** (`data` is the record
  plus `token`; the row object keeps it in memory until the next load,
  never rendered): the top-level `token`'s removal change is its seat.

## The gates this spec owes (evidence under `~/.tmp-ci/key-prefix-logs/`)

`openspec validate fix-key-create-returns-its-prefix --strict`; the rooted
assembler `build-deltas.py --check --root` rc 0 — `TOTAL lost words: 0`
(eight replaced words, declared: the scenario's exception; the delta
carries the whole requirement, one new scenario); the vocabulary gate
(`bash scripts/check-vocabulary.sh` and the same grep over the change's
own files); the spelling count gate (`node scripts/typos-count.mjs --max
2`, the `dev typos` recipe); no line-number citation in the change's
files. The implementation pass owes the focused cells and the mutants
(`tasks.md`).
