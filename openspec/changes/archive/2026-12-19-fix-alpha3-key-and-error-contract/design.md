# Design: fix-alpha3-key-and-error-contract

Two items, two sections, one zone map (§5). Every fact below was read on
`main` at `a65e02b2`; the probes and the reads are under
`/home/tobias/.tmp-ci/key-error-logs/` (`40-openapi-facts.out`,
`30-journey-grep.out`, `probes/10-embed-probe.out`,
`probes/20-correlation-regex.out`).

## 1. The facts, as the tree holds them

- **Two mint routes, one schema.** `handleKeyCreate` (`routes_admin.go`)
  and `handlePATMint` (`routes_users.go`) both answer
  `map[string]any{"data": rec, "token": token}` with 201, and the route
  table documents both under `KeyCreated`: `data` is `$ref KeyView`, the
  top-level `token` "shown once; store it now". Nothing else on the
  plane puts a SECRET beside `data` (metadata sits
  beside it: `MilestoneView.aliases`, the list envelopes' `page` and `links`).
- **The record is a plain struct.** `auth.KeyRecord` carries id, org,
  name, prefix, projects, scopes, pin, expiry, revoked, creator, stamps
  and version, and no `MarshalJSON`; the list and the read answer it as
  `data` verbatim; the audit row's `After` is a hand-built map.
- **The artifact has two committed copies** that must stay byte-identical:
  `api/openapi-v1.json` and `docs-site/static/openapi-specs/2026-11-09.json`
  (`TestOpenAPIGolden` and `…DocsMatch`). The version goldens under
  `internal/server/testdata/apiversion/` carry no mint step.
- **The docs.** The key-mint guide is `set-up-for-your-team.md` §3 (the
  curl example shows `token` beside `data`, and "The `token` value
  appears exactly once"); the API page's credential table is
  `developers/api.md` "Get a credential"; the Authentication page
  (`self-hosting/auth.md`) names the PAT route in one sentence and is
  the sibling change's this train.
- **The error copy.** The hint "Check the server is reachable and your
  API key is valid (Settings)." is a literal on exactly two error states:
  `SpaceView` and `DashboardView`, both `:message="\`Projects
  unavailable: ${projects.error}\`"`. The projects store flattens the
  throw to its message (`error: '' as string`); nothing else reads
  `projects.error`. The ONE error-copy helper (`web/src/lib/errorText.ts`:
  `errorText`, `failText`, `errorLine`, `errorStatus`) already reads the
  status duck-typed (0 for a network failure); its unit spec is
  `web/tests/errorText.spec.ts`. `TorErrorState` takes `message` and
  `guidance`, strings, and has no spec of its own. No journey cell names
  the old grammar (`30-journey-grep.out`: zero hits).
- **The correlation id is prose.** The error envelope is `status`,
  `error`, `message`, `guidance`, `batchId`; no field carries the id. The
  three opaque-500 writers — `writeErr` (`server.go`), `internalQ`
  (`query/service.go`), the ingest internal writer (`ingest/service.go`)
  — each mint `ids.New()[:12]` (twelve lowercase hex of a 32-hex random
  id), log it under `correlationId`, and answer ONE sentence: `internal
  error; quote correlation id <id> when reporting this`. No test pins it.
  A proxy's 5xx reaches the client as a non-JSON body: code `http-502`,
  message "Request failed with status 502", no id.

## 2. Item 6 — the mint answer carries the token under `data`

THE SHAPE. Both mint routes answer `data` as THE RECORD PLUS `token`: an
anonymous embedding of the record with one added field
(`struct { *auth.KeyRecord; Token string \`json:"token"\` }`), so every
`KeyView` field keeps its name and place and `token` sits beside them.
Measured (`probes/10-embed-probe.out`): `encoding/json` flattens the
embedded record and carries the token under `data`; the record marshalled
alone — the list, the read, the audit's map — carries no token. The
top-level `token` is the same string.

WHY NOT A FIELD ON `KeyRecord`: the record is what the list, the read and
every other reader marshal; a token field there is one forgotten
`json:"-"` from leaking every key's plaintext. The type stays as it is;
the envelope is the only place the token exists (P2's mutant M3 is this
mistake).

WHY THE PAT ROUTE MOVES TOO: the two routes answer one schema; an
`KeyCreated` with `data.token` for one route and without it for the
other is two schemas for one shape, and the user's complaint — the token
where nothing else puts it — is true of both. One handler line each
(M6).

THE DATED REMOVAL. The top-level `token` is kept for this release and
goes in the first release cut on or after 2027-02-15, by its own change.
A sunset date, as deprecated versions carry one (`api-platform`,
Deprecation signaling) rather than the operation flag's release-based
rule: alpha releases follow no schedule a client can plan on, and
2027-02-15 gives the alpha.3 readers — the reporting install among them —
a full cycle to move their scripts.
Under the API's compatibility law (`docs-site/docs/developers/api.md`
"Versioning": additive changes never bump; the `api-platform` fixture
gate's alpha amendment: while there is no customer a breaking change
lands in every version under review, from the first customer it cuts a
dated version) the removal is a breaking change and lands as that law
says on its day. Until then the artifact marks the field:
`"deprecated": true` (Schema Object's own flag — the house emitter
already writes it at the operation level) with the date in the
description. The removal change's pin reads that flag's absence.

THE ARTIFACT. In `openapi.go`: `KeyCreated.data` becomes
`{"allOf": [ref("KeyView"), obj(…, {"token": str(…)}, "token")]}`
(`allOf` has its precedent at `HistoryList.data`); the top-level `token`
is a `deprecated` string naming the date and `data.token`; the two
routes' `Desc` say "the plaintext token returns exactly once, as
`data.token` (the top-level `token` is the same value, deprecated)". The
recut is `dev openapi` (the `just openapi` recipe) then
`cp api/openapi-v1.json docs-site/static/openapi-specs/2026-11-09.json`
(the cut-date law); the review reads the diff: exactly the change's
lines, nothing else (the amendment's scenario). `deprecated` needs one
small emitter helper beside `str()`.

THE DOCS. The key-mint guide's example gains the token inside `data`
and its sentence names `data.token` as the field to read and the date of
the other; the API page's credential section gains the same two
sentences after its table. The Authentication page's line is written in
the lane's report for the master to fold (tasks 1.7).

THE WEB'S TYPE. `web/src/api/types.ts`: `PatMintResult.data` is
`PatToken & { token: string }` and its comment names both fields;
`MyTokens.vue` and the CLI's `patWire` (`internal/commands/full/login.go`)
keep reading the top-level `token` (the removal change moves both).
No pixel moves for this item.

## 3. Item 7 — the error copy is by failure kind

THE KIND TEST, in `errorText.ts` (lib never imports the api layer: the
read stays duck-typed on `errorStatus`):

| `failureKind(err)` | when |
|---|---|
| `network` | status 0 (the client's own unreachable answer) |
| `auth` | 401, 403 |
| `server` | 500 and up (502, 503, 599 alike) |
| `client` | any other 4xx |
| `unknown` | no numeric status: a string, a plain `Error`, null |

THE COPY, composed by one helper, `loadFailureCopy(err, what)` (the
implementer may name it otherwise; the pins name the behaviour), answering
`{ message, guidance?, correlationId? }` — `TorErrorState`'s props:

| kind | the title | the id line | the hint |
|---|---|---|---|
| network | `Projects unavailable: Testorama is unreachable` | none | today's, verbatim |
| auth | `Projects unavailable: <the server's message>` | none | today's, verbatim |
| server | `Projects unavailable: server error (<status>)` | the id, when the message carries one | with an id: "Quote the correlation id when reporting this."; without one: the server's own guidance, else "Retry in a moment. If the error stays, report it to whoever runs this Testorama." |
| client | `Projects unavailable: <the server's message>` | none | the server's own guidance, when it sent one |
| unknown | `Projects unavailable: <the message>` | none | none |

THE RULINGS BEHIND THE TABLE:
- **"server error", once, for every 5xx** — the user's words. The status
  rides in parentheses because a proxy's 502 carries no id and the title
  is then the only thing that says which error it was. The opaque
  sentence is not echoed: "quote correlation id … when reporting this" is
  an instruction the UI now carries itself.
- **A 503 keeps its guidance.** `storage-busy` and `keys-unavailable`
  answer 503 with a `guidance` of their own and no id; "what to do next"
  is never dropped (the helper's standing law). With an id AND a guidance
  (no writer does today) the id's sentence wins.
- **A 403 keeps today's hint**, as the brief rules, and the server's
  message names the missing scope; `App.vue` still routes a 401 to
  Settings once.
- **A 4xx's own guidance** replaces the literal hint: a 404's "no such
  project" never needed a key hint.

THE CORRELATION ID, AS SENT. `correlationIdOf(err)` reads the message
for `/correlation id ([0-9A-Za-z]{8,64})\b/` and returns the capture
untouched — twelve lowercase hex today; the grammar tolerant of length
and case so a server change of id format loses nothing (measured on the
three writers' sentence, a 503's, a proxy's and a 403's:
`probes/20-correlation-regex.out`). THE DISPLAY LAW: the id is the
server's LOG KEY, what a reader quotes to find the line — so it is shown
WHOLE and as sent: never shortened, never re-cased, never re-cast into
`XXX-<last 7>` (the entity-id registry stays the citable kinds: a
re-cut id cannot be grepped, `web/styleguide/TorEntityId.md`'s "Sessions and tokens are not
entities" is the same ruling). The id type is the law's: mono,
tabular, one line, never below `--tor-text-min`, `title` the same
string. No copy affordance is added (the clipboard laws are not widened
here).

WHY THE SENTENCE AND NOT A FIELD: the wire field is the right contract
and is queued (proposal). One of its writers (`internalQ`,
`internal/query/service.go`) is the P0 lane's file this train — and the writer of the reported 500; a fold here would put two lanes on one file.
The sentence is
pinned at BOTH ends instead — P11 at each of the three writers, P7 at
the reader — so a reword on either side reds a test before a reader
loses an id.

THE PRIMITIVE. `TorErrorState` gains `correlationId?: string`; set, it
renders between the title and the hint one line, `Correlation id` and
the id in `.tor-mono.tor-nums` with `:title="correlationId"`, inside the
`role="alert"` region; unset, the template is as before. The styleguide
section shows it; the chapter's API table gains the row.

THE VIEWS. `stores/projects.ts` keeps the thrown value (`error: null as
unknown`; `v-else-if="projects.error"` reads as truthy as before); the
two views derive the copy through the helper and pass `message`,
`guidance` and `correlation-id`; the literal hint leaves both files.
`DashboardView`'s `what` and `SpaceView`'s are the same words. The helper
is general; this change wires it to these two states alone — the only
two that wore the literal hint — and the eleven other `TorErrorState`
hosts keep the copy they show today for a follower change (proposal,
queued): the delta's law is the projects list's, not theirs yet.

## 4. The pins and their mutants

The tables are the proposal's (P1 to P11, M1 to M12 and M8b to M8d). The
readings:
- P1 to P3 read the mint answers through the real server (`authEnv`'s
  `admin`/`call` helpers stand); P2 walks every answer recursively for a
  key named `token`.
- P4 reads `OpenAPIv1()` for the schema and both descriptions; the
  golden and the docs-match tests stay the byte pins.
- P11, three legs: the ONE writer with an opaque error is read through
  `httptest.NewRecorder` on the server (an internal test); the project
  list's internal error and an upload's are forced on their real routes
  of one broken-schema server (the road is the implementer's: a schema
  the queries refuse), reaching the query writer and the ingest writer;
  M12 reds whichever writer is reworded.
- P5 to P7 in `errorText.spec.ts` use `ApiError` as the standing cells
  do; P8 mounts the primitive; P9 mounts the views with the api module
  stubbed to reject (`projectsListAnatomy.spec.ts`'s harness); P10 routes
  the one request and retires the guard's list after the read, as
  `fetchGuard.e2e.ts`'s controls do.
- Every mutant is applied alone, its red lines recorded in the handoff.

## 5. The zone

ITEM 6: `internal/server/routes_admin.go` (`handleKeyCreate`'s answer
line and its comment); `internal/server/routes_users.go`
(`handlePATMint`'s answer line); `internal/server/openapi.go` (the
`KeyCreated` schema, the two routes' `Desc`, the `deprecated` string
helper); `api/openapi-v1.json` and
`docs-site/static/openapi-specs/2026-11-09.json` (the recut);
`internal/server/it_key_mint_envelope_test.go` (new);
`docs-site/docs/self-hosting/set-up-for-your-team.md`;
`docs-site/docs/developers/api.md`; `web/src/api/types.ts`.

ITEM 7: `web/src/lib/errorText.ts`; `web/src/components/ui/TorErrorState.vue`;
`web/src/views/styleguide/sections/TorErrorState.vue`;
`web/styleguide/TorErrorState.md`; `web/src/stores/projects.ts`;
`web/src/views/DashboardView.vue`; `web/src/views/SpaceView.vue`;
`web/tests/errorText.spec.ts`; `web/tests/ui/torErrorState.spec.ts`
(new); `web/tests/projectsListAnatomy.spec.ts`;
`web/tests/spaceLanding.spec.ts`; `web/tests/journey/error-copy-by-kind.e2e.ts`
(new); `internal/server/it_error_contract_test.go` (new).

OUT OF THE ZONE, named: `docs-site/docs/self-hosting/auth.md` (the
sibling's; the line travels in the report); `internal/auth/store.go`
(the record gains nothing); `web/src/components/preferences/MyTokens.vue`;
`internal/server/middleware_compress.go` (both mint routes are already
off compression); `internal/server/server.go`, `internal/query/service.go`,
`internal/ingest/service.go` (the three writers' bodies; the second is the P0 lane's;
P11 reads them, edits none); the other `TorErrorState` hosts (eleven
files, the follower change's — `TestRunsView`, `DefectsView`, `CasesView`,
`MilestonesView`, `StorageView`, `MetricHistoryPanel`, `DetectorsSection`,
`DetectionPolicyForm`, `ResultDefectLinks`, `CustomPatternsSection`,
`UnassignedRunsLane`); `web/src/api/client.ts` (the `ApiError`
shape is unchanged); `TorResourceState.vue`; the version goldens.

## 6. The evidence pairs (A18)

The change moves pixels on three surfaces: the projects list's error
state at `/projects`, the space landing's at `/spaces/{id}`, and the
styleguide's `TorErrorState` section (a permanent new state, the one with
an id, that the design system's readers will copy). No rig exists this
train (`openspec/changes/` carries no `add-ui-evidence-rig`), so the
manifest is the lane's own, under the logs dir.

- THE TWO ROUTES: P10 stages the 500 on `/api/v1/projects` (the id
  `4895250ed57b`) on both routes — a space with members for the landing
  — at 390 and 1440, light and dark: eight after-shots
  (`test.info().outputPath(...)`, the battery's own pattern:
  `switcher-overflow-tab.e2e.ts`); the before-pair is the same eight
  cells on a build of `main` `a65e02b2`.
- THE STYLEGUIDE SECTION: the section element
  (`[data-testid="sg-section-tor-error-state"]`, the target
  `styleguide.vis.ts` gives every section — the suite's own `prepare`
  recipe: the theme by `?sg-theme=`, the 390 frame by `sg-frame=390`,
  the viewport fitted to the pane), a before/after pair in both themes
  and both tiers (desktop 1440 and the phone 390): four and four. The
  section is not in the suite's `SECTIONS`, so no committed baseline
  moves; its joining the suite is a follower's line, not this change's.
- THE MANIFEST (`evidence-manifest.md` under the logs dir): every pair
  by file, each with its axe read of the alert and the id line's
  computed sizes (font-size, family, the `title` string).

The before build is the demo's recipe by its own steps, the install
left out, under the compile slot; its server is started in the
background, its pid recorded, and both builds' servers are the lane's to
stop (the exe-checked stop).
