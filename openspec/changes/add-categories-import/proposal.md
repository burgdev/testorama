# Import Allure categories as defect-pattern seeds

## Why (the owner, 2026-11-21, verbatim)

"Yes using categories.json (I think for allure 3 it can also be js?)
should be added, but optional. Per default on, but can be disabled in
the settings.."

Context: the defect-pattern/Allure-categories family discussion —
Allure's categories.json is the report-static ancestor of our defect
patterns; importing it turns dead config into live triage.

## What Changes

1. THE IMPORT: when an Allure report (2 or 3) is imported (upload,
   remote import, volume watch), a categories file found beside the
   results (categories.json; allure3's categories.js when statically
   parseable) is read ONCE per import.
2. THE SEEDING: each category entry (name, messageRegex, traceRegex)
   becomes a defect-pattern SUGGESTION — not a defect: the triage
   queue gains a "category pattern" kind (or the existing suggestion
   surface carries it) listing the matching failures with the
   proposed pattern pre-filled; confirming creates the defect with
   the pattern applied (the confirm-with-pattern seam). A category
   whose pattern matches nothing stays as a dormant row (the report
   said it; the data may come later runs).
3. THE SETTING: a per-project settings-plane toggle
   (import.categories, default ON) with the global > project
   resolution the planes use; OFF skips the categories file entirely.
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
