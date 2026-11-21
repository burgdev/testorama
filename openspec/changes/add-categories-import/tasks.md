# Tasks

- [x] 1. THE READER: categories.json + the static .js extractor
      (no execution; the refusal + warning path); tests incl.
      adversarial (a .js with side-effect code parses nothing and
      never executes)
      — internal/triage/categories.go: parseCategoriesFile (both
      shapes + the JS tokenizer with the dynamic sentinel; top-level
      side-effect code refuses the whole file); the seam in
      internal/ingest/categorieshook.go + service.go's post-commit
      pass (5a'); gates in categories_test.go
      (TestCategoryJSStaticExtractorNeverExecutes,
      TestParseCategoriesFileShapes) + categories_hook_test.go
- [x] 2. THE SEEDING: the pattern-suggestion rows (keyed idempotent);
      the confirm-with-pattern integration; the dormant-empty-
      category behavior
      — SeedCategories (kind='category', name as title, adapted
      regexes as the S4 draft pair, the importing run's failures
      only); uq_suggestions_category (00006 fold, all states);
      confirm rides the create branch (draft → born override) +
      StartReTriage members kick (service.go); dormant = zero matches
      never mints; gates: TestCategorySeedsExactlyOneSuggestion,
      TestCategoryConfirmCreatesDefectWithPattern,
      TestCategoryDormantNeverSeeds, TestCategoryFullMatchAnchored,
      TestCategoryMatchedStatusesRespected,
      TestCategoryJavaOnlyRegexWarnsAndSkips
- [x] 3. THE SETTING: import.categories on the settings planes
      (default ON, project > global); the OFF path skips the file
      — ImportCategoriesSetting (triage + the query mirror);
      boolean shape validation in query/settings.go;
      categoriesImportOn resolves project > global > ON; gate:
      TestCategoriesImportSettingPlanes
- [x] 4. Gates: go + the import/triage suites; the OpenAPI if the
      suggestion kind surfaces on the wire; vocabulary; DOM evidence
      — build/vet/lint/race suites green (just check); openapi.go +
      regenerated api/openapi-v1.json (Suggestion.kind + the queue's
      kind param + the confirm/occurrences descriptions); the
      vocabulary gate green (scripts/check-vocabulary.sh); docs note
      in docs-site/docs/guides/defects.md. DOM evidence: none — the
      lane touched no web/ files (the queue renders kind generically;
      a UX pass can style kind=category later)
