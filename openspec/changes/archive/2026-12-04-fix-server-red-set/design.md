# Design: three server reds, three readers

Source: the owner's ruling of 2026-12-03, proposal 4, verbatim
(`openspec/FOLLOWUPS.md`, `## THE OWNER RULED "YES" TO FULL WIDTH
(2026-12-03, 09:40)`, item 4):

> 4. THE THREE SERVER REDS OLDER THAN THE SESSION get one small spec,
> `fix-server-red-set`: the rebind sweep's reader learns its three shapes
> (a hoisted const, a pass-through parameter, a lowercase struct-field
> rebind) and walks every same-named declaration; the UI-paths pin stops
> catching assertion strings in the styleguide fixtures and the golden
> gains `DELETE /api/v1/projects/*/grouping-presets` (or the web's call
> is ruled); the suggestion-occurrences test is made deterministic (red
> at 9c9aa34a, green at 8e500eb7, red again).

The lines cited are this lane's reading at `7e4113e8`, re-read by task
1; each red was read once (`$HOME/.tmp-ci/srs-logs/red-s{1,2,3}.log`).

## 1. Context: the three reds, read on the tree

### 1.1 R-S1: the rebind sweep

THE RED (`red-s1.log`): `it_postgres_rebind_sweep_test.go:596: rebind
sweep: 5 un-rebound placeholder query site(s) in internal/triage`, the
five: `fpolicy_read.go:268` and `:270`, `jsdetector_service.go:166`,
`:170`, `:174`, each "is dynamic (*ast.Ident / *ast.CallExpr), not
Rebind-wrapped"; the other eighteen packages read zero. THE LEDGER'S
RULING (2026-12-03 04:25, verbatim): "NONE of the
five sites is a Postgres hazard; the text reaching the driver is rebound
or placeholder-free at every one; the sweep's reader misses three shapes
(a hoisted const `fpProjectPolicyProbe`; a pass-through adapter's
parameter whose one caller rebinds through helpers; the rebind func as a
struct field `t.rebind(q)`), and the sibling `:178` is hidden by the
walker's name-keyed dedup." RE-READ HERE:

- `fpProjectPolicyProbe` (`fpolicy_read.go:264`) is the package const
  `SELECT value FROM project_settings WHERE 0 = 1`: no placeholder.
  `fpProjectLayerRemoved.QueryRowContext` (`:266`) returns it through
  `q.q.QueryRowContext(ctx, fpProjectPolicyProbe)` at `:268` when
  `fpIsProjectPolicyRead` matches, else forwards `query` at `:270`.
- The forwarder's one in-package construction is `fpolicy_read.go:360`
  (`fpProjectLayerRemoved{q: q}` into `fpCfgFor`, `fpolicy.go:609`),
  whose helpers call `q.QueryRowContext(ctx, rebind(<literal>), ...)`
  with `rebind` fed `s.db.Rebind` (`projectScopeTx` `:524`,
  `projectFingerprintPolicy` `:463`, `orgFingerprintPolicyTx` `:541`,
  `spaceFingerprintPolicyTx` `:566`): every text reaching `query` is
  rebound before it is passed.
- `jsTxQ` (`jsdetector_service.go:160` to `:179`) is the sqlc DBTX
  adapter over a transaction: its four methods forward
  `t.rebind(q)`, the struct field `rebind func(string) string`, set to
  `s.db.Rebind` at every construction (`:685`, `:788`, `:882`, `:1539`).

THE READER'S GAPS (`it_postgres_rebind_sweep_test.go`):

1. `rebindSweepFoldLiteral` folds a string literal and a literal
   concatenation; an identifier naming a package const reads "dynamic".
2. Shape (b)'s selector arm accepts `Sel.Name == "Rebind"` alone; the
   threaded func by its lowercase name is accepted as an IDENT
   (`fn2.Name == "rebind"`) but not as a selector (`t.rebind(q)`).
