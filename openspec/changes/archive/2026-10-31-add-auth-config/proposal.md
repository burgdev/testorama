# Auth and config-ops: resource:action scopes, API keys, config-as-code with hot reload

## Why

Day-0 deployability (docs/specs/08–09): project-scoped API keys with resource:action
scopes, auth middleware, and config-as-code precedence with hot reload + settings service.

## What Changes

API keys (hashed, version-pin carrier), resource:action middleware resolving
(principal, project, action), bootstrap admin token, auth modes (none/keys…), config dir
loading with precedence + hot reload, boot-critical key marking, settings service with
secrets lifecycle, config export/import, doctor basics.

## Capabilities

### New Capabilities
- `auth-tenancy`: principals, keys, scopes, middleware, audit basics
- `config-ops`: config-as-code precedence, hot reload, settings, export/import
