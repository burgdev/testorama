# plugin-ui Specification

## Purpose
TBD - created by archiving change add-js-actions-ui. Update Purpose after archive.
## Requirements
### Requirement: Iframe UI mounts
Plugins with UI capability SHALL get manifest-declared slots (test run/case/defect tab,
settings page) mounted as sandboxed iframes with a postMessage bridge providing a scoped
API client, theming tokens, and event subscription.

#### Scenario: Plugin tab
- **WHEN** a registered plugin declares a test run-tab mount
- **THEN** the tab renders its page in a sandboxed iframe and can call the scoped API