3. The pass-through: `fpProjectLayerRemoved.QueryRowContext`'s `query`
   is the function's own parameter, forwarded unmodified. Parameter
   proof (`rebindSweepProveParams`) never reaches it: the method's name
   is exported (never proven, `:328`) and duplicated.
4. THE DEDUP: pass 1a keeps the FIRST `FuncDecl` per name
   (`funcs[fn.name] = fn`, later ones `dupNames`); pass 1b and pass 3
   skip a declaration whose body is not the registered one
   (`fn.body != fd.Body`, `:447` and `:482`). `QueryRowContext` is
   declared twice in `internal/triage` (`fpolicy_read.go:266` on
   `fpProjectLayerRemoved`, `jsdetector_service.go:177` on `jsTxQ`);
   `os.ReadDir` lists by name, so `fpolicy_read.go` registers first and
   `jsTxQ`'s site `:178` is never judged.

THE CENSUS (go/parser instruments, the drafter's and the review's): the
dedup hides EIGHT sites in four packages, every one `Rebind`-wrapped:
`jsTxQ.QueryRowContext` (triage); `SessionStore.Authenticate`, `.List`
(auth); `Vars.Delete` (config); `TokenStore.Mint` (two), `.Revoke`,
`.Verify` (plugin). F4 judges all eight and they read clean. The three
new shapes match no site outside the triage six.

### 1.2 R-S3: the UI-paths pin

THE RED (`red-s3.log`): four lines at `it_ui_paths_golden_test.go:829`:
`UI path not in golden: DELETE /api/v1/projects/*/grouping-presets
(lib/groupingPresets.ts:21 near `/api/v1/projects/${encodeURIComponent(project)}/grouping-presets`)`
and three `GET /api/v1/login (views/styleguide/fixtures.ts:79 / :132 /
:171)`.

THE ROUTE TABLE AND THE GOLDEN (the brief's conditional, read): the
route EXISTS (`openapi.go`'s `{Method: "DELETE", Path:
"/api/v1/projects/{project}/grouping-presets/{id}"}`, mounted by
`routesGroupingPresets`, wired from `server.go`) and the golden CARRIES
it (`api/openapi-v1.json:23018`, the `{id}` shape with `delete` and
`patch`; the collection at `:22920` with `get` and `post`). The web's
DELETE is the five-segment shape: `deleteGroupingPreset`
(`groupingPresets.ts:76`) calls `` `${base(project)}/${encodeURIComponent(id)}` ``.
So the web calls no route the server lacks and the golden lacks nothing:
the ruling's "the golden gains `DELETE .../grouping-presets`" resolves to
"it already carries the route the web calls"; no product item; nothing
to regenerate (`TestOpenAPIGolden` pins the golden to the table).

THE FINDING'S CAUSE (the pin's own extraction half, run alone over the
file): the reader emits exactly ONE use from `groupingPresets.ts`, that
line, the `base` helper's literal: a path CONSTANT outside every
bracket (absolute bracket depth 0). `usesFromTokens`
resolves a literal's verb by a forward walk bounded only by a
depth-negative closer, the next `/api/v1`-bearing literal, or 400 tokens;
the arrow body ENDS at the literal, so nothing closes it: the walk runs
on through the module's following functions, each `method: 'VERB'` it
meets overwriting the last; the last in range is `deleteGroupingPreset`'s
DELETE. FOUR such depth-0 helpers exist in `web/src`
(`api/detectionPolicy.ts:25`, `api/detectors.ts:40`,
`components/report/resultDoc.ts:54`, this one); three pass today by the
accident of the last verb in range (GET, POST, GET, each in the golden
for its shape). The four real call sites (`:29`, `:38`, `:58`, `:76`) are
invisible: their `/api/v1` sits inside `base(...)`, and `templateShapes`
reads "/api/v1 only inside an interpolation" as no use (section 4).

THE SECOND FINDING: the literal filter is `strings.Contains(tk.text,
"/api/v1")` and `templateShapes` anchors at the FIRST `/api/v1` wherever
it sits, so a failing test's TITLE specimen (`'AssertionError: expected
200, got 502 on /api/v1/login'`) reads as a request. THE CENSUS over the
304 `/api/v1` literal tokens the reader sees in `web/src`: 297 carry it at
the literal's start, 2 right after an interpolation (the base-URL case
`templateShapes` already names), 5 elsewhere (the 3 fixture strings, which
carry 3 uses, and 2 inert lexer artifacts that carry none).

