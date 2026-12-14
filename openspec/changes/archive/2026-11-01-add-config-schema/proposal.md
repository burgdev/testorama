# Config schema: generated JSON Schema + Taplo editor wiring for testorama.toml

## Why

TOML stays (decided: burntsushi Position.Line + Undecoded power our error
messages; no YAML typing footguns). What's missing is editor-time validation —
autocomplete, hover docs, red squiggles — which Taplo (TOML language server in
VS Code/Zed/neovim) provides via JSON Schema. Runtime validation already ships
(unknown keys, secrets, empty boot values).

## What Changes

- schemas/testorama-config.schema.json generated FROM the TOML mirror struct
  (single source of truth; just config-schema task; golden test catches drift —
  same discipline as the OpenAPI golden)
- config export --format toml prepends '#:schema <url>' directive; repo
  .taplo.toml associates testorama.toml + docs examples with the schema
- Schema describes every section/key incl. env-only knobs as readOnly notes;
  hover documentation from field doc-comments
- configuration.md "Editor support" section; schema SERVED by the docs site at
  https://testorama.burgdev.ch/schemas/config.v1.json (static /schemas/ path,
  no nav link; redirect-friendly if a dedicated domain comes later)

## Capabilities

### New Capabilities
- `config-schema`: JSON Schema for the TOML config, Taplo-wired editor support
