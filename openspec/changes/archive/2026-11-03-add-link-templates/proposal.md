# Link templates: PoC port — template engine, locked/editable vars, links over run context

## Why

The PoC (extracted at /home/tobias/tmp/poc-testorama — Python, 3.5k lines) shipped three
systems our specs reference but we haven't built: template variables with locked/editable
origins, a deliberately-tiny template engine, and configurable links over run context.
Specs 09/12 say "PoC format carried over" — this change ports them.

## What Changes

- **Template variables (`{var.*}`)**: locked (TESTORAMA_VARS_FILE + TESTORAMA_VAR_*) vs
  editable (settings DB, API-writable with origin reporting); locked wins. API:
  GET/PUT/DELETE settings with {name, value, locked, description} + readable {env.*} list.
- **Template engine** (port template.py): `{ns.key}` placeholders + filters (raw,
  first_line, first, lower, upper, strip, truncate:N, join:, default:); percent-encoded
  by default (URLs), `|raw` for text; `{x?}` optional; `{{`/`}}` literals; unknown
  placeholders reported at SAVE (Rendered.missing/complete) — safe to store, completable
  in UI.
- **`{env.*}` allowlist**: TESTORAMA_TEMPLATE_ENV comma list; secret-shaped names
  (TOKEN|SECRET|PASSWORD|...) refused even when allowlisted (templates are world-readable).
- **Link templates over test run context** (port links.py): `{testrun.*}` fields named like
  filter selectors, `{props.*}` test run properties, `{var.*}`, `{env.*}` → URLs (commit
  hash → GitLab commit, etc.); links.yaml in the config dir (spec 09 format) + CRUD API;
  rendered links surface on test run detail + in the report links block; issue_templates
  share the engine (spec 12; tracker-integrations consumes it).
- UI: Settings page section (template vars CRUD w/ lock badges — PoC ConfigView as
  reference) + link-template editor with placeholder completion from live context.

## Capabilities

### New Capabilities
- `link-templates`: template engine, variables/settings, configurable links