### 1.3 R-S2: the suggestion-occurrences pin

THE RED (`red-s2.log`): `it_defectview_v2_test.go:208: total = 1, want 2
(the near-miss is another suggestion)`, the test alone in 10.7 s.

THE PATH: three uploads, each its own HTTP request and transaction
(`commitBatch` emits `result.ingested` inside it,
`internal/ingest/service.go:2121`). `Consumer.pollOnce` tails the outbox
(`ORDER BY id LIMIT 500`) and `processResult` handles EACH event in its
own transaction (`tx.Commit()` per event). `v2OpenSugg` waits, through
`eventually` (a 30 ms poll), only for the suggestion to EXIST, which the
FIRST event's commit makes true; the feed is then read at once. The
second same-shape result's attach commits later (the next event of the
same batch, or the next 40 ms poll): the queue poll lands between the
two commits, `total = 1`.

THE CAUSE RULED: A WAIT, not a product divergence, a seed or a clock.
THE EVIDENCE: red at `9c9aa34a`, green at `8e500eb7`, red again, and
`git diff --name-only 9c9aa34a 8e500eb7` names no `.go` file (the ledger
entry `f873e8e4` and the openspec fold `8e500eb7`, five `.md` files).
Identical code reads red then green: a deterministic divergence cannot;
a race can. Not a seed: no random source is on the attach path. Not a
clock: `processResult` reads the result's message, trace, stable key and
full name; the fingerprint consumes none of the time. The grouping is
sound: the green runs and the near-miss's own row prove it.

## 2. THE RULINGS

### R1 The sweep's reader: three shapes, every declaration, a vacuity guard

Behaviour first (A4). WHAT THE PIN PROVES after the change: every
placeholder-bearing SQL call site in the nineteen swept packages is
Rebound or placeholder-free by construction, the three shapes below
recognized as the construction they are; every same-named declaration is
judged; and the sweep refuses to pass when its walk skipped a site. The
finding list reads ZERO on every package; the floors stand.

