# Proposal: fix-alpha3-key-and-error-contract

## Why

THE USER'S REPORT on `v0.1.0-alpha.2` (forwarded by the owner on Dec 18
with "Make sure to implement all this. Run multiple lanes if possible .."),
items 6 and 7, verbatim:

> **6. Make the key-create response consistent**
> `POST /api/v1/admin/keys` returns the key in a top-level `token` field,
> while everything else is under `data`. That is easy to miss, and the key
> is only shown once. Put it under `data` as well (for example
> `data.token`, keeping the old field for now) and document it on the auth
> page.
>
> **7. The UI error message is wrong for server errors**
> On a 500 the UI says "Check the server is reachable and your API key is
> valid (Settings)". That is only right for network errors and 401/403. For
> 5xx, show "server error" with the correlation id and no hint about the
> API key.

Two like items on the public surface's SHAPE — what a mint answer
carries, what a failure says — batched into one change with a section per
item (A16). The facts were read on `main` at `a65e02b2` (design §1);
the probes are under `/home/tobias/.tmp-ci/key-error-logs/probes/`.

## What changes

### Item 6 — the mint answer carries the token under `data`

- **BOTH MINT ROUTES MOVE TOGETHER.** `POST /api/v1/admin/keys` and
  `POST /api/v1/me/tokens` answer one schema, `KeyCreated`, and both
  answer `{"data": <the record plus token>, "token": <the same value>}`:
  `data` is the key record readers already know (`KeyView`, field for
  field) with `token` beside it; the top-level `token` stays for this
  release, equal to `data.token` (design §2). The record type itself
  (`auth.KeyRecord`) gains NO token field — the list, the read and the
  audit rows never carry one.
- **THE TOP-LEVEL `token` IS DEPRECATED, WITH ITS DATE.** It goes in the
  first release cut on or after 2027-02-15, by its own change under the
  API's compatibility law (the alpha amendment while there is no
  customer; a dated version after). The artifact marks it.
- **THE ARTIFACT.** `KeyCreated.data` documents the record plus `token`;
  the top-level `token` is `deprecated: true` with the date in its
  description; both routes' descriptions name `data.token`. The committed
  artifact and its dated docs copy recut together (`dev openapi`, then the
  copy), the diff read line by line (design §2).
- **THE DOCS, where keys are minted.** The key-mint guide's example shows
  both fields and names `data.token` as the one to read; the API page's
  credential table gains the same sentence. The Authentication page is
  the sibling change's (`add-oidc-jit-provisioning` holds
  `self-hosting/auth.md` this train): its exact line is in the lane's
  report for the master to fold, not in this zone.

### Item 7 — the error copy is by failure kind

- **ONE KIND TEST, in the ONE error-copy helper** (`errorText.ts`, the
  journey guard's `isDesignedAbort` is the precedent — the law by failure
  KIND, never by URL or prose): `failureKind(err)` reads the status the
  helper already reads (`errorStatus`) and names `network` (0), `auth`
  (401, 403), `server` (500 and up), `client` (any other 4xx) or
  `unknown` (design §3).
- **THE COPY BY KIND**, composed by one helper and rendered by
  `TorErrorState`, on the two projects-list states alone (`DashboardView`,
  `SpaceView` — the only two that wore the literal key hint; the eleven
  other `TorErrorState` hosts keep the copy they show today and owe the
  kind in a follower change, queued):
  - a network failure and a 401/403 keep TODAY'S hint verbatim ("Check
    the server is reachable and your API key is valid (Settings).");
  - a 5xx reads "server error" in the title — `Projects unavailable:
    server error (500)` — shows the correlation id the server sent, and
    wears NO API key hint;
  - any other 4xx keeps its own message and its own guidance.
