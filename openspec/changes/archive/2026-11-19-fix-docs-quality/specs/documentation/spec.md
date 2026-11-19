# documentation Specification

## ADDED Requirements

### Requirement: The handbook reads as a guide

The handbook SHALL lead each page with what it is for, keep the
everyday path simple, and move guarantees and edge cases under
Advanced headings, completing the host-it journey (auth to CI key)
with every shipped page carrying real content.

#### Scenario: The team-setup journey

- **WHEN** a reader finishes Install and wants CI uploading to their
  server
- **THEN** one page carries the whole chain: auth on, the admin
  token, the first user, a CI key with upload scope, a checked
  upload, the CI secret
