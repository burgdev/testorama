## ADDED Requirements

### Requirement: Report modes
Each project SHALL configure report.mode link|artifact; link-only launches carry an
external report_url; artifact launches get a stored, immutable-served report with deep
links per test.

#### Scenario: Artifact deep link
- **WHEN** a stored report exists for a launch
- **THEN** a result row exposes a working report_test_url into /r/{launchId}/…

### Requirement: History synthesis
Report rendering SHALL be fed a synthesized history (branch/baseline/merged policy) built
from DB aggregates, never fabricated.

#### Scenario: Cross-branch history
- **WHEN** a project uses the baseline policy and renders a launch on a feature branch
- **THEN** the report's trend widgets include baseline-branch history from the aggregates
