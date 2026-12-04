# Three server reds read to their causes: the sweep's reader learns three shapes and judges every same-named declaration, the UI-paths pin reads paths only where a path can start, the occurrences pin waits for the feed it reads

## Why

THE OWNER'S RULING (2026-12-03, verbatim "Yes" to proposal 4, the ledger
`openspec/FOLLOWUPS.md`): the three server reds older than the session get
one small spec. THE FACTS (the ledger's two entries, `## The 19:10 window's
harvest ... three server reds older than the session (2026-12-02, 22:10)`
and `## Context Z6 landed ... R-S1 read: no Postgres hazard (2026-12-03,
04:25)`, carried verbatim in `design.md` section 1): three tests in
`internal/server` are RED on the committed tree, were red at the session's
starting HEAD `9c9aa34a`, and none is a landing of this session's:

- (R-S1) `TestQueriesRebindSweep`: five query sites in `internal/triage`
  read as dynamic and not Rebound. THE RULING already on the ledger: NONE
  is a Postgres hazard; the sweep's READER misses three shapes and its
  name-keyed dedup hides a same-named sibling.
- (R-S3) `TestUIPathsSubsetOfGolden`: a UI path the golden seems to lack
  (`DELETE /api/v1/projects/*/grouping-presets`) and assertion strings in
  `views/styleguide/fixtures.ts` read as paths.
- (R-S2) `TestDefectV2SuggestionOccurrences`: `total = 1, want 2 (the
  near-miss is another suggestion)`, red at `9c9aa34a`, green at
  `8e500eb7`, red again after.

This spec lane read each red to its cause on the tree (design section 1,
each reading with its lines): all three are TEST READER or TEST WAIT
defects; no product file changes; the golden needs nothing.

## What Changes

1. THE SWEEP'S READER (R-S1, `internal/server/it_postgres_rebind_sweep_test.go`
   alone): it learns three shapes (a hoisted package string const judged
   as its folded text; the rebind func by its lowercase name as a selector
   too, `t.rebind(q)`; the PASS-THROUGH FORWARDER, a function forwarding
   its own query parameter into the same-named exec method, whose
   Rebind obligation is judged at its callers), it judges EVERY same-named
   declaration (the name-keyed dedup keeps its ambiguity law where it
   belongs, parameter proof), and it gains a vacuity guard: every SQL site
   the registry counted is judged, or the sweep reds naming the count.
   The finding list reads zero on `internal/triage`.
2. THE UI-PATHS PIN'S READER (R-S3, `internal/server/it_ui_paths_golden_test.go`
   alone): a literal is a path only where a path can start (its first
   non-empty static text begins with `/api/v1`, leading interpolations
   skipped), so a prose string quoting a URL is not a call site; a literal
   outside every call expression (absolute bracket depth 0, a path
   constant) reads with the client default verb GET, since no call of its
   own can carry a verb. THE GOLDEN: unchanged, read not regenerated: the
   server's route table carries `DELETE /api/v1/projects/{project}/grouping-presets/{id}`
   and the golden carries it (`api/openapi-v1.json`, the `{id}` shape,
   `delete`); the web calls that five-segment shape. No product item.
   The `ci-release` requirement that states the extraction ("UI paths
   are a subset of the API golden") carries the two laws as its
   MODIFIED delta: its law and its three scenarios verbatim, the
   extraction sentence refined, two scenarios added.
3. THE OCCURRENCES PIN'S WAIT (R-S2, `internal/server/it_defectview_v2_test.go`
   alone): the pin waits, bounded, for the near-miss's own suggestion and then
   for the feed's own total to read 2 before it asserts the paging; the
   cause is a WAIT (the pin waited for the suggestion to EXIST and read
   the feed before the consumer's second per-event transaction
   committed), proven by identical code reading red then green
   (`9c9aa34a` to `8e500eb7`: no `.go` file changed).
4. Each reader's fix is proven under its named mutants (design R1 to R3,
   the mutants and the pin that sees each); the synthetic pin of the
   UI-paths reader gains the three cases its new laws need.

## Capabilities

### New Capabilities

- None.

### Modified Capabilities

- `ci-release`: MODIFIED, "UI paths are a subset of the API golden" (the
  extraction sentence refined: a literal is a path only where a path can
  start; a path constant outside every call reads the client's default
  verb; the requirement's law and its three scenarios verbatim, two
  scenarios added). No PRODUCT behaviour changes: the three edits are
  test readers and a test wait; the golden and the route table are
  unchanged. This is the one spec sentence the change touches, and the
  validator requires a delta (design section 6 names the conflict with
  the brief's rule for the review of record).

## Impact

- `internal/server/it_postgres_rebind_sweep_test.go` (the walker: the
  const registry, the selector arm, the forwarder shape, the per-name
  declaration slice, the vacuity guard; `rebindSweepPins` unchanged).
- `internal/server/it_ui_paths_golden_test.go` (the path predicate, the
  depth-0 verb bound, three synthetic cases).
- `internal/server/it_defectview_v2_test.go` (the one wait in
  `TestDefectV2SuggestionOccurrences`; `v2OpenSugg` unchanged).
- `openspec/changes/fix-server-red-set/specs/ci-release/spec.md` (the
  MODIFIED requirement, folded into `openspec/specs/ci-release/spec.md`
  at the archive).
- NO product file, no migration, no wire, no web source: `internal/triage`
  (the five sites read as they are, every one rebound or placeholder-free
  at the driver), `web/src/lib/groupingPresets.ts`, `web/src/views/styleguide/fixtures.ts`
  and `api/openapi-v1.json` are untouched.
- The red set: three of the server package's reds carry the FIX
  disposition through this change (test-strategy, "No red stays without a
  disposition").
