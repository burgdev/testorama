## Context

internal/config is env-only today (`TESTORAMA_*`, ~40 knobs). The demo (add-demo-examples)
and the docs quickstart both want one-file startup.

## Goals / Non-Goals

**Goals:** file+env precedence, discovery, strict validation, export round-trip, zero secret
fields in file (struct tags reject key/token/password fields with a helpful error).
**Non-Goals:** hot-reload (restart required, documented); YAML/JSON (TOML only); remote config.

## Decisions

- burntsushi/toml (MIT, de-facto standard) — decode into a mirror struct with explicit
  `toml:"..."` tags; never into Config directly (keeps env mapping untouched).
- Env wins unconditionally: file sets the baseline, env override applies after decode.
  Rationale: CI injects env into a container that also mounts a file.
- Unknown-key error includes nearest-match suggestion (edit distance over known keys).
- `config export --format toml|json|env` (env = shell-export lines, existing behavior stays).
