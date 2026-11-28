# web-ui-defects Specification

## ADDED Requirements

### Requirement: Defect detection is a detector platform

Detection SHALL run through a Detector interface (the two builtins as
reference implementations, plugins and sandboxed GUI-authored JS as
async adapters), with a per-project policy selecting the primary, the
ordered suggest list, and per-detector settings — JS detectors
sandboxed with hard budgets, deterministic stubs, preview-before-
activation, and never evaluated in the browser.

#### Scenario: A GUI-authored JS detector

- **WHEN** a project admin authors and previews a JS detector
- **THEN** it runs server-side in the sandbox over the preview's
    failures, shows the merge/split diff, and activates only the
    audited generation
