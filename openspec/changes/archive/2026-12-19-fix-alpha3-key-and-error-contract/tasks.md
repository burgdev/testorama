# Tasks: fix-alpha3-key-and-error-contract

THE LAWS: a private clone on a lane branch from `main` (this spec was
written at `a65e02b2`); the worktree READ-ONLY (`git --no-optional-locks`);
logs under `~/.tmp-ci/key-error-logs/`; `TMPDIR=~/.tmp-ci`; every Go test
through `./devtool test '<Focus>' '<pkg>'` under `scripts/compile-slot.sh`;
vitest by hand with `pnpm exec vitest run <file> --maxWorkers=2` in `web/`
(never an install through the symlinked `web/node_modules`); `dev lint`
ONCE, at the very end; private ports, never 8670 or 8694; every server
started in the background, its pid recorded, stopped at the end. A4: the
specs state what a test pins and which mutants red; the mechanics are the
implementer's. The user's items 6 and 7 are in the proposal, verbatim.
The design is `design.md` (six sections).

## 1. Item 6 — the mint answer carries the token under `data`

- [x] 1.1 `internal/server/routes_admin.go` (`handleKeyCreate`) and
  `internal/server/routes_users.go` (`handlePATMint`): the 201 answer's
  `data` is the record plus `token` (an anonymous embedding of
  `*auth.KeyRecord` with `Token string \`json:"token"\``, design §2); the
  top-level `token` carries the same value; each handler's "exists exactly
  once" comment stays true and names both fields. `auth.KeyRecord` gains
  nothing.
- [x] 1.2 `internal/server/openapi.go`: `KeyCreated.data` is `allOf`
  [`KeyView`, an object with the required `token`]; the top-level `token`
  is a string marked `deprecated: true` whose description names
  `data.token` and the removal date (the first release cut on or after
  2027-02-15); the `POST /api/v1/admin/keys` and `POST /api/v1/me/tokens`
  descriptions name `data.token` and the deprecated twin. A small emitter
  helper beside `str()` writes the `deprecated` flag.
- [x] 1.3 The recut: `./devtool openapi` (the `just openapi` recipe),
  then `cp api/openapi-v1.json docs-site/static/openapi-specs/2026-11-09.json`;
  the diff read line by line is exactly the change's lines (saved under
  the logs dir: `openapi-recut.diff`).
- [x] 1.4 P1 to P4 in a new `internal/server/it_key_mint_envelope_test.go`:
  the admin mint (both fields, equal, `tor_`, `data` without `token`
  equal to the record the read answers on every field but `prefix`), the PAT mint in lockstep, shown once (the list, the
  read, the token list and the audit rows carry no key named `token` at
  any depth), and the artifact's shape read from `OpenAPIv1()`;
  `TestOpenAPIGolden` and `TestDeleteGroupOpenAPIDeclaresFilterCascadeAndDocsMatch`
  green.
- [x] 1.5 `docs-site/docs/self-hosting/set-up-for-your-team.md` §3: the
  example's answer becomes
  `{"data":{"id":"5089975c…","name":"ci-acme","projects":["acme"], "scopes":["results:write"],…,"token":"tor_Eufe…"}, "token":"tor_Eufe…"}`
  and the sentence under it reads: "The token appears exactly once, in
  this response, in two places with the same value: `data.token` and the
  top-level `token` (kept for older clients; it is removed in the first
  release cut on or after 2027-02-15). Read `data.token`. Store it, then
  confirm it works before anything else depends on it."
- [x] 1.6 `docs-site/docs/developers/api.md`, "Get a credential", after
  the table: "Both mints answer the new key under `data` with its
  plaintext token beside it, as `data.token`; the top-level `token` is the
  same value, kept for older clients until the first release cut on or
  after 2027-02-15. The token is shown once: read `data.token` and store
  it now."
