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

