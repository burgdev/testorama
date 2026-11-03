# Documentation site: Zensical Diátaxis site with generated references and /docs serving

## Why

Docs as a product surface (docs/specs/13): full Zensical site with Diátaxis structure,
guides-first content, generated API reference from OpenAPI artifacts, plugin/JS-action
reference, glossary pinning the suite vocabulary, license FAQ, and air-gapped /docs
serving from the binary.

## What Changes

Full content: quickstart + self-host tutorials, CI how-tos per system, every reference
section (CLI, config, metrics, formats), API reference generation (tools/docgen from
OpenAPI), plugin contract docs, explanation section incl. architecture/storage/versioning/
license FAQ, /docs static route in the server, PR preview + release build in CI.

## Capabilities

### New Capabilities
- `documentation`: Zensical site, guides, generated references, /docs serving
