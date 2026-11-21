# web-ui-shell Specification

## ADDED Requirements

### Requirement: The test case surface mirrors the run experience

The test case view SHALL present the master-detail shape of the test
run view (the shared grouping engine and case filters on the left,
the detail panel on the right with Test Runs, Metrics, Comments,
Activity, Links, and Requirements tabs), and comments SHALL thread
(GitLab-style, one level) with a markdown editor and preview whose
renderer autolinks short ULID tokens.

#### Scenario: The autolink

- **WHEN** a comment mentions DFC-2S4RW67
- **THEN** the rendered markdown links to that defect and the link's
  title carries the full id