F1. THE HOISTED CONST. Pass 1a registers every file-level `const` whose
value `rebindSweepFoldLiteral` folds (a string literal, a literal
concatenation, a const block's specs); in pass 3 an `*ast.Ident` naming
one is judged as its TEXT through Shape (c)'s EXISTING arms, never a new
arm: no `?` is clean, a `?` is the "literal carries a placeholder"
violation, as the inline literal beside it would be. The one code path
is the mutant answer: a const cannot be judged looser than the literal
it abbreviates; an identifier that resolves to a parameter or local of
the same name is not the const. `fpProjectPolicyProbe` reads clean.

F2. THE REBIND FUNC BY NAME, AS A SELECTOR TOO. Shape (b)'s selector arm
accepts `Sel.Name == "rebind"` beside `"Rebind"`: the name the ident arm
already accepts, held here in a struct field (`jsTxQ.rebind`). The four
`jsTxQ` sites read clean.

F3. THE PASS-THROUGH FORWARDER (a new shape, (d)). A site is a
pass-through when its query expression is an `*ast.Ident` naming the
ENCLOSING function's own parameter AND the exec method's name equals the
enclosing function's name AND the receiver's type is unexported (an
exported type's forwarder stays dirty): the DBTX adapter shape
(`func (x T) QueryRowContext(ctx, query string, args ...any) *sql.Row {
return x.inner.QueryRowContext(ctx, query, args...) }`). THE LAW: the
text is the CALLER's and the Rebind obligation is judged at the
callers, each an SQL site of its own (`q.QueryRowContext(ctx, X, ...)`
is judged at its own site wherever it stands, in this package's sweep or
its own package's; every SQL-executing internal package is swept). The
walker counts the shape (`passThrough[enclosing]++`, a tally beside
`pinSites`); any other dynamic expression stays dirty.
`fpolicy_read.go:270` reads clean under (d); an adapter that REBINDS
(`jsTxQ`) is clean by F2, not here.

F4. EVERY SAME-NAMED DECLARATION IS JUDGED. `funcs` holds a SLICE per
name; pass 1b attributes a call site to the declaration whose body is
the enclosing one, pass 3 judges EVERY declaration's body. The
ambiguity law stays where it belongs: `rebindSweepProveParams` never
proves a parameter of a duplicated name (a call by name cannot say which
declaration it reaches), so the forwarder's `query` is clean by F3
alone and the fixpoint reads as before.

F5. THE VACUITY GUARD. Pass 1a counts, per package, the SQL exec sites inside EVERY parsed
`FuncDecl` body, whatever the registry's keying (`registered`);
pass 3's `judged` must equal it after the walk, else red: "the WALK skipped N
site(s): a declaration the registry counted and the judgment never
reached". One predicate decides a site for both counts (the exec-name
and argument test pass 3 applies today), so the guard cannot drift from
the judgment. This is the test-strategy law ("An oracle that can skip,
or walk nothing, SHALL refuse to pass silently") made a count.

THE MUTANTS, each red where R1 says and the sweep the pin that sees it:

- M1, F1 removed (consts not registered): `fpolicy_read.go:268` red,
  "is dynamic (*ast.Ident)".
- M2, F2 removed: `jsdetector_service.go:166`, `:170`, `:174` AND `:178`
  red (four, since F4 judges the sibling), "is dynamic (*ast.CallExpr)".
- M3, F3 removed: `fpolicy_read.go:270` red.
- M4, F4 reverted (the first declaration per name judged, F1 to F3 and
  F5 in place): the findings read zero and `:178` is hidden; the
  VACUITY GUARD reds, `registered` above `judged` by 1 on triage, 2 on
  auth, 1 on config and 4 on plugin, naming the skipped sites. Without
  F5 this mutant passes silently: that is why F5 is in the change.

`rebindSweepPins` and the `dynAllow` lists are unchanged: no entry is added
(the ruling is a reader that learns, not a list that grows).

### R2 The occurrences pin waits for the feed it reads

Behaviour first. WHAT THE PIN PROVES after the change: a suggestion
aggregating two same-shape results serves an occurrence feed whose
`page.total` is 2, whose `limit=1` pages through the served `links.next`
to a final page with no further cursor, whose rows carry the run and
case fields, and whose bad order and stale cursor refuse 400; the
precondition (one suggestion, two occurrences) is WAITED FOR, bounded.

THE FIX: in `TestDefectV2SuggestionOccurrences`, after `v2OpenSugg`
returns the suggestion, the pin waits for the near-miss's OWN open
suggestion (`v2OpenSugg(t, e, "testOther")`), then `eventually` polls
`GET /api/v1/projects/proj/triage/queue/<id>/occurrences?limit=1` until
`page.total == 2` ("the suggestion feed to total 2"): all three events
processed in either order, an over-merge red by name; the assertions that
follow are unchanged and still assert the total. A product that never
attaches the second result fails the wait at `eventually`'s 8 s bound
with the wait's own message, so the wait cannot hide a divergence: it
can only red later and by name. `v2OpenSugg` is unchanged: its two other
users (`TestDefectV2ConfirmIntoTarget`, `TestDefectV2SubjectActivity`)
confirm a one-result suggestion. NO PRODUCT FILE: the consumer's
one-transaction-per-event law (`processResult`), its at-least-once
cursor and the matcher read as designed; the pin's wait was the defect.

SET ASIDE: either wait ALONE. The near-miss wait proves the second attach
only if the tailer's order were absolute, and two transactions in one
millisecond order by nonce (`ids.go`'s `NewEvent`, `EventSequencer`); the
total wait passes at 2 before an over-merged third attach.

THE MUTANTS:

- M1, both waits removed: today's red, `total = 1, want 2 (the near-miss
  is another suggestion)`, read at count on the before tree (the
  master's reading: it fails alone; the lane records `-count=3`).
- M2, the product's attach disabled (a scratch copy of
  `internal/triage`: the suggestion upsert's occurrence bump in
  `mintFingerprintSuggestionTx` (`internal/triage/matcher.go`) made a no-op, so a
  second same-shape result never lands on the open suggestion): the
  wait times out red, "timed out waiting for the suggestion feed to
  total 2". This is the mutant that answers the ledger's "flaky or
  real": with the wait, a REAL divergence still reds, by name.

### R3 The UI-paths pin's reader reads paths only where a path can start

Behaviour first. WHAT THE PIN PROVES after the change: every (method,
path-shape) the web can EMIT is in the golden (the `ci-release`
requirement's law, unchanged); a string that merely QUOTES a URL is not
an emission; a path constant outside every bracket is checked with the
client default GET, the verb a call of its own would have to declare.
The contract pin reads zero drift; `TestUIPathsCoverConsumerSurfaces`
and the floor (`len(uses) < 40`) stand.

G1. THE PATH BOUNDARY. A literal is a path when its first non-empty
static text BEGINS with `/api/v1` (leading interpolations and empty
texts skipped: the base-URL case `templateShapes` already anchors on).
One predicate (`pathLiteral`) serves the `usesFromTokens` filter and
`templateShapes`'s anchor; a literal whose `/api/v1` sits later in its
text is prose, not a use: the three fixture strings drop, nothing else
moves. The template-attribute side (`templateAttrUses`) is unchanged:
its attribute allowlist (`href`, `src`, `export-path`, `import-path`) is
already a boundary law; the two prose `hint` attributes are not in it.

G2. THE VERB BOUND. `usesFromTokens` tracks the absolute bracket depth
of each literal over the code tokens before it; at depth 0 (outside
every bracket: a module- or script-level path constant) neither
`siblingMethodBefore` nor the forward walk runs for it: the client
default GET stands. The `base` literal reads
`GET /api/v1/projects/*/grouping-presets`, in the golden. A `.vue`
script block is lexed as its own source, so its depth is the block's
own: a top-level `<script setup>` constant reads 0.

G3. THE SYNTHETIC PIN. `TestExtractFromFileSyntheticSources` gains three
cases, each a drift-catching property of the two laws: (a) a prose
string quoting a URL is NOT a call site; (b) a helper's path constant
outside every bracket reads GET whatever verbs follow it; (c) a base-URL
interpolation before the path keeps it a call site.

THE MUTANTS:

- M1, G2 removed: the contract pin red, `DELETE
  /api/v1/projects/*/grouping-presets (lib/groupingPresets.ts:21)`;
  the synthetic case (b) red.
- M2, G1 removed: the contract pin red, three `GET /api/v1/login
  (views/styleguide/fixtures.ts:79 / :132 / :171)`; the synthetic case
  (a) red.
- M3, G1 over-tight (no leading interpolation skipped): the synthetic
  case (c) red; the contract pin only loses two uses under its floor, so
  the synthetic pin is the one that catches it.

THE GOLDEN: unchanged; task 2 reads the two entries and records `dev
openapi`'s regeneration as byte-identical (`git diff --stat api/` empty).

## 3. The zones (one owner per file while this change is in flight)

- Zone S, the sweep's reader: `internal/server/it_postgres_rebind_sweep_test.go`.
- Zone U, the UI-paths pin: `internal/server/it_ui_paths_golden_test.go`.
- Zone O, the occurrences pin: `internal/server/it_defectview_v2_test.go`.

Three test files in one package; no product file, no web source, no
golden; no other change's claim on the three (R-S1 was routed here by
the db pin's owner; `fix-web-red-set`, R-S3's first routing, edits no
`internal/server` test). THE ORDER: tasks 1, 2 and 3 are independent.

## 4. What stays out, and why

- THE HELPER-INDIRECTION GAP of the UI-paths reader (NAMED, not
  dropped): a call site whose path is built through a helper
  (`${base(project)}/...`, `base(project)`) is invisible, so the
  grouping-presets POST, PATCH and DELETE call sites are checked only
  through the helper's prefix shape with the default verb. Closing it
  needs helper resolution (a per-file map of path-helper constants, one
  interpolation level, the suffix merged, the verb kept), a reader
  feature with its own mutants, larger than a red's fix: queued to the
  ledger as its own item. The reader is no weaker there than it was.
- A `dynAllow` entry for the forwarder: the ruling is a reader that
  learns the shape; an entry would also pin the site as dynamic forever
  (`dynSeen` fails the day the shape changes).
- The consumer's per-event transaction, the tailer's order and the
  matcher (R2's product): read as designed, no edit. The golden and the
  route table: read, not regenerated (R3). The styleguide fixtures:
  unchanged (a contortion to please the reader hides the specimen's
  realism; a file-name skip is an allowlist that only grows).

## 5. Risks and trade-offs

- [F3 waves through a forwarder whose CALLERS are unwrapped] → every
  in-package caller is an SQL site judged in its own right, every
  SQL-executing internal package is swept, and a forwarder of an
  UNEXPORTED type has no caller the sweeps cannot see; the code review
  reads the forwarder's callers once (task 4).
- [F4 doubles the judgment of methods sharing a name] → the census
  hides eight sites in four packages, all Rebind-wrapped. [F5's count could drift
  from pass 3's predicate] → one predicate decides a site for both
  counts; a drift reds the guard, never greens a miss.
- [G1 drops a real call site whose path starts later in the literal] →
  the census over today's 304 literal tokens drops five (three prose uses, two inert lexer artifacts) and moves one verb (`api/detectors.ts:40`, POST to GET, golden-carried);
  the floor and `TestUIPathsCoverConsumerSurfaces` would see a dropped
  surface, and the synthetic case (c) pins the base-URL shape.
- [R2's wait adds up to 8 s on a REAL divergence] → the red names the
  wait; the green path pays one or two polls (30 ms each). No
  flakiness is left by design; the lane reads the pin at `-count=3`
  before and after (task 3).

## 6. The spec delta: the one sentence the change touches, and a conflict named

No PRODUCT behaviour changes. The one spec sentence this change
touches is the `ci-release` requirement that STATES the UI-paths
extraction (`openspec/specs/ci-release/spec.md`, "UI paths are a subset
of the API golden": "Extraction is lexer-based (…), covering string and
template literals in scripts and path-carrying attributes in
templates"). G1 and G2 refine that sentence while its normative law
("every request the web SPA can emit") and its three scenarios stand
verbatim. THE CONFLICT, named for the master: the brief rules "a spec
delta only if a product behaviour changes", and `openspec validate
--strict` refuses a delta-free change ("Change must have at least one
delta", read on this tree). THIS SPEC resolves it the faithful way: the
MODIFIED delta is WRITTEN, carrying exactly the refined sentence and two
scenarios for the two laws (A4: what the pin proves), nothing else; the
alternative fails the validator the brief also requires valid. THE
REVIEW OF RECORD rules whether the two added scenarios stay as written;
a delta-free change is the master's call.

## 7. Questions: the ruled ones and the owner's

RULED by this spec (the reviewer rules on each): R1's five fixes and
four mutants; R2's two waits (the near-miss's suggestion, then the total); R3's two laws
and three mutants; the helper-indirection gap deferred by name (section
4); the one MODIFIED delta and its two added scenarios (section 6).
THE OWNER'S: none BLOCKED. The ruling's "the golden gains `DELETE
/api/v1/projects/*/grouping-presets` (or the web's call is ruled)" is
answered by the tree (section 1.2): the golden already carries the route
the web calls, the four-segment DELETE was the reader's verb, and the
ruling's intent, that the pin stop catching what is not a path, is R3.
