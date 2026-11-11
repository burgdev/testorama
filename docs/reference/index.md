# Reference

Dry facts, tables, and shapes. Lookup pages, not narratives; generated
wherever the source of truth is a machine artifact.

| Page | What it holds |
| --- | --- |
| [HTTP API](api/index.md) | The interactive OpenAPI explorer (the section landing page), with every endpoint one page per tag, curl examples included (generated from the OpenAPI spec) |
| [CLI](cli.md) | Every command and flag (generated from the binary) |
| [Configuration](config.md) | Every `testorama.toml` key and `TESTORAMA_*` env var (generated from the config schema) |
| [Plugins](plugins.md) | The plugin protocol reference (generated from the Go source) |
| [Query language](query-language.md) | The RSQL filter grammar: fields, operators, examples |
| [Result formats](formats.md) | What Testorama reads, field by field: Allure2, JUnit, plugin formats |
| [Glossary](glossary.md) | The vocabulary, defined in one place |

The machine-readable sources behind the generated pages:
`api/openapi-v1.json` (regenerate with `just openapi`; `testo admin
openapi` prints it), `schemas/config.latest.json` (served at
`/schemas/`), and the plugin protocol JSON schema. Generated pages are
never hand-edited; the generator is the only writer.
