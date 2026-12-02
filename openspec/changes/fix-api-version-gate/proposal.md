# Regenerate the case-history goldens of every version under the alpha amendment: a breaking change lands in every version until the first customer

## Why

THE OWNER'S WORDS, verbatim (`openspec/FOLLOWUPS.md`, the ledger entry
`## THE OWNER'S RULINGS OF 2026-12-02 (09:10), verbatim, and what each
opens`; asked for five rulings, the owner answered "1. Done 2. Spec and
apply 3. We are in alpha without customer, just add breaking api changes
4. Yes 5. Do all this"). Ruling 3 is this change's WHY, and the ledger's
reading of it, verbatim:

> 3. THE API VERSION RULING: "We are in alpha without customer, just add
> breaking api changes": no dated version cut, no field gated; the
> case-history goldens of EVERY version, the dated 2026-11-09 with
> them, regenerate carrying `defects` under review, and the
> versioning law's sentence that a dated version is frozen carries the
> alpha amendment in the owner's words. `TestAPIVersionFixtureGate`
> goes green on the landing.

THE FINDING the ruling unblocks, verbatim (`openspec/FOLLOWUPS.md`,
the entry `### The eight server reds alone under race on the quiet box
(2026-11-30)`, its first bullet):

> - `TestAPIVersionFixtureGate` (both versions, `it_version_test.go:721`):
>   the case-history body carries a `defects` key the goldens lack. Read by
>   a regen in a scratch clone: one added line per golden, `"defects": []`.
>   The writer is `fillHistoryDefects` (`internal/query/service.go:1764`),
>   landed in `67f66bd7` on 2026-11-19 with the defect surfaces; the
>   goldens date `3ad0cc0c` (2026-11-12). The field is written into EVERY
>   version, the dated 2026-11-09 with the rest, which the API versioning
>   law (spec 10) forbids: a dated version is frozen. BLOCKED ON A RULING,
>   the owner's: cut a dated version for the defect surfaces (the field
>   served from it on), or gate `defects` by version so 2026-11-09 stays
>   as cut; then the goldens regenerate under review (`-update-golden` is
>   the test's own remedy only after that ruling). Until then the gate
>   reds wherever it runs.

(The ledger's `service.go:1764` is the finding's own line, carried as
written: `fillHistoryDefects` sits at `internal/query/service.go:1741`
at this change's head, the review of record's reading, item 4.)

THE LAW THE LEDGER NAMES, found by the brief's grep: no spec says
"frozen" by that word. The law is the `api-platform` spec's "Fixture
gate" requirement (`openspec/specs/api-platform/spec.md:24` to `:29`,
the archived `add-api-versioning` change's spec 10, merged at the
2026-11 topic reorganization):

> CI SHALL canonically compare golden responses per supported version; any diff without a
> new dated version fails the build.

and the same law in the developer docs (`docs-site/docs/developers/
api.md:49` to `:53`):

> **Versioning.** The URL major (`/api/v1`) is stable; behavior changes
> cut dated versions. Each key carries a pinned default version, and
> any request can preview another with the `Testorama-Version` header;
> deprecated versions signal via response headers. Additive changes
> (new fields, new endpoints) never bump.

and in the gate's own words (`internal/server/it_version_test.go:9`
to `:11`, its header; `:719` to `:720`, its failure message):

> // it with `testo admin openapi`); the golden test in CI keeps it
> A diff without
> a new dated version fails the build; the red-probe test proves the gate
> actually reds.

> t.Fatalf("response drift at version %q without a new dated version (spec 10); "+
>   "if the change is intentional, cut a dated version (or regenerate with -update-golden after review)", version)

THE READING OF THE TREE (this spec lane, at the head of the worktree,
`96080b22`):

- The gate: `TestAPIVersionFixtureGate` (`it_version_test.go:685`)
  replays a fixed scenario (`runGateScenario`, 27 steps) against every
  code of `apiversion.Default()` (`:687`): the dated `2026-11-09` and
  the rolling `latest` (`internal/apiversion/apiversion.go:132` to
  `:142`), and canonically compares each to its golden under
  `internal/server/testdata/apiversion/` (`golden-2026-11-09.json`,
  `golden-latest.json`; both 27 steps, their last change `3ad0cc0c`,
  2026-11-12). Neither golden carries the key `defects` (grep: 0 in
  both).
