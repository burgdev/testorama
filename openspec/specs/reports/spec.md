# reports Specification

## Purpose
TBD - created by archiving change add-reports. Update Purpose after archive.
## Requirements
### Requirement: Embedded Allure viewer
The system SHALL serve a vendored, pinned Allure 3 Awesome shell at a per-test run route and
synthesize every data file it fetches from storage/DB, with no report build step anywhere.

#### Scenario: Open embedded report
- **WHEN** a user opens the Report tab of a test run that has results
- **THEN** the vendored Awesome viewer renders inside the app with correct widgets, test
  cases, attachments, and synthesized history per the project's policy

### Requirement: Golden fetch contract
Each vendored Awesome build SHALL be covered by a recorded fetch-contract fixture; the
synthesizer SHALL satisfy every recorded path/shape, CI-enforced on every re-vendor.

#### Scenario: Re-vendor with a synthesizer gap
- **WHEN** a new Awesome build fetches a data file the synthesizer does not produce
- **THEN** the golden contract test fails before release

### Requirement: Link-only mode
The system SHALL support link-only mode pointing at externally hosted reports (incl.
allure2 CLI builds); embedded and link modes coexist per project.

#### Scenario: Allure 2 report via link
- **WHEN** a project sets report.mode=link with a report_url to an allure2 build
- **THEN** the test run links out and nothing is synthesized

### Requirement: Custom label hierarchies

Users SHALL create custom grouping hierarchies from label KEYS (the
user's wording: 'label.platform > label.subplatform'), multi-level
(2-5 levels), each with a name and optionally an icon. The level
picker SHALL offer autocomplete from the project's EXISTING label keys
(the label registry). Nested unknown-level skipping applies per level
(a result missing a mid-level key attaches to its nearest known
ancestor, per the existing law). Custom hierarchies appear in the
grouping dropdown alongside the built-ins and persist per project.

#### Scenario: building a custom hierarchy
- **WHEN** a user opens the custom-grouping editor and types 'plat'
- **THEN** the level-1 picker autocompletes from the project's label registry (e.g. platform); adding level 2 offers the remaining keys (e.g. subplatform); the hierarchy gets a name, an optional icon, and appears in the grouping dropdown

#### Scenario: mixed-level results
- **WHEN** a custom hierarchy label.platform > label.subplatform renders a result with only platform
- **THEN** the result attaches under its platform node at the level it has (no unknown-subplatform node)

