# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): "Spec, review, apply, check,
commit, review, check, commit". The spec exists and is reviewed (opus)
BEFORE implementation; a fresh-context code review (sonnet, per the
master's brief of 2026-12-03; a test-only change is inside ruling 1's
routine class, so GLM is lawful if the master re-tiers it) follows the
last implementation task; fix-first verdicts get a fix round.
Implementers never commit; the master lands by strict pathspec and
re-checks the committed tree. Commands go through the devtool
(`just dev test <Focus> <pkg>` for a focused run, `GOFLAGS=-p=4
GOMAXPROCS=4`; `dev lint` ONCE, at the end; `just check` is the
master's); raw `go test` is forbidden in a lane. Every task names its
ZONE (design section 3) and its ORACLE (design section 2). THE OWNER'S
WORDS ARE THE WHY, carried verbatim in `design.md` (ruling 4 of
2026-12-03): no further ruling is needed; a deferred item comes back
BLOCKED with its wording (design section 4 names one: the UI-paths
reader's helper-indirection gap, queued to the ledger, not dropped).
THE ORDER: tasks 1, 2 and 3 are independent (three files, three zones);
each turns its red green and proves the fix under its named mutants
BEFORE the review. SECURITY-CRITICAL SURFACES: none; the change touches
three test files and no product file. THE ONE DELTA (design section 6):
no product behaviour changes, and `openspec validate --strict` refuses
a delta-free change, so `ci-release`'s "UI paths are a subset of the API
golden" carries the two extraction laws as a MODIFIED requirement (its
law and three scenarios verbatim, two scenarios added); the review of
record rules whether the added scenarios stay as written.
Vocabulary law: `testrun`/`testcase` (the gate's grep stays 0); the
word that means "to start" spelled l-a-u-n-c-h exists nowhere in this
change's text or code. THE THREE REDS at HEAD (each read once by the
spec lane, the logs `$HOME/.tmp-ci/srs-logs/red-s{1,2,3}.log`):
`it_postgres_rebind_sweep_test.go:596: rebind sweep: 5 un-rebound
placeholder query site(s) in internal/triage`;
`it_ui_paths_golden_test.go:829` four `UI path not in golden` lines;
`it_defectview_v2_test.go:208: total = 1, want 2 (the near-miss is
another suggestion)`.

- [x] 0. THE OPUS SPEC REVIEW OF RECORD. The review rules on design
      section 2 (R1: the three shapes F1 to F3, F4's per-name slice, the
      F5 vacuity guard and its four mutants; R2: both waits, the
      near-miss's own suggestion then the feed's total, the cause ruled a WAIT on the evidence of section
      1.3, the two mutants; R3: the path boundary G1, the verb bound G2,
      the three synthetic cases and the three mutants, the golden read
      and not regenerated), section 4 (the helper-indirection gap
      deferred by name; the dynAllow and fixture alternatives set aside)
      and section 6 (the one MODIFIED delta of the `ci-release`
      requirement "UI paths are a subset of the API golden": the
      refined extraction sentence faithful to G1 and G2, and whether its
      two added scenarios stay as written). It re-reads the cited lines
      against the tree and the ledger's two entries (R-S1's "no Postgres
      hazard", the owner's ruling 4). ZONE: none, a reading. ORACLE: the
      review record; `npx --no-install openspec validate
      fix-server-red-set --strict` ends `Change 'fix-server-red-set' is
      valid`.
- [x] 1. THE SWEEP'S READER (zone S: `internal/server/it_postgres_rebind_sweep_test.go`
      alone). R1: F1 the const registry (pass 1a registers every
      file-level const `rebindSweepFoldLiteral` folds; pass 3 judges an
      identifier naming one as its text through Shape (c)'s existing
      arms); F2 the selector arm accepts `rebind` beside `Rebind`; F3
      the pass-through forwarder (the query expression is the enclosing
      function's own parameter AND the exec method's name equals the
      function's name AND the receiver's type is unexported; counted in
      a `passThrough` tally); F4 `funcs` as
      a slice per name, pass 1b attributing by body and pass 3 judging
      every declaration, `rebindSweepProveParams` still refusing a
      duplicated name; F5 the vacuity guard (`registered` counted in
      pass 1a over every parsed FuncDecl, whatever the registry's keying,
      through the one site predicate pass 3 applies, `judged`
      equal after the walk, else red naming the skipped sites). The
      file's header comment gains the three shapes and the guard in its
      own words. `rebindSweepPins` and the `dynAllow` lists unchanged.
      ORACLE: `just dev test TestQueriesRebindSweep ./internal/server`
      GREEN with the finding list at zero on `internal/triage` and the
      other eighteen packages, the floors standing; the walked-site
      counts rise by the seven non-triage sites of design 1.1's census,
      all clean; the triage reading shows six sites judged where five
      stood (`:268`, `:270`, `:166`, `:170`, `:174`, `:178`), one of them
      a forwarder; THE NAMED MUTANTS, each red where R1 says and
      restored byte-identical after (the file's sha256 in the note): M1
      F1 removed (`fpolicy_read.go:268` red), M2 F2 removed (four
      `jsdetector_service.go` sites red, `:178` among them), M3 F3
      removed (`:270` red), M4 F4 reverted (the findings zero and the
      VACUITY GUARD red, `registered` above
      `judged` on triage (1), auth (2), config (1), plugin (4)); the
      mutants' logs kept (`$HOME/.tmp-ci/srs-logs/`). `dev lint` ONCE at
      the end of the lane. The DONE note carries each reading.

      (THE TASK 1 DONE NOTE, 2026-12-04, on the clone `srs-clone` over
      `95564c6d`, the commit `158e37c1`): the five fixes in the one
      file — F1 `consts` (pass 1a) judged through
      `rebindSweepFoldQuery` into Shape (c)'s arms, the shadowing law
      `shadows` over the proof env's `locals`; F2 the selector arm's
      `"rebind"`; F3 Shape (d) with `rebindSweepRecvUnexported`; F4
      `funcs` as `map[string][]*rebindSweepFunc`, `rebindSweepDecl`
      resolving a decl by its body, the fixpoint still refusing a
      duplicated name; F5 `rebindSweepExecSite`, the ONE site predicate
      for pass 1a's `registered` and pass 3's `judged` (`judgedAt`),
      the guard naming the skipped sites; the header carries the
      shapes and the guard. THE READINGS (`$HOME/.tmp-ci/srs-logs/`):
      BEFORE `before-s1.log`, `:596: 5 un-rebound placeholder query
      site(s) in internal/triage`; AFTER `after-s1.log` GREEN, zero
      findings on the nineteen packages, `judged == registered`
      everywhere: triage 282 (1 pass-through forwarder), orgs 36, query
      271, auth 76, reports 13, db 70, ingest 131, server 63, ops 62,
      tracker 41, snapshot 37, metrics 34, live 23, case 13, schedule
      11, notify 11, config 9, plugin 7, obs 3, the floors standing;
      against M4's reading (the pre-F4 judgment set, the HEAD counts)
      the walked sites rise by exactly the hidden eight: triage +1,
      auth +2, config +1, plugin +4 (the seven non-triage sites of
      design 1.1's census, all clean). THE MUTANTS, each restored
      byte-identical (sha256 `f10564ca5e14f5aa…`): M1 `s1-m1.log`
      `fpolicy_read.go:268 … (*ast.Ident)`; M2 `s1-m2.log`
      `jsdetector_service.go:166`, `:170`, `:174`, `:178 …
      (*ast.CallExpr)`; M3 `s1-m3.log` `fpolicy_read.go:270 …
      (*ast.Ident)`; M4 `s1-m4.log` the findings ZERO and the VACUITY
      GUARD red, skipped 1 / 2 / 1 / 4 on triage / auth / config /
      plugin, naming `jsdetector_service.go:178`,
      `sessions.go:293` and `:419`, `vars.go:456`, `tokenstore.go:84`,
      `:92`, `:129`, `:152` (the census's eight, read by name). SPEC
      SILENT, DECIDED: F1 resolves an identifier at the query position
      alone (not inside a concatenation); a forwarder without a
      receiver is not Shape (d). `dev lint` ONCE, at the lane's end
      (`lint.log`: green against the baseline, no finding in the three
      files).
- [x] 2. THE UI-PATHS PIN AND THE GOLDEN (zone U: `internal/server/it_ui_paths_golden_test.go`
      alone; the golden READ, never edited by hand). R3: G1 the path
      boundary (one predicate, `pathLiteral`, serving the
      `usesFromTokens` filter and `templateShapes`'s anchor: the first
      non-empty static text begins with `/api/v1`, leading
      interpolations skipped); G2 the verb bound (the absolute bracket
      depth of each literal tracked over the code tokens before it; at
      depth 0 neither the sibling scan nor the forward walk runs, the
      client default GET stands); G3 the three synthetic cases in
      `TestExtractFromFileSyntheticSources` (a prose string quoting a
      URL is not a call site; a helper's path constant outside every
bracket reads GET whatever verbs follow; a base-URL interpolation
      before the path keeps it a call site). THE GOLDEN READING, in the
      note: `api/openapi-v1.json` carries `delete` and `patch` on
      `/api/v1/projects/{project}/grouping-presets/{id}` and `get`,
      `post` on the collection; `just dev openapi` regenerates it
      byte-identical (`git diff --stat api/` empty, then `git checkout
      -- api/` if a byte moved and the note says which); the web's
      DELETE is `deleteGroupingPreset`'s five-segment call. THE DELTA:
      `specs/ci-release/spec.md` as design section 6 writes it, folded
      into its requirement at the archive; if the review of record
      ruled its scenarios re-worded, that wording. ORACLE: `just dev test
      TestUIPathsSubsetOfGolden ./internal/server` GREEN with zero
      in-flight allowances, `TestUIPathsCoverConsumerSurfaces` and
      `TestExtractFromFileSyntheticSources` GREEN; the reading counts
      the uses before and after (304 literals, three dropped, the
      `base` literal now `GET /api/v1/projects/*/grouping-presets`);
      THE NAMED MUTANTS, restored byte-identical after: M1 G2 removed
      (the contract pin red at `lib/groupingPresets.ts:21`, the
      synthetic case (b) red), M2 G1 removed (three `GET /api/v1/login`
      red, the synthetic case (a) red), M3 G1 over-tight (the synthetic
      case (c) red). `dev lint` ONCE at the end of the lane.

      (THE TASK 2 DONE NOTE, 2026-12-04, on the clone `srs-clone` over
      `95564c6d`, the commit `fa33aee8`): G1 `pathLiteral`, ONE
      predicate for the `usesFromTokens` filter and `templateShapes`'s
      anchor; G2 the absolute bracket depth over the code tokens
      (`bracketDelta`), a depth-0 literal reading GET with neither scan
      running; G3 the three synthetic cases. THE GOLDEN READING:
      `api/openapi-v1.json:23018`
      `/api/v1/projects/{project}/grouping-presets/{id}` carries
      `delete` (`:23019`) and `patch` (`:23068`); `:22920` the
      collection carries `get` (`:22921`) and `post` (`:22968`);
      `./devtool openapi` regenerated it BYTE-IDENTICAL (sha256
      `e2accfc93b9a62ae…` before and after; `git diff --stat api/`
      empty; `openapi-regen.log`); the web's DELETE is
      `deleteGroupingPreset`'s five-segment call
      (`web/src/lib/groupingPresets.ts:76`). THE DELTA stands as the
      review folded it (F-7), nothing re-worded. THE READINGS
      (`$HOME/.tmp-ci/srs-logs/`): BEFORE `before-s3.log`, four `:829`
      lines; the census (`before-s3-instrument.log`, a scratch
      instrument, deleted before the mutants) 304 `/api/v1` literal
      tokens (297 at the start, 2 right after a leading interpolation,
      5 elsewhere) and 307 uses; AFTER `after-s3-with-instrument.log`
      GREEN, `contract holds: 304 UI call sites ⊆ golden (263 paths, 0
      in-flight allowances)`: the uses 307 → 304, exactly the three
      fixture strings dropped; `lib/groupingPresets.ts:21` now `GET
      /api/v1/projects/*/grouping-presets`. TWO MORE READINGS for the
      review: (a) the other two "elsewhere" tokens are inert lexer
      artifacts (a `'` inside a regex within a template interpolation,
      `components/report/ComposedResultDetail.vue:1076`,
      `views/CompareModeView.vue:205`) that emitted no use under either
      reader, so the TOKEN count moves five and the USES three; (b) ONE
      more verb moved, as design 1.2 foresaw ("three pass today by the
      accident of the last verb in range"): `api/detectors.ts:40`, the
      `listPath` constant, POST → GET, both verbs in the golden
      (`:21969`); the full before/after use diff in `uses-before.txt`
      and `uses-after.txt` (five lines differ). THE MUTANTS, restored
      byte-identical (sha256 `88cd1d2eaab99c2f…`): M1 `s3-m1.log` the
      contract pin red at `DELETE /api/v1/projects/*/grouping-presets
      (lib/groupingPresets.ts:21)` and case (b) red; M2 `s3-m2.log`
      three `GET /api/v1/login (views/styleguide/fixtures.ts:79`,
      `:132`, `:171)` and case (a) red; M3 `s3-m3.log` case (c) red
      with the contract pin GREEN at 302 uses (above its floor: the
      synthetic pin is the one that catches it). SPEC SILENT, DECIDED:
      the "next call site owns what follows" markers in the two verb
      scans keep their `Contains` test (the spec names two call sites
      for the predicate); the forward walk's bracket loop now shares
      `bracketDelta` (the same count, one definition).
- [x] 3. THE OCCURRENCES PIN (zone O: `internal/server/it_defectview_v2_test.go`
      alone; NO product file: design R2 rules the cause a WAIT, so the
      "and, if the design rules a product cause, the product file" of
      the brief is empty, and the note says so). R2: in
      `TestDefectV2SuggestionOccurrences`, after `v2OpenSugg` returns
      the suggestion, waits for the near-miss's own suggestion
      (`v2OpenSugg(t, e, "testOther")`), then `eventually` polls the feed
      (`.../occurrences?limit=1`) until `page.total == 2`, with the
      what-string "the suggestion feed to total 2"; the assertions that
      follow unchanged. `v2OpenSugg` unchanged. ORACLE: the BEFORE
      reading at count on the lane's head (`just dev test
      TestDefectV2SuggestionOccurrences -- ./internal/server -count=3`:
      the devtool's `--` lets the count ride in the package argument,
      as `just testf`'s own refusal message prescribes; the red `total =
      1, want 2` recorded at least once, the master's reading saying it
      fails alone); the AFTER reading GREEN at count; THE NAMED MUTANTS:
      M1 both waits
removed (today's red, by count), M2 the product's attach disabled
      in a SCRATCH COPY of the tree (the suggestion upsert's occurrence bump in
      `mintFingerprintSuggestionTx`, `internal/triage/matcher.go`, made a no-op: the wait times out red,
      "timed out waiting for the suggestion feed to total 2"), the
      scratch discarded after and the lane's tree untouched. `dev lint`
      ONCE at the end of the lane.

      (THE TASK 3 DONE NOTE, 2026-12-04, on the clone `srs-clone` over
      `95564c6d`, the commit `763fd52c`): NO PRODUCT FILE — design R2
      rules the cause a WAIT, so the brief's "and, if the design rules
      a product cause, the product file" is empty; the two waits in
      `TestDefectV2SuggestionOccurrences` (`v2OpenSugg(t, e,
      "testOther")`, then `eventually` on the feed's `page.total == 2`,
      "the suggestion feed to total 2"), `v2OpenSugg` unchanged, the
      assertions after unchanged. THE READINGS
      (`$HOME/.tmp-ci/srs-logs/`): BEFORE at count `before-s2.log`, red
      3/3, `:208: total = 1, want 2 (the near-miss is another
      suggestion)` — this IS M1 (both waits removed); AFTER at count
      `after-s2.log`, GREEN 3/3 (7.47 s, 7.62 s, 7.72 s). THE M2
      SCRATCH (`srs-scratch`, a copy of the lane's tree, discarded
      after; the lane's tree untouched: `git diff --quiet --
      internal/triage web api` clean): TWO plants, read once each.
      (A) the design's NAMED site — `attachTx` a no-op at its head
      (`return false, nil`, `internal/triage/defects.go`): the pin
      PASSES (`s2-m2a.log`, 7.55 s); `attachTx` is the DEFECT path
      (`attachMatchTx`, reached only on `ro.attach != nil`), never an
      open suggestion's, so the named site does not realize the
      mutant's stated effect. (B) the site that DOES — the suggestion
      upsert's occurrence bump in `mintFingerprintSuggestionTx`
      (`internal/triage/matcher.go`, `occurrences =
      triage_suggestions.occurrences + 1` made `+ 0`: a second
      same-shape result never lands on the open suggestion, whose feed
      total is the aggregator's own counter) — the wait times out red,
      `s2-m2b.log` `it_defectview_v2_test.go:211: timed out waiting for
      the suggestion feed to total 2`. FOR THE MASTER (A8, a citation
      fold): design R2's M2 text and this task's M2 line name
      `attachTx`'s insert; the pin's real attach is the suggestion
      upsert in `matcher.go` — the red and its message unchanged.
- [x] 4. THE CODE REVIEW (sonnet, fresh context, against the diff of
      tasks 1 to 3 and this spec). It reads: F1's one code path (a const
      judged by Shape (c)'s arms, never a looser arm), F2's selector arm,
      F3's three conditions and the forwarder's callers (every in-package
      caller an SQL site judged in its own right; design 1.1's census of
      eight hidden sites in four packages, all Rebind-wrapped), F4's slice and the
      fixpoint's refusal kept, F5's one predicate and the count it
      reds on; G1's predicate at both call sites, G2's depth over the
      code tokens (a `.vue` block's own depth), the three synthetic
      cases; R2's wait bounded and naming its subject, `v2OpenSugg`
      untouched, the M2 scratch mutant's red; the zones (no file outside
      S, U and O; the golden untouched; no product file); the mutants'
      logs; and the vocabulary gate (`bash scripts/check-vocabulary.sh`
      rc=0 on the staged paths). Fix-first verdicts get a fix round,
      then a short re-read. ORACLE: the review record and, if fixes, the
      re-read's note.
- [x] 5. THE MASTER LANDS (zone: strict pathspec, the three test files
      and this change's directory, nothing else; the golden and the web
      sources are NOT in the pathspec). `just check` on the working
      tree; commit; the committed tree re-checked (the pipeline's check,
      commit, review, check, commit); the three pins green on the
      committed tree at count; the change archived (the `ci-release`
      MODIFIED requirement folded into `openspec/specs/ci-release/spec.md`).
      THE LEDGER: the three reds close with
      their disposition (FIX, this change's hash beside each); the
      helper-indirection gap (design section 4) is entered as its own
      item. The DONE note carries: each pin's red at HEAD and green
      after, the mutants' reds, the golden reading. ORACLE: the
      committed tree green, the DONE note, `npx --no-install openspec
      validate fix-server-red-set --strict` valid until the archive,
      `openspec archive` clean.

## DONE (the master's landing note, 2026-12-04 04:15)

- Task 0: opus round 1 APPROVED-WITH-FOLDS (eight folds, three logic:
  `_work/briefs/spec-review-server-red-set.round1.md`), folded at
  `ec1135ff`; round 2 APPROVED-WITH-FOLDS (four wording folds:
  `_work/briefs/spec-review-server-red-set.round2.md`), folded at
  `9f5cd47e` and `467b9ef4`; no third round (A5).
- Tasks 1 to 3: the lane `58f11375` over `95564c6d` (`158e37c1`,
  `fa33aee8`, `763fd52c`, the notes at `06bd2128`): every named mutant
  red by name (`_work/briefs/impl-server-red-set.report.md`).
- Task 4: sonnet APPROVED-WITH-FOLDS, no fix round
  (`_work/briefs/code-review-server-red-set.round1.md`): the sweep's
  vacuity guard red 1, 2, 1, 4 naming the eight hidden sites; F3 red at
  `fpolicy_read.go:270`; UI-paths M1 and M2 red; the occurrences pin's
  M2 red at the site that realises it (`mintFingerprintSuggestionTx`,
  `matcher.go`: the design's `attachTx` was a citation slip, folded by
  symbol, A4); four verbatim folds landed with the code.
- Task 5: landed by strict pathspec (the three test files and this
  file; the golden untouched); on the landed tree the sweep, the two
  UI-paths pins, the occurrences pin and `TestAPIVersionFixtureGate`
  green (`ok internal/server 20.646s`, `ok 7.067s`); the vocabulary
  gate and the validator green. LEDGERED for a follow-up: the reader's
  two unpinned guards (F1's shadowing clause, F3's unexported-receiver
  condition) want a synthetic-source test; `lexBraced` skips strings,
  not regexes (two inert tokens); design 5's "every SQL-executing
  internal package is swept" names the nineteen, not all.
