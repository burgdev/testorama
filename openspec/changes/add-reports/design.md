## Context

Specs: docs/specs/06 (serving map /r/ vs /files/, per-mode cache semantics, non-byte-
reproducible note), 03 (reports are derived cache), 07 (render hooks).

## Goals / Non-Goals

**Goals:** link + artifact modes fully; history synthesis with the three policies; deep
links into stored reports; render hooks wired for both renderer loci.
**Non-Goals:** vendored-shell dynamic mode (later change), report retention tuning beyond
03 defaults, singleFile export toggle beyond config.

## Decisions

- Renderer = npm `allure` CLI pinned via config; runs in CI step (publish) or optional
  sidecar image (deployment choice, compose example).
- History synthesis from aggregates only (no fabrication; missing → omitted, partial flag).
- Serving: artifact immutable + content-hash ETag; uid map parsed once per launch (LRU).

## Risks / Trade-offs

- Allure CLI output shape is versioned by pin — contract-tested at our pinned version only.
