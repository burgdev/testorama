## 1. Slice A — allure-go adapter + dogfood CI lane (this lane)

- [x] 1.1 Adapter `internal/dogfood` wrapping `ozontech/allure-go` v0.8.2
      (pkg/allure + pkg/framework): opt-in via `TESTORAMA_DOGFOOD=1`;
      `Main` (TestMain helper) pins the results dir and writes
      executor.json + environment.properties after the run; `Run` wraps
      one top-level Go test as one allure result (package/suite labels
      from the package path); `T.Run` maps Go subtests to allure steps
      with real durations; testify hook (`Assert`/`Require`) maps
      assertions to steps with expected/actual params; `Errorf/Fatalf/
      Skip/Breakf` carry messages + accumulated trace into
      statusDetails; `Setup/Teardown` produce container before/after
      blocks; `Attach/Parameters/Tag/Feature/Story/Epic` enrich results.
      Env off = plain t.Run passthrough, zero allure objects
      (`TestAdapterInertPath` pins this)
- [x] 1.2 Dogfood suite inside `internal/dogfood`: adapter-basics suite
      (steps/assertions/attachments/labels exercised on every dogfood
      run — this is what the lane uploads), inert-path test, live-results
      test (TESTORAMA_DOGFOOD=1 → own results parse clean through
      `ingest.ParseAllure2Result`)
- [x] 1.3 Drift guard `TestDogfoodRoundTrip`: spawns the palette (real
      child `go test`, wrapped tests pass/fail/break/skip on purpose) →
      asserts real allure-go output parses through internal/ingest:
      all four statuses, statusDetails on failures, uuid↔filename,
      timings, package/suite labels, subtests→steps nesting, attachments
      on disk, container befores/afters + child reference,
      executor.json/environment.properties semantics
- [x] 1.4 `go.mod`: allure-go deps (sole go.mod owner this slice);
      `internal/dogfood/.gitignore` for the results dir
- [x] 1.5 CI lane `.github/workflows/dogfood.yml`: build →
      `TESTORAMA_DOGFOOD=1 go test ./internal/dogfood/...` → ephemeral
      serve (loopback, auth=none, sqlite+fs under .dogfood/) →
      `testo upload` the produced allure-results → REST-verify
      (`internal/dogfood/verify-upload.py`: lifecycle finished, verdict
      matches, counters == on-disk result files) → report viewer answers
      → teardown. Runs on every PR + push to main
- [x] 1.6 Local mirror recipes: `just dogfood-test` (suite only),
      `just dogfood-loop` (full loop incl. REST verify — the transcript
      source), `just dogfood-clean`
- [x] 1.7 Docs: `docs/how-to/dogfood.md` (what it proves, how to run,
      drift-guard rationale, vocabulary notes) + zensical nav entry

## 2. Slice B — Playwright web E2E (waits for the web/ lane)

- [ ] 2.1 `web/tests/` Playwright smoke specs (login-less navigation,  <!-- deferred: dogfood lane (partially landed) -->
      runs table, filter builder, report viewer) wired to
      allure-playwright result emission; screenshots + traces as allure
      attachments
- [ ] 2.2 Extend the dogfood lane: upload both result sets (exercises  <!-- deferred: dogfood lane (partially landed) -->
      batch, watch and tus paths), assert case history links, metrics
      from attachment carriers, viewer data-file shapes

## 3. Review & archive

- [x] 3.1 Fresh-context review (fix-first), verify, commit (orchestrator,  <!-- post-hoc: review+fix+commit landed (orchestrator; git history) -->
      explicit pathspecs: internal/dogfood/, .github/workflows/dogfood.yml,
      justfile, docs/how-to/dogfood.md, docs/zensical.toml, go.mod, go.sum,
      openspec/changes/add-dogfood-tests/)
- [ ] 3.2 PR labels: `type:feature` (new capability: self-testing lane);  <!-- deferred: dogfood lane (partially landed) -->
      `domain:api` suggested — the lane self-tests the public upload/REST
      surface even though the adapter adds no new endpoints
- [ ] 3.3 Archive after slice B lands with its tasks ticked and specs  <!-- deferred: dogfood lane (partially landed) -->
      updated