- [x] 1.7 NOT in this zone: `docs-site/docs/self-hosting/auth.md` (the
  sibling change `add-oidc-jit-provisioning` holds it). The line for the
  master to fold, after the paragraph "Personal access tokens
  (`POST /api/v1/me/tokens`) are capped at mint to your own scopes …":
  "Every mint (`POST /api/v1/admin/keys`, `POST /api/v1/me/tokens`)
  answers the new key under `data` with its plaintext token beside it, as
  `data.token`; the top-level `token` carries the same value for older
  clients and is removed in the first release cut on or after 2027-02-15.
  The token is shown exactly once: store it now ([Set up for your
  team](set-up-for-your-team.md#3-mint-a-key-for-ci))." It is in the
  handoff report, verbatim.
- [x] 1.8 `web/src/api/types.ts`: `PatMintResult.data` is
  `PatToken & { token: string }`; its comment names both fields and the
  date. `MyTokens.vue` is untouched (an empty diff under `web/src` save
  this type: no pixel moves for item 6).
- [x] 1.9 The mutants, each alone and each red line recorded: M1
  (`data.token` not written), M2 (another value), M3 (the token on
  `KeyRecord`), M4 (the top-level `token` removed), M5/M5b (the artifact
  not recut / recut without `data.token`), M6 (the PAT route left
  behind).

## 2. Item 7 — the error copy is by failure kind

- [x] 2.1 `web/src/lib/errorText.ts`: `failureKind(err)` (network 0,
  auth 401/403, server ≥ 500, client other 4xx, unknown no status),
  `correlationIdOf(err)` (the `correlation id <id>` capture, as sent)
  and `loadFailureCopy(err, what)` composing the table of design §3;
  today's reachability hint lives once, as a named constant.
- [x] 2.2 `web/src/components/ui/TorErrorState.vue`: the optional
  `correlationId` prop and its line between the title and the hint
  ("Correlation id" + the id in `.tor-mono.tor-nums`, `title` the same
  string, one line, never below `--tor-text-min`); no prop, no line.
  The styleguide section (`web/src/views/styleguide/sections/TorErrorState.vue`)
  shows a state with an id; the chapter (`web/styleguide/TorErrorState.md`)
  gains the API row and the display law.
- [x] 2.3 `web/src/stores/projects.ts`: the store keeps the thrown value
  (`error: null as unknown`); `DashboardView.vue` and `SpaceView.vue`
  derive the copy through the helper and pass `message`, `guidance` and
  `correlation-id`; the literal hint leaves both files (grep after: zero
  hits for `API key is valid` under `web/src/views`).
- [x] 2.4 P5 to P7 in `web/tests/errorText.spec.ts` (the kind test, the
  copy by kind — P6's every cell, the 502 with the fallback message and
  no guidance reading the fallback hint verbatim, a plain `Error('boom')`
  reading no hint, a 500 carrying both an id and a guidance reading the
  id's hint and never the guidance — and the id as sent); P8 in a new
  `web/tests/ui/torErrorState.spec.ts`; P9 in
  `web/tests/projectsListAnatomy.spec.ts` and `web/tests/spaceLanding.spec.ts`
  (a 500 reads `server error (500)`, the id, the quote hint and no "API
  key"; a 403 and a network failure keep the hint).
- [x] 2.5 P10: the journey cell `web/tests/journey/error-copy-by-kind.e2e.ts`
  — `/api/v1/projects` routed to a 500 with the real sentence and the id
  `4895250ed57b`, on BOTH routes (`/projects` and a space's landing, a
  space with members), at 390 and 1440, light and dark; the error state
  read on each (title, id, hint, no "API key"); the eight screenshots to
  `test.info().outputPath(...)`; the guard's list retired after each read.
  The journey grep for the OLD grammar (the hint's phrases, `Check the server is reachable`,
  `API key is valid`) names zero cells before the change and none but the new cell's own absence
  assertion after (the brief's re-pin law has nothing to re-pin).
- [x] 2.6 P11 in a new `internal/server/it_error_contract_test.go`, three
  legs: the ONE error writer with an opaque error (the recorder) answers
  500, `internal`, the sentence with an alphanumeric id; the project list
  forced to an internal error on the real route answers the same sentence
  (the query writer); an upload (`POST /api/v1/projects/{p}/uploads`)
  forced to an internal error on the same broken-schema server answers
  the same sentence (the ingest writer). No writer's body is edited.
- [x] 2.7 The mutants, each alone and each red line recorded: M7 (the
  kind test inverted), M8 (the hint restored on 5xx), M8b (the fallback
  hint dropped), M8c (the `unknown` kind dressed in today's hint), M8d
  (the precedence flipped), M9 (the id re-cut or re-cased), M10 (the
  extraction dropped), M11 (the primitive drops the `title`), M12 (a
  writer's sentence reworded, in each of the three writers in turn —
  applied, read red, reverted before the handoff; never left in the
  tree).
- [x] 2.8 The evidence pairs' before-halves and the manifest (design §6):
  the eight route cells and the styleguide section's four
  (`[data-testid="sg-section-tor-error-state"]`, both themes, desktop and
  390) shot on a build of `main` `a65e02b2` by the same recipe;
  `evidence-manifest.md` under the logs dir lists every pair with its axe
  read of the alert and the id line's computed sizes.

## 3. The landing line

- [x] 3.1 The landing's title is the changelog line (no tag, imperative,  
  MASTER, Dec 19: done, merged as PR #38 (73a7312d): the title is the changelog line.
  pasteable verbatim): **Answer the minted key's token under `data` and
  say "server error" with its correlation id on a 5xx**.

## 4. The gates (this spec's own, evidence under the spec lane's logs)

- [x] 4.1 `python3 build-deltas.py --check --root <clone>` rc 0,
  `TOTAL lost words: 0` (`gate-deltas-build.log`, `gate-deltas-check.log`).
- [x] 4.2 `openspec validate fix-alpha3-key-and-error-contract --strict`
  (`gate-validate.log`).
- [x] 4.3 `bash scripts/check-vocabulary.sh` (`gate-vocab.log`) and the
  same grep over the change's own files, untracked until the landing
  (`gate-vocab-own-files.log`).
- [x] 4.4 `./devtool typos` (`gate-typos.log`).
- [x] 4.5 The design at 400 lines or fewer; no line-number citation in
  the change's files.
- [x] 4.6 At the implementation pass: the focused cells —
  `it_key_mint_envelope_test.go`, `it_error_contract_test.go`,
  `TestOpenAPIGolden`, `…DocsMatch` (`dev test '<Focus>' 'internal/server'`);
  `errorText.spec.ts`, `torErrorState.spec.ts`,
  `projectsListAnatomy.spec.ts`, `spaceLanding.spec.ts`,
  `designSystemLaw.spec.ts`, `glyphLaw.spec.ts` by hand with
  `--maxWorkers=2`; the strict docs build (`./devtool docs build` — P-docs's pin);
  the journey cell by hand with one worker; the evidence pairs and the
  manifest under the logs dir; `dev lint` ONCE at the end.