- The writer: `fillHistoryDefects` (`internal/query/service.go:1741`)
  sets `items[i].Defects = []ResultDefect{}` on every case-history
  entry ("Entries without occurrences carry an empty array, never
  null", `:1740`), and the field's tag has no `omitempty`
  (`:1409`). It landed in `67f66bd7` (2026-11-19) with the defect
  surfaces, into every version: there is no shaper or upgrader between
  the dated view and the canonical one ("the dated view IS the canonical
  view", `apiversion.go:12`).
- The diff, read by the ledger's scratch regen and confirmed by the
  scenario's shape: the `case-history` step's one entry in each golden
  gains one line, `"defects": []`. One line per golden, two files.
- The OpenAPI artifact already carries `defects` (`api/openapi-v1.json`:
  6 occurrences): `openapi_test.go` compares the artifact to the live
  spec and is green; only the fixture gate reds.
- The test's own remedy and its precedent: `-update-golden`
  (`it_version_test.go:42` to `:45`) rewrote the goldens twice before
  WITHOUT a version cut, each ledgered in the test's comment under the
  law of its day ("GOLDEN REGEN 2026-11-06 ... NO version cut,
  additive-within-major per the API law", `:665` to `:675`; "GOLDEN
  REGEN 2026-11-12 ... NO version cut: harness-side scenario
  EXTENSION", `:676` to `:684`). Both were additive or harness-side;
  the `defects` key is a shape change the old law would have answered
  with a cut or a gate. The owner's ruling answers it otherwise.
- The same flag is read by two other tests (`openapi_test.go:29`,
  `it_documents_test.go:244`): a regen run MUST be focused on the gate
  (`-run`) so neither artifact is rewritten by it.
- The red-probe `TestAPIVersionFixtureGateRedsOnShapeChange`
  (`:731`) proves the gate reds on an injected drift; it stays, and
  stays green, under the amendment: the gate still compares exact
  shapes; what changes is the REMEDY for an intentional drift.

## What changes

1. THE AMENDMENT, in the owner's words, on the `api-platform` spec's
   "Fixture gate" requirement (MODIFIED): in alpha, a breaking change
   lands in every version and the goldens regenerate under review; a
   dated version is frozen only from the first customer. The gate's
   comparison is unchanged (exact shapes, every version); the remedy
   for an intentional change is the reviewed regen, never a cut, until
   the first customer. The requirement's existing sentence stays word
   for word, and the amendment follows it, clearly marked.
2. THE GOLDENS REGENERATE: `golden-2026-11-09.json` and
   `golden-latest.json`, each gaining the one `"defects": []` line in
   its `case-history` entry, by the test's own `-update-golden` under
   `just testf`, the diff read line by line in the review (two lines
   added, nothing else).
3. THE WORDS THAT SAID THE OLD LAW say the new one (every place but
   the spec, whose sentence the delta carries word for word with the
   amendment after it): the developer docs' Versioning paragraph
   (`api.md:49` to `:53`), the gate's header comment, its own doc
   comment and its failure message (`it_version_test.go:9` to `:11`,
   `:661` to `:662`, `:719` to `:720`), the milestone field-drift pin's
   header sentence and two failure messages
   (`it_milestone_field_drift_test.go:23`, `:80`, `:102`), the
   registry's comment on the dated version (`apiversion.go:128` to
   `:131`), and a third GOLDEN REGEN entry in the test's comment
   carrying the owner's ruling verbatim.
4. `TestAPIVersionFixtureGate` goes green on the landing; the gate's
   red-probe stays green.

## Capabilities

### New Capabilities
- None.

### Modified Capabilities
- `api-platform`: MODIFIED, "Fixture gate" (the alpha amendment).

## Impact

- `internal/server/testdata/apiversion/golden-2026-11-09.json` and
  `golden-latest.json` (one line each); `internal/server/it_version_test.go`
  (comments and the failure message; no assertion changes);
  `internal/server/it_milestone_field_drift_test.go` (its header's
  sentence and two failure messages; no assertion changes);
  `internal/apiversion/apiversion.go` (one comment);
  `docs-site/docs/developers/api.md` (the Versioning paragraph).
- No product code changes: no shaper, no upgrader, no registry entry,
  no field gated. The wire is unchanged (the `defects` key has been in
  every response since 2026-11-19); the goldens catch up to it.
- The law changes for as long as the product is in alpha: from the
  first customer, a dated version is frozen again (a breaking change
  cuts a dated version, the goldens of the earlier versions stay), by
  a change of its own when that day comes.