- **THE CORRELATION ID, AS THE SERVER SENT IT.** The wire carries it only
  inside the opaque 500's sentence (`internal error; quote correlation id
  4895250ed57b when reporting this` — three writers, one sentence); the
  client reads it there, by that phrase, and shows it WHOLE: twelve
  lowercase hex characters, never cut, never re-cased, never re-cast into
  an entity id's prefix-plus-tail (it is the server's log key, not a
  citable entity). The sentence is pinned at the writer too.
- **THE PRIMITIVE.** `TorErrorState` gains an optional `correlationId`
  prop: one line between the title and the hint, "Correlation id" and the
  id in the id type (`.tor-mono .tor-nums`), the same string in `title`.
  Without the prop the state renders as before, to the pixel.
- **THE TWO VIEWS.** `DashboardView` and `SpaceView` stop handing the
  state a literal hint: the projects store keeps the thrown value and each
  view derives the copy through the helper (design §3).

## What does NOT change

- **THE MINT'S SECURITY POSTURE.** The token exists once, in the mint
  answer; both mint routes stay off compression; `KeyRecord`, the list,
  the read and the audit rows carry no token. The web's own PAT mint
  (`MyTokens.vue`) keeps reading the top-level `token` until the removal
  change moves it (no pixel moves for item 6: the diff under `web/src` is
  the one type's shape and comment).
- **THE ERROR ENVELOPE.** `status`, `error`, `message`, `guidance`,
  `batchId` as they are; no wire field this release (the queued item
  below). The three writers' bodies are untouched — one of them (`internalQ`,
  `internal/query/service.go`) is the P0 lane's file this train.
- **THE OTHER `TorErrorState` HOSTS' COPY** — eleven files besides the
  two this change moves (`TestRunsView`, `DefectsView`, `CasesView`,
  `MilestonesView`, `StorageView`, `MetricHistoryPanel`, `DetectorsSection`,
  `DetectionPolicyForm`, `ResultDefectLinks`, `CustomPatternsSection`,
  `UnassignedRunsLane`): each keeps the copy it shows today; the
  kind is theirs in a follower change (queued), never this delta's law.
- **`TorResourceState`'s copy** (it never wore the key hint), the toast
  lines (`failText`), the inline one-liners (`errorLine`), and every
  other error state that passes a server guidance through.
- **THE VERSION GOLDENS** (`testdata/apiversion/`): they carry no mint
  step, so nothing regenerates there.

## The acceptance (A4: behaviour, never mechanics)

### Item 6

| # | the pin | where | reds when |
|---|---|---|---|
| P1 | the admin mint answers 201 with `data.token` and the top-level `token`, the same non-empty `tor_` value; `data` without `token` equals the record the key read answers for `data.id` on every field but `prefix` (empty in the mint answer today) | Go: `internal/server`, a new `it_key_mint_envelope_test.go` | `data.token` absent or another value; the top-level `token` absent |
| P2 | shown once: after either mint, the key list, the key read, the token list and the audit rows (`key.create`, `pat.mint`) carry no key named `token` at any depth | the same file | a `token` field on the record (the list or the read carries it); a token in an audit row |
| P3 | the personal token mint answers the same shape: `data.token` equals the top-level `token` | the same file | the PAT route left on the old shape |
| P4 | the artifact: `KeyCreated.data` is `KeyView` plus `token`; the top-level `token` carries `deprecated: true` and the date in its description; both routes' descriptions name `data.token`; the committed artifact and the dated docs copy byte-identical | Go: the same file's read of `OpenAPIv1()`; `TestOpenAPIGolden`; `…DocsMatch` | the artifact not recut (the golden), or recut without `data.token` under `KeyCreated` |
| P-docs | the key-mint guide's example shows `data.token` and the top-level `token` with one value and its sentence names `data.token`; the API page's credential section says which to read | review by grep (`data.token` in both pages); the strict docs build | the example or the sentence still on the old shape |

| # | the mutant | reds |
|---|---|---|
| M1 | `data.token` not written (the bare record as `data`) | P1, P3 |
| M2 | `data.token` written with another value (the prefix) | P1's equality |
| M3 | the token placed on `KeyRecord` itself | P2 |
| M4 | the top-level `token` removed now | P1, P3 (kept for this release) |
| M5 | the artifact not recut; M5b the schema recut without `data.token` | P4 (the golden; the artifact read) |
| M6 | the PAT handler left behind | P3 |

### Item 7

| # | the pin | where | reds when |
|---|---|---|---|
| P5 | the kind test: 0 → `network`; 401 and 403 → `auth`; 500, 502, 503 → `server`; 400, 404, 409 → `client`; null, a string, a plain `Error`, a non-numeric status → `unknown` | vitest: `web/tests/errorText.spec.ts` (the unit spec that reads the copy) | a kind answers another |
| P6 | the copy by kind for `Projects unavailable`: network and auth keep today's hint; a 500 reads `server error (500)` with the quote-the-id hint and no API key hint; a 503 without an id keeps the server's guidance; a 502 with the client's fallback message and no guidance reads the fallback hint verbatim ("Retry in a moment. If the error stays, report it to whoever runs this Testorama."); a plain `Error('boom')` (no status) reads `Projects unavailable: boom` with NO hint; a 500 carrying both an id and a guidance reads the id's hint, never the guidance; a 404 keeps its own message and guidance; no path names the API key for a 5xx | the same spec | the hint restored on 5xx; a kind's copy swapped; the fallback dropped; the unknown kind dressed in today's hint; the precedence flipped |
| P7 | the id as sent: read from the real sentence, returned untouched (`4895250ed57b`); a 503's message, a proxy's fallback message and a 403's give none | the same spec | the id re-cut or re-cased; the extraction dropped |
| P8 | the primitive: with `correlationId` the alert renders "Correlation id" and the id in `.tor-mono.tor-nums`, its `title` the same string, between the title and the hint; without it no such line | vitest: a new `web/tests/ui/torErrorState.spec.ts` | the id cut or re-cased; the `title` dropped; a line without the prop |
| P9 | the views: the projects list under a 500 (the real sentence) renders `Projects unavailable: server error (500)`, the id line, the quote hint and NO "API key"; under a 403 and under a network failure the key hint stays | vitest: `projectsListAnatomy.spec.ts` (DashboardView), `spaceLanding.spec.ts` (SpaceView) | the kind test inverted (the 500 wears the key hint); the hint restored; the literal hint left in a view |
| P10 | the journey cell `error-copy-by-kind.e2e.ts`: `/api/v1/projects` routed to a 500 with a fixed id, on BOTH routes — `/projects` and a space's landing (a space with members) — at 390 and 1440, light and dark: the error state reads the title, the id and the quote hint, and no "API key"; eight screenshots, the UI review's after-pair for the two routes; the guard's list is retired after each read | Playwright: `web/tests/journey/` | as P9, in a real browser, on either route |
| P11 | the sentence at the writers, three legs: the ONE error writer with an opaque error (the recorder) answers 500, `error` `internal`, a message matching `internal error; quote correlation id <id> when reporting this` (an alphanumeric id); the project list forced to an internal error on the real route answers the same sentence (the query writer); an upload (`POST /api/v1/projects/{p}/uploads`) forced to an internal error on the same broken-schema server answers the same sentence (the ingest writer) | Go: a new `internal/server/it_error_contract_test.go` | a writer's sentence reworded — the leg on that writer |

| # | the mutant | reds |
|---|---|---|
| M7 | the kind test inverted (`>= 500` read as `< 500`) | P5; P9's and P10's 500 legs wear the key hint |
| M8 | the hint restored on 5xx (the server kind answers today's hint) | P6, P9, P10 |
| M8b | the fallback hint dropped (a 5xx with no id and no guidance answers an empty hint) | P6's 502 leg |
| M8c | the `unknown` kind dressed in today's hint | P6's plain-`Error` leg |
| M8d | the precedence flipped (the guidance wins over the id's sentence) | P6's both leg |
| M9 | the id re-cut or re-cased on the client | P7, P9, P10 |
| M10 | the extraction dropped (no id ever) | P7, P9's id line, P10 |
| M11 | the primitive drops the `title` | P8 |
| M12 | a writer's sentence reworded on the server, in whichever of the three writers | P11's leg on that writer |

## Queued (returned to the master, not absorbed)

- **THE CORRELATION ID AS A WIRE FIELD.** The right contract is
  `correlationId` beside `message` on the error envelope, read first by
  the client with the sentence as its fallback. Its three writers live in
  `internal/server/server.go`, `internal/query/service.go` and
  `internal/ingest/service.go`; the second is the P0 lane's (`fix-pg-s3-blockers`)
  this train, and it is the writer of the reported project-list 500 — a field on two of three writers
  would miss the user's own case — so the field is the next change on this surface, never a
  fold into this one. This release's pins (P7, P11) stay green under it.
- **THE KIND ON THE OTHER `TorErrorState` HOSTS** — a follower change:
  the eleven files the projects list is not (named under "What does NOT
  change") keep the copy they show today, so a 500 there
  echoes the opaque sentence with no id line and a network failure
  wears no API key hint; they owe the kind, the id line and the
  no-key-hint law to the same helper in their own change, under this
  delta's sentence ("owes the kind in its own change").
- **THE TOP-LEVEL `token`'S REMOVAL**, the first release cut on or after
  2027-02-15: its own change deletes the field, the artifact's line, the
  docs' sentence and this change's "both fields" legs (P1, P3, P4), and
  moves both reference readers to `data.token` — the web's `MyTokens.vue` and the CLI's `patWire` (`internal/commands/full/login.go`, `testo login` with a PAT name).
- **THE AUTH PAGE'S LINE** (the sibling's page): in the lane's report.

## The gates this spec owes (evidence under `/home/tobias/.tmp-ci/key-error-logs/`)

The rooted assembler `build-deltas.py --check --root` rc 0, 0 lost
words; `openspec validate fix-alpha3-key-and-error-contract --strict`;
`bash scripts/check-vocabulary.sh` (and the same grep over the change's
own untracked files); `./devtool typos`; the design 400 lines or fewer;
the design system laws respected (the primitive's new prop is optional:
no law's corpus moves — `designSystemLaw.spec.ts` names no
`TorErrorState` prop). The UI review is owed (A18): the after-pair is
P10's eight screenshots over the two routes plus the styleguide section's
four, the before-pair the same twelve cells on a build of `main`, every
pair in the lane's manifest with its axe read (design §6).
