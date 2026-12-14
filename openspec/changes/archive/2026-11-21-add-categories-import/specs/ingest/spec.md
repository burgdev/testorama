# ingest Specification

## ADDED Requirements

### Requirement: Imported reports carry their categories

An imported Allure report's categories file SHALL seed defect-pattern
suggestions (name + regex pair), on by default and disable-able per
project, without executing script content.

The seeding SHALL ride the ingest seam — the STORED RAW categories file
of the committed batch, never the format parsers — and SHALL never
fail the import: an unparseable file, a refused matcher, or a seeding
error logs a warning and the results stand.

#### Scenario: A category imports as a suggestion

- **WHEN** a report with categories.json imports and a category's
  regex matches failures
- **THEN** the triage queue offers a defect-pattern suggestion with
  the pattern pre-filled, and confirming creates the defect with the
  pattern applied

#### Scenario: Full-match parity anchors the draft

- **WHEN** an Allure 2 category carries a `messageRegex`
- **THEN** the seeded draft anchors it so find-match engines behave
  like Allure's Java full-match (`Pattern.DOTALL`, `.matches()`), and
  a wildcard side (`.*`, or the field absent) is dropped — never
  stored as a pattern

#### Scenario: Catch-alls and status-gated categories never seed

- **WHEN** a category has no non-wildcard regex (the DEFAULT
  "Product defects"/"Test defects" status buckets, `.*` on both
  sides) or its `matchedStatuses`/`statuses` excludes both `failed`
  and `broken` ("Ignored tests")
- **THEN** no suggestion seeds for it

#### Scenario: matchedStatuses gate the match per result

- **WHEN** a category lists `matchedStatuses: ["failed"]` and the
  importing run has failed and broken matching failures
- **THEN** only the failed failures count toward the suggestion

#### Scenario: Java-only regexes warn and skip

- **WHEN** a category's regex uses a construct RE2 rejects (a
  look-ahead)
- **THEN** the category warns in the log and skips, and the file's
  other categories still seed

#### Scenario: The .js variant parses, never executes

- **WHEN** the categories file is a JS module (`.js`/`.mjs`/`.cjs`)
- **THEN** a static extractor reads the exported array literal (JSON-
  compatible module shape, the Allure 3 config `matchers` object
  included) WITHOUT executing anything, and a module with a computed
  export, a function/expression matcher, or top-level side-effect
  code seeds nothing — the import always stands

#### Scenario: The match is bounded to the importing run

- **WHEN** the seeding evaluates a category's regexes
- **THEN** it reads only the importing run's failed/broken results —
  never a historical scan (the members attach after a confirm through
  the existing pattern convergence pass)

#### Scenario: Re-imports never duplicate

- **WHEN** the same report (or a new run from the same suite) imports
  again
- **THEN** the seeded suggestion does not duplicate — keyed on
  project + category name + pattern pair, across all states: a
  confirmed category never re-mints (the pattern lives on the defect)

#### Scenario: The settings plane disables the import

- **WHEN** `import.categories` is `false` on the project plane (or
  the global plane, when the project row is absent)
- **THEN** the categories file is skipped entirely — not parsed, not
  seeded; the setting is never user-overridable, and the default is
  on
