# Import Allure categories as defect-pattern seeds

## Why (the owner, 2026-11-21, verbatim)

"Yes using categories.json (I think for allure 3 it can also be js?)
should be added, but optional. Per default on, but can be disabled in
the settings.."

Context: the defect-pattern/Allure-categories family discussion —
Allure's categories.json is the report-static ancestor of our defect
patterns; importing it turns dead config into live triage.

## What Changes

1. THE SEAM (corrected by review): INGEST, not importfmt —
   categories.json in a results dir is already recognized and stored
   raw at ingest (allure2.go IsAllure2Context; service.go
   'categories.json is raw-only'). A GENERATED report's
   widgets/categories.json is the computed widget (no regexes) —
   report imports seed NOTHING from it. Allure 3 categories live in
   the REPORT CONFIG (categories: in allurerc, a CategoryRule[]),
   not a categories.js file: extract the STATIC matchers
   (messageRegex/traceRegex/ObjectMatcher.message/trace — strings
   and regex literals); SKIP predicate matchers with a warning.
2. THE SEEDING (aligned to the lifecycle S4 model): kind 'category'
   on triage_suggestions — the category NAME as title, the regexes
   as the DRAFT pattern (S4's columns); confirm uses the draft
   (S4's path); its own idempotence index (the live index covers
   kind='fingerprint' only). SEMANTICS: respect matchedStatuses
   (only failed/broken seed — 'Ignored tests' never); skip catch-
   alls (.*, empty, DEFAULT_ERROR_CATEGORIES); Java-only regex
   constructs that RE2 rejects warn+skip; verify Allure 2's
   full-match vs our find-match and anchor if needed. SCALE: the
   matching bounds to the importing run's failures + the S1
   per-batch matcher — NEVER a historical regex scan.
3. THE SETTING: a per-project settings-plane toggle
   (import.categories, default ON) with the project > global resolution the
   planes use; not user-overridable; OFF skips the categories file entirely.
4. SECURITY (the law): the .js variant is parsed WITHOUT execution —
   a static extractor for the exported array literal (JSON-compatible
   module shape). Arbitrary JS execution is refused; an unparseable
   categories file imports the results and logs a warning (never
   fails the import for its sake).
5. IDEMPOTENCE: re-importing the same report (or a new run from the
   same suite) does not duplicate the seeded suggestions (keyed on
   project + category name + pattern pair).

## Capabilities

import-formats: Allure reports carry their categories; the import
surfaces them as defect-pattern suggestions, default on, per-project
disable-able.
