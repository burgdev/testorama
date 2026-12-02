# Design: The alpha amendment on the fixture gate; the goldens regenerate under review

Source: the owner's ruling 3 of 2026-12-02 (`openspec/FOLLOWUPS.md`,
`## THE OWNER'S RULINGS OF 2026-12-02 (09:10)`, carried verbatim in
`proposal.md`), unblocking the gate the ledger's entry "The eight
server reds alone under race" found red. Every line reference is at the
head of the worktree (`96080b22`; no code drift to `b95b2657` in the
files this design cites, read while folding) and is re-read by task 1.
ROUND 1 of the opus spec review of record (FIX-FIRST, four items; its
rulings R-G1, R-G2 and R-G4 approved, the `defects` Changelog line
ruled OUT) is folded here.

## 1. Context: what exists, verified in the tree

### 1.1 The gate and its two versions

`TestAPIVersionFixtureGate` (`internal/server/it_version_test.go:685`)
replays the fixed scenario (`runGateScenario`, 27 steps from
`batch-upload` to `upload-status`) once per code of
`apiversion.Default()` (`:687`; `internal/apiversion/apiversion.go:132`
to `:142`: the dated `2026-11-09` and the rolling `latest`), through a
real server built by `newEnv` with `gateExportOpts` (the export cap
pinned at one row so both CSV paths are in the fixture), and compares
the canonical form (sorted keys, normalized floats, volatile fields
scrubbed) of every step's body against `testdata/apiversion/golden-
<version>.json` (`gateGoldenPath`, `:591`). With `-update-golden`
(`:42` to `:45`) it writes the golden instead (`:693` to `:709`) and
returns. A drift fails with the message at `:719` to `:720`.

`TestAPIVersionFixtureGateRedsOnShapeChange` (`:731`) injects three
shape changes into a replay (a rename, an added field, a CSV header
rename) and asserts the comparator reports them: the gate's own proof
that it reds. It is green today and stays green.

### 1.2 The drift

The goldens (`golden-2026-11-09.json`, `golden-latest.json`, 27 steps
each) were last written at `3ad0cc0c` (2026-11-12). `fillHistoryDefects`
(`internal/query/service.go:1741`; the ledger's finding and the first
draft said `:1764`, review of record, item 4) landed at `67f66bd7`
(2026-11-19): every case-history entry gets `Defects []ResultDefect`
as an empty
array when it has no occurrence (`:1740` to `:1743`), and the field's
tag (`:1409`) has no `omitempty`, so the key is on the wire in every
response. The comparator sees it in the `case-history` step (one
entry) and the goldens do not carry it: one line per golden, the
ledger's scratch regen read `"defects": []`, and the scenario's shape
confirms it (the step's single entry is the only body with a `labels`
key, the case-history entry's shape). No other step changes: the
OpenAPI artifact already carries the key (`api/openapi-v1.json`: 6
occurrences; `openapi_test.go` is green), so the wire has carried it
for thirteen days.

### 1.3 The law, by its words

- The spec: `openspec/specs/api-platform/spec.md:24` to `:29`,
  "Fixture gate": "any diff without a new dated version fails the
  build". The archived change's design (`openspec/changes/archive/
  2026-10-31-add-api-versioning/design.md`) names its goal "machinery
  exists and is exercised by v1-only fixtures" and its non-goal "first
  dated version cut (when a real breaking change happens)"; the first
  cut came on 2026-11-09 for an additive field ("cut because the
  fixture gate pins exact shapes per version", `apiversion.go:129` to
  `:131`).
- The docs: `docs-site/docs/developers/api.md:49` to `:53`: "behavior
  changes cut dated versions ... Additive changes (new fields, new
  endpoints) never bump."
- The test: its header (`:9` to `:11`, "A diff without a new dated
  version fails the build"), the gate's own doc comment (`:661` to
  `:662`, "Any response drift without a new dated version reds here"),
  its failure message (`:719` to `:720`, "cut a
  dated version (or regenerate with -update-golden after review)"), and
  its two ledgered regens (`:665` to `:684`), each "NO version cut"
  under the law of its day (additive-within-major; a harness-side
  scenario extension).
- The milestone field-drift pin (`it_milestone_field_drift_test.go`,
  `TestMilestoneFieldCutPinned`): its header's sentence (`:22` to
  `:24`, the `:23` line: "that is a NEW drift — cut a dated version,
  regenerate the goldens") and two failure messages (`:80`, "the field
  may only leave the wire via a new dated version"; `:102`, "shape
  drift inside the block needs a new dated version").
- The ledger's phrase "a dated version is frozen" is the paraphrase of
  all of them; the amendment is written onto the spec's sentence, the
  docs' paragraph and the tests' words. The first draft's list named
  four places and missed the gate's own doc comment and the drift pin
  (review of record, item 3).

### 1.4 The flag's other readers

`-update-golden` is read by three tests: the gate (`:693`),
`openapi_test.go:29` (rewrites `api/openapi-v1.json` from the live
spec) and `it_documents_test.go:244` (rewrites the documents golden).
A regen MUST be focused on the gate's name so the two other artifacts
are not rewritten by a run meant for the fixture goldens; the diff
after the run is the proof (two files).

## 2. THE RULINGS

### R-G1 The amendment, in the owner's words, and what it does not change

THE AMENDMENT on the "Fixture gate" requirement: in alpha (no
customer), a breaking change lands in EVERY version and the goldens
regenerate under review; a dated version is frozen only from the first
customer. The owner's words, carried verbatim in the requirement's
text: "We are in alpha without customer, just add breaking api
changes". WHAT IT DOES NOT CHANGE:

- The gate's comparison: exact shapes, every version, every step; the
  red-probe stays and stays green. The amendment changes the REMEDY
  for an intentional drift (a reviewed regen, never a cut), never the
  comparison.
- The registry: `2026-11-09` stays a dated version, served as the
  canonical view with no shaper or upgrader (`apiversion.go:8` to
  `:12`); `latest` stays the rolling edge; no new code is cut, none
  is removed, no field is gated by version. In alpha every code serves
  the same shape, which is what the wire has done since `67f66bd7`.
- The deprecation and floor machinery (`HeaderDeprecated`,
  `HeaderSunset`, the floor policy): untouched; they matter when a
  dated version is frozen, which is the day after the first customer.

THE SENTENCE'S NEW SHAPE (the delta carries it in full): the main
spec's sentence stays WORD FOR WORD as the requirement's first line
(`api-platform/spec.md:25` to `:26`: "CI SHALL canonically compare
golden responses per supported version; any diff without a new dated
version fails the build"), and THE ALPHA AMENDMENT follows it, clearly
marked by its own name and the owner's words (the first draft rewrote
the sentence and moved the dated-version law into the first-customer
clause; the review of record, item 1, put the sentence back). The gate
SHALL still fail on any diff; the remedy SHALL be a reviewed regen
while the product is in alpha (every version's golden regenerates,
the diff read line by line in the review), and from the first customer
a breaking change SHALL cut a dated version and the earlier versions'
goldens SHALL stay. The trigger is named so the day has a law to flip
back to.

### R-G2 The regen's procedure, focused and read

THE COMMAND (the test's own remedy, under `just`): `just testf
'^TestAPIVersionFixtureGate$' './internal/server -update-golden'`. The
anchor runs the gate's two subtests alone: `TestAPIVersionFixtureGateRedsOnShapeChange`
(reads only) and the two other readers of the flag (`openapi_test.go`,
`it_documents_test.go`) do not run, so the OpenAPI artifact and the
documents golden are untouched. THE PROOF IS THE DIFF: `git diff
--stat` names exactly `internal/server/testdata/apiversion/
golden-2026-11-09.json` and `golden-latest.json`, one line added each,
nothing removed; each hunk is the one line `"defects": [],` inside the
`case-history` step's entry, where the canonical encoder sorts it
(alphabetical among the entry's keys). THIS regen's shape is one line
per golden; the delta's law is the general one, "the diff is exactly
the change's own lines, nothing else" (a rename or a nested change is
more than one line: review of record, item 2). A diff with any other
shape is NOT the regen this change ships: it is a drift of another
kind, and the task comes back with the diff as a question, never
committed as "close enough". THEN the gate green WITHOUT the flag:
`just testf '^TestAPIVersionFixtureGate' ./internal/server` runs the
gate's two
subtests (both versions) and the red-probe.

### R-G3 The words that said the old law say the new one

Five places, each a comment or a message, no assertion touched:

1. `openspec/specs/api-platform/spec.md` through the delta (the
   MODIFIED requirement): the amendment's sentence.
2. `docs-site/docs/developers/api.md:49` to `:53`: the Versioning
   paragraph gains the alpha sentence in the owner's words: in alpha a
   breaking change lands in every version and the goldens regenerate
   under review; from the first customer a breaking change cuts a
   dated version and the earlier versions stay frozen. "Additive
   changes never bump" stays (it is true on both sides of the
   trigger).
3. `internal/server/it_version_test.go`: the header's sentence (`:9` to
   `:11`), the gate's own doc comment (`:661` to `:662`, which says the
   amended law in the failure message's words),
   the failure message (`:719` to `:720`: "if the change is
   intentional, regenerate with -update-golden under review (in alpha a
   breaking change lands in every version; from the first customer,
   cut a dated version)"), and a THIRD GOLDEN REGEN entry (`:685`,
   above the function, the two precedents' shape): "GOLDEN REGEN
   2026-12-02 (the owner's ruling of 2026-12-02, verbatim: "We are in
   alpha without customer, just add breaking api changes"): NO version
   cut, NO field gated; the case-history entries gained `defects`
   (fillHistoryDefects, 67f66bd7, 2026-11-19), written into every
   version; every version's golden regenerates carrying it, one line
   each, under review." The dead doc path in the file's first comment
   (`spec 10`'s `docs/explanation/specs/10-api-versioning.md`, now
   `openspec/specs/api-platform/spec.md`) may be repointed in the same
   edit, never required.
4. `internal/apiversion/apiversion.go:128` to `:131` (`Default`'s
   comment): one sentence: in alpha this dated version is not frozen;
   it serves the canonical view and carries every change until the
   first customer (the fixture gate's amendment).
5. `internal/server/it_milestone_field_drift_test.go`
   (`TestMilestoneFieldCutPinned`, the milestone cut's own pin): its
   header's sentence (`:22` to `:24`, the `:23` line) and its two
   failure messages (`:80`, `:102`) name the amended remedy: in alpha a
   breaking change lands in every version and the goldens regenerate
   under review; from the first customer, cut a dated version. The
   pin's three assertions are untouched (the `2026-11-09` cut stays in
   the registry under the amendment, R-G1).

### R-G4 What "from the first customer" means, and what it does not build

The clause names the day the old law returns: a breaking change then
cuts a dated version (a registry entry with its Changelog, a shaper or
upgrader when the shapes diverge), and the earlier versions' goldens
stay as cut. NO mechanism ships for it here: no constant that says
"alpha", no flag on the registry, no pin that reads the customer count.
The law lives in the spec and the docs; the change that lands the
first customer's cut is its own, with these sentences as its
instruction. Building a switch now would be a guess at its shape.

### R-G5 The oracle

- The gate green at both versions and the red-probe green, without the
  flag (`just testf '^TestAPIVersionFixtureGate' ./internal/server`,
  the two subtests `2026-11-09` and `latest` PASS).
- The diff: two golden files, one line each, read in the review
  (R-G2's shape); `git diff --stat` names nothing else in
  `internal/server/testdata/` or `api/`.
- The named mutant: REVERT one golden's added line (a pathspec'd
  checkout of that one file) and run the gate: `2026-11-09` or
  `latest` reds with the fixture-gate diff naming the `defects` key
  (the red the ledger read, reproduced once as the oracle's proof the
  gate still bites); restore the line; green again. The production
  files are never mutated.
- The vocabulary gate 0 on the diff; `just check` is the master's.

## 3. The zones (one owner per file while this change is in flight)

- Zone G, the goldens: `internal/server/testdata/apiversion/
  golden-2026-11-09.json`, `golden-latest.json` (written by the
  focused regen, never by hand).
- Zone T, the test's words: `internal/server/it_version_test.go`
  (comments and the failure message: the header, the gate's own doc
  comment at `:661` to `:662`, the failure message, the REGEN entry).
- Zone M, the drift pin's words: `internal/server/it_milestone_field_drift_test.go`
  (its header's sentence and two failure messages; no assertion).
- Zone A, the registry's words: `internal/apiversion/apiversion.go`
  (one comment).
- Zone D, the docs: `docs-site/docs/developers/api.md` (the Versioning
  paragraph).

Five disjoint zones, no file in two; the order is any (G first so the
review reads the diff while it is fresh, then T, M, A and D).

## 4. What stays out, and why

- A dated version for the defect surfaces, or a version gate on
  `defects`: the owner's ruling chose neither.
- Any shaper or upgrader: the dated view is the canonical view in
  alpha; there is nothing to shape.
- The "from the first customer" switch (R-G4).
- The OpenAPI artifact and the documents golden: already current; not
  run under the flag (R-G2).
- The other red of the ledger's entry (`TestCompareAdversarialIT`,
  the maintainer view): another lane's, named in the same entry.

## 5. Risks and trade-offs

- A dated version that moves is a promise deferred, not broken: no
  customer exists (the owner's words), and the spec names the day the
  promise starts. The registry's changelog for `2026-11-09` does not
  list `defects`, and gains no line: the review of record RULED IT OUT
  (that Changelog records what the 2026-11-09 cut introduced; `defects`
  came in on 2026-11-19, in every version, not through that cut). The
  GOLDEN REGEN entry in the test's comment and the spec's amendment do
  the recording; task 4's "if ruled in" resolves to no.
- A regen that is not focused rewrites two other artifacts: R-G2's
  anchor and the diff's shape are the guard; the review reads the
  stat.
- The gate's red-probe is unaffected: it injects into a replay and
  compares against the committed golden; the added key is in both.

## 6. Questions: the ruled ones and the owner's

RULED by this spec (the reviewer rules on each):

- R-G1's scope: the comparison unchanged, the remedy changed.
- R-G2's anchor and the diff's shape as the proof.
- R-G4: no switch for "from the first customer".
- Whether `2026-11-09`'s Changelog gains a line for `defects` (section
  5): RULED OUT by the review of record (the Changelog records its own
  cut; `defects` came later, in every version); not built.

THE OWNER'S: none BLOCKED. Ruling 3 worded everything this change
builds.
