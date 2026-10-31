# auth-tenancy Specification

## Purpose
TBD - created by archiving change add-auth-config. Update Purpose after archive.
## Requirements
### Requirement: Project-scoped API keys
Keys SHALL carry resource:action scopes and a pinned API version, be stored hashed, and be
revocable with immediate effect.

#### Scenario: Scoped key rejected
- **WHEN** a key with results:write read:* calls an admin endpoint
- **THEN** the request is denied with 403 naming the missing scope

### Requirement: Single middleware enforcement
Every request SHALL resolve (principal, project, action) in one middleware before handlers;
handlers never scope-check themselves.

#### Scenario: Cross-project access
- **WHEN** a key scoped to project A queries project B
- **THEN** the response is 404-without-existence-leak semantics (no cross-project data)

